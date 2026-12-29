//go:build !arm64 && !amd64

package p134

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p133"
	"unsafe"
)

func Fn710(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, e, v, w, x, c, y, j, z, k, A, g, B, C, D int32
	var E, F, l, n, G, H, I, J, K, L, N, O, h, o, P, p int32
	var d, f, Q, q, R, r, S, T, U, V, W, X, s, Y, Z, aa int32
	var ab, i, t, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw int32
	_, _, _, _ = N, aa, ai, at
	u = m.G0
	b = u - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 68
	w = Fn9565(m, v, 9053415, b+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	c = e - 72
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if y == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	A = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if A == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if C == 1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+27)))
	if E != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(e-68)))
	l = 0
	n = Fn19975(m, F, k+16, l, l, b - -64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if n != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 96
	return
a:
	return
e:
	j = 0
	Fn11878(m, j, 8916504, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
c:
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	N = Fn9574(m, b+72, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(h-12))) = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = P + 1
	p = 16
	d = h - p
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	f = e - 68
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	R = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = Fn19979(m, Q, q+p, R, d, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if r != 0 {
		goto i
	}
	s = h - 8
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(Y)
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = Fn9574(m, l1, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = i - 20
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(i-24))) = c
	*(*int64)(unsafe.Add(a, uint32(i-12))) = 4294967295
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = Fn19972(m, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad&-2 == 100 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	if ak == 0 {
		goto k
	}
d:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	at = Fn19978(m, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(av)
	Fn11805(m, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	Fn697(m, c, n, 8580673, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn19931(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto h
i:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	U = Fn19995(m, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	Fn697(m, c, r, 8570376, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn11805(m, b+72)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	Fn11522(m, e-32, b+92)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = Fn19974(m, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
k:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	am = Fn20170(m, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = Fn19995(m, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	Fn697(m, c, am, 8570344, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn847(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, L, b, k, N, d, O, P, l, n, Q, e, f, R, S, o int32
	var p, T, g, q, h, r, s, t, U, V, u, W, v, X, i, w int32
	var j, Y, x, Z, y, aa, ab, ac, z, ad, A, ae, af, ag, ah, ai int32
	var aj, ak, al, B, am, an, ao, ap, aq, ar, as, at, C, D, E, F int32
	var G, H, I, J, K, au int32
	_ = am
	c = 0
	L = m.G0
	b = L - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k&-2 != 2 {
		goto h
	}
	d = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 6 {
		goto i
	}
	l = 1
	n = Fn9547(m, d, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if n == 0 {
		C = d
		D = l
		goto d
	}
	e = n
j:
	f = l0 - -64
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if R == 6 {
		goto k
	}
	o = 2
	p = Fn9547(m, f, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if p == 0 {
		C = f
		D = o
		goto d
	}
	g = p
l:
	q = 25533812
	if k == 2 {
		i = q
		goto c
	}
	h = l0 + 80
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if r != 4 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = u
	v = u
n:
	if 0 <= v {
		i = b + 284
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9538(m, 3, 8959838, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	m.G0 = b + 288
	return
f:
	Fn9530(m, K, I, 0, J, H)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto e
h:
	Fn9529(m, 2, 3)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		H = c
		I = c
		J = 0
		K = 1
		goto f
	}
a:
	return
g:
	H = E
	I = F
	J = G
	K = 9
	goto f
d:
	E = C
	F = D
	G = 4
	goto g
i:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	e = P
	goto j
k:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	g = S
	goto l
c:
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 16
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(b+272))) = j
	Y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Y + 1
	x = e + 16
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = 0
	aa = Fn910(m, b+280, x, x+Z, y, y, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto o
	}
	z = g + 16
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = 0
	ae = Fn910(m, b+276, z, z+ad, A, A, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+280))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+276))
	aj = Fn886(m, ah, ai, b+272, w)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+272))
	ap = Fn901(m, ao, w)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = ap
b:
	Fn895(m, b+280)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn895(m, b+276)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn895(m, b+272)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[3])) = 0
	goto e
r:
	W = *(*int32)(unsafe.Add(a, uint32(b)+284))
	v = W
	goto n
m:
	s = 1
	if r == s {
		goto s
	}
	t = 3
	U = Fn9553(m, h, b+284, t)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto r
	}
	E = h
	F = t
	G = s
	goto g
s:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	i = q
	goto c
o:
	Fn9538(m, 1, 8923640, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
p:
	Fn9538(m, 2, 8923640, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
q:
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	B = 0
	am = Fn10008(m, al, B, 8633463, B)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn848(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, L, b, k, N, d, O, P, l, n, Q, e, f, R, S, o int32
	var p, T, g, q, h, r, s, t, U, V, u, W, v, X, i, w int32
	var j, Y, x, Z, y, aa, ab, ac, z, ad, A, ae, af, ag, ah, ai int32
	var aj, ak, al, B, am, an, ao, ap, aq, ar, as, at, C, D, E, F int32
	var G, H, I, J, K, au int32
	_ = am
	c = 0
	L = m.G0
	b = L - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k&-2 != 2 {
		goto h
	}
	d = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 6 {
		goto i
	}
	l = 1
	n = Fn9547(m, d, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if n == 0 {
		C = d
		D = l
		goto d
	}
	e = n
j:
	f = l0 - -64
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if R == 6 {
		goto k
	}
	o = 2
	p = Fn9547(m, f, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if p == 0 {
		C = f
		D = o
		goto d
	}
	g = p
l:
	q = 25533812
	if k == 2 {
		i = q
		goto c
	}
	h = l0 + 80
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if r != 4 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = u
	v = u
n:
	if 0 <= v {
		i = b + 284
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9538(m, 3, 8959838, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	m.G0 = b + 288
	return
f:
	Fn9530(m, K, I, 0, J, H)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto e
h:
	Fn9529(m, 2, 3)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		H = c
		I = c
		J = 0
		K = 1
		goto f
	}
a:
	return
g:
	H = E
	I = F
	J = G
	K = 9
	goto f
d:
	E = C
	F = D
	G = 4
	goto g
i:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	e = P
	goto j
k:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	g = S
	goto l
c:
	*(*int32)(unsafe.Add(a, _consts[3])) = b + 16
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(b+272))) = j
	Y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Y + 1
	x = e + 16
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = 0
	aa = Fn910(m, b+280, x, x+Z, y, y, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto o
	}
	z = g + 16
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = 0
	ae = Fn910(m, b+276, z, z+ad, A, A, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+280))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+276))
	aj = Fn888(m, ah, ai, b+272, w)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+272))
	ap = Fn901(m, ao, w)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = ap
b:
	Fn895(m, b+280)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn895(m, b+276)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn895(m, b+272)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[3])) = 0
	goto e
r:
	W = *(*int32)(unsafe.Add(a, uint32(b)+284))
	v = W
	goto n
m:
	s = 1
	if r == s {
		goto s
	}
	t = 3
	U = Fn9553(m, h, b+284, t)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto r
	}
	E = h
	F = t
	G = s
	goto g
s:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	i = q
	goto c
o:
	Fn9538(m, 1, 8923640, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
p:
	Fn9538(m, 2, 8923640, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
q:
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	B = 0
	am = Fn10008(m, al, B, 8633448, B)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, e, b, P, Q, k, R, t, A, u, c, f, v, B, w, C int32
	var S, T, D, U, l, E, F, G, V, W, X, n, Y, Z, x, aa int32
	var ab, ac, H, I, y, ad, J, g, K, ae, o, d, af, L, ag, ah int32
	var ai, aj, p, h, ak, al, am, z, q, an, i, j, ao, N, ap, r int32
	var aq, ar, as, O, at int32
	_, _, _ = ab, ai, ar
	s = 0
	e = m.G0
	b = e + -64
	m.G0 = b
	Fn11260(m, e+-44, s, s, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn11272(m, e+-44)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if l2 != 0 {
		goto h
	}
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if y != 0 {
		goto j
	}
k:
	Fn11320(m, e+-44)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		m.G0 = b - -64
		return
	}
a:
	return
h:
	k = l2
l:
	R = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if R != 1 {
		goto f
	}
	t = 0
	A = k + 44
m:
	u = *(*int32)(unsafe.Add(a, uint32(A)))
	if u != 0 {
		t = u
		A = u + 24
		goto m
	}
	if t == 0 {
		goto f
	}
	c = t
n:
	f = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if f == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	B = 0
	w = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if v == w {
		goto o
	}
	if w&1 != 0 {
		goto p
	}
	C = w
q:
	if C != 0 {
		l = B
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = Fn12692(m, S, v)
	a = m.M
	if T == 0 {
		l = B
		goto d
	}
	D = 1
	U = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if U != 0 {
		l = D
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	l = D
d:
	E = l
r:
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if F == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+40))
	if G == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+36))
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if W != 0 {
		goto s
	}
	n = 0
t:
	Y = Fn1351(m, l0, n, G)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if n != 0 {
		goto u
	}
	x = 9357320
v:
	aa = Fn28022(m, x)
	a = m.M
	ab = Fn11298(m, e+-44, x, aa, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	H = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if H != 0 {
		c = H
		goto n
	}
f:
	I = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if I != 0 {
		k = I
		goto l
	}
	goto i
o:
	E = 1
	goto r
p:
	C = 0
	goto q
s:
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = X
	goto t
u:
	x = n
	goto v
j:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+36))
	J = 24
	g = ad + y*J - J
	K = y
w:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if ae == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	d = *(*int32)(unsafe.Add(a, uint32(g+20)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if af == 0 {
		goto x
	}
y:
	ah = *(*int32)(unsafe.Add(a, _consts[7]))
	ai = Fn9574(m, b, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	p = 1
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ak == 0 {
		z = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = d
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if al&64 != 0 {
		z = 6
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = am + 1
	z = 262
g:
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = z
	if o == 0 {
		r = p
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if q == 0 {
		r = p
		goto e
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if an == 0 {
		r = p
		goto e
	}
	i = Fn28022(m, q)
	a = m.M
	j = Fn9490(m, i&-8+24)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	N = j + 16
	if i != 0 {
		goto z
	}
A:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(i+N))) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = j
	r = 262
e:
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = r
	Fn1511(m, l2, h - -64, l3)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn11309(m, l1, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
c:
	O = K - 1
	if O != 0 {
		g = g - 24
		K = O
		goto w
	}
	goto k
x:
	if o == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if L == 0 {
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ag == 0 {
		goto c
	}
	goto y
z:
	base.MemoryCopy(m, N, q, i)
	goto A
}
func Fn2354(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, f, b, E, F, G, t, l, H, n, I, o, J, p, q, K int32
	var u, L, v, w, N, O, x, P, Q, R, e, r, S, c, d, T int32
	var U, V, i, W, X, j, Y, y, z, A, B, Z, aa, ab, g, ac int32
	var C, k, ad, ae, D, af, h int32
	s = 0
	f = m.G0
	b = f + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f + -4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f + -16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f + -8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f + -12
	F = Fn9565(m, E, 9288688, f+-48)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != -1 {
		goto g
	}
h:
	m.G0 = b - -64
	return
a:
	return
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(K) < 64 {
		v = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 64
	u = 2
	Fn8929(m, 0, u, 8518263, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = u
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	goto h
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	N = *(*int32)(unsafe.Add(a, uint32(w)+12))
	O = *(*int32)(unsafe.Add(a, uint32(b)+48))
	x = Fn2355(m, f+-24, w+16, N, v, 0, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2345(m, x, Q, 9139163)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if x == 0 {
		goto j
	}
	k = 2
	if e == 0 {
		h = k
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ad&64 != 0 {
		h = k
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	D = ae - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		h = k
		goto b
	}
	Fn9443(m, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = k
	goto b
i:
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	if l != 0 {
		goto k
	}
l:
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	if n != 0 {
		goto m
	}
n:
	o = *(*int32)(unsafe.Add(a, _consts[10]))
	if o != 0 {
		goto o
	}
p:
	p = 9165880
e:
	q = p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	v = q
	goto d
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if H != 0 {
		q = l
		goto q
	}
	goto l
m:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if I != 0 {
		p = n
		goto e
	}
	goto n
o:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if J != 0 {
		p = o
		goto e
	}
	goto p
j:
	if e != 0 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	g = ab
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ac&64 != 0 {
		goto s
	}
	C = 262
t:
	h = C
	goto b
r:
	r = 0
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(e+S)+16)) = uint8(r)
	c = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if c == r {
		g = r
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(T) <= uint32(d) {
		goto u
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if U&64 != 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V != 1 {
		goto f
	}
	i = Fn9495(m, c, 1, d, 24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = X & -513
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	g = i
	goto c
u:
	g = c
	goto c
f:
	j = Fn9490(m, d&-8+24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(d) < uint32(y) {
		goto v
	}
	z = y
w:
	A = z + 1
	if A != 0 {
		goto x
	}
y:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Z&64 == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	g = j
	goto c
v:
	z = d
	goto w
x:
	B = 16
	base.MemoryCopy(m, j+B, c+B, A)
	goto y
z:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aa - 1
	goto A
s:
	C = 6
	goto t
}
func Fn2530(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, as, f, u, at, v, au, av, J, K, aw, w, x, d, ax, ay int32
	var L, N, az, y, c, O, z, aA, aB, P, aC, aD, o, aE, Q, R int32
	var aF, S, p, T, aG, aH, U, A, b, aI, V, q, e, W, B, X int32
	var Y, aJ, Z, C, aa, h, i, r, s, ab, ac, aK, D, E, aL, ad int32
	var ae, af, ag, F, G, aM, ah, ai, aj, g, ak, H, al, am, aN, an int32
	var I, ao, ap, aO, aq, ar, j, k, l, n, aP int32
	t = 0
	as = m.G0
	f = as - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(u-5) <= 4294967292 {
		goto q
	}
	v = l0 + 48
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if au == 6 {
		goto r
	}
	J = 1
	K = Fn9547(m, v, J)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if K == 0 {
		aq = v
		ar = J
		goto f
	}
	w = K
s:
	x = l0 - -64
	d = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ax == 6 {
		goto t
	}
	L = 2
	N = Fn9547(m, x, L)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if N == 0 {
		aq = x
		ar = L
		goto f
	}
	y = N
u:
	c = *(*int32)(unsafe.Add(a, uint32(y)+12))
	O = 9357320
	if u == 2 {
		A = O
		goto e
	}
	z = l0 + 80
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aA == 4 {
		goto v
	}
	P = 3
	aC = Fn9553(m, z, f+12, P)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto g
	}
	j = z
	k = 0
	l = P
	n = 9
c:
	Fn9530(m, n, l, 0, k, j)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	return
q:
	Fn9529(m, 2, 4)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		j = t
		k = 0
		l = t
		n = 1
		goto c
	}
a:
	return
f:
	j = aq
	k = 4
	l = ar
	n = 9
	goto c
r:
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	w = av
	goto s
t:
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ay
	goto u
e:
	b = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if b == -2147483648 {
		goto h
	}
	if 0 <= b {
		goto w
	}
	if 0-b <= d {
		goto i
	}
h:
	Fn9538(m, 3, 9237430, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
g:
	if u != 4 {
		A = O
		goto e
	}
	o = l0 + 96
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aE != 6 {
		goto x
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if S != 0 {
		p = S
		goto j
	}
	U = 0
y:
	A = U + 16
	goto e
v:
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aB
	goto g
j:
	T = 16
	aG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aH = Fn28022(m, p+T)
	a = m.M
	if aG == aH {
		U = p
		goto y
	}
	j = o
	k = T
	l = 4
	n = 9
	goto c
x:
	Q = 4
	R = Fn9547(m, o, Q)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if R != 0 {
		p = R
		goto j
	}
	j = o
	k = 16
	l = Q
	n = 9
	goto c
i:
	V = 16
	q = y + V
	e = w + V
	W = 0
	if d == W {
		goto z
	}
	B = W
A:
	X = e + B
	Y = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	if Y < 0 {
		goto k
	}
	if Y == 13 {
		goto B
	}
C:
	Z = B + 1
	if d != Z {
		B = Z
		goto A
	}
	C = d
l:
	if C < 0 {
		goto m
	}
	if 0 <= b {
		goto D
	}
	aa = e + d
	if uint32(0-b) < uint32(c) {
		goto E
	}
	h = e
	i = aa + b
F:
	if c == 1 {
		goto G
	}
	r = h
	s = i
H:
	if uint32(r) <= uint32(s) {
		goto I
	}
	g = -1
d:
	if 0 <= g {
		goto J
	}
	ak = 0
	if c == ak {
		goto K
	}
	H = ak
L:
	al = q + H
	am = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	if am < 0 {
		goto n
	}
	if am == 13 {
		goto M
	}
N:
	an = H + 1
	if c != an {
		H = an
		goto L
	}
	I = c
o:
	if I < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	if d < b {
		goto h
	}
	goto i
m:
	ao = 0
	ap = Fn2543(m, e, d, q, c, b, ao, ao, 1, A)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if 0 <= ap {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
z:
	C = d
	goto l
k:
	C = -1
	goto l
B:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(X+1))))
	if aJ == 10 {
		goto k
	}
	goto C
p:
	g = aj
	goto d
I:
	af = 0
	if af < b {
		goto P
	}
	ag = af
Q:
	F = s
	G = s + ag - r
R:
	aM = Fn28009(m, F, q, c)
	a = m.M
	if aM == 0 {
		goto S
	}
	ah = 1
	ai = F - ah
	if uint32(r) <= uint32(ai) {
		F = ai
		G = G - ah
		goto R
	}
	aj = -1
	goto p
G:
	if uint32(i) < uint32(h) {
		goto T
	}
	ab = 0
	if ab < b {
		goto U
	}
	ac = ab
V:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	D = i
	E = i + ac - h
W:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aK == aL {
		goto X
	}
	ad = 1
	ae = D - ad
	if uint32(h) <= uint32(ae) {
		D = ae
		E = E - ad
		goto W
	}
	aj = -1
	goto p
D:
	h = e + b
	i = e + d - c
	goto F
E:
	r = e
	s = aa - c
	goto H
T:
	g = -1
	goto d
U:
	ac = b
	goto V
X:
	g = E
	goto d
P:
	ag = b
	goto Q
S:
	g = G
	goto d
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto b
K:
	I = c
	goto o
n:
	I = -1
	goto o
M:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(al+1))))
	if aN == 10 {
		goto n
	}
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ap
	goto b
}
func Fn2765(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, H, b, l, I, e, n, J, f, K, L, o, p, N, g, q int32
	var h, O, P, r, Q, R, i, S, T, s, U, V, t, u, v, w int32
	var x, y, z, A, B, W, C, X, D, Y, Z, aa, d, j, E, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, k, F, am, an, ao, ap int32
	var aq, ar, as, G, at, au, av, aw, ax int32
	_, _, _ = af, ar, av
	c = 0
	H = m.G0
	b = H - 80
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	Fn2385(m, l-16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(e-4) <= 4294967292 {
		goto e
	}
	f = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 6 {
		goto f
	}
	o = 1
	p = Fn9547(m, f, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if p != 0 {
		g = p
		goto d
	}
	v = f
	w = o
	x = 4
g:
	y = 9
	z = v
	A = x
	B = w
h:
	Fn9530(m, y, B, 0, A, z)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
a:
	return
c:
	C = l - 8
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if X != 0 {
		goto i
	}
	if q == 0 {
		goto j
	}
	if 157 <= uint32(q) {
		goto k
	}
	d = g + 16
l:
	j = 0
	E = Fn25594(m, b+36, d, j, j, j)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn25607(m, E)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	af = Fn25590(m, E)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if ae == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 3 <= uint32(ai) {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if 3 <= uint32(ak) {
		goto o
	}
	k = 0
	F = Fn25594(m, b+36, d, k, k, k)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ap = Fn23468(m, F, an, ao, b+32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ap
	ar = Fn25590(m, F)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if G <= 0 {
		goto b
	}
	Fn2381(m, G, 8924986)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[12]))
	av = Fn9987(m, au, 8924986, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
e:
	n = 1
	Fn9529(m, n, 3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	y = n
	z = c
	A = 0
	B = c
	goto h
d:
	q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if e == 1 {
		goto c
	}
	h = l0 - -64
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if O == 4 {
		goto p
	}
	r = 2
	Q = Fn9553(m, h, b+76, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		t = h
		u = r
		goto q
	}
r:
	if e != 3 {
		goto c
	}
	i = l0 + 80
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if S == 4 {
		goto s
	}
	s = 3
	U = Fn9553(m, i, b+72, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto c
	}
	t = i
	u = s
q:
	v = t
	w = u
	x = 0
	goto g
f:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	g = L
	goto d
p:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto r
s:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	goto c
i:
	D = 0
	Fn11878(m, D, 8906689, D)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156
	Fn9538(m, 1, 8518036, b+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
j:
	Z = Fn2387(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	d = Z
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn9538(m, 1, 8892172, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
n:
	Fn9538(m, 2, 9039522, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
o:
	Fn9538(m, 3, 9016772, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2871(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, U, b, V, r, s, W, k, t, X, u, Y, Z, aa, o, ab int32
	var ac, v, ad, ae, w, x, y, z, A, B, C, af, ag, ah, ai, aj int32
	var c, ak, al, D, am, an, ao, g, h, E, F, e, l, G, H, I int32
	var ap, J, aq, ar, p, K, L, N, as, O, at, au, i, d, av, aw int32
	var P, ax, Q, R, S, ay, q, az, f, aA, j, aB, T, aC int32
	n = 0
	U = m.G0
	b = U - 32
	m.G0 = b
	Fn2376(m, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(s-3) <= 4294967293 {
		goto j
	}
	k = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t != 6 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
h:
	if s == 1 {
		goto e
	}
	o = l0 - -64
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ab == 4 {
		goto l
	}
	v = 2
	ad = Fn9553(m, o, b+24, v)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto e
	}
	w = o
	x = v
	y = 9
m:
	z = w
	A = x
	B = y
	C = 0
n:
	Fn9530(m, B, A, 0, C, z)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
f:
	m.G0 = b + 32
	return
a:
	return
e:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ai = Fn2855(m, b+28, ag, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == -1 {
		goto o
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(c) <= 55295 {
		goto p
	}
	if uint32(c) <= 65535 {
		goto q
	}
	if 1114111 < uint32(c) {
		g = 3596
		goto d
	}
	if 919551 < uint32(c) {
		g = 13540
		goto d
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[13]))))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+an<<1)+uint32(_consts[14]))))
	g = c&31 + ao<<2
d:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[14]))))
	if h&8 == 0 {
		goto r
	}
	E = int32(uint32(h)>>3) & 8190
	F = int32(*(*int16)(unsafe.Add(a, uint32(E)+uint32(_consts[15]))))
	if 0 <= F {
		goto g
	}
	if ak&7 == 0 {
		goto s
	}
	if c == 73 {
		goto t
	}
	if c != 304 {
		goto g
	}
	d = 105
b:
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if av != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto f
j:
	Fn9529(m, 1, 2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = n
	x = n
	y = 1
	goto m
k:
	if t == 4 {
		goto v
	}
	u = 1
	Y = Fn9560(m, k, b+20, b+16, u)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto h
	}
	z = k
	A = u
	B = 9
	C = 28
	goto n
v:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	goto h
l:
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ac
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto f
c:
	d = i
	goto b
p:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[14]))))
	g = c&31 + al<<2
	goto d
q:
	if uint32(c) < 56320 {
		goto w
	}
	D = 0
x:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+D)+uint32(_consts[14]))))
	g = c&31 + am<<2
	goto d
w:
	D = 640
	goto x
r:
	if h&2 == 0 {
		i = c
		goto c
	}
	d = c + base.I32_extend16_s(h)>>7
	goto b
g:
	e = F & 65535
	if e&512 != 0 {
		i = c
		goto c
	}
	l = E + 24077218
	if e&16 != 0 {
		goto y
	}
	G = 0
z:
	if G == 0 {
		goto A
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[16]))))
	I = 0
	if e&256 == I {
		goto B
	}
	J = l + H<<2
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(J)+2)))
	p = aq<<16 | ar
C:
	if e&1024 != 0 {
		goto D
	}
	K = p
E:
	d = K + c
	goto b
s:
	if c == 73 {
		goto F
	}
	if c == 304 {
		i = c
		goto c
	}
	goto g
F:
	d = 105
	goto b
t:
	d = 305
	goto b
i:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(L)%32))^int64(int32(-1)))&e)+uint32(_consts[16]))))
	if e&256 == 0 {
		goto G
	}
	O = l + N<<2
	at = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(O)+2)))
	i = at<<16 | au
	goto c
H:
	if e&1 == 0 {
		i = c
		goto c
	}
	L = 0
	goto i
y:
	G = h & 2
	goto z
A:
	if e&2 == 0 {
		goto H
	}
	L = 1
	goto i
B:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(l+H<<1))))
	p = ap
	goto C
D:
	K = I - p
	goto E
G:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(l+N<<1))))
	d = as
	goto b
u:
	if uint32(d) <= 127 {
		goto I
	}
	if uint32(d) <= 2047 {
		goto J
	}
	if uint32(d) <= 65535 {
		goto K
	}
	ax = int32(uint32(d)>>12)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ax)
	Q = b + 13
	R = int32(uint32(d)>>18) | -16
	S = 3
L:
	ay = int32(uint32(d)>>6)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(R)
	q = S
M:
	az = d&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b+11+q))) = uint8(az)
	f = q + 1
N:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(f+(b+11)))) = uint8(aA)
	j = Fn9464(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	T = j + 16
	if f != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(f+T))) = uint8(aC)
	goto f
I:
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(d)
	f = 1
	goto N
J:
	aw = int32(uint32(d)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(aw)
	q = 1
	goto M
K:
	P = 12
	Q = b + P
	R = int32(uint32(d)>>(uint(P)%32)) | -32
	S = 2
	goto L
O:
	base.MemoryCopy(m, T, b+11, f)
	goto P
}
func Fn3242(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, c, z, A, p, B, d, q, C, D, E, e, F, G int32
	var H, f, g, h, r, I, i, s, J, K, L, N, j, t, O, u int32
	var v, w, P, x, Q, y, k, R, S, T, l int32
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(n) < uint32(l2) {
		goto d
	}
e:
	return 0
d:
	o = n
f:
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(b) <= 127 {
		goto g
	}
	if b != 8364 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == F {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = 128
	*(*uint8)(unsafe.Add(a, uint32(G+e))) = uint8(H)
a:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = T + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	if uint32(l) < uint32(l2) {
		o = l
		goto f
	}
	goto e
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != z {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 1
		A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*uint8)(unsafe.Add(a, uint32(A+c))) = uint8(b)
		goto a
	}
	return 15
j:
	if 65510 < uint32(b) {
		goto b
	}
	if uint32(b) <= 40891 {
		goto k
	}
	if uint32(b) < 57344 {
		goto b
	}
	if b == 65510 {
		goto b
	}
	f = 25405872
	g = -114688
c:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g+(f+b<<1)))))
	if h != 65535 {
		goto l
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(I) < uint32(i+s) {
		goto n
	}
	if i != 0 {
		goto o
	}
p:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K + L
	goto a
h:
	if b != 58853 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(B) < uint32(d+q) {
		goto r
	}
	if d != 0 {
		goto s
	}
t:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D + E
	goto a
q:
	return 1
r:
	return 15
s:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, C+q, p, d)
	goto t
i:
	return 15
l:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(N) < uint32(j+2) {
		goto u
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + t
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = 65535
	v = 190
	w = base.I32_div_u_s(h&u, v)
	P = w - 127
	*(*uint8)(unsafe.Add(a, uint32(O+j))) = uint8(P)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + t
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = x + Q
	k = h - w*v
	if uint32(k&u) <= 62 {
		goto v
	}
	S = k + 65
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(S)
	goto a
k:
	if uint32(b-164) < 942 {
		goto w
	}
	if uint32(b) <= 7742 {
		goto b
	}
	f = 25339568
	g = -15486
	goto c
w:
	f = 25337680
	g = -328
	goto c
m:
	return 1
n:
	return 15
o:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, J+s, r, i)
	goto p
u:
	return 15
v:
	R = k | 64
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(R)
	goto a
}
func Fn3352(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, N, n, O, o, P, p, Q, q, R, r, S, s, T, t, U int32
	var u, V, h, W, f, g, i, v, X, c, Y, j, w, Z, x, aa int32
	var y, ab, z, ac, A, ad, B, ae, C, af, D, ag, E, ah, F, G int32
	var ai, d, H, aj, ak, I, e, k, l int32
	var J, K, L int64
	if l0 == 0 {
		goto g
	}
	b = Fn3536(m, 1, 148)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if b == 0 {
		i = 3
		goto d
	}
	n = Fn2954(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	o = Fn2983(m, n, 1024)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if o != 0 {
		g = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	p = Fn2947(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	q = Fn2965(m, p, 4096, 48)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if q != 0 {
		g = q
		goto c
	}
	r = Fn2947(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	s = Fn2965(m, r, 4096, 40)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if s != 0 {
		g = s
		goto c
	}
	t = Fn2947(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	u = Fn2948(m, t, 16, 8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if u != 0 {
		g = u
		goto c
	}
	h = Fn3534(m, 16384)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	if h == 0 {
		i = 2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = J
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2510
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = 2511
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h + 16384
	g = f
c:
	i = g
d:
	if i != 0 {
		l = i
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(v)+120))
	*(*int32)(unsafe.Add(a, uint32(v)+120)) = X | 16
	c = Fn3536(m, 1, 68)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		k = 3
		goto f
	}
	if j == 0 {
		k = 9
		goto f
	}
	w = Fn2954(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	x = Fn2955(m, w, 128)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if x != 0 {
		e = x
		goto b
	}
	y = Fn2954(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	z = Fn2955(m, y, 128)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if z != 0 {
		e = z
		goto b
	}
	A = Fn2947(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	B = Fn2948(m, A, 64, 4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if B != 0 {
		e = B
		goto b
	}
	C = Fn2947(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = C
	D = Fn2948(m, C, 16, 8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if D != 0 {
		e = D
		goto b
	}
	E = Fn2947(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	F = 16
	G = Fn2948(m, E, F, F)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if G != 0 {
		e = G
		goto b
	}
	d = j
h:
	if d == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if H != 0 {
		d = H
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+144))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = aj + 1
i:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 1
	K = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2605
	ak = 256
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(ak)
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 2606
	e = I
b:
	k = e
f:
	if k != 0 {
		l = k
		goto e
	}
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 1
	l = 0
e:
	return l
g:
	return 3
a:
	return 0
}
func Fn3394(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, t, h, u, v, w, x, y, i, z, A, B, j, C, D int32
	var c, E, F, G, H, I, J, K, g, L, k, N, O, l, P, n int32
	var o, Q, R, p, S, T, d, U, V, W, q, X, Y, Z, b, aa int32
	var e, f int64
	r = m.G0
	m.G0 = r - 32
	s = m.G0
	if s < 0 {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch t {
	case 0:
		goto d
	default:
	case 9, 10, 12, 13, 32:
		goto e
	case 34:
		goto f
	case 39:
		goto g
	case 62:
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2533
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	X = *(*int32)(unsafe.Add(a, uint32(q)+44))
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = X | 4
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, Y, l1, 27)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	b = l1
b:
	aa = m.G0
	m.G0 = aa + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if H != 1 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3119(m, I, J, 14)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = *(*int32)(unsafe.Add(a, uint32(g)+44))
	k = L | 4
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = k
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if N&16 != 0 {
		goto j
	}
	Fn3370(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	P = *(*int32)(unsafe.Add(a, uint32(l)+44))
	n = l
	o = P
k:
	if o&1 != 0 {
		goto l
	}
	p = n
m:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, l0, p, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto n
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	W = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = W
	b = l2
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = *(*int32)(unsafe.Add(a, uint32(h)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = u | 4
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, v, l1, 24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if x&16 == 0 {
		goto o
	}
p:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+44)))
	if z&1 != 0 {
		goto q
	}
	j = i
r:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l0, j, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c == 0 {
		goto s
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	G = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = G
	b = l1 + 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2539
	b = l1 + 1
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2538
	b = l1 + 1
	goto b
e:
	b = l1 + 1
	goto b
a:
	return 0
o:
	Fn3370(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto p
q:
	Fn3371(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = B
	goto r
s:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if F == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
j:
	n = g
	o = k
	goto k
l:
	Fn3371(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = R
	goto m
n:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if V == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
}
func Fn3725(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, x, e, n, i, y, j, o, p, q, f, g, h, z, A, r int32
	var b, c, B, C, D, E, s, d, t, u, v, k, w int32
	if uint32(l0) <= 1119 {
		e = l0<<1 + 22086816
		goto b
	}
	if l0 == 8254 {
		f = 65662
		goto a
	}
	if uint32(l0+-8192) <= 4351 {
		e = l0<<1 + 22072672
		goto b
	}
	if uint32(l0-19968) <= 20991 {
		e = l0<<1 + 22057824
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[17]))
	if uint32(l0) < uint32(l) {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[18]))
	if uint32(x) <= uint32(l0) {
		goto e
	}
	e = (l0-l)<<1 + 22139744
b:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if n != 0 {
		j = n
		goto f
	}
i:
	if l0 <= 65292 {
		goto j
	}
	switch l0 - 65504 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
	if l0 != 65293 {
		goto n
	}
	return 8541
o:
	return 8514
g:
	return w + 11553
c:
	return k
a:
	g = 22140208
	h = 1
p:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if z == l0 {
		goto q
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(g+2))))
	if l0 == A {
		w = h
		goto g
	}
	r = h + 2
	if r != 95 {
		g = g + 4
		h = r
		goto p
	}
	b = 22140736
	c = 3
r:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if B != l0 {
		goto s
	}
	d = c - 3
d:
	t = 65535
	u = 94
	v = base.I32_div_u_s(d&t, u)
	k = (d - v*u + v<<8 + 31009) & t
	goto c
f:
	o = 65535
	p = j & o
	q = 32640
	if uint32((j+q)&o) <= uint32(q) {
		f = p
		goto a
	}
	k = p
	goto c
e:
	i = l0 - 57344
	if 1879 < uint32(i) {
		goto i
	}
	y = base.I32_div_u_s(i&65535, int32(94))
	j = y*162 + i + 32545
	goto f
h:
	f = 0
	goto a
t:
	if l0 == 8741 {
		goto o
	}
	goto h
j:
	if l0 == 0 {
		goto u
	}
	if l0 != 165 {
		goto t
	}
	f = 65628
	goto a
u:
	return l0
m:
	return 8780
l:
	return 8562
k:
	return 8561
n:
	if l0 != 65340 {
		goto h
	}
	return 8512
q:
	w = h - 1
	goto g
v:
	d = c - 1
	goto d
w:
	d = c - 2
	goto d
s:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	if l0 == C {
		goto w
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(b+4))))
	if l0 == D {
		goto v
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b+6))))
	if l0 == E {
		d = c
		goto d
	}
	s = c + 4
	if s != 379 {
		b = b + 8
		c = s
		goto r
	}
	k = f
	goto c
}
func Fn4298(m *base.Module) {
	a := m.M
	var f, E, b, F, n, G, H, I, J, K, L, N, O, o, g, p int32
	var P, q, Q, r, s, t, c, R, h, u, S, T, U, v, V, w int32
	var W, x, y, i, X, Y, z, j, d, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, A, aj, ak, al, am, an, ao, k, e, B, C, ap, l int32
	var D, aq, ar, as, at, au, av, aw, ax int32
	_, _, _, _, _, _, _, _, _ = G, K, O, R, af, aj, an, au, aw
	f = 0
	E = m.G0
	b = E - 304
	m.G0 = b
	F = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if F == 1 {
		goto j
	}
k:
	m.G0 = b + 304
	return
j:
	n = 128
	base.MemoryFill(m, b+n, int32(255), n)
	G = Fn12092(m, 0, b+128, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[20]))
	if I == 0 {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if J&1 != 0 {
		goto c
	}
	K = 25641836
	L = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = L + 1
	N = 1
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(N)
	O = 25546168
	o = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, _consts[20])) = 0
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if g != 0 {
		goto l
	}
	r = f
	s = f
m:
	if o == 0 {
		e = f
		goto d
	}
	t = b + 288
	c = o
n:
	R = 25546112
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = 0
	S = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if S&4 != 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, _consts[24]))
	W = *(*int32)(unsafe.Add(a, _consts[25]))
	x = *(*int32)(unsafe.Add(a, uint32(w+(W|h)<<2)))
	if x == -1 {
		j = u
		goto b
	}
	y = x
p:
	i = y + w
	X = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if X != h {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if Y != 0 {
		goto e
	}
	d = i
f:
	if d == 0 {
		goto g
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if Z == 4 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aa
	ab = Fn11261(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ab
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn4313(m, ad, c+8, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn10036(m, 0, d, b+256, 2, b+272)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn11805(m, b+256)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn11805(m, t)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = 25546176
	ak = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	*(*int32)(unsafe.Add(a, _consts[26])) = c
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	if al != 0 {
		e = A
		goto d
	}
	k = A
q:
	if k != 0 {
		c = k
		goto n
	}
	e = 0
d:
	if g == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, _consts[27]))
	if B != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, _consts[28])) = s
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	if C != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = g
h:
	if e != 0 {
		goto u
	}
	as = 0
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(as)
i:
	at = 0
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(at)
	au = 25641836
	av = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = av - 1
c:
	aw = Fn12092(m, 2, b, 0)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		goto k
	}
a:
	return
l:
	p = *(*int32)(unsafe.Add(a, _consts[27]))
	if p != 0 {
		goto v
	}
	q = f
w:
	*(*int32)(unsafe.Add(a, _consts[2])) = 0
	Q = *(*int32)(unsafe.Add(a, _consts[28]))
	r = q
	s = Q
	goto m
v:
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	q = P
	goto w
g:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	an = 25546176
	ao = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	*(*int32)(unsafe.Add(a, _consts[26])) = c
	k = am
	goto q
b:
	d = j
	goto f
o:
	T = *(*int32)(unsafe.Add(a, _consts[29]))
	if uint32(h) < uint32(T) {
		goto x
	}
y:
	d = 0
	goto f
x:
	U = *(*int32)(unsafe.Add(a, _consts[24]))
	v = U + h<<4
	V = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if V != 0 {
		j = v
		goto b
	}
	goto y
z:
	j = u
	goto b
e:
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if z != -1 {
		y = z
		goto p
	}
	goto z
r:
	*(*int32)(unsafe.Add(a, uint32(B))) = r
	goto s
t:
	Fn9979(m, C, g)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto h
u:
	l = e
A:
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if D != 0 {
		l = D
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = l
	*(*int32)(unsafe.Add(a, _consts[20])) = e
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if aq != 1 {
		goto i
	}
	ar = 1
	*(*uint8)(unsafe.Add(a, _consts[32])) = uint8(ar)
	goto i
}
func Fn4332(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, O, b, P, d, w, Q, R, p, i, S, T, U, V, W, X int32
	var Y, Z, f, q, x, aa, ab, ac, y, ad, z, ae, A, B, j, af int32
	var ag, C, r, g, ah, ai, k, h, s, D, aj, ak, al, E, am, F int32
	var an, G, H, l, ao, ap, I, t, n, J, aq, e, ar, as, at, au int32
	var av, K, aw, ax, c, u, v, ay, az, aA, L, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, N, aR, aS int32
	_ = aB
	o = 0
	O = m.G0
	b = O - 96
	m.G0 = b
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if P == o {
		goto e
	}
	if l1 != 0 {
		goto p
	}
	d = l0 + 32
q:
	w = Fn11258(m, 25546608, d, 5)
	a = m.M
	if w == 0 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	p = R
s:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if p != 0 {
		goto t
	}
	i = 9156029
u:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+36))
	if T == 0 {
		goto b
	}
	U = Fn11261(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	Fn9597(m, b+80, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+36))
	m.T0[Y].(func(*base.Module, int32, int32, int32))(m, l0, l1, b+80)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	q = 1
	x = 0
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aa&4 != 0 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z+(ae|q)<<2)))
	if A == -1 {
		r = x
		goto c
	}
	B = A
w:
	j = B + z
	af = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if af != q {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if ag != 0 {
		goto f
	}
	g = j
g:
	if g == 0 {
		k = o
		goto h
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ah != 4 {
		k = o
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	k = ai
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	s = 2
	D = 0
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aj&4 != 0 {
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	G = *(*int32)(unsafe.Add(a, uint32(F+(an|s)<<2)))
	if G == -1 {
		t = D
		goto d
	}
	H = G
y:
	l = H + F
	ao = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ao != s {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ap != 0 {
		goto i
	}
	n = l
j:
	if n == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	aq = *(*int32)(unsafe.Add(a, uint32(J)+12))
	e = Fn9500(m, J+16, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if k == 0 {
		goto k
	}
	if e == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	as = Fn11854(m, 0, 8569130, b+32)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = as
	u = e
	v = 1
l:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if ay == 1 {
		goto z
	}
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	if aA != 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, _consts[33]))
	aB = Fn9574(m, b - -64, L)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, _consts[34]))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9656(m, aD, aE, 8849590, 7, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, _consts[34]))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9657(m, aG, aH, 8867211, 4, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if aJ != 0 {
		goto A
	}
B:
	Fn10011(m, b - -64)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
m:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if aN != 0 {
		goto C
	}
n:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aP&64 != 0 {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	N = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto o
	}
	Fn9443(m, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
o:
	if v == 0 {
		goto e
	}
	Fn9443(m, u)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
e:
	m.G0 = b + 96
	return
p:
	d = l1 + 8
	goto q
r:
	p = 0
	goto s
t:
	i = p
	goto u
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	K = 0
	aw = Fn11854(m, K, 8577725, b+16)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		c = aw
		u = 0
		v = K
		goto l
	}
a:
	return
c:
	g = r
	goto g
v:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(q) < uint32(ab) {
		goto D
	}
E:
	g = 0
	goto g
D:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+16))
	y = ac + 16
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if ad != 0 {
		r = y
		goto c
	}
	goto E
F:
	r = x
	goto c
f:
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if C != -1 {
		B = C
		goto w
	}
	goto F
d:
	n = t
	goto j
x:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(s) < uint32(ak) {
		goto G
	}
H:
	n = 0
	goto j
G:
	al = *(*int32)(unsafe.Add(a, uint32(h)+16))
	E = al + 32
	am = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if am != 0 {
		t = E
		goto d
	}
	goto H
I:
	t = D
	goto d
i:
	I = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if I != -1 {
		H = I
		goto y
	}
	goto I
k:
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	au = Fn11854(m, 0, 8571650, b+48)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	c = au
	u = e
	v = 1
	goto l
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 16
	Fn8929(m, 0, 2, 8580673, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto m
A:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9651(m, L, aK, 8639572, 9, b+80)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto B
C:
	Fn11805(m, b+80)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn4630(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, d, b, D, E, F, G, H, I, J, K, L, i, N, j, O int32
	var k, l, P, n, Q, R, S, o, e, T, p, q, U, V, W, X int32
	var Y, r, Z, s, t, aa, u, v, ab, ac, ad, w, c, ae, x, af int32
	var f, ag, y, ah, ai, z, aj, g, ak, A, al, am, B, C, an int32
	h = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d + -12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + -16
	E = Fn9561(m, D, 8389299, d+-32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, _consts[36]))
	l = 0
	Fn8929(m, l, 8192, 8911708, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if k == 0 {
		goto f
	}
	n = k - 16
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	R = Fn8912(m, Q+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if e != 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	g = Fn27211(m, o, aj+16, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if g == 0 {
		goto j
	}
	if g < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
c:
	m.G0 = b - -64
	return
f:
	C = 0
	Fn11878(m, C, 8479709, C)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		goto c
	}
a:
	return
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	H = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + -16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + -12
	I = Fn9565(m, G, 8389298, d+-48)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == -1 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	i = L - 16
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if N != 0 {
		n = i
		goto g
	}
	j = 0
	Fn11878(m, j, 8916859, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
i:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch T - 4 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	}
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
	c = w
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn11880(m, 8678668, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+48))
	f = Fn27211(m, o, af+16, x)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if f == 0 {
		goto F
	}
	if f < 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto c
l:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 <= r {
		x = r
		goto d
	}
	Fn11882(m, 8915465, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
m:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = p + 16
	U = Fn28006(m, q, d+-4, 10)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	X = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if W == q+X {
		x = U
		goto d
	}
	Fn11882(m, 8915465, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
C:
	w = 8705109
	goto E
q:
	c = 8780740
	goto b
p:
	c = 8800673
	goto b
x:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	c = 8493992
	goto b
B:
	c = 8896023
	goto b
A:
	c = 8891287
	goto b
u:
	c = 8414685
	goto b
z:
	c = 8839066
	goto b
y:
	c = 8839331
	goto b
w:
	c = 8869551
	goto b
t:
	c = 8758555
	goto b
s:
	c = 8494133
	goto b
r:
	c = 8459864
	goto b
v:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	c = ad + 16
	goto b
n:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	u = t + 8
	v = aa
	goto o
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
G:
	y = Fn11718(m, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	ai = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if ai&64 != 0 {
		goto H
	}
	z = 262
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	goto c
H:
	z = 6
	goto I
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
k:
	A = Fn11718(m, g)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	am = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if am&64 != 0 {
		goto J
	}
	B = 262
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	goto c
J:
	B = 6
	goto K
}
func Fn5613(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, y, j, k, z, A, l, B, C, d, c, D, E int32
	var F, G, H, e, f, I, n, J, K, L, N, g, h, i, o, O int32
	var P, Q, R, p, S, T, q, U, V, r, W, s, X, Y, Z, t int32
	var aa, u, ab, ac int32
	var ad int64
	_ = P
	v = m.G0
	b = v - 112
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	y = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	j = 16
	*(*int32)(unsafe.Add(a, uint32(b+j))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	if x == 8 {
		goto e
	}
	k = 0
f:
	z = Fn9566(m, w, k, 8533331, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+92))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if B == 8 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 112
	return
e:
	k = l0 + j
	goto f
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	c = Fn9465(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(E)
	ad = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ad
	F = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = Fn9490(m, e&-8+24)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	n = f + 16
	if e != 0 {
		goto k
	}
l:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(e+n))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	K = Fn11261(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < N {
		goto m
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+48))
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	s = W - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11804(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	if Z == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	u = aa - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn11804(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
h:
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	d = *(*int32)(unsafe.Add(a, uint32(C-8)))
	if d != 0 {
		goto j
	}
	goto i
k:
	base.MemoryCopy(m, n, H, e)
	goto l
m:
	g = 0
	h = g
	i = g
	o = g
n:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = Fn10036(m, O+h, b+72, b+96, 2, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = *(*int32)(unsafe.Add(a, uint32(R+i)))
	S = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn9584(m, l1, p+16, S, b+96)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	q = o + 1
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if q < U {
		h = h + 16
		i = i + 4
		o = q
		goto n
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if V == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn5670(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, g, z, A, B, d, C, D, E, F, G, H, I, J, K int32
	var h, l, L, N, e, n, O, f, P, Q, R, S, o, T, U, V int32
	var W, p, X, q, Y, Z, aa, ab, c, ac, i, ad, j, ae, af, ag int32
	var ah, ai, r, aj, ak, s, al, t, am, an int32
	var u, v, w, ao, k, x int64
	y = m.G0
	b = y - 80
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 72
	A = Fn9565(m, z, 8580701, b+48)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto e
	}
	d = g - 83312
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	F = Fn5476(m, C, 0, b+68, 9038234, 8726696, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn11261(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J)+120)))
	*(*uint16)(unsafe.Add(a, uint32(g-83304))) = uint16(base.B2i32(K != 1))
	h = *(*int32)(unsafe.Add(a, uint32(g-17760)))
	l = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if l != 0 {
		goto f
	}
g:
	am = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn9443(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	m.G0 = b + 80
	return
a:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
f:
	L = *(*int32)(unsafe.Add(a, uint32(h)+8))
	N = *(*int32)(unsafe.Add(a, uint32(h)+16))
	e = N
	n = l
h:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if O == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto b
	}
	P = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	R = Fn5914(m, d, P, Q, F, 42)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R < 0 {
		goto i
	}
	c = Fn5911(m, d, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if c != 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	s = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj + s
	Fn8929(m, 0, 2, 8953700, b+s)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	t = n - 1
	if t != 0 {
		e = e + (L<<1&8 ^ 24)
		n = t
		goto h
	}
	goto g
i:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(o)+8))
	U = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 16
	Fn8929(m, 0, 1, 8953675, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if W == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	q = X - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11804(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn9443(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
j:
	u = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if 0 < u {
		goto k
	}
l:
	Fn5910(m, c, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
k:
	i = 0
	v = u
	w = 0
m:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+32))
	j = *(*int32)(unsafe.Add(a, uint32(ad+i)))
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if ae == 36 {
		goto n
	}
	k = v
o:
	x = w + 1
	if x < k {
		i = i + 4
		v = k
		w = x
		goto m
	}
	goto l
n:
	af = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Fn9598(m, l1, af, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(c)+24))
	k = ao
	goto o
}
func Fn6326(m *base.Module) int32 {
	a := m.M
	var C, c, s, D, E, F, G, H, I, J, b, K, j, L, e, k int32
	var l, N, t, n, o, p, u, v, w, q, x, r, O, P, Q, R int32
	var S, y, T, U, V, W, X, f, g, Y, Z, z, aa, h, i, ab int32
	var ac, ad, ae, af, ag, d, ah, ai, aj, ak, al, A, am, an, ao, ap int32
	var B, aq, ar, as int32
	_ = ar
	C = m.G0
	c = C - 32
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, _consts[40]))
	if s == 2 {
		goto h
	}
i:
	m.G0 = c + 32
	return base.B2i32(s == 2)
h:
	D = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if D != 10 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[42]))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if F != 7 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[43]))
	if G != 0 {
		goto e
	}
	H = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if H&1 != 0 {
		goto e
	}
	h = -1
	i = 25551768
d:
	if h != -1 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	if ab != 0 {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if ac == 0 {
		goto j
	}
	d = Fn9629(m, i, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	ai = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	Fn8929(m, 0, 2, 9245830, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ak&64 != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	A = al - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto b
	}
	Fn9443(m, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	an = *(*int32)(unsafe.Add(a, _consts[43]))
	if an == 0 {
		goto k
	}
f:
	ap = *(*int32)(unsafe.Add(a, _consts[46]))
	B = ap
l:
	aq = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ar = m.T0[aq].(func(*base.Module, int32) int32)(m, 25551652)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, _consts[40])) = 1
	goto i
e:
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	b = m.T0[J].(func(*base.Module) int32)(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[46]))
	if b == 0 {
		B = j
		goto l
	}
	L = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if L != 1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[49]))
	if e == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if k == 0 {
		goto c
	}
	if k == 4834 {
		goto c
	}
	if b != e {
		goto n
	}
o:
	O = *(*int32)(unsafe.Add(a, _consts[50]))
	P = *(*int32)(unsafe.Add(a, _consts[51]))
	Q = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, 25551652, O, b, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if S != 0 {
		goto p
	}
	y = 25551768
q:
	f = Q
	g = y
r:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Y&64 != 0 {
		h = f
		i = g
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	z = Z - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		h = f
		i = g
		goto d
	}
	Fn9443(m, b)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		h = f
		i = g
		goto d
	}
a:
	return 0
c:
	T = *(*int32)(unsafe.Add(a, _consts[50]))
	U = *(*int32)(unsafe.Add(a, _consts[51]))
	V = *(*int32)(unsafe.Add(a, uint32(j)+16))
	W = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, 25551652, T, b, U)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = W
	g = 25551768
	goto r
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l != N {
		goto c
	}
	t = 16
	n = 0
	if l == n {
		r = n
		goto g
	}
	o = b + t
	p = e + t
	u = l
s:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if v == w {
		goto t
	}
	r = v - w
g:
	if r != 0 {
		goto c
	}
	goto o
t:
	q = 1
	x = u - q
	if x != 0 {
		o = o + q
		p = p + q
		u = x
		goto s
	}
	r = n
	goto g
p:
	y = 25551848
	goto q
j:
	ad = *(*int32)(unsafe.Add(a, _consts[46]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ae
	af = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af
	Fn8929(m, 0, 2, 9245429, c+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
k:
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if ao&1 == 0 {
		goto m
	}
	goto f
	goto f
}
func Fn6525(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, s, t, u, v, w, x, y, z, A, h, B, C int32
	var D, d, c, E, e, i, F, G, H, I, j, J, k, K, L, N int32
	var O, P, Q, R, S, T, U, l, V int32
	var n, f, o, g int64
	_, _, _ = C, P, T
	p = m.G0
	b = p - 80
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 72
	r = Fn9565(m, q, 8509700, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if v != 16 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if y != 16 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(h+57) <= 32 {
		goto g
	}
	d = h + 32
	c = Fn9490(m, d&-8+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = c + 16
	i = b + 56
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	n = int64(*(*uint32)(unsafe.Add(a, uint32(b)+52)))
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	f = int64(*(*uint32)(unsafe.Add(a, uint32(b)+48)))
	if 4294967264 <= uint64(f) {
		goto c
	}
	if 4294967264 <= uint64(n) {
		goto c
	}
	j = base.I32_wrap_i64(f)
	J = *(*int32)(unsafe.Add(a, _consts[53]))
	k = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, e, e+j, 32, F, j, G, base.I32_wrap_i64(n), H, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if i != 0 {
		goto h
	}
i:
	if k != 0 {
		goto j
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if base.B2i32(uint64(g) <= uint64(base.I64_extend_i32_u(d)))&base.B2i32(18446744069414584345 < uint64(g-4294967271)) == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	l = base.I32_wrap_i64(g)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l+e))) = uint8(V)
b:
	m.G0 = b + 80
	return
a:
	return
d:
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn6481(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
e:
	w = *(*int32)(unsafe.Add(a, _consts[54]))
	Fn9541(m, w, 3, 8750201, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	z = *(*int32)(unsafe.Add(a, _consts[54]))
	Fn9541(m, z, 4, 8747667, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	B = *(*int32)(unsafe.Add(a, _consts[54]))
	C = Fn9987(m, B, 8424513, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
c:
	Fn27549(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if k != 0 {
		goto l
	}
	o = f + 32
m:
	*(*int64)(unsafe.Add(a, uint32(i))) = o
	goto i
l:
	o = 0
	goto m
j:
	Fn9443(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[54]))
	P = Fn9987(m, O, 8591181, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
k:
	Fn9443(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[54]))
	T = Fn9987(m, S, 8424513, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6527(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, s, t, u, v, w, x, y, z, A, h, B, C int32
	var D, d, c, E, e, i, F, G, H, I, j, J, k, K, L, N int32
	var O, P, Q, R, S, T, U, l, V int32
	var n, f, o, g int64
	_, _, _ = C, P, T
	p = m.G0
	b = p - 80
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 72
	r = Fn9565(m, q, 8509700, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if v != 32 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if y != 32 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(h+57) <= 32 {
		goto g
	}
	d = h + 32
	c = Fn9490(m, d&-8+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = c + 16
	i = b + 56
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	n = int64(*(*uint32)(unsafe.Add(a, uint32(b)+52)))
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	f = int64(*(*uint32)(unsafe.Add(a, uint32(b)+48)))
	if 4294967264 <= uint64(f) {
		goto c
	}
	if 4294967264 <= uint64(n) {
		goto c
	}
	j = base.I32_wrap_i64(f)
	J = *(*int32)(unsafe.Add(a, _consts[55]))
	k = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, e, e+j, 32, F, j, G, base.I32_wrap_i64(n), H, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if i != 0 {
		goto h
	}
i:
	if k != 0 {
		goto j
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if base.B2i32(uint64(g) <= uint64(base.I64_extend_i32_u(d)))&base.B2i32(18446744069414584345 < uint64(g-4294967271)) == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	l = base.I32_wrap_i64(g)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l+e))) = uint8(V)
b:
	m.G0 = b + 80
	return
a:
	return
d:
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn6481(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
e:
	w = *(*int32)(unsafe.Add(a, _consts[54]))
	Fn9541(m, w, 3, 8750400, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	z = *(*int32)(unsafe.Add(a, _consts[54]))
	Fn9541(m, z, 4, 8748061, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	B = *(*int32)(unsafe.Add(a, _consts[54]))
	C = Fn9987(m, B, 8424513, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
c:
	Fn27549(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if k != 0 {
		goto l
	}
	o = f + 32
m:
	*(*int64)(unsafe.Add(a, uint32(i))) = o
	goto i
l:
	o = 0
	goto m
j:
	Fn9443(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[54]))
	P = Fn9987(m, O, 8591181, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
k:
	Fn9443(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[54]))
	T = Fn9987(m, S, 8424513, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7275(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, ak, l, al, N, am, O, P, an, Q, ao, s, t, u, v, ap int32
	var n, w, o, aq, ar, as, at, R, au, av, d, e, S, T, x, aw int32
	var ax, U, f, y, ay, az, aA, aB, aC, aD, V, aE, g, h, W, z int32
	var p, aF, A, B, i, X, C, Y, D, Z, E, aa, ab, ac, F, aG int32
	var ad, G, ae, af, q, aH, c, aI, aJ, aK, aL, aM, k, aN, aO, ag int32
	var aP, b, aQ, j, H, aR, I, aS, ah, aT, J, K, ai, r, aj int32
	L = 0
	ak = m.G0
	l = ak - 16
	m.G0 = l
	al = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if al != 2 {
		goto j
	}
	O = 6
	P = 9
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if an != 7 {
		goto k
	}
	Q = l0 - -64
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ao == 7 {
		goto l
	}
	s = Q
	t = P
	u = O
	v = 2
g:
	Fn9530(m, t, v, 0, u, s)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
c:
	m.G0 = l + 16
	return
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	w = *(*int32)(unsafe.Add(a, uint32(n)+24))
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if w != aq {
		goto m
	}
	if w == 0 {
		goto n
	}
	as = Fn11264(m, w)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	R = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if R == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)+8))
	av = *(*int32)(unsafe.Add(a, uint32(n)+16))
	d = 0
	e = av
	S = R
o:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if T == 0 {
		r = d
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(x) <= uint32(d) {
		r = d
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+8))
	U = ax<<1&8 ^ 24
	f = aw + d*U
	y = d
p:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if ay != 0 {
		goto q
	}
	ai = y + 1
	if x != ai {
		f = f + U
		y = ai
		goto p
	}
	r = x
f:
	aj = S - 1
	if aj != 0 {
		d = r
		e = e + (au<<1&8 ^ 24)
		S = aj
		goto o
	}
	goto c
j:
	N = 2
	Fn9529(m, N, N)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		s = L
		t = 1
		u = L
		v = 0
		goto g
	}
a:
	return
k:
	s = l0 + 48
	t = P
	u = O
	v = 1
	goto g
m:
	Fn9538(m, 1, 8505021, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
	goto c
q:
	switch T - 4 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	V = Fn11655(m, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	g = V
	h = V
t:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = int32(*(*int8)(unsafe.Add(a, uint32(h)+16)))
	if 57 < z {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if z <= 47 {
		goto u
	}
v:
	A = h + 16
	B = l + 12
	i = 0
	X = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	C = base.B2i32(X == 45)
	Y = A + C
	D = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	if base.B2i32(D == 48)&base.B2i32(2 <= uint32(p)) != 0 {
		c = i
		goto b
	}
	Z = p - C
	if 10 < Z {
		c = i
		goto b
	}
	if base.B2i32(Z == 10)&base.B2i32(51 <= D) != 0 {
		c = i
		goto b
	}
	E = D - 48
	*(*int32)(unsafe.Add(a, uint32(B))) = E
	if X == 45 {
		goto w
	}
	aa = 1
x:
	if p != aa {
		goto y
	}
	q = E
z:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aH == 45 {
		goto A
	}
	if q < 0 {
		c = i
		goto b
	}
B:
	c = 1
b:
	if c == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aJ = Fn11310(m, W, aI, f)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	k = aJ
C:
	if g == 0 {
		b = k
		goto e
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aN&64 != 0 {
		b = k
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = aO - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		b = k
		goto e
	}
	Fn9443(m, g)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	b = k
e:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aQ == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aR != 10 {
		goto D
	}
	if H != 1 {
		goto E
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if ah&65280 == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aT
	K = I
i:
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
h:
	r = y + 1
	goto f
s:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	g = 0
	h = aD
	goto t
r:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = Fn11310(m, az, aA, f)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	b = aB
	goto e
d:
	aL = Fn11293(m, W, h, f)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	k = aL
	goto C
u:
	if z != 45 {
		goto d
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if uint32((aF-58)&255) < 246 {
		goto d
	}
	goto v
w:
	aa = 2
	goto x
y:
	ab = C ^ -1 + p
	ac = E
	F = Y + 1
F:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ad = (aG - 48) & 255
	if 9 < uint32(ad) {
		c = i
		goto b
	}
	G = ac*10 + ad
	*(*int32)(unsafe.Add(a, uint32(B))) = G
	ae = 1
	af = ab - ae
	if af != 0 {
		ab = af
		ac = G
		F = F + ae
		goto F
	}
	q = G
	goto z
A:
	if q-1 < 0 {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0 - q
	goto B
D:
	J = H
	K = j
	goto i
E:
	J = H
	K = j
	goto i
}
func Fn7311(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, S, f, n, v, T, q, U, V, w, x, W, d, r, X, Y int32
	var y, Z, aa, o, z, A, B, ab, C, p, ac, ad, g, D, s, E int32
	var F, G, ae, i, j, k, H, I, J, K, af, ag, e, c, l, ah int32
	var t, L, ai, aj, ak, N, O, u, al, am, an, ao, ap, aq, ar, P int32
	var as, at, h, Q, R int32
	_ = ap
	b = 0
	S = m.G0
	f = S - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-5) <= 4294967291 {
		goto i
	}
	q = l0 + 48
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U == 6 {
		goto j
	}
	w = 1
	x = Fn9547(m, q, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if x != 0 {
		d = x
		goto g
	}
	i = q
	j = w
	k = 4
d:
	H = 9
	I = i
	J = k
	K = j
k:
	Fn9530(m, H, K, 0, J, I)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
l:
	m.G0 = f + 16
	return
b:
	l = -1
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	switch ah - 1 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	default:
	}
	Fn8925(m, d+16, 5)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
e:
	h = 0
c:
	Q = h
q:
	if Q != 0 {
		goto r
	}
	R = 3
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	goto l
t:
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	e = ag
	c = g
	goto b
i:
	v = 1
	Fn9529(m, v, 4)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		H = v
		I = b
		J = 0
		K = b
		goto k
	}
a:
	return
g:
	if n == 1 {
		e = b
		c = b
		goto b
	}
	r = l0 - -64
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if X == 4 {
		goto u
	}
	y = 2
	Z = Fn9553(m, r, f+12, y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto h
	}
	i = r
	j = y
	k = 0
	goto d
j:
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	d = V
	goto g
h:
	if uint32(n) < 3 {
		e = b
		c = b
		goto b
	}
	o = l0 + 80
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if z != 6 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if C == 0 {
		g = b
		goto f
	}
	p = C
w:
	ac = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ad = Fn28022(m, p+16)
	a = m.M
	if ac == ad {
		g = p
		goto f
	}
	i = o
	j = 3
	k = 17
	goto d
u:
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	goto h
f:
	D = 0
	if n != 4 {
		e = D
		c = g
		goto b
	}
	s = l0 + 96
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if E == 6 {
		goto t
	}
	if E == 1 {
		e = D
		c = g
		goto b
	}
	F = 4
	G = Fn9547(m, s, F)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if G != 0 {
		e = G
		c = g
		goto b
	}
	i = s
	j = F
	k = 5
	goto d
v:
	if z == 1 {
		g = b
		goto f
	}
	A = 3
	B = Fn9547(m, o, A)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if B != 0 {
		p = B
		goto w
	}
	i = o
	j = A
	k = 17
	goto d
p:
	P = *(*int32)(unsafe.Add(a, _consts[56]))
	if P == 0 {
		h = l
		goto c
	}
	m.T0[P].(func(*base.Module, int32, int32))(m, d+16, -1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto e
o:
	if c != 0 {
		goto x
	}
	N = 0
y:
	O = 0
	u = Fn9269(m, N, 9005980, 8, O, O)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if u == 0 {
		h = l
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = Fn9245(m, u, d+16, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn9235(m, u, 3)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if an == ar {
		goto e
	}
	h = l
	goto c
n:
	Fn11882(m, 8762164, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Q = -1
	goto q
m:
	if c == 0 {
		h = l
		goto c
	}
	t = 16
	if e != 0 {
		goto z
	}
	L = 0
A:
	ai = Fn7677(m, c+t, 8849314, d+t, L, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto e
	}
	h = l
	goto c
z:
	L = e + t
	goto A
x:
	N = c + 16
	goto y
r:
	R = 2
	goto s
}
func Fn7532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, ag, c, L, ah, ai, N, aj, q, ak, al, h, am, k, r, s int32
	var t, O, P, an, ao, ap, Q, aq, u, R, S, T, U, ar, v, V int32
	var as, at, e, au, av, f, aw, l, n, w, ax, W, x, y, z, X int32
	var Y, Z, A, aa, B, o, p, C, ay, ab, D, E, F, ac, ad, ae int32
	var G, af, H, I, J, az, aA, i, g, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, d, aO, aP, K, aQ, aR, aS, aT, aU, aV int32
	var aW, j int32
	_, _ = aQ, aU
	b = 0
	ag = m.G0
	c = ag - 608
	m.G0 = c
	L = 8625881
	if l4 == b {
		h = b
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	ai = Fn28022(m, L)
	a = m.M
	N = Fn11258(m, ah, L, ai)
	a = m.M
	if N == 0 {
		h = b
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	q = Fn11258(m, aj, 8512929, 16)
	a = m.M
	if q == 0 {
		h = b
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	switch ak - 1 {
	case 0:
		h = b
		goto c
	default:
		k = b
	case 5:
		goto k
	}
l:
	if k == 0 {
		goto m
	}
	at = Fn28022(m, l1)
	a = m.M
	e = Fn8080(m, k, l1, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if e == 0 {
		j = b
		goto d
	}
	av = Fn28022(m, l2)
	a = m.M
	f = Fn8080(m, k, l2, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if f != 0 {
		goto n
	}
	Fn8081(m, e)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
o:
	j = 0
d:
	m.G0 = c + 608
	return j
c:
	am = Fn8079(m, h)
	a = m.M
	k = am
	goto l
k:
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	h = al
	goto c
m:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[27]))
	if s == r {
		v = r
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if O == 1 {
		U = t
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(P)+24)))
	if an&252 == 204 {
		goto p
	}
	u = t
	R = O
q:
	switch R - 1 {
	case 0:
		U = u
		goto f
	case 1:
		goto r
	default:
		v = r
	}
e:
	V = v
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	Fn11882(m, 8646875, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto o
f:
	ar = *(*int32)(unsafe.Add(a, uint32(U)+8))
	v = ar + 16
	goto e
r:
	S = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if S != 0 {
		goto t
	}
	T = 8676233
u:
	V = T
	goto s
p:
	ao = *(*int32)(unsafe.Add(a, _consts[57]))
	ap = *(*int32)(unsafe.Add(a, uint32(P)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(ao+ap<<2)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	u = Q
	R = aq
	goto q
t:
	T = S + 16
	goto u
a:
	return 0
n:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l == 0 {
		d = b
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		d = b
		goto b
	}
	if n != l {
		goto v
	}
w:
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if o == 0 {
		d = b
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if p == 0 {
		d = b
		goto b
	}
	if p != o {
		goto x
	}
y:
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	J = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if I == J {
		goto g
	}
	if J*I == 0 {
		goto g
	}
	if J+I != 21 {
		d = b
		goto b
	}
g:
	az = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if az == 0 {
		d = b
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aA == 0 {
		d = b
		goto b
	}
	i = 0
	g = Fn7525(m, l0, l1, i, l4, i, i, i, i)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if g == 0 {
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aE
	Fn9252(m, g, 9351929, c+80)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn7527(m, g, c+96)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if uint32(aG-400) <= 4294967195 {
		goto A
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aJ
	Fn9252(m, g, 9351951, c - -64)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn7527(m, g, c+96)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if 4294967195 < uint32(aL-300) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 96
	Fn9220(m, l0, l4, l3, 2, 1, 25, 8574851, c+48)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
h:
	d = g
b:
	Fn8081(m, e)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn8081(m, f)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	K = 0
	if d == K {
		j = K
		goto d
	}
	aQ = Fn9235(m, d, 3)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	j = K
	goto d
B:
	Fn8081(m, e)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn8081(m, f)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn9235(m, g, 3)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	j = 1
	goto d
v:
	w = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if w != ax {
		d = b
		goto b
	}
	W = 16
	x = 0
	if w == x {
		B = x
		goto i
	}
	y = l + W
	z = n + W
	X = w
C:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if Y == Z {
		goto D
	}
	B = Y - Z
i:
	if B != 0 {
		d = b
		goto b
	}
	goto w
D:
	A = 1
	aa = X - A
	if aa != 0 {
		y = y + A
		z = z + A
		X = aa
		goto C
	}
	B = x
	goto i
x:
	C = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if C != ay {
		d = b
		goto b
	}
	ab = 16
	D = 0
	if C == D {
		H = D
		goto j
	}
	E = o + ab
	F = p + ab
	ac = C
E:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ad == ae {
		goto F
	}
	H = ad - ae
j:
	if H != 0 {
		d = b
		goto b
	}
	goto y
F:
	G = 1
	af = ac - G
	if af != 0 {
		E = E + G
		F = F + G
		ac = af
		goto E
	}
	H = D
	goto j
z:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aC
	Fn9220(m, l0, l4, l3, 2, 1, 66, 9035254, c+16)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = b
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 96
	Fn9220(m, l0, l4, l3, 2, 1, 25, 8574851, c+32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn7788(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, K, b, f, q, L, r, N, O, g, P, Q, R, S, s, t int32
	var u, v, w, c, h, x, y, z, T, U, V, A, B, C, i, W int32
	var X, D, Y, Z, E, F, G, j, k, l, n, aa, ab, ac, ad, ae int32
	var d, e, af, ag, ah, ai, H, aj, ak, al, am, o, an, ao, I, ap int32
	var J, aq int32
	p = 0
	K = m.G0
	b = K - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-4) <= 4294967292 {
		goto k
	}
	r = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 9 {
		goto l
	}
m:
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	if s != 0 {
		goto n
	}
	t = 14
o:
	u = 1
	if s != 0 {
		goto p
	}
	v = 9
q:
	j = v
	k = r
	l = u
	n = t
e:
	Fn9530(m, j, l, 0, n, k)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
f:
	Fn9213(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ae < 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if e < 0 {
		goto g
	}
	if d <= e {
		goto g
	}
	af = Fn9253(m, c, d-e, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	H = af
r:
	if H == 0 {
		goto c
	}
	Fn9216(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	Fn8929(m, 0, 2, 8701618, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if -2 < ab {
		goto f
	}
	Fn9538(m, 2, 9207023, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	goto f
d:
	if C == 0 {
		goto s
	}
	goto h
i:
	j = E
	k = F
	l = G
	n = 0
	goto e
k:
	q = 1
	Fn9529(m, q, 3)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		E = q
		F = p
		G = p
		goto i
	}
a:
	return
j:
	w = 1
	c = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if f == w {
		goto h
	}
	h = l0 - -64
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if x != 4 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	A = 0
	B = V
u:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	C = A
v:
	if f != 3 {
		goto d
	}
	i = l0 + 80
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if W == 4 {
		goto w
	}
	D = 3
	Y = Fn9553(m, i, b+8, D)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto d
	}
	E = 9
	F = i
	G = D
	goto i
l:
	O = *(*int32)(unsafe.Add(a, _consts[58]))
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if O == P {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, _consts[59]))
	R = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if Q == R {
		goto j
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto m
n:
	t = 0
	goto o
p:
	v = u
	goto q
x:
	C = 0
	goto v
t:
	y = 1
	if x == y {
		A = w
		B = 0
		goto u
	}
	z = 2
	T = Fn9553(m, h, b+12, z)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto x
	}
	j = 9
	k = h
	l = z
	n = y
	goto e
w:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	goto d
c:
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = Fn9257(m, c, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if o != 0 {
		goto y
	}
	ap = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ap
	J = 6
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	Fn9216(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
g:
	if e <= d {
		goto c
	}
	ah = Fn9253(m, c, d, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	H = ah
	goto r
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if ao&64 != 0 {
		goto A
	}
	I = 262
B:
	J = I
	goto z
A:
	I = 6
	goto B
}
func Fn7838(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, j, F, o, G, H, I, v, J, w, K, L, k, c, p int32
	var g, l, h, x, q, y, z, d, r, e, s, A, t, u, N, O int32
	var P, B, n, f, Q, R, i, S, C, D, T int32
	E = m.G0
	b = E - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if F == 6 {
		k = l1
		c = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	if o&65280 != 0 {
		goto h
	}
	v = o
i:
	if v&255 == 6 {
		goto j
	}
	w = Fn9559(m, b, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if w != 0 {
		k = b
		c = w
		goto b
	}
	Fn9535(m, 1, 4, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	D = b
k:
	Fn11805(m, D)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
l:
	m.G0 = b + 16
	return
b:
	p = c + 16
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = p + g
	if g == 0 {
		d = p
		goto e
	}
	h = p
	x = g
m:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 32 < uint32(q) {
		d = h
		goto e
	}
	if q&59 == 9 {
		goto f
	}
	switch q {
	case 0, 10, 11, 12, 32:
		goto f
	default:
		d = h
	}
e:
	if d == l {
		t = d
		u = l
		goto c
	}
	r = c + g
	e = 0
n:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+e+15))))
	if 32 < uint32(s) {
		goto o
	}
	if s&59 == 9 {
		goto g
	}
	switch s {
	case 0, 10, 11, 12, 32:
		goto g
	default:
	}
o:
	if d-c-16 != e {
		goto p
	}
q:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if O&64 != 0 {
		i = c
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
	i = c
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	S = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if S&64 != 0 {
		goto r
	}
	C = 262
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	if k != b {
		goto l
	}
	D = k
	goto k
h:
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = H + 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	v = I
	goto i
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	k = b
	c = J
	goto b
a:
	return
p:
	B = r - d
	n = B + e + 16
	f = Fn9490(m, n&-8+24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	if n != 0 {
		goto t
	}
u:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(f+B+e+32))) = uint8(R)
	i = f
	goto d
c:
	if g == u-t {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, _consts[11]))
	i = N
	goto d
v:
	t = l
	u = l
	goto c
f:
	y = 1
	z = x - y
	if z != 0 {
		h = h + y
		x = z
		goto m
	}
	goto v
w:
	t = d
	u = d
	goto c
g:
	A = e - 1
	if r+A+16 != d {
		e = A
		goto n
	}
	goto w
t:
	base.MemoryCopy(m, f+16, d, n)
	goto u
r:
	C = 6
	goto s
}
func Fn7858(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, d, n, Q, o, R, p, h, S, T, q, r, U, s, t, u int32
	var v, V, c, W, X, w, x, i, y, z, A, B, C, j, D, Y int32
	var e, Z, aa, b, ab, E, ac, ad, k, F, G, g, H, I, J, ae int32
	var af, ag, ah, K, L, N, f, ai, O, aj, l, ak, al int32
	P = m.G0
	d = P - 32
	m.G0 = d
	n = 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Q != n {
		goto i
	}
	h = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S == 6 {
		goto j
	}
	q = 1
	r = Fn9547(m, h, q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if r != 0 {
		c = r
		goto c
	}
	s = q
	t = h
	u = 9
	v = 4
k:
	Fn9530(m, u, s, 0, v, t)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	return
c:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == 0 {
		goto m
	}
	x = c + 16
	i = x
n:
	y = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32((z-123)&255) < 181 {
		j = y
		goto d
	}
	A = z - 58
	if uint32(A&255) <= 38 {
		goto o
	}
p:
	B = 1
	C = i + B
	if uint32(C) < uint32(x+w) {
		i = C
		goto n
	}
	j = B
d:
	D = j
q:
	if D == 0 {
		goto r
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		goto e
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if Z != 48 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	Fn9538(m, 1, 8845478, d+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
i:
	o = 1
	Fn9529(m, o, o)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		p = 0
		s = p
		t = 0
		u = n
		v = p
		goto k
	}
a:
	return
j:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	c = T
	goto c
l:
	Fn9543(m, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
m:
	D = 1
	goto q
o:
	if base.I32_wrap_i64(int64(base.Ui64(int64(541165879423))>>(uint(base.I64_extend_i32_u(A))%64)))&1 != 0 {
		j = y
		goto d
	}
	goto p
r:
	Fn9538(m, 1, 8518490, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
e:
	b = Fn9490(m, e&-8+24)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	E = b + 16
	if e != 0 {
		goto s
	}
t:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(e+E))) = uint8(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = ad
u:
	F = b + k
	G = F + 15
	g = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	switch g - 48 {
	case 0:
		H = 57
		goto v
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		goto f
	case 17:
		goto w
	default:
	}
	if g != 97 {
		goto f
	}
w:
	H = g + 25
v:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(H)
	I = k - 1
	if I != 0 {
		k = I
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if J != 1 {
		L = J
		goto g
	}
	Fn9443(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	Fn9538(m, 1, 8845478, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
s:
	base.MemoryCopy(m, E, c+16, e)
	goto t
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	goto b
g:
	N = L - 1
	f = Fn9490(m, N&-8+24)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	O = f + 16
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = aj - 1
	if l != 0 {
		goto x
	}
y:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(O+l))) = uint8(ak)
	Fn9443(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto b
f:
	ag = g - 1
	*(*uint8)(unsafe.Add(a, uint32(F+15))) = uint8(ag)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ah != 48 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(K) <= 1 {
		goto h
	}
	L = K
	goto g
x:
	base.MemoryCopy(m, O, b+17, l)
	goto y
}
func Fn7902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, f, L, o, N, O, P, t, Q, u, v, R, S, g, h int32
	var i, T, p, U, V, W, w, X, x, y, Y, Z, c, j, k, aa int32
	var q, ab, ac, ad, z, ae, A, af, ag, l, n, ah, ai, B, C, D int32
	var E, F, aj, ak, G, d, e, H, I, J, al, r, s, am, an int32
	K = m.G0
	b = K - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if L == 6 {
		g = l1
		h = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	if o&65280 != 0 {
		goto g
	}
	t = o
h:
	if t&255 == 6 {
		goto i
	}
	u = b + 32
	v = Fn9559(m, u, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if v != 0 {
		g = u
		h = v
		goto b
	}
	Fn9535(m, 1, 4, b+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	H = b + 32
	I = l2
	J = l3
j:
	Fn11805(m, H)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	r = I
	s = J
k:
	if b+16 == r {
		goto l
	}
m:
	if s == b {
		goto n
	}
f:
	m.G0 = b + 48
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if T == 6 {
		c = l2
		j = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	if p&65280 != 0 {
		goto o
	}
	w = p
p:
	if w&255 == 6 {
		goto q
	}
	x = b + 16
	y = Fn9559(m, x, 2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if y != 0 {
		c = x
		j = y
		goto c
	}
	Fn9535(m, 2, 4, b+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = b + 16
	e = l3
d:
	if g != b+32 {
		r = d
		s = e
		goto k
	}
	H = g
	I = d
	J = e
	goto j
g:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = O + 1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	t = P
	goto h
i:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	g = b + 32
	h = Q
	goto b
a:
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if aa == 6 {
		l = l3
		n = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	if q&65280 != 0 {
		goto r
	}
	z = q
s:
	if z&255 == 6 {
		goto t
	}
	A = Fn9559(m, b, 3)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if A != 0 {
		l = b
		n = A
		goto e
	}
	Fn9535(m, 3, 4, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = c
	e = b
	goto d
o:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	w = W
	goto p
q:
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = b + 16
	j = X
	goto c
e:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ah == 0 {
		goto u
	}
	B = 16
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	D = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(C) < uint32(D) {
		goto v
	}
	E = D
w:
	F = Fn7897(m, h, j+B, n+B, E)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	ak = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ak&64 != 0 {
		goto x
	}
	G = 262
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	d = c
	e = l
	goto d
r:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	z = ad
	goto s
t:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	l = b
	n = ae
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	ai = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ai
	d = c
	e = l
	goto d
v:
	E = C
	goto w
x:
	G = 6
	goto y
l:
	Fn11805(m, r)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto m
n:
	Fn11805(m, s)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn7952(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, b, w, x, N, o, O, p, P, y, z, Q, R, A, B, C int32
	var D, S, T, f, q, r, U, V, W, E, g, s, h, i, t, F int32
	var G, u, j, k, d, c, l, v, n, X, Y, H, Z, aa, e, ab int32
	var ac, I, J, K, ad, ae, af, ag, ah int32
	L = m.G0
	b = L - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(w-3) <= 4294967293 {
		goto g
	}
	o = l0 + 48
	if w == 1 {
		goto h
	}
	p = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 4 {
		goto i
	}
	z = 2
	Q = Fn9553(m, p, b+12, z)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto j
	}
	A = 9
	B = p
	C = z
k:
	D = 0
	Fn9530(m, A, C, D, D, B)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
l:
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	if f&-3 != 0 {
		goto c
	}
	s = g + 16
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if base.B2i32(i != 32)&base.B2i32(4 < uint32((i-9)&255)) != 0 {
		goto m
	}
	if h == 0 {
		goto n
	}
	t = h
	F = s
o:
	G = 1
	u = t - G
	j = F + G
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(k != 32)&base.B2i32(4 < uint32((k-9)&255)) != 0 {
		d = k
		c = u
		l = j
		goto d
	}
	if t != 1 {
		t = u
		F = j
		goto o
	}
	d = k
	c = u
	l = j
d:
	if uint32(c) < 3 {
		goto c
	}
	v = base.B2i32((d-43)&253 == 0)
	n = l + v
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if X != 48 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if Y|32 != 98 {
		goto c
	}
	if d != 45 {
		goto p
	}
	e = Fn9490(m, c-1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = 45
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ac)
	I = c - 2
	J = I - v
	if J != 0 {
		goto q
	}
r:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(e+I))) = uint8(K)
	ad = Fn28007(m, e, K, 2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	Fn9443(m, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
e:
	if r&255 == 4 {
		goto s
	}
	V = Fn11642(m, o, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	E = V
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	goto b
f:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if q != 6 {
		r = q
		goto e
	}
	if f != 10 {
		goto l
	}
	r = q
	goto e
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = T
	goto f
g:
	x = 1
	Fn9529(m, x, 2)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		A = x
		B = 0
		C = 0
		goto k
	}
a:
	return
h:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	r = O
	goto e
i:
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	f = y
	goto f
s:
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	E = U
	goto t
c:
	ag = Fn28007(m, g+16, 0, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag
	goto b
m:
	d = i
	c = h
	l = s
	goto d
n:
	d = i
	c = h
	l = s
	goto d
p:
	H = 2
	Z = Fn28007(m, n+H, 0, H)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	goto b
q:
	base.MemoryCopy(m, e+v, n+2, J)
	goto r
}
func Fn8053(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, O, d, P, Q, k, l, R, n, e, S, T, o, p, U int32
	var q, r, f, g, h, s, t, u, V, v, w, W, X, Y, x, Z int32
	var aa, b, c, ab, ac, ad, y, ae, af, z, ag, A, ah, ai, B, aj int32
	var ak, C, al, am, an, D, ao, E, F, G, H, I, J, K, L, N int32
	var ap int32
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&-2 != 2 {
		goto l
	}
	d = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P == 6 {
		goto m
	}
	k = 1
	l = Fn9547(m, d, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if l == 0 {
		E = d
		F = k
		goto c
	}
	n = l
n:
	e = l0 - -64
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if S == 6 {
		goto o
	}
	o = 2
	p = Fn9547(m, e, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if p == 0 {
		E = e
		F = o
		goto c
	}
	q = p
p:
	r = 16
	f = n + r
	g = q + r
	if j == 2 {
		goto d
	}
	h = l0 + 80
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if s != 6 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	w = Fn8051(m, f, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if v == 0 {
		x = w
		goto e
	}
	b = v
	c = w
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch ab - 1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
f:
	Fn9538(m, 3, 8587134, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	return
g:
	Fn9530(m, N, L, 0, J, K)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	return
l:
	Fn9529(m, 2, 3)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		J = 0
		K = i
		L = i
		N = 1
		goto g
	}
a:
	return
h:
	J = I
	K = G
	L = H
	N = 9
	goto g
c:
	G = E
	H = F
	I = 4
	goto h
m:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	n = Q
	goto n
o:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	q = T
	goto p
u:
	Z = Fn8051(m, f, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	b = u
	c = Z
	goto r
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	return
d:
	X = Fn8051(m, f, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	x = X
	goto e
q:
	if s == 1 {
		goto d
	}
	t = 3
	u = Fn9547(m, h, t)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if u != 0 {
		goto u
	}
	G = h
	H = t
	I = 5
	goto h
v:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if al == 15649 {
		goto i
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if am == 15932 {
		goto i
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if an != 25966 {
		goto f
	}
i:
	if c != 0 {
		goto w
	}
	D = 2
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	return
b:
	if c != 0 {
		goto y
	}
	C = 3
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	return
A:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if ah != 15678 {
		goto B
	}
C:
	if c == -1 {
		goto D
	}
	B = 3
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	return
j:
	if c == 1 {
		goto F
	}
	A = 2
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	return
H:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if ae != 15676 {
		goto I
	}
J:
	if c == 1 {
		goto K
	}
	z = 3
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	return
k:
	if c == -1 {
		goto M
	}
	y = 2
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	return
t:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if ad != 29804 {
		goto H
	}
	goto k
s:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch ac - 60 {
	case 0:
		goto k
	case 1:
		goto b
	case 2:
		goto j
	default:
		goto f
	}
M:
	y = 3
	goto N
O:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if ag != 29799 {
		goto A
	}
	goto j
I:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if af != 25964 {
		goto O
	}
	goto J
K:
	z = 2
	goto L
F:
	A = 3
	goto G
P:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if aj == 15677 {
		goto b
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if ak != 29029 {
		goto v
	}
	goto b
B:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if ai != 25959 {
		goto P
	}
	goto C
D:
	B = 2
	goto E
y:
	C = 2
	goto z
w:
	D = 3
	goto x
}
func Fn8124(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, U, b, p, V, q, W, X, r, s, t, u, Y, c, v, Z int32
	var aa, ab, ac, ad, ae, w, af, ag, d, ah, ai, aj, x, ak, al, e int32
	var am, an, ao, y, ap, z, aq, A, B, h, ar, as, C, j, f, at int32
	var au, av, D, aw, ax, E, ay, az, aA, F, aB, aC, k, aD, aE, aF int32
	var G, aG, aH, H, aI, I, aJ, aK, J, aL, aM, aN, aO, K, aP, aQ int32
	var l, L, aR, aS, aT, N, aU, O, aV, P, Q, i, aW, aX, R, n int32
	var g, aY, aZ, a0, S, a1, a2, a3, a4, a5, a6, T, a7, a8 int32
	_, _, _, _, _, _, _, _ = af, ak, aw, aB, aG, aP, a1, a7
	o = 0
	U = m.G0
	b = U - 144
	m.G0 = b
	p = 1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V != p {
		goto j
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X == 7 {
		goto k
	}
	r = 9
	s = l0 + 48
	t = 6
	u = 1
l:
	Fn9530(m, r, u, 0, t, s)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	m.G0 = b + 144
	return
k:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = c - 4
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if Z != 0 {
		goto m
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ah != 2 {
		goto n
	}
	e = 0
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if am&4 != 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z+(aq|e)<<2)))
	if A == -1 {
		j = e
		goto c
	}
	B = A
p:
	h = B + z
	ar = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ar != e {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if as != 0 {
		goto e
	}
	f = h
f:
	if f != 0 {
		goto q
	}
r:
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	D = 0
	aw = Fn10008(m, D, D, 8492287, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
j:
	q = 1
	Fn9529(m, q, q)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		r = p
		s = o
		t = o
		u = 0
		goto l
	}
a:
	return
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ab
	Fn11878(m, 0, 9034616, b+128)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	w = 0
	af = Fn10008(m, w, w, 8492287, b+112)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
n:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	x = 0
	ak = Fn10008(m, x, x, 8492287, b+96)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
s:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if ay != 1 {
		goto t
	}
	k = Fn11258(m, E, 8727582, 3)
	a = m.M
	if k != 0 {
		goto u
	}
v:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aF
	G = 0
	aG = Fn10008(m, G, G, 8492287, b+16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
c:
	f = j
	goto f
o:
	an = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(e) < uint32(an) {
		goto w
	}
x:
	f = 0
	goto f
w:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = ao + 0
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if ap != 0 {
		j = y
		goto c
	}
	goto x
y:
	j = e
	goto c
e:
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if C != -1 {
		B = C
		goto p
	}
	goto y
q:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if at == 7 {
		goto s
	}
	goto r
t:
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA
	F = 0
	aB = Fn10008(m, F, F, 8492287, b+80)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
z:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	aI = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(c-8)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	J = m.T0[aK].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, H+16, aI, I, I, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J
	if J == 0 {
		goto A
	}
	l = 1
	L = 0
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aR&4 != 0 {
		goto B
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(O+(aV|l)<<2)))
	if P == -1 {
		n = L
		goto d
	}
	Q = P
C:
	i = Q + O
	aW = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aW != l {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if aX != 0 {
		goto g
	}
	g = i
h:
	if g != 0 {
		goto D
	}
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	S = 0
	a1 = Fn10008(m, S, S, 8492287, b+48)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
u:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aD == 6 {
		goto z
	}
	goto v
A:
	aM = *(*int32)(unsafe.Add(a, _consts[60]))
	if aM != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO
	K = 0
	aP = Fn10008(m, K, K, 8492287, b+32)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+24))
	if a4 == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	T = 0
	a7 = Fn10008(m, T, T, 8492287, b - -64)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
d:
	g = n
	goto h
B:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(l) < uint32(aS) {
		goto F
	}
G:
	g = 0
	goto h
F:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = aT + 16
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if aU != 0 {
		n = N
		goto d
	}
	goto G
H:
	n = L
	goto d
g:
	R = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if R != -1 {
		Q = R
		goto C
	}
	goto H
D:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aY == 7 {
		goto E
	}
	goto i
	goto i
}
func Fn8423(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, W, r, e, X, Y, Z, s, aa, ab, ac, ad, b, t, ae, u int32
	var d, v, af, ag, f, ah, g, ai, w, aj, ak, h, al, i, am, x int32
	var an, y, ao, z, A, ap, aq, B, ar, C, as, D, at, n, o, au int32
	var E, F, G, H, I, J, j, K, L, av, aw, ax, ay, N, k, p int32
	var q, O, P, az, Q, aA, aB, aC, R, aD, aE, S, aF, T, aG, aH int32
	var aI, aJ, U, aK, aL, c, V int32
	l = 0
	W = m.G0
	r = 16
	e = W - r
	m.G0 = e
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	Z = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	if Y == 8 {
		goto i
	}
	s = l
j:
	aa = Fn9566(m, X, s, 9069318, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa == -1 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	b = *(*int32)(unsafe.Add(a, uint32(ad-8)))
	if b == 0 {
		goto k
	}
	u = 0
	d = -1
	if b == u {
		c = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v == 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	f = ag
m:
	if f == 0 {
		c = d
		goto a
	}
	if f == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = ah
o:
	if g == 0 {
		c = d
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch ai - 1 {
	case 0:
		z = u
		goto f
	case 1:
		goto p
	case 2:
		goto q
	default:
		c = d
	}
a:
	if c == -1 {
		goto r
	}
	V = 3
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = V
e:
	m.G0 = e + 16
	return
i:
	s = l0 + r
	goto j
b:
	return
k:
	t = 0
	Fn11878(m, t, 8490611, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto e
l:
	f = 0
	goto m
n:
	g = 0
	goto o
g:
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = Fn12685(m, az, 9214209)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if Q < 0 {
		c = d
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	R = Fn12685(m, aB, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if R < 0 {
		c = d
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	S = Fn12685(m, aE, 9156401)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if S < 0 {
		c = d
		goto a
	}
	T = Q + O + R + S
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	if aG != 0 {
		goto t
	}
	U = T
u:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn12592(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	c = U
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	O = p
	P = q
	goto g
h:
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if au == 0 {
		p = n
		q = o
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if E == 0 {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = F
	H = -1
w:
	I = H + 1
	J = *(*int32)(unsafe.Add(a, uint32(G)))
	if J != F {
		G = J
		H = I
		goto w
	}
	j = I
x:
	if j <= 0 {
		goto y
	}
	if j == 1 {
		goto z
	}
	K = j - 1
	L = K
A:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ax = Fn12685(m, av, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax == -1 {
		k = -1
		goto d
	}
	N = L - 1
	if N != 0 {
		L = N
		goto A
	}
	k = K
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	O = k + n
	P = o
	goto g
q:
	D = b + 16
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if at == 0 {
		p = l
		q = D
		goto c
	}
	n = l
	o = D
	goto h
f:
	A = Fn13196(m, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if A < 0 {
		c = d
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	B = Fn12685(m, aq, 9156401)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if B < 0 {
		c = d
		goto a
	}
	C = A + z + B
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if as == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	n = C
	o = b + 16
	goto h
p:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if w == 0 {
		goto C
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	h = ak
D:
	if h == 0 {
		c = d
		goto a
	}
	if h == 0 {
		goto E
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = al
F:
	if i == 0 {
		c = d
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if am != 2 {
		c = d
		goto a
	}
	x = 1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	y = Fn12653(m, an, x, b+28)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if y < 0 {
		c = d
		goto a
	}
	z = y
	goto f
C:
	h = 0
	goto D
E:
	i = 0
	goto F
B:
	p = C
	q = b + 16
	goto c
v:
	j = -1
	goto x
y:
	k = -1
	goto d
z:
	k = 0
	goto d
t:
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = Fn12685(m, aH, 9356698)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	U = aI + T
	goto u
r:
	V = 2
	goto s
}
func Fn9044(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, b, j, r, s, t, k, u, v, w, f, l, d, x, y, z int32
	var A, g, h, B, C, n, o, D, E, i, F, G, H, p, q, I int32
	var J, K, L, c, O, P, Q, R, S, e int32
	N = m.G0
	b = N - 8208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	if l1&1 != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	if l1&2 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
c:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = l1 & -257
	r = 4096
	s = Fn28008(m, l0, j, r)
	a = m.M
	if s != 0 {
		goto d
	}
	t = r
e:
	if t == 4096 {
		e = -3
		goto b
	}
	k = -1
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 2147483646 < uint32(u) {
		e = k
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 2147483646 < uint32(v) {
		e = k
		goto b
	}
	if uint32(2147483646-u) <= uint32(v) {
		e = k
		goto b
	}
	w = b + 8206
	if l1&4096 != 0 {
		goto f
	}
	g = l0
	h = 0
g:
	B = g + 1
	C = b + 16 + h
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if n != 92 {
		goto h
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if o != 0 {
		goto i
	}
	D = B
j:
	if o != 0 {
		goto k
	}
	E = 92
l:
	i = D
	F = E | 16384
m:
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(F)
	if 8187 < uint32(h) {
		goto n
	}
	G = i + 1
	H = b + 16 + h
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if p != 92 {
		goto o
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if q != 0 {
		goto p
	}
	I = G
q:
	if q != 0 {
		goto r
	}
	J = 92
s:
	K = I
	L = J | 16384
t:
	*(*uint16)(unsafe.Add(a, uint32(H+2))) = uint16(L)
	g = K
	h = h + 4
	goto g
b:
	m.G0 = b + 8208
	return e
d:
	t = s - l0
	goto e
a:
	O = 0
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(O)
	if l1&128 != 0 {
		goto u
	}
	R = Fn9046(m, b+16, l2, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto v
	}
	e = R
	goto b
w:
	c = d + 6
	goto a
x:
	c = d + 8
	goto a
y:
	c = d + 10
	goto a
f:
	f = l0
	l = -6
z:
	d = b + 16 + l
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if x == 0 {
		goto w
	}
	*(*uint16)(unsafe.Add(a, uint32(d+6))) = uint16(x)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if y == 0 {
		goto x
	}
	*(*uint16)(unsafe.Add(a, uint32(d+8))) = uint16(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if z == 0 {
		goto y
	}
	*(*uint16)(unsafe.Add(a, uint32(d+10))) = uint16(z)
	A = l + 6
	if uint32(A) < 8184 {
		f = f + 3
		l = A
		goto z
	}
	c = w
	goto a
h:
	if n == 0 {
		c = C
		goto a
	}
	i = B
	F = n
	goto m
i:
	D = g + 2
	goto j
k:
	E = o
	goto l
n:
	c = w
	goto a
o:
	if p != 0 {
		K = G
		L = p
		goto t
	}
	c = H + 2
	goto a
p:
	I = i + 2
	goto q
r:
	J = q
	goto s
u:
	P = Fn9045(m, b+16, l2, b)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		e = P
		goto b
	}
v:
	return 0
}
func Fn9884(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, d, x, y, z, o, A, Y, Z, aa, f, p, B, ab, C, ac int32
	var ad, ae, i, D, E, af, F, ag, G, j, ah, ai, aj, ak, q, H int32
	var al, am, an, ao, ap, aq, ar, as, g, c, at, I, au, J, K, L int32
	var r, N, av, aw, ax, h, s, O, ay, P, az, aA, aB, k, Q, R int32
	var aC, S, aD, T, l, aE, aF, aG, t, n, aH, U, u, v, aI, aJ int32
	var V, aK, aL, aM, e, aN, aO, aP, w, W, aQ, aR, aS, aT, aU, aV int32
	var b int32
	X = m.G0
	d = X - 48
	m.G0 = d
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, _consts[62]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+260))
	o = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if x == o {
		goto f
	}
	f = x
	p = y
g:
	B = *(*int32)(unsafe.Add(a, uint32(p)+264))
	ab = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if ab == f {
		goto h
	}
	i = f
	D = p
i:
	E = *(*int32)(unsafe.Add(a, uint32(D)+84))
	af = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if af != i {
		goto j
	}
	F = 16
	ag = Fn11678(m, l0+F, i, E+F, i)
	a = m.M
	if ag != 0 {
		goto k
	}
	G = 3
l:
	j = G
c:
	if j != 0 {
		goto m
	}
	switch l1 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	t = *(*int32)(unsafe.Add(a, _consts[63]))
	if t == 0 {
		goto d
	}
	n = l0 + 16
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = Fn28008(m, n, 92, aH)
	a = m.M
	if U != 0 {
		goto p
	}
	e = Fn11259(m, t, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if e == 0 {
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aO&64 != 0 {
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aP + 1
	b = e
a:
	m.G0 = d + 48
	return b
f:
	A = 16
	Y = Fn11678(m, l0+A, o, z+A, o)
	a = m.M
	if Y != 0 {
		Z = *(*int32)(unsafe.Add(a, _consts[62]))
		aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		f = aa
		p = Z
		goto g
	}
	j = 1
	goto c
h:
	C = 16
	ac = Fn11678(m, l0+C, f, B+C, f)
	a = m.M
	if ac != 0 {
		ad = *(*int32)(unsafe.Add(a, _consts[62]))
		ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		i = ae
		D = ad
		goto i
	}
	j = 2
	goto c
j:
	j = 0
	goto c
k:
	G = 0
	goto l
m:
	switch l1 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aj&64 != 0 {
		b = l0
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak + 1
	b = l0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	Fn11874(m, 64, 8826422, d+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	Fn11874(m, 64, 8826463, d+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
n:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if ar == 92 {
		goto t
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aF&64 != 0 {
		b = l0
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG + 1
	b = l0
	goto a
o:
	q = *(*int32)(unsafe.Add(a, _consts[64]))
	if q != 0 {
		goto u
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ap&64 != 0 {
		b = l0
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aq + 1
	b = l0
	goto a
u:
	H = 16
	al = *(*int32)(unsafe.Add(a, uint32(q)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = Fn11788(m, q+H, al, 9007777, 1, l0+H, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	b = an
	goto a
t:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = as - 1
	c = Fn9490(m, g&-8+24)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	I = c + 16
	if g != 0 {
		goto v
	}
w:
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(g+I))) = uint8(au)
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, _consts[62]))
	L = *(*int32)(unsafe.Add(a, uint32(K)+260))
	r = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if J == r {
		goto x
	}
	h = J
	s = K
y:
	O = *(*int32)(unsafe.Add(a, uint32(s)+264))
	ay = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if ay == h {
		goto z
	}
	k = h
	Q = s
A:
	R = *(*int32)(unsafe.Add(a, uint32(Q)+84))
	aC = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if aC != k {
		goto B
	}
	S = 16
	aD = Fn11678(m, c+S, k, R+S, k)
	a = m.M
	if aD != 0 {
		goto C
	}
	T = 3
D:
	l = T
e:
	if l == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	Fn11874(m, 64, 8826463, d)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.MemoryCopy(m, I, l0+17, g)
	goto w
x:
	N = 16
	av = Fn11678(m, c+N, r, L+N, r)
	a = m.M
	if av != 0 {
		aw = *(*int32)(unsafe.Add(a, _consts[62]))
		ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
		h = ax
		s = aw
		goto y
	}
	l = 1
	goto e
z:
	P = 16
	az = Fn11678(m, c+P, h, O+P, h)
	a = m.M
	if az != 0 {
		aA = *(*int32)(unsafe.Add(a, _consts[62]))
		aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
		k = aB
		Q = aA
		goto A
	}
	l = 2
	goto e
B:
	l = 0
	goto e
C:
	T = 0
	goto D
E:
	b = c
	goto a
d:
	w = *(*int32)(unsafe.Add(a, _consts[64]))
	if w != 0 {
		goto F
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aU&64 != 0 {
		b = l0
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aV + 1
	b = l0
	goto a
p:
	u = U - n
	v = Fn11257(m, t, n, u)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if v == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	V = 1
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aL = Fn11788(m, v+16, aJ, 9007777, V, n+u+V, aK+(u^-1))
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	b = aL
	goto a
q:
	b = e
	goto a
F:
	W = 16
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aS = Fn11788(m, w+W, aQ, 9007777, 1, l0+W, aR)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	b = aS
	goto a
}
func Fn9975(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, c, z, A, B, C, j, D, E, F, k, l, G, n, H, I int32
	var J, K, L, N, O, o, e, P, f, g, Q, d, p, R, q, S int32
	var r, T, U, V, h, s, t, b, W, i, X, Y, u, v, Z, w int32
	var x, aa, ab int32
	var ac int64
	_, _ = J, N
	y = m.G0
	c = y - 16
	m.G0 = c
	if l2 == 0 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if z != 6 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if B&64 != 0 {
		goto c
	}
	Fn9844(m, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if j == 0 {
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if D != 2 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[65]))
	F = *(*int32)(unsafe.Add(a, uint32(E+j)))
	k = F + 12
f:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if G&64 != 0 {
		goto g
	}
	n = 262
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if H == 4 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = Fn11292(m, l, L, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	o = 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if e == 0 {
		h = o
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	f = P << 1 & 8
	g = 24
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	d = Q + ((g-f)*e + f) - g
	p = e
j:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if R != 0 {
		goto k
	}
l:
	r = p - 1
	if r != 0 {
		d = d + (f - g)
		p = r
		goto j
	}
	h = o
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 11
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l2 != 0 {
		goto m
	}
	t = 104
n:
	b = Fn9441(m, t)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	i = 64
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1028
	*(*int64)(unsafe.Add(a, uint32(b))) = 940597837825
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 32
	X = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 274877906944
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if Y&i != 0 {
		goto o
	}
	u = 262
p:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	if X&64 != 0 {
		goto q
	}
	v = 262
r:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	if l2 != 0 {
		goto s
	}
	w = 0
t:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	x = Fn9649(m, l0, l1, c, 1, 0)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		ab = *(*int32)(unsafe.Add(a, uint32(x)+12))
		*(*int32)(unsafe.Add(a, uint32(x)+12)) = ab | 64
		m.G0 = c + 16
		return
	}
a:
	return
d:
	k = l0 + 312
	goto f
g:
	n = 6
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = Fn11307(m, l, I, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
u:
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+20))
	V = *(*int32)(unsafe.Add(a, uint32(U)+8))
	h = V + 1
	goto e
k:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(q)+12)))
	if S&64 != 0 {
		goto u
	}
	goto l
m:
	t = 128
	goto n
o:
	u = 6
	goto p
q:
	v = 6
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 64
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Z
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	w = b + 104
	goto t
}
func Fn10172(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, E, h, F, c, b, g, G, l, H, I, n, J, K, o, L int32
	var p, N, q, O, r, s, e, P, Q, t, R, u, v, S, w, T int32
	var x, f, U, y, i, V, z, W, A, X, Y, B, Z, aa, ab, ac int32
	var ad, j, ae, C, af, D, ag, ah, ai, d, aj int32
	_ = ab
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if F == 6 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = Fn11677(m, l0+aa, h, k)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if ae == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	D = af - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11804(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = ai
b:
	return d + 28
f:
	Fn11874(m, 1, 8663818, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = p & N & 512
	if p&64 != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O != 1 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(-25-r) < uint32(g) {
		goto f
	}
	s = g + r
	e = Fn9495(m, b, 1, s, 24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = Q & -513
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = R + 1
	if u != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t | q
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + S
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	d = l1
	goto b
g:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + G
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if H&64 != 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
	n = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if J&64 != 0 {
		d = l1
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	o = K - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		d = l1
		goto b
	}
	Fn9443(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = l1
	goto b
j:
	n = 6
	goto k
a:
	return 0
d:
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = T + g
	f = Fn9490(m, x&-8+24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	y = f + 16
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i != 0 {
		goto l
	}
m:
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = V + 1
	if z != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q | 22
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + W
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 262
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if X&64 != 0 {
		d = l1
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	B = Y - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		d = l1
		goto b
	}
	Fn9443(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = l1
	goto b
h:
	v = 16
	base.MemoryCopy(m, e+g+v, c+v, u)
	goto i
l:
	base.MemoryCopy(m, y, b+16, i)
	goto m
n:
	base.MemoryCopy(m, y+i, c+16, z)
	goto o
}
func Fn10331(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, O, P, g, Q, R, c, l, n, S, T, e, o, p, U, q int32
	var r, s, t, u, V, W, h, v, X, w, x, Y, Z, y, aa, ab int32
	var i, ac, ad, ae, b, z, af, ag, A, ah, ai, B, aj, ak, al, C int32
	var am, an, d, D, E, F, ao, j, G, ap, f, aq, H, I, J, ar int32
	var k, as, K, at, L, au, av, aw, ax int32
	var ay int64
	N = m.G0
	m.G0 = N - 32
	O = m.G0
	if O < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Q == 12 {
		goto h
	}
	c = g
i:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = l0 + l
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if S == 0 {
		goto j
	}
	e = n
k:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 8 {
		goto l
	}
	q = c
m:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + s
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if u == 0 {
		goto n
	}
	h = t
	v = u
o:
	if v&255 != 6 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	b = 0
	z = X
q:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if af == 10 {
		goto r
	}
	A = e
s:
	ah = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	B = m.T0[ai].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, z, A, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ak&64 != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	C = al - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto c
	}
	Fn9443(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
c:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if an == 0 {
		goto b
	}
	if B == 0 {
		goto b
	}
	d = B
t:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D&65280 == 0 {
		f = d
		goto d
	}
	if D&255 == 10 {
		goto u
	}
	j = d
v:
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ap + 1
	f = j
d:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0+H))) = ay
	I = H
	J = aq
w:
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = J
b:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if as == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	at = *(*int32)(unsafe.Add(a, uint32(K)))
	L = at - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11804(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
e:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = m.G0
	m.G0 = ax + 32
	return aw + 56
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	c = R
	goto i
j:
	Fn10105(m, l, l0)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		e = 25638056
		goto k
	}
a:
	return 0
p:
	i = Fn11650(m, h)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if i != 0 {
		b = i
		z = i
		goto q
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ad&6 == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = ae
	J = 0
	goto w
f:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + w
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if Y != 0 {
		goto x
	}
	Fn10105(m, w, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = 25638056
y:
	Fn10322(m, c, y, l1, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab == 0 {
		goto b
	}
	d = 25638056
	goto t
l:
	if o != 10 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if U != 8 {
		goto f
	}
	q = p + 8
	goto m
n:
	Fn10105(m, s, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	h = 25638056
	v = W
	goto o
x:
	y = x
	goto y
r:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	A = ag + 8
	goto s
u:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = E + 8
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(E)+17)))
	if ao == 0 {
		f = F
		goto d
	}
	j = F
	goto v
}
func Fn10352(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, b, o, F, G, H, p, I, q, r, s, t, J, K, L, N int32
	var c, u, v, w, x, O, P, e, Q, R, S, T, U, i, V, y int32
	var W, X, Y, Z, z, aa, j, ab, d, ac, ad, h, k, ae, A, af int32
	var f, ag, l, ah, ai, n, B, aj, g, ak, C, al, am, an, ao, D int32
	E = m.G0
	b = E - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if F != 1 {
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch G {
	case 0:
		goto i
	case 1:
		goto e
	default:
	}
c:
	s = b + 12
	t = Fn10103(m, s, o, 1, l1, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if t != 0 {
		c = t
		u = s
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if K&6 != 0 {
		goto j
	}
k:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = N
l:
	m.G0 = b + 16
	return D
f:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	x = l0 + w
	O = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if O == 0 {
		goto m
	}
	e = x
n:
	Q = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if Q&33554431 != 0 {
		goto o
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if T == 0 {
		d = c
		goto g
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if U == 10 {
		goto p
	}
	j = c
q:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	d = j
g:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ac == 10 {
		goto r
	}
	h = e
s:
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if A&65280 == 0 {
		f = d
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 1
	f = d
d:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ag == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + ai
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if B&65280 == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aj + 1
h:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	C = ak - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C == 0 {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if am&-1008 != 0 {
		goto b
	}
	Fn11215(m, g)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = ao + 56
	goto l
e:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = I + o
	r = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if r == 0 {
		goto c
	}
	c = r
	u = q + 8
	goto f
i:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = 1
	if uint32(p) < uint32(H&15-p) {
		goto c
	}
	goto e
a:
	return 0
j:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = 0
	goto k
m:
	Fn10105(m, w, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = 25638056
	goto n
o:
	R = Fn10323(m, v, c, e, b+8, 1, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = R
	goto d
p:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if V != 0 {
		goto u
	}
	z = i + 8
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if aa == 0 {
		d = z
		goto g
	}
	j = z
	goto q
u:
	y = 8
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	Y = Fn10107(m, c, e, y, int32(uint32(X)>>31), b+y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = Y
	goto d
r:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	h = ad + 8
	goto s
t:
	Fn11804(m, g)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10380(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, B, C, D, e, f, q, r, s, E, F, b, t, u, G, v int32
	var h, w, H, I, i, J, K, g, L, N, O, P, Q, R, j, x int32
	var S, T, c, k, U, V, W, X, Y, Z, d, aa, l, ab, ac, n int32
	var y, ad, ae, af, ag, o, ah, z, ai, A, aj, ak, al, am int32
	_ = Y
	p = 0
	B = m.G0
	m.G0 = B - 32
	C = m.G0
	if C < p {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + D
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if r&6 != 0 {
		goto i
	}
	switch r - 1 {
	case 0:
		goto j
	default:
		b = p
	case 7:
		goto k
	}
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if t != 8 {
		goto l
	}
	v = e
m:
	h = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(q)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	i = H + I
	J = *(*int32)(unsafe.Add(a, uint32(h)+20))
	K = *(*int32)(unsafe.Add(a, uint32(J)+36))
	g = m.T0[K].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, w, 2, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if g == 0 {
		goto n
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch N - 10 {
	case 0:
		goto o
	default:
		c = g
	case 5:
		goto p
	}
q:
	k = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if k == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if U&33554431 == 0 {
		goto f
	}
	Fn10373(m, k, c, b, l1, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = c
g:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + ac
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if y&65280 == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
b:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if af&6 == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if ah == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ai - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11804(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
d:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = m.G0
	m.G0 = am + 32
	return al + 56
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b = l0 + f
	goto c
k:
	s = l0 + f
	E = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if E != 0 {
		b = s
		goto c
	}
	Fn10105(m, f, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	b = 25638056
	goto c
j:
	b = f
	goto c
a:
	return 0
n:
	Fn10374(m, h, w, i, b, l1, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
o:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	x = j + 8
	S = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if S == 0 {
		c = x
		goto q
	}
	Fn10354(m, j, b, l1, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = x
	goto g
p:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = 1
	goto b
e:
	Fn10322(m, e, q, l1, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
r:
	Fn10099(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto e
l:
	switch t {
	case 0:
		goto r
	default:
		goto e
	case 10:
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if G != 8 {
		goto e
	}
	v = u + 8
	goto m
f:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[67])))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, c, c, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = c
	goto g
}
func Fn10384(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, e, E, h, F, G, b, H, o, I, p, J, q, c, K, L int32
	var N, f, O, P, r, Q, i, s, R, S, g, T, j, U, V, k int32
	var t, W, d, X, u, Y, v, Z, w, aa, x, y, ab, ac, l, ad int32
	var z, ae, A, af, ag, ah, n, ai, B, aj, C, ak, al, am int32
	var an int64
	D = m.G0
	e = D - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if F == 12 {
		goto h
	}
	b = h
i:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if I != 12 {
		goto j
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if K == 1 {
		goto k
	}
	if q&255 == 10 {
		goto d
	}
	f = Fn9465(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 111669149697
	an = *(*int64)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	i = f
	s = 2
l:
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if R != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	g = c
c:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if T == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + V
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	if t&65280 == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
e:
	d = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if d == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	u = X - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u == 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v == 26 {
		goto p
	}
	x = d
	y = v
q:
	if y&-1008 != 0 {
		goto b
	}
	Fn11215(m, x)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ad == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ae - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11804(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ai == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	aj = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aj - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11804(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
g:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	return am + 28
h:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	b = G
	goto i
j:
	p = 0
	Fn11878(m, p, 8491473, p)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		g = 25638056
		goto c
	}
a:
	return 0
d:
	if b == c {
		g = c
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	i = r
	s = Q + 1
	goto l
k:
	if q&255 == 10 {
		goto d
	}
	L = Fn10385(m, c, b, e+12, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = L
	goto c
m:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	goto n
o:
	Fn11804(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
p:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if Z&2 == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = w
	y = aa
	goto q
}
func Fn10514(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, J, K, q, L, N, c, O, P, Q, R, r, S, T, b, U int32
	var h, V, W, X, Y, k, Z, d, f, aa, s, t, l, ab, ac, u int32
	var v, ad, ae, af, ag, w, x, n, ah, y, z, i, A, ai, B, C int32
	var D, E, F, o, aj, p, ak, al, e, G, H, am, j, an, g, ao int32
	I = m.G0
	m.G0 = I - 32
	J = m.G0
	if J < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = Fn10051(m, 0, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + N
	if q == 0 {
		goto e
	}
	P = Fn9574(m, c, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(r)+20))
	T = *(*int32)(unsafe.Add(a, uint32(S)+64))
	b = m.T0[T].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if t == 2 {
		goto h
	}
	w = t
i:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y = n + ah + 3
	if w&255 == 1 {
		D = n
		E = x
		F = y
		goto j
	}
	z = y
	i = n
	A = x
k:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(B) < uint32(i) {
		goto l
	}
	C = i
m:
	D = i
	E = A
	F = ai + z - C
j:
	o = F << 4
	aj = *(*int32)(unsafe.Add(a, _consts[68]))
	p = *(*int32)(unsafe.Add(a, _consts[69]))
	if uint32(aj-p) < uint32(o) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = p + o
	e = p
	G = 2097928
o:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = am + 1
	j = e
c:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	g = l1 + 28
b:
	ao = m.G0
	m.G0 = ao + 32
	return g
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = O
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = R
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h != 0 {
		goto p
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	if V == 60 {
		W = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = W + 56
		goto b
	}
p:
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	if X != 0 {
		goto q
	}
	k = h<<4 + 48
	Z = *(*int32)(unsafe.Add(a, _consts[68]))
	d = *(*int32)(unsafe.Add(a, _consts[69]))
	if uint32(Z-d) < uint32(k) {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = d + k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 23145312
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	s = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	j = d
	goto c
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = Y
	goto b
r:
	f = Fn10060(m, k)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 262144
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 23145312
	j = f
	goto c
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if l&1 != 0 {
		goto s
	}
	u = l
t:
	if u != 0 {
		goto u
	}
	Fn10117(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	w = ag
	goto i
s:
	ab = *(*int32)(unsafe.Add(a, _consts[65]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+l)))
	u = ac
	goto t
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	z = v + ad + 3
	i = v
	A = ae
	goto k
l:
	C = B
	goto m
n:
	ak = Fn10060(m, o)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	e = ak
	G = 2360072
	goto o
}
func Fn10601(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, E, F, f, G, H, I, J, o, K, g, L, N, h, O, P int32
	var c, p, q, Q, R, S, b, T, U, V, r, W, X, s, t, u int32
	var Y, i, v, Z, e, aa, w, ab, ac, d, x, ad, ae, j, k, af int32
	var y, ag, ah, l, ai, z, aj, A, ak, al, am, n, an, B, ao, C int32
	var ap, aq, ar, as int32
	var at, au int64
	D = m.G0
	m.G0 = D - 32
	E = m.G0
	if E < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if G != 8 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if L == 6 {
		goto j
	}
	h = Fn11650(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if h != 0 {
		c = h
		p = h
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+P)+8)) = 0
a:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ai == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	A = aj - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11804(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
e:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if an == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ao - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11804(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
f:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = m.G0
	m.G0 = as + 32
	return ar + 28
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9523(m, f, l0+H)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = 1
		goto a
	}
b:
	return 0
d:
	q = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(o)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	b = m.T0[S].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, o, p, q, q, l0+Q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if U&64 != 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	r = V - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto c
	}
	Fn9443(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
c:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+X != b {
		goto k
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ac != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x - 1
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	af = *(*int32)(unsafe.Add(a, uint32(j)+12))
	y = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if y&65280 == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ag + 1
	goto a
j:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	c = 0
	p = N
	goto d
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s&65280 == 0 {
		e = b
		goto g
	}
	if s&255 == 10 {
		goto m
	}
	i = b
n:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = Z + 1
	e = i
g:
	at = *(*int64)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + aa
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(w))) = at
	goto a
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = t + 8
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if Y == 0 {
		e = u
		goto g
	}
	i = u
	goto n
l:
	au = *(*int64)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	Fn9486(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10607(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, J, K, e, g, o, p, q, r, s, t, L, N, O, P, u int32
	var v, Q, h, R, S, i, T, U, c, w, x, V, W, X, b, Y int32
	var Z, aa, y, ab, ac, z, A, B, ad, j, C, ae, f, af, D, ag int32
	var ah, d, E, ai, aj, k, l, ak, F, al, am, n, an, G, ao, H int32
	var ap, aq, ar, as int32
	var at, au int64
	I = m.G0
	m.G0 = I - 32
	J = m.G0
	if J < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + K
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if g == 8 {
		u = e
		goto d
	}
	if g == 10 {
		goto i
	}
	s = g
	t = e
j:
	if s == 0 {
		goto k
	}
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9523(m, t, l0+N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+P)+8)) = 1
a:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if an == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ao - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11804(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
e:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = m.G0
	m.G0 = as + 32
	return ar + 28
h:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if R == 6 {
		goto m
	}
	i = Fn11650(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if i != 0 {
		c = i
		w = i
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 0
	goto a
i:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = 8
	q = o + p
	r = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if r == p {
		u = q
		goto d
	}
	s = r
	t = q
	goto j
k:
	Fn10099(m, l0)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto l
	}
b:
	return 0
f:
	x = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(v)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	b = m.T0[X].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v, w, x, x, l0+V)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Z&64 != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	y = aa - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto c
	}
	Fn9443(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
c:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+ac != b {
		goto n
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ah != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E == 1 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E - 1
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	F = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if F&65280 == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = al + 1
	goto a
m:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	c = 0
	w = S
	goto f
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z&65280 == 0 {
		f = b
		goto g
	}
	if z&255 == 10 {
		goto p
	}
	j = b
q:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ae + 1
	f = j
g:
	at = *(*int64)(unsafe.Add(a, uint32(f)))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = l0 + af
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(D))) = at
	goto a
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	B = A + 8
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(A)+17)))
	if ad == 0 {
		f = B
		goto g
	}
	j = B
	goto q
o:
	au = *(*int64)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	Fn9486(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10778(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, d, K, g, k, s, t, u, v, w, x, L, N, O, y, P int32
	var Q, R, z, f, h, S, T, A, U, V, l, W, X, Y, b, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, B, aj, n, ak, al, C, am int32
	var c, an, o, ao, D, p, i, ap, E, aq, ar, F, G, H, q, as int32
	var r, at, au, e, I, av, j int32
	J = m.G0
	d = J - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + K
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if k == 8 {
		z = g
		goto d
	}
	if k == 10 {
		goto g
	}
	w = g
	x = k
h:
	if x != 0 {
		y = w
		goto e
	}
	Fn10099(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	if N == 0 {
		y = 25638056
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = O
b:
	m.G0 = d + 16
	return j
d:
	f = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	h = *(*int32)(unsafe.Add(a, uint32(f)+16))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = S + T
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if h == U {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	X = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+60))
	b = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, d+12, W, l+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if b == 0 {
		goto j
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if af&12 != 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ag != f {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = ah + ai
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(B))) = h
f:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aj != 2 {
		c = b
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if n&1 != 0 {
		goto k
	}
	C = n
l:
	if C != 0 {
		c = b
		goto c
	}
	Fn10117(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = b
c:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if an&16 != 0 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ao + 1
	D = o
	p = 2097928
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+44))
	E = i + ap + 3
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aq != 1 {
		goto o
	}
	H = E
p:
	q = H << 4
	as = *(*int32)(unsafe.Add(a, _consts[68]))
	r = *(*int32)(unsafe.Add(a, _consts[69]))
	if uint32(as-r) < uint32(q) {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = r + q
	e = r
	I = p
r:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = av
	j = l1 + 28
	goto b
g:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = 8
	u = s + t
	v = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if v == t {
		z = u
		goto d
	}
	w = u
	x = v
	goto h
e:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10769(m, y, P)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		R = *(*int32)(unsafe.Add(a, uint32(l0)))
		j = R
		goto b
	}
a:
	return 0
i:
	V = *(*int32)(unsafe.Add(a, uint32(A+4)))
	c = V
	goto c
j:
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	if aa == 0 {
		goto s
	}
t:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = ae
	goto b
s:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn10091(m, ab, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto t
k:
	ak = *(*int32)(unsafe.Add(a, _consts[65]))
	al = *(*int32)(unsafe.Add(a, uint32(ak+n)))
	C = al
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	D = h
	p = 0
	goto n
o:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+60))
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(F) < uint32(i) {
		goto u
	}
	G = i
v:
	H = ar + E - G
	goto p
u:
	G = F
	goto v
q:
	at = Fn10060(m, q)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	e = at
	I = p | 262144
	goto r
}
func Fn10851(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, b, x, y, z, g, A, B, C, D, h, E, F, i, d int32
	var j, G, k, H, l, I, J, n, e, K, L, N, c, o, O, p int32
	var q, P, Q, R, r, S, T, U, V, W, f, X, s, t, u, Y int32
	var Z int64
	_, _, _, _ = C, N, P, T
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, _consts[27])) = b
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
	A = *(*int32)(unsafe.Add(a, uint32(y)+56))
	m.T0[A].(func(*base.Module, int32, int32))(m, b, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 25493620
	D = *(*int32)(unsafe.Add(a, _consts[70]))
	h = D - 1
	*(*int32)(unsafe.Add(a, _consts[70])) = h
	if h == 0 {
		goto f
	}
g:
	E = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if E == 1 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, _consts[27])) = l0
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		goto j
	}
k:
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e&134479872 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = b
b:
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	if W != 0 {
		goto m
	}
	t = l1 + 28
n:
	u = t
o:
	Y = m.G0
	m.G0 = Y + 32
	return u
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, _consts[70])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto g
h:
	Fn10114(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto i
j:
	d = b + 48
	j = i
p:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	if G == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	l = H - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11804(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	n = j - 1
	if n != 0 {
		d = d + 16
		j = n
		goto p
	}
	goto k
l:
	if e&134217728 != 0 {
		goto q
	}
r:
	if e&262144 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = b
	goto b
q:
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10122(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto r
s:
	N = 25638368
	c = *(*int32)(unsafe.Add(a, _consts[71]))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[71])) = o
	Z = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, _consts[69])) = Z
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = O - c
	if p == 16384 {
		goto t
	}
	r = *(*int32)(unsafe.Add(a, _consts[72]))
	if 31 < uint32(r) {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, _consts[73]))
	if p != S {
		goto d
	}
	T = 25639492
	U = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, _consts[72])) = r + 1
	*(*int32)(unsafe.Add(a, _consts[74])) = c
	goto b
t:
	q = *(*int32)(unsafe.Add(a, _consts[75]))
	if uint32(q) <= 31 {
		goto u
	}
	Fn9443(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
u:
	P = 25639500
	Q = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int32)(unsafe.Add(a, _consts[75])) = q + 1
	*(*int32)(unsafe.Add(a, _consts[76])) = c
	goto b
d:
	Fn9443(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
m:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if X == 149 {
		t = f
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = f
	s = 25638744
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	u = s
	goto o
}
func Fn11277(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bW, b, bX, bY, au, bZ, S, b0, b1, b2, av, b3, v, aw, ax, b4 int32
	var b5, b6, ay, az, b7, b8, b9, aA, ca, cb, cc, aB, aC, cd, k, aD int32
	var ce, cf, cg, ch, ci, aE, aF, cj, aG, aH, ck, cl, T, cm, cn, aI int32
	var co, aJ, aK, cp, aL, cq, aM, U, V, aN, aO, cr, aP, J, aQ, cs int32
	var aR, aS, aT, aU, d, ct, cu, cv, cw, aV, cx, aW, aX, cy, w, x int32
	var cz, aY, K, aZ, a0, cA, cB, a1, cC, cD, cE, a2, cF, cG, L, a3 int32
	var W, cH, cI, a4, cJ, cK, cL, X, Y, a5, cM, c, e, y, cN, a6 int32
	var l, a7, Z, n, i, a8, a9, cO, cP, ba, cQ, cR, cS, bb, cT, aa int32
	var ab, bc, bd, be, z, ac, bf, bg, cU, cV, ad, bh, bi, bj, bk, ae int32
	var o, A, cW, af, bl, bm, B, cX, ag, bn, bo, ah, bp, ai, bq, j int32
	var br, C, D, f, p, bs, bt, cY, cZ, bu, c0, c1, c2, bv, c3, g int32
	var N, E, aj, bw, bx, ak, c4, by, F, c5, c6, c7, O, q, c8, bz int32
	var c9, da, bA, db, bB, h, al, dc, am, bC, bD, an, P, G, r, dd int32
	var ao, bE, bF, H, de, ap, bG, bH, aq, bI, bJ, Q, s, bK, bL, bM int32
	var ar, bN, as, bO, I, R, df, bP, t, at, bQ, bR, dg, dh, di, bS int32
	var u, dj, bT, dk, dl, bU, dm, bV int32
	var dn, do int64
	_ = b0
	bW = m.G0
	b = bW - 48
	m.G0 = b
	if l1 == 0 {
		goto a
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bX&8 != 0 {
		goto s
	}
	if l2 != 0 {
		goto t
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) <= uint32(cb) {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(l1) < 9 {
		k = 8
		goto f
	}
	if 33554433 <= uint32(l1) {
		goto u
	}
	k = int32(2) << (uint(base.I32_clz(l1-1)^31) % 32)
f:
	aD = k << 5
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ce&128 != 0 {
		goto v
	}
	ch = Fn9490(m, aD)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	aE = ch
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k
	aF = aE + k<<3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0 - k<<1
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aG = cj * 24
	if aG != 0 {
		goto x
	}
y:
	aH = aB + cc<<2
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ck&128 != 0 {
		goto z
	}
	Fn9443(m, aH)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
A:
	T = 0
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if cm == T {
		goto B
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aW = cx << 2
	aX = 0 - aW
	if aX != 0 {
		goto C
	}
D:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if x == cz {
		goto E
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if cG == 0 {
		goto F
	}
	L = 0
	a3 = T
G:
	W = L + w
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(W+16)))
	a4 = (cH | cI) << 2
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(a4+cJ)))
	*(*int32)(unsafe.Add(a, uint32(W+12))) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(cL+a4))) = L
	X = a3 + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(Y) <= uint32(X) {
		goto H
	}
	a5 = L + 24
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(W+32))))
	if cM != 0 {
		L = a5
		a3 = X
		goto G
	}
	c = Y
	e = X
	y = a5 + w
I:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if cN == 0 {
		goto J
	}
	be = *(*int32)(unsafe.Add(a, _consts[77]))
	if be == 0 {
		ai = c
		goto g
	}
	z = *(*int32)(unsafe.Add(a, _consts[78]))
	ac = 12
	bf = be * ac
	bg = bf - ac
	cU = base.I32_div_u_s(bg, ac)
	if cU&1 == 0 {
		goto K
	}
	bk = z
	ae = c
L:
	if uint32(bg) < 12 {
		ai = ae
		goto g
	}
	o = bk
	A = ae
M:
	cW = *(*int32)(unsafe.Add(a, uint32(o)))
	if l0 == cW {
		goto N
	}
	B = A
O:
	cX = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if l0 == cX {
		goto P
	}
	ah = B
Q:
	bp = o + 24
	if bp != z+bf {
		o = bp
		A = ah
		goto M
	}
	ai = ah
g:
	bq = e + 1
	if uint32(c) <= uint32(bq) {
		I = e
		goto c
	}
	j = y
	br = c
	C = bq
	D = ai
	f = e
	p = y
R:
	bs = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if bs != 0 {
		goto S
	}
	bM = j
	ar = br
	bN = D
	as = f
T:
	bO = C + 1
	if uint32(bO) < uint32(ar) {
		j = bM
		br = ar
		C = bO
		D = bN
		f = as
		p = p + 24
		goto R
	}
	I = as
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = I
	R = I
U:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if df == 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, _consts[77]))
	if bP == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[78]))
	at = 12
	bQ = bP * at
	bR = bQ - at
	dg = base.I32_div_u_s(bR, at)
	if dg&1 == 0 {
		goto V
	}
	bS = t
W:
	if uint32(bR) < 12 {
		goto a
	}
	u = bS
X:
	dj = *(*int32)(unsafe.Add(a, uint32(u)))
	if dj != l0 {
		goto h
	}
	bT = u + 4
	dk = *(*int32)(unsafe.Add(a, uint32(bT)))
	if dk != x {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = R
h:
	dl = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if dl != l0 {
		goto i
	}
	bU = u + 16
	dm = *(*int32)(unsafe.Add(a, uint32(bU)))
	if dm != x {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = R
i:
	bV = u + 24
	if bV != bQ+t {
		u = bV
		goto X
	}
a:
	m.G0 = b + 48
	return
s:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(bY) < uint32(l1) {
		goto Y
	}
Z:
	b0 = Fn11269(m, l0, l2, 0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	goto a
Y:
	if uint32(l1) < 9 {
		S = 8
		goto j
	}
	if 33554433 <= uint32(l1) {
		goto aa
	}
	S = int32(2) << (uint(base.I32_clz(l1-1)^31) % 32)
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = S
	goto Z
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	au = 0
	Fn9438(m, au, 9229820, b+32)
	a = m.M
	bZ = m.ExcPending
	if bZ == 0 {
		S = au
		goto j
	}
b:
	return
t:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) <= uint32(b2) {
		goto a
	}
	if uint32(l1) < 9 {
		v = 8
		goto k
	}
	if 33554433 <= uint32(l1) {
		goto ab
	}
	v = int32(2) << (uint(base.I32_clz(l1-1)^31) % 32)
k:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if b4&128 != 0 {
		goto ac
	}
	ay = aw << 2
	az = 4
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b8 = Fn9492(m, ax+ay, v<<(uint(az)%32)|8, b7<<(uint(az)%32)-ay)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	aA = b8
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = v
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aA - ca<<2
	goto a
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	av = 0
	Fn9438(m, av, 9229820, b)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	v = av
	goto k
ac:
	b5 = Fn9497(m, ax+aw<<2, v<<4|8)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	aA = b5
	goto ad
u:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	aC = 0
	Fn9438(m, aC, 9229820, b+16)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto b
	}
	k = aC
	goto f
v:
	cf = Fn9441(m, aD)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	aE = cf
	goto w
x:
	base.MemoryCopy(m, aF, aB, aG)
	goto y
z:
	Fn28045(m, aH)
	a = m.M
	goto A
B:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if cn&8 != 0 {
		goto a
	}
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aI
	co = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = co << 2
	aK = aI - aJ
	if aK != 0 {
		goto ae
	}
af:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aL
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if cq == aL {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[77]))
	if aM == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[78]))
	V = 12
	aN = aM * V
	aO = aN - V
	cr = base.I32_div_u_s(aO, V)
	aP = (cr + 1) & 3
	if aP != 0 {
		goto ag
	}
	aU = U
ah:
	if uint32(aO) < 36 {
		goto a
	}
	d = aU
ai:
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	if l0 == ct {
		goto aj
	}
ak:
	cu = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if l0 == cu {
		goto al
	}
am:
	cv = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if l0 == cv {
		goto an
	}
ao:
	cw = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if l0 == cw {
		goto ap
	}
aq:
	aV = d + 48
	if aV != aN+U {
		d = aV
		goto ai
	}
	goto a
ae:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryFill(m, cp+aJ, int32(255), aK)
	goto af
ag:
	J = U
	aQ = aP * 12
ar:
	cs = *(*int32)(unsafe.Add(a, uint32(J)))
	if l0 == cs {
		goto as
	}
at:
	aR = 12
	aS = J + aR
	aT = aQ - aR
	if aT != 0 {
		J = aS
		aQ = aT
		goto ar
	}
	aU = aS
	goto ah
as:
	*(*int32)(unsafe.Add(a, uint32(J+4))) = 0
	goto at
aj:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 0
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = 0
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(d+28))) = 0
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(d+40))) = 0
	goto aq
C:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryFill(m, cy+aW, int32(255), aX)
	goto D
E:
	aY = 0
	K = aY
	aZ = aY
au:
	a0 = K + w
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(a0+16)))
	a1 = (cA | cB) << 2
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(a1+cC)))
	*(*int32)(unsafe.Add(a, uint32(a0+12))) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(cE+a1))) = K
	a2 = aZ + 1
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(a2) < uint32(cF) {
		K = K + 24
		aZ = a2
		goto au
	}
	goto a
H:
	R = Y
	goto U
F:
	c = x
	e = T
	y = w
	goto I
J:
	a6 = e + 1
	if uint32(c) <= uint32(a6) {
		I = e
		goto c
	}
	l = y + 24
	a7 = c
	Z = a6
	n = e
	i = y
av:
	a8 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a8 != 0 {
		goto aw
	}
	aa = a7
	ab = n
	bc = i
ax:
	bd = Z + 1
	if uint32(bd) < uint32(aa) {
		l = l + 24
		a7 = aa
		Z = bd
		n = ab
		i = bc
		goto av
	}
	I = ab
	goto c
aw:
	dn = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(i))) = dn
	a9 = *(*int32)(unsafe.Add(a, uint32(l+16)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = a9
	cO = *(*int32)(unsafe.Add(a, uint32(l+20)))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ba = (a9 | cP) << 2
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(ba+cQ)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(cS+ba))) = n * 24
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(bb) <= uint32(n) {
		goto l
	}
	if uint32(Z) < uint32(bb) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = n
l:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aa = cT
	ab = n + 1
	bc = i + 24
	goto ax
K:
	cV = *(*int32)(unsafe.Add(a, uint32(z)))
	if l0 == cV {
		goto ay
	}
	bj = c
az:
	bk = z + 12
	ae = bj
	goto L
ay:
	ad = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(ad) < uint32(c) {
		goto aA
	}
	bh = c
aB:
	if uint32(e) < uint32(ad) {
		goto aC
	}
	bi = c
aD:
	bj = bi
	goto az
aA:
	bh = ad
	goto aB
aC:
	bi = bh
	goto aD
N:
	af = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if uint32(af) < uint32(A) {
		goto aE
	}
	bl = A
aF:
	if uint32(e) < uint32(af) {
		goto aG
	}
	bm = A
aH:
	B = bm
	goto O
aE:
	bl = af
	goto aF
aG:
	bm = bl
	goto aH
P:
	ag = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if uint32(ag) < uint32(B) {
		goto aI
	}
	bn = B
aJ:
	if uint32(e) < uint32(ag) {
		goto aK
	}
	bo = B
aL:
	ah = bo
	goto Q
aI:
	bn = ag
	goto aJ
aK:
	bo = bn
	goto aL
S:
	do = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bs
	*(*int64)(unsafe.Add(a, uint32(j))) = do
	bt = *(*int32)(unsafe.Add(a, uint32(p)+40))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bt
	cY = *(*int32)(unsafe.Add(a, uint32(p)+44))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bu = (bt | cZ) << 2
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(bu+c0)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c2+bu))) = f * 24
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(bv) <= uint32(f) {
		goto m
	}
	if uint32(C) < uint32(bv) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
m:
	if uint32(C) < uint32(D) {
		goto aM
	}
	g = *(*int32)(unsafe.Add(a, _consts[78]))
	N = 12
	E = g + N
	aj = *(*int32)(unsafe.Add(a, _consts[77]))
	bw = aj * N
	bx = g + bw
	ak = bw - N
	c4 = base.I32_div_u_s(ak, N)
	by = c4 & 1
	F = D
aN:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if c5 == 0 {
		goto n
	}
	if aj == 0 {
		goto aO
	}
	if by != 0 {
		O = g
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if c6 != l0 {
		O = E
		goto d
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if c7 != F {
		O = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	O = E
d:
	if uint32(ak) < 12 {
		goto n
	}
	q = O
aP:
	c8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if c8 != l0 {
		goto o
	}
	bz = q + 4
	c9 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if c9 != F {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = f
o:
	da = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if da != l0 {
		goto p
	}
	bA = q + 16
	db = *(*int32)(unsafe.Add(a, uint32(bA)))
	if db != F {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = f
p:
	bB = q + 24
	if bB != bx {
		q = bB
		goto aP
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aj == 0 {
		goto aQ
	}
	al = F + 1
	if by != 0 {
		an = g
		P = h
		goto q
	}
	dc = *(*int32)(unsafe.Add(a, uint32(g)))
	if dc != l0 {
		an = E
		P = h
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(am) < uint32(h) {
		goto aR
	}
	bC = h
aS:
	if uint32(am) < uint32(al) {
		goto aT
	}
	bD = bC
aU:
	an = E
	P = bD
q:
	if uint32(ak) < 12 {
		Q = h
		s = P
		goto e
	}
	G = P
	r = an
aV:
	dd = *(*int32)(unsafe.Add(a, uint32(r)))
	if l0 == dd {
		goto aW
	}
	H = G
aX:
	de = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if l0 == de {
		goto aY
	}
	aq = H
aZ:
	bI = r + 24
	if bI != bx {
		G = aq
		r = bI
		goto aV
	}
	Q = h
	s = aq
e:
	if uint32(s) <= uint32(C) {
		F = s
		goto aN
	}
	bK = Q
	bL = s
a0:
	bM = j + 24
	ar = bK
	bN = bL
	as = f + 1
	goto T
aM:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bK = c3
	bL = D
	goto a0
aO:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = bJ
	s = bJ
	goto e
aQ:
	Q = h
	s = h
	goto e
aR:
	bC = am
	goto aS
aT:
	bD = h
	goto aU
aW:
	ao = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if uint32(ao) < uint32(G) {
		goto a1
	}
	bE = G
a2:
	if uint32(ao) < uint32(al) {
		goto a3
	}
	bF = bE
a4:
	H = bF
	goto aX
a1:
	bE = ao
	goto a2
a3:
	bF = G
	goto a4
aY:
	ap = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if uint32(ap) < uint32(H) {
		goto a5
	}
	bG = H
a6:
	if uint32(ap) < uint32(al) {
		goto a7
	}
	bH = bG
a8:
	aq = bH
	goto aZ
a5:
	bG = ap
	goto a6
a7:
	bH = H
	goto a8
V:
	dh = *(*int32)(unsafe.Add(a, uint32(t)))
	if dh != l0 {
		goto r
	}
	di = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if di != x {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = R
r:
	bS = t + 12
	goto W
}
func Fn11795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, u, v, d, w, x, y, z, l, S, n, i, T, e, U, b int32
	var f, A, o, V, j, c, B, p, q, r, W, s, C, g, h, D int32
	var E, F, k, G, H, I, t, J, K, X, Y int32
	var L, Z, aa, N, O, P, ab, Q int64
	_ = U
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = R - u
	if v != 0 {
		e = v
		goto a
	}
	d = u<<2 + 16
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	x = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	if w != x {
		goto e
	}
	z = 4
	if 24 < d+z {
		d = d - z
		goto d
	}
	l = *(*int32)(unsafe.Add(a, _consts[79]))
	if l != 0 {
		goto f
	}
	n = Fn28044(m, 24)
	a = m.M
	if n == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 4294967296
	i = n
h:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 4294967296
	return i
a:
	U = base.B2i32(e < 0)
	if e < 0 {
		goto i
	}
	b = l0
j:
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 7 < f {
		goto b
	}
	A = f << 2
	o = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[79])))
	if o == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[79]))) = V
	c = o
k:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = int32(uint32(e) >> 31)
	if e < 0 {
		goto l
	}
	p = l1
m:
	q = 20
	r = p + q
	W = *(*int32)(unsafe.Add(a, uint32(p)+16))
	s = c + q
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = B
	L = 0
n:
	Z = int64(*(*uint32)(unsafe.Add(a, uint32(g+b+20))))
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(g+r))))
	N = Z - (L + aa)
	*(*uint32)(unsafe.Add(a, uint32(s+g))) = uint32(N)
	O = int64(uint64(N)>>32) & 1
	h = g + 4
	if uint32(r+h) < uint32(r+W<<2) {
		g = h
		L = O
		goto n
	}
	D = b + q + C<<2
	E = h + b
	if uint32(D) <= uint32(E+20) {
		goto o
	}
	F = s + h
	k = 0
	P = O
p:
	G = k + E
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(G+20))))
	Q = ab - P
	*(*uint32)(unsafe.Add(a, uint32(F+k))) = uint32(Q)
	H = k + 4
	if uint32(G+24) < uint32(D) {
		k = H
		P = int64(uint64(Q)>>32) & 1
		goto p
	}
	I = F + H
q:
	t = I - 4
	J = C + 1
r:
	K = J - 1
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	if X == 0 {
		t = t - 4
		J = K
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = K
	return c
e:
	if uint32(w) < uint32(x) {
		goto s
	}
	y = 1
t:
	e = y
	goto a
s:
	y = -1
	goto t
g:
	Fn11874(m, 1, 8397417, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, _consts[79])) = S
	i = l
	goto h
c:
	return 0
u:
	Fn11874(m, 1, 8397417, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	j = Fn28044(m, int32(int64(int32(4)<<(uint(f)%32))+int64(int32(20))))
	a = m.M
	if j == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = int32(1) << (uint(f) % 32)
	c = j
	goto k
i:
	b = l1
	goto j
l:
	p = l0
	goto m
o:
	I = s + h
	goto q
}
func Fn11921(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var af, b, E, F, o, p, q, ag, G, H, I, r, c, s, d, t int32
	var ah, ai, u, J, K, L, j, k, aj, ak, al, N, v, O, w, P int32
	var x, Q, y, am, f, an, ao, e, ap, R, aq, z, ar, g, as, at int32
	var au, l, S, av, T, aw, ax, ay, A, h, az, aA, aB, aC, U, aD int32
	var V, aE, n, aF, aG, aH, aI, W, aJ, X, aK, aL, aM, aN, aO, Y int32
	var aP, Z, aQ, B, aR, i, aS, aT, aU, C, aa, aV, D, aW, aX int32
	var ab, ac, ad, ae, aY, aZ, a0 int64
	_, _, _, _, _ = an, at, aB, aH, aT
	af = m.G0
	b = af - 32
	m.G0 = b
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	if l2 == 0 {
		goto d
	}
	E = b + 12
	if E != 0 {
		goto i
	}
	F = l2 + 24
j:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(F))) = o
	if o != 0 {
		goto k
	}
	p = 0
l:
	if p == 0 {
		goto d
	}
	q = p
m:
	ag = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 6 <= uint32(ag) {
		goto n
	}
o:
	N = b + 12
	if N != 0 {
		goto p
	}
	v = l2 + 24
q:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if O == 0 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto s
	}
	P = 0
t:
	x = P
u:
	if x != 0 {
		q = x
		goto m
	}
d:
	Q = 16
	y = b + Q
	am = m.G0
	f = am - Q
	m.G0 = f
	if y != 0 {
		goto v
	}
w:
	m.G0 = f + 16
	aY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	e = Fn126(m, 8557280, 14, aY, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R == 0 {
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(R)+12))
	z = aq + 6
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(z) < uint32(ar) {
		l = z
		goto e
	}
	g = z
y:
	if l1 != 0 {
		goto z
	}
	at = Fn11745(m, l0, g, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	l = g
e:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = S + av
	aw = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = aw
	ax = int32(*(*uint16)(unsafe.Add(a, _consts[81])))
	*(*uint16)(unsafe.Add(a, uint32(T)+20)) = uint16(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = l
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = A + l
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) < uint32(az) {
		goto f
	}
	if l1 != 0 {
		goto A
	}
	aB = Fn11745(m, l0, h, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
f:
	if A != 0 {
		goto B
	}
C:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = h
	n = h + 6
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n) < uint32(aF) {
		goto g
	}
	if l1 != 0 {
		goto D
	}
	aH = Fn11745(m, l0, n, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
g:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = W + aJ
	aK = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = aK
	aL = int32(*(*uint16)(unsafe.Add(a, _consts[83])))
	*(*uint16)(unsafe.Add(a, uint32(X)+20)) = uint16(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = n
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aN&64 != 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = aO - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto b
	}
	Fn9443(m, e)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Z == 0 {
		goto E
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	B = aQ + 19
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(B) < uint32(aR) {
		C = B
		goto h
	}
	i = B
F:
	if l1 != 0 {
		goto G
	}
	aT = Fn11745(m, l0, i, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	C = i
h:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	D = aa + aV
	aZ = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = a0
	aW = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(D)+31)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = C
	m.G0 = b + 32
	return
i:
	F = E
	goto j
k:
	p = o + 8
	goto l
n:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	H = 9159174
	I = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if I != 0 {
		goto H
	}
	L = H
I:
	j = L
	k = 0
c:
	aj = Fn27873(m, k)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	al = Fn27873(m, ak)
	a = m.M
	if aj-al == 0 {
		goto b
	}
	goto o
H:
	r = G + 1
	c = H
	s = 4
	d = I
J:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if t == 0 {
		j = c
		k = d
		goto c
	}
	if s == 0 {
		j = c
		k = d
		goto c
	}
	if d != t {
		goto K
	}
L:
	u = 1
	J = c + u
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if K != 0 {
		r = r + u
		c = J
		s = s - u
		d = K
		goto J
	}
	L = J
	goto I
K:
	ah = Fn27873(m, d)
	a = m.M
	ai = Fn27873(m, t)
	a = m.M
	if ah != ai {
		j = c
		k = d
		goto c
	}
	goto L
p:
	v = N
	goto q
r:
	x = 0
	goto u
s:
	P = w + 8
	goto t
v:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	an = Fn27780(m, 0, 1000, f+8)
	a = m.M
	ac = *(*int64)(unsafe.Add(a, uint32(f)+8))
	ad = 1000000000
	ae = base.I64_div_u_s(ac, ad)
	*(*int64)(unsafe.Add(a, uint32(y))) = ae
	ao = base.I32_div_u_s(base.I32_wrap_i64(ac-ae*ad), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = base.I64_extend_i32_u(ao)
	goto w
a:
	return
x:
	g = 6
	goto y
z:
	Fn11746(m, l0, g)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	l = g
	goto e
A:
	Fn11746(m, l0, h)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto f
B:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = 16
	base.MemoryCopy(m, U+aD+V, e+V, A)
	goto C
D:
	Fn11746(m, l0, n)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto g
E:
	i = 19
	goto F
G:
	Fn11746(m, l0, i)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	C = i
	goto h
}
func Fn11942(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, L, c, af, z, r, f, N, O, A, ag, B, ah, P, Q, ai int32
	var R, C, S, T, D, aj, E, h, ak, U, i, s, al, F, j, V int32
	var k, t, b, e, u, W, G, d, am, an, X, H, I, ao, ap, l int32
	var v, aq, Y, n, Z, ar, w, as, aa, o, ab, x, at, ac, p, J int32
	var ad, g, q, K, au, ae int32
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	L = *(*int32)(unsafe.Add(a, uint32(y)+76))
	if L == 0 {
		goto j
	}
k:
	return base.B2i32(L != 0)
j:
	c = Fn9501(m, l1, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto l
	}
	if c != 0 {
		goto m
	}
	ae = 0
n:
	*(*int32)(unsafe.Add(a, uint32(y)+80)) = ae
	*(*int32)(unsafe.Add(a, uint32(y)+76)) = c
	goto k
l:
	return 0
m:
	if l2 != 0 {
		goto o
	}
	D = c
p:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aj)
	E = D - c
	h = c + E
	if E == 0 {
		goto q
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ak != 47 {
		goto r
	}
	U = 1
	i = c + U
	if E == U {
		j = i
		goto d
	}
	s = i
s:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if al != 47 {
		j = s
		goto d
	}
	F = s + 1
	if uint32(F) < uint32(h) {
		s = F
		goto s
	}
	j = F
d:
	V = h - j
	if V != 0 {
		goto t
	}
u:
	k = h + (i - j)
	t = i
e:
	if uint32(t) < uint32(k) {
		goto v
	}
	K = k
w:
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(au)
	ae = K - c
	goto n
o:
	z = l2
	r = c
	f = c
x:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	O = z - 1
	if uint32(O) < 2 {
		goto a
	}
	if N != 37 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	ag = Fn27872(m, A)
	a = m.M
	if ag == 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	ah = Fn27872(m, B)
	a = m.M
	if ah == 0 {
		goto a
	}
	P = 6
	Q = 9
	ai = int32(uint32(B)>>(uint(P)%32))*Q + (B&15 | (int32(uint32(A)>>(uint(P)%32))*Q+A)<<4)
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ai)
	R = f + 2
	C = z - 3
y:
	S = 1
	T = r + S
	if C != 0 {
		z = C
		r = T
		f = R + S
		goto x
	}
	D = T
	goto p
a:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(N)
	R = f
	C = O
	goto y
q:
	k = h
	t = c
	goto e
r:
	k = h
	t = c
	goto e
t:
	base.MemoryCopy(m, i, j, V)
	goto u
v:
	b = k
	e = t
z:
	u = e
A:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if W != 47 {
		goto B
	}
	d = u
C:
	switch e ^ -1 + d {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
b:
	if W != 47 {
		goto F
	}
	if uint32(b) <= uint32(d) {
		p = d
		goto f
	}
	x = d
G:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if at != 47 {
		p = x
		goto f
	}
	ac = x + 1
	if ac != b {
		x = ac
		goto G
	}
	p = b
f:
	J = d + 1
	ad = b - p
	if ad != 0 {
		goto H
	}
I:
	g = b + (J - p)
	q = J
c:
	if uint32(q) < uint32(g) {
		b = g
		e = q
		goto z
	}
	K = g
	goto w
B:
	G = u + 1
	if uint32(G) < uint32(b) {
		u = G
		goto A
	}
	d = G
	goto C
D:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ar != 46 {
		goto b
	}
	if uint32(b) <= uint32(d) {
		o = d
		goto g
	}
	w = d
J:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if as != 47 {
		o = w
		goto g
	}
	aa = w + 1
	if aa != b {
		w = aa
		goto J
	}
	o = b
g:
	ab = b - o
	if ab != 0 {
		goto K
	}
L:
	g = b + (e - o)
	q = e
	goto c
E:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if am != 46 {
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if an != 46 {
		goto b
	}
	if uint32(e) <= uint32(c) {
		l = e
		goto h
	}
	X = e - 1
	if c != X {
		goto M
	}
N:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	l = c + base.B2i32(ap == 47)
h:
	if uint32(b) <= uint32(d) {
		n = d
		goto i
	}
	v = d
O:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aq != 47 {
		n = v
		goto i
	}
	Y = v + 1
	if Y != b {
		v = Y
		goto O
	}
	n = b
i:
	Z = b - n
	if Z != 0 {
		goto P
	}
Q:
	g = b + (l - n)
	q = l
	goto c
M:
	H = X
R:
	I = H - 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ao == 47 {
		l = H
		goto h
	}
	if c != I {
		H = I
		goto R
	}
	goto N
P:
	base.MemoryCopy(m, l, n, Z)
	goto Q
K:
	base.MemoryCopy(m, e, o, ab)
	goto L
F:
	g = b
	q = d
	goto c
H:
	base.MemoryCopy(m, J, p, ad)
	goto I
}
func Fn12249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, ab, c, ac, b, d, ad, ae, o, v, af, ag, w, h, i, D int32
	var p, E, x, ah, ai, aj, q, F, G, H, j, ak, I, y, z, al int32
	var am, an, r, s, ao, ap, aq, ar, as, at, J, K, au, A, L, N int32
	var g, k, t, av, aw, O, P, ax, ay, u, Q, e, R, S, B, az int32
	var aA, T, U, V, C, aB, W, aC, aD, aE, X, Y, l, aF, aG, Z int32
	var aa, aH, aI, n int32
	f = 0
	ab = m.G0
	c = ab - 16
	m.G0 = c
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == f {
		o = f
		goto f
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if ad&3 != 0 {
		o = f
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = ae
f:
	if o|l2 == 0 {
		n = f
		goto a
	}
	v = 0
	if d == v {
		w = v
		goto g
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if af&3 != 0 {
		w = v
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	w = ag
g:
	h = ac
	i = o
	D = f
	p = w
	E = f
o:
	x = 0
	if b == x {
		q = x
		goto h
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if ah&3 != 0 {
		q = x
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = ai - aj
h:
	F = base.B2i32(uint32(i) < 1073741824)
	if uint32(i) < 1073741824 {
		goto p
	}
	G = 1073741823
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	H = 1073741823
	if uint32(H) <= uint32(q) {
		goto r
	}
	j = q
s:
	ak = base.B2i32(uint32(j) < uint32(h))
	if uint32(j) < uint32(h) {
		goto t
	}
	I = h
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = 0
	if b == z {
		r = z
		goto i
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if al&3 != 0 {
		r = z
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = am + an
i:
	s = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(y)+24)))
	if ao&2 != 0 {
		goto v
	}
	if s == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = *(*int32)(unsafe.Add(a, uint32(y)+12))
	J = base.B2i32(l2 != 0) & F
	K = m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, at, r, c+12, p, c+8, J)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = 0
	if J&base.B2i32(K == L) == L {
		g = K
		k = A
		goto l
	}
	if A != as {
		goto w
	}
	N = 0
x:
	g = N
	k = A
l:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b == 0 {
		goto c
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if av&7 != 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(aw-O) < uint32(t) {
		goto c
	}
	P = t + O
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	ax = 0
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(ay+P))) = uint8(ax)
c:
	u = g & (g >> 31)
	switch u + 4 {
	case 0:
		T = u
		goto m
	case 1, 4:
		goto y
	case 2:
		goto z
	default:
		U = u
		V = 1
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = V
	n = U
a:
	m.G0 = c + 16
	return n
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 81
	n = u
	goto a
j:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	if b == l {
		goto d
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if aF&7 != 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(aG-Z) < uint32(l) {
		goto d
	}
	aa = l + Z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	aH = 0
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(aI+aa))) = uint8(aH)
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 1
	n = -1
	goto a
B:
	if d == 0 {
		goto b
	}
	if e == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aB&3 != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(W) < uint32(e) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W - e
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aC + e
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aD - e
b:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	X = e + aE
	if uint32(X) < uint32(e) {
		goto C
	}
	Y = X
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	n = 0
	goto a
p:
	G = i
	goto q
r:
	j = H
	goto s
t:
	I = j
	goto u
v:
	if s == 0 {
		goto j
	}
	ap = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, c+12, p, c+8)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
		g = ap
		k = ar
		goto l
	}
k:
	return 0
w:
	N = -2
	goto x
n:
	goto B
e:
	if C == 0 {
		h = h - t
		i = i - k
		D = e
		p = k + p
		E = Q
		goto o
	}
	goto n
m:
	U = T
	V = 2
	goto A
y:
	Q = t + E
	e = k + D
	if base.B2i32(ak == 0)&base.B2i32(uint32(i) <= 1073741823) != 0 {
		goto n
	}
	R = 0
	S = base.B2i32(g == -3)&base.B2i32(uint32(h) <= uint32(j)) | F&base.B2i32(R <= g)
	if S != 0 {
		goto E
	}
	B = R
F:
	if S != 0 {
		C = B
		goto e
	}
	if g != -3 {
		C = B
		goto e
	}
	az = Fn12204(m, b, 4096)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto k
	}
	if 0 <= az {
		C = 0
		goto e
	}
	T = -4
	goto m
E:
	B = 3
	goto F
C:
	Y = -1
	goto D
}
func Fn13227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dh, bj, ad, az, v, bk, u, w, ae, di, bl, aA, G, bm, bn, bo int32
	var x, U, bp, V, dj, bq, f, d, s, y, dk, dl, aB, aC, dm, dn int32
	var br, W, do, bs, bt, aD, dp, aE, bu, dq, dr, bv, bw, af, ag, ah int32
	var h, ai, H, aj, ak, ds, bx, X, dt, by, bz, aF, du, aG, bA, dv int32
	var Y, z, P, aH, bB, bC, al, dw, bD, bE, aI, bF, aJ, o, dx, dy int32
	var aK, aL, dz, dA, j, k, dB, dC, am, bG, an, bH, bI, bJ, p, bK int32
	var bL, ao, bM, bN, bO, bP, I, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var aM, bZ, b0, dD, dE, dF, dG, dH, dI, dJ, b1, b2, aN, Q, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, aO, cc, cd, dK, dL, dM, dN, dO, dP int32
	var dQ, ce, cf, aP, A, B, aQ, aR, dR, dS, dT, dU, aS, aT, dV, dW int32
	var cg, aU, J, b, ch, dX, ci, cj, ck, aV, cl, aW, K, Z, R, cm int32
	var cn, co, g, e, t, C, dY, dZ, aX, aY, d0, d1, cp, aa, d2, cq int32
	var cr, aZ, d3, a0, cs, d4, d5, ct, cu, ap, aq, ar, i, as, L, at int32
	var au, d6, cv, ab, d7, cw, cx, a1, d8, a2, cy, d9, ac, D, S, a3 int32
	var cz, cA, av, ea, cB, cC, a4, cD, a5, q, eb, ec, a6, a7, ed, ee int32
	var l, n, ef, eg, aw, cE, ax, cF, cG, cH, r, cI, cJ, ay, cK, cL int32
	var cM, cN, N, cO, cP, cQ, cR, cS, cT, cU, cV, cW, a8, cX, cY, eh int32
	var ei, ej, ek, el, em, en, cZ, c0, a9, T, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, ba, da, db, eo, ep, eq, er, es, et, eu, dc, dd, bb int32
	var E, F, bc, bd, ev, ew, ex, ey, be, bf, ez, eA, de, bg, O, c int32
	var df, eB, bh, bi, dg, eC, eD, eE, eF int32
	_, _ = dj, eD
	dh = m.G0
	bj = 16
	ad = dh - bj
	m.G0 = ad
	az = l1 + l2<<3
	v = *(*int32)(unsafe.Add(a, uint32(az-bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	u = *(*int32)(unsafe.Add(a, uint32(az-12)))
	w = *(*int32)(unsafe.Add(a, uint32(az-4)))
	if uint32(u) < uint32(w) {
		goto J
	}
	ae = w
K:
	di = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(di) < uint32(ae) {
		goto L
	}
	G = bk
M:
	if uint32(u) < uint32(w) {
		goto N
	}
	aV = u + v
	cl = w << 2
	if cl != 0 {
		goto O
	}
P:
	aW = w + aV
	if uint32(aW) <= uint32(v) {
		goto i
	}
	K = w
	Z = aW<<2 + l0 - 4
	R = aV
	cm = aW
Q:
	if K == 0 {
		goto v
	}
	if uint32(R) <= uint32(v) {
		goto v
	}
	cn = 2
	co = 4
	g = *(*int32)(unsafe.Add(a, uint32(l0+R<<(uint(cn)%32)-co)))
	e = *(*int32)(unsafe.Add(a, uint32(G+K<<(uint(cn)%32)-co)))
	t = 0
	if g == t {
		goto R
	}
	if e == 0 {
		goto S
	}
	if g == e {
		goto T
	}
	C = 1
	dY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch dY - C {
	case 0:
		goto U
	case 1:
		goto V
	case 2, 3, 6, 7:
		goto W
	default:
		i = g
		as = t
		L = t
		at = C
	case 17:
		O = C
		goto c
	}
p:
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 18 < uint32(au) {
		ac = t
		goto j
	}
	if int32(1)<<(uint(au)%32)&408 == 0 {
		goto X
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if cv != 0 {
		goto Y
	}
	cx = e
Z:
	a1 = *(*int32)(unsafe.Add(a, uint32(cx)+20))
	if a1 == 0 {
		ac = e
		goto j
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if d8 != 1 {
		ac = e
		goto j
	}
	a2 = a1
	cy = 2
aa:
	d9 = *(*int32)(unsafe.Add(a, uint32(a2)+40))
	if 0 <= d9 {
		ac = e
		goto j
	}
	D = a2
	S = cy
	a3 = e
w:
	if D == i {
		goto ab
	}
	if L < 2 {
		goto q
	}
	if S != 3 {
		goto q
	}
	cC = i
ac:
	a4 = *(*int32)(unsafe.Add(a, uint32(cC)+20))
	if a4 == 0 {
		goto q
	}
	if a4 != D {
		cC = a4
		goto ac
	}
	c = 1
a:
	if c == -2 {
		goto x
	}
	if 0 <= c {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = g
	bh = K
	bi = R - 1
y:
	dg = cm - 1
	if uint32(v) < uint32(dg) {
		K = bh
		Z = Z - 4
		R = bi
		cm = dg
		goto Q
	}
i:
	m.G0 = ad + 16
	return
ad:
	*(*int32)(unsafe.Add(a, uint32(ad))) = bl
	eC = *(*int32)(unsafe.Add(a, _consts[87]))
	eD = Fn27967(m, eC, 8540285, ad)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto z
	}
	Fn27830(m, 1)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ae = u
	goto K
L:
	bl = ae << 2
	aA = Fn28047(m, bk, bl)
	a = m.M
	if aA == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ae
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aA
	G = aA
	goto M
N:
	bm = u << 2
	if bm != 0 {
		goto ae
	}
af:
	bn = u + v
	bo = bn + w
	if uint32(bo) <= uint32(v) {
		goto i
	}
	x = 0
	U = l0 + v<<2
	bp = w + u
	V = bn
ag:
	dj = base.B2i32(uint32(u) <= uint32(x))
	if uint32(u) <= uint32(x) {
		goto A
	}
	if uint32(bo) <= uint32(V) {
		goto A
	}
	bq = 2
	f = *(*int32)(unsafe.Add(a, uint32(G+x<<(uint(bq)%32))))
	d = *(*int32)(unsafe.Add(a, uint32(l0+V<<(uint(bq)%32))))
	s = 0
	if f == s {
		goto ah
	}
	if d == 0 {
		goto ai
	}
	if f == d {
		goto aj
	}
	y = 1
	dk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch dk - y {
	case 0:
		goto ak
	case 1:
		goto al
	case 2, 3, 6, 7:
		goto am
	default:
		h = f
		ai = s
		H = s
		aj = y
	case 17:
		J = y
		goto d
	}
r:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 18 < uint32(ak) {
		Y = s
		goto k
	}
	if int32(1)<<(uint(ak)%32)&408 == 0 {
		goto an
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bx != 0 {
		goto ao
	}
	bz = d
ap:
	aF = *(*int32)(unsafe.Add(a, uint32(bz)+20))
	if aF == 0 {
		Y = d
		goto k
	}
	du = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if du != 1 {
		Y = d
		goto k
	}
	aG = aF
	bA = 2
aq:
	dv = *(*int32)(unsafe.Add(a, uint32(aG)+40))
	if 0 <= dv {
		Y = d
		goto k
	}
	z = aG
	P = bA
	aH = d
B:
	if z == h {
		goto ar
	}
	if H < 2 {
		goto s
	}
	if P != 3 {
		goto s
	}
	bE = h
as:
	aI = *(*int32)(unsafe.Add(a, uint32(bE)+20))
	if aI == 0 {
		goto s
	}
	if aI != z {
		bE = aI
		goto as
	}
	b = 1
b:
	ch = 0
	if base.B2i32(b != -2)&base.B2i32(b < ch) == ch {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = d
	ci = x
	cj = V + 1
au:
	ck = bp - 1
	if ck != 0 {
		x = ci
		U = U + 4
		bp = ck
		V = cj
		goto ag
	}
	goto i
ae:
	base.MemoryCopy(m, G, l0+v<<2, bm)
	goto af
C:
	ci = x + 1
	cj = V
	goto au
A:
	if uint32(u) <= uint32(x) {
		goto i
	}
	dX = *(*int32)(unsafe.Add(a, uint32(G+x<<2)))
	*(*int32)(unsafe.Add(a, uint32(U))) = dX
	goto C
ah:
	b = -2
	goto b
ai:
	b = -2
	goto b
aj:
	b = 0
	goto b
d:
	b = J
	goto b
e:
	dB = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if dB == k {
		goto av
	}
	dC = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if dC == k {
		goto aw
	}
	am = 0
	bG = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if bG != 0 {
		goto ax
	}
	p = am
	bK = j
ay:
	bL = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if bL != 0 {
		goto az
	}
	bP = k
	I = am
aA:
	if bP != bK {
		goto aB
	}
	if I <= p {
		aN = k
		Q = I
		goto D
	}
	bQ = (I - p) & 7
	if bQ == 0 {
		goto aC
	}
	bR = I
	bS = k
	bT = bQ
aD:
	bU = 1
	bV = bR - bU
	bW = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	bX = bT - bU
	if bX != 0 {
		bR = bV
		bS = bW
		bT = bX
		goto aD
	}
	bY = bV
	aM = bW
aE:
	if 4294967288 < uint32(p-I) {
		aN = aM
		Q = p
		goto D
	}
	bZ = bY
	b0 = aM
aF:
	dD = *(*int32)(unsafe.Add(a, uint32(b0)+20))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+20))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+20))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+20))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+20))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(dJ)+20))
	b2 = bZ - 8
	if p < b2 {
		bZ = b2
		b0 = b1
		goto aF
	}
	aN = b1
	Q = p
D:
	if p <= Q {
		aP = j
		goto E
	}
	b3 = (p - Q) & 7
	if b3 == 0 {
		goto aG
	}
	b4 = p
	b5 = j
	b6 = b3
aH:
	b7 = 1
	b8 = b4 - b7
	b9 = *(*int32)(unsafe.Add(a, uint32(b5)+20))
	ca = b6 - b7
	if ca != 0 {
		b4 = b8
		b5 = b9
		b6 = ca
		goto aH
	}
	cb = b8
	aO = b9
aI:
	if 4294967288 < uint32(Q-p) {
		aP = aO
		goto E
	}
	cc = cb
	cd = aO
aJ:
	dK = *(*int32)(unsafe.Add(a, uint32(cd)+20))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+20))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+20))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+20))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+20))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+20))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(dQ)+20))
	cf = cc - 8
	if Q < cf {
		cc = cf
		cd = ce
		goto aJ
	}
	aP = ce
E:
	A = aP
	B = aN
aK:
	aQ = *(*int32)(unsafe.Add(a, uint32(B)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if aQ == aR {
		goto aL
	}
	if aQ == 0 {
		goto aM
	}
	if aR != 0 {
		A = aR
		B = aQ
		goto aK
	}
	b = -2
	goto b
t:
	j = d
	k = f
	goto e
l:
	h = af
	ai = f
	H = ag
	aj = ah
	goto r
F:
	af = bv
	ag = bw
	ah = 0
	goto l
al:
	dr = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bv = dr
	bw = 1
	goto F
am:
	br = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if br != 0 {
		goto aN
	}
	bt = f
aO:
	aD = *(*int32)(unsafe.Add(a, uint32(bt)+20))
	if aD == 0 {
		goto aP
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if dp != 1 {
		goto aQ
	}
	aE = aD
	bu = 2
aR:
	dq = *(*int32)(unsafe.Add(a, uint32(aE)+40))
	if dq < 0 {
		bv = aE
		bw = bu
		goto F
	}
	af = f
	ag = 0
	ah = y
	goto l
ak:
	dl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if dl != 1 {
		goto aS
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if 0 <= aB {
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if 0 <= aC {
		goto t
	}
	dm = *(*int32)(unsafe.Add(a, uint32(f)+32))
	dn = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if dm != dn {
		goto t
	}
	if aC < aB {
		goto aT
	}
	if aC <= aB {
		goto aU
	}
	b = -1
	goto b
aS:
	h = f
	ai = s
	H = s
	aj = y
	goto r
aT:
	b = 1
	goto b
aU:
	h = f
	ai = s
	H = s
	aj = y
	goto r
aN:
	W = br
aV:
	do = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if do == 1 {
		aE = W
		bu = 3
		goto aR
	}
	bs = *(*int32)(unsafe.Add(a, uint32(W)+28))
	if bs != 0 {
		W = bs
		goto aV
	}
	bt = W
	goto aO
aP:
	af = f
	ag = s
	ah = y
	goto l
aQ:
	af = f
	ag = s
	ah = y
	goto l
m:
	dx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if dx != 1 {
		j = o
		k = h
		goto e
	}
	dy = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if dy != 1 {
		j = o
		k = h
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if 0 <= aK {
		j = o
		k = h
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)+40))
	if 0 <= aL {
		j = o
		k = h
		goto e
	}
	dz = *(*int32)(unsafe.Add(a, uint32(h)+32))
	dA = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if dz != dA {
		j = o
		k = h
		goto e
	}
	if aL < aK {
		goto aW
	}
	if aL <= aK {
		j = o
		k = h
		goto e
	}
	b = -1
	goto b
k:
	if aj != 0 {
		o = d
		goto m
	}
	z = d
	P = 0
	aH = Y
	goto B
an:
	if ak == 2 {
		ds = *(*int32)(unsafe.Add(a, uint32(d)+20))
		z = ds
		P = 1
		aH = d
		goto B
	}
	if ak != 18 {
		Y = s
		goto k
	}
	b = 1
	goto b
ao:
	X = bx
aX:
	dt = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if dt == 1 {
		aG = X
		bA = 3
		goto aq
	}
	by = *(*int32)(unsafe.Add(a, uint32(X)+28))
	if by != 0 {
		X = by
		goto aX
	}
	bz = X
	goto ap
ar:
	if P == H {
		goto aY
	}
	if H < P {
		goto aZ
	}
	bD = -1
a0:
	b = bD
	goto b
aY:
	bB = aH
a1:
	bC = -1
	al = *(*int32)(unsafe.Add(a, uint32(bB)+28))
	if al == 0 {
		J = bC
		goto d
	}
	if al == ai {
		goto a2
	}
	dw = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if dw != 1 {
		bB = al
		goto a1
	}
	J = bC
	goto d
a2:
	b = 1
	goto b
aZ:
	bD = 1
	goto a0
s:
	if H != 3 {
		o = z
		goto m
	}
	if P < 2 {
		o = z
		goto m
	}
	bF = z
a3:
	aJ = *(*int32)(unsafe.Add(a, uint32(bF)+20))
	if aJ == 0 {
		o = z
		goto m
	}
	if aJ != h {
		bF = aJ
		goto a3
	}
	J = -1
	goto d
aW:
	b = 1
	goto b
av:
	b = 1
	goto b
aw:
	b = -1
	goto b
ax:
	an = bG
	bH = am
a4:
	if an == k {
		J = 1
		goto d
	}
	bI = bH + 1
	bJ = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if bJ != 0 {
		an = bJ
		bH = bI
		goto a4
	}
	p = bI
	bK = an
	goto ay
az:
	ao = bL
	bM = am
a5:
	if j == ao {
		goto a6
	}
	bN = bM + 1
	bO = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if bO != 0 {
		ao = bO
		bM = bN
		goto a5
	}
	bP = ao
	I = bN
	goto aA
a6:
	b = -1
	goto b
aB:
	b = -2
	goto b
aC:
	bY = I
	aM = k
	goto aE
aG:
	cb = p
	aO = j
	goto aI
aL:
	dR = *(*int32)(unsafe.Add(a, uint32(A)+28))
	if B == dR {
		J = 1
		goto d
	}
	dS = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if dS == B {
		goto a7
	}
	dT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if dT != 1 {
		goto g
	}
	dU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if dU != 1 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)+40))
	if 0 <= aS {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)+40))
	if 0 <= aT {
		goto g
	}
	dV = *(*int32)(unsafe.Add(a, uint32(B)+32))
	dW = *(*int32)(unsafe.Add(a, uint32(A)+32))
	if dV != dW {
		goto g
	}
	if aT < aS {
		goto a8
	}
	if aT <= aS {
		goto g
	}
	b = -1
	goto b
aM:
	b = -2
	goto b
a7:
	b = -1
	goto b
g:
	cg = B
a9:
	aU = *(*int32)(unsafe.Add(a, uint32(cg)+24))
	if aU == 0 {
		goto ba
	}
	if A != aU {
		cg = aU
		goto a9
	}
	J = 1
	goto d
a8:
	b = 1
	goto b
ba:
	b = -1
	goto b
at:
	*(*int32)(unsafe.Add(a, uint32(U))) = f
	goto C
O:
	base.MemoryCopy(m, G, l0+aV<<2, cl)
	goto P
v:
	if K == 0 {
		goto i
	}
	df = K - 1
	eB = *(*int32)(unsafe.Add(a, uint32(G+df<<2)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = eB
	bh = df
	bi = R
	goto y
x:
	*(*int32)(unsafe.Add(a, uint32(Z))) = e
	bh = K - 1
	bi = R
	goto y
R:
	c = -2
	goto a
S:
	c = -2
	goto a
T:
	c = 0
	goto a
c:
	c = O
	goto a
f:
	ef = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if ef == n {
		goto bb
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if eg == n {
		goto bc
	}
	aw = 0
	cE = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if cE != 0 {
		goto bd
	}
	r = aw
	cI = l
be:
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if cJ != 0 {
		goto bf
	}
	cN = n
	N = aw
bg:
	if cN != cI {
		goto bh
	}
	if N <= r {
		a9 = n
		T = N
		goto G
	}
	cO = (N - r) & 7
	if cO == 0 {
		goto bi
	}
	cP = N
	cQ = n
	cR = cO
bj:
	cS = 1
	cT = cP - cS
	cU = *(*int32)(unsafe.Add(a, uint32(cQ)+20))
	cV = cR - cS
	if cV != 0 {
		cP = cT
		cQ = cU
		cR = cV
		goto bj
	}
	cW = cT
	a8 = cU
bk:
	if 4294967288 < uint32(r-N) {
		a9 = a8
		T = r
		goto G
	}
	cX = cW
	cY = a8
bl:
	eh = *(*int32)(unsafe.Add(a, uint32(cY)+20))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+20))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+20))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+20))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+20))
	em = *(*int32)(unsafe.Add(a, uint32(el)+20))
	en = *(*int32)(unsafe.Add(a, uint32(em)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(en)+20))
	c0 = cX - 8
	if r < c0 {
		cX = c0
		cY = cZ
		goto bl
	}
	a9 = cZ
	T = r
G:
	if r <= T {
		bb = l
		goto H
	}
	c1 = (r - T) & 7
	if c1 == 0 {
		goto bm
	}
	c2 = r
	c3 = l
	c4 = c1
bn:
	c5 = 1
	c6 = c2 - c5
	c7 = *(*int32)(unsafe.Add(a, uint32(c3)+20))
	c8 = c4 - c5
	if c8 != 0 {
		c2 = c6
		c3 = c7
		c4 = c8
		goto bn
	}
	c9 = c6
	ba = c7
bo:
	if 4294967288 < uint32(T-r) {
		bb = ba
		goto H
	}
	da = c9
	db = ba
bp:
	eo = *(*int32)(unsafe.Add(a, uint32(db)+20))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+20))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+20))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+20))
	es = *(*int32)(unsafe.Add(a, uint32(er)+20))
	et = *(*int32)(unsafe.Add(a, uint32(es)+20))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(eu)+20))
	dd = da - 8
	if T < dd {
		da = dd
		db = dc
		goto bp
	}
	bb = dc
H:
	E = bb
	F = a9
bq:
	bc = *(*int32)(unsafe.Add(a, uint32(F)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if bc == bd {
		goto br
	}
	if bc == 0 {
		goto bs
	}
	if bd != 0 {
		E = bd
		F = bc
		goto bq
	}
	c = -2
	goto a
u:
	l = e
	n = g
	goto f
n:
	i = ap
	as = g
	L = aq
	at = ar
	goto p
I:
	ap = ct
	aq = cu
	ar = 0
	goto n
V:
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ct = d5
	cu = 1
	goto I
W:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if cp != 0 {
		goto bt
	}
	cr = g
bu:
	aZ = *(*int32)(unsafe.Add(a, uint32(cr)+20))
	if aZ == 0 {
		goto bv
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if d3 != 1 {
		goto bw
	}
	a0 = aZ
	cs = 2
bx:
	d4 = *(*int32)(unsafe.Add(a, uint32(a0)+40))
	if d4 < 0 {
		ct = a0
		cu = cs
		goto I
	}
	ap = g
	aq = 0
	ar = C
	goto n
U:
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if dZ != 1 {
		goto by
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if 0 <= aX {
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if 0 <= aY {
		goto u
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if d0 != d1 {
		goto u
	}
	if aY < aX {
		goto bz
	}
	if aY <= aX {
		goto bA
	}
	c = -1
	goto a
by:
	i = g
	as = t
	L = t
	at = C
	goto p
bz:
	c = 1
	goto a
bA:
	i = g
	as = t
	L = t
	at = C
	goto p
bt:
	aa = cp
bB:
	d2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if d2 == 1 {
		a0 = aa
		cs = 3
		goto bx
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	if cq != 0 {
		aa = cq
		goto bB
	}
	cr = aa
	goto bu
bv:
	ap = g
	aq = t
	ar = C
	goto n
bw:
	ap = g
	aq = t
	ar = C
	goto n
o:
	eb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if eb != 1 {
		l = q
		n = i
		goto f
	}
	ec = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ec != 1 {
		l = q
		n = i
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if 0 <= a6 {
		l = q
		n = i
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+40))
	if 0 <= a7 {
		l = q
		n = i
		goto f
	}
	ed = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ee = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if ed != ee {
		l = q
		n = i
		goto f
	}
	if a7 < a6 {
		goto bC
	}
	if a7 <= a6 {
		l = q
		n = i
		goto f
	}
	c = -1
	goto a
j:
	if at != 0 {
		q = e
		goto o
	}
	D = e
	S = 0
	a3 = ac
	goto w
X:
	if au == 2 {
		d6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
		D = d6
		S = 1
		a3 = e
		goto w
	}
	if au != 18 {
		ac = t
		goto j
	}
	c = 1
	goto a
Y:
	ab = cv
bD:
	d7 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if d7 == 1 {
		a2 = ab
		cy = 3
		goto aa
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	if cw != 0 {
		ab = cw
		goto bD
	}
	cx = ab
	goto Z
ab:
	if S == L {
		goto bE
	}
	if L < S {
		goto bF
	}
	cB = -1
bG:
	c = cB
	goto a
bE:
	cz = a3
bH:
	cA = -1
	av = *(*int32)(unsafe.Add(a, uint32(cz)+28))
	if av == 0 {
		O = cA
		goto c
	}
	if av == as {
		goto bI
	}
	ea = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if ea != 1 {
		cz = av
		goto bH
	}
	O = cA
	goto c
bI:
	c = 1
	goto a
bF:
	cB = 1
	goto bG
q:
	if L != 3 {
		q = D
		goto o
	}
	if S < 2 {
		q = D
		goto o
	}
	cD = D
bJ:
	a5 = *(*int32)(unsafe.Add(a, uint32(cD)+20))
	if a5 == 0 {
		q = D
		goto o
	}
	if a5 != i {
		cD = a5
		goto bJ
	}
	O = -1
	goto c
bC:
	c = 1
	goto a
bb:
	c = 1
	goto a
bc:
	c = -1
	goto a
bd:
	ax = cE
	cF = aw
bK:
	if ax == n {
		O = 1
		goto c
	}
	cG = cF + 1
	cH = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	if cH != 0 {
		ax = cH
		cF = cG
		goto bK
	}
	r = cG
	cI = ax
	goto be
bf:
	ay = cJ
	cK = aw
bL:
	if l == ay {
		goto bM
	}
	cL = cK + 1
	cM = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if cM != 0 {
		ay = cM
		cK = cL
		goto bL
	}
	cN = ay
	N = cL
	goto bg
bM:
	c = -1
	goto a
bh:
	c = -2
	goto a
bi:
	cW = N
	a8 = n
	goto bk
bm:
	c9 = r
	ba = l
	goto bo
br:
	ev = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if F == ev {
		O = 1
		goto c
	}
	ew = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if ew == F {
		goto bN
	}
	ex = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ex != 1 {
		goto h
	}
	ey = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if ey != 1 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(F)+40))
	if 0 <= be {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(E)+40))
	if 0 <= bf {
		goto h
	}
	ez = *(*int32)(unsafe.Add(a, uint32(F)+32))
	eA = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if ez != eA {
		goto h
	}
	if bf < be {
		goto bO
	}
	if bf <= be {
		goto h
	}
	c = -1
	goto a
bs:
	c = -2
	goto a
bN:
	c = -1
	goto a
h:
	de = F
bP:
	bg = *(*int32)(unsafe.Add(a, uint32(de)+24))
	if bg == 0 {
		goto bQ
	}
	if E != bg {
		de = bg
		goto bP
	}
	O = 1
	goto c
bO:
	c = 1
	goto a
bQ:
	c = -1
	goto a
z:
	return
}
func Fn13239(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, b, F, n, G, d, H, I, J, K, i, L, N, c, O, o int32
	var p, P, q, r, Q, R, S, T, U, V, s, t, u, j, g, v int32
	var W, e, X, w, Y, x, Z, aa, y, ab, ac, ad, ae, af, f, z int32
	var ag, A, ah, ai, aj, ak, k, B, al, C, am, D int32
	var h, l int64
	E = *(*int32)(unsafe.Add(a, _consts[88]))
	b = m.T0[E].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
	D = 0
h:
	return D
a:
	return 0
g:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	if l0 == n {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[88]))
	d = m.T0[G].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if d == 0 {
		goto i
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 10
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if K == 18 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 1
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(am+C<<2))) = l0
d:
	D = b
	goto h
i:
	I = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[I].(func(*base.Module, int32))(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return 0
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if L == 18 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, _consts[88]))
	c = m.T0[N].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if c != 0 {
		goto m
	}
n:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s != 0 {
		goto o
	}
p:
	aj = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[aj].(func(*base.Module, int32))(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	return 0
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 1
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(al+B<<2))) = k
	goto d
k:
	k = l0
	goto c
l:
	k = l0
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	k = c
	goto c
m:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 18
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o != 0 {
		goto q
	}
r:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q == 0 {
		goto e
	}
	r = Fn12689(m, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	if r != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[S].(func(*base.Module, int32))(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
s:
	U = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[U].(func(*base.Module, int32))(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto n
q:
	p = Fn12689(m, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	if p == 0 {
		goto s
	}
	goto r
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < t {
		goto t
	}
	A = s
u:
	ah = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[ah].(func(*base.Module, int32))(m, A)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto p
t:
	u = 0
	j = u
	g = t
	v = u
v:
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = *(*int32)(unsafe.Add(a, uint32(W+j)))
	if e == 0 {
		f = g
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if X != 18 {
		f = g
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w == 0 {
		f = g
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if Y == 18 {
		f = g
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if x != 0 {
		goto w
	}
x:
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y != 0 {
		goto y
	}
f:
	ad = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[ad].(func(*base.Module, int32))(m, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	f = af
b:
	z = v + 1
	if z < f {
		j = j + 4
		g = f
		v = z
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = ag
	goto u
w:
	Z = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[Z].(func(*base.Module, int32))(m, x)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto x
y:
	ab = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[ab].(func(*base.Module, int32))(m, y)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn13432(m *base.Module, l0 int32) {
	a := m.M
	var g, n, o, p, q, h, c, i, j, d, r, s, t, e, k, l int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, f, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as int32
	var b int64
	g = 0
	if l0 == g {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		goto b
	}
	Fn13422(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+932))
	Fn15665(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+932)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	if h != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+640)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	if l != 0 {
		goto e
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	Fn13575(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	Fn13574(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	Fn15908(m, z, 8988994, 3855)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+656))
	Fn16527(m, B, 9043)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+692))
	Fn15908(m, D, 8988994, 3857)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+700))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+704))
	Fn15910(m, F, G, 8988994, 3858)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	Fn15908(m, I, 8988994, 3859)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+728))
	Fn15908(m, K, 8988994, 3860)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+744))
	Fn15908(m, N, 8988994, 3861)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn13424(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+908))
	Fn15908(m, Q, 8988994, 3863)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+916))
	Fn15908(m, S, 8988994, 3864)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if f != 0 {
		goto g
	}
h:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+708))
	Fn15908(m, X, 8988994, 3868)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if l0 != 0 {
		goto i
	}
j:
	base.MemoryFill(m, l0+224, int32(0), int32(716))
b:
	return
a:
	return
c:
	c = l0 + 616
	i = h
	j = g
k:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto l
	}
	e = i
m:
	k = j + 1
	if uint32(k) < uint32(e) {
		c = c + 4
		i = e
		j = k
		goto k
	}
	goto d
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	if d == r {
		goto n
	}
o:
	Fn15665(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	e = t
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+612)) = 0
	goto o
e:
	Fn15665(m, l)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+612)) = 0
	goto f
g:
	U = *(*int32)(unsafe.Add(a, uint32(f)+76))
	Fn15008(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15908(m, f, 8978818, 662)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto h
i:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+2656))
	Fn15908(m, Z, 8980164, 65)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+2692))
	Fn15908(m, ab, 8980164, 66)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+2660))
	Fn14406(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+2664))
	Fn14406(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+2668))
	Fn14406(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+2672))
	Fn14406(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+2676))
	Fn14406(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+2680))
	Fn14406(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	Fn14406(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+2688))
	Fn14406(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2696)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+2688)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+2680)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+2672)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+2664)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+2656)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+2648)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+2640)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+2696)) = 1024
	goto j
}
func Fn13456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, w, c, n, x, y, o, z, p, A, B, d, C, D, E, F int32
	var G, H, I, J, K, j, L, q, N, O, r, P, Q, R, b, S int32
	var T, U, s, V, h, k, W, X, Y, Z, e, aa, ab, ac, l, ad int32
	var ae, af, ag, ah, t, ai, aj, ak, al, am, f, g, an, ao, ap, u int32
	var v, aq, ar int64
	_ = X
	i = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	if l2 != 0 {
		goto e
	}
	n = i
f:
	if n == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	B = *(*int32)(unsafe.Add(a, uint32(p)+672))
	d = Fn15713(m, A, l1, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn15494(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D <= 0 {
		goto d
	}
	F = Fn15495(m, d, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F <= 0 {
		goto d
	}
	H = Fn15496(m, d, 0, c+12)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if 0 < H {
		goto h
	}
d:
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8988994, 5507, 8778716)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = 0
	Fn13998(m, l0, 80, 786691, j, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = j
	g = 0
b:
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15910(m, f, an, 8988994, 5540)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn15712(m, d)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	u = g
i:
	m.G0 = c + 16
	return u
e:
	n = l1
	goto f
g:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8988994, 5498, 8778716)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = 0
	Fn13998(m, l0, 80, 786691, o, o)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		u = i
		goto i
	}
a:
	return 0
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(q)+116))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+40)))
	if O&8 != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r < 772 {
		goto c
	}
	if r == 65536 {
		goto c
	}
	P = Fn15679(m, l1, 9093927)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto c
	}
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	if d != 0 {
		goto j
	}
k:
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8982509, 166, 8938138)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	s = 0
	Fn15028(m, 6, 147, s, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
l:
	m.G0 = b + 80
c:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = Fn15905(m, Z, 8988994, 5514)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if e == 0 {
		goto m
	}
	ae = Fn15496(m, d, e, c+12)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae <= 0 {
		goto n
	}
	if l3 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+700)) = e
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+704)) = am
	f = 0
	g = 1
	goto b
p:
	h = b + 32
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(h))) = 8938242
	k = b + 8
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	v = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(k))) = v
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	aq = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ar
	X = Fn15721(m, d, b+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto l
j:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if S&8 != 0 {
		goto p
	}
	goto k
m:
	Fn15026(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15027(m, 8988994, 5516, 8778716)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	l = 0
	Fn13998(m, l0, 80, 524303, l, l)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = l
	g = 0
	goto b
n:
	Fn15026(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn15027(m, 8988994, 5524, 8778716)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	t = 0
	Fn13998(m, l0, 47, 108, t, t)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	f = e
	g = 0
	goto b
o:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = Fn13455(m, l0, e, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	f = e
	g = ak
	goto b
}
func Fn13656(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, D, i, j, k, E, F, g, l, G, n, o, H, h, p, I int32
	var q, r, J, s, t, K, L, N, u, v, O, w, P, x, Q, y int32
	var z, R, A, S, B, T, e, f, U, V, C, W, X, d int32
	var c int64
	b = Fn15905(m, 808, 8978366, 139)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
g:
	d = 0
d:
	if d != 0 {
		goto h
	}
i:
	return d
a:
	return 0
f:
	base.MemoryCopy(m, b, l0, int32(792))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = i
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+772)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+788)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+796)) = 4294967296
	j = 524303
	k = b + 728
	E = Fn15876(m, 2, b, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	if g != 0 {
		goto k
	}
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+676))
	if n == 0 {
		goto e
	}
	o = Fn16906(m, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = o
	if o != 0 {
		goto e
	}
	e = 195
	f = 524299
c:
	Fn15026(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn15027(m, 8978366, e, 8643039)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	C = 0
	Fn15028(m, 20, f, C, C)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	Fn13655(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto g
j:
	e = 180
	f = j
	goto c
k:
	l = *(*int32)(unsafe.Add(a, uint32(g)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+112)) = l + 1
	if base.B2i32(0 < l) != 0 {
		G = *(*int32)(unsafe.Add(a, uint32(l0)+672))
		*(*int32)(unsafe.Add(a, uint32(b)+672)) = G
		goto l
	}
	e = 186
	f = 524299
	goto c
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	if h != 0 {
		goto m
	}
n:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+656))
	if q != 0 {
		goto o
	}
p:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	if s != 0 {
		goto q
	}
r:
	L = Fn15877(m, 2, k, l0+728)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto s
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+736))
	if u != 0 {
		goto t
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	if w != 0 {
		goto v
	}
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+772))
	if y != 0 {
		goto x
	}
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+776))
	if A == 0 {
		d = b
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	B = Fn15922(m, A, S, 8978366, 256)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = B
	if B != 0 {
		d = b
		goto d
	}
	goto b
m:
	p = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = p + 1
	if base.B2i32(0 < p) == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = I
	goto n
o:
	r = Fn15919(m, q, 8978366, 208)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = r
	if r == 0 {
		goto b
	}
	goto p
q:
	t = Fn15919(m, s, 8978366, 213)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = t
	if t == 0 {
		goto b
	}
	goto r
s:
	e = 221
	f = j
	goto c
t:
	v = Fn15919(m, u, 8978366, 226)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = v
	if v == 0 {
		goto b
	}
	goto u
v:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+764))
	x = Fn15922(m, w, P, 8978366, 242)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = x
	if x == 0 {
		goto b
	}
	goto w
x:
	z = Fn15919(m, y, 8978366, 249)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = z
	if z == 0 {
		goto b
	}
	goto y
h:
	*(*int32)(unsafe.Add(a, uint32(d)+664)) = 0
	goto i
}
func Fn13682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var g, o, p, h, q, i, e, b, r, c, j, s, k, d, l, t int32
	var u, v, w, x, n, y, f, z int32
	var A, B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q int64
	var R, S, T int64
	g = 0
	if 65536 <= uint32(l6) {
		goto e
	}
	if l7 != 0 {
		goto f
	}
	i = 0
g:
	e = l4 + i - -64
	b = Fn15905(m, e, 8988017, 468)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		f = g
		goto d
	}
	if l4 != 0 {
		goto h
	}
i:
	c = l4 + b
	A = *(*int64)(unsafe.Add(a, uint32(l0)+284))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l0)+276))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l0)+268))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l0)+260))
	*(*int64)(unsafe.Add(a, uint32(c))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l0)+228))
	*(*int64)(unsafe.Add(a, uint32(c+32))) = E
	F = *(*int64)(unsafe.Add(a, uint32(l0)+236))
	*(*int64)(unsafe.Add(a, uint32(c+40))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l0)+244))
	*(*int64)(unsafe.Add(a, uint32(c+48))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l0)+252))
	*(*int64)(unsafe.Add(a, uint32(c+56))) = H
	if l7 == 0 {
		goto c
	}
	j = 8
	s = l6<<(uint(j)%32) | int32(uint32(l6&65280)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(c - -64))) = uint16(s)
	if l5|l6 == 0 {
		goto c
	}
	if l6 == 0 {
		goto c
	}
	base.MemoryCopy(m, c+66, l5, l6)
c:
	I = *(*int64)(unsafe.Add(a, uint32(b)))
	k = b + 7
	J = *(*int64)(unsafe.Add(a, uint32(k)))
	if I^7359009808620022883|(J^7234303221339941222) == 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)))
	L = *(*int64)(unsafe.Add(a, uint32(k)))
	if K^7359007571227862387|(L^7234303221339941222) == 0 {
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)))
	O = *(*int64)(unsafe.Add(a, uint32(b+5)))
	if N^8295756293687435629|(O^8387235652276789362) == 0 {
		goto b
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)))
	Q = *(*int64)(unsafe.Add(a, uint32(b+8)))
	R = *(*int64)(unsafe.Add(a, uint32(b+14)))
	if P^7234298801751881829|(Q^2338042707385085216)|(R^8387235652276789362) == 0 {
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)))
	T = *(*int64)(unsafe.Add(a, uint32(b+5)))
	if S^7021244194802460011|(T^7957695011080990840) == 0 {
		goto b
	}
	d = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	t = *(*int32)(unsafe.Add(a, uint32(l)+4))
	u = Fn13679(m, l0, b, e, d, d, d, d, d, d, l+72, t, l1, l2, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = u
d:
	Fn15910(m, b, e, 8988017, 528)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return f
e:
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8988017, 454, 8719036)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 20, 524550, h, h)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return 0
	}
a:
	return 0
f:
	i = l6 + 2
	goto g
h:
	base.MemoryCopy(m, b, l3, l4)
	goto i
b:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8988017, 526, 8719036)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 20, 367, n, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = g
	goto d
}
func Fn13703(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, G, f, H, n, o, I, g, p, q, J, r, s, t, u, i int32
	var j, k, v, K, w, x, L, h, y, N, z, A, O, P, b, Q int32
	var R, S, T, U, B, e, V, C, W, X, Y, D, Z, l, E, aa int32
	var F, d int32
	c = 0
	G = m.G0
	f = G - 16
	m.G0 = f
	if l1 == c {
		d = c
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	n = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if n&196608 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if o == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)+12))
	switch I - 50380843 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		d = c
	}
a:
	m.G0 = f + 16
	return d
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l2 == 0 {
		goto f
	}
	p = 23323624
	switch int32(uint32(n)>>16)&3 - 1 {
	case 0:
		u = p
		goto g
	case 1:
		goto j
	case 2:
		i = p
		j = 2
		goto d
	default:
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+2160))
	if q == 0 {
		goto k
	}
	r = q
	s = l0 + 2156
l:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 0 {
		i = r
		j = t
		goto d
	}
	d = c
	goto a
i:
	if l1 != 24 {
		d = c
		goto a
	}
	goto c
h:
	if l1 == 23 {
		goto c
	}
	d = c
	goto a
f:
	x = *(*int32)(unsafe.Add(a, uint32(g)+980))
	if x == 0 {
		d = c
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+976))
	h = L + 12
	y = x
m:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(h+4))))
	if l1 != N {
		goto n
	}
	A = 8
	O = l1<<(uint(A)%32) | int32(uint32(l1)>>(uint(A)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(O)
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	b = 0
o:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))))
	if Q == l1 {
		goto p
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))))
	if R == l1 {
		goto q
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))))
	if S == l1 {
		goto r
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))))
	if T == l1 {
		goto s
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))))
	if U == l1 {
		goto t
	}
	B = b + 40
	if B != 360 {
		b = B
		goto o
	}
	C = 0
u:
	W = Fn13489(m, l0, 131078, P, C, f+14)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto v
	}
	if W == 0 {
		d = c
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if Y == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+2164))
	if D == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+2168))
	l = Z
	E = D
w:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if aa == l1 {
		goto e
	}
	F = E - 1
	if F != 0 {
		l = l + 2
		E = F
		goto w
	}
	d = c
	goto a
d:
	k = i
	v = j
x:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if K == l1 {
		goto f
	}
	w = v - 1
	if w != 0 {
		k = k + 2
		v = w
		goto x
	}
	d = c
	goto a
g:
	i = u
	j = 1
	goto d
j:
	u = 23323626
	goto g
k:
	J = *(*int32)(unsafe.Add(a, uint32(g)+400))
	r = J
	s = g + 396
	goto l
n:
	z = y - 1
	if z != 0 {
		h = h + 40
		y = z
		goto m
	}
	d = c
	goto a
b:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	C = V
	goto u
p:
	e = b + 23323712
	goto b
q:
	e = b + 23323720
	goto b
r:
	e = b + 23323728
	goto b
s:
	e = b + 23323736
	goto b
t:
	e = b + 23323744
	goto b
v:
	return 0
e:
	d = 1
	goto a
}
func Fn13895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, ag, c, ah, ai, aj, ak, H, I, J, e, al, am, an, K, h int32
	var p, q, ao, ap, aq, i, ar, as, r, at, s, au, av, aw, x, L int32
	var ax, N, f, d, ay, y, j, t, az, aA, aB, g, O, aC, z, P int32
	var aD, Q, R, aE, k, l, aF, aG, S, T, aH, aI, aJ, aK, U, A int32
	var V, aL, B, u, W, X, Y, aM, v, Z, aN, aa, n, C, aO, aP int32
	var aQ, ab, D, E, aR, F, ac, aS, ad, G, aT, aU, aV, o, aW, ae int32
	var aX, aY, aZ, a0, af, a1, a2, w int32
	b = 0
	ag = m.G0
	c = ag - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+116))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+40))
	if l0 == b {
		f = b
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ak != 0 {
		f = b
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+1000))
	if H == 0 {
		goto o
	}
	e = H
p:
	al = Fn13714(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		f = b
		goto b
	}
	if e == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	K = an
r:
	if K <= 0 {
		f = b
		goto b
	}
	h = 0
	p = b
s:
	q = 0
	if e == q {
		i = q
		goto g
	}
	if h < 0 {
		i = q
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if ao <= h {
		i = q
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+h<<2)))
	i = aq
g:
	ar = Fn13716(m, l0, i, 65537, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		x = p
		goto j
	}
	if p != 0 {
		s = p
		goto k
	}
	r = Fn16511(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if r != 0 {
		goto t
	}
u:
	if r != 0 {
		s = r
		goto k
	}
	d = 0
l:
	if d == 0 {
		goto v
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	y = ay
w:
	if y <= 0 {
		goto m
	}
	j = b
x:
	t = 0
	if d == t {
		g = t
		goto h
	}
	if j < 0 {
		g = t
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if az <= j {
		g = t
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+j<<2)))
	g = aB
h:
	if aj&8 != 0 {
		goto y
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)+32))
	z = base.B2i32(771 < aC)
z:
	P = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if l1 == 0 {
		goto A
	}
B:
	Q = base.B2i32(P&132|aD&8 != 0)
	if (Q|z)&base.B2i32(l1 == 1) != 0 {
		goto i
	}
	if Q&base.B2i32(l1 == 2) != 0 {
		goto i
	}
	R = j + 1
	if y == R {
		goto m
	}
	j = R
	goto x
d:
	m.G0 = c + 16
	return w
m:
	Fn16515(m, d)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	w = b
	goto d
b:
	d = f
	goto l
o:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if I == 0 {
		f = b
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J == 0 {
		f = b
		goto b
	}
	e = J
	goto p
a:
	return 0
q:
	K = -1
	goto r
C:
	f = x
	goto b
j:
	L = h + 1
	if e == 0 {
		goto D
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	N = ax
E:
	if L < N {
		h = L
		p = x
		goto s
	}
	goto C
k:
	au = Fn16524(m, s, i)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		x = s
		goto j
	}
	Fn16515(m, s)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	d = 0
	goto l
t:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 9087
	goto u
D:
	N = -1
	goto E
v:
	y = -1
	goto w
F:
	Fn16515(m, d)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	k = c + 12
	l = c + 8
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF)+18)))
	switch aG&3 - 1 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+2160))
	if S == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+2156))
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
e:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aK == 0 {
		w = b
		goto d
	}
	U = 0
	A = U
	V = U
K:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(aL+A))))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	W = c + 4
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+980))
	if Y == u {
		n = u
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(X)+976))
	v = aM
	Z = Y
L:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(v+16))))
	if B != aN {
		goto M
	}
	n = v
n:
	if n == 0 {
		goto N
	}
	C = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+116))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+40))
	ab = n + aQ&8
	D = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if D < C {
		o = C
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	if E < 0 {
		o = C
		goto f
	}
	if E != 0 {
		goto O
	}
	F = 1
P:
	if D != 0 {
		goto Q
	}
	G = F
R:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+116))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+40)))
	if aV&8 != 0 {
		o = G
		goto f
	}
	o = G
f:
	if W != 0 {
		goto S
	}
T:
	if o == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(aW)+16)))
	if l1 == 0 {
		goto U
	}
	if 255 < uint32(ae&65535) {
		goto c
	}
	aZ = Fn13695(m, l0, B, 131076)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		goto c
	}
V:
	w = 1
	goto d
y:
	O = *(*int32)(unsafe.Add(a, uint32(g)+40))
	z = base.B2i32(O != 256) & base.B2i32(O < 65277)
	goto z
i:
	goto F
A:
	if (base.B2i32(P&258 != 0)|z)&1 != 0 {
		goto i
	}
	goto B
H:
	*(*int32)(unsafe.Add(a, uint32(k))) = 23323626
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(k))) = 23323624
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	goto e
I:
	*(*int32)(unsafe.Add(a, uint32(k))) = 23323624
	*(*int32)(unsafe.Add(a, uint32(l))) = 2
	goto e
J:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(T)+400))
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(T)+396))
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	goto e
W:
	w = b
	goto d
c:
	af = V + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(af) < uint32(a1) {
		A = A + 2
		V = af
		goto K
	}
	goto W
M:
	aa = Z - 1
	if aa != 0 {
		v = v + 40
		Z = aa
		goto L
	}
	n = u
	goto n
N:
	o = 0
	goto f
O:
	aR = Fn14040(m, l0, l2, E)
	a = m.M
	F = base.B2i32(aR <= 0)
	goto P
Q:
	ac = 0
	aS = Fn14040(m, l0, l3, D)
	a = m.M
	if ac <= aS {
		goto X
	}
	ad = ac
Y:
	G = ad
	goto R
X:
	ad = F
	goto Y
S:
	*(*int32)(unsafe.Add(a, uint32(W))) = n
	goto T
U:
	if ae&65280 != 256 {
		goto c
	}
	aX = Fn13695(m, l0, B, 131076)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto V
	}
	goto c
	goto c
}
func Fn14483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, hP, H, hQ, hR, hS, hT, hU, c, hV, q, hW, hX, hY, b, df int32
	var hZ, I, h0, bm, h1, e, dg, dh, Z, aa, h2, h3, w, x, k, bn int32
	var di, bo, dj, J, K, dk, dl, bp, dm, dn, bq, do, dp, dq, dr, ds int32
	var ab, h4, dt, br, du, bs, dv, bt, dw, dx, dy, dz, dA, ac, dB, h5 int32
	var ad, dC, dD, bu, bv, ae, dE, dF, h6, af, dG, dH, h7, ag, dI, dJ int32
	var dK, dL, L, dM, h8, ah, dN, bw, bx, ai, dO, dP, h9, aj, dQ, dR int32
	var ia, ak, dS, dT, dU, r, dV, dW, ib, ic, dX, id, dY, by, ie, al int32
	var dZ, am, bz, bA, d0, d1, ig, ih, bB, bC, bD, d2, ii, ij, bE, ik int32
	var il, d3, d4, bF, bG, bH, im, d5, in, bI, an, d6, d7, d8, bJ, d9 int32
	var ea, bK, bL, eb, ec, bM, bN, ed, bO, bP, ee, bQ, bR, ef, eg, eh int32
	var ei, ej, ek, el, em, io, bS, en, eo, bT, ep, bU, bV, eq, bW, bX int32
	var er, bY, bZ, es, et, ao, ip, eu, y, iq, ir, ev, b0, is, it, iu int32
	var iv, iw, ew, ap, ex, ix, ey, b1, iy, aq, ez, ar, b2, b3, eA, eB int32
	var iz, iA, b4, b5, b6, eC, iB, iC, b7, iD, iE, eD, eE, eF, iF, iG int32
	var iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, as, iR, f, eG, eH, at int32
	var au, iS, iT, z, A, l, b8, eI, b9, eJ, N, O, eK, eL, ca, eM int32
	var eN, cb, eO, eP, eQ, eR, eS, av, iU, eT, cc, eU, cd, eV, ce, eW int32
	var eX, eY, eZ, e0, aw, e1, iV, ax, e2, e3, cf, cg, ay, e4, e5, iW int32
	var az, e6, e7, iX, aA, e8, e9, fa, fb, P, fc, iY, aB, fd, ch, ci int32
	var aC, fe, ff, iZ, aD, fg, fh, i0, aE, fi, fj, fk, s, fl, i1, i2 int32
	var i3, i4, cj, i5, g, fm, fn, aF, aG, i6, i7, B, C, n, ck, fo int32
	var cl, fp, Q, R, fq, fr, cm, fs, ft, cn, fu, fv, fw, fx, fy, aH int32
	var i8, fz, co, fA, cp, fB, cq, fC, fD, fE, fF, fG, aI, fH, i9, aJ int32
	var fI, fJ, cr, cs, aK, fK, fL, ja, aL, fM, fN, jb, aM, fO, fP, fQ int32
	var fR, S, fS, jc, aN, fT, ct, cu, aO, fU, fV, jd, aP, fW, fX, je int32
	var aQ, fY, fZ, f0, t, f1, jf, jg, jh, ji, cv, jj, h, f2, f3, aR int32
	var aS, jk, jl, D, E, o, cw, f4, cx, f5, T, U, f6, f7, cy, f8 int32
	var f9, cz, ga, gb, gc, gd, ge, aT, jm, gf, cA, gg, cB, gh, cC, gi int32
	var gj, gk, gl, gm, aU, gn, jn, aV, gp, gq, cD, cE, aW, gr, gs, jo int32
	var aX, gt, gu, jp, aY, gv, gw, gx, gy, V, gz, jq, aZ, gA, cF, cG int32
	var a0, gB, gC, jr, a1, gD, gE, js, a2, gF, gG, gH, u, gI, jt, ju int32
	var jv, jw, cH, jx, i, gJ, gK, a3, a4, jy, jz, F, G, p, cI, gL int32
	var cJ, gM, W, X, gN, gO, cK, gP, gQ, cL, gR, gS, gT, gU, gV, a5 int32
	var jA, gW, cM, gX, cN, gY, cO, gZ, g0, g1, g2, g3, a6, g4, jB, a7 int32
	var g5, g6, cP, cQ, a8, g7, g8, jC, a9, g9, ha, jD, ba, hb, hc, hd int32
	var he, Y, hf, jE, bb, hg, cR, cS, bc, hh, hi, jF, bd, hj, hk, jG int32
	var be, hl, hm, hn, v, ho, jH, jI, hp, jJ, jK, j, hq, jL, hr, cT int32
	var jM, bf, hs, bg, cU, cV, ht, hu, jN, jO, cW, cX, cY, hv, jP, jQ int32
	var cZ, jR, jS, hw, hx, jT, jU, hy, jV, hz, jW, hA, c0, jX, bh, hB int32
	var bi, c1, c2, hC, hD, jY, jZ, c3, c4, c5, hE, j0, j1, c6, j2, j3 int32
	var hF, hG, c7, bj, hH, j4, hI, c8, j5, bk, hJ, bl, c9, da, hK, hL int32
	var j6, j7, db, dc, dd, hM, j8, j9, de, ka, kb, hN, hO int32
	d = 0
	Fn14384(m, l4)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	H = Fn14386(m, l4)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	if H == 0 {
		bj = d
		goto h
	}
	if l2 == 0 {
		goto H
	}
	if l1 == l2 {
		goto I
	}
	hT = Fn14480(m, H, l1, l2, l4)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	if hT == 0 {
		bj = d
		goto h
	}
	c = H
j:
	Fn14384(m, l4)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	q = Fn14386(m, l4)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	if l0 == 0 {
		goto J
	}
	b = l0
K:
	df = Fn14386(m, l4)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	I = Fn14386(m, l4)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	if I == 0 {
		j = d
		goto b
	}
	bm = 0
	h1 = m.G0
	e = h1 - 16
	if l3 != 0 {
		goto L
	}
	dg = bm
M:
	if dg == 0 {
		goto N
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if h2&4 == 0 {
		goto O
	}
P:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if w < x {
		goto Q
	}
	k = x
R:
	if k <= 0 {
		ac = bm
		goto S
	}
	bn = aa
	di = bm
	bo = Z
	dj = k
T:
	J = *(*int32)(unsafe.Add(a, uint32(bn)))
	K = *(*int32)(unsafe.Add(a, uint32(bo)))
	dk = J ^ K
	dl = 31
	bp = (J - K ^ K | dk ^ J) >> (uint(dl) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bp
	dm = -1
	dn = bp ^ dm
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dn
	bq = (K ^ (J ^ (K - J) | dk)) >> (uint(dl) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bq
	do = bq ^ dm
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = do
	dp = 1
	dq = do&(bp|di&dn) | bq&dp
	dr = 4
	ds = dj - dp
	if ds != 0 {
		bn = bn + dr
		di = dq
		bo = bo + dr
		dj = ds
		goto T
	}
	ac = dq
S:
	if w <= x {
		L = ac
		goto k
	}
	dB = w - k
	if dB&1 != 0 {
		goto U
	}
	bu = ac
	bv = k
V:
	if dB == 1 {
		L = bu
		goto k
	}
	ae = aa + bv<<2
	dE = w - bv
	dF = bu
W:
	h6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if h6 != 0 {
		goto X
	}
	af = -1
Y:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = af
	dG = -1
	dH = af ^ dG
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dH
	h7 = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if h7 != 0 {
		goto Z
	}
	ag = dG
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ag
	dI = ag ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dI
	dJ = 1
	dK = dI&dJ | ag&(dH&dJ|dF&af)
	dL = dE - 2
	if dL != 0 {
		ae = ae + 8
		dE = dL
		dF = dK
		goto W
	}
	L = dK
k:
	if x <= w {
		r = L
		goto c
	}
	dM = x - k
	if dM&1 != 0 {
		goto ab
	}
	bw = L
	bx = k
ac:
	if dM == 1 {
		r = bw
		goto c
	}
	ai = Z + bx<<2
	dO = x - bx
	dP = bw
ad:
	h9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if h9 != 0 {
		goto ae
	}
	aj = -1
af:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aj
	dQ = -1
	dR = aj ^ dQ
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dR
	ia = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if ia != 0 {
		goto ag
	}
	ak = dQ
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	dS = ak ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dS
	dT = dS | ak&(dR|dP&aj)
	dU = dO - 2
	if dU != 0 {
		ai = ai + 8
		dO = dU
		dP = dT
		goto ad
	}
	r = dT
c:
	dV = r
ai:
	if dV < 0 {
		goto aj
	}
	bF = 0
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = bG - 1
	im = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if im&4 != 0 {
		goto ak
	}
	if bG == 0 {
		goto al
	}
	io = *(*int32)(unsafe.Add(a, uint32(c)))
	bS = *(*int32)(unsafe.Add(a, uint32(io+bH<<2)))
	en = 0
	eo = 16
	bT = int32(uint32(bS) >> (uint(eo) % 32))
	if bT != 0 {
		goto am
	}
	ep = en
an:
	if bT != 0 {
		goto ao
	}
	bU = bS
ap:
	bV = int32(uint32(bU) >> 8)
	if bV != 0 {
		goto aq
	}
	eq = 0
ar:
	if bV != 0 {
		goto as
	}
	bW = bU
at:
	bX = int32(uint32(bW) >> 4)
	if bX != 0 {
		goto au
	}
	er = 0
av:
	if bX != 0 {
		goto aw
	}
	bY = bW
ax:
	bZ = int32(uint32(bY) >> 2)
	if bZ != 0 {
		goto ay
	}
	es = 0
az:
	if bZ != 0 {
		goto aA
	}
	et = bY
aB:
	ao = bH<<5 | base.B2i32(bS != en) | ep | eq | er | es + base.B2i32(1 < uint32(et))
l:
	ip = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	eu = ip << 1
	if ao < eu {
		goto aC
	}
	y = ao
aD:
	iq = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if iq != y {
		goto aE
	}
	eF = y
aF:
	if eF == -1 {
		j = d
		goto b
	}
	iF = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	iG = Fn14488(m, df, c, iF)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	if iG == 0 {
		j = d
		goto b
	}
	iI = Fn14480(m, I, df, l3+20, l4)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	if iI == 0 {
		j = d
		goto b
	}
	iK = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	iL = Fn14488(m, q, I, y-iK)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	if iL == 0 {
		j = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	iN = Fn14480(m, I, l3, q, l4)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	if iN == 0 {
		j = d
		goto b
	}
	iP = Fn14448(m, b, c, I)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	if iP == 0 {
		j = d
		goto b
	}
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	iR = m.G0
	f = iR - 16
	if l3 != 0 {
		goto aG
	}
	eG = as
aH:
	if eG == 0 {
		goto aI
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)))
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if iS&4 == 0 {
		goto aJ
	}
aK:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if z < A {
		goto aL
	}
	l = A
aM:
	if l <= 0 {
		aw = as
		goto aN
	}
	b8 = au
	eI = as
	b9 = at
	eJ = l
aO:
	N = *(*int32)(unsafe.Add(a, uint32(b8)))
	O = *(*int32)(unsafe.Add(a, uint32(b9)))
	eK = N ^ O
	eL = 31
	ca = (N - O ^ O | eK ^ N) >> (uint(eL) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ca
	eM = -1
	eN = ca ^ eM
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eN
	cb = (O ^ (N ^ (O - N) | eK)) >> (uint(eL) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cb
	eO = cb ^ eM
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eO
	eP = 1
	eQ = eO&(ca|eI&eN) | cb&eP
	eR = 4
	eS = eJ - eP
	if eS != 0 {
		b8 = b8 + eR
		eI = eQ
		b9 = b9 + eR
		eJ = eS
		goto aO
	}
	aw = eQ
aN:
	if z <= A {
		P = aw
		goto m
	}
	e1 = z - l
	if e1&1 != 0 {
		goto aP
	}
	cf = aw
	cg = l
aQ:
	if e1 == 1 {
		P = cf
		goto m
	}
	ay = au + cg<<2
	e4 = z - cg
	e5 = cf
aR:
	iW = *(*int32)(unsafe.Add(a, uint32(ay)))
	if iW != 0 {
		goto aS
	}
	az = -1
aT:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = az
	e6 = -1
	e7 = az ^ e6
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e7
	iX = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	if iX != 0 {
		goto aU
	}
	aA = e6
aV:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aA
	e8 = aA ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e8
	e9 = 1
	fa = e8&e9 | aA&(e7&e9|e5&az)
	fb = e4 - 2
	if fb != 0 {
		ay = ay + 8
		e4 = fb
		e5 = fa
		goto aR
	}
	P = fa
m:
	if A <= z {
		s = P
		goto d
	}
	fc = A - l
	if fc&1 != 0 {
		goto aW
	}
	ch = P
	ci = l
aX:
	if fc == 1 {
		s = ch
		goto d
	}
	aC = at + ci<<2
	fe = A - ci
	ff = ch
aY:
	iZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if iZ != 0 {
		goto aZ
	}
	aD = -1
a0:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aD
	fg = -1
	fh = aD ^ fg
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = fh
	i0 = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	if i0 != 0 {
		goto a1
	}
	aE = fg
a2:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aE
	fi = aE ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = fi
	fj = fi | aE&(fh|ff&aD)
	fk = fe - 2
	if fk != 0 {
		aC = aC + 8
		fe = fk
		ff = fj
		goto aY
	}
	s = fj
d:
	fl = s
a3:
	if fl < 0 {
		goto i
	}
	i1 = Fn14448(m, b, b, l3)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	if i1 == 0 {
		j = d
		goto b
	}
	i3 = Fn14496(m, q, 1)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	if i3 == 0 {
		j = d
		goto b
	}
	cj = 0
	i5 = m.G0
	g = i5 - 16
	if l3 != 0 {
		goto a4
	}
	fm = cj
a5:
	if fm == 0 {
		goto a6
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)))
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if i6&4 == 0 {
		goto a7
	}
a8:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if B < C {
		goto a9
	}
	n = C
ba:
	if n <= 0 {
		aI = cj
		goto bb
	}
	ck = aG
	fo = cj
	cl = aF
	fp = n
bc:
	Q = *(*int32)(unsafe.Add(a, uint32(ck)))
	R = *(*int32)(unsafe.Add(a, uint32(cl)))
	fq = Q ^ R
	fr = 31
	cm = (Q - R ^ R | fq ^ Q) >> (uint(fr) % 32)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cm
	fs = -1
	ft = cm ^ fs
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ft
	cn = (R ^ (Q ^ (R - Q) | fq)) >> (uint(fr) % 32)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cn
	fu = cn ^ fs
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fu
	fv = 1
	fw = fu&(cm|fo&ft) | cn&fv
	fx = 4
	fy = fp - fv
	if fy != 0 {
		ck = ck + fx
		fo = fw
		cl = cl + fx
		fp = fy
		goto bc
	}
	aI = fw
bb:
	if B <= C {
		S = aI
		goto n
	}
	fH = B - n
	if fH&1 != 0 {
		goto bd
	}
	cr = aI
	cs = n
be:
	if fH == 1 {
		S = cr
		goto n
	}
	aK = aG + cs<<2
	fK = B - cs
	fL = cr
bf:
	ja = *(*int32)(unsafe.Add(a, uint32(aK)))
	if ja != 0 {
		goto bg
	}
	aL = -1
bh:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aL
	fM = -1
	fN = aL ^ fM
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fN
	jb = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	if jb != 0 {
		goto bi
	}
	aM = fM
bj:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aM
	fO = aM ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fO
	fP = 1
	fQ = fO&fP | aM&(fN&fP|fL&aL)
	fR = fK - 2
	if fR != 0 {
		aK = aK + 8
		fK = fR
		fL = fQ
		goto bf
	}
	S = fQ
n:
	if C <= B {
		t = S
		goto e
	}
	fS = C - n
	if fS&1 != 0 {
		goto bk
	}
	ct = S
	cu = n
bl:
	if fS == 1 {
		t = ct
		goto e
	}
	aO = aF + cu<<2
	fU = C - cu
	fV = ct
bm:
	jd = *(*int32)(unsafe.Add(a, uint32(aO)))
	if jd != 0 {
		goto bn
	}
	aP = -1
bo:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aP
	fW = -1
	fX = aP ^ fW
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fX
	je = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	if je != 0 {
		goto bp
	}
	aQ = fW
bq:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aQ
	fY = aQ ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fY
	fZ = fY | aQ&(fX|fV&aP)
	f0 = fU - 2
	if f0 != 0 {
		aO = aO + 8
		fU = f0
		fV = fZ
		goto bm
	}
	t = fZ
e:
	f1 = t
br:
	if f1 < 0 {
		goto i
	}
	jf = Fn14448(m, b, b, l3)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	if jf == 0 {
		j = d
		goto b
	}
	jh = Fn14496(m, q, 1)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	if jh == 0 {
		j = d
		goto b
	}
	cv = 0
	jj = m.G0
	h = jj - 16
	if l3 != 0 {
		goto bs
	}
	f2 = cv
bt:
	if f2 == 0 {
		goto bu
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)))
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if jk&4 == 0 {
		goto bv
	}
bw:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if D < E {
		goto bx
	}
	o = E
by:
	if o <= 0 {
		aU = cv
		goto bz
	}
	cw = aS
	f4 = cv
	cx = aR
	f5 = o
bA:
	T = *(*int32)(unsafe.Add(a, uint32(cw)))
	U = *(*int32)(unsafe.Add(a, uint32(cx)))
	f6 = T ^ U
	f7 = 31
	cy = (T - U ^ U | f6 ^ T) >> (uint(f7) % 32)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cy
	f8 = -1
	f9 = cy ^ f8
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f9
	cz = (U ^ (T ^ (U - T) | f6)) >> (uint(f7) % 32)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cz
	ga = cz ^ f8
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ga
	gb = 1
	gc = ga&(cy|f4&f9) | cz&gb
	gd = 4
	ge = f5 - gb
	if ge != 0 {
		cw = cw + gd
		f4 = gc
		cx = cx + gd
		f5 = ge
		goto bA
	}
	aU = gc
bz:
	if D <= E {
		V = aU
		goto o
	}
	gn = D - o
	if gn&1 != 0 {
		goto bB
	}
	cD = aU
	cE = o
bC:
	if gn == 1 {
		V = cD
		goto o
	}
	aW = aS + cE<<2
	gr = D - cE
	gs = cD
bD:
	jo = *(*int32)(unsafe.Add(a, uint32(aW)))
	if jo != 0 {
		goto bE
	}
	aX = -1
bF:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aX
	gt = -1
	gu = aX ^ gt
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = gu
	jp = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	if jp != 0 {
		goto bG
	}
	aY = gt
bH:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aY
	gv = aY ^ -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = gv
	gw = 1
	gx = gv&gw | aY&(gu&gw|gs&aX)
	gy = gr - 2
	if gy != 0 {
		aW = aW + 8
		gr = gy
		gs = gx
		goto bD
	}
	V = gx
o:
	if E <= D {
		u = V
		goto f
	}
	gz = E - o
	if gz&1 != 0 {
		goto bI
	}
	cF = V
	cG = o
bJ:
	if gz == 1 {
		u = cF
		goto f
	}
	a0 = aR + cG<<2
	gB = E - cG
	gC = cF
bK:
	jr = *(*int32)(unsafe.Add(a, uint32(a0)))
	if jr != 0 {
		goto bL
	}
	a1 = -1
bM:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a1
	gD = -1
	gE = a1 ^ gD
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = gE
	js = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	if js != 0 {
		goto bN
	}
	a2 = gD
bO:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a2
	gF = a2 ^ -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = gF
	gG = gF | a2&(gE|gC&a1)
	gH = gB - 2
	if gH != 0 {
		a0 = a0 + 8
		gB = gH
		gC = gG
		goto bK
	}
	u = gG
f:
	gI = u
bP:
	if gI < 0 {
		goto i
	}
	jt = Fn14448(m, b, b, l3)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	if jt == 0 {
		j = d
		goto b
	}
	jv = Fn14496(m, q, 1)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	if jv == 0 {
		j = d
		goto b
	}
	cH = 0
	jx = m.G0
	i = jx - 16
	if l3 != 0 {
		goto bQ
	}
	gJ = cH
bR:
	if gJ == 0 {
		goto bS
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if jy&4 == 0 {
		goto bT
	}
bU:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if F < G {
		goto bV
	}
	p = G
bW:
	if p <= 0 {
		a6 = cH
		goto bX
	}
	cI = a4
	gL = cH
	cJ = a3
	gM = p
bY:
	W = *(*int32)(unsafe.Add(a, uint32(cI)))
	X = *(*int32)(unsafe.Add(a, uint32(cJ)))
	gN = W ^ X
	gO = 31
	cK = (W - X ^ X | gN ^ W) >> (uint(gO) % 32)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cK
	gP = -1
	gQ = cK ^ gP
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = gQ
	cL = (X ^ (W ^ (X - W) | gN)) >> (uint(gO) % 32)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cL
	gR = cL ^ gP
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = gR
	gS = 1
	gT = gR&(cK|gL&gQ) | cL&gS
	gU = 4
	gV = gM - gS
	if gV != 0 {
		cI = cI + gU
		gL = gT
		cJ = cJ + gU
		gM = gV
		goto bY
	}
	a6 = gT
bX:
	if F <= G {
		Y = a6
		goto p
	}
	g4 = F - p
	if g4&1 != 0 {
		goto bZ
	}
	cP = a6
	cQ = p
b0:
	if g4 == 1 {
		Y = cP
		goto p
	}
	a8 = a4 + cQ<<2
	g7 = F - cQ
	g8 = cP
b1:
	jC = *(*int32)(unsafe.Add(a, uint32(a8)))
	if jC != 0 {
		goto b2
	}
	a9 = -1
b3:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a9
	g9 = -1
	ha = a9 ^ g9
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ha
	jD = *(*int32)(unsafe.Add(a, uint32(a8+4)))
	if jD != 0 {
		goto b4
	}
	ba = g9
b5:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ba
	hb = ba ^ -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = hb
	hc = 1
	hd = hb&hc | ba&(ha&hc|g8&a9)
	he = g7 - 2
	if he != 0 {
		a8 = a8 + 8
		g7 = he
		g8 = hd
		goto b1
	}
	Y = hd
p:
	if G <= F {
		v = Y
		goto g
	}
	hf = G - p
	if hf&1 != 0 {
		goto b6
	}
	cR = Y
	cS = p
b7:
	if hf == 1 {
		v = cR
		goto g
	}
	bc = a3 + cS<<2
	hh = G - cS
	hi = cR
b8:
	jF = *(*int32)(unsafe.Add(a, uint32(bc)))
	if jF != 0 {
		goto b9
	}
	bd = -1
ca:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bd
	hj = -1
	hk = bd ^ hj
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = hk
	jG = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	if jG != 0 {
		goto cb
	}
	be = hj
cc:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = be
	hl = be ^ -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = hl
	hm = hl | be&(hk|hi&bd)
	hn = hh - 2
	if hn != 0 {
		bc = bc + 8
		hh = hn
		hi = hm
		goto b8
	}
	v = hm
g:
	ho = v
cd:
	if 0 <= ho {
		goto ce
	}
i:
	jH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if jH == 0 {
		goto cf
	}
	jI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hp = jI
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hp
	jJ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	jK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = jJ ^ jK
	j = 1
b:
	if l4 != 0 {
		goto ch
	}
q:
	c7 = j
r:
	bj = c7
h:
	if l4 != 0 {
		goto ci
	}
s:
	return bj
a:
	return 0
H:
	c = l1
	goto j
I:
	hR = Fn14490(m, H, l1, l4)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	if hR != 0 {
		c = H
		goto j
	}
	bj = d
	goto h
J:
	hX = Fn14386(m, l4)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	b = hX
	goto K
ce:
	Fn15026(m)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	Fn15027(m, 8980315, 147, 8630537)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	hy = 0
	Fn15028(m, 3, 101, hy, hy)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	if l4 != 0 {
		goto cj
	}
t:
	c7 = 0
	goto r
L:
	dg = c
	goto M
N:
	dh = 0
	dV = base.B2i32(l3 == dh) - base.B2i32(c == dh)
	goto ai
ck:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dt = ab - h4
	if dt != 0 {
		r = dt
		goto c
	}
	br = 0
	if ab <= br {
		r = br
		goto c
	}
	du = ab<<2 - 4
	bs = du + Z
	dv = ab + 1
	bt = aa + du
cl:
	dw = *(*int32)(unsafe.Add(a, uint32(bt)))
	dx = *(*int32)(unsafe.Add(a, uint32(bs)))
	if dw == dx {
		goto cm
	}
	if uint32(dx) < uint32(dw) {
		goto cn
	}
	dA = -1
co:
	r = dA
	goto c
O:
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if h3&4 == 0 {
		goto ck
	}
	goto P
Q:
	k = w
	goto R
cm:
	dy = 4
	dz = dv - 1
	if 2 <= dz {
		bs = bs - dy
		dv = dz
		bt = bt - dy
		goto cl
	}
	r = br
	goto c
cn:
	dA = 1
	goto co
U:
	h5 = *(*int32)(unsafe.Add(a, uint32(aa+k<<2)))
	if h5 != 0 {
		goto cp
	}
	ad = -1
cq:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ad
	dC = ad ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dC
	dD = 1
	bu = dC&dD | ad&ac
	bv = k + dD
	goto V
cp:
	ad = 0
	goto cq
X:
	af = 0
	goto Y
Z:
	ag = 0
	goto aa
ab:
	h8 = *(*int32)(unsafe.Add(a, uint32(Z+k<<2)))
	if h8 != 0 {
		goto cr
	}
	ah = -1
cs:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ah
	dN = ah ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dN
	bw = dN | ah&L
	bx = k + 1
	goto ac
cr:
	ah = 0
	goto cs
ae:
	aj = 0
	goto af
ag:
	ak = 0
	goto ah
aj:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = dW
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = dW
	ib = Fn14411(m, b, c)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	if l4 != 0 {
		goto ct
	}
u:
	c7 = base.B2i32(ib != 0)
	goto r
ct:
	dX = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if dX != 0 {
		goto cu
	}
	id = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	dY = id - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = dY
	by = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	ie = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	al = *(*int32)(unsafe.Add(a, uint32(ie+dY<<2)))
	if uint32(by) <= uint32(al) {
		goto v
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	am = by - al
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = dZ - am
	bz = 1
	bA = (dZ - bz) & 15
	if am&bz == 0 {
		bB = am
		bC = bA
		goto w
	}
	d0 = 1
	d1 = am - d0
	if bA != 0 {
		bB = d1
		bC = bA - d0
		goto w
	}
	ig = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ih
	bB = d1
	bC = 15
w:
	if by == al+bz {
		goto v
	}
	bD = bC
	d2 = bB
cv:
	if bD == 0 {
		goto cw
	}
	bE = bD - 1
cx:
	if bE != 0 {
		goto cy
	}
	ik = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	il = *(*int32)(unsafe.Add(a, uint32(ik)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = il
	d3 = 15
cz:
	d4 = d2 - 2
	if d4 != 0 {
		bD = d3
		d2 = d4
		goto cv
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = al
	goto u
cu:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = dX - 1
	goto u
cw:
	ii = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ij
	bE = 15
	goto cx
cy:
	d3 = bE - 1
	goto cz
ak:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < d5 {
		goto cA
	}
	el = bF
cB:
	if bG != 0 {
		goto cC
	}
	em = 0
cD:
	ao = em
	goto l
cA:
	in = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = in
	an = bH
	d6 = bF
	d7 = d5
	d8 = bF
cE:
	if an != 0 {
		goto cF
	}
	bJ = -1
cG:
	d9 = 0
	ea = 16
	bK = *(*int32)(unsafe.Add(a, uint32(bI)))
	bL = int32(uint32(bK) >> (uint(ea) % 32))
	if bL != 0 {
		goto cH
	}
	eb = d9
cI:
	ec = 0
	if bL != 0 {
		goto cJ
	}
	bM = bK
cK:
	bN = int32(uint32(bM) >> 8)
	if bN != 0 {
		goto cL
	}
	ed = ec
cM:
	if bN != 0 {
		goto cN
	}
	bO = bM
cO:
	bP = int32(uint32(bO) >> 4)
	if bP != 0 {
		goto cP
	}
	ee = 0
cQ:
	if bP != 0 {
		goto cR
	}
	bQ = bO
cS:
	bR = int32(uint32(bQ) >> 2)
	if bR != 0 {
		goto cT
	}
	ef = 0
cU:
	if bR != 0 {
		goto cV
	}
	eg = bQ
cW:
	if an != 0 {
		goto cX
	}
	eh = eb | base.B2i32(bK != ec) | ed | ee | ef + base.B2i32(1 < uint32(eg))
cY:
	ei = (bJ^-1)&32 + d6 + eh
	ej = 1
	ek = d7 - ej
	if ek != 0 {
		bI = bI + 4
		an = an - ej
		d6 = ei
		d7 = ek
		d8 = bJ
		goto cE
	}
	el = ei
	goto cB
cF:
	bJ = d8
	goto cG
cH:
	eb = ea
	goto cI
cJ:
	bM = bL
	goto cK
cL:
	ed = 8
	goto cM
cN:
	bO = bN
	goto cO
cP:
	ee = 4
	goto cQ
cR:
	bQ = bP
	goto cS
cT:
	ef = 2
	goto cU
cV:
	eg = bR
	goto cW
cX:
	eh = d9
	goto cY
cC:
	em = el
	goto cD
al:
	ao = 0
	goto l
am:
	ep = eo
	goto an
ao:
	bU = bT
	goto ap
aq:
	eq = 8
	goto ar
as:
	bW = bV
	goto at
au:
	er = 4
	goto av
aw:
	bY = bX
	goto ax
ay:
	es = 2
	goto az
aA:
	et = bZ
	goto aB
aC:
	y = eu
	goto aD
aE:
	Fn14384(m, l4)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	ev = -1
	b0 = Fn14386(m, l4)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	if b0 == 0 {
		ap = ev
		goto x
	}
	it = Fn14426(m, b0, y)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	if it == 0 {
		ap = ev
		goto x
	}
	iv = Fn14396(m, l3+20, 0, b0, l3, l4)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	if iv != 0 {
		goto cZ
	}
	ew = -1
c0:
	ap = ew
x:
	if l4 != 0 {
		goto c1
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l3)+44)) = ap
	eF = ap
	goto aF
cZ:
	ew = y
	goto c0
c1:
	ex = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if ex != 0 {
		goto c2
	}
	ix = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	ey = ix - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = ey
	b1 = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	iy = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(iy+ey<<2)))
	if uint32(b1) <= uint32(aq) {
		goto z
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	ar = b1 - aq
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = ez - ar
	b2 = 1
	b3 = (ez - b2) & 15
	if ar&b2 == 0 {
		b4 = ar
		b5 = b3
		goto A
	}
	eA = 1
	eB = ar - eA
	if b3 != 0 {
		b4 = eB
		b5 = b3 - eA
		goto A
	}
	iz = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = iA
	b4 = eB
	b5 = 15
A:
	if b1 == aq+b2 {
		goto z
	}
	b6 = b5
	eC = b4
c3:
	if b6 == 0 {
		goto c4
	}
	b7 = b6 - 1
c5:
	if b7 != 0 {
		goto c6
	}
	iD = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = iE
	eD = 15
c7:
	eE = eC - 2
	if eE != 0 {
		b6 = eD
		eC = eE
		goto c3
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = aq
	goto y
c2:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = ex - 1
	goto y
c4:
	iB = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = iC
	b7 = 15
	goto c5
c6:
	eD = b7 - 1
	goto c7
aG:
	eG = b
	goto aH
aI:
	eH = 0
	fl = base.B2i32(l3 == eH) - base.B2i32(b == eH)
	goto a3
c8:
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	eT = av - iU
	if eT != 0 {
		s = eT
		goto d
	}
	cc = 0
	if av <= cc {
		s = cc
		goto d
	}
	eU = av<<2 - 4
	cd = eU + at
	eV = av + 1
	ce = au + eU
c9:
	eW = *(*int32)(unsafe.Add(a, uint32(ce)))
	eX = *(*int32)(unsafe.Add(a, uint32(cd)))
	if eW == eX {
		goto da
	}
	if uint32(eX) < uint32(eW) {
		goto db
	}
	e0 = -1
dc:
	s = e0
	goto d
aJ:
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if iT&4 == 0 {
		goto c8
	}
	goto aK
aL:
	l = z
	goto aM
da:
	eY = 4
	eZ = eV - 1
	if 2 <= eZ {
		cd = cd - eY
		eV = eZ
		ce = ce - eY
		goto c9
	}
	s = cc
	goto d
db:
	e0 = 1
	goto dc
aP:
	iV = *(*int32)(unsafe.Add(a, uint32(au+l<<2)))
	if iV != 0 {
		goto dd
	}
	ax = -1
de:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ax
	e2 = ax ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e2
	e3 = 1
	cf = e2&e3 | ax&aw
	cg = l + e3
	goto aQ
dd:
	ax = 0
	goto de
aS:
	az = 0
	goto aT
aU:
	aA = 0
	goto aV
aW:
	iY = *(*int32)(unsafe.Add(a, uint32(at+l<<2)))
	if iY != 0 {
		goto df
	}
	aB = -1
dg:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aB
	fd = aB ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = fd
	ch = fd | aB&P
	ci = l + 1
	goto aX
df:
	aB = 0
	goto dg
aZ:
	aD = 0
	goto a0
a1:
	aE = 0
	goto a2
a4:
	fm = b
	goto a5
a6:
	fn = 0
	f1 = base.B2i32(l3 == fn) - base.B2i32(b == fn)
	goto br
dh:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	fz = aH - i8
	if fz != 0 {
		t = fz
		goto e
	}
	co = 0
	if aH <= co {
		t = co
		goto e
	}
	fA = aH<<2 - 4
	cp = fA + aF
	fB = aH + 1
	cq = aG + fA
di:
	fC = *(*int32)(unsafe.Add(a, uint32(cq)))
	fD = *(*int32)(unsafe.Add(a, uint32(cp)))
	if fC == fD {
		goto dj
	}
	if uint32(fD) < uint32(fC) {
		goto dk
	}
	fG = -1
dl:
	t = fG
	goto e
a7:
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if i7&4 == 0 {
		goto dh
	}
	goto a8
a9:
	n = B
	goto ba
dj:
	fE = 4
	fF = fB - 1
	if 2 <= fF {
		cp = cp - fE
		fB = fF
		cq = cq - fE
		goto di
	}
	t = co
	goto e
dk:
	fG = 1
	goto dl
bd:
	i9 = *(*int32)(unsafe.Add(a, uint32(aG+n<<2)))
	if i9 != 0 {
		goto dm
	}
	aJ = -1
dn:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aJ
	fI = aJ ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fI
	fJ = 1
	cr = fI&fJ | aJ&aI
	cs = n + fJ
	goto be
dm:
	aJ = 0
	goto dn
bg:
	aL = 0
	goto bh
bi:
	aM = 0
	goto bj
bk:
	jc = *(*int32)(unsafe.Add(a, uint32(aF+n<<2)))
	if jc != 0 {
		goto do
	}
	aN = -1
dp:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aN
	fT = aN ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fT
	ct = fT | aN&S
	cu = n + 1
	goto bl
do:
	aN = 0
	goto dp
bn:
	aP = 0
	goto bo
bp:
	aQ = 0
	goto bq
bs:
	f2 = b
	goto bt
bu:
	f3 = 0
	gI = base.B2i32(l3 == f3) - base.B2i32(b == f3)
	goto bP
dq:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gf = aT - jm
	if gf != 0 {
		u = gf
		goto f
	}
	cA = 0
	if aT <= cA {
		u = cA
		goto f
	}
	gg = aT<<2 - 4
	cB = gg + aR
	gh = aT + 1
	cC = aS + gg
dr:
	gi = *(*int32)(unsafe.Add(a, uint32(cC)))
	gj = *(*int32)(unsafe.Add(a, uint32(cB)))
	if gi == gj {
		goto ds
	}
	if uint32(gj) < uint32(gi) {
		goto dt
	}
	gm = -1
du:
	u = gm
	goto f
bv:
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if jl&4 == 0 {
		goto dq
	}
	goto bw
bx:
	o = D
	goto by
ds:
	gk = 4
	gl = gh - 1
	if 2 <= gl {
		cB = cB - gk
		gh = gl
		cC = cC - gk
		goto dr
	}
	u = cA
	goto f
dt:
	gm = 1
	goto du
bB:
	jn = *(*int32)(unsafe.Add(a, uint32(aS+o<<2)))
	if jn != 0 {
		goto dv
	}
	aV = -1
dw:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aV
	gp = aV ^ -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = gp
	gq = 1
	cD = gp&gq | aV&aU
	cE = o + gq
	goto bC
dv:
	aV = 0
	goto dw
bE:
	aX = 0
	goto bF
bG:
	aY = 0
	goto bH
bI:
	jq = *(*int32)(unsafe.Add(a, uint32(aR+o<<2)))
	if jq != 0 {
		goto dx
	}
	aZ = -1
dy:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aZ
	gA = aZ ^ -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = gA
	cF = gA | aZ&V
	cG = o + 1
	goto bJ
dx:
	aZ = 0
	goto dy
bL:
	a1 = 0
	goto bM
bN:
	a2 = 0
	goto bO
bQ:
	gJ = b
	goto bR
bS:
	gK = 0
	ho = base.B2i32(l3 == gK) - base.B2i32(b == gK)
	goto cd
dz:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jA = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gW = a5 - jA
	if gW != 0 {
		v = gW
		goto g
	}
	cM = 0
	if a5 <= cM {
		v = cM
		goto g
	}
	gX = a5<<2 - 4
	cN = gX + a3
	gY = a5 + 1
	cO = a4 + gX
dA:
	gZ = *(*int32)(unsafe.Add(a, uint32(cO)))
	g0 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if gZ == g0 {
		goto dB
	}
	if uint32(g0) < uint32(gZ) {
		goto dC
	}
	g3 = -1
dD:
	v = g3
	goto g
bT:
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if jz&4 == 0 {
		goto dz
	}
	goto bU
bV:
	p = F
	goto bW
dB:
	g1 = 4
	g2 = gY - 1
	if 2 <= g2 {
		cN = cN - g1
		gY = g2
		cO = cO - g1
		goto dA
	}
	v = cM
	goto g
dC:
	g3 = 1
	goto dD
bZ:
	jB = *(*int32)(unsafe.Add(a, uint32(a4+p<<2)))
	if jB != 0 {
		goto dE
	}
	a7 = -1
dF:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a7
	g5 = a7 ^ -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g5
	g6 = 1
	cP = g5&g6 | a7&a6
	cQ = p + g6
	goto b0
dE:
	a7 = 0
	goto dF
b2:
	a9 = 0
	goto b3
b4:
	ba = 0
	goto b5
b6:
	jE = *(*int32)(unsafe.Add(a, uint32(a3+p<<2)))
	if jE != 0 {
		goto dG
	}
	bb = -1
dH:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bb
	hg = bb ^ -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = hg
	cR = hg | bb&Y
	cS = p + 1
	goto b7
dG:
	bb = 0
	goto dH
b9:
	bd = 0
	goto ca
cb:
	be = 0
	goto cc
cf:
	hp = 0
	goto cg
ch:
	hq = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if hq != 0 {
		goto dI
	}
	jL = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	hr = jL - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = hr
	cT = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	jM = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(jM+hr<<2)))
	if uint32(cT) <= uint32(bf) {
		goto B
	}
	hs = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	bg = cT - bf
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = hs - bg
	cU = 1
	cV = (hs - cU) & 15
	if bg&cU == 0 {
		cW = bg
		cX = cV
		goto C
	}
	ht = 1
	hu = bg - ht
	if cV != 0 {
		cW = hu
		cX = cV - ht
		goto C
	}
	jN = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = jO
	cW = hu
	cX = 15
C:
	if cT == bf+cU {
		goto B
	}
	cY = cX
	hv = cW
dJ:
	if cY == 0 {
		goto dK
	}
	cZ = cY - 1
dL:
	if cZ != 0 {
		goto dM
	}
	jR = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = jS
	hw = 15
dN:
	hx = hv - 2
	if hx != 0 {
		cY = hw
		hv = hx
		goto dJ
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = bf
	goto q
dI:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = hq - 1
	goto q
dK:
	jP = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = jQ
	cZ = 15
	goto dL
dM:
	hw = cZ - 1
	goto dN
cj:
	hz = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if hz != 0 {
		goto dO
	}
	jW = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	hA = jW - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = hA
	c0 = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	jX = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(jX+hA<<2)))
	if uint32(c0) <= uint32(bh) {
		goto D
	}
	hB = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	bi = c0 - bh
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = hB - bi
	c1 = 1
	c2 = (hB - c1) & 15
	if bi&c1 == 0 {
		c3 = bi
		c4 = c2
		goto E
	}
	hC = 1
	hD = bi - hC
	if c2 != 0 {
		c3 = hD
		c4 = c2 - hC
		goto E
	}
	jY = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = jZ
	c3 = hD
	c4 = 15
E:
	if c0 == bh+c1 {
		goto D
	}
	c5 = c4
	hE = c3
dP:
	if c5 == 0 {
		goto dQ
	}
	c6 = c5 - 1
dR:
	if c6 != 0 {
		goto dS
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = j3
	hF = 15
dT:
	hG = hE - 2
	if hG != 0 {
		c5 = hF
		hE = hG
		goto dP
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = bh
	goto t
dO:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = hz - 1
	goto t
dQ:
	j0 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = j1
	c6 = 15
	goto dR
dS:
	hF = c6 - 1
	goto dT
ci:
	hH = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if hH != 0 {
		goto dU
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	hI = j4 - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = hI
	c8 = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	j5 = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(j5+hI<<2)))
	if uint32(c8) <= uint32(bk) {
		goto F
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	bl = c8 - bk
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = hJ - bl
	c9 = 1
	da = (hJ - c9) & 15
	if bl&c9 == 0 {
		db = bl
		dc = da
		goto G
	}
	hK = 1
	hL = bl - hK
	if da != 0 {
		db = hL
		dc = da - hK
		goto G
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = j7
	db = hL
	dc = 15
G:
	if c8 == bk+c9 {
		goto F
	}
	dd = dc
	hM = db
dV:
	if dd == 0 {
		goto dW
	}
	de = dd - 1
dX:
	if de != 0 {
		goto dY
	}
	ka = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = kb
	hN = 15
dZ:
	hO = hM - 2
	if hO != 0 {
		dd = hN
		hM = hO
		goto dV
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = bk
	goto s
dU:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = hH - 1
	goto s
dW:
	j8 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = j9
	de = 15
	goto dX
dY:
	hN = de - 1
	goto dZ
}
func Fn14713(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, e, t, b, L, N, u, O, P, v, Q, R, l, S, d, T int32
	var U, V, W, h, X, Y, Z, f, aa, n, ab, ac, ad, g, ae, c int32
	var af, ag, w, ah, ai, x, aj, o, ak, y, al, am, i, z, an, j int32
	var q, p, ao, ap, aq, k, ar, A, B, C, D, E, as, r, F, at int32
	var au, av, G, aw, ax, H, I, J, ay, az, s int32
	var aA int64
	K = m.G0
	e = K - 32
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = Fn14690(m, l1, t)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	u = N
h:
	if u <= 0 {
		goto i
	}
	if b == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	l = R
k:
	Fn14714(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = Fn15906(m, 8, 8982486, 73)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	U = Fn15811(m, l, 12, 8982486, 78)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	W = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	h = Fn15822(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if Y == 0 {
		goto b
	}
	if h == 0 {
		goto c
	}
	if l0 == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)+80))
	if Z != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = l0
c:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	if l == 0 {
		goto l
	}
	f = 0
m:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	n = 0
	if b == n {
		g = n
		goto d
	}
	if f < 0 {
		g = n
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if ab <= f {
		g = n
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+f<<2)))
	g = ad
d:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = Fn14690(m, l1, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if c == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	w = ag
o:
	if w <= 0 {
		goto p
	}
	o = aa + f*12
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = Fn15919(m, ak, 8982486, 99)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	if y == 0 {
		goto b
	}
	if c == 0 {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	i = am
r:
	z = Fn15811(m, i, 8, 8982486, 103)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = z
	if z == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = i
	if i != 0 {
		goto s
	}
t:
	I = 1
	J = f + I
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(J) < uint32(ay) {
		f = J
		goto m
	}
	s = I
f:
	m.G0 = e + 32
	return s
b:
	Fn14714(m, l0)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		s = 0
		goto f
	}
a:
	return 0
g:
	u = -1
	goto h
i:
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15027(m, 8982486, 67, 8474722)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if b != 0 {
		goto u
	}
	v = 120
v:
	Fn15028(m, 14, v, 8560288, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
u:
	v = 119
	goto v
j:
	l = -1
	goto k
l:
	s = 1
	goto f
n:
	w = -1
	goto o
p:
	Fn15026(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn15027(m, 8982486, 95, 8474722)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aA
	if c != 0 {
		goto w
	}
	x = 118
x:
	Fn15028(m, 14, x, 8560408, e+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
w:
	x = 117
	goto x
q:
	i = -1
	goto r
s:
	j = 0
	q = 4
y:
	p = 0
	if c == p {
		k = p
		goto e
	}
	if j < 0 {
		k = p
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao <= j {
		k = p
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+j<<2)))
	k = aq
e:
	ar = *(*int32)(unsafe.Add(a, uint32(o)+4))
	A = ar + q
	B = A - 4
	C = *(*int32)(unsafe.Add(a, uint32(k)+4))
	D = 46
	E = Fn28014(m, C, D)
	a = m.M
	as = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if as == D {
		goto z
	}
	r = 0
A:
	if r != 0 {
		goto B
	}
	F = C
C:
	at = Fn15919(m, F, 8982486, 118)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = at
	av = *(*int32)(unsafe.Add(a, uint32(k)+8))
	G = Fn15919(m, av, 8982486, 119)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = G
	ax = *(*int32)(unsafe.Add(a, uint32(B)))
	if ax == 0 {
		goto b
	}
	if G == 0 {
		goto b
	}
	H = j + 1
	if i != H {
		j = H
		q = q + 8
		goto y
	}
	goto t
z:
	r = E
	goto A
B:
	F = r + 1
	goto C
}
func Fn14719(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, V, y, g, z, W, e, b, r, X, A, h, B, i, Y, Z int32
	var aa, j, C, ab, s, D, ac, E, ad, ae, F, af, G, t, ag, H int32
	var u, ah, I, J, c, K, k, ai, aj, ak, l, n, al, L, am, o int32
	var an, ao, ap, p, N, aq, O, v, P, ar, Q, f, as, R, S, at int32
	var au, T, av, aw, d, q, ax, U, ay, az, aA, aB, aC, w int32
	x = 0
	V = m.G0
	y = 16
	g = V - y
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	z = -1
	W = m.G0
	e = W - y
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	b = g + 12
	if b != 0 {
		goto j
	}
	u = 1
k:
	if l0 == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = ah
m:
	if I <= 0 {
		goto n
	}
	J = 2
	c = 0
o:
	if b != 0 {
		goto p
	}
	o = 0
	if l0 == o {
		p = o
		goto c
	}
	if c < 0 {
		p = o
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	if an <= c {
		p = o
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+c<<2)))
	p = ap
c:
	N = Fn14716(m, p, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if N == -1 {
		goto d
	}
	O = N
q:
	v = O + J + 2
	P = c + 1
	if l0 == 0 {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = ar
s:
	if P < Q {
		J = v
		c = P
		goto o
	}
	if 65535 < uint32(v) {
		goto d
	}
	f = v
t:
	if b == 0 {
		d = f
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	R = f - 2
	S = 8
	at = R<<(uint(S)%32) | int32(uint32(R&65280)>>(uint(S)%32))
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(at)
	if u == 0 {
		d = f
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = au + f
	d = f
b:
	m.G0 = e + 16
	if d == -1 {
		w = z
		goto g
	}
	q = Fn14153(m, 4)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if q == 0 {
		goto u
	}
	Fn14152(m, q, U, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = Fn14206(m, q, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn14151(m, q)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	w = aA
g:
	m.G0 = g + 16
	return w
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r != 0 {
		H = r
		goto h
	}
	if l0 == 0 {
		goto v
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = X
w:
	if A <= 0 {
		goto x
	}
	h = 0
	B = 2
y:
	i = 0
	if l0 == i {
		j = i
		goto e
	}
	if h < 0 {
		j = i
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Y <= h {
		j = i
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+h<<2)))
	j = aa
e:
	C = Fn14716(m, j, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if C == -1 {
		goto z
	}
	s = C + B + 2
	D = h + 1
	if l0 == 0 {
		goto A
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = ac
B:
	if D < E {
		h = D
		B = s
		goto y
	}
	if uint32(s) < 65536 {
		G = s
		goto i
	}
z:
	Fn15026(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn15027(m, 8978033, 328, 9020938)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	F = 0
	Fn15028(m, 50, 105, F, F)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	d = -1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H + 2
	u = base.B2i32(r != 0)
	goto k
i:
	t = Fn15905(m, G, 8978033, 331)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		H = t
		goto h
	}
	d = -1
	goto b
v:
	A = -1
	goto w
x:
	G = 2
	goto i
a:
	return 0
A:
	E = -1
	goto B
d:
	T = -1
	if u != 0 {
		d = T
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15908(m, av, 8978033, 366)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	d = T
	goto b
l:
	I = -1
	goto m
n:
	f = 2
	goto t
p:
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K + 2
	k = 0
	if l0 == k {
		l = k
		goto f
	}
	if c < 0 {
		l = k
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ai <= c {
		l = k
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+c<<2)))
	l = ak
f:
	n = Fn14716(m, l, e+12)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if n == -1 {
		goto d
	}
	L = 8
	am = n<<(uint(L)%32) | int32(uint32(n&65280)>>(uint(L)%32))
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(am)
	O = n
	goto q
r:
	Q = -1
	goto s
u:
	Fn15908(m, U, 8978033, 402)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	w = z
	goto g
}
func Fn14799(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, x, c, y, z, A, B, C, l, D, b, E, F, G, n, H int32
	var I, d, J, K, L, o, N, O, P, Q, p, R, S, q, T, U int32
	var r, s, V, W, X, i, Y, Z, t, aa, ab, ac, u, ad, v, ae int32
	var af, ag, ah, w, ai, aj, ak, j, al, am, an, k, ao, e, f, g int32
	var ap, aq, ar, as, at int32
	h = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	if l0 == h {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if y == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if z&2 != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if A != 0 {
		goto d
	}
c:
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8990280, 1030, 8411006)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 16, 786690, l, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	e = h
	f = 0
	g = h
b:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15910(m, ap, g, 8990280, 1085)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn15908(m, ar, 8990280, 1086)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn14193(m, f, 23371980)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.G0 = c + 16
	return e
d:
	b = Fn14198(m, 23371980)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	d = Fn14848(m, l0, c+12)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if d <= 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn14152(m, O, P, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p&1 != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = Fn14795(m, R, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	if q == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = U
j:
	if r&2 == 0 {
		goto k
	}
l:
	w = Fn14188(m, b, l1, 23371980)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if w != 0 {
		e = w
		f = b
		g = d
		goto b
	}
	Fn15026(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn15027(m, 8990280, 1080, 8411006)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 16, 524304, j, j)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		e = j
		f = b
		g = d
		goto b
	}
a:
	return 0
f:
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8990280, 1035, 8411006)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 16, 524304, n, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto e
g:
	Fn15026(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15027(m, 8990280, 1044, 8411006)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 16, 524304, o, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = h
	f = b
	g = d
	goto b
i:
	Fn15026(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn15027(m, 8990280, 1055, 8411006)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 16, 524304, k, k)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	e = k
	f = b
	g = d
	goto b
h:
	r = p
	goto j
k:
	s = Fn14153(m, 3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	if s == 0 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = Fn14844(m, l0, Z, c+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if t <= 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0 | ae&-16 | 8
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn14152(m, af, ag, t)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto l
m:
	Fn15026(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15027(m, 8990280, 1063, 8411006)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 16, 524301, i, i)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = i
	f = b
	g = d
	goto b
n:
	Fn15026(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15027(m, 8990280, 1070, 8411006)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 16, 524304, u, u)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = 0
	f = b
	g = d
	goto b
}
func Fn14816(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, P, e, j, y, p, z, Q, A, B, q, C, r, D, R, E int32
	var F, G, s, S, t, T, U, V, H, n, W, X, Y, Z, aa, f int32
	var h, u, ab, ac, k, ad, ae, af, ag, ah, ai, l, v, aj, w, ak int32
	var al, am, I, an, ao, ap, J, aq, ar, as, at, K, i, au, av, aw int32
	var ax, ay, az, aA, aB, L, aC, g, x, aD, aE, aF, N, o, aG, aH int32
	var aI, aJ, aK, b, c, aL, aM, aN, aO, aP, aQ, O int32
	d = 0
	P = m.G0
	e = P - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j != 0 {
		goto h
	}
	O = d
i:
	m.G0 = e + 16
	return O
h:
	if l1 == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y == 0 {
		goto e
	}
	p = l1
	z = y
j:
	Q = Fn28015(m, 8991905, z)
	a = m.M
	if Q == 0 {
		goto k
	}
	A = p + 20
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != 0 {
		p = A
		z = B
		goto j
	}
e:
	q = 0
l:
	if l2 != 0 {
		goto m
	}
	s = d
n:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	t = Fn14379(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if t == 0 {
		goto o
	}
	if q != 0 {
		goto p
	}
	f = d
q:
	if l2 == 0 {
		goto d
	}
	if s == 0 {
		goto d
	}
	h = 0
	u = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if u == h {
		b = h
		c = f
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ab == 0 {
		b = h
		c = f
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)+4))
	k = Fn14408(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	if k == 0 {
		b = h
		c = f
		goto b
	}
	ae = Fn14412(m, k, ac+2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		b = h
		c = f
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ag | 4
	ah = Fn15988(m, s, e+12)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		b = h
		c = f
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v == 0 {
		g = d
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if aj == 0 {
		g = d
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if w == 0 {
		g = d
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if ak == 0 {
		g = d
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	I = *(*int32)(unsafe.Add(a, uint32(am)+164))
	if I != 0 {
		goto r
	}
s:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	if J != 0 {
		goto t
	}
u:
	if l == 0 {
		goto v
	}
	i = Fn14410(m, l)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if i == 0 {
		g = d
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = av | 4
	aw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ax = Fn14412(m, i, aw+2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto w
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn14404(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	L = 1
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aC + L
	g = L
c:
	x = g
f:
	if x == 0 {
		b = h
		c = f
		goto b
	}
d:
	if f != 0 {
		goto x
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aF == 0 {
		goto y
	}
	N = 0
	o = Fn14857(m, j)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if o == 0 {
		goto z
	}
	aH = Fn14838(m, l0, o)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		b = N
		c = o
		goto b
	}
	aJ = Fn14830(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	b = base.B2i32(aJ != 0)
	c = o
b:
	Fn14383(m, t)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn14404(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn15908(m, aO, 8987195, 502)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn14854(m, c)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	O = b
	goto i
k:
	q = p
	goto l
m:
	if l1 == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C == 0 {
		goto g
	}
	r = l1
	D = C
A:
	R = Fn28015(m, 8426841, D)
	a = m.M
	if R == 0 {
		goto B
	}
	E = r + 20
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F != 0 {
		r = E
		D = F
		goto A
	}
g:
	G = 0
C:
	s = G
	goto n
B:
	G = r
	goto C
a:
	return 0
o:
	b = 0
	c = d
	goto b
p:
	U = Fn15993(m, q, e+8, 0, e+4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto D
	}
	H = 0
	n = Fn14857(m, j)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if n == 0 {
		goto E
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = Fn14892(m, j, n, X, Y, t)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		b = H
		c = n
		goto b
	}
	f = n
	goto q
D:
	b = 0
	c = d
	goto b
E:
	b = H
	c = 0
	goto b
r:
	an = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l0, l)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		g = d
		goto c
	}
	goto s
t:
	aq = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0, l)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		g = d
		goto c
	}
	goto u
v:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn14404(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K
	x = K
	goto f
w:
	Fn14404(m, i)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	x = 0
	goto f
x:
	aD = Fn14838(m, l0, f)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	b = base.B2i32(aD != 0)
	c = f
	goto b
y:
	b = 1
	c = 0
	goto b
z:
	b = N
	c = 0
	goto b
}
func Fn15516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, A, c, k, l, B, C, D, E, F, G, H, I, u, J, n int32
	var f, o, h, K, L, N, d, O, p, P, Q, R, S, v, w, T int32
	var i, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, x, af, q, g int32
	var r, j, ag, ah, ai, e, aj, s, ak, al, am, an, y, z, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, b int32
	t = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	if l1 == t {
		b = t
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if k == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == l1 {
		b = k
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if B == C {
		goto l
	}
m:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if base.B2i32(G == 1) == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if H != I {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if u == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	n = J
p:
	if n <= 0 {
		goto e
	}
	f = 0
q:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	h = 0
	if o == h {
		d = h
		goto c
	}
	if f < 0 {
		d = h
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if K <= f {
		d = h
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L+f<<2)))
	d = N
c:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if O&l2 != l2 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if l1 == p {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if P != Q {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	S = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if R == S {
		goto g
	}
f:
	v = f + 1
	if n != v {
		f = v
		goto q
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	T = *(*int32)(unsafe.Add(a, uint32(w)+120))
	if T == 0 {
		goto r
	}
	i = 0
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = Fn15531(m, w, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V == 0 {
		b = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Z = Fn15540(m, X, Y, l2, 9772, c+4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z == 0 {
		b = i
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if base.B2i32(ac == 1) == 0 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if x == 0 {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	q = af
u:
	if q <= 0 {
		goto h
	}
	g = 0
v:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	j = 0
	if r == j {
		e = j
		goto d
	}
	if g < 0 {
		e = j
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if ag <= g {
		e = j
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+g<<2)))
	e = ai
d:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aj&l2 != l2 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if l1 == s {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if ak != al {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	an = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if am == an {
		goto j
	}
i:
	y = g + 1
	if q != y {
		g = y
		goto v
	}
h:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if ar != as {
		goto w
	}
x:
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = Fn15518(m, l0, l1, au, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av == 0 {
		goto y
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = aA
a:
	m.G0 = c + 16
	return b
k:
	b = 0
	goto a
l:
	D = *(*int32)(unsafe.Add(a, uint32(l)+20))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if D == E {
		b = k
		goto a
	}
	goto m
n:
	b = 0
	goto a
g:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = aq
	goto a
o:
	n = -1
	goto p
r:
	b = 0
	goto a
b:
	return 0
s:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn15534(m, l1, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	b = i
	goto a
t:
	q = -1
	goto u
z:
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if z == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn15534(m, l1, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	b = z
	goto a
j:
	goto z
w:
	Fn15517(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	goto x
y:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn15534(m, l1, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	b = i
	goto a
}
func Fn15655(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, y, c, z, A, f, k, l, i, B, C, D, E, F, j, n int32
	var g, G, H, I, o, J, K, L, b, p, q, N, O, P, Q, R int32
	var S, T, U, r, V, s, W, h, X, Y, Z, t, aa, ab, ac, ad int32
	var ae, af, u, ag, ah, ai, aj, ak, al, am, an, ao, ap, v, w, aq int32
	var ar, as, at, au, av, aw, x, d int32
	e = 0
	y = m.G0
	c = y - 48
	m.G0 = c
	if l0 == e {
		d = e
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if z == 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if f == 0 {
		d = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch i + 1 {
	case 0:
		j = l
		goto h
	case 1:
		goto i
	default:
	}
	E = Fn16136(m, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = E
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto j
	}
	Fn15660(m, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = 0
	p = L
k:
	q = 0
	N = Fn15656(m, p, i, q, -1, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto l
	}
m:
	if b == 0 {
		d = e
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v - w
	if v <= w {
		goto n
	}
c:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	d = x
b:
	m.G0 = c + 48
	return d
f:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if A == 0 {
		d = e
		goto b
	}
	goto g
i:
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8988551, 2022, 8936762)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	Fn15028(m, 6, 786691, 9109761, c+32)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		d = e
		goto b
	}
a:
	return 0
j:
	g = Fn15661(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if g != 0 {
		b = g
		p = g
		goto k
	}
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8988551, 2036, 8936762)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 6, 524294, o, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = e
	goto b
l:
	if k != 0 {
		goto o
	}
p:
	d = 1
	goto b
d:
	Fn15026(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn15027(m, 8988551, 2076, 8936762)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	Fn15028(m, 6, 205, 8569747, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto m
e:
	Fn15712(m, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto d
o:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+152))
	if R == 0 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if r == 0 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)+40))
	s = V
s:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = Fn15713(m, s, W, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if h == 0 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+152))
	ae = Fn15540(m, f, k, 135, ad, h)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+144))
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ak)+64)) = ai
	Fn15712(m, h)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto p
q:
	Fn15026(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15027(m, 8988551, 2049, 8936762)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	Fn15028(m, 6, 206, 8569747, c+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
r:
	s = 0
	goto s
t:
	Fn15026(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn15027(m, 8988551, 2060, 8936762)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	t = 0
	Fn15028(m, 6, 524294, t, t)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
n:
	Fn15660(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn15879(m, 17, b, b+40)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn16110(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn16527(m, au, 10073)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn15908(m, b, 8988551, 1769)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn15778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, J, b, K, q, e, L, r, s, t, N, O, P, Q, R, S int32
	var T, U, V, W, X, g, u, h, i, v, j, Y, k, Z, w, aa int32
	var ab, x, ac, ad, y, ae, af, z, A, ag, ah, ai, aj, ak, al, am int32
	var an, l, n, B, o, ao, p, ap, C, aq, ar, D, as, at, E, au int32
	var av, F, G, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, H int32
	var I, f, aI, aJ, c int32
	d = 0
	J = m.G0
	b = J - 304
	m.G0 = b
	if l3 != 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q != 0 {
		e = q
		goto d
	}
	c = d
b:
	m.G0 = b + 304
	return c
d:
	if e == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	r = 1
	s = int32(uint32(L)>>(uint(r)%32)) & r
i:
	if s != 0 {
		c = d
		goto b
	}
	if l1 != 0 {
		goto j
	}
k:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aG = Fn15097(m, aE, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	H = 0
	I = base.B2i32(aG != H)
	if l1 == H {
		c = I
		goto b
	}
	f = I
c:
	Fn15911(m, b, 144)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn15911(m, b+160, 144)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	c = f
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l3
	e = l3
	goto d
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3 == K {
		goto e
	}
	if l1 == 0 {
		c = d
		goto b
	}
	if l2 < 0 {
		c = d
		goto b
	}
	goto e
h:
	s = 0
	goto i
j:
	t = Fn15177(m, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 144 < uint32(t) {
		c = d
		goto b
	}
	if t < l2 {
		goto l
	}
	if l2 < 0 {
		c = d
		goto b
	}
	if l2 != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l2
	g = l2
o:
	if g == 144 {
		goto f
	}
	u = 144 - g
	if u == 0 {
		goto f
	}
	base.MemoryFill(m, g+b, int32(0), u)
f:
	h = -144
p:
	i = b + 160 + h
	v = 144
	j = b + h
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j+v))))
	k = 54
	Z = Y ^ k
	*(*uint8)(unsafe.Add(a, uint32(i+v))) = uint8(Z)
	w = 145
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j+w))))
	ab = aa ^ k
	*(*uint8)(unsafe.Add(a, uint32(i+w))) = uint8(ab)
	x = 146
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j+x))))
	ad = ac ^ k
	*(*uint8)(unsafe.Add(a, uint32(i+x))) = uint8(ad)
	y = 147
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j+y))))
	af = ae ^ k
	*(*uint8)(unsafe.Add(a, uint32(i+y))) = uint8(af)
	z = h + 4
	if z != 0 {
		h = z
		goto p
	}
	A = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ah = Fn15089(m, ag, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		f = A
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = Fn15177(m, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn15090(m, aj, b+160, ak)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		f = A
		goto c
	}
	l = -144
q:
	n = b + 160 + l
	B = 144
	o = b + l
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(o+B))))
	p = 92
	ap = ao ^ p
	*(*uint8)(unsafe.Add(a, uint32(n+B))) = uint8(ap)
	C = 145
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(o+C))))
	ar = aq ^ p
	*(*uint8)(unsafe.Add(a, uint32(n+C))) = uint8(ar)
	D = 146
	as = int32(*(*uint8)(unsafe.Add(a, uint32(o+D))))
	at = as ^ p
	*(*uint8)(unsafe.Add(a, uint32(n+D))) = uint8(at)
	E = 147
	au = int32(*(*uint8)(unsafe.Add(a, uint32(o+E))))
	av = au ^ p
	*(*uint8)(unsafe.Add(a, uint32(n+E))) = uint8(av)
	F = l + 4
	if F != 0 {
		l = F
		goto q
	}
	G = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ax = Fn15089(m, aw, e)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		f = G
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = Fn15177(m, e)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn15090(m, az, b+160, aA)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		f = G
		goto c
	}
	goto k
a:
	return 0
l:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = Fn15089(m, O, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		c = d
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = Fn15090(m, R, l1, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		c = d
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = Fn15092(m, U, b, b+156)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		c = d
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+156))
	g = X
	goto o
m:
	base.MemoryCopy(m, b, l1, l2)
	goto n
}
func Fn15979(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, r, s, f, t, b, u, v, g, w, x, y, z, A, B, h int32
	var C, D, E, F, i, G, H, j, I, J, K, k, L, N, l, O int32
	var P, Q, R, S, T, n, U, V, W, o, X, Y, Z, p, aa int32
	var q, d int64
	var c float64
	if l1 != 0 {
		goto c
	}
	e = 0
d:
	if e == 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch x - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
	Fn15026(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn15027(m, 8978721, 624, 9193080)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 15, 129, p, p)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return 0
c:
	e = l0
	goto d
e:
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8978721, 550, 9193080)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 15, 786690, f, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return 0
	}
a:
	return 0
f:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8978721, 555, 9193080)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 15, 786690, g, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
i:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if R == 8 {
		goto j
	}
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15027(m, 8978721, 620, 9193080)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 15, 130, o, o)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return 0
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch F - 4 {
	case 0:
		goto k
	default:
	case 4:
		goto l
	}
	P = Fn15980(m, l0, l1, 4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return P
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch y - 4 {
	case 0:
		goto m
	default:
	case 4:
		goto n
	}
	D = Fn15980(m, l0, l1, 4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return D
n:
	q = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint64(q) <= 4294967295 {
		goto o
	}
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8978721, 573, 9193080)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 15, 126, h, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	return 1
o:
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(q)
	return 1
l:
	d = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint64(d) <= 4294967295 {
		goto p
	}
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if d < 0 {
		goto q
	}
	Fn15027(m, 8978721, 601, 9193080)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 15, 126, l, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return 0
k:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 <= i {
		goto r
	}
	Fn15026(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15027(m, 8978721, 590, 9193080)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 15, 125, j, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	return 1
p:
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(d)
	return 1
q:
	Fn15027(m, 8978721, 599, 9193080)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 15, 125, k, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return 0
j:
	c = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ge(c, float64(0)) == 0 {
		goto b
	}
	if base.F64_le(c, float64(4.294967295e+09)) == 0 {
		goto b
	}
	if base.F64_ne(c, base.F64_trunc(c)) == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_trunc_sat_f64_u(c)
		return 1
	}
b:
	Fn15026(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15027(m, 8978721, 617, 9193080)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 15, 123, n, n)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return 0
}
func Fn16688(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, b, h, O, i, c, P, Q, R, l, w, S, T, n, x, U int32
	var o, f, V, W, y, z, X, Y, A, B, Z, j, d, aa, ab, ac int32
	var p, C, ad, ae, q, D, af, r, g, ag, ah, E, F, ai, aj, G int32
	var H, s, t, u, I, J, K, v, L, k, e int32
	N = m.G0
	b = N - 32
	m.G0 = b
	h = -1
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch O {
	case 0:
		goto i
	case 1:
		goto j
	default:
		e = h
	}
a:
	m.G0 = b + 32
	return e
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch Z {
	case 0:
		goto k
	case 1:
		goto l
	default:
		e = h
		goto a
	}
j:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(U)))
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(l2) < uint32(f) {
		e = h
		goto a
	}
	if f == 0 {
		goto c
	}
	if f != 0 {
		goto m
	}
n:
	W = *(*int32)(unsafe.Add(a, uint32(o)+12))
	y = W & 7
	if y == 0 {
		goto c
	}
	z = f + b + 15
	X = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	Y = X & (int32(-1) << (uint(y) % 32))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(Y)
c:
	A = l2 - f
	if A != 0 {
		goto o
	}
p:
	B = l2 << 3
	goto b
i:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(l2) < uint32(c) {
		e = h
		goto a
	}
	if c == 0 {
		goto q
	}
	if c != 0 {
		goto r
	}
s:
	R = *(*int32)(unsafe.Add(a, uint32(i)+12))
	l = R & 7
	if l == 0 {
		goto t
	}
	w = c + b + 15
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	T = S & (int32(-1) << (uint(l) % 32))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(T)
	n = l
d:
	x = l2 - c
	if x != 0 {
		goto u
	}
v:
	B = c<<3 - n
	goto b
q:
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = P & 7
	goto d
r:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	base.MemoryCopy(m, b+16, Q, c)
	goto s
t:
	n = 0
	goto d
u:
	base.MemoryFill(m, b+16+c, int32(0), x)
	goto v
m:
	V = *(*int32)(unsafe.Add(a, uint32(o)+8))
	base.MemoryCopy(m, b+16, V, f)
	goto n
o:
	base.MemoryFill(m, b+16+f, int32(0), A)
	goto p
e:
	s = 0
	if l2 == s {
		k = s
		goto f
	}
	t = b + 16
	u = b
	I = l2
w:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if J == K {
		goto x
	}
	k = J - K
f:
	if k != 0 {
		e = k
		goto a
	}
	e = B - H
	goto a
l:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(af)))
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(l2) < uint32(g) {
		e = h
		goto a
	}
	if g == 0 {
		goto g
	}
	if g != 0 {
		goto y
	}
z:
	ah = *(*int32)(unsafe.Add(a, uint32(r)+12))
	E = ah & 7
	if E == 0 {
		goto g
	}
	F = g + b - 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aj = ai & (int32(-1) << (uint(E) % 32))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aj)
g:
	G = l2 - g
	if G != 0 {
		goto A
	}
B:
	H = l2 << 3
	goto e
k:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(l2) < uint32(d) {
		e = h
		goto a
	}
	if d == 0 {
		goto C
	}
	if d != 0 {
		goto D
	}
E:
	ac = *(*int32)(unsafe.Add(a, uint32(j)+12))
	p = ac & 7
	if p == 0 {
		goto F
	}
	C = d + b - 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ae = ad & (int32(-1) << (uint(p) % 32))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(ae)
	q = p
h:
	D = l2 - d
	if D != 0 {
		goto G
	}
H:
	H = d<<3 - q
	goto e
C:
	aa = *(*int32)(unsafe.Add(a, uint32(j)+12))
	q = aa & 7
	goto h
D:
	ab = *(*int32)(unsafe.Add(a, uint32(j)+8))
	base.MemoryCopy(m, b, ab, d)
	goto E
F:
	q = 0
	goto h
G:
	base.MemoryFill(m, d+b, int32(0), D)
	goto H
y:
	ag = *(*int32)(unsafe.Add(a, uint32(r)+8))
	base.MemoryCopy(m, b, ag, g)
	goto z
A:
	base.MemoryFill(m, g+b, int32(0), G)
	goto B
x:
	v = 1
	L = I - v
	if L != 0 {
		t = t + v
		u = u + v
		I = L
		goto w
	}
	k = s
	goto f
}
func Fn17059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var u, I, b, i, v, w, l, J, K, x, L, n, y, N, O, o int32
	var e, P, Q, R, S, T, U, V, W, X, d, Y, Z, aa, ab, ac int32
	var z, ad, ae, A, af, B, f, p, j, ag, ah, ai, c, aj, C, g int32
	var k, ak, al, am, h, an, ao, ap, aq, ar, D, as, E, F, G, at int32
	var H, au, av, q, aw, ax, ay, r, az, aA, aB, s, aC, t int32
	_ = aq
	u = 0
	I = m.G0
	b = I - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	v = 1048576
	if v <= l2 {
		goto h
	}
	w = l2
i:
	l = b + 8
	if l == 0 {
		goto j
	}
	n = 0
	y = Fn14177(m, l, b+12, w, 23566952, l4, l5, l6, l7, n, n, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if y <= 0 {
		goto k
	}
l:
	o = y
m:
	if o <= 0 {
		t = o
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto n
	}
o:
	W = Fn17057(m, b+4, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if W == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = Fn14501(m, Y, Z-i)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = ac - i
	if z != 0 {
		goto p
	}
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A == 0 {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	B = af
s:
	if 0 < B {
		goto t
	}
u:
	au = Fn17060(m, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q != 0 {
		goto v
	}
w:
	Fn16527(m, q, 10761)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax
	t = 1
e:
	m.G0 = b + 16
	return t
h:
	w = v
	goto i
j:
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8988075, 140, 8643062)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 13, 786690, x, x)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		o = 0
		goto m
	}
a:
	return 0
k:
	Fn14197(m, l, 23566952)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto l
n:
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn14500(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn16527(m, R, 10497)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn15908(m, T, 8986585, 126)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn15908(m, e, 8986585, 127)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto o
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r != 0 {
		goto x
	}
y:
	Fn16527(m, r, 10762)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn15027(m, 8986585, 210, 8734071)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	s = 0
	Fn15028(m, 13, 524554, s, s)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	t = s
	goto e
b:
	Fn14193(m, d, 23566888)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto g
f:
	if d == 0 {
		goto g
	}
	goto b
p:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	base.MemoryCopy(m, ae, i, z)
	goto q
r:
	B = -1
	goto s
t:
	f = 0
z:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = 0
	if p == j {
		c = j
		goto c
	}
	if f < 0 {
		c = j
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag <= f {
		c = j
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+f<<2)))
	c = ai
c:
	if c == 0 {
		goto A
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	C = aj
B:
	if 0 < C {
		goto C
	}
D:
	F = f + 1
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if G == 0 {
		goto E
	}
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	H = at
F:
	if F < H {
		f = F
		goto z
	}
	goto u
A:
	C = -1
	goto B
C:
	g = 0
G:
	k = 0
	if c == k {
		h = k
		goto d
	}
	if g < 0 {
		h = k
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak <= g {
		h = k
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al+g<<2)))
	h = am
d:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = Fn16524(m, an, h)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	aq = Fn16530(m, c, g, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	D = g + 1
	if c == 0 {
		goto H
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	E = as
I:
	if D < E {
		g = D
		goto G
	}
	goto D
H:
	E = -1
	goto I
E:
	H = -1
	goto F
v:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 10760
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 10760
	goto y
}
func Fn18117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, I, w, x, t, ai, B, e, aj, ak, al, am, J, y, b, an int32
	var C, D, c, f, ao, K, g, ap, L, h, aq, N, u, ar, O, v int32
	var as, P, z, at, au, av, aw, ax, Q, E, A, ay, az, F, G, H int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var i, j, k, l, n, o, p, q, r, s, aA, aB, ah, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL int32
	d = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = 524292
	x = 496
	t = Fn16444(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if t == 0 {
		goto h
	}
	e = Fn14407(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	al = Fn14415(m, e, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto d
	}
	J = I + 4
	y = int32(uint32(l1+7) >> 3)
	b = Fn14421(m, J, y, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if b == 0 {
		goto i
	}
	C = J + y
	D = 0
	if l2 == D {
		goto j
	}
	Q = C
	E = d
k:
	A = 0
	ay = Fn16448(m, t, b, e, E)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		i = A
		j = A
		k = x
		l = D
		n = b
		o = w
		p = A
		q = A
		r = e
		s = E
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	return t
b:
	Fn15026(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn15027(m, 8977702, k, 8616349)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	ah = 0
	Fn15028(m, 9, o, ah, ah)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn14406(m, r)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn14406(m, n)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn14406(m, l)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn14406(m, i)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn14406(m, j)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn14406(m, q)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn14406(m, p)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn14406(m, s)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn16445(m, t)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		return 0
	}
a:
	return 0
h:
	B = 0
	i = B
	j = B
	k = x
	l = d
	n = B
	o = w
	p = d
	q = d
	r = d
	s = d
	goto b
e:
	ag = 0
	i = aa
	j = ab
	k = ac
	l = ad
	n = ae
	o = af
	p = ag
	q = ag
	r = e
	s = d
	goto b
f:
	aa = V
	ab = 0
	ac = W
	ad = X
	ae = Y
	af = Z
	goto e
g:
	V = 0
	W = R
	X = U
	Y = S
	Z = T
	goto f
c:
	R = F
	S = G
	T = H
	U = 0
	goto g
d:
	F = 499
	G = 0
	H = 524291
	goto c
i:
	F = 499
	G = 0
	H = 524291
	goto c
l:
	i = 0
	j = h
	k = x
	l = D
	n = b
	o = w
	p = v
	q = u
	r = e
	s = z
	goto b
j:
	c = int32(uint32(l1+15) >> 4)
	f = Fn14421(m, C, c, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if f == 0 {
		goto m
	}
	K = C + c
	g = Fn14421(m, K, c, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if g == 0 {
		goto n
	}
	L = K + c
	h = Fn14421(m, L, c, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if h == 0 {
		goto o
	}
	N = c + L
	u = Fn14421(m, N, c, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if u == 0 {
		goto p
	}
	O = c + N
	v = Fn14421(m, O, c, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if v == 0 {
		goto q
	}
	P = O + c
	z = Fn14421(m, P, y, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if z == 0 {
		goto r
	}
	au = Fn16449(m, t, f, g)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto s
	}
	aw = Fn16450(m, t, h, u, v)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto l
	}
	Q = P + y
	E = z
	goto k
m:
	F = 499
	G = b
	H = 524291
	goto c
n:
	R = 499
	S = b
	T = 524291
	U = f
	goto g
o:
	V = g
	W = 499
	X = f
	Y = b
	Z = 524291
	goto f
p:
	aa = g
	ab = h
	ac = 499
	ad = f
	ae = b
	af = 524291
	goto e
q:
	i = g
	j = h
	k = 499
	l = f
	n = b
	o = 524291
	p = 0
	q = u
	r = e
	s = d
	goto b
r:
	i = g
	j = h
	k = 499
	l = f
	n = b
	o = 524291
	p = v
	q = u
	r = e
	s = 0
	goto b
s:
	i = g
	j = h
	k = x
	l = f
	n = b
	o = w
	p = v
	q = u
	r = e
	s = z
	goto b
}
func Fn18127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, y, b, k, z, q, o, c, A, h, j, B, C, r, s, p int32
	var i, D, E, F, G, t, H, I, J, u, K, v, L, N, l, O int32
	var n, P, Q, R, S, T, U, V, W, X, Y, d, e, g, Z, aa int32
	var ab, ac, ad, ae, af, ag, w, ah, x int32
	_, _ = F, X
	f = 0
	y = m.G0
	b = y - 1088
	m.G0 = b
	k = Fn18120(m, f, l1, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if k < 0 {
		goto c
	}
	if l2 != 0 {
		goto f
	}
	q = 24
g:
	o = k + q
	c = Fn15905(m, o, 8977702, 1052)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = c
	if c == 0 {
		goto c
	}
	h = -1
	j = Fn15125(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if j == 0 {
		d = h
		e = f
		g = f
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 2964713758
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	if l2 != 0 {
		goto h
	}
	r = 0
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.B2i32(l2 != 0)
	if C == 6 {
		goto j
	}
	s = 2
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	p = c + 24
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = p
	if l2 != 0 {
		goto l
	}
	X = Fn18120(m, b+1084, l1, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = o
	e = c
	g = f
b:
	Fn15126(m, j)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn15124(m, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if e == 0 {
		goto m
	}
d:
	if d < 0 {
		goto c
	}
	ac = Fn14309(m, l0, e, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn15908(m, e, 8977702, 1140)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ac == d {
		x = d
		goto n
	}
	Fn15026(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn15027(m, 8977702, 1144, 8419764)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 9, 118, w, w)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	x = -1
n:
	m.G0 = b + 1088
	return x
a:
	return 0
f:
	q = 40
	goto g
h:
	r = 16
	goto i
j:
	s = 1
	goto k
l:
	i = 0
	D = Fn16360(m, l4, p, 16, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D <= 0 {
		d = h
		e = i
		g = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = c + 40
	F = Fn18120(m, b+1084, l1, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = Fn16023(m, b+48, 1024, 1, l3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if t <= 0 {
		goto o
	}
	v = 16
	L = Fn18125(m, b+v, p, v, b+48, t, l4, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		d = h
		e = i
		g = f
		goto b
	}
	l = Fn15145(m, l4, 9179314, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if l == 0 {
		d = h
		e = i
		g = f
		goto b
	}
	if l2 == 1 {
		goto p
	}
q:
	n = c + 48
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = n
	P = Fn15137(m, j, l, b+16, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto e
	}
	Fn15911(m, b+16, 20)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn15132(m, j, n, b+12, n, k-8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = Fn15135(m, j, n+U, b+12)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto r
	}
e:
	d = h
	e = i
	g = l
	goto b
o:
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8977702, 1091, 9086232)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 9, 104, u, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = h
	e = i
	g = f
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+21)) = 0
	goto q
r:
	d = o
	e = c
	g = l
	goto b
m:
	Fn15908(m, c, 8977702, 1124)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn18156(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, N, b, C, D, c, j, k, l, n, o, p, q, r, s, O int32
	var P, Q, R, S, y, T, U, V, t, u, v, w, e, f, g, h int32
	var E, F, x, W, X, Y, Z, G, aa, H, ab, ac, z, A, ad, I int32
	var ae, af, ag, J, K, ah, ai, aj, ak, B, al, am, L, i int32
	d = 0
	N = m.G0
	b = N - 16
	m.G0 = b
	if l0 == d {
		goto d
	}
	C = 1
	if l1 == 0 {
		i = C
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D == 0 {
		i = C
		goto b
	}
	c = l1
	j = D
	k = 0
	l = d
	n = d
	o = d
	p = d
	q = d
	r = d
	s = d
h:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch O - 99 {
	case 0:
		goto i
	default:
		t = k
		u = l
		v = n
		w = o
		e = p
		f = q
		g = r
		h = s
	case 12:
		goto j
	case 13:
		goto k
	case 16:
		goto l
	}
c:
	E = c + 20
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F != 0 {
		c = E
		j = F
		k = t
		l = u
		n = v
		o = w
		p = e
		q = f
		r = g
		s = h
		goto h
	}
	if e == 0 {
		goto g
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	W = Fn16008(m, e, b+12)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		i = x
		goto b
	}
	if g != 0 {
		goto m
	}
n:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G == 0 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = aa
p:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15124(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = base.B2i32(A != z)
	if A == z {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = Fn15145(m, H, A, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = I
	if I == 0 {
		i = x
		goto b
	}
g:
	if h != 0 {
		goto q
	}
r:
	J = 1
	if f == 0 {
		i = J
		goto b
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	ah = Fn15991(m, f, b+12, K)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn15908(m, aj, 8974017, 1191)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if al != 0 {
		goto s
	}
	Fn15908(m, B, 8974017, 1195)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	L = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = L
	i = J
b:
	m.G0 = b + 16
	return i
d:
	i = 0
	goto b
e:
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8964918, y, 8611252)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	Fn15028(m, 57, 252, 8909657, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
u:
	if l == 0 {
		t = k
		u = c
		v = n
		w = o
		e = p
		f = q
		g = r
		h = c
		goto c
	}
	y = 81
	goto e
f:
	t = k
	u = l
	v = n
	w = o
	e = p
	f = q
	g = r
	h = s
	goto c
l:
	S = Fn28015(m, 8516669, j+1)
	a = m.M
	if S == 0 {
		goto u
	}
	goto f
k:
	R = Fn28015(m, 8549721, j+1)
	a = m.M
	if R != 0 {
		goto f
	}
	if n == 0 {
		t = k
		u = l
		v = c
		w = o
		e = p
		f = q
		g = c
		h = s
		goto c
	}
	y = 70
	goto e
j:
	Q = Fn28015(m, 8509222, j+1)
	a = m.M
	if Q != 0 {
		goto f
	}
	if o == 0 {
		t = k
		u = l
		v = n
		w = c
		e = p
		f = c
		g = r
		h = s
		goto c
	}
	y = 59
	goto e
i:
	P = Fn28015(m, 8608071, j+1)
	a = m.M
	if P != 0 {
		goto f
	}
	if k == 0 {
		t = c
		u = l
		v = n
		w = o
		e = c
		f = q
		g = r
		h = s
		goto c
	}
	y = 48
	goto e
a:
	return 0
m:
	Y = Fn16008(m, g, b+8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		i = x
		goto b
	}
	goto n
o:
	H = 0
	goto p
q:
	af = Fn15974(m, h, l0+4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto d
	}
	goto r
s:
	L = B
	goto t
}
func Fn18546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var R, aG, d, S, aH, aI, aJ, T, aK, U, aL, aM, l, aN, aO, n int32
	var aP, aQ, V, aR, e, W, aS, aT, f, aU, g, o, p, q, aV, X int32
	var aW, r, j, Y, Z, aa, s, ab, ac, t, u, ad, ae, v, w, af int32
	var x, y, ag, z, A, ah, ai, aj, ak, al, am, an, ao, aX, B, ap int32
	var aq, C, ar, D, E, as, F, G, at, H, I, au, av, J, aw, k int32
	var ax, K, aY, b, aZ, a0, c, a1, L, a2, ay, a3, az, N, a4, aA int32
	var a5, aB, O, aC, a6, a7, aD, a8, aE, h, aF, P, Q, i int32
	R = 0
	aG = m.G0
	d = aG - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if S != 0 {
		goto f
	}
g:
	Fn15026(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn15027(m, 8984431, 197, 8778700)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	T = 0
	Fn15028(m, 57, 128, T, T)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	i = R
b:
	m.G0 = d + 16
	return i
h:
	U = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if U == 0 {
		goto i
	}
	aL = Fn14403(m, U)
	a = m.M
	aM = base.I32_div_s(aL+7, int32(8))
	l = aM
j:
	if l1 == 0 {
		goto k
	}
	if uint32(l3) < uint32(l) {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = d + 12
	if V != 0 {
		goto m
	}
n:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l4 != 0 {
		goto o
	}
	K = 0
	aY = m.G0
	b = aY - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+100))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	c = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, l1, W, e)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if c <= 0 {
		P = c
		goto c
	}
	if c != 1 {
		goto p
	}
	aC = K
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aC))))
	aD = a6 & base.B2i32(a7 == 0)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD + a8
r:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = c - aE
	if h != 0 {
		goto s
	}
t:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aF == 0 {
		P = h
		goto c
	}
	base.MemoryFill(m, l1+h, int32(0), aF)
	P = h
c:
	m.G0 = b + 16
	Q = P
u:
	if Q <= 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = Q
	i = 1
	goto b
f:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aH != 0 {
		goto h
	}
	goto g
a:
	return 0
i:
	l = -1
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	i = 1
	goto b
l:
	Fn15026(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn15027(m, 8984431, 207, 8778700)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 57, 106, n, n)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	i = n
	goto b
m:
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+68))
	*(*int32)(unsafe.Add(a, uint32(V))) = aR
	goto n
o:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+100))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	f = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, l1, W, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if f <= 0 {
		goto w
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(g)+4))
	q = p - 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if aV&4 != 0 {
		goto x
	}
	if p == 0 {
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(aX+q<<2)))
	ap = 0
	aq = 16
	C = int32(uint32(B) >> (uint(aq) % 32))
	if C != 0 {
		goto z
	}
	ar = ap
A:
	if C != 0 {
		goto B
	}
	D = B
C:
	E = int32(uint32(D) >> 8)
	if E != 0 {
		goto D
	}
	as = 0
E:
	if E != 0 {
		goto F
	}
	F = D
G:
	G = int32(uint32(F) >> 4)
	if G != 0 {
		goto H
	}
	at = 0
I:
	if G != 0 {
		goto J
	}
	H = F
K:
	I = int32(uint32(H) >> 2)
	if I != 0 {
		goto L
	}
	au = 0
M:
	if I != 0 {
		goto N
	}
	av = H
O:
	J = q<<5 | base.B2i32(B != ap) | ar | as | at | au + base.B2i32(1 < uint32(av))
d:
	aw = base.I32_div_s(J+7, int32(8))
	k = aw - f
	if k <= 0 {
		goto e
	}
	if f != 0 {
		goto P
	}
Q:
	if k == 0 {
		goto e
	}
	base.MemoryFill(m, l1, int32(0), k)
e:
	ax = aw
R:
	Q = ax
	goto u
w:
	ax = f
	goto R
x:
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < X {
		goto S
	}
	an = o
T:
	if p != 0 {
		goto U
	}
	ao = 0
V:
	J = ao
	goto d
S:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	r = aW
	j = q
	Y = o
	Z = X
	aa = o
W:
	if j != 0 {
		goto X
	}
	s = -1
Y:
	ab = 0
	ac = 16
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	u = int32(uint32(t) >> (uint(ac) % 32))
	if u != 0 {
		goto Z
	}
	ad = ab
aa:
	ae = 0
	if u != 0 {
		goto ab
	}
	v = t
ac:
	w = int32(uint32(v) >> 8)
	if w != 0 {
		goto ad
	}
	af = ae
ae:
	if w != 0 {
		goto af
	}
	x = v
ag:
	y = int32(uint32(x) >> 4)
	if y != 0 {
		goto ah
	}
	ag = 0
ai:
	if y != 0 {
		goto aj
	}
	z = x
ak:
	A = int32(uint32(z) >> 2)
	if A != 0 {
		goto al
	}
	ah = 0
am:
	if A != 0 {
		goto an
	}
	ai = z
ao:
	if j != 0 {
		goto ap
	}
	aj = ad | base.B2i32(t != ae) | af | ag | ah + base.B2i32(1 < uint32(ai))
aq:
	ak = (s^-1)&32 + Y + aj
	al = 1
	am = Z - al
	if am != 0 {
		r = r + 4
		j = j - al
		Y = ak
		Z = am
		aa = s
		goto W
	}
	an = ak
	goto T
X:
	s = aa
	goto Y
Z:
	ad = ac
	goto aa
ab:
	v = u
	goto ac
ad:
	af = 8
	goto ae
af:
	x = w
	goto ag
ah:
	ag = 4
	goto ai
aj:
	z = y
	goto ak
al:
	ah = 2
	goto am
an:
	ai = A
	goto ao
ap:
	aj = ab
	goto aq
U:
	ao = an
	goto V
y:
	J = 0
	goto d
z:
	ar = aq
	goto A
B:
	D = C
	goto C
D:
	as = 8
	goto E
F:
	F = E
	goto G
H:
	at = 4
	goto I
J:
	H = G
	goto K
L:
	au = 2
	goto M
N:
	av = I
	goto O
P:
	base.MemoryCopy(m, k+l1, l1, f)
	goto Q
p:
	L = K
ar:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ay = l1 + L
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	az = 0
	N = a2 & base.B2i32(a3 == az)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aA = N + a4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ay+1))))
	aB = N & base.B2i32(a5 == az)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB + aA
	O = L + 2
	if c&2147483646 != O {
		L = O
		goto ar
	}
	if c&1 == 0 {
		goto r
	}
	aC = O
	goto q
s:
	base.MemoryCopy(m, l1, aE+l1, h)
	goto t
v:
	i = 0
	goto b
}
func Fn18600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, b, c, v, j, k, e, g, w, x, y, z, A, B, C, D int32
	var l, E, F, n, o, h, d, p, G, H, q, r, i, s, f, I int32
	var J, K int32
	var t, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	_ = D
	u = m.G0
	b = u - 192
	m.G0 = b
	if l1 == 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	c = Fn15082(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	j = 64
	if uint32(j) <= uint32(l2) {
		goto d
	}
	k = l2
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	e = b + 16
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(e))) = 8774738
	g = b + 128
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(g))) = t
	w = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	L = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = N
	x = Fn15085(m, c, l0, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 1 {
		goto b
	}
	z = Fn15090(m, c, b+60, 4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 1 {
		goto b
	}
	B = Fn15090(m, c, l3, l4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 1 {
		goto b
	}
	D = base.B2i32(uint32(l2) < 65)
	if uint32(l2) < 65 {
		goto f
	}
	l = b + 128
g:
	E = Fn15092(m, c, l, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if uint32(l2) < 65 {
		goto b
	}
	if E != 1 {
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l1))) = R
	n = 32
	o = l1 + n
	h = l2 - n
	if 65 <= uint32(h) {
		goto h
	}
	s = o
	f = h
i:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	I = Fn18602(m, l0, b+128, f, b - -64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto b
	}
	if f == 0 {
		goto b
	}
	base.MemoryCopy(m, s, b+128, f)
b:
	Fn15083(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	m.G0 = b + 192
	return
a:
	return
d:
	k = j
	goto e
f:
	l = l1
	goto g
h:
	d = o
	p = h
j:
	S = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	G = Fn18602(m, l0, b+128, 64, b - -64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(d))) = ad
	q = 32
	r = d + q
	i = p - q
	if 64 < uint32(i) {
		d = r
		p = i
		goto j
	}
	s = r
	f = i
	goto i
}
func Fn19007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, bf, bg, w, bh, bi, bj, bk, bl, bm, aI, bn, bo, B, bp, aJ int32
	var bq, Y, aK, Z, br, I, aL, aa, ab, ac, aM, r, J, K, aN, aO int32
	var ad, ae, aP, bs, L, af, aQ, aR, c, bt, N, d, bu, ag, C, O int32
	var ah, aS, bv, aT, aU, aV, aW, aX, e, p, bw, D, x, bx, ai, aY int32
	var y, by, aZ, aj, ak, al, a0, s, P, Q, a1, a2, am, an, a3, bz int32
	var ao, a4, ap, a5, bA, aq, ar, as, a6, t, R, S, a7, a8, at, au int32
	var a9, bB, bC, z, T, av, bD, U, bE, q, V, W, aw, bF, A, X int32
	var bG, bH, f, g, u, bI, bJ, bK, bL, bM, v, E, F, G, H, bN int32
	var bO, bP, ax, bQ, bR, bS, bT, ba, bb, bc, bd, h, i, j, k, l int32
	var n, o, bU, bV, bW, bX, bY, ay, be, bZ int32
	var az, aA, aB, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, aC int64
	var aD, aE, aF, aG, aH, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int64
	var cn int64
	b = 0
	bf = m.G0
	m.G0 = bf - 32
	bg = m.G0
	if bg < b {
		goto s
	}
	if l1&3 == 0 {
		ay = b
		goto f
	}
	if l0 == 0 {
		ay = b
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bh == 0 {
		goto t
	}
	if l1&2 == 0 {
		c = b
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(w)+12))
	B = Fn15905(m, bo, 8977372, 277)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if B == 0 {
		goto u
	}
	bq = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Y = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aK == Y {
		af = Y
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if bq != br {
		af = Y
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	if 0 < aL {
		goto v
	}
w:
	bs = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	L = B + bs
	b0 = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(L))) = b3
	af = 1
g:
	if af != 0 {
		c = B
		goto c
	}
	aQ = B
	aR = 0
x:
	h = aR
	i = 0
	j = b
	k = b
	l = aQ
	n = b
	o = b
b:
	Fn15957(m, h)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn15915(m, i, n, 8977372, 339)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Fn15915(m, j, k, 8977372, 340)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn15910(m, l, bX, 8977372, 341)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ay = o
f:
	be = ay
y:
	bZ = m.G0
	m.G0 = bZ + 32
	return be
s:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if l1&1 != 0 {
		goto z
	}
	aS = Fn15956(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if aS != 0 {
		v = aS
		E = 0
		F = b
		G = b
		H = b
		goto d
	}
	aT = b
A:
	aU = 0
	aV = aU
	aW = aT
	aX = aU
B:
	h = aX
	i = aV
	j = b
	k = b
	l = c
	n = aW
	o = b
	goto b
t:
	if l1&1 == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bi != 0 {
		c = b
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bj != 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if bk != 0 {
		c = b
		goto c
	}
h:
	Fn15026(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn15027(m, 8977372, 273, 8446617)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aI = 0
	Fn15028(m, 57, 128, aI, aI)
	a = m.M
	bn = m.ExcPending
	if bn == 0 {
		be = 0
		goto y
	}
a:
	return 0
u:
	aJ = 0
	aQ = aJ
	aR = aJ
	goto x
v:
	aa = aK
	ab = aL
	ac = B
C:
	aM = 0
	r = aM
	az = 0
	J = ac
	K = aM
D:
	aN = r + 12
	aA = int64(*(*uint16)(unsafe.Add(a, uint32(aa+K))))
	if r <= 51 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(J))) = aA<<(uint(base.I64_extend_i32_u(r))%64) | az
	aO = J + 8
	if aN == 64 {
		goto F
	}
	aB = int64(uint64(aA) >> (uint(base.I64_extend_i32_u(64-r)) % 64))
	ad = aO
	ae = r - 52
i:
	if uint32(K) < 510 {
		r = ae
		az = aB
		J = ad
		K = K + 2
		goto D
	}
	aP = 1
	if aP < ab {
		aa = aa + 512
		ab = ab - aP
		ac = ac + 384
		goto C
	}
	goto w
E:
	aB = aA<<(uint(base.I64_extend_i32_u(r))%64) | az
	ad = J
	ae = aN
	goto i
F:
	aB = 0
	ad = aO
	ae = 0
	goto i
j:
	bd = 0
	h = bd
	i = e
	j = bd
	k = bc
	l = c
	n = p
	o = b
	goto b
k:
	h = 0
	i = e
	j = ba
	k = bb
	l = c
	n = p
	o = b
	goto b
d:
	if c != 0 {
		goto G
	}
l:
	ax = Fn15966(m, v)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if ax == 0 {
		h = v
		i = E
		j = F
		k = G
		l = c
		n = H
		o = b
		goto b
	}
	bR = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, ax, l3)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn16015(m, ax)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	h = v
	i = E
	j = F
	k = G
	l = c
	n = H
	o = bR
	goto b
m:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bw != 0 {
		goto H
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bF == 0 {
		f = b
		g = b
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(w)+4))
	X = Fn15906(m, A, 8977372, 302)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if X == 0 {
		bc = A
		goto j
	}
	if A == 0 {
		f = X
		g = A
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	base.MemoryCopy(m, X, bH, A)
	f = X
	g = A
e:
	u = Fn15956(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if u == 0 {
		ba = f
		bb = g
		goto k
	}
	if e != 0 {
		goto I
	}
J:
	if f == 0 {
		goto K
	}
	bL = Fn15969(m, u, 0, 8426841, f, g)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		h = u
		i = e
		j = f
		k = g
		l = c
		n = p
		o = b
		goto b
	}
	v = u
	E = e
	F = f
	G = g
	H = p
	goto d
z:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if bt == 0 {
		goto L
	}
	N = 64
	d = Fn15906(m, N, 8977372, 291)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if d == 0 {
		aT = N
		goto A
	}
	ag = 0
	if l0 == ag {
		ah = ag
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if C == 0 {
		ah = ag
		goto n
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(d))) = b7
	O = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	b8 = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(O)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cb
	ah = 1
n:
	if ah != 0 {
		e = d
		p = N
		goto m
	}
	aV = d
	aW = N
	aX = 0
	goto B
L:
	e = 0
	p = b
	goto m
H:
	D = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = Fn15906(m, D, 8977372, 297)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if x == 0 {
		bc = D
		goto j
	}
	ai = 0
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aY == ai {
		aw = ai
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if D != by {
		aw = ai
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if 0 < aZ {
		goto M
	}
	bB = *(*int32)(unsafe.Add(a, uint32(y)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	z = bC
	T = x + bB
	av = y
p:
	bD = *(*int32)(unsafe.Add(a, uint32(av)+24))
	U = T + bD
	cc = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(U))) = cf
	bE = *(*int32)(unsafe.Add(a, uint32(y)+12))
	q = T + bE
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cg = *(*int64)(unsafe.Add(a, uint32(V)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(V)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(q))) = cj
	W = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ck = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(W)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(W)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+56)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = cn
	aw = 1
o:
	if aw != 0 {
		f = x
		g = D
		goto e
	}
	ba = x
	bb = D
	goto k
M:
	aj = aY
	ak = aZ
	al = x
N:
	a0 = 0
	s = a0
	aC = 0
	P = al
	Q = a0
O:
	a1 = s + 12
	aD = int64(*(*uint16)(unsafe.Add(a, uint32(aj+Q))))
	if s <= 51 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(P))) = aD<<(uint(base.I64_extend_i32_u(s))%64) | aC
	a2 = P + 8
	if a1 == 64 {
		goto Q
	}
	aE = int64(uint64(aD) >> (uint(base.I64_extend_i32_u(64-s)) % 64))
	am = a2
	an = s - 52
q:
	if uint32(Q) < 510 {
		s = an
		aC = aE
		P = am
		Q = Q + 2
		goto O
	}
	a3 = 1
	if a3 < ak {
		aj = aj + 512
		ak = ak - a3
		al = al + 384
		goto N
	}
	bz = *(*int32)(unsafe.Add(a, uint32(y)+24))
	ao = x + bz
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	if a5 <= 0 {
		z = a4
		T = ao
		av = ap
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aq = bA
	ar = a5
	as = ao
R:
	a6 = 0
	t = a6
	aF = 0
	R = as
	S = a6
S:
	a7 = t + 12
	aG = int64(*(*uint16)(unsafe.Add(a, uint32(aq+S))))
	if t <= 51 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(R))) = aG<<(uint(base.I64_extend_i32_u(t))%64) | aF
	a8 = R + 8
	if a7 == 64 {
		goto U
	}
	aH = int64(uint64(aG) >> (uint(base.I64_extend_i32_u(64-t)) % 64))
	at = a8
	au = t - 52
r:
	if uint32(S) < 510 {
		t = au
		aF = aH
		R = at
		S = S + 2
		goto S
	}
	a9 = 1
	if a9 < ar {
		aq = aq + 512
		ar = ar - a9
		as = as + 384
		goto R
	}
	z = a4
	T = ao
	av = ap
	goto p
P:
	aE = aD<<(uint(base.I64_extend_i32_u(s))%64) | aC
	am = P
	an = a1
	goto q
Q:
	aE = 0
	am = a2
	an = 0
	goto q
T:
	aH = aG<<(uint(base.I64_extend_i32_u(t))%64) | aF
	at = R
	au = a7
	goto r
U:
	aH = 0
	at = a8
	au = 0
	goto r
I:
	bJ = Fn15969(m, u, 0, 8934631, e, p)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		h = u
		i = e
		j = f
		k = g
		l = c
		n = p
		o = b
		goto b
	}
	goto J
K:
	v = u
	E = e
	F = 0
	G = g
	H = p
	goto d
G:
	bN = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bO = Fn15969(m, v, 0, 8991905, c, bN)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == 0 {
		h = v
		i = E
		j = F
		k = G
		l = c
		n = H
		o = b
		goto b
	}
	goto l
	goto l
}
func Fn19121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, n, o, p, q, f, r, g, h, s, t, u, i, v, w, b int32
	var c, x, j, y, z, A, B, C, D, E, k, l, F int32
	var G, H, I, J, d, K, L, N, O, P, Q, R, S int64
	e = l2
	n = Fn19122(m, l0, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
e:
	return 0
b:
	w = m.G0
	b = w + -64
	m.G0 = b
	base.MemoryFill(m, l0+32, int32(0), int32(88))
	G = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = G
	H = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = H
	I = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	c = l0 + 120
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = x
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j ^ 1779033703
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y ^ -1150833019
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z ^ 1013904242
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = A ^ -1521486534
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B ^ 1359893119
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C ^ -1694144372
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = D ^ 528734635
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = E ^ 1541459225
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	k = int32(uint32(j)>>8) & 255
	if k != 0 {
		goto f
	}
g:
	l = 64
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = l
	K = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = S
	Fn15911(m, b, l)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		m.G0 = b - -64
		return 1
	}
a:
	return 0
d:
	if l1 != 0 {
		goto h
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	if s != 0 {
		goto b
	}
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8982669, 119, 8474817)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 114, i, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto e
h:
	if uint32(e-33) <= 4294967263 {
		goto i
	}
	g = l0 + 152
	if e != 0 {
		goto j
	}
k:
	if 31 < uint32(e) {
		goto c
	}
	h = 32 - e
	if h == 0 {
		goto c
	}
	base.MemoryFill(m, e+g, int32(0), h)
c:
	*(*uint8)(unsafe.Add(a, uint32(l0+120)+1)) = uint8(e)
	goto b
i:
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8982669, 96, 8405566)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 105, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
j:
	base.MemoryCopy(m, g, l1, e)
	goto k
f:
	base.MemoryCopy(m, b, l0+152, k)
	goto g
}
func Fn19156(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, H, p, u, n, e, f, j, g, h, I, J, K, L, N, O int32
	var P, q, Q, R, S, b, i, c, d, v, w, x, T, y, U, V int32
	var z, W, r, k, A, X, Y, B, C, s, Z, D, E, F, aa, ab int32
	var ac, ad, t, G, ae, af, ag, l int32
	o = 0
	H = m.G0
	p = H - 16
	m.G0 = p
	if l0 == o {
		goto j
	}
	if l1 == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u == 0 {
		goto f
	}
	n = l1
	e = o
	f = o
	j = u
	g = o
	h = o
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch I - 100 {
	case 0:
		goto l
	default:
		b = e
		i = f
		c = g
		d = h
	case 7:
		goto m
	case 12:
		goto n
	case 16:
		goto o
	}
a:
	v = n + 20
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != 0 {
		n = v
		e = b
		f = i
		j = w
		g = c
		h = d
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = T
q:
	if c == 0 {
		goto g
	}
	U = Fn17141(m, l0+8, c, i, y)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U != 0 {
		goto g
	}
	l = 0
c:
	m.G0 = p + 16
	return l
j:
	l = 0
	goto c
e:
	l = 1
	goto c
f:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ag != 0 {
	}
r:
	goto e
d:
	Fn15026(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	Fn15027(m, 8965291, q, 8612734)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	Fn15028(m, 57, 252, 8909657, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	l = 0
	goto c
o:
	P = Fn28015(m, 8773946, j+1)
	a = m.M
	if P != 0 {
		b = e
		i = f
		c = g
		d = h
		goto a
	}
	if h == 0 {
		b = e
		i = f
		c = g
		d = n
		goto a
	}
	q = 186
	goto d
n:
	O = Fn28015(m, 8549721, j+1)
	a = m.M
	if O != 0 {
		b = e
		i = f
		c = g
		d = h
		goto a
	}
	if f == 0 {
		b = e
		i = n
		c = g
		d = h
		goto a
	}
	q = 175
	goto d
m:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if K != 101 {
		b = e
		i = f
		c = g
		d = h
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if L != 121 {
		b = e
		i = f
		c = g
		d = h
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if N != 0 {
		b = e
		i = f
		c = g
		d = h
		goto a
	}
	if e == 0 {
		b = n
		i = f
		c = g
		d = h
		goto a
	}
	q = 162
	goto d
l:
	J = Fn28015(m, 8445725, j+1)
	a = m.M
	if J != 0 {
		b = e
		i = f
		c = g
		d = h
		goto a
	}
	if g == 0 {
		b = e
		i = f
		c = n
		d = h
		goto a
	}
	q = 128
	goto d
b:
	return 0
p:
	y = 0
	goto q
g:
	if b != 0 {
		goto s
	}
t:
	if d == 0 {
		goto e
	}
	ae = Fn15979(m, d, l0+24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae != 0 {
		goto e
	}
	l = 0
	goto c
s:
	z = 0
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if W != 5 {
		l = z
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A != 0 {
		goto u
	}
v:
	B = 1
	if uint32(k) <= uint32(B) {
		goto w
	}
	C = k
x:
	s = Fn15905(m, C, 8975590, 185)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	D = 0
	if s == D {
		G = D
		goto y
	}
	if k == 0 {
		goto h
	}
	if k == 0 {
		goto h
	}
	base.MemoryCopy(m, s, r, k)
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if r == 0 {
		goto z
	}
A:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = Fn15778(m, ab, r, k, E)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	t = ac
i:
	G = t
y:
	if G == 0 {
		l = z
		goto c
	}
	goto t
u:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15910(m, A, X, 8975590, 183)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto v
w:
	C = B
	goto x
z:
	F = 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aa != 0 {
		t = F
		goto i
	}
	if E == 0 {
		t = F
		goto i
	}
	goto A
	goto r
}
func Fn19772(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, b, l, K, L, N, u, n, v, O, w, x, o, P, Q, R int32
	var S, p, T, y, q, z, U, A, B, f, c, V, W, X, Y, e int32
	var Z, C, D, aa, ab, g, ac, ad, E, i, ae, r, j, af, ag, F int32
	var ah, G, s, ai, aj, ak, al, t, am, an, H, ao, h, k, ap, aq int32
	var I, ar, as, at, au, d int32
	J = m.G0
	b = J - 32
	m.G0 = b
	l = 1
	if l1 == 0 {
		d = l
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if K == 0 {
		d = l
		goto b
	}
	L = Fn17602(m, l0, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto k
	}
	if l1 == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u == 0 {
		goto f
	}
	n = l1
	v = u
l:
	O = Fn28015(m, 8507675, v)
	a = m.M
	if O == 0 {
		goto m
	}
	w = n + 20
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x != 0 {
		n = w
		v = x
		goto l
	}
f:
	o = 0
n:
	if o == 0 {
		goto g
	}
	P = Fn15979(m, o, l0+384)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto g
	}
	Fn15026(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15027(m, 8990130, 187, 8530248)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 57, 103, p, p)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = p
b:
	m.G0 = b + 32
	return d
a:
	return 0
k:
	d = 0
	goto b
g:
	if l1 == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y == 0 {
		goto h
	}
	q = l1
	z = y
o:
	U = Fn28015(m, 8531600, z)
	a = m.M
	if U == 0 {
		goto p
	}
	A = q + 20
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != 0 {
		q = A
		z = B
		goto o
	}
h:
	f = 0
q:
	if f == 0 {
		d = l
		goto b
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if W != 5 {
		k = c
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if 16 < uint32(X) {
		k = c
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	e = Fn14221(m, 0, b+24, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if e == 0 {
		k = c
		goto c
	}
	C = b + 28
	D = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if aa != 16 {
		j = c
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ab == 0 {
		j = c
		goto d
	}
	g = Fn14139(m, 23377660, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if g == 0 {
		j = c
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = *(*int32)(unsafe.Add(a, uint32(E)))
	if C != 0 {
		goto r
	}
s:
	if b == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if D < i {
		goto t
	}
	r = i
u:
	if r == 0 {
		goto i
	}
	base.MemoryCopy(m, b, ae, r)
i:
	if i != -1 {
		G = g
		s = i
		goto v
	}
	j = g
d:
	Fn15026(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn15027(m, 8990199, 141, 8754850)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	F = 0
	Fn15028(m, 13, 109, F, F)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	G = j
	s = -1
v:
	Fn14193(m, G, 23377660)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if s != aj {
		goto j
	}
	ak = Fn17617(m, l0, b, s)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if t == 58 {
		h = 128
		goto e
	}
	if t != 160 {
		goto w
	}
	h = 40
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = h
	if h != 0 {
		goto x
	}
j:
	k = e
c:
	Fn15026(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn15027(m, 8990130, 207, 8530248)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	I = 0
	Fn15028(m, 57, 104, I, I)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn14223(m, k)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = c
	goto b
m:
	o = n
	goto n
p:
	f = q
	goto q
x:
	Fn14223(m, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = int32(uint32(au) >> 3)
	d = 1
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(C))) = ad
	goto s
t:
	r = D
	goto u
y:
	Fn15026(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn15027(m, 8990130, 84, 8507650)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	H = 0
	Fn15028(m, 57, 153, H, H)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	h = 0
	goto e
w:
	if t != 120 {
		goto y
	}
	h = 64
	goto e
}
func Fn19859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, Y, ab, aJ, aK, cM, cN, cO, aL, aM, aN, aO, cP, b, aP, j int32
	var aQ, as, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj int32
	var dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, l, f, p, ac, d, g int32
	var ad, q, ae, r, af, s, dK, dL, dM, dN, dO, dP, dQ, dR, ag, ah int32
	var ai, aj, aR, Z, aS, at, aT, dS, aU, dT, aV, dU, dV, au, aW, dW int32
	var dX, dY, dZ, aX, aY, av, aZ, aw, t, u, o, ax, ay, az, aA, aB int32
	var aC, aD, a0, a1, d0, c, a2, k, a3, aE, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em int32
	var en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC int32
	var eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS int32
	var eT, eU, n, h, v, ak, e, i, al, w, am, x, an, y, eV, eW int32
	var eX, eY, eZ, e0, e1, e2, ao, ap, aq, ar, a4, aa, a5, aF, a6, e3 int32
	var a7, e4, a8, e5, e6, aG, a9, e7, e8, e9, fa, ba, bb, bc, fb, bd int32
	var aH int32
	var be, bf, bg, bh, bi, bj, bk, bl, fc, bm, bn, bo, bp, bq, br, bs int64
	var bt, fd, bu, fe, bv, ff, bw, fg, bx, fh, by, fi, bz, fj, bA, fk int64
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, H, I, J, K, L, N, O int64
	var P, z, fl, A, fm, B, fn, C, fo, fp, fq, fr, fs, bK, ft, fu int64
	var fv, fw, fx, fy, fz, fA, bL, fB, fC, fD, fE, fF, fG, fH, fI, fJ int64
	var fK, fL, fM, fN, fO, fP, fQ, bM, bN, fR, fS, fT, fU, fV, fW, fX int64
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, bO, bP, f7, f8, f9, ga, gb int64
	var gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, bQ, bR, gn, gp, gq int64
	var gr, gs, gt, gu, gv, bS, gw, gx, gy, gz, gA, gB, gC, gD, bT, gE int64
	var gF, gG, gH, gI, gJ, gK, gL, bU, gM, gN, gO, gP, gQ, gR, gS, gT int64
	var bV, gU, gV, gW, gX, gY, gZ, g0, g1, bW, g2, g3, g4, g5, g6, g7 int64
	var g8, g9, bX, ha, hb, hc, hd, he, hf, hg, hh, hi, bY, hj, hk, hl int64
	var hm, hn, ho, hp, hq, bZ, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA int64
	var hB, hC, hD, hE, hF, hG, b0, b1, b2, b3, b4, b5, b6, b7, hH, b8 int64
	var b9, ca, cb, cc, cd, ce, cf, hI, cg, hJ, ch, hK, ci, hL, cj, hM int64
	var ck, hN, cl, hO, cm, hP, cn, co, cp, cq, cr, cs, ct, cu, cv, Q int64
	var R, S, T, U, V, W, X, D, hQ, E, hR, F, hS, G, hT, hU int64
	var hV, hW, hX, cw, hY, hZ, h0, h1, h2, h3, h4, h5, cx, h6, h7, h8 int64
	var h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, cy, cz, in int64
	var io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, cA int64
	var cB, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR int64
	var iS, cC, cD, iT, iU, iV, iW, iX, iY, iZ, i0, cE, i1, i2, i3, i4 int64
	var i5, i6, i7, i8, cF, i9, ja, jb, jc, jd, je, jf, jg, cG, jh, ji int64
	var jj, jk, jl, jm, jn, jo, cH, jp, jq, jr, js, jt, ju, jv, jw, cI int64
	var jx, jy, jz, jA, jB, jC, jD, jE, cJ, jF, jG, jH, jI, jJ, jK, jL int64
	var jM, jN, cK, jO, jP, jQ, jR, jS, jT, jU, jV, cL, jW, jX, jY, jZ int64
	var j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf int64
	var kg, kh, ki, kj int64
	aI = 0
	if uint32(l3) < 64 {
		aH = aI
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	ab = int32(uint32(Y) >> 3)
	aJ = Y & 7
	if aJ != 0 {
		goto d
	}
	cO = 128
	*(*uint8)(unsafe.Add(a, uint32(l0+ab)+64)) = uint8(cO)
e:
	aL = ab + 1
	if 256 <= uint32(Y) {
		goto f
	}
	if 247 < uint32(Y) {
		goto b
	}
	av = aL
g:
	aZ = 32 - av
	if aZ == 0 {
		goto b
	}
	base.MemoryFill(m, l0+av - -64, int32(0), aZ)
b:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	t = 16
	u = -16711936
	o = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = int32(uint32((aw^base.I32_rotr(aw, t))&u)>>(uint(o)%32)) ^ base.I32_rotr(aw, o)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = int32(uint32((ax^base.I32_rotr(ax, t))&u)>>(uint(o)%32)) ^ base.I32_rotr(ax, o)
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = int32(uint32((ay^base.I32_rotr(ay, t))&u)>>(uint(o)%32)) ^ base.I32_rotr(ay, o)
	az = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = int32(uint32((az^base.I32_rotr(az, t))&u)>>(uint(o)%32)) ^ base.I32_rotr(az, o)
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = int32(uint32((aA^base.I32_rotr(aA, t))&u)>>(uint(o)%32)) ^ base.I32_rotr(aA, o)
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = int32(uint32((aB^base.I32_rotr(aB, t))&u)>>(uint(o)%32)) ^ base.I32_rotr(aB, o)
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = int32(uint32((aC^base.I32_rotr(aC, t))&u)>>(uint(o)%32)) ^ base.I32_rotr(aC, o)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = int32(uint32((aD^base.I32_rotr(aD, t))&u)>>(uint(o)%32)) ^ base.I32_rotr(aD, o)
	a0 = -64
	a1 = l0 - a0
	d0 = m.G0
	c = d0 + a0
	a2 = a1 & 7
	k = a1
	a3 = 1
h:
	if a2 != 0 {
		goto i
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l0)))
	hI = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cf ^ hI
	cg = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	hJ = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cg ^ hJ
	ch = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	hK = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ch ^ hK
	ci = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	hL = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ci ^ hL
	cj = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	hM = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cj ^ hM
	ck = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	hN = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ck ^ hN
	cl = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	hO = *(*int64)(unsafe.Add(a, uint32(k)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cl ^ hO
	cm = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	hP = *(*int64)(unsafe.Add(a, uint32(k)+56))
	cn = cf
	co = cg
	cp = ch
	cq = ci
	cr = cj
	cs = ck
	ct = cl
	cu = cm
	cv = cm ^ hP
j:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cv
	Q = cn
	R = co
	S = cp
	T = cq
	U = cr
	V = cs
	W = ct
	X = cu
	aE = 16384
k:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+61)))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(c)+54)))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+62)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(c)+34)))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+58)))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+51)))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+37)))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+59)))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+45)))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	D = 29
	n = 2040
	h = 3
	hQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(X)>>(uint(D)%64)))&n<<(uint(h)%32))+uint32(_consts[99])))
	E = 37
	hR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(W)>>(uint(E)%64)))&n<<(uint(h)%32))+uint32(_consts[100])))
	F = 45
	hS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(V)>>(uint(F)%64)))&n<<(uint(h)%32))+uint32(_consts[101])))
	G = 53
	v = 56
	hT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(U)>>(uint(G)%64)))<<(uint(h)%32)|v)+uint32(_consts[102])))
	ak = base.I32_wrap_i64(T)
	e = 6
	i = 16320
	hU = *(*int64)(unsafe.Add(a, uint32(ak<<(uint(e)%32)&i)+uint32(_consts[102])))
	al = base.I32_wrap_i64(S)
	w = 2
	hV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(w)%32))&i)+uint32(_consts[103])))
	am = base.I32_wrap_i64(R)
	x = 10
	hW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(x)%32))&i)+uint32(_consts[104])))
	an = base.I32_wrap_i64(Q)
	y = 18
	hX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(y)%32))&i)+uint32(_consts[105])))
	cw = hQ ^ (hR ^ (hS ^ (hT ^ (hU ^ (hV ^ (hW ^ hX))))))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	hY = *(*int64)(unsafe.Add(a, uint32(eV<<(uint(e)%32))+uint32(_consts[99])))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+53)))
	hZ = *(*int64)(unsafe.Add(a, uint32(eW<<(uint(e)%32))+uint32(_consts[100])))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+46)))
	h0 = *(*int64)(unsafe.Add(a, uint32(eX<<(uint(e)%32))+uint32(_consts[101])))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+39)))
	h1 = *(*int64)(unsafe.Add(a, uint32(eY<<(uint(e)%32))+uint32(_consts[106])))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	h2 = *(*int64)(unsafe.Add(a, uint32(eZ<<(uint(e)%32))+uint32(_consts[102])))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	h3 = *(*int64)(unsafe.Add(a, uint32(e0<<(uint(e)%32))+uint32(_consts[103])))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	h4 = *(*int64)(unsafe.Add(a, uint32(e1<<(uint(e)%32))+uint32(_consts[105])))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	h5 = *(*int64)(unsafe.Add(a, uint32(e2<<(uint(e)%32))+uint32(_consts[104])))
	cx = cw ^ (hY ^ (hZ ^ (h0 ^ (h1 ^ (h2 ^ (h3 ^ (h4 ^ h5)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cx
	h6 = *(*int64)(unsafe.Add(a, uint32(eN<<(uint(e)%32))+uint32(_consts[105])))
	h7 = *(*int64)(unsafe.Add(a, uint32(eO<<(uint(e)%32))+uint32(_consts[99])))
	h8 = *(*int64)(unsafe.Add(a, uint32(eP<<(uint(e)%32))+uint32(_consts[100])))
	h9 = *(*int64)(unsafe.Add(a, uint32(eQ<<(uint(e)%32))+uint32(_consts[101])))
	ia = *(*int64)(unsafe.Add(a, uint32(eR<<(uint(e)%32))+uint32(_consts[106])))
	ib = *(*int64)(unsafe.Add(a, uint32(eS<<(uint(e)%32))+uint32(_consts[102])))
	ic = *(*int64)(unsafe.Add(a, uint32(eT<<(uint(e)%32))+uint32(_consts[104])))
	id = *(*int64)(unsafe.Add(a, uint32(eU<<(uint(e)%32))+uint32(_consts[103])))
	ao = base.I32_wrap_i64(X)
	ie = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(y)%32))&i)+uint32(_consts[105])))
	ig = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(W)>>(uint(D)%64)))&n<<(uint(h)%32))+uint32(_consts[99])))
	ih = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(V)>>(uint(E)%64)))&n<<(uint(h)%32))+uint32(_consts[100])))
	ii = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(U)>>(uint(F)%64)))&n<<(uint(h)%32))+uint32(_consts[101])))
	ij = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(T)>>(uint(G)%64)))<<(uint(h)%32)|v)+uint32(_consts[102])))
	ik = *(*int64)(unsafe.Add(a, uint32(al<<(uint(e)%32)&i)+uint32(_consts[102])))
	il = *(*int64)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(w)%32))&i)+uint32(_consts[103])))
	im = *(*int64)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(x)%32))&i)+uint32(_consts[104])))
	cy = ie ^ (ig ^ (ih ^ (ii ^ (ij ^ (ik ^ (il ^ im))))))
	cz = h6 ^ (h7 ^ (h8 ^ (h9 ^ (ia ^ (ib ^ (ic ^ id)))))) ^ cy
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cz
	in = *(*int64)(unsafe.Add(a, uint32(eF<<(uint(e)%32))+uint32(_consts[104])))
	io = *(*int64)(unsafe.Add(a, uint32(eG<<(uint(e)%32))+uint32(_consts[105])))
	ip = *(*int64)(unsafe.Add(a, uint32(eH<<(uint(e)%32))+uint32(_consts[99])))
	iq = *(*int64)(unsafe.Add(a, uint32(eI<<(uint(e)%32))+uint32(_consts[100])))
	ir = *(*int64)(unsafe.Add(a, uint32(eJ<<(uint(e)%32))+uint32(_consts[101])))
	is = *(*int64)(unsafe.Add(a, uint32(eK<<(uint(e)%32))+uint32(_consts[106])))
	it = *(*int64)(unsafe.Add(a, uint32(eL<<(uint(e)%32))+uint32(_consts[103])))
	iu = *(*int64)(unsafe.Add(a, uint32(eM<<(uint(e)%32))+uint32(_consts[102])))
	iv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(x)%32))&i)+uint32(_consts[104])))
	ap = base.I32_wrap_i64(W)
	iw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(y)%32))&i)+uint32(_consts[105])))
	ix = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(V)>>(uint(D)%64)))&n<<(uint(h)%32))+uint32(_consts[99])))
	iy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(U)>>(uint(E)%64)))&n<<(uint(h)%32))+uint32(_consts[100])))
	iz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(T)>>(uint(F)%64)))&n<<(uint(h)%32))+uint32(_consts[101])))
	iA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(S)>>(uint(G)%64)))<<(uint(h)%32)|v)+uint32(_consts[102])))
	iB = *(*int64)(unsafe.Add(a, uint32(am<<(uint(e)%32)&i)+uint32(_consts[102])))
	iC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(w)%32))&i)+uint32(_consts[103])))
	cA = iv ^ (iw ^ (ix ^ (iy ^ (iz ^ (iA ^ (iB ^ iC))))))
	cB = in ^ (io ^ (ip ^ (iq ^ (ir ^ (is ^ (it ^ iu)))))) ^ cA
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cB
	iD = *(*int64)(unsafe.Add(a, uint32(ex<<(uint(e)%32))+uint32(_consts[102])))
	iE = *(*int64)(unsafe.Add(a, uint32(ey<<(uint(e)%32))+uint32(_consts[103])))
	iF = *(*int64)(unsafe.Add(a, uint32(ez<<(uint(e)%32))+uint32(_consts[104])))
	iG = *(*int64)(unsafe.Add(a, uint32(eA<<(uint(e)%32))+uint32(_consts[105])))
	iH = *(*int64)(unsafe.Add(a, uint32(eB<<(uint(e)%32))+uint32(_consts[99])))
	iI = *(*int64)(unsafe.Add(a, uint32(eC<<(uint(e)%32))+uint32(_consts[100])))
	iJ = *(*int64)(unsafe.Add(a, uint32(eD<<(uint(e)%32))+uint32(_consts[106])))
	iK = *(*int64)(unsafe.Add(a, uint32(eE<<(uint(e)%32))+uint32(_consts[101])))
	iL = *(*int64)(unsafe.Add(a, uint32(ao<<(uint(e)%32)&i)+uint32(_consts[102])))
	iM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(w)%32))&i)+uint32(_consts[103])))
	aq = base.I32_wrap_i64(V)
	iN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(x)%32))&i)+uint32(_consts[104])))
	ar = base.I32_wrap_i64(U)
	iO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(y)%32))&i)+uint32(_consts[105])))
	iP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(T)>>(uint(D)%64)))&n<<(uint(h)%32))+uint32(_consts[99])))
	iQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(S)>>(uint(E)%64)))&n<<(uint(h)%32))+uint32(_consts[100])))
	iR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(R)>>(uint(F)%64)))&n<<(uint(h)%32))+uint32(_consts[101])))
	iS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Q)>>(uint(G)%64)))<<(uint(h)%32)|v)+uint32(_consts[102])))
	cC = iL ^ (iM ^ (iN ^ (iO ^ (iP ^ (iQ ^ (iR ^ iS))))))
	cD = iD ^ (iE ^ (iF ^ (iG ^ (iH ^ (iI ^ (iJ ^ iK)))))) ^ cC
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cD
	iT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(X)>>(uint(G)%64)))<<(uint(h)%32)|v)+uint32(_consts[102])))
	iU = *(*int64)(unsafe.Add(a, uint32(ap<<(uint(e)%32)&i)+uint32(_consts[102])))
	iV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(w)%32))&i)+uint32(_consts[103])))
	iW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(x)%32))&i)+uint32(_consts[104])))
	iX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(y)%32))&i)+uint32(_consts[105])))
	iY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(S)>>(uint(D)%64)))&n<<(uint(h)%32))+uint32(_consts[99])))
	iZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(R)>>(uint(E)%64)))&n<<(uint(h)%32))+uint32(_consts[100])))
	i0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Q)>>(uint(F)%64)))&n<<(uint(h)%32))+uint32(_consts[101])))
	cE = iT ^ (iU ^ (iV ^ (iW ^ (iX ^ (iY ^ (iZ ^ i0))))))
	i1 = *(*int64)(unsafe.Add(a, uint32(ep<<(uint(e)%32))+uint32(_consts[106])))
	i2 = *(*int64)(unsafe.Add(a, uint32(eq<<(uint(e)%32))+uint32(_consts[102])))
	i3 = *(*int64)(unsafe.Add(a, uint32(er<<(uint(e)%32))+uint32(_consts[103])))
	i4 = *(*int64)(unsafe.Add(a, uint32(es<<(uint(e)%32))+uint32(_consts[104])))
	i5 = *(*int64)(unsafe.Add(a, uint32(et<<(uint(e)%32))+uint32(_consts[105])))
	i6 = *(*int64)(unsafe.Add(a, uint32(eu<<(uint(e)%32))+uint32(_consts[99])))
	i7 = *(*int64)(unsafe.Add(a, uint32(ev<<(uint(e)%32))+uint32(_consts[101])))
	i8 = *(*int64)(unsafe.Add(a, uint32(ew<<(uint(e)%32))+uint32(_consts[100])))
	cF = cE ^ (i1 ^ (i2 ^ (i3 ^ (i4 ^ (i5 ^ (i6 ^ (i7 ^ i8)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cF
	i9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(X)>>(uint(F)%64)))&n<<(uint(h)%32))+uint32(_consts[101])))
	ja = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(W)>>(uint(G)%64)))<<(uint(h)%32)|v)+uint32(_consts[102])))
	jb = *(*int64)(unsafe.Add(a, uint32(aq<<(uint(e)%32)&i)+uint32(_consts[102])))
	jc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(w)%32))&i)+uint32(_consts[103])))
	jd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(x)%32))&i)+uint32(_consts[104])))
	je = *(*int64)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(y)%32))&i)+uint32(_consts[105])))
	jf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(R)>>(uint(D)%64)))&n<<(uint(h)%32))+uint32(_consts[99])))
	jg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Q)>>(uint(E)%64)))&n<<(uint(h)%32))+uint32(_consts[100])))
	cG = i9 ^ (ja ^ (jb ^ (jc ^ (jd ^ (je ^ (jf ^ jg))))))
	jh = *(*int64)(unsafe.Add(a, uint32(eh<<(uint(e)%32))+uint32(_consts[101])))
	ji = *(*int64)(unsafe.Add(a, uint32(ei<<(uint(e)%32))+uint32(_consts[106])))
	jj = *(*int64)(unsafe.Add(a, uint32(ej<<(uint(e)%32))+uint32(_consts[102])))
	jk = *(*int64)(unsafe.Add(a, uint32(ek<<(uint(e)%32))+uint32(_consts[103])))
	jl = *(*int64)(unsafe.Add(a, uint32(el<<(uint(e)%32))+uint32(_consts[104])))
	jm = *(*int64)(unsafe.Add(a, uint32(em<<(uint(e)%32))+uint32(_consts[105])))
	jn = *(*int64)(unsafe.Add(a, uint32(en<<(uint(e)%32))+uint32(_consts[100])))
	jo = *(*int64)(unsafe.Add(a, uint32(eo<<(uint(e)%32))+uint32(_consts[99])))
	cH = cG ^ (jh ^ (ji ^ (jj ^ (jk ^ (jl ^ (jm ^ (jn ^ jo)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cH
	jp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(X)>>(uint(E)%64)))&n<<(uint(h)%32))+uint32(_consts[100])))
	jq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(W)>>(uint(F)%64)))&n<<(uint(h)%32))+uint32(_consts[101])))
	jr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(V)>>(uint(G)%64)))<<(uint(h)%32)|v)+uint32(_consts[102])))
	js = *(*int64)(unsafe.Add(a, uint32(ar<<(uint(e)%32)&i)+uint32(_consts[102])))
	jt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(w)%32))&i)+uint32(_consts[103])))
	ju = *(*int64)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(x)%32))&i)+uint32(_consts[104])))
	jv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(y)%32))&i)+uint32(_consts[105])))
	jw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Q)>>(uint(D)%64)))&n<<(uint(h)%32))+uint32(_consts[99])))
	cI = jp ^ (jq ^ (jr ^ (js ^ (jt ^ (ju ^ (jv ^ jw))))))
	jx = *(*int64)(unsafe.Add(a, uint32(d9<<(uint(e)%32))+uint32(_consts[100])))
	jy = *(*int64)(unsafe.Add(a, uint32(ea<<(uint(e)%32))+uint32(_consts[101])))
	jz = *(*int64)(unsafe.Add(a, uint32(eb<<(uint(e)%32))+uint32(_consts[106])))
	jA = *(*int64)(unsafe.Add(a, uint32(ec<<(uint(e)%32))+uint32(_consts[102])))
	jB = *(*int64)(unsafe.Add(a, uint32(ed<<(uint(e)%32))+uint32(_consts[103])))
	jC = *(*int64)(unsafe.Add(a, uint32(ee<<(uint(e)%32))+uint32(_consts[104])))
	jD = *(*int64)(unsafe.Add(a, uint32(ef<<(uint(e)%32))+uint32(_consts[99])))
	jE = *(*int64)(unsafe.Add(a, uint32(eg<<(uint(e)%32))+uint32(_consts[105])))
	cJ = cI ^ (jx ^ (jy ^ (jz ^ (jA ^ (jB ^ (jC ^ (jD ^ jE)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cJ
	jF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(w)%32))&i)+uint32(_consts[103])))
	jG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(x)%32))&i)+uint32(_consts[104])))
	jH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(y)%32))&i)+uint32(_consts[105])))
	jI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(U)>>(uint(D)%64)))&n<<(uint(h)%32))+uint32(_consts[99])))
	jJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(T)>>(uint(E)%64)))&n<<(uint(h)%32))+uint32(_consts[100])))
	jK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(S)>>(uint(F)%64)))&n<<(uint(h)%32))+uint32(_consts[101])))
	jL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(R)>>(uint(G)%64)))<<(uint(h)%32)|v)+uint32(_consts[102])))
	jM = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[102])))
	jN = *(*int64)(unsafe.Add(a, uint32(an<<(uint(e)%32)&i)+uint32(_consts[102])))
	cK = jF ^ (jG ^ (jH ^ (jI ^ (jJ ^ (jK ^ (jL ^ (jM ^ jN)))))))
	jO = *(*int64)(unsafe.Add(a, uint32(d1<<(uint(e)%32))+uint32(_consts[103])))
	jP = *(*int64)(unsafe.Add(a, uint32(d2<<(uint(e)%32))+uint32(_consts[104])))
	jQ = *(*int64)(unsafe.Add(a, uint32(d3<<(uint(e)%32))+uint32(_consts[105])))
	jR = *(*int64)(unsafe.Add(a, uint32(d4<<(uint(e)%32))+uint32(_consts[99])))
	jS = *(*int64)(unsafe.Add(a, uint32(d5<<(uint(e)%32))+uint32(_consts[100])))
	jT = *(*int64)(unsafe.Add(a, uint32(d6<<(uint(e)%32))+uint32(_consts[101])))
	jU = *(*int64)(unsafe.Add(a, uint32(d7<<(uint(e)%32))+uint32(_consts[102])))
	jV = *(*int64)(unsafe.Add(a, uint32(d8<<(uint(e)%32))+uint32(_consts[106])))
	cL = cK ^ (jO ^ (jP ^ (jQ ^ (jR ^ (jS ^ (jT ^ (jU ^ jV)))))))
	*(*int64)(unsafe.Add(a, uint32(c))) = cL
	a4 = aE + 8
	if a4 != 16464 {
		Q = cK
		R = cA
		S = cy
		T = cw
		U = cI
		V = cG
		W = cE
		X = cC
		aE = a4
		goto k
	}
	if a2 != 0 {
		goto l
	}
	jW = *(*int64)(unsafe.Add(a, uint32(k)))
	jX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jW ^ jX ^ cL
	jY = *(*int64)(unsafe.Add(a, uint32(k)+8))
	jZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jY ^ jZ ^ cB
	j0 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	j1 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = j0 ^ j1 ^ cz
	j2 = *(*int64)(unsafe.Add(a, uint32(k)+24))
	j3 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = j2 ^ j3 ^ cx
	j4 = *(*int64)(unsafe.Add(a, uint32(k)+32))
	j5 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = j4 ^ j5 ^ cJ
	j6 = *(*int64)(unsafe.Add(a, uint32(k)+40))
	j7 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = j6 ^ j7 ^ cH
	j8 = *(*int64)(unsafe.Add(a, uint32(k)+48))
	j9 = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = j8 ^ j9 ^ cF
	ka = *(*int64)(unsafe.Add(a, uint32(k)+56))
	kb = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = ka ^ kb ^ cD
m:
	bb = a3 - 1
	if bb != 0 {
		k = k - -64
		a3 = bb
		goto h
	}
	bc = 0
	if l1 == bc {
		bd = bc
		goto n
	}
	kc = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = kj
	Fn15911(m, l0, 168)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto o
	}
	bd = 1
n:
	if bd == 0 {
		aH = aI
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 64
	aH = 1
a:
	return aH
d:
	aK = l0 + ab
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+64)))
	cN = cM | int32(base.Ui32(int32(128))>>(uint(aJ)%32))
	*(*uint8)(unsafe.Add(a, uint32(aK)+64)) = uint8(cN)
	goto e
f:
	if 503 < uint32(Y) {
		goto c
	}
	aM = ab ^ 63
	if aM == 0 {
		goto c
	}
	base.MemoryFill(m, l0+aL - -64, int32(0), aM)
c:
	aN = -64
	aO = l0 - aN
	cP = m.G0
	b = cP + aN
	aP = aO & 7
	j = aO
	aQ = 1
p:
	if aP != 0 {
		goto q
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l0)))
	fd = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bt ^ fd
	bu = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	fe = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bu ^ fe
	bv = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ff = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bv ^ ff
	bw = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	fg = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bw ^ fg
	bx = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	fh = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bx ^ fh
	by = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	fi = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = by ^ fi
	bz = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	fj = *(*int64)(unsafe.Add(a, uint32(j)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bz ^ fj
	bA = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	fk = *(*int64)(unsafe.Add(a, uint32(j)+56))
	bB = bt
	bC = bu
	bD = bv
	bE = bw
	bF = bx
	bG = by
	bH = bz
	bI = bA
	bJ = bA ^ fk
r:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	H = bB
	I = bC
	J = bD
	K = bE
	L = bF
	N = bG
	O = bH
	P = bI
	as = 16384
s:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+54)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+34)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b)+58)))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+51)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+37)))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	z = 29
	l = 2040
	f = 3
	fl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(P)>>(uint(z)%64)))&l<<(uint(f)%32))+uint32(_consts[99])))
	A = 37
	fm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(O)>>(uint(A)%64)))&l<<(uint(f)%32))+uint32(_consts[100])))
	B = 45
	fn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(N)>>(uint(B)%64)))&l<<(uint(f)%32))+uint32(_consts[101])))
	C = 53
	p = 56
	fo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(L)>>(uint(C)%64)))<<(uint(f)%32)|p)+uint32(_consts[102])))
	ac = base.I32_wrap_i64(K)
	d = 6
	g = 16320
	fp = *(*int64)(unsafe.Add(a, uint32(ac<<(uint(d)%32)&g)+uint32(_consts[102])))
	ad = base.I32_wrap_i64(J)
	q = 2
	fq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(q)%32))&g)+uint32(_consts[103])))
	ae = base.I32_wrap_i64(I)
	r = 10
	fr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(r)%32))&g)+uint32(_consts[104])))
	af = base.I32_wrap_i64(H)
	s = 18
	fs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(s)%32))&g)+uint32(_consts[105])))
	bK = fl ^ (fm ^ (fn ^ (fo ^ (fp ^ (fq ^ (fr ^ fs))))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	ft = *(*int64)(unsafe.Add(a, uint32(dK<<(uint(d)%32))+uint32(_consts[99])))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+53)))
	fu = *(*int64)(unsafe.Add(a, uint32(dL<<(uint(d)%32))+uint32(_consts[100])))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	fv = *(*int64)(unsafe.Add(a, uint32(dM<<(uint(d)%32))+uint32(_consts[101])))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	fw = *(*int64)(unsafe.Add(a, uint32(dN<<(uint(d)%32))+uint32(_consts[106])))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	fx = *(*int64)(unsafe.Add(a, uint32(dO<<(uint(d)%32))+uint32(_consts[102])))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	fy = *(*int64)(unsafe.Add(a, uint32(dP<<(uint(d)%32))+uint32(_consts[103])))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	fz = *(*int64)(unsafe.Add(a, uint32(dQ<<(uint(d)%32))+uint32(_consts[105])))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	fA = *(*int64)(unsafe.Add(a, uint32(dR<<(uint(d)%32))+uint32(_consts[104])))
	bL = bK ^ (ft ^ (fu ^ (fv ^ (fw ^ (fx ^ (fy ^ (fz ^ fA)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bL
	fB = *(*int64)(unsafe.Add(a, uint32(dC<<(uint(d)%32))+uint32(_consts[105])))
	fC = *(*int64)(unsafe.Add(a, uint32(dD<<(uint(d)%32))+uint32(_consts[99])))
	fD = *(*int64)(unsafe.Add(a, uint32(dE<<(uint(d)%32))+uint32(_consts[100])))
	fE = *(*int64)(unsafe.Add(a, uint32(dF<<(uint(d)%32))+uint32(_consts[101])))
	fF = *(*int64)(unsafe.Add(a, uint32(dG<<(uint(d)%32))+uint32(_consts[106])))
	fG = *(*int64)(unsafe.Add(a, uint32(dH<<(uint(d)%32))+uint32(_consts[102])))
	fH = *(*int64)(unsafe.Add(a, uint32(dI<<(uint(d)%32))+uint32(_consts[104])))
	fI = *(*int64)(unsafe.Add(a, uint32(dJ<<(uint(d)%32))+uint32(_consts[103])))
	ag = base.I32_wrap_i64(P)
	fJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(s)%32))&g)+uint32(_consts[105])))
	fK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(O)>>(uint(z)%64)))&l<<(uint(f)%32))+uint32(_consts[99])))
	fL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(N)>>(uint(A)%64)))&l<<(uint(f)%32))+uint32(_consts[100])))
	fM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(L)>>(uint(B)%64)))&l<<(uint(f)%32))+uint32(_consts[101])))
	fN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(K)>>(uint(C)%64)))<<(uint(f)%32)|p)+uint32(_consts[102])))
	fO = *(*int64)(unsafe.Add(a, uint32(ad<<(uint(d)%32)&g)+uint32(_consts[102])))
	fP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(q)%32))&g)+uint32(_consts[103])))
	fQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(r)%32))&g)+uint32(_consts[104])))
	bM = fJ ^ (fK ^ (fL ^ (fM ^ (fN ^ (fO ^ (fP ^ fQ))))))
	bN = fB ^ (fC ^ (fD ^ (fE ^ (fF ^ (fG ^ (fH ^ fI)))))) ^ bM
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bN
	fR = *(*int64)(unsafe.Add(a, uint32(du<<(uint(d)%32))+uint32(_consts[104])))
	fS = *(*int64)(unsafe.Add(a, uint32(dv<<(uint(d)%32))+uint32(_consts[105])))
	fT = *(*int64)(unsafe.Add(a, uint32(dw<<(uint(d)%32))+uint32(_consts[99])))
	fU = *(*int64)(unsafe.Add(a, uint32(dx<<(uint(d)%32))+uint32(_consts[100])))
	fV = *(*int64)(unsafe.Add(a, uint32(dy<<(uint(d)%32))+uint32(_consts[101])))
	fW = *(*int64)(unsafe.Add(a, uint32(dz<<(uint(d)%32))+uint32(_consts[106])))
	fX = *(*int64)(unsafe.Add(a, uint32(dA<<(uint(d)%32))+uint32(_consts[103])))
	fY = *(*int64)(unsafe.Add(a, uint32(dB<<(uint(d)%32))+uint32(_consts[102])))
	fZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(r)%32))&g)+uint32(_consts[104])))
	ah = base.I32_wrap_i64(O)
	f0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(s)%32))&g)+uint32(_consts[105])))
	f1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(N)>>(uint(z)%64)))&l<<(uint(f)%32))+uint32(_consts[99])))
	f2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(L)>>(uint(A)%64)))&l<<(uint(f)%32))+uint32(_consts[100])))
	f3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(K)>>(uint(B)%64)))&l<<(uint(f)%32))+uint32(_consts[101])))
	f4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(J)>>(uint(C)%64)))<<(uint(f)%32)|p)+uint32(_consts[102])))
	f5 = *(*int64)(unsafe.Add(a, uint32(ae<<(uint(d)%32)&g)+uint32(_consts[102])))
	f6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(q)%32))&g)+uint32(_consts[103])))
	bO = fZ ^ (f0 ^ (f1 ^ (f2 ^ (f3 ^ (f4 ^ (f5 ^ f6))))))
	bP = fR ^ (fS ^ (fT ^ (fU ^ (fV ^ (fW ^ (fX ^ fY)))))) ^ bO
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bP
	f7 = *(*int64)(unsafe.Add(a, uint32(dm<<(uint(d)%32))+uint32(_consts[102])))
	f8 = *(*int64)(unsafe.Add(a, uint32(dn<<(uint(d)%32))+uint32(_consts[103])))
	f9 = *(*int64)(unsafe.Add(a, uint32(do<<(uint(d)%32))+uint32(_consts[104])))
	ga = *(*int64)(unsafe.Add(a, uint32(dp<<(uint(d)%32))+uint32(_consts[105])))
	gb = *(*int64)(unsafe.Add(a, uint32(dq<<(uint(d)%32))+uint32(_consts[99])))
	gc = *(*int64)(unsafe.Add(a, uint32(dr<<(uint(d)%32))+uint32(_consts[100])))
	gd = *(*int64)(unsafe.Add(a, uint32(ds<<(uint(d)%32))+uint32(_consts[106])))
	ge = *(*int64)(unsafe.Add(a, uint32(dt<<(uint(d)%32))+uint32(_consts[101])))
	gf = *(*int64)(unsafe.Add(a, uint32(ag<<(uint(d)%32)&g)+uint32(_consts[102])))
	gg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(q)%32))&g)+uint32(_consts[103])))
	ai = base.I32_wrap_i64(N)
	gh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(r)%32))&g)+uint32(_consts[104])))
	aj = base.I32_wrap_i64(L)
	gi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(s)%32))&g)+uint32(_consts[105])))
	gj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(K)>>(uint(z)%64)))&l<<(uint(f)%32))+uint32(_consts[99])))
	gk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(J)>>(uint(A)%64)))&l<<(uint(f)%32))+uint32(_consts[100])))
	gl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(I)>>(uint(B)%64)))&l<<(uint(f)%32))+uint32(_consts[101])))
	gm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(H)>>(uint(C)%64)))<<(uint(f)%32)|p)+uint32(_consts[102])))
	bQ = gf ^ (gg ^ (gh ^ (gi ^ (gj ^ (gk ^ (gl ^ gm))))))
	bR = f7 ^ (f8 ^ (f9 ^ (ga ^ (gb ^ (gc ^ (gd ^ ge)))))) ^ bQ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	gn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(P)>>(uint(C)%64)))<<(uint(f)%32)|p)+uint32(_consts[102])))
	gp = *(*int64)(unsafe.Add(a, uint32(ah<<(uint(d)%32)&g)+uint32(_consts[102])))
	gq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(q)%32))&g)+uint32(_consts[103])))
	gr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(r)%32))&g)+uint32(_consts[104])))
	gs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(s)%32))&g)+uint32(_consts[105])))
	gt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(J)>>(uint(z)%64)))&l<<(uint(f)%32))+uint32(_consts[99])))
	gu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(I)>>(uint(A)%64)))&l<<(uint(f)%32))+uint32(_consts[100])))
	gv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(H)>>(uint(B)%64)))&l<<(uint(f)%32))+uint32(_consts[101])))
	bS = gn ^ (gp ^ (gq ^ (gr ^ (gs ^ (gt ^ (gu ^ gv))))))
	gw = *(*int64)(unsafe.Add(a, uint32(de<<(uint(d)%32))+uint32(_consts[106])))
	gx = *(*int64)(unsafe.Add(a, uint32(df<<(uint(d)%32))+uint32(_consts[102])))
	gy = *(*int64)(unsafe.Add(a, uint32(dg<<(uint(d)%32))+uint32(_consts[103])))
	gz = *(*int64)(unsafe.Add(a, uint32(dh<<(uint(d)%32))+uint32(_consts[104])))
	gA = *(*int64)(unsafe.Add(a, uint32(di<<(uint(d)%32))+uint32(_consts[105])))
	gB = *(*int64)(unsafe.Add(a, uint32(dj<<(uint(d)%32))+uint32(_consts[99])))
	gC = *(*int64)(unsafe.Add(a, uint32(dk<<(uint(d)%32))+uint32(_consts[101])))
	gD = *(*int64)(unsafe.Add(a, uint32(dl<<(uint(d)%32))+uint32(_consts[100])))
	bT = bS ^ (gw ^ (gx ^ (gy ^ (gz ^ (gA ^ (gB ^ (gC ^ gD)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bT
	gE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(P)>>(uint(B)%64)))&l<<(uint(f)%32))+uint32(_consts[101])))
	gF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(O)>>(uint(C)%64)))<<(uint(f)%32)|p)+uint32(_consts[102])))
	gG = *(*int64)(unsafe.Add(a, uint32(ai<<(uint(d)%32)&g)+uint32(_consts[102])))
	gH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(q)%32))&g)+uint32(_consts[103])))
	gI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(r)%32))&g)+uint32(_consts[104])))
	gJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(s)%32))&g)+uint32(_consts[105])))
	gK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(I)>>(uint(z)%64)))&l<<(uint(f)%32))+uint32(_consts[99])))
	gL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(H)>>(uint(A)%64)))&l<<(uint(f)%32))+uint32(_consts[100])))
	bU = gE ^ (gF ^ (gG ^ (gH ^ (gI ^ (gJ ^ (gK ^ gL))))))
	gM = *(*int64)(unsafe.Add(a, uint32(c6<<(uint(d)%32))+uint32(_consts[101])))
	gN = *(*int64)(unsafe.Add(a, uint32(c7<<(uint(d)%32))+uint32(_consts[106])))
	gO = *(*int64)(unsafe.Add(a, uint32(c8<<(uint(d)%32))+uint32(_consts[102])))
	gP = *(*int64)(unsafe.Add(a, uint32(c9<<(uint(d)%32))+uint32(_consts[103])))
	gQ = *(*int64)(unsafe.Add(a, uint32(da<<(uint(d)%32))+uint32(_consts[104])))
	gR = *(*int64)(unsafe.Add(a, uint32(db<<(uint(d)%32))+uint32(_consts[105])))
	gS = *(*int64)(unsafe.Add(a, uint32(dc<<(uint(d)%32))+uint32(_consts[100])))
	gT = *(*int64)(unsafe.Add(a, uint32(dd<<(uint(d)%32))+uint32(_consts[99])))
	bV = bU ^ (gM ^ (gN ^ (gO ^ (gP ^ (gQ ^ (gR ^ (gS ^ gT)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bV
	gU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(P)>>(uint(A)%64)))&l<<(uint(f)%32))+uint32(_consts[100])))
	gV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(O)>>(uint(B)%64)))&l<<(uint(f)%32))+uint32(_consts[101])))
	gW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(N)>>(uint(C)%64)))<<(uint(f)%32)|p)+uint32(_consts[102])))
	gX = *(*int64)(unsafe.Add(a, uint32(aj<<(uint(d)%32)&g)+uint32(_consts[102])))
	gY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(q)%32))&g)+uint32(_consts[103])))
	gZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(r)%32))&g)+uint32(_consts[104])))
	g0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(s)%32))&g)+uint32(_consts[105])))
	g1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(H)>>(uint(z)%64)))&l<<(uint(f)%32))+uint32(_consts[99])))
	bW = gU ^ (gV ^ (gW ^ (gX ^ (gY ^ (gZ ^ (g0 ^ g1))))))
	g2 = *(*int64)(unsafe.Add(a, uint32(cY<<(uint(d)%32))+uint32(_consts[100])))
	g3 = *(*int64)(unsafe.Add(a, uint32(cZ<<(uint(d)%32))+uint32(_consts[101])))
	g4 = *(*int64)(unsafe.Add(a, uint32(c0<<(uint(d)%32))+uint32(_consts[106])))
	g5 = *(*int64)(unsafe.Add(a, uint32(c1<<(uint(d)%32))+uint32(_consts[102])))
	g6 = *(*int64)(unsafe.Add(a, uint32(c2<<(uint(d)%32))+uint32(_consts[103])))
	g7 = *(*int64)(unsafe.Add(a, uint32(c3<<(uint(d)%32))+uint32(_consts[104])))
	g8 = *(*int64)(unsafe.Add(a, uint32(c4<<(uint(d)%32))+uint32(_consts[99])))
	g9 = *(*int64)(unsafe.Add(a, uint32(c5<<(uint(d)%32))+uint32(_consts[105])))
	bX = bW ^ (g2 ^ (g3 ^ (g4 ^ (g5 ^ (g6 ^ (g7 ^ (g8 ^ g9)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bX
	ha = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(q)%32))&g)+uint32(_consts[103])))
	hb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(r)%32))&g)+uint32(_consts[104])))
	hc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(s)%32))&g)+uint32(_consts[105])))
	hd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(L)>>(uint(z)%64)))&l<<(uint(f)%32))+uint32(_consts[99])))
	he = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(K)>>(uint(A)%64)))&l<<(uint(f)%32))+uint32(_consts[100])))
	hf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(J)>>(uint(B)%64)))&l<<(uint(f)%32))+uint32(_consts[101])))
	hg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(I)>>(uint(C)%64)))<<(uint(f)%32)|p)+uint32(_consts[102])))
	hh = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[102])))
	hi = *(*int64)(unsafe.Add(a, uint32(af<<(uint(d)%32)&g)+uint32(_consts[102])))
	bY = ha ^ (hb ^ (hc ^ (hd ^ (he ^ (hf ^ (hg ^ (hh ^ hi)))))))
	hj = *(*int64)(unsafe.Add(a, uint32(cQ<<(uint(d)%32))+uint32(_consts[103])))
	hk = *(*int64)(unsafe.Add(a, uint32(cR<<(uint(d)%32))+uint32(_consts[104])))
	hl = *(*int64)(unsafe.Add(a, uint32(cS<<(uint(d)%32))+uint32(_consts[105])))
	hm = *(*int64)(unsafe.Add(a, uint32(cT<<(uint(d)%32))+uint32(_consts[99])))
	hn = *(*int64)(unsafe.Add(a, uint32(cU<<(uint(d)%32))+uint32(_consts[100])))
	ho = *(*int64)(unsafe.Add(a, uint32(cV<<(uint(d)%32))+uint32(_consts[101])))
	hp = *(*int64)(unsafe.Add(a, uint32(cW<<(uint(d)%32))+uint32(_consts[102])))
	hq = *(*int64)(unsafe.Add(a, uint32(cX<<(uint(d)%32))+uint32(_consts[106])))
	bZ = bY ^ (hj ^ (hk ^ (hl ^ (hm ^ (hn ^ (ho ^ (hp ^ hq)))))))
	*(*int64)(unsafe.Add(a, uint32(b))) = bZ
	aR = as + 8
	if aR != 16464 {
		H = bY
		I = bO
		J = bM
		K = bK
		L = bW
		N = bU
		O = bS
		P = bQ
		as = aR
		goto s
	}
	if aP != 0 {
		goto t
	}
	hr = *(*int64)(unsafe.Add(a, uint32(j)))
	hs = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hr ^ hs ^ bZ
	ht = *(*int64)(unsafe.Add(a, uint32(j)+8))
	hu = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ht ^ hu ^ bP
	hv = *(*int64)(unsafe.Add(a, uint32(j)+16))
	hw = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hv ^ hw ^ bN
	hx = *(*int64)(unsafe.Add(a, uint32(j)+24))
	hy = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hx ^ hy ^ bL
	hz = *(*int64)(unsafe.Add(a, uint32(j)+32))
	hA = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hz ^ hA ^ bX
	hB = *(*int64)(unsafe.Add(a, uint32(j)+40))
	hC = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = hB ^ hC ^ bV
	hD = *(*int64)(unsafe.Add(a, uint32(j)+48))
	hE = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = hD ^ hE ^ bT
	hF = *(*int64)(unsafe.Add(a, uint32(j)+56))
	hG = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = hF ^ hG ^ bR
u:
	aY = aQ - 1
	if aY != 0 {
		j = j - -64
		aQ = aY
		goto p
	}
	av = 0
	goto g
q:
	be = *(*int64)(unsafe.Add(a, uint32(j)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(j)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l0)))
	fc = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bl ^ fc
	bm = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bm ^ bk
	bn = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn ^ bj
	bo = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo ^ bi
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bp ^ bh
	bq = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bq ^ bg
	br = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br ^ bf
	bs = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	bB = bl
	bC = bm
	bD = bn
	bE = bo
	bF = bp
	bG = bq
	bH = br
	bI = bs
	bJ = bs ^ be
	goto r
t:
	Z = -64
v:
	aS = l0 + Z
	at = -64
	aT = aS - at
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	aU = j + Z
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(aU-at))))
	aV = b + Z
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(aV-at))))
	dV = dS ^ (dT ^ dU)
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(dV)
	au = 65
	aW = aS + au
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(aU+au))))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(aV+au))))
	dZ = dW ^ (dX ^ dY)
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(dZ)
	aX = Z + 2
	if aX != 0 {
		Z = aX
		goto v
	}
	goto u
i:
	b0 = *(*int64)(unsafe.Add(a, uint32(k)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(k)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	hH = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c))) = b7 ^ hH
	b8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b8 ^ b6
	b9 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b9 ^ b5
	ca = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ca ^ b4
	cb = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cb ^ b3
	cc = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cc ^ b2
	cd = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cd ^ b1
	ce = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	cn = b7
	co = b8
	cp = b9
	cq = ca
	cr = cb
	cs = cc
	ct = cd
	cu = ce
	cv = ce ^ b0
	goto j
l:
	aa = -64
w:
	a5 = l0 + aa
	aF = -64
	a6 = a5 - aF
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	a7 = k + aa
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(a7-aF))))
	a8 = c + aa
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(a8-aF))))
	e6 = e3 ^ (e4 ^ e5)
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(e6)
	aG = 65
	a9 = a5 + aG
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+aG))))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8+aG))))
	fa = e7 ^ (e8 ^ e9)
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(fa)
	ba = aa + 2
	if ba != 0 {
		aa = ba
		goto w
	}
	goto m
o:
	return 0
}
func Fn19971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, H, b, r, s, e, I, t, J, f, u, g, v, j, K, L int32
	var k, N, O, l, w, n, P, Q, x, R, c, h, S, T, y, o int32
	var z, A, U, B, V, W, X, p, C, D, E, Y, q, Z, i, aa int32
	var ab, F, G int32
	d = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l5))) = d
	if l0 == d {
		goto g
	}
	r = 8892582
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+97)))
	switch s - 109 {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8:
		e = r
		goto b
	case 9:
		goto i
	default:
	}
	if s != 186 {
		e = r
		goto b
	}
h:
	e = 8923010
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	Fn19918(m, 21, 8599197, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 148759
	*(*int32)(unsafe.Add(a, uint32(b))) = 8796958
	t = 21
	Fn19918(m, t, 9006668, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	G = t
k:
	m.G0 = b + 32
	return G
l:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f <= 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f != 1 {
		goto m
	}
	w = d
n:
	n = *(*int32)(unsafe.Add(a, uint32(u+w<<4)+4))
	if n == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = Q
c:
	x = Fn20145(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if x != 0 {
		goto o
	}
p:
	q = 0
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if Z == q {
		F = q
		goto q
	}
	i = q
d:
	aa = Fn19983(m, l0, i)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	F = aa
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+456)) = 0
	G = F
	goto k
i:
	if l1 != 0 {
		goto l
	}
	goto j
g:
	e = 9082591
	goto b
a:
	return 0
m:
	g = u + 20
	v = d
r:
	j = *(*int32)(unsafe.Add(a, uint32(g-16)))
	if j != 0 {
		goto s
	}
t:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k != 0 {
		goto u
	}
v:
	l = v + 2
	if f&2147483646 != l {
		g = g + 32
		v = l
		goto r
	}
	if f&1 == 0 {
		goto c
	}
	w = l
	goto n
s:
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = L
	goto t
u:
	N = *(*int32)(unsafe.Add(a, uint32(k)+4))
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = O
	goto v
o:
	c = x
	h = 0
w:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if S != 0 {
		i = c
		goto d
	}
	if c != 513 {
		goto e
	}
	if 25 <= h {
		goto e
	}
	D = h + 1
x:
	E = Fn20145(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if E != 0 {
		c = E
		h = D
		goto w
	}
	goto p
e:
	if c != 17 {
		i = c
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if T != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if y <= 0 {
		goto f
	}
	o = 12
	z = 0
	A = y
y:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(U+o)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(B)+78)))
	if V&8 != 0 {
		goto z
	}
	p = A
A:
	C = z + 1
	if C < p {
		o = o + 16
		z = C
		A = p
		goto y
	}
f:
	if h == 0 {
		D = 1
		goto x
	}
	i = 17
	goto d
z:
	Fn20020(m, B)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = X
	goto A
}
func Fn20009(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, b, c, e, g, w, x, y, z, A, B, q, C, D, E, F int32
	var G, H, k, o, I, J, K, L, N, O, P, Q, R, l, h, f int32
	var S, T, r, i, d, U, V, s, W, X, j, Y, p, t, Z, aa int32
	var u, ab, ac, ad, ae, af, ag, n int32
	var ah, ai int64
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if v != 0 {
		n = 0
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	g = *(*int32)(unsafe.Add(a, uint32(e)+20))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if w&4 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+28))
	y = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(x) < uint32(y) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if z == 0 {
		goto f
	}
	A = Fn20013(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	k = A
d:
	if k != 0 {
		n = k
		goto a
	}
f:
	o = 0
	ah = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(c))) = ai
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	J = int32(uint32(I) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(J)
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+38)))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(K)
	L = 257
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(L)
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	P = 8256
	*(*uint16)(unsafe.Add(a, uint32(c)+21)) = uint16(P)
	Q = 32
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(Q)
	R = O - N
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(R)
	base.MemoryFill(m, c+24, o, int32(76))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if S&12 == o {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+40))
	r = T - l
	if r == 0 {
		goto e
	}
	base.MemoryFill(m, h+l, int32(0), r)
e:
	i = h + l
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+7)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(i)+1)) = d
	U = 13
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(f)+40))
	s = 8
	W = int32(uint32(V) >> (uint(s) % 32))
	*(*uint8)(unsafe.Add(a, uint32(i)+5)) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*uint8)(unsafe.Add(a, uint32(i)+6)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(d)
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 14058
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 14059
	Y = 257
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(Y)
	p = l + s
	*(*uint16)(unsafe.Add(a, uint32(b)+18)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h + p
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t)+21)))
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(t)+30))
	*(*int32)(unsafe.Add(a, uint32(b)+14)) = aa
	u = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h + u
	ab = u - j
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(ab)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(d)
	ac = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = (ac - p) & 65535
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(j)
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	ae = ad | 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(ae)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	*(*uint8)(unsafe.Add(a, uint32(c)+55)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(c)+54)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+52)) = uint16(d)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	*(*uint8)(unsafe.Add(a, uint32(c)+67)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(c)+66)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = j
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(j)
	n = o
a:
	return n
b:
	q = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if q != 0 {
		n = q
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+156))
	D = *(*int32)(unsafe.Add(a, uint32(g)+168))
	if uint32(D) < uint32(C) {
		goto g
	}
	G = Fn20015(m, e)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		k = G
		goto d
	}
c:
	return 0
g:
	E = Fn20014(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	k = E
	goto d
}
func Fn20482(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, z, d, b, A, n, h, B, e, f, g, o, p, C, q, r int32
	var s, D, t, E, F, G, H, I, u, J, v, i, w, K, L, N int32
	var O, P, j, Q, x, y, R, c, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, k, aj, ak int32
	_, _, _ = ad, af, aj
	if l2 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b = Fn19943(m, z, base.I64_extend_i32_u(d)+1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	if d != 0 {
		goto h
	}
i:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(d+b))) = uint8(n)
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	B = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[109]))))
	if B < n {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t == 0 {
		goto l
	}
	v = t
m:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(i)+364))
	if w == 0 {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+181)))
	if K != 0 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if L != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+368))
	O = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[110])))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	j = m.T0[w].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, N, 32, O, b, 0, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if j == 1 {
		goto n
	}
	if j&-3 == 0 {
		goto o
	}
	x = 1
	y = 8652067
p:
	Fn19984(m, l0, y, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(S) <= uint32(b) {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(T) <= uint32(b) {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(b) < uint32(V) {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = b
	return
b:
	return
a:
	return
h:
	base.MemoryCopy(m, b, l, d)
	goto i
j:
	if h == 91 {
		goto r
	}
	e = h
s:
	f = 1
	g = b
t:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f+b))))
	if e == o {
		goto u
	}
	q = f
	r = o
v:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(r)
	s = 1
	f = q + s
	g = g + s
	goto t
r:
	e = 93
	goto s
w:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(D)
	goto k
u:
	p = f + 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b+p))))
	if C != e {
		goto w
	}
	q = p
	r = e
	goto v
c:
	k = 0
	aj = Fn20544(m, v, k, l1, k, k, b, -7)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
l:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if E != 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+80)))
	if G&8 != 0 {
		goto g
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	I = H | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(I)
g:
	u = Fn20115(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if u == 0 {
		goto d
	}
	v = u
	goto m
o:
	if j == 0 {
		goto c
	}
	goto d
n:
	x = 23
	y = 8894810
	goto p
e:
	Z = *(*int32)(unsafe.Add(a, _consts[111]))
	if Z != 0 {
		goto x
	}
y:
	ah = *(*int32)(unsafe.Add(a, _consts[112]))
	m.T0[ah].(func(*base.Module, int32))(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	return
f:
	X = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if X == 0 {
		goto e
	}
	Fn19923(m, c, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return
q:
	U = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = b
	return
x:
	aa = *(*int32)(unsafe.Add(a, _consts[113]))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 25704416
	ae = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = ae - ab
	af = 25704452
	ag = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = ag - 1
	goto y
}
func Fn20978(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, P, Q, R, S, T, U, V, W, v float64
	var c, b, X, aV, j, w, g, d, aW, aX, aY, Y, Z, aa, C, D int32
	var ab, ac, ad, ae, E, k, af, aZ, a0, ag, ah, a1, ai, l, a2, a3 int32
	var n, x, h, e, a4, a5, a6, aj, ak, al, F, G, am, an, ao, ap int32
	var H, o, aq, a7, a8, ar, as, a9, at, p, au, ba, av, aw, ax, ay int32
	var I, az, y, bb, bc, bd, be, bf, aA, bg, z, aB, A, bh, bi, J int32
	var aC, bj, q, B, i, f, bk, bl, bm, aD, aE, aF, K, L, aG, aH int32
	var aI, aJ, N, r, aK, bn, bo, aL, aM, bp, aN, s, bq, br, aO, aP int32
	var bs, aQ, aR, bt, aS, O, aT, aU, bu, t int32
	u = float64(0)
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -12
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c + -16
	X = 1
	aV = m.G0
	j = aV - 16
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c + -32
	w = l0
	g = 8876702
	d = 0
i:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	aX = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[116]))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if Z == 48 {
		goto j
	}
	aa = Z - 49
	C = w
	D = aa
	ab = 0
k:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if uint32((ac-58)&255) < 246 {
		l = d
		goto a
	}
	ad = 1
	ae = ab*10 + ac - 48
	if D&255 != 0 {
		C = C + ad
		D = D - ad
		ab = ae
		goto k
	}
	E = w + aa&255 + 1
	k = ae
l:
	if k < base.I32_extend8_s(aW-48) {
		l = d
		goto a
	}
	if aY < k {
		l = d
		goto a
	}
	if Y == 0 {
		goto m
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if Y != a0 {
		l = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ag + ah
	a1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = k
	ai = 1
	w = E + ai
	g = g + ah
	d = d + ai
	goto i
b:
	m.G0 = b - -64
	return t
n:
	if l != 2 {
		t = X
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if a2 == 58 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	y = l0 + 5
	v = u
e:
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(bb)
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+42)) = uint8(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = be
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	aA = bf & -2
	*(*uint8)(unsafe.Add(a, uint32(l1)+44)) = uint8(aA)
	bg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*float64)(unsafe.Add(a, uint32(l1)+32)) = base.F64_add(v, base.F64_convert_i32_s(bg))
	z = y
p:
	aB = 1
	A = z + aB
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[109]))))
	if bi&aB != 0 {
		z = A
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(A-1))))
	switch J - 43 {
	case 0:
		goto q
	default:
	case 2:
		aC = -1
		goto f
	}
	if J&223 == 90 {
		aQ = aA
		aR = A
		goto g
	}
	t = base.B2i32(J != 0)
	goto b
a:
	goto n
j:
	E = w
	k = 0
	goto l
m:
	af = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = af + 4
	aZ = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = k
	l = d + 1
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -20
	a3 = m.G0
	n = a3 - 16
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c + -48
	x = l0 + 6
	h = 8876714
	e = 0
r:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a5<<1)+uint32(_consts[116]))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ak == 48 {
		goto s
	}
	al = ak - 49
	F = x
	G = al
	am = 0
t:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if uint32((an-58)&255) < 246 {
		p = e
		goto c
	}
	ao = 1
	ap = am*10 + an - 48
	if G&255 != 0 {
		F = F + ao
		G = G - ao
		am = ap
		goto t
	}
	H = x + al&255 + 1
	o = ap
u:
	if o < base.I32_extend8_s(a4-48) {
		p = e
		goto c
	}
	if a6 < o {
		p = e
		goto c
	}
	if aj == 0 {
		goto v
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aj != a8 {
		p = e
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)+12))
	as = 4
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ar + as
	a9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = o
	at = 1
	x = H + at
	h = h + as
	e = e + at
	goto r
w:
	if p != 1 {
		t = X
		goto b
	}
	au = l0 + 8
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ba != 46 {
		y = au
		v = u
		goto e
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if uint32((av-58)&255) < 246 {
		y = au
		v = u
		goto e
	}
	aw = av
	ax = l0 + 9
	P = u
	Q = float64(1)
x:
	R = float64(10)
	ay = 255
	S = base.F64_add(base.F64_add(base.F64_mul(P, R), base.F64_convert_i32_u(aw&ay)), float64(-48))
	T = base.F64_mul(Q, R)
	I = ax + 1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if 245 < uint32((az-58)&ay) {
		aw = az
		ax = I
		P = S
		Q = T
		goto x
	}
	U = float64(0.999)
	V = base.F64_div(S, T)
	if base.F64_gt(V, U) != 0 {
		goto y
	}
	W = V
z:
	y = I
	v = W
	goto e
c:
	goto w
s:
	H = x
	o = 0
	goto u
v:
	aq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aq + 4
	a7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = o
	p = e + 1
	goto c
y:
	W = U
	goto z
h:
	O = aS
A:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aU = 1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[109]))))
	if bu&aU != 0 {
		O = O + aU
		goto A
	}
	t = base.B2i32(aT != 0)
	goto b
g:
	bt = aQ&231 | 8
	*(*uint8)(unsafe.Add(a, uint32(l1)+44)) = uint8(bt)
	aS = aR
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -4
	bj = m.G0
	q = bj - 16
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b
	B = A
	i = 8876710
	f = 0
B:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	bl = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(bl<<1)+uint32(_consts[116]))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aE == 48 {
		goto C
	}
	aF = aE - 49
	K = B
	L = aF
	aG = 0
D:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if uint32((aH-58)&255) < 246 {
		s = f
		goto d
	}
	aI = 1
	aJ = aG*10 + aH - 48
	if L&255 != 0 {
		K = K + aI
		L = L - aI
		aG = aJ
		goto D
	}
	N = B + aF&255 + 1
	r = aJ
E:
	if r < base.I32_extend8_s(bk-48) {
		s = f
		goto d
	}
	if bm < r {
		s = f
		goto d
	}
	if aD == 0 {
		goto F
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aD != bo {
		s = f
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aM = 4
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aL + aM
	bp = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = r
	aN = 1
	B = N + aN
	i = i + aM
	f = f + aN
	goto B
q:
	aC = 1
	goto f
G:
	if s != 2 {
		t = 1
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	br = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aO = bq + br*60
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = aO * aC
	aP = z + 6
	if aO != 0 {
		aS = aP
		goto h
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	aQ = bs
	aR = aP
	goto g
d:
	goto G
C:
	N = B
	r = 0
	goto E
F:
	aK = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aK + 4
	bn = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = r
	s = f + 1
	goto d
}
func Fn20988(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, s, y, z, i int64
	var f, c, W, X, Y, Z, aa, ab, ac, k, A, B, ad, ae, af, ag int32
	var g, j, o, ah, ai, C, aj, ak, al, am, l, h, D, an, ao, t int32
	var E, u, F, ap, v, b, d, G, aq, ar, p, H, I, as, at, au int32
	var av, aw, ax, J, K, L, ay, az, aA, aB, n, w, q, aC, N, O int32
	var P, Q, aD, aE, aF, aG, R, aH, aI, aJ, x, S, T, U, V, aK int32
	var r, aL, aM, aN int32
	e = 0
	f = m.G0
	c = f + -64
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	Z = Fn20439(m, Y, f+-56)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z != 0 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k == 0 {
		goto d
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	B = 514
	if A&B != B {
		goto i
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	if ad != 1 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)+8))
	g = ae
m:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	if g == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	if o&2 == 0 {
		goto j
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j)+18)))
	if ah != 1 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)+12))
	l = ai
	h = g
f:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	D = Fn20440(m, f+-56, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if ao != 0 {
		goto g
	}
	if D <= 0 {
		goto g
	}
	t = D - 1
n:
	E = 1
	u = t + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(t+h+E))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[117]))))
	if ap != 0 {
		t = u
		goto n
	}
	if F == 0 {
		i = e
		goto e
	}
	v = h + u
	b = 0
c:
	d = v + b
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch G - 9 {
	case 0, 1, 2, 3, 4, 23:
		goto o
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto a
	case 38:
		goto p
	default:
	}
	switch G - 194 {
	case 0:
		goto q
	default:
	case 31:
		goto r
	case 32:
		goto s
	case 33:
		goto t
	case 45:
		goto u
	}
a:
	Q = b + u
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(Q+h))))
	if aD != 0 {
		goto g
	}
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+45)) = uint8(aE)
	if 0 < Q {
		i = e
		goto e
	}
g:
	Fn20442(m, f+-56)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if aG == 0 {
		goto v
	}
	Fn20442(m, f+-56)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	Fn20064(m, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
d:
	m.G0 = c - -64
	return
e:
	Fn20442(m, f+-56)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if aL&144 != 0 {
		goto w
	}
	aN = 4
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(aN)
	*(*int64)(unsafe.Add(a, uint32(r))) = i
	goto d
b:
	return
l:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = Fn20452(m, f+-56, 0, ab, 1)
	a = m.M
	i = base.I64_extend_i32_u(ac)
	goto e
i:
	if A&1 != 0 {
		goto d
	}
	af = Fn19937(m, k, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	g = af
	goto m
j:
	if o&16 != 0 {
		goto x
	}
	if o&1 != 0 {
		l = 0
		h = g
		goto f
	}
	ak = Fn20054(m, j, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = ak
	h = am
	goto f
x:
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if o&1024 == 0 {
		l = C
		h = g
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	l = aj + C
	h = g
	goto f
y:
	n = b + 2
z:
	w = v + n
	q = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if q != 226 {
		goto A
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	if aC != 128 {
		goto h
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(w+2))))
	if N&254 == 168 {
		goto B
	}
h:
	n = n + 1
	goto z
q:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if aB != 160 {
		goto a
	}
	b = b + 2
	goto c
r:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if az != 154 {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if aA != 128 {
		goto a
	}
	b = b + 3
	goto c
s:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	switch ax - 128 {
	case 0:
		goto C
	case 1:
		goto D
	default:
		goto a
	}
t:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if av != 128 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if aw != 128 {
		goto a
	}
	b = b + 3
	goto c
u:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if at != 187 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if au != 191 {
		goto a
	}
	b = b + 3
	goto c
p:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	switch aq - 42 {
	case 0:
		goto E
	default:
		goto a
	case 5:
		goto y
	}
o:
	b = b + 1
	goto c
E:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if ar == 0 {
		goto a
	}
	p = b + 4
F:
	H = v + p
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H-1))))
	if I != 47 {
		goto G
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(H-2))))
	if as == 42 {
		b = p
		goto c
	}
H:
	p = p + 1
	goto F
G:
	if I == 0 {
		goto a
	}
	goto H
D:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if ay != 159 {
		goto a
	}
	b = b + 3
	goto c
C:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if 0 <= base.I32_extend8_s(J) {
		goto a
	}
	K = J & 255
	if 139 <= uint32(K) {
		goto I
	}
J:
	b = b + 3
	goto c
I:
	L = K - 168
	if 7 < uint32(L) {
		goto a
	}
	if int32(1)<<(uint(L)%32)&131 == 0 {
		goto a
	}
	goto J
k:
	b = O + base.B2i32(P != 0)
	goto c
B:
	O = n + 2
	P = N
	goto k
A:
	if 13 < uint32(q) {
		goto h
	}
	if int32(1)<<(uint(q)%32)&9217 == 0 {
		goto h
	}
	O = n
	P = q
	goto k
K:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	x = aJ
	S = R
	s = e
L:
	T = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if T != 0 {
		goto M
	}
	z = s
N:
	i = z + 1
	goto e
v:
	R = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if R != 0 {
		goto K
	}
	i = 1
	goto e
M:
	U = 1
	y = s + base.I64_extend_i32_u(base.B2i32(-65 < T))
	V = S - U
	if V != 0 {
		x = x + U
		S = V
		s = y
		goto L
	}
	z = y
	goto N
w:
	Fn19987(m, r, i)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn21120(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, b, c, o, p, q, i, r, s, j, C, D, E, F, G, H int32
	var I, J, K, L, N, k, t, O, P, Q, R, S, T, U, V, W int32
	var X, d, l, n, u, Y, v, f, w, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, g, x, y, z, ak, h, A, al, am, an, ao, ap int32
	var e int64
	_, _, _, _, _, _ = G, I, S, U, ad, af
	B = m.G0
	b = B - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if c != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != 0 {
		goto d
	}
e:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = A
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+40))
	if am != 0 {
		goto f
	}
g:
	Fn21122(m, l0, 1, 9357320, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn21084(m, l0, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	m.G0 = b + 48
	return ap
b:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o - p
	if o <= p {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	goto c
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 0 < q {
		goto j
	}
k:
	O = *(*int32)(unsafe.Add(a, _consts[111]))
	if O != 0 {
		goto l
	}
m:
	W = *(*int32)(unsafe.Add(a, _consts[112]))
	m.T0[W].(func(*base.Module, int32))(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto i
j:
	i = c + 40
	r = q
	s = 0
n:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != 0 {
		goto o
	}
	k = r
p:
	t = s + 1
	if t < k {
		i = i + 12
		r = k
		s = t
		goto n
	}
	goto k
o:
	C = *(*int32)(unsafe.Add(a, _consts[111]))
	if C != 0 {
		goto q
	}
r:
	K = *(*int32)(unsafe.Add(a, _consts[112]))
	m.T0[K].(func(*base.Module, int32))(m, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k = N
	goto p
q:
	D = *(*int32)(unsafe.Add(a, _consts[113]))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 25704416
		H = *(*int32)(unsafe.Add(a, _consts[114]))
		*(*int32)(unsafe.Add(a, _consts[114])) = H - E
		I = 25704452
		J = *(*int32)(unsafe.Add(a, _consts[115]))
		*(*int32)(unsafe.Add(a, _consts[115])) = J - 1
		goto r
	}
a:
	return 0
l:
	P = *(*int32)(unsafe.Add(a, _consts[113]))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 25704416
	T = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = T - Q
	U = 25704452
	V = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = V - 1
	goto m
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < l {
		goto s
	}
	y = l
t:
	z = y << 2
	if z != 0 {
		goto u
	}
v:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	goto e
s:
	n = 0
	u = l
w:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	v = *(*int32)(unsafe.Add(a, uint32(Y+n<<2)))
	if v != 0 {
		goto x
	}
	g = u
y:
	x = n + 1
	if x < g {
		n = x
		u = g
		goto w
	}
	y = g
	goto t
x:
	f = v
z:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, _consts[111]))
	if Z != 0 {
		goto A
	}
B:
	ah = *(*int32)(unsafe.Add(a, _consts[112]))
	m.T0[ah].(func(*base.Module, int32))(m, f)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if w != 0 {
		f = w
		goto z
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = aj
	goto y
A:
	aa = *(*int32)(unsafe.Add(a, _consts[113]))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 25704416
	ae = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = ae - ab
	af = 25704452
	ag = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = ag - 1
	goto B
u:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	base.MemoryFill(m, ak, int32(0), z)
	goto v
f:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	goto g
}
func Fn21231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, f, ag, ah, ai, s, l, aj, n, ak, t, al, B, am, an, h int32
	var C, ao, ap, aq, D, E, F, ar, u, G, as, at, au, i, o, v int32
	var H, j, av, g, I, J, aw, K, w, L, N, O, b, c, x, P int32
	var Q, R, y, S, k, T, p, U, z, V, W, A, q, X, Y, Z int32
	var aa, ab, ac, ax, ad, d, ay, r, e int32
	var ae, az int64
	af = m.G0
	f = af - 16
	m.G0 = f
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+68))
	if ai == 2 {
		goto g
	}
	j = Fn21229(m, l0, l1, l2, f+4)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto f
	}
	if j != 0 {
		e = j
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g != 0 {
		goto h
	}
	J = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = J
	if I <= 0 {
		goto j
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aw == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	e = j
a:
	m.G0 = f + 16
	return e
g:
	s = 25
	if l1 < 0 {
		e = s
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if l == 0 {
		e = s
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aj <= l1 {
		e = s
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n != 0 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+20))
	h = *(*int32)(unsafe.Add(a, uint32(an+l1<<2)))
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if ao != 0 {
		goto c
	}
	ae = *(*int64)(unsafe.Add(a, uint32(C)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+8))
	az = *(*int64)(unsafe.Add(a, uint32(ap)+24))
	if ae != az {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aq <= 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if D != 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+36))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	ar = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i = F
	o = ar
d:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = v
	if i != 0 {
		goto n
	}
	H = v
o:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = H
	Fn21232(m, l0, l2, l3)
	a = m.M
	e = v
	goto a
l:
	if l1 != 0 {
		goto p
	}
	t = 0
q:
	al = *(*int32)(unsafe.Add(a, uint32(n)+16))
	B = t + al
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	am = *(*int32)(unsafe.Add(a, uint32(n+l1<<2)+24))
	i = B
	o = am - t
	goto d
p:
	ak = *(*int32)(unsafe.Add(a, uint32(n+l1<<2+20)))
	t = ak
	goto q
m:
	G = Fn21072(m, h+20, ae, D+24, l2, f+8)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto f
	}
	if G != 0 {
		e = G
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	i = at
	o = au
	goto d
c:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	i = u
	o = u
	goto d
f:
	return 0
n:
	H = o + i
	goto o
h:
	J = g + I
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	e = j
	goto a
k:
	K = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	w = K & 255
	if 0 <= K {
		goto r
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	N = L & 255
	if 0 <= L {
		goto s
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	if 0 <= O {
		goto t
	}
	b = g + 1
	c = f + 8
	x = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= x {
		goto u
	}
	P = 255
	Q = x & P
	R = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	y = R & P
	if 0 <= R {
		goto v
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	k = (S&127 | Q<<14) & 2080895
	if 0 <= S {
		goto w
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	p = (y<<14 | T&127) & 2080895
	if 0 <= T {
		goto x
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	z = U | k<<14
	V = base.I32_extend8_s(U)
	if 0 <= V {
		goto y
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	A = W&255 | p<<14
	q = p | k<<7
	if 0 <= W {
		goto z
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	Y = X&255 | z<<14
	if 0 <= X {
		goto A
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	ab = aa&255 | A<<14
	ac = Y & 2080895
	if 0 <= aa {
		goto B
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	ad = 15
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(ab<<8&532709120|(ax|ac<<(uint(ad)%32))) | base.I64_extend_i32_u(int32(uint32(V)>>3)&ad|q<<4)<<32
	d = 9
b:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ay & 2147483647
	r = d
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + r + 1
	e = j
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l3))) = w
	r = 1
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(l3))) = w<<7&16256 | N
	r = 2
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(l3))) = N<<7&16256 | w<<14&2080768 | O
	r = 3
	goto e
u:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(x) & 255
	d = 1
	goto b
v:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(Q<<7&16256 | y)
	d = 2
	goto b
w:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(k | y<<7&16256)
	d = 3
	goto b
x:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(p | k<<7)
	d = 4
	goto b
y:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(z|p<<7) | base.I64_extend_i32_u(int32(uint32(k)>>18))<<32
	d = 5
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(A|z<<7&266354560) | base.I64_extend_i32_u(int32(uint32(q)>>18))<<32
	d = 6
	goto b
A:
	Z = 7
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(Y&-266354561|A<<(uint(Z)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(q)>>11))<<32
	d = Z
	goto b
B:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(ab&-266354561|ac<<7) | base.I64_extend_i32_u(int32(uint32(q)>>4))<<32
	d = 8
	goto b
}
func Fn22016(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, b, z, c, A, d, B, e, C, f, D, g, E, h, F, i int32
	var G, j, H, k, I, l, J, n, K, o, L, p, N, q, O, r int32
	var P, s, Q, t, R, u, S, T, U, V, v, W, w, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, x int32
	y = *(*int32)(unsafe.Add(a, _consts[118]))
	b = m.T0[y].(func(*base.Module, int32, int32) int32)(m, 1, 40)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	x = 0
e:
	return x
a:
	return 0
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != 0 {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g != 0 {
		goto j
	}
k:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != 0 {
		goto l
	}
m:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto n
	}
o:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n != 0 {
		goto p
	}
q:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto r
	}
s:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if r != 0 {
		goto t
	}
u:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if t != 0 {
		goto v
	}
c:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+36)))
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	v = U&-2 | V&1
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(v)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	w = v&-5 | W&4
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(w)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	Y = w&253 | X&2
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(Y)
	return b
b:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = *(*int32)(unsafe.Add(a, _consts[120]))
	m.T0[aa].(func(*base.Module, int32))(m, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = *(*int32)(unsafe.Add(a, _consts[120]))
	m.T0[ad].(func(*base.Module, int32))(m, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn22182(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ai = *(*int32)(unsafe.Add(a, _consts[120]))
	m.T0[ai].(func(*base.Module, int32))(m, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = *(*int32)(unsafe.Add(a, _consts[120]))
	m.T0[al].(func(*base.Module, int32))(m, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ao = *(*int32)(unsafe.Add(a, _consts[120]))
	m.T0[ao].(func(*base.Module, int32))(m, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ar = *(*int32)(unsafe.Add(a, _consts[120]))
	m.T0[ar].(func(*base.Module, int32))(m, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	au = *(*int32)(unsafe.Add(a, _consts[120]))
	m.T0[au].(func(*base.Module, int32))(m, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ax = *(*int32)(unsafe.Add(a, _consts[120]))
	m.T0[ax].(func(*base.Module, int32))(m, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aA = *(*int32)(unsafe.Add(a, _consts[120]))
	m.T0[aA].(func(*base.Module, int32))(m, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, _consts[120]))
	m.T0[aC].(func(*base.Module, int32))(m, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	x = 0
	goto e
f:
	A = *(*int32)(unsafe.Add(a, _consts[119]))
	d = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d == 0 {
		goto b
	}
	goto g
h:
	C = *(*int32)(unsafe.Add(a, _consts[119]))
	f = m.T0[C].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		goto b
	}
	goto i
j:
	E = *(*int32)(unsafe.Add(a, _consts[119]))
	h = m.T0[E].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if h == 0 {
		goto b
	}
	goto k
l:
	G = *(*int32)(unsafe.Add(a, _consts[119]))
	j = m.T0[G].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if j == 0 {
		goto b
	}
	goto m
n:
	I = *(*int32)(unsafe.Add(a, _consts[119]))
	l = m.T0[I].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	if l == 0 {
		goto b
	}
	goto o
p:
	K = *(*int32)(unsafe.Add(a, _consts[119]))
	o = m.T0[K].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if o == 0 {
		goto b
	}
	goto q
r:
	N = *(*int32)(unsafe.Add(a, _consts[119]))
	q = m.T0[N].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if q == 0 {
		goto b
	}
	goto s
t:
	P = *(*int32)(unsafe.Add(a, _consts[119]))
	s = m.T0[P].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	if s == 0 {
		goto b
	}
	goto u
v:
	R = *(*int32)(unsafe.Add(a, _consts[119]))
	u = m.T0[R].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	if u == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn22328(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, U, b, e, V, t, W, u, X, v, Y, Z, aa, ab, w, x int32
	var l, n, y, f, z, o, ac, ad, ae, A, B, C, D, af, ag, ah int32
	var ai, aj, ak, al, am, d, g, h, i, j, E, F, G, H, I, J int32
	var K, L, k, p, an, ao, ap, aq, ar, as, at, au, av, N, q, O int32
	var P, aw, ax, Q, r, ay, R, az, S, s int32
	var T int64
	c = l1
	U = m.G0
	b = U + -64
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if e != 0 {
		goto i
	}
j:
	if c == 1229209940 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	d = aj
	g = ai
	h = ak
	i = al
	j = am
c:
	if 16384 < uint32(l2) {
		k = d
		goto d
	}
	E = l2 + 262
	F = 1
	G = F << (uint(d-F) % 32)
	if uint32(G) < uint32(E) {
		k = d
		goto d
	}
	H = G
	I = d
l:
	J = 1
	K = I - J
	L = int32(uint32(H) >> (uint(J) % 32))
	if uint32(E) <= uint32(L) {
		H = L
		I = K
		goto l
	}
	k = K
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if p&2 == 0 {
		q = p
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if an != i {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if ao != h {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if ap != k {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if aq != g {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if ar == j {
		q = p
		goto e
	}
a:
	as = Fn13345(m, l0+232)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as != 0 {
		goto m
	}
n:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	N = av & -3
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = N
	q = N
e:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+244)) = T
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = T
	O = l0 + 232
	if q&2 == 0 {
		goto o
	}
	Q = Fn13346(m, O)
	a = m.M
	if Q != 0 {
		r = Q
		goto f
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = c
	s = 0
g:
	m.G0 = b - -64
	return s
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 9031227
	s = -2
	goto g
i:
	V = 8250
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(V)
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(e)
	t = 8
	W = int32(uint32(e) >> (uint(t) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(W)
	u = 16
	X = int32(uint32(e) >> (uint(u) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(X)
	v = 24
	Y = int32(uint32(e) >> (uint(v) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(c)
	Z = int32(uint32(c) >> (uint(t) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(Z)
	aa = int32(uint32(c) >> (uint(u) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aa)
	ab = int32(uint32(c) >> (uint(v) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ab)
	w = 10
	if b == 0 {
		goto r
	}
	x = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if x == 0 {
		o = w
		goto h
	}
	l = 8700813
	n = w
	y = x
s:
	*(*uint8)(unsafe.Add(a, uint32(b+n))) = uint8(y)
	f = n + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if z == 0 {
		o = f
		goto h
	}
	if uint32(f) < 63 {
		l = l + 1
		n = f
		y = z
		goto s
	}
	o = f
h:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(b+o))) = uint8(ac)
r:
	Fn22234(m, l0, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if ae == 1229209940 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 0
	goto j
b:
	return 0
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if af&1 == 0 {
		ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+438)))
		d = B
		g = A
		h = C
		i = D
		j = base.B2i32(ah != 8)
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	d = B
	g = A
	h = C
	i = D
	j = ag
	goto c
m:
	Fn22234(m, l0, 9241154)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto n
f:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if ay == 0 {
		goto t
	}
u:
	s = r
	goto g
o:
	P = Fn13344(m, O, i, h, k, g, j)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if P != 0 {
		r = P
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = ax | 2
	goto p
t:
	R = r + 7
	if uint32(R) <= 9 {
		goto v
	}
	S = 8866910
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = S
	goto u
v:
	az = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[122])))
	S = az
	goto w
}
func Fn22460(m *base.Module, l0 int32) {
	a := m.M
	var y, z, b, f, g, A, B, h, C, D, E, i, F, G, c, j int32
	var k, H, I, l, J, K, L, n, N, O, P, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, o, ad, ae, af, ag, ah, ai, p int32
	var aj, ak, al, am, an, ao, ap, aq, ar, d, q, r, as, at, s, au int32
	var av, aw, t, ax, ay, e, u, v, az, aA, w, aB, aC, aD, x, aE int32
	var aF, aG int32
	_, _, _, _ = Q, T, W, Z
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < 0 {
		goto h
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + g
	A = 255
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = B - g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if h != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 24
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	m.T0[F].(func(*base.Module, int32))(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j + k
	H = 216
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = I - k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	if l != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 24
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	m.T0[N].(func(*base.Module, int32))(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if P != 0 {
		goto i
	}
j:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if S != 0 {
		goto k
	}
l:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if V != 0 {
		goto m
	}
n:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if Y != 0 {
		goto o
	}
p:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if ab != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if ac != 0 {
		goto q
	}
r:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if ae != 0 {
		goto s
	}
t:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if ag != 0 {
		goto u
	}
v:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if ai != 0 {
		goto w
	}
x:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if ak != 0 {
		goto y
	}
z:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if am != 0 {
		goto A
	}
B:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if ao != 0 {
		goto C
	}
e:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if aq == 0 {
		goto d
	}
	Fn22467(m, l0, 3, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q + r
	as = 255
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = at - r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
	if s != 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = m.T0[au].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = 24
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	m.T0[ax].(func(*base.Module, int32))(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = u + v
	az = 217
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = aA - v
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
	if w != 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = m.T0[aB].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = 24
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	m.T0[aE].(func(*base.Module, int32))(m, l0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
g:
	aG = m.G0
	m.G0 = aG + 32
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
i:
	Q = Fn22465(m, l0, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto j
k:
	T = Fn22465(m, l0, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto l
m:
	W = Fn22465(m, l0, 2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto n
o:
	Z = Fn22465(m, l0, 3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto p
q:
	o = 0
	Fn22467(m, l0, o, o)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto r
s:
	Fn22467(m, l0, 0, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto t
u:
	Fn22467(m, l0, 1, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto v
w:
	p = 1
	Fn22467(m, l0, p, p)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto x
y:
	Fn22467(m, l0, 2, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto z
A:
	Fn22467(m, l0, 2, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto B
C:
	Fn22467(m, l0, 3, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn22494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var w, ae, af, b, e, f, ag, x, ah, y, z, c, ai, aj, ak, al int32
	var am, g, A, h, B, C, i, j, D, E, F, k, G, l, H, n int32
	var an, ao, I, J, K, ap, o, L, aq, N, ar, as, at, au, av, aw int32
	var ax, O, P, Q, ay, R, p, d, q, S, r, az, T, U, s, V int32
	var W, t, X, u, aA, aB, Y, Z, aa, ab, aC, v, ac, ad int32
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l3) <= uint32(w) {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	e = b + 16
	f = w
e:
	ag = *(*int32)(unsafe.Add(a, uint32(l5)))
	if uint32(l6) <= uint32(ag) {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	y = ah - x
	z = l3 - f
	if uint32(y) < uint32(z) {
		goto f
	}
	c = z
g:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	m.T0[aj].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l1+f<<2, e, x, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = al + c
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = am + c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A - c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if c != A {
		goto c
	}
	if h <= g {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if 0 < B {
		goto h
	}
	N = h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
j:
	ar = *(*int32)(unsafe.Add(a, uint32(l5)))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	m.T0[at].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, e, 0, l4, ar)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = av + 1
k:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aw != 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l5)))
	if uint32(l6) <= uint32(ax) {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if 0 < O {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l5))) = l6
	return
a:
	return
f:
	c = y
	goto g
b:
	return
c:
	if g != h {
		goto k
	}
	goto j
h:
	C = B
	i = 0
n:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if j < D {
		goto o
	}
	o = C
p:
	L = i + 1
	if L < o {
		C = o
		i = L
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	N = aq
	goto i
o:
	E = *(*int32)(unsafe.Add(a, uint32(e+i<<2)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = j
q:
	G = 2
	l = E + (j-1)<<(uint(G)%32)
	H = 1
	n = E + k<<(uint(G)%32)
r:
	if F != 0 {
		goto s
	}
t:
	I = 4
	J = H - 1
	if J != 0 {
		l = l + I
		H = J
		n = n + I
		goto r
	}
	K = k + 1
	if D != K {
		k = K
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	o = ap
	goto p
s:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	base.MemoryCopy(m, an, ao, F)
	goto t
d:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(ad) < uint32(l3) {
		f = ad
		goto e
	}
	goto a
l:
	P = 0
	if af != 0 {
		goto u
	}
	Q = 3
v:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	R = O
	p = P
	d = ay
w:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l5)))
	r = q * S
	if r < l6*q {
		goto x
	}
	v = R
y:
	ac = p + 1
	if ac < v {
		R = v
		p = ac
		d = d + 84
		goto w
	}
	goto m
u:
	Q = P
	goto v
x:
	az = *(*int32)(unsafe.Add(a, uint32(d)+28))
	T = az << (uint(Q) % 32)
	U = *(*int32)(unsafe.Add(a, uint32(l4+p<<2)))
	s = r
	V = q * (l6 - S)
z:
	W = 2
	t = U + (r-1)<<(uint(W)%32)
	X = 1
	u = U + s<<(uint(W)%32)
A:
	if T != 0 {
		goto B
	}
C:
	Y = 4
	Z = X - 1
	if Z != 0 {
		t = t + Y
		X = Z
		u = u + Y
		goto A
	}
	aa = 1
	ab = V - aa
	if ab != 0 {
		s = s + aa
		V = ab
		goto z
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	v = aC
	goto y
B:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	base.MemoryCopy(m, aA, aB, T)
	goto C
}
func Fn22496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var w, ag, ah, b, e, f, ai, x, aj, y, z, c, ak, al, am, an int32
	var ao, g, A, h, B, C, i, j, D, E, ap, k, F, G, H, I int32
	var l, n, aq, ar, J, K, L, as, o, N, at, O, au, av, aw, ax int32
	var ay, az, aA, P, Q, R, aB, S, p, d, q, T, r, aC, U, s int32
	var V, W, X, Y, Z, t, u, aD, aE, aa, ab, ac, ad, aF, v, ae int32
	var af int32
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l3) <= uint32(w) {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	e = b + 16
	f = w
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l5)))
	if uint32(l6) <= uint32(ai) {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	y = aj - x
	z = l3 - f
	if uint32(y) < uint32(z) {
		goto f
	}
	c = z
g:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	m.T0[al].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l1+f<<2, e, x, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = an + c
	ao = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = ao + c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A - c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if c != A {
		goto c
	}
	if h <= g {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if 0 < B {
		goto h
	}
	O = h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
j:
	au = *(*int32)(unsafe.Add(a, uint32(l5)))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+8))
	m.T0[aw].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, e, 0, l4, au)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = ay + 1
k:
	az = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if az != 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l5)))
	if uint32(l6) <= uint32(aA) {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if 0 < P {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l5))) = l6
	return
a:
	return
f:
	c = y
	goto g
b:
	return
c:
	if g != h {
		goto k
	}
	goto j
h:
	C = B
	i = 0
n:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if j < D {
		goto o
	}
	o = C
p:
	N = i + 1
	if N < o {
		C = o
		i = N
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	O = at
	goto i
o:
	E = *(*int32)(unsafe.Add(a, uint32(e+i<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = j
q:
	F = 1
	G = ap << (uint(F) % 32)
	H = 2
	I = F
	l = E + k<<(uint(H)%32)
	n = E + (j-1)<<(uint(H)%32)
r:
	if G != 0 {
		goto s
	}
t:
	J = 4
	K = I - 1
	if K != 0 {
		I = K
		l = l + J
		n = n + J
		goto r
	}
	L = k + 1
	if D != L {
		k = L
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	o = as
	goto p
s:
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	base.MemoryCopy(m, aq, ar, G)
	goto t
d:
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(af) < uint32(l3) {
		f = af
		goto e
	}
	goto a
l:
	Q = 0
	if ah != 0 {
		goto u
	}
	R = 3
v:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	S = P
	p = Q
	d = aB
w:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l5)))
	r = q * T
	if r < l6*q {
		goto x
	}
	v = S
y:
	ae = p + 1
	if ae < v {
		S = v
		p = ae
		d = d + 84
		goto w
	}
	goto m
u:
	R = Q
	goto v
x:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	U = *(*int32)(unsafe.Add(a, uint32(l4+p<<2)))
	s = r
	V = q * (l6 - T)
z:
	W = 1
	X = aC << (uint(R) % 32) << (uint(W) % 32)
	Y = 2
	Z = W
	t = U + s<<(uint(Y)%32)
	u = U + (r-1)<<(uint(Y)%32)
A:
	if X != 0 {
		goto B
	}
C:
	aa = 4
	ab = Z - 1
	if ab != 0 {
		Z = ab
		t = t + aa
		u = u + aa
		goto A
	}
	ac = 1
	ad = V - ac
	if ad != 0 {
		s = s + ac
		V = ad
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	v = aF
	goto y
B:
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	base.MemoryCopy(m, aD, aE, X)
	goto C
}
func Fn22498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var w, ag, ah, b, e, f, ai, x, aj, y, z, c, ak, al, am, an int32
	var ao, g, A, h, B, C, i, j, D, E, ap, k, F, G, H, I int32
	var l, n, aq, ar, J, K, L, as, o, N, at, O, au, av, aw, ax int32
	var ay, az, aA, P, Q, R, aB, S, p, d, q, T, r, aC, U, s int32
	var V, W, X, Y, Z, t, u, aD, aE, aa, ab, ac, ad, aF, v, ae int32
	var af int32
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l3) <= uint32(w) {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	e = b + 16
	f = w
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l5)))
	if uint32(l6) <= uint32(ai) {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	y = aj - x
	z = l3 - f
	if uint32(y) < uint32(z) {
		goto f
	}
	c = z
g:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	m.T0[al].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l1+f<<2, e, x, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = an + c
	ao = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = ao + c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A - c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if c != A {
		goto c
	}
	if h <= g {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if 0 < B {
		goto h
	}
	O = h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
j:
	au = *(*int32)(unsafe.Add(a, uint32(l5)))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	m.T0[aw].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, e, 0, l4, au)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = ay + 1
k:
	az = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if az != 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l5)))
	if uint32(l6) <= uint32(aA) {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if 0 < P {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l5))) = l6
	return
a:
	return
f:
	c = y
	goto g
b:
	return
c:
	if g != h {
		goto k
	}
	goto j
h:
	C = B
	i = 0
n:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if j < D {
		goto o
	}
	o = C
p:
	N = i + 1
	if N < o {
		C = o
		i = N
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	O = at
	goto i
o:
	E = *(*int32)(unsafe.Add(a, uint32(e+i<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = j
q:
	F = 1
	G = ap << (uint(F) % 32)
	H = 2
	I = F
	l = E + k<<(uint(H)%32)
	n = E + (j-1)<<(uint(H)%32)
r:
	if G != 0 {
		goto s
	}
t:
	J = 4
	K = I - 1
	if K != 0 {
		I = K
		l = l + J
		n = n + J
		goto r
	}
	L = k + 1
	if D != L {
		k = L
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	o = as
	goto p
s:
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	base.MemoryCopy(m, aq, ar, G)
	goto t
d:
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(af) < uint32(l3) {
		f = af
		goto e
	}
	goto a
l:
	Q = 0
	if ah != 0 {
		goto u
	}
	R = 3
v:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	S = P
	p = Q
	d = aB
w:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l5)))
	r = q * T
	if r < l6*q {
		goto x
	}
	v = S
y:
	ae = p + 1
	if ae < v {
		S = v
		p = ae
		d = d + 84
		goto w
	}
	goto m
u:
	R = Q
	goto v
x:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	U = *(*int32)(unsafe.Add(a, uint32(l4+p<<2)))
	s = r
	V = q * (l6 - T)
z:
	W = 1
	X = aC << (uint(R) % 32) << (uint(W) % 32)
	Y = 2
	Z = W
	t = U + s<<(uint(Y)%32)
	u = U + (r-1)<<(uint(Y)%32)
A:
	if X != 0 {
		goto B
	}
C:
	aa = 4
	ab = Z - 1
	if ab != 0 {
		Z = ab
		t = t + aa
		u = u + aa
		goto A
	}
	ac = 1
	ad = V - ac
	if ad != 0 {
		s = s + ac
		V = ad
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	v = aF
	goto y
B:
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	base.MemoryCopy(m, aD, aE, X)
	goto C
}
func Fn22504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, W, X, Y, u, h, i, d, b, v, e, w, x, j, Z, y int32
	var aa, ab, z, ac, ad, A, ae, af, B, ag, o, C, p, D, ah, E int32
	var ai, F, aj, G, q, r, H, I, J, K, L, f, g, k, N, l int32
	var ak, al, am, an, c, ao, O, ap, aq, ar, as, at, P, Q, R, S int32
	var T, s, t, U, au, av, aw, ax, ay, V, az int32
	n = 0
	W = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if Y != 0 {
		goto c
	}
	u = 3
d:
	h = W << (uint(u) % 32)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if i <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = h<<1 - d
	if b <= 0 {
		goto a
	}
	v = i & 3
	if 4 <= uint32(i) {
		goto e
	}
	C = n
f:
	p = l2 + C<<2
	D = v
g:
	if b != 0 {
		goto h
	}
i:
	F = D - 1
	if F != 0 {
		p = p + 4
		D = F
		goto g
	}
a:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aj <= 0 {
		goto b
	}
	if h == 0 {
		goto b
	}
	G = 0
	q = G
	r = G
j:
	H = 2
	I = l2 + q<<(uint(H)%32)
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	K = *(*int32)(unsafe.Add(a, uint32(I)))
	L = *(*int32)(unsafe.Add(a, uint32(l3+r<<(uint(H)%32))))
	if h != 1 {
		goto k
	}
	s = J
	t = K
	U = L
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	ay = int32(uint32(au+(av+(aw+ax))+1) >> 2)
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(ay)
m:
	V = r + 1
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if V < az {
		q = q + 2
		r = V
		goto j
	}
b:
	return
c:
	u = n
	goto d
e:
	e = l2
	w = n
n:
	x = 0
	j = base.B2i32(b == x)
	if j == x {
		goto o
	}
p:
	if j == 0 {
		goto q
	}
r:
	if j == 0 {
		goto s
	}
t:
	if j == 0 {
		goto u
	}
v:
	o = w + 4
	if i&2147483644 != o {
		e = e + 16
		w = o
		goto n
	}
	if v == 0 {
		goto a
	}
	C = o
	goto f
o:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	y = Z + d
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(y-1))))
	base.MemoryFill(m, y, aa, b)
	goto p
q:
	ab = *(*int32)(unsafe.Add(a, uint32(e+4)))
	z = ab + d
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(z-1))))
	base.MemoryFill(m, z, ac, b)
	goto r
s:
	ad = *(*int32)(unsafe.Add(a, uint32(e+8)))
	A = ad + d
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(A-1))))
	base.MemoryFill(m, A, ae, b)
	goto t
u:
	af = *(*int32)(unsafe.Add(a, uint32(e+12)))
	B = af + d
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(B-1))))
	base.MemoryFill(m, B, ag, b)
	goto v
h:
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	E = ah + d
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(E-1))))
	base.MemoryFill(m, E, ai, b)
	goto i
k:
	f = J
	g = K
	k = L
	N = h & -2
w:
	l = 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f+l))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g+l))))
	c = 2
	ao = int32(uint32(ak+(al+(am+an))+l) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ao)
	O = 3
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f+O))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f+c))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g+c))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(g+O))))
	at = int32(uint32(ap+(aq+(ar+as))+c) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, uint32(k+l))) = uint8(at)
	P = k + c
	Q = 4
	R = f + Q
	S = g + Q
	T = N - c
	if T != 0 {
		f = R
		g = S
		k = P
		N = T
		goto w
	}
	if h&1 == 0 {
		goto m
	}
	s = R
	t = S
	U = P
	goto l
}
func Fn22510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, ad, ae, af, v, g, w, x, i, j, y, z, k, A, ag, l int32
	var c, n, B, C, D, E, F, G, H, I, b, J, o, K, L, N int32
	var O, p, q, P, Q, R, S, T, e, f, h, U, d, ah, ai, aj int32
	var ak, al, V, am, r, an, ao, ap, aq, W, X, Y, Z, aa, s, t int32
	var ab, ar, as, at, au, av, ac int32
	u = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if af != 0 {
		goto c
	}
	v = 3
d:
	g = ad << (uint(v) % 32)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if w <= 0 {
		goto a
	}
	x = g << 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = x - i
	if j <= 0 {
		goto a
	}
	y = j & 7
	z = i - x
	k = u
e:
	A = 2
	ag = *(*int32)(unsafe.Add(a, uint32(l2+k<<(uint(A)%32))))
	l = ag + i<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l-A))))
	if y != 0 {
		goto f
	}
	H = l
	I = j
g:
	if base.B2i32(4294967288 < uint32(z)) == 0 {
		goto h
	}
i:
	L = k + 1
	if L != w {
		k = L
		goto e
	}
a:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if N <= 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	O = 0
	p = O
	q = O
j:
	P = 2
	Q = l2 + p<<(uint(P)%32)
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	S = *(*int32)(unsafe.Add(a, uint32(Q)))
	T = *(*int32)(unsafe.Add(a, uint32(l3+q<<(uint(P)%32))))
	if g != 1 {
		goto k
	}
	s = R
	t = S
	ab = T
l:
	ar = int32(*(*int16)(unsafe.Add(a, uint32(s)+2)))
	as = int32(*(*int16)(unsafe.Add(a, uint32(s))))
	at = int32(*(*int16)(unsafe.Add(a, uint32(t))))
	au = int32(*(*int16)(unsafe.Add(a, uint32(t)+2)))
	av = int32(uint32(ar+(as+(at+au))+1) >> 2)
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(av)
m:
	ac = q + 1
	if ac != N {
		p = p + 2
		q = ac
		goto j
	}
b:
	return
c:
	v = u
	goto d
f:
	n = l
	B = z
	C = y
n:
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(c)
	D = 1
	E = B + D
	F = n + 2
	G = C - D
	if G != 0 {
		n = F
		B = E
		C = G
		goto n
	}
	H = F
	I = 0 - E
	goto g
h:
	b = H
	J = I + 8
o:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(c)
	o = 8
	*(*uint16)(unsafe.Add(a, uint32(b+o))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+4))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+2))) = uint16(c)
	K = J - o
	if o < K {
		b = b + 16
		J = K
		goto o
	}
	goto i
k:
	e = R
	f = S
	h = T
	U = g & -2
p:
	d = 2
	ah = int32(*(*int16)(unsafe.Add(a, uint32(e+d))))
	ai = int32(*(*int16)(unsafe.Add(a, uint32(e))))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(f))))
	ak = int32(*(*int16)(unsafe.Add(a, uint32(f+d))))
	al = int32(uint32(ah+(ai+(aj+ak))+1) >> (uint(d) % 32))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(al)
	V = 6
	am = int32(*(*int16)(unsafe.Add(a, uint32(e+V))))
	r = 4
	an = int32(*(*int16)(unsafe.Add(a, uint32(e+r))))
	ao = int32(*(*int16)(unsafe.Add(a, uint32(f+r))))
	ap = int32(*(*int16)(unsafe.Add(a, uint32(f+V))))
	aq = int32(uint32(am+(an+(ao+ap))+d) >> (uint(d) % 32))
	*(*uint16)(unsafe.Add(a, uint32(h+d))) = uint16(aq)
	W = h + r
	X = 8
	Y = e + X
	Z = f + X
	aa = U - d
	if aa != 0 {
		e = Y
		f = Z
		h = W
		U = aa
		goto p
	}
	if g&1 == 0 {
		goto m
	}
	s = Y
	t = Z
	ab = W
	goto l
}
func Fn22515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, ad, ae, af, v, g, w, x, i, j, y, z, k, A, ag, l int32
	var c, n, B, C, D, E, F, G, H, I, b, J, o, K, L, N int32
	var O, p, q, P, Q, R, S, T, e, f, h, U, d, ah, ai, aj int32
	var ak, al, V, am, r, an, ao, ap, aq, W, X, Y, Z, aa, s, t int32
	var ab, ar, as, at, au, av, ac int32
	u = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if af != 0 {
		goto c
	}
	v = 3
d:
	g = ad << (uint(v) % 32)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if w <= 0 {
		goto a
	}
	x = g << 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = x - i
	if j <= 0 {
		goto a
	}
	y = j & 7
	z = i - x
	k = u
e:
	A = 2
	ag = *(*int32)(unsafe.Add(a, uint32(l2+k<<(uint(A)%32))))
	l = ag + i<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l-A))))
	if y != 0 {
		goto f
	}
	H = l
	I = j
g:
	if base.B2i32(4294967288 < uint32(z)) == 0 {
		goto h
	}
i:
	L = k + 1
	if L != w {
		k = L
		goto e
	}
a:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if N <= 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	O = 0
	p = O
	q = O
j:
	P = 2
	Q = l2 + p<<(uint(P)%32)
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	S = *(*int32)(unsafe.Add(a, uint32(Q)))
	T = *(*int32)(unsafe.Add(a, uint32(l3+q<<(uint(P)%32))))
	if g != 1 {
		goto k
	}
	s = R
	t = S
	ab = T
l:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(t)+2)))
	av = int32(uint32(ar+(as+(at+au))+1) >> 2)
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(av)
m:
	ac = q + 1
	if ac != N {
		p = p + 2
		q = ac
		goto j
	}
b:
	return
c:
	v = u
	goto d
f:
	n = l
	B = z
	C = y
n:
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(c)
	D = 1
	E = B + D
	F = n + 2
	G = C - D
	if G != 0 {
		n = F
		B = E
		C = G
		goto n
	}
	H = F
	I = 0 - E
	goto g
h:
	b = H
	J = I + 8
o:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(c)
	o = 8
	*(*uint16)(unsafe.Add(a, uint32(b+o))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+4))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+2))) = uint16(c)
	K = J - o
	if o < K {
		b = b + 16
		J = K
		goto o
	}
	goto i
k:
	e = R
	f = S
	h = T
	U = g & -2
p:
	d = 2
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(e+d))))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(f+d))))
	al = int32(uint32(ah+(ai+(aj+ak))+1) >> (uint(d) % 32))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(al)
	V = 6
	am = int32(*(*uint16)(unsafe.Add(a, uint32(e+V))))
	r = 4
	an = int32(*(*uint16)(unsafe.Add(a, uint32(e+r))))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(f+r))))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(f+V))))
	aq = int32(uint32(am+(an+(ao+ap))+d) >> (uint(d) % 32))
	*(*uint16)(unsafe.Add(a, uint32(h+d))) = uint16(aq)
	W = h + r
	X = 8
	Y = e + X
	Z = f + X
	aa = U - d
	if aa != 0 {
		e = Y
		f = Z
		h = W
		U = aa
		goto p
	}
	if g&1 == 0 {
		goto m
	}
	s = Y
	t = Z
	ab = W
	goto l
}
func Fn22803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, l, f, w, x, y, b, c, z, A, i, Y, Z, aa, ab, n int32
	var B, o, C, ac, D, ad, E, F, p, G, ae, af, j, q, H, g int32
	var d, e, I, J, ag, ah, k, ai, K, aj, r, ak, al, am, an, ao int32
	var ap, aq, ar, s, L, t, N, O, P, u, v, Q, R, as, at, S int32
	var au, T, U, V, W, X int32
	h = 0
	if l3 <= h {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if l == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if f <= 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	E = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	F = f & 3
	p = h
c:
	G = p << 2
	ae = *(*int32)(unsafe.Add(a, uint32(l2+G)))
	af = *(*int32)(unsafe.Add(a, uint32(G+l1)))
	j = af
	q = ae
	H = l
d:
	g = 0
	if base.B2i32(uint32(f) < 4) == g {
		goto e
	}
	N = j
	O = g
	P = g
f:
	u = N
	v = E + O<<2
	Q = F
	R = P
g:
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	at = int32(*(*int16)(unsafe.Add(a, uint32(u))))
	S = 1
	au = int32(*(*uint16)(unsafe.Add(a, uint32(as+at<<(uint(S)%32)))))
	T = R + au
	U = Q - S
	if U != 0 {
		u = u + 2
		v = v + 4
		Q = U
		R = T
		goto g
	}
	V = T
h:
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(V)
	W = H - 1
	if W != 0 {
		j = j + f<<1
		q = q + 2
		H = W
		goto d
	}
	X = p + 1
	if X != l3 {
		p = X
		goto c
	}
a:
	return
b:
	w = 3
	x = l3 & w
	y = 1
	b = l << (uint(y) % 32)
	if uint32(w) <= uint32(l3-y) {
		goto i
	}
	B = h
j:
	o = l2 + B<<2
	C = x
k:
	if b != 0 {
		goto l
	}
m:
	D = C - 1
	if D != 0 {
		o = o + 4
		C = D
		goto k
	}
	goto a
i:
	c = l2
	z = h
n:
	A = 0
	i = base.B2i32(b == A)
	if i == A {
		goto o
	}
p:
	if i == 0 {
		goto q
	}
r:
	if i == 0 {
		goto s
	}
t:
	if i == 0 {
		goto u
	}
v:
	n = z + 4
	if l3&2147483644 != n {
		c = c + 16
		z = n
		goto n
	}
	if x == 0 {
		goto a
	}
	B = n
	goto j
o:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryFill(m, Y, int32(0), b)
	goto p
q:
	Z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	base.MemoryFill(m, Z, int32(0), b)
	goto r
s:
	aa = *(*int32)(unsafe.Add(a, uint32(c+8)))
	base.MemoryFill(m, aa, int32(0), b)
	goto t
u:
	ab = *(*int32)(unsafe.Add(a, uint32(c+12)))
	base.MemoryFill(m, ab, int32(0), b)
	goto v
l:
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	base.MemoryFill(m, ac, int32(0), b)
	goto m
e:
	d = j
	e = E
	I = g
	J = g
w:
	ag = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ah = int32(*(*int16)(unsafe.Add(a, uint32(d+6))))
	k = 1
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ag+ah<<(uint(k)%32)))))
	K = 8
	aj = *(*int32)(unsafe.Add(a, uint32(e+K)))
	r = 4
	ak = int32(*(*int16)(unsafe.Add(a, uint32(d+r))))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(aj+ak<<(uint(k)%32)))))
	am = *(*int32)(unsafe.Add(a, uint32(e+r)))
	an = int32(*(*int16)(unsafe.Add(a, uint32(d+2))))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(am+an<<(uint(k)%32)))))
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(ap+aq<<(uint(k)%32)))))
	s = ai + (al + (ao + (J + ar)))
	L = d + K
	t = I + r
	if f&2147483644 != t {
		d = L
		e = e + 16
		I = t
		J = s
		goto w
	}
	if F == 0 {
		V = s
		goto h
	}
	N = L
	O = t
	P = s
	goto f
}
func Fn22805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, d, c, b, h, l, u, V, W, v, w, n, x, X, Y, y int32
	var z, A, o, B, C, Z, D, aa, E, F, i, p, G, ab, q, r int32
	var e, j, k, H, ac, f, ad, g, ae, af, ag, I, ah, J, ai, aj int32
	var ak, al, K, L, N, O, s, P, Q, am, an, R, ao, ap, aq, S int32
	var T, U int32
	t = 0
	if l3 <= t {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c = d << 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if h <= 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	A = 1
	o = t
d:
	B = o << 2
	C = l2 + B
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if c != 0 {
		goto e
	}
f:
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	F = *(*int32)(unsafe.Add(a, uint32(B+l1)))
	i = 0
	p = F
g:
	G = i << 2
	ab = *(*int32)(unsafe.Add(a, uint32(b+56+G)))
	q = ab + E<<6
	r = *(*int32)(unsafe.Add(a, uint32(G+aa)))
	if d == 1 {
		goto h
	}
	e = D
	j = p
	k = 0
	H = d & -2
i:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	f = 2
	ad = *(*int32)(unsafe.Add(a, uint32(q+k<<(uint(f)%32))))
	g = 1
	ae = int32(*(*int16)(unsafe.Add(a, uint32(j))))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(r+ad<<(uint(g)%32)+ae<<(uint(g)%32)))))
	ag = ac + af
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ag)
	I = e + f
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	J = 15
	ai = *(*int32)(unsafe.Add(a, uint32(q+(k+g)&J<<(uint(f)%32))))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(j+h<<(uint(A)%32)))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(r+ai<<(uint(g)%32)+aj<<(uint(g)%32)))))
	al = ah + ak
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(al)
	K = e + 4
	L = j + h<<2
	N = (k + f) & J
	O = H - f
	if O != 0 {
		e = K
		j = L
		k = N
		H = O
		goto i
	}
	if d&A == 0 {
		goto j
	}
	s = K
	P = L
	Q = N
k:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	an = *(*int32)(unsafe.Add(a, uint32(q+Q<<2)))
	R = 1
	ao = int32(*(*int16)(unsafe.Add(a, uint32(P))))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(r+an<<(uint(R)%32)+ao<<(uint(R)%32)))))
	aq = am + ap
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(aq)
j:
	S = i + 1
	if S != h {
		i = S
		p = p + 2
		goto g
	}
	T = 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = (E + T) & 15
	U = o + T
	if U != l3 {
		o = U
		goto d
	}
a:
	return
b:
	l = l2
	u = l3
l:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if c != 0 {
		goto m
	}
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+52))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = (W + v) & 15
	w = u - v
	if w != 0 {
		l = l + 4
		u = w
		goto l
	}
	goto a
m:
	base.MemoryFill(m, V, int32(0), c)
	goto n
c:
	n = l2
	x = l3
o:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if c != 0 {
		goto p
	}
q:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	y = 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = (Y + y) & 15
	z = x - y
	if z != 0 {
		n = n + 4
		x = z
		goto o
	}
	goto a
p:
	base.MemoryFill(m, X, int32(0), c)
	goto q
e:
	base.MemoryFill(m, Z, int32(0), c)
	goto f
h:
	s = D
	P = F + i<<1
	Q = 0
	goto k
}
func Fn22831(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, S, r, T, U, V, W, s, X, h, i, t, Y, j, Z, k int32
	var u, aa, c, ab, e, ac, ad, ae, v, w, af, f, ag, ah, x, y int32
	var z, A, B, ai, C, l, n, aj, ak, D, E, F, o, G, al, p int32
	var H, I, J, d, g, K, am, L, an, N, ao, ap, O, P, q, aq int32
	var Q, R, ar int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if S != 0 {
		goto d
	}
e:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if 0 < X {
		goto f
	}
g:
	return 1
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r != 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn22836(m, l0, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = (V + 1) & 7
	W = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	s = W
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s - 1
	goto e
h:
	s = r
	goto i
a:
	return 0
f:
	h = 0
j:
	i = 2
	t = h << (uint(i) % 32)
	Y = *(*int32)(unsafe.Add(a, uint32(l0+276+t)))
	j = Y << (uint(i) % 32)
	Z = *(*int32)(unsafe.Add(a, uint32(l0+248+j)))
	k = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	u = b + 84 + k<<(uint(i)%32)
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	c = j + (b + 60)
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	e = aa + ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1+t)))
	ad = int32(*(*int16)(unsafe.Add(a, uint32(ac))))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	v = ad >> (uint(ae) % 32)
	w = j + (b + 44)
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	f = v - af
	if f == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	Fn22837(m, l0, e, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	x = 0
	if x < f {
		goto l
	}
	y = 0 - f
	z = 3
	A = 1
	B = 8
m:
	Fn22837(m, l0, e+1, A)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	C = e + z
	l = y - 1
	if l == 0 {
		d = x
		g = C
		goto b
	}
	n = 1
	Fn22837(m, l0, C, n)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	D = ak + 20
	E = int32(uint32(l) >> 1)
	if E == 0 {
		d = n
		g = D
		goto b
	}
	F = n
	o = D
	G = E
n:
	Fn22837(m, l0, o, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	p = 1
	H = o + p
	I = F << (uint(p) % 32)
	J = int32(uint32(G) >> (uint(p) % 32))
	if J != 0 {
		F = I
		o = H
		G = J
		goto n
	}
	d = I
	g = H
b:
	K = 0
	Fn22837(m, l0, g, K)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	L = 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(k+(l0+120)))))
	if L<<(uint(an)%32)>>(uint(L)%32) <= d {
		goto o
	}
	O = K
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = O
q:
	P = d >> 1
	if P == 0 {
		goto c
	}
	q = P
r:
	Fn22837(m, l0, g+14, base.B2i32(q&l != 0))
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Q = q >> 1
	if Q != 0 {
		q = Q
		goto r
	}
c:
	R = h + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if R < ar {
		h = R
		goto j
	}
	goto g
k:
	Fn22837(m, l0, e, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto c
l:
	y = f
	z = 2
	A = 0
	B = 4
	goto m
o:
	N = 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(k+(l0+136)))))
	if d <= N<<(uint(ao)%32)>>(uint(N)%32) {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	O = ap + 8
	goto p
}
func Fn22844(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, s, L, N, l, n, t, O, d, P, Q, R, S, u, T, U int32
	var V, v, w, x, e, W, X, Y, Z, y, aa, ab, ac, z, A, o int32
	var p, ad, i, B, C, D, ae, q, f, af, r, E, F, c, j, k int32
	var g, G, H, I, J, ag, ah, K, ai, aj, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 32768 <= s {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = N
h:
	n = l - 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if 0 < l {
		goto i
	}
	t = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if O == t {
		goto j
	}
	i = n
	B = t
k:
	C = 8
	D = i + C
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	ae = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae<<(uint(C)%32) | B
	if -9 < i {
		f = D
		goto c
	}
	q = i + 9
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if q != 0 {
		f = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32768
	f = 0
c:
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r = af << 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if r < 32768 {
		l = f
		goto h
	}
	E = f
	F = r
l:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	j = *(*int32)(unsafe.Add(a, uint32(c&127<<2)+uint32(_consts[123])))
	k = j >> 16
	g = F - k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	G = int32(uint32(j) >> 8)
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = g << (uint(E) % 32)
	if I <= H {
		goto m
	}
	if 32767 < uint32(g) {
		h = c
		goto a
	}
	K = c & 128
	if g < k {
		goto n
	}
	aj = K ^ G
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(aj)
	h = c
a:
	return int32(uint32(h) >> 7)
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	E = L
	F = s
	goto l
i:
	f = n
	goto c
j:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if P != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = 24
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	m.T0[T].(func(*base.Module, int32))(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
d:
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = V - v
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w + v
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if x != 255 {
		p = x
		goto e
	}
o:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if W != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = 24
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	m.T0[aa].(func(*base.Module, int32))(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
f:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ac - z
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A + z
	o = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if o == 255 {
		goto o
	}
	if o != 0 {
		goto p
	}
	p = 255
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = ad
	B = p
	goto k
b:
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = o
	p = 0
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H - I
	J = c & 128
	if !(g < k) {
		ah = J ^ j
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ah)
		h = c ^ 128
		goto a
	}
	ag = J ^ G
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ag)
	h = c
	goto a
n:
	ai = K ^ j
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ai)
	h = c ^ 128
	goto a
}
func Fn23124(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, k, h, y, s, z, c, A, t, B, C, D, p, l, E, n int32
	var F, u, i, G, H, I, J, f, d, e, g, b, K, v, o, L int32
	var N, O, P, Q, R, S, q, T, U, V, w, W, X, Y, Z int32
	var j, r int64
	_, _, _ = C, I, R
	x = m.G0
	k = x - 16
	m.G0 = k
	h = Fn23963(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(h)+112)) = s
	*(*int32)(unsafe.Add(a, uint32(h))) = 23894068
	z = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if z == s {
		goto b
	}
	c = Fn25472(m, 4144)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	t = 8
	B = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	C = Fn23125(m, c+t, B+t)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+760)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+756)) = 2
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+744)) = p
	l = c + 768
	E = 17
	*(*uint8)(unsafe.Add(a, uint32(l)+10)) = uint8(E)
	*(*uint16)(unsafe.Add(a, uint32(l)+8)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l))) = 23905156
	n = c + 780
	F = 17
	*(*uint8)(unsafe.Add(a, uint32(n)+10)) = uint8(F)
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(n))) = 23905156
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+860)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+840)) = -2
	G = 65533
	*(*uint16)(unsafe.Add(a, uint32(c)+828)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(c)+824)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+816)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+792)) = i
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+920)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+916)) = uint16(i)
	*(*int64)(unsafe.Add(a, uint32(c)+908)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+884)) = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+880)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(c)+872)) = 38654705671
	*(*int64)(unsafe.Add(a, uint32(c)+864)) = j
	H = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+852)) = uint16(H)
	*(*int64)(unsafe.Add(a, uint32(c)+888)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+896)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+904)) = uint16(i)
	*(*int64)(unsafe.Add(a, uint32(c)+928)) = 12884901888
	I = Fn25592(m, c+936)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+992)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+984)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+976)) = r
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1266)) = uint8(f)
	d = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+1204)) = uint16(d)
	e = 24309316
	*(*int32)(unsafe.Add(a, uint32(c)+1200)) = e
	*(*uint16)(unsafe.Add(a, uint32(c)+1140)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+1136)) = e
	*(*uint16)(unsafe.Add(a, uint32(c)+1076)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+1072)) = e
	*(*uint16)(unsafe.Add(a, uint32(c)+1012)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+1008)) = e
	g = 23912400
	*(*int32)(unsafe.Add(a, uint32(c)+1004)) = g
	b = c + 1268
	*(*uint8)(unsafe.Add(a, uint32(b)+2116)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(b)+2114)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+2052)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+1988)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+1924)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+1860)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+1850)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+1788)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+1724)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+1660)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+1596)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+1586)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+1524)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+1460)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+1396)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+1332)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+1322)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+1260)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+1196)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+1132)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+1068)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+1058)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+996)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+932)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+868)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+804)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+794)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+732)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+668)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+604)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+540)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+530)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+468)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+404)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+340)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+276)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+266)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+204)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+140)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1984)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1856)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1852)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1784)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1720)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1592)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1588)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1328)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1256)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1192)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+796)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = 23912544
	*(*int32)(unsafe.Add(a, uint32(c)+3388)) = 0
	Fn23642(m, c+3392)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[124]))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(h)+112)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	o = Fn25472(m, 2436)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if o != 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(c)+744))
	if q != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+744)) = o
	if o == 0 {
		goto i
	}
	Fn23113(m, h, k+12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	m.G0 = k + 16
	return h
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(h)+112)) = 0
	goto b
e:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+156))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn23097(m, o, P)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto f
g:
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	m.T0[U].(func(*base.Module, int32))(m, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto h
i:
	w = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if w != 0 {
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(h)+112)) = 0
	goto b
j:
	W = Fn23114(m, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn24939(m, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn23608(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var h, r, L, s, t, i, u, v, w, x, y, e, j, z, A, N int64
	var O, b, c, l, f, P, Q, R, S, T, U, V, W, B, C, k int32
	var D, E, X, n, F, G, H, o, Y, d, Z, g, p, aa, I, J int32
	var ab, ac, q, ad, K int32
	h = 0
	O = m.G0
	b = O - 96
	m.G0 = b
	if l1 == int64(-9223372036854775807-1) {
		goto d
	}
	if l1 <= 2147483647 {
		goto e
	}
	if l1 <= 9999999999999999 {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 39 < g {
		goto c
	}
	p = Fn25472(m, 80)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g != 0 {
		goto h
	}
i:
	J = 40 - g
	if J != 0 {
		goto j
	}
k:
	Fn25474(m, I)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 80
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = p
c:
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(ac)
	j = l1
	q = 0
l:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	z = 10
	A = base.I64_div_s(j, z)
	N = j - A*z
	*(*uint8)(unsafe.Add(a, uint32(ad+q))) = uint8(N)
	K = q + 1
	if 18 < uint64(j+9) {
		j = A
		q = K
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K
b:
	m.G0 = b + 96
	return
d:
	c = b + 8
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(c))) = b + 20
	f = b + 68
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 8927
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 11884901889
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967291705032713
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	Fn23956(m, c, 9164882, b+4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Q <= 0 {
		goto m
	}
n:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if U == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn25474(m, V)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		goto b
	}
a:
	return
m:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	S = R | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(S)
	Fn23632(m, l0, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto n
e:
	B = 16
	C = base.I32_wrap_i64(l1)
	if C != 0 {
		goto o
	}
	n = B
	t = h
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 16 - n
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = int64(uint64(t) >> (uint(base.I64_extend_i32_u(n<<2)) % 64))
	goto b
o:
	k = C
	D = B
	r = h
q:
	L = base.I64_rem_u_s(base.I64_extend_i32_s(k), int64(10))
	s = L<<60 | int64(uint64(r)>>4)
	E = D - 1
	X = base.I32_div_s(k, int32(10))
	if 18 < uint32(k+9) {
		k = X
		D = E
		r = s
		goto q
	}
	n = E
	t = s
	goto p
f:
	F = 16
	if l1 != 0 {
		goto r
	}
	o = F
	y = h
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = int64(uint64(y) >> (uint(base.I64_extend_i32_u(o<<2)) % 64))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 16 - o
	goto b
r:
	i = l1
	G = F
	u = h
t:
	v = 10
	w = base.I64_div_s(i, v)
	x = (i-w*v)<<60 | int64(uint64(u)>>4)
	H = G - 1
	if 18 < uint64(i+9) {
		i = w
		G = H
		u = x
		goto t
	}
	o = H
	y = x
	goto s
g:
	d = Fn25472(m, 40)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 40
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	goto c
h:
	base.MemoryCopy(m, p, I, g)
	goto i
j:
	base.MemoryFill(m, g+p, int32(0), J)
	goto k
}
func Fn23887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var r, Q, b, R, S, T, U, d, V, W, X, Y, Z, aa, ab, ac int32
	var s, t, g, h, u, v, i, ad, ae, af, ag, w, x, ah, j, k int32
	var y, z, A, c, ai, aj, B, ak, l, C, al, D, am, an, ao, e int32
	var E, n, F, ap, aq, G, o, H, ar, as, I, at, p, J, au, K int32
	var av, aw, ax, f, L, q, N, ay, az, O, P int32
	_, _, _, _ = am, ap, av, ay
	r = 0
	Q = m.G0
	b = Q - 16
	m.G0 = b
	if l2 == 1 {
		goto g
	}
	d = r
h:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+28))
	X = m.T0[W].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		g = r
		h = l1
		goto b
	}
	if l2 == 2 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	s = ab & (l3 | d)
	if s != 0 {
		goto j
	}
	t = 0
k:
	g = t
	h = l1 & (s ^ 1)
b:
	if l1 != 0 {
		goto l
	}
	u = g
m:
	if l4 != 8 {
		goto n
	}
	v = 0
o:
	i = u | v
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l7)+4)))
	if w&1 != 0 {
		goto p
	}
	x = w & 30
q:
	*(*uint16)(unsafe.Add(a, uint32(l7)+4)) = uint16(x)
	ah = base.B2i32(l2 == 2)
	j = (ah | (l3 | d)) & h
	k = af + j
	if k <= 0 {
		goto c
	}
	if l2 == 2 {
		goto r
	}
	y = 23914316
s:
	if d != 0 {
		goto t
	}
	z = y
u:
	if d != 0 {
		goto v
	}
	A = 23914276
w:
	if l3 != 0 {
		goto x
	}
	c = A
y:
	if j == 0 {
		goto z
	}
A:
	l = 0
B:
	C = l + 2
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+l))))
	if al != 0 {
		l = C
		goto B
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if (C-2)>>1 == 1 {
		e = D
		goto d
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(D)
	am = Fn26695(m, l7, b+12, 0, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	e = ao
d:
	if e&65535 == 37 {
		goto C
	}
	E = e
D:
	if l5 != 0 {
		goto E
	}
	n = e
F:
	if n&65535 == 164 {
		goto G
	}
	F = 0
H:
	if F == 0 {
		goto I
	}
J:
	if k == 1 {
		goto c
	}
	G = 1
	o = j ^ G
	H = k - G
K:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	I = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, o)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if I != 45 {
		f = I
		goto e
	}
	p = 0
L:
	J = p + 2
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+p))))
	if au != 0 {
		p = J
		goto L
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if (J-2)>>1 == 1 {
		f = K
		goto e
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(K)
	av = Fn26695(m, l7, b+12, 0, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	f = ax
e:
	if f&65535 == 37 {
		goto M
	}
	L = f
N:
	if l5 != 0 {
		goto O
	}
	q = f
P:
	if q&65535 == 164 {
		goto Q
	}
	N = 0
R:
	if N == 0 {
		goto S
	}
f:
	O = 1
	P = H - O
	if P != 0 {
		o = o + O
		H = P
		goto K
	}
c:
	m.G0 = b + 16
	return
g:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+24))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		d = T ^ 1
		goto h
	}
a:
	return
i:
	g = 512
	h = 0
	goto b
j:
	t = 512
	goto k
l:
	u = g | 256
	goto m
n:
	v = l4
	goto o
p:
	x = 2
	goto q
r:
	y = 23914310
	goto s
t:
	z = 23914304
	goto u
v:
	A = 23914280
	goto w
x:
	c = z
	goto y
z:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	B = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if B != 45 {
		e = B
		goto d
	}
	goto A
C:
	E = 8240
	goto D
E:
	n = E
	goto F
G:
	F = l6
	goto H
I:
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(n)
	ap = Fn26695(m, l7, b+14, 0, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto J
M:
	L = 8240
	goto N
O:
	q = L
	goto P
Q:
	N = l6
	goto R
S:
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(q)
	ay = Fn26695(m, l7, b+14, 0, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn24368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var D, g, E, j, d, c, i, k, s, t, h, n, F, u, G, H int32
	var v, l, e, f, I, w, x, o, y, z, p, q, r, J, A, B int32
	var C, K, b int32
	if uint32(l2-3072) < 4294965248 {
		b = l2
		goto a
	}
	if 2048 <= uint32(l2) {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l6)))
	if l1 != 0 {
		goto d
	}
	if 0 <= g {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = E - 1
	return 2
a:
	return b
h:
	D = *(*int32)(unsafe.Add(a, uint32(l0+l2&1023<<1+896)))
	return D
d:
	j = l2&1023 + 448
	d = *(*int32)(unsafe.Add(a, uint32(l5)))
	if d == g {
		p = j
		goto e
	}
	c = d + 1
	if l3 != 0 {
		goto i
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l4+d))))
	s = base.I32_extend8_s(k)
	if 0 <= s {
		l = k
		goto f
	}
	if uint32((s+58)&255) < 252 {
		goto c
	}
	if c == g {
		goto c
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(l4+c))))
	if -65 < t {
		goto c
	}
	e = t&255 + k<<6 - 12416
	f = d + 2
b:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0+j<<1))))
	w = j
	x = I
j:
	o = int32(uint32(x)>>9) + w
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0+o<<1))))
	z = y & 511
	if z < e {
		w = o
		x = y
		goto j
	}
	if e != z {
		p = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = f
	p = o
e:
	q = 1
	r = l0 + p<<(uint(q)%32)
	J = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	A = int32(uint32(J) >> 9)
	if A == q {
		b = q
		goto a
	}
	B = 2
	C = int32(*(*uint16)(unsafe.Add(a, uint32(r+B))))
	if A == B {
		b = C
		goto a
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(r+4))))
	b = K<<16 | C
	goto a
f:
	if l != 0 {
		goto k
	}
	if 0 <= g {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = d
	e = -1
	f = c
	goto b
i:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l3+d<<1))))
	if uint32(i) < 384 {
		l = i
		goto f
	}
	if i&65472 == 8192 {
		goto m
	}
	if 65533 < uint32(i) {
		e = -1
		f = c
		goto b
	}
	b = 1
	goto a
m:
	e = i - 7808
	f = c
	goto b
c:
	h = 1
	n = d + 2
	if base.B2i32(g <= n)&base.B2i32(0 <= g) != 0 {
		b = h
		goto a
	}
	switch k - 226 {
	case 0:
		goto n
	default:
		b = h
		goto a
	case 13:
		goto o
	}
g:
	e = v
	f = d + 3
	goto b
o:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l4+c))))
	if G != 191 {
		b = h
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l4+n))))
	if H&254 != 190 {
		b = h
		goto a
	}
	v = -1
	goto g
n:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l4+c))))
	if F != 128 {
		b = h
		goto a
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(l4+n))))
	if -65 < u {
		b = h
		goto a
	}
	v = u&255 | 256
	goto g
k:
	e = l
	f = c
	goto b
l:
	e = l
	f = c
	goto b
}
func Fn25030(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, z, d, i, A, b, B, j, C, k, D, e, E, l, F, n int32
	var G, H, I, J, K, L, N, o, O, P, Q, R, c, S, f, g int32
	var T, p, U, q, r, V, h, W, X, s, t, Y, Z, aa, ab, ac int32
	var ad, u, v, ae, af, w, ag, ah, x, ai int32
	_, _ = H, ab
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < 0 {
		goto f
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	switch d {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	if d < 3 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l0)+404)))
	if f < 0 {
		goto i
	}
	g = f >> 5
j:
	if c == g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = c + 1
	if uint32(c) < uint32(g) {
		goto k
	}
	q = 65535
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(v)+8))
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af+w>>5<<1))))
	ah = *(*int32)(unsafe.Add(a, uint32(ae+ag<<4+w&31<<2)))
	x = ah
m:
	ai = m.G0
	m.G0 = ai + 32
	return x
f:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = u
	goto c
h:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if L == N {
		u = 0
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	O = *(*int32)(unsafe.Add(a, uint32(o)+44))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	R = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = R + 1
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	A = *(*int32)(unsafe.Add(a, uint32(i)+44))
	b = m.T0[A].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	if 0 <= b {
		goto n
	}
o:
	x = 192
	goto m
b:
	return 0
n:
	if uint32(b) < 192 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>5))+uint32(_consts[125]))))
	if j == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[126])))
	if int32(uint32(C)>>(uint(b)%32))&1 == 0 {
		goto a
	}
	if b&2096897 != 3841 {
		goto p
	}
q:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	G = *(*int32)(unsafe.Add(a, uint32(n)+48))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	J = Fn25031(m, l0, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	goto o
p:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	D = *(*int32)(unsafe.Add(a, uint32(k)+40))
	e = m.T0[D].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if e < 768 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>5))+uint32(_consts[127]))))
	if l == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[128])))
	if int32(uint32(F)>>(uint(e)%32))&1 == 0 {
		goto a
	}
	goto q
d:
	switch d - 1 {
	case 0:
		goto r
	default:
	case 3:
		goto s
	}
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = ad
	u = 0
	goto e
i:
	g = S
	goto j
k:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if f&2 != 0 {
		goto u
	}
	p = T
v:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1+p))))
	q = U
	goto l
u:
	p = l0 + 406
	goto v
s:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	aa = *(*int32)(unsafe.Add(a, uint32(t)+28))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, t, Y-Z, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto t
r:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	V = *(*int32)(unsafe.Add(a, uint32(r)+24))
	h = m.T0[V].(func(*base.Module, int32, int32) int32)(m, r, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = h
	X = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if h != X {
		goto w
	}
	s = 0
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = s
	goto c
w:
	s = 2
	goto x
}
func Fn25170(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, U, V, l, W, b, X, B, C, Y, Z, aa, ab, ac, n, ad int32
	var ae, af, ag, D, o, ah, ai, aj, d, p, q, e, E, F, r, ak int32
	var al, am, an, ao, f, g, G, h, H, s, t, u, ap, aq, I, v int32
	var w, x, y, J, ar, as, K, z, A, c, i, at, L, au, av, N int32
	var aw, O, ax, j, P, Q, ay, az, R, S, T, aA, aB int32
	_, _ = Y, aa
	k = 0
	U = m.G0
	m.G0 = U - 32
	V = m.G0
	if V < k {
		goto f
	}
	l = Fn25472(m, 88)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if l != 0 {
		goto g
	}
h:
	aB = m.G0
	m.G0 = aB + 32
	return l
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	b = Fn25362(m, l, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 23945344
	if b != l0 {
		goto i
	}
j:
	goto h
i:
	if b != l0 {
		goto k
	}
l:
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p != 0 {
		goto m
	}
	I = b + 80
	v = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if d < v {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = v
b:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aA
	goto j
k:
	B = 4
	C = b + B
	Y = Fn26720(m, C, l0+B)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn26747(m, C)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	n = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if n != 0 {
		goto o
	}
	D = 0
p:
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if o != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	goto l
o:
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = m.T0[ae].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	D = af
	goto p
q:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	m.T0[ai].(func(*base.Module, int32))(m, o)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto r
d:
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	if K == 0 {
		goto b
	}
	if z <= 0 {
		goto b
	}
	c = 0
	i = 1
s:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	L = *(*int32)(unsafe.Add(a, uint32(at+c)))
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	N = m.T0[av].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(O+c))) = N
	if N == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if i < ax {
		c = c + 4
		i = i + 1
		goto s
	}
	goto b
c:
	J = Fn25472(m, w<<2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	K = J
	z = as
	A = y
	goto d
m:
	if 0 < d {
		goto t
	}
	h = p
	H = d
u:
	s = b + 80
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if t <= H {
		K = h
		z = t
		A = s
		goto d
	}
	u = l0 + 80
	if h == 0 {
		w = t
		x = u
		y = s
		goto c
	}
	Fn25474(m, h)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	w = aq
	x = u
	y = s
	goto c
t:
	q = p
	e = k
	E = k
	F = d
v:
	r = *(*int32)(unsafe.Add(a, uint32(q+e)))
	if r != 0 {
		goto w
	}
	f = q
	g = F
x:
	*(*int32)(unsafe.Add(a, uint32(f+e))) = 0
	G = E + 1
	if G < g {
		q = f
		e = e + 4
		E = G
		F = g
		goto v
	}
	h = f
	H = g
	goto u
w:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	m.T0[al].(func(*base.Module, int32))(m, r)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = ao
	g = an
	goto x
n:
	w = v
	x = l0 + 80
	y = I
	goto c
e:
	if c == 0 {
		goto b
	}
	j = c - 4
	P = i
	Q = O
y:
	ay = *(*int32)(unsafe.Add(a, uint32(j+Q)))
	Fn25474(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(R+j))) = 0
	S = 1
	T = P - S
	if S < T {
		j = j - 4
		P = T
		Q = R
		goto y
	}
	goto b
	goto e
}
func Fn25759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, ab, c, ac, ad, ae, af, ag, h, ah, w, ai, x, y, o, z int32
	var A, aj, p, B, C, ak, D, al, E, am, i, an, d, F, ao, ap int32
	var aq, ar, b, G, as, at, au, av, aw, e, q, ax, ay, j, az, H int32
	var aA, I, J, r, K, L, aB, s, N, O, aC, P, aD, Q, aE, k int32
	var l, aF, t, f, u, R, S, T, aG, v, aH, aI, U, V, aJ, aK int32
	var W, aL, X, aM, aN, Y, Z, aa, aO, n int32
	g = 0
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if l1 < ab {
		n = g
		goto a
	}
	if l1&-1024 != 55296 {
		goto e
	}
	d = 1
f:
	F = d & 65535
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(ao) <= uint32(F) {
		n = g
		goto a
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(F) < uint32(ap) {
		t = l1
		f = d
		u = g
		goto d
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(aq) <= uint32(d&65535) {
		t = l1
		f = d
		u = g
		goto d
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	b = l1 + int32(uint32(d&65528)>>3) - ar
	if uint32(b) <= 65535 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	av = int32(uint32(b)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(av)
	aw = b&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(l2)+2)) = uint16(aw)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(b) <= 1114111 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = q
	l = aE - 1
b:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(k+l<<1))))
	t = b
	f = aF
	u = l2
d:
	R = f & 65535
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(R) < uint32(S) {
		n = u
		goto a
	}
	if R != S {
		goto i
	}
j:
	v = t - 44032
	aH = base.I32_div_s(v, int32(588))
	aI = aH + 4352
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(aI)
	U = 28
	V = base.I32_div_s(v, U)
	aJ = base.I32_rem_s(V, int32(21))
	aK = aJ + 4449
	*(*uint16)(unsafe.Add(a, uint32(l2)+2)) = uint16(aK)
	W = v - V*U
	if W != 0 {
		goto k
	}
	X = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l3))) = X
	return l2
a:
	return n
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(l1) <= 65535 {
		goto m
	}
	if uint32(l1) <= 1114111 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = am - 1
c:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(ac+i<<1))))
	d = an
	goto f
m:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad+int32(uint32(l1)>>5)&134217726))))
	i = ae + l1&63
	goto c
n:
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if af <= l1 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if ah != 0 {
		goto p
	}
	w = 2040
q:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(h+l1>>14<<1+w))))
	x = int32(*(*int16)(unsafe.Add(a, uint32(h+int32(uint32(l1)>>8)&62+ai<<1))))
	y = x & 65535
	o = int32(uint32(l1) >> 4)
	z = o & 31
	if 0 <= x {
		goto r
	}
	p = 1
	B = 2
	C = h + y&32767<<(uint(p)%32) + o&24<<(uint(p)%32) + int32(uint32(z)>>(uint(B)%32))&6
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	D = o & 7 << (uint(p) % 32)
	al = int32(*(*uint16)(unsafe.Add(a, uint32(C+D)+2)))
	E = ak<<(uint(D+B)%32)&196608 | al
s:
	i = E + l1&15
	goto c
o:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = ag - 2
	goto c
p:
	w = 128
	goto q
r:
	A = 1
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(h+z<<(uint(A)%32)+y<<(uint(A)%32)))))
	E = aj
	goto s
g:
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(as+int32(uint32(b)>>5)&134217726))))
	au = *(*int32)(unsafe.Add(a, uint32(G)+4))
	k = au
	l = at + b&63
	goto b
h:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ax <= b {
		goto t
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+22)))
	if az != 0 {
		goto u
	}
	H = 2040
v:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(j+b>>14<<1+H))))
	I = int32(*(*int16)(unsafe.Add(a, uint32(j+int32(uint32(b)>>8)&62+aA<<1))))
	J = I & 65535
	r = int32(uint32(b) >> 4)
	K = r & 31
	if 0 <= I {
		goto w
	}
	s = 1
	N = 2
	O = j + J&32767<<(uint(s)%32) + r&24<<(uint(s)%32) + int32(uint32(K)>>(uint(N)%32))&6
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	P = r & 7 << (uint(s) % 32)
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(O+P)+2)))
	Q = aC<<(uint(P+N)%32)&196608 | aD
x:
	k = q
	l = Q + b&15
	goto b
t:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = q
	l = ay - 2
	goto b
u:
	H = 128
	goto v
w:
	L = 1
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(j+K<<(uint(L)%32)+J<<(uint(L)%32)))))
	Q = aB
	goto x
y:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(T) < uint32(Y) {
		goto z
	}
	Z = aN + (f - Y)
A:
	aa = aM + Z&65534
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aO & 31
	n = aa + 2
	goto a
i:
	T = f & 65535
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if T != aG|1 {
		goto y
	}
	goto j
k:
	aL = W + 4519
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(aL)
	X = 3
	goto l
z:
	Z = f
	goto A
}
func Fn25868(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, e, l, P, Q, R, S, T, U, V, x, b, c, f, W, X int32
	var g, d, y, z, h, A, B, i, j, C, D, E, F, G, n, Y int32
	var k, o, H, I, Z, aa, ab, p, J, q, ac, r, ad, ae, af, ag int32
	var s, K, t, L, u, ah, v, ai, aj, ak, al, am, w int32
	var an, N, ao int64
	_ = Y
	O = m.G0
	e = O - 16
	m.G0 = e
	l = l0 + 112
	an = Fn26984(m, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	N = base.I64_extend_i32_s(l1)
	if an < N {
		goto f
	}
	Fn26986(m, l, N)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ao = Fn26985(m, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	b = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	c = base.I32_wrap_i64(ao)
	f = e + 12
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if x < W {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if X != c {
		goto g
	}
h:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < ac {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r == ad {
		goto i
	}
	s = (r - 1) & 127
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	K = *(*int32)(unsafe.Add(a, uint32(b+s<<2+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	t = s
	L = K
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*uint8)(unsafe.Add(a, uint32(u)+288)) = uint8(base.B2i32(r == t))
	*(*int32)(unsafe.Add(a, uint32(u)+232)) = L
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(b+t<<1+536))))
	*(*int32)(unsafe.Add(a, uint32(u)+236)) = ah
b:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+288)))
	if al != 0 {
		w = -1
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	w = am
c:
	m.G0 = e + 16
	return w
a:
	return 0
f:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+44))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = S
	goto c
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+232)) = q
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+288)) = uint8(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(b+aj<<1+536))))
	*(*int32)(unsafe.Add(a, uint32(v)+236)) = ak
	goto b
g:
	g = b + 24
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = g + d<<2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if c < z {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = g + h<<2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B < c {
		goto d
	}
	if c == z {
		goto l
	}
	if c == B {
		goto m
	}
	if d != h {
		goto n
	}
	H = d
o:
	I = (H - 1) & 127
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	p = g + I<<2
e:
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	q = J
p:
	if q != c {
		goto k
	}
	goto h
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	p = A
	goto e
d:
	Z = Fn25886(m, b, c, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = ab
	goto p
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	p = y
	goto e
n:
	i = d
	j = h
q:
	if j < i {
		goto r
	}
	C = 0
s:
	D = 2
	E = base.I32_div_s(i+j+C, D)
	F = 127
	G = E & F
	n = *(*int32)(unsafe.Add(a, uint32(g+G<<(uint(D)%32))))
	Y = base.B2i32(c < n)
	if c < n {
		goto t
	}
	k = (E + 1) & F
u:
	if c < n {
		goto v
	}
	o = j
w:
	if k != o {
		i = k
		j = o
		goto q
	}
	H = k
	goto o
r:
	C = 128
	goto s
t:
	k = i
	goto u
v:
	o = G
	goto w
i:
	Fn25889(m, b, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = ag
	L = af
	goto j
}
func Fn26478(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, r, s, i, e, c, g, f, j, t, H, u, v, I, w int32
	var h, J, x, y, z, A, n, k, B, K, C, D, b, d, o, E int32
	var L, F, G, l int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e <= i {
		l = -1
		goto c
	}
	c = i + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = int32(*(*int8)(unsafe.Add(a, uint32(g+i))))
	j = f & 255
	if 0 <= f {
		b = j
		d = c
		goto a
	}
	if c == e {
		goto d
	}
	if 4294967264 <= uint32(f) {
		goto f
	}
	if uint32(f) < 4294967234 {
		goto g
	}
	k = c
	B = j & 31
h:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k+g))))
	C = (K ^ -128) & 255
	if 63 < uint32(C) {
		goto i
	}
	D = k + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	b = B<<6 | C
	d = D
a:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= o {
		goto j
	}
	if d != e {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if G < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = G - base.B2i32(65535 < uint32(b))
b:
	if uint32(b) < 65536 {
		l = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	l = int32(uint32(b)>>10) + 55232
c:
	return l
e:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	r = p&1023 | 56320
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s < q {
		l = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s + 1
	return r
d:
	b = 65533
	d = e
	goto a
f:
	if uint32(f) <= 4294967279 {
		goto k
	}
	if 4294967284 < uint32(f) {
		goto l
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c+g))))
	I = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(v)>>4))+uint32(_consts[130]))))
	w = j - 240
	if int32(uint32(I)>>(uint(w)%32))&1 == 0 {
		goto m
	}
	h = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	if h == e {
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h+g))))
	x = J ^ -128
	if 63 < uint32(x&255) {
		goto n
	}
	y = x
	z = v&63 | w<<6
	A = h
o:
	n = A + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	if n == e {
		goto d
	}
	k = n
	B = y&255 | z<<6
	goto h
k:
	t = j & 15
	H = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[129]))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c+g))))
	if int32(uint32(H)>>(uint(int32(uint32(u)>>5))%32))&1 != 0 {
		y = u & 63
		z = t
		A = c
		goto o
	}
	b = 65533
	d = c
	goto a
l:
	b = 65533
	d = c
	goto a
m:
	b = 65533
	d = c
	goto a
n:
	b = 65533
	d = h
	goto a
g:
	b = 65533
	d = c
	goto a
i:
	b = 65533
	d = k
	goto a
j:
	E = o + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 <= L {
		goto b
	}
	if d != e {
		goto b
	}
	if uint32(b) < 65536 {
		goto p
	}
	F = o + 2
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	goto b
p:
	F = E
	goto q
}
func Fn26630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, b, q, r, O, s, P, t, Q, R, S, T, u, v, U, w int32
	var g, x, j, k, y, z, A, V, W, X, Y, Z, aa, B, ab, l int32
	var ac, C, n, c, o, p, D, d, h, e, f, i, ad, ae, E, F int32
	var af, ag, G, ah, ai, H, aj, I, J, K, ak, L, al int32
	N = m.G0
	b = N - 16
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if q|r != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(O))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if s != 0 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if t != 0 {
		goto h
	}
i:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = S
	v = T
j:
	if v|u != 0 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if U&1 != 0 {
		goto c
	}
	w = 0
	if w < l2 {
		goto k
	}
	g = w
l:
	x = 0
	if x < l1 {
		goto m
	}
	j = x
n:
	if 1114111 <= j {
		goto o
	}
	k = j
p:
	if uint32(k) <= uint32(g) {
		goto q
	}
r:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if L == 0 {
		goto c
	}
	Fn25474(m, L)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
c:
	m.G0 = b + 16
	return l0
e:
	u = r
	v = q
	goto j
f:
	Fn25474(m, s)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
		goto g
	}
a:
	return 0
h:
	Fn27068(m, t)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto i
k:
	g = l2
	goto l
m:
	j = l1
	goto n
o:
	k = 1114111
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	y = 1114111
	if uint32(y) <= uint32(g) {
		goto s
	}
	z = g
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z + 1
	A = b + 4
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if V|W != 0 {
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if X&1 != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = Fn26632(m, l0, Y+2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto b
	}
	B = 1
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	C = ab
	n = B
	c = ac
	o = 0
	p = B
u:
	D = 2
	d = C
	h = n
	e = o
	f = o << (uint(D) % 32)
	i = A + n<<(uint(D)%32)
v:
	if c < d {
		goto w
	}
	if d < c {
		goto x
	}
	if c != 1114112 {
		goto y
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(G+f))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ah
	H = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if H == 0 {
		goto b
	}
	Fn25474(m, H)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
b:
	goto r
s:
	z = y
	goto t
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l+p<<2)))
	C = I
	n = J
	c = ak
	o = K
	p = p + 1
	goto u
w:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(ad+f))) = c
	I = d
	J = h
	K = e + 1
	goto d
x:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(ae+f))) = d
	E = 4
	F = 1
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	d = af
	h = h + F
	e = e + F
	f = f + E
	i = i + E
	goto v
y:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	I = ag
	J = h + 1
	K = e
	goto d
}
func Fn27043(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, d, I, r, b, s, t, f, u, e, J, K, g, v, L, h int32
	var w, i, x, j, k, N, y, O, z, P, c, A, B, l, n, C int32
	var D, Q, E, F, G, o, R, H, S, p int32
	if l1&-1024 == 55296 {
		goto e
	}
f:
	q = l0 + l1>>11<<2
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[137])))
	if d == I {
		goto g
	}
	if 0 <= d {
		f = d
		goto a
	}
	return -1
b:
	return p
a:
	u = l0 + f<<2 + int32(uint32(l1)>>3)&252
	e = *(*int32)(unsafe.Add(a, uint32(u)+2176))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131])))
	if e == J {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+e>>5<<2)+uint32(_consts[133])))
	if K != 1 {
		goto c
	}
	return e
e:
	if l2 != 0 {
		f = 2048
		goto a
	}
	goto f
g:
	r = -1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[138])))
	if 35424 < b {
		p = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[138]))) = b - -64
	s = l0 + 2176
	t = 2
	base.MemoryCopy(m, s+b<<(uint(t)%32), s+d<<(uint(t)%32), int32(256))
	if b < 0 {
		p = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = b
	f = b
	goto a
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	if g != 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[135])))
	w = h + 32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[136])))
	if i < w {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[135]))) = w
	c = h
	A = h >> 5
k:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[134])))
	l = 2
	base.MemoryCopy(m, B+c<<(uint(l)%32), B+e<<(uint(l)%32), int32(128))
	n = l0 + 144172
	C = 0
	*(*int32)(unsafe.Add(a, uint32(n+A<<(uint(l)%32)))) = C
	if c < C {
		goto l
	}
	D = n + int32(uint32(c)>>3)&536870908
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + E
	F = u + 2176
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	o = n + G>>5<<2
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	H = R - E
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H == 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	p = c
	goto b
h:
	v = g >> 5
	L = *(*int32)(unsafe.Add(a, uint32(l0+v<<2)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132]))) = 0 - L
	c = g
	A = v
	goto k
i:
	x = 131072
	if i < x {
		j = x
		goto d
	}
	if uint32(i) <= 1115263 {
		j = 1115264
		goto d
	}
	return -1
d:
	k = Fn25472(m, j<<2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto o
	}
	if k == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[134])))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[135])))
	z = O << 2
	if z != 0 {
		goto q
	}
r:
	Fn25474(m, y)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[136]))) = j
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[134]))) = k
		goto j
	}
o:
	return 0
p:
	return -1
q:
	base.MemoryCopy(m, k, y, z)
	goto r
l:
	return -1
m:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(o))) = 0 - S
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132]))) = G
	goto n
}
func Fn27083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, y, f, l, U, c, V, n, h, o, z, A, B, i, W, C int32
	var X, j, D, Y, Z, aa, p, ab, q, r, ac, E, s, F, ad, t int32
	var ae, af, u, b, d, v, w, G, ag, H, I, ah, J, x, K, e int32
	var ai, L, N, g, aj, ak, O, al, am, P, an, ao, Q, ap, R, k int32
	var aq, ar, as, S int32
	_ = af
	T = m.G0
	y = 16
	f = T - y
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	l = f + 8
	U = m.G0
	c = U - y
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, uint32(l3)))
	if V <= 0 {
		goto f
	}
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	m.T0[D].(func(*base.Module, int32))(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
d:
	S = 16
	m.G0 = c + S
	m.G0 = f + S
	return
e:
	if p == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	q = 0
	r = p
i:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = 2
	s = base.I32_div_s(q+r, E)
	F = *(*int32)(unsafe.Add(a, uint32(ac+s<<(uint(E)%32))))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	t = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, c+4, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = base.B2i32(0 < t)
	if 0 < t {
		goto j
	}
	u = s + 1
k:
	if 0 < t {
		goto l
	}
	b = r
m:
	if u != b {
		q = u
		r = b
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d <= b {
		k = b
		goto b
	}
	v = (d - b) & 3
	if v != 0 {
		goto n
	}
	x = d
o:
	if 4294967292 < uint32(b-d) {
		k = b
		goto b
	}
	K = x
	e = x<<2 - 8
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = ai + e
	N = 8
	g = 4
	aj = *(*int32)(unsafe.Add(a, uint32(L+g)))
	*(*int32)(unsafe.Add(a, uint32(L+N))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = ak + e
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O+g))) = al
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = am + e
	an = *(*int32)(unsafe.Add(a, uint32(P-g)))
	*(*int32)(unsafe.Add(a, uint32(P))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = ao + e
	ap = *(*int32)(unsafe.Add(a, uint32(Q-N)))
	*(*int32)(unsafe.Add(a, uint32(Q-g))) = ap
	R = K - g
	if b < R {
		K = R
		e = e - 16
		goto p
	}
	k = b
b:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(aq+k<<2))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = as + 1
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = aa
	goto e
f:
	n = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h < -1 {
		j = n
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h < o {
		p = h
		goto e
	}
	if 1073741823 < o {
		j = n
		goto c
	}
	z = 1
	A = o << (uint(z) % 32)
	B = h + z
	if B < A {
		goto r
	}
	i = B
s:
	if 536870911 < uint32(i) {
		j = n
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = Fn25473(m, W, i<<2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if C != 0 {
		goto q
	}
	j = 7
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	goto g
r:
	i = A
	goto s
a:
	return
h:
	k = 0
	goto b
j:
	u = q
	goto k
l:
	b = s
	goto m
n:
	w = d << 2
	G = v
t:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = ag + w
	I = 4
	ah = *(*int32)(unsafe.Add(a, uint32(H-I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ah
	J = G - 1
	if J != 0 {
		w = w - I
		G = J
		goto t
	}
	x = d - v
	goto o
}
func Fn27873(m *base.Module, l0 int32) int32 {
	var a int32
	if uint32(l0-65) < 26 {
		a = l0 | 32
	} else {
		a = l0
	}
	return a
}
