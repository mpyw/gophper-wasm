//go:build !arm64 && !amd64

package p181

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p180"
	"unsafe"
)

func Fn83(m *base.Module, l0 int32) int32 {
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
	e = Fn9485(m, (W-int32(uint32(X^-1)>>30)&1)<<4+56)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	h = e + 8
	Fn11593(m, h, d)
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
	Fn11599(m, h, l0)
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
	R = Fn319(m)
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
	al = Fn9494(m, T)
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
func Fn165(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn9542(m, c, h)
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
	Fn9525(m, k, l, 0, n, j)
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
	p = 9748244
h:
	y = Fn288(m, d+16, x, b+12, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn166(m, l1, y, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto f
c:
	g = 1
	Fn9524(m, g, g)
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
func Fn361(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, d, i, j, k, l, c, n, e, o, p, q int32
	var f int64
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if g != 0 {
		goto d
	}
e:
	return 0
d:
	b = *(*int32)(unsafe.Add(a, _consts[3]))
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	d = h - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j&-1008 != 0 {
		goto c
	}
	Fn11207(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	Fn9622(m, 25526252)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	e = n - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p&-1008 != 0 {
		goto b
	}
	Fn11207(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, _consts[5])) = f
	*(*int64)(unsafe.Add(a, _consts[2])) = f
	*(*int32)(unsafe.Add(a, _consts[4])) = 0
	goto e
f:
	Fn11591(m, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto c
	}
a:
	return 0
g:
	Fn11591(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn385(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, g, q, r, s, h, c, d, t, i, u, v, w int32
	var x, y, j, k, e, l, f, z int32
	_ = w
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	if g != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
a:
	m.G0 = b + 16
	return
c:
	Fn9523(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto a
	}
b:
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	r = Fn11256(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h+24))) = c
	if c != 0 {
		goto e
	}
	d = 0
f:
	if d == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	if t != 0 {
		goto a
	}
	i = d
g:
	Fn384(m, b, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = Fn11300(m, v, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	j = y + 24
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	if e != 0 {
		goto i
	}
	l = 0
j:
	f = l
k:
	if f == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	if z == 0 {
		i = f
		goto g
	}
	goto a
e:
	d = c + 8
	goto f
h:
	f = 0
	goto k
i:
	l = e + 8
	goto j
}
func Fn387(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, r, f, g, h, i, j, k, s, l, n, o, p, t int32
	var b, u, v, q int32
	_ = u
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(c) {
		goto c
	}
	f = 1
	if c == 0 {
		b = f
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if g == 3 {
		b = f
		goto a
	}
	h = 2
	if g == h {
		goto d
	}
	i = 1
	j = l0 + 48
	k = Fn9545(m, j, i)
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
	Fn9525(m, n, o, 0, p, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	return
a:
	u = 25526272
	v = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	*(*uint8)(unsafe.Add(a, _consts[8])) = uint8(b)
	if v != 0 {
		goto g
	}
	q = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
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
	Fn9524(m, e, d)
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
	q = 3
	goto h
}
func Fn423(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, j, f, k, l, n, d, o, e, b, c, p, g, q int32
	_ = l
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(j-8)))
	if f == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+716))
	if d == 0 {
		goto d
	}
	if d == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = o
f:
	b = Fn27955(m, e)
	a = m.M
	c = Fn9485(m, b&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	g = c + 16
	if b != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(q)
	return
b:
	Fn9523(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
a:
	return
c:
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	l = Fn9980(m, k, 8891476, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
e:
	e = 9246145
	goto f
g:
	base.MemoryCopy(m, g, e, b)
	goto h
}
func Fn583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, c, j, d, k, l, n, f, o, p, q, g, r, h, s int32
	var e int32
	i = m.G0
	b = i - 32
	m.G0 = b
	c = Fn13504(m, 23309888)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	l = Fn13578(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 1 {
		goto d
	}
	p = Fn13577(m, c, l2, 1)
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
	Fn9216(m, l0, g, 2, 1, 3, 9260278, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = g
f:
	Fn13463(m, c)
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
	Fn9216(m, l0, d, 2, 1, 22, 8435058, d)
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
	Fn9216(m, l0, f, 2, 1, 3, 8596661, b+16)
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
func Fn677(m *base.Module, l0 int32) {
	a := m.M
	var c, b, h, j, d, k, e, i, l, f, n, g, o, p, q, r int32
	var s, t, u int32
	c = m.G0
	b = c + -64
	m.G0 = b
	h = 11
	j = Fn612(m, h, 0)
	a = m.M
	d = Fn27977(m, j+1)
	a = m.M
	k = Fn612(m, h, d)
	a = m.M
	if k != 0 {
		goto b
	}
	Fn27978(m, d)
	a = m.M
	e = 0
c:
	i = 10
	l = Fn612(m, i, 0)
	a = m.M
	f = Fn27977(m, l+1)
	a = m.M
	n = Fn612(m, i, f)
	a = m.M
	if n != 0 {
		goto d
	}
	Fn27978(m, f)
	a = m.M
	g = 0
e:
	Fn7596(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8928772
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8447707
	Fn7598(m, 2, c+-16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8670605
	Fn7598(m, 2, c+-32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn27978(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8670756
	Fn7598(m, 2, c+-48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn27978(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8676250
	*(*int32)(unsafe.Add(a, uint32(b))) = 8447476
	Fn7598(m, 2, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn7599(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn9028(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.G0 = b - -64
	return
b:
	e = d
	goto c
d:
	g = f
	goto e
a:
	return
}
func Fn693(m *base.Module, l0 int32, l1 int32) {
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
	Fn9523(m)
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
	Fn11516(m, c-32)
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
	h = Fn20089(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	s = Fn19928(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	Fn692(m, d, h, 8573814, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	e = 0
	Fn11869(m, e, 8725213, e)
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
func Fn826(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, U, V, e, W, n, X, r, i, o, Y, s, Z, aa, t, j int32
	var u, ab, f, g, v, ac, p, w, x, ad, y, ae, z, A, B, k int32
	var C, l, D, E, F, G, H, I, b, c, J, K, L, N, O, P int32
	var Q, R, S, q, af, h, ag, ah, ai int32
	var T, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	d = *(*int32)(unsafe.Add(a, _consts[10]))
	U = *(*int32)(unsafe.Add(a, uint32(d)+24))
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = Fn9485(m, (U-int32(uint32(V^-1)>>30)&1)<<4 - -64)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	T = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(e))) = T
	n = e + 16
	Fn11593(m, n, d)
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
func Fn873(m *base.Module, l0 int32, l1 int32) {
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
	e = Fn11253(m)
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
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+92))
	v = Fn11285(m, e, u, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	m.G0 = b + 16
	return
b:
	Fn9523(m)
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
	h = Fn896(m, o, p)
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
func Fn957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1035(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, f, n, o, p, g, q, h, r, d, c, e, s, t int32
	var u, v, w, x, y, i, j, z int32
	_ = v
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if k != 6 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = Fn21588(m, l0)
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
	s = Fn21591(m, d, l1+16)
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
	Fn9438(m, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
a:
	return
d:
	b = Fn11646(m, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	f = Fn21588(m, l0)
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
	v = Fn21576(m, d, e+16, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn1157(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	j = Fn9560(m, i, 8701594, b)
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
	f = Fn1155(m, e, l2, o, c, p, 0)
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
	Fn1158(m, e, l1, g)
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
	Fn9538(m, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	d = 0
	Fn8924(m, d, 2, 8750073, d)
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
func Fn1231(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, c, d, n, o, p, q, r, s int32
	var t, e, u, v int32
	_ = r
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	h = Fn9560(m, g, 9066092, b+16)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k < 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = c - 16
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n == 0 {
		goto d
	}
	r = Fn9569(m, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn1444(m, d, t-16, e, u, e, 9906440)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	Fn9533(m, 1, 8750366, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	Fn11869(m, 0, 9034556, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1257(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, x, y, c, i, j, z, A, e, k, B, C, f int32
	var l, D, E, n, o, p, F, d, g, h, G, H, I, J, q, r int32
	var s, t, K, L, N, O, P int32
	u = m.G0
	b = u - 48
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 36
	x = Fn9560(m, v, 9066248, b+16)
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
	F = Fn11669(m, c+16, p, 8883341, p)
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
	Fn1259(m, l0, l1, N, O)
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
	z = Fn11669(m, c+16, j, 8674161, j)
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
	B = Fn11669(m, c+16, k, 8674150, k)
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
	D = Fn11669(m, c+16, l, 8883684, l)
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
	t = 9908232
o:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	Fn1201(m, q, K)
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
	Fn11869(m, 0, 9034556, b)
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
func Fn1258(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, y, c, d, z, Y, A, Z, B, e, C, f, aa, g, D int32
	var E, h, i, F, ab, G, ac, H, j, I, k, ad, l, J, K, n int32
	var o, L, ae, N, af, O, p, P, q, ag, Q, R, S, T, r, s int32
	var U, ah, V, ai, W, t, X, u, b, v int32
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w == 11 {
		goto h
	}
	g = w
i:
	if g == 10 {
		goto j
	}
	l = g
k:
	if l == 9 {
		goto l
	}
	Q = l
m:
	R = -1
	if Q != 8 {
		v = R
		goto b
	}
	S = l1 + 16
	T = 8883341
	if S == T {
		goto n
	}
	r = S
	s = T
	U = 8
o:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[13]))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[13]))))
	if V == W {
		goto p
	}
	u = V - W
c:
	if u != 0 {
		v = R
		goto b
	}
	b = 4
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	v = 0
b:
	return v
h:
	x = l1 + 16
	y = 8674161
	if x == y {
		goto q
	}
	c = x
	d = y
	z = 11
r:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[13]))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[13]))))
	if A == B {
		goto s
	}
	f = A - B
d:
	if f == 0 {
		b = 1
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = aa
	goto i
q:
	f = 0
	goto d
t:
	f = 0
	goto d
s:
	e = 1
	C = z - e
	if C != 0 {
		c = c + e
		d = d + e
		z = C
		goto r
	}
	goto t
j:
	D = l1 + 16
	E = 8674150
	if D == E {
		goto u
	}
	h = D
	i = E
	F = 10
v:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[13]))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[13]))))
	if G == H {
		goto w
	}
	k = G - H
e:
	if k == 0 {
		b = 2
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = ad
	goto k
u:
	k = 0
	goto e
x:
	k = 0
	goto e
w:
	j = 1
	I = F - j
	if I != 0 {
		h = h + j
		i = i + j
		F = I
		goto v
	}
	goto x
l:
	J = l1 + 16
	K = 8883684
	if J == K {
		goto y
	}
	n = J
	o = K
	L = 9
z:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[13]))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[13]))))
	if N == O {
		goto A
	}
	q = N - O
f:
	if q == 0 {
		b = 3
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = ag
	goto m
y:
	q = 0
	goto f
B:
	q = 0
	goto f
A:
	p = 1
	P = L - p
	if P != 0 {
		n = n + p
		o = o + p
		L = P
		goto z
	}
	goto B
n:
	u = 0
	goto c
g:
	u = 0
	goto c
p:
	t = 1
	X = U - t
	if X != 0 {
		r = r + t
		s = s + t
		U = X
		goto o
	}
	goto g
	goto g
}
func Fn1259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	j = Fn1260(m, l2, s, d, i)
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
	Fn1506(m, i, l1, g)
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
	Fn11869(m, 0, 9034556, b)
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
	Fn11869(m, 0, 9034556, b+16)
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
func Fn1280(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn27955(m, f)
	a = m.M
	d = Fn9485(m, c&-8+24)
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
	Fn1201(m, 11, 1)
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
	n = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	return 0
f:
	base.MemoryCopy(m, h, f, c)
	goto g
}
func Fn1289(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, p, b, e, q, f, r, c, s, t, g, h, u, i, j, k int32
	var l, v, n, w, x, o, y, z int32
	d = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	e = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != e {
		goto d
	}
	c = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 6 {
		goto e
	}
	g = 1
	h = Fn9542(m, c, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h != 0 {
		n = h
		goto c
	}
	i = 9
	j = c
	k = g
	l = 4
f:
	Fn9525(m, i, k, 0, l, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn1290(m, b+8, n, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
d:
	f = 1
	Fn9524(m, f, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		i = e
		j = d
		k = d
		l = 0
		goto f
	}
a:
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	n = t
	goto c
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn1506(m, o, l1, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, g, h, d, i, j, k, l, n, o, p, q, e, r, s int32
	var t, u, v, c int32
	f = m.G0
	b = f - 32
	m.G0 = b
	if l1 == 0 {
		goto c
	}
	Fn1440(m, b+16, l1)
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
	Fn1445(m, t, u, l3)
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
	Fn11869(m, d, 9033727, b)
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
	Fn1290(m, b+24, p, l0)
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
	Fn11870(m, n, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 0
	goto b
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn1506(m, e, l3, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = l3
	goto b
}
func Fn1461(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, p, d, j, k, q, b, r, l, s, t, u, f, v, w, e int32
	var n, o, i, g, c, x, y, z int32
	h = 0
	p = m.G0
	d = p - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == h {
		b = h
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		b = h
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	b = q
b:
	if l1 < 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	Fn1453(m, d+8, l0, b, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l == 0 {
		goto e
	}
	e = l
f:
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n <= 0 {
		c = e
		goto a
	}
	if e == 0 {
		c = e
		goto a
	}
	o = e
	i = n
g:
	g = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if uint32(i) < 2 {
		c = g
		goto a
	}
	if g != 0 {
		o = g
		i = i - 1
		goto g
	}
	c = g
a:
	if c != 0 {
		goto h
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
i:
	m.G0 = d + 16
	return
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn1506(m, c, l2, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	Fn1454(m, l0, c, l1, l2)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto i
	}
d:
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 5 {
		goto j
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = w
	goto f
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = Fn12168(m, t, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if f == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
m:
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto m
}
func Fn1546(m *base.Module, l0 int32, l1 int32) {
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
	Fn12481(m, l0, l1)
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
	n = Fn12480(m, s, l)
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
	Fn365(m, l0, b)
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
func Fn1562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, _consts[15]))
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
	aa = Fn12625(m, Z, r)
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
	s = Fn27955(m, l)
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
	F = Fn11702(m, l1, l2)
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
	Fn9438(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto i
	}
	goto h
	goto h
}
func Fn1572(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn9560(m, p, 8495951, b)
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
	e = Fn12257(m, d, -1, j)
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
	l = Fn12428(m, 0, u, v)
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
	Fn392(m, c, l, c)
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
	Fn1201(m, 5, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
i:
	Fn1201(m, 11, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
j:
	Fn397(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1583(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1584(m, l0)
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
func Fn1590(m *base.Module, l0 int32, l1 int32) {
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
	Fn1584(m, l)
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
	V = Fn27942(m, f+16, b+16, C)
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
	Fn9525(m, h, k, 0, j, i)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return
g:
	u = 1
	Fn9524(m, u, u)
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
	L = Fn27955(m, d+y)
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
	w = Fn9542(m, c, v)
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
	Q = Fn11765(m, b)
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
func Fn1592(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, b, c, l, n, f, g, d, o, p, q, r, h, s, i int32
	var t, j int32
	e = 0
	if l1 == e {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[16]))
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
	o = Fn27955(m, d)
	a = m.M
	if g != o {
		goto e
	}
	if g == 0 {
		goto f
	}
	r = Fn27950(m, d, k)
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
	Fn9530(m, c+1, 4, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
e:
	Fn9533(m, c+1, 8540414, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
f:
	Fn1200(m, 12, 8686424, 1)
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
	Fn1200(m, 5, 8873543, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
}
func Fn1629(m *base.Module, l0 int32, l1 int32) int32 {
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
	K = Fn27942(m, d+16, l1+16, w)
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
	f = Fn9462(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	z = 0
	Fn11252(m, f, z, 1116, z)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Q = Fn11284(m, P, l1, b)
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
	h = Fn9462(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	q = 0
	Fn11252(m, h, q, 1116, q)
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
	s = Fn11253(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	i = s
	goto h
i:
	F = Fn11765(m, l1)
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
func Fn1770(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var b, e, r, I, ae, J, f, af, K, s, c, ag, ah, ai, d, t int32
	var aj, ak, u, v, L, al, N, O, P, w, x, am, y, Q, g, an int32
	var h, z, ao, i, j, A, B, R, C, S, T, D, k, l, n, U int32
	var V, W, o, p, X, Y, E, Z, aa, ab, F, G, ap, aq, ac int32
	var ar, H, ad, as, at, q int64
	_, _ = ah, aq
	b = m.G0
	e = b + -64
	m.G0 = e
	if l2&2 != 0 {
		goto e
	}
	H = l1
f:
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = H
	if 253402318799 < H {
		goto a
	}
	if l2&1 != 0 {
		goto g
	}
	f = b + -56
	at = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	af = Fn27782(m, at, f)
	a = m.M
	if af < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 24458854
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 0
	K = f
i:
	s = K
j:
	if s == 0 {
		goto a
	}
	c = Fn27781(m, s, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto k
	}
	if c == 0 {
		goto a
	}
	ah = 9355080
	ai = m.G0
	d = ai - 32
	m.G0 = d
	t = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if t != 0 {
		goto l
	}
m:
	ak = Fn27947(m, c, base.I32_extend8_s(t))
	a = m.M
	g = ak
b:
	m.G0 = d + 32
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(g-c+c))) = uint8(an)
	ac = c
n:
	m.G0 = e - -64
	return ac
e:
	Fn1734(m, b+-56, l1)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(e)+8))
	H = ar
	goto f
a:
	h = 9226076
	z = 25
	if (l0^h)&3 != 0 {
		goto o
	}
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if ao == 0 {
		k = l0
		l = h
		n = z
		goto c
	}
	i = l0
	j = h
	A = z
p:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	R = -2139062144
	if (16843008-B|B)&R != R {
		U = i
		V = j
		W = A
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 4
	S = i + C
	T = j + C
	D = A - C
	if 3 < uint32(D) {
		i = S
		j = T
		A = D
		goto p
	}
	k = S
	l = T
	n = D
c:
	if n == 0 {
		F = k
		G = l
		goto d
	}
	U = k
	V = l
	W = n
q:
	o = U
	p = V
	X = W
r:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(Y)
	if Y == 0 {
		F = o
		G = p
		goto d
	}
	E = 1
	Z = o + E
	aa = p + E
	ab = X - E
	if ab != 0 {
		o = Z
		p = aa
		X = ab
		goto r
	}
	F = Z
	G = aa
d:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ap)
	aq = Fn27955(m, G)
	a = m.M
	ac = l0
	goto n
g:
	r = b + -56
	ad = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	if 18310926899920143615 <= uint64(ad-67908586878892801) {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, _consts[19])) = 61
	J = 0
u:
	s = J
	goto j
s:
	I = 0
	Fn27785(m, b+-24, b+-20, I, b+-16)
	a = m.M
	as = int64(*(*int32)(unsafe.Add(a, uint32(r)+36)))
	ae = Fn27782(m, ad+as, r)
	a = m.M
	if I <= ae {
		J = r
		goto u
	}
	goto t
h:
	*(*int32)(unsafe.Add(a, _consts[19])) = 61
	K = 0
	goto i
k:
	return 0
v:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(d))) = q
	u = 9355081
	v = t
w:
	L = d + int32(uint32(v)>>3)&28
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = int32(int64(al) | int64(N<<(uint(v)%32)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if O != 0 {
		u = u + N
		v = O
		goto w
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if P == 0 {
		g = c
		goto b
	}
	w = c
	x = P
x:
	am = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(x)>>3)&28)))
	if int32(uint32(am)>>(uint(x)%32))&1 != 0 {
		g = w
		goto b
	}
	y = w + 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if Q != 0 {
		w = y
		x = Q
		goto x
	}
	g = y
	goto b
l:
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if aj != 0 {
		goto v
	}
	goto m
o:
	k = l0
	l = h
	n = z
	goto c
}
func Fn1954(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, g, h, i, j, k, l, n, b, o, p, e int32
	var d int64
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	h = Fn9560(m, 1, 9067766, c)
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
	o = Fn1980(m, l, b, float32(1), float32(127))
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
func Fn1976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, b, c, f, e, j, k, l, n, o, p, q, r, g, s, t int32
	var u, h, d int32
	i = m.G0
	b = i - 16
	m.G0 = b
	if 0 < l2 {
		goto d
	}
e:
	d = 0
a:
	m.G0 = b + 16
	return d
d:
	c = l0 + 3088
	f = l2
f:
	e = 1
	j = Fn2047(m, b+4, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		d = e
		goto a
	}
	l = Fn2047(m, b+8, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		d = e
		goto a
	}
	o = Fn2047(m, b+12, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		d = e
		goto a
	}
	if l3 != 0 {
		goto g
	}
c:
	g = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c-3072))) = s
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c-2048))) = t
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(c-1024))) = u
	h = f - g
	if h != 0 {
		c = c + 4
		f = h
		goto f
	}
	goto e
b:
	return 0
g:
	q = Fn2047(m, b, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		d = e
		goto a
	}
	goto c
	goto c
}
func Fn2083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	cr = *(*int32)(unsafe.Add(a, uint32((cq^H)&255<<2)+uint32(_consts[22])))
	T = cr ^ int32(uint32(H)>>8)
	if n == 1 {
		o = T
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	a7 = 2
	ct = *(*int32)(unsafe.Add(a, uint32((cs^T)&255<<(uint(a7)%32))+uint32(_consts[22])))
	U = ct ^ int32(uint32(T)>>8)
	if n == a7 {
		o = U
		goto a
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	cv = *(*int32)(unsafe.Add(a, uint32((cu^U)&255<<2)+uint32(_consts[22])))
	V = cv ^ int32(uint32(U)>>8)
	if n == 3 {
		o = V
		goto a
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	cx = *(*int32)(unsafe.Add(a, uint32((cw^V)&255<<2)+uint32(_consts[22])))
	W = cx ^ int32(uint32(V)>>8)
	if n == 4 {
		o = W
		goto a
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	cz = *(*int32)(unsafe.Add(a, uint32((cy^W)&255<<2)+uint32(_consts[22])))
	X = cz ^ int32(uint32(W)>>8)
	if n == 5 {
		o = X
		goto a
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	cB = *(*int32)(unsafe.Add(a, uint32((cA^X)&255<<2)+uint32(_consts[22])))
	Y = cB ^ int32(uint32(X)>>8)
	if n == 6 {
		o = Y
		goto a
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	cD = *(*int32)(unsafe.Add(a, uint32((cC^Y)&255<<2)+uint32(_consts[22])))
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
	bf = *(*int32)(unsafe.Add(a, uint32((be^J)&255<<2)+uint32(_consts[22])))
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
	bh = *(*int32)(unsafe.Add(a, uint32((bg^K)&255<<(uint(ad)%32))+uint32(_consts[22])))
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
	bj = *(*int32)(unsafe.Add(a, uint32((bi^L)&255<<2)+uint32(_consts[22])))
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
	bl = *(*int32)(unsafe.Add(a, uint32((bk^N)&255<<2)+uint32(_consts[22])))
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
	bn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(w)%32))&e)+uint32(_consts[23])))
	x = 14
	bo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(x)%32))&e)+uint32(_consts[24])))
	y = 6
	bp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(y)%32))&e)+uint32(_consts[25])))
	z = 255
	A = 2
	bq = *(*int32)(unsafe.Add(a, uint32(B&z<<(uint(A)%32))+uint32(_consts[26])))
	aq = bn ^ (bo ^ (bp ^ bq))
	br = *(*int32)(unsafe.Add(a, uint32(r+16)))
	C = br ^ ao
	bs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(w)%32))&e)+uint32(_consts[23])))
	bt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(x)%32))&e)+uint32(_consts[24])))
	bu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(y)%32))&e)+uint32(_consts[25])))
	bv = *(*int32)(unsafe.Add(a, uint32(C&z<<(uint(A)%32))+uint32(_consts[26])))
	ar = bs ^ (bt ^ (bu ^ bv))
	bw = *(*int32)(unsafe.Add(a, uint32(r+12)))
	D = bw ^ an
	bx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(w)%32))&e)+uint32(_consts[23])))
	by = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(x)%32))&e)+uint32(_consts[24])))
	bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(y)%32))&e)+uint32(_consts[25])))
	bA = *(*int32)(unsafe.Add(a, uint32(D&z<<(uint(A)%32))+uint32(_consts[26])))
	as = bx ^ (by ^ (bz ^ bA))
	bB = *(*int32)(unsafe.Add(a, uint32(r+8)))
	E = bB ^ al
	bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(w)%32))&e)+uint32(_consts[23])))
	bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(x)%32))&e)+uint32(_consts[24])))
	bE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(y)%32))&e)+uint32(_consts[25])))
	bF = *(*int32)(unsafe.Add(a, uint32(E&z<<(uint(A)%32))+uint32(_consts[26])))
	at = bC ^ (bD ^ (bE ^ bF))
	bG = *(*int32)(unsafe.Add(a, uint32(r+4)))
	F = bG ^ am
	bH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(w)%32))&e)+uint32(_consts[23])))
	bI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(x)%32))&e)+uint32(_consts[24])))
	bJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(y)%32))&e)+uint32(_consts[25])))
	bK = *(*int32)(unsafe.Add(a, uint32(F&z<<(uint(A)%32))+uint32(_consts[26])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(aC&c<<(uint(d)%32))+uint32(_consts[22])))
	aD = int32(uint32(aC)>>(uint(b)%32)) ^ bQ
	bR = *(*int32)(unsafe.Add(a, uint32(aD&c<<(uint(d)%32))+uint32(_consts[22])))
	aE = int32(uint32(aD)>>(uint(b)%32)) ^ bR
	bS = *(*int32)(unsafe.Add(a, uint32(aE&c<<(uint(d)%32))+uint32(_consts[22])))
	aF = int32(uint32(aE)>>(uint(b)%32)) ^ bS
	bT = *(*int32)(unsafe.Add(a, uint32(aF&c<<(uint(d)%32))+uint32(_consts[22])))
	aG = bO ^ (bT ^ az) ^ int32(uint32(aF)>>(uint(b)%32))
	bU = *(*int32)(unsafe.Add(a, uint32(aG&c<<(uint(d)%32))+uint32(_consts[22])))
	aH = int32(uint32(aG)>>(uint(b)%32)) ^ bU
	bV = *(*int32)(unsafe.Add(a, uint32(aH&c<<(uint(d)%32))+uint32(_consts[22])))
	aI = int32(uint32(aH)>>(uint(b)%32)) ^ bV
	bW = *(*int32)(unsafe.Add(a, uint32(aI&c<<(uint(d)%32))+uint32(_consts[22])))
	aJ = int32(uint32(aI)>>(uint(b)%32)) ^ bW
	bX = *(*int32)(unsafe.Add(a, uint32(aJ&c<<(uint(d)%32))+uint32(_consts[22])))
	aK = bN ^ (bX ^ ay) ^ int32(uint32(aJ)>>(uint(b)%32))
	bY = *(*int32)(unsafe.Add(a, uint32(aK&c<<(uint(d)%32))+uint32(_consts[22])))
	aL = int32(uint32(aK)>>(uint(b)%32)) ^ bY
	bZ = *(*int32)(unsafe.Add(a, uint32(aL&c<<(uint(d)%32))+uint32(_consts[22])))
	aM = int32(uint32(aL)>>(uint(b)%32)) ^ bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(aM&c<<(uint(d)%32))+uint32(_consts[22])))
	aN = int32(uint32(aM)>>(uint(b)%32)) ^ b0
	b1 = *(*int32)(unsafe.Add(a, uint32(aN&c<<(uint(d)%32))+uint32(_consts[22])))
	aO = bM ^ (b1 ^ aA) ^ int32(uint32(aN)>>(uint(b)%32))
	b2 = *(*int32)(unsafe.Add(a, uint32(aO&c<<(uint(d)%32))+uint32(_consts[22])))
	aP = int32(uint32(aO)>>(uint(b)%32)) ^ b2
	b3 = *(*int32)(unsafe.Add(a, uint32(aP&c<<(uint(d)%32))+uint32(_consts[22])))
	aQ = int32(uint32(aP)>>(uint(b)%32)) ^ b3
	b4 = *(*int32)(unsafe.Add(a, uint32(aQ&c<<(uint(d)%32))+uint32(_consts[22])))
	aR = int32(uint32(aQ)>>(uint(b)%32)) ^ b4
	b5 = *(*int32)(unsafe.Add(a, uint32(aR&c<<(uint(d)%32))+uint32(_consts[22])))
	aS = bL ^ (b5 ^ aB) ^ int32(uint32(aR)>>(uint(b)%32))
	b6 = *(*int32)(unsafe.Add(a, uint32(aS&c<<(uint(d)%32))+uint32(_consts[22])))
	aT = int32(uint32(aS)>>(uint(b)%32)) ^ b6
	b7 = *(*int32)(unsafe.Add(a, uint32(aT&c<<(uint(d)%32))+uint32(_consts[22])))
	aU = int32(uint32(aT)>>(uint(b)%32)) ^ b7
	b8 = *(*int32)(unsafe.Add(a, uint32(aU&c<<(uint(d)%32))+uint32(_consts[22])))
	aV = int32(uint32(aU)>>(uint(b)%32)) ^ b8
	b9 = *(*int32)(unsafe.Add(a, uint32(aV&c<<(uint(d)%32))+uint32(_consts[22])))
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
	cb = *(*int32)(unsafe.Add(a, uint32((ca^R)&k<<(uint(i)%32))+uint32(_consts[22])))
	g = 8
	aX = cb ^ int32(uint32(R)>>(uint(g)%32))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	cd = *(*int32)(unsafe.Add(a, uint32((cc^aX)&k<<(uint(i)%32))+uint32(_consts[22])))
	aY = int32(uint32(aX)>>(uint(g)%32)) ^ cd
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(f+i))))
	cf = *(*int32)(unsafe.Add(a, uint32((ce^aY)&k<<(uint(i)%32))+uint32(_consts[22])))
	aZ = int32(uint32(aY)>>(uint(g)%32)) ^ cf
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	ch = *(*int32)(unsafe.Add(a, uint32((cg^aZ)&k<<(uint(i)%32))+uint32(_consts[22])))
	a0 = int32(uint32(aZ)>>(uint(g)%32)) ^ ch
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	cj = *(*int32)(unsafe.Add(a, uint32((ci^a0)&k<<(uint(i)%32))+uint32(_consts[22])))
	a1 = int32(uint32(a0)>>(uint(g)%32)) ^ cj
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	cl = *(*int32)(unsafe.Add(a, uint32((ck^a1)&k<<(uint(i)%32))+uint32(_consts[22])))
	a2 = int32(uint32(a1)>>(uint(g)%32)) ^ cl
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	cn = *(*int32)(unsafe.Add(a, uint32((cm^a2)&k<<(uint(i)%32))+uint32(_consts[22])))
	a3 = int32(uint32(a2)>>(uint(g)%32)) ^ cn
	a4 = 7
	co = int32(*(*uint8)(unsafe.Add(a, uint32(f+a4))))
	cp = *(*int32)(unsafe.Add(a, uint32((co^a3)&k<<(uint(i)%32))+uint32(_consts[22])))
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
func Fn2155(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	u = *(*int32)(unsafe.Add(a, uint32((t^int32(uint32(i)>>24))<<2)+uint32(_consts[27])))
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
	q = *(*int32)(unsafe.Add(a, uint32((p^int32(uint32(c)>>(uint(l)%32)))<<(uint(e)%32))+uint32(_consts[27])))
	n = 8
	f = q ^ c<<(uint(n)%32)
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	s = *(*int32)(unsafe.Add(a, uint32((r^int32(uint32(f)>>(uint(l)%32)))<<(uint(e)%32))+uint32(_consts[27])))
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
func Fn2156(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	u = *(*int32)(unsafe.Add(a, uint32((t^i)&255<<2)+uint32(_consts[28])))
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
	q = *(*int32)(unsafe.Add(a, uint32((p^c)&l<<(uint(e)%32))+uint32(_consts[28])))
	n = 8
	f = q ^ int32(uint32(c)>>(uint(n)%32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	s = *(*int32)(unsafe.Add(a, uint32((r^f)&l<<(uint(e)%32))+uint32(_consts[28])))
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
func Fn2157(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	u = *(*int32)(unsafe.Add(a, uint32((t^i)&255<<2)+uint32(_consts[29])))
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
	q = *(*int32)(unsafe.Add(a, uint32((p^c)&l<<(uint(e)%32))+uint32(_consts[29])))
	n = 8
	f = q ^ int32(uint32(c)>>(uint(n)%32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	s = *(*int32)(unsafe.Add(a, uint32((r^f)&l<<(uint(e)%32))+uint32(_consts[29])))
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
func Fn2212(m *base.Module, l0 int32, l1 int32) {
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
func Fn2218(m *base.Module, l0 int32, l1 int32) {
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
	b = Fn11250(m, l1, 8933146, 4)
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
	Fn8924(m, g, 8192, 9211569, g)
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
func Fn2510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	*(*int32)(unsafe.Add(a, _consts[30])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < i {
		goto d
	}
	k = Fn27948(m, l4, 8621146)
	a = m.M
	if k == 0 {
		goto e
	}
	o = Fn27948(m, l4, 8415049)
	a = m.M
	if o == 0 {
		goto f
	}
	r = Fn27955(m, l4)
	a = m.M
	Fn9572(m, l1, l4, r, b)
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
	f = Fn22823(m, l2, l3, c)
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
	Fn2379(m, l0, 8621623)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
e:
	l = Fn27955(m, l4)
	a = m.M
	Fn9572(m, l1, l4, l, b-1900)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return
f:
	p = Fn27955(m, l4)
	a = m.M
	Fn9572(m, l1, l4, p, b-1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
}
func Fn2562(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, k, l, c, n, o, d, p, q, r, s, b, e, f, t int32
	var u, v, w, x, y, g, h, z int32
	_ = t
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto d
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if k != 8 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l != 8 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = *(*int32)(unsafe.Add(a, uint32(n)+96))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = *(*int32)(unsafe.Add(a, uint32(p)+96))
	if o == q {
		goto e
	}
b:
	r = Fn11582(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = r
f:
	z = m.G0
	m.G0 = z + 32
	return h
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if b != 0 {
		goto g
	}
c:
	f = 0
	t = Fn9980(m, f, 8884094, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
h:
	g = 1
i:
	h = g
	goto f
a:
	return 0
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, b, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		g = 0
		goto i
	}
	goto h
g:
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e != 0 {
		goto j
	}
	goto c
	goto c
}
func Fn2581(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, b, j, k, l, n, e, o, p, q, f, r, c, g, s int32
	var t, u, v, w, h int32
	d = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Fn2371(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if l == 8 {
		goto c
	}
	e = 0
d:
	o = Fn9561(m, k, e, 9067766, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn2371(m, f-16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if c == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+36))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto f
	}
	h = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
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
	Fn11869(m, g, 8817516, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
f:
	h = 3
	goto g
}
func Fn2636(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, b, j, k, l, n, e, o, p, q, f, r, c, g, s int32
	var t, u, h, v int32
	d = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn2371(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 31
	if l == 8 {
		goto c
	}
	e = 0
d:
	o = Fn9561(m, k, e, 8993276, b)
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
	Fn2371(m, f-16)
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
	Fn11869(m, g, 8621991, g)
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
func Fn2639(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, h, b, i, j, k, l, d, n, o, p, e, q, f, g, r int32
	var s int32
	c = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	Fn2371(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if k == 8 {
		goto c
	}
	d = 0
d:
	n = Fn9561(m, j, d, 9067766, b)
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
	Fn2371(m, e-16)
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
	Fn11869(m, g, 8621991, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2640(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, h, b, i, j, k, l, d, n, o, p, e, q, f, g, r int32
	var s int32
	c = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	Fn2371(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if k == 8 {
		goto c
	}
	d = 0
d:
	n = Fn9561(m, j, d, 9067766, b)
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
	Fn2371(m, e-16)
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
	Fn11869(m, g, 8621991, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2654(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, h, b, i, j, k, l, d, n, o, p, e, q, f, g, r int32
	var s float64
	c = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	Fn2371(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if k == 8 {
		goto c
	}
	d = 0
d:
	n = Fn9561(m, j, d, 9067766, b)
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
	Fn2371(m, e-16)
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
	Fn11869(m, g, 8621991, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2682(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, h, b, i, j, k, l, d, n, o, p, e, f, q, r, g int32
	var s, t, u int32
	c = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn2371(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if k == 8 {
		goto c
	}
	d = 0
d:
	n = Fn9561(m, j, d, 9004321, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	f = e - 32
	Fn2371(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e-24)))
	if r == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn2683(m, f, t, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	d = l0 + 16
	goto d
e:
	g = 0
	Fn11869(m, g, 8597791, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2702(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, d, c, k, l, n, e, b, f, o, g, p, q, r int32
	var s int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto c
	}
	Fn11796(m, l0-24)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = l0 - 32
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if c != 0 {
		goto d
	}
e:
	e = l0 - 8
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	if b != 0 {
		goto f
	}
g:
	Fn2371(m, l0-40)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn11595(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = m.G0
	m.G0 = s + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.T0[l].(func(*base.Module, int32))(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto e
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	g = o - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	if f&128 != 0 {
		goto h
	}
	Fn9438(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto g
h:
	Fn27978(m, b)
	a = m.M
	goto b
}
func Fn2818(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, b, j, k, l, n, e, o, p, q, f, r, c, g, s int32
	var t, h int32
	d = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Fn2371(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if l == 8 {
		goto c
	}
	e = 0
d:
	o = Fn9561(m, k, e, 9067766, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn2371(m, f-16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if c == 0 {
		goto e
	}
	if c == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+108))
	h = t
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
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
	Fn11869(m, g, 8834014, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
f:
	h = 0
	goto g
}
func Fn2967(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, c, h, r, s, i, j, k, t, u, l, d, e, n, o int32
	var v, w, p, q, f int32
	b = 0
	if l1 != 0 {
		goto a
	}
	f = 0
b:
	return (f ^ int32(uint32(f)>>11)) * 32769
a:
	if l1 != 1 {
		goto c
	}
	n = b
	o = b
d:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0+o))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[36]))))
	p = (n + w) * 1025
	q = int32(uint32(p)>>6) ^ p
e:
	f = q * 9
	goto b
c:
	g = b
	c = b
f:
	h = l0 + c
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[36]))))
	i = 1025
	j = (g + s) * i
	k = 6
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[36]))))
	l = (int32(uint32(j)>>(uint(k)%32)) ^ j + u) * i
	d = int32(uint32(l)>>(uint(k)%32)) ^ l
	e = c + 2
	if l1&-2 != e {
		g = d
		c = e
		goto f
	}
	if l1&1 == 0 {
		q = d
		goto e
	}
	n = d
	o = e
	goto d
}
func Fn3010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	f = Fn3530(m, h, e+12288)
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
func Fn3068(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, i, j, k, l, h int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch b - 43 {
	case 0, 2:
		goto c
	default:
	}
	if uint32((b-48)&255) < 10 {
		goto b
	}
	e = b
	f = l2
d:
	if e&255 != 46 {
		goto a
	}
	g = f + 1
	if uint32(l3) <= uint32(g) {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 9 < uint32((i-48)&255) {
		goto a
	}
b:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+25)) = uint8(j)
	k = Fn3087(m, l0, l1, l2, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	return k
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 46
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 12
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
	return l2 + h
c:
	c = l2 + 1
	if uint32(l3) <= uint32(c) {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 10 <= uint32((d-48)&255) {
		e = d
		f = c
		goto d
	}
	goto b
e:
	return 0
}
func Fn3190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3319(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, h, e, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, d, b, A int32
	c = 0
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < c {
		goto d
	}
	if l0 == 0 {
		d = c
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	switch h - 1 {
	case 0, 2, 7, 8, 9:
		goto e
	case 1:
		goto f
	case 3:
		goto g
	default:
		d = c
	case 6:
		goto h
	case 10:
		goto i
	}
c:
	b = d
a:
	A = m.G0
	m.G0 = A + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	y = Fn3148(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	d = y
	goto c
i:
	w = Fn3130(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	b = w
	goto a
g:
	u = Fn3125(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	b = u
	goto a
f:
	s = Fn3122(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	b = s
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 198 <= uint32(e) {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(e<<5+o<<2)+uint32(_consts[37])))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	b = q
	goto a
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 2 {
		goto k
	}
	l = Fn3138(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	b = l
	goto a
k:
	j = Fn3130(m, l0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto a
	}
b:
	return 0
}
func Fn3408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, i, j, k, f, g, d, h, c, l, e, n int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	j = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[38])))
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
	c = Fn3530(m, d, h)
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
func Fn3423(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, i, j, k, f, g, d, h, c, l, e, n int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	j = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[38])))
	if j != 255 {
		goto a
	}
	f = 2567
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
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = b - k + 1
	f = 2572
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	h = g - d + 4097
	c = Fn3530(m, d, h)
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
func Fn3441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = Fn3530(m, d, h)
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
func Fn3468(m *base.Module, l0 int32) int32 {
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
	f = Fn3139(m, l0, 8762804, 8)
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
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[36]))))
	T = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[36]))))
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
	j = 8706643
j:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[36]))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[36]))))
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
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[36]))))
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[36]))))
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
	h = 8708631
k:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[36]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[36]))))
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
func Fn3602(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, b, k, l, g, c, h, d, n, i, o, p, e, f, q, r int32
	var z, s, t, A, u, B, C, v, w, x, D, j int32
	y = m.G0
	b = y - 16
	m.G0 = b
	if l1 != 4 {
		goto b
	}
	k = 8512440
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l == 0 {
		goto e
	}
	g = l0 + 1
	c = k
	h = 3
	d = l
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if d != n {
		e = c
		f = d
		goto a
	}
	if n == 0 {
		e = c
		f = d
		goto a
	}
	if h == 0 {
		e = c
		f = d
		goto a
	}
	i = 1
	o = c + i
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if p != 0 {
		g = g + i
		c = o
		h = h - i
		d = p
		goto f
	}
	e = o
	f = 0
a:
	q = e
	r = f
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if r-z != 0 {
		goto b
	}
	s = 1
	t = Fn9514(m, s, 4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 22736532
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	w = s
h:
	x = *(*int32)(unsafe.Add(a, _consts[41]))
	if x != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[42])) = w
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[41])) = D
	j = 0
d:
	m.G0 = b + 16
	return j
b:
	u = -1
	B = Fn3610(m, l0, l1, b+12, b+8, 1, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if B == -1 {
		j = u
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v == 0 {
		j = u
		goto d
	}
	w = v
	goto h
e:
	q = k
	r = 0
	goto g
c:
	return 0
i:
	Fn27978(m, x)
	a = m.M
	goto j
}
func Fn3817(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, i, c, j, k, l, n, o, p, q, r, s, t, u int32
	var v, d, e, w, x, y, b, z int32
	_ = x
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	c = -1
	switch i - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
c:
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == d {
		b = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = m.T0[e].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	b = d
a:
	z = m.G0
	m.G0 = z + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, 61, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q < 0 {
		b = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, h, s)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u < 0 {
		b = c
		goto a
	}
	goto c
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, 61, j)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if 0 <= l {
		goto c
	}
	b = c
	goto a
b:
	return 0
}
func Fn3847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, i, j, g, h, k, l, n, o, p, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = c + i
	if i == 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	g = l2
	h = c
d:
	k = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	l = k & 255
	if k < 0 {
		goto e
	}
	p = l
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	d = g + 4
	e = h + 1
	if uint32(j) <= uint32(e) {
		f = d
		b = e
		goto a
	}
	if uint32(d) < uint32(l2+l3<<2) {
		g = d
		h = e
		goto d
	}
	f = d
	b = e
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = j - b
	return (f - l2) >> 2
b:
	f = l2
	b = c
	goto a
c:
	f = l2
	b = c
	goto a
e:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[43]))))
	if n != 0 {
		goto g
	}
	o = -1
h:
	p = o
	goto f
g:
	o = n
	goto h
}
func Fn3849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, i, j, g, h, k, l, n, o, p, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = c + i
	if i == 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	g = l2
	h = c
d:
	k = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	l = k & 255
	if k <= -97 {
		goto e
	}
	p = l
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	d = g + 4
	e = h + 1
	if uint32(j) <= uint32(e) {
		f = d
		b = e
		goto a
	}
	if uint32(d) < uint32(l2+l3<<2) {
		g = d
		h = e
		goto d
	}
	f = d
	b = e
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = j - b
	return (f - l2) >> 2
b:
	f = l2
	b = c
	goto a
c:
	f = l2
	b = c
	goto a
e:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[44]))))
	if n != 0 {
		goto g
	}
	o = -1
h:
	p = o
	goto f
g:
	o = n
	goto h
}
func Fn3851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, i, j, g, h, k, l, n, o, p, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = c + i
	if i == 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	g = l2
	h = c
d:
	k = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	l = k & 255
	if k < 0 {
		goto e
	}
	p = l
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	d = g + 4
	e = h + 1
	if uint32(j) <= uint32(e) {
		f = d
		b = e
		goto a
	}
	if uint32(d) < uint32(l2+l3<<2) {
		g = d
		h = e
		goto d
	}
	f = d
	b = e
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = j - b
	return (f - l2) >> 2
b:
	f = l2
	b = c
	goto a
c:
	f = l2
	b = c
	goto a
e:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[45]))))
	if n != 0 {
		goto g
	}
	o = -1
h:
	p = o
	goto f
g:
	o = n
	goto h
}
func Fn3853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, i, j, g, h, k, l, n, o, p, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = c + i
	if i == 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	g = l2
	h = c
d:
	k = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	l = k & 255
	if k < 0 {
		goto e
	}
	p = l
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	d = g + 4
	e = h + 1
	if uint32(j) <= uint32(e) {
		f = d
		b = e
		goto a
	}
	if uint32(d) < uint32(l2+l3<<2) {
		g = d
		h = e
		goto d
	}
	f = d
	b = e
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = j - b
	return (f - l2) >> 2
b:
	f = l2
	b = c
	goto a
c:
	f = l2
	b = c
	goto a
e:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[46]))))
	if n != 0 {
		goto g
	}
	o = -1
h:
	p = o
	goto f
g:
	o = n
	goto h
}
func Fn3855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, i, j, g, h, k, l, n, o, p, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = c + i
	if i == 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	g = l2
	h = c
d:
	k = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	l = k & 255
	if k < 0 {
		goto e
	}
	p = l
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	d = g + 4
	e = h + 1
	if uint32(j) <= uint32(e) {
		f = d
		b = e
		goto a
	}
	if uint32(d) < uint32(l2+l3<<2) {
		g = d
		h = e
		goto d
	}
	f = d
	b = e
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = j - b
	return (f - l2) >> 2
b:
	f = l2
	b = c
	goto a
c:
	f = l2
	b = c
	goto a
e:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[47]))))
	if n != 0 {
		goto g
	}
	o = -1
h:
	p = o
	goto f
g:
	o = n
	goto h
}
func Fn3857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, i, j, g, h, k, l, n, o, p, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = c + i
	if i == 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	g = l2
	h = c
d:
	k = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	l = k & 255
	if k < 0 {
		goto e
	}
	p = l
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	d = g + 4
	e = h + 1
	if uint32(j) <= uint32(e) {
		f = d
		b = e
		goto a
	}
	if uint32(d) < uint32(l2+l3<<2) {
		g = d
		h = e
		goto d
	}
	f = d
	b = e
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = j - b
	return (f - l2) >> 2
b:
	f = l2
	b = c
	goto a
c:
	f = l2
	b = c
	goto a
e:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[48]))))
	if n != 0 {
		goto g
	}
	o = -1
h:
	p = o
	goto f
g:
	o = n
	goto h
}
func Fn3859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, i, j, g, h, k, l, n, o, p, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = c + i
	if i == 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	g = l2
	h = c
d:
	k = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	l = k & 255
	if k < 0 {
		goto e
	}
	p = l
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	d = g + 4
	e = h + 1
	if uint32(j) <= uint32(e) {
		f = d
		b = e
		goto a
	}
	if uint32(d) < uint32(l2+l3<<2) {
		g = d
		h = e
		goto d
	}
	f = d
	b = e
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = j - b
	return (f - l2) >> 2
b:
	f = l2
	b = c
	goto a
c:
	f = l2
	b = c
	goto a
e:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[49]))))
	if n != 0 {
		goto g
	}
	o = -1
h:
	p = o
	goto f
g:
	o = n
	goto h
}
func Fn4030(m *base.Module, l0 int32, l1 int32) {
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
	o = *(*int32)(unsafe.Add(a, _consts[50]))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = Fn9654(m, o, p, 8788324, 8, 1, d)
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
	u = Fn11646(m, f)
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
	Fn9523(m)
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
func Fn4102(m *base.Module, l0 int32) {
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
	Fn4101(m, l0)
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
	Fn11869(m, 0, 8914978, b)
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
	Fn11869(m, 0, 8893983, b+16)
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
	Fn11863(m, 2, 8868963, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4209(m *base.Module) {
	a := m.M
	var c, f, n, d, b, g, o, p, e, h, i, q, r, s, j, k int32
	var l, t, u, v int32
	c = *(*int32)(unsafe.Add(a, _consts[51]))
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if f != 0 {
		goto b
	}
	l = c
c:
	Fn11312(m, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn9438(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = 0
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
	k = *(*int32)(unsafe.Add(a, _consts[51]))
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
func Fn4277(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, h, c, i, j, e, k, b, l, n, o, p, q, r, f int32
	var s, t, u int32
	_ = t
	g = m.G0
	d = g - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, _consts[52]))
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
	e = Fn4167(m)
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
	s = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	t = Fn11283(m, s, f, d)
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
	q = Fn11766(m, b+16, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	f = r
	goto f
}
func Fn4321(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, i, j, d, k, l, n int32
	e = m.G0
	b = e - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 20240423 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 20240423
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	Fn11865(m, 1, 8956036, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn11865(m, 1, 8515955, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = Fn11250(m, 25635220, 8639846, 3)
	a = m.M
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	i = Fn11290(m, 25544168, h, g, b+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.G0 = b + 32
	if i != 0 {
		goto d
	}
	d = -1
e:
	return d
a:
	return 0
d:
	d = 0
	goto e
}
func Fn4466(m *base.Module, l0 int32) {
	a := m.M
	var b, c, h, e, i, j, k, l, d, n, f, o, p, q, r, s int32
	var g int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if b != 0 {
		goto d
	}
e:
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	e = h - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&-1008 != 0 {
		goto c
	}
	Fn11207(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	Fn9622(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	f = n - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p&-1008 != 0 {
		goto b
	}
	Fn11207(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn9438(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto e
f:
	Fn11591(m, c)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto c
	}
a:
	return
g:
	Fn11591(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4749(m *base.Module, l0 int32, l1 int32) {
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
	u = Fn9261(m, t+16, g, b, g)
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
	Fn9523(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto a
	}
b:
	return
d:
	p = *(*int32)(unsafe.Add(a, _consts[54]))
	f = 0
	q = Fn10001(m, p, f, 8490495, f)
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
func Fn4918(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, e, g, n, o, h, f, p, c, d, q, i, r int32
	j = m.G0
	b = j - 4096
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[55]))
	if b == 0 {
		goto d
	}
	n = Fn27955(m, e)
	a = m.M
	if 4096 < uint32(n+1) {
		goto e
	}
	o = Fn27949(m, b, e)
	a = m.M
	h = o
f:
	f = h
a:
	if f == 0 {
		goto g
	}
	c = Fn27955(m, b)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(r)
b:
	m.G0 = b + 4096
	return
c:
	Fn9523(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto b
	}
h:
	return
d:
	g = Fn27951(m, e)
	a = m.M
	if g != 0 {
		h = g
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = 48
	f = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, _consts[19])) = 68
	f = 0
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	p = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[56])) = p
	goto b
i:
	base.MemoryCopy(m, i, b, c)
	goto j
}
func Fn5022(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, n, f, b, o, p, q, g, r, s, h, t, u, e, v, w int32
	var i, x, j, d, k, y, z, l int32
	c = 0
	n = m.G0
	f = 16
	b = n - f
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if p == 8 {
		goto c
	}
	g = c
d:
	r = Fn9561(m, o, g, 9067766, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == -1 {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if t != 8 {
		d = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(u-8)))
	if e == 0 {
		d = c
		goto a
	}
	v = Fn5545(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v < 0 {
		d = c
		goto a
	}
	i = 0
	x = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if i < x {
		goto e
	}
	j = i
f:
	d = j
a:
	k = 1
	y = Fn5447(m, d, k, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto g
	}
	l = 3
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	m.G0 = b + 16
	return
c:
	g = l0 + f
	goto d
b:
	return
e:
	j = e
	goto f
g:
	l = 2
	goto h
}
func Fn5318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	i = Fn9542(m, c, h)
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
	Fn9525(m, k, l, 0, n, j)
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
	x = Fn5471(m, l1, l5, l3, l2, 8725775, b)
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
	Fn9524(m, g, g)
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
func Fn5371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, i, j, k, l, n, c int32
	d = m.G0
	a = d - 48
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = a + 36
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = a + 32
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = a + 40
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = a + 44
	f = Fn9560(m, e, 8701582, a+16)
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
	m.G0 = a + 48
	return c
a:
	return 0
b:
	h = *(*int32)(unsafe.Add(b, uint32(a)+44))
	*(*int32)(unsafe.Add(b, uint32(a))) = h
	i = *(*int32)(unsafe.Add(b, uint32(a)+40))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = i
	j = *(*int32)(unsafe.Add(b, uint32(a)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = j
	k = *(*int32)(unsafe.Add(b, uint32(a)+32))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = k
	l = Fn5471(m, l1, l4, l2, 9076834, 8427025, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = l
	c = 0
	goto c
}
func Fn5378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, i, j, k, l, c int32
	var n float64
	d = m.G0
	a = d - 80
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = a + 60
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = a - -64
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = a + 72
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = a + 76
	f = Fn9560(m, e, 8389827, a+32)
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
	h = *(*int32)(unsafe.Add(b, uint32(a)+60))
	*(*int32)(unsafe.Add(b, uint32(a+16))) = h
	i = *(*int32)(unsafe.Add(b, uint32(a)+76))
	*(*int32)(unsafe.Add(b, uint32(a))) = i
	j = *(*int32)(unsafe.Add(b, uint32(a)+72))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = j
	n = *(*float64)(unsafe.Add(b, uint32(a)+64))
	*(*float64)(unsafe.Add(b, uint32(a)+8)) = n
	k = Fn5471(m, l1, l4, l2, 9011740, 8426940, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = k
	c = 0
	goto c
}
func Fn5411(m *base.Module, l0 int32, l1 int32) int64 {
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
	Fn8924(m, 0, 2, 8916400, b)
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
	o = Fn11629(m, e+g, n, b+28, b+g, 1, h, h)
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
func Fn5495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	q = Fn5453(m, b, l1, l2, l3, b)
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
	s = Fn5455(m, l1, l2, l3, 1, 2)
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
	d = Fn5458(m, l2, b+28)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5459(m, l2, d, h, b+8)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn9438(m, d)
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
	o = Fn11301(m, n, b+8)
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
func Fn5498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	r = Fn5453(m, b, l1, l2, l3, b)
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
	t = Fn5455(m, l1, l2, l3, f, f)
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
	d = Fn5458(m, l2, b+28)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5459(m, l2, d, i, b+8)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn9438(m, d)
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
	p = Fn11301(m, o, b+8)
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
func Fn5502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, A, b, i, j, B, C, D, d, c, e, k, l, n, E, o int32
	var p, q, r, f, s, F, t, G, H, u, I, J, K, L, N int32
	var v, w, x, y, g, z, O int64
	_ = L
	h = 0
	A = m.G0
	b = A - 1056
	m.G0 = b
	i = b + 32
	j = 1024
	base.MemoryFill(m, i, h, j)
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	B = Fn5444(m, l2, i, j, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 0 <= B {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	u = -1
f:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if I == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	L = Fn11301(m, K, b+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
h:
	m.G0 = b + 1056
	return u
a:
	return 0
d:
	D = int32(*(*int8)(unsafe.Add(a, uint32(b)+32)))
	w = 0
	d = b + 32 | 1
b:
	c = d + 1
	e = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	k = e & 255
	if k == 32 {
		d = c
		goto b
	}
	if 4294967290 < uint32(e-14) {
		d = c
		goto b
	}
	l = 1
	switch k - 43 {
	case 0:
		n = l
		goto c
	default:
	case 2:
		goto i
	}
	o = c - 1
	p = e
	q = l
j:
	r = p - 48
	if uint32(r) <= 9 {
		goto k
	}
	g = w
l:
	if q != 0 {
		goto m
	}
	z = g
n:
	G = Fn5501(m, b+16, l2, D, z, l4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if 0 <= G {
		u = h
		goto f
	}
	goto e
c:
	E = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	o = c
	p = E
	q = n
	goto j
i:
	n = 0
	goto c
k:
	f = o + 1
	s = r
	x = w
o:
	y = x*10 - base.I64_extend_i32_u(s)
	F = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	t = F - 48
	if uint32(t) < 10 {
		f = f + 1
		s = t
		x = y
		goto o
	}
	g = y
	goto l
m:
	z = 0 - g
	goto n
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	O = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = O
	goto h
}
func Fn5531(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, k, l, n, o, p, q, r, s, c int32
	var d, e int64
	_ = r
	f = m.G0
	b = f - 32
	m.G0 = b
	g = Fn11256(m, base.I32_wrap_i64(l2))
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if 0 < l2 {
		goto c
	}
d:
	c = 0
e:
	m.G0 = b + 32
	return c
a:
	return 0
c:
	d = l2
f:
	i = Fn5456(m, l0, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i < 0 {
		c = -1
		goto e
	}
	k = Fn11253(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5457(m, l0, b+16, n, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if base.B2i32(l3 != -559038242) == 0 {
		goto g
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = Fn11300(m, q, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = d - 1
	if e != 0 {
		d = e
		goto f
	}
	goto d
g:
	Fn5506(m, b+16, 2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5621(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, d, b, i, j, k, e, l, n, f, o, p, c, g, q int32
	h = m.G0
	d = 16
	b = h - d
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if j == 8 {
		goto d
	}
	e = 0
e:
	l = Fn9561(m, i, e, 9067766, b)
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
	Fn5631(m, g, l1, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto c
}
func Fn5905(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, k, l, n, e, f, c, g, h, o, p, b, q, r, s int32
	var t, i, j, u int64
	d = 0
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < d {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch n - 36 {
	case 0, 7, 9:
		goto e
	default:
	case 6:
		goto f
	}
a:
	Fn9438(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = m.G0
	m.G0 = s + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn9438(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f == 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if t <= 0 {
		b = f
		goto b
	}
	c = d
	i = 0
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(g+c)))
	if h == 0 {
		b = g
		goto b
	}
	Fn5905(m, h, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	j = i + 1
	u = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if j < u {
		c = c + 4
		i = j
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b = p
	goto b
e:
	if l1 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 0 {
		b = e
		goto b
	}
	goto a
c:
	return
}
func Fn5977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, d, i, b, j, e, k, f, l, n, o, c, p, q, r, s int32
	var t, u, v, w, g, x, y, z, A, B, C, D int32
	h = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[59])))
	if h != 43 {
		goto c
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+8)))
	if r != 0 {
		goto d
	}
e:
	Fn9438(m, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
c:
	d = 0
	Fn8924(m, d, 1, 8884443, d)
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
	Fn11795(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = o
b:
	Fn9438(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn9438(m, l3)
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
	y = Fn11659(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn9588(m, l2+81952, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn9438(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	v = Fn11659(m, u)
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
func Fn6163(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, d, c, h, b, e, i, j, f, k, l, n, o, p, q, r int32
	var s, t, u, v, w int32
	_, _ = t, v
	g = m.G0
	d = 16
	c = g - d
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(h-d)))
	if b == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if o != 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if p == 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if q&32 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	s = *(*int32)(unsafe.Add(a, _consts[61]))
	t = Fn10001(m, s, 0, 8583559, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[60]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	Fn11869(m, f, 8491073, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = *(*int32)(unsafe.Add(a, _consts[61]))
	if i == j {
		goto a
	}
	goto g
b:
	return
e:
	Fn9523(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
c:
	v = Fn9569(m, l1, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6232(m *base.Module, l0 int32, l1 int32) {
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
	b = Fn27955(m, g)
	a = m.M
	c = Fn9485(m, b&-8+24)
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
	Fn9523(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
c:
	e = *(*int32)(unsafe.Add(a, _consts[60]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	Fn11869(m, f, 8491073, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
g:
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = *(*int32)(unsafe.Add(a, _consts[61]))
	if l == n {
		goto f
	}
	goto h
d:
	base.MemoryCopy(m, h, g, b)
	goto e
}
func Fn6245(m *base.Module, l0 int32, l1 int32) {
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
	b = Fn27955(m, g)
	a = m.M
	c = Fn9485(m, b&-8+24)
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
	Fn9523(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
c:
	e = *(*int32)(unsafe.Add(a, _consts[60]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	Fn11869(m, f, 8491073, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
g:
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = *(*int32)(unsafe.Add(a, _consts[61]))
	if l == n {
		goto f
	}
	goto h
d:
	base.MemoryCopy(m, h, g, b)
	goto e
}
func Fn6264(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, c, y, z, A, B, l, n, C, D, o, E, p, b, q, F int32
	var G, g, h, H, r, i, s, d, e, I, t, J, K, u, j, v int32
	var k, f, L, N, w int32
	_ = F
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	z = Fn9560(m, y, 9051863, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z == -1 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(B-16)))
	if l == 0 {
		goto f
	}
	p = l + 132
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == 0 {
		goto g
	}
	g = q
h:
	h = *(*int32)(unsafe.Add(a, uint32(p)+16))
	H = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = *(*int32)(unsafe.Add(a, uint32(h+(H|g)<<2)))
	if r == -1 {
		goto i
	}
	i = r + h
	s = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if s == b {
		k = i
		goto d
	}
	d = i
	e = s
j:
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if I != g {
		goto b
	}
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t != J {
		goto b
	}
	K = Fn27942(m, e+16, b+16, t)
	a = m.M
	if K == 0 {
		k = d
		goto d
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u == -1 {
		goto k
	}
	j = u + h
	v = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if v != b {
		d = j
		e = v
		goto j
	}
	k = j
d:
	f = k
e:
	if f == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if N&64 != 0 {
		goto m
	}
	w = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
a:
	m.G0 = c + 16
	return
c:
	return
f:
	n = *(*int32)(unsafe.Add(a, _consts[60]))
	if n != 0 {
		goto o
	}
p:
	o = 0
	Fn11869(m, o, 8491073, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	goto a
o:
	C = *(*int32)(unsafe.Add(a, uint32(n)+16))
	D = *(*int32)(unsafe.Add(a, _consts[61]))
	if C == D {
		goto a
	}
	goto p
g:
	F = Fn11765(m, b)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = G
	goto h
i:
	f = 0
	goto e
k:
	f = 0
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
m:
	w = 3
	goto n
}
func Fn6299(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, c, n, d, e, o, p, f, q, r, s int32
	var t, u, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	j = Fn9560(m, i, 9051863, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[62]))
	if l != 2 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[63]))
	if d == 0 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if p == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(d)+20))
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, 25549620, r)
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
	Fn11869(m, c, 8775793, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	e = 0
	Fn11869(m, e, 8604325, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
e:
	f = 0
	Fn8924(m, f, 2, 8684957, f)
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
func Fn6302(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, c, n, d, e, o, p, f, q, r, s int32
	var t, u, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	j = Fn9560(m, i, 9051863, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[62]))
	if l != 2 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[63]))
	if d == 0 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if p == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(d)+32))
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, 25549620, r)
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
	Fn11869(m, c, 8775793, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	e = 0
	Fn11869(m, e, 8604325, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
e:
	f = 0
	Fn8924(m, f, 2, 8662895, f)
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
func Fn6480(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, r, s, d, t, u, v, w, x, e, y, c int32
	var f, z, A, i, B, C, j, D, E, F, k, G, H, I, g, h int32
	var J, K, L, N, O, P, Q, l int32
	n = m.G0
	b = n - 32
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	p = Fn9560(m, o, 8514385, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d != t {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = 0
	y = m.G0
	c = y - 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(e)
	if d == e {
		goto b
	}
	if d != 1 {
		goto f
	}
	h = e
g:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+h))))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+h))))
	P = J | (L ^ O)
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(P)
b:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = int32(uint32(Q-l)>>31) - l
c:
	m.G0 = b + 32
	return
a:
	return
d:
	r = *(*int32)(unsafe.Add(a, _consts[60]))
	Fn6476(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
e:
	u = *(*int32)(unsafe.Add(a, _consts[65]))
	Fn9536(m, u, 1, 8736703, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
f:
	f = e
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = A + f
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = C + f
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	E = z | (B ^ D)
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	k = 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i+k))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j+k))))
	I = F | (G ^ H)
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(I)
	g = f + 2
	if d&-2 != g {
		f = g
		goto h
	}
	if d&1 == 0 {
		goto b
	}
	h = g
	goto g
}
func Fn6559(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, c, r, s, t, u, v, w, x, y, d, z, f, A, g, b int32
	var h, i, j, k, l, e, n, o, p, B int32
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	s = Fn9560(m, r, 8580241, c)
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
	d = Fn9463(m)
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
	Fn27412(m, h, f)
	a = m.M
	i = b + 800
	Fn27412(m, i, f+32)
	a = m.M
	j = b + 320
	Fn27439(m, j, h)
	a = m.M
	k = b + 160
	Fn27439(m, k, i)
	a = m.M
	l = b + 640
	Fn27421(m, l, k)
	a = m.M
	e = b + 480
	Fn27417(m, e, j, l)
	a = m.M
	n = b + 600
	Fn27416(m, b, e, n)
	a = m.M
	o = b + 520
	p = b + 560
	Fn27416(m, b+40, o, p)
	a = m.M
	Fn27416(m, b+80, p, n)
	a = m.M
	Fn27416(m, b+120, e, o)
	a = m.M
	Fn27437(m, d+16, b)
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
	u = *(*int32)(unsafe.Add(a, _consts[60]))
	Fn6476(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, _consts[65]))
	Fn9536(m, x, 1, 8748761, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6626(m *base.Module, l0 int32, l1 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[66]))
	if g == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+24))
	d = Fn11256(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 775
	i = *(*int32)(unsafe.Add(a, _consts[66]))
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
	Fn9523(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		return
	}
a:
	return
e:
	e = 23159960
	f = 7
	goto b
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn9628(m, v, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn11300(m, d, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6719(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, i, b, d, j, k, l, n, e, o, f, p, q, r, g, s int32
	var t, h int32
	c = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	k = Fn9560(m, j, 8495975, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d-4128)))
	if n == 0 {
		goto c
	}
	f = d - 4104
	p = Fn27955(m, f)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = Fn7854(m, f, p, q, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if t&64 != 0 {
		goto d
	}
	h = 262
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
b:
	m.G0 = b + 16
	return
a:
	return
c:
	e = 0
	Fn11869(m, e, 8894106, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	h = 6
	goto e
}
func Fn6795(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, d, e, n, f, o, c, p, q, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	k = Fn9560(m, j, 8719175, b)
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
	c = Fn9236(m, d, f)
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
	Fn11869(m, e, 8894106, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	Fn9533(m, 1, 9211844, 0)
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
func Fn6811(m *base.Module, l0 int32) int32 {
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
	q = Fn6721(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == -1 {
		goto d
	}
	f = 0
	Fn6724(m, f, b, f, f, e)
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
	k = Fn6721(m, b)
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
func Fn6868(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, i, j, k, d, l, n, o, p, q, b, r, c, e, s int32
	var f, t, u, v int32
	_ = o
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g == 4 {
		goto c
	}
	i = Fn6863(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[60]))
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
	n = *(*int32)(unsafe.Add(a, _consts[67]))
	o = Fn9980(m, n, 8844935, 0)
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
	Fn11207(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
g:
	Fn11795(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
}
func Fn6894(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, l, b, n, g, h, i, d, j, o, p, q, r, s, t, u int32
	var v, w, e, k, x, y, z, c int32
	_ = q
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[60]))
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
	q = Fn11432(m, d, p, j, 8806858, 7, b, 2, i, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[60]))
	if s != 0 {
		c = f
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if t == 4 {
		goto d
	}
	v = Fn11633(m, b, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	e = v
e:
	k = 0
	Fn11796(m, b)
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
	y = Fn11676(m, i, h)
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
func Fn6961(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, e, c, f, n, g, o, d, p, q int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	k = Fn9560(m, j, 9051863, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != -1 {
		goto c
	}
d:
	m.G0 = b + 16
	return
b:
	return
c:
	e = i - 8
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f&64 != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	g = n - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto a
	}
	if f&128 != 0 {
		goto e
	}
	Fn9438(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if p&64 == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	goto d
e:
	Fn27978(m, c)
	a = m.M
	goto a
f:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	goto g
}
func Fn6969(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, c, o, f, p, g, q, d, h, i, j, r, e, k, s int32
	var b, t int32
	var u int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(c-48)))
	if o == -1 {
		goto c
	}
	g = c - 112
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
b:
	Fn9523(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
e:
	return
c:
	f = 0
	Fn11869(m, f, 8922423, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	return
d:
	d = c - 120
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h&65280 == 0 {
		b = d
		goto a
	}
	if h&255 == 10 {
		goto f
	}
	e = d
g:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
	b = e
a:
	u = *(*int64)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l1))) = u
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = i + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if r == 0 {
		b = j
		goto a
	}
	e = j
	goto g
}
func Fn6973(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, c, o, f, p, g, q, d, h, i, j, r, e, k, s int32
	var b, t int32
	var u int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(c-48)))
	if o == -1 {
		goto c
	}
	g = c + -64
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
b:
	Fn9523(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
e:
	return
c:
	f = 0
	Fn11869(m, f, 8922423, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	return
d:
	d = c - 72
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h&65280 == 0 {
		b = d
		goto a
	}
	if h&255 == 10 {
		goto f
	}
	e = d
g:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
	b = e
a:
	u = *(*int64)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l1))) = u
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = i + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if r == 0 {
		b = j
		goto a
	}
	e = j
	goto g
}
func Fn6974(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, c, o, f, p, g, q, d, h, i, j, r, e, k, s int32
	var b, t int32
	var u int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(c-48)))
	if o == -1 {
		goto c
	}
	g = c - 80
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
b:
	Fn9523(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
e:
	return
c:
	f = 0
	Fn11869(m, f, 8922423, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	return
d:
	d = c - 88
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h&65280 == 0 {
		b = d
		goto a
	}
	if h&255 == 10 {
		goto f
	}
	e = d
g:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
	b = e
a:
	u = *(*int64)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l1))) = u
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = i + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if r == 0 {
		b = j
		goto a
	}
	e = j
	goto g
}
func Fn7057(m *base.Module, l0 int32) {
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
	Fn11796(m, l0+48)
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
	w = Fn9486(m, l, 40)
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
	Fn11459(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11796(m, r+s*40+8)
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
func Fn7223(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, r, f, g, s, h, i, d, t, u, j, k, v, l, n, o int32
	var e, w, x, p, q, b int32
	c = Fn11676(m, l0, l1)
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
func Fn7227(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[68])) = 2
	*(*int32)(unsafe.Add(a, _consts[69])) = b
	*(*int32)(unsafe.Add(a, _consts[70])) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	h = Fn10030(m, 25552224, 25552272)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if j == 4 {
		goto b
	}
	l = Fn11633(m, b, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn11796(m, b)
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
func Fn7300(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, f, s, g, t, e, u, h, i, v, w, j, k, l, n int32
	var x, y, d, z, A, c, o, p, q int32
	r = m.G0
	b = r - 16
	m.G0 = b
	f = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != f {
		goto d
	}
	e = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 4 {
		goto e
	}
	i = 1
	v = Fn9548(m, e, b+12, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto f
	}
	j = i
	k = e
	l = 9
g:
	n = 0
	Fn9525(m, l, j, n, n, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	if d < 0 {
		goto h
	}
	A = m.G0
	c = A - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	o = 1000000
	p = base.I32_div_u_s(d, o)
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(p)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = (d - p*o) * 1000
	q = Fn27707(m, c)
	a = m.M
	if q != 0 {
		goto i
	}
j:
	m.G0 = c + 16
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = y
	goto c
d:
	g = 1
	Fn9524(m, g, g)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		j = 0
		k = 0
		l = f
		goto g
	}
a:
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = h
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	Fn9533(m, 1, 8432833, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, _consts[19])) = q
	goto j
}
func Fn7328(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn9542(m, f, p)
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
	Fn9525(m, s, t, 0, u, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	return
d:
	v = *(*int32)(unsafe.Add(a, _consts[71]))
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
	P = Fn27942(m, d+16, b+16, z)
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
	R = *(*int32)(unsafe.Add(a, _consts[72]))
	if R != 0 {
		goto o
	}
a:
	return
g:
	n = 1
	Fn9524(m, n, n)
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
	J = Fn11765(m, b)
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
	S = Fn11401(m, C, 16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[72]))
	V = Fn11308(m, U, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn7433(m *base.Module, l0 int32, l1 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[60]))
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
	Fn9525(m, k, n, 0, j, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9208(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn7432(m, o, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn9211(m, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
c:
	d = 1
	Fn9524(m, d, d)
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
	s = *(*int32)(unsafe.Add(a, _consts[73]))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s == t {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[74]))
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if u == v {
		goto b
	}
	Fn9532(m, 1, 8868169, 0)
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
func Fn7613(m *base.Module, l0 int32, l1 int32) {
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
	s = Fn9548(m, c, b+12, j)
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
	Fn9525(m, l, k, o, o, n)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
g:
	m.G0 = b + 16
	return
a:
	Fn7361(m, d)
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
	Fn9524(m, h, g)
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
func Fn7687(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn9551(m, i, s)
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
	n = Fn9551(m, j, t)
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
	Fn9525(m, z, y, 0, w, x)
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
	O = *(*float64)(unsafe.Add(a, uint32(g<<3)+uint32(_consts[75])))
	b = O
a:
	*(*float64)(unsafe.Add(a, uint32(l1))) = b
	return
e:
	r = 2
	Fn9524(m, r, r)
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
	N = Fn27824(m, c)
	a = m.M
	b = N
	goto a
c:
	b = o
	goto a
p:
	Q = *(*float64)(unsafe.Add(a, uint32(g<<3)+uint32(_consts[76])))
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
	P = Fn27824(m, base.F64_abs(base.F64_div(c, d)))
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
func Fn7719(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn9551(m, k, E)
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
	s = Fn9551(m, l, F)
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
	Fn9525(m, L, K, 0, I, J)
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
	Fn9524(m, D, D)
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
func Fn7720(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, s, g, t, b, u, h, v, c, w, i, x, j, k, l, n int32
	var o, p, y int32
	var z, d, q, A, e, r float64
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
	d = Fn9551(m, b, h)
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
	e = Fn9551(m, c, i)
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
	Fn9525(m, p, o, 0, l, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_div(q, r)
	return
c:
	g = 2
	Fn9524(m, g, g)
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
func Fn7721(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn9551(m, b, h)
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
	e = Fn9551(m, c, i)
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
	Fn9525(m, p, o, 0, l, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	B = Fn27848(m, q, r)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l1))) = B
	return
c:
	g = 2
	Fn9524(m, g, g)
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
func Fn7738(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, d, i, e, j, k, l, n, o, c int32
	var p, q int64
	_ = k
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	b = Fn9102(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[77]))
	if d != -1 {
		goto d
	}
e:
	if b != 0 {
		goto f
	}
	k = 25552328
	l = Fn12051(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[77])) = l
	n = Fn12052(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[78])) = n
	o = *(*int32)(unsafe.Add(a, _consts[77]))
	c = o
a:
	if c < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return
b:
	Fn9523(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
c:
	return
d:
	i = *(*int32)(unsafe.Add(a, _consts[78]))
	if i != -1 {
		c = d
		goto a
	}
	goto e
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[77])) = e
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[78])) = j
	p = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*uint32)(unsafe.Add(a, _consts[79])) = uint32(p)
	q = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, _consts[80])) = q
	c = e
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
}
func Fn7793(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, e, p, f, g, h, q, i, j, k, l, r, b, s, t int32
	var c, u, n, v int32
	d = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != d {
		goto b
	}
	g = l0 + 48
	h = 9
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if q == h {
		goto c
	}
	i = 1
	j = h
	k = g
	l = 14
d:
	Fn9525(m, j, i, 0, l, k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
c:
	b = Fn7794(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if n&65280 != 0 {
		goto f
	}
g:
	return
b:
	e = 1
	Fn9524(m, e, e)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		f = 0
		i = f
		j = d
		k = 0
		l = f
		goto d
	}
a:
	return
e:
	Fn9532(m, 1, 8433560, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
	goto g
}
func Fn7992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, f, c, i, j, d, e, k, l, q, n, g, o, p, h, r int32
	if l2 != 0 {
		goto b
	}
	h = l0
c:
	r = 0
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(r)
	return h - l0
b:
	a = l1
	f = l2
	c = l0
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
		a = n + o
		f = g
		c = p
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
func Fn8042(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn9545(m, j, i)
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
	Fn9525(m, n, o, 0, p, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	return
a:
	u = *(*int32)(unsafe.Add(a, _consts[81]))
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
	Fn9524(m, e, d)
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
func Fn8131(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, b, l, f, g, c, n, h, o, d, p, e, i, q, r int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if f != 0 {
		goto b
	}
	d = b
c:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 6
	p = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = p
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if i&65280 != 0 {
		goto d
	}
e:
	return
a:
	Fn9523(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
f:
	return
b:
	g = b + 32
	c = g
g:
	Fn11594(m, b, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	h = c + 16
	if h != g+f<<4 {
		c = h
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = o
	goto c
d:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
	goto e
}
func Fn8307(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, b, g, h, i, j, k, l, n, d, o, p, q, r int32
	var s, t, u int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+240)))
	if e == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if f != 7 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(g) < 2 {
		goto c
	}
	h = Fn11278(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if j&64 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = k - 1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	d = Fn11289(m, n, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if p == 1 {
		goto d
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	Fn9586(m, d, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = u + 1
b:
	return
a:
	return
d:
	q = Fn11253(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	goto e
}
func Fn8358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, c, l, n, o, p, q, r, d int32
	var s, t, u, v, w int32
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == 0 {
		goto c
	}
	d = Fn8357(m, l0, l1, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.T0[u].(func(*base.Module, int32, int32))(m, t, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn9438(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g == 0 {
		goto b
	}
	if l2 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	j = Fn11843(m, b+28, 0, 9138434, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = j
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.T0[o].(func(*base.Module, int32, int32, int32))(m, l, n, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9438(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	h = Fn11843(m, b+28, 0, 9138425, b+16)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		c = h
		goto e
	}
a:
	return
}
func Fn8368(m *base.Module) int32 {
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
	i = *(*int32)(unsafe.Add(a, _consts[82]))
	if i != -1 {
		goto b
	}
c:
	o = 25632660
	p = *(*int32)(unsafe.Add(a, _consts[85]))
	d = 44
	q = Fn11250(m, p+d, 8685288, 4)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+36))
	*(*int32)(unsafe.Add(a, _consts[86])) = s
	t = *(*int32)(unsafe.Add(a, _consts[85]))
	u = Fn11250(m, t+d, 8708488, 3)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+36))
	*(*int32)(unsafe.Add(a, _consts[87])) = w
	e = *(*int32)(unsafe.Add(a, _consts[88]))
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
	j = 25632812
	k = *(*int32)(unsafe.Add(a, _consts[83]))
	c = 1
	*(*int32)(unsafe.Add(a, _consts[83])) = k + c
	l = 25632904
	n = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, _consts[84])) = n + c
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
func Fn8427(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, d, q, r, s, t, e, f, u, c, g, h int32
	var i, j, v, w, k int32
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	if o == 8 {
		goto c
	}
	d = 0
d:
	q = Fn9561(m, n, d, 8556645, b)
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
	g = Fn27955(m, c)
	a = m.M
	h = 0
	if h < g {
		goto g
	}
	i = h
h:
	j = i
i:
	v = Fn13136(m, e, c, j)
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
	Fn11869(m, f, 8490453, f)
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
func Fn8428(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n, o, d, e, p, q, r, s int32
	var f int32
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	if i == 8 {
		goto c
	}
	c = 0
d:
	k = Fn9561(m, h, c, 8556645, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	d = *(*int32)(unsafe.Add(a, uint32(o-8)))
	if d == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	r = Fn13135(m, d, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto f
	}
	f = 3
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
b:
	m.G0 = b + 32
	return
c:
	c = l0 + 16
	goto d
a:
	return
e:
	e = 0
	Fn11869(m, e, 8490453, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
f:
	f = 2
	goto g
}
func Fn8468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, c, j, e, k, l, n, o, p, q, d, r, s int32
	var f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = Fn27955(m, l0)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[90]))
	c = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	e = Fn11283(m, 25633224, c, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
d:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if r&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	f = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto b
	}
	Fn27978(m, c)
	a = m.M
b:
	m.G0 = b + 16
	return
a:
	return
c:
	l = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if l&128 != 0 {
		goto e
	}
	p = Fn9458(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
f:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	goto d
e:
	n = Fn9436(m, 12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
	goto f
}
func Fn8481(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, b, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t, e int32
	c = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	h = Fn9560(m, g, 8495955, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, _consts[92]))
	d = Fn11502(m, k, 8395290, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, _consts[93]))
	r = Fn11502(m, p, 8396871, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if t != 0 {
		goto c
	}
	e = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
b:
	m.G0 = b + 32
	return
a:
	return
c:
	e = 3
	goto d
}
func Fn8492(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, q, d, c, r, s, g, t, u, e, v, w int32
	var h, i, f, j, k int32
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	o = Fn9560(m, n, 8580241, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == -1 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(q-32)))
	if d != 0 {
		goto e
	}
f:
	Fn11873(m, 8490889, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	if s == 1 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u == 0 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		f = -1
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn27978(m, v)
	a = m.M
	if e == 0 {
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if w == 0 {
		goto d
	}
	h = Fn27951(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	if h != 0 {
		f = 0
		goto c
	}
	Fn27552(m, c+8, 14, 0)
	a = m.M
	j = -1
j:
	if j != 0 {
		goto k
	}
	k = 3
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if c != 0 {
		goto g
	}
	goto f
h:
	g = 0
	Fn11869(m, g, 8915667, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
c:
	j = f
	goto j
d:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	f = i
	goto c
k:
	k = 2
	goto l
}
func Fn8610(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, c, l, n, f, o, d, g, p, q, r, s, t, h, u int32
	var v, w, i, x, y, z, e, A, B, j int32
	k = m.G0
	b = k - 16
	m.G0 = b
	if l1 != 0 {
		goto c
	}
d:
	d = 0
e:
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	s = Fn11843(m, b+12, 0, 8569044, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 1
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	i = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l0, u, s)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i == 1 {
		e = h
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	z = *(*int32)(unsafe.Add(a, uint32(y)+520))
	if z != 0 {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d
	e = i
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = e
g:
	m.G0 = b + 16
	return j
c:
	c = 23109536
h:
	l = *(*int32)(unsafe.Add(a, uint32(c+4)))
	n = Fn27944(m, l, l1)
	a = m.M
	if n == 0 {
		goto i
	}
	f = c + 28
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		c = f
		goto h
	}
	goto d
i:
	d = c
	goto e
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	p = *(*int32)(unsafe.Add(a, uint32(g)+556))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.T0[q].(func(*base.Module, int32, int32, int32, int32))(m, g, 2019, 9209277, 8934056)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		j = 1
		goto g
	}
a:
	return 0
}
func Fn8659(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn11843(m, b+12, 0, 9004438, b)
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
	Fn9438(m, u)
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
	m.T0[i].(func(*base.Module, int32, int32, int32, int32))(m, d, 2000, 9209277, 8933879)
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
	m.T0[o].(func(*base.Module, int32, int32, int32, int32))(m, f, 2008, 9209277, 8397355)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = 1
	goto b
}
func Fn8660(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn11843(m, b+12, 0, 9004430, b)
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
	Fn9438(m, u)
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
	m.T0[i].(func(*base.Module, int32, int32, int32, int32))(m, d, 2000, 9209277, 8933879)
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
	m.T0[o].(func(*base.Module, int32, int32, int32, int32))(m, f, 2008, 9209277, 8397355)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = 1
	goto b
}
func Fn8778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.T0[p].(func(*base.Module, int32, int32, int32, int32))(m, g, 2054, 9209277, 8904140)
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
	m.T0[l].(func(*base.Module, int32, int32, int32, int32))(m, f, 2054, 9209277, 8904140)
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
func Fn8826(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, i, b, j, d, k, c, l, n, o, p, q, r, s int32
	var t, u, v, e, w int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[94]))
	i = *(*int32)(unsafe.Add(a, _consts[95]))
	b = Fn8571(m, i)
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
	r = *(*int32)(unsafe.Add(a, _consts[96]))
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
func Fn8846(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, c int32
	d = -2
	if l1 == 0 {
		c = d
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(e) <= 250 {
		goto b
	}
	switch e - 251 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	if uint32(l1) < 9 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 9
	j = *(*int32)(unsafe.Add(a, uint32(b)+1))
	c = j
a:
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	return f
e:
	if uint32(l1) < 4 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 4
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	return h | i<<16
d:
	if uint32(l1) < 3 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 3
	g = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	return g
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return -1
}
func Fn8966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[97])) = d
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
func Fn8980(m *base.Module) {
	a := m.M
	var v, w, x, y, z, A, n, g, o, h, i, B, p, C, b, q int32
	var j, r, c, k, D, s, d, E, F, G, H, t, l, I, e, u int32
	var f, J, K, L, N, O, P, Q int32
	_ = P
	v = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	if v != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[99]))
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if x != 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[101]))
	if base.B2i32(A != 0) == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, _consts[102]))
	if n != 0 {
		b = n
		goto b
	}
	g = 0
	o = *(*int32)(unsafe.Add(a, _consts[101]))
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
	*(*int32)(unsafe.Add(a, _consts[99])) = b
	q = *(*int32)(unsafe.Add(a, _consts[103]))
	if q != -1 {
		e = q
		goto c
	}
	j = 0
	r = *(*int32)(unsafe.Add(a, _consts[101]))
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
	*(*int32)(unsafe.Add(a, _consts[104])) = u
h:
	f = *(*int32)(unsafe.Add(a, _consts[99]))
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
	L = Fn9097(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto p
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if base.B2i32(L != -1)&(O^1) != 0 {
		goto e
	}
	P = 25633888
	Q = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = Q | 2
e:
	return
g:
	y = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[99])) = y
	z = *(*int32)(unsafe.Add(a, _consts[108]))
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
	F = *(*int32)(unsafe.Add(a, _consts[60]))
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
	t = *(*int32)(unsafe.Add(a, _consts[109]))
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
func Fn9022(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t int32
	c = Fn11253(m)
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
	Fn9576(m, l1, 8826753, 4, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn9572(m, l1, 8814154, 4, h&15)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn9572(m, l1, 8537363, 5, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn9572(m, l1, 8713665, 5, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn9572(m, l1, 8772672, 10, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn9572(m, l1, 8772617, 11, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn9572(m, l1, 8913178, 11, s)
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
func Fn9044(m *base.Module, l0 int32) {
	a := m.M
	var b, e, o, c, f, p, g, q, h, i, r, j, d, k, s, t int32
	var l, u, v, n int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)))
		if e != 0 {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			c = b + o<<2
			f = e
			for {
				p = *(*int32)(unsafe.Add(a, uint32(c)))
				Fn27978(m, p)
				a = m.M
				g = f - 1
				if g != 0 {
					c = c + 4
					f = g
					continue
				}
				break
				break
			}
			q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			h = q
		} else {
			h = b
		}
		Fn27978(m, h)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	} else {
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i != 0 {
		r = *(*int32)(unsafe.Add(a, uint32(l0)))
		if r != 0 {
			j = 0
			d = j
			k = j
			for {
				s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
				t = *(*int32)(unsafe.Add(a, uint32(s+d)))
				Fn27978(m, t)
				a = m.M
				l = k + 1
				u = *(*int32)(unsafe.Add(a, uint32(l0)))
				if uint32(l) < uint32(u) {
					d = d + 4
					k = l
					continue
				}
				break
				break
			}
			v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			n = v
		} else {
			n = i
		}
		Fn27978(m, n)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	} else {
	}
	return
}
func Fn9059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	l = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[110])))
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
	Fn9058(m, l0, b, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	m.G0 = b + 16
	return
c:
	c = Fn9488(m, l2, 1, 24)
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
	j = *(*int32)(unsafe.Add(a, _consts[14]))
	d = j
	goto a
e:
	f = 6
	goto f
}
func Fn9211(m *base.Module, l0 int32) {
	a := m.M
	var e, c, i, j, f, b, k, l, d, g, n, h, o int32
	_ = j
	e = *(*int32)(unsafe.Add(a, _consts[111]))
	if e != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[112]))
	if c != 0 {
		goto c
	}
d:
	return
b:
	*(*int32)(unsafe.Add(a, _consts[111])) = e - 1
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
	Fn9209(m, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto h
	}
	goto d
e:
	j = 25561352
	f = *(*int32)(unsafe.Add(a, _consts[113]))
	b = f - 1
	*(*int32)(unsafe.Add(a, _consts[113])) = b
	k = *(*int32)(unsafe.Add(a, _consts[114]))
	if uint32(b) <= uint32(k) {
		d = 0
		goto a
	}
	if uint32(b) <= 8 {
		d = b*12 + 25561360
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[115]))
	d = l + f*12 - 120
a:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, _consts[112])) = d
	return
f:
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = n
	goto g
h:
	return
}
func Fn9238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, n, f, g, o, h, i, j, c, d, b, e, p int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if f != 0 {
		goto d
	}
e:
	switch l1 - 2 {
	case 0:
		goto f
	default:
		b = -2
	case 3:
		goto g
	}
a:
	e = b
b:
	p = m.G0
	m.G0 = p + 32
	return e
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto h
	}
	if g != -2 {
		b = g
		goto a
	}
	goto e
h:
	return 0
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if l2 == 0 {
		goto i
	}
	d = 0
	if c&2 == d {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = c & -3
	b = d
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = l2
	i = 2147483647
	if uint32(i) <= uint32(h) {
		goto j
	}
	j = h
k:
	e = j
	goto b
j:
	j = i
	goto k
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = c | 2
	e = 0
	goto b
}
func Fn9282(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn9560(m, z, 9051863, b+16)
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
	p = *(*int32)(unsafe.Add(a, _consts[116]))
	if p != 0 {
		goto h
	}
	h = 25634944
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
	H = Fn27942(m, e+16, c+16, t)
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
	K = Fn9258(m, J)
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
	if P != 23126512 {
		o = x
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Fn11497(m, Q)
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
	C = Fn11765(m, c)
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
	Fn9215(m, g, 0, 8, w, 1, 46, 9213999, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = w
	goto e
}
func Fn9286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, d, b, h, e, i, j, k, l, n, o, f, p, q, r int32
	var s int32
	var t int64
	_ = k
	g = m.G0
	c = g - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = Fn9460(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(e)
	t = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	i = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = Fn10034(m, j, b, c, e, e)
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
	Fn9438(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	Fn11796(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn11796(m, d+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	Fn9438(m, d)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = c + 16
		return 0
	}
a:
	return 0
}
func Fn9294(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, d, b, h, e, i, j, k, l, n, o, f, p, q, r int32
	var s int32
	var t int64
	_ = k
	g = m.G0
	c = g - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = Fn9460(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(e)
	t = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	i = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = Fn10034(m, j, b, c, e, e)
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
	Fn9438(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	Fn11796(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn11796(m, d+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	Fn9438(m, d)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = c + 16
		return 0
	}
a:
	return 0
}
func Fn9309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, i, f, j, g, h, k, d, l, n, o, p, c int32
	var q, r int64
	e = -1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		c = e
		goto a
	}
	switch l1 {
	case 0:
		goto b
	case 1, 2, 3, 5:
		goto c
	case 4:
		goto d
	default:
		c = e
	}
a:
	return c
d:
	d = 0
	if l2 == d {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 2
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	q = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = r
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	p = n | o&254
	*(*uint8)(unsafe.Add(a, uint32(l2)+24)) = uint8(p)
	c = d
	goto a
c:
	h = 0
	if l2 == h {
		c = h
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	return 0
b:
	if l2 == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	f = Fn27877(m, i, l0+66)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if f != 0 {
		goto g
	}
	g = -1
h:
	return g
e:
	return 0
f:
	return 0
g:
	g = 0
	goto h
}
func Fn9318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	b = Fn9843(m, A, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = Fn11766(m, b+16, D)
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
	J = Fn27942(m, e+16, b+16, t)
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
	L = Fn11283(m, l0, b, c)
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
	Fn9438(m, b)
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
	E = Fn11765(m, b)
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
func Fn9346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, g, f, h, i, j, k, l, c int32
	d = -1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if 5 < uint32(e) {
		c = d
		goto a
	}
	if int32(1)<<(uint(e)%32)&50 == 0 {
		c = d
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if f&65280 != 0 {
		goto d
	}
e:
	switch l1 - 34 {
	case 0, 2:
		goto b
	case 1:
		goto f
	default:
	}
	switch l1 - 132 {
	case 0, 2:
		goto b
	default:
	}
f:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if j == 1 {
		goto g
	}
	Fn11695(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
h:
	c = 0
a:
	return c
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
	goto e
b:
	Fn11693(m, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto h
	}
c:
	return 0
g:
	Fn11796(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return -1
}
func Fn9357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, C, f, D, l, g, n, o, p, b, q, r, E, F, h, G int32
	var s, i, t, u, v, c, w, H, I, x, j, y, d, J, z, k int32
	var A, e, K int32
	B = m.G0
	m.G0 = B - 32
	C = m.G0
	if C < 0 {
		goto c
	}
	if l0 == l1 {
		e = 1
		goto a
	}
	f = 0
	D = *(*int32)(unsafe.Add(a, _consts[121]))
	l = *(*int32)(unsafe.Add(a, uint32(l1+D<<2+132)))
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	n = l2 + int32(uint32(g)>>3)&536870908
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if int32(uint32(o)>>(uint(g)%32))&1 != 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = int32(int64(int32(1)<<(uint(g)%32)) | int64(o))
	p = *(*int32)(unsafe.Add(a, uint32(l)+56))
	if p == 0 {
		e = f
		goto a
	}
	b = p
	q = f
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < 0 {
		goto e
	}
	if l0 == r {
		d = 1
		goto b
	}
	h = 0
	G = *(*int32)(unsafe.Add(a, _consts[121]))
	s = *(*int32)(unsafe.Add(a, uint32(r+G<<2+132)))
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	t = l2 + int32(uint32(i)>>3)&536870908
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if int32(uint32(u)>>(uint(i)%32))&1 != 0 {
		d = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = int32(int64(int32(1)<<(uint(i)%32)) | int64(u))
	v = *(*int32)(unsafe.Add(a, uint32(s)+56))
	if v == 0 {
		d = h
		goto b
	}
	c = v
	w = h
f:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = Fn9357(m, l0, H, l2)
	a = m.M
	if I != 0 {
		goto g
	}
	j = w
h:
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if y != 0 {
		c = y
		w = j
		goto f
	}
	d = j
b:
	J = m.G0
	m.G0 = J + 32
	if d != 0 {
		goto i
	}
	k = q
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if A != 0 {
		b = A
		q = k
		goto d
	}
	e = k
a:
	K = m.G0
	m.G0 = K + 32
	return e
c:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(x)
	j = x
	goto h
i:
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(z)
	k = z
	goto j
}
func Fn9403(m *base.Module, l0 int32) {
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
	b = Fn9485(m, c&-8+24)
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
	Fn11795(m, p)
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
func Fn9468(m *base.Module) int32 {
	a := m.M
	var b, j, k, l, n, o, d, g, h, c, e, p, q, f, i, r int32
	var s, t int32
	b = *(*int32)(unsafe.Add(a, _consts[81]))
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = o + 128
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(g) {
		goto d
	}
	h = d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if c != 0 {
		goto f
	}
	r = Fn9447(m, b, 11)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+208))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, 128)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
a:
	return 0
d:
	h = g
	goto e
g:
	Fn9435(m, 8903246)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	return c
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = *(*int32)(unsafe.Add(a, uint32(c)+124))
	f = p ^ (q ^ (c + 124))
	i = 8
	if e != int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(i)%32))^base.I32_rotr(f, i) {
		goto g
	}
	goto b
	goto b
}
func Fn9470(m *base.Module) int32 {
	a := m.M
	var b, j, k, l, n, o, d, g, h, c, e, p, q, f, i, r int32
	var s, t int32
	b = *(*int32)(unsafe.Add(a, _consts[81]))
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = o + 192
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(g) {
		goto d
	}
	h = d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if c != 0 {
		goto f
	}
	r = Fn9447(m, b, 13)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+208))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, 192)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
a:
	return 0
d:
	h = g
	goto e
g:
	Fn9435(m, 8903246)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	return c
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = *(*int32)(unsafe.Add(a, uint32(c)+188))
	f = p ^ (q ^ (c + 188))
	i = 8
	if e != int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(i)%32))^base.I32_rotr(f, i) {
		goto g
	}
	goto b
	goto b
}
func Fn9473(m *base.Module) int32 {
	a := m.M
	var b, j, k, l, n, o, d, g, h, c, e, p, q, f, i, r int32
	var s, t int32
	b = *(*int32)(unsafe.Add(a, _consts[81]))
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = o + 320
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(g) {
		goto d
	}
	h = d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if c != 0 {
		goto f
	}
	r = Fn9447(m, b, 16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+208))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, 320)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
a:
	return 0
d:
	h = g
	goto e
g:
	Fn9435(m, 8903246)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	return c
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = *(*int32)(unsafe.Add(a, uint32(c)+316))
	f = p ^ (q ^ (c + 316))
	i = 8
	if e != int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(i)%32))^base.I32_rotr(f, i) {
		goto g
	}
	goto b
	goto b
}
func Fn9474(m *base.Module) int32 {
	a := m.M
	var b, j, k, l, n, o, d, g, h, c, e, p, q, f, i, r int32
	var s, t int32
	b = *(*int32)(unsafe.Add(a, _consts[81]))
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = o + 384
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(g) {
		goto d
	}
	h = d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c != 0 {
		goto f
	}
	r = Fn9447(m, b, 17)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+208))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, 384)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
a:
	return 0
d:
	h = g
	goto e
g:
	Fn9435(m, 8903246)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	return c
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = *(*int32)(unsafe.Add(a, uint32(c)+380))
	f = p ^ (q ^ (c + 380))
	i = 8
	if e != int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(i)%32))^base.I32_rotr(f, i) {
		goto g
	}
	goto b
	goto b
}
func Fn9475(m *base.Module) int32 {
	a := m.M
	var b, j, k, l, n, o, d, g, h, c, e, p, q, f, i, r int32
	var s, t int32
	b = *(*int32)(unsafe.Add(a, _consts[81]))
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = o + 1024
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(g) {
		goto d
	}
	h = d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c != 0 {
		goto f
	}
	r = Fn9447(m, b, 23)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+208))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, 1024)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
a:
	return 0
d:
	h = g
	goto e
g:
	Fn9435(m, 8903246)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	return c
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = *(*int32)(unsafe.Add(a, uint32(c)+1020))
	f = p ^ (q ^ (c + 1020))
	i = 8
	if e != int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(i)%32))^base.I32_rotr(f, i) {
		goto g
	}
	goto b
	goto b
}
func Fn9476(m *base.Module) int32 {
	a := m.M
	var b, j, k, l, n, o, d, g, h, c, e, p, q, f, i, r int32
	var s, t int32
	b = *(*int32)(unsafe.Add(a, _consts[81]))
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = o + 1280
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(g) {
		goto d
	}
	h = d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c != 0 {
		goto f
	}
	r = Fn9447(m, b, 24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+208))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, 1280)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
a:
	return 0
d:
	h = g
	goto e
g:
	Fn9435(m, 8903246)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	return c
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = *(*int32)(unsafe.Add(a, uint32(c)+1276))
	f = p ^ (q ^ (c + 1276))
	i = 8
	if e != int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(i)%32))^base.I32_rotr(f, i) {
		goto g
	}
	goto b
	goto b
}
func Fn9498(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, j, b, g, h, k, l, n, c, d, o, p, e int32
	var i int64
	f = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[81]))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+164)))
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+164)) = uint8(k)
	i = base.I64_extend_i32_u(l1) * base.I64_extend_i32_u(l0)
	if int64(uint64(i)>>32) != 0 {
		goto b
	}
	c = base.I32_wrap_i64(i)
	d = Fn9485(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*uint8)(unsafe.Add(a, uint32(p)+164)) = uint8(h)
	if d == 0 {
		e = f
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	e = d
a:
	m.G0 = b + 16
	return e
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	Fn9433(m, 1, 9228203, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, _consts[81]))
		*(*uint8)(unsafe.Add(a, uint32(n)+164)) = uint8(h)
		e = f
		goto a
	}
c:
	return 0
d:
	base.MemoryFill(m, d, int32(0), c)
	goto e
}
func Fn9566(m *base.Module, l0 int32, l1 int32) int32 {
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
	s = Fn10028(m, l0, r)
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
	Fn11796(m, b)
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
	k = Fn10028(m, b, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	n = Fn10065(m, l1, b, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	Fn11796(m, l0)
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
func Fn9654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, g, c, d, h, i, e, j, k, l, n, o, p, f, q int32
	_ = h
	b = Fn9485(m, l3&-8+24)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	c = b + 16
	if l3 != 0 {
		goto c
	}
d:
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+c))) = uint8(d)
	h = 25636348
	i = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = l0
	if l4 != 0 {
		goto e
	}
	e = d
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = *(*int32)(unsafe.Add(a, uint32(j)+20))
	l = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b, e, 0, l5)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[122])) = i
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
	Fn9438(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	return l
a:
	return 0
c:
	base.MemoryCopy(m, c, l2, l3)
	goto d
e:
	e = 3
	goto f
}
func Fn9662(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, d, g, e, h, i, f, b, k, c, l int32
	var n int64
	j = *(*int32)(unsafe.Add(a, _consts[108]))
	d = *(*int32)(unsafe.Add(a, _consts[123]))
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
	b = Fn9485(m, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[123])) = b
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
func Fn9710(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn9548(m, c, b+12, i)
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
	Fn9525(m, j, l, n, n, k)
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
	Fn9524(m, h, g)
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
func Fn9768(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn9530(m, 1, 34, l1)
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
	J = Fn27942(m, c+16, l2+16, q)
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
	k = Fn10037(m, z)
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
	E = Fn11765(m, l2)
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
func Fn9839(m *base.Module, l0 int32) int32 {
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
	var g, b, h, i, j, c, d, e, k, l, n, f, o, p, q, r int32
	_ = j
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	h = Fn11844(m, 0, l0, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = 25636704
	c = *(*int32)(unsafe.Add(a, _consts[60]))
	d = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = d
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e == d {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l&-1008 != 0 {
		goto b
	}
	Fn11207(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, _consts[101]))
	if f != 0 {
		goto d
	}
e:
	p = Fn11646(m, b+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Fn11865(m, 1, 9032593, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	Fn11591(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
d:
	o = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	goto e
}
func Fn10054(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, d, n, e, o, p, f, q, c, g, h, i, r, j, s int32
	var k, t int32
	l = m.G0
	b = l - 32
	m.G0 = b
	d = Fn10020(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	if l0 == e {
		c = e
		goto b
	}
	if l1 == 0 {
		c = e
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(o) < uint32(l1) {
		c = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = 20
	q = *(*int32)(unsafe.Add(a, uint32(p+l1*f-f)))
	c = q + 16
b:
	if c != 0 {
		goto d
	}
	g = 9355702
e:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if c != 0 {
		goto f
	}
	h = 9355702
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if c != 0 {
		goto h
	}
	i = 9355702
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	Fn11869(m, 0, 8870478, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j&64 != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	k = s - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto c
	}
	if j&128 != 0 {
		goto j
	}
	Fn9438(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	return
a:
	return
d:
	g = 9258561
	goto e
f:
	h = c
	goto g
h:
	i = 9272308
	goto i
j:
	Fn27978(m, d)
	a = m.M
	goto c
}
func Fn10069(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn10044(m, c, 388)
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
	y = *(*int32)(unsafe.Add(a, _consts[124]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(int32(uint32(k-1)>>2)) < uint32(y) {
		goto m
	}
n:
	n = Fn10036(m, c, 0, 128)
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
func Fn10403(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, b, n, o, e, p, q, c, r, f, s, g, t, u int32
	var v, d, w, h, x, i, y, z, A int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if n == 12 {
		goto d
	}
	e = b
e:
	Fn10389(m, l0+j, l0+k, e, l1, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	g = s - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11795(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	i = x - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11795(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	return A + 56
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	e = o
	goto e
a:
	return 0
}
func Fn10411(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = Fn10410(m, l0, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		return 0
	}
	return t
}
func Fn10492(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, k, l, n, c, o, p, d, q, e, r, f, s, t int32
	var u, v, g, w, h int32
	var x int64
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = Fn10116(m, l0+4, k, b+12, l+n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + v
	x = *(*int64)(unsafe.Add(a, uint32(g)))
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	h = l1 + 28
d:
	m.G0 = b + 16
	return h
a:
	return 0
c:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if q == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	f = r - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11795(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = u
	goto d
}
func Fn10744(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10004(m, b)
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
	Fn11795(m, y)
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
	Fn11869(m, e, 8508714, e)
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
func Fn10924(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, i, j, k, b, l, e, n, f, o, p, q, r, c, s, g int32
	var t, h, u, v, w, x, y int32
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn11869(m, d, 8586855, d)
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
	Fn11795(m, o)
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
	Fn11795(m, u)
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
func Fn10947(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[101])) = p
	Fn11220(m, c, 1)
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
	Fn9481(m, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto a
	}
c:
	return 0
}
func Fn11252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, d, e, g, c int32
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 23159960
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
	Fn9433(m, e, 9228268, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = e
		goto a
	}
	return
}
func Fn11256(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, b, g, e, h, d int32
	f = m.G0
	c = f - 16
	m.G0 = c
	b = Fn9462(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1104
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23159960
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -8589934584
	*(*int64)(unsafe.Add(a, uint32(b))) = 30064771073
	if uint32(l0) < 9 {
		d = 8
		goto b
	}
	if 33554433 <= uint32(l0) {
		goto c
	}
	d = int32(2) << (uint(base.I32_clz(l0-1)^31) % 32)
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	m.G0 = c + 16
	return b
a:
	return 0
c:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	e = 0
	Fn9433(m, e, 9228268, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = e
	goto b
}
func Fn11280(m *base.Module, l0 int32) {
	a := m.M
	var A, c, d, q, B, C, D, E, r, s, t, b, e, u, v, F int32
	var f, g, w, G, H, I, h, J, i, j, K, x, k, L, N, l int32
	var O, y, n, o, P, z, p int32
	A = *(*int32)(unsafe.Add(a, _consts[125]))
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
	N = *(*int32)(unsafe.Add(a, _consts[126]))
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
	r = *(*int32)(unsafe.Add(a, _consts[125]))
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
	F = *(*int32)(unsafe.Add(a, _consts[125]))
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
	I = *(*int32)(unsafe.Add(a, _consts[126]))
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
	Fn11276(m, b)
	a = m.M
	goto n
o:
	h = 0
	if b == h {
		k = h
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[125]))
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
	*(*int32)(unsafe.Add(a, _consts[126])) = k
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
	O = *(*int32)(unsafe.Add(a, _consts[125]))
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
	*(*int32)(unsafe.Add(a, _consts[126])) = p
	goto h
t:
	p = n
	goto d
}
func Fn11442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, b, j, k, c, l, e, d, f, n, o, p, q, r, g, h int32
	_ = o
	i = m.G0
	b = i - 16
	m.G0 = b
	j = Fn9569(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	c = Fn9485(m, l3&-8+24)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = c + 16
	if l3 != 0 {
		goto c
	}
d:
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+e))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(f)+16))
	o = Fn11432(m, f, n, d, 8773973, 11, d, 1, b, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[60]))
	if r != 0 {
		goto e
	}
	g = 0
f:
	h = g
g:
	m.G0 = b + 16
	return h
a:
	return 0
b:
	h = -1
	goto g
c:
	base.MemoryCopy(m, e, l2, l3)
	goto d
e:
	g = -1
	goto f
}
func Fn11446(m *base.Module, l0 int32, l1 int32) {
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
	r = *(*int32)(unsafe.Add(a, _consts[60]))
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
	Fn9523(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto a
	}
b:
	return
f:
	e = 0
	Fn11869(m, e, 8893921, e)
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
func Fn11730(m *base.Module, l0 int32) {
	a := m.M
	var ao, N, ap, O, aq, P, ar, as, Q, at, b, t, c, j, au, R int32
	var av, u, v, aw, S, ax, w, x, ay, T, e, U, az, aA, y, z int32
	var aB, V, A, B, aC, W, k, h, i, aD, X, aE, C, D, aF, Y int32
	var Z, aG, E, F, aH, aa, l, aI, G, aJ, aK, ab, n, ac, aL, aM int32
	var o, aN, d, ad, f, p, ae, af, H, aO, ag, aP, ah, aQ, aR, ai int32
	var aS, s, aj, aT, ak, aU, q, g, aV, aW, I, J, aX, al, aY, K int32
	var L, aZ, am, r, a0, an, a1, a2 int32
	var a3 int64
	_ = aI
	Fn11796(m, l0+128)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto f
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = N
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	if ap == N {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aq - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Fn11795(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto f
	}
g:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = Q
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	if at == Q {
		goto m
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if aM != 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = *(*int32)(unsafe.Add(a, uint32(aN)+24))
	ad = *(*int32)(unsafe.Add(a, _consts[125]))
	f = ad + o*12
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if d != p {
		goto n
	}
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = a0
p:
	a1 = *(*int32)(unsafe.Add(a, _consts[125]))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(a1+a2*12)+4)) = an + 1
h:
	return
f:
	return
m:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	t = b + 32
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = *(*int32)(unsafe.Add(a, uint32(t)))
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = au & 4
	if R != 0 {
		goto q
	}
	if uint32(c) <= uint32(j) {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	w = j
	x = ax + j*24 + 8
r:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ay != 0 {
		e = w
		goto i
	}
	T = w + 1
	if c != T {
		w = T
		x = x + 24
		goto r
	}
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = aD & 4
	if X == 0 {
		goto s
	}
	Z = 3
	if uint32(h) <= uint32(i) {
		n = Z
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = i
	F = aG + i<<4 + 8
t:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aH != 0 {
		l = E
		goto e
	}
	aa = E + 1
	if h != aa {
		E = aa
		F = F + 16
		goto t
	}
	n = Z
c:
	ac = n
u:
	if ac != 3 {
		goto h
	}
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+73)) = uint8(aL)
	return
i:
	if uint32(c) <= uint32(e) {
		goto a
	}
	U = c - 1
	if R != 0 {
		goto v
	}
	if e == U {
		k = c
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A = aA + e*24 + 32
	B = e + 1
w:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aC == 0 {
		goto x
	}
	k = B
b:
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	goto a
q:
	if uint32(c) <= uint32(j) {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = j
	v = av + j<<4 + 8
y:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aw != 0 {
		e = u
		goto i
	}
	S = u + 1
	if c != S {
		u = S
		v = v + 16
		goto y
	}
	goto a
z:
	y = az + e<<4 + 24
	z = e + 1
A:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aB == 0 {
		goto B
	}
	k = z
	goto b
v:
	if e == U {
		k = c
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto z
B:
	V = z + 1
	if V != c {
		y = y + 16
		z = V
		goto A
	}
	k = c
	goto b
x:
	W = B + 1
	if W != c {
		A = A + 24
		B = W
		goto w
	}
	k = c
	goto b
e:
	aI = base.B2i32(uint32(h) <= uint32(l))
	if uint32(h) <= uint32(l) {
		goto C
	}
	G = 2
D:
	if X != 0 {
		n = G
		goto c
	}
	if uint32(h) <= uint32(l) {
		n = G
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+l*24)+20))
	if aK != 0 {
		goto E
	}
	ab = 2
F:
	n = ab
	goto c
s:
	if uint32(h) <= uint32(i) {
		l = i
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = i
	D = aE + i*24 + 8
G:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aF != 0 {
		l = C
		goto e
	}
	Y = C + 1
	if h != Y {
		C = Y
		D = D + 24
		goto G
	}
	ac = 3
	goto u
C:
	G = 3
	goto D
E:
	ab = 1
	goto F
n:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if o != ae {
		goto H
	}
	s = p
I:
	if 4294967293 < uint32(s-1) {
		goto j
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(s)+10)))
	if aj == 255 {
		goto j
	}
	aT = aj - 1
	*(*uint8)(unsafe.Add(a, uint32(s)+10)) = uint8(aT)
j:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if ak != 255 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aV&4 != 0 {
		goto L
	}
	if uint32(q) <= uint32(g) {
		r = g
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = g
	L = aY + g*24 + 8
M:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aZ != 0 {
		r = K
		goto d
	}
	am = K + 1
	if q != am {
		K = am
		L = L + 24
		goto M
	}
k:
	r = q
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	goto o
H:
	af = ae
N:
	H = ad + af*12
	aO = *(*int32)(unsafe.Add(a, uint32(H)))
	if d == aO {
		goto O
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if ai != o {
		af = ai
		goto N
	}
	Fn11276(m, o)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	s = aS
	goto I
O:
	if 4294967293 < uint32(p-1) {
		goto l
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(p)+10)))
	if ag == 255 {
		goto l
	}
	aP = ag - 1
	*(*uint8)(unsafe.Add(a, uint32(p)+10)) = uint8(aP)
l:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if ah != 255 {
		goto P
	}
Q:
	a3 = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(f))) = a3
	Fn11276(m, o)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = aR
	goto p
P:
	aQ = ah + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(aQ)
	goto Q
J:
	aU = ak + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(aU)
	goto K
L:
	if uint32(q) <= uint32(g) {
		r = g
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	I = g
	J = aW + g<<4 + 8
R:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aX != 0 {
		r = I
		goto d
	}
	al = I + 1
	if q != al {
		I = al
		J = J + 16
		goto R
	}
	goto k
	goto k
}
func Fn11741(m *base.Module, l0 int32, l1 int32) {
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
	Fn11865(m, 1, 8424226, 0)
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
	k = Fn9485(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 255
	g = Fn9472(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		return
	}
a:
	return
e:
	i = Fn9477(m, e)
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
	n = Fn9487(m, c, f&-4096+4096, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	return
}
func Fn11822(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, y, g, i, j, z, k, l, A, n, B, c, C int32
	var d, o, D, E, F, p, G, q, H, r, s, e, I, J, t, h int32
	var f, K, u int32
	v = m.G0
	b = v - 16
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	x = Fn9560(m, w, 8389964, b)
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
	Fn11871(m, 8491377, 0)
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
func Fn11877(m *base.Module) int32 {
	a := m.M
	var e, f, b, n, g, c, o, h, p, d, i, j, k, l, q int32
	e = *(*int32)(unsafe.Add(a, _consts[127]))
	f = *(*int32)(unsafe.Add(a, _consts[128]))
	b = *(*int32)(unsafe.Add(a, _consts[124]))
	n = *(*int32)(unsafe.Add(a, _consts[129]))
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
	*(*int32)(unsafe.Add(a, _consts[124])) = d + 1
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	return l - q
a:
	g = b&-4096 + 4096
	*(*int32)(unsafe.Add(a, _consts[129])) = g
	c = Fn9492(m, f, (g+e)<<2)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, _consts[128])) = c
		h = *(*int32)(unsafe.Add(a, _consts[127]))
		*(*int32)(unsafe.Add(a, _consts[0])) = c + h<<2 - 1
		p = *(*int32)(unsafe.Add(a, _consts[124]))
		d = p
		i = c
		j = h
		goto b
	}
	return 0
}
func Fn11972(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, s, F, G, H, e, t, b, I, J, K, f, g, h, u int32
	var v, w, i, x, j, L, y, k, d, z, l, N, n, A, o, p int32
	var O, B, P, C, c, D, E int32
	q = *(*int32)(unsafe.Add(a, _consts[130]))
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
	Fn27733(m)
	a = m.M
	z = Fn27947(m, l0, 61)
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
	n = *(*int32)(unsafe.Add(a, _consts[131]))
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
	O = Fn27958(m, l0, o, l)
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
func Fn12013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, d, l, g, h, i, n, f, b, o, p, q, j, e, r, s int32
	var c int32
	k = m.G0
	d = k - 16
	m.G0 = d
	if l0 < 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, _consts[132]))
	if l <= l0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, _consts[133]))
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
	*(*int32)(unsafe.Add(a, _consts[19])) = 8
	f = -1
c:
	b = f
b:
	if b < 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, _consts[134]))
	if b < o {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, _consts[19])) = 57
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
	p = *(*int32)(unsafe.Add(a, _consts[135]))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+b*12))))
	if q != 0 {
		goto j
	}
	goto i
k:
	*(*int32)(unsafe.Add(a, _consts[19])) = j
	c = -1
	goto a
}
func Fn12032(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, l, f, g, h, n, c, i, j, k, o, d int32
	_ = l
	b = 0
	e = *(*int32)(unsafe.Add(a, _consts[132]))
	l = base.B2i32(l0 < b)
	if l0 < b {
		goto c
	}
	if e <= l0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[133]))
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
	*(*int32)(unsafe.Add(a, _consts[19])) = 8
	return 0
a:
	return d
b:
	if e <= c {
		d = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[133]))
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
func Fn12156(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var t, d, e, u, c, v, n, g, h, i, w, x, o, y, p, j int32
	var q, r, s, a, f, z, A, B, k, C, D, l int32
	t = m.G0
	d = t - 16
	m.G0 = d
	if l0 == 0 {
		goto g
	}
	e = Fn12346(m, l2, l0, l1)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if e != 0 {
		goto h
	}
	c = l0
i:
	if l2 == 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+361)))
	if v&8 == 0 {
		goto c
	}
	n = 9214043
	if c == n {
		goto d
	}
	if c == 0 {
		goto j
	}
	g = c
	h = n
	i = 6
k:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w)+uint32(_consts[136]))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(o)+uint32(_consts[136]))))
	p = x - y
	if p != 0 {
		q = p
		goto l
	}
	if i == 0 {
		goto d
	}
	j = 1
	if o != 0 {
		g = g + j
		h = h + j
		i = i - j
		goto k
	}
d:
	q = 0
l:
	r = q
m:
	if r != 0 {
		goto c
	}
	switch int32(1542) {
	case 0:
		goto n
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		s = 8782231
		goto r
	case 6:
		goto s
	case 7:
		goto t
	case 8:
		goto u
	case 17:
		goto v
	case 18:
		goto w
	case 19:
		goto x
	case 20:
		goto y
	case 22:
		goto z
	case 23:
		goto A
	case 24:
		goto B
	case 31:
		goto C
	case 32:
		goto D
	case 33:
		goto E
	case 35, 36:
		goto F
	case 37:
		goto G
	case 38:
		goto H
	case 42:
		goto I
	case 43:
		goto J
	case 45:
		goto K
	case 47:
		goto L
	case 48:
		goto M
	case 49:
		goto N
	case 50:
		goto O
	case 51:
		goto P
	case 53:
		goto Q
	case 54:
		goto R
	case 55:
		goto S
	case 56:
		goto T
	case 58:
		goto U
	case 59:
		goto V
	case 60:
		goto W
	case 61:
		goto X
	case 63:
		goto Y
	case 66:
		goto Z
	case 68:
		goto aa
	case 69:
		goto ab
	case 70:
		goto ac
	case 72:
		goto ad
	case 73:
		goto ae
	case 74:
		goto af
	case 77:
		goto ag
	case 78:
		goto ah
	case 79:
		goto ai
	case 80:
		goto aj
	case 81:
		goto ak
	case 82:
		goto al
	case 83:
		goto am
	case 84:
		goto an
	case 85:
		goto ao
	case 87:
		goto ap
	case 88:
		goto aq
	case 91:
		goto ar
	case 94:
		goto as
	case 95:
		goto at
	case 109:
		goto au
	case 113:
		goto av
	case 114:
		goto e
	case 115:
		goto aw
	case 116:
		goto ax
	case 117:
		goto ay
	default:
	}
	switch int32(43) {
	case 0:
		goto az
	case 1:
		goto aA
	case 2:
		goto aB
	case 3:
		goto aC
	case 4:
		goto aD
	case 5:
		goto aE
	case 6:
		goto aF
	case 7:
		goto aG
	case 8:
		goto aH
	case 9:
		goto aI
	case 10:
		goto aJ
	case 11:
		goto aK
	case 12:
		goto aL
	case 13:
		goto aM
	case 14:
		goto aN
	case 15:
		goto e
	case 16:
		goto aO
	case 17:
		goto aP
	case 18:
		goto aQ
	case 19:
		goto aR
	case 20:
		goto aS
	case 21:
		goto aT
	case 22:
		goto aU
	case 23:
		goto aV
	case 24:
		goto aW
	case 25:
		goto aX
	case 26:
		goto aY
	case 27:
		goto aZ
	case 28:
		goto a0
	case 29:
		goto a1
	case 30:
		goto a2
	case 31:
		goto a3
	case 32:
		goto a4
	case 33:
		goto a5
	case 34:
		goto a6
	case 35:
		goto a7
	case 36:
		goto a8
	case 37:
		goto a9
	case 38:
		goto ba
	case 39:
		goto bb
	case 40:
		goto bc
	case 41:
		goto bd
	case 42:
		goto be
	case 43:
		goto bf
	case 44:
		goto bg
	case 45:
		goto bh
	case 46:
		goto bi
	case 47:
		goto bj
	case 48:
		goto bk
	case 49:
		goto bl
	case 50:
		goto bm
	case 51:
		goto bn
	case 52:
		goto bo
	case 53:
		goto bp
	case 54:
		goto bq
	case 55:
		goto br
	case 56:
		goto bs
	case 57:
		goto bt
	default:
	}
o:
	s = 8847984
r:
	a = s
a:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = a
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	f = 0
	Fn12326(m, l2, 8, 1543, 2, c, f, f, f, 9313022, d)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	k = f
bu:
	if e == 0 {
		l = k
		goto f
	}
	C = *(*int32)(unsafe.Add(b, _consts[137]))
	m.T0[C].(func(*base.Module, int32))(m, e)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	l = k
f:
	m.G0 = d + 16
	return l
g:
	l = 0
	goto f
b:
	return 0
h:
	c = e
	goto i
c:
	A = Fn12350(m, l2, c)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	k = A
	goto bu
j:
	r = -1
	goto m
bt:
	a = 8704451
	goto a
bs:
	a = 8403380
	goto a
br:
	a = 8796871
	goto a
bq:
	a = 8796945
	goto a
bp:
	a = 8719826
	goto a
bo:
	a = 8913087
	goto a
bn:
	a = 8907313
	goto a
bm:
	a = 8484498
	goto a
bl:
	a = 8590991
	goto a
bk:
	a = 8710124
	goto a
bj:
	a = 8436728
	goto a
bi:
	a = 8591069
	goto a
bh:
	a = 8590796
	goto a
bg:
	a = 8589328
	goto a
bf:
	a = 8392755
	goto a
be:
	a = 8721439
	goto a
bd:
	a = 8437914
	goto a
bc:
	a = 8511675
	goto a
bb:
	a = 8722333
	goto a
ba:
	a = 8698073
	goto a
a9:
	a = 8843456
	goto a
a8:
	a = 8816206
	goto a
a7:
	a = 8897885
	goto a
a6:
	a = 8510638
	goto a
a5:
	a = 8659806
	goto a
a4:
	a = 8902004
	goto a
a3:
	a = 8391051
	goto a
a2:
	a = 8396211
	goto a
a1:
	a = 8903988
	goto a
a0:
	a = 8872648
	goto a
aZ:
	a = 8874390
	goto a
aY:
	a = 8838796
	goto a
aX:
	a = 8588863
	goto a
aW:
	a = 8395825
	goto a
aV:
	a = 8872672
	goto a
aU:
	a = 8698000
	goto a
aT:
	a = 8750773
	goto a
aS:
	a = 8736022
	goto a
aR:
	a = 8533634
	goto a
aQ:
	a = 8547728
	goto a
aP:
	a = 8396337
	goto a
aO:
	a = 8588482
	goto a
aN:
	a = 8711800
	goto a
aM:
	a = 8510551
	goto a
aL:
	a = 8843851
	goto a
aK:
	a = 8510759
	goto a
aJ:
	a = 8501018
	goto a
aI:
	a = 8590169
	goto a
aH:
	a = 8934476
	goto a
aG:
	a = 8543642
	goto a
aF:
	a = 8927668
	goto a
aE:
	a = 8394596
	goto a
aD:
	a = 8848283
	goto a
aC:
	a = 8582861
	goto a
aB:
	a = 8838233
	goto a
aA:
	a = 8929579
	goto a
az:
	a = 8592251
	goto a
u:
	a = 8601802
	goto a
C:
	a = 8762507
	goto a
ax:
	a = 8392786
	goto a
aw:
	a = 8551947
	goto a
e:
	a = 8464191
	goto a
av:
	a = 8934763
	goto a
aj:
	a = 8762168
	goto a
au:
	a = 8750872
	goto a
at:
	a = 8669475
	goto a
ao:
	a = 8720911
	goto a
an:
	a = 8935852
	goto a
q:
	a = 8464673
	goto a
p:
	a = 8391071
	goto a
ag:
	a = 9265304
	goto a
ah:
	a = 8826196
	goto a
D:
	a = 9286225
	goto a
E:
	a = 9271275
	goto a
af:
	a = 9268582
	goto a
ae:
	a = 8880471
	goto a
W:
	a = 8907543
	goto a
z:
	a = 9268599
	goto a
ak:
	a = 8817123
	goto a
T:
	a = 8907029
	goto a
S:
	a = 8917191
	goto a
U:
	a = 8915280
	goto a
as:
	a = 8906663
	goto a
V:
	a = 8481132
	goto a
ay:
	a = 8481272
	goto a
al:
	a = 8906954
	goto a
ad:
	a = 9268569
	goto a
y:
	a = 8481211
	goto a
R:
	a = 8907108
	goto a
Q:
	a = 8907146
	goto a
aa:
	a = 8906991
	goto a
P:
	a = 8907068
	goto a
O:
	a = 8660290
	goto a
Z:
	a = 8660250
	goto a
N:
	a = 8660208
	goto a
ar:
	a = 8895295
	goto a
am:
	a = 8917005
	goto a
M:
	a = 8660751
	goto a
L:
	a = 8806536
	goto a
Y:
	a = 8826742
	goto a
K:
	a = 8825374
	goto a
ai:
	a = 9235406
	goto a
ac:
	a = 8753033
	goto a
ab:
	a = 8753184
	goto a
X:
	a = 8460261
	goto a
J:
	a = 8907211
	goto a
I:
	a = 8907181
	goto a
G:
	a = 8538880
	goto a
H:
	a = 8907287
	goto a
ap:
	a = 8481169
	goto a
F:
	a = 8907258
	goto a
aq:
	a = 8626288
	goto a
B:
	a = 9268624
	goto a
A:
	a = 8825789
	goto a
x:
	a = 8745530
	goto a
w:
	a = 8745492
	goto a
v:
	a = 8464618
	goto a
n:
	a = 8590594
	goto a
t:
	a = 8783238
	goto a
s:
	a = 8782266
	goto a
}
func Fn12437(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, d, h, i, j, k, l, e, n int32
	var c int64
	f = *(*int32)(unsafe.Add(a, _consts[138]))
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
	Fn12410(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23247727
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8
	if l1 != 0 {
		goto g
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[139]))
	if i == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[140]))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[140]))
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
	d = Fn12622(m, l1)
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
func Fn12578(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, i, c, b, j, k, l, e, n, g, h, o, p, q, r, f int32
	_ = j
	d = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	if l0 == d {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if l&2 != 0 {
		goto d
	}
	g = d
	h = d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	Fn12233(m, o, 8828, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if q&2 != 0 {
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = r
a:
	m.G0 = c + 16
	return f
b:
	f = 0
	goto a
c:
	b = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	j = Fn12533(m, l0, b, 521, 2, b, b, b, b, 9327283, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		f = b
		goto a
	}
f:
	return 0
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 0
	g = e
	h = n
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = h
	goto h
}
func Fn12583(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aH, k, aI, b, l, K, i, e, L, N, O, P, Q, R, n, S int32
	var T, o, U, V, p, W, X, Y, Z, q, r, s, t, aa, ab, u int32
	var ac, ad, ae, c, af, v, ag, aJ, aK, aL, aM, aN, aO, ah, w, x int32
	var ai, aP, f, aj, j, g, ak, al, am, an, ao, ap, y, aq, ar, z int32
	var as, at, A, au, av, aw, ax, B, C, D, E, ay, az, F, aA, aB int32
	var aC, d, aD, G, aE, aQ, aR, aS, aT, aU, aV, aF, H, I, aG, aW int32
	var h, J, aX, aY int32
	_ = aX
	aH = m.G0
	k = aH - 16
	m.G0 = k
	if l0 == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aI != 3 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)+44))
	if K == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(K)+36))
	if i != 0 {
		goto l
	}
m:
	aj = *(*int32)(unsafe.Add(a, uint32(l)+48))
	if aj == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(aj)+36))
	if j == 0 {
		goto i
	}
	g = 0
	if j == g {
		h = g
		goto a
	}
	if b == 0 {
		h = g
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ak == 0 {
		h = g
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)+16))
	am = base.I32_rotl(al, int32(15))
	an = al ^ 15104
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ao != 0 {
		goto n
	}
	A = an
	au = am
o:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	aw = A * 81
	ax = 7
	B = 5
	C = base.I32_rotl(aw+base.I32_rotl(au+A*9, ax)*B, ax) * B
	D = C ^ aw + base.I32_rotl(C, int32(14))
	E = D ^ C + base.I32_rotl(D, int32(26))
	ay = E ^ D + base.I32_rotl(E, B)
	az = ay ^ E + base.I32_rotl(ay, int32(24))
	F = ak - 1
	aA = az & F
	aB = av + aA*20
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC == 0 {
		h = g
		goto a
	}
	d = aB
	aD = aC
	G = 0
p:
	if aD != az|-2147483648 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aQ == 0 {
		goto e
	}
	if b != aE {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aR != 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aS == 0 {
		goto j
	}
e:
	aT = Fn27948(m, aE, b)
	a = m.M
	if aT != 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aU != 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aV == 0 {
		goto j
	}
d:
	aF = G + (aA + 1)
	if aF&F != 0 {
		goto q
	}
	H = av
r:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 0 {
		h = g
		goto a
	}
	aG = G + 1
	if uint32(aG) <= uint32((aF-I)&F) {
		d = H
		aD = I
		G = aG
		goto p
	}
	h = g
a:
	if h != 0 {
		goto c
	}
i:
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	J = 0
	aX = Fn12533(m, l1, l, 537, 2, b, J, J, J, 9323527, k)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto s
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 0
c:
	m.G0 = k + 16
	return
l:
	e = 0
	if i == e {
		f = e
		goto b
	}
	if b == 0 {
		f = e
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if L == 0 {
		f = e
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+16))
	O = base.I32_rotl(N, int32(15))
	P = N ^ 15104
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Q != 0 {
		goto t
	}
	p = P
	W = O
u:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = p * 81
	Z = 7
	q = 5
	r = base.I32_rotl(Y+base.I32_rotl(W+p*9, Z)*q, Z) * q
	s = r ^ Y + base.I32_rotl(r, int32(14))
	t = s ^ r + base.I32_rotl(s, int32(26))
	aa = t ^ s + base.I32_rotl(t, q)
	ab = aa ^ t + base.I32_rotl(aa, int32(24))
	u = L - 1
	ac = ab & u
	ad = X + ac*20
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae == 0 {
		f = e
		goto b
	}
	c = ad
	af = ae
	v = 0
v:
	if af != ab|-2147483648 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aJ == 0 {
		goto g
	}
	if b != ag {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aK != 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aL == 0 {
		goto k
	}
g:
	aM = Fn27948(m, ag, b)
	a = m.M
	if aM != 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aN != 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aO == 0 {
		goto k
	}
f:
	ah = v + (ac + 1)
	if ah&u != 0 {
		goto w
	}
	w = X
x:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == 0 {
		f = e
		goto b
	}
	ai = v + 1
	if uint32(ai) <= uint32((ah-x)&u) {
		c = w
		af = x
		v = ai
		goto v
	}
	f = e
b:
	if f != 0 {
		goto c
	}
	goto m
t:
	R = Q
	n = b + 1
	S = P
	T = O
y:
	o = (S + R&255) * 9
	U = base.I32_rotl(o+T, int32(7)) * 5
	V = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if V != 0 {
		R = V
		n = n + 1
		S = o
		T = U
		goto y
	}
	p = o
	W = U
	goto u
z:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = aP
	goto b
k:
	goto z
w:
	w = c + 20
	goto x
n:
	ap = ao
	y = b + 1
	aq = an
	ar = am
A:
	z = (aq + ap&255) * 9
	as = base.I32_rotl(z+ar, int32(7)) * 5
	at = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if at != 0 {
		ap = at
		y = y + 1
		aq = z
		ar = as
		goto A
	}
	A = z
	au = as
	goto o
B:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = aW
	goto a
j:
	goto B
q:
	H = d + 20
	goto r
s:
	return
}
func Fn12631(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, d, f, g, h, l, a, i, c, j, n, k int32
	e = 0
	if l0 == e {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	d = Fn27955(m, l1)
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
func Fn12725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, k, h, c, l, n, d, o, p, i, e, f, j int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if g < b {
		goto b
	}
	if b <= 0 {
		goto c
	}
	if 178956970 < uint32(b) {
		goto a
	}
	h = 1
	c = int32(uint32(b+h)>>(uint(h)%32)) + b
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	n = *(*int32)(unsafe.Add(a, _consts[141]))
	d = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l, c*12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d
	p = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = d
	e = p
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = e + 1
	f = i + e*12
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(f))) = l2
	return 0
a:
	j = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	return j
b:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	i = k
	e = g
	goto f
c:
	c = 10
	goto d
e:
	return 0
}
func Fn12754(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn12453(m, g, l1, d+12)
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
	k = Fn12622(m, j)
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
	Fn12202(m, f, f, f, 1, f)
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
	Fn12202(m, e, e, e, 1, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
f:
	Fn12324(m, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
e:
	Fn12324(m, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	u = 8757634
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
	z = 8686551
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
	b = Fn12839(m, 0, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	c = Fn12839(m, 0, l5)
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
	T = *(*int32)(unsafe.Add(a, _consts[137]))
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
	V = *(*int32)(unsafe.Add(a, _consts[137]))
	m.T0[V].(func(*base.Module, int32))(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto i
	goto i
}
func Fn12872(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, e, b, j, k, s, l, f, t, n, d, u, v, w, x int32
	var o, y, g, h, p, z, A, B, C, q, r int32
	i = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e == i {
		goto c
	}
	if e != 0 {
		goto g
	}
h:
	d = 0
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	if d == 0 {
		goto c
	}
	if l1 == 0 {
		r = -1
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn12864(m, l0, 26, v, w, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	return -1
d:
	return r
c:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < o {
		goto i
	}
j:
	r = 0
	goto d
g:
	b = e
k:
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 20 < uint32(j) {
		d = b
		goto b
	}
	k = int32(1) << (uint(j) % 32)
	if k&1573248 != 0 {
		goto a
	}
	if k&24 == 0 {
		d = b
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if s&4 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if l == 0 {
		goto a
	}
	f = l
l:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch t {
	case 0:
		goto a
	default:
		d = b
		goto b
	case 9, 10, 13, 32:
		goto m
	}
n:
	goto h
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if n != 0 {
		b = n
		goto k
	}
	goto n
m:
	f = f + 1
	goto l
e:
	return 0
i:
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = y
	h = i
o:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p != 0 {
		goto p
	}
	q = h + 1
	if o != q {
		g = g + 4
		h = q
		goto o
	}
	goto j
p:
	if l1 != 0 {
		goto q
	}
f:
	return h ^ -1
q:
	z = *(*int32)(unsafe.Add(a, uint32(p)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	Fn12864(m, l0, 27, z, B, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	goto f
	goto f
}
func Fn12920(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, i, j, d, k, e, l, n, o, f, p, q, r int32
	if l0 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[138]))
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
	j = *(*int32)(unsafe.Add(a, _consts[138]))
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
	f = Fn12151(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	q = Fn12158(m, f, l0, -1)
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
	Fn12202(m, c, c, c, 16, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
d:
	e = 0
	Fn12202(m, e, e, e, 16, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	n = *(*int32)(unsafe.Add(a, _consts[137]))
	m.T0[n].(func(*base.Module, int32))(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
}
func Fn12971(m *base.Module, l0 int32, l1 int32) int32 {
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
		f = 8649970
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
	f = 8463208
d:
	a = f
a:
	g = a
w:
	h = Fn12636(m, p, g)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	i = Fn12636(m, h, 9272110)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	t = Fn12981(m, c+12, l1)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	j = Fn12636(m, i, t)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = j
	k = Fn12636(m, j, 9272111)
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
	e = 8649970
A:
	g = e
	goto w
z:
	e = 8649684
	goto A
v:
	a = 8650987
	goto a
u:
	a = 8870899
	goto a
e:
	a = 9227063
	goto a
r:
	a = 8458210
	goto a
q:
	a = 8458186
	goto a
p:
	a = 8458237
	goto a
s:
	a = 8835241
	goto a
j:
	a = 9235731
	goto a
i:
	a = 9238243
	goto a
h:
	a = 9238220
	goto a
o:
	a = 8660708
	goto a
m:
	a = 8649575
	goto a
n:
	a = 8649552
	goto a
l:
	a = 8660729
	goto a
t:
	a = 8797076
	goto a
k:
	a = 8660688
	goto a
g:
	a = 8649684
	goto a
b:
	return 0
x:
	x = *(*int32)(unsafe.Add(b, _consts[137]))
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
func Fn13083(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[138]))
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
	Fn12202(m, f, g, e, 17, 0)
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
func Fn13087(m *base.Module) {
	a := m.M
	var d, j, k, e, b, c, f, l, n, o, p, q, r, s, g, t int32
	var u, v, w, x, h, i, y, z int32
	d = *(*int32)(unsafe.Add(a, _consts[142]))
	if d != 0 {
		goto b
	}
c:
	y = *(*int32)(unsafe.Add(a, _consts[143]))
	Fn12220(m, y, 8917)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[143])) = 0
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(d)+84))
	Fn12913(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[142]))
	b = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if b != 0 {
		goto d
	}
	h = e
e:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = i
	*(*int32)(unsafe.Add(a, _consts[142])) = i
	goto c
a:
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
		goto f
	}
g:
	v = *(*int32)(unsafe.Add(a, _consts[137]))
	m.T0[v].(func(*base.Module, int32))(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[142]))
	h = x
	goto e
f:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f != 0 {
		goto h
	}
	g = c
i:
	t = *(*int32)(unsafe.Add(a, _consts[137]))
	m.T0[t].(func(*base.Module, int32))(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto g
h:
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn12913(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = *(*int32)(unsafe.Add(a, _consts[137]))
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
func Fn13094(m *base.Module, l0 int32) {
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
	n = *(*int32)(unsafe.Add(a, _consts[137]))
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
	k = *(*int32)(unsafe.Add(a, _consts[137]))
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
	i = *(*int32)(unsafe.Add(a, _consts[137]))
	m.T0[i].(func(*base.Module, int32))(m, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto a
	}
c:
	return
}
func Fn13112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn13123(m *base.Module, l0 int32) int32 {
	c := m.M
	var e, i, d, f, j, b, k, l, g, n, a, o, p, q, r, h int32
	_, _, _ = k, o, q
	e = 0
	i = m.G0
	d = i - 32
	m.G0 = d
	f = Fn12604(m, l0, e, e)
	c = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	g = Fn13117(m, f)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(c, uint32(g)+16)) = 0
	h = g
b:
	m.G0 = d + 32
	return h
a:
	return 0
c:
	*(*int32)(unsafe.Add(c, uint32(d))) = 9316899
	b = 0
	k = Fn12213(m, b, b, b, b, b, 25, 1516, 3, b, b, b, b, b, 8580213, d)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = e
	goto b
d:
	*(*int32)(unsafe.Add(c, uint32(d)+16)) = 9347995
	a = 0
	o = Fn12213(m, a, a, a, a, a, 25, 2, 3, a, a, a, a, a, 8580213, d+16)
	c = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn12596(m, f)
	c = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = a
	goto b
}
func Fn13294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ct = Fn13292(m, l0, l1+l2, l2)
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
func Fn13405(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = Fn16828(m, n, l1)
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
func Fn13540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, n, c, o, d, e, p, f, i, q, r, g, s, t int32
	var h, u, v int32
	var j, w, x int64
	_, _ = l, u
	k = m.G0
	b = k - 80
	m.G0 = b
	l = Fn14963(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = Fn15078(m, l0, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
b:
	h = 0
c:
	u = Fn14964(m)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = b + 80
		return h
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = b + 32
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 8402072
	e = b + 8
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(e))) = j
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	w = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = x
	f = 0
	if c == f {
		g = f
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if i == 0 {
		g = f
		goto d
	}
	q = m.T0[i].(func(*base.Module, int32) int32)(m, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = q
d:
	if g == 0 {
		h = c
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if s == 0 {
		h = c
		goto c
	}
	Fn15057(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13680(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, b, d, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, e int32
	c = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	*(*int32)(unsafe.Add(a, uint32(d)+716)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = Fn13428(m, h, d, b+12, b+8, b+4, b, c, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	Fn13508(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	Fn13507(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+672)) = r
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+676)) = s
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+680)) = t
	e = 1
c:
	m.G0 = b + 16
	return e
a:
	return 0
b:
	Fn13930(m, l0, 80)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = c
	goto c
}
func Fn13727(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8982545, 263, 8616005)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn13731(m, l0, 10, 443)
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
	Fn14959(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn14960(m, 8982545, 268, 8616005)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn13731(m, l0, 50, 267)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return 0
	}
a:
	return 0
g:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8982545, 274, 8616005)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn13731(m, l0, 22, 150)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = 0
	goto h
}
func Fn13752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	n = Fn15874(m, c, f, l)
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
	q = Fn15867(m, c, g, 0)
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
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8979225, j, 8472041)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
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
func Fn13915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	s = Fn15882(m, l1, 42, 2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		b = d
		goto b
	}
	u = Fn15871(m, l1, 2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		b = d
		goto b
	}
	w = Fn15872(m, l1)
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
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8977694, b, 8995229)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 0
	Fn13931(m, l0, 80, 786691, e, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = e
	goto c
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[144])))
	if h == 0 {
		goto e
	}
	c = 2251
	i = Fn15882(m, l1, 42, 2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		b = c
		goto b
	}
	k = Fn15871(m, l1, 2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		b = c
		goto b
	}
	B = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+uint32(_consts[144]))))
	n = Fn15882(m, l1, B, 4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		b = c
		goto b
	}
	p = Fn15872(m, l1)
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
func Fn14064(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, k, b, l, n, i, o, p, q, j, r, s, c, t, f, d int32
	var u, v, w, e, x, y, g int32
	_ = p
	h = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	if l0 <= h {
		goto e
	}
	p = Fn15816(m, 64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	j = *(*int32)(unsafe.Add(a, _consts[145]))
	if j == 0 {
		goto c
	}
	Fn16464(m, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[145]))
	c = Fn16455(m, s, b+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c < 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[145]))
	d = 0
	if f == d {
		e = d
		goto b
	}
	if c < 0 {
		e = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if u <= c {
		e = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v+c<<2)))
	e = w
b:
	g = e
d:
	m.G0 = b + 32
	return g
e:
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8985870, 133, 8486091)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 13, 524550, i, i)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		g = h
		goto d
	}
a:
	return 0
c:
	x = Fn16079(m, b+12, 23327088, 28, 20, 9391)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = x
	goto d
}
func Fn14206(m *base.Module, l0 int32) {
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
	d = Fn16031(m, 5, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
h:
	F = Fn16031(m, 4, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn16034(m, 4, 1, 0)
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
	Fn15841(m, u, 8986233, 95)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15841(m, i, 8986233, 97)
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
	Fn16448(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15841(m, d, 8986233, 413)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn16034(m, 5, 1, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto h
i:
	Fn15841(m, F, 8986233, 74)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	s = Fn14237(m, l0, 2, f, f)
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
func Fn14275(m *base.Module, l0 int32) int32 {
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
	Fn15841(m, i, 8978009, 48)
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
	Fn14225(m, k)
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
	Fn15841(m, o, 8978009, 48)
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
	Fn16043(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15841(m, b, 8978009, 334)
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
func Fn14291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, d, b, e, c, i, j, k, l, n, f, o, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(d^-1)>>7)&4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d & -16
	if 0 <= l2 {
		goto b
	}
c:
	c = l2
d:
	if l1 == 0 {
		goto a
	}
	if c <= 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = j - c
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k - c
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + c
	return c
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(e) < uint32(l2) {
		c = e
		goto d
	}
	goto c
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n == 0 {
		goto g
	}
	g = c
h:
	return g
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, l1, i, c)
	goto f
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if f != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = o | 9
		g = f
		goto h
	}
	return 0
}
func Fn14562(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, c, w int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn16077(m, d)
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
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8986778, 337, 8807995)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 46, 152, c, c)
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
func Fn14601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	y = Fn15738(m, x, b+4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto e
	}
	if y != 0 {
		goto h
	}
	K = Fn27948(m, l1, 9016821)
	a = m.M
	if K != 0 {
		goto d
	}
	g = 0
	Fn27733(m)
	a = m.M
	z = Fn27947(m, l2, 61)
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
	o = *(*int32)(unsafe.Add(a, _consts[131]))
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
	N = Fn27958(m, l2, p, n)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8472682
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = Fn15738(m, P, b+4)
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
	Fn27733(m)
	a = m.M
	s = Fn27947(m, l2, 61)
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
	j = *(*int32)(unsafe.Add(a, _consts[131]))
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
	G = Fn27958(m, l2, k, i)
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
func Fn14623(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn14959(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn14960(m, 8987224, 289, 8653162)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 14, 105, d, d)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return 0
	}
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8987224, 294, 8653162)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 14, 107, e, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
f:
	h = Fn15738(m, g, b+4)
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
func Fn14780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, c, k, d, b, l, n, o, e, p, f, q, r, s, t int32
	var g, u, v, h int32
	if l2 < 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		f = d
		goto b
	}
	b = Fn14341(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	if b != 0 {
		f = b
		goto b
	}
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8972899, 978, 8426674)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 16, 524291, e, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
c:
	Fn14959(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn14960(m, 8972899, 972, 8426674)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 16, 524550, c, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return 0
	}
a:
	return 0
b:
	q = Fn14349(m, l1, l2, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		h = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = v + h
		return h
	}
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8972899, 982, 8426674)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 16, 524291, g, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
}
func Fn14806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, c, d, k, l, e, n, o, f, g, p, q, h, r, s int32
	var t, b, u int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if d == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o == c {
		goto g
	}
c:
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8987316, 1036, 8774779)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 16, 101, h, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = 0
d:
	u = m.G0
	m.G0 = u + 32
	return b
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8987316, 1032, 8774779)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 16, 786689, e, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = 0
		goto d
	}
a:
	return 0
b:
	s = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = s
	goto d
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g == 0 {
		goto b
	}
	if f == g {
		goto b
	}
	goto c
	goto c
}
func Fn14808(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, c, d, k, l, e, n, o, f, g, p, q, h, r, s int32
	var t, b, u int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if d == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o == c {
		goto g
	}
c:
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8987316, 1015, 8393248)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 16, 101, h, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = 0
d:
	u = m.G0
	m.G0 = u + 32
	return b
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8987316, 1011, 8393248)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 16, 786689, e, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = 0
		goto d
	}
a:
	return 0
b:
	s = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = s
	goto d
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g == 0 {
		goto b
	}
	if f == g {
		goto b
	}
	goto c
	goto c
}
func Fn14847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, A, B, h, C, b, q, D, e, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, r, S, d, s, T, t, i, U, f, u int32
	var g, j, k, v, w, V, W, l, n, o, x, X, Y, p, Z, aa int32
	var y, z, ab int32
	c = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if A == c {
		goto g
	}
	if l3 != 0 {
		b = l3
		q = c
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	h = Fn14314(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if h != 0 {
		b = h
		q = h
		goto c
	}
	return 0
g:
	return 0
c:
	Fn14317(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = Fn14319(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if e == 0 {
		d = c
		goto b
	}
	F = Fn14348(m, e, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		d = c
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = Fn14383(m, e, H, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		d = c
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	N = Fn14331(m, l1, l2, e, K, b, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		d = c
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(P == 0) == 0 {
		goto h
	}
	Fn14959(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14960(m, 8975368, 255, 8426326)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 16, 165, r, r)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = c
b:
	if b != 0 {
		goto i
	}
d:
	Fn14316(m, q)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		return d
	}
a:
	return 0
h:
	d = 1
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if s != 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = T - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	i = *(*int32)(unsafe.Add(a, uint32(b)+32))
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(U+t<<2)))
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
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	l = w
	n = 15
f:
	if i == f+j {
		goto e
	}
	o = n
	x = l
k:
	if o == 0 {
		goto l
	}
	p = o - 1
m:
	if p != 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	y = 15
o:
	z = x - 2
	if z != 0 {
		o = y
		x = z
		goto k
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s - 1
	goto d
l:
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	p = 15
	goto m
n:
	y = p - 1
	goto o
}
func Fn14853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8975045, 135, 8701908)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 16, 786690, f, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14316(m, 0)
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
	c = Fn14312(m, p)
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
	Fn14316(m, 0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = 0
		goto c
	}
a:
	return 0
d:
	s = Fn14413(m, l1, l2, l3, d)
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
	Fn14316(m, g)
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
func Fn14987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, h, i, j, c, k, l, n, f, g, o, p, d, q, r, s int32
	var t, b int32
	e = -1
	h = Fn14986(m, l0, 0, l2, l4, l5)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h <= 0 {
		b = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = Fn15838(m, j, 8978202, 297)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if c == 0 {
		b = e
		goto b
	}
	l = Fn14986(m, l0, c, l2, l4, l5)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l <= 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f == 0 {
		goto c
	}
	g = 1
	if l3 == 0 {
		b = g
		goto b
	}
	if l3 == f {
		b = g
		goto b
	}
c:
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8978202, 302, 8962883)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 6, 524294, d, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn15843(m, r, s, 8978202, 303)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	b = d
b:
	return b
a:
	return 0
}
func Fn15124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	i = *(*int32)(unsafe.Add(a, _consts[146]))
	if i != 0 {
		goto e
	}
f:
	j = Fn16079(m, b+8, 23375936, 34, 24, 9804)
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
	Fn16464(m, i)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[146]))
	f = Fn16455(m, o, b+8)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[146]))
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
func Fn15430(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, j, d, k, e, c, l, n, o, p, f, q, r, s, t int32
	var u, g, v, w, h int32
	if l0 != 0 {
		goto c
	}
	h = 0
d:
	return h
c:
	b = Fn15839(m, 8, 8987247, 31)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8987247, 35, 8425195)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 6, 524294, g, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
f:
	Fn15841(m, b, 8987247, 38)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	h = b
	goto d
a:
	return 0
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+108))
	e = k
h:
	c = m.T0[j].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if c != 0 {
		goto i
	}
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8987247, 35, 8425195)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 6, 524294, f, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.T0[r].(func(*base.Module, int32))(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto f
g:
	e = 0
	goto h
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n + 1
	goto b
	goto b
}
func Fn15686(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = Fn14312(m, 0)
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
	Fn14317(m, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = Fn14319(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if c == 0 {
		g = d
		goto b
	}
	al = Fn14348(m, c, 1)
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
	as = Fn14344(m, c, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		g = d
		goto b
	}
	au = Fn14430(m, c, 1)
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
	Fn14316(m, b)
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
func Fn15717(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn15030(m, l, n)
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
	s = Fn15030(m, q, r)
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
	w = Fn15030(m, u, v)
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
	A = Fn15013(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = Fn15013(m, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = Fn15013(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	return e
d:
	b = Fn15015(m)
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
	c = Fn15015(m)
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
	d = Fn15015(m)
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
func Fn15940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	r = Fn15874(m, b+4, l2, q)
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
	u = Fn15884(m, b+4, i, j)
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
	x = Fn15880(m, b+4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = base.B2i32(x != 0)
b:
	Fn15888(m, b+4)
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
	o = Fn15877(m, b+4)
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
func Fn16403(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, v, f, c, w, l, n, d, x, y, g, e, z, A, B int32
	var b, o, p, h, C, q, D, E, r, s, i, t, u, F int32
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if k == j {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	f = v
f:
	if f <= 0 {
		goto d
	}
	c = Fn14313(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	l = l0 + 28
	n = l0 + 32
	d = j
g:
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	e = 0
	if g == e {
		b = e
		goto b
	}
	if d < 0 {
		b = e
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if z <= d {
		b = e
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A+d<<2)))
	b = B
b:
	o = b + 12
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p == 0 {
		goto h
	}
	q = p
i:
	D = Fn14413(m, q, y, x, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		i = c
		goto c
	}
	r = 1
	s = d + r
	if s != f {
		l = o
		n = b
		d = s
		goto g
	}
	t = r
	u = c
j:
	Fn14316(m, u)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return t
c:
	t = 0
	u = i
	goto j
d:
	i = 0
	goto c
e:
	f = -1
	goto f
a:
	return 0
h:
	h = Fn14341(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = h
	if h == 0 {
		i = c
		goto c
	}
	q = h
	goto i
}
func Fn16463(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8981734, 501, 8481441)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn14961(m, 15, 524550, 8950798, b)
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
	Fn14959(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14960(m, 8981734, 497, 8481441)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 15, 786690, e, e)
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
func Fn16722(m *base.Module, l0 int32, l1 int32) int32 {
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
	Q = Fn16823(m, z, P)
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
	o = Fn27942(m, B, C, j)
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
	t = Fn14088(m, p, q)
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
func Fn16777(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, b, f, k, l, g, n, o, h, p, q, r, s, d int32
	var e, t, i, u, v int64
	c = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == c {
		d = c
		goto a
	}
	k = Fn14029(m, b+40, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto e
	}
	i = 0
f:
	*(*int64)(unsafe.Add(a, uint32(b+16))) = i
	u = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	r = Fn14268(m, l1, 8885413, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	d = base.B2i32(0 < r)
a:
	m.G0 = b + 48
	return d
b:
	return 0
c:
	n = Fn14029(m, b+32, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		d = c
		goto a
	}
	goto d
e:
	p = Fn14029(m, b+24, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		d = c
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+24))
	i = t
	goto f
}
func Fn16832(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = Fn16444(m)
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
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8978652, 184, 8424854)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 11, 524303, n, n)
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
	y = Fn16830(m, o, e, l2)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10680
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
func Fn16872(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, f, k, c, l, n, o, p, d, q, r, s, t, g int32
	var u, h, v, w, x, y, e int32
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = Fn16813(m, j, l1, -1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f < 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = Fn16814(m, n, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = Fn16822(m, o, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
b:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8978439, 133, 8890266)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 11, 122, g, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 0
c:
	m.G0 = b + 16
	return e
a:
	return 0
d:
	c = Fn16444(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
g:
	e = c
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10689
	goto g
h:
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	x = Fn14112(m, 0, b+12, w, 23564732)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
	goto c
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r == 16 {
		goto h
	}
	goto b
	goto b
}
func Fn16930(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn16956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, h, c, d, i, j, k, l, b, n, o, p, g, q, r, s int32
	var t, u, v, w, x, y, e int32
	f = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	d = Fn16071(m, l1, f)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	b = Fn14131(m, 23564780)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
f:
	Fn14046(m, d)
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
	Fn14959(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14960(m, 8985054, 257, 8433227)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	Fn14961(m, 11, 119, 8560351, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = f
	goto b
g:
	Fn14046(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn16954(m, l0, b, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn16983(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = w
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14046(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = Fn16084(m, d)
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
	Fn16983(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
h:
	r = Fn16955(m, b, l2, l3)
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
func Fn17423(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn17518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
				Fn17502(m, b, s, e)
				a = m.M
				Fn17502(m, b, r, 0)
				a = m.M
				Fn17502(m, b, q, e)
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
				Fn17502(m, c, q, ae)
				a = m.M
				Fn17502(m, c, r, h)
				a = m.M
				Fn17502(m, c, s, ae)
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
func Fn18523(m *base.Module, l0 int32) {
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
	Fn15012(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Fn15498(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	Fn15841(m, s, 8988498, 1007)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.MemoryFill(m, l0, int32(0), int32(104))
	Fn15841(m, l0, 8988498, 1011)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15843(m, b, f, 8988498, 993)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto f
	}
a:
	return
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15843(m, c, h, 8988498, 996)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto h
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15843(m, d, j, 8988498, 999)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto j
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn15843(m, e, l, 8988498, 1002)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn15015(m)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 8773817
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
	n = Fn15018(m, c, l0, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 1 {
		f = h
		goto b
	}
	p = Fn15023(m, c, l3, 64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 1 {
		f = h
		goto b
	}
	r = Fn15025(m, c, l1, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = base.B2i32(r == 1)
b:
	Fn15016(m, c)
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
func Fn18571(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var b, c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15487(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn15843(m, g, h, 8984205, 158)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15843(m, j, k, 8984205, 159)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15843(m, n, o, 8984205, 160)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn15843(m, q, r, 8984205, 161)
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
func Fn18668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn15881(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		b = c
		goto a
	}
	o = Fn15884(m, l0, l2, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		b = c
		goto a
	}
	q = Fn15872(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		b = c
		goto a
	}
	s = Fn15882(m, l0, 4, 1)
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
	v = Fn15872(m, l0)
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
	A = Fn15882(m, l0, base.I64_extend_i32_u(l1|160), 1)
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
	j = Fn15881(m, l0)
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
func Fn18676(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = l0 + 4
	Fn17071(m, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15843(m, e, f, 8984331, 367)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15843(m, h, i, 8984331, 368)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn15843(m, k, l, 8984331, 369)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn15843(m, o, p, 8984331, 370)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn15843(m, r, s, 8984331, 371)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Fn15843(m, u, v, 8984331, 372)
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
func Fn18730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	A = Fn17079(m, l1, l3, c+8)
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
	Fn16378(m, C)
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
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8980184, 167, 8474164)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	y = 0
	Fn14961(m, 57, 158, y, y)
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
	N = Fn18738(m, l0, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = N
	goto b
h:
	F = 23344248
	if d == 0 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j != 0 {
		goto l
	}
	g = 1
m:
	G = *(*int32)(unsafe.Add(a, _consts[147]))
	if j != G {
		h = g
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = *(*int32)(unsafe.Add(a, _consts[148]))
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
	I = *(*int32)(unsafe.Add(a, _consts[149]))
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
func Fn18763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, i, j, b, k, f, g, l, h, n, o, e, p, q, r, s int32
	var c, t, d, u int32
	a = 0
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < a {
		goto f
	}
	if l1&7 == 0 {
		d = a
		goto c
	}
	if l0 == 0 {
		d = a
		goto c
	}
	b = Fn15889(m)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		d = a
		goto c
	}
	if l1&132 != 0 {
		goto g
	}
	if l1&3 == 0 {
		goto d
	}
e:
	h = 0
	n = Fn15212(m, l0, b, h, h, l1&1)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		c = a
		goto b
	}
d:
	e = Fn15899(m, b)
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e == 0 {
		c = a
		goto b
	}
	q = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, e, l3)
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15948(m, e)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = q
b:
	Fn15890(m, b)
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = c
c:
	u = m.G0
	m.G0 = u + 32
	return d
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	f = 0
	g = Fn15211(m, l0, b, f, f)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if l1&3 != 0 {
		goto h
	}
	if g == 0 {
		c = a
		goto b
	}
	goto d
h:
	if g == 0 {
		c = a
		goto b
	}
	goto e
	goto e
}
func Fn18994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn15889(m)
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
	q = *(*int32)(unsafe.Add(a, _consts[150]))
	B = *(*int64)(unsafe.Add(a, uint32(g)))
	C = *(*int64)(unsafe.Add(a, _consts[151]))
	D = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	E = *(*int64)(unsafe.Add(a, _consts[152]))
	j = base.B2i32(base.I64_extend_i32_u(p^q)|(B^C|(D^E)) == 0)
g:
	if j != 0 {
		d = i
		goto d
	}
	r = Fn16358(m, g, c, 0)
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
	h = Fn15899(m, c)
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
	Fn15948(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = w
c:
	Fn15890(m, c)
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
	t = Fn16357(m, l0, c, 0, l1&1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = base.B2i32(t != 0)
	goto i
}
func Fn19080(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var k, a, d, e, l, n, h, i, j, o, p, f, g, q, r, b int32
	k = m.G0
	a = k - 16
	m.G0 = a
	if l2 == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	if 0 <= l2 {
		f = l1
		g = l2
		goto c
	}
	e = 0
	l = Fn15065(m, d, e, a+12, l1, 2147483647)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		b = e
		goto b
	}
	h = 2147483647
	i = l1 + h
	j = l2 - h
	if 0 <= j {
		goto e
	}
	o = Fn15065(m, d, 0, a+12, i, 2147483647)
	c = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		b = e
		goto b
	}
	f = l1 - 2
	g = 1
c:
	q = Fn15065(m, d, 0, a+12, f, g)
	c = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = q
b:
	m.G0 = a + 16
	return b
d:
	b = 1
	goto b
a:
	return 0
e:
	f = i
	g = j
	goto c
}
func Fn19083(m *base.Module, l0 int32) int32 {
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
	p = Fn27948(m, 8773817, f)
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
	q = Fn15914(m, d, 16)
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
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn14960(m, 8963810, 38, 8614661)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn14961(m, 57, 252, 8908320, b)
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
func Fn19117(m *base.Module, l0 int32) int32 {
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
	p = Fn27948(m, 8773817, f)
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
	q = Fn15914(m, d, 16)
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
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn14960(m, 8963900, 38, 8614762)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn14961(m, 57, 252, 8908320, b)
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
func Fn19131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	d = Fn15838(m, b, 8983602, 161)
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
	o = Fn19132(m, l0, d, b, n, l5, c+12, 4)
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
	Fn15848(m, d, b, 8983602, 177)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8983602, 178, 8932709)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 191, j, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = g
	goto b
}
func Fn19302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn19303(m, l0, l1, l2, l3, l4, l5)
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
	o = Fn15023(m, n, l4, l5)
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
	q = Fn15025(m, f, b+16, b+12)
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
	t = Fn19303(m, l0, l1, l2, l3, b+16, s)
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
	k = Fn14741(m, j)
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
func Fn19305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	v = Fn14839(m, l3, l4, l1, l2, u)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 8803315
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
	n = Fn19306(m, l0, b+32)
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
	q = Fn15023(m, p, l3, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q <= 0 {
		d = e
		goto a
	}
	s = Fn19307(m, l0)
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
func Fn19462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	Fn14960(m, 8983269, f, 8764123)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	g = 0
	Fn14961(m, 57, e, g, g)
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
	r = Fn15101(m, q, l2)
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
	o = Fn15101(m, n, l1)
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
func Fn19613(m *base.Module, l0 int32, l1 int32) {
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
func Fn19634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
					Fn19627(m, b, N)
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
					Fn19627(m, c, N)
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
func Fn19649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
					Fn19642(m, b, N)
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
					Fn19642(m, c, N)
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
func Fn19674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
					Fn17501(m, b, G, Y)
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
					Fn17501(m, c, G, az)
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
func Fn19698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
						Fn19694(m, b, N)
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
						Fn19694(m, c, N)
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
func Fn19724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
					Fn19718(m, b, G)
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
					Fn19718(m, c, G)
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
func Fn19769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn19762(m, e, d, 1073741824, h, l0+32, a+12)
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
	Fn19762(m, n, l, g, h, l0+32, a+12)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn19881(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, h, a, i, j, k, l, d, n, f, o, g, p, q, r, s int32
	var t, c int32
	e = 0
	h = m.G0
	a = h - 112
	m.G0 = a
	i = Fn19861(m)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l1
	k = Fn19861(m)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		c = e
		goto b
	}
	d = 0
	*(*uint16)(unsafe.Add(b, uint32(a)+28)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = a + 32
	Fn19866(m, a+8, l0, l1)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if f == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(a)+24))
	g = 0
	*(*uint8)(unsafe.Add(b, uint32(f+o))) = uint8(g)
	p = *(*int32)(unsafe.Add(b, uint32(a)+20))
	if p == g {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(a)+29)))
	if q&4 != 0 {
		goto c
	}
	r = Fn19879(m, a+8)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
b:
	m.G0 = a + 112
	return c
a:
	return 0
c:
	t = *(*int32)(unsafe.Add(b, uint32(a)+12))
	c = t
	goto b
}
func Fn20072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	u = Fn20070(m, l0, l1, l2, l3, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = u
j:
	return k
c:
	e = Fn20073(m, l0)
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
	r = Fn19968(m, b, c, l0)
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
func Fn20103(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, d, e, f, h, i, j, k, l, c int32
	g = m.G0
	b = g - 32
	m.G0 = b
	d = 7
	if l0 == 0 {
		c = d
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+97)))
	switch e - 109 {
	case 0, 9:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto d
	default:
	}
	if e == 186 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8891348
	f = 21
	Fn19851(m, f, 8598610, b+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 190208
	*(*int32)(unsafe.Add(a, uint32(b))) = 8796037
	Fn19851(m, 21, 9005116, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	c = f
a:
	m.G0 = b + 32
	return c
b:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if j != 0 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	c = k & l
	goto a
c:
	return 0
}
func Fn20400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	o = Fn27955(m, n+base.I32_wrap_i64(e))
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = base.I64_extend_i32_s(o) + e
f:
	m.G0 = b + 32
	return
b:
	g = Fn20399(m, l1, l0)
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
	Fn19866(m, b+8, l2, l3)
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
func Fn20563(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, G, b, k, e, H, f, l, n, o, I, J, c, p, g, K int32
	var h, q, r, L, s, t, N, O, u, P, v, w, Q, x, R, S int32
	var d, y, i, T, j, z, A, U, B, C, V, W, D, X, E, Y int32
	F = m.G0
	m.G0 = F - 32
	G = m.G0
	if G < 0 {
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
	b = l0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k | l2
	if k&4096 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if e == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if H <= 0 {
		goto a
	}
	f = 8
	l = e
	n = 0
i:
	o = *(*int32)(unsafe.Add(a, uint32(f+l)))
	I = m.G0
	m.G0 = I - 32
	J = m.G0
	if J < 0 {
		goto j
	}
	if o != 0 {
		goto k
	}
l:
	P = m.G0
	m.G0 = P + 32
	v = n + 1
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	if v < Q {
		f = f + 16
		l = w
		n = v
		goto i
	}
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = m.G0
	m.G0 = R - 32
	S = m.G0
	if S < 0 {
		goto m
	}
	if x != 0 {
		goto n
	}
d:
	X = m.G0
	m.G0 = X + 32
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if E != 0 {
		b = E
		goto h
	}
	goto g
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c = o
o:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p | l2
	if p&4096 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if K <= 0 {
		goto b
	}
	h = 8
	q = g
	r = 0
p:
	L = *(*int32)(unsafe.Add(a, uint32(h+q)))
	Fn20563(m, L, l1, l2)
	a = m.M
	s = r + 1
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	if s < N {
		h = h + 16
		q = t
		r = s
		goto p
	}
b:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn20563(m, O, l1, l2)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u != 0 {
		c = u
		goto o
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	d = x
q:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l1
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y | l2
	if y&4096 != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if i == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if T <= 0 {
		goto c
	}
	j = 8
	z = i
	A = 0
r:
	U = *(*int32)(unsafe.Add(a, uint32(j+z)))
	Fn20563(m, U, l1, l2)
	a = m.M
	B = A + 1
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if B < V {
		j = j + 16
		z = C
		A = B
		goto r
	}
c:
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn20563(m, W, l1, l2)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if D != 0 {
		d = D
		goto q
	}
	goto d
	goto d
}
func Fn20629(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn20497(m, p, l1, 0, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if l1 == 1 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn20497(m, r, 1, 0, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	return
c:
	l = Fn20060(m, b, 102, l1, 1, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto d
	}
b:
	return
}
func Fn20932(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	g = Fn20016(m, l0, 128)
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
	Fn20917(m, b, o)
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
	Fn20404(m, b, 44)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn20987(m *base.Module, l0 int32) int32 {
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
	Fn20988(m, l0)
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
	j = *(*int32)(unsafe.Add(a, _consts[153]))
	if j != 0 {
		goto f
	}
g:
	s = *(*int32)(unsafe.Add(a, _consts[155]))
	m.T0[s].(func(*base.Module, int32))(m, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto d
	}
a:
	return 0
f:
	k = *(*int32)(unsafe.Add(a, _consts[154]))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 25702016
	p = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, _consts[156])) = p - l
	q = 25702052
	r = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, _consts[157])) = r - 1
	goto g
}
func Fn20990(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, i, b, j, k, g, l, n, o, c, h, d int32
	var p, q, r, s, t int64
	e = 0
	p = int64(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	if int64(1)<<(uint(p)%64)&281474976776193 == 0 {
		d = e
		goto a
	}
	f = Fn19983(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	if b&2 == 0 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if j != 1 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = k
b:
	if c < 17 {
		d = e
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int64)(unsafe.Add(a, uint32(h)+56))
	s = *(*int64)(unsafe.Add(a, uint32(f+8)))
	t = *(*int64)(unsafe.Add(a, uint32(h - -64)))
	d = base.B2i32(q^r|(s^t) == 0)
a:
	return d
c:
	return 0
d:
	if b&16 != 0 {
		goto e
	}
	if b&1 != 0 {
		d = e
		goto a
	}
	n = Fn19987(m, l1, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	c = n
	goto b
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b&1024 == 0 {
		c = g
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = l + g
	goto b
}
func Fn21078(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, g, c, d, e, n, o, p, q, r, s, h, t int32
	var i, f, j, u, v, w, b, k int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if l == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn21077(m, r, l0, 0, 0)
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
	Fn21082(m, l0)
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
	Fn21077(m, g, e, 0, 0)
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
func Fn21168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = Fn21006(m, l0, 0)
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
	i = Fn21007(m, b, s, l1, d+12, d+8)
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
func Fn21169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	e = Fn21022(m, b)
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
func Fn21407(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var C, aa, d, D, b, E, F, G, k, l, H, n, o, p, I, J int32
	var q, K, r, ab, L, s, g, h, ac, ad, N, ae, af, ag, O, P int32
	var i, Q, t, c, R, S, T, u, v, U, w, x, y, V, W, z int32
	var X int32
	var A, e, ah, ai, B, f, Y, j, Z int64
	C = 0
	aa = m.G0
	d = aa - 16
	m.G0 = d
	D = d + 4
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = l0
	b = d + 4
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if G != 0 {
		goto e
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if uint32(H) <= uint32(l) {
		goto a
	}
	n = F + l<<2
	o = l
g:
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if p != 0 {
		goto h
	}
	I = o + 1
	if H != I {
		n = n + 4
		o = I
		goto g
	}
a:
	J = 0
i:
	q = J
j:
	if q != 0 {
		goto k
	}
	X = C
l:
	m.G0 = d + 16
	return X
e:
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if k != 0 {
		J = k
		goto i
	}
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 1
	q = p
	goto j
k:
	K = q
	A = -1
	r = C
m:
	ab = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = *(*int32)(unsafe.Add(a, uint32(ab)))
	if L != 0 {
		goto n
	}
	Z = A
	t = r
o:
	c = d + 4
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if T != 0 {
		goto p
	}
q:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if uint32(U) <= uint32(v) {
		goto b
	}
	w = S + v<<2
	x = v
r:
	y = *(*int32)(unsafe.Add(a, uint32(w)))
	if y != 0 {
		goto s
	}
	V = x + 1
	if U != V {
		w = w + 4
		x = V
		goto r
	}
b:
	W = 0
t:
	z = W
u:
	if z != 0 {
		K = z
		A = Z
		r = t
		goto m
	}
	X = t
	goto l
n:
	s = L
	e = A
	g = r
v:
	h = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+444))
	if ac != 0 {
		j = e
		i = g
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h)+440)))
	if ad&5 != 0 {
		j = e
		i = g
		goto c
	}
	N = h + 120
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	ai = *(*int64)(unsafe.Add(a, uint32(N)))
	B = ah - ai
	if 9223372036854774 < B {
		goto w
	}
	if B < -9223372036854774 {
		goto x
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ag = base.I32_div_s(ae-af, int32(1000))
	f = base.I64_extend_i32_s(ag) + B*1000
d:
	O = base.B2i32(e < f) & base.B2i32(l2 <= f)
	if O != 0 {
		goto y
	}
	Y = e
z:
	if O != 0 {
		goto A
	}
	P = g
B:
	j = Y
	i = P
c:
	Q = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if Q != 0 {
		s = Q
		e = j
		g = i
		goto v
	}
	Z = j
	t = i
	goto o
w:
	f = 9223372036854775807
	goto d
x:
	f = int64(-9223372036854775807 - 1)
	goto d
y:
	Y = f
	goto z
A:
	P = h
	goto B
p:
	u = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	if u != 0 {
		W = u
		goto t
	}
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x + 1
	z = y
	goto u
}
func Fn21569(m *base.Module, l0 int32) {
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
func Fn21646(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, f, b, e, j, k, l, c, n, d, o, g, p, q, r, s int32
	var t, h int32
	i = m.G0
	f = 16
	b = i - f
	m.G0 = b
	e = l0 + f
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(l1) < uint32(j) {
		goto c
	}
	c = 0
d:
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if d == 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1032)))
	if o&8 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+2024))
	if g != 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, _consts[158]))
	if r <= 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn21455(m, d, 8430477, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	Fn21927(m, e, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	h = 0
i:
	m.G0 = b + 16
	return h
c:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(k+l1<<2)))
	c = l
	goto d
e:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == -1059136595 {
		h = c
		goto i
	}
	goto f
g:
	p = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if p <= 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[158]))
	if 0 < q {
		goto h
	}
	goto a
b:
	return 0
}
func Fn21690(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, F, G, o, p, q, r, d, e, s, h, i, t, H, I, J int32
	var u, v, w, x, K, j, L, y, N, f, g, z, k, l, A, O int32
	var P, Q, B, C, D, E, R, n, b int32
	c = 0
	if l0 == l1 {
		goto f
	}
	if l0 == 0 {
		b = c
		goto a
	}
	if l1 == 0 {
		b = c
		goto a
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+20)))
	if F != G {
		b = c
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	p = 1
	q = o & p
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+22)))
	if q != r&p {
		b = c
		goto a
	}
	if (o^r)&6 != 0 {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q == 0 {
		goto g
	}
	L = Fn27948(m, e, d)
	a = m.M
	if L != 0 {
		b = c
		goto a
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if y != N {
		b = c
		goto a
	}
	if y != 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if z != 0 {
		goto j
	}
	E = g
k:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	n = base.B2i32(R == 0)
c:
	b = base.B2i32(n != 0)
a:
	return b
f:
	return 1
g:
	if e == 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if s != 0 {
		goto l
	}
	x = d
m:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	j = base.B2i32(K == 0)
e:
	if j != 0 {
		goto h
	}
	b = c
	goto a
d:
	j = base.B2i32(e|d == 0)
	goto e
l:
	h = e + 1
	i = d
	t = s
n:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[159]))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[159]))))
	if H != J {
		goto o
	}
	u = 1
	v = i + u
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if w != 0 {
		h = h + u
		i = v
		t = w
		goto n
	}
	x = v
	goto m
o:
	j = 0
	goto e
i:
	return 1
b:
	n = base.B2i32(f|g == 0)
	goto c
j:
	k = f + 1
	l = g
	A = z
p:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[159]))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[159]))))
	if O != Q {
		goto q
	}
	B = 1
	C = l + B
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if D != 0 {
		k = k + B
		l = C
		A = D
		goto p
	}
	E = C
	goto k
q:
	n = 0
	goto c
}
func Fn21761(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, c, f, g int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[160]))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[160]))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[160]))))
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
	return 23805104
e:
	if c != 115 {
		goto a
	}
	if b != 115 {
		goto a
	}
	return 23805520
c:
	if c != 116 {
		goto a
	}
	if b != 112 {
		goto a
	}
	return 23804592
b:
	if c != 109 {
		goto a
	}
	if b != 98 {
		goto a
	}
	return 23805136
}
func Fn21797(m *base.Module, l0 int32) {
	a := m.M
	var b, c, n, o, h, d, e, p, q, r, i, j, k, f, l, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = l0 + 16
	if b == c {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[161]))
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
	p = *(*int32)(unsafe.Add(a, _consts[161]))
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
func Fn21861(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, k, g, h, l, v, w, x, n, o, p, q, y, i, b, r int32
	var s, z, c, A, d, t, B, C, D, e, E, u, j int32
	var F, G, H int64
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	f = 8712293
	if l0 == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k != 0 {
		goto d
	}
	q = f
e:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	i = base.B2i32(y == 0)
a:
	if i == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l1))) = -1
	return 0
c:
	i = base.B2i32(l0|f == 0)
	goto a
d:
	g = l0 + 1
	h = f
	l = k
g:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[159]))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[159]))))
	if v != x {
		goto h
	}
	n = 1
	o = h + n
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if p != 0 {
		g = g + n
		h = o
		l = p
		goto g
	}
	q = o
	goto e
h:
	i = 0
	goto a
f:
	b = l0
i:
	r = 44
	s = Fn27947(m, b, r)
	a = m.M
	z = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if z == r {
		goto j
	}
	c = 0
k:
	if c != 0 {
		goto l
	}
	A = Fn27955(m, b)
	a = m.M
	d = A
m:
	if d != 0 {
		goto n
	}
o:
	if c != 0 {
		b = c + 1
		goto i
	}
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	if H == 0 {
		goto p
	}
	u = 0
q:
	j = u
b:
	return j
j:
	c = s
	goto k
l:
	d = c - b
	goto m
n:
	t = 1
	if 4294967290 <= uint32(d-8) {
		goto r
	}
	e = 0
s:
	if e == 0 {
		j = t
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if E == 0 {
		j = t
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	G = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = F | G
	goto o
r:
	B = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[162])))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		e = C
		goto s
	}
	return 0
p:
	u = 43
	goto q
}
func Fn21874(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, d, e, f, k, g, h, l, n, o, p, i, q, r, s int32
	var c int32
	j = m.G0
	b = j - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if d != 0 {
		goto c
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(p)
	i = 30
	q = Fn21277(m, l0+4, b+11, 1, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		c = i
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s != 1 {
		c = i
		goto a
	}
d:
	c = 0
a:
	m.G0 = b + 16
	return c
c:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = Fn27955(m, e)
	a = m.M
	if 256 <= uint32(f) {
		goto e
	}
	g = 30
	h = f + 1
	l = Fn21277(m, l0+4, e, h, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		c = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o == h {
		goto d
	}
	c = g
	goto a
e:
	Fn21447(m, l1, 8822716, 0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		c = 11
		goto a
	}
b:
	return 0
}
func Fn21892(m *base.Module, l0 int32, l1 int64) int32 {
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
	h = 8740716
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
	Fn21450(m, l0, d, 0)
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
	f = 8740675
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
func Fn21948(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, _consts[161]))
	m.T0[c].(func(*base.Module, int32))(m, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, _consts[161]))
	m.T0[f].(func(*base.Module, int32))(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn22115(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, _consts[161]))
	m.T0[k].(func(*base.Module, int32))(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, _consts[161]))
	m.T0[o].(func(*base.Module, int32))(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, _consts[161]))
	m.T0[r].(func(*base.Module, int32))(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, _consts[161]))
	m.T0[u].(func(*base.Module, int32))(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = *(*int32)(unsafe.Add(a, _consts[161]))
	m.T0[x].(func(*base.Module, int32))(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = *(*int32)(unsafe.Add(a, _consts[161]))
	m.T0[A].(func(*base.Module, int32))(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	D = *(*int32)(unsafe.Add(a, _consts[161]))
	m.T0[D].(func(*base.Module, int32))(m, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[161]))
	m.T0[F].(func(*base.Module, int32))(m, l0)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto c
	}
a:
	return
}
func Fn21971(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y int32
	Fn21687(m, l0+4)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn21558(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, _consts[161]))
	m.T0[e].(func(*base.Module, int32))(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, _consts[161]))
	m.T0[h].(func(*base.Module, int32))(m, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, _consts[161]))
	m.T0[k].(func(*base.Module, int32))(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, _consts[161]))
	m.T0[o].(func(*base.Module, int32))(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, _consts[161]))
	m.T0[r].(func(*base.Module, int32))(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = *(*int32)(unsafe.Add(a, _consts[161]))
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
func Fn22093(m *base.Module, l0 int32) {
	a := m.M
	var z, e, k, l, n, o, b, A, B, c, C, f, D, E, g, p int32
	var q, F, G, H, r, s, t, u, h, v, i, j, w, d, x, y int32
	var I, J int32
	_ = C
	z = m.G0
	e = z - 16
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if k != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+188))
	if o == 0 {
		goto a
	}
	b = o
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A != 922961 {
		goto i
	}
	c = b + 20
	C = Fn27777(m, c)
	a = m.M
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	E = D & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(E)
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	p = g & 128
	q = g & 15
	if q == f {
		i = f
		j = f
		goto b
	}
	F = 25709512
	G = *(*int32)(unsafe.Add(a, _consts[163]))
	if G != F {
		goto j
	}
k:
	H = *(*int32)(unsafe.Add(a, _consts[164]))
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if H != r&1073741823 {
		goto c
	}
	if g&3 != 1 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if s == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s - 1
l:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if y == 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if I&16 == 0 {
		goto a
	}
	Fn21433(m, l0, 4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto m
	}
a:
	m.G0 = e + 16
	return
f:
	l = *(*int32)(unsafe.Add(a, uint32(k)+160))
	if l != 0 {
		b = l
		goto h
	}
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	Fn21447(m, l0, 8929610, e)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto a
	}
m:
	return
c:
	goto l
b:
	w = b + 24
n:
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	if d == d {
		goto o
	}
	x = d
p:
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if d != d {
		goto n
	}
	if q == 0 {
		goto e
	}
	if p == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = 0
e:
	goto c
j:
	Fn27768(m)
	a = m.M
	goto k
d:
	if p != 0 {
		goto q
	}
r:
	t = r << 1 & (g << 29) >> 31 & 2147483647
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	v = 25709512
	if h == 25709584 {
		i = t
		j = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h-4))) = u
	i = t
	j = v
	goto b
q:
	*(*int32)(unsafe.Add(a, _consts[165])) = b + 36
	goto r
o:
	x = i
	goto p
}
func Fn22137(m *base.Module, l0 int64) int32 {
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
			*(*int32)(unsafe.Add(b, _consts[19])) = 28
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
			h = Fn12025(m, c, c, c, c, f)
			b = m.M
			if h == c {
				e = d
			} else {
				l = *(*int32)(unsafe.Add(b, _consts[19]))
				e = 0 - (base.B2i32(h != -1) | base.B2i32(l != 27))
			}
		}
	}
	m.G0 = a + 16
	return e
}
func Fn22162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, g, d, a int32
	var e, h, f, i float64
	c = l1 - 1
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+440)))
	if g == 8 {
		if uint32(c) <= 253 {
			e = float64(255)
			h = Fn27848(m, base.F64_div(base.F64_convert_i32_u(l1), e), base.F64_mul(base.F64_convert_i32_s(l2), float64(1e-05)))
			b = m.M
			d = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(h, e), float64(0.5))))
		} else {
			d = l1
		}
		a = d & 255
	} else {
		if 65533 < uint32(c) {
			a = l1
		} else {
			f = float64(65535)
			i = Fn27848(m, base.F64_div(base.F64_convert_i32_u(l1), f), base.F64_mul(base.F64_convert_i32_s(l2), float64(1e-05)))
			b = m.M
			a = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(i, f), float64(0.5))))
		}
	}
	return a & 65535
}
func Fn22169(m *base.Module, l0 int32, l1 int32) {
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
	Fn22165(m, l0, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn22171(m, l0, l1)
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
	Fn22168(m, b)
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
	Fn22168(m, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
m:
	N = 93
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(N)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i&15)+uint32(_consts[166]))))
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>28))+uint32(_consts[166]))))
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
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o&x)+uint32(_consts[166]))))
	*(*uint8)(unsafe.Add(a, uint32(j+2))) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>20)&x)+uint32(_consts[166]))))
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
	W = int32(*(*uint8)(unsafe.Add(a, uint32(p&z)+uint32(_consts[166]))))
	*(*uint8)(unsafe.Add(a, uint32(k+2))) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>12)&z)+uint32(_consts[166]))))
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
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c&B)+uint32(_consts[166]))))
	*(*uint8)(unsafe.Add(a, uint32(l+2))) = uint8(aa)
	C = 4
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>(uint(C)%32))&B)+uint32(_consts[166]))))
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
func Fn22458(m *base.Module, l0 int32) int32 {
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
	k = Fn22456(m, l0)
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
func Fn22652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn22746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, g, p, q, c, r, b, h, s, d, t, u, i, v, j, k int32
	var e, l, n, o int32
	f = 0
	if l3 <= f {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if g == 0 {
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(l0)+460))
			q = *(*int32)(unsafe.Add(a, uint32(p)+28))
			c = f
			for {
				r = *(*int32)(unsafe.Add(a, uint32(l1+c<<2)))
				b = r
				h = g
				for {
					s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
					d = 1
					t = *(*int32)(unsafe.Add(a, uint32(q+int32(uint32(s)>>(uint(d)%32))&124)))
					u = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
					i = 2
					v = int32(*(*uint8)(unsafe.Add(a, uint32(b+i))))
					j = t + u<<4&4032 + int32(uint32(v)>>(uint(i)%32))&62
					k = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
					e = k + d
					if e != e&65535 {
						l = k
					} else {
						l = e
					}
					*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(l)
					n = h - 1
					if n != 0 {
						b = b + 3
						h = n
						continue
					}
					break
					break
				}
				o = c + 1
				if o != l3 {
					c = o
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	i = Fn22818(m, b, c+12)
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
	Fn23190(m, l2, f)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		m.G0 = c + 16
		return
	}
a:
	return
}
func Fn23125(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, d, i, c, j, k, l, n, e, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < f {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[167])))
	if g != 0 {
		goto a
	}
	b = Fn25405(m, 56)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if b != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if !(0 < n) {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 7
		return
	}
a:
	return
c:
	Fn24872(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == 0 {
		goto c
	}
	Fn26371(m, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto c
	}
b:
	return
e:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < i {
		goto c
	}
	c = b + 4
	Fn26369(m, c, 15812, 15813, 0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 15796
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < l {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[167]))) = b
	return
}
func Fn23210(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn23260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = 23896340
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
	f = 23896328
	goto b
c:
	p = 23896340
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
func Fn23306(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = 23884624
	w = *(*int32)(unsafe.Add(a, _consts[168]))
	if w == -1 {
		goto d
	}
	ae = int32(*(*int8)(unsafe.Add(a, uint32(l0)+104)))
	af = int32(*(*int8)(unsafe.Add(a, uint32(l0)+105)))
	x = w
	i = 23884628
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
	N = *(*int32)(unsafe.Add(a, uint32(L*384)+uint32(_consts[168])))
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
func Fn23376(m *base.Module, l0 int32) {
	a := m.M
	var p, K, L, N, O, e, f, q, h, P, i, r, j, k, Q, s int32
	var R, t, b, c, u, v, l, n, d, g, w, x, y, z, A, B int32
	var C, D, E, F, o, G, H, S, I, T, U, J, V int32
	p = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p < K {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[169]))
	if L == 2 {
		goto d
	}
	N = Fn26496(m, 25703216)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto d
	}
	e = 9132901
	f = 0
	Fn27733(m)
	a = m.M
	q = Fn27947(m, e, 61)
	a = m.M
	if e == q {
		goto f
	}
	h = q - e
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[170]))))
	if P != 0 {
		b = f
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[131]))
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
	Q = Fn27958(m, e, j, h)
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
	H = Fn23372(m, 8799976, G, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[171])) = H
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I <= 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, _consts[172])) = I
	Fn26497(m, 25703216)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	Fn24923(m, 7, 15996)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return
d:
	J = *(*int32)(unsafe.Add(a, _consts[172]))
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
	u = int32(*(*uint8)(unsafe.Add(a, _consts[173])))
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
	n = 8779820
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
	*(*int32)(unsafe.Add(a, _consts[174])) = T
	goto n
}
func Fn23384(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aa, B, g, ab, k, ac, ad, ae, af, ag, ah, C, l, D, ai, h int32
	var n, E, F, G, H, I, o, aj, c, p, J, i, ak, al, q, j int32
	var K, am, L, b, d, an, ao, ap, aq, r, s, ar, e, as, N, at int32
	var O, t, u, v, P, au, w, x, y, av, Q, R, aw, S, ax, f int32
	var z, ay, T, U, az, aA, A, V, W, aB, X, Y, aC, aD int32
	var aE float64
	var Z, aF, aG int64
	aa = m.G0
	B = 16
	g = aa - B
	m.G0 = g
	ab = m.G0
	k = ab - B
	m.G0 = k
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ac <= 0 {
		goto k
	}
l:
	m.G0 = k + 16
	b = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	d = *(*int32)(unsafe.Add(a, _consts[171]))
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+140))
	ap = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto m
	}
	r = ap + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ar {
		S = -1
		goto f
	}
	if base.B2i32(4294967264 < uint32(s-32))&base.B2i32(4294967284 <= uint32(r-13)) == 0 {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if as < 2 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	at = *(*int32)(unsafe.Add(a, uint32(N+e<<2-4)))
	if at != -2147483391 {
		goto a
	}
	if e <= 0 {
		goto a
	}
	O = 0
	t = N
	u = O
o:
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if v == 0 {
		goto g
	}
	if base.B2i32(-32769 < b) == 0 {
		goto p
	}
	if 32767 < b {
		goto b
	}
	if v <= r<<8|b<<16|s {
		goto b
	}
g:
	P = u - 1
	if O-e != P {
		t = t + 4
		u = P
		goto o
	}
a:
	if 0 < e {
		goto q
	}
r:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = aw
c:
	z = *(*int32)(unsafe.Add(a, _consts[171]))
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ay <= 0 {
		goto s
	}
t:
	W = 2147483647
u:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aB {
		goto h
	}
	X = 1 - W
	Y = b + X
	*(*int32)(unsafe.Add(a, uint32(g+12))) = Y
	if base.B2i32(X < 0)^base.B2i32(Y < b) != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	aC = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+100)) = uint16(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aD
h:
	m.G0 = g + 16
	return
k:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if ad <= l1 {
		goto w
	}
	C = l1 - 1721424
	aE = Fn23279(m, base.F64_add(base.F64_mul(base.F64_convert_i32_s(C), float64(4)), float64(1464)), 1461, k+12)
	a = m.M
	l = base.I32_trunc_sat_f64_s(aE)
	D = l - 1
	ai = Fn23276(m, D, 4)
	a = m.M
	h = C - ai + D*-365
	n = l & 3
	if n != 0 {
		goto x
	}
	E = 23896272
y:
	if n != 0 {
		goto z
	}
	F = 1
A:
	if n != 0 {
		goto B
	}
	G = 60
C:
	if G <= h {
		goto D
	}
	H = 0
E:
	I = base.I32_div_s((h+H)*12+6, int32(367))
	o = 1
	aj = int32(*(*int16)(unsafe.Add(a, uint32(E+I<<(uint(o)%32)))))
	c = l
	p = I
	J = h - aj + o
	i = h + o
F:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if c != ak {
		q = i
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if l1 < al {
		q = i
		goto i
	}
	Z = base.I64_extend_i32_s(c) - 1
	aF = Fn23277(m, Z, 400)
	a = m.M
	aG = Fn23277(m, Z, 100)
	a = m.M
	q = i + base.I32_wrap_i64(aF-aG) + 2
i:
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+102)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = J
	K = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+105)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = q
	*(*uint8)(unsafe.Add(a, uint32(l0)+119)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+100)) = uint16(K)
	am = base.B2i32(0 < c)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = am
	if 0 < c {
		goto G
	}
	L = j - c
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	goto l
w:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	af = int32(*(*int8)(unsafe.Add(a, uint32(l0)+157)))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(l0)+156)))
	ah = int32(*(*int16)(unsafe.Add(a, uint32(l0)+158)))
	c = ae
	p = ag
	J = af
	i = ah
	goto F
x:
	E = 23896304
	goto y
z:
	F = 2
	goto A
B:
	G = 59
	goto C
D:
	H = F
	goto E
G:
	L = c
	goto H
m:
	return
b:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = ax - u
	goto c
f:
	f = S
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	f = -1
	goto c
p:
	if v != -2147483391 {
		goto g
	}
	goto b
q:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	w = au + e<<2 - 4
	x = e + 1
I:
	y = *(*int32)(unsafe.Add(a, uint32(w)))
	if y == 0 {
		goto d
	}
	if base.B2i32(-32769 < b) == 0 {
		goto J
	}
	if 32767 < b {
		goto j
	}
	if r<<8|b<<16|s < y {
		goto d
	}
j:
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = av + x - 2
	goto f
d:
	Q = 1
	R = x - Q
	if uint32(Q) < uint32(R) {
		w = w - 4
		x = R
		goto I
	}
	goto r
J:
	if y != -2147483391 {
		goto d
	}
	goto j
s:
	T = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if f < T {
		goto e
	}
	U = f - T
	az = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if az <= U {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(aA+U<<2)))
	if A == 0 {
		goto e
	}
	if A == -2147483391 {
		goto K
	}
	V = A >> 16
L:
	W = V
	goto u
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto t
K:
	V = -1
	goto L
v:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto h
}
func Fn23450(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23905648
	f = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	Fn26371(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	Fn26371(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	Fn25407(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	Fn25407(m, l)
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
	u = Fn23487(m, l0+268)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn23487(m, l0+252)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn25602(m, l0+112)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn25523(m, l0+76)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn23198(m, l0)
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
func Fn23596(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, b int32
	c = *(*int32)(unsafe.Add(a, _consts[175]))
	Fn25407(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[175])) = 0
	e = *(*int32)(unsafe.Add(a, _consts[176]))
	Fn25407(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[176])) = 0
	g = *(*int32)(unsafe.Add(a, _consts[177]))
	Fn25407(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[177])) = 0
	i = *(*int32)(unsafe.Add(a, _consts[178]))
	Fn25407(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[178])) = 0
	k = *(*int32)(unsafe.Add(a, _consts[179]))
	Fn25407(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[179])) = 0
	n = *(*int32)(unsafe.Add(a, _consts[180]))
	Fn25407(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[180])) = 0
	p = *(*int32)(unsafe.Add(a, _consts[181]))
	Fn25407(m, p)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = 0
		*(*int32)(unsafe.Add(a, _consts[182])) = b
		*(*int32)(unsafe.Add(a, _consts[181])) = b
		*(*int32)(unsafe.Add(a, _consts[183])) = b
		return 1
	}
a:
	return 0
}
func Fn23616(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var f, n, c int64
	var o, b, p, q, r, s, t, g, h, i, d, j, u, k, v, w int32
	var e, l, x, y, z int32
	f = 0
	o = m.G0
	b = o + -64
	m.G0 = b
	Fn23611(m, b, l0, l1)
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
	Fn24872(m, s)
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
	Fn24872(m, k)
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
	Fn25407(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn23621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var L, b, N, O, P, Q, R, S, T, U, V, W, X, Y, c, w int32
	var x, y, z, e, A, g, h, B, i, Z, aa, C, j, D, k, l int32
	var E, ab, n, o, p, f, q, ac, ad, F, G, r, s, t, u, H int32
	var v, I, ae, J, af, ag, K, d, ah, ai, aj, ak, al, am, an, ao int32
	var ap int32
	_ = S
	L = m.G0
	b = L - 32
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < N {
		goto b
	}
	O = Fn27955(m, l1)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = Fn23622(m, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn25397(m, Q, l1, O, l4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < U {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+44))
	m.T0[W].(func(*base.Module, int32, int32, int32))(m, b+8, l2, l4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < Y {
		goto b
	}
	c = b + 8
	w = 8469220
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if E <= 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = E
	p = x
g:
	f = int32(uint32(o+p) >> 1)
	q = *(*int32)(unsafe.Add(a, uint32(ab+f<<2)))
	if 0 <= q {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+12))
	F = ad + q&2147483647
i:
	G = Fn27948(m, w, F)
	a = m.M
	if G < 0 {
		goto j
	}
	if G == 0 {
		t = f
		u = n
		goto d
	}
	r = o
	s = f + 1
k:
	if s < r {
		o = r
		p = s
		goto g
	}
	d = 0
c:
	if d == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+4, l4)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	am = Fn23622(m, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn25404(m, am, aj, ao, l4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
d:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H != 0 {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(af+t<<2)))
	K = ag
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = K
	d = 1
	goto c
e:
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z <= 0 {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	A = *(*int32)(unsafe.Add(a, uint32(e)+20))
	g = z
	h = x
p:
	B = g + h
	i = int32(*(*uint16)(unsafe.Add(a, uint32(y+B&-2))))
	if i < A {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = aa + i + (0 - A)
r:
	j = int32(uint32(B) >> 1)
	D = Fn27948(m, w, C)
	a = m.M
	if D < 0 {
		goto s
	}
	if D == 0 {
		t = j
		u = e
		goto d
	}
	k = g
	l = j + 1
t:
	if l < k {
		g = k
		h = l
		goto p
	}
	d = 0
	goto c
o:
	d = 0
	goto c
q:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = Z + i
	goto r
s:
	k = j
	l = h
	goto t
f:
	d = 0
	goto c
h:
	ac = *(*int32)(unsafe.Add(a, uint32(n)+4))
	F = ac + q
	goto i
j:
	r = f
	s = p
	goto k
m:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(H+t<<1))))
	I = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if I <= v {
		goto u
	}
	J = v
v:
	K = J | 1610612736
	goto n
u:
	ae = *(*int32)(unsafe.Add(a, uint32(u)+28))
	J = ae + (v - I)
	goto v
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	goto b
}
func Fn23678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	aJ = Fn27948(m, l2, aI)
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
	aY = Fn27948(m, F, aX)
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
	bT = Fn27948(m, bS, 8776892)
	a = m.M
	if bT == 0 {
		goto g
	}
	a3 = 8776892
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
	bd = Fn27948(m, a3, bc)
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
	bi = 9005075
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
	bs = Fn27948(m, bi, br)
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
	aG = Fn27948(m, l2, aF)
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
	aV = Fn27948(m, F, aU)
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
	ba = Fn27948(m, a3, a9)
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
	bp = Fn27948(m, bi, bo)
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
func Fn23721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, o, g, p, h, q, i, e, r, f, j, k, s, l, t int32
	var u, n, v, w, x, y, z, d int32
	c = 0
	b = Fn12103(m, l1, 23910664, 23910748, c)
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
	v = Fn27942(m, n, l, e<<1)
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
func Fn23782(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, n, b, o, p, c, e, q, i, r, s, t, f, u, j, v int32
	var w, x, k, y, d, g, z, l, A, B, C, D, E, F int32
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	switch p {
	case 0, 3:
		goto h
	case 1, 4:
		goto i
	case 2:
		i = h
		goto f
	case 5, 6:
		goto j
	case 7, 8:
		goto k
	default:
	}
a:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	f = l0 + 264
	Fn23820(m, o, 1, i, r, s, t, 0, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	j = l0 + 8
	v = Fn23495(m, f, j, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	switch y {
	case 0, 3:
		goto m
	case 1, 4:
		goto n
	case 2:
		l = k
		goto g
	case 5, 6:
		goto o
	case 7, 8:
		goto p
	default:
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto l
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e+c))))
	i = q
	goto f
k:
	if 4 <= uint32(c) {
		goto a
	}
	e = 23912432
	goto d
j:
	if 4 <= uint32(c) {
		goto a
	}
	e = 23912428
	goto d
i:
	if 4 <= uint32(c) {
		goto a
	}
	e = 23912424
	goto d
h:
	if 4 <= uint32(c) {
		goto a
	}
	e = 23912420
	goto d
b:
	return 0
q:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	Fn23820(m, x, k, l, A, B, C, 0, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = Fn23495(m, f, j, b+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	m.G0 = b + 16
	return E + v
g:
	goto q
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g+d))))
	l = z
	goto g
p:
	if 4 <= uint32(d) {
		goto c
	}
	g = 23912432
	goto e
o:
	if 4 <= uint32(d) {
		goto c
	}
	g = 23912428
	goto e
n:
	if 4 <= uint32(d) {
		goto c
	}
	g = 23912424
	goto e
m:
	if 4 <= uint32(d) {
		goto c
	}
	g = 23912420
	goto e
}
func Fn23804(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn23828(m *base.Module, l0 int32, l1 float64) {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 23908372
	Fn23566(m, b, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	Fn23571(m, b)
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
	J = Fn23530(m, b)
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
func Fn23852(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, c, j, k, l, f, d, n, g, o, p, q, r, e, s, h int32
	var t, u, v, w, b int32
	if l0 == l1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch i - 1 {
	case 0, 1:
		goto e
	default:
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	switch f - 1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
c:
	return
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.T0[k].(func(*base.Module, int32))(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto d
	}
b:
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	goto c
g:
	e = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if s == e {
		b = e
		goto a
	}
	h = Fn25405(m, 84)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if h == 0 {
		b = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = Fn24042(m, h, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	b = v
	goto a
f:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n == d {
		b = d
		goto a
	}
	g = Fn25405(m, 2436)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if g == 0 {
		b = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = Fn23030(m, g, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	b = q
	goto a
}
func Fn23889(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, i, c, j, d, k, l, n, o, e, f, p, g, h int32
	var q int64
	b = Fn27955(m, l1)
	a = m.M
	if b <= 34 {
		goto c
	}
	c = Fn25405(m, b+12)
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
	Fn23875(m, e, l1, l0+60)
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
	Fn25407(m, d)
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
func Fn23981(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c, i, j, k, f, l, n, o, g, p, q, r, h int32
	var s, t, u, v, w, x, y int32
	_, _ = v, x
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23916948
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
	v = Fn26647(m, l0+76)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn26647(m, l0+12)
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
	Fn24872(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto d
j:
	c = e<<6 + b + -64
l:
	i = Fn26647(m, c)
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
	l = Fn26540(m, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn24872(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto f
g:
	p = Fn26540(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn24872(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto h
i:
	s = Fn26540(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn24872(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24169(m *base.Module, l0 int32, l1 int64) int32 {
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
func Fn24273(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var b, f, g, c float64
	var d, e, h, i, j int32
	var k, l, n, o int64
	switch l1 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	default:
	case 6:
		goto g
	case 7:
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return c
i:
	o = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	g = Fn27848(m, float64(10), base.F64_convert_i32_s(e))
	a = m.M
	c = base.F64_convert_i64_s(base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(g, base.F64_convert_i64_s(o)))))
	goto a
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	return base.F64_convert_i32_s(j)
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	return base.F64_convert_i32_s(i)
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	return base.F64_convert_i32_s(h)
e:
	n = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	return base.F64_convert_i64_s(n)
d:
	l = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	return base.F64_convert_i64_s(l)
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if e != 0 {
		goto i
	}
	k = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	return base.F64_convert_i64_s(k)
b:
	b = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if d == 0 {
		c = b
		goto a
	}
	f = Fn27848(m, float64(10), base.F64_convert_i32_s(d))
	a = m.M
	return base.F64_mul(f, b)
}
func Fn24363(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, i, j, c, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C int32
	_, _, _, _, _, _, _ = o, q, s, u, w, y, A
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23932540
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn26972(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	if b != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	if c != 0 {
		goto f
	}
b:
	o = Fn26540(m, l0+456)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn26540(m, l0+304)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn26647(m, l0+236)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn26540(m, l0+84)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn27000(m, l0+60)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn27031(m, l0+40)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn27022(m, l0+20)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = m.G0
	m.G0 = C + 32
	return l0
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.T0[i].(func(*base.Module, int32))(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto e
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.T0[l].(func(*base.Module, int32))(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	o = Fn24381(m, n, l1, l2, b)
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
	Fn24368(m, u, l1, l2, f, l6)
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
func Fn24512(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, d, l, n, e, f, g, o, p, b, q, r, h, c int32
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < i {
		c = -1
		goto b
	}
	switch l1 {
	case 0:
		b = 2048
		goto a
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		c = 16
		goto b
	case 7:
		goto h
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return -1
b:
	return c
a:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if r&b != 0 {
		goto i
	}
	h = 16
j:
	c = h
	goto b
e:
	b = 1024
	goto a
h:
	b = 2
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	return p >> 12
f:
	b = 1
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	e = n & 768
	if e == 512 {
		goto k
	}
	f = 25
l:
	if e != 0 {
		goto m
	}
	g = 16
n:
	return g
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if k&12 != 0 {
		goto o
	}
	d = 21
p:
	return d
o:
	d = 20
	goto p
k:
	f = 24
	goto l
m:
	g = f
	goto n
i:
	h = 17
	goto j
}
func Fn24557(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, c, n, o, p, d, q, r, s, f, e int32
	var t, u, v, w, x, y, z int32
	var g int64
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23935296
	b = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if b != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if c != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if d != 0 {
		goto h
	}
i:
	f = l0 + 120
	e = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if e != 0 {
		goto j
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = g
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+116)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = g
	x = Fn24694(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = m.G0
	m.G0 = z + 32
	return x
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.T0[k].(func(*base.Module, int32))(m, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto e
	}
a:
	return 0
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.T0[o].(func(*base.Module, int32))(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto g
h:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.T0[r].(func(*base.Module, int32))(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto i
j:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.T0[u].(func(*base.Module, int32))(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24621(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, i, j, d, k, l, n, o, p, q, r, s, t int32
	var u, c, v, w, x, y, e int32
	b = Fn23918(m, l0, l1)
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
	d = Fn12103(m, b, 23915624, 23892336, 0)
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
	c = Fn25405(m, 20)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 23915452
	return c
}
func Fn24649(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, h, a, i, j, k, c, e, f, l, g, n, o, p, q, r int32
	var s int64
	_ = q
	d = 0
	h = m.G0
	a = h - 80
	m.G0 = a
	i = 23935488
	j = 2
	*(*uint16)(unsafe.Add(b, uint32(a)+12)) = uint16(j)
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 24307284
	k = int32(*(*uint16)(unsafe.Add(b, _consts[184])))
	if k != 0 {
		goto b
	}
	g = d
c:
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = i
	s = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a))) = s
	Fn26687(m, a+8, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+320))
	Fn24647(m, l0+92, l1, a+8, o+352, l2)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn26647(m, a+8)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.G0 = a + 80
	return l1
b:
	c = 23935490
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
func Fn24844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, l, d, n, e, o, p int32
	f = m.G0
	b = f - 16
	m.G0 = b
	Fn26629(m, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(h) < 32 {
		goto a
	}
	Fn26494(m, 25705164)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	c = Fn24834(m, l0, l1, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, _consts[185]))
	Fn27779(m, l)
	a = m.M
	if c == 0 {
		goto a
	}
	if 0 < k {
		goto a
	}
	if base.I32_popcnt(l2) != 1 {
		goto a
	}
	d = base.I32_ctz(l2)
	if 6 < uint32(d) {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[186]))))
	e = *(*int32)(unsafe.Add(a, uint32(c+n<<2)))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	Fn26639(m, l3, 1, b+8, -1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
a:
	m.G0 = b + 16
	return l3
b:
	return 0
}
func Fn24845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, l, d, n, e, o, p int32
	f = m.G0
	b = f - 16
	m.G0 = b
	Fn26629(m, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(h) < 32 {
		goto a
	}
	Fn26494(m, 25705164)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	c = Fn24833(m, l0, l1, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, _consts[185]))
	Fn27779(m, l)
	a = m.M
	if c == 0 {
		goto a
	}
	if 0 < k {
		goto a
	}
	if base.I32_popcnt(l2) != 1 {
		goto a
	}
	d = base.I32_ctz(l2)
	if 6 < uint32(d) {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[186]))))
	e = *(*int32)(unsafe.Add(a, uint32(c+n<<2)))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	Fn26639(m, l3, 1, b+8, -1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
a:
	m.G0 = b + 16
	return l3
b:
	return 0
}
func Fn24849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, c, i, j, k, d, l, e, n, b, o, p, f, g, q, r int32
	var s, t int32
	Fn26494(m, 25705088)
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
	k = *(*int32)(unsafe.Add(a, _consts[187]))
	Fn27779(m, k)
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
	Fn24819(m, c, l4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto d
e:
	Fn24821(m, c, d, l2, l3, l3, l1, l4)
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
func Fn24852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, g, h, i, d, b, f, c, j, k, l, n, o, p int32
	e = 0
	g = *(*int32)(unsafe.Add(a, uint32(l4)))
	if e < g {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if h != 0 {
		goto a
	}
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(i)
	d = l0
	b = e
c:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto d
	}
	if 5 < uint32(b) {
		goto a
	}
e:
	d = d + 4
	b = b + 1
	goto c
a:
	return
d:
	c = Fn25405(m, 12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	Fn24817(m, l3, f, c, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	Fn25407(m, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if 0 < o {
		goto a
	}
	if uint32(b) < 6 {
		goto e
	}
	goto a
b:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	Fn25407(m, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	return
}
func Fn24907(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, e, j, k, l, n, o, p, q, r, s, t, u, b, v, w int32
	var x, c, f, d, g, h int32
	var y, z float64
	if l0 == l1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = 4
	j = *(*int32)(unsafe.Add(a, uint32(i-e)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l-e)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if k != o {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if p != q {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if r != s {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if t != u {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if b != v {
		goto a
	}
	if b <= 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	c = x
	f = b
	d = w
d:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_ne(y, z) != 0 {
		goto a
	}
	g = 8
	h = f - 1
	if h != 0 {
		c = c + g
		f = h
		d = d + g
		goto d
	}
	return 1
b:
	return 1
a:
	return 0
c:
	return 1
}
func Fn25193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn25199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, Q, c, q, b, d, e, R, r, s, S, t, f, u, v, k int32
	var w, x, y, z, l, A, B, C, T, D, n, E, g, h, U, F int32
	var G, V, H, i, I, J, o, K, L, N, O, p, P, W int32
	j = 0
	Q = m.G0
	c = Q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l3
	q = l3 - 15
	if j < q {
		b = q
	} else {
		b = j
	}
	d = l3 - b
	e = l0 + 72
	R = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if r&2 != 0 {
		s = l2 + 6
	} else {
		s = R
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	t = base.I32_extend16_s(r)
	if t < 0 {
		f = S
	} else {
		f = t >> 5
	}
	if b < f {
		u = b
	} else {
		u = f
	}
	v = 0
	if v <= b {
		k = u
	} else {
		k = v
	}
	w = s + k<<1
	if e == w {
	} else {
		x = f - k
		if d < x {
			y = d
		} else {
			y = x
		}
		z = 0
		if z <= d {
			l = y
		} else {
			l = z
		}
		if l <= 0 {
		} else {
			A = l << 1
			if A == 0 {
			} else {
				base.MemoryCopy(m, e, w, A)
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	B = 0
	*(*uint16)(unsafe.Add(a, uint32(e+d<<1))) = uint16(B)
	C = l3 + 15
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if D < B {
		n = T
	} else {
		n = D >> 5
	}
	if C < n {
		E = C
	} else {
		E = n
	}
	g = E - l3
	h = l0 + 104
	U = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if F&2 != 0 {
		G = l2 + 6
	} else {
		G = U
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	H = base.I32_extend16_s(F)
	if H < 0 {
		i = V
	} else {
		i = H >> 5
	}
	if l3 < i {
		I = l3
	} else {
		I = i
	}
	J = 0
	if J <= l3 {
		o = I
	} else {
		o = J
	}
	K = G + o<<1
	if h == K {
	} else {
		L = i - o
		if g < L {
			N = g
		} else {
			N = L
		}
		O = 0
		if O <= g {
			p = N
		} else {
			p = O
		}
		if p <= 0 {
		} else {
			P = p << 1
			if P == 0 {
			} else {
				base.MemoryCopy(m, h, K, P)
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l4))) = l1
	W = 0
	*(*uint16)(unsafe.Add(a, uint32(h+g<<1))) = uint16(W)
	m.G0 = c + 16
	return l3
}
func Fn25221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, c, h, i, d, e, j, k, l, n, o, p, q, r int32
	_, _ = o, q
	f = m.G0
	b = f - 144
	m.G0 = b
	g = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 24307284
	c = Fn26640(m, b+16, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if d < 0 {
		goto b
	}
	e = d >> 5
c:
	if e == 0 {
		goto d
	}
e:
	Fn25097(m, l1, l2, l3, b+80)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn25219(m, l0, b+80, c, l2, l3, l4, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn26647(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn26647(m, b+80)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = b + 144
		return
	}
a:
	return
b:
	e = i
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23944804
	Fn26639(m, c, 1, b+12, 3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	goto e
}
func Fn25403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, l, D, c, E, F, b, e, d, r, G, s, f, H, n, I int32
	var J, K, L, N, o, g, O, t, u, v, w, x, h, i, y, j int32
	var P, z, k, Q, A, p, B, R, C, S, T int32
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	l = base.I32_extend16_s(q)
	if q&17 != 0 {
		c = 0
		goto a
	}
	if l&2 != 0 {
		c = l1 + 6
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = D
a:
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < E {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l < 0 {
		goto f
	}
	b = l >> 5
g:
	e = c
	d = b
h:
	if d < 0 {
		goto i
	}
	if d == 0 {
		goto j
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	s = d - 1
	f = G
k:
	if uint32(f) <= 127 {
		goto l
	}
m:
	n = 0
c:
	if n == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	J = Fn25396(m, l0, b+I+1, 0, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto o
	}
	if J == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = L + N
	if b <= 0 {
		goto d
	}
	if b&1 != 0 {
		goto p
	}
	v = c
	w = o
	x = b
q:
	if b == 1 {
		goto d
	}
	h = v
	i = w
	y = x + 2
r:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(j) <= 127 {
		goto s
	}
t:
	z = 0
u:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(z)
	k = int32(*(*uint16)(unsafe.Add(a, uint32(h+2))))
	if uint32(k) <= 127 {
		goto v
	}
e:
	A = 0
w:
	*(*uint8)(unsafe.Add(a, uint32(i+1))) = uint8(A)
	p = 2
	B = y - p
	if p < B {
		h = h + 4
		i = i + p
		y = B
		goto r
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	C = R + b
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = C
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(S+C))) = uint8(T)
b:
	return l0
f:
	b = F
	goto g
i:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if r != 0 {
		s = d
		f = r
		goto k
	}
	n = 1
	goto c
j:
	n = 1
	goto c
l:
	H = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>3)&8188)+uint32(_consts[189])))
	if int32(uint32(H)>>(uint(f)%32))&1 != 0 {
		e = e + 2
		d = s
		goto h
	}
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 26
	return l0
o:
	return 0
p:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if uint32(g) <= 127 {
		goto x
	}
y:
	t = 0
z:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(t)
	u = 1
	v = c + 2
	w = o + u
	x = b - u
	goto q
x:
	O = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>3)&8188)+uint32(_consts[189])))
	if int32(uint32(O)>>(uint(g)%32))&1 != 0 {
		t = g
		goto z
	}
	goto y
s:
	P = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>3)&8188)+uint32(_consts[189])))
	if int32(uint32(P)>>(uint(j)%32))&1 != 0 {
		z = j
		goto u
	}
	goto t
v:
	Q = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>3)&8188)+uint32(_consts[189])))
	if int32(uint32(Q)>>(uint(k)%32))&1 != 0 {
		A = k
		goto w
	}
	goto e
	goto e
}
func Fn25481(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, h, i, j, c, k, l, n, o, p, d int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < f {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[190]))
	if g == 2 {
		goto c
	}
	h = Fn26496(m, 25705812)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	Fn26125(m, 12, 17496)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = Fn26805(m, 0, 8418409, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23949744
	Fn26790(m, c, 9355702, b+12, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[191])) = o
	Fn26497(m, 25705812)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	d = *(*int32)(unsafe.Add(a, _consts[191]))
	if d <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	goto b
a:
	return
e:
	Fn26767(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn25494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
		g = 9355702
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
	s = Fn25586(m, p, h, l1, l2, l3, b+72, b+76)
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
	y = Fn26644(m, l4, j, l, s, 0, i)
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
	f = 9355702
m:
	h = f
	goto c
l:
	f = e
	goto m
a:
	return
d:
	n = Fn26638(m, b+8, l3, -1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn26641(m, l4, n, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn26647(m, n)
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
func Fn25496(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C int32
	_, _, _, _, _, _, _, _, _, _ = h, j, l, o, q, s, u, w, y, A
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23950032
	b = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if b != 0 {
		goto c
	}
d:
	h = Fn26647(m, l0+528)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn26647(m, l0+464)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn26647(m, l0+400)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn26647(m, l0+336)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn25953(m, l0+260)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn25953(m, l0+192)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn25953(m, l0+124)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn25523(m, l0+88)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn25523(m, l0+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn25523(m, l0+4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = m.G0
	m.G0 = C + 32
	return l0
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto d
	}
a:
	return 0
}
func Fn25627(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, b, i, j, k, l, n, o, e, p, q, r, f, g, s int32
	var t, u, v, d int32
	c = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	i = *(*int32)(unsafe.Add(a, _consts[192]))
	if i == 2 {
		goto b
	}
	j = Fn26496(m, 25706084)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	l = Fn25621(m, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[194])) = l
	Fn26125(m, 15, 17544)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[193])) = e
	Fn26497(m, 25706084)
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
	g = *(*int32)(unsafe.Add(a, _consts[194]))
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
	q = *(*int32)(unsafe.Add(a, _consts[193]))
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
func Fn25725(m *base.Module) int32 {
	a := m.M
	var aa, ab, ac, ad, g, h, B, o, ae, p, C, q, r, af, D, ag int32
	var E, f, i, ah, b, ai, c, aj, ak, F, G, H, s, I, J, K int32
	var t, L, u, N, v, O, P, d, e, j, Q, R, S, w, T, U int32
	var x, k, V, y, l, n, z, W, X, Y, Z, A, al, am, an, ao int32
	var ap int32
	aa = *(*int32)(unsafe.Add(a, _consts[195]))
	if aa == 2 {
		goto e
	}
	ab = Fn26496(m, 25706124)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, _consts[196]))
	if ad != 0 {
		goto f
	}
	g = 9132111
	h = 0
	Fn27733(m)
	a = m.M
	B = Fn27947(m, g, 61)
	a = m.M
	if g == B {
		goto i
	}
	o = B - g
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[197]))))
	if ae != 0 {
		f = h
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[131]))
	if p == 0 {
		f = h
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if C == 0 {
		f = h
		goto c
	}
	q = C
	r = p + 4
j:
	af = Fn27958(m, g, q, o)
	a = m.M
	if af == 0 {
		goto k
	}
l:
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if E != 0 {
		q = E
		r = r + 4
		goto j
	}
	f = h
c:
	i = f
m:
	if i != 0 {
		goto n
	}
o:
	b = 8429836
p:
	ai = Fn27955(m, b)
	a = m.M
	c = Fn25405(m, ai+2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	if (b^c)&3 != 0 {
		goto q
	}
	if b&3 == 0 {
		d = b
		e = c
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(F)
	if F == 0 {
		goto b
	}
	G = 1
	H = c + G
	s = b + G
	if s&3 == 0 {
		goto r
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(I)
	if I == 0 {
		goto b
	}
	J = 2
	K = c + J
	t = b + J
	if t&3 == 0 {
		goto s
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(L)
	if L == 0 {
		goto b
	}
	u = 3
	N = c + u
	v = b + u
	if v&u == 0 {
		goto t
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(O)
	if O == 0 {
		goto b
	}
	P = 4
	d = b + P
	e = c + P
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = -2139062144
	if (16843008-j|j)&Q != Q {
		y = d
		l = j
		n = e
		goto g
	}
	R = d
	S = j
	w = e
u:
	*(*int32)(unsafe.Add(a, uint32(w))) = S
	T = 4
	U = w + T
	x = R + T
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	V = -2139062144
	if (16843008-k|k)&V == V {
		R = x
		S = k
		w = U
		goto u
	}
	y = x
	l = k
	n = U
g:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(l)
	if l&255 == 0 {
		goto b
	}
	z = y + 1
	W = n
v:
	X = 1
	Y = W + X
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(Z)
	if Z != 0 {
		z = z + X
		W = Y
		goto v
	}
b:
	A = *(*int32)(unsafe.Add(a, _consts[196]))
	if A == 0 {
		goto h
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if al == 0 {
		goto h
	}
	Fn25407(m, A)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, _consts[196])) = c
	Fn26125(m, 24, 17610)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
	Fn26497(m, 25706124)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	ap = *(*int32)(unsafe.Add(a, _consts[196]))
	return ap
a:
	return 0
i:
	i = 0
	goto m
w:
	f = D + 1
	goto c
k:
	D = q + o
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ag == 61 {
		goto w
	}
	goto l
n:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ah != 0 {
		b = i
		goto p
	}
	goto o
q:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	y = b
	l = ak
	n = c
	goto g
r:
	d = s
	e = H
	goto d
s:
	d = t
	e = K
	goto d
t:
	d = v
	e = N
	goto d
}
func Fn25792(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, e, i, j, k, c, d, f, l, n, o, p, q, r, s int32
	var t, u int32
	var g int64
	_, _, _ = n, p, t
	h = m.G0
	b = h - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if e == l0+264 {
		goto b
	}
	if e == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.T0[j].(func(*base.Module, int32))(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = l1
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	*(*uint16)(unsafe.Add(a, uint32(d)+536)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = g
	Fn21791(m, f+4)
	a = m.M
	if l1 != 0 {
		goto d
	}
c:
	n = Fn26930(m, l0+112, 0, 0, b+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+40))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
f:
	p = Fn26931(m, l0+112, l1, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l == 0 {
		goto f
	}
	goto c
	goto c
}
func Fn25841(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j int64
	var k, l, n, f, o, p, q, r, g, s, b, c, t, d, u, v int32
	var w, e, x, h, i, y int32
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < n {
		goto a
	}
	f = Fn25405(m, 24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if f == 0 {
		goto d
	}
	p = Fn26996(m, f, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < r {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if s <= 0 {
		goto a
	}
	b = 0
	c = g
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = 0
	if b < d {
		e = d
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u <= b {
		e = d
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v+b<<2)))
	e = w
c:
	Fn27004(m, t, e, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	h = b + 1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if h < y {
		b = h
		c = i
		goto e
	}
a:
	return l0
b:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	return l0
}
func Fn25886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	F = Fn26647(m, b)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		e = D
		goto c
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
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
	w = Fn26647(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, f, g, h, c, i, j, e, b, k, l, n, o, p, q, r int32
	var s, t, u, v int32
	_, _ = f, p
	if l1 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < h {
		goto b
	}
	c = Fn26368(m, 17784, 17785, 0, l2<<1, l3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < j {
		goto b
	}
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 15796
b:
	e = 0
	b = Fn25976(m, l0, e, l2, e, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l <= 0 {
		goto f
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn26371(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	return
d:
	d = 0
	f = Fn25975(m, l0, d, l2, d)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto b
f:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, b, -1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	m.T0[s].(func(*base.Module, int32, int32))(m, b, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn26009(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, h, b, d, i int32
	if uint32(l0) <= 55295 {
		e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[198]))))
		b = l0&31 + e<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[198]))))
			b = l0&31 + f<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 3796
			} else {
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[199]))))
				h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+g<<1)+uint32(_consts[198]))))
				b = l0&31 + h<<2
			}
		}
	}
	d = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b<<(uint(d)%32))+uint32(_consts[198]))))
	return int32(uint32(i)>>12) & d
}
func Fn26011(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g, b, h int32
	if uint32(l0) <= 55295 {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[198]))))
		b = l0&31 + d<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[198]))))
			b = l0&31 + e<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 3796
			} else {
				f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[199]))))
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[198]))))
				b = l0&31 + g<<2
			}
		}
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[198]))))
	return int32(uint32(h)>>5) & 7
}
func Fn26044(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g, b, h int32
	if uint32(l0) <= 55295 {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[200]))))
		b = l0&31 + d<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[200]))))
			b = l0&31 + e<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 4756
			} else {
				f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[201]))))
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[200]))))
				b = l0&31 + g<<2
			}
		}
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[200]))))
	return base.B2i32(h&31 == 2)
}
func Fn26045(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g, b, h int32
	if uint32(l0) <= 55295 {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[200]))))
		b = l0&31 + d<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[200]))))
			b = l0&31 + e<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 4756
			} else {
				f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[201]))))
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[200]))))
				b = l0&31 + g<<2
			}
		}
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[200]))))
	return base.B2i32(h&31 == 9)
}
func Fn26049(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, h, b, d, i int32
	if uint32(l0) <= 55295 {
		e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[200]))))
		b = l0&31 + e<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[200]))))
			b = l0&31 + f<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 4756
			} else {
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[201]))))
				h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+g<<1)+uint32(_consts[200]))))
				b = l0&31 + h<<2
			}
		}
	}
	d = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b<<(uint(d)%32))+uint32(_consts[200]))))
	return int32(base.Ui32(int32(28672))>>(uint(i)%32)) & d
}
func Fn26176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, g, b, c, h, i, d, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = 4
c:
	c = *(*int32)(unsafe.Add(a, uint32(b+g)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+200)))
	Fn26284(m, c, l1, l2, base.B2i32(h == 219), l3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = b + 4
	if d != 80 {
		b = d
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[k].(func(*base.Module, int32, int32))(m, j, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[o].(func(*base.Module, int32, int32))(m, n, 9)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[r].(func(*base.Module, int32, int32))(m, q, 10)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.T0[u].(func(*base.Module, int32, int32, int32))(m, t, 32, 127)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.T0[x].(func(*base.Module, int32, int32, int32))(m, w, 160, 255)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = m.G0
	m.G0 = z + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn26345(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, i, b, j, c, k, l, d, n, o, e, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < f {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[203]))
	if g == 2 {
		goto c
	}
	h = Fn26496(m, 25707372)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	b = Fn26366(m, 15808, 15809, 0, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[202])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c <= 0 {
		goto d
	}
	d = c
e:
	*(*int32)(unsafe.Add(a, _consts[204])) = d
	Fn26497(m, 25707372)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[202]))
	return o
b:
	p = *(*int32)(unsafe.Add(a, _consts[202]))
	return p
c:
	e = *(*int32)(unsafe.Add(a, _consts[204]))
	if e <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	goto b
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18017
	Fn26125(m, 23, 18016)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = l
	goto e
}
func Fn26415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, g, h, b, i, j, d, e, f int32
	c = l2
	if l1 == 0 {
		goto b
	}
	if l0 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g <= 0 {
		goto d
	}
b:
	if c == 0 {
		goto c
	}
	Fn25407(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return
c:
	return
d:
	b = Fn25405(m, 16)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == d {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	goto c
a:
	return
e:
	if c != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	return
h:
	Fn25407(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto g
}
func Fn26425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, n, b, o, p, c, f, i, q, r, s, d, t, u, j, v int32
	var k, l, g, h int32
	var w int64
	e = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	if e < o {
		h = e
		goto b
	}
	if l1 != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	h = e
b:
	m.G0 = b + 48
	return h
f:
	c = b + 16
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23948636
	if f < l3 {
		goto g
	}
	i = f
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	q = Fn27955(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	w = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn26426(m, l0, b+8, c, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < s {
		g = e
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if t != 0 {
		goto j
	}
	if l4 == 0 {
		goto a
	}
	if d < 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < u {
		goto a
	}
	if d < l3 {
		goto k
	}
	if l3 == d {
		goto l
	}
	k = 15
m:
	l = k
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l
a:
	g = d
c:
	h = g
	goto b
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if p != 0 {
		goto f
	}
	goto e
g:
	i = l3
	goto h
i:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 15
	g = d
	goto c
k:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+d))) = uint8(j)
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	if v == -124 {
		l = j
		goto n
	}
	goto a
l:
	k = -124
	goto m
}
func Fn26438(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 23948564
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < A {
		goto b
	}
	if l1 == 0 {
		goto e
	}
	b = l1
f:
	D = Fn27955(m, b)
	a = m.M
	n = Fn27943(m, b, 95, D+1)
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
	k = 9004823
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
	B = Fn25518(m)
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
func Fn26566(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, s, t, d, i, j, u, e, f, v, g, b, k, c, h int32
	var l, w, x, y, n, z, A, o, B, p, C, D int32
	_ = C
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if q|r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if s&1 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if d < 0 {
		goto e
	}
	i = d >> 5
f:
	switch i - 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l != 0 {
		goto j
	}
k:
	Fn26561(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if n == 0 {
		goto a
	}
	Fn25407(m, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	return
a:
	return
d:
	C = Fn26533(m, l0, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
g:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if d&2 != 0 {
		goto l
	}
	o = A
m:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	p = B
	goto d
h:
	j = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if e < j {
		goto n
	}
	f = e >> 5
o:
	if uint32(f) <= uint32(j) {
		c = 65535
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e&2 != 0 {
		goto p
	}
	g = v
q:
	b = int32(*(*uint16)(unsafe.Add(a, uint32(g+0))))
	if b&63488 != 55296 {
		c = b
		goto c
	}
	if b&1024 == 0 {
		goto r
	}
	c = b
c:
	h = c
s:
	if 65535 < h {
		p = h
		goto d
	}
	goto i
e:
	i = t
	goto f
n:
	f = u
	goto o
p:
	g = l1 + 6
	goto q
r:
	if 1 == f {
		c = b
		goto c
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(g+2))))
	if k&64512 != 56320 {
		c = b
		goto c
	}
	h = b<<10 + k - 56613888
	goto s
j:
	w = Fn27013(m, l, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if 0 <= w {
		goto a
	}
	goto k
b:
	return
l:
	o = l1 + 6
	goto m
}
func Fn26670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, L, c, r, N, l, d, s, t, n, u, v, w, b, O, x int32
	var o, e, P, y, z, A, B, C, f, g, D, h, Q, E, i, R int32
	var F, p, G, H, j, S, I, T, J, K, q int32
	k = 0
	L = m.G0
	c = L - 16
	m.G0 = c
	if l4 < k {
		q = k
		goto b
	}
	if l4 != 0 {
		goto d
	}
	r = 1
e:
	if r == 0 {
		q = k
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if l < 0 {
		goto f
	}
	d = l >> 5
g:
	if l1 < d {
		goto h
	}
	s = d
i:
	t = 0
	if t <= l1 {
		goto j
	}
	n = t
k:
	u = d - n
	if l2 < u {
		goto l
	}
	v = u
m:
	w = 0
	if w <= l2 {
		goto n
	}
	b = w
o:
	if b <= l4 {
		goto p
	}
q:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	j = c + 12
	if j == H {
		goto a
	}
	if b < 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < S {
		goto a
	}
	if b < l4 {
		goto r
	}
	if l4 == b {
		goto s
	}
	J = 15
t:
	K = J
u:
	*(*int32)(unsafe.Add(a, uint32(j))) = K
a:
	q = b
b:
	m.G0 = c + 16
	return q
d:
	r = l3
	goto e
f:
	d = N
	goto g
h:
	s = l1
	goto i
j:
	n = s
	goto k
l:
	v = l2
	goto m
n:
	b = v
	goto o
p:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l&2 != 0 {
		goto v
	}
	x = O
w:
	o = n<<1 + x
	if b <= 0 {
		goto c
	}
	if b&1 != 0 {
		goto x
	}
	A = o
	B = l3
	C = b
y:
	if b == 1 {
		goto c
	}
	f = A
	g = B
	D = C + 2
z:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(h) <= 127 {
		goto A
	}
B:
	E = 0
C:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(E)
	i = int32(*(*uint16)(unsafe.Add(a, uint32(f+2))))
	if uint32(i) <= 127 {
		goto D
	}
E:
	F = 0
F:
	*(*uint8)(unsafe.Add(a, uint32(g+1))) = uint8(F)
	p = 2
	G = D - p
	if p < G {
		f = f + 4
		g = g + p
		D = G
		goto z
	}
c:
	goto q
v:
	x = l0 + 6
	goto w
x:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if uint32(e) <= 127 {
		goto G
	}
H:
	y = 0
I:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(y)
	z = 1
	A = o + 2
	B = l3 + z
	C = b - z
	goto y
G:
	P = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>3)&8188)+uint32(_consts[189])))
	if int32(uint32(P)>>(uint(e)%32))&1 != 0 {
		y = e
		goto I
	}
	goto H
A:
	Q = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>3)&8188)+uint32(_consts[189])))
	if int32(uint32(Q)>>(uint(h)%32))&1 != 0 {
		E = h
		goto C
	}
	goto B
D:
	R = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>3)&8188)+uint32(_consts[189])))
	if int32(uint32(R)>>(uint(i)%32))&1 != 0 {
		F = i
		goto F
	}
	goto E
r:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+b))) = uint8(I)
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if T == -124 {
		K = I
		goto u
	}
	goto a
s:
	J = -124
	goto t
}
func Fn26675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	p = Fn26890(m, f+g<<1, n, l1+l2<<(uint(o)%32), l3)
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
func Fn26696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, f, d, l, g, b, h, i, n, o, c, p, q, j, r, s int32
	var k int32
	e = 0
	if base.B2i32(l1 <= l4)&base.B2i32(e < l1) == e {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if g < 0 {
		goto c
	}
	b = g >> 5
d:
	h = 2147483637 - b
	if h < l1 {
		goto a
	}
	if h < l2 {
		goto a
	}
	i = 0
	n = Fn26635(m, d, l1+b, l2+b, 1, i, i)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	if n == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if q&2 != 0 {
		goto f
	}
	j = p
g:
	*(*int32)(unsafe.Add(a, uint32(l5))) = j - b
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if s&2 != 0 {
		goto h
	}
	k = r
i:
	return b<<1 + k
b:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = f
	return f
a:
	*(*int32)(unsafe.Add(a, uint32(l5))) = l4
	return l3
c:
	b = l
	goto d
e:
	return 0
f:
	j = 29
	goto g
h:
	k = c + 6
	goto i
}
func Fn26698(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn26721(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, f, g, h, b, d, i int32
	if uint32(l1) <= 55295 {
		e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[198]))))
		b = l1&31 + e<<2
	} else {
		if uint32(l1) <= 65535 {
			if uint32(l1) < 56320 {
				c = 640
			} else {
				c = 0
			}
			f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+c)+uint32(_consts[198]))))
			b = l1&31 + f<<2
		} else {
			if 1114111 < uint32(l1) {
				b = 3796
			} else {
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[199]))))
				h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+g<<1)+uint32(_consts[198]))))
				b = l1&31 + h<<2
			}
		}
	}
	d = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b<<(uint(d)%32))+uint32(_consts[198]))))
	return int32(uint32(i)>>11) & d
}
func Fn26724(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, f, g, h, b, d, i int32
	if uint32(l1) <= 55295 {
		e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[198]))))
		b = l1&31 + e<<2
	} else {
		if uint32(l1) <= 65535 {
			if uint32(l1) < 56320 {
				c = 640
			} else {
				c = 0
			}
			f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+c)+uint32(_consts[198]))))
			b = l1&31 + f<<2
		} else {
			if 1114111 < uint32(l1) {
				b = 3796
			} else {
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[199]))))
				h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+g<<1)+uint32(_consts[198]))))
				b = l1&31 + h<<2
			}
		}
	}
	d = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b<<(uint(d)%32))+uint32(_consts[198]))))
	return int32(uint32(i)>>10) & d
}
func Fn26730(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, f, g, h, b, d, i int32
	if uint32(l1) <= 55295 {
		e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[200]))))
		b = l1&31 + e<<2
	} else {
		if uint32(l1) <= 65535 {
			if uint32(l1) < 56320 {
				c = 640
			} else {
				c = 0
			}
			f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+c)+uint32(_consts[200]))))
			b = l1&31 + f<<2
		} else {
			if 1114111 < uint32(l1) {
				b = 4756
			} else {
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[201]))))
				h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+g<<1)+uint32(_consts[200]))))
				b = l1&31 + h<<2
			}
		}
	}
	d = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b<<(uint(d)%32))+uint32(_consts[200]))))
	return int32(base.Ui32(int32(-323586))>>(uint(i)%32)) & d
}
func Fn26769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, L, N, O, i, P, s, Q, d, b, aD, aE, R, S, t, T int32
	var U, u, V, W, X, v, Y, e, g, j, Z, aa, ab, w, ac, ad int32
	var x, k, ae, y, l, n, z, af, ag, ah, ai, A, aF, B, c, aG int32
	var aj, ak, al, C, am, an, ao, D, ap, E, aq, F, ar, as, f, h int32
	var o, at, au, av, G, aw, ax, H, p, ay, I, q, r, J, az, aA int32
	var aB, aC int32
	K = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if L != 0 {
		goto i
	}
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(N)
	O = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O
	i = O
	P = N
j:
	s = P + l2
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = s
	if s < 63 {
		B = i
		goto e
	}
	Q = s + 1
	d = l0 + 20
	if d == i {
		goto k
	}
	A = Fn25406(m, i, Q)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto f
	}
	if A == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A
	B = A
e:
	c = B + K
	if (l1^c)&3 != 0 {
		goto m
	}
	if l1&3 == 0 {
		f = l1
		h = c
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aj)
	if aj == 0 {
		goto a
	}
	ak = 1
	al = c + ak
	C = l1 + ak
	if C&3 == 0 {
		goto n
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(am)
	if am == 0 {
		goto a
	}
	an = 2
	ao = c + an
	D = l1 + an
	if D&3 == 0 {
		goto o
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(ap)
	if ap == 0 {
		goto a
	}
	E = 3
	aq = c + E
	F = l1 + E
	if F&E == 0 {
		goto p
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(ar)
	if ar == 0 {
		goto a
	}
	as = 4
	f = l1 + as
	h = c + as
c:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	at = -2139062144
	if (16843008-o|o)&at != at {
		I = f
		q = o
		r = h
		goto g
	}
	au = f
	av = o
	G = h
q:
	*(*int32)(unsafe.Add(a, uint32(G))) = av
	aw = 4
	ax = G + aw
	H = au + aw
	p = *(*int32)(unsafe.Add(a, uint32(H)))
	ay = -2139062144
	if (16843008-p|p)&ay == ay {
		au = H
		av = p
		G = ax
		goto q
	}
	I = H
	q = p
	r = ax
g:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(q)
	if q&255 == 0 {
		goto a
	}
	J = I + 1
	az = r
r:
	aA = 1
	aB = az + aA
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(aC)
	if aC != 0 {
		J = J + aA
		az = aB
		goto r
	}
a:
	return
i:
	i = L
	P = K
	goto j
k:
	b = Fn25405(m, Q)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	if b == 0 {
		goto s
	}
	if (d^b)&3 != 0 {
		goto t
	}
	if d&3 == 0 {
		e = d
		g = b
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(R)
	if R == 0 {
		goto b
	}
	S = b + 1
	t = l0 + 21
	if t&3 == 0 {
		goto u
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(T)
	if T == 0 {
		goto b
	}
	U = b + 2
	u = l0 + 22
	if u&3 == 0 {
		goto v
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(V)
	if V == 0 {
		goto b
	}
	W = 3
	X = b + W
	v = l0 + 23
	if v&W == 0 {
		goto w
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(Y)
	if Y == 0 {
		goto b
	}
	e = l0 + 24
	g = b + 4
d:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = -2139062144
	if (16843008-j|j)&Z != Z {
		y = e
		l = j
		n = g
		goto h
	}
	aa = e
	ab = j
	w = g
x:
	*(*int32)(unsafe.Add(a, uint32(w))) = ab
	ac = 4
	ad = w + ac
	x = aa + ac
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	ae = -2139062144
	if (16843008-k|k)&ae == ae {
		aa = x
		ab = k
		w = ad
		goto x
	}
	y = x
	l = k
	n = ad
h:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(l)
	if l&255 == 0 {
		goto b
	}
	z = y + 1
	af = n
y:
	ag = 1
	ah = af + ag
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(ai)
	if ai != 0 {
		z = z + ag
		af = ah
		goto y
	}
b:
	B = b
	goto e
f:
	return
s:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	return
t:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	y = d
	l = aE
	n = b
	goto h
u:
	e = t
	g = S
	goto d
v:
	e = u
	g = U
	goto d
w:
	e = v
	g = X
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	return
m:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	I = l1
	q = aG
	r = c
	goto g
n:
	f = C
	h = al
	goto c
o:
	f = D
	h = ao
	goto c
p:
	f = F
	h = aq
	goto c
}
func Fn26849(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, i, j, c, k, d, e, l, n, o, p, q, r, s, f int32
	var g int64
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24326648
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
func Fn27046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, h, b, i, j, k, f, l, d, e, n, g int32
	_ = i
	c = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	i = 25709124
	*(*int32)(unsafe.Add(a, _consts[19])) = c
	j = Fn27940(m, l0, b+12, 10)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l0 == f {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[19]))
	if l != 0 {
		goto a
	}
	d = f
d:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(e-9) < 5 {
		goto c
	}
	if e == 32 {
		goto c
	}
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	g = 1
e:
	m.G0 = b + 16
	return g
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	Fn27161(m, l2, 9278190, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	g = c
	goto e
c:
	d = d + 1
	goto d
}
func Fn27047(m *base.Module, l0 int32) {
	a := m.M
	var x, y, z, A, h, i, B, C, D, E, F, G, H, I, J, j int32
	var d, K, L, N, c, k, l, n, e, O, o, P, p, q, f, r int32
	var s, g, t, u, b, Q, R, S, v int32
	var w int64
	_, _ = E, G
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if y == -1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if z != 0 {
		goto b
	}
	A = 88
	h = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	i = h + 5
	B = Fn27147(m, i, l0)
	a = m.M
	if B != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	*(*uint8)(unsafe.Add(a, uint32(C+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+664)) = h + 1
e:
	E = Fn27157(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn27162(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+275)) = uint8(I)
	Fn27042(m, l0, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+256)) = 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if d != 0 {
		goto f
	}
g:
	Fn27080(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = l0 + 724
	if c != 0 {
		goto h
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+736)) = 0
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if P != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if p == 0 {
		goto d
	}
	Fn27978(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = 0
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	if q != 0 {
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+296)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	if s != 0 {
		goto k
	}
l:
	u = l0 + 580
	w = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+592)) = w
	b = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+700)) = 4096
	*(*int32)(unsafe.Add(a, uint32(l0)+468)) = b
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	Fn27978(m, Q)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+500)) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+268)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+608)) = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+478)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = b
	R = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	Fn27978(m, R)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+216)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = b
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if S == b {
		goto m
	}
n:
	return
a:
	return
f:
	K = Fn27955(m, d)
	a = m.M
	Fn22760(m, d, K)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	Fn27978(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 0
	goto g
h:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 24330144 {
		goto o
	}
	n = 256
	e = Fn27977(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e == 0 {
		goto p
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(O)
	o = n
q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	goto c
o:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(l)
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = 24330144
	o = 0
	goto q
i:
	f = q
r:
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn27978(m, f)
	a = m.M
	if r != 0 {
		f = r
		goto r
	}
	goto j
k:
	g = s
s:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn27978(m, g)
	a = m.M
	if t != 0 {
		g = t
		goto s
	}
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+568)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	if v != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+572)) = 0
	goto n
t:
	Fn27978(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+576)) = 0
	goto u
}
func Fn27121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn27078(m, l0+100, 8952523, b+16)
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
	Fn27078(m, l0+100, 8952559, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	d = c
	goto a
}
func Fn27213(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, k, l, n, c, o, p, q, r, d, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	Fn27192(m, l0+4, 8757238, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = n + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	if 9 <= c {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q != 0 {
		goto g
	}
	e = 23
h:
	m.G0 = b + 16
	return e
b:
	Fn27192(m, l0+4, 8491407, 0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto d
	}
a:
	return 0
e:
	Fn27192(m, l0+4, 8898447, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	goto f
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		goto i
	}
	d = 0
j:
	e = d
	goto h
i:
	d = 23
	goto j
}
func Fn27294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn15025(m, h, l1, d)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if 0 < i {
		c = d
		goto d
	}
	e = Fn14949(m)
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
	l = Fn14954(m, e)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	f = l
	goto l
}
func Fn27442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, d, c, l, n, o, p, q, r, s, t int32
	var u, v, w, x, f, y, g int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(e)
	i = *(*int32)(unsafe.Add(a, _consts[205]))
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	if j == 0 {
		d = e
		for {
			c = l0 + d
			l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
			n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
			o = l | n
			*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(o)
			p = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
			q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
			r = p | q
			*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(r)
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
			u = s | t
			*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(u)
			v = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
			w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
			x = v | w
			*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(x)
			f = d + 4
			if f != 32 {
				d = f
				continue
			}
			break
			break
		}
		y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
		g = (y<<23 - 8388608) >> 31
	} else {
		g = -1
	}
	m.G0 = b + 16
	return g
}
func Fn27454(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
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
func Fn27458(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, e, bC, bD, bE, bF, f, P, Q, bG, bH, R, S, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, u, v, p, q, ad, r, bI, ae, d int32
	var b, w, x, y, z, A, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, g, at, au, h, av, aw, i, ax, ay, j, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, B, C, D, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var E, F, G, a4, a5, a6, a7, a8, a9, ba, H, I, J, bb, bc, bd int32
	var be, bf, bg, K, L, N, bh, bi, bj, bJ, bk, bK, bl, bL, bm, bM int32
	var bn, bN, bo, bO, bp, bP, bq, bQ, br, bR, bs, bS, bt, bT, bu, bU int32
	var bv, bV, bw, bW, bx, bX, bY, O, by, s, bZ, bz, bA, b0, o, n int32
	var b1, t, b2, b3, b4, bB int32
	var b5, b6, b7, b8, l, k int64
	c = m.G0
	e = c + -64
	m.G0 = e
	if l2 != 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 7719281312240119090
		*(*int64)(unsafe.Add(a, uint32(e))) = 3684054920433006693
		*(*int32)(unsafe.Add(a, uint32(e)+48)) = l4
		bC = *(*int32)(unsafe.Add(a, uint32(l5)))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = bC
		b5 = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(e)+52)) = b5
		b6 = *(*int64)(unsafe.Add(a, uint32(l5+4)))
		*(*int64)(unsafe.Add(a, uint32(e)+20)) = b6
		b7 = *(*int64)(unsafe.Add(a, uint32(l5+12)))
		*(*int64)(unsafe.Add(a, uint32(e)+28)) = b7
		b8 = *(*int64)(unsafe.Add(a, uint32(l5+20)))
		*(*int64)(unsafe.Add(a, uint32(e)+36)) = b8
		bD = *(*int32)(unsafe.Add(a, uint32(l5+28)))
		*(*int32)(unsafe.Add(a, uint32(e)+44)) = bD
		bE = *(*int32)(unsafe.Add(a, uint32(l3+8)))
		*(*int32)(unsafe.Add(a, uint32(e)+60)) = bE
		bF = m.G0
		f = bF + -64
		P = *(*int32)(unsafe.Add(a, uint32(c+-4)))
		Q = *(*int32)(unsafe.Add(a, uint32(c+-8)))
		bG = *(*int32)(unsafe.Add(a, uint32(c+-12)))
		bH = *(*int32)(unsafe.Add(a, uint32(c+-16)))
		R = *(*int32)(unsafe.Add(a, uint32(c+-20)))
		S = *(*int32)(unsafe.Add(a, uint32(c+-24)))
		T = *(*int32)(unsafe.Add(a, uint32(c+-28)))
		U = *(*int32)(unsafe.Add(a, uint32(c+-32)))
		V = *(*int32)(unsafe.Add(a, uint32(c+-36)))
		W = *(*int32)(unsafe.Add(a, uint32(c+-40)))
		X = *(*int32)(unsafe.Add(a, uint32(c+-44)))
		Y = *(*int32)(unsafe.Add(a, uint32(c+-48)))
		Z = *(*int32)(unsafe.Add(a, uint32(c+-52)))
		aa = *(*int32)(unsafe.Add(a, uint32(c+-56)))
		ab = *(*int32)(unsafe.Add(a, uint32(c+-60)))
		ac = *(*int32)(unsafe.Add(a, uint32(e)))
		u = l1
		v = l0
		l = l2
		p = bG
		q = bH
		ad = 0
		for {
			if 63 < uint64(l) {
				d = u
				b = v
				w = ad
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
					ae = r + 1
					if uint64(base.I64_extend_i32_u(ae)) < uint64(l) {
						r = ae
						continue
					}
					break
					break
				}
				d = f
				b = f
				w = v
			}
			x = X
			y = Y
			z = W
			A = V
			af = ac
			ag = ab
			ah = aa
			ai = U
			aj = S
			ak = P
			al = p
			am = q
			an = R
			ao = Z
			ap = T
			aq = Q
			ar = -20
			for {
				as = y + af
				g = 16
				at = base.I32_rotl(as^am, g)
				au = at + ai
				h = 12
				av = base.I32_rotl(au^y, h)
				aw = av + as
				i = 8
				ax = base.I32_rotl(aw^at, i)
				ay = ax + au
				j = 7
				az = base.I32_rotl(ay^av, j)
				aA = A + ao
				aB = base.I32_rotl(aA^ak, g)
				aC = aB + an
				aD = base.I32_rotl(aC^A, h)
				aE = aD + aA
				aF = az + aE
				aG = z + ah
				aH = base.I32_rotl(aG^aq, g)
				aI = aH + aj
				aJ = base.I32_rotl(aI^z, h)
				aK = aJ + aG
				aL = base.I32_rotl(aK^aH, i)
				aM = base.I32_rotl(aF^aL, g)
				aN = x + ag
				aO = base.I32_rotl(aN^al, g)
				aP = aO + ap
				aQ = base.I32_rotl(aP^x, h)
				aR = aQ + aN
				aS = base.I32_rotl(aR^aO, i)
				aT = aS + aP
				aU = aM + aT
				aV = base.I32_rotl(aU^az, h)
				B = aV + aF
				C = base.I32_rotl(B^aM, i)
				D = C + aU
				aW = base.I32_rotl(D^aV, j)
				aX = base.I32_rotl(aB^aE, i)
				aY = aX + aC
				aZ = base.I32_rotl(aY^aD, j)
				a0 = aZ + aK
				a1 = base.I32_rotl(a0^aS, g)
				a2 = a1 + ay
				a3 = base.I32_rotl(a2^aZ, h)
				E = a3 + a0
				F = base.I32_rotl(E^a1, i)
				G = F + a2
				a4 = base.I32_rotl(G^a3, j)
				a5 = aI + aL
				a6 = base.I32_rotl(a5^aJ, j)
				a7 = a6 + aR
				a8 = base.I32_rotl(a7^ax, g)
				a9 = a8 + aY
				ba = base.I32_rotl(a9^a6, h)
				H = ba + a7
				I = base.I32_rotl(H^a8, i)
				J = I + a9
				bb = base.I32_rotl(J^ba, j)
				bc = base.I32_rotl(aQ^aT, j)
				bd = bc + aw
				be = base.I32_rotl(bd^aX, g)
				bf = be + a5
				bg = base.I32_rotl(bf^bc, h)
				K = bg + bd
				L = base.I32_rotl(K^be, i)
				N = L + bf
				bh = base.I32_rotl(N^bg, j)
				bi = ar + 2
				if bi != 0 {
					x = bh
					y = aW
					z = bb
					A = a4
					af = K
					ag = H
					ah = E
					ai = G
					aj = N
					ak = L
					al = F
					am = I
					an = J
					ao = B
					ap = D
					aq = C
					ar = bi
					continue
				}
				break
				break
			}
			bj = 4
			bJ = *(*int32)(unsafe.Add(a, uint32(d+bj)))
			bk = 8
			bK = *(*int32)(unsafe.Add(a, uint32(d+bk)))
			bl = 12
			bL = *(*int32)(unsafe.Add(a, uint32(d+bl)))
			bm = 16
			bM = *(*int32)(unsafe.Add(a, uint32(d+bm)))
			bn = 20
			bN = *(*int32)(unsafe.Add(a, uint32(d+bn)))
			bo = 24
			bO = *(*int32)(unsafe.Add(a, uint32(d+bo)))
			bp = 28
			bP = *(*int32)(unsafe.Add(a, uint32(d+bp)))
			bq = 32
			bQ = *(*int32)(unsafe.Add(a, uint32(d+bq)))
			br = 36
			bR = *(*int32)(unsafe.Add(a, uint32(d+br)))
			bs = 40
			bS = *(*int32)(unsafe.Add(a, uint32(d+bs)))
			bt = 44
			bT = *(*int32)(unsafe.Add(a, uint32(d+bt)))
			bu = 48
			bU = *(*int32)(unsafe.Add(a, uint32(d+bu)))
			bv = 52
			bV = *(*int32)(unsafe.Add(a, uint32(d+bv)))
			bw = 56
			bW = *(*int32)(unsafe.Add(a, uint32(d+bw)))
			bx = 60
			bX = *(*int32)(unsafe.Add(a, uint32(d+bx)))
			bY = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(b))) = bY ^ (K + ac)
			*(*int32)(unsafe.Add(a, uint32(b+bx))) = bX ^ (L + P)
			*(*int32)(unsafe.Add(a, uint32(b+bw))) = bW ^ (C + Q)
			*(*int32)(unsafe.Add(a, uint32(b+bv))) = bV ^ (F + p)
			*(*int32)(unsafe.Add(a, uint32(b+bu))) = bU ^ (I + q)
			*(*int32)(unsafe.Add(a, uint32(b+bt))) = bT ^ (J + R)
			*(*int32)(unsafe.Add(a, uint32(b+bs))) = bS ^ (N + S)
			*(*int32)(unsafe.Add(a, uint32(b+br))) = bR ^ (D + T)
			*(*int32)(unsafe.Add(a, uint32(b+bq))) = bQ ^ (G + U)
			*(*int32)(unsafe.Add(a, uint32(b+bp))) = bP ^ (a4 + V)
			*(*int32)(unsafe.Add(a, uint32(b+bo))) = bO ^ (bb + W)
			*(*int32)(unsafe.Add(a, uint32(b+bn))) = bN ^ (bh + X)
			*(*int32)(unsafe.Add(a, uint32(b+bm))) = bM ^ (aW + Y)
			*(*int32)(unsafe.Add(a, uint32(b+bl))) = bL ^ (B + Z)
			*(*int32)(unsafe.Add(a, uint32(b+bk))) = bK ^ (E + aa)
			*(*int32)(unsafe.Add(a, uint32(b+bj))) = bJ ^ (H + ab)
			O = q + 1
			by = p + base.B2i32(O == 0)
			if uint64(l) <= 64 {
				break
			}
			bA = -64
			u = d - bA
			v = b - bA
			l = l + -64
			p = by
			q = O
			ad = w
			continue
			break
		}
		if uint64(l) <= 63 {
			s = 0
			for {
				bZ = int32(*(*uint8)(unsafe.Add(a, uint32(s+b))))
				*(*uint8)(unsafe.Add(a, uint32(s+w))) = uint8(bZ)
				bz = s + 1
				if uint32(bz) < uint32(base.I32_wrap_i64(l)) {
					s = bz
					continue
				}
				break
				break
			}
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(c+-12))) = by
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
			bB = n + 4
			if 64 != bB {
				n = bB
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
func Fn27464(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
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
	Fn27368(m, l0)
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
	Fn27368(m, l0)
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
func Fn27468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var o, p, Z, b, aa, q, e, y, f, z, A, B, c, r, C, g int32
	var d, ab, h, ac, ad, D, E, ae, af, ag, F, G, ah, ai, aj, H int32
	var I, ak, al, am, s, t, i, u, J, an, ao, ap, v, K, aq, L int32
	var N, ar, j, as, O, P, at, Q, R, S, T, k, au, w, l, U int32
	var x, V, W, n, av, X, Y int32
	o = 0
	p = base.I32_wrap_i64(l3)
	Z = m.G0
	b = Z - 240
	m.G0 = b
	base.MemoryFill(m, b, o, int32(200))
	aa = 7936
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	if p != 0 {
		goto b
	}
c:
	ar = m.G0
	j = ar - 16
	m.G0 = j
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b+228))))
	if as == 0 {
		goto d
	}
e:
	if l1 != 0 {
		goto f
	}
g:
	m.G0 = j + 16
	m.G0 = b + 240
	return 0
b:
	q = o
	e = o
h:
	if q == 136 {
		goto i
	}
	f = q
j:
	z = l2 + e
	A = 136 - f
	B = p - e
	if uint32(A) < uint32(B) {
		goto k
	}
	c = B
l:
	r = 0
	if c == r {
		goto a
	}
	C = c & 3
	if 4 <= uint32(c) {
		goto m
	}
	t = r
n:
	i = b + (f + t)
	u = z + t
	J = C
o:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ap = an ^ ao
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ap)
	v = 1
	K = J - v
	if K != 0 {
		i = i + v
		u = u + v
		J = K
		goto o
	}
a:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+224))
	L = aq + c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = L
	N = c + e
	if uint32(N) < uint32(p) {
		q = L
		e = N
		goto h
	}
	goto c
i:
	Fn27368(m, b)
	a = m.M
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = y
	f = y
	goto j
k:
	c = A
	goto l
m:
	g = r
p:
	d = g + (b + f)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	h = z + g
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ad = ab ^ ac
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ad)
	D = 1
	E = d + D
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h+D))))
	ag = ae ^ af
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ag)
	F = 2
	G = d + F
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h+F))))
	aj = ah ^ ai
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aj)
	H = 3
	I = d + H
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h+H))))
	am = ak ^ al
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(am)
	s = g + 4
	if c&-4 != s {
		g = s
		goto p
	}
	if C == 0 {
		goto a
	}
	t = s
	goto n
d:
	O = b + 224
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	switch P - 135 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		R = P
	}
s:
	Fn27369(m, b, b+229, R, 1)
	a = m.M
	S = 128
t:
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(S)
	T = 1
	Fn27369(m, b, j+15, 135, T)
	a = m.M
	Fn27368(m, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b+228))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b+224))) = 0
	goto e
r:
	Fn27368(m, b)
	a = m.M
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = Q
	R = Q
	goto s
q:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b+229))))
	S = at ^ -128
	goto t
f:
	k = b + 224
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	w = au
	l = 0
u:
	if w == 136 {
		goto v
	}
	x = w
w:
	V = 136 - x
	W = l1 - l
	if uint32(V) < uint32(W) {
		goto x
	}
	n = W
y:
	Fn27370(m, b, l0+l, x, n)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	X = av + n
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	Y = l + n
	if uint32(Y) < uint32(l1) {
		w = X
		l = Y
		goto u
	}
	goto g
v:
	Fn27368(m, b)
	a = m.M
	U = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	x = U
	goto w
x:
	n = V
	goto y
}
func Fn27469(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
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
	Fn27368(m, l0)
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
	Fn27368(m, l0)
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
func Fn27517(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var c, e, f, b, d, h, i, j, k, l, g int32
	if 4294967295 < uint64(l1) {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	f = Fn27977(m, 24)
	a = m.M
	if f == 0 {
		goto a
	}
	b = f
	d = l2
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(base.B2i32(l2 == 0))
	i = Fn27588(m, l0, d, l1, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	if i < 0 {
		goto e
	}
	g = b
f:
	return g
a:
	if l3 != 0 {
		goto g
	}
h:
	return 0
b:
	c = Fn27977(m, base.I32_wrap_i64(l1))
	a = m.M
	if c == 0 {
		goto a
	}
	e = Fn27977(m, 24)
	a = m.M
	if e != 0 {
		b = e
		d = c
		goto c
	}
	Fn27978(m, c)
	a = m.M
	goto a
d:
	return 0
e:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if k == 1 {
		goto i
	}
j:
	Fn27978(m, b)
	a = m.M
	g = 0
	goto f
i:
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn27978(m, l)
	a = m.M
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 14
	goto h
}
func Fn27529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, E, f, p, F, q, g, r, G, H, h, s, I, i int64
	var t, J, j, u, K, L, v int64
	var k, c, N, w, b, l, x, O, P, y, Q, R, S, z, T, U int32
	var A, V, W, B, X, Y, C, Z, aa, ab, D, ac, n, ad, ae, af int32
	var ag, ah, ai, aj, ak int32
	o = 24
	k = Fn27977(m, base.I32_wrap_i64(o))
	a = m.M
	if k == 0 {
		w = 0
		goto b
	}
	c = Fn27977(m, 24)
	a = m.M
	if c != 0 {
		goto n
	}
	Fn27978(m, k)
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
	ah = Fn27591(m, l0, af, v)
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
	base.MemoryCopy(m, y+base.I32_wrap_i64(d), int32(9355642), x)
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
	Fn27978(m, b)
	a = m.M
	goto I
J:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn27978(m, ae)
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
	Fn27978(m, b)
	a = m.M
	goto A
L:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn27978(m, ak)
	a = m.M
	goto M
}
func Fn27535(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, e, f int32
	var d int64
	a = Fn27977(m, 104)
	b = m.M
	if a != 0 {
		if l0 != 0 {
			base.MemoryCopy(m, a, l0, int32(104))
		} else {
			d = 0
			*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
			*(*int64)(unsafe.Add(b, uint32(a)+20)) = d
			*(*int32)(unsafe.Add(b, uint32(a)+16)) = -1
			c = 0
			*(*uint16)(unsafe.Add(b, uint32(a)+12)) = uint16(c)
			*(*int32)(unsafe.Add(b, uint32(a)+8)) = 656191
			e = 1
			*(*uint16)(unsafe.Add(b, uint32(a)+6)) = uint16(e)
			*(*uint8)(unsafe.Add(b, uint32(a)+4)) = uint8(c)
			*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
			*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
			*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
			*(*uint16)(unsafe.Add(b, uint32(a)+64)) = uint16(c)
			*(*int32)(unsafe.Add(b, uint32(a)+88)) = c
			*(*uint16)(unsafe.Add(b, uint32(a)+84)) = uint16(c)
			*(*int32)(unsafe.Add(b, uint32(a)+80)) = c
			*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
			*(*int32)(unsafe.Add(b, uint32(a)+68)) = -2118778880
		}
		f = 1
		*(*uint8)(unsafe.Add(b, uint32(a)+5)) = uint8(f)
		*(*int32)(unsafe.Add(b, uint32(a))) = 0
	} else {
	}
	return a
}
func Fn27571(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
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
	h = Fn27541(m, l0, l1, e, g)
	a = m.M
	if h == e {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+48))
	o = Fn27671(m, n, 0, e, g)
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
	r = Fn27955(m, b)
	a = m.M
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+b-1))))
	if i != base.B2i32(s == 47) {
		goto l
	}
	t = Fn27604(m, l0, l1, l2, 0)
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
	k = Fn27955(m, l2)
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
	p = Fn27955(m, l2)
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
func Fn27640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b = Fn27977(m, 64)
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
	Fn1626(m, b+12)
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
	Fn27552(m, c, 14, 0)
	a = m.M
	goto f
g:
	e = 0
	goto a
}
func Fn27647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	c = Fn27977(m, 28)
	a = m.M
	if c == 0 {
		goto g
	}
	j = Fn27955(m, l4)
	a = m.M
	f = j + 1
	d = Fn27977(m, f)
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
	h = Fn27640(m, l0, l1, 18414, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto i
	}
	if h != 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn27978(m, l)
	a = m.M
	Fn27978(m, c)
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
	Fn27978(m, c)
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
func Fn27748(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, c, d, e, f, g, l, n, o, h, i, j int32
	k = m.G0
	b = k - 16
	m.G0 = b
	c = Fn27732(m, l0, b+8, 25709164, 25709168, 1)
	a = m.M
	if c == -1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[206]))
	e = Fn27732(m, l1, b+12, 25709156, 25709160, 1)
	a = m.M
	if e == -1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[207]))
	g = 0
	l = Fn27955(m, d)
	a = m.M
	n = Fn27955(m, f)
	a = m.M
	o = m.Wasi_snapshot_preview1.Path_rename(m, c, d, l, e, f, n)
	a = m.M
	h = o & 65535
	if h == g {
		i = g
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = h
	i = -1
b:
	j = i
c:
	m.G0 = b + 16
	return j
a:
	*(*int32)(unsafe.Add(a, _consts[19])) = 44
	j = -1
	goto c
}
func Fn27806(m *base.Module, l0 int32) int32 {
	var a int32
	if uint32(l0-65) < 26 {
		a = l0 | 32
	} else {
		a = l0
	}
	return a
}
func Fn27858(m *base.Module, l0 float32) float32 {
	var i, d, U, y, z, V, a, F, W, v, X, Y, Z, o, aa, ab float32
	var G, ac, ad, ae, H, j, e, af, A, B, ag, b, I, ah, w, ai float32
	var aj, ak, p, al, am, J, an, ao, ap, K, g, f, aq, C, D, ar float32
	var c, L, as, x, at, au, av, q, aw, ax, M, ay, az, aA, N, h float32
	var r, aB float32
	var E, O, s, aC, P, k, aD, Q, t, aE, R, l, aF, S, u, aG int32
	var T, n, aH int32
	i = base.F32_abs(l0)
	E = base.I32_reinterpret_f32(i)
	if 1057791829 <= uint32(E) {
		goto n
	}
	if 1048757625 <= uint32(E) {
		goto o
	}
	if uint32(E) < 8388608 {
		r = i
		goto d
	}
	f = base.F32_mul(i, float32(-2))
	S = base.I32_reinterpret_f32(f)
	u = S & 2147483647
	if 1100331076 <= uint32(u) {
		goto p
	}
	if uint32(u) < 1051816473 {
		goto q
	}
	if 1065686417 < uint32(u) {
		goto e
	}
	if 0 <= S {
		goto r
	}
	T = -1
	C = float32(-9.058001e-06)
	D = base.F32_add(f, float32(0.6931381))
f:
	ar = base.F32_sub(D, C)
	c = ar
	n = T
	L = base.F32_sub(base.F32_sub(D, ar), C)
s:
	as = base.F32_mul(c, float32(0.5))
	x = base.F32_mul(c, as)
	at = base.F32_add(base.F32_mul(x, base.F32_add(base.F32_mul(x, float32(0.001580717)), float32(-0.033333212))), float32(1))
	au = base.F32_sub(float32(3), base.F32_mul(at, as))
	av = base.F32_mul(x, base.F32_div(base.F32_sub(at, au), base.F32_sub(float32(6), base.F32_mul(c, au))))
	if n == 0 {
		goto t
	}
	q = base.F32_sub(base.F32_sub(base.F32_mul(c, base.F32_sub(av, L)), L), x)
	switch n + 1 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
	aH = n << 23
	ax = base.F32_reinterpret_i32(aH + 1065353216)
	if 57 <= uint32(n) {
		goto w
	}
	az = base.F32_reinterpret_i32(1065353216 - aH)
	if uint32(n) <= 22 {
		goto x
	}
	aA = base.F32_add(base.F32_sub(c, base.F32_add(q, az)), float32(1))
y:
	N = base.F32_mul(aA, ax)
g:
	h = N
a:
	r = base.F32_div(base.F32_neg(h), base.F32_add(h, float32(2)))
d:
	if base.I32_reinterpret_f32(l0) < 0 {
		goto z
	}
	aB = r
A:
	return aB
n:
	if 1092616193 <= uint32(E) {
		goto B
	}
	d = base.F32_add(i, i)
	O = base.I32_reinterpret_f32(d)
	s = O & 2147483647
	if 1100331076 <= uint32(s) {
		goto C
	}
	if uint32(s) < 1051816473 {
		goto D
	}
	if 1065686417 < uint32(s) {
		goto h
	}
	if 0 <= O {
		goto E
	}
	P = -1
	y = float32(-9.058001e-06)
	z = base.F32_add(d, float32(0.6931381))
i:
	V = base.F32_sub(z, y)
	a = V
	k = P
	F = base.F32_sub(base.F32_sub(z, V), y)
F:
	W = base.F32_mul(a, float32(0.5))
	v = base.F32_mul(a, W)
	X = base.F32_add(base.F32_mul(v, base.F32_add(base.F32_mul(v, float32(0.001580717)), float32(-0.033333212))), float32(1))
	Y = base.F32_sub(float32(3), base.F32_mul(X, W))
	Z = base.F32_mul(v, base.F32_div(base.F32_sub(X, Y), base.F32_sub(float32(6), base.F32_mul(a, Y))))
	if k == 0 {
		goto G
	}
	o = base.F32_sub(base.F32_sub(base.F32_mul(a, base.F32_sub(Z, F)), F), v)
	switch k + 1 {
	case 0:
		goto H
	default:
	case 2:
		goto I
	}
	aD = k << 23
	ab = base.F32_reinterpret_i32(aD + 1065353216)
	if 57 <= uint32(k) {
		goto J
	}
	ad = base.F32_reinterpret_i32(1065353216 - aD)
	if uint32(k) <= 22 {
		goto K
	}
	ae = base.F32_add(base.F32_sub(a, base.F32_add(o, ad)), float32(1))
L:
	H = base.F32_mul(ae, ab)
j:
	j = H
b:
	r = base.F32_sub(float32(1), base.F32_div(float32(2), base.F32_add(j, float32(2))))
	goto d
B:
	r = base.F32_add(base.F32_div(float32(0), i), float32(1))
	goto d
D:
	if uint32(s) < 855638016 {
		H = d
		goto j
	}
	a = d
	k = 0
	F = float32(0)
	goto F
h:
	aC = base.I32_trunc_sat_f32_s(base.F32_add(base.F32_mul(d, float32(1.442695)), base.F32_copysign(float32(0.5), d)))
	U = base.F32_convert_i32_s(aC)
	P = aC
	y = base.F32_mul(U, float32(9.058001e-06))
	z = base.F32_add(d, base.F32_mul(U, float32(-0.6931381)))
	goto i
C:
	if 2139095040 < uint32(s) {
		H = d
		goto j
	}
	if O < 0 {
		goto M
	}
	if uint32(s) < 1118925336 {
		goto h
	}
	j = base.F32_mul(d, float32(1.7014118e+38))
	goto b
M:
	j = float32(-1)
	goto b
E:
	P = 1
	y = float32(9.058001e-06)
	z = base.F32_add(d, float32(-0.6931381))
	goto i
G:
	j = base.F32_sub(a, base.F32_sub(base.F32_mul(a, Z), v))
	goto b
I:
	if base.F32_lt(a, float32(-0.25)) != 0 {
		goto N
	}
	aa = base.F32_sub(a, o)
	j = base.F32_add(base.F32_add(aa, aa), float32(1))
	goto b
H:
	j = base.F32_add(base.F32_mul(base.F32_sub(a, o), float32(0.5)), float32(-0.5))
	goto b
N:
	j = base.F32_mul(base.F32_sub(o, base.F32_add(a, float32(0.5))), float32(-2))
	goto b
J:
	G = base.F32_add(base.F32_sub(a, o), float32(1))
	if k == 128 {
		goto O
	}
	ac = base.F32_mul(G, ab)
P:
	j = base.F32_add(ac, float32(-1))
	goto b
O:
	ac = base.F32_mul(base.F32_add(G, G), float32(1.7014118e+38))
	goto P
K:
	ae = base.F32_add(base.F32_sub(float32(1), ad), base.F32_sub(a, o))
	goto L
o:
	e = base.F32_add(i, i)
	Q = base.I32_reinterpret_f32(e)
	t = Q & 2147483647
	if 1100331076 <= uint32(t) {
		goto Q
	}
	if uint32(t) < 1051816473 {
		goto R
	}
	if 1065686417 < uint32(t) {
		goto k
	}
	if 0 <= Q {
		goto S
	}
	R = -1
	A = float32(-9.058001e-06)
	B = base.F32_add(e, float32(0.6931381))
l:
	ag = base.F32_sub(B, A)
	b = ag
	l = R
	I = base.F32_sub(base.F32_sub(B, ag), A)
T:
	ah = base.F32_mul(b, float32(0.5))
	w = base.F32_mul(b, ah)
	ai = base.F32_add(base.F32_mul(w, base.F32_add(base.F32_mul(w, float32(0.001580717)), float32(-0.033333212))), float32(1))
	aj = base.F32_sub(float32(3), base.F32_mul(ai, ah))
	ak = base.F32_mul(w, base.F32_div(base.F32_sub(ai, aj), base.F32_sub(float32(6), base.F32_mul(b, aj))))
	if l == 0 {
		goto U
	}
	p = base.F32_sub(base.F32_sub(base.F32_mul(b, base.F32_sub(ak, I)), I), w)
	switch l + 1 {
	case 0:
		goto V
	default:
	case 2:
		goto W
	}
	aF = l << 23
	am = base.F32_reinterpret_i32(aF + 1065353216)
	if 57 <= uint32(l) {
		goto X
	}
	ao = base.F32_reinterpret_i32(1065353216 - aF)
	if uint32(l) <= 22 {
		goto Y
	}
	ap = base.F32_add(base.F32_sub(b, base.F32_add(p, ao)), float32(1))
Z:
	K = base.F32_mul(ap, am)
m:
	g = K
c:
	r = base.F32_div(g, base.F32_add(g, float32(2)))
	goto d
R:
	if uint32(t) < 855638016 {
		K = e
		goto m
	}
	b = e
	l = 0
	I = float32(0)
	goto T
k:
	aE = base.I32_trunc_sat_f32_s(base.F32_add(base.F32_mul(e, float32(1.442695)), base.F32_copysign(float32(0.5), e)))
	af = base.F32_convert_i32_s(aE)
	R = aE
	A = base.F32_mul(af, float32(9.058001e-06))
	B = base.F32_add(e, base.F32_mul(af, float32(-0.6931381)))
	goto l
Q:
	if 2139095040 < uint32(t) {
		K = e
		goto m
	}
	if Q < 0 {
		goto aa
	}
	if uint32(t) < 1118925336 {
		goto k
	}
	g = base.F32_mul(e, float32(1.7014118e+38))
	goto c
aa:
	g = float32(-1)
	goto c
S:
	R = 1
	A = float32(9.058001e-06)
	B = base.F32_add(e, float32(-0.6931381))
	goto l
U:
	g = base.F32_sub(b, base.F32_sub(base.F32_mul(b, ak), w))
	goto c
W:
	if base.F32_lt(b, float32(-0.25)) != 0 {
		goto ab
	}
	al = base.F32_sub(b, p)
	g = base.F32_add(base.F32_add(al, al), float32(1))
	goto c
V:
	g = base.F32_add(base.F32_mul(base.F32_sub(b, p), float32(0.5)), float32(-0.5))
	goto c
ab:
	g = base.F32_mul(base.F32_sub(p, base.F32_add(b, float32(0.5))), float32(-2))
	goto c
X:
	J = base.F32_add(base.F32_sub(b, p), float32(1))
	if l == 128 {
		goto ac
	}
	an = base.F32_mul(J, am)
ad:
	g = base.F32_add(an, float32(-1))
	goto c
ac:
	an = base.F32_mul(base.F32_add(J, J), float32(1.7014118e+38))
	goto ad
Y:
	ap = base.F32_add(base.F32_sub(float32(1), ao), base.F32_sub(b, p))
	goto Z
q:
	if uint32(u) < 855638016 {
		N = f
		goto g
	}
	c = f
	n = 0
	L = float32(0)
	goto s
e:
	aG = base.I32_trunc_sat_f32_s(base.F32_add(base.F32_mul(f, float32(1.442695)), base.F32_copysign(float32(0.5), f)))
	aq = base.F32_convert_i32_s(aG)
	T = aG
	C = base.F32_mul(aq, float32(9.058001e-06))
	D = base.F32_add(f, base.F32_mul(aq, float32(-0.6931381)))
	goto f
p:
	if 2139095040 < uint32(u) {
		N = f
		goto g
	}
	if S < 0 {
		goto ae
	}
	if uint32(u) < 1118925336 {
		goto e
	}
	h = base.F32_mul(f, float32(1.7014118e+38))
	goto a
ae:
	h = float32(-1)
	goto a
r:
	T = 1
	C = float32(9.058001e-06)
	D = base.F32_add(f, float32(-0.6931381))
	goto f
t:
	h = base.F32_sub(c, base.F32_sub(base.F32_mul(c, av), x))
	goto a
v:
	if base.F32_lt(c, float32(-0.25)) != 0 {
		goto af
	}
	aw = base.F32_sub(c, q)
	h = base.F32_add(base.F32_add(aw, aw), float32(1))
	goto a
u:
	h = base.F32_add(base.F32_mul(base.F32_sub(c, q), float32(0.5)), float32(-0.5))
	goto a
af:
	h = base.F32_mul(base.F32_sub(q, base.F32_add(c, float32(0.5))), float32(-2))
	goto a
w:
	M = base.F32_add(base.F32_sub(c, q), float32(1))
	if n == 128 {
		goto ag
	}
	ay = base.F32_mul(M, ax)
ah:
	h = base.F32_add(ay, float32(-1))
	goto a
ag:
	ay = base.F32_mul(base.F32_add(M, M), float32(1.7014118e+38))
	goto ah
x:
	aA = base.F32_add(base.F32_sub(float32(1), az), base.F32_sub(c, q))
	goto y
z:
	aB = base.F32_neg(r)
	goto A
}
func Fn27909(m *base.Module, l0 int32) int32 {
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
	K = 25709512
	L = *(*int32)(unsafe.Add(a, _consts[163]))
	if L != K {
		goto n
	}
o:
	l = *(*int32)(unsafe.Add(a, _consts[164]))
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
	T = Fn27966(m, b, c, 0)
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
	Fn27768(m)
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
	*(*int32)(unsafe.Add(a, _consts[19])) = 61
	return -1
}
func Fn27927(m *base.Module, l0 int32) int32 {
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
func Fn27928(m *base.Module, l0 int32) int64 {
	f := m.M
	var g, h, i, c, j int64
	var b, a, d, k, l, n, u, o, p, q, r, e, s, v, t int32
	g = 0
	b = l0
a:
	a = b + 1
	d = int32(*(*int8)(unsafe.Add(f, uint32(b))))
	k = d & 255
	if k == 32 {
		b = a
		goto a
	}
	if 4294967290 < uint32(d-14) {
		b = a
		goto a
	}
	l = 1
	switch k - 43 {
	case 0:
		n = l
		goto b
	default:
	case 2:
		goto c
	}
	o = a - 1
	p = d
	q = l
d:
	r = p - 48
	if uint32(r) <= 9 {
		goto e
	}
	c = g
f:
	if q != 0 {
		goto g
	}
	j = c
h:
	return j
b:
	u = int32(*(*int8)(unsafe.Add(f, uint32(a))))
	o = a
	p = u
	q = n
	goto d
c:
	n = 0
	goto b
e:
	e = o + 1
	s = r
	h = g
i:
	i = h*10 - base.I64_extend_i32_u(s)
	v = int32(*(*int8)(unsafe.Add(f, uint32(e))))
	t = v - 48
	if uint32(t) < 10 {
		e = e + 1
		s = t
		h = i
		goto i
	}
	c = i
	goto f
g:
	j = 0 - c
	goto h
}
