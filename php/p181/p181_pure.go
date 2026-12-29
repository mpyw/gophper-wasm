//go:build !arm64 && !amd64

package p181

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p180"
	"unsafe"
)

func Fn88(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, W, X, e, Y, h, Z, q, i, o, aa, r, ab, ac, s, j int32
	var t, ad, f, g, u, ae, p, v, w, af, x, ag, y, z, A, k int32
	var B, l, C, D, E, F, G, H, b, c, I, J, K, L, N, O int32
	var P, Q, ah, n, ai, R, aj, ak, S, T, al, am, an, ao, U, V int32
	var ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = *(*int32)(unsafe.Add(a, uint32(d)+24))
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = Fn9490(m, (W-int32(uint32(X^-1)>>30)&1)<<4+56)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	h = e + 8
	Fn11602(m, h, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = q
	i = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if i == q {
		goto b
	}
	o = e + 40
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if aa&2 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if r == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+r)))
	s = ac
e:
	j = *(*int32)(unsafe.Add(a, uint32(s)))
	t = j + i<<4
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ad != 1 {
		goto f
	}
	A = i & 3
	if A != 0 {
		goto g
	}
	G = o
	H = j
h:
	if uint32((i-1)&268435455) < 3 {
		goto b
	}
	b = G
	c = H
i:
	as = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	I = 24
	au = *(*int64)(unsafe.Add(a, uint32(c+I)))
	*(*int64)(unsafe.Add(a, uint32(b+I))) = au
	J = 16
	av = *(*int64)(unsafe.Add(a, uint32(c+J)))
	*(*int64)(unsafe.Add(a, uint32(b+J))) = av
	K = 40
	aw = *(*int64)(unsafe.Add(a, uint32(c+K)))
	*(*int64)(unsafe.Add(a, uint32(b+K))) = aw
	L = 32
	ax = *(*int64)(unsafe.Add(a, uint32(c+L)))
	*(*int64)(unsafe.Add(a, uint32(b+L))) = ax
	N = 48
	ay = *(*int64)(unsafe.Add(a, uint32(c+N)))
	*(*int64)(unsafe.Add(a, uint32(b+N))) = ay
	O = 56
	az = *(*int64)(unsafe.Add(a, uint32(c+O)))
	*(*int64)(unsafe.Add(a, uint32(b+O))) = az
	P = -64
	Q = c - P
	if Q != t {
		b = b - P
		c = Q
		goto i
	}
b:
	Fn11608(m, h, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	n = l0 - 8
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if ai == 0 {
		goto d
	}
	R = Fn324(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	base.MemoryCopy(m, R, ak, int32(224))
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+60))
	if T != 0 {
		goto j
	}
	U = S
k:
	V = *(*int32)(unsafe.Add(a, uint32(U)+64))
	if V == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(ap)+64)) = V
d:
	return h
a:
	return 0
c:
	s = d + 32
	goto e
f:
	f = o
	g = j
l:
	u = 4
	ae = *(*int32)(unsafe.Add(a, uint32(g+u)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	v = 8
	w = *(*int32)(unsafe.Add(a, uint32(g+v)))
	*(*int32)(unsafe.Add(a, uint32(f+v))) = w
	*(*int32)(unsafe.Add(a, uint32(f+u))) = ae
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if w&65280 != 0 {
		goto m
	}
n:
	x = 12
	ag = *(*int32)(unsafe.Add(a, uint32(g+x)))
	*(*int32)(unsafe.Add(a, uint32(f+x))) = ag
	y = 16
	z = g + y
	if z != t {
		f = f + y
		g = z
		goto l
	}
	goto b
m:
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af + 1
	goto n
g:
	k = o
	B = A
	l = j
o:
	aq = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(k))) = ar
	C = 16
	D = k + C
	E = l + C
	F = B - 1
	if F != 0 {
		k = D
		B = F
		l = E
		goto o
	}
	G = D
	H = E
	goto h
j:
	al = Fn9499(m, T)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(an)+60)) = al
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	U = ao
	goto k
}
func Fn170(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, q, b, f, r, g, s, c, t, u, h, i, v, j, k, l int32
	var n, w, d, x, o, p, y, z, A, B int32
	e = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	f = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != f {
		goto c
	}
	c = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 6 {
		goto d
	}
	h = 1
	i = Fn9547(m, c, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i != 0 {
		d = i
		goto b
	}
	j = c
	k = 9
	l = h
	n = 4
e:
	Fn9530(m, k, l, 0, n, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	m.G0 = b + 16
	return
b:
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if o != 0 {
		goto g
	}
	p = 9749860
h:
	y = Fn293(m, d+16, x, b+12, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn171(m, l1, y, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto f
c:
	g = 1
	Fn9529(m, g, g)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		j = e
		k = f
		l = e
		n = 0
		goto e
	}
a:
	return
d:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	d = u
	goto b
g:
	p = o
	goto h
}
func Fn174(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, d, j, k, l, n, o, p, q, r, c, s int32
	var e int32
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 20
	if h == 8 {
		goto b
	}
	d = 0
c:
	j = Fn9566(m, g, d, 8556841, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
		goto d
	}
e:
	m.G0 = b + 32
	return
b:
	d = l0 + 16
	goto c
a:
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p = Fn175(m, l, n, o, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto f
	}
	e = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	e = 776
	goto g
}
func Fn587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, c, d, l, e, i, f, n, g, o, p, q, h, r, s, t int32
	var j, u, v, b int32
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	d = 1
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	e = Fn15875(m, l0+24, l)
	a = m.M
	if e == 0 {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if i == 0 {
		b = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+100))
	if f == 0 {
		b = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if n == 0 {
		b = d
		goto a
	}
	g = 0
	o = Fn590(m, e, f+24, l1, l2, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o != 0 {
		b = g
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q != 1 {
		goto c
	}
d:
	b = 1
a:
	m.G0 = c + 16
	return b
b:
	return 0
c:
	h = Fn418(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if h == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+12))
	j = Fn591(m, l0, h+16, t, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	Fn11805(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if j == 0 {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	goto d
e:
	Fn11805(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	b = g
	goto a
}
func Fn588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, c, j, d, k, l, n, f, o, p, q, g, r, h, s int32
	var e int32
	i = m.G0
	b = i - 32
	m.G0 = b
	c = Fn13571(m, 23311920)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	l = Fn13645(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 1 {
		goto d
	}
	p = Fn13644(m, c, l2, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	g = 0
	Fn9221(m, l0, g, 2, 1, 3, 9261896, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = g
f:
	Fn13530(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = h
b:
	m.G0 = b + 32
	return e
a:
	return 0
c:
	d = 0
	Fn9221(m, l0, d, 2, 1, 22, 8435166, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = d
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	f = 0
	Fn9221(m, l0, f, 2, 1, 3, 8597248, b+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = f
	goto f
e:
	e = c
	goto b
}
func Fn698(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, c, d, l, n, e, o, p, f, g, h, q, r int32
	var s, t, u, v int32
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = c - 72
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if l == 1 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 16
	return
d:
	Fn9528(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	return
e:
	n = *(*int32)(unsafe.Add(a, uint32(c-36)))
	if n != 0 {
		goto g
	}
	Fn11524(m, c-32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = c - 68
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto c
	}
	h = Fn20156(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	s = Fn19995(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	Fn697(m, d, h, 8574231, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	e = 0
	Fn11878(m, e, 8726134, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
c:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(v)
	goto f
}
func Fn804(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k int32
	c = m.G0
	b = c - 80
	m.G0 = b
	Fn7601(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 8930257
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8447606
	Fn7603(m, 2, b - -64)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9215640
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8603188
	Fn7603(m, 2, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8791739
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8600114
	Fn7603(m, 2, b+32)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9196555
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8671565
	Fn7603(m, 2, b+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9196555
	*(*int32)(unsafe.Add(a, uint32(b))) = 8671582
	Fn7603(m, 2, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn7604(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn9033(m, l0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 80
		return
	}
a:
	return
}
func Fn831(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, U, V, e, W, n, X, r, i, o, Y, s, Z, aa, t, j int32
	var u, ab, f, g, v, ac, p, w, x, ad, y, ae, z, A, B, k int32
	var C, l, D, E, F, G, H, I, b, c, J, K, L, N, O, P int32
	var Q, R, S, q, af, h, ag, ah, ai int32
	var T, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	U = *(*int32)(unsafe.Add(a, uint32(d)+24))
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = Fn9490(m, (U-int32(uint32(V^-1)>>30)&1)<<4 - -64)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	T = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(e))) = T
	n = e + 16
	Fn11602(m, n, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = r
	i = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if i == r {
		goto a
	}
	o = e + 48
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if Y&2 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if s == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+s)))
	t = aa
d:
	j = *(*int32)(unsafe.Add(a, uint32(t)))
	u = j + i<<4
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ab != 1 {
		goto e
	}
	B = i & 3
	if B != 0 {
		goto f
	}
	H = o
	I = j
g:
	if uint32((i-1)&268435455) < 3 {
		goto a
	}
	b = H
	c = I
h:
	al = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	J = 24
	an = *(*int64)(unsafe.Add(a, uint32(c+J)))
	*(*int64)(unsafe.Add(a, uint32(b+J))) = an
	K = 16
	ao = *(*int64)(unsafe.Add(a, uint32(c+K)))
	*(*int64)(unsafe.Add(a, uint32(b+K))) = ao
	L = 40
	ap = *(*int64)(unsafe.Add(a, uint32(c+L)))
	*(*int64)(unsafe.Add(a, uint32(b+L))) = ap
	N = 32
	aq = *(*int64)(unsafe.Add(a, uint32(c+N)))
	*(*int64)(unsafe.Add(a, uint32(b+N))) = aq
	O = 48
	ar = *(*int64)(unsafe.Add(a, uint32(c+O)))
	*(*int64)(unsafe.Add(a, uint32(b+O))) = ar
	P = 56
	as = *(*int64)(unsafe.Add(a, uint32(c+P)))
	*(*int64)(unsafe.Add(a, uint32(b+P))) = as
	Q = -64
	R = c - Q
	if R != u {
		b = b - Q
		c = R
		goto h
	}
a:
	S = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = S
	q = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	af = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = af + S
	h = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	if h != 0 {
		goto i
	}
j:
	ai = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ai
	return n
b:
	return 0
c:
	t = d + 32
	goto d
e:
	f = o
	g = j
k:
	v = 4
	ac = *(*int32)(unsafe.Add(a, uint32(g+v)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	w = 8
	x = *(*int32)(unsafe.Add(a, uint32(g+w)))
	*(*int32)(unsafe.Add(a, uint32(f+w))) = x
	*(*int32)(unsafe.Add(a, uint32(f+v))) = ac
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if x&65280 != 0 {
		goto l
	}
m:
	y = 12
	ae = *(*int32)(unsafe.Add(a, uint32(g+y)))
	*(*int32)(unsafe.Add(a, uint32(f+y))) = ae
	z = 16
	A = g + z
	if A != u {
		f = f + z
		g = A
		goto k
	}
	goto a
l:
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ad + 1
	goto m
f:
	k = o
	C = B
	l = j
n:
	aj = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(k))) = ak
	D = 16
	E = k + D
	F = l + D
	G = C - 1
	if G != 0 {
		k = E
		C = G
		l = F
		goto n
	}
	H = E
	I = F
	goto g
i:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ag&64 == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	goto j
o:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ah + 1
	goto p
}
func Fn836(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, k, d, l, e, f, n, o, g, p, c, q, r, h int32
	var s, t, u, v, w, x, y int32
	_, _ = u, x
	i = m.G0
	b = i - 16
	m.G0 = b
	j = Fn11544(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn11286(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = l0 - 16
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto b
	}
	c = f
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if q&64 != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
	h = 262
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+92))
	u = Fn11293(m, d, t, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	w = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = Fn11300(m, d, 8842042, 5, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 16
		return d
	}
a:
	return 0
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	o = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	g = Fn901(m, n, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	c = g
	goto c
d:
	h = 6
	goto e
}
func Fn878(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, d, e, n, f, g, o, p, h, q, c, r, s int32
	var i, t, u, v, w int32
	_ = v
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = Fn11261(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	f = d - 16
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto c
	}
	c = g
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if r&64 != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
	i = 262
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+92))
	v = Fn11293(m, e, u, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	m.G0 = b + 16
	return
b:
	Fn9528(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto g
	}
a:
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(d-8)))
	p = *(*int32)(unsafe.Add(a, uint32(d-12)))
	h = Fn901(m, o, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	c = h
	goto d
e:
	i = 6
	goto f
}
func Fn962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, c, i, d, e, f, g, h, j, b int32
	a = 0
	if l0 == a {
		b = a
		goto a
	}
	if uint32(l0-2147478848) < 2147483734 {
		b = a
		goto a
	}
	if uint32(l1-13) < 4294967284 {
		b = a
		goto a
	}
	if uint32(l2-32) < 4294967265 {
		b = a
		goto a
	}
	if l0 != -4714 {
		goto b
	}
	if uint32(l1) < 11 {
		b = a
		goto a
	}
	if l1 != 11 {
		goto b
	}
	if uint32(l2) < 25 {
		b = a
		goto a
	}
b:
	if l0 < 0 {
		goto c
	}
	c = 4800
d:
	i = base.B2i32(uint32(l1) < 3)
	d = c + l0 - i
	e = 100
	f = base.I32_div_u_s(d, e)
	g = 2
	if uint32(l1) < 3 {
		goto e
	}
	h = 65533
f:
	j = base.I32_div_u_s(((h+l1)*153+2)&65535, int32(5))
	b = l2 + int32(uint32((d-f*e)*1461)>>(uint(g)%32)) + int32(uint32(f*146097)>>(uint(g)%32)) + j - 32045
a:
	return b
c:
	c = 4801
	goto d
e:
	h = 9
	goto f
}
func Fn1040(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, f, n, o, p, g, q, h, r, d, c, e, s, t int32
	var u, v, w, x, y, i, j, z int32
	_ = v
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if k != 6 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = Fn21655(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if h == 0 {
		goto a
	}
	d = h
	c = 0
	e = q
e:
	s = Fn21658(m, d, l1+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		goto f
	}
c:
	if c == 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x&64 != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	i = y - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto a
	}
	j = c
g:
	Fn9443(m, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
a:
	return
d:
	b = Fn11655(m, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	f = Fn21655(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if f != 0 {
		goto h
	}
	if b == 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if o&64 != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	g = p - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g == 0 {
		j = b
		goto g
	}
	goto a
b:
	return
h:
	d = f
	c = b
	e = b
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = Fn21643(m, d, e+16, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn1080(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, s, d, i, j, e, t, f, k, u, v, w int32
	var l, x, y, c, g, n, z, h, A, B int32
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	q = Fn9565(m, p, 8496109, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if d == 0 {
		goto f
	}
	i = 1
	j = 0
	e = Fn12324(m, d, -1, j)
	a = m.M
	if e == j {
		f = i
		goto c
	}
	if d == e {
		f = i
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = base.B2i32(t&255 != 0)
c:
	k = f
g:
	if k != 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = Fn12490(m, 0, v, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l == 0 {
		goto i
	}
	c = s - 16
	g = 0
	if c == g {
		h = g
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		h = g
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	h = z
d:
	if h != 0 {
		goto j
	}
e:
	Fn397(m, c, l, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
f:
	k = -1
	goto g
h:
	Fn1206(m, 5, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
i:
	Fn1206(m, 11, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
j:
	Fn402(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1085(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, l, b, n, o, p, q, c, h, i, r, f, j, d, s int32
	var k, t, u, v, w, x, y, z, A, B int32
	_ = y
	e = 0
	if l0 == e {
		b = e
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		b = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	b = l
b:
	if b == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if o == 2 {
		goto e
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1560(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 0 {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if t != 2 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = Fn12502(m, u, d+16, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn12514(m, b, w)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
d:
	Fn1206(m, 11, 1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return -1
	}
a:
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn12623(m, p, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	goto f
g:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = 2
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if r == i {
		goto i
	}
	f = 3
j:
	if uint32(f) < uint32(h) {
		goto k
	}
	j = f
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	goto h
i:
	f = i
	goto j
k:
	j = h
	goto l
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn12541(m, b, d+16, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
}
func Fn1162(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, c, l, d, n, e, o, p, f, q, g, r int32
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	j = Fn9565(m, i, 8702515, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c == 0 {
		goto c
	}
	if c < 0 {
		goto d
	}
	e = l0 + 16
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = Fn1160(m, e, l2, o, c, p, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f != -1 {
		goto e
	}
	g = 0
f:
	Fn1163(m, e, l1, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	Fn9543(m, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	d = 0
	Fn8929(m, d, 2, 8750994, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	g = f
	goto f
}
func Fn1262(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, x, y, c, i, j, z, A, e, k, B, C, f int32
	var l, D, E, n, o, p, F, d, g, h, G, H, I, J, q, r int32
	var s, t, K, L, N, O, P int32
	u = m.G0
	b = u - 48
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 36
	x = Fn9565(m, v, 9067800, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 11 {
		goto f
	}
	e = i
g:
	if e == 10 {
		goto h
	}
	f = e
i:
	if f == 9 {
		goto j
	}
	n = f
k:
	o = -1
	if n != 8 {
		g = o
		goto d
	}
	p = 8
	F = Fn11678(m, c+16, p, 8884569, p)
	a = m.M
	if F != 0 {
		g = o
		goto d
	}
	d = 4
c:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = d
	g = 0
d:
	if g != 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	O = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn1264(m, l0, l1, N, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
f:
	j = 11
	z = Fn11678(m, c+16, j, 8674942, j)
	a = m.M
	if z == 0 {
		d = 1
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = A
	goto g
h:
	k = 10
	B = Fn11678(m, c+16, k, 8674931, k)
	a = m.M
	if B == 0 {
		d = 2
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = C
	goto i
j:
	l = 9
	D = Fn11678(m, c+16, l, 8884912, l)
	a = m.M
	if D == 0 {
		d = 3
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = E
	goto k
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if G == 0 {
		goto m
	}
	q = 12
	r = *(*int32)(unsafe.Add(a, uint32(h-q)))
	if r != 0 {
		goto n
	}
e:
	t = 9909848
o:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	Fn1206(m, q, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
m:
	H = *(*int32)(unsafe.Add(a, uint32(h)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	Fn11878(m, 0, 9036108, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
n:
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s != 0 {
		t = s
		goto o
	}
	goto e
	goto e
}
func Fn1264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, c, d, e, l, n, o, f, g, h, p, q, r, s, i int32
	var j, t, u int32
	k = m.G0
	b = k - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = c - 16
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	g = f - 16
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = Fn1265(m, l2, s, d, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if j == 0 {
		goto e
	}
	if 4294967293 < uint32(j) {
		goto a
	}
	Fn1511(m, i, l1, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	Fn11878(m, 0, 9036108, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto a
	}
b:
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	Fn11878(m, 0, 9036108, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
}
func Fn1285(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, j, b, k, l, f, n, c, d, o, h, i int32
	e = 0
	if l0 == e {
		b = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		b = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	b = j
a:
	if b == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if l != 3 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if f == 0 {
		goto d
	}
	c = Fn28022(m, f)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	h = d + 16
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(c+h))) = uint8(i)
	return i
b:
	Fn1206(m, 11, 1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return -1
	}
e:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	n = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	return 0
f:
	base.MemoryCopy(m, h, f, c)
	goto g
}
func Fn1296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, g, h, d, i, j, k, l, n, o, p, q, e, r, s int32
	var t, u, v, c int32
	f = m.G0
	b = f - 32
	m.G0 = b
	if l1 == 0 {
		goto c
	}
	Fn1445(m, b+16, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch k {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn1450(m, t, u, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = l3
b:
	m.G0 = b + 32
	return c
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	d = 0
	Fn11878(m, d, 9035279, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		c = d
		goto b
	}
a:
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn1295(m, b+24, p, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if e != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 1
	c = l3
	goto b
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn11879(m, n, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 0
	goto b
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn1511(m, e, l3, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = l3
	goto b
}
func Fn1384(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, l, b, n, h, i, f, c, d, o, j, k int32
	e = 0
	if l0 == e {
		b = e
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		b = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	b = l
b:
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 18 < uint32(h) {
		goto a
	}
	if int32(1)<<(uint(h)%32)&262150 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if i == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if f == 0 {
		goto a
	}
	c = Fn28022(m, f)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(k)
	return k
c:
	Fn1206(m, 11, 1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return -1
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return 0
e:
	base.MemoryCopy(m, j, f, c)
	goto f
}
func Fn1506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, y, l, b, z, n, o, A, B, g, h, C, p, i, q, c int32
	var d, D, r, E, F, s, j, t, k, e, G, f, H, u, I, J int32
	var K, v, L, N, w, O int32
	_ = A
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < 0 {
		goto g
	}
	l = l0 - 8
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	if b == 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	if z != b {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if n != 0 {
		u = n
		goto h
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto i
	}
	g = o
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(h+(C|g)<<2)))
	if p == -1 {
		goto k
	}
	i = p + h
	q = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if q == l1 {
		k = i
		goto d
	}
	c = i
	d = q
l:
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D != g {
		goto a
	}
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if r != E {
		goto a
	}
	F = Fn28009(m, d+16, l1+16, r)
	a = m.M
	if F == 0 {
		k = c
		goto d
	}
a:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s == -1 {
		goto m
	}
	j = s + h
	t = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if t != l1 {
		c = j
		d = t
		goto l
	}
	k = j
d:
	e = k
e:
	if e != 0 {
		goto n
	}
	f = 0
o:
	if l3 != 0 {
		goto p
	}
q:
	if f == 0 {
		goto b
	}
	u = f
h:
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l0-16, l4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	if J != 0 {
		goto r
	}
	v = l4
s:
	w = v
t:
	O = m.G0
	m.G0 = O + 32
	return w
g:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	L = Fn11558(m, l0, l1, l2, l3, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	w = L
	goto t
i:
	A = Fn11774(m, l1)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = B
	goto j
k:
	e = 0
	goto e
m:
	e = 0
	goto e
n:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	f = G
	goto o
p:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l3))) = H
	goto q
f:
	return 0
r:
	v = 25638056
	goto s
}
func Fn1551(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, k, s, b, d, e, l, n, t, f, h, i, j, o, u, p int32
	var c, q, v, g, w int32
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r == 1 {
		goto e
	}
f:
	return
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if k != 0 {
		goto g
	}
h:
	Fn12548(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto f
g:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b = k
	d = 0
i:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l == 0 {
		goto j
	}
	n = Fn12547(m, s, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if n == 0 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if h == f {
		goto l
	}
	if h == 0 {
		goto m
	}
	if f == 0 {
		goto n
	}
	i = h
	j = f
o:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if o != u {
		goto p
	}
	p = 1
	if o != 0 {
		i = i + p
		j = j + p
		goto o
	}
	c = 1
a:
	if c != 0 {
		goto d
	}
	g = b
c:
	if e != 0 {
		b = e
		d = g
		goto i
	}
	goto h
j:
	g = b
	goto c
b:
	return
k:
	g = b
	goto c
d:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if d == q {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e
r:
	Fn370(m, l0, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	g = d
	goto c
l:
	c = 1
	goto a
m:
	c = 0
	goto a
n:
	c = 0
	goto a
p:
	c = 0
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = e
	goto r
}
func Fn1567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, B, Y, h, q, r, C, Z, aa, D, ab, d, E, F, ac, G int32
	var b, H, e, f, I, l, s, J, K, t, g, u, i, L, v, N int32
	var O, n, o, P, Q, ad, R, S, ae, w, x, y, T, af, U, j int32
	var z, A, V, ag, W, k, X, p, ah int32
	c = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if B == c {
		d = c
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if Y != 13 {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
		d = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	if q == r {
		goto j
	}
	if q&1 != 0 {
		goto k
	}
	C = q
l:
	if C != 0 {
		d = c
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aa = Fn12692(m, Z, r)
	a = m.M
	if aa == 0 {
		d = c
		goto a
	}
	D = 1
	ab = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ab != 0 {
		d = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	d = D
a:
	E = d
m:
	if E != 0 {
		goto n
	}
	b = l1
o:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if H == 0 {
		p = c
		goto e
	}
	e = H
p:
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if I == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if l == 0 {
		goto g
	}
	s = Fn28022(m, l)
	a = m.M
	if s == 0 {
		goto q
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if J == 0 {
		goto r
	}
	K = 1
	t = b + K
	g = l
	u = s - K
	i = J
s:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if i != L {
		n = g
		o = i
		goto f
	}
	if L == 0 {
		n = g
		o = i
		goto f
	}
	if u == 0 {
		n = g
		o = i
		goto f
	}
	v = 1
	N = g + v
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if O != 0 {
		t = t + v
		g = N
		u = u - v
		i = O
		goto s
	}
	n = N
	o = 0
f:
	P = n
	Q = o
t:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	R = Q - ad
u:
	if R != 0 {
		goto b
	}
	S = b + s
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if ae != 58 {
		goto b
	}
	w = S + 1
	if w == f {
		goto v
	}
	if w == 0 {
		goto w
	}
	if f == 0 {
		goto x
	}
	x = w
	y = f
y:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if T != af {
		goto z
	}
	U = 1
	if T != 0 {
		x = x + U
		y = y + U
		goto y
	}
	j = 1
c:
	if j == 0 {
		goto b
	}
	p = e
e:
	if l1 != b {
		goto A
	}
h:
	return p
j:
	E = 1
	goto m
k:
	C = 0
	goto l
n:
	F = Fn11711(m, l1, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto i
	}
	if F != 0 {
		goto B
	}
	G = l1
C:
	b = G
	goto o
i:
	return 0
B:
	G = F
	goto C
D:
	p = c
	goto e
b:
	X = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if X != 0 {
		e = X
		goto p
	}
	goto D
g:
	if f == b {
		goto E
	}
	if f == 0 {
		goto F
	}
	if b == 0 {
		goto G
	}
	z = f
	A = b
H:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if V != ag {
		goto I
	}
	W = 1
	if V != 0 {
		z = z + W
		A = A + W
		goto H
	}
	k = 1
d:
	if k == 0 {
		goto b
	}
	p = e
	goto e
q:
	R = 0
	goto u
r:
	P = l
	Q = 0
	goto t
v:
	j = 1
	goto c
w:
	j = 0
	goto c
x:
	j = 0
	goto c
z:
	j = 0
	goto c
E:
	k = 1
	goto d
F:
	k = 0
	goto d
G:
	k = 0
	goto d
I:
	k = 0
	goto d
A:
	Fn9443(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto i
	}
	goto h
	goto h
}
func Fn1577(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, d, i, j, e, s, f, k, t, u, v, l int32
	var w, x, y, c, g, n, z, h, A, B int32
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	q = Fn9565(m, p, 8496109, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if d == 0 {
		goto f
	}
	i = 1
	j = 0
	e = Fn12324(m, d, -1, j)
	a = m.M
	if e == j {
		f = i
		goto c
	}
	if d == e {
		f = i
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = base.B2i32(s&255 != 0)
c:
	k = f
g:
	if k != 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = Fn12495(m, 0, u, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = y - 16
	g = 0
	if c == g {
		h = g
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		h = g
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	h = z
d:
	if h != 0 {
		goto j
	}
e:
	Fn397(m, c, l, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
f:
	k = -1
	goto g
h:
	Fn1206(m, 5, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
i:
	Fn1206(m, 11, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
j:
	Fn402(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1588(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, d, Y, Z, l, h, aa, ab, n, o, ac, E, ad, p, q, ae int32
	var F, r, G, H, b, e, af, I, ag, s, t, ah, J, ai, u, v int32
	var aj, K, c, L, ak, al, w, x, am, N, y, z, an, O, f, P int32
	var Q, ao, i, g, ap, R, aq, A, B, ar, S, as, C, D, at, T int32
	var j, au, U, V, av, k, aw, ax, W int32
	_ = ao
	X = m.G0
	d = X - 16
	m.G0 = d
	Fn1589(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto j
	}
	if l2 < 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(Z) <= uint32(l2) {
		goto e
	}
	l = d + 12
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aa&4 != 0 {
		goto k
	}
	if h != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
f:
	if l2 != 0 {
		goto m
	}
n:
	ao = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = ap & 4
	if R != 0 {
		goto o
	}
	if uint32(i) <= uint32(g) {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = g
	D = as + g*24 + 8
p:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if at != 0 {
		j = C
		goto g
	}
	T = C + 1
	if i != T {
		C = T
		D = D + 24
		goto p
	}
a:
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aw&64 != 0 {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ax + 1
	W = 262
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
s:
	m.G0 = d + 16
	return
j:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto s
d:
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	goto f
h:
	r = h
	goto d
l:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = 0
	q = ad + 8
t:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ae != 0 {
		r = p
		goto d
	}
	F = p + 1
	if h != F {
		p = F
		q = q + 24
		goto t
	}
	goto h
u:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = 0
	o = ab + 8
v:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ac != 0 {
		r = n
		goto d
	}
	E = n + 1
	if h != E {
		n = E
		o = o + 16
		goto v
	}
	goto h
k:
	if h != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	goto f
m:
	G = l2 + 1
w:
	H = d + 12
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(a, uint32(H)))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = af & 4
	if I != 0 {
		goto x
	}
	if uint32(b) <= uint32(e) {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = e
	v = ai + e*24 + 8
y:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aj != 0 {
		c = u
		goto i
	}
	K = u + 1
	if b != K {
		u = K
		v = v + 24
		goto y
	}
b:
	P = 1
	Q = G - P
	if uint32(P) < uint32(Q) {
		G = Q
		goto w
	}
	goto n
i:
	if uint32(b) <= uint32(c) {
		goto b
	}
	L = b - 1
	if I != 0 {
		goto z
	}
	if c == L {
		f = b
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = al + c*24 + 32
	z = c + 1
A:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if an == 0 {
		goto B
	}
	f = z
c:
	*(*int32)(unsafe.Add(a, uint32(H))) = f
	goto b
x:
	if uint32(b) <= uint32(e) {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = e
	t = ag + e<<4 + 8
C:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ah != 0 {
		c = s
		goto i
	}
	J = s + 1
	if b != J {
		s = J
		t = t + 16
		goto C
	}
	goto b
D:
	w = ak + c<<4 + 24
	x = c + 1
E:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if am == 0 {
		goto F
	}
	f = x
	goto c
z:
	if c == L {
		f = b
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	goto D
F:
	N = x + 1
	if N != b {
		w = w + 16
		x = N
		goto E
	}
	f = b
	goto c
B:
	O = z + 1
	if O != b {
		y = y + 24
		z = O
		goto A
	}
	f = b
	goto c
g:
	if uint32(i) <= uint32(j) {
		goto a
	}
	if R != 0 {
		goto G
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = au + j*24
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if V != 0 {
		goto H
	}
	av = *(*int32)(unsafe.Add(a, uint32(U)+16))
	*(*int32)(unsafe.Add(a, 0)) = av
I:
	goto a
o:
	if uint32(i) <= uint32(g) {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = g
	B = aq + g<<4 + 8
J:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ar != 0 {
		j = A
		goto g
	}
	S = A + 1
	if i != S {
		A = S
		B = B + 16
		goto J
	}
	goto a
G:
	*(*int32)(unsafe.Add(a, 0)) = j
	goto I
H:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = V
	goto a
q:
	W = 6
	goto r
}
func Fn1595(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, t, G, u, H, c, I, v, w, J, x, d, y, K, L, h int32
	var i, j, k, N, b, O, l, P, z, Q, R, n, o, S, A, p int32
	var B, e, f, T, C, U, V, D, q, E, r, s, F int32
	_ = Q
	g = 0
	t = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != t {
		goto g
	}
	c = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I != 6 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x != 0 {
		d = x
		goto d
	}
	b = 0
i:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = O - 72
	Fn1589(m, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z == 0 {
		goto j
	}
	n = z
k:
	o = *(*int32)(unsafe.Add(a, uint32(l)+16))
	S = *(*int32)(unsafe.Add(a, uint32(l)+12))
	A = *(*int32)(unsafe.Add(a, uint32(o+(S|n)<<2)))
	if A == -1 {
		goto l
	}
	p = A + o
	B = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if B == b {
		r = p
		goto e
	}
	e = p
	f = B
m:
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if T != n {
		goto b
	}
	if f == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if C != U {
		goto b
	}
	V = Fn28009(m, f+16, b+16, C)
	a = m.M
	if V == 0 {
		r = e
		goto e
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if D == -1 {
		goto n
	}
	q = D + o
	E = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if E != b {
		e = q
		f = E
		goto m
	}
	r = q
e:
	s = r
f:
	if s != 0 {
		goto o
	}
	F = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	return
c:
	Fn9530(m, h, k, 0, j, i)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return
g:
	u = 1
	Fn9529(m, u, u)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		h = t
		i = g
		j = g
		k = g
		goto c
	}
a:
	return
d:
	y = 16
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = Fn28022(m, d+y)
	a = m.M
	if K == L {
		b = d
		goto i
	}
	h = 9
	i = c
	j = y
	k = 1
	goto c
h:
	v = 1
	w = Fn9547(m, c, v)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if w != 0 {
		d = w
		goto d
	}
	h = 9
	i = c
	j = 16
	k = v
	goto c
j:
	Q = Fn11774(m, b)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = R
	goto k
l:
	s = 0
	goto f
n:
	s = 0
	goto f
o:
	F = 3
	goto p
}
func Fn1597(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, b, c, l, n, f, g, d, o, p, q, r, h, s, i int32
	var t, j int32
	e = 0
	if l1 == e {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	b = l0
	c = e
c:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if l != 6 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = f + 16
	o = Fn28022(m, d)
	a = m.M
	if g != o {
		goto e
	}
	if g == 0 {
		goto f
	}
	r = Fn28017(m, d, k)
	a = m.M
	h = r + d
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if s != 0 {
		goto g
	}
	i = 0
h:
	if i != 0 {
		goto i
	}
	j = c + 1
	if l1 != j {
		b = b + 16
		c = j
		goto c
	}
	return 1
b:
	return 1
d:
	Fn9535(m, c+1, 4, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
e:
	Fn9538(m, c+1, 8540610, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
f:
	Fn1205(m, 12, 8687205, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
g:
	i = h
	goto h
i:
	Fn1205(m, 5, 8874709, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
}
func Fn1628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b, h, i, f, j, k, g, l, e, d, n, o, p, q int32
	_ = p
	c = m.G0
	b = c + -64
	m.G0 = b
	h = 29550
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(h)
b:
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	f = Fn9116(m, c+-48|2, 30, 8433263, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = k + 1
	g = f + 2
	l = Fn11258(m, l1, c+-48, g)
	a = m.M
	if l != 0 {
		goto b
	}
	e = f + 3
	d = Fn9490(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
d:
	Fn1622(m, l0, d, 1, l2, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	p = Fn11298(m, l1, d, g, c+-16)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = b - -64
		return d
	}
a:
	return 0
c:
	base.MemoryCopy(m, d, c+-48, e)
	goto d
}
func Fn1634(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, p, h, B, q, C, D, r, s, E, i, t, F, G, j int32
	var k, H, u, l, v, c, d, I, w, J, K, x, n, y, o, e int32
	var L, f, N, z, O, P, Q, R, g int32
	_, _ = F, Q
	A = m.G0
	b = A - 16
	m.G0 = b
	if l1 == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r == 0 {
		goto g
	}
	i = r
h:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto i
	}
	j = t
j:
	k = *(*int32)(unsafe.Add(a, uint32(i)+16))
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	u = *(*int32)(unsafe.Add(a, uint32(k+(H|j)<<2)))
	if u == -1 {
		goto k
	}
	l = u + k
	v = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if v == l1 {
		o = l
		goto d
	}
	c = l
	d = v
l:
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if I != j {
		goto b
	}
	if d == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w != J {
		goto b
	}
	K = Fn28009(m, d+16, l1+16, w)
	a = m.M
	if K == 0 {
		o = c
		goto d
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x == -1 {
		goto m
	}
	n = x + k
	y = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if y != l1 {
		c = n
		d = y
		goto l
	}
	o = n
d:
	e = o
e:
	if e != 0 {
		goto n
	}
	f = Fn9467(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	z = 0
	Fn11260(m, f, z, 1116, z)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Q = Fn11292(m, P, l1, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = f
c:
	m.G0 = b + 16
	return g
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p != 0 {
		g = p
		goto c
	}
	h = Fn9467(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	q = 0
	Fn11260(m, h, q, 1116, q)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		*(*int32)(unsafe.Add(a, uint32(h)+44)) = 0
		D = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = D
		goto c
	}
a:
	return 0
g:
	s = Fn11261(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	i = s
	goto h
i:
	F = Fn11774(m, l1)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = G
	goto j
k:
	e = 0
	goto e
m:
	e = 0
	goto e
n:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	g = L
	goto c
}
func Fn1651(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, x, y, z, j, k, A, d, l, B, C, b, n, D, o, E int32
	var F, G, p, q, H, e, r, I, J, c, s, K, t, u, f, g int32
	var L, v, h, w, N int32
	i = 0
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < i {
		goto f
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch z - 7 {
	case 0:
		goto g
	case 1:
		goto h
	default:
		h = i
	}
c:
	w = h
i:
	N = m.G0
	m.G0 = N + 32
	return w
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = 0
	goto c
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if l == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b = C
	n = l
j:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if D != 0 {
		goto k
	}
l:
	v = n - 1
	if v != 0 {
		b = b + (B<<1&8 ^ 24)
		n = v
		goto j
	}
	goto a
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j-12)))
	if k == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if A != l1 {
		goto a
	}
	w = j - 16
	goto i
k:
	o = 0
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < o {
		goto m
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch G - 7 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		f = o
	}
d:
	g = f
p:
	L = m.G0
	m.G0 = L + 32
	if g != 0 {
		h = g
		goto c
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = 0
	goto d
n:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if r == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c = J
	s = r
q:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if K != 0 {
		goto r
	}
e:
	u = s - 1
	if u != 0 {
		c = c + (I<<1&8 ^ 24)
		s = u
		goto q
	}
	goto b
o:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(p-12)))
	if q == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if H != l1 {
		goto b
	}
	g = p - 16
	goto p
r:
	t = Fn1651(m, c, l1)
	a = m.M
	if t != 0 {
		f = t
		goto d
	}
	goto e
	goto e
}
func Fn1726(m *base.Module, l0 int32, l1 int32, l2 int64) int64 {
	b := m.M
	var f, c, g, d, h, i int32
	var e, a int64
	f = m.G0
	c = f - 16
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if g&8 != 0 {
		a = l2
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+6)))
	switch d - 1 {
	case 0:
		goto b
	case 1, 6, 9:
		goto c
	case 2, 4, 12, 16, 17, 18, 19, 23, 24, 25, 26, 27, 28, 29, 30, 31, 35, 36, 37, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 60:
		a = l2
		goto a
	case 3, 5, 7, 8, 10, 11, 13, 14, 15, 20, 21, 22, 32, 33, 34, 54, 55, 56, 57, 58, 59:
		goto d
	default:
	}
	e = 4294967295
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+40)))
	if h&64 == 0 {
		a = e
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	Fn1776(m, 9326334, c)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	a = e
a:
	m.G0 = c + 16
	return a
d:
	a = base.I64_extend32_s(l2)
	goto a
c:
	a = base.I64_extend16_s(l2)
	goto a
b:
	a = base.I64_extend8_s(l2)
	goto a
e:
	return 0
}
func Fn1959(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, g, h, i, j, k, l, n, b, o, p, e int32
	var d int64
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	h = Fn9565(m, 1, 9069318, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != -1 {
		goto b
	}
c:
	m.G0 = c + 16
	return
a:
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k-8)))
	n = m.G0
	b = n - 48
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -1077936128
	*(*int32)(unsafe.Add(a, uint32(b))) = 1069547520
	o = Fn1985(m, l, b, float32(1), float32(127))
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.G0 = b + 48
	if o == 1 {
		goto d
	}
	e = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	goto c
d:
	e = 3
	goto e
}
func Fn2088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var a9, Z, ba, bb, bc, bd, v, aa, j, p, h, J, be, bf, K, ab int32
	var ac, bg, ad, bh, L, ae, af, bi, bj, N, ag, ah, bk, bl, ai, q int32
	var t, u, O, aj, ak, r, al, am, an, ao, ap, bm, B, w, e, bn int32
	var x, bo, y, bp, z, A, bq, aq, br, C, bs, bt, bu, bv, ar, bw int32
	var D, bx, by, bz, bA, as, bB, E, bC, bD, bE, bF, at, bG, F, bH int32
	var bI, bJ, bK, au, av, aw, s, ax, ay, az, aA, aB, bL, bM, bN, bO int32
	var bP, aC, b, c, d, bQ, aD, bR, aE, bS, aF, bT, aG, bU, aH, bV int32
	var aI, bW, aJ, bX, aK, bY, aL, bZ, aM, b0, aN, b1, aO, b2, aP, b3 int32
	var aQ, b4, aR, b5, aS, b6, aT, b7, aU, b8, aV, b9, P, G, Q, f int32
	var aW, R, ca, k, i, cb, g, aX, cc, cd, aY, ce, cf, aZ, cg, ch int32
	var a0, ci, cj, a1, ck, cl, a2, cm, cn, a3, a4, co, cp, a5, a6, S int32
	var l, n, H, cq, cr, T, cs, a7, ct, U, cu, cv, V, cw, cx, W int32
	var cy, cz, X, cA, cB, Y, cC, cD, o, I, cE, a8, cF int32
	if l3 == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = 8
	*(*int32)(unsafe.Add(a, uint32(l0+a9))) = int32(uint32((l4^base.I32_rotr(l4, int32(16)))&-16711936)>>(uint(Z)%32)) ^ base.I32_rotr(l4, Z)
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0+ba)+4)) = bb
	if l4 == 0 {
		goto c
	}
	if l4 == 0 {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, l0+bc+8, l3, l4)
c:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = l0 + bd
	aa = 4
	j = v + aa
	p = l4 + aa
	h = 0
	if j == h {
		goto h
	}
	J = -1
	if 23 <= uint32(p) {
		goto i
	}
	P = j
	G = p
	Q = J
j:
	if 8 <= uint32(G) {
		goto k
	}
	l = P
	n = G
	H = Q
l:
	if n == 0 {
		o = H
		goto a
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	cr = *(*int32)(unsafe.Add(a, uint32((cq^H)&255<<2)+uint32(_consts[11])))
	T = cr ^ int32(uint32(H)>>8)
	if n == 1 {
		o = T
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	a7 = 2
	ct = *(*int32)(unsafe.Add(a, uint32((cs^T)&255<<(uint(a7)%32))+uint32(_consts[11])))
	U = ct ^ int32(uint32(T)>>8)
	if n == a7 {
		o = U
		goto a
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	cv = *(*int32)(unsafe.Add(a, uint32((cu^U)&255<<2)+uint32(_consts[11])))
	V = cv ^ int32(uint32(U)>>8)
	if n == 3 {
		o = V
		goto a
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	cx = *(*int32)(unsafe.Add(a, uint32((cw^V)&255<<2)+uint32(_consts[11])))
	W = cx ^ int32(uint32(V)>>8)
	if n == 4 {
		o = W
		goto a
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	cz = *(*int32)(unsafe.Add(a, uint32((cy^W)&255<<2)+uint32(_consts[11])))
	X = cz ^ int32(uint32(W)>>8)
	if n == 5 {
		o = X
		goto a
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	cB = *(*int32)(unsafe.Add(a, uint32((cA^X)&255<<2)+uint32(_consts[11])))
	Y = cB ^ int32(uint32(X)>>8)
	if n == 6 {
		o = Y
		goto a
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	cD = *(*int32)(unsafe.Add(a, uint32((cC^Y)&255<<2)+uint32(_consts[11])))
	o = cD ^ int32(uint32(Y)>>8)
a:
	I = o ^ -1
m:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = 8
	*(*int32)(unsafe.Add(a, uint32(l0+cE+l4)+8)) = int32(uint32((I^base.I32_rotr(I, int32(16)))&-16711936)>>(uint(a8)%32)) ^ base.I32_rotr(I, a8)
	cF = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l4 + cF + 12
	return 0
g:
	return -6
h:
	I = 0
	goto m
i:
	if j&3 == 0 {
		q = j
		t = p
		u = J
		goto b
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	bf = *(*int32)(unsafe.Add(a, uint32((be^J)&255<<2)+uint32(_consts[11])))
	K = bf ^ 16777215
	ab = v + 5
	ac = p - 1
	if ac == 0 {
		goto d
	}
	if ab&3 == 0 {
		goto d
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	ad = 2
	bh = *(*int32)(unsafe.Add(a, uint32((bg^K)&255<<(uint(ad)%32))+uint32(_consts[11])))
	L = bh ^ int32(uint32(K)>>8)
	ae = v + 6
	af = p - ad
	if af == 0 {
		goto e
	}
	if ae&3 == 0 {
		goto e
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	bj = *(*int32)(unsafe.Add(a, uint32((bi^L)&255<<2)+uint32(_consts[11])))
	N = bj ^ int32(uint32(L)>>8)
	ag = v + 7
	ah = p - 3
	if ah == 0 {
		goto f
	}
	if ag&3 == 0 {
		goto f
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	bl = *(*int32)(unsafe.Add(a, uint32((bk^N)&255<<2)+uint32(_consts[11])))
	ai = 8
	q = v + ai
	t = p - 4
	u = bl ^ int32(uint32(N)>>(uint(ai)%32))
b:
	O = base.I32_div_u_s(t, int32(20))
	aj = O - 1
	if aj == 0 {
		goto n
	}
	ak = u
	r = q
	al = h
	am = h
	an = h
	ao = h
	ap = aj
o:
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	B = bm ^ ak
	w = 22
	e = 1020
	bn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(w)%32))&e)+uint32(_consts[12])))
	x = 14
	bo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(x)%32))&e)+uint32(_consts[13])))
	y = 6
	bp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(y)%32))&e)+uint32(_consts[14])))
	z = 255
	A = 2
	bq = *(*int32)(unsafe.Add(a, uint32(B&z<<(uint(A)%32))+uint32(_consts[15])))
	aq = bn ^ (bo ^ (bp ^ bq))
	br = *(*int32)(unsafe.Add(a, uint32(r+16)))
	C = br ^ ao
	bs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(w)%32))&e)+uint32(_consts[12])))
	bt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(x)%32))&e)+uint32(_consts[13])))
	bu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(y)%32))&e)+uint32(_consts[14])))
	bv = *(*int32)(unsafe.Add(a, uint32(C&z<<(uint(A)%32))+uint32(_consts[15])))
	ar = bs ^ (bt ^ (bu ^ bv))
	bw = *(*int32)(unsafe.Add(a, uint32(r+12)))
	D = bw ^ an
	bx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(w)%32))&e)+uint32(_consts[12])))
	by = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(x)%32))&e)+uint32(_consts[13])))
	bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(y)%32))&e)+uint32(_consts[14])))
	bA = *(*int32)(unsafe.Add(a, uint32(D&z<<(uint(A)%32))+uint32(_consts[15])))
	as = bx ^ (by ^ (bz ^ bA))
	bB = *(*int32)(unsafe.Add(a, uint32(r+8)))
	E = bB ^ al
	bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(w)%32))&e)+uint32(_consts[12])))
	bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(x)%32))&e)+uint32(_consts[13])))
	bE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(y)%32))&e)+uint32(_consts[14])))
	bF = *(*int32)(unsafe.Add(a, uint32(E&z<<(uint(A)%32))+uint32(_consts[15])))
	at = bC ^ (bD ^ (bE ^ bF))
	bG = *(*int32)(unsafe.Add(a, uint32(r+4)))
	F = bG ^ am
	bH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(w)%32))&e)+uint32(_consts[12])))
	bI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(x)%32))&e)+uint32(_consts[13])))
	bJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(y)%32))&e)+uint32(_consts[14])))
	bK = *(*int32)(unsafe.Add(a, uint32(F&z<<(uint(A)%32))+uint32(_consts[15])))
	au = bH ^ (bI ^ (bJ ^ bK))
	av = ap - 1
	if av != 0 {
		ak = aq
		r = r + 20
		al = at
		am = au
		an = as
		ao = ar
		ap = av
		goto o
	}
	aw = 20
	s = q + O*aw - aw
	ax = aq
	ay = at
	az = au
	aA = as
	aB = ar
p:
	bL = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	aC = bP ^ ax
	b = 8
	c = 255
	d = 2
	bQ = *(*int32)(unsafe.Add(a, uint32(aC&c<<(uint(d)%32))+uint32(_consts[11])))
	aD = int32(uint32(aC)>>(uint(b)%32)) ^ bQ
	bR = *(*int32)(unsafe.Add(a, uint32(aD&c<<(uint(d)%32))+uint32(_consts[11])))
	aE = int32(uint32(aD)>>(uint(b)%32)) ^ bR
	bS = *(*int32)(unsafe.Add(a, uint32(aE&c<<(uint(d)%32))+uint32(_consts[11])))
	aF = int32(uint32(aE)>>(uint(b)%32)) ^ bS
	bT = *(*int32)(unsafe.Add(a, uint32(aF&c<<(uint(d)%32))+uint32(_consts[11])))
	aG = bO ^ (bT ^ az) ^ int32(uint32(aF)>>(uint(b)%32))
	bU = *(*int32)(unsafe.Add(a, uint32(aG&c<<(uint(d)%32))+uint32(_consts[11])))
	aH = int32(uint32(aG)>>(uint(b)%32)) ^ bU
	bV = *(*int32)(unsafe.Add(a, uint32(aH&c<<(uint(d)%32))+uint32(_consts[11])))
	aI = int32(uint32(aH)>>(uint(b)%32)) ^ bV
	bW = *(*int32)(unsafe.Add(a, uint32(aI&c<<(uint(d)%32))+uint32(_consts[11])))
	aJ = int32(uint32(aI)>>(uint(b)%32)) ^ bW
	bX = *(*int32)(unsafe.Add(a, uint32(aJ&c<<(uint(d)%32))+uint32(_consts[11])))
	aK = bN ^ (bX ^ ay) ^ int32(uint32(aJ)>>(uint(b)%32))
	bY = *(*int32)(unsafe.Add(a, uint32(aK&c<<(uint(d)%32))+uint32(_consts[11])))
	aL = int32(uint32(aK)>>(uint(b)%32)) ^ bY
	bZ = *(*int32)(unsafe.Add(a, uint32(aL&c<<(uint(d)%32))+uint32(_consts[11])))
	aM = int32(uint32(aL)>>(uint(b)%32)) ^ bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(aM&c<<(uint(d)%32))+uint32(_consts[11])))
	aN = int32(uint32(aM)>>(uint(b)%32)) ^ b0
	b1 = *(*int32)(unsafe.Add(a, uint32(aN&c<<(uint(d)%32))+uint32(_consts[11])))
	aO = bM ^ (b1 ^ aA) ^ int32(uint32(aN)>>(uint(b)%32))
	b2 = *(*int32)(unsafe.Add(a, uint32(aO&c<<(uint(d)%32))+uint32(_consts[11])))
	aP = int32(uint32(aO)>>(uint(b)%32)) ^ b2
	b3 = *(*int32)(unsafe.Add(a, uint32(aP&c<<(uint(d)%32))+uint32(_consts[11])))
	aQ = int32(uint32(aP)>>(uint(b)%32)) ^ b3
	b4 = *(*int32)(unsafe.Add(a, uint32(aQ&c<<(uint(d)%32))+uint32(_consts[11])))
	aR = int32(uint32(aQ)>>(uint(b)%32)) ^ b4
	b5 = *(*int32)(unsafe.Add(a, uint32(aR&c<<(uint(d)%32))+uint32(_consts[11])))
	aS = bL ^ (b5 ^ aB) ^ int32(uint32(aR)>>(uint(b)%32))
	b6 = *(*int32)(unsafe.Add(a, uint32(aS&c<<(uint(d)%32))+uint32(_consts[11])))
	aT = int32(uint32(aS)>>(uint(b)%32)) ^ b6
	b7 = *(*int32)(unsafe.Add(a, uint32(aT&c<<(uint(d)%32))+uint32(_consts[11])))
	aU = int32(uint32(aT)>>(uint(b)%32)) ^ b7
	b8 = *(*int32)(unsafe.Add(a, uint32(aU&c<<(uint(d)%32))+uint32(_consts[11])))
	aV = int32(uint32(aU)>>(uint(b)%32)) ^ b8
	b9 = *(*int32)(unsafe.Add(a, uint32(aV&c<<(uint(d)%32))+uint32(_consts[11])))
	P = s + 20
	G = t + O*-20
	Q = int32(uint32(aV)>>(uint(b)%32)) ^ b9
	goto j
d:
	q = ab
	t = ac
	u = K
	goto b
e:
	q = ae
	t = af
	u = L
	goto b
f:
	q = ag
	t = ah
	u = N
	goto b
n:
	s = q
	ax = u
	ay = h
	az = h
	aA = h
	aB = h
	goto p
k:
	f = P
	aW = G
	R = Q
q:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	k = 255
	i = 2
	cb = *(*int32)(unsafe.Add(a, uint32((ca^R)&k<<(uint(i)%32))+uint32(_consts[11])))
	g = 8
	aX = cb ^ int32(uint32(R)>>(uint(g)%32))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	cd = *(*int32)(unsafe.Add(a, uint32((cc^aX)&k<<(uint(i)%32))+uint32(_consts[11])))
	aY = int32(uint32(aX)>>(uint(g)%32)) ^ cd
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(f+i))))
	cf = *(*int32)(unsafe.Add(a, uint32((ce^aY)&k<<(uint(i)%32))+uint32(_consts[11])))
	aZ = int32(uint32(aY)>>(uint(g)%32)) ^ cf
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	ch = *(*int32)(unsafe.Add(a, uint32((cg^aZ)&k<<(uint(i)%32))+uint32(_consts[11])))
	a0 = int32(uint32(aZ)>>(uint(g)%32)) ^ ch
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	cj = *(*int32)(unsafe.Add(a, uint32((ci^a0)&k<<(uint(i)%32))+uint32(_consts[11])))
	a1 = int32(uint32(a0)>>(uint(g)%32)) ^ cj
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	cl = *(*int32)(unsafe.Add(a, uint32((ck^a1)&k<<(uint(i)%32))+uint32(_consts[11])))
	a2 = int32(uint32(a1)>>(uint(g)%32)) ^ cl
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	cn = *(*int32)(unsafe.Add(a, uint32((cm^a2)&k<<(uint(i)%32))+uint32(_consts[11])))
	a3 = int32(uint32(a2)>>(uint(g)%32)) ^ cn
	a4 = 7
	co = int32(*(*uint8)(unsafe.Add(a, uint32(f+a4))))
	cp = *(*int32)(unsafe.Add(a, uint32((co^a3)&k<<(uint(i)%32))+uint32(_consts[11])))
	a5 = int32(uint32(a3)>>(uint(g)%32)) ^ cp
	a6 = f + g
	S = aW - g
	if uint32(a4) < uint32(S) {
		f = a6
		aW = S
		R = a5
		goto q
	}
	l = a6
	n = S
	H = a5
	goto l
}
func Fn2115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, k, b, d, e, l, h, f, c, i, j int32
	g = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16])))
	if k != g {
		return l2<<8 + l1<<16 + l3
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < b {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 1
	f = b
c:
	c = l0 + f<<2
	*(*int32)(unsafe.Add(a, uint32(c+1040))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+2064))) = l3
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = i
	*(*int32)(unsafe.Add(a, uint32(c+3088))) = i
	j = f
d:
	return j
a:
	d = l0 + 3088
	e = g
e:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l != 0 {
		goto f
	}
	h = e + 1
	if b != h {
		d = d + 4
		e = h
		goto e
	}
	if b == 256 {
		j = -1
		goto d
	}
	goto b
f:
	f = e
	goto c
}
func Fn2160(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, j, c, d, k, p, l, e, q, n, f, r, s, g, h, i int32
	var o, t, u int32
	b = 0
	if l2 == b {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 != 1 {
		goto b
	}
	i = j
	o = b
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1+o))))
	u = *(*int32)(unsafe.Add(a, uint32((t^int32(uint32(i)>>24))<<2)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = u ^ i<<8
a:
	return
b:
	c = j
	d = b
d:
	k = l1 + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	l = 24
	e = 2
	q = *(*int32)(unsafe.Add(a, uint32((p^int32(uint32(c)>>(uint(l)%32)))<<(uint(e)%32))+uint32(_consts[18])))
	n = 8
	f = q ^ c<<(uint(n)%32)
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	s = *(*int32)(unsafe.Add(a, uint32((r^int32(uint32(f)>>(uint(l)%32)))<<(uint(e)%32))+uint32(_consts[18])))
	g = s ^ f<<(uint(n)%32)
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	h = d + e
	if l2&-2 != h {
		c = g
		d = h
		goto d
	}
	if l2&1 == 0 {
		goto a
	}
	i = g
	o = h
	goto c
}
func Fn2161(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, j, c, d, k, p, l, e, q, n, f, r, s, g, h, i int32
	var o, t, u int32
	b = 0
	if l2 == b {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 != 1 {
		goto b
	}
	i = j
	o = b
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1+o))))
	u = *(*int32)(unsafe.Add(a, uint32((t^i)&255<<2)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = u ^ int32(uint32(i)>>8)
a:
	return
b:
	c = j
	d = b
d:
	k = l1 + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	l = 255
	e = 2
	q = *(*int32)(unsafe.Add(a, uint32((p^c)&l<<(uint(e)%32))+uint32(_consts[19])))
	n = 8
	f = q ^ int32(uint32(c)>>(uint(n)%32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	s = *(*int32)(unsafe.Add(a, uint32((r^f)&l<<(uint(e)%32))+uint32(_consts[19])))
	g = s ^ int32(uint32(f)>>(uint(n)%32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	h = d + e
	if l2&-2 != h {
		c = g
		d = h
		goto d
	}
	if l2&1 == 0 {
		goto a
	}
	i = g
	o = h
	goto c
}
func Fn2162(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, j, c, d, k, p, l, e, q, n, f, r, s, g, h, i int32
	var o, t, u int32
	b = 0
	if l2 == b {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 != 1 {
		goto b
	}
	i = j
	o = b
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1+o))))
	u = *(*int32)(unsafe.Add(a, uint32((t^i)&255<<2)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = u ^ int32(uint32(i)>>8)
a:
	return
b:
	c = j
	d = b
d:
	k = l1 + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	l = 255
	e = 2
	q = *(*int32)(unsafe.Add(a, uint32((p^c)&l<<(uint(e)%32))+uint32(_consts[20])))
	n = 8
	f = q ^ int32(uint32(c)>>(uint(n)%32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	s = *(*int32)(unsafe.Add(a, uint32((r^f)&l<<(uint(e)%32))+uint32(_consts[20])))
	g = s ^ int32(uint32(f)>>(uint(n)%32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	h = d + e
	if l2&-2 != h {
		c = g
		d = h
		goto d
	}
	if l2&1 == 0 {
		goto a
	}
	i = g
	o = h
	goto c
}
func Fn2217(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, l, c, d, e, f, g, h, i, j, k, n, o, p, q, r int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = c & 3
	if d != 0 {
		e = int32(uint32(c) >> (uint(32-d<<3) % 32))
		f = (int32(uint32(e*-862048943)>>17)|e*380141568)*461845907 ^ b
	} else {
		f = b
	}
	g = f ^ l
	h = 16
	i = (int32(uint32(g)>>(uint(h)%32)) ^ g) * -2048144789
	j = (int32(uint32(i)>>13) ^ i) * -1028477387
	k = int32(uint32(j)>>(uint(h)%32)) ^ j
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	n = int32(uint32(k) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(n)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = int32(uint32(p) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(r)
	return
}
func Fn2223(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, n, e, f, g, o int32
	var h, i, j, k, l int64
	if l1 != 0 {
		goto b
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l
	return
b:
	b = Fn11258(m, l1, 8934631, 4)
	a = m.M
	if b == 0 {
		j = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
		*(*int64)(unsafe.Add(a, uint32(l0))) = j
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if c == 10 {
		goto c
	}
	e = b
	f = c
d:
	if f&255 == 4 {
		goto e
	}
	g = 0
	Fn8929(m, g, 8192, 9213121, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto a
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	e = d + 8
	f = n
	goto d
e:
	h = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto a
f:
	return
}
func Fn2305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, c, v, b, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, d, u int32
	e = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[21]))))
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = f & (b - 1)
	if g != 0 {
		h = b - g
	} else {
		h = e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + f
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(b) < uint32(i) {
		j = i
	} else {
		j = b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	k = c + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 9 < uint32((l-48)&255) {
		*(*int32)(unsafe.Add(a, uint32(l0))) = k
		return 1
	}
	n = l
	o = e
	p = k
	for {
		q = 10
		r = 255
		s = 48
		t = o*q + n&r - s
		d = p + 1
		u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		if uint32((u-s)&r) < uint32(q) {
			n = u
			o = t
			p = d
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	return t
}
func Fn2515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, e, f, g, d, b, h, i, j, k, l, n, o, p, q, r int32
	var s int32
	c = l0 + 4
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e <= 0 {
		goto b
	}
	b = -1
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, _consts[22])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < i {
		goto d
	}
	k = Fn28015(m, l4, 8621733)
	a = m.M
	if k == 0 {
		goto e
	}
	o = Fn28015(m, l4, 8415110)
	a = m.M
	if o == 0 {
		goto f
	}
	r = Fn28022(m, l4)
	a = m.M
	Fn9577(m, l1, l4, r, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
b:
	if 24 <= uint32(l3) {
		goto g
	}
	f = Fn22890(m, l2, l3, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = f
h:
	b = d
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	d = -1
	goto h
a:
	return
d:
	Fn2384(m, l0, 8622210)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
e:
	l = Fn28022(m, l4)
	a = m.M
	Fn9577(m, l1, l4, l, b-1900)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return
f:
	p = Fn28022(m, l4)
	a = m.M
	Fn9577(m, l1, l4, p, b-1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
}
func Fn2588(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, h, b, i, j, k, l, e, n, o, p, f, q, c, g, r int32
	var s, t, u, v int32
	d = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Fn2376(m, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if k == 8 {
		goto c
	}
	e = 0
d:
	n = Fn9566(m, j, e, 9069318, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn2376(m, f-16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if c == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+32))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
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
	Fn11878(m, g, 8818437, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2591(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, h, b, i, j, k, l, e, n, o, p, f, q, c, g, r int32
	var s, t, u, v int32
	d = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Fn2376(m, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if k == 8 {
		goto c
	}
	e = 0
d:
	n = Fn9566(m, j, e, 9069318, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn2376(m, f-16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if c == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+52))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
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
	Fn11878(m, g, 8818437, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2641(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, b, j, k, l, n, e, o, p, q, f, r, c, g, s int32
	var t, u, h, v int32
	d = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn2376(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 31
	if l == 8 {
		goto c
	}
	e = 0
d:
	o = Fn9566(m, k, e, 8994828, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn2376(m, f-16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if c == 0 {
		goto e
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(b)+31)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if t != 0 {
		goto f
	}
	h = 0
g:
	v = u&239 | h
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(v)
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
	g = 0
	Fn11878(m, g, 8622578, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
f:
	h = 16
	goto g
}
func Fn2644(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, h, b, i, j, k, l, d, n, o, p, e, q, f, g, r int32
	var s int32
	c = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	Fn2376(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if k == 8 {
		goto c
	}
	d = 0
d:
	n = Fn9566(m, j, d, 9069318, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn2376(m, e-16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+140)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = int32(uint32(s) >> 5)
b:
	m.G0 = b + 16
	return
a:
	return
c:
	d = l0 + 16
	goto d
e:
	g = 0
	Fn11878(m, g, 8622578, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2645(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, h, b, i, j, k, l, d, n, o, p, e, q, f, g, r int32
	var s int32
	c = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	Fn2376(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if k == 8 {
		goto c
	}
	d = 0
d:
	n = Fn9566(m, j, d, 9069318, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn2376(m, e-16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto e
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(f)+141)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = s & 7
b:
	m.G0 = b + 16
	return
a:
	return
c:
	d = l0 + 16
	goto d
e:
	g = 0
	Fn11878(m, g, 8622578, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2659(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, h, b, i, j, k, l, d, n, o, p, e, q, f, g, r int32
	var s float64
	c = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	Fn2376(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if k == 8 {
		goto c
	}
	d = 0
d:
	n = Fn9566(m, j, d, 9069318, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn2376(m, e-16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto e
	}
	s = *(*float64)(unsafe.Add(a, uint32(f)+232))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = s
b:
	m.G0 = b + 16
	return
a:
	return
c:
	d = l0 + 16
	goto d
e:
	g = 0
	Fn11878(m, g, 8622578, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, c, d, j, h, e, k, f, l, b, i, n int32
	g = l4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = c + 12
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(d) < uint32(j) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = d - h
	k = base.I32_div_s(e, int32(12))
	if uint32(k) <= 4294966271 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	return 0
a:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l1
	return i
b:
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	i = d
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	b = e + f
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b + 12288
	i = b
	goto a
c:
	f = Fn3535(m, h, e+12288)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	if f != 0 {
		goto e
	}
	goto d
f:
	return 0
}
func Fn3073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, k, l, n, o, e, p, q, c, d, r, s int32
	var t, u, b, v int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto c
	}
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+49)) = uint8(h)
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if i != 2106 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+51)))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, k, l)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if e != 0 {
		goto e
	}
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+49)) = uint8(q)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = c - 52
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(d) <= uint32(r) {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c-44)))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	b = t
a:
	v = m.G0
	m.G0 = v + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = j
	b = l0 + 48
	goto a
b:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = e
	b = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(c-48))) = 2142
	b = l1
	goto a
}
func Fn3195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, n, i, o, j, p, k, e, l, q int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(f) < uint32(l2) {
		goto a
	}
b:
	return 0
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = f
	c = g
	d = g << 2
c:
	n = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= n {
		goto d
	}
	if uint32(h) <= uint32(c) {
		goto e
	}
	j = b + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	k = p | 63232
	e = j
f:
	l = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(q+d))) = k
	if uint32(e) < uint32(l2) {
		b = e
		c = l
		d = d + 4
		goto c
	}
	goto b
d:
	if !(uint32(h) <= uint32(c)) {
		i = b + 1
		*(*int32)(unsafe.Add(a, uint32(l1))) = i
		o = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		k = o
		e = i
		goto f
	}
	return 15
e:
	return 15
}
func Fn3370(m *base.Module, l0 int32) {
	a := m.M
	var c, g, b, i, d, j, h, k, l, n, o, p, q, r, e, f int32
	var s, t int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if g == b {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = g
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i != j {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn3119(m, k, l, 9)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if b == o {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if b == q {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if f != 0 {
		goto i
	}
j:
	if e != 0 {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn3356(m, b, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
a:
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if b != h {
		d = h
		goto c
	}
	goto a
b:
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	goto f
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = e
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = f
	goto l
}
func Fn3413(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, i, j, k, f, g, d, h, c, l, e, n int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	j = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[26])))
	if j != 255 {
		goto a
	}
	f = 2554
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(g) < uint32(b+1) {
		goto c
	}
	e = b
d:
	n = 47
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e + 1
	return l1
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = k ^ -1 + b
	f = 2558
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	h = g - d + 4097
	c = Fn3535(m, d, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = c
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c + h
	e = c + (b - d)
	goto d
f:
	return 0
}
func Fn3446(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, c, d, h, b, l, i, n, j, e, k int32
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if f|32 == 120 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2593
	return l1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(g) < uint32(c+1) {
		goto c
	}
	j = f
	e = c
d:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2592
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e + k
	return l1 + k
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	h = g - d + 4097
	b = Fn3535(m, d, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = b + h
	i = b + (c - d)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	j = n
	e = i
	goto d
e:
	return 0
}
func Fn3473(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, N, O, f, P, c, o, p, q, r, Q, s, t, g, h, u int32
	var v, R, w, x, y, d, z, S, A, B, C, D, E, T, F, G int32
	var i, j, H, I, U, J, K, L, e, k, l, b int32
	n = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch N - 3 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	return 0
a:
	return b
f:
	k = 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l == 46 {
		b = k
		goto a
	}
	if l == 188 {
		b = k
		goto a
	}
	if l != 86 {
		goto b
	}
	b = k
	goto a
e:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if O != 16 {
		goto b
	}
	f = Fn3144(m, l0, 8763725, 8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto g
	}
	if f == 0 {
		b = n
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if c == 0 {
		b = n
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o == 9 {
		goto h
	}
	A = c
	B = o
i:
	if B != 21 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(A)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[27]))))
	T = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[27]))))
	G = base.B2i32(E == F)
	if D == 0 {
		e = G
		goto c
	}
	if E != F {
		e = G
		goto c
	}
	i = C + 1
	j = 8707564
j:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[27]))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[27]))))
	K = base.B2i32(I == J)
	if H == 0 {
		e = K
		goto c
	}
	L = 1
	if I == J {
		i = i + L
		j = j + L
		goto j
	}
	e = K
c:
	if e == 0 {
		goto b
	}
	return 1
g:
	return 0
h:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[27]))))
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[27]))))
	t = base.B2i32(r == s)
	if q == 0 {
		d = t
		goto d
	}
	if r != s {
		d = t
		goto d
	}
	g = p + 1
	h = 8709552
k:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[27]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[27]))))
	x = base.B2i32(v == w)
	if u == 0 {
		d = x
		goto d
	}
	y = 1
	if v == w {
		g = g + y
		h = h + y
		goto k
	}
	d = x
d:
	if d == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(f)+60))
		S = *(*int32)(unsafe.Add(a, uint32(z)+4))
		A = z
		B = S
		goto i
	}
	return 1
}
func Fn3787(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, c, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var d, b, v, w, x, y, e, z, A, B, C int32
	_, _, _, _, _ = j, o, s, x, A
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c&65280 != 0 {
		goto e
	}
	d = c
f:
	if d&255 != 1 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if base.B2i32(b != 35)&base.B2i32(9 < uint32(b-48)) != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, b, v)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e != 0 {
		goto g
	}
c:
	C = m.G0
	m.G0 = C + 32
	return 0
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, 27, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, 40, l)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, 66, q)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
		d = u
		goto f
	}
a:
	return 0
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	A = m.T0[e].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4035(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, d, l, n, o, p, e, q, g, h, r, f, i, b, s, t int32
	var u, v, c, w, j int32
	k = m.G0
	d = k - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[30]))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = Fn9660(m, o, p, 8789245, 8, 1, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if g == 10 {
		goto d
	}
	f = e
	i = g
e:
	if i&255 == 6 {
		goto f
	}
	u = Fn11655(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w&64 != 0 {
		goto g
	}
	j = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
i:
	m.G0 = d + 16
	return
c:
	Fn9528(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto i
	}
a:
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	f = h + 8
	i = r
	goto e
f:
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if s&64 != 0 {
		c = b
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 1
	c = b
	goto b
g:
	j = 6
	goto h
}
func Fn4107(m *base.Module, l0 int32) {
	a := m.M
	var g, b, c, d, h, i, j, k, l, n, o, e, f, p, q, r int32
	var s, t, u int32
	_ = s
	g = m.G0
	b = g - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(k) <= 1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if f != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+68))
	s = m.T0[r].(func(*base.Module, int32, int64) int32)(m, e, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	Fn4106(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	Fn11878(m, 0, 8916315, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	if p != 1 {
		goto f
	}
	Fn11872(m, 2, 8870129, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4129(m *base.Module, l0 int32) {
	a := m.M
	var d, c, o, e, b, p, f, q, g, r, s, t, h, u, i, v int32
	var w, j, x, k, l, n, y, z int32
	d = l0 - 8
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != 0 {
		goto e
	}
	n = c
f:
	Fn9443(m, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	Fn11604(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
e:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e != 0 {
		goto g
	}
h:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == k {
		goto b
	}
	n = l
	goto f
g:
	b = e
i:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if p == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	g = q - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if t == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	i = u - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9443(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9443(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if j != 0 {
		b = j
		goto i
	}
	goto h
a:
	return
}
func Fn4214(m *base.Module) {
	a := m.M
	var c, f, n, d, b, g, o, p, e, h, i, q, r, s, j, k int32
	var l, t, u, v int32
	c = *(*int32)(unsafe.Add(a, _consts[31]))
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if f != 0 {
		goto b
	}
	l = c
c:
	Fn11320(m, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[31]))
	Fn9443(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = 0
d:
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = 0
	b = n
	g = f
e:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o&4 != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = p
	h = d
	i = b + 24
g:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 0 {
		goto h
	}
i:
	j = g - 1
	if j != 0 {
		d = h
		b = i
		g = j
		goto e
	}
	k = *(*int32)(unsafe.Add(a, _consts[31]))
	if k == 0 {
		goto d
	}
	l = k
	goto c
f:
	e = d
	h = d + 1
	i = b + 16
	goto g
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s | 32
	goto i
a:
	return
}
func Fn4282(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, h, c, i, j, e, k, b, l, n, o, p, q, r, f int32
	var s, t, u int32
	_ = t
	g = m.G0
	d = g - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, _consts[32]))
	c = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if j == 0 {
		goto b
	}
	e = Fn4172(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+104))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if l&64 == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o == 0 {
		goto e
	}
	f = b
f:
	base.MemoryCopy(m, e+4, c, int32(156))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 0
	s = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	t = Fn11291(m, s, f, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return c
a:
	return 0
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
	goto d
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = Fn11775(m, b+16, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	f = r
	goto f
}
func Fn4392(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, g, f, d, h, b, n, o, i, p, q, c, j, r, k, s int32
	var t, u, l, v, w, x, y, z int32
	_ = y
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+36))
	l = m.T0[u].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	y = Fn4362(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	return base.B2i32(l != 0)
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if 0 < g {
		goto g
	}
	k = e
h:
	Fn9443(m, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
g:
	f = e
	d = g
	h = 0
i:
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if b == 0 {
		c = d
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if n&64 != 0 {
		c = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	i = o - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		c = d
		goto b
	}
	Fn9443(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = q
b:
	j = h + 1
	if j < c {
		f = f + 12
		d = c
		h = j
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = r
	goto h
a:
	return 0
e:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	x = w & 65534
	*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(x)
	goto f
}
func Fn4565(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, j, k, b, l, e, f, n, o, p, g, q, r, h, s, t int32
	var u, c, v, w, x, y, z, A, i int32
	_ = v
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = *(*int32)(unsafe.Add(a, _consts[34]))
	if j == k {
		goto c
	}
	i = 0
d:
	return i
c:
	b = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if b == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+236))
	e = l
f:
	if e == 3460 {
		goto g
	}
h:
	n = Fn27191(m, b, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto i
	}
j:
	g = Fn27163(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g != 0 {
		goto k
	}
	h = 4
	if b == 0 {
		c = h
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if s != 0 {
		c = h
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if t != 0 {
		c = 1
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+264))
	c = u
b:
	if c == 0 {
		goto l
	}
	v = 25546737
	w = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	x = 1
	*(*uint8)(unsafe.Add(a, _consts[35])) = uint8(x)
	y = Fn27164(m, b, 9157098)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn27143(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[35])) = uint8(w)
	i = 0
	goto d
e:
	e = 0
	goto f
g:
	f = 0
	if b == f {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 3460
m:
	goto h
a:
	return 0
i:
	Fn8929(m, 8704446, 8, 8854391, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return -1
k:
	Fn27143(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto j
l:
	return 0
}
func Fn4754(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, d, n, o, e, c, p, f, q, r, s, t, g int32
	var u, v, w, x, h, y, i int32
	_ = q
	j = m.G0
	b = j - 144
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(d)+20))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	e = d - o
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+228)))
	if s&4 == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	g = 0
	u = Fn9266(m, t+16, g, b, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if y&146 != 0 {
		goto g
	}
	i = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
a:
	m.G0 = b + 144
	return
c:
	Fn9528(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto a
	}
b:
	return
d:
	p = *(*int32)(unsafe.Add(a, _consts[36]))
	f = 0
	q = Fn10008(m, p, f, 8490653, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
f:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w)+228)))
	if x&8 != 0 {
		goto i
	}
	h = 2
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	goto a
i:
	h = 3
	goto j
g:
	i = 3
	goto h
}
func Fn4908(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, d, l, e, n, c, o, p, f, q, r, g, h, i, j int32
	var s, t int32
	k = m.G0
	b = k - 16
	m.G0 = b
	d = 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != d {
		goto c
	}
	c = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if o == 4 {
		goto d
	}
	f = 1
	q = Fn9553(m, c, b+12, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	g = f
	h = c
	i = 9
e:
	j = 0
	Fn9530(m, i, g, j, j, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
f:
	m.G0 = b + 16
	return
b:
	*(*int32)(unsafe.Add(a, _consts[37])) = 63
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	t = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[38])) = t
	goto f
c:
	e = 1
	Fn9529(m, e, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		g = 0
		h = 0
		i = d
		goto e
	}
a:
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	goto b
}
func Fn4919(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, B, C, e, D, f, o, p, q, j, r, s, k, g, t int32
	var l, h, i, n, u, v, w, x, y, E, c, d, F, z, G int32
	A = m.G0
	b = A - 32
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 0 {
		goto c
	}
	if b != 0 {
		goto d
	}
	y = 25494708
e:
	if y == 0 {
		goto f
	}
	c = Fn28022(m, b)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	z = d + 16
	if c != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(c+z))) = uint8(G)
a:
	m.G0 = b + 32
	return
c:
	Fn9528(m)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto a
	}
g:
	return
d:
	e = 25494708
	if (e^b)&3 != 0 {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, _consts[39]))
	o = -2139062144
	if (16843008-f|f)&o != o {
		l = e
		h = f
		i = b
		goto b
	}
	p = e
	q = f
	j = b
k:
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	r = 4
	s = j + r
	k = p + r
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	t = -2139062144
	if (16843008-g|g)&t == t {
		p = k
		q = g
		j = s
		goto k
	}
	l = k
	h = g
	i = s
b:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(h)
	if h&255 == 0 {
		goto l
	}
	n = l + 1
	u = i
m:
	v = 1
	w = u + v
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(x)
	if x != 0 {
		n = n + v
		u = w
		goto m
	}
l:
	y = b
	goto e
j:
	D = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	l = e
	h = D
	i = b
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	E = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[38])) = E
	goto a
h:
	base.MemoryCopy(m, z, b, c)
	goto i
}
func Fn5015(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k int32
	c = m.G0
	b = c - 80
	m.G0 = b
	Fn7601(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 8930257
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8447379
	Fn7602(m, 2, b - -64)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9211952
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8671407
	Fn7603(m, 2, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9212236
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8671480
	Fn7603(m, 2, b+32)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9273962
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8673131
	Fn7603(m, 2, b+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8644151
	*(*int32)(unsafe.Add(a, uint32(b))) = 8516052
	Fn7603(m, 2, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn7604(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn9033(m, l0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 80
		return
	}
a:
	return
}
func Fn5018(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, r, g, h, i, j, k, l, n, o, s, t, b, u int32
	var c, p, v, w, x int32
	var q float64
	_ = w
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(d) {
		goto d
	}
	g = 0
	if d == g {
		b = g
		goto a
	}
	h = l0 + 48
	i = 7
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if j == i {
		goto e
	}
	if j == 1 {
		b = 0
		goto a
	}
	k = 9
	l = h
	n = i
	o = 1
f:
	Fn9530(m, k, o, 0, n, l)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	return
a:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = float64(0)
	c = 0
	p = Fn5549(m, 9206823, 9, 6379, q, q, c, c, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u-8))) = p
	if b != 0 {
		goto g
	}
c:
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	b = t
	goto a
d:
	e = 1
	f = 0
	Fn9529(m, f, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		k = e
		l = f
		n = 0
		o = 0
		goto f
	}
b:
	return
g:
	w = Fn5547(m, p, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, p, b, f, q, g, r, c, s, t, h, i, u, j, k, l int32
	var n, v, d, w, x, y, o int32
	e = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	f = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != f {
		goto c
	}
	c = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 6 {
		goto d
	}
	h = 1
	i = Fn9547(m, c, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if i != 0 {
		d = i
		goto b
	}
	j = c
	k = 9
	l = h
	n = 4
e:
	Fn9530(m, k, l, 0, n, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	o = -1
f:
	m.G0 = b + 16
	return o
b:
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 16
	x = Fn5476(m, l1, l5, l3, l2, 8726696, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = x
	o = 0
	goto f
c:
	g = 1
	Fn9529(m, g, g)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		j = e
		k = f
		l = e
		n = 0
		goto e
	}
a:
	return 0
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	d = t
	goto b
}
func Fn5326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var c, i, b, d, e, f, g, h, j, k, l, n, o, p, q, r int32
	var s, t int32
	c = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c < l6 {
		goto c
	}
	d = c
d:
	if l1 != 0 {
		goto e
	}
	e = 1
f:
	f = 0
	if f < l7 {
		goto g
	}
	g = f
h:
	h = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[40])))
	j = Fn28022(m, h)
	a = m.M
	Fn5445(m, b, d+e+g, h, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l1 != 0 {
		goto i
	}
j:
	Fn5482(m, b, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l7 != 0 {
		goto k
	}
l:
	if l6 != 0 {
		goto m
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.G0 = b + 16
	return t
c:
	d = 2
	goto d
e:
	e = 2
	goto f
g:
	g = 2
	goto h
a:
	return 0
i:
	Fn5446(m, b, l2, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto j
k:
	Fn5446(m, b, 9024139, 5)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn5481(m, b, l7)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto l
m:
	Fn5446(m, b, 9094397, 5)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn5446(m, b, l5, l6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5416(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var j, b, k, e, l, g, n, h, o, p, q int32
	var f, r, s, c, d, i int64
	var t, u float64
	j = m.G0
	b = j - 32
	m.G0 = b
	f = -1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch k - 4 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
		d = f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	Fn8929(m, 0, 2, 8917758, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	i = d
g:
	m.G0 = b + 32
	return i
a:
	if 0 <= c {
		i = c
		goto g
	}
	d = c
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < l {
		d = f
		goto b
	}
	g = 16
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = 0
	o = Fn11638(m, e+g, n, b+28, b+g, 1, h, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	switch o - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		d = f
		goto b
	}
e:
	t = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I64_trunc_sat_f64_s(t)
	goto a
d:
	r = int64(*(*int32)(unsafe.Add(a, uint32(l1))))
	c = r
	goto a
h:
	s = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	c = s
	goto a
i:
	u = *(*float64)(unsafe.Add(a, uint32(b)+16))
	c = base.I64_trunc_sat_f64_s(u)
	goto a
c:
	return 0
}
func Fn5450(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, d, g, e, h, c, i, f, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if b != 0 {
		goto d
	}
e:
	if l1 == 0 {
		goto b
	}
	if l2 <= 0 {
		goto b
	}
	c = Fn9490(m, l2&2147483640+24)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	f = c + 16
	if l2 != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = c
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+f))) = uint8(j)
b:
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d&64 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	e = g - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	if d&128 != 0 {
		goto h
	}
	Fn9443(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	goto e
h:
	Fn28045(m, b)
	a = m.M
	goto a
c:
	return
f:
	base.MemoryCopy(m, f, l1, l2)
	goto g
}
func Fn5457(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, i, j, f, b, k, c, l, d, n, o, p, q, r, s, t int32
	var u, v, h, w, g int32
	_ = t
	e = 0
	if l1 == -1 {
		g = e
		goto b
	}
	i = Fn5448(m, l0, 1, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		g = e
		goto b
	}
	f = l1 + 2
	b = Fn9490(m, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if -1 <= l1 {
		goto e
	}
f:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+b))) = uint8(w)
	g = b
b:
	return g
a:
	return 0
e:
	c = e
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn9240(m, l, c+b, f-c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d <= 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = r + d
c:
	h = c + d
	if h < f {
		c = h
		goto g
	}
	goto f
d:
	s = *(*int32)(unsafe.Add(a, _consts[41]))
	t = Fn9987(m, s, 8484628, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn9443(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 0
h:
	if d < 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = Fn9242(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto d
	}
	goto c
	goto c
}
func Fn5500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, d, g, h, i, j, e, k, l, n, o, p, q, r, s int32
	var t, c int32
	var u int64
	_ = o
	f = m.G0
	b = f - 32
	m.G0 = b
	if l4 != -559038242 {
		goto c
	}
	q = Fn5458(m, b, l1, l2, l3, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
b:
	m.G0 = b + 32
	return c
d:
	s = Fn5460(m, l1, l2, l3, 1, 2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
	goto b
c:
	if l4 != 0 {
		goto d
	}
	d = Fn5463(m, l2, b+28)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5464(m, l2, d, h, b+8)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
f:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if k == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = Fn11309(m, n, b+8)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		c = e
		goto b
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	e = -1
	goto f
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	u = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = u
	c = e
	goto b
}
func Fn5503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, d, h, i, j, k, e, l, n, o, p, q, r, s, f int32
	var t, u, c int32
	var v int64
	_ = p
	g = m.G0
	b = g - 32
	m.G0 = b
	if l4 != -559038242 {
		goto c
	}
	r = Fn5458(m, b, l1, l2, l3, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
b:
	m.G0 = b + 32
	return c
d:
	f = 0
	t = Fn5460(m, l1, l2, l3, f, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
	goto b
c:
	if l4 != 0 {
		goto d
	}
	d = Fn5463(m, l2, b+28)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5464(m, l2, d, i, b+8)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
f:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if l == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = Fn11309(m, o, b+8)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		c = e
		goto b
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	e = -1
	goto f
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	v = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = v
	c = e
	goto b
}
func Fn5626(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, d, b, i, j, k, e, l, n, f, o, p, c, g, q int32
	h = m.G0
	d = 16
	b = h - d
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if j == 8 {
		goto d
	}
	e = 0
e:
	l = Fn9566(m, i, e, 9069318, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if o != 8 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	c = *(*int32)(unsafe.Add(a, uint32(p-8)))
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
c:
	m.G0 = b + 16
	return
d:
	e = l0 + d
	goto e
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
g:
	Fn5636(m, g, l1, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto c
}
func Fn5982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, d, i, b, j, e, k, f, l, n, o, c, p, q, r, s int32
	var t, u, v, w, g, x, y, z, A, B, C, D int32
	h = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[43])))
	if h != 43 {
		goto c
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+8)))
	if r != 0 {
		goto d
	}
e:
	Fn9443(m, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
c:
	d = 0
	Fn8929(m, d, 1, 8885671, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l3)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if j == 0 {
		c = b
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	f = k - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		c = b
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = o
b:
	Fn9443(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn9443(m, l3)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		return
	}
a:
	return
d:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s)+120)))
	if t != 1 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = Fn11668(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn9593(m, l2+81952, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn9443(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	v = Fn11668(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto h
	}
	g = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto g
h:
	g = 3
	goto i
}
func Fn6237(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, k, d, e, l, n, f, o, g, b, c, p, h, q int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b = Fn28022(m, g)
	a = m.M
	c = Fn9490(m, b&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = c + 16
	if b != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(q)
f:
	return
b:
	Fn9528(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
c:
	e = *(*int32)(unsafe.Add(a, _consts[44]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	Fn11878(m, f, 8491231, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
g:
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = *(*int32)(unsafe.Add(a, _consts[45]))
	if l == n {
		goto f
	}
	goto h
d:
	base.MemoryCopy(m, h, g, b)
	goto e
}
func Fn6250(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, k, d, e, l, n, f, o, g, b, c, p, h, q int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	b = Fn28022(m, g)
	a = m.M
	c = Fn9490(m, b&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = c + 16
	if b != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(q)
f:
	return
b:
	Fn9528(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
c:
	e = *(*int32)(unsafe.Add(a, _consts[44]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	Fn11878(m, f, 8491231, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
g:
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = *(*int32)(unsafe.Add(a, _consts[45]))
	if l == n {
		goto f
	}
	goto h
d:
	base.MemoryCopy(m, h, g, b)
	goto e
}
func Fn6304(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, c, n, d, e, o, p, f, q, r, s int32
	var t, u, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	j = Fn9565(m, i, 9053415, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[46]))
	if l != 2 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[47]))
	if d == 0 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if p == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(d)+20))
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, 25551652, r)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	g = 3
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
b:
	m.G0 = b + 16
	return
a:
	return
c:
	c = 0
	Fn11878(m, c, 8776714, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	e = 0
	Fn11878(m, e, 8604912, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
e:
	f = 0
	Fn8929(m, f, 2, 8685738, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	g = 2
	goto g
}
func Fn6307(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, c, n, d, e, o, p, f, q, r, s int32
	var t, u, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	j = Fn9565(m, i, 9053415, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[46]))
	if l != 2 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[47]))
	if d == 0 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if p == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(d)+32))
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, 25551652, r)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	g = 3
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
b:
	m.G0 = b + 16
	return
a:
	return
c:
	c = 0
	Fn11878(m, c, 8776714, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	e = 0
	Fn11878(m, e, 8604912, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
e:
	f = 0
	Fn8929(m, f, 2, 8663650, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
f:
	g = 2
	goto g
}
func Fn6344(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, n, o, p, q, d int32
	_ = p
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[46]))
	if h != 2 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	j = *(*int32)(unsafe.Add(a, _consts[49]))
	if j == 0 {
		goto f
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[50]))
	n = *(*int32)(unsafe.Add(a, _consts[51]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+24))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, 25551652, l, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= d {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = b + 16
	return
d:
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto a
	}
c:
	return
e:
	c = 0
	Fn8929(m, c, 2, 8666119, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto a
f:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if k&1 == 0 {
		goto h
	}
	goto b
	goto b
}
func Fn6564(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, c, r, s, t, u, v, w, x, y, d, z, f, A, g, b int32
	var h, i, j, k, l, e, n, o, p, B int32
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	s = Fn9565(m, r, 8580701, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w != 64 {
		goto d
	}
	d = Fn9468(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = m.G0
	g = 896
	b = A - g
	m.G0 = b
	h = b + 848
	Fn27479(m, h, f)
	a = m.M
	i = b + 800
	Fn27479(m, i, f+32)
	a = m.M
	j = b + 320
	Fn27506(m, j, h)
	a = m.M
	k = b + 160
	Fn27506(m, k, i)
	a = m.M
	l = b + 640
	Fn27488(m, l, k)
	a = m.M
	e = b + 480
	Fn27484(m, e, j, l)
	a = m.M
	n = b + 600
	Fn27483(m, b, e, n)
	a = m.M
	o = b + 520
	p = b + 560
	Fn27483(m, b+40, o, p)
	a = m.M
	Fn27483(m, b+80, p, n)
	a = m.M
	Fn27483(m, b+120, e, o)
	a = m.M
	Fn27504(m, d+16, b)
	a = m.M
	m.G0 = b + g
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(B)
b:
	m.G0 = c + 16
	return
a:
	return
c:
	u = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn6481(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn9541(m, x, 1, 8749682, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6585(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, c, n, o int32
	var p, q int64
	d = m.G0
	b = d - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	f = Fn9565(m, e, 8580701, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j = Fn27546(m, b+16, h, i)
	a = m.M
	if j != 0 {
		goto c
	}
	c = Fn9466(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	p = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
b:
	m.G0 = b + 48
	return
a:
	return
c:
	k = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn9541(m, k, 1, 8510929, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6631(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, q, b, g, r, d, s, h, i, j, t, c, k, u, v int32
	var w, x, y, l, n, e, f int32
	_ = x
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto d
	}
	q = m.G0
	b = q - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[54]))
	if g == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+24))
	d = Fn11264(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 775
	i = *(*int32)(unsafe.Add(a, _consts[54]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if j == 0 {
		e = d
		f = h
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c = t
	k = j * 24
f:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if u != 0 {
		goto g
	}
c:
	l = 24
	n = k - l
	if n != 0 {
		c = c + l
		k = n
		goto f
	}
	e = d
	f = h
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.G0 = b + 16
	return
d:
	Fn9528(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		return
	}
a:
	return
e:
	e = 23161624
	f = 7
	goto b
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn9634(m, v, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn11308(m, d, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6800(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, d, e, n, f, o, c, p, q, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	k = Fn9565(m, j, 8720096, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(i-4128)))
	if d == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f <= 0 {
		goto d
	}
	c = Fn9241(m, d, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q&64 != 0 {
		goto f
	}
	g = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
b:
	m.G0 = b + 16
	return
a:
	return
c:
	e = 0
	Fn11878(m, e, 8895340, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	Fn9538(m, 1, 9213396, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	g = 6
	goto g
}
func Fn6816(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, h, c, j, k, l, d, n, o, e, p, q, r, f, s int32
	var g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = i & 240
	if h != 0 {
		goto c
	}
	e = l0 + 72
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if p != 0 {
		g = e
		goto a
	}
	q = Fn6726(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == -1 {
		goto d
	}
	f = 0
	Fn6729(m, f, b, f, f, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	return e
a:
	return g
e:
	g = l0 + 48
	goto a
c:
	if h != 32 {
		goto e
	}
	c = l0 + 72
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if j != 0 {
		g = c
		goto a
	}
	k = Fn6726(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if n&64 != 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 262
	return c
b:
	return 0
f:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 6
	return c
d:
	return 0
}
func Fn6873(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, i, j, k, d, l, n, o, p, q, b, r, c, e, s int32
	var f, t, u, v int32
	_ = o
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g == 4 {
		goto c
	}
	i = Fn6868(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[44]))
	if k != 0 {
		goto b
	}
	d = i
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(l) <= uint32(d) {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = q + d<<4
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if r != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
b:
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = h
	goto d
a:
	return
e:
	n = *(*int32)(unsafe.Add(a, _consts[55]))
	o = Fn9987(m, n, 8846101, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return
f:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 4294967296
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	f = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f == e {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u&-1008 != 0 {
		goto b
	}
	Fn11215(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
g:
	Fn11804(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
}
func Fn6899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, l, b, n, g, h, i, d, j, o, p, q, r, s, t, u int32
	var v, w, e, k, x, y, z, c int32
	_ = q
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[44]))
	if n != 0 {
		c = f
		goto a
	}
	g = 16
	h = l1 + g
	i = l0 + g
	if l2 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = d - 8
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if o == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = Fn11440(m, d, p, j, 8807779, 7, b, 2, i, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[44]))
	if s != 0 {
		c = f
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if t == 4 {
		goto d
	}
	v = Fn11642(m, b, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	e = v
e:
	k = 0
	Fn11805(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = base.B2i32(k < e) - base.B2i32(e < k)
a:
	m.G0 = b + 16
	return c
c:
	y = Fn11685(m, i, h)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		c = y
		goto a
	}
b:
	return 0
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	e = u
	goto e
}
func Fn6902(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, c, d, e, f, g, h, l, n, o, p, q, r int32
	var s, t, u, v, w, x int32
	_, _ = n, s
	i = m.G0
	b = i - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	c = 16
	d = l0 + c
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(e-c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if g&1 != 0 {
		goto d
	}
	if g&2 == 0 {
		goto e
	}
	h = 9224885
f:
	l = *(*int32)(unsafe.Add(a, _consts[56]))
	n = Fn9987(m, l, h, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	Fn9528(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	return
e:
	p = Fn6897(m, f, b, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(e-12)))
	Fn6903(m, l1, b, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn11805(m, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
d:
	h = 9224305
	goto f
g:
	r = *(*int32)(unsafe.Add(a, _consts[56]))
	s = Fn9987(m, r, 8631325, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7062(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, c, h, d, n, i, o, p, q, r, s, t, u, e int32
	var j, k, v, l, w, x, y int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = f - 88
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g != 0 {
		goto b
	}
c:
	Fn11805(m, l0+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
b:
	c = f - 84
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < h {
		goto d
	}
	l = g
e:
	w = Fn9491(m, l, 40)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	goto c
d:
	d = h
f:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	i = n + d*40
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if o != 0 {
		goto g
	}
	e = d
h:
	j = 1
	k = e - j
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if j < e {
		d = k
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	l = v
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11467(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11805(m, r+s*40+8)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(c)))
		e = u
		goto h
	}
a:
	return
}
func Fn7126(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, l, n, g, o, b, d, p, q, h, r, c, e, i, s, t int32
	var u, v, w, j, x, y, z, k, A int32
	f = 0
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l == 6 {
		goto d
	}
	g = Fn11655(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = g
	d = g
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p == 6 {
		goto f
	}
	h = Fn11655(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = h
	e = h
g:
	i = 16
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = Fn7945(m, d+i, s, e+i, t, l2)
	a = m.M
	if b == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if v&64 != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	j = w - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	if c == 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if y&64 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	k = z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	Fn9443(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	return u
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = f
	d = n
	goto e
a:
	return 0
f:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = f
	e = q
	goto g
}
func Fn7228(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, r, f, g, s, h, i, d, t, u, j, k, v, l, n, o int32
	var e, w, x, p, q, b int32
	c = Fn11685(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return 0
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if f == 10 {
		g = *(*int32)(unsafe.Add(a, uint32(l1)))
		s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
		h = g + 8
		i = s
	} else {
		h = l1
		i = f
	}
	if i&255 != 8 {
		b = c
	} else {
		if c != 1 {
			b = c
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(h)))
			t = *(*int32)(unsafe.Add(a, uint32(d)+16))
			u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+19)))
			if u&16 == 0 {
				b = 1
			} else {
				j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
				if j == 10 {
					k = *(*int32)(unsafe.Add(a, uint32(l0)))
					v = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
					l = k + 8
					n = v
				} else {
					l = l0
					n = j
				}
				o = -1
				if n&255 != 8 {
					b = o
				} else {
					e = *(*int32)(unsafe.Add(a, uint32(l)))
					w = *(*int32)(unsafe.Add(a, uint32(e)+16))
					x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+19)))
					if x&16 == 0 {
						b = o
					} else {
						if uint32(e) < uint32(d) {
							p = -1
						} else {
							p = 1
						}
						if d != e {
							q = p
						} else {
							q = 0
						}
						b = q
					}
				}
			}
		}
	}
	return b
}
func Fn7232(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, o, c, d int32
	var p, q int64
	_ = h
	e = m.G0
	b = e - 48
	m.G0 = b
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int64)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, _consts[57])) = 2
	*(*int32)(unsafe.Add(a, _consts[58])) = b
	*(*int32)(unsafe.Add(a, _consts[59])) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	h = Fn10037(m, 25554256, 25554304)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if j == 4 {
		goto b
	}
	l = Fn11642(m, b, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = l
c:
	m.G0 = b + 48
	d = 0
	return base.B2i32(d < c) - base.B2i32(c < d)
a:
	return 0
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	c = k
	goto c
}
func Fn7333(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, D, n, E, o, f, F, G, p, q, H, r, s, t, u, I int32
	var b, v, w, J, K, g, h, L, x, i, y, c, d, N, z, O int32
	var P, A, j, B, k, e, C, Q, R, S, T, U, V, W int32
	_, _ = J, V
	l = 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != l {
		goto g
	}
	f = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 6 {
		goto h
	}
	p = 1
	q = Fn9547(m, f, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if q != 0 {
		b = q
		goto d
	}
	r = f
	s = 9
	t = p
	u = 4
i:
	Fn9530(m, s, t, 0, u, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	return
d:
	v = *(*int32)(unsafe.Add(a, _consts[60]))
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w == 0 {
		goto j
	}
	g = w
k:
	h = *(*int32)(unsafe.Add(a, uint32(v)+16))
	L = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = *(*int32)(unsafe.Add(a, uint32(h+(L|g)<<2)))
	if x == -1 {
		goto l
	}
	i = x + h
	y = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if y == b {
		k = i
		goto e
	}
	c = i
	d = y
m:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if N != g {
		goto c
	}
	if d == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z != O {
		goto c
	}
	P = Fn28009(m, d+16, b+16, z)
	a = m.M
	if P == 0 {
		k = c
		goto e
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if A == -1 {
		goto n
	}
	j = A + h
	B = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if B != b {
		c = j
		d = B
		goto m
	}
	k = j
e:
	e = k
f:
	if e == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(C)+36)))
	if Q&1 == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[61]))
	if R != 0 {
		goto o
	}
a:
	return
g:
	n = 1
	Fn9529(m, n, n)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		o = 0
		r = o
		s = l
		t = 0
		u = o
		goto i
	}
b:
	return
h:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	b = G
	goto d
j:
	J = Fn11774(m, b)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = K
	goto k
l:
	e = 0
	goto f
n:
	e = 0
	goto f
o:
	S = Fn11409(m, C, 16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[61]))
	V = Fn11316(m, U, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn7438(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, p, d, q, e, f, r, s, b, t, u, v, w, g, h, i int32
	var j, k, l, n, x, o, y, z, A int32
	c = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != c {
		goto c
	}
	f = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 9 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, _consts[44]))
	if g != 0 {
		goto f
	}
	h = 9
g:
	if g != 0 {
		goto h
	}
	i = 14
i:
	j = i
	k = h
	l = f
	n = 1
j:
	Fn9530(m, k, n, 0, j, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9213(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn7437(m, o, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn9216(m, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
c:
	d = 1
	Fn9529(m, d, d)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		e = 0
		j = e
		k = c
		l = 0
		n = e
		goto j
	}
a:
	return
d:
	s = *(*int32)(unsafe.Add(a, _consts[62]))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s == t {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[63]))
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if u == v {
		goto b
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto e
f:
	h = 1
	goto g
h:
	i = 0
	goto i
}
func Fn7580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, n, o, p, q, h, r, i, f, s, d, j, g, t, e, k int32
	var l, b int32
	a = 0
	n = Fn9253(m, l0, a, a)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		b = a
		goto a
	}
	p = Fn9246(m, l0)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p != 0 {
		b = a
		goto a
	}
c:
	h = Fn9246(m, l0)
	c = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if h < 0 {
		b = a
		goto a
	}
	if h&128 != 0 {
		goto c
	}
	i = a
d:
	f = Fn9246(m, l0)
	c = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if f < 0 {
		b = a
		goto a
	}
	d = f&127 | i<<7
	if 2048 < uint32(d) {
		b = a
		goto a
	}
	if f&128 != 0 {
		i = d
		goto d
	}
	j = a
e:
	g = Fn9246(m, l0)
	c = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if g < 0 {
		b = a
		goto a
	}
	e = g&127 | j<<7
	if 2048 < uint32(e) {
		b = a
		goto a
	}
	if g&128 != 0 {
		j = e
		goto e
	}
	if d == 0 {
		b = a
		goto a
	}
	if e == 0 {
		b = a
		goto a
	}
	k = 15
	if l2 != 0 {
		b = k
		goto a
	}
	l = *(*int32)(unsafe.Add(c, uint32(l1)))
	*(*int32)(unsafe.Add(c, uint32(l)+4)) = e
	*(*int32)(unsafe.Add(c, uint32(l))) = d
	b = k
a:
	return b
b:
	return 0
}
func Fn7618(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, e, f, g, h, q, c, r, i, j, s, t, k, l, n int32
	var o, u, v, d, w int32
	p = m.G0
	b = p - 16
	m.G0 = b
	e = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(f) {
		goto c
	}
	if f == 0 {
		d = e
		goto a
	}
	c = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 4 {
		goto d
	}
	j = 1
	s = Fn9553(m, c, b+12, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		goto e
	}
	k = j
	l = 9
	n = c
f:
	o = 0
	Fn9530(m, l, k, o, o, n)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
g:
	m.G0 = b + 16
	return
a:
	Fn7366(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto g
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = v
	goto a
c:
	g = 1
	h = 0
	Fn9529(m, h, g)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		k = h
		l = g
		n = 0
		goto f
	}
b:
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = i
	goto a
}
func Fn7692(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, D, r, E, i, F, s, G, j, H, t, I, u, v, w, x int32
	var y, z, J, k, A, B, g, e, h int32
	var K, l, c, L, n, d, N, O, P, f, Q, o, b float64
	var C, p int64
	q = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 2 {
		goto e
	}
	i = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 5 {
		goto f
	}
	s = 1
	l = Fn9556(m, i, s)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if base.F64_ne(l, l) != 0 {
		u = i
		v = s
		goto g
	}
	c = l
h:
	j = l0 - -64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H == 5 {
		goto i
	}
	t = 2
	n = Fn9556(m, j, t)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if base.F64_eq(n, n) != 0 {
		d = n
		goto d
	}
	u = j
	v = t
g:
	w = 20
	x = u
	y = v
	z = 9
j:
	Fn9530(m, z, y, 0, w, x)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	if base.F64_eq(d, d)&base.F64_eq(c, c) == 0 {
		goto k
	}
	C = base.I64_reinterpret_f64(d)
	k = base.I32_wrap_i64(int64(uint64(C) >> 32))
	A = base.I32_wrap_i64(C)
	if k-1072693248|A == 0 {
		goto l
	}
	B = int32(uint32(k)>>30) & 2
	p = base.I64_reinterpret_f64(c)
	g = B | base.I32_wrap_i64(int64(uint64(p)>>63))
	e = base.I32_wrap_i64(int64(uint64(p)>>32)) & 2147483647
	if e|base.I32_wrap_i64(p) == 0 {
		goto m
	}
	h = k & 2147483647
	if h|A == 0 {
		goto n
	}
	if h != 2146435072 {
		goto o
	}
	if e != 2146435072 {
		goto p
	}
	O = *(*float64)(unsafe.Add(a, uint32(g<<3)+uint32(_consts[64])))
	b = O
a:
	*(*float64)(unsafe.Add(a, uint32(l1))) = b
	return
e:
	r = 2
	Fn9529(m, r, r)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		w = 0
		x = q
		y = q
		z = 1
		goto j
	}
b:
	return
f:
	K = *(*float64)(unsafe.Add(a, uint32(i)))
	c = K
	goto h
i:
	L = *(*float64)(unsafe.Add(a, uint32(j)))
	d = L
	goto d
k:
	b = base.F64_add(c, d)
	goto a
l:
	N = Fn27891(m, c)
	a = m.M
	b = N
	goto a
c:
	b = o
	goto a
p:
	Q = *(*float64)(unsafe.Add(a, uint32(g<<3)+uint32(_consts[65])))
	o = Q
	goto c
o:
	if base.B2i32(e != 2146435072)&base.B2i32(uint32(e) <= uint32(h+67108864)) == 0 {
		goto q
	}
	if B != 0 {
		goto r
	}
s:
	P = Fn27891(m, base.F64_abs(base.F64_div(c, d)))
	a = m.M
	f = P
t:
	switch g - 1 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
		o = f
		goto c
	}
x:
	b = float64(-3.141592653589793)
	goto a
y:
	b = float64(3.141592653589793)
	goto a
m:
	switch g - 2 {
	case 0:
		goto y
	case 1:
		goto x
	default:
		o = c
		goto c
	}
n:
	b = base.F64_copysign(float64(1.5707963267948966), c)
	goto a
q:
	b = base.F64_copysign(float64(1.5707963267948966), c)
	goto a
r:
	if uint32(e+67108864) < uint32(h) {
		f = float64(0)
		goto t
	}
	goto s
w:
	b = base.F64_add(base.F64_add(f, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
v:
	b = base.F64_sub(float64(3.141592653589793), base.F64_add(f, float64(-1.2246467991473532e-16)))
	goto a
u:
	b = base.F64_neg(f)
	goto a
}
func Fn7724(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, am, D, an, k, ao, E, ap, l, aq, F, ar, G, H, I, J int32
	var K, L, as, N, n, O, P, Q, R, o, g, S, T, U, p, h int32
	var V, W, q, X, Y, i int32
	var at, r, b, au, s, d, Z, aa, e float64
	var f, t, c, ab, ac, ad, ae, u, af, ag, ah, v, w, x, ai, aj int64
	var y, z, j, A, ak, B, al int64
	C = 0
	am = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if am != 2 {
		goto g
	}
	k = l0 + 48
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ao == 5 {
		goto h
	}
	E = 1
	r = Fn9556(m, k, E)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if base.F64_ne(r, r) != 0 {
		G = k
		H = E
		goto i
	}
	b = r
j:
	l = l0 - -64
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aq == 5 {
		goto k
	}
	F = 2
	s = Fn9556(m, l, F)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if base.F64_eq(s, s) != 0 {
		d = s
		goto c
	}
	G = l
	H = F
i:
	I = 20
	J = G
	K = H
	L = 9
l:
	Fn9530(m, L, K, 0, I, J)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	f = base.I64_reinterpret_f64(d)
	t = f << 1
	if t == 0 {
		goto d
	}
	if base.F64_ne(d, d) != 0 {
		goto d
	}
	c = base.I64_reinterpret_f64(b)
	N = 2047
	n = base.I32_wrap_i64(int64(uint64(c)>>52)) & N
	if n != N {
		goto m
	}
d:
	Z = base.F64_mul(b, d)
	e = base.F64_div(Z, Z)
a:
	*(*float64)(unsafe.Add(a, uint32(l1))) = e
	return
g:
	D = 2
	Fn9529(m, D, D)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		I = 0
		J = C
		K = C
		L = 1
		goto l
	}
b:
	return
h:
	at = *(*float64)(unsafe.Add(a, uint32(k)))
	b = at
	goto j
k:
	au = *(*float64)(unsafe.Add(a, uint32(l)))
	d = au
	goto c
m:
	ab = c << 1
	if uint64(ab) <= uint64(t) {
		goto n
	}
	O = base.I32_wrap_i64(int64(uint64(f)>>52)) & 2047
	if n == 0 {
		goto o
	}
	g = n
	u = c&4503599627370495 | 4503599627370496
p:
	if O == 0 {
		goto q
	}
	h = O
	v = f&4503599627370495 | 4503599627370496
r:
	if h < g {
		goto s
	}
	y = u
	q = g
t:
	z = y - v
	if z < 0 {
		j = y
		goto e
	}
	if z != 0 {
		j = z
		goto e
	}
	e = base.F64_mul(b, float64(0))
	goto a
n:
	if t == ab {
		goto u
	}
	aa = b
v:
	e = aa
	goto a
u:
	aa = base.F64_mul(b, float64(0))
	goto v
o:
	P = 0
	ac = c << 12
	if 0 <= ac {
		goto w
	}
	o = P
x:
	g = o
	u = c << (uint(base.I64_extend_i32_u(1-o)) % 64)
	goto p
w:
	ad = ac
	Q = P
y:
	R = Q - 1
	ae = ad << 1
	if 0 <= ae {
		ad = ae
		Q = R
		goto y
	}
	o = R
	goto x
q:
	S = 0
	af = f << 12
	if 0 <= af {
		goto z
	}
	p = S
A:
	h = p
	v = f << (uint(base.I64_extend_i32_u(1-p)) % 64)
	goto r
z:
	ag = af
	T = S
B:
	U = T - 1
	ah = ag << 1
	if 0 <= ah {
		ag = ah
		T = U
		goto B
	}
	p = U
	goto A
s:
	w = u
	V = g
C:
	x = w - v
	if x < 0 {
		ai = w
		goto f
	}
	if x != 0 {
		ai = x
		goto f
	}
	e = base.F64_mul(b, float64(0))
	goto a
D:
	y = aj
	q = h
	goto t
f:
	aj = ai << 1
	W = V - 1
	if h < W {
		w = aj
		V = W
		goto C
	}
	goto D
e:
	if uint64(j) <= 4503599627370495 {
		goto E
	}
	B = j
	i = q
F:
	if 0 < i {
		goto G
	}
	al = int64(uint64(B) >> (uint(base.I64_extend_i32_u(1-i)) % 64))
H:
	e = base.F64_reinterpret_i64(al | c&int64(-9223372036854775807-1))
	goto a
E:
	A = j
	X = q
I:
	Y = X - 1
	ak = A << 1
	if uint64(A) < 2251799813685248 {
		A = ak
		X = Y
		goto I
	}
	B = ak
	i = Y
	goto F
G:
	al = B - 4503599627370496 | base.I64_extend_i32_u(i)<<52
	goto H
}
func Fn7726(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, s, g, t, b, u, h, v, c, w, i, x, j, k, l, n int32
	var o, p, y int32
	var z, d, q, A, e, r, B float64
	f = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 2 {
		goto c
	}
	b = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 5 {
		goto d
	}
	h = 1
	d = Fn9556(m, b, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if base.F64_ne(d, d) != 0 {
		j = b
		k = h
		goto e
	}
	q = d
f:
	c = l0 - -64
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if w == 5 {
		goto g
	}
	i = 2
	e = Fn9556(m, c, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if base.F64_eq(e, e) != 0 {
		r = e
		goto b
	}
	j = c
	k = i
e:
	l = 20
	n = j
	o = k
	p = 9
h:
	Fn9530(m, p, o, 0, l, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	B = Fn27915(m, q, r)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l1))) = B
	return
c:
	g = 2
	Fn9529(m, g, g)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		l = 0
		n = f
		o = f
		p = 1
		goto h
	}
a:
	return
d:
	z = *(*float64)(unsafe.Add(a, uint32(b)))
	q = z
	goto f
g:
	A = *(*float64)(unsafe.Add(a, uint32(c)))
	r = A
	goto b
}
func Fn7743(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, d, i, e, j, k, l, n, o, c int32
	var p, q int64
	_ = k
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	b = Fn9107(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[66]))
	if d != -1 {
		goto d
	}
e:
	if b != 0 {
		goto f
	}
	k = 25554360
	l = Fn12060(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[66])) = l
	n = Fn12061(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[67])) = n
	o = *(*int32)(unsafe.Add(a, _consts[66]))
	c = o
a:
	if c < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return
b:
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
c:
	return
d:
	i = *(*int32)(unsafe.Add(a, _consts[67]))
	if i != -1 {
		c = d
		goto a
	}
	goto e
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[66])) = e
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[67])) = j
	p = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*uint32)(unsafe.Add(a, _consts[68])) = uint32(p)
	q = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, _consts[69])) = q
	c = e
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
}
func Fn7834(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, t, e, u, b, v, w, f, g, x, h, c, y, z, i, j int32
	var A, k, l, n, o, p, q, B, r, s, C, D int32
	d = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 2 {
		goto c
	}
	b = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 6 {
		goto d
	}
	f = 1
	g = Fn9547(m, b, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g == 0 {
		k = b
		l = f
		goto e
	}
	h = g
f:
	c = l0 - -64
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if y == 6 {
		goto g
	}
	i = 2
	j = Fn9547(m, c, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if j != 0 {
		r = j
		goto b
	}
	k = c
	l = i
e:
	n = 4
	o = k
	p = l
	q = 9
h:
	Fn9530(m, q, p, 0, n, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return
b:
	s = 16
	C = *(*int32)(unsafe.Add(a, _consts[70]))
	if C == 0 {
		goto i
	}
j:
	D = Fn28015(m, h+s, r+s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	return
c:
	e = 2
	Fn9529(m, e, e)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		n = 0
		o = d
		p = d
		q = 1
		goto h
	}
a:
	return
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	h = w
	goto f
g:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	r = z
	goto b
i:
	*(*int32)(unsafe.Add(a, _consts[70])) = 25711880
	goto j
}
func Fn7998(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, a, i, j, d, e, k, l, q, n, g, o, p, h, r int32
	if l1 != 0 {
		goto b
	}
	h = l0
c:
	r = 0
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(r)
	return h - l0
b:
	f = l1
	c = l0
	a = l0
d:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	j = f - 1
	if uint32(j) < 2 {
		goto a
	}
	if i != 37 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if base.B2i32(uint32(d-48) < 10)|base.B2i32(uint32(d|32-97) < 6) == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if base.B2i32(uint32(e-48) < 10)|base.B2i32(uint32(e|32-97) < 6) == 0 {
		goto a
	}
	k = 6
	l = 9
	q = int32(uint32(e)>>(uint(k)%32))*l + (e&15 | (int32(uint32(d)>>(uint(k)%32))*l+d)<<4)
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(q)
	n = a + 2
	g = f - 3
e:
	o = 1
	p = c + o
	if g != 0 {
		f = g
		c = p
		a = n + o
		goto d
	}
	h = p
	goto c
a:
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(i)
	n = a
	g = j
	goto e
}
func Fn8047(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, r, f, g, h, i, j, k, s, l, n, o, p, t int32
	var b, u, q, v int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(c) {
		goto c
	}
	f = 0
	if c == f {
		b = f
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if g == 3 {
		b = 1
		goto a
	}
	h = 2
	if g == h {
		goto d
	}
	i = 1
	j = l0 + 48
	k = Fn9550(m, j, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if k != 2 {
		goto e
	}
	l = j
	n = 9
	o = i
	p = h
f:
	Fn9530(m, n, o, 0, p, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	return
a:
	u = *(*int32)(unsafe.Add(a, _consts[71]))
	if b != 0 {
		goto g
	}
	q = 12
h:
	v = *(*int32)(unsafe.Add(a, uint32(u+q)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	return
e:
	b = base.B2i32(k != 0)
	goto a
d:
	b = 0
	goto a
c:
	d = 1
	e = 0
	Fn9529(m, e, d)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		l = e
		n = d
		o = 0
		p = 0
		goto f
	}
b:
	return
g:
	q = 144
	goto h
}
func Fn8212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, i, e, c, j, f, k, l, n, o, d, p, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b == 1 {
		goto c
	}
	c = Fn9493(m, b, 1, 24)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	f = c + 16
	if b != 0 {
		goto e
	}
f:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(k)
	d = c
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if p&64 != 0 {
		goto g
	}
	g = 262
h:
	h = g
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = h
	return 0
c:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	o = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[72])))
	d = o
	goto a
j:
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	d = l
	goto a
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if i != 0 {
		goto j
	}
	h = 1
	goto i
d:
	return 0
e:
	base.MemoryCopy(m, f, e, b)
	goto f
g:
	g = 6
	goto h
}
func Fn8213(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, i, e, c, j, f, k, l, n, o, d, p, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if b|i != 0 {
		goto b
	}
	h = 1
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = h
	return 0
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 2 <= uint32(b) {
		goto d
	}
	if b == 0 {
		goto e
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	o = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[72])))
	d = o
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if p&64 != 0 {
		goto f
	}
	g = 262
g:
	h = g
	goto c
d:
	c = Fn9493(m, b, 1, 24)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	f = c + 16
	if b != 0 {
		goto i
	}
j:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(k)
	d = c
	goto a
h:
	return 0
i:
	base.MemoryCopy(m, f, e, b)
	goto j
e:
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	d = l
	goto a
f:
	g = 6
	goto g
}
func Fn8373(m *base.Module) int32 {
	a := m.M
	var b, g, h, i, j, k, c, l, n, o, p, d, q, r, s, t int32
	var u, v, w, e, x, y, f, z int32
	_, _, _ = j, l, o
	b = 0
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < b {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[73]))
	if i != -1 {
		goto b
	}
c:
	o = 25634692
	p = *(*int32)(unsafe.Add(a, _consts[76]))
	d = 44
	q = Fn11258(m, p+d, 8686069, 4)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+36))
	*(*int32)(unsafe.Add(a, _consts[77])) = s
	t = *(*int32)(unsafe.Add(a, _consts[76]))
	u = Fn11258(m, t+d, 8709409, 3)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+36))
	*(*int32)(unsafe.Add(a, _consts[78])) = w
	e = *(*int32)(unsafe.Add(a, _consts[79]))
	if e != 0 {
		goto d
	}
	f = b
e:
	z = m.G0
	m.G0 = z + 32
	return f
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	j = 25634844
	k = *(*int32)(unsafe.Add(a, _consts[74]))
	c = 1
	*(*int32)(unsafe.Add(a, _consts[74])) = k + c
	l = 25634936
	n = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = n + c
	goto c
d:
	x = m.T0[e].(func(*base.Module) int32)(m)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		f = x
		goto e
	}
	return 0
}
func Fn8410(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, d, g, h, i, c, j int32
	e = m.G0
	b = e - 336
	m.G0 = b
	f = 25635036
	base.MemoryCopy(m, f, int32(23223184), int32(104))
	*(*int32)(unsafe.Add(a, _consts[80])) = 6621
	*(*int32)(unsafe.Add(a, _consts[81])) = 8
	d = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = d
	base.MemoryFill(m, b+4, d, int32(332))
	g = *(*int32)(unsafe.Add(a, _consts[83]))
	h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, 8600262, 9, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 23103888
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn9623(m, b+4, 0, 536870912)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, _consts[84])) = c
		*(*int32)(unsafe.Add(a, uint32(c)+252)) = 6622
		*(*int32)(unsafe.Add(a, uint32(c)+240)) = 25635036
		m.G0 = b + 336
		return 0
	}
a:
	return 0
}
func Fn8432(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, d, q, r, s, t, e, f, u, c, g, h int32
	var i, j, v, w, k int32
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	if o == 8 {
		goto c
	}
	d = 0
d:
	q = Fn9566(m, n, d, 8556841, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	e = *(*int32)(unsafe.Add(a, uint32(t-8)))
	if e == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c == 0 {
		goto f
	}
	g = Fn28022(m, c)
	a = m.M
	h = 0
	if h < g {
		goto g
	}
	i = h
h:
	j = i
i:
	v = Fn13203(m, e, c, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto j
	}
	k = 3
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
b:
	m.G0 = b + 32
	return
c:
	d = l0 + 16
	goto d
a:
	return
e:
	f = 0
	Fn11878(m, f, 8490611, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	j = 0
	goto i
g:
	i = g
	goto h
j:
	k = 2
	goto k
}
func Fn8664(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, d, h, i, j, k, l, e, f, n, o, p, q, r, s int32
	var t, u, v, c int32
	g = m.G0
	b = g - 16
	m.G0 = b
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	k = Fn11852(m, b+12, 0, 9005990, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = s
b:
	m.G0 = b + 16
	return c
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	h = *(*int32)(unsafe.Add(a, uint32(d)+556))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.T0[i].(func(*base.Module, int32, int32, int32, int32))(m, d, 2000, 9210829, 8935364)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		c = 1
		goto b
	}
a:
	return 0
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	n = *(*int32)(unsafe.Add(a, uint32(f)+556))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.T0[o].(func(*base.Module, int32, int32, int32, int32))(m, f, 2008, 9210829, 8397365)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = 1
	goto b
}
func Fn8665(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, d, h, i, j, k, l, e, f, n, o, p, q, r, s int32
	var t, u, v, c int32
	g = m.G0
	b = g - 16
	m.G0 = b
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	k = Fn11852(m, b+12, 0, 9005982, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = s
b:
	m.G0 = b + 16
	return c
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	h = *(*int32)(unsafe.Add(a, uint32(d)+556))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.T0[i].(func(*base.Module, int32, int32, int32, int32))(m, d, 2000, 9210829, 8935364)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		c = 1
		goto b
	}
a:
	return 0
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	n = *(*int32)(unsafe.Add(a, uint32(f)+556))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.T0[o].(func(*base.Module, int32, int32, int32, int32))(m, f, 2008, 9210829, 8397365)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = 1
	goto b
}
func Fn8783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, d, e, f, k, l, n, g, o, p, q, c, r int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto d
	}
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto b
	}
	switch l1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	o = *(*int32)(unsafe.Add(a, uint32(g)+556))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.T0[p].(func(*base.Module, int32, int32, int32, int32))(m, g, 2054, 9210829, 8905374)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
b:
	c = 1
a:
	r = m.G0
	m.G0 = r + 32
	return c
d:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e) <= 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	k = *(*int32)(unsafe.Add(a, uint32(f)+556))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.T0[l].(func(*base.Module, int32, int32, int32, int32))(m, f, 2054, 9210829, 8905374)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	c = 1
	goto a
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+644)) = uint8(base.B2i32(j != d))
	c = d
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	c = 0
	goto a
c:
	return 0
}
func Fn8831(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, i, b, j, d, k, c, l, n, o, p, q, r, s int32
	var t, u, v, e, w int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[85]))
	i = *(*int32)(unsafe.Add(a, _consts[86]))
	b = Fn8576(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	d = h<<2 + 140
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = m.T0[k].(func(*base.Module, int32, int32) int32)(m, b, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, b, l0<<4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	r = *(*int32)(unsafe.Add(a, _consts[87]))
	s = m.T0[r].(func(*base.Module) int32)(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.MemoryCopy(m, c+36, s, int32(104))
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	e = c
f:
	w = m.G0
	m.G0 = w + 32
	return e
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	e = 0
	goto f
d:
	base.MemoryFill(m, c, int32(0), d)
	goto e
}
func Fn8837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, h, i, j, k, l, d, e, n, f, o, p, q, r, s int32
	var t, u, v, c int32
	var w, x, y int64
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+68))
	m.T0[i].(func(*base.Module, int32, int32, int32))(m, l0, l3, l4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+92))
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	d = 1
	e = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l0, b+24, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		c = d
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	f = m.T0[e].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b+16, l2, l3, l4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f == 0 {
		c = d
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = d
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+100))
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	m.T0[u].(func(*base.Module, int32, int32, int32, int32))(m, l0, b+8, l3, l4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = 0
b:
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn8941(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, g, b, e, c, k, d, l, h, n, o, p, q, i int32
	_ = p
	f = 0
	j = m.G0
	g = 16
	b = j - g
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	c = Fn9269(m, e+g, 8992232, 65673, b+12, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 7097
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7098
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 7099
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	h = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(h)
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	o = n | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(o)
	p = Fn9243(m, c, h, d, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = f
c:
	m.G0 = b + 16
	return i
a:
	return 0
b:
	i = -1
	goto c
}
func Fn8971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, f, g, e, h, i, j, k, l, n, o, d, b int32
	c = -1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch f - 3 {
	case 0:
		goto c
	default:
		b = c
	case 2:
		goto d
	case 4:
		goto e
	}
a:
	return b
b:
	*(*int32)(unsafe.Add(a, _consts[88])) = d
	b = 0
	goto a
f:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if n^24946|(o^119) != 0 {
		b = c
		goto a
	}
	d = 3
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1+20))))
	if k^1768125281|(l^105) != 0 {
		b = c
		goto a
	}
	d = 2
	goto b
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l1+19)))
	if i^1663922030|(j^1819440227) != 0 {
		b = c
		goto a
	}
	d = 1
	goto b
c:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	e = l1 + 18
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g^27745|(h^108) != 0 {
		goto f
	}
	d = 0
	goto b
}
func Fn8985(m *base.Module) {
	a := m.M
	var v, w, x, y, z, A, n, g, o, h, i, B, p, C, b, q int32
	var j, r, c, k, D, s, d, E, F, G, H, t, l, I, e, u int32
	var f, J, K, L, N, O, P, Q int32
	_ = P
	v = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if v != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[90]))
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if x != 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[92]))
	if base.B2i32(A != 0) == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, _consts[93]))
	if n != 0 {
		b = n
		goto b
	}
	g = 0
	o = *(*int32)(unsafe.Add(a, _consts[92]))
	if o == g {
		b = g
		goto b
	}
	h = o
i:
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i != 0 {
		goto j
	}
k:
	p = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if p != 0 {
		h = p
		goto i
	}
	b = g
b:
	*(*int32)(unsafe.Add(a, _consts[90])) = b
	q = *(*int32)(unsafe.Add(a, _consts[94]))
	if q != -1 {
		e = q
		goto c
	}
	j = 0
	r = *(*int32)(unsafe.Add(a, _consts[92]))
	if r == j {
		e = j
		goto c
	}
	c = r
l:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k != 0 {
		goto m
	}
n:
	s = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if s != 0 {
		c = s
		goto l
	}
	e = j
c:
	u = e
o:
	*(*int32)(unsafe.Add(a, _consts[95])) = u
h:
	f = *(*int32)(unsafe.Add(a, _consts[90]))
	if f == 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if J&64 != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = K + 1
a:
	L = Fn9102(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto p
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if base.B2i32(L != -1)&(O^1) != 0 {
		goto e
	}
	P = 25635920
	Q = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = Q | 2
e:
	return
g:
	y = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[90])) = y
	z = *(*int32)(unsafe.Add(a, _consts[99]))
	u = z
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(i)+104))
	b = C
	goto b
j:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if B != 1 {
		goto q
	}
	goto k
r:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, _consts[44]))
	if F == 0 {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if G != 149 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if H != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[100]))
	if t != 0 {
		l = t
		goto f
	}
d:
	l = d
f:
	I = *(*int32)(unsafe.Add(a, uint32(l)+20))
	e = I
	goto c
m:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if D != 1 {
		goto r
	}
	goto n
s:
	E = *(*int32)(unsafe.Add(a, uint32(k)+68))
	l = E
	goto f
p:
	return
}
func Fn9027(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t int32
	c = Fn11261(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if e&64 == 0 {
		goto b
	}
c:
	Fn9581(m, l1, 8827883, 4, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn9577(m, l1, 8815075, 4, h&15)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn9577(m, l1, 8537559, 5, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn9577(m, l1, 8714586, 5, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn9577(m, l1, 8773593, 10, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn9577(m, l1, 8773538, 11, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn9577(m, l1, 8914515, 11, s)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return l1
	}
a:
	return 0
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 1
	goto c
}
func Fn9062(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, b, d, i, f, j, k, l, n, e, o, g, p int32
	h = m.G0
	c = h - 16
	m.G0 = c
	b = Fn28022(m, l1)
	a = m.M
	if 2 <= uint32(b) {
		goto c
	}
	if b == 0 {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	n = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[72])))
	e = n
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o&64 != 0 {
		goto e
	}
	g = 262
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	Fn9063(m, l0, c, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	m.G0 = c + 16
	return
c:
	d = Fn9493(m, b, 1, 24)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if b != 0 {
		goto g
	}
h:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(j)
	e = d
	goto a
b:
	return
g:
	base.MemoryCopy(m, f, l1, b)
	goto h
d:
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	e = k
	goto a
e:
	g = 6
	goto f
}
func Fn9064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, c, h, e, i, j, k, l, d, n, f, o int32
	g = m.G0
	b = g - 16
	m.G0 = b
	if 2 <= uint32(l2) {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	l = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[72])))
	d = l
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n&64 != 0 {
		goto e
	}
	f = 262
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	Fn9063(m, l0, b, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	m.G0 = b + 16
	return
c:
	c = Fn9493(m, l2, 1, 24)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = c + 16
	if l2 != 0 {
		goto g
	}
h:
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+e))) = uint8(i)
	d = c
	goto a
b:
	return
g:
	base.MemoryCopy(m, e, l1, l2)
	goto h
d:
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	d = j
	goto a
e:
	f = 6
	goto f
}
func Fn9078(m *base.Module, l0 int32) {
	a := m.M
	var s, b, t, f, g, n, i, u, j, o, k, l, v, p, w, q int32
	var c, h, x, y, d, e, z, r, A, B, C int32
	_, _ = x, B
	s = m.G0
	b = s - 16
	m.G0 = b
	t = Fn11258(m, l0, 9008376, 10)
	a = m.M
	if t == 0 {
		goto b
	}
	f = 9008376
	g = 0
	Fn27800(m)
	a = m.M
	n = Fn28014(m, f, 61)
	a = m.M
	if f == n {
		goto d
	}
	i = n - f
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[101]))))
	if u != 0 {
		c = g
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[102]))
	if j == 0 {
		c = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if o == 0 {
		c = g
		goto a
	}
	k = o
	l = j + 4
e:
	v = Fn28025(m, f, k, i)
	a = m.M
	if v == 0 {
		goto f
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if q != 0 {
		k = q
		l = l + 4
		goto e
	}
	c = g
a:
	h = c
h:
	if h == 0 {
		goto i
	}
	d = Fn28022(m, h)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	r = e + 16
	if d != 0 {
		goto j
	}
k:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(d+r))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	B = Fn11300(m, l0, 9008376, 10, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
b:
	m.G0 = b + 16
	return
d:
	h = 0
	goto h
l:
	c = p + 1
	goto a
f:
	p = k + i
	w = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if w == 61 {
		goto l
	}
	goto g
i:
	x = Fn11318(m, l0, 9008376, 10)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto b
	}
c:
	return
j:
	base.MemoryCopy(m, r, h, d)
	goto k
}
func Fn9216(m *base.Module, l0 int32) {
	a := m.M
	var e, c, i, j, f, b, k, l, d, g, n, h, o int32
	_ = j
	e = *(*int32)(unsafe.Add(a, _consts[103]))
	if e != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	if c != 0 {
		goto c
	}
d:
	return
b:
	*(*int32)(unsafe.Add(a, _consts[103])) = e - 1
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if g != 0 {
		goto f
	}
	h = 0
g:
	Fn9214(m, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto h
	}
	goto d
e:
	j = 25563384
	f = *(*int32)(unsafe.Add(a, _consts[105]))
	b = f - 1
	*(*int32)(unsafe.Add(a, _consts[105])) = b
	k = *(*int32)(unsafe.Add(a, _consts[106]))
	if uint32(b) <= uint32(k) {
		d = 0
		goto a
	}
	if uint32(b) <= 8 {
		d = b*12 + 25563392
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[107]))
	d = l + f*12 - 120
a:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = d
	return
f:
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = n
	goto g
h:
	return
}
func Fn9287(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, B, p, h, c, q, C, D, i, j, E, r, k int32
	var s, d, e, F, t, G, H, u, l, v, n, f, I, g, J, K int32
	var L, N, w, O, x, P, Q, R, o int32
	_ = C
	y = m.G0
	b = y - 32
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	A = Fn9565(m, z, 9053415, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != -1 {
		goto f
	}
g:
	m.G0 = b + 32
	return
a:
	return
f:
	p = *(*int32)(unsafe.Add(a, _consts[108]))
	if p != 0 {
		goto h
	}
	h = 25636976
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q == 0 {
		goto j
	}
	i = q
k:
	j = *(*int32)(unsafe.Add(a, uint32(h)+16))
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	r = *(*int32)(unsafe.Add(a, uint32(j+(E|i)<<2)))
	if r == -1 {
		goto l
	}
	k = r + j
	s = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if s == c {
		n = k
		goto c
	}
	d = k
	e = s
m:
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if F != i {
		goto b
	}
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t != G {
		goto b
	}
	H = Fn28009(m, e+16, c+16, t)
	a = m.M
	if H == 0 {
		n = d
		goto c
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u == -1 {
		goto n
	}
	l = u + j
	v = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if v != c {
		d = l
		e = v
		goto m
	}
	n = l
c:
	f = n
d:
	if f != 0 {
		goto o
	}
	g = 0
p:
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	K = Fn9263(m, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == -1 {
		goto q
	}
	x = 3
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if P != 23128176 {
		o = x
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Fn11505(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = x
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	goto g
h:
	h = p
	goto i
j:
	C = Fn11774(m, c)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = D
	goto k
l:
	f = 0
	goto d
n:
	f = 0
	goto d
o:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	g = I
	goto p
q:
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 16
	w = 2
	Fn9220(m, g, 0, 8, w, 1, 46, 9215551, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = w
	goto e
}
func Fn9291(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, d, b, h, e, i, j, k, l, n, o, f, p, q, r int32
	var s int32
	var t int64
	_ = k
	g = m.G0
	c = g - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = Fn9465(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(e)
	t = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	i = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = Fn10041(m, j, b, c, e, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if n&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	f = o - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	Fn11805(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn11805(m, d+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	Fn9443(m, d)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = c + 16
		return 0
	}
a:
	return 0
}
func Fn9299(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, d, b, h, e, i, j, k, l, n, o, f, p, q, r int32
	var s int32
	var t int64
	_ = k
	g = m.G0
	c = g - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = Fn9465(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(e)
	t = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	i = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = Fn10041(m, j, b, c, e, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if n&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	f = o - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	Fn11805(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn11805(m, d+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	Fn9443(m, d)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = c + 16
		return 0
	}
a:
	return 0
}
func Fn9323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var z, c, o, p, A, B, b, C, D, q, g, E, F, h, i, G int32
	var r, j, s, d, e, H, t, I, J, u, k, v, l, f, K, n int32
	var w, L, N, x, O, P, y, Q int32
	_, _ = E, L
	z = m.G0
	c = z - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	p = 4
	A = *(*int32)(unsafe.Add(a, uint32(o+l2<<(uint(p)%32))))
	B = *(*int32)(unsafe.Add(a, uint32(o+l3<<(uint(p)%32))))
	b = Fn9849(m, A, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = Fn11775(m, b+16, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	g = q + l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if g == 0 {
		goto f
	}
	h = g
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(i+(G|h)<<2)))
	if r == -1 {
		goto h
	}
	j = r + i
	s = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if s == b {
		l = j
		goto c
	}
	d = j
	e = s
i:
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if H != h {
		goto b
	}
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t != I {
		goto b
	}
	J = Fn28009(m, e+16, b+16, t)
	a = m.M
	if J == 0 {
		l = d
		goto c
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u == -1 {
		goto j
	}
	k = u + i
	v = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if v != b {
		d = k
		e = v
		goto i
	}
	l = k
c:
	f = l
d:
	if f != 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l5)))
	if l4 == 3 {
		goto l
	}
	w = 8
m:
	*(*int32)(unsafe.Add(a, uint32(l5))) = n + w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	L = Fn11291(m, l0, b, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	x = n
n:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if O&64 != 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	y = P - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto e
	}
	Fn9443(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	return x
a:
	return 0
f:
	E = Fn11774(m, b)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = F
	goto g
h:
	f = 0
	goto d
j:
	f = 0
	goto d
k:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	x = K
	goto n
l:
	w = 12
	goto m
}
func Fn9342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, h, H, I, e, b, n, J, K, o, i, L, N, O, P, p int32
	var q, Q, R, r, f, S, T, U, c, s, V, W, t, j, X, Y int32
	var Z, aa, u, v, ab, ac, w, ad, k, x, g, ae, af, ag, d, y int32
	var ah, ai, z, l, aj, ak, al, am, A, B, an, ao, C, D, E, F int32
	G = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(h)+68))
	I = base.I32_div_s(l1-H, int32(7))
	e = *(*int32)(unsafe.Add(a, uint32(G+I)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 <= n {
		J = *(*int32)(unsafe.Add(a, uint32(b)+36))
		K = base.I32_div_s(l2-J, int32(36))
		Fn9429(m, b, K, n)
		a = m.M
		o = -1
		*(*int32)(unsafe.Add(a, uint32(l2)+32)) = o
		*(*int32)(unsafe.Add(a, uint32(l2)+8)) = o
	} else {
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 <= i {
		L = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		if L != i {
			N = *(*int32)(unsafe.Add(a, uint32(b)+36))
			O = base.I32_div_s(l2-N, int32(36))
			Fn9429(m, b, O, i)
			a = m.M
		} else {
			P = *(*int32)(unsafe.Add(a, uint32(l2)+24))
			*(*int32)(unsafe.Add(a, uint32(l2)+28)) = P
		}
		p = -1
		*(*int32)(unsafe.Add(a, uint32(l2)+24)) = p
		*(*int32)(unsafe.Add(a, uint32(l2))) = p
	} else {
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if 0 <= q {
		Q = *(*int32)(unsafe.Add(a, uint32(b)+36))
		R = base.I32_div_s(l2-Q, int32(36))
		Fn9429(m, b, R, q)
		a = m.M
		r = -1
		*(*int32)(unsafe.Add(a, uint32(l2)+28)) = r
		*(*int32)(unsafe.Add(a, uint32(l2)+4)) = r
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = -1
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(b)+36))
	T = *(*int32)(unsafe.Add(a, uint32(h)+68))
	U = base.I32_div_s(f-T, int32(28))
	c = S + U*36
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 <= s {
		V = *(*int32)(unsafe.Add(a, uint32(b)+36))
		W = base.I32_div_s(c-V, int32(36))
		Fn9429(m, b, W, s)
		a = m.M
		t = -1
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 <= j {
		X = *(*int32)(unsafe.Add(a, uint32(c)+4))
		if X != j {
			Y = *(*int32)(unsafe.Add(a, uint32(b)+36))
			Z = base.I32_div_s(c-Y, int32(36))
			Fn9429(m, b, Z, j)
			a = m.M
		} else {
			aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
			*(*int32)(unsafe.Add(a, uint32(c)+28)) = aa
		}
		u = -1
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
		*(*int32)(unsafe.Add(a, uint32(c))) = u
	} else {
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 <= v {
		ab = *(*int32)(unsafe.Add(a, uint32(b)+36))
		ac = base.I32_div_s(c-ab, int32(36))
		Fn9429(m, b, ac, v)
		a = m.M
		w = -1
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = -1
	ad = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if ad != 0 {
		k = e + 36
		x = 0
		for {
			g = *(*int32)(unsafe.Add(a, uint32(k)))
			ae = *(*int32)(unsafe.Add(a, uint32(b)+36))
			af = *(*int32)(unsafe.Add(a, uint32(h)+68))
			ag = base.I32_div_s(g-af, int32(28))
			d = ae + ag*36
			y = *(*int32)(unsafe.Add(a, uint32(d)+8))
			if 0 <= y {
				ah = *(*int32)(unsafe.Add(a, uint32(b)+36))
				ai = base.I32_div_s(d-ah, int32(36))
				Fn9429(m, b, ai, y)
				a = m.M
				z = -1
				*(*int32)(unsafe.Add(a, uint32(d)+32)) = z
				*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
			} else {
			}
			l = *(*int32)(unsafe.Add(a, uint32(d)))
			if 0 <= l {
				aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
				if aj != l {
					ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
					al = base.I32_div_s(d-ak, int32(36))
					Fn9429(m, b, al, l)
					a = m.M
				} else {
					am = *(*int32)(unsafe.Add(a, uint32(d)+24))
					*(*int32)(unsafe.Add(a, uint32(d)+28)) = am
				}
				A = -1
				*(*int32)(unsafe.Add(a, uint32(d)+24)) = A
				*(*int32)(unsafe.Add(a, uint32(d))) = A
			} else {
			}
			B = *(*int32)(unsafe.Add(a, uint32(d)+4))
			if 0 <= B {
				an = *(*int32)(unsafe.Add(a, uint32(b)+36))
				ao = base.I32_div_s(d-an, int32(36))
				Fn9429(m, b, ao, B)
				a = m.M
				C = -1
				*(*int32)(unsafe.Add(a, uint32(d)+28)) = C
				*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(g)+4)) = -1
			*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
			*(*int64)(unsafe.Add(a, uint32(g)+8)) = -1
			D = x + 1
			E = *(*int32)(unsafe.Add(a, uint32(e)+32))
			if uint32(D) < uint32(E) {
				k = k + 4
				x = D
				continue
			}
			break
			break
		}
		F = E + 2
	} else {
		F = 2
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	return F
}
func Fn9408(m *base.Module, l0 int32) {
	a := m.M
	var d, j, k, c, b, l, e, f, n, g, o, h, p, q, r, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if j == 92 {
		goto c
	}
d:
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = k - 1
	b = Fn9490(m, c&-8+24)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	e = b + 16
	if c != 0 {
		goto e
	}
f:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(f)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if n == f {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	h = o - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11804(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r&64 != 0 {
		goto g
	}
	i = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	goto d
a:
	return
e:
	base.MemoryCopy(m, e, d+17, c)
	goto f
g:
	i = 6
	goto h
}
func Fn9485(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, h, i, j, k, c, l, d, n, o, p int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[71]))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if b == j {
		goto e
	}
	Fn9440(m, 8904480)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	p = m.G0
	m.G0 = p + 32
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+212))
	m.T0[h].(func(*base.Module, int32))(m, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto b
	}
a:
	return
f:
	Fn9440(m, 9239617)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k - 8
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if l0 == c {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l ^ (l0 + 4 ^ (int32(uint32((c^base.I32_rotr(c, int32(16)))&-16711936)>>(uint(d)%32)) ^ base.I32_rotr(c, d)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	goto b
}
func Fn9486(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, h, i, j, k, c, l, d, n, o, p int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[71]))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if b == j {
		goto e
	}
	Fn9440(m, 8904480)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	p = m.G0
	m.G0 = p + 32
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+212))
	m.T0[h].(func(*base.Module, int32))(m, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto b
	}
a:
	return
f:
	Fn9440(m, 9239617)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k - 32
	c = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l0 == c {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l ^ (l0 + 28 ^ (int32(uint32((c^base.I32_rotr(c, int32(16)))&-16711936)>>(uint(d)%32)) ^ base.I32_rotr(c, d)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	goto b
}
func Fn9487(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, h, i, j, k, c, l, d, n, o, p int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[71]))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if b == j {
		goto e
	}
	Fn9440(m, 8904480)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	p = m.G0
	m.G0 = p + 32
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+212))
	m.T0[h].(func(*base.Module, int32))(m, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto b
	}
a:
	return
f:
	Fn9440(m, 9239617)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k - 48
	c = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if l0 == c {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l ^ (l0 + 44 ^ (int32(uint32((c^base.I32_rotr(c, int32(16)))&-16711936)>>(uint(d)%32)) ^ base.I32_rotr(c, d)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	goto b
}
func Fn9535(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, c, l, d, n, o, e, p, q, f, g, r, h, i, s, t int32
	var u, j, b, v, w int32
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, _consts[44]))
	if l != 0 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if l1&-2 == 16 {
		goto e
	}
	if 3 < uint32(l1-30) {
		goto c
	}
	if d != 6 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o + e
	p = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	Fn9537(m, l0, 8684154, c+e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
b:
	m.G0 = c + 32
	return
c:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if f == 10 {
		goto f
	}
	h = l2
	i = f
g:
	switch i&255 - 2 {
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
		j = 8710982
	}
w:
	b = j
a:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	v = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	Fn9537(m, l0, 8680363, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	goto b
e:
	if d != 6 {
		goto c
	}
	Fn9538(m, l0, 8540610, 0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
d:
	return
u:
	j = 8705109
	goto w
i:
	b = 8780740
	goto a
h:
	b = 8800673
	goto a
p:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	b = 8493992
	goto a
t:
	b = 8896023
	goto a
s:
	b = 8891287
	goto a
m:
	b = 8414685
	goto a
r:
	b = 8839066
	goto a
q:
	b = 8839331
	goto a
o:
	b = 8869551
	goto a
l:
	b = 8758555
	goto a
k:
	b = 8494133
	goto a
j:
	b = 8459864
	goto a
n:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b = u + 16
	goto a
f:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	h = g + 8
	i = r
	goto g
}
func Fn9571(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, e, h, c, i, j, k, l, n, o, p, q, r, s int32
	var t, u, d int32
	var v int64
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if g&33554431 != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	s = Fn10035(m, l0, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
b:
	m.G0 = b + 16
	return d
c:
	Fn11805(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = -1
	goto b
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if e&65280 != 0 {
		goto e
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = Fn10035(m, b, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	n = Fn10072(m, l1, b, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	Fn11805(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	v = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	d = 0
	goto b
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	goto f
a:
	return 0
}
func Fn9668(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, d, g, e, h, i, f, b, k, c, l int32
	var n int64
	j = *(*int32)(unsafe.Add(a, _consts[99]))
	d = *(*int32)(unsafe.Add(a, _consts[114]))
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 24 <= uint32(g-e) {
		goto a
	}
	h = 40
	i = g - d
	if uint32(i) <= uint32(h) {
		goto b
	}
	f = i
c:
	b = Fn9490(m, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[114])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + f
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 40
	c = b + 16
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = 64
	n = *(*int64)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	return c
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 24
	c = e
	goto e
b:
	f = h
	goto c
d:
	return 0
}
func Fn9716(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, e, f, g, h, q, c, r, s, i, t, u, j, k, l int32
	var n, v, w, d, o int32
	p = m.G0
	b = p - 16
	m.G0 = b
	e = 127
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(f) {
		goto c
	}
	if f == 0 {
		d = e
		goto a
	}
	c = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 4 {
		goto d
	}
	i = 1
	t = Fn9553(m, c, b+12, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t != 0 {
		goto e
	}
	j = 9
	k = c
	l = i
f:
	n = 0
	Fn9530(m, j, l, n, n, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
g:
	m.G0 = b + 16
	return
a:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = d
	goto g
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = w
	goto a
c:
	g = 1
	h = 0
	Fn9529(m, h, g)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		j = g
		k = 0
		l = h
		goto f
	}
b:
	return
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	d = s
	goto a
}
func Fn9770(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, n, f, o, g, h, p, i, j, k, l, q, c, d, r, s int32
	var t, u, v, e, w, x int32
	b = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != b {
		goto c
	}
	h = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p == 8 {
		goto d
	}
	i = 18
	j = h
	k = 9
	l = 1
e:
	Fn9530(m, k, l, 0, i, j)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	d = Fn11545(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != 0 {
		e = b
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if u != 23223184 {
		e = b
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	e = int32(uint32(v&32) >> 5)
b:
	w = Fn11351(m, d, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	return
c:
	f = 1
	Fn9529(m, f, f)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		g = 0
		i = g
		j = 0
		k = b
		l = g
		goto e
	}
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
	return
}
func Fn9774(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, z, k, A, B, C, D, e, l, n, E, F, f, g, G, o int32
	var h, p, b, c, H, q, I, J, r, i, s, j, d, t, K, L int32
	var N, u, v, O, P, Q, R, w, x int32
	_ = E
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch y - 6 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	Fn9535(m, 1, 34, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return
c:
	l = e + 88
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto i
	}
	f = n
j:
	g = *(*int32)(unsafe.Add(a, uint32(l)+16))
	G = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = *(*int32)(unsafe.Add(a, uint32(g+(G|f)<<2)))
	if o == -1 {
		goto k
	}
	h = o + g
	p = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if p == l2 {
		j = h
		goto d
	}
	b = h
	c = p
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if H != f {
		goto b
	}
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if q != I {
		goto b
	}
	J = Fn28009(m, c+16, l2+16, q)
	a = m.M
	if J == 0 {
		j = b
		goto d
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r == -1 {
		goto m
	}
	i = r + g
	s = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if s != l2 {
		b = i
		c = s
		goto l
	}
	j = i
d:
	d = j
e:
	if d == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if K&4 != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	return
h:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	e = D
	goto c
g:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = Fn10044(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if k != 0 {
		e = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	return
a:
	return
f:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if N == 8 {
		goto p
	}
	x = 2
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	return
i:
	E = Fn11774(m, l2)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = F
	goto j
k:
	d = 0
	goto e
m:
	d = 0
	goto e
n:
	L = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if L != e {
		goto f
	}
	goto o
p:
	u = 2
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(v)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+40))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, l2, u, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto r
	}
	w = u
s:
	x = w
	goto q
r:
	w = 3
	goto s
}
func Fn9786(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, y, z, g, A, B, C, o, p, h, q, i, j, D int32
	var r, E, c, s, k, t, d, l, F, u, e, G, H, I, J, v int32
	var n, K, f, L, N, O int32
	w = m.G0
	b = w - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1024
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	y = Fn9565(m, x, 8702588, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.I32_popcnt(g) != 1 {
		goto h
	}
	switch base.I32_ctz(g) - 8 {
	case 0:
		goto i
	case 1, 2, 6:
		o = g
		goto f
	default:
	}
h:
	Fn9538(m, 2, 9123894, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
f:
	p = *(*int32)(unsafe.Add(a, _consts[93]))
	if p != 0 {
		c = p
		goto c
	}
	h = 0
	q = *(*int32)(unsafe.Add(a, _consts[92]))
	if q == h {
		c = h
		goto c
	}
	i = q
j:
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if j != 0 {
		goto k
	}
l:
	r = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if r != 0 {
		i = r
		goto j
	}
	c = h
c:
	s = *(*int32)(unsafe.Add(a, _consts[94]))
	if s != -1 {
		f = s
		goto d
	}
	k = 0
	t = *(*int32)(unsafe.Add(a, _consts[92]))
	if t == k {
		f = k
		goto d
	}
	d = t
m:
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l != 0 {
		goto n
	}
o:
	u = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if u != 0 {
		d = u
		goto m
	}
	f = k
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn11867(m, o, c, f, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
i:
	Fn11872(m, 8192, 8942032, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[44]))
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = C
	goto f
p:
	E = *(*int32)(unsafe.Add(a, uint32(j)+104))
	c = E
	goto c
k:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if D != 1 {
		goto p
	}
	goto l
q:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, _consts[44]))
	if H == 0 {
		goto e
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if I != 149 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if J != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[100]))
	if v != 0 {
		n = v
		goto g
	}
e:
	n = e
g:
	K = *(*int32)(unsafe.Add(a, uint32(n)+20))
	f = K
	goto d
n:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if F != 1 {
		goto q
	}
	goto o
r:
	G = *(*int32)(unsafe.Add(a, uint32(l)+68))
	n = G
	goto g
}
func Fn9845(m *base.Module, l0 int32) int32 {
	var a int32
	switch l0 - 22 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 12, 13, 16, 17, 38, 51, 107, 108, 109, 110, 111, 138, 144:
		a = 1
	default:
		a = 0
	}
	return a
}
func Fn10003(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, f, w, x, j, c, b, y, k, z, g, h, l, n, o, d int32
	var p, e, q, r, A, B, s, t, C, D, i, E, F, G, H, u int32
	var I, J, K int32
	v = m.G0
	f = v - 16
	m.G0 = f
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b = *(*int32)(unsafe.Add(a, _consts[115]))
	if c != b {
		goto e
	}
	s = j
	t = b
f:
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+124))
	i = Fn9659(m, t, s, D, 1, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[44]))
	if F != 0 {
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if G == 10 {
		goto g
	}
	u = i
h:
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	J = Fn10002(m, I, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
c:
	m.G0 = f + 16
	return
d:
	Fn9528(m)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto c
	}
b:
	return
e:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if y&1 != 0 {
		goto i
	}
	o = c
j:
	d = *(*int32)(unsafe.Add(a, uint32(o)+8))
	p = base.B2i32(d == b)
	if d == b {
		e = p
		goto a
	}
	if d != 0 {
		o = d
		goto j
	}
	e = p
a:
	q = e
k:
	if q&1 != 0 {
		goto l
	}
	r = 25640016
m:
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = B
	t = A
	goto f
i:
	k = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if k == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+288))
	g = z
	h = k - 1
o:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	n = base.B2i32(l == b)
	if l == b {
		e = n
		goto a
	}
	if h != 0 {
		g = g + 4
		h = h - 1
		goto o
	}
	e = n
	goto a
n:
	q = 0
	goto k
l:
	r = 25639892
	goto m
g:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	u = H + 8
	goto h
}
func Fn10076(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, f, c, x, y, k, z, l, n, A, o, B, b, C, p int32
	var D, g, h, q, r, s, d, t, e, u, v, w int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		goto e
	}
f:
	w = 1
g:
	return w
e:
	j = l0 + 4
	f = j
h:
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x&32 != 0 {
		goto i
	}
	o = Fn10051(m, c, 388)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if o != 0 {
		b = o
		goto a
	}
	return 0
a:
	if l1 == b {
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if C&1 != 0 {
		goto j
	}
	s = l1
k:
	d = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = base.B2i32(d == b)
	if d == b {
		e = t
		goto b
	}
	if d != 0 {
		s = d
		goto k
	}
	e = t
b:
	u = e
l:
	if u != 0 {
		goto d
	}
	return 0
i:
	y = *(*int32)(unsafe.Add(a, _consts[116]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(int32(uint32(k-1)>>2)) < uint32(y) {
		goto m
	}
n:
	n = Fn10043(m, c, 0, 128)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if n == 0 {
		w = 0
		goto g
	}
	b = n
	goto a
m:
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(z+k)))
	if l != 0 {
		b = l
		goto a
	}
	goto n
c:
	return 0
d:
	v = f + 8
	if uint32(v) < uint32(j+i<<3) {
		f = v
		goto h
	}
	goto f
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if p == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	g = D
	h = p - 1
p:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	r = base.B2i32(q == b)
	if q == b {
		e = r
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h - 1
		goto p
	}
	e = r
	goto b
o:
	u = 0
	goto l
}
func Fn10419(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, f, g, p, b, h, i, d, j, q, r, k, l, n, s int32
	var e, t, u int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if f == 12 {
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
		b = g
		h = p
	} else {
		b = c
		h = f
	}
	if h&255 == 4 {
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		d = i + 1
		if d < i {
			j = 5
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
			*(*int64)(unsafe.Add(a, uint32(b))) = 4746794007248502784
			k = 0
			l = 1105199104
			n = j
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			q = *(*int32)(unsafe.Add(a, uint32(b)+4))
			r = *(*int32)(unsafe.Add(a, uint32(b)+8))
			k = d
			l = q
			n = r
		}
		s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		e = l0 + s
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
		*(*int32)(unsafe.Add(a, uint32(e))) = k
		return l1 + 28
	}
	t = Fn10418(m, l0, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		return 0
	}
	return t
}
func Fn10425(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, f, g, p, b, h, i, d, j, q, r, k, l, n, s int32
	var e, t, u int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if f == 12 {
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
		b = g
		h = p
	} else {
		b = c
		h = f
	}
	if h&255 == 4 {
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		d = i - 1
		if i <= d {
			j = 5
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
			*(*int64)(unsafe.Add(a, uint32(b))) = -4476578029604175872
			k = 2097152
			l = -1042284544
			n = j
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			q = *(*int32)(unsafe.Add(a, uint32(b)+4))
			r = *(*int32)(unsafe.Add(a, uint32(b)+8))
			k = d
			l = q
			n = r
		}
		s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		e = l0 + s
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
		*(*int32)(unsafe.Add(a, uint32(e))) = k
		return l1 + 28
	}
	t = Fn10424(m, l0, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		return 0
	}
	return t
}
func Fn10521(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, c, j, d, k, l, b, n, e, o, p, q, r, s, t int32
	var u, f, v, g, w, x, y int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = Fn11264(m, int32(uint32(i)>>2))
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = l0 + h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if k&2 != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if n != 0 {
		goto e
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l0+p)))
	r = Fn11308(m, q, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	Fn10094(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if u == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	g = v - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	return y + 28
a:
	return 0
c:
	Fn11272(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	goto f
}
func Fn10752(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, e, o, p, c, q, f, r, g, s, h, t, u, v int32
	var d, w, i, x, j, k, y, z, A int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if n != 8 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if s != 0 {
		goto d
	}
e:
	Fn10011(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	j = x - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto a
	}
	k = d
f:
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11804(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
a:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	return A
c:
	e = 0
	Fn11878(m, e, 8508872, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if q == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	g = r - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g == 0 {
		k = c
		goto f
	}
	goto a
b:
	return 0
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = t + 1
	goto e
}
func Fn10810(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, l, b, g, h, c, i, n, j, o, p, q, r, d, e, s int32
	var k, t int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = f + l
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = g - 1
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(i) <= uint32(h) {
		goto b
	}
	j = h
c:
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+j*20)+11)))
	if p&2 == 0 {
		goto a
	}
	q = Fn10809(m, l0, l1, g, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	return q
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if k&65280 != 0 {
		goto e
	}
f:
	return l1 + 28
b:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if n&64 == 0 {
		goto a
	}
	j = i
	goto c
d:
	return 0
e:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	goto f
}
func Fn10932(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, i, j, k, b, l, e, n, f, o, p, q, r, c, s, g int32
	var t, h, u, v, w, x, y int32
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn11878(m, d, 8587442, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if j&6 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if l == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	f = n - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if s == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	h = t - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11804(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if w&6 != 0 {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	return y
a:
	return 0
d:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = 0
	goto e
}
func Fn10955(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, h, b, i, j, e, k, l, f, n, o, p, q int32
	var r, s int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if h == 10 {
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = s
a:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[92])) = p
	Fn11228(m, c, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	return 1
b:
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int64)(unsafe.Add(a, uint32(b)+8))
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = r
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	e = j - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e == 0 {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if l == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = n + 1
	goto a
d:
	Fn9486(m, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto a
	}
c:
	return 0
}
func Fn11015(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, p, c, q, i, r, d, e, s, j, t, u, v int32
	var f, k, w, g, h int32
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if l == 8 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = 0
	Fn11878(m, j, 8513963, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+u)+8)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	return v
a:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	return l1 + 28
b:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w + 1
	g = k
	h = 262
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	c = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if q&64 == 0 {
		f = c
		k = b
		goto b
	}
	g = b
	h = 6
	goto a
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + r
	e = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if s&64 == 0 {
		f = e
		k = d
		goto b
	}
	g = d
	h = 6
	goto a
e:
	return 0
}
func Fn11017(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, e, o, p, q, r, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, f, F, G, g, b, H, h, c, I, J, K, i, j int32
	var L, d, N, k, O, l, P, Q, R int32
	var S int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch o - 1 {
	case 0:
		goto d
	case 1, 2:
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
	case 8:
		goto k
	default:
		g = 0
	}
l:
	b = g
a:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + H
	if b != 0 {
		goto m
	}
	c = Fn9465(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(J)
	S = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = S
	K = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	i = c
	j = 262
n:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if N == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	l = O - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11804(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
c:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	return R + 28
k:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = Fn11519(m, D)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	if E != 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+192))
	g = G
	goto l
j:
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	b = C
	goto a
i:
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+184))
	b = A
	goto a
h:
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+120))
	b = y
	goto a
g:
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+180))
	b = w
	goto a
f:
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+176))
	b = u
	goto a
e:
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+172))
	b = s
	goto a
d:
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+168))
	b = q
	goto a
o:
	F = *(*int32)(unsafe.Add(a, uint32(f)+188))
	b = F
	goto a
m:
	i = b
	j = 6
	goto n
b:
	return 0
}
func Fn11237(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, b, n, o, p, q, r, s, d, e, c, f, g, h, i int32
	var t, u, v, w, j int32
	_ = u
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if p != 0 {
		goto a
	}
	Fn11235(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	s = r | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(s)
a:
	d = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if d == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if e == 0 {
		goto e
	}
	i = e
f:
	t = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if t != 0 {
		goto c
	}
	u = Fn11234(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if w != 0 {
		goto g
	}
	j = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	return
d:
	Fn9528(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
b:
	return
e:
	c = d
i:
	f = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if f != 0 {
		c = f
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if g != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	i = c
	goto f
j:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = h
	goto k
g:
	j = 3
	goto h
}
func Fn11260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, d, e, g, c int32
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 23161624
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -8589934584
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if l3 != 0 {
		goto b
	}
	d = 7
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	if uint32(l1) < 9 {
		c = 8
		goto a
	}
	if 33554433 <= uint32(l1) {
		goto d
	}
	c = int32(2) << (uint(base.I32_clz(l1-1)^31) % 32)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	m.G0 = b + 16
	return
b:
	d = 151
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	e = 0
	Fn9438(m, e, 9229820, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = e
		goto a
	}
	return
}
func Fn11288(m *base.Module, l0 int32) {
	a := m.M
	var A, c, d, q, B, C, D, E, r, s, t, b, e, u, v, F int32
	var f, g, w, G, H, I, h, J, i, j, K, x, k, L, N, l int32
	var O, y, n, o, P, z, p int32
	A = *(*int32)(unsafe.Add(a, _consts[119]))
	c = A + l0*12
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 4294967293 < uint32(d-1) {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if q == 255 {
		goto a
	}
	B = q - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(B)
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l0 != C {
		goto e
	}
f:
	N = *(*int32)(unsafe.Add(a, _consts[120]))
	if N-1 == l0 {
		goto g
	}
h:
	return
e:
	D = m.G0
	m.G0 = D - 32
	E = m.G0
	if E < 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, _consts[119]))
	s = r + l0*12
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if l0 != t {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = l0
	L = m.G0
	m.G0 = L + 32
	goto f
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b = t
l:
	e = b * 12
	u = r + e
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b
	F = *(*int32)(unsafe.Add(a, _consts[119]))
	f = F + e
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if 4294967293 < uint32(g-1) {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if w == 255 {
		goto b
	}
	G = w - 1
	*(*uint8)(unsafe.Add(a, uint32(g)+10)) = uint8(G)
b:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b != H {
		goto m
	}
n:
	I = *(*int32)(unsafe.Add(a, _consts[120]))
	if I-1 == b {
		goto o
	}
p:
	if v != l0 {
		b = v
		goto l
	}
	goto k
m:
	Fn11284(m, b)
	a = m.M
	goto n
o:
	h = 0
	if b == h {
		k = h
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[119]))
	i = b
	j = J + e - 12
q:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if K != 0 {
		goto r
	}
	x = i - 1
	if x != 0 {
		i = x
		j = j - 12
		goto q
	}
	k = h
c:
	*(*int32)(unsafe.Add(a, _consts[120])) = k
	goto p
r:
	k = i
	goto c
g:
	l = 0
	if l0 == l {
		p = l
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[119]))
	y = 12
	n = l0
	o = O + l0*y - y
s:
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if P != 0 {
		goto t
	}
	z = n - 1
	if z != 0 {
		n = z
		o = o - 12
		goto s
	}
	p = l
d:
	*(*int32)(unsafe.Add(a, _consts[120])) = p
	goto h
t:
	p = n
	goto d
}
func Fn11407(m *base.Module, l0 int32) {
	a := m.M
	var d, e, j, k, f, b, g, l, h, n, c, o, p, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if j&64 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	f = k - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto c
	}
	Fn28045(m, e)
	a = m.M
c:
	b = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if b == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g&64 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	h = l - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto a
	}
	if g&128 != 0 {
		goto d
	}
	Fn9443(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
a:
	c = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if c == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	i = p - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto b
	}
	Fn28045(m, c)
	a = m.M
b:
	Fn28045(m, d)
	a = m.M
	return
d:
	Fn28045(m, b)
	a = m.M
	goto a
e:
	return
}
func Fn11454(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, j, k, d, b, e, l, n, o, p, f, q, r, s, c int32
	var t, g, u, v, w int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if b == 0 {
		goto f
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if n != 0 {
		c = b
		goto c
	}
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+52)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	f = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if f == 0 {
		c = b
		goto c
	}
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[44]))
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+48))
	c = s
c:
	t = *(*int32)(unsafe.Add(a, uint32(c)+64))
	g = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if g != 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
a:
	w = m.G0
	m.G0 = w + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9528(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto a
	}
b:
	return
f:
	e = 0
	Fn11878(m, e, 8895155, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
g:
	m.T0[g].(func(*base.Module, int32, int32))(m, c, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn11597(m *base.Module, l0 int32) {
	a := m.M
	var i, j, d, k, l, c, e, n, b, f, o, g, p, q, r, s int32
	var t, h, u int32
	_ = i
	i = 25638833
	j = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	d = 2
	k = j | d
	*(*uint8)(unsafe.Add(a, _consts[121])) = uint8(k)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(d) <= uint32(l) {
		goto b
	}
c:
	return
b:
	c = 4
	e = 1
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(n+c)))
	if b&1 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f&256 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f | 256
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if g == 7275 {
		goto e
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
	m.T0[g].(func(*base.Module, int32))(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = t - 1
a:
	h = e + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) < uint32(u) {
		c = c + 4
		e = h
		goto d
	}
	goto c
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+192))
	if q == 0 {
		goto a
	}
	goto f
g:
	return
}
func Fn11598(m *base.Module, l0 int32) {
	a := m.M
	var b, c, h, e, k, i, d, f, l, g, n, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if uint32(c) < 2 {
		} else {
			h = b + 4
			if c&1 == 0 {
				e = *(*int32)(unsafe.Add(a, uint32(h)))
				if e&1 == 0 {
					k = *(*int32)(unsafe.Add(a, uint32(e)+4))
					*(*int32)(unsafe.Add(a, uint32(e)+4)) = k | 256
				} else {
				}
				i = b + 8
			} else {
				i = h
			}
			if c&1073741823 == 2 {
			} else {
				d = i
				for {
					f = *(*int32)(unsafe.Add(a, uint32(d)))
					if f&1 == 0 {
						l = *(*int32)(unsafe.Add(a, uint32(f)+4))
						*(*int32)(unsafe.Add(a, uint32(f)+4)) = l | 256
					} else {
					}
					g = *(*int32)(unsafe.Add(a, uint32(d+4)))
					if g&1 == 0 {
						n = *(*int32)(unsafe.Add(a, uint32(g)+4))
						*(*int32)(unsafe.Add(a, uint32(g)+4)) = n | 256
					} else {
					}
					j = d + 8
					if j != b+c<<2 {
						d = j
						continue
					}
					break
					break
				}
			}
		}
	}
	return
}
func Fn11750(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, g, h, d, e, i, j, k, l, b, f, n, o, p int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l1) <= uint32(b^-1) {
		goto c
	}
	Fn11874(m, 1, 8424334, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	if uint32(l1) <= 255 {
		goto d
	}
	d = l1 | 4095
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	e = l1&-4096 + 4096
	if uint32(d) <= 2097150 {
		goto e
	}
	k = Fn9490(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 255
	g = Fn9477(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		return
	}
a:
	return
e:
	i = Fn9482(m, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	return
c:
	f = l1 + b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f | 4095
	n = Fn9492(m, c, f&-4096+4096, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	return
}
func Fn11831(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, y, g, i, j, z, k, l, A, n, B, c, C int32
	var d, o, D, E, F, p, G, q, H, r, s, e, I, J, t, h int32
	var f, K, u int32
	v = m.G0
	b = v - 16
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	x = Fn9565(m, w, 8389974, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != -1 {
		goto g
	}
h:
	m.G0 = b + 16
	return
b:
	return
g:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if i == 10 {
		goto i
	}
	k = g
	l = i
j:
	if l&255 != 8 {
		goto k
	}
	n = 3
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = B - 48
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	d = int32(uint32(C) >> (uint(n) % 32))
	o = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D&4 != 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q+(H|d)<<2)))
	if r == -1 {
		h = o
		goto a
	}
	s = r
m:
	e = s + q
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if I != d {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if J != 0 {
		goto c
	}
	f = e
d:
	if f == 0 {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if K != 1 {
		u = n
		goto n
	}
e:
	u = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	goto h
i:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	l = z
	goto j
k:
	Fn11880(m, 8491535, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto e
a:
	f = h
	goto d
l:
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(d) < uint32(E) {
		goto o
	}
p:
	f = 0
	goto d
o:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = F + d<<4
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if G != 0 {
		h = p
		goto a
	}
	goto p
f:
	h = o
	goto a
c:
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t != -1 {
		s = t
		goto m
	}
	goto f
	goto f
}
func Fn11886(m *base.Module) int32 {
	a := m.M
	var e, f, b, n, g, c, o, h, p, d, i, j, k, l, q int32
	e = *(*int32)(unsafe.Add(a, _consts[122]))
	f = *(*int32)(unsafe.Add(a, _consts[123]))
	b = *(*int32)(unsafe.Add(a, _consts[116]))
	n = *(*int32)(unsafe.Add(a, _consts[124]))
	if uint32(n) <= uint32(b) {
		goto a
	}
	d = b
	i = f
	j = e
b:
	k = 2
	l = i + j<<(uint(k)%32) + d<<(uint(k)%32)
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = d + 1
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	return l - q
a:
	g = b&-4096 + 4096
	*(*int32)(unsafe.Add(a, _consts[124])) = g
	c = Fn9497(m, f, (g+e)<<2)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, _consts[123])) = c
		h = *(*int32)(unsafe.Add(a, _consts[122]))
		*(*int32)(unsafe.Add(a, _consts[0])) = c + h<<2 - 1
		p = *(*int32)(unsafe.Add(a, _consts[116]))
		d = p
		i = c
		j = h
		goto b
	}
	return 0
}
func Fn11917(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, F, b, i, c, G, r, s, H, I, j, d, t, f, g, u int32
	var v, w, e, h, x, y, z, J, A, K, k, l, B, L, C, D int32
	var N, n, O, P, o, p int32
	var E int64
	q = 0
	F = m.G0
	b = F - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[125]))
	if i == q {
		p = q
		goto a
	}
	c = l1
f:
	G = *(*int32)(unsafe.Add(a, uint32(i)+4))
	r = 0
	s = Fn12025(m, G, l0+l1-c, c, r)
	a = m.M
	if s < r {
		goto g
	}
	o = c - s
h:
	if 0 < o {
		c = o
		goto f
	}
	p = l1
a:
	m.G0 = b + 16
	return p
g:
	H = *(*int32)(unsafe.Add(a, _consts[37]))
	if H != 6 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	j = b + 8
	d = 1
	t = 10000
	f = j
	g = 1
i:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 <= u {
		goto j
	}
	if uint32(g) < uint32(d) {
		goto c
	}
k:
	N = Fn12033(m, j, d, t)
	a = m.M
	n = N
d:
	if n <= 0 {
		goto b
	}
	O = int32(*(*int16)(unsafe.Add(a, uint32(b)+14)))
	if 0 < O {
		o = c
		goto h
	}
b:
	Fn8950(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto l
	}
	p = l1 - c
	goto a
c:
	f = f + 8
	g = g + 1
	goto i
e:
	if v == w {
		goto k
	}
	e = Fn28044(m, 8)
	a = m.M
	if e != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = 48
	n = -1
	goto d
j:
	v = Fn12040(m, u)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(d) <= uint32(g) {
		goto e
	}
	if v != w {
		goto e
	}
	goto c
m:
	h = 0
	x = d
n:
	y = h + e
	E = *(*int64)(unsafe.Add(a, uint32(j+h)))
	*(*int64)(unsafe.Add(a, uint32(y))) = E
	z = base.I32_wrap_i64(E)
	if 0 <= z {
		goto o
	}
p:
	A = x - 1
	if A != 0 {
		h = h + 8
		x = A
		goto n
	}
	K = Fn12033(m, e, d, t)
	a = m.M
	k = e + 6
	l = b + 14
	B = 1
q:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(L)
	C = 8
	D = B - 1
	if D != 0 {
		k = k + C
		l = l + C
		B = D
		goto q
	}
	Fn28045(m, e)
	a = m.M
	n = K
	goto d
o:
	J = Fn12040(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = J
	goto p
l:
	return 0
}
func Fn11981(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, s, F, G, H, e, t, b, I, J, K, f, g, h, u int32
	var v, w, i, x, j, L, y, k, d, z, l, N, n, A, o, p int32
	var O, B, P, C, c, D, E int32
	q = *(*int32)(unsafe.Add(a, _consts[125]))
	if q == 0 {
		goto b
	}
	if 3 <= l1 {
		goto f
	}
	e = l1
g:
	t = *(*int32)(unsafe.Add(a, uint32(q+8268+e&127<<2)))
	if t == 0 {
		goto b
	}
	b = t
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I != e {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if J != l1 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = 0
	if l1 == f {
		j = f
		goto d
	}
	g = K
	h = l0
	u = l1
i:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if v == w {
		goto j
	}
	j = v - w
d:
	if j != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = L
k:
	if k != 0 {
		goto l
	}
	d = 0
	Fn27800(m)
	a = m.M
	z = Fn28014(m, l0, 61)
	a = m.M
	if l0 == z {
		goto m
	}
	l = z - l0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l))))
	if N != 0 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[102]))
	if n == 0 {
		c = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if A == 0 {
		c = d
		goto a
	}
	o = A
	p = n + 4
n:
	O = Fn28025(m, l0, o, l)
	a = m.M
	if O == 0 {
		goto o
	}
e:
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if C != 0 {
		o = C
		p = p + 4
		goto n
	}
	c = d
a:
	D = c
p:
	E = D
q:
	return E
b:
	k = 0
	goto k
f:
	r = l0 + l1
	s = 2
	F = int32(*(*int8)(unsafe.Add(a, uint32(r-s))))
	G = int32(*(*int8)(unsafe.Add(a, uint32(r-1))))
	H = int32(*(*int8)(unsafe.Add(a, uint32(l0)+3)))
	e = F<<4 + l1 + (G+H)<<(uint(s)%32)
	goto g
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if y != 0 {
		b = y
		goto h
	}
	goto b
j:
	i = 1
	x = u - i
	if x != 0 {
		g = g + i
		h = h + i
		u = x
		goto i
	}
	j = f
	goto d
l:
	E = k
	goto q
m:
	D = 0
	goto p
r:
	c = B + 1
	goto a
o:
	B = o + l
	P = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if P == 61 {
		goto r
	}
	goto e
	goto e
}
func Fn12022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, d, l, g, h, i, n, f, b, o, p, q, j, e, r, s int32
	var c int32
	k = m.G0
	d = k - 16
	m.G0 = d
	if l0 < 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, _consts[126]))
	if l <= l0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, _consts[127]))
	if g == 0 {
		goto f
	}
	h = g + l0*20
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 <= i {
		f = i
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if n != 1 {
		f = l0
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = 8
	f = -1
c:
	b = f
b:
	if b < 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, _consts[128]))
	if b < o {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, _consts[37])) = 57
	c = -1
a:
	m.G0 = d + 16
	return c
d:
	b = l0
	goto b
e:
	b = l0
	goto b
f:
	b = l0
	goto b
g:
	c = -1
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	j = m.Gophper.Sock_getopt(m, b, int32(1), d+12)
	a = m.M
	if j != 0 {
		goto k
	}
	e = 0
	if l1 == e {
		c = e
		goto a
	}
	if l2 == 0 {
		c = e
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(r) < 4 {
		c = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = 4
	c = e
	goto a
h:
	p = *(*int32)(unsafe.Add(a, _consts[129]))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+b*12))))
	if q != 0 {
		goto j
	}
	goto i
k:
	*(*int32)(unsafe.Add(a, _consts[37])) = j
	c = -1
	goto a
}
func Fn12041(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, l, f, g, h, n, c, i, j, k, o, d int32
	_ = l
	b = 0
	e = *(*int32)(unsafe.Add(a, _consts[126]))
	l = base.B2i32(l0 < b)
	if l0 < b {
		goto c
	}
	if e <= l0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[127]))
	if f == 0 {
		goto d
	}
	g = f + l0*20
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 <= h {
		c = h
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if n != 1 {
		c = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = 8
	return 0
a:
	return d
b:
	if e <= c {
		d = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[127]))
	if i == 0 {
		d = b
		goto a
	}
	j = i + c*20
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k == 0 {
		d = b
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	d = k
	goto a
c:
	if l0 < b {
		d = b
		goto a
	}
	c = l0
	goto b
d:
	c = l0
	goto b
}
func Fn12152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, f, k, g, l, n, o, p, e, d, q, r, h, s, t int32
	var u, v, i, c int32
	var w int64
	j = m.G0
	b = j - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if k&2 == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	w = *(*int64)(unsafe.Add(a, uint32(f)))
	Fn12123(m, b+24, w)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = Fn12125(m, b+24, l1, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		goto d
	}
	t = Fn12153(m, l0, -4, b+24, b+8)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t != 0 {
		goto e
	}
	i = -1
f:
	c = i
a:
	m.G0 = b + 32
	return c
c:
	g = 0
	Fn8929(m, g, 8, 8837410, g)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		c = -1
		goto a
	}
b:
	return 0
d:
	e = -1
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d == 0 {
		c = e
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if q&64 != 0 {
		c = e
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		c = e
		goto a
	}
	Fn9443(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = e
	goto a
e:
	i = v
	goto f
}
func Fn12223(m *base.Module, l0 int32, l1 int32) int32 {
	j := m.M
	var k, d, e, b, l, n, c, f, o, p, a, g, h, i, q int32
	k = *(*int32)(unsafe.Add(j, uint32(l0)+24))
	d = base.I32_rotl(k, int32(15))
	e = k ^ 15104
	b = 0
	for {
		l = l1 + b
		n = int32(*(*uint8)(unsafe.Add(j, uint32(l))))
		if n == 0 {
			a = d
			g = e
			break
		}
		c = (e + n) * 9
		f = base.I32_rotl(c+d, int32(7)) * 5
		if b == -2 {
			a = f
			g = c
			break
		}
		o = int32(*(*uint8)(unsafe.Add(j, uint32(l+1))))
		if o == 0 {
			a = f
			g = c
			break
		}
		p = (c + o) * 9
		d = base.I32_rotl(p+f, int32(7)) * 5
		e = p
		b = b + 2
		continue
		break
	}
	h = a ^ g + base.I32_rotl(a, int32(14))
	i = h ^ a + base.I32_rotl(h, int32(26))
	q = i ^ h + base.I32_rotl(i, int32(5))
	return q ^ i + base.I32_rotl(q, int32(24)) | -2147483648
}
func Fn12486(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, d, h, i, j, k, l, e, n int32
	var c int64
	f = *(*int32)(unsafe.Add(a, _consts[130]))
	b = m.T0[f].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	e = 0
e:
	return e
f:
	Fn12477(m, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23249744
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
	if l1 != 0 {
		goto g
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[131]))
	if i == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[132]))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[132]))
	m.T0[k].(func(*base.Module, int32))(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	e = b
	goto e
g:
	d = Fn12689(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	if d == 0 {
		goto f
	}
	goto b
	goto b
}
func Fn12503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, b, k, e, f, l, n, o, g, h, p, q, i int32
	var c int64
	d = 0
	j = *(*int32)(unsafe.Add(a, _consts[130]))
	b = m.T0[j].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	i = d
d:
	return i
a:
	return 0
c:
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	if l1 == e {
		goto b
	}
	f = Fn12688(m, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	if f != 0 {
		goto b
	}
	g = d
	h = 25498400
e:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	m.T0[p].(func(*base.Module, int32))(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = g
	goto d
b:
	n = *(*int32)(unsafe.Add(a, _consts[131]))
	if n == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, _consts[132]))
	if o == 0 {
		goto g
	}
	g = b
	h = 25697604
	goto e
f:
	return b
g:
	return b
}
func Fn12504(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, d, h, i, j, k, l, e, n int32
	var c int64
	f = *(*int32)(unsafe.Add(a, _consts[130]))
	b = m.T0[f].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	e = 0
e:
	return e
f:
	Fn12477(m, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23249759
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8
	if l1 != 0 {
		goto g
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[131]))
	if i == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[132]))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[132]))
	m.T0[k].(func(*base.Module, int32))(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	e = b
	goto e
g:
	d = Fn12689(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	if d == 0 {
		goto f
	}
	goto b
	goto b
}
func Fn12682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, n, c, f, o, p, g, d, q, h, r, s, i, t, u, j int32
	var k, l, v, w, x, b int32
	e = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	if l1 < e {
		b = e
		goto a
	}
	f = -1
	if l0 == 0 {
		b = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		b = f
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = Fn12212(m, v, l2, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		b = l1
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 2
	b = -1
a:
	m.G0 = c + 16
	return b
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == 0 {
		goto e
	}
	h = g
f:
	r = Fn12212(m, h, l2, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		goto c
	}
	i = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	t = Fn12249(m, l0, c+12, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t != 0 {
		b = i
		goto a
	}
	j = 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(j) <= uint32(k) {
		goto g
	}
	l = k
h:
	b = l
	goto a
e:
	d = Fn12199(m, 50)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	if d == 0 {
		goto c
	}
	h = d
	goto f
b:
	return 0
g:
	l = j
	goto h
}
func Fn12698(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, d, f, g, h, l, a, i, c, j, n, k int32
	e = 0
	if l0 == e {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	d = Fn28022(m, l1)
	b = m.M
	if d <= 0 {
		goto c
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if f == 0 {
		goto a
	}
	g = 0
	if g < d {
		goto d
	}
	h = g
e:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	a = l0
	i = f
f:
	if i&255 != l {
		goto b
	}
	if a == l1 {
		goto g
	}
	c = 0
h:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(a+c))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1+c))))
	if j != n {
		goto b
	}
	if c == h-1 {
		goto i
	}
	if j != 0 {
		c = c + 1
		goto h
	}
	return a
a:
	return e
c:
	return l0
d:
	h = d
	goto e
b:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if k != 0 {
		a = a + 1
		i = k
		goto f
	}
	goto a
g:
	return a
i:
	return a
}
func Fn12774(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, e, b, j, k, g, l, n, o, h, p, q, r, f, s int32
	var t, u, v, w, d int32
	_ = v
	i = m.G0
	c = i - 16
	m.G0 = c
	e = -1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j != 0 {
		d = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if k != 0 {
		d = e
		goto b
	}
	g = Fn12246(m, l1, 1, c+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = Fn12250(m, b, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = c + 16
	return d
a:
	return 0
c:
	Fn12770(m, b, g, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = e
	goto b
d:
	h = Fn12199(m, 4000)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if h != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
		u = *(*int32)(unsafe.Add(a, uint32(b)+16))
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn12251(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2
	f = 0
	Fn12269(m, f, f, f, 7, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = e
	goto b
}
func Fn12821(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, n, d, g, o, p, h, q, e, r, i, j, k, s, l, t int32
	var f, u, b int32
	c = 0
	n = m.G0
	d = n - 16
	m.G0 = d
	if l0 == c {
		b = c
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if g == 0 {
		b = c
		goto b
	}
	o = Fn12520(m, g, l1, d+12)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o < 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i == 0 {
		b = c
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j == 0 {
		b = c
		goto b
	}
	k = Fn12689(m, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if k != 0 {
		b = k
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l != 0 {
		goto e
	}
	f = 0
	Fn12269(m, f, f, f, 1, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	b = 0
b:
	m.G0 = d + 16
	return b
a:
	return 0
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h != 0 {
		goto f
	}
	e = 0
	Fn12269(m, e, e, e, 1, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
f:
	Fn12391(m, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
e:
	Fn12391(m, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12895(m *base.Module, l0 int32) {
	a := m.M
	var d, k, l, e, n, b, f, o, g, p, c, h, q, r, s, i int32
	var t, u, j, v, w, x, y, z, A int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != 0 {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto d
	}
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b != 0 {
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(a, _consts[133]))
	m.T0[z].(func(*base.Module, int32))(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
b:
	k = *(*int32)(unsafe.Add(a, _consts[133]))
	m.T0[k].(func(*base.Module, int32))(m, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
a:
	return
d:
	Fn12484(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto e
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if g != 0 {
		goto j
	}
k:
	x = *(*int32)(unsafe.Add(a, _consts[133]))
	m.T0[x].(func(*base.Module, int32))(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto g
h:
	Fn12484(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto i
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if 0 < p {
		goto l
	}
	j = g
m:
	v = *(*int32)(unsafe.Add(a, _consts[133]))
	m.T0[v].(func(*base.Module, int32))(m, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto k
l:
	c = 0
	h = 0
n:
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	r = *(*int32)(unsafe.Add(a, uint32(q+c)))
	Fn12896(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = h + 1
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if i < t {
		c = c + 4
		h = i
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	j = u
	goto m
}
func Fn12905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var J, K, u, j, k, v, L, w, g, l, n, x, N, y, d, z int32
	var o, p, A, O, B, h, q, r, C, P, D, e, b, Q, c, R int32
	var s, t, E, S, F, f, G, H, T, U, I, V, W, i, X int32
	J = m.G0
	m.G0 = J - 32
	K = m.G0
	if K < 0 {
		goto j
	}
	u = 8758555
	if l1 == u {
		goto k
	}
	if l1 == 0 {
		goto l
	}
	j = l1
	k = u
m:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if v != L {
		goto n
	}
	w = 1
	if v != 0 {
		j = j + w
		k = k + w
		goto m
	}
	g = 1
e:
	if g != 0 {
		goto o
	}
	z = 8687332
	if l1 == z {
		goto p
	}
	if l1 == 0 {
		goto q
	}
	o = l1
	p = z
r:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if A != O {
		goto s
	}
	B = 1
	if A != 0 {
		o = o + B
		p = p + B
		goto r
	}
	h = 1
f:
	if h == 0 {
		goto t
	}
	if l2 == l5 {
		goto u
	}
	if l2 == 0 {
		goto v
	}
	if l5 == 0 {
		goto w
	}
	q = l2
	r = l5
x:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if C != P {
		goto y
	}
	D = 1
	if C != 0 {
		q = q + D
		r = r + D
		goto x
	}
	e = 1
a:
	if e != 0 {
		goto z
	}
	b = Fn12906(m, 0, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	c = Fn12906(m, 0, l5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if b == 0 {
		goto h
	}
	if c == 0 {
		goto h
	}
	if b == c {
		goto A
	}
	if b == 0 {
		goto B
	}
	if c == 0 {
		goto C
	}
	s = b
	t = c
D:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if E != S {
		goto E
	}
	F = 1
	if E != 0 {
		s = s + F
		t = t + F
		goto D
	}
	f = 1
c:
	H = base.B2i32(f != 0)
F:
	T = *(*int32)(unsafe.Add(a, _consts[133]))
	m.T0[T].(func(*base.Module, int32))(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	I = H
G:
	if c != 0 {
		goto H
	}
i:
	i = I
g:
	X = m.G0
	m.G0 = X + 32
	return i
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	g = 1
	goto e
l:
	g = 0
	goto e
n:
	g = 0
	goto e
o:
	if l2 == l5 {
		goto I
	}
	if l2 == 0 {
		goto J
	}
	if l5 == 0 {
		goto K
	}
	l = l2
	n = l5
L:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if x != N {
		goto M
	}
	y = 1
	if x != 0 {
		l = l + y
		n = n + y
		goto L
	}
	d = 1
d:
	i = d
	goto g
I:
	d = 1
	goto d
J:
	d = 0
	goto d
K:
	d = 0
	goto d
M:
	d = 0
	goto d
p:
	h = 1
	goto f
q:
	h = 0
	goto f
s:
	h = 0
	goto f
t:
	i = -1
	goto g
u:
	e = 1
	goto a
v:
	e = 0
	goto a
w:
	e = 0
	goto a
y:
	e = 0
	goto a
z:
	i = 1
	goto g
b:
	return 0
h:
	G = -1
	if b == 0 {
		I = G
		goto G
	}
	H = G
	goto F
A:
	f = 1
	goto c
B:
	f = 0
	goto c
C:
	f = 0
	goto c
E:
	f = 0
	goto c
H:
	V = *(*int32)(unsafe.Add(a, _consts[133]))
	m.T0[V].(func(*base.Module, int32))(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto i
	goto i
}
func Fn12987(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, i, j, d, k, e, l, n, o, f, p, q, r int32
	if l0 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[130]))
	b = m.T0[g].(func(*base.Module, int32) int32)(m, 140)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	base.MemoryFill(m, b+4, int32(0), int32(136))
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	j = *(*int32)(unsafe.Add(a, _consts[130]))
	d = m.T0[j].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	f = Fn12218(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	q = Fn12225(m, f, l0, -1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	return b
b:
	return 0
a:
	return 0
c:
	c = 0
	Fn12269(m, c, c, c, 16, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
d:
	e = 0
	Fn12269(m, e, e, e, 16, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	n = *(*int32)(unsafe.Add(a, _consts[133]))
	m.T0[n].(func(*base.Module, int32))(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
}
func Fn13038(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var o, c, p, d, q, e, f, a, g, h, r, i, s, t, u, j int32
	var v, k, w, l, x, y, z, n int32
	o = m.G0
	c = o - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	if d == 1 {
		goto c
	}
	switch d - 1 {
	case 0, 3:
		f = 8650675
		goto d
	case 1:
		goto e
	case 2, 8, 9, 10, 11, 12, 18, 19, 20:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 13:
		goto k
	case 14:
		goto l
	case 15:
		goto m
	case 16:
		goto n
	case 17:
		goto o
	case 21:
		goto p
	case 22:
		goto q
	case 23:
		goto r
	case 24:
		goto s
	case 25:
		goto t
	default:
	}
	switch d - 2000 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
f:
	f = 8463366
d:
	a = f
a:
	g = a
w:
	h = Fn12703(m, p, g)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	i = Fn12703(m, h, 9273728)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	t = Fn13048(m, c+12, l1)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	j = Fn12703(m, i, t)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = j
	k = Fn12703(m, j, 9273729)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = k
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if l != 0 {
		goto x
	}
	n = k
y:
	m.G0 = c + 16
	return n
c:
	q = *(*int32)(unsafe.Add(b, uint32(l1)+88))
	if q == 45 {
		goto z
	}
	e = 8650675
A:
	g = e
	goto w
z:
	e = 8650389
	goto A
v:
	a = 8651692
	goto a
u:
	a = 8872065
	goto a
e:
	a = 9228615
	goto a
r:
	a = 8458368
	goto a
q:
	a = 8458344
	goto a
p:
	a = 8458395
	goto a
s:
	a = 8836371
	goto a
j:
	a = 9237283
	goto a
i:
	a = 9239795
	goto a
h:
	a = 9239772
	goto a
o:
	a = 8661463
	goto a
m:
	a = 8650280
	goto a
n:
	a = 8650257
	goto a
l:
	a = 8661484
	goto a
t:
	a = 8797997
	goto a
k:
	a = 8661443
	goto a
g:
	a = 8650389
	goto a
b:
	return 0
x:
	x = *(*int32)(unsafe.Add(b, _consts[133]))
	m.T0[x].(func(*base.Module, int32))(m, l)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = z
	goto y
}
func Fn13128(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, v, f, h, w, l, b, x, y, z, A, B, g, i, C, n int32
	var c, D, E, F, G, j, o, p, d, q, H, k, r, s, e, t int32
	var I int32
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < 0 {
		goto e
	}
	f = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		e = f
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		e = f
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if l == 0 {
		e = f
		goto a
	}
	b = l
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	switch y - 2 {
	case 0, 12:
		goto g
	default:
	}
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < 0 {
		goto h
	}
	g = 1
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		d = g
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if C == 0 {
		d = g
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if n == 0 {
		d = g
		goto b
	}
	c = n
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	switch E - 2 {
	case 0, 12:
		goto j
	default:
	}
	G = Fn13128(m, c)
	a = m.M
	j = base.B2i32(G == 0)
k:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	if o == 7 {
		goto l
	}
	if j == 0 {
		goto d
	}
	d = 0
b:
	q = d
m:
	H = m.G0
	m.G0 = H + 32
	k = base.B2i32(q == 0)
n:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 7 {
		goto o
	}
	if k == 0 {
		goto c
	}
	e = 0
a:
	t = e
p:
	I = m.G0
	m.G0 = I + 32
	return t
e:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	t = base.B2i32(r != 7)
	goto p
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = base.B2i32(z != 0)
	goto n
h:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	q = base.B2i32(o != 7)
	goto m
j:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = base.B2i32(F != 0)
	goto k
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p != 0 {
		c = p
		goto i
	}
	goto r
l:
	if j == 0 {
		d = g
		goto b
	}
	goto d
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s != 0 {
		b = s
		goto f
	}
	goto q
o:
	if k == 0 {
		e = f
		goto a
	}
	goto c
	goto c
}
func Fn13150(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, h, i, j, b, k, d, l, n, o, p, e, f, g, q, r int32
	var s, t, u int32
	c = 0
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < c {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[130]))
	b = m.T0[j].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if b == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+112)) = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t != 24 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+184)) = 1
a:
	u = m.G0
	m.G0 = u + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
d:
	d = 0
	if l1 != 0 {
		goto e
	}
	e = d
	f = d
	g = c
f:
	Fn12269(m, f, g, e, 17, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 2
	l = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = l + 1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = p
	f = n
	g = o
	goto f
}
func Fn13154(m *base.Module) {
	a := m.M
	var d, j, k, e, b, c, f, l, n, o, p, q, r, s, g, t int32
	var u, v, w, x, h, i, y, z int32
	d = *(*int32)(unsafe.Add(a, _consts[134]))
	if d != 0 {
		goto b
	}
c:
	y = *(*int32)(unsafe.Add(a, _consts[135]))
	Fn12287(m, y, 8940)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[135])) = 0
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(d)+84))
	Fn12980(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[134]))
	b = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if b != 0 {
		goto d
	}
	h = e
e:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = i
	*(*int32)(unsafe.Add(a, _consts[134])) = i
	goto c
a:
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
		goto f
	}
g:
	v = *(*int32)(unsafe.Add(a, _consts[133]))
	m.T0[v].(func(*base.Module, int32))(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[134]))
	h = x
	goto e
f:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f != 0 {
		goto h
	}
	g = c
i:
	t = *(*int32)(unsafe.Add(a, _consts[133]))
	m.T0[t].(func(*base.Module, int32))(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto g
h:
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn12980(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = *(*int32)(unsafe.Add(a, _consts[133]))
	m.T0[q].(func(*base.Module, int32))(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = s
	goto i
}
func Fn13161(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, c, i, j, d, k, l, e, n, o, p int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto d
	}
	if l0 != 0 {
		goto e
	}
f:
	p = m.G0
	m.G0 = p + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b = l0
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	switch h - 1 {
	case 0, 1, 2, 15, 16, 17, 18, 19, 21, 22, 23, 24, 25, 26, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 45:
		goto a
	default:
	case 20, 27:
		goto h
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, _consts[133]))
	m.T0[n].(func(*base.Module, int32))(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if e != 0 {
		b = e
		goto g
	}
	goto f
a:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[133]))
	m.T0[k].(func(*base.Module, int32))(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	goto b
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[133]))
	m.T0[i].(func(*base.Module, int32))(m, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto a
	}
c:
	return
}
func Fn13179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, c, d, a, e, g, h, i, j, k, l, n, o, p, r, q int32
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if f != 0 {
		goto b
	}
	p = l1
c:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if r == 0 {
		goto d
	}
	if l2 != 0 {
		goto e
	}
	q = -1
f:
	return q
b:
	c = l0 + 1
	d = l1
	a = f
g:
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	switch e {
	case 0:
		goto h
	default:
	case 9, 10, 13:
		goto i
	}
	if uint32(a) < uint32(e) {
		goto j
	}
	if a == e {
		goto a
	}
	if l2 != 0 {
		goto k
	}
	j = 1
l:
	return j
m:
	p = n
	goto c
a:
	l = 1
	n = d + l
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if o != 0 {
		c = c + l
		d = n
		a = o
		goto g
	}
	goto m
h:
	if l2 != 0 {
		goto n
	}
	k = 1
o:
	return k
i:
	if a == 32 {
		goto a
	}
	if uint32(a) <= 31 {
		goto p
	}
	if l2 != 0 {
		goto q
	}
	h = 1
r:
	return h
p:
	if l2 != 0 {
		goto s
	}
	g = -1
t:
	return g
s:
	g = 1
	goto t
q:
	h = -1
	goto r
j:
	if l2 != 0 {
		goto u
	}
	i = -1
v:
	return i
u:
	i = 1
	goto v
k:
	j = -1
	goto l
n:
	k = -1
	goto o
d:
	return 0
e:
	q = 1
	goto f
}
func Fn13361(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, bE, bF, f, bG, s, bH, g, h, bI, t, u, U, V, W, v int32
	var X, Y, Z, aa, ab, w, c, bJ, ac, bK, ad, bL, ae, bM, af, bN int32
	var ag, bO, ah, bP, ai, bQ, aj, bR, ak, bS, al, bT, am, bU, an, bV int32
	var ao, bW, ap, bX, aq, bY, x, ar, as, at, o, p, au, y, i, av int32
	var aw, ax, ay, b, az, aA, aB, bZ, aC, b0, aD, b1, aE, b2, aF, b3 int32
	var aG, b4, aH, b5, aI, b6, aJ, b7, aK, b8, aL, b9, aM, ca, aN, cb int32
	var aO, cc, aP, cd, aQ, aR, ce, q, z, aS, aT, r, A, l, B, C int32
	var aU, aV, aW, D, aX, aY, aZ, E, a0, a1, cf, F, a2, a3, a4, a5 int32
	var G, H, a6, j, a7, a8, cg, a9, ch, ba, ci, bb, cj, I, bc, bd int32
	var be, n, J, bf, ck, bg, bh, K, bi, bj, bk, L, bl, bm, cl, N int32
	var bn, bo, bp, bq, O, P, br, k, bs, bt, cm, bu, cn, bv, co, bw int32
	var cp, Q, bx, by, bz, R, S, bA, cq, cr, bB, bC, bD, T, cs, ct int32
	var cu, d int32
	e = -2
	if l0 == 0 {
		d = e
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bE == 0 {
		d = e
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bF == 0 {
		d = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		d = e
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if bG != l0 {
		d = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 31 < uint32(s-16180) {
		d = e
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bH != 0 {
		goto g
	}
	if s != 16190 {
		goto h
	}
i:
	g = 1
	h = 0
	if l2 == g {
		goto j
	}
	if l1 != 0 {
		goto k
	}
	bD = 1
l:
	T = bD
c:
	cs = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if T != cs {
		d = -3
		goto a
	}
h:
	ct = Fn13359(m, l0, l1+l2, l2)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto m
	}
	if ct != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	d = 0
a:
	return d
g:
	if s == 16190 {
		goto i
	}
	d = e
	goto a
j:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	t = g + bI
	if 65520 < uint32(t) {
		goto o
	}
	u = t
p:
	U = u + h
	V = U << 16
	if 65520 < uint32(U) {
		goto q
	}
	W = V
r:
	T = W | u
	goto c
o:
	u = t - 65521
	goto p
q:
	W = V + 983040
	goto r
k:
	if 16 <= uint32(l2) {
		goto s
	}
	if l2 == 0 {
		n = g
		J = h
		goto d
	}
	aV = l2 & 3
	if aV == 0 {
		goto t
	}
	aW = l2
	D = l1
	aX = g
	aY = h
	aZ = aV
u:
	E = 1
	a0 = D + E
	a1 = aW - E
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	F = aX + cf
	a2 = F + aY
	a3 = aZ - E
	if a3 != 0 {
		aW = a1
		D = a0
		aX = F
		aY = a2
		aZ = a3
		goto u
	}
	a4 = a1
	a5 = a0
	G = F
	H = a2
v:
	if uint32(l2) < 4 {
		n = G
		J = H
		goto d
	}
	a6 = a4
	j = a5
	a7 = G
	a8 = H
w:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	a9 = a7 + cg
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	ba = a9 + ch
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	bb = ba + ci
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	I = bb + cj
	bc = I + (bb + (ba + (a8 + a9)))
	bd = 4
	be = a6 - bd
	if be != 0 {
		a6 = be
		j = j + bd
		a7 = I
		a8 = bc
		goto w
	}
	n = I
	J = bc
d:
	bf = 65521
	ck = base.I32_rem_u_s(J, bf)
	if 65520 < uint32(n) {
		goto x
	}
	bg = n
y:
	T = ck<<16 | bg
	goto c
e:
	bD = bC<<16 | bB
	goto l
b:
	bA = 65521
	cq = base.I32_rem_u_s(S, bA)
	cr = base.I32_rem_u_s(R, bA)
	bB = cr
	bC = cq
	goto e
f:
	if uint32(l) < 4 {
		R = O
		S = P
		goto b
	}
	br = bp
	k = bq
	bs = O
	bt = P
z:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	bu = bs + cm
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	bv = bu + cn
	co = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	bw = bv + co
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	Q = bw + cp
	bx = Q + (bw + (bv + (bt + bu)))
	by = 4
	bz = br - by
	if bz != 0 {
		br = bz
		k = k + by
		bs = Q
		bt = bx
		goto z
	}
	R = Q
	S = bx
	goto b
A:
	bh = l
	K = A
	bi = B
	bj = C
	bk = aU
B:
	L = 1
	bl = K + L
	bm = bh - L
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	N = bi + cl
	bn = N + bj
	bo = bk - L
	if bo != 0 {
		bh = bm
		K = bl
		bi = N
		bj = bn
		bk = bo
		goto B
	}
	bp = bm
	bq = bl
	O = N
	P = bn
	goto f
s:
	if 5552 <= uint32(l2) {
		goto C
	}
	av = l1
	aw = l2
	ax = g
	ay = h
D:
	b = av
	az = aw
	aA = ax
	aB = ay
E:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aC = aA + bZ
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	aD = aC + b0
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	aE = aD + b1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	aF = aE + b2
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	aG = aF + b3
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	aH = aG + b4
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	aI = aH + b5
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	aJ = aI + b6
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	aK = aJ + b7
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	aL = aK + b8
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	aM = aL + b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	aN = aM + ca
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	aO = aN + cb
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	aP = aO + cc
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	aQ = aP + cd
	aR = 15
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b+aR))))
	q = aQ + ce
	z = aC + aB + aD + aE + aF + aG + aH + aI + aJ + aK + aL + aM + aN + aO + aP + aQ + q
	aS = 16
	aT = b + aS
	r = az - aS
	if uint32(aR) < uint32(r) {
		b = aT
		az = r
		aA = q
		aB = z
		goto E
	}
	if r == 0 {
		R = q
		S = z
		goto b
	}
	A = aT
	l = r
	B = q
	C = z
F:
	aU = l & 3
	if aU != 0 {
		goto A
	}
	bp = l
	bq = A
	O = B
	P = C
	goto f
C:
	v = l1
	X = l2
	Y = g
	Z = h
G:
	aa = Y
	ab = Z
	w = 0
H:
	c = v + w
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ac = aa + bJ
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	ad = ac + bK
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	ae = ad + bL
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	af = ae + bM
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	ag = af + bN
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	ah = ag + bO
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	ai = ah + bP
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	aj = ai + bQ
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	ak = aj + bR
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	al = ak + bS
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	am = al + bT
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	an = am + bU
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	ao = an + bV
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	ap = ao + bW
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	aq = ap + bX
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c+15))))
	x = aq + bY
	ar = ac + ab + ad + ae + af + ag + ah + ai + aj + ak + al + am + an + ao + ap + aq + x
	as = w + 16
	if as != 5552 {
		aa = x
		ab = ar
		w = as
		goto H
	}
	at = 65521
	o = base.I32_rem_u_s(ar, at)
	p = base.I32_rem_u_s(x, at)
	au = 5552
	y = v + au
	i = X - au
	if 5551 < uint32(i) {
		v = y
		X = i
		Y = p
		Z = o
		goto G
	}
	if i == 0 {
		bB = p
		bC = o
		goto e
	}
	if uint32(i) < 16 {
		A = y
		l = i
		B = p
		C = o
		goto F
	}
	av = y
	aw = i
	ax = p
	ay = o
	goto D
t:
	a4 = l2
	a5 = l1
	G = g
	H = h
	goto v
x:
	bg = n - bf
	goto y
m:
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16210
	return -4
}
func Fn13472(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, q, b, j, r, s, k, f, g, l, t, h, u, n, v int32
	var w, x, d, o, p, i int32
	c = 0
	if l1 == c {
		i = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		i = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = q
	j = e
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if l1 == r {
		goto e
	}
f:
	k = j - 1
	if k != 0 {
		b = b + 20
		j = k
		goto d
	}
	f = 0
	g = e
	l = c
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = t + f
	u = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if u == 0 {
		d = g
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if n == 0 {
		d = g
		goto b
	}
	v = Fn16895(m, n, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto h
	}
	if v == 0 {
		p = h
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = x
b:
	o = l + 1
	if uint32(o) < uint32(d) {
		f = f + 20
		g = d
		l = o
		goto g
	}
	return 0
a:
	return i
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	i = 1
	goto a
e:
	s = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if s != 0 {
		p = b
		goto c
	}
	goto f
h:
	return 0
}
func Fn13713(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, n, o, g, p, c, d, h, q, e, i, r, j, k, l, s int32
	var t, u, b int32
	_ = r
	f = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		goto b
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if e == 2055 {
		b = 128
		goto a
	}
	i = 0
	r = base.B2i32(e == 2056)
	if e == 2056 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if k < 9 {
		b = i
		goto a
	}
	l = k - 9
	s = *(*int32)(unsafe.Add(a, uint32(l0)+992))
	if s <= l {
		b = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+988))
	u = *(*int32)(unsafe.Add(a, uint32(t+l*60)+40))
	b = u
a:
	return b
b:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = o & 255
	if uint32(g) <= 14 {
		goto d
	}
	c = 0
e:
	if c == 0 {
		b = f
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	h = Fn15178(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if h <= 0 {
		b = f
		goto a
	}
	if d != 4 {
		goto g
	}
	return 39
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0+g<<2)+840))
	c = p
	goto e
f:
	return 0
g:
	if d == 64 {
		goto h
	}
	if d != 114 {
		goto i
	}
	return 67
h:
	return d
i:
	return h << 2
c:
	if e == 2056 {
		goto j
	}
	j = 0
k:
	return j
j:
	j = 224
	goto k
}
func Fn13794(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, b, o, p, q int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch c - 20 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	case 3:
		goto b
	}
c:
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8984097, 263, 8616592)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn13798(m, l0, 10, 443)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != 771 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 16641 <= uint32(j) {
		goto g
	}
	b = 1
h:
	return b
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+2496))
	if e == 0 {
		goto c
	}
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+2604))
	if d != 0 {
		goto b
	}
	goto c
f:
	Fn15026(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15027(m, 8984097, 268, 8616592)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn13798(m, l0, 50, 267)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return 0
	}
a:
	return 0
g:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8984097, 274, 8616592)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn13798(m, l0, 22, 150)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = 0
	goto h
}
func Fn13819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, e, c, b, k, f, g, l, n, o, p, q, r, h, i, j int32
	var s, t, u int32
	if l2 == 0 {
		goto c
	}
	d = l1
	e = l2
	c = l4
	b = l5
d:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = k
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = f&7 ^ 3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = g
	l = *(*int32)(unsafe.Add(a, uint32(b+8)))
	n = Fn15941(m, c, f, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		j = 1543
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = p + 1
	q = Fn15934(m, c, g, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto e
	}
	h = 28
	i = e - 1
	if i != 0 {
		d = d + 16
		e = i
		c = c + h
		b = b + h
		goto d
	}
	return 1
c:
	return 1
b:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8980751, j, 8472199)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 786691)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
e:
	j = 1548
	goto b
a:
	return 0
}
func Fn13848(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, d, f, i, e, g, j, k, l, b int32
	c = 0
	if l0 == c {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if h == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+2392))
	if 30 < uint32(d) {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d*36)+uint32(_consts[136])))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+2396))
	if i == 1 {
		goto d
	}
	if l1 == 0 {
		b = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+2572))
	if j == 0 {
		b = c
		goto a
	}
	if int32(1)<<(uint(d)%32)&2047017474 != 0 {
		b = 2
		goto a
	}
	k = Fn13847(m, l0, f&65535, d, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	b = k
a:
	return b
b:
	return 2
c:
	return 2
d:
	if int32(1)<<(uint(d)%32)&100466173 == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if 19 < uint32(e) {
		b = c
		goto a
	}
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+2388)) = e + g
	*(*uint16)(unsafe.Add(a, uint32(l0+e<<(uint(g)%32))+2348)) = uint16(f)
	return 2
f:
	return 2
e:
	return 0
}
func Fn13969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, b, g, n, o, p, c, d, h, q, r, i, s, t, j, u int32
	var v, w, x, k, y, z, A, B, C, D, E, F, e, G, f int32
	l = m.G0
	b = l - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if n&4 == 0 {
		goto e
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+2152))
	if p != 0 {
		goto g
	}
h:
	f = 2
c:
	m.G0 = b + 16
	return f
g:
	c = b + 12
	d = b + 8
	h = *(*int32)(unsafe.Add(a, uint32(l0)+2144))
	if h != 0 {
		goto i
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2012)))
	if r&16 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 23323631
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
d:
	u = Fn15949(m, l1, 11, 2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	w = Fn15938(m, l1, 2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	k = 1
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = Fn15952(m, l1, y, z, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	C = Fn15939(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		f = k
		goto c
	}
b:
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1670, 8509360)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = 0
	Fn13998(m, l0, 80, 786691, e, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = e
	goto c
e:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+20)))
	if o&8 == 0 {
		goto h
	}
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	q = *(*int32)(unsafe.Add(a, uint32(l0)+2140))
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23323628
	i = 3
	s = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+18)))
	if t&i != 0 {
		goto k
	}
	j = i
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	goto d
k:
	j = 2
	goto l
a:
	return 0
}
func Fn13972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, j, f, k, g, l, n, o, p, h, q, r, i, s, t, u int32
	var v, d, w, x, e, y, b int32
	c = 2
	if l2 == 16384 {
		b = c
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+2108))
	if j == 0 {
		b = c
		goto b
	}
	f = Fn14073(m, l0, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f == 0 {
		b = c
		goto b
	}
	g = 1778
	l = Fn15949(m, l1, 5, 2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		d = g
		goto d
	}
	o = Fn15938(m, l1, 2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		d = g
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(h)+116))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+40)))
	if r&8 != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i < 772 {
		goto c
	}
	if i == 65536 {
		goto c
	}
	s = Fn14088(m, l0, f, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto c
	}
	return 0
b:
	return b
a:
	return 0
d:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8979220, d, 8443935)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 0
	Fn13998(m, l0, 80, 786691, e, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = e
	goto b
c:
	u = Fn15939(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		d = 1793
		goto d
	}
	return 1
}
func Fn13981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, b, i, f, j, k, l, n, o, p, q, d, r, c int32
	var s, t, u, v, g, w, e int64
	h = m.G0
	b = h - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	s = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	v = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	f = 2
	j = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k&65534 != 128 {
		c = f
		goto b
	}
	g = 0
	if l0 == 0 {
		e = g
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 0 {
		e = g
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(l0)+2008))
	e = w
c:
	if e&2147483648 == 0 {
		c = f
		goto b
	}
	n = Fn15951(m, l1, b, 36)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		c = 1
		goto b
	}
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8979220, 2232, 8745788)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	Fn13998(m, l0, 80, 786691, d, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = d
b:
	m.G0 = b + 48
	return c
a:
	return 0
}
func Fn13982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, c, i, j, k, l, n, o, p, q, f, r, d, s, t, u int32
	var v, w, x, b, y, z, e, A, g int32
	var B int64
	if l2 == 8192 {
		goto d
	}
	f = 2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+2232))
	if r != f {
		g = f
		goto c
	}
	d = 2264
	s = Fn15949(m, l1, 42, 2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		b = d
		goto b
	}
	u = Fn15938(m, l1, 2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		b = d
		goto b
	}
	w = Fn15939(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		b = d
		goto b
	}
	return 1
c:
	return g
b:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8979220, b, 8996781)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 0
	Fn13998(m, l0, 80, 786691, e, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = e
	goto c
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[142])))
	if h == 0 {
		goto e
	}
	c = 2251
	i = Fn15949(m, l1, 42, 2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		b = c
		goto b
	}
	k = Fn15938(m, l1, 2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		b = c
		goto b
	}
	B = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+uint32(_consts[142]))))
	n = Fn15949(m, l1, B, 4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		b = c
		goto b
	}
	p = Fn15939(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		b = c
		goto b
	}
	return 1
e:
	return 2
a:
	return 0
}
func Fn14138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, l, c, e, n, i, f, o, j, p, b, q, r, k, s, t int32
	var d, u, g int32
	h = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	e = Fn14159(m, l1, l0, h)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		g = h
		goto b
	}
	if l2 != 0 {
		goto f
	}
	j = Fn14198(m, 23330376)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	b = j
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	switch q - 1 {
	case 0, 4:
		d = b
		goto e
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r == 0 {
		d = b
		goto e
	}
	k = 0
	Fn14196(m, c+12, k, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = t
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = 16
	g = b
b:
	m.G0 = c + 16
	return g
a:
	return 0
c:
	Fn14151(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i != 0 {
		b = i
		goto d
	}
	f = Fn14198(m, 23330376)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	b = f
	goto d
}
func Fn14273(m *base.Module, l0 int32) {
	a := m.M
	var o, p, d, q, b, g, h, l, r, s, t, e, i, u, v, w int32
	var c, j, k, n, x, y, z, f, A, B, C, D, E, F, G, H int32
	var I, J, K int32
	_ = D
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto f
	}
	d = Fn16098(m, 5, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
h:
	F = Fn16098(m, 4, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn16101(m, 4, 1, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto i
	}
b:
	K = m.G0
	m.G0 = K + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		goto c
	}
	g = 0
	if b == g {
		e = g
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 0 {
		e = g
		goto d
	}
	l = h - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = base.B2i32(r != 0) | base.B2i32(h < 3)
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s+l<<2)))
	e = t
d:
	if e == 0 {
		goto c
	}
	i = e
j:
	u = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Fn15908(m, u, 8987785, 95)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15908(m, i, 8987785, 97)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	j = 0
	if c == j {
		f = j
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == 0 {
		f = j
		goto e
	}
	n = k - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.B2i32(x != 0) | base.B2i32(k < 3)
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y+n<<2)))
	f = z
e:
	if f != 0 {
		i = f
		goto j
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn16515(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15908(m, d, 8987785, 413)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn16101(m, 5, 1, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto h
i:
	Fn15908(m, F, 8987785, 74)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, n, d, e, o, p, b, q, r, f, s, t, g, u, h, i int32
	var j, k, c, v int32
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	d = 2147483647
	if uint32(d) <= uint32(l2) {
		goto e
	}
	e = l2
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+20))
	b = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r & -129
	if b == 0 {
		goto g
	}
	i = 0
	if i < b {
		goto h
	}
	j = i
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	if 0 <= b {
		goto j
	}
	k = b
k:
	c = k
a:
	v = m.G0
	m.G0 = v + 32
	return c
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	c = 1
	goto a
e:
	e = d
	goto f
b:
	return 0
g:
	f = 0
	s = Fn14304(m, l0, 2, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = u | 128
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l3))) = h
		c = h
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	c = g
	goto a
h:
	j = b
	goto i
j:
	k = 1
	goto k
}
func Fn14342(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, i, j, h, k, l, f, c, n, o, p, d, q, r, s int32
	var g int32
	e = 0
	if l0 == e {
		g = e
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b == 0 {
		g = e
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15908(m, i, 8979535, 48)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	k = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn14292(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+40))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n != l0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn15908(m, o, 8979535, 48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = d
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn16110(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15908(m, b, 8979535, 334)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 1
b:
	return g
a:
	return 0
}
func Fn14494(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, d, g, s, t, h, u, e, i, v, w, j int64
	var a, k, l, c, n, o, p, q, r int32
	f = 0
	if l1 == 0 {
		goto a
	}
	a = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if a <= 0 {
		goto b
	}
	d = base.I64_extend_i32_u(l1)
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	if a != 1 {
		goto c
	}
	r = a
	i = f
d:
	v = int64(*(*uint32)(unsafe.Add(b, uint32(k+r<<2-4))))
	w = base.I64_rem_u_s(v|i<<32, d)
	j = w
e:
	return base.I32_wrap_i64(j)
a:
	return -1
b:
	return 0
c:
	l = a & 2147483646
	c = a<<2 + k - 8
	n = a
	g = f
f:
	s = int64(*(*uint32)(unsafe.Add(b, uint32(c))))
	t = int64(*(*uint32)(unsafe.Add(b, uint32(c+4))))
	h = 32
	u = base.I64_rem_u_s(t|g<<(uint(h)%64), d)
	e = base.I64_rem_u_s(s|u<<(uint(h)%64), d)
	o = 2
	p = n - o
	q = l - o
	if q != 0 {
		l = q
		c = c - 8
		n = p
		g = e
		goto f
	}
	if a&1 == 0 {
		j = e
		goto e
	}
	r = p
	i = e
	goto d
}
func Fn14629(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, c, w int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn16144(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b <= 204 {
		goto b
	}
	if b == 205 {
		goto c
	}
	if b == 786 {
		goto d
	}
	if b == 1059 {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		g = *(*int32)(unsafe.Add(a, uint32(f)+12))
		return g
	}
e:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8988330, 337, 8808916)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 46, 152, c, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	return t
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	return r
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	return p
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	return n
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	return k
i:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	return i
a:
	return 0
b:
	switch b - 22 {
	case 0:
		goto i
	case 1:
		goto h
	default:
		goto e
	case 3:
		goto g
	case 4:
		goto f
	}
}
func Fn14631(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, b, d, q, r, e, s, f, t, c, u, v, g, w, h, x int32
	var i, y, j, z, A, B, C, D, k, l, E, F, G, n, H, o int32
	_ = u
	p = m.G0
	b = p - 16
	m.G0 = b
	d = b + 12
	if d != 0 {
		goto b
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = Fn16144(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = Fn14321(m, l1, 520)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
e:
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8988330, 472, 8416004)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 46, 131, n, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 0
f:
	m.G0 = b + 16
	return o
b:
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	goto c
a:
	return 0
d:
	c = f
g:
	u = Fn14304(m, c, 120, 0, b+8)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	h = w
i:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if e != x {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = Fn15097(m, l0, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = B
	goto f
l:
	if c == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+44))
	k = D
n:
	l = Fn14321(m, k, 520)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto g
	}
	goto e
h:
	h = 0
	goto i
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i == 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	j = y
p:
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if e != z {
		goto l
	}
	goto k
o:
	j = 0
	goto p
m:
	k = 0
	goto n
}
func Fn14652(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, n, o, d, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = Fn16144(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 22 {
		goto b
	}
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8987065, 30, 8922858)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 46, 108, d, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
b:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	return A
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	q = Fn16134(m, 21)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(t))) = q
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn14113(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn16134(m, 22)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	goto b
c:
	b = Fn14198(m, 23346792)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	if b != 0 {
		goto d
	}
	Fn15026(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15027(m, 8987065, 41, 8474913)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 46, 524301, c, c)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return 0
	}
a:
	return 0
}
func Fn14668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, E, b, f, s, i, F, j, t, k, l, G, u, H, v, d int32
	var w, x, y, I, J, K, g, z, n, L, o, A, p, q, N, B int32
	var O, C, e, r, P, D, Q, R, c int32
	h = 0
	E = m.G0
	b = E - 16
	m.G0 = b
	if l2 == h {
		c = h
		goto a
	}
	if l0 == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x == 0 {
		c = h
		goto a
	}
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	y = Fn15805(m, x, b+4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto e
	}
	if y != 0 {
		goto h
	}
	K = Fn28015(m, l1, 9018373)
	a = m.M
	if K != 0 {
		goto d
	}
	g = 0
	Fn27800(m)
	a = m.M
	z = Fn28014(m, l2, 61)
	a = m.M
	if l2 == z {
		goto i
	}
	n = z - l2
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2+n))))
	if L != 0 {
		e = g
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[102]))
	if o == 0 {
		e = g
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if A == 0 {
		e = g
		goto b
	}
	p = A
	q = o + 4
j:
	N = Fn28025(m, l2, p, n)
	a = m.M
	if N == 0 {
		goto k
	}
f:
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if C != 0 {
		p = C
		q = q + 4
		goto j
	}
	e = g
b:
	r = e
l:
	if r != 0 {
		c = r
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8472840
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = Fn15805(m, P, b+4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	if D == 0 {
		c = 0
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(D)+8))
	c = R
a:
	m.G0 = b + 16
	return c
g:
	f = 0
	Fn27800(m)
	a = m.M
	s = Fn28014(m, l2, 61)
	a = m.M
	if l2 == s {
		goto m
	}
	i = s - l2
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l2+i))))
	if F != 0 {
		d = f
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[102]))
	if j == 0 {
		d = f
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if t == 0 {
		d = f
		goto c
	}
	k = t
	l = j + 4
n:
	G = Fn28025(m, l2, k, i)
	a = m.M
	if G == 0 {
		goto o
	}
p:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v != 0 {
		k = v
		l = l + 4
		goto n
	}
	d = f
c:
	w = d
q:
	c = w
	goto a
m:
	w = 0
	goto q
r:
	d = u + 1
	goto c
o:
	u = k + i
	H = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if H == 61 {
		goto r
	}
	goto p
e:
	return 0
h:
	J = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c = J
	goto a
i:
	r = 0
	goto l
s:
	e = B + 1
	goto b
k:
	B = p + n
	O = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if O == 61 {
		goto s
	}
	goto f
	goto f
}
func Fn14690(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, d, k, l, n, e, o, p, b, f, g, h, q, r, c int32
	if l0 == 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	p = m.G0
	b = p - 16
	m.G0 = b
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g != 0 {
		goto f
	}
b:
	c = 0
c:
	m.G0 = b + 16
	return c
d:
	Fn15026(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15027(m, 8988776, 289, 8653917)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 14, 105, d, d)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return 0
	}
a:
	return 0
e:
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8988776, 294, 8653917)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 14, 107, e, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
f:
	h = Fn15805(m, g, b+4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if h == 0 {
		c = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = r
	goto c
}
func Fn14761(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, p, q, r, s, t, u, v, w, x, y, z, A, j, B, C int32
	var D, E, F, G, H, I, J, K, L, N, O, P, d, f, Q, R int32
	var k, g, l, S, e, h, T, U, n, i, o, V, b int32
	c = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	r = Fn14411(m, p, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		b = c
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	v = Fn14411(m, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		b = c
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	z = Fn14411(m, x, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		b = c
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j
	B = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	H = base.I32_div_s(j+31, int32(32))
	I = Fn14412(m, G, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		b = c
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	N = base.I32_div_s(L+31, int32(32))
	O = Fn14412(m, K, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		b = c
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f < Q {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < T {
		goto f
	}
c:
	b = 1
b:
	return b
a:
	return 0
d:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	k = f
	g = R + f<<2
g:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	l = k + 1
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l < S {
		k = l
		g = g + 4
		goto g
	}
	goto e
f:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	n = h
	i = U + h<<2
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	o = n + 1
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if o < V {
		n = o
		i = i + 4
		goto h
	}
	goto c
	goto c
}
func Fn14872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, f, g, k, h, i, l, n, o, p, b, c, q, r, j int32
	var s int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if e == 0 {
		goto d
	}
	f = 101
	g = 898
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != k {
		b = f
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto c
	}
	if h != i {
		b = f
		c = g
		goto b
	}
c:
	l = m.T0[e].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	o = Fn14873(m, l0, l1, l4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if 0 < o {
		goto f
	}
	b = 107
	c = 905
b:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8988868, c, 8543076)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 16, b, j, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
d:
	b = 786689
	c = 894
	goto b
a:
	return 0
e:
	return 0
f:
	return 1
}
func Fn14920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, i, j, k, l, f, n, o, p, c, q, r, d, g, s, t int32
	var u, v, w, x, h, y, e, z int32
	b = 0
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < b {
		goto e
	}
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	if l2 == 0 {
		goto b
	}
	if l3 != 0 {
		goto f
	}
b:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8976571, 135, 8702829)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 16, 786690, f, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14383(m, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
c:
	z = m.G0
	m.G0 = z + 32
	return e
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if l4 != 0 {
		d = l4
		g = b
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = Fn14379(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c != 0 {
		d = c
		g = c
		goto d
	}
	Fn14383(m, 0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = 0
		goto c
	}
a:
	return 0
d:
	s = Fn14480(m, l1, l2, l3, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto g
	}
	h = b
h:
	Fn14383(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = h
	goto c
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l1, u, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = base.B2i32(w != 0)
	goto h
}
func Fn14938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, D, E, F, f, G, g, H, b, t, I, u, J, h, K, L int32
	var N, O, P, Q, R, S, i, T, c, v, U, w, j, V, d, x int32
	var e, k, l, y, z, W, X, n, o, p, A, Y, Z, q, aa, ab int32
	var B, C, ac, r int32
	s = 1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if D != 0 {
		r = s
		goto c
	}
	E = Fn14875(m, l0, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		r = s
		goto c
	}
	f = 0
	if l2 != 0 {
		b = l2
		t = 0
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	g = Fn14379(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if g != 0 {
		b = g
		t = g
		goto d
	}
	return 0
c:
	return r
a:
	return 0
d:
	Fn14384(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	u = Fn14386(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = Fn14386(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if h == 0 {
		c = f
		goto b
	}
	L = Fn14874(m, l0, l1, u, h, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		c = f
		goto b
	}
	O = Fn14872(m, l0, l1, u, h, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		c = f
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if Q != 0 {
		c = 1
		goto b
	}
	Fn15026(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15027(m, 8982627, 1193, 8819534)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 16, 786691, i, i)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = i
b:
	if b != 0 {
		goto h
	}
e:
	Fn14383(m, t)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	r = c
	goto c
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if v != 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = U - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = *(*int32)(unsafe.Add(a, uint32(V+w<<2)))
	if uint32(j) <= uint32(d) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = j - d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x - e
	k = 1
	l = (x - k) & 15
	if e&k == 0 {
		n = e
		o = l
		goto g
	}
	y = 1
	z = e - y
	if l != 0 {
		n = z
		o = l - y
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	n = z
	o = 15
g:
	if j == d+k {
		goto f
	}
	p = o
	A = n
j:
	if p == 0 {
		goto k
	}
	q = p - 1
l:
	if q != 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	B = 15
n:
	C = A - 2
	if C != 0 {
		p = B
		A = C
		goto j
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v - 1
	goto e
k:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	q = 15
	goto l
m:
	B = q - 1
	goto n
}
func Fn14992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, r, c, g, s, t, h, u, e, i, j, v, f, w, k, l int32
	var x, n, y, o, z, p, A, B, C, D, q, d int32
	b = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if g == b {
		goto d
	}
	n = g
e:
	if l0 != 0 {
		p = l0
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = Fn15829(m, y, 11)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if o != 0 {
		p = o
		goto c
	}
	d = b
b:
	m.G0 = c + 16
	return d
d:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		d = b
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = Fn15854(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = 58
	j = Fn28014(m, e, i)
	a = m.M
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if v == i {
		goto f
	}
	f = 0
g:
	if f == 0 {
		goto h
	}
	k = f - e
i:
	if h == 0 {
		d = b
		goto b
	}
	l = Fn15859(m, h, e, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l == 0 {
		d = b
		goto b
	}
	n = l
	goto e
a:
	return 0
f:
	f = j
	goto g
h:
	w = Fn28022(m, e)
	a = m.M
	k = w
	goto i
c:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	B = Fn16307(m, p, n, A, l1, c+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B != 0 {
		goto j
	}
	q = 0
k:
	d = q
	goto b
j:
	q = D
	goto k
}
func Fn15191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, i, n, o, f, p, g, d, q, r, s, c, j, t, h int32
	var u, k, v, e int32
	l = m.G0
	b = l - 32
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	i = *(*int32)(unsafe.Add(a, _consts[143]))
	if i != 0 {
		goto e
	}
f:
	j = Fn16146(m, b+8, 23377968, 34, 24, 9827)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if j == 0 {
		e = 0
		goto b
	}
	h = j
g:
	if l2 != 0 {
		goto h
	}
i:
	k = 1
	if l3 == 0 {
		e = k
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(l3))) = v
	e = k
b:
	m.G0 = b + 32
	return e
d:
	e = 0
	goto b
e:
	Fn16531(m, i)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[143]))
	f = Fn16522(m, o, b+8)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[143]))
	d = 0
	if g == d {
		c = d
		goto c
	}
	if f < 0 {
		c = d
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if q <= f {
		c = d
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r+f<<2)))
	c = s
c:
	if c != 0 {
		h = c
		goto g
	}
	goto f
a:
	return 0
h:
	u = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	goto i
}
func Fn15208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, r, c, g, s, t, h, u, e, i, j, v, f, w, k, l int32
	var x, n, y, o, z, p, A, B, C, D, q, d int32
	b = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if g == b {
		goto d
	}
	n = g
e:
	if l0 != 0 {
		p = l0
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = Fn15829(m, y, 10)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if o != 0 {
		p = o
		goto c
	}
	d = b
b:
	m.G0 = c + 16
	return d
d:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		d = b
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = Fn15854(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = 58
	j = Fn28014(m, e, i)
	a = m.M
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if v == i {
		goto f
	}
	f = 0
g:
	if f == 0 {
		goto h
	}
	k = f - e
i:
	if h == 0 {
		d = b
		goto b
	}
	l = Fn15859(m, h, e, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l == 0 {
		d = b
		goto b
	}
	n = l
	goto e
a:
	return 0
f:
	f = j
	goto g
h:
	w = Fn28022(m, e)
	a = m.M
	k = w
	goto i
c:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	B = Fn16307(m, p, n, A, l1, c+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B != 0 {
		goto j
	}
	q = 0
k:
	d = q
	goto b
j:
	q = D
	goto k
}
func Fn15753(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, ah, b, ai, aj, c, ak, al, am, D, E, q, h, an, e, F int32
	var G, H, ao, ap, r, s, I, J, K, L, N, i, j, aq, ar, as int32
	var at, au, av, O, P, t, k, aw, f, Q, R, S, ax, ay, u, v int32
	var T, U, V, W, X, l, n, az, g, Y, aA, Z, w, aB, o, aa int32
	var p, x, y, ab, ac, aC, aD, z, A, B, ad, aE, aF, C, aG, aH int32
	var ae, af, aI, ag int32
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	if l0 == d {
		goto g
	}
	if l1 == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ah != 0 {
		goto m
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 64
	return 1
m:
	b = Fn14379(m, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if b != 0 {
		goto n
	}
	ag = d
o:
	return ag
a:
	return 0
n:
	Fn14384(m, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = Fn14386(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if c == 0 {
		g = d
		goto b
	}
	al = Fn14415(m, c, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		g = d
		goto b
	}
	if c != 0 {
		goto p
	}
	D = 0
q:
	if D == 0 {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if q != 0 {
		goto s
	}
	h = 1
t:
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != an {
		i = h
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if F < e {
		i = h
		goto c
	}
	if q != 0 {
		goto u
	}
	G = -1
v:
	if e < F {
		goto h
	}
	if e <= 0 {
		goto w
	}
	H = e<<2 - 4
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	r = H + ao
	s = ap + H
	I = e + 1
x:
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(K) < uint32(J) {
		i = h
		goto c
	}
	if uint32(J) < uint32(K) {
		goto h
	}
	L = 4
	N = I - 1
	if 2 <= N {
		r = r - L
		s = s - L
		I = N
		goto x
	}
	j = 0
e:
	if j <= 0 {
		goto y
	}
z:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = Fn14411(m, c, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		g = d
		goto b
	}
	au = Fn14497(m, c, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		g = d
		goto b
	}
	if c != 0 {
		goto A
	}
	O = 0
B:
	if O == 0 {
		goto C
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if t != 0 {
		goto D
	}
	k = 1
E:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t != aw {
		l = k
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Q < f {
		l = k
		goto d
	}
	if t != 0 {
		goto F
	}
	R = -1
G:
	if f < Q {
		goto i
	}
	if f <= 0 {
		goto H
	}
	S = f<<2 - 4
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	u = S + ax
	v = ay + S
	T = f + 1
I:
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(V) < uint32(U) {
		l = k
		goto d
	}
	if uint32(U) < uint32(V) {
		goto i
	}
	W = 4
	X = T - 1
	if 2 <= X {
		u = u - W
		v = v - W
		T = X
		goto I
	}
	n = 0
f:
	if 0 <= n {
		goto J
	}
K:
	g = 1
b:
	if b != 0 {
		goto L
	}
j:
	Fn14383(m, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ag = g
	goto o
p:
	D = l1
	goto q
r:
	if l1 != 0 {
		goto M
	}
	E = base.B2i32(c != 0)
N:
	j = E
	goto e
M:
	E = -1
	goto N
s:
	h = -1
	goto t
c:
	j = i
	goto e
u:
	G = 1
	goto v
h:
	i = G
	goto c
w:
	j = 0
	goto e
y:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq | 1
	goto z
A:
	O = l1
	goto B
C:
	if l1 != 0 {
		goto O
	}
	P = base.B2i32(c != 0)
P:
	n = P
	goto f
O:
	P = -1
	goto P
D:
	k = -1
	goto E
d:
	n = l
	goto f
F:
	R = 1
	goto G
i:
	l = R
	goto d
H:
	n = 0
	goto f
J:
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = az | 2
	goto K
L:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if Y != 0 {
		goto Q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Z = aA - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o = *(*int32)(unsafe.Add(a, uint32(aB+Z<<2)))
	if uint32(w) <= uint32(o) {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = w - o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa - p
	x = 1
	y = (aa - x) & 15
	if p&x == 0 {
		z = p
		A = y
		goto l
	}
	ab = 1
	ac = p - ab
	if y != 0 {
		z = ac
		A = y - ab
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	z = ac
	A = 15
l:
	if w == o+x {
		goto k
	}
	B = A
	ad = z
R:
	if B == 0 {
		goto S
	}
	C = B - 1
T:
	if C != 0 {
		goto U
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	ae = 15
V:
	af = ad - 2
	if af != 0 {
		B = ae
		ad = af
		goto R
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	goto j
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y - 1
	goto j
S:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	C = 15
	goto T
U:
	ae = C - 1
	goto V
}
func Fn15784(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, c, i, j, d, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, e int32
	_, _, _ = A, D, G
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto f
	}
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 0 {
		goto h
	}
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = Fn15097(m, l, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = Fn15097(m, q, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = Fn15097(m, u, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = y
		return 1
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = Fn15080(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = Fn15080(m, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = Fn15080(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	return e
d:
	b = Fn15082(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	if b == 0 {
		goto b
	}
	goto e
a:
	return 0
f:
	c = Fn15082(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	if c == 0 {
		goto b
	}
	goto g
h:
	d = Fn15082(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	if d == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn15938(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, e, h, i, b, j, k, f, l, n, o, p, d int32
	c = 0
	g = m.G0
	e = g - 16
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h == c {
		d = c
		goto a
	}
	if l1 != 0 {
		goto c
	}
d:
	b = Fn15906(m, 20, 8977998, 380)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if b == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + l1
	if l1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	l = Fn15935(m, l0, l1, e+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + l1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p + l1
f:
	d = 1
a:
	m.G0 = e + 16
	return d
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if i&1 != 0 {
		d = c
		goto a
	}
	goto d
b:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto f
}
func Fn16007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, n, b, o, p, q, r, s, h, e, f, t, i, j, u, v int32
	var k, w, l, x, y, d, z, g int32
	c = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	if l2 == c {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = Fn15941(m, b+4, l2, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		g = c
		goto c
	}
f:
	h = l0
	e = l1
g:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if t != 5 {
		d = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if i == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto d
	}
	u = Fn15951(m, b+4, i, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		d = c
		goto b
	}
d:
	k = h - 1
	if k != 0 {
		h = k
		e = e + 4
		goto g
	}
	if l3 == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+4)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = w
	l = 1
i:
	if l == 0 {
		d = c
		goto b
	}
	x = Fn15947(m, b+4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = base.B2i32(x != 0)
b:
	Fn15955(m, b+4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = d
c:
	m.G0 = b + 32
	return g
e:
	o = Fn15944(m, b+4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto f
	}
	g = c
	goto c
a:
	return 0
h:
	l = 0
	goto i
}
func Fn16530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, i, b, j, k, e, l, f, n, o, p, g, h, q, r, s int32
	var d int32
	c = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	if l0 == c {
		goto d
	}
	if 0 <= l1 {
		goto e
	}
b:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8983286, 501, 8481599)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn15028(m, 15, 524550, 8952324, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = c
c:
	m.G0 = b + 16
	return d
d:
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8983286, 497, 8481599)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 15, 786690, e, e)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = c
		goto c
	}
a:
	return 0
f:
	g = 2
	h = l1 << (uint(g) % 32)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(h+q))) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = base.B2i32(uint32(f) < uint32(g))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r+h)))
	d = s
	goto c
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 < f {
		goto f
	}
	goto b
	goto b
}
func Fn16535(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w int32
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		goto c
	}
	if l0 != 0 {
		goto d
	}
e:
	w = m.G0
	m.G0 = w + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch d - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	default:
	}
b:
	Fn15908(m, l0, 8988820, 889)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto e
l:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15732(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
k:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn17040(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
j:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn17095(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15665(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15665(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15665(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15908(m, e, 8988820, 867)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15908(m, g, 8988820, 868)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto b
	}
a:
	return
}
func Fn16649(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, e, f, g, h, i, j, k, l, n, d, o, p, q, r int32
	var s, t int32
	_, _, _, _, _, _ = f, i, k, o, q, s
	c = m.G0
	b = c + -64
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	d = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2 + 2
	o = Fn14335(m, l0, 8558355, c+-48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn14124(m, l0, c+-20, 0, 8520479)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn14312(m, l0, 9356698)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	m.G0 = b - -64
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	f = Fn14335(m, l0, 9338878, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = Fn16876(m, l0, h, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn14312(m, l0, 9356698)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
a:
	return
}
func Fn16676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, c, f, b, n, g, h, d, o, i, p, q, r, s, j, t int32
	var u, k, l, v, w int32
	e = 8
	c = base.I32_rem_s(l2, e)
	f = base.I32_div_s(l2+7, e)
	if l2 < 0 {
		goto a
	}
	if uint32(l3<<3) < uint32(l2) {
		goto a
	}
	b = Fn14198(m, 23555992)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h == g {
		goto d
	}
	i = h
e:
	p = Fn14148(m, i, l1, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		goto c
	}
	if 0 < c {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = 8
	v = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = (l-c)&7 | v&-16 | l
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return 1
a:
	return 0
b:
	return 0
c:
	Fn14193(m, b, 23555992)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
d:
	d = Fn14153(m, 3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if d == 0 {
		goto c
	}
	i = d
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	j = s + f - 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	u = t & (int32(-256) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(u)
	goto g
}
func Fn16789(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, j, A, n, B, C, o, D, E, k, F, p, q, G int32
	var r, l, H, s, t, u, v, b, I, w, e, i, J, K, L, f int32
	var N, x, O, y, z, P, Q, R, d int32
	c = 0
	if l1 == c {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if h == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	n = j - A
	if n != 0 {
		k = n
		goto d
	}
	if j != 0 {
		goto e
	}
f:
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	k = D - E
d:
	if k == 0 {
		goto b
	}
	return 30
a:
	return d
b:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F != 0 {
		goto g
	}
h:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b == 0 {
		d = c
		goto a
	}
	if b == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	w = I
j:
	if w <= 0 {
		d = c
		goto a
	}
	e = 0
k:
	i = 0
	if b == i {
		f = i
		goto c
	}
	if e < 0 {
		f = i
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J <= e {
		f = i
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K+e<<2)))
	f = L
c:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if N != 4 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if z == 0 {
		d = c
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Q = Fn16890(m, z, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto m
	}
	if Q == 0 {
		d = c
		goto a
	}
n:
	d = 31
	goto a
e:
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = *(*int32)(unsafe.Add(a, uint32(h)+8))
	o = Fn28009(m, B, C, j)
	a = m.M
	if o != 0 {
		k = o
		goto d
	}
	goto f
g:
	p = l0 + 4
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(p)+4))
	r = 256
	l = G & r
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if l != H&r {
		goto o
	}
	t = Fn14155(m, p, q)
	a = m.M
	if l != 0 {
		goto p
	}
	u = t
q:
	v = u
r:
	if v != 0 {
		goto n
	}
	goto h
o:
	if l != 0 {
		goto s
	}
	s = 1
t:
	v = s
	goto r
s:
	s = -1
	goto t
p:
	u = 0 - t
	goto q
i:
	w = -1
	goto j
l:
	x = e + 1
	if b == 0 {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	y = O
v:
	if x < y {
		e = x
		goto k
	}
	d = c
	goto a
u:
	y = -1
	goto v
m:
	return 0
}
func Fn16876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, o, h, i, p, q, d, r, s, t, g, u, v, w, j int32
	var c, x, y, z, A, e, B, C, D, f, E, F, k, G, l int32
	_, _, _, _, _ = p, u, x, z, E
	n = m.G0
	b = n - 32
	m.G0 = b
	if l1 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = o
f:
	if h <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9357320
	i = l2 + 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	p = Fn14335(m, l0, 8558373, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	if l1 == d {
		g = d
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r <= d {
		g = d
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s+0)))
	g = t
d:
	u = Fn16818(m, l0, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l1 == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = w
h:
	if j < 2 {
		goto c
	}
	c = 1
i:
	x = Fn14312(m, l0, 9356698)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	z = Fn14335(m, l0, 8558373, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = 0
	if l1 == e {
		f = e
		goto b
	}
	if c < 0 {
		f = e
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B <= c {
		f = e
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C+c<<2)))
	f = D
b:
	E = Fn16818(m, l0, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = c + 1
	if l1 == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = G
k:
	if k < l {
		c = k
		goto i
	}
c:
	m.G0 = b + 32
	return 1
e:
	h = -1
	goto f
a:
	return 0
g:
	j = -1
	goto h
j:
	l = -1
	goto k
}
func Fn16899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, q, f, g, h, c, d, r, s, t, e, l, b, u, v, w int32
	var n, x, o, y, z, i, p, j int32
	k = 0
	if l1 == k {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = q
f:
	if f <= 0 {
		j = 1
		goto b
	}
	g = f - 1
	h = k
g:
	if l2&2 != 0 {
		goto h
	}
	c = h
i:
	d = 0
	if l1 == d {
		e = d
		goto c
	}
	if c < 0 {
		e = d
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r <= c {
		e = d
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s+c<<2)))
	e = t
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 0 {
		o = l
		goto d
	}
	b = Fn16511(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if b != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if b != 0 {
		o = b
		goto d
	}
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8980178, 184, 8424962)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 11, 524303, n, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
b:
	return j
e:
	f = -1
	goto f
l:
	j = 0
	goto b
h:
	c = g
	goto i
d:
	y = Fn16897(m, o, e, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto m
	}
	goto l
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10703
	goto k
m:
	i = 1
	p = g - i
	if p == -1 {
		j = i
		goto b
	}
	g = p
	h = h + i
	goto g
}
func Fn16997(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, b, j, k, l, n, o, p, e, q, f, r, s, t, g int32
	var u, v, h, w, x, y, c int32
	i = m.G0
	d = 16
	b = i - d
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+20)))
	if k&d != 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+73)))
	if l&2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 36
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		c = 0
		goto b
	}
c:
	e = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	f = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if f == e {
		g = e
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	s = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, b+12, l2+4, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = s
e:
	if g != 0 {
		goto f
	}
d:
	c = 1
b:
	m.G0 = b + 16
	return c
a:
	return 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if v == 8 {
		c = 2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 23
	h = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, h, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		c = h
		goto b
	}
	goto d
	goto d
}
func Fn17023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, h, c, d, i, j, k, l, b, n, o, p, g, q, r, s int32
	var t, u, v, w, x, y, e int32
	f = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	d = Fn16138(m, l1, f)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	b = Fn14198(m, 23566812)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
f:
	Fn14113(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 0
b:
	m.G0 = c + 16
	return e
a:
	return 0
d:
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8986606, 257, 8433335)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	Fn15028(m, 11, 119, 8560547, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = f
	goto b
g:
	Fn14113(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn17021(m, l0, b, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn17050(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = w
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14113(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = Fn16151(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto h
	}
c:
	Fn17050(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
h:
	r = Fn17022(m, b, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto g
	}
	goto c
	goto c
}
func Fn17490(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, h, i, b, j, c, f, k, g, l, n, o, p, q, r, s int32
	var d int32
	var t, u int64
	e = 0
	if l2 != 13 {
		d = e
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)+5))
	*(*int64)(unsafe.Add(a, uint32(l0)+649)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+644)) = u
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	b = h | i<<8
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if j&2 == 0 {
		goto b
	}
	g = b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+688)) = g
	l = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+620))
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = n ^ o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+624))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = p ^ q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+680)))
	s = r & 253
	*(*uint8)(unsafe.Add(a, uint32(l0)+680)) = uint8(s)
	d = 16
a:
	return d
b:
	if uint32(b) < 16 {
		d = e
		goto a
	}
	c = b - 16
	f = 8
	k = c<<(uint(f)%32) | int32(uint32(c&65280)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+655)) = uint16(k)
	g = c
	goto c
}
func Fn17585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r, s, i, aP, t, aQ, d, f, b, u, v, j, w, x, y int32
	var z, A, k, B, C, l, D, E, F, G, H, I, J, K, e, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, g, c, ae, af, ag, n, ah, ai, aj, ak, al, o, am, an, p int32
	var ao, ap, aq, ar, as, at, au, av, h, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aR, aS int64
	if 8 <= uint32(l3) {
		q = l0 + 384
		r = l0 + 256
		s = l0 + 128
		i = 0
		for {
			aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			t = 1
			aQ = m.G0
			d = aQ - 16
			m.G0 = d
			aR = *(*int64)(unsafe.Add(a, uint32(l2+i)))
			*(*int64)(unsafe.Add(a, uint32(d)+8)) = aR
			if int32(uint32(aP)>>(uint(t)%32))&t != 0 {
				f = 8
				b = d + f
				u = *(*int32)(unsafe.Add(a, uint32(b)))
				v = *(*int32)(unsafe.Add(a, uint32(b)+4))
				j = 4
				w = 252645135
				x = (u ^ int32(uint32(v)>>(uint(j)%32))) & w
				y = x<<(uint(j)%32) ^ v
				z = 65535
				A = u ^ x
				k = 16
				B = y&z ^ int32(uint32(A)>>(uint(k)%32))
				C = B ^ y
				l = 2
				D = B<<(uint(k)%32) ^ A
				E = 858993459
				F = (int32(uint32(C)>>(uint(l)%32)) ^ D) & E
				G = F ^ D
				H = F<<(uint(l)%32) ^ C
				I = 16711935
				J = (int32(uint32(G)>>(uint(f)%32)) ^ H) & I
				K = J ^ H
				e = 1
				L = J<<(uint(f)%32) ^ G
				N = 1431655765
				O = (int32(uint32(K)>>(uint(e)%32)) ^ L) & N
				*(*int32)(unsafe.Add(a, uint32(b))) = O ^ L
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = O<<(uint(e)%32) ^ K
				Fn17569(m, b, s, e)
				a = m.M
				Fn17569(m, b, r, 0)
				a = m.M
				Fn17569(m, b, q, e)
				a = m.M
				P = *(*int32)(unsafe.Add(a, uint32(b)))
				Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
				R = (P ^ int32(uint32(Q)>>(uint(e)%32))) & N
				S = R ^ P
				T = R<<(uint(e)%32) ^ Q
				U = (int32(uint32(S)>>(uint(f)%32)) ^ T) & I
				V = U ^ T
				W = U<<(uint(f)%32) ^ S
				X = (int32(uint32(V)>>(uint(l)%32)) ^ W) & E
				Y = X<<(uint(l)%32) ^ V
				Z = W ^ X
				aa = Y&z ^ int32(uint32(Z)>>(uint(k)%32))
				ab = aa ^ Y
				ac = aa<<(uint(k)%32) ^ Z
				ad = (int32(uint32(ab)>>(uint(j)%32)) ^ ac) & w
				*(*int32)(unsafe.Add(a, uint32(b))) = ad ^ ac
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad<<(uint(j)%32) ^ ab
			} else {
				g = 8
				c = d + g
				ae = 0
				af = *(*int32)(unsafe.Add(a, uint32(c)))
				ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
				n = 4
				ah = 252645135
				ai = (af ^ int32(uint32(ag)>>(uint(n)%32))) & ah
				aj = ai<<(uint(n)%32) ^ ag
				ak = 65535
				al = af ^ ai
				o = 16
				am = aj&ak ^ int32(uint32(al)>>(uint(o)%32))
				an = am ^ aj
				p = 2
				ao = am<<(uint(o)%32) ^ al
				ap = 858993459
				aq = (int32(uint32(an)>>(uint(p)%32)) ^ ao) & ap
				ar = aq ^ ao
				as = aq<<(uint(p)%32) ^ an
				at = 16711935
				au = (int32(uint32(ar)>>(uint(g)%32)) ^ as) & at
				av = au ^ as
				h = 1
				aw = au<<(uint(g)%32) ^ ar
				ax = 1431655765
				ay = (int32(uint32(av)>>(uint(h)%32)) ^ aw) & ax
				*(*int32)(unsafe.Add(a, uint32(c))) = ay ^ aw
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = ay<<(uint(h)%32) ^ av
				Fn17569(m, c, q, ae)
				a = m.M
				Fn17569(m, c, r, h)
				a = m.M
				Fn17569(m, c, s, ae)
				a = m.M
				az = *(*int32)(unsafe.Add(a, uint32(c)))
				aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
				aB = (az ^ int32(uint32(aA)>>(uint(h)%32))) & ax
				aC = aB ^ az
				aD = aB<<(uint(h)%32) ^ aA
				aE = (int32(uint32(aC)>>(uint(g)%32)) ^ aD) & at
				aF = aE ^ aD
				aG = aE<<(uint(g)%32) ^ aC
				aH = (int32(uint32(aF)>>(uint(p)%32)) ^ aG) & ap
				aI = aH<<(uint(p)%32) ^ aF
				aJ = aH ^ aG
				aK = aI&ak ^ int32(uint32(aJ)>>(uint(o)%32))
				aL = aK ^ aI
				aM = aK<<(uint(o)%32) ^ aJ
				aN = (int32(uint32(aL)>>(uint(n)%32)) ^ aM) & ah
				*(*int32)(unsafe.Add(a, uint32(c))) = aN ^ aM
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = aN<<(uint(n)%32) ^ aL
			}
			aS = *(*int64)(unsafe.Add(a, uint32(d)+8))
			*(*int64)(unsafe.Add(a, uint32(l1+i))) = aS
			m.G0 = d + 16
			aO = i + 8
			if uint32(aO) <= uint32(l3-8) {
				i = aO
				continue
			}
			break
			break
		}
	} else {
	}
	return 1
}
func Fn17982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, i, g, f, j, b, e, d int32
	var k, l, n, o, p, q, r, s int64
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if h != 0 {
		d = c
		goto a
	}
	if l1 != 64 {
		d = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	if i != 0 {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	if g == 0 {
		goto b
	}
	b = g
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l2)+48)) = b + 32
	k = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	e = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	p = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = s
	d = l2
a:
	return d
b:
	f = Fn15905(m, 64, 8981648, 1833)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+120)) = f
	if f == 0 {
		d = c
		goto a
	}
	b = f
	goto c
d:
	return 0
}
func Fn18570(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, k, c, e, l, n, f, o, d, g, p, q, h, r, s int32
	var t, i, u int32
	var v int64
	b = Fn15906(m, 12, 8984338, 163)
	a = m.M
	j = m.ExcPending
	if j != 0 {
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
	v = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = e + 1
	if 0 < e {
		goto b
	}
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8984338, 169, 8415867)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 786691, f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	i = 170
e:
	Fn15908(m, b, 8984338, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = g + 1
	if 0 < g {
		goto g
	}
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8984338, 175, 8415867)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 57, 786691, h, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15439(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 177
	goto e
f:
	return b
g:
	return b
}
func Fn18590(m *base.Module, l0 int32) {
	a := m.M
	var b, f, g, c, h, i, d, j, k, e, l, n, o, p, q, r int32
	var s, t, u int32
	if l0 != 0 {
		goto c
	}
d:
	return
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto e
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d != 0 {
		goto i
	}
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e != 0 {
		goto k
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	Fn15079(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Fn15565(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	Fn15908(m, s, 8990050, 1007)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.MemoryFill(m, l0, int32(0), int32(104))
	Fn15908(m, l0, 8990050, 1011)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15910(m, b, f, 8990050, 993)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto f
	}
a:
	return
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15910(m, c, h, 8990050, 996)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto h
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15910(m, d, j, 8990050, 999)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto j
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn15910(m, e, l, 8990050, 1002)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, e, l, h, n, o, p, q, r, s, f, t int32
	var g int32
	var i, u, v int64
	j = m.G0
	b = j - 80
	m.G0 = b
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	c = Fn15082(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	d = b + 32
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(d))) = 8774738
	e = b + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(e))) = i
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	u = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = v
	h = 0
	n = Fn15085(m, c, l0, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 1 {
		f = h
		goto b
	}
	p = Fn15090(m, c, l3, 64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 1 {
		f = h
		goto b
	}
	r = Fn15092(m, c, l1, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = base.B2i32(r == 1)
b:
	Fn15083(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = f
c:
	m.G0 = b + 80
	return g
d:
	g = 0
	goto c
a:
	return 0
e:
	g = 0
	goto c
}
func Fn18638(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var b, c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15554(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn15910(m, g, h, 8985757, 158)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15910(m, j, k, 8985757, 159)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15910(m, n, o, 8985757, 160)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn15910(m, q, r, 8985757, 161)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		b = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b
		*(*int64)(unsafe.Add(a, uint32(l0)+36)) = b
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b
		c = 4294967296
		*(*int64)(unsafe.Add(a, uint32(l0)+44)) = c
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int64)(unsafe.Add(a, uint32(l0)+52)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 32
		return
	}
a:
	return
}
func Fn18735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, i, d, j, k, l, n, o, p, q, r, s, t, e, u, f int32
	var v, w, g, x, h, y, z, A, B, b int32
	c = 0
	i = m.G0
	d = i - 16
	m.G0 = d
	if c <= l1 {
		goto c
	}
d:
	l = Fn15948(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		b = c
		goto a
	}
	o = Fn15951(m, l0, l2, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		b = c
		goto a
	}
	q = Fn15939(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		b = c
		goto a
	}
	s = Fn15949(m, l0, 4, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		b = c
		goto a
	}
	if l1 < 0 {
		goto e
	}
	e = d + 12
	if e == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	f = 1
g:
	if f == 0 {
		b = c
		goto a
	}
	v = Fn15939(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v == 0 {
		b = c
		goto a
	}
	g = d + 8
	if g == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	h = 1
i:
	if h == 0 {
		b = c
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y == z {
		b = 1
		goto a
	}
	A = Fn15949(m, l0, base.I64_extend_i32_u(l1|160), 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	b = base.B2i32(A != 0)
a:
	m.G0 = d + 16
	return b
c:
	if 30 < uint32(l1) {
		b = c
		goto a
	}
	j = Fn15948(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		b = c
		goto a
	}
	goto d
b:
	return 0
e:
	b = 1
	goto a
f:
	f = 0
	goto g
h:
	h = 0
	goto i
}
func Fn18743(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = l0 + 4
	Fn17138(m, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15910(m, e, f, 8985883, 367)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15910(m, h, i, 8985883, 368)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn15910(m, k, l, 8985883, 369)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn15910(m, o, p, 8985883, 370)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn15910(m, r, s, 8985883, 371)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Fn15910(m, u, v, 8985883, 372)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		base.MemoryFill(m, b, int32(0), int32(68))
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
		return
	}
a:
	return
}
func Fn18797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, z, c, A, B, n, C, D, o, E, d, F, p, j, g, G int32
	var f, q, r, s, H, I, k, l, t, u, v, w, x, h, i, J int32
	var K, y, L, N, O, e int32
	_ = F
	b = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	if l0 == b {
		e = b
		goto b
	}
	if l1 == 0 {
		e = b
		goto b
	}
	A = Fn17146(m, l1, l3, c+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		e = b
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = n + 1
	if base.B2i32(0 < n) == 0 {
		e = b
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn16445(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	o = c + 12
	if o != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d != 0 {
		goto h
	}
i:
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8981710, 167, 8474322)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	y = 0
	Fn15028(m, 57, 158, y, y)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = b
b:
	m.G0 = c + 16
	return e
a:
	return 0
f:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	goto g
j:
	N = Fn18805(m, l0, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = N
	goto b
h:
	F = 23346280
	if d == 0 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j != 0 {
		goto l
	}
	g = 1
m:
	G = *(*int32)(unsafe.Add(a, _consts[144]))
	if j != G {
		h = g
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = *(*int32)(unsafe.Add(a, _consts[145]))
	if q < f {
		h = g
		goto c
	}
	if j != 0 {
		goto n
	}
	r = -1
o:
	if f < q {
		goto e
	}
	if f <= 0 {
		goto p
	}
	s = f<<2 - 4
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, _consts[146]))
	k = s + H
	l = I + s
	t = f + 1
q:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(v) < uint32(u) {
		h = g
		goto c
	}
	if uint32(u) < uint32(v) {
		goto e
	}
	w = 4
	x = t - 1
	if 2 <= x {
		k = k - w
		l = l - w
		t = x
		goto q
	}
	i = 0
d:
	if 0 < i {
		goto j
	}
	goto i
k:
	if d != 0 {
		goto r
	}
	p = 1
s:
	i = p
	goto d
r:
	p = -1
	goto s
l:
	g = -1
	goto m
c:
	i = h
	goto d
n:
	r = 1
	goto o
e:
	h = r
	goto c
p:
	i = 0
	goto d
}
func Fn18841(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	_ = f
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = d
c:
	if l1&7 != 0 {
		goto d
	}
e:
	return 0
b:
	c = 0
	goto c
d:
	b = Fn15906(m, 60, 8977656, 458)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 962072676352
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 12884901887
	h = Fn18842(m, b, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn15908(m, j, 8977656, 713)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn15908(m, l, 8977656, 714)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn15910(m, o, p, 8977656, 715)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15908(m, b, 8977656, 716)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto e
	}
a:
	return 0
f:
	f = Fn18842(m, 0, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
g:
	return b
}
func Fn18859(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, r, b, s, g, k, h, l, t, n, o, i, u, v, c, d int32
	var w, x, y, z, A, B, C, D, E, p, q, F, e, G, H, f int32
	j = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if l0 == j {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = s
g:
	if l1 == 0 {
		goto b
	}
	if l1 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		goto d
	}
	h = l1
	l = k
h:
	t = Fn28015(m, 8490193, l)
	a = m.M
	if t == 0 {
		goto i
	}
	n = h + 20
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o != 0 {
		h = n
		l = o
		goto h
	}
d:
	i = 0
j:
	if i == 0 {
		goto b
	}
	u = Fn16001(m, i, b+12, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if u == 0 {
		e = c
		goto e
	}
	if c == 0 {
		e = c
		goto e
	}
	d = 0
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = Fn14731(m, w, d, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		f = d
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z)+44))
	B = Fn15822(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn15822(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if B != D {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = q + 1
	if base.B2i32(0 < q) == 0 {
		f = d
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = F
e:
	if e != 0 {
		f = e
		goto c
	}
b:
	G = Fn14850(m, g, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = G
c:
	m.G0 = b + 16
	return f
f:
	g = 0
	goto g
i:
	i = h
	goto j
a:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto b
}
func Fn19061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, l, n, g, c, o, i, p, q, j, r, s, d, t, u, k int32
	var h, v, w, x, y, e, z, f, A int32
	var B, C, D, E int64
	b = 0
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < b {
		goto e
	}
	g = l0 + 48
	if l1&131 == 0 {
		f = b
		goto b
	}
	if l0 == 0 {
		f = b
		goto b
	}
	c = Fn15956(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		f = b
		goto b
	}
	i = 1
	if l1&128 == 0 {
		d = i
		goto d
	}
	if g == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	q = *(*int32)(unsafe.Add(a, _consts[147]))
	B = *(*int64)(unsafe.Add(a, uint32(g)))
	C = *(*int64)(unsafe.Add(a, _consts[148]))
	D = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	E = *(*int64)(unsafe.Add(a, _consts[149]))
	j = base.B2i32(base.I64_extend_i32_u(p^q)|(B^C|(D^E)) == 0)
g:
	if j != 0 {
		d = i
		goto d
	}
	r = Fn16425(m, g, c, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = base.B2i32(r != 0)
d:
	if l1&3 != 0 {
		goto h
	}
	k = d
i:
	if k == 0 {
		e = b
		goto c
	}
	h = Fn15966(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if h == 0 {
		e = b
		goto c
	}
	w = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, h, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn16015(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = w
c:
	Fn15957(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = e
b:
	A = m.G0
	m.G0 = A + 32
	return f
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	j = 1
	goto g
h:
	if d == 0 {
		e = b
		goto c
	}
	t = Fn16424(m, l0, c, 0, l1&1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = base.B2i32(t != 0)
	goto i
}
func Fn19150(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, o, b, i, c, f, g, j, p, k, d, l, n, q, r, s int32
	var t, u, h int32
	e = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	if l0 == e {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		goto a
	}
	c = l0
	f = i
	g = e
	j = e
d:
	p = Fn28015(m, 8774738, f)
	a = m.M
	if p != 0 {
		goto e
	}
	if g != 0 {
		goto f
	}
	k = c
	d = c
g:
	l = c + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		c = l
		f = n
		g = k
		j = d
		goto d
	}
	if d == 0 {
		goto a
	}
	q = Fn15981(m, d, 16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		goto a
	}
	h = 0
c:
	m.G0 = b + 16
	return h
f:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn15027(m, 8965336, 38, 8615248)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn15028(m, 57, 252, 8909657, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	h = 0
	goto c
a:
	h = 1
	goto c
e:
	k = g
	d = j
	goto g
b:
	return 0
}
func Fn19184(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, o, b, i, c, f, g, j, p, k, d, l, n, q, r, s int32
	var t, u, h int32
	e = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	if l0 == e {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		goto a
	}
	c = l0
	f = i
	g = e
	j = e
d:
	p = Fn28015(m, 8774738, f)
	a = m.M
	if p != 0 {
		goto e
	}
	if g != 0 {
		goto f
	}
	k = c
	d = c
g:
	l = c + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		c = l
		f = n
		g = k
		j = d
		goto d
	}
	if d == 0 {
		goto a
	}
	q = Fn15981(m, d, 16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		goto a
	}
	h = 0
c:
	m.G0 = b + 16
	return h
f:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn15027(m, 8965426, 38, 8615349)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn15028(m, 57, 252, 8909657, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	h = 0
	goto c
a:
	h = 1
	goto c
e:
	k = g
	d = j
	goto g
b:
	return 0
}
func Fn19187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b int64
	var e, f, g, c int32
	d = *(*int64)(unsafe.Add(a, uint32(l1)))
	b = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if l3 != 0 {
		e = l3
	} else {
		e = 4
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	if l2 != 0 {
		f = l2
	} else {
		f = 2
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g != 0 {
		c = g
	} else {
		c = 16
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d ^ 8317987319222330741
	if c == 16 {
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b ^ 7237128888997146499
	} else {
	}
	return 1
}
func Fn19198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var g, k, c, h, i, e, b, d, l, n, o, p, q, r, s, j int32
	var t, f int32
	g = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	h = int32(uint32(l2+7) >> 3)
	if uint32(l3) < uint32(h) {
		goto c
	}
	i = l3
d:
	if l2 < 0 {
		goto e
	}
	e = i
f:
	if uint32(e) < uint32(l4) {
		goto g
	}
	b = l4
h:
	d = Fn15905(m, b, 8985154, 161)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		f = g
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	o = Fn19199(m, l0, d, b, n, l5, c+12, 4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	f = b
b:
	m.G0 = c + 16
	return f
c:
	i = h
	goto d
e:
	e = l3
	goto f
g:
	b = e
	goto h
a:
	return 0
i:
	Fn15915(m, d, b, 8985154, 177)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8985154, 178, 8934194)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 191, j, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = g
	goto b
}
func Fn19369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, g, b, h, i, j, k, l, n, o, p, e, f, q, r, s int32
	var t, u, v, w, c int32
	d = 0
	g = m.G0
	b = g - 80
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 16384 {
		goto c
	}
	v = Fn19370(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = v
a:
	m.G0 = b + 80
	return c
c:
	if l1 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	o = Fn15090(m, n, l4, l5)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o <= 0 {
		c = d
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if f == e {
		c = d
		goto a
	}
	q = Fn15092(m, f, b+16, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		c = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = Fn19370(m, l0, l1, l2, l3, b+16, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	c = t
	goto a
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if i == 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = Fn14808(m, j)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		c = 1
		goto a
	}
b:
	return 0
}
func Fn19372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, j, b, k, c, f, l, n, o, p, q, r, s, t, g, h int32
	var u, v, w, d int32
	var i, x, y int64
	e = 0
	j = m.G0
	b = j - 80
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k == 32768 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if l4 != g {
		goto d
	}
	h = 0
e:
	if h != 0 {
		d = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = Fn14906(m, l3, l4, l1, l2, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	d = v
a:
	m.G0 = b + 80
	return d
c:
	c = b + 32
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(c))) = 8804236
	f = b + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(f))) = i
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	x = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = y
	n = Fn19373(m, l0, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		d = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	q = Fn15090(m, p, l3, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q <= 0 {
		d = e
		goto a
	}
	s = Fn19374(m, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		d = s
		goto a
	}
b:
	return 0
d:
	h = g
	goto e
}
func Fn19467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, k, l, f, n, o, p, q, c, g, r, s, t, h, i int32
	var u, v, w, x, y, j, z, A, B, C, d int32
	b = 0
	if l0 == b {
		d = b
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2|e == 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	c = e
e:
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g != 0 {
		goto f
	}
	h = 0
	i = c
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(i)+24))
	w = Fn17143(m, u, h, l1, v, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		d = b
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(j)+8))
	A = *(*int32)(unsafe.Add(a, uint32(j)+12))
	B = Fn15557(m, y, z, A, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = base.B2i32(B != 0)
b:
	return d
c:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8984768, 140, 8474257)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 114, f, f)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
d:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = o + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn18937(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	c = l2
	goto e
f:
	r = Fn15175(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = r
	i = t
	goto g
}
func Fn19529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, k, h, i, j, d, l, n, o, p, q, r, s, e, f, t int32
	var u, g, v, b int32
	c = 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	switch k - 3 {
	case 0:
		goto e
	default:
		b = c
	case 2:
		goto f
	case 3:
		goto g
	}
a:
	return b
c:
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	Fn15027(m, 8984821, f, 8765044)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	g = 0
	Fn15028(m, 57, e, g, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	b = g
	goto a
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if l == -1 {
		b = c
		goto a
	}
	if l1 != 0 {
		goto h
	}
i:
	if l2 == 0 {
		b = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	r = Fn15168(m, q, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		b = c
		goto a
	}
j:
	e = 174
	f = 203
	goto c
f:
	switch l3 - 672 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
	if l3 != 64 {
		goto n
	}
	j = 51
o:
	d = j
d:
	if d != -1 {
		b = c
		goto a
	}
	e = 170
	f = 194
	goto c
e:
	h = 168
	i = 188
	if l1 != 0 {
		e = h
		f = i
		goto c
	}
	if l3 != 0 {
		e = h
		f = i
		goto c
	}
	b = c
	goto a
m:
	d = 53
	goto d
l:
	d = 54
	goto d
k:
	d = 52
	goto d
n:
	j = -1
	goto o
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = Fn15168(m, n, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		goto j
	}
	goto i
b:
	return 0
}
func Fn19536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, k, l, n, o, p, f, q, r, s, c, t, u, g, d, v int32
	var h, w, x, y, z, i, A, j, b int32
	e = 0
	k = Fn19506(m, l0, l1, 13695, l2, l4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		b = e
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if n == 6 {
		goto d
	}
	r = Fn19528(m, l0, l3, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		b = e
		goto b
	}
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = c
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	u = t&252 | c
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(u)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g != 0 {
		h = g
		goto c
	}
	d = Fn15082(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	if d != 0 {
		h = d
		goto c
	}
	i = 0
e:
	Fn15083(m, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	b = j
b:
	return b
a:
	return 0
d:
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8984821, 1913, 8473800)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 178, f, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = Fn15085(m, h, w, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		b = c
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = z
	goto e
}
func Fn19645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, i, c, j, k, l, n, o, p, q, r, s, e, t, u, v int32
	var f, g, w, x, y, z, h, d int32
	b = 0
	i = m.G0
	c = i - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	if l0 == b {
		d = b
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if j == 0 {
		d = b
		goto a
	}
	if l1 == 0 {
		goto c
	}
	o = Fn19644(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		d = b
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	r = Fn15092(m, q, c+16, c+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		d = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = Fn14808(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if uint32(l3) < uint32(u) {
		d = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if e != f {
		goto d
	}
	g = 0
e:
	if g != 0 {
		d = b
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = Fn19634(m, c+16, e, l1, c+92, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x <= 0 {
		d = b
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+92))
	h = z
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	d = 1
a:
	m.G0 = c + 96
	return d
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn14808(m, k)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		h = l
		goto f
	}
b:
	return 0
d:
	g = f
	goto e
}
func Fn19680(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(c)
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = 8
	e = int32(uint32(d) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(e)
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(f)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(g)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(h)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = int32(uint32(i) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(j)
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(k)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(l)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(n)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = int32(uint32(o) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(p)
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = int32(uint32(t) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(u)
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(v)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(w)
	return
}
func Fn19701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, f, aO, N, d, x, y, z, O, aP, A, b, aQ, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, B, C, ab, ac, ad, k, D int32
	var l, ae, af, n, o, g, h, E, aR, aS, aT, p, ag, ah, ai, aU int32
	var aj, aV, ak, aW, aX, aY, aZ, q, al, am, an, ao, ap, r, e, aq int32
	var a0, F, c, a1, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, G, H, aE, aF, aG, s, I, t, aH, aI, u, v, i, j, J int32
	var a2, a3, a4, w, K, aJ, aK, a5, aL, a6, aM, a7, a8, a9, ba, L int32
	var bb int32
	aN = m.G0
	f = aN - 16
	m.G0 = f
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aO
	N = l0 + 128
	if 1073741824 <= uint32(l3) {
		d = l0 + 32
		x = l1
		y = l2
		z = l3
		for {
			O = f + 12
			aP = m.G0
			A = 16
			b = aP - A
			m.G0 = b
			aQ = *(*int32)(unsafe.Add(a, uint32(O)))
			P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
			*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(P)
			Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
			*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(Q)
			R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
			*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(R)
			S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
			*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(S)
			T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
			*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(T)
			U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
			*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(U)
			V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
			*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(V)
			W = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(W)
			X = 24
			Y = 8
			Z = P | (R<<(uint(A)%32) | S<<(uint(X)%32) | Q<<(uint(Y)%32))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
			aa = T | (V<<(uint(A)%32) | W<<(uint(X)%32) | U<<(uint(Y)%32))
			*(*int32)(unsafe.Add(a, uint32(b))) = aa
			B = y
			C = x
			ab = 1073741824
			ac = Z
			ad = aa
			k = aQ & 7
			D = 0
			for {
				if k == 0 {
					Fn19694(m, b, N)
					a = m.M
					l = *(*int32)(unsafe.Add(a, uint32(b)))
					ae = 16
					af = -16711936
					n = 8
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32((l^base.I32_rotr(l, ae))&af)>>(uint(n)%32)) ^ base.I32_rotr(l, n)
					o = *(*int32)(unsafe.Add(a, uint32(b)+4))
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32((o^base.I32_rotr(o, ae))&af)>>(uint(n)%32)) ^ base.I32_rotr(o, n)
					g = o
					h = l
					E = D + 1
				} else {
					g = ac
					h = ad
					E = D
				}
				aR = int32(*(*uint8)(unsafe.Add(a, uint32(b+8+k))))
				aS = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
				aT = aR ^ aS
				*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aT)
				p = 1
				ag = (k + p) & 7
				ah = ab - p
				if ah != 0 {
					B = B + p
					C = C + p
					ab = ah
					ac = g
					ad = h
					k = ag
					D = E
					continue
				}
				break
				break
			}
			if E == 0 {
			} else {
				*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(g)
				*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(h)
				ai = 8
				aU = int32(uint32(g) >> (uint(ai) % 32))
				*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(aU)
				aj = 16
				aV = int32(uint32(g) >> (uint(aj) % 32))
				*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(aV)
				ak = 24
				aW = int32(uint32(g) >> (uint(ak) % 32))
				*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(aW)
				aX = int32(uint32(h) >> (uint(ai) % 32))
				*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(aX)
				aY = int32(uint32(h) >> (uint(aj) % 32))
				*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(aY)
				aZ = int32(uint32(h) >> (uint(ak) % 32))
				*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aZ)
			}
			*(*int32)(unsafe.Add(a, uint32(O))) = ag
			m.G0 = b + 16
			q = 1073741824
			al = x + q
			am = y + q
			an = z - q
			if z < q {
				x = al
				y = am
				z = an
				continue
			}
			break
			break
		}
		ao = al
		ap = am
		r = an
	} else {
		ao = l1
		ap = l2
		r = l3
	}
	if r != 0 {
		e = l0 + 32
		aq = f + 12
		a0 = m.G0
		F = 16
		c = a0 - F
		m.G0 = c
		a1 = *(*int32)(unsafe.Add(a, uint32(aq)))
		ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
		*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(ar)
		as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
		*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(as)
		at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
		*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(at)
		au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
		*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(au)
		av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
		*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(av)
		aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
		*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(aw)
		ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
		*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(ax)
		ay = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ay)
		az = 24
		aA = 8
		aB = ar | (at<<(uint(F)%32) | au<<(uint(az)%32) | as<<(uint(aA)%32))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = aB
		aC = av | (ax<<(uint(F)%32) | ay<<(uint(az)%32) | aw<<(uint(aA)%32))
		*(*int32)(unsafe.Add(a, uint32(c))) = aC
		aD = a1 & 7
		if r == 0 {
			L = aD
		} else {
			G = ap
			H = ao
			aE = r
			aF = aB
			aG = aC
			s = aD
			I = 0
			for {
				if s == 0 {
					Fn19694(m, c, N)
					a = m.M
					t = *(*int32)(unsafe.Add(a, uint32(c)))
					aH = 16
					aI = -16711936
					u = 8
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = int32(uint32((t^base.I32_rotr(t, aH))&aI)>>(uint(u)%32)) ^ base.I32_rotr(t, u)
					v = *(*int32)(unsafe.Add(a, uint32(c)+4))
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = int32(uint32((v^base.I32_rotr(v, aH))&aI)>>(uint(u)%32)) ^ base.I32_rotr(v, u)
					i = v
					j = t
					J = I + 1
				} else {
					i = aF
					j = aG
					J = I
				}
				a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+s))))
				a3 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
				a4 = a2 ^ a3
				*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(a4)
				w = 1
				K = (s + w) & 7
				aJ = aE - w
				if aJ != 0 {
					G = G + w
					H = H + w
					aE = aJ
					aF = i
					aG = j
					s = K
					I = J
					continue
				}
				break
				break
			}
			if J == 0 {
				L = K
			} else {
				*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(i)
				*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(j)
				aK = 8
				a5 = int32(uint32(i) >> (uint(aK) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(a5)
				aL = 16
				a6 = int32(uint32(i) >> (uint(aL) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(a6)
				aM = 24
				a7 = int32(uint32(i) >> (uint(aM) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(a7)
				a8 = int32(uint32(j) >> (uint(aK) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(a8)
				a9 = int32(uint32(j) >> (uint(aL) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(a9)
				ba = int32(uint32(j) >> (uint(aM) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ba)
				L = K
			}
		}
		*(*int32)(unsafe.Add(a, uint32(aq))) = L
		m.G0 = c + 16
	} else {
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bb
	m.G0 = f + 16
	return 1
}
func Fn19716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, f, aO, N, d, x, y, z, O, aP, A, b, aQ, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, B, C, ab, ac, ad, k, D int32
	var l, ae, af, n, o, g, h, E, aR, aS, aT, p, ag, ah, ai, aU int32
	var aj, aV, ak, aW, aX, aY, aZ, q, al, am, an, ao, ap, r, e, aq int32
	var a0, F, c, a1, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, G, H, aE, aF, aG, s, I, t, aH, aI, u, v, i, j, J int32
	var a2, a3, a4, w, K, aJ, aK, a5, aL, a6, aM, a7, a8, a9, ba, L int32
	var bb int32
	aN = m.G0
	f = aN - 16
	m.G0 = f
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aO
	N = l0 + 128
	if 1073741824 <= uint32(l3) {
		d = l0 + 32
		x = l1
		y = l2
		z = l3
		for {
			O = f + 12
			aP = m.G0
			A = 16
			b = aP - A
			m.G0 = b
			aQ = *(*int32)(unsafe.Add(a, uint32(O)))
			P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
			*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(P)
			Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
			*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(Q)
			R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
			*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(R)
			S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
			*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(S)
			T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
			*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(T)
			U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
			*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(U)
			V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
			*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(V)
			W = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(W)
			X = 24
			Y = 8
			Z = P | (R<<(uint(A)%32) | S<<(uint(X)%32) | Q<<(uint(Y)%32))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
			aa = T | (V<<(uint(A)%32) | W<<(uint(X)%32) | U<<(uint(Y)%32))
			*(*int32)(unsafe.Add(a, uint32(b))) = aa
			B = y
			C = x
			ab = 1073741824
			ac = Z
			ad = aa
			k = aQ & 7
			D = 0
			for {
				if k == 0 {
					Fn19709(m, b, N)
					a = m.M
					l = *(*int32)(unsafe.Add(a, uint32(b)))
					ae = 16
					af = -16711936
					n = 8
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32((l^base.I32_rotr(l, ae))&af)>>(uint(n)%32)) ^ base.I32_rotr(l, n)
					o = *(*int32)(unsafe.Add(a, uint32(b)+4))
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32((o^base.I32_rotr(o, ae))&af)>>(uint(n)%32)) ^ base.I32_rotr(o, n)
					g = o
					h = l
					E = D + 1
				} else {
					g = ac
					h = ad
					E = D
				}
				aR = int32(*(*uint8)(unsafe.Add(a, uint32(b+8+k))))
				aS = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
				aT = aR ^ aS
				*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aT)
				p = 1
				ag = (k + p) & 7
				ah = ab - p
				if ah != 0 {
					B = B + p
					C = C + p
					ab = ah
					ac = g
					ad = h
					k = ag
					D = E
					continue
				}
				break
				break
			}
			if E == 0 {
			} else {
				*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(g)
				*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(h)
				ai = 8
				aU = int32(uint32(g) >> (uint(ai) % 32))
				*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(aU)
				aj = 16
				aV = int32(uint32(g) >> (uint(aj) % 32))
				*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(aV)
				ak = 24
				aW = int32(uint32(g) >> (uint(ak) % 32))
				*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(aW)
				aX = int32(uint32(h) >> (uint(ai) % 32))
				*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(aX)
				aY = int32(uint32(h) >> (uint(aj) % 32))
				*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(aY)
				aZ = int32(uint32(h) >> (uint(ak) % 32))
				*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aZ)
			}
			*(*int32)(unsafe.Add(a, uint32(O))) = ag
			m.G0 = b + 16
			q = 1073741824
			al = x + q
			am = y + q
			an = z - q
			if z < q {
				x = al
				y = am
				z = an
				continue
			}
			break
			break
		}
		ao = al
		ap = am
		r = an
	} else {
		ao = l1
		ap = l2
		r = l3
	}
	if r != 0 {
		e = l0 + 32
		aq = f + 12
		a0 = m.G0
		F = 16
		c = a0 - F
		m.G0 = c
		a1 = *(*int32)(unsafe.Add(a, uint32(aq)))
		ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
		*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(ar)
		as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
		*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(as)
		at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
		*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(at)
		au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
		*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(au)
		av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
		*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(av)
		aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
		*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(aw)
		ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
		*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(ax)
		ay = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ay)
		az = 24
		aA = 8
		aB = ar | (at<<(uint(F)%32) | au<<(uint(az)%32) | as<<(uint(aA)%32))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = aB
		aC = av | (ax<<(uint(F)%32) | ay<<(uint(az)%32) | aw<<(uint(aA)%32))
		*(*int32)(unsafe.Add(a, uint32(c))) = aC
		aD = a1 & 7
		if r == 0 {
			L = aD
		} else {
			G = ap
			H = ao
			aE = r
			aF = aB
			aG = aC
			s = aD
			I = 0
			for {
				if s == 0 {
					Fn19709(m, c, N)
					a = m.M
					t = *(*int32)(unsafe.Add(a, uint32(c)))
					aH = 16
					aI = -16711936
					u = 8
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = int32(uint32((t^base.I32_rotr(t, aH))&aI)>>(uint(u)%32)) ^ base.I32_rotr(t, u)
					v = *(*int32)(unsafe.Add(a, uint32(c)+4))
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = int32(uint32((v^base.I32_rotr(v, aH))&aI)>>(uint(u)%32)) ^ base.I32_rotr(v, u)
					i = v
					j = t
					J = I + 1
				} else {
					i = aF
					j = aG
					J = I
				}
				a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+s))))
				a3 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
				a4 = a2 ^ a3
				*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(a4)
				w = 1
				K = (s + w) & 7
				aJ = aE - w
				if aJ != 0 {
					G = G + w
					H = H + w
					aE = aJ
					aF = i
					aG = j
					s = K
					I = J
					continue
				}
				break
				break
			}
			if J == 0 {
				L = K
			} else {
				*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(i)
				*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(j)
				aK = 8
				a5 = int32(uint32(i) >> (uint(aK) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(a5)
				aL = 16
				a6 = int32(uint32(i) >> (uint(aL) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(a6)
				aM = 24
				a7 = int32(uint32(i) >> (uint(aM) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(a7)
				a8 = int32(uint32(j) >> (uint(aK) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(a8)
				a9 = int32(uint32(j) >> (uint(aL) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(a9)
				ba = int32(uint32(j) >> (uint(aM) % 32))
				*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ba)
				L = K
			}
		}
		*(*int32)(unsafe.Add(a, uint32(aq))) = L
		m.G0 = c + 16
	} else {
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bb
	m.G0 = f + 16
	return 1
}
func Fn19740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, h, d, e, f, b, q, i, j, k, l, n, o, g, r, p int32
	var s int32
	c = l0 + 128
	h = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if h == 0 {
		if 1073741824 <= uint32(l3) {
			d = l1
			e = l2
			f = l3
			for {
				b = 1073741824
				q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
				i = 1
				Fn17572(m, e, d, b, c, l0+32, int32(uint32(q)>>(uint(i)%32))&i)
				a = m.M
				j = d + b
				k = e + b
				l = f - b
				if f < b {
					d = j
					e = k
					f = l
					continue
				}
				break
				break
			}
			n = j
			o = k
			g = l
		} else {
			n = l1
			o = l2
			g = l3
		}
		if g != 0 {
			r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			p = 1
			Fn17572(m, o, n, g, c, l0+32, int32(uint32(r)>>(uint(p)%32))&p)
			a = m.M
		} else {
		}
		return 1
	}
	m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32))(m, l2, l1, l3, c, l0+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		return 0
	}
	return 1
}
func Fn19741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, f, aE, G, d, n, o, p, H, aF, q, b, aG, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, r, s, V, g, t, W, X int32
	var Y, Z, aa, u, v, w, aH, aI, aJ, h, ab, ac, i, ad, ae, af int32
	var ag, ah, j, e, ai, aK, x, c, aL, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, y, z, aw, k, A, ax, ay, az, aA, aB int32
	var B, C, D, aM, aN, aO, l, E, aC, F, aP int32
	aD = m.G0
	f = aD - 16
	m.G0 = f
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aE
	G = l0 + 128
	if 1073741824 <= uint32(l3) {
		d = l0 + 32
		n = l1
		o = l2
		p = l3
		for {
			H = f + 12
			aF = m.G0
			q = 16
			b = aF - q
			m.G0 = b
			aG = *(*int32)(unsafe.Add(a, uint32(H)))
			I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
			*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(I)
			J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
			*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(J)
			K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
			*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(K)
			L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
			*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(L)
			N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
			*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(N)
			O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
			*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(O)
			P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
			*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(P)
			Q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(Q)
			R = 8
			S = 24
			T = L | K<<(uint(R)%32) | J<<(uint(q)%32) | I<<(uint(S)%32)
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
			U = Q | P<<(uint(R)%32) | O<<(uint(q)%32) | N<<(uint(S)%32)
			*(*int32)(unsafe.Add(a, uint32(b))) = U
			r = o
			s = n
			V = 1073741824
			g = aG & 7
			t = 0
			W = T
			X = U
			for {
				if g == 0 {
					Y = 1
					Fn17568(m, b, G, Y)
					a = m.M
					Z = *(*int32)(unsafe.Add(a, uint32(b)))
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
					aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
					u = t + Y
					v = aa
					w = Z
				} else {
					u = t
					v = W
					w = X
				}
				aH = int32(*(*uint8)(unsafe.Add(a, uint32(b+8+g))))
				aI = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
				aJ = aH ^ aI
				*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aJ)
				h = 1
				ab = (g + h) & 7
				ac = V - h
				if ac != 0 {
					r = r + h
					s = s + h
					V = ac
					g = ab
					t = u
					W = v
					X = w
					continue
				}
				break
				break
			}
			if u == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
				*(*int32)(unsafe.Add(a, uint32(d))) = w
			}
			*(*int32)(unsafe.Add(a, uint32(H))) = ab
			m.G0 = b + 16
			i = 1073741824
			ad = n + i
			ae = o + i
			af = p - i
			if p < i {
				n = ad
				o = ae
				p = af
				continue
			}
			break
			break
		}
		ag = ad
		ah = ae
		j = af
	} else {
		ag = l1
		ah = l2
		j = l3
	}
	if j != 0 {
		e = l0 + 32
		ai = f + 12
		aK = m.G0
		x = 16
		c = aK - x
		m.G0 = c
		aL = *(*int32)(unsafe.Add(a, uint32(ai)))
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
		*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(aj)
		ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
		*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(ak)
		al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
		*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(al)
		am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
		*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(am)
		an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
		*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(an)
		ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
		*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(ao)
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
		*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(ap)
		aq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aq)
		ar = 8
		as = 24
		at = am | al<<(uint(ar)%32) | ak<<(uint(x)%32) | aj<<(uint(as)%32)
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = at
		au = aq | ap<<(uint(ar)%32) | ao<<(uint(x)%32) | an<<(uint(as)%32)
		*(*int32)(unsafe.Add(a, uint32(c))) = au
		av = aL & 7
		if j == 0 {
			F = av
		} else {
			y = ah
			z = ag
			aw = j
			k = av
			A = 0
			ax = at
			ay = au
			for {
				if k == 0 {
					az = 1
					Fn17568(m, c, G, az)
					a = m.M
					aA = *(*int32)(unsafe.Add(a, uint32(c)))
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = aA
					aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = aB
					B = A + az
					C = aB
					D = aA
				} else {
					B = A
					C = ax
					D = ay
				}
				aM = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+k))))
				aN = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
				aO = aM ^ aN
				*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aO)
				l = 1
				E = (k + l) & 7
				aC = aw - l
				if aC != 0 {
					y = y + l
					z = z + l
					aw = aC
					k = E
					A = B
					ax = C
					ay = D
					continue
				}
				break
				break
			}
			if B == 0 {
				F = E
			} else {
				*(*int32)(unsafe.Add(a, uint32(e)+4)) = C
				*(*int32)(unsafe.Add(a, uint32(e))) = D
				F = E
			}
		}
		*(*int32)(unsafe.Add(a, uint32(ai))) = F
		m.G0 = c + 16
	} else {
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aP
	m.G0 = f + 16
	return 1
}
func Fn19765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, f, aR, N, d, y, z, A, O, aS, b, P, Q, R, S, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, B, C, ad, ae, af, k, D int32
	var l, ag, ah, n, o, g, h, E, aT, aU, aV, p, F, ai, aj, aW int32
	var ak, aX, al, aY, aZ, a0, a1, G, q, am, an, ao, ap, aq, r, e int32
	var ar, a2, c, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, H, I, aH, aI, aJ, s, J, t, aK, aL, u, v, i, j int32
	var K, a3, a4, a5, w, L, aM, aN, a6, aO, a7, aP, a8, a9, ba, bb int32
	var x, bc int32
	aQ = m.G0
	f = aQ - 16
	m.G0 = f
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aR
	N = l0 + 128
	if 1073741824 <= uint32(l3) {
		d = l0 + 32
		y = l1
		z = l2
		A = l3
		for {
			O = f + 12
			aS = m.G0
			b = aS - 16
			m.G0 = b
			P = *(*int32)(unsafe.Add(a, uint32(O)))
			if P < 0 {
				G = -1
			} else {
				Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
				*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(Q)
				R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
				*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(R)
				S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
				*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(S)
				T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
				*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(T)
				U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
				*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(U)
				V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
				*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(V)
				W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
				*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(W)
				X = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
				*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(X)
				Y = 16
				Z = 24
				aa = 8
				ab = Q | (S<<(uint(Y)%32) | T<<(uint(Z)%32) | R<<(uint(aa)%32))
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
				ac = U | (W<<(uint(Y)%32) | X<<(uint(Z)%32) | V<<(uint(aa)%32))
				*(*int32)(unsafe.Add(a, uint32(b))) = ac
				B = z
				C = y
				ad = 1073741824
				ae = ab
				af = ac
				k = P & 7
				D = 0
				for {
					if k == 0 {
						Fn19761(m, b, N)
						a = m.M
						l = *(*int32)(unsafe.Add(a, uint32(b)))
						ag = 16
						ah = -16711936
						n = 8
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32((l^base.I32_rotr(l, ag))&ah)>>(uint(n)%32)) ^ base.I32_rotr(l, n)
						o = *(*int32)(unsafe.Add(a, uint32(b)+4))
						*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32((o^base.I32_rotr(o, ag))&ah)>>(uint(n)%32)) ^ base.I32_rotr(o, n)
						g = o
						h = l
						E = D + 1
					} else {
						g = ae
						h = af
						E = D
					}
					aT = int32(*(*uint8)(unsafe.Add(a, uint32(b+8+k))))
					aU = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
					aV = aT ^ aU
					*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aV)
					p = 1
					F = (k + p) & 7
					ai = ad - p
					if ai != 0 {
						B = B + p
						C = C + p
						ad = ai
						ae = g
						af = h
						k = F
						D = E
						continue
					}
					break
					break
				}
				if E == 0 {
					G = F
				} else {
					*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(g)
					*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(h)
					aj = 8
					aW = int32(uint32(g) >> (uint(aj) % 32))
					*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(aW)
					ak = 16
					aX = int32(uint32(g) >> (uint(ak) % 32))
					*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(aX)
					al = 24
					aY = int32(uint32(g) >> (uint(al) % 32))
					*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(aY)
					aZ = int32(uint32(h) >> (uint(aj) % 32))
					*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(aZ)
					a0 = int32(uint32(h) >> (uint(ak) % 32))
					*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(a0)
					a1 = int32(uint32(h) >> (uint(al) % 32))
					*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(a1)
					G = F
				}
			}
			*(*int32)(unsafe.Add(a, uint32(O))) = G
			m.G0 = b + 16
			q = 1073741824
			am = y + q
			an = z + q
			ao = A - q
			if A < q {
				y = am
				z = an
				A = ao
				continue
			}
			break
			break
		}
		ap = am
		aq = an
		r = ao
	} else {
		ap = l1
		aq = l2
		r = l3
	}
	if r != 0 {
		e = l0 + 32
		ar = f + 12
		a2 = m.G0
		c = a2 - 16
		m.G0 = c
		as = *(*int32)(unsafe.Add(a, uint32(ar)))
		if as < 0 {
			x = -1
		} else {
			at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
			*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(at)
			au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
			*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(au)
			av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
			*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(av)
			aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
			*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aw)
			ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
			*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(ax)
			ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
			*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(ay)
			az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
			*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(az)
			aA = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
			*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aA)
			aB = 16
			aC = 24
			aD = 8
			aE = at | (av<<(uint(aB)%32) | aw<<(uint(aC)%32) | au<<(uint(aD)%32))
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = aE
			aF = ax | (az<<(uint(aB)%32) | aA<<(uint(aC)%32) | ay<<(uint(aD)%32))
			*(*int32)(unsafe.Add(a, uint32(c))) = aF
			aG = as & 7
			if r == 0 {
				x = aG
			} else {
				H = aq
				I = ap
				aH = r
				aI = aE
				aJ = aF
				s = aG
				J = 0
				for {
					if s == 0 {
						Fn19761(m, c, N)
						a = m.M
						t = *(*int32)(unsafe.Add(a, uint32(c)))
						aK = 16
						aL = -16711936
						u = 8
						*(*int32)(unsafe.Add(a, uint32(c)+8)) = int32(uint32((t^base.I32_rotr(t, aK))&aL)>>(uint(u)%32)) ^ base.I32_rotr(t, u)
						v = *(*int32)(unsafe.Add(a, uint32(c)+4))
						*(*int32)(unsafe.Add(a, uint32(c)+12)) = int32(uint32((v^base.I32_rotr(v, aK))&aL)>>(uint(u)%32)) ^ base.I32_rotr(v, u)
						i = v
						j = t
						K = J + 1
					} else {
						i = aI
						j = aJ
						K = J
					}
					a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+s))))
					a4 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
					a5 = a3 ^ a4
					*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(a5)
					w = 1
					L = (s + w) & 7
					aM = aH - w
					if aM != 0 {
						H = H + w
						I = I + w
						aH = aM
						aI = i
						aJ = j
						s = L
						J = K
						continue
					}
					break
					break
				}
				if K == 0 {
					x = L
				} else {
					*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(i)
					*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(j)
					aN = 8
					a6 = int32(uint32(i) >> (uint(aN) % 32))
					*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(a6)
					aO = 16
					a7 = int32(uint32(i) >> (uint(aO) % 32))
					*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(a7)
					aP = 24
					a8 = int32(uint32(i) >> (uint(aP) % 32))
					*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(a8)
					a9 = int32(uint32(j) >> (uint(aN) % 32))
					*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(a9)
					ba = int32(uint32(j) >> (uint(aO) % 32))
					*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(ba)
					bb = int32(uint32(j) >> (uint(aP) % 32))
					*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bb)
					x = L
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(ar))) = x
		m.G0 = c + 16
	} else {
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bc
	m.G0 = f + 16
	return 1
}
func Fn19791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, f, aC, G, d, n, o, p, H, aD, q, b, aE, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, r, s, V, g, t, W, X int32
	var Y, Z, u, v, w, aF, aG, aH, h, aa, ab, i, ac, ad, ae, af int32
	var ag, j, e, ah, aI, x, c, aJ, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, y, z, av, k, A, aw, ax, ay, az, B, C int32
	var D, aK, aL, aM, l, E, aA, F, aN int32
	aB = m.G0
	f = aB - 16
	m.G0 = f
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aC
	G = l0 + 128
	if 1073741824 <= uint32(l3) {
		d = l0 + 32
		n = l1
		o = l2
		p = l3
		for {
			H = f + 12
			aD = m.G0
			q = 16
			b = aD - q
			m.G0 = b
			aE = *(*int32)(unsafe.Add(a, uint32(H)))
			I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
			*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(I)
			J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
			*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(J)
			K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
			*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(K)
			L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
			*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(L)
			N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
			*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(N)
			O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
			*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(O)
			P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
			*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(P)
			Q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(Q)
			R = 8
			S = 24
			T = L | K<<(uint(R)%32) | J<<(uint(q)%32) | I<<(uint(S)%32)
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
			U = Q | P<<(uint(R)%32) | O<<(uint(q)%32) | N<<(uint(S)%32)
			*(*int32)(unsafe.Add(a, uint32(b))) = U
			r = o
			s = n
			V = 1073741824
			g = aE & 7
			t = 0
			W = T
			X = U
			for {
				if g == 0 {
					Fn19785(m, b, G)
					a = m.M
					Y = *(*int32)(unsafe.Add(a, uint32(b)))
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
					Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
					u = t + 1
					v = Z
					w = Y
				} else {
					u = t
					v = W
					w = X
				}
				aF = int32(*(*uint8)(unsafe.Add(a, uint32(b+8+g))))
				aG = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
				aH = aF ^ aG
				*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aH)
				h = 1
				aa = (g + h) & 7
				ab = V - h
				if ab != 0 {
					r = r + h
					s = s + h
					V = ab
					g = aa
					t = u
					W = v
					X = w
					continue
				}
				break
				break
			}
			if u == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
				*(*int32)(unsafe.Add(a, uint32(d))) = w
			}
			*(*int32)(unsafe.Add(a, uint32(H))) = aa
			m.G0 = b + 16
			i = 1073741824
			ac = n + i
			ad = o + i
			ae = p - i
			if p < i {
				n = ac
				o = ad
				p = ae
				continue
			}
			break
			break
		}
		af = ac
		ag = ad
		j = ae
	} else {
		af = l1
		ag = l2
		j = l3
	}
	if j != 0 {
		e = l0 + 32
		ah = f + 12
		aI = m.G0
		x = 16
		c = aI - x
		m.G0 = c
		aJ = *(*int32)(unsafe.Add(a, uint32(ah)))
		ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
		*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(ai)
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
		*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(aj)
		ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
		*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(ak)
		al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
		*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(al)
		am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
		*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(am)
		an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
		*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(an)
		ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
		*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(ao)
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ap)
		aq = 8
		ar = 24
		as = al | ak<<(uint(aq)%32) | aj<<(uint(x)%32) | ai<<(uint(ar)%32)
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = as
		at = ap | ao<<(uint(aq)%32) | an<<(uint(x)%32) | am<<(uint(ar)%32)
		*(*int32)(unsafe.Add(a, uint32(c))) = at
		au = aJ & 7
		if j == 0 {
			F = au
		} else {
			y = ag
			z = af
			av = j
			k = au
			A = 0
			aw = as
			ax = at
			for {
				if k == 0 {
					Fn19785(m, c, G)
					a = m.M
					ay = *(*int32)(unsafe.Add(a, uint32(c)))
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = ay
					az = *(*int32)(unsafe.Add(a, uint32(c)+4))
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = az
					B = A + 1
					C = az
					D = ay
				} else {
					B = A
					C = aw
					D = ax
				}
				aK = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+k))))
				aL = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
				aM = aK ^ aL
				*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aM)
				l = 1
				E = (k + l) & 7
				aA = av - l
				if aA != 0 {
					y = y + l
					z = z + l
					av = aA
					k = E
					A = B
					aw = C
					ax = D
					continue
				}
				break
				break
			}
			if B == 0 {
				F = E
			} else {
				*(*int32)(unsafe.Add(a, uint32(e)+4)) = C
				*(*int32)(unsafe.Add(a, uint32(e))) = D
				F = E
			}
		}
		*(*int32)(unsafe.Add(a, uint32(ah))) = F
		m.G0 = c + 16
	} else {
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aN
	m.G0 = f + 16
	return 1
}
func Fn19836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var o, a, p, h, d, e, f, q, c, i, j, k, l, n, g, r int32
	var s int32
	o = m.G0
	a = o - 16
	m.G0 = a
	p = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = p
	h = l0 + 128
	if 1073741824 <= uint32(l3) {
		goto c
	}
	l = l1
	n = l2
	g = l3
d:
	if g != 0 {
		goto e
	}
a:
	s = *(*int32)(unsafe.Add(b, uint32(a)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+108)) = s
	m.G0 = a + 16
	return 1
c:
	d = l1
	e = l2
	f = l3
f:
	Fn19829(m, e, d, 1073741824, h, l0+32, a+12)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	c = 1073741824
	i = d + c
	j = e + c
	k = f - c
	if f < c {
		d = i
		e = j
		f = k
		goto f
	}
	l = i
	n = j
	g = k
	goto d
b:
	return 0
e:
	Fn19829(m, n, l, g, h, l0+32, a+12)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn19844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, r, s, d, t, P, b, u, v, Q, R, k, w, x, y, g int32
	var h, z, S, T, A, U, V, B, W, X, C, D, l, n, o, Y int32
	var c, E, F, Z, aa, p, G, H, I, i, j, J, ab, ac, K, ad int32
	var ae, L, af, ag, N, O, e, q int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto c
	}
	l = l1
	n = l2
d:
	o = n & -8
	if o != 0 {
		goto e
	}
a:
	e = n & 7
	if e == 0 {
		goto f
	}
	if e == 0 {
		q = e
		goto b
	}
	base.MemoryCopy(m, l0+4, l+o, e)
	q = e
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
f:
	return 1
c:
	r = l0 + 4
	s = r + f
	d = 8 - f
	if uint32(l2) < uint32(d) {
		goto g
	}
	if d != 0 {
		goto h
	}
i:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	P = m.G0
	b = P - 144
	m.G0 = b
	u = l0 + 20
	v = l0 + 12
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	k = t
	w = Q
	x = R
j:
	y = r + k
	g = *(*int32)(unsafe.Add(a, uint32(y+4)))
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	z = 159
	S = x&z | 64
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(S)
	T = w&z | 32
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	Fn17541(m, v)
	a = m.M
	Fn17542(m, v, b)
	a = m.M
	A = 1
	Fn17568(m, b+136, b, A)
	a = m.M
	Fn17541(m, u)
	a = m.M
	Fn17542(m, u, b)
	a = m.M
	Fn17568(m, b+128, b, A)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g ^ U
	V = *(*int32)(unsafe.Add(a, uint32(b)+128))
	B = h ^ V
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B
	W = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g ^ W
	X = *(*int32)(unsafe.Add(a, uint32(b)+136))
	C = h ^ X
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C
	D = k + 8
	if uint32(D) < 8 {
		k = D
		w = B
		x = C
		goto j
	}
	m.G0 = b + 144
	l = l1 + d
	n = l2 - d
	goto d
g:
	if l2 != 0 {
		goto k
	}
l:
	q = l2 + f
	goto b
k:
	base.MemoryCopy(m, s, l1, l2)
	goto l
h:
	base.MemoryCopy(m, s, l1, d)
	goto i
e:
	Y = m.G0
	c = Y - 144
	m.G0 = c
	E = l0 + 20
	F = l0 + 12
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	p = 0
	G = Z
	H = aa
m:
	I = l + p
	i = *(*int32)(unsafe.Add(a, uint32(I+4)))
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	J = 159
	ab = H&J | 64
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(ab)
	ac = G&J | 32
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = i
	Fn17541(m, F)
	a = m.M
	Fn17542(m, F, c)
	a = m.M
	K = 1
	Fn17568(m, c+136, c, K)
	a = m.M
	Fn17541(m, E)
	a = m.M
	Fn17542(m, E, c)
	a = m.M
	Fn17568(m, c+128, c, K)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i ^ ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+128))
	L = j ^ ae
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L
	af = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i ^ af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+136))
	N = j ^ ag
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = N
	O = p + 8
	if uint32(O) < uint32(o) {
		p = O
		G = L
		H = N
		goto m
	}
	m.G0 = c + 144
	goto a
	goto a
}
func Fn20139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, l, n, f, o, g, c, b, p, h, q, i, r, s, t int32
	var j, u, v, k int32
	_ = r
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 3 <= uint32(d) {
		goto c
	}
	f = d
d:
	if f&255 != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if g != 0 {
		goto f
	}
g:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	i = q & -33
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(i)
	j = i
h:
	if j&1 == 0 {
		goto i
	}
	u = Fn20137(m, l0, l1, l2, l3, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = u
j:
	return k
c:
	e = Fn20140(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e != 0 {
		k = e
		goto j
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	f = n
	goto d
a:
	return 0
e:
	return 4
b:
	r = Fn20035(m, b, c, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	j = t
	goto h
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	b = g
k:
	if l0 != b {
		goto l
	}
m:
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if h != 0 {
		b = h
		goto k
	}
	goto g
l:
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == c {
		goto b
	}
	goto m
i:
	return 8
}
func Fn20289(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s int32
	_, _ = n, p
	b = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(b) <= uint32(l1) {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(c) <= uint32(l1) {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if !(uint32(l1) < uint32(e)) {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+336))
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l1
		return
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if g != 0 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
f:
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	return
d:
	Fn19923(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
e:
	i = *(*int32)(unsafe.Add(a, _consts[150]))
	if i != 0 {
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(a, _consts[152]))
	m.T0[r].(func(*base.Module, int32))(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto f
g:
	j = *(*int32)(unsafe.Add(a, _consts[151]))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 25704416
	o = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = o - k
	p = 25704452
	q = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, _consts[154])) = q - 1
	goto h
}
func Fn20467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, c, d, j, k, l, n, o int32
	var p, q, r, e int64
	f = m.G0
	b = f - 32
	m.G0 = b
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if uint64(p) <= uint64(q+base.I64_extend_i32_s(l0)) {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	if 0 < l0 {
		goto d
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	o = Fn28022(m, n+base.I32_wrap_i64(e))
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = base.I64_extend_i32_s(o) + e
f:
	m.G0 = b + 32
	return
b:
	g = Fn20466(m, l1, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto f
	}
	goto c
a:
	return
d:
	r = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(c)
	d = i + base.I32_wrap_i64(r)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Fn19933(m, b+8, l2, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(l)
	goto e
}
func Fn20530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, h, i, j, d, k, l, n, o, e, c, p, q, r, s int32
	var f, t int64
	g = m.G0
	b = g - 16
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k <= d {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	e = l1 + d<<4
	f = 0
	*(*int64)(unsafe.Add(a, uint32(e+8))) = f
	*(*int64)(unsafe.Add(a, uint32(e+16))) = f
	c = l1
b:
	if base.B2i32(l3 == 0)&base.B2i32(l4 == -1) != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+181)))
	if q != 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_rotl(t, int64(32))
	Fn19984(m, l0, 9275005, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	Fn20502(m, l0, c, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = b + 16
	return c
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = Fn20509(m, h, 0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		c = i
		goto b
	}
a:
	return 0
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = Fn20575(m, l, l1, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
	goto b
}
func Fn20696(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, g, h, i, j, e, d, k, l, n, f, o, c, p, q, r int32
	var s int32
	_ = l
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	i = *(*int32)(unsafe.Add(a, uint32(h+l1<<4)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	e = j + 1
	d = *(*int32)(unsafe.Add(a, uint32(b)+108))
	k = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if k <= d {
		goto c
	}
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d + f
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c = o + d*20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = 102
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn20564(m, p, l1, 0, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if l1 == 1 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn20564(m, r, 1, 0, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	return
c:
	l = Fn20127(m, b, 102, l1, 1, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto d
	}
b:
	return
}
func Fn20901(m *base.Module, l0 int32) {
	a := m.M
	var e, k, l, n, o, b, p, c, q, r, s, t int32
	var f, u int64
	var g, h, i, j, d float64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(e)+16)))
	if 0 <= k {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b = o
d:
	if b == 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if f <= 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if p != 0 {
		goto e
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+16))
	j = base.F64_convert_i64_s(u)
f:
	d = base.F64_div(j, base.F64_convert_i64_u(f))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if q&144 != 0 {
		goto g
	}
	s = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(s)
b:
	if base.F64_ne(d, d) != 0 {
		goto a
	}
	t = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(t)
	*(*float64)(unsafe.Add(a, uint32(c))) = d
a:
	return
c:
	l = Fn20083(m, l0, 0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = l
		goto d
	}
h:
	return
e:
	g = *(*float64)(unsafe.Add(a, uint32(b)))
	h = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if uint64(base.I64_reinterpret_f64(h)<<1) < 18437736874454810624 {
		goto i
	}
	i = g
j:
	j = i
	goto f
i:
	i = base.F64_add(g, h)
	goto j
g:
	Fn19989(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto h
	}
	goto b
	goto b
}
func Fn20966(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, y, z, A, B, g, h, C, D, i, j, d, k, E, F int32
	var G, l, n, H, o, p, I, q, J, K, L, N, O, r, s, P int32
	var Q, e, R, S, T, f, U, V, W int32
	var c, t, u, v, X, w int64
	var Y float64
	x = m.G0
	b = x - 48
	m.G0 = b
	y = Fn20964(m, l0, l1, l2, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if A != 0 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if B == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(h-10000) < 4294952583 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = h
	j = C
	d = D
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if k&1 == 0 {
		goto g
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	E = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(E)
h:
	v = *(*int64)(unsafe.Add(a, uint32(b)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if Q&4 != 0 {
		goto i
	}
	X = base.I64_div_s(v, int64(1000))
	w = X - 210866760000
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if U&144 != 0 {
		goto j
	}
	W = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(W)
	*(*int64)(unsafe.Add(a, uint32(f))) = w
a:
	m.G0 = b + 48
	return
c:
	return
b:
	goto h
g:
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(F)
	G = base.B2i32(d < 3)
	if d < 3 {
		goto k
	}
	l = d
l:
	n = 306001
	H = base.I32_div_s(l*n+n, int32(10000))
	o = i - G
	p = 100
	I = base.I32_div_u_s(o*36525+172251900, p)
	q = (o + 4800) & 65535
	J = base.I32_div_u_s(q, p)
	K = base.I32_div_u_s(q, int32(400))
	t = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(j+H+I-J+K+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	if L == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+32))
	u = base.I64_extend_i32_s(N*60000+O*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(Y, float64(1000)), float64(0.5))) + t)
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if r == 0 {
		goto b
	}
	s = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+41)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	P = k&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(P)
	*(*int64)(unsafe.Add(a, uint32(b))) = u - base.I64_extend_i32_s(r*60000)
	goto b
d:
	g = 1
	i = 2000
	j = g
	d = g
	goto f
k:
	l = d + 12
	goto l
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if R&144 != 0 {
		goto m
	}
n:
	T = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(T)
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_div(base.F64_convert_i64_s(v-210866760000000), float64(1000))
	goto a
m:
	Fn19989(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	goto n
j:
	Fn19987(m, f, w)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn20999(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, f, g, h, i, b, e, j, k, l, n, o, p int32
	var c, q int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(d)+16)))
	if 0 <= f {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b = i
d:
	if b != 0 {
		goto e
	}
f:
	return
c:
	g = Fn20083(m, l0, 128)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto d
	}
b:
	return
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e == 0 {
		goto g
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(c) < 2 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(q) <= uint64(c) {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c + 1
	n = 44
	*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(c)))) = uint8(n)
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn20984(m, b, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto f
g:
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 100
	k = 23296
	*(*uint16)(unsafe.Add(a, uint32(b)+25)) = uint16(k)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 26
	goto a
h:
	Fn20471(m, b, 44)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn21054(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, c, i, j, k, l, n, o, p, q, r int32
	var s, t, u int32
	_, _ = o, q
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	if l0 != 0 {
		goto c
	}
d:
	u = m.G0
	m.G0 = u + 32
	return 0
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn21055(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b = h + 52
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if l0 != c {
		b = c + 4
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	j = *(*int32)(unsafe.Add(a, _consts[150]))
	if j != 0 {
		goto f
	}
g:
	s = *(*int32)(unsafe.Add(a, _consts[152]))
	m.T0[s].(func(*base.Module, int32))(m, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto d
	}
a:
	return 0
f:
	k = *(*int32)(unsafe.Add(a, _consts[151]))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 25704416
	p = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = p - l
	q = 25704452
	r = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, _consts[154])) = r - 1
	goto g
}
func Fn21143(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var f, i, d, g, j, k, h, l int64
	var c, e, b, n, o, p, q, r, s, t, u int32
	f = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int64)(unsafe.Add(a, uint32(e)+32))
	if f < i {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if t == 0 {
		goto f
	}
c:
	return
d:
	d = f
g:
	b = *(*int32)(unsafe.Add(a, uint32(e+56+base.I32_wrap_i64(d)<<2)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if n != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)))
	j = *(*int64)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(g != j)&base.B2i32(l1 <= g) != 0 {
		goto a
	}
	Fn21144(m, c, b, 1, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if p != 0 {
		goto a
	}
h:
	k = *(*int64)(unsafe.Add(a, uint32(b)))
	if l1 <= k {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if q != 0 {
		goto a
	}
	Fn21144(m, c, b, 0, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if s == 0 {
		goto h
	}
a:
	h = d + 1
	l = *(*int64)(unsafe.Add(a, uint32(e)+32))
	if h < l {
		d = h
		goto g
	}
	goto e
b:
	return
f:
	Fn21149(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn21145(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, g, c, d, e, n, o, p, q, r, s, h, t int32
	var i, f, j, u, v, w, b, k int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if l == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn21144(m, r, l0, 0, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = *(*int32)(unsafe.Add(a, uint32(h)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 0
	return t
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if 0 < i {
		goto e
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if p != 0 {
		goto b
	}
	Fn21149(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	d = c + 56
	f = i
	j = 0
g:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if n != 0 {
		b = f
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(e)))
	v = *(*int64)(unsafe.Add(a, uint32(l0)))
	if u != v {
		b = f
		goto c
	}
	Fn21144(m, g, e, 0, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(c)+32))
	b = w
c:
	k = j + 1
	if k < b {
		d = d + 4
		f = b
		j = k
		goto g
	}
	goto f
a:
	return 0
}
func Fn21235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, j, d, g, k, b, l, f, n, o, p, q, h, r, s, i int32
	var t, u, v, c int32
	e = 0
	j = m.G0
	d = j - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	g = 25
	if l1 < e {
		c = g
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l <= l1 {
		c = g
		goto a
	}
	f = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n+l1))))
	if o != 0 {
		c = f
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p&-3 == 1 {
		c = f
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == 0 {
		c = f
		goto a
	}
	h = Fn21073(m, l0, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if h != 0 {
		c = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	i = Fn21074(m, b, s, l1, d+12, d+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if i == 0 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = 0
	c = i
a:
	m.G0 = d + 16
	return c
b:
	return 0
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l3))) = v
	goto d
}
func Fn21236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var g, h, d, b, i, e, j, f, k, l, n, o, p, q, r, s int32
	var t, u, v, c, w, x int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l3
	if l1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if f != 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, p, l5, 8, l1, l2, q, r, l6)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
b:
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(w)+100)) = 0
	x = m.G0
	m.G0 = x + 32
	return c
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = 0
	goto b
e:
	e = Fn21089(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto b
	}
	goto f
a:
	return 0
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	n = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, k, l5, 8, l1, l2, l6)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
	goto b
}
func Fn21324(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var d, k, f, c, g, b, e, h, l, n, o, p, q, r, s, t int32
	var i int32
	var u, j int64
	_ = n
	d = 0
	if l3 <= d {
		goto b
	}
	k = base.I32_rem_u_s(base.I32_wrap_i64(l1), int32(97))
	f = *(*int32)(unsafe.Add(a, uint32(l0+k<<2)+112))
	if f == 0 {
		b = d
		goto c
	}
	c = f
d:
	u = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if l1 == u {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if g != 0 {
		c = g
		goto d
	}
	b = d
c:
	e = l2
f:
	if e == b {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h != 0 {
		e = h
		goto f
	}
	if b == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	n = Fn21298(m, l0, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	p = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = p + 1
b:
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if l3 != 0 {
		goto h
	}
	s = Fn21323(m, l0, l1, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = s
i:
	return i
e:
	b = c
	goto c
g:
	return 267
a:
	return 0
h:
	q = Fn21322(m, l0, l1, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = q
	goto i
}
func Fn21465(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, y, z, e, c, A, k, g, l, d, h, B, C, i, n int32
	var o, p, j, D, E, q, F, f, r, s, t, G, u, H, I, v int32
	var J, w int32
	x = m.G0
	b = x - 32
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y != 0 {
		goto c
	}
d:
	w = 0
e:
	m.G0 = b + 32
	return w
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(z)+144))
	c = b + 4
	A = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(A)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(c))) = b + 20
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != 0 {
		goto f
	}
g:
	Fn21864(m, b+4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
f:
	g = k
h:
	l = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = b + 4
	h = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B != 0 {
		goto i
	}
	j = h
j:
	if j != 0 {
		goto k
	}
l:
	Fn21711(m, e, l, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = Fn21392(m, e, l, b+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if f == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+444))
	if r == 0 {
		goto b
	}
	s = r - 1
	*(*int32)(unsafe.Add(a, uint32(f)+444)) = s
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
b:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	if q == 0 {
		goto m
	}
	u = q
n:
	Fn21864(m, b+4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn21859(m, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	w = u
	goto e
i:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	i = C
	n = h
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	o = n + 1
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(o) < uint32(p) {
		i = i + 4
		n = o
		goto o
	}
	j = p
	goto j
k:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryFill(m, D, int32(0), j)
	goto l
a:
	return 0
p:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if v != 0 {
		g = v
		goto h
	}
	goto g
m:
	t = Fn21860(m, l1, b+4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if t == 0 {
		goto p
	}
	u = t
	goto n
}
func Fn21636(m *base.Module, l0 int32) {
	a := m.M
	var b, h, d, e, c, i, j, f, k int32
	var g int64
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == l0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		goto d
	}
e:
	if e == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i - 1
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		goto a
	}
	m.T0[f].(func(*base.Module, int32, int32))(m, 0, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto g
	}
a:
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	goto b
g:
	return
}
func Fn21640(m *base.Module, l0 int32) {
	a := m.M
	var b, c, h, f, d, i, j, k, l, g, n, o int32
	var e int64
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, _consts[155]))
	m.T0[n].(func(*base.Module, int32))(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
d:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h & -5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b
	goto e
f:
	d = f
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	Fn21638(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[155]))
	m.T0[k].(func(*base.Module, int32))(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		d = g
		goto h
	}
	goto g
a:
	return
}
func Fn21787(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, l, b, d, i, n, o, e, p, q, f, j, k, g, c int32
	var r, s int64
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == h {
		goto b
	}
	i = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = Fn21397(m, l0, i, n+o-d, d, i, b+12)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if e != 81 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = h
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != j {
		goto f
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 0
	g = l0 + 1056
	Fn22200(m, g)
	a = m.M
	r = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = s
	c = k
a:
	m.G0 = b + 16
	return c
b:
	c = 0
	goto a
c:
	return 0
d:
	if e != 0 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = q
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j - f
	c = 0
	goto a
}
func Fn21828(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, c, f, g int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[156]))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[156]))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[156]))))
	switch g - 102 {
	case 0:
		goto c
	default:
	case 13:
		goto d
	case 17:
		goto e
	}
a:
	return 0
d:
	if c != 99 {
		goto b
	}
	if b != 112 {
		goto b
	}
	return 23807136
e:
	if c != 115 {
		goto a
	}
	if b != 115 {
		goto a
	}
	return 23807552
c:
	if c != 116 {
		goto a
	}
	if b != 112 {
		goto a
	}
	return 23806624
b:
	if c != 109 {
		goto a
	}
	if b != 98 {
		goto a
	}
	return 23807168
}
func Fn21864(m *base.Module, l0 int32) {
	a := m.M
	var b, c, n, o, h, d, e, p, q, r, i, j, k, f, l, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = l0 + 16
	if b == c {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[155]))
	m.T0[n].(func(*base.Module, int32))(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	h = c
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = l0 + 24
	if d == e {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[155]))
	m.T0[p].(func(*base.Module, int32))(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = r
	j = e
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 8589934592
	k = 0
	f = i
f:
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	l = k + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(l) < uint32(g) {
		k = l
		f = f + 4
		goto f
	}
	if g != 0 {
		goto g
	}
h:
	return
b:
	h = b
	goto c
a:
	return
d:
	i = h
	j = d
	goto e
g:
	base.MemoryFill(m, j, int32(0), g)
	goto h
}
func Fn21954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, h, i, l, q, r, s, n, j, k, c, o, d, e, f int32
	var t, u, v, p int32
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l2 == 0 {
		goto c
	}
	if b == 0 {
		goto d
	}
	g = l0 + 1
	h = l1
	i = l2
	l = b
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[157]))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[157]))))
	if q != s {
		goto f
	}
	n = 1
	j = h + n
	k = i - n
	c = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if c == 0 {
		d = j
		e = c
		f = k
		goto a
	}
	o = 1
	if i != o {
		g = g + o
		h = j
		i = k
		l = c
		goto e
	}
	d = j
	e = c
	f = k
a:
	if f == 0 {
		goto g
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[157]))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[157]))))
	return base.B2i32(t == v)
b:
	p = 0
	return base.B2i32(l0|l1 == p) & base.B2i32(l2 != p)
c:
	d = l1
	e = b
	f = l2
	goto a
d:
	d = l1
	e = b
	f = l2
	goto a
f:
	return 0
g:
	return 1
}
func Fn21959(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var c, j, k, f, g, l, n, h, i, o, d, p, q, r, b int32
	var e int64
	c = 1
	if l1 == 0 {
		b = c
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(l0)+512))
	if e == 0 {
		b = c
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1023)))
	if j != 2 {
		goto d
	}
	if l1 < e {
		b = c
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if n&8 == 0 {
		goto b
	}
	h = 8741637
	i = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if i == 0 {
		d = h
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if o <= 0 {
		goto b
	}
	d = h
c:
	Fn21517(m, l0, d, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto e
	}
b:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2281)))
	r = q | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+2281)) = uint8(r)
	b = 0
a:
	return b
d:
	if e < l1 {
		b = c
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if k&8 == 0 {
		goto b
	}
	f = 8741596
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if g == 0 {
		d = f
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 0 < l {
		d = f
		goto c
	}
	goto b
e:
	return 0
}
func Fn22038(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y int32
	Fn21754(m, l0+4)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn21625(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, _consts[155]))
	m.T0[e].(func(*base.Module, int32))(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, _consts[155]))
	m.T0[h].(func(*base.Module, int32))(m, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, _consts[155]))
	m.T0[k].(func(*base.Module, int32))(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, _consts[155]))
	m.T0[o].(func(*base.Module, int32))(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, _consts[155]))
	m.T0[r].(func(*base.Module, int32))(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = *(*int32)(unsafe.Add(a, _consts[155]))
	m.T0[u].(func(*base.Module, int32))(m, t)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(w)
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
		x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
		y = x & 252
		*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(y)
		return
	}
a:
	return
}
func Fn22058(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, j, e, f, d, g, k, l, h, n, o, p, q, i, r int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c == 0 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if j&8 == 0 {
		goto c
	}
	d = c + 128
f:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if c == g {
		goto d
	}
	if d != c+128 {
		goto d
	}
	Fn21498(m, l0, 3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = l - 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto g
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
		goto b
	}
	if d != i+128 {
		goto b
	}
	Fn21500(m, l0, 3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e != 0 {
		goto h
	}
	f = 0
i:
	d = f
	goto f
h:
	f = e + 164
	goto i
a:
	return
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn21426(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[155]))
	m.T0[p].(func(*base.Module, int32))(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn22187(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, o, b, c, i, d, p, j, k, e, f, l, n, q, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if o != 34 {
		goto c
	}
	b = h
	c = 0
d:
	i = b + 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if d != 92 {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if p == 0 {
		e = c
		f = i
		goto a
	}
	j = 1
	k = c + j
	if uint32(l2) < uint32(k) {
		g = j
		goto b
	}
	e = k
	f = b + 2
a:
	l = 1
	n = e + l
	if uint32(n) <= uint32(l2) {
		b = f
		c = n
		goto d
	}
	g = l
b:
	return g
c:
	return 3
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 2
	g = 0
	goto b
e:
	if d == 0 {
		goto g
	}
	if d == 34 {
		goto f
	}
	e = c
	f = i
	goto a
g:
	return 4
}
func Fn22204(m *base.Module, l0 int64) int32 {
	b := m.M
	var d, k, a, f, c, h, l, e int32
	var g, i, j int64
	d = 0
	k = m.G0
	a = k - 16
	m.G0 = a
	if l0 == 0 {
		e = d
	} else {
		if l0 < 0 {
			*(*int32)(unsafe.Add(b, _consts[37])) = 28
			e = -1
		} else {
			if a == 0 {
				f = d
			} else {
				if l0 < 0 {
					f = d
				} else {
					if l0 != 0 {
						g = 1000
						i = base.I64_div_u_s(l0, g)
						*(*int64)(unsafe.Add(b, uint32(a))) = i
						*(*int64)(unsafe.Add(b, uint32(a)+8)) = (l0 - i*g) * g
					} else {
						j = 0
						*(*int64)(unsafe.Add(b, uint32(a)+8)) = j
						*(*int64)(unsafe.Add(b, uint32(a))) = j
					}
					f = a
				}
			}
			c = 0
			h = Fn12034(m, c, c, c, c, f)
			b = m.M
			if h == c {
				e = d
			} else {
				l = *(*int32)(unsafe.Add(b, _consts[37]))
				e = 0 - (base.B2i32(h != -1) | base.B2i32(l != 27))
			}
		}
	}
	m.G0 = a + 16
	return e
}
func Fn22236(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, b, J, u, K, L, c, i, N, O, P, v, f, o, w, j int32
	var Q, R, x, S, T, g, p, y, k, U, V, z, W, X, h, A int32
	var l, Y, Z, B, aa, C, ab, e, q, ac, ad, d, r, D, s, E int32
	var F, t, n, ae, G, af, H, ag, ah, ai, aj, ak, al int32
	I = m.G0
	b = I - 224
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	u = J & 32768
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+222)))
	if K&16 != 0 {
		goto i
	}
	if u != 0 {
		goto j
	}
d:
	Fn22232(m, l0, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn22238(m, l0, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 224
	return
l:
	Fn22235(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
i:
	if u == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if L == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	i = int32(uint32(c) >> 24)
	if base.B2i32(4294967238 <= uint32(i-123))&base.B2i32(5 < uint32(i-91)) == 0 {
		goto m
	}
	v = i
	f = 1
n:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(v)
	o = int32(uint32(c) >> 16)
	w = o & 255
	if uint32(w-123) < 4294967238 {
		goto f
	}
	if uint32(w-91) < 6 {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(o)
	g = f + 1
o:
	p = int32(uint32(c) >> 8)
	y = p & 255
	if uint32(y-123) < 4294967238 {
		goto g
	}
	if uint32(y-91) < 6 {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(p)
	h = g + 1
p:
	A = c & 255
	if uint32(A-123) < 4294967238 {
		goto h
	}
	if uint32(A-91) < 6 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(c)
	e = h + 1
q:
	q = e + b
	if l1 == 0 {
		goto r
	}
	ad = 8250
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(ad)
	d = -195
s:
	r = d + l1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r+195))))
	if D == 0 {
		goto t
	}
	s = d + q
	*(*uint8)(unsafe.Add(a, uint32(s+197))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r+196))))
	if E == 0 {
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(s+198))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r+197))))
	if F == 0 {
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(s+199))) = uint8(F)
	t = d + 3
	if t != 0 {
		d = t
		goto s
	}
	n = t + e + 197
c:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(n+b))) = uint8(ae)
w:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if G == 0 {
		goto l
	}
	m.T0[G].(func(*base.Module, int32, int32))(m, l0, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
e:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if H != 0 {
		goto x
	}
	Fn22235(m, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
m:
	N = 93
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(N)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i&15)+uint32(_consts[158]))))
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>28))+uint32(_consts[158]))))
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(P)
	v = 91
	f = 4
	goto n
f:
	j = b + f
	Q = 91
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(Q)
	R = 93
	*(*uint8)(unsafe.Add(a, uint32(j+3))) = uint8(R)
	x = 15
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o&x)+uint32(_consts[158]))))
	*(*uint8)(unsafe.Add(a, uint32(j+2))) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>20)&x)+uint32(_consts[158]))))
	*(*uint8)(unsafe.Add(a, uint32(j+1))) = uint8(T)
	g = f + 4
	goto o
g:
	k = b + g
	U = 91
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(U)
	V = 93
	*(*uint8)(unsafe.Add(a, uint32(k+3))) = uint8(V)
	z = 15
	W = int32(*(*uint8)(unsafe.Add(a, uint32(p&z)+uint32(_consts[158]))))
	*(*uint8)(unsafe.Add(a, uint32(k+2))) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>12)&z)+uint32(_consts[158]))))
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(X)
	h = g + 4
	goto p
h:
	l = b + h
	Y = 91
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(Y)
	Z = 93
	*(*uint8)(unsafe.Add(a, uint32(l+3))) = uint8(Z)
	B = 15
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c&B)+uint32(_consts[158]))))
	*(*uint8)(unsafe.Add(a, uint32(l+2))) = uint8(aa)
	C = 4
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>(uint(C)%32))&B)+uint32(_consts[158]))))
	*(*uint8)(unsafe.Add(a, uint32(l+1))) = uint8(ab)
	e = h + C
	goto q
r:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ac)
	goto w
t:
	n = d + e + 197
	goto c
v:
	n = d + e + 199
	goto c
u:
	n = d + e + 198
	goto c
a:
	return
x:
	m.T0[H].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if ai != 0 {
		goto k
	}
	goto d
	goto d
}
func Fn22280(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, c, d, k, e, l, n, f, o, p, q, r, g, s int32
	var t, u, h int32
	i = m.G0
	b = i - 16
	m.G0 = b
	if l0 != 0 {
		goto c
	}
d:
	f = 0
	o = Fn22261(m, l0, f, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		goto e
	}
	h = 0
f:
	m.G0 = b + 16
	return h
c:
	Fn22254(m, l0, b+12, 4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	d = 768
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if k&32 != 0 {
		goto g
	}
	e = base.B2i32(c&2048 == 0)
h:
	if e == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	n = Fn13342(m, l, b+12, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = n
i:
	goto d
b:
	return 0
g:
	e = base.B2i32(c&d != d)
	goto h
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l1)+43)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(l1)+42)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(l1)+41)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(q)
	if g != 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u | 131072
a:
	h = 3
	goto f
j:
	Fn22234(m, l0, 8505394)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn22283(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, l, b, n, e, f, o, g, p, q, h, r, s, t, i, u int32
	var v, w, x, j, y, k, z, c int32
	d = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	if l0 != 0 {
		goto d
	}
e:
	h = 0
	r = Fn22261(m, l0, h, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = d
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	i = t << 24
	if i < 0 {
		goto f
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	j = v | w<<16 | x<<8 | i
	if l0 == 0 {
		goto c
	}
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+268)) = j
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y | 1
c:
	k = 3
	z = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if z != 0 {
		c = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = j
	c = k
b:
	m.G0 = b + 16
	return c
d:
	Fn22254(m, l0, b+12, 4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	f = 768
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if o&32 != 0 {
		goto g
	}
	g = base.B2i32(e&2048 == 0)
h:
	if g == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	q = Fn13342(m, p, b+12, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = q
i:
	goto e
a:
	return 0
g:
	g = base.B2i32(e&f != f)
	goto h
f:
	Fn22242(m, l0, 8892582)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = d
	goto b
}
func Fn22432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, h, e, f, i, w, x, j, k, l, n, o, p, q, b, c int32
	var r, y, z, s, A, B, g, C, D, t, E, F, u, v int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	h = l3 & 3
	if h != 0 {
		e = l1
		f = l2
		i = h
		for {
			w = int32(*(*int16)(unsafe.Add(a, uint32(e))))
			x = w >> (uint(d) % 32)
			*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(x)
			j = 2
			k = f + j
			l = e + j
			n = i - 1
			if n != 0 {
				e = l
				f = k
				i = n
				continue
			}
			break
			break
		}
		o = l
		p = k
		q = l3 & -4
	} else {
		o = l1
		p = l2
		q = l3
	}
	if 3 <= uint32(l3-1) {
		b = o
		c = p
		r = q
		for {
			y = int32(*(*int16)(unsafe.Add(a, uint32(b))))
			z = y >> (uint(d) % 32)
			*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(z)
			s = 2
			A = int32(*(*int16)(unsafe.Add(a, uint32(b+s))))
			B = A >> (uint(d) % 32)
			*(*uint16)(unsafe.Add(a, uint32(c+s))) = uint16(B)
			g = 4
			C = int32(*(*int16)(unsafe.Add(a, uint32(b+g))))
			D = C >> (uint(d) % 32)
			*(*uint16)(unsafe.Add(a, uint32(c+g))) = uint16(D)
			t = 6
			E = int32(*(*int16)(unsafe.Add(a, uint32(b+t))))
			F = E >> (uint(d) % 32)
			*(*uint16)(unsafe.Add(a, uint32(c+t))) = uint16(F)
			u = 8
			v = r - g
			if v != 0 {
				b = b + u
				c = c + u
				r = v
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, h, e, f, i, w, x, j, k, l, n, o, p, q, b, c int32
	var r, y, z, s, A, B, g, C, D, t, E, F, u, v int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	h = l3 & 3
	if h != 0 {
		e = l1
		f = l2
		i = h
		for {
			w = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
			x = int32(uint32(w) >> (uint(d) % 32))
			*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(x)
			j = 2
			k = f + j
			l = e + j
			n = i - 1
			if n != 0 {
				e = l
				f = k
				i = n
				continue
			}
			break
			break
		}
		o = l
		p = k
		q = l3 & -4
	} else {
		o = l1
		p = l2
		q = l3
	}
	if 3 <= uint32(l3-1) {
		b = o
		c = p
		r = q
		for {
			y = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
			z = int32(uint32(y) >> (uint(d) % 32))
			*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(z)
			s = 2
			A = int32(*(*uint16)(unsafe.Add(a, uint32(b+s))))
			B = int32(uint32(A) >> (uint(d) % 32))
			*(*uint16)(unsafe.Add(a, uint32(c+s))) = uint16(B)
			g = 4
			C = int32(*(*uint16)(unsafe.Add(a, uint32(b+g))))
			D = int32(uint32(C) >> (uint(d) % 32))
			*(*uint16)(unsafe.Add(a, uint32(c+g))) = uint16(D)
			t = 6
			E = int32(*(*uint16)(unsafe.Add(a, uint32(b+t))))
			F = int32(uint32(E) >> (uint(d) % 32))
			*(*uint16)(unsafe.Add(a, uint32(c+t))) = uint16(F)
			u = 8
			v = r - g
			if v != 0 {
				b = b + u
				c = c + u
				r = v
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22525(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, c, k, l, n, d, o, b, e, p, q, r, s, t, u int32
	var v, f, w, g, h, x int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if c != 0 {
		goto d
	}
	k = Fn22523(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	d = n
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	b = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if d == b+208 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto b
	}
e:
	h = 0
h:
	x = m.G0
	m.G0 = x + 32
	return h
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	w = *(*int32)(unsafe.Add(a, uint32(f)+20))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = (w + g) & 7
	h = g
	goto h
d:
	d = c
	goto f
a:
	return 0
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 98
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.T0[q].(func(*base.Module, int32, int32))(m, l0, 3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = 0
	goto b
}
func Fn22615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, h, e, f, i, t, u, j, k, l, n, o, p, b, c, q int32
	var v, w, g, x, y, r, z, A, B, C, s int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	h = l3 & 3
	if h != 0 {
		e = l1
		f = l2
		i = h
		for {
			t = *(*int32)(unsafe.Add(a, uint32(e)))
			u = t << (uint(d) % 32)
			*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(u)
			j = f + 2
			k = e + 4
			l = i - 1
			if l != 0 {
				e = k
				f = j
				i = l
				continue
			}
			break
			break
		}
		n = k
		o = j
		p = l3 & -4
	} else {
		n = l1
		o = l2
		p = l3
	}
	if 3 <= uint32(l3-1) {
		b = n
		c = o
		q = p
		for {
			v = *(*int32)(unsafe.Add(a, uint32(b)))
			w = v << (uint(d) % 32)
			*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(w)
			g = 4
			x = *(*int32)(unsafe.Add(a, uint32(b+g)))
			y = x << (uint(d) % 32)
			*(*uint16)(unsafe.Add(a, uint32(c+2))) = uint16(y)
			r = 8
			z = *(*int32)(unsafe.Add(a, uint32(b+r)))
			A = z << (uint(d) % 32)
			*(*uint16)(unsafe.Add(a, uint32(c+g))) = uint16(A)
			B = *(*int32)(unsafe.Add(a, uint32(b+12)))
			C = B << (uint(d) % 32)
			*(*uint16)(unsafe.Add(a, uint32(c+6))) = uint16(C)
			s = q - g
			if s != 0 {
				b = b + 16
				c = c + r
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
func Fn22719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, w, d, b, e, k, l, n, x, c, f, o, p, q, y, g int32
	var r, h, s, i, z, A, t, u, v, B int32
	j = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if j < w {
		d = *(*int32)(unsafe.Add(a, uint32(l3)))
		b = 0
		e = j
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
			if k != 0 {
				l = 2
				n = *(*int32)(unsafe.Add(a, uint32(d+b<<(uint(l)%32))))
				x = *(*int32)(unsafe.Add(a, uint32(l2+e<<(uint(l)%32))))
				c = n
				f = x
				for {
					o = 1
					p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
					*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(p)
					*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(p)
					q = c + 2
					if uint32(q) < uint32(n+k) {
						c = q
						f = f + o
						continue
					}
					break
					break
				}
				y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
				g = y
			} else {
				g = 0
			}
			r = 2
			h = d + b<<(uint(r)%32)
			s = 1
			i = d + (b|1)<<(uint(r)%32)
			for {
				if g != 0 {
					z = *(*int32)(unsafe.Add(a, uint32(i)))
					A = *(*int32)(unsafe.Add(a, uint32(h)))
					base.MemoryCopy(m, z, A, g)
				} else {
				}
				t = 4
				u = s - 1
				if u != 0 {
					h = h + t
					s = u
					i = i + t
					continue
				}
				break
				break
			}
			v = b + 2
			B = *(*int32)(unsafe.Add(a, uint32(l0)+312))
			if v < B {
				b = v
				e = e + 1
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22854(m *base.Module) {
	a := m.M
	var e, r, c, j, s, b, t, u, v, w, x, k, d, y, f, z int32
	var l, n, A, B, h, C, D, E, F, G, H, I, J int32
	var K, L, o, N int64
	var g, p, q, i, O float64
	_, _, _ = u, y, I
	e = 0
	r = m.G0
	c = r - 304
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = e
	j = Fn25594(m, c+4, 8443373, e, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = Fn23316(m, c+40, j, c+300)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23884464
	u = Fn25590(m, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if w <= 0 {
		goto d
	}
e:
	I = Fn22872(m, b)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		m.G0 = c + 304
		return
	}
a:
	return
d:
	x = m.G0
	k = 16
	d = x - k
	m.G0 = d
	y = Fn27771(m, d)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(d)))
	L = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + k
	o = 1000
	N = base.I64_div_s(L, o)
	g = base.F64_convert_i64_s(K*o + N)
	f = c + 300
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z <= 0 {
		goto f
	}
b:
	Fn22907(m, b, 1, -80, c+300)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	O = Fn22885(m, b, c+300)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, _consts[159])) = O
	G = Fn22890(m, b, 1, c+300)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[160])) = G
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
f:
	p = float64(1.838821689216e+17)
	if base.F64_gt(g, p) != 0 {
		goto h
	}
	q = float64(-1.84303902528e+17)
	if base.F64_lt(g, q) != 0 {
		goto i
	}
	A = Fn25785(m, g)
	a = m.M
	if A != 0 {
		goto g
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	i = g
	h = B
c:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = i
	C = h&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(C)
	base.MemoryFill(m, b+4, int32(0), int32(120))
	D = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(D)
	goto b
h:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if l&16 != 0 {
		i = p
		h = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
i:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if n&16 != 0 {
		i = q
		h = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
}
func Fn22912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var b, k, f, g, c, e, l, h, n, i, o, j, a int32
	b = 0
	k = *(*int32)(unsafe.Add(d, uint32(l2)))
	if b < k {
		a = b
		goto a
	}
	if uint32(l1-8) <= 4294967288 {
		goto c
	}
	f = int32(*(*uint16)(unsafe.Add(d, uint32(l0)+141)))
	g = 15
	c = int32(uint32(f)>>7) & g
	e = int32(uint32(f)>>11) & g
	if c == e {
		goto d
	}
	if uint32(c) < uint32(e) {
		goto e
	}
	if uint32(l1) <= uint32(e) {
		goto b
	}
	if uint32(l1) < uint32(c) {
		a = b
		goto a
	}
b:
	if l1 == c {
		goto f
	}
	if l1 != e {
		a = 1
		goto a
	}
	o = *(*int32)(unsafe.Add(d, uint32(l0)+148))
	if 86399999 < o {
		goto g
	}
	j = 3
h:
	a = j
a:
	return a
c:
	*(*int32)(unsafe.Add(d, uint32(l2))) = 1
	return 0
d:
	if l1 != c {
		a = b
		goto a
	}
	l = *(*int32)(unsafe.Add(d, uint32(l0)+144))
	if l != 0 {
		goto i
	}
	h = 1
j:
	return h
i:
	h = 2
	goto j
e:
	if uint32(l1) < uint32(c) {
		a = b
		goto a
	}
	if uint32(l1) <= uint32(e) {
		goto b
	}
	a = b
	goto a
f:
	n = *(*int32)(unsafe.Add(d, uint32(l0)+144))
	if n != 0 {
		goto k
	}
	i = 1
l:
	return i
k:
	i = 2
	goto l
g:
	j = 1
	goto h
}
func Fn23021(m *base.Module) {
	a := m.M
	var e, r, c, j, s, b, t, u, v, w, x, k, d, y, f, z int32
	var l, n, A, B, h, C, D, E, F, G, H, I, J int32
	var K, L, o, N int64
	var g, p, q, i, O float64
	_, _, _ = u, y, I
	e = 0
	r = m.G0
	c = r - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = e
	j = Fn25594(m, c+12, 8969451, e, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = Fn23009(m, c+48, j, c+284)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23892060
	u = Fn25590(m, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+284))
	if w <= 0 {
		goto d
	}
e:
	I = Fn22872(m, b)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		m.G0 = c + 288
		return
	}
a:
	return
d:
	x = m.G0
	k = 16
	d = x - k
	m.G0 = d
	y = Fn27771(m, d)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(d)))
	L = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + k
	o = 1000
	N = base.I64_div_s(L, o)
	g = base.F64_convert_i64_s(K*o + N)
	f = c + 284
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z <= 0 {
		goto f
	}
b:
	Fn22907(m, b, 1, -80, c+284)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	O = Fn22885(m, b, c+284)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, _consts[161])) = O
	G = Fn22890(m, b, 1, c+284)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[162])) = G
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
f:
	p = float64(1.838821689216e+17)
	if base.F64_gt(g, p) != 0 {
		goto h
	}
	q = float64(-1.84303902528e+17)
	if base.F64_lt(g, q) != 0 {
		goto i
	}
	A = Fn25785(m, g)
	a = m.M
	if A != 0 {
		goto g
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	i = g
	h = B
c:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = i
	C = h&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(C)
	base.MemoryFill(m, b+4, int32(0), int32(120))
	D = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(D)
	goto b
h:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if l&16 != 0 {
		i = p
		h = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
i:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if n&16 != 0 {
		i = q
		h = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
}
func Fn23060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, i, e, f float64
	var j, c, g, k, l, b, n, h, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A int32
	d = float64(0)
	j = m.G0
	c = j - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if g == 0 {
		f = d
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b = m.T0[l].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		f = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryFill(m, b+4, int32(0), int32(120))
	o = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(o)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	q = p & 240
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+44))
	m.T0[s].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, b, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if h == u {
		e = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	i = Fn22885(m, b, c+12)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w <= 0 {
		e = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = h
	e = float64(0)
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.T0[y].(func(*base.Module, int32))(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = e
b:
	Fn23257(m, l2, f)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		m.G0 = c + 16
		return
	}
a:
	return
}
func Fn23105(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, d, h, c, i, j, k, l, n, e, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < f {
		goto c
	}
	b = Fn25472(m, 56)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if !(0 < n) {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 7
		return 0
	}
c:
	return 0
b:
	Fn24939(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == 0 {
		goto b
	}
	Fn26438(m, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	return 0
e:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d < h {
		goto b
	}
	c = b + 4
	Fn26436(m, c, 15817, 15818, 0, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < j {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 15819
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < k {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 15820
	return b
}
func Fn23228(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, c, j, d, k, l, g, n, o, p, q, r, s, t, u int32
	var e, h, v, b int32
	f = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f < j {
		b = f
		goto a
	}
	d = 1
	k = int32(*(*int8)(unsafe.Add(a, uint32(l0+101))))
	l = int32(*(*int8)(unsafe.Add(a, uint32(l0+119))))
	if l < k {
		goto b
	}
	g = 19
c:
	if g == 19 {
		goto d
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(l0)+100)))
	if 0 < p {
		goto e
	}
f:
	r = int32(*(*int8)(unsafe.Add(a, uint32(l0)+101)))
	if r <= 0 {
		b = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = s
a:
	m.G0 = c + 16
	return b
b:
	g = d
	goto c
d:
	n = int32(*(*int8)(unsafe.Add(a, uint32(l0)+119)))
	if n <= 0 {
		b = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	b = o
	goto a
g:
	t = int32(*(*int8)(unsafe.Add(a, uint32(l0)+101)))
	if 0 < t {
		goto h
	}
	e = d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	h = e + -5500
	*(*int32)(unsafe.Add(a, uint32(c+12))) = h
	if 1^base.B2i32(h < e) != 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = v
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q != 1 {
		goto g
	}
	goto f
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = u
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	b = 0
	goto a
}
func Fn23230(m *base.Module) {
	a := m.M
	var e, r, c, j, s, b, t, u, v, w, x, k, d, y, f, z int32
	var l, n, A, B, h, C, D, E, F, G, H, I, J int32
	var K, L, o, N int64
	var g, p, q, i, O float64
	_, _, _ = u, y, I
	e = 0
	r = m.G0
	c = r - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = e
	j = Fn25594(m, c+12, 8970056, e, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = Fn23009(m, c+48, j, c+284)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23896936
	u = Fn25590(m, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+284))
	if w <= 0 {
		goto d
	}
e:
	I = Fn22872(m, b)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		m.G0 = c + 288
		return
	}
a:
	return
d:
	x = m.G0
	k = 16
	d = x - k
	m.G0 = d
	y = Fn27771(m, d)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(d)))
	L = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + k
	o = 1000
	N = base.I64_div_s(L, o)
	g = base.F64_convert_i64_s(K*o + N)
	f = c + 284
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z <= 0 {
		goto f
	}
b:
	Fn22907(m, b, 1, -80, c+284)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	O = Fn22885(m, b, c+284)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, _consts[163])) = O
	G = Fn22890(m, b, 1, c+284)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[164])) = G
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
f:
	p = float64(1.838821689216e+17)
	if base.F64_gt(g, p) != 0 {
		goto h
	}
	q = float64(-1.84303902528e+17)
	if base.F64_lt(g, q) != 0 {
		goto i
	}
	A = Fn25785(m, g)
	a = m.M
	if A != 0 {
		goto g
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	i = g
	h = B
c:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = i
	C = h&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(C)
	base.MemoryFill(m, b+4, int32(0), int32(120))
	D = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(D)
	goto b
h:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if l&16 != 0 {
		i = p
		h = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
i:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if n&16 != 0 {
		i = q
		h = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
}
func Fn23277(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var j, k, l, d, e, f, a, g, n, h, i, c int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)+124))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if l != 0 {
		goto b
	}
	d = l0 + 4
c:
	e = j<<1 + d
	f = e + l1<<1
	a = int32(*(*uint16)(unsafe.Add(b, uint32(f))))
	if a&63488 != 55296 {
		c = a
		goto a
	}
	if a&1024 == 0 {
		goto d
	}
	if l1 <= 0 {
		c = a
		goto a
	}
	i = int32(*(*uint16)(unsafe.Add(b, uint32(f-2))))
	if i&64512 != 55296 {
		c = a
		goto a
	}
	c = a + i<<10 - 56613888
a:
	return c
b:
	d = k
	goto c
d:
	g = l1 + 1
	n = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	if g == n {
		c = a
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(b, uint32(e+g<<1))))
	if h&64512 != 56320 {
		c = a
		goto a
	}
	return a<<10 + h - 56613888
}
func Fn23327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var q, a, d, j, r, k, s, g, c, l, n, t, u, o, v, p int32
	var h, i, e, f, w int32
	q = m.G0
	a = q - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	if 12 <= uint32(l2) {
		goto d
	}
	c = l1
e:
	l = c & 3
	n = *(*int32)(unsafe.Add(b, uint32(l0)+244))
	if c < n {
		goto c
	}
	if l != 0 {
		goto c
	}
	t = base.I32_rem_s(c, int32(100))
	if t != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(b, uint32(a)+12))
	v = base.I32_rem_s(c, int32(400))
	if v == 0 {
		i = o
		goto a
	}
	e = o
	f = 23898372
b:
	w = int32(*(*int8)(unsafe.Add(b, uint32(e+f))))
	m.G0 = a + 16
	return w
d:
	d = 12
	j = a + d
	if 0 <= l2 {
		goto g
	}
	k = 1
	s = base.I32_div_s(l2+k, d)
	g = s - k
h:
	if j != 0 {
		goto i
	}
j:
	c = g + l1
	goto e
g:
	r = base.I32_div_s(l2, d)
	g = r
	goto h
i:
	*(*int32)(unsafe.Add(b, uint32(j))) = l2 - d*g
	goto j
a:
	e = i
	f = 23898360
	goto b
c:
	p = 23898372
	h = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if n <= c {
		e = h
		f = p
		goto b
	}
	if l != 0 {
		e = h
		f = p
		goto b
	}
	i = h
	goto a
f:
	u = *(*int32)(unsafe.Add(b, uint32(a)+12))
	i = u
	goto a
}
func Fn23373(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, ab, c, ac, ad, w, ae, af, x, i, j, y, z, b, h, k int32
	var l, d, A, B, n, C, o, p, q, D, r, s, E, F, G, H int32
	var t, I, e, u, J, K, L, N, O, f, ag, ah, ai, aj, P, ak int32
	var Q, al, R, am, S, T, U, V, W, an, X, g int32
	var Y, Z, aa int64
	v = 0
	ab = m.G0
	c = ab - 16
	m.G0 = c
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v < ac {
		g = v
		goto a
	}
	ad = 23886656
	w = *(*int32)(unsafe.Add(a, _consts[165]))
	if w == -1 {
		goto d
	}
	ae = int32(*(*int8)(unsafe.Add(a, uint32(l0)+104)))
	af = int32(*(*int8)(unsafe.Add(a, uint32(l0)+105)))
	x = w
	i = 23886660
	j = 0
e:
	y = ad + j*384
	z = 0
	b = x
	h = 24
	k = i
	l = z
	d = z
f:
	A = base.B2i32(31 < b) << 2
	B = *(*int32)(unsafe.Add(a, uint32(A+(y+l<<5))))
	if B == -1 {
		goto g
	}
	n = 0
	C = B
	o = A + k
h:
	p = int32(*(*int8)(unsafe.Add(a, uint32(C+(l0+100)))))
	if p == 0 {
		e = h
		u = d
		goto b
	}
	if p < n {
		goto i
	}
	q = p
j:
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if D != -1 {
		n = q
		C = D
		o = o + 4
		goto h
	}
	r = q
k:
	if r <= d {
		e = h
		u = d
		goto b
	}
	if b < 32 {
		goto l
	}
	s = b & 31
	E = base.B2i32(s != 5) | base.B2i32(base.I32_extend8_s(ae) < base.I32_extend8_s(af))
	if E != 0 {
		goto m
	}
	F = h
n:
	if E != 0 {
		goto o
	}
	G = 5
p:
	H = G
	t = F
q:
	if H == t {
		goto r
	}
	I = d
s:
	e = t
	u = I
b:
	J = l + 1
	K = *(*int32)(unsafe.Add(a, uint32(y+J<<5)))
	if K != -1 {
		b = K
		h = e
		k = k + 32
		l = J
		d = u
		goto f
	}
	L = j + 1
	N = *(*int32)(unsafe.Add(a, uint32(L*384)+uint32(_consts[165])))
	if N != -1 {
		goto t
	}
u:
	O = e
v:
	if O != 23 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+172))
	ai = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto w
	}
	P = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	if P < ak {
		g = P
		goto a
	}
	Y = 12
	Z = base.I64_rem_s(base.I64_extend_i32_s(ai)*Y+17, int64(19))
	if Z < 0 {
		goto x
	}
	aa = Y
y:
	if base.B2i32(5 < f)&base.B2i32(Z < aa) == 0 {
		g = f
		goto a
	}
	Q = f + 1
	*(*int32)(unsafe.Add(a, uint32(c+12))) = Q
	if 0^base.B2i32(Q < f) != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = al
a:
	m.G0 = c + 16
	return g
c:
	R = 0
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	if am <= R {
		goto z
	}
	X = R
A:
	g = X
	goto a
d:
	O = 24
	goto v
g:
	r = 0
	goto k
i:
	q = n
	goto j
l:
	H = b
	t = b
	goto q
m:
	F = s
	goto n
o:
	G = s
	goto p
r:
	I = r
	goto s
t:
	if e == 24 {
		x = N
		i = i + 384
		j = L
		goto e
	}
	goto u
w:
	return 0
x:
	aa = -7
	goto y
z:
	S = int32(*(*int8)(unsafe.Add(a, uint32(l0)+123)))
	if S != 0 {
		goto B
	}
C:
	W = 12
D:
	an = *(*int32)(unsafe.Add(a, uint32(l0+W)))
	X = an
	goto A
B:
	T = int32(*(*int8)(unsafe.Add(a, uint32(l0)+102)))
	U = 0
	if U < T {
		goto E
	}
	V = U
F:
	if V < S {
		W = 96
		goto D
	}
	goto C
E:
	V = T
	goto F
}
func Fn23443(m *base.Module, l0 int32) {
	a := m.M
	var p, K, L, N, O, e, f, q, h, P, i, r, j, k, Q, s int32
	var R, t, b, c, u, v, l, n, d, g, w, x, y, z, A, B int32
	var C, D, E, F, o, G, H, S, I, T, U, J, V int32
	p = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p < K {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[166]))
	if L == 2 {
		goto d
	}
	N = Fn26563(m, 25705616)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto d
	}
	e = 9134453
	f = 0
	Fn27800(m)
	a = m.M
	q = Fn28014(m, e, 61)
	a = m.M
	if e == q {
		goto f
	}
	h = q - e
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[167]))))
	if P != 0 {
		b = f
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[102]))
	if i == 0 {
		b = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if r == 0 {
		b = f
		goto b
	}
	j = r
	k = i + 4
g:
	Q = Fn28025(m, e, j, h)
	a = m.M
	if Q == 0 {
		goto h
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	if t != 0 {
		j = t
		k = k + 4
		goto g
	}
	b = f
b:
	c = b
j:
	if c != 0 {
		goto k
	}
	G = p
l:
	H = Fn23439(m, 8800897, G, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[168])) = H
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I <= 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, _consts[169])) = I
	Fn26564(m, 25705616)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	Fn24990(m, 7, 16019)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return
d:
	J = *(*int32)(unsafe.Add(a, _consts[169]))
	if J <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	goto c
a:
	return
f:
	c = 0
	goto j
o:
	b = s + 1
	goto b
h:
	s = j + h
	R = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if R == 61 {
		goto o
	}
	goto i
k:
	if c == 0 {
		goto p
	}
	u = int32(*(*uint8)(unsafe.Add(a, _consts[170])))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if v != 0 {
		goto q
	}
	D = u
r:
	if D&255 != 0 {
		goto s
	}
	E = 0
t:
	F = E
u:
	o = F
e:
	G = base.B2i32(o == 0)
	goto l
p:
	o = -1
	goto e
q:
	l = c + 1
	n = 8780741
	d = u
	g = v
v:
	if d&255 == 0 {
		goto w
	}
	if uint32((g-65)&255) < 26 {
		goto x
	}
	w = g
y:
	x = 255
	if uint32((d-65)&x) < 26 {
		goto z
	}
	y = d
A:
	z = w&x - y&255
	if z != 0 {
		F = z
		goto u
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	C = 1
	if B != 0 {
		l = l + C
		n = n + C
		d = A
		g = B
		goto v
	}
	D = A
	goto r
w:
	o = 1
	goto e
x:
	w = g | 32
	goto y
z:
	y = d | 32
	goto A
s:
	E = -1
	goto t
m:
	T = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, _consts[171])) = T
	goto n
}
func Fn23475(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ak, D, d, e, p, f, al, q, am, g, E, F, r, G, H, I int32
	var J, K, L, s, N, b, an, O, h, c, t, ao, P, u, ap, Q int32
	var i, R, S, v, T, aq, w, U, V, W, x, X, j, ar, Y, Z int32
	var k, y, as, aa, ab, ac, z, A, ad, at, l, au, B, n, ae, af int32
	var C, ag, ah, ai, o, av, aj, aw, ax int32
	_ = aw
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if D < 0 {
		goto b
	}
	d = D >> 5
c:
	e = d & (d >> 31)
	p = d - e
	f = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if f&1 != 0 {
		s = -1
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f&2 != 0 {
		goto e
	}
	q = al
f:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f < 0 {
		goto g
	}
	g = f >> 5
h:
	if e < g {
		goto i
	}
	E = g
j:
	F = 0
	if F <= e {
		goto k
	}
	r = F
l:
	G = g - r
	if p < G {
		goto m
	}
	H = G
n:
	I = 0
	if I <= p {
		goto o
	}
	J = I
p:
	K = Fn26957(m, q+r<<1, J, 23905088, 12)
	a = m.M
	if K != 0 {
		goto q
	}
	L = -1
r:
	s = L
d:
	if 0 <= s {
		goto s
	}
t:
	return
b:
	d = ak
	goto c
e:
	q = l1 + 6
	goto f
g:
	g = am
	goto h
i:
	E = e
	goto j
k:
	r = E
	goto l
m:
	H = p
	goto n
o:
	J = H
	goto p
q:
	L = (K - q) >> 1
	goto r
s:
	N = 47
	b = s + 12
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if O < 0 {
		goto u
	}
	h = O >> 5
v:
	if b < h {
		goto w
	}
	c = h
x:
	t = h - c
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if P&2 != 0 {
		goto y
	}
	u = ao
z:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = base.I32_extend16_s(P)
	if Q < 0 {
		goto A
	}
	i = Q >> 5
B:
	if c < i {
		goto C
	}
	R = i
D:
	S = 0
	if S <= c {
		goto E
	}
	v = S
F:
	T = 0
	aq = m.G0
	w = aq - 16
	m.G0 = w
	*(*uint16)(unsafe.Add(a, uint32(w)+14)) = uint16(N)
	U = i - v
	if t < U {
		goto G
	}
	V = U
H:
	W = 0
	if W <= t {
		goto I
	}
	x = W
J:
	if x <= 0 {
		k = T
		goto a
	}
	X = x << 1
	j = u + v<<1
K:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if N == ar {
		goto L
	}
	Y = 2
	Z = X - Y
	if Z != 0 {
		X = Z
		j = j + Y
		goto K
	}
	k = T
a:
	m.G0 = w + 16
	if k != 0 {
		goto M
	}
	y = -1
N:
	if y < 0 {
		goto O
	}
	ac = y
P:
	z = ac - b
	A = l0 + 260
	ad = 25
	at = m.G0
	l = at - 16
	m.G0 = l
	if A == 0 {
		goto Q
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if B < 0 {
		goto R
	}
	n = B >> 5
S:
	if b < n {
		goto T
	}
	ae = n
U:
	af = 0
	if af <= b {
		goto V
	}
	C = af
W:
	ag = n - C
	if z < ag {
		goto X
	}
	ah = ag
Y:
	ai = 0
	if ai <= z {
		goto Z
	}
	o = ai
aa:
	if o <= ad {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	aw = Fn26974(m, A, ad, o, l+12)
	a = m.M
Q:
	m.G0 = l + 16
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+284)) = uint8(ax)
	goto t
u:
	h = an
	goto v
w:
	c = b
	goto x
y:
	u = l1 + 6
	goto z
A:
	i = ap
	goto B
C:
	R = c
	goto D
E:
	v = R
	goto F
G:
	V = t
	goto H
I:
	x = V
	goto J
L:
	k = j
	goto a
M:
	y = (k - u) >> 1
	goto N
O:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aa < 0 {
		goto ad
	}
	ab = aa >> 5
ae:
	ac = ab
	goto P
ad:
	ab = as
	goto ae
R:
	n = au
	goto S
T:
	ae = b
	goto U
V:
	C = ae
	goto W
X:
	ah = z
	goto Y
Z:
	o = ah
	goto aa
ab:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if B&2 != 0 {
		goto af
	}
	aj = av
ag:
	Fn26466(m, C<<1+aj, A, o)
	a = m.M
	goto ac
af:
	aj = l1 + 6
	goto ag
}
func Fn23517(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, b, o, p, q, c, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E int32
	_, _, _, _ = u, w, y, A
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23907680
	f = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	Fn26438(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	Fn26438(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	Fn25474(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	Fn25474(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if b != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if c != 0 {
		goto f
	}
b:
	u = Fn23554(m, l0+268)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn23554(m, l0+252)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn25669(m, l0+112)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn25590(m, l0+76)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn23265(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = m.G0
	m.G0 = E + 32
	return C
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.T0[p].(func(*base.Module, int32))(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.T0[s].(func(*base.Module, int32))(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, g, h, i, j, d, k, l, n, o, p, b, q, e, r, c int32
	var s, t int32
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < f {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if j == 0 {
		goto e
	}
f:
	if l2 != 0 {
		c = l2
		goto b
	}
	b = Fn25472(m, 76)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	base.MemoryFill(m, b, int32(0), int32(76))
	e = Fn23264(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 23908092
	c = e
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	Fn26448(m, s, l1, c, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	return
d:
	if l2 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.T0[h].(func(*base.Module, int32))(m, l2)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
a:
	return
e:
	d = Fn26433(m, 15621, 15622, 16072, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = d
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	if !(0 < l) {
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = 15819
		goto f
	}
	if l2 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.T0[o].(func(*base.Module, int32))(m, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return
g:
	c = 0
	goto b
}
func Fn23663(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, b int32
	c = *(*int32)(unsafe.Add(a, _consts[172]))
	Fn25474(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[172])) = 0
	e = *(*int32)(unsafe.Add(a, _consts[173]))
	Fn25474(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[173])) = 0
	g = *(*int32)(unsafe.Add(a, _consts[174]))
	Fn25474(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[174])) = 0
	i = *(*int32)(unsafe.Add(a, _consts[175]))
	Fn25474(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[175])) = 0
	k = *(*int32)(unsafe.Add(a, _consts[176]))
	Fn25474(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[176])) = 0
	n = *(*int32)(unsafe.Add(a, _consts[177]))
	Fn25474(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[177])) = 0
	p = *(*int32)(unsafe.Add(a, _consts[178]))
	Fn25474(m, p)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = 0
		*(*int32)(unsafe.Add(a, _consts[179])) = b
		*(*int32)(unsafe.Add(a, _consts[178])) = b
		*(*int32)(unsafe.Add(a, _consts[180])) = b
		return 1
	}
a:
	return 0
}
func Fn23683(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var f, n, c int64
	var o, b, p, q, r, s, t, g, h, i, d, j, u, k, v, w int32
	var e, l, x, y, z int32
	f = 0
	o = m.G0
	b = o + -64
	m.G0 = b
	Fn23678(m, b, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < q {
		c = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 2 <= uint32(r) {
		goto d
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	c = n
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn24939(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < g {
		goto e
	}
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if x != 0 {
		goto g
	}
c:
	m.G0 = b - -64
	return c
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	c = f
	goto b
e:
	h = 0
	i = h
	d = h
	j = g
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(u+d)))
	if k != 0 {
		goto i
	}
	e = j
j:
	l = i + 1
	if l < e {
		i = l
		d = d + 4
		j = e
		goto h
	}
	goto f
i:
	Fn24939(m, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = w
	goto j
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25474(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn23690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, j, b, k, e, i, l, n, o, p, q, c, r, s, t, u int32
	var v, d, f, w, x, y, z, A, g, B, C, D, E, F int32
	_, _, _, _ = p, u, z, E
	h = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l3)+52)) = h
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(h)
	e = b + 24
	i = 9213865
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	l = Fn28022(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = Fn25464(m, l3, n, o, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = b + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	if l0 == 0 {
		goto b
	}
	r = Fn28022(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
c:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = Fn25464(m, l3, s, t, l4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = b + 8
	if l1 != 0 {
		goto d
	}
	f = 8448790
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f == 0 {
		goto f
	}
	w = Fn28022(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
g:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = Fn25464(m, l3, x, y, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l2 != 0 {
		goto h
	}
	g = 8495431
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g == 0 {
		goto j
	}
	B = Fn28022(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = Fn25464(m, l3, C, D, l4)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto c
d:
	f = 8751949
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto g
h:
	g = 8495266
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto k
}
func Fn23693(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, k, f, g, c, h, l, d, n, o, p, q, e, i, r int32
	var s, t, u, v, w, x, y, z, A int32
	_, _, _ = r, t, v
	b = 0
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < b {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23911428
	f = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if 0 < f {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+824)) = 23914328
	r = Fn23597(m, l0+1112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn23597(m, l0+952)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn26714(m, l0+828)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if x != 0 {
		goto f
	}
b:
	A = m.G0
	m.G0 = A + 32
	return l0
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = f
	c = b
	h = b
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l+c)))
	if d != 0 {
		goto h
	}
	e = g
i:
	i = h + 1
	if i < e {
		g = e
		c = c + 8
		h = i
		goto g
	}
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.T0[o].(func(*base.Module, int32))(m, d)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+120))
		e = q
		goto i
	}
a:
	return 0
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn25474(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aA, bx, b, aB, aC, g, aD, q, r, aE, s, by, bz, aF, t, aG int32
	var u, v, aH, bA, w, x, y, h, z, bB, bC, aI, aJ, A, B, C int32
	var D, aK, E, aL, bD, aM, bE, bF, aN, c, bG, bH, bI, F, bJ, aO int32
	var aP, aQ, aR, i, aS, G, H, aT, I, bK, bL, aU, J, aV, K, L int32
	var aW, bM, N, O, P, j, Q, bN, bO, aX, aY, R, S, T, U, aZ int32
	var V, a0, bP, a1, bQ, bR, a2, d, bS, bT, a3, a4, a5, a6, k, a7 int32
	var W, X, a8, Y, bU, bV, a9, Z, ba, aa, ab, bb, bW, ac, ad, ae int32
	var l, af, bX, bY, bc, bd, ag, ah, ai, aj, be, ak, bf, bZ, bg, b0 int32
	var b1, bh, e, bi, bj, bk, bl, n, bm, al, am, bn, an, b2, b3, bo int32
	var ao, bp, ap, aq, bq, b4, ar, as, at, o, au, b5, b6, br, bs, av int32
	var aw, ax, ay, bt, az, bu, b7, bv, b8, b9, bw, f, p int32
	var ca, cb, cc int64
	aA = 0
	bx = m.G0
	b = bx - 32
	m.G0 = b
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aB != 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aH <= 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	x = aH
	y = aA
m:
	h = int32(uint32(x+y) >> 1)
	z = *(*int32)(unsafe.Add(a, uint32(bA+h<<2)))
	if 0 <= z {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aI = bC + z&2147483647
o:
	aJ = Fn28015(m, l2, aI)
	a = m.M
	if aJ < 0 {
		goto p
	}
	if aJ == 0 {
		C = h
		D = w
		goto f
	}
	A = x
	B = h + 1
q:
	if B < A {
		x = A
		y = B
		goto m
	}
	c = 0
a:
	if c == 0 {
		goto r
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l4)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+44))
	m.T0[bH].(func(*base.Module, int32, int32, int32))(m, b+8, l4, l5)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto s
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+21))
	*(*int64)(unsafe.Add(a, uint32(l3)+13)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l3))) = cc
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bJ == 0 {
		goto g
	}
	aO = 1
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aQ != 0 {
		goto t
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if aW <= 0 {
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	O = aW
	P = aP
v:
	j = int32(uint32(O+P) >> 1)
	Q = *(*int32)(unsafe.Add(a, uint32(bM+j<<2)))
	if 0 <= Q {
		goto w
	}
	bO = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aX = bO + Q&2147483647
x:
	aY = Fn28015(m, F, aX)
	a = m.M
	if aY < 0 {
		goto y
	}
	if aY == 0 {
		T = j
		U = N
		goto h
	}
	R = O
	S = j + 1
z:
	if S < R {
		O = R
		P = S
		goto v
	}
	d = 0
b:
	if d != 0 {
		p = aO
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bT = Fn28015(m, bS, 8777813)
	a = m.M
	if bT == 0 {
		goto g
	}
	a3 = 8777813
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if a5 != 0 {
		goto A
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if bb <= 0 {
		goto B
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	ad = bb
	ae = a4
C:
	l = int32(uint32(ad+ae) >> 1)
	af = *(*int32)(unsafe.Add(a, uint32(bW+l<<2)))
	if 0 <= af {
		goto D
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	bc = bY + af&2147483647
E:
	bd = Fn28015(m, a3, bc)
	a = m.M
	if bd < 0 {
		goto F
	}
	if bd == 0 {
		ai = l
		aj = ac
		goto i
	}
	ag = ad
	ah = l + 1
G:
	if ah < ag {
		ad = ag
		ae = ah
		goto C
	}
	e = 0
c:
	if e != 0 {
		p = aO
		goto e
	}
g:
	bi = 9006627
	bj = 0
	bk = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bk != 0 {
		goto H
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if bq <= 0 {
		goto I
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	as = bq
	at = bj
J:
	o = int32(uint32(as+at) >> 1)
	au = *(*int32)(unsafe.Add(a, uint32(b4+o<<2)))
	if 0 <= au {
		goto K
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	br = b6 + au&2147483647
L:
	bs = Fn28015(m, bi, br)
	a = m.M
	if bs < 0 {
		goto M
	}
	if bs == 0 {
		ax = o
		ay = ar
		goto j
	}
	av = as
	aw = o + 1
N:
	if aw < av {
		as = av
		at = aw
		goto J
	}
	f = 0
d:
	p = base.B2i32(f != 0)
e:
	m.G0 = b + 32
	return p
f:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aK != 0 {
		goto O
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+C<<2)))
	aN = bF
P:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = aN
	c = 1
	goto a
k:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aC <= 0 {
		goto Q
	}
	g = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	q = aC
	r = aA
R:
	aE = q + r
	s = int32(*(*uint16)(unsafe.Add(a, uint32(aB+aE&-2))))
	if s < aD {
		goto S
	}
	bz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aF = bz + s + (0 - aD)
T:
	t = int32(uint32(aE) >> 1)
	aG = Fn28015(m, l2, aF)
	a = m.M
	if aG < 0 {
		goto U
	}
	if aG == 0 {
		C = t
		D = g
		goto f
	}
	u = q
	v = t + 1
V:
	if v < u {
		q = u
		r = v
		goto R
	}
	c = 0
	goto a
Q:
	c = 0
	goto a
S:
	by = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aF = by + s
	goto T
U:
	u = t
	v = r
	goto V
l:
	c = 0
	goto a
n:
	bB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aI = bB + z
	goto o
p:
	A = h
	B = y
	goto q
O:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(aK+C<<1))))
	aL = *(*int32)(unsafe.Add(a, uint32(D)+32))
	if aL <= E {
		goto W
	}
	aM = E
X:
	aN = aM | 1610612736
	goto P
W:
	bD = *(*int32)(unsafe.Add(a, uint32(D)+28))
	aM = bD + (E - aL)
	goto X
r:
	p = 0
	goto e
s:
	return 0
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aZ != 0 {
		goto Y
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+T<<2)))
	a2 = bR
Z:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = a2
	d = 1
	goto b
t:
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if aR <= 0 {
		goto aa
	}
	i = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+20))
	G = aR
	H = aP
ab:
	aT = G + H
	I = int32(*(*uint16)(unsafe.Add(a, uint32(aQ+aT&-2))))
	if I < aS {
		goto ac
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aU = bL + I + (0 - aS)
ad:
	J = int32(uint32(aT) >> 1)
	aV = Fn28015(m, F, aU)
	a = m.M
	if aV < 0 {
		goto ae
	}
	if aV == 0 {
		T = J
		U = i
		goto h
	}
	K = G
	L = J + 1
af:
	if L < K {
		G = K
		H = L
		goto ab
	}
	d = 0
	goto b
aa:
	d = 0
	goto b
ac:
	bK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aU = bK + I
	goto ad
ae:
	K = J
	L = H
	goto af
u:
	d = 0
	goto b
w:
	bN = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aX = bN + Q
	goto x
y:
	R = j
	S = P
	goto z
Y:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(aZ+T<<1))))
	a0 = *(*int32)(unsafe.Add(a, uint32(U)+32))
	if a0 <= V {
		goto ag
	}
	a1 = V
ah:
	a2 = a1 | 1610612736
	goto Z
ag:
	bP = *(*int32)(unsafe.Add(a, uint32(U)+28))
	a1 = bP + (V - a0)
	goto ah
i:
	be = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if be != 0 {
		goto ai
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+ai<<2)))
	bh = b1
aj:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = bh
	e = 1
	goto c
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if a6 <= 0 {
		goto ak
	}
	k = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	W = a6
	X = a4
al:
	a8 = W + X
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(a5+a8&-2))))
	if Y < a7 {
		goto am
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a9 = bV + Y + (0 - a7)
an:
	Z = int32(uint32(a8) >> 1)
	ba = Fn28015(m, a3, a9)
	a = m.M
	if ba < 0 {
		goto ao
	}
	if ba == 0 {
		ai = Z
		aj = k
		goto i
	}
	aa = W
	ab = Z + 1
ap:
	if ab < aa {
		W = aa
		X = ab
		goto al
	}
	e = 0
	goto c
ak:
	e = 0
	goto c
am:
	bU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a9 = bU + Y
	goto an
ao:
	aa = Z
	ab = X
	goto ap
B:
	e = 0
	goto c
D:
	bX = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bc = bX + af
	goto E
F:
	ag = l
	ah = ae
	goto G
ai:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(be+ai<<1))))
	bf = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	if bf <= ak {
		goto aq
	}
	bg = ak
ar:
	bh = bg | 1610612736
	goto aj
aq:
	bZ = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	bg = bZ + (ak - bf)
	goto ar
j:
	bt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bt != 0 {
		goto as
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+ax<<2)))
	bw = b9
at:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = bw
	f = 1
	goto d
H:
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if bl <= 0 {
		goto au
	}
	n = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(n)+20))
	al = bl
	am = bj
av:
	bn = al + am
	an = int32(*(*uint16)(unsafe.Add(a, uint32(bk+bn&-2))))
	if an < bm {
		goto aw
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bo = b3 + an + (0 - bm)
ax:
	ao = int32(uint32(bn) >> 1)
	bp = Fn28015(m, bi, bo)
	a = m.M
	if bp < 0 {
		goto ay
	}
	if bp == 0 {
		ax = ao
		ay = n
		goto j
	}
	ap = al
	aq = ao + 1
az:
	if aq < ap {
		al = ap
		am = aq
		goto av
	}
	f = 0
	goto d
au:
	f = 0
	goto d
aw:
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bo = b2 + an
	goto ax
ay:
	ap = ao
	aq = am
	goto az
I:
	f = 0
	goto d
K:
	b5 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	br = b5 + au
	goto L
M:
	av = o
	aw = at
	goto N
as:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(bt+ax<<1))))
	bu = *(*int32)(unsafe.Add(a, uint32(ay)+32))
	if bu <= az {
		goto aA
	}
	bv = az
aB:
	bw = bv | 1610612736
	goto at
aA:
	b7 = *(*int32)(unsafe.Add(a, uint32(ay)+28))
	bv = b7 + (az - bu)
	goto aB
}
func Fn23788(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, o, g, p, h, q, i, e, r, f, j, k, s, l, t int32
	var u, n, v, w, x, y, z, d int32
	c = 0
	b = Fn12170(m, l1, 23912696, 23912780, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if b == 0 {
		d = c
		goto a
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if g&1 != 0 {
		goto c
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if h&1 != 0 {
		d = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = base.I32_extend16_s(g)
	if i < 0 {
		goto d
	}
	e = i >> 5
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = base.I32_extend16_s(h)
	if f < 0 {
		goto f
	}
	j = f >> 5
g:
	if e != j {
		d = c
		goto a
	}
	k = l0 + 4
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if f&2 != 0 {
		goto h
	}
	l = s
i:
	t = *(*int32)(unsafe.Add(a, uint32(k)+16))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if u&2 != 0 {
		goto j
	}
	n = t
k:
	v = Fn28009(m, n, l, e<<1)
	a = m.M
	if base.B2i32(v == 0) == 0 {
		d = c
		goto a
	}
l:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if w != x {
		d = c
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	d = base.B2i32(y == z)
a:
	return d
b:
	return 0
c:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if p&1 != 0 {
		goto l
	}
	d = c
	goto a
d:
	e = q
	goto e
f:
	j = r
	goto g
h:
	l = b + 10
	goto i
j:
	n = l0 + 10
	goto k
}
func Fn23843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, d, k, l, n, o, c, p, q, r, s, e, f, t, u int32
	var g, v, w, h, x, y, z, A, B, C, i int32
	_, _ = t, v
	j = m.G0
	b = j - 128
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto b
	}
	c = Fn23599(m, b, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn23900(m, l1+96, c, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if r <= 0 {
		goto c
	}
	g = 5
d:
	v = Fn23597(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = Fn23628(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, h, x, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = B
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+184)) = i
	m.G0 = b + 128
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = Fn23628(m, l2)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(k+l<<2)+108))
		i = o
		goto e
	}
a:
	return
c:
	Fn24321(m, b - -64, d, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = Fn24731(m, b - -64)
	a = m.M
	if e < 0 {
		goto f
	}
	f = e
g:
	t = Fn26714(m, b - -64)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = f
	goto d
f:
	f = 5
	goto g
}
func Fn23871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, o, i, j, p, c, k, q, l, r, n int32
	d = 1536
	if l1&d == d {
		b = 384
		goto a
	}
	if l1&1024 != 0 {
		b = 224
		goto a
	}
	e = 768
	if l1&e == e {
		b = 368
		goto a
	}
	if l1&512 != 0 {
		goto c
	}
	f = 216
d:
	if l1&256 != 0 {
		goto e
	}
	g = f
f:
	b = g
a:
	if l2 < 0 {
		goto b
	}
	h = l0 + b
	o = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if o-i <= l2 {
		goto b
	}
	j = i + l2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if c < 0 {
		goto g
	}
	k = c >> 5
h:
	if uint32(j) < uint32(k) {
		goto i
	}
	n = 65535
j:
	return n & 65535
c:
	f = 376
	goto d
e:
	g = 208
	goto f
b:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	k = p
	goto h
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c&2 != 0 {
		goto k
	}
	l = q
l:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1+l))))
	n = r
	goto j
k:
	l = l0 + 10
	goto l
}
func Fn23895(m *base.Module, l0 int32, l1 float64) {
	a := m.M
	var B, b, i, C, D, j, p, E, F, k, f, q, G, c, l, n int32
	var H, d, I, g, r, J, K, s, t, u int32
	var e, v, w, x, y, z, A, o, h int64
	_ = J
	B = m.G0
	b = B + -64
	m.G0 = b
	if base.F64_gt(l1, float64(0)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 65810
	u = 9
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b - -64
	return
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(i)
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(i)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b))) = 23910404
	Fn23633(m, b, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	Fn23638(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	v = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	k = E + F
	f = p + k - 1
	if 0 <= f {
		goto e
	}
	o = v
f:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if I&1 != 0 {
		goto g
	}
	h = o
h:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(j)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	if base.I32_extend16_s(j) <= g {
		goto i
	}
	r = g
j:
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(r)
	J = Fn23597(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if h == 5 {
		goto k
	}
	s = 5
l:
	if h == 1 {
		goto m
	}
	t = s
n:
	u = t
	goto d
b:
	return
e:
	q = 2
	w = *(*int64)(unsafe.Add(a, uint32(b)+48))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	c = f - k
	x = v
	l = f<<(uint(q)%32) - k<<(uint(q)%32)
	y = base.I64_extend_i32_u(f) + 1
o:
	if G&1 != 0 {
		goto p
	}
	if 15 < uint32(c) {
		d = 0
		goto a
	}
	d = base.I32_wrap_i64(int64(uint64(w)>>(uint(base.I64_extend_i32_u(l))%64))) & 15
a:
	z = base.I64_extend8_s(base.I64_extend_i32_u(d)) + x*10
	A = y - 1
	if 0 < A {
		c = c - 1
		x = z
		l = l - 4
		y = A
		goto o
	}
	o = z
	goto f
p:
	n = 0
	if c < n {
		d = n
		goto a
	}
	if p <= c {
		d = n
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(w)))))
	d = H
	goto a
g:
	h = 0 - o
	goto h
i:
	r = g - j
	goto j
k:
	s = 7
	goto l
m:
	t = 6
	goto n
}
func Fn23956(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, i, c, j, d, k, l, n, o, e, f, p, g, h int32
	var q int64
	b = Fn28022(m, l1)
	a = m.M
	if b <= 34 {
		goto c
	}
	c = Fn25472(m, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	q = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = q
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l != 0 {
		goto e
	}
f:
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	e = c
	f = b
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = f
	Fn23942(m, e, l1, l0+60)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if g&1 != 0 {
		goto g
	}
	if g == 0 {
		goto h
	}
	h = 16
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
h:
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = i
	f = 34
	goto b
a:
	return
d:
	e = d
	f = b
	goto b
e:
	Fn25474(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto f
g:
	h = 65808
	goto i
}
func Fn24048(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c, i, j, k, f, l, n, o, g, p, q, r, h int32
	var s, t, u, v, w, x, y int32
	_, _ = v, x
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23918980
	b = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if b != 0 {
		goto c
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if f != 0 {
		goto e
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if g != 0 {
		goto g
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if h != 0 {
		goto i
	}
b:
	v = Fn26714(m, l0+76)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn26714(m, l0+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return l0
c:
	d = b - 4
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto j
	}
k:
	Fn24939(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto d
j:
	c = e<<6 + b + -64
l:
	i = Fn26714(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b != i {
		c = c + -64
		goto l
	}
	goto k
a:
	return 0
e:
	l = Fn26607(m, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn24939(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto f
g:
	p = Fn26607(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn24939(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto h
i:
	s = Fn26607(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn24939(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24168(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b int64
	var c, g, h, i, j, k, l, d, n, o, p, e, q, r, s, t int32
	var u, v int32
	f = *(*int64)(unsafe.Add(a, uint32(l1)))
	b = f + 6
	if uint64(b) <= 5 {
		goto c
	}
	t = Fn24274(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn24939(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
c:
	switch base.I32_wrap_i64(b) - 1 {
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
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if e != 0 {
		goto i
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = l1
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if d != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = l1
	return
e:
	Fn24169(m, l0, 3, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
f:
	Fn24169(m, l0, 2, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return
g:
	Fn24169(m, l0, 1, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if c != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = l1
	return
l:
	g = Fn24274(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn24939(m, g)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto m
	}
a:
	return
j:
	n = Fn24274(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn24939(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto k
i:
	q = Fn24274(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn24939(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24236(m *base.Module, l0 int32, l1 int64) int32 {
	var a, b, c, d, e, f, g, h, i, j, k, l, n int32
	a = base.I32_wrap_i64(l1)
	b = 255
	c = (l0-a>>8)*(a&127) + base.I32_wrap_i64(int64(uint64(l1)>>40))&b - 2
	d = base.I32_div_s(c, int32(254))
	e = d + base.I32_wrap_i64(int64(uint64(l1)>>48))&b
	if a&128 != 0 {
		f = e - 4
		g = 251
		h = base.I32_div_s(f, g)
		l = h
		n = (f-h*g)<<16 + 262144
	} else {
		i = e - 2
		j = 254
		k = base.I32_div_s(i, j)
		l = k
		n = (i-k*j)<<16 + 131072
	}
	return base.I32_wrap_i64(int64(uint64(l1)>>32))&-16777216 + l<<24 | (n | ((c-d*254)<<8 + 512))
}
func Fn24256(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, d, c, j, k, l, n, o, e, p, q, r, f, s, g int32
	var h, t, u, v, w, x, y, z, A int32
	_ = w
	i = m.G0
	b = i - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	d = l0 + 80
	c = Fn26159(m, b+12, b+8, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	l = Fn26161(m, c, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
c:
	Fn26160(m, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		m.G0 = b + 176
		return
	}
a:
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn26707(m, b+112, l0+12)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn26725(m, e, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	s = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g = int32(*(*int16)(unsafe.Add(a, uint32(c)+28)))
	if g < f {
		goto d
	}
	h = g >> 5
e:
	t = Fn26753(m, q, c+24, f, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn26633(m, o, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn26714(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn26161(m, c, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	goto c
d:
	h = s
	goto e
}
func Fn24466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var k, b, l, n, o, p, d, e, g, h, i, j, q, r, s, t int32
	var f, u, v, c int32
	var w, x int64
	k = m.G0
	b = k - 256
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < l {
		c = l5
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	o = Fn24448(m, n, l1, l2, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o != l4 {
		goto c
	}
	if l4 <= 0 {
		c = l5
		goto a
	}
	d = b
	e = l3
	g = l4
d:
	w = *(*int64)(unsafe.Add(a, uint32(e)))
	x = *(*int64)(unsafe.Add(a, uint32(d)))
	if w != x {
		goto c
	}
	h = 8
	i = g - 1
	if i != 0 {
		d = d + h
		e = e + h
		g = i
		goto d
	}
	c = l5
a:
	m.G0 = b + 256
	return c
c:
	if l5 == -1 {
		goto e
	}
	f = l5
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn24435(m, u, l1, l2, f, l6)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		c = f
		goto a
	}
b:
	return 0
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	s = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, l3, l4, l6)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	f = s
	goto f
}
func Fn24519(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, d, i, j, c, b, k, e, l, n, o, p, f, q, r int32
	var s, t, u, v, w, x, y int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto c
	}
	d = Fn25472(m, 88)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
e:
	y = m.G0
	m.G0 = y + 32
	return d
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	j = m.G0
	c = j - 16
	m.G0 = c
	b = Fn24122(m, d, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23935464
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	r = Fn24512(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	u = Fn24512(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if w != 0 {
		goto f
	}
b:
	m.G0 = c + 16
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn24513(m, b, c+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24559(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, f, c, g, h, d, b, e, l, i, n, o, p, q, r int32
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto b
	}
	if l1 == 0 {
		goto a
	}
	if l2 <= 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 0 < f {
		goto c
	}
	d = l1
	b = l2
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = e + l
	if i == d {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b <= n-e {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+20))
	m.T0[p].(func(*base.Module, int32, int32, int32, int32))(m, l0, d, b, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
a:
	r = m.G0
	m.G0 = r + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = f - l2
	g = 0
	if g < c {
		goto g
	}
	h = g
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	if 0 <= c {
		goto a
	}
	d = l1 + f
	b = 0 - c
	goto d
g:
	h = c
	goto h
e:
	if b == 0 {
		goto a
	}
	base.MemoryCopy(m, i, d, b)
	goto a
f:
	return
}
func Fn24688(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, i, j, d, k, l, n, o, p, q, r, s, t int32
	var u, c, v, w, x, y, e int32
	b = Fn23985(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g <= 0 {
		goto b
	}
	e = 0
c:
	return e
a:
	return 0
b:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+104))
	m.T0[i].(func(*base.Module, int32, int32))(m, b, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = Fn12170(m, b, 23917656, 23894368, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+92))
	m.T0[q].(func(*base.Module, int32, int32))(m, b, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+120))
	m.T0[t].(func(*base.Module, int32, int32))(m, b, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = Fn25472(m, 20)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.T0[x].(func(*base.Module, int32))(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	e = 0
	goto c
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+264))
	m.T0[n].(func(*base.Module, int32, int32))(m, d, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(c))) = 23917484
	return c
}
func Fn24716(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, h, a, i, j, k, c, e, f, l, g, n, o, p, q, r int32
	var s int64
	_ = q
	d = 0
	h = m.G0
	a = h - 80
	m.G0 = a
	i = 23937520
	j = 2
	*(*uint16)(unsafe.Add(b, uint32(a)+12)) = uint16(j)
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 24309316
	k = int32(*(*uint16)(unsafe.Add(b, _consts[181])))
	if k != 0 {
		goto b
	}
	g = d
c:
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = i
	s = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a))) = s
	Fn26754(m, a+8, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+320))
	Fn24714(m, l0+92, l1, a+8, o+352, l2)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn26714(m, a+8)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.G0 = a + 80
	return l1
b:
	c = 23937522
	e = d
d:
	f = e + 1
	l = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if l != 0 {
		c = c + 2
		e = f
		goto d
	}
	g = f
	goto c
a:
	return 0
}
func Fn24718(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, h, a, i, j, k, l, c, e, f, n, g, o, p, q, r int32
	var s int64
	_ = q
	d = 0
	h = m.G0
	a = h - 80
	m.G0 = a
	i = *(*int32)(unsafe.Add(b, uint32(l0)+320))
	j = 23937520
	k = 2
	*(*uint16)(unsafe.Add(b, uint32(a)+12)) = uint16(k)
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 24309316
	l = int32(*(*uint16)(unsafe.Add(b, _consts[181])))
	if l != 0 {
		goto b
	}
	g = d
c:
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = j
	s = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a))) = s
	Fn26754(m, a+8, a)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn24714(m, l1, l0+92, i+352, a+8, l2)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn26714(m, a+8)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.G0 = a + 80
	return
b:
	c = 23937522
	e = d
d:
	f = e + 1
	n = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if n != 0 {
		c = c + 2
		e = f
		goto d
	}
	g = f
	goto c
a:
	return
}
func Fn24744(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, f, ai, u, C, aj, D, v, ak, al, w, x, am, y, E, c int32
	var F, G, H, h, I, p, J, b, K, an, ao, L, ap, aq, ar, k int32
	var l, N, O, d, q, P, Q, R, as, S, at, au, z, T, U, V int32
	var av, W, aw, ax, r, i, ay, X, az, aA, aB, n, o, Y, Z, e int32
	var s, aa, ab, ac, aC, ad, aD, aE, A, ae, af, ag, aF, ah, aG, aH int32
	var t, j, B int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if u < 0 {
		goto n
	}
	C = u >> 5
o:
	if uint32(C) <= uint32(g) {
		p = 65535
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if u&2 != 0 {
		goto p
	}
	D = aj
q:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1+D))))
	if v&64512 != 55296 {
		p = v
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ak <= g+1 {
		p = v
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if w < 0 {
		goto r
	}
	x = w >> 5
s:
	if uint32(x) <= uint32(g) {
		h = 65535
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if w&2 != 0 {
		goto t
	}
	y = am
u:
	E = y + g<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if c&63488 != 55296 {
		h = c
		goto a
	}
	if c&1024 == 0 {
		goto v
	}
	if g <= 0 {
		h = c
		goto a
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(E-2))))
	if H&64512 != 55296 {
		h = c
		goto a
	}
	h = c + H<<10 - 56613888
a:
	I = h
w:
	b = I
x:
	K = base.B2i32(b == l1)
	if b == l1 {
		B = K
		goto i
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if an&1 == 0 {
		B = K
		goto i
	}
	if uint32(b) <= 55295 {
		goto y
	}
	if uint32(b) <= 65535 {
		goto z
	}
	if 1114111 < uint32(b) {
		k = 3596
		goto d
	}
	if 919551 < uint32(b) {
		k = 13540
		goto d
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[182]))))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+aq<<1)+uint32(_consts[183]))))
	k = b&31 + ar<<2
d:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[183]))))
	if l&8 == 0 {
		goto A
	}
	N = int32(uint32(l)>>3) & 8190
	O = int32(*(*int16)(unsafe.Add(a, uint32(N)+uint32(_consts[184]))))
	if 0 <= O {
		goto j
	}
	if b == 73 {
		goto B
	}
	if b != 304 {
		goto j
	}
	i = 105
b:
	if uint32(l1) <= 55295 {
		goto C
	}
	if uint32(l1) <= 65535 {
		goto D
	}
	if 1114111 < uint32(l1) {
		n = 3596
		goto e
	}
	if 919551 < uint32(l1) {
		n = 13540
		goto e
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[182]))))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+aA<<1)+uint32(_consts[183]))))
	n = l1&31 + aB<<2
e:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[183]))))
	if o&8 == 0 {
		goto E
	}
	Y = int32(uint32(o)>>3) & 8190
	Z = int32(*(*int16)(unsafe.Add(a, uint32(Y)+uint32(_consts[184]))))
	if 0 <= Z {
		goto k
	}
	if l1 == 73 {
		goto F
	}
	if l1 != 304 {
		goto k
	}
	j = 105
c:
	B = base.B2i32(i == j)
i:
	return B
h:
	if p&63488 == 55296 {
		goto G
	}
	J = p
H:
	b = J
	goto x
n:
	C = ai
	goto o
p:
	D = f + 6
	goto q
r:
	x = al
	goto s
t:
	y = f + 6
	goto u
v:
	F = g + 1
	if F == x {
		h = c
		goto a
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(y+F<<1))))
	if G&64512 != 56320 {
		h = c
		goto a
	}
	I = c<<10 + G - 56613888
	goto w
G:
	J = -1
	goto H
f:
	i = r
	goto b
y:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[183]))))
	k = b&31 + ao<<2
	goto d
z:
	if uint32(b) < 56320 {
		goto I
	}
	L = 0
J:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+L)+uint32(_consts[183]))))
	k = b&31 + ap<<2
	goto d
I:
	L = 640
	goto J
A:
	if l&2 == 0 {
		r = b
		goto f
	}
	i = b + base.I32_extend16_s(l)>>7
	goto b
j:
	d = O & 65535
	if d&512 != 0 {
		r = b
		goto f
	}
	q = N + 24077218
	if d&16 != 0 {
		goto K
	}
	P = 0
L:
	if P == 0 {
		goto M
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d&15)+uint32(_consts[185]))))
	R = 0
	if d&256 == R {
		goto N
	}
	S = q + Q<<2
	at = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(S)+2)))
	z = at<<16 | au
O:
	if d&1024 != 0 {
		goto P
	}
	T = z
Q:
	i = T + b
	goto b
B:
	i = 305
	goto b
l:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(U)%32))^int64(int32(-1)))&d)+uint32(_consts[185]))))
	if d&256 == 0 {
		goto R
	}
	W = q + V<<2
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(W)+2)))
	r = aw<<16 | ax
	goto f
S:
	if d&1 == 0 {
		r = b
		goto f
	}
	U = 0
	goto l
K:
	P = l & 2
	goto L
M:
	if d&2 == 0 {
		goto S
	}
	U = 1
	goto l
N:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(q+Q<<1))))
	z = as
	goto O
P:
	T = R - z
	goto Q
R:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(q+V<<1))))
	i = av
	goto b
g:
	j = t
	goto c
C:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[183]))))
	n = l1&31 + ay<<2
	goto e
D:
	if uint32(l1) < 56320 {
		goto T
	}
	X = 0
U:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+X)+uint32(_consts[183]))))
	n = l1&31 + az<<2
	goto e
T:
	X = 640
	goto U
E:
	if o&2 == 0 {
		t = l1
		goto g
	}
	j = l1 + base.I32_extend16_s(o)>>7
	goto c
k:
	e = Z & 65535
	if e&512 != 0 {
		t = l1
		goto g
	}
	s = Y + 24077218
	if e&16 != 0 {
		goto V
	}
	aa = 0
W:
	if aa == 0 {
		goto X
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[185]))))
	ac = 0
	if e&256 == ac {
		goto Y
	}
	ad = s + ab<<2
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+2)))
	A = aD<<16 | aE
Z:
	if e&1024 != 0 {
		goto aa
	}
	ae = A
ab:
	j = ae + l1
	goto c
F:
	j = 305
	goto c
m:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(af)%32))^int64(int32(-1)))&e)+uint32(_consts[185]))))
	if e&256 == 0 {
		goto ac
	}
	ah = s + ag<<2
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+2)))
	t = aG<<16 | aH
	goto g
ad:
	if e&1 == 0 {
		t = l1
		goto g
	}
	af = 0
	goto m
V:
	aa = o & 2
	goto W
X:
	if e&2 == 0 {
		goto ad
	}
	af = 1
	goto m
Y:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(s+ab<<1))))
	A = aC
	goto Z
aa:
	ae = ac - A
	goto ab
ac:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(s+ag<<1))))
	j = aF
	goto c
}
func Fn24756(m *base.Module) {
	a := m.M
	var e, r, c, j, s, b, t, u, v, w, x, k, d, y, f, z int32
	var l, n, A, B, h, C, D, E, F, G, H, I, J int32
	var K, L, o, N int64
	var g, p, q, i, O float64
	_, _, _ = u, y, I
	e = 0
	r = m.G0
	c = r - 304
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = e
	j = Fn25594(m, c+4, 8964320, e, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = Fn23316(m, c+40, j, c+300)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23940220
	u = Fn25590(m, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if w <= 0 {
		goto d
	}
e:
	I = Fn22872(m, b)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		m.G0 = c + 304
		return
	}
a:
	return
d:
	x = m.G0
	k = 16
	d = x - k
	m.G0 = d
	y = Fn27771(m, d)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(d)))
	L = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + k
	o = 1000
	N = base.I64_div_s(L, o)
	g = base.F64_convert_i64_s(K*o + N)
	f = c + 300
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z <= 0 {
		goto f
	}
b:
	Fn22907(m, b, 1, -80, c+300)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	O = Fn22885(m, b, c+300)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, _consts[186])) = O
	G = Fn22890(m, b, 1, c+300)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[187])) = G
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
f:
	p = float64(1.838821689216e+17)
	if base.F64_gt(g, p) != 0 {
		goto h
	}
	q = float64(-1.84303902528e+17)
	if base.F64_lt(g, q) != 0 {
		goto i
	}
	A = Fn25785(m, g)
	a = m.M
	if A != 0 {
		goto g
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	i = g
	h = B
c:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = i
	C = h&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(C)
	base.MemoryFill(m, b+4, int32(0), int32(120))
	D = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(D)
	goto b
h:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if l&16 != 0 {
		i = p
		h = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
i:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if n&16 != 0 {
		i = q
		h = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
}
func Fn24766(m *base.Module, l0 int32) int32 {
	b := m.M
	var k, a, l, n, d, e, f, g, h, o, c, p, i, q, r, s int32
	var t, j int32
	_, _ = q, s
	k = m.G0
	a = k - 80
	m.G0 = a
	l = Fn24767(m, l0, a+76, a+72, a+68, a - -64)
	b = m.M
	if l == 0 {
		goto c
	}
	n = 2
	*(*uint16)(unsafe.Add(b, uint32(a)+4)) = uint16(n)
	*(*int32)(unsafe.Add(b, uint32(a))) = 24309316
	d = *(*int32)(unsafe.Add(b, uint32(a)+72))
	e = *(*int32)(unsafe.Add(b, uint32(a)+68))
	f = *(*int32)(unsafe.Add(b, uint32(a)+64))
	g = *(*int32)(unsafe.Add(b, uint32(a)+76))
	h = Fn24768(m, d, e, f, int32(uint32(g)>>31), a)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = Fn25472(m, 136)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
b:
	s = Fn26714(m, h)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = c
e:
	m.G0 = a + 80
	return j
c:
	j = 0
	goto e
a:
	return 0
d:
	i = 60
	q = Fn24623(m, c, g*((d*i+e)*i+f)*1000, h)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, c, i, j, k, d, l, e, n, b, o, p, f, g, q, r int32
	var s, t int32
	Fn26561(m, 25707488)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = l0 + 56
	i = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if i != 0 {
		goto c
	}
d:
	k = *(*int32)(unsafe.Add(a, _consts[188]))
	Fn27846(m, k)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if d != 0 {
		goto e
	}
f:
	e = 0
	n = *(*int32)(unsafe.Add(a, uint32(l4)))
	if e < n {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 0
	if b == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if f < 0 {
		goto g
	}
	g = f >> 5
h:
	if g-l3 == o {
		goto i
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if q != 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.T0[s].(func(*base.Module, int32))(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	return e
a:
	return 0
c:
	Fn24886(m, c, l4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto d
e:
	Fn24888(m, c, d, l2, l3, l3, l1, l4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto f
g:
	g = p
	goto h
i:
	return b
j:
	return b
}
func Fn25075(m *base.Module, l0 int32) {
	a := m.M
	var b, i, c, j, d, k, l, n, o, p, q, r, s, e, t, f int32
	var g, u, v, h, w, x int32
	if l0 != 0 {
		goto e
	}
f:
	return
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == l0+24 {
		goto b
	}
	if b == 0 {
		goto b
	}
	Fn25474(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+1052))
	if c == 0 {
		goto c
	}
	if c == l0+1056 {
		goto c
	}
	Fn25474(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+3124))
	if d != 0 {
		goto g
	}
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	Fn25068(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+3128))
	Fn25068(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3132)))
	if s == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+3112))
	if e == 0 {
		goto d
	}
	Fn23998(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != 0 {
		goto i
	}
	h = f
j:
	Fn25474(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn25474(m, l0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto f
	}
a:
	return
g:
	k = Fn25066(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn24939(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto h
i:
	Fn23998(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = v
	goto j
}
func Fn25260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, R, c, d, r, b, e, f, S, s, t, T, u, g, v, w int32
	var l, x, y, z, A, n, B, C, D, U, E, o, F, h, i, V int32
	var G, H, W, I, j, J, K, p, L, N, O, P, q, Q, X int32
	k = 0
	R = m.G0
	c = R - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = k
	r = l3 - 15
	if k < r {
		b = r
	} else {
		b = k
	}
	e = l3 - b
	f = d + 72
	S = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if s&2 != 0 {
		t = l2 + 6
	} else {
		t = S
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	u = base.I32_extend16_s(s)
	if u < 0 {
		g = T
	} else {
		g = u >> 5
	}
	if b < g {
		v = b
	} else {
		v = g
	}
	w = 0
	if w <= b {
		l = v
	} else {
		l = w
	}
	x = t + l<<1
	if f == x {
	} else {
		y = g - l
		if e < y {
			z = e
		} else {
			z = y
		}
		A = 0
		if A <= e {
			n = z
		} else {
			n = A
		}
		if n <= 0 {
		} else {
			B = n << 1
			if B == 0 {
			} else {
				base.MemoryCopy(m, f, x, B)
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	C = 0
	*(*uint16)(unsafe.Add(a, uint32(f+e<<1))) = uint16(C)
	D = l3 + 15
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if E < C {
		o = U
	} else {
		o = E >> 5
	}
	if D < o {
		F = D
	} else {
		F = o
	}
	h = F - l3
	i = d + 104
	V = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if G&2 != 0 {
		H = l2 + 6
	} else {
		H = V
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	I = base.I32_extend16_s(G)
	if I < 0 {
		j = W
	} else {
		j = I >> 5
	}
	if l3 < j {
		J = l3
	} else {
		J = j
	}
	K = 0
	if K <= l3 {
		p = J
	} else {
		p = K
	}
	L = H + p<<1
	if i == L {
	} else {
		N = j - p
		if h < N {
			O = h
		} else {
			O = N
		}
		P = 0
		if P <= h {
			q = O
		} else {
			q = P
		}
		if q <= 0 {
		} else {
			Q = q << 1
			if Q == 0 {
			} else {
				base.MemoryCopy(m, i, L, Q)
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l4))) = l1
	X = 0
	*(*uint16)(unsafe.Add(a, uint32(i+h<<1))) = uint16(X)
	m.G0 = c + 16
	return l3
}
func Fn25432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, v, w, x, n, f, d, y, z, A, o, g, p, h, i int32
	var j, k, q, r, s, l, t, e, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 <= c {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b-c))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b+(c^-1)))))
	n = 1 - c
	f = w | x<<8
c:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 <= d {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b-d))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b+(d^-1)))))
	o = 1 - d
	g = z | A<<8
e:
	p = f - g
	if p <= 0 {
		goto f
	}
	h = g
g:
	i = 0
	if h == i {
		e = i
		goto a
	}
	j = b + n
	k = b + o
	q = h
h:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if r == s {
		goto i
	}
	e = r - s
a:
	if e != 0 {
		goto j
	}
	u = p
k:
	return u
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
	n = c + 1
	f = v
	goto c
d:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
	o = d + 1
	g = y
	goto e
f:
	h = f
	goto g
i:
	l = 1
	t = q - l
	if t != 0 {
		j = j + l
		k = k + l
		q = t
		goto h
	}
	e = i
	goto a
j:
	u = e
	goto k
}
func Fn25481(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var f, g, h, i, d, e, a, b, j, k, l, n, o, p, q, r int32
	var s, t int32
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(c, uint32(l1))))
	h = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if h != 0 {
		goto c
	}
	r = g
d:
	if r&255 != 0 {
		goto e
	}
	s = 0
f:
	t = s
g:
	return t
a:
	if l1 != 0 {
		goto h
	}
	f = 0
i:
	return f
h:
	f = -1
	goto i
b:
	return 1
c:
	i = 1
	d = l0 + i
	e = l1 + i
	a = g
	b = h
j:
	if a&255 == 0 {
		goto k
	}
	if uint32((b-65)&255) < 26 {
		goto l
	}
	j = b
m:
	k = 255
	if uint32((a-65)&k) < 26 {
		goto n
	}
	l = a
o:
	n = j&k - l&255
	if n != 0 {
		t = n
		goto g
	}
	o = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	p = int32(*(*uint8)(unsafe.Add(c, uint32(d))))
	q = 1
	if p != 0 {
		d = d + q
		e = e + q
		a = o
		b = p
		goto j
	}
	r = o
	goto d
k:
	return 1
l:
	j = b | 32
	goto m
n:
	l = a | 32
	goto o
e:
	s = -1
	goto f
}
func Fn25561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, o, b, p, d, q, r, e, f, g, h, s, t, u, i, v int32
	var w, j, x, k, l, y, z, n, A, B, C, D, E int32
	_, _, _ = y, B, D
	c = 0
	o = m.G0
	b = o - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = l0 + 4
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	switch q {
	case 0:
		g = 9357320
		goto b
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	s = Fn25653(m, p, h, l1, l2, l3, b+72, b+76)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 0 < u {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i <= 0 {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if v&1 != 0 {
		goto g
	}
h:
	j = 0
	x = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if k < j {
		goto i
	}
	l = k >> 5
j:
	y = Fn26711(m, l4, j, l, s, 0, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
k:
	m.G0 = b + 80
	return
b:
	h = g
	goto c
e:
	g = l0 + 23
	goto b
f:
	r = *(*int32)(unsafe.Add(a, uint32(d)+28))
	e = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if e != 0 {
		goto l
	}
	f = 9357320
m:
	h = f
	goto c
l:
	f = e
	goto m
a:
	return
d:
	n = Fn26705(m, b+8, l3, -1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn26708(m, l4, n, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn26714(m, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto k
g:
	w = 2
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(w)
	goto h
i:
	l = x
	goto j
}
func Fn25598(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h, i, j, k, l, n int32
	var o, p, q, r, s int64
	if l0 == l1 {
		goto a
	}
	b = l0 + 4
	Fn25588(m, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(e)
	c = l1 + 4
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch f {
	case 0:
		goto a
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return l0
b:
	return 0
c:
	p = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	goto a
d:
	g = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(g)
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(i)
	j = *(*int32)(unsafe.Add(a, uint32(l1)+13))
	*(*int32)(unsafe.Add(a, uint32(l0)+13)) = j
	o = *(*int64)(unsafe.Add(a, uint32(l1)+5))
	*(*int64)(unsafe.Add(a, uint32(l0)+5)) = o
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+21)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+21)) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(l1)+17))
	*(*int32)(unsafe.Add(a, uint32(l0)+17)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+23))
	*(*int32)(unsafe.Add(a, uint32(l0)+23)) = n
	return l0
}
func Fn25625(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, Q, f, R, S, T, j, U, v, V, W, b, e, k, X, w int32
	var q, r, x, Y, y, z, A, B, C, D, E, c, d, F, Z, G int32
	var aa, H, ab, I, ac, l, ad, ae, af, ag, J, ah, n, ai, K, g int32
	var aj, h, o, ak, s, t, L, p, N, al, u, O, P int32
	i = 0
	Q = m.G0
	f = Q - 16
	m.G0 = f
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if R <= i {
		goto f
	}
	P = i
g:
	m.G0 = f + 16
	return P
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+20))
	j = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, l0, f+12, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		u = i
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < V {
		u = i
		goto b
	}
	if v < 0 {
		goto h
	}
	b = v
i:
	e = l0 + 4
	k = Fn26718(m, e, b+1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if k == 0 {
		goto j
	}
	if b <= 0 {
		goto c
	}
	w = b & 7
	if w == 0 {
		goto k
	}
	q = j
	r = k
	x = w
l:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(Y)
	y = r + 2
	z = 1
	A = q + z
	B = x - z
	if B != 0 {
		q = A
		r = y
		x = B
		goto l
	}
	C = A
	D = y
	E = b & -8
m:
	if uint32(b) < 8 {
		goto c
	}
	c = C
	d = D
	F = E + 8
n:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(Z)
	G = 2
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	*(*uint16)(unsafe.Add(a, uint32(d+G))) = uint16(aa)
	H = 4
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c+G))))
	*(*uint16)(unsafe.Add(a, uint32(d+H))) = uint16(ab)
	I = 6
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	*(*uint16)(unsafe.Add(a, uint32(d+I))) = uint16(ac)
	l = 8
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c+H))))
	*(*uint16)(unsafe.Add(a, uint32(d+l))) = uint16(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	*(*uint16)(unsafe.Add(a, uint32(d+10))) = uint16(ae)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c+I))))
	*(*uint16)(unsafe.Add(a, uint32(d+12))) = uint16(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	*(*uint16)(unsafe.Add(a, uint32(d+14))) = uint16(ag)
	J = F - l
	if l < J {
		c = c + l
		d = d + 16
		F = J
		goto n
	}
c:
	ah = 0
	*(*uint16)(unsafe.Add(a, uint32(k+b<<1))) = uint16(ah)
	if b < -1 {
		goto d
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if n&16 == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = n & 2
	if K != 0 {
		goto o
	}
	g = ai
p:
	if b == -1 {
		goto q
	}
	if b < g {
		goto r
	}
	L = g
s:
	p = L
t:
	if p <= 1023 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	N = n | -32
v:
	al = N & 65519
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(al)
d:
	u = e
b:
	O = u
w:
	P = O
	goto g
a:
	return 0
h:
	W = Fn28022(m, j)
	a = m.M
	b = W
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	O = 0
	goto w
k:
	C = j
	D = k
	E = b
	goto m
o:
	g = 29
	goto p
q:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if K != 0 {
		goto x
	}
	h = aj
y:
	if g <= 0 {
		t = h
		goto e
	}
	o = h
z:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if ak == 0 {
		t = o
		goto e
	}
	s = o + 2
	if uint32(s) < uint32(h+g<<1) {
		o = s
		goto z
	}
	t = s
e:
	p = (t - h) >> 1
	goto t
x:
	h = l0 + 10
	goto y
r:
	L = b
	goto s
u:
	N = n&31 | p<<5
	goto v
}
func Fn25694(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, b, i, j, k, l, n, o, e, p, q, r, f, g, s int32
	var t, u, v, d int32
	c = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	i = *(*int32)(unsafe.Add(a, _consts[189]))
	if i == 2 {
		goto b
	}
	j = Fn26563(m, 25708484)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	l = Fn25688(m, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[191])) = l
	Fn26192(m, 15, 17567)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[190])) = e
	Fn26564(m, 25708484)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = e
d:
	if 0 < f {
		d = c
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[191]))
	s = *(*int32)(unsafe.Add(a, uint32(g)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+40))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, g+16, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = u
c:
	m.G0 = b + 16
	return d
b:
	q = *(*int32)(unsafe.Add(a, _consts[190]))
	if 0 < q {
		d = c
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = r
	goto d
a:
	return 0
}
func Fn25776(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var f, b, g, a, j, k, l, d, h, i, e int32
	if l1 <= 0 {
		e = l0
		goto a
	}
	f = 1
	b = l0
	g = l1 + f
d:
	a = int32(*(*uint16)(unsafe.Add(c, uint32(b))))
	if uint32(a) <= 255 {
		goto e
	}
	if uint32(a) < 8206 {
		goto b
	}
	if uint32(a) <= 12336 {
		goto f
	}
	if 264 < uint32((a+706)&65535) {
		goto b
	}
	d = base.B2i32(uint32((a+443)&65535) < 65275)
c:
	if d != 0 {
		e = b
		goto a
	}
b:
	h = 1
	i = g - h
	if h < i {
		b = b + 2
		g = i
		goto d
	}
	e = l0 + l1<<(uint(f)%32)
a:
	return e
e:
	j = int32(*(*uint8)(unsafe.Add(c, uint32(a)+uint32(_consts[192]))))
	d = j & 1
	goto c
f:
	k = int32(*(*uint8)(unsafe.Add(c, uint32(int32(uint32(a+-8192)>>5))+uint32(_consts[193]))))
	l = *(*int32)(unsafe.Add(c, uint32(k<<2)+uint32(_consts[194])))
	d = int32(uint32(l)>>(uint(a)%32)) & 1
	goto c
}
func Fn25865(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, k, l, n, c, f, o, p, q, r, g, d, h, i, s int32
	var t, u, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == k {
		goto a
	}
	g = 1
	d = (e + g) & 127
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b+d<<2)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+232)) = i
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b+d<<(uint(g)%32))+536)))
	*(*int32)(unsafe.Add(a, uint32(h)+236)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
b:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+288)))
	if t != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	j = u
d:
	return j
a:
	l = Fn25887(m, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		c = *(*int32)(unsafe.Add(a, uint32(b)+4))
		f = 1
		o = l ^ f
		*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(o)
		p = *(*int32)(unsafe.Add(a, uint32(b)+16))
		*(*int32)(unsafe.Add(a, uint32(c)+232)) = p
		q = *(*int32)(unsafe.Add(a, uint32(b)+20))
		r = int32(*(*uint16)(unsafe.Add(a, uint32(b+q<<(uint(f)%32)+536))))
		*(*int32)(unsafe.Add(a, uint32(c)+236)) = r
		goto b
	}
	return 0
c:
	j = -1
	goto d
}
func Fn25953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, h, i, c, j, k, l, n, o, p, q, r, s, t, u int32
	var f, v, w, x, d, y, z, A, B, C, D, E, F, G, e int32
	_, _, _ = o, w, F
	g = m.G0
	b = g + -64
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+52))
	c = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l0, l2, l4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
b:
	d = 0
	if l1 == d {
		e = d
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.T0[z].(func(*base.Module, int32))(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = d
c:
	m.G0 = b - -64
	return e
e:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+36))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn26714(m, b)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		e = D
		goto c
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	k = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.T0[r].(func(*base.Module, int32))(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+60))
	f = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, b, l3, l4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f != 0 {
		goto e
	}
	w = Fn26714(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26004(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, l, n, f, g, b, h, c, o, p, q, d, r, s, e int32
	var t, u, v, w, i, x, y int32
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l <= 0 {
		goto f
	}
c:
	y = m.G0
	m.G0 = y + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if l1 == 0 {
		goto g
	}
	Fn26561(m, 25708884)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g <= 0 {
		goto a
	}
	b = 0
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = 0
	if b < c {
		d = c
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if o <= b {
		d = c
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p+b<<2)))
	d = q
d:
	if d == l1 {
		goto i
	}
	i = b + 1
	if g != i {
		b = i
		goto h
	}
a:
	x = *(*int32)(unsafe.Add(a, _consts[195]))
	Fn27846(m, x)
	a = m.M
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto c
b:
	return
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn27077(m, r, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.T0[v].(func(*base.Module, int32))(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto a
}
func Fn26098(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, e, f, g, a, h int32
	if uint32(l0) <= 55295 {
		d = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[183]))))
		a = l0&31 + d<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[183]))))
			a = l0&31 + e<<2
		} else {
			if 1114111 < uint32(l0) {
				a = 3596
			} else {
				if 919551 < uint32(l0) {
					a = 13540
				} else {
					f = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[182]))))
					g = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[183]))))
					a = l0&31 + g<<2
				}
			}
		}
	}
	h = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[183]))))
	return h & 3
}
func Fn26099(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, e, f, g, a, h int32
	if uint32(l0) <= 55295 {
		d = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[183]))))
		a = l0&31 + d<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[183]))))
			a = l0&31 + e<<2
		} else {
			if 1114111 < uint32(l0) {
				a = 3596
			} else {
				if 919551 < uint32(l0) {
					a = 13540
				} else {
					f = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[182]))))
					g = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[183]))))
					a = l0&31 + g<<2
				}
			}
		}
	}
	h = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[183]))))
	return h & 7
}
func Fn26119(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, h, b, d, i, j int32
	if uint32(l0) <= 55295 {
		e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[196]))))
		b = l0&31 + e<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[196]))))
			b = l0&31 + f<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 6052
			} else {
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[197]))))
				h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+g<<1)+uint32(_consts[196]))))
				b = l0&31 + h<<2
			}
		}
	}
	d = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b<<(uint(d)%32))+uint32(_consts[196]))))
	j = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[198])))
	return j & d
}
func Fn26383(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, o, e, p, f, g, c, h, i, q, d, j, k, r, l, s int32
	var n int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if o != 0 {
		e = 128
	} else {
		e = 2040
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b+l1>>14<<1+e))))
	f = int32(*(*int16)(unsafe.Add(a, uint32(b+int32(uint32(l1)>>8)&62+p<<1))))
	g = f & 65535
	c = int32(uint32(l1) >> 4)
	h = c & 31
	if 0 <= f {
		i = 1
		q = int32(*(*uint16)(unsafe.Add(a, uint32(b+h<<(uint(i)%32)+g<<(uint(i)%32)))))
		n = q
	} else {
		d = 1
		j = 2
		k = b + g&32767<<(uint(d)%32) + c&24<<(uint(d)%32) + int32(uint32(h)>>(uint(j)%32))&6
		r = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
		l = c & 7 << (uint(d) % 32)
		s = int32(*(*uint16)(unsafe.Add(a, uint32(k+l)+2)))
		n = r<<(uint(l+j)%32)&196608 | s
	}
	return n + l1&15
}
func Fn26505(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, y, i, z, e, A, B, C, b, D, n, f, o, j, k, p int32
	var c, g, q, r, s, t, l, u, v, d, w, x, E, F, G int32
	h = 0
	y = m.G0
	i = y - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if z <= h {
		goto c
	}
d:
	m.G0 = i + 16
	return
c:
	e = i + 8
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(e))) = 23950596
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < A {
		goto b
	}
	if l1 == 0 {
		goto e
	}
	b = l1
f:
	D = Fn28022(m, b)
	a = m.M
	n = Fn28010(m, b, 95, D+1)
	a = m.M
	if n != 0 {
		goto g
	}
	f = 0
h:
	if f <= 0 {
		goto b
	}
	o = 0
	if b == o {
		goto i
	}
	j = b
	k = 9006375
	p = 4
j:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if g == 0 {
		goto k
	}
	if c&255 == 0 {
		goto l
	}
	if uint32((g-65)&255) < 26 {
		goto m
	}
	r = g
n:
	if uint32((c-65)&255) < 26 {
		goto o
	}
	s = c
p:
	t = r - s&255
	if t != 0 {
		v = t
		goto q
	}
	l = 1
	u = p - l
	if u != 0 {
		j = j + l
		k = k + l
		p = u
		goto j
	}
	v = 0
q:
	d = v
a:
	if d != 0 {
		goto r
	}
	w = 3
s:
	if d != 0 {
		goto t
	}
	x = f - 3
u:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	m.T0[F].(func(*base.Module, int32, int32, int32))(m, e, b+w, x)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto v
	}
b:
	goto d
e:
	B = Fn25585(m)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		b = B
		goto f
	}
v:
	return
g:
	f = n - b
	goto h
i:
	d = -1
	goto a
k:
	if c&255 != 0 {
		goto w
	}
	q = 0
x:
	d = q
	goto a
w:
	q = -1
	goto x
l:
	d = 1
	goto a
m:
	r = g | 32
	goto n
o:
	s = c | 32
	goto p
r:
	w = o
	goto s
t:
	x = f
	goto u
}
func Fn26742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.M
	var b, d, r, s, f, t, e, h, i, g, j, k, l, n, o, p int32
	var q, a int32
	b = -1
	if l3 == 0 {
		a = b
		goto a
	}
	if l2 < 0 {
		a = b
		goto a
	}
	if l1 == 0 {
		a = b
		goto a
	}
	d = int32(*(*int16)(unsafe.Add(c, uint32(l0)+4)))
	if d&1 != 0 {
		a = b
		goto a
	}
	if l3 < 0 {
		goto b
	}
c:
	s = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	if d&2 != 0 {
		goto d
	}
	f = s
e:
	t = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if d < 0 {
		goto f
	}
	e = d >> 5
g:
	if l4 < e {
		goto h
	}
	h = e
i:
	i = 0
	if i <= l4 {
		goto j
	}
	g = i
k:
	j = e - g
	if l5 < j {
		goto l
	}
	k = j
m:
	l = 0
	if l <= l5 {
		goto n
	}
	n = l
o:
	o = 1
	p = Fn26957(m, f+g<<1, n, l1+l2<<(uint(o)%32), l3)
	c = m.M
	if p != 0 {
		goto p
	}
	q = -1
q:
	a = q
a:
	return a
b:
	r = int32(*(*uint16)(unsafe.Add(c, uint32(l1+l2<<1))))
	if r == 0 {
		a = b
		goto a
	}
	goto c
d:
	f = l0 + 6
	goto e
f:
	e = t
	goto g
h:
	h = l4
	goto i
j:
	g = h
	goto k
l:
	k = l5
	goto m
n:
	n = k
	goto o
p:
	q = (p - f) >> (uint(o) % 32)
	goto q
}
func Fn26765(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, b, p, z, q, A, f, g, B, h, r, C, s, D, t int32
	var u, i, j, k, v, w, x, l, y, n, e, o int32
	d = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == b {
		goto d
	}
	if c == 0 {
		o = d
		goto b
	}
	if b == 0 {
		o = d
		goto b
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if p&1 != 0 {
		goto e
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if q&1 != 0 {
		e = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = base.I32_extend16_s(p)
	if f < 0 {
		goto f
	}
	g = f >> 5
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = base.I32_extend16_s(q)
	if h < 0 {
		goto h
	}
	r = h >> 5
i:
	if g != r {
		e = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f&2 != 0 {
		goto j
	}
	s = C
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if h&2 != 0 {
		goto l
	}
	t = D
m:
	u = g << 1
	i = 0
	if u == i {
		n = i
		goto c
	}
	j = s
	k = t
	v = u
n:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if w == x {
		goto o
	}
	n = w - x
c:
	e = base.B2i32(n == 0)
a:
	o = e & 1
b:
	return o
d:
	return 1
e:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	e = z
	goto a
f:
	g = A
	goto g
h:
	r = B
	goto i
j:
	s = c + 6
	goto k
l:
	t = b + 6
	goto m
o:
	l = 1
	y = v - l
	if y != 0 {
		j = j + l
		k = k + l
		v = y
		goto n
	}
	n = i
	goto c
}
func Fn26896(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, o, g, f, h, p, q, i, r, s, t, j, u, k, l, n int32
	var c, d, e int32
	b = 0
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b < o {
		c = b
		d = b
		e = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = g & 268435455
	switch int32(uint32(g)>>28) - 8 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
	k = 0
	l = k
	n = k
d:
	c = 0
	d = l
	e = n
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	return
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	j = t + f<<1
	u = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	l = j + 2
	n = u
	goto d
b:
	if f != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		q = *(*int32)(unsafe.Add(a, uint32(p)+4))
		i = q + f<<2
		r = *(*int32)(unsafe.Add(a, uint32(i)))
		c = i + 4
		d = 0
		e = r
		goto a
	}
	h = 0
	c = h
	d = h
	e = b
	goto a
}
func Fn26914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, v, c, w, x, o, y, z, A, B, g, p, C, q, r, k int32
	var D, E, F, d, h, s, G, i, b, H, e, I, l, J, j, K int32
	var t, u, L, f int32
	n = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l4)))
	if n < w {
		f = n
		goto a
	}
	if l1 < 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = base.I32_div_s(x, int32(2))
	if l1 < o {
		goto e
	}
	g = l1 - o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if p == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = C
g:
	if g < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8
	f = -1
a:
	m.G0 = c + 16
	return f
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	f = -1
	goto a
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y+l1<<3)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A+l1<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = B - 1
	f = 0
	goto a
f:
	q = 0
	goto g
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	k = 0
	if g < k {
		d = k
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if D <= g {
		d = k
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E+g<<2)))
	d = F
c:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	s = c + 12
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if i < h {
		goto i
	}
	b = i >> 5
j:
	H = *(*int32)(unsafe.Add(a, uint32(l4)))
	if H <= 0 {
		goto k
	}
	t = b
l:
	u = t
m:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	f = u
	goto a
i:
	b = G
	goto j
k:
	if i&1 != 0 {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	if b <= 0 {
		j = e
		goto b
	}
	if h < b {
		j = e
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&2 != 0 {
		goto o
	}
	l = I
p:
	if l == e {
		j = e
		goto b
	}
	Fn26969(m, e, l, b)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	j = J
b:
	K = Fn26973(m, j, h, b, l4)
	a = m.M
	t = K
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	u = b
	goto m
o:
	l = d + 6
	goto p
}
func Fn26916(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, i, j, c, k, d, e, l, n, o, p, q, r, s, f int32
	var g int64
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24328680
	if l1 == b {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		g = 4294967295
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = g
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		i = base.I32_div_s(h, int32(2))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i - 1
		j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		c = *(*int32)(unsafe.Add(a, uint32(j)+44))
		if c == 0 {
			d = 0
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(c)+4))
			d = k
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
		e = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = -4294967296
		l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if l < e {
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			o = *(*int32)(unsafe.Add(a, uint32(n)+8))
			p = *(*int32)(unsafe.Add(a, uint32(o+0)))
			*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
			q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			r = *(*int32)(unsafe.Add(a, uint32(q)+8))
			s = *(*int32)(unsafe.Add(a, uint32(r+4)))
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s - 1
		}
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f
	return l0
}
func Fn26995(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var e, i, f, c, b, j, k, g, l, h, d int32
	e = 0
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e < i {
		d = e
		goto a
	}
	if 18446744071562067967 <= uint64(l2-2147483648) {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	return 0
a:
	return d
d:
	b = Fn26993(m, l0, 480, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < k {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 24330372
	g = base.I32_wrap_i64(l2)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	if l2 < 0 {
		goto f
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h + 240
	d = b
	goto a
b:
	if l2 == 0 {
		goto h
	}
	f = l1
i:
	if l1 != 0 {
		goto j
	}
	c = f
k:
	if c != 0 {
		goto d
	}
	goto c
h:
	f = 24330368
	goto i
j:
	c = l1
	goto k
e:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l | 2
	goto g
}
func Fn27035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, o, b, p, q, r, c, s, t, d, h, i, e, j, u, k int32
	var v, w, l, x, f, n, y, z int32
	_ = y
	g = 0
	o = m.G0
	b = o + -64
	m.G0 = b
	if l1 != 0 {
		goto b
	}
c:
	m.G0 = b - -64
	return
b:
	p = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l1, b, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if d < 0 {
		goto d
	}
	h = d >> 5
e:
	if 0 < h {
		goto f
	}
g:
	y = Fn26714(m, b)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto c
	}
a:
	return
d:
	h = t
	goto e
f:
	i = d
	e = g
	j = g
h:
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if i&2 != 0 {
		goto i
	}
	k = u
j:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(k+e))))
	Fn27033(m, l0, v, 1, l2, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = j + 1
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if f < 0 {
		goto k
	}
	n = f >> 5
l:
	if l < n {
		i = f
		e = e + 2
		j = l
		goto h
	}
	goto g
i:
	k = c + 6
	goto j
k:
	n = x
	goto l
}
func Fn27188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, i, b, e, f, j, g, h, k, l, n, o, d int32
	c = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	if l0 == c {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 0
	if base.B2i32(l1 < e)&base.B2i32(f <= l1) == f {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = 0
	if base.B2i32(l2 < g)&base.B2i32(h <= l2) == h {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l+l1<<2)))
	o = *(*int32)(unsafe.Add(a, uint32(n+l2<<3)+4))
	d = o
a:
	m.G0 = b + 32
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e - 1
	Fn27145(m, l0+100, 8954049, b+16)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		d = c
		goto a
	}
d:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g - 1
	Fn27145(m, l0+100, 8954085, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	d = c
	goto a
}
func Fn27190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, d, e, f, j, g, h, k, l, n, o, c int32
	i = m.G0
	b = i - 32
	m.G0 = b
	d = 1
	if l0 == 0 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 0
	if base.B2i32(l1 < e)&base.B2i32(f <= l1) == f {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = 0
	if base.B2i32(l2 < g)&base.B2i32(h <= l2) == h {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l+l1<<2)))
	o = *(*int32)(unsafe.Add(a, uint32(n+l2<<3)))
	c = base.B2i32(o == -1)
a:
	m.G0 = b + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e - 1
	Fn27145(m, l0+100, 8954049, b+16)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		c = d
		goto a
	}
d:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g - 1
	Fn27145(m, l0+100, 8954085, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	c = d
	goto a
}
func Fn27345(m *base.Module, l0 int32, l1 int32) int32 {
	k := m.M
	var e, a, b, l, f, g, h, c, i, j, d int32
	_ = l
	if l1 <= 0 {
		d = l0
		goto a
	}
	e = l1
	a = l0
e:
	b = int32(*(*int8)(unsafe.Add(k, uint32(a))))
	if 0 <= b {
		goto f
	}
	l = base.B2i32(uint32((b+95)&255) < 63)
	if uint32((b+95)&255) < 63 {
		goto c
	}
	if uint32(e) < 2 {
		goto c
	}
	if 31 <= uint32((b+127)&255) {
		goto g
	}
d:
	f = 2
	g = int32(*(*int8)(unsafe.Add(k, uint32(a)+1)))
	if g < -3 {
		c = f
		goto b
	}
	if uint32((g+-64)&255) < 63 {
		c = f
		goto b
	}
	d = a
a:
	return d - l0
h:
	d = i
	goto a
b:
	i = a + c
	j = e - c
	if 0 < j {
		e = j
		a = i
		goto e
	}
	goto h
f:
	if b != 0 {
		c = 1
		goto b
	}
	d = a
	goto a
c:
	h = 1
	if uint32((b+95)&255) < 63 {
		c = h
		goto b
	}
	if uint32(e) < 2 {
		d = a
		goto a
	}
	c = h
	goto b
g:
	if 28 < uint32((b+32)&255) {
		d = a
		goto a
	}
	goto d
	goto d
}
func Fn27361(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, d, h, i, j, e, k, l, n, f, a, c int32
	if l0 == 0 {
		c = -1
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch g {
	case 0:
		goto e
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
	default:
	}
a:
	d = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = Fn15092(m, h, l1, d)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if 0 < i {
		c = d
		goto d
	}
	e = Fn15016(m)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if e != 0 {
		goto k
	}
	f = 0
l:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = f
	a = 2
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = a
	c = -1
d:
	return c
j:
	if 64 <= uint32(l2) {
		goto a
	}
	a = 1
	goto b
i:
	if 48 <= uint32(l2) {
		goto a
	}
	a = 1
	goto b
h:
	if 32 <= uint32(l2) {
		goto a
	}
	a = 1
	goto b
g:
	if 28 <= uint32(l2) {
		goto a
	}
	a = 1
	goto b
f:
	if 20 <= uint32(l2) {
		goto a
	}
	a = 1
	goto b
e:
	if 16 <= uint32(l2) {
		goto a
	}
	a = 1
	goto b
c:
	return 0
k:
	l = Fn15021(m, e)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	f = l
	goto l
}
func Fn27521(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var c, e, bD, bE, P, bF, f, Q, R, bG, bH, S, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, u, v, p, q, ae, r, bI, af, d int32
	var b, w, x, y, z, A, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, g, au, av, h, aw, ax, i, ay, az, j, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, B, C, D, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var E, F, G, a5, a6, a7, a8, a9, ba, bb, H, I, J, bc, bd, be int32
	var bf, bg, bh, K, L, N, bi, bj, bk, bJ, bl, bK, bm, bL, bn, bM int32
	var bo, bN, bp, bO, bq, bP, br, bQ, bs, bR, bt, bS, bu, bT, bv, bU int32
	var bw, bV, bx, bW, by, bX, bY, O, bz, s, bZ, bA, bB, b0, o, n int32
	var b1, t, b2, b3, b4, bC int32
	var b5, b6, b7, b8, l, k int64
	c = m.G0
	e = c + -64
	m.G0 = e
	if l1 != 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 7719281312240119090
		*(*int64)(unsafe.Add(a, uint32(e))) = 3684054920433006693
		*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
		bD = *(*int32)(unsafe.Add(a, uint32(l3)))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = bD
		b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(e)+56)) = b5
		b6 = *(*int64)(unsafe.Add(a, uint32(l3+4)))
		*(*int64)(unsafe.Add(a, uint32(e)+20)) = b6
		b7 = *(*int64)(unsafe.Add(a, uint32(l3+12)))
		*(*int64)(unsafe.Add(a, uint32(e)+28)) = b7
		b8 = *(*int64)(unsafe.Add(a, uint32(l3+20)))
		*(*int64)(unsafe.Add(a, uint32(e)+36)) = b8
		bE = *(*int32)(unsafe.Add(a, uint32(l3+28)))
		*(*int32)(unsafe.Add(a, uint32(e)+44)) = bE
		P = base.I32_wrap_i64(l1)
		if P != 0 {
			base.MemoryFill(m, l0, int32(0), P)
		} else {
		}
		bF = m.G0
		f = bF + -64
		Q = *(*int32)(unsafe.Add(a, uint32(c+-4)))
		R = *(*int32)(unsafe.Add(a, uint32(c+-8)))
		bG = *(*int32)(unsafe.Add(a, uint32(c+-12)))
		bH = *(*int32)(unsafe.Add(a, uint32(c+-16)))
		S = *(*int32)(unsafe.Add(a, uint32(c+-20)))
		T = *(*int32)(unsafe.Add(a, uint32(c+-24)))
		U = *(*int32)(unsafe.Add(a, uint32(c+-28)))
		V = *(*int32)(unsafe.Add(a, uint32(c+-32)))
		W = *(*int32)(unsafe.Add(a, uint32(c+-36)))
		X = *(*int32)(unsafe.Add(a, uint32(c+-40)))
		Y = *(*int32)(unsafe.Add(a, uint32(c+-44)))
		Z = *(*int32)(unsafe.Add(a, uint32(c+-48)))
		aa = *(*int32)(unsafe.Add(a, uint32(c+-52)))
		ab = *(*int32)(unsafe.Add(a, uint32(c+-56)))
		ac = *(*int32)(unsafe.Add(a, uint32(c+-60)))
		ad = *(*int32)(unsafe.Add(a, uint32(e)))
		u = l0
		v = l0
		l = l1
		p = bG
		q = bH
		ae = 0
		for {
			if 63 < uint64(l) {
				d = u
				b = v
				w = ae
			} else {
				k = 0
				*(*int64)(unsafe.Add(a, uint32(f)+56)) = k
				*(*int64)(unsafe.Add(a, uint32(f)+48)) = k
				*(*int64)(unsafe.Add(a, uint32(f)+40)) = k
				*(*int64)(unsafe.Add(a, uint32(f)+32)) = k
				*(*int64)(unsafe.Add(a, uint32(f)+24)) = k
				*(*int64)(unsafe.Add(a, uint32(f)+16)) = k
				*(*int64)(unsafe.Add(a, uint32(f)+8)) = k
				*(*int64)(unsafe.Add(a, uint32(f))) = k
				r = 0
				for {
					bI = int32(*(*uint8)(unsafe.Add(a, uint32(u+r))))
					*(*uint8)(unsafe.Add(a, uint32(r+f))) = uint8(bI)
					af = r + 1
					if uint64(base.I64_extend_i32_u(af)) < uint64(l) {
						r = af
						continue
					}
					break
					break
				}
				d = f
				b = f
				w = v
			}
			x = Y
			y = Z
			z = X
			A = W
			ag = ad
			ah = ac
			ai = ab
			aj = V
			ak = T
			al = Q
			am = p
			an = q
			ao = S
			ap = aa
			aq = U
			ar = R
			as = -20
			for {
				at = y + ag
				g = 16
				au = base.I32_rotl(at^an, g)
				av = au + aj
				h = 12
				aw = base.I32_rotl(av^y, h)
				ax = aw + at
				i = 8
				ay = base.I32_rotl(ax^au, i)
				az = ay + av
				j = 7
				aA = base.I32_rotl(az^aw, j)
				aB = A + ap
				aC = base.I32_rotl(aB^al, g)
				aD = aC + ao
				aE = base.I32_rotl(aD^A, h)
				aF = aE + aB
				aG = aA + aF
				aH = z + ai
				aI = base.I32_rotl(aH^ar, g)
				aJ = aI + ak
				aK = base.I32_rotl(aJ^z, h)
				aL = aK + aH
				aM = base.I32_rotl(aL^aI, i)
				aN = base.I32_rotl(aG^aM, g)
				aO = x + ah
				aP = base.I32_rotl(aO^am, g)
				aQ = aP + aq
				aR = base.I32_rotl(aQ^x, h)
				aS = aR + aO
				aT = base.I32_rotl(aS^aP, i)
				aU = aT + aQ
				aV = aN + aU
				aW = base.I32_rotl(aV^aA, h)
				B = aW + aG
				C = base.I32_rotl(B^aN, i)
				D = C + aV
				aX = base.I32_rotl(D^aW, j)
				aY = base.I32_rotl(aC^aF, i)
				aZ = aY + aD
				a0 = base.I32_rotl(aZ^aE, j)
				a1 = a0 + aL
				a2 = base.I32_rotl(a1^aT, g)
				a3 = a2 + az
				a4 = base.I32_rotl(a3^a0, h)
				E = a4 + a1
				F = base.I32_rotl(E^a2, i)
				G = F + a3
				a5 = base.I32_rotl(G^a4, j)
				a6 = aJ + aM
				a7 = base.I32_rotl(a6^aK, j)
				a8 = a7 + aS
				a9 = base.I32_rotl(a8^ay, g)
				ba = a9 + aZ
				bb = base.I32_rotl(ba^a7, h)
				H = bb + a8
				I = base.I32_rotl(H^a9, i)
				J = I + ba
				bc = base.I32_rotl(J^bb, j)
				bd = base.I32_rotl(aR^aU, j)
				be = bd + ax
				bf = base.I32_rotl(be^aY, g)
				bg = bf + a6
				bh = base.I32_rotl(bg^bd, h)
				K = bh + be
				L = base.I32_rotl(K^bf, i)
				N = L + bg
				bi = base.I32_rotl(N^bh, j)
				bj = as + 2
				if bj != 0 {
					x = bi
					y = aX
					z = bc
					A = a5
					ag = K
					ah = H
					ai = E
					aj = G
					ak = N
					al = L
					am = F
					an = I
					ao = J
					ap = B
					aq = D
					ar = C
					as = bj
					continue
				}
				break
				break
			}
			bk = 4
			bJ = *(*int32)(unsafe.Add(a, uint32(d+bk)))
			bl = 8
			bK = *(*int32)(unsafe.Add(a, uint32(d+bl)))
			bm = 12
			bL = *(*int32)(unsafe.Add(a, uint32(d+bm)))
			bn = 16
			bM = *(*int32)(unsafe.Add(a, uint32(d+bn)))
			bo = 20
			bN = *(*int32)(unsafe.Add(a, uint32(d+bo)))
			bp = 24
			bO = *(*int32)(unsafe.Add(a, uint32(d+bp)))
			bq = 28
			bP = *(*int32)(unsafe.Add(a, uint32(d+bq)))
			br = 32
			bQ = *(*int32)(unsafe.Add(a, uint32(d+br)))
			bs = 36
			bR = *(*int32)(unsafe.Add(a, uint32(d+bs)))
			bt = 40
			bS = *(*int32)(unsafe.Add(a, uint32(d+bt)))
			bu = 44
			bT = *(*int32)(unsafe.Add(a, uint32(d+bu)))
			bv = 48
			bU = *(*int32)(unsafe.Add(a, uint32(d+bv)))
			bw = 52
			bV = *(*int32)(unsafe.Add(a, uint32(d+bw)))
			bx = 56
			bW = *(*int32)(unsafe.Add(a, uint32(d+bx)))
			by = 60
			bX = *(*int32)(unsafe.Add(a, uint32(d+by)))
			bY = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(b))) = bY ^ (K + ad)
			*(*int32)(unsafe.Add(a, uint32(b+by))) = bX ^ (L + Q)
			*(*int32)(unsafe.Add(a, uint32(b+bx))) = bW ^ (C + R)
			*(*int32)(unsafe.Add(a, uint32(b+bw))) = bV ^ (F + p)
			*(*int32)(unsafe.Add(a, uint32(b+bv))) = bU ^ (I + q)
			*(*int32)(unsafe.Add(a, uint32(b+bu))) = bT ^ (J + S)
			*(*int32)(unsafe.Add(a, uint32(b+bt))) = bS ^ (N + T)
			*(*int32)(unsafe.Add(a, uint32(b+bs))) = bR ^ (D + U)
			*(*int32)(unsafe.Add(a, uint32(b+br))) = bQ ^ (G + V)
			*(*int32)(unsafe.Add(a, uint32(b+bq))) = bP ^ (a5 + W)
			*(*int32)(unsafe.Add(a, uint32(b+bp))) = bO ^ (bc + X)
			*(*int32)(unsafe.Add(a, uint32(b+bo))) = bN ^ (bi + Y)
			*(*int32)(unsafe.Add(a, uint32(b+bn))) = bM ^ (aX + Z)
			*(*int32)(unsafe.Add(a, uint32(b+bm))) = bL ^ (B + aa)
			*(*int32)(unsafe.Add(a, uint32(b+bl))) = bK ^ (E + ab)
			*(*int32)(unsafe.Add(a, uint32(b+bk))) = bJ ^ (H + ac)
			O = q + 1
			bz = p + base.B2i32(O == 0)
			if uint64(l) <= 64 {
				break
			}
			bB = -64
			u = d - bB
			v = b - bB
			l = l + -64
			p = bz
			q = O
			ae = w
			continue
			break
		}
		if uint64(l) <= 63 {
			s = 0
			for {
				bZ = int32(*(*uint8)(unsafe.Add(a, uint32(s+b))))
				*(*uint8)(unsafe.Add(a, uint32(s+w))) = uint8(bZ)
				bA = s + 1
				if uint32(bA) < uint32(base.I32_wrap_i64(l)) {
					s = bA
					continue
				}
				break
				break
			}
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(c+-12))) = bz
		*(*int32)(unsafe.Add(a, uint32(c+-16))) = O
		b0 = m.G0
		o = b0 - 16
		*(*int32)(unsafe.Add(a, uint32(o)+12)) = e
		n = 0
		for {
			b1 = *(*int32)(unsafe.Add(a, uint32(o)+12))
			t = 0
			*(*uint8)(unsafe.Add(a, uint32(b1+n))) = uint8(t)
			b2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
			*(*uint8)(unsafe.Add(a, uint32(b2+n+1))) = uint8(t)
			b3 = *(*int32)(unsafe.Add(a, uint32(o)+12))
			*(*uint8)(unsafe.Add(a, uint32(b3+n+2))) = uint8(t)
			b4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
			*(*uint8)(unsafe.Add(a, uint32(b4+n+3))) = uint8(t)
			bC = n + 4
			if 64 != bC {
				n = bC
				continue
			}
			break
			break
		}
	} else {
	}
	m.G0 = e - -64
	return 0
}
func Fn27529(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, c, k, l, e, n, o, f, p, q, r, g, s, t int32
	var u, h, v, w, i, x, y, z, A, B int32
	d = 0
	j = m.G0
	b = j - 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(d)
	c = d
	for {
		k = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = l + c
		n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		f = o + c
		p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		q = k | (n ^ p)
		*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(q)
		r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
		g = 1
		s = int32(*(*uint8)(unsafe.Add(a, uint32(e+g))))
		t = int32(*(*uint8)(unsafe.Add(a, uint32(f+g))))
		u = r | (s ^ t)
		*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(u)
		h = c + 2
		if h != 16 {
			c = h
			continue
		}
		break
		break
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(v)
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	i = 1
	x = w - i
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(x)
	y = int32(*(*uint16)(unsafe.Add(a, _consts[199])))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	A = int32(uint32(y)>>2) ^ int32(uint32(z)>>15)
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(A)
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	return B - i
}
func Fn27530(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, c, k, l, e, n, o, f, p, q, r, g, s, t int32
	var u, h, v, w, i, x, y, z, A, B int32
	d = 0
	j = m.G0
	b = j - 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(d)
	c = d
	for {
		k = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = l + c
		n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		f = o + c
		p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		q = k | (n ^ p)
		*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(q)
		r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
		g = 1
		s = int32(*(*uint8)(unsafe.Add(a, uint32(e+g))))
		t = int32(*(*uint8)(unsafe.Add(a, uint32(f+g))))
		u = r | (s ^ t)
		*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(u)
		h = c + 2
		if h != 32 {
			c = h
			continue
		}
		break
		break
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(v)
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	i = 1
	x = w - i
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(x)
	y = int32(*(*uint16)(unsafe.Add(a, _consts[199])))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	A = int32(uint32(y)>>2) ^ int32(uint32(z)>>15)
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(A)
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	return B - i
}
func Fn27531(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var j, r, J, s, t, d, K, k, e, u, f, v, w, x, b, l int32
	var y, g, c, L, h, N, O, z, A, P, Q, R, B, C, S, T int32
	var U, D, E, V, W, X, n, o, i, p, F, Y, Z, aa, q, G int32
	var ab, H, I int32
	j = base.I32_wrap_i64(l2)
	r = l0 + 228
	J = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if J != 0 {
		goto b
	}
	t = 0
c:
	if j != 0 {
		goto d
	}
e:
	return t
b:
	Fn27435(m, l0)
	a = m.M
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0+224))) = s
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(s)
	t = -1
	goto c
d:
	d = l0 + 224
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	k = K
	e = 0
f:
	if k == 168 {
		goto g
	}
	f = k
h:
	v = l1 + e
	w = 168 - f
	x = j - e
	if uint32(w) < uint32(x) {
		goto i
	}
	b = x
j:
	l = 0
	if b == l {
		goto a
	}
	y = b & 3
	if 4 <= uint32(b) {
		goto k
	}
	o = l
l:
	i = l0 + (f + o)
	p = v + o
	F = y
m:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aa = Y ^ Z
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aa)
	q = 1
	G = F - q
	if G != 0 {
		i = i + q
		p = p + q
		F = G
		goto m
	}
a:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	H = ab + b
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	I = b + e
	if uint32(I) < uint32(j) {
		k = H
		e = I
		goto f
	}
	goto e
g:
	Fn27435(m, l0)
	a = m.M
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	f = u
	goto h
i:
	b = w
	goto j
k:
	g = l
n:
	c = g + (l0 + f)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	h = v + g
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	O = L ^ N
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(O)
	z = 1
	A = c + z
	P = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h+z))))
	R = P ^ Q
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(R)
	B = 2
	C = c + B
	S = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h+B))))
	U = S ^ T
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(U)
	D = 3
	E = c + D
	V = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h+D))))
	X = V ^ W
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(X)
	n = g + 4
	if b&-4 != n {
		g = n
		goto n
	}
	if y == 0 {
		goto a
	}
	o = n
	goto l
}
func Fn27536(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var j, r, J, s, t, d, K, k, e, u, f, v, w, x, b, l int32
	var y, g, c, L, h, N, O, z, A, P, Q, R, B, C, S, T int32
	var U, D, E, V, W, X, n, o, i, p, F, Y, Z, aa, q, G int32
	var ab, H, I int32
	j = base.I32_wrap_i64(l2)
	r = l0 + 228
	J = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if J != 0 {
		goto b
	}
	t = 0
c:
	if j != 0 {
		goto d
	}
e:
	return t
b:
	Fn27435(m, l0)
	a = m.M
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0+224))) = s
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(s)
	t = -1
	goto c
d:
	d = l0 + 224
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	k = K
	e = 0
f:
	if k == 136 {
		goto g
	}
	f = k
h:
	v = l1 + e
	w = 136 - f
	x = j - e
	if uint32(w) < uint32(x) {
		goto i
	}
	b = x
j:
	l = 0
	if b == l {
		goto a
	}
	y = b & 3
	if 4 <= uint32(b) {
		goto k
	}
	o = l
l:
	i = l0 + (f + o)
	p = v + o
	F = y
m:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aa = Y ^ Z
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aa)
	q = 1
	G = F - q
	if G != 0 {
		i = i + q
		p = p + q
		F = G
		goto m
	}
a:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	H = ab + b
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	I = b + e
	if uint32(I) < uint32(j) {
		k = H
		e = I
		goto f
	}
	goto e
g:
	Fn27435(m, l0)
	a = m.M
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	f = u
	goto h
i:
	b = w
	goto j
k:
	g = l
n:
	c = g + (l0 + f)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	h = v + g
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	O = L ^ N
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(O)
	z = 1
	A = c + z
	P = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h+z))))
	R = P ^ Q
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(R)
	B = 2
	C = c + B
	S = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h+B))))
	U = S ^ T
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(U)
	D = 3
	E = c + D
	V = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h+D))))
	X = V ^ W
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(X)
	n = g + 4
	if b&-4 != n {
		g = n
		goto n
	}
	if y == 0 {
		goto a
	}
	o = n
	goto l
}
func Fn27596(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, E, f, p, F, q, g, r, G, H, h, s, I, i int64
	var t, J, j, u, K, L, v int64
	var k, c, N, w, b, l, x, O, P, y, Q, R, S, z, T, U int32
	var A, V, W, B, X, Y, C, Z, aa, ab, D, ac, n, ad, ae, af int32
	var ag, ah, ai, aj, ak int32
	o = 24
	k = Fn28044(m, base.I32_wrap_i64(o))
	a = m.M
	if k == 0 {
		w = 0
		goto b
	}
	c = Fn28044(m, 24)
	a = m.M
	if c != 0 {
		goto n
	}
	Fn28045(m, k)
	a = m.M
	b = 0
o:
	if b == 0 {
		goto p
	}
	x = 4
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if O != 1 {
		goto c
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+16))
	e = d + base.I64_extend_i32_u(x)
	if uint64(e) < uint64(d) {
		goto c
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(e) <= uint64(E) {
		goto q
	}
c:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(P)
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if R != 1 {
		goto e
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(f) {
		goto e
	}
	p = f + 4
	F = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(p) <= uint64(F) {
		goto r
	}
e:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(S)
f:
	q = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if l2 != 0 {
		goto s
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if X != 1 {
		goto g
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(i) {
		goto g
	}
	t = i + 4
	J = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(t) <= uint64(J) {
		goto t
	}
g:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Y)
h:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aa != 1 {
		goto i
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(j) {
		goto i
	}
	u = j + 4
	K = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(u) <= uint64(K) {
		goto u
	}
i:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ab)
a:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ac == 0 {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ag == 1 {
		goto w
	}
	v = 0
x:
	ah = Fn27658(m, l0, af, v)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto y
	}
	if b != 0 {
		goto z
	}
A:
	return ah
b:
	b = w
	goto o
n:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(int32(1))
	w = c
	goto b
p:
	l = l0 + 8
	if l != 0 {
		goto B
	}
C:
	return -1
B:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = 14
	goto C
q:
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	base.MemoryCopy(m, y+base.I32_wrap_i64(d), int32(9357260), x)
	goto d
r:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(z+base.I32_wrap_i64(f)))) = Q
	goto f
s:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if T != 1 {
		goto j
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551607 < uint64(g) {
		goto j
	}
	r = g + 8
	G = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(r) <= uint64(G) {
		goto D
	}
j:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(U)
k:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if V != 1 {
		goto l
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551607 < uint64(h) {
		goto l
	}
	s = h + 8
	I = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(s) <= uint64(I) {
		goto E
	}
l:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(W)
m:
	goto a
D:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if A == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(A+base.I32_wrap_i64(g)))) = q
	goto k
E:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if B == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(B+base.I32_wrap_i64(h)))) = H
	goto m
t:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if C == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(C+base.I32_wrap_i64(i)))) = base.I32_wrap_i64(q)
	goto h
u:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if D == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(D+base.I32_wrap_i64(j)))) = Z
	goto a
v:
	n = l0 + 8
	if n != 0 {
		goto F
	}
G:
	if b != 0 {
		goto H
	}
I:
	return -1
F:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = 20
	goto G
H:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ad == 1 {
		goto J
	}
K:
	Fn28045(m, b)
	a = m.M
	goto I
J:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn28045(m, ae)
	a = m.M
	goto K
w:
	L = *(*int64)(unsafe.Add(a, uint32(b)+16))
	v = L
	goto x
y:
	return 0
z:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aj == 1 {
		goto L
	}
M:
	Fn28045(m, b)
	a = m.M
	goto A
L:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn28045(m, ak)
	a = m.M
	goto M
}
func Fn27638(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var j int64
	var k, c, l, d, e, g, h, n, o, b, p, q, i, r, s, f int32
	var t, u int32
	j = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(l1) < uint64(j) {
		goto b
	}
c:
	c = l0 + 8
	if c != 0 {
		goto d
	}
e:
	return -1
a:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if l&2 != 0 {
		goto f
	}
	e = 0
	g = l0 + 8
	h = Fn27608(m, l0, l1, e, g)
	a = m.M
	if h == e {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+48))
	o = Fn27738(m, n, 0, e, g)
	a = m.M
	b = o
h:
	if b == 0 {
		goto i
	}
	if l2 != 0 {
		goto j
	}
	i = 0
k:
	r = Fn28022(m, b)
	a = m.M
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+b-1))))
	if i != base.B2i32(s == 47) {
		goto l
	}
	t = Fn27671(m, l0, l1, l2, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto m
	}
	return t
b:
	if l2 == 0 {
		goto a
	}
	k = Fn28022(m, l2)
	a = m.M
	if uint32(k) < 65536 {
		goto a
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 18
	goto e
f:
	d = l0 + 8
	if d != 0 {
		goto n
	}
o:
	return -1
n:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 25
	goto o
g:
	b = 0
	goto h
i:
	return -1
j:
	p = Fn28022(m, l2)
	a = m.M
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+l2-1))))
	i = base.B2i32(q == 47)
	goto k
l:
	f = l0 + 8
	if f != 0 {
		goto p
	}
q:
	return -1
p:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 18
	goto q
m:
	return 0
}
func Fn27707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, d, h, c, l, i, n, b, f, e int32
	var o, j, p, g int64
	_ = p
	k = m.G0
	d = k - 16
	m.G0 = d
	if l0 == 0 {
		goto c
	}
	o = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = o
	h = 8
	c = l0 + h
	j = m.T0[l2].(func(*base.Module, int32, int32, int32, int64, int32) int64)(m, l1, l3, d+h, 8, 14)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if j < 0 {
		goto d
	}
	b = Fn28044(m, 64)
	a = m.M
	if b == 0 {
		goto e
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 4294967296
	Fn1631(m, b+12)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(f)
f:
	if b == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j & 9223372036854726911
	e = b
a:
	m.G0 = d + 16
	return e
c:
	e = 0
	goto a
b:
	return 0
d:
	i = 0
	if c != 0 {
		goto h
	}
i:
	p = m.T0[l2].(func(*base.Module, int32, int32, int32, int64, int32) int64)(m, l1, l3, c, 12, 4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = i
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = 18
	goto i
e:
	Fn27619(m, c, 14, 0)
	a = m.M
	goto f
g:
	e = 0
	goto a
}
func Fn27714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, c, j, f, d, g, h, k, l, i int32
	if l2 != 1 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	if l4 != 0 {
		goto c
	}
a:
	e = l0 + 8
	if e != 0 {
		goto d
	}
e:
	return 0
c:
	b = l0 + 8
	if l3&1 != 0 {
		goto f
	}
	c = Fn28044(m, 28)
	a = m.M
	if c == 0 {
		goto g
	}
	j = Fn28022(m, l4)
	a = m.M
	f = j + 1
	d = Fn28044(m, f)
	a = m.M
	if d == 0 {
		goto b
	}
	if f == 0 {
		goto b
	}
	base.MemoryCopy(m, d, l4, f)
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d == 0 {
		goto h
	}
	g = c + 16
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	h = Fn27707(m, l0, l1, 18437, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto i
	}
	if h != 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn28045(m, l)
	a = m.M
	Fn28045(m, c)
	a = m.M
	i = 0
k:
	return i
d:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 18
	goto e
f:
	if b != 0 {
		goto l
	}
m:
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 24
	goto m
g:
	if b != 0 {
		goto n
	}
o:
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 14
	goto o
h:
	if b != 0 {
		goto p
	}
q:
	Fn28045(m, c)
	a = m.M
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 14
	goto q
i:
	return 0
j:
	i = h
	goto k
}
func Fn27815(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, c, d, e, f, g, l, n, o, h, i, j int32
	k = m.G0
	b = k - 16
	m.G0 = b
	c = Fn27799(m, l0, b+8, 25711564, 25711568, 1)
	a = m.M
	if c == -1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[200]))
	e = Fn27799(m, l1, b+12, 25711556, 25711560, 1)
	a = m.M
	if e == -1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[201]))
	g = 0
	l = Fn28022(m, d)
	a = m.M
	n = Fn28022(m, f)
	a = m.M
	o = m.Wasi_snapshot_preview1.Path_rename(m, c, d, l, e, f, n)
	a = m.M
	h = o & 65535
	if h == g {
		i = g
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = h
	i = -1
b:
	j = i
c:
	m.G0 = b + 16
	return j
a:
	*(*int32)(unsafe.Add(a, _consts[37])) = 44
	j = -1
	goto c
}
func Fn27823(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, l, b, c, h, i, e, j, f, n, k, g int32
	d = *(*int32)(unsafe.Add(a, _consts[202]))
	if d != 0 {
		goto c
	}
	f = l1
d:
	if f == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[203]))
	k = d << 2
	g = Fn28047(m, n, k+4)
	a = m.M
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[203])) = g
	*(*int32)(unsafe.Add(a, _consts[202])) = d + 1
	*(*int32)(unsafe.Add(a, uint32(g+k))) = f
a:
	return
c:
	l = *(*int32)(unsafe.Add(a, _consts[203]))
	b = l1
	c = l
	h = d
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if l0 == i {
		goto f
	}
	if i != 0 {
		e = b
		goto b
	}
	if b == 0 {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	e = 0
b:
	j = h - 1
	if j != 0 {
		b = e
		c = c + 4
		h = j
		goto e
	}
	f = e
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn28045(m, l0)
	a = m.M
	return
}
func Fn27828(m *base.Module) {
	a := m.M
	var e, p, f, b, g, h, i, j, k, q, r, s, t, c, l, u int32
	var n, o, d, v int32
	_ = t
	e = *(*int32)(unsafe.Add(a, _consts[204]))
	if e != 0 {
		goto a
	}
b:
	v = 1
	*(*uint8)(unsafe.Add(a, _consts[205])) = uint8(v)
	return
a:
	p = *(*int32)(unsafe.Add(a, _consts[206]))
	f = e
	b = p
c:
	g = b - 1
	*(*int32)(unsafe.Add(a, _consts[206])) = g
	if 0 < b {
		goto d
	}
	n = f
e:
	o = 32
	*(*int32)(unsafe.Add(a, _consts[206])) = o
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, _consts[204])) = d
	if d != 0 {
		f = d
		b = o
		goto c
	}
	goto b
d:
	h = b
	i = g
f:
	j = *(*int32)(unsafe.Add(a, _consts[204]))
	k = 2
	q = *(*int32)(unsafe.Add(a, uint32(j+i<<(uint(k)%32)+132)))
	r = *(*int32)(unsafe.Add(a, uint32(j+h<<(uint(k)%32))))
	m.T0[r].(func(*base.Module, int32))(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	t = 25711604
	c = *(*int32)(unsafe.Add(a, _consts[206]))
	l = c - 1
	*(*int32)(unsafe.Add(a, _consts[206])) = l
	if 0 < c {
		h = c
		i = l
		goto f
	}
	u = *(*int32)(unsafe.Add(a, _consts[204]))
	n = u
	goto e
g:
	return
}
func Fn27976(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, I, J, K, L, l, b, n, q, r, g, s, t, d, u, o int32
	var v, c, N, e, w, O, P, Q, R, x, S, T, U, h, y, i int32
	var z, V, W, X, Y, A, B, Z, C, D, E, F, aa, G, f, H int32
	var j, k int64
	_ = T
	p = 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if 0 <= I {
		goto d
	}
	z = p
e:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if W&128 != 0 {
		goto f
	}
	B = p
g:
	j = m.T0[V].(func(*base.Module, int32, int64, int32) int64)(m, l0, 0, B)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto h
	}
	if j < 0 {
		k = j
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if C != 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if D == 0 {
		k = j
		goto c
	}
	E = D
	F = 20
j:
	aa = *(*int32)(unsafe.Add(a, uint32(F+l0)))
	k = j + base.I64_extend_i32_s(aa-E)
c:
	if z == 0 {
		goto k
	}
l:
	if 2147483648 <= k {
		goto m
	}
	return base.I32_wrap_i64(k)
d:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	K = 25711912
	L = *(*int32)(unsafe.Add(a, _consts[207]))
	if L != K {
		goto n
	}
o:
	l = *(*int32)(unsafe.Add(a, _consts[208]))
	if J&-1073741825 == l {
		i = 0
		goto b
	}
	b = l0 + 68
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		goto p
	}
	q = l
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	r = 1
	if n == 0 {
		i = r
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	s = l | 1073741824
	if g != 0 {
		goto r
	}
	t = s
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if g == 0 {
		i = r
		goto b
	}
	d = g
t:
	if d&1073741824 == 0 {
		goto u
	}
	c = d
v:
	N = m.G0
	e = N - 16
	m.G0 = e
	w = -100
w:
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
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if Q != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if R != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	x = w + 4
	if x != 0 {
		w = x
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if S != c {
		goto a
	}
x:
	T = Fn28033(m, b, c, 0)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if U == c {
		goto x
	}
a:
	m.G0 = e + 16
y:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h != 0 {
		goto z
	}
	y = s
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if h != 0 {
		d = h
		goto t
	}
	i = 1
b:
	z = base.B2i32(i == 0)
	goto e
n:
	Fn27835(m)
	a = m.M
	goto o
p:
	q = n
	goto q
r:
	t = g
	goto s
u:
	u = d | 1073741824
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == o {
		goto B
	}
	v = o
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if d != o {
		goto y
	}
	c = u
	goto v
B:
	v = u
	goto C
z:
	y = h
	goto A
f:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if X == Y {
		goto D
	}
	A = 2
E:
	B = A
	goto g
D:
	A = 1
	goto E
h:
	return 0
i:
	E = C
	F = 4
	goto j
k:
	G = l0 + 68
F:
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	if f != f {
		goto G
	}
	H = 0
H:
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if f != f {
		goto F
	}
	goto l
G:
	H = f
	goto H
m:
	*(*int32)(unsafe.Add(a, _consts[37])) = 61
	return -1
}
func Fn27994(m *base.Module, l0 int32) int32 {
	f := m.M
	var b, a, c, g, h, i, v, j, k, l, n, o, d, p, q, r int32
	var s, w, t, e, u int32
	b = l0
a:
	a = b + 1
	c = int32(*(*int8)(unsafe.Add(f, uint32(b))))
	g = c & 255
	if g == 32 {
		b = a
		goto a
	}
	if 4294967290 < uint32(c-14) {
		b = a
		goto a
	}
	h = 1
	switch g - 43 {
	case 0:
		i = h
		goto b
	default:
	case 2:
		goto c
	}
	j = a - 1
	k = c
	l = h
d:
	n = 0
	o = k - 48
	if uint32(o) <= 9 {
		goto e
	}
	e = n
f:
	if l != 0 {
		goto g
	}
	u = e
h:
	return u
b:
	v = int32(*(*int8)(unsafe.Add(f, uint32(a))))
	j = a
	k = v
	l = i
	goto d
c:
	i = 0
	goto b
e:
	d = j + 1
	p = o
	q = n
i:
	r = 10
	s = q*r - p
	w = int32(*(*int8)(unsafe.Add(f, uint32(d))))
	t = w - 48
	if uint32(t) < uint32(r) {
		d = d + 1
		p = t
		q = s
		goto i
	}
	e = s
	goto f
g:
	u = 0 - e
	goto h
}
func Fn28025(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var i, j, f, a, g, b, k, h, l, n, c, d, o, p, q int32
	if l2 == 0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(e, uint32(l0))))
	if i == 0 {
		goto c
	}
	j = 1
	f = l0 + j
	a = l1
	g = l2 - j
	b = i
d:
	k = int32(*(*uint8)(unsafe.Add(e, uint32(a))))
	if b != k {
		c = a
		d = b
		goto a
	}
	if k == 0 {
		c = a
		d = b
		goto a
	}
	if g == 0 {
		c = a
		d = b
		goto a
	}
	h = 1
	l = a + h
	n = int32(*(*uint8)(unsafe.Add(e, uint32(f))))
	if n != 0 {
		f = f + h
		a = l
		g = g - h
		b = n
		goto d
	}
	c = l
	d = 0
a:
	o = c
	p = d
e:
	q = int32(*(*uint8)(unsafe.Add(e, uint32(o))))
	return p - q
b:
	return 0
c:
	o = l1
	p = 0
	goto e
}
