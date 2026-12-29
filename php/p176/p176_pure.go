//go:build !arm64 && !amd64

package p176

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p175"
	"math"
	"unsafe"
)

func Fn93(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, T, U, b, V, f, W, q, i, n, X, r, Y, Z, s, j int32
	var t, aa, g, h, u, ab, o, v, w, ac, x, ad, y, z, A, k int32
	var B, l, C, D, E, F, G, H, c, d, I, J, K, L, N, O int32
	var P, Q, ae, af, R, S, ag, ah, ai, aj, ak int32
	var p, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(e)+24))
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b = Fn9490(m, (T-int32(uint32(U^-1)>>30)&1)<<4+72)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	f = b + 24
	Fn11602(m, f, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = q
	i = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if i == q {
		goto b
	}
	n = b + 56
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if X&2 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if r == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+r)))
	s = Z
e:
	j = *(*int32)(unsafe.Add(a, uint32(s)))
	t = j + i<<4
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aa != 1 {
		goto f
	}
	A = i & 3
	if A != 0 {
		goto g
	}
	G = n
	H = j
h:
	if uint32((i-1)&268435455) < 3 {
		goto b
	}
	c = G
	d = H
i:
	an = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ao
	I = 24
	ap = *(*int64)(unsafe.Add(a, uint32(d+I)))
	*(*int64)(unsafe.Add(a, uint32(c+I))) = ap
	J = 16
	aq = *(*int64)(unsafe.Add(a, uint32(d+J)))
	*(*int64)(unsafe.Add(a, uint32(c+J))) = aq
	K = 40
	ar = *(*int64)(unsafe.Add(a, uint32(d+K)))
	*(*int64)(unsafe.Add(a, uint32(c+K))) = ar
	L = 32
	as = *(*int64)(unsafe.Add(a, uint32(d+L)))
	*(*int64)(unsafe.Add(a, uint32(c+L))) = as
	N = 48
	at = *(*int64)(unsafe.Add(a, uint32(d+N)))
	*(*int64)(unsafe.Add(a, uint32(c+N))) = at
	O = 56
	au = *(*int64)(unsafe.Add(a, uint32(d+O)))
	*(*int64)(unsafe.Add(a, uint32(c+O))) = au
	P = -64
	Q = d - P
	if Q != t {
		c = c - P
		d = Q
		goto i
	}
b:
	Fn11608(m, f, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0-24))))
	if af != 1 {
		goto d
	}
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l0-20)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	switch S - R {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
d:
	return f
a:
	return 0
c:
	s = e + 32
	goto e
f:
	g = n
	h = j
m:
	u = 4
	ab = *(*int32)(unsafe.Add(a, uint32(h+u)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	v = 8
	w = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = w
	*(*int32)(unsafe.Add(a, uint32(g+u))) = ab
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	if w&65280 != 0 {
		goto n
	}
o:
	x = 12
	ad = *(*int32)(unsafe.Add(a, uint32(h+x)))
	*(*int32)(unsafe.Add(a, uint32(g+x))) = ad
	y = 16
	z = h + y
	if z != t {
		g = g + y
		h = z
		goto m
	}
	goto b
n:
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ac + 1
	goto o
g:
	k = n
	B = A
	l = j
p:
	al = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(k))) = am
	C = 16
	D = k + C
	E = l + C
	F = B - 1
	if F != 0 {
		k = D
		B = F
		l = E
		goto p
	}
	G = D
	H = E
	goto h
k:
	aw = *(*int64)(unsafe.Add(a, uint32(l0-16)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	ah = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	aj = Fn9499(m, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	goto d
j:
	av = *(*int64)(unsafe.Add(a, uint32(l0-16)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	return f
l:
	ag = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	return f
}
func Fn160(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, e, i, t, u, v, f, w, x, g, y, j, z, k, b int32
	var l, A, n, o, B, C, c, h, d, D, E, F, G, p, H, q int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = e - 8
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t == 0 {
		goto e
	}
	f = Fn11261(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	Fn161(m, i, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = Fn11544(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if j != 0 {
		goto f
	}
g:
	return
d:
	Fn9528(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn151(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
f:
	z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	k = j
	b = z
	l = 0
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A&4 != 0 {
		goto i
	}
	n = b + 24
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if B != 12 {
		c = b
		h = n
		d = o
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	c = C
	h = n
	d = o
c:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D == 0 {
		goto b
	}
	E = Fn11291(m, f, d, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if G == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = H + 1
b:
	q = k - 1
	if q != 0 {
		k = q
		b = h
		l = d
		goto h
	}
	goto g
i:
	c = b
	h = b + 16
	d = l
	goto c
}
func Fn183(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, c, v, l, w, d, x, e, b, y, z, f, A, n, B, i int32
	var j, o, p, q, g, r, h, s, C, k, D, E, F, G, t, H int32
	var I int32
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 1 {
		goto e
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 8 {
		goto f
	}
	k = b
g:
	if k == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn9530(m, 3, 1, E+16, 0, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
e:
	l = 1
	Fn9529(m, l, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto b
	}
a:
	return
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = Fn88(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	Fn181(m, c, e, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	goto b
f:
	if b == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if f == b {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if A&1 != 0 {
		goto i
	}
	q = f
j:
	g = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = base.B2i32(g == b)
	if g == b {
		h = r
		goto d
	}
	if g != 0 {
		q = g
		goto j
	}
	h = r
d:
	s = h
k:
	if s != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	k = C
	goto g
i:
	n = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if n == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+288))
	i = B
	j = n - 1
m:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	p = base.B2i32(o == b)
	if o == b {
		h = p
		goto d
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto m
	}
	h = p
	goto d
l:
	s = 0
	goto k
h:
	Fn9530(m, 9, 1, 0, 18, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn187(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, c, v, l, w, d, x, e, b, y, z, f, A, n, B, i int32
	var j, o, p, q, g, r, h, s, C, k, D, E, F, G, t, H int32
	var I int32
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 1 {
		goto e
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 8 {
		goto f
	}
	k = b
g:
	if k == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn9530(m, 3, 1, E+16, 0, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
e:
	l = 1
	Fn9529(m, l, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto b
	}
a:
	return
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = Fn88(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	Fn186(m, c, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	goto b
f:
	if b == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if f == b {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if A&1 != 0 {
		goto i
	}
	q = f
j:
	g = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = base.B2i32(g == b)
	if g == b {
		h = r
		goto d
	}
	if g != 0 {
		q = g
		goto j
	}
	h = r
d:
	s = h
k:
	if s != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	k = C
	goto g
i:
	n = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if n == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+288))
	i = B
	j = n - 1
m:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	p = base.B2i32(o == b)
	if o == b {
		h = p
		goto d
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto m
	}
	h = p
	goto d
l:
	s = 0
	goto k
h:
	Fn9530(m, 9, 1, 0, 18, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn204(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, r, b, j, s, k, t, c, u, l, n, v, o, d, p, w int32
	var x, f, g, h, i, y, q, z, A, B, C, D, E, F, G, H int32
	_ = E
	e = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	j = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != j {
		goto e
	}
	c = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u != 6 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != 0 {
		d = o
		goto c
	}
	q = 0
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = Fn203(m, z-24, q, b+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = Fn10008(m, D, 0, 8578407, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return
b:
	Fn9530(m, f, i, 0, h, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
e:
	k = 1
	Fn9529(m, k, k)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		f = j
		g = e
		h = e
		i = e
		goto b
	}
a:
	return
c:
	p = 16
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = Fn28022(m, d+p)
	a = m.M
	if w == x {
		q = d
		goto g
	}
	f = 9
	g = c
	h = p
	i = 1
	goto b
f:
	l = 1
	n = Fn9547(m, c, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if n != 0 {
		d = n
		goto c
	}
	f = 9
	g = c
	h = 16
	i = l
	goto b
}
func Fn218(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, d, s, t, u, f, v, w, g, x, i, y, j, b, k int32
	var z, l, n, A, B, c, h, e, C, D, E, F, o, G, p int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d-8))))
	if s == 0 {
		goto e
	}
	f = Fn11261(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	Fn219(m, d-16, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = Fn11544(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if i != 0 {
		goto f
	}
g:
	return
d:
	Fn9528(m)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return
	}
a:
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn151(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return
f:
	y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	j = i
	b = y
	k = 0
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if z&4 != 0 {
		goto i
	}
	l = b + 24
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if A != 12 {
		c = b
		h = l
		e = n
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	c = B
	h = l
	e = n
c:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if C == 0 {
		goto b
	}
	D = Fn11291(m, f, e, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if F == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = G + 1
b:
	p = j - 1
	if p != 0 {
		j = p
		b = h
		k = e
		goto h
	}
	goto g
i:
	c = b
	h = b + 16
	e = k
	goto c
}
func Fn245(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, e, i, t, u, v, f, w, x, g, y, j, z, k, b int32
	var l, A, n, o, B, C, c, h, d, D, E, F, G, p, H, q int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = e - 32
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t == 0 {
		goto e
	}
	f = Fn11261(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	Fn246(m, i, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = Fn11544(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if j != 0 {
		goto f
	}
g:
	return
d:
	Fn9528(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn151(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
f:
	z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	k = j
	b = z
	l = 0
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A&4 != 0 {
		goto i
	}
	n = b + 24
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if B != 12 {
		c = b
		h = n
		d = o
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	c = C
	h = n
	d = o
c:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D == 0 {
		goto b
	}
	E = Fn11291(m, f, d, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if G == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = H + 1
b:
	q = k - 1
	if q != 0 {
		k = q
		b = h
		l = d
		goto h
	}
	goto g
i:
	c = b
	h = b + 16
	d = l
	goto c
}
func Fn255(m *base.Module, l0 int32) {
	a := m.M
	var e, i, f, c, b, g, d, j, k, l, n, o, p, q, r, h int32
	var s, t, u, v, w, x, y, z, A, B int32
	_, _, _ = n, q, t
	e = 0
	i = m.G0
	f = 16
	c = i - f
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	g = b - 24
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	j = *(*int32)(unsafe.Add(a, uint32(b-f)))
	base.MemoryCopy(m, d+72, j, int32(104))
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = e
	Fn343(m, d, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn346(m, d)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 1073741824 <= uint32(l) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p != 0 {
		goto b
	}
	q = Fn11542(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
e:
	Fn11805(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = z + 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if A != 0 {
		goto f
	}
g:
	m.G0 = c + 16
	return
a:
	return
c:
	n = Fn11503(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	s = *(*int32)(unsafe.Add(a, uint32(b-28)))
	t = Fn9574(m, c, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = Fn327(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v-8))) = w
	goto e
f:
	Fn11805(m, l0+72)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	goto g
}
func Fn309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, h, q, i, r, j, f, s, t, u, k, v, b, d, l, n int32
	var o, w, x, p, g, e, y, z, A int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h == 16 {
		goto b
	}
	b = h
	d = c
c:
	if b <= 15 {
		goto d
	}
e:
	return
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	i = Fn9491(m, q, 512)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j + 1
	f = i + j<<4
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(f))) = -4294966529
	t = Fn9499(m, 8920897)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
		k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		v = *(*int32)(unsafe.Add(a, uint32(k)+8))
		b = v
		d = k
		goto c
	}
a:
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if b&(b-1) == 0 {
		goto f
	}
	p = l
	g = b
g:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g + 1
	e = p + g<<4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l4 - l3
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(y)
	z = Fn9499(m, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	goto e
f:
	if b != 0 {
		goto h
	}
	n = 16
i:
	o = Fn9491(m, l, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = o
	g = x
	goto g
h:
	n = b << 5
	goto i
}
func Fn310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, h, q, i, r, j, f, s, t, u, k, v, b, d, l, n int32
	var o, w, x, p, g, e, y, z, A int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 16 {
		goto b
	}
	b = h
	d = c
c:
	if b <= 15 {
		goto d
	}
e:
	return
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = Fn9491(m, q, 512)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j + 1
	f = i + j<<4
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(f))) = -4294966785
	t = Fn9499(m, 8920951)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
		k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		v = *(*int32)(unsafe.Add(a, uint32(k)+12))
		b = v
		d = k
		goto c
	}
a:
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if b&(b-1) == 0 {
		goto f
	}
	p = l
	g = b
g:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g + 1
	e = p + g<<4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l4 - l3
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(y)
	z = Fn9499(m, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	goto e
f:
	if b != 0 {
		goto h
	}
	n = 16
i:
	o = Fn9491(m, l, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = o
	g = x
	goto g
h:
	n = b << 5
	goto i
}
func Fn586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, n, d, o, f, g, l, p, h, q, r, i, s, t, u, v int32
	var w, e, x, j, y, z, k, A, c int32
	b = 0
	n = m.G0
	d = n - 32
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	f = Fn15875(m, l0+24, o)
	a = m.M
	if f == 0 {
		c = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		c = b
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+100))
	if l == 0 {
		c = b
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if p == 0 {
		c = b
		goto a
	}
	h = 0
	if l0 == h {
		i = h
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q != 0 {
		i = h
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	i = r
c:
	if l1 == 0 {
		c = b
		goto a
	}
	if 771 < i {
		c = b
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+100))
	t = Fn28022(m, l1)
	a = m.M
	u = Fn590(m, f, s+24, l1, t, d+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		c = b
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if w == 1 {
		c = b
		goto a
	}
	e = Fn418(m, d+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if e == 0 {
		k = b
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(l3) < uint32(j) {
		goto e
	}
	if j != 0 {
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = z
d:
	Fn11805(m, d+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	c = k
a:
	m.G0 = d + 32
	return c
b:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = l3
	Fn11882(m, 8540510, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	k = b
	goto d
f:
	base.MemoryCopy(m, l2, e+16, j)
	goto g
}
func Fn623(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, h, i, e, j, t, f, k, l, n, o, p, b, q, r int32
	var s, g, u int32
	if 100 <= l0 {
		goto d
	}
	if 0 <= l0 {
		goto e
	}
	d = 0 - l0
	c = 9766592
f:
	if d <= 0 {
		goto g
	}
	h = c
	i = d
h:
	e = h
	j = i + 1
i:
	t = Fn28022(m, e)
	a = m.M
	f = t + e + 1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if k != 0 {
		goto j
	}
	return
a:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+g))) = uint8(u)
	return
b:
	b = 1
	q = p
k:
	*(*uint8)(unsafe.Add(a, uint32(l1+b-1))) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(o+b))))
	if r == 0 {
		goto c
	}
	s = b + 1
	if s != 128 {
		b = s
		q = r
		goto k
	}
	g = 127
	goto a
g:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if n != 0 {
		o = c
		p = n
		goto b
	}
	g = 0
	goto a
d:
	d = l0 - 100
	c = 9762048
	goto f
e:
	h = 9769109
	i = 1
	goto h
j:
	l = j - 1
	if 2 <= l {
		e = f
		j = l
		goto i
	}
	o = f
	p = k
	goto b
c:
	g = b
	goto a
	goto c
}
func Fn835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, K, b, c, L, v, i, j, k, w, x, y, l, z, n, d int32
	var A, N, O, P, B, Q, o, p, C, D, E, e, R, S, T, f int32
	var U, F, q, r, s, G, H, I, t, J, u, V, W, g int32
	h = 1
	K = *(*int32)(unsafe.Add(a, _consts[5]))
	b = *(*int32)(unsafe.Add(a, uint32(K)+92))
	if l2 != h {
		goto a
	}
	if l1 != b {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	A = 1
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	if d == N {
		e = A
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = O + P
	if B == 0 {
		e = A
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = Q
	p = B - 1
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	D = base.B2i32(C == 0)
	if C != 0 {
		e = D
		goto b
	}
	E = 1
	if p != 0 {
		o = o + E
		p = p - E
		goto i
	}
	e = D
b:
	return e ^ 1
a:
	if l1 == b {
		g = h
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == U {
		goto j
	}
k:
	if f != 5 {
		g = 0
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1+20))))
	g = base.B2i32(V^1818321779|(W^101) == 0)
c:
	return g
d:
	if c != 5 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1+20))))
	if R^1818321779|(S^101) != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	return base.B2i32(T != 0)
g:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != L {
		goto d
	}
	v = 16
	i = 0
	if c == i {
		n = i
		goto e
	}
	j = l1 + v
	k = b + v
	w = c
l:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if x == y {
		goto m
	}
	n = x - y
e:
	if n != 0 {
		goto d
	}
	goto h
m:
	l = 1
	z = w - l
	if z != 0 {
		j = j + l
		k = k + l
		w = z
		goto l
	}
	n = i
	goto e
j:
	F = 16
	q = 0
	if f == q {
		u = q
		goto f
	}
	r = l1 + F
	s = b + F
	G = f
n:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if H == I {
		goto o
	}
	u = H - I
f:
	if u == 0 {
		g = h
		goto c
	}
	goto k
o:
	t = 1
	J = G - t
	if J != 0 {
		r = r + t
		s = s + t
		G = J
		goto n
	}
	u = q
	goto f
}
func Fn898(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, l, d, n, w, o, e, f, p, q, x, g, h, r, y int32
	var i, z, s, A, j, k, t, B, c, u int32
	v = m.G0
	b = v - 32
	m.G0 = b
	l = l1 >> 31
	d = l1 ^ l - l
	n = 10
	w = base.I32_rem_u_s(d, n)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(w)
	if uint32(d) < uint32(n) {
		goto b
	}
	e = d
	f = 1
c:
	p = 10
	q = base.I32_div_u_s(e, p)
	x = base.I32_rem_u_s(q, p)
	*(*uint8)(unsafe.Add(a, uint32(f+b))) = uint8(x)
	g = f + 1
	if 99 < uint32(e) {
		e = q
		f = g
		goto c
	}
	h = g
	r = g + b
d:
	Fn895(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = Fn893(m, h, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if l1 < 0 {
		goto e
	}
f:
	s = 1
	A = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = r - s
	k = A
	t = h + s
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(B)
	c = 1
	u = t - c
	if c < u {
		j = j - c
		k = k + c
		t = u
		goto g
	}
	m.G0 = b + 32
	return
b:
	o = 1
	h = o
	r = b | o
	goto d
a:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	goto f
}
func Fn1020(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32 {
	a := m.M
	var i, j, k, l int64
	var d, n, b, o, e, p, c, q, r, s, t, u, v, w, x, f int32
	var g, y, h int32
	i = l1
	j = l2
	k = l3
	l = l4
	d = 0
	n = m.G0
	b = n - 96
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if o == d {
		goto b
	}
	e = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+504))
	*(*int32)(unsafe.Add(a, uint32(l0)+504)) = p + e
	c = 4
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(l)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*uint32)(unsafe.Add(a, uint32(b)+64)) = uint32(k)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	*(*uint32)(unsafe.Add(a, uint32(b)+48)) = uint32(j)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(i)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 504
	Fn1041(m, l0, l0+80, b, 5, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 0 {
		goto c
	}
	g = e
d:
	Fn11805(m, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = g
e:
	m.G0 = b + 96
	return h
b:
	h = d
	goto e
a:
	return 0
c:
	Fn986(m, l0, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if t == 4 {
		goto f
	}
	v = Fn11642(m, b, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = v
g:
	g = base.B2i32(f != 0)
	goto d
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	f = u
	goto g
}
func Fn1027(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, aj, b, ak, q, al, am, an, J, j, c, r, K, L, s, N int32
	var t, O, P, u, Q, v, R, w, x, S, y, T, U, d, e, g int32
	var i, ao, z, k, l, A, V, B, W, X, C, n, o, D, Y, Z int32
	var aa, E, p, F, ab, G, ac, ad, H, f, h, ap, ae, aq, af, ar int32
	var as, ag, at, ah, au, av, aw, ai, ax int32
	_ = av
	I = 0
	aj = m.G0
	b = aj - 80
	m.G0 = b
	if l0 == I {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ak <= 0 {
		goto d
	}
	q = I
h:
	al = Fn11261(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(an+q<<2)))
	if J != 0 {
		goto i
	}
j:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = Fn11308(m, au, b - -64)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	ai = q + 1
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ai < ax {
		q = ai
		goto h
	}
d:
	m.G0 = b + 80
	return
b:
	return
i:
	j = J
k:
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	r = 64
	if (b^c)&3 != 0 {
		goto l
	}
	if c&3 == 0 {
		goto m
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(K)
	if K == 0 {
		goto n
	}
	L = 1
	s = b + L
	N = 63
	t = c + L
	if t&3 == 0 {
		goto o
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(O)
	if O == 0 {
		f = N
		h = s
		goto a
	}
	P = 2
	u = b + P
	Q = 62
	v = c + P
	if v&3 == 0 {
		goto p
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(R)
	if R == 0 {
		f = Q
		h = u
		goto a
	}
	w = 3
	x = b + w
	S = 61
	y = c + w
	if y&w == 0 {
		goto q
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(T)
	if T == 0 {
		f = S
		h = x
		goto a
	}
	U = 4
	d = 60
	e = b + U
	g = c + U
	i = 1
c:
	if i == 0 {
		H = e
		goto e
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ao == 0 {
		goto r
	}
	if uint32(d) < 4 {
		n = d
		o = e
		D = g
		goto f
	}
	z = d
	k = e
	l = g
s:
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	V = -2139062144
	if (16843008-A|A)&V != V {
		Y = z
		Z = k
		aa = l
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	B = 4
	W = k + B
	X = l + B
	C = z - B
	if 3 < uint32(C) {
		z = C
		k = W
		l = X
		goto s
	}
	n = C
	o = W
	D = X
f:
	if n == 0 {
		H = o
		goto e
	}
	Y = n
	Z = o
	aa = D
t:
	E = Y
	p = Z
	F = aa
u:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ab)
	if ab == 0 {
		goto v
	}
	G = 1
	ac = p + G
	ad = E - G
	if ad != 0 {
		E = ad
		p = ac
		F = F + G
		goto u
	}
	H = ac
e:
	f = 0
	h = H
a:
	if f != 0 {
		goto w
	}
x:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(ap)
	ae = Fn28008(m, b, 58, 64)
	a = m.M
	if ae != 0 {
		goto y
	}
	ag = 0
	Fn8929(m, ag, 2, 8636793, ag)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
g:
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ah != 0 {
		j = ah
		goto k
	}
	goto j
l:
	n = r
	o = b
	D = c
	goto f
m:
	d = r
	e = b
	g = c
	i = 1
	goto c
n:
	f = r
	h = b
	goto a
o:
	d = N
	e = s
	g = t
	i = 1
	goto c
p:
	d = Q
	e = u
	g = v
	i = 1
	goto c
q:
	d = S
	e = x
	g = y
	i = 1
	goto c
r:
	f = d
	h = e
	goto a
v:
	f = E
	h = p
	goto a
w:
	base.MemoryFill(m, h, int32(0), f)
	goto x
y:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(aq)
	af = Fn28022(m, b)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn9582(m, b - -64, b, af, af+ar+1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	goto g
	goto g
}
func Fn1265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, b int32
	c = -1
	switch l0 - 1 {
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
b:
	b = l3
c:
	return b
g:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if z == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	B = Fn1152(m, l3, l2, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	G = Fn1493(m, D, l3, E, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto b
	}
	return -2
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = Fn1152(m, l3, l2, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		b = c
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	x = Fn1493(m, w, l3, l1, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
	return -2
e:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = Fn1152(m, l3, l2, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		b = c
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = Fn1493(m, p, l3, l1, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	return -2
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if d == 0 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = Fn1152(m, l3, l2, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		b = c
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = Fn1493(m, h, l3, i, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	return -2
j:
	return 0
a:
	return 0
h:
	return 0
i:
	return -1
}
func Fn1314(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bf, n, bg, j, bh, b, f, y, J, o, bi, K, L, bj, N, O int32
	var bk, P, bl, bm, bn, v, Q, r, w, R, S, z, bo, A, T, U int32
	var bp, V, bq, br, bs, W, X, bt, bu, Y, Z, aa, ab, ac, ad, ae int32
	var af, B, C, s, p, ag, bv, d, e, g, h, q, i, ah, bw, ai int32
	var aj, ak, bx, by, bz, al, am, an, ao, ap, aq, D, ar, as, at, au int32
	var bA, bB, bC, av, aw, E, ax, ay, az, aA, bD, bE, bF, aB, aC, aD int32
	var aE, aF, F, aG, aH, aI, aJ, bG, bH, bI, aK, aL, G, aM, aN, aO int32
	var aP, bJ, bK, bL, aQ, aR, aS, aT, aU, bM, bN, bO, aV, aW, t, u int32
	var k, aX, x, l, aY, aZ, a0, a1, a2, bP, a3, bQ, bR, bS, bT, a4 int32
	var a5, a6, H, bU, a7, a8, I, c, a9, bV, bW, bX, ba, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, b8, bb, bc, bd, be int32
	bf = m.G0
	n = bf - 16
	m.G0 = n
	bg = Fn28022(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l1
	j = l1 + bg
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = bh
n:
	f = n + 12
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	J = 1
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if bi == J {
		goto o
	}
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if v != 0 {
		goto q
	}
	W = y
	X = y
r:
	ab = v
	ac = W
	ad = o
	ae = X
	af = 0
s:
	B = af
	C = ab
	s = ac
	p = ad
	ag = ae
f:
	if B == 0 {
		goto t
	}
	x = C
	l = p
u:
	if uint32(j) <= uint32(l) {
		goto v
	}
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if -64 <= aZ {
		goto w
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a4 = aZ&63 | bT<<6
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a4
	a5 = 1
	a6 = l + a5
	H = x - a5
	if H != 0 {
		x = H
		l = a6
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 1
	bU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(bU+s<<2))) = a4
	a7 = H
	a8 = a6
x:
	B = 0
	C = a7
	p = a8
	goto f
g:
	m.G0 = n + 16
	return be
y:
	be = -1
	goto g
a:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a9
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ba = bX
z:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	b0 = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, ba, n+8, a9+bW<<2)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto h
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b7 = m.T0[b6].(func(*base.Module, int32, int32, int32) int32)(m, b2, b3, b5)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto h
	}
	if b7 != 0 {
		goto y
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = 0
	if b0 == 15 {
		ba = bb
		goto z
	}
	bc = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = bc
	if c == 15 {
		b = bd
		goto n
	}
	be = bc
	goto g
d:
	c = I
	goto a
o:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if L == K {
		I = J
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(bj) < uint32(N+O) {
		goto A
	}
	P = N << 2
	if P != 0 {
		goto B
	}
C:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bm + bn
	goto p
A:
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bk)
	c = 15
	goto a
B:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bl+O<<2, L, P)
	goto C
i:
	ab = Z
	ac = r
	ad = aa
	ae = w
	af = 1
	goto s
D:
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bt)
	bu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z&63 | bu<<6
	Y = 1
	Z = v - Y
	aa = o + Y
	goto i
q:
	if uint32(j) <= uint32(o) {
		goto E
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(w) <= uint32(r) {
		I = 15
		goto d
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if S == R {
		Z = v
		aa = o
		goto i
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(S) <= uint32(z) {
		goto F
	}
G:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(A)
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if T == A {
		goto H
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(w) < uint32(U+r) {
		goto I
	}
	V = U << 2
	if V != 0 {
		goto J
	}
K:
	br = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = br + bs
	W = r
	X = w
	goto r
E:
	Q = 14
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	I = Q
	goto d
F:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if uint32(z) <= uint32(bo) {
		goto D
	}
	goto G
H:
	c = 1
	goto a
I:
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bp)
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	c = 15
	goto a
J:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bq+r<<2, T, V)
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	c = 15
	goto a
e:
	goto L
t:
	if uint32(p) < uint32(j) {
		goto M
	}
	aX = p
N:
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	c = 0
	goto a
M:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = bv
	e = p
O:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(g) <= uint32(d) {
		goto e
	}
	h = e + 1
	q = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	i = q & 255
	if 0 <= q {
		goto P
	}
	if uint32(q) <= 4294967263 {
		goto Q
	}
	if uint32(q) <= 4294967279 {
		goto R
	}
	if uint32(q) <= 4294967284 {
		goto S
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aS == 0 {
		goto T
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(g) < uint32(aT+d) {
		goto e
	}
	aU = aT << 2
	if aU != 0 {
		goto U
	}
V:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aV = bN + bO
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	k = aV
b:
	if j != h {
		d = k
		e = h
		goto O
	}
	aX = j
	goto N
P:
	ah = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	bw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(bw+d<<2))) = i
	k = ah
	goto b
c:
	B = 1
	C = t
	s = d
	p = u
	ag = g
	goto f
Q:
	if !(uint32(q) <= 4294967233) {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = i & 31
		am = 1
		t = am
		u = e + am
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ai == 0 {
		goto W
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(g) < uint32(aj+d) {
		goto e
	}
	ak = aj << 2
	if ak != 0 {
		goto X
	}
Y:
	by = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	al = by + bz
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	k = al
	goto b
W:
	c = 1
	goto a
X:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bx+d<<2, ai, ak)
	goto Y
j:
	t = aW
	u = e + 1
	goto c
R:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i & 15
	if j == h {
		goto Z
	}
	switch i - 224 {
	case 0:
		goto aa
	default:
		aW = 2
		goto j
	case 13:
		goto ab
	}
Z:
	switch i - 224 {
	case 0:
		an = 160
		ao = 191
		goto k
	default:
	case 13:
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(f))) = e + 1
	ap = 14
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	c = ap
	goto a
k:
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(an)
	goto ad
ac:
	an = 128
	ao = 159
	goto k
ab:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if -96 <= aw {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aw&31 | 832
	t = 1
	u = e + 2
	goto c
aa:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if !(uint32((aq - -64)&255) <= 223) {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = aq & 63
		t = 1
		u = e + 2
		goto c
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(D)
	ar = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ar == D {
		goto af
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(g) < uint32(as+d) {
		goto ag
	}
	au = as << 2
	if au != 0 {
		goto ah
	}
ai:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	av = bB + bC
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av
	k = av
	goto b
af:
	c = 1
	goto a
ag:
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(f))) = e + at
	c = 15
	goto a
ah:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bA+d<<2, ar, au)
	goto ai
ae:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(E)
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ax == E {
		goto aj
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(g) < uint32(ay+d) {
		goto ak
	}
	aA = ay << 2
	if aA != 0 {
		goto al
	}
am:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aB = bE + bF
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	k = aB
	goto b
aj:
	c = 1
	goto a
ak:
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(f))) = e + az
	c = 15
	goto a
al:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bD+d<<2, ax, aA)
	goto am
S:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i & 7
	if j == h {
		goto an
	}
	switch i - 240 {
	case 0:
		goto ao
	default:
		aW = 3
		goto j
	case 4:
		goto ap
	}
an:
	switch i - 240 {
	case 0:
		aC = 144
		aD = 191
		goto l
	default:
	case 4:
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(f))) = e + 1
	aE = 14
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	c = aE
	goto a
l:
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aC)
	goto ar
aq:
	aC = 128
	aD = 143
	goto l
m:
	aR = 2
	t = aR
	u = e + aR
	goto c
ap:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if -112 <= aL {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aL&15 | 256
	goto m
ao:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if !(uint32((aF - -64)&255) <= 207) {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = aF & 63
		goto m
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(F)
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aG == F {
		goto at
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(g) < uint32(aH+d) {
		goto au
	}
	aJ = aH << 2
	if aJ != 0 {
		goto av
	}
aw:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aK = bH + bI
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK
	k = aK
	goto b
at:
	c = 1
	goto a
au:
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(f))) = e + aI
	c = 15
	goto a
av:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bG+d<<2, aG, aJ)
	goto aw
as:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(G)
	aM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aM == G {
		goto ax
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(g) < uint32(aN+d) {
		goto ay
	}
	aP = aN << 2
	if aP != 0 {
		goto az
	}
aA:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aQ = bK + bL
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	k = aQ
	goto b
ax:
	c = 1
	goto a
ay:
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(f))) = e + aO
	c = 15
	goto a
az:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bJ+d<<2, aM, aP)
	goto aA
T:
	c = 1
	goto a
U:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bM+d<<2, aS, aU)
	goto V
v:
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	aY = 14
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	c = aY
	goto a
w:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a1 == a0 {
		goto aB
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(ag) < uint32(a2+s) {
		goto aC
	}
	a3 = a2 << 2
	if a3 != 0 {
		goto aD
	}
aE:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bR + bS
	a7 = x
	a8 = l
	goto x
aB:
	c = 1
	goto a
aC:
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bP)
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	c = 15
	goto a
aD:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bQ+s<<2, a1, a3)
	goto aE
h:
	return 0
}
func Fn1339(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, b, h, l, c, n, i, o, f, p, q, j, g int32
	var d, r int64
	e = 0
	k = m.G0
	b = k + -64
	m.G0 = b
	if l0 == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	c = l
a:
	if c == 0 {
		goto c
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	r = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 11
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	f = Fn1334(m, l0, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = r
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if q&64 != 0 {
		goto f
	}
	j = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	g = e
b:
	m.G0 = b - -64
	return g
c:
	Fn1206(m, 11, 1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		g = -1
		goto b
	}
d:
	return 0
e:
	g = -1
	goto b
f:
	j = 6
	goto g
}
func Fn1365(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, n, d, o, h, e, p, c, i, j, q, k, l int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f != 0 {
		goto c
	}
d:
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = g
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if n == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d&1 != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = h - 1
	if h <= 0 {
		goto a
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(d)+48))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = p
	c = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if i != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = c
i:
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = c
b:
	Fn12472(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = k - 1
	if 0 < k {
		goto g
	}
a:
	l = b + 24
	if l != g+f*24 {
		b = l
		goto e
	}
	goto d
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d&-2)+36)) = o
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = c
	goto i
j:
	return
}
func Fn1388(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, h, l, c, n, i, g, b, d, o, j, p, q, r, s, e int32
	var t, k int32
	f = 0
	if l0 == f {
		c = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		c = f
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	c = l
a:
	if c == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 18 < uint32(i) {
		goto b
	}
	if int32(1)<<(uint(i)%32)&262150 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = Fn28022(m, g)
	a = m.M
	if 2 <= uint32(b) {
		goto e
	}
	if b == 0 {
		goto f
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	s = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[7])))
	e = s
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if t&64 != 0 {
		goto g
	}
	k = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	return 0
d:
	Fn1206(m, 11, 1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return -1
	}
i:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return 0
e:
	d = Fn9493(m, b, 1, 24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if b != 0 {
		goto j
	}
k:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b+j))) = uint8(p)
	e = d
	goto c
j:
	base.MemoryCopy(m, j, g, b)
	goto k
f:
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	e = q
	goto c
g:
	k = 6
	goto h
}
func Fn1693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, g, c, q, r, s, h, d, i, t, u, e int32
	var j, f, v, w, x, y, z, A, k, B int32
	_ = o
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	if l2 != 0 {
		goto b
	}
c:
	m.G0 = b + 16
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = Fn11851(m, b+12, l2, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g != 0 {
		goto d
	}
	k = 0
e:
	Fn9443(m, k)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto c
	}
a:
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if c != q {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	h = 1
	if c != 0 {
		goto g
	}
	d = h
h:
	i = Fn9495(m, s, d, 24, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	e = u
	j = i
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = e + 1
	f = j + e*24
	*(*int64)(unsafe.Add(a, uint32(f))) = 4295163903
	v = Fn9499(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	x = Fn9499(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	z = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = z | 2
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = A
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	e = c
	j = r
	goto i
g:
	d = c << (uint(h) % 32)
	goto h
}
func Fn2070(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, j, k, b, l, c, n, o, f, p, g, q, h, r, s, i int32
	var t, u, v, w, x, y, d, z, A int32
	e = 0
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < e {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryFill(m, l, int32(0), int32(4096))
	c = e
e:
	if 4095 < c {
		d = c
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+32))
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = Fn2058(m, n+c, 4096-c, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 1
	if uint32(g) < uint32(f+g) {
		c = f + c
		goto e
	}
	if 0 < c {
		d = c
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if q != 0 {
		goto f
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 120
	t = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.T0[t].(func(*base.Module, int32, int32))(m, l0, -1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	w = 255
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	y = 217
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(y)
	d = 2
b:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	A = m.G0
	m.G0 = A + 32
	return 1
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 42
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2345(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, i, j, d, k, e, l, f, n, g, o, p, q, r int32
	h = m.G0
	b = h - 32
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	switch l0 - 1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	default:
	case 6:
		goto h
	case 8:
		goto i
	}
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	Fn8929(m, 0, 8, 9243476, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	return
i:
	Fn9538(m, 3, 9237430, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
h:
	g = 0
	Fn8929(m, g, 2, 8757407, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
e:
	f = 0
	Fn8929(m, f, 2, 8936625, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
f:
	e = 0
	Fn8929(m, e, 8, 8756072, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
g:
	d = 0
	Fn8929(m, d, 8, 8756118, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	Fn8929(m, 0, 2, 8896874, b+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
c:
	c = 0
	Fn8929(m, c, 2, 8598984, c)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto a
	}
b:
	return
}
func Fn2369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, l, c, h, i, f, d, n, j, g, k, o, p, q, r, e int32
	b = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	if l1 < b {
		goto c
	}
	h = 0
	Fn26977(m, h, h, c+12, l0, l1, -1, l2)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(i != 15)&base.B2i32(i != -124) != 0 {
		e = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = Fn9493(m, 2, f, 24)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	j = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f << (uint(j) % 32)
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	k = d + 16
	Fn26977(m, k, f&2147483647+j, g, l0, l1, -1, l2)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < o {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = 0
	*(*uint16)(unsafe.Add(a, uint32(k+q<<1))) = uint16(r)
	e = d
a:
	m.G0 = c + 16
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 15
	e = b
	goto a
b:
	return 0
d:
	Fn9443(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = b
	goto a
}
func Fn2442(m *base.Module, l0 int32) {
	a := m.M
	var l, d, n, o, p, q, f, g, r, h, i, e, s, t, j, u int32
	var v, w, x, b, c, y, k, z int32
	l = m.G0
	d = l - 16
	m.G0 = d
	Fn2376(m, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	p = *(*int32)(unsafe.Add(a, uint32(o)+24))
	m.T0[p].(func(*base.Module, int32))(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	g = f - 16
	Fn2376(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	i = 12
	e = f - i
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	j = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, h, d+i, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[10])) = v
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < w {
		goto c
	}
	if j == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = Fn9490(m, b&-8+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	k = c + 16
	if b != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b+k))) = uint8(z)
b:
	m.G0 = d + 16
	return
a:
	return
c:
	Fn2384(m, g, 8468740)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
d:
	base.MemoryCopy(m, k, j, b)
	goto e
}
func Fn2454(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, r, b, s, i, t, c, u, v, j, w, x, y, k, l, z int32
	var A, B, n, o, C, D, E, F, p, q, d, e, f, g, G int32
	h = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 4 {
		goto f
	}
	c = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 4 {
		goto g
	}
	j = 1
	w = Fn9553(m, c, b+12, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	d = 0
	e = c
	f = j
	g = 9
c:
	Fn9530(m, g, f, 0, d, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
h:
	m.G0 = b + 16
	return
f:
	i = 4
	Fn9529(m, i, i)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		d = 0
		e = h
		f = h
		g = 1
		goto c
	}
a:
	return
b:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if y != 6 {
		goto i
	}
j:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if B != 6 {
		goto k
	}
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn2455(m, l1, l0+16, E, l0+96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto h
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	goto b
e:
	d = 4
	e = p
	f = q
	g = 9
	goto c
i:
	k = 2
	l = l0 - -64
	z = Fn9547(m, l, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		p = l
		q = k
		goto e
	}
	goto j
k:
	n = 3
	o = l0 + 80
	C = Fn9547(m, o, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		p = o
		q = n
		goto e
	}
	goto d
	goto d
}
func Fn2463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, d, k, l, n, g, o, b, p, q, r, s, t, u, v, w int32
	var h, c, x, e, f, y, i, z int32
	j = m.G0
	d = j - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if k != 0 {
		goto d
	}
	Fn2385(m, l0+48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l1 == 0 {
		goto e
	}
	g = Fn26201(m, l1, l0+52)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < b {
		goto f
	}
	e = Fn28022(m, g)
	a = m.M
	f = Fn9490(m, e&-8+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	i = f + 16
	if e != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(e+i))) = uint8(z)
c:
	m.G0 = d + 16
	return
d:
	Fn9528(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
b:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 1
	goto c
f:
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
	h = 9007263
q:
	c = h
a:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn2456(m, l0, b, 8577432, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 2
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[11])))
	c = p
	goto a
j:
	q = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[12])))
	c = q
	goto a
k:
	r = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[13])))
	c = r
	goto a
l:
	s = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[14])))
	c = s
	goto a
m:
	t = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[15])))
	c = t
	goto a
n:
	u = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[16])))
	c = u
	goto a
o:
	v = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[17])))
	c = v
	goto a
p:
	w = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[18])))
	h = w
	goto q
g:
	base.MemoryCopy(m, i, g, e)
	goto h
}
func Fn2480(m *base.Module, l0 int32) int32 {
	a := m.M
	var aD, aE, b, aF, h, aG, A, n, v, aH, B, aI, aJ, C, o, D int32
	var aK, i, j, E, aL, w, F, G, aM, H, aN, I, J, K, p, L int32
	var q, N, O, P, Q, R, S, c, d, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, aO, aP, aQ, ad, aR, aS, x, aT, r, y, aU, ae, aV int32
	var aW, af, s, ag, aX, k, l, ah, aY, z, ai, aj, aZ, ak, a0, al int32
	var am, an, t, ao, u, ap, aq, ar, as, at, au, e, f, av, aw, ax int32
	var ay, az, aA, aB, aC int32
	var g, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int64
	var bg, bh, bi, bj, bk int64
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn9490(m, (aD-int32(uint32(aE^-1)>>30)&1)<<4+104)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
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
	Fn11602(m, h, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = A
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == A {
		goto b
	}
	v = b + 88
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if aH&2 == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if B == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+B)))
	C = aJ
f:
	o = *(*int32)(unsafe.Add(a, uint32(C)))
	D = o + n<<4
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aK != 1 {
		goto g
	}
	K = n & 3
	if K != 0 {
		goto h
	}
	R = v
	S = o
i:
	if uint32((n-1)&268435455) < 3 {
		goto b
	}
	c = R
	d = S
j:
	a3 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = a4
	T = 24
	a5 = *(*int64)(unsafe.Add(a, uint32(d+T)))
	*(*int64)(unsafe.Add(a, uint32(c+T))) = a5
	U = 16
	a6 = *(*int64)(unsafe.Add(a, uint32(d+U)))
	*(*int64)(unsafe.Add(a, uint32(c+U))) = a6
	V = 40
	a7 = *(*int64)(unsafe.Add(a, uint32(d+V)))
	*(*int64)(unsafe.Add(a, uint32(c+V))) = a7
	W = 32
	a8 = *(*int64)(unsafe.Add(a, uint32(d+W)))
	*(*int64)(unsafe.Add(a, uint32(c+W))) = a8
	X = 48
	a9 = *(*int64)(unsafe.Add(a, uint32(d+X)))
	*(*int64)(unsafe.Add(a, uint32(c+X))) = a9
	Y = 56
	ba = *(*int64)(unsafe.Add(a, uint32(d+Y)))
	*(*int64)(unsafe.Add(a, uint32(c+Y))) = ba
	Z = -64
	aa = d - Z
	if aa != D {
		c = c - Z
		d = aa
		goto j
	}
b:
	ab = b + 48
	if ab != 0 {
		goto k
	}
	ac = 25538388
l:
	*(*int64)(unsafe.Add(a, uint32(ac))) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aP = Fn11257(m, aO+44, 8726250, 11)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	aR = Fn11257(m, ad+44, 8726262, 13)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aR
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	aT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = x
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r == x {
		goto c
	}
	y = b + 88
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if aU&2 == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if ae == 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+ae)))
	af = aW
m:
	s = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = s + r<<4
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aX != 1 {
		goto n
	}
	an = r & 3
	if an != 0 {
		goto o
	}
	at = y
	au = s
p:
	if uint32((r-1)&268435455) < 3 {
		goto c
	}
	e = at
	f = au
q:
	bd = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e))) = be
	av = 24
	bf = *(*int64)(unsafe.Add(a, uint32(f+av)))
	*(*int64)(unsafe.Add(a, uint32(e+av))) = bf
	aw = 16
	bg = *(*int64)(unsafe.Add(a, uint32(f+aw)))
	*(*int64)(unsafe.Add(a, uint32(e+aw))) = bg
	ax = 40
	bh = *(*int64)(unsafe.Add(a, uint32(f+ax)))
	*(*int64)(unsafe.Add(a, uint32(e+ax))) = bh
	ay = 32
	bi = *(*int64)(unsafe.Add(a, uint32(f+ay)))
	*(*int64)(unsafe.Add(a, uint32(e+ay))) = bi
	az = 48
	bj = *(*int64)(unsafe.Add(a, uint32(f+az)))
	*(*int64)(unsafe.Add(a, uint32(e+az))) = bj
	aA = 56
	bk = *(*int64)(unsafe.Add(a, uint32(f+aA)))
	*(*int64)(unsafe.Add(a, uint32(e+aA))) = bk
	aB = -64
	aC = f - aB
	if aC != ag {
		e = e - aB
		f = aC
		goto q
	}
c:
	return h
a:
	return 0
d:
	C = l0 + 32
	goto f
g:
	i = v
	j = o
r:
	E = 4
	aL = *(*int32)(unsafe.Add(a, uint32(j+E)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	F = 8
	G = *(*int32)(unsafe.Add(a, uint32(j+F)))
	*(*int32)(unsafe.Add(a, uint32(i+F))) = G
	*(*int32)(unsafe.Add(a, uint32(i+E))) = aL
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if G&65280 != 0 {
		goto s
	}
t:
	H = 12
	aN = *(*int32)(unsafe.Add(a, uint32(j+H)))
	*(*int32)(unsafe.Add(a, uint32(i+H))) = aN
	I = 16
	J = j + I
	if J != D {
		i = i + I
		j = J
		goto r
	}
	goto b
s:
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aM + 1
	goto t
h:
	p = v
	L = K
	q = o
u:
	a1 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(p))) = a2
	N = 16
	O = p + N
	P = q + N
	Q = L - 1
	if Q != 0 {
		p = O
		L = Q
		q = P
		goto u
	}
	R = O
	S = P
	goto i
k:
	ac = ab
	goto l
e:
	af = l0 + 32
	goto m
n:
	k = y
	l = s
v:
	ah = 4
	aY = *(*int32)(unsafe.Add(a, uint32(l+ah)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = 8
	aj = *(*int32)(unsafe.Add(a, uint32(l+ai)))
	*(*int32)(unsafe.Add(a, uint32(k+ai))) = aj
	*(*int32)(unsafe.Add(a, uint32(k+ah))) = aY
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if aj&65280 != 0 {
		goto w
	}
x:
	ak = 12
	a0 = *(*int32)(unsafe.Add(a, uint32(l+ak)))
	*(*int32)(unsafe.Add(a, uint32(k+ak))) = a0
	al = 16
	am = l + al
	if am != ag {
		k = k + al
		l = am
		goto v
	}
	goto c
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ + 1
	goto x
o:
	t = y
	ao = an
	u = s
y:
	bb = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(t))) = bc
	ap = 16
	aq = t + ap
	ar = u + ap
	as = ao - 1
	if as != 0 {
		t = aq
		ao = as
		u = ar
		goto y
	}
	at = aq
	au = ar
	goto p
}
func Fn2489(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, b, j, k, l, n, e, o, p, q, c, f, r, s, g int32
	var t, h, u, v, w, x int32
	d = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Fn2376(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if l == 8 {
		goto c
	}
	e = 0
d:
	o = Fn9566(m, k, e, 9069318, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	f = c - 32
	Fn2376(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c-24)))
	if s == 0 {
		goto e
	}
	h = c - 28
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, _consts[10])) = u
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < v {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c-20)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
b:
	m.G0 = b + 16
	return
a:
	return
c:
	e = l0 + 16
	goto d
e:
	g = 0
	Fn11878(m, g, 8598238, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	Fn2384(m, f, 9223247)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2490(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, b, j, k, l, n, e, o, p, q, c, f, r, s, g int32
	var t, h, u, v, w, x int32
	d = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Fn2376(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if l == 8 {
		goto c
	}
	e = 0
d:
	o = Fn9566(m, k, e, 9069318, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	f = c - 32
	Fn2376(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c-24)))
	if s == 0 {
		goto e
	}
	h = c - 28
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, _consts[10])) = u
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < v {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c-16)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
b:
	m.G0 = b + 16
	return
a:
	return
c:
	e = l0 + 16
	goto d
e:
	g = 0
	Fn11878(m, g, 8598238, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	Fn2384(m, f, 9223281)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2607(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, j, b, k, l, n, o, f, p, q, r, c, g, s, h, i int32
	var t, d, u, v, w, x int32
	var y float64
	e = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	Fn2376(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if n == 8 {
		goto c
	}
	f = 0
d:
	p = Fn9566(m, l, f, 9069318, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	g = c - 16
	Fn2376(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if h == 0 {
		goto e
	}
	d = c - 12
	y = Fn22885(m, h, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[10])) = v
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < w {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = y
b:
	m.G0 = b + 16
	return
a:
	return
c:
	f = l0 + 16
	goto d
e:
	i = 0
	Fn11878(m, i, 8622578, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	Fn2384(m, g, 8821863)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2608(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, r, b, s, t, u, v, j, w, x, y, f, k, z, c, l int32
	var A, d, B, n, o, C, D, g, E, F, G, H, I int32
	var e, p, q, h float64
	i = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	Fn2376(m, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	v = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if u == 8 {
		goto e
	}
	j = 0
f:
	w = Fn9566(m, t, j, 8950007, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	k = f - 16
	Fn2376(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if c == 0 {
		goto g
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+24))
	d = f - 12
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B <= 0 {
		goto h
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[10])) = G
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < H {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
c:
	m.G0 = b + 32
	return
a:
	return
e:
	j = l0 + 16
	goto f
g:
	l = 0
	Fn11878(m, l, 8622578, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto b
h:
	p = float64(1.838821689216e+17)
	if base.F64_gt(e, p) != 0 {
		goto k
	}
	q = float64(-1.84303902528e+17)
	if base.F64_lt(e, q) != 0 {
		goto l
	}
	C = Fn25785(m, e)
	a = m.M
	if C != 0 {
		goto j
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	h = e
	g = D
d:
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = h
	E = g&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(E)
	base.MemoryFill(m, c+4, int32(0), int32(120))
	F = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(F)
	goto b
k:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if n&16 != 0 {
		h = p
		g = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto b
l:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if o&16 != 0 {
		h = q
		g = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto b
i:
	Fn2384(m, k, 8927497)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn2624(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, j, b, k, l, n, o, e, p, q, r, c, f, s, g, h int32
	var t, u, i, v, w, x int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Fn2376(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if n == 8 {
		goto c
	}
	e = 0
d:
	p = Fn9566(m, l, e, 9069318, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	f = c - 16
	Fn2376(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if g == 0 {
		goto e
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(g)+141)))
	i = c - 12
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, _consts[10])) = v
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < w {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = int32(uint32(u)>>3) & 15
b:
	m.G0 = b + 16
	return
a:
	return
c:
	e = l0 + 16
	goto d
e:
	h = 0
	Fn11878(m, h, 8622578, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	Fn2384(m, f, 8924711)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2635(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, k, b, l, n, o, p, g, q, r, s, c, h, t, d, i int32
	var u, e, v, w, x, y, z, A, B, j int32
	f = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	Fn2376(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if o == 8 {
		goto c
	}
	g = 0
d:
	q = Fn9566(m, n, g, 9069318, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	h = c - 16
	Fn2376(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if d == 0 {
		goto e
	}
	e = c - 12
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+48))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[10])) = z
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < A {
		goto f
	}
	if x != 0 {
		goto g
	}
	j = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
b:
	m.G0 = b + 16
	return
a:
	return
c:
	g = l0 + 16
	goto d
e:
	i = 0
	Fn11878(m, i, 8622578, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	Fn2384(m, h, 8880535)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	j = 3
	goto h
}
func Fn2658(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, j, b, k, l, n, o, f, p, q, r, c, g, s, h, i int32
	var t, d, u, v, w, x int32
	var y float64
	e = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn2376(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if n == 8 {
		goto c
	}
	f = 0
d:
	p = Fn9566(m, l, f, 8950007, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	g = c - 16
	Fn2376(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if h == 0 {
		goto e
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+24))
	d = c - 12
	Fn23323(m, h, y, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[10])) = v
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < w {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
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
	Fn11878(m, i, 8622578, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	Fn2384(m, g, 8880510)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2814(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, g, h, i, c, j, k, l, n, d int32
	if l0 == 0 {
		goto a
	}
	a = Fn28022(m, l0)
	b = m.M
	if a == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if base.B2i32(e != 95)&base.B2i32(e != 45) != 0 {
		goto d
	}
	if uint32(a) < 3 {
		goto d
	}
	f = 1
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	if g == 45 {
		d = f
		goto b
	}
	if g != 95 {
		goto e
	}
	d = f
b:
	return d
a:
	d = -1
	goto b
e:
	h = 0
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if i == 45 {
		d = h
		goto b
	}
	if i == 95 {
		d = h
		goto b
	}
	if a == 2 {
		goto a
	}
	c = 2
f:
	j = l0 + c
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if base.B2i32(k != 95)&base.B2i32(k != 45) != 0 {
		goto c
	}
	if uint32(a) <= uint32(c+2) {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(j+2))))
	if base.B2i32(l != 95)&base.B2i32(l != 45) != 0 {
		goto c
	}
	return c + 1
d:
	if a == 1 {
		goto a
	}
	goto e
c:
	n = c + 1
	if a != n {
		c = n
		goto f
	}
	goto a
	goto a
}
func Fn2852(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, t, b, g, u, h, v, c, i, j, k, l, w, x, n, o int32
	var p, q, y, r, z, A, e, f, B, C, s int32
	d = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	g = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != g {
		goto c
	}
	c = l0 + 48
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if i == 6 {
		goto d
	}
	if i == 4 {
		goto e
	}
	l = 1
	w = Fn9560(m, c, b+12, b+8, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	n = c
	o = l
	p = 9
	q = 28
g:
	Fn9530(m, p, o, 0, q, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	s = -1
h:
	m.G0 = b + 16
	return s
b:
	B = Fn2855(m, l1, e, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = B
	goto h
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = A
	f = z
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	e = r
	f = 0
	goto b
c:
	h = 1
	Fn9529(m, h, h)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		n = d
		o = d
		p = g
		q = 0
		goto g
	}
a:
	return 0
e:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	e = j
	f = k
	goto b
}
func Fn2891(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, c, i, j, k, a, l, e, n, o, p, d, q, f, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	Fn2376(m, 0)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = Fn2852(m, l0, c+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == -1 {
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
		d = 4756
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[22]))))
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+o<<1)+uint32(_consts[23]))))
	d = a&31 + p<<2
a:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(d<<1)+uint32(_consts[23]))))
	if q&31 != 0 {
		goto f
	}
	f = 2
g:
	g = f
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
	m.G0 = c + 16
	return
b:
	return
c:
	g = 1
	goto h
d:
	l = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[23]))))
	d = a&31 + l<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[23]))))
	d = a&31 + n<<2
	goto a
i:
	e = 640
	goto j
f:
	f = 3
	goto g
}
func Fn2970(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, l, f, c, A, d, n, e, B, o, C, p, D, q, g int32
	var h, r, s, i, t, u, E, v, w, x, y, z, j int32
	b = 0
	if l1 != 0 {
		goto a
	}
	j = 0
b:
	return (j ^ int32(uint32(j)>>11)) * 32769
a:
	k = l1 & 3
	if 4 <= uint32(l1) {
		goto c
	}
	r = b
	s = b
d:
	i = l0 + s
	t = r
	u = k
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = (t + E) * 1025
	w = int32(uint32(v)>>6) ^ v
	x = 1
	y = u - x
	if y != 0 {
		i = i + x
		t = w
		u = y
		goto e
	}
	z = w
f:
	j = z * 9
	goto b
c:
	l = b
	f = b
g:
	c = l0 + f
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	d = 1025
	n = (l + A) * d
	e = 6
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	o = (int32(uint32(n)>>(uint(e)%32)) ^ n + B) * d
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	p = (int32(uint32(o)>>(uint(e)%32)) ^ o + C) * d
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	q = (int32(uint32(p)>>(uint(e)%32)) ^ p + D) * d
	g = int32(uint32(q)>>(uint(e)%32)) ^ q
	h = f + 4
	if l1&-4 != h {
		l = g
		f = h
		goto g
	}
	if k == 0 {
		z = g
		goto f
	}
	r = g
	s = h
	goto d
}
func Fn3452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, f, d, l, n, t, u, v, g, o, p, c, w, x, y int32
	var z, q, h, i, r, e, A, s, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	b = l2 - l1
	if b != 0 {
		goto a
	}
b:
	p = k + b
c:
	c = p
d:
	if c == 0 {
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if y == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(q) < uint32(h+b) {
		goto g
	}
	j = h
h:
	if b != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + j
	return l2
a:
	f = l1
	d = k
	l = b
k:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n == 0 {
		p = d
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[24]))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[24]))))
	if t != v {
		goto l
	}
	g = 1
	o = l - g
	if o != 0 {
		f = f + g
		d = d + g
		l = o
		goto k
	}
	goto b
l:
	c = 0
	goto d
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, w, l1, 18)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 2577
		return l1
	}
m:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2597
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	return l1 + (c - z)
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	r = b + q - i + 4096
	e = Fn3535(m, i, r)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = e
	if e == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = e + r
	s = e + (h - i)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = s
	j = s
	goto h
i:
	base.MemoryCopy(m, j, l1, b)
	goto j
}
func Fn3815(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, u, v, c, h, i, e, j, k, w, x, y, l, z, A, B int32
	var C, n, D, o, d, f, p, q, E, F, G, r, H, s, g, t int32
	var I, J, K, L int32
	_ = J
	b = 0
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < b {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	if c == h {
		g = b
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if c != 1 {
		goto e
	}
	p = b
	q = b
f:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p+i))))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = m.T0[G].(func(*base.Module, int32, int32) int32)(m, E, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if r != 0 {
		goto g
	}
	s = q
h:
	g = s
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if t != 0 {
		goto i
	}
c:
	L = m.G0
	m.G0 = L + 32
	return g
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = b
	j = b
j:
	k = e + i
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = m.T0[y].(func(*base.Module, int32, int32) int32)(m, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = m.T0[C].(func(*base.Module, int32, int32) int32)(m, A, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l != 0 {
		goto k
	}
	o = j
l:
	if n != 0 {
		goto m
	}
	d = o
n:
	f = e + 2
	if c&-2 != f {
		e = f
		j = d
		goto j
	}
	if c&1 == 0 {
		g = d
		goto b
	}
	p = f
	q = d
	goto f
a:
	return 0
k:
	o = l
	goto l
m:
	d = n
	goto n
g:
	s = r
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	J = m.T0[t].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3973(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, e, k, l, n, c, d, o, p, q, r, s int32
	var t, u, f, v, w, x int32
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if i == 8 {
		goto c
	}
	e = 0
d:
	k = Fn9566(m, h, e, 9069318, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	d = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if d == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(r) <= 1 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(f)+76))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
b:
	m.G0 = b + 48
	return
c:
	e = l0 + 16
	goto d
a:
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	Fn11878(m, 0, 8916315, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3975(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o, p, e, q, c, d, r, f int32
	var s int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if h == 8 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	n = Fn9565(m, k, 9291220, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == 0 {
		goto c
	}
	e = 0
	Fn8929(m, e, 8192, 8910597, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	c = Fn28022(m, 9211873)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(s)
b:
	m.G0 = b + 16
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
		goto c
	}
	Fn9528(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	return
e:
	base.MemoryCopy(m, f, int32(9211873), c)
	goto f
}
func Fn3988(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, e, l, n, o, c, d, p, q, r, s, t int32
	var u, v, w, f, x, y, z, A, g int32
	h = m.G0
	b = h - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if j == 8 {
		goto c
	}
	e = 0
d:
	l = Fn9566(m, i, e, 9069318, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	d = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if d == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(s) <= 1 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+24))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto g
	}
	g = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
b:
	m.G0 = b + 48
	return
c:
	e = l0 + 16
	goto d
a:
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	Fn11878(m, 0, 8916315, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	g = 3
	goto h
}
func Fn3990(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, e, k, l, n, c, d, o, p, q, r, s int32
	var t, u, f, v, w, x int32
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if i == 8 {
		goto c
	}
	e = 0
d:
	k = Fn9566(m, h, e, 9069318, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	d = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if d == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(r) <= 1 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(f)+60))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
b:
	m.G0 = b + 48
	return
c:
	e = l0 + 16
	goto d
a:
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	Fn11878(m, 0, 8916315, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4004(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, e, k, l, n, c, d, o, p, q, r, s int32
	var t, u, v, f, w, x, y, z int32
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if i == 8 {
		goto c
	}
	e = 0
d:
	k = Fn9566(m, h, e, 9069318, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	d = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if d == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(r) <= 1 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+100))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
b:
	m.G0 = b + 48
	return
c:
	e = l0 + 16
	goto d
a:
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	Fn11878(m, 0, 8916315, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4007(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, e, k, l, n, c, d, o, p, q, r, s int32
	var t, u, v, f, w, x, y, z int32
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if i == 8 {
		goto c
	}
	e = 0
d:
	k = Fn9566(m, h, e, 9069318, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	d = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if d == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(r) <= 1 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+96))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
b:
	m.G0 = b + 48
	return
c:
	e = l0 + 16
	goto d
a:
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	Fn11878(m, 0, 8916315, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4008(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, e, l, n, o, c, d, p, q, r, s, t int32
	var u, v, w, f, x, y, z, A, g int32
	h = m.G0
	b = h - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if j == 8 {
		goto c
	}
	e = 0
d:
	l = Fn9566(m, i, e, 9069318, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	d = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if d == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(s) <= 1 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+40))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto g
	}
	g = 3
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
b:
	m.G0 = b + 48
	return
c:
	e = l0 + 16
	goto d
a:
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	Fn11878(m, 0, 8916315, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	g = 2
	goto h
}
func Fn4017(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, e, k, l, n, c, d, o, p, q, r, s int32
	var t, u, v, f, w, x, y, z int32
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if i == 8 {
		goto c
	}
	e = 0
d:
	k = Fn9566(m, h, e, 9069318, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	d = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if d == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+108))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
b:
	m.G0 = b + 48
	return
c:
	e = l0 + 16
	goto d
a:
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	Fn11878(m, 0, 8916315, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4094(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, e, f, g, p, q, r, s, h, i, t, u, j, v, w, k int32
	var x, b, c, y, l, n, z, d int32
	o = m.G0
	e = o - 16
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if s == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(j)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+112))
	k = m.T0[w].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	b = Fn28022(m, k)
	a = m.M
	c = Fn9490(m, b&-8+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	n = c + 16
	if b != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b+n))) = uint8(z)
	d = l
a:
	m.G0 = e + 16
	return d
c:
	g = -1
	if l2 != 0 {
		d = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	Fn11878(m, 0, 8916315, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		d = g
		goto a
	}
b:
	return 0
d:
	h = -1
	if l2 != 0 {
		d = h
		goto a
	}
	i = 0
	Fn11878(m, i, 8479556, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	d = h
	goto a
e:
	base.MemoryCopy(m, n, k, b)
	goto f
}
func Fn4096(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, e, f, g, p, q, r, s, h, i, t, u, j, v, w, k int32
	var x, b, c, y, l, n, z, d int32
	o = m.G0
	e = o - 16
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if s == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(j)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+116))
	k = m.T0[w].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	b = Fn28022(m, k)
	a = m.M
	c = Fn9490(m, b&-8+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	n = c + 16
	if b != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b+n))) = uint8(z)
	d = l
a:
	m.G0 = e + 16
	return d
c:
	g = -1
	if l2 != 0 {
		d = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	Fn11878(m, 0, 8916315, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		d = g
		goto a
	}
b:
	return 0
d:
	h = -1
	if l2 != 0 {
		d = h
		goto a
	}
	i = 0
	Fn11878(m, i, 8479556, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	d = h
	goto a
e:
	base.MemoryCopy(m, n, k, b)
	goto f
}
func Fn4121(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, c, p, h, E, q, F, r, G, d, s, H, b, i, t, I int32
	var J, j, k, K, u, l, v, e, f, L, w, N, O, x, n, y int32
	var o, g, P, Q, R, S, z, T, A, U, V, B, C int32
	_, _ = I, U
	D = m.G0
	c = D - 16
	m.G0 = c
	p = l0 - 4
	h = *(*int32)(unsafe.Add(a, uint32(p)))
	E = *(*int32)(unsafe.Add(a, uint32(h)+24))
	q = Fn11264(m, E+1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if r != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	m.G0 = c + 16
	return q
a:
	return 0
g:
	G = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d = G + 20
	s = r * 24
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d-12))))
	if H == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	if i == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t == 0 {
		goto j
	}
	j = t
k:
	k = *(*int32)(unsafe.Add(a, uint32(i)+16))
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	u = *(*int32)(unsafe.Add(a, uint32(k+(K|j)<<2)))
	if u == -1 {
		goto l
	}
	l = u + k
	v = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if v == b {
		o = l
		goto e
	}
	e = l
	f = v
m:
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if L != j {
		goto c
	}
	if f == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w != N {
		goto c
	}
	O = Fn28009(m, f+16, b+16, w)
	a = m.M
	if O == 0 {
		o = e
		goto e
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if x == -1 {
		goto n
	}
	n = x + k
	y = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if y != b {
		e = n
		f = y
		goto m
	}
	o = n
e:
	g = o
f:
	if g == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, l0-8, c, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto b
	}
	A = c
o:
	U = Fn11291(m, q, b, A)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	B = 24
	C = s - B
	if C != 0 {
		d = d + B
		s = C
		goto i
	}
	goto h
d:
	z = Fn11558(m, l0, b, 3, 0, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if z == 25638056 {
		goto b
	}
	A = z
	goto o
j:
	I = Fn11774(m, b)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = J
	goto k
l:
	g = 0
	goto f
n:
	g = 0
	goto f
}
func Fn4369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	h := m.M
	var i, j, e, f, d, g, l, n, c, a, k, o, b int32
	i = 8506283
	if 1023 < uint32(l1) {
		a = i
		goto a
	}
	j = 15
	e = l1 & j
	if e != 0 {
		goto f
	}
	f = l0 & j
g:
	if e != 0 {
		goto h
	}
	d = l0 & -16
i:
	if d == 0 {
		goto c
	}
	if f == 8 {
		goto d
	}
	if d&896 == 0 {
		goto d
	}
	a = 9040801
a:
	k = 0
	Fn9538(m, l2, a, k)
	h = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	b = k
b:
	return b
f:
	f = e
	goto g
c:
	c = 1
	switch f - c {
	case 0:
		goto j
	case 1, 2, 3, 4, 5, 6, 7, 10, 11:
		b = c
		goto b
	case 8:
		goto k
	case 9:
		goto l
	default:
		a = i
		goto a
	}
h:
	d = l1 & 1008
	goto i
d:
	if d&512 == 0 {
		goto c
	}
	g = 0
	Fn8929(m, g, 8192, 8913185, g)
	h = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(h, _consts[28]))
	if n != 0 {
		b = g
		goto b
	}
	goto c
e:
	return 0
k:
	if l3 == 0 {
		b = c
		goto b
	}
	a = 9255908
	goto a
j:
	if l3 == 0 {
		b = c
		goto b
	}
	a = 9255847
	goto a
l:
	if l3 != 0 {
		b = c
		goto b
	}
	a = 9255784
	goto a
}
func Fn4372(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, l, n, o, p, q, r, s, t, u, v, w, e, g, h int32
	var x, y, f, i, z, c, A, B, C, D, E, F, G, j, b int32
	d = 0
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if k&33 != 1 {
		b = d
		goto a
	}
	l = Fn4366(m, l0, 4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		b = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		b = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == 0 {
		goto d
	}
e:
	v = Fn4366(m, l0, 5)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v == 0 {
		b = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto f
	}
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if h == 0 {
		b = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = y
	i = h
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if z == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if A < 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if B != 10 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11805(m, C+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Fn4373(m, l0, E+8, F, c+52)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
c:
	j = i - 1
	if j != 0 {
		f = f + (x<<1&8 ^ 24)
		i = j
		goto g
	}
	b = g
a:
	return b
b:
	return 0
d:
	t = Fn4362(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		b = d
		goto a
	}
	goto e
f:
	return 1
}
func Fn4384(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, d, D, E, e, l, F, G, H, I, J, K, h, L, n, o int32
	var i, b, j, c, p, k, q, r, f, g, s, t, N, u, O, v int32
	var P, Q, w, x, y, z, A, R, B int32
	C = m.G0
	d = C - 16
	m.G0 = d
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = e - 24
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if F == 0 {
		goto f
	}
	J = Fn11261(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	h = e - 80
	Fn9597(m, l1, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = 9211274
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if o == 0 {
		goto g
	}
	i = h + 1
	b = n
	j = 5
	c = o
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c != p {
		f = b
		g = c
		goto b
	}
	if p == 0 {
		f = b
		g = c
		goto b
	}
	if j == 0 {
		f = b
		g = c
		goto b
	}
	k = 1
	q = b + k
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if r != 0 {
		i = i + k
		b = q
		j = j - k
		c = r
		goto h
	}
	f = q
	g = 0
b:
	s = f
	t = g
i:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if t-N == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(O)+36))
	if v == 0 {
		goto d
	}
	m.T0[v].(func(*base.Module, int32, int32, int32))(m, u, e-88, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if 2 < w {
		goto c
	}
	x = 1
	y = 3 - w
	if y <= x {
		goto j
	}
	z = y
k:
	A = z
l:
	Fn9592(m, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	B = A - 1
	if B != 0 {
		A = B
		goto l
	}
c:
	m.G0 = d + 16
	return
e:
	Fn9528(m)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto c
	}
a:
	return
f:
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 16
	Fn11878(m, 0, 8895041, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
g:
	s = n
	t = 0
	goto i
j:
	z = x
	goto k
}
func Fn4391(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, c, f, g, k, l, n, d, o, p, q, e, r int32
	var s, t, u, v, w, x int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = c - 24
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto e
	}
	d = c - 88
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if p == 0 {
		goto f
	}
	e = c - 80
	r = int32(*(*uint16)(unsafe.Add(a, _consts[29])))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(r)
	s = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	t = Fn4392(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 16
	return
d:
	Fn9528(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	return
e:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 16
	Fn11878(m, 0, 8895041, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
f:
	Fn4331(m, g, d, 9205610, 8508069)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	v = Fn28015(m, e, 9211274)
	a = m.M
	if v != 0 {
		goto h
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn4332(m, w, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, e, f, k, g, w, x, y, c, h, l, z, A, B, n, C int32
	var o, D, p, q, d, E, F, r, i, b, G, H, I, J, s, t int32
	var K, L, N, O, P, u, Q, j int32
	v = m.G0
	e = v - 16
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = 1
	g = Fn9498(m, k, 12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(l2))) = 22764396
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+14)))
	y = x | 12
	*(*uint16)(unsafe.Add(a, uint32(l2)+14)) = uint16(y)
	if l3 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	h = 10
	l = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if z&4 != 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = *(*int32)(unsafe.Add(a, uint32(o+(D|h)<<2)))
	if p == -1 {
		i = l
		goto c
	}
	q = p
h:
	d = q + o
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if E != h {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if F != 0 {
		goto d
	}
	b = d
e:
	if b == 0 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if G == 4 {
		goto i
	}
	I = Fn11642(m, b, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	s = I
j:
	if s == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	t = 0
	Fn4517(m, l0, t, 8979637, 187)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = t
f:
	m.G0 = e + 16
	return j
a:
	return 0
b:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = Fn19979(m, L, l1+16, N, g+4, e+12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		j = k
		goto f
	}
	u = 0
	Fn4517(m, l0, u, 8979637, 196)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = u
	goto f
c:
	b = i
	goto e
g:
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(h) < uint32(A) {
		goto k
	}
l:
	b = 0
	goto e
k:
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = B + 160
	C = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if C != 0 {
		i = n
		goto c
	}
	goto l
m:
	i = l
	goto c
d:
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if r != -1 {
		q = r
		goto h
	}
	goto m
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	s = H
	goto j
}
func Fn4655(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, o, z, c, A, d, b, B, i, e, C, p, D, j, k, q int32
	var r, s, f, t, g, u, E, l, h, v, F, G, n, H, I, J int32
	var K, L, w, x int32
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[31]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 8 {
		goto e
	}
	n = b
f:
	if n == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9530(m, 3, 1, I+16, 0, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
d:
	o = 1
	Fn9529(m, o, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return
	}
a:
	return
h:
	Fn27129(m, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if h == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+256))
	w = L
j:
	if w == 1 {
		goto k
	}
	x = 3
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		l = i
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if e == b {
		l = i
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if C&1 != 0 {
		goto m
	}
	s = e
n:
	f = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = base.B2i32(f == b)
	if f == b {
		g = t
		goto b
	}
	if f != 0 {
		s = f
		goto n
	}
	g = t
b:
	u = g
o:
	if u == 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	l = E
c:
	h = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if h != 0 {
		goto h
	}
	v = 0
	Fn11878(m, v, 8916859, v)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
p:
	G = *(*int32)(unsafe.Add(a, _consts[31]))
	n = G
	goto f
m:
	p = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if p == 0 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+288))
	j = D
	k = p - 1
r:
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	r = base.B2i32(q == b)
	if q == b {
		g = r
		goto b
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto r
	}
	g = r
	goto b
q:
	u = 0
	goto o
g:
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
i:
	w = 1
	goto j
k:
	x = 2
	goto l
}
func Fn4749(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, d, o, p, c, q, e, r, s, t, u, f int32
	var v, g, w, h, x, i, y, z int32
	_, _ = r, y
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
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	c = *(*int32)(unsafe.Add(a, uint32(d-p)))
	if c == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch t - 1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
	x = *(*int32)(unsafe.Add(a, _consts[33]))
	i = 0
	y = Fn10008(m, x, i, 8931729, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
c:
	q = *(*int32)(unsafe.Add(a, _consts[32]))
	e = 0
	r = Fn10008(m, q, e, 8490653, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
d:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c)+228)))
	if w&96 != 0 {
		goto g
	}
	h = 3
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	goto a
f:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c)+228)))
	if v&32 != 0 {
		goto i
	}
	g = 2
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto a
e:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c)+228)))
	if u&64 != 0 {
		goto k
	}
	f = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	goto a
k:
	f = 3
	goto l
i:
	g = 3
	goto j
g:
	h = 2
	goto h
}
func Fn4892(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, e, n, i, f, b, o, p, q, r, d, s, j, t, c int32
	var u, v, k, w, l, x int32
	g = l2
e:
	h = 0
	if g == h {
		f = h
		goto c
	}
	e = g
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e+(l1-1)))))
	if 47 != n {
		goto g
	}
	f = l1 + e - 1
c:
	if f == 0 {
		goto d
	}
	b = f - l1
	if b == 0 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if o&128 != 0 {
		goto h
	}
	d = Fn9490(m, b&-8+24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if b != 0 {
		goto i
	}
j:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(b+j))) = uint8(t)
	c = d
k:
	u = Fn11305(m, l0+80, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k&64 != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	l = w - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto b
	}
	if k&128 != 0 {
		goto l
	}
	Fn9443(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	if u != 0 {
		g = b
		goto e
	}
d:
	return
g:
	i = e - 1
	if i != 0 {
		e = i
		goto f
	}
	f = h
	goto c
h:
	p = *(*int32)(unsafe.Add(a, _consts[34]))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l1, b, 1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto k
	}
a:
	return
i:
	base.MemoryCopy(m, j, l1, b)
	goto j
l:
	Fn28045(m, c)
	a = m.M
	goto b
}
func Fn4928(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, d, k, l, e, n, o, f, p, q, r, g, c, h, s int32
	var t, i, u, v, w, x, y int32
	_ = v
	j = m.G0
	b = j - 16
	m.G0 = b
	d = Fn11261(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn11270(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto c
	}
	Fn9578(m, l1, 8827883, 4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f != 0 {
		goto e
	}
	Fn9578(m, l1, 8876866, 6)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	if g != 0 {
		goto g
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = Fn11300(m, u, 8521332, 7, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn9577(m, l1, 8893322, 3, x)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
c:
	Fn9582(m, l1, 8827883, 4, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto d
e:
	Fn9582(m, l1, 8876866, 6, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto f
g:
	c = 4
	h = g
h:
	Fn9597(m, b, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(t+c)))
	if i != 0 {
		c = c + 4
		h = i
		goto h
	}
	goto b
	goto b
}
func Fn4936(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, s, b, t, f, u, d, v, w, g, h, x, i, e, y, z int32
	var A, j, B, C, k, l, n, o, p, q, r, D int32
	c = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 2 {
		goto e
	}
	d = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 6 {
		goto f
	}
	g = 1
	h = Fn9547(m, d, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if h != 0 {
		i = h
		goto b
	}
	k = d
	l = g
	n = 4
g:
	o = k
	p = n
	q = l
	r = 9
h:
	Fn9530(m, r, q, 0, p, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
d:
	if y == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 63
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
e:
	f = 2
	Fn9529(m, f, f)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		o = c
		p = c
		q = c
		r = 1
		goto h
	}
a:
	return
b:
	e = l0 - -64
	y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if z == 4 {
		goto j
	}
	j = 2
	B = Fn9553(m, e, b+12, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto d
	}
	k = e
	l = j
	n = 0
	goto g
f:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	i = w
	goto b
j:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn5318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, i, j, k, l, n, o, p, c int32
	d = m.G0
	a = d - 80
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a+52))) = a + 56
	*(*int32)(unsafe.Add(b, uint32(a+48))) = a + 68
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = a + 60
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = a + 72
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = a - -64
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = a + 76
	f = Fn9565(m, e, 8509706, a+32)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != -1 {
		goto b
	}
	c = -1
c:
	m.G0 = a + 80
	return c
a:
	return 0
b:
	h = *(*int32)(unsafe.Add(b, uint32(a)+68))
	*(*int32)(unsafe.Add(b, uint32(a+16))) = h
	i = *(*int32)(unsafe.Add(b, uint32(a)+56))
	*(*int32)(unsafe.Add(b, uint32(a+20))) = i
	j = *(*int32)(unsafe.Add(b, uint32(a)+76))
	*(*int32)(unsafe.Add(b, uint32(a))) = j
	k = *(*int32)(unsafe.Add(b, uint32(a)+64))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = k
	l = *(*int32)(unsafe.Add(b, uint32(a)+72))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l
	n = *(*int32)(unsafe.Add(b, uint32(a)+60))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = n
	o = Fn5476(m, l1, l5, l3, l2, 8509744, a)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = o
	c = 0
	goto c
}
func Fn5477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, c, j, k, b, l, f, n, o, p, q, r, s, e, g, t int32
	var h, u, v, w, x, y, d int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if j != 1 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if k&254 != 4 {
		goto c
	}
	b = Fn11655(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	f = b + 16
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if n&64 != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = Fn9500(m, f, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	e = 1
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g&64 != 0 {
		d = e
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	h = t - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		d = e
		goto a
	}
	if g&128 != 0 {
		goto e
	}
	Fn9443(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	d = e
a:
	m.G0 = c + 16
	return d
c:
	v = Fn5479(m, l0, l1, c+8, c+12)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(l2))) = x
		y = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = y
		d = v
		goto a
	}
b:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	d = 0
	goto a
e:
	Fn28045(m, b)
	a = m.M
	d = e
	goto a
}
func Fn5487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var at, au, J, av, f, q, K, h, r, aw, s, L, i, ax, N, t int32
	var c, b, u, j, ay, O, g, P, d, az, Q, R, k, S, v, w int32
	var aA, aB, T, l, U, aC, x, V, W, X, Y, y, aD, Z, aE, aa int32
	var n, ab, z, A, aF, aG, ac, o, ad, aH, B, ae, af, ag, ah, C int32
	var aI, ai, aJ, aj, ak, D, al, E, F, aK, am, p, an, ao, G, aL int32
	var aM, H, ap, aq, I, aN, ar, aO, e, aP, aQ, aR, aS, aT, as, aU int32
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if at == 6 {
		goto h
	}
	J = Fn11655(m, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	f = J
	q = J
i:
	K = q + 16
	h = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+108))
	if r == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = aw + h
	L = 1
	i = Fn9498(m, s+L, L)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+108))
	t = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if t != 0 {
		goto k
	}
l:
	if h == 0 {
		c = i
		b = s
		goto e
	}
	base.MemoryCopy(m, i+t, K, h)
	c = i
	b = s
e:
	if l3 != 0 {
		goto m
	}
n:
	Fn5446(m, l0, c, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if r != 0 {
		goto o
	}
f:
	if f == 0 {
		goto d
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aS&64 != 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	as = aT - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto d
	}
	Fn9443(m, f)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
d:
	return
h:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 0
	q = au
	goto i
b:
	return
j:
	c = K
	b = h
	goto e
k:
	base.MemoryCopy(m, i, N+16, t)
	goto l
m:
	u = 0
	if b <= u {
		g = u
		goto g
	}
	j = u
p:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c+j))))
	if ay == 123 {
		g = j
		goto g
	}
	O = j + 1
	if b != O {
		j = O
		goto p
	}
q:
	if b <= 0 {
		goto r
	}
	R = 0
	if b != 1 {
		goto s
	}
	Y = c
	y = R
t:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	Z = 8
	aE = int32(*(*uint16)(unsafe.Add(a, uint32((aD^int32(uint32(y&65280)>>(uint(Z)%32)))<<1)+uint32(_consts[35]))))
	e = aE ^ y<<(uint(Z)%32)
a:
	aP = e & 16383
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(aP)
	goto n
u:
	if d <= 0 {
		goto v
	}
	aj = c + g
	ak = 0
	if d != 1 {
		goto w
	}
	aq = aj
	I = ak
x:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1)))
	ar = 8
	aO = int32(*(*uint16)(unsafe.Add(a, uint32((aN^int32(uint32(I&65280)>>(uint(ar)%32)))<<1)+uint32(_consts[35]))))
	e = aO ^ I<<(uint(ar)%32)
	goto a
c:
	if b <= 0 {
		goto y
	}
	aa = 0
	if b != 1 {
		goto z
	}
	ah = c
	C = aa
A:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	ai = 8
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32((aI^int32(uint32(C&65280)>>(uint(ai)%32)))<<1)+uint32(_consts[35]))))
	e = aJ ^ C<<(uint(ai)%32)
	goto a
B:
	if g^-1+b == d {
		goto c
	}
	if d != 0 {
		goto u
	}
	goto c
g:
	if b == g {
		goto q
	}
	P = g + 1
	if b <= P {
		goto c
	}
	d = 0
C:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d+(c+P)))))
	if az == 125 {
		goto B
	}
	Q = d + 1
	if g^-1+b != Q {
		d = Q
		goto C
	}
	goto c
r:
	e = 0
	goto a
s:
	k = c
	S = b & 2147483646
	v = R
D:
	w = 1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(k+w))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	T = 65280
	l = 8
	U = int32(*(*uint16)(unsafe.Add(a, uint32((aB^int32(uint32(v&T)>>(uint(l)%32)))<<(uint(w)%32))+uint32(_consts[35]))))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32((aA^int32(uint32((U^v<<(uint(l)%32))&T)>>(uint(l)%32)))<<(uint(w)%32))+uint32(_consts[35]))))
	x = aC ^ U<<(uint(l)%32)
	V = 2
	W = k + V
	X = S - V
	if X != 0 {
		k = W
		S = X
		v = x
		goto D
	}
	if b&1 == 0 {
		e = x
		goto a
	}
	Y = W
	y = x
	goto t
y:
	e = 0
	goto a
z:
	n = c
	ab = b & 2147483646
	z = aa
E:
	A = 1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(n+A))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ac = 65280
	o = 8
	ad = int32(*(*uint16)(unsafe.Add(a, uint32((aG^int32(uint32(z&ac)>>(uint(o)%32)))<<(uint(A)%32))+uint32(_consts[35]))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32((aF^int32(uint32((ad^z<<(uint(o)%32))&ac)>>(uint(o)%32)))<<(uint(A)%32))+uint32(_consts[35]))))
	B = aH ^ ad<<(uint(o)%32)
	ae = 2
	af = n + ae
	ag = ab - ae
	if ag != 0 {
		n = af
		ab = ag
		z = B
		goto E
	}
	if b&1 == 0 {
		e = B
		goto a
	}
	ah = af
	C = B
	goto A
v:
	e = 0
	goto a
w:
	D = aj
	al = d & 2147483646
	E = ak
F:
	F = 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(D+F))))
	am = 65280
	p = 8
	an = int32(*(*uint16)(unsafe.Add(a, uint32((aK^int32(uint32(E&am)>>(uint(p)%32)))<<(uint(F)%32))+uint32(_consts[35]))))
	ao = 2
	G = D + ao
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((an^E<<(uint(p)%32))&am)>>(uint(p)%32))^aL)<<(uint(F)%32))+uint32(_consts[35]))))
	H = aM ^ an<<(uint(p)%32)
	ap = al - ao
	if ap != 0 {
		D = G
		al = ap
		E = H
		goto F
	}
	if d&1 == 0 {
		e = H
		goto a
	}
	aq = G
	I = H
	goto x
o:
	Fn9443(m, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn5915(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, e, c, n, o, p, q, r, s, f, t, u, g, v, w, x int32
	var y, z, h, i, A, B, d, C, j, D, E, F, k, b int32
	l = m.G0
	e = l - 1024
	m.G0 = e
	c = -1
	if l0 == 0 {
		b = c
		goto a
	}
	n = Fn5550(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		b = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		b = c
		goto a
	}
	q = Fn5448(m, l0, 0, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		b = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = Fn9245(m, s, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if 0 < f {
		goto c
	}
d:
	if f != l2 {
		b = c
		goto a
	}
	g = 1
	v = Fn5448(m, l0, g, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v != 0 {
		b = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = Fn9246(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	h = 255
	i = y & h
	if i == h {
		b = c
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = A + 1
	if i != 43 {
		b = c
		goto a
	}
	B = m.G0
	d = B - 16
	m.G0 = d
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = Fn9249(m, C, e, 1024, d+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if j != 0 {
		goto e
	}
f:
	m.G0 = d + 16
	if j != 0 {
		goto g
	}
	k = -1
h:
	b = k
a:
	m.G0 = e + 1024
	return b
b:
	return 0
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = u + f
	goto d
e:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = E + F
	goto f
g:
	k = 0
	goto h
}
func Fn6068(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, n, c, e, o, p, f, q, g, r, s, t, h, u, v int32
	var b, d, w, x, i, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if c == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if r == 1 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(g)+68))
	b = v
e:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b+24))))
	if base.B2i32(2 <= uint32(d-63))&base.B2i32(d != 164) == 0 {
		goto f
	}
g:
	b = b + 28
	goto e
b:
	Fn9528(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
h:
	return
a:
	return
c:
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	if e != 0 {
		goto i
	}
j:
	f = 0
	Fn11878(m, f, 8491231, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
	return
i:
	o = *(*int32)(unsafe.Add(a, uint32(e)+16))
	p = *(*int32)(unsafe.Add(a, _consts[36]))
	if o == p {
		goto a
	}
	goto j
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if t != 0 {
		goto k
	}
	h = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	return
k:
	h = 3
	goto l
m:
	if d == 64 {
		goto n
	}
	j = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	goto a
f:
	w = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if w == u+1 {
		goto m
	}
	goto g
n:
	x = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if x != 0 {
		goto p
	}
	i = 2
q:
	j = i
	goto o
p:
	i = 3
	goto q
}
func Fn6145(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, z, A, B, e, j, C, D, k, E, F, G, H, l int32
	var I, J, n, c, o, K, p, q, r, f, g, s, L, t, N, u int32
	var h, v, i, w, d int32
	x = m.G0
	b = x - 16
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	z = Fn9565(m, y, 9053415, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(B-16)))
	if e == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = Fn11259(m, e+44, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		d = 3
		goto c
	}
	l = 2
	I = *(*int32)(unsafe.Add(a, _consts[37]))
	if e != I {
		d = l
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	n = *(*int32)(unsafe.Add(a, uint32(J)+100))
	c = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if c != K {
		d = l
		goto c
	}
	p = 16
	q = o + p
	r = n + p
	if q == r {
		goto g
	}
	if c == 0 {
		goto d
	}
	f = q
	g = r
	s = c
h:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[38]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[38]))))
	if t == u {
		goto i
	}
	i = t - u
e:
	if i != 0 {
		goto j
	}
	w = 3
k:
	d = w
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
b:
	m.G0 = b + 16
	return
a:
	return
f:
	j = *(*int32)(unsafe.Add(a, _consts[28]))
	if j != 0 {
		goto l
	}
m:
	k = 0
	Fn11878(m, k, 8491231, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
l:
	C = *(*int32)(unsafe.Add(a, uint32(j)+16))
	D = *(*int32)(unsafe.Add(a, _consts[36]))
	if C == D {
		goto b
	}
	goto m
g:
	i = 0
	goto e
d:
	i = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto e
i:
	h = 1
	v = s - h
	if v != 0 {
		f = f + h
		g = g + h
		s = v
		goto h
	}
	goto d
j:
	w = 2
	goto k
}
func Fn6184(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, n, e, f, o, p, g, q, b, r, h, s, t, u, d int32
	var i, c, v, w, j int32
	_ = t
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if e == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
e:
	return
b:
	Fn9528(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
c:
	f = *(*int32)(unsafe.Add(a, _consts[28]))
	if f != 0 {
		goto f
	}
g:
	g = 0
	Fn11878(m, g, 8491231, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = *(*int32)(unsafe.Add(a, _consts[36]))
	if o == p {
		goto e
	}
	goto g
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if r&268435456 != 0 {
		goto h
	}
	h = 25551368
i:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	t = Fn9574(m, l1, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(d-16))) = b
	*(*int32)(unsafe.Add(a, uint32(d-12))) = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = c
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if v&64 != 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
	j = 262
k:
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = j
	return
h:
	h = 25551364
	goto i
j:
	j = 6
	goto k
}
func Fn6191(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, r, h, i, s, t, j, u, k, d, l, g, e, v, n int32
	var f, b, c, w, o, x, y int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if h == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = k + 16
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = 0
	if l == g {
		f = g
		goto a
	}
	e = l
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e+(d-1)))))
	if 92 != v {
		goto f
	}
	f = d + e - 1
a:
	if f != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
h:
	return
c:
	Fn9528(m)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
b:
	return
d:
	i = *(*int32)(unsafe.Add(a, _consts[28]))
	if i != 0 {
		goto i
	}
j:
	j = 0
	Fn11878(m, j, 8491231, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	return
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	t = *(*int32)(unsafe.Add(a, _consts[36]))
	if s == t {
		goto h
	}
	goto j
f:
	n = e - 1
	if n != 0 {
		e = n
		goto e
	}
	f = g
	goto a
g:
	b = f - d
	c = Fn9490(m, b&-8+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	o = c + 16
	if b != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(b+o))) = uint8(x)
	return
k:
	base.MemoryCopy(m, o, d, b)
	goto l
}
func Fn6219(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, e, f, g, q, r, h, s, i, j, b, t, k, u, v int32
	var w, d, l, c, x, y, n int32
	_ = v
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(e-16)))
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i != 0 {
		goto d
	}
	j = e - 12
e:
	b = *(*int32)(unsafe.Add(a, uint32(j)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if t&268435456 != 0 {
		goto f
	}
	k = 25551368
g:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	v = Fn9574(m, l1, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(d-16))) = b
	*(*int32)(unsafe.Add(a, uint32(d-12))) = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = c
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x&64 != 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
	n = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = n
j:
	return
b:
	Fn9528(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		return
	}
a:
	return
c:
	g = *(*int32)(unsafe.Add(a, _consts[28]))
	if g != 0 {
		goto k
	}
l:
	h = 0
	Fn11878(m, h, 8491231, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
k:
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = *(*int32)(unsafe.Add(a, _consts[36]))
	if q == r {
		goto j
	}
	goto l
d:
	j = i + 20
	goto e
f:
	k = 25551364
	goto g
h:
	n = 6
	goto i
}
func Fn6225(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, q, e, f, r, s, g, t, b, h, i, u, v, j, k int32
	var w, x, y, c, z, l, n, d int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(q-16)))
	if e == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i&16 != 0 {
		goto e
	}
	if i&512 != 0 {
		d = 2
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+32))
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	c = x + (y-32)&-16
f:
	if c == 0 {
		d = 2
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	l = z
g:
	if l&255 != 0 {
		goto h
	}
	n = 2
i:
	d = n
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
j:
	return
b:
	Fn9528(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		return
	}
k:
	return
c:
	f = *(*int32)(unsafe.Add(a, _consts[28]))
	if f != 0 {
		goto l
	}
m:
	g = 0
	Fn11878(m, g, 8491231, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto k
	}
	return
l:
	r = *(*int32)(unsafe.Add(a, uint32(f)+16))
	s = *(*int32)(unsafe.Add(a, _consts[36]))
	if r == s {
		goto j
	}
	goto m
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(h)+36))
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	j = u + v<<4
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if k != 12 {
		l = k
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	c = w
	goto f
h:
	n = 3
	goto i
}
func Fn6262(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, r, h, i, s, t, j, u, v, k, d, l, g, e, w int32
	var n, f, b, c, x, o, y, z int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if h == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	k = *(*int32)(unsafe.Add(a, uint32(v)))
	d = k + 16
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = 0
	if l == g {
		f = g
		goto a
	}
	e = l
e:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e+(d-1)))))
	if 92 != w {
		goto f
	}
	f = d + e - 1
a:
	if f != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
h:
	return
c:
	Fn9528(m)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
b:
	return
d:
	i = *(*int32)(unsafe.Add(a, _consts[28]))
	if i != 0 {
		goto i
	}
j:
	j = 0
	Fn11878(m, j, 8491231, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	return
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	t = *(*int32)(unsafe.Add(a, _consts[36]))
	if s == t {
		goto h
	}
	goto j
f:
	n = e - 1
	if n != 0 {
		e = n
		goto e
	}
	f = g
	goto a
g:
	b = f - d
	c = Fn9490(m, b&-8+24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	o = c + 16
	if b != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(b+o))) = uint8(y)
	return
k:
	base.MemoryCopy(m, o, d, b)
	goto l
}
func Fn6286(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, r, h, i, s, t, j, u, k, d, l, g, e, v, n int32
	var f, b, c, w, o, x, y int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if h == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d = k + 16
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = 0
	if l == g {
		f = g
		goto a
	}
	e = l
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e+(d-1)))))
	if 92 != v {
		goto f
	}
	f = d + e - 1
a:
	if f != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
h:
	return
c:
	Fn9528(m)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
b:
	return
d:
	i = *(*int32)(unsafe.Add(a, _consts[28]))
	if i != 0 {
		goto i
	}
j:
	j = 0
	Fn11878(m, j, 8491231, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	return
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	t = *(*int32)(unsafe.Add(a, _consts[36]))
	if s == t {
		goto h
	}
	goto j
f:
	n = e - 1
	if n != 0 {
		e = n
		goto e
	}
	f = g
	goto a
g:
	b = f - d
	c = Fn9490(m, b&-8+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	o = c + 16
	if b != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(b+o))) = uint8(x)
	return
k:
	base.MemoryCopy(m, o, d, b)
	goto l
}
func Fn6302(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, n, c, o, d, e, p, q, f, r, s, t int32
	var u, v, w, g, x, h int32
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	k = Fn9565(m, j, 9053415, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[39]))
	if n != 2 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[40]))
	if d == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if q == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, _consts[42]))
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, 25551652, s, b+12, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if x&64 != 0 {
		goto g
	}
	h = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
b:
	m.G0 = b + 16
	return
a:
	return
c:
	c = 0
	Fn11878(m, c, 8776714, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	e = 0
	Fn11878(m, e, 8604912, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	f = 0
	Fn8929(m, f, 2, 8685738, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	h = 6
	goto h
}
func Fn6325(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, s, b, h, i, j, t, u, d, k, l, c, v, w, x, y int32
	var z, A, n, B, C, D, o, p, e, q, r, E, f, F int32
	var G int64
	_ = t
	g = 0
	s = m.G0
	b = s - 192
	m.G0 = b
	h = -1
	i = g
	j = g
c:
	if h != 1 {
		goto d
	}
	l = i
	c = j
e:
	if l == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = c
	Fn6340(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn11862(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	t = 25638312
	u = *(*int32)(unsafe.Add(a, _consts[43]))
	d = b + 16
	*(*int32)(unsafe.Add(a, _consts[43])) = d
	k = b + 12
	if k != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
		*(*int32)(unsafe.Add(a, uint32(d))) = k
		l = 0
		c = u
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	D = int32(m.ExcTag)
	G = int64(m.ExcVals[0])
	m.ExcPending = 0
	if D == 0 {
		goto g
	}
	m.ExcPending = 1
h:
	return 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, _consts[44]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0+16, v)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != -1 {
		goto i
	}
	Fn6340(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = -1
j:
	*(*int32)(unsafe.Add(a, _consts[43])) = c
	m.G0 = b + 192
	return n
i:
	n = 0
	goto j
g:
	o = int32(G)
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(o+4)))
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	q = b + 12
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if r == 0 {
		goto b
	}
	if q == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if E == q {
		goto k
	}
	f = 0
l:
	if f == 0 {
		goto m
	}
	h = f
	i = p
	j = c
	goto c
b:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f = r
	goto l
m:
	Fn12165(m, e, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6387(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, b, A, h, i, B, j, k, l, n, o, C, D, E, F, G int32
	var f, c, H, I, p, q, r, J, d, K, L, N, s, O, g, t int32
	var u, v, w, x, P, Q, R, S, T, y, U, e int32
	var V int64
	_ = V
	z = m.G0
	b = z - 32
	m.G0 = b
	Fn6385(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = -1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i < 0 {
		e = h
		goto b
	}
	B = Fn12046(m, i, 0)
	a = m.M
	if B != 0 {
		goto f
	}
	f = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = base.B2i32(c < f)
	if c < f {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	if I <= c {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, _consts[48]))
	if p == 0 {
		goto g
	}
	q = p + c*20
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if 0 <= r {
		d = r
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if J != 1 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 8
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	s = Fn12027(m, L, l2+16, N)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if s == O {
		e = f
		goto b
	}
	g = -1
	if s == g {
		goto h
	}
	y = 0
	Fn8929(m, y, 2, 8899551, y)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = g
b:
	m.G0 = b + 32
	return e
a:
	return 0
f:
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	k = *(*int32)(unsafe.Add(a, _consts[45]))
	if k == 0 {
		goto i
	}
	n = k
j:
	if uint32(j) <= 76 {
		goto k
	}
	o = 0
l:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[46]))))
	D = *(*int32)(unsafe.Add(a, uint32(n)+20))
	E = Fn27883(m, C+24459168, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	Fn8929(m, 0, 2, 9243224, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = h
	goto b
i:
	l = 25711880
	*(*int32)(unsafe.Add(a, _consts[45])) = l
	n = l
	goto j
k:
	o = j
	goto l
c:
	K = Fn12009(m, d)
	a = m.M
	if K != 0 {
		goto m
	}
	V = Fn27777(m, d, 0, f)
	a = m.M
	goto d
e:
	if H == 0 {
		d = c
		goto c
	}
	goto d
g:
	d = c
	goto c
m:
	*(*int32)(unsafe.Add(a, _consts[9])) = 70
	goto d
h:
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	u = *(*int32)(unsafe.Add(a, _consts[45]))
	if u == 0 {
		goto n
	}
	w = u
o:
	if uint32(t) <= 76 {
		goto p
	}
	x = 0
q:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[46]))))
	Q = *(*int32)(unsafe.Add(a, uint32(w)+20))
	R = Fn27883(m, P+24459168, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	S = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	Fn8929(m, 0, 2, 9243050, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = g
	goto b
n:
	v = 25711880
	*(*int32)(unsafe.Add(a, _consts[45])) = v
	w = v
	goto o
p:
	x = t
	goto q
}
func Fn6400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, c, h, e, i, j, k, l, n, o, p, q, d, r int32
	var s int32
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	g = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if g == 1 {
		goto d
	}
	e = 1
	*(*uint8)(unsafe.Add(a, _consts[49])) = uint8(e)
	i = Fn10036(m, 0, 25551800, b, e, b+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
b:
	n = 0
	*(*uint8)(unsafe.Add(a, _consts[49])) = uint8(n)
f:
	Fn11805(m, b+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch p - 3 {
	case 0:
		d = 1
		goto c
	case 1:
		goto g
	default:
	}
	d = -1
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	Fn11805(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.G0 = b + 32
	return s
d:
	c = 0
	*(*uint8)(unsafe.Add(a, _consts[49])) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Fn8929(m, c, 2, 8603448, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto f
	}
a:
	return 0
e:
	Fn11805(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto b
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	d = q
	goto c
}
func Fn6685(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, p, E, F, G, H, b, q, r, I, J, s, K, t, e, f int32
	var c, L, u, N, j, k, O, v, P, l, n, Q, w, h, x, d int32
	var g, y, z, R, A, o, S, T, B, U, C, D int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = i - 56
	E = Fn6640(m, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(E)))
	q = i - 36
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == -1 {
		goto e
	}
	s = r
f:
	K = *(*int32)(unsafe.Add(a, _consts[50]))
	t = 4
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = *(*int32)(unsafe.Add(a, uint32(K+s*12+t)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = L & t
	if u != 0 {
		goto g
	}
	if uint32(f) <= uint32(c) {
		d = e
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = c
	n = P + c*24 + 8
h:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if Q != 0 {
		h = l
		goto c
	}
	w = l + 1
	if f != w {
		l = w
		n = n + 24
		goto h
	}
	d = e
a:
	g = d
i:
	if g == 0 {
		goto j
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if y == 12 {
		goto k
	}
	A = g
	o = y
l:
	if o&255 == 10 {
		goto m
	}
	B = o
n:
	switch B&255 - 7 {
	case 0:
		D = 3
		goto o
	case 1:
		goto p
	default:
	}
	D = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	return
b:
	return
d:
	Fn9528(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	return
e:
	Fn6651(m, b, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	s = J
	goto f
c:
	if uint32(f) <= uint32(h) {
		d = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if u != 0 {
		goto q
	}
	d = x + h*24
	goto a
g:
	if uint32(f) <= uint32(c) {
		d = e
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = c
	k = N + c<<4 + 8
r:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if O != 0 {
		h = j
		goto c
	}
	v = j + 1
	if f != v {
		j = v
		k = k + 16
		goto r
	}
	d = e
	goto a
q:
	g = x + h<<4
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
k:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	A = z
	o = R
	goto l
m:
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	B = T
	goto n
p:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i-32))))
	if U&4 != 0 {
		goto s
	}
	C = 3
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	return
s:
	C = 2
	goto t
}
func Fn6773(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, n, g, h, c, i, d, j, o, p, q, r, s, k, t, u int32
	var v, f, w, l, b int32
	e = Fn6779(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if g&4 == 0 {
		b = e
		goto a
	}
	if e != 0 {
		b = e
		goto a
	}
	h = g
e:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 0 {
		goto c
	}
	d = 0
	j = 9
	if h&j != j {
		b = d
		goto a
	}
	switch i - 1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		b = d
	}
a:
	return b
b:
	return 0
h:
	b = f
	goto a
c:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if r&64 != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	k = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto d
	}
	Fn9443(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = 0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if u != 0 {
		goto i
	}
j:
	f = Fn6779(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if l&4 == 0 {
		b = f
		goto a
	}
	if f == 0 {
		h = l
		goto e
	}
	goto h
f:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if q != 10 {
		b = d
		goto a
	}
	goto c
g:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if o != 13 {
		b = d
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if p == 10 {
		goto c
	}
	b = d
	goto a
i:
	Fn11805(m, l1+56)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = 0
	goto j
}
func Fn6820(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, c, j, k, l, n, d, e, b, o, f, g, p, h, q, r int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	k = Fn9565(m, j, 8389974, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto b
	}
c:
	m.G0 = c + 16
	return
a:
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(n-24)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = Fn9464(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if h&65280 != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	if f != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b
g:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r + 1
	goto c
d:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b
	goto g
}
func Fn6821(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, c, j, k, l, n, d, e, b, o, f, g, p, h, q, r int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	k = Fn9565(m, j, 8389974, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto b
	}
c:
	m.G0 = c + 16
	return
a:
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(n-24)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = Fn9464(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if h&65280 != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	if f != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r + 1
	goto c
d:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	goto g
}
func Fn6963(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, n, e, o, f, c, g, p, h, q, d, r int32
	var s, t int32
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	l = Fn9565(m, k, 9038157, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 6 <= uint32(e) {
		goto d
	}
	f = j - 32
	c = *(*int32)(unsafe.Add(a, uint32(f+e<<2)))
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g&64 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	h = p - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto b
	}
	if g&128 != 0 {
		goto e
	}
	Fn9443(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if r&64 == 0 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(f+t<<2))) = d
c:
	m.G0 = b + 16
	return
a:
	return
d:
	Fn9538(m, 1, 8470159, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
e:
	Fn28045(m, c)
	a = m.M
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
	goto g
}
func Fn7046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, i, c, j, b, k, l, n, d, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, e, f, F int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(i)+16))
	j = *(*int32)(unsafe.Add(a, uint32(c)+256))
	b = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, c, l0, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[28]))
	if l == 0 {
		goto e
	}
	if b != 0 {
		goto a
	}
	f = -1
f:
	F = m.G0
	m.G0 = F + 32
	return f
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
a:
	Fn11467(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[28]))
	if E != 0 {
		goto g
	}
	e = 0
h:
	f = e
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if d != 0 {
		goto i
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[28]))
	if u != 0 {
		goto a
	}
	v = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, b, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v == 2 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[28]))
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y + 1
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	m.T0[A].(func(*base.Module, int32))(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[28]))
	if C == 0 {
		goto c
	}
	goto a
i:
	m.T0[d].(func(*base.Module, int32))(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[28]))
	if p != 0 {
		goto a
	}
	goto c
g:
	e = -1
	goto h
}
func Fn7079(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aw, e, ax, u, ay, az, aA, ab, n, aB, ac, b, f, o, aC, aD int32
	var x, y, aE, ad, aF, z, A, aG, ae, B, p, q, g, aH, af, aI int32
	var C, D, aJ, ag, aK, E, F, aL, ah, v, ai, h, G, aj, aM, aN int32
	var aO, aP, aQ, c, i, aR, ak, aS, H, I, aT, al, aU, J, K, aV int32
	var am, d, an, aW, aX, L, N, aY, ao, O, P, aZ, ap, j, r, s int32
	var k, a0, aq, a1, Q, R, a2, ar, a3, S, T, a4, as, w, at, l int32
	var U, V, t, a5, a6, W, X, a7, au, a8, Y, Z, a9, av, aa, ba int32
	aw = m.G0
	e = aw - 16
	m.G0 = e
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	az = Fn9565(m, ax, 9069318, e)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto g
	}
	if az == -1 {
		goto h
	}
	ab = -64
	n = u + ab
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(aB)))
	b = ac + ab
	f = ac - 32
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aC&4 != 0 {
		goto p
	}
	if o != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
i:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	af = aH & 4
	if af != 0 {
		goto r
	}
	if uint32(q) <= uint32(g) {
		h = p
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = g
	F = aK + g*24 + 8
s:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aL != 0 {
		v = E
		goto j
	}
	ah = E + 1
	if q != ah {
		E = ah
		F = F + 24
		goto s
	}
	h = p
a:
	G = h
t:
	if G != 0 {
		goto u
	}
v:
	V = u - 16
	t = *(*int32)(unsafe.Add(a, uint32(n)+20))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if a5&4 != 0 {
		goto w
	}
	if t != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
k:
	*(*int32)(unsafe.Add(a, uint32(u-20))) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(u-40)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ba
h:
	m.G0 = e + 16
	return
g:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	goto i
l:
	B = o
	goto e
q:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = 0
	A = aF + 8
y:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aG != 0 {
		B = z
		goto e
	}
	ae = z + 1
	if o != ae {
		z = ae
		A = A + 24
		goto y
	}
	goto l
z:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = 0
	y = aD + 8
A:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aE != 0 {
		B = x
		goto e
	}
	ad = x + 1
	if o != ad {
		x = ad
		y = y + 16
		goto A
	}
	goto l
p:
	if o != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto i
j:
	if uint32(q) <= uint32(v) {
		h = p
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if af != 0 {
		goto B
	}
	h = ai + v*24
	goto a
r:
	if uint32(q) <= uint32(g) {
		h = p
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = g
	D = aI + g<<4 + 8
C:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aJ != 0 {
		v = C
		goto j
	}
	ag = C + 1
	if q != ag {
		C = ag
		D = D + 16
		goto C
	}
	h = p
	goto a
B:
	G = ai + v<<4
	goto t
u:
	aj = G
D:
	aM = *(*int32)(unsafe.Add(a, uint32(aj)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = Fn7074(m, n, aN)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto g
	}
	if aO == -1 {
		goto E
	}
F:
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aq = a0 & 4
	if aq != 0 {
		goto G
	}
	if uint32(s) <= uint32(k) {
		l = r
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	S = k
	T = a3 + k*24 + 8
H:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if a4 != 0 {
		w = S
		goto m
	}
	as = S + 1
	if s != as {
		S = as
		T = T + 24
		goto H
	}
	l = r
b:
	U = l
I:
	if U != 0 {
		aj = U
		goto D
	}
	goto v
E:
	aQ = *(*int32)(unsafe.Add(a, _consts[28]))
	if aQ != 0 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ak = aR & 4
	if ak != 0 {
		goto J
	}
	if uint32(c) <= uint32(i) {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = i
	K = aU + i*24 + 8
K:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aV != 0 {
		d = J
		goto n
	}
	am = J + 1
	if c != am {
		J = am
		K = K + 24
		goto K
	}
c:
	goto F
n:
	if uint32(c) <= uint32(d) {
		goto c
	}
	an = c - 1
	if ak != 0 {
		goto L
	}
	if d == an {
		j = c
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = aX + d*24 + 32
	P = d + 1
M:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aZ == 0 {
		goto N
	}
	j = P
d:
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	goto c
J:
	if uint32(c) <= uint32(i) {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = i
	I = aS + i<<4 + 8
O:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aT != 0 {
		d = H
		goto n
	}
	al = H + 1
	if c != al {
		H = al
		I = I + 16
		goto O
	}
	goto c
P:
	L = aW + d<<4 + 24
	N = d + 1
Q:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aY == 0 {
		goto R
	}
	j = N
	goto d
L:
	if d == an {
		j = c
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto P
R:
	ao = N + 1
	if ao != c {
		L = L + 16
		N = ao
		goto Q
	}
	j = c
	goto d
N:
	ap = P + 1
	if ap != c {
		O = O + 24
		P = ap
		goto M
	}
	j = c
	goto d
m:
	if uint32(s) <= uint32(w) {
		l = r
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aq != 0 {
		goto S
	}
	l = at + w*24
	goto b
G:
	if uint32(s) <= uint32(k) {
		l = r
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = k
	R = a1 + k<<4 + 8
T:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if a2 != 0 {
		w = Q
		goto m
	}
	ar = Q + 1
	if s != ar {
		Q = ar
		R = R + 16
		goto T
	}
	l = r
	goto b
S:
	U = at + w<<4
	goto I
f:
	*(*int32)(unsafe.Add(a, uint32(V))) = aa
	goto k
o:
	aa = t
	goto f
x:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	Y = 0
	Z = a8 + 8
U:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if a9 != 0 {
		aa = Y
		goto f
	}
	av = Y + 1
	if t != av {
		Y = av
		Z = Z + 24
		goto U
	}
	goto o
V:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	W = 0
	X = a6 + 8
W:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if a7 != 0 {
		aa = W
		goto f
	}
	au = W + 1
	if t != au {
		W = au
		X = X + 16
		goto W
	}
	goto o
w:
	if t != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	goto k
}
func Fn7115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, y, z, A, b, B, c, j, C, D, E, k, F, l, G, n int32
	var o, d, H, I, p, g, e, J, q, K, L, r, h, s, t, u int32
	var N, i, v, O, f, P, w int32
	var Q int64
	_ = K
	if l1 == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if x != 8 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	if y&1 == 0 {
		goto g
	}
b:
	z = Fn11567(m, l0, l1, l2, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	return z
g:
	b = l0 + -64
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(B)+8))
	j = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if C&4 != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l+(G|c)<<2)))
	if n == -1 {
		g = j
		goto a
	}
	o = n
i:
	d = o + l
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if H != c {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if I != 0 {
		goto d
	}
	e = d
e:
	if e == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	h = r + 8
	s = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if s&65280 == 0 {
		f = h
		goto f
	}
	if s&255 == 10 {
		goto k
	}
	i = h
l:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
	f = i
f:
	Q = *(*int64)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l3))) = Q
	w = l3
m:
	return w
c:
	return 0
a:
	e = g
	goto e
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(c) < uint32(D) {
		goto n
	}
o:
	e = 0
	goto e
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = E + c<<4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if F != 0 {
		g = k
		goto a
	}
	goto o
p:
	g = j
	goto a
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p != -1 {
		o = p
		goto i
	}
	goto p
j:
	if l2 == 3 {
		w = 25638056
		goto m
	}
	J = *(*int32)(unsafe.Add(a, _consts[52]))
	q = 0
	K = Fn10008(m, J, q, 8881101, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	return 0
k:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	u = t + 8
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if N == 0 {
		f = u
		goto f
	}
	i = u
	goto l
}
func Fn7298(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, cp, x, az, cq, aA, cr, y, cs, aB, aC, ct, cu, z, aD, aE int32
	var j, cv, W, X, Y, Z, cw, c, d, cx, h, aF, aa, aG, cy, aH int32
	var A, o, aI, cz, ab, aJ, aK, aL, B, cA, aM, aN, ac, aO, cB, aP int32
	var C, p, aQ, cC, ad, aR, aS, aT, D, cD, aU, aV, ae, aW, cE, aX int32
	var E, q, aY, cF, af, aZ, a0, a1, F, cG, a2, a3, ag, a4, cH, a5 int32
	var G, r, a6, cI, ah, a7, a8, a9, cJ, ba, cK, bb, g, i, ai, k int32
	var bc, bd, be, bf, aj, bg, bh, bi, ak, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, H, I, al, J, am, by, bz, cL int32
	var an, bA, bB, s, K, L, ao, bC, ap, bD, bE, bF, bG, bH, l, N int32
	var bI, e, cM, bJ, cN, bK, cO, bL, cP, bM, cQ, bN, cR, bO, cS, bP int32
	var cT, cU, bQ, bR, bS, f, bT, aq, bU, cV, bV, O, t, bW, cW, ar int32
	var bX, bY, bZ, P, cX, b0, b1, as, b2, cY, b3, Q, u, b4, cZ, at int32
	var b5, b6, b7, R, c0, b8, b9, au, ca, c1, cb, S, v, cc, c2, av int32
	var cd, ce, cf, T, c3, cg, ch, aw, ci, c4, cj, U, w, ck, c5, ax int32
	var cl, cm, cn, c6, b, n, ay, co int32
	_, _, _, _, _, _, _, _ = cz, cC, cF, cI, cW, cZ, c2, c5
	V = 0
	cp = m.G0
	x = cp - 16
	m.G0 = x
	az = 1
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cq != az {
		goto l
	}
	y = l0 + 48
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cs != 6 {
		goto m
	}
	cu = *(*int32)(unsafe.Add(a, uint32(y)))
	z = cu
n:
	aD = 16
	aE = *(*int32)(unsafe.Add(a, uint32(z)+12))
	j = z + aD
	cv = Fn28022(m, j)
	a = m.M
	if aE == cv {
		goto o
	}
	W = 9
	X = y
	Y = aD
	Z = 1
e:
	Fn9530(m, W, Z, 0, Y, X)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto f
	}
g:
	m.G0 = x + 16
	return
o:
	if aE != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
l:
	aA = 1
	Fn9529(m, aA, aA)
	a = m.M
	cr = m.ExcPending
	if cr == 0 {
		W = az
		X = V
		Y = V
		Z = V
		goto e
	}
f:
	return
m:
	aB = 1
	aC = Fn9547(m, y, aB)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto f
	}
	if aC != 0 {
		z = aC
		goto n
	}
	W = 9
	X = y
	Y = 16
	Z = aB
	goto e
r:
	ay = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	co = 8
	*(*int32)(unsafe.Add(a, uint32(l1))) = int32(uint32((ay^base.I32_rotr(ay, int32(16)))&-16711936)>>(uint(co)%32)) ^ base.I32_rotr(ay, co)
	goto g
p:
	c = x + 12
	d = 0
	cx = m.G0
	h = cx - 16
	switch d {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 5
	n = -1
b:
	if n == 1 {
		goto r
	}
	goto q
a:
	n = b
	goto b
t:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ba == 58 {
		goto u
	}
	bb = j
v:
	g = 0
	i = bb
	ai = ba
	k = -1
w:
	bc = 0
	if base.B2i32(ai&255 == 58)&base.B2i32(k < bc) == bc {
		goto x
	}
	ak = 1
	bj = 0
	*(*uint16)(unsafe.Add(a, uint32(h|g&7<<(uint(ak)%32)))) = uint16(bj)
	bk = i + ak
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if bl == bj {
		goto y
	}
	if g != 7 {
		bQ = bl
		bR = bk
		bS = g
		goto h
	}
z:
	n = 0
	goto b
s:
	aF = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	aa = aF - 48
	if 9 < uint32(aa) {
		b = d
		goto a
	}
	aG = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	if 9 < uint32(aG-48) {
		goto A
	}
	if aF == 48 {
		b = d
		goto a
	}
	cy = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	aH = 48
	A = cy - aH
	o = 10
	aI = aa*o + aG - aH
	cz = base.B2i32(uint32(A) < uint32(o))
	if uint32(A) < uint32(o) {
		goto B
	}
	ab = aI
C:
	if 255 < uint32(ab) {
		b = d
		goto a
	}
	if uint32(A) < uint32(o) {
		goto D
	}
	aJ = 2
E:
	aK = ab
	aL = aJ
F:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aK)
	B = j + aL
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cA != 46 {
		b = d
		goto a
	}
	aM = B + 1
	aN = int32(*(*int8)(unsafe.Add(a, uint32(aM))))
	ac = aN - 48
	if 9 < uint32(ac) {
		b = d
		goto a
	}
	aO = int32(*(*int8)(unsafe.Add(a, uint32(B)+2)))
	if 9 < uint32(aO-48) {
		goto G
	}
	if aN == 48 {
		b = d
		goto a
	}
	cB = int32(*(*int8)(unsafe.Add(a, uint32(B)+3)))
	aP = 48
	C = cB - aP
	p = 10
	aQ = ac*p + aO - aP
	cC = base.B2i32(uint32(C) < uint32(p))
	if uint32(C) < uint32(p) {
		goto H
	}
	ad = aQ
I:
	if 255 < uint32(ad) {
		b = d
		goto a
	}
	if uint32(C) < uint32(p) {
		goto J
	}
	aR = 2
K:
	aS = ad
	aT = aR
L:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(aS)
	D = aT + aM
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cD != 46 {
		b = d
		goto a
	}
	aU = D + 1
	aV = int32(*(*int8)(unsafe.Add(a, uint32(aU))))
	ae = aV - 48
	if 9 < uint32(ae) {
		b = d
		goto a
	}
	aW = int32(*(*int8)(unsafe.Add(a, uint32(D)+2)))
	if 9 < uint32(aW-48) {
		goto M
	}
	if aV == 48 {
		b = d
		goto a
	}
	cE = int32(*(*int8)(unsafe.Add(a, uint32(D)+3)))
	aX = 48
	E = cE - aX
	q = 10
	aY = ae*q + aW - aX
	cF = base.B2i32(uint32(E) < uint32(q))
	if uint32(E) < uint32(q) {
		goto N
	}
	af = aY
O:
	if 255 < uint32(af) {
		b = d
		goto a
	}
	if uint32(E) < uint32(q) {
		goto P
	}
	aZ = 2
Q:
	a0 = af
	a1 = aZ
R:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(a0)
	F = a1 + aU
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cG != 46 {
		b = d
		goto a
	}
	a2 = F + 1
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(a2))))
	ag = a3 - 48
	if 9 < uint32(ag) {
		b = d
		goto a
	}
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(F)+2)))
	if uint32(a4-48) <= 9 {
		goto S
	}
	a8 = ag
	a9 = 1
T:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(a8)
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(a2+a9))))
	n = base.B2i32(cJ == 0)
	goto b
A:
	aK = aa
	aL = 1
	goto F
B:
	ab = A + aI*o
	goto C
D:
	aJ = 3
	goto E
G:
	aS = ac
	aT = 1
	goto L
H:
	ad = C + aQ*p
	goto I
J:
	aR = 3
	goto K
M:
	a0 = ae
	a1 = 1
	goto R
N:
	af = E + aY*q
	goto O
P:
	aZ = 3
	goto Q
S:
	if a3 == 48 {
		b = d
		goto a
	}
	cH = int32(*(*int8)(unsafe.Add(a, uint32(F)+3)))
	a5 = 48
	G = cH - a5
	r = 10
	a6 = ag*r + a4 - a5
	cI = base.B2i32(uint32(G) < uint32(r))
	if uint32(G) < uint32(r) {
		goto U
	}
	ah = a6
V:
	if 255 < uint32(ah) {
		b = d
		goto a
	}
	if uint32(G) < uint32(r) {
		goto W
	}
	a7 = 2
X:
	a8 = ah
	a9 = a7
	goto T
U:
	ah = G + a6*r
	goto V
W:
	a7 = 3
	goto X
u:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if cK == 58 {
		bb = z + 17
		goto v
	}
	n = 0
	goto b
Y:
	f = 0
	bT = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	aq = bT - 48
	if 9 < uint32(aq) {
		b = f
		goto a
	}
	bU = int32(*(*int8)(unsafe.Add(a, uint32(l)+1)))
	if 9 < uint32(bU-48) {
		goto Z
	}
	if bT == 48 {
		b = f
		goto a
	}
	cV = int32(*(*int8)(unsafe.Add(a, uint32(l)+2)))
	bV = 48
	O = cV - bV
	t = 10
	bW = aq*t + bU - bV
	cW = base.B2i32(uint32(O) < uint32(t))
	if uint32(O) < uint32(t) {
		goto aa
	}
	ar = bW
ab:
	if 255 < uint32(ar) {
		b = f
		goto a
	}
	if uint32(O) < uint32(t) {
		goto ac
	}
	bX = 2
ad:
	bY = ar
	bZ = bX
ae:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(bY)
	P = l + bZ
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cX != 46 {
		b = f
		goto a
	}
	b0 = P + 1
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(b0))))
	as = b1 - 48
	if 9 < uint32(as) {
		b = f
		goto a
	}
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(P)+2)))
	if 9 < uint32(b2-48) {
		goto af
	}
	if b1 == 48 {
		b = f
		goto a
	}
	cY = int32(*(*int8)(unsafe.Add(a, uint32(P)+3)))
	b3 = 48
	Q = cY - b3
	u = 10
	b4 = as*u + b2 - b3
	cZ = base.B2i32(uint32(Q) < uint32(u))
	if uint32(Q) < uint32(u) {
		goto ag
	}
	at = b4
ah:
	if 255 < uint32(at) {
		b = f
		goto a
	}
	if uint32(Q) < uint32(u) {
		goto ai
	}
	b5 = 2
aj:
	b6 = at
	b7 = b5
ak:
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(b6)
	R = b7 + b0
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if c0 != 46 {
		b = f
		goto a
	}
	b8 = R + 1
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(b8))))
	au = b9 - 48
	if 9 < uint32(au) {
		b = f
		goto a
	}
	ca = int32(*(*int8)(unsafe.Add(a, uint32(R)+2)))
	if 9 < uint32(ca-48) {
		goto al
	}
	if b9 == 48 {
		b = f
		goto a
	}
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(R)+3)))
	cb = 48
	S = c1 - cb
	v = 10
	cc = au*v + ca - cb
	c2 = base.B2i32(uint32(S) < uint32(v))
	if uint32(S) < uint32(v) {
		goto am
	}
	av = cc
an:
	if 255 < uint32(av) {
		b = f
		goto a
	}
	if uint32(S) < uint32(v) {
		goto ao
	}
	cd = 2
ap:
	ce = av
	cf = cd
aq:
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(ce)
	T = cf + b8
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if c3 != 46 {
		b = f
		goto a
	}
	cg = T + 1
	ch = int32(*(*int8)(unsafe.Add(a, uint32(cg))))
	aw = ch - 48
	if 9 < uint32(aw) {
		b = f
		goto a
	}
	ci = int32(*(*int8)(unsafe.Add(a, uint32(T)+2)))
	if uint32(ci-48) <= 9 {
		goto ar
	}
	cm = aw
	cn = 1
as:
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(cm)
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(cg+cn))))
	b = base.B2i32(c6 == 0)
	goto a
h:
	g = g + 1
	i = bR
	ai = bQ
	k = bS
	goto w
at:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	bQ = cU
	bR = al + 1
	bS = k
	goto h
c:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	e = 8
	cM = bI<<(uint(e)%32) | int32(uint32(bI)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cM)
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	cN = bJ<<(uint(e)%32) | int32(uint32(bJ)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cN)
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	cO = bK<<(uint(e)%32) | int32(uint32(bK)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cO)
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	cP = bL<<(uint(e)%32) | int32(uint32(bL)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(cP)
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	cQ = bM<<(uint(e)%32) | int32(uint32(bM)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(cQ)
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(h)+10)))
	cR = bN<<(uint(e)%32) | int32(uint32(bN)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(cR)
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(h)+12)))
	cS = bO<<(uint(e)%32) | int32(uint32(bO)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(cS)
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(h)+14)))
	cT = bP<<(uint(e)%32) | int32(uint32(bP)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(cT)
	if N == 0 {
		goto Y
	}
	n = 1
	goto b
i:
	bC = 1
	ap = h + ao<<(uint(bC)%32)
	bD = (s-ao)<<(uint(bC)%32) + 2
	if bD != 0 {
		goto au
	}
av:
	if 6 < s {
		l = K
		N = L
		goto c
	}
	bE = 1
	bF = 7 - s
	if bF <= bE {
		goto aw
	}
	bG = bF
ax:
	bH = bG << 1
	if bH == 0 {
		l = K
		N = L
		goto c
	}
	base.MemoryFill(m, ap, int32(0), bH)
	l = K
	N = L
	goto c
d:
	*(*uint16)(unsafe.Add(a, uint32(h|g&7<<1))) = uint16(H)
	al = i + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if J == 0 {
		goto ay
	}
	am = 0
	if g == 7 {
		b = am
		goto a
	}
	if J == 58 {
		goto at
	}
	if J != 46 {
		b = am
		goto a
	}
	if base.B2i32(k < 0)&base.B2i32(uint32(g) <= 5) != 0 {
		b = am
		goto a
	}
	by = 1
	bz = g + by
	cL = 0
	*(*uint16)(unsafe.Add(a, uint32(h|bz&7<<(uint(by)%32)))) = uint16(cL)
	an = bz
j:
	bA = 0
	bB = base.B2i32(J == bA)
	if k < bA {
		l = i
		N = bB
		goto c
	}
	s = an
	K = i
	L = bB
	ao = k
	goto i
k:
	bn = 4
	bo = bm + aj<<(uint(bn)%32)
	bp = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	bq = bp - 48
	if 10 <= uint32(bq) {
		goto az
	}
	bs = bq
aA:
	bt = bo<<(uint(bn)%32) + bs
	bu = int32(*(*int8)(unsafe.Add(a, uint32(i)+3)))
	bv = bu - 48
	if 10 <= uint32(bv) {
		goto aB
	}
	bx = bv
aC:
	H = bt<<4 + bx
	I = 4
	goto d
aD:
	bm = bi - 87
	goto k
x:
	bd = base.I32_extend8_s(ai)
	be = bd - 48
	if 10 <= uint32(be) {
		goto aE
	}
	aj = be
aF:
	bg = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	bh = bg - 48
	if uint32(bh) < 10 {
		bm = bh
		goto k
	}
	bi = bg | 32
	if uint32(bi-97) <= 5 {
		goto aD
	}
	H = aj
	I = 1
	goto d
aE:
	bf = bd | 32
	if 5 < uint32(bf-97) {
		goto z
	}
	aj = bf - 87
	goto aF
y:
	s = g
	K = bk
	L = ak
	ao = g
	goto i
aG:
	H = bt
	I = 3
	goto d
aH:
	H = bo
	I = 2
	goto d
az:
	br = bp | 32
	if 5 < uint32(br-97) {
		goto aH
	}
	bs = br - 87
	goto aA
aB:
	bw = bu | 32
	if 5 < uint32(bw-97) {
		goto aG
	}
	bx = bw - 87
	goto aC
ay:
	if 0 <= k {
		an = g
		goto j
	}
	if g == 7 {
		an = g
		goto j
	}
	n = 0
	goto b
au:
	base.MemoryCopy(m, ap-s<<1+14, ap, bD)
	goto av
aw:
	bG = bE
	goto ax
Z:
	bY = aq
	bZ = 1
	goto ae
aa:
	ar = O + bW*t
	goto ab
ac:
	bX = 3
	goto ad
af:
	b6 = as
	b7 = 1
	goto ak
ag:
	at = Q + b4*u
	goto ah
ai:
	b5 = 3
	goto aj
al:
	ce = au
	cf = 1
	goto aq
am:
	av = S + cc*v
	goto an
ao:
	cd = 3
	goto ap
ar:
	if ch == 48 {
		b = f
		goto a
	}
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(T)+3)))
	cj = 48
	U = c4 - cj
	w = 10
	ck = aw*w + ci - cj
	c5 = base.B2i32(uint32(U) < uint32(w))
	if uint32(U) < uint32(w) {
		goto aI
	}
	ax = ck
aJ:
	if 255 < uint32(ax) {
		b = f
		goto a
	}
	if uint32(U) < uint32(w) {
		goto aK
	}
	cl = 2
aL:
	cm = ax
	cn = cl
	goto as
aI:
	ax = U + ck*w
	goto aJ
aK:
	cl = 3
	goto aL
}
func Fn7308(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, e, f, n, o, p, g, q, r, h, d, b, s, i, t int32
	var j, c, u, v int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[53]))
	if e == 0 {
		goto d
	}
	j = e
e:
	c = j
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if u&64 != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	return
c:
	Fn9528(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
d:
	f = Fn9107(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+28))
	g = Fn12066(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g == 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	d = Fn28022(m, h)
	a = m.M
	b = Fn9490(m, d&-8+24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	i = b + 16
	if d != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[53])) = b
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(d+i))) = uint8(t)
	j = b
	goto e
g:
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	c = o
	goto b
h:
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	c = r
	goto b
i:
	base.MemoryCopy(m, i, h, d)
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn7420(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, q, d, r, e, f, s, t, b, u, v, w, x, g, h, i int32
	var j, k, l, n, y, o, z, p, A, B, C int32
	c = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != c {
		goto c
	}
	f = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 9 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, _consts[28]))
	if g != 0 {
		goto f
	}
	h = 14
g:
	if g != 0 {
		goto h
	}
	i = 9
i:
	j = h
	k = f
	l = i
	n = 1
j:
	Fn9530(m, l, n, 0, j, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9213(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = Fn9246(m, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn9216(m, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if p == -1 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(p&255<<2)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	return
c:
	d = 1
	Fn9529(m, d, d)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = 0
		j = e
		k = 0
		l = c
		n = e
		goto j
	}
a:
	return
d:
	t = *(*int32)(unsafe.Add(a, _consts[54]))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t == u {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[55]))
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == w {
		goto b
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	h = 0
	goto g
h:
	i = 1
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
}
func Fn7434(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, s, e, t, f, g, u, v, c, w, x, y, z, h, i, j int32
	var k, l, n, o, A, b, B, p, C, D, E, q, F, G, H, r int32
	var I int32
	d = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != d {
		goto c
	}
	g = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 9 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, _consts[28]))
	if h != 0 {
		goto f
	}
	i = 9
g:
	if h != 0 {
		goto h
	}
	j = 14
i:
	k = j
	l = i
	n = g
	o = 1
j:
	Fn9530(m, l, o, 0, k, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn9213(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = 0
	C = Fn9243(m, b, 14, p, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto k
	}
	G = Fn9254(m, b, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto l
	}
	r = 3
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	Fn9216(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
c:
	e = 1
	Fn9529(m, e, e)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		f = 0
		k = f
		l = d
		n = 0
		o = f
		goto j
	}
a:
	return
d:
	v = *(*int32)(unsafe.Add(a, _consts[54]))
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v == w {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[55]))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x == y {
		goto b
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
f:
	i = 1
	goto g
h:
	j = 0
	goto i
k:
	Fn9216(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = 0
	Fn8929(m, q, 2, 9289224, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
l:
	r = 2
	goto m
}
func Fn7435(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, s, e, t, f, g, u, v, c, w, x, y, z, h, i, j int32
	var k, l, n, o, A, b, B, p, C, D, E, q, F, G, H, r int32
	var I int32
	d = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != d {
		goto c
	}
	g = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 9 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, _consts[28]))
	if h != 0 {
		goto f
	}
	i = 9
g:
	if h != 0 {
		goto h
	}
	j = 14
i:
	k = j
	l = i
	n = g
	o = 1
j:
	Fn9530(m, l, o, 0, k, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn9213(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = 0
	C = Fn9243(m, b, 14, p, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto k
	}
	G = Fn9254(m, b, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto l
	}
	r = 3
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	Fn9216(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
c:
	e = 1
	Fn9529(m, e, e)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		f = 0
		k = f
		l = d
		n = 0
		o = f
		goto j
	}
a:
	return
d:
	v = *(*int32)(unsafe.Add(a, _consts[54]))
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v == w {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[55]))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x == y {
		goto b
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
f:
	i = 1
	goto g
h:
	j = 0
	goto i
k:
	Fn9216(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = 0
	Fn8929(m, q, 2, 9289224, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
l:
	r = 2
	goto m
}
func Fn7628(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, s, f, t, g, u, v, b, w, x, y, z, h, i, j int32
	var k, l, n, o, A, B, p, C, q, D, E, r, F, c, G int32
	d = 0
	e = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != e {
		goto c
	}
	g = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 9 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, _consts[28]))
	if h != 0 {
		goto f
	}
	i = 9
g:
	if h != 0 {
		goto h
	}
	j = 14
i:
	k = i
	l = g
	n = j
	o = 1
j:
	Fn9530(m, k, o, 0, n, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = B - 4
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if C != 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = Fn9462(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = r
	c = *(*int32)(unsafe.Add(a, uint32(E)+88))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
	return
c:
	f = 1
	Fn9529(m, f, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		k = e
		l = d
		n = d
		o = 0
		goto j
	}
a:
	return
d:
	v = *(*int32)(unsafe.Add(a, _consts[54]))
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == w {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[55]))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x == y {
		goto b
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
f:
	i = 1
	goto g
h:
	j = 0
	goto i
k:
	q = 0
	Fn11878(m, q, 8906923, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
}
func Fn7823(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, s, t, j, u, k, v, c, w, l, n, x, o, d, p, y int32
	var z, e, f, g, h, A, q, B, i, C, D, r, E int32
	b = 0
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < b {
		goto e
	}
	j = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != j {
		goto f
	}
	c = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w != 6 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != 0 {
		d = o
		goto c
	}
	q = 0
h:
	B = *(*int32)(unsafe.Add(a, _consts[56]))
	i = m.T0[B].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if i != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	E = m.G0
	m.G0 = E + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn9530(m, f, h, 0, g, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
f:
	k = 1
	Fn9529(m, k, k)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		e = b
		f = j
		g = b
		h = b
		goto b
	}
a:
	return
c:
	p = 16
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = Fn28022(m, d+p)
	a = m.M
	if y == z {
		q = d
		goto h
	}
	e = c
	f = 9
	g = p
	h = 1
	goto b
g:
	l = 1
	n = Fn9547(m, c, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if n != 0 {
		d = n
		goto c
	}
	e = c
	f = 9
	g = 16
	h = l
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	D = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if D&64 != 0 {
		goto j
	}
	r = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	goto d
j:
	r = 6
	goto k
}
func Fn8098(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, u, b, i, v, j, w, c, k, d, l, x, n, o, p, q int32
	var y, r, e, z, s, f, t, A, B, g, C, D, E, F int32
	_ = E
	h = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	i = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != i {
		goto e
	}
	c = l0 + 48
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if k == 6 {
		goto f
	}
	d = 1
	if k == d {
		f = d
		goto b
	}
	l = Fn9547(m, c, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l != 0 {
		e = l
		goto c
	}
	n = 9
	o = c
	p = d
	q = 5
g:
	Fn9530(m, n, p, 0, q, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(t)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	g = m.T0[B].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	D = *(*int32)(unsafe.Add(a, uint32(g-4)))
	E = Fn8170(m, D, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if z&64 != 0 {
		goto h
	}
	s = 262
i:
	f = s
	goto b
f:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r != 0 {
		e = r
		goto c
	}
	f = 1
	goto b
e:
	j = 1
	Fn9529(m, j, j)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		n = i
		o = h
		p = h
		q = 0
		goto g
	}
a:
	return
h:
	s = 6
	goto i
}
func Fn8242(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, i, j, d, k, e, l, n, o, p, c, q, r, s, t int32
	var f, u, v, w, x, b int32
	if l0 != 0 {
		goto c
	}
d:
	d = 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if k == 0 {
		b = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if e == 0 {
		b = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == l {
		b = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n != o {
		b = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l1, 16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if c == 0 {
		b = 0
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if s == 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 9226931
	*(*int32)(unsafe.Add(a, uint32(c))) = 9226930
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
	b = 1
a:
	return b
c:
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h != 0 {
		b = g
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i != 0 {
		b = g
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		b = g
		goto a
	}
	goto d
b:
	return 0
e:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l1, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if f != 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.T0[w].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	return 0
g:
	v = 46
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	goto f
}
func Fn8298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, u, d, j, k, v, g, w, x, y, z, A, e, h, B, l int32
	var n, i, C, o, p, c, D, q, E, F, G, H, I, r, J, s int32
	var K, L, N, t, b int32
	_ = v
	f = 23096680
	u = m.G0
	d = u - 16
	m.G0 = d
	j = 2
	if l0 == 0 {
		b = j
		goto a
	}
	k = 0
	if base.B2i32(l1 == k) == base.B2i32(l2 != k) {
		b = j
		goto a
	}
	v = 23096680
	g = 0
	w = *(*int32)(unsafe.Add(a, _consts[57]))
	if w == 0 {
		e = g
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[58]))
	if x == 0 {
		e = g
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[59]))
	if y == 0 {
		e = g
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[60]))
	if z == 0 {
		e = g
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[61]))
	e = base.B2i32(A != 0)
c:
	if e != 1 {
		goto g
	}
	if l1 == 0 {
		goto e
	}
	h = 0
	if l1 == h {
		c = h
		goto b
	}
	if uint32(l2) <= uint32(l1) {
		c = h
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch B - 65 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57:
		goto h
	default:
		c = h
	}
b:
	if c != 0 {
		goto e
	}
	b = 1
a:
	m.G0 = d + 16
	return b
g:
	b = 10
	goto a
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if D != 1 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q == E {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[F].(func(*base.Module, int32, int32))(m, f, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	if l1 == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if J == 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	L = Fn8233(m, l0, d+8, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	if L != 0 {
		goto l
	}
	t = 3
m:
	b = t
	goto a
h:
	l = 1
	n = l1 + l
	if uint32(l2) <= uint32(n) {
		c = l
		goto b
	}
	i = n
n:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch C - 43 {
	case 0, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79:
		goto o
	default:
		c = 0
		goto b
	}
p:
	c = o
	goto b
o:
	o = 1
	p = i + o
	if p != l2 {
		i = p
		goto n
	}
	goto p
d:
	return 0
i:
	H = Fn8241(m, l0, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	if H != 1 {
		goto q
	}
	r = 0
r:
	b = r
	goto a
q:
	r = 3
	goto r
j:
	s = Fn8263(m, l0, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	if s != 0 {
		b = s
		goto a
	}
	goto k
l:
	t = 0
	goto m
}
func Fn8390(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, s, b, t, u, v, w, e, n, f, x, y, z, g, A, h int32
	var i, j, o, B, p, c, C, k, D, E, d, q, r, F int32
	l = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 12
	u = Fn9565(m, t, 9288489, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = w - 16
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n != 0 {
		goto e
	}
	r = 0
	Fn11878(m, r, 8765360, r)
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
e:
	f = Fn12807(m, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y == 0 {
		d = f
		goto d
	}
	if f != 1 {
		d = f
		goto d
	}
f:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	g = Fn12825(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == h {
		goto g
	}
	if g == 0 {
		goto h
	}
	if h == 0 {
		goto i
	}
	i = g
	j = h
j:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if o != B {
		goto k
	}
	p = 1
	if o != 0 {
		i = i + p
		j = j + p
		goto j
	}
	c = 1
c:
	if c != 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	k = Fn12807(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E == 0 {
		d = k
		goto d
	}
	if k == 1 {
		goto f
	}
	d = k
d:
	if d == -1 {
		goto m
	}
	if d != 0 {
		goto n
	}
	q = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	goto b
g:
	c = 1
	goto c
h:
	c = 0
	goto c
i:
	c = 0
	goto c
k:
	c = 0
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	q = 3
	goto o
}
func Fn8415(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, f, s, t, u, v, g, h, w, c, i, j int32
	var d, x, e, k, l, y, z, A, n int32
	o = m.G0
	b = o - 48
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	r = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 40
	if q == 8 {
		goto d
	}
	f = 0
e:
	s = Fn9566(m, p, f, 8556841, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	g = *(*int32)(unsafe.Add(a, uint32(v-8)))
	if g == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c == 0 {
		goto g
	}
	i = 1
	j = 0
	d = Fn12324(m, c, -1, j)
	a = m.M
	if d == j {
		e = i
		goto c
	}
	if c == d {
		e = i
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = base.B2i32(x&255 != 0)
c:
	k = e
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if k != 0 {
		goto i
	}
	z = Fn13201(m, g, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto j
	}
	n = 3
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
b:
	m.G0 = b + 48
	return
d:
	f = l0 + 16
	goto e
a:
	return
f:
	h = 0
	Fn11878(m, h, 8490611, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	k = -1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = 8827387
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
func Fn8420(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, f, s, t, u, v, g, h, w, c, i, j int32
	var d, x, e, k, l, y, z, A, n int32
	o = m.G0
	b = o - 48
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	r = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 40
	if q == 8 {
		goto d
	}
	f = 0
e:
	s = Fn9566(m, p, f, 8556841, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	g = *(*int32)(unsafe.Add(a, uint32(v-8)))
	if g == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c == 0 {
		goto g
	}
	i = 1
	j = 0
	d = Fn12324(m, c, -1, j)
	a = m.M
	if d == j {
		e = i
		goto c
	}
	if c == d {
		e = i
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = base.B2i32(x&255 != 0)
c:
	k = e
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if k != 0 {
		goto i
	}
	z = Fn13204(m, g, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto j
	}
	n = 3
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
b:
	m.G0 = b + 48
	return
d:
	f = l0 + 16
	goto e
a:
	return
f:
	h = 0
	Fn11878(m, h, 8490611, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	k = -1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = 8826148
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
func Fn8426(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, f, s, t, u, v, g, h, w, c, i, j int32
	var d, x, e, k, l, y, z, A, n int32
	o = m.G0
	b = o - 48
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	r = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 40
	if q == 8 {
		goto d
	}
	f = 0
e:
	s = Fn9566(m, p, f, 8556841, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	g = *(*int32)(unsafe.Add(a, uint32(v-8)))
	if g == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c == 0 {
		goto g
	}
	i = 1
	j = 0
	d = Fn12324(m, c, -1, j)
	a = m.M
	if d == j {
		e = i
		goto c
	}
	if c == d {
		e = i
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = base.B2i32(x&255 != 0)
c:
	k = e
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if k != 0 {
		goto i
	}
	z = Fn13208(m, g, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto j
	}
	n = 3
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
b:
	m.G0 = b + 48
	return
d:
	f = l0 + 16
	goto e
a:
	return
f:
	h = 0
	Fn11878(m, h, 8490611, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	k = -1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = 8485721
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
func Fn8430(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, h, b, p, q, r, i, s, t, u, v, d, j, w, e, k int32
	var x, y, f, z, g, A, B, l, C, D, E, c, n int32
	o = m.G0
	h = 16
	b = o - h
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	r = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if q == 8 {
		goto d
	}
	i = 0
e:
	s = Fn9566(m, p, i, 9069318, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == -1 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = *(*int32)(unsafe.Add(a, uint32(v-8)))
	if d == 0 {
		goto f
	}
	e = -1
	if d == 0 {
		c = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
h:
	if f == 0 {
		c = e
		goto a
	}
	if f == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = z
j:
	if g == 0 {
		c = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if A != 6 {
		c = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	l = Fn12685(m, B, 9155984)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if l < 0 {
		c = e
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn12592(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	c = l
a:
	if c == -1 {
		goto k
	}
	n = 3
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
c:
	m.G0 = b + 16
	return
d:
	i = l0 + h
	goto e
b:
	return
f:
	j = 0
	Fn11878(m, j, 8490611, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto c
g:
	f = 0
	goto h
i:
	g = 0
	goto j
k:
	n = 2
	goto l
}
func Fn8436(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, f, q, r, s, t, c, g, u, v, e, h int32
	var w, i, x, j, y, d, k int32
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	if o == 8 {
		goto d
	}
	f = 0
e:
	q = Fn9566(m, n, f, 8556841, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	c = *(*int32)(unsafe.Add(a, uint32(t-8)))
	if c == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = -1
	h = Fn13200(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h < 0 {
		d = e
		goto b
	}
	i = Fn13202(m, c, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i < 0 {
		d = e
		goto b
	}
	j = Fn13195(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if j < 0 {
		d = e
		goto b
	}
	d = i + h + j
b:
	if d == -1 {
		goto g
	}
	k = 3
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
c:
	m.G0 = b + 32
	return
d:
	f = l0 + 16
	goto e
a:
	return
f:
	g = 0
	Fn11878(m, g, 8490611, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
g:
	k = 2
	goto h
}
func Fn8442(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, f, s, t, u, v, g, h, w, c, i, j int32
	var d, x, e, k, l, y, z, A, n int32
	o = m.G0
	b = o - 48
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	r = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 40
	if q == 8 {
		goto d
	}
	f = 0
e:
	s = Fn9566(m, p, f, 8556841, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	g = *(*int32)(unsafe.Add(a, uint32(v-8)))
	if g == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c == 0 {
		goto g
	}
	i = 1
	j = 0
	d = Fn12324(m, c, -1, j)
	a = m.M
	if d == j {
		e = i
		goto c
	}
	if c == d {
		e = i
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = base.B2i32(x&255 != 0)
c:
	k = e
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if k != 0 {
		goto i
	}
	z = Fn13211(m, g, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto j
	}
	n = 3
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
b:
	m.G0 = b + 48
	return
d:
	f = l0 + 16
	goto e
a:
	return
f:
	h = 0
	Fn11878(m, h, 8490611, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	k = -1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = 8826148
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
func Fn8445(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, f, s, t, u, v, g, h, w, c, i, j int32
	var d, x, e, k, l, y, z, A, n int32
	o = m.G0
	b = o - 48
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	r = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 40
	if q == 8 {
		goto d
	}
	f = 0
e:
	s = Fn9566(m, p, f, 8556841, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	g = *(*int32)(unsafe.Add(a, uint32(v-8)))
	if g == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c == 0 {
		goto g
	}
	i = 1
	j = 0
	d = Fn12324(m, c, -1, j)
	a = m.M
	if d == j {
		e = i
		goto c
	}
	if c == d {
		e = i
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = base.B2i32(x&255 != 0)
c:
	k = e
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if k != 0 {
		goto i
	}
	z = Fn13212(m, g, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto j
	}
	n = 3
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
b:
	m.G0 = b + 48
	return
d:
	f = l0 + 16
	goto e
a:
	return
f:
	h = 0
	Fn11878(m, h, 8490611, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	k = -1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = 8826148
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
func Fn8589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, d, j, k, f, g, l, n, o, p, q, e, r, s, t int32
	var u, v, w, c, h, x, y, z, A, B, C, D, E, F, G int32
	_ = F
	i = m.G0
	b = i - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(d)+76))
	k = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	f = 12
	g = l0 + 692
	l = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	q = *(*int32)(unsafe.Add(a, uint32(p)+180))
	e = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, d, f, b+f, 4, 0, g, l, n, o, q, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if l2 == 0 {
		c = e
		goto c
	}
	if e != 0 {
		c = e
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	v = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, s, 4, 0, 12, 1, t, u, l0+120)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = v
c:
	if l2 != 0 {
		goto d
	}
	if c != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.T0[B].(func(*base.Module, int32, int32))(m, g, 6)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	E = *(*int32)(unsafe.Add(a, uint32(D)+180))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return c
a:
	return 0
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	x = *(*int32)(unsafe.Add(a, uint32(h)+24))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.T0[y].(func(*base.Module, int32))(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, f, c, i, o, p, q, r, s, d, b, h, j, t, e, u int32
	var k, v, w, x, y, g, z, l, A int32
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = -2
	if l2 == 0 {
		d = f
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(i) <= 250 {
		goto f
	}
	switch i - 251 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
	if uint32(l2) < 9 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 9
	s = *(*int32)(unsafe.Add(a, uint32(c)+1))
	d = s
a:
	b = d
b:
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l2 == 0 {
		goto c
	}
	if uint32(b) <= uint32(l2+(n-h)) {
		goto c
	}
	j = 0
	Fn8929(m, j, 2, 8485545, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	b = o
	goto b
i:
	if uint32(l2) < 4 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 4
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	b = q | r<<16
	goto b
h:
	if uint32(l2) < 3 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 3
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	b = p
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 1
	b = -1
	goto b
c:
	if 2 <= uint32(b) {
		goto j
	}
	if b == 0 {
		goto k
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	y = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[7])))
	g = y
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if z&64 != 0 {
		goto l
	}
	l = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + b
	return
d:
	return
j:
	e = Fn9493(m, b, 1, 24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	k = e + 16
	if b != 0 {
		goto n
	}
o:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(b+k))) = uint8(v)
	g = e
	goto e
n:
	base.MemoryCopy(m, k, h, b)
	goto o
k:
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	g = w
	goto e
l:
	l = 6
	goto m
}
func Fn8745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, r, d, s, g, b, i, t, u, v, w, x, e, c, y, j int32
	var z, k, A, h, B, C, D, l, n, o, p, E, F, q int32
	f = 0
	r = m.G0
	d = r - 16
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	g = -2
	if l2 == f {
		e = g
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l3)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(i) <= 250 {
		goto f
	}
	switch i - 251 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
	if uint32(l2) < 9 {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 9
	x = *(*int32)(unsafe.Add(a, uint32(b)+1))
	e = x
a:
	c = e
b:
	if c != 0 {
		goto j
	}
	l = f
	n = f
	o = f
k:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	p = Fn11854(m, 0, 8430256, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if F&64 != 0 {
		goto l
	}
	q = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
d:
	m.G0 = d + 16
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	c = t
	goto b
i:
	if uint32(l2) < 4 {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 4
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	c = v | w<<16
	goto b
h:
	if uint32(l2) < 3 {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 3
	u = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	c = u
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	c = -1
	goto b
j:
	if l2 == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(c) <= uint32(l2+(s-y)) {
		goto e
	}
	j = 0
	Fn8929(m, j, 2, 8485545, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto d
e:
	if uint32(c) <= 3 {
		goto n
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	B = int32(*(*int16)(unsafe.Add(a, uint32(h))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = h + c
	l = C
	n = D
	o = B
	goto k
c:
	return
n:
	k = 0
	Fn8929(m, k, 2, 8814598, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto d
l:
	q = 6
	goto m
}
func Fn8952(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, v, b, j, k, l, w, x, c, n, o, d, p, y, e, z int32
	var A, B, f, q, C, D, E, r, s, g, t, u, F, h, G int32
	var H int64
	_, _ = w, C
	i = 0
	v = m.G0
	b = v - 192
	m.G0 = b
	j = i
	k = -1
	l = i
d:
	if k != 1 {
		goto e
	}
	o = j
	d = l
f:
	p = -1
	if o != 0 {
		f = p
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[63]))
	e = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, 2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e == 0 {
		f = p
		goto b
	}
	Fn11621(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn9443(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = 0
b:
	*(*int32)(unsafe.Add(a, _consts[43])) = d
	q = *(*int32)(unsafe.Add(a, _consts[28]))
	if q == 0 {
		goto g
	}
	C = Fn9983(m, q, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
g:
	m.G0 = b + 192
	return f
e:
	w = 25638312
	x = *(*int32)(unsafe.Add(a, _consts[43]))
	c = b + 16
	*(*int32)(unsafe.Add(a, _consts[43])) = c
	n = b + 12
	if n != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
		*(*int32)(unsafe.Add(a, uint32(c))) = n
		o = 0
		d = x
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	E = int32(m.ExcTag)
	H = int64(m.ExcVals[0])
	m.ExcPending = 0
	if E == 0 {
		goto h
	}
	m.ExcPending = 1
i:
	return 0
h:
	r = int32(H)
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(r+4)))
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	t = b + 12
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if u == 0 {
		goto c
	}
	if t == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F == t {
		goto j
	}
	h = 0
k:
	if h == 0 {
		goto l
	}
	j = s
	k = h
	l = d
	goto d
c:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = u
	goto k
l:
	Fn12165(m, g, s)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8954(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, G, H, I, f, g, J, aB, K, aC, L, h, N, i, aD, j int32
	var O, P, k, l, Q, aE, R, aF, S, n, T, o, aG, p, U, V int32
	var q, r, W, aH, X, aI, Y, s, Z, t, aJ, aa, ab, ac, u, v int32
	var ad, aK, ae, aL, af, w, ag, x, aM, ah, ai, y, z, aj, aN, ak int32
	var aO, al, A, am, B, e, d, C, an, ao, ap, aP, aq, ar, as, at int32
	var au, D, av, aw, ax, ay, aQ, az, E, F, aA, b int32
	c = 1
	if l0 == 0 {
		b = c
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if G == 2 {
		goto j
	}
	j = G
k:
	if j == 3 {
		goto l
	}
	p = j
m:
	if p == 4 {
		goto n
	}
	aa = p
o:
	if aa != 6 {
		goto b
	}
	ab = l0 + 16
	ac = 8582221
	if ab == ac {
		goto p
	}
	u = ab
	v = ac
	ad = 6
q:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[38]))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[38]))))
	if ae == af {
		goto r
	}
	x = ae - af
c:
	if x == 0 {
		goto s
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aM != 6 {
		goto b
	}
	ah = l0 + 16
	ai = 8437896
	if ah == ai {
		goto t
	}
	y = ah
	z = ai
	aj = 6
u:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[38]))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[38]))))
	if ak == al {
		goto v
	}
	B = ak - al
d:
	if B == 0 {
		b = c
		goto a
	}
b:
	e = l0 + 16
e:
	d = e + 1
	C = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	an = C & 255
	if an == 32 {
		e = d
		goto e
	}
	if 4294967290 < uint32(C-14) {
		e = d
		goto e
	}
	ao = 1
	switch an - 43 {
	case 0:
		ap = ao
		goto f
	default:
	case 2:
		goto w
	}
	aq = d - 1
	ar = C
	as = ao
x:
	at = 0
	au = ar - 48
	if uint32(au) <= 9 {
		goto y
	}
	E = at
z:
	if as != 0 {
		goto A
	}
	F = E
B:
	if 2 < uint32(F&255) {
		goto C
	}
	aA = F
D:
	b = aA
a:
	return b & 255
j:
	H = l0 + 16
	I = 8673838
	if H == I {
		goto E
	}
	f = H
	g = I
	J = 2
F:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[38]))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[38]))))
	if K == L {
		goto G
	}
	i = K - L
g:
	if i == 0 {
		b = c
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = aD
	goto k
E:
	i = 0
	goto g
H:
	i = 0
	goto g
G:
	h = 1
	N = J - h
	if N != 0 {
		f = f + h
		g = g + h
		J = N
		goto F
	}
	goto H
l:
	O = l0 + 16
	P = 8537989
	if O == P {
		goto I
	}
	k = O
	l = P
	Q = 3
J:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[38]))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[38]))))
	if R == S {
		goto K
	}
	o = R - S
h:
	if o == 0 {
		b = c
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = aG
	goto m
I:
	o = 0
	goto h
L:
	o = 0
	goto h
K:
	n = 1
	T = Q - n
	if T != 0 {
		k = k + n
		l = l + n
		Q = T
		goto J
	}
	goto L
n:
	U = l0 + 16
	V = 8780740
	if U == V {
		goto M
	}
	q = U
	r = V
	W = 4
N:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[38]))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[38]))))
	if X == Y {
		goto O
	}
	t = X - Y
i:
	if t == 0 {
		b = c
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = aJ
	goto o
M:
	t = 0
	goto i
P:
	t = 0
	goto i
O:
	s = 1
	Z = W - s
	if Z != 0 {
		q = q + s
		r = r + s
		W = Z
		goto N
	}
	goto P
p:
	x = 0
	goto c
Q:
	x = 0
	goto c
r:
	w = 1
	ag = ad - w
	if ag != 0 {
		u = u + w
		v = v + w
		ad = ag
		goto q
	}
	goto Q
s:
	b = 2
	goto a
t:
	B = 0
	goto d
R:
	B = 0
	goto d
v:
	A = 1
	am = aj - A
	if am != 0 {
		y = y + A
		z = z + A
		aj = am
		goto u
	}
	goto R
f:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	aq = d
	ar = aP
	as = ap
	goto x
w:
	ap = 0
	goto f
y:
	D = aq + 1
	av = au
	aw = at
S:
	ax = 10
	ay = aw*ax - av
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	az = aQ - 48
	if uint32(az) < uint32(ax) {
		D = D + 1
		av = az
		aw = ay
		goto S
	}
	E = ay
	goto z
A:
	F = 0 - E
	goto B
C:
	aA = 1
	goto D
}
func Fn9002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, g, e, h, c, i, j, k, d, l, n, o, p, f, q int32
	b = Fn9490(m, l1&-8+24)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	e = b + 16
	if l1 != 0 {
		goto c
	}
d:
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+e))) = uint8(h)
	c = Fn9498(m, 1, 44)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if j&64 == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l4 & -61456
	if l3 != 0 {
		goto g
	}
	d = 16384
h:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	l = Fn9490(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if o&64 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	f = p - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	return c
a:
	return 0
c:
	base.MemoryCopy(m, e, l0, l1)
	goto d
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
	goto f
g:
	d = (l3 + 4095) & -4096
	goto h
}
func Fn9008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, C, b, D, e, E, r, f, F, s, G, g, h, i, t, u int32
	var v, j, w, k, x, l, n, o, y, z, A, p, B, q, H, I int32
	var d int32
	c = 0
	C = m.G0
	b = C - 32
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, _consts[64]))
	if D == c {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[65]))
	if e == 0 {
		d = c
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[66]))
	if e <= 0 {
		d = c
		goto a
	}
	r = e
	f = E
e:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	s = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if l3 == G {
		goto f
	}
g:
	x = r - 1
	if x != 0 {
		r = x
		f = f + 4
		goto e
	}
	d = c
a:
	m.G0 = b + 32
	return d
h:
	if l1 == l3 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	Fn8929(m, 8704738, 2, 9265031, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
k:
	d = 1
	goto a
f:
	g = 0
	if l3 == g {
		k = g
		goto c
	}
	h = s + 16
	i = l2
	t = l3
l:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if u == v {
		goto m
	}
	k = u - v
c:
	if k == 0 {
		goto h
	}
	goto g
m:
	j = 1
	w = t - j
	if w != 0 {
		h = h + j
		i = i + j
		t = w
		goto l
	}
	k = g
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	Fn8929(m, 8704738, 2, 8873291, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto k
i:
	l = 0
	if l3 == l {
		q = l
		goto d
	}
	n = l0
	o = l2
	y = l3
o:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if z == A {
		goto p
	}
	q = z - A
d:
	if q == 0 {
		goto n
	}
	goto j
p:
	p = 1
	B = y - p
	if B != 0 {
		n = n + p
		o = o + p
		y = B
		goto o
	}
	q = l
	goto d
b:
	return 0
}
func Fn9034(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, t, u, b, v, g, h, w, c, x, i, j, k, l, n, y int32
	var o, p, z, q, r, s, d, e, A, B int32
	_ = A
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto f
	}
	if l1 != 1 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	if u != 1 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b == 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if v == 0 {
		goto c
	}
	g = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = *(*int32)(unsafe.Add(a, _consts[67]))
	if w == 0 {
		o = g
		p = h
		goto d
	}
	d = g
	e = h
a:
	A = Fn8990(m, d, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	return
f:
	m.T0[f].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return
	}
e:
	return
c:
	q = *(*int32)(unsafe.Add(a, _consts[67]))
	if q != 0 {
		goto g
	}
	r = 15
h:
	if q != 0 {
		goto i
	}
	s = 9140896
j:
	d = s
	e = r
	goto a
d:
	Fn11352(m, o, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != 0 {
		goto k
	}
l:
	i = *(*int32)(unsafe.Add(a, _consts[67]))
	if i != 0 {
		goto m
	}
	j = 15
n:
	if i != 0 {
		goto o
	}
	k = 9140896
p:
	d = k
	e = j
	goto a
q:
	l = c + 16
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, _consts[67]))
	if y != 0 {
		d = l
		e = n
		goto a
	}
	o = l
	p = n
	goto d
k:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if x != 0 {
		goto q
	}
	goto l
m:
	j = 8
	goto n
o:
	k = 8782457
	goto p
g:
	r = 8
	goto h
i:
	s = 8782457
	goto j
}
func Fn9075(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, q, e, r, f, s, t, b, u, c, g, h, v, i, j int32
	var k, w, l, x, y, z, d, A, B, C, n, D, E int32
	_ = B
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if q == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[70]))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	f = r - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn11804(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	b = Fn11261(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = 775
	*(*int32)(unsafe.Add(a, _consts[70])) = b
	c = *(*int32)(unsafe.Add(a, _consts[71]))
	if c == 0 {
		d = b
		goto c
	}
	g = 69
	h = Fn28014(m, c, g)
	a = m.M
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if v == g {
		goto e
	}
	i = 0
f:
	if i == 0 {
		goto g
	}
h:
	x = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[x].(func(*base.Module, int32))(m, 25635736)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[70]))
	d = z
c:
	Fn9078(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn11293(m, 25638224, l0, 25635736)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[70]))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = D + 1
	E = m.G0
	m.G0 = E + 32
	return 0
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	i = h
	goto f
g:
	j = 101
	k = Fn28014(m, c, j)
	a = m.M
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if w == j {
		goto i
	}
	l = 0
j:
	if l == 0 {
		d = b
		goto c
	}
	goto h
i:
	l = k
	goto j
}
func Fn9181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, d, l, n, o, g, b, p, h, q, i, r, s, t, j int32
	var u, v, w, k, x, y, z, A, B, C, D, E, F, G, H, I int32
	var e int32
	_, _, _ = v, y, E
	f = -1
	if l1 == 4 {
		e = f
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		e = f
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == 25493472 {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	b = Fn9188(m, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(j)+12))
	v = Fn9245(m, b, j+16, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(k)+104))
	y = Fn9234(m, k, 3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l0
	A = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
	B = A | 16
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C | 128
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = Fn9253(m, D, x, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = Fn9143(m, G, l1, l2, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = H
b:
	return e
c:
	n = Fn9143(m, d, l1, l2, 0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return n
	}
a:
	return 0
d:
	if l1|l2 != 0 {
		goto f
	}
	g = 0
g:
	return g
f:
	g = -1
	goto g
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if h != 0 {
		goto h
	}
	i = 0
i:
	Fn9220(m, 0, i, 8, 2, 1, 17, 9223574, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return -1
h:
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i = q
	goto i
}
func Fn9369(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s int32
	_, _, _, _ = h, k, o, r
	c = m.G0
	b = c + -64
	m.G0 = b
	switch l1 - 4 {
	case 0:
		goto d
	default:
	case 4:
		goto e
	}
	if l1&6 != 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	n = *(*int32)(unsafe.Add(a, _consts[73]))
	o = Fn27967(m, n, 8951221, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	q = *(*int32)(unsafe.Add(a, _consts[73]))
	r = Fn27967(m, q, 8951161, c+-48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	j = *(*int32)(unsafe.Add(a, _consts[73]))
	k = Fn27967(m, j, 8951165, c+-16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if uint32(d) <= uint32(l2) {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	f = *(*int32)(unsafe.Add(a, uint32(e+l2<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 16
	g = *(*int32)(unsafe.Add(a, _consts[73]))
	h = Fn27967(m, g, 9234934, c+-32)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto b
	}
a:
	return
}
func Fn9383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, j, k, l, h, f, s, d, t, n, u, v, i, e, w, x int32
	var y, z, A, B, C, o, g, p, D, E, q, F, c, r int32
	if l2 != 0 {
		goto f
	}
g:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b&33554431 == 0 {
		goto h
	}
	j = int32(uint32(b)>>13)&2 | b&1022
	if b&4096 != 0 {
		goto i
	}
	k = j
j:
	l = int32(uint32(b)>>7)&256 | k
	if b&128 != 0 {
		goto k
	}
	h = l
l:
	if b&29360128 == 0 {
		c = h
		goto a
	}
	f = h | 256
	if l2 == 0 {
		c = f
		goto a
	}
	if b&16777216 == 0 {
		c = f
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = Fn11712(m, s, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	if l0 == 0 {
		goto e
	}
	n = Fn11331(m, l0+204, d)
	a = m.M
	if n == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	p = u
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if D&64 != 0 {
		c = f
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	q = E - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		c = f
		goto a
	}
	Fn9443(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	c = f
a:
	if c&960 != 0 {
		goto n
	}
	r = c
o:
	return r
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto g
h:
	return -520094722
i:
	k = j | 553646528
	goto j
k:
	h = l | 553646080
	goto l
d:
	return 0
e:
	v = *(*int32)(unsafe.Add(a, _consts[74]))
	i = Fn11331(m, v, d)
	a = m.M
	if i == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if w&4 != 0 {
		goto p
	}
q:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if C != 2 {
		g = e
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+320))
	if o == 0 {
		goto b
	}
	if o == 0 {
		g = e
		goto c
	}
b:
	g = 0
c:
	p = g
	goto m
p:
	x = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if x&16 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[76]))
	z = *(*int32)(unsafe.Add(a, _consts[77]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	B = base.I32_div_s(i-A, int32(24))
	if uint32(B) < uint32(y) {
		g = e
		goto c
	}
	goto q
n:
	r = c | -1073741824
	goto o
}
func Fn9401(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, d, f, j, k, l, b, g, n, o, p, q, r, h int32
	var i float64
	c = 0
	if l1 == 14 {
		goto d
	}
	e = c
e:
	if l1 == 13 {
		goto f
	}
	d = e
g:
	if d != 0 {
		goto h
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if p != 5 {
		goto b
	}
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(i, i) != 0 {
		goto b
	}
	return -1
d:
	e = 8569
	goto e
f:
	d = 8568
	goto g
h:
	switch l1 - 13 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	if l1 != 52 {
		b = c
		goto a
	}
j:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	b = base.B2i32(l == 5)
a:
	g = b
k:
	if g != 0 {
		goto l
	}
	n = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	return n
i:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if f == 6 {
		b = c
		goto a
	}
	if uint32(f) < 4 {
		b = 1
		goto a
	}
	j = Fn9869(m, l2)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		g = j ^ 1
		goto k
	}
c:
	return 0
l:
	return -1
b:
	q = Fn11668(m, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q != 0 {
		goto m
	}
	h = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	return 0
m:
	h = 3
	goto n
}
func Fn9524(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, g, d, e, h, i, j, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if b == 10 {
		goto a
	}
	d = l0
	e = b
b:
	switch e&255 - 2 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 8, 9, 13, 15:
		goto k
	case 10:
		goto l
	case 11:
		goto m
	case 12:
		goto n
	case 14:
		goto o
	case 16:
		goto p
	case 17:
		goto q
	default:
		f = 8710982
	}
r:
	return f
p:
	f = 8705109
	goto r
d:
	return 8780740
c:
	return 8800673
k:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	return 8493992
o:
	return 8896023
n:
	return 8891287
h:
	return 8414685
m:
	return 8839066
l:
	return 8839331
j:
	return 8869551
g:
	return 8758555
f:
	return 8494133
e:
	return 8459864
i:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	return j + 16
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	d = c + 8
	e = g
	goto b
}
func Fn9548(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, e, i, j, k, l, n, o, b, p, q, r, s, t, f int32
	var u, v, w, g, c int32
	var x int64
	h = m.G0
	d = h - 16
	m.G0 = d
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if uint32(e) <= 5 {
		goto d
	}
	if e != 8 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = *(*int32)(unsafe.Add(a, uint32(p)+72))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, b, d, 6)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = 0
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	f = t - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v&-1008 != 0 {
		goto c
	}
	Fn11215(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = x
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	c = g
b:
	m.G0 = d + 16
	return c
d:
	if e == 1 {
		goto g
	}
h:
	Fn11647(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
i:
	n = *(*int32)(unsafe.Add(a, _consts[28]))
	if n != 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = o
	goto b
g:
	i = Fn9549(m, 8758555, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto k
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if k == 6 {
		goto i
	}
	goto h
a:
	return 0
k:
	c = 0
	goto b
j:
	c = 0
	goto b
e:
	c = 0
	goto b
f:
	Fn11600(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, b, e, f, B, p, C, q, h, D, i, d, r, j, s, k int32
	var t, l, u, v, w, n, E, x, o, y, z, g, F, c, G, H int32
	var I, J, K int32
	_, _ = H, J
	A = m.G0
	b = A - 32
	m.G0 = b
	e = Fn28022(m, l3)
	a = m.M
	f = Fn9490(m, e&-8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	p = f + 16
	if e != 0 {
		goto d
	}
e:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(e+p))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < h {
		goto b
	}
	if h <= 47 {
		goto f
	}
g:
	i = b + 28
	d = 0
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	j = base.B2i32(r == 45)
	s = l1 + j
	k = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if base.B2i32(k == 48)&base.B2i32(2 <= uint32(l2)) != 0 {
		c = d
		goto a
	}
	t = l2 - j
	if 10 < t {
		c = d
		goto a
	}
	if base.B2i32(t == 10)&base.B2i32(51 <= k) != 0 {
		c = d
		goto a
	}
	l = k - 48
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	if r == 45 {
		goto h
	}
	u = 1
i:
	if l2 != u {
		goto j
	}
	g = l
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if F == 45 {
		goto l
	}
	if g < 0 {
		c = d
		goto a
	}
m:
	c = 1
a:
	if c == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	H = Fn11310(m, q, G, b+8)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
n:
	m.G0 = b + 32
	return
c:
	return
d:
	base.MemoryCopy(m, p, l3, e)
	goto e
b:
	J = Fn11300(m, q, l1, l2, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	goto n
f:
	if h != 45 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((D-58)&255) < 246 {
		goto b
	}
	goto g
h:
	u = 2
	goto i
j:
	v = j ^ -1 + l2
	w = l
	n = s + 1
o:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	x = (E - 48) & 255
	if 9 < uint32(x) {
		c = d
		goto a
	}
	o = w*10 + x
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	y = 1
	z = v - y
	if z != 0 {
		v = z
		w = o
		n = n + y
		goto o
	}
	g = o
	goto k
l:
	if g-1 < 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0 - g
	goto m
}
func Fn9693(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, b, c, r, s, i, t, u, j, v, d, e, k, f, w, g int32
	var x, y, l, z, n, h, o, p, A, B int32
	_, _ = r, x
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	c = Fn28022(m, l0)
	a = m.M
	r = Fn11745(m, b+8, c, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = c
	j = 0
	Fn9694(m, b+8, l1, j, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = Fn28022(m, l2)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e != 0 {
		goto d
	}
	g = d
e:
	x = Fn11745(m, b+8, g, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = l
	h = g
	o = z
f:
	if d != 0 {
		goto g
	}
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(p+h)+16)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = h
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.G0 = b + 16
	return B
a:
	return 0
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(i)+12))
	base.MemoryCopy(m, i+t+16, l0, c)
	goto c
d:
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = k + d
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(f) < uint32(w) {
		n = e
		h = f
		o = k
		goto f
	}
	g = f
	goto e
g:
	base.MemoryCopy(m, n+o+16, l2, d)
	goto h
}
func Fn9902(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, n, o, v, c, w, d, x, y, z, p, A, B, e, f, g int32
	var C, q, h, i, j, r, s, t, k, u, l, D, E int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto b
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 1 < uint32((n-513)&65535) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if v != 256 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(o)+8))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if w != 64 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if x != 64 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if y != 6 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if z != 6 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if A != 4 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if B != 1936287860 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != f {
		goto d
	}
e:
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(D)
	return
b:
	return
a:
	if n&64 != 0 {
		goto b
	}
	Fn9692(m, b, 7412, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto f
	}
	goto b
d:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != C {
		goto a
	}
	q = 16
	h = 0
	if g == h {
		l = h
		goto c
	}
	i = e + q
	j = f + q
	r = g
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if s == t {
		goto h
	}
	l = s - t
c:
	if l != 0 {
		goto a
	}
	goto e
h:
	k = 1
	u = r - k
	if u != 0 {
		i = i + k
		j = j + k
		r = u
		goto g
	}
	l = h
	goto c
f:
	return
}
func Fn10082(m *base.Module, l0 int32) {
	a := m.M
	var j, b, k, l, n, o, p, d, e, q, r, f, s, t, g, u int32
	var c, h, v, i, w int32
	j = m.G0
	b = j - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = Fn10083(m, k, l, b+28)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if p == 1 {
		goto c
	}
	d = 16384
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	Fn11872(m, d, 9031883, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = g
f:
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h&64 != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	i = v - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto b
	}
	if h&128 != 0 {
		goto g
	}
	Fn9443(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	d = 8192
	goto d
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn11872(m, d, 9031848, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = f
	goto f
g:
	Fn28045(m, c)
	a = m.M
	goto b
}
func Fn10566(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, r, b, c, h, i, s, d, e, j, t, k, l, u, v int32
	var w, x, y, z, A, f, g, B, n, C, o, D, E, F, G int32
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + b
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if h == 12 {
		goto e
	}
	d = c
	e = h
f:
	if e != 8 {
		goto g
	}
	k = d
h:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	u = *(*int32)(unsafe.Add(a, uint32(r)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+44))
	m.T0[y].(func(*base.Module, int32, int32, int32))(m, l, u, v+w)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = A
b:
	g = l0 + f
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if B == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	o = C - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn11804(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = m.G0
	m.G0 = G + 32
	return F + 28
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	d = i
	e = s
	goto f
g:
	if e != 10 {
		f = b
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if t != 8 {
		f = b
		goto b
	}
	k = j + 8
	goto h
a:
	return 0
}
func Fn10763(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, f, l, g, n, h, b, i, o, p, d, e, q, j, r int32
	var s int64
	if l1 == 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if k != 10 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l == 1 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+27)))
	if n != 2 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if base.B2i32(3 <= uint32(h-129))&base.B2i32(h != 60) != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i - 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if j&65280 == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
a:
	return
b:
	s = *(*int64)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l1))) = s
	Fn9486(m, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		return
	}
	return
}
func Fn10880(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, n, c, o, e, f, p, q, r, b, s, g, t, u, v int32
	var w, x, h, y, z, d, A, i, B, j, C, D, E, F int32
	_, _ = q, u
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 6 {
		goto f
	}
	b = Fn11655(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g != 0 {
		goto g
	}
c:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if w&64 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if A == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	j = B - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11804(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = m.G0
	m.G0 = F + 32
	return E + 28
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[78]))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, e+16, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto b
	}
a:
	return 0
g:
	t = *(*int32)(unsafe.Add(a, _consts[78]))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, b+16, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10968(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, f, g, o, b, h, d, p, q, e, i, r, s, t, j int32
	var k, u, v, w, l int32
	_ = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if f == 10 {
		goto a
	}
	b = c
	h = f
b:
	if 2 <= uint32(h&255) {
		goto c
	}
	l = l1 + 28
d:
	return l
a:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	b = g + 8
	h = o
	goto b
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + q
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	if i&65280 != 0 {
		goto e
	}
f:
	s = 25493620
	t = *(*int32)(unsafe.Add(a, _consts[79]))
	j = t - 1
	*(*int32)(unsafe.Add(a, _consts[79])) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == 0 {
		goto g
	}
h:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if u != 1 {
		l = k
		goto d
	}
	v = Fn10127(m, l0, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto i
	}
	return v
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	goto f
g:
	*(*int32)(unsafe.Add(a, _consts[79])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto h
i:
	return 0
}
func Fn11289(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, o, d, g, p, q, A, B, h, r, s, t, i, u, e, c int32
	var C, j, v, w, f, D, k, x, y, l, z, n int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, _consts[81]))
	if o == 0 {
		n = b
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[50]))
		g = 12
		p = o * g
		q = p - g
		A = base.I32_div_u_s(q, g)
		if A&1 != 0 {
			i = b
			u = d
		} else {
			B = *(*int32)(unsafe.Add(a, uint32(d)))
			if l0 == B {
				h = *(*int32)(unsafe.Add(a, uint32(d)+4))
				if uint32(h) < uint32(b) {
					r = h
				} else {
					r = b
				}
				if uint32(h) < uint32(l1) {
					s = b
				} else {
					s = r
				}
				t = s
			} else {
				t = b
			}
			i = t
			u = d + 12
		}
		if uint32(q) < 12 {
			n = i
		} else {
			e = i
			c = u
			for {
				C = *(*int32)(unsafe.Add(a, uint32(c)))
				if l0 == C {
					j = *(*int32)(unsafe.Add(a, uint32(c+4)))
					if uint32(j) < uint32(e) {
						v = j
					} else {
						v = e
					}
					if uint32(j) < uint32(l1) {
						w = e
					} else {
						w = v
					}
					f = w
				} else {
					f = e
				}
				D = *(*int32)(unsafe.Add(a, uint32(c+12)))
				if l0 == D {
					k = *(*int32)(unsafe.Add(a, uint32(c+16)))
					if uint32(k) < uint32(f) {
						x = k
					} else {
						x = f
					}
					if uint32(k) < uint32(l1) {
						y = f
					} else {
						y = x
					}
					l = y
				} else {
					l = f
				}
				z = c + 24
				if z != d+p {
					e = l
					c = z
					continue
				}
				break
				break
			}
			n = l
		}
	}
	return n
}
func Fn11349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, j, e, k, f, l, g, n, o, p, h, t, q, i, r, s int32
	var d, u, a int32
	c = 0
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	e = base.B2i32(j == 45)
	k = l0 + e
	f = int32(*(*int8)(unsafe.Add(b, uint32(k))))
	if base.B2i32(f == 48)&base.B2i32(2 <= uint32(l1)) != 0 {
		a = c
		goto a
	}
	l = l1 - e
	if 10 < l {
		a = c
		goto a
	}
	if base.B2i32(l == 10)&base.B2i32(51 <= f) != 0 {
		a = c
		goto a
	}
	g = f - 48
	*(*int32)(unsafe.Add(b, uint32(l2))) = g
	if j == 45 {
		goto b
	}
	n = 1
c:
	if l1 != n {
		goto d
	}
	d = g
e:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if u == 45 {
		goto f
	}
	if d < 0 {
		a = c
		goto a
	}
g:
	a = 1
a:
	return a
b:
	n = 2
	goto c
d:
	o = e ^ -1 + l1
	p = g
	h = k + 1
h:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	q = (t - 48) & 255
	if 9 < uint32(q) {
		a = c
		goto a
	}
	i = p*10 + q
	*(*int32)(unsafe.Add(b, uint32(l2))) = i
	r = 1
	s = o - r
	if s != 0 {
		o = s
		p = i
		h = h + r
		goto h
	}
	d = i
	goto e
f:
	if d-1 < 0 {
		a = c
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = 0 - d
	goto g
}
func Fn11374(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, i, o, c, j, f, k, l, g, b, p, d, q, h, e, r int32
	var s int32
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if n == 1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[82]))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 96 <= uint32(j-f) {
		goto c
	}
	k = 112
	l = j - c
	if uint32(l) <= uint32(k) {
		goto d
	}
	g = l
e:
	b = Fn9490(m, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, _consts[82])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + g
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 112
	d = b + 16
g:
	base.MemoryCopy(m, d, l0, int32(92))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q | 33554432
	h = d
h:
	e = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if e == 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if r&64 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
a:
	return h
b:
	i = Fn9441(m, 92)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		base.MemoryCopy(m, i, l0, int32(92))
		h = i
		goto h
	}
f:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 96
	d = f
	goto g
d:
	g = k
	goto e
}
func Fn11477(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, g, h, i, e, j, k, c, l, f int32
	_ = h
	b = 0
c:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	if uint32((d-97)&255) < 26 {
		goto a
	}
	if d&255 == 95 {
		goto a
	}
	if 25 < uint32((d-65)&255) {
		goto d
	}
a:
	b = b + 1
	goto c
d:
	if b == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, _consts[83]))
	if e != 0 {
		goto f
	}
g:
	c = Fn9490(m, b&-8+24)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	if b != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(b+c+16))) = uint8(f)
	return f
e:
	g = *(*int32)(unsafe.Add(a, _consts[84]))
	h = Fn9987(m, g, 8605987, 0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return -1
	}
b:
	return 0
f:
	j = *(*int32)(unsafe.Add(a, _consts[85]))
	m.T0[e].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 1, 262, 0, l1, b, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto g
h:
	base.MemoryCopy(m, c+16, l1, b)
	goto i
}
func Fn11548(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, A, U, B, C, V, W, o, p, X, D, q, E, f, g, Y int32
	var F, Z, aa, G, r, H, s, h, I, ab, ac, e, i, J, K, t int32
	var u, v, ad, L, w, b, ae, j, N, k, O, x, af, ag, d, ah int32
	var ai, y, P, Q, l, R, n, z, S, c int32
	_ = V
	T = m.G0
	A = T - 16
	m.G0 = A
	U = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if U != 0 {
		goto l
	}
m:
	I = 0
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ab != 0 {
		c = I
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ac == 0 {
		c = I
		goto a
	}
	c = -1
a:
	m.G0 = A + 16
	return c
n:
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if i&14 == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[86]))
	if J == 0 {
		goto o
	}
	b = J
p:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ae == b {
		goto c
	}
	if i&8 != 0 {
		goto q
	}
r:
	if i&4 != 0 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+32))
	y = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if b == 0 {
		goto t
	}
	P = 1
	if y == b {
		z = P
		goto e
	}
	Q = y
u:
	l = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if l != 0 {
		goto v
	}
w:
	if l != 0 {
		z = P
		goto e
	}
	R = b
x:
	n = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if y != n {
		goto y
	}
f:
	z = base.B2i32(n != 0)
e:
	S = z
z:
	if S == 0 {
		goto g
	}
c:
	c = e
	goto a
l:
	B = l0 + 88
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C == 0 {
		goto A
	}
	o = C
B:
	p = *(*int32)(unsafe.Add(a, uint32(B)+16))
	X = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = *(*int32)(unsafe.Add(a, uint32(p+(X|o)<<2)))
	if D == -1 {
		goto C
	}
	q = D + p
	E = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if E == l1 {
		s = q
		goto h
	}
	f = q
	g = E
D:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if Y != o {
		goto d
	}
	if g == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if F != Z {
		goto d
	}
	aa = Fn28009(m, g+16, l1+16, F)
	a = m.M
	if aa == 0 {
		s = f
		goto h
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if G == -1 {
		goto E
	}
	r = G + p
	H = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if H != l1 {
		f = r
		g = H
		goto D
	}
	s = r
h:
	h = s
i:
	if h != 0 {
		goto n
	}
	goto m
A:
	V = Fn11774(m, l1)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = W
	goto B
C:
	h = 0
	goto i
E:
	h = 0
	goto i
g:
	c = -1
	goto a
o:
	K = *(*int32)(unsafe.Add(a, _consts[87]))
	if K != 0 {
		goto F
	}
G:
	w = 0
j:
	b = w
	goto p
F:
	t = K
H:
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if u != 0 {
		goto I
	}
J:
	L = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if L != 0 {
		t = L
		goto H
	}
	goto G
I:
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ad != 1 {
		w = v
		goto j
	}
	if v != 0 {
		w = v
		goto j
	}
	goto J
q:
	j = 0
	if b == j {
		d = j
		goto b
	}
	if b == l0 {
		d = j
		goto b
	}
	N = l0
K:
	k = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if k != 0 {
		goto L
	}
M:
	if k == 0 {
		d = j
		goto b
	}
	O = Fn11331(m, b+88, l1)
	a = m.M
	if O == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(O)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if af&4 == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if ag == b {
		d = x
		goto b
	}
k:
	d = 0
b:
	if d != 0 {
		goto N
	}
	if i&1 != 0 {
		goto c
	}
	goto r
L:
	if b != k {
		N = k
		goto K
	}
	goto M
N:
	c = d
	goto a
s:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ah != l0 {
		c = 0
		goto a
	}
	goto g
t:
	S = 0
	goto z
v:
	if b != l {
		Q = l
		goto u
	}
	goto w
y:
	if n != 0 {
		R = n
		goto x
	}
	goto f
	goto f
}
func Fn11668(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, j, k, g, h, c, l, n, o, p, q, r, s, t, u int32
	var v, d, w int32
	var e, x, i float64
	b = l0
c:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if f != 10 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	b = w + 8
	goto c
e:
	return d
d:
	switch f - 3 {
	case 0:
		goto a
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	default:
	}
l:
	return 0
b:
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	d = base.B2i32(v != 0)
	goto b
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+72))
	if r == 3283 {
		goto m
	}
	s = Fn11669(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto n
	}
	return s
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+24))
	return base.B2i32(o != 0)
a:
	return 1
h:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 1 < uint32(h) {
		goto a
	}
	c = 0
	if h == c {
		d = c
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if l == 48 {
		d = c
		goto b
	}
	goto a
g:
	e = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(e, e) != 0 {
		goto o
	}
	i = e
p:
	if base.F64_ne(i, float64(0)) != 0 {
		goto a
	}
	goto l
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	return base.B2i32(j != 0)
o:
	Fn11645(m, 18)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		x = *(*float64)(unsafe.Add(a, uint32(b)))
		i = x
		goto p
	}
n:
	return 0
m:
	return 1
}
func Fn11729(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, q, g, r, s, b, h, i, j, t, k, u, l, v, c, w int32
	var x, y, z, A, B, n, o, C, p, D, f, d, E, F, G, H int32
	var I, J int32
	e = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q == e {
		goto c
	}
	g = Fn9680(m, 128)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s == 0 {
		f = g
		goto b
	}
	b = l0 + 49
	h = g
	i = e
d:
	j = b - 9
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if t != 0 {
		goto e
	}
f:
	l = Fn9668(m, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b-17)))
	if c != 0 {
		goto g
	}
	n = l
h:
	o = Fn9684(m, h, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = i + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(p) < uint32(D) {
		b = b + 24
		h = o
		i = p
		goto d
	}
	f = o
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if E&64 == 0 {
		goto i
	}
j:
	G = Fn9669(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn9673(m, 546, G, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return I
c:
	f = e
	goto b
a:
	return 0
e:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
	goto f
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if w&64 == 0 {
		goto k
	}
l:
	y = Fn9669(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn9673(m, 549, y, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = A
	goto h
k:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
	goto l
i:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
	goto j
}
func Fn11948(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, s, t, u, h, i, j, v, w, x, c, y, k, z, l, n int32
	var d, e, o, A, p, B, q, f, r, g, C, D, E int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	switch s - 1 {
	case 0:
		goto f
	case 1:
		goto c
	default:
	}
g:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i <= h {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[88]))
	if j <= 0 {
		goto b
	}
	if i <= j {
		goto b
	}
	v = 257
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(v)
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w + x*100
	return 2
c:
	Fn11946(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto h
	}
	goto g
f:
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto c
h:
	return 0
b:
	c = Fn11258(m, b+108, 8488945, 6)
	a = m.M
	if c == 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if y != 6 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if z != 12 {
		goto a
	}
	l = k + 16
	n = 8780859
	if l == n {
		goto i
	}
	d = l
	e = n
	o = 12
j:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[38]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[38]))))
	if p == q {
		goto k
	}
	g = p - q
d:
	if g != 0 {
		goto a
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if C != 1 {
		goto a
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if D != 1 {
		goto a
	}
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(E)
a:
	return 0
i:
	g = 0
	goto d
e:
	g = 0
	goto d
k:
	f = 1
	r = o - f
	if r != 0 {
		d = d + f
		e = e + f
		o = r
		goto j
	}
	goto e
	goto e
}
func Fn12154(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, d, n, e, o, p, q, r, s, t, u, f, g, h, c int32
	var i, v, w, j, x, k int32
	var y int64
	l = m.G0
	b = l - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n&1 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	y = *(*int64)(unsafe.Add(a, uint32(d)))
	Fn12123(m, b+24, y)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn12122(m, b+24, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn12153(m, l0, -3, b+24, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
d:
	u = *(*int32)(unsafe.Add(a, _consts[28]))
	if u != 0 {
		goto e
	}
	f = 0
f:
	i = f
g:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	w = v | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(w)
	j = i
h:
	Fn11805(m, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = j
i:
	m.G0 = b + 32
	return k
b:
	e = 0
	Fn8929(m, e, 8, 8841789, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		k = -1
		goto i
	}
a:
	return 0
j:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(h) < uint32(l2) {
		goto k
	}
	c = l2
l:
	if c != 0 {
		goto m
	}
n:
	if 0 < c {
		j = c
		goto h
	}
	i = c
	goto g
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if t == 6 {
		goto j
	}
	goto d
e:
	f = -1
	goto f
k:
	c = h
	goto l
m:
	base.MemoryCopy(m, l1, g+16, c)
	goto n
}
func Fn12303(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, n, o, p, d, q, g, h, b, r, s, i, t, f, u, v int32
	var w, x, j, y, z, A, B, C, k, e, l, D int32
	c = 0
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < c {
		goto f
	}
	if l0 == 0 {
		e = c
		goto b
	}
	if l1 == 0 {
		e = c
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn12285(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		e = c
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto g
	}
c:
	e = d
b:
	l = e
h:
	D = m.G0
	m.G0 = D + 32
	return l
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = h
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+16)))
	i = b + 4
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, s, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = *(*int32)(unsafe.Add(a, uint32(b+8)))
	x = *(*int32)(unsafe.Add(a, uint32(b+12)))
	j = 0
	y = Fn12290(m, d, v, w, x, f, j, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if 0 < y {
		goto d
	}
	if l2 == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+4)))
	m.T0[l2].(func(*base.Module, int32, int32))(m, f, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	Fn12287(m, d, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 0
	goto h
d:
	k = b + 20
	if uint32(k) < uint32(h+g*20) {
		b = k
		goto i
	}
	goto c
	goto c
}
func Fn12359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, x, y, z, A, B, C, b, d, k, e, f, g, l, n, o int32
	var h, p, q, r, D, i, j, s, t, u, v, E, w, F int32
	_ = A
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if x&64 != 0 {
		b = c
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 249 < y-z {
		b = c
		goto a
	}
	A = Fn12398(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b = C
a:
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if k != 0 {
		goto d
	}
	q = l1
	r = d
e:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	i = r
	j = 0
	s = D
f:
	if s == 0 {
		goto g
	}
h:
	v = Fn12319(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if l1 == v {
		goto i
	}
	w = v
j:
	return w
b:
	return 0
d:
	e = l1
	f = d
	g = k
k:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != l {
		i = f
		j = g
		s = l
		goto f
	}
	n = 1
	o = e + n
	h = f + n
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if p != 0 {
		e = o
		f = h
		g = p
		goto k
	}
	q = o
	r = h
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + (i - d)
	return 1
g:
	t = j - 9
	if int32(1)<<(uint(t)%32)&8388627 != 0 {
		goto l
	}
	u = 0
m:
	if u != 0 {
		goto c
	}
	if j == 62 {
		goto c
	}
	goto h
l:
	u = base.B2i32(uint32(t) <= 23)
	goto m
i:
	w = 1
	goto j
}
func Fn12374(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, k, l, n, o, e, f, g, b, h, p, q, c, r, s int32
	var t, d, u, v, w, x, y, z, A int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+472))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	l = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if uint32(n) <= uint32(l) {
		goto b
	}
	o = n
c:
	e = k + o
	f = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(e) < uint32(f) {
		goto d
	}
	s = i
	t = e
e:
	d = t - k
	u = 0
	if u < d {
		goto f
	}
	v = u
g:
	w = 0
	if w <= d {
		goto h
	}
	x = w
i:
	y = x
	z = v
	A = int32(uint32(d) >> 31)
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = z
	return A
k:
	y = q
	z = 0
	A = 1
	goto j
b:
	o = l
	goto c
d:
	g = e
	b = i
l:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if b != 0 {
		goto m
	}
	q = 0
	switch h - 34 {
	case 0, 5:
		goto n
	default:
		c = q
	case 28:
		goto k
	}
a:
	r = g + 1
	if uint32(r) < uint32(f) {
		g = r
		b = c
		goto l
	}
	s = c
	t = f
	goto e
m:
	if b != h {
		goto o
	}
	p = 0
p:
	c = p
	goto a
o:
	p = b
	goto p
n:
	c = h
	goto a
f:
	v = d
	goto g
h:
	x = s
	goto i
}
func Fn12495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, e, f, j, k, l, n, d, g, o, p, q, r, s int32
	var t int32
	var c int64
	if l1 != 0 {
		goto d
	}
e:
	return 0
d:
	h = *(*int32)(unsafe.Add(a, _consts[89]))
	b = m.T0[h].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
g:
	goto e
a:
	return 0
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 7
	if l0 == e {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if f == 0 {
		goto b
	}
	j = Fn12225(m, f, l1, -1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = j
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if d == 0 {
		goto c
	}
	if l2 != 0 {
		goto i
	}
j:
	p = *(*int32)(unsafe.Add(a, _consts[90]))
	if p == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, _consts[91]))
	if q == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, _consts[91]))
	m.T0[r].(func(*base.Module, int32))(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return b
b:
	l = Fn12689(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
	goto h
c:
	Fn12477(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto g
i:
	g = Fn12689(m, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	if g == 0 {
		goto c
	}
	goto j
k:
	return b
l:
	return b
}
func Fn12497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, b, u, j, v, w, n, k, o, d, p, e, x, q, r, l int32
	var s, f, g, h, y, z, i int32
	var c int64
	if l2 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[89]))
	b = m.T0[t].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	if b != 0 {
		goto g
	}
	j = 25498400
	if l0 != 0 {
		goto h
	}
	f = j
	g = l2
	h = 0
a:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	m.T0[y].(func(*base.Module, int32))(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	i = h
b:
	return i
f:
	return 0
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if n == 0 {
		goto i
	}
	k = 0
	o = -1
	if l2 == k {
		l = o
		goto d
	}
	d = n
j:
	if d == 0 {
		l = o
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if p != 0 {
		goto k
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if r != 0 {
		d = r
		goto j
	}
	l = 0
d:
	s = l
l:
	if s != 0 {
		i = k
		goto b
	}
	f = j
	g = l2
	h = k
	goto a
m:
	v = *(*int32)(unsafe.Add(a, _consts[90]))
	if v == 0 {
		i = b
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[91]))
	if w == 0 {
		i = b
		goto b
	}
	f = 25697604
	g = b
	h = b
	goto a
c:
	return 0
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	goto m
i:
	f = j
	g = l2
	h = 0
	goto a
k:
	e = p
n:
	if uint32(l2) < uint32(e+20) {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if !(uint32(x) < uint32(l2)) {
		s = 1
		goto l
	}
o:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q != 0 {
		e = q
		goto n
	}
	goto e
	goto e
}
func Fn12498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, h, e, i, j, k, l, n, o, p int32
	var d int64
	c = Fn12496(m, l0, l1, l2, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	return 0
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	if l3 != 0 {
		goto f
	}
g:
	return c
b:
	Fn12477(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto e
h:
	Fn12477(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
f:
	g = *(*int32)(unsafe.Add(a, _consts[89]))
	b = m.T0[g].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23249744
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
	e = Fn12689(m, l3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	if e == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, _consts[90]))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[91]))
	if k == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[91]))
	m.T0[l].(func(*base.Module, int32))(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	goto g
}
func Fn12507(m *base.Module, l0 int32) {
	a := m.M
	var y, o, p, bW, q, r, f, as, at, au, av, aw, ax, z, ay, az int32
	var A, aA, aB, B, aC, aD, aE, aF, C, D, E, F, aG, aH, G, aI int32
	var aJ, aK, b, aL, H, aM, bX, bY, bZ, b0, b1, b2, aN, I, J, aO int32
	var b3, g, b4, b5, b6, b7, s, t, h, aP, aQ, aR, aS, aT, aU, K int32
	var aV, aW, L, aX, aY, N, aZ, a0, a1, a2, O, P, Q, R, a3, a4 int32
	var S, a5, a6, a7, c, a8, T, a9, b8, b9, ca, cb, cc, cd, ba, U int32
	var V, bb, ce, i, cf, cg, ch, ci, u, v, j, bc, bd, be, bf, bg int32
	var bh, W, bi, bj, X, bk, bl, Y, bm, bn, bo, bp, Z, aa, ab, ac int32
	var bq, br, ad, bs, bt, bu, d, bv, ae, bw, cj, ck, cl, cm, cn, co int32
	var bx, af, ag, by, cp, k, cq, cr, cs, ct, w, x, l, bz, bA, bB int32
	var bC, bD, bE, ah, bF, bG, ai, bH, bI, aj, bJ, bK, bL, bM, ak, al int32
	var am, an, bN, bO, ao, bP, bQ, bR, e, bS, ap, bT, cu, cv, cw, cx int32
	var cy, cz, bU, aq, ar, bV, cA, n, cB, cC, cD, cE int32
	_, _, _, _ = b6, ch, cs, cD
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if y == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(y)+48))
	p = *(*int32)(unsafe.Add(a, uint32(y)+44))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	switch bW - 1 {
	case 0, 1, 2:
		goto u
	case 3, 4:
		goto v
	default:
	}
a:
	return
v:
	if p == 0 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(p)+60))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = 0
	if u == j {
		k = j
		goto b
	}
	if v == 0 {
		k = j
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if bc == 0 {
		k = j
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(u)+16))
	be = base.I32_rotl(bd, int32(15))
	bf = bd ^ 15104
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bg != 0 {
		goto w
	}
	Y = bf
	bm = be
x:
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	bo = Y * 81
	bp = 7
	Z = 5
	aa = base.I32_rotl(bo+base.I32_rotl(bm+Y*9, bp)*Z, bp) * Z
	ab = aa ^ bo + base.I32_rotl(aa, int32(14))
	ac = ab ^ aa + base.I32_rotl(ab, int32(26))
	bq = ac ^ ab + base.I32_rotl(ac, Z)
	br = bq ^ ac + base.I32_rotl(bq, int32(24))
	ad = bc - 1
	bs = br & ad
	bt = bn + bs*20
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if bu == 0 {
		k = j
		goto b
	}
	d = bt
	bv = bu
	ae = 0
y:
	if bv != br|-2147483648 {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if cj == 0 {
		goto h
	}
	if v != bw {
		goto h
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ck != 0 {
		goto h
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cl == 0 {
		goto p
	}
h:
	cm = Fn28015(m, bw, v)
	a = m.M
	if cm != 0 {
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cn != 0 {
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if co == 0 {
		goto p
	}
g:
	bx = ae + (bs + 1)
	if bx&ad != 0 {
		goto z
	}
	af = bn
A:
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag == 0 {
		k = j
		goto b
	}
	by = ae + 1
	if uint32(by) <= uint32((bx-ag)&ad) {
		d = af
		bv = ag
		ae = by
		goto y
	}
	k = j
b:
	if k != l0 {
		goto o
	}
	cq = *(*int32)(unsafe.Add(a, uint32(p)+60))
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cs = Fn12305(m, cq, cr, 0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto f
	}
o:
	if o == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)+60))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = 0
	if w == l {
		n = l
		goto c
	}
	if x == 0 {
		n = l
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if bz == 0 {
		n = l
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bB = base.I32_rotl(bA, int32(15))
	bC = bA ^ 15104
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bD != 0 {
		goto B
	}
	aj = bC
	bJ = bB
C:
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	bL = aj * 81
	bM = 7
	ak = 5
	al = base.I32_rotl(bL+base.I32_rotl(bJ+aj*9, bM)*ak, bM) * ak
	am = al ^ bL + base.I32_rotl(al, int32(14))
	an = am ^ al + base.I32_rotl(am, int32(26))
	bN = an ^ am + base.I32_rotl(an, ak)
	bO = bN ^ an + base.I32_rotl(bN, int32(24))
	ao = bz - 1
	bP = bO & ao
	bQ = bK + bP*20
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if bR == 0 {
		n = l
		goto c
	}
	e = bQ
	bS = bR
	ap = 0
D:
	if bS != bO|-2147483648 {
		goto i
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if cu == 0 {
		goto j
	}
	if x != bT {
		goto j
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cv != 0 {
		goto j
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cw == 0 {
		goto q
	}
j:
	cx = Fn28015(m, bT, x)
	a = m.M
	if cx != 0 {
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cy != 0 {
		goto i
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cz == 0 {
		goto q
	}
i:
	bU = ap + (bP + 1)
	if bU&ao != 0 {
		goto E
	}
	aq = bK
F:
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar == 0 {
		n = l
		goto c
	}
	bV = ap + 1
	if uint32(bV) <= uint32((bU-ar)&ao) {
		e = aq
		bS = ar
		ap = bV
		goto D
	}
	n = l
c:
	if n != l0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(o)+60))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cD = Fn12305(m, cB, cC, 0)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto f
	}
	goto a
u:
	if p == 0 {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+48))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = 0
	if q == f {
		g = f
		goto d
	}
	if r == 0 {
		g = f
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if as == 0 {
		g = f
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)+16))
	au = base.I32_rotl(at, int32(15))
	av = at ^ 15104
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aw != 0 {
		goto G
	}
	B = av
	aC = au
H:
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	aE = B * 81
	aF = 7
	C = 5
	D = base.I32_rotl(aE+base.I32_rotl(aC+B*9, aF)*C, aF) * C
	E = D ^ aE + base.I32_rotl(D, int32(14))
	F = E ^ D + base.I32_rotl(E, int32(26))
	aG = F ^ E + base.I32_rotl(F, C)
	aH = aG ^ F + base.I32_rotl(aG, int32(24))
	G = as - 1
	aI = aH & G
	aJ = aD + aI*20
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK == 0 {
		g = f
		goto d
	}
	b = aJ
	aL = aK
	H = 0
I:
	if aL != aH|-2147483648 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if bX == 0 {
		goto l
	}
	if r != aM {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bY != 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bZ == 0 {
		goto s
	}
l:
	b0 = Fn28015(m, aM, r)
	a = m.M
	if b0 != 0 {
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if b1 != 0 {
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if b2 == 0 {
		goto s
	}
k:
	aN = H + (aI + 1)
	if aN&G != 0 {
		goto J
	}
	I = aD
K:
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == 0 {
		g = f
		goto d
	}
	aO = H + 1
	if uint32(aO) <= uint32((aN-J)&G) {
		b = I
		aL = J
		H = aO
		goto I
	}
	g = f
d:
	if g != l0 {
		goto r
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+48))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b6 = Fn12305(m, b4, b5, 0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto f
	}
r:
	if o == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(o)+48))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = 0
	if s == h {
		i = h
		goto e
	}
	if t == 0 {
		i = h
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aP == 0 {
		i = h
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aR = base.I32_rotl(aQ, int32(15))
	aS = aQ ^ 15104
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aT != 0 {
		goto L
	}
	N = aS
	aZ = aR
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	a1 = N * 81
	a2 = 7
	O = 5
	P = base.I32_rotl(a1+base.I32_rotl(aZ+N*9, a2)*O, a2) * O
	Q = P ^ a1 + base.I32_rotl(P, int32(14))
	R = Q ^ P + base.I32_rotl(Q, int32(26))
	a3 = R ^ Q + base.I32_rotl(R, O)
	a4 = a3 ^ R + base.I32_rotl(a3, int32(24))
	S = aP - 1
	a5 = a4 & S
	a6 = a0 + a5*20
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if a7 == 0 {
		i = h
		goto e
	}
	c = a6
	a8 = a7
	T = 0
N:
	if a8 != a4|-2147483648 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if b8 == 0 {
		goto n
	}
	if t != a9 {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b9 != 0 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ca == 0 {
		goto t
	}
n:
	cb = Fn28015(m, a9, t)
	a = m.M
	if cb != 0 {
		goto m
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cc != 0 {
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cd == 0 {
		goto t
	}
m:
	ba = T + (a5 + 1)
	if ba&S != 0 {
		goto O
	}
	U = a0
P:
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V == 0 {
		i = h
		goto e
	}
	bb = T + 1
	if uint32(bb) <= uint32((ba-V)&S) {
		c = U
		a8 = V
		T = bb
		goto N
	}
	i = h
e:
	if i != l0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(o)+48))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ch = Fn12305(m, cf, cg, 0)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto f
	}
	return
G:
	ax = aw
	z = r + 1
	ay = av
	az = au
Q:
	A = (ay + ax&255) * 9
	aA = base.I32_rotl(A+az, int32(7)) * 5
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aB != 0 {
		ax = aB
		z = z + 1
		ay = A
		az = aA
		goto Q
	}
	B = A
	aC = aA
	goto H
R:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = b3
	goto d
s:
	goto R
J:
	I = b + 20
	goto K
f:
	return
L:
	aU = aT
	K = t + 1
	aV = aS
	aW = aR
S:
	L = (aV + aU&255) * 9
	aX = base.I32_rotl(L+aW, int32(7)) * 5
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aY != 0 {
		aU = aY
		K = K + 1
		aV = L
		aW = aX
		goto S
	}
	N = L
	aZ = aX
	goto M
T:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = ce
	goto e
t:
	goto T
O:
	U = c + 20
	goto P
w:
	bh = bg
	W = v + 1
	bi = bf
	bj = be
U:
	X = (bi + bh&255) * 9
	bk = base.I32_rotl(X+bj, int32(7)) * 5
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bl != 0 {
		bh = bl
		W = W + 1
		bi = X
		bj = bk
		goto U
	}
	Y = X
	bm = bk
	goto x
V:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = cp
	goto b
p:
	goto V
z:
	af = d + 20
	goto A
B:
	bE = bD
	ah = x + 1
	bF = bC
	bG = bB
W:
	ai = (bF + bE&255) * 9
	bH = base.I32_rotl(ai+bG, int32(7)) * 5
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bI != 0 {
		bE = bI
		ah = ah + 1
		bF = ai
		bG = bH
		goto W
	}
	aj = ai
	bJ = bH
	goto C
X:
	cA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = cA
	goto c
q:
	goto X
E:
	aq = e + 20
	goto F
}
func Fn12554(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, j, b, p, e, f, g, k, q, l, d, n, c, r, s, t int32
	var u, v, w, x, h, i, y int32
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o != 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
		goto a
	}
	b = j
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p == 0 {
		goto e
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if n != 0 {
		b = n
		goto d
	}
a:
	return
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto h
	}
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i != 0 {
		goto j
	}
k:
	if h != 0 {
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn12481(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto n
	}
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == l1 {
		goto o
	}
	if e == 0 {
		goto p
	}
	if l1 == 0 {
		goto q
	}
	f = e
	g = l1
r:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if k != q {
		goto s
	}
	l = 1
	if k != 0 {
		f = f + l
		g = g + l
		goto r
	}
	d = 1
b:
	if d != 0 {
		goto g
	}
	goto f
o:
	d = 1
	goto b
p:
	d = 0
	goto b
q:
	d = 0
	goto b
s:
	d = 0
	goto b
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r == 2 {
		goto t
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b == u {
		goto u
	}
v:
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if w != b {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto i
t:
	s = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if s != b {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = t
	goto c
u:
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	goto v
j:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = h
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = i
	goto m
n:
	return
}
func Fn12555(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, l, d, n, g, e, h, i, o, j, p, f, q, r, s, t int32
	var u, k, v, w, x, y, c int32
	b = 0
	l = m.G0
	d = l - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if l0 == b {
		c = b
		goto a
	}
	if l1 == 0 {
		c = b
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n != 1 {
		c = b
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if g == 58 {
		goto c
	}
	e = 1
	h = g
d:
	i = h & 255
	if i == 0 {
		goto c
	}
	if i != 58 {
		goto e
	}
	j = l1 + e
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if p == 0 {
		goto c
	}
	f = Fn12688(m, l1, e-1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if f == 0 {
		c = b
		goto a
	}
	r = Fn12520(m, l0, f, d+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[t].(func(*base.Module, int32))(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if r < 0 {
		c = b
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k == 0 {
		goto c
	}
	v = Fn12534(m, l0, k, j, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = v
a:
	m.G0 = d + 16
	return c
c:
	x = Fn12534(m, l0, 0, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	c = x
	goto a
e:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1+e))))
	e = e + 1
	h = o
	goto d
b:
	return 0
}
func Fn12600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var h, b, i, d, j, k, l, f, c, n, o, p, q, r, s, t int32
	var u, g, v, w, x, e int32
	h = m.G0
	b = h - 16
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if i&2 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l9
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn12394(m, d, l1, 23, l2, l3, l4, l5, l6, l7, l8, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if l == 2 {
		goto f
	}
	f = 0
g:
	e = f
d:
	m.G0 = b + 16
	return e
a:
	e = -1
	goto d
c:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = Fn12272(m, c, n, o, c, l1, 23, l2, l3, c, c, l4, l5, l5, l7, c, l8, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if 0 <= q {
		e = c
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if s&2 != 0 {
		goto h
	}
	g = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, g, v, w, 23, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l9
	goto c
b:
	return 0
f:
	f = -1
	goto g
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12391(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn12828(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, h, d, p, q, r, i, s, j, t, e, u, k, l, v int32
	var n, w, o, x, f, y, b int32
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if g == 0 {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if h != 0 {
		goto d
	}
	d = g
e:
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch p - 1 {
	case 0, 1:
		goto f
	default:
		b = c
	case 17:
		goto g
	}
a:
	return b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	b = 0
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if k == 0 {
		b = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l == 0 {
		b = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	n = Fn12225(m, v, l, -1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if n != 0 {
		b = n
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o != 0 {
		goto h
	}
	f = 0
	Fn12269(m, f, f, f, 1, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto c
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q == 0 {
		b = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	i = Fn12225(m, r, 8527647, -1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if i != 0 {
		b = i
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto i
	}
	e = 0
	Fn12269(m, e, e, e, 1, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto c
d:
	d = h
	goto e
b:
	return 0
i:
	Fn12391(m, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto c
h:
	Fn12391(m, o)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn12902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, d, u, v, w, x, y, z, h, A, B, i, C, D, j, E int32
	var F, G, H, k, l, n, o, I, J, p, K, L, N, c, O, q int32
	var P, T, U, V, W, X, Y, Q, r, s, R, Z, e, aa, b, ab int32
	var g, ac, ad, ae, af, ag, ah, S, ai, aj, ak, al int32
	var t int64
	if l3 == 0 {
		goto a
	}
	if l2 == 0 {
		goto a
	}
	if l0 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[93]))
	if f == 0 {
		goto a
	}
	d = 0
	if f == d {
		e = d
		goto b
	}
	if l0 == 0 {
		e = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if u == 0 {
		e = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+16))
	w = base.I32_rotl(v, int32(15))
	x = v ^ 15104
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if y != 0 {
		goto h
	}
	j = x
	E = w
i:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = j * 81
	H = 7
	k = 5
	l = base.I32_rotl(G+base.I32_rotl(E+j*9, H)*k, H) * k
	n = l ^ G + base.I32_rotl(l, int32(14))
	o = n ^ l + base.I32_rotl(n, int32(26))
	I = o ^ n + base.I32_rotl(o, k)
	J = I ^ o + base.I32_rotl(I, int32(24))
	p = u - 1
	K = J & p
	L = F + K*20
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		e = d
		goto b
	}
	c = L
	O = N
	q = 0
j:
	if O != J|-2147483648 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if T == 0 {
		goto e
	}
	if l0 != P {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if U != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if V == 0 {
		goto f
	}
e:
	W = Fn28015(m, P, l0)
	a = m.M
	if W != 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if X != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Y == 0 {
		goto f
	}
d:
	Q = q + (K + 1)
	if Q&p != 0 {
		goto k
	}
	r = F
l:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == 0 {
		e = d
		goto b
	}
	R = q + 1
	if uint32(R) <= uint32((Q-s)&p) {
		c = r
		O = s
		q = R
		goto j
	}
	e = d
b:
	if e != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[89]))
	b = m.T0[aa].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	if b == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	ad = Fn12689(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	af = *(*int32)(unsafe.Add(a, _consts[93]))
	ag = Fn12294(m, af, l0, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	if 0 <= ag {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if S != 0 {
		goto n
	}
g:
	ak = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[ak].(func(*base.Module, int32))(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
a:
	return
h:
	z = y
	h = l0 + 1
	A = x
	B = w
o:
	i = (A + z&255) * 9
	C = base.I32_rotl(i+B, int32(7)) * 5
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if D != 0 {
		z = D
		h = h + 1
		A = i
		B = C
		goto o
	}
	j = i
	E = C
	goto i
p:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = Z
	goto b
f:
	goto p
k:
	r = c + 20
	goto l
c:
	return
m:
	g = 0
	Fn12269(m, g, g, g, 19, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	return
n:
	ai = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[ai].(func(*base.Module, int32))(m, S)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	goto g
	goto g
}
func Fn12912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, s, b, h, t, i, u, v, e, f, j, w, x, k, l, d int32
	var y, z, g, n, A, o, B, C, p, q, r, D int32
	c = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	if l0 != 0 {
		goto b
	}
	e = c
	f = c
	j = 0
c:
	if e|f == 0 {
		goto d
	}
	k = e
	l = j
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	d = 0
	y = Fn12280(m, f, k, l, d, l1, 18, l2, 2, d, l4, l5, d, d, l3, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 0 {
		goto f
	}
g:
	m.G0 = b + 16
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto h
	}
	i = c
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = u + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = i
	f = h
	j = v
	goto c
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = t
	goto i
d:
	w = *(*int32)(unsafe.Add(a, _consts[94]))
	x = *(*int32)(unsafe.Add(a, _consts[95]))
	k = x
	l = w
	goto e
a:
	return
f:
	g = 0
	if l0 != 0 {
		goto j
	}
	p = g
	q = g
	r = c
k:
	Fn12269(m, r, q, p, 18, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto g
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		goto l
	}
	o = g
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = B + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = C
	q = o
	r = n
	goto k
l:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = A
	goto m
}
func Fn12921(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, i, b, j, f, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, d, g, e, y int32
	c = l2
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto e
	}
	if l1 == 0 {
		goto f
	}
	b = l1
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	switch j - 4 {
	case 0:
		goto h
	default:
	case 7, 9:
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = Fn12921(m, l0, v, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
b:
	if d == 0 {
		goto j
	}
c:
	e = d
d:
	y = m.G0
	m.G0 = y + 32
	return e
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = 0
	goto d
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = Fn12921(m, l0, s, c+1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
	goto b
i:
	f = int32(*(*int16)(unsafe.Add(a, uint32(b)+48)))
	if f == -1 {
		goto k
	}
	if c != f {
		d = 0
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12912(m, l0, p, 1099, 9309263, q, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = -1
	goto d
k:
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(c)
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = Fn12921(m, l0, k, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = 65534
		*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(o)
		d = l
		goto b
	}
a:
	return 0
j:
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if g != 0 {
		b = g
		goto g
	}
	goto c
	goto c
}
func Fn12936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, s, b, h, t, i, u, v, e, f, j, w, x, k, l, d int32
	var y, z, g, n, A, o, B, C, p, q, r, D int32
	c = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	if l0 != 0 {
		goto b
	}
	e = c
	f = c
	j = 0
c:
	if e|f == 0 {
		goto d
	}
	k = e
	l = j
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	d = 0
	y = Fn12280(m, f, k, l, d, l1, 19, l2, 2, d, l4, l5, d, d, l3, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 0 {
		goto f
	}
g:
	m.G0 = b + 16
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto h
	}
	i = c
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = i
	f = h
	j = v
	goto c
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = t
	goto i
d:
	w = *(*int32)(unsafe.Add(a, _consts[94]))
	x = *(*int32)(unsafe.Add(a, _consts[95]))
	k = x
	l = w
	goto e
a:
	return
f:
	g = 0
	if l0 != 0 {
		goto j
	}
	p = g
	q = g
	r = c
k:
	Fn12269(m, r, q, p, 19, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto g
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		goto l
	}
	o = g
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = C
	q = o
	r = n
	goto k
l:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = A
	goto m
}
func Fn12940(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, p, h, q, r, s, t, b, i, j, u, d, e, v, k int32
	var l, w, n, x, y, z, A, o, f int32
	if l1 != 0 {
		goto c
	}
d:
	return
c:
	if l0 != 0 {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if h != 0 {
		goto g
	}
h:
	s = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[s].(func(*base.Module, int32))(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if u <= j {
		goto i
	}
	o = i
	f = j
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(o+f<<2))) = l1
	goto d
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if g != 0 {
		b = g
		goto b
	}
	c = Fn12947(m, l0, 40)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	if c != 0 {
		b = c
		goto b
	}
	goto f
a:
	return
g:
	q = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[q].(func(*base.Module, int32))(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto h
i:
	d = 4
	e = Fn12687(m, i, d, b+d, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
		A = *(*int32)(unsafe.Add(a, uint32(b)))
		o = e
		f = A
		goto j
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l == k {
		goto k
	}
	n = k
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = x + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, l, n, y, 19, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = w
	goto l
}
func Fn13047(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, G, H, x, I, r, f, b, y, n, J, K, g, s, l, t int32
	var L, N, z, O, u, h, c, A, o, P, Q, i, v, B, C, D int32
	var R, S, T, d, j, E, p, U, V, W, X, e, k, F, w, Y int32
	q = 0
	G = m.G0
	m.G0 = G - 32
	H = m.G0
	if H < q {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < x {
		goto g
	}
h:
	w = 0
c:
	Y = m.G0
	m.G0 = Y + 32
	return w
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = q
	f = x
	b = I
	y = q
i:
	n = *(*int32)(unsafe.Add(a, uint32(r+b)))
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if J != 2000 {
		e = f
		k = b
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if K != 16 {
		e = f
		k = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if g == 0 {
		e = f
		k = b
		goto a
	}
	if l0 == g {
		w = n
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if s&4 != 0 {
		e = f
		k = b
		goto a
	}
	if s&16 == 0 {
		e = f
		k = b
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if l == 0 {
		e = f
		k = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = s | 4
	t = 0
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < t {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if 0 < z {
		goto k
	}
d:
	p = 0
e:
	U = m.G0
	m.G0 = U + 32
	V = *(*int32)(unsafe.Add(a, uint32(g)+36))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = V ^ 4
	if p != 0 {
		w = p
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = W
	k = X
a:
	F = y + 1
	if F < e {
		r = r + 4
		f = e
		b = k
		y = F
		goto i
	}
	goto h
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	u = t
	h = z
	c = O
	A = t
l:
	o = *(*int32)(unsafe.Add(a, uint32(u+c)))
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if P != 2000 {
		d = h
		j = c
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if Q != 16 {
		d = h
		j = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if i == 0 {
		d = h
		j = c
		goto b
	}
	if l0 == i {
		p = o
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if v&4 != 0 {
		d = h
		j = c
		goto b
	}
	if v&16 == 0 {
		d = h
		j = c
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if B == 0 {
		d = h
		j = c
		goto b
	}
	C = 4
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = v | C
	D = Fn13047(m, l0, B)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(i)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = R ^ C
	if D != 0 {
		p = D
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	d = S
	j = T
b:
	E = A + 1
	if E < d {
		u = u + 4
		h = d
		c = j
		A = E
		goto l
	}
	goto d
	goto d
}
func Fn13216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, k, l, f, n, o, p, q, g, r, h, i, s, c, t int32
	var u, d, e int32
	j = m.G0
	b = j - 16
	m.G0 = b
	if l2 == 2 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = q + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if g != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[95]))
	h = r
	i = 25697592
e:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	c = 0
	t = Fn12280(m, g, h, s, l0, l1, 11, l2, 2, c, l4, c, c, c, l3, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto f
	}
	if t < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l2
	d = 1
	if uint32(l2-d) < 2 {
		e = d
		goto b
	}
	if uint32(l2-115) < 2 {
		e = d
		goto b
	}
	e = base.B2i32(uint32(l2-1500) < 100)
b:
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 1
a:
	m.G0 = b + 16
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = k + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	f = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn12269(m, l, f, n, 11, f)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto a
	}
f:
	return
d:
	h = 0
	i = l0 + 80
	goto e
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	goto a
}
func Fn13290(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, e, h, i, j, b, k, l, n, f, o, p, q int32
	var c int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)+200))
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = 4
		h = *(*int32)(unsafe.Add(a, uint32(e)+24))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
		*(*int32)(unsafe.Add(a, uint32(e)+24)) = l1
		i = *(*int32)(unsafe.Add(a, uint32(d)+16))
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = i - 1
		return e
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[89]))
	b = m.T0[j].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[l].(func(*base.Module, int32))(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != 0 {
		goto e
	}
c:
	return 0
a:
	return 0
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	return b
e:
	o = *(*int32)(unsafe.Add(a, uint32(f)+132))
	p = *(*int32)(unsafe.Add(a, uint32(f)+128))
	Fn12269(m, o, 0, p, 12, f+136)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13294(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, e, c, i, h, j, k, b, l, f, n, o, p int32
	var d int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+200))
	if e == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 2
		i = *(*int32)(unsafe.Add(a, uint32(c)+24))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
		h = 0
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.B2i32(l1 != h)
		j = *(*int32)(unsafe.Add(a, uint32(e)+16))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = j - 1
		return c
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[89]))
	b = m.T0[k].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if b != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != 0 {
		goto e
	}
c:
	return 0
b:
	return 0
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = base.B2i32(l1 != 0)
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	return b
e:
	n = *(*int32)(unsafe.Add(a, uint32(f)+132))
	o = *(*int32)(unsafe.Add(a, uint32(f)+128))
	Fn12269(m, n, 0, o, 12, f+136)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn13354(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, i, j, b, k, l, e, g, f, c int32
	var h int64
	d = -2
	if l0 == 0 {
		c = d
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		if i == 0 {
			c = d
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
			if j == 0 {
				c = d
			} else {
				b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				if b == 0 {
					c = d
				} else {
					k = *(*int32)(unsafe.Add(a, uint32(b)))
					if k != l0 {
						c = d
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(b)+4))
						if 31 < uint32(l-16180) {
							c = d
						} else {
							e = 0
							*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
							h = 0
							*(*int64)(unsafe.Add(a, uint32(b)+44)) = h
							*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
							*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e
							*(*int64)(unsafe.Add(a, uint32(l0)+20)) = h
							*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
							g = *(*int32)(unsafe.Add(a, uint32(b)+12))
							if g != 0 {
								*(*int32)(unsafe.Add(a, uint32(l0)+48)) = g & 1
							} else {
							}
							*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
							*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
							*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32768
							*(*int64)(unsafe.Add(a, uint32(b)+16)) = -4294967296
							*(*int64)(unsafe.Add(a, uint32(b)+4)) = 16180
							*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = -4294967295
							f = b + 1332
							*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
							*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
							*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
							c = e
						}
					}
				}
			}
		}
	}
	return c
}
func Fn13356(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, n, e, f, g, h, o, p, b, q, i, j, r, s, t int32
	var u, c, d, v int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if n != 49 {
		c = -6
		goto b
	}
	if l0 == 0 {
		goto e
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f == e {
		goto f
	}
	h = f
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if o == 0 {
		goto h
	}
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, p, 1, 7120)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto j
	}
	i = 0
	base.MemoryFill(m, b+8, i, int32(7112))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16180
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	j = Fn13355(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if j == 0 {
		c = i
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.T0[t].(func(*base.Module, int32, int32))(m, s, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	c = j
b:
	d = c
c:
	v = m.G0
	m.G0 = v + 32
	return d
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = -2
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	g = 8990
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	h = g
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 8991
	goto i
a:
	return 0
j:
	d = -4
	goto c
}
func Fn13375(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, e, g, h, c, i, j, d, k, l, n, o int32
	_ = n
	f = m.G0
	b = f - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if e != 0 {
		goto c
	}
d:
	switch l1 + 5 {
	case 0, 5:
		goto b
	default:
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = l1
	if l1 == -4 {
		goto a
	}
	if l2 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = Fn28022(m, c)
	a = m.M
	j = Fn28022(m, l2)
	a = m.M
	d = Fn28044(m, i+j+3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d
	if d == 0 {
		goto e
	}
	k = Fn28022(m, c)
	a = m.M
	l = Fn28022(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9299296
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	n = Fn27984(m, d, k+l+3, 8559066, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
a:
	m.G0 = b + 16
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if g != -4 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	goto d
g:
	Fn28045(m, e)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = -4
	goto a
f:
	return
}
func Fn13446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, j, f, k, l, g, n, o, p, c, q, r, d, s, t, h int32
	var u, v, w, i, x, y, z, A, B, C, D, E, e int32
	b = 0
	if l0 == b {
		e = b
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		e = b
		goto c
	}
	f = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = f
	k = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if k == f {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 0 {
		goto a
	}
	g = l0 + 2708
	n = Fn13768(m, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if p != 0 {
		goto a
	}
	c = 0
	if l0 == c {
		d = c
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q != 0 {
		d = c
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	d = r
d:
	if d != 0 {
		goto a
	}
	Fn13996(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = t + h
	u = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = u + h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v)+72))
	i = m.T0[w].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 23, 0, l1, l2, l3, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if i != -1 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if y != 2 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = z + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(A)+72))
	C = m.T0[B].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 23, 0, l1, l2, l3, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = E + -1
	return C
c:
	return e
b:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = 0
	e = i
	goto c
}
func Fn13738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, u, v, w, e, f, h, k, x, y, z, i, A, B, C, D int32
	var l, E, n, c, g, F, G, H, b, o, I, J, K, j, L, N int32
	var O, P, p, q, r, Q, s, t int32
	if l2 != 0 {
		goto d
	}
	d = 0
	if l1 == d {
		e = d
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u <= d {
		e = d
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v+0)))
	e = w
c:
	if e == 0 {
		goto e
	}
	f = e
	h = 1
f:
	k = Fn16901(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if k != 0 {
		goto g
	}
	i = -1
h:
	if l0 != 0 {
		goto i
	}
	C = Fn13490(m, 0, 393232, i, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = C
j:
	if l == 0 {
		goto k
	}
	if l1 == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = E
m:
	if n <= h {
		goto n
	}
	c = h
o:
	g = 0
	if l1 == g {
		b = g
		goto b
	}
	if c < 0 {
		b = g
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if F <= c {
		b = g
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G+c<<2)))
	b = H
b:
	o = Fn16901(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if o != 0 {
		goto p
	}
	j = -1
q:
	if l0 != 0 {
		goto r
	}
	O = Fn13490(m, 0, 393233, j, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = O
s:
	if p != 0 {
		goto t
	}
	t = 397
u:
	return t
e:
	return 786691
d:
	f = l2
	h = 0
	goto f
a:
	return 0
g:
	y = Fn15653(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = y
	goto h
i:
	A = Fn13489(m, l0, 393232, i, 0, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = A
	goto j
k:
	return 399
l:
	n = -1
	goto m
n:
	return 1
p:
	J = Fn15653(m, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = J
	goto q
r:
	L = Fn13489(m, l0, 393233, j, 0, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	p = L
	goto s
t:
	q = 1
	r = c + q
	if l1 == 0 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = Q
w:
	if s <= r {
		t = q
		goto u
	}
	c = r
	goto o
v:
	s = -1
	goto w
}
func Fn13763(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, o, c, f, p, q, r, g, h, s, i, t, u, v, w int32
	var j, x, y, z, A, k, l, B, C, D, E, F, G int32
	var b, n int64
	_, _, _ = v, z, D
	d = 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if uint32(e) < uint32(o) {
		goto c
	}
	i = d
d:
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = b
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = Fn14297(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != 0 {
		goto e
	}
f:
	k = l0 + 12
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto g
	}
h:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(k))) = n
	F = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if F != 0 {
		goto i
	}
b:
	return i
c:
	c = e
	f = d
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = c + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = Fn13764(m, p, l0+96+c*40, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = q & f
	h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if uint32(h) < uint32(s) {
		c = h
		f = g
		goto j
	}
	i = g
	goto d
a:
	return 0
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l)+4))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto h
i:
	Fn13758(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13784(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, i, r, s, t, u, v, c, g, d, w, e, j, x, h int32
	var y, z, A, B, C, D, E, F, G, k, l, f, H, n, I, J int32
	var o, K, L, p int32
	q = m.G0
	b = q - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+1008))
	if i == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+992))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+1004))
	u = Fn14311(m, r, s+t, i, b+12)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1008)) = 0
	c = u
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if g != 0 {
		goto d
	}
	o = c
e:
	K = Fn13812(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.G0 = b + 16
	p = 0
	return base.B2i32(K != p) & base.B2i32(o != p)
b:
	c = 1
	goto c
a:
	return 0
d:
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d != 0 {
		goto f
	}
g:
	if d != 0 {
		goto h
	}
	n = c
i:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	Fn13416(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = n
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	goto g
h:
	e = d
	j = c
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = Fn14311(m, x, y, z, b+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn15908(m, C, 8983902, 563)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn15908(m, E, 8983902, 564)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn13414(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = j & A
	l = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	if f != 0 {
		goto k
	}
l:
	if f != 0 {
		e = f
		j = k
		goto j
	}
	n = k
	goto i
k:
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	goto l
}
func Fn13821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, s, b, t, u, v, w, x, y, z, A, B, C, D, E, F int32
	var j, d, k, G, H, e, I, J, K, f, l, n, o, g, L, N int32
	var O, P, h, p, q, r, i int32
	c = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	if l1 == c {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+2584))
	if t != 0 {
		goto b
	}
	u = Fn15934(m, l2, l1, b+8)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto f
	}
g:
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8980751, 1604, 8472296)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 786691)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = c
c:
	m.G0 = b + 16
	return i
b:
	E = Fn15935(m, l2, 80-l1, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto h
	}
i:
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8980751, 1621, 8472296)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 786691)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		i = c
		goto c
	}
a:
	return 0
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	z = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l3, w, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto b
	}
	goto g
j:
	f = 0
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if l == f {
		goto k
	}
	g = l
l:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if L&1 != 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = g + P
d:
	p = h
n:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = q
	r = p - q
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = r
	i = 1
	goto c
h:
	j = b + 12
	d = 0
	if j == d {
		e = d
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if k == 0 {
		e = d
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	H = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = G - H
	e = 1
e:
	if e != 0 {
		goto j
	}
	goto i
k:
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n == 0 {
		h = f
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if o == 0 {
		h = f
		goto d
	}
	g = o
	goto l
m:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	p = g + N - O
	goto n
}
func Fn13882(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, c, j, k, l, n, e, o, p, q, r, s, t, f, u int32
	var v, w, x, g, y, z, b, d, A int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto f
	}
	c = 1
	if l2 == 0 {
		b = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if j == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[98])))
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if q == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if r != 9 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+2236))
	if s == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if t != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99])))
	if f == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100])))
	w = m.T0[f].(func(*base.Module, int32, int32) int32)(m, u, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if w != 0 {
		goto d
	}
b:
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+2232)) = g
	d = g
e:
	A = m.G0
	m.G0 = A + 32
	return d
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d = b
	goto e
g:
	if l1 != 1024 {
		b = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+2236))
	if k != 0 {
		b = c
		goto a
	}
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	Fn15027(m, 8978550, 1986, 8996661)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	e = 0
	Fn13998(m, l0, 47, 233, e, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		d = 0
		goto e
	}
c:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+2232)) = 2
	y = Fn13750(m, l0, 97)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y != 0 {
		b = c
		goto a
	}
	b = 0
	goto a
}
func Fn13927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, k, l, f, g, n, o, h, p, q, r, i, s, j, t int32
	var u, v, w, c, x, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 2 <= uint32(e) {
		goto c
	}
d:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2125, 8526649)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	Fn13998(m, l0, 50, 159, h, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
e:
	if l<<8|k != 772 {
		goto f
	}
	j = 1
	if l2 == 2048 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 772
	t = Fn13775(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		d = j
		goto b
	}
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2146, 8526649)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = 0
	Fn13998(m, l0, 80, 786691, c, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = c
b:
	return d
c:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	f = 2
	g = e - f
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + f
	if g == 0 {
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
	Fn15027(m, 8976935, 2135, 8526649)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	Fn13998(m, l0, 47, 116, i, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
}
func Fn13944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, k, b, l, c, d, v, w, n, x, y, z, A, o, B, e int32
	var f, g, p, q, r, h, s, i, C, D, t, E, u int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 0 {
		goto c
	}
d:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8979220, 60, 8791823)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = 0
	Fn13998(m, l0, 50, 336, n, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c - b
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + d
	y = *(*int32)(unsafe.Add(a, uint32(l0)+828))
	if b != y {
		goto f
	}
	e = 0
	if b == e {
		i = e
		goto b
	}
	f = d
	g = l0 + 764
	p = b
g:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if q == r {
		goto h
	}
	i = q - r
b:
	if i != 0 {
		goto i
	}
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+900)) = u
	return u
c:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	l = 1
	c = j - l
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c
	d = k + l
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if uint32(b) <= uint32(c) {
		goto e
	}
	goto d
a:
	return 0
f:
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8979220, 66, 8791823)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 0
	Fn13998(m, l0, 40, 337, o, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
h:
	h = 1
	s = p - h
	if s != 0 {
		f = f + h
		g = g + h
		p = s
		goto g
	}
	i = e
	goto b
i:
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8979220, 80, 8791823)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = 0
	Fn13998(m, l0, 40, 337, t, t)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return 0
}
func Fn13948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, k, l, h, n, o, p, q, i, r, s, t int32
	var c, u, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if d-1 != b {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	f = 1
	g = e + f
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + b
	if b != 0 {
		goto c
	}
b:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8979220, 255, 8509311)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 0
	Fn13998(m, l0, 50, 110, h, h)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if o == 0 {
		goto d
	}
	j = f
e:
	return j
a:
	return 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+2152))
	Fn15908(m, p, 8745505, 487)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+2148)) = 0
	i = Fn15922(m, g, b, 8745505, 496)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2152)) = i
	if i != 0 {
		goto f
	}
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8979220, 263, 8509311)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = 0
	Fn13998(m, l0, 80, 786691, c, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = c
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+2148)) = b
	return 1
}
func Fn14019(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, j, k, c, d, e, l, n, f, g, b int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	switch h - 2 {
	case 0:
		goto b
	case 1:
		goto c
	case 2, 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 6:
		goto g
	default:
		b = 0
	case 8:
		goto h
	case 9:
		goto i
	case 10:
		goto j
	case 40:
		goto k
	case 41:
		goto l
	case 47:
		goto m
	}
a:
	return b
m:
	b = 1
	goto a
k:
	return 20000
j:
	return 64
h:
	d = 65541
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(e)+116))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+40)))
	if n&8 != 0 {
		b = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f < 772 {
		b = d
		goto a
	}
	if f == 65536 {
		goto n
	}
	g = 131338
o:
	return g
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if k == 256 {
		goto p
	}
	c = 1
q:
	return c
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+2028))
	return j
f:
	return 102400
e:
	return 16384
l:
	return 65539
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+2028))
	return i
b:
	return 258
c:
	return 65607
p:
	c = 3
	goto q
n:
	g = 65541
	goto o
}
func Fn14159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, n, o, p, e, q, b, f, r, g, h, s, t, u, i int32
	var j, v, w, k, x, y, z, l int32
	if l2 != 0 {
		goto f
	}
g:
	d = Fn14150(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d != 0 {
		b = d
		goto b
	}
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8983307, 24, 8725022)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 13, 524301, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
b:
	f = 0
	Fn14152(m, b, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = b + 8
	h = Fn14188(m, l0, g, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h <= 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if t == 0 {
		goto i
	}
	if l2 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if u != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
c:
	l = b
j:
	return l
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c != 0 {
		b = c
		goto b
	}
	goto g
a:
	return 0
d:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8983307, i, 8725022)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 13, j, k, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l2 != 0 {
		goto k
	}
e:
	Fn14151(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
h:
	i = 34
	j = 112
	goto d
i:
	i = 38
	j = 524301
	goto d
k:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if y != 0 {
		l = 0
		goto j
	}
	goto e
	goto e
}
func Fn14420(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, h, ao, D, ap, i, f, E, F, G, j, H, I, k, l int32
	var J, K, n, o, L, p, q, N, r, s, O, P, Q, R, S, T int32
	var U, V, aq, t, W, X, u, Y, v, w, Z, x, y, aa, z, A int32
	var ab, ac, b, c, ad, ae, af, ar, ag, B, d, C, ah, ai, as, at int32
	var aj, ak, al, am, an int32
	e = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = g - 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if ao&4 != 0 {
		goto b
	}
	if g == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(aq+h<<2)))
	W = 0
	X = 16
	u = int32(uint32(t) >> (uint(X) % 32))
	if u != 0 {
		goto d
	}
	Y = W
e:
	if u != 0 {
		goto f
	}
	v = t
g:
	w = int32(uint32(v) >> 8)
	if w != 0 {
		goto h
	}
	Z = 0
i:
	if w != 0 {
		goto j
	}
	x = v
k:
	y = int32(uint32(x) >> 4)
	if y != 0 {
		goto l
	}
	aa = 0
m:
	if y != 0 {
		goto n
	}
	z = x
o:
	A = int32(uint32(z) >> 2)
	if A != 0 {
		goto p
	}
	ab = 0
q:
	if A != 0 {
		goto r
	}
	ac = z
s:
	b = h<<5 | base.B2i32(t != W) | Y | Z | aa | ab + base.B2i32(1 < uint32(ac))
a:
	c = base.I32_div_s(b+7, int32(8))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ad == 0 {
		goto t
	}
	if uint32(b+14) < 15 {
		goto u
	}
	ae = 1
	af = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = 2
	B = af - ar<<(uint(ag)%32)
	d = af
	C = c
	ah = e
v:
	ai = 31
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = *(*int32)(unsafe.Add(a, uint32(as+d&-4)))
	aj = 255
	ak = B >> (uint(ai) % 32) & int32(uint32(at)>>(uint(d<<3)%32)) & aj
	al = ak + ah
	*(*uint8)(unsafe.Add(a, uint32(C+(l1-ae)))) = uint8(al)
	am = 1
	an = C - am
	if an != 0 {
		B = B + am
		d = int32(uint32(d+(ae-ad<<(uint(ag)%32)))>>(uint(ai)%32)) + d
		C = an
		ah = base.B2i32(uint32(al&aj) < uint32(ak))
		goto v
	}
w:
	return c
b:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < D {
		goto x
	}
	U = e
y:
	if g != 0 {
		goto z
	}
	V = 0
A:
	b = V
	goto a
x:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = ap
	f = h
	E = e
	F = D
	G = e
B:
	if f != 0 {
		goto C
	}
	j = -1
D:
	H = 0
	I = 16
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	l = int32(uint32(k) >> (uint(I) % 32))
	if l != 0 {
		goto E
	}
	J = H
F:
	K = 0
	if l != 0 {
		goto G
	}
	n = k
H:
	o = int32(uint32(n) >> 8)
	if o != 0 {
		goto I
	}
	L = K
J:
	if o != 0 {
		goto K
	}
	p = n
L:
	q = int32(uint32(p) >> 4)
	if q != 0 {
		goto M
	}
	N = 0
N:
	if q != 0 {
		goto O
	}
	r = p
P:
	s = int32(uint32(r) >> 2)
	if s != 0 {
		goto Q
	}
	O = 0
R:
	if s != 0 {
		goto S
	}
	P = r
T:
	if f != 0 {
		goto U
	}
	Q = J | base.B2i32(k != K) | L | N | O + base.B2i32(1 < uint32(P))
V:
	R = (j^-1)&32 + E + Q
	S = 1
	T = F - S
	if T != 0 {
		i = i + 4
		f = f - S
		E = R
		F = T
		G = j
		goto B
	}
	U = R
	goto y
C:
	j = G
	goto D
E:
	J = I
	goto F
G:
	n = l
	goto H
I:
	L = 8
	goto J
K:
	p = o
	goto L
M:
	N = 4
	goto N
O:
	r = q
	goto P
Q:
	O = 2
	goto R
S:
	P = s
	goto T
U:
	Q = H
	goto V
z:
	V = U
	goto A
c:
	b = 0
	goto a
d:
	Y = X
	goto e
f:
	v = u
	goto g
h:
	Z = 8
	goto i
j:
	x = w
	goto k
l:
	aa = 4
	goto m
n:
	z = y
	goto o
p:
	ab = 2
	goto q
r:
	ac = A
	goto s
t:
	if uint32(b+14) < 15 {
		goto W
	}
	if c == 0 {
		goto w
	}
	base.MemoryFill(m, l1, int32(0), c)
	return c
W:
	return 0
u:
	return 0
}
func Fn14551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, i, o, p, e, q, r, j, s, t, u, f, c, v, g int32
	var w, k, x, h, y, z, l, A, B, C, D, E, d int32
	_ = D
	if l0 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	b = n
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if i <= 0 {
		d = 1
		goto a
	}
	if b == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	e = Fn14309(m, b, o+p, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r & -16
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	s = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t | u&15
	if e <= 0 {
		d = e
		goto a
	}
	f = l1 + 52
	c = e
g:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	g = v - c
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g <= 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	k = w + c
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = k
	x = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	h = Fn14309(m, b, x+k, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = z & -16
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	A = *(*int32)(unsafe.Add(a, uint32(l)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = *(*int32)(unsafe.Add(a, uint32(l)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = B | C&15
	if 0 < h {
		c = h
		goto g
	}
	d = h
a:
	return d
d:
	b = 0
	goto e
f:
	return 0
b:
	return 0
h:
	if l2 != 0 {
		goto i
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = l3
	d = c
	goto a
i:
	D = m.T0[l2].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1+48, f, l1+60)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn14561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, k, c, b, l, n, o, g, p, q, r, s, t, u, h, v int32
	var f, w, x, y, z, A, i, j, B, C, e int32
	d = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	if l3 == d {
		e = d
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = *(*int32)(unsafe.Add(a, uint32(g)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	r = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, 11, b, g, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r <= 0 {
		e = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = Fn14185(m, t, 0, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if h < 0 {
		e = d
		goto a
	}
	f = Fn15905(m, h, 8985472, 217)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	if f == 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = Fn14185(m, x, c+12, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = B + (z - C)
	e = 1
a:
	m.G0 = c + 16
	return e
b:
	return 0
}
func Fn14573(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, c, u, l, n, j, o, k, p, q, r, b, s, v, t, f int32
	var d, w, x, y, z, g, h, i, A, B, C int32
	e = 0
	if l1 == e {
		b = e
		goto c
	}
	c = Fn15919(m, l1, 8986562, 926)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if n == 0 {
		b = c
		goto c
	}
	j = c
	o = n
f:
	k = base.I32_extend8_s(o)
	if uint32(k-65) < 26 {
		goto g
	}
	p = k
h:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(p)
	q = j + 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if r != 0 {
		j = q
		o = r
		goto f
	}
	b = c
c:
	if l2 == 0 {
		f = e
		goto d
	}
	s = Fn15919(m, l2, 8986562, 933)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if s != 0 {
		f = s
		goto d
	}
	t = 0
	g = t
	h = b
	i = t
b:
	Fn15908(m, h, 8986562, 947)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15908(m, i, 8986562, 948)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15908(m, g, 8986562, 949)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	return
a:
	return
e:
	l = 0
	g = l
	h = l
	i = e
	goto b
g:
	p = k ^ 32
	goto h
d:
	d = Fn15905(m, 8, 8986562, 938)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = Fn16524(m, x, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto i
	}
	g = d
	h = b
	i = f
	goto b
j:
	g = 0
	h = b
	i = f
	goto b
}
func Fn14797(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, i, d, j, b, k, l, c, n, o, p, g, q, r, s, t int32
	var u, v, h, w, x, y, z, A, e int32
	f = 0
	i = m.G0
	d = i - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	b = Fn14179(m, f, d+12, l2, 23371288)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	c = Fn14796(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p == 1 {
		goto e
	}
f:
	g = 0
	q = Fn14731(m, c, g, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto g
	}
	if l0 != 0 {
		goto h
	}
i:
	Fn14193(m, b, 23371288)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	e = c
b:
	m.G0 = d + 16
	return e
a:
	return 0
c:
	Fn14193(m, 0, 23371288)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = f
	goto b
d:
	Fn14193(m, b, 23371288)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	goto f
g:
	Fn14853(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14193(m, b, 23371288)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8990280, 895, 8517548)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 16, 129, h, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 0
	goto b
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn14853(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	goto i
}
func Fn14851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, k, b, l, g, n, o, h, p, q, r, i, s, t, u, d int32
	var f, j, v, w, e int32
	c = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	g = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if g == c {
		goto c
	}
	if l1 < 0 {
		goto d
	}
	t = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, b+8, b+4, l2, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		e = c
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(d) < uint32(l1) {
		goto e
	}
	f = l1
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto g
	}
h:
	Fn15910(m, j, d, 8983686, 147)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = w
b:
	m.G0 = b + 16
	return e
c:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8983686, 131, 8407214)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 16, 152, h, h)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		e = c
		goto b
	}
a:
	return 0
d:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8983686, 135, 8407214)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 16, 161, i, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = c
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	f = d
	goto f
g:
	base.MemoryCopy(m, l0, j, f)
	goto h
}
func Fn14870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, b, e, n, o, f, p, q, c, g, h, r, i, s, t int32
	var u, v, w, j, x, d, y int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if e == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != q {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b != s {
		goto b
	}
c:
	t = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
d:
	y = m.G0
	m.G0 = y + 32
	return d
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8988868, 1046, 8627688)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 16, 786689, f, f)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		d = -1
		goto d
	}
a:
	return 0
b:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8988868, 1050, 8627688)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 16, 101, j, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = -1
	goto d
g:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c != g {
		goto h
	}
	h = 0
i:
	if h != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b != r {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if i == 0 {
		goto c
	}
	if i == c {
		goto c
	}
	goto b
h:
	h = g
	goto i
}
func Fn14874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, j, c, k, l, n, d, o, p, e, f, q, r, g, s, t int32
	var u, v, w, h, x, y, z, A, B, b, C int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if k == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p == c {
		goto f
	}
g:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8988868, 938, 8543205)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 16, 101, g, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = 0
b:
	C = m.G0
	m.G0 = C + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8988868, 934, 8543205)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 16, 786689, d, d)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = 0
		goto b
	}
a:
	return 0
c:
	t = Fn14875(m, l0, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+68))
	A = m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = A
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == 0 {
		goto c
	}
	if e == f {
		goto c
	}
	goto g
h:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8988868, 942, 8543205)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 16, 106, h, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = 0
	goto b
}
func Fn14903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, w, b, n, x, c, y, z, A, B, C, f, g, h, i, o int32
	var p, q, j, r, k, D, E, s, F, G, H, I, t, J, u, K int32
	var d, e, L, N, O, v int32
	l = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = Fn14803(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	c = -1
	if n != 0 {
		goto d
	}
	v = c
e:
	m.G0 = b + 16
	return v
a:
	return 0
d:
	y = Fn14805(m, b+12, b+8, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		d = l
		e = c
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = Fn14806(m, A, b+4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l4 != B {
		d = f
		e = c
		goto b
	}
	g = 0
	if l4 == g {
		k = g
		goto c
	}
	h = l3
	i = f
	o = l4
f:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if p == q {
		goto g
	}
	k = p - q
c:
	if k != 0 {
		d = f
		e = c
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l5)))
	s = *(*int32)(unsafe.Add(a, uint32(E)+56))
	if s != 0 {
		goto h
	}
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8985240, 31, 8404548)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	t = 0
	Fn15028(m, 16, 152, t, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	u = -1
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = K
	e = u
b:
	Fn15908(m, d, 8982367, 437)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn14804(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	v = e
	goto e
g:
	j = 1
	r = o - j
	if r != 0 {
		h = h + j
		i = i + j
		o = r
		goto f
	}
	k = g
	goto c
h:
	F = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2, D, l5)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	u = F
	goto i
}
func Fn14940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, B, C, D, h, E, b, q, F, d, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, r, V, W, X, Y, Z, e, s int32
	var aa, t, i, ab, f, u, g, j, k, v, w, ac, ad, l, n, o int32
	var x, ae, af, p, ag, ah, y, z, ai, A, aj int32
	c = 0
	B = m.G0
	m.G0 = B - 32
	C = m.G0
	if C < c {
		goto g
	}
	if l3 != 0 {
		b = l3
		q = c
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	h = Fn14381(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if h != 0 {
		b = h
		q = h
		goto c
	}
	A = 0
h:
	aj = m.G0
	m.G0 = aj + 32
	return A
g:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn14384(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = Fn14386(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if d == 0 {
		e = c
		goto b
	}
i:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = Fn14748(m, d, H, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		e = c
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+128))
	O = m.T0[N].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, d, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		e = c
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	R = Fn14463(m, l1, l1, Q, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+128))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l1, d, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = base.B2i32(Y != 0)
b:
	if b != 0 {
		goto k
	}
d:
	Fn14383(m, q)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		A = e
		goto h
	}
a:
	return 0
j:
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8982627, 1405, 8426461)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 16, 165, r, r)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = c
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if s != 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = aa - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	i = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(ab+t<<2)))
	if uint32(i) <= uint32(f) {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = i - f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u - g
	j = 1
	k = (u - j) & 15
	if g&j == 0 {
		l = g
		n = k
		goto f
	}
	v = 1
	w = g - v
	if k != 0 {
		l = w
		n = k - v
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	l = w
	n = 15
f:
	if i == f+j {
		goto e
	}
	o = n
	x = l
m:
	if o == 0 {
		goto n
	}
	p = o - 1
o:
	if p != 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	y = 15
q:
	z = x - 2
	if z != 0 {
		o = y
		x = z
		goto m
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s - 1
	goto d
n:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	p = 15
	goto o
p:
	y = p - 1
	goto q
}
func Fn15458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, n, o, f, p, q, r, s, t, e, g, h, u, i, d, j int32
	var v, k, w, l, b int32
	_ = s
	switch l1 - 9 {
	case 0:
		goto d
	case 1:
		goto e
	default:
		b = -2
	}
a:
	return b
e:
	e = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == e {
		b = e
		goto a
	}
	h = 32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	switch i - 1034 {
	case 0:
		d = h
		goto b
	case 1:
		goto f
	default:
	}
	if i == 1087 {
		d = h
		goto b
	}
	d = 57
b:
	j = Fn15922(m, g+9, d, 8983828, 235)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	if j == 0 {
		b = e
		goto a
	}
	k = 32
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	switch l - 1034 {
	case 0:
		b = k
		goto a
	case 1:
		goto g
	default:
	}
	if l == 1087 {
		b = k
		goto a
	}
	b = 57
	goto a
d:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	f = Fn15445(m, c, l3, l2, o, c, c, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if f == 0 {
		b = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = Fn15670(m, l0, r, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return 1
	}
c:
	return 0
f:
	d = 56
	goto b
g:
	return 56
}
func Fn15614(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, n, e, o, h, p, q, i, r, s, d, t, u, v, w, x int32
	var j, y, f, z, A, B, C, g, D, E, F, k, G, H, c, I int32
	var l int32
	b = 0
	n = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	e = Fn15588(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = h
	if e == h {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+44))
	d = Fn14379(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	l = b
e:
	return l
a:
	return 0
c:
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8986034, 1675, 8972181)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 6, 224, i, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
d:
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x != 2 {
		c = b
		goto b
	}
	j = Fn14386(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = Fn14386(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f == 0 {
		c = b
		goto b
	}
	A = Fn14874(m, v, u, j, f, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		c = b
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	g = *(*int32)(unsafe.Add(a, uint32(C)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if D != 113 {
		c = b
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if E != 120 {
		goto f
	}
	k = j
g:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = k
	G = Fn15590(m, l0, l1, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = G
b:
	Fn14383(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = c
	goto e
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if F != 121 {
		c = b
		goto b
	}
	k = f
	goto g
}
func Fn15700(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, g, h, i, b, p, q, r, s, t, u, c, j, d, e, f int32
	var v, w, k, x, y, z, A, l, B, n int32
	if l0 != 0 {
		goto d
	}
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8981214, 64, 8474298)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 6, 150, l, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = -2
e:
	return n
d:
	Fn15714(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = -2
	h = 150
	i = 64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b == 0 {
		d = g
		e = h
		f = i
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		d = g
		e = h
		f = i
		goto b
	}
	switch l1 - 2 {
	case 0:
		goto f
	default:
	case 2:
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = q
h:
	if j != 0 {
		n = 1
		goto e
	}
	d = 0
	e = 134
	f = 51
b:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8981214, f, 8474298)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 6, e, k, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15714(m, l0)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		return d
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	j = c
	goto h
g:
	t = Fn15535(m, b, 3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
	goto c
f:
	r = Fn15535(m, b, 132)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
	goto c
}
func Fn15841(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var d, i, e, b, f, j, g, k, l, n int32
	var o, t, c, u, v, w, h, p, q, x, r, s int64
	d = 0
	if l1 == d {
		goto a
	}
	i = l1 & 3
	if uint32(l1) < 4 {
		goto b
	}
	o = -3750763034362895579
	e = d
c:
	b = l0 + e
	t = int64(*(*uint8)(unsafe.Add(a, uint32(b))))
	c = 1099511628211
	u = int64(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	v = int64(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	w = int64(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	h = ((((o^t)*c^u)*c^v)*c ^ w) * c
	f = e + 4
	if l1&-4 != f {
		o = h
		e = f
		goto c
	}
	if i == 0 {
		s = h
		goto d
	}
	p = h
	j = f
e:
	g = l0 + j
	q = p
	k = i
f:
	x = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	r = (q ^ x) * 1099511628211
	l = 1
	n = k - l
	if n != 0 {
		g = g + l
		q = r
		k = n
		goto f
	}
	s = r
d:
	return s
a:
	return -3750763034362895579
b:
	p = -3750763034362895579
	j = d
	goto e
}
func Fn15964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, g, h, e, i, j, c, b, k, f, l, n, o, p, q int32
	d = 0
	if l0 == d {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	if l2 != 0 {
		goto c
	}
b:
	Fn15026(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15027(m, 8987332, 329, 8755764)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 15, 786690, e, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
c:
	if l3 == 0 {
		goto d
	}
	c = l3
e:
	b = Fn15906(m, 40, 8987332, 55)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	f = int32(uint32(c+8) >> 3)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l + f
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = Fn16524(m, n, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o <= 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	return 1
a:
	return 0
d:
	j = Fn28022(m, l2)
	a = m.M
	c = j
	goto e
f:
	return 0
g:
	Fn15908(m, b, 8987332, 68)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
}
func Fn16048(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, j, e, k, f, l, g, c, n, h, o, p, q, r, i, s int32
	var t, u, v, w, x, d int32
	b = Fn15906(m, 8, 8986368, 814)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b == 0 {
		d = 0
		goto b
	}
	e = Fn15919(m, l1, 8986368, 815)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e == 0 {
		goto c
	}
	f = Fn15919(m, l2, 8986368, 816)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto d
	}
	h = g
e:
	o = Fn16524(m, h, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if 0 < o {
		d = 1
		goto b
	}
f:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8986368, 822, 8937562)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 15, 524303, i, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15908(m, t, 8986368, 830)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15908(m, v, 8986368, 831)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15908(m, b, 8986368, 832)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
b:
	return d
a:
	return 0
d:
	c = Fn16511(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if c == 0 {
		goto f
	}
	h = c
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10144
	goto h
}
func Fn16093(m *base.Module, l0 int32) {
	a := m.M
	var l, b, n, c, g, e, h, f, o, i, p, j, k, d, q int32
	l = m.G0
	b = l - 128
	m.G0 = b
	if l0 != 0 {
		goto b
	}
c:
	m.G0 = b + 128
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	c = 0
d:
	g = c << 2
	e = *(*int32)(unsafe.Add(a, uint32(b+g)))
	h = b - -64 + g
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if 16 <= f {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = f + 1
	if e == 0 {
		d = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e+f<<2)))
	if i == 0 {
		d = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p-1 <= c {
		d = c
		goto a
	}
	j = c + 1
	k = j << 2
	*(*int32)(unsafe.Add(a, uint32(b+k))) = i
	*(*int32)(unsafe.Add(a, uint32(b - -64 + k))) = 0
	d = j
a:
	if 0 <= d {
		c = d
		goto d
	}
	Fn15908(m, l0, 8974798, 114)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	goto c
e:
	if e != 0 {
		goto g
	}
h:
	d = c - 1
	goto a
g:
	Fn15908(m, e, 8974798, 102)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto h
	}
f:
	return
}
func Fn16094(m *base.Module, l0 int32) {
	a := m.M
	var p, b, q, c, j, k, g, l, h, r, n, o, s, d int32
	var e, i, f int64
	p = m.G0
	b = p - 128
	m.G0 = b
	if l0 != 0 {
		goto b
	}
c:
	m.G0 = b + 128
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	c = 0
	e = 0
d:
	j = c << 2
	k = j + (b - -64)
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	if 16 <= g {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(b+j)))
	*(*int32)(unsafe.Add(a, uint32(k))) = g + 1
	if l == 0 {
		d = c
		f = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l+g<<2)))
	if h == 0 {
		d = c
		f = e
		goto a
	}
	i = base.I64_extend_i32_s(g) | e&-16
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c < r-1 {
		goto f
	}
	Fn16309(m, i, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	d = c
	f = i
a:
	if 0 <= d {
		c = d
		e = f
		goto d
	}
	goto c
e:
	d = c - 1
	f = int64(uint64(e) >> 4)
	goto a
f:
	n = c + 1
	o = n << 2
	*(*int32)(unsafe.Add(a, uint32(b+o))) = h
	*(*int32)(unsafe.Add(a, uint32(b - -64 + o))) = 0
	d = n
	f = i << 4
	goto a
g:
	return
}
func Fn16182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var e, c, f, g, F, r, s, h, G, H, I, i, j, J, K, t int32
	var u, v, w, x, y, L, k, z, n, o, l, N, O, P, b, A int32
	var p, B, Q, C, R, S, D, T, U, q, E, d int32
	e = 0
	if l0 == e {
		d = e
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = -2
g:
	g = f + 2
	if c == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	r = F
i:
	if r <= g {
		d = e
		goto a
	}
	s = f + 1
	h = 0
	if c == h {
		i = h
		goto b
	}
	if g < 0 {
		i = h
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G <= g {
		i = h
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H+g<<2)))
	i = I
b:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	t = Fn16152(m, J, K)
	a = m.M
	if t != 0 {
		k = t
		goto c
	}
	u = 8
	v = Fn14155(m, l1+u, j+u)
	a = m.M
	if v != 0 {
		k = v
		goto c
	}
	w = 24
	x = Fn14155(m, l1+w, j+w)
	a = m.M
	if x != 0 {
		k = x
		goto c
	}
	y = 40
	L = Fn14094(m, l1+y, j+y)
	a = m.M
	k = L
c:
	if k != 0 {
		f = s
		goto g
	}
	z = -1
	if s < z {
		d = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = f + 2
	l = 0
	if n == l {
		b = l
		goto d
	}
	if o < 0 {
		b = l
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if N <= o {
		b = l
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O+o<<2)))
	b = P
d:
	if b == 0 {
		q = z
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	if p != 1 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if l4 != 0 {
		goto j
	}
k:
	if l3 == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if C != 0 {
		goto l
	}
	D = -1
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = D
f:
	if l5 != 0 {
		goto n
	}
o:
	if l6 == 0 {
		q = p
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l6))) = U
	q = p
e:
	E = 1
	if l2 == 0 {
		d = E
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	d = E
a:
	return d
h:
	r = -1
	goto i
j:
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = Q
	goto k
l:
	R = Fn14105(m, C)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		D = R
		goto m
	}
	return 0
n:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l5))) = T
	goto o
}
func Fn16356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, n, o, d, p, q, r, g, s, h, t, u, v, w, i, x int32
	var e, y, j, z, A, k, B, l, C, D, f, b, E int32
	c = 0
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < c {
		goto e
	}
	d = Fn16352(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	if d == 25510424 {
		goto c
	}
	if l2 < 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h != 0 {
		goto g
	}
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8988845, 370, 8419637)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 36, 101, i, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = -1
b:
	E = m.G0
	m.G0 = E + 32
	return b
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = Fn15829(m, l0, 5)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		f = c
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j != 0 {
		goto h
	}
	k = Fn16357(m, l0, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if k == 0 {
		f = c
		goto d
	}
	l = 0
	C = Fn16344(m, k, l1, l2, l3, l, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = C
d:
	b = f
	goto b
a:
	return 0
f:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8988845, 365, 8419637)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 36, 105, g, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = -1
	goto b
g:
	t = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	b = t
	goto b
h:
	z = Fn16058(m, j, 1, l1, l2, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = z
	goto b
}
func Fn16360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, n, o, d, p, q, r, g, s, h, t, u, v, w, i, x int32
	var e, y, j, z, A, k, B, l, C, D, f, b, E int32
	c = 0
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < c {
		goto e
	}
	d = Fn16352(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	if d == 25510424 {
		goto c
	}
	if l2 < 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h != 0 {
		goto g
	}
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8988845, 413, 8419656)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 36, 101, i, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = -1
b:
	E = m.G0
	m.G0 = E + 32
	return b
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = Fn15829(m, l0, 5)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		f = c
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j != 0 {
		goto h
	}
	k = Fn16361(m, l0, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if k == 0 {
		f = c
		goto d
	}
	l = 0
	C = Fn16344(m, k, l1, l2, l3, l, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = C
d:
	b = f
	goto b
a:
	return 0
f:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8988845, 408, 8419656)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 36, 105, g, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = -1
	goto b
g:
	t = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	b = t
	goto b
h:
	z = Fn16058(m, j, 0, l1, l2, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = z
	goto b
}
func Fn16374(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, i, p, j, d, c, q, e, r, s, t, u, v, k, l int32
	var n, f, w, x, g, h int32
	o = m.G0
	b = o - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = i - p
	if uint32(j) <= uint32(i) {
		goto c
	}
	d = 0
d:
	c = int32(uint32(d+7) >> 3)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(q-e) < uint32(c) {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = k - e
	if uint32(l) < uint32(c) {
		goto f
	}
	n = l
g:
	if uint32(e) < uint32(k) {
		goto h
	}
	f = c
i:
	w = Fn16375(m, l0, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		h = f
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	h = g
b:
	m.G0 = b + 32
	return h
c:
	d = j
	goto d
e:
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8982718, 249, 8936025)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	Fn15028(m, 36, 125, 8427470, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		h = 0
		goto b
	}
a:
	return 0
f:
	n = c
	goto g
h:
	f = n
	goto i
}
func Fn16506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Y, cI, w, Z, aa, cJ, aT, cK, ab, x, aU, aV, aW, ac, aX, aY int32
	var ad, ae, aZ, a0, af, ag, a1, ah, ai, a2, aj, ak, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, cL, al, bb, bc, am, bd, an, ao, be, ap, aq, bf int32
	var ar, as, bg, bh, at, g, au, cM, av, cN, b, bi, bj, y, z, cO int32
	var cP, j, k, d, aw, bk, ax, bl, o, p, bm, bn, ay, bo, bp, az int32
	var bq, br, bs, bt, bu, A, cQ, bv, aA, bw, aB, bx, aC, by, bz, bA int32
	var bB, bC, B, bD, cR, C, bE, bF, aD, aE, D, bG, bH, cS, E, bI int32
	var bJ, cT, F, bK, bL, bM, bN, q, bO, cU, G, bP, aF, aG, H, bQ int32
	var bR, cV, I, bS, bT, cW, J, bU, bV, bW, h, bX, aH, cX, c, bY int32
	var bZ, K, L, cY, cZ, l, n, e, aI, b0, aJ, b1, r, s, b2, b3 int32
	var aK, b4, b5, aL, b6, b7, b8, b9, ca, N, c0, cb, aM, cc, aN, cd int32
	var aO, ce, cf, cg, ch, ci, O, cj, c1, P, ck, cl, aP, aQ, Q, cm int32
	var cn, c2, R, co, cp, c3, S, cq, cr, cs, ct, t, cu, c4, T, cv int32
	var aR, aS, U, cw, cx, c5, V, cy, cz, c6, W, cA, cB, cC, i, cD int32
	var f, c7, X, c8, cE, c9, cF, da, db, dc, dd, cG, u, v, de, df int32
	var cH int32
	Y = 0
	cI = m.G0
	w = cI - 32
	m.G0 = w
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aa = Z - 1
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if cJ&4 != 0 {
		goto i
	}
	if Z == 0 {
		goto j
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l2)))
	al = *(*int32)(unsafe.Add(a, uint32(cL+aa<<2)))
	bb = 0
	bc = 16
	am = int32(uint32(al) >> (uint(bc) % 32))
	if am != 0 {
		goto k
	}
	bd = bb
l:
	if am != 0 {
		goto m
	}
	an = al
n:
	ao = int32(uint32(an) >> 8)
	if ao != 0 {
		goto o
	}
	be = 0
p:
	if ao != 0 {
		goto q
	}
	ap = an
r:
	aq = int32(uint32(ap) >> 4)
	if aq != 0 {
		goto s
	}
	bf = 0
t:
	if aq != 0 {
		goto u
	}
	ar = ap
v:
	as = int32(uint32(ar) >> 2)
	if as != 0 {
		goto w
	}
	bg = 0
x:
	if as != 0 {
		goto y
	}
	bh = ar
z:
	at = aa<<5 | base.B2i32(al != bb) | bd | be | bf | bg + base.B2i32(1 < uint32(bh))
f:
	g = base.I32_div_s(at+7, int32(8))
	au = Fn15101(m, l3, 9203405, l4)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if au == 0 {
		goto A
	}
	if l0 != l2 {
		goto B
	}
C:
	if l1 != l2 {
		goto D
	}
E:
	f = Fn15810(m, g, 2, 8988507, 42)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	X = 0
	if g < X {
		goto F
	}
	c8 = Fn14419(m, l0, f, g, 0, 1)
	a = m.M
	cE = c8
G:
	if cE < 0 {
		u = X
		v = f
		goto d
	}
	if g < 0 {
		goto H
	}
	c9 = Fn14419(m, l1, f+g, g, 0, 1)
	a = m.M
	cF = c9
I:
	if cF < 0 {
		u = X
		v = f
		goto d
	}
	da = Fn15099(m, f, g<<1, w, 0, au)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if da == 0 {
		u = X
		v = f
		goto d
	}
	dc = Fn14416(m, w, 20, 0)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	u = dc
	v = f
d:
	Fn15079(m, au)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	Fn15908(m, v, 8988507, 51)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	cH = u
J:
	m.G0 = w + 32
	return cH
i:
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 < aT {
		goto K
	}
	a9 = Y
L:
	if Z != 0 {
		goto M
	}
	ba = 0
N:
	at = ba
	goto f
K:
	cK = *(*int32)(unsafe.Add(a, uint32(l2)))
	ab = cK
	x = aa
	aU = Y
	aV = aT
	aW = Y
O:
	if x != 0 {
		goto P
	}
	ac = -1
Q:
	aX = 0
	aY = 16
	ad = *(*int32)(unsafe.Add(a, uint32(ab)))
	ae = int32(uint32(ad) >> (uint(aY) % 32))
	if ae != 0 {
		goto R
	}
	aZ = aX
S:
	a0 = 0
	if ae != 0 {
		goto T
	}
	af = ad
U:
	ag = int32(uint32(af) >> 8)
	if ag != 0 {
		goto V
	}
	a1 = a0
W:
	if ag != 0 {
		goto X
	}
	ah = af
Y:
	ai = int32(uint32(ah) >> 4)
	if ai != 0 {
		goto Z
	}
	a2 = 0
aa:
	if ai != 0 {
		goto ab
	}
	aj = ah
ac:
	ak = int32(uint32(aj) >> 2)
	if ak != 0 {
		goto ad
	}
	a3 = 0
ae:
	if ak != 0 {
		goto af
	}
	a4 = aj
ag:
	if x != 0 {
		goto ah
	}
	a5 = aZ | base.B2i32(ad != a0) | a1 | a2 | a3 + base.B2i32(1 < uint32(a4))
ai:
	a6 = (ac^-1)&32 + aU + a5
	a7 = 1
	a8 = aV - a7
	if a8 != 0 {
		ab = ab + 4
		x = x - a7
		aU = a6
		aV = a8
		aW = ac
		goto O
	}
	a9 = a6
	goto L
P:
	ac = aW
	goto Q
R:
	aZ = aY
	goto S
T:
	af = ae
	goto U
V:
	a1 = 8
	goto W
X:
	ah = ag
	goto Y
Z:
	a2 = 4
	goto aa
ab:
	aj = ai
	goto ac
ad:
	a3 = 2
	goto ae
af:
	a4 = ak
	goto ag
ah:
	a5 = aX
	goto ai
M:
	ba = a9
	goto N
j:
	at = 0
	goto f
k:
	bd = bc
	goto l
m:
	an = am
	goto n
o:
	be = 8
	goto p
q:
	ap = ao
	goto r
s:
	bf = 4
	goto t
u:
	ar = aq
	goto v
w:
	bg = 2
	goto x
y:
	bh = as
	goto z
a:
	return 0
A:
	cH = 0
	goto J
e:
	cG = 0
	u = cG
	v = cG
	goto d
B:
	av = 0
	cN = m.G0
	b = cN - 16
	if l2 != 0 {
		goto aj
	}
	bi = av
ak:
	if bi == 0 {
		goto al
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if cO&4 == 0 {
		goto am
	}
an:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if j < k {
		goto ao
	}
	d = k
ap:
	if d <= 0 {
		B = av
		goto aq
	}
	aw = z
	bk = av
	ax = y
	bl = d
ar:
	o = *(*int32)(unsafe.Add(a, uint32(aw)))
	p = *(*int32)(unsafe.Add(a, uint32(ax)))
	bm = o ^ p
	bn = 31
	ay = (o - p ^ p | bm ^ o) >> (uint(bn) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	bo = -1
	bp = ay ^ bo
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bp
	az = (p ^ (o ^ (p - o) | bm)) >> (uint(bn) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az
	bq = az ^ bo
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bq
	br = 1
	bs = bq&(ay|bk&bp) | az&br
	bt = 4
	bu = bl - br
	if bu != 0 {
		aw = aw + bt
		bk = bs
		ax = ax + bt
		bl = bu
		goto ar
	}
	B = bs
aq:
	if j <= k {
		q = B
		goto g
	}
	bD = j - d
	if bD&1 != 0 {
		goto as
	}
	aD = B
	aE = d
at:
	if bD == 1 {
		q = aD
		goto g
	}
	D = z + aE<<2
	bG = j - aE
	bH = aD
au:
	cS = *(*int32)(unsafe.Add(a, uint32(D)))
	if cS != 0 {
		goto av
	}
	E = -1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	bI = -1
	bJ = E ^ bI
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bJ
	cT = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if cT != 0 {
		goto ax
	}
	F = bI
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	bK = F ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bK
	bL = 1
	bM = bK&bL | F&(bJ&bL|bH&E)
	bN = bG - 2
	if bN != 0 {
		D = D + 8
		bG = bN
		bH = bM
		goto au
	}
	q = bM
g:
	if k <= j {
		h = q
		goto b
	}
	bO = k - d
	if bO&1 != 0 {
		goto az
	}
	aF = q
	aG = d
aA:
	if bO == 1 {
		h = aF
		goto b
	}
	H = y + aG<<2
	bQ = k - aG
	bR = aF
aB:
	cV = *(*int32)(unsafe.Add(a, uint32(H)))
	if cV != 0 {
		goto aC
	}
	I = -1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	bS = -1
	bT = I ^ bS
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bT
	cW = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if cW != 0 {
		goto aE
	}
	J = bS
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	bU = J ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bU
	bV = bU | J&(bT|bR&I)
	bW = bQ - 2
	if bW != 0 {
		H = H + 8
		bQ = bW
		bR = bV
		goto aB
	}
	h = bV
b:
	bX = h
aG:
	if 0 <= bX {
		goto e
	}
	goto C
aj:
	bi = l0
	goto ak
al:
	bj = 0
	bX = base.B2i32(l2 == bj) - base.B2i32(l0 == bj)
	goto aG
aH:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bv = A - cQ
	if bv != 0 {
		h = bv
		goto b
	}
	aA = 0
	if A <= aA {
		h = aA
		goto b
	}
	bw = A<<2 - 4
	aB = bw + y
	bx = A + 1
	aC = z + bw
aI:
	by = *(*int32)(unsafe.Add(a, uint32(aC)))
	bz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if by == bz {
		goto aJ
	}
	if uint32(bz) < uint32(by) {
		goto aK
	}
	bC = -1
aL:
	h = bC
	goto b
am:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if cP&4 == 0 {
		goto aH
	}
	goto an
ao:
	d = j
	goto ap
aJ:
	bA = 4
	bB = bx - 1
	if 2 <= bB {
		aB = aB - bA
		bx = bB
		aC = aC - bA
		goto aI
	}
	h = aA
	goto b
aK:
	bC = 1
	goto aL
as:
	cR = *(*int32)(unsafe.Add(a, uint32(z+d<<2)))
	if cR != 0 {
		goto aM
	}
	C = -1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	bE = C ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bE
	bF = 1
	aD = bE&bF | C&B
	aE = d + bF
	goto at
aM:
	C = 0
	goto aN
av:
	E = 0
	goto aw
ax:
	F = 0
	goto ay
az:
	cU = *(*int32)(unsafe.Add(a, uint32(y+d<<2)))
	if cU != 0 {
		goto aO
	}
	G = -1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	bP = G ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bP
	aF = bP | G&q
	aG = d + 1
	goto aA
aO:
	G = 0
	goto aP
aC:
	I = 0
	goto aD
aE:
	J = 0
	goto aF
D:
	aH = 0
	cX = m.G0
	c = cX - 16
	if l2 != 0 {
		goto aQ
	}
	bY = aH
aR:
	if bY == 0 {
		goto aS
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if cY&4 == 0 {
		goto aT
	}
aU:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if l < n {
		goto aV
	}
	e = n
aW:
	if e <= 0 {
		O = aH
		goto aX
	}
	aI = L
	b0 = aH
	aJ = K
	b1 = e
aY:
	r = *(*int32)(unsafe.Add(a, uint32(aI)))
	s = *(*int32)(unsafe.Add(a, uint32(aJ)))
	b2 = r ^ s
	b3 = 31
	aK = (r - s ^ s | b2 ^ r) >> (uint(b3) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aK
	b4 = -1
	b5 = aK ^ b4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b5
	aL = (s ^ (r ^ (s - r) | b2)) >> (uint(b3) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aL
	b6 = aL ^ b4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b6
	b7 = 1
	b8 = b6&(aK|b0&b5) | aL&b7
	b9 = 4
	ca = b1 - b7
	if ca != 0 {
		aI = aI + b9
		b0 = b8
		aJ = aJ + b9
		b1 = ca
		goto aY
	}
	O = b8
aX:
	if l <= n {
		t = O
		goto h
	}
	cj = l - e
	if cj&1 != 0 {
		goto aZ
	}
	aP = O
	aQ = e
a0:
	if cj == 1 {
		t = aP
		goto h
	}
	Q = L + aQ<<2
	cm = l - aQ
	cn = aP
a1:
	c2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if c2 != 0 {
		goto a2
	}
	R = -1
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	co = -1
	cp = R ^ co
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cp
	c3 = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if c3 != 0 {
		goto a4
	}
	S = co
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	cq = S ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cq
	cr = 1
	cs = cq&cr | S&(cp&cr|cn&R)
	ct = cm - 2
	if ct != 0 {
		Q = Q + 8
		cm = ct
		cn = cs
		goto a1
	}
	t = cs
h:
	if n <= l {
		i = t
		goto c
	}
	cu = n - e
	if cu&1 != 0 {
		goto a6
	}
	aR = t
	aS = e
a7:
	if cu == 1 {
		i = aR
		goto c
	}
	U = K + aS<<2
	cw = n - aS
	cx = aR
a8:
	c5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if c5 != 0 {
		goto a9
	}
	V = -1
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	cy = -1
	cz = V ^ cy
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cz
	c6 = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if c6 != 0 {
		goto bb
	}
	W = cy
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	cA = W ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cA
	cB = cA | W&(cz|cx&V)
	cC = cw - 2
	if cC != 0 {
		U = U + 8
		cw = cC
		cx = cB
		goto a8
	}
	i = cB
c:
	cD = i
bd:
	if 0 <= cD {
		goto e
	}
	goto E
aQ:
	bY = l1
	goto aR
aS:
	bZ = 0
	cD = base.B2i32(l2 == bZ) - base.B2i32(l1 == bZ)
	goto bd
be:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cb = N - c0
	if cb != 0 {
		i = cb
		goto c
	}
	aM = 0
	if N <= aM {
		i = aM
		goto c
	}
	cc = N<<2 - 4
	aN = cc + K
	cd = N + 1
	aO = L + cc
bf:
	ce = *(*int32)(unsafe.Add(a, uint32(aO)))
	cf = *(*int32)(unsafe.Add(a, uint32(aN)))
	if ce == cf {
		goto bg
	}
	if uint32(cf) < uint32(ce) {
		goto bh
	}
	ci = -1
bi:
	i = ci
	goto c
aT:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if cZ&4 == 0 {
		goto be
	}
	goto aU
aV:
	e = l
	goto aW
bg:
	cg = 4
	ch = cd - 1
	if 2 <= ch {
		aN = aN - cg
		cd = ch
		aO = aO - cg
		goto bf
	}
	i = aM
	goto c
bh:
	ci = 1
	goto bi
aZ:
	c1 = *(*int32)(unsafe.Add(a, uint32(L+e<<2)))
	if c1 != 0 {
		goto bj
	}
	P = -1
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	ck = P ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ck
	cl = 1
	aP = ck&cl | P&O
	aQ = e + cl
	goto a0
bj:
	P = 0
	goto bk
a2:
	R = 0
	goto a3
a4:
	S = 0
	goto a5
a6:
	c4 = *(*int32)(unsafe.Add(a, uint32(K+e<<2)))
	if c4 != 0 {
		goto bl
	}
	T = -1
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	cv = T ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cv
	aR = cv | T&t
	aS = e + 1
	goto a7
bl:
	T = 0
	goto bm
a9:
	V = 0
	goto ba
bb:
	W = 0
	goto bc
F:
	cE = -1
	goto G
H:
	cF = -1
	goto I
}
func Fn16650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, o, z, A, p, g, h, i, c, q, B, r, C, d, j int32
	var s, k, l, e, t, D, u, E, f, v, n, F, G, H, I, w int32
	var x, J, K int32
	_, _, _, _ = z, F, H, J
	y = m.G0
	b = y - 32
	m.G0 = b
	o = 9357320
	*(*int32)(unsafe.Add(a, uint32(b+16))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3 + 2
	z = Fn14335(m, l0, 8558344, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	p = 8914417
	g = 23555408
	h = 0
e:
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	c = 0
	if i < c {
		d = c
		goto a
	}
	if l2 == 0 {
		d = c
		goto a
	}
	q = int32(uint32(i) >> 3)
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if B <= q {
		d = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		d = c
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r+q))))
	d = base.B2i32(C&int32(base.Ui32(int32(128))>>(uint(i&7)%32)) != 0)
a:
	if d == 0 {
		goto f
	}
	v = p
	n = g
g:
	if h != 0 {
		goto h
	}
d:
	H = Fn14312(m, l0, v)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if w != 0 {
		p = w
		g = n + 12
		h = 1
		goto e
	}
i:
	x = 9356698
j:
	J = Fn14312(m, l0, x)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		m.G0 = b + 32
		return
	}
c:
	return
k:
	if h == 0 {
		x = 9337492
		goto j
	}
	goto i
f:
	j = g
l:
	s = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if s == 0 {
		goto k
	}
	k = j + 12
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	e = 0
	if l < e {
		f = e
		goto b
	}
	if l2 == 0 {
		f = e
		goto b
	}
	t = int32(uint32(l) >> 3)
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if D <= t {
		f = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		f = e
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(u+t))))
	f = base.B2i32(E&int32(base.Ui32(int32(128))>>(uint(l&7)%32)) != 0)
b:
	if f == 0 {
		j = k
		goto l
	}
	v = s
	n = k
	goto g
h:
	F = Fn14312(m, l0, 9299655)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn16769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, g, h, d, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, c, e, w, x, y int32
	_, _, _, _, _, _, _ = g, i, k, n, p, t, x
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	g = Fn14335(m, l2, 9297076, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != 0 {
		goto d
	}
	k = Fn14335(m, l2, 8788074, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = Fn14312(m, l2, 9356698)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	p = Fn14335(m, l2, 9298466, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = Fn14110(m, l2, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if c == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	x = Fn14335(m, l2, 8558079, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	m.G0 = b + 48
	return 1
a:
	return 0
d:
	i = Fn14166(m, l2, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, o, i, p, j, b, q, g, h, r, k, l, n, e, s, d int32
	var f int32
	_ = q
	a = *(*int32)(unsafe.Add(c, uint32(l1)+132))
	if a&4 != 0 {
		goto e
	}
f:
	if l2 != 0 {
		goto g
	}
	k = 1
	if a&8 == 0 {
		e = k
		goto d
	}
	l = *(*int32)(unsafe.Add(c, uint32(l1)+144))
	if l&32 != 0 {
		e = k
		goto d
	}
	n = int32(uint32(l)>>6) & 2
	if n == 0 {
		goto a
	}
	e = n
d:
	if a&2 == 0 {
		d = e
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+136)))
	if s&192 != 0 {
		d = e
		goto b
	}
a:
	d = 0
b:
	return d
c:
	return f
e:
	o = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+140)))
	if o&4 == 0 {
		goto a
	}
	goto f
g:
	i = a & 2
	if i != 0 {
		goto h
	}
i:
	j = 1
	if a&j == 0 {
		goto j
	}
	if a&16 != 0 {
		f = j
		goto c
	}
	goto a
h:
	p = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+136)))
	if p&4 == 0 {
		goto a
	}
	goto i
j:
	b = 8256
	q = base.B2i32(a&b == b)
	if a&b == b {
		goto k
	}
	g = 4
l:
	if a&b == b {
		f = g
		goto c
	}
	if i != 0 {
		f = g
		goto c
	}
	h = 0
	if a&8 == h {
		d = h
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+144)))
	if r&2 == 0 {
		d = h
		goto b
	}
	f = 5
	goto c
k:
	g = 3
	goto l
}
func Fn16804(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, o, i, p, j, b, q, g, h, r, k, l, n, e, s, d int32
	var f int32
	_ = q
	a = *(*int32)(unsafe.Add(c, uint32(l1)+132))
	if a&4 != 0 {
		goto e
	}
f:
	if l2 != 0 {
		goto g
	}
	k = 1
	if a&8 == 0 {
		e = k
		goto d
	}
	l = *(*int32)(unsafe.Add(c, uint32(l1)+144))
	if l&32 != 0 {
		e = k
		goto d
	}
	n = int32(uint32(l)>>6) & 2
	if n == 0 {
		goto a
	}
	e = n
d:
	if a&2 == 0 {
		d = e
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+136)))
	if s&32 != 0 {
		d = e
		goto b
	}
a:
	d = 0
b:
	return d
c:
	return f
e:
	o = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+140)))
	if o&4 == 0 {
		goto a
	}
	goto f
g:
	i = a & 2
	if i != 0 {
		goto h
	}
i:
	j = 1
	if a&j == 0 {
		goto j
	}
	if a&16 != 0 {
		f = j
		goto c
	}
	goto a
h:
	p = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+136)))
	if p&4 == 0 {
		goto a
	}
	goto i
j:
	b = 8256
	q = base.B2i32(a&b == b)
	if a&b == b {
		goto k
	}
	g = 4
l:
	if a&b == b {
		f = g
		goto c
	}
	if i != 0 {
		f = g
		goto c
	}
	h = 0
	if a&8 == h {
		d = h
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+144)))
	if r&2 == 0 {
		d = h
		goto b
	}
	f = 5
	goto c
k:
	g = 3
	goto l
}
func Fn16808(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, l, e, n, g, o, d, p, h, q, r, i, s, j, t int32
	var k, b int32
	_ = n
	c = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	f = c & 2
	if l2 != 0 {
		goto c
	}
	d = 0
	if f == d {
		b = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	if p&134 != 128 {
		b = d
		goto a
	}
	h = Fn16913(m, l1, 83, -1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	if h < 0 {
		b = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	i = Fn16950(m, r, h)
	a = m.M
	if i == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = base.B2i32(0 < s)
f:
	if j == 0 {
		b = d
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+132)))
	if t&4 == 0 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if k&8 == 0 {
		b = d
		goto a
	}
	b = base.B2i32(k&257 == 0)
a:
	return b
c:
	if f == 0 {
		goto g
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+136)))
	if l&4 == 0 {
		return 0
	}
g:
	if c&1 != 0 {
		goto h
	}
	e = 8256
	n = base.B2i32(c&e == e)
	if c&e == e {
		goto i
	}
	g = 4
j:
	if c&e == e {
		b = g
		goto a
	}
	if f != 0 {
		b = g
		goto a
	}
	if c&8 == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+144)))
	if o&7 == 0 {
		goto b
	}
	return 5
h:
	return int32(uint32(c)>>4) & 1
i:
	g = 3
	goto j
b:
	return 0
d:
	return 0
e:
	j = 0
	goto f
}
func Fn16825(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, l, b, n, o, g, p, h, i, q, r, s, t, d, u, f int32
	var v, w, j, k, x, y, z, A, B, C, D, E, F, G, H, I int32
	var e int32
	c = 0
	l = m.G0
	b = l - 96
	m.G0 = b
	if l0 == c {
		goto d
	}
	h = b + 4
	i = b + 8
	if h != 0 {
		goto e
	}
f:
	if i != 0 {
		goto g
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = Fn15101(m, s, 9203405, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d == 0 {
		e = c
		goto b
	}
	f = Fn14153(m, 4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f == 0 {
		goto i
	}
	j = b + 92
	if j != 0 {
		goto j
	}
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	B = Fn15099(m, z, A, b+16, b+12, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = Fn14148(m, f, b+16, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto c
	}
	Fn15079(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = f
b:
	m.G0 = b + 96
	return e
d:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8987445, 66, 8740719)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 34, 114, g, g)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		e = c
		goto b
	}
a:
	return 0
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	goto f
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	goto h
i:
	Fn15079(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = c
	goto b
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b+88))) = y
	goto k
c:
	Fn15079(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14151(m, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = c
	goto b
}
func Fn17330(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, q, r, e, s, t, j, b, c, k, i, u, l, v, w int32
	var x, y, z, A, n, B, f, o, C, g, p int32
	var D, E int64
	h = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if d == h {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if q == 0 {
		goto f
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if e == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if s == 0 {
		goto g
	}
d:
	base.MemoryCopy(m, l1, l0, int32(88))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = 0
	j = 16
	b = l1 + j
	c = l0 + j
	D = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if k != 0 {
		l = k
		goto e
	}
	i = Fn15125(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if i != 0 {
		l = i
		goto e
	}
	p = 0
h:
	return base.B2i32(p != 0)
f:
	r = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = r + 1
	goto c
g:
	t = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = t + 1
	goto d
a:
	return 0
e:
	v = *(*int32)(unsafe.Add(a, uint32(c)+32))
	w = Fn15144(m, l, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		g = h
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn15554(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+40))
	n = Fn15555(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	if n == 0 {
		g = h
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	o = 1
	if f == 0 {
		g = o
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = C + 1
	g = o
b:
	p = g
	goto h
}
func Fn17584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, c, d, e, b, p, h, i, j, k, l, n, f, q, o, r int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+512))
	if g == 0 {
		if 1073741824 <= uint32(l3) {
			c = l1
			d = l2
			e = l3
			for {
				b = 1073741824
				p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
				h = 1
				Fn17573(m, d, c, b, l0+128, l0+256, l0+384, l0+32, int32(uint32(p)>>(uint(h)%32))&h)
				a = m.M
				i = c + b
				j = d + b
				k = e - b
				if e < b {
					c = i
					d = j
					e = k
					continue
				}
				break
				break
			}
			l = i
			n = j
			f = k
		} else {
			l = l1
			n = l2
			f = l3
		}
		if f != 0 {
			q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			o = 1
			Fn17573(m, n, l, f, l0+128, l0+256, l0+384, l0+32, int32(uint32(q)>>(uint(o)%32))&o)
			a = m.M
		} else {
		}
		return 1
	}
	m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32))(m, l2, l1, l3, l0+128, l0+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return 0
	}
	return 1
}
func Fn17992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, i, c, j, g, k, e, l, n, o, p, q, r, s, t, u int32
	var v, w, f, x, h, y, d int32
	b = 0
	i = m.G0
	c = i - 4096
	m.G0 = c
	if l4 == b {
		d = b
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if j == 0 {
		d = b
		goto b
	}
	if l0 == 0 {
		d = b
		goto b
	}
	if l3 == 0 {
		d = b
		goto b
	}
	if l2 == 0 {
		d = b
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l4)))
	k = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if l1 != k {
		d = b
		goto b
	}
	e = Fn15082(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		d = b
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+32))
	switch n - 1454 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
g:
	Fn15911(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
h:
	Fn15083(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = h
b:
	m.G0 = c + 4096
	return d
a:
	return 0
c:
	if f != 0 {
		h = 1
		goto h
	}
	goto g
f:
	u = Fn17993(m, l0, l2, l3, c, e, l4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15911(m, c, 4096)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = u
	goto c
e:
	r = Fn17993(m, l0, l2, l3, c, e, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15911(m, c, 3072)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = r
	goto c
d:
	o = Fn17993(m, l0, l2, l3, c, e, l4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15911(m, c, 2048)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = o
	goto c
}
func Fn18087(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, n, b, o, e, p, q, r, s, h, t, f, u, i, j, k int32
	var c, v, w, l, x, y, z, A, g int32
	d = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	e = Fn17074(m, b+12, l1, d, d, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e == 0 {
		g = d
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q != 116 {
		goto e
	}
	f = Fn15671(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if f == 0 {
		c = 0
		goto c
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(f)+80))
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = j + 1
	if i < j {
		goto f
	}
	k = i
g:
	c = k
c:
	Fn15665(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		g = d
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = 8
	Fn15759(m, c+l, b+12, b+l, b+4)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z != 0 {
		goto h
	}
d:
	Fn15322(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 0
b:
	m.G0 = b + 16
	return g
a:
	return 0
e:
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8988551, 836, 8459396)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 6, 129, h, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = 0
	goto c
f:
	k = f
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	g = c
	goto b
}
func Fn18763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, d, n, e, f, o, b, p, q, r, s, t, g, u, v int32
	var w, h, x, y, z, A, i, j, B, C, c int32
	k = Fn18753(m, l2, base.B2i32(l1 == 8192))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	d = Fn18754(m, l0, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d <= 0 {
		c = d
		goto b
	}
	if l3 != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	B = Fn18755(m, l0, l4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
b:
	return c
a:
	return 0
d:
	return 0
e:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	b = Fn14379(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	if e == 0 {
		goto c
	}
	if f == 0 {
		goto c
	}
	q = Fn14869(m, e, f, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto h
	}
c:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8981671, 232, 8531434)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 57, 203, g, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14383(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 0
g:
	return 0
h:
	Fn14383(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	x = Fn18753(m, l3, base.B2i32(l1 == 4096))
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		c = h
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn14824(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = j + 1
	if base.B2i32(i < j) == 0 {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3
	goto f
}
func Fn18970(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, b, e, i, f, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, g, x, c int32
	h = m.G0
	d = h - 16
	m.G0 = d
	if l1 != 4 {
		g = 0
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	if b == e {
		c = e
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if i != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+148))
	j = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if j != 0 {
		goto f
	}
	if f != 0 {
		goto d
	}
	c = b
b:
	m.G0 = d + 16
	return c
c:
	Fn17742(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 0
	goto b
e:
	c = b
	goto b
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+48))
	q = Fn17720(m, b, f, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8977557, 448, 8938518)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	Fn15028(m, 57, 158, 8408492, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = b
	goto c
f:
	if f != 0 {
		goto h
	}
i:
	l = Fn17745(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		g = b
		goto c
	}
	c = b
	goto b
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if k&1 == 0 {
		goto d
	}
	goto i
a:
	return 0
g:
	c = b
	goto b
}
func Fn19297(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, b, B, d int32
	c = 0
	if l0 == c {
		d = c
		goto c
	}
	e = Fn15168(m, l0, 9203405)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		b = 23709792
		goto b
	}
	g = Fn15168(m, l0, 9183234)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		b = 23709800
		goto b
	}
	i = Fn15168(m, l0, 9173235)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		b = 23709808
		goto b
	}
	k = Fn15168(m, l0, 9181955)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		b = 23709816
		goto b
	}
	n = Fn15168(m, l0, 9194930)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		b = 23709824
		goto b
	}
	p = Fn15168(m, l0, 9183050)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		b = 23709832
		goto b
	}
	r = Fn15168(m, l0, 9172956)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		b = 23709840
		goto b
	}
	t = Fn15168(m, l0, 9183225)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		b = 23709848
		goto b
	}
	v = Fn15168(m, l0, 9173226)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		b = 23709856
		goto b
	}
	x = Fn15168(m, l0, 9181946)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		b = 23709864
		goto b
	}
	z = Fn15168(m, l0, 9194921)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		d = c
		goto c
	}
	b = 23709872
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	d = B
c:
	return d
a:
	return 0
}
func Fn19495(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, r, c, k, d, e, i, f, s, t, b, j, l, n, o, p int32
	var q, u, v, w, x, y, g int32
	h = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	if l0 == h {
		goto e
	}
	if l1 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		goto b
	}
	d = l1
	e = k
	i = h
	f = h
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if s != 97 {
		b = i
		j = f
		goto d
	}
	t = Fn28015(m, 8894238, e+1)
	a = m.M
	if t != 0 {
		goto g
	}
	if f != 0 {
		goto h
	}
	b = d
	j = d
d:
	l = d + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		d = l
		e = n
		i = b
		f = j
		goto f
	}
	if b == 0 {
		goto b
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+572))
	if p != 0 {
		goto i
	}
	q = o
j:
	u = Fn15996(m, b, q, p)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		g = o
		goto c
	}
b:
	g = 1
c:
	m.G0 = c + 16
	return g
e:
	g = 0
	goto c
h:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8967661, 263, 8614372)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	Fn15028(m, 57, 252, 8909657, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	goto c
g:
	b = i
	j = f
	goto d
i:
	q = l0 + 316
	goto j
a:
	return 0
}
func Fn19621(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, r, c, k, d, e, i, f, s, t, b, j, l, n, o, p int32
	var q, u, v, w, x, y, g int32
	h = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	if l0 == h {
		goto e
	}
	if l1 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		goto b
	}
	d = l1
	e = k
	i = h
	f = h
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if s != 97 {
		b = i
		j = f
		goto d
	}
	t = Fn28015(m, 8894238, e+1)
	a = m.M
	if t != 0 {
		goto g
	}
	if f != 0 {
		goto h
	}
	b = d
	j = d
d:
	l = d + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		d = l
		e = n
		i = b
		f = j
		goto f
	}
	if b == 0 {
		goto b
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	if p != 0 {
		goto i
	}
	q = o
j:
	u = Fn15996(m, b, q, p)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		g = o
		goto c
	}
b:
	g = 1
c:
	m.G0 = c + 16
	return g
e:
	g = 0
	goto c
h:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8967712, 129, 8614402)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	Fn15028(m, 57, 252, 8909657, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	goto c
g:
	b = i
	j = f
	goto d
i:
	q = l0 + 324
	goto j
a:
	return 0
}
func Fn19642(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, i, u, v, f, w, g, x, j, k, y, z, h, A, l int32
	var B, C, D, E, F, G, H, n, d, o, p, q, e, r, s, I int32
	var J, b int32
	_ = J
	t = m.G0
	c = t - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if i != 0 {
		g = i
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = Fn15101(m, u, l0+13, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = f
	if f != 0 {
		g = f
		goto c
	}
	b = 0
b:
	m.G0 = c + 16
	return b
c:
	if g == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	j = 1
	k = int32(uint32(x)>>(uint(j)%32)) & j
e:
	if k != 0 {
		goto f
	}
	l = 1
	if l1 == 0 {
		b = l
		goto b
	}
	B = Fn28022(m, l1)
	a = m.M
	if uint32(B) <= 49 {
		goto g
	}
h:
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8985108, 113, 8824528)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	Fn15028(m, 57, 122, 8560051, c)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		b = 0
		goto b
	}
a:
	return 0
d:
	k = 0
	goto e
f:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8985108, 104, 8824528)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 57, 183, h, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = h
	goto b
i:
	n = l0 + 13
	d = 0
j:
	o = n + d
	p = l1 + d
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if q == 0 {
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(q)
	e = d + 1
	if 49 != e {
		d = e
		goto j
	}
	r = n + e
	s = l1 + e
l:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(I)
	J = Fn28022(m, s)
	a = m.M
	b = l
	goto b
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	D = Fn15168(m, C, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto i
	}
	goto h
k:
	r = o
	s = p
	goto l
}
func Fn19719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, i, j, d, e, k, l, n, f, o, p, q, g, r, s, t int32
	var u, v, w, x, y, z, c, h, A int32
	b = 0
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < b {
		goto d
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	k = e&253 | l6<<1
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(k)
	if l3 != 0 {
		goto e
	}
	if e&4 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if f == 0 {
		goto b
	}
	base.MemoryCopy(m, l0+32, l0, f)
b:
	if l1 != 0 {
		goto f
	}
g:
	y = Fn17607(m, l0, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
c:
	h = c
h:
	A = m.G0
	m.G0 = A + 32
	return h
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	l = Fn17617(m, l0, l3, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
	c = b
	goto c
a:
	return 0
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if o != l2 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		c = b
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	x = w | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(x)
	goto g
i:
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8978933, 94, 8474108)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 57, 105, g, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	goto h
}
func Fn19866(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, p, q, r, s, t, e, f, d, g, u int32
	var v, h, w, i, x, y, z, A, B, C, D int32
	var E, c int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn15906(m, 40, 8990345, 110)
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
		E = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
		return b
	}
b:
	Fn17138(m, b+4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15908(m, y, 8990345, 120)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15910(m, A, B, 8990345, 121)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn15908(m, b, 8990345, 131)
	a = m.M
	D = m.ExcPending
	if D != 0 {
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
func Fn20046(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x int32
	_, _ = s, u
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = d - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b
	if b == 0 {
		goto d
	}
e:
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c != 0 {
		goto f
	}
g:
	if l0 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(g) <= uint32(l1) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(h) <= uint32(l1) {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l1) < uint32(j) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l1
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.T0[c].(func(*base.Module, int32))(m, e)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto g
	}
a:
	return
b:
	o = *(*int32)(unsafe.Add(a, _consts[101]))
	if o != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, _consts[103]))
	m.T0[w].(func(*base.Module, int32))(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if l == 0 {
		goto b
	}
	Fn19923(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	return
i:
	p = *(*int32)(unsafe.Add(a, _consts[102]))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 25704416
	t = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = t - q
	u = 25704452
	v = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = v - 1
	goto j
}
func Fn20050(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, l, f, g, n, o, h, p, q, r, s, i, t, d, e int32
	var u, v, j, w, x, y, z, k int32
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if b&18 != 0 {
		goto e
	}
	j = 514
	if b&j != j {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if w != 1 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	return x
b:
	return k
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&1024 == 0 {
		d = b
		e = c
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = l + c
	if f <= 0 {
		goto f
	}
	g = f
g:
	n = Fn19985(m, l0, g, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if n != 0 {
		k = 0
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto h
	}
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = r + s
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	d = t & -1537
	e = i
c:
	u = d | 16
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(u)
	if e == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	return v
f:
	if b&16 == 0 {
		d = b
		e = c
		goto c
	}
	g = 1
	goto g
d:
	return 0
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryFill(m, p+q, int32(0), h)
	goto i
j:
	return 0
a:
	if b&1 != 0 {
		goto k
	}
	y = Fn19937(m, l0, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	k = y
	goto b
k:
	return 0
}
func Fn20088(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, g, h, p, b, d, q, r, i, s, t, u, c, j int32
	var k, l, v, w, x, n int32
	e = 23768744
	if l0 == 0 {
		b = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if f == 0 {
		goto c
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+144)))
	if uint32(o) <= uint32(l1) {
		goto c
	}
	b = f + l1*40
b:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if d&2 == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if q != 1 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = r
a:
	if l0 != 0 {
		goto g
	}
h:
	return c
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = 25
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = h
	Fn19992(m, g, h)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		b = e
		goto b
	}
e:
	return 0
d:
	if d&16 != 0 {
		goto i
	}
	if d&1 != 0 {
		c = 0
		goto a
	}
	t = Fn20054(m, b, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto e
	}
	c = t
	goto a
i:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d&1024 == 0 {
		c = i
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	c = s + i
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if k == 0 {
		goto j
	}
f:
	w = Fn19983(m, j, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	n = w
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n
	goto h
j:
	l = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if v == l {
		n = l
		goto k
	}
	goto f
	goto f
}
func Fn20102(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, j, k, l, n, o, p, q, g, h, e, c, d, i, r int32
	var s int32
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+152)))
	if int32(uint32(b)>>2)&3 == l1 {
		goto c
	}
	f = 1
	if 2 < uint32(l1) {
		c = f
		d = b
		goto a
	}
	j = int32(*(*int8)(unsafe.Add(a, uint32(l0)+150)))
	if 0 <= j {
		c = f
		d = b
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+151)))
	if k != 1 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l < 10 {
		goto b
	}
	if base.B2i32(b&256 == 0)&base.B2i32(l1 == 2) != 0 {
		goto b
	}
	h = 0
	e = b&-13 | l1<<2
e:
	*(*uint16)(unsafe.Add(a, uint32(l0)+152)) = uint16(e)
	c = h
	d = e
a:
	i = int32(uint32(d)>>2) & 3
	if i != 0 {
		goto f
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+146)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+144)) = uint16(s)
	return c
c:
	c = 0
	d = b
	goto a
d:
	c = 5
	d = b
	goto a
b:
	n = b&65523 | l1<<2
	*(*uint16)(unsafe.Add(a, uint32(l0)+152)) = uint16(n)
	o = Fn19991(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto g
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+152)))
	if l1 == 2 {
		goto h
	}
	g = 0
i:
	h = o
	e = q&-257 | g
	goto e
g:
	return 0
h:
	g = 256
	goto i
f:
	r = i<<2 ^ 12
	*(*uint16)(unsafe.Add(a, uint32(l0)+144)) = uint16(r)
	return c
}
func Fn20149(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var f, q, r, s, t, g, h, i, j, u, d, b, v, w, x, y int32
	var k, z, l, A, n, o, e, B, p, c int32
	f = *(*int32)(unsafe.Add(a, _consts[106]))
	if f != 0 {
		goto d
	}
e:
	s = Fn19928(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		goto c
	}
	g = base.I32_wrap_i64(l1)
	h = 0
	if h < g {
		goto f
	}
	i = h
g:
	j = Fn19932(m, l0, base.I64_extend_i32_u(i))
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if j != 0 {
		c = j
		goto a
	}
c:
	d = 0
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v != 0 {
		c = d
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if w != 0 {
		c = d
		goto a
	}
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(x)
	y = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if 0 < y {
		goto h
	}
i:
	k = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(k)
	z = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = z + 1
	l = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if l == k {
		c = d
		goto a
	}
	Fn19984(m, l, 8397351, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 7
	o = *(*int32)(unsafe.Add(a, uint32(n)+168))
	if o == 0 {
		c = d
		goto a
	}
	e = o
j:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 7
	B = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = B + 1
	p = *(*int32)(unsafe.Add(a, uint32(e)+168))
	if p != 0 {
		e = p
		goto j
	}
	c = d
a:
	return c
d:
	q = m.T0[f].(func(*base.Module, int32) int32)(m, 700)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		goto c
	}
	goto e
b:
	return 0
f:
	i = g
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 1
	goto i
}
func Fn20199(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var r, b, d, s, t, e, u, c, f, g, h, i, j, v, w, x int32
	var k, l, y, n int32
	var o, p, z, q int64
	r = m.G0
	b = r - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 0 < d {
		goto b
	}
	q = l1
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
d:
	t = *(*int32)(unsafe.Add(a, _consts[107]))
	e = m.T0[t].(func(*base.Module, int32, int64) int32)(m, s, q)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[9]))
	if 0 <= e {
		goto e
	}
	if c == 27 {
		goto d
	}
e:
	if e == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = *(*int32)(unsafe.Add(a, _consts[45]))
	if g == 0 {
		goto g
	}
	i = g
h:
	if uint32(c) <= 76 {
		goto i
	}
	j = 0
j:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[46]))))
	w = *(*int32)(unsafe.Add(a, uint32(i)+20))
	x = Fn27883(m, v+24459168, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+16))) = x
	if f != 0 {
		goto k
	}
	k = 9357320
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8794075
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = 44176
	l = 1546
	Fn19918(m, l, 8579304, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = l
m:
	m.G0 = b + 32
	return n
b:
	o = base.I64_extend_i32_u(d)
	p = l1 + o - 1
	z = base.I64_rem_s(p, o)
	q = p - z
	goto c
a:
	return 0
f:
	n = 0
	goto m
g:
	h = 25711880
	*(*int32)(unsafe.Add(a, _consts[45])) = h
	i = h
	goto h
i:
	j = c
	goto j
k:
	k = f
	goto l
}
func Fn20280(m *base.Module, l0 int32) {
	a := m.M
	var i, f, g, j, k, n, b, o, d, p, q, r, s, h, l, t int32
	var c, u, e, v, w, x, y int32
	i = 0
	f = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	if i <= f {
		goto b
	}
c:
	return
b:
	if f != 0 {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	c = *(*int32)(unsafe.Add(a, uint32(t)+72))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if u&32 != 0 {
		goto f
	}
	Fn19977(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	y = 255
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(y)
	goto c
d:
	g = l0 + 120
	j = i
	k = f
h:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	b = *(*int32)(unsafe.Add(a, uint32(n)+72))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if o&32 != 0 {
		goto i
	}
	Fn19977(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	h = s
j:
	l = j + 1
	if l < base.I32_extend8_s(h) {
		g = g + 4
		j = l
		k = h
		goto h
	}
	goto e
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p = *(*int32)(unsafe.Add(a, uint32(d)+144))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int32)(unsafe.Add(a, uint32(d)+128))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = q - 1
	h = k
	goto j
a:
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	v = *(*int32)(unsafe.Add(a, uint32(e)+144))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	w = *(*int32)(unsafe.Add(a, uint32(e)+128))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = w - 1
	goto g
}
func Fn20378(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x int32
	_, _ = r, t
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto e
	}
	Fn20001(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(f) <= uint32(l0) {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(g) <= uint32(l0) {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(l0) < uint32(i) {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l0
b:
	x = m.G0
	m.G0 = x + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	n = *(*int32)(unsafe.Add(a, _consts[101]))
	if n != 0 {
		goto g
	}
h:
	v = *(*int32)(unsafe.Add(a, _consts[103]))
	m.T0[v].(func(*base.Module, int32))(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if k == 0 {
		goto c
	}
	Fn19923(m, b, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l0
	goto b
g:
	o = *(*int32)(unsafe.Add(a, _consts[102]))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 25704416
	s = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = s - p
	t = 25704452
	u = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = u - 1
	goto h
}
func Fn20404(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aC, g, E, b, r, F, s, G, H, h, I, k, J, t, K, L int32
	var u, l, N, O, P, Q, R, S, aD, T, c, U, V, aE, d, v int32
	var W, w, X, Y, i, Z, n, aa, x, ab, ac, y, o, ad, ae, af int32
	var ag, ah, ai, aF, aj, e, z, ak, aG, aH, al, f, A, am, B, an int32
	var ao, j, ap, p, aq, C, ar, as, D, q, at, au, av, aw, ax, aI int32
	var ay, az int32
	var aA, aJ, aB, aK int64
	aC = m.G0
	g = aC - 32
	m.G0 = g
	aA = *(*int64)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if E != 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aB = base.I64_rem_s(aA, base.I64_extend_i32_s(U))
	if aB == 0 {
		goto d
	}
	V = base.I32_wrap_i64(aB)
	if U-V < 9 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = aE + V
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	W = base.I32_extend8_s(v)
	if 0 <= W {
		goto g
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if 0 <= w {
		goto h
	}
	X = w & 255
	Y = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	i = (Y&127 | v<<14) & 2080895
	if 0 <= Y {
		goto i
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	n = (Z&127 | X<<14) & 2080895
	if 0 <= Z {
		goto j
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	x = aa | i<<14
	ab = base.I32_extend8_s(aa)
	if 0 <= ab {
		goto k
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	y = ac&255 | n<<14
	o = n | i<<7
	if 0 <= ac {
		goto l
	}
	ad = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	ae = ad&255 | x<<14
	if 0 <= ad {
		goto m
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	ah = ag&255 | y<<14
	ai = ae & 2080895
	if 0 <= ag {
		goto n
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	aj = 15
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(ah<<8&532709120|(aF|ai<<(uint(aj)%32))) | base.I64_extend_i32_u(int32(uint32(ab)>>3)&aj|o<<4)<<32
	e = 9
a:
	aK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK + base.I64_extend_i32_u(e)
e:
	az = 0
o:
	m.G0 = g + 32
	return az
f:
	b = E + base.I32_wrap_i64(aA)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	F = base.I32_extend8_s(r)
	if 0 <= F {
		goto p
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if 0 <= s {
		goto q
	}
	G = s & 255
	H = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	h = (H&127 | r<<14) & 2080895
	if 0 <= H {
		goto r
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	k = (I&127 | G<<14) & 2080895
	if 0 <= I {
		goto s
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	t = J | h<<14
	K = base.I32_extend8_s(J)
	if 0 <= K {
		goto t
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	u = L&255 | k<<14
	l = k | h<<7
	if 0 <= L {
		goto u
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	O = N&255 | t<<14
	if 0 <= N {
		goto v
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	R = Q&255 | u<<14
	S = O & 2080895
	if 0 <= Q {
		goto w
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	T = 15
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(R<<8&532709120|(aD|S<<(uint(T)%32))) | base.I64_extend_i32_u(int32(uint32(K)>>3)&T|l<<4)<<32
	c = 9
b:
	aJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ + base.I64_extend_i32_u(c)
	goto e
p:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(r)
	c = 1
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(s)&255 | base.I64_extend_i32_u(F)&127<<7
	c = 2
	goto b
r:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(h | G<<7&16256)
	c = 3
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(k | h<<7)
	c = 4
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(t|k<<7) | base.I64_extend_i32_u(int32(uint32(h)>>18))<<32
	c = 5
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(u|t<<7&266354560) | base.I64_extend_i32_u(int32(uint32(l)>>18))<<32
	c = 6
	goto b
v:
	P = 7
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(O&-266354561|u<<(uint(P)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(l)>>11))<<32
	c = P
	goto b
w:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(R&-266354561|S<<7) | base.I64_extend_i32_u(int32(uint32(l)>>4))<<32
	c = 8
	goto b
d:
	z = 0
x:
	ak = Fn20405(m, l0, 1, g+12)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto y
	}
	if ak != 0 {
		az = ak
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	*(*uint8)(unsafe.Add(a, uint32(g+16|z&15))) = uint8(al)
	if al < 0 {
		z = z + 1
		goto x
	}
	f = g + 16
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	am = base.I32_extend8_s(A)
	if 0 <= am {
		goto z
	}
	B = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if 0 <= B {
		goto A
	}
	an = B & 255
	ao = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	j = (ao&127 | A<<14) & 2080895
	if 0 <= ao {
		goto B
	}
	ap = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	p = (ap&127 | an<<14) & 2080895
	if 0 <= ap {
		goto C
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	C = aq | j<<14
	ar = base.I32_extend8_s(aq)
	if 0 <= ar {
		goto D
	}
	as = int32(*(*int8)(unsafe.Add(a, uint32(f)+5)))
	D = as&255 | p<<14
	q = p | j<<7
	if 0 <= as {
		goto E
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(f)+6)))
	au = at&255 | C<<14
	if 0 <= at {
		goto F
	}
	av = int32(*(*int8)(unsafe.Add(a, uint32(f)+7)))
	aw = av&255 | D<<14
	ax = au & 2080895
	if 0 <= av {
		goto G
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	ay = 15
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(aw<<8&532709120|(aI|ax<<(uint(ay)%32))) | base.I64_extend_i32_u(int32(uint32(ar)>>3)&ay|q<<4)<<32
c:
	goto e
g:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(v)
	e = 1
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(w)&255 | base.I64_extend_i32_u(W)&127<<7
	e = 2
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(i | X<<7&16256)
	e = 3
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(n | i<<7)
	e = 4
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(x|n<<7) | base.I64_extend_i32_u(int32(uint32(i)>>18))<<32
	e = 5
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(y|x<<7&266354560) | base.I64_extend_i32_u(int32(uint32(o)>>18))<<32
	e = 6
	goto a
m:
	af = 7
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(ae&-266354561|y<<(uint(af)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(o)>>11))<<32
	e = af
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(ah&-266354561|ai<<7) | base.I64_extend_i32_u(int32(uint32(o)>>4))<<32
	e = 8
	goto a
y:
	return 0
z:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(A)
	goto c
A:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(B)&255 | base.I64_extend_i32_u(am)&127<<7
	goto c
B:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(j | an<<7&16256)
	goto c
C:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(p | j<<7)
	goto c
D:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(C|p<<7) | base.I64_extend_i32_u(int32(uint32(j)>>18))<<32
	goto c
E:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(D|C<<7&266354560) | base.I64_extend_i32_u(int32(uint32(q)>>18))<<32
	goto c
F:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(au&-266354561|D<<7&266354560) | base.I64_extend_i32_u(int32(uint32(q)>>11))<<32
	goto c
G:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(aw&-266354561|ax<<7) | base.I64_extend_i32_u(int32(uint32(q)>>4))<<32
	goto c
}
func Fn20430(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, d, e, b, f, q, g, h, r, c, i, s, j, k, l, t int32
	var u, v, n, w, x, o, y int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(p)+21)))
	if l2 < d {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+(l2-d)<<2)+16))
	o = -1
	Fn20062(m, l1, x, o, 1, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
e:
	e = 23768744
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		c = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if f == 0 {
		goto c
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+144)))
	if uint32(q) <= uint32(l2) {
		goto c
	}
	c = f + l2*40
b:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if i&8192 != 0 {
		goto f
	}
g:
	if b != 0 {
		goto h
	}
i:
	Fn20073(m, l1, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = 25
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = h
	Fn19992(m, g, h)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = e
		goto b
	}
a:
	return 0
f:
	s = i&40959 | 16384
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(s)
	goto g
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if k == 0 {
		goto j
	}
d:
	u = Fn19983(m, j, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = u
k:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	goto i
j:
	l = 0
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if t == l {
		n = l
		goto k
	}
	goto d
	goto d
}
func Fn20434(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, c, x int32
	_, _ = r, t
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(f) <= uint32(l0) {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(g) <= uint32(l0) {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(l0) < uint32(i) {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l0
	c = 0
a:
	x = m.G0
	m.G0 = x + 32
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = *(*int32)(unsafe.Add(a, _consts[101]))
	if n != 0 {
		goto g
	}
h:
	v = *(*int32)(unsafe.Add(a, _consts[103]))
	m.T0[v].(func(*base.Module, int32))(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = 0
	goto a
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if k == 0 {
		goto c
	}
	Fn19923(m, b, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = 0
	goto a
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l0
	c = 0
	goto a
b:
	return 0
g:
	o = *(*int32)(unsafe.Add(a, _consts[102]))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = 25704416
	s = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = s - p
	t = 25704452
	u = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = u - 1
	goto h
}
func Fn20586(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, c, d, g, k, l, n, o, h, e, p, q, r, s, t int32
	var u, v, i, f, w, x, y, z int32
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+5)))
	if j&320 != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if b == 0 {
		goto a
	}
	c = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if k != 169 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if t <= c {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	v = *(*int32)(unsafe.Add(a, uint32(u+c*24)))
	if v != l1 {
		goto a
	}
	i = 0
	f = Fn20565(m, g, l1, i, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	x = Fn20582(m, d, 14129, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(z+c*24))) = f
a:
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if l <= c {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	o = *(*int32)(unsafe.Add(a, uint32(n+c*20)+4))
	if o != l1 {
		goto a
	}
	h = 0
	e = Fn20565(m, g, l1, h, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	q = Fn20582(m, d, 14129, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(s+c*20)+4)) = e
	return 0
b:
	return 0
}
func Fn20674(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, j, g, k, l, n, c, d, o, p, q, r, h, s, e, t int32
	var i, u, v, w, f int32
	_ = u
	if l1 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if j <= b {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = b + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = n + b*20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(c))) = 118
	d = b
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if p == 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if t <= e {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = e + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	f = w + e*20
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967382
	goto c
d:
	g = 0
	k = Fn20127(m, l0, 118, g, 1, g)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = k
		goto e
	}
a:
	return
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if d < 0 {
		goto i
	}
	h = d
j:
	Fn20118(m, l0, q+h*20, l1, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto g
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	h = r - 1
	goto j
h:
	i = 1
	u = Fn20127(m, l0, 86, i, i, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
}
func Fn20820(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, b, I, h, J, v, l, w, n, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, x, ab, o, ac, ad, e, y int32
	var c, ae, i, af, z, p, A, q, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, au, av, B, aw, r, ax, ay, f, az, aA int32
	var aB, aC, d, aD, j, aE, C, s, D, t, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, E, aV, u, aW, aX, g int32
	var F, G, k int32
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = H
b:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	h = I
w:
	switch h - 139 {
	case 0:
		goto x
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto e
	case 29:
		goto y
	case 31:
		goto z
	case 33:
		goto A
	case 38:
		goto i
	case 39:
		goto B
	default:
	}
	if h == 36 {
		goto C
	}
e:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+5)))
	if Z&1056 != 0 {
		goto D
	}
	if h == 176 {
		goto E
	}
F:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	o = ab
j:
	e = base.I32_extend8_s(o)
k:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y != 0 {
		goto G
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if az&16 != 0 {
		goto H
	}
	if e != 0 {
		k = e
		goto f
	}
	return 1
C:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = Fn20481(m, ac, 0)
	a = m.M
	e = base.I32_extend8_s(ad)
	goto k
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(X+8)))
	b = Y
	goto b
A:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if W != 88 {
		goto e
	}
	goto i
B:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	T = *(*int32)(unsafe.Add(a, uint32(S)+20))
	U = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<4+8)))
	b = V
	goto b
x:
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P+8)))
	b = Q
	goto b
l:
	w = 68
	n = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	if n < 0 {
		o = w
		goto j
	}
	K = int32(*(*int16)(unsafe.Add(a, uint32(l)+34)))
	if K <= n {
		o = w
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)+4))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+n*12)+5)))
	e = base.I32_extend8_s(N)
	goto k
z:
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if v == 0 {
		goto e
	}
	l = v
	goto l
y:
	J = *(*int32)(unsafe.Add(a, uint32(b)+44))
	l = J
	goto l
D:
	aa = *(*int32)(unsafe.Add(a, uint32(b+12)))
	b = aa
	goto b
E:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if x != 176 {
		h = x
		goto w
	}
	goto F
a:
	return base.B2i32(66 < l1)
f:
	if k < 66 {
		goto I
	}
	if k != 66 {
		goto a
	}
	return base.B2i32(l1 == 66)
m:
	if f < 65 {
		goto J
	}
	G = f
K:
	k = G | 64
	goto f
G:
	c = y
c:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	i = ae
L:
	switch i - 139 {
	case 0:
		goto M
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto g
	case 29:
		goto N
	case 31:
		goto O
	case 33:
		goto P
	case 38:
		goto n
	case 39:
		goto Q
	default:
	}
	if i == 36 {
		goto R
	}
g:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c)+5)))
	if au&1056 != 0 {
		goto S
	}
	if i == 176 {
		goto T
	}
U:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	r = aw
o:
	f = base.I32_extend8_s(r)
p:
	if e < 65 {
		goto m
	}
	if f < 65 {
		goto m
	}
	if 66 < uint32(e) {
		goto a
	}
	if 66 < uint32(f) {
		goto a
	}
	return 1
R:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = Fn20481(m, ax, 0)
	a = m.M
	f = base.I32_extend8_s(ay)
	goto p
n:
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	at = *(*int32)(unsafe.Add(a, uint32(as+8)))
	c = at
	goto c
P:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ar != 88 {
		goto g
	}
	goto n
Q:
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(am)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+20))
	ap = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	aq = *(*int32)(unsafe.Add(a, uint32(ao+ap<<4+8)))
	c = aq
	goto c
M:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	al = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	c = al
	goto c
q:
	A = 68
	q = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if q < 0 {
		r = A
		goto o
	}
	ag = int32(*(*int16)(unsafe.Add(a, uint32(p)+34)))
	if ag <= q {
		r = A
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+q*12)+5)))
	f = base.I32_extend8_s(ai)
	goto p
O:
	z = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if z == 0 {
		goto g
	}
	p = z
	goto q
N:
	af = *(*int32)(unsafe.Add(a, uint32(c)+44))
	p = af
	goto q
S:
	av = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c = av
	goto c
T:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if B != 176 {
		i = B
		goto L
	}
	goto U
H:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	d = aC
d:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	j = aD
V:
	switch j - 139 {
	case 0:
		goto W
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto h
	case 29:
		goto X
	case 31:
		goto Y
	case 33:
		goto Z
	case 38:
		goto r
	case 39:
		goto aa
	default:
	}
	if j == 36 {
		goto ab
	}
h:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+5)))
	if aT&1056 != 0 {
		goto ac
	}
	if j == 176 {
		goto ad
	}
ae:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	u = aV
s:
	g = base.I32_extend8_s(u)
t:
	if e < 65 {
		goto u
	}
	if g < 65 {
		goto u
	}
	if 66 < uint32(e) {
		goto a
	}
	if 66 < uint32(g) {
		goto a
	}
	return 1
ab:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aX = Fn20481(m, aW, 0)
	a = m.M
	g = base.I32_extend8_s(aX)
	goto t
r:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	d = aS
	goto d
Z:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aQ != 88 {
		goto h
	}
	goto r
aa:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	aO = int32(*(*int16)(unsafe.Add(a, uint32(d)+32)))
	aP = *(*int32)(unsafe.Add(a, uint32(aN+aO<<4+8)))
	d = aP
	goto d
W:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	d = aK
	goto d
v:
	D = 68
	t = int32(*(*int16)(unsafe.Add(a, uint32(d)+32)))
	if t < 0 {
		u = D
		goto s
	}
	aF = int32(*(*int16)(unsafe.Add(a, uint32(s)+34)))
	if aF <= t {
		u = D
		goto s
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+t*12)+5)))
	g = base.I32_extend8_s(aH)
	goto t
Y:
	C = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if C == 0 {
		goto h
	}
	s = C
	goto v
X:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+44))
	s = aE
	goto v
ac:
	aU = *(*int32)(unsafe.Add(a, uint32(d+12)))
	d = aU
	goto d
ad:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if E != 176 {
		j = E
		goto V
	}
	goto ae
u:
	if g < 65 {
		goto af
	}
	F = g
ag:
	k = F | 64
	goto f
af:
	F = e
	goto ag
J:
	G = e
	goto K
I:
	return 1
}
func Fn20854(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w int32
	_, _ = q, s
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(e) <= uint32(l0) {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(f) <= uint32(l0) {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(l0) < uint32(h) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l0
a:
	w = m.G0
	m.G0 = w + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = *(*int32)(unsafe.Add(a, _consts[101]))
	if l != 0 {
		goto g
	}
h:
	u = *(*int32)(unsafe.Add(a, _consts[103]))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if j == 0 {
		goto c
	}
	Fn19923(m, b, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l0
	goto a
b:
	return
g:
	n = *(*int32)(unsafe.Add(a, _consts[102]))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = 25704416
	r = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = r - o
	s = 25704452
	t = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = t - 1
	goto h
}
func Fn20982(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, o, p, q, r, d, s int32
	var t, u, v, c, w, x, y int32
	_ = t
	e = m.G0
	b = e - 128
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+35)))
	if f != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if i&16 != 0 {
		goto e
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	s = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(s)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 26
	t = Fn20468(m, l1, d, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn20469(m, b, l1, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = 74
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(w)
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	y = x | 2048
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(y)
b:
	m.G0 = b + 128
	return
d:
	Fn20064(m, l0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto b
	}
a:
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+38)))
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn20062(m, l0, l, n, 0, 14054)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	goto b
c:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn20062(m, l0, p, q, 0, -1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, k, e, l, n, d, b, o, f, g, h, c int32
	var i, p, q int64
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 2 < j {
		c = 1
		goto a
	}
	k = Fn28022(m, l1)
	a = m.M
	e = 7
	l = Fn19928(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		c = e
		goto a
	}
	d = k + 1
	i = base.I64_extend_i32_u(d) + 48
	b = Fn19930(m, i)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if b == 0 {
		c = e
		goto a
	}
	f = base.I32_wrap_i64(i)
	if f != 0 {
		goto c
	}
d:
	g = b + 48
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	if h == 0 {
		goto g
	}
h:
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14173
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14174
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14175
	c = 0
a:
	return c
b:
	return 0
c:
	base.MemoryFill(m, b, int32(0), f)
	goto d
e:
	base.MemoryCopy(m, g, l1, d)
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b
	goto h
}
func Fn21243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, e, c, k, l, f, g, n, d, o, p, q, r, s, h int32
	var t, u, v, w, x, y, z, A, B, C, i int32
	var D, E int64
	_, _ = x, z
	j = m.G0
	b = j - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	c = Fn19948(m, 9262165, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	f = 0
	g = Fn19971(m, l, c, -1, 128, f, b+12, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	h = g
d:
	t = *(*int32)(unsafe.Add(a, _consts[101]))
	if t != 0 {
		goto e
	}
f:
	B = *(*int32)(unsafe.Add(a, _consts[103]))
	m.T0[B].(func(*base.Module, int32))(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = h
g:
	m.G0 = b + 16
	return i
a:
	return 0
b:
	i = 7
	goto g
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = Fn19972(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 100 {
		goto h
	}
i:
	r = Fn19978(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = r
	goto d
h:
	E = Fn19973(m, d, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = E
	goto i
e:
	u = *(*int32)(unsafe.Add(a, _consts[102]))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 25704416
	y = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = y - v
	z = 25704452
	A = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = A - 1
	goto f
}
func Fn21404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, b, v, l, w, g, n, o, c, d, h, x, p, q, r, s int32
	var y, z, A, B, t, i, e, C, D, E, F, G, f, H, I, j int32
	var J, K, L, N, k int32
	u = m.G0
	b = u - 272
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = v | 8192
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l
	w = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	if w != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn12011(m, G, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if f != -1 {
		j = f
		goto d
	}
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	if I != 48 {
		j = f
		goto d
	}
	k = 27
e:
	m.G0 = b + 272
	return k
d:
	if j != -1 {
		k = 0
		goto e
	}
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	K = Fn22183(m, J, b+16, 256)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	Fn21514(m, l0, 8570408, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = 7
	goto e
f:
	g = b + 16
	n = 0
	o = 16392
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(n)
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		goto b
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c)+84)))
	if d == 0 {
		goto g
	}
	h = d << 1
h:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(h+(c+84)))))
	if o == x {
		goto b
	}
	p = h - 2
	if p != 0 {
		h = p
		goto h
	}
	if 14 < uint32(d) {
		goto b
	}
	q = d
i:
	r = 1
	*(*uint16)(unsafe.Add(a, uint32(c+q<<(uint(r)%32))+86)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	s = d + r
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(s)
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(s)
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, y, 0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	t = b + 16
	i = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	if i == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	if e == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if C != 764702 {
		goto c
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(e)+84)))
	if uint32(D) < uint32(i) {
		goto c
	}
	E = i - 1
	*(*uint16)(unsafe.Add(a, uint32(e)+84)) = uint16(E)
c:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = F
	goto d
g:
	q = n
	goto i
a:
	return 0
}
func Fn21449(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, e, f, c, k, l, n, g, o, p, q, h, r int32
	var s, t, i, d int64
	j = m.G0
	b = j - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = e + l1<<4
	c = l0 + 1056
	Fn22200(m, c)
	a = m.M
	s = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f+232))) = s
	t = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(f+224))) = t
	i = *(*int64)(unsafe.Add(a, uint32(l0)+952))
	if i <= 0 {
		goto b
	}
	d = i
c:
	*(*int64)(unsafe.Add(a, uint32(e)+256)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k != 0 {
		goto d
	}
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if n&8 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if g != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, _consts[108]))
	if q <= 0 {
		goto a
	}
g:
	if l1 != 0 {
		goto h
	}
	h = 9357320
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Fn21522(m, l0, 8654586, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto j
	}
a:
	m.G0 = b + 16
	return
b:
	d = 2000
	goto c
d:
	Fn21722(m, l0, 11, d, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto e
	}
j:
	return
f:
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if o <= 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[108]))
	if 0 < p {
		goto g
	}
	goto a
h:
	h = 8400366
	goto i
}
func Fn21643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, g, h, b, i, j, d, f, k, l int32
	var c int64
	if l0 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto b
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i & -5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l0
	if l1 != 0 {
		goto d
	}
e:
	return 0
a:
	return 43
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.T0[e].(func(*base.Module, int32))(m, g)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto c
	}
f:
	return 0
d:
	if l2 == -1 {
		goto g
	}
	d = l2
h:
	f = Fn22180(m, l1, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	if f == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 14689
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 14690
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 14691
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = base.I64_extend_i32_u(d)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l | 4
	goto e
g:
	j = Fn28022(m, l1)
	a = m.M
	d = j
	goto h
i:
	return 27
}
func Fn21823(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, i, d, e, j, k, l, f, n, g, o, p, q, r int32
	var s, t int32
	h = m.G0
	b = h - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if c != 0 {
		goto c
	}
	d = 9357320
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	e = Fn21784(m, l0, l1, 8569500, b+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if e == 0 {
		goto e
	}
f:
	m.G0 = b + 32
	return e
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	d = i
	goto d
b:
	return 0
e:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+155)))
	l = k & 254
	*(*uint8)(unsafe.Add(a, uint32(l1)+155)) = uint8(l)
	if l0 == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if f == 3 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if n&8 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if g != 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, _consts[109]))
	if q <= 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9060547
	r = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	Fn21526(m, l0, 9006936, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	t = 3
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(t)
	goto f
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if o <= 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[109]))
	if 0 < p {
		goto h
	}
	goto a
	goto a
}
func Fn21856(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var q, x, ag, y, z, r, f, g, A, B, C, d, h, D, E, F int32
	var ah, G, H, ai, i, I, j, J, k, aj, K, ak, L, al, N, am int32
	var s, O, P, t, u, Q, an, R, S, ao, c, l, T, ap, U, n int32
	var V, aq, W, o, ar, b, v, e, X, as, p, at, Y, Z int32
	var aa, ab, ac, ad, w, ae, af int64
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	q = l0
	x = l1
i:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if ag == -1 {
		goto j
	}
	aa = 2147483647
	if uint64(aa) <= uint64(l2) {
		goto k
	}
	ab = l2
l:
	if 0 < l2 {
		goto m
	}
	ac = l2 >> 63
n:
	z = base.I32_wrap_i64(ac)
	r = 0
	if l1 == r {
		goto c
	}
	f = l0
	g = 1
o:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 <= A {
		goto p
	}
	if uint32(g) < uint32(l1) {
		goto d
	}
c:
	ao = Fn12033(m, l0, l1, z)
	a = m.M
	c = ao
e:
	if c <= 0 {
		goto q
	}
	l = l0
	T = l1
r:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if ap == -1 {
		goto f
	}
	U = l + 6
	n = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if n&12288 == 0 {
		goto f
	}
	if n&4096 != 0 {
		goto s
	}
	V = int32(uint32(n)>>13) & 1
t:
	aq = n | V
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(aq)
f:
	W = T - 1
	if W != 0 {
		l = l + 8
		T = W
		goto r
	}
	return c
q:
	at = *(*int32)(unsafe.Add(a, _consts[9]))
	if at != 27 {
		goto u
	}
	Y = 0
v:
	if c == -1 {
		goto w
	}
	Z = c
x:
	return Z
a:
	o = 0
	ar = m.G0
	b = ar - 16
	m.G0 = b
	if l2 == 0 {
		p = o
		goto b
	}
	if l2 < 0 {
		goto y
	}
	if b == 0 {
		v = o
		goto g
	}
	if l2 < 0 {
		v = o
		goto g
	}
	if l2 != 0 {
		goto z
	}
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(b))) = af
A:
	v = b
g:
	e = 0
	X = Fn12034(m, e, e, e, e, v)
	a = m.M
	if X == e {
		p = o
		goto b
	}
	as = *(*int32)(unsafe.Add(a, _consts[9]))
	p = 0 - (base.B2i32(X != -1) | base.B2i32(as != 27))
b:
	m.G0 = b + 16
	return p
j:
	y = x - 1
	if y != 0 {
		q = q + 8
		x = y
		goto i
	}
	goto a
k:
	ab = aa
	goto l
m:
	ac = ab
	goto n
d:
	f = f + 8
	g = g + 1
	goto o
h:
	if B == C {
		goto c
	}
	d = Fn28044(m, l1<<3)
	a = m.M
	if d != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 48
	c = -1
	goto e
p:
	B = Fn12040(m, A)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(l1) <= uint32(g) {
		goto h
	}
	if B != C {
		goto h
	}
	goto d
B:
	h = 0
	D = l1
C:
	E = h + d
	ad = *(*int64)(unsafe.Add(a, uint32(l0+h)))
	*(*int64)(unsafe.Add(a, uint32(E))) = ad
	F = base.I32_wrap_i64(ad)
	if 0 <= F {
		goto D
	}
E:
	G = D - 1
	if G != 0 {
		h = h + 8
		D = G
		goto C
	}
	H = l1 & 3
	ai = Fn12033(m, d, l1, z)
	a = m.M
	if 4 <= uint32(l1) {
		goto F
	}
	O = r
G:
	P = O<<3 | 6
	t = d + P
	u = l0 + P
	Q = H
H:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(an)
	R = 8
	S = Q - 1
	if S != 0 {
		t = t + R
		u = u + R
		Q = S
		goto H
	}
I:
	Fn28045(m, d)
	a = m.M
	c = ai
	goto e
D:
	ah = Fn12040(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E))) = ah
	goto E
F:
	i = 0
	I = r
J:
	j = l0 + i
	J = 6
	k = i + d
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(k+J))))
	*(*uint16)(unsafe.Add(a, uint32(j+J))) = uint16(aj)
	K = 14
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(k+K))))
	*(*uint16)(unsafe.Add(a, uint32(j+K))) = uint16(ak)
	L = 22
	al = int32(*(*uint16)(unsafe.Add(a, uint32(k+L))))
	*(*uint16)(unsafe.Add(a, uint32(j+L))) = uint16(al)
	N = 30
	am = int32(*(*uint16)(unsafe.Add(a, uint32(k+N))))
	*(*uint16)(unsafe.Add(a, uint32(j+N))) = uint16(am)
	s = I + 4
	if l1&-4 != s {
		i = i + 32
		I = s
		goto J
	}
	if H == 0 {
		goto I
	}
	O = s
	goto G
s:
	V = 3
	goto t
y:
	*(*int32)(unsafe.Add(a, _consts[9])) = 28
	p = -1
	goto b
z:
	w = 1000
	ae = base.I64_div_u_s(l2, w)
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = (l2 - ae*w) * w
	goto A
u:
	Y = c
	goto v
w:
	Z = Y
	goto x
}
func Fn21872(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, d, k, l, f, n, g, o, p, q, r, h, s, t, u, i int32
	var c, e, v, w, x, b int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if j&1 != 0 {
		b = 23
		goto a
	}
	d = 0
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+204)))
	if k&1 != 0 {
		b = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l == 0 {
		b = d
		goto a
	}
	f = l1 + 16
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if n&8 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if g != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[111]))
	if q <= 0 {
		goto b
	}
f:
	Fn21524(m, l0, 8740084, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
b:
	h = Fn21874(m, l1, l0, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if h == 0 {
		b = d
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	u = t | 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(u)
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i != 0 {
		goto g
	}
d:
	b = h
a:
	return b
e:
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if o <= 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[111]))
	if 0 < p {
		goto f
	}
	goto b
c:
	return 0
g:
	c = i
h:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn21972(m, c+4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[112]))
	m.T0[w].(func(*base.Module, int32))(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	if e != 0 {
		c = e
		goto h
	}
	goto d
	goto d
}
func Fn21903(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, d, c, o, p, q, r, s, t, e int32
	var u, v, w, x, y, f, z, g int32
	var A int64
	h = *(*int32)(unsafe.Add(a, _consts[113]))
	b = m.T0[h].(func(*base.Module, int32, int32) int32)(m, 1, 16)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = 23807788
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	n = l & 223
	*(*uint8)(unsafe.Add(a, uint32(l0)+279)) = uint8(n)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = b
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+20))
	A = m.T0[v].(func(*base.Module, int32, int32) int64)(m, l0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1029)))
	if x&64 == 0 {
		goto g
	}
c:
	f = Fn21900(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f != 0 {
		g = f
		goto h
	}
b:
	g = 0
h:
	return g
a:
	return 0
d:
	j = *(*int32)(unsafe.Add(a, _consts[112]))
	m.T0[j].(func(*base.Module, int32))(m, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 27
e:
	c = d
i:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = o
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.T0[q].(func(*base.Module, int32, int32))(m, l0, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[112]))
	m.T0[s].(func(*base.Module, int32))(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if e != 0 {
		c = e
		goto i
	}
	goto f
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2077)))
	if y&32 == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn21993(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, l, c, n, h, e, s, f, i, t, o, u, g, j, v, p int32
	var q, k, r, d int32
	b = 0
	if l1 == b {
		d = b
		goto a
	}
	if l2 == 0 {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == c {
		d = b
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(n) < uint32(c) {
		goto d
	}
	h = c
e:
	e = h + 1
	if uint32(e) < uint32(c) {
		goto f
	}
b:
	if e == 0 {
		d = b
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = u
	j = 0
g:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if v == 0 {
		q = g
		k = j
		goto c
	}
	p = j + 1
	if e != p {
		g = g + 4
		j = p
		goto g
	}
	return 0
a:
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l + r
	*(*int32)(unsafe.Add(a, uint32(q))) = l1
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	d = r
	goto a
d:
	h = n
	goto e
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = s + h<<2 + 4
	i = e
h:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if t == 0 {
		q = f
		k = i
		goto c
	}
	o = i + 1
	if c != o {
		f = f + 4
		i = o
		goto h
	}
	goto b
	goto b
}
func Fn22003(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, b, c, o, p, q, P, r, s, t, Q, R, e, u, v, S int32
	var f, g, w, T, x, h, y, U, V, W, X, Y, Z, aa, d, z int32
	var A, B, ab, C, D, E, ac, ad, i, F, G, ae, j, k, H, af int32
	var I, l, J, ag, ah, n, ai, aj, K int32
	var L, N int64
	O = m.G0
	b = O - 16
	m.G0 = b
	L = *(*int64)(unsafe.Add(a, uint32(l0)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+1880)) = L
	if L == 0 {
		goto d
	}
e:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2077)))
	if U&4 != 0 {
		goto f
	}
g:
	N = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	if N != 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, _consts[114]))
	d = l0 + 780
	z = 40
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[115]))))
	D = C & z
	E = *(*int32)(unsafe.Add(a, uint32(B+D<<2)))
	if E == A {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = D
	F = E
	G = A
j:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i+ac))))
	if ae == z {
		l = F
		goto a
	}
	j = 0
	k = (i + 1) & C
	H = *(*int32)(unsafe.Add(a, uint32(B+k<<2)))
	if H == j {
		l = j
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k+ad))))
	I = G + 1
	if uint32(I&255) <= uint32(af) {
		i = k
		F = H
		G = I
		goto j
	}
	l = j
a:
	J = l
k:
	ag = m.T0[aa].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	n = ag
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+1876)) = n
	if n == 0 {
		K = 27
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = ai | 1536
n:
	K = 0
m:
	m.G0 = b + 16
	return K
o:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = aj & -513
	goto n
d:
	c = l0 + 780
	o = 40
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+62)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[115]))))
	s = r & o
	t = *(*int32)(unsafe.Add(a, uint32(q+s<<2)))
	if t == p {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = s
	u = t
	v = p
q:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e+Q))))
	if S == o {
		h = u
		goto c
	}
	f = 0
	g = (e + 1) & r
	w = *(*int32)(unsafe.Add(a, uint32(q+g<<2)))
	if w == f {
		h = f
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g+R))))
	x = v + 1
	if uint32(x&255) <= uint32(T) {
		e = g
		u = w
		v = x
		goto q
	}
	h = f
c:
	y = h
r:
	if y == 0 {
		goto o
	}
	goto e
p:
	y = 0
	goto r
f:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+1876))
	W = *(*int32)(unsafe.Add(a, _consts[112]))
	m.T0[W].(func(*base.Module, int32))(m, V)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		goto g
	}
b:
	return 0
h:
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	Y = Fn21687(m, 9227037, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	n = Y
	goto l
i:
	J = 0
	goto k
}
func Fn22098(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, k, b, d, h, l, n, c, e, o, p, i, q, r, s, t int32
	var u, v, j, w, x, f int32
	g = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l2 < g {
		f = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = *(*int32)(unsafe.Add(a, uint32(h)+32))
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = *(*int32)(unsafe.Add(a, uint32(h)+36))
	e = Fn21373(m, n, c, l1, l2, b+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if c == 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1032)))
	if p&8 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+2024))
	if i != 0 {
		goto d
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	Fn21519(m, c, d, 8428620, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = v & -16
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	if e != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = x
b:
	m.G0 = b + 16
	return f
c:
	return 0
d:
	q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if q <= 0 {
		goto a
	}
	goto e
f:
	j = -1
	if e != 81 {
		f = j
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = w | 10
	f = j
	goto b
}
func Fn22193(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, f, g, h, i, j, k, c, l, n, d int32
	var e, o, r, p int64
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = q
c:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if base.B2i32(f != 32)&base.B2i32(f != 9) == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	h = 8
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32((i-58)&255) < 246 {
		d = h
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[116]))))
	if j == 0 {
		d = h
		goto a
	}
	k = j
	c = b + 1
	e = 0
e:
	o = base.I64_extend_i32_u(k) & 15
	r = base.I64_div_u_s(o^9223372036854775806, int64(10))
	if r < e {
		goto f
	}
	p = e*10 + o
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 246 <= uint32((l-58)&255) {
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l1))) = p
	d = 0
a:
	return d
d:
	g = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	b = g
	goto c
f:
	return 7
g:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[116]))))
	if n != 0 {
		k = n
		c = c + 1
		e = p
		goto e
	}
	goto b
	goto b
}
func Fn22263(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, d, k, e, b, l, n, o, p, c, q, r, s, t, u, f int32
	var g, v, h, w, x, i, y, z int32
	_, _ = r, y
	j = *(*int32)(unsafe.Add(a, uint32(l0)+792))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+804))
	if d != 0 {
		goto d
	}
e:
	if uint32(l1) <= uint32(j) {
		goto f
	}
g:
	r = Fn22261(m, l0, l1, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn22242(m, l0, 8507405)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
d:
	Fn22247(m, l0, d)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+804)) = 0
		goto e
	}
a:
	return 0
b:
	i = 0
	y = Fn22261(m, l0, i, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 1
h:
	Fn22254(m, l0, c, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if l1 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	g = 768
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if v&32 != 0 {
		goto i
	}
	h = base.B2i32(f&2048 == 0)
j:
	if h == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	x = Fn13342(m, w, c, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = x
c:
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+808)) = l1
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+800)) = uint8(e)
	b = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	*(*uint8)(unsafe.Add(a, uint32(l0)+799)) = uint8(b)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*uint8)(unsafe.Add(a, uint32(l0)+812)) = uint8(l)
	n = int32(uint32(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l0)+798)) = uint8(n)
	o = int32(uint32(b) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(l0)+797)) = uint8(o)
	p = int32(uint32(b) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l0)+796)) = uint8(p)
	if l1 == e {
		goto k
	}
	c = Fn22252(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+804)) = c
	if c != 0 {
		goto h
	}
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+804)) = 0
	goto b
i:
	h = base.B2i32(f&g != g)
	goto j
}
func Fn22605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, d, e, t, i, j, k, l, n, o, p, b, c, q, u int32
	var r, v, f, w, x, y, z, A, B, s int32
	g = l3 & 7
	if g != 0 {
		h = g
		d = l1
		e = l2
		for {
			t = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(t)
			i = 1
			j = e + i
			k = d + 4
			l = h - i
			if l != 0 {
				h = l
				d = k
				e = j
				continue
			}
			break
			break
		}
		n = k
		o = j
		p = l3 & -8
	} else {
		n = l1
		o = l2
		p = l3
	}
	if 7 <= uint32(l3-1) {
		b = n
		c = o
		q = p
		for {
			u = *(*int32)(unsafe.Add(a, uint32(b)))
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(u)
			r = 4
			v = *(*int32)(unsafe.Add(a, uint32(b+r)))
			*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(v)
			f = 8
			w = *(*int32)(unsafe.Add(a, uint32(b+f)))
			*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(w)
			x = *(*int32)(unsafe.Add(a, uint32(b+12)))
			*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(x)
			y = *(*int32)(unsafe.Add(a, uint32(b+16)))
			*(*uint8)(unsafe.Add(a, uint32(c+r))) = uint8(y)
			z = *(*int32)(unsafe.Add(a, uint32(b+20)))
			*(*uint8)(unsafe.Add(a, uint32(c+5))) = uint8(z)
			A = *(*int32)(unsafe.Add(a, uint32(b+24)))
			*(*uint8)(unsafe.Add(a, uint32(c+6))) = uint8(A)
			B = *(*int32)(unsafe.Add(a, uint32(b+28)))
			*(*uint8)(unsafe.Add(a, uint32(c+7))) = uint8(B)
			s = q - f
			if s != 0 {
				b = b + 32
				c = c + f
				q = s
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, d, e, u, i, j, k, l, n, o, b, c, p, v, q int32
	var w, f, x, r, y, s, z, A, B, C, t int32
	g = l3 & 7
	if g != 0 {
		h = g
		d = l1
		e = l2
		for {
			u = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(u)
			i = e + 2
			j = d + 4
			k = h - 1
			if k != 0 {
				h = k
				d = j
				e = i
				continue
			}
			break
			break
		}
		l = j
		n = i
		o = l3 & -8
	} else {
		l = l1
		n = l2
		o = l3
	}
	if 7 <= uint32(l3-1) {
		b = l
		c = n
		p = o
		for {
			v = *(*int32)(unsafe.Add(a, uint32(b)))
			*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(v)
			q = 4
			w = *(*int32)(unsafe.Add(a, uint32(b+q)))
			*(*uint16)(unsafe.Add(a, uint32(c+2))) = uint16(w)
			f = 8
			x = *(*int32)(unsafe.Add(a, uint32(b+f)))
			*(*uint16)(unsafe.Add(a, uint32(c+q))) = uint16(x)
			r = 12
			y = *(*int32)(unsafe.Add(a, uint32(b+r)))
			*(*uint16)(unsafe.Add(a, uint32(c+6))) = uint16(y)
			s = 16
			z = *(*int32)(unsafe.Add(a, uint32(b+s)))
			*(*uint16)(unsafe.Add(a, uint32(c+f))) = uint16(z)
			A = *(*int32)(unsafe.Add(a, uint32(b+20)))
			*(*uint16)(unsafe.Add(a, uint32(c+10))) = uint16(A)
			B = *(*int32)(unsafe.Add(a, uint32(b+24)))
			*(*uint16)(unsafe.Add(a, uint32(c+r))) = uint16(B)
			C = *(*int32)(unsafe.Add(a, uint32(b+28)))
			*(*uint16)(unsafe.Add(a, uint32(c+14))) = uint16(C)
			t = p - f
			if t != 0 {
				b = b + 32
				c = c + s
				p = t
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, b, c, q, r int32
	var s, t, u, v, w int32
	_, _ = j, o
	d = 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = 0
	e = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23884776
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	g = f & 65528
	*(*uint16)(unsafe.Add(a, uint32(l0)+141)) = uint16(g)
	h = Fn25608(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn25595(m, l0+160, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn25608(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn25595(m, l0+196, l)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l1 != 0 {
		goto b
	}
	if 0 < b {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	return l0
a:
	return 0
b:
	if b <= 0 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
c:
	return l0
d:
	if l1 == 0 {
		goto f
	}
	c = 0
	base.MemoryFill(m, l0+4, c, int32(120))
	q = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = l1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	s = r & 240
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(s)
	Fn22862(m, l0, l2, c, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return l0
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	return l0
e:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.T0[v].(func(*base.Module, int32))(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn22924(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, c, p, d, q, r, s, e, t, f, g, h, i, u, j int32
	var v, w, x, k, y, z, A, l, B, C, D, b, E int32
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto d
	}
	c = 0
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c < p {
		b = c
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if d&1 == 0 {
		goto e
	}
	j = d
f:
	if j&2 == 0 {
		goto g
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[117])))
	b = D
a:
	E = m.G0
	m.G0 = E + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+124))
	m.T0[r].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	e = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e < t {
		b = e
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if f&20 == 4 {
		goto h
	}
	g = -12
i:
	h = g&f | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(h)
	i = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i < u {
		b = i
		goto a
	}
	j = h
	goto f
c:
	return 0
h:
	g = -10
	goto i
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+128))
	m.T0[w].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	k = 0
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k < y {
		b = k
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	A = z | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(A)
	l = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l < B {
		b = l
		goto a
	}
	goto b
	goto b
}
func Fn23500(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, n, c, e, o, i, f, j, k, p, q, r, s, t, d int32
	var u, v, l, w, g int32
	var x int64
	h = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == n {
		goto d
	}
e:
	d = Fn25472(m, 12)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(w+l<<2))) = d
	g = d
b:
	return g
d:
	if b == 8 {
		goto h
	}
	c = b << 1
i:
	if c <= 0 {
		g = h
		goto b
	}
	e = Fn25472(m, c<<2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		g = h
		goto b
	}
	if b <= 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b < i {
		goto j
	}
	f = i
k:
	if f < c {
		goto l
	}
	j = c
m:
	k = j << 2
	if k == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, e, p, k)
c:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if q != 0 {
		goto n
	}
o:
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto e
h:
	c = 32
	goto i
a:
	return 0
j:
	f = b
	goto k
l:
	j = f
	goto m
n:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn25474(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto o
f:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = x
	goto g
}
func Fn23572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, d, p, b, q, g, c, h, f, r, i, s, t, u, v, j int32
	var w, k, l, x, y, z, A, n, B, C, D, E, F, G int32
	var e int64
	_, _, _, _, _ = q, x, z, D, F
	o = m.G0
	d = o - 432
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	if p <= 0 {
		goto c
	}
d:
	m.G0 = d + 432
	return l2
c:
	b = d - -64
	*(*int32)(unsafe.Add(a, uint32(b))) = 23897712
	q = Fn23272(m, b+4)
	a = m.M
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+148)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b + 152
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b))) = 23913396
	c = b + 288
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(h)
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23910404
	f = b + 352
	r = 17
	*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(r)
	i = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f))) = 23905156
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 9357320
	Fn23261(m, l1, c, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < t {
		goto b
	}
	Fn23654(m, l0+80, b, l4)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < v {
		goto b
	}
	Fn23287(m, d, b+4)
	a = m.M
	j = 0
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if k < j {
		goto e
	}
	l = k >> 5
f:
	x = Fn26753(m, l2, d, j, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn26714(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l3 == 0 {
		goto b
	}
	n = Fn23308(m, d, l3, l4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn23299(m, b, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn23309(m, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	F = Fn23827(m, b)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto d
	}
a:
	return 0
e:
	l = w
	goto f
}
func Fn23591(m *base.Module, l0 int32) int32 {
	var b, a int32
	if 128 <= l0 {
		goto c
	}
	if uint32(l0) < 33 {
		goto d
	}
b:
	a = 0
a:
	return a & 1
d:
	a = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(l0)) % 64)))
	goto a
c:
	b = 1
	if l0 <= 8191 {
		goto e
	}
	switch l0 + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		a = b
		goto a
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto b
	default:
	}
	if l0 == 12288 {
		a = b
		goto a
	}
	if l0 != 65279 {
		goto b
	}
	a = b
	goto a
e:
	if l0 == 160 {
		a = b
		goto a
	}
	if l0 == 5760 {
		a = b
		goto a
	}
	if l0 != 6158 {
		goto b
	}
	a = b
	goto a
}
func Fn23605(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, p, q, r, s, c, g, h, i, t, j, d, u, v, w int32
	var k, l, n, x int32
	var e, y, o int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 <= f {
		goto b
	}
	g = f + b - 1
	if g < l1 {
		goto a
	}
	h = 1
	i = g - l1 + h
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == h {
		goto c
	}
	y = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	o = -1
	l = b - i
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = y & (o<<(uint(base.I64_extend_i32_u(l<<2))%64) ^ o)
	n = l
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	Fn23606(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
a:
	return
b:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p == 1 {
		goto f
	}
g:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(c)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = e
	return
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn25474(m, q)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(s)
		goto g
	}
e:
	return
c:
	j = b
h:
	d = j - 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(d+u))) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = w - i
	if k < d {
		j = d
		goto h
	}
	n = k
	goto d
}
func Fn23933(m *base.Module, l0 int32) {
	a := m.M
	var f, s, t, u, v, w, x, g, h, b, i, y, j, z, A, c int32
	var k, B, C, D, E, F, l, n, o, d, p, G, q, H, I, e int32
	var r, J, K, L int32
	f = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	Fn24939(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	Fn24939(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	Fn24939(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if 0 < g {
		goto c
	}
d:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if B != 0 {
		goto e
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn24939(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < l {
		goto g
	}
h:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if J != 0 {
		goto i
	}
b:
	return
a:
	return
c:
	h = g
	b = f
	i = f
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	j = *(*int32)(unsafe.Add(a, uint32(y+b)))
	if j != 0 {
		goto k
	}
	c = h
l:
	k = i + 1
	if k < c {
		h = c
		b = b + 4
		i = k
		goto j
	}
	goto d
k:
	Fn24939(m, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	c = A
	goto l
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn25474(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto f
g:
	n = 0
	o = l
	d = n
	p = n
m:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(G+d)))
	if q != 0 {
		goto n
	}
	e = o
o:
	r = p + 1
	if r < e {
		o = e
		d = d + 4
		p = r
		goto m
	}
	goto h
n:
	Fn24939(m, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = I
	goto o
i:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn25474(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23936(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, s, t, h, b, i, j, u, k, v, w, c, l, x, y, z int32
	var A, B, C, n, o, d, p, q, D, e, E, F, G, f, r, H int32
	var I, J int32
	_ = A
	g = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	Fn24939(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if 0 < h {
		goto c
	}
d:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+192)))
	if x != 0 {
		goto e
	}
f:
	A = Fn26714(m, l0+112)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn23932(m, l0+56)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < n {
		goto g
	}
h:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if H != 0 {
		goto i
	}
b:
	return l0
a:
	return 0
c:
	b = g
	i = h
	j = g
j:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	k = *(*int32)(unsafe.Add(a, uint32(u+b)))
	if k != 0 {
		goto k
	}
	c = i
l:
	l = j + 1
	if l < c {
		b = b + 4
		i = c
		j = l
		goto j
	}
	goto d
k:
	Fn24939(m, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	c = w
	goto l
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	Fn25474(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto f
g:
	o = 0
	d = o
	p = o
	q = n
m:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(D+d)))
	if e != 0 {
		goto n
	}
	f = q
o:
	r = p + 1
	if r < f {
		d = d + 4
		p = r
		q = f
		goto m
	}
	goto h
n:
	Fn23933(m, e+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn24939(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = G
	goto o
i:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn25474(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23954(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, f, l, d, b, n, e, o, p, q, r, c, g, s, h, i int32
	var t int32
	var j, u, v, w, x int64
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 34
	f = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	j = *(*int64)(unsafe.Add(a, uint32(l1)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = j
	u = *(*int64)(unsafe.Add(a, uint32(l1)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = v
	l = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = l
	d = base.I32_wrap_i64(j)
	if 35 <= d {
		goto b
	}
	c = f
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	x = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if h != 0 {
		goto d
	}
e:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	return
b:
	b = Fn25472(m, d+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if p != 0 {
		goto g
	}
h:
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	c = b
	goto c
a:
	return
g:
	Fn25474(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto h
d:
	i = 12
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, c+i, t+i, h)
	goto e
}
func Fn24034(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, e, i, j, k, f, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, c, C, D, E, d, F, G, H int32
	_, _, _, _ = q, s, w, y
	g = m.G0
	b = g + -64
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = l1 + 72
	i = Fn24032(m, h, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = l1 + 136
	l = Fn24032(m, k, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+76)))
	if o&1 != 0 {
		goto d
	}
e:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	if u&1 != 0 {
		goto f
	}
g:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = A | B
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		goto h
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	m.T0[G].(func(*base.Module, int32, int32))(m, d, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
a:
	return
d:
	p = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	q = Fn26722(m, e, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn26714(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto e
f:
	v = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	w = Fn26722(m, f, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn26714(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto g
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	m.T0[D].(func(*base.Module, int32, int32))(m, c, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn24265(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, q, g, h, r, b, s, t, i, u, d, j, k, l, n, o int32
	var p, c int32
	var e int64
	f = -1
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < q {
		c = f
		goto a
	}
	g = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	if 2 <= g {
		goto b
	}
	if 2 <= uint32(g) {
		goto c
	}
	r = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(r)
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(b)+360))
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if s == t {
		goto e
	}
f:
	e = Fn24266(m, b, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto g
	}
	if e == 4311744768 {
		c = f
		goto a
	}
	d = base.I32_wrap_i64(e)
	j = 16
	k = 65280
	l = base.I32_wrap_i64(int64(uint64(e) >> 32))
	n = int32(uint32(d) >> 8)
	o = int32(uint32(d)>>(uint(j)%32))&k | l&-65536 | n&255
	p = d&63 | (n&k | l<<(uint(j)%32))
	if p == 0 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p | 192
	c = o
a:
	return c
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	return h
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 27
	return -1
e:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	goto f
g:
	return 0
}
func Fn24315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, d, h, i, r, s, j, k, l, n, e, o, t, c, u, v int32
	var w, x, y, b, z, A, p, B, C, D, E, F, f, G, H, I int32
	var g int32
	_ = w
	q = m.G0
	d = q - 48
	m.G0 = d
	h = 12
	i = l0 + h
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	switch r {
	case 0:
		l = 9357320
		goto d
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = Fn25590(m, o)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < y {
		goto c
	}
	b = Fn25472(m, 20)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if b == 0 {
		goto i
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = 23929652
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if B <= p {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m.T0[E].(func(*base.Module, int32))(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	f = 0
	if c == f {
		g = f
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	m.T0[H].(func(*base.Module, int32))(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = f
e:
	m.G0 = d + 48
	return g
f:
	e = 0
	o = Fn25594(m, d+h, n, e, e, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = Fn24316(m, o, 0, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < v {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
d:
	n = l
	goto f
g:
	l = l0 + 31
	goto d
h:
	s = *(*int32)(unsafe.Add(a, uint32(i)+28))
	j = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if j != 0 {
		goto k
	}
	k = 9357320
l:
	n = k
	goto f
k:
	k = j
	goto l
a:
	return 0
i:
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto c
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C + 1
	g = b
	goto e
}
func Fn24398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, h, p, i, q, r, s, c, j, t, d, e, u, v, w int32
	var x, y, f, z, A, k, B, g, C, D, l, E, n, F, G int32
	_, _ = x, F
	o = m.G0
	b = o - 48
	m.G0 = b
	h = Fn12170(m, l1, 24042984, 24043204, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if i&1 != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c = base.I32_extend16_s(i)
	if c < 0 {
		goto d
	}
	j = c >> 5
e:
	if j == 0 {
		goto b
	}
	t = c & 30
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(t)
b:
	d = 0
	e = Fn25594(m, b+12, 9357320, d, d, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+44))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, h, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = Fn25002(m, e, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if A <= 0 {
		goto f
	}
g:
	g = 0
	if f == g {
		n = g
		goto h
	}
	l = g
i:
	Fn26018(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = l
h:
	F = Fn25590(m, e)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		m.G0 = b + 48
		return n
	}
a:
	return 0
c:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if q&1 != 0 {
		goto j
	}
k:
	goto b
j:
	r = 2
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(r)
	goto k
d:
	j = s
	goto e
l:
	C = Fn24568(m, k, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = C
	goto i
f:
	k = Fn25472(m, 64)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if k != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto g
}
func Fn24512(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, n, b, h, j, o, c, p, q, d, i, r, s, t, g, u int32
	var v, k, w, x, y, z, l, A, B, C, e int32
	f = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	if l0 == f {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = Fn25472(m, 24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if j == 0 {
		e = f
		goto b
	}
	c = Fn27064(m, j, 15819, 0, h, b+12)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < q {
		goto c
	}
	if h <= 0 {
		goto f
	}
	d = 0
g:
	i = 0
	if d < i {
		g = i
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r <= d {
		g = i
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s+d<<2)))
	g = t
d:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	k = m.T0[v].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < x {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7
e:
	Fn27072(m, c, k, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < z {
		goto c
	}
	l = d + 1
	if h != l {
		d = l
		goto g
	}
	e = c
b:
	m.G0 = b + 16
	return e
a:
	return 0
c:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.T0[B].(func(*base.Module, int32))(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = f
	goto b
f:
	e = c
	goto b
}
func Fn24558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aj, b, ak, al, am, r, d, an, D, e, E, s, ao, ap, k, aq int32
	var F, t, ar, as, f, l, G, u, H, at, I, au, av, J, K, c int32
	var aw, n, g, v, L, N, O, ax, P, Q, R, S, T, w, U, V int32
	var W, X, ay, Y, x, o, Z, az, aa, aA, ab, aB, aC, aD, aE, aF int32
	var aG, ac, aH, h, y, aI, ad, i, ae, z, aJ, aK, p, aL, A, aM int32
	var aN, j, q, af, B, ag, aO, ah, aP, aQ, ai, C int32
	aj = m.G0
	b = aj - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+44))
	m.T0[al].(func(*base.Module, int32, int32, int32))(m, b+4, l2, l4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto d
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	d = b + 4
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if an <= r {
		K = r
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D != 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = 0
	t = *(*int32)(unsafe.Add(a, uint32(aq+F)))
	if F <= t {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f = k
	l = as + t&2147483647
a:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if G != 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(au+0)))
	J = av
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = J
	K = 1
h:
	if K != 0 {
		goto m
	}
n:
	m.G0 = b + 32
	return
d:
	return
i:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	E = *(*int32)(unsafe.Add(a, uint32(e)+20))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(D+0))))
	if !(s < E) {
		ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
		f = e
		l = ap + s - E
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = e
	l = ao + s
	goto a
j:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = k
	l = ar + t
	goto a
k:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(G+0))))
	H = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if H <= u {
		goto o
	}
	I = u
p:
	J = I | 1610612736
	goto l
o:
	at = *(*int32)(unsafe.Add(a, uint32(f)+28))
	I = at + (u - H)
	goto p
m:
	c = 1
q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = aw
e:
	g = n + 1
	v = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	L = v & 255
	if L == 32 {
		n = g
		goto e
	}
	if 4294967290 < uint32(v-14) {
		n = g
		goto e
	}
	N = 1
	switch L - 43 {
	case 0:
		O = N
		goto f
	default:
	case 2:
		goto r
	}
	P = g - 1
	Q = v
	R = N
s:
	S = 0
	T = Q - 48
	if uint32(T) <= 9 {
		goto t
	}
	x = S
u:
	if R != 0 {
		goto v
	}
	o = x
w:
	if o < -2 {
		goto b
	}
	Z = o + 2
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if az <= Z {
		goto b
	}
	aa = Z * 12
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = aa + aA
	aB = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if aB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = o
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, l2, b, l4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = aG + aa
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aE
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aH
b:
	h = b + 4
	y = 0
	if c < y {
		C = y
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aI <= c {
		C = y
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if ad != 0 {
		goto x
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = *(*int32)(unsafe.Add(a, uint32(aL+c<<2)))
	if 0 <= A {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(p)+12))
	j = p
	q = aN + A&2147483647
c:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = q
	af = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if af != 0 {
		goto z
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+c<<2)))
	ai = aQ
A:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = ai
	C = 1
g:
	if C != 0 {
		c = c + 1
		goto q
	}
	goto n
f:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	P = g
	Q = ax
	R = O
	goto s
r:
	O = 0
	goto f
t:
	w = P + 1
	U = T
	V = S
B:
	W = 10
	X = V*W - U
	ay = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	Y = ay - 48
	if uint32(Y) < uint32(W) {
		w = w + 1
		U = Y
		V = X
		goto B
	}
	x = X
	goto u
v:
	o = 0 - x
	goto w
x:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+20))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(ad+c<<1))))
	if !(z < ae) {
		aK = *(*int32)(unsafe.Add(a, uint32(i)+12))
		j = i
		q = aK + z - ae
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = i
	q = aJ + z
	goto c
y:
	aM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	j = p
	q = aM + A
	goto c
z:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(af+c<<1))))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if ag <= B {
		goto C
	}
	ah = B
D:
	ai = ah | 1610612736
	goto A
C:
	aO = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ah = aO + (B - ag)
	goto D
}
func Fn24593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, n, o, c, d, p, j, e, f, q, g, k, l, r, h, s int32
	var t, i int32
	b = 0
	if l3 == b {
		i = b
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < n {
		i = b
		goto a
	}
	if l3 < 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if c < 0 {
		goto e
	}
	d = c >> 5
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	e = base.I32_extend16_s(j)
	if e < 0 {
		goto g
	}
	f = e >> 5
h:
	if j&17 != 0 {
		g = 0
		goto b
	}
	if e&2 != 0 {
		g = l1 + 6
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = q
b:
	if d < l3 {
		goto i
	}
	k = l3
j:
	if f < l3 {
		goto k
	}
	l = l3
l:
	if c&17 != 0 {
		h = b
		goto c
	}
	if c&2 != 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	h = r
c:
	s = Fn24590(m, l0, g, l, h, k, l4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto n
	}
	i = s
a:
	return i
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	return 0
e:
	d = o
	goto f
g:
	f = p
	goto h
i:
	k = d
	goto j
k:
	l = f
	goto l
m:
	h = l2 + 6
	goto c
n:
	return 0
}
func Fn25010(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, b, j, p, q, r, s, t, g, k, u, e, c, v, d, w int32
	var h, x, f, y, l, n, z, A, B, i int32
	_ = A
	o = m.G0
	b = o - 96
	m.G0 = b
	j = -1
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < p {
		i = j
		goto c
	}
	if l2 == 0 {
		goto g
	}
	if 0 <= l3 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	i = j
c:
	m.G0 = b + 96
	return i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23897620
	Fn23056(m, l0, l1, b+32, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	g = b + 32
	k = b + 12
	u = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if e < 0 {
		goto j
	}
	c = e >> 5
k:
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	if v <= 0 {
		goto l
	}
	l = c
m:
	n = l
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	A = Fn26714(m, b+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = n
	goto c
h:
	r = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 24309316
	Fn26748(m, b+32, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
g:
	if l3 != 0 {
		goto i
	}
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 24309316
	goto d
a:
	return 0
j:
	c = u
	goto k
l:
	if l3 < 0 {
		goto e
	}
	if e&1 != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if l3 == 0 {
		goto f
	}
	if d != 0 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	n = c
	goto n
f:
	if c <= 0 {
		f = d
		goto b
	}
	if l3 < c {
		f = d
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if e&2 != 0 {
		goto o
	}
	h = w
p:
	if h == d {
		f = d
		goto b
	}
	Fn26969(m, d, h, c)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	f = x
b:
	y = Fn26973(m, f, l3, c, l4)
	a = m.M
	l = y
	goto m
o:
	h = b + 38
	goto p
}
func Fn25045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, n, o, b, p, e, q, r, s, t, f, g, c, d, u, h int32
	var v, i, w, x, y, j, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn26061(m, l, n, 4, 17150, l2, 0, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b <= 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < p {
		goto a
	}
	e = l0 + 4
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = Fn25047(m, e, l1, r+8, l2, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(s == f)&base.B2i32(g <= f) != 0 {
		goto c
	}
	if 0 < g {
		goto a
	}
	if b == 1 {
		goto a
	}
	c = 0
	d = b - 2
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	h = u + c
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = 8
	w = *(*int32)(unsafe.Add(a, uint32(h+4)))
	x = Fn25047(m, e, v+i, w+i, l2, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(x == j)&base.B2i32(k <= j) != 0 {
		goto c
	}
	if 0 < k {
		goto a
	}
	if d != 0 {
		c = c + 4
		d = d - 1
		goto d
	}
a:
	return
b:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto a
}
func Fn25263(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, k, l, c, d, n, o, p, e, q, r int32
	var s, t int32
	_, _, _ = g, k, q
	f = m.G0
	b = f - 16
	m.G0 = b
	g = Fn27063(m, l0+4, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn27063(m, l0+28, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn27063(m, l0+140, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = l0 + 168
	Fn26436(m, d, 15835, 15836, c, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o <= 0 {
		goto c
	}
b:
	p = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+224)) = uint16(p)
	e = 24309316
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = e
	q = Fn27063(m, l0+284, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = 2
		*(*uint16)(unsafe.Add(a, uint32(l0)+316)) = uint16(s)
		*(*int32)(unsafe.Add(a, uint32(l0)+312)) = e
		*(*int32)(unsafe.Add(a, uint32(i)+16)) = 15819
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+52)) = 0
		t = *(*int32)(unsafe.Add(a, uint32(l0)+164))
		*(*int32)(unsafe.Add(a, uint32(t)+20)) = 15819
		m.G0 = b + 16
		return l0
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 15819
	goto b
	goto b
}
func Fn25264(m *base.Module, l0 int32) {
	a := m.M
	var b, F, d, k, G, H, l, g, n, I, o, p, J, q, r, K int32
	var s, t, h, L, N, O, P, u, Q, R, S, i, T, U, V, c int32
	var W, e, v, X, Y, w, j, x, Z, y, z, aa, A, B, ab, C int32
	var D, f, ac, ad, ae, af, ag, ah, ai, aj, ak, al, E, am, an, ao int32
	var ap, aq, ar, as int32
	_, _, _, _, _, _ = ag, ai, ak, an, ap, ar
	b = l0 + 4
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if F != 0 {
		goto b
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u != 0 {
		goto f
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if i != 0 {
		goto h
	}
i:
	c = l0 + 140
	W = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if W != 0 {
		goto c
	}
j:
	ag = Fn26714(m, l0+312)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn27067(m, l0+284)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn26714(m, l0+220)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if E != 0 {
		goto k
	}
d:
	an = Fn27067(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn27067(m, l0+28)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn27067(m, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	return
b:
	d = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d < k {
		goto l
	}
	h = d
m:
	if h != 0 {
		goto n
	}
o:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if P != 0 {
		goto b
	}
	goto e
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(0+G)))
	l = k - 1
	if l != 0 {
		goto p
	}
	t = l
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	h = H
	goto m
p:
	g = d
	n = d
r:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = I + g
	p = 4
	J = *(*int32)(unsafe.Add(a, uint32(o+p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	q = 1
	r = n + q
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = K - q
	if r < s {
		g = g + p
		n = r
		goto r
	}
	t = s
	goto q
n:
	L = Fn25188(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn24939(m, L)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		goto o
	}
a:
	return
f:
	Q = Fn26607(m, u)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn24939(m, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto g
h:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	m.T0[U].(func(*base.Module, int32))(m, i)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto i
c:
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e < v {
		goto s
	}
	f = e
t:
	if f != 0 {
		goto u
	}
v:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if af != 0 {
		goto c
	}
	goto j
s:
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(0+X)))
	w = v - 1
	if w != 0 {
		goto w
	}
	D = w
x:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	f = Y
	goto t
w:
	j = e
	x = e
y:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = Z + j
	z = 4
	aa = *(*int32)(unsafe.Add(a, uint32(y+z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aa
	A = 1
	B = x + A
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = ab - A
	if B < C {
		j = j + z
		x = B
		goto y
	}
	D = C
	goto x
u:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.T0[ad].(func(*base.Module, int32))(m, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto v
k:
	Fn26438(m, E)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn25331(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, d, f, k, b, l, g, n, o, p, q, e, r, s, c, t int32
	var h, i, u, v, w, x, y, z, A, B, C, D int32
	_, _, _, _ = u, w, z, B
	j = m.G0
	d = j - 144
	m.G0 = d
	f = Fn25472(m, 220)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
d:
	m.G0 = d + 144
	return f
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 23948622
	b = d + 80
	l = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	g = *(*int32)(unsafe.Add(a, uint32(d+76)))
	if g == 0 {
		goto e
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(g+6))))
	if o != 0 {
		goto f
	}
	q = 104
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4
b:
	e = d + 12
	r = 59
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(r)
	s = 34
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309316
	c = Fn25360(m, f, l0, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(h)
	i = 24309316
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = 23948492
	u = Fn26720(m, c+76, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn26720(m, c+140, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 0
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+212)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(c)+204)) = 4294967312
	z = Fn26714(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn26714(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	goto d
e:
	n = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(n)
	goto b
f:
	p = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(p)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto b
}
func Fn25332(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, d, f, k, b, l, g, n, o, p, q, e, r, s, c, t int32
	var h, i, u, v, w, x, y, z, A, B, C, D int32
	_, _, _, _ = u, w, z, B
	j = m.G0
	d = j - 144
	m.G0 = d
	f = Fn25472(m, 220)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
d:
	m.G0 = d + 144
	return f
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 23948630
	b = d + 80
	l = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	g = *(*int32)(unsafe.Add(a, uint32(d+76)))
	if g == 0 {
		goto e
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(g+4))))
	if o != 0 {
		goto f
	}
	q = 72
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
b:
	e = d + 12
	r = 59
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(r)
	s = 34
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309316
	c = Fn25360(m, f, l0, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(h)
	i = 24309316
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = 23948492
	u = Fn26720(m, c+76, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn26720(m, c+140, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 0
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+212)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(c)+204)) = 4294967306
	z = Fn26714(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn26714(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	goto d
e:
	n = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(n)
	goto b
f:
	p = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(p)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto b
}
func Fn25333(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, d, f, k, b, l, g, n, o, p, q, e, r, s, c, t int32
	var h, i, u, v, w, x, y, z, A, B, C, D int32
	_, _, _, _ = u, w, z, B
	j = m.G0
	d = j - 144
	m.G0 = d
	f = Fn25472(m, 220)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
d:
	m.G0 = d + 144
	return f
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 23948636
	b = d + 80
	l = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	g = *(*int32)(unsafe.Add(a, uint32(d+76)))
	if g == 0 {
		goto e
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(g+6))))
	if o != 0 {
		goto f
	}
	q = 104
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4
b:
	e = d + 12
	r = 125
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(r)
	s = 34
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309316
	c = Fn25360(m, f, l0, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(h)
	i = 24309316
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = 23948492
	u = Fn26720(m, c+76, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn26720(m, c+140, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 0
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+212)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(c)+204)) = 4294967312
	z = Fn26714(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn26714(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	goto d
e:
	n = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(n)
	goto b
f:
	p = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(p)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto b
}
func Fn25437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, b, l, r, e, s, t, f, d, g, h, n, o, p, q int32
	var c, u, v, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(k+l1<<3)))
	if 0 <= b {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e+(b^-1)))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e-b))))
	f = e
	d = s<<8 | t
c:
	g = l3 + 1
	if g < d {
		goto d
	}
	h = g
e:
	if d <= g {
		i = h
		goto a
	}
	n = 31
	o = b >> (uint(n) % 32)
	p = *(*int32)(unsafe.Add(a, uint32(k+l2<<3)))
	q = p >> (uint(n) % 32)
	c = l3 + 2
f:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c+(f+(b^o-o))))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c+(f+(p^q-q))))))
	if u == v {
		goto g
	}
	i = c - 1
a:
	return i
b:
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l+b))))
	f = l
	d = r
	goto c
d:
	h = d
	goto e
g:
	if base.B2i32(d <= c) == 0 {
		c = c + 1
		goto f
	}
	i = h
	goto a
}
func Fn25682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, e, q, b, r, i, s, t, L, u, j, v, w, d, x, k int32
	var N, y, l, O, z, f, A, B, n, C, P, o, D, E, F, p int32
	var G, g, Q, H, I, h, c, R, S, T, U, V, J, W, X int32
	_, _, _ = S, U, W
	K = m.G0
	e = K - 16
	m.G0 = e
	q = l1
d:
	b = q
	r = -1
e:
	i = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	s = i >> 5
	t = 39
	if b < 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i < 0 {
		goto g
	}
	j = s
h:
	if b < j {
		goto i
	}
	v = j
j:
	w = u
	d = v
k:
	if i < 0 {
		goto l
	}
	x = s
m:
	k = x - d
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if y&2 != 0 {
		goto n
	}
	l = N
o:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = base.I32_extend16_s(y)
	if z < 0 {
		goto p
	}
	f = z >> 5
q:
	if d < f {
		goto r
	}
	A = f
s:
	B = 0
	if B <= d {
		goto t
	}
	n = B
u:
	C = 0
	P = m.G0
	o = P - 16
	m.G0 = o
	*(*uint16)(unsafe.Add(a, uint32(o)+14)) = uint16(t)
	D = f - n
	if k < D {
		goto v
	}
	E = D
w:
	F = 0
	if F <= k {
		goto x
	}
	p = F
y:
	if p <= 0 {
		h = C
		goto a
	}
	G = p << 1
	g = l + n<<1
z:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if t == Q {
		goto A
	}
	H = 2
	I = G - H
	if I != 0 {
		G = I
		g = g + H
		goto z
	}
	h = C
a:
	m.G0 = o + 16
	if h != 0 {
		goto B
	}
	c = -1
C:
	if c < 0 {
		goto b
	}
	if l2 <= c {
		goto b
	}
	if c == r {
		goto D
	}
	U = Fn26753(m, l3, l0, b, c-b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	J = c + 1
	b = J
	r = J
	goto e
E:
	W = Fn26753(m, l3, l0, b, l2-b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	m.G0 = e + 16
	return
b:
	goto E
f:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = L
	d = 0
	goto k
g:
	j = u
	goto h
i:
	v = b
	goto j
l:
	x = w
	goto m
n:
	l = l0 + 6
	goto o
p:
	f = O
	goto q
r:
	A = d
	goto s
t:
	n = A
	goto u
v:
	E = k
	goto w
x:
	p = E
	goto y
A:
	h = g
	goto a
B:
	c = (h - l) >> 1
	goto C
D:
	R = 39
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(R)
	S = Fn26695(m, l3, e+14, 0, 1)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		q = b + 1
		goto d
	}
c:
	return
}
func Fn25721(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, t, u, v, w, x, d, y, j, z, k, l, g, n, o, A int32
	var h, p, q, B, r, C, s, D, e, f, c, E, F, G, H, i int32
	if l1&-1024 == 55296 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(l1) <= 65535 {
		goto e
	}
	if uint32(l1) <= 1114111 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = D - 1
a:
	f = 1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(t+e<<(uint(f)%32)))))
	if c&f == 0 {
		goto g
	}
	if l2 == 0 {
		i = f
		goto b
	}
	if c == 1 {
		i = f
		goto b
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(c) < uint32(E) {
		goto c
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(F) <= uint32(c) {
		goto c
	}
	return base.B2i32(uint32(c&6) < 3)
d:
	return 1
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u+int32(uint32(l1)>>5)&134217726))))
	e = v + l1&63
	goto a
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if w <= l1 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	if y != 0 {
		goto i
	}
	j = 2040
j:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d+l1>>14<<1+j))))
	k = int32(*(*int16)(unsafe.Add(a, uint32(d+int32(uint32(l1)>>8)&62+z<<1))))
	l = k & 65535
	g = int32(uint32(l1) >> 4)
	n = g & 31
	if 0 <= k {
		goto k
	}
	h = 1
	p = 2
	q = d + l&32767<<(uint(h)%32) + g&24<<(uint(h)%32) + int32(uint32(n)>>(uint(p)%32))&6
	B = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	r = g & 7 << (uint(h) % 32)
	C = int32(*(*uint16)(unsafe.Add(a, uint32(q+r)+2)))
	s = B<<(uint(r+p)%32)&196608 | C
l:
	e = s + l1&15
	goto a
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = x - 2
	goto a
i:
	j = 128
	goto j
k:
	o = 1
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d+n<<(uint(o)%32)+l<<(uint(o)%32)))))
	s = A
	goto l
g:
	return 0
b:
	return i
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G+c&65534))))
	i = base.B2i32(uint32(H) < 512)
	goto b
}
func Fn25860(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, r, b, e, f, s, t, c, l, h, u, i, v, j, n, o int32
	var p, k, w, g, x, y, z, A, B, C, D int32
	var q int64
	_, _ = s, C
	d = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	*(*uint16)(unsafe.Add(a, uint32(e)+536)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	q = 0
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = q
	Fn21858(m, f+4)
	a = m.M
	s = Fn26996(m, l0+112, l1, b+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = l0 + 264
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	h = base.I32_extend16_s(l)
	if l&17 != 0 {
		i = 0
		goto b
	}
	if h&2 != 0 {
		i = l1 + 6
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = u
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h < 0 {
		goto d
	}
	j = h >> 5
e:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	o = 0
	if o < j {
		goto f
	}
	p = o
g:
	if n != 0 {
		goto h
	}
	k = 0
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	g = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if g == c {
		goto c
	}
	if g == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.T0[y].(func(*base.Module, int32))(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+40))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
d:
	j = v
	goto e
f:
	p = j
	goto g
h:
	k = p
	goto i
}
func Fn25919(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, b, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto c
	}
	if l1 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 3
	if uint32(e-b) <= uint32(b) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn25919(m, l0, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn25919(m, l0, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch n - 8 {
	case 0:
		goto e
	case 1:
		goto f
	case 2, 3, 4:
		goto g
	default:
	}
a:
	K = m.G0
	m.G0 = K + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn27071(m, f, l1, g)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto a
	}
b:
	return
g:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(H)+108))
	Fn25922(m, l0, G, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
e:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+108))
	Fn25922(m, l0, w, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+96)))
	if B == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D)+108))
	Fn25922(m, l0, C, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
f:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(p)+108))
	Fn25922(m, l0, o, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t)+108))
	Fn25922(m, l0, s, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn25920(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, b, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto c
	}
	if l1 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 3
	if uint32(e-b) <= uint32(b) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn25920(m, l0, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn25920(m, l0, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch n - 8 {
	case 0:
		goto e
	case 1:
		goto f
	case 2, 3, 4:
		goto g
	default:
	}
a:
	K = m.G0
	m.G0 = K + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn27071(m, f, l1, g)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto a
	}
b:
	return
g:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(H)+112))
	Fn25922(m, l0, G, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
e:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = *(*int32)(unsafe.Add(a, uint32(x)+112))
	Fn25922(m, l0, w, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+96)))
	if B == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(D)+112))
	Fn25922(m, l0, C, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
f:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(p)+112))
	Fn25922(m, l0, o, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t)+112))
	Fn25922(m, l0, s, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn25973(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, g, B, n, c, o, C, h, i, D, d, j, p, q, r int32
	var s, t, u, e, v, w, k, E, F, G, x, H, I, J, K, f int32
	var y, z, L, A int32
	_, _ = E, H
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+204)))
	if l&1 != 0 {
		goto b
	}
	b = l0 + 200
	g = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	n = base.I32_extend16_s(l)
	if n < g {
		goto c
	}
	c = n >> 5
d:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if o&1 != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = base.I32_extend16_s(o)
	if h&2 != 0 {
		goto f
	}
	i = C
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h < 0 {
		goto h
	}
	d = h >> 5
i:
	if g < d {
		goto j
	}
	j = d
k:
	p = d - j
	if c < p {
		goto l
	}
	q = p
m:
	r = 0
	if r <= c {
		goto n
	}
	s = r
o:
	t = Fn26962(m, i+j<<1, 95, s)
	a = m.M
	if t != 0 {
		goto p
	}
	u = -1
q:
	e = u
r:
	if e != -1 {
		goto s
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if G&1 == 0 {
		goto t
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l0)+204)))
	if f < 0 {
		goto u
	}
	y = f >> 5
v:
	if 0 < y {
		goto w
	}
	Fn26696(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	A = 0
x:
	return A
b:
	A = 0
	goto x
c:
	c = B
	goto d
e:
	e = -1
	goto r
f:
	i = l0 + 206
	goto g
h:
	d = D
	goto i
j:
	j = g
	goto k
l:
	q = c
	goto m
n:
	s = q
	goto o
p:
	u = (t - i) >> 1
	goto q
s:
	if e <= 0 {
		goto y
	}
	k = 0
	E = Fn26711(m, b, e, 2147483647, k, k, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return 1
y:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+204)))
	if v&1 != 0 {
		goto z
	}
	w = v & 30
A:
	*(*uint16)(unsafe.Add(a, uint32(l0)+204)) = uint16(w)
	return 1
z:
	w = 2
	goto A
a:
	return 0
t:
	x = l0 + 136
	H = Fn26720(m, b, x)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn26696(m, x)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return 1
u:
	y = K
	goto v
w:
	if f&1 != 0 {
		goto B
	}
	z = f & 30
C:
	*(*uint16)(unsafe.Add(a, uint32(l0)+204)) = uint16(z)
	return 1
B:
	z = 2
	goto C
}
func Fn26183(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, j, b, h, k, i, p, l, q, e, c, n, o, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l1 < d {
		goto c
	}
	j = d
d:
	if l1 < g {
		goto e
	}
	b = j
f:
	if b < d {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	f = 65535
a:
	return f
c:
	j = l1
	goto d
e:
	b = g
	goto f
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = h + b<<1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if b <= g {
		e = b
		c = i
		goto b
	}
	if i&-1024 != 56320 {
		e = b
		c = i
		goto b
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(k-2))))
	l = b - base.B2i32(p&64512 == 55296)
	q = int32(*(*uint16)(unsafe.Add(a, uint32(h+l<<1))))
	e = l
	c = q
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	if c&64512 != 55296 {
		f = c
		goto a
	}
	n = e + 1
	if n == d {
		f = c
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(h+n<<1))))
	if o&64512 != 56320 {
		f = c
		goto a
	}
	return c<<10 + o - 56613888
}
func Fn26299(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, i, j, k, l, n, o, f, g, p, q, r, s, d int32
	var h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(e) <= uint32(b) {
		d = 8
		goto a
	}
	c = e - b
	if c <= 3 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 4
	f = n<<16 | o<<24
	if uint32(f) <= 1114111 {
		goto d
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(p)+37)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = 4
	*(*uint8)(unsafe.Add(a, uint32(r)+36)) = uint8(s)
	d = 12
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	h = 65535
e:
	return h
c:
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c + b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(c)
	d = 11
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, i+37, b, c)
	goto g
d:
	g = l<<8 | k | f
	if g&2095104 != 55296 {
		h = g
		goto e
	}
	goto b
	goto b
}
func Fn26632(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, l, e, f, g, c, h, n, o, p, q, i, r, j, s int32
	var t, k, u int32
	d = 1114113
	if d <= l1 {
		goto e
	}
	b = l1
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l < b {
		goto g
	}
h:
	return 1
e:
	b = d
	goto f
g:
	if l1 <= 24 {
		c = b + 25
		goto b
	}
	if uint32(l1) <= 2500 {
		c = b * 5
		goto b
	}
	e = 1114113
	f = b << 1
	if uint32(e) <= uint32(f) {
		goto i
	}
	g = f
j:
	c = g
b:
	h = Fn25472(m, c<<2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if h == 0 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != l0+52 {
		goto l
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	goto h
i:
	g = e
	goto j
a:
	return 0
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if o|p != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i != 0 {
		goto m
	}
n:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
		goto d
	}
	Fn27068(m, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(t)
	return 0
m:
	Fn25474(m, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto n
l:
	Fn25474(m, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn26642(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, k, f, b, l, c, d, g, n, o, h, p, q, e, r int32
	var s, t, u int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if i|j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if k&1 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = l0 + 52
	if f != b {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == b {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d <= 25 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o <= d+7 {
		goto b
	}
	h = Fn25473(m, c, d<<2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if e == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.T0[t].(func(*base.Module, int32))(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
a:
	return l0
d:
	Fn25474(m, f)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
		goto e
	}
c:
	return 0
f:
	g = d << 2
	if g != 0 {
		goto g
	}
h:
	Fn25474(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 25
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	goto b
g:
	base.MemoryCopy(m, b, c, g)
	goto h
}
func Fn26705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, E, b, f, F, G, j, H, g, k, h, i, l, I, n, o int32
	var p, q, r, s, t, c, d, u, J, v, K, w, L, x, N, e int32
	var O, P, Q, R, y, z, S, T, U, A, B, C, V, W, X int32
	D = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	if l1 != 0 {
		goto d
	}
e:
	return l0
d:
	if l2 < 0 {
		goto f
	}
	b = l2
g:
	f = 0
	F = Fn26702(m, l0, b, b, f, f, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if F != 0 {
		goto h
	}
	if j&4 == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = U - 4
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B - C
	if B != C {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn25474(m, V-4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	X = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(X)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto e
f:
	E = Fn28022(m, l1)
	a = m.M
	b = E
	goto g
a:
	return 0
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j&2 != 0 {
		goto i
	}
	g = H
j:
	if b <= 0 {
		goto c
	}
	k = b & 7
	if k == 0 {
		goto k
	}
	h = l1
	i = g
	l = k
l:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(I)
	n = i + 2
	o = 1
	p = h + o
	q = l - o
	if q != 0 {
		h = p
		i = n
		l = q
		goto l
	}
	r = p
	s = n
	t = b & -8
m:
	if uint32(b) < 8 {
		goto c
	}
	c = r
	d = s
	u = t + 8
n:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(J)
	v = 2
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	*(*uint16)(unsafe.Add(a, uint32(d+v))) = uint16(K)
	w = 4
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c+v))))
	*(*uint16)(unsafe.Add(a, uint32(d+w))) = uint16(L)
	x = 6
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	*(*uint16)(unsafe.Add(a, uint32(d+x))) = uint16(N)
	e = 8
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c+w))))
	*(*uint16)(unsafe.Add(a, uint32(d+e))) = uint16(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	*(*uint16)(unsafe.Add(a, uint32(d+10))) = uint16(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c+x))))
	*(*uint16)(unsafe.Add(a, uint32(d+12))) = uint16(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	*(*uint16)(unsafe.Add(a, uint32(d+14))) = uint16(R)
	y = u - e
	if e < y {
		c = c + e
		d = d + 16
		u = y
		goto n
	}
c:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if b <= 1023 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	T = z | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(T)
	return l0
i:
	g = l0 + 6
	goto j
k:
	r = l1
	s = g
	t = b
	goto m
o:
	S = z&31 | b<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(S)
	return l0
}
func Fn26739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, C, j, e, k, b, c, D, l, n, f, o, p, q, r, s int32
	var E, t, u, F, v, d, w, x, g, h, y, z, A, B, G, H int32
	_ = G
	i = 0
	if i <= l1 {
		C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		j = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
		if j < 0 {
			e = C
		} else {
			e = j >> 5
		}
		if l1 < e {
			k = l1
		} else {
			k = e
		}
		b = k
	} else {
		b = i
	}
	c = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if l2 < 0 {
		D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		p = c >> 5
		q = D
		r = 0
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		n = c >> 5
		if c < 0 {
			f = l
		} else {
			f = n
		}
		if l2 < f {
			o = l2
		} else {
			o = f
		}
		p = n
		q = l
		r = o
	}
	s = 0
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if t < s {
		u = E
	} else {
		u = t >> 5
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c&2 != 0 {
		v = l0 + 6
	} else {
		v = F
	}
	if c < 0 {
		d = q
	} else {
		d = p
	}
	if b < d {
		w = b
	} else {
		w = d
	}
	x = 0
	if x <= b {
		g = w
	} else {
		g = x
	}
	h = r - b
	y = d - g
	if h < y {
		z = h
	} else {
		z = y
	}
	A = 0
	if A <= h {
		B = z
	} else {
		B = A
	}
	G = Fn26711(m, l3, s, u, v, g, B)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		return
	}
	return
}
func Fn26986(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var e, g, h int64
	var i, j, k, l, n, f, o, p, q, r, s, c, b, t, u, v int32
	var w, x, y, z, d, A, B int32
	_, _ = k, y
	e = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if e <= l1 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	k = m.T0[j].(func(*base.Module, int32, int64, int32) int32)(m, l0, l1, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = n
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if t <= b {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u+b<<1))))
	if v&64512 != 56320 {
		goto a
	}
	if b == 0 {
		goto g
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if d <= 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A+d<<1-2))))
	if B&64512 != 55296 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d - 1
a:
	return
h:
	f = base.I32_wrap_i64(l1 - e)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o < f {
		goto i
	}
	c = f
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	b = c
	goto f
d:
	g = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if l1 < g {
		goto h
	}
	goto e
b:
	return
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	q = *(*int32)(unsafe.Add(a, uint32(p)+44))
	r = m.T0[q].(func(*base.Module, int32, int64) int32)(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = r
	goto j
g:
	h = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = *(*int32)(unsafe.Add(a, uint32(w)+24))
	y = m.T0[x].(func(*base.Module, int32, int64, int32) int32)(m, l0, h, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn27080(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, p, b, d, q, j, e, f, r, k, s, t, u, v, l, w int32
	var n, x, g, h, y, o, c int32
	i = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if q != 0 {
		goto b
	}
	n = -1
	if d <= 0 {
		c = n
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = x
	h = i
c:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if y == l1 {
		goto d
	}
	o = h + 1
	if d != o {
		g = g + 4
		h = o
		goto c
	}
	c = n
a:
	m.G0 = b + 16
	return c
b:
	j = -1
	if d <= 0 {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	e = 0
	f = i
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(r+e)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	u = m.T0[s].(func(*base.Module, int32, int32) int32)(m, b+4, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto f
	}
	if u != 0 {
		goto g
	}
	l = f + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l < w {
		e = e + 4
		f = l
		goto e
	}
	c = j
	goto a
f:
	return 0
g:
	c = f
	goto a
d:
	c = h
	goto a
}
func Fn27152(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, e, f, g, c, p, h, q, r, i, j, s, t, u, k int32
	var v, w, d, l, x, n int32
	if l0 == 0 {
		goto e
	}
	if l1 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if o != 0 {
		goto b
	}
	b = l0 + 724
	if b != 0 {
		goto f
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+736)) = 0
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if q != 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if j != 0 {
		goto h
	}
	if i != 0 {
		n = 1
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+680))
	Fn27143(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+684)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+680)) = k
	v = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	Fn27143(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+280)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+688)) = d
	return 1
e:
	return 0
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 24332176 {
		goto i
	}
	g = 256
	c = Fn28044(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if c == 0 {
		goto j
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(p)
	h = g
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	goto c
i:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(f)
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = 24332176
	h = 0
	goto k
g:
	Fn27228(m, l0, 8596856, 0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return 0
	}
a:
	return 0
d:
	return n
l:
	if 2 < uint32(j-4) {
		goto m
	}
	l = 0
	Fn27228(m, l0, 9009868, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = l
	goto d
h:
	if i != 0 {
		goto l
	}
	Fn27228(m, l0, 8510396, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
m:
	return 1
}
func Fn27219(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, e, f, o, g, h, p, q, d, i, r, s, j, k, l int32
	var c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	switch l1 - 2 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn27145(m, l2+228, 8471197, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	c = -1
a:
	m.G0 = b + 16
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	c = 0
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+632))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(s+e))))
	*(*int32)(unsafe.Add(a, uint32(l2)+644)) = f
	k = 8
	l = (j<<(uint(k)%32) | int32(uint32(j)>>(uint(k)%32))) & 65535
	goto b
d:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+644))
	h = g + 4
	p = *(*int32)(unsafe.Add(a, uint32(l2)+648))
	if p < h {
		c = -1
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+632))
	d = *(*int32)(unsafe.Add(a, uint32(q+g)))
	*(*int32)(unsafe.Add(a, uint32(l2)+644)) = h
	i = 8
	l = int32(uint32((d^base.I32_rotr(d, int32(16)))&-16711936)>>(uint(i)%32)) ^ base.I32_rotr(d, i)
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+644))
	f = e + 2
	o = *(*int32)(unsafe.Add(a, uint32(l2)+648))
	if f <= o {
		goto f
	}
	c = -1
	goto a
e:
	return 0
}
func Fn27220(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, h, D, f, i, q, b, E, r, F, k, s, c, G, t, u int32
	var l, H, I, v, J, K, L, g, j, w, d, N, x, O, n, y int32
	var e, P, z, A, o, Q, R, B, S, T, p int32
	C = m.G0
	h = C - 16
	m.G0 = h
	switch l1 - 2 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	Fn27145(m, l2+228, 8471144, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto k
	}
e:
	p = -1
f:
	m.G0 = h + 16
	return p
j:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+668))
	g = L + 4
	j = *(*int32)(unsafe.Add(a, uint32(l2)+656))
	if uint32(j) < uint32(g) {
		goto l
	}
	A = 0
m:
	o = A
g:
	if o != 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+652))
	R = *(*int32)(unsafe.Add(a, uint32(l2)+668))
	B = 8
	*(*int32)(unsafe.Add(a, uint32(Q+R))) = int32(uint32((l0^base.I32_rotr(l0, int32(16)))&-16711936)>>(uint(B)%32)) ^ base.I32_rotr(l0, B)
	S = *(*int32)(unsafe.Add(a, uint32(l2)+668))
	*(*int32)(unsafe.Add(a, uint32(l2)+668)) = S + 4
	p = 0
	goto f
i:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+668))
	f = D + 2
	i = *(*int32)(unsafe.Add(a, uint32(l2)+656))
	if uint32(i) < uint32(f) {
		goto n
	}
	u = 0
o:
	l = u
h:
	if l != 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+652))
	I = *(*int32)(unsafe.Add(a, uint32(l2)+668))
	v = 8
	J = l0<<(uint(v)%32) | int32(uint32(l0&65280)>>(uint(v)%32))
	*(*uint16)(unsafe.Add(a, uint32(H+I))) = uint16(J)
	K = *(*int32)(unsafe.Add(a, uint32(l2)+668))
	*(*int32)(unsafe.Add(a, uint32(l2)+668)) = K + 2
	p = 0
	goto f
n:
	q = i
p:
	b = q << 1
	if 0 < b {
		goto q
	}
r:
	if uint32(b) < uint32(f) {
		k = i
		goto a
	}
	if b <= 0 {
		k = i
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+652))
	r = Fn28047(m, E, b)
	a = m.M
	if r == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+656)) = b
	*(*int32)(unsafe.Add(a, uint32(l2)+652)) = r
	l = 0
	goto h
q:
	if uint32(b) < uint32(f) {
		q = b
		goto p
	}
	goto r
a:
	s = k
t:
	c = s - -8192
	if 0 < c {
		goto u
	}
v:
	if uint32(c) < uint32(f) {
		goto b
	}
	if c <= 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+652))
	t = Fn28047(m, G, c)
	a = m.M
	if t == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+656)) = c
	*(*int32)(unsafe.Add(a, uint32(l2)+652)) = t
	l = 0
	goto h
s:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+656))
	k = F
	goto a
u:
	if uint32(c) < uint32(f) {
		s = c
		goto t
	}
	goto v
b:
	Fn27260(m, l2+724, 9315853)
	a = m.M
	u = -1
	goto o
l:
	w = j
w:
	d = w << 1
	if 0 < d {
		goto x
	}
y:
	if uint32(d) < uint32(g) {
		n = j
		goto c
	}
	if d <= 0 {
		n = j
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+652))
	x = Fn28047(m, N, d)
	a = m.M
	if x == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+656)) = d
	*(*int32)(unsafe.Add(a, uint32(l2)+652)) = x
	o = 0
	goto g
x:
	if uint32(d) < uint32(g) {
		w = d
		goto w
	}
	goto y
c:
	y = n
A:
	e = y - -8192
	if 0 < e {
		goto B
	}
C:
	if uint32(e) < uint32(g) {
		goto d
	}
	if e <= 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+652))
	z = Fn28047(m, P, e)
	a = m.M
	if z == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+656)) = e
	*(*int32)(unsafe.Add(a, uint32(l2)+652)) = z
	o = 0
	goto g
z:
	O = *(*int32)(unsafe.Add(a, uint32(l2)+656))
	n = O
	goto c
B:
	if uint32(e) < uint32(g) {
		y = e
		goto A
	}
	goto C
d:
	Fn27260(m, l2+724, 9315853)
	a = m.M
	A = -1
	goto m
k:
	return 0
}
func Fn27251(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, d, q, c, r, s, e, f, t, g, u, v, h, i int32
	var w, x, y, z, A, B, C, D int32
	var j, k, l, E, n, F, G int64
	_, _, _, _, _ = r, u, w, z, C
	o = m.G0
	b = o - 256
	m.G0 = b
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+224)))
	if p&1 == 0 {
		goto b
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 8800377
	C = Fn27383(m, B, 9327513, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.G0 = b + 256
	return
b:
	d = b + 240
	q = m.G0
	c = q - 16
	m.G0 = c
	if d != 0 {
		goto d
	}
e:
	m.G0 = c + 16
	E = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	e = b + 184
	n = *(*int64)(unsafe.Add(a, uint32(b+232)))
	if 18310926899920143615 <= uint64(n-67908586878892801) {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, _consts[9])) = 61
	g = 0
h:
	u = Fn27858(m, b+48, 128, 9053125, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = b + 48
	i = Fn28022(m, h)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(G)
	w = Fn27381(m, i+h, 128-i, 8430134, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 48
	z = Fn27383(m, y, 9356783, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	r = Fn27780(m, 0, 1000, c+8)
	a = m.M
	j = *(*int64)(unsafe.Add(a, uint32(c)+8))
	k = 1000000000
	l = base.I64_div_u_s(j, k)
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	s = base.I32_div_u_s(base.I32_wrap_i64(j-l*k), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(s)
	goto e
f:
	f = 0
	Fn27852(m, b+216, b+220, f, b+224)
	a = m.M
	F = int64(*(*int32)(unsafe.Add(a, uint32(e)+36)))
	t = Fn27849(m, n+F, e)
	a = m.M
	if f <= t {
		g = e
		goto h
	}
	goto g
a:
	return
}
func Fn27283(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, o, d, h, i, j, p, e, q, f, c, r, b, k, s int32
	var g, t int32
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	d = *(*int32)(unsafe.Add(a, uint32(o)+8))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h == 0 {
		goto f
	}
	i = l0 + 512
	j = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, i)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	switch j {
	case 0:
		b = 8924139
		goto a
	default:
	case 3:
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if r != -1 {
		g = j
		goto c
	}
	b = 8760921
a:
	k = 0
	Fn27228(m, l0, b, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	g = k
c:
	t = m.G0
	m.G0 = t + 32
	return g
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b = 8725961
	goto a
b:
	return 0
g:
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if e == 0 {
		goto h
	}
	q = Fn28022(m, e)
	a = m.M
	f = q + 1
	c = Fn28044(m, f)
	a = m.M
	if c == 0 {
		goto d
	}
	if f == 0 {
		goto d
	}
	base.MemoryCopy(m, c, e, f)
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = c
	if c != 0 {
		g = 3
		goto c
	}
	b = 8397351
	goto a
h:
	b = 8687290
	goto a
}
func Fn27296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, i, r, j, k, s, t, u, v, l, w, g, c, x, y int32
	var d, e, z, A, f, n, B, C, o, D, E, p, q int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 11 {
		goto a
	}
	if 4294967293 < uint32(b&-9-3) {
		goto a
	}
	i = 11
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r != 0 {
		goto e
	}
	j = i
f:
	if b == 12 {
		goto g
	}
	k = j
h:
	return k
a:
	if h == 0 {
		goto i
	}
	if b == 1 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = x - y
	e = Fn28044(m, d+1)
	a = m.M
	if e == 0 {
		goto k
	}
	if d != 0 {
		goto l
	}
m:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(d+e))) = uint8(A)
	f = e
b:
	n = Fn27293(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if n == 0 {
		goto n
	}
	p = n
o:
	Fn28045(m, f)
	a = m.M
	q = p
p:
	return q
e:
	j = 10
	goto f
g:
	k = i
	goto h
i:
	s = Fn27293(m, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return s
	}
c:
	return 0
j:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u != 1 {
		f = 0
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	l = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Fn28022(m, l)
	a = m.M
	g = w + 1
	c = Fn28044(m, g)
	a = m.M
	if c == 0 {
		goto d
	}
	if g == 0 {
		goto d
	}
	base.MemoryCopy(m, c, l, g)
d:
	if c != 0 {
		f = c
		goto b
	}
	return 16
k:
	return 16
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, e, z, d)
	goto m
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, C, f, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if E&4 == 0 {
		q = o
		goto p
	}
	p = o
	goto o
}
func Fn27308(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, h, u, i, d, e, v, f, j, k, l, w, n, o, g int32
	var p, q, x, y, z, r, s, b int32
	t = m.G0
	c = t - 16
	m.G0 = c
	h = l0 - 44032
	if uint32(h) <= 11171 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	d = 1
	e = Fn27996(m, c+12, 24339120, 6843, 8, 18315)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if e == 0 {
		b = d
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	j = f & 31
	if j == 0 {
		b = d
		goto a
	}
	if f&32 != 0 {
		goto d
	}
	k = 1
e:
	if k == 0 {
		b = d
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if f&64 != 0 {
		goto f
	}
	n = l<<2 + 24393872
	o = j
g:
	g = n
	p = 0
	q = o
h:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	y = Fn27308(m, x, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	r = y + p
	s = q - 1
	if s != 0 {
		g = g + 4
		p = r
		q = s
		goto h
	}
	b = r
a:
	m.G0 = c + 16
	return b
c:
	u = base.I32_rem_u_s(h&65535, int32(28))
	if u != 0 {
		goto i
	}
	i = 2
j:
	b = i
	goto a
i:
	i = 3
	goto j
b:
	return 0
d:
	k = l1
	goto e
f:
	w = 25711472
	*(*int32)(unsafe.Add(a, _consts[118])) = l
	n = w
	o = 1
	goto g
}
func Fn27322(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var c, a, g, f, j, k, l, n, e, h, i, b int32
	if l1 <= 0 {
		b = l0
		goto a
	}
	c = l1
	a = l0
c:
	g = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
	f = base.I32_extend8_s(g)
	if 0 <= f {
		goto d
	}
	switch g - 142 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	if c == 1 {
		b = a
		goto a
	}
	if 93 < uint32((f+95)&255) {
		b = a
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(d, uint32(a)+1)))
	if 93 < uint32((n+95)&255) {
		b = a
		goto a
	}
g:
	e = 2
b:
	h = e + a
	i = c - e
	if 0 < i {
		c = i
		a = h
		goto c
	}
	b = h
a:
	return b - l0
d:
	if f == 0 {
		b = a
		goto a
	}
	e = 1
	goto b
f:
	if uint32(c) < 3 {
		b = a
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(d, uint32(a)+1)))
	if 93 < uint32((k+95)&255) {
		b = a
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(d, uint32(a)+2)))
	if 94 <= uint32((l+95)&255) {
		b = a
		goto a
	}
	e = 3
	goto b
e:
	if c == 1 {
		b = a
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(d, uint32(a)+1)))
	if 193 <= uint32((j+32)&255) {
		goto g
	}
	b = a
	goto a
}
func Fn27351(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var f, a, c, g, l, n, o, h, i, d, j, k, b int32
	if l1 <= 0 {
		b = l0
		goto a
	}
	f = l1
	a = l0
c:
	c = int32(*(*uint8)(unsafe.Add(e, uint32(a))))
	g = base.I32_extend8_s(c)
	if 0 <= g {
		goto d
	}
	if 4 <= uint32(f) {
		goto e
	}
	if f == 1 {
		b = a
		goto a
	}
f:
	if c == 128 {
		b = a
		goto a
	}
	if c == 255 {
		b = a
		goto a
	}
	h = 2
	i = int32(*(*int8)(unsafe.Add(e, uint32(a)+1)))
	if i < -1 {
		d = h
		goto b
	}
	if uint32((i-127)&255) < 193 {
		b = a
		goto a
	}
	d = h
b:
	j = d + a
	k = f - d
	if 0 < k {
		f = k
		a = j
		goto c
	}
	b = j
a:
	return b - l0
d:
	if g == 0 {
		b = a
		goto a
	}
	d = 1
	goto b
e:
	l = int32(*(*uint8)(unsafe.Add(e, uint32(a)+1)))
	if 9 < uint32((l-48)&255) {
		goto f
	}
	if c == 128 {
		b = a
		goto a
	}
	if c == 255 {
		b = a
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(e, uint32(a)+2)))
	if uint32((n+1)&255) < 130 {
		b = a
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(e, uint32(a)+3)))
	if 10 <= uint32((o-48)&255) {
		b = a
		goto a
	}
	d = 4
	goto b
}
func Fn27457(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var k, l, b, T, U, V, W, n, X, Y, Z, o, h, aa, p, ab int32
	var q, ac, ad, ae, af, r, c, s, t, i, u, v, d, w, x, y int32
	var z, A, B, C, D, E, F, G, e, H, f, I, J, ag, K, L int32
	var N, O, P int32
	var g, ah, j, ai, aj, ak, Q, R, S, al int64
	k = 0
	l = m.G0
	b = (l - 128) & -64
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	T = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b))) = T & 67108863
	U = *(*int32)(unsafe.Add(a, uint32(l3+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	ah = *(*int64)(unsafe.Add(a, uint32(l3+20)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = ah
	V = *(*int32)(unsafe.Add(a, uint32(l3+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l3+3)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(uint32(W)>>2) & 67108611
	n = 6
	X = *(*int32)(unsafe.Add(a, uint32(l3+n)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(X)>>4) & 67092735
	Y = *(*int32)(unsafe.Add(a, uint32(l3+9)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32(Y)>>(uint(n)%32)) & 66076671
	Z = *(*int32)(unsafe.Add(a, uint32(l3+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = int32(uint32(Z)>>8) & 1048575
	Fn27458(m, b, l1, l2)
	a = m.M
	j = *(*int64)(unsafe.Add(a, uint32(b+56)))
	if j != g {
		o = b - -64
		h = base.I32_wrap_i64(j)
		aa = 1
		*(*uint8)(unsafe.Add(a, uint32(o+h))) = uint8(aa)
		if 15 < uint64(j+1) {
		} else {
			p = 15 - h
			if p == 0 {
			} else {
				base.MemoryFill(m, b+h+65, int32(0), p)
			}
		}
		ab = 1
		*(*uint8)(unsafe.Add(a, uint32(b+80))) = uint8(ab)
		Fn27464(m, b, o, 16)
		a = m.M
	} else {
	}
	ai = int64(*(*uint32)(unsafe.Add(a, uint32(b+52))))
	aj = int64(*(*uint32)(unsafe.Add(a, uint32(b+48))))
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(b+44))))
	q = 20
	ac = *(*int32)(unsafe.Add(a, uint32(b+q)))
	ad = *(*int32)(unsafe.Add(a, uint32(b+36)))
	ae = *(*int32)(unsafe.Add(a, uint32(b+32)))
	af = *(*int32)(unsafe.Add(a, uint32(b+28)))
	r = *(*int32)(unsafe.Add(a, uint32(b+24)))
	c = 26
	s = af + int32(uint32(r)>>(uint(c)%32))
	t = ae + int32(uint32(s)>>(uint(c)%32))
	i = ad + int32(uint32(t)>>(uint(c)%32))
	u = 5
	v = ac + int32(uint32(i)>>(uint(c)%32))*u
	d = 67108863
	w = v & d
	x = w + u
	y = r&d + int32(uint32(v)>>(uint(c)%32))
	z = int32(uint32(x)>>(uint(c)%32)) + y
	A = s & d
	B = int32(uint32(z)>>(uint(c)%32)) + A
	C = t & d
	D = int32(uint32(B)>>(uint(c)%32)) + C
	E = int32(uint32(D)>>(uint(c)%32)) + i&d
	F = E - 67108864
	G = 31
	e = F >> (uint(G) % 32)
	H = int32(uint32(F)>>(uint(G)%32)) - 1
	f = H & d
	I = e&y | f&z
	J = I<<(uint(c)%32) | (f&x | e&w)
	ag = *(*int32)(unsafe.Add(a, uint32(b+40)))
	K = J + ag
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	L = e&A | f&B
	Q = base.I64_extend_i32_u(base.B2i32(uint32(K) < uint32(J))) + (ak + base.I64_extend_i32_u(int32(uint32(I)>>6)|L<<(uint(q)%32)))
	*(*uint32)(unsafe.Add(a, uint32(l0+4))) = uint32(Q)
	N = 8
	O = e&C | f&D
	P = 12
	R = 32
	S = aj + base.I64_extend_i32_u(O<<14|int32(uint32(L)>>(uint(P)%32))) + int64(uint64(Q)>>(uint(R)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+N))) = uint32(S)
	al = ai + base.I64_extend_i32_u((H&E|e&i)<<(uint(N)%32)|int32(uint32(O)>>18)) + int64(uint64(S)>>(uint(R)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+P))) = uint32(al)
	Fn27550(m, b, 88)
	a = m.M
	m.G0 = l
	return 0
}
func Fn27670(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var q, c int64
	var f, l, g, h, n, i, r, j, o, p, b, d, s, t, k, e int32
	var u int32
	q = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(q) <= uint64(l1) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l&2 != 0 {
		goto c
	}
	if l&8 != 0 {
		goto d
	}
	if l2 != 0 {
		goto e
	}
	n = 1
f:
	if n == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	j = r + base.I32_wrap_i64(l1)<<4
	o = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if o != 0 {
		e = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	b = Fn28044(m, 104)
	a = m.M
	if b != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b
	if b != 0 {
		e = b
		goto a
	}
	k = l0 + 8
	if k != 0 {
		goto j
	}
k:
	return -1
b:
	f = l0 + 8
	if f != 0 {
		goto l
	}
m:
	return -1
l:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 18
	goto m
c:
	g = l0 + 8
	if g != 0 {
		goto n
	}
o:
	return -1
n:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 25
	goto o
d:
	h = l0 + 8
	if h != 0 {
		goto p
	}
q:
	return -1
p:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = 34
	goto q
e:
	n = base.B2i32(l2&65535 == 8) | base.B2i32(4294967293 < uint32(l2))
	goto f
g:
	i = l0 + 8
	if i != 0 {
		goto r
	}
s:
	return -1
r:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = 16
	goto s
a:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = l3 & 65535
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u | 1
	return 0
h:
	if p != 0 {
		goto t
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	d = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 656191
	s = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = -2118778880
u:
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto i
t:
	base.MemoryCopy(m, b, p, int32(104))
	goto u
j:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = 14
	goto k
}
func Fn27923(m *base.Module, l0 float64) float64 {
	var i, d, U, v, w, V, a, F, W, j, X, Y, Z, r, aa, ab float64
	var G, ac, ad, ae, H, k, e, af, x, y, ag, b, I, ah, l, ai float64
	var aj, ak, s, al, am, J, an, ao, ap, K, g, f, aq, z, A, ar float64
	var c, L, as, n, at, au, av, t, aw, ax, M, ay, az, aA, N, h float64
	var u, aB float64
	var B, O, P, Q int64
	var C, aC, R, o, D, aD, S, p, E, aE, T, q int32
	i = base.F64_abs(l0)
	B = base.I64_reinterpret_f64(i)
	if 4603122931675955200 <= uint64(B) {
		goto n
	}
	if 4598272728187797504 <= uint64(B) {
		goto o
	}
	if uint64(B) < 4503599627370496 {
		u = i
		goto d
	}
	f = base.F64_mul(i, float64(-2))
	Q = base.I64_reinterpret_f64(f)
	E = base.I32_wrap_i64(int64(uint64(Q)>>32)) & 2147483647
	if 1078159482 <= uint32(E) {
		goto p
	}
	if uint32(E) < 1071001155 {
		goto q
	}
	if 1072734897 < uint32(E) {
		goto e
	}
	if 0 <= Q {
		goto r
	}
	T = -1
	z = float64(-1.9082149292705877e-10)
	A = base.F64_add(f, float64(0.6931471803691238))
f:
	ar = base.F64_sub(A, z)
	c = ar
	q = T
	L = base.F64_sub(base.F64_sub(A, ar), z)
s:
	as = base.F64_mul(c, float64(0.5))
	n = base.F64_mul(c, as)
	at = base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	au = base.F64_sub(float64(3), base.F64_mul(at, as))
	av = base.F64_mul(n, base.F64_div(base.F64_sub(at, au), base.F64_sub(float64(6), base.F64_mul(c, au))))
	if q == 0 {
		goto t
	}
	t = base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_sub(av, L)), L), n)
	switch q + 1 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
	ax = base.F64_reinterpret_i64(base.I64_extend_i32_u(q+1023) << 52)
	if 57 <= uint32(q) {
		goto w
	}
	az = base.F64_reinterpret_i64(base.I64_extend_i32_u(q^1023) << 52)
	if uint32(q) <= 19 {
		goto x
	}
	aA = base.F64_add(base.F64_sub(c, base.F64_add(t, az)), float64(1))
y:
	N = base.F64_mul(aA, ax)
g:
	h = N
a:
	u = base.F64_div(base.F64_neg(h), base.F64_add(h, float64(2)))
d:
	if base.I64_reinterpret_f64(l0) < 0 {
		goto z
	}
	aB = u
A:
	return aB
n:
	if 4626322721511309312 <= uint64(B) {
		goto B
	}
	d = base.F64_add(i, i)
	O = base.I64_reinterpret_f64(d)
	C = base.I32_wrap_i64(int64(uint64(O)>>32)) & 2147483647
	if 1078159482 <= uint32(C) {
		goto C
	}
	if uint32(C) < 1071001155 {
		goto D
	}
	if 1072734897 < uint32(C) {
		goto h
	}
	if 0 <= O {
		goto E
	}
	R = -1
	v = float64(-1.9082149292705877e-10)
	w = base.F64_add(d, float64(0.6931471803691238))
i:
	V = base.F64_sub(w, v)
	a = V
	o = R
	F = base.F64_sub(base.F64_sub(w, V), v)
F:
	W = base.F64_mul(a, float64(0.5))
	j = base.F64_mul(a, W)
	X = base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	Y = base.F64_sub(float64(3), base.F64_mul(X, W))
	Z = base.F64_mul(j, base.F64_div(base.F64_sub(X, Y), base.F64_sub(float64(6), base.F64_mul(a, Y))))
	if o == 0 {
		goto G
	}
	r = base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_sub(Z, F)), F), j)
	switch o + 1 {
	case 0:
		goto H
	default:
	case 2:
		goto I
	}
	ab = base.F64_reinterpret_i64(base.I64_extend_i32_u(o+1023) << 52)
	if 57 <= uint32(o) {
		goto J
	}
	ad = base.F64_reinterpret_i64(base.I64_extend_i32_u(o^1023) << 52)
	if uint32(o) <= 19 {
		goto K
	}
	ae = base.F64_add(base.F64_sub(a, base.F64_add(r, ad)), float64(1))
L:
	H = base.F64_mul(ae, ab)
j:
	k = H
b:
	u = base.F64_sub(float64(1), base.F64_div(float64(2), base.F64_add(k, float64(2))))
	goto d
B:
	u = base.F64_add(base.F64_div(math.Float64frombits(uint64(0x8000000000000000)), i), float64(1))
	goto d
D:
	if uint32(C) < 1016070144 {
		H = d
		goto j
	}
	a = d
	o = 0
	F = float64(0)
	goto F
h:
	aC = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(d, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), d)))
	U = base.F64_convert_i32_s(aC)
	R = aC
	v = base.F64_mul(U, float64(1.9082149292705877e-10))
	w = base.F64_add(d, base.F64_mul(U, float64(-0.6931471803691238)))
	goto i
C:
	if base.F64_ne(d, d) != 0 {
		H = d
		goto j
	}
	if O < 0 {
		goto M
	}
	if base.F64_gt(d, float64(709.782712893384)) == 0 {
		goto h
	}
	k = base.F64_mul(d, float64(8.98846567431158e+307))
	goto b
M:
	k = float64(-1)
	goto b
E:
	R = 1
	v = float64(1.9082149292705877e-10)
	w = base.F64_add(d, float64(-0.6931471803691238))
	goto i
G:
	k = base.F64_sub(a, base.F64_sub(base.F64_mul(a, Z), j))
	goto b
I:
	if base.F64_lt(a, float64(-0.25)) != 0 {
		goto N
	}
	aa = base.F64_sub(a, r)
	k = base.F64_add(base.F64_add(aa, aa), float64(1))
	goto b
H:
	k = base.F64_add(base.F64_mul(base.F64_sub(a, r), float64(0.5)), float64(-0.5))
	goto b
N:
	k = base.F64_mul(base.F64_sub(r, base.F64_add(a, float64(0.5))), float64(-2))
	goto b
J:
	G = base.F64_add(base.F64_sub(a, r), float64(1))
	if o == 1024 {
		goto O
	}
	ac = base.F64_mul(G, ab)
P:
	k = base.F64_add(ac, float64(-1))
	goto b
O:
	ac = base.F64_mul(base.F64_add(G, G), float64(8.98846567431158e+307))
	goto P
K:
	ae = base.F64_add(base.F64_sub(float64(1), ad), base.F64_sub(a, r))
	goto L
o:
	e = base.F64_add(i, i)
	P = base.I64_reinterpret_f64(e)
	D = base.I32_wrap_i64(int64(uint64(P)>>32)) & 2147483647
	if 1078159482 <= uint32(D) {
		goto Q
	}
	if uint32(D) < 1071001155 {
		goto R
	}
	if 1072734897 < uint32(D) {
		goto k
	}
	if 0 <= P {
		goto S
	}
	S = -1
	x = float64(-1.9082149292705877e-10)
	y = base.F64_add(e, float64(0.6931471803691238))
l:
	ag = base.F64_sub(y, x)
	b = ag
	p = S
	I = base.F64_sub(base.F64_sub(y, ag), x)
T:
	ah = base.F64_mul(b, float64(0.5))
	l = base.F64_mul(b, ah)
	ai = base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	aj = base.F64_sub(float64(3), base.F64_mul(ai, ah))
	ak = base.F64_mul(l, base.F64_div(base.F64_sub(ai, aj), base.F64_sub(float64(6), base.F64_mul(b, aj))))
	if p == 0 {
		goto U
	}
	s = base.F64_sub(base.F64_sub(base.F64_mul(b, base.F64_sub(ak, I)), I), l)
	switch p + 1 {
	case 0:
		goto V
	default:
	case 2:
		goto W
	}
	am = base.F64_reinterpret_i64(base.I64_extend_i32_u(p+1023) << 52)
	if 57 <= uint32(p) {
		goto X
	}
	ao = base.F64_reinterpret_i64(base.I64_extend_i32_u(p^1023) << 52)
	if uint32(p) <= 19 {
		goto Y
	}
	ap = base.F64_add(base.F64_sub(b, base.F64_add(s, ao)), float64(1))
Z:
	K = base.F64_mul(ap, am)
m:
	g = K
c:
	u = base.F64_div(g, base.F64_add(g, float64(2)))
	goto d
R:
	if uint32(D) < 1016070144 {
		K = e
		goto m
	}
	b = e
	p = 0
	I = float64(0)
	goto T
k:
	aD = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(e, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), e)))
	af = base.F64_convert_i32_s(aD)
	S = aD
	x = base.F64_mul(af, float64(1.9082149292705877e-10))
	y = base.F64_add(e, base.F64_mul(af, float64(-0.6931471803691238)))
	goto l
Q:
	if base.F64_ne(e, e) != 0 {
		K = e
		goto m
	}
	if P < 0 {
		goto aa
	}
	if base.F64_gt(e, float64(709.782712893384)) == 0 {
		goto k
	}
	g = base.F64_mul(e, float64(8.98846567431158e+307))
	goto c
aa:
	g = float64(-1)
	goto c
S:
	S = 1
	x = float64(1.9082149292705877e-10)
	y = base.F64_add(e, float64(-0.6931471803691238))
	goto l
U:
	g = base.F64_sub(b, base.F64_sub(base.F64_mul(b, ak), l))
	goto c
W:
	if base.F64_lt(b, float64(-0.25)) != 0 {
		goto ab
	}
	al = base.F64_sub(b, s)
	g = base.F64_add(base.F64_add(al, al), float64(1))
	goto c
V:
	g = base.F64_add(base.F64_mul(base.F64_sub(b, s), float64(0.5)), float64(-0.5))
	goto c
ab:
	g = base.F64_mul(base.F64_sub(s, base.F64_add(b, float64(0.5))), float64(-2))
	goto c
X:
	J = base.F64_add(base.F64_sub(b, s), float64(1))
	if p == 1024 {
		goto ac
	}
	an = base.F64_mul(J, am)
ad:
	g = base.F64_add(an, float64(-1))
	goto c
ac:
	an = base.F64_mul(base.F64_add(J, J), float64(8.98846567431158e+307))
	goto ad
Y:
	ap = base.F64_add(base.F64_sub(float64(1), ao), base.F64_sub(b, s))
	goto Z
q:
	if uint32(E) < 1016070144 {
		N = f
		goto g
	}
	c = f
	q = 0
	L = float64(0)
	goto s
e:
	aE = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(f, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), f)))
	aq = base.F64_convert_i32_s(aE)
	T = aE
	z = base.F64_mul(aq, float64(1.9082149292705877e-10))
	A = base.F64_add(f, base.F64_mul(aq, float64(-0.6931471803691238)))
	goto f
p:
	if base.F64_ne(f, f) != 0 {
		N = f
		goto g
	}
	if Q < 0 {
		goto ae
	}
	if base.F64_gt(f, float64(709.782712893384)) == 0 {
		goto e
	}
	h = base.F64_mul(f, float64(8.98846567431158e+307))
	goto a
ae:
	h = float64(-1)
	goto a
r:
	T = 1
	z = float64(1.9082149292705877e-10)
	A = base.F64_add(f, float64(-0.6931471803691238))
	goto f
t:
	h = base.F64_sub(c, base.F64_sub(base.F64_mul(c, av), n))
	goto a
v:
	if base.F64_lt(c, float64(-0.25)) != 0 {
		goto af
	}
	aw = base.F64_sub(c, t)
	h = base.F64_add(base.F64_add(aw, aw), float64(1))
	goto a
u:
	h = base.F64_add(base.F64_mul(base.F64_sub(c, t), float64(0.5)), float64(-0.5))
	goto a
af:
	h = base.F64_mul(base.F64_sub(t, base.F64_add(c, float64(0.5))), float64(-2))
	goto a
w:
	M = base.F64_add(base.F64_sub(c, t), float64(1))
	if q == 1024 {
		goto ag
	}
	ay = base.F64_mul(M, ax)
ah:
	h = base.F64_add(ay, float64(-1))
	goto a
ag:
	ay = base.F64_mul(base.F64_add(M, M), float64(8.98846567431158e+307))
	goto ah
x:
	aA = base.F64_add(base.F64_sub(float64(1), az), base.F64_sub(c, t))
	goto y
z:
	aB = base.F64_neg(u)
	goto A
}
func Fn28002(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, q, c, i, j, k int64
	var l, n, d, r, s, t, e, o, b, f, g, p int32
	h = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	q = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = q + base.I64_extend_i32_s(l-n)
	if base.B2i32(h != 0)&base.B2i32(h <= c) == 0 {
		goto b
	}
	e = l
	o = n
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = c + base.I64_extend_i32_s(o-e)
	return -1
d:
	i = c + 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if j == 0 {
		g = f
		goto a
	}
	k = j - i
	if base.I64_extend_i32_s(f-b) <= k {
		g = f
		goto a
	}
	g = b + base.I32_wrap_i64(k)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = g
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = i + base.I64_extend_i32_s(p-b)
	if uint32(b) <= uint32(p) {
		goto e
	}
f:
	return d
b:
	d = Fn27958(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	if 0 <= d {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = t
	o = s
	goto c
g:
	return 0
e:
	*(*uint8)(unsafe.Add(a, uint32(b-1))) = uint8(d)
	goto f
}
func Fn28029(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, d, t, e, f, l, u, n, o, p, g, h, v, i, q int32
	var j, k, r, w int32
	var c int64
	s = m.G0
	b = s - 32
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if d == 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if t != 0 {
		goto c
	}
	k = 0
d:
	r = k + 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0+k))))
	if w == d {
		k = r
		goto d
	}
	return r - 1
b:
	return 0
c:
	e = l1 + 1
	f = d
e:
	l = b + int32(uint32(f)>>3)&28
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = int32(int64(u) | int64(n<<(uint(f)%32)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if o != 0 {
		e = e + n
		f = o
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if p == 0 {
		j = l0
		goto a
	}
	g = l0
	h = p
f:
	v = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(h)>>3)&28)))
	if int32(uint32(v)>>(uint(h)%32))&1 == 0 {
		j = g
		goto a
	}
	i = g + 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if q != 0 {
		g = i
		h = q
		goto f
	}
	j = i
a:
	return j - l0
}
