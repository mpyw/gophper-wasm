//go:build !arm64 && !amd64

package p175

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p174"
	"unsafe"
)

func Fn88(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, T, U, b, V, f, W, q, i, n, X, r, Y, Z, s, j int32
	var t, aa, g, h, u, ab, o, v, w, ac, x, ad, y, z, A, k int32
	var B, l, C, D, E, F, G, H, c, d, I, J, K, L, N, O int32
	var P, Q, ae, af, R, S, ag, ah, ai, aj, ak int32
	var p, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(e)+24))
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b = Fn9485(m, (T-int32(uint32(U^-1)>>30)&1)<<4+72)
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
	Fn11593(m, f, e)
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
	Fn11599(m, f, l0)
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
	aj = Fn9494(m, ai)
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
func Fn158(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, e, f, c, j, k, b, g, l, n, o, p, q, h int32
	var r, s, t int64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if d != 0 {
		goto c
	}
d:
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = 0
	f = d
	c = i
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if j&4 != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b = k
	g = c + 24
g:
	if b == 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch l {
	case 0, 10:
		goto a
	default:
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch n - 4 {
	case 0:
		goto h
	default:
	case 4:
		goto i
	case 9:
		goto j
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn159(m, p, b, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto k
	}
a:
	h = f - 1
	if h != 0 {
		e = b
		f = h
		c = g
		goto e
	}
	goto d
f:
	b = e
	g = c + 16
	goto g
j:
	s = *(*int64)(unsafe.Add(a, uint32(b)+16))
	t = *(*int64)(unsafe.Add(a, uint32(b+21)))
	if s^7308901816747256180|(t^7309475735945965167) == 0 {
		goto a
	}
	goto b
i:
	r = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if r != 7308901816747256180 {
		goto b
	}
	goto a
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if o != 1702125924 {
		goto b
	}
	goto a
k:
	return
}
func Fn199(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn198(m, z-24, q, b+12)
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
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	E = Fn10001(m, D, 0, 8577947, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return
b:
	Fn9525(m, f, i, 0, h, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
e:
	k = 1
	Fn9524(m, k, k)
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
	x = Fn27955(m, d+p)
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
	n = Fn9542(m, c, l)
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
func Fn250(m *base.Module, l0 int32) {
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
	Fn338(m, d, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn341(m, d)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 1073741824 <= uint32(l) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p != 0 {
		goto b
	}
	q = Fn11534(m, b)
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
	Fn11796(m, c)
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
	n = Fn11495(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	s = *(*int32)(unsafe.Add(a, uint32(b-28)))
	t = Fn9569(m, c, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = Fn322(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v-8))) = w
	goto e
f:
	Fn11796(m, l0+72)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	goto g
}
func Fn357(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, r, s, t, f, u, b, v, i, j, k, w, l, n, g, o int32
	var h, x, y, p, z, c, q, A, B, C, d, D int32
	_ = B
	e = 0
	r = m.G0
	m.G0 = r - 32
	s = m.G0
	if s < e {
		goto e
	}
	if l0 == 0 {
		d = e
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if t&1 != 0 {
		d = e
		goto b
	}
	f = Fn399(m, l0, 8990680, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if f == 0 {
		d = e
		goto b
	}
	if l1 != 0 {
		c = l1
		goto c
	}
	b = Fn407(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	i = 0
	j = b + 16
	if j == i {
		g = i
		goto d
	}
	k = Fn27929(m, j, 23243184, 157, 8, 8760)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k == 0 {
		g = -1
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l == 23 {
		goto g
	}
	n = l
h:
	g = n
d:
	o = 0
	if o < g {
		goto i
	}
	h = o
j:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if x&64 != 0 {
		c = h
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	p = y - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		c = h
		goto c
	}
	Fn9438(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = h
c:
	q = Fn12612(m, 175, 176, f, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if q != 0 {
		d = q
		goto b
	}
	B = Fn9230(m, f, 3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = 0
b:
	D = m.G0
	m.G0 = D + 32
	return d
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	c = 0
	goto c
g:
	n = 2
	goto h
i:
	h = g
	goto j
}
func Fn767(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, b, k, l, n, o, d, p, q, e, f, r, g, h, c int32
	var s, t, u, v int32
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(i)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	l = Fn9560(m, k, 8989342, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	if o != 0 {
		goto c
	}
	d = 8
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	if e == 0 {
		goto e
	}
	g = e
f:
	h = 0
	c = Fn812(m, h, q, p, d, h, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	v = u | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(v)
b:
	m.G0 = b + 48
	return
a:
	return
c:
	d = 9
	goto d
e:
	f = Fn9266(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = f
	g = f
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn886(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, d, w, b, x, y, j, z, A, k, B, C, D, f, l, E int32
	var n, o, F, g, G, H, I, c, p, J, K, L, q, N, h, i int32
	var r, s, t, e, u int32
	v = m.G0
	d = v - 16
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn888(m, w, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		goto d
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if B == l1^1 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = C + D
	l = k
h:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if E != 0 {
		goto i
	}
	n = 1
	o = l - n
	if o != 0 {
		f = f + n
		l = o
		goto h
	}
	c = b
b:
	p = 1
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	if c == J {
		e = p
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = K + L
	if q == 0 {
		e = p
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = N
	i = q - 1
j:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	s = base.B2i32(r == 0)
	if r != 0 {
		e = s
		goto c
	}
	t = 1
	if i != 0 {
		h = h + t
		i = i - t
		goto j
	}
	e = s
c:
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != 0 {
		goto k
	}
l:
	m.G0 = d + 16
	return u
a:
	return 0
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, z, A, j)
	goto e
f:
	c = b
	goto b
g:
	c = b
	goto b
i:
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	g = Fn884(m, b, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = H
	Fn890(m, d+12)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	c = g
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 0
	goto l
}
func Fn888(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, f, d, g, e, o, p, b, h, i, j, k, q int32
	var l int64
	n = m.G0
	c = n - 16
	m.G0 = c
	f = l0 + 27
	l = base.I64_extend_i32_u(f) + base.I64_extend_i32_u(l1)
	if uint64(l) < 4294967296 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	k = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	Fn11865(m, k, 9228203, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = base.I32_wrap_i64(l) & -8
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	if g == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(256-e) < uint32(d) {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = e + d
	b = e + g
	h = 2
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	i = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = l0 + l1
	if j != 0 {
		goto e
	}
f:
	m.G0 = c + 16
	return b
a:
	o = Fn9485(m, d)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		b = o
		h = 1
		goto d
	}
c:
	return 0
e:
	base.MemoryFill(m, i, int32(0), j)
	goto f
}
func Fn1012(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64) int32 {
	a := m.M
	var d, i, b, j, e, k, c, l, n, o, p, q, r, s, t, f int32
	var g, u, h int32
	d = 0
	i = m.G0
	b = i - 96
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if j == d {
		goto b
	}
	e = 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+504))
	*(*int32)(unsafe.Add(a, uint32(l0)+504)) = k + e
	c = 4
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = base.I32_trunc_sat_f64_s(l4)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = base.I32_trunc_sat_f64_s(l3)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = base.I32_trunc_sat_f64_s(l2)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = base.I32_trunc_sat_f64_s(l1)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 504
	Fn1036(m, l0, l0+60, b, 5, b+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if n != 0 {
		goto c
	}
	g = e
d:
	Fn11796(m, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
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
	Fn981(m, l0, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p == 4 {
		goto f
	}
	r = Fn11633(m, b, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = r
g:
	g = base.B2i32(f != 0)
	goto d
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	f = q
	goto g
}
func Fn1022(m *base.Module, l0 int32, l1 int32) {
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
	al = Fn11253(m)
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
	av = Fn11300(m, au, b - -64)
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
	ae = Fn27941(m, b, 58, 64)
	a = m.M
	if ae != 0 {
		goto y
	}
	ag = 0
	Fn8924(m, ag, 2, 8636157, ag)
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
	af = Fn27955(m, b)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn9577(m, b - -64, b, af, af+ar+1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	goto g
	goto g
}
func Fn1025(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, Q, d, y, R, z, S, e, b, T, i, f, U, A, V, j int32
	var k, B, C, D, g, E, h, F, W, l, X, n, o, p, G, H int32
	var Y, Z, aa, I, ab, q, J, K, L, N, ac, r, O, ad, ae, s int32
	var P, af, t, u, v, w, x, ag int32
	c = 0
	Q = m.G0
	d = Q - 16
	m.G0 = d
	y = 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R != y {
		goto h
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[8]))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T == 8 {
		goto i
	}
	s = b
j:
	P = 1
	if s == 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = 3
	u = e
	v = P
	w = af + 16
	x = 0
b:
	Fn9525(m, t, v, w, x, u)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
d:
	m.G0 = d + 16
	return
h:
	z = 1
	Fn9524(m, z, z)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		t = y
		u = c
		v = c
		w = c
		x = 0
		goto b
	}
c:
	return
i:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
		l = i
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if f == b {
		l = i
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if U&1 != 0 {
		goto l
	}
	D = f
m:
	g = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(g == b)
	if g == b {
		h = E
		goto a
	}
	if g != 0 {
		D = g
		goto m
	}
	h = E
a:
	F = h
n:
	if F == 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	l = W
e:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l-48))))
	if X != 1 {
		goto d
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	if o == n {
		r = n
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if G == 1 {
		N = p
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(H)+24)))
	if Y&252 == 204 {
		goto p
	}
	q = p
	J = G
q:
	switch J - 1 {
	case 0:
		N = q
		goto g
	case 1:
		goto r
	default:
		r = n
	}
f:
	O = r
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	Fn11869(m, 0, 8725162, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	goto d
o:
	ae = *(*int32)(unsafe.Add(a, _consts[8]))
	s = ae
	goto j
l:
	A = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if A == 0 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+288))
	j = V
	k = A - 1
u:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = base.B2i32(B == b)
	if B == b {
		h = C
		goto a
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto u
	}
	h = C
	goto a
t:
	F = 0
	goto n
g:
	ac = *(*int32)(unsafe.Add(a, uint32(N)+8))
	r = ac + 16
	goto f
r:
	K = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if K != 0 {
		goto v
	}
	L = 8675452
w:
	O = L
	goto s
p:
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	aa = *(*int32)(unsafe.Add(a, uint32(H)+16))
	I = *(*int32)(unsafe.Add(a, uint32(Z+aa<<2)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	q = I
	J = ab
	goto q
v:
	L = K + 16
	goto w
k:
	t = 9
	u = e
	v = P
	w = c
	x = 18
	goto b
}
func Fn1153(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, j, b, k, l, n, o, d, p, q, r, s, t, u, h, c int32
	var g, i, v, e, w, x, y, z, A, B int32
	_ = w
	f = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 20
	l = Fn9560(m, k, 8509484, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d = Fn12416(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if r != 0 {
		goto f
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = h - 16
	g = 0
	if c == g {
		e = g
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		e = g
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	e = v
c:
	if e == 0 {
		goto d
	}
	w = Fn393(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn395(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
d:
	*(*int32)(unsafe.Add(a, uint32(h-12))) = 0
	Fn394(m, c, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn392(m, c, d, c)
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
e:
	Fn1201(m, 11, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	t = Fn12622(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = t
	goto g
}
func Fn1204(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, r, b, s, t, u, g, c, d, v, i, j, h, k, w, e int32
	var l, x, n, y, z, A, o, B, C, p, q, D, E, F, G, H int32
	_ = G
	f = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 40
	t = Fn9560(m, s, 8625777, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if g == 0 {
		goto d
	}
	c = 1
	d = Fn12257(m, g, -1, c)
	a = m.M
	if d == 0 {
		e = c
		goto c
	}
	if g == d {
		e = c
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if v == 58 {
		goto e
	}
	k = d
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	e = base.B2i32(w&255 != 0)
c:
	l = e
g:
	if l != 0 {
		goto h
	}
	n = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if A != 0 {
		goto i
	}
	o = n
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	C = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if C != 0 {
		goto k
	}
	p = 0
l:
	q = Fn12412(m, n, y, o, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if q == 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, _consts[11]))
	G = Fn1540(m, l1, F, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
d:
	l = -1
	goto g
e:
	i = 1
	j = d + i
	h = Fn12257(m, j, -1, i)
	a = m.M
	if h == 0 {
		e = c
		goto c
	}
	if j == h {
		e = c
		goto c
	}
	k = h
	goto f
h:
	Fn1201(m, 14, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
i:
	o = z
	goto j
k:
	p = B
	goto l
m:
	Fn1201(m, 11, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1606(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, d, l, n, o, c, p, q, r, s, t int32
	var e, u, f, v, w, x, y, z, A int32
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9164328
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	i = Fn9560(m, h, 8625302, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = Fn12180(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	Fn9533(m, 2, 8761980, 0)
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
	Fn12184(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = Fn12416(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	Fn1201(m, 11, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	r = Fn12622(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = r
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	e = Fn1540(m, l1, t, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 9927344
	v = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(v)
	w = Fn1566(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = w
	goto b
}
func Fn1756(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	_ = p
	c = m.G0
	b = c - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+6)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+11)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+13)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+14)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+15)))
	*(*int32)(unsafe.Add(a, uint32(b+40))) = o
	*(*int32)(unsafe.Add(a, uint32(b+36))) = n
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l
	*(*int32)(unsafe.Add(a, uint32(b+28))) = k
	*(*int32)(unsafe.Add(a, uint32(b+24))) = j
	*(*int32)(unsafe.Add(a, uint32(b+20))) = i
	*(*int32)(unsafe.Add(a, uint32(b+16))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	p = Fn9111(m, l0, l1, 9012424, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1985(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, r, s, h, t, u, v, w, x, y, i, z, j, c, d, k int32
	var l, e, f, A, B, C, D, E, F, G, H, I, n, o, J, g int32
	var p, q, K, L int32
	b = Fn2036(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
d:
	return
a:
	return
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[13])))
	if s != 0 {
		goto e
	}
	h = 65535
f:
	Fn2044(m, h, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn2044(m, u, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn2044(m, w, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn1984(m, l0, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < i {
		goto g
	}
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.T0[K].(func(*base.Module, int32))(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
e:
	h = 65534
	goto f
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = i
	c = 0
	d = z
i:
	if 0 < d {
		goto j
	}
	g = j
	p = d
k:
	q = c + 1
	if q < g {
		j = g
		c = q
		d = p
		goto i
	}
	goto h
j:
	k = 0
	l = c << 2
	e = k
	f = k
l:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[13])))
	if A != 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F+l)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+f))))
	Fn2043(m, H, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	n = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n < o {
		e = e + 4
		f = n
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = J
	p = o
	goto k
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	C = *(*int32)(unsafe.Add(a, uint32(B+l)))
	D = *(*int32)(unsafe.Add(a, uint32(C+e)))
	Fn2045(m, D, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2007(m *base.Module, l0 float64, l1 float64) float64 {
	var d, e, f, a, g, h, b, i, j, c, k, l float64
	if base.F64_gt(l0, float64(2)) != 0 {
		l = float64(0)
	} else {
		d = float64(0)
		if base.F64_le(l0, d) != 0 {
			e = d
		} else {
			e = base.F64_mul(base.F64_mul(l0, base.F64_mul(l0, l0)), float64(6))
		}
		f = float64(0)
		a = base.F64_add(l0, float64(2))
		if base.F64_le(a, f) != 0 {
			g = f
		} else {
			g = base.F64_mul(a, base.F64_mul(a, a))
		}
		h = float64(0)
		b = base.F64_add(l0, float64(1))
		if base.F64_le(b, h) != 0 {
			i = h
		} else {
			i = base.F64_mul(base.F64_mul(b, base.F64_mul(b, b)), float64(4))
		}
		j = float64(0)
		c = base.F64_add(l0, float64(-1))
		if base.F64_le(c, j) != 0 {
			k = j
		} else {
			k = base.F64_mul(base.F64_mul(c, base.F64_mul(c, c)), float64(4))
		}
		l = base.F64_mul(base.F64_sub(base.F64_add(e, base.F64_sub(g, i)), k), float64(0.1666666716337204))
	}
	return l
}
func Fn2035(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, g, h, o, p, q, r, s, i, b, d, t, c, u, j int32
	var k, v, e, w, x, f, y int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = n + l2
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g <= h {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p == 0 {
		goto a
	}
	q = Fn2084(m, h, 2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 1
	b = g << (uint(i) % 32)
	d = Fn9502(m, s, i, b, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if d != 0 {
		goto e
	}
	c = Fn9497(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if c == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k != 0 {
		goto g
	}
h:
	Fn9438(m, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	e = c
c:
	if l2 != 0 {
		goto i
	}
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = x + l2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f <= y {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	return
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = o
	goto c
b:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	e = d
	goto c
g:
	base.MemoryCopy(m, c, j, k)
	goto h
i:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryCopy(m, e+w, l1, l2)
	goto j
}
func Fn2065(m *base.Module, l0 int32) int32 {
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
	f = Fn2053(m, n+c, 4096-c, o)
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
func Fn2088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, i, b, j, l, n, o, p, q, r, s int32
	var t, u, k int32
	switch l1 - 15 {
	case 0, 1:
		goto a
	default:
		k = 0
	case 9:
		goto b
	case 17:
		goto c
	}
d:
	return k
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	k = r | ((s^-1)&254<<23 | t<<16 | u<<8)
	goto d
b:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	return o | (p<<8 | q<<16)
a:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	e = 31
	f = base.I32_div_u_s(int32(uint32(c)>>2)&e*255, e)
	if l2 != 0 {
		goto e
	}
	i = f << 16
f:
	b = 31
	j = 255
	l = base.I32_div_u_s(int32(uint32(d|c<<8)>>5)&b*j, b)
	n = base.I32_div_u_s(d&b*j, b)
	return i + l<<8 + n
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	g = 0
	if g <= base.I32_extend8_s(c) {
		goto g
	}
	h = g
h:
	i = f<<16 + h
	goto f
g:
	h = 2130706432
	goto h
}
func Fn2330(m *base.Module, l0 int32) {
	a := m.M
	var k, b, f, l, c, d, g, n, o, p, q, e, h, i, j, r int32
	var s, t, u, v int32
	k = m.G0
	b = k - 2096
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[15]))
	if f == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[16]))
	c = b + 48
	d = l + 20
	g = f * 24
c:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d-12))))
	if n != 0 {
		goto d
	}
	e = c
e:
	h = 24
	i = g - h
	if i != 0 {
		c = e
		d = d + h
		g = i
		goto c
	}
	j = e
f:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(r)
	Fn7596(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8928772
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8446839
	Fn7598(m, 2, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8545991
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 48
	Fn7598(m, 2, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn7599(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.G0 = b + 2096
	return
b:
	j = b + 48
	goto f
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 16
	p = Fn9109(m, c, b+2096-c, 9291219, b+32)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		e = p + c
		goto e
	}
a:
	return
}
func Fn2340(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	Fn8924(m, 0, 8, 9241924, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	return
i:
	Fn9533(m, 3, 9235878, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
h:
	g = 0
	Fn8924(m, g, 2, 8756486, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
e:
	f = 0
	Fn8924(m, f, 2, 8935140, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
f:
	e = 0
	Fn8924(m, e, 8, 8755151, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
g:
	d = 0
	Fn8924(m, d, 8, 8755197, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	Fn8924(m, 0, 2, 8895640, b+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
c:
	c = 0
	Fn8924(m, c, 2, 8598397, c)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto a
	}
b:
	return
}
func Fn2463(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, d, o, p, q, b, h, i, r, s, t, u, v, w, x, y int32
	var j, e, z, k, A, c, B, C, D, E, F, G, H, I, l, f int32
	var J, g int32
	n = m.G0
	d = n - 32
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	p = *(*int32)(unsafe.Add(a, _consts[18]))
	if p == o {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if q <= 0 {
		goto f
	}
g:
	b = *(*int32)(unsafe.Add(a, uint32(d)+28))
	h = 0
	i = base.B2i32(b <= h)
	if i == h {
		goto h
	}
i:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = k
	A = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if A <= k {
		goto j
	}
k:
	c = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if c <= 0 {
		g = i
		goto c
	}
	if uint32(c) <= 31 {
		goto l
	}
	if uint32(c+128) <= 8 {
		goto m
	}
	if uint32(c-65536) <= 34 {
		goto n
	}
	if uint32(c-65792) <= 32 {
		goto o
	}
	if uint32(c-66048) <= 13 {
		goto p
	}
	if uint32(c-66304) <= 21 {
		goto q
	}
	if uint32(c-66560) <= 8 {
		goto r
	}
	if c&-2 == 66816 {
		goto s
	}
	l = 9005711
t:
	f = l
a:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	Fn2451(m, l0, c, 8576972, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	g = 0
c:
	m.G0 = d + 32
	return g
e:
	g = 1
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 1835
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l0
	goto g
h:
	if uint32(b) <= 31 {
		goto u
	}
	if uint32(b+128) <= 8 {
		goto v
	}
	if uint32(b-65536) <= 34 {
		goto w
	}
	if uint32(b-65792) <= 32 {
		goto x
	}
	if uint32(b-66048) <= 13 {
		goto y
	}
	if uint32(b-66304) <= 21 {
		goto z
	}
	if uint32(b-66560) <= 8 {
		goto A
	}
	if b&-2 == 66816 {
		goto B
	}
	j = 9005711
C:
	e = j
b:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	Fn2451(m, l0, b, 8576972, d+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	goto i
u:
	r = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[19])))
	e = r
	goto b
v:
	s = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[20])))
	e = s
	goto b
w:
	t = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[21])))
	e = t
	goto b
x:
	u = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[22])))
	e = u
	goto b
y:
	v = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[23])))
	e = v
	goto b
z:
	w = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[24])))
	e = w
	goto b
A:
	x = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[25])))
	e = x
	goto b
B:
	y = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[26])))
	j = y
	goto C
d:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1836
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = l0
	goto k
l:
	B = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[19])))
	f = B
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[20])))
	f = C
	goto a
n:
	D = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[21])))
	f = D
	goto a
o:
	E = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[22])))
	f = E
	goto a
p:
	F = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[23])))
	f = F
	goto a
q:
	G = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[24])))
	f = G
	goto a
r:
	H = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[25])))
	f = H
	goto a
s:
	I = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[26])))
	l = I
	goto t
}
func Fn2475(m *base.Module, l0 int32) int32 {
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
	b = Fn9485(m, (aD-int32(uint32(aE^-1)>>30)&1)<<4+104)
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
	Fn11593(m, h, l0)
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
	ac = 25536356
l:
	*(*int64)(unsafe.Add(a, uint32(ac))) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aP = Fn11249(m, aO+44, 8725329, 11)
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
	aR = Fn11249(m, ad+44, 8725341, 13)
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
func Fn2496(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, k, b, l, n, o, p, f, q, r, s, g, h, t, c, i int32
	var u, v, w, d, x, y, z, j, A, B, C int32
	e = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	Fn2371(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if o == 8 {
		goto c
	}
	f = 0
d:
	q = Fn9561(m, n, f, 9067766, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	h = g - 32
	Fn2371(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(g-24)))
	if c == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+64))
	d = m.T0[w].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	j = m.T0[z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	Fn2592(m, l1, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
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
	Fn11869(m, i, 8597651, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
g:
	Fn2377(m, h, 7, 8621747)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2603(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, r, b, s, t, u, v, j, w, x, y, f, k, z, c, l int32
	var A, d, B, n, o, C, D, g, E, F, G, H, I int32
	var e, p, q, h float64
	i = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	Fn2371(m, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	v = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if u == 8 {
		goto e
	}
	j = 0
f:
	w = Fn9561(m, t, j, 8948481, b)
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
	Fn2371(m, k)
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
	*(*int32)(unsafe.Add(a, _consts[29])) = G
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
	Fn11869(m, l, 8621991, l)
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
	C = Fn25718(m, e)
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
	Fn2379(m, k, 8926012)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn2619(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, j, b, k, l, n, o, e, p, q, r, c, f, s, g, h int32
	var t, u, i, v, w, x int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Fn2371(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if n == 8 {
		goto c
	}
	e = 0
d:
	p = Fn9561(m, l, e, 9067766, b)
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
	Fn2371(m, f)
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
	*(*int32)(unsafe.Add(a, _consts[29])) = v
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
	Fn11869(m, h, 8621991, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	Fn2379(m, f, 8923226)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2630(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, k, b, l, n, o, p, g, q, r, s, c, h, t, d, i int32
	var u, e, v, w, x, y, z, A, B, j int32
	f = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	Fn2371(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if o == 8 {
		goto c
	}
	g = 0
d:
	q = Fn9561(m, n, g, 9067766, b)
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
	Fn2371(m, h)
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
	*(*int32)(unsafe.Add(a, _consts[29])) = z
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
	Fn11869(m, i, 8621991, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	Fn2379(m, h, 8879369)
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
func Fn2642(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, b, j, k, l, n, e, o, p, q, r, f, s, t, g int32
	var u, c, h, v, w, x, y int32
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
	n = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if l == 8 {
		goto c
	}
	e = 0
d:
	o = Fn9561(m, k, e, 8719011, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 3 <= uint32(q) {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn2371(m, g-16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if c == 0 {
		goto f
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c)+141)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	y = w&65528 | x&7
	*(*uint16)(unsafe.Add(a, uint32(c)+141)) = uint16(y)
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
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if r == 8 {
		goto g
	}
	f = 2
h:
	Fn9533(m, f, 9120697, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
g:
	f = 1
	goto h
f:
	h = 0
	Fn11869(m, h, 8621991, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2653(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, j, b, k, l, n, o, f, p, q, r, c, g, s, h, i int32
	var t, d, u, v, w, x int32
	var y float64
	e = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn2371(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if n == 8 {
		goto c
	}
	f = 0
d:
	p = Fn9561(m, l, f, 8948481, b)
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
	Fn2371(m, g)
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
	Fn23256(m, h, y, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[29])) = v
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
	Fn11869(m, i, 8621991, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	Fn2379(m, g, 8879344)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2655(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, o, b, p, q, r, s, f, t, u, v, g, w, h, i, x int32
	var c, j, y, k, l, z, A, d, n int32
	e = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn2371(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if r == 8 {
		goto d
	}
	f = 0
e:
	t = Fn9561(m, q, f, 8719011, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn2371(m, g-16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if h == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j = *(*int32)(unsafe.Add(a, uint32(h)+244))
	y = base.B2i32(c < j)
	k = c & 3
	l = y & base.B2i32(k == 0)
	if c < j {
		d = l
		goto b
	}
	if k != 0 {
		d = l
		goto b
	}
	z = base.I32_rem_s(c, int32(100))
	if z != 0 {
		d = 1
		goto b
	}
	A = base.I32_rem_s(c, int32(400))
	d = base.B2i32(A == 0)
b:
	if d != 0 {
		goto g
	}
	n = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
c:
	m.G0 = b + 32
	return
a:
	return
d:
	f = l0 + 16
	goto e
f:
	i = 0
	Fn11869(m, i, 8621991, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
g:
	n = 3
	goto h
}
func Fn2853(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, r, c, s, f, t, g, u, e, v, h, i, w, x, j, k int32
	var l, n, y, z, b, o, A, B, C, p, q int32
	d = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	Fn2371(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != f {
		goto d
	}
	e = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 4 {
		goto e
	}
	i = 1
	w = Fn9548(m, e, c+12, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	j = e
	k = 9
	l = i
g:
	n = 0
	Fn9525(m, k, l, n, n, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	return
a:
	return
c:
	if b <= 4095 {
		goto i
	}
	if 4122 < uint32(b) {
		goto b
	}
	o = b * 20
	A = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[31])))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, o+24226528, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = B
j:
	q = p
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	goto h
f:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = z
	goto c
d:
	g = 1
	Fn9524(m, g, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = d
	k = f
	l = d
	goto g
e:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	b = h
	goto c
b:
	q = -1
	goto k
i:
	if uint32(b) < 76 {
		p = 1
		goto j
	}
	goto b
	goto b
}
func Fn2877(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, c, j, k, l, a, n, e, o, p, q, d, f, r, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	Fn2371(m, 0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = Fn2847(m, l0, c+12)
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
		d = 4756
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[32]))))
	q = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[33]))))
	d = a&31 + q<<2
a:
	f = 1
	r = int32(*(*uint16)(unsafe.Add(b, uint32(d<<(uint(f)%32))+uint32(_consts[33]))))
	if r&31 == f {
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
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[33]))))
	d = a&31 + n<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[33]))))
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
	var h, c, i, j, k, a, l, e, n, o, p, d, q, f, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	Fn2371(m, 0)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = Fn2847(m, l0, c+12)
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
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[32]))))
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+o<<1)+uint32(_consts[33]))))
	d = a&31 + p<<2
a:
	q = int32(*(*uint16)(unsafe.Add(b, uint32(d<<1)+uint32(_consts[33]))))
	if q&31 == 3 {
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
	l = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[33]))))
	d = a&31 + l<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[33]))))
	d = a&31 + n<<2
	goto a
i:
	e = 640
	goto j
f:
	f = 3
	goto g
}
func Fn2880(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, c, j, k, l, a, n, e, o, p, q, d, f, r, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	Fn2371(m, 0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = Fn2847(m, l0, c+12)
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
		d = 4756
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[32]))))
	q = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[33]))))
	d = a&31 + q<<2
a:
	f = 1
	r = int32(*(*uint16)(unsafe.Add(b, uint32(d<<(uint(f)%32))+uint32(_consts[33]))))
	if int32(base.Ui32(int32(62))>>(uint(r)%32))&f != 0 {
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
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[33]))))
	d = a&31 + n<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[33]))))
	d = a&31 + o<<2
	goto a
i:
	e = 640
	goto j
f:
	g = 3
	goto g
}
func Fn2881(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, c, j, k, l, a, n, e, o, p, q, d, f, r, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	Fn2371(m, 0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = Fn2847(m, l0, c+12)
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
		d = 4756
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[32]))))
	q = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[33]))))
	d = a&31 + q<<2
a:
	f = 1
	r = int32(*(*uint16)(unsafe.Add(b, uint32(d<<(uint(f)%32))+uint32(_consts[33]))))
	if int32(base.Ui32(int32(574))>>(uint(r)%32))&f != 0 {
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
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[33]))))
	d = a&31 + n<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[33]))))
	d = a&31 + o<<2
	goto a
i:
	e = 640
	goto j
f:
	g = 3
	goto g
}
func Fn2884(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, c, j, k, l, a, n, e, o, p, q, d, f, r, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	Fn2371(m, 0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = Fn2847(m, l0, c+12)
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
		d = 4756
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[32]))))
	q = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[33]))))
	d = a&31 + q<<2
a:
	f = 1
	r = int32(*(*uint16)(unsafe.Add(b, uint32(d<<(uint(f)%32))+uint32(_consts[33]))))
	if int32(base.Ui32(int32(-389122))>>(uint(r)%32))&f != 0 {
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
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[33]))))
	d = a&31 + n<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[33]))))
	d = a&31 + o<<2
	goto a
i:
	e = 640
	goto j
f:
	g = 3
	goto g
}
func Fn2886(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, c, i, j, k, a, l, e, n, o, p, d, q, f, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	Fn2371(m, 0)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = Fn2847(m, l0, c+12)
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
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[32]))))
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+o<<1)+uint32(_consts[33]))))
	d = a&31 + p<<2
a:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(d<<1)+uint32(_consts[33]))))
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
	l = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[33]))))
	d = a&31 + l<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[33]))))
	d = a&31 + n<<2
	goto a
i:
	e = 640
	goto j
f:
	f = 3
	goto g
}
func Fn2890(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, c, j, k, l, a, n, e, o, p, q, d, f, r, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	Fn2371(m, 0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = Fn2847(m, l0, c+12)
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
		d = 4756
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[32]))))
	q = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[33]))))
	d = a&31 + q<<2
a:
	f = 1
	r = int32(*(*uint16)(unsafe.Add(b, uint32(d<<(uint(f)%32))+uint32(_consts[33]))))
	if int32(base.Ui32(int32(122880))>>(uint(r)%32))&f != 0 {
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
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[33]))))
	d = a&31 + n<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[33]))))
	d = a&31 + o<<2
	goto a
i:
	e = 640
	goto j
f:
	g = 3
	goto g
}
func Fn2892(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, c, j, k, l, a, n, e, o, p, q, d, f, r, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	Fn2371(m, 0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = Fn2847(m, l0, c+12)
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
		d = 4756
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[32]))))
	q = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[33]))))
	d = a&31 + q<<2
a:
	f = 1
	r = int32(*(*uint16)(unsafe.Add(b, uint32(d<<(uint(f)%32))+uint32(_consts[33]))))
	if int32(base.Ui32(int32(-491522))>>(uint(r)%32))&f != 0 {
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
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[33]))))
	d = a&31 + n<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[33]))))
	d = a&31 + o<<2
	goto a
i:
	e = 640
	goto j
f:
	g = 3
	goto g
}
func Fn2893(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, c, j, k, l, a, n, e, o, p, q, d, f, r, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	Fn2371(m, 0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = Fn2847(m, l0, c+12)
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
		d = 4756
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[32]))))
	q = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[33]))))
	d = a&31 + q<<2
a:
	f = 1
	r = int32(*(*uint16)(unsafe.Add(b, uint32(d<<(uint(f)%32))+uint32(_consts[33]))))
	if int32(base.Ui32(int32(4030))>>(uint(r)%32))&f != 0 {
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
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[33]))))
	d = a&31 + n<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[33]))))
	d = a&31 + o<<2
	goto a
i:
	e = 640
	goto j
f:
	g = 3
	goto g
}
func Fn2898(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, c, j, k, l, a, n, e, o, p, q, d, f, r, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	Fn2371(m, 0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = Fn2847(m, l0, c+12)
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
		d = 4756
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[32]))))
	q = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[33]))))
	d = a&31 + q<<2
a:
	f = 1
	r = int32(*(*uint16)(unsafe.Add(b, uint32(d<<(uint(f)%32))+uint32(_consts[33]))))
	if int32(base.Ui32(int32(37748798))>>(uint(r)%32))&f != 0 {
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
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[33]))))
	d = a&31 + n<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[33]))))
	d = a&31 + o<<2
	goto a
i:
	e = 640
	goto j
f:
	g = 3
	goto g
}
func Fn3043(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, h, i, f, j, c, k, l, n, o, p, q, r, b, s, t int32
	var u, v, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	switch h - 10 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
a:
	t = Fn3010(m, l0, 2134, 2135, l2, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t != 0 {
		goto g
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	g = 1
h:
	d = g
d:
	return d
f:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch f - 43 {
	case 0:
		goto i
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto a
	case 19:
		b = 2
		goto c
	default:
	}
	switch f - 124 {
	case 0:
		goto j
	default:
		goto a
	case 2:
		goto k
	}
e:
	Fn3067(m, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
		d = 1
		goto d
	}
b:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	Fn3067(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn3113(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if c == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if p != 12 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != 124 {
		goto a
	}
	Fn3067(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	b = 5
	goto c
k:
	b = 4
	goto c
i:
	b = 3
	goto c
l:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+52))
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = n
	d = 1
	goto d
g:
	g = 1
	goto h
}
func Fn3359(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, c, j, k, l, d, e, n, f, o, p, q, r, g int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N int32
	_, _, _, _, _, _ = j, w, z, C, F, K
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto c
	}
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if b == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if c != 0 {
		goto d
	}
	d = b
e:
	e = d - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = e
	if e != 0 {
		goto b
	}
	if l0 != 0 {
		goto f
	}
b:
	N = m.G0
	m.G0 = N + 32
	return 0
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = Fn3359(m, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
		l = *(*int32)(unsafe.Add(a, uint32(l0)+144))
		d = l
		goto e
	}
a:
	return 0
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if n == 0 {
		goto g
	}
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	I = Fn2945(m, H, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = I
	K = Fn3532(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if f&1 != 0 {
		goto i
	}
	g = f
j:
	if g&2 != 0 {
		goto k
	}
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = Fn2980(m, v, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	z = Fn2962(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = Fn2962(m, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	F = Fn3532(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto h
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = Fn2972(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	r = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	g = r
	goto j
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = Fn2972(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t
	goto l
}
func Fn3588(m *base.Module) {
	a := m.M
	var ad, g, ae, k, af, l, ag, d, ah, ai, H, aj, n, ak, o, al int32
	var p, am, b, c, I, J, q, e, r, f, K, s, L, N, h, i int32
	var O, P, an, Q, ao, ap, R, aq, ar, S, as, at, T, au, av, U int32
	var aw, ax, ay, az, V, W, X, Y, aA, aB, t, u, v, w, aC, aD int32
	var Z, x, y, z, aa, A, B, aE, aF, ab, ac, C, D, E, aG, F int32
	var aH, G, aI, j, aJ, aK, aL int32
	_ = aK
	ad = m.G0
	g = ad - 16
	m.G0 = g
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if ae == 0 {
		goto n
	}
o:
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if ak != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[36]))
	if o != 0 {
		goto p
	}
q:
	p = *(*int32)(unsafe.Add(a, _consts[37]))
	if p != 0 {
		goto r
	}
s:
	b = 9164328
e:
	c = Fn27955(m, b)
	a = m.M
	if c != 4 {
		goto f
	}
	I = 8512440
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if J == 0 {
		goto t
	}
	q = b + 1
	e = I
	r = 3
	f = J
u:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if f != K {
		h = e
		i = f
		goto b
	}
	if K == 0 {
		h = e
		i = f
		goto b
	}
	if r == 0 {
		h = e
		i = f
		goto b
	}
	s = 1
	L = e + s
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if N != 0 {
		q = q + s
		e = L
		r = r - s
		f = N
		goto u
	}
	h = L
	i = 0
b:
	O = h
	P = i
v:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if P-an != 0 {
		goto f
	}
	E = 22736532
w:
	*(*int32)(unsafe.Add(a, _consts[38])) = E
	*(*int32)(unsafe.Add(a, _consts[39])) = E
d:
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if aG == 0 {
		goto x
	}
y:
	m.G0 = g + 16
	return
n:
	k = *(*int32)(unsafe.Add(a, _consts[41]))
	if k != 0 {
		goto z
	}
A:
	l = *(*int32)(unsafe.Add(a, _consts[37]))
	if l != 0 {
		goto B
	}
C:
	d = 9164328
g:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ah != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	Fn8924(m, 8754080, 2, 8751537, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto h
	}
	n = 22730240
F:
	*(*int32)(unsafe.Add(a, _consts[42])) = n
	*(*int32)(unsafe.Add(a, _consts[43])) = n
	goto o
z:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if af != 0 {
		d = k
		goto g
	}
	goto A
B:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ag != 0 {
		d = l
		goto g
	}
	goto C
D:
	ai = Fn27955(m, d)
	a = m.M
	H = Fn3935(m, d, ai)
	a = m.M
	if H != 0 {
		n = H
		goto F
	}
	goto E
h:
	return
f:
	Q = c - 2
	if 21 < uint32(Q) {
		goto a
	}
	switch Q {
	case 0:
		U = c
		goto G
	case 1, 2:
		T = c
		goto H
	case 3:
		S = c
		goto I
	case 4:
		R = c
		goto J
	default:
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[44]))))
	R = c + ap
J:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[44]))))
	S = R + ar
I:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[44]))))
	T = S + at
H:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[44]))))
	U = T + av
G:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b+c-1))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[44]))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[44]))))
	V = ax + (U + az)
	if 108 < uint32(V) {
		goto a
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(V)+uint32(_consts[45]))))
	if W < 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[46])))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aA = Fn27955(m, Y)
	a = m.M
	if aA != c {
		goto a
	}
	aB = Fn27956(m, Y, b, c)
	a = m.M
	if aB == 0 {
		C = X
		goto i
	}
a:
	t = *(*int32)(unsafe.Add(a, _consts[46]))
	if t != 0 {
		goto K
	}
L:
	C = 0
i:
	D = C
M:
	if D == 0 {
		goto d
	}
	E = D
	goto w
p:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if al != 0 {
		b = o
		goto e
	}
	goto q
r:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if am != 0 {
		b = p
		goto e
	}
	goto s
t:
	O = I
	P = 0
	goto v
K:
	u = t
	v = 25486388
N:
	w = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if w == 0 {
		goto j
	}
	aC = Fn27955(m, w)
	a = m.M
	if aC != c {
		goto j
	}
	aD = Fn27956(m, w, b, c)
	a = m.M
	if aD == 0 {
		C = u
		goto i
	}
j:
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if Z != 0 {
		u = Z
		v = v + 4
		goto N
	}
	x = 25486384
	y = t
O:
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if z == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	if aa == 0 {
		goto c
	}
	A = aa
	B = z + 4
P:
	aE = Fn27955(m, A)
	a = m.M
	if aE != c {
		goto k
	}
	aF = Fn27956(m, b, A, c)
	a = m.M
	if aF != 0 {
		goto k
	}
	D = y
	goto M
c:
	ac = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if ac != 0 {
		x = x + 4
		y = ac
		goto O
	}
	goto L
k:
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	if ab != 0 {
		A = ab
		B = B + 4
		goto P
	}
	goto c
x:
	F = *(*int32)(unsafe.Add(a, _consts[47]))
	if F != 0 {
		goto Q
	}
R:
	G = *(*int32)(unsafe.Add(a, _consts[37]))
	if G != 0 {
		goto S
	}
l:
	j = 9164328
m:
	aJ = Fn27955(m, j)
	a = m.M
	aK = Fn3602(m, j, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto h
	}
	goto y
Q:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aH != 0 {
		j = F
		goto m
	}
	goto R
S:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aI != 0 {
		j = G
		goto m
	}
	goto l
	goto l
}
func Fn3679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, c, n, h, o, p, e, q, f, r, b, i, s, d, t, j int32
	var k, u, g int32
	l = m.G0
	c = l - 16
	m.G0 = c
	if l1 == 0 {
		goto e
	}
	Fn8924(m, 8754080, 8192, 8911523, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l1 != 0 {
		goto f
	}
	h = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l2+l3))) = h
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if o == 0 {
		goto b
	}
	p = 1
	*(*uint8)(unsafe.Add(a, _consts[34])) = uint8(p)
	d = l1 + 16
h:
	t = Fn27955(m, d)
	a = m.M
	j = Fn3935(m, d, t)
	a = m.M
	if j != 0 {
		g = j
		goto i
	}
	k = d
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	Fn8924(m, 8754080, 2, 8751537, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 22730240
i:
	*(*int32)(unsafe.Add(a, _consts[42])) = g
	*(*int32)(unsafe.Add(a, _consts[43])) = g
	m.G0 = c + 16
	return 0
b:
	e = *(*int32)(unsafe.Add(a, _consts[41]))
	if e != 0 {
		goto k
	}
l:
	f = *(*int32)(unsafe.Add(a, _consts[37]))
	if f != 0 {
		goto m
	}
c:
	b = 9164328
d:
	i = 0
	*(*uint8)(unsafe.Add(a, _consts[34])) = uint8(i)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if s == i {
		k = b
		goto j
	}
	d = b
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(l2+l3))) = 0
	goto b
a:
	return 0
f:
	h = l1 + 16
	goto g
k:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if q != 0 {
		b = e
		goto d
	}
	goto l
m:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if r != 0 {
		b = f
		goto d
	}
	goto c
	goto c
}
func Fn3810(m *base.Module, l0 int32) int32 {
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
func Fn3870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var p, q, c, f, r, j, s, k, l, n, t, u, d, v, g, e int32
	var a, h, w, i, o int32
	p = 0
	q = base.B2i32(l3 != p)
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	r = f & -4
	j = c + r
	if r == p {
		goto c
	}
	if l3 == 0 {
		e = c
		a = l2
		h = q
		goto a
	}
	s = l2 + l3<<2
	k = c
	l = l2
d:
	n = *(*int32)(unsafe.Add(b, uint32(k)))
	t = 8
	*(*int32)(unsafe.Add(b, uint32(l))) = int32(uint32((n^base.I32_rotr(n, int32(16)))&-16711936)>>(uint(t)%32)) ^ base.I32_rotr(n, t)
	u = 4
	d = l + u
	v = base.B2i32(uint32(d) < uint32(s))
	g = k + u
	if uint32(j) <= uint32(g) {
		e = g
		a = d
		h = v
		goto a
	}
	if uint32(d) < uint32(s) {
		k = g
		l = d
		goto d
	}
	e = g
	a = d
	h = v
a:
	if e != j {
		i = e
		o = a
		goto b
	}
	w = 0
	if h&base.B2i32(f&3 != w) == w {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	i = c + f
	o = a + 4
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	*(*int32)(unsafe.Add(b, uint32(l1))) = c + f - i
	return (o - l2) >> 2
c:
	e = c
	a = l2
	h = q
	goto a
e:
	i = j
	o = a
	goto b
}
func Fn3960(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, e, l, n, o, c, d, p, q, r, s, t int32
	var u, v, f, w, g, x, y, z int32
	h = m.G0
	b = h - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if j == 8 {
		goto c
	}
	e = 0
d:
	l = Fn9561(m, i, e, 9067766, b+32)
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
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+80))
	g = m.T0[w].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g == 0 {
		goto g
	}
	Fn9571(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn3961(m, l1, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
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
	Fn11869(m, 0, 8914978, b)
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
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn3969(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, e, l, n, o, c, d, p, q, r, s, t int32
	var u, v, f, w, x, y, z, A, g, B, C int32
	_ = x
	h = m.G0
	b = h - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if j == 8 {
		goto c
	}
	e = 0
d:
	l = Fn9561(m, i, e, 9067766, b+32)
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
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+108))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, f, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	g = A - 8
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn9438(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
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
	Fn11869(m, 0, 8914978, b)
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
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3999(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, e, k, l, n, c, d, o, p, q, r, s int32
	var t, u, v, f, w, x, y, z int32
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if i == 8 {
		goto c
	}
	e = 0
d:
	k = Fn9561(m, h, e, 9067766, b+32)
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
	Fn11869(m, 0, 8914978, b)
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
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4002(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, e, k, l, n, c, d, o, p, q, r, s int32
	var t, u, v, f, w, x, y, z int32
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if i == 8 {
		goto c
	}
	e = 0
d:
	k = Fn9561(m, h, e, 9067766, b+32)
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
	Fn11869(m, 0, 8914978, b)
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
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = Fn27955(m, k)
	a = m.M
	c = Fn9485(m, b&-8+24)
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
	Fn11869(m, 0, 8914978, e)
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
	Fn11869(m, i, 8479398, i)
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
func Fn4091(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = Fn27955(m, k)
	a = m.M
	c = Fn9485(m, b&-8+24)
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
	Fn11869(m, 0, 8914978, e)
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
	Fn11869(m, i, 8479398, i)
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
func Fn4116(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn11256(m, E+1)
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
	O = Fn27942(m, f+16, b+16, w)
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
	U = Fn11283(m, q, b, A)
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
	z = Fn11550(m, l0, b, 3, 0, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if z == 25636024 {
		goto b
	}
	A = z
	goto o
j:
	I = Fn11765(m, b)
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
func Fn4191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, r, g, c, h, i, j, d, k, l, e, s, n, o, b, p int32
	var t, u, v, w, x, f, y int32
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g&4194304 != 0 {
		goto f
	}
	if g&16777216 == 0 {
		goto a
	}
	o = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == o {
		f = o
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[50]))
	t = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if uint32(b) < uint32(t) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(p)+132))
	if uint32(u) <= uint32(b) {
		goto c
	}
	v = Fn4176(m, b, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	f = v
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
a:
	y = m.G0
	m.G0 = y + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto g
	}
	d = 0
h:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k == 0 {
		goto a
	}
	l = d + 4
	e = l
i:
	Fn4191(m, e, l1, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	n = e + 8
	if uint32(n) < uint32(l+k<<3) {
		e = n
		goto i
	}
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	i = c - h
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if c != h {
		goto j
	}
	j = 0
k:
	d = j
	goto h
j:
	j = i + l3
	goto k
d:
	return
c:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	f = b - x
	goto b
}
func Fn4367(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, l, n, o, p, q, r, s, t, u, v, w, e, g, h int32
	var x, y, f, i, z, c, A, B, C, D, E, F, G, j, b int32
	d = 0
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if k&33 != 1 {
		b = d
		goto a
	}
	l = Fn4361(m, l0, 4)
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
	v = Fn4361(m, l0, 5)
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
	Fn11796(m, C+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Fn4368(m, l0, E+8, F, c+52)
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
	t = Fn4357(m, l0)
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
func Fn4379(m *base.Module, l0 int32, l1 int32) {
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
	J = Fn11253(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	h = e - 80
	Fn9592(m, l1, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = 9209722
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
	Fn9587(m, l1)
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
	Fn9523(m)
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
	Fn11869(m, 0, 8893807, d)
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
func Fn4391(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, f, n, g, h, o, p, i, q, b, r, s, j, t, u int32
	var k, d, v, w, x, y, z, e int32
	l = m.G0
	c = l - 16
	m.G0 = c
	if l2 != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = g - 24
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if o == 0 {
		goto e
	}
	b = Fn9493(m, 1, 96)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn11458(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 22754832
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 776
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	k = g - 88
	d = 0
	v = Fn4366(m, k, b+80, d, d, d, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		e = b
		goto b
	}
	x = Fn27948(m, g-80, 9209722)
	a = m.M
	if x != 0 {
		goto f
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	e = b
b:
	m.G0 = c + 16
	return e
d:
	f = 0
	Fn11869(m, f, 8870425, f)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		e = f
		goto b
	}
a:
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 16
	i = 0
	Fn11869(m, i, 8893807, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = i
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn4327(m, y, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4797(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, s, f, g, h, t, i, j, k, l, u, v, n, o int32
	var w, x, p, y, q, z, A, b, B, C, r, D, E int32
	_, _ = z, D
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(c) {
		goto d
	}
	g = 0
	if c == g {
		n = g
		goto b
	}
	h = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 7 {
		goto e
	}
	i = 9
	j = 1
	k = h
	l = 6
f:
	Fn9525(m, i, j, 0, l, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(o)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	p = *(*int32)(unsafe.Add(a, uint32(o-x)))
	if p == 0 {
		goto g
	}
	b = p + 24
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if B != 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = base.B2i32(C != 0)
i:
	if r != 0 {
		goto j
	}
c:
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	n = v
	goto b
d:
	d = 1
	e = 0
	Fn9524(m, e, d)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		f = 0
		i = d
		j = e
		k = f
		l = f
		goto f
	}
a:
	return
g:
	y = *(*int32)(unsafe.Add(a, _consts[51]))
	q = 0
	z = Fn10001(m, y, q, 8490946, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
h:
	r = 1
	goto i
j:
	D = Fn4820(m, b, l1, n, 8994954)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var n, d, o, p, q, r, g, h, s, t, e, i, u, v, j, k int32
	var w, x, b, y, z, l, A, B, f, C, D, E, c int32
	n = m.G0
	d = n - 16
	m.G0 = d
	o = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if l1 == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g == 4 {
		goto f
	}
	e = g
g:
	if e == 3 {
		goto h
	}
	j = e
i:
	if j != 2 {
		goto c
	}
	k = 2
	w = Fn11669(m, l1+16, k, 8673057, k)
	a = m.M
	if w != 0 {
		goto c
	}
	b = 1
a:
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(b)
	if l5 == 1 {
		goto j
	}
	if r == 13 {
		goto k
	}
	l = p
l:
	if (l^-1|b)&1 == 0 {
		c = -1
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if B != 13 {
		goto d
	}
m:
	f = 0
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(b)
	C = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if C != 1 {
		c = f
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if D&8 != 0 {
		c = f
		goto b
	}
	Fn11318(m, 25545332, 3679, d+15)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto n
	}
	c = f
b:
	m.G0 = d + 16
	return c
e:
	b = 0
	goto a
f:
	h = 4
	s = Fn11669(m, l1+16, h, 8779819, h)
	a = m.M
	if s != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		e = t
		goto g
	}
	b = 1
	goto a
c:
	x = Fn27927(m, l1+16)
	a = m.M
	b = base.B2i32(x != 0)
	goto a
h:
	i = 3
	u = Fn11669(m, l1+16, i, 8537793, i)
	a = m.M
	if u != 0 {
		v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		j = v
		goto i
	}
	b = 1
	goto a
d:
	*(*uint8)(unsafe.Add(a, _consts[57])) = uint8(b)
	c = 0
	goto b
o:
	*(*uint8)(unsafe.Add(a, _consts[53])) = uint8(b)
	goto d
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if z != 13 {
		goto o
	}
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(b)
	goto m
k:
	l = o
	goto l
n:
	return 0
}
func Fn4887(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = Fn9485(m, b&-8+24)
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
	u = Fn11297(m, l0+80, c)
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
	Fn9438(m, c)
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
	p = *(*int32)(unsafe.Add(a, _consts[58]))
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
	Fn27978(m, c)
	a = m.M
	goto b
}
func Fn4911(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, f, q, g, r, d, s, h, i, t, u, j, k, l, n int32
	var v, w, c, x, o, e, y int32
	p = m.G0
	b = p - 16
	m.G0 = b
	f = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != f {
		goto d
	}
	d = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 4 {
		goto e
	}
	i = 1
	t = Fn9548(m, d, b+12, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	j = i
	k = d
	l = 9
g:
	n = 0
	Fn9525(m, l, j, n, n, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	if c < 0 {
		goto h
	}
	if c != 42 {
		goto i
	}
	o = 0
j:
	if o == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 71
	e = -1
l:
	if e < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = w
	goto c
d:
	g = 1
	Fn9524(m, g, g)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		j = 0
		k = 0
		l = f
		goto g
	}
a:
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = h
	goto c
h:
	*(*int64)(unsafe.Add(a, uint32(b))) = 9223372032559808512
	Fn9533(m, 1, 8957673, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
i:
	o = c
	goto j
k:
	e = 42
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	y = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, _consts[59])) = y
	goto b
}
func Fn5482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	J = Fn11646(m, l1)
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
	i = Fn9493(m, s+L, L)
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
	Fn5441(m, l0, c, b)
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
	Fn9438(m, f)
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
	aE = int32(*(*uint16)(unsafe.Add(a, uint32((aD^int32(uint32(y&65280)>>(uint(Z)%32)))<<1)+uint32(_consts[60]))))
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
	aO = int32(*(*uint16)(unsafe.Add(a, uint32((aN^int32(uint32(I&65280)>>(uint(ar)%32)))<<1)+uint32(_consts[60]))))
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
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32((aI^int32(uint32(C&65280)>>(uint(ai)%32)))<<1)+uint32(_consts[60]))))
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
	U = int32(*(*uint16)(unsafe.Add(a, uint32((aB^int32(uint32(v&T)>>(uint(l)%32)))<<(uint(w)%32))+uint32(_consts[60]))))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32((aA^int32(uint32((U^v<<(uint(l)%32))&T)>>(uint(l)%32)))<<(uint(w)%32))+uint32(_consts[60]))))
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
	ad = int32(*(*uint16)(unsafe.Add(a, uint32((aG^int32(uint32(z&ac)>>(uint(o)%32)))<<(uint(A)%32))+uint32(_consts[60]))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32((aF^int32(uint32((ad^z<<(uint(o)%32))&ac)>>(uint(o)%32)))<<(uint(A)%32))+uint32(_consts[60]))))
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
	an = int32(*(*uint16)(unsafe.Add(a, uint32((aK^int32(uint32(E&am)>>(uint(p)%32)))<<(uint(F)%32))+uint32(_consts[60]))))
	ao = 2
	G = D + ao
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((an^E<<(uint(p)%32))&am)>>(uint(p)%32))^aL)<<(uint(F)%32))+uint32(_consts[60]))))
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
	Fn9438(m, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn5591(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, e, b, n, o, p, f, q, r, g, s, t, c, u, v, w int32
	var h, d, i, x, j, y, z, k, A int32
	l = m.G0
	e = 16
	b = l - e
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if o == 8 {
		goto d
	}
	f = 0
e:
	q = Fn9561(m, n, f, 9067766, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if s != 8 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	c = *(*int32)(unsafe.Add(a, uint32(t-8)))
	if c == 0 {
		goto b
	}
	u = Fn11253(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w <= 0 {
		goto c
	}
	h = 0
	d = h
	i = h
f:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(x+d)))
	y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn9593(m, l1, j+16, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = i + 1
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if k < A {
		d = d + 4
		i = k
		goto f
	}
c:
	m.G0 = b + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
d:
	f = l0 + e
	goto e
a:
	return
}
func Fn5907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.M
	var c, h int64
	var a, i, j, k, e, l, n, f, g, o, p, q, r, s, d int32
	c = l3
	a = Fn9493(m, 1, 40)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = l1
	switch l1 - 36 {
	case 0:
		goto d
	default:
	case 6:
		goto e
	case 7:
		goto f
	case 9:
		d = a
		goto b
	case 22:
		goto g
	}
	Fn5905(m, a, 1)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	d = 0
b:
	return d
a:
	return 0
e:
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	if c <= 0 {
		d = a
		goto b
	}
	f = base.I32_wrap_i64(c)
	g = Fn9493(m, f, 4)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = g
	p = Fn5908(m, l0, f, g, base.B2i32(l2 != 0))
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if 0 <= p {
		d = a
		goto b
	}
	Fn5905(m, a, 1)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
d:
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	e = Fn5452(m, l0, base.I32_wrap_i64(c))
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = e
	h = *(*int64)(unsafe.Add(b, uint32(a)+8))
	if h == -1 {
		d = a
		goto b
	}
	if e != 0 {
		d = a
		goto b
	}
	Fn5905(m, a, 1)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
f:
	if l2 == 0 {
		d = a
		goto b
	}
	j = Fn9495(m, l2, base.I32_wrap_i64(c))
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = j
	return a
g:
	*(*uint32)(unsafe.Add(b, uint32(a)+4)) = uint32(c)
	return a
}
func Fn5910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = Fn5545(m, l0)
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
	q = Fn5443(m, l0, 0, 1)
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
	f = Fn9240(m, s, l1, l2)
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
	v = Fn5443(m, l0, g, g)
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
	y = Fn9241(m, x)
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
	j = Fn9244(m, C, e, 1024, d+12)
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
func Fn5942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, e, i, j, k, l, n, o, p, c, q, d, r, f, s int32
	var t, u, v, w int32
	var g, x, y int64
	_ = v
	h = m.G0
	b = h - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[62])))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+158)))
	*(*uint8)(unsafe.Add(a, uint32(e)+158)) = uint8(j)
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	k = int32(*(*int8)(unsafe.Add(a, uint32(l2)+uint32(_consts[63]))))
	x = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[64])))
	l = Fn5501(m, b, e, k, x, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l < 0 {
		goto c
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o)+120)))
	if p != 1 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[65])))
	v = Fn11300(m, u, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	goto d
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 10 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if f&65280 != 0 {
		goto g
	}
h:
	Fn11796(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	y = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
g:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
	goto h
}
func Fn5961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, d, j, k, l, n, o, p, q, r, c, s, e int32
	var t, f, u, v, w, x, y int32
	var z int64
	_ = x
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[62])))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[64])))
	d = Fn5452(m, h, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	Fn5492(m, d, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9438(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q)+120)))
	if r != 1 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[65])))
	x = Fn11300(m, w, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k)+120)))
	if l != 1 {
		goto e
	}
	Fn9588(m, l2+81952, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if s != 10 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if f&65280 != 0 {
		goto g
	}
h:
	Fn11796(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	z = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
g:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
	goto h
}
func Fn6116(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, d, b, e, n, o, f, p, q, g, r, s, t, u, v int32
	var w, c, x, h, i, j, y, z int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if b == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if q == 0 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if s == 11 {
		goto f
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if h&65280 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i&15 != 8 {
		goto h
	}
	j = 0
i:
	if j == 0 {
		goto j
	}
	Fn11800(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	return
c:
	Fn9523(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[66]))
	if e != 0 {
		goto k
	}
l:
	f = 0
	Fn11869(m, f, 8491073, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return
k:
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = *(*int32)(unsafe.Add(a, _consts[67]))
	if n == o {
		goto b
	}
	goto l
e:
	g = 0
	Fn11869(m, g, 8656224, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
f:
	t = *(*int32)(unsafe.Add(a, uint32(d)+32))
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	v = Fn9564(m, b, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto b
	}
	goto g
h:
	j = i & 128
	goto i
j:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
	return
}
func Fn6140(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, z, A, B, e, j, C, D, k, E, F, G, H, l int32
	var I, J, n, c, o, K, p, q, r, f, g, s, L, t, N, u int32
	var h, v, i, w, d int32
	x = m.G0
	b = x - 16
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	z = Fn9560(m, y, 9051863, b)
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
	G = Fn11251(m, e+44, F)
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
	I = *(*int32)(unsafe.Add(a, _consts[68]))
	if e != I {
		d = l
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[69]))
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
	t = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[70]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[70]))))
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
	j = *(*int32)(unsafe.Add(a, _consts[66]))
	if j != 0 {
		goto l
	}
m:
	k = 0
	Fn11869(m, k, 8491073, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
l:
	C = *(*int32)(unsafe.Add(a, uint32(j)+16))
	D = *(*int32)(unsafe.Add(a, _consts[67]))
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
func Fn6214(m *base.Module, l0 int32, l1 int32) {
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
	k = 25549336
g:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	v = Fn9569(m, l1, u)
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
	Fn9523(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		return
	}
a:
	return
c:
	g = *(*int32)(unsafe.Add(a, _consts[66]))
	if g != 0 {
		goto k
	}
l:
	h = 0
	Fn11869(m, h, 8491073, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
k:
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = *(*int32)(unsafe.Add(a, _consts[67]))
	if q == r {
		goto j
	}
	goto l
d:
	j = i + 20
	goto e
f:
	k = 25549332
	goto g
h:
	n = 6
	goto i
}
func Fn6257(m *base.Module, l0 int32, l1 int32) {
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
	z = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
h:
	return
c:
	Fn9523(m)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
b:
	return
d:
	i = *(*int32)(unsafe.Add(a, _consts[66]))
	if i != 0 {
		goto i
	}
j:
	j = 0
	Fn11869(m, j, 8491073, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	return
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	t = *(*int32)(unsafe.Add(a, _consts[67]))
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
	c = Fn9485(m, b&-8+24)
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
func Fn6297(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, n, c, o, d, e, p, q, f, r, s, t int32
	var u, v, w, g, x, h int32
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	k = Fn9560(m, j, 9051863, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[72]))
	if n != 2 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[73]))
	if d == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if q == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, _consts[75]))
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, 25549620, s, b+12, t)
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
	Fn11869(m, c, 8775793, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	e = 0
	Fn11869(m, e, 8604325, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	f = 0
	Fn8924(m, f, 2, 8684957, f)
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
func Fn6382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, b, A, h, i, B, j, k, l, n, o, C, D, E, F, G int32
	var f, c, H, I, p, q, r, J, d, K, L, N, s, O, g, t int32
	var u, v, w, x, P, Q, R, S, T, y, U, e int32
	var V int64
	_ = V
	z = m.G0
	b = z - 32
	m.G0 = b
	Fn6380(m, l0, l1)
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
	B = Fn12037(m, i, 0)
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
	I = *(*int32)(unsafe.Add(a, _consts[78]))
	if I <= c {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, _consts[79]))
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
	*(*int32)(unsafe.Add(a, _consts[17])) = 8
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	s = Fn12018(m, L, l2+16, N)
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
	Fn8924(m, y, 2, 8898317, y)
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
	j = *(*int32)(unsafe.Add(a, _consts[17]))
	k = *(*int32)(unsafe.Add(a, _consts[76]))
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
	C = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[77]))))
	D = *(*int32)(unsafe.Add(a, uint32(n)+20))
	E = Fn27816(m, C+24457136, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	Fn8924(m, 0, 2, 9241672, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = h
	goto b
i:
	l = 25709480
	*(*int32)(unsafe.Add(a, _consts[76])) = l
	n = l
	goto j
k:
	o = j
	goto l
c:
	K = Fn12000(m, d)
	a = m.M
	if K != 0 {
		goto m
	}
	V = Fn27710(m, d, 0, f)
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
	*(*int32)(unsafe.Add(a, _consts[17])) = 70
	goto d
h:
	t = *(*int32)(unsafe.Add(a, _consts[17]))
	u = *(*int32)(unsafe.Add(a, _consts[76]))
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
	P = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[77]))))
	Q = *(*int32)(unsafe.Add(a, uint32(w)+20))
	R = Fn27816(m, P+24457136, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	S = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	Fn8924(m, 0, 2, 9241498, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = g
	goto b
n:
	v = 25709480
	*(*int32)(unsafe.Add(a, _consts[76])) = v
	w = v
	goto o
p:
	x = t
	goto q
}
func Fn6395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, c, h, e, i, j, k, l, n, o, p, q, d, r int32
	var s int32
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	g = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if g == 1 {
		goto d
	}
	e = 1
	*(*uint8)(unsafe.Add(a, _consts[80])) = uint8(e)
	i = Fn10029(m, 0, 25549768, b, e, b+16)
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
	*(*uint8)(unsafe.Add(a, _consts[80])) = uint8(n)
f:
	Fn11796(m, b+16)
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
	Fn11796(m, b)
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
	*(*uint8)(unsafe.Add(a, _consts[80])) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Fn8924(m, c, 2, 8602861, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto f
	}
a:
	return 0
e:
	Fn11796(m, b)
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
func Fn6397(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, i, j, d, k, c, l, e, n, o, p, q, r, s int32
	var t, u, v, f int32
	g = m.G0
	b = g - 32
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if h != 0 {
		goto c
	}
	f = 0
d:
	m.G0 = b + 32
	return f
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if i&64 != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
	d = 262
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	k = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if k == 1 {
		goto g
	}
	e = 1
	*(*uint8)(unsafe.Add(a, _consts[80])) = uint8(e)
	n = Fn10029(m, 0, 25549800, b, e, b+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto h
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
b:
	r = 0
	*(*uint8)(unsafe.Add(a, _consts[80])) = uint8(r)
i:
	Fn11796(m, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn6390(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = t
	goto d
e:
	d = 6
	goto f
g:
	c = 0
	*(*uint8)(unsafe.Add(a, _consts[80])) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Fn8924(m, c, 2, 8602861, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto i
	}
a:
	return 0
h:
	Fn11796(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto b
}
func Fn6432(m *base.Module, l0 int32) {
	a := m.M
	var i, j, b, d, k, e, l, c, f, n, g, o, p, q, r, h int32
	var s int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if i != 0 {
		goto d
	}
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b != 0 {
		goto f
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != 0 {
		goto h
	}
i:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p != 0 {
		goto j
	}
k:
	Fn397(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h != 0 {
		goto l
	}
m:
	return
d:
	Fn11796(m, l0+32)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		goto e
	}
a:
	return
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d&64 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	e = k - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	if d&128 != 0 {
		goto n
	}
	Fn9438(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto g
n:
	Fn27978(m, b)
	a = m.M
	goto b
h:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f&64 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	g = n - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto c
	}
	if f&128 != 0 {
		goto o
	}
	Fn9438(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto i
o:
	Fn27978(m, c)
	a = m.M
	goto c
j:
	Fn11796(m, l0+48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	goto k
l:
	Fn13187(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto m
}
func Fn6476(m *base.Module, l0 int32) {
	a := m.M
	var O, k, e, b, P, v, Q, l, n, w, x, y, f, z, g, A int32
	var B, R, C, S, T, o, U, V, p, D, W, X, h, E, Y, F int32
	var Z, c, G, aa, ab, q, r, ac, H, s, I, i, j, ad, J, ae int32
	var af, K, t, L, u, d, ag, N int32
	_ = aa
	O = m.G0
	k = O - 16
	m.G0 = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, _consts[82]))
	if e != b {
		goto h
	}
	C = b
i:
	S = *(*int32)(unsafe.Add(a, _consts[69]))
	T = *(*int32)(unsafe.Add(a, uint32(S)+124))
	o = Fn9653(m, C, l0, T, 0, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	if o == 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if V != 7 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	D = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if D == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)+8))
	X = *(*int32)(unsafe.Add(a, uint32(p)+16))
	h = X
	E = D
j:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if Y != 7 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = *(*int32)(unsafe.Add(a, _consts[69]))
	c = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G == 0 {
		goto k
	}
	q = G
l:
	r = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = *(*int32)(unsafe.Add(a, uint32(r+(ac|q)<<2)))
	if H == -1 {
		goto m
	}
	s = H + r
	I = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if I == c {
		u = s
		goto f
	}
	i = s
	j = I
n:
	ad = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ad != q {
		goto b
	}
	if j == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J != ae {
		goto b
	}
	af = Fn27942(m, j+16, c+16, J)
	a = m.M
	if af == 0 {
		u = i
		goto f
	}
b:
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if K == -1 {
		goto o
	}
	t = K + r
	L = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if L != c {
		i = t
		j = L
		goto n
	}
	u = t
f:
	d = u
g:
	if d == 0 {
		goto e
	}
	Fn11796(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(d))) = 23159960
e:
	N = E - 1
	if N != 0 {
		h = h + (W<<1&8 ^ 24)
		E = N
		goto j
	}
a:
	m.G0 = k + 16
	return
h:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if P&1 != 0 {
		goto p
	}
	y = e
q:
	f = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = base.B2i32(f == b)
	if f == b {
		g = z
		goto c
	}
	if f != 0 {
		y = f
		goto q
	}
	g = z
c:
	A = g
r:
	if A&1 != 0 {
		goto s
	}
	B = 25637984
t:
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	C = R
	goto i
p:
	v = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if v == 0 {
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+288))
	l = Q
	n = v - 1
v:
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	x = base.B2i32(w == b)
	if w == b {
		g = x
		goto c
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto v
	}
	g = x
	goto c
u:
	A = 0
	goto r
s:
	B = 25637860
	goto t
d:
	return
k:
	aa = Fn11765(m, c)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = ab
	goto l
m:
	d = 0
	goto g
o:
	d = 0
	goto g
}
func Fn6530(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, n, e, o, p, q, d, c, r, f, s int32
	var t, u, v, w, g int32
	_ = p
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	j = Fn9560(m, i, 8580241, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 2147483635 <= uint32(e) {
		goto d
	}
	d = e << 1
	c = Fn9485(m, d&-8+24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	f = c + 16
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn27475(m, f, d|1, s, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w&64 != 0 {
		goto e
	}
	g = 262
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
b:
	m.G0 = b + 16
	return
a:
	return
c:
	l = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn6476(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	o = *(*int32)(unsafe.Add(a, _consts[83]))
	p = Fn9980(m, o, 8424405, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	g = 6
	goto f
}
func Fn6604(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q, r, c, s, g, t, u, v int32
	var e, d, w, f, x, y, z, h, A, B, C, D, E int32
	_ = C
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	k = Fn9560(m, j, 8580241, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p != 64 {
		goto d
	}
	c = Fn9477(m, 3608)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 15393162788864
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	g = c + 16
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = Fn27377(m, c+2416, g, t)
	a = m.M
	if u != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+3600)) = uint8(E)
b:
	m.G0 = b + 16
	return
a:
	return
c:
	n = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn6476(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	q = *(*int32)(unsafe.Add(a, _consts[83]))
	Fn9536(m, q, 1, 8749224, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
e:
	v = m.G0
	e = v - 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	d = 0
f:
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(w+d))) = uint8(f)
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(x+d+1))) = uint8(f)
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(y+d+2))) = uint8(f)
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(z+d+3))) = uint8(f)
	h = d + 4
	if 3584 != h {
		d = h
		goto f
	}
	Fn9438(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[83]))
	C = Fn9980(m, B, 8590594, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6671(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, y, b, z, A, B, k, C, D, d, E, F, G, l, H, h int32
	var I, J, K, n, L, e, c, N, o, O, i, j, p, q, r, f int32
	var s, g, t, u, P, v, Q, w int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 1073741824 <= uint32(z) {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k != 0 {
		d = k
		goto c
	}
	C = Fn11534(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = C
c:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b-29))))
	if E&1 != 0 {
		goto f
	}
	l = b - 56
	H = *(*int32)(unsafe.Add(a, uint32(d)+24))
	h = Fn11256(m, H+1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn11320(m, h, d, 1894)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b-47))))
	if K != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = *(*int32)(unsafe.Add(a, _consts[84]))
	if e != c {
		goto i
	}
	v = c
j:
	Fn6886(m, v, 8848663, 7, h, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	w = h
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	return
d:
	Fn9523(m)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return
	}
a:
	return
e:
	A = Fn11495(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = A
	goto c
f:
	F = Fn11278(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	w = F
	goto k
g:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = L + 1
	goto h
i:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if N&1 != 0 {
		goto l
	}
	r = e
m:
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(f == c)
	if f == c {
		g = s
		goto b
	}
	if f != 0 {
		r = f
		goto m
	}
	g = s
b:
	t = g
n:
	if t&1 != 0 {
		goto o
	}
	u = 25550484
p:
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	v = P
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = O
	j = o - 1
r:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = base.B2i32(p == c)
	if p == c {
		g = q
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto r
	}
	g = q
	goto b
q:
	t = 0
	goto n
o:
	u = 25550480
	goto p
}
func Fn6768(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, n, g, h, c, i, d, j, o, p, q, r, s, k, t, u int32
	var v, f, w, l, b int32
	e = Fn6774(m, l0, l1)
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
	Fn9438(m, c)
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
	f = Fn6774(m, l0, l1)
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
	Fn11796(m, l1+56)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = 0
	goto j
}
func Fn6958(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn9560(m, k, 9036605, b)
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
	Fn9438(m, c)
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
	Fn9533(m, 1, 8470001, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
e:
	Fn27978(m, c)
	a = m.M
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
	goto g
}
func Fn7041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, _consts[66]))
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
	Fn11459(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[66]))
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
	u = *(*int32)(unsafe.Add(a, _consts[66]))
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
	x = *(*int32)(unsafe.Add(a, _consts[66]))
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
	C = *(*int32)(unsafe.Add(a, _consts[66]))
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
	p = *(*int32)(unsafe.Add(a, _consts[66]))
	if p != 0 {
		goto a
	}
	goto c
g:
	e = -1
	goto h
}
func Fn7074(m *base.Module, l0 int32, l1 int32) {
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
	ay = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	az = Fn9560(m, ax, 9067766, e)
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
	aO = Fn7069(m, n, aN)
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
	aQ = *(*int32)(unsafe.Add(a, _consts[66]))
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
func Fn7083(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, r, z, A, B, C, s, D, e, f, g, c, E, t, F int32
	var j, k, G, u, H, l, n, I, v, i, w, d, o, h, J, p int32
	var x, K, q, L, N int32
	var O int64
	y = m.G0
	b = y - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	A = Fn9560(m, z, 8389964, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == -1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[86]))
	if C != 0 {
		goto e
	}
	e = r + -64
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = *(*int32)(unsafe.Add(a, uint32(r-16)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	t = E & 4
	if t != 0 {
		goto f
	}
	if uint32(g) <= uint32(c) {
		d = f
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = c
	n = H + c*24 + 8
g:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if I != 0 {
		i = l
		goto d
	}
	v = l + 1
	if g != v {
		l = v
		n = n + 24
		goto g
	}
	d = f
a:
	o = d
h:
	if o == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	O = *(*int64)(unsafe.Add(a, uint32(h)+8))
	J = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	x = *(*int32)(unsafe.Add(a, uint32(p)+8))
	K = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = x
	if x&65280 != 0 {
		goto j
	}
k:
	Fn11796(m, b+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
c:
	m.G0 = b + 32
	return
b:
	return
e:
	s = 0
	Fn11869(m, s, 8904367, s)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto c
d:
	if uint32(g) <= uint32(i) {
		d = f
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if t != 0 {
		goto l
	}
	d = w + i*24
	goto a
f:
	if uint32(g) <= uint32(c) {
		d = f
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = c
	k = F + c<<4 + 8
m:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if G != 0 {
		i = j
		goto d
	}
	u = j + 1
	if g != u {
		j = u
		k = k + 16
		goto m
	}
	d = f
	goto a
l:
	o = w + i<<4
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
j:
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = L + 1
	goto k
}
func Fn7120(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, j, r, k, s, l, n, o, p, t, u, b, v, c, w, q int32
	var x, y, z, A, B, d, C, D, E, f, g, h, i, F int32
	e = 0
	j = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != j {
		goto d
	}
	l = l0 + 48
	n = 1
	o = 6
	p = 9
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 10 {
		goto e
	}
	b = l
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if v != 7 {
		f = b
		g = p
		h = n
		i = o
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 <= uint32(w) {
		goto g
	}
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	d = B
i:
	C = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(C) <= 1 {
		goto j
	}
	Fn11339(m, d, l2, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
b:
	Fn9525(m, g, h, 0, i, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
d:
	k = 1
	Fn9524(m, k, k)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		f = e
		g = j
		h = e
		i = e
		goto b
	}
a:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	b = u + 8
	goto f
g:
	q = Fn11278(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if y&64 != 0 {
		d = q
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = z - 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if A != 7 {
		f = b
		g = p
		h = n
		i = o
		goto b
	}
	goto h
j:
	Fn11338(m, d, 309, l2, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7257(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, h, i, j, q, k, l, n, r, c, s, t, o, u, v int32
	var d, e, f, g, w, x, y, z, A, B int32
	var C int64
	_ = A
	p = m.G0
	b = p - 32
	m.G0 = b
	h = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-3) <= 4294967293 {
		goto d
	}
	l = l0 + 48
	n = 9
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r != 7 {
		d = h
		e = l
		f = n
		g = 6
		goto c
	}
	if i == 1 {
		goto b
	}
	c = l0 - -64
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if s == 4 {
		goto e
	}
	o = 2
	u = Fn9548(m, c, b+28, o)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto b
	}
	d = o
	e = c
	f = n
	g = 0
c:
	Fn9525(m, f, d, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	m.G0 = b + 32
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22788336
	x = Fn4972(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	C = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = Fn7256(m, b+8, l, z, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto f
d:
	j = 1
	Fn9524(m, j, 2)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		k = 0
		d = k
		e = 0
		f = j
		g = k
		goto c
	}
a:
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	goto b
}
func Fn7299(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, d, j, J, k, K, h, L, l, n, N, O, o, p, q, r int32
	var P, Q, f, R, S, e, T, U, b, V, s, W, X, Y, t, u int32
	var v int32
	var c, w, x, y, z, i, A, B, C, D, E, F, G, H, g int64
	I = m.G0
	d = I - 16
	m.G0 = d
	j = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != j {
		goto e
	}
	h = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 4 {
		goto f
	}
	n = 1
	N = Fn9548(m, h, d+12, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto g
	}
	o = n
	p = h
	q = 9
h:
	r = 0
	Fn9525(m, q, o, r, r, p)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	return
d:
	if f < 0 {
		goto i
	}
	S = m.G0
	e = S - 16
	m.G0 = e
	c = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(f)
	T = 0
	U = m.G0
	b = U - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(T)
	V = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 999999999 < uint32(s) {
		u = 28
		goto j
	}
	w = *(*int64)(unsafe.Add(a, uint32(e)))
	if w < 0 {
		g = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn27706(m, b, w, b+20)
	a = m.M
	x = -1
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = 0
	z = *(*int64)(unsafe.Add(a, uint32(b)+8))
	i = y - z&1
	if W|base.B2i32(i^z != y) != 0 {
		g = x
		goto b
	}
	if i < 0 {
		g = x
		goto b
	}
	A = -1
	B = *(*int64)(unsafe.Add(a, uint32(b)))
	C = B + base.I64_extend_i32_u(s)
	D = 0
	E = base.I64_extend_i32_u(base.B2i32(uint64(C) < uint64(B))) + i
	F = D - E&1
	if F < D {
		goto k
	}
	G = C
l:
	if F^E != 0 {
		goto m
	}
	H = G
n:
	g = H
b:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	X = Fn27719(m, b - -64, b+24, 1, b+60)
	a = m.M
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	if (X|Y)&65535 != 0 {
		goto o
	}
	t = 0
p:
	u = t
j:
	m.G0 = b + 112
	m.G0 = e + 16
	if u != 0 {
		goto q
	}
	v = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	goto c
g:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = Q
	goto d
e:
	k = 1
	Fn9524(m, k, k)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		o = 0
		p = 0
		q = j
		goto h
	}
a:
	return
f:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	f = l
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	Fn9533(m, 1, 8432833, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
k:
	G = A
	goto l
m:
	H = A
	goto n
o:
	t = 58
	goto p
q:
	v = f
	goto r
}
func Fn7315(m *base.Module) {
	a := m.M
	var g, r, b, h, i, j, s, t, u, d, k, l, c, v, w, x int32
	var y, z, A, B, n, o, e, p, q, C, f, D int32
	var E int64
	_ = t
	g = 0
	r = m.G0
	b = r - 192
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
	*(*int32)(unsafe.Add(a, _consts[88])) = c
	z = *(*int32)(unsafe.Add(a, _consts[89]))
	Fn9482(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, _consts[88])) = c
	*(*int32)(unsafe.Add(a, _consts[89])) = 0
h:
	m.G0 = b + 192
	return
d:
	s = *(*int32)(unsafe.Add(a, _consts[89]))
	if s == 0 {
		goto h
	}
	t = 25636280
	u = *(*int32)(unsafe.Add(a, _consts[88]))
	d = b + 16
	*(*int32)(unsafe.Add(a, _consts[88])) = d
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
	B = int32(m.ExcTag)
	E = int64(m.ExcVals[0])
	m.ExcPending = 0
	if B == 0 {
		goto i
	}
	m.ExcPending = 1
j:
	return
f:
	v = *(*int32)(unsafe.Add(a, _consts[89]))
	Fn11312(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[89]))
	Fn9482(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto g
i:
	n = int32(E)
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(n+4)))
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	p = b + 12
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q == 0 {
		goto b
	}
	if p == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if C == p {
		goto k
	}
	f = 0
l:
	if f == 0 {
		goto m
	}
	h = f
	i = o
	j = c
	goto c
b:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f = q
	goto l
m:
	Fn12098(m, e, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7429(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[66]))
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
	Fn9525(m, l, o, 0, k, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn9208(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = 0
	C = Fn9238(m, b, 14, p, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto k
	}
	G = Fn9249(m, b, 0)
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
	Fn9211(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
c:
	e = 1
	Fn9524(m, e, e)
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
	v = *(*int32)(unsafe.Add(a, _consts[90]))
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v == w {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[91]))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x == y {
		goto b
	}
	Fn9532(m, 1, 8868169, 0)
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
	Fn9211(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = 0
	Fn8924(m, q, 2, 9287606, q)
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
func Fn7430(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[66]))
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
	Fn9525(m, l, o, 0, k, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn9208(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = 0
	C = Fn9238(m, b, 14, p, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto k
	}
	G = Fn9249(m, b, 1)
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
	Fn9211(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
c:
	e = 1
	Fn9524(m, e, e)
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
	v = *(*int32)(unsafe.Add(a, _consts[90]))
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v == w {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[91]))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x == y {
		goto b
	}
	Fn9532(m, 1, 8868169, 0)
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
	Fn9211(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = 0
	Fn8924(m, q, 2, 9287606, q)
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
func Fn7818(m *base.Module, l0 int32, l1 int32) {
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
	B = *(*int32)(unsafe.Add(a, _consts[92]))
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
	Fn9525(m, f, h, 0, g, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
f:
	k = 1
	Fn9524(m, k, k)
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
	z = Fn27955(m, d+p)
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
	n = Fn9542(m, c, l)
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
func Fn8093(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn9542(m, c, 1)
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
	Fn9525(m, n, p, 0, q, o)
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
	E = Fn8165(m, D, b)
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
	Fn9524(m, j, j)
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
func Fn8292(m *base.Module, l0 int32, l1 int32) int32 {
	h := m.M
	var b, i, d, e, c, j, f, g, a int32
	b = 0
	if l0 == b {
		a = b
		goto a
	}
	if uint32(l1) <= uint32(l0) {
		a = b
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(h, uint32(l0))))
	switch i - 65 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57:
		goto c
	default:
		a = b
	}
a:
	return a
c:
	d = 1
	e = l0 + d
	if uint32(l1) <= uint32(e) {
		a = d
		goto a
	}
	c = e
d:
	j = int32(*(*uint8)(unsafe.Add(h, uint32(c))))
	switch j - 43 {
	case 0, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79:
		goto e
	default:
		a = 0
		goto a
	}
b:
	a = f
	goto a
e:
	f = 1
	g = c + f
	if g != l1 {
		c = g
		goto d
	}
	goto b
	goto b
}
func Fn8293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, u, d, j, k, v, g, w, x, y, z, A, e, h, B, l int32
	var n, i, C, o, p, c, D, q, E, F, G, H, I, r, J, s int32
	var K, L, N, t, b int32
	_ = v
	f = 23095016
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
	v = 23095016
	g = 0
	w = *(*int32)(unsafe.Add(a, _consts[93]))
	if w == 0 {
		e = g
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[94]))
	if x == 0 {
		e = g
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[95]))
	if y == 0 {
		e = g
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[96]))
	if z == 0 {
		e = g
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[97]))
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
	F = *(*int32)(unsafe.Add(a, _consts[97]))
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
	L = Fn8228(m, l0, d+8, f)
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
	H = Fn8236(m, l0, f)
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
	s = Fn8258(m, l0, f)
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
func Fn8295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, x, d, l, n, y, g, z, A, B, C, D, e, o, E, F int32
	var G, j, p, c, k, H, I, J, q, r, s, f, h, K, t, L int32
	var N, O, P, u, Q, v, R, S, w, b int32
	_ = y
	i = 23095016
	x = m.G0
	d = x - 16
	m.G0 = d
	l = 2
	if l0 == 0 {
		b = l
		goto a
	}
	n = 0
	if base.B2i32(l1 == n) == base.B2i32(l2 != n) {
		b = l
		goto a
	}
	y = 23095016
	g = 0
	z = *(*int32)(unsafe.Add(a, _consts[93]))
	if z == 0 {
		e = g
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[94]))
	if A == 0 {
		e = g
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[95]))
	if B == 0 {
		e = g
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[96]))
	if C == 0 {
		e = g
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[97]))
	e = base.B2i32(D != 0)
b:
	if e != 1 {
		goto j
	}
	if l1 == 0 {
		goto f
	}
	if l0 == 0 {
		goto k
	}
	o = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E != 0 {
		j = o
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if F != 0 {
		j = o
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = base.B2i32(G != 0)
g:
	p = j
l:
	if p == 0 {
		goto m
	}
	if l1 == 0 {
		goto n
	}
	if l2 == 0 {
		goto o
	}
	if uint32(l2) <= uint32(l1) {
		f = 1
		goto c
	}
	c = l1
p:
	k = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch H - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		q = c
		goto h
	default:
		f = k
	case 4:
		goto q
	}
c:
	h = f
d:
	if h != 0 {
		goto f
	}
	b = 1
a:
	m.G0 = d + 16
	return b
j:
	b = 10
	goto a
f:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if K != 1 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == L {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, _consts[97]))
	m.T0[N].(func(*base.Module, int32, int32))(m, i, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	if l1 == 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if P == 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	v = 8
	R = Fn8228(m, l0+v, d+v, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	if R != 0 {
		goto u
	}
	w = 3
v:
	b = w
	goto a
k:
	p = 0
	goto l
m:
	b = 12
	goto a
n:
	h = 0
	goto d
o:
	h = 0
	goto d
w:
	f = r
	goto c
h:
	r = 1
	s = q + r
	if uint32(s) < uint32(l2) {
		c = s
		goto p
	}
	goto w
q:
	if l2-c < 3 {
		goto x
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch I - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto y
	default:
		f = k
		goto c
	}
x:
	h = 0
	goto d
y:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch J - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		q = c + 2
		goto h
	default:
		f = k
		goto c
	}
e:
	return 0
r:
	b = 0
	goto a
s:
	u = Fn8258(m, l0, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	if u != 0 {
		b = u
		goto a
	}
	goto t
u:
	w = 0
	goto v
}
func Fn8309(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, g, w, c, x, y, z, A, B, C, d, h, n, D, E, F int32
	var o, G, p, H, q, r, i, I, J, s, l, b, t, u, K, e int32
	var v, f, L, N, O, P, Q, j int32
	k = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if w != 7 {
		j = k
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(x) < 2 {
		goto c
	}
	y = Fn11278(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if A&64 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = B - 1
c:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	d = *(*int32)(unsafe.Add(a, uint32(C)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	n = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if D&4 != 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p+(H|h)<<2)))
	if q == -1 {
		l = n
		goto b
	}
	r = q
i:
	i = r + p
	I = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if I != h {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if J != 0 {
		goto e
	}
	b = i
f:
	if b == 0 {
		j = k
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if t == 10 {
		goto j
	}
	e = b
	v = t
k:
	if v&255 != 7 {
		j = k
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(L) < 2 {
		goto g
	}
	N = Fn11278(m, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if P&64 != 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Q - 1
g:
	j = e
a:
	return j
d:
	return 0
b:
	b = l
	goto f
h:
	E = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(h) < uint32(E) {
		goto l
	}
m:
	b = 0
	goto f
l:
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = F + h<<4
	G = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if G != 0 {
		l = o
		goto b
	}
	goto m
n:
	l = n
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if s != -1 {
		r = s
		goto i
	}
	goto n
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	e = u + 8
	v = K
	goto k
}
func Fn8385(m *base.Module, l0 int32, l1 int32) {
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
	u = Fn9560(m, t, 9286871, b)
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
	Fn11869(m, r, 8764439, r)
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
	f = Fn12740(m, n)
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
	g = Fn12758(m, z)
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
	k = Fn12740(m, C)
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
func Fn8409(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, e, r, s, t, u, c, f, v, g, h, i int32
	var w, x, j, y, k, d, l int32
	n = m.G0
	b = n - 32
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	if p == 8 {
		goto d
	}
	e = 0
e:
	r = Fn9561(m, o, e, 8556645, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	c = *(*int32)(unsafe.Add(a, uint32(u-8)))
	if c == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = -1
	if c == 0 {
		d = h
		goto c
	}
	if g == 0 {
		d = h
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if i != 0 {
		goto g
	}
h:
	j = Fn12622(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	if j != 0 {
		goto i
	}
	k = -1
j:
	d = k
c:
	if d == -1 {
		goto k
	}
	l = 3
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
b:
	m.G0 = b + 32
	return
d:
	e = l0 + 16
	goto e
a:
	return
f:
	f = 0
	Fn11869(m, f, 8490453, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	w = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[w].(func(*base.Module, int32))(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto h
i:
	k = 0
	goto j
k:
	l = 2
	goto l
}
func Fn8410(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, f, s, t, u, v, g, h, w, c, i, j int32
	var d, x, e, k, l, y, z, A, n int32
	o = m.G0
	b = o - 48
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	r = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 40
	if q == 8 {
		goto d
	}
	f = 0
e:
	s = Fn9561(m, p, f, 8556645, b+16)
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
	d = Fn12257(m, c, -1, j)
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
	z = Fn13134(m, g, l)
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
	Fn11869(m, h, 8490453, h)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 8826257
	Fn9533(m, 2, 8683396, b)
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
func Fn8415(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, f, s, t, u, v, g, h, w, c, i, j int32
	var d, x, e, k, l, y, z, A, n int32
	o = m.G0
	b = o - 48
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	r = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 40
	if q == 8 {
		goto d
	}
	f = 0
e:
	s = Fn9561(m, p, f, 8556645, b+16)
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
	d = Fn12257(m, c, -1, j)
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
	z = Fn13137(m, g, l)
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
	Fn11869(m, h, 8490453, h)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 8825227
	Fn9533(m, 2, 8683396, b)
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
func Fn8421(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, f, s, t, u, v, g, h, w, c, i, j int32
	var d, x, e, k, l, y, z, A, n int32
	o = m.G0
	b = o - 48
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	r = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 40
	if q == 8 {
		goto d
	}
	f = 0
e:
	s = Fn9561(m, p, f, 8556645, b+16)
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
	d = Fn12257(m, c, -1, j)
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
	z = Fn13141(m, g, l)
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
	Fn11869(m, h, 8490453, h)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 8485563
	Fn9533(m, 2, 8683396, b)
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
func Fn8431(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, f, q, r, s, t, c, g, u, v, e, h int32
	var w, i, x, j, y, d, k int32
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	if o == 8 {
		goto d
	}
	f = 0
e:
	q = Fn9561(m, n, f, 8556645, b)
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
	h = Fn13133(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h < 0 {
		d = e
		goto b
	}
	i = Fn13135(m, c, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i < 0 {
		d = e
		goto b
	}
	j = Fn13128(m, c)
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
	Fn11869(m, g, 8490453, g)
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
func Fn8437(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, f, s, t, u, v, g, h, w, c, i, j int32
	var d, x, e, k, l, y, z, A, n int32
	o = m.G0
	b = o - 48
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	r = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 40
	if q == 8 {
		goto d
	}
	f = 0
e:
	s = Fn9561(m, p, f, 8556645, b+16)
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
	d = Fn12257(m, c, -1, j)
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
	z = Fn13144(m, g, l)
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
	Fn11869(m, h, 8490453, h)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 8825227
	Fn9533(m, 2, 8683396, b)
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
func Fn8440(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, f, s, t, u, v, g, h, w, c, i, j int32
	var d, x, e, k, l, y, z, A, n int32
	o = m.G0
	b = o - 48
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	r = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 40
	if q == 8 {
		goto d
	}
	f = 0
e:
	s = Fn9561(m, p, f, 8556645, b+16)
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
	d = Fn12257(m, c, -1, j)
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
	z = Fn13145(m, g, l)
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
	Fn11869(m, h, 8490453, h)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 8825227
	Fn9533(m, 2, 8683396, b)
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
func Fn8584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, b, g, l, n, o, p, q, r, e, s, c, t, u, v, w int32
	var x, h, y, i, z, A, B, C, f, D, E, j, F, G, H, I int32
	var J, K, L, d int32
	k = m.G0
	b = k - 16
	m.G0 = b
	g = 1
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+112))
	o = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b+13, 3, l3, l4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 1 {
		d = g
		goto b
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+13)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	e = q | r<<16
	if e != 0 {
		goto c
	}
	j = Fn8786(m, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = j
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+112))
	K = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, H, l2, l3, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = base.B2i32(K == 1)
b:
	m.G0 = b + 16
	return d
a:
	return 0
c:
	s = *(*int32)(unsafe.Add(a, _consts[100]))
	c = m.T0[s].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+112))
	w = m.T0[v].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, c, l2, l3, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 1 {
		goto d
	}
	f = g
e:
	if c == 0 {
		d = f
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[D].(func(*base.Module, int32))(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = f
	goto b
d:
	h = Fn8786(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = h
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(i)+44))
	B = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, e, c, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = B
	goto e
}
func Fn8731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn8924(m, j, 2, 8485387, j)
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
	y = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[102])))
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
	e = Fn9488(m, b, 1, 24)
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
	w = *(*int32)(unsafe.Add(a, _consts[71]))
	g = w
	goto e
l:
	l = 6
	goto m
}
func Fn8740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	p = Fn11845(m, 0, 8430148, d)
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
	Fn8924(m, j, 2, 8485387, j)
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
	Fn8924(m, k, 2, 8813677, k)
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
func Fn8892(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, f, c, n, o, p, g, q, r, s, d, t, h, u, i int32
	var v, w, x, j, y, k, z, e int32
	l = m.G0
	b = l - 16
	m.G0 = b
	f = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = Fn8872(m, l1, c, n, o, p, l0+692, g, q, 14)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		e = f
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch d {
	case 0:
		j = 2120
		goto c
	case 1:
		goto d
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = d - 1
	t = *(*int32)(unsafe.Add(a, _consts[100]))
	h = m.T0[t].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i != 0 {
		goto e
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(v+w))) = uint8(x)
	e = 0
b:
	m.G0 = b + 16
	return e
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	Fn8924(m, 0, 2, 9228565, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	Fn8924(m, k, 2, 8906527, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = f
	goto b
d:
	j = 2123
	goto c
e:
	base.MemoryCopy(m, h, g+1, i)
	goto f
}
func Fn8895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, f, n, o, g, p, h, e, q, r, i, c, j, s, t int32
	var b, u, d, v, w, x, y, z, A int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto d
	}
	f = m.G0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = h + 5
	if 32769 <= uint32(e) {
		goto e
	}
	i = f - (h+20)&-16
	m.G0 = i
	c = i
f:
	j = 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	if s == j {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if b == 0 {
		d = b
		goto a
	}
	if b == 0 {
		d = b
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	base.MemoryCopy(m, c+4, u, b)
	d = b
a:
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v)+52))
	x = m.T0[w].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, g, o, c, d, n, p)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if 32769 <= uint32(e) {
		goto h
	}
c:
	m.G0 = f
	A = m.G0
	m.G0 = A + 32
	return x
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	q = Fn9485(m, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto f
	}
b:
	return 0
g:
	t = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(t)
	d = j
	goto a
h:
	Fn9438(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn8949(m *base.Module, l0 int32) int32 {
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
	ac = 8581761
	if ab == ac {
		goto p
	}
	u = ab
	v = ac
	ad = 6
q:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[70]))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[70]))))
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
	ai = 8437788
	if ah == ai {
		goto t
	}
	y = ah
	z = ai
	aj = 6
u:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[70]))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[70]))))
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
	I = 8673057
	if H == I {
		goto E
	}
	f = H
	g = I
	J = 2
F:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[70]))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[70]))))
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
	P = 8537793
	if O == P {
		goto I
	}
	k = O
	l = P
	Q = 3
J:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[70]))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[70]))))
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
	V = 8779819
	if U == V {
		goto M
	}
	q = U
	r = V
	W = 4
N:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[70]))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[70]))))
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
func Fn8997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, g, e, h, c, i, j, k, d, l, n, o, p, f, q int32
	b = Fn9485(m, l1&-8+24)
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
	c = Fn9493(m, 1, 44)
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
	l = Fn9485(m, d)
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
	Fn9438(m, b)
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
func Fn9003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, C, b, D, e, E, r, f, F, s, G, g, h, i, t, u int32
	var v, j, w, k, x, l, n, o, y, z, A, p, B, q, H, I int32
	var d int32
	c = 0
	C = m.G0
	b = C - 32
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, _consts[103]))
	if D == c {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[104]))
	if e == 0 {
		d = c
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[105]))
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
	Fn8924(m, 8703817, 2, 9263413, b+16)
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
	Fn8924(m, 8703817, 2, 8872125, b)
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
func Fn9008(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, k, b, l, n, o, f, g, d, h, i, p, q, r, s, c int32
	var t, u, v, w, x, j int32
	e = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	n = Fn9560(m, l, 8709077, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != -1 {
		goto c
	}
d:
	m.G0 = b + 32
	return
a:
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f < 0 {
		goto e
	}
	d = f
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		goto g
	}
	r = Fn8997(m, 23125264, 22, 7147, d, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
h:
	t = Fn8998(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto i
	}
	j = 3
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	goto d
e:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	d = g
	goto f
g:
	p = Fn9000(m, i, d, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = p
	goto h
i:
	if c != 0 {
		goto k
	}
b:
	Fn8924(m, 8703817, 8, 8609553, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 2
	goto j
k:
	Fn8981(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9029(m *base.Module, l0 int32, l1 int32) {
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
	w = *(*int32)(unsafe.Add(a, _consts[106]))
	if w == 0 {
		o = g
		p = h
		goto d
	}
	d = g
	e = h
a:
	A = Fn8985(m, d, e)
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
	q = *(*int32)(unsafe.Add(a, _consts[106]))
	if q != 0 {
		goto g
	}
	r = 15
h:
	if q != 0 {
		goto i
	}
	s = 9139344
j:
	d = s
	e = r
	goto a
d:
	Fn11344(m, o, p)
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
	i = *(*int32)(unsafe.Add(a, _consts[106]))
	if i != 0 {
		goto m
	}
	j = 15
n:
	if i != 0 {
		goto o
	}
	k = 9139344
p:
	d = k
	e = j
	goto a
q:
	l = c + 16
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, _consts[106]))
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
	k = 8781536
	goto p
g:
	r = 8
	goto h
i:
	s = 8781536
	goto j
}
func Fn9176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if l == 25491440 {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	b = Fn9183(m, 0)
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
	v = Fn9240(m, b, j+16, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(k)+104))
	y = Fn9229(m, k, 3)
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
	E = Fn9248(m, D, x, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = Fn9138(m, G, l1, l2, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = H
b:
	return e
c:
	n = Fn9138(m, d, l1, l2, 0)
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
	Fn9215(m, 0, i, 8, 2, 1, 17, 9222022, 0)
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
func Fn9226(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, f, b, g, o, c, h, p, q, d, i, r, e, s, t, j int32
	var u, v, w, x, k, l int32
	n = Fn27955(m, l0)
	a = m.M
	f = Fn11250(m, 25636484, l0, n)
	a = m.M
	if f == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, _consts[91]))
	if g != o {
		goto b
	}
	if l1 != 0 {
		goto c
	}
d:
	return 0
a:
	return 2
b:
	return 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	h = *(*int32)(unsafe.Add(a, _consts[107]))
	if h != 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 1
	v = Fn11500(m, c, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = x
	l = v
h:
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = l
	goto d
e:
	p = *(*int32)(unsafe.Add(a, _consts[108]))
	q = *(*int32)(unsafe.Add(a, _consts[109]))
	d = q
	i = h
i:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if r == 0 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if s == c {
		t = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
		k = c
		l = e
		goto h
	}
j:
	j = i - 1
	if j != 0 {
		d = d + (p<<1&8 ^ 24)
		i = j
		goto i
	}
	goto f
g:
	return 0
}
func Fn9340(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, e, t, u, H, I, J, v, d, i, f, K, j, k, c, w int32
	var l, x, n, y, o, z, A, B, p, L, C, q, D, E, g, N int32
	var b, O, P, Q, R, S, r, s, T, F, U, h int32
	G = m.G0
	e = G - 16
	m.G0 = e
	t = -1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if 2 <= uint32(u-1) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 508
	H = Fn11253(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
f:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if J != 6 {
		h = t
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < i {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i <= 47 {
		goto g
	}
h:
	j = d + 16
	k = e + 12
	c = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	l = base.B2i32(w == 45)
	x = j + l
	n = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if base.B2i32(n == 48)&base.B2i32(2 <= uint32(f)) != 0 {
		b = c
		goto a
	}
	y = f - l
	if 10 < y {
		b = c
		goto a
	}
	if base.B2i32(y == 10)&base.B2i32(51 <= n) != 0 {
		b = c
		goto a
	}
	o = n - 48
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	if w == 45 {
		goto i
	}
	z = 1
j:
	if f != z {
		goto k
	}
	g = o
l:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if N == 45 {
		goto m
	}
	if g < 0 {
		b = c
		goto a
	}
n:
	b = 1
a:
	if b == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = Fn11302(m, v, O, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	r = P
o:
	s = 0
	T = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if T == s {
		h = s
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
	h = s
d:
	m.G0 = e + 16
	return h
e:
	if u == 252 {
		goto f
	}
	h = t
	goto d
c:
	return 0
b:
	R = Fn11285(m, v, d, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	r = R
	goto o
g:
	if i != 45 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((K-58)&255) < 246 {
		goto b
	}
	goto h
i:
	z = 2
	goto j
k:
	A = l ^ -1 + f
	B = o
	p = x + 1
p:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	C = (L - 48) & 255
	if 9 < uint32(C) {
		b = c
		goto a
	}
	q = B*10 + C
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	D = 1
	E = A - D
	if E != 0 {
		A = E
		B = q
		p = p + D
		goto p
	}
	g = q
	goto l
m:
	if g-1 < 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0 - g
	goto n
}
func Fn9511(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, i, n, d, e, j, o, p, q, k, r, c, s, f, g, l int32
	var h, t, u, v int32
	b = *(*int32)(unsafe.Add(a, _consts[110]))
	i = Fn9454(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l0 != 0 {
		goto c
	}
d:
	return i
a:
	return 0
e:
	Fn9435(m, 8903246)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn9435(m, 8903246)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+232)))
	e = l0 - d
	j = e & 2097151
	if j == 0 {
		goto g
	}
	k = e & -2097152
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if r != b {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(k|int32(uint32(j)>>10)&2044)+432))
	if c < 0 {
		goto h
	}
	if uint32(c) <= 1073741823 {
		goto e
	}
	f = c << 12 & 4190208
	g = d
b:
	l = f - g<<1
	if uint32(l) < uint32(l1) {
		goto i
	}
	h = l1
j:
	if h != 0 {
		goto k
	}
l:
	Fn9512(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
g:
	o = Fn9455(m, b, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+232)))
	f = o
	g = q
	goto b
h:
	s = *(*int32)(unsafe.Add(a, uint32(c&31<<2)+uint32(_consts[111])))
	f = s
	g = d
	goto b
i:
	h = l
	goto j
k:
	base.MemoryCopy(m, i, l0, h)
	goto l
}
func Fn9543(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11207(m, b)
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
	Fn11638(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
i:
	n = *(*int32)(unsafe.Add(a, _consts[66]))
	if n != 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = o
	goto b
g:
	i = Fn9544(m, 8757634, l1)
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
	Fn11591(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, b, c, r, s, i, t, u, j, v, d, e, k, f, w, g int32
	var x, y, l, z, n, h, o, p, A, B int32
	_, _ = r, x
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	c = Fn27955(m, l0)
	a = m.M
	r = Fn11736(m, b+8, c, 0)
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
	Fn9688(m, b+8, l1, j, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = Fn27955(m, l2)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e != 0 {
		goto d
	}
	g = d
e:
	x = Fn11736(m, b+8, g, 0)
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
func Fn9967(m *base.Module, l0 int32) {
	a := m.M
	var f, c, b, h, i, j, k, l, e, g, d, n, o, p, q int32
	var r, s int64
	_, _ = k, p
	f = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h | 8192
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	i = *(*int32)(unsafe.Add(a, _consts[69]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+196))
	r = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	k = Fn9629(m, l0, j, c+-16, 129, f, c+-48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if e != 0 {
		goto c
	}
d:
	m.G0 = b - -64
	return
b:
	return
c:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	switch e - 13 {
	case 0:
		goto e
	default:
	case 3:
		goto f
	case 5:
		d = 12
		goto a
	}
	d = int32(1) << (uint(e) % 32)
a:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[69]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+92))
	s = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	p = Fn9629(m, l0, o, c+-32, 129, 0, c+-56)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto d
f:
	d = 1022
	goto a
e:
	d = 2097152
	goto a
}
func Fn10074(m *base.Module, l0 int32) {
	a := m.M
	var j, b, k, l, n, o, p, d, e, q, r, f, s, t, g, u int32
	var c, h, v, i, w int32
	j = m.G0
	b = j - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = Fn10075(m, k, l, b+28)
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
	Fn11863(m, d, 9030331, b)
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
	Fn9438(m, c)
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
	Fn11863(m, d, 9030296, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = f
	goto f
g:
	Fn27978(m, c)
	a = m.M
	goto b
}
func Fn10119(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, b, r, d, e, s, t int32
	var u, v, w, f, g, x int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto f
	}
	j = 0
	*(*uint8)(unsafe.Add(a, _consts[113])) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if k != 1 {
		goto g
	}
	Fn10031(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = m.G0
	m.G0 = x + 32
	return g
d:
	g = f
	goto c
a:
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	f = w | 1
	goto d
e:
	if d == 147 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(t+u)+8)) = 0
	goto a
h:
	if int32(1)<<(uint(e)%32)&262147 != 0 {
		goto a
	}
	goto e
g:
	l = *(*int32)(unsafe.Add(a, _consts[115]))
	if l != 0 {
		goto i
	}
	c = *(*int32)(unsafe.Add(a, _consts[116]))
	if c == 0 {
		f = l1
		goto d
	}
	m.T0[c].(func(*base.Module, int32))(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[66]))
	if q == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[117]))
	if b == 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if r&6 == 0 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	e = d - 54
	if uint32(e) <= 18 {
		goto h
	}
	goto e
i:
	Fn9513(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = o
		goto c
	}
b:
	return 0
}
func Fn10314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, d, q, r, g, s, c, h, e, i, j, t, k, l, u, v int32
	var w, n, b, f, x, y, z, o, A, B, C int32
	p = m.G0
	d = p - 16
	m.G0 = d
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if q == 6 {
		goto g
	}
	g = Fn11646(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = g
	h = g
h:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i == 10 {
		goto i
	}
	k = l0
	l = i
j:
	switch l&255 - 2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	case 7:
		goto r
	case 8, 9, 13, 15:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 14:
		goto w
	case 16:
		goto x
	case 17:
		goto y
	default:
		n = 8710061
	}
z:
	b = n
a:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if e <= 131 {
		goto A
	}
	if uint32(e-132) < 4 {
		f = 8566302
		goto d
	}
e:
	f = 8566354
d:
	Fn11869(m, 0, f, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if y&64 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	o = z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
c:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+27)))
	if B != 0 {
		goto B
	}
C:
	m.G0 = d + 16
	return
g:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = 0
	h = r
	goto h
b:
	return
x:
	n = 8704188
	goto z
l:
	b = 8779819
	goto a
k:
	b = 8799752
	goto a
s:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	b = 8493834
	goto a
w:
	b = 8894789
	goto a
v:
	b = 8890053
	goto a
p:
	b = 8414624
	goto a
u:
	b = 8837936
	goto a
t:
	b = 8838188
	goto a
r:
	b = 8868385
	goto a
o:
	b = 8757634
	goto a
n:
	b = 8493975
	goto a
m:
	b = 8459706
	goto a
q:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b = w + 16
	goto a
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	l = t
	goto j
A:
	switch e - 85 {
	case 0, 3:
		goto f
	case 1, 2:
		goto e
	default:
	}
	if e == 32 {
		goto f
	}
	if e != 94 {
		goto e
	}
f:
	f = 8566263
	goto d
B:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+C)+8)) = 1
	goto C
}
func Fn10809(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, n, o, p, q, b, r, s, t, c, f, u, v, i, j int32
	var w, g, k, x, d, y, h int32
	var z int64
	l = m.G0
	e = l - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = Fn10116(m, l0+4, o, e+12, p+q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + t
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f == 0 {
		goto e
	}
	if f&65280 == 0 {
		d = c
		goto b
	}
	if f&255 == 10 {
		goto f
	}
	g = c
g:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 1
	d = g
b:
	z = *(*int64)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	h = l1 + 28
c:
	m.G0 = e + 16
	return h
a:
	return 0
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = s
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10091(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = v + 28
	goto c
f:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = i + 8
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if w == 0 {
		d = j
		goto b
	}
	g = j
	goto g
}
func Fn10872(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn11646(m, c)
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
	Fn9438(m, b)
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
	Fn11795(m, C)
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
	p = *(*int32)(unsafe.Add(a, _consts[118]))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, e+16, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto b
	}
a:
	return 0
g:
	t = *(*int32)(unsafe.Add(a, _consts[118]))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, b+16, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10936(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, c, d, o, e, p, q, f, g, r, s int32
	var t, h int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if i&2 != 0 {
		goto c
	}
	Fn11796(m, b+56)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn11796(m, b+72)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	if e&65280 != 0 {
		goto d
	}
	f = e
e:
	if f&255 != 4 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if g <= r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
b:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if s != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return 1
c:
	j = Fn10924(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	f = q
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + t
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	goto g
}
func Fn10953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, d, h, i, j, k, c, l, n, o, e, p, q, r, f int32
	var s, t, u, v int32
	var w int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if g&2 != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == 7 {
		goto d
	}
	f = 0
	Fn11869(m, f, 8548355, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if t&6 == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+u)+8)) = 0
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	return v
c:
	d = 0
	Fn11869(m, d, 8586909, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if i&6 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+j)+8)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	return k
a:
	return 0
d:
	w = *(*int64)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if o != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if q != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	return 1
e:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	goto f
g:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 1
	goto h
}
func Fn11281(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, o, d, g, p, q, A, B, h, r, s, t, i, u, e, c int32
	var C, j, v, w, f, D, k, x, y, l, z, n int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, _consts[119]))
	if o == 0 {
		n = b
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[120]))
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
func Fn11331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, s, l, f, t, g, h, u, n, i, v, j, k, w, o int32
	var e, p, x, q, r, y, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = *(*int32)(unsafe.Add(a, uint32(l3)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = s & 4
	if l != 0 {
		goto c
	}
	i = 3
	if uint32(d) <= uint32(b) {
		c = i
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = b
	k = v + b*24 + 8
d:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if w != 0 {
		e = j
		p = i
		goto b
	}
	o = j + 1
	if d != o {
		j = o
		k = k + 24
		goto d
	}
	c = i
a:
	return c
b:
	if uint32(d) <= uint32(e) {
		c = p
		goto a
	}
	if l != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = x + e*24
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if r != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
g:
	c = 2
	goto a
c:
	f = 3
	if uint32(d) <= uint32(b) {
		c = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = b
	h = t + b<<4 + 8
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if u != 0 {
		e = g
		p = f
		goto b
	}
	n = g + 1
	if d != n {
		g = n
		h = h + 16
		goto h
	}
	c = f
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	return 1
}
func Fn11450(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, f, n, o, p, d, g, h, i, e, c, q, r, s int32
	var t, u, j, v, w, x int32
	k = m.G0
	b = k - 32
	m.G0 = b
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if l&64 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if f == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[121]))
	o = *(*int32)(unsafe.Add(a, _consts[122]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	d = p
	g = f
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == o {
		goto a
	}
	if h == n {
		goto a
	}
	i = g - 1
	if i != 0 {
		d = d + 4
		g = i
		goto d
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e&2 != 0 {
		goto e
	}
	if e&1 != 0 {
		goto f
	}
	if e&268435456 != 0 {
		goto g
	}
	c = 8514335
b:
	q = *(*int32)(unsafe.Add(a, _consts[121]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	s = *(*int32)(unsafe.Add(a, _consts[123]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = 16
	v = *(*int32)(unsafe.Add(a, _consts[122]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b+j))) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	Fn11865(m, j, 9033471, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return 0
e:
	c = 8477524
	goto b
f:
	c = 8875169
	goto b
g:
	c = 8692568
	goto b
h:
	return 0
}
func Fn11469(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = *(*int32)(unsafe.Add(a, _consts[124]))
	if e != 0 {
		goto f
	}
g:
	c = Fn9485(m, b&-8+24)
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
	g = *(*int32)(unsafe.Add(a, _consts[125]))
	h = Fn9980(m, g, 8605400, 0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return -1
	}
b:
	return 0
f:
	j = *(*int32)(unsafe.Add(a, _consts[126]))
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
func Fn11540(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, _consts[127]))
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
	aa = Fn27942(m, g+16, l1+16, F)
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
	V = Fn11765(m, l1)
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
	K = *(*int32)(unsafe.Add(a, _consts[9]))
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
	O = Fn11323(m, b+88, l1)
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
func Fn11590(m *base.Module, l0 int32) {
	a := m.M
	var b, k, f, l, c, n, o, g, h, p, i, q, d, r, e, j int32
	_ = q
	b = *(*int32)(unsafe.Add(a, _consts[128]))
	if b == -1 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if k&2 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[131]))
	l = *(*int32)(unsafe.Add(a, uint32(f+b<<2)))
	*(*int32)(unsafe.Add(a, _consts[128])) = l >> 1
	e = b
	j = f
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(j+e<<2))) = l0
	return
a:
	c = *(*int32)(unsafe.Add(a, _consts[129]))
	n = *(*int32)(unsafe.Add(a, _consts[130]))
	if c != n {
		*(*int32)(unsafe.Add(a, _consts[129])) = c + 1
		r = *(*int32)(unsafe.Add(a, _consts[131]))
		e = c
		j = r
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[131]))
	g = *(*int32)(unsafe.Add(a, _consts[130]))
	h = Fn9486(m, o, g<<3)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		i = 1
		*(*int32)(unsafe.Add(a, _consts[130])) = g << (uint(i) % 32)
		*(*int32)(unsafe.Add(a, _consts[131])) = h
		q = 25636648
		d = *(*int32)(unsafe.Add(a, _consts[129]))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
		*(*int32)(unsafe.Add(a, _consts[129])) = d + i
		*(*int32)(unsafe.Add(a, uint32(h+d<<2))) = l0
		return
	}
	return
}
func Fn11939(m *base.Module, l0 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, _consts[133]))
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
	Fn11937(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto h
	}
	goto g
f:
	t = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto c
h:
	return 0
b:
	c = Fn11250(m, b+108, 8488787, 6)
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
	n = 8779938
	if l == n {
		goto i
	}
	d = l
	e = n
	o = 12
j:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[70]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[70]))))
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
func Fn11949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, c, b, i, e, j, d, k, f, l, n, o, p, q, g int32
	_ = n
	h = m.G0
	c = h - 16
	m.G0 = c
	b = Fn9436(m, l1&-8+24)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 644245094401
	e = b + 16
	if l1 != 0 {
		goto c
	}
d:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+e))) = uint8(j)
	d = Fn9436(m, l3&-8+24)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 644245094401
	f = d + 16
	if l3 != 0 {
		goto e
	}
f:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+f))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	n = Fn11283(m, 25663488, b, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if p&64 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	g = q - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	Fn27978(m, b)
	a = m.M
b:
	m.G0 = c + 16
	return
a:
	return
c:
	base.MemoryCopy(m, e, l0, l1)
	goto d
e:
	base.MemoryCopy(m, f, l2, l3)
	goto f
}
func Fn12249(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, j, c, d, f, e, k, o, p, q, r, s, t, l, g int32
	var n, h, u, v, w int32
	_, _ = r, v
	i = 0
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = i
	d = j
	f = j
e:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if e == 32 {
		goto a
	}
	if 2 <= uint32((e-9)&255) {
		goto f
	}
	if e != 10 {
		goto a
	}
	k = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o + k
g:
	l = c + 1
	if l < c {
		goto h
	}
	g = l
i:
	n = 1
	h = d + n
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if u != 0 {
		c = g
		d = h
		f = f + n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	v = Fn12331(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	i = g
	goto d
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 1
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if c < 5 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if p&64 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 249 < q-f {
		goto b
	}
	r = Fn12331(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
b:
	return c
f:
	if e != 13 {
		goto j
	}
	goto a
c:
	return 0
h:
	g = 2147483647
	goto i
}
func Fn12307(m *base.Module, l0 int32) int32 {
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
func Fn12428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = *(*int32)(unsafe.Add(a, _consts[134]))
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
	j = Fn12158(m, f, l1, -1)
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
	p = *(*int32)(unsafe.Add(a, _consts[135]))
	if p == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, _consts[136]))
	if q == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, _consts[136]))
	m.T0[r].(func(*base.Module, int32))(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return b
b:
	l = Fn12622(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
	goto h
c:
	Fn12410(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto g
i:
	g = Fn12622(m, l2)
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
func Fn12430(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, b, u, j, v, w, n, k, o, d, p, e, x, q, r, l int32
	var s, f, g, h, y, z, i int32
	var c int64
	if l2 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[134]))
	b = m.T0[t].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	if b != 0 {
		goto g
	}
	j = 25496368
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
	v = *(*int32)(unsafe.Add(a, _consts[135]))
	if v == 0 {
		i = b
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[136]))
	if w == 0 {
		i = b
		goto b
	}
	f = 25695204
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
func Fn12431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, h, e, i, j, k, l, n, o, p int32
	var d int64
	c = Fn12429(m, l0, l1, l2, 0)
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
	Fn12410(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto e
h:
	Fn12410(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
f:
	g = *(*int32)(unsafe.Add(a, _consts[134]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23247712
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
	e = Fn12622(m, l3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	if e == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, _consts[135]))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[136]))
	if k == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[136]))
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
func Fn12449(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, i, b, j, k, l, n, o, p, q, d, e int32
	if l0 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch f - 14 {
	case 0:
		goto d
	default:
	case 3:
		goto e
	case 4:
		goto c
	}
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e != 0 {
		goto h
	}
i:
	if d != 0 {
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
c:
	return
e:
	Fn12440(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto l
	}
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if l0 == g {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if h != l0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	goto n
l:
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 2 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l0 == n {
		goto p
	}
q:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if p != l0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto g
o:
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if k != l0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	goto b
p:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	goto q
h:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = d
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	goto k
}
func Fn12496(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, d, p, q, e, r, s, f, t, u, g int32
	var v, w, h, x, y, i, z, A, j, B, C, D, E int32
	if l0 != 0 {
		goto c
	}
d:
	return
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto e
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto i
	}
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e != 0 {
		goto k
	}
l:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f != 0 {
		goto m
	}
n:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto o
	}
p:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto q
	}
r:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto s
	}
t:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j != 0 {
		goto u
	}
b:
	D = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
e:
	k = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[k].(func(*base.Module, int32))(m, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto f
	}
a:
	return
g:
	n = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[n].(func(*base.Module, int32))(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto h
i:
	p = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[p].(func(*base.Module, int32))(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto j
k:
	r = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[r].(func(*base.Module, int32))(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto l
m:
	t = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[t].(func(*base.Module, int32))(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto n
o:
	v = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[v].(func(*base.Module, int32))(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto p
q:
	x = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[x].(func(*base.Module, int32))(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto r
s:
	z = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[z].(func(*base.Module, int32))(m, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto t
u:
	B = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[B].(func(*base.Module, int32))(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, s, b, t, d, e, f, S, T, u, U, v, g, w, x, y int32
	var h, i, j, V, W, z, X, A, k, B, C, D, l, n, o, Y int32
	var Z, E, aa, F, p, G, H, q, I, ab, c, J, K, L, ac, N int32
	var O, ad, P, r, ae, af, Q int32
	R = m.G0
	s = 16
	b = R - s
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1
	t = 9212265
	if l0 == t {
		goto b
	}
	if l0 == 0 {
		goto h
	}
	d = l0
	e = t
	f = 16
i:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[137]))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[137]))))
	v = T - U
	if v != 0 {
		w = v
		goto j
	}
	if f == 0 {
		goto b
	}
	g = 1
	if u != 0 {
		d = d + g
		e = e + g
		f = f - g
		goto i
	}
b:
	w = 0
j:
	x = w
k:
	if x == 0 {
		q = s
		goto c
	}
	y = 9215171
	if l0 == y {
		goto d
	}
	if l0 == 0 {
		goto l
	}
	h = l0
	i = y
	j = 7
m:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[137]))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[137]))))
	A = W - X
	if A != 0 {
		B = A
		goto n
	}
	if j == 0 {
		goto d
	}
	k = 1
	if z != 0 {
		h = h + k
		i = i + k
		j = j - k
		goto m
	}
d:
	B = 0
n:
	C = B
o:
	if C == 0 {
		q = 7
		goto c
	}
	D = 9212660
	if l0 == D {
		goto e
	}
	if l0 == 0 {
		goto p
	}
	l = l0
	n = D
	o = 5
q:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[137]))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[137]))))
	F = Z - aa
	if F != 0 {
		G = F
		goto r
	}
	if o == 0 {
		goto e
	}
	p = 1
	if E != 0 {
		l = l + p
		n = n + p
		o = o - p
		goto q
	}
e:
	G = 0
r:
	H = G
s:
	if H != 0 {
		c = 0
		goto f
	}
	q = 5
c:
	I = Fn12504(m, q+l0, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if I != 0 {
		c = I
		goto f
	}
	Q = 2
t:
	m.G0 = b + 16
	return Q
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 438
	if c != 0 {
		goto u
	}
	J = l0
v:
	if l1 != 0 {
		goto w
	}
	K = 67108864
x:
	L = Fn12033(m, J, K, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if L < 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	r = 0
g:
	ae = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[ae].(func(*base.Module, int32))(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Q = r
	goto t
h:
	x = -1
	goto k
l:
	C = -1
	goto o
p:
	H = -1
	goto s
a:
	return 0
u:
	J = c
	goto v
w:
	K = 268472320
	goto x
y:
	N = *(*int32)(unsafe.Add(a, _consts[17]))
	switch N - 28 {
	case 0, 16:
		r = 1524
		goto g
	default:
	}
	O = N - 2
	if uint32(O) <= 73 {
		goto z
	}
	P = 1500
A:
	r = P
	goto g
z:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[138]))))
	P = ad
	goto A
}
func Fn12660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, b, p, d, q, c, r, s, e, i, j, t, u, f, g, v int32
	var w, k, x, y, l, h, z, A, n int32
	o = *(*int32)(unsafe.Add(a, _consts[134]))
	b = m.T0[o].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	switch l0 - 5 {
	case 0, 3:
		goto d
	default:
	}
e:
	e = 0
	if l1 == e {
		f = e
		g = e
		goto b
	}
	i = e
	j = l1
f:
	t = Fn12622(m, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = i
	g = t
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if f != 0 {
		goto g
	}
h:
	k = 0
	if l2 != 0 {
		goto i
	}
	l = k
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l3 != 0 {
		goto k
	}
	h = l2
l:
	if h != 0 {
		goto m
	}
	n = k
n:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	return b
a:
	return 0
c:
	d = 0
	Fn12202(m, d, d, d, 20, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return b
d:
	c = Fn12659(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if s == 0 {
		f = c
		g = 0
		goto b
	}
	i = c
	j = c
	goto f
g:
	v = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[v].(func(*base.Module, int32))(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto h
i:
	x = Fn12622(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = x
	goto j
k:
	h = l3
	goto l
m:
	z = Fn12622(m, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = z
	goto n
}
func Fn12685(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, d, b, e, t, i, u, j, k, v, f, l, w, n, x, o int32
	var p, y, g, q, z, h, r, A, c int32
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if s&8 != 0 {
		goto d
	}
	d = 50000
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch t - 34 {
	case 0:
		goto f
	default:
		c = 0
	case 5:
		goto g
	}
a:
	return c
d:
	d = 10000000
	goto e
b:
	A = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = A + 1
	c = r
	goto a
g:
	n = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + n
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + n
	o = 0
	p = Fn12682(m, l0, 23283548, o, o, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if z != 39 {
		c = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q + 1
	h = g
	r = p
	goto b
f:
	i = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + i
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + i
	j = 0
	k = Fn12682(m, l0, 23283540, j, j, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if w != 34 {
		c = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l + 1
	h = f
	r = k
	goto b
c:
	return 0
}
func Fn12805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, j, b, k, f, l, h, i, n, o, g, p, q, r, s, t int32
	var d int32
	var c int64
	e = 0
	if l0 == e {
		d = e
		goto b
	}
	if l1 == 0 {
		d = e
		goto b
	}
	if l3 == 0 {
		d = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[134]))
	b = m.T0[j].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	i = Fn12622(m, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto d
	}
	q = Fn12806(m, l0, l1, l2, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		goto e
	}
	if l2 != 0 {
		d = l2
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = t
b:
	return d
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	f = 0
	Fn12202(m, f, f, f, 14, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
d:
	Fn12792(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	g = 0
	Fn12202(m, g, g, g, 14, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
e:
	Fn12792(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
}
func Fn12866(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, o, b, p, g, q, h, r, s, t, c, i, u, d, v, j int32
	var k, w, l, x, y, z, A, n, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if f != 0 {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 10
	o = *(*int32)(unsafe.Add(a, _consts[134]))
	b = m.T0[o].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = b
	if b != 0 {
		c = b
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto c
	}
	h = 0
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12202(m, g, h, s, 19, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if u <= i {
		goto e
	}
	n = c
	e = i
f:
	*(*int32)(unsafe.Add(a, uint32(n+e<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = l1
	return
a:
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = q
	goto d
e:
	d = Fn12620(m, c, 4, l0+92, 10)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = d
		A = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		n = d
		e = A
		goto f
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k == j {
		goto g
	}
	l = j
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = x + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12202(m, k, l, y, 19, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = w
	goto h
}
func Fn12905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, c, i, j, b, k, l, d, n, o, e, p, q, r, f, s int32
	var t, g, u int32
	h = m.G0
	c = h - 16
	m.G0 = c
	if l3 == 0 {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r != 4 {
		goto e
	}
	g = Fn12877(m, l3, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+112)) = g
a:
	m.G0 = c + 16
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[139]))
	j = *(*int32)(unsafe.Add(a, _consts[140]))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	k = Fn12213(m, b, i, j, b, b, 19, 1, 2, b, l1, b, b, b, 9302977, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if 0 <= k {
		goto a
	}
	d = 0
	Fn12202(m, d, d, d, 19, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto a
	}
b:
	return
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if o == 35 {
		goto a
	}
	e = 0
	Fn12869(m, l3, e, 1, 9320278, l1, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 37
	goto a
e:
	f = 0
	Fn12869(m, l3, f, 1, 9304105, l1, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 37
	goto a
}
func Fn12965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var f, j, a, k, l, g, h, n, d, c, o, e, p, i, q, r int32
	_ = k
	f = 0
	j = m.G0
	a = j - 48
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = f
	k = Fn12938(m, a+44, f, l2)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if l4 != 0 {
		goto d
	}
	if l3 != 0 {
		goto e
	}
	d = l2
f:
	c = *(*int32)(unsafe.Add(b, uint32(a)+44))
	if l5 != 0 {
		goto g
	}
	e = 0
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(a))) = c
	Fn12946(m, l0, d, l1, 2, c, e, e, 9341668, a)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(b, uint32(a)+44))
	if i != 0 {
		goto h
	}
c:
	m.G0 = a + 48
	return
a:
	return
d:
	g = *(*int32)(unsafe.Add(b, uint32(a)+44))
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = l4
	if l3 != 0 {
		goto i
	}
	h = l2
j:
	Fn12946(m, l0, h, l1, 2, g, l4, 0, 9339667, a+32)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
i:
	h = l3
	goto j
e:
	d = l3
	goto f
g:
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l5
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c
	Fn12946(m, l0, d, l1, 2, c, l5, 0, 9339512, a+16)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
h:
	q = *(*int32)(unsafe.Add(b, _consts[99]))
	m.T0[q].(func(*base.Module, int32))(m, i)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12970(m *base.Module, l0 int32) int32 {
	var a int32
	switch l0 - 1 {
	case 0, 3:
		a = 8649970
		goto a
	case 1:
		goto b
	case 2, 8, 9, 10, 11, 12, 18, 19, 20:
		goto c
	case 4:
		goto d
	case 5:
		goto e
	case 6:
		goto f
	case 7:
		goto g
	case 13:
		goto h
	case 14:
		goto i
	case 15:
		goto j
	case 16:
		goto k
	case 17:
		goto l
	case 21:
		goto m
	case 22:
		goto n
	case 23:
		goto o
	case 24:
		goto p
	case 25:
		goto q
	default:
	}
	switch l0 - 2000 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
c:
	a = 8463208
a:
	return a
s:
	return 8650987
r:
	return 8870899
b:
	return 9227063
o:
	return 8458210
n:
	return 8458186
m:
	return 8458237
p:
	return 8835241
g:
	return 9235731
f:
	return 9238243
e:
	return 9238220
l:
	return 8660708
j:
	return 8649575
k:
	return 8649552
i:
	return 8660729
q:
	return 8797076
h:
	return 8660688
d:
	return 8649684
}
func Fn13082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, o, p, q, b, r, s, t, u, e, f, c, g, h, i, j int32
	var v, w, x, y, z, k, A, B, C, l, D, E, d, F, G, H int32
	var I, J int32
	n = Fn12622(m, 9297490)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn12636(m, n, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = Fn12636(m, p, 9343065)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = 2
	f = t + u<<(uint(e)%32)
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if i == g {
		goto e
	}
	w = Fn12622(m, 8389264)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn12636(m, w, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = Fn12636(m, y, 8389010)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		l = k
		goto b
	}
	B = Fn12636(m, k, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = B
f:
	Fn12930(m, l0, e, 1877, g, h, b, d, l3, l4, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[G].(func(*base.Module, int32))(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	if b != 0 {
		goto g
	}
d:
	return
a:
	return
b:
	D = Fn12636(m, l, 9245950)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = D
	goto f
e:
	if c == 0 {
		goto h
	}
	j = 0
	Fn12930(m, l0, 2, 1877, j, h, b, c, l3, l4, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
h:
	l = 0
	goto b
g:
	I = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[I].(func(*base.Module, int32))(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn13183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, g, d, l, n, o, p, h, q, r, e, s, t, u, v int32
	var f, w, i, x, j, y, z, A, B, C, b int32
	c = -1
	if l0 == 0 {
		b = c
		goto b
	}
	if l1 == 0 {
		b = c
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if k == 0 {
		b = c
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if g != 0 {
		h = g
		goto c
	}
	d = Fn12218(m, 10)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = d
	if d != 0 {
		h = d
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	Fn12202(m, n, 0, o, 12, l0+136)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return -1
b:
	return b
c:
	if l2 == 0 {
		goto d
	}
	e = Fn12622(m, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	f = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	i = Fn12223(m, w, l1, f, f, e, 8810, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i != 1 {
		goto f
	}
	j = 0
g:
	if 0 <= j {
		b = f
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	Fn12202(m, y, 0, z, 12, l0+136)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[B].(func(*base.Module, int32))(m, e)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		b = -1
		goto b
	}
a:
	return 0
d:
	q = Fn12238(m, h, l1, 8810)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	Fn12202(m, t, 0, u, 12, l0+136)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return -1
f:
	j = i
	goto g
}
func Fn13308(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = Fn27955(m, c)
	a = m.M
	j = Fn27955(m, l2)
	a = m.M
	d = Fn27977(m, i+j+3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d
	if d == 0 {
		goto e
	}
	k = Fn27955(m, c)
	a = m.M
	l = Fn27955(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9297678
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	n = Fn27917(m, d, k+l+3, 8558870, b)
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
	Fn27978(m, e)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = -4
	goto a
f:
	return
}
func Fn13379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[17])) = f
	k = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if k == f {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 0 {
		goto a
	}
	g = l0 + 2708
	n = Fn13701(m, g)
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
	Fn13929(m, l0)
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
func Fn13659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, k, l, c, d, s, t, g, h, i, n, o, j, p, q int32
	var u, r, v, w, x, e int32
	b = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == b {
		e = b
		goto a
	}
	if f&1 != 0 {
		e = b
		goto a
	}
	k = 128
	l = int32(uint32(f) >> 1)
	if uint32(k) <= uint32(l) {
		goto c
	}
	c = l
d:
	d = Fn15743(m, c, 2, 8987455, 3692)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if d == 0 {
		e = b
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = d
	h = t
	i = b
e:
	if uint32(h) < 2 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	j = 2
	p = h - j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + j
	q = 8
	u = o<<(uint(q)%32) | int32(uint32(o)>>(uint(q)%32))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(u)
	r = i + 1
	if c != r {
		g = g + j
		h = p
		i = r
		goto e
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn15841(m, w, 8987455, 3702)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	e = 1
a:
	return e
c:
	c = k
	goto d
b:
	return 0
f:
	if c == i {
		goto g
	}
	Fn15841(m, d, 8987455, 3698)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	return 0
}
func Fn13671(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = Fn16834(m, f)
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
	C = Fn13423(m, 0, 393232, i, f)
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
	o = Fn16834(m, b)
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
	O = Fn13423(m, 0, 393233, j, b)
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
	y = Fn15586(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = y
	goto h
i:
	A = Fn13422(m, l0, 393232, i, 0, f)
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
	J = Fn15586(m, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = J
	goto q
r:
	L = Fn13422(m, l0, 393233, j, 0, b)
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
func Fn13697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, i, c, j, k, l, n, o, p, q, f, r, g, s, t, u int32
	var v, b, d, w, h int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != 0 {
		goto e
	}
	if l2 != 0 {
		goto f
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn15841(m, s, 8988359, 584)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+2800))
	*(*int32)(unsafe.Add(a, uint32(l0)+2800)) = u + 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b = l2
	d = v
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = d - b
	if b == d {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = w + b
g:
	h = 1
h:
	return h
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	goto g
e:
	if l2 == 0 {
		goto i
	}
	c = l2
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+2728))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+2720))
	l = *(*int32)(unsafe.Add(a, uint32(k)+36))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, j, e, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn13698(m, l0, 0, n, 8988359, 574)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p <= 0 {
		h = 0
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if c != f {
		b = c
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+2800))
	*(*int32)(unsafe.Add(a, uint32(l0)+2800)) = r + 1
	goto d
i:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c = i
	goto j
a:
	return 0
f:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if l2 != g {
		b = l2
		d = g
		goto c
	}
	goto b
	goto b
}
func Fn13717(m *base.Module, l0 int32) int32 {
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
	u = Fn14244(m, r, s+t, i, b+12)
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
	K = Fn13745(m, l0)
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
	Fn13349(m, I)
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
	A = Fn14244(m, x, y, z, b+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn15841(m, C, 8982350, 563)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn15841(m, E, 8982350, 564)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn13347(m, e)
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
func Fn13733(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, r, g, b, s, h, t, c, u, v, d, e, i, j, k int32
	var l, f, n, w, x, y, z, o int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+992))
	if p == 0 {
		goto d
	}
	o = 1
e:
	return o
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+2500))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r != 0 {
		goto f
	}
	g = 5
g:
	b = q + g
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+50)))
	if s&2 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+2672))
	if h == 0 {
		d = b + 1351
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+2660))
	c = 0
	u = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, t, 15, c, c, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	d = b + 1351
c:
	e = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+996))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+2680))
	if uint32(j) <= uint32(e) {
		goto h
	}
	k = j
i:
	l = d * k
	if uint32(l) < uint32(i) {
		goto j
	}
	f = l
k:
	n = Fn15838(m, f, 8979225, 261)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if n == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1000)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+992)) = n
	o = e
	goto e
f:
	g = 13
	goto g
b:
	d = b + 327
	goto c
a:
	return 0
h:
	k = e
	goto i
j:
	f = i
	goto k
l:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8979225, 267, 8609014)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn13731(m, l0, -1, 524303)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
}
func Fn13771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32, l18 int32, l19 int32, l20 int32, l21 int32, l22 int32, l23 int32, l24 int32, l25 int32, l26 int32, l27 int32, l28 int32, l29 int32, l30 int32, l31 int32) int32 {
	a := m.M
	var d, i, b, e, j, f, k, l, n, g, o, h, p, q, c int32
	d = Fn13742(m, l0, l1, l2, l3, l4, l5, l15, l16, l18, l21, l22, l23, l26, l27, l28, l29, l31)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d != 1 {
		c = d
		goto b
	}
	switch l2 - 769 {
	case 0, 1, 2:
		goto d
	case 3:
		goto e
	default:
	}
	if l2 != 65536 {
		goto f
	}
	b = 23324728
c:
	e = *(*int32)(unsafe.Add(a, uint32(l31)))
	*(*int32)(unsafe.Add(a, uint32(e)+2684)) = b
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	f = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, e, l5, l9, l10, l11, l12, l13, l14, l15, l16, l17, l18, l19)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f == 1 {
		c = 1
		goto b
	}
	h = f
g:
	p = *(*int32)(unsafe.Add(a, uint32(l31)))
	Fn13743(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l31))) = 0
	c = h
b:
	return c
a:
	return 0
f:
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8979225, 1381, 8595512)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 20, 786691, g, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = -2
	goto g
d:
	b = 23324412
	goto c
e:
	b = 23324556
	goto c
}
func Fn13834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, e, b, j, k, l, f, n, c, d, o, p, q, r, s, t int32
	var u, v, w, x, h, y, i int32
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+924)) = g
	e = *(*int32)(unsafe.Add(a, uint32(l0)+2212))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+2208))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if j == g {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if k != 0 {
		return 2
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+2396))
	switch l {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	if b != 0 {
		c = b
		d = e
		goto b
	}
	return 2
b:
	o = Fn15882(m, l1, 16, 2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	q = Fn15871(m, l1, 2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	s = Fn15885(m, l1, c, d, 2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
	u = Fn15872(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto g
	}
c:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8975409, 599, 8642503)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	Fn13931(m, l0, 80, 786691, h, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+2296))
	if b == 0 {
		goto h
	}
	if f == 0 {
		c = b
		d = e
		goto b
	}
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+2300))
	c = f
	d = n
	goto b
f:
	if b != 0 {
		c = b
		d = e
		goto b
	}
	return 2
h:
	if f != 0 {
		goto i
	}
	return 2
g:
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+924)) = i
	return i
a:
	return 0
}
func Fn13860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, k, l, f, g, n, o, h, p, q, r, i, s, j, t int32
	var u, v, w, c, x, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 2 <= uint32(e) {
		goto c
	}
d:
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2125, 8526453)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	Fn13931(m, l0, 50, 159, h, h)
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
	t = Fn13708(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		d = j
		goto b
	}
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2146, 8526453)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = 0
	Fn13931(m, l0, 80, 786691, c, c)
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
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2135, 8526453)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	Fn13931(m, l0, 47, 116, i, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
}
func Fn13877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, k, b, l, c, d, v, w, n, x, y, z, A, o, B, e int32
	var f, g, p, q, r, h, s, i, C, D, t, E, u int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 0 {
		goto c
	}
d:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8977694, 60, 8790902)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = 0
	Fn13931(m, l0, 50, 336, n, n)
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
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8977694, 66, 8790902)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 0
	Fn13931(m, l0, 40, 337, o, o)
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
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8977694, 80, 8790902)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = 0
	Fn13931(m, l0, 40, 337, t, t)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return 0
}
func Fn13952(m *base.Module, l0 int32) int32 {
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
func Fn13988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, j, b, e, k, l, n, f, o, p, q, r, s, t, u, g int32
	var v, h, w, x, i, y, z, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	e = Fn17027(m, l2, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e < 0 {
		goto d
	}
	p = Fn15869(m, l1, e, b+12, 3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto e
	}
f:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8987079, 991, 8485069)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
	Fn13931(m, l0, 80, 786691, g, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = d
c:
	m.G0 = b + 16
	return c
a:
	return 0
d:
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8987079, 985, 8485069)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	Fn13931(m, l0, 80, 524295, f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = d
	goto c
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(h)+116))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+40)))
	if x&8 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i < 772 {
		goto b
	}
	if i == 65536 {
		goto b
	}
	y = Fn13785(m, l0, l1, 4096, l2, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	c = 0
	goto c
e:
	r = Fn17027(m, l2, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == e {
		goto g
	}
	goto f
b:
	c = 1
	goto c
	goto b
}
func Fn14494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = Fn14118(m, t, 0, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if h < 0 {
		e = d
		goto a
	}
	f = Fn15838(m, h, 8983920, 217)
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
	z = Fn14118(m, x, c+12, y)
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
func Fn14661(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, j, f, k, l, n, c, g, o, p, q, r, h, s int32
	var t, u, v, w, x, y, z, A, B, i, C int32
	if l0 == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d - e
	if d <= e {
		goto f
	}
b:
	return
e:
	return
g:
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8987018, 64, 8850241)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 37, 107, i, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if j&4 != 0 {
		c = b
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		c = b
		goto c
	}
	k = m.T0[f].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = n
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if g == 0 {
		goto d
	}
	o = m.T0[g].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8987018, 70, 8850241)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 37, 102, h, h)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn16448(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn15841(m, v, 8987018, 75)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn15841(m, x, 8987018, 76)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15841(m, l0, 8987018, 78)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, f, g, h, i, j, k, l, n, o, p, q, r, b, s, t int32
	var u, e, v, w, x, y, z, A, B, C, D, c, E int32
	d = 0
	if 1 < uint32(l3) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if base.B2i32(i == 0) == 0 {
		goto f
	}
b:
	j = Fn14822(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
f:
	if l2 == 0 {
		goto c
	}
	if l3 != 0 {
		goto c
	}
	l = Fn14821(m, l0, l1, l2, 0, l6)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
a:
	return 0
c:
	if l2 != 0 {
		goto d
	}
	if l3 != 1 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l5)))
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	q = Fn14821(m, l0, l1, o, p, l6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
d:
	b = Fn14790(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	w = Fn14821(m, l0, b, l2, 0, l6)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		c = d
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l5)))
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	A = Fn14821(m, l0, l1, y, z, l6)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		c = d
		goto e
	}
	C = Fn14809(m, l0, l1, b, l1, l6)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = base.B2i32(C != 0)
e:
	Fn14787(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return c
g:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8981122, 902, 8701823)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 16, 524304, e, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 0
}
func Fn14781(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, q, r, i, s, j, e, t, d, u, k, l, n int32
	var v, w, o, x, p, y, z, c int32
	b = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == b {
		c = b
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		c = b
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+156))
	if h == 0 {
		goto d
	}
	j = 0
	e = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l0, j, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e == 0 {
		c = b
		goto b
	}
	d = Fn15838(m, e, 8972899, 997)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d == 0 {
		c = b
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+156))
	if n == 0 {
		goto e
	}
	p = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if p != 0 {
		goto f
	}
c:
	Fn15841(m, d, 8972899, 1001)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
b:
	return c
d:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8972899, 922, 8488009)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 16, 786689, i, i)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return 0
	}
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	c = p
	goto b
e:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8972899, 922, 8488009)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 16, 786689, o, o)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn14783(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, d, l, n, o, p, q, e, r, s, f, g, t int32
	var u, h, v, w, c, x int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto c
	}
	b = Fn15839(m, 56, 8982134, 74)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
e:
	c = 0
b:
	x = m.G0
	m.G0 = x + 32
	return c
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	if l1 != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	n = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	o = Fn15809(m, 8, b, b+36)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto i
	}
	r = m.T0[e].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto j
	}
	f = 786693
	g = 104
k:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8982134, g, 8459095)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 16, f, h, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
l:
	Fn14757(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto e
f:
	d = Fn15852(m, l1, 8982134, 86)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	if d == 0 {
		goto l
	}
	goto g
h:
	f = 524303
	g = 98
	goto k
i:
	c = b
	goto b
j:
	c = b
	goto b
}
func Fn14807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8987316, 938, 8543009)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 16, 101, g, g)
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
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8987316, 934, 8543009)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 16, 786689, d, d)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = 0
		goto b
	}
a:
	return 0
c:
	t = Fn14808(m, l0, l1)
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
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8987316, 942, 8543009)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 16, 106, h, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = 0
	goto b
}
func Fn14809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, d, l, n, e, o, p, c, f, g, q, h, i, r, j, s int32
	var t, u, v, k, w, x, y int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if d == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != p {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b != s {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if b == t {
		goto c
	}
a:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	Fn14960(m, 8987316, 975, 8936228)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	k = 0
	Fn14961(m, 16, 101, k, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	return 0
d:
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	Fn14960(m, 8987316, 970, 8936228)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = 0
	Fn14961(m, 16, 786689, e, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return 0
	}
b:
	return 0
c:
	x = m.T0[d].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	return x
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c != f {
		goto f
	}
	g = 0
g:
	if g != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b != q {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if c != h {
		goto h
	}
	i = 0
i:
	if i != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if b != r {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if j == 0 {
		goto c
	}
	if j != c {
		goto a
	}
	goto c
f:
	g = f
	goto g
h:
	i = h
	goto i
}
func Fn14902(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, d, o, p, e, q, f, r, s, t, g int32
	var u, v, w, h, x int32
	var y, z, A, i int64
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto b
	}
	b = Fn15839(m, 32, 8986853, 334)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
d:
	h = 0
e:
	x = m.G0
	m.G0 = x + 32
	return h
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	y = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	i = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	c = base.I32_wrap_i64(i)
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n + 1
	d = Fn14915(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+108))
	e = p
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = m.T0[q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f != 0 {
		goto h
	}
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8986853, 347, 8624820)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 60, 786691, g, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14913(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15841(m, b, 8986853, 355)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
f:
	e = 0
	goto g
h:
	h = b
	goto e
}
func Fn14932(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, z, f, g, A, b, h, R, i, S, B, C, T, D, j int32
	var k, l, E, F, c, n, U, o, V, G, H, W, I, p, q, r int32
	var J, K, d, s, X, t, Y, L, N, Z, O, u, v, w, P, Q int32
	var aa, e int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if x != y {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != 0 {
		goto c
	}
	A = 0
d:
	if A == 0 {
		goto e
	}
	b = f
	h = g
f:
	R = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	i = Fn15801(m, R)
	a = m.M
	S = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	B = Fn15801(m, S)
	a = m.M
	if i != B {
		D = B
		goto g
	}
	C = 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if T != 0 {
		b = b + C
		h = h + C
		goto f
	}
	D = i
g:
	j = i - D
h:
	if j != 0 {
		e = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l != 0 {
		goto i
	}
	E = 0
j:
	if E == 0 {
		goto k
	}
	c = k
	n = l
l:
	U = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	o = Fn15801(m, U)
	a = m.M
	V = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	G = Fn15801(m, V)
	a = m.M
	if o != G {
		I = G
		goto m
	}
	H = 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if W != 0 {
		c = c + H
		n = n + H
		goto l
	}
	I = o
m:
	p = o - I
n:
	if p != 0 {
		e = p
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r != 0 {
		goto o
	}
	J = 0
p:
	if J == 0 {
		goto q
	}
	d = q
	s = r
r:
	X = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	t = Fn15801(m, X)
	a = m.M
	Y = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	L = Fn15801(m, Y)
	a = m.M
	if t != L {
		O = L
		goto s
	}
	N = 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Z != 0 {
		d = d + N
		s = s + N
		goto r
	}
	O = t
s:
	u = t - O
t:
	if u != 0 {
		e = u
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if w != 0 {
		goto u
	}
	P = 0
v:
	if P == 0 {
		goto w
	}
	aa = Fn27948(m, v, w)
	a = m.M
	e = aa
a:
	return e
b:
	if x < y {
		goto x
	}
	z = 1
y:
	return z
x:
	z = -1
	goto y
c:
	A = f
	goto d
e:
	if f == 0 {
		j = base.B2i32(g != 0)
		goto h
	}
	return -1
i:
	E = k
	goto j
k:
	F = 0
	if k == F {
		p = base.B2i32(l != F)
		goto n
	}
	return -1
o:
	J = q
	goto p
q:
	K = 0
	if q == K {
		u = base.B2i32(r != K)
		goto t
	}
	return -1
u:
	P = v
	goto v
w:
	if v != 0 {
		goto z
	}
	Q = base.B2i32(w != 0)
A:
	return Q
z:
	Q = -1
	goto A
}
func Fn14946(m *base.Module) {
	a := m.M
	var c, n, d, b, g, o, h, p, e, i, f, j, q, r, k, s int32
	var t, l int32
	c = Fn14947(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
c:
	return
a:
	return
b:
	d = -64
d:
	b = d + c
	g = b + 384
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if o&1 != 0 {
		goto e
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b+256))) = e
	*(*int32)(unsafe.Add(a, uint32(b+320))) = e
	i = e
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = i
g:
	*(*int32)(unsafe.Add(a, uint32(b+512))) = -1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b+192))) = f
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = f
	*(*int32)(unsafe.Add(a, uint32(b+128))) = f
	j = b + 448
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn15841(m, q, 8744670, 109)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	k = b + 576
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn15841(m, s, 8744670, 111)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	l = d + 4
	if l != 0 {
		d = l
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+576)) = 0
	goto c
e:
	h = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if h == 0 {
		goto g
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(p)
	i = 1
	goto f
}
func Fn15042(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, l, n, f, o, p, q, c, d, r, g, s, t, u int32
	var h, v, e int32
	var i, w, x int64
	j = m.G0
	b = j - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l1
	if l0 != 0 {
		goto e
	}
f:
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8981004, 26, 8533894)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 6, 147, f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	e = -2
c:
	m.G0 = b + 80
	return e
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if q == 408 {
		goto d
	}
	e = -1
	goto c
e:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if k&8 != 0 {
		goto g
	}
	goto f
a:
	return 0
d:
	if l1 <= 0 {
		goto b
	}
	c = b + 32
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(c))) = 8685517
	d = b + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(d))) = i
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	w = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = x
	g = Fn15654(m, l0, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g != -2 {
		e = g
		goto c
	}
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8981004, 171, 8685453)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 6, 147, h, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15153(m *base.Module, l0 int32) {
	a := m.M
	var w, H, c, d, e, f, x, g, I, J, y, n, ar, h, K, L int32
	var N, as, at, z, A, O, P, Q, R, S, o, p, i, T, U, B int32
	var q, au, j, V, W, X, av, aw, C, D, Y, Z, aa, ab, ac, r int32
	var s, k, ad, ae, E, t, ax, l, af, ag, ah, ay, az, F, G, ai int32
	var aj, ak, al, am, u, v, an, b, aA, aB, ao, aC, ap, aD, aq, aE int32
	w = 0
	if l0 == w {
		goto a
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = H
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == H {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = w
	x = w
m:
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	if g != 0 {
		goto n
	}
	I = 0
o:
	if I == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y != 0 {
		goto q
	}
	n = 1
r:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if y != ar {
		o = n
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if K < h {
		o = n
		goto b
	}
	if y != 0 {
		goto s
	}
	L = -1
t:
	if h < K {
		goto i
	}
	if h <= 0 {
		goto u
	}
	N = h<<2 - 4
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	z = N + as
	A = at + N
	O = h + 1
v:
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(Q) < uint32(P) {
		o = n
		goto b
	}
	if uint32(P) < uint32(Q) {
		goto i
	}
	R = 4
	S = O - 1
	if 2 <= S {
		z = z - R
		A = A - R
		O = S
		goto v
	}
	p = 0
e:
	if p != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143])))
	if i != 0 {
		goto w
	}
	T = 0
x:
	if T == 0 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B != 0 {
		goto z
	}
	q = 1
A:
	au = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if B != au {
		r = q
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if V < j {
		r = q
		goto c
	}
	if B != 0 {
		goto B
	}
	W = -1
C:
	if j < V {
		goto j
	}
	if j <= 0 {
		goto D
	}
	X = j<<2 - 4
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	C = X + av
	D = aw + X
	Y = j + 1
E:
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(aa) < uint32(Z) {
		r = q
		goto c
	}
	if uint32(Z) < uint32(aa) {
		goto j
	}
	ab = 4
	ac = Y - 1
	if 2 <= ac {
		C = C - ab
		D = D - ab
		Y = ac
		goto E
	}
	s = 0
g:
	if s != 0 {
		goto f
	}
	if e == 0 {
		goto F
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	if k != 0 {
		goto G
	}
	ad = 0
H:
	if ad == 0 {
		goto I
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if E != 0 {
		goto J
	}
	t = 1
K:
	ax = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if E != ax {
		u = t
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if af < l {
		u = t
		goto d
	}
	if E != 0 {
		goto L
	}
	ag = -1
M:
	if l < af {
		goto k
	}
	if l <= 0 {
		goto N
	}
	ah = l<<2 - 4
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	F = ah + ay
	G = az + ah
	ai = l + 1
O:
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(ak) < uint32(aj) {
		u = t
		goto d
	}
	if uint32(aj) < uint32(ak) {
		goto k
	}
	al = 4
	am = ai - 1
	if 2 <= am {
		F = F - al
		G = G - al
		ai = am
		goto O
	}
	v = 0
h:
	if v != 0 {
		goto f
	}
	b = x*28 + 23445328
l:
	if b == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aA == 0 {
		goto P
	}
Q:
	if b == 0 {
		goto R
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = aC
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ap
	if b == 0 {
		goto T
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aq = aD
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aq
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aE + 1
a:
	return
F:
	b = f + 23445328
	goto l
V:
	b = 0
	goto l
f:
	an = f + 28
	if an != 392 {
		f = an
		x = x + 1
		goto m
	}
	goto V
n:
	I = c
	goto o
p:
	if c != 0 {
		goto W
	}
	J = base.B2i32(g != 0)
X:
	p = J
	goto e
W:
	J = -1
	goto X
q:
	n = -1
	goto r
b:
	p = o
	goto e
s:
	L = 1
	goto t
i:
	o = L
	goto b
u:
	p = 0
	goto e
w:
	T = d
	goto x
y:
	if d != 0 {
		goto Y
	}
	U = base.B2i32(i != 0)
Z:
	s = U
	goto g
Y:
	U = -1
	goto Z
z:
	q = -1
	goto A
c:
	s = r
	goto g
B:
	W = 1
	goto C
j:
	r = W
	goto c
D:
	s = 0
	goto g
G:
	ad = e
	goto H
I:
	if e != 0 {
		goto aa
	}
	ae = base.B2i32(k != 0)
ab:
	v = ae
	goto h
aa:
	ae = -1
	goto ab
J:
	t = -1
	goto K
d:
	v = u
	goto h
L:
	ag = 1
	goto M
k:
	u = ag
	goto d
N:
	v = 0
	goto h
P:
	if b == 0 {
		goto ac
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ao = aB
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ao
	goto Q
ac:
	ao = 0
	goto ad
R:
	ap = 0
	goto S
T:
	aq = 0
	goto U
}
func Fn15246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, w, b, q, x, e, y, z, c, r, A, f, i, j, k, s int32
	var t, u, l, v, n, B, C, D, E, g, d, h, F, G, H, I int32
	var J, K, o int32
	p = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	q = Fn15839(m, 8, 8979623, 36)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	e = -1
	if q == 0 {
		o = e
		goto c
	}
	y = Fn15244(m, b+12, b+8, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if y == 0 {
		goto e
	}
	r = Fn14739(m, c, b+4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l3 != r {
		goto f
	}
	i = 0
	if l3 == i {
		n = i
		goto d
	}
	j = l2
	k = f
	s = l3
g:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if t == u {
		goto h
	}
	n = t - u
d:
	if n != 0 {
		g = l3
		d = e
		h = f
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l4)+92))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, c, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = l3
	d = D
	h = f
b:
	Fn15843(m, h, g, 8979623, 214)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c == 0 {
		o = d
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn14337(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn14337(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15841(m, c, 8979623, 47)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = d
c:
	m.G0 = b + 16
	return o
a:
	return 0
e:
	g = -1
	d = e
	h = p
	goto b
f:
	g = r
	d = e
	h = f
	goto b
h:
	l = 1
	v = s - l
	if v != 0 {
		j = j + l
		k = k + l
		s = v
		goto g
	}
	n = i
	goto d
}
func Fn15274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, q, b, r, i, s, j, d, k, l, e, t, u, v, w, x int32
	var f, n, y, z, g, o, p, A, B, C, D, E, F, c int32
	h = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r != 0 {
		goto d
	}
	d = h
e:
	switch l3 {
	case 0:
		f = h
		goto c
	default:
	case 2:
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	f = x
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	n = 0
	y = Fn14268(m, l0, 9343559, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y <= 0 {
		c = n
		goto b
	}
	g = n
	o = f
	p = 0
g:
	A = Fn15192(m, l0, 9156766, p, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		c = g
		goto b
	}
	C = Fn15192(m, l0, 9297334, o, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		c = g
		goto b
	}
	E = Fn15702(m, l0, l1+8, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = base.B2i32(E != 0)
b:
	m.G0 = b + 32
	return c
d:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		goto h
	}
	s = Fn14336(m, i)
	a = m.M
	j = s
i:
	d = j
	goto e
h:
	j = -1
	goto i
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if l == 0 {
		f = k
		goto c
	}
	e = 0
	t = Fn14249(m, l0, l2, 128)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8411301
	v = Fn14268(m, l0, 9343581, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 < v {
		g = e
		o = k
		p = l
		goto g
	}
	c = e
	goto b
a:
	return 0
}
func Fn15391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = Fn15855(m, g+9, d, 8982276, 235)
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
	f = Fn15378(m, c, l3, l2, o, c, c, c)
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
	s = Fn15603(m, l0, r, f)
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
func Fn15395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, h, n, i, f, j, o, k, p, c, d, l, b, g int32
	e = 0
	if l1 == e {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		g = e
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = 32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	switch c - 1034 {
	case 0:
		d = k
		goto a
	case 1:
		goto g
	default:
	}
	if c == 1087 {
		d = k
		goto a
	}
	d = 57
a:
	if uint32(o) < uint32(d) {
		g = e
		goto d
	}
	l = 32
	switch c - 1034 {
	case 0:
		b = l
		goto b
	case 1:
		goto h
	default:
	}
	if c == 1087 {
		b = l
		goto b
	}
	b = 57
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	if b == 0 {
		goto c
	}
	base.MemoryCopy(m, l1, j+9, b)
c:
	g = 1
d:
	return g
f:
	h = 32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	switch i - 1034 {
	case 0:
		f = h
		goto e
	case 1:
		goto i
	default:
	}
	if i == 1087 {
		f = h
		goto e
	}
	f = 57
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 56
	goto c
g:
	d = 56
	goto a
h:
	b = 56
	goto b
}
func Fn15720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, l, b, c, n, d, g, o, h, e, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, i, E, F, G, j int32
	var k, H, I int64
	f = 0
	l = m.G0
	b = l - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	c = Fn15643(m, l0, 9127648, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = b + 32
	g = 0
	if l2 == g {
		h = g
		goto c
	}
	o = Fn27955(m, l2)
	a = m.M
	h = o
c:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 8624315
	e = b + 8
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(e))) = k
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	H = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = I
	if c == 0 {
		goto b
	}
	q = Fn15632(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q <= 0 {
		goto b
	}
	s = Fn15651(m, c, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s <= 0 {
		goto b
	}
	u = Fn15637(m, c, b+28)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u <= 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	x = Fn15618(m, w, l3, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 1 {
		goto d
	}
b:
	Fn15645(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn15598(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8985173, 122, 8407504)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 15, 786691, i, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = f
e:
	m.G0 = b + 80
	return j
a:
	return 0
d:
	Fn15645(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j = G
	goto e
}
func Fn15773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, e, q, f, r, s, t, b, u, v, c, d, w, g, h int32
	var x, i, y, j, z, k, l, n int32
	if l4 == 0 {
		goto b
	}
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = f
	if l2 != 0 {
		goto c
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 1 {
		goto e
	}
	l = 0
f:
	n = base.B2i32(l != 0)
g:
	return n
b:
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8982993, 92, 8650862)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 15, 786690, e, e)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return 0
	}
a:
	return 0
c:
	r = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if r == 0 {
		n = f
		goto g
	}
	goto d
e:
	b = int32(uint32(l1) >> 3)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if uint32(u) <= uint32(b) {
		goto h
	}
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	i = x + b
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	j = 1
	z = int32(int64(y) | int64(j<<(uint(l1&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(z)
	k = j
j:
	l = k
	goto f
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	c = b + 1
	d = Fn15840(m, v, c, 8984816, 2042)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		k = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	h = c - g
	if h != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = c
	goto i
k:
	base.MemoryFill(m, d+g, int32(0), h)
	goto l
}
func Fn16027(m *base.Module, l0 int32) {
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
	Fn16242(m, i, h)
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
func Fn16115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	t = Fn16085(m, J, K)
	a = m.M
	if t != 0 {
		k = t
		goto c
	}
	u = 8
	v = Fn14088(m, l1+u, j+u)
	a = m.M
	if v != 0 {
		k = v
		goto c
	}
	w = 24
	x = Fn14088(m, l1+w, j+w)
	a = m.M
	if x != 0 {
		k = x
		goto c
	}
	y = 40
	L = Fn14027(m, l1+y, j+y)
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
	R = Fn14038(m, C)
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
func Fn16289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = Fn16285(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	if d == 25508392 {
		goto c
	}
	if l2 < 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h != 0 {
		goto g
	}
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8987293, 370, 8419576)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 36, 101, i, i)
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
	e = Fn15762(m, l0, 5)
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
	k = Fn16290(m, l0, e)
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
	C = Fn16277(m, k, l1, l2, l3, l, l)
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
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8987293, 365, 8419576)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 36, 105, g, g)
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
	z = Fn15991(m, j, 1, l1, l2, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = z
	goto b
}
func Fn16293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = Fn16285(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	if d == 25508392 {
		goto c
	}
	if l2 < 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h != 0 {
		goto g
	}
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8987293, 413, 8419595)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 36, 101, i, i)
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
	e = Fn15762(m, l0, 5)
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
	k = Fn16294(m, l0, e)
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
	C = Fn16277(m, k, l1, l2, l3, l, l)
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
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8987293, 408, 8419595)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 36, 105, g, g)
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
	z = Fn15991(m, j, 0, l1, l2, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = z
	goto b
}
func Fn16307(m *base.Module, l0 int32) int32 {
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
	w = Fn16308(m, l0, f)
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
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8981192, 249, 8934540)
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
	Fn14961(m, 36, 125, 8427362, b)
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
func Fn16309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, c, j, d, k, l, e, n, o, p, q, f, r int32
	var s, t, u, v, w, x int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g-b) < uint32(l2) {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto d
	}
	if l2 != 0 {
		goto e
	}
f:
	return 1
c:
	Fn14959(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8981192, 301, 8936144)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 36, 106, c, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 0
	}
a:
	return 0
d:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8981192, 306, 8936144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 36, 786691, e, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(o) <= uint32(b) {
		goto b
	}
	if b+d != l1 {
		goto b
	}
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8981192, 320, 8936144)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 36, 786691, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
b:
	s = Fn16308(m, l0, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto g
	}
	if l2 != 0 {
		goto h
	}
i:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w + l2
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x
	goto f
g:
	return 0
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u+v, l1, l2)
	goto i
}
func Fn16332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, k, d, e, l, n, o, p, f, g, q, r, h, s, t int32
	var u, i, v, w, x, c int32
	j = m.G0
	b = j - 16
	m.G0 = b
	if l1 != 3 {
		c = -2
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(k)+68))
	if d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 672
	c = 1
b:
	m.G0 = b + 16
	return c
c:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	l = Fn16362(m, d, b+8, b+4, b, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto d
	}
e:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8982197, 431, 8702743)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 4, 786691, i, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = e
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = x
	c = 2
	goto b
a:
	return 0
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o < 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p == 1 {
		goto f
	}
	f = 139
	g = 604
h:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8982197, g, 8699498)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 4, f, h, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
g:
	f = 150
	g = 596
	goto h
}
func Fn16583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, o, z, A, p, g, h, i, c, q, B, r, C, d, j int32
	var s, k, l, e, t, D, u, E, f, v, n, F, G, H, I, w int32
	var x, J, K int32
	_, _, _, _ = z, F, H, J
	y = m.G0
	b = y - 32
	m.G0 = b
	o = 9355702
	*(*int32)(unsafe.Add(a, uint32(b+16))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3 + 2
	z = Fn14268(m, l0, 8558148, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	p = 8913080
	g = 23553376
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
	H = Fn14245(m, l0, v)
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
	x = 9355080
j:
	J = Fn14245(m, l0, x)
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
		x = 9335874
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
	F = Fn14245(m, l0, 9298037)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn16702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, g, h, d, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, c, e, w, x, y int32
	_, _, _, _, _, _, _ = g, i, k, n, p, t, x
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	g = Fn14268(m, l2, 9295458, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != 0 {
		goto d
	}
	k = Fn14268(m, l2, 8787153, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = Fn14245(m, l2, 9355080)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	p = Fn14268(m, l2, 9296848, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = Fn14043(m, l2, s)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	x = Fn14268(m, l2, 8557883, b)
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
	i = Fn14099(m, l2, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16758(m *base.Module, l0 int32) int32 {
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
	d = Fn15034(m, s, 9201853, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d == 0 {
		e = c
		goto b
	}
	f = Fn14086(m, 4)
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
	B = Fn15032(m, z, A, b+16, b+12, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = Fn14081(m, f, b+16, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto c
	}
	Fn15012(m, d)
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
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8985893, 66, 8739798)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 34, 114, g, g)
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
	Fn15012(m, d)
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
	Fn15012(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14084(m, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = c
	goto b
}
func Fn16799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var g, o, p, a, A, B, q, d, c, e, r, s, t, u, v, h int32
	var i, j, k, w, x, y, l, z, n, f int32
	g = 0
	if l1 != l3 {
		f = g
		goto a
	}
	if l1 == 0 {
		goto b
	}
	o = l0 + l1
	p = l1 + l2
	a = -1
e:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(a+o))))
	if A == 64 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(a+p))))
	if B == 64 {
		goto c
	}
	q = a - 1
	if l1+q != -1 {
		a = q
		goto e
	}
b:
	h = l1
f:
	i = 0
	if h == i {
		n = i
		goto d
	}
	j = l0
	k = l2
	w = h
g:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if x == y {
		goto h
	}
	n = x - y
d:
	f = base.B2i32(n == 0)
a:
	return f
i:
	if a != 0 {
		goto j
	}
k:
	v = l1 + a
	if v != 0 {
		h = v
		goto f
	}
	goto b
c:
	goto i
j:
	d = a
l:
	c = int32(*(*uint8)(unsafe.Add(b, uint32(d+o))))
	if c == 0 {
		f = g
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d+p))))
	if e != c {
		goto m
	}
n:
	u = d + 1
	if u != 0 {
		d = u
		goto l
	}
	goto k
m:
	if uint32((e-65)&255) < 26 {
		goto o
	}
	r = e
p:
	s = 255
	if uint32((c-65)&s) < 26 {
		goto q
	}
	t = c
r:
	if r&s != t {
		f = g
		goto a
	}
	goto n
o:
	r = e | 32
	goto p
q:
	t = c | 32
	goto r
h:
	l = 1
	z = w - l
	if z != 0 {
		j = j + l
		k = k + l
		w = z
		goto g
	}
	n = i
	goto d
}
func Fn16819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, u, d, v, w, l, x, b, i, y, z, e, n, o, c, f int32
	var A, B, C, g, p, j, D, q, E, F, G, r, s, t, H, I int32
	var J, K, L, N, O, k int32
	h = 0
	u = m.G0
	d = u - 16
	m.G0 = d
	if l0 == h {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto b
	}
	i = Fn16067(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i != 0 {
		goto f
	}
g:
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8974970, 198, 9120542)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn16069(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	Fn14961(m, 11, 140, 8560351, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = 0
d:
	m.G0 = d + 16
	return k
e:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8974970, 194, 9120542)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 11, 786690, l, l)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		k = h
		goto d
	}
a:
	return 0
b:
	N = Fn16818(m, l0, l1, l2, l3, l4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = N
	goto d
f:
	if b == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	e = z
i:
	if e <= 0 {
		goto b
	}
	n = 0
	if n < e {
		goto j
	}
	o = n
k:
	c = h
l:
	f = 0
	if b == f {
		g = f
		goto c
	}
	if c < 0 {
		g = f
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A <= c {
		g = f
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B+c<<2)))
	g = C
c:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	j = *(*int32)(unsafe.Add(a, uint32(p)+12))
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q = j - D
	if q != 0 {
		goto m
	}
	if j == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+16))
	F = *(*int32)(unsafe.Add(a, uint32(i)+16))
	G = Fn27942(m, E, F, j)
	a = m.M
	r = G
o:
	s = r
p:
	if s != 0 {
		goto q
	}
	if c == -1 {
		goto b
	}
	goto g
h:
	e = -1
	goto i
j:
	o = e
	goto k
m:
	r = q
	goto o
n:
	s = 0
	goto p
q:
	t = c + 1
	if t != o {
		c = t
		goto l
	}
	goto b
	goto b
}
func Fn16830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, t, k, b, d, u, v, w, e, x, y, l, z, n, o, A int32
	var p, q, f, B, C, r, s, D, h, i, E, F, j, G, g int32
	c = 0
	if l0 == c {
		goto h
	}
	if l1 == 0 {
		g = c
		goto b
	}
	if l2&4 == 0 {
		goto c
	}
	if l0 == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = t
j:
	if k <= 0 {
		goto c
	}
	b = c
k:
	d = 0
	if l0 == d {
		e = d
		goto d
	}
	if b < 0 {
		e = d
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u <= b {
		e = d
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v+b<<2)))
	e = w
d:
	x = Fn16828(m, e, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto l
	}
	return 1
b:
	return g
e:
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8978652, i, 8449351)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 11, h, j, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = j
	goto b
h:
	h = 786690
	i = 193
	goto e
c:
	if l2&8 == 0 {
		goto f
	}
	o = Fn16905(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if o == 0 {
		goto f
	}
	return base.B2i32(0 < o)
i:
	k = -1
	goto j
a:
	return 0
l:
	l = b + 1
	if l0 == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = z
n:
	if l < n {
		b = l
		goto k
	}
	goto c
m:
	n = -1
	goto n
f:
	p = l2 & 1
	if p != 0 {
		goto o
	}
g:
	f = 1
	B = Fn16452(m, l0, l1, int32(uint32(l2)>>(uint(f)%32))&f-f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		g = f
		goto b
	}
	r = 524303
	s = 226
	if p == 0 {
		h = r
		i = s
		goto e
	}
	Fn17028(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = r
	i = s
	goto e
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+112)) = q + 1
	if base.B2i32(0 < q) == 0 {
		g = c
		goto b
	}
	goto g
	goto g
}
func Fn17263(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn15058(m)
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
	w = Fn15077(m, l, v)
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
	Fn15487(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+40))
	n = Fn15488(m, A)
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
func Fn17307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, n, b, d, e, f, o, p, g, q, h, i, r, j, s, t int32
	var c, k, u int32
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto d
	}
	b = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+624))
	if d == b {
		c = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+628))
	if e == 0 {
		c = b
		goto a
	}
	if uint32(l5) < 16 {
		c = b
		goto a
	}
	if l4 == 0 {
		c = b
		goto a
	}
	if l1 == 0 {
		c = b
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if f&4 == 0 {
		c = b
		goto a
	}
	if 16777217 <= uint32(l5) {
		goto e
	}
	h = l0 + 32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	if i != 0 {
		goto f
	}
	j = 1
	s = Fn17301(m, l0+624, h, l4, l1, l5, int32(uint32(f)>>(uint(j)%32))&j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		c = b
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l5
	c = 1
a:
	k = c
g:
	u = m.G0
	m.G0 = u + 32
	return k
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	Fn14960(m, 8976633, 201, 8607006)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	g = 0
	Fn14961(m, 57, 148, g, g)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		k = 0
		goto g
	}
b:
	return 0
f:
	m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l4, l1, l5, d, e, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn17517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
				Fn17506(m, d, c, b, l0+128, l0+256, l0+384, l0+32, int32(uint32(p)>>(uint(h)%32))&h)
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
			Fn17506(m, n, l, f, l0+128, l0+256, l0+384, l0+32, int32(uint32(q)>>(uint(o)%32))&o)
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
func Fn17896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var n, c, e, o, b, p, q, r, g, s, h, t, u, v, w, x int32
	var y, i, f, z, j, A, B, k, l, d int32
	n = m.G0
	c = n - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(e)+144))
	b = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if l3 == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+148))
	g = *(*int32)(unsafe.Add(a, uint32(r)+28))
	s = *(*int32)(unsafe.Add(a, uint32(e)+152))
	h = *(*int32)(unsafe.Add(a, uint32(s)+20))
	t = Fn15867(m, l6, b, c+12)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	m.T0[g].(func(*base.Module, int32, int32))(m, l5, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l4, l5, l1, b, w, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	i = 1
	if l3 == i {
		d = i
		goto c
	}
	f = l2 + 1
e:
	m.T0[g].(func(*base.Module, int32, int32))(m, l5, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l4, l5, j, b, j, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	k = 1
	l = f + k
	if uint32(l) < uint32(l2+l3) {
		f = l
		goto e
	}
	d = k
c:
	m.G0 = c + 16
	return d
d:
	p = Fn15884(m, l6, l1, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		d = p
		goto c
	}
a:
	return 0
b:
	d = 0
	goto c
}
func Fn18020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, n, b, o, e, p, q, r, s, h, t, f, u, i, j, k int32
	var c, v, w, l, x, y, z, A, g int32
	d = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	e = Fn17007(m, b+12, l1, d, d, 1)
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
	f = Fn15604(m, e)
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
	Fn15598(m, e)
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
	Fn15692(m, c+l, b+12, b+l, b+4)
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
	Fn15255(m, c)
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
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8986999, 836, 8459238)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 6, 129, h, h)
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
func Fn18524(m *base.Module, l0 int32) {
	a := m.M
	var f, g, h, i, j, k, l, n, b, o, p, c, q, r, d, s int32
	var t, e, u, v int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	Fn15012(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Fn15498(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	Fn15841(m, l, 8988498, 1134)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e != 0 {
		goto i
	}
b:
	base.MemoryFill(m, l0, int32(0), int32(104))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 19
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 34359738371
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 64
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = f
	return
a:
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15843(m, b, o, 8988498, 1137)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto d
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15843(m, c, q, 8988498, 1140)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto f
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15843(m, d, s, 8988498, 1143)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto h
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn15843(m, e, u, 8988498, 1146)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18810(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, q, b, r, h, i, s, t, u, v, d, j, w, x, k, y int32
	var z, c, l, A, B, f, n, o, C, D, e, E, p int32
	g = 0
	if l1&135 == g {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	b = Fn14312(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
	p = g
g:
	return p
e:
	return 1
a:
	return 0
f:
	if l1&4 == 0 {
		d = 1
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i&8192 != 0 {
		goto h
	}
	u = Fn14665(m, h, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = base.B2i32(u != 0)
d:
	if l1&2 == 0 {
		c = d
		goto b
	}
	if l2 == 1 {
		goto i
	}
	k = 0
	if d == k {
		c = k
		goto b
	}
	y = Fn14767(m, l0, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = base.B2i32(y != 0)
b:
	if l1&1 != 0 {
		goto j
	}
	f = c
k:
	n = 3
	if l1&n != n {
		e = f
		goto c
	}
	o = 0
	if f == o {
		e = o
		goto c
	}
	C = Fn14769(m, l0, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = base.B2i32(C != 0)
c:
	Fn14316(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = e
	goto g
h:
	s = Fn14664(m, h, int32(uint32(i)>>14)&1, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = base.B2i32(0 < s)
	goto d
i:
	j = 0
	if d == j {
		c = j
		goto b
	}
	w = Fn14766(m, l0, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = base.B2i32(w != 0)
	goto b
j:
	l = 0
	if c == l {
		e = l
		goto c
	}
	A = Fn14768(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = base.B2i32(A != 0)
	goto k
}
func Fn19102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, j, b, k, d, l, n, o, h, p, q, r, i, s, t, u int32
	var e, v, w, x, f, y, z, A, c int32
	g = 0
	j = m.G0
	b = j - 544
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d = Fn15110(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if uint32(l2-513) <= 4294966786 {
		goto d
	}
	if d <= 0 {
		goto e
	}
	t = Fn17605(m, b+16, b+12, l1, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = Fn17606(m, e, 672, l0+20, b+16, v, e, e, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto c
	}
	f = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = Fn17606(m, l0+32, 672, f, b+16, y, f, f, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		c = 1
		goto b
	}
c:
	c = 0
b:
	m.G0 = b + 544
	return c
a:
	return 0
d:
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8974021, 266, 8405516)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 57, 105, h, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = g
	goto b
e:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8974021, 289, 8405516)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 166, i, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = g
	goto b
}
func Fn19978(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, c, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y int32
	_, _ = t, v
	b = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	c = d - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if c != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.T0[f].(func(*base.Module, int32))(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if l0 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(h) <= uint32(b) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(i) <= uint32(b) {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(k) {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
	return
b:
	return
a:
	return
c:
	p = *(*int32)(unsafe.Add(a, _consts[145]))
	if p != 0 {
		goto f
	}
g:
	x = *(*int32)(unsafe.Add(a, _consts[146]))
	m.T0[x].(func(*base.Module, int32))(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if n == 0 {
		goto c
	}
	Fn19856(m, l0, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	return
f:
	q = *(*int32)(unsafe.Add(a, _consts[147]))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 25702016
	u = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = u - r
	v = 25702052
	w = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = w - 1
	goto g
}
func Fn19979(m *base.Module, l0 int32, l1 int32) {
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
	o = *(*int32)(unsafe.Add(a, _consts[145]))
	if o != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, _consts[146]))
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
	Fn19856(m, l0, l1)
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
	p = *(*int32)(unsafe.Add(a, _consts[147]))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 25702016
	t = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = t - q
	u = 25702052
	v = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = v - 1
	goto j
}
func Fn20155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var b, i, f, o, p, j, q, k, r, s, d int32
	var c, l, t, g, n, h, u, e int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if i&4 != 0 {
		goto c
	}
	c = l3 + base.I64_extend_i32_s(l2)
	l = *(*int64)(unsafe.Add(a, uint32(b)))
	if l < c {
		goto d
	}
e:
	if l2 != 0 {
		goto f
	}
g:
	d = 0
a:
	return d
c:
	return 778
d:
	t = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if t < c {
		goto h
	}
	e = l
i:
	if l3 <= e {
		goto b
	}
	k = base.I32_wrap_i64(l3 - e)
	if k == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryFill(m, r+base.I32_wrap_i64(e), int32(0), k)
b:
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	goto e
h:
	f = 13
	if i&2 == 0 {
		d = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if 0 < o {
		d = f
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if g < c {
		d = f
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	n = c << 1
	if n < g {
		goto j
	}
	h = g
k:
	j = Fn19865(m, p, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto l
	}
	if j == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	u = *(*int64)(unsafe.Add(a, uint32(b)))
	e = u
	goto i
j:
	h = n
	goto k
l:
	return 0
m:
	return 3082
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, s+base.I32_wrap_i64(l3), l1, l2)
	goto g
}
func Fn20213(m *base.Module, l0 int32) {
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
	Fn19910(m, c)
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
	Fn19910(m, b)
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
func Fn20253(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, h, b, i, j, k, l, n, o, p, q, e, d, r int32
	var s, t int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if f&144 == 0 {
		goto d
	}
e:
	Fn19982(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
f:
	b = Fn19876(m, c, 32)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(j) <= uint32(b) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(k) <= uint32(b) {
		e = 128
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(b) < uint32(l) {
		goto b
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c)+310)))
	e = n
c:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	r = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 14075
	s = 4112
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 32
	t = int32(uint32(e+1048544) >> 4)
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(t)
	return d
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == 0 {
		goto f
	}
	goto e
a:
	return 0
g:
	return 7
b:
	o = *(*int32)(unsafe.Add(a, _consts[147]))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = p
	goto c
}
func Fn20311(m *base.Module, l0 int32) {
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
	Fn19934(m, l0)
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
	n = *(*int32)(unsafe.Add(a, _consts[145]))
	if n != 0 {
		goto g
	}
h:
	v = *(*int32)(unsafe.Add(a, _consts[146]))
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
	Fn19856(m, b, l0)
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
	o = *(*int32)(unsafe.Add(a, _consts[147]))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 25702016
	s = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = s - p
	t = 25702052
	u = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = u - 1
	goto h
}
func Fn20337(m *base.Module, l0 int32, l1 int32) int32 {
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
	ak = Fn20338(m, l0, 1, g+12)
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
func Fn20367(m *base.Module, l0 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, _consts[145]))
	if n != 0 {
		goto g
	}
h:
	v = *(*int32)(unsafe.Add(a, _consts[146]))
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
	Fn19856(m, b, l0)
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
	o = *(*int32)(unsafe.Add(a, _consts[147]))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = 25702016
	s = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = s - p
	t = 25702052
	u = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = u - 1
	goto h
}
func Fn20386(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, l, E, n, h, o, i, p, F, j, b, c, q, G, H, e int32
	var r, s, I, J, K, L, N, O, t, u, v, P, Q, R, S, d int32
	var k, f, T, w, x, y, z, U, A, V, W, X, Y, B, Z, C int32
	var aa, ab, ac, ad, D int32
	_, _ = W, ab
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = Fn20373(m, l0, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if n != 0 {
		goto f
	}
	if l <= 0 {
		goto f
	}
	h = l - 1
h:
	o = 1
	i = h + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h+g+o))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[150]))))
	if F != 0 {
		h = i
		goto h
	}
	if p == 0 {
		goto i
	}
	j = i + g
	b = 0
b:
	c = j + b
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch q - 9 {
	case 0, 1, 2, 3, 4, 23:
		goto j
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto a
	case 38:
		goto k
	default:
	}
	switch q - 194 {
	case 0:
		goto l
	default:
	case 31:
		goto m
	case 32:
		goto n
	case 33:
		goto o
	case 45:
		goto p
	}
a:
	z = b + i
	U = int32(*(*uint8)(unsafe.Add(a, uint32(z+g))))
	if U != 0 {
		goto q
	}
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(Y)
	B = 0
	if B < z {
		D = B
		goto r
	}
f:
	if l1 == 0 {
		goto d
	}
	if n != 0 {
		goto s
	}
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = Fn19921(m, aa, 9068794, -1, C, -1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
d:
	Fn20375(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	D = 1
r:
	return D
c:
	return 0
i:
	return 0
t:
	d = b + 2
u:
	k = j + d
	f = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if f != 226 {
		goto v
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if T != 128 {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if w&254 == 168 {
		goto w
	}
e:
	d = d + 1
	goto u
l:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if S != 160 {
		goto a
	}
	b = b + 2
	goto b
m:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if Q != 154 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if R != 128 {
		goto a
	}
	b = b + 3
	goto b
n:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	switch O - 128 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		goto a
	}
o:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if L != 128 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if N != 128 {
		goto a
	}
	b = b + 3
	goto b
p:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if J != 187 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if K != 191 {
		goto a
	}
	b = b + 3
	goto b
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	switch G - 42 {
	case 0:
		goto z
	default:
		goto a
	case 5:
		goto t
	}
j:
	b = b + 1
	goto b
z:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if H == 0 {
		goto a
	}
	e = b + 4
A:
	r = j + e
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r-1))))
	if s != 47 {
		goto B
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r-2))))
	if I == 42 {
		b = e
		goto b
	}
C:
	e = e + 1
	goto A
B:
	if s == 0 {
		goto a
	}
	goto C
y:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if P != 159 {
		goto a
	}
	b = b + 3
	goto b
x:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if 0 <= base.I32_extend8_s(t) {
		goto a
	}
	u = t & 255
	if 139 <= uint32(u) {
		goto D
	}
E:
	b = b + 3
	goto b
D:
	v = u - 168
	if 7 < uint32(v) {
		goto a
	}
	if int32(1)<<(uint(v)%32)&131 == 0 {
		goto a
	}
	goto E
g:
	b = x + base.B2i32(y != 0)
	goto b
w:
	x = d + 2
	y = w
	goto g
v:
	if 13 < uint32(f) {
		goto e
	}
	if int32(1)<<(uint(f)%32)&9217 == 0 {
		goto e
	}
	x = d
	y = f
	goto g
q:
	if l1 == 0 {
		goto d
	}
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = A
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = Fn19921(m, V, 9068794, -1, A, -1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	goto d
s:
	Fn19997(m, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn20556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, f, b, g, l, h, n, c, o, p, q, r, i, s, t, d int32
	var u, v, j, w, x, y, z, A, B, e, C int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if k != 0 {
		goto a
	}
	f = 1
	if uint32(f) < uint32(l1-f) {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if l != 0 {
		goto b
	}
	h = l3 * 20
	n = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c = h + n
	o = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn20064(m, g, o, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	r = 189
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(r)
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = t + h
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d+20))))
	if u != 190 {
		goto b
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(d+21))))
	j = d + 36
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn20064(m, i, v, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	y = 189
	*(*uint16)(unsafe.Add(a, uint32(d+20))) = uint16(y)
b:
	if l1 != 2 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if A == 0 {
		goto d
	}
	e = 25702520
e:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	C = 77
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(C)
a:
	return
c:
	return
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	e = B + l3*20
	goto e
}
func Fn20559(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w int32
	_, _ = p, r
	b = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if l0 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(d) <= uint32(b) {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(e) <= uint32(b) {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(g) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 0
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+13)))
	w = v & 65531
	*(*uint16)(unsafe.Add(a, uint32(l1)+13)) = uint16(w)
	return c
c:
	k = *(*int32)(unsafe.Add(a, _consts[145]))
	if k != 0 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, _consts[146]))
	m.T0[t].(func(*base.Module, int32))(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if i == 0 {
		goto c
	}
	Fn19856(m, l0, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto a
b:
	return 0
f:
	l = *(*int32)(unsafe.Add(a, _consts[147]))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = 25702016
	q = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = q - n
	r = 25702052
	s = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = s - 1
	goto g
}
func Fn21176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn19881(m, 9260547, b)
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
	g = Fn19904(m, l, c, -1, 128, f, b+12, f)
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
	t = *(*int32)(unsafe.Add(a, _consts[145]))
	if t != 0 {
		goto e
	}
f:
	B = *(*int32)(unsafe.Add(a, _consts[146]))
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
	o = Fn19905(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 100 {
		goto h
	}
i:
	r = Fn19911(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = r
	goto d
h:
	E = Fn19906(m, d, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = E
	goto i
e:
	u = *(*int32)(unsafe.Add(a, _consts[147]))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 25702016
	y = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = y - v
	z = 25702052
	A = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = A - 1
	goto f
}
func Fn21325(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, g, i, e, j, f, v, k, w, l, n, h, b, o, p, q int32
	var x, r, y, z, A, B, d, s, c, t int32
	var C int64
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	g = 0
	i = 1
e:
	e = 0
	j = l1 + 192 + g<<2
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	if f == e {
		c = e
		goto a
	}
	if u != 0 {
		h = f
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if v&1 == 0 {
		h = f
		goto c
	}
	k = l1 + g<<4 + 224
	C = *(*int64)(unsafe.Add(a, uint32(k)))
	if C <= 0 {
		goto f
	}
	l = 1
g:
	if l == 0 {
		c = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	if n == 0 {
		c = e
		goto a
	}
	h = n
c:
	b = h
h:
	o = 0
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if p&2 != 0 {
		d = o
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if p&1 != 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if x&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r == 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if y&1 == 0 {
		d = o
		goto d
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(q)+24))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, b, l0, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto i
	}
	d = A
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = d
		goto a
	}
	if d == 0 {
		b = s
		goto h
	}
	c = d
a:
	t = 0
	if i&base.B2i32(c == t) != 0 {
		g = 1
		i = t
		goto e
	}
	return c
f:
	w = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = base.B2i32(0 < w)
	goto g
i:
	return 0
}
func Fn21337(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn12002(m, G, l)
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
	I = *(*int32)(unsafe.Add(a, _consts[17]))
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
	J = *(*int32)(unsafe.Add(a, _consts[17]))
	K = Fn22116(m, J, b+16, 256)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	Fn21447(m, l0, 8570072, b)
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
func Fn21439(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, g, h, f, i, j, k, l, d, n, o, p, e, q, r int32
	var s, t, u, v, w, x, y, z, A, B int32
	if l0 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if g != 5 {
		goto d
	}
e:
	Fn21687(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn21905(m, b+4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn21905(m, b+20)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn21548(m, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[151]))
	m.T0[A].(func(*base.Module, int32))(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
c:
	return
d:
	if l1 == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if h&8 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if f != 0 {
		goto f
	}
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k <= 0 {
		goto b
	}
	Fn21452(m, l1, l0, 9267100, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 5
	d = b + 4
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	e = b + 20
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+2244)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	u = *(*int32)(unsafe.Add(a, _consts[151]))
	m.T0[u].(func(*base.Module, int32))(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+268)) = 0
	goto e
f:
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if i <= 0 {
		goto b
	}
	goto g
a:
	return
h:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(p)
	goto i
j:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(s)
	goto k
}
func Fn21756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = 9355702
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	e = Fn21717(m, l0, l1, 8569164, b+16)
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
	q = *(*int32)(unsafe.Add(a, _consts[152]))
	if q <= 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9058995
	r = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	Fn21459(m, l0, 9005384, b)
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
	p = *(*int32)(unsafe.Add(a, _consts[152]))
	if 0 < p {
		goto h
	}
	goto a
	goto a
}
func Fn21805(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = *(*int32)(unsafe.Add(a, _consts[154]))
	if q <= 0 {
		goto b
	}
f:
	Fn21457(m, l0, 8739163, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
b:
	h = Fn21807(m, l1, l0, f)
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
	p = *(*int32)(unsafe.Add(a, _consts[154]))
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
	Fn21905(m, c+4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[151]))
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
func Fn21901(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, j, r, k, s, t, u, d, l, e, v, w, g, x int32
	var y, n, z, A, B, C, D, E, o, h, i int32
	var F, G, p, H, I, J, q int64
	f = 0
	b = l0 + 1112
	c = l0 + 1056
	Fn22133(m, c)
	a = m.M
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if j&1 != l1 {
		goto f
	}
c:
	if l1 != 0 {
		i = f
		goto d
	}
	s = Fn21838(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		i = f
		goto d
	}
	u = m.G0
	d = u - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if l == 0 {
		h = f
		goto e
	}
	e = l
g:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+28))
	g = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if y&8 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if n != 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, _consts[155]))
	if B <= 0 {
		goto a
	}
i:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	Fn21456(m, l0, 8959102, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
a:
	if g != 0 {
		h = g
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o != 0 {
		e = o
		goto g
	}
	h = 0
e:
	m.G0 = d + 16
	i = h
d:
	if l1 == 0 {
		goto j
	}
k:
	return i
f:
	F = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	r = j&254 | l1
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(r)
	if l1 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1000000
	p = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	H = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	k = l0 + 1168
	I = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(k))) = I
	J = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = J
	goto c
b:
	return 0
h:
	z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if z <= 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[155]))
	if 0 < A {
		goto i
	}
	goto a
j:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+1544)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+1520)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+1552)) = q
	goto k
}
func Fn21902(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, c, i, v, j, w, x, y, f, z, A, B, C, k, g int32
	var l, n, d, D, o, E, F, p, q, e, G, r, H, I, s int32
	var J, K, t, L, N, O, u int64
	h = 0
	b = l0 + 1216
	c = l0 + 1056
	Fn22133(m, c)
	a = m.M
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if i&1 != l1 {
		goto e
	}
c:
	if l1 != 0 {
		g = h
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+204)))
	if w&1 == 0 {
		g = h
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+204)))
	y = x & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+204)) = uint8(y)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if f == 0 {
		k = 23
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = B
f:
	g = k
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+192))
	if n != 0 {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(l)+196))
	if q != 0 {
		goto i
	}
b:
	if l1 == 0 {
		goto j
	}
k:
	return g
e:
	J = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	v = i&254 | l1
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(v)
	if l1 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1000000
	t = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	L = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	j = l0 + 1272
	N = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(j))) = N
	O = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = O
	goto c
a:
	return 0
g:
	d = n
l:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(D)+40))
	if o != 14560 {
		goto m
	}
n:
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p != 0 {
		d = p
		goto l
	}
	goto h
m:
	E = m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, l0, 6, l1, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto b
	}
	goto n
i:
	e = q
o:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(G)+40))
	if r != 14560 {
		goto p
	}
q:
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if s != 0 {
		e = s
		goto o
	}
	goto b
p:
	H = m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, l0, 6, l1, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto b
	}
	goto q
j:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+1544)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+1520)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+1552)) = u
	goto k
}
func Fn21960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, x, c, j, y, o, p, z, A, d, k, q, r, s, l, f int32
	var B, t, e, C, D, E, g, F, G, u, v, w, h, H, i int32
	var n, I int64
	b = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l5))) = b
	j = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if j == b {
		d = b
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if y != 0 {
		d = b
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if uint32(o) < uint32(p) {
		d = b
		goto a
	}
	if uint32(p) < uint32(o) {
		d = 1
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	A = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = base.B2i32(uint32(A) <= uint32(z))
a:
	if d != 0 {
		i = 81
		goto b
	}
	n = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	k = -1
	if 0 <= n {
		goto e
	}
	s = 0
f:
	l = s
g:
	if uint32(l) < uint32(l3) {
		goto h
	}
	f = l3
i:
	if f == 0 {
		h = b
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = B
	e = b
j:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(t+(l0+20)))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2+e))))
	E = C ^ D
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(E)
	g = Fn21277(m, l4, c+11, 1, c+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	if g != 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = 1
	v = (G + u) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	w = e + u
	if f != w {
		t = v
		e = w
		goto j
	}
	h = f
c:
	*(*int32)(unsafe.Add(a, uint32(l5))) = h
	I = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I - base.I64_extend_i32_u(h)
	Fn21967(m, l0, l1, 8918460)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	i = 0
b:
	m.G0 = c + 16
	return i
e:
	if 4294967295 < uint64(n) {
		goto l
	}
	q = base.I32_wrap_i64(n)
	if uint32(q) < uint32(k) {
		goto m
	}
	r = k
n:
	s = r
	goto f
l:
	l = k
	goto g
m:
	r = q
	goto n
h:
	f = l
	goto i
d:
	return 0
k:
	if e == 0 {
		i = g
		goto b
	}
	if g == 81 {
		h = e
		goto c
	}
	i = g
	goto b
}
func Fn21967(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, c, k, l, n, d, e, o, f, g, p int32
	var q, h int64
	i = m.G0
	b = i - 32
	m.G0 = b
	if l1 == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if j&8 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if c != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[156]))
	if n <= 0 {
		goto a
	}
c:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	e = d & 15
	if uint32(e) <= 10 {
		goto d
	}
	f = 9137611
e:
	q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = h
	*(*int64)(unsafe.Add(a, uint32(b+16))) = h - q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	if 0 <= base.I32_extend8_s(d) {
		goto f
	}
	g = 9355702
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	Fn21461(m, l1, 9005813, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto h
	}
a:
	m.G0 = b + 32
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k <= 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[156]))
	if 0 < l {
		goto c
	}
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[157])))
	f = o
	goto e
f:
	g = 9073170
	goto g
h:
	return
}
func Fn21979(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, p, c, q, b, d, r, g, s, t, u, h, v, w, i, x int32
	var j, y, z, e, A, k, B, C, l, n, o int32
	f = 0
	p = m.G0
	c = p - 16
	m.G0 = c
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if q&1 == f {
		goto e
	}
	o = f
f:
	m.G0 = c + 16
	return o
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	if d&1 != 0 {
		goto a
	}
	if l1 == 0 {
		e = d
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if r&8 == 0 {
		e = d
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if g != 0 {
		goto g
	}
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u <= 0 {
		e = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(h)+20)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if uint32(i) <= 7 {
		goto i
	}
	j = 9137611
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	Fn21452(m, l1, l0, 8559976, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	e = z
b:
	A = e | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(A)
	k = Fn21978(m, l0, l1, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if k == 0 {
		goto k
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if l == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n == -1 {
		goto a
	}
	Fn21907(m, l+48, n)
	a = m.M
a:
	o = 0
	goto f
g:
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if s <= 0 {
		e = d
		goto b
	}
	goto h
i:
	x = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[158])))
	j = x
	goto j
c:
	return 0
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if C == 0 {
		goto a
	}
	goto d
	goto d
}
func Fn22031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn21306(m, n, c, l1, l2, b+12)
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
	Fn21452(m, c, d, 8428512, b)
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
func Fn22126(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[159]))))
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
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[159]))))
	if n != 0 {
		k = n
		c = c + 1
		e = p
		goto e
	}
	goto b
	goto b
}
func Fn22196(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = Fn22194(m, l0, l1, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn22175(m, l0, 8507247)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
d:
	Fn22180(m, l0, d)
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
	y = Fn22194(m, l0, i, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 1
h:
	Fn22187(m, l0, c, l1)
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
	x = Fn13275(m, w, c, l1)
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
	c = Fn22185(m, l0, l1)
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
func Fn22465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, r, c, d, e, f, g, s, t, u, v, w, x, y, h, i int32
	var j, k, o, z, l, A, B, C, D, E, F, b, p, q int32
	if l4 <= 0 {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if n == 0 {
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(l0)+456))
			c = *(*int32)(unsafe.Add(a, uint32(r)+36))
			d = l2
			e = l3
			f = l4
			for {
				g = d << 2
				s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				t = *(*int32)(unsafe.Add(a, uint32(g+s)))
				u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				v = *(*int32)(unsafe.Add(a, uint32(u+g)))
				w = *(*int32)(unsafe.Add(a, uint32(l1)))
				x = *(*int32)(unsafe.Add(a, uint32(w+g)))
				y = *(*int32)(unsafe.Add(a, uint32(e)))
				h = v
				i = t
				j = x
				k = y
				o = n
				for {
					z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
					l = 2
					A = *(*int32)(unsafe.Add(a, uint32(c+z<<(uint(l)%32))+2048))
					B = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
					C = *(*int32)(unsafe.Add(a, uint32(c+B<<(uint(l)%32))+1024))
					D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
					E = *(*int32)(unsafe.Add(a, uint32(c+D<<(uint(l)%32))))
					F = int32(uint32(A+(C+E)) >> 16)
					*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(F)
					b = 1
					p = o - b
					if p != 0 {
						h = h + b
						i = i + b
						j = j + b
						k = k + b
						o = p
						continue
					}
					break
					break
				}
				q = 1
				if 2 <= f {
					d = d + q
					e = e + 4
					f = f - q
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var y, z, e, f, A, B, k, g, l, n, o, p, q, h, r, s int32
	var b, c, d, i, C, D, t, u, v, E, F, w, j, x int32
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = (y + z) & 65535
	*(*int32)(unsafe.Add(a, uint32(l4))) = e
	f = l5 - 1
	if f == 0 {
	} else {
		if f&1 != 0 {
			A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
			B = *(*int32)(unsafe.Add(a, uint32(l3)+4))
			k = (A + int32(uint32(B+e)>>1)) & 65535
			*(*int32)(unsafe.Add(a, uint32(l4)+4)) = k
			g = 4
			l = k
			n = l5 - 2
			o = l2 + g
			p = l3 + g
			q = l4 + g
		} else {
			l = e
			n = f
			o = l2
			p = l3
			q = l4
		}
		if l5 == 2 {
		} else {
			h = 8
			r = l
			s = n
			b = o + h
			c = p + h
			d = q + h
			for {
				i = 4
				C = *(*int32)(unsafe.Add(a, uint32(b-i)))
				D = *(*int32)(unsafe.Add(a, uint32(c-i)))
				t = 1
				u = 65535
				v = (C + int32(uint32(D+r)>>(uint(t)%32))) & u
				*(*int32)(unsafe.Add(a, uint32(d-i))) = v
				E = *(*int32)(unsafe.Add(a, uint32(b)))
				F = *(*int32)(unsafe.Add(a, uint32(c)))
				w = (E + int32(uint32(F+v)>>(uint(t)%32))) & u
				*(*int32)(unsafe.Add(a, uint32(d))) = w
				j = 8
				x = s - 2
				if x != 0 {
					r = w
					s = x
					b = b + j
					c = c + j
					d = d + j
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23882744
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	g = f & 65528
	*(*uint16)(unsafe.Add(a, uint32(l0)+141)) = uint16(g)
	h = Fn25541(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn25528(m, l0+160, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn25541(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn25528(m, l0+196, l)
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
	Fn22795(m, l0, l2, c, l3)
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
func Fn22823(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, c, q, d, r, s, t, e, u, f, g, h, i, v, j int32
	var w, x, y, k, z, A, B, l, C, D, b, n, E int32
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto d
	}
	c = 0
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c < q {
		b = c
		goto a
	}
	if 24 <= uint32(l1) {
		goto e
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if d&1 == 0 {
		goto f
	}
	j = d
g:
	if j&2 == 0 {
		goto h
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+4))
	b = D
a:
	n = b
i:
	E = m.G0
	m.G0 = E + 32
	return n
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	n = 0
	goto i
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+124))
	m.T0[s].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	e = 0
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e < u {
		b = e
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if f&20 == 4 {
		goto j
	}
	g = -12
k:
	h = g&f | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(h)
	i = 0
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i < v {
		b = i
		goto a
	}
	j = h
	goto g
c:
	return 0
j:
	g = -10
	goto k
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+128))
	m.T0[x].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	k = 0
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k < z {
		b = k
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	B = A | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(B)
	l = 0
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l < C {
		b = l
		goto a
	}
	goto b
	goto b
}
func Fn22928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, S, T, U, V, v, W, X, w, h, i, x, y, c, f, j int32
	var k, d, z, A, l, B, n, o, p, C, q, r, D, E, F, G int32
	var s, H, e, t, I, J, K, L, N, Y, Z, aa, b, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, O, an, P, ao, ap, u, aq int32
	var ar, as, Q, R, at int32
	g = 0
	S = m.G0
	m.G0 = S - 32
	T = m.G0
	if T < g {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	if U <= 0 {
		goto e
	}
	Q = g
f:
	R = Q
g:
	at = m.G0
	m.G0 = at + 32
	return R
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	V = 23884624
	v = *(*int32)(unsafe.Add(a, _consts[160]))
	if v == -1 {
		goto h
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(l0)+104)))
	X = int32(*(*int8)(unsafe.Add(a, uint32(l0)+105)))
	w = v
	h = 23884628
	i = 0
i:
	x = V + i*384
	y = 0
	c = w
	f = 24
	j = h
	k = y
	d = y
j:
	z = base.B2i32(31 < c) << 2
	A = *(*int32)(unsafe.Add(a, uint32(z+(x+k<<5))))
	if A == -1 {
		goto k
	}
	l = 0
	B = A
	n = z + j
l:
	o = int32(*(*int8)(unsafe.Add(a, uint32(B+(l0+100)))))
	if o == 0 {
		e = f
		t = d
		goto b
	}
	if o < l {
		goto m
	}
	p = o
n:
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if C != -1 {
		l = p
		B = C
		n = n + 4
		goto l
	}
	q = p
o:
	if q <= d {
		e = f
		t = d
		goto b
	}
	if c < 32 {
		goto p
	}
	r = c & 31
	D = base.B2i32(r != 5) | base.B2i32(base.I32_extend8_s(W) < base.I32_extend8_s(X))
	if D != 0 {
		goto q
	}
	E = f
r:
	if D != 0 {
		goto s
	}
	F = 5
t:
	G = F
	s = E
u:
	if G == s {
		goto v
	}
	H = d
w:
	e = s
	t = H
b:
	I = k + 1
	J = *(*int32)(unsafe.Add(a, uint32(x+I<<5)))
	if J != -1 {
		c = J
		f = e
		j = j + 32
		k = I
		d = t
		goto j
	}
	K = i + 1
	L = *(*int32)(unsafe.Add(a, uint32(K*384)+uint32(_consts[160])))
	if L != -1 {
		goto x
	}
y:
	N = e
z:
	if N == 2 {
		goto A
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	b = m.T0[aa].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn22825(m, b, 2, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn22825(m, b, 22, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn22825(m, b, 5, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+36))
	m.T0[ah].(func(*base.Module, int32, int32, int32, int32))(m, b, 2, af, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aj {
		u = g
		goto c
	}
	ak = Fn22823(m, b, 22, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+122)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ak
	O = Fn22823(m, b, 2, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	P = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	if P < ao {
		u = P
		goto c
	}
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+102)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O
	u = O
c:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	m.T0[ar].(func(*base.Module, int32))(m, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Q = u
	goto f
h:
	N = 24
	goto z
k:
	q = 0
	goto o
m:
	p = l
	goto n
p:
	G = c
	s = c
	goto u
q:
	E = r
	goto r
s:
	F = r
	goto t
v:
	H = q
	goto w
x:
	if e == 24 {
		w = L
		h = h + 384
		i = K
		goto i
	}
	goto y
A:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = Y
	goto g
a:
	return 0
}
func Fn23137(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, o, d, e, p, i, f, b, j, q, r, g, k, s, l, t int32
	var n, h int32
	c = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if d < c {
		goto b
	}
	e = d >> 5
c:
	if 0 < e {
		goto d
	}
e:
	h = 1
a:
	return h
b:
	e = o
	goto c
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if d&2 != 0 {
		goto f
	}
	i = p
g:
	f = i
	b = l0 + 20
	j = e
h:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	switch q - 32 {
	case 0, 2, 7, 12, 13, 26, 60:
		goto i
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(b-8)))
	g = int32(*(*int16)(unsafe.Add(a, uint32(b-12))))
	if g < 0 {
		goto j
	}
	k = g >> 5
k:
	if k == 0 {
		h = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if g&2 != 0 {
		goto l
	}
	l = s
m:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if t != 46 {
		h = c
		goto a
	}
i:
	n = j - 1
	if n != 0 {
		f = f + 2
		b = b - -64
		j = n
		goto h
	}
	goto e
f:
	i = l1 + 6
	goto g
j:
	k = r
	goto k
l:
	l = b - 10
	goto m
}
func Fn23221(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, u, i, v, j, k, l, w, n, o, x, p, y, q, d, e int32
	var r, f, g, z, A, B, C, b, s, t, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if c != u {
		goto a
	}
	if c <= 0 {
		h = 1
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if j != 0 {
		goto c
	}
	k = l1 + 4
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if n != 0 {
		goto e
	}
	o = l0 + 4
f:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if j != 0 {
		goto g
	}
	p = l1 + 84
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if n != 0 {
		goto i
	}
	q = l0 + 84
j:
	d = q + l
	e = p + i
	r = c
	f = i<<1 + k
	g = l<<1 + o
k:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if z != A {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if B != C {
		goto a
	}
	b = 1
	s = 2
	t = r - b
	if t != 0 {
		d = d + b
		e = e + b
		r = t
		f = f + s
		g = g + s
		goto k
	}
	h = b
b:
	return h
a:
	h = 0
	goto b
c:
	k = v
	goto d
e:
	o = w
	goto f
g:
	p = x
	goto h
i:
	q = y
	goto j
}
func Fn23291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, k, l, c, n, o, p, g, q, b, d, h, r, s, t, u int32
	var v, w, x int32
	var i, e, f int64
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l <= 0 {
		goto f
	}
c:
	x = m.G0
	m.G0 = x + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if base.B2i32(l1 != 23)&base.B2i32(l1 != 2) == 0 {
		goto g
	}
	Fn22838(m, l0, l1, l2, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
g:
	c = Fn22823(m, l0, 2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn22823(m, l0, 1, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = 12
	e = base.I64_rem_s(base.I64_extend_i32_s(o)*i+17, int64(19))
	if e < 0 {
		goto h
	}
	f = i
i:
	if e < f {
		goto j
	}
	g = 13
k:
	q = base.I32_rem_s(l2, g)
	b = c + q
	if f <= e {
		d = b
		goto d
	}
	if l2 <= 0 {
		goto b
	}
	if 4 < c {
		goto b
	}
	if b < 5 {
		goto b
	}
	d = b + 1
d:
	h = 13
	r = base.I32_rem_s(d+h, h)
	Fn22825(m, l0, 2, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+204))
	m.T0[u].(func(*base.Module, int32, int32, int32))(m, l0, 5, l3)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto c
	}
a:
	return
h:
	f = -7
	goto i
j:
	g = 12
	goto k
b:
	d = b - base.B2i32(l2 < 0)&base.B2i32(b < 6)&base.B2i32(5 < c)
	goto d
}
func Fn23505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 23895680
	q = Fn23205(m, b+4)
	a = m.M
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+148)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b + 152
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b))) = 23911364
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 23908372
	f = b + 352
	r = 17
	*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(r)
	i = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f))) = 23903124
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 9355702
	Fn23194(m, l1, c, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < t {
		goto b
	}
	Fn23587(m, l0+80, b, l4)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < v {
		goto b
	}
	Fn23220(m, d, b+4)
	a = m.M
	j = 0
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if k < j {
		goto e
	}
	l = k >> 5
f:
	x = Fn26686(m, l2, d, j, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn26647(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l3 == 0 {
		goto b
	}
	n = Fn23241(m, d, l3, l4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn23232(m, b, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn23242(m, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	F = Fn23760(m, b)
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
func Fn23555(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var j, k, l, n, o, p, e, q int64
	var r, s, v, w, f, g, t, c, u, x, b, h, i, y, d, z int32
	j = 0
	r = 17
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	f = v + w
	g = s + f - 1
	if r <= g {
		t = r
	} else {
		t = g
	}
	if l1 != 0 {
		c = t
	} else {
		c = g
	}
	if 0 <= c {
		u = 2
		k = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
		b = c - f
		l = j
		h = c<<(uint(u)%32) - f<<(uint(u)%32)
		n = base.I64_extend_i32_u(c) + 1
		for {
			if x&1 != 0 {
				i = 0
				if b < i {
					d = i
				} else {
					if s <= b {
						d = i
					} else {
						y = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(k)))))
						d = y
					}
				}
			} else {
				if 15 < uint32(b) {
					d = 0
				} else {
					d = base.I32_wrap_i64(int64(uint64(k)>>(uint(base.I64_extend_i32_u(h))%64))) & 15
				}
			}
			o = base.I64_extend8_s(base.I64_extend_i32_u(d)) + l*10
			p = n - 1
			if 0 < p {
				b = b - 1
				l = o
				h = h - 4
				n = p
				continue
			}
			break
			break
		}
		e = o
	} else {
		e = j
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if z&1 != 0 {
		q = 0 - e
	} else {
		q = e
	}
	return q
}
func Fn23585(m *base.Module, l0 int32) {
	a := m.M
	var e, f, d, g, h, i, b, c, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I int32
	_, _, _, _, _, _, _, _ = n, p, r, t, v, y, E, G
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if d != 0 {
		goto d
	}
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if b != 0 {
		goto f
	}
g:
	y = Fn25523(m, l0+184)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn23861(m, l0+160)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn23861(m, l0+148)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn23744(m, l0+136)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn23854(m, l0+112)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn23435(m, l0+28)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn23435(m, l0+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = m.G0
	m.G0 = I + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = Fn23583(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn24872(m, g)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto e
	}
a:
	return
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+2388))
	if c != 0 {
		goto h
	}
b:
	n = Fn23050(m, b+268)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23910368
	p = Fn26647(m, b+200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn26647(m, b+136)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn26647(m, b+72)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn26647(m, b+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn24872(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto g
h:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.T0[k].(func(*base.Module, int32))(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23614(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s, e, f, g, h, c, t, i, u int32
	var v, d, j, w, x, y, z, A, B, C, D int32
	var k int64
	_ = C
	l = m.G0
	b = l - 176
	m.G0 = b
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn23602(m, b+24, b+8, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn23603(m, b+112, b+24, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn23595(m, b+112, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn23431(m, l0, b+112)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn24872(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if 0 < e {
		goto c
	}
d:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if w != 0 {
		goto e
	}
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if z != 0 {
		goto g
	}
b:
	C = Fn23371(m, b+36)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		m.G0 = b + 176
		return
	}
a:
	return
c:
	f = 0
	g = e
	h = f
	c = f
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+120))
	i = *(*int32)(unsafe.Add(a, uint32(t+c)))
	if i != 0 {
		goto i
	}
	d = g
j:
	j = h + 1
	if j < d {
		g = d
		h = j
		c = c + 4
		goto h
	}
	goto d
i:
	Fn24872(m, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	d = v
	goto j
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn25407(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn25407(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23622(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, o, d, e, p, i, f, j, k, q, r, s, t, u, b int32
	var v, l, n, w, g int32
	h = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == o {
		goto d
	}
e:
	b = Fn25405(m, 56)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(w+n<<2))) = b
	g = b
b:
	return g
d:
	if c == 8 {
		goto h
	}
	d = c << 1
i:
	if d <= 0 {
		g = h
		goto b
	}
	e = Fn25405(m, d<<2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e == 0 {
		g = h
		goto b
	}
	if c <= 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c < i {
		goto j
	}
	f = i
k:
	if f < d {
		goto l
	}
	j = d
m:
	k = j << 2
	if k == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, e, q, k)
c:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if r != 0 {
		goto n
	}
o:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto e
h:
	d = 32
	goto i
a:
	return 0
j:
	f = c
	goto k
l:
	j = f
	goto m
n:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn25407(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto o
f:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 9
	goto g
}
func Fn23814(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, f, K, r, s, L, k, l, N, n, t, b, u, v, w, d int32
	var x, j, O, P, g, h, Q, y, z, R, o, p, S, q, A, c int32
	var B, C, D, e, E, F, T, U, G, H, I, J, V, W int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if r < 0 {
		goto d
	}
	s = r >> 5
e:
	if i == s {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if k < 0 {
		goto f
	}
	l = k >> 5
g:
	if uint32(l) <= uint32(i) {
		d = 65535
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if k&2 != 0 {
		goto h
	}
	n = N
i:
	t = n + i<<1
	b = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if b&63488 != 55296 {
		d = b
		goto a
	}
	if b&1024 == 0 {
		goto j
	}
	if i <= 0 {
		d = b
		goto a
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(t-2))))
	if w&64512 != 55296 {
		d = b
		goto a
	}
	d = b + w<<10 - 56613888
a:
	x = d
k:
	if x != 42 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j)+48)))
	if O == 1 {
		goto l
	}
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+48)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if y < 0 {
		goto m
	}
	z = y >> 5
n:
	if g != z {
		goto o
	}
	G = g
	H = 2
	I = j
p:
	J = G + H
	*(*int32)(unsafe.Add(a, uint32(I)+152)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = J
	Fn23816(m, l0, l2)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(V)+156)) = W
c:
	return
d:
	s = K
	goto e
f:
	l = L
	goto g
h:
	n = f + 6
	goto i
j:
	u = i + 1
	if u == l {
		d = b
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(n+u<<1))))
	if v&64512 != 56320 {
		d = b
		goto a
	}
	x = b<<10 + v - 56613888
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65798
	return
m:
	z = Q
	goto n
o:
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if o < 0 {
		goto q
	}
	p = o >> 5
r:
	if uint32(p) <= uint32(g) {
		e = 65535
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if o&2 != 0 {
		goto s
	}
	q = S
t:
	A = q + g<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if c&63488 != 55296 {
		e = c
		goto b
	}
	if c&1024 == 0 {
		goto u
	}
	if g <= 0 {
		e = c
		goto b
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(A-2))))
	if D&64512 != 55296 {
		e = c
		goto b
	}
	e = c + D<<10 - 56613888
b:
	E = e
v:
	if uint32(E) < 65536 {
		goto w
	}
	F = 2
x:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	G = T
	H = F
	I = U
	goto p
q:
	p = R
	goto r
s:
	q = h + 6
	goto t
u:
	B = g + 1
	if B == p {
		e = c
		goto b
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(q+B<<1))))
	if C&64512 != 56320 {
		e = c
		goto b
	}
	E = c<<10 + C - 56613888
	goto v
w:
	F = 1
	goto x
}
func Fn23867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, f, o, p, q, r, s, t, u, v, w, x, g, y, h int32
	var i, j, k, c, z, d, A, B, C, D, e, l, E, F, G int32
	var H float64
	_ = w
	n = m.G0
	b = n - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	m.T0[p].(func(*base.Module, int32, int32, int32, int32))(m, f, l1, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < r {
		goto b
	}
	Fn23571(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = Fn23553(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn24981(m, b, t, H, l2+96, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn23427(m, l2+336, l0+4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g <= 0 {
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < h {
		goto e
	}
f:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn25407(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
c:
	Fn23862(m, b, l1, l2, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
e:
	i = 0
	j = h
	k = i
	c = i
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = *(*int32)(unsafe.Add(a, uint32(z+c)))
	if d != 0 {
		goto h
	}
	e = j
i:
	l = k + 1
	if l < e {
		j = e
		k = l
		c = c + 4
		goto g
	}
	goto f
h:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.T0[B].(func(*base.Module, int32))(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	e = D
	goto i
}
func Fn23868(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, s, t, h, c, i, j, u, k, v, w, x, y, d, l, z int32
	var A, B, n, o, e, p, q, C, f, D, E, F, G, g, r, H int32
	var I, J, K int32
	b = 0
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < b {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23914920
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < h {
		goto d
	}
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if z != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < n {
		goto h
	}
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if H != 0 {
		goto j
	}
b:
	K = m.G0
	m.G0 = K + 32
	return l0
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = b
	i = h
	j = b
k:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(u+c)))
	if k != 0 {
		goto l
	}
	d = i
m:
	l = j + 1
	if l < d {
		c = c + 4
		i = d
		j = l
		goto k
	}
	goto e
l:
	v = Fn23869(m, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn24872(m, v)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		d = y
		goto m
	}
a:
	return 0
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Fn25407(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto g
h:
	o = 0
	e = o
	p = o
	q = n
n:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(C+e)))
	if f != 0 {
		goto o
	}
	g = q
p:
	r = p + 1
	if r < g {
		e = e + 4
		p = r
		q = g
		goto n
	}
	goto i
o:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m.T0[E].(func(*base.Module, int32))(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = G
	goto p
j:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn25407(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23869(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, s, t, h, b, i, j, u, k, v, w, c, l, x, y, z int32
	var A, B, C, n, o, d, p, q, D, e, E, F, G, f, r, H int32
	var I, J int32
	_ = A
	g = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	Fn24872(m, s)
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
	A = Fn26647(m, l0+112)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn23865(m, l0+56)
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
	Fn24872(m, k)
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
	Fn25407(m, y)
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
	Fn23866(m, e+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn24872(m, e)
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
	Fn25407(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23887(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn25405(m, d+12)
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
	Fn25407(m, e)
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
func Fn23911(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, e, j, f, k, l, n, d, o, p, q, r, s, h, t int32
	var g, u, v, w, x, y, z, c, A, B int32
	_ = A
	i = m.G0
	b = i - 128
	m.G0 = b
	e = Fn23174(m, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+80))
	m.T0[l].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, e, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if f == o {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+144))
	m.T0[q].(func(*base.Module, int32, int32, int32))(m, l0, b+24, b+20)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 0 < s {
		c = d
		goto b
	}
	h = Fn25405(m, 112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 24
	g = Fn22960(m, h, e, b+16, b+20)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if w <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = f
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.T0[y].(func(*base.Module, int32))(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = d
b:
	A = Fn23181(m, e)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		m.G0 = b + 128
		return c
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = f
	c = d
	goto b
d:
	c = g
	goto b
}
func Fn24718(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, b, z, A, B, C, D, l, d, E, j, F, G, H, n, o int32
	var c, e, I, p, q, r, s, f, g, t, h, J, u, i, K, v int32
	var k, w, L, N, O, x int32
	y = m.G0
	b = y - 128
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < z {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[161]))
	if A == 2 {
		goto c
	}
	B = Fn26496(m, 25704900)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	Fn24923(m, 20, 16924)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	d = b + 12
	base.MemoryFill(m, d, l, int32(112))
	Fn26806(m, d, 9180643, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = Fn26794(m, d, 8670438, b+124, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G <= 0 {
		goto f
	}
g:
	Fn26767(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[162])) = N
	Fn26497(m, 25704900)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = b + 128
	return 25704784
c:
	x = *(*int32)(unsafe.Add(a, _consts[162]))
	if x <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	goto b
a:
	return 0
f:
	H = 25704784
	n = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if 16 <= n {
		goto h
	}
	c = n
i:
	if c <= 0 {
		goto d
	}
	if c&1 != 0 {
		goto j
	}
	q = j
	r = H
	s = c
k:
	if c == 1 {
		goto d
	}
	f = q
	g = r
	t = s + 2
l:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(h) <= 127 {
		goto m
	}
n:
	u = 0
o:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(u)
	i = int32(*(*uint16)(unsafe.Add(a, uint32(f+2))))
	if uint32(i) <= 127 {
		goto p
	}
e:
	v = 0
q:
	*(*uint8)(unsafe.Add(a, uint32(g+1))) = uint8(v)
	k = 2
	w = t - k
	if k < w {
		f = f + 4
		g = g + k
		t = w
		goto l
	}
d:
	goto g
h:
	o = 15
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	c = o
	goto i
j:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if uint32(e) <= 127 {
		goto r
	}
s:
	p = 0
t:
	*(*uint8)(unsafe.Add(a, _consts[163])) = uint8(p)
	q = j + 2
	r = 25704785
	s = c - 1
	goto k
r:
	I = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>3)&8188)+uint32(_consts[164])))
	if int32(uint32(I)>>(uint(e)%32))&1 != 0 {
		p = e
		goto t
	}
	goto s
m:
	J = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>3)&8188)+uint32(_consts[164])))
	if int32(uint32(J)>>(uint(h)%32))&1 != 0 {
		u = h
		goto o
	}
	goto n
p:
	K = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>3)&8188)+uint32(_consts[164])))
	if int32(uint32(K)>>(uint(i)%32))&1 != 0 {
		v = i
		goto q
	}
	goto e
	goto e
}
func Fn24848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, b, k, e, l, f, n, o, g, p, h, q, r, s, t, i int32
	var u, v, w, c, x, d, y, z, A int32
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = 23939908
	Fn26494(m, 25705164)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = Fn24849(m, l0, b, l1, l2, l4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	n = *(*int32)(unsafe.Add(a, uint32(l4)))
	if f < n {
		c = f
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	Fn24850(m, l0, l4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = Fn24849(m, l0, b, l1, l2, l4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = 0
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if h < q {
		c = h
		goto b
	}
	if g != 0 {
		c = g
		goto b
	}
	Fn24851(m, l0, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn24850(m, l0, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(t)
	i = 0
	u = *(*int32)(unsafe.Add(a, uint32(l4)))
	if i < u {
		c = i
		goto b
	}
	v = Fn24849(m, l0, b, l1, l2, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = v
b:
	x = *(*int32)(unsafe.Add(a, _consts[165]))
	Fn27779(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = 23939908
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 0 {
		goto d
	}
c:
	m.G0 = b + 16
	return c
a:
	return 0
d:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.T0[z].(func(*base.Module, int32))(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn24965(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, n, g, o, c, p, q, r, h, s, t, u, d, v, e int32
	var i, w, j, f, b, x int32
	_ = t
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if n <= 2 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l0)+404)))
	if e < 0 {
		goto d
	}
	i = e >> 5
e:
	if uint32(i) <= uint32(d) {
		b = 65535
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if e&2 != 0 {
		goto f
	}
	j = w
g:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1+j))))
	if f&64512 != 56320 {
		b = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = d + 1
	b = f
a:
	x = m.G0
	m.G0 = x + 32
	return b & 65535
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	o = *(*int32)(unsafe.Add(a, uint32(g)+44))
	c = m.T0[o].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto h
	}
	if c&-1024 == 56320 {
		goto i
	}
	if c < 0 {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	s = *(*int32)(unsafe.Add(a, uint32(h)+48))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		b = c
		goto a
	}
h:
	return 0
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if q != 2 {
		b = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = r + 1
	b = c
	goto a
d:
	i = v
	goto e
f:
	j = l0 + 406
	goto g
}
func Fn25196(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, k, l, c, d, n, o, p, e, q, r int32
	var s, t int32
	_, _, _ = g, k, q
	f = m.G0
	b = f - 16
	m.G0 = b
	g = Fn26996(m, l0+4, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn26996(m, l0+28, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn26996(m, l0+140, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = l0 + 168
	Fn26369(m, d, 15812, 15813, c, b+12)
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
	e = 24307284
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = e
	q = Fn26996(m, l0+284, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = 2
		*(*uint16)(unsafe.Add(a, uint32(l0)+316)) = uint16(s)
		*(*int32)(unsafe.Add(a, uint32(l0)+312)) = e
		*(*int32)(unsafe.Add(a, uint32(i)+16)) = 15796
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+52)) = 0
		t = *(*int32)(unsafe.Add(a, uint32(l0)+164))
		*(*int32)(unsafe.Add(a, uint32(t)+20)) = 15796
		m.G0 = b + 16
		return l0
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 15796
	goto b
	goto b
}
func Fn25197(m *base.Module, l0 int32) {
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
	ag = Fn26647(m, l0+312)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn27000(m, l0+284)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn26647(m, l0+220)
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
	an = Fn27000(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn27000(m, l0+28)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn27000(m, b)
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
	L = Fn25121(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn24872(m, L)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		goto o
	}
a:
	return
f:
	Q = Fn26540(m, u)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn24872(m, Q)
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
	Fn26371(m, E)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn25261(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, e, j, c, k, f, l, n, o, p, q, d, r, g, h int32
	var s, t, u, v, w, x, y, z, A, B int32
	_, _, _, _ = s, u, x, z
	i = m.G0
	b = i - 144
	m.G0 = b
	e = Fn25405(m, 220)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
d:
	m.G0 = b + 144
	return e
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 23946572
	c = b + 80
	k = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	f = *(*int32)(unsafe.Add(a, uint32(b+76)))
	if f == 0 {
		goto e
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(f+4))))
	if n != 0 {
		goto f
	}
	p = 72
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
b:
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24307284
	d = Fn25293(m, e, l0, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+144)) = uint16(g)
	h = 24307284
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = h
	*(*uint16)(unsafe.Add(a, uint32(d)+80)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = 23946460
	s = Fn26653(m, d+76, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn26653(m, d+140, b+12)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = 0
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+212)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(d)+204)) = 17179869200
	x = Fn26647(m, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn26647(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	goto d
e:
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(l)
	goto b
f:
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(o)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto b
}
func Fn25262(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, e, k, c, l, f, n, o, p, q, r, d, s, g, h int32
	var t, u, v, w, i, x, y, z, A, B int32
	_, _, _, _ = t, v, x, z
	j = m.G0
	b = j - 144
	m.G0 = b
	e = Fn25405(m, 220)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
d:
	m.G0 = b + 144
	return e
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 23946578
	c = b + 80
	l = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	f = *(*int32)(unsafe.Add(a, uint32(b+76)))
	if f == 0 {
		goto e
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(f+4))))
	if o != 0 {
		goto f
	}
	q = 72
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
b:
	r = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24307284
	d = Fn25293(m, e, l0, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+144)) = uint16(g)
	h = 24307284
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = h
	*(*uint16)(unsafe.Add(a, uint32(d)+80)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = 23946460
	t = Fn26653(m, d+76, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn26653(m, d+140, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = i
	*(*uint8)(unsafe.Add(a, uint32(d)+212)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+204)) = 17179869200
	x = Fn26647(m, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn26647(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	goto d
e:
	n = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(n)
	goto b
f:
	p = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(p)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto b
}
func Fn25295(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, i, e, k, f, l, n, o, p, b, d, g, q, r, s int32
	var t, h, u, v, w, x int32
	_ = n
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23947664
	i = 4
	e = Fn26640(m, l0+i, l1+i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = f
	l = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(f)
	n = Fn26628(m, e, c+14, f, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if b < 0 {
		goto d
	}
	d = b >> 5
e:
	g = d - 1
	if g != 0 {
		goto c
	}
	if b&1 == 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if q&1 != 0 {
		goto f
	}
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if h != 0 {
		goto g
	}
h:
	m.G0 = c + 16
	return l0
b:
	return 0
c:
	if d == 0 {
		goto a
	}
	if d <= 1024 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	t = b | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(t)
	goto a
d:
	d = p
	goto e
f:
	r = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(r)
	goto a
i:
	s = b&31 | g<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(s)
	goto a
g:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = w
	goto h
}
func Fn25520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, r, f, s, g, c, t, h, d, u, i, e, v int32
	var j, k, l, n, o, p, q int64
	b = Fn25405(m, 16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return
	}
	if b == 0 {
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
		return
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	s = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(s)
	g = l0 + 1
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	l = int64(uint64(k) >> 32)
	c = base.I32_wrap_i64(l)
	if l == j {
	} else {
		if c == 0 {
		} else {
			base.MemoryCopy(m, g, base.I32_wrap_i64(k), c)
		}
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(g+c))) = uint8(t)
	h = l0 + 13
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	o = int64(uint64(n) >> 32)
	d = base.I32_wrap_i64(o)
	if o == 0 {
	} else {
		if d == 0 {
		} else {
			base.MemoryCopy(m, h, base.I32_wrap_i64(n), d)
		}
	}
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(h+d))) = uint8(u)
	i = l0 + 19
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	q = int64(uint64(p) >> 32)
	e = base.I32_wrap_i64(q)
	if q == 0 {
	} else {
		if e == 0 {
		} else {
			base.MemoryCopy(m, i, base.I32_wrap_i64(p), e)
		}
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(i+e))) = uint8(v)
	return
}
func Fn25636(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, w, x, y, z, A, e, B, l, C, n, o, h, p, q int32
	var D, i, r, s, E, t, F, u, G, f, j, g, k, H, I, J int32
	var v, K, L, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1&-1024 == 55296 {
		g = 1
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)+32))
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(l1) <= 65535 {
		goto d
	}
	if uint32(l1) <= 1114111 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = G - 1
b:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(w+f<<1))))
	if uint32(j) < 64512 {
		g = j
		goto c
	}
	c = int32(uint32(j) >> 1)
a:
	return c & 255
c:
	k = 0
	H = int32(*(*uint16)(unsafe.Add(a, uint32(d)+14)))
	if uint32(g) < uint32(H) {
		c = k
		goto a
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	if uint32(I) <= uint32(g) {
		c = k
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+36))
	v = J + g&65534
	K = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if K&128 == 0 {
		c = k
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(v-2))))
	c = L
	goto a
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x+int32(uint32(l1)>>5)&134217726))))
	f = y + l1&63
	goto b
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if z <= l1 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	if B != 0 {
		goto g
	}
	l = 2040
h:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(e+l1>>14<<1+l))))
	n = int32(*(*int16)(unsafe.Add(a, uint32(e+int32(uint32(l1)>>8)&62+C<<1))))
	o = n & 65535
	h = int32(uint32(l1) >> 4)
	p = h & 31
	if 0 <= n {
		goto i
	}
	i = 1
	r = 2
	s = e + o&32767<<(uint(i)%32) + h&24<<(uint(i)%32) + int32(uint32(p)>>(uint(r)%32))&6
	E = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	t = h & 7 << (uint(i) % 32)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(s+t)+2)))
	u = E<<(uint(t+r)%32)&196608 | F
j:
	f = u + l1&15
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = A - 2
	goto b
g:
	l = 128
	goto h
i:
	q = 1
	D = int32(*(*uint16)(unsafe.Add(a, uint32(e+p<<(uint(q)%32)+o<<(uint(q)%32)))))
	u = D
	goto j
}
func Fn25654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn25655(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, g, b, w, x, y, z, A, e, B, j, C, k, l, h, n int32
	var o, D, i, p, q, E, r, F, s, G, f, H, c, t, I, u int32
	var J, K, d int32
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1&-1024 != 55296 {
		b = *(*int32)(unsafe.Add(a, uint32(g)+32))
		w = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if uint32(l1) <= 65535 {
			x = *(*int32)(unsafe.Add(a, uint32(b)))
			y = int32(*(*uint16)(unsafe.Add(a, uint32(x+int32(uint32(l1)>>5)&134217726))))
			f = y + l1&63
		} else {
			if uint32(l1) <= 1114111 {
				z = *(*int32)(unsafe.Add(a, uint32(b)+16))
				if z <= l1 {
					A = *(*int32)(unsafe.Add(a, uint32(b)+12))
					f = A - 2
				} else {
					e = *(*int32)(unsafe.Add(a, uint32(b)))
					B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
					if B != 0 {
						j = 128
					} else {
						j = 2040
					}
					C = int32(*(*uint16)(unsafe.Add(a, uint32(e+l1>>14<<1+j))))
					k = int32(*(*int16)(unsafe.Add(a, uint32(e+int32(uint32(l1)>>8)&62+C<<1))))
					l = k & 65535
					h = int32(uint32(l1) >> 4)
					n = h & 31
					if 0 <= k {
						o = 1
						D = int32(*(*uint16)(unsafe.Add(a, uint32(e+n<<(uint(o)%32)+l<<(uint(o)%32)))))
						s = D
					} else {
						i = 1
						p = 2
						q = e + l&32767<<(uint(i)%32) + h&24<<(uint(i)%32) + int32(uint32(n)>>(uint(p)%32))&6
						E = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
						r = h & 7 << (uint(i) % 32)
						F = int32(*(*uint16)(unsafe.Add(a, uint32(q+r)+2)))
						s = E<<(uint(r+p)%32)&196608 | F
					}
					f = s + l1&15
				}
			} else {
				G = *(*int32)(unsafe.Add(a, uint32(b)+12))
				f = G - 1
			}
		}
		H = int32(*(*uint16)(unsafe.Add(a, uint32(w+f<<1))))
		c = H
	} else {
		c = 1
	}
	t = 0
	I = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	if uint32(I) <= uint32(c&65535) {
		d = t
	} else {
		if c&1 == 0 {
			d = t
		} else {
			u = 1
			if v == 0 {
				d = u
			} else {
				if c&65535 == 1 {
					d = u
				} else {
					J = *(*int32)(unsafe.Add(a, uint32(g)+36))
					K = int32(*(*uint16)(unsafe.Add(a, uint32(J+c&65534))))
					d = base.B2i32(uint32(K) < 512)
				}
			}
		}
	}
	return d
}
func Fn25714(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var f, b, c, d, g, h, i, j, a int32
	f = 0
	b = -1
	if l0 < f {
		a = b
		goto a
	}
	if uint32(l0) < 76 {
		c = f
		d = 3
		goto b
	}
	if uint32(l0) < 4096 {
		a = b
		goto a
	}
	if uint32(l0) < 4123 {
		goto c
	}
	if uint32(l0) < 8192 {
		a = b
		goto a
	}
	if l0 == 8192 {
		goto d
	}
	if uint32(l0) < 12288 {
		a = b
		goto a
	}
	if l0 == 12288 {
		goto e
	}
	if uint32(l0) < 16384 {
		a = b
		goto a
	}
	if uint32(l0) < 16398 {
		goto f
	}
	if l0&2147483646 != 28672 {
		a = b
		goto a
	}
	c = -28672
	d = 251
b:
	g = *(*int32)(unsafe.Add(e, uint32((l0+c)<<3+d<<2)+uint32(_consts[166])))
	if g == 0 {
		a = b
		goto a
	}
	h = *(*int32)(unsafe.Add(e, uint32(g<<2)+uint32(_consts[167])))
	i = Fn25712(m, h, l1)
	e = m.M
	j = m.ExcPending
	if j != 0 {
		goto g
	}
	a = i
a:
	return a
c:
	c = -4096
	d = 157
	goto b
d:
	c = -8192
	d = 213
	goto b
e:
	c = -12288
	d = 217
	goto b
f:
	c = -16384
	d = 221
	goto b
g:
	return 0
}
func Fn25852(m *base.Module, l0 int32, l1 int32) {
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
	Fn25852(m, l0, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn25852(m, l0, k)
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
	Fn27004(m, f, l1, g)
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
	Fn25855(m, l0, G, I)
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
	Fn25855(m, l0, w, y)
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
	Fn25855(m, l0, C, E)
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
	Fn25855(m, l0, o, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t)+108))
	Fn25855(m, l0, s, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn25853(m *base.Module, l0 int32, l1 int32) {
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
	Fn25853(m, l0, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn25853(m, l0, k)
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
	Fn27004(m, f, l1, g)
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
	Fn25855(m, l0, G, I)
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
	Fn25855(m, l0, w, y)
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
	Fn25855(m, l0, C, E)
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
	Fn25855(m, l0, o, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t)+112))
	Fn25855(m, l0, s, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn25906(m *base.Module, l0 int32) int32 {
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
	t = Fn26895(m, i+j<<1, 95, s)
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
	Fn26629(m, b)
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
	E = Fn26644(m, b, e, 2147483647, k, k, k)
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
	H = Fn26653(m, b, x)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn26629(m, x)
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
func Fn26046(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, e, g, h, i, b, j, c int32
	d = 1
	if base.B2i32(uint32(l0-97) < 4294967270)&base.B2i32(uint32(l0-65) <= 37) != 0 {
		c = d
	} else {
		if base.B2i32(uint32(l0-65345) < 4294967270)&base.B2i32(uint32(l0-65313) <= 37) != 0 {
			c = d
		} else {
			if uint32(l0) <= 55295 {
				f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[33]))))
				b = l0&31 + f<<2
			} else {
				if uint32(l0) <= 65535 {
					if uint32(l0) < 56320 {
						e = 640
					} else {
						e = 0
					}
					g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+e)+uint32(_consts[33]))))
					b = l0&31 + g<<2
				} else {
					if 1114111 < uint32(l0) {
						b = 4756
					} else {
						h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[32]))))
						i = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+h<<1)+uint32(_consts[33]))))
						b = l0&31 + i<<2
					}
				}
			}
			j = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[33]))))
			c = base.B2i32(j&31 == 9)
		}
	}
	return c
}
func Fn26080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, h, b, v, i, c, j, k, w, d, e, l, n, x, o, f int32
	var p, q, r, y, s, g, t int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if h&2 != 0 {
		b = l0 + 14
	} else {
		b = u
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = base.I32_extend16_s(h)
	if i < 0 {
		c = v
	} else {
		c = i >> 5
	}
	j = l2 + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	w = *(*int32)(unsafe.Add(a, uint32(k+l1<<3)))
	d = l1
	e = l3
	l = w
	for {
		n = j + l
		if uint32(n) < uint32(c) {
			x = int32(*(*uint16)(unsafe.Add(a, uint32(b+n<<1))))
			o = x
		} else {
			o = 65535
		}
		f = k + 8 + d<<3
		p = d
		for {
			q = *(*int32)(unsafe.Add(a, uint32(f)))
			r = q + j
			if uint32(r) < uint32(c) {
				y = int32(*(*uint16)(unsafe.Add(a, uint32(b+r<<1))))
				s = y
			} else {
				s = 65535
			}
			g = p + 1
			if o&65535 == s&65535 {
				f = f + 8
				p = g
				continue
			}
			break
			break
		}
		t = 1
		if t < e {
			d = g
			e = e - t
			l = q
			continue
		}
		break
		break
	}
	return g
}
func Fn26140(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, h, i, e, j, k, l, f, n, g, o, p, q, r int32
	var s int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 <= 1 {
		goto c
	}
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+58)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+54)) = g
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+99)))
	if o != 107 {
		goto a
	}
b:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+63)))
	if p == 0 {
		goto d
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r != 1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(s)+52)) = 1
a:
	return
c:
	c = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	if l1 != 1 {
		goto f
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+99)))
	if k != 107 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l != 1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+44)) = 0
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(n)
	return
f:
	d = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+58)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+54)) = d
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+99)))
	if h != 107 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if i != 1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = 0
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(j)
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 1126769691
	q = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+63)) = uint8(q)
	goto e
}
func Fn26274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, i, e, j, k, l, c, d, n, b, o, p, q, r, f, g int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto c
	}
	e = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.T0[k].(func(*base.Module, int32, int32, int32))(m, j, e, 160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = e
	d = 2304
d:
	n = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[168])))
	b = 0
e:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))))
	if n&o|base.B2i32(c == 6)&base.B2i32(b == 49) != 0 {
		goto f
	}
b:
	f = b + 1
	if f != 128 {
		b = f
		goto e
	}
	g = c + 1
	if g != 9 {
		c = g
		d = d + 128
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[t].(func(*base.Module, int32, int32))(m, s, 2404)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[w].(func(*base.Module, int32, int32))(m, v, 2405)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[z].(func(*base.Module, int32, int32))(m, y, 8204)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[C].(func(*base.Module, int32, int32))(m, B, 8205)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = m.G0
	m.G0 = E + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[q].(func(*base.Module, int32, int32))(m, p, b+d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, u, d, h, l, v, e, i, j, k, n, f, w, o, g, x int32
	var p, q, r, s, t, a int32
	c = 0
	if l0 == c {
		a = c
		goto a
	}
	if l1 < -1 {
		a = c
		goto a
	}
	if l2 == 0 {
		a = c
		goto a
	}
	if l3 < -1 {
		a = c
		goto a
	}
	if l1 < 0 {
		goto c
	}
	d = l1
d:
	if l3 < 0 {
		goto e
	}
	e = l3
f:
	if d < e {
		goto g
	}
	i = e
h:
	if 0 < i {
		goto i
	}
j:
	a = d - e
a:
	return a
c:
	u = Fn27955(m, l0)
	b = m.M
	d = u
	goto d
e:
	h = 0
k:
	l = h + 2
	v = int32(*(*uint16)(unsafe.Add(b, uint32(l2+h))))
	if v != 0 {
		h = l
		goto k
	}
	e = (l - 2) >> 1
	goto f
g:
	i = d
	goto h
i:
	j = l0
	k = l2
	n = i + 1
l:
	f = int32(*(*int8)(unsafe.Add(b, uint32(j))))
	if 0 <= f {
		goto m
	}
n:
	o = -1
o:
	g = int32(*(*uint16)(unsafe.Add(b, uint32(k))))
	if uint32(g) <= 127 {
		goto p
	}
b:
	p = -2
q:
	q = o - p
	if q != 0 {
		a = q
		goto a
	}
	r = 1
	s = 2
	t = n - r
	if s <= t {
		j = j + r
		k = k + s
		n = t
		goto l
	}
	goto j
m:
	w = *(*int32)(unsafe.Add(b, uint32(int32(uint32(f)>>3)&536870908)+uint32(_consts[164])))
	if int32(uint32(w)>>(uint(f)%32))&1 != 0 {
		o = f
		goto o
	}
	goto n
p:
	x = *(*int32)(unsafe.Add(b, uint32(int32(uint32(g)>>3)&8188)+uint32(_consts[164])))
	if int32(uint32(x)>>(uint(g)%32))&1 != 0 {
		p = g
		goto q
	}
	goto b
	goto b
}
func Fn26612(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, e, b, g, n, h, o, i, p, f, q, j, r, k, d int32
	c = l1 + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if e < 0 {
		goto d
	}
	b = e >> 5
e:
	if b <= c {
		goto c
	}
	if uint32(b) <= uint32(l1) {
		goto c
	}
	g = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e&2 != 0 {
		goto f
	}
	h = n
g:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1<<(uint(g)%32)+h))))
	if o == 91 {
		d = g
		goto a
	}
c:
	if b < l1+5 {
		goto b
	}
	if uint32(b) <= uint32(l1) {
		goto b
	}
	i = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e&2 != 0 {
		goto h
	}
	f = p
i:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(f+l1<<1))))
	switch q - 91 {
	case 0:
		goto j
	case 1:
		goto k
	default:
		d = i
	}
a:
	return d
d:
	b = l
	goto e
f:
	h = l0 + 6
	goto g
k:
	if uint32(b) <= uint32(c) {
		d = i
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(f+c<<1))))
	d = base.B2i32(k&65503 == 80) | base.B2i32(k == 78)
	goto a
b:
	return 0
j:
	if uint32(b) <= uint32(c) {
		goto b
	}
	j = 1
	r = int32(*(*uint16)(unsafe.Add(a, uint32(f+c<<(uint(j)%32)))))
	if r == 58 {
		d = j
		goto a
	}
	goto b
h:
	f = l0 + 6
	goto i
}
func Fn26638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, E, b, f, F, G, j, H, g, k, h, i, l, I, n, o int32
	var p, q, r, s, t, c, d, u, J, v, K, w, L, x, N, e int32
	var O, P, Q, R, y, z, S, T, U, A, B, C, V, W, X int32
	D = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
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
	F = Fn26635(m, l0, b, b, f, f, f)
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
	Fn25407(m, V-4)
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
	E = Fn27955(m, l1)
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
func Fn26676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, x, j, h, y, k, c, l, n, i, o, p, z, d, q, r int32
	var s, e, A, t, f, B, u, v, b, w int32
	g = l1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if j&2 != 0 {
		goto b
	}
	h = x
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = base.I32_extend16_s(j)
	if k < 0 {
		goto d
	}
	c = k >> 5
e:
	if l2 < c {
		goto f
	}
	l = c
g:
	n = 0
	if n <= l2 {
		goto h
	}
	i = n
i:
	o = h + i<<1
	p = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(g)
	q = c - i
	if l3 < q {
		goto j
	}
	r = q
k:
	s = 0
	if s <= l3 {
		goto l
	}
	e = s
m:
	if e <= 0 {
		b = p
		goto a
	}
	if g&63488 == 55296 {
		goto n
	}
	t = e << 1
	f = o
o:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if g == B {
		goto p
	}
	u = 2
	v = t - u
	if v != 0 {
		t = v
		f = f + u
		goto o
	}
	b = p
a:
	m.G0 = d + 16
	if b != 0 {
		goto q
	}
	w = -1
r:
	return w
b:
	h = l0 + 6
	goto c
d:
	c = y
	goto e
f:
	l = l2
	goto g
h:
	i = l
	goto i
j:
	r = l3
	goto k
l:
	e = r
	goto m
n:
	A = Fn26890(m, o, e, d+14, 1)
	a = m.M
	b = A
	goto a
p:
	b = f
	goto a
q:
	w = (b - h) >> 1
	goto r
}
func Fn26785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, y, d, r, z, A, n, B, C, k, g, s, t, o, u, D int32
	var E, b, h, F, G, H, I, J, p, K, e, f, c, L, N, l int32
	var v, O, P, Q, w, i, j, x int32
	_ = z
	q = 0
	y = m.G0
	d = y - 128
	m.G0 = d
	r = d + 16
	base.MemoryFill(m, r, q, int32(112))
	z = Fn26786(m, l0, l1, r, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	n = 0
	if l3 == n {
		c = n
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < B {
		c = n
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	k = C + 20
	g = *(*int32)(unsafe.Add(a, uint32(d)+104))
	s = d + 12
	t = 0
	if g&-268435456 == 1610612736 {
		goto e
	}
	if 268435455 < uint32(g) {
		e = t
		f = t
		goto a
	}
	if g != 0 {
		goto f
	}
	p = 24325648
g:
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	e = p + 4
	f = K
a:
	if s != 0 {
		goto h
	}
i:
	if e != 0 {
		c = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 17
	c = 0
c:
	Fn26767(m, d+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	if N <= 0 {
		goto j
	}
	x = q
k:
	m.G0 = d + 128
	return x
d:
	return 0
e:
	o = g & 268435455
	u = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if o < u {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b = E + (o-u)<<1
m:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if h&64512 != 56320 {
		goto n
	}
	if uint32(h) <= 57326 {
		goto o
	}
	if uint32(h) <= 57342 {
		goto p
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	e = b + 6
	f = H | I<<16
	goto a
l:
	D = *(*int32)(unsafe.Add(a, uint32(k)+24))
	b = D + o<<1
	goto m
n:
	F = Fn26892(m, b)
	a = m.M
	e = b
	f = F
	goto a
o:
	e = b + 2
	f = h & 1023
	goto a
p:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	e = b + 4
	f = G | h<<16 + 537985024
	goto a
f:
	J = *(*int32)(unsafe.Add(a, uint32(k)+4))
	p = J + g<<2
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	goto i
j:
	l = 3
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v != l {
		goto q
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if O != 8709 {
		i = c
		j = l
		goto b
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if P != 8709 {
		i = c
		j = l
		goto b
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if Q != 8709 {
		i = c
		j = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	w = 0
	i = w
	j = w
b:
	if l2 != 0 {
		goto r
	}
s:
	x = i
	goto k
q:
	i = c
	j = v
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	goto s
}
func Fn26994(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	if uint32(l0) <= 31 {
		c = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[19])))
		return c
	}
	if uint32(l0+128) <= 8 {
		d = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[20])))
		return d
	}
	if uint32(l0-65536) <= 34 {
		e = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[21])))
		return e
	}
	if uint32(l0-65792) <= 32 {
		f = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[22])))
		return f
	}
	if uint32(l0-66048) <= 13 {
		g = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[23])))
		return g
	}
	if uint32(l0-66304) <= 21 {
		h = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[24])))
		return h
	}
	if uint32(l0-66560) <= 8 {
		i = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[25])))
		return i
	}
	if l0&-2 == 66816 {
		j = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[26])))
		b = j
	} else {
		b = 9005711
	}
	return b
}
func Fn27015(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, j, b, k, d, u, v, f, w, x, l, y, z, n, A int32
	var B, o, g, p, q, h, i, r, C, D, s, t int32
	e = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c <= e {
		goto a
	}
	j = c & 3
	if 4 <= uint32(c) {
		goto b
	}
	p = l1
	q = e
c:
	h = p
	i = q << 2
	r = j
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C+i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	s = 4
	t = r - 1
	if t != 0 {
		h = h + s
		i = i + s
		r = t
		goto d
	}
a:
	return
b:
	b = 0
	k = e
e:
	d = l1 + b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(u+b)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	f = 4
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(w+b+f)))
	*(*int32)(unsafe.Add(a, uint32(d+f))) = x
	l = 8
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(y+b+l)))
	*(*int32)(unsafe.Add(a, uint32(d+l))) = z
	n = 12
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(A+b+n)))
	*(*int32)(unsafe.Add(a, uint32(d+n))) = B
	o = b + 16
	g = k + f
	if c&2147483644 != g {
		b = o
		k = g
		goto e
	}
	if j == 0 {
		goto a
	}
	p = l1 + o
	q = g
	goto c
}
func Fn27152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn27078(m, l2+228, 8471039, b)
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
func Fn27190(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, g, h, i, j, k, l, b, u, n, f, o, p, q, r int32
	var s, t, c int32
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g^2147483647) <= uint32(l1) {
		goto b
	}
	j = 1
	k = l1 + g + j
	if uint32(k) <= uint32(e) {
		c = j
		goto a
	}
	l = e
c:
	b = l << 1
	if uint32(b) < uint32(k) {
		l = b
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = 2147483647
	if uint32(n) <= uint32(b) {
		goto d
	}
	f = b
e:
	o = Fn27980(m, u, f)
	a = m.M
	if o != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p != 24330144 {
		goto g
	}
h:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24330144
	r = q
i:
	s = r
	t = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	c = t
a:
	return c
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 24330144 {
		goto k
	}
l:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24330144
	r = i
	goto i
k:
	Fn27978(m, h)
	a = m.M
	goto l
d:
	f = n
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	s = f
	t = 1
	goto j
g:
	Fn27978(m, p)
	a = m.M
	goto h
}
func Fn27229(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn27977(m, d+1)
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
	n = Fn27226(m, l0)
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
	Fn27978(m, f)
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
	s = Fn27226(m, l0)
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
	w = Fn27955(m, l)
	a = m.M
	g = w + 1
	c = Fn27977(m, g)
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
func Fn27241(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn27929(m, c+12, 24337088, 6843, 8, 18292)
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
	n = l<<2 + 24391840
	o = j
g:
	g = n
	p = 0
	q = o
h:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	y = Fn27241(m, x, l1)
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
	w = 25709072
	*(*int32)(unsafe.Add(a, _consts[170])) = l
	n = w
	o = 1
	goto g
}
func Fn27245(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, i, j, c, g, h, k, f, d, a int32
	b = 0
	switch l1 - 1 {
	case 0:
		goto f
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto g
	default:
		a = b
	}
a:
	return a
b:
	a = base.B2i32(uint32(d&255) < 245)
	goto a
e:
	if base.I32_extend8_s(f) < -62 {
		a = b
		goto a
	}
	d = f
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(e, uint32(l0))))
	f = k
	goto e
c:
	c = int32(*(*int8)(unsafe.Add(e, uint32(l0)+1)))
	g = int32(*(*uint8)(unsafe.Add(e, uint32(l0))))
	switch g - 224 {
	case 0:
		goto h
	default:
	case 13:
		goto i
	case 16:
		goto j
	case 20:
		goto k
	}
	if c <= -65 {
		f = g
		goto e
	}
	a = b
	goto a
d:
	j = int32(*(*int8)(unsafe.Add(e, uint32(l0)+2)))
	if -65 < j {
		a = b
		goto a
	}
	goto c
g:
	i = int32(*(*int8)(unsafe.Add(e, uint32(l0)+3)))
	if -65 < i {
		a = b
		goto a
	}
	goto d
k:
	if -113 < c {
		a = b
		goto a
	}
	d = 244
	goto b
j:
	if uint32((c - -64)&255) < 208 {
		a = b
		goto a
	}
	d = 240
	goto b
i:
	if -97 < c {
		a = b
		goto a
	}
	d = 237
	goto b
h:
	h = 224
	if uint32(h) <= uint32((c - -64)&255) {
		d = h
		goto b
	}
	a = b
	goto a
}
func Fn27369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, k, c, b, u, d, v, w, l, n, x, y, z, o, p, A int32
	var B, C, q, r, D, E, F, g, h, e, i, s, G, H, I, j int32
	var t int32
	f = 0
	if l3 == f {
		goto a
	}
	k = l3 & 3
	if 4 <= uint32(l3) {
		goto b
	}
	h = f
c:
	e = l0 + (l2 + h)
	i = l1 + h
	s = k
d:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	I = G ^ H
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(I)
	j = 1
	t = s - j
	if t != 0 {
		e = e + j
		i = i + j
		s = t
		goto d
	}
a:
	return
b:
	c = f
e:
	b = c + (l0 + l2)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	d = l1 + c
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	w = u ^ v
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(w)
	l = 1
	n = b + l
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d+l))))
	z = x ^ y
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(z)
	o = 2
	p = b + o
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d+o))))
	C = A ^ B
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(C)
	q = 3
	r = b + q
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d+q))))
	F = D ^ E
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(F)
	g = c + 4
	if l3&-4 != g {
		c = g
		goto e
	}
	if k == 0 {
		goto a
	}
	h = g
	goto c
}
func Fn27409(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, d, f, i, j, k, e, c, q, r, s, t, u, l, g int32
	var n, o, p int64
	h = m.G0
	b = h + -64
	m.G0 = b
	d = Fn27955(m, l0)
	a = m.M
	if base.B2i32(uint32(d) < 128)&base.B2i32(uint64(l1) <= 4294967295) == 0 {
		goto d
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = n
	i = 1
	if d == f {
		e = f
		goto b
	}
	o = base.I64_extend_i32_u(d) * base.I64_extend_i32_u(i)
	j = base.I32_wrap_i64(o)
	if uint32(d|i) < 65536 {
		e = j
		goto b
	}
	if base.I32_wrap_i64(int64(uint64(o)>>32)) != 0 {
		goto e
	}
	k = j
f:
	e = k
b:
	c = Fn27977(m, e)
	a = m.M
	if c == 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c-4))))
	if q&3 == 0 {
		goto a
	}
	if e == 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), e)
a:
	if c == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = p
	r = Fn27403(m, h+-60, l0, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto h
	}
	if r != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	l = base.B2i32(t != base.I32_wrap_i64(l1)) | base.B2i32(u != int32(uint32(l2)>>10))
j:
	Fn27978(m, c)
	a = m.M
	g = l
c:
	m.G0 = b - -64
	return g
d:
	*(*int32)(unsafe.Add(a, _consts[17])) = 28
	g = -1
	goto c
e:
	k = -1
	goto f
g:
	g = -1
	goto c
h:
	return 0
i:
	*(*int32)(unsafe.Add(a, _consts[17])) = 28
	l = -1
	goto j
}
func Fn27603(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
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
	b = Fn27977(m, 104)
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
func Fn27943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.M
	var b, a, e, d, c int32
	b = 0
	if l2 == b {
		c = b
		goto a
	}
	a = l2
b:
	e = int32(*(*uint8)(unsafe.Add(f, uint32(a+(l0-1)))))
	if l1&255 != e {
		goto c
	}
	c = l0 + a - 1
a:
	return c
c:
	d = a - 1
	if d != 0 {
		a = d
		goto b
	}
	c = b
	goto a
}
