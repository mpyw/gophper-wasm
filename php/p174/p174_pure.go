//go:build !arm64 && !amd64

package p174

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p173"
	"unsafe"
)

func Fn108(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, V, W, b, X, h, Y, q, i, o, Z, r, aa, ab, s, j int32
	var t, ac, f, g, u, ad, p, v, w, ae, x, af, y, z, A, k int32
	var B, l, C, D, E, F, G, H, c, d, I, J, K, L, N, O int32
	var P, Q, ag, ah, ai, aj, ak, R, al, am, S, an, ao, T, ap, aq int32
	var U, ar, as int32
	var n, at, au, av, aw, ax, ay, az, aA, aB, aC int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(e)+24))
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b = Fn9490(m, (V-int32(uint32(W^-1)>>30)&1)<<4+80)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	h = b + 32
	Fn11602(m, h, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = q
	i = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if i == q {
		goto b
	}
	o = b + 64
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if Z&2 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if r == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+r)))
	s = ab
d:
	j = *(*int32)(unsafe.Add(a, uint32(s)))
	t = j + i<<4
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ac != 1 {
		goto e
	}
	A = i & 3
	if A != 0 {
		goto f
	}
	G = o
	H = j
g:
	if uint32((i-1)&268435455) < 3 {
		goto b
	}
	c = G
	d = H
h:
	av = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aw
	I = 24
	ax = *(*int64)(unsafe.Add(a, uint32(d+I)))
	*(*int64)(unsafe.Add(a, uint32(c+I))) = ax
	J = 16
	ay = *(*int64)(unsafe.Add(a, uint32(d+J)))
	*(*int64)(unsafe.Add(a, uint32(c+J))) = ay
	K = 40
	az = *(*int64)(unsafe.Add(a, uint32(d+K)))
	*(*int64)(unsafe.Add(a, uint32(c+K))) = az
	L = 32
	aA = *(*int64)(unsafe.Add(a, uint32(d+L)))
	*(*int64)(unsafe.Add(a, uint32(c+L))) = aA
	N = 48
	aB = *(*int64)(unsafe.Add(a, uint32(d+N)))
	*(*int64)(unsafe.Add(a, uint32(c+N))) = aB
	O = 56
	aC = *(*int64)(unsafe.Add(a, uint32(d+O)))
	*(*int64)(unsafe.Add(a, uint32(c+O))) = aC
	P = -64
	Q = d - P
	if Q != t {
		c = c - P
		d = Q
		goto h
	}
b:
	Fn11608(m, h, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0-8))))
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l0-7))))
	*(*uint16)(unsafe.Add(a, uint32(b)+25)) = uint16(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	R = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	if R != 0 {
		goto i
	}
j:
	S = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	if S != 0 {
		goto k
	}
l:
	T = *(*int32)(unsafe.Add(a, uint32(l0-20)))
	if T != 0 {
		goto m
	}
n:
	U = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	if U != 0 {
		goto o
	}
p:
	return h
a:
	return 0
c:
	s = e + 32
	goto d
e:
	f = o
	g = j
q:
	u = 4
	ad = *(*int32)(unsafe.Add(a, uint32(g+u)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	v = 8
	w = *(*int32)(unsafe.Add(a, uint32(g+v)))
	*(*int32)(unsafe.Add(a, uint32(f+v))) = w
	*(*int32)(unsafe.Add(a, uint32(f+u))) = ad
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if w&65280 != 0 {
		goto r
	}
s:
	x = 12
	af = *(*int32)(unsafe.Add(a, uint32(g+x)))
	*(*int32)(unsafe.Add(a, uint32(f+x))) = af
	y = 16
	z = g + y
	if z != t {
		f = f + y
		g = z
		goto q
	}
	goto b
r:
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ae + 1
	goto s
f:
	k = o
	B = A
	l = j
t:
	at = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(k))) = au
	C = 16
	D = k + C
	E = l + C
	F = B - 1
	if F != 0 {
		k = D
		B = F
		l = E
		goto t
	}
	G = D
	H = E
	goto g
i:
	al = Fn327(m, R)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	goto j
k:
	an = Fn327(m, S)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	goto l
m:
	ap = Fn327(m, T)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	goto n
o:
	ar = Fn330(m, U)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar
	goto p
}
func Fn150(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, n, y, c, z, d, b, A, i, e, B, o, C, j, k, p int32
	var q, r, f, s, g, t, D, h, u, E, F, G, H, l, I, J int32
	var K, v, L, w, N, O, P, Q, R, S int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 8 {
		goto e
	}
	l = b
f:
	if l == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9530(m, 3, 1, J+16, 0, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
d:
	n = 1
	Fn9529(m, n, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return
	}
a:
	return
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	if v != 0 {
		goto i
	}
	w = L
j:
	N = Fn9574(m, l1, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto k
	}
l:
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		h = i
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if e == b {
		h = i
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if B&1 != 0 {
		goto m
	}
	r = e
n:
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(f == b)
	if f == b {
		g = s
		goto b
	}
	if f != 0 {
		r = f
		goto n
	}
	g = s
b:
	t = g
o:
	if t == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	h = D
c:
	u = h - 8
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if E != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn151(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
p:
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	l = H
	goto f
m:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+288))
	j = C
	k = o - 1
r:
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	q = base.B2i32(p == b)
	if p == b {
		g = q
		goto b
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto r
	}
	g = q
	goto b
q:
	t = 0
	goto o
g:
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
i:
	w = v
	goto j
k:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	R = Fn327(m, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P-8))) = R
	goto l
}
func Fn152(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, n, y, c, z, d, b, A, i, e, B, o, C, j, k, p int32
	var q, r, f, s, g, t, D, h, u, E, F, G, H, l, I, J int32
	var K, v, L, w, N, O, P, Q, R, S int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[3]))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 8 {
		goto e
	}
	l = b
f:
	if l == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9530(m, 3, 1, J+16, 0, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
d:
	n = 1
	Fn9529(m, n, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return
	}
a:
	return
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	if v != 0 {
		goto i
	}
	w = L
j:
	N = Fn9574(m, l1, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto k
	}
l:
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		h = i
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if e == b {
		h = i
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if B&1 != 0 {
		goto m
	}
	r = e
n:
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(f == b)
	if f == b {
		g = s
		goto b
	}
	if f != 0 {
		r = f
		goto n
	}
	g = s
b:
	t = g
o:
	if t == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	h = D
c:
	u = h - 8
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if E != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn151(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
p:
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	l = H
	goto f
m:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+288))
	j = C
	k = o - 1
r:
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	q = base.B2i32(p == b)
	if p == b {
		g = q
		goto b
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto r
	}
	g = q
	goto b
q:
	t = 0
	goto o
g:
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
i:
	w = v
	goto j
k:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	R = Fn327(m, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P-8))) = R
	goto l
}
func Fn154(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, n, y, c, z, d, b, A, i, e, B, o, C, j, k, p int32
	var q, r, f, s, g, t, D, h, u, E, F, G, H, l, I, J int32
	var K, v, L, w, N, O, P, Q, R, S int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 8 {
		goto e
	}
	l = b
f:
	if l == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9530(m, 3, 1, J+16, 0, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
d:
	n = 1
	Fn9529(m, n, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return
	}
a:
	return
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	if v != 0 {
		goto i
	}
	w = L
j:
	N = Fn9574(m, l1, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto k
	}
l:
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		h = i
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if e == b {
		h = i
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if B&1 != 0 {
		goto m
	}
	r = e
n:
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(f == b)
	if f == b {
		g = s
		goto b
	}
	if f != 0 {
		r = f
		goto n
	}
	g = s
b:
	t = g
o:
	if t == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	h = D
c:
	u = h - 8
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if E != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn151(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
p:
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	l = H
	goto f
m:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+288))
	j = C
	k = o - 1
r:
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	q = base.B2i32(p == b)
	if p == b {
		g = q
		goto b
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto r
	}
	g = q
	goto b
q:
	t = 0
	goto o
g:
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
i:
	w = v
	goto j
k:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	R = Fn327(m, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P-8))) = R
	goto l
}
func Fn155(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, n, y, c, z, d, b, A, i, e, B, o, C, j, k, p int32
	var q, r, f, s, g, t, D, h, u, E, F, G, H, l, I, J int32
	var K, v, L, w, N, O, P, Q, R, S int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[3]))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 8 {
		goto e
	}
	l = b
f:
	if l == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9530(m, 3, 1, J+16, 0, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
d:
	n = 1
	Fn9529(m, n, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return
	}
a:
	return
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	if v != 0 {
		goto i
	}
	w = L
j:
	N = Fn9574(m, l1, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto k
	}
l:
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		h = i
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if e == b {
		h = i
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if B&1 != 0 {
		goto m
	}
	r = e
n:
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(f == b)
	if f == b {
		g = s
		goto b
	}
	if f != 0 {
		r = f
		goto n
	}
	g = s
b:
	t = g
o:
	if t == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	h = D
c:
	u = h - 8
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if E != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn151(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
p:
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	l = H
	goto f
m:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+288))
	j = C
	k = o - 1
r:
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	q = base.B2i32(p == b)
	if p == b {
		g = q
		goto b
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto r
	}
	g = q
	goto b
q:
	t = 0
	goto o
g:
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
i:
	w = v
	goto j
k:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	R = Fn327(m, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P-8))) = R
	goto l
}
func Fn186(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, e, f, b, k, l, d, n, o, g, h, p, q, r, s int32
	var t, u, v, i, w int32
	var x, y, z, A, B int64
	j = m.G0
	c = j - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = e - 8
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if b == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(d-20)))
	switch n - 1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int64)(unsafe.Add(a, uint32(i)+176))
	Fn347(m, i, B)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn151(m, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto h
	}
a:
	return
g:
	u = *(*int32)(unsafe.Add(a, uint32(d-16)))
	Fn349(m, b, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	g = d - 16
	y = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if h != 0 {
		goto i
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = Fn9499(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	A = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*uint32)(unsafe.Add(a, uint32(b)+56)) = uint32(A)
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	goto b
e:
	x = *(*int64)(unsafe.Add(a, uint32(d-16)))
	Fn348(m, b, x)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
i:
	Fn9443(m, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn197(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, q, b, g, r, h, s, c, t, i, j, u, v, k, l, n int32
	var o, w, x, d, y, z, e, A, B, C, p, D, E int32
	var F int64
	f = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	g = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != g {
		goto d
	}
	c = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 4 {
		goto e
	}
	j = 1
	u = Fn9553(m, c, b+12, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto f
	}
	k = c
	l = 9
	n = j
g:
	o = 0
	Fn9530(m, l, n, o, o, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	if 1000000 <= uint32(d) {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if A == 0 {
		goto i
	}
	p = Fn88(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(p-8)))
	F = int64(*(*int32)(unsafe.Add(a, uint32(b)+12)))
	*(*int64)(unsafe.Add(a, uint32(E)+48)) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	goto b
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = x
	goto c
d:
	h = 1
	Fn9529(m, h, h)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		k = f
		l = g
		n = f
		goto g
	}
a:
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = i
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn9541(m, y, 1, 8683517, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
i:
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn151(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn302(m *base.Module, l0 int32, l1 int64) int64 {
	a := m.M
	var e, g, v, c, h, i, w, b, j, k, l, n, x, f, d, o int32
	var y, p, q int32
	var r, s, t, u int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	v = Fn28008(m, 8631930, g, 5)
	a = m.M
	if v == 0 {
		c = e + 1
		for {
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			h = int32(*(*int8)(unsafe.Add(a, uint32(c))))
			i = c + 1
			w = Fn28008(m, 8631930, h, 5)
			a = m.M
			if w == 0 {
				c = i
				continue
			}
			break
			break
		}
		b = i - 1
		j = h
	} else {
		b = e
		j = g
	}
	if (j|32)&255 == 97 {
		if l1 == 12 {
			r = -12
		} else {
			r = 0
		}
		u = r
	} else {
		s = 12
		if l1 != s {
			t = s
		} else {
			t = 0
		}
		u = t
	}
	k = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if l == 46 {
		n = b + 2
		*(*int32)(unsafe.Add(a, uint32(l0))) = n
		x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
		f = x
		d = n
	} else {
		f = l
		d = k
	}
	if (f|32)&255 != 109 {
		p = d
		q = f
	} else {
		o = d + 1
		*(*int32)(unsafe.Add(a, uint32(l0))) = o
		y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
		p = o
		q = y
	}
	if q&255 == 46 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = p + 1
	} else {
	}
	return u
}
func Fn351(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, i, t, j, u, k, f, v, w, x, l, y, b, d, n, o int32
	var p, z, A, g, q, e, h, r, B, C, s, D, E int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 16 {
		goto b
	}
	b = i
	d = c
c:
	if b <= 16 {
		goto d
	}
e:
	return
b:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	j = Fn9491(m, t, 512)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	f = j + k<<4
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = -1
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(v)
	w = Fn9499(m, 8920897)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
		l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		y = *(*int32)(unsafe.Add(a, uint32(l)+8))
		b = y
		d = l
		goto c
	}
a:
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if b&(b-1) == 0 {
		goto f
	}
	g = b
	q = n
g:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g + 1
	e = q + g<<4
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h - B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	s = C
i:
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(s)
	D = Fn9499(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	goto e
f:
	if b != 0 {
		goto j
	}
	o = 16
k:
	p = Fn9491(m, n, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = A
	q = p
	goto g
j:
	o = b << 5
	goto k
h:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	s = r
	goto i
}
func Fn449(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, l, n, o, p, q, r, s, t, u, d, v, e, w, f int32
	var b, x, y, z, A, g, B, h, C, i, c, D, E, F int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	l = Fn11261(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	Fn9582(m, l1, 8831273, 17, 8699262)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9582(m, l1, 8426574, 21, 9113218)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn9582(m, l1, 8594648, 16, 8501615)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn9582(m, l1, 8426553, 20, 9058551)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn9582(m, l1, 8594775, 19, 8788656)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn9582(m, l1, 9005182, 25, 8703247)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	d = Fn11258(m, u, 8831126, 14)
	a = m.M
	if d == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(v+20)))
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	if e != 0 {
		goto d
	}
	f = w
e:
	b = f
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if x&64 == 0 {
		goto g
	}
h:
	Fn9581(m, l1, 8831115, 10, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	g = Fn11258(m, A, 8738676, 14)
	a = m.M
	if g == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(B+20)))
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	if h != 0 {
		goto j
	}
	i = C
k:
	c = i
l:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if D&64 == 0 {
		goto m
	}
n:
	Fn9581(m, l1, 8738665, 10, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
b:
	Fn9528(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
c:
	b = 0
	goto f
d:
	f = e
	goto e
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 1
	goto h
i:
	c = 0
	goto l
j:
	i = h
	goto k
m:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
	goto n
}
func Fn533(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, c, d, n, o, p, q, r, s, t, u, g, b, v, h int32
	var w, x, y, z, A, i, B, j, C, D, f, E, k int32
	e = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	d = Fn15715(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	k = e
e:
	m.G0 = c + 16
	return k
a:
	return 0
d:
	o = Fn15494(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o <= 0 {
		goto c
	}
	q = Fn15495(m, d, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q <= 0 {
		goto c
	}
	if l2 == 0 {
		goto f
	}
	g = l2
g:
	b = Fn9490(m, g&-8+24)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	h = b + 16
	w = Fn15496(m, d, h, c+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w <= 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(h+j))) = uint8(C)
	f = b
b:
	Fn15712(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = f
	goto e
c:
	Fn446(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = e
	goto b
f:
	s = Fn15496(m, d, 0, c+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s <= 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = u
	goto g
h:
	Fn446(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if z&64 != 0 {
		f = e
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	i = A - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		f = e
		goto b
	}
	Fn9443(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = e
	goto b
}
func Fn742(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, t, b, h, u, i, v, j, d, w, x, k, y, z, l, n int32
	var o, p, A, B, q, r, C, s, D, e, f, E, F, g, G, H int32
	var I, J, K int32
	c = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	h = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != h {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 4 {
		goto f
	}
	k = 1
	y = Fn9553(m, d, b+12, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
	l = 9
	n = d
	o = k
g:
	p = 0
	Fn9530(m, l, o, p, p, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	B = *(*int32)(unsafe.Add(a, uint32(j-24)))
	if B != 0 {
		goto h
	}
i:
	s = 0
	Fn11878(m, s, 8916423, s)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
e:
	i = 1
	Fn9529(m, i, i)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		l = h
		n = c
		o = c
		goto g
	}
a:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	goto c
j:
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	f = 0
	if e == f {
		g = f
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+120))
	if E == 0 {
		g = f
		goto d
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(e)+144)))
	g = F
d:
	if g == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = Fn20090(m, H, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	goto b
h:
	q = j - 20
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if C != 0 {
		goto j
	}
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn942(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, c, d, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C int32
	_, _, _, _ = n, r, v, z
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -1
	g = Fn9565(m, f, 8702610, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == -1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c == -1 {
		goto c
	}
	if 4 <= uint32(c) {
		goto d
	}
	Fn943(m, c, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	d = Fn11261(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	Fn11270(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn943(m, 0, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = Fn11310(m, l, 0, b+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn943(m, 1, b+8)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = Fn11310(m, q, 1, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn943(m, 2, b+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = Fn11310(m, u, 2, b+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn943(m, 3, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = Fn11310(m, y, 3, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
d:
	Fn9538(m, 1, 9122707, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1130(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, h, n, e, o, g, c, d, p, i, j, k, q, b, r, l int32
	var s int32
	var t int64
	f = 0
	if l0 == f {
		e = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		e = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	e = n
a:
	if e == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if g != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if q != 2 {
		goto b
	}
	b = Fn9465(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	t = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(b)+23)) = s
	return l
d:
	Fn1206(m, 11, 1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return -1
	}
c:
	return 0
e:
	c = Fn28022(m, g)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(j)
	return j
f:
	base.MemoryCopy(m, i, g, c)
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return 0
}
func Fn1246(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, c, d, e, l, n, o, p, q, f, g, r int32
	var s, t, u, v, w, x, y, z, A int32
	_ = v
	h = m.G0
	b = h - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	j = Fn9565(m, i, 9067642, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c == 0 {
		goto c
	}
	e = c
d:
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l < 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if p < 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = f - 16
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == 0 {
		goto g
	}
	v = Fn9574(m, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn1449(m, g, x-16, 0, y, z, 9908056)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	d = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = d
	goto d
e:
	Fn9538(m, 1, 8751287, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
f:
	Fn9538(m, 2, 8751287, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
g:
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	Fn11878(m, 0, 9036108, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1269(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, o, y, c, z, d, b, A, h, e, B, p, C, i, j, q int32
	var r, s, f, t, g, u, D, k, l, E, F, G, H, n, I, J int32
	var K, v, L, N, w, O int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 2 {
		goto e
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[9]))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 8 {
		goto f
	}
	n = b
g:
	if n == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9530(m, 3, 1, J+16, 0, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
e:
	o = 2
	Fn9529(m, o, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return
	}
a:
	return
c:
	Fn1268(m, l0, E, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
i:
	v = Fn9547(m, l, 2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if v != 0 {
		w = v
		goto c
	}
	Fn9530(m, 9, 2, 0, 4, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return
f:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		k = h
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if e == b {
		k = h
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if B&1 != 0 {
		goto j
	}
	s = e
k:
	f = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = base.B2i32(f == b)
	if f == b {
		g = t
		goto b
	}
	if f != 0 {
		s = f
		goto k
	}
	g = t
b:
	u = g
l:
	if u == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	k = D
d:
	l = l0 - -64
	E = *(*int32)(unsafe.Add(a, uint32(k-8)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F != 6 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	w = G
	goto c
m:
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	n = H
	goto g
j:
	p = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if p == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = C
	j = p - 1
o:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = base.B2i32(q == b)
	if q == b {
		g = r
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto o
	}
	g = r
	goto b
n:
	u = 0
	goto l
h:
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
}
func Fn1281(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, c, r, s, i, d, j, t, u, v, e, w, x, k, f, y int32
	var z, l, b, A, B, C, n, g, o, h, p, D int32
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = i - 16
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = x + 8
	f = Fn11261(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	Fn1280(m, k, f, e, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l == 0 {
		goto b
	}
	b = l
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if A != 1 {
		goto d
	}
	Fn1280(m, k, f, b, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if C != 1 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n != 0 {
		b = n
		goto c
	}
d:
	g = b
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if o != 0 {
		b = o
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if h == e {
		goto b
	}
	if h != 0 {
		g = h
		goto g
	}
	p = 0
	Fn11878(m, p, 9225340, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
e:
	Fn9528(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto b
	}
a:
	return
f:
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	Fn11878(m, 0, 9036108, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, c, d, j, e, k, l, f, n int32
	g = m.G0
	b = g - 48
	m.G0 = b
	if l2 != 1 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if h != 1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i == 4 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(l4) <= 1 {
		goto d
	}
	if uint32(c) <= 35 {
		goto e
	}
	f = 8590136
f:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l3 + l4 - 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	Fn378(m, d, l2, l3, 9304078, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
b:
	m.G0 = b + 48
	return
d:
	if uint32(c) <= 35 {
		goto g
	}
	e = 8590136
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn378(m, d, l2, l3, 9304177, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	goto b
g:
	j = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[10])))
	e = j
	goto h
c:
	return
e:
	l = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[10])))
	f = l
	goto f
}
func Fn1306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, c, n, o, p, q, d, e, r, s, t, u, f, g, v, w int32
	var x, y, z, A, b, B, C, h, D, i, E, F, G, j, H, I int32
	var J, k int32
	_ = x
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	if n == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 8 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	e = d << 2
	if e != 0 {
		goto f
	}
g:
	u = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	*(*int32)(unsafe.Add(a, uint32(l3)+44)) = u + d
a:
	f = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if f != 0 {
		goto h
	}
i:
	z = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == 8 {
		goto j
	}
k:
	j = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if j != 0 {
		goto l
	}
b:
	k = 1
m:
	m.G0 = c + 16
	return k
d:
	q = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	if q == 0 {
		goto a
	}
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	s = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	base.MemoryCopy(m, r+s<<2, t, e)
	goto g
h:
	g = l3 + 4192
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	v = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l3+4, c+12, g+f<<2)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto i
	}
n:
	return 0
j:
	b = l3 + 4
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if B == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(C) < uint32(h+3) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = D + h
	E = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(E)
	F = int32(*(*uint16)(unsafe.Add(a, _consts[12])))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 3
c:
	goto k
l:
	H = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	I = Fn1308(m, l0, l1, l2, j, l3+96, H, l4, l5)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto n
	}
	if I == 0 {
		k = 0
		goto m
	}
	goto b
	goto b
}
func Fn1354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, l, n, e, g, o, b, p, h, f, q, r, s, i, t int32
	var u, c, d, v, w, x int32
	var y, z, A, B int64
	j = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if j != 0 {
		goto c
	}
	e = 8527647
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		c = g
		d = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[13]))
	b = Fn9467(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 124554051584
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(h)
	y = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+37)) = B
	f = Fn1348(m, l0, h, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if r&64 != 0 {
		c = f
		d = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	i = s - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		c = f
		d = e
		goto a
	}
	Fn9443(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = u
	d = e
a:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	w = Fn12534(m, l1, c, d, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	return w
c:
	k = Fn1352(m, l0, 8527647, 5, 9213899, 29)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l2)+12))
		c = k
		d = n
		goto a
	}
b:
	return 0
}
func Fn1476(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, u, b, l, n, v, c, w, o, p, e, x, q, y, i, j int32
	var k, f, d, z, r, s, g, t, A, B, C, D int32
	h = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == h {
		c = h
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		c = h
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	c = v
b:
	if l1 < 0 {
		goto a
	}
	if c == 0 {
		goto a
	}
	Fn1458(m, b+8, l0, c, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o != 0 {
		i = o
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p != 0 {
		goto f
	}
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
h:
	m.G0 = b + 16
	return
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn1511(m, g, l2, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	Fn1459(m, l0, g, l1, l2)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto h
	}
c:
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < j {
		goto j
	}
	g = i
	t = j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if A == 1 {
		goto i
	}
	goto a
f:
	e = p
l:
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x == 1 {
		i = e
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if q != 0 {
		e = q
		goto l
	}
	goto g
j:
	k = i
	f = j
e:
	d = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if d == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z != 1 {
		k = d
		goto e
	}
	r = 1
	s = f - r
	if r < f {
		k = d
		f = s
		goto e
	}
	g = d
	t = s
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f - 1
	goto a
}
func Fn1822(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, o, b, p, q, k, l, e, c, g, f, d, n, h, r int32
	var s int32
	i = 0
	if l1&524 != 0 {
		goto b
	}
c:
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b = Fn9490(m, o&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if k != 0 {
		goto e
	}
	h = i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(h+b)+16)) = uint8(r)
	Fn11805(m, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
		goto c
	}
d:
	return
e:
	l = 16
	e = 0
	c = i
	g = e
g:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(g+(j+l)))))
	if base.B2i32(l1&8 != e)&base.B2i32(126 < uint32(f)) != 0 {
		d = c
		goto a
	}
	if base.B2i32(l1&4 == e)|base.B2i32(31 < uint32(f)) == 0 {
		d = c
		goto a
	}
	if base.B2i32(l1&512 == e)|base.B2i32(f != 96) == 0 {
		d = c
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c+(b+l)))) = uint8(f)
	d = c + 1
a:
	n = g + 1
	if uint32(n) < uint32(k) {
		c = d
		g = n
		goto g
	}
	h = d
	goto f
}
func Fn2024(m *base.Module, l0 float64, l1 float64) float64 {
	a := m.M
	var C, b, G, p, q, H, I, J, K, c, D, E, d, L, r, s float64
	var N, O, P, Q, e, f, R, t, u, S, T, U, V, g, x, F float64
	var h, W, v, w, X, Y, Z, aa, i, j float64
	var ab, k, y, ac, ad, l, z, ae, af, n, A, ag, ah, o, B, ai int32
	C = float64(0)
	if base.F64_lt(l0, float64(-3)) != 0 {
		j = C
		goto e
	}
	if base.F64_lt(l0, float64(0)) != 0 {
		goto f
	}
	if base.F64_lt(l0, float64(3)) == 0 {
		j = C
		goto e
	}
	if base.F64_ne(l0, float64(0)) != 0 {
		goto g
	}
	x = float64(1)
h:
	F = base.F64_div(l0, float64(3))
	if base.F64_eq(F, float64(0)) != 0 {
		j = x
		goto e
	}
	h = base.F64_mul(F, float64(3.141592653589793))
	ah = m.G0
	o = ah - 16
	m.G0 = o
	B = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if uint32(B) <= 1072243195 {
		goto i
	}
	if 2146435072 <= uint32(B) {
		goto j
	}
	ai = Fn27895(m, h, o)
	a = m.M
	v = *(*float64)(unsafe.Add(a, uint32(o)+8))
	w = *(*float64)(unsafe.Add(a, uint32(o)))
	switch ai&3 - 1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
	X = Fn27896(m, w, v, 1)
	a = m.M
	i = X
a:
	m.G0 = o + 16
	j = base.F64_mul(base.F64_div(i, h), x)
e:
	return j
f:
	b = base.F64_mul(l0, float64(-3.141592653589793))
	ab = m.G0
	k = ab - 16
	m.G0 = k
	y = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if uint32(y) <= 1072243195 {
		goto n
	}
	if 2146435072 <= uint32(y) {
		goto o
	}
	ac = Fn27895(m, b, k)
	a = m.M
	p = *(*float64)(unsafe.Add(a, uint32(k)+8))
	q = *(*float64)(unsafe.Add(a, uint32(k)))
	switch ac&3 - 1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
	H = Fn27896(m, q, p, 1)
	a = m.M
	c = H
b:
	m.G0 = k + 16
	D = base.F64_div(c, b)
	E = base.F64_div(l0, float64(-3))
	if base.F64_eq(E, float64(0)) != 0 {
		j = D
		goto e
	}
	d = base.F64_mul(E, float64(3.141592653589793))
	ad = m.G0
	l = ad - 16
	m.G0 = l
	z = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>32)) & 2147483647
	if uint32(z) <= 1072243195 {
		goto s
	}
	if 2146435072 <= uint32(z) {
		goto t
	}
	ae = Fn27895(m, d, l)
	a = m.M
	r = *(*float64)(unsafe.Add(a, uint32(l)+8))
	s = *(*float64)(unsafe.Add(a, uint32(l)))
	switch ae&3 - 1 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
	}
	N = Fn27896(m, s, r, 1)
	a = m.M
	e = N
c:
	m.G0 = l + 16
	return base.F64_mul(D, base.F64_div(e, d))
n:
	if uint32(y) < 1045430272 {
		c = b
		goto b
	}
	G = Fn27896(m, b, float64(0), 0)
	a = m.M
	c = G
	goto b
o:
	c = base.F64_sub(b, b)
	goto b
r:
	K = Fn27894(m, q, p)
	a = m.M
	c = base.F64_neg(K)
	goto b
q:
	J = Fn27896(m, q, p, 1)
	a = m.M
	c = base.F64_neg(J)
	goto b
p:
	I = Fn27894(m, q, p)
	a = m.M
	c = I
	goto b
s:
	if uint32(z) < 1045430272 {
		e = d
		goto c
	}
	L = Fn27896(m, d, float64(0), 0)
	a = m.M
	e = L
	goto c
t:
	e = base.F64_sub(d, d)
	goto c
w:
	Q = Fn27894(m, s, r)
	a = m.M
	e = base.F64_neg(Q)
	goto c
v:
	P = Fn27896(m, s, r, 1)
	a = m.M
	e = base.F64_neg(P)
	goto c
u:
	O = Fn27894(m, s, r)
	a = m.M
	e = O
	goto c
g:
	f = base.F64_mul(l0, float64(3.141592653589793))
	af = m.G0
	n = af - 16
	m.G0 = n
	A = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if uint32(A) <= 1072243195 {
		goto x
	}
	if 2146435072 <= uint32(A) {
		goto y
	}
	ag = Fn27895(m, f, n)
	a = m.M
	t = *(*float64)(unsafe.Add(a, uint32(n)+8))
	u = *(*float64)(unsafe.Add(a, uint32(n)))
	switch ag&3 - 1 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
	}
	S = Fn27896(m, u, t, 1)
	a = m.M
	g = S
d:
	m.G0 = n + 16
	x = base.F64_div(g, f)
	goto h
x:
	if uint32(A) < 1045430272 {
		g = f
		goto d
	}
	R = Fn27896(m, f, float64(0), 0)
	a = m.M
	g = R
	goto d
y:
	g = base.F64_sub(f, f)
	goto d
B:
	V = Fn27894(m, u, t)
	a = m.M
	g = base.F64_neg(V)
	goto d
A:
	U = Fn27896(m, u, t, 1)
	a = m.M
	g = base.F64_neg(U)
	goto d
z:
	T = Fn27894(m, u, t)
	a = m.M
	g = T
	goto d
i:
	if uint32(B) < 1045430272 {
		i = h
		goto a
	}
	W = Fn27896(m, h, float64(0), 0)
	a = m.M
	i = W
	goto a
j:
	i = base.F64_sub(h, h)
	goto a
m:
	aa = Fn27894(m, w, v)
	a = m.M
	i = base.F64_neg(aa)
	goto a
l:
	Z = Fn27896(m, w, v, 1)
	a = m.M
	i = base.F64_neg(Z)
	goto a
k:
	Y = Fn27894(m, w, v)
	a = m.M
	i = Y
	goto a
}
func Fn2130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, r, c, d, e, f, g, h, i, j, k, l, s, t, u, n int32
	var o, p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l4 < b {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l1)))
		if r+b <= l4 {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
			d = c + l3
			if base.B2i32(l3 < 0)^base.B2i32(d < c) != 0 {
				e = d>>31 ^ -2147483648
			} else {
				e = d
			}
			if e <= l3 {
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				g = f + l2
				if base.B2i32(l2 < 0)^base.B2i32(g < f) != 0 {
					h = g>>31 ^ -2147483648
				} else {
					h = g
				}
				if h <= l2 {
				} else {
					i = l3
					j = 0
					for {
						k = (l4 - b) * (c * f)
						l = l2
						for {
							s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
							t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
							u = int32(*(*uint8)(unsafe.Add(a, uint32(s+j*t+k))))
							if u != 0 {
								Fn2120(m, l0, l, i, l5)
								a = m.M
							} else {
							}
							n = 1
							o = l + n
							if h != o {
								k = k + n
								l = o
								continue
							}
							break
							break
						}
						p = 1
						q = j + p
						if q != e-l3 {
							i = i + p
							j = q
							continue
						}
						break
						break
					}
				}
			}
		}
	}
	return
}
func Fn2288(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, j, g, h, i, k int32
	var c int64
	d = 0
	base.MemoryFill(m, l0, d, int32(88))
	if l1 == d {
		goto a
	}
	b = Fn11258(m, l1, 8934631, 4)
	a = m.M
	if b == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if e == 10 {
		goto b
	}
	g = b
	h = e
c:
	if h&255 == 4 {
		goto d
	}
	i = 0
	Fn8929(m, i, 8192, 9213121, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
a:
	base.MemoryFill(m, l0, int32(0), int32(88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6983438078262162902
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 7046029288634856825
	return
d:
	c = int64(*(*int32)(unsafe.Add(a, uint32(g))))
	base.MemoryFill(m, l0, int32(0), int32(88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c - 4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c + 6983438078262162902
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c + 7046029288634856825
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	g = f + 8
	h = j
	goto c
e:
	return
}
func Fn2450(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, d, h, t, i, u, g, v, j, k, w, x, l, n, o, p int32
	var y, z, b, A, B, C, D, E, F, G, H, q, c, e, f, I int32
	var r, J int32
	s = m.G0
	d = s - 16
	m.G0 = d
	h = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != h {
		goto d
	}
	g = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 4 {
		goto e
	}
	k = 1
	w = Fn9553(m, g, d+12, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		goto f
	}
	l = k
	n = g
	o = 9
g:
	p = 0
	Fn9530(m, o, l, p, p, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
h:
	m.G0 = d + 16
	return
c:
	if uint32(b) <= 31 {
		goto i
	}
	if uint32(b+128) <= 8 {
		goto j
	}
	if uint32(b-65536) <= 34 {
		goto k
	}
	if uint32(b-65792) <= 32 {
		goto l
	}
	if uint32(b-66048) <= 13 {
		goto m
	}
	if uint32(b-66304) <= 21 {
		goto n
	}
	if uint32(b-66560) <= 8 {
		goto o
	}
	if b&-2 == 66816 {
		goto p
	}
	q = 9007263
q:
	c = q
a:
	e = Fn28022(m, c)
	a = m.M
	f = Fn9490(m, e&-8+24)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	r = f + 16
	if e != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(e+r))) = uint8(J)
	goto h
f:
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = z
	goto c
d:
	i = 1
	Fn9529(m, i, i)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		l = 0
		n = 0
		o = h
		goto g
	}
b:
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	b = j
	goto c
i:
	A = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[18])))
	c = A
	goto a
j:
	B = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[19])))
	c = B
	goto a
k:
	C = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[20])))
	c = C
	goto a
l:
	D = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[21])))
	c = D
	goto a
m:
	E = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[22])))
	c = E
	goto a
n:
	F = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[23])))
	c = F
	goto a
o:
	G = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[24])))
	c = G
	goto a
p:
	H = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[25])))
	q = H
	goto q
r:
	base.MemoryCopy(m, r, c, e)
	goto s
}
func Fn2457(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, r, b, s, j, t, c, u, v, k, w, x, l, y, d, z int32
	var A, n, B, C, o, p, q, e, f, g, h, D, E, F int32
	i = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 4 {
		goto e
	}
	c = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 4 {
		goto f
	}
	k = 1
	w = Fn9553(m, c, b+12, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	o = c
	p = k
	q = 9
g:
	e = o
	f = p
	g = q
	h = 0
c:
	Fn9530(m, g, f, 0, h, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
h:
	m.G0 = b + 16
	return
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn2455(m, l1, l0+16, E, l0+96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto h
e:
	j = 4
	Fn9529(m, j, j)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		e = i
		f = i
		g = 1
		h = 0
		goto c
	}
a:
	return
b:
	l = 9
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if y != 7 {
		goto i
	}
	d = l0 + 80
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if z == 4 {
		goto j
	}
	n = 3
	B = Fn9553(m, d, b+8, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto d
	}
	o = d
	p = n
	q = l
	goto g
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	goto b
i:
	e = l0 - -64
	f = 2
	g = l
	h = 6
	goto c
j:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	goto d
}
func Fn2572(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, o, b, p, f, q, g, r, d, s, t, h, i, u, j, k int32
	var l, n, v, e, w, x, y, z, A, B, C, D, E, F, G int32
	_ = F
	c = 0
	o = m.G0
	b = o - 80
	m.G0 = b
	Fn2376(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != f {
		goto c
	}
	d = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 6 {
		goto d
	}
	h = 1
	i = Fn9547(m, d, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if i != 0 {
		e = i
		goto b
	}
	j = d
	k = h
	l = 9
	n = 4
e:
	Fn9530(m, l, k, 0, n, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
f:
	m.G0 = b + 80
	return
a:
	return
b:
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24309316
	y = Fn2395(m, b+12, e+16, w, b+76)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto g
	}
	C = Fn24764(m, b+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2562(m, C, l1, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
h:
	F = Fn26714(m, b+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto f
c:
	g = 1
	Fn9529(m, g, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = c
	k = c
	l = f
	n = 0
	goto e
d:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	e = t
	goto b
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn2381(m, A, 9174817)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto h
}
func Fn2573(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, y, l, z, c, A, d, b, B, i, e, C, n, D, j, k int32
	var o, p, q, f, r, g, s, E, h, t, F, u, G, H, I, J int32
	var K, L, N, v, w, O, P int32
	Fn2376(m, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 1 {
		goto e
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[26]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B != 8 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		h = i
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if e == b {
		h = i
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if C&1 != 0 {
		goto f
	}
	q = e
g:
	f = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = base.B2i32(f == b)
	if f == b {
		g = r
		goto b
	}
	if f != 0 {
		q = f
		goto g
	}
	g = r
b:
	s = g
h:
	if s == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	h = E
d:
	t = h - 24
	F = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if F != 0 {
		goto i
	}
	u = 0
	Fn11878(m, u, 8906171, u)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		return
	}
a:
	return
e:
	l = 1
	Fn9529(m, l, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
i:
	N = *(*int32)(unsafe.Add(a, uint32(h-20)))
	v = 0
	w = Fn2444(m, N, t, v, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if w == 0 {
		goto j
	}
	Fn2562(m, w, l1, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return
c:
	H = *(*int32)(unsafe.Add(a, _consts[26]))
	if H == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, _consts[26]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Fn9530(m, 3, 1, K+16, 0, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return
f:
	n = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if n == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+288))
	j = D
	k = n - 1
m:
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	p = base.B2i32(o == b)
	if o == b {
		g = p
		goto b
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto m
	}
	g = p
	goto b
l:
	s = 0
	goto h
k:
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
}
func Fn2589(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, l, b, n, o, p, e, f, q, r, s, g, h, t, c, i int32
	var u, v, w, j, x, y, z, A, B, k int32
	d = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn2376(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	e = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if p == 8 {
		goto c
	}
	f = 0
d:
	q = Fn9566(m, o, f, 9067960, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	h = g - 16
	Fn2376(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if c == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	j = *(*int32)(unsafe.Add(a, uint32(w-8)))
	if j == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+44))
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto g
	}
	k = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
b:
	m.G0 = b + 32
	return
a:
	return
c:
	f = l0 + 16
	goto d
e:
	i = 0
	Fn11878(m, i, 8818437, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	Fn2382(m, h, 1, 8906241)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	k = 3
	goto h
}
func Fn2646(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, j, b, k, l, n, o, e, p, q, r, s, f, t, u, g int32
	var v, c, h, w, i, x, y int32
	d = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn2376(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if n == 8 {
		goto c
	}
	e = 0
d:
	p = Fn9566(m, l, e, 8719932, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 2 <= uint32(r) {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn2376(m, g-16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if c == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(i) <= 1 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 32
	return
a:
	return
c:
	e = l0 + 16
	goto d
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if s == 8 {
		goto i
	}
	f = 2
j:
	Fn9538(m, f, 9021447, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
i:
	f = 1
	goto j
f:
	h = 0
	Fn11878(m, h, 8622578, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	y = x&31 | i<<5
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(y)
	goto h
}
func Fn2877(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, c, j, k, l, a, n, e, o, p, q, d, f, r, s, g int32
	var h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	Fn2376(m, 0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = Fn2852(m, l0, c+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		goto c
	}
	a = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(a) <= 55295 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	if 1114111 < uint32(a) {
		d = 6052
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[29]))))
	q = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[30]))))
	d = a&31 + q<<2
a:
	f = 1
	r = int32(*(*uint16)(unsafe.Add(b, uint32(d<<(uint(f)%32))+uint32(_consts[30]))))
	s = *(*int32)(unsafe.Add(b, uint32(r<<2)+uint32(_consts[31])))
	if int32(uint32(s)>>8)&f != 0 {
		goto f
	}
	g = 2
g:
	h = g
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	m.G0 = c + 16
	return
b:
	return
c:
	h = 1
	goto h
d:
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[30]))))
	d = a&31 + n<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[30]))))
	d = a&31 + o<<2
	goto a
i:
	e = 640
	goto j
f:
	g = 3
	goto g
}
func Fn2878(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, d, j, k, l, a, n, e, o, p, q, c, f, r, g, h int32
	i = m.G0
	d = i - 16
	m.G0 = d
	Fn2376(m, 0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = Fn2852(m, l0, d+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		goto c
	}
	a = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(a) <= 55295 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	if 1114111 < uint32(a) {
		c = 3596
		goto a
	}
	if 919551 < uint32(a) {
		c = 13540
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[32]))))
	q = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[33]))))
	c = a&31 + q<<2
a:
	f = 1
	r = int32(*(*uint16)(unsafe.Add(b, uint32(c<<(uint(f)%32))+uint32(_consts[33]))))
	if r&3 == f {
		goto f
	}
	g = 2
g:
	h = g
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	m.G0 = d + 16
	return
b:
	return
c:
	h = 1
	goto h
d:
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[33]))))
	c = a&31 + n<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[33]))))
	c = a&31 + o<<2
	goto a
i:
	e = 640
	goto j
f:
	g = 3
	goto g
}
func Fn2879(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, d, i, j, k, a, l, e, n, o, p, c, q, f, g int32
	h = m.G0
	d = h - 16
	m.G0 = d
	Fn2376(m, 0)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = Fn2852(m, l0, d+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == -1 {
		goto c
	}
	a = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(a) <= 55295 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	if 1114111 < uint32(a) {
		c = 3596
		goto a
	}
	if 919551 < uint32(a) {
		c = 13540
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[32]))))
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+o<<1)+uint32(_consts[33]))))
	c = a&31 + p<<2
a:
	q = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[33]))))
	if q&3 == 2 {
		goto f
	}
	f = 2
g:
	g = f
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
	m.G0 = d + 16
	return
b:
	return
c:
	g = 1
	goto h
d:
	l = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[33]))))
	c = a&31 + l<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[33]))))
	c = a&31 + n<<2
	goto a
i:
	e = 640
	goto j
f:
	f = 3
	goto g
}
func Fn3060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, e, f, j, k, l, b, n, o, p, q, r, s, t, u, c int32
	var v, w, x, y, z, A, B, C, D, E, F, d, G, H, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if i != 18 {
		goto d
	}
	Fn3072(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = Fn3071(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	switch r - 1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	case 17:
		goto h
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 12
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+51)) = uint8(g)
	h = g
i:
	return h
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	k = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	return 1
a:
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+52))
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = p
	return 1
b:
	switch d {
	case 0:
		h = 1
		goto i
	default:
		goto c
	case 2:
		goto j
	}
g:
	E = Fn3063(m, l0, b, 2141)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = E
	goto b
h:
	Fn3072(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = Fn3071(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+56))
	switch z - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
		goto c
	}
f:
	s = Fn3059(m, l0, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
	goto b
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+52))
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = x
	return 1
m:
	C = Fn3062(m, l0, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = C
	goto b
l:
	A = Fn3061(m, l0, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = A
	goto b
j:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	return 1
}
func Fn3112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, c, o, e, p, f, q, r, s, g, h, t, u, b, i, v int32
	var j, k, l int32
	var d int64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if n == 2 {
		goto c
	}
	l = 0
d:
	return l
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(c) <= uint32(o) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if e == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	f = p - 4
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if q != 24 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e - 1
a:
	Fn3072(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(s) <= uint32(g+52) {
		goto e
	}
	b = g
f:
	i = b + 52
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 2146
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2147
	k = i
g:
	l = k
	goto d
b:
	return 0
e:
	h = Fn3113(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = h
	if h != 0 {
		k = 0
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = u
	goto f
}
func Fn3488(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, h, b, e, i, j, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d != 0 {
		goto b
	}
a:
	g = 0
c:
	return g
b:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	b = h
	e = d
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	switch j - 31 {
	case 0, 13, 22, 70, 82, 111, 112, 114, 123, 124, 125, 126, 148, 149, 153, 154, 155, 158:
		g = 1
		goto c
	default:
	}
	f = e - 1
	if f != 0 {
		b = b + 4
		e = f
		goto d
	}
	goto a
	goto a
}
func Fn3507(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, c, e, f, g, r, s, t, h, i, u, j, b, v, w int32
	var x, y, z, k, l, n, o, A, p, B, C, D int32
	q = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if q != 84 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if d != 0 {
		goto f
	}
g:
	r = Fn3508(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	return r
c:
	Fn3472(m, l0, l1, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	j = *(*int32)(unsafe.Add(a, uint32(u+i<<2-4)))
	if j == 0 {
		goto a
	}
	b = j
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 3 {
		goto i
	}
j:
	x = Fn3473(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z == 2 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l - 1
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(A+o<<2-4)))
	if p != 0 {
		b = p
		goto h
	}
a:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	return C
f:
	c = d
k:
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if e == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if 29 < uint32(f) {
		goto e
	}
	if int32(1)<<(uint(f)%32)&536872000 != 0 {
		goto c
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if g != 0 {
		c = g
		goto k
	}
	goto g
b:
	return 0
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(w-128) < 5 {
		goto a
	}
	goto j
	goto d
}
func Fn3637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, l, g, n, e, f, o, h, i, j, b, c, p, k, q, r int32
	var s, t, u, v int32
	if l2 != 0 {
		goto c
	}
d:
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	return l
a:
	g = l0 + 16
	n = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	e = n & 7
	if e != 0 {
		goto e
	}
	u = Fn3631(m, g, d, l1, l2, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	return u
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l3 == 22405776 {
		goto a
	}
	if uint32(l1) < uint32(d) {
		goto a
	}
	goto d
e:
	f = e * l1
	if uint32(d) <= uint32(f) {
		goto f
	}
	h = f + g
	i = e * l2
	j = d - f
	if uint32(i) < uint32(j) {
		goto g
	}
	b = j
h:
	if 2 <= uint32(b) {
		goto i
	}
	if b == 0 {
		goto j
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	t = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[34])))
	return t
f:
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	return o
g:
	b = i
	goto h
i:
	c = Fn9493(m, b, 1, 24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	k = c + 16
	if b != 0 {
		goto k
	}
l:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(k+b))) = uint8(q)
	return c
b:
	return 0
k:
	base.MemoryCopy(m, k, h, b)
	goto l
j:
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	return r
}
func Fn3944(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, b int32
	c = *(*int32)(unsafe.Add(a, _consts[35]))
	if l0 == c {
		return 22738924
	}
	d = *(*int32)(unsafe.Add(a, _consts[36]))
	if l0 == d {
		return 22738812
	}
	e = *(*int32)(unsafe.Add(a, _consts[37]))
	if l0 == e {
		return 22738840
	}
	f = *(*int32)(unsafe.Add(a, _consts[38]))
	if l0 == f {
		return 22738952
	}
	g = *(*int32)(unsafe.Add(a, _consts[39]))
	if l0 == g {
		return 22738980
	}
	h = *(*int32)(unsafe.Add(a, _consts[40]))
	if l0 == h {
		return 22738784
	}
	i = *(*int32)(unsafe.Add(a, _consts[41]))
	if l0 == i {
		return 22738756
	}
	j = *(*int32)(unsafe.Add(a, _consts[42]))
	if l0 == j {
		return 22738896
	}
	k = *(*int32)(unsafe.Add(a, _consts[43]))
	if l0 == k {
		return 22739064
	}
	l = *(*int32)(unsafe.Add(a, _consts[44]))
	if l0 == l {
		return 22739008
	}
	n = *(*int32)(unsafe.Add(a, _consts[45]))
	if l0 == n {
		return 22739036
	}
	o = 22738868
	p = *(*int32)(unsafe.Add(a, _consts[46]))
	if p == l0 {
		b = o
	} else {
		b = 0
	}
	return b
}
func Fn4193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, n, o, f, b, g, p, q, r, c, h, s, t, u, v, w int32
	var i, d, x, j, k, l, y, z int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(e) <= uint32(n) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	f = e - o
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	b = l3 + f
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(g) <= uint32(p) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g - q
	Fn4192(m, b, l1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(d) <= uint32(x) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	k = d - j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if d != j {
		goto g
	}
	l = 0
h:
	Fn4183(m, l, l1, l2, l3, 3171)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	Fn4196(m, b+28, l1, l2, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	return
a:
	return
e:
	h = *(*int32)(unsafe.Add(a, _consts[47]))
	s = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if uint32(c) < uint32(s) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+132))
	if uint32(t) <= uint32(c) {
		goto d
	}
	u = Fn4181(m, c, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = u
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	goto f
d:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	i = c - w
	goto i
g:
	l = l3 + k
	goto h
}
func Fn4319(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, g, w, h, x, e, y, i, j, z, A, k, l, n, o int32
	var B, C, f, p, q, r, s, D, E, t, c, d, F, u, G int32
	v = m.G0
	b = v - 16
	m.G0 = b
	g = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != g {
		goto c
	}
	e = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 4 {
		goto d
	}
	j = 1
	z = Fn9553(m, e, b+12, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto e
	}
	k = j
	l = e
	n = 9
f:
	o = 0
	Fn9530(m, n, k, o, o, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
g:
	m.G0 = b + 16
	return
b:
	p = *(*int32)(unsafe.Add(a, _consts[48]))
	if p == 0 {
		goto h
	}
	r = p
i:
	if uint32(f) <= 76 {
		goto j
	}
	s = 0
k:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[49]))))
	E = *(*int32)(unsafe.Add(a, uint32(r)+20))
	t = Fn27883(m, D+24459168, E)
	a = m.M
	c = Fn28022(m, t)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	u = d + 16
	if c != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(c+u))) = uint8(G)
	goto g
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = C
	goto b
c:
	h = 1
	Fn9529(m, h, h)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		k = 0
		l = 0
		n = g
		goto f
	}
a:
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	f = i
	goto b
h:
	q = 25711880
	*(*int32)(unsafe.Add(a, _consts[48])) = q
	r = q
	goto i
j:
	s = f
	goto k
l:
	base.MemoryCopy(m, u, t, c)
	goto m
}
func Fn4358(m *base.Module, l0 int32) {
	a := m.M
	var j, k, b, l, c, d, e, n, f, o, p, q, r, g, s, t int32
	var u, v, w, x, y, h, i, z, A, B, C int32
	_ = s
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if b != 0 {
		goto e
	}
f:
	C = m.G0
	m.G0 = C + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if e&1 != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if f != 0 {
		goto i
	}
	if e&16 == 0 {
		goto a
	}
	g = d
j:
	s = m.T0[g].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	v = u & 239
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(v)
a:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if w&1 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 2 < uint32(x) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if i == 0 {
		goto c
	}
	m.T0[i].(func(*base.Module, int32))(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
c:
	Fn11604(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	Fn4360(m, b, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto f
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 2 < uint32(n) {
		goto a
	}
	goto h
i:
	o = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+24))
	g = r
	goto j
b:
	return
}
func Fn4929(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, e, q, f, r, d, s, g, h, t, u, i, j, k, l int32
	var v, w, n, x, c, y, z, o, A, B, C, D int32
	p = m.G0
	b = p - 16
	m.G0 = b
	e = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != e {
		goto d
	}
	d = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 4 {
		goto e
	}
	h = 1
	t = Fn9553(m, d, b+12, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	i = h
	j = d
	k = 9
g:
	l = 0
	Fn9530(m, k, i, l, l, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	x = m.G0
	c = x - 16
	m.G0 = c
	y = Fn12065(m, 3, n, 0, c+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = y
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.G0 = c + 16
	if o == 0 {
		goto h
	}
	B = Fn11261(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	Fn4928(m, o, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = w
	goto c
d:
	f = 1
	Fn9529(m, f, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		i = 0
		j = 0
		k = e
		goto g
	}
a:
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	n = g
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	A = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[51])) = A
	goto b
}
func Fn4931(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, g, h, c, i, j, k, l, n, o, d, p, q, e, r, s int32
	var f, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto b
	}
	Fn9578(m, l1, 8827883, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		goto d
	}
	Fn9578(m, l1, 8876866, 6)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn9577(m, l1, 8890990, 3, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn9577(m, l1, 8893322, 3, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto f
	}
	Fn9578(m, l1, 8523663, 5)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e != 0 {
		goto h
	}
	Fn9578(m, l1, 8594873, 3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f != 0 {
		goto j
	}
	Fn9578(m, l1, 8711628, 5)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return
b:
	Fn9582(m, l1, 8827883, 4, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto c
	}
a:
	return
d:
	Fn9582(m, l1, 8876866, 6, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto e
f:
	Fn9582(m, l1, 8523663, 5, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto g
h:
	Fn9582(m, l1, 8594873, 3, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto i
j:
	Fn9582(m, l1, 8711628, 5, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
}
func Fn5246(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, f, b, o, p, q, g, h, r, s, i, t, u, e, v, w int32
	var x, j, c, k, y, l, z, d int32
	_ = w
	n = m.G0
	f = 16
	b = n - f
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	g = 2
	if p == 8 {
		goto d
	}
	h = 0
e:
	r = Fn9566(m, o, h, 9069318, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		d = g
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if t == 8 {
		goto f
	}
g:
	v = *(*int32)(unsafe.Add(a, _consts[53]))
	w = Fn9987(m, v, 8413250, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = g
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	m.G0 = b + 16
	return
d:
	h = l0 + f
	goto e
a:
	return
h:
	j = 3
	c = *(*int32)(unsafe.Add(a, uint32(e)+148))
	if c == 0 {
		d = j
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k&64 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	l = y - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto c
	}
	if k&128 != 0 {
		goto i
	}
	Fn9443(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = 0
	d = j
	goto b
f:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	e = *(*int32)(unsafe.Add(a, uint32(u-8)))
	if e != 0 {
		goto h
	}
	goto g
i:
	Fn28045(m, c)
	a = m.M
	goto c
}
func Fn5390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, b int32
	var s, t, u, v, w int32
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c != 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if e != 0 {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g != 0 {
		goto j
	}
k:
	i = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	switch i - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if l == 0 {
		goto c
	}
	Fn5446(m, l1, 9024139, 5)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn5481(m, l1, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if q != 1 {
		goto c
	}
	Fn5446(m, l1, 9010097, 3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	b = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if b == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if s == 0 {
		goto d
	}
	if b == 1 {
		goto n
	}
	Fn5446(m, l1, 9021118, 9)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	Fn5486(m, l1, v, l0, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	return
f:
	Fn5446(m, l1, 9119996, 9)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		goto g
	}
a:
	return
h:
	Fn5446(m, l1, 9021109, 8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	goto i
j:
	Fn5446(m, l1, 9092669, 8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto k
m:
	Fn5446(m, l1, 9127435, 4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
l:
	Fn5446(m, l1, 9127513, 3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
n:
	Fn5446(m, l1, 9108265, 5)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, b, D, E, F, j, G, k, f, H, l, I, J, K, L, N int32
	var d, c, g, n, o, p, O, q, r, s, t, u, h, v, w, x int32
	var y, P, z, i, A, Q, R, S, B, e int32
	_ = R
	C = m.G0
	b = C - 272
	m.G0 = b
	D = Fn5448(m, l0, 1, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = Fn9246(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 255
	f = j & k
	if f != k {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_extend8_s(j)
	l = f - 36
	if 22 < uint32(l) {
		goto c
	}
	if int32(1)<<(uint(l)%32)&4194369 == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = Fn9249(m, I, b, 255, b+268)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	N = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = L + N
	d = b
e:
	c = d + 1
	g = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	n = g & 255
	if n == 32 {
		d = c
		goto e
	}
	if 4294967290 < uint32(g-14) {
		d = c
		goto e
	}
	o = 1
	switch n - 43 {
	case 0:
		p = o
		goto f
	default:
	case 2:
		goto j
	}
	q = c - 1
	r = g
	s = o
k:
	t = 0
	u = r - 48
	if uint32(u) <= 9 {
		goto l
	}
	i = t
m:
	if s != 0 {
		goto n
	}
	A = i
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	e = 0
b:
	m.G0 = b + 272
	return e
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	e = -1
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = H + 1
	goto i
p:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	e = B
	goto b
d:
	e = -1
	goto b
c:
	if f != 255 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, _consts[53]))
	R = Fn9987(m, Q, 8484628, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
f:
	O = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	q = c
	r = O
	s = p
	goto k
j:
	p = 0
	goto f
l:
	h = q + 1
	v = u
	w = t
q:
	x = 10
	y = w*x - v
	P = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	z = P - 48
	if uint32(z) < uint32(x) {
		h = h + 1
		v = z
		w = y
		goto q
	}
	i = y
	goto m
n:
	A = 0 - i
	goto o
}
func Fn5498(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, r, i, s, k, z, e, A, t, B, l, C, D, f, E int32
	var F, c, u, v, G, d, n, H, I, o, J, K, L, N, O, P int32
	var Q, w, j, p, R, g, S, x, T, q, U, V, h int32
	var W float64
	y = m.G0
	b = y - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	r = 9300121
	i = b + 12
	if l0 != 0 {
		k = l0
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if s != 0 {
		k = s
		goto e
	}
	f = 0
b:
	if f != 0 {
		goto f
	}
g:
	m.G0 = b + 16
	return
e:
	z = Fn28029(m, k, r)
	a = m.M
	e = z + k
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if A == 0 {
		goto h
	}
	B = Fn28017(m, e, r)
	a = m.M
	l = B + e
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if C != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	f = e
	goto b
h:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	f = t
	goto b
i:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(i))) = l + 1
	f = e
	goto b
f:
	E = Fn11261(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	c = f
j:
	u = 61
	v = Fn28014(m, c, u)
	a = m.M
	G = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if G == u {
		goto k
	}
	d = 0
l:
	if d != 0 {
		goto m
	}
	Fn9597(m, l1, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	w = 9300121
	j = b + 12
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	if p != 0 {
		goto n
	}
	h = 0
d:
	if h != 0 {
		c = h
		goto j
	}
	goto g
a:
	return
k:
	d = v
	goto l
m:
	n = d + 1
	H = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if 57 < H {
		goto o
	}
	I = Fn28022(m, n)
	a = m.M
	o = 0
	J = Fn11638(m, n, I, b+8, b, o, o, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	switch J - 4 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
o:
	Fn9582(m, l1, c, d-c, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
q:
	W = *(*float64)(unsafe.Add(a, uint32(b)))
	Fn9580(m, l1, c, d-c, W)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
p:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9577(m, l1, c, d-c, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
n:
	R = Fn28029(m, p, w)
	a = m.M
	g = R + p
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if S == 0 {
		goto r
	}
	T = Fn28017(m, g, w)
	a = m.M
	q = T + g
	U = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if U != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	h = g
	goto d
r:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	h = x
	goto d
s:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(j))) = q + 1
	h = g
	goto d
}
func Fn5528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, h, i, d, j, k, l, n, o, p, q, r, s, t, u int32
	var e, v, f, w, x, y, z, c int32
	var A int64
	_ = s
	g = m.G0
	b = g - 32
	m.G0 = b
	h = Fn5461(m, l2, b+12)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != -1 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+158)))
	if j != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
e:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if p == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	s = Fn11309(m, r, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = 0
d:
	m.G0 = b + 32
	return c
b:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if y == 0 {
		goto g
	}
	Fn9593(m, l3, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
h:
	c = -1
	goto d
a:
	return 0
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if u == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	f = v - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11804(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
c:
	k = Fn11261(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	n = Fn5527(m, l2, d, b+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n < 0 {
		goto i
	}
	goto e
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	A = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = A
	c = 0
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto h
}
func Fn5537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, h, i, d, j, k, l, n, o, p, q, r, s, t, u int32
	var v, e, w, f, x, y, z, A, c int32
	var B int64
	_, _ = l, t
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	h = Fn5461(m, l2, b+28)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h < 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if d < 0 {
		goto d
	}
	o = Fn5536(m, l2, b+8, base.I64_extend_i32_u(d), l4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if v == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	f = w - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn11804(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if z == 0 {
		goto f
	}
	Fn9593(m, l3, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	c = -1
b:
	m.G0 = b + 32
	return c
a:
	return 0
d:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if j == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = Fn11309(m, k, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	c = 0
	goto b
e:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if q == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	t = Fn11309(m, s, b+8)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = 0
	goto b
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	B = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = B
	c = 0
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
}
func Fn5552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, c, n, o, f, d, p, q, r, s, t int32
	var g, u, v, w, x, y, e int32
	var z float64
	var A int64
	_ = x
	h = m.G0
	b = h - 32
	m.G0 = b
	i = Fn5461(m, l2, b+28)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i < 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c <= 0 {
		goto d
	}
	n = Fn11264(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	f = c
e:
	d = Fn5463(m, l2, b+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	z = Fn27993(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn9595(m, b+8, z)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
g:
	g = f - 1
	if g != 0 {
		f = g
		goto e
	}
h:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if u == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	x = Fn11309(m, w, b+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
j:
	e = 0
b:
	m.G0 = b + 32
	return e
a:
	return 0
c:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if k == 0 {
		goto k
	}
	Fn9593(m, l3, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = -1
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	e = -1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23161624
	goto h
f:
	Fn9593(m, b+8, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto g
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	A = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = A
	goto j
}
func Fn5563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, R, c, S, T, t, U, b, u, v, w, f, g, x, V, y int32
	var W, z, h, A, i, X, j, B, C, k, l, D, Y, E, Z, F int32
	var n, G, o, aa, H, I, J, p, q, K, ab, L, ac, N, r, O int32
	var s, e, P, ad, Q, ae int32
	d = Fn11258(m, l0, l1, l2)
	a = m.M
	if d == 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if R == 6 {
		goto h
	}
	t = Fn11655(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	if t == 0 {
		goto a
	}
	b = t
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if u == 4 {
		goto i
	}
	j = u
j:
	if j == 3 {
		goto k
	}
	H = j
l:
	if H != 1 {
		e = 0
		goto b
	}
	I = b + 16
	J = 9207755
	if I == J {
		goto m
	}
	p = I
	q = J
	K = 1
n:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[54]))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[54]))))
	if L == N {
		goto o
	}
	s = L - N
e:
	e = base.B2i32(s == 0)
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if P&64 != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = ad - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		goto a
	}
	if P&128 != 0 {
		goto p
	}
	Fn9443(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
a:
	return
h:
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if S&64 != 0 {
		b = c
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
	b = c
	goto d
c:
	return
i:
	v = b + 16
	w = 8780740
	if v == w {
		goto q
	}
	f = v
	g = w
	x = 4
r:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[54]))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[54]))))
	if y == z {
		goto s
	}
	i = y - z
f:
	if i == 0 {
		e = 1
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = X
	goto j
q:
	i = 0
	goto f
t:
	i = 0
	goto f
s:
	h = 1
	A = x - h
	if A != 0 {
		f = f + h
		g = g + h
		x = A
		goto r
	}
	goto t
k:
	B = b + 16
	C = 8537989
	if B == C {
		goto u
	}
	k = B
	l = C
	D = 3
v:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[54]))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[54]))))
	if E == F {
		goto w
	}
	o = E - F
g:
	if o == 0 {
		e = 1
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = aa
	goto l
u:
	o = 0
	goto g
x:
	o = 0
	goto g
w:
	n = 1
	G = D - n
	if G != 0 {
		k = k + n
		l = l + n
		D = G
		goto v
	}
	goto x
m:
	s = 0
	goto e
y:
	s = 0
	goto e
o:
	r = 1
	O = K - r
	if O != 0 {
		p = p + r
		q = q + r
		K = O
		goto n
	}
	goto y
p:
	Fn28045(m, b)
	a = m.M
	return
}
func Fn5948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, e, i, j, k, l, n, o, p, c, q, d, r, f, s int32
	var t, u, v, w int32
	var g, x, y int64
	_ = v
	h = m.G0
	b = h - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[55])))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+158)))
	*(*uint8)(unsafe.Add(a, uint32(e)+158)) = uint8(j)
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	k = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[56])))
	if k == 42 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o)+120)))
	if p != 1 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[58])))
	v = Fn11308(m, u, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[57])))
	l = Fn5513(m, b, e, x, base.B2i32(l3 != 0))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if 0 <= l {
		goto e
	}
	goto d
a:
	return
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 10 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if f&65280 != 0 {
		goto h
	}
i:
	Fn11805(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
g:
	y = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
h:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
	goto i
}
func Fn6018(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, d, o, f, p, q, g, r, s, t, h, b, u, i, v int32
	var w, x, e, j, c, y, z, k int32
	_ = w
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if o == 0 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d-24))))
	if s == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d-32)))
	h = t + 48
	if h == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if b == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if u&268435456 != 0 {
		goto e
	}
	i = 25551368
f:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = Fn9574(m, l1, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(e-16))) = b
	*(*int32)(unsafe.Add(a, uint32(e-12))) = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = c
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if y&64 != 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
	k = 262
h:
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = k
a:
	return
c:
	Fn9528(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
b:
	return
d:
	f = *(*int32)(unsafe.Add(a, _consts[59]))
	if f != 0 {
		goto i
	}
j:
	g = 0
	Fn11878(m, g, 8491231, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	return
i:
	p = *(*int32)(unsafe.Add(a, uint32(f)+16))
	q = *(*int32)(unsafe.Add(a, _consts[60]))
	if p == q {
		goto a
	}
	goto j
e:
	i = 25551364
	goto f
g:
	k = 6
	goto h
}
func Fn6032(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, l, b, g, n, o, h, p, q, r, s, t, d, u, v int32
	var e, w, c, x, i, y, f, z, A int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if b == 0 {
		goto f
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if q != 2 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto b
	}
	s = Fn11261(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d&1 != 0 {
		goto g
	}
	e = d
h:
	if e != 0 {
		f = e
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = Fn11286(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i&1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	f = c
c:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11328(m, z, f, 1894)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
e:
	Fn9528(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
d:
	return
f:
	g = *(*int32)(unsafe.Add(a, _consts[59]))
	if g != 0 {
		goto j
	}
k:
	h = 0
	Fn11878(m, h, 8491231, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return
j:
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o = *(*int32)(unsafe.Add(a, _consts[60]))
	if n == o {
		goto d
	}
	goto k
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
	goto d
g:
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*int32)(unsafe.Add(a, uint32(u+d)))
	e = v
	goto h
i:
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(y+i))) = c
	f = c
	goto c
}
func Fn6149(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, C, g, h, o, D, E, p, F, q, c, r, G int32
	var H, i, j, I, s, k, t, d, e, J, u, K, L, v, l, w int32
	var n, f, x, N, O, P, y, Q, R, S, T, U int32
	_ = G
	z = m.G0
	b = z - 16
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	B = Fn9565(m, A, 9053415, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == -1 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g-16)))
	if h == 0 {
		goto h
	}
	q = h + 88
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r == 0 {
		goto i
	}
	i = r
j:
	j = *(*int32)(unsafe.Add(a, uint32(q)+16))
	I = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = *(*int32)(unsafe.Add(a, uint32(j+(I|i)<<2)))
	if s == -1 {
		goto k
	}
	k = s + j
	t = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if t == c {
		n = k
		goto d
	}
	d = k
	e = t
l:
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if J != i {
		goto c
	}
	if e == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u != K {
		goto c
	}
	L = Fn28009(m, e+16, c+16, u)
	a = m.M
	if L == 0 {
		n = d
		goto d
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v == -1 {
		goto m
	}
	l = v + j
	w = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if w != c {
		d = l
		e = w
		goto l
	}
	n = l
d:
	f = n
e:
	if f == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if N&4 != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
a:
	m.G0 = b + 16
	return
b:
	return
h:
	o = *(*int32)(unsafe.Add(a, _consts[59]))
	if o != 0 {
		goto p
	}
q:
	p = 0
	Fn11878(m, p, 8491231, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
p:
	D = *(*int32)(unsafe.Add(a, uint32(o)+16))
	E = *(*int32)(unsafe.Add(a, _consts[60]))
	if D == E {
		goto a
	}
	goto q
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g-24))))
	if P == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(g-32)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*int32)(unsafe.Add(a, uint32(y)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+40))
	T = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, y, Q, 2, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
i:
	G = Fn11774(m, c)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = H
	goto j
k:
	f = 0
	goto e
m:
	f = 0
	goto e
n:
	O = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if O != h {
		goto f
	}
	goto o
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
}
func Fn6158(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, d, c, f, o, p, g, q, r, h, s, t, u int32
	var v, w, i, x, y, e, z, A, B, j, C int32
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if c == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r&268435539 != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if h != 0 {
		goto f
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d-24))))
	if t != 0 {
		goto g
	}
	x = Fn9574(m, b, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = z | 256
	A = *(*int32)(unsafe.Add(a, uint32(e)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if B != 0 {
		goto h
	}
	j = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	Fn11805(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
c:
	Fn9528(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto a
	}
b:
	return
d:
	f = *(*int32)(unsafe.Add(a, _consts[59]))
	if f != 0 {
		goto j
	}
k:
	g = 0
	Fn11878(m, g, 8491231, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
j:
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = *(*int32)(unsafe.Add(a, _consts[60]))
	if o == p {
		goto a
	}
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s&1 | 2
	goto a
g:
	u = *(*int32)(unsafe.Add(a, uint32(d-32)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w != 0 {
		goto l
	}
	i = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	goto a
l:
	i = 3
	goto m
h:
	j = 3
	goto i
}
func Fn6188(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, o, d, f, p, q, g, r, s, e, t, u, v, h, i int32
	var j, b, c, w, k, x int32
	_ = u
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(o-16)))
	if d == 0 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if s != 1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+324))
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[61]))
	u = Fn9574(m, l1, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(h-16))) = e
	*(*int64)(unsafe.Add(a, uint32(h-12))) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b = Fn28022(m, j)
	a = m.M
	c = Fn9490(m, b&-8+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	k = c + 16
	if b != 0 {
		goto e
	}
f:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(b+k))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = c
a:
	return
c:
	Fn9528(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
b:
	return
d:
	f = *(*int32)(unsafe.Add(a, _consts[59]))
	if f != 0 {
		goto g
	}
h:
	g = 0
	Fn11878(m, g, 8491231, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	return
g:
	p = *(*int32)(unsafe.Add(a, uint32(f)+16))
	q = *(*int32)(unsafe.Add(a, _consts[60]))
	if p == q {
		goto a
	}
	goto h
e:
	base.MemoryCopy(m, k, j, b)
	goto f
}
func Fn6275(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, d, c, e, n, o, p, q, r, s, t, u, v int32
	var f, g, h, w, i, x, y, z, A, B, C int32
	_, _ = t, B
	j = m.G0
	b = j - 32
	m.G0 = b
	Fn6110(m, l0, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[59]))
	if l != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if c == 0 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if o&64 != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+32))
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	s = *(*int32)(unsafe.Add(a, _consts[60]))
	t = Fn10008(m, s, 0, 8801883, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	v = *(*int32)(unsafe.Add(a, _consts[59]))
	if v != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f-16)))
	if g == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+24))
	x = *(*int32)(unsafe.Add(a, uint32(i)+308))
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+32))
	z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	A = *(*int32)(unsafe.Add(a, _consts[60]))
	B = Fn10008(m, A, 0, 8801843, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
d:
	e = 0
	Fn11878(m, e, 8491231, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
e:
	h = 0
	Fn11878(m, h, 8491231, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6277(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, n, x, c, y, d, b, z, e, A, f, B, o, C, i, j int32
	var p, q, r, g, s, h, t, D, k, E, F, G, u, v, H, I int32
	var l, J, K int32
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 1 {
		goto e
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[62]))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 8 {
		goto f
	}
	k = b
g:
	if k == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn9530(m, 3, 1, F+16, 0, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
e:
	n = 1
	Fn9529(m, n, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return
	}
a:
	return
b:
	u = e - 32
	v = e - 12
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if H != 0 {
		goto i
	}
d:
	*(*int32)(unsafe.Add(a, uint32(e-8))) = 3
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
	*(*int32)(unsafe.Add(a, uint32(e-24))) = 776
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	K = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(v))) = K
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if f == b {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if B&1 != 0 {
		goto j
	}
	r = f
k:
	g = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(g == b)
	if g == b {
		h = s
		goto c
	}
	if g != 0 {
		r = g
		goto k
	}
	h = s
c:
	t = h
l:
	if t != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[62]))
	k = D
	goto g
j:
	o = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if o == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+288))
	i = C
	j = o - 1
n:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = base.B2i32(p == b)
	if p == b {
		h = q
		goto c
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto n
	}
	h = q
	goto c
m:
	t = 0
	goto l
h:
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
i:
	Fn11805(m, u)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6306(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, d, p, e, f, q, r, g, s, h, t, u int32
	var i, v, c, w, x, y, z, A, B, j int32
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[63]))
	if o != 2 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[64]))
	if e == 0 {
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if r == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+28))
	c = m.T0[v].(func(*base.Module, int32) int32)(m, 25551652)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if B&64 != 0 {
		goto i
	}
	j = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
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
	d = 0
	Fn11878(m, d, 8776714, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	f = 0
	Fn11878(m, f, 8604912, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	g = 0
	Fn8929(m, g, 2, 9257007, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = Fn6310(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	u = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if u&64 != 0 {
		goto k
	}
	i = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	goto b
k:
	i = 6
	goto l
g:
	x = *(*int32)(unsafe.Add(a, _consts[66]))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	z = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 16
	Fn11878(m, 0, 9235506, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto h
i:
	j = 6
	goto j
}
func Fn6310(m *base.Module) int32 {
	a := m.M
	var h, x, d, y, z, A, e, b, B, k, l, f, c, i, n, j int32
	var g, C, o, p, q, r, D, s, t, u, v, E, w int32
	h = 0
	x = m.G0
	d = x - 256
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, _consts[68]))
	z = Fn4941(m, d, y, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != -1 {
		goto b
	}
	w = h
c:
	m.G0 = d + 256
	return w
a:
	return 0
b:
	e = *(*int32)(unsafe.Add(a, _consts[68]))
	b = Fn9490(m, e&-8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	k = b + 16
	if e != 0 {
		goto d
	}
	v = k
e:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(E)
	w = b
	goto c
d:
	l = -1
	f = int32(*(*int8)(unsafe.Add(a, _consts[69])))
	c = h
	i = h
	n = e
	j = k
	g = d
f:
	if c < f {
		goto g
	}
	o = c
	p = i
	q = g
h:
	r = p & 65535
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r&int32(int64(l<<(uint(f)%32))^int64(l)))+uint32(_consts[70]))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(D)
	s = 1
	t = j + s
	u = n - s
	if u != 0 {
		c = o - f
		i = int32(uint32(r) >> (uint(f) % 32))
		n = u
		j = t
		g = q
		goto f
	}
	v = t
	goto e
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	o = c + 8
	p = int32(int64(i) | int64(C<<(uint(c)%32)))
	q = g + 1
	goto h
}
func Fn6380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, e, b, j, f, k, l, n, o, p, d, q, r, g, s, h int32
	var t, c int32
	i = m.G0
	e = 16
	b = i - e
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if l5 != e {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if j&1 == 0 {
		goto c
	}
	f = 0
	Fn11878(m, f, 8689981, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	l = *(*int32)(unsafe.Add(a, _consts[63]))
	if l == 2 {
		goto f
	}
	if l5 == 8 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if o&1 == 0 {
		goto d
	}
	Fn6320(m, 8462171)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		c = -1
		goto b
	}
a:
	return 0
f:
	Fn6322(m, 2, 8776889)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = -1
	goto b
d:
	d = Fn28007(m, l1+16, b+12, 10)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d != 4 {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		goto e
	}
	if uint32(d-7) < 4294967293 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if s == 0 {
		goto i
	}
e:
	h = 0
	Fn8929(m, h, 2, 9176038, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = -1
	goto b
g:
	Fn8929(m, 8660018, 8192, 8912192, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, _consts[69])) = d
	c = 0
	goto b
}
func Fn6411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var S, e, T, U, b, V, q, l, W, r, h, n, X, s, Y, Z int32
	var t, i, u, aa, f, g, v, ab, o, w, x, ac, y, ad, z, A int32
	var B, j, C, k, D, E, F, G, H, I, c, d, J, K, L, N int32
	var O, P, Q, R, p, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au int64
	S = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	T = *(*int32)(unsafe.Add(a, uint32(e)+24))
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b = Fn9490(m, (T-int32(uint32(U^-1)>>30)&1)<<4+120)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	q = 72
	base.MemoryFill(m, b, int32(0), q)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	l = b + q
	Fn11602(m, l, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = r
	h = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if h == r {
		goto a
	}
	n = b + 104
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if X&2 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if s == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+s)))
	t = Z
e:
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	u = i + h<<4
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aa != 1 {
		goto f
	}
	B = h & 3
	if B != 0 {
		goto g
	}
	H = n
	I = i
h:
	if uint32((h-1)&268435455) < 3 {
		goto a
	}
	c = H
	d = I
i:
	an = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ao
	J = 24
	ap = *(*int64)(unsafe.Add(a, uint32(d+J)))
	*(*int64)(unsafe.Add(a, uint32(c+J))) = ap
	K = 16
	aq = *(*int64)(unsafe.Add(a, uint32(d+K)))
	*(*int64)(unsafe.Add(a, uint32(c+K))) = aq
	L = 40
	ar = *(*int64)(unsafe.Add(a, uint32(d+L)))
	*(*int64)(unsafe.Add(a, uint32(c+L))) = ar
	N = 32
	as = *(*int64)(unsafe.Add(a, uint32(d+N)))
	*(*int64)(unsafe.Add(a, uint32(c+N))) = as
	O = 48
	at = *(*int64)(unsafe.Add(a, uint32(d+O)))
	*(*int64)(unsafe.Add(a, uint32(c+O))) = at
	P = 56
	au = *(*int64)(unsafe.Add(a, uint32(d+P)))
	*(*int64)(unsafe.Add(a, uint32(c+P))) = au
	Q = -64
	R = d - Q
	if R != u {
		c = c - Q
		d = R
		goto i
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	ae = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ae + 1
	if l4 != 0 {
		goto j
	}
k:
	if l5 == 0 {
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+16)))
	if ah == 0 {
		goto d
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if ai&64 == 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l5
d:
	Fn397(m, b, l1, 0)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 776
		*(*int32)(unsafe.Add(a, uint32(l2))) = l
		return
	}
b:
	return
c:
	t = e + 32
	goto e
f:
	f = n
	g = i
n:
	v = 4
	ab = *(*int32)(unsafe.Add(a, uint32(g+v)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	w = 8
	x = *(*int32)(unsafe.Add(a, uint32(g+w)))
	*(*int32)(unsafe.Add(a, uint32(f+w))) = x
	*(*int32)(unsafe.Add(a, uint32(f+v))) = ab
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if x&65280 != 0 {
		goto o
	}
p:
	y = 12
	ad = *(*int32)(unsafe.Add(a, uint32(g+y)))
	*(*int32)(unsafe.Add(a, uint32(f+y))) = ad
	z = 16
	A = g + z
	if A != u {
		f = f + z
		g = A
		goto n
	}
	goto a
o:
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ac + 1
	goto p
g:
	j = n
	C = B
	k = i
q:
	al = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(j))) = am
	D = 16
	E = j + D
	F = k + D
	G = C - 1
	if G != 0 {
		j = E
		C = G
		k = F
		goto q
	}
	H = E
	I = F
	goto h
j:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if af&64 == 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	goto k
r:
	ag = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ag + 1
	goto s
l:
	aj = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aj + 1
	goto m
}
func Fn6512(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s int32
	var t int64
	c = m.G0
	b = c - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 36
	e = Fn9565(m, d, 8509706, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == -1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i != 64 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if l != 32 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	t = int64(*(*uint32)(unsafe.Add(a, uint32(b)+32)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	s = Fn27513(m, p, q, t, r)
	a = m.M
	if s != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 48
	return
a:
	return
c:
	g = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn6481(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
d:
	j = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn9541(m, j, 1, 8747200, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
e:
	n = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn9541(m, n, 3, 8748634, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn6542(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o, p, c, q, d, r, e, s int32
	var t, u, v, w, x, y, z, A, B, f int32
	_, _ = s, y
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	i = Fn9565(m, h, 8580701, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 32 {
		goto d
	}
	c = Fn9471(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = c + 16
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = 0
	s = Fn27417(m, d, 32, r, 32, e, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn27510(m, c+48, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if B&64 != 0 {
		goto f
	}
	f = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
b:
	m.G0 = b + 16
	return
a:
	return
c:
	k = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn6481(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	o = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn9541(m, o, 1, 8750004, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	Fn9443(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[73]))
	y = Fn9987(m, x, 8591181, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
f:
	f = 6
	goto g
}
func Fn6558(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aN, b, aO, aP, aQ, aR, aS, aT, aU, aV, c, u, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, v, h, w, x, y, z, A int32
	var i, j, k, B, C, D, E, F, G, H, I, d, J, K, e, L int32
	var N, f, O, P, g, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, l, n, an, ao int32
	var ap, aq, ar, as, at, au, o, p, av, aw, ax, ay, az, aA, aB, q int32
	var r, aC, aD, aE, aF, aG, aH, s, t, aI, aJ, a9, ba, bb, bc, aK int32
	var aL, aM int32
	var bd int64
	aN = m.G0
	b = aN - 96
	m.G0 = b
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	aP = Fn9565(m, aO, 8580701, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == -1 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aT != 32 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = b + 16
	Fn27541(m, u, 24)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aK = 28
	aX = *(*int32)(unsafe.Add(a, uint32(b+aK)))
	aL = 24
	aY = *(*int32)(unsafe.Add(a, uint32(b+aL)))
	aM = 20
	aZ = *(*int32)(unsafe.Add(a, uint32(b+aM)))
	a0 = *(*int32)(unsafe.Add(a, uint32(c+aK)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c+aL)))
	a2 = *(*int32)(unsafe.Add(a, uint32(c+aM)))
	a3 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	a5 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	a6 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	v = a7
	h = a8
	w = 857760878
	x = 1634760805
	y = 2036477234
	z = aX
	A = aZ
	i = a4
	j = a5
	k = a6
	B = a0
	C = a1
	D = a3
	E = 1797285236
	F = aY
	G = a2
	H = 10
e:
	I = h + x
	d = 16
	J = base.I32_rotl(v^I, d)
	K = J + D
	e = 12
	L = base.I32_rotl(K^h, e)
	N = L + I
	f = 8
	O = base.I32_rotl(N^J, f)
	P = O + K
	g = 7
	Q = base.I32_rotl(P^L, g)
	R = i + E
	S = base.I32_rotl(z^R, d)
	T = S + B
	U = base.I32_rotl(T^i, e)
	V = U + R
	W = Q + V
	X = y + j
	Y = base.I32_rotl(F^X, d)
	Z = Y + C
	aa = base.I32_rotl(Z^j, e)
	ab = aa + X
	ac = base.I32_rotl(ab^Y, f)
	ad = base.I32_rotl(W^ac, d)
	ae = w + k
	af = base.I32_rotl(A^ae, d)
	ag = af + G
	ah = base.I32_rotl(ag^k, e)
	ai = ah + ae
	aj = base.I32_rotl(ai^af, f)
	ak = aj + ag
	al = ad + ak
	am = base.I32_rotl(al^Q, e)
	l = am + W
	n = base.I32_rotl(l^ad, f)
	an = n + al
	ao = base.I32_rotl(S^V, f)
	ap = ao + T
	aq = base.I32_rotl(ap^U, g)
	ar = aq + ab
	as = base.I32_rotl(ar^aj, d)
	at = as + P
	au = base.I32_rotl(at^aq, e)
	o = au + ar
	p = base.I32_rotl(o^as, f)
	av = p + at
	aw = Z + ac
	ax = base.I32_rotl(aw^aa, g)
	ay = ax + ai
	az = base.I32_rotl(ay^O, d)
	aA = az + ap
	aB = base.I32_rotl(aA^ax, e)
	q = aB + ay
	r = base.I32_rotl(q^az, f)
	aC = r + aA
	aD = base.I32_rotl(ah^ak, g)
	aE = aD + N
	aF = base.I32_rotl(aE^ao, d)
	aG = aF + aw
	aH = base.I32_rotl(aG^aD, e)
	s = aH + aE
	t = base.I32_rotl(s^aF, f)
	aI = t + aG
	aJ = H - 1
	if aJ != 0 {
		v = r
		h = base.I32_rotl(an^am, g)
		w = q
		x = s
		y = o
		z = t
		A = p
		i = base.I32_rotl(av^au, g)
		j = base.I32_rotl(aC^aB, g)
		k = base.I32_rotl(aI^aH, g)
		B = aC
		C = aI
		D = av
		E = l
		F = n
		G = an
		H = aJ
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+44))) = s
	*(*int32)(unsafe.Add(a, uint32(b+72))) = t
	*(*int32)(unsafe.Add(a, uint32(b+68))) = n
	*(*int32)(unsafe.Add(a, uint32(b+64))) = p
	*(*int32)(unsafe.Add(a, uint32(b+60))) = r
	*(*int32)(unsafe.Add(a, uint32(b+56))) = l
	*(*int32)(unsafe.Add(a, uint32(b+52))) = o
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b+76))) = 1
	bd = *(*int64)(unsafe.Add(a, uint32(b+32)))
	*(*int64)(unsafe.Add(a, uint32(b+88))) = 0
	*(*int64)(unsafe.Add(a, uint32(b+80))) = bd
	a9 = Fn11261(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a9
	Fn9598(m, l1, b+44, 52)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn9598(m, l1, b+16, 24)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
a:
	return
c:
	aR = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn6481(m, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
d:
	aU = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn9541(m, aU, 1, 8748181, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6584(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cI, d, cJ, cK, cL, cM, cN, cO, ax, b, ay, e, c, cP, cQ, X int32
	var cR, cS, bd, be, cT, Y, G, Z, az, bf, bg, cU, aA, aa, aB, aC int32
	var cV, bh, ab, bi, aD, i, j, bj, bk, cW, cX, bl, bm, cY, cZ, bn int32
	var bo, H, c0, c1, bp, I, ac, J, aE, ad, bq, br, c2, aF, ae, aG int32
	var aH, c3, bs, af, bt, aI, k, l, bu, c4, bv, bw, c5, c6, bx, c7 int32
	var by, bz, K, c8, c9, bA, L, ag, N, aJ, ah, bB, bC, da, aK, ai int32
	var aL, aM, db, bD, aj, bE, aN, n, o, bF, dc, bG, bH, dd, de, bI int32
	var df, bJ, bK, O, dg, dh, bL, P, ak, Q, aO, al, bM, bN, di, aP int32
	var am, aQ, aR, dj, bO, an, bP, aS, p, q, bQ, dk, bR, bS, dl, dm int32
	var bT, dn, bU, bV, aT, aU, bW, bX, aV, r, ao, s, do, dp, dq, bY int32
	var bZ, b0, t, aW, u, ap, dr, ds, dt, b1, b2, b3, v, aX, w, aq int32
	var du, dv, dw, b4, b5, b6, x, aY, y, ar, dx, dy, dz, b7, b8, b9 int32
	var z, aZ, A, as, dA, dB, dC, ca, cb, cc, B, a0, C, at, dD, dE int32
	var dF, cd, ce, cf, R, cg, S, ch, dG, ci, a1, au, cj, g, h, dH int32
	var dI, f, a2, ck, D, av, a3, cl, cm, cn, a4, co, cp, cq, cr, T int32
	var U, cs, ct, a5, a6, cu, dJ, a7, cv, cw, cx, a8, cy, E, F, cz int32
	var dK, cA, cB, dL, dM, cC, dN, cD, cE, aw, a9, cF, ba, bb, cG, dO int32
	var bc, dP, dQ, dR, V, W, dS, cH, dT int32
	var dU, dV int64
	_, _, _, _, _, _, _, _ = dq, dt, dw, dz, dC, dF, dG, dQ
	cI = m.G0
	d = cI - 80
	m.G0 = d
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 72
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 76
	cK = Fn9565(m, cJ, 8580701, d)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK == -1 {
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if cM != 16 {
		goto m
	}
	ax = d + 16
	b = *(*int32)(unsafe.Add(a, uint32(d)+76))
	ay = 0
	e = m.G0
	c = e + -64
	dU = *(*int64)(unsafe.Add(a, uint32(b)))
	dV = int64(*(*uint32)(unsafe.Add(a, uint32(b+8))))
	if dU|(dV^4294901760) != 0 {
		goto n
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	Y = cT
	G = ay
	Z = c
	az = 1
o:
	bf = 10
	bg = base.I32_div_u_s(Y, bf)
	cU = Y - bg*bf | 48
	*(*uint8)(unsafe.Add(a, uint32(G+(e+-4)))) = uint8(cU)
	aA = 1
	aa = G + aA
	if 9 < uint32(Y) {
		Y = bg
		G = aa
		Z = Z + aA
		az = az + aA
		goto o
	}
	if 2147483646 < uint32(G) {
		H = c
		goto d
	}
	if (Z+1)&3 != 0 {
		goto p
	}
	bi = aa
	aD = c
q:
	if uint32(G) < 3 {
		H = aD
		goto d
	}
	i = bi + c + 56
	j = aD
r:
	bj = 3
	bk = j + bj
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(cW)
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(i+bj))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(cX)
	bl = 1
	bm = 2
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(i+bm))))
	*(*uint8)(unsafe.Add(a, uint32(j+bl))) = uint8(cY)
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(i+bl))))
	*(*uint8)(unsafe.Add(a, uint32(j+bm))) = uint8(cZ)
	bn = 4
	bo = j + bn
	if bk != Z {
		i = i - bn
		j = bo
		goto r
	}
	H = bo
d:
	c0 = 46
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(c0)
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	bp = 1
	I = H + bp
	ac = c1
	J = 0
	aE = bp
	ad = I
s:
	bq = 10
	br = base.I32_div_u_s(ac, bq)
	c2 = ac - br*bq | 48
	*(*uint8)(unsafe.Add(a, uint32(J+(e+-4)))) = uint8(c2)
	aF = 1
	ae = J + aF
	if 9 < uint32(ac) {
		ac = br
		J = ae
		aE = aE + aF
		ad = ad + aF
		goto s
	}
	if 2147483646 < uint32(J) {
		K = I
		goto e
	}
	if (ad-H)&3 != 0 {
		goto t
	}
	bt = ae
	aI = I
u:
	if uint32(J) < 3 {
		K = aI
		goto e
	}
	k = bt + c + 56
	l = aI
v:
	bu = 3
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(k+bu))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(c4)
	bv = 1
	bw = 2
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(k+bw))))
	*(*uint8)(unsafe.Add(a, uint32(l+bv))) = uint8(c5)
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(k+bv))))
	*(*uint8)(unsafe.Add(a, uint32(l+bw))) = uint8(c6)
	bx = l + bu
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(c7)
	by = 4
	bz = l + by
	if bx != ad {
		k = k - by
		l = bz
		goto v
	}
	K = bz
e:
	c8 = 46
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(c8)
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	bA = 1
	L = K + bA
	ag = c9
	N = 0
	aJ = bA
	ah = L
w:
	bB = 10
	bC = base.I32_div_u_s(ag, bB)
	da = ag - bC*bB | 48
	*(*uint8)(unsafe.Add(a, uint32(N+(e+-4)))) = uint8(da)
	aK = 1
	ai = N + aK
	if 9 < uint32(ag) {
		ag = bC
		N = ai
		aJ = aJ + aK
		ah = ah + aK
		goto w
	}
	if 2147483646 < uint32(N) {
		O = L
		goto f
	}
	if (ah-K)&3 != 0 {
		goto x
	}
	bE = ai
	aN = L
y:
	if uint32(N) < 3 {
		O = aN
		goto f
	}
	n = bE + c + 56
	o = aN
z:
	bF = 3
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(n+bF))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(dc)
	bG = 1
	bH = 2
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(n+bH))))
	*(*uint8)(unsafe.Add(a, uint32(o+bG))) = uint8(dd)
	de = int32(*(*uint8)(unsafe.Add(a, uint32(n+bG))))
	*(*uint8)(unsafe.Add(a, uint32(o+bH))) = uint8(de)
	bI = o + bF
	df = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(df)
	bJ = 4
	bK = o + bJ
	if bI != ah {
		n = n - bJ
		o = bK
		goto z
	}
	O = bK
f:
	dg = 46
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(dg)
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	bL = 1
	P = O + bL
	ak = dh
	Q = 0
	aO = bL
	al = P
A:
	bM = 10
	bN = base.I32_div_u_s(ak, bM)
	di = ak - bN*bM | 48
	*(*uint8)(unsafe.Add(a, uint32(Q+(e+-4)))) = uint8(di)
	aP = 1
	am = Q + aP
	if 9 < uint32(ak) {
		ak = bN
		Q = am
		aO = aO + aP
		al = al + aP
		goto A
	}
	if 2147483646 < uint32(Q) {
		aT = P
		goto g
	}
	if (al-O)&3 != 0 {
		goto B
	}
	bP = am
	aS = P
C:
	if uint32(Q) < 3 {
		aT = aS
		goto g
	}
	p = bP + c + 56
	q = aS
D:
	bQ = 3
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(p+bQ))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dk)
	bR = 1
	bS = 2
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(p+bS))))
	*(*uint8)(unsafe.Add(a, uint32(q+bR))) = uint8(dl)
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(p+bR))))
	*(*uint8)(unsafe.Add(a, uint32(q+bS))) = uint8(dm)
	bT = q + bQ
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(dn)
	bU = 4
	bV = q + bU
	if al != bT {
		p = p - bU
		q = bV
		goto D
	}
	aT = bV
g:
	aU = aT - c
	if uint32(aU) < 46 {
		goto E
	}
	bc = 0
h:
	if bc == 0 {
		goto F
	}
	V = Fn28022(m, d+16)
	a = m.M
	W = Fn9490(m, V&-8+24)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(W))) = 94489280513
	cH = W + 16
	if V != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	dT = 0
	*(*uint8)(unsafe.Add(a, uint32(V+cH))) = uint8(dT)
b:
	m.G0 = d + 80
	return
a:
	return
m:
	cN = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn9541(m, cN, 1, 8750522, 0)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto b
i:
	if bb != 0 {
		goto I
	}
J:
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(ax+cG))) = uint8(dO)
	bc = ax
	goto h
E:
	bb = aU + 1
	cG = aU
	goto i
j:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if do|dp != 0 {
		goto K
	}
	if ao < 0 {
		goto L
	}
	b0 = ao
M:
	t = s
	aW = aV
	u = r + 1
	ap = b0
N:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if dr|ds != 0 {
		goto O
	}
	if ap < 0 {
		goto P
	}
	b3 = ap
Q:
	v = t
	aX = aW
	w = u + 1
	aq = b3
R:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if du|dv != 0 {
		goto S
	}
	if aq < 0 {
		goto T
	}
	b6 = aq
U:
	x = v
	aY = aX
	y = w + 1
	ar = b6
V:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	if dx|dy != 0 {
		goto W
	}
	if ar < 0 {
		goto X
	}
	b9 = ar
Y:
	z = x
	aZ = aY
	A = y + 1
	as = b9
Z:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if dA|dB != 0 {
		goto aa
	}
	if as < 0 {
		goto ab
	}
	cc = as
ac:
	B = z
	a0 = aZ
	C = A + 1
	at = cc
ad:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	if dD|dE != 0 {
		goto ae
	}
	if at < 0 {
		goto af
	}
	cf = at
ag:
	R = B
	cg = a0
	S = C + 1
	ch = cf
ah:
	dG = base.B2i32(uint32(R) < uint32(S))
	if uint32(R) < uint32(S) {
		goto ai
	}
	ci = cg
aj:
	if uint32(R) < uint32(S) {
		goto ak
	}
	a1 = R
al:
	if uint32(a1) < 2 {
		goto am
	}
	au = ci
an:
	cj = au + a1
	g = c
	h = ay
ao:
	if au == h {
		goto ap
	}
	if h == 0 {
		f = g
		goto k
	}
	if base.B2i32(h == cj)&base.B2i32(0 <= au) != 0 {
		f = g
		goto k
	}
	dI = 58
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dI)
	f = g + 1
k:
	a2 = 1
	ck = b + h<<(uint(a2)%32)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(ck+a2))))
	a3 = av & 15
	if uint32(a3) < 10 {
		goto aq
	}
	cl = a3 + 87
ar:
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(cl)
	if uint32(av|D<<8) < 16 {
		T = a2
		U = f
		goto c
	}
	cm = int32(uint32(av) >> 4)
	if uint32(av) < 160 {
		goto as
	}
	cn = cm + 87
at:
	*(*uint8)(unsafe.Add(a, uint32(c)+61)) = uint8(cn)
	if D == 0 {
		goto au
	}
	a4 = D & 15
	if uint32(a4) < 10 {
		goto av
	}
	co = a4 + 87
aw:
	*(*uint8)(unsafe.Add(a, uint32(c)+62)) = uint8(co)
	if uint32(D) < 16 {
		goto ax
	}
	cp = 4
	cq = int32(uint32(D) >> (uint(cp) % 32))
	if uint32(D) < 160 {
		goto ay
	}
	cr = cq + 87
az:
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(cr)
	T = cp
	U = f + 3
c:
	cs = U - f
	ct = (cs + 1) & 3
	if ct != 0 {
		goto aA
	}
	a8 = f
	cy = T
aB:
	if uint32(cs) < 3 {
		aw = a8
		a9 = h
		goto l
	}
	E = a8
	F = cy + (e + -8)
aC:
	cz = 3
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(F+cz))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(dK)
	cA = 1
	cB = 2
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(F+cB))))
	*(*uint8)(unsafe.Add(a, uint32(E+cA))) = uint8(dL)
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(F+cA))))
	*(*uint8)(unsafe.Add(a, uint32(E+cB))) = uint8(dM)
	cC = E + cz
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(cC))) = uint8(dN)
	cD = 4
	cE = E + cD
	if cC != U {
		E = cE
		F = F - cD
		goto aC
	}
	aw = cE
	a9 = h
l:
	cF = a9 + 1
	if cF < 8 {
		g = aw
		h = cF
		goto ao
	}
	ba = aw - c
	if uint32(ba) < 46 {
		bb = ba
		cG = ba
		goto i
	}
	bc = 0
	goto h
aD:
	if X != 0 {
		goto aE
	}
	bW = 2
aF:
	bX = 0
	aV = -1
	r = bW
	ao = base.B2i32(X != bX)
	s = bX
	goto j
n:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	X = cP | cQ
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if cR|cS == 0 {
		goto aD
	}
	bd = -1
	if X != 0 {
		goto aG
	}
	be = 0
aH:
	aV = be
	r = ay
	ao = bd
	s = base.B2i32(X == 0)
	goto j
aG:
	be = bd
	goto aH
p:
	aB = 0
	aC = e + -5
aI:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aa+aC))))
	*(*uint8)(unsafe.Add(a, uint32(aB+c))) = uint8(cV)
	bh = 1
	ab = aB + bh
	if az&3 != ab {
		aB = ab
		aC = aC - bh
		goto aI
	}
	bi = aa - ab
	aD = ab + c
	goto q
t:
	aG = 0
	aH = e + -5
aJ:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(ae+aH))))
	*(*uint8)(unsafe.Add(a, uint32(aG+I))) = uint8(c3)
	bs = 1
	af = aG + bs
	if aE&3 != af {
		aG = af
		aH = aH - bs
		goto aJ
	}
	bt = ae - af
	aI = af + I
	goto u
x:
	aL = 0
	aM = e + -5
aK:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(ai+aM))))
	*(*uint8)(unsafe.Add(a, uint32(aL+L))) = uint8(db)
	bD = 1
	aj = aL + bD
	if aJ&3 != aj {
		aL = aj
		aM = aM - bD
		goto aK
	}
	bE = ai - aj
	aN = aj + L
	goto y
B:
	aQ = 0
	aR = e + -5
aL:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(am+aR))))
	*(*uint8)(unsafe.Add(a, uint32(aQ+P))) = uint8(dj)
	bO = 1
	an = aQ + bO
	if aO&3 != an {
		aQ = an
		aR = aR - bO
		goto aL
	}
	bP = am - an
	aS = an + P
	goto C
aE:
	bW = 1
	goto aF
K:
	dq = base.B2i32(uint32(s) < uint32(r))
	if uint32(s) < uint32(r) {
		goto aM
	}
	bY = s
aN:
	if uint32(s) < uint32(r) {
		goto aO
	}
	bZ = aV
aP:
	t = bY
	aW = bZ
	u = 0
	ap = -1
	goto N
aM:
	bY = r
	goto aN
aO:
	bZ = ao
	goto aP
L:
	b0 = 2
	goto M
O:
	dt = base.B2i32(uint32(t) < uint32(u))
	if uint32(t) < uint32(u) {
		goto aQ
	}
	b1 = t
aR:
	if uint32(t) < uint32(u) {
		goto aS
	}
	b2 = aW
aT:
	v = b1
	aX = b2
	w = 0
	aq = -1
	goto R
aQ:
	b1 = u
	goto aR
aS:
	b2 = ap
	goto aT
P:
	b3 = 3
	goto Q
S:
	dw = base.B2i32(uint32(v) < uint32(w))
	if uint32(v) < uint32(w) {
		goto aU
	}
	b4 = v
aV:
	if uint32(v) < uint32(w) {
		goto aW
	}
	b5 = aX
aX:
	x = b4
	aY = b5
	y = 0
	ar = -1
	goto V
aU:
	b4 = w
	goto aV
aW:
	b5 = aq
	goto aX
T:
	b6 = 4
	goto U
W:
	dz = base.B2i32(uint32(x) < uint32(y))
	if uint32(x) < uint32(y) {
		goto aY
	}
	b7 = x
aZ:
	if uint32(x) < uint32(y) {
		goto a0
	}
	b8 = aY
a1:
	z = b7
	aZ = b8
	A = 0
	as = -1
	goto Z
aY:
	b7 = y
	goto aZ
a0:
	b8 = ar
	goto a1
X:
	b9 = 5
	goto Y
aa:
	dC = base.B2i32(uint32(z) < uint32(A))
	if uint32(z) < uint32(A) {
		goto a2
	}
	ca = z
a3:
	if uint32(z) < uint32(A) {
		goto a4
	}
	cb = aZ
a5:
	B = ca
	a0 = cb
	C = 0
	at = -1
	goto ad
a2:
	ca = A
	goto a3
a4:
	cb = as
	goto a5
ab:
	cc = 6
	goto ac
ae:
	dF = base.B2i32(uint32(B) < uint32(C))
	if uint32(B) < uint32(C) {
		goto a6
	}
	cd = B
a7:
	if uint32(B) < uint32(C) {
		goto a8
	}
	ce = a0
a9:
	R = cd
	cg = ce
	S = 0
	ch = -1
	goto ah
a6:
	cd = C
	goto a7
a8:
	ce = at
	goto a9
af:
	cf = 7
	goto ag
ai:
	ci = ch
	goto aj
ak:
	a1 = S
	goto al
am:
	au = -1
	goto an
ap:
	dH = 14906
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(dH)
	aw = g + 2
	a9 = cj - 1
	goto l
aq:
	cl = a3 | 48
	goto ar
as:
	cn = cm | 48
	goto at
au:
	T = 2
	U = f + 1
	goto c
av:
	co = a4 | 48
	goto aw
ax:
	T = 3
	U = f + 2
	goto c
ay:
	cr = cq | 48
	goto az
aA:
	a5 = f
	a6 = T
	cu = ct
ba:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(a6+(e+-5)))))
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(dJ)
	a7 = 1
	cv = a5 + a7
	cw = a6 - a7
	cx = cu - a7
	if cx != 0 {
		a5 = cv
		a6 = cw
		cu = cx
		goto ba
	}
	a8 = cv
	cy = cw
	goto aB
I:
	base.MemoryCopy(m, ax, c, bb)
	goto J
F:
	dP = *(*int32)(unsafe.Add(a, _consts[73]))
	dQ = Fn9987(m, dP, 8591181, 0)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto b
G:
	base.MemoryCopy(m, cH, d+16, V)
	goto H
}
func Fn6618(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, k, l, n, o, g, d, p, q, r, s, h, e, t, u int32
	var v, w, j, i, x, f int32
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 67108864
	if l0 == b {
		f = b
		goto b
	}
	c = Fn11258(m, l0, 8439220, 11)
	a = m.M
	if c != 0 {
		goto e
	}
f:
	d = Fn11258(m, l0, 8439330, 9)
	a = m.M
	if d == 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if p == 4 {
		goto g
	}
	r = Fn11642(m, d, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = r
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	if h != 0 {
		goto c
	}
	i = 8846718
d:
	Fn11882(m, i, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = -1
b:
	return f
e:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k == 4 {
		goto i
	}
	n = Fn11642(m, c, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = n
j:
	if 2097144 < uint32(g-8) {
		i = 8845431
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g << 10
	goto f
i:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	g = l
	goto j
a:
	return 0
c:
	e = Fn11258(m, l0, 8554352, 7)
	a = m.M
	if e == 0 {
		f = b
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if t == 4 {
		goto k
	}
	v = Fn11642(m, e, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = v
l:
	if j == 1 {
		f = b
		goto b
	}
	i = 8658102
	goto d
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	h = q
	goto h
k:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	j = u
	goto l
}
func Fn6681(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, F, G, H, I, b, s, t, J, K, u, L, v, e, f int32
	var c, N, w, O, k, l, P, x, Q, n, o, R, y, i, z, d int32
	var g, S, A, T, h, B, C, D, U, p, E, V, j, W int32
	var X int64
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = q - 56
	F = Fn6640(m, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(F)))
	s = q - 36
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == -1 {
		goto g
	}
	u = t
h:
	L = *(*int32)(unsafe.Add(a, _consts[74]))
	v = 4
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = *(*int32)(unsafe.Add(a, uint32(L+u*12+v)))
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = N & v
	if w != 0 {
		goto i
	}
	if uint32(f) <= uint32(c) {
		d = e
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = c
	o = Q + c*24 + 8
j:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if R != 0 {
		i = n
		goto c
	}
	y = n + 1
	if f != y {
		n = y
		o = o + 24
		goto j
	}
	d = e
a:
	g = d
k:
	if g == 0 {
		goto l
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if S != 12 {
		h = g
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if T != 0 {
		h = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
b:
	return
f:
	Fn9528(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	return
g:
	Fn6651(m, b, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	u = K
	goto h
c:
	if uint32(f) <= uint32(i) {
		d = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if w != 0 {
		goto m
	}
	d = z + i*24
	goto a
i:
	if uint32(f) <= uint32(c) {
		d = e
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = c
	l = O + c<<4 + 8
n:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if P != 0 {
		i = k
		goto c
	}
	x = k + 1
	if f != x {
		k = x
		l = l + 16
		goto n
	}
	d = e
	goto a
m:
	g = z + i<<4
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
d:
	B = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if B&65280 == 0 {
		j = h
		goto e
	}
	if B&255 == 10 {
		goto o
	}
	p = h
p:
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
	j = p
e:
	X = *(*int64)(unsafe.Add(a, uint32(j)))
	W = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l1))) = X
	return
o:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	D = C + 8
	U = int32(*(*uint8)(unsafe.Add(a, uint32(C)+17)))
	if U == 0 {
		j = D
		goto e
	}
	p = D
	goto p
}
func Fn6781(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, b, p, e, q, f, g, d, h, r, s, t, i, c, u int32
	var v, j, w, k, x, y, z, A, B, l, C int32
	_ = A
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(b-4128)))
	if p == 0 {
		goto f
	}
	f = l0 + 16
	g = b - 4168
	d = b - 4096
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto g
	}
	c = h
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if u&64 != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	j = v - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
c:
	k = b - 4104
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if x != 0 {
		goto i
	}
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b-4144))))
	if z&2 != 0 {
		goto k
	}
d:
	l = b - 4088
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = C + 1
l:
	return
e:
	Fn9528(m)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return
	}
a:
	return
f:
	e = 0
	Fn11878(m, e, 8895340, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
g:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b-4104))))
	if r != 0 {
		goto c
	}
	s = Fn6773(m, f, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i == 0 {
		goto c
	}
	c = i
	goto h
i:
	Fn11805(m, b-4112)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto j
k:
	A = Fn6773(m, f, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6795(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, d, k, l, n, e, o, f, p, g, c, q, r, h, s int32
	var i, t, u, v, w, x, y, z int32
	j = m.G0
	b = j - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	l = Fn9565(m, k, 8702573, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	e = d - 4128
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == 0 {
		goto d
	}
	g = d - 4096
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c != 0 {
		goto e
	}
f:
	i = d - 4104
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if t != 0 {
		goto g
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = Fn9253(m, v, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
b:
	m.G0 = b + 16
	return
a:
	return
d:
	f = 0
	Fn11878(m, f, 8895340, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if q&64 != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	Fn9443(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto f
g:
	Fn11805(m, d-4112)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto h
}
func Fn6819(m *base.Module, l0 int32) {
	a := m.M
	var b, k, e, f, l, n, d, c, g, o, h, p, i, q, r, s int32
	var t, j, u, v, w int32
	_ = l
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if e != 0 {
		goto e
	}
f:
	d = b - -64
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c != 0 {
		goto g
	}
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if i != 0 {
		goto i
	}
j:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(s)
k:
	if k&4096 == 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if t != 46 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if j == 0 {
		goto d
	}
	if j != 46 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	if u == 0 {
		goto d
	}
a:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if v != 0 {
		goto l
	}
m:
	return
e:
	f = 0
	l = Fn9253(m, e, f, f)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto f
	}
b:
	return
g:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g&64 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	h = o - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	if g&128 != 0 {
		goto n
	}
	Fn9443(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto h
n:
	Fn28045(m, c)
	a = m.M
	goto c
i:
	q = Fn9268(m, i, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		goto k
	}
	goto j
l:
	Fn11805(m, l0+72)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	goto m
}
func Fn6871(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, h, i, j, k, l, n, d, o, p, q, r, s, b, t, f int32
	var u, v, w, c, x, g, y, z, A, B int32
	var C, D int64
	_ = q
	if l1 == 0 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if i == 4 {
		goto d
	}
	k = Fn6868(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[59]))
	if n != 0 {
		goto b
	}
	d = k
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(o) <= uint32(d) {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = s + d<<4
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if t != 0 {
		goto g
	}
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if v != 0 {
		goto i
	}
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(b))) = D
b:
	return
c:
	e = 0
	Fn11878(m, e, 8414852, e)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = j
	goto e
f:
	p = *(*int32)(unsafe.Add(a, _consts[75]))
	q = Fn9987(m, p, 8846101, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
g:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u + 1
	goto h
i:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = C
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	g = x - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z&-1008 != 0 {
		goto b
	}
	Fn11215(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
j:
	Fn11804(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
}
func Fn6951(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, n, o, b, f, p, d, e, g, q, h, r, s, t, u int32
	var i, j, v, w, x, c, y, z, A int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = b - 88
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if p != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	A = m.G0
	m.G0 = A + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn9528(m)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto b
	}
c:
	return
g:
	d = *(*int32)(unsafe.Add(a, uint32(b-84)))
	if d < 0 {
		goto a
	}
	e = d * 40
	g = d + 1
i:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(q+e)))
	r = *(*int32)(unsafe.Add(a, uint32(h)+64))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	if t != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
a:
	j = *(*int32)(unsafe.Add(a, uint32(b-60)))
	if j == 0 {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b-68))))
	if v != 1 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b-36)))
	c = 0
	Fn10039(m, j, w, x, c, c, c, c, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
d:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b-68))) = uint8(z)
	goto h
j:
	i = g - 1
	if 0 < i {
		e = e - 40
		g = i
		goto i
	}
	goto a
	goto a
}
func Fn7040(m *base.Module, l0 int32) {
	a := m.M
	var c, l, n, o, p, e, q, r, s, t, u, v, f, w, x, b int32
	var y, d, z, g, A, h, B, i, j, C, D, E, F, k int32
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	q = *(*int32)(unsafe.Add(a, uint32(e)+64))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	m.T0[r].(func(*base.Module, int32))(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn7039(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
b:
	return
g:
	Fn6976(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	w = *(*int32)(unsafe.Add(a, uint32(f)+64))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b = m.T0[x].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if g&65280 == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = *(*int32)(unsafe.Add(a, uint32(h)+64))
	i = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if i != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = F
	k = 4
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = k
	goto b
e:
	l = *(*int32)(unsafe.Add(a, uint32(c)+64))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto g
	}
	goto f
a:
	return
h:
	j = l0 + 48
	m.T0[i].(func(*base.Module, int32, int32))(m, h, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[59]))
	if D == 0 {
		goto b
	}
	Fn11805(m, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	goto i
}
func Fn7071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, g, s, t, h, e, u, v, i, w, x, j, y, z, f int32
	var k, l, A, n, o, B, C, D, p, c, E, F, G, q, H, d int32
	_, _ = s, w
	r = m.G0
	b = r - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if g != 0 {
		goto d
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	d = q
b:
	m.G0 = b + 48
	return d
d:
	s = 25553652
	t = *(*int32)(unsafe.Add(a, _consts[76]))
	h = 1
	*(*int32)(unsafe.Add(a, _consts[76])) = t + h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	u = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	Fn10039(m, g, l1 - -64, u, b+16, h, b+32, e, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	i = -1
	w = 25553652
	x = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = x - 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if j != 6 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	d = 0
	goto b
c:
	return 0
e:
	if j == 0 {
		d = i
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	f = b + 16
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if k == 10 {
		goto f
	}
	n = f
	o = k
g:
	switch o&255 - 2 {
	case 0:
		goto h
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
	case 7:
		goto o
	case 8, 9, 13, 15:
		goto p
	case 10:
		goto q
	case 11:
		goto r
	case 12:
		goto s
	case 14:
		goto t
	case 16:
		goto u
	case 17:
		goto v
	default:
		p = 8710982
	}
w:
	c = p
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	Fn11880(m, 8921502, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	Fn11805(m, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	d = i
	goto b
u:
	p = 8705109
	goto w
i:
	c = 8780740
	goto a
h:
	c = 8800673
	goto a
p:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	c = 8493992
	goto a
t:
	c = 8896023
	goto a
s:
	c = 8891287
	goto a
m:
	c = 8414685
	goto a
r:
	c = 8839066
	goto a
q:
	c = 8839331
	goto a
o:
	c = 8869551
	goto a
l:
	c = 8758555
	goto a
k:
	c = 8494133
	goto a
j:
	c = 8459864
	goto a
n:
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c = D + 16
	goto a
f:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	n = l + 8
	o = A
	goto g
}
func Fn7295(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, y, k, z, e, A, B, l, n, C, o, p, q, r, D int32
	var s, t, f, g, h, E, u, b, c, F, d, G, v, w, x, H int32
	var I, J, K, L int32
	_ = K
	i = 0
	j = 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != j {
		goto f
	}
	e = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto g
	}
	l = 1
	n = Fn9547(m, e, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if n != 0 {
		s = n
		goto b
	}
	o = e
	p = 9
	q = l
	r = 4
h:
	Fn9530(m, p, q, 0, r, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
b:
	t = *(*int32)(unsafe.Add(a, _consts[77]))
	if t != 0 {
		goto i
	}
j:
	b = 0
c:
	c = Fn9964(m, s, b, 512)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if v&65280 == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w&15 != 8 {
		goto k
	}
	x = 0
l:
	if x == 0 {
		goto m
	}
	Fn11809(m, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
e:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if J != 11 {
		goto d
	}
	K = Fn10035(m, l1, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	return
f:
	k = 1
	Fn9529(m, k, k)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		o = i
		p = j
		q = i
		r = 0
		goto h
	}
a:
	return
g:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	s = B
	goto b
i:
	f = t
n:
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != 0 {
		goto o
	}
p:
	u = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if u != 0 {
		f = u
		goto n
	}
	goto j
o:
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if E != 1 {
		b = h
		goto c
	}
	if h != 0 {
		b = h
		goto c
	}
	goto p
k:
	x = w & 128
	goto l
m:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
	goto e
}
func Fn7329(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, s, b, f, t, g, u, d, v, w, h, i, x, j, k, l int32
	var n, y, o, z, A, p, B, c, q, C, r, D int32
	e = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	f = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != f {
		goto d
	}
	d = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 6 {
		goto e
	}
	h = 1
	i = Fn9547(m, d, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i != 0 {
		o = i
		goto c
	}
	j = d
	k = 9
	l = h
	n = 4
f:
	Fn9530(m, k, l, 0, n, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	z = Fn11425(m, o, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	Fn11872(m, 2, 9038149, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q&64 != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	r = C - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto b
	}
	if q&128 != 0 {
		goto g
	}
	Fn9443(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
d:
	g = 1
	Fn9529(m, g, g)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		j = e
		k = f
		l = e
		n = 0
		goto f
	}
a:
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	o = w
	goto c
g:
	Fn28045(m, c)
	a = m.M
	goto b
}
func Fn7620(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, t, f, b, u, v, g, h, w, i, j, k, l, x, c int32
	var y, z, n, o, p, q, A, r, B, C, s int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(d) {
		goto d
	}
	if d == 0 {
		goto e
	}
	b = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 6 {
		goto f
	}
	g = 1
	h = Fn9547(m, b, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h != 0 {
		c = h
		goto b
	}
	i = 9
	j = b
	k = g
	l = 4
g:
	Fn9530(m, i, k, 0, l, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	p = o - 97
	if int32(1)<<(uint(p)%32)&2502657 != 0 {
		goto h
	}
	q = 0
i:
	if q == 0 {
		goto j
	}
	r = Fn7605(m, base.I32_extend8_s(o))
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	C = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if C&64 != 0 {
		goto k
	}
	s = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	return
b:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y == 1 {
		goto m
	}
	Fn9538(m, 1, 8602337, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
d:
	e = 1
	Fn9529(m, 0, e)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		f = 0
		i = e
		j = f
		k = 0
		l = f
		goto g
	}
a:
	return
e:
	n = 9005980
	goto c
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	c = v
	goto b
m:
	n = c + 16
	goto c
h:
	q = base.B2i32(uint32(p) <= 21)
	goto i
j:
	Fn9538(m, 1, 9274259, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
k:
	s = 6
	goto l
}
func Fn7757(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, v, w, x, f, y, c, z, A, g, h, B, i, d, C, D int32
	var j, k, E, l, n, o, p, q, r, F, e, s, G, t, H, I int32
	var u, J int32
	b = 0
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < b {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 2 {
		goto e
	}
	c = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto f
	}
	g = 1
	h = Fn9547(m, c, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if h == 0 {
		l = c
		n = g
		goto g
	}
	i = h
h:
	d = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C == 6 {
		goto i
	}
	j = 2
	k = Fn9547(m, d, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if k != 0 {
		e = k
		goto c
	}
	l = d
	n = j
g:
	o = 4
	p = l
	q = n
	r = 9
j:
	Fn9530(m, r, q, 0, o, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	J = m.G0
	m.G0 = J + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	s = Fn7753(m, e, 23081420)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if s == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if t == 0 {
		goto l
	}
	H = m.T0[t].(func(*base.Module, int32, int32) int32)(m, i, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto m
	}
	u = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	goto b
e:
	f = 2
	Fn9529(m, f, f)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		o = 0
		p = b
		q = b
		r = 1
		goto j
	}
a:
	return
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	i = A
	goto h
i:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	e = D
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
m:
	u = 3
	goto n
}
func Fn7860(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, y, b, z, A, i, j, B, c, C, k, d, D, E int32
	var l, n, F, e, G, o, p, q, H, I, r, s, t, u, v, w int32
	var x, J int32
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g-3) <= 4294967293 {
		goto d
	}
	b = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto e
	}
	i = 1
	j = Fn9547(m, b, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if j == 0 {
		s = b
		t = i
		goto b
	}
	c = j
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 1 {
		goto g
	}
	d = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 6 {
		goto h
	}
	l = 2
	n = Fn9547(m, d, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if n == 0 {
		s = d
		t = l
		goto b
	}
	e = n
i:
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o = e + 16
	p = G
j:
	q = Fn7859(m, c+16, C, o, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	I = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if I&64 != 0 {
		goto k
	}
	r = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	return
c:
	Fn9530(m, u, w, 0, x, v)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
d:
	h = 1
	Fn9529(m, h, 2)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		u = h
		v = f
		w = f
		x = 0
		goto c
	}
a:
	return
b:
	u = 9
	v = s
	w = t
	x = 4
	goto c
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	c = A
	goto f
g:
	k = 0
	o = k
	p = k
	goto j
h:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	e = E
	goto i
k:
	r = 6
	goto l
}
func Fn7901(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, c, k, f, l, n, o, g, p, h, q, r, d, e, s int32
	var t, u, v, w, x, i, y int32
	j = m.G0
	b = j - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if k == 6 {
		d = l1
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if f&65280 != 0 {
		goto d
	}
	g = f
e:
	if g&255 == 6 {
		goto f
	}
	h = Fn9559(m, b, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if h != 0 {
		d = b
		e = h
		goto b
	}
	Fn9535(m, 1, 4, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = b
g:
	Fn11805(m, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
h:
	m.G0 = b + 16
	return
b:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if s != 7 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if u == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn7898(m, l0, e, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	if d != b {
		goto h
	}
	i = d
	goto g
d:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	g = o
	goto e
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	d = b
	e = p
	goto b
a:
	return
i:
	Fn9535(m, 2, 6, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	goto c
}
func Fn8049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var W, h, x, X, Y, o, p, Z, y, q, z, i, j, aa, A, ab int32
	var ac, B, r, C, s, d, ad, b, ae, e, af, c, t, D, ag, ah int32
	var E, F, u, ai, aj, ak, G, al, g, H, am, an, I, J, ao, k int32
	var ap, aq, K, L, N, ar, l, O, as, P, at, Q, R, S, v, T int32
	var au, n, av, aw, U, ax, w, ay, V, az, f int32
	_ = X
	W = m.G0
	h = W - 16
	m.G0 = h
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto j
	}
	o = x
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = *(*int32)(unsafe.Add(a, uint32(p+(Z|o)<<2)))
	if y == -1 {
		goto l
	}
	q = y + p
	z = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if z == l2 {
		s = q
		goto d
	}
	i = q
	j = z
m:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aa != o {
		goto b
	}
	if j == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if A != ab {
		goto b
	}
	ac = Fn28009(m, j+16, l2+16, A)
	a = m.M
	if ac == 0 {
		s = i
		goto d
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if B == -1 {
		goto n
	}
	r = B + p
	C = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if C != l2 {
		i = r
		j = C
		goto m
	}
	s = r
d:
	d = s
e:
	if d == 0 {
		f = -1
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ad != 12 {
		n = d
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ae != 0 {
		n = b
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if af&64 != 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+184))
	K = *(*int32)(unsafe.Add(a, uint32(aq+(b-e-32)>>2)))
	if K != 0 {
		T = K
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+108))
	if N != 0 {
		goto q
	}
r:
	S = 0
s:
	v = S
t:
	if v == 0 {
		goto u
	}
	T = v
p:
	au = *(*int32)(unsafe.Add(a, uint32(T)+28))
	if au&33554431 != 0 {
		f = 0
		goto a
	}
u:
	f = -1
a:
	m.G0 = h + 16
	return f
j:
	X = Fn11774(m, l2)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	o = Y
	goto k
l:
	d = 0
	goto e
n:
	d = 0
	goto e
f:
	av = Fn11291(m, l0, l2, n)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto g
	}
	if av == 0 {
		goto v
	}
	w = 0
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ay == w {
		f = w
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	az = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = az + 1
	f = w
	goto a
o:
	c = e
w:
	t = (b - c - 32) >> 4
	if t < 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if ag <= t {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(D)+184))
	E = *(*int32)(unsafe.Add(a, uint32(ah+t<<2)))
	if E == 0 {
		J = c
		goto i
	}
	k = E
c:
	v = k
	goto t
i:
	ao = Fn11601(m, J, b)
	a = m.M
	k = ao
	goto c
x:
	am = *(*int32)(unsafe.Add(a, uint32(g)+16))
	an = *(*int32)(unsafe.Add(a, uint32(am)+184))
	I = *(*int32)(unsafe.Add(a, uint32(an+(b-g-32)>>2)))
	if I != 0 {
		k = I
		goto c
	}
	J = g
	goto i
h:
	F = 0
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u < F {
		k = F
		goto c
	}
	if 1073741824 <= uint32(u) {
		goto y
	}
	g = c
	H = u
z:
	if H&1073741824 != 0 {
		c = g
		goto w
	}
	goto x
y:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = Fn11333(m, 25638692, ai)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	G = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(G)+12))
	g = G
	H = al
	goto z
q:
	ar = *(*int32)(unsafe.Add(a, uint32(L)+104))
	l = ar
	O = N * 24
A:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if as != 0 {
		goto B
	}
C:
	Q = 24
	R = O - Q
	if R != 0 {
		l = l + Q
		O = R
		goto A
	}
	goto r
B:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	if at == b-e {
		S = P
		goto s
	}
	goto C
g:
	return 0
v:
	*(*int32)(unsafe.Add(a, uint32(h))) = l3
	U = 0
	Fn8929(m, U, 2, 8546556, h)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto g
	}
	f = U
	goto a
}
func Fn8073(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, f, g, o, h, p, q, i, e, r, j, s, d, b, c int32
	var t, k, u int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = f + 32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	switch o {
	case 0:
		goto c
	default:
		i = g
	case 10:
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	if e <= 255 {
		goto f
	}
	j = e - 260
	if uint32(j) <= 151 {
		goto g
	}
	d = 0
h:
	if d == 0 {
		goto i
	}
	b = Fn28022(m, d)
	a = m.M
	c = Fn9490(m, b&-8+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	k = c + 16
	if b != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(b+k))) = uint8(u)
	return
b:
	Fn9528(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
a:
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	i = q + 8
	goto e
c:
	h = 0
	Fn11878(m, h, 8657068, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return
f:
	r = *(*int32)(unsafe.Add(a, uint32(e&255<<2)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	return
g:
	s = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[78])))
	d = s
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
j:
	base.MemoryCopy(m, k, d, b)
	goto k
}
func Fn8246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a0, k, f, z, l, a1, ah, ai, A, a2, aj, B, a3, ak, v, al int32
	var am, an, C, a4, ao, ap, D, a5, aq, E, F, G, a6, ar, g, b int32
	var a7, q, a8, a9, ba, bb, bc, bd, be, H, bf, n, as, at, bg, au int32
	var I, bh, av, J, bi, aw, ax, w, ay, az, K, bj, aA, L, bk, aB int32
	var N, O, P, bl, aC, h, c, bm, r, aD, bn, bo, bp, bq, br, bs int32
	var bt, Q, bu, o, aE, aF, bv, aG, R, bw, aH, S, bx, aI, aJ, x int32
	var aK, aL, T, by, aM, U, bz, aN, V, W, X, bA, aO, i, d, bB int32
	var s, bC, bD, bE, bF, bG, bH, bI, Y, bJ, p, aP, aQ, bK, aR, Z int32
	var bL, aS, aa, bM, aT, aU, y, aV, aW, ab, bN, aX, ac, bO, aY, ad int32
	var ae, af, bP, aZ, j, u, t, bQ, bR, bS, bT, bU, bV, bW, ag, bX int32
	var e int32
	a0 = m.G0
	k = a0 - 16
	m.G0 = k
	f = 1
	if l0 == 0 {
		e = f
		goto a
	}
	if l1 == 0 {
		e = f
		goto a
	}
	if uint32(l2) <= uint32(l1) {
		e = f
		goto a
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(z)
	l = k + 12
	if uint32(l2) <= uint32(l1) {
		g = z
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ah = a1 - 48
	switch ah {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3, 4, 5, 6, 7, 8, 9:
		goto u
	default:
		g = z
	}
b:
	b = g
f:
	if b == 0 {
		e = f
		goto a
	}
	if uint32(l2) <= uint32(b) {
		e = f
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a7 != 46 {
		e = f
		goto a
	}
	q = k + 12
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch a8 - 1 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
y:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(bf)
	n = k + 12
	as = b + 1
	at = 0
	if uint32(l2) <= uint32(as) {
		h = at
		goto c
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	au = bg - 48
	switch au {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3, 4, 5, 6, 7, 8, 9:
		goto C
	default:
		h = at
	}
c:
	c = h
g:
	if c == 0 {
		e = f
		goto a
	}
	if uint32(l2) <= uint32(c) {
		e = f
		goto a
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bm != 46 {
		e = f
		goto a
	}
	r = k + 12
	aD = 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	switch bn - aD {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
	}
G:
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(bu)
	o = k + 12
	aE = c + 1
	aF = 0
	if uint32(l2) <= uint32(aE) {
		i = aF
		goto d
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	aG = bv - 48
	switch aG {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3, 4, 5, 6, 7, 8, 9:
		goto K
	default:
		i = aF
	}
d:
	d = i
h:
	if d == 0 {
		e = f
		goto a
	}
	if uint32(l2) <= uint32(d) {
		e = f
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bB != 46 {
		e = f
		goto a
	}
	s = k + 12
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch bC - 1 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	default:
	}
O:
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bJ)
	p = k + 12
	aP = d + 1
	aQ = 0
	if uint32(l2) <= uint32(aP) {
		j = aQ
		goto e
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	aR = bK - 48
	switch aR {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3, 4, 5, 6, 7, 8, 9:
		goto S
	default:
		j = aQ
	}
e:
	u = j
i:
	if u != l2 {
		e = f
		goto a
	}
	t = k + 12
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch bQ - 1 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	default:
	}
W:
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bX)
	e = 0
a:
	m.G0 = k + 16
	return e
u:
	Fn8249(m, l, ah&255)
	a = m.M
	G = l1 + 1
	if uint32(l2) <= uint32(G) {
		g = l2
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ar = a6 - 48
	if 9 < uint32(ar&255) {
		g = G
		goto b
	}
	Fn8249(m, l, ar&255)
	a = m.M
	g = l1 + 2
	goto b
t:
	Fn8249(m, l, 2)
	a = m.M
	v = l1 + 1
	if uint32(l2) <= uint32(v) {
		goto X
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	am = al - 48
	switch am {
	case 0, 1, 2, 3, 4:
		goto Y
	case 5:
		goto Z
	case 6, 7, 8, 9:
		goto aa
	default:
		g = v
		goto b
	}
s:
	ai = 1
	Fn8249(m, l, ai)
	a = m.M
	A = l1 + ai
	if uint32(l2) <= uint32(A) {
		goto ab
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aj = (a2 - 48) & 255
	if 9 < uint32(aj) {
		g = A
		goto b
	}
	Fn8249(m, l, aj)
	a = m.M
	B = l1 + 2
	if uint32(l2) <= uint32(B) {
		g = l2
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ak = (a3 - 48) & 255
	if 9 < uint32(ak) {
		g = B
		goto b
	}
	Fn8249(m, l, ak)
	a = m.M
	b = l1 + 3
	goto f
r:
	Fn8249(m, l, 0)
	a = m.M
	b = l1 + 1
	goto f
ab:
	b = l2
	goto f
X:
	b = l2
	goto f
j:
	Fn8249(m, l, F&255)
	a = m.M
	b = v + E
	goto f
aa:
	E = 1
	F = am
	goto j
Z:
	Fn8249(m, l, 5)
	a = m.M
	ap = 2
	D = l1 + ap
	if uint32(l2) <= uint32(D) {
		g = l2
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aq = a5 - 48
	if uint32(aq&255) < 6 {
		E = ap
		F = aq
		goto j
	}
	g = D
	goto b
Y:
	Fn8249(m, l, (al-48)&255)
	a = m.M
	an = 2
	C = l1 + an
	if uint32(l2) <= uint32(C) {
		g = l2
		goto b
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ao = a4 - 48
	if uint32(ao&255) < 10 {
		E = an
		F = ao
		goto j
	}
	g = C
	goto b
k:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(H)
	goto y
x:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	H = bc + (bd*10 + be*100)
	goto k
w:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	H = ba + bb*10
	goto k
v:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	H = a9
	goto k
C:
	Fn8249(m, n, au&255)
	a = m.M
	P = b + 2
	if uint32(l2) <= uint32(P) {
		h = l2
		goto c
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aC = bl - 48
	if 9 < uint32(aC&255) {
		h = P
		goto c
	}
	Fn8249(m, n, aC&255)
	a = m.M
	h = b + 3
	goto c
B:
	ax = 2
	Fn8249(m, n, ax)
	a = m.M
	w = b + ax
	if uint32(l2) <= uint32(w) {
		goto ac
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	az = ay - 48
	switch az {
	case 0, 1, 2, 3, 4:
		goto ad
	case 5:
		goto ae
	case 6, 7, 8, 9:
		goto af
	default:
		h = w
		goto c
	}
A:
	Fn8249(m, n, 1)
	a = m.M
	I = b + 2
	if uint32(l2) <= uint32(I) {
		goto ag
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	av = (bh - 48) & 255
	if 9 < uint32(av) {
		h = I
		goto c
	}
	Fn8249(m, n, av)
	a = m.M
	J = b + 3
	if uint32(l2) <= uint32(J) {
		h = l2
		goto c
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aw = (bi - 48) & 255
	if 9 < uint32(aw) {
		h = J
		goto c
	}
	Fn8249(m, n, aw)
	a = m.M
	c = b + 4
	goto g
z:
	Fn8249(m, n, 0)
	a = m.M
	c = b + 2
	goto g
ag:
	c = l2
	goto g
ac:
	c = l2
	goto g
l:
	Fn8249(m, n, O&255)
	a = m.M
	c = w + N
	goto g
af:
	N = 1
	O = az
	goto l
ae:
	Fn8249(m, n, 5)
	a = m.M
	L = b + 3
	if uint32(l2) <= uint32(L) {
		h = l2
		goto c
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aB = bk - 48
	if uint32(aB&255) < 6 {
		N = 2
		O = aB
		goto l
	}
	h = L
	goto c
ad:
	Fn8249(m, n, (ay-48)&255)
	a = m.M
	K = b + 3
	if uint32(l2) <= uint32(K) {
		h = l2
		goto c
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aA = bj - 48
	if uint32(aA&255) < 10 {
		N = 2
		O = aA
		goto l
	}
	h = K
	goto c
m:
	*(*uint8)(unsafe.Add(a, uint32(l0+aD))) = uint8(Q)
	goto G
F:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	Q = br + (bs*10 + bt*100)
	goto m
E:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	Q = bp + bq*10
	goto m
D:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	Q = bo
	goto m
K:
	Fn8249(m, o, aG&255)
	a = m.M
	X = c + 2
	if uint32(l2) <= uint32(X) {
		i = l2
		goto d
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aO = bA - 48
	if 9 < uint32(aO&255) {
		i = X
		goto d
	}
	Fn8249(m, o, aO&255)
	a = m.M
	i = c + 3
	goto d
J:
	aJ = 2
	Fn8249(m, o, aJ)
	a = m.M
	x = c + aJ
	if uint32(l2) <= uint32(x) {
		goto ah
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aL = aK - 48
	switch aL {
	case 0, 1, 2, 3, 4:
		goto ai
	case 5:
		goto aj
	case 6, 7, 8, 9:
		goto ak
	default:
		i = x
		goto d
	}
I:
	Fn8249(m, o, 1)
	a = m.M
	R = c + 2
	if uint32(l2) <= uint32(R) {
		goto al
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aH = (bw - 48) & 255
	if 9 < uint32(aH) {
		i = R
		goto d
	}
	Fn8249(m, o, aH)
	a = m.M
	S = c + 3
	if uint32(l2) <= uint32(S) {
		i = l2
		goto d
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aI = (bx - 48) & 255
	if 9 < uint32(aI) {
		i = S
		goto d
	}
	Fn8249(m, o, aI)
	a = m.M
	d = c + 4
	goto h
H:
	Fn8249(m, o, 0)
	a = m.M
	d = c + 2
	goto h
al:
	d = l2
	goto h
ah:
	d = l2
	goto h
n:
	Fn8249(m, o, W&255)
	a = m.M
	d = x + V
	goto h
ak:
	V = 1
	W = aL
	goto n
aj:
	Fn8249(m, o, 5)
	a = m.M
	U = c + 3
	if uint32(l2) <= uint32(U) {
		i = l2
		goto d
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aN = bz - 48
	if uint32(aN&255) < 6 {
		V = 2
		W = aN
		goto n
	}
	i = U
	goto d
ai:
	Fn8249(m, o, (aK-48)&255)
	a = m.M
	T = c + 3
	if uint32(l2) <= uint32(T) {
		i = l2
		goto d
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aM = by - 48
	if uint32(aM&255) < 10 {
		V = 2
		W = aM
		goto n
	}
	i = T
	goto d
o:
	*(*uint8)(unsafe.Add(a, uint32(l0+2))) = uint8(Y)
	goto O
N:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	Y = bG + (bH*10 + bI*100)
	goto o
M:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	Y = bE + bF*10
	goto o
L:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	Y = bD
	goto o
S:
	Fn8249(m, p, aR&255)
	a = m.M
	af = d + 2
	if uint32(l2) <= uint32(af) {
		j = l2
		goto e
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	aZ = bP - 48
	if 9 < uint32(aZ&255) {
		j = af
		goto e
	}
	Fn8249(m, p, aZ&255)
	a = m.M
	j = d + 3
	goto e
R:
	aU = 2
	Fn8249(m, p, aU)
	a = m.M
	y = d + aU
	if uint32(l2) <= uint32(y) {
		goto am
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aW = aV - 48
	switch aW {
	case 0, 1, 2, 3, 4:
		goto an
	case 5:
		goto ao
	case 6, 7, 8, 9:
		goto ap
	default:
		j = y
		goto e
	}
Q:
	Fn8249(m, p, 1)
	a = m.M
	Z = d + 2
	if uint32(l2) <= uint32(Z) {
		goto aq
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aS = (bL - 48) & 255
	if 9 < uint32(aS) {
		j = Z
		goto e
	}
	Fn8249(m, p, aS)
	a = m.M
	aa = d + 3
	if uint32(l2) <= uint32(aa) {
		j = l2
		goto e
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	aT = (bM - 48) & 255
	if 9 < uint32(aT) {
		j = aa
		goto e
	}
	Fn8249(m, p, aT)
	a = m.M
	u = d + 4
	goto i
P:
	Fn8249(m, p, 0)
	a = m.M
	u = d + 2
	goto i
aq:
	u = l2
	goto i
am:
	u = l2
	goto i
p:
	Fn8249(m, p, ae&255)
	a = m.M
	u = y + ad
	goto i
ap:
	ad = 1
	ae = aW
	goto p
ao:
	Fn8249(m, p, 5)
	a = m.M
	ac = d + 3
	if uint32(l2) <= uint32(ac) {
		j = l2
		goto e
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aY = bO - 48
	if uint32(aY&255) < 6 {
		ad = 2
		ae = aY
		goto p
	}
	j = ac
	goto e
an:
	Fn8249(m, p, (aV-48)&255)
	a = m.M
	ab = d + 3
	if uint32(l2) <= uint32(ab) {
		j = l2
		goto e
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aX = bN - 48
	if uint32(aX&255) < 10 {
		ad = 2
		ae = aX
		goto p
	}
	j = ab
	goto e
q:
	*(*uint8)(unsafe.Add(a, uint32(l0+3))) = uint8(ag)
	goto W
V:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	ag = bU + (bV*10 + bW*100)
	goto q
U:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	ag = bS + bT*10
	goto q
T:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	ag = bR
	goto q
}
func Fn8380(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, f, h, p, q, g, c, r, s, t, u int32
	var v, d, e, w, i int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	l = Fn9565(m, k, 8720096, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(o-16)))
	if f == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = -1
	if f == 0 {
		d = g
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if c == 0 {
		d = g
		goto a
	}
	switch q - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	default:
		d = g
	}
a:
	e = d
d:
	if e == -1 {
		goto j
	}
	if e != 0 {
		goto k
	}
	i = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
c:
	m.G0 = b + 16
	return
b:
	return
e:
	h = 0
	Fn11878(m, h, 8998693, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto c
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = v
	goto a
h:
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	e = u
	goto d
g:
	t = *(*int32)(unsafe.Add(a, uint32(c)+276))
	e = int32(uint32(t)>>2) & 1
	goto d
f:
	r = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if r != 0 {
		d = 1
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+104))
	e = base.B2i32(s != 0)
	goto d
j:
	Fn9538(m, 1, 8390685, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto c
k:
	i = 3
	goto l
}
func Fn8448(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, o, p, q, g, r, s, t, u, h, i, v, d, j, k int32
	var e, w, f, l, x, y, z, A, B, C, n int32
	c = m.G0
	b = c + -64
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(c+-32))) = c + -9
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + -8
	if p == 8 {
		goto d
	}
	g = 0
e:
	r = Fn9566(m, o, g, 8992191, c+-48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+48))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	h = *(*int32)(unsafe.Add(a, uint32(u-8)))
	if h == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if d == 0 {
		goto g
	}
	j = 1
	k = 0
	e = Fn12324(m, d, -1, k)
	a = m.M
	if e == k {
		f = j
		goto c
	}
	if d == e {
		f = j
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = base.B2i32(w&255 != 0)
c:
	l = f
h:
	if l != 0 {
		goto i
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	B = Fn13213(m, h, z, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto j
	}
	n = 3
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
b:
	m.G0 = b - -64
	return
d:
	g = l0 + 16
	goto e
a:
	return
f:
	i = 0
	Fn11878(m, i, 8490611, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	l = -1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8827387
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	Fn9538(m, 2, 8684177, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
j:
	n = 2
	goto k
}
func Fn8518(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, q, b, r, s, t, u, i, e, v, j, k, l, w, f, n int32
	var x, o, g, y, c, d, z, p, A int32
	h = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	s = Fn9565(m, r, 8702610, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(u-32)))
	if i != 0 {
		goto d
	}
e:
	Fn11882(m, 8491047, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
f:
	j = 8
	k = b + j
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = m.G0
	f = w - 16
	m.G0 = f
	if l&j == 0 {
		goto g
	}
h:
	x = *(*int32)(unsafe.Add(a, uint32(e)+32))
	o = x
i:
	g = Fn27738(m, o, f+12, l, e+8)
	a = m.M
	if k == 0 {
		goto c
	}
	if g == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = y
c:
	m.G0 = f + 16
	if g == 0 {
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = Fn9490(m, c&-8+24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	p = d + 16
	if c != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(c+p))) = uint8(A)
	goto b
d:
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	if e != 0 {
		goto f
	}
	goto e
g:
	n = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if n != 0 {
		o = n
		goto i
	}
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	base.MemoryCopy(m, p, g, c)
	goto l
}
func Fn8536(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, c, d, l, n, e, o, p, q, r, s int32
	var t, u, v, w, x, y, f int32
	var z int64
	g = m.G0
	b = g - 96
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	i = Fn9565(m, h, 8514543, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(k-32)))
	if c != 0 {
		goto c
	}
d:
	Fn11882(m, 8491047, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
a:
	return
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if n == 1 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if p == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if r == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	u = Fn27730(m, d, t, 0, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto i
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	x = Fn27638(m, d, z, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto j
	}
	f = 3
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	goto b
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto e
	}
	goto d
f:
	e = 0
	Fn11878(m, e, 8917025, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
g:
	Fn9543(m, 2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
h:
	Fn9543(m, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	f = 2
	goto k
}
func Fn8568(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, x, y, z, A, b, o, p, c, q, r, f, g, s int32
	var h, i, t, u, d, v, B, j, k, C, w int32
	var D int64
	e = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if e != 0 {
		goto c
	}
	l = 1
d:
	n = l + l1
	if l2 != 0 {
		goto e
	}
	z = Fn9490(m, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	b = z
g:
	if b != 0 {
		goto h
	}
	o = 0
i:
	if e != 0 {
		goto j
	}
	p = 0
k:
	c = p + b
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if q == 0 {
		d = c
		goto b
	}
	if l1 == 0 {
		d = c
		goto b
	}
	r = 1
	f = l0 + r
	g = c
	s = q
	h = l1 - r
l:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(s)
	i = g + 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if t == 0 {
		d = i
		goto b
	}
	u = 1
	if h != 0 {
		f = f + u
		g = i
		s = t
		h = h - u
		goto l
	}
	d = i
b:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(v)
	if e == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	B = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if B != 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[82]))
	if j == 0 {
		goto a
	}
	if l2 != 0 {
		goto m
	}
	k = 81
n:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == C {
		goto a
	}
	w = j + k<<3
	D = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = D + 1
a:
	return c
c:
	l = 9
	goto d
e:
	x = Fn9441(m, n)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		b = x
		goto g
	}
f:
	return 0
h:
	o = 8
	goto i
j:
	p = o
	goto k
m:
	k = 82
	goto n
}
func Fn8850(m *base.Module, l0 int32) {
	a := m.M
	var r, s, b, f, g, t, u, h, c, i, v, w, j, d, k, x int32
	var y, l, e, n, z, A, o, p, q, B, C, D, E int32
	r = m.G0
	m.G0 = r - 32
	s = m.G0
	if s < 0 {
		goto b
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if g != 0 {
		goto c
	}
	c = f
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if i != 0 {
		goto e
	}
	d = c
f:
	k = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if k != 0 {
		goto g
	}
	e = d
h:
	n = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if n != 0 {
		goto i
	}
	p = e
j:
	q = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if q != 0 {
		goto k
	}
l:
	E = m.G0
	m.G0 = E + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = *(*int32)(unsafe.Add(a, _consts[83]))
	m.T0[t].(func(*base.Module, int32, int32))(m, g, b&1)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
		c = h
		goto d
	}
a:
	return
e:
	v = *(*int32)(unsafe.Add(a, _consts[83]))
	m.T0[v].(func(*base.Module, int32, int32))(m, i, b&1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
	d = j
	goto f
g:
	x = *(*int32)(unsafe.Add(a, _consts[83]))
	m.T0[x].(func(*base.Module, int32, int32))(m, k, b&1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 0
	e = l
	goto h
i:
	z = *(*int32)(unsafe.Add(a, _consts[83]))
	m.T0[z].(func(*base.Module, int32, int32))(m, n, b&1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = 0
	p = o
	goto j
k:
	B = *(*int32)(unsafe.Add(a, _consts[83]))
	m.T0[B].(func(*base.Module, int32, int32))(m, q, b&1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = 0
	goto l
}
func Fn8882(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, n, o, f, g, c, p, q, r, s, t, u, d, b int32
	var e, v, h, w, x, i, y, z, A, B, C, D, E, F int32
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = f + 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(g) <= uint32(p) {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[85]))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = u
	b = s
e:
	e = b + 4
	if d != 0 {
		goto f
	}
	h = e
g:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(w)+52))
	i = m.T0[x].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c, n, b, h-b-4, l, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z != b {
		goto h
	}
i:
	if i == 0 {
		goto j
	}
b:
	F = m.G0
	m.G0 = F + 32
	return i
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	d = f
	b = q
	goto e
a:
	return 0
f:
	if d != 0 {
		goto k
	}
l:
	h = d + e
	goto g
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	base.MemoryCopy(m, e, v, d)
	goto l
h:
	A = *(*int32)(unsafe.Add(a, _consts[84]))
	m.T0[A].(func(*base.Module, int32))(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto i
j:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.T0[D].(func(*base.Module, int32, int32))(m, l0+692, 6)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8930(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, i, j, k, l, d, n, b, o, p, q, r, s, e, t int32
	var u, f, v, w, x, g, y int32
	var z, A int64
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	j = Fn9565(m, i, 8720096, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = Fn11648(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = Fn9466(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 77309411328
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(p)
	z = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	q = int32(*(*uint16)(unsafe.Add(a, _consts[88])))
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(q)
	r = Fn11416(m, b, d, 1, 16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto d
	}
	e = 3
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if t&64 != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	f = u - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto c
	}
	Fn9443(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if w&64 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	g = x - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g != 0 {
		goto b
	}
	Fn9443(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
a:
	return
d:
	e = 2
	goto e
}
func Fn9019(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, k, l, e, b, n, d, o, f, p, q, g, h, r, s int32
	var i, t, u, v int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[89]))
	if e == 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if b != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	g = q
	h = 6
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	r = Fn8995(m, 16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[89]))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 16
	Fn8929(m, 8704738, 8, 9242723, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
c:
	Fn9528(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d = Fn9490(m, b&-8+24)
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
	goto f
g:
	base.MemoryCopy(m, f, n, b)
	goto h
}
func Fn9193(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, o, g, p, q, r, i, s, c, j, k, t, h, l, u int32
	var v, d, w, x, n, y, e, z, A int32
	_ = v
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = -4294967296
	e = 0
c:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if z&1 != 0 {
		goto f
	}
	Fn9443(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return e
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f != 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i == -1 {
		goto h
	}
	s = Fn12030(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	c = s
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if j == 0 {
		e = c
		goto c
	}
	k = 16
	t = m.G0
	h = t - k
	m.G0 = h
	l = Fn27799(m, j+k, h+12, 25711556, 25711560, 1)
	a = m.M
	if l == -1 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, _consts[90]))
	v = Fn27795(m, l, u)
	a = m.M
j:
	m.G0 = h + 16
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if w&64 != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	n = x - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto d
	}
	Fn9443(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	e = c
	goto c
g:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if o&1 != 0 {
		goto k
	}
	q = Fn27952(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	c = q
	goto b
k:
	*(*int32)(unsafe.Add(a, _consts[50])) = 0
	g = Fn12058(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g&127 != 0 {
		c = g
		goto b
	}
	c = int32(uint32(g)>>8) & 255
	goto b
a:
	return 0
h:
	return 0
i:
	*(*int32)(unsafe.Add(a, _consts[50])) = 44
	goto j
f:
	Fn28045(m, b)
	a = m.M
	return e
}
func Fn9213(m *base.Module) {
	a := m.M
	var n, c, b, o, p, q, g, h, e, f, i, r, s, j, k, l int32
	var d int32
	_ = p
	n = m.G0
	c = n - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, _consts[91]))
	if 1000 <= uint32(b) {
		goto a
	}
	if uint32(b) <= 7 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[94]))
	h = b - 8
	e = *(*int32)(unsafe.Add(a, _consts[95]))
	if uint32(e) <= uint32(h) {
		goto c
	}
	j = b
	k = g
d:
	l = j
	d = k + h*12
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, _consts[93])) = d
	*(*int32)(unsafe.Add(a, _consts[91])) = l + 1
f:
	m.G0 = c + 16
	return
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn8929(m, 0, 2, 8668516, c)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = 25563392
		q = *(*int32)(unsafe.Add(a, _consts[92]))
		*(*int32)(unsafe.Add(a, _consts[92])) = q + 1
		goto f
	}
g:
	return
b:
	l = b
	d = b*12 + 25563404
	goto e
c:
	if e != 0 {
		goto h
	}
	f = 8
i:
	i = Fn9491(m, g, f*12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = f
	*(*int32)(unsafe.Add(a, _consts[94])) = i
	s = *(*int32)(unsafe.Add(a, _consts[91]))
	j = s
	k = i
	goto d
h:
	f = e << 1
	goto i
}
func Fn9435(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, D, E, i, b, F, G, H, j, I, J, K, k, f, L, l int32
	var N, O, d, n, o, p, g, q, r, P, Q, R, s, c, S, T int32
	var U, t, V, W, X, u, h, Y, v, Z, aa, e, w, x, y, z int32
	var A, B, ab, ac int32
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = *(*int32)(unsafe.Add(a, uint32(E+l1<<5)+20))
	if i != 0 {
		goto d
	}
e:
	ac = m.G0
	m.G0 = ac + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b = i
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if F < 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	d = J
a:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	o = 24
	p = *(*int32)(unsafe.Add(a, uint32(n+l1*o)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	q = n + g*o
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if p&(r^-1) != 0 {
		goto h
	}
i:
	if d != 0 {
		b = d
		goto f
	}
	goto e
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	k = j
	f = 0
k:
	L = *(*int32)(unsafe.Add(a, uint32(f+K)))
	if L == l1 {
		goto l
	}
	l = k - 1
	if l != 0 {
		k = l
		f = f + 4
		goto k
	}
	d = 0
	goto a
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(b)+48))
	j = *(*int32)(unsafe.Add(a, uint32(G+H*56)+20))
	if j != 0 {
		goto j
	}
	d = 0
	goto a
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N+f)))
	d = O
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(q))) = p | r
	P = m.G0
	m.G0 = P - 32
	Q = m.G0
	if Q < 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = *(*int32)(unsafe.Add(a, uint32(R+g<<5)+20))
	if s != 0 {
		goto n
	}
o:
	ab = m.G0
	m.G0 = ab + 32
	goto i
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	c = s
p:
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if S < 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+56))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	e = W
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	x = 24
	y = *(*int32)(unsafe.Add(a, uint32(w+g*x)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+44))
	A = w + z*x
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if y&(B^-1) != 0 {
		goto r
	}
s:
	if e != 0 {
		c = e
		goto p
	}
	goto o
t:
	X = *(*int32)(unsafe.Add(a, uint32(c)+64))
	u = t
	h = 0
u:
	Y = *(*int32)(unsafe.Add(a, uint32(h+X)))
	if Y == g {
		goto v
	}
	v = u - 1
	if v != 0 {
		u = v
		h = h + 4
		goto u
	}
	e = 0
	goto b
q:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = *(*int32)(unsafe.Add(a, uint32(c)+48))
	t = *(*int32)(unsafe.Add(a, uint32(T+U*56)+20))
	if t != 0 {
		goto t
	}
	e = 0
	goto b
v:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+h)))
	e = aa
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(A))) = y | B
	Fn9435(m, l0, z)
	a = m.M
	goto s
}
func Fn9616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, g, f, h, i, j, d, e, k, l, n int32
	c = m.G0
	b = c + -64
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if l0 == g {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch l0 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	Fn11872(m, l3, 8503383, c+-48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	m.G0 = b - -64
	return
c:
	if l0 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f&768 == 0 {
		goto f
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Fn11872(m, l3, 8871387, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
f:
	if l0 == 1 {
		goto a
	}
	if f&3072 == 0 {
		goto a
	}
	goto g
b:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	Fn11872(m, l3, 8464491, c+-16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	Fn11872(m, l3, 8503977, c+-32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn9761(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, i, j, f, g, h, r, k, c, s, t, d int32
	var u, v, l, w, x, y, e, z, A int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	p = Fn9565(m, o, 8632055, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == -1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	e = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if z&64 != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
a:
	m.G0 = b + 16
	return
b:
	return
d:
	j = *(*int32)(unsafe.Add(a, _consts[77]))
	if j != 0 {
		goto f
	}
g:
	c = 0
c:
	if c != 0 {
		goto h
	}
	l = 0
	Fn11878(m, l, 8513898, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
f:
	f = j
i:
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != 0 {
		goto j
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if k != 0 {
		f = k
		goto i
	}
	goto g
j:
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if r != 1 {
		c = h
		goto c
	}
	if h != 0 {
		c = h
		goto c
	}
	goto k
h:
	Fn11872(m, 8192, 8910924, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[59]))
	if t != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&64 == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
}
func Fn9763(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, p, z, b, q, r, s, t, A, u, B, C, v, e, f int32
	var g, D, w, c, E, x, F, h, i, j, k, G, l, y, d, H int32
	var I int32
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(o) {
		goto f
	}
	if o != 0 {
		goto g
	}
h:
	Fn11872(m, 8192, 8910865, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[59]))
	if C != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[77]))
	if v != 0 {
		goto i
	}
j:
	c = 0
d:
	if c == 0 {
		goto k
	}
	l = c
e:
	y = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if y != 0 {
		goto l
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
c:
	return
l:
	d = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if H&64 != 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto c
b:
	Fn9530(m, i, k, 0, j, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
f:
	p = 1
	Fn9529(m, 0, p)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		h = 0
		i = p
		j = n
		k = n
		goto b
	}
a:
	return
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	x = Fn10044(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if x != 0 {
		l = x
		goto e
	}
	h = b
	i = r
	j = q
	k = s
	goto b
g:
	b = l0 + 48
	q = 32
	r = 9
	s = 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 6 {
		goto n
	}
	if t != 8 {
		h = b
		i = r
		j = q
		k = s
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if u != 0 {
		l = u
		goto e
	}
	goto h
i:
	e = v
o:
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != 0 {
		goto p
	}
q:
	w = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if w != 0 {
		e = w
		goto o
	}
	goto j
p:
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if D != 1 {
		c = g
		goto d
	}
	if g != 0 {
		c = g
		goto d
	}
	goto q
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn9810(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, n, o, h, i, j, b, k, p, q, r, c, s, e, t, u int32
	var f, v, w, d, x, y, l, z, A int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if n&8 != 0 {
		goto d
	}
	h = 0
e:
	if g != 0 {
		goto f
	}
	i = 0
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = b + 48
	p = *(*int32)(unsafe.Add(a, uint32(b)+204))
	q = *(*int32)(unsafe.Add(a, uint32(b)+208))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+54)))
	if r&4 == 0 {
		goto h
	}
	c = Fn9474(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.MemoryCopy(m, c, k, int32(156))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if t&64 != 0 {
		f = c
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
	f = c
b:
	Fn10039(m, f, p, q, l1, g, i, h, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn10763(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if x&64 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	l = y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto c
	}
	Fn9443(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	Fn9443(m, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	return
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	h = o
	goto e
f:
	i = l0 + 48
	goto g
h:
	f = k
	goto b
a:
	return
}
func Fn9818(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, k, l, v, w, x, n, o, p, y, q, d, r, s, f, z int32
	var t, u, A, g, h, i, j, B, C, b, c, D int32
	e = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(k-3) <= 4294967293 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[96]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+84))
	n = l0 + 48
	o = 9
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p != 8 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	q = y
f:
	if k == 1 {
		goto g
	}
	d = l0 - -64
	r = 0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if s == 8 {
		goto h
	}
	f = 0
	switch s - 1 {
	case 0:
		b = f
		c = r
		goto a
	default:
	case 5:
		goto i
	}
	t = 2
	u = Fn9547(m, d, t)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if u != 0 {
		b = f
		c = u
		goto a
	}
	g = t
	h = d
	i = o
	j = 35
c:
	Fn9530(m, i, g, 0, j, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	return
a:
	Fn9817(m, l1, l0+16, q, b, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	return
h:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	b = C
	c = r
	goto a
d:
	l = 1
	Fn9529(m, l, 2)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		g = e
		h = e
		i = l
		j = 0
		goto c
	}
b:
	return
e:
	if p == 1 {
		q = e
		goto f
	}
	g = 1
	h = n
	i = o
	j = 19
	goto c
g:
	b = 0
	c = x
	goto a
i:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	b = f
	c = z
	goto a
}
func Fn9841(m *base.Module) {
	a := m.M
	var b, c, h, d, i, j, k, l, e, n, o, p, f, q, r, s int32
	var g, t, u, v int32
	b = *(*int32)(unsafe.Add(a, _consts[97]))
	if b == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c&64 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	d = h - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto b
	}
	if c&128 != 0 {
		goto c
	}
	Fn9443(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[97])) = 0
	Fn11759(m, 25637616)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn11759(m, 25637908)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn11759(m, 25637976)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[98]))
	if e != 0 {
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(a, _consts[99]))
	if f != 0 {
		goto f
	}
g:
	g = *(*int32)(unsafe.Add(a, _consts[100]))
	if g != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, _consts[101])) = 0
	return
c:
	Fn28045(m, b)
	a = m.M
	goto b
a:
	return
d:
	Fn11320(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn9487(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = 0
	goto e
f:
	Fn11320(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[99]))
	Fn9487(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = 0
	goto g
h:
	Fn11320(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[100]))
	Fn9487(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = 0
	goto i
}
func Fn10039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var i, a, c, j, k, l, d, e, n, f, g, o, h, p, q int32
	i = m.G0
	a = i - 96
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 48
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = l4
	if l3 != 0 {
		goto d
	}
	c = a + 80
e:
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = l6
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = l5
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = l7
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l2
	j = Fn10037(m, a+32, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[59]))
	if l != 0 {
		goto b
	}
	d = 9357320
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if e != 0 {
		goto f
	}
	f = d
	g = d
g:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(a))) = f
	h = 16
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = o + h
	Fn11874(m, h, 8558864, a)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = l3
	goto e
b:
	if l3 == 0 {
		goto h
	}
c:
	m.G0 = a + 96
	return
a:
	return
f:
	n = *(*int32)(unsafe.Add(b, uint32(e)+4))
	f = n + 16
	g = 9159636
	goto g
h:
	Fn11805(m, a+80)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10363(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, f, c, q, D, E, F, G, H, I, J, b, k, r, K, s int32
	var l, t, g, h, L, u, N, O, v, n, w, o, i, P, Q, d int32
	var R, S, T, x, U, y, V, z, A, j, W, X, B, p, Y, Z int32
	var e int32
	C = m.G0
	f = C - 16
	m.G0 = f
	c = l1
i:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q != 4 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	d = D
k:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if R&4 != 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(y+(V|d)<<2)))
	if z != -1 {
		goto m
	}
d:
	p = 0
n:
	if p != 0 {
		e = p
		goto a
	}
e:
	Y = Fn10087(m, l0, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	e = Y
a:
	m.G0 = f + 16
	return e
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(k+(r|K)<<2)))
	if s == -1 {
		goto o
	}
	l = s + k
	t = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if t == b {
		o = l
		goto g
	}
	g = l
	h = t
p:
	L = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if L != r {
		goto c
	}
	if h == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+12))
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if u != N {
		goto c
	}
	O = Fn28009(m, h+16, b+16, u)
	a = m.M
	if O == 0 {
		o = g
		goto g
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if v == -1 {
		goto q
	}
	n = v + k
	w = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if w != b {
		g = n
		h = w
		goto p
	}
	o = n
g:
	i = o
h:
	if i != 0 {
		e = i
		goto a
	}
	P = Fn10089(m, l0, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	e = P
	goto a
r:
	G = Fn10098(m, l0, c, f+8, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	switch G - 4 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	}
	e = 0
	goto a
u:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	c = F + 8
	goto i
v:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	b = E
	goto f
j:
	switch q - 6 {
	case 0:
		goto v
	default:
		goto r
	case 4:
		goto u
	}
s:
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = J
	goto k
t:
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b = I
	goto f
b:
	return 0
o:
	i = 0
	goto h
q:
	i = 0
	goto h
l:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(S) <= uint32(d) {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = T + d<<4
	U = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if U == 0 {
		goto e
	}
	e = x
	goto a
m:
	A = z
w:
	j = A + y
	W = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if W != d {
		goto x
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if X == 0 {
		p = j
		goto n
	}
x:
	B = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if B != -1 {
		A = B
		goto w
	}
	goto d
	goto d
}
func Fn10396(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, q, r, g, s, t, c, u, v, h, w, x, d, y, i int32
	var z, j, A, B, C, e, D, k, E, l, F, G, H, f, I, n int32
	var J, o, K, L, N int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q == 12 {
		goto e
	}
	g = b
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u == 12 {
		goto g
	}
	h = c
h:
	Fn10397(m, g, l0+s, h, l1, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if y == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	j = z - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11804(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if D == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	l = E - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11804(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if I == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	o = J - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11804(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	return N + 56
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	g = r
	goto f
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	h = v
	goto h
a:
	return 0
}
func Fn10418(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, p, q, b, r, e, j, s, t, f, u, c, v, g, w int32
	var x, h, k, y, z, i, A, l, B, n, C, D, E int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if p == 12 {
		goto e
	}
	b = d
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 10 {
		f = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	j = e + 8
	s = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if s == 0 {
		f = j
		goto a
	}
	Fn11182(m, e, 0, l1, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	c = j
g:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if v == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + x
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if k&65280 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
c:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if A == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11804(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	return E + 28
e:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	b = q
	goto f
a:
	Fn11702(m, f)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		c = f
		goto g
	}
b:
	return 0
}
func Fn10424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, p, q, b, r, e, j, s, t, f, u, c, v, g, w int32
	var x, h, k, y, z, i, A, l, B, n, C, D, E int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if p == 12 {
		goto e
	}
	b = d
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 10 {
		f = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	j = e + 8
	s = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if s == 0 {
		f = j
		goto a
	}
	Fn11182(m, e, 0, l1, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	c = j
g:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if v == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + x
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if k&65280 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
c:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if A == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11804(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	return E + 28
e:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	b = q
	goto f
a:
	Fn11704(m, f)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		c = f
		goto g
	}
b:
	return 0
}
func Fn10898(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, d, l, n, o, e, f, p, q, r, g, h, s, c int32
	var i, t, u int32
	_, _ = n, q
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, _consts[59]))
	if j != 0 {
		c = l1
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = k & 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if d != 18 {
		goto b
	}
	if b != 0 {
		goto c
	}
	n = 25493620
	o = *(*int32)(unsafe.Add(a, _consts[102]))
	e = o - 1
	*(*int32)(unsafe.Add(a, _consts[102])) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if e == 0 {
		goto d
	}
e:
	p = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if p != 1 {
		c = f
		goto a
	}
	i = f
f:
	t = Fn10127(m, l0, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto g
	}
	return t
a:
	return c
h:
	if b == 0 {
		goto i
	}
	q = 25493620
	r = *(*int32)(unsafe.Add(a, _consts[102]))
	g = r - 1
	*(*int32)(unsafe.Add(a, _consts[102])) = g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if g == 0 {
		goto j
	}
k:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if s == 1 {
		i = h
		goto f
	}
	c = h
	goto a
b:
	if d == 34 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+l)+8)) = b | 2
	return l1 + 28
c:
	return l1 + 56
d:
	*(*int32)(unsafe.Add(a, _consts[102])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto e
i:
	return l1 + 56
j:
	*(*int32)(unsafe.Add(a, _consts[102])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
g:
	return 0
}
func Fn11046(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, c, d, n, e, f, b, o, p, g, q, h, r, s int32
	var t, u, v, w, x, y, i, z, A, B, C int32
	_ = x
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + l
	d = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	n = *(*int32)(unsafe.Add(a, _consts[104]))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = *(*int32)(unsafe.Add(a, uint32(n+e<<2)))
	b = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if b&d != 0 {
		goto d
	}
	g = b
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if q == 1 {
		goto f
	}
	h = 25643192
g:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, uint32(g+r<<2)))
	if s != 3 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, _consts[105]))
	v = *(*int32)(unsafe.Add(a, uint32(u+e<<2)))
	m.T0[v].(func(*base.Module, int32))(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
i:
	x = 25493620
	y = *(*int32)(unsafe.Add(a, _consts[102]))
	i = y - 1
	*(*int32)(unsafe.Add(a, _consts[102])) = i
	if i == 0 {
		goto j
	}
k:
	z = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if z == 1 {
		goto l
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = m.G0
	m.G0 = C + 32
	return B + 28
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, uint32(o+b)))
	g = p
	goto e
f:
	h = 25643196
	goto g
h:
	Fn10079(m, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto i
	}
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, _consts[102])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
l:
	Fn10114(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11103(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, l, n, e, o, p, q, b, r, s, t, h, i, u int32
	var v, f, w, j, x, k, y, z, A int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if g&6 != 0 {
		goto c
	}
	e = l0 + c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch o {
	case 0:
		goto d
	default:
		b = e
	case 10:
		goto e
	}
a:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r == 7 {
		goto f
	}
	i = 2
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if u&6 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if w == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	k = x - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11804(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
b:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+A)+8)) = i
	return l1 + 28
c:
	if g == 2 {
		goto i
	}
	d = l0 + c
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if l != 10 {
		b = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	b = n + 8
	goto a
i:
	b = l0 + c
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	b = q + 8
	goto a
d:
	Fn10105(m, c, l0)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		b = 25638056
		goto a
	}
h:
	return 0
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != 0 {
		goto j
	}
	h = 3
k:
	i = h
	goto g
j:
	h = 2
	goto k
}
func Fn11106(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, l, n, e, o, p, q, b, r, s, t, h, i, u int32
	var v, f, w, j, x, k, y, z, A int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if g&6 != 0 {
		goto c
	}
	e = l0 + c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch o {
	case 0:
		goto d
	default:
		b = e
	case 10:
		goto e
	}
a:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r == 7 {
		goto f
	}
	i = 3
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if u&6 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if w == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	k = x - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11804(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
b:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+A)+8)) = i
	return l1 + 28
c:
	if g == 2 {
		goto i
	}
	d = l0 + c
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if l != 10 {
		b = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	b = n + 8
	goto a
i:
	b = l0 + c
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	b = q + 8
	goto a
d:
	Fn10105(m, c, l0)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		b = 25638056
		goto a
	}
h:
	return 0
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != 0 {
		goto j
	}
	h = 2
k:
	i = h
	goto g
j:
	h = 3
	goto k
}
func Fn11206(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, c, h, i, f, j, k, l, r, g, n, s, d int32
	var t, e, u, v int32
	var w int64
	o = m.G0
	b = o - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if h != 3 {
		goto e
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if i&1 != 0 {
		e = 8647447
		goto a
	}
	if i&2 != 0 {
		e = 8591071
		goto a
	}
	f = c + 192
	j = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if j&65280 == 0 {
		d = f
		goto b
	}
	if j&255 == 10 {
		goto f
	}
	g = f
g:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = s + 1
	d = g
b:
	w = *(*int64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l1))) = w
c:
	m.G0 = b + 16
	return
d:
	Fn9528(m)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto c
	}
h:
	return
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	u = *(*int32)(unsafe.Add(a, _consts[106]))
	Fn11878(m, u, 8573829, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto h
	}
	goto c
i:
	e = 8920791
	goto a
e:
	if h != 0 {
		goto i
	}
	e = 8904265
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	l = k + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if r == 0 {
		d = l
		goto b
	}
	g = l
	goto g
}
func Fn11267(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, c, f, o, g, h, p, q, r, s, i, j, k, l, t int32
	var u, v, w, d, x, e int32
	n = m.G0
	b = n - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = c << 1
	if 33554432 <= uint32(c) {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if p&128 != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = g << 2
	j = s<<4 - i
	k = c<<5 | 8
	l = i + h
	if l1 != 0 {
		goto f
	}
	v = Fn9492(m, l, k, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
b:
	if d == 0 {
		e = -1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d - x<<2
	e = 0
c:
	m.G0 = b + 16
	return e
d:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn9438(m, l1, 9229820, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		e = -1
		goto c
	}
a:
	return 0
e:
	q = Fn9497(m, h+g<<2, c<<5|8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
	goto b
f:
	t = Fn9506(m, l, k, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
	goto b
}
func Fn11453(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, q, r, d, b, h, s, t, u, v, i, w, x, y, e int32
	var z, A, c, B, j, k, l, C, g, n, D, f, E, F int32
	var G int64
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if b == 0 {
		goto g
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if t != 0 {
		e = b
		goto c
	}
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+52)) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	i = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if i == 0 {
		e = b
		goto c
	}
	m.T0[i].(func(*base.Module, int32))(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[59]))
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+48))
	e = y
c:
	z = *(*int32)(unsafe.Add(a, uint32(e)+64))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c = m.T0[A].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j&65280 == 0 {
		f = c
		goto d
	}
	if j&255 == 10 {
		goto h
	}
	g = c
i:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = D + 1
	f = g
d:
	G = *(*int64)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l1))) = G
a:
	F = m.G0
	m.G0 = F + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn9528(m)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto a
	}
b:
	return
g:
	h = 0
	Fn11878(m, h, 8895155, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
h:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = k + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if C == 0 {
		f = l
		goto d
	}
	g = l
	goto i
}
func Fn11495(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, q, r, s, c, d, t, e, i, j, f, u, k, v int32
	var w, x, y, z, g, l, n, h int32
	var A, B int64
	_ = u
	b = Fn9463(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = Fn9500(m, p, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	c = *(*int32)(unsafe.Add(a, _consts[107]))
	d = *(*int32)(unsafe.Add(a, _consts[108]))
	if c < d {
		goto b
	}
	e = d - -64
	i = c + 1
	if i < e {
		goto c
	}
	j = i
d:
	f = e + (d^-1+j)&-64
	*(*int32)(unsafe.Add(a, _consts[108])) = f
	u = 25642780
	k = *(*int32)(unsafe.Add(a, _consts[109]))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if v == 1 {
		goto e
	}
	y = Fn9495(m, k, 4, f, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = y
f:
	*(*int32)(unsafe.Add(a, _consts[109])) = g
	l = *(*int32)(unsafe.Add(a, _consts[107]))
	n = l
	h = g + l<<2
g:
	*(*int32)(unsafe.Add(a, _consts[111])) = h + 4
	*(*int32)(unsafe.Add(a, _consts[107])) = n + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	return
a:
	return
b:
	t = *(*int32)(unsafe.Add(a, _consts[111]))
	n = c
	h = t
	goto g
c:
	j = e
	goto d
e:
	w = Fn9496(m, k, 4, f, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = w
	goto f
}
func Fn11496(m *base.Module, l0 int32) {
	a := m.M
	var b, j, e, k, f, l, n, o, p, q, r, c, s, g, t, u int32
	var v, w, d, x, h, y, z, A, B int32
	var i int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if j&4 != 0 {
		goto d
	}
	Fn11805(m, b+24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	g = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u&-1008 != 0 {
		goto c
	}
	Fn11215(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	Fn9628(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z&-1008 != 0 {
		goto b
	}
	Fn11215(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = i
g:
	Fn9443(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	f = k - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o&-1008 != 0 {
		goto g
	}
	Fn11215(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn9443(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
h:
	Fn11600(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn9443(m, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
a:
	return
e:
	Fn11600(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
f:
	Fn11600(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11620(m *base.Module, l0 int32) {
	a := m.M
	var b, i, j, e, k, l, f, n, o, c, p, q, g, r, s, t int32
	var d, u, v, h, w int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if i == 2 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if k&64 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	f = l - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto c
	}
	Fn28045(m, e)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n != 0 {
		goto d
	}
	Fn11622(m, b, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if c == 0 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if p&64 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	g = q - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	Fn11320(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if s&128 != 0 {
		goto g
	}
	Fn9443(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if d != 0 {
		goto h
	}
i:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if w&2 == 0 {
		goto j
	}
k:
	return
f:
	Fn11621(m, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
g:
	Fn28045(m, c)
	a = m.M
	goto b
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&64 != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	h = v - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto e
	}
	Fn28045(m, d)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto i
j:
	Fn28045(m, b)
	a = m.M
	goto k
}
func Fn12009(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, g, d, h, i, e, b int32
	a = 0
	if l0 < a {
		b = a
	} else {
		f = *(*int32)(unsafe.Add(c, _consts[112]))
		if f <= l0 {
			b = a
		} else {
			g = *(*int32)(unsafe.Add(c, _consts[113]))
			d = g + l0*12
			h = int32(*(*uint8)(unsafe.Add(c, uint32(d))))
			if h != 1 {
				b = a
			} else {
				i = int32(*(*uint8)(unsafe.Add(c, uint32(d)+2)))
				if i != 0 {
					e = 2
				} else {
					e = 1
				}
				b = e
			}
		}
	}
	return b
}
func Fn12037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, b, e, f, g, n, o, h, i, j, p, k, q, r, s, d int32
	var t, u, c int32
	_, _, _ = n, r, t
	l = m.G0
	b = l - 80
	m.G0 = b
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	switch e - 1 {
	case 0:
		f = 4
		g = e
		goto d
	case 1:
		goto f
	default:
		c = -6
	}
a:
	m.G0 = b + 80
	return c
d:
	n = Fn27833(m, g, l0+f, b+32, 46)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	i = 8
	if l1 == 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	if l5&1 != 0 {
		goto e
	}
	j = b + 32
	p = Fn28022(m, j)
	a = m.M
	k = m.Gophper.Dns_reverse(m, j, p, l1, l2-1)
	a = m.M
	if k < 0 {
		goto e
	}
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+k))) = uint8(q)
c:
	d = 0
	if l3 == d {
		c = d
		goto a
	}
	if l4 == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = (h<<(uint(i)%32) | int32(uint32(h)>>(uint(i)%32))) & 65535
	t = Fn27984(m, l3, l4, 8963206, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	c = d
	goto a
f:
	f = 8
	g = 2
	goto d
b:
	return 0
e:
	if l5&8 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 32
	r = Fn27984(m, l1, l2, 8580673, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto c
g:
	c = -2
	goto a
}
func Fn12097(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, Z, b, r, s, e, aa, ab, c, t, ac, ad, u, v, F, ae int32
	var G, H, I, w, x, af, y, J, i, d, j, z, ag, K, L, A int32
	var f, B, g, C, ah, ai, D, N, O, P, k, l, aj, ak, al, Q int32
	var am, R, n, an, ao, E, S, ap, o, p, T, U, aq, V, ar, W int32
	var X, Y int32
	var q int64
	_ = aa
	h = 0
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Z == h {
		goto d
	}
	b = l1
	r = l2
	s = h
	e = h
e:
	aa = 8389068
	ab = m.G0
	c = ab - 32
	m.G0 = c
	t = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if t != 0 {
		goto f
	}
g:
	ad = Fn28014(m, b, base.I32_extend8_s(t))
	a = m.M
	i = ad
a:
	m.G0 = c + 32
	d = i - b
	j = -104
h:
	z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	ag = Fn28022(m, z)
	a = m.M
	if ag != d {
		goto c
	}
	if d == 0 {
		goto i
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if K != 0 {
		goto j
	}
	P = b
k:
	k = P
	l = 0
b:
	aj = Fn27873(m, l)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	al = Fn27873(m, ak)
	a = m.M
	Q = aj - al
l:
	if Q != 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116])))
	o = am | r
	p = s
	T = e
m:
	U = b + d
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	V = U + base.B2i32(aq == 124)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if ar != 0 {
		b = V
		r = o
		s = p
		e = T
		goto e
	}
	if p != 0 {
		goto n
	}
	W = o
o:
	X = W
	Y = p
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	return
d:
	X = l2
	Y = h
	goto p
q:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = q
	u = 8389069
	v = t
r:
	F = c + int32(uint32(v)>>3)&28
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = int32(int64(ae) | int64(G<<(uint(v)%32)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if H != 0 {
		u = u + G
		v = H
		goto r
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if I == 0 {
		i = b
		goto a
	}
	w = b
	x = I
s:
	af = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(x)>>3)&28)))
	if int32(uint32(af)>>(uint(x)%32))&1 != 0 {
		i = w
		goto a
	}
	y = w + 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if J != 0 {
		w = y
		x = J
		goto s
	}
	i = y
	goto a
f:
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if ac != 0 {
		goto q
	}
	goto g
t:
	n = Fn9497(m, s, d+e+2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto u
	}
	if e != 0 {
		goto v
	}
	E = 0
w:
	if d != 0 {
		goto x
	}
y:
	S = E + d
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(n+S))) = uint8(ap)
	o = r
	p = n
	T = S
	goto m
c:
	R = j + 8
	if R != 0 {
		j = R
		goto h
	}
	goto t
i:
	Q = 0
	goto l
j:
	L = 1
	A = z + L
	f = b
	B = d - L
	g = K
z:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if C == 0 {
		k = f
		l = g
		goto b
	}
	if B == 0 {
		k = f
		l = g
		goto b
	}
	if g != C {
		goto A
	}
B:
	D = 1
	N = f + D
	O = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if O != 0 {
		A = A + D
		f = N
		B = B - D
		g = O
		goto z
	}
	P = N
	goto k
A:
	ah = Fn27873(m, g)
	a = m.M
	ai = Fn27873(m, C)
	a = m.M
	if ah != ai {
		k = f
		l = g
		goto b
	}
	goto B
u:
	return
v:
	ao = 124
	*(*uint8)(unsafe.Add(a, uint32(n+e))) = uint8(ao)
	E = e + 1
	goto w
x:
	base.MemoryCopy(m, E+n, b, d)
	goto y
n:
	W = o | 8388608
	goto o
}
func Fn12130(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var B, b, c, i, d, j, C, D, E, k, F, l, G, n, o, e int32
	var H, I, p, f, g, q, h, r, s, J, t, K, L, u, v, N int32
	var O, P, w, x, Q, y, R, S, z, T, U, A int32
	_, _ = O, T
	B = m.G0
	b = B - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[118]))
	if c == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if C&4 != 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l+(G|d)<<2)))
	if n == -1 {
		f = j
		goto b
	}
	o = n
g:
	e = o + l
	H = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if H != d {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if I != 0 {
		goto c
	}
	g = e
d:
	if g != 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	h = base.I32_wrap_i64(l1)
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if q != 0 {
		u = q
		v = h
		goto i
	}
	r = h
j:
	s = Fn9467(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = s
	t = 0
	Fn11260(m, s, 8, t, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[118]))
	u = L
	v = r
i:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = Fn11310(m, u, N, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	w = *(*int32)(unsafe.Add(a, _consts[119]))
	if w != 0 {
		goto k
	}
	x = Fn9467(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = x
	y = 0
	Fn11260(m, x, 8, y, y)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[119]))
	z = S
l:
	T = Fn11310(m, z, v, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	A = 1
m:
	m.G0 = b + 16
	return A
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	i = base.I32_wrap_i64(l1)
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	r = i
	goto j
b:
	g = f
	goto d
f:
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(d) < uint32(D) {
		goto n
	}
o:
	g = 0
	goto d
n:
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = E + d<<4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if F != 0 {
		f = k
		goto b
	}
	goto o
p:
	f = j
	goto b
c:
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if p != -1 {
		o = p
		goto g
	}
	goto p
h:
	m.Gophper.Obj_release(m, l1)
	a = m.M
	A = 0
	goto m
a:
	return 0
k:
	z = w
	goto l
}
func Fn12176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, c, g, h, i, d, j, k, l, n, e, o, p, q, r, s int32
	var f, t, u, v int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l4 == 0 {
		goto f
	}
	if l0 == b {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = Fn28015(m, d, j)
	a = m.M
	if k != 0 {
		goto g
	}
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 != l {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if n != 1 {
		*(*int32)(unsafe.Add(a, uint32(l1)+28)) = l3
		return
	}
a:
	return
b:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if q != l2 {
		goto h
	}
d:
	if l3 != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 1
	return
g:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l0 == e {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = Fn28015(m, d, o)
	a = m.M
	if p != 0 {
		goto a
	}
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c == g {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if c == i {
		goto b
	}
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l3
	s = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = s + f
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if t != f {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if u != 2 {
		goto e
	}
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+54)) = uint8(v)
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 4
	goto a
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if l2 != r {
		goto i
	}
	goto d
	goto d
}
func Fn12270(m *base.Module) {
	a := m.M
	var h, i, j, c, k, l, d, n, o, e, p, q, f, r, s, g int32
	var t, u, v int32
	var b int64
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[120]))
	if j != 0 {
		goto d
	}
e:
	v = m.G0
	m.G0 = v + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = *(*int32)(unsafe.Add(a, _consts[121]))
	if c != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, _consts[123]))
	if d != 0 {
		goto h
	}
i:
	e = *(*int32)(unsafe.Add(a, _consts[124]))
	if e != 0 {
		goto j
	}
k:
	f = *(*int32)(unsafe.Add(a, _consts[125]))
	if f != 0 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, _consts[126]))
	if g != 0 {
		goto n
	}
b:
	*(*int32)(unsafe.Add(a, _consts[127])) = 0
	b = 0
	*(*int64)(unsafe.Add(a, _consts[128])) = b
	*(*int64)(unsafe.Add(a, _consts[126])) = b
	*(*int64)(unsafe.Add(a, _consts[124])) = b
	*(*int64)(unsafe.Add(a, _consts[123])) = b
	*(*int64)(unsafe.Add(a, _consts[121])) = b
	*(*int64)(unsafe.Add(a, _consts[129])) = b
	goto e
f:
	k = *(*int32)(unsafe.Add(a, _consts[122]))
	m.T0[k].(func(*base.Module, int32))(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto g
	}
a:
	return
h:
	n = *(*int32)(unsafe.Add(a, _consts[122]))
	m.T0[n].(func(*base.Module, int32))(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto i
j:
	p = *(*int32)(unsafe.Add(a, _consts[122]))
	m.T0[p].(func(*base.Module, int32))(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto k
l:
	r = *(*int32)(unsafe.Add(a, _consts[122]))
	m.T0[r].(func(*base.Module, int32))(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto m
n:
	t = *(*int32)(unsafe.Add(a, _consts[122]))
	m.T0[t].(func(*base.Module, int32))(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12311(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, N, O, v, i, j, f, w, x, g, k, y, z, d, l, n int32
	var o, A, B, p, e, C, D, E, F, G, H, q, r, P, Q, h int32
	var R, I, s, J, K, L, t, u, S, T, U, b int32
	_ = R
	c = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if l1 == N {
		b = c
		goto a
	}
	if l1 != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if L == 2147483647 {
		b = c
		goto a
	}
	t = K
	u = L
e:
	S = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if u < S {
		b = c
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	U = *(*int32)(unsafe.Add(a, uint32(T+u*20)))
	b = U
a:
	return b
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	v = *(*int32)(unsafe.Add(a, uint32(O)+24))
	i = base.I32_rotl(v, int32(15))
	j = v ^ 15104
	f = 0
f:
	w = l1 + f
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if x == 0 {
		d = i
		l = j
		goto b
	}
	g = (j + x) * 9
	k = base.I32_rotl(g+i, int32(7)) * 5
	if f == -2 {
		d = k
		l = g
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	if y == 0 {
		d = k
		l = g
		goto b
	}
	z = (g + y) * 9
	i = base.I32_rotl(z+k, int32(7)) * 5
	j = z
	f = f + 2
	goto f
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	e = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if e == 0 {
		b = c
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)+12))
	D = (e - 1) & B
	E = C + D<<3
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == 0 {
		b = c
		goto a
	}
	G = D
	H = F
	q = E
h:
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if r == 2147483647 {
		goto c
	}
	if H != B {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	Q = *(*int32)(unsafe.Add(a, uint32(P+r<<3)))
	if Q == l1 {
		t = p
		u = r
		goto e
	}
c:
	h = G + 1
	R = base.B2i32(h == e)
	if h == e {
		goto i
	}
	I = h
j:
	if h == e {
		goto k
	}
	s = q + 8
l:
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if J != 0 {
		G = I
		H = J
		q = s
		goto h
	}
	b = c
	goto a
m:
	n = d ^ l + base.I32_rotl(d, int32(14))
	o = n ^ d + base.I32_rotl(n, int32(26))
	A = o ^ n + base.I32_rotl(o, int32(5))
	B = A ^ o + base.I32_rotl(A, int32(24)) | -2147483648
	goto g
b:
	goto m
i:
	I = 0
	goto j
k:
	s = C
	goto l
}
func Fn12352(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o, p, q, r, s, t, c, u int32
	var v, w, x, d, y, e, z, A, f int32
	if l0 != 0 {
		goto e
	}
f:
	return
e:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+361)))
	if g&2 != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if h != -554844497 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if i != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = 1
a:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	o = Fn12225(m, n, 8709409, 3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = o
	q = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	r = Fn12225(m, q, 8527647, 5)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = r
	t = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	c = Fn12225(m, t, 8874834, 36)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if v == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if w == 0 {
		goto d
	}
	if c != 0 {
		goto g
	}
d:
	Fn12391(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if y&524288 != 0 {
		goto h
	}
	e = 100000000
i:
	if d == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e
j:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if A != 0 {
		goto k
	}
	f = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = z&-5 | f
	goto f
b:
	return
h:
	e = 0
	goto i
k:
	f = 4
	goto l
}
func Fn12414(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, n, d, e, o, p, f, q, g, r, s, h, i, t int32
	var j, u, v, w int32
	var c int64
	k = *(*int32)(unsafe.Add(a, _consts[130]))
	b = m.T0[k].(func(*base.Module, int32) int32)(m, 68)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4294967297
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto b
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e + o
b:
	if l1 == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, _consts[131]))
	f = m.T0[p].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if g != 0 {
		goto h
	}
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if h == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		goto c
	}
	m.T0[h].(func(*base.Module, int32))(m, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto j
	}
d:
	v = *(*int32)(unsafe.Add(a, _consts[122]))
	m.T0[v].(func(*base.Module, int32))(m, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return 0
	}
a:
	return 0
e:
	Fn12661(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
f:
	return b
g:
	return b
h:
	r = *(*int32)(unsafe.Add(a, _consts[122]))
	m.T0[r].(func(*base.Module, int32))(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto i
j:
	Fn12661(m, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn12475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, b, i, d, j, e, k, f, l, n, o, p, q, r int32
	var c int64
	if l0 != 0 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, _consts[130]))
	b = m.T0[h].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 14
	if l1 != 0 {
		goto f
	}
g:
	if l2 != 0 {
		goto h
	}
i:
	if l3 != 0 {
		goto j
	}
k:
	if l0 != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	n = *(*int32)(unsafe.Add(a, _consts[132]))
	if n == 0 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, _consts[133]))
	if o == 0 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, _consts[133]))
	m.T0[p].(func(*base.Module, int32))(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return b
b:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g != 0 {
		goto b
	}
	goto e
a:
	return 0
c:
	Fn12476(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	d = Fn12689(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if d == 0 {
		goto c
	}
	goto g
h:
	e = Fn12689(m, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	if e == 0 {
		goto c
	}
	goto i
j:
	f = Fn12689(m, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	if f == 0 {
		goto c
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b
	goto m
n:
	return b
o:
	return b
}
func Fn12541(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, t, h, i, u, v, w, x, y, z, A, e, j, b, k, l int32
	var n, c, o, d, B, p, q, f, r, C, g, D, E, F int32
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < 0 {
		goto i
	}
	if l0 == 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 11 < uint32(h) {
		goto a
	}
	i = int32(1) << (uint(h) % 32)
	if i&408 == 0 {
		goto k
	}
	if l1 == 0 {
		goto l
	}
	if l2 < 0 {
		goto m
	}
	z = Fn12688(m, l1, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	e = z
n:
	if e != 0 {
		j = e
		goto e
	}
c:
	F = m.G0
	m.G0 = F + 32
	return
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto c
a:
	goto c
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b == 0 {
		goto d
	}
	if b == l0+44 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if k == 0 {
		g = b
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+80))
	if l == 0 {
		g = b
		goto f
	}
	n = -1
	if b == 0 {
		f = n
		goto g
	}
	c = l
o:
	if c == 0 {
		f = n
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o != 0 {
		goto p
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if q != 0 {
		c = q
		goto o
	}
	f = 0
g:
	r = f
q:
	if r != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g = C
f:
	D = *(*int32)(unsafe.Add(a, _consts[122]))
	m.T0[D].(func(*base.Module, int32))(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = j
	goto a
k:
	if i&2054 == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = Fn12485(m, u, l0, l1, l2|l2>>31)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if 0 <= v {
		goto a
	}
	goto c
b:
	return
l:
	j = 0
	goto e
m:
	x = Fn12689(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = x
	goto n
p:
	d = o
r:
	if uint32(b) < uint32(d+20) {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if !(uint32(B) < uint32(b)) {
		r = 1
		goto q
	}
s:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p != 0 {
		d = p
		goto r
	}
	goto h
	goto h
}
func Fn12701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, k, l, b, n, o, e, p, q, h, f, i, r, c, s int32
	var t, u, v, g int32
	d = 0
	if l1 == d {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	if l2 < 0 {
		goto e
	}
	if l0 == 0 {
		goto f
	}
	e = Fn28022(m, l0)
	a = m.M
	if l2^2147483647 < e {
		goto g
	}
	h = 0
	if h < e {
		goto h
	}
	f = h
i:
	i = f + l2
	r = *(*int32)(unsafe.Add(a, _consts[134]))
	c = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, i+1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	if l2 != 0 {
		goto k
	}
l:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(v)
	g = c
b:
	return g
c:
	return l0
d:
	return l0
e:
	if l0 == 0 {
		g = d
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[122]))
	m.T0[j].(func(*base.Module, int32))(m, l0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return 0
	}
a:
	return 0
f:
	l = *(*int32)(unsafe.Add(a, _consts[130]))
	b = m.T0[l].(func(*base.Module, int32) int32)(m, l2+1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		g = d
		goto b
	}
	if l2 != 0 {
		goto m
	}
n:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(b+l2))) = uint8(o)
	return b
m:
	base.MemoryCopy(m, b, l1, l2)
	goto n
g:
	p = *(*int32)(unsafe.Add(a, _consts[122]))
	m.T0[p].(func(*base.Module, int32))(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
h:
	f = e
	goto i
j:
	t = *(*int32)(unsafe.Add(a, _consts[122]))
	m.T0[t].(func(*base.Module, int32))(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
k:
	base.MemoryCopy(m, c+f, l1, l2)
	goto l
}
func Fn13051(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, e, g, b, s, c, t, h, d, u, i, j, f, k, v int32
	var w, l, n, o, p, x int32
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto d
	}
	if l2 != 0 {
		goto e
	}
f:
	o = 0
g:
	p = o
h:
	x = m.G0
	m.G0 = x + 32
	return p
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = l2
i:
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if g == 0 {
		goto a
	}
	b = g
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s == 1 {
		goto a
	}
	if l1 == b {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if h&65664 == 128 {
		goto l
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l != 0 {
		b = l
		goto j
	}
a:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n != 0 {
		e = n
		goto i
	}
	goto f
k:
	c = 0
	Fn13022(m, l0, 3003, l1, c, 8620795, c, c, c)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		p = 3003
		goto h
	}
m:
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h | 65536
	d = b
n:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u != 4 {
		f = 0
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if i != 0 {
		f = i
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if j != 0 {
		d = j
		goto n
	}
	f = 0
c:
	k = Fn13051(m, l0, l1, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w ^ 65536
	if k != 0 {
		o = k
		goto g
	}
	goto b
	goto b
}
func Fn13194(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, j, o, p, e, q, f, r, s, k, t, g, u, h, v int32
	var w, x, y, z, l, n, A, B, C, D, E, F, G, H, I, J int32
	var c, d int32
	i = 0
	if l0 == i {
		goto d
	}
	b = i
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	e = p
g:
	if e == 0 {
		goto h
	}
	if e == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = q
j:
	if f == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch r - 7 {
	case 0:
		g = b
		goto c
	case 1:
		goto l
	case 2, 3:
		goto m
	case 4, 5:
		goto n
	case 6, 7, 8:
		goto o
	case 9:
		goto p
	default:
	}
	return b
d:
	return -1
q:
	return -1
f:
	e = 0
	goto g
h:
	return b
i:
	f = 0
	goto j
k:
	return b
b:
	if 0 <= c {
		b = c + d
		goto e
	}
	goto q
p:
	I = Fn13195(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = I
	d = b
	goto b
o:
	G = Fn13199(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = G
	d = b
	goto b
n:
	E = Fn13198(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = E
	d = b
	goto b
m:
	C = Fn13197(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = C
	d = b
	goto b
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = Fn12685(m, u, 9156401)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w != 0 {
		goto r
	}
	l = h
	n = g
s:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12592(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = l
	d = n
	goto b
l:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = Fn12685(m, s, 9007719)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if k < 0 {
		goto t
	}
	g = k + b
	goto c
a:
	return 0
t:
	return -1
r:
	if h < 0 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = Fn12685(m, x, 9356698)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = y
	n = h + g
	goto s
u:
	return -1
}
func Fn13247(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, y, z, i, A, B, C, j, D, k, E, F, af, ag, l, G int32
	var H, ah, I, ai, J, b, e, aj, f, ak, K, L, N, O, n, P int32
	var Q, R, o, S, T, U, V, g, p, W, q, X, Y, Z, r, aa int32
	var ab, s, t, u, ac, ad, v, w, x, ae, al, am, an, c, d, ao int32
	h = 0
	if l0 == h {
		d = h
		goto a
	}
	if l1 == 0 {
		d = h
		goto a
	}
	if l2 != 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if y != 0 {
		goto e
	}
	j = 5
f:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[135]))))
	if D == 255 {
		goto c
	}
	k = j
	E = D
g:
	F = E & 255 << 3
	af = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[136])))
	ag = Fn28015(m, af, l1)
	a = m.M
	if ag == 0 {
		goto h
	}
	if k <= 62 {
		goto i
	}
	l = 0
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[135]))))
	if G != 255 {
		k = l
		E = G
		goto g
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if H != 0 {
		goto k
	}
l:
	J = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b == J {
		d = J
		goto a
	}
	e = 0
	aj = m.G0
	f = aj - 16
	m.G0 = f
	if b == e {
		c = e
		goto b
	}
	if l1 == 0 {
		c = e
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ak == 0 {
		c = e
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = base.I32_rotl(K, int32(15))
	N = K ^ 15104
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if O != 0 {
		goto m
	}
	U = L
	V = N
n:
	g = V * 9
	p = base.I32_rotl(U+g, int32(7)) * 5
	if l2 == 0 {
		s = p
		t = g
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if W == 0 {
		s = p
		t = g
		goto d
	}
	q = l2 + 1
	X = W
	Y = p
	Z = g
o:
	r = (Z + X&255) * 9
	aa = base.I32_rotl(r+Y, int32(7)) * 5
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ab != 0 {
		q = q + 1
		X = ab
		Y = aa
		Z = r
		goto o
	}
	s = aa
	t = r
d:
	u = 0
	ac = t * 9
	ad = 5
	v = base.I32_rotl(s+ac, int32(7)) * ad
	w = v ^ ac + base.I32_rotl(v, int32(14))
	x = w ^ v + base.I32_rotl(w, int32(26))
	ae = x ^ w + base.I32_rotl(x, ad)
	al = Fn12292(m, b, l1, l2, u, ae^x+base.I32_rotl(ae, int32(24)), f+12)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if am == u {
		c = u
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(al)+16))
	c = an
b:
	m.G0 = f + 16
	d = c
a:
	return d
h:
	ao = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[137])))
	return ao
e:
	z = y
	i = l1 + 1
	A = 5381
p:
	B = A*33 + z&255
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if C != 0 {
		z = C
		i = i + 1
		A = B
		goto p
	}
	j = B & 63
	goto f
i:
	l = k + 1
	goto j
k:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, ah, l1, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto q
	}
	if I != 0 {
		d = I
		goto a
	}
	goto l
q:
	return 0
m:
	n = l1 + 1
	P = O
	Q = L
	R = N
r:
	o = (R + P&255) * 9
	S = base.I32_rotl(o+Q, int32(7)) * 5
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if T != 0 {
		n = n + 1
		P = T
		Q = S
		R = o
		goto r
	}
	U = S
	V = o
	goto n
}
func Fn13277(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, k, e, l, i, n, j, s, b, c, o, p, t, d, q int32
	var u, r, f int32
	if l0 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto a
	}
	if l1 != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch l - 2 {
	case 0:
		goto f
	default:
		b = e
		c = l
	case 16:
		goto g
	}
b:
	if c == 9 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if o != 0 {
		f = o
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if p == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	d = p
h:
	if d == t {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if q != 0 {
		goto i
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if r != 0 {
		d = r
		goto h
	}
a:
	f = 0
c:
	return f
e:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch h - 2 {
	case 0, 16:
		b = l1
		c = h
		goto b
	default:
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k == 0 {
		b = l1
		c = h
		goto b
	}
	f = k
	goto c
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if j == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b = j
	c = s
	goto b
g:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if n != 18 {
		b = i
		c = n
		goto b
	}
	goto a
i:
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u != 9 {
		f = q
		goto c
	}
	goto d
	goto d
}
func Fn13382(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, i, j, d, k, l, e, n, o, p, q, r, s, f, g int32
	var t, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = Fn28044(m, b<<1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j != 0 {
		goto c
	}
	d = Fn28044(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	e = 8
	n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	o = Fn13344(m, l0+112, l, e, 31, e, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto e
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if t == f {
		goto f
	}
g:
	return 0
b:
	Fn13375(m, l0, -4, 8397351)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return -1
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	return 0
d:
	Fn28045(m, c)
	a = m.M
	Fn13375(m, l0, -4, 8397351)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return -1
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn28045(m, q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn28045(m, r)
	a = m.M
	Fn13375(m, l0, -4, 8397351)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return -1
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	goto g
}
func Fn13397(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, P, c, Q, r, R, S, d, s, t, T, U, u, v, w int32
	var b, V, x, W, X, e, y, z, Y, Z, aa, f, ab, A, ac, ad int32
	var g, B, C, D, ae, af, h, ag, E, ah, ai, i, F, G, aj, ak int32
	var j, al, H, am, an, k, I, J, ao, ap, aq, l, ar, K, as, at int32
	var n, L, au, av, aw, ax, N int32
	var O, ay, o int64
	_ = aw
	p = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	q = *(*int32)(unsafe.Add(a, uint32(p)+280))
	if q == 0 {
		goto j
	}
	c = 0
	if l0 == c {
		d = c
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q != 0 {
		d = c
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if r != 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	d = S
b:
	s = d
l:
	t = 0
	T = Fn14304(m, s, 49, t, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	v = q - T
	*(*int32)(unsafe.Add(a, uint32(u)+284)) = v
	*(*int32)(unsafe.Add(a, uint32(u)+280)) = 0
	w = v
m:
	b = 0
	if l0 == b {
		e = b
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if V != 0 {
		e = b
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if x != 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	e = X
c:
	y = e
o:
	z = 0
	Y = Fn14304(m, y, 49, z, z)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if uint32(256-Y) <= uint32(w) {
		goto d
	}
	O = 0
	if l0 == 0 {
		o = O
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aa != 0 {
		o = O
		goto e
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l0)+2008))
	o = ay
e:
	if o&4096 != 0 {
		N = b
		goto p
	}
	f = 0
	if l0 == f {
		g = f
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ab != 0 {
		g = f
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if A != 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	g = ad
f:
	B = g
r:
	C = 0
	D = Fn14304(m, B, 40, C, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	*(*int32)(unsafe.Add(a, uint32(af)+284)) = D
	h = 0
	if l0 == h {
		i = h
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ag != 0 {
		i = h
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if E != 0 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	i = ai
g:
	F = i
t:
	G = 0
	aj = Fn14304(m, F, 49, G, G)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if uint32(256-aj) <= uint32(D) {
		goto d
	}
	j = 0
	if l0 == j {
		k = j
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if al != 0 {
		k = j
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if H != 0 {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	k = an
h:
	I = k
v:
	J = 0
	ao = Fn14304(m, I, 49, J, J)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	*(*int32)(unsafe.Add(a, uint32(aq)+284)) = 256 - ao
	l = 0
	if l0 == l {
		n = l
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ar != 0 {
		n = l
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if K != 0 {
		goto w
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	n = at
i:
	L = n
x:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	av = *(*int32)(unsafe.Add(a, uint32(au)+284))
	aw = Fn14304(m, L, 42, av, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
d:
	N = 1
p:
	return N
j:
	P = *(*int32)(unsafe.Add(a, uint32(p)+284))
	w = P
	goto m
k:
	R = Fn14322(m, r)
	a = m.M
	s = R
	goto l
a:
	return 0
n:
	W = Fn14322(m, x)
	a = m.M
	y = W
	goto o
q:
	ac = Fn14322(m, A)
	a = m.M
	B = ac
	goto r
s:
	ah = Fn14322(m, E)
	a = m.M
	F = ah
	goto t
u:
	am = Fn14322(m, H)
	a = m.M
	I = am
	goto v
w:
	as = Fn14322(m, K)
	a = m.M
	L = as
	goto x
}
func Fn13632(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, d, o, c, b, p, q, r, k, s, t, u, v, l, w, x int32
	var y, h, e, f, z, A, B, g, C, D, n, E, F, G, i int32
	_ = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if j != 0 {
		c = j
		goto c
	}
	d = Fn16511(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d
	if d != 0 {
		c = d
		goto c
	}
	return 0
c:
	b = Fn15799(m, 9062, 9063)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b != 0 {
		goto h
	}
i:
	if l1 == 0 {
		goto j
	}
	if b == 0 {
		goto k
	}
	if c == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	h = y
m:
	if 0 < h {
		goto n
	}
d:
	E = Fn13483(m, c, l1, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15801(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = E
e:
	return i
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 9098
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9067
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9066
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9064
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9065
	goto i
j:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8976676, 915, 8724735)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 20, 786690, k, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15801(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	goto e
k:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8976676, 920, 8724735)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 20, 524303, l, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15801(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	goto e
l:
	h = -1
	goto m
n:
	e = 0
o:
	f = 0
	if c == f {
		g = f
		goto b
	}
	if e < 0 {
		g = f
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z <= e {
		g = f
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A+e<<2)))
	g = B
b:
	C = Fn15803(m, b, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = e + 1
	if h != n {
		e = n
		goto o
	}
	goto d
	goto d
}
func Fn13655(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B int32
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+800))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+800)) = b - c
	if c < b {
		goto b
	}
	Fn15879(m, 2, l0, l0+728)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn15911(m, l0+72, 512)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn15911(m, l0+588, 32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	Fn17095(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	Fn15665(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+676))
	Fn16595(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+736))
	Fn15908(m, n, 8978366, 916)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+740))
	Fn15908(m, p, 8978366, 917)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+656))
	Fn15908(m, r, 8978366, 919)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	Fn15908(m, t, 8978366, 920)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+772))
	Fn15908(m, v, 8978366, 923)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	Fn15908(m, x, 8978366, 925)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+776))
	Fn15908(m, z, 8978366, 926)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15910(m, l0, 808, 8978366, 928)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn13728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, n, b, o, p, e, q, r, s, f, t, g, h, i, j, u int32
	var k, v, l, c int32
	d = 0
	n = m.G0
	b = n - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l0 != 0 {
		goto c
	}
d:
	o = Fn14712(m, l2, 58, 1, 9147, b+12)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		c = d
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		goto e
	}
	if l1 == 0 {
		goto f
	}
	f = Fn15810(m, e, 2, 8989007, 4035)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f == 0 {
		c = d
		goto b
	}
	g = 1
	h = e << (uint(g) % 32)
	if h != 0 {
		goto g
	}
h:
	if l3 != 0 {
		goto i
	}
	i = 36
j:
	j = l1 + i
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if l3 != 0 {
		goto k
	}
	k = 4044
l:
	Fn15908(m, u, 8989007, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l3 != 0 {
		goto m
	}
	l = 40
n:
	*(*int32)(unsafe.Add(a, uint32(l1+l))) = e
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	c = g
b:
	m.G0 = b + 144
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l0
	goto d
a:
	return 0
e:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8989007, 4021, 8441773)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	Fn15028(m, 20, 524550, 9264898, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = d
	goto b
f:
	c = 1
	goto b
g:
	base.MemoryCopy(m, f, b+16, h)
	goto h
i:
	i = 44
	goto j
k:
	k = 4040
	goto l
m:
	l = 48
	goto n
}
func Fn13761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, f, r, g, h, s, i, t, u, d, v int32
	var w, x, y, z, j, k, A, B, C, D, E, e, F, c int32
	l = l1
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if 0 < o {
		goto e
	}
f:
	if l3 == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if g == 0 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+768)))
	if 3 < uint32((h-1)&255) {
		goto c
	}
	i = int32(256) << (uint(h) % 32)
h:
	if uint32(i) < uint32(l3) {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == 131071 {
		goto j
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	j = z
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	k = 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+2732))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+2724))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, b, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = Fn13765(m, l0, k, D, 8990385, 664)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if e <= 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = l3
	c = e
b:
	m.G0 = b + 16
	return c
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)+80))
	f = m.T0[q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f <= 0 {
		c = f
		goto b
	}
	goto f
a:
	return 0
g:
	c = 0
	goto b
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+2044))
	i = s
	goto h
i:
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8990385, 645, 8787958)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	Fn13998(m, l0, 80, 194, d, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = d
	goto b
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if y != 256 {
		j = 65279
		goto k
	}
	goto d
	goto d
}
func Fn13765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, j, k, d, l, n, o, p, q, e, r, s, t, u, f, v int32
	var w, x, g, y, z, b, h, i int32
	if l2 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 1
	switch l2 + 3 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		b = l2
	}
b:
	h = -3
	if b&h != h {
		goto h
	}
	i = 0
i:
	return i
e:
	if l1 != 0 {
		goto j
	}
	c = 3
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	return -1
j:
	c = 2
	goto k
c:
	b = -2
	goto b
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+2728))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+2720))
	u = *(*int32)(unsafe.Add(a, uint32(t)+40))
	f = m.T0[u].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f != -1 {
		goto l
	}
	Fn13997(m, l0, -1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
f:
	if l1 != 0 {
		goto m
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2008)))
	if n&128 != 0 {
		goto n
	}
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, l3, l4, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	Fn13998(m, l0, 50, 294, e, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = -3
	goto b
m:
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, l3, l4, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	Fn13998(m, l0, 80, 786691, d, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
a:
	return 0
n:
	if l0 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = 0
	b = -3
	goto b
l:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, l3, l4, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	Fn13998(m, l0, f, 313, g, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
h:
	i = b | b>>31
	goto i
}
func Fn13805(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, l, n, o, f, c, p, q, r, g, h, i, s, d, t int32
	var u, j, v, w, x, k, y, z, A int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+2492))
	if e != 0 {
		goto c
	}
	j = b
d:
	if 16385 <= uint32(j) {
		goto e
	}
	k = 1
f:
	return k
b:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8980751, 1024, 8878601)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn13798(m, l0, 30, 107)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
c:
	if 17409 <= uint32(b) {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if f == 0 {
		goto h
	}
	g = b
	h = f
	i = e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d = Fn14666(m, i, h, s, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	u = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = u
	j = d
	goto d
g:
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8980751, 1019, 8878601)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn13798(m, l0, 22, 140)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return 0
	}
a:
	return 0
h:
	c = Fn15905(m, 17728, 8980751, 995)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+2492))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = r
	h = c
	i = q
	goto i
e:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8980751, 1030, 8878601)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn13798(m, l0, 22, 146)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	goto f
}
func Fn13933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, k, l, b, n, c, d, e, o, p, q, f, r, g, s, t int32
	var h, u, v, w, x, y, i, z int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + e
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2281)))
	if o != e {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[138])))
	if g == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[139])))
	w = Fn28008(m, g, d, v)
	a = m.M
	if w == 0 {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+2280)) = uint8(d)
	return 1
b:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2480, 8808748)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = 0
	Fn13998(m, l0, 50, 110, b, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
c:
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2489, 8808748)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn13998(m, l0, 50, 110, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
d:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2494, 8808748)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	Fn13998(m, l0, 50, 110, h, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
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
	Fn15027(m, 8976935, 2499, 8808748)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 0
	Fn13998(m, l0, 50, 384, i, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
}
func Fn13935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, k, l, b, n, c, d, e, o, p, q, f, r, g, s, t int32
	var h, u, v, w, x, y, i, z int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + e
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2283)))
	if o != e {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[140])))
	if g == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[141])))
	w = Fn28008(m, g, d, v)
	a = m.M
	if w == 0 {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+2282)) = uint8(d)
	return 1
b:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2535, 8808884)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = 0
	Fn13998(m, l0, 50, 110, b, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
c:
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2544, 8808884)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn13998(m, l0, 50, 110, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
d:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2549, 8808884)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	Fn13998(m, l0, 50, 110, h, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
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
	Fn15027(m, 8976935, 2554, 8808884)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 0
	Fn13998(m, l0, 50, 384, i, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
}
func Fn13950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, b, h, e, l, n, c, o, i, p, q, f, r, s, t, j int32
	var u, v, w, x, g, y, d int32
	k = m.G0
	b = k - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(h) < 2 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	c = l<<8 | n
	if h-2 != c {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	i = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if c != 0 {
		goto e
	}
c:
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8979220, 292, 8449406)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn13998(m, l0, 50, 110, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = f
b:
	m.G0 = b + 16
	return d
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s != 0 {
		goto f
	}
d:
	j = 1
	u = Fn13727(m, l0, b+4, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		d = j
		goto b
	}
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8979220, 303, 8449406)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	Fn13998(m, l0, 50, 110, g, g)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		d = g
		goto b
	}
a:
	return 0
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if t != 0 {
		d = 1
		goto b
	}
	goto d
	goto d
}
func Fn14101(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, aB, b, aC, aD, aE, e, L, i, j, aF, N, aG, k, f, O int32
	var P, Q, l, R, S, n, o, T, U, p, q, V, r, s, W, t int32
	var u, X, Y, Z, aa, ab, ac, ad, ae, aH, v, af, ag, w, ah, x int32
	var y, ai, z, A, aj, B, C, ak, al, g, aI, D, aJ, aK, E, am int32
	var an, aL, aM, ao, aN, aO, aP, F, aQ, ap, G, c, aq, ar, as, aR int32
	var at, H, d, I, au, av, aS, aT, aw, ax, ay, az, aA, h, J int32
	if l1 != 0 {
		goto g
	}
	K = Fn14153(m, 2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if K != 0 {
		b = K
		goto c
	}
	E = 0
	am = 488
	an = 524554
h:
	Fn15026(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn15027(m, 8977032, am, 8755796)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ao = 0
	Fn15028(m, 13, an, ao, ao)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if l1 != E {
		goto i
	}
j:
	J = 0
d:
	return J
k:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aP == 0 {
		goto l
	}
	ap = 0
	G = Fn14403(m, l0)
	a = m.M
	c = base.I32_div_s(G+7, int32(8))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aq == ap {
		goto m
	}
	if uint32(G+14) < 15 {
		goto n
	}
	ar = 1
	as = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = 2
	H = as - aR<<(uint(at)%32)
	d = as
	I = c
	au = ap
o:
	av = 31
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+d&-4)))
	aw = 255
	ax = H >> (uint(av) % 32) & int32(uint32(aT)>>(uint(d<<3)%32)) & aw
	ay = ax + au
	*(*uint8)(unsafe.Add(a, uint32(I+(F-ar)))) = uint8(ay)
	az = 1
	aA = I - az
	if aA != 0 {
		H = H + az
		d = int32(uint32(d+(ar-aq<<(uint(at)%32)))>>(uint(av)%32)) + d
		I = aA
		au = base.B2i32(uint32(ay&aw) < uint32(ax))
		goto o
	}
p:
	h = c
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	J = b
	goto d
c:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(aC != 0) == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aD == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE | 258
e:
	e = 0
	L = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = i - L
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aF&4 != 0 {
		goto q
	}
	if i == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(aH+j<<2)))
	af = 0
	ag = 16
	w = int32(uint32(v) >> (uint(ag) % 32))
	if w != 0 {
		goto s
	}
	ah = af
t:
	if w != 0 {
		goto u
	}
	x = v
v:
	y = int32(uint32(x) >> 8)
	if y != 0 {
		goto w
	}
	ai = 0
x:
	if y != 0 {
		goto y
	}
	z = x
z:
	A = int32(uint32(z) >> 4)
	if A != 0 {
		goto A
	}
	aj = 0
B:
	if A != 0 {
		goto C
	}
	B = z
D:
	C = int32(uint32(B) >> 2)
	if C != 0 {
		goto E
	}
	ak = 0
F:
	if C != 0 {
		goto G
	}
	al = B
H:
	g = j<<5 | base.B2i32(v != af) | ah | ai | aj | ak + base.B2i32(1 < uint32(al))
f:
	aI = base.I32_div_s(g+7, int32(8))
	if uint32(g+14) < 15 {
		goto I
	}
	D = aI
J:
	aJ = Fn14148(m, b, e, D)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto k
	}
	E = b
	am = 501
	an = 524301
	goto h
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 2
	b = l1
	goto c
a:
	return 0
q:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < N {
		goto K
	}
	ad = e
L:
	if i != 0 {
		goto M
	}
	ae = 0
N:
	g = ae
	goto f
K:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = aG
	f = j
	O = e
	P = N
	Q = e
O:
	if f != 0 {
		goto P
	}
	l = -1
Q:
	R = 0
	S = 16
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	o = int32(uint32(n) >> (uint(S) % 32))
	if o != 0 {
		goto R
	}
	T = R
S:
	U = 0
	if o != 0 {
		goto T
	}
	p = n
U:
	q = int32(uint32(p) >> 8)
	if q != 0 {
		goto V
	}
	V = U
W:
	if q != 0 {
		goto X
	}
	r = p
Y:
	s = int32(uint32(r) >> 4)
	if s != 0 {
		goto Z
	}
	W = 0
aa:
	if s != 0 {
		goto ab
	}
	t = r
ac:
	u = int32(uint32(t) >> 2)
	if u != 0 {
		goto ad
	}
	X = 0
ae:
	if u != 0 {
		goto af
	}
	Y = t
ag:
	if f != 0 {
		goto ah
	}
	Z = T | base.B2i32(n != U) | V | W | X + base.B2i32(1 < uint32(Y))
ai:
	aa = (l^-1)&32 + O + Z
	ab = 1
	ac = P - ab
	if ac != 0 {
		k = k + 4
		f = f - ab
		O = aa
		P = ac
		Q = l
		goto O
	}
	ad = aa
	goto L
P:
	l = Q
	goto Q
R:
	T = S
	goto S
T:
	p = o
	goto U
V:
	V = 8
	goto W
X:
	r = q
	goto Y
Z:
	W = 4
	goto aa
ab:
	t = s
	goto ac
ad:
	X = 2
	goto ae
af:
	Y = u
	goto ag
ah:
	Z = R
	goto ai
M:
	ae = ad
	goto N
r:
	g = 0
	goto f
s:
	ah = ag
	goto t
u:
	x = w
	goto v
w:
	ai = 8
	goto x
y:
	z = y
	goto z
A:
	aj = 4
	goto B
C:
	B = A
	goto D
E:
	ak = 2
	goto F
G:
	al = C
	goto H
I:
	D = L
	goto J
i:
	Fn14151(m, E)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto j
l:
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	J = b
	goto d
m:
	if uint32(G+14) < 15 {
		goto aj
	}
	if c == 0 {
		goto p
	}
	base.MemoryFill(m, F, int32(0), c)
	h = c
	goto b
aj:
	h = 0
	goto b
n:
	h = 0
	goto b
}
func Fn14117(m *base.Module, l0 int32, l1 int32) int32 {
	j := m.M
	var k, d, l, f, a, n, o, b, t, p, q, g, h, i, c, r int32
	var e, s int32
	k = 2147483647
	if uint32(k) <= uint32(l0) {
		goto c
	}
	d = l0
d:
	l = *(*int32)(unsafe.Add(j, uint32(l1)))
	f = l & 10519
	if f == l {
		goto e
	}
	a = f | 8192
f:
	if a&1 != 0 {
		goto g
	}
	b = a
h:
	if b&2 != 0 {
		goto i
	}
	g = b
j:
	if uint32(l0) < 128 {
		goto k
	}
	h = g & 16367
l:
	if 255 < uint32(l0) {
		goto m
	}
	i = h
n:
	if 65535 < uint32(l0) {
		goto o
	}
	c = i
p:
	if c&8192 == 0 {
		goto q
	}
	r = c & 8191
	if 1114111 < uint32(l0) {
		e = r
		goto a
	}
	if l0&2095104 != 55296 {
		s = c
		goto b
	}
	e = r
a:
	if e != 0 {
		s = e
		goto b
	}
	return -1
c:
	d = k
	goto d
e:
	a = f
	goto f
g:
	if uint32(d-48) < 10 {
		goto r
	}
	n = a & 10518
s:
	if l0 == 32 {
		goto t
	}
	o = n
u:
	b = o
	goto h
r:
	n = a
	goto s
t:
	o = a
	goto u
i:
	if uint32(d) <= 127 {
		goto v
	}
	p = 0
w:
	if p != 0 {
		goto x
	}
	q = b & 16381
y:
	g = q
	goto j
v:
	t = int32(*(*uint16)(unsafe.Add(j, uint32(d<<1)+uint32(_consts[142]))))
	p = base.B2i32(2048&t != 0)
	goto w
x:
	q = b
	goto y
b:
	*(*int32)(unsafe.Add(j, uint32(l1))) = s
	return 1
k:
	h = g
	goto l
m:
	i = h & 16379
	goto n
o:
	c = i & 14335
	goto p
q:
	e = c
	goto a
}
func Fn14190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, at, h, au, e, av, r, c, aw, s, b, E, F, G, H, i int32
	var ax, ay, I, J, g, K, t, az, L, N, O, u, v, aA, w, P int32
	var Q, j, k, l, n, aB, R, aC, aD, S, aE, T, d, aF, U, x int32
	var V, W, f, X, aG, Y, y, z, Z, A, aa, ab, o, p, ac, ad int32
	var aH, aI, aJ, aK, ae, aL, af, ag, ah, ai, aj, ak, al, B, am, an int32
	var ao, ap, aq, q, ar, as, C int32
	_, _ = aw, aI
	D = 0
	at = m.G0
	h = at - 16
	m.G0 = h
	au = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = au
	e = Fn14192(m, l0, D, h+12, l2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if e == -1 {
		C = D
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if l3 == -1 {
		goto g
	}
	c = l3
h:
	aw = base.B2i32(e == -2)
	if e == -2 {
		goto i
	}
	s = 0
j:
	if e == -2 {
		goto k
	}
	b = e
l:
	if l1 == 0 {
		goto c
	}
	E = r + 3
	if int32(1)<<(uint(E)%32)&1572865 != 0 {
		goto m
	}
	F = 0
n:
	if F == 0 {
		goto o
	}
p:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = Fn14192(m, l0, aH, h+12, l2)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if e == -2 {
		goto q
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aL + e
c:
	af = r + 3
	if int32(1)<<(uint(af)%32)&1572865 != 0 {
		goto r
	}
	ag = 0
s:
	if ag != 0 {
		C = b
		goto b
	}
	if b < 0 {
		goto t
	}
	ah = 1
	if 31 <= c {
		goto u
	}
	B = ah
v:
	if s == 2 {
		goto w
	}
	am = B + 1
	if uint32(b) < 128 {
		q = am
		goto d
	}
	an = am
	ao = b
x:
	ap = an + 1
	aq = int32(uint32(ao) >> 8)
	if aq != 0 {
		an = ap
		ao = aq
		goto x
	}
	q = ap
d:
	if b^2147483647 <= q {
		goto y
	}
	ar = b + q
z:
	as = ar
A:
	C = as
b:
	m.G0 = h + 16
	return C
a:
	return 0
g:
	c = r
	goto h
i:
	s = 2
	goto j
k:
	b = 0
	goto l
m:
	F = base.B2i32(uint32(E) <= 20)
	goto n
o:
	if e == -2 {
		goto B
	}
	G = 0
C:
	H = l4&192 | G
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c <= 30 {
		goto D
	}
	ay = H | 31
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ay)
	I = -1
	J = c
E:
	g = I + 1
	K = int32(uint32(J) >> 7)
	if K != 0 {
		I = g
		J = K
		goto E
	}
	t = g + i
	az = c & 127
	*(*uint8)(unsafe.Add(a, uint32(t+1))) = uint8(az)
	if g == 0 {
		goto e
	}
	L = g & 3
	if L != 0 {
		goto F
	}
	P = c
	Q = g
G:
	if uint32(g) < 4 {
		goto e
	}
	j = P
	k = Q - 3
H:
	l = k + i
	n = 128
	aB = int32(uint32(j)>>14) | n
	*(*uint8)(unsafe.Add(a, uint32(l+2))) = uint8(aB)
	R = 3
	aC = int32(uint32(j)>>7) | n
	*(*uint8)(unsafe.Add(a, uint32(l+R))) = uint8(aC)
	aD = int32(uint32(j)>>21) | n
	*(*uint8)(unsafe.Add(a, uint32(l+1))) = uint8(aD)
	S = int32(uint32(j) >> 28)
	aE = S | n
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aE)
	T = 4
	if T < k+R {
		j = S
		k = k - T
		goto H
	}
e:
	d = t + 2
I:
	if s == 2 {
		goto J
	}
	if 128 <= b {
		goto K
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
f:
	goto p
B:
	G = 32
	goto C
D:
	ax = H | c&31
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ax)
	d = i + 1
	goto I
F:
	N = 0
	O = c
	u = N
L:
	v = int32(uint32(O) >> 7)
	aA = v | 128
	*(*uint8)(unsafe.Add(a, uint32(u+t))) = uint8(aA)
	w = u - 1
	if N-L != w {
		O = v
		u = w
		goto L
	}
	P = v
	Q = g + w
	goto G
J:
	aF = 128
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	goto f
K:
	U = 0
	x = 1
	V = b
M:
	W = 1
	f = U + W
	X = int32(uint32(V) >> 8)
	if X != 0 {
		U = f
		x = x + W
		V = X
		goto M
	}
	aG = f | 128
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aG)
	if f&3 != 0 {
		goto N
	}
	aa = b
	ab = f
O:
	if 3 <= uint32(f-1) {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + d + 1
	goto f
N:
	Y = 0
	y = b
	z = Y
R:
	*(*uint8)(unsafe.Add(a, uint32(z+(f+d)))) = uint8(y)
	Z = int32(uint32(y) >> 8)
	A = z - 1
	if Y-x&3 != A {
		y = Z
		z = A
		goto R
	}
	aa = Z
	ab = f + A
	goto O
P:
	o = aa
	p = ab - 3
S:
	ac = 8
	*(*int32)(unsafe.Add(a, uint32(p+d))) = int32(uint32((o^base.I32_rotr(o, int32(16)))&-16711936)>>(uint(ac)%32)) ^ base.I32_rotr(o, ac)
	ad = 4
	if ad < p+3 {
		o = 0
		p = p - ad
		goto S
	}
	goto Q
q:
	aK = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae + 2
	goto c
r:
	ag = base.B2i32(uint32(af) <= 20)
	goto s
t:
	as = -1
	goto A
u:
	ai = c
	aj = ah
T:
	ak = aj + 1
	al = int32(uint32(ai) >> 7)
	if al != 0 {
		ai = al
		aj = ak
		goto T
	}
	B = ak
	goto v
w:
	q = B + 3
	goto d
y:
	ar = -1
	goto z
}
func Fn14345(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, n, g, h, o, c, p, q, d, r, i, j, k, l, s int32
	var b int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 == g {
		b = 1
		goto a
	}
	h = 0
	if uint32(l1) < uint32(g) {
		goto e
	}
f:
	c = Fn15907(m, e, l1, 8979535, 134)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if c == 0 {
		b = h
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
h:
	b = 1
a:
	return b
d:
	f = Fn15905(m, l1, 8979535, 37)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if f == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto h
b:
	return 0
i:
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o != 0 {
		b = h
		goto a
	}
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(d) < uint32(r) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = l1 - i
	k = i - d
	if k != 0 {
		goto j
	}
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s + j
	goto c
j:
	l = d + c
	base.MemoryCopy(m, l+j, l, k)
	goto k
}
func Fn14544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, j, g, e, k, c, l, n, o, h, p, f, q, i, r int32
	var s, t, u, v, w int32
	if l1 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch l0 - 3 {
	case 0:
		goto e
	default:
	case 7:
		goto f
	case 8, 10:
		goto g
	case 9:
		goto c
	}
b:
	return 1
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15908(m, v, 8990177, 377)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	s = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	t = Fn14627(m, b, s, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if 0 < t {
		goto b
	}
	return 0
c:
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	i = Fn14626(m, b, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = i
	if i != 0 {
		goto b
	}
	return 0
f:
	d = Fn14624(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		f = 0
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto h
	}
	c = g
i:
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = c + 8
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l&-49 | 16
	f = 1
d:
	if 0 < f {
		goto c
	}
	return 0
a:
	return 0
j:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8980437, 35, 8701022)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 46, 524334, h, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	goto d
h:
	e = Fn14153(m, 4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e == 0 {
		goto j
	}
	c = e
	goto i
}
func Fn14680(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var az, H, I, aA, J, s, K, aB, aC, L, N, O, aD, P, aE, aF int32
	var e, d, j, k, t, aG, u, aH, Q, R, aI, S, l, v, aJ, w int32
	var aK, T, U, aL, V, b, c, aM, aN, n, W, X, Y, o, x, y int32
	var aO, Z, aP, p, aa, f, ab, aQ, ac, ad, g, ae, af, z, A, B int32
	var aR, C, aS, ag, h, ah, aT, ai, aj, q, ak, al, am, r, D, E int32
	var aU, F, aV, an, aW, aX, ao, ap, aY, aq, G, ar, aZ, a0, as, at int32
	var au, a1, av, a2, a3, i, aw, a4, a5, a6, ax, ay int32
	_, _, _, _, _, _, _ = aB, aE, aP, aS, aV, aZ, a2
	az = Fn28022(m, l0)
	a = m.M
	if l0 != 0 {
		goto o
	}
	H = 0
p:
	if H == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I != 0 {
		goto r
	}
	J = Fn28046(m, 1, 4104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	if J == 0 {
		goto s
	}
	s = Fn27814(m, l0)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(K))) = s
	if s != 0 {
		N = s
		goto e
	}
	aB = 25711524
	aC = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn28045(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[50])) = aC
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	e = L
a:
	if e == 0 {
		goto f
	}
	d = e
t:
	j = Fn28022(m, d)
	a = m.M
	if 6 <= uint32(j) {
		goto u
	}
	if j != 5 {
		goto g
	}
v:
	l = j + d - 4
	v = 8770036
w:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	w = Fn15868(m, aJ)
	a = m.M
	aK = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	T = Fn15868(m, aK)
	a = m.M
	if w != T {
		V = T
		goto x
	}
	U = 1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aL != 0 {
		l = l + U
		v = v + U
		goto w
	}
	V = w
x:
	if w-V != 0 {
		goto g
	}
y:
	b = j + (az + 2)
	c = Fn15906(m, b, 8985495, 851)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	if c == 0 {
		goto f
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aN == 0 {
		goto z
	}
A:
	ag = 0
	if b == ag {
		goto B
	}
	h = ag
C:
	ah = c + h
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if aT == 0 {
		goto D
	}
	ai = h + 1
	if b != ai {
		h = ai
		goto C
	}
	F = d
h:
	aV = Fn28022(m, F)
	a = m.M
	an = Fn14348(m, c, 8623239)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
	Fn15908(m, c, 8985495, 873)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	if an != 0 {
		ay = an
		goto E
	}
g:
	if l0 != 0 {
		goto F
	}
	ao = 0
G:
	if ao == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ap != 0 {
		goto I
	}
	aq = Fn28046(m, 1, 4104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq
	if aq == 0 {
		goto J
	}
	G = Fn27814(m, l0)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = G
	if G != 0 {
		at = G
		goto i
	}
	aZ = 25711524
	a0 = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn28045(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[50])) = a0
	as = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	i = as
b:
	if i != 0 {
		d = i
		goto t
	}
f:
	if l1 == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aw == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	a5 = Fn27764(m, a4)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn28045(m, a6)
	a = m.M
	switch a5 + 1 {
	case 0:
		goto d
	case 1:
		goto d
	default:
	}
j:
	*(*int32)(unsafe.Add(a, _consts[50])) = 28
d:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax
	ay = ax
E:
	return ay
o:
	H = l1
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[50])) = 28
	e = 0
	goto a
e:
	O = Fn27765(m, N)
	a = m.M
	if O == 0 {
		goto K
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = 4
	aE = Fn15923(m, aD+P, O+9, 4097)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = aF + P
	goto a
r:
	aA = *(*int32)(unsafe.Add(a, uint32(I)))
	N = aA
	goto e
s:
	*(*int32)(unsafe.Add(a, _consts[50])) = 48
	e = 0
	goto a
K:
	e = 0
	goto a
u:
	k = j + d - 5
	t = 8769976
L:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	u = Fn15868(m, aG)
	a = m.M
	aH = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	Q = Fn15868(m, aH)
	a = m.M
	if u != Q {
		S = Q
		goto M
	}
	R = 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aI != 0 {
		k = k + R
		t = t + R
		goto L
	}
	S = u
M:
	if u-S != 0 {
		goto v
	}
	goto y
c:
	return 0
z:
	if 2 <= uint32(b) {
		goto N
	}
	if b == 0 {
		Z = l0
		goto O
	}
	x = c
	y = l0
k:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(aO)
	Z = y
O:
	aP = Fn28022(m, Z)
	a = m.M
	p = 9216739
	aa = 0
	if b == aa {
		goto P
	}
	f = aa
Q:
	ab = c + f
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aQ == 0 {
		goto R
	}
	ac = f + 1
	if b != ac {
		f = ac
		goto Q
	}
	C = p
l:
	aS = Fn28022(m, C)
	a = m.M
	goto A
N:
	n = 0
S:
	W = c + n
	X = l0 + n
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if Y == 0 {
		goto T
	}
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(Y)
	o = n + 1
	if b-1 != o {
		n = o
		goto S
	}
	x = c + o
	y = l0 + o
	goto k
T:
	x = W
	y = X
	goto k
P:
	C = p
	goto l
R:
	if f == b-1 {
		goto U
	}
	ad = c + f
	g = 0
V:
	ae = g + ad
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[143]))))
	if af == 0 {
		goto W
	}
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(af)
	z = g + 1
	if f^-1+b != z {
		g = z
		goto V
	}
	A = g + 9216740
	B = z + ad
m:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(aR)
	C = A
	goto l
U:
	A = p
	B = ab
	goto m
W:
	A = p + g
	B = ae
	goto m
B:
	F = d
	goto h
D:
	if h == b-1 {
		goto X
	}
	aj = c + h
	q = 0
Y:
	ak = q + aj
	al = d + q
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if am == 0 {
		goto Z
	}
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(am)
	r = q + 1
	if h^-1+b != r {
		q = r
		goto Y
	}
	D = d + r
	E = r + aj
n:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aU)
	F = D
	goto h
X:
	D = d
	E = ah
	goto n
Z:
	D = al
	E = ak
	goto n
F:
	ao = l1
	goto G
H:
	*(*int32)(unsafe.Add(a, _consts[50])) = 28
	i = 0
	goto b
i:
	au = Fn27765(m, at)
	a = m.M
	if au == 0 {
		goto aa
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = 4
	a2 = Fn15923(m, a1+av, au+9, 4097)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = a3 + av
	goto b
I:
	aY = *(*int32)(unsafe.Add(a, uint32(ap)))
	at = aY
	goto i
J:
	*(*int32)(unsafe.Add(a, _consts[50])) = 48
	i = 0
	goto b
aa:
	i = 0
	goto b
	goto d
}
func Fn14714(m *base.Module, l0 int32) {
	a := m.M
	var b, f, g, h, l, e, n, c, o, p, q, d, i, r, s, t int32
	var u, v, w, j, x, y, z, k, A, B, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b != 0 {
		goto d
	}
e:
	return
d:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	if l0 == f {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto b
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = h
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l != 0 {
		goto f
	}
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15908(m, B, 8982486, 47)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15908(m, b, 8982486, 48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
f:
	e = 0
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	c = n + e*12
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn15908(m, o, 8982486, 39)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q != 0 {
		goto i
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn15908(m, y, 8982486, 44)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = e + 1
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(k) < uint32(A) {
		e = k
		goto h
	}
	goto g
a:
	return
i:
	d = 4
	i = 0
j:
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r+d-4)))
	Fn15908(m, s, 8982486, 41)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u+d)))
	Fn15908(m, v, 8982486, 42)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = i + 1
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(j) < uint32(x) {
		d = d + 8
		i = j
		goto j
	}
	goto c
	goto c
}
func Fn14749(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bx, by, ai, bz, bA, bB, bC, bD, aj, bE, z, A, B, bF, ak, bG int32
	var C, k, al, am, an, D, ao, ap, E, F, aq, ar, G, H, as, I int32
	var J, at, K, L, au, av, aw, ax, ay, az, aA, aB, bH, N, aC, aD int32
	var O, aE, P, Q, aF, R, S, aG, T, U, aH, aI, d, aJ, bI, aK int32
	var V, bJ, bK, aL, bL, bM, aM, bN, l, bO, aN, bP, aO, bQ, aP, W int32
	var bR, b, aQ, aR, n, o, bS, bT, f, g, c, X, aS, Y, aT, h int32
	var i, aU, aV, Z, aW, aX, aa, aY, aZ, a0, a1, a2, p, bU, a3, ab int32
	var a4, ac, a5, ad, a6, a7, a8, a9, ba, q, bb, bV, r, bc, bd, ae int32
	var af, s, be, bf, bW, t, bg, bh, bX, u, bi, bj, bk, bl, j, bm int32
	var bY, v, bn, ag, ah, w, bo, bp, bZ, x, bq, br, b0, y, bs, bt int32
	var bu, e, bv, bw int32
	if l0 == 0 {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bA == 0 {
		goto g
	}
h:
	Fn15026(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn15027(m, 8987290, 253, 8626644)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aj = 0
	Fn15028(m, 3, 115, aj, aj)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	return 0
f:
	Fn15026(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn15027(m, 8987290, 248, 8626644)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ai = 0
	Fn15028(m, 3, 786690, ai, ai)
	a = m.M
	bz = m.ExcPending
	if bz == 0 {
		return 0
	}
a:
	return 0
i:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = A - 1
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bF&4 != 0 {
		goto j
	}
	if A == 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(bH+B<<2)))
	aC = 0
	aD = 16
	O = int32(uint32(N) >> (uint(aD) % 32))
	if O != 0 {
		goto l
	}
	aE = aC
m:
	if O != 0 {
		goto n
	}
	P = N
o:
	Q = int32(uint32(P) >> 8)
	if Q != 0 {
		goto p
	}
	aF = 0
q:
	if Q != 0 {
		goto r
	}
	R = P
s:
	S = int32(uint32(R) >> 4)
	if S != 0 {
		goto t
	}
	aG = 0
u:
	if S != 0 {
		goto v
	}
	T = R
w:
	U = int32(uint32(T) >> 2)
	if U != 0 {
		goto x
	}
	aH = 0
y:
	if U != 0 {
		goto z
	}
	aI = T
A:
	d = B<<5 | base.B2i32(N != aC) | aE | aF | aG | aH + base.B2i32(1 < uint32(aI))
d:
	if d == 1 {
		goto B
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bI | 4
	aK = -100
C:
	V = 0
	bJ = Fn14746(m, 2, l0, d+1, V, V, l2)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		bw = V
		goto D
	}
	aL = aK + 1
	if aL == 0 {
		goto E
	}
	if d < 0 {
		goto c
	}
	l = int32(uint32(d) >> 5)
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bO <= l {
		goto c
	}
	aN = d & 31
	if aN == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l + 1
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = bP + l<<2
	bQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = bQ & int32(int64(aP<<(uint(aN)%32))^int64(aP))
c:
	W = 0
	bR = m.G0
	b = bR - 16
	if l1 != 0 {
		goto G
	}
	aQ = W
H:
	if aQ == 0 {
		goto I
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if bS&4 == 0 {
		goto J
	}
K:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f < g {
		goto L
	}
	c = g
M:
	if c <= 0 {
		q = W
		goto N
	}
	X = o
	aS = W
	Y = n
	aT = c
O:
	h = *(*int32)(unsafe.Add(a, uint32(X)))
	i = *(*int32)(unsafe.Add(a, uint32(Y)))
	aU = h ^ i
	aV = 31
	Z = (h - i ^ i | aU ^ h) >> (uint(aV) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	aW = -1
	aX = Z ^ aW
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	aa = (i ^ (h ^ (i - h) | aU)) >> (uint(aV) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	aY = aa ^ aW
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY
	aZ = 1
	a0 = aY&(Z|aS&aX) | aa&aZ
	a1 = 4
	a2 = aT - aZ
	if a2 != 0 {
		X = X + a1
		aS = a0
		Y = Y + a1
		aT = a2
		goto O
	}
	q = a0
N:
	if f <= g {
		j = q
		goto e
	}
	bb = f - c
	if bb&1 != 0 {
		goto P
	}
	ae = q
	af = c
Q:
	if bb == 1 {
		j = ae
		goto e
	}
	s = o + af<<2
	be = f - af
	bf = ae
R:
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	if bW != 0 {
		goto S
	}
	t = -1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	bg = -1
	bh = t ^ bg
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bh
	bX = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bX != 0 {
		goto U
	}
	u = bg
V:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	bi = u ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi
	bj = 1
	bk = bi&bj | u&(bh&bj|bf&t)
	bl = be - 2
	if bl != 0 {
		s = s + 8
		be = bl
		bf = bk
		goto R
	}
	j = bk
e:
	if g <= f {
		e = j
		goto b
	}
	bm = g - c
	if bm&1 != 0 {
		goto W
	}
	ag = j
	ah = c
X:
	if bm == 1 {
		e = ag
		goto b
	}
	w = n + ah<<2
	bo = g - ah
	bp = ag
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if bZ != 0 {
		goto Z
	}
	x = -1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	bq = -1
	br = x ^ bq
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = br
	b0 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if b0 != 0 {
		goto ab
	}
	y = bq
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	bs = y ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bs
	bt = bs | y&(br|bp&x)
	bu = bo - 2
	if bu != 0 {
		w = w + 8
		bo = bu
		bp = bt
		goto Y
	}
	e = bt
b:
	bv = e
ad:
	if 0 <= bv {
		aK = aL
		goto C
	}
	bw = 1
D:
	return bw
g:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(bB == 0) == 0 {
		goto i
	}
	goto h
j:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < ak {
		goto ae
	}
	aA = z
af:
	if A != 0 {
		goto ag
	}
	aB = 0
ah:
	d = aB
	goto d
ae:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = bG
	k = B
	al = z
	am = ak
	an = z
ai:
	if k != 0 {
		goto aj
	}
	D = -1
ak:
	ao = 0
	ap = 16
	E = *(*int32)(unsafe.Add(a, uint32(C)))
	F = int32(uint32(E) >> (uint(ap) % 32))
	if F != 0 {
		goto al
	}
	aq = ao
am:
	ar = 0
	if F != 0 {
		goto an
	}
	G = E
ao:
	H = int32(uint32(G) >> 8)
	if H != 0 {
		goto ap
	}
	as = ar
aq:
	if H != 0 {
		goto ar
	}
	I = G
as:
	J = int32(uint32(I) >> 4)
	if J != 0 {
		goto at
	}
	at = 0
au:
	if J != 0 {
		goto av
	}
	K = I
aw:
	L = int32(uint32(K) >> 2)
	if L != 0 {
		goto ax
	}
	au = 0
ay:
	if L != 0 {
		goto az
	}
	av = K
aA:
	if k != 0 {
		goto aB
	}
	aw = aq | base.B2i32(E != ar) | as | at | au + base.B2i32(1 < uint32(av))
aC:
	ax = (D^-1)&32 + al + aw
	ay = 1
	az = am - ay
	if az != 0 {
		C = C + 4
		k = k - ay
		al = ax
		am = az
		an = D
		goto ai
	}
	aA = ax
	goto af
aj:
	D = an
	goto ak
al:
	aq = ap
	goto am
an:
	G = F
	goto ao
ap:
	as = 8
	goto aq
ar:
	I = H
	goto as
at:
	at = 4
	goto au
av:
	K = J
	goto aw
ax:
	au = 2
	goto ay
az:
	av = L
	goto aA
aB:
	aw = ao
	goto aC
ag:
	aB = aA
	goto ah
k:
	d = 0
	goto d
l:
	aE = aD
	goto m
n:
	P = O
	goto o
p:
	aF = 8
	goto q
r:
	R = Q
	goto s
t:
	aG = 4
	goto u
v:
	T = S
	goto w
x:
	aH = 2
	goto y
z:
	aI = U
	goto A
B:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aJ
	return 1
E:
	Fn15026(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn15027(m, 8987290, 271, 8626644)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aM = 0
	Fn15028(m, 3, 113, aM, aM)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	return 0
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	goto c
G:
	aQ = l0
	goto H
I:
	aR = 0
	bv = base.B2i32(l1 == aR) - base.B2i32(l0 == aR)
	goto ad
aD:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = p - bU
	if a3 != 0 {
		e = a3
		goto b
	}
	ab = 0
	if p <= ab {
		e = ab
		goto b
	}
	a4 = p<<2 - 4
	ac = a4 + n
	a5 = p + 1
	ad = o + a4
aE:
	a6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if a6 == a7 {
		goto aF
	}
	if uint32(a7) < uint32(a6) {
		goto aG
	}
	ba = -1
aH:
	e = ba
	goto b
J:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bT&4 == 0 {
		goto aD
	}
	goto K
L:
	c = f
	goto M
aF:
	a8 = 4
	a9 = a5 - 1
	if 2 <= a9 {
		ac = ac - a8
		a5 = a9
		ad = ad - a8
		goto aE
	}
	e = ab
	goto b
aG:
	ba = 1
	goto aH
P:
	bV = *(*int32)(unsafe.Add(a, uint32(o+c<<2)))
	if bV != 0 {
		goto aI
	}
	r = -1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	bc = r ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	bd = 1
	ae = bc&bd | r&q
	af = c + bd
	goto Q
aI:
	r = 0
	goto aJ
S:
	t = 0
	goto T
U:
	u = 0
	goto V
W:
	bY = *(*int32)(unsafe.Add(a, uint32(n+c<<2)))
	if bY != 0 {
		goto aK
	}
	v = -1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	bn = v ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bn
	ag = bn | v&j
	ah = c + 1
	goto X
aK:
	v = 0
	goto aL
Z:
	x = 0
	goto aa
ab:
	y = 0
	goto ac
}
func Fn14778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a0, a1, ab, a2, ac, a3, a4, g, h, ad, ae, E, q, a5, i, af int32
	var ag, ah, a6, a7, F, G, ai, aj, ak, al, am, r, s, j, k, an int32
	var ao, H, t, a8, l, ap, aq, ar, a9, ba, I, J, as, at, au, av int32
	var aw, u, v, K, bb, b, ax, bc, L, d, bd, e, be, f, bf, c int32
	var bg, bh, bi, bj, bk, ay, az, N, w, bl, n, aA, aB, aC, bm, bn int32
	var O, P, aD, aE, aF, aG, aH, x, y, aI, aJ, Q, z, bo, o, aK int32
	var aL, aM, bp, bq, R, S, aN, aO, aP, aQ, aR, A, B, p, aS, br int32
	var aT, T, bs, C, aU, D, U, V, aV, aW, bt, bu, W, X, Y, aX int32
	var bv, bw, Z, bx, by, aY, aZ, bz, aa int32
	a0 = Fn14875(m, l0, l1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ab = Fn14875(m, l0, l2)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a0 != 0 {
		goto u
	}
	ac = 1
	if ab != 0 {
		aa = ac
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if a3 == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if a4 == 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 0 {
		goto v
	}
	ad = 0
w:
	if ad == 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if E != 0 {
		goto y
	}
	q = 1
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if E != a5 {
		r = q
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+4))
	af = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if af < i {
		r = q
		goto b
	}
	if E != 0 {
		goto A
	}
	ag = -1
B:
	if i < af {
		goto m
	}
	if i <= 0 {
		goto C
	}
	ah = i<<2 - 4
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	F = ah + a6
	G = a7 + ah
	ai = i + 1
D:
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(ak) < uint32(aj) {
		r = q
		goto b
	}
	if uint32(aj) < uint32(ak) {
		goto m
	}
	al = 4
	am = ai - 1
	if 2 <= am {
		F = F - al
		G = G - al
		ai = am
		goto D
	}
	s = 0
h:
	if s != 0 {
		aa = ac
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if k != 0 {
		goto E
	}
	an = 0
F:
	if an == 0 {
		goto G
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if H != 0 {
		goto H
	}
	t = 1
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if H != a8 {
		u = t
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ap < l {
		u = t
		goto c
	}
	if H != 0 {
		goto J
	}
	aq = -1
K:
	if l < ap {
		goto n
	}
	if l <= 0 {
		goto L
	}
	ar = l<<2 - 4
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	I = ar + a9
	J = ba + ar
	as = l + 1
M:
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(au) < uint32(at) {
		u = t
		goto c
	}
	if uint32(at) < uint32(au) {
		goto n
	}
	av = 4
	aw = as - 1
	if 2 <= aw {
		I = I - av
		J = J - av
		as = aw
		goto M
	}
	v = 0
i:
	return base.B2i32(v != 0)
a:
	return 0
u:
	return base.B2i32(ab == 0)
g:
	return aa
l:
	if l3 != 0 {
		b = l3
		ax = 0
		goto o
	}
	K = Fn14380(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if K != 0 {
		b = K
		ax = K
		goto o
	}
	return -1
v:
	ad = g
	goto w
x:
	if g != 0 {
		goto N
	}
	ae = base.B2i32(h != 0)
O:
	s = ae
	goto h
N:
	ae = -1
	goto O
y:
	q = -1
	goto z
b:
	s = r
	goto h
A:
	ag = 1
	goto B
m:
	r = ag
	goto b
C:
	s = 0
	goto h
E:
	an = j
	goto F
G:
	if j != 0 {
		goto P
	}
	ao = base.B2i32(k != 0)
Q:
	v = ao
	goto i
P:
	ao = -1
	goto Q
H:
	t = -1
	goto I
c:
	v = u
	goto i
J:
	aq = 1
	goto K
n:
	u = aq
	goto c
L:
	v = 0
	goto i
o:
	Fn14384(m, b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	L = -1
	d = Fn14386(m, b)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	e = Fn14386(m, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	f = Fn14386(m, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	c = Fn14386(m, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if c == 0 {
		p = L
		goto d
	}
	bh = Fn14874(m, l0, l1, d, e, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		p = L
		goto d
	}
	bj = Fn14874(m, l0, l2, f, c, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		p = L
		goto d
	}
	if f != 0 {
		goto R
	}
	ay = 0
S:
	if ay == 0 {
		goto T
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if N != 0 {
		goto U
	}
	w = 1
V:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if N != bl {
		x = w
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aA < n {
		x = w
		goto e
	}
	if N != 0 {
		goto W
	}
	aB = -1
X:
	if n < aA {
		goto p
	}
	if n <= 0 {
		goto Y
	}
	aC = n<<2 - 4
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	O = aC + bm
	P = bn + aC
	aD = n + 1
Z:
	aE = *(*int32)(unsafe.Add(a, uint32(O)))
	aF = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(aF) < uint32(aE) {
		x = w
		goto e
	}
	if uint32(aE) < uint32(aF) {
		goto p
	}
	aG = 4
	aH = aD - 1
	if 2 <= aH {
		O = O - aG
		P = P - aG
		aD = aH
		goto Z
	}
	y = 0
j:
	if y != 0 {
		p = 1
		goto d
	}
	if c != 0 {
		goto aa
	}
	aI = 0
ab:
	if aI == 0 {
		goto ac
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if Q != 0 {
		goto ad
	}
	z = 1
ae:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q != bo {
		A = z
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aK < o {
		A = z
		goto f
	}
	if Q != 0 {
		goto af
	}
	aL = -1
ag:
	if o < aK {
		goto q
	}
	if o <= 0 {
		goto ah
	}
	aM = o<<2 - 4
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	R = aM + bp
	S = bq + aM
	aN = o + 1
ai:
	aO = *(*int32)(unsafe.Add(a, uint32(R)))
	aP = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(aP) < uint32(aO) {
		A = z
		goto f
	}
	if uint32(aO) < uint32(aP) {
		goto q
	}
	aQ = 4
	aR = aN - 1
	if 2 <= aR {
		R = R - aQ
		S = S - aQ
		aN = aR
		goto ai
	}
	B = 0
k:
	p = base.B2i32(B != 0)
d:
	if b != 0 {
		goto aj
	}
r:
	Fn14383(m, ax)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aa = p
	goto g
R:
	ay = d
	goto S
T:
	if d != 0 {
		goto ak
	}
	az = base.B2i32(f != 0)
al:
	y = az
	goto j
ak:
	az = -1
	goto al
U:
	w = -1
	goto V
e:
	y = x
	goto j
W:
	aB = 1
	goto X
p:
	x = aB
	goto e
Y:
	y = 0
	goto j
aa:
	aI = e
	goto ab
ac:
	if e != 0 {
		goto am
	}
	aJ = base.B2i32(c != 0)
an:
	B = aJ
	goto k
am:
	aJ = -1
	goto an
ad:
	z = -1
	goto ae
f:
	B = A
	goto k
af:
	aL = 1
	goto ag
q:
	A = aL
	goto f
ah:
	B = 0
	goto k
aj:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aS != 0 {
		goto ao
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aT = br - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aT
	T = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	C = *(*int32)(unsafe.Add(a, uint32(bs+aT<<2)))
	if uint32(T) <= uint32(C) {
		goto s
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = T - C
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU - D
	U = 1
	V = (aU - U) & 15
	if D&U == 0 {
		W = D
		X = V
		goto t
	}
	aV = 1
	aW = D - aV
	if V != 0 {
		W = aW
		X = V - aV
		goto t
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bu
	W = aW
	X = 15
t:
	if T == C+U {
		goto s
	}
	Y = X
	aX = W
ap:
	if Y == 0 {
		goto aq
	}
	Z = Y - 1
ar:
	if Z != 0 {
		goto as
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = by
	aY = 15
at:
	aZ = aX - 2
	if aZ != 0 {
		Y = aY
		aX = aZ
		goto ap
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	goto r
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aS - 1
	goto r
aq:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw
	Z = 15
	goto ar
as:
	aY = Z - 1
	goto at
}
func Fn15076(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, n, o, f, p, q, g, c, d, r, h, s, t, u int32
	var i, v, e int32
	var j, w, x int64
	k = m.G0
	b = k - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l1
	if l0 != 0 {
		goto e
	}
f:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8982509, 37, 8724300)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 6, 147, f, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	e = -2
d:
	m.G0 = b + 80
	return e
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if g == 920 {
		goto c
	}
	if g == 28 {
		goto c
	}
	e = -1
	goto d
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if l&8 != 0 {
		goto g
	}
	goto f
a:
	return 0
c:
	if l1 <= 0 {
		goto b
	}
	c = b + 32
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(c))) = 8686298
	d = b + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = j
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	w = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = x
	h = Fn15721(m, l0, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h != -2 {
		e = h
		goto d
	}
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8982509, 261, 8686267)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 6, 147, i, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15110(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, n, f, o, p, q, c, e, r, g, s, t, u int32
	var h, v, w, d int32
	var i, x, y int64
	j = m.G0
	b = j - 80
	m.G0 = b
	if l0 != 0 {
		goto c
	}
d:
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8982530, 26, 8534090)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 6, 147, f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = -2
b:
	m.G0 = b + 80
	return d
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto f
	}
g:
	c = b + 32
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(c))) = 8695902
	e = b + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(e))) = i
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	x = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = y
	g = Fn15721(m, l0, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	switch g + 2 {
	case 0:
		goto h
	default:
		d = g
		goto b
	case 3:
		goto i
	}
c:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if k&8 != 0 {
		goto e
	}
	goto d
a:
	return 0
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if q != 408 {
		d = -1
		goto b
	}
	goto g
i:
	Fn15908(m, l1, 8982530, 234)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 1
	goto b
h:
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8982530, 231, 8695842)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 6, 147, h, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = -2
	goto b
}
func Fn15166(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, n, b, e, g, h, o, p, q, i, r, s, j, t, u, v int32
	var w, x, k, l, c int32
	var d int64
	f = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == f {
		c = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if 0 <= g {
		c = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	o = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if o != 0 {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if v&8 == 0 {
		goto b
	}
	w = Fn15141(m, l0, 37, 0, b+44)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if 0 < w {
		goto b
	}
	c = -1
a:
	m.G0 = b + 48
	return c
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l
	c = l
	goto a
e:
	k = -1
	if i != k {
		c = k
		goto a
	}
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = 8686228
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	i = Fn15489(m, p, q, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if i <= 0 {
		goto e
	}
	if b == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = base.B2i32(s != -1)
g:
	if j == 0 {
		goto b
	}
	t = Fn15974(m, b, b+44)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	if t != 0 {
		goto b
	}
	c = -1
	goto a
c:
	return 0
f:
	j = 0
	goto g
}
func Fn15273(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, b, d, h, i, j, s, t, u, v, k, l, n, w, x int32
	var y, o, z, A, f, B, C, D, E, g, F, G, H, p, q, I int32
	var r int32
	e = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = l0 + 8
	h = c + -20
	i = c + -16
	j = c + -12
	if h != 0 {
		goto c
	}
d:
	if i != 0 {
		goto e
	}
f:
	if j != 0 {
		goto g
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	k = c + -40
	l = c + -52
	n = c + -56
	if k != 0 {
		goto i
	}
j:
	if l != 0 {
		goto k
	}
l:
	if n != 0 {
		goto m
	}
n:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z == -1 {
		g = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if A == 0 {
		g = e
		goto a
	}
	if o <= 0 {
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -48
	f = Fn14407(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if f == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = Fn14415(m, f, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		g = c + -32
		goto a
	}
	p = f
	q = 0
p:
	Fn14406(m, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	r = q
q:
	m.G0 = b - -64
	return r
c:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	goto d
e:
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	goto h
i:
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	goto j
k:
	x = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	goto l
m:
	y = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	goto n
a:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	F = Fn14188(m, c+-20, l1, 23383272)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		H = *(*int32)(unsafe.Add(a, uint32(b)+36))
		p = H
		q = F
		goto p
	}
b:
	return 0
o:
	r = e
	goto q
}
func Fn15359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, p, q, e, i, j, k, l, n, c, r, s, t, u, v, w int32
	var x, y, z, g, A, B, o, h, C, D, E, F, d, G, f, H int32
	b = 0
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < b {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = *(*int32)(unsafe.Add(a, uint32(e)+64))
	n = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if i == 0 {
		f = b
		goto c
	}
	if k == 0 {
		f = b
		goto c
	}
	if j == 0 {
		f = b
		goto c
	}
	c = Fn15956(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		f = b
		goto c
	}
	s = Fn15961(m, c, 8632053, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		d = b
		goto b
	}
	u = Fn15961(m, c, 8624217, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		d = b
		goto b
	}
	w = Fn15961(m, c, 8768509, j)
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
	g = 4
f:
	if n != 0 {
		goto g
	}
	o = g
h:
	h = Fn15966(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if h == 0 {
		d = b
		goto b
	}
	D = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l1, o, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn16014(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = D
b:
	Fn15957(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = d
c:
	H = m.G0
	m.G0 = H + 32
	return f
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	y = Fn15961(m, c, 8991905, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		d = b
		goto b
	}
	g = 6
	goto f
g:
	A = Fn15961(m, c, 8426841, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		d = b
		goto b
	}
	o = g | 1
	goto h
}
func Fn15365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, l, e, n, o, f, c, p, q, g, r, s, h, t, b int32
	var u, i, v, w, x, y, j, z int32
	if l2 != 0 {
		goto c
	}
d:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8983728, 35, 8809537)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 16, 124, e, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if o == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if f == 0 {
		goto b
	}
	c = Fn16134(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
g:
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8983728, 45, 8809537)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 16, 167, h, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
c:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d != 0 {
		goto e
	}
	goto d
a:
	return 0
b:
	b = Fn14150(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if b == 0 {
		goto h
	}
	i = Fn14800(m, l2, b+8)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i <= 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 16
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return 1
f:
	if c == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = q
l:
	if g != 0 {
		goto j
	}
	goto g
k:
	g = 0
	goto l
h:
	return 0
i:
	Fn14151(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8983728, 59, 8809537)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 16, 524304, j, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
}
func Fn15406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, c, G, aH, T, aI, aJ, aK, aL, aM, aN, aO, aP, H, d, U int32
	var V, W, X, Y, Z, aa, ab, ac, I, J, e, f, j, ad, aQ, ae int32
	var aR, k, aS, K, aT, af, C, L, aU, l, ag, aV, N, aW, aX, n int32
	var aY, aZ, ah, a0, o, ai, a1, aj, a2, a3, p, a4, a5, a6, q, a7 int32
	var a8, ak, a9, r, ba, bb, bc, s, bd, al, be, bf, D, bg, bh, bi int32
	var bj, b, g, am, an, ao, ap, aq, ar, as, at, au, O, P, h, i int32
	var t, av, bk, aw, bl, u, bm, Q, bn, ax, E, R, bo, v, ay, bp int32
	var S, bq, br, w, bs, bt, az, bu, x, aA, bv, aB, bw, bx, y, by int32
	var bz, bA, z, bB, bC, aC, bD, A, bE, bF, bG, B, bH, aD, bI, bJ int32
	var F, bK, bL, bM, bN, bO, bP, bQ, aE, bR, aF int32
	aG = m.G0
	c = aG - 400
	m.G0 = c
	G = Fn15101(m, l0, 9194721, l3)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	T = 0
	aI = Fn15099(m, l2, 32, c+160, T, G)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn15079(m, G)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aI != 0 {
		goto c
	}
	aE = T
d:
	Fn15911(m, c+160, 64)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aF = aE
e:
	m.G0 = c + 400
	return aF
a:
	return 0
b:
	aF = 0
	goto e
c:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	aM = aL & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(aM)
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+191)))
	aO = aN&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(c)+191)) = uint8(aO)
	Fn15393(m, c, c+160)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	H = c + 320
	Fn15400(m, H, c+80)
	a = m.M
	Fn15398(m, c+272, c, H)
	a = m.M
	d = c + 224
	Fn15398(m, d, c+40, H)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+32))
	V = *(*int32)(unsafe.Add(a, uint32(d)+28))
	W = *(*int32)(unsafe.Add(a, uint32(d)+24))
	X = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+36))
	J = 19
	e = 25
	f = 26
	j = ((U+(V+(W+(X+(Y+(Z+(aa+(ab+(ac+(I*J+16777216)>>(uint(e)%32))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32)+I)>>(uint(e)%32)*J + ac
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(j)
	ad = 16
	aQ = int32(uint32(j) >> (uint(ad) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(aQ)
	ae = 8
	aR = int32(uint32(j) >> (uint(ae) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(aR)
	k = ab + j>>(uint(f)%32)
	aS = int32(uint32(k) >> 14)
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(aS)
	K = 6
	aT = int32(uint32(k) >> (uint(K) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(aT)
	af = 24
	C = 3
	L = 2
	aU = int32(uint32(j)>>(uint(af)%32))&C | k<<(uint(L)%32)
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(aU)
	l = aa + k>>(uint(e)%32)
	ag = 13
	aV = int32(uint32(l) >> (uint(ag) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(aV)
	N = 5
	aW = int32(uint32(l) >> (uint(N) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(aW)
	aX = l<<(uint(C)%32) | int32(uint32(k&29360128)>>22)
	*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(aX)
	n = Z + l>>(uint(f)%32)
	aY = int32(uint32(n) >> 11)
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(aY)
	aZ = int32(uint32(n) >> (uint(C) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(aZ)
	ah = 21
	a0 = n<<(uint(N)%32) | int32(uint32(l&65011712)>>(uint(ah)%32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(a0)
	o = Y + n>>(uint(e)%32)
	ai = 18
	a1 = int32(uint32(o) >> (uint(ai) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(a1)
	aj = 10
	a2 = int32(uint32(o) >> (uint(aj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(a2)
	a3 = int32(uint32(o) >> (uint(L) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(a3)
	p = X + o>>(uint(f)%32)
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(p)
	a4 = o<<(uint(K)%32) | int32(uint32(n&33030144)>>(uint(J)%32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(a4)
	a5 = int32(uint32(p) >> (uint(ad) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(a5)
	a6 = int32(uint32(p) >> (uint(ae) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(a6)
	q = W + p>>(uint(e)%32)
	a7 = int32(uint32(q) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(l1)+21)) = uint8(a7)
	a8 = int32(uint32(q) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(a8)
	ak = 1
	a9 = int32(uint32(p)>>(uint(af)%32))&ak | q<<(uint(ak)%32)
	*(*uint8)(unsafe.Add(a, uint32(l1)+19)) = uint8(a9)
	r = V + q>>(uint(f)%32)
	ba = int32(uint32(r) >> (uint(ag) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(ba)
	bb = int32(uint32(r) >> (uint(N) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+23)) = uint8(bb)
	bc = r<<(uint(C)%32) | int32(uint32(q&58720256)>>23)
	*(*uint8)(unsafe.Add(a, uint32(l1)+22)) = uint8(bc)
	s = U + r>>(uint(e)%32)
	bd = int32(uint32(s) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(l1)+27)) = uint8(bd)
	al = 4
	be = int32(uint32(s) >> (uint(al) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+26)) = uint8(be)
	bf = s<<(uint(al)%32) | int32(uint32(r&31457280)>>(uint(ah)%32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+25)) = uint8(bf)
	D = I + s>>(uint(f)%32)
	bg = int32(uint32(D) >> (uint(aj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(bg)
	bh = int32(uint32(D) >> (uint(L) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+29)) = uint8(bh)
	bi = int32(uint32(D&33292288) >> (uint(ai) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+31)) = uint8(bi)
	bj = D<<(uint(K)%32) | int32(uint32(s&66060288)>>20)
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(bj)
	b = c + 368
	g = c + 272
	am = *(*int32)(unsafe.Add(a, uint32(g)+32))
	an = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(g)+36))
	P = 19
	h = 25
	i = 26
	t = ((am+(an+(ao+(ap+(aq+(ar+(as+(at+(au+(O*P+16777216)>>(uint(h)%32))>>(uint(i)%32))>>(uint(h)%32))>>(uint(i)%32))>>(uint(h)%32))>>(uint(i)%32))>>(uint(h)%32))>>(uint(i)%32))>>(uint(h)%32))>>(uint(i)%32)+O)>>(uint(h)%32)*P + au
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(t)
	av = 16
	bk = int32(uint32(t) >> (uint(av) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(bk)
	aw = 8
	bl = int32(uint32(t) >> (uint(aw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bl)
	u = at + t>>(uint(i)%32)
	bm = int32(uint32(u) >> 14)
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(bm)
	Q = 6
	bn = int32(uint32(u) >> (uint(Q) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(bn)
	ax = 24
	E = 3
	R = 2
	bo = int32(uint32(t)>>(uint(ax)%32))&E | u<<(uint(R)%32)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(bo)
	v = as + u>>(uint(h)%32)
	ay = 13
	bp = int32(uint32(v) >> (uint(ay) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(bp)
	S = 5
	bq = int32(uint32(v) >> (uint(S) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(bq)
	br = v<<(uint(E)%32) | int32(uint32(u&29360128)>>22)
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(br)
	w = ar + v>>(uint(i)%32)
	bs = int32(uint32(w) >> 11)
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(bs)
	bt = int32(uint32(w) >> (uint(E) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(bt)
	az = 21
	bu = w<<(uint(S)%32) | int32(uint32(v&65011712)>>(uint(az)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(bu)
	x = aq + w>>(uint(h)%32)
	aA = 18
	bv = int32(uint32(x) >> (uint(aA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(bv)
	aB = 10
	bw = int32(uint32(x) >> (uint(aB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(bw)
	bx = int32(uint32(x) >> (uint(R) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(bx)
	y = ap + x>>(uint(i)%32)
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(y)
	by = x<<(uint(Q)%32) | int32(uint32(w&33030144)>>(uint(P)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(by)
	bz = int32(uint32(y) >> (uint(av) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(bz)
	bA = int32(uint32(y) >> (uint(aw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(bA)
	z = ao + y>>(uint(h)%32)
	bB = int32(uint32(z) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(bB)
	bC = int32(uint32(z) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(bC)
	aC = 1
	bD = int32(uint32(y)>>(uint(ax)%32))&aC | z<<(uint(aC)%32)
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(bD)
	A = an + z>>(uint(i)%32)
	bE = int32(uint32(A) >> (uint(ay) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(bE)
	bF = int32(uint32(A) >> (uint(S) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(bF)
	bG = A<<(uint(E)%32) | int32(uint32(z&58720256)>>23)
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(bG)
	B = am + A>>(uint(h)%32)
	bH = int32(uint32(B) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(bH)
	aD = 4
	bI = int32(uint32(B) >> (uint(aD) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(bI)
	bJ = B<<(uint(aD)%32) | int32(uint32(A&31457280)>>(uint(az)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(bJ)
	F = O + B>>(uint(i)%32)
	bK = int32(uint32(F) >> (uint(aB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(bK)
	bL = int32(uint32(F) >> (uint(R) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(bL)
	bM = int32(uint32(F&33292288) >> (uint(aA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(bM)
	bN = F<<(uint(Q)%32) | int32(uint32(B&66060288)>>20)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(bN)
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+31)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+368)))
	bQ = bO ^ bP<<7
	*(*uint8)(unsafe.Add(a, uint32(l1)+31)) = uint8(bQ)
	aE = 1
	goto d
}
func Fn15461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, o, i, g, j, k, p, l, q, d, e, n, b, f int32
	c = 0
	if l1 == c {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		f = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if k == 0 {
		f = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = 32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	switch d - 1034 {
	case 0:
		e = l
		goto b
	case 1:
		goto g
	default:
	}
	if d == 1087 {
		e = l
		goto b
	}
	e = 57
b:
	if uint32(p) < uint32(e) {
		f = c
		goto a
	}
	n = 32
	switch d - 1034 {
	case 0:
		b = n
		goto c
	case 1:
		goto h
	default:
	}
	if d == 1087 {
		b = n
		goto c
	}
	b = 57
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	if b == 0 {
		goto d
	}
	base.MemoryCopy(m, l1, k, b)
d:
	f = 1
a:
	return f
f:
	h = 32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	switch i - 1034 {
	case 0:
		g = h
		goto e
	case 1:
		goto i
	default:
	}
	if i == 1087 {
		g = h
		goto e
	}
	g = 57
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 56
	goto d
g:
	e = 56
	goto b
h:
	b = 56
	goto c
}
func Fn15602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, c, k, e, l, f, n, o, p, q, r, g, s int32
	var b int32
	d = Fn15591(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d <= 0 {
		b = d
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if i != 2 {
		b = 0
		goto b
	}
	if l0 == 1 {
		goto e
	}
	c = Fn15590(m, l0, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l0 != 7 {
		b = c
		goto b
	}
	if c <= 0 {
		b = c
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	l = Fn28015(m, e, 8476394)
	a = m.M
	if l != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = 0
	return c
b:
	return b
a:
	return 0
c:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8986034, 1134, 8969129)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 6, 147, g, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = -2
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(l2)+20)) = 4294967294
	goto c
f:
	p = Fn28015(m, e, 8775802)
	a = m.M
	if p != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = 1
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = f
	n = Fn15590(m, 1, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return n
i:
	f = 8775802
	goto d
e:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	switch j {
	case 0:
		f = 8476394
		goto d
	case 1:
		goto i
	default:
		goto c
	}
}
func Fn15678(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o int32
	if l0 <= 1033 {
		goto b
	}
	switch l0 - 1034 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	switch l0 - 1087 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	if l0 == 1172 {
		goto g
	}
a:
	n = Fn16136(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto h
	}
	return n
i:
	l = *(*int32)(unsafe.Add(a, _consts[148]))
	return l
j:
	k = *(*int32)(unsafe.Add(a, _consts[145]))
	return k
g:
	j = *(*int32)(unsafe.Add(a, _consts[149]))
	return j
d:
	i = *(*int32)(unsafe.Add(a, _consts[150]))
	return i
c:
	h = *(*int32)(unsafe.Add(a, _consts[151]))
	return h
f:
	g = *(*int32)(unsafe.Add(a, _consts[152]))
	return g
e:
	f = *(*int32)(unsafe.Add(a, _consts[153]))
	return f
k:
	if l0 != 408 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[154]))
	return e
l:
	d = *(*int32)(unsafe.Add(a, _consts[147]))
	return d
b:
	if l0 <= 407 {
		goto m
	}
	switch l0 - 912 {
	case 0:
		goto l
	case 1, 2, 3, 4, 5, 6, 7:
		goto a
	case 8:
		goto i
	default:
		goto k
	}
m:
	if l0 == 6 {
		goto n
	}
	if l0 == 28 {
		goto j
	}
	if l0 != 116 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[146]))
	return c
n:
	b = *(*int32)(unsafe.Add(a, _consts[144]))
	return b
h:
	return 0
}
func Fn15695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, o, b, p, q, r, e, s, t, u, f, v, w, x, l, y int32
	var z, A, g, c, B, C, D, E, n, F, G, H, I, J, h, i int32
	var j, K, k int32
	d = 0
	o = m.G0
	b = o - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p&512 != 0 {
		goto f
	}
	e = Fn15082(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	w = Fn15097(m, e, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto h
	}
	l = l0
i:
	y = Fn15092(m, l, b+16, b+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15083(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	Fn15712(m, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = i
	goto d
c:
	g = -1
	c = Fn15713(m, l4, l3, l5)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c == 0 {
		i = g
		j = d
		goto b
	}
	C = Fn15740(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C <= 0 {
		h = g
		goto e
	}
	if l0 == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = E
k:
	F = Fn15727(m, c, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F <= 0 {
		h = g
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = Fn15741(m, c, l1, l2, b+16, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = I
e:
	i = h
	j = c
	goto b
f:
	q = Fn15092(m, l0, b+16, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto c
	}
	i = d
	j = d
	goto b
a:
	return 0
g:
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8974139, 34, 8420069)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 6, 524294, f, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = f
	goto d
h:
	l = e
	goto i
j:
	n = 0
	goto k
}
func Fn15935(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, t, u, k, d, e, f, l, n, o, v, w, p, g, q, r int32
	var h, x, y, z, A, i, s, B, j, b int32
	c = 0
	if l1 == c {
		b = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if t == 0 {
		b = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u-k) < uint32(l1) {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(l1) <= uint32(e-k) {
		goto b
	}
	if uint32(e) < uint32(l1) {
		goto d
	}
	f = e
e:
	l = f << 1
	if uint32(l) <= 256 {
		goto f
	}
	n = l
g:
	if f < 0 {
		goto h
	}
	o = n
i:
	v = Fn14501(m, d, o)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto j
	}
	if v == 0 {
		b = c
		goto a
	}
b:
	if l2 == 0 {
		b = 1
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p == 0 {
		goto k
	}
	h = p
l:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if x&1 != 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = h + A
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	s = 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if B&s == 0 {
		b = s
		goto a
	}
	j = i - l1
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	b = 1
a:
	return b
d:
	f = l1
	goto e
f:
	n = 256
	goto g
h:
	o = -1
	goto i
j:
	return 0
k:
	g = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q == g {
		j = g
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if r == 0 {
		j = g
		goto c
	}
	h = r
	goto l
m:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = h + y - z
	goto n
}
func Fn16062(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, e, r, P, s, t, f, Q, R, u, g, v, S, w, x, h int32
	var T, U, V, y, i, z, W, A, B, j, C, X, Y, D, Z, aa int32
	var E, ab, ac, k, ad, F, b, l, d, ae, af, ag, c, G, H, n int32
	var I, ah, J, K, o, ai, aj, ak, L, N, al, O, p int32
	_, _, _ = Q, U, ab
	if l1 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == 0 {
		goto d
	}
	e = l1
	r = q
h:
	P = Fn28015(m, 8669482, r)
	a = m.M
	if P == 0 {
		goto i
	}
	s = e + 20
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 0 {
		e = s
		r = t
		goto h
	}
d:
	f = 0
j:
	if f != 0 {
		goto k
	}
l:
	if l1 == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u == 0 {
		goto e
	}
	g = l1
	v = u
m:
	S = Fn28015(m, 8825511, v)
	a = m.M
	if S == 0 {
		goto n
	}
	w = g + 20
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x != 0 {
		g = w
		v = x
		goto m
	}
e:
	h = 0
o:
	if h != 0 {
		goto p
	}
q:
	if l1 == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y == 0 {
		goto f
	}
	i = l1
	z = y
r:
	W = Fn28015(m, 8824197, z)
	a = m.M
	if W == 0 {
		goto s
	}
	A = i + 20
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != 0 {
		i = A
		z = B
		goto r
	}
f:
	j = 0
t:
	if j != 0 {
		goto u
	}
v:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if k == 0 {
		p = 1
		goto g
	}
	if k == 0 {
		goto w
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	F = ad
x:
	if 0 < F {
		goto y
	}
z:
	p = 1
g:
	return p
i:
	f = e
	goto j
k:
	Q = Fn16002(m, f, 9189381)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto l
	}
a:
	return 0
n:
	h = g
	goto o
p:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = Fn16002(m, h, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto q
s:
	j = i
	goto t
u:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C == 0 {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(C)+32))
	E = aa
B:
	ab = Fn16002(m, j, E)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto v
A:
	Fn15026(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15027(m, 8988570, 219, 8824065)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	D = 0
	Fn15028(m, 37, 786690, D, D)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	E = 0
	goto B
w:
	F = -1
	goto x
y:
	b = 0
C:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = 0
	if l == d {
		c = d
		goto b
	}
	if b < 0 {
		c = d
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if ae <= b {
		c = d
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af+b<<2)))
	c = ag
b:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if l1 == 0 {
		goto c
	}
	if G == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if H == 0 {
		goto c
	}
	n = l1
	I = H
D:
	ah = Fn28015(m, G, I)
	a = m.M
	if ah == 0 {
		goto E
	}
	J = n + 20
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K != 0 {
		n = J
		I = K
		goto D
	}
c:
	o = 0
F:
	if o == 0 {
		goto G
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = Fn16002(m, o, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		p = 0
		goto g
	}
G:
	L = b + 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if N == 0 {
		goto H
	}
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	O = al
I:
	if L < O {
		b = L
		goto C
	}
	goto z
E:
	o = n
	goto F
H:
	O = -1
	goto I
}
func Fn16138(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, d, u, P, v, Q, w, R, S, T, U, V, l, W, f, b int32
	var X, x, y, z, A, B, n, C, h, i, Y, o, p, Z, g, D int32
	var q, E, F, c, G, aa, H, r, s, I, t, J, K, j, k, L int32
	var N, ab, ac, ad, ae, af, ag, e int32
	_ = ac
	O = m.G0
	d = O - 16
	m.G0 = d
	if l1 != 0 {
		goto c
	}
	u = Fn16139(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if u == 0 {
		goto e
	}
	w = u
f:
	R = Fn16134(m, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = R
b:
	m.G0 = d + 16
	return e
c:
	f = 0
	b = Fn14108(m, f, f, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if b <= 0 {
		e = f
		goto b
	}
	if b < 0 {
		goto g
	}
	x = 2
	if uint32(b) < 128 {
		n = x
		goto h
	}
	y = x
	z = b
i:
	A = y + 1
	B = int32(uint32(z) >> 8)
	if B != 0 {
		y = A
		z = B
		goto i
	}
	n = A
h:
	if b^2147483647 <= n {
		goto j
	}
	C = b + n
k:
	h = C
l:
	if h < 0 {
		e = f
		goto b
	}
	i = Fn15905(m, h, 8978134, 378)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if i == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	o = d + 12
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = 6
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(Z)
	g = p + 1
	if 128 <= b {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(o))) = p + 2
n:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = Fn14108(m, ab, b, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	ae = Fn14111(m, 0, d+8, h)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn15908(m, i, 8978134, 389)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = ae
	goto b
o:
	T = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	if uint32(T-48) < 10 {
		goto c
	}
	Fn15026(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn15027(m, 8978134, 363, 8726789)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 8, 103, l, l)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		e = l
		goto b
	}
a:
	return 0
e:
	v = Fn16140(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if v == 0 {
		goto o
	}
	w = v
	goto f
g:
	h = -1
	goto l
j:
	C = -1
	goto k
m:
	D = 0
	q = 1
	E = b
p:
	F = 1
	c = D + F
	G = int32(uint32(E) >> 8)
	if G != 0 {
		D = c
		q = q + F
		E = G
		goto p
	}
	aa = c | 128
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aa)
	if c&3 != 0 {
		goto q
	}
	J = b
	K = c
r:
	if 3 <= uint32(c-1) {
		goto s
	}
d:
	*(*int32)(unsafe.Add(a, uint32(o))) = c + g + 1
	goto n
q:
	H = 0
	r = b
	s = H
t:
	*(*uint8)(unsafe.Add(a, uint32(s+(c+g)))) = uint8(r)
	I = int32(uint32(r) >> 8)
	t = s - 1
	if H-q&3 != t {
		r = I
		s = t
		goto t
	}
	J = I
	K = c + t
	goto r
s:
	j = J
	k = K - 3
u:
	L = 8
	*(*int32)(unsafe.Add(a, uint32(k+g))) = int32(uint32((j^base.I32_rotr(j, int32(16)))&-16711936)>>(uint(L)%32)) ^ base.I32_rotr(j, L)
	N = 4
	if N < k+3 {
		j = 0
		k = k - N
		goto u
	}
	goto d
	goto d
}
func Fn16425(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, r, s, l, t, e, u, f, v, g, w, n, b, x, o, h int32
	var c, y, p, i, d, z, q, j, A, B, C, D, E, F, G, H int32
	var I, J, K, L int64
	k = 0
	if l0 == k {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	s = *(*int32)(unsafe.Add(a, _consts[155]))
	I = *(*int64)(unsafe.Add(a, uint32(l0)))
	J = *(*int64)(unsafe.Add(a, _consts[156]))
	K = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	L = *(*int64)(unsafe.Add(a, _consts[157]))
	l = base.B2i32(base.I64_extend_i32_u(r^s)|(I^J|(K^L)) == 0)
i:
	if l != 0 {
		goto e
	}
	if l0 == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = t
k:
	if l0 == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = u
m:
	if l0 == 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = v
o:
	if l0 == 0 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = w
q:
	if e != 64 {
		goto r
	}
	h = 0
s:
	if f != 911 {
		goto t
	}
	i = k
u:
	if g != 64 {
		goto v
	}
	j = 0
w:
	if h == 0 {
		goto f
	}
	A = Fn15968(m, l1, l2, 8445663, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	if A != 0 {
		goto f
	}
	return 0
e:
	return 1
h:
	l = 1
	goto i
j:
	e = 64
	goto k
l:
	f = 911
	goto m
n:
	g = 64
	goto o
p:
	n = 20
	goto q
r:
	switch e - 672 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	default:
	}
	switch e - 1094 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	if e == 64 {
		b = 23547664
		goto a
	}
	o = 0
D:
	h = o
	goto s
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = x
	goto D
C:
	b = 23547712
	goto a
B:
	b = 23547704
	goto a
z:
	b = 23547696
	goto a
y:
	b = 23547688
	goto a
x:
	b = 23547680
	goto a
A:
	b = 23547672
	goto a
t:
	switch f - 672 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	default:
	}
	switch f - 1094 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
	if f == 64 {
		c = 23547664
		goto b
	}
	p = 0
K:
	i = p
	goto u
b:
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = y
	goto K
J:
	c = 23547712
	goto b
I:
	c = 23547704
	goto b
G:
	c = 23547696
	goto b
F:
	c = 23547688
	goto b
E:
	c = 23547680
	goto b
H:
	c = 23547672
	goto b
v:
	switch g - 672 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	default:
	}
	switch g - 1094 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
	if g == 64 {
		d = 23547664
		goto c
	}
	q = 0
R:
	j = q
	goto w
c:
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = z
	goto R
Q:
	d = 23547712
	goto c
P:
	d = 23547704
	goto c
N:
	d = 23547696
	goto c
M:
	d = 23547688
	goto c
L:
	d = 23547680
	goto c
O:
	d = 23547672
	goto c
f:
	if i == 0 {
		goto g
	}
	C = Fn15968(m, l1, l2, 8771242, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	if C != 0 {
		goto g
	}
	return 0
d:
	return 0
g:
	if j == 0 {
		goto S
	}
	E = Fn15968(m, l1, l2, 8445375, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	if E == 0 {
		return 0
	}
S:
	G = Fn15967(m, l1, l2, 8686543, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	if G != 0 {
		goto e
	}
	return 0
}
func Fn16445(m *base.Module, l0 int32) {
	a := m.M
	var h, i, c, d, e, f, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, b, H, g int32
	var I, J, K, L int32
	_ = j
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto d
	}
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = c - d
	if d < c {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if f == 0 {
		goto c
	}
	j = m.T0[f].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	Fn15879(m, 9, l0, l0+76)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	Fn16110(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn14406(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn14406(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn14404(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn14404(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn14404(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn14404(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn14404(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn14404(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn16413(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if b != 0 {
		goto e
	}
f:
	Fn16527(m, b, 10388)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	Fn16095(m, g, 10395, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn16093(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15908(m, l0, 8988908, 163)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	L = m.G0
	m.G0 = L + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10391
	goto f
}
func Fn16473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, n, c, d, e, o, j, p, f, g, k, q, r, s, t, u int32
	var v, h, w, x, y, z, l, b, A, B int32
	i = 0
	n = m.G0
	c = n - 80
	m.G0 = c
	d = -1
	e = Fn15082(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		b = d
		goto b
	}
	j = Fn15178(m, l4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if j <= 0 {
		b = d
		goto b
	}
	if l1 <= 0 {
		goto c
	}
	f = i
	g = i
d:
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(k)%32)) ^ base.I32_rotr(f, k)
	q = Fn15089(m, e, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		b = d
		goto b
	}
	s = Fn15090(m, e, l2, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		b = d
		goto b
	}
	u = Fn15090(m, e, c+76, 4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		b = d
		goto b
	}
	h = g + j
	if h <= l1 {
		goto e
	}
	y = Fn15092(m, e, c, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		b = d
		goto b
	}
	l = l1 - g
	if l == 0 {
		goto c
	}
	base.MemoryCopy(m, l0+g, c, l)
c:
	b = 0
b:
	Fn15911(m, c, 64)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15083(m, e)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		m.G0 = c + 80
		return b
	}
a:
	return 0
e:
	w = Fn15092(m, e, l0+g, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		b = d
		goto b
	}
	if h < l1 {
		f = f + 1
		g = h
		goto d
	}
	goto c
	goto c
}
func Fn16598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, b, k, l, n, o, p, q, r, s, e, t, u, v, w int32
	var f, x, g, y, z, h, A, i, B, C, c int32
	d = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4
	k = Fn14335(m, l0, 9297979, b+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k <= 0 {
		c = d
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = Fn14110(m, l0, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o <= 0 {
		c = d
		goto b
	}
	if l2 != 0 {
		goto d
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = Fn16144(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	u = Fn16153(m, e, b+24, b+28)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = Fn15479(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if g == 0 {
		goto c
	}
	y = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, 8, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
b:
	m.G0 = b + 32
	return c
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	q = Fn14335(m, l0, 9159099, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q <= 0 {
		c = d
		goto b
	}
	goto e
c:
	h = Fn14309(m, l0, 9356698, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = base.B2i32(h == 1)
	if l2 == 0 {
		c = i
		goto b
	}
	if h != 1 {
		c = i
		goto b
	}
	B = Fn16599(m, l0, l2, 8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
	goto b
}
func Fn16903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, d, p, q, r, e, s, f, t, u, v, g int32
	var w, x, y, h, z, A, B, i, C, j, b int32
	if l0 != 0 {
		goto c
	}
d:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8980178, 400, 8407338)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 11, 108, d, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
e:
	if c == 0 {
		goto f
	}
	f = Fn15666(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	switch f + 2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		j = f
		goto j
	default:
	}
k:
	j = 0
j:
	b = j
b:
	return b
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = Fn17072(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	goto d
a:
	return 0
f:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8980178, 409, 8407279)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 11, 786690, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = 0
	goto b
g:
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8980178, 422, 8407279)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 11, 117, i, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto k
h:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8980178, 419, 8407279)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 11, 115, h, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = 0
	goto b
i:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8980178, 416, 8407279)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 11, 116, g, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = 0
	goto b
}
func Fn17083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, h, i, c, j, k, d, l, n, o, e, f, p, q, r, s int32
	var t, u, v, w, x, y, z, A, g, B int32
	b = Fn15906(m, 24, 8974342, 112)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == 0 {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k == 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15908(m, n, 8974342, 51)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if l3 == e {
		goto c
	}
	f = Fn15919(m, l3, 8974342, 54)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f != 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14239(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn14151(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15665(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15908(m, w, 8974342, 91)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15908(m, b, 8974342, 92)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8974342, 118, 8419149)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 13, 524299, g, g)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		return 0
	}
a:
	return 0
e:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return 1
f:
	c = Fn14198(m, 23330696)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if c == 0 {
		goto d
	}
	goto g
h:
	d = Fn14153(m, 3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if d == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn17106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, N, O, P, Q, R, S, T, U, V, W, X, Y, b, j, k int32
	var l, n, o, p, q, r, s, c, Z, t, u, v, w, x, y, z int32
	var A, B, C, d, e, f, D, aa, ab, ac, E, F, ad, G, ae, h int32
	var H, af, I, ag, ah, J, K, L, i, ai int32
	g = 0
	N = m.G0
	m.G0 = N - 32
	O = m.G0
	if O < g {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, _consts[158]))
	Q = *(*int32)(unsafe.Add(a, _consts[159]))
	R = *(*int32)(unsafe.Add(a, _consts[160]))
	S = *(*int32)(unsafe.Add(a, _consts[161]))
	T = *(*int32)(unsafe.Add(a, _consts[162]))
	U = *(*int32)(unsafe.Add(a, _consts[163]))
	V = *(*int32)(unsafe.Add(a, _consts[164]))
	W = *(*int32)(unsafe.Add(a, _consts[165]))
	X = *(*int32)(unsafe.Add(a, _consts[166]))
	Y = *(*int32)(unsafe.Add(a, _consts[167]))
	b = l1
	j = P
	k = Q
	l = R
	n = S
	o = T
	p = U
	q = V
	r = W
	s = X
	c = Y
b:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	switch Z {
	case 0:
		goto g
	default:
		d = c
	case 40:
		goto h
	case 41:
		goto i
	case 42:
		goto j
	case 43:
		goto k
	case 44:
		goto l
	case 45:
		goto m
	case 46:
		goto n
	case 48:
		goto o
	case 49:
		goto p
	case 50:
		goto q
	}
a:
	b = b + 8
	c = d
	goto b
f:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ai = m.G0
	m.G0 = ai + 32
	return i
g:
	e = l1
	f = g
	D = g
e:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	switch aa {
	case 0:
		goto r
	default:
		E = f
	case 2:
		goto s
	case 4:
		goto t
	}
u:
	e = e + 8
	f = E
	goto e
n:
	if c != 0 {
		d = c
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[167])) = C
	d = C
	goto a
m:
	if s != 0 {
		d = c
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[166])) = B
	b = b + 8
	s = B
	goto b
l:
	if r != 0 {
		d = c
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[165])) = A
	b = b + 8
	r = A
	goto b
q:
	if q != 0 {
		d = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[164])) = z
	b = b + 8
	q = z
	goto b
o:
	if p != 0 {
		d = c
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[163])) = y
	b = b + 8
	p = y
	goto b
p:
	if o != 0 {
		d = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[162])) = x
	b = b + 8
	o = x
	goto b
k:
	if n != 0 {
		d = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[161])) = w
	b = b + 8
	n = w
	goto b
j:
	if l != 0 {
		d = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[160])) = v
	b = b + 8
	l = v
	goto b
i:
	if k != 0 {
		d = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[159])) = u
	b = b + 8
	k = u
	goto b
h:
	if j != 0 {
		d = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[158])) = t
	b = b + 8
	j = t
	goto b
r:
	if f == 0 {
		goto v
	}
	F = Fn19886(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = F
	if F != 0 {
		goto w
	}
	H = 0
x:
	Fn19887(m, H)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = I
	i = I
	goto d
t:
	ac = *(*int32)(unsafe.Add(a, uint32(e+4)))
	E = ac
	goto u
s:
	ab = *(*int32)(unsafe.Add(a, uint32(e+4)))
	e = e + 8
	D = ab
	goto e
v:
	i = 0
	goto d
c:
	return 0
y:
	ag = m.T0[f].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	if h != 0 {
		goto z
	}
A:
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	if J != 0 {
		goto B
	}
C:
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	if K != 0 {
		goto D
	}
E:
	L = *(*int32)(unsafe.Add(a, uint32(l3)))
	if L != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 23568000
	i = 1
	goto d
w:
	G = Fn17125(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	if G != 0 {
		goto y
	}
	H = h
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ag
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(J))) = l0
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = G
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = D
	goto G
}
func Fn17159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var o, b, f, p, i, q, g, r, c, j, s, k, d, t, e, u int32
	var h, v, w, x, y, l, z int32
	var A, B, C, D, n, E, F int64
	o = m.G0
	b = o - 112
	m.G0 = b
	f = Fn15176(m, l6)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = Fn15501(m, l7, 9101756, l8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = Fn15497(m, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
	l = 0
c:
	Fn15503(m, i)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = b + 112
		return l
	}
a:
	return 0
b:
	c = b + 32
	j = 0
	if f == j {
		k = j
		goto d
	}
	s = Fn28022(m, f)
	a = m.M
	k = s
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 8445663
	d = b + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8410798
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	A = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = B
	e = b + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(e))) = 8636847
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	C = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	h = b + 12
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	n = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(h))) = n
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	E = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = F
	w = Fn15499(m, g, l0, l1, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15498(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = base.B2i32(0 < w)
	goto c
}
func Fn17230(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, c, d, e, v, f, g, h, w, i, j, k, x, l, n int32
	var y, o, p, z, q, r, A, s, t, B, C int32
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	b = u + l1&255
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(b)
	c = 8
	d = int32(uint32(l1) >> (uint(c) % 32))
	e = int32(uint32(b) >> (uint(c) % 32))
	if d|e == 0 {
	} else {
		v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
		f = v + (e + d&255)
		*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(f)
		g = int32(uint32(l1) >> 16)
		h = int32(uint32(f) >> 8)
		if g|h == 0 {
		} else {
			w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
			i = w + (h + g&255)
			*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(i)
			j = int32(uint32(l1) >> 24)
			k = int32(uint32(i) >> 8)
			if j|k == 0 {
			} else {
				x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
				l = x + (j + k)
				*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(l)
				n = int32(uint32(l) >> 8)
				if n == 0 {
				} else {
					y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
					o = n + y
					*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(o)
					p = int32(uint32(o) >> 8)
					if p == 0 {
					} else {
						z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
						q = p + z
						*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(q)
						r = int32(uint32(q) >> 8)
						if r == 0 {
						} else {
							A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
							s = r + A
							*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(s)
							t = int32(uint32(s) >> 8)
							if t == 0 {
							} else {
								B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
								C = B + t
								*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(C)
							}
						}
					}
				}
			}
		}
	}
	return
}
func Fn17547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, j, k, d, e, l, n, o, p, f, g, q, r, s, h, t int32
	var u, v, w, x, y, z, A, B, c, i, C int32
	b = 0
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < b {
		goto d
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	l = e&253 | l6<<1
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(l)
	if l3 != 0 {
		goto e
	}
	if e&4 == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	f = 2
	if uint32(f) < uint32(p-f) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, l0+32, l0, g)
b:
	if l1 != 0 {
		goto f
	}
g:
	A = Fn17607(m, l0, l5)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = base.B2i32(A != 0)
c:
	i = c
h:
	C = m.G0
	m.G0 = C + 32
	return i
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = Fn17617(m, l0, l3, l4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
	c = b
	goto c
a:
	return 0
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if q != l2 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		c = b
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	z = y | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(z)
	goto g
i:
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8980783, 100, 8474107)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 57, 105, h, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	goto h
}
func Fn17578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, d, as, e, G, H, I, h, i, v, J, K, at, L, au, b int32
	var av, N, w, x, O, j, P, aw, ax, Q, k, R, S, y, z, T int32
	var l, U, ay, V, az, n, W, X, Y, o, Z, aa, ab, A, B, f int32
	var ac, ad, ae, g, af, aA, ag, aB, c, aC, p, C, D, ah, q, ai int32
	var aD, aE, aj, r, ak, al, E, F, am, s, an, aF, ao, aG, t, ap int32
	var aq, u, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP int64
	ar = m.G0
	d = ar - 16
	m.G0 = d
	as = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = as
	if 1073741824 <= uint32(l3) {
		e = l0 + 32
		G = l0 + 384
		H = l0 + 256
		I = l0 + 128
		h = l1
		i = l2
		v = l3
		for {
			J = 1073741824
			K = d + 12
			at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			L = 1
			au = m.G0
			b = au - 16
			m.G0 = b
			av = *(*int32)(unsafe.Add(a, uint32(K)))
			N = av & 7
			if int32(uint32(at)>>(uint(L)%32))&L != 0 {
				w = i
				x = h
				O = J
				j = N
				for {
					if j == 0 {
						aI = *(*int64)(unsafe.Add(a, uint32(e)))
						*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
						Fn17570(m, b+8, I, H, G)
						a = m.M
						aJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
						*(*int64)(unsafe.Add(a, uint32(e))) = aJ
					} else {
					}
					P = e + j
					aw = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
					ax = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
					Q = aw ^ ax
					*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(Q)
					*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(Q)
					k = 1
					R = (j + k) & 7
					S = O - k
					if S != 0 {
						w = w + k
						x = x + k
						O = S
						j = R
						continue
					}
					break
					break
				}
				Y = R
			} else {
				y = i
				z = h
				T = J
				l = N
				for {
					if l == 0 {
						aK = *(*int64)(unsafe.Add(a, uint32(e)))
						*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
						Fn17570(m, b+8, I, H, G)
						a = m.M
						aL = *(*int64)(unsafe.Add(a, uint32(b)+8))
						*(*int64)(unsafe.Add(a, uint32(e))) = aL
					} else {
					}
					U = e + l
					ay = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
					V = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
					*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(V)
					az = V ^ ay
					*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(az)
					n = 1
					W = (l + n) & 7
					X = T - n
					if X != 0 {
						y = y + n
						z = z + n
						T = X
						l = W
						continue
					}
					break
					break
				}
				Y = W
			}
			*(*int32)(unsafe.Add(a, uint32(K))) = Y
			m.G0 = b + 16
			o = 1073741824
			Z = h + o
			aa = i + o
			ab = v - o
			if v < o {
				h = Z
				i = aa
				v = ab
				continue
			}
			break
			break
		}
		A = Z
		B = aa
		f = ab
	} else {
		A = l1
		B = l2
		f = l3
	}
	if f != 0 {
		ac = l0 + 128
		ad = l0 + 256
		ae = l0 + 384
		g = l0 + 32
		af = d + 12
		aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
		ag = 1
		aB = m.G0
		c = aB - 16
		m.G0 = c
		aC = *(*int32)(unsafe.Add(a, uint32(af)))
		p = aC & 7
		if int32(uint32(aA)>>(uint(ag)%32))&ag != 0 {
			if f == 0 {
				u = p
			} else {
				C = B
				D = A
				ah = f
				q = p
				for {
					if q == 0 {
						aM = *(*int64)(unsafe.Add(a, uint32(g)))
						*(*int64)(unsafe.Add(a, uint32(c)+8)) = aM
						Fn17570(m, c+8, ac, ad, ae)
						a = m.M
						aN = *(*int64)(unsafe.Add(a, uint32(c)+8))
						*(*int64)(unsafe.Add(a, uint32(g))) = aN
					} else {
					}
					ai = g + q
					aD = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
					aE = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
					aj = aD ^ aE
					*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aj)
					*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(aj)
					r = 1
					ak = (q + r) & 7
					al = ah - r
					if al != 0 {
						C = C + r
						D = D + r
						ah = al
						q = ak
						continue
					}
					break
					break
				}
				u = ak
			}
		} else {
			if f == 0 {
				u = p
			} else {
				E = B
				F = A
				am = f
				s = p
				for {
					if s == 0 {
						aO = *(*int64)(unsafe.Add(a, uint32(g)))
						*(*int64)(unsafe.Add(a, uint32(c)+8)) = aO
						Fn17570(m, c+8, ac, ad, ae)
						a = m.M
						aP = *(*int64)(unsafe.Add(a, uint32(c)+8))
						*(*int64)(unsafe.Add(a, uint32(g))) = aP
					} else {
					}
					an = g + s
					aF = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
					ao = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
					*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(ao)
					aG = ao ^ aF
					*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aG)
					t = 1
					ap = (s + t) & 7
					aq = am - t
					if aq != 0 {
						E = E + t
						F = F + t
						am = aq
						s = ap
						continue
					}
					break
					break
				}
				u = ap
			}
		}
		*(*int32)(unsafe.Add(a, uint32(af))) = u
		m.G0 = c + 16
	} else {
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aH
	m.G0 = d + 16
	return 1
}
func Fn17633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, h, i, j, d, k, l, e, n, o, p, q, r, f, s, t int32
	var u, v, w, x, y, g, b, z int32
	c = 0
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < c {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	d = j&-2 | l6
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(d)
	if l3 != 0 {
		goto d
	}
e:
	if l1 != 0 {
		goto f
	}
g:
	x = Fn17634(m, l0, l5)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = x
h:
	b = g
b:
	z = m.G0
	m.G0 = z + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if uint32(l4-129) <= 4294967167 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l4
	o = d & 247
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(o)
	if l4 != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 1
	goto e
i:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8981818, 73, 8474347)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 57, 109, e, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = 0
		goto b
	}
a:
	return 0
j:
	base.MemoryCopy(m, l0+53, l3, l4)
	goto k
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p != l2 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		g = c
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto g
l:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8981818, 84, 8474347)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 105, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = 0
	goto b
}
func Fn17673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var c, g, h, i, j, r, b, k, s, t, l, u, v, n, d, e int32
	var o, p, q, f int32
	c = l7
	g = 0
	if 255 < uint32(c) {
		f = g
		goto a
	}
	h = 0
	if l5 != 0 {
		goto e
	}
	i = h
f:
	j = l4 + i + c + 1
	r = base.I32_rem_u_s(j, c)
	b = j - r
	if uint32(l1) < uint32(b) {
		goto g
	}
	k = h
h:
	if k != 0 {
		f = g
		goto a
	}
	if l0 == 0 {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(c)
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(v)
	n = l0 + 2
	if l4 != 0 {
		goto j
	}
k:
	d = l4 + n
	if l5 == 0 {
		e = d
		goto b
	}
	if l6 == 0 {
		e = d
		goto b
	}
	if l6 != 0 {
		goto l
	}
m:
	e = l6 + d
b:
	o = e - l0
	if b == o {
		goto c
	}
	p = b - o
	if p == 0 {
		goto c
	}
	base.MemoryFill(m, e, int32(0), p)
c:
	q = 1
	if l2 == 0 {
		f = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	f = q
a:
	return f
e:
	i = l6
	goto f
g:
	k = l1
	goto h
i:
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = b
		return 1
	}
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	Fn15027(m, 8986865, 132, 8938045)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	l = 0
	Fn15028(m, 57, 786690, l, l)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		return 0
	}
d:
	return 0
j:
	base.MemoryCopy(m, n, l3, l4)
	goto k
l:
	base.MemoryCopy(m, d, l5, l6)
	goto m
}
func Fn18188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, i, c, j, k, l, d, n, o, p, b, q, r, s, t, e int32
	var u, v, w, x, y, z, f, A, B, C, g, D int32
	_, _ = r, w
	if l3 != 0 {
		goto b
	}
	if l4&132 != 0 {
		goto c
	}
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1523, 8861011)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 57, 524550, g, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 0
b:
	Fn15026(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1523, 8861011)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 57, 524550, c, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 0
	}
a:
	return 0
c:
	if l2 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if o&4096 == 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1259, 8855668)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 524550, f, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
d:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 57, 786690, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn17133(m, p, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = 0
	u = Fn16201(m, 11842, l0, 9041718, b, l2, t, e, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn14297(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return base.B2i32(0 < u)
f:
	r = Fn14297(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
}
func Fn18190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, i, c, j, k, l, d, n, o, p, b, q, r, s, t, e int32
	var u, v, w, x, y, z, f, A, B, C, g, D int32
	_, _ = r, w
	if l3 != 0 {
		goto b
	}
	if l4&132 != 0 {
		goto c
	}
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1524, 8860972)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 57, 524550, g, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 0
b:
	Fn15026(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1524, 8860972)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 57, 524550, c, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 0
	}
a:
	return 0
c:
	if l2 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if o&4096 != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1259, 8855668)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 524550, f, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
d:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 57, 786690, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn17133(m, p, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = 0
	u = Fn16201(m, 11842, l0, 9041712, b, l2, t, e, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn14297(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return base.B2i32(0 < u)
f:
	r = Fn14297(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
}
func Fn18414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, i, c, j, k, l, d, n, o, p, b, q, r, s, t, e int32
	var u, v, w, x, y, z, f, A, B, C, g, D int32
	_, _ = r, w
	if l3 != 0 {
		goto b
	}
	if l4&132 != 0 {
		goto c
	}
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1730, 8865201)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 57, 524550, g, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 0
b:
	Fn15026(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1730, 8865201)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 57, 524550, c, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 0
	}
a:
	return 0
c:
	if l2 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if o&4096 == 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1259, 8855668)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 524550, f, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
d:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 57, 786690, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn17133(m, p, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = 0
	u = Fn16201(m, 11842, l0, 9041718, b, l2, t, e, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn14297(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return base.B2i32(0 < u)
f:
	r = Fn14297(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
}
func Fn18416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, i, c, j, k, l, d, n, o, p, b, q, r, s, t, e int32
	var u, v, w, x, y, z, f, A, B, C, g, D int32
	_, _ = r, w
	if l3 != 0 {
		goto b
	}
	if l4&132 != 0 {
		goto c
	}
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1732, 8865179)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 57, 524550, g, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 0
b:
	Fn15026(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1732, 8865179)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 57, 524550, c, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 0
	}
a:
	return 0
c:
	if l2 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if o&4096 != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1259, 8855668)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 524550, f, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
d:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 57, 786690, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn17133(m, p, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = 0
	u = Fn16201(m, 11842, l0, 9041712, b, l2, t, e, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn14297(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return base.B2i32(0 < u)
f:
	r = Fn14297(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
}
func Fn18426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, i, c, j, k, l, d, n, o, p, b, q, r, s, t, e int32
	var u, v, w, x, y, z, f, A, B, C, g, D int32
	_, _ = r, w
	if l3 != 0 {
		goto b
	}
	if l4&132 != 0 {
		goto c
	}
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1754, 8865285)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 57, 524550, g, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 0
b:
	Fn15026(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1754, 8865285)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 57, 524550, c, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 0
	}
a:
	return 0
c:
	if l2 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if o&4096 == 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1259, 8855668)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 524550, f, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
d:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 57, 786690, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn17133(m, p, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = 0
	u = Fn16201(m, 11842, l0, 9041718, b, l2, t, e, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn14297(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return base.B2i32(0 < u)
f:
	r = Fn14297(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
}
func Fn18428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, i, c, j, k, l, d, n, o, p, b, q, r, s, t, e int32
	var u, v, w, x, y, z, f, A, B, C, g, D int32
	_, _ = r, w
	if l3 != 0 {
		goto b
	}
	if l4&132 != 0 {
		goto c
	}
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1756, 8865331)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 57, 524550, g, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 0
b:
	Fn15026(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1756, 8865331)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 57, 524550, c, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 0
	}
a:
	return 0
c:
	if l2 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if o&4096 != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1259, 8855668)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 524550, f, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
d:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 57, 786690, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn17133(m, p, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = 0
	u = Fn16201(m, 11842, l0, 9041712, b, l2, t, e, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn14297(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return base.B2i32(0 < u)
f:
	r = Fn14297(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
}
func Fn18654(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, p, q, r, s, t, e, f, d, g, u int32
	var v, h, w, i, x, y, z, A, B, C, D, E int32
	var F, c int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn15906(m, 48, 8990090, 108)
	a = m.M
	k = m.ExcPending
	if k != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = Fn17145(m, l, n, b+12, b+16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = Fn17145(m, q, r, b+4, b+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	e = 32
	f = b + e
	d = l0 + e
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g != 0 {
		goto e
	}
	h = 0
f:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	i = 1
g:
	if i != 0 {
		F = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
		x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
		return b
	}
b:
	Fn17138(m, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15908(m, z, 8990090, 131)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15910(m, B, C, 8990090, 133)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn15908(m, b, 8990090, 143)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
e:
	u = Fn15087(m, g)
	a = m.M
	if u != 0 {
		v = *(*int32)(unsafe.Add(a, uint32(d)+4))
		h = v
		goto f
	}
	i = 0
	goto g
}
func Fn18663(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, p, q, r, s, t, e, f, d, g, u int32
	var v, h, w, i, x, y, z, A, B, C, D, E int32
	var F, c int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn15906(m, 48, 8985924, 146)
	a = m.M
	k = m.ExcPending
	if k != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = Fn17145(m, l, n, b+20, b+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = Fn17145(m, q, r, b+12, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	e = 4
	f = b + e
	d = l0 + e
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g != 0 {
		goto e
	}
	h = 0
f:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	i = 1
g:
	if i != 0 {
		F = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
		x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
		return b
	}
b:
	Fn17138(m, b+4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15908(m, z, 8985924, 156)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15910(m, B, C, 8985924, 157)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn15908(m, b, 8985924, 167)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
e:
	u = Fn15087(m, g)
	a = m.M
	if u != 0 {
		v = *(*int32)(unsafe.Add(a, uint32(d)+4))
		h = v
		goto f
	}
	i = 0
	goto g
}
func Fn18805(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, x, d, p, q, e, f, g, j, y, z, k, c, r, s, l int32
	var A, t, h, n, B, o, C, u, v, D, w, E, F, G, b int32
	i = 0
	x = m.G0
	d = x - 16
	m.G0 = d
	if l0 == i {
		goto d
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
	e = l1
	f = 0
	g = q
	j = i
e:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if y != 111 {
		k = f
		c = j
		goto c
	}
	z = Fn28015(m, 8660792, g+1)
	a = m.M
	if z != 0 {
		goto f
	}
	if f != 0 {
		goto g
	}
	k = e
	c = e
c:
	r = e + 20
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != 0 {
		e = r
		f = k
		g = s
		j = c
		goto e
	}
	if c == 0 {
		b = 1
		goto a
	}
	l = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A != 4 {
		b = l
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t == 0 {
		b = l
		goto a
	}
	h = 9102942
	n = t
h:
	B = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	o = Fn15868(m, B)
	a = m.M
	C = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	u = Fn15868(m, C)
	a = m.M
	if o != u {
		w = u
		goto i
	}
	v = 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if D != 0 {
		h = h + v
		n = n + v
		goto h
	}
	w = o
i:
	if o-w != 0 {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	b = 1
a:
	m.G0 = d + 16
	return b
d:
	b = i
	goto a
g:
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	Fn15027(m, 8966940, 108, 8611828)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	Fn15028(m, 57, 252, 8909657, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	b = 0
	goto a
f:
	k = f
	c = j
	goto c
b:
	return 0
}
func Fn18856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, o, c, d, p, h, q, i, j, k, r, s, l, t, u, n int32
	var v, w, g, x, y, z, A, e, B, f int32
	b = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	if l1&7 == b {
		f = b
		goto d
	}
	if l0 == 0 {
		f = b
		goto d
	}
	d = Fn15956(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		f = b
		goto d
	}
	if l1&132 != 0 {
		goto f
	}
	if l1&3 == 0 {
		goto b
	}
g:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	j = c + 8
	k = c + 12
	if j != 0 {
		goto h
	}
i:
	if k != 0 {
		goto j
	}
k:
	if l1&1 == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l == 0 {
		goto e
	}
	t = Fn15970(m, d, 0, 8426841, l)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto l
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == 0 {
		goto b
	}
	v = Fn15970(m, d, 0, 8991905, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
l:
	e = b
c:
	Fn15957(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = e
d:
	m.G0 = c + 16
	return f
a:
	return 0
b:
	g = Fn15966(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g == 0 {
		e = b
		goto c
	}
	y = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, g, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn16015(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = y
	goto c
f:
	h = Fn15768(m, l0+8, d, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l1&3 != 0 {
		goto m
	}
	if h == 0 {
		e = b
		goto c
	}
	goto b
m:
	if h == 0 {
		e = b
		goto c
	}
	goto g
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	goto i
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	goto k
}
func Fn18883(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, i, d, j, e, k, l, n, f, g, o, h, p, q, r, s int32
	var t, u, v, w, c int32
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	switch i - 2 {
	case 0:
		goto f
	default:
		e = b
	case 2:
		d = 23372144
		goto c
	case 4:
		goto g
	}
h:
	if e != 0 {
		goto i
	}
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = n & 24576
	if f == 0 {
		g = 23372112
		goto d
	}
	if f != 16384 {
		goto k
	}
	g = 23372128
d:
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = o
l:
	if h != 0 {
		goto m
	}
n:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if r&2 != 0 {
		goto o
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = Fn15967(m, l1, l2, 8767751, int32(uint32(u)>>12)&1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = v
a:
	return c
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = j
	goto h
g:
	d = 23372160
	goto c
f:
	d = 23372152
	goto c
i:
	k = Fn15968(m, l1, l2, 8494429, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		c = b
		goto a
	}
	goto j
b:
	return 0
k:
	if f != 8192 {
		h = 0
		goto l
	}
	g = 23372120
	goto d
m:
	p = Fn15968(m, l1, l2, 8724544, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		c = b
		goto a
	}
	goto n
o:
	s = Fn15967(m, l1, l2, 8970321, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		c = b
		goto a
	}
	goto e
	goto e
}
func Fn18939(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, t, d, k, e, f, l, g, u, h, n, o, p, i, q, r int32
	var v, w, x, s, j, y, z, A, B, C, D, E, c int32
	b = 0
	t = m.G0
	d = t - 16
	m.G0 = d
	if l0 == b {
		goto e
	}
	if l1 == 0 {
		i = b
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		i = b
		goto c
	}
	e = l1
	f = k
	l = b
	g = b
f:
	u = Fn28015(m, 8426841, f)
	a = m.M
	if u != 0 {
		goto g
	}
	if g != 0 {
		goto h
	}
	h = e
	n = e
i:
	o = e + 20
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != 0 {
		e = o
		f = p
		l = h
		g = n
		goto f
	}
	i = h
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != 0 {
		goto j
	}
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s != 0 {
		goto l
	}
d:
	c = 1
b:
	m.G0 = d + 16
	return c
e:
	c = 0
	goto b
h:
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8965821, 181, 8615273)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	Fn15028(m, 57, 252, 8909657, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = 0
	goto b
g:
	h = l
	n = g
	goto i
j:
	r = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = Fn15969(m, r, i, 8426841, q, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		c = r
		goto b
	}
	goto k
a:
	return 0
l:
	j = 0
	y = Fn15175(m, s)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn15968(m, j, j, 8608060, y)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		c = j
		goto b
	}
	goto d
	goto d
}
func Fn19023(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, q, d, i, e, g, j, h, r, b, k, l, n, o, s, t int32
	var u, v, p, w, x, y, z, c int32
	f = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	if l0 == f {
		goto d
	}
	if l1 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i == 0 {
		goto c
	}
	e = l1
	g = i
	j = f
	h = f
e:
	r = Fn28015(m, 8549627, g)
	a = m.M
	if r != 0 {
		goto f
	}
	if h != 0 {
		goto g
	}
	b = e
	k = e
h:
	l = e + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		e = l
		g = n
		j = b
		h = k
		goto e
	}
	if b == 0 {
		goto c
	}
	o = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s != 4 {
		c = o
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15908(m, t, 8977280, 640)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = Fn15919(m, v, 8977280, 641)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	if p == 0 {
		c = o
		goto b
	}
c:
	c = 1
b:
	m.G0 = d + 16
	return c
d:
	c = 0
	goto b
g:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8965876, 305, 8614735)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	Fn15028(m, 57, 252, 8909657, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = 0
	goto b
f:
	b = j
	k = h
	goto h
a:
	return 0
}
func Fn19164(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, q, r, s, b, t, u, v, w, x, g, h, c, i, y, z int32
	var j, A, k, B, C, D, E, F, G, H, I, J, d, e, K, l int32
	var n, o, p, L int32
	f = 0
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < f {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn19165(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	o = f
d:
	p = o
e:
	L = m.G0
	m.G0 = L + 32
	return p
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = Fn15098(m, u, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15083(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn17138(m, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15911(m, b+32, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn15911(m, b+704, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15908(m, b, 8975547, 155)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = 0
	goto e
h:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	if d != 0 {
		goto i
	}
j:
	if e != 0 {
		goto k
	}
l:
	o = b
	goto d
f:
	g = 8
	h = b + g
	c = l0 + g
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != 0 {
		goto m
	}
	j = 0
n:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	k = 1
o:
	if k != 0 {
		goto h
	}
	goto g
m:
	y = Fn15087(m, i)
	a = m.M
	if y != 0 {
		z = *(*int32)(unsafe.Add(a, uint32(c)+4))
		j = z
		goto n
	}
	k = 0
	goto o
i:
	l = 32
	base.MemoryCopy(m, b+l, l0+l, d)
	goto j
k:
	n = 704
	base.MemoryCopy(m, b+n, l0+n, e)
	goto l
}
func Fn19254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var i, b, j, h, e, c, f, k, l, n, g, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var d int32
	i = l1
	b = 0
	j = m.G0
	h = 16
	e = j - h
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(i)
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = l0 + h
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = Fn15557(m, c, f, k, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		d = b
		goto b
	}
	g = l0 + 80
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = Fn15558(m, c, g, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		d = b
		goto b
	}
	r = Fn15558(m, c, e+15, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		d = b
		goto b
	}
	if l2 == 0 {
		goto c
	}
	if l3 == 0 {
		goto c
	}
	t = Fn15558(m, c, l2, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		d = b
		goto b
	}
c:
	if l4 == 0 {
		goto d
	}
	if l5 == 0 {
		goto d
	}
	v = Fn15558(m, c, l4, l5)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		d = b
		goto b
	}
d:
	if l6 == 0 {
		goto e
	}
	if l7 == 0 {
		goto e
	}
	x = Fn15558(m, c, l6, l7)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		d = b
		goto b
	}
e:
	z = Fn15559(m, c, f, 0, 64)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		d = b
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = Fn15557(m, c, f, B, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		d = b
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = Fn15558(m, c, g, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		d = b
		goto b
	}
	H = Fn15559(m, c, g, 0, 64)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = base.B2i32(H != 0)
b:
	m.G0 = e + 16
	return d
a:
	return 0
}
func Fn19512(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, p, b, i, c, g, j, h, q, d, k, l, n, r, s, t int32
	var o, u, v, w, x, y, e int32
	f = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	if l0 == f {
		goto d
	}
	if l1 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i == 0 {
		goto b
	}
	c = l1
	g = i
	j = f
	h = f
e:
	q = Fn28015(m, 8804236, g)
	a = m.M
	if q != 0 {
		goto f
	}
	if h != 0 {
		goto g
	}
	d = c
	k = c
h:
	l = c + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		c = l
		g = n
		j = d
		h = k
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r != 32768 {
		goto b
	}
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	Fn15908(m, s, 8984821, 1968)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+156)) = 0
	o = 0
	u = Fn15993(m, d, l0+156, o, l0+160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		e = o
		goto c
	}
b:
	e = 1
c:
	m.G0 = b + 16
	return e
d:
	e = 0
	goto c
g:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8967513, 633, 8612258)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn15028(m, 57, 252, 8909657, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = 0
	goto c
f:
	d = j
	k = h
	goto h
a:
	return 0
}
func Fn19608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, b, f, d, g, i, e, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, c int32
	h = m.G0
	b = h - 32
	m.G0 = b
	if l4 == 0 {
		goto e
	}
	f = 0
	if 255 < uint32(l3) {
		c = f
		goto c
	}
	d = l1 + l3 + 2
	if uint32(d) < uint32(l1) {
		c = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = d
	if 1025 <= uint32(d) {
		goto f
	}
	e = l5
g:
	j = Fn15941(m, b+4, e, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	l = Fn15949(m, b+4, 0, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	o = Fn15949(m, b+4, base.I64_extend_i32_u(l3), 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = Fn15951(m, b+4, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = Fn15951(m, b+4, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	u = Fn15947(m, b+4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	c = e
c:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l6))) = l1
	c = l0
	goto c
f:
	g = Fn15906(m, d, 8989182, 267)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if g == 0 {
		c = f
		goto c
	}
	e = g
	goto g
a:
	return 0
b:
	if l5 != e {
		goto h
	}
d:
	Fn15955(m, b+4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = f
	goto c
h:
	Fn15908(m, e, 8989182, 278)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn19911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, s, h, c, d, i, t, u, j, v, w, e, k, l, f int32
	var n, o, g, x, y, p, z, A, B, q, C, D, E int32
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	h = int32(*(*int8)(unsafe.Add(a, uint32(l0)+80)))
	if 0 <= h {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	q = 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn19831(m, l2, l1, l3, B, l0+32, int32(uint32(h)>>(uint(q)%32))&q, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = E
	m.G0 = b + 16
	return 1
c:
	if 268435456 <= uint32(l3) {
		goto d
	}
	n = l1
	o = l2
	g = l3
e:
	if g == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	p = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn19831(m, o, n, g<<3, x, l0+32, int32(uint32(y)>>(uint(p)%32))&p, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
d:
	c = l1
	d = l2
	i = l3
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	j = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn19831(m, d, c, -2147483648, t, l0+32, int32(uint32(u)>>(uint(j)%32))&j, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 268435456
	k = d + e
	l = c + e
	f = i - e
	if 268435455 < uint32(f) {
		c = l
		d = k
		i = f
		goto f
	}
	n = l
	o = k
	g = f
	goto e
a:
	return 0
}
func Fn19927(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, f, g, e, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y int32
	_, _ = t, v
	if l1 != 0 {
		goto c
	}
d:
	return
c:
	b = l2 * 20
e:
	c = l1 + b
	d = int32(*(*int8)(unsafe.Add(a, uint32(c-19))))
	if d <= -7 {
		goto f
	}
g:
	e = b - 20
	if e != 0 {
		b = e
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(h) <= uint32(l1) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(i) <= uint32(l1) {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l1) < uint32(k) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l1
	return
f:
	f = *(*int32)(unsafe.Add(a, uint32(c-4)))
	Fn20131(m, l0, d, f)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto g
	}
a:
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if n != 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, _consts[168]))
	if p != 0 {
		goto j
	}
k:
	x = *(*int32)(unsafe.Add(a, _consts[169]))
	m.T0[x].(func(*base.Module, int32))(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	return
i:
	Fn19923(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
j:
	q = *(*int32)(unsafe.Add(a, _consts[170]))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 25704416
	u = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, _consts[171])) = u - r
	v = 25704452
	w = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int32)(unsafe.Add(a, _consts[172])) = w - 1
	goto k
}
func Fn19958(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x int32
	var c, y, z int64
	d = m.G0
	b = d - 352
	m.G0 = b
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if e&128 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, _consts[173]))
	h = m.T0[g].(func(*base.Module, int32, int32) int32)(m, f, b - -64)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h != 0 {
		goto d
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if uint64(c) <= 1 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	Fn19918(m, 28, 8574759, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	m.G0 = b + 352
	return
b:
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	Fn19918(m, 28, 8568388, b+48)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = *(*int32)(unsafe.Add(a, _consts[174]))
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, r, b+208)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		goto g
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	Fn19918(m, 28, 8573179, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
e:
	if base.I32_wrap_i64(c) == 1 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	Fn19918(m, 28, 8573207, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
g:
	y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int64)(unsafe.Add(a, uint32(v)+8))
	if y == z {
		goto a
	}
	goto c
	goto c
}
func Fn20018(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, c, l, b, i, n, o, p, q, r, s, d, t, u, j int32
	var e, k, v, w, x, y, f int32
	g = 0
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if h == g {
		f = g
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	if h == 2 {
		goto f
	}
g:
	Fn20034(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = 0
d:
	return f
f:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if i != 0 {
		e = i
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n + 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if o != 2 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if p == 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if q != 1 {
		goto c
	}
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(r)
e:
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(k)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v - k
	w = *(*int32)(unsafe.Add(a, uint32(c)+64))
	Fn20033(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	goto g
b:
	if l1 != 0 {
		goto e
	}
	if e != 0 {
		f = e
		goto d
	}
	goto e
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	d = Fn20030(m, b, s, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	switch d&255 - 10 {
	case 0, 3:
	default:
		e = d
		goto b
	}
	u = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if d != 0 {
		goto h
	}
	j = 14061
i:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = j
	e = d
	goto b
a:
	return 0
h:
	j = 14060
	goto i
}
func Fn20198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var s, t, h, d, c, i, u, v, l, n, o, w, e, x, y, b int32
	var z, p, A, q, j, r, f, B int32
	var k, C, g int64
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < 0 {
		goto h
	}
	h = l1
	d = l2
	k = l3
i:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
j:
	i = 0
	u = base.B2i32(c < i)
	if c < i {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[175]))
	if v <= c {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, _consts[176]))
	if l == 0 {
		goto k
	}
	n = l + c*20
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 0 <= o {
		e = o
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if w != 1 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = 8
	g = -1
c:
	if g < 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, _consts[177]))
	b = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, c, h, d&131071)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, _consts[50]))
	if base.B2i32(b < 0)&base.B2i32(p == 27) != 0 {
		goto j
	}
	if b < 0 {
		q = b
		j = p
		goto e
	}
	if d <= b {
		goto f
	}
	if b == 0 {
		goto f
	}
	h = h + b
	d = d - b
	k = k + base.I64_extend_i32_u(b)
	goto i
h:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = m.G0
	m.G0 = B + 32
	return f
n:
	f = 778
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	f = 13
	goto b
o:
	if j != 51 {
		goto n
	}
	r = l0 + 20
	goto g
f:
	if b < d {
		r = l0 + 20
		goto g
	}
	f = 0
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	if q < d {
		goto o
	}
	f = 0
	goto b
l:
	A = *(*int32)(unsafe.Add(a, _consts[50]))
	q = -1
	j = A
	goto e
a:
	x = Fn12009(m, e)
	a = m.M
	if x != 0 {
		goto p
	}
	C = Fn27777(m, e, k, i)
	a = m.M
	g = C
	goto c
d:
	if u == 0 {
		e = c
		goto a
	}
	g = -1
	goto c
k:
	e = c
	goto a
p:
	*(*int32)(unsafe.Add(a, _consts[50])) = 70
	g = -1
	goto c
m:
	return 0
}
func Fn20291(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, h, p, c, i, e, j, k, q, l, r, f, n, o, s int32
	var t, u, v, w, x, g, y, z, A int32
	var B, C, D int64
	d = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d < h {
		goto a
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(g)+104)) = D
	Fn20293(m, g, b+228, -1, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	return A
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	c = d
	i = h
	e = p
	j = d
d:
	k = *(*int32)(unsafe.Add(a, uint32(c+e)))
	if k != 0 {
		goto e
	}
	f = i
	n = e
f:
	o = j + 1
	if o < f {
		c = c + 4
		i = f
		e = n
		j = o
		goto d
	}
	goto b
e:
	Fn20292(m, b, k)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+96))
		*(*int32)(unsafe.Add(a, uint32(l+c))) = 0
		r = *(*int32)(unsafe.Add(a, uint32(b)+24))
		f = r
		n = l
		goto f
	}
c:
	return 0
}
func Fn20344(m *base.Module, l0 int32) int64 {
	a := m.M
	var j, v, k, w, c, b, l, x, n, y, z, A, e, o, f, p int32
	var B, q int32
	var g, r, C, d, D, E, F, h, s, t, G, u, i int64
	j = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if v != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if w == 0 {
		goto c
	}
	g = int64(*(*uint16)(unsafe.Add(a, uint32(k)+24)))
	c = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	if c <= 0 {
		i = g
		goto a
	}
	if 4 <= uint32(c) {
		goto d
	}
	s = g
	o = j
e:
	f = o<<2 + l0 + 120
	t = s
	p = c & 3
f:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	G = int64(*(*uint16)(unsafe.Add(a, uint32(B)+24)))
	u = (G + 1) * t
	q = p - 1
	if q != 0 {
		f = f + 4
		t = u
		p = q
		goto f
	}
	i = u
a:
	return i
b:
	return 0
c:
	return -1
d:
	b = l0 + 132
	r = g
	l = j
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	C = int64(*(*uint16)(unsafe.Add(a, uint32(x)+24)))
	d = 1
	n = 4
	y = *(*int32)(unsafe.Add(a, uint32(b-n)))
	D = int64(*(*uint16)(unsafe.Add(a, uint32(y)+24)))
	z = *(*int32)(unsafe.Add(a, uint32(b-8)))
	E = int64(*(*uint16)(unsafe.Add(a, uint32(z)+24)))
	A = *(*int32)(unsafe.Add(a, uint32(b-12)))
	F = int64(*(*uint16)(unsafe.Add(a, uint32(A)+24)))
	h = (C + d) * ((D + d) * ((E + d) * ((F + d) * r)))
	e = l + n
	if c&124 != e {
		b = b + 16
		r = h
		l = e
		goto g
	}
	if c&3 == 0 {
		i = h
		goto a
	}
	s = h
	o = e
	goto e
}
func Fn20390(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, f, d, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y int32
	_, _ = t, v
	if l1 != 0 {
		goto d
	}
e:
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < e {
		goto f
	}
g:
	if l0 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(h) <= uint32(l1) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(i) <= uint32(l1) {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l1) < uint32(k) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l1
	return
f:
	b = l1 + 12
	c = 0
i:
	Fn20389(m, l0, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = c + 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < g {
		b = b + 24
		c = d
		goto i
	}
	goto g
a:
	return
b:
	p = *(*int32)(unsafe.Add(a, _consts[168]))
	if p != 0 {
		goto j
	}
k:
	x = *(*int32)(unsafe.Add(a, _consts[169]))
	m.T0[x].(func(*base.Module, int32))(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if n == 0 {
		goto b
	}
	Fn19923(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	return
j:
	q = *(*int32)(unsafe.Add(a, _consts[170]))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 25704416
	u = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, _consts[171])) = u - r
	v = 25704452
	w = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int32)(unsafe.Add(a, _consts[172])) = w - 1
	goto k
}
func Fn20454(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, c, f, g, h, i, j, k, l, n, b, d, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B int32
	_, _, _ = p, v, x
	e = m.G0
	c = e - 32
	m.G0 = c
	switch l2 + 4 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	case 3:
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	l = Fn19948(m, 9064470, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = l
b:
	if l0 == 0 {
		goto c
	}
	if b != 0 {
		goto g
	}
	Fn20064(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	return
d:
	j = Fn19948(m, 8630267, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = j
	goto b
f:
	h = Fn19948(m, 9070346, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = h
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	f = Fn19948(m, 9064445, c+16)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		b = f
		goto b
	}
a:
	return
g:
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = Fn19988(m, o, b, -1, d, -1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[168]))
	if r != 0 {
		goto h
	}
i:
	z = *(*int32)(unsafe.Add(a, _consts[169]))
	m.T0[z].(func(*base.Module, int32))(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
h:
	s = *(*int32)(unsafe.Add(a, _consts[170]))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 25704416
	w = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, _consts[171])) = w - t
	x = 25704452
	y = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int32)(unsafe.Add(a, _consts[172])) = y - 1
	goto i
}
func Fn20557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, f, g, h, k, l, n, i, o, d, j, p, q, r, s int32
	var e, t, u, v, w int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+8)))
	if c == 0 {
		goto a
	}
	if b == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f < c {
		d = f
		goto b
	}
	g = b + 8
	h = *(*int32)(unsafe.Add(a, uint32(g+c<<4-16)))
	if h != 0 {
		goto d
	}
	i = c
e:
	*(*int32)(unsafe.Add(a, uint32(i<<4+g-16))) = l3
	return
f:
	t = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+8)) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = Fn20509(m, u, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = v
	return
b:
	j = d + 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+8)) = uint16(j)
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p <= d {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	e = b + d<<4
	*(*int32)(unsafe.Add(a, uint32(e+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(e+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = l3
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b
	return
a:
	if b == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	d = o
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn19924(m, k, h)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+8)))
		i = n
		goto e
	}
c:
	return
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = Fn20575(m, q, b, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = r
	return
}
func Fn20784(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, p, q, c int64
	var f, r, d, l, s, t, u, b, n, g, v, w, o, e, x, y int32
	var z, A, h, i, B int32
	var j float64
	_, _ = t, A
	k = 0
	f = 0
	r = m.G0
	d = r - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	if l1 == f {
		h = f
		i = f
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l)+84)))
	t = Fn20154(m, l, l1, s, 67, d+12)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b == 0 {
		goto d
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if g&36 != 0 {
		goto e
	}
	if g&8 != 0 {
		goto f
	}
	if g&18 == 0 {
		c = k
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v == 0 {
		c = k
		goto a
	}
	w = m.G0
	o = 16
	e = w - o
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	A = Fn20109(m, x, e+8, y, z)
	a = m.M
	q = *(*int64)(unsafe.Add(a, uint32(e)+8))
	m.G0 = e + o
	c = q
a:
	h = b
	i = base.B2i32(0 < base.I32_wrap_i64(c))
b:
	Fn20047(m, h)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		m.G0 = d + 16
		return i
	}
c:
	return 0
d:
	n = 0
	h = n
	i = n
	goto b
e:
	p = *(*int64)(unsafe.Add(a, uint32(b)))
	c = p
	goto a
f:
	j = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_lt(j, float64(-9.223372036854775e+18)) != 0 {
		goto g
	}
	if base.F64_gt(j, float64(9.223372036854775e+18)) != 0 {
		goto h
	}
	c = base.I64_trunc_sat_f64_s(j)
	goto a
g:
	c = int64(-9223372036854775807 - 1)
	goto a
h:
	c = 9223372036854775807
	goto a
}
func Fn20799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, d, F, q, f, r, g, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, s, X, h, Y, Z, i, aa int32
	var t, ab, ac, u, ad, ae, j, v, w, af, ag, ah, x, c, ai, e int32
	var aj, y, k, z, l, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, A, aA, n, aB, aC, o, aD, B, aE, aF, aG int32
	var p, aH, aI, C int32
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if D&32 != 0 {
		goto a
	}
	b = l2
b:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	d = E
o:
	switch d - 139 {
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
		goto f
	case 39:
		goto t
	default:
	}
	if d == 36 {
		goto u
	}
d:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(b)+5)))
	if V&1056 != 0 {
		goto v
	}
	if d == 176 {
		goto w
	}
x:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	h = X
g:
	i = base.I32_extend8_s(h)
h:
	if i != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = Fn20152(m, aa, l3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto i
	}
	if t != 0 {
		goto y
	}
z:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < u {
		goto A
	}
B:
	c = l1
c:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	e = ai
C:
	switch e - 139 {
	case 0:
		goto D
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto e
	case 29:
		goto E
	case 31:
		goto F
	case 33:
		goto G
	case 38:
		goto j
	case 39:
		goto H
	default:
	}
	if e == 36 {
		goto I
	}
e:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c)+5)))
	if ay&1056 != 0 {
		goto J
	}
	if e == 176 {
		goto K
	}
L:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	n = aA
k:
	o = base.I32_extend8_s(n)
l:
	if o <= 65 {
		goto M
	}
N:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = aD + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = Fn20304(m, aF, aG, base.I64_extend_i32_u(B<<3))
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	if p == 0 {
		goto O
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = p + aI<<3
	*(*int32)(unsafe.Add(a, uint32(C-4))) = l2
	*(*int32)(unsafe.Add(a, uint32(C-8))) = l1
a:
	return
u:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Z = Fn20481(m, Y, 0)
	a = m.M
	i = base.I32_extend8_s(Z)
	goto h
f:
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = *(*int32)(unsafe.Add(a, uint32(T+8)))
	b = U
	goto b
s:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if S != 88 {
		goto d
	}
	goto f
t:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(N)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+20))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<4+8)))
	b = R
	goto b
p:
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(J)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K+8)))
	b = L
	goto b
m:
	r = 68
	g = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	if g < 0 {
		h = r
		goto g
	}
	G = int32(*(*int16)(unsafe.Add(a, uint32(f)+34)))
	if G <= g {
		h = r
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+g*12)+5)))
	i = base.I32_extend8_s(I)
	goto h
r:
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if q == 0 {
		goto d
	}
	f = q
	goto m
q:
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	f = F
	goto m
v:
	W = *(*int32)(unsafe.Add(a, uint32(b+12)))
	b = W
	goto b
w:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if s != 176 {
		d = s
		goto o
	}
	goto x
i:
	return
y:
	ac = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ac != 14070 {
		goto a
	}
	goto z
A:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = ae
	v = u
P:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	af = *(*int32)(unsafe.Add(a, uint32(w)+28))
	if ad == af {
		goto Q
	}
R:
	x = v - 1
	if x != 0 {
		j = j + 8
		v = x
		goto P
	}
	goto B
Q:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(w)+32)))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	if ag == ah {
		goto a
	}
	goto R
I:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = Fn20481(m, aB, 0)
	a = m.M
	o = base.I32_extend8_s(aC)
	goto l
j:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	c = ax
	goto c
G:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if av != 88 {
		goto e
	}
	goto j
H:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	at = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	au = *(*int32)(unsafe.Add(a, uint32(as+at<<4+8)))
	c = au
	goto c
D:
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	c = ap
	goto c
n:
	z = 68
	l = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if l < 0 {
		n = z
		goto k
	}
	ak = int32(*(*int16)(unsafe.Add(a, uint32(k)+34)))
	if ak <= l {
		n = z
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+4))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+l*12)+5)))
	o = base.I32_extend8_s(am)
	goto l
F:
	y = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if y == 0 {
		goto e
	}
	k = y
	goto n
E:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	k = aj
	goto n
J:
	az = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c = az
	goto c
K:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if A != 176 {
		e = A
		goto C
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	return
}
func Fn20884(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, o, p, b, j, e, q int64
	var c, f, r, s, k, d, t, u, v, w, l, x, y, z, g, A int32
	var B, n, C, D int32
	var h float64
	_, _ = w, y
	i = 0
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if f&36 != 0 {
		goto c
	}
	if f&8 != 0 {
		goto d
	}
	if f&18 == 0 {
		b = i
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r == 0 {
		b = i
		goto a
	}
	s = m.G0
	k = 16
	d = s - k
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	w = Fn20109(m, t, d+8, u, v)
	a = m.M
	p = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + k
	b = p
a:
	j = 1
	if b <= j {
		goto e
	}
	e = b
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(l)+20))
	q = int64(*(*int32)(unsafe.Add(a, uint32(x)+120)))
	if q < e {
		goto g
	}
	g = Fn19930(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if g == 0 {
		goto h
	}
	n = base.I32_wrap_i64(e)
	Fn19950(m, n, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	Fn20062(m, l0, g, n, 0, 14052)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	return
c:
	o = *(*int64)(unsafe.Add(a, uint32(c)))
	b = o
	goto a
d:
	h = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(h, float64(-9.223372036854775e+18)) != 0 {
		goto i
	}
	if base.F64_gt(h, float64(9.223372036854775e+18)) != 0 {
		goto j
	}
	b = base.I64_trunc_sat_f64_s(h)
	goto a
i:
	b = int64(-9223372036854775807 - 1)
	goto a
j:
	b = 9223372036854775807
	goto a
e:
	e = j
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	y = Fn19988(m, l, 8766842, -1, 1, 0)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return
	}
b:
	return
h:
	Fn20064(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	return
}
func Fn20976(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, n, o, f, p, g, q, r, h, i, c, s, j, t int32
	var u, v, d, w, x, y, z, A, B, C, D, E, F, e int32
	_, _, _ = u, A, C
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l)+104))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = n + o*20
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if p != 67 {
		goto c
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+32))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if g&8 != 0 {
		goto d
	}
	h = 8418633
e:
	if g&4 != 0 {
		goto f
	}
	i = h
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = Fn19948(m, 8566851, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = Fn19988(m, t, c, -1, j, -1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = 0
	if c == d {
		e = d
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[168]))
	if w != 0 {
		goto h
	}
i:
	E = *(*int32)(unsafe.Add(a, _consts[169]))
	m.T0[E].(func(*base.Module, int32))(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = d
b:
	m.G0 = b + 16
	return e
c:
	e = 1
	goto b
d:
	h = 8674160
	goto e
f:
	i = 8458777
	goto g
a:
	return 0
h:
	x = *(*int32)(unsafe.Add(a, _consts[170]))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 25704416
	B = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, _consts[171])) = B - y
	C = 25704452
	D = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int32)(unsafe.Add(a, _consts[172])) = D - 1
	goto i
}
func Fn21023(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, o, p, h, i, j, k, d, q, f, b, r, s, t, g int32
	var l, n, u, v, w, x int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(l1) <= uint32(e) {
		goto b
	}
c:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if uint32(e-l1) < uint32(c) {
		goto d
	}
	h = 1
	i = int32(uint32(c) >> (uint(h) % 32))
	j = i
	k = i - h
e:
	d = j
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	f = q + d<<2
a:
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if b != 0 {
		goto g
	}
	if d != k {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1 - 1
	goto c
d:
	o = base.I32_rem_u_s(l1, c)
	p = base.I32_rem_u_s(e, c)
	j = o
	k = p
	goto e
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if !(uint32(l1) <= uint32(r)) {
		f = b + 16
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = t - 1
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g != 0 {
		goto i
	}
j:
	Fn21021(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto k
	}
	goto a
i:
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = *(*int32)(unsafe.Add(a, uint32(n)+44))
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = u - 1
	goto j
k:
	return
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = base.I32_rem_u_s(d+1, w)
	d = x
	goto f
}
func Fn21025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, d, f, o, p, g, q, h, r, s, i, t, u, e, b, v int32
	var j, k, w, c int32
	var l int64
	n = m.G0
	d = n - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = Fn20165(m, f, l1, -1, 1, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
d:
	s = Fn28022(m, l1)
	a = m.M
	i = 7
	t = Fn19928(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		c = i
		goto b
	}
	e = s + 1
	l = base.I64_extend_i32_u(e) + 24
	b = Fn19930(m, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b == 0 {
		c = i
		goto b
	}
	j = base.I32_wrap_i64(l)
	if j != 0 {
		goto e
	}
f:
	k = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if e != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	c = 0
b:
	m.G0 = d + 16
	return c
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	g = Fn19948(m, 8580673, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g == 0 {
		goto i
	}
	h = Fn20164(m, f, l1, -1, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h != 0 {
		c = h
		goto b
	}
	goto d
i:
	c = 7
	goto b
e:
	base.MemoryFill(m, b, int32(0), j)
	goto f
g:
	base.MemoryCopy(m, k, l1, e)
	goto h
}
func Fn21086(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, l, b, c, n, f, g, h, o, p, q, i, r, s, t, j int32
	var u, v, k, w, x, y, d int32
	var z, A int64
	e = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	h = Fn21051(m, n, e, 9157658, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h != 0 {
		d = h
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if p != 0 {
		goto d
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if s == 3 {
		goto f
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = Fn21120(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k != 0 {
		d = k
		goto b
	}
	x = Fn21100(m, l0, 8670880, 0, 4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
b:
	m.G0 = b + 48
	return d
a:
	return 0
d:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	i = Fn21051(m, q, 0, 9158041, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if i != 0 {
		d = i
		goto b
	}
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	j = Fn21051(m, t, 0, 9157746, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if j != 0 {
		d = j
		goto b
	}
	goto c
	goto c
}
func Fn21172(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, e, f, g, l, c, d, h, n, o, p, i, q int32
	var b int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if f == 1 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if g == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l == 0 {
		goto f
	}
	if f == 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if c <= 100 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = 14206
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = 14201
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = 14202
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = 14203
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = 14204
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = 14205
	d = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint32(c) <= uint32(d) {
		goto a
	}
	if d != 0 {
		goto i
	}
	h = 64
j:
	b = base.I64_extend_i32_s(h)
k:
	if uint64(b) < uint64(base.I64_extend_i32_u(c)) {
		b = b << 1
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = Fn19928(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o != 0 {
		goto c
	}
	i = Fn19932(m, n, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = i
	*(*uint32)(unsafe.Add(a, uint32(l1)+40)) = uint32(b)
	return
i:
	h = d
	goto j
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	return
b:
	return
}
func Fn21269(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, c, b, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E int32
	_, _, _, _, _ = k, n, s, y, A
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	Fn21270(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = l0 + 56
	b = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = Fn19978(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[168]))
	if u != 0 {
		goto e
	}
f:
	C = *(*int32)(unsafe.Add(a, _consts[169]))
	m.T0[C].(func(*base.Module, int32))(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = m.G0
	m.G0 = E + 32
	return 0
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	g = *(*int32)(unsafe.Add(a, _consts[168]))
	if g != 0 {
		goto g
	}
h:
	p = *(*int32)(unsafe.Add(a, _consts[169]))
	m.T0[p].(func(*base.Module, int32))(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
g:
	h = *(*int32)(unsafe.Add(a, _consts[170]))
	i = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 25704416
	l = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, _consts[171])) = l - i
	n = 25704452
	o = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int32)(unsafe.Add(a, _consts[172])) = o - 1
	goto h
e:
	v = *(*int32)(unsafe.Add(a, _consts[170]))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 25704416
	z = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, _consts[171])) = z - w
	A = 25704452
	B = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int32)(unsafe.Add(a, _consts[172])) = B - 1
	goto f
}
func Fn21313(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, e, i, l, n, c, f, j, o, p, d, g, k, q, r int32
	h = 0
	if l0 == h {
		goto c
	}
	b = h
d:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))))
	if e == i {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[179]))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[179]))))
	if l == n {
		goto b
	}
	c = 0
f:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))))
	if f != j {
		goto g
	}
	if f == 0 {
		goto a
	}
h:
	c = c + 1
	goto f
c:
	return 0
b:
	b = b + 1
	goto d
a:
	return 1
e:
	if e == 0 {
		goto a
	}
	goto b
i:
	d = 0
j:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[181]))))
	if g != k {
		goto k
	}
	if g == 0 {
		goto a
	}
l:
	d = d + 1
	goto j
g:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[179]))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[179]))))
	if o == p {
		goto h
	}
	goto i
k:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[179]))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[179]))))
	if q == r {
		goto l
	}
	return 0
}
func Fn21552(m *base.Module, l0 int32) {
	a := m.M
	var g, q, r, h, i, j, c, s, d, k, b, t, u, e, l, v int32
	var w, x, y, z, A, n, B, f, o, C, p, D, E, F int32
	g = 0
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < g {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	F = m.G0
	m.G0 = F + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i != 0 {
		goto e
	}
	p = h
f:
	D = *(*int32)(unsafe.Add(a, _consts[182]))
	m.T0[D].(func(*base.Module, int32))(m, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto d
e:
	j = i
	c = g
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = s + c<<2
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		goto h
	}
	f = j
i:
	o = c + 1
	if uint32(o) < uint32(f) {
		j = f
		c = o
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = C
	goto f
h:
	b = k
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u - 1
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e != 0 {
		goto k
	}
l:
	z = *(*int32)(unsafe.Add(a, _consts[182]))
	m.T0[z].(func(*base.Module, int32))(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n != 0 {
		b = n
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = B
	goto i
k:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l != 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.T0[x].(func(*base.Module, int32))(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto l
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.T0[l].(func(*base.Module, int32, int32, int32))(m, b+16, v, e)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto n
	}
a:
	return
}
func Fn21751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, e, b, d, f, g, k, l, n, h, o, p, q, i, r, s int32
	var t, u, v, w, x, y, z int32
	var c int64
	j = l3
	e = m.G0
	b = e + -64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l4)))
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f != 0 {
		goto c
	}
d:
	k = *(*int32)(unsafe.Add(a, _consts[182]))
	m.T0[k].(func(*base.Module, int32))(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	n = Fn28022(m, l2)
	a = m.M
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	h = Fn21752(m, l0, e+-52, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	i = h
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	s = *(*int32)(unsafe.Add(a, _consts[182]))
	m.T0[s].(func(*base.Module, int32))(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	v = *(*int32)(unsafe.Add(a, _consts[182]))
	m.T0[v].(func(*base.Module, int32))(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+48))
	y = *(*int32)(unsafe.Add(a, _consts[182]))
	m.T0[y].(func(*base.Module, int32))(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.G0 = b - -64
	return i
c:
	g = f - 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	if g != 0 {
		goto b
	}
	goto d
a:
	return 0
e:
	p = Fn21753(m, e+-52, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = p
	goto f
}
func Fn21759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, ar, d, as, A, e, f, B, at, au, av, C, D, E, F, aw int32
	var g, ax, ay, az, G, h, i, H, aA, aB, aC, I, J, K, L, aD int32
	var j, aE, aF, N, k, l, O, aG, aH, aI, P, Q, R, S, aJ, n int32
	var aK, aL, T, o, p, U, aM, aN, aO, V, W, X, Y, aP, q, aQ int32
	var aR, Z, r, s, aa, aS, aT, aU, ab, ac, ad, ae, aV, t, aW, af int32
	var u, v, ag, aX, aY, aZ, ah, ai, aj, ak, a0, w, a1, a2, al, x int32
	var y, am, a3, a4, a5, an, ao, ap, aq, a6, z, a7, a8, a9, c int32
	b = 0
	ar = m.G0
	d = ar - 16
	m.G0 = d
	if l1 == b {
		c = b
		goto a
	}
	as = 8522850
	if l1 == 0 {
		goto i
	}
	A = int32(*(*uint8)(unsafe.Add(a, _consts[183])))
	if A != 0 {
		goto j
	}
	F = l1
k:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	g = base.B2i32(aw == 0)
b:
	if g != 0 {
		goto l
	}
	az = 8745497
	if l1 == 0 {
		goto m
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[184])))
	if G != 0 {
		goto n
	}
	L = l1
o:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	j = base.B2i32(aD == 0)
c:
	if j != 0 {
		goto p
	}
	aF = 9176201
	if l1 == 0 {
		goto q
	}
	N = int32(*(*uint8)(unsafe.Add(a, _consts[185])))
	if N != 0 {
		goto r
	}
	S = l1
s:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	n = base.B2i32(aJ == 0)
d:
	if n != 0 {
		goto t
	}
	aL = 9005890
	if l1 == 0 {
		goto u
	}
	T = int32(*(*uint8)(unsafe.Add(a, _consts[186])))
	if T != 0 {
		goto v
	}
	Y = l1
w:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	q = base.B2i32(aP == 0)
e:
	if q != 0 {
		goto x
	}
	aR = 9178757
	if l1 == 0 {
		goto y
	}
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if Z != 0 {
		goto z
	}
	ae = l1
A:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	t = base.B2i32(aV == 0)
f:
	if t == 0 {
		goto B
	}
C:
	a1 = 4
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(a1)
	c = b
a:
	m.G0 = d + 16
	return c
i:
	g = base.B2i32(as|l1 == 0)
	goto b
j:
	e = 8522851
	f = l1
	B = A
D:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[188]))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[188]))))
	if at != av {
		goto E
	}
	C = 1
	D = f + C
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if E != 0 {
		e = e + C
		f = D
		B = E
		goto D
	}
	F = D
	goto k
E:
	g = 0
	goto b
l:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch ax - 3 {
	case 0, 5:
		c = b
		goto a
	default:
	}
	ay = 2
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ay)
	c = b
	goto a
m:
	j = base.B2i32(az|l1 == 0)
	goto c
n:
	h = 8745498
	i = l1
	H = G
F:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[188]))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[188]))))
	if aA != aC {
		goto G
	}
	I = 1
	J = i + I
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if K != 0 {
		h = h + I
		i = J
		H = K
		goto F
	}
	L = J
	goto o
G:
	j = 0
	goto c
p:
	aE = 7
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aE)
	c = b
	goto a
q:
	n = base.B2i32(aF|l1 == 0)
	goto d
r:
	k = 9176202
	l = l1
	O = N
H:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[188]))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[188]))))
	if aG != aI {
		goto I
	}
	P = 1
	Q = l + P
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if R != 0 {
		k = k + P
		l = Q
		O = R
		goto H
	}
	S = Q
	goto s
I:
	n = 0
	goto d
t:
	aK = 5
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aK)
	c = b
	goto a
u:
	q = base.B2i32(aL|l1 == 0)
	goto e
v:
	o = 9005891
	p = l1
	U = T
J:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[188]))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[188]))))
	if aM != aO {
		goto K
	}
	V = 1
	W = p + V
	X = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if X != 0 {
		o = o + V
		p = W
		U = X
		goto J
	}
	Y = W
	goto w
K:
	q = 0
	goto e
x:
	aQ = 6
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aQ)
	c = b
	goto a
L:
	a2 = 8625734
	if l1 == 0 {
		goto M
	}
	al = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	if al != 0 {
		goto N
	}
	aq = l1
O:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	z = base.B2i32(a6 == 0)
g:
	if z != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l3
	Fn21514(m, l0, 9263895, d)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto Q
	}
	c = 7
	goto a
y:
	t = base.B2i32(aR|l1 == 0)
	goto f
z:
	r = 9178758
	s = l1
	aa = Z
R:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[188]))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[188]))))
	if aS != aU {
		goto S
	}
	ab = 1
	ac = s + ab
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ad != 0 {
		r = r + ab
		s = ac
		aa = ad
		goto R
	}
	ae = ac
	goto A
S:
	t = 0
	goto f
B:
	aW = 8534016
	if l1 == 0 {
		goto T
	}
	af = int32(*(*uint8)(unsafe.Add(a, _consts[190])))
	if af != 0 {
		goto U
	}
	ak = l1
V:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	w = base.B2i32(a0 == 0)
h:
	if w == 0 {
		goto L
	}
	goto C
T:
	w = base.B2i32(aW|l1 == 0)
	goto h
U:
	u = 8534017
	v = l1
	ag = af
W:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[188]))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[188]))))
	if aX != aZ {
		goto X
	}
	ah = 1
	ai = v + ah
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aj != 0 {
		u = u + ah
		v = ai
		ag = aj
		goto W
	}
	ak = ai
	goto V
X:
	w = 0
	goto h
M:
	z = base.B2i32(a2|l1 == 0)
	goto g
N:
	x = 8625735
	y = l1
	am = al
Y:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[188]))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[188]))))
	if a3 != a5 {
		goto Z
	}
	an = 1
	ao = y + an
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ap != 0 {
		x = x + an
		y = ao
		am = ap
		goto Y
	}
	aq = ao
	goto O
Z:
	z = 0
	goto g
P:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if a7 == 1 {
		c = b
		goto a
	}
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(a8)
	c = b
	goto a
Q:
	return 0
}
func Fn22112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, n, e, h, o, p, f, q, r, c, s, t, i, u, v, w int32
	var d, x, y, j, z, A, B, k, l, C, b int32
	g = 0
	n = m.G0
	e = n - 16
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(h)+120))
	if o == g {
		b = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = Fn21393(m, p, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if f == -1 {
		b = g
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+120)))
	if r&2 != 0 {
		goto d
	}
	d = Fn21865(m, l1, l2, f, 1, 2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if l1 == 0 {
		b = d
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if y&8 == 0 {
		b = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if j != 0 {
		goto e
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B <= 0 {
		b = d
		goto a
	}
	k = d
	l = 8952927
f:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	Fn21519(m, l1, l0, l, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	b = k
a:
	m.G0 = e + 16
	return b
b:
	return 0
d:
	c = Fn21865(m, l1, l2, f, 2, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if l1 == 0 {
		b = c
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if t&8 == 0 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if i != 0 {
		goto g
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if w <= 0 {
		b = c
		goto a
	}
	k = c
	l = 8952855
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if u <= 0 {
		b = c
		goto a
	}
	goto h
e:
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if z <= 0 {
		b = d
		goto a
	}
	goto c
	goto c
}
func Fn22119(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto c
	}
d:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	F = E & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(F)
	G = m.G0
	m.G0 = G + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+56))
	m.T0[f].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = 0
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	i = h & 253
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(i)
	Fn21754(m, b+4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn21754(m, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, _consts[182]))
	m.T0[n].(func(*base.Module, int32))(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = *(*int32)(unsafe.Add(a, _consts[182]))
	m.T0[q].(func(*base.Module, int32))(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn22155(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	w = *(*int32)(unsafe.Add(a, _consts[182]))
	m.T0[w].(func(*base.Module, int32))(m, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Fn21339(m, b+68)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	A = *(*int32)(unsafe.Add(a, _consts[182]))
	m.T0[A].(func(*base.Module, int32))(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[182]))
	m.T0[C].(func(*base.Module, int32))(m, b)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		goto d
	}
a:
	return
}
func Fn22609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, k, l, e, E, n, o, f, p, q, r, s, t, u, g, v int32
	var w, b, c, d, x, h, y, F, z, A, G, B, C, i, D int32
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = (j + k) & 65535
	*(*int32)(unsafe.Add(a, uint32(l4))) = l
	e = l5 - 1
	if e == 0 {
	} else {
		if e&1 != 0 {
			E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
			n = *(*int32)(unsafe.Add(a, uint32(l3)+4))
			o = (E + (j + n)) & 65535
			*(*int32)(unsafe.Add(a, uint32(l4)+4)) = o
			f = 4
			p = n
			q = o
			r = l2 + f
			s = l3 + f
			t = l4 + f
			u = l5 - 2
		} else {
			p = k
			q = l
			r = l2
			s = l3
			t = l4
			u = e
		}
		if l5 == 2 {
		} else {
			g = 8
			v = p
			w = q
			b = r + g
			c = s + g
			d = t + g
			x = u
			for {
				h = 4
				y = w - v
				F = *(*int32)(unsafe.Add(a, uint32(c-h)))
				z = *(*int32)(unsafe.Add(a, uint32(b-h)))
				A = 65535
				*(*int32)(unsafe.Add(a, uint32(d-h))) = (y + F + z) & A
				G = *(*int32)(unsafe.Add(a, uint32(b)))
				B = *(*int32)(unsafe.Add(a, uint32(c)))
				C = (G + (y + z + B)) & A
				*(*int32)(unsafe.Add(a, uint32(d))) = C
				i = 8
				D = x - 2
				if D != 0 {
					v = B
					w = C
					b = b + i
					c = c + i
					d = d + i
					x = D
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22658(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, h, i, j, k, l, e, n, o, p, d, q, r, s, t int32
	var u, v, f, w, x, y, b int32
	c = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != 0 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if i != 0 {
		b = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if j != 0 {
		b = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if k != 3 {
		b = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l != 3 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(e-6) < 10 {
		goto b
	}
	switch e - 2 {
	case 0:
		goto b
	default:
		b = c
	case 14:
		goto d
	}
a:
	return b
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q != 2 {
		b = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if r != 1 {
		b = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if s != 1 {
		b = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 2 < t {
		b = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if u != 1 {
		b = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if v != 1 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+36))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if f != w {
		b = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if x != f {
		b = c
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+204))
	b = base.B2i32(y == f)
	goto a
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	p = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[191])))
	if o != p {
		b = c
		goto a
	}
	goto c
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if n == 3 {
		goto c
	}
	b = c
	goto a
}
func Fn22704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var k, l, b, e, n, o, p, q, r, s, f, t, u, c, g, v int32
	var w, x, y, d, z, h, A, B, C, D, E, i, j, F, G int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if e != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+28))
	f = m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, o, p, q, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c = u
	g = f
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.T0[x].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, l1, l2, l3, g, b+32, v)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(c) < uint32(d) {
		goto e
	}
	i = d
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(j) <= uint32(i) {
		goto g
	}
h:
	G = m.G0
	m.G0 = G + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = e
	g = n
	goto d
a:
	return
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = d - c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.T0[B].(func(*base.Module, int32, int32, int32, int32))(m, l0, z+c<<2, 0, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = D + h
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i = E
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F + j
	goto h
}
func Fn22708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var k, l, b, e, n, o, p, q, r, s, f, t, u, c, g, v int32
	var w, x, y, d, z, h, A, B, C, D, E, i, j, F, G int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if e != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+28))
	f = m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, o, p, q, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c = u
	g = f
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	m.T0[x].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, l1, l2, l3, g, b+32, v)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(c) < uint32(d) {
		goto e
	}
	i = d
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(j) <= uint32(i) {
		goto g
	}
h:
	G = m.G0
	m.G0 = G + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = e
	g = n
	goto d
a:
	return
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = d - c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	m.T0[B].(func(*base.Module, int32, int32, int32, int32))(m, l0, z+c<<2, 0, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = D + h
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i = E
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F + j
	goto h
}
func Fn22922(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, n, o, f, p, q, r, s, t, g, u, v, w, x, h int32
	var i, j, d, y, e, k, z, A, B, C, D, E, F, G, b, H int32
	c = 0
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < c {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < o {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+36))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		b = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < t {
		b = c
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if g&1 == 0 {
		goto e
	}
	e = c
	k = g
f:
	if k&2 == 0 {
		goto g
	}
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	b = base.B2i32(G != 0)
a:
	H = m.G0
	m.G0 = H + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+124))
	m.T0[v].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < x {
		b = c
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if h&20 == 4 {
		goto h
	}
	i = -12
i:
	j = i&h | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(j)
	d = 0
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < y {
		b = d
		goto a
	}
	e = d
	k = j
	goto f
h:
	i = -10
	goto i
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+128))
	m.T0[A].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < C {
		b = e
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	E = D | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < F {
		b = e
		goto a
	}
	goto c
	goto c
}
func Fn22972(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, q, b, r, h, s, t, f, u, v, i, w, x, y, z, d int32
	var A, B, e, j, C, k, l, n, o, D, c int32
	var p int64
	g = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g < r {
		c = g
		goto a
	}
	h = 1
	s = int32(*(*int8)(unsafe.Add(a, uint32(l0+101))))
	t = int32(*(*int8)(unsafe.Add(a, uint32(l0+100))))
	if t < s {
		goto c
	}
	f = 0
d:
	u = int32(*(*int8)(unsafe.Add(a, uint32(l0+100+f))))
	v = int32(*(*int8)(unsafe.Add(a, uint32(l0+119))))
	if v < u {
		goto e
	}
	i = 19
f:
	if i == 19 {
		goto g
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(l0)+100)))
	if 0 < y {
		goto h
	}
	d = h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	A = int32(*(*int8)(unsafe.Add(a, uint32(l0)+101)))
	if 0 < A {
		goto j
	}
	e = 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	j = d + -1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = j
	if 1^base.B2i32(j < d) != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = base.I64_extend_i32_s(int32(60)) * base.I64_extend_i32_s(C)
	*(*uint32)(unsafe.Add(a, uint32(b+8))) = uint32(p)
	if uint64(p-2147483648) < 18446744069414584320 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = e + k
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l
	if base.B2i32(k < 0)^base.B2i32(l < e) != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = n + -2637
	*(*int32)(unsafe.Add(a, uint32(b+12))) = o
	if 1^base.B2i32(o < n) == 0 {
		goto l
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	c = 0
a:
	m.G0 = b + 16
	return c
c:
	f = h
	goto d
e:
	i = f
	goto f
g:
	w = int32(*(*int8)(unsafe.Add(a, uint32(l0)+119)))
	if w <= 0 {
		c = 1
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	c = x
	goto a
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = z
	goto i
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = B
	goto k
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = D
	goto a
}
func Fn23221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, c, f, p, q, r, s, t, u, v, w, x, i, y, z, A int32
	var B, C, D, E, F, j, b, d, g, G, H, I, J, K, e, h int32
	var k, L, l, n, N, O, P, Q, R, S int32
	_, _, _ = z, P, R
	o = m.G0
	c = o - 144
	m.G0 = c
	f = Fn26705(m, c+72, l1, -1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[192])))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = Fn26443(m, s, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 1 {
		goto e
	}
f:
	R = Fn26714(m, f)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = c + 144
		return
	}
a:
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[192])))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	i = Fn25472(m, 64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i != 0 {
		goto g
	}
h:
	Fn26449(m, x, i, 1, l4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l2, c+140, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = E
	j = 8
	b = c + j
	d = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	g = *(*int32)(unsafe.Add(a, uint32(c+136)))
	if g == 0 {
		goto i
	}
	if d < -1 {
		goto b
	}
	if 0&base.B2i32(d == -1) != 0 {
		goto b
	}
	if d == -1 {
		goto j
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(g+d<<1))))
	if H != 0 {
		goto b
	}
	e = d
	h = 8
c:
	if e <= 1023 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	k = h | -32
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 1
d:
	L = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if l&1 != 0 {
		goto m
	}
	n = l & 30
n:
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(n)
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn23197(m, N, b, f, 1, l0+8, l4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn26714(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto f
g:
	z = Fn26707(m, i, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto h
i:
	G = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(G)
	goto d
j:
	if d != -1 {
		e = d
		h = 8
		goto c
	}
	J = Fn26959(m, g)
	a = m.M
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	e = J
	h = K
	goto c
b:
	I = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(I)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto d
k:
	k = h&31 | e<<5
	goto l
m:
	n = 2
	goto n
}
func Fn23223(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, d, e, k, b, f, l, n, o, p, q, r, s, g, t int32
	var h, u, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if c < 0 {
		goto c
	}
	d = c >> 5
d:
	switch d - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return -1
b:
	return i
g:
	u = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[193])))
	i = u
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c&2 != 0 {
		goto h
	}
	g = s
i:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	h = (t - 72) & 65535
	if uint32(h) < 36 {
		goto g
	}
	goto a
f:
	e = 6
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c&2 != 0 {
		goto j
	}
	b = k
k:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	switch f - 72 {
	case 0:
		goto l
	case 1, 2:
		goto a
	case 3:
		goto m
	default:
	}
	if f != 104 {
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if l == 98 {
		goto n
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if n != 66 {
		goto a
	}
	return 5
c:
	d = j
	goto d
l:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if q == 98 {
		goto o
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if r != 66 {
		goto a
	}
	return 9
m:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if o == 98 {
		i = e
		goto b
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if p != 66 {
		goto a
	}
	return 7
j:
	b = l0 + e
	goto k
n:
	return 4
o:
	return 8
h:
	g = l0 + 6
	goto i
}
func Fn23300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, b, g, p, c, q, h, i, e, f, j, k, r, s, t, u int32
	var l, n, d, v int32
	o = *(*int32)(unsafe.Add(a, uint32(l5)))
	if o <= 0 {
		goto d
	}
e:
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	return
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if b != g {
		goto f
	}
	if b <= 0 {
		goto a
	}
	c = Fn25472(m, b<<5)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if b < i {
		goto g
	}
	e = i
h:
	f = b << 1
	if e < f {
		goto i
	}
	j = f
j:
	k = j << 4
	if k != 0 {
		goto k
	}
l:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+148)))
	if r != 0 {
		goto m
	}
c:
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+148)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	l = u
	n = c
n:
	d = n + l<<4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = v + 1
	goto e
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	l = g
	n = p
	goto n
b:
	return
g:
	e = b
	goto h
i:
	j = e
	goto j
k:
	base.MemoryCopy(m, c, h, k)
	goto l
m:
	Fn25474(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn23335(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, u, l, v, w, x, b, y, z, A, B, C, D, f, g, n int32
	var c, E, F, G, H, I, J, o, p, K, L, h, N, O, d, i int32
	var P, Q, R, S, T, q, j, U int32
	var e, r, s, k float64
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto f
	}
	if l1 == 1 {
		goto g
	}
	S = Fn22937(m, l0, l1, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	q = S
h:
	j = q
c:
	U = m.G0
	m.G0 = U + 32
	return j
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	l = 0
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l < v {
		q = l
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b = m.T0[x].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if b == 0 {
		goto i
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	A = z&239 | 16
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(A)
	B = Fn22890(m, b, 0, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = Fn22885(m, b, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = 1
	g = 140743
j:
	n = 1
	c = int32(uint32(f+g) >> (uint(n) % 32))
	Fn22892(m, b, n, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn22890(m, b, 1, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != c {
		goto d
	}
	H = Fn22890(m, b, 0, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != B {
		goto d
	}
	d = c
	i = g
k:
	if uint32(d+1) < uint32(i) {
		f = d
		g = i
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	m.T0[Q].(func(*base.Module, int32))(m, b)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		j = d
		goto c
	}
a:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	j = 0
	goto c
d:
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if J <= 0 {
		goto l
	}
b:
	d = f
	i = c
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
l:
	r = float64(1.838821689216e+17)
	if base.F64_gt(e, r) != 0 {
		goto n
	}
	s = float64(-1.84303902528e+17)
	if base.F64_lt(e, s) != 0 {
		goto o
	}
	K = Fn25785(m, e)
	a = m.M
	if K != 0 {
		goto m
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	k = e
	h = L
e:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = k
	N = h&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(N)
	base.MemoryFill(m, b+4, int32(0), int32(120))
	O = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(O)
	goto b
n:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if o&16 != 0 {
		k = r
		h = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
o:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if p&16 != 0 {
		k = s
		h = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
}
func Fn23336(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, k, l, n, d, o, p, e, q, r, g, s, t, u, v, h int32
	var w, x, y, z, A, B, C, D, E, F, i, G, j, b, c, H int32
	f = 0
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < f {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < n {
		b = f
		goto a
	}
	d = 1970
	o = int32(*(*int8)(unsafe.Add(a, uint32(l0+101))))
	p = int32(*(*int8)(unsafe.Add(a, uint32(l0+119))))
	if p < o {
		goto e
	}
	e = 19
f:
	q = int32(*(*int8)(unsafe.Add(a, uint32(l0+117))))
	r = int32(*(*int8)(unsafe.Add(a, uint32(l0+100+e))))
	if r < q {
		goto g
	}
	g = e
h:
	switch g - 1 {
	case 0:
		goto i
	default:
		b = d
	case 16:
		goto j
	case 18:
		goto k
	}
a:
	c = b
b:
	H = m.G0
	m.G0 = H + 32
	return c
d:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+180))
	E = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, A, B, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto l
	}
	i = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if G <= i {
		goto m
	}
	j = i
n:
	b = j
	goto a
i:
	u = int32(*(*int8)(unsafe.Add(a, uint32(l0)+100)))
	if u <= 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch v {
	case 0:
		goto o
	case 1:
		goto c
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	c = 0
	goto b
k:
	s = int32(*(*int8)(unsafe.Add(a, uint32(l0)+119)))
	if s <= 0 {
		b = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	c = t
	goto b
e:
	e = 1
	goto f
g:
	g = 17
	goto h
c:
	y = int32(*(*int8)(unsafe.Add(a, uint32(l0)+101)))
	if y <= 0 {
		b = d
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = z
	goto b
o:
	h = 0
	w = int32(*(*int8)(unsafe.Add(a, uint32(l0)+101)))
	if w <= h {
		b = h
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = 1 - x
	goto b
l:
	return 0
m:
	j = E
	goto n
}
func Fn23506(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, d, u, v, w, x, y, e, f, g, h, i, j, z, b, A int32
	var k, l, n, o, p, q, r, B, c, C, s, D int32
	if l0 == l1 {
		return 1
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = 4
	u = *(*int32)(unsafe.Add(a, uint32(t-d)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(w-d)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if v != y {
		return 0
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(e)+52))
		if f != 0 {
			g = f
		} else {
			g = 9357320
		}
		k = g
	} else {
		h = -1
		i = int32(*(*int8)(unsafe.Add(a, uint32(l0)+10)))
		if i < 0 {
			b = h
		} else {
			j = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
			if j < 0 {
				b = h
			} else {
				z = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[194])))
				b = z + j
			}
		}
		A = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[195])))
		k = A
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l != 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l)+52))
		if n != 0 {
			o = n
		} else {
			o = 9357320
		}
		s = o
	} else {
		p = -1
		q = int32(*(*int8)(unsafe.Add(a, uint32(l1)+10)))
		if q < 0 {
			c = p
		} else {
			r = int32(*(*int16)(unsafe.Add(a, uint32(l1)+8)))
			if r < 0 {
				c = p
			} else {
				B = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[194])))
				c = B + r
			}
		}
		C = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[195])))
		s = C
	}
	D = Fn28015(m, k, s)
	a = m.M
	return base.B2i32(D == 0)
}
func Fn23569(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, q, a, g, r, s, t, h, u, i, v, j, e, w, f, k int32
	var l, x, n, y, z, o, A, d, B, C, D, E, p int32
	_, _ = B, D
	c = 0
	q = m.G0
	a = q - 144
	m.G0 = a
	g = Fn12170(m, l1, 23897672, 23908620, c)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
	p = c
d:
	m.G0 = a + 144
	return p & 1
a:
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(a)+140)) = 0
	Fn23917(m, a+76, l0+80, a+140)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn23917(m, a+12, g+80, a+140)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(b, uint32(a)+80)))
	if h&1 != 0 {
		goto e
	}
	i = int32(*(*uint16)(unsafe.Add(b, uint32(a)+16)))
	if i&1 != 0 {
		d = c
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(a)+84))
	j = base.I32_extend16_s(h)
	if j < 0 {
		goto f
	}
	e = j >> 5
g:
	w = *(*int32)(unsafe.Add(b, uint32(a)+20))
	f = base.I32_extend16_s(i)
	if f < 0 {
		goto h
	}
	k = f >> 5
i:
	if e != k {
		d = c
		goto b
	}
	l = a + 76
	x = *(*int32)(unsafe.Add(b, uint32(a)+28))
	if f&2 != 0 {
		goto j
	}
	n = x
k:
	y = *(*int32)(unsafe.Add(b, uint32(l)+16))
	z = int32(*(*uint16)(unsafe.Add(b, uint32(l)+4)))
	if z&2 != 0 {
		goto l
	}
	o = y
m:
	A = Fn28009(m, o, n, e<<1)
	b = m.M
	d = base.B2i32(base.B2i32(A == 0) != 0)
b:
	B = Fn26714(m, a+12)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn26714(m, a+76)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = d
	goto d
e:
	u = int32(*(*uint16)(unsafe.Add(b, uint32(a)+16)))
	d = u
	goto b
f:
	e = v
	goto g
h:
	k = w
	goto i
j:
	n = a + 18
	goto k
l:
	o = a + 82
	goto m
}
func Fn23576(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, v, b, j, k, c, d, l, e, w, n, x, o, y, f, z int32
	var p, q, r, g, h, s, A, t, u int32
	i = 0
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(v)
	b = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	if b <= i {
		goto a
	}
	if 4 <= uint32(b) {
		goto b
	}
	q = i
c:
	r = q<<2 + 4
	g = l1 + r
	h = l0 + r
	s = b & 3
d:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	t = 4
	u = s - 1
	if u != 0 {
		g = g + t
		h = h + t
		s = u
		goto d
	}
a:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(b)
	return
b:
	j = 2
	k = int32(uint32(b)>>(uint(j)%32)) & 8191
	c = 0
e:
	d = l0 + c
	l = 4
	e = l1 + c
	w = *(*int32)(unsafe.Add(a, uint32(e+l)))
	*(*int32)(unsafe.Add(a, uint32(d+l))) = w
	n = 8
	x = *(*int32)(unsafe.Add(a, uint32(e+n)))
	*(*int32)(unsafe.Add(a, uint32(d+n))) = x
	o = 12
	y = *(*int32)(unsafe.Add(a, uint32(e+o)))
	*(*int32)(unsafe.Add(a, uint32(d+o))) = y
	f = 16
	z = *(*int32)(unsafe.Add(a, uint32(e+f)))
	*(*int32)(unsafe.Add(a, uint32(d+f))) = z
	p = c + f
	if k<<4 != p {
		c = p
		goto e
	}
	if b&3 == 0 {
		goto a
	}
	q = k << (uint(j) % 32)
	goto c
}
func Fn23585(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, p, a, d, u, h, i, j, b, k, l, q, n, v, e, w int32
	var f, r, o, s, t int32
	g = int32(*(*int16)(unsafe.Add(c, uint32(l0)+2)))
	p = int32(*(*int16)(unsafe.Add(c, uint32(l0))))
	a = g + p
	d = int32(*(*int16)(unsafe.Add(c, uint32(l1)+2)))
	u = int32(*(*int16)(unsafe.Add(c, uint32(l1))))
	h = d + u
	if a < h {
		goto c
	}
	if h < a {
		goto d
	}
	if d < g {
		goto e
	}
	i = g
f:
	if a <= i {
		goto g
	}
	j = 2
	b = a
	k = l1 + (a<<(uint(j)%32) - d<<(uint(j)%32))
	l = l0 + p<<(uint(j)%32)
	q = 0
h:
	n = 0
	if b <= g {
		e = n
		goto a
	}
	if a < b {
		e = 0
		goto a
	}
	v = *(*int32)(unsafe.Add(c, uint32(l)))
	e = v
a:
	if b <= d {
		f = n
		goto b
	}
	if h < b {
		f = n
		goto b
	}
	w = *(*int32)(unsafe.Add(c, uint32(k)))
	f = w
b:
	if uint32(f) < uint32(e) {
		goto i
	}
	r = q
j:
	if uint32(e) < uint32(f) {
		goto k
	}
	o = r
l:
	if e != f {
		goto m
	}
	s = 4
	t = b - 1
	if i < t {
		b = t
		k = k - s
		l = l - s
		q = o
		goto h
	}
	return 0
c:
	return -1
d:
	return 1
e:
	i = d
	goto f
g:
	return 0
m:
	return o
i:
	r = 1
	goto j
k:
	o = -1
	goto l
}
func Fn23642(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, d, b, c, h int32
	_ = f
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
	f = Fn23035(m, l0+12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+720)) = uint8(d)
	b = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+652)) = uint16(b)
	c = 24309316
	*(*int32)(unsafe.Add(a, uint32(l0)+648)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+588)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+524)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+460)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+456)) = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+440)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+376)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+364)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+304)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+240)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+176)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+112)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	Fn23643(m, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
}
func Fn23677(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, e, w, f, x, g, y, k, c, z, A, B, C int32
	var D, d, E, l, h, F, i, n, o, j, p, q, r, s, G, H int32
	var I, J, K, L, N int32
	_, _ = C, I
	t = m.G0
	b = t - 16
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < u {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = v - 51200
	if 0 <= e {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
a:
	m.G0 = b + 16
	return
e:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = f
	x = *(*int32)(unsafe.Add(a, _consts[197]))
	g = *(*int32)(unsafe.Add(a, uint32(x+e<<2)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(f)
	k = l0 + 28
	c = b + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g == f {
		goto f
	}
	z = Fn28022(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
g:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = Fn25464(m, k, A, B, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < E {
		goto h
	}
i:
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < K {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N
	goto a
c:
	w = *(*int32)(unsafe.Add(a, _consts[196]))
	if e < w {
		goto e
	}
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto g
b:
	return
h:
	l = l0 + 4
	h = *(*int32)(unsafe.Add(a, _consts[198]))
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	i = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if d < i {
		goto j
	}
	n = i
k:
	o = 0
	if o <= d {
		goto l
	}
	j = o
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = F + j
	p = i - j
	if h < p {
		goto n
	}
	q = p
o:
	r = 0
	if r <= h {
		goto p
	}
	s = r
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = Fn25464(m, k, G, H, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto i
j:
	n = d
	goto k
l:
	j = n
	goto m
n:
	q = h
	goto o
p:
	s = q
	goto q
}
func Fn24045(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p int64
	var b, q, r, c, s, t, u, d, v, w, e, x, y, f, z, A int32
	var g, B, C, h, D, E, i, F, G, j, H, I, k, J, K, l int32
	var L, N, n, O, P, o, Q int32
	_, _, _, _, _, _, _, _, _, _, _, _ = q, s, v, x, z, B, D, F, H, J, L, O
	p = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = p
	b = 12
	q = Fn26722(m, l0+b, l1+b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 76
	s = Fn26722(m, l0+c, l1+c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(u)
	d = 144
	v = Fn26722(m, l0+d, l1+d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 208
	x = Fn26722(m, l0+e, l1+e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = 272
	z = Fn26722(m, l0+f, l1+f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 336
	B = Fn26722(m, l0+g, l1+g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = 400
	D = Fn26722(m, l0+h, l1+h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = 464
	F = Fn26722(m, l0+i, l1+i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = 528
	H = Fn26722(m, l0+j, l1+j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = 592
	J = Fn26722(m, l0+k, l1+k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = 656
	L = Fn26722(m, l0+l, l1+l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = 720
	O = Fn26722(m, l0+n, l1+n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = 784
	Fn25459(m, l0+o, l1+o)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		return l0
	}
a:
	return 0
}
func Fn24134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var k, ah, c, ai, b, l, aj, ak, al, am, an, y, ao, ap, n, aq int32
	var z, ar, as, at, A, o, p, au, av, aw, q, B, r, e, i, ax int32
	var C, s, D, ay, az, E, t, aA, aB, aC, F, G, u, H, I, aD int32
	var aE, v, f, J, K, aF, L, N, aG, O, P, Q, w, R, aH, g int32
	var S, d, T, U, aI, V, aJ, W, aK, aL, aM, X, Y, Z, aa, aN int32
	var ab, aO, aP, aQ, j int32
	var x, ac, ad, ae, aR, aS, aT, aU, aV, aW, h, af int64
	var ag float64
	k = 0
	ah = m.G0
	c = ah - 16
	m.G0 = c
	ai = *(*int32)(unsafe.Add(a, uint32(l8)))
	if k < ai {
		j = k
		goto c
	}
	if 1 < uint32(l1) {
		goto a
	}
	if 11 < uint32(l3) {
		goto a
	}
	if l4 <= 0 {
		goto a
	}
	if uint32(l7-32) < 4294967292 {
		goto a
	}
	if 86399999 < uint32(l6) {
		goto a
	}
	if uint32((l5-8)&255) < 249 {
		goto a
	}
	if l4 <= l7 {
		goto g
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 1
	j = k
c:
	m.G0 = c + 16
	return j
g:
	if l1 != 0 {
		goto h
	}
	b = 0 - l2
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if l == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if b < aj {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	am = m.T0[al].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l, l1, b, l3, l4, l5, l6, l7, l8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto j
	}
	j = am
	goto c
h:
	b = l2
	goto i
d:
	x = base.I64_extend_i32_s(b) - 1
	ac = x * 365
	if 0 < b {
		goto k
	}
	n = 0 - b
	aq = base.I32_div_u_s(n, int32(400))
	z = -1
	ar = base.I32_div_u_s(n, int32(100))
	ad = base.I64_extend_i32_s(1721422-int32(uint32(n)>>2)) + base.I64_extend_i32_s(aq^z) + ac
	ae = base.I64_extend_i32_s(ar ^ z)
l:
	if b&3 != 0 {
		o = 0
		goto e
	}
	as = base.I32_rem_s(b, int32(100))
	if as != 0 {
		o = 12
		goto e
	}
	at = base.I32_rem_s(b, int32(400))
	if at != 0 {
		goto m
	}
	A = 12
n:
	o = A
e:
	aR = int64(*(*int16)(unsafe.Add(a, uint32(l3<<1+o<<1)+uint32(_consts[199]))))
	p = c + 12
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+68)))
	q = base.I32_extend16_s(au + (av + aw))
	if 0 < q {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aN * 1000
	ab = aa + 4
p:
	aO = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aO * 1000
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = aP + aQ
	goto c
j:
	return 0
k:
	y = base.I32_wrap_i64(x)
	ao = base.I32_div_u_s(y, int32(400))
	ap = base.I32_div_u_s(y, int32(100))
	ad = base.I64_extend_i32_u(ao) + (ac + int64(uint64(x)>>2)&1073741823) + 1721423
	ae = base.I64_extend_i32_u(ap)
	goto l
m:
	A = 0
	goto n
o:
	ag = base.F64_floor(base.F64_div(base.F64_convert_i64_s(base.I64_extend_i32_u(l6)+(aR+(base.I64_extend_i32_s(l4)+ad-ae)-2440586)*86400000), float64(1000)))
	B = int32(*(*int16)(unsafe.Add(a, uint32(l0)+68)))
	r = q
	e = q&65535 - 1
q:
	i = r - 1
	if base.I32_extend16_s(r) <= B {
		goto r
	}
	s = base.I32_extend16_s(i - B)
	D = int32(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	if s < D {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	E = az + base.I32_extend16_s(s-D)<<3
	aV = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	aW = int64(*(*uint32)(unsafe.Add(a, uint32(E+4))))
	h = aV<<32 | aW
f:
	if base.F64_ge(ag, base.F64_convert_i64_s(h-86400)) == 0 {
		af = h
		goto t
	}
	if e == 0 {
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	u = 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+(e-u)&65535))))
	I = F + H<<3
	aD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(I)))
	v = F
	f = aD + aE
	J = G
	K = H<<(uint(u)%32) | u
v:
	aF = *(*int32)(unsafe.Add(a, uint32(K<<2+v)))
	L = 0
	N = base.B2i32(aF == L)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(J+i&65535))))
	O = v + aG<<3
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	Q = base.B2i32(P != L)
	w = N & Q
	R = Q | N ^ 1
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	g = P + aH
	if f <= g {
		goto w
	}
	if R&1 != 0 {
		goto x
	}
	if w&0 != 0 {
		goto y
	}
	if w != 0 {
		goto z
	}
	S = g
A:
	d = S
b:
	af = h + base.I64_extend_i32_s(d)
t:
	if base.F64_ge(ag, base.F64_convert_i64_s(af)) != 0 {
		goto B
	}
	T = base.I32_extend16_s(e)
	if 0 < T {
		r = T
		e = e - 1
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aI * 1000
	Y = U
	Z = 1
C:
	ab = Z<<2 + Y
	goto p
B:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	W = aJ + i&65535
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aL = *(*int32)(unsafe.Add(a, uint32(V+aK<<3)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aL * 1000
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	X = 1
	Y = V
	Z = aM<<(uint(X)%32) | X
	goto C
r:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	C = ax + i&65535<<3
	aS = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	aT = int64(*(*uint32)(unsafe.Add(a, uint32(C+4))))
	h = aS<<32 | aT
	goto f
s:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aU = int64(*(*int32)(unsafe.Add(a, uint32(ay+s<<2))))
	h = aU
	goto f
u:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	v = t
	f = aA + aB
	J = aC
	K = 1
	goto v
w:
	if 0&R != 0 {
		d = f
		goto b
	}
	if 1&w != 0 {
		d = f
		goto b
	}
	d = g
	goto b
x:
	d = g
	goto b
y:
	d = g
	goto b
z:
	S = f
	goto A
}
func Fn24185(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, d, e, k, l, n, o, p, q, r, f, s, t, c, u int32
	var v, w, x, g, y, h, i, z, A, B, C, D, E, F, G, H int32
	var I int32
	_, _, _, _, _, _ = p, s, w, z, F, H
	j = m.G0
	b = j - 80
	m.G0 = b
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if d&1 != 0 {
		goto c
	}
	e = d & 30
d:
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(e)
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+52))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(n)
	p = Fn26695(m, l1, b+12, 0, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24309316
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+272))
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, c, b+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	g = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	if h < g {
		goto f
	}
	i = h >> 5
g:
	z = Fn26753(m, l1, b+12, g, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+52))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+78)) = uint16(D)
	F = Fn26695(m, l1, b+78, 0, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn26714(m, b+12)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.G0 = b + 80
	return
c:
	e = 2
	goto d
a:
	return
e:
	s = Fn26708(m, b+12, f+4, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	i = y
	goto g
}
func Fn24324(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, S, j, T, t, f, g, u, U, k, h, l, v, w, x, c int32
	var V, y, W, n, o, z, A, p, B, q, C, D, E, F, G, d int32
	var H, b, I, J, X, K, Y, L, r, Z, s, N, O, aa, P, ab int32
	var ac, Q, ad, R, i int32
	e = 0
	S = m.G0
	j = S - 16
	m.G0 = j
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if t < e {
		goto e
	}
	f = t >> 5
f:
	g = 5
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if u&1 != 0 {
		d = 255
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_extend16_s(u)
	if k < 0 {
		goto g
	}
	h = k >> 5
h:
	if e < h {
		goto i
	}
	l = h
j:
	v = h - l
	if f < v {
		goto k
	}
	w = v
l:
	x = 0
	if x <= f {
		goto m
	}
	c = x
n:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	y = 23929682
	W = base.B2i32(c < g)
	n = base.B2i32(g < c) - W
	if c < g {
		goto o
	}
	o = g
p:
	if o <= 0 {
		d = n
		goto a
	}
	if k&2 != 0 {
		goto q
	}
	z = V
r:
	A = l<<1 + z
	if A == y {
		d = n
		goto a
	}
	p = A
	B = o + 1
	q = y
s:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if C == D {
		goto t
	}
	d = int32(uint32(C-D)>>15) | 1
a:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 23929682
	if base.I32_extend8_s(d) == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if H == 0 {
		i = e
		goto b
	}
	b = H
u:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if I&1 != 0 {
		goto v
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if K&1 != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = base.I32_extend16_s(I)
	if L < 0 {
		goto w
	}
	r = L >> 5
x:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = base.I32_extend16_s(K)
	if s < 0 {
		goto y
	}
	N = s >> 5
z:
	if r != N {
		goto c
	}
	O = b + 4
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if s&2 != 0 {
		goto A
	}
	P = aa
B:
	ab = *(*int32)(unsafe.Add(a, uint32(O)+16))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(O)+4)))
	if ac&2 != 0 {
		goto C
	}
	Q = ab
D:
	ad = Fn28009(m, Q, P, r<<1)
	a = m.M
	if ad == 0 {
		goto d
	}
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if R != 0 {
		b = R
		goto u
	}
	i = 0
b:
	m.G0 = j + 16
	return i
e:
	f = T
	goto f
g:
	h = U
	goto h
i:
	l = e
	goto j
k:
	w = f
	goto l
m:
	c = w
	goto n
o:
	o = c
	goto p
q:
	z = l1 + 6
	goto r
t:
	E = 2
	F = 1
	G = B - F
	if F < G {
		p = p + E
		B = G
		q = q + E
		goto s
	}
	d = n
	goto a
d:
	i = 1
	goto b
v:
	J = 1
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if X&J != 0 {
		i = J
		goto b
	}
	goto c
w:
	r = Y
	goto x
y:
	N = Z
	goto z
A:
	P = l1 + 6
	goto B
C:
	Q = b + 10
	goto D
}
func Fn24373(m *base.Module, l0 int32) {
	a := m.M
	var q, k, r, l, s, b, t, u, e, v, w, c, f, x, g, h int32
	var i, n, o, y, d, z, A, B, p, C, D, E, j, F, G, H int32
	var I, J int32
	q = m.G0
	k = q - 32
	m.G0 = k
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < r {
		goto b
	}
	l = Fn25472(m, 164)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if l == 0 {
		goto f
	}
	b = Fn24359(m, l, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if u != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	m.T0[I].(func(*base.Module, int32))(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = k + 32
	return
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto b
g:
	e = Fn26417(m, 8711367, 8429957, 8996556, 16664, b+124, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	if 0 < w {
		goto c
	}
	c = 0
	if e == c {
		g = c
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		g = c
		goto e
	}
	x = Fn26403(m, f)
	a = m.M
	g = x + f
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+136))
	i = -1
	if h == 0 {
		d = i
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if n == 0 {
		d = i
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if o < 0 {
		d = i
		goto d
	}
	y = Fn26403(m, n)
	a = m.M
	d = o - y
d:
	Fn24370(m, c, g, d, b, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < A {
		goto c
	}
	Fn24990(m, 31, 16665)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = Fn25472(m, 56)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if p == 0 {
		goto c
	}
	D = Fn25608(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = Fn24375(m, p, D, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = G + 1
	*(*int32)(unsafe.Add(a, _consts[200])) = j
	goto b
}
func Fn24475(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, p, q, b, r, f, s, d, g, h, t, u, e, v, i int32
	var w, j, k, x, y, z, A, l, B, C, n, D, E, F, G, H int32
	var I, J int32
	_, _, _ = x, z, I
	o = m.G0
	c = o - 144
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < p {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 23935368
	b = c + 80
	r = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	f = *(*int32)(unsafe.Add(a, uint32(c+76)))
	if f == 0 {
		goto d
	}
	d = Fn26959(m, f)
	a = m.M
	g = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if d <= 1023 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	h = g | -32
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 1
g:
	t = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	e = Fn26707(m, c+12, u+900)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if j < i {
		goto h
	}
	k = j >> 5
i:
	x = Fn26753(m, b, e, i, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn26714(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = Fn25472(m, 96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l == 0 {
		goto j
	}
	n = Fn24270(m, l, l0, b, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 0 {
		goto k
	}
	F = Fn24274(m, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn24939(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	I = Fn26714(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	m.G0 = c + 144
	return
d:
	s = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(s)
	goto g
e:
	h = g&31 | d<<5
	goto f
a:
	return
h:
	k = w
	goto i
j:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < C {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = n
	goto b
}
func Fn24476(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, p, q, b, r, f, s, d, g, h, t, u, e, v, i int32
	var w, j, k, x, y, z, A, l, B, C, n, D, E, F, G, H int32
	var I, J int32
	_, _, _ = x, z, I
	o = m.G0
	c = o - 144
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < p {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 23935380
	b = c + 80
	r = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	f = *(*int32)(unsafe.Add(a, uint32(c+76)))
	if f == 0 {
		goto d
	}
	d = Fn26959(m, f)
	a = m.M
	g = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if d <= 1023 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	h = g | -32
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 1
g:
	t = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	e = Fn26707(m, c+12, u+964)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if j < i {
		goto h
	}
	k = j >> 5
i:
	x = Fn26753(m, b, e, i, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn26714(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = Fn25472(m, 96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l == 0 {
		goto j
	}
	n = Fn24270(m, l, l0, b, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 0 {
		goto k
	}
	F = Fn24274(m, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn24939(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	I = Fn26714(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	m.G0 = c + 144
	return
d:
	s = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(s)
	goto g
e:
	h = g&31 | d<<5
	goto f
a:
	return
h:
	k = w
	goto i
j:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < C {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = n
	goto b
}
func Fn24574(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, k, c, l, b, n, o, g, p, q, i, d, r, s, t, u int32
	var v, w, x, y, z, A, e int32
	var h, j int64
	_ = v
	f = 0
	k = m.G0
	c = k - 96
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f < l {
		e = f
		goto b
	}
	b = Fn25472(m, 152)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309032
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if p == 0 {
		goto d
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = j
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 24309316
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i <= 0 {
		goto e
	}
f:
	v = Fn26714(m, c+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if x <= 0 {
		goto g
	}
	y = Fn26607(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn24939(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = f
b:
	m.G0 = c + 96
	return e
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	e = f
	goto b
d:
	e = b
	goto b
e:
	d = c + 12
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = i
	r = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn27041(m, s, 0, 16603, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto f
g:
	e = b
	goto b
}
func Fn24702(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, z, e, i, A, j, B, b, k, l, c, C, n, o, p int32
	var q, f, g, D, r, E, s, t, u, v, w int32
	var x, y int64
	d = 0
	if l1 <= d {
		return 0
	}
	h = l1 - 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if e < 0 {
		i = z
	} else {
		i = e >> 5
	}
	if uint32(h) < uint32(i) {
		A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if e&2 != 0 {
			j = l0 + 6
		} else {
			j = A
		}
		B = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1+j))))
		b = B
	} else {
		b = 65535
	}
	if uint32(b) <= 127 {
		k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))))
		if k == 255 {
			l = 38
		} else {
			l = k
		}
		c = base.I32_extend8_s(l)
	} else {
		c = 38
	}
	if c != 38 {
		C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
		o = base.I32_extend16_s(n)
		if o < 0 {
			p = C
		} else {
			p = o >> 5
		}
		q = 2
		f = l1<<1 - 4
		g = d
		for {
			if uint32(g+(l1-q)) < uint32(p) {
				D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				if n&q != 0 {
					r = l0 + 6
				} else {
					r = D
				}
				E = int32(*(*uint16)(unsafe.Add(a, uint32(r+f))))
				s = E
			} else {
				s = 65535
			}
			t = g - 1
			if s&65535 == b {
				f = f - 2
				g = t
				continue
			}
			break
			break
		}
		u = 0
		if c != 38 {
			x = int64(1) << (uint(base.I64_extend_i32_u(c)) % 64)
			y = 0
			v = base.B2i32(x&17187585530 != y) | base.B2i32(u-t < 3)&base.B2i32(x&503840772 != y)
		} else {
			v = u
		}
		w = base.B2i32(v == 0)
	} else {
		w = d
	}
	return w
}
func Fn24746(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, J, av, K, L, N, g, h, aw, z, O, ax, P, A, ay, B int32
	var C, az, D, Q, d, R, S, T, i, U, t, V, b, W, aA, E int32
	var F, aB, G, j, X, o, c, Y, aC, aD, Z, aE, aF, aG, p, q int32
	var aa, ab, e, u, ac, ad, ae, aH, af, aI, aJ, H, ag, ah, ai, aK int32
	var aj, aL, aM, v, k, aN, ak, aO, aP, aQ, r, s, al, am, f, w int32
	var an, ao, ap, aR, aq, aS, aT, I, ar, as, at, aU, au, aV, aW, x int32
	var l, n int32
	y = 0
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if J&1 != 0 {
		n = y
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = base.I32_extend16_s(J)
	if K < 0 {
		goto o
	}
	L = K >> 5
p:
	if L == 0 {
		n = y
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if N == g {
		n = y
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	z = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if z < 0 {
		goto q
	}
	O = z >> 5
r:
	if uint32(O) <= uint32(g) {
		t = 65535
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if z&2 != 0 {
		goto s
	}
	P = ax
t:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1+P))))
	if A&64512 != 55296 {
		t = A
		goto j
	}
	if N <= g+1 {
		t = A
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if B < 0 {
		goto u
	}
	C = B >> 5
v:
	if uint32(C) <= uint32(g) {
		i = 65535
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if B&2 != 0 {
		goto w
	}
	D = az
x:
	Q = D + g<<1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if d&63488 != 55296 {
		i = d
		goto a
	}
	if d&1024 == 0 {
		goto y
	}
	if g <= 0 {
		i = d
		goto a
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(Q-2))))
	if T&64512 != 55296 {
		i = d
		goto a
	}
	i = d + T<<10 - 56613888
a:
	U = i
z:
	b = U
A:
	W = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if E < W {
		goto B
	}
	F = E >> 5
C:
	if uint32(F) <= uint32(W) {
		o = 65535
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if E&2 != 0 {
		goto D
	}
	G = aB
E:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(G+0))))
	if j&63488 != 55296 {
		o = j
		goto e
	}
	if j&1024 == 0 {
		goto F
	}
	o = j
e:
	c = o
G:
	Y = base.B2i32(b == c)
	if b == c {
		n = Y
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if aC&1 == 0 {
		n = Y
		goto b
	}
	if uint32(b) <= 55295 {
		goto H
	}
	if uint32(b) <= 65535 {
		goto I
	}
	if 1114111 < uint32(b) {
		p = 3596
		goto f
	}
	if 919551 < uint32(b) {
		p = 13540
		goto f
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[32]))))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+aF<<1)+uint32(_consts[33]))))
	p = b&31 + aG<<2
f:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[33]))))
	if q&8 == 0 {
		goto J
	}
	aa = int32(uint32(q)>>3) & 8190
	ab = int32(*(*int16)(unsafe.Add(a, uint32(aa)+uint32(_consts[202]))))
	if 0 <= ab {
		goto k
	}
	if b == 73 {
		goto K
	}
	if b != 304 {
		goto k
	}
	k = 105
c:
	if uint32(c) <= 55295 {
		goto L
	}
	if uint32(c) <= 65535 {
		goto M
	}
	if 1114111 < uint32(c) {
		r = 3596
		goto g
	}
	if 919551 < uint32(c) {
		r = 13540
		goto g
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[32]))))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+aP<<1)+uint32(_consts[33]))))
	r = c&31 + aQ<<2
g:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[33]))))
	if s&8 == 0 {
		goto N
	}
	al = int32(uint32(s)>>3) & 8190
	am = int32(*(*int16)(unsafe.Add(a, uint32(al)+uint32(_consts[202]))))
	if 0 <= am {
		goto l
	}
	if c == 73 {
		goto O
	}
	if c != 304 {
		goto l
	}
	l = 105
d:
	n = base.B2i32(k == l)
b:
	return n
o:
	L = av
	goto p
j:
	if t&63488 == 55296 {
		goto P
	}
	V = t
Q:
	b = V
	goto A
q:
	O = aw
	goto r
s:
	P = h + 6
	goto t
u:
	C = ay
	goto v
w:
	D = h + 6
	goto x
y:
	R = g + 1
	if R == C {
		i = d
		goto a
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(D+R<<1))))
	if S&64512 != 56320 {
		i = d
		goto a
	}
	U = d<<10 + S - 56613888
	goto z
P:
	V = -1
	goto Q
B:
	F = aA
	goto C
D:
	G = l1 + 6
	goto E
F:
	if 1 == F {
		o = j
		goto e
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(G+2))))
	if X&64512 != 56320 {
		o = j
		goto e
	}
	c = j<<10 + X - 56613888
	goto G
h:
	k = v
	goto c
H:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[33]))))
	p = b&31 + aD<<2
	goto f
I:
	if uint32(b) < 56320 {
		goto R
	}
	Z = 0
S:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+Z)+uint32(_consts[33]))))
	p = b&31 + aE<<2
	goto f
R:
	Z = 640
	goto S
J:
	if q&2 == 0 {
		v = b
		goto h
	}
	k = b + base.I32_extend16_s(q)>>7
	goto c
k:
	e = ab & 65535
	if e&512 != 0 {
		v = b
		goto h
	}
	u = aa + 24077218
	if e&16 != 0 {
		goto T
	}
	ac = 0
U:
	if ac == 0 {
		goto V
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[203]))))
	ae = 0
	if e&256 == ae {
		goto W
	}
	af = u + ad<<2
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(af)+2)))
	H = aI<<16 | aJ
X:
	if e&1024 != 0 {
		goto Y
	}
	ag = H
Z:
	k = ag + b
	goto c
K:
	k = 305
	goto c
m:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(ah)%32))^int64(int32(-1)))&e)+uint32(_consts[203]))))
	if e&256 == 0 {
		goto aa
	}
	aj = u + ai<<2
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+2)))
	v = aL<<16 | aM
	goto h
ab:
	if e&1 == 0 {
		v = b
		goto h
	}
	ah = 0
	goto m
T:
	ac = q & 2
	goto U
V:
	if e&2 == 0 {
		goto ab
	}
	ah = 1
	goto m
W:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(u+ad<<1))))
	H = aH
	goto X
Y:
	ag = ae - H
	goto Z
aa:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(u+ai<<1))))
	k = aK
	goto c
i:
	l = x
	goto d
L:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[33]))))
	r = c&31 + aN<<2
	goto g
M:
	if uint32(c) < 56320 {
		goto ac
	}
	ak = 0
ad:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+ak)+uint32(_consts[33]))))
	r = c&31 + aO<<2
	goto g
ac:
	ak = 640
	goto ad
N:
	if s&2 == 0 {
		x = c
		goto i
	}
	l = c + base.I32_extend16_s(s)>>7
	goto d
l:
	f = am & 65535
	if f&512 != 0 {
		x = c
		goto i
	}
	w = al + 24077218
	if f&16 != 0 {
		goto ae
	}
	an = 0
af:
	if an == 0 {
		goto ag
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f&15)+uint32(_consts[203]))))
	ap = 0
	if f&256 == ap {
		goto ah
	}
	aq = w + ao<<2
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+2)))
	I = aS<<16 | aT
ai:
	if f&1024 != 0 {
		goto aj
	}
	ar = I
ak:
	l = ar + c
	goto d
O:
	l = 305
	goto d
n:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(as)%32))^int64(int32(-1)))&f)+uint32(_consts[203]))))
	if f&256 == 0 {
		goto al
	}
	au = w + at<<2
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(au)+2)))
	x = aV<<16 | aW
	goto i
am:
	if f&1 == 0 {
		x = c
		goto i
	}
	as = 0
	goto n
ae:
	an = s & 2
	goto af
ag:
	if f&2 == 0 {
		goto am
	}
	as = 1
	goto n
ah:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(w+ao<<1))))
	I = aR
	goto ai
aj:
	ar = ap - I
	goto ak
al:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(w+at<<1))))
	l = aU
	goto d
}
func Fn24885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, t, u, v, k, w, f, l, x, g, h, n, b, y, o, p int32
	var q, c, d, r, s, z, A, B, i, j int32
	e = Fn26747(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < u {
		i = 23941876
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = Fn26443(m, v, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k != 0 {
		i = k
		goto b
	}
	f = 0
d:
	l = f + 2
	x = int32(*(*uint16)(unsafe.Add(a, uint32(e+f))))
	if x != 0 {
		f = l
		goto d
	}
	g = (l - 2) >> 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if g < 2000-n {
		goto e
	}
	if 2000 <= g {
		goto f
	}
	b = Fn25472(m, 4008)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	p = b
	q = o
h:
	c = p + q<<1 + 8
	d = 0
i:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(e+d))))
	*(*uint16)(unsafe.Add(a, uint32(c+d))) = uint16(r)
	if r != 0 {
		d = d + 2
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = g + z + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn26445(m, A, c, c, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = c
b:
	j = i
c:
	return j
a:
	return 0
e:
	p = h
	q = n
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	j = 23941876
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	j = 23941876
	goto c
}
func Fn25173(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, q, d, b, r, s, t, g, l, u, e, v, w, x, h, y int32
	var c, z, A, n, B, C, D, E, F, G, H, I, J, K, o, L int32
	var i, p, N, O, P int32
	var j, k int64
	_, _ = r, O
	f = 0
	q = m.G0
	d = q - 160
	m.G0 = d
	b = d + 8
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d + 60
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309032
	r = Fn26631(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if t <= 0 {
		goto c
	}
	g = f
	l = f
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	e = *(*int32)(unsafe.Add(a, uint32(u+g)))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+60))
	m.T0[w].(func(*base.Module, int32, int32))(m, e, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if h == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if y != 24309032 {
		goto f
	}
	Fn26636(m, b, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	Fn26627(m, l1, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if K != 1 {
		i = 0
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if o == 0 {
		i = 1
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i = base.B2i32(L == 0)
d:
	if i == 0 {
		goto c
	}
	p = l + 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if p < N {
		g = g + 4
		l = p
		goto e
	}
c:
	O = Fn26607(m, b)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		m.G0 = d + 160
		return
	}
a:
	return
f:
	c = Fn25472(m, 152)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 52
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309032
	n = *(*int32)(unsafe.Add(a, uint32(e)+68))
	B = *(*int32)(unsafe.Add(a, uint32(n)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	m.T0[C].(func(*base.Module, int32, int32))(m, n+4, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn26636(m, b, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn26607(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn24939(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, r, s, d, t, j, e, f, g, k, u, l, v, w, x, b int32
	var y, z, n, h, i, o, p, A, q, B int32
	c = 0
	r = m.G0
	m.G0 = r - 32
	s = m.G0
	if s < c {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if t <= 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e = d
	f = c
	g = c
	k = c
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = j
	if j == e {
		q = g
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	l = *(*int32)(unsafe.Add(a, uint32(u+f)))
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+44))
	m.T0[w].(func(*base.Module, int32, int32, int32, int32))(m, l, l1, l2, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	if l3 == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = n
	h = n
	i = z
a:
	o = g - e + i
	p = k + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if p < A {
		e = h
		f = f + 4
		g = o
		k = p
		goto d
	}
	q = o
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = d + q
h:
	B = m.G0
	m.G0 = B + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = d
	goto h
f:
	return
g:
	b = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b != y {
		*(*int32)(unsafe.Add(a, uint32(l2)+8)) = b
		h = b
		i = b
		goto a
	}
	h = b
	i = b
	goto a
}
func Fn25415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var a, j, b, f, k, l, g, h, i, n, d, o, e, p, q, r int32
	var s int32
	a = l1
	j = m.G0
	b = j - 16
	m.G0 = b
	f = 1
	if uint32(a) <= 127 {
		goto a
	}
	if uint32(a) <= 2047 {
		goto b
	}
	if uint32(a) <= 65535 {
		goto c
	}
	l = int32(uint32(a)>>12)&63 | 128
	*(*uint8)(unsafe.Add(c, uint32(b)+13)) = uint8(l)
	g = b + 14
	h = int32(uint32(a)>>18) | -16
	i = 3
d:
	n = int32(uint32(a)>>6)&63 | 128
	*(*uint8)(unsafe.Add(c, uint32(g))) = uint8(n)
	*(*uint8)(unsafe.Add(c, uint32(b)+12)) = uint8(h)
	d = i
e:
	o = a&63 | 128
	*(*uint8)(unsafe.Add(c, uint32(b+12+d))) = uint8(o)
	e = d + 1
f:
	if l3 != 0 {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(c, uint32(l2)))
	r = *(*int32)(unsafe.Add(c, uint32(q)+8))
	m.T0[r].(func(*base.Module, int32, int32, int32))(m, l2, b+12, e)
	c = m.M
	s = m.ExcPending
	if s != 0 {
		goto i
	}
	m.G0 = b + 16
	return
a:
	*(*uint8)(unsafe.Add(c, uint32(b)+12)) = uint8(a)
	e = f
	goto f
b:
	k = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(c, uint32(b)+12)) = uint8(k)
	d = f
	goto e
c:
	g = b + 13
	h = int32(uint32(a)>>12) | -32
	i = 2
	goto d
g:
	Fn25487(m, l3, l0, e)
	c = m.M
	p = m.ExcPending
	if p == 0 {
		goto h
	}
i:
	return
}
func Fn25445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, o, h, p, q, r, c, f, i, b, d, s, t, u, v, j int32
	var e, w, x, k, l, n, y int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(o+l1<<3)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = r + l3
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f < c {
		goto c
	}
	k = f
	l = g
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if l3 == 0 {
		goto a
	}
	n = h >> 31
	base.MemoryCopy(m, l+(k-c), q+(h^n-n)+l2+1, l3)
a:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	return y
c:
	i = f
e:
	b = i << 1
	if b <= c {
		i = b
		goto e
	}
	d = Fn25472(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if d == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e != 0 {
		goto g
	}
h:
	Fn25474(m, j)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
		k = b
		l = d
		goto d
	}
b:
	return 0
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn25474(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	return v
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	base.MemoryCopy(m, d+(b-e), j+(w-e), e)
	goto h
}
func Fn25671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, p, q, c, b, r, e, s, i, j, f, g, k, l, t, u int32
	var v, w, x, h, n, y, d int32
	o = l3
	p = l4
	q = *(*int32)(unsafe.Add(a, uint32(l5)))
	if q <= 0 {
		goto d
	}
e:
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r <= c {
		goto f
	}
	h = c
	n = b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = h + 1
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	d = y + h<<4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+10)) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	goto e
f:
	if c <= 0 {
		goto a
	}
	e = Fn25472(m, c<<5)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c < j {
		goto h
	}
	f = j
i:
	g = c << 1
	if f < g {
		goto j
	}
	k = g
k:
	l = k << 4
	if l != 0 {
		goto l
	}
m:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if t != 0 {
		goto n
	}
c:
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	w = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	h = x
	n = w
	goto g
b:
	return
h:
	f = c
	goto i
j:
	k = f
	goto k
l:
	base.MemoryCopy(m, e, i, l)
	goto m
n:
	Fn25474(m, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn25695(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, C, c, D, E, F, G, H, I, J, K, r, s, L, b, N int32
	var O, P, t, e, Q, R, S, T, U, V, W, n, j, X, p, Y int32
	var f, Z, aa, u, g, ab, ac, h, ad, ae, af, ag, ah, ai, o, aj int32
	var d, v, w, ak, al, am, an, x, y, z, A, B, ao, k, q, l int32
	i = 0
	C = m.G0
	c = C - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	D = *(*int32)(unsafe.Add(a, _consts[204]))
	if D == 2 {
		goto g
	}
	E = Fn26563(m, 25708484)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 0 {
		goto g
	}
	G = Fn25688(m, c+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[206])) = G
	Fn26192(m, 15, 17567)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[205])) = J
	Fn26564(m, 25708484)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
h:
	s = *(*int32)(unsafe.Add(a, _consts[206]))
	if s != 0 {
		goto j
	}
	b = 0
k:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < N {
		l = i
		goto c
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if l0 < O {
		l = i
		goto c
	}
	if uint32(l0) <= 65535 {
		goto l
	}
m:
	if l0&-1024 != 55296 {
		goto n
	}
	p = 1
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	if uint32(p) < uint32(Y) {
		d = p
		goto d
	}
	f = p
o:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+30)))
	if uint32(Z) <= uint32(f) {
		k = 0
		goto a
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	if uint32(aa) <= uint32(f) {
		d = f
		goto d
	}
	u = f & 6
	if 3 <= uint32(u) {
		goto p
	}
	q = int32(uint32(u) >> 1)
i:
	l = q
c:
	m.G0 = c + 16
	return l
g:
	r = *(*int32)(unsafe.Add(a, _consts[205]))
	if r <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	goto h
b:
	return 0
j:
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	b = L
	goto k
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+40))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(l0)>>8)))))
	if t == 0 {
		l = i
		goto c
	}
	if int32(1)<<(uint(int32(uint32(l0)>>5)&7)%32)&t == 0 {
		l = i
		goto c
	}
	goto m
a:
	q = k
	goto i
d:
	v = 0
	w = d & 65535
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if uint32(w) <= uint32(ak) {
		k = v
		goto a
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if w == al|1 {
		k = v
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+36))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	if uint32(d&65535) < uint32(x) {
		goto q
	}
	y = an + (d - x)
r:
	z = am + y&65534
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	B = int32(uint32(A) >> 8)
	if A&128 == 0 {
		k = B
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(z-1))))
	k = ao<<8 | B
	goto a
n:
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(l0) <= 65535 {
		goto s
	}
	if uint32(l0) <= 1114111 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = W - 1
e:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(Q+n<<1))))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	if uint32(j) < uint32(X) {
		d = j
		goto d
	}
	if uint32(j) < 64512 {
		f = j
		goto o
	}
	q = int32(uint32(j)>>1) & 255 * 257
	goto i
s:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R+int32(uint32(l0)>>5)&134217726))))
	n = S + l0&63
	goto e
t:
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if !(T <= l0) {
		V = Fn26383(m, e, l0)
		a = m.M
		n = V
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = U - 2
	goto e
p:
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	h = l0 + int32(uint32(f)>>3) - ac
	if uint32(h) <= 65535 {
		goto u
	}
	if uint32(h) <= 1114111 {
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	o = ai - 1
f:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ab+o<<1))))
	d = aj
	goto d
u:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad+int32(uint32(h)>>5)&134217726))))
	o = ae + h&63
	goto f
v:
	af = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if !(af <= h) {
		ah = Fn26383(m, g, h)
		a = m.M
		o = ah
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	o = ag - 2
	goto f
q:
	y = d
	goto r
}
func Fn25888(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, b, n, o, d, p, q, e, f, r, s, t, u, v, h int32
	var y, g, i, w, x, j, z, k int32
	_ = y
	l = 0
	c = l0 + 24
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = c + b<<2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if l1 < o {
		k = l
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		p = c + d<<2
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		if q < l1 {
			k = l
		} else {
			if l1 == o {
				*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
				j = n
			} else {
				if l1 != q {
					if b != d {
						e = b
						f = d
						for {
							if f < e {
								r = 128
							} else {
								r = 0
							}
							s = 2
							t = base.I32_div_s(e+f+r, s)
							u = 127
							v = t & u
							h = *(*int32)(unsafe.Add(a, uint32(c+v<<(uint(s)%32))))
							y = base.B2i32(l1 < h)
							if l1 < h {
								g = e
							} else {
								g = (t + 1) & u
							}
							if l1 < h {
								i = v
							} else {
								i = f
							}
							if g != i {
								e = g
								f = i
								continue
							}
							break
							break
						}
						w = g
					} else {
						w = b
					}
					x = (w - 1) & 127
					*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
					j = c + x<<2
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
					j = p
				}
			}
			z = *(*int32)(unsafe.Add(a, uint32(j)))
			*(*int32)(unsafe.Add(a, uint32(l0)+16)) = z
			k = 1
		}
	}
	return k
}
func Fn25964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, n, d, o, g, h, i, p, q, f, e, c, r, j, s, k int32
	var t, u, l, v, w, x, y, z int32
	_, _ = w, y
	b = Fn25933(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b))) = 24043152
	d = Fn26707(m, b+72, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+204)) = uint16(g)
	h = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = h
	*(*uint16)(unsafe.Add(a, uint32(b)+140)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	i = b + 136
	Fn26696(m, i)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if l3 == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = int32(*(*int16)(unsafe.Add(a, uint32(b)+76)))
	if f < 0 {
		goto d
	}
	e = f >> 5
e:
	if e == 0 {
		goto b
	}
	c = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if f&1 != 0 {
		goto f
	}
	if c&1 != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c < 0 {
		goto g
	}
	j = c >> 5
h:
	if e != j {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if c&2 != 0 {
		goto i
	}
	k = s
j:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if u&2 != 0 {
		goto k
	}
	l = t
l:
	v = Fn28009(m, l, k, e<<1)
	a = m.M
	if v == 0 {
		goto b
	}
c:
	w = Fn26720(m, i, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = Fn26720(m, b+200, d)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return
	}
a:
	return
d:
	e = q
	goto e
f:
	if c&1 == 0 {
		goto c
	}
	goto b
g:
	j = r
	goto h
i:
	k = l3 + 6
	goto j
k:
	l = d + 6
	goto l
}
func Fn26117(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, e, g, h, i, b, j, c int32
	d = 1
	if uint32(l0) <= 55295 {
		goto d
	}
	if uint32(l0) <= 65535 {
		goto e
	}
	if 1114111 < uint32(l0) {
		b = 4756
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[208]))))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+h<<1)+uint32(_consts[207]))))
	b = l0&31 + i<<2
a:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[207]))))
	if d<<(uint(j)%32)&28672 != 0 {
		goto f
	}
	if 22 < uint32(l0-9) {
		c = 0
		goto b
	}
	c = base.B2i32(uint32(l0-28) < 4294967282)
b:
	return c
d:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[207]))))
	b = l0&31 + f<<2
	goto a
e:
	if uint32(l0) < 56320 {
		goto g
	}
	e = 0
h:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+e)+uint32(_consts[207]))))
	b = l0&31 + g<<2
	goto a
g:
	e = 640
	goto h
f:
	if l0 == 160 {
		goto c
	}
	if l0 == 8239 {
		goto c
	}
	if l0 != 8199 {
		c = d
		goto b
	}
c:
	return 0
}
func Fn26334(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, o, c, f, g, d, p, e, h, q, i, r, j int32
	var s int32
	var t, u int64
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if k == 0 {
		goto b
	}
c:
	return
b:
	b = Fn25472(m, 48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	if b != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto c
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 65535
	*(*int32)(unsafe.Add(a, uint32(b))) = 65534
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(n)
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = o & 15
	if uint32(c) <= 8 {
		goto e
	}
	Fn25474(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	return
e:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(f)
	t = *(*int64)(unsafe.Add(a, _consts[209]))
	*(*int64)(unsafe.Add(a, uint32(b)+26)) = t
	u = *(*int64)(unsafe.Add(a, _consts[210]))
	*(*int64)(unsafe.Add(a, uint32(b)+33)) = u
	g = c * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	p = int32(*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[212]))))
	e = p << 7
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(e)
	h = b + 26
	q = Fn28022(m, h)
	a = m.M
	i = q + h
	r = c | 48
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(r)
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(i+f))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	return
}
func Fn26353(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, b, h, i, d, j, k, l, n, e, o, C, D, c, p int32
	var q, f, r, s, t, u, g, v, E, w, x, F, y, z, G int32
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < 0 {
		goto d
	}
	b = l0 + l1<<10
	h = *(*int32)(unsafe.Add(a, uint32(b)+644))
	if base.B2i32(h < 0)&base.B2i32(h&15728640 != 7340032) != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if base.B2i32(i < 0)&base.B2i32(i&15728640 != 7340032) != 0 {
		goto a
	}
	d = 0
e:
	j = d + b
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if base.B2i32(k < 0)&base.B2i32(k&15728640 != 7340032) != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if base.B2i32(l < 0)&base.B2i32(l&15728640 != 7340032) != 0 {
		goto a
	}
	n = d + 8
	if n != 1024 {
		d = n
		goto e
	}
	e = 0
f:
	o = *(*int32)(unsafe.Add(a, uint32(e+b)))
	if 0 <= o {
		goto g
	}
h:
	y = e + 4
	if y != 1024 {
		e = y
		goto f
	}
	z = 0
i:
	G = m.G0
	m.G0 = G + 32
	return z
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	z = 1
	goto i
g:
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < 0 {
		goto j
	}
	c = l0 + int32(uint32(o)>>24)<<10
	p = *(*int32)(unsafe.Add(a, uint32(c)+644))
	if base.B2i32(p < 0)&base.B2i32(p&15728640 != 7340032) != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if base.B2i32(q < 0)&base.B2i32(q&15728640 != 7340032) != 0 {
		goto b
	}
	f = 0
k:
	r = f + c
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s < 0)&base.B2i32(s&15728640 != 7340032) != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if base.B2i32(t < 0)&base.B2i32(t&15728640 != 7340032) != 0 {
		goto b
	}
	u = f + 8
	if u != 1024 {
		f = u
		goto k
	}
	g = 0
l:
	v = *(*int32)(unsafe.Add(a, uint32(g+c)))
	if 0 <= v {
		goto m
	}
c:
	w = g + 4
	if w != 1024 {
		g = w
		goto l
	}
	x = 0
n:
	F = m.G0
	m.G0 = F + 32
	if x != 0 {
		goto a
	}
	goto h
j:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	x = 1
	goto n
m:
	E = Fn26353(m, l0, int32(uint32(v)>>24))
	a = m.M
	if E != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn26618(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, w, x, o, d, h, p, i, y, z, A, B, j, C, k, b int32
	var D, q, r, e, s, l, E, f, g, t, c, u, v, F int32
	_ = E
	n = 0
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < n {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == 0 {
		goto c
	}
	i = o
d:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, i, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	v = A
f:
	F = m.G0
	m.G0 = F + 32
	return v
b:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if l1 <= 1114111 {
		goto h
	}
	u = 0
i:
	v = u
	goto f
c:
	d = l0
j:
	h = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if h == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if p == 0 {
		d = h + 4
		goto j
	}
	i = p
	goto d
e:
	return 0
h:
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if l1 < C {
		c = n
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b = k - 1
	if k < 2 {
		c = b
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(j+k<<2-8)))
	if D <= l1 {
		c = b
		goto a
	}
	q = int32(uint32(b) >> 1)
	if q == 0 {
		c = b
		goto a
	}
	r = 0
	e = q
	s = b
k:
	l = *(*int32)(unsafe.Add(a, uint32(j+e<<2)))
	E = base.B2i32(l1 < l)
	if l1 < l {
		goto l
	}
	f = e
m:
	if l1 < l {
		goto n
	}
	g = s
o:
	t = int32(uint32(f+g) >> 1)
	if f != t {
		r = f
		e = t
		s = g
		goto k
	}
	c = g
a:
	u = c & 1
	goto i
l:
	f = r
	goto m
n:
	g = e
	goto o
}
func Fn26622(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, E, F, g, s, t, i, u, G, v, w, x, y, h, j int32
	var H, d, k, l, I, J, K, b, L, z, N, n, o, O, p, c int32
	var A, e, B, C, D, P, f int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = 2
	E = base.I32_div_s(q, r)
	if r <= q {
		goto f
	}
g:
	h = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == h {
		f = h
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if H <= 0 {
		f = h
		goto a
	}
	d = 0
	k = j
h:
	l = 0
	if d < l {
		b = l
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if I <= d {
		b = l
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J+d<<2)))
	b = K
c:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if uint32(L) < 32 {
		goto d
	}
	z = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if n < z {
		goto i
	}
	o = n >> 5
j:
	if uint32(o) <= uint32(z) {
		e = 65535
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if n&2 != 0 {
		goto k
	}
	p = O
l:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(p+0))))
	if c&63488 != 55296 {
		e = c
		goto b
	}
	if c&1024 == 0 {
		goto m
	}
	e = c
b:
	B = e
n:
	if l1 != B&255 {
		goto d
	}
	return 1
a:
	return f
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = F
	s = E
o:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	i = 255
	u = t & i
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	v = G - 1
	w = v & i
	if uint32(t^v) <= uint32(i) {
		goto p
	}
	x = 1
	if uint32(u) <= uint32(l1) {
		f = x
		goto a
	}
	if uint32(l1) <= uint32(w) {
		f = x
		goto a
	}
e:
	y = s - 1
	if y != 0 {
		g = g + 8
		s = y
		goto o
	}
	goto g
p:
	if uint32(l1) < uint32(u) {
		goto e
	}
	if uint32(w) < uint32(l1) {
		goto e
	}
	return 1
q:
	f = h
	goto a
d:
	C = d + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	P = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if C < P {
		d = C
		k = D
		goto h
	}
	goto q
i:
	o = N
	goto j
k:
	p = b + 6
	goto l
m:
	if 1 == o {
		e = c
		goto b
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(p+2))))
	if A&64512 != 56320 {
		e = c
		goto b
	}
	B = c<<10 + A - 56613888
	goto n
}
func Fn26684(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, a, i, j, c, e, k, t, f, l, n, o, d, g, u, p int32
	var q, r, v, s, w int32
	h = l1
	a = 0
c:
	i = l0 + a
	j = i - 1
	c = h
a:
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if e != 32 {
		goto d
	}
	k = c + 1
	if a == 0 {
		c = k
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if t == 32 {
		c = k
		goto a
	}
e:
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(e)
	f = 1
	l = a | f
	n = l0 + l
	o = n - f
	d = c + f
f:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if g != 32 {
		goto g
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if u == 32 {
		d = d + 1
		goto f
	}
h:
	if a == 126 {
		goto i
	}
	*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(g)
	h = d + 1
	a = a + 2
	goto c
j:
	if r != 0 {
		goto k
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	s = p - base.B2i32(v == 32)
l:
	w = 0
	*(*uint8)(unsafe.Add(b, uint32(s+l0))) = uint8(w)
	return 1
b:
	goto j
d:
	if e != 0 {
		goto e
	}
	p = a
	q = j
	r = base.B2i32(a == 0)
	goto b
g:
	if g != 0 {
		goto h
	}
	p = l
	q = o
	r = 0
	goto b
i:
	return 0
k:
	s = 0
	goto l
}
func Fn27142(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, n, e, d, o, g, b, h, z, i, p, A, q, r, s, B int32
	var j, f, k, t, C, u, v, D, E, w, x, y, F, l int32
	c = 0
	if l0 == c {
		l = c
		goto a
	}
	n = l1 * 20
	e = Fn28044(m, n)
	a = m.M
	if e == 0 {
		l = c
		goto a
	}
	d = c
	o = n
	g = c
d:
	b = d + e
	h = l0 + d
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b+16))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b+12))) = i
	p = 8
	A = *(*int32)(unsafe.Add(a, uint32(h+p)))
	*(*int32)(unsafe.Add(a, uint32(b+p))) = A
	q = 4
	r = h + q
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	B = Fn28022(m, s)
	a = m.M
	j = B + 1
	f = Fn28044(m, j)
	a = m.M
	if f == i {
		goto b
	}
	if j == 0 {
		goto b
	}
	base.MemoryCopy(m, f, s, j)
b:
	*(*int32)(unsafe.Add(a, uint32(b+q))) = f
	if f == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	E = Fn28022(m, D)
	a = m.M
	w = 1
	x = E + o + w
	y = g + w
	if l1 != y {
		d = d + 20
		o = x
		g = y
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F + x
	l = e
a:
	return l
e:
	if d != 0 {
		goto f
	}
c:
	Fn28045(m, e)
	a = m.M
	return 0
f:
	k = b - 16
	t = g + 1
g:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn28045(m, C)
	a = m.M
	u = 1
	v = t - u
	if u < v {
		k = k - 20
		t = v
		goto g
	}
	goto c
	goto c
}
func Fn27461(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, d, l, e, f, n, g, o, p, h, i, j, q, r, s int32
	var t int32
	var c int64
	b = 0
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k & 67108863
	d = 4
	l = *(*int32)(unsafe.Add(a, uint32(l1+3)))
	*(*int32)(unsafe.Add(a, uint32(l0+d))) = int32(uint32(l)>>2) & 67108611
	e = 8
	f = 6
	n = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	*(*int32)(unsafe.Add(a, uint32(l0+e))) = int32(uint32(n)>>(uint(d)%32)) & 67092735
	g = 12
	o = *(*int32)(unsafe.Add(a, uint32(l1+9)))
	*(*int32)(unsafe.Add(a, uint32(l0+g))) = int32(uint32(o)>>(uint(f)%32)) & 66076671
	p = *(*int32)(unsafe.Add(a, uint32(l1+g)))
	h = 20
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0+h))) = c
	i = 28
	*(*int64)(unsafe.Add(a, uint32(l0+i))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = b
	j = 16
	*(*int32)(unsafe.Add(a, uint32(l0+j))) = int32(uint32(p)>>(uint(e)%32)) & 1048575
	q = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1+i)))
	*(*uint8)(unsafe.Add(a, uint32(l0+80))) = uint8(b)
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = t
	return b
}
func Fn27709(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, g, s, t, d, u, e, h, v, w, b, i, j, x, y int32
	var k, l, z, n, A, B, o, p, C, f, c, D int32
	var E, F int64
	_ = A
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto g
	}
	g = -1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if s != 0 {
		f = g
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if t == 3 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if u != 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		goto c
	}
	v = Fn27709(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	if 0 <= v {
		goto c
	}
	b = l0 + 12
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		goto j
	}
	j = Fn27692(m, i)
	a = m.M
	if b == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = y
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
e:
	c = -1
a:
	D = m.G0
	m.G0 = D + 32
	return c
g:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = f
	goto a
h:
	d = l0 + 12
	if d != 0 {
		goto l
	}
m:
	c = -1
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 23
	goto m
f:
	o = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+52)) = uint16(o)
	p = l0 + 12
	if p != 0 {
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C + 1
	f = o
	goto b
i:
	E = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if E&64 != 0 {
		goto f
	}
	e = l0 + 12
	if e != 0 {
		goto p
	}
q:
	c = -1
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 29
	goto q
c:
	l = 0
	F = Fn27676(m, l0, l, 0, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if 0 <= F {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		f = g
		goto b
	}
	A = Fn27677(m, n)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		c = -1
		goto a
	}
d:
	return 0
j:
	if b == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 18
	k = 0
	goto k
n:
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	goto o
}
func Fn27740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, y, z, A, B, C, b, p, D, t, E, u, U, l, q, c int32
	var r, d, F, n, v, V, w, x, s, W, X, G, Y, o, g, h int32
	var H, I, J, e, f, i, K, L, N, O, P, Q, R, j, S, T int32
	var Z, aa int32
	_ = V
	k = l1
	if k != 0 {
		goto f
	}
g:
	return 0
f:
	y = 1
	z = int32(uint32(l2)>>11) & 3
	switch z - y {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
		B = y
		C = z
	}
k:
	b = Fn28044(m, 20)
	a = m.M
	if b == 0 {
		goto l
	}
	p = Fn28044(m, k+1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p == 0 {
		goto m
	}
	if k != 0 {
		goto n
	}
o:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(k)
	*(*uint8)(unsafe.Add(a, uint32(k+p))) = uint8(D)
	if B != 0 {
		goto p
	}
	t = 0
	if b == t {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E == 0 {
		goto r
	}
	S = E
s:
	T = S
t:
	if T != 5 {
		goto u
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn28045(m, Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn28045(m, aa)
	a = m.M
	Fn28045(m, b)
	a = m.M
	if l3 != 0 {
		goto v
	}
w:
	goto g
d:
	B = 0
	C = A
	goto k
h:
	A = 2
	goto d
j:
	if l3 != 0 {
		goto x
	}
y:
	return 0
i:
	A = 4
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 18
	goto y
l:
	if l3 != 0 {
		goto z
	}
A:
	return 0
z:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 14
	goto A
m:
	Fn28045(m, b)
	a = m.M
	return 0
n:
	base.MemoryCopy(m, p, l0, k)
	goto o
p:
	return b
q:
	T = 1
	goto t
r:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if u == 0 {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	l = 0
	q = 1
	c = t
C:
	r = l + U
	d = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if 0 <= base.I32_extend8_s(d) {
		goto D
	}
	n = 1
	v = 0
	V = base.B2i32(d&224 == 192)
	if d&224 == 192 {
		w = v
		x = n
		goto e
	}
	if d&240 == 224 {
		goto E
	}
	if d&248 != 240 {
		goto F
	}
	w = v
	x = 3
e:
	s = x + l
	if uint32(u) <= uint32(s) {
		goto G
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(r)+1)))
	if -64 <= W {
		goto H
	}
	if d&224 == 192 {
		goto I
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(r)+2)))
	if -65 < X {
		goto J
	}
	if w != 0 {
		goto K
	}
	G = 0
	Y = int32(*(*int8)(unsafe.Add(a, uint32(r)+3)))
	if -64 <= Y {
		e = G
		f = c
		i = n
		goto a
	}
	o = s
	g = G
	h = c
b:
	H = o + 1
	if uint32(H) < uint32(u) {
		l = H
		q = g
		c = h
		goto C
	}
	I = g
	J = h
L:
	e = I
	f = J
	i = 0
a:
	switch C {
	case 0:
		goto M
	case 1:
		goto N
	case 2, 3:
		goto O
	default:
		j = 4
	case 5:
		goto P
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	S = j
	goto s
B:
	I = 1
	J = t
	goto L
D:
	if 31 < uint32(d) {
		o = l
		g = q
		h = c
		goto b
	}
	if int32(1)<<(uint(d)%32)&9728 != 0 {
		goto Q
	}
	F = 0
R:
	if F != 0 {
		o = l
		g = q
		h = c
		goto b
	}
	o = l
	g = q
	h = 1
	goto b
Q:
	F = base.B2i32(uint32(d) <= 13)
	goto R
E:
	w = 1
	x = 2
	goto e
F:
	e = v
	f = c
	i = n
	goto a
G:
	e = 0
	f = c
	i = n
	goto a
H:
	e = 0
	f = c
	i = n
	goto a
I:
	o = s
	g = 0
	h = c
	goto b
J:
	e = 0
	f = c
	i = n
	goto a
K:
	o = s
	g = 0
	h = c
	goto b
P:
	j = 5
	goto c
M:
	O = 1
	if (e^-1|f)&O == 0 {
		j = O
		goto c
	}
	P = 4
	if e&f != 0 {
		goto S
	}
	Q = 3
T:
	if i != 0 {
		goto U
	}
	R = Q
V:
	j = R
	goto c
N:
	if f != 0 {
		goto W
	}
	L = 1
X:
	if e != 0 {
		goto Y
	}
	N = 5
Z:
	j = N
	goto c
O:
	if i != 0 {
		goto aa
	}
	K = 2
ab:
	j = K
	goto c
aa:
	K = 5
	goto ab
W:
	L = 5
	goto X
Y:
	N = L
	goto Z
S:
	Q = P
	goto T
U:
	R = P
	goto V
u:
	return b
v:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 18
	goto w
}
func Fn27762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, c, b, o, g, d, e, p, i, q, j, k, r, s, f, t int32
	var u, v, w, l int32
	var n int64
	h = l2
	c = l0 + 8
	if l1 == 0 {
		goto a
	}
	if uint32((h-260)&65535) < 65533 {
		goto a
	}
	if l4 != 0 {
		goto d
	}
a:
	if c != 0 {
		goto e
	}
f:
	return 0
d:
	b = Fn28044(m, 52)
	a = m.M
	if b == 0 {
		goto g
	}
	o = Fn28022(m, l4)
	a = m.M
	g = o + 1
	d = Fn28044(m, g)
	a = m.M
	if d == 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, d, l4, g)
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d == 0 {
		goto h
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = n
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(h)
	e = b + 40
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = n
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(p)
	i = Fn27707(m, l0, l1, 18448, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if i != 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = Fn28022(m, j)
	a = m.M
	if k != 0 {
		goto j
	}
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn28045(m, r)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn28045(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if f != 0 {
		goto l
	}
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn27759(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	Fn28045(m, b)
	a = m.M
	l = 0
n:
	return l
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 18
	goto f
g:
	if c != 0 {
		goto o
	}
p:
	return 0
o:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 14
	goto p
h:
	Fn28045(m, b)
	a = m.M
	if c != 0 {
		goto q
	}
r:
	return 0
q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 14
	goto r
c:
	return 0
i:
	l = i
	goto n
j:
	base.MemoryFill(m, j, int32(0), k)
	goto k
l:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if t == 1 {
		goto s
	}
t:
	Fn28045(m, f)
	a = m.M
	goto m
s:
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn28045(m, u)
	a = m.M
	goto t
}
func Fn27856(m *base.Module, l0 int32) int32 {
	d := m.M
	var b, j, k, c, p, q, e, r, f, g, s, t, l, n, u, v int32
	var w, h, i, o, x, y, a int32
	b = 53
	j = *(*int32)(unsafe.Add(d, uint32(l0)+28))
	k = *(*int32)(unsafe.Add(d, uint32(l0)+24))
	c = 7
	p = base.I32_rem_u_s(k+6, c)
	q = base.I32_div_u_s(j-p+c, c)
	e = k - j
	r = base.I32_rem_u_s(e+369, c)
	f = q + base.B2i32(uint32(r) < 3)
	if f != b {
		goto d
	}
	w = base.I32_rem_u_s(e+371, int32(7))
	switch w - 3 {
	case 0:
		goto e
	case 1:
		a = b
		goto a
	default:
	}
b:
	a = 1
a:
	return a
d:
	if f != 0 {
		a = f
		goto a
	}
	g = 52
	s = base.I32_rem_u_s(e+6, int32(7))
	switch s - 4 {
	case 0:
	case 1:
		goto f
	default:
		a = g
		goto a
	}
c:
	return 53
f:
	t = *(*int32)(unsafe.Add(d, uint32(l0)+20))
	l = base.I32_rem_s(t, int32(400))
	if l&3 != 1 {
		a = g
		goto a
	}
	n = (l + 1899) & 65535
	u = base.I32_rem_u_s(n, int32(400))
	v = base.I32_rem_u_s(n, int32(100))
	if v != 0 {
		goto c
	}
	if u != 0 {
		a = g
		goto a
	}
	goto c
e:
	h = *(*int32)(unsafe.Add(d, uint32(l0)+20))
	if 2147481747 < h {
		goto g
	}
	i = h
h:
	if i&3 != 0 {
		goto b
	}
	o = i + 1900
	x = base.I32_rem_s(o, int32(400))
	y = base.I32_rem_s(o, int32(100))
	if y != 0 {
		a = b
		goto a
	}
	if x == 0 {
		a = b
		goto a
	}
	goto b
g:
	i = h - 2000
	goto h
}
func Fn27974(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var E, F, G, H, I, J, k, b, l, p, q, g, r, s, d, t int32
	var n, u, c, K, e, v, L, N, O, P, w, Q, R, S, h, x int32
	var i, y, z, T, U, V, A, W, X, Y, Z, B, aa, ab, ac, j int32
	var C, f, D, ad int32
	var o, ae int64
	_, _ = R, X
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if G < 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	I = 25711912
	J = *(*int32)(unsafe.Add(a, _consts[213]))
	if J != I {
		goto i
	}
j:
	k = *(*int32)(unsafe.Add(a, _consts[214]))
	if H&-1073741825 == k {
		i = 0
		goto b
	}
	b = l0 + 68
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l != 0 {
		goto k
	}
	p = k
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	q = 1
	if l == 0 {
		i = q
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	r = k | 1073741824
	if g != 0 {
		goto m
	}
	s = r
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if g == 0 {
		i = q
		goto b
	}
	d = g
o:
	if d&1073741824 == 0 {
		goto p
	}
	c = d
q:
	K = m.G0
	e = K - 16
	m.G0 = e
	v = -100
r:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if L != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if P != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	w = v + 4
	if w != 0 {
		v = w
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if Q != c {
		goto a
	}
s:
	R = Fn28033(m, b, c, 0)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if S == c {
		goto s
	}
a:
	m.G0 = e + 16
t:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h != 0 {
		goto u
	}
	x = r
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if h != 0 {
		d = h
		goto o
	}
	i = 1
b:
	y = base.B2i32(i == 0)
w:
	if 3 <= uint32(l2) {
		goto x
	}
	if l2 != 1 {
		o = l1
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z == 0 {
		o = l1
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = l1 - base.I64_extend_i32_s(z-T)
d:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if U == V {
		goto e
	}
	A = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, l0, A, A)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if Z != 0 {
		goto e
	}
	j = -1
c:
	if y == 0 {
		goto y
	}
z:
	ad = m.G0
	m.G0 = ad + 32
	return j
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	y = 1
	goto w
i:
	Fn27835(m)
	a = m.M
	goto j
k:
	p = l
	goto l
m:
	s = g
	goto n
p:
	t = d | 1073741824
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == n {
		goto A
	}
	u = n
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if d != n {
		goto t
	}
	c = t
	goto q
A:
	u = t
	goto B
u:
	x = h
	goto v
x:
	*(*int32)(unsafe.Add(a, _consts[50])) = 28
	j = -1
	goto c
e:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ae = m.T0[aa].(func(*base.Module, int32, int64, int32) int64)(m, l0, o, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto f
	}
	if ae < 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac & -17
	j = B
	goto c
f:
	return 0
C:
	j = -1
	goto c
y:
	C = l0 + 68
D:
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	if f != f {
		goto E
	}
	D = 0
F:
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if f != f {
		goto D
	}
	goto z
E:
	D = f
	goto F
}
