//go:build !arm64 && !amd64

package p172

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p171"
	"unsafe"
)

func Fn90(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, c, n, o, p, q, r, s, t, u, d, e int32
	var v, w, x, f, g, y, z, A, h, B, C, D, E, F int32
	var G, H int64
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i != 8 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if j != 8 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = *(*int32)(unsafe.Add(a, uint32(k)+96))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = *(*int32)(unsafe.Add(a, uint32(n)+96))
	if l == o {
		goto c
	}
a:
	p = Fn11582(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	return p
c:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b-24))))
	if r == 1 {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn11869(m, t, 8508832, 0)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		return 1
	}
b:
	return 0
f:
	d = 20
	e = *(*int32)(unsafe.Add(a, uint32(b-d)))
	v = *(*int32)(unsafe.Add(a, uint32(c-d)))
	if e != v {
		goto g
	}
	switch e - 2 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	f = 16
	G = *(*int64)(unsafe.Add(a, uint32(b-f)))
	H = *(*int64)(unsafe.Add(a, uint32(c-f)))
	return base.B2i32(G != H)
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c-24))))
	if s != 0 {
		goto f
	}
	goto e
g:
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn11869(m, w, 8508773, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	return 1
i:
	h = 16
	B = *(*int32)(unsafe.Add(a, uint32(b-h)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(c-h)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = Fn27948(m, C, E)
	a = m.M
	return base.B2i32(F != 0)
h:
	g = 8
	y = *(*int32)(unsafe.Add(a, uint32(b-g)))
	z = *(*int32)(unsafe.Add(a, uint32(c-g)))
	A = Fn27948(m, y, z)
	a = m.M
	return base.B2i32(A != 0)
}
func Fn167(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, v, b, w, k, x, i, y, z, l, n, A, o, c, B, p int32
	var q, C, D, j, r, E, s, F, d, e, f, g, G, t, u, H int32
	var I, J, K int32
	h = 0
	v = m.G0
	b = v - 16
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 2 {
		goto d
	}
	i = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 6 {
		goto e
	}
	l = 1
	n = Fn9542(m, i, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if n != 0 {
		o = n
		goto c
	}
	d = i
	e = l
	f = 4
	g = 9
b:
	Fn9525(m, g, e, 0, f, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
f:
	m.G0 = b + 16
	return
g:
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	if t != 0 {
		goto h
	}
	u = 9748244
i:
	H = Fn303(m, o+16, s, b+12, u)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn166(m, l1, H, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto f
d:
	k = 2
	Fn9524(m, k, k)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		d = h
		e = h
		f = h
		g = 1
		goto b
	}
a:
	return
c:
	c = l0 - -64
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if B != 6 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	j = D
k:
	r = 16
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	s = j + r
	F = Fn27955(m, s)
	a = m.M
	if E == F {
		goto g
	}
	d = c
	e = 2
	f = r
	g = 9
	goto b
e:
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	o = z
	goto c
j:
	p = 2
	q = Fn9542(m, c, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if q != 0 {
		j = q
		goto k
	}
	d = c
	e = p
	f = 16
	g = 9
	goto b
h:
	u = t
	goto i
}
func Fn209(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, e, b, h, i, j, f, k, l, n, c, o, p, q, r, s int32
	var t, d, u, v, w, x, y, z, A, B, C int32
	var D, E float64
	g = m.G0
	e = 16
	b = g - e
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if i == 8 {
		goto c
	}
	f = 0
d:
	k = Fn9561(m, h, f, 9067766, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c-24))))
	if o == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c-20)))
	if r != 3 {
		goto f
	}
	s = Fn11253(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	d = c - 16
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn9577(m, l1, 8865280, 12, u+104)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*float64)(unsafe.Add(a, uint32(w)+112))
	Fn9575(m, l1, 8850382, 8, D)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*float64)(unsafe.Add(a, uint32(y)+120))
	Fn9575(m, l1, 8850432, 9, E)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+128))
	Fn9577(m, l1, 8504360, 8, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	f = l0 + e
	goto d
a:
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn146(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn232(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, A, b, n, B, o, C, c, D, E, p, q, F, r, s, t int32
	var u, G, d, H, e, v, f, w, g, h, I, i, J, x, j, k int32
	var y, K, z, L, N, O int32
	l = 0
	A = m.G0
	b = A - 16
	m.G0 = b
	n = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != n {
		goto d
	}
	c = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 6 {
		goto e
	}
	p = 1
	q = Fn9542(m, c, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if q != 0 {
		d = q
		goto b
	}
	r = c
	s = 9
	t = p
	u = 4
f:
	Fn9525(m, s, t, 0, u, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
b:
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = d + 16
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	if v != 0 {
		goto g
	}
	f = 9748244
h:
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if w != 0 {
		goto i
	}
j:
	y = 0
k:
	if y == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	if z != 0 {
		goto m
	}
n:
	N = Fn9495(m, e, H)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	*(*int32)(unsafe.Add(a, _consts[4])) = N
	goto c
d:
	o = 1
	Fn9524(m, o, o)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		r = l
		s = n
		t = l
		u = 0
		goto f
	}
a:
	return
e:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	d = E
	goto b
g:
	f = v
	goto h
i:
	g = 0
	h = w - 1
o:
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	i = int32(uint32(g+h) >> 1)
	J = *(*int32)(unsafe.Add(a, uint32(I+i<<3)))
	x = Fn333(m, e, J)
	a = m.M
	if x < 0 {
		goto p
	}
	if x == 0 {
		goto q
	}
	j = i + 1
	k = h
r:
	if j <= k {
		g = j
		h = k
		goto o
	}
	goto j
p:
	j = g
	k = i - 1
	goto r
q:
	y = 1
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn8924(m, 0, 8, 8890910, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
m:
	Fn9438(m, z)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 0
	goto n
}
func Fn289(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	if b <= 15 {
		goto d
	}
e:
	return
b:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	j = Fn9486(m, t, 512)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k + 1
	f = j + k<<4
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(f))) = -4294966529
	w = Fn9494(m, 8919539)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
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
	D = Fn9494(m, l2)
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
	p = Fn9486(m, n, o)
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
func Fn290(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, i, t, j, u, k, f, v, w, x, l, y, b, d, n, o int32
	var p, z, A, g, q, e, h, r, B, C, s, D, E int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 16 {
		goto b
	}
	b = i
	d = c
c:
	if b <= 15 {
		goto d
	}
e:
	return
b:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = Fn9486(m, t, 512)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 1
	f = j + k<<4
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(f))) = -4294966785
	w = Fn9494(m, 8919593)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
		l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		y = *(*int32)(unsafe.Add(a, uint32(l)+12))
		b = y
		d = l
		goto c
	}
a:
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if b&(b-1) == 0 {
		goto f
	}
	g = b
	q = n
g:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g + 1
	e = q + g<<4
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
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
	D = Fn9494(m, l2)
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
	p = Fn9486(m, n, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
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
func Fn296(m *base.Module, l0 int32) int64 {
	a := m.M
	var i, b, d, e, c, g, j, f, k, h, l, n int32
	var o, p float64
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = i + 1
c:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b-1))))
	switch d - 46 {
	case 0, 12:
		goto a
	default:
	}
	if 245 < uint32((d-58)&255) {
		goto a
	}
	if d != 0 {
		goto d
	}
	return -9999999
e:
	e = d
	c = 0
f:
	switch e&255 - 46 {
	case 0, 12:
		goto g
	default:
	}
	if 9 < uint32((e-48)&255) {
		goto h
	}
g:
	g = b + c
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	e = j
	c = c + 1
	goto f
a:
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	b = b + 1
	goto c
h:
	f = Fn9493(m, 1, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	h = c - 1
	if h != 0 {
		goto i
	}
j:
	o = Fn27974(m, f, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	Fn9438(m, f)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		p = Fn27848(m, float64(10), base.F64_convert_i32_s(7-c))
		a = m.M
		return base.I64_trunc_sat_f64_s(base.F64_mul(o, p))
	}
b:
	return 0
i:
	base.MemoryCopy(m, f, b, h)
	goto j
}
func Fn310(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	var I, h, c, J, d, t, e, K, L, N, O, k, l, n, o, P int32
	var p, f, u, Q, R, S, T, U, V, W, X, Y, v, b, Z, aa int32
	var ab, ac, ad, q, w, x, i, y, r, j, z, A, ae, g, B, af int32
	var ag int32
	var C, ah, D, E, s, ai, F, aj, G, H, ak int64
	_ = P
	I = m.G0
	h = I - 16
	m.G0 = h
	c = Fn327(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	d = h + 8
	t = 0
	C = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	if C != 0 {
		goto e
	}
f:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if K != 0 {
		goto g
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	if ah != 1 {
		v = 0
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = int64(-9223372036854775807 - 1)
	N = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	b = N
a:
	if b != 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	G = 0
	q = ad
	w = 0
	x = 0
i:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	i = 0
	H = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	if H == 0 {
		g = i
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if y == 0 {
		g = i
		goto b
	}
	r = base.I32_wrap_i64(H)
	if r-1 <= 0 {
		g = i
		goto b
	}
	j = r<<4 + y - 16
	z = r
j:
	ak = *(*int64)(unsafe.Add(a, uint32(j)))
	if l0 <= ak {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j+8)))
	g = 0 - ae
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if q != 0 {
		goto l
	}
	B = 9025016
m:
	af = Fn9494(m, B)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
		m.G0 = h + 16
		return c
	}
d:
	return 0
c:
	b = v
	goto a
n:
	D = *(*int64)(unsafe.Add(a, uint32(e)))
	if l0 < D {
		goto o
	}
	k = base.I32_wrap_i64(C) - 1
	E = *(*int64)(unsafe.Add(a, uint32(e+k<<3)))
	if l0 < E {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if T != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = E
	V = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(W+X-1))))
	v = V + Y*20
	goto c
e:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if e != 0 {
		goto n
	}
	goto f
g:
	*(*int64)(unsafe.Add(a, uint32(d))) = int64(-9223372036854775807 - 1)
	L = Fn317(m, l1, l0, 0)
	a = m.M
	b = L
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(d))) = int64(-9223372036854775807 - 1)
	O = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	b = O
	goto a
p:
	if 2 <= uint32(k) {
		goto r
	}
	u = t
	F = D
s:
	*(*int64)(unsafe.Add(a, uint32(d))) = F
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R+u))))
	b = Q + S*20
	goto a
r:
	l = t
	n = k
t:
	o = int32(uint32(l+n) >> 1)
	s = *(*int64)(unsafe.Add(a, uint32(e+o<<3)))
	P = base.B2i32(l0 < s)
	if l0 < s {
		goto u
	}
	p = n
v:
	if l0 < s {
		goto w
	}
	f = o
x:
	if 1 < uint32(p-f) {
		l = f
		n = p
		goto t
	}
	ai = *(*int64)(unsafe.Add(a, uint32(e+f<<3)))
	u = f
	F = ai
	goto s
u:
	p = o
	goto v
w:
	f = l
	goto x
q:
	U = Fn317(m, l1, l0, d)
	a = m.M
	b = U
	goto a
h:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = *(*int64)(unsafe.Add(a, uint32(h)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = aj
	q = Z + aa
	w = ab
	x = ac
	goto i
k:
	A = z - 1
	if 2 <= A {
		j = j - 16
		z = A
		goto j
	}
	g = i
	goto b
l:
	B = q
	goto m
}
func Fn728(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, f, t, g, u, c, d, v, h, i, w, x, j, k, l int32
	var n, y, z, e, A, B, C, o, D, p, q, E, F, G, r int32
	s = m.G0
	b = s - 16
	m.G0 = b
	f = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != f {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 4 {
		goto e
	}
	i = 1
	w = Fn9548(m, d, b+12, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	j = i
	k = 9
	l = d
g:
	n = 0
	Fn9525(m, k, j, n, n, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	if 3 <= uint32(e) {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(c-12)))
	if B != 0 {
		goto i
	}
j:
	o = 0
	Fn11869(m, o, 8915167, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = z
	goto c
d:
	g = 1
	Fn9524(m, g, g)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		j = 0
		k = f
		l = 0
		goto g
	}
a:
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	e = h
	goto c
h:
	Fn9533(m, 1, 8506309, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
k:
	p = *(*int32)(unsafe.Add(a, uint32(c-16)))
	if p == 0 {
		goto l
	}
	F = Fn20035(m, p, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto m
	}
	r = 3
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	goto b
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c-8))))
	if C != 0 {
		goto k
	}
	goto j
l:
	q = 0
	Fn11869(m, q, 8915007, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
m:
	r = 2
	goto n
}
func Fn740(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, u, b, v, h, i, w, j, x, c, k, l, n, f, g, o int32
	var y, d, z, A, p, B, C, e, q, D, r, E, F, s, G, H int32
	var I int32
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(b-24)))
	if v != 0 {
		goto d
	}
e:
	j = 0
	Fn11869(m, j, 8915086, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
c:
	Fn9523(m)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		return
	}
a:
	return
f:
	c = b - 8
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto g
	}
	s = i
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(b-12))) = -1
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	H = Fn19907(m, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
d:
	h = b - 20
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if w != 0 {
		goto f
	}
	goto e
g:
	l = b - 12
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 0 < n {
		goto j
	}
	r = k
k:
	Fn9438(m, r)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	s = F
	goto h
j:
	f = 0
	g = n
	o = 0
l:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(y+f)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if z&64 != 0 {
		e = g
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	p = A - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		e = g
		goto b
	}
	Fn9438(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	e = C
b:
	q = o + 1
	if q < e {
		f = f + 4
		g = e
		o = q
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	r = D
	goto k
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
}
func Fn771(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, e, l, n, o, p, q, f, c, d, r, g int32
	var s, t int32
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 12
	j = Fn9560(m, i, 8701594, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p = Fn772(m, n, o, b+24, b+16, 47, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = Fn9485(m, c&-8+24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(c+g))) = uint8(s)
	Fn9438(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	Fn9533(m, 2, 9211118, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	base.MemoryCopy(m, g, f, c)
	goto f
}
func Fn776(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, e, l, n, o, p, q, f, c, d, r, g int32
	var s, t int32
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 12
	j = Fn9560(m, i, 8701594, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p = Fn772(m, n, o, b+24, b+16, -15, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = Fn9485(m, c&-8+24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(c+g))) = uint8(s)
	Fn9438(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	Fn9533(m, 2, 9211118, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	base.MemoryCopy(m, g, f, c)
	goto f
}
func Fn777(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, e, l, n, o, p, q, f, c, d, r, g int32
	var s, t int32
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 12
	j = Fn9560(m, i, 8701594, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p = Fn772(m, n, o, b+24, b+16, 31, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = Fn9485(m, c&-8+24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(c+g))) = uint8(s)
	Fn9438(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	Fn9533(m, 2, 9211118, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	base.MemoryCopy(m, g, f, c)
	goto f
}
func Fn778(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, e, l, n, o, p, q, f, c, d, r, g int32
	var s, t int32
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 12
	j = Fn9560(m, i, 8701594, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p = Fn772(m, n, o, b+24, b+16, 15, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = Fn9485(m, c&-8+24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(c+g))) = uint8(s)
	Fn9438(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	Fn9533(m, 2, 9211118, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	base.MemoryCopy(m, g, f, c)
	goto f
}
func Fn896(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, q, aN, P, aO, aP, Q, R, S, aQ, y, z, T, U, V, r int32
	var A, aR, W, X, f, aS, Y, aT, B, n, aU, i, C, s, aV, Z int32
	var aa, ab, t, j, ac, D, E, ad, aW, aX, F, ae, af, ag, G, ah int32
	var b, c, aY, g, aZ, ai, a0, a1, aj, a2, a3, ak, a4, a5, al, a6 int32
	var a7, am, a8, a9, an, ba, bb, ao, bc, bd, ap, aq, ar, o, be, bf int32
	var as, u, k, H, v, bg, at, au, av, w, l, aw, I, J, ax, bh int32
	var bi, K, ay, az, aA, L, aB, d, e, bj, h, bk, aC, bl, bm, aD int32
	var bn, bo, aE, bp, bq, aF, br, bs, aG, bt, bu, aH, bv, bw, aI, bx int32
	var by, aJ, aK, aL, p, aM, N, x, bz int32
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(O) < uint32(l1) {
		goto e
	}
	q = l1
f:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aN != 0 {
		goto g
	}
	A = 0
h:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 != 0 {
		goto i
	}
	W = 0
j:
	X = aR + (W + A)
	f = Fn9485(m, X&-8+24)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	Y = f + 16
	if A != 0 {
		goto l
	}
	B = Y
m:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = n + aU
	if uint32(n+4) <= uint32(i) {
		goto n
	}
	t = B
	j = n
o:
	if uint32(i) <= uint32(j) {
		o = t
		goto b
	}
	ac = (i - j) & 7
	if ac == 0 {
		goto p
	}
	D = t
	E = j
	ad = ac
q:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aX = aW ^ 48
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aX)
	F = 1
	ae = E + F
	af = D + F
	ag = ad - F
	if ag != 0 {
		D = af
		E = ae
		ad = ag
		goto q
	}
	G = af
	ah = ae
r:
	if 4294967288 < uint32(j-i) {
		o = G
		goto b
	}
	b = G
	c = ah
s:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	g = 48
	aZ = aY ^ g
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aZ)
	ai = 1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+ai))))
	a1 = a0 ^ g
	*(*uint8)(unsafe.Add(a, uint32(b+ai))) = uint8(a1)
	aj = 2
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aj))))
	a3 = a2 ^ g
	*(*uint8)(unsafe.Add(a, uint32(b+aj))) = uint8(a3)
	ak = 3
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+ak))))
	a5 = a4 ^ g
	*(*uint8)(unsafe.Add(a, uint32(b+ak))) = uint8(a5)
	al = 4
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+al))))
	a7 = a6 ^ g
	*(*uint8)(unsafe.Add(a, uint32(b+al))) = uint8(a7)
	am = 5
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c+am))))
	a9 = a8 ^ g
	*(*uint8)(unsafe.Add(a, uint32(b+am))) = uint8(a9)
	an = 6
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c+an))))
	bb = ba ^ g
	*(*uint8)(unsafe.Add(a, uint32(b+an))) = uint8(bb)
	ao = 7
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c+ao))))
	bd = bc ^ g
	*(*uint8)(unsafe.Add(a, uint32(b+ao))) = uint8(bd)
	ap = 8
	aq = b + ap
	ar = c + ap
	if ar != i {
		b = aq
		c = ar
		goto s
	}
	o = aq
b:
	if l1 == 0 {
		x = o
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = 46
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bf)
	as = o + 1
	u = n + be
	k = u + q
	if uint32(u+4) <= uint32(k) {
		goto t
	}
	w = as
	l = u
u:
	if uint32(k) <= uint32(l) {
		p = w
		goto d
	}
	aw = (k - l) & 7
	if aw == 0 {
		goto v
	}
	I = w
	J = l
	ax = aw
w:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	bi = bh ^ 48
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(bi)
	K = 1
	ay = J + K
	az = I + K
	aA = ax - K
	if aA != 0 {
		I = az
		J = ay
		ax = aA
		goto w
	}
	L = az
	aB = ay
x:
	if 4294967288 < uint32(l-k) {
		p = L
		goto d
	}
	d = L
	e = aB
y:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	h = 48
	bk = bj ^ h
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bk)
	aC = 1
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e+aC))))
	bm = bl ^ h
	*(*uint8)(unsafe.Add(a, uint32(d+aC))) = uint8(bm)
	aD = 2
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(e+aD))))
	bo = bn ^ h
	*(*uint8)(unsafe.Add(a, uint32(d+aD))) = uint8(bo)
	aE = 3
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(e+aE))))
	bq = bp ^ h
	*(*uint8)(unsafe.Add(a, uint32(d+aE))) = uint8(bq)
	aF = 4
	br = int32(*(*uint8)(unsafe.Add(a, uint32(e+aF))))
	bs = br ^ h
	*(*uint8)(unsafe.Add(a, uint32(d+aF))) = uint8(bs)
	aG = 5
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(e+aG))))
	bu = bt ^ h
	*(*uint8)(unsafe.Add(a, uint32(d+aG))) = uint8(bu)
	aH = 6
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(e+aH))))
	bw = bv ^ h
	*(*uint8)(unsafe.Add(a, uint32(d+aH))) = uint8(bw)
	aI = 7
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(e+aI))))
	by = bx ^ h
	*(*uint8)(unsafe.Add(a, uint32(d+aI))) = uint8(by)
	aJ = 8
	aK = d + aJ
	aL = e + aJ
	if aL != k {
		d = aK
		e = aL
		goto y
	}
	p = aK
d:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l1) <= uint32(aM) {
		x = p
		goto c
	}
	N = l1 - aM
	if N != 0 {
		goto z
	}
A:
	x = N + p
c:
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x - Y
	return f
e:
	q = O
	goto f
g:
	P = 1
	aO = *(*int32)(unsafe.Add(a, _consts[5]))
	if l0 == aO {
		r = P
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(q) < uint32(Q) {
		goto B
	}
	R = Q
C:
	S = aP + R
	if S == 0 {
		r = P
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = aQ
	z = S - 1
D:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	U = base.B2i32(T == 0)
	if T != 0 {
		r = U
		goto a
	}
	V = 1
	if z != 0 {
		y = y + V
		z = z - V
		goto D
	}
	r = U
a:
	A = r ^ 1
	goto h
B:
	R = q
	goto C
i:
	W = l1 + 1
	goto j
k:
	return 0
l:
	aT = 45
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aT)
	B = f + 17
	goto m
n:
	C = B
	s = n
E:
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aV ^ 808464432
	Z = 4
	aa = s + Z
	ab = C + Z
	if uint32(s+8) <= uint32(i) {
		C = ab
		s = aa
		goto E
	}
	t = ab
	j = aa
	goto o
p:
	G = t
	ah = j
	goto r
t:
	H = as
	v = u
F:
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bg ^ 808464432
	at = 4
	au = v + at
	av = H + at
	if uint32(v+8) <= uint32(k) {
		H = av
		v = au
		goto F
	}
	w = av
	l = au
	goto u
v:
	L = w
	aB = l
	goto x
z:
	base.MemoryFill(m, p, int32(48), N)
	goto A
}
func Fn940(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, g, h, i, d, j, e, k, f, l, n, o, p, q int32
	c = m.G0
	b = c + -64
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + -16
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + -12
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	h = Fn9560(m, g, 8710544, c+-32)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 4 <= uint32(d) {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(e-2147483647) <= 2147483649 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if f == 2147483647 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	o = *(*int32)(unsafe.Add(a, uint32(d<<5)+uint32(_consts[6])))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, f, e, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
b:
	m.G0 = b - -64
	return
a:
	return
c:
	Fn9533(m, 1, 9121155, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483646
	Fn9533(m, 2, 8957879, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2147483646
	Fn9533(m, 4, 8956181, c+-48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1026(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, h, s, i, t, f, u, j, k, v, w, l, n, o, p int32
	var x, y, g, z, e, c, d, A, q, B int32
	r = m.G0
	b = r - 16
	m.G0 = b
	h = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != h {
		goto d
	}
	f = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 4 {
		goto e
	}
	k = 1
	v = Fn9548(m, f, b+12, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto f
	}
	l = k
	n = f
	o = 9
g:
	p = 0
	Fn9525(m, o, l, p, p, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	if uint32(g) <= 101 {
		goto h
	}
	e = 8589576
i:
	if e != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = y
	goto c
d:
	i = 1
	Fn9524(m, i, i)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		l = 0
		n = 0
		o = h
		goto g
	}
a:
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	g = j
	goto c
h:
	z = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[7])))
	e = z
	goto i
j:
	c = Fn27955(m, e)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	q = d + 16
	if c != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(c+q))) = uint8(B)
	goto b
k:
	base.MemoryCopy(m, q, e, c)
	goto l
}
func Fn1060(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, h, s, i, t, f, u, j, k, v, w, l, n, o, p int32
	var x, y, g, z, e, c, d, A, q, B int32
	r = m.G0
	b = r - 16
	m.G0 = b
	h = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != h {
		goto d
	}
	f = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 4 {
		goto e
	}
	k = 1
	v = Fn9548(m, f, b+12, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto f
	}
	l = k
	n = f
	o = 9
g:
	p = 0
	Fn9525(m, o, l, p, p, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	if uint32(g) <= 5 {
		goto h
	}
	e = 8640581
i:
	if e != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = y
	goto c
d:
	i = 1
	Fn9524(m, i, i)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		l = 0
		n = 0
		o = h
		goto g
	}
a:
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	g = j
	goto c
h:
	z = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[8])))
	e = z
	goto i
j:
	c = Fn27955(m, e)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	q = d + 16
	if c != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(c+q))) = uint8(B)
	goto b
k:
	base.MemoryCopy(m, q, e, c)
	goto l
}
func Fn1290(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, c, k, h, l, y, d, z, A, B, C, n, o, p int32
	var q, D, E, F, G, i, g, e, j, r, H, I, s, J, f, t int32
	var K, u, L, N, O, P, Q, R, v, S, T int32
	w = m.G0
	b = w - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if x == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2-16)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	h = 0
	if k == h {
		d = h
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == 0 {
		d = h
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	d = y
d:
	if d == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	A = *(*int32)(unsafe.Add(a, uint32(c)+36))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	m.T0[B].(func(*base.Module, int32, int32))(m, c, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n == 0 {
		goto b
	}
	o = l1 + 16
	p = n
g:
	q = Fn12483(m, p, 8893217, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if q != 0 {
		goto h
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	g = 0
	e = *(*int32)(unsafe.Add(a, uint32(G)+36))
	if e == g {
		f = g
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if i == j {
		goto j
	}
	if j&1 != 0 {
		goto k
	}
	r = j
l:
	if r != 0 {
		f = g
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = Fn12625(m, H, i)
	a = m.M
	if I == 0 {
		f = g
		goto c
	}
	s = 1
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if J != 0 {
		f = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	f = s
c:
	t = f
m:
	if t == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = Fn12483(m, K, 8826753, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if u == 0 {
		goto e
	}
	N = Fn1084(m, u, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto f
	}
e:
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+16))
	m.T0[Q].(func(*base.Module, int32, int32))(m, c, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v != 0 {
		p = v
		goto g
	}
b:
	m.G0 = b + 16
	return
a:
	return
n:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	goto b
f:
	goto n
h:
	E = Fn1084(m, q, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto f
	}
	goto i
j:
	t = 1
	goto m
k:
	r = 0
	goto l
}
func Fn1335(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, r, c, s, d, t, u, v, w, x, y, z, e, A, B int32
	var C, k, D, E, F, l, G, g, n, h, i, H, o, I, J, K int32
	var L, p, N, q, O, f int32
	b = 0
	if l0 == b {
		c = b
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		c = b
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	c = r
c:
	if c == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if d == 0 {
		f = b
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch t - 9 {
	case 0, 4:
		goto f
	default:
	case 2:
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = Fn1332(m, l0, d, F, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if l != 0 {
		g = l
		n = d
		h = b
		goto d
	}
	return -1
e:
	Fn1201(m, 11, 1)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return -1
	}
a:
	return 0
b:
	return f
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	o = H + 1
	if o != 0 {
		goto h
	}
i:
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	J = Fn1488(m, i, g, I, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto j
	}
	Fn12449(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if h == 0 {
		f = b
		goto b
	}
	q = b
k:
	Fn12410(m, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = q
	goto b
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = Fn1342(m, w+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+32))
	e = Fn12429(m, z, x, 8411934, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = Fn1332(m, l0, e, C, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if k != 0 {
		g = k
		n = e
		h = 1
		goto d
	}
	Fn12410(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return -1
f:
	Fn1201(m, 13, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return -1
l:
	Fn1201(m, 11, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return -1
h:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	goto i
j:
	Fn12410(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = -1
	if h != 0 {
		q = p
		goto k
	}
	f = p
	goto b
}
func Fn1343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, d, B, c, b, U, V, n, C, W, X, o, p, Y, D, q int32
	var E, g, h, Z, F, aa, ab, G, r, H, s, f, t, ac, I, ad int32
	var ae, af, ag, ah, J, i, K, ai, aj, u, v, ak, L, w, N, j int32
	var k, al, O, am, an, P, x, Q, y, l, ao, e, ap, R, aq, S int32
	var ar, as, z int32
	var A int64
	_, _, _, _ = W, ae, ai, ar
	T = m.G0
	d = T - 16
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	if l2 != 0 {
		goto i
	}
	c = B
j:
	if l1 != 0 {
		goto k
	}
	b = B
l:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if U == 0 {
		goto m
	}
n:
	n = l0 + 8
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C == 0 {
		goto o
	}
	o = C
p:
	p = *(*int32)(unsafe.Add(a, uint32(n)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	D = *(*int32)(unsafe.Add(a, uint32(p+(Y|o)<<2)))
	if D == -1 {
		goto q
	}
	q = D + p
	E = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if E == c {
		s = q
		goto d
	}
	g = q
	h = E
r:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if Z != o {
		goto b
	}
	if h == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if F != aa {
		goto b
	}
	ab = Fn27942(m, h+16, c+16, F)
	a = m.M
	if ab == 0 {
		s = g
		goto d
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if G == -1 {
		goto s
	}
	r = G + p
	H = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if H != c {
		g = r
		h = H
		goto r
	}
	s = r
d:
	f = s
e:
	if f == 0 {
		goto t
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+20))
	J = ah
	i = ag
u:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if K == 0 {
		goto v
	}
	u = K
w:
	v = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+12))
	L = *(*int32)(unsafe.Add(a, uint32(v+(ak|u)<<2)))
	if L == -1 {
		goto x
	}
	w = L + v
	N = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if N == b {
		y = w
		goto f
	}
	j = w
	k = N
y:
	al = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if al != u {
		goto c
	}
	if k == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+12))
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if O != am {
		goto c
	}
	an = Fn27942(m, k+16, b+16, O)
	a = m.M
	if an == 0 {
		y = j
		goto f
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if P == -1 {
		goto z
	}
	x = P + v
	Q = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if Q != b {
		j = x
		k = Q
		goto y
	}
	y = x
f:
	l = y
g:
	if l != 0 {
		goto A
	}
	e = Fn9459(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 18
	R = 16
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J + R
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aq != 0 {
		goto B
	}
	S = 0
C:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	ar = Fn11284(m, i, b, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	z = e
h:
	m.G0 = d + 16
	return z
i:
	c = l2
	goto j
k:
	b = l1
	goto l
m:
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if V == 0 {
		z = 0
		goto h
	}
	goto n
o:
	W = Fn11765(m, c)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = X
	goto p
q:
	f = 0
	goto e
s:
	f = 0
	goto e
t:
	t = Fn9462(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	I = 0
	Fn11252(m, t, I, 726, I)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	ae = Fn11284(m, n, c, d)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		J = c
		i = t
		goto u
	}
a:
	return 0
v:
	ai = Fn11765(m, b)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = aj
	goto w
x:
	l = 0
	goto g
z:
	l = 0
	goto g
A:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	z = ao
	goto h
B:
	S = b + R
	goto C
}
func Fn1391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, f, g, t, h, c, u, i, j, v, k, w, x, y, z, d int32
	var l, e, A, n, B, C, D, E, o, F, p, q, G, r, H, I int32
	var b int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = s - 5
	if uint32(f) <= 13 {
		goto i
	}
j:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = base.B2i32(t == 0)
k:
	if h == 0 {
		goto l
	}
m:
	Fn1201(m, 7, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	b = 0
c:
	return b
f:
	if l0 == 0 {
		goto d
	}
	if l1 == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if x != y {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if z == 9 {
		goto n
	}
	d = l0
o:
	if d == l1 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if l != 0 {
		d = l
		goto o
	}
d:
	e = 0
g:
	if e == -1 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if n == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if n == B {
		goto h
	}
	Fn1201(m, 4, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
i:
	g = 1
	if int32(base.Ui32(int32(16035))>>(uint(f)%32))&g != 0 {
		h = g
		goto k
	}
	goto j
l:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if c == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = u - 5
	if uint32(i) <= 13 {
		goto r
	}
s:
	v = *(*int32)(unsafe.Add(a, uint32(c)+32))
	k = base.B2i32(v == 0)
t:
	if k == 0 {
		goto f
	}
	goto m
r:
	j = 1
	if int32(base.Ui32(int32(16035))>>(uint(i)%32))&j != 0 {
		k = j
		goto t
	}
	goto s
a:
	return 0
n:
	e = -1
	goto g
p:
	e = -1
	goto g
q:
	Fn1201(m, 3, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
h:
	if l3 == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if D != 11 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if E != 0 {
		goto e
	}
	o = 0
	Fn8924(m, o, 2, 8391089, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q == 2 {
		goto u
	}
	r = 1
	switch p - 2 {
	case 0:
		goto v
	default:
		b = r
		goto c
	case 7, 11:
		goto w
	}
u:
	switch p - 3 {
	case 0, 2:
		b = 1
		goto c
	default:
	}
	Fn1201(m, 3, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
w:
	Fn1201(m, 3, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
v:
	if q == 1 {
		b = r
		goto c
	}
	Fn1201(m, 3, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1443(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, t, u, j, f, k, v, d, l, n, e, o, w, p, q, g int32
	var x, c, y, r, s, z, A, B, C, D, h, E, F, G, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+20)))
	if u != 1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	f = 0
	if j == f {
		d = f
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = f
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	d = v
c:
	if d == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n != 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, 4))
	if q == 0 {
		goto a
	}
	g = q
d:
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
a:
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+36))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	h = m.T0[D].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+36))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+20)))
	if G != 1 {
		i = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	i = h
f:
	return i
h:
	return 0
i:
	e = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if e == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if o != w {
		g = e
		goto d
	}
	if o == -1 {
		g = e
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p < 0 {
		goto b
	}
	i = p
	goto f
j:
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = y - 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	s = c + 16
	if r == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if A&-1008 != 0 {
		goto g
	}
	Fn11207(m, s)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto e
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	goto k
l:
	Fn11591(m, s)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto g
	}
e:
	return 0
}
func Fn1454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, p, g, h, d, i, q, b, r, j, k, s, l, f, t, c int32
	var u, n, o, v, w, x, y, z int32
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h != 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, 4))
	if l == 0 {
		goto c
	}
	f = l
e:
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = u - 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	o = c + 16
	if n == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if w&-1008 != 0 {
		goto a
	}
	Fn11207(m, o)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = -1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e - 16
	return
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if y&-1008 != 0 {
		goto b
	}
	Fn11207(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if d == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != q {
		f = d
		goto e
	}
	if i == -1 {
		f = d
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = r - 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	k = b + 16
	if j != 0 {
		goto h
	}
	Fn11591(m, k)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto b
	}
d:
	return
g:
	Fn11591(m, o)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn1493(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, o, p, h, q, i, r, s, f, j, t, c, e, u, k, b int32
	var v, w, x, y, z, A, B, C, D, E, F, l, d, n, G, H int32
	var I, J, K, L int32
	_ = C
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto f
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if p&65535 == 2 {
		goto g
	}
	h = 25533608
h:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	i = q
i:
	r = Fn1492(m, l1, l2, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	f = 0
	if l0 == f {
		c = f
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		c = f
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	c = t
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k = u + 1
	if k == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
d:
	b = Fn1486(m, e, c, l1, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	y = Fn1487(m, w, c, b, 0, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if F == 11 {
		goto k
	}
	Fn12410(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	return
f:
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	i = o
	goto i
g:
	h = 25533656
	goto h
a:
	return
j:
	Fn1555(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = Fn1488(m, B, b, c, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
k:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l != 0 {
		goto l
	}
m:
	J = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[J].(func(*base.Module, int32))(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
l:
	d = l
n:
	n = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Fn12449(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if H == 0 {
		goto o
	}
e:
	if n != 0 {
		d = n
		goto n
	}
	goto m
o:
	Fn12410(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1532(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	var r, s, t, u, v, w, x, y, z, A, B, C, D, E, F int32
	Fn11312(m, 25533904)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn11312(m, 25533856)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn11312(m, 25533956)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn11312(m, 25533760)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn11312(m, 25533808)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn11312(m, 25533612)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn11312(m, 25533660)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn11312(m, 25534808)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn11312(m, 25534856)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn11312(m, 25533708)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn11312(m, 25534004)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn11312(m, 25534056)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn11312(m, 25534116)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn11312(m, 25534164)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn11312(m, 25534212)
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn11312(m, 25534260)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn11312(m, 25534308)
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn11312(m, 25534356)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn11312(m, 25534408)
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn11312(m, 25534456)
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn11312(m, 25534520)
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn11312(m, 25534568)
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn11312(m, 25534616)
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn11312(m, 25534664)
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn11312(m, 25534712)
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn11312(m, 25534760)
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn11312(m, 25534904)
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn11312(m, 25534952)
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn11312(m, 25535156)
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn11312(m, 25535104)
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn11312(m, 25533532)
	F = m.ExcPending
	if F == 0 {
		return 0
	}
a:
	return 0
}
func Fn1996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, e, f, q, r, s, t, u, v, h, w, x, y, z, A int32
	var b, i, B, j, C, k, D, E, F, G, l, H, I, n, J, o int32
	var K, p, L, N, c int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = g - 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[13])))
	if e < q {
		b = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	if r < e {
		b = f
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15])))
	if d < s {
		b = f
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16])))
	if t < d {
		b = f
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	if u != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y+e<<2)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+d))))
	b = A
c:
	i = b
f:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = B + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j != C {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if D == k {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	switch F {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
	}
a:
	return i
d:
	return -1
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	h = 2
	w = *(*int32)(unsafe.Add(a, uint32(v+e<<(uint(h)%32))))
	x = *(*int32)(unsafe.Add(a, uint32(w+d<<(uint(h)%32))))
	i = x
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c
	goto a
g:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = E + 1
	goto b
k:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = N + 2
	goto b
j:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = K + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = p
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p < L {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 3
	c = 1
	goto b
i:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = I + 8
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = n
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n < J {
		goto a
	}
	o = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = o
	c = o
	goto b
h:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = G + 8
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = l
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l < H {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 1
	c = 4
	goto b
}
func Fn2338(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, c, L, N, O, s, g, P, h, Q, i, R, j, k, S, t int32
	var T, u, v, w, x, y, U, b, z, e, V, A, d, l, W, B int32
	var C, D, E, n, o, F, G, H, X, I, p, Y, J, f, q, Z int32
	var aa, ab, r int32
	_, _ = W, X
	K = m.G0
	c = K - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 36
	N = Fn9560(m, L, 9286855, c+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != -1 {
		goto h
	}
i:
	m.G0 = c + 48
	return
a:
	return
h:
	s = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if s == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(S) < 64 {
		u = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 64
	t = 2
	Fn8924(m, 0, t, 8518105, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = t
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	goto i
c:
	v = 32
	w = c + v
	x = *(*int32)(unsafe.Add(a, uint32(c)+36))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	U = m.G0
	b = U - v
	m.G0 = b
	z = -1
	*(*int32)(unsafe.Add(a, uint32(w))) = z
	e = Fn27809(m, 20812000, u)
	a = m.M
	if e == z {
		goto k
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[19])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x + 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	if y == d {
		J = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	l = 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	W = Fn27811(m, e, b+20, b+16, b+12, b+l)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B == l {
		p = d
		goto f
	}
	C = 0
	D = B
	E = d
l:
	n = int32(uint32(8-D)>>2) + E
	if C&1 != 0 {
		p = n
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8
	if o != 0 {
		goto m
	}
	F = 0
n:
	if o != 0 {
		goto o
	}
	G = 0
p:
	H = 8
	X = Fn27811(m, e, F, G, b+12, b+H)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if I != H {
		C = base.B2i32(o == 0)
		D = I
		E = n
		goto l
	}
	p = n
f:
	Y = *(*int32)(unsafe.Add(a, _consts[19]))
	switch Y {
	case 0, 1:
		J = p
		goto e
	default:
	case 25:
		goto q
	case 28:
		f = 5
		goto b
	}
	f = 6
b:
	Fn27813(m, e)
	a = m.M
	q = f
r:
	m.G0 = b + 32
	Z = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Fn2340(m, q, 20812000, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if q != 0 {
		r = 2
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	r = 4
	goto d
j:
	g = *(*int32)(unsafe.Add(a, _consts[20]))
	if g != 0 {
		goto s
	}
t:
	h = *(*int32)(unsafe.Add(a, _consts[21]))
	if h != 0 {
		goto u
	}
v:
	i = *(*int32)(unsafe.Add(a, _consts[22]))
	if i != 0 {
		goto w
	}
x:
	j = 9164328
g:
	k = j
y:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = k
	u = k
	goto c
s:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if P != 0 {
		k = g
		goto y
	}
	goto t
u:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if Q != 0 {
		j = h
		goto g
	}
	goto v
w:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if R != 0 {
		j = i
		goto g
	}
	goto x
k:
	V = *(*int32)(unsafe.Add(a, _consts[19]))
	if V == 28 {
		goto z
	}
	A = 1
A:
	q = A
	goto r
z:
	A = 2
	goto A
e:
	*(*int32)(unsafe.Add(a, uint32(w))) = J
	f = 0
	goto b
m:
	F = b + 20
	goto n
o:
	G = b + 16
	goto p
q:
	f = 4
	goto b
}
func Fn2392(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, j, b, k, l, n, o, g, p, q, r, c, d, s, h, t int32
	var u, i, v, w, e, x, y, z, A, B int32
	f = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn2371(m, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if n == 8 {
		goto c
	}
	g = 0
d:
	p = Fn9561(m, l, g, 8719011, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	d = c - 16
	Fn2371(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if h == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = c - 12
	x = Fn24928(m, h, w, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[24])) = z
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < A {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
b:
	m.G0 = b + 32
	return
a:
	return
c:
	g = l0 + 16
	goto d
e:
	t = *(*int32)(unsafe.Add(a, uint32(c-12)))
	*(*int32)(unsafe.Add(a, _consts[24])) = t
	Fn2379(m, d, 8894106)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	Fn11869(m, i, 8894106, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	Fn2379(m, d, 8782789)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2614(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, j, b, k, l, n, o, p, e, q, r, s, f, t, c, g int32
	var u, v, w, x, y, h, z, i, A, B int32
	d = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn2371(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 27
	if o == 8 {
		goto c
	}
	e = 0
d:
	q = Fn9561(m, n, e, 9287641, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn2371(m, f-16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if c == 0 {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if v == 1 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 24 <= uint32(h) {
		goto g
	}
	Fn22831(m, c, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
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
	g = 0
	Fn11869(m, g, 8621991, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	base.MemoryFill(m, c+4, int32(0), int32(120))
	w = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	y = x & 240
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(y)
	goto h
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if z == 8 {
		goto i
	}
	i = 2
j:
	Fn9533(m, i, 8888814, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
i:
	i = 1
	goto j
}
func Fn2628(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, l, b, n, o, p, q, g, r, s, t, h, u, e, i, v int32
	var w, x, j, y, c, d, z, k, A int32
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	Fn2371(m, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if p == 8 {
		goto c
	}
	g = 0
d:
	r = Fn9561(m, o, g, 9067766, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn2371(m, h-16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(h-8)))
	if e == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+92))
	j = m.T0[x].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = Fn27955(m, j)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	k = d + 16
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(c+k))) = uint8(A)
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
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	base.MemoryCopy(m, k, j, c)
	goto g
}
func Fn2712(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, s, b, t, e, f, u, g, d, h, i, j, v, k, l, n int32
	var o, w, p, x, y, q, r, z, A, B, C, D, E, F, G, H int32
	_ = C
	c = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	Fn2371(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(e) {
		goto f
	}
	if e == 0 {
		goto b
	}
	d = l0 + 48
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if h == 6 {
		goto g
	}
	i = 1
	if h == i {
		goto b
	}
	j = Fn9542(m, d, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if j != 0 {
		q = j
		goto c
	}
	k = 9
	l = d
	n = i
	o = 5
h:
	Fn9525(m, k, n, 0, o, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	m.G0 = b + 48
	return
a:
	return
e:
	Fn25538(m, b+8, r)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn25334(m, b+8, b+44)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn25523(m, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[24])) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 0 < F {
		goto i
	}
	Fn2697(m, l1, A, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
c:
	r = q + 16
	goto e
b:
	x = Fn2382(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	r = x
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p != 0 {
		q = p
		goto c
	}
	goto b
f:
	f = 1
	Fn9524(m, 0, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
	k = f
	l = c
	n = g
	o = g
	goto h
i:
	Fn2372(m, 0, 8585921)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto d
}
func Fn2714(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, s, b, t, e, f, u, g, d, h, i, j, v, k, l, n int32
	var o, w, p, x, y, q, r, z, A, B, C, D, E, F, G, H int32
	_ = C
	c = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	Fn2371(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(e) {
		goto f
	}
	if e == 0 {
		goto b
	}
	d = l0 + 48
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if h == 6 {
		goto g
	}
	i = 1
	if h == i {
		goto b
	}
	j = Fn9542(m, d, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if j != 0 {
		q = j
		goto c
	}
	k = 9
	l = d
	n = i
	o = 5
h:
	Fn9525(m, k, n, 0, o, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	m.G0 = b + 48
	return
a:
	return
e:
	Fn25538(m, b+8, r)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn25338(m, b+8, b+44)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn25523(m, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[24])) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 0 < F {
		goto i
	}
	Fn2697(m, l1, A, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
c:
	r = q + 16
	goto e
b:
	x = Fn2382(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	r = x
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p != 0 {
		q = p
		goto c
	}
	goto b
f:
	f = 1
	Fn9524(m, 0, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
	k = f
	l = c
	n = g
	o = g
	goto h
i:
	Fn2372(m, 0, 8585921)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto d
}
func Fn2715(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, s, b, t, e, f, u, g, d, h, i, j, v, k, l, n int32
	var o, w, p, x, y, q, r, z, A, B, C, D, E, F, G, H int32
	_ = C
	c = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	Fn2371(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(e) {
		goto f
	}
	if e == 0 {
		goto b
	}
	d = l0 + 48
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if h == 6 {
		goto g
	}
	i = 1
	if h == i {
		goto b
	}
	j = Fn9542(m, d, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if j != 0 {
		q = j
		goto c
	}
	k = 9
	l = d
	n = i
	o = 5
h:
	Fn9525(m, k, n, 0, o, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	m.G0 = b + 48
	return
a:
	return
e:
	Fn25538(m, b+8, r)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn25339(m, b+8, b+44)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn25523(m, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[24])) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 0 < F {
		goto i
	}
	Fn2697(m, l1, A, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
c:
	r = q + 16
	goto e
b:
	x = Fn2382(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	r = x
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p != 0 {
		q = p
		goto c
	}
	goto b
f:
	f = 1
	Fn9524(m, 0, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
	k = f
	l = c
	n = g
	o = g
	goto h
i:
	Fn2372(m, 0, 8585921)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto d
}
func Fn3009(m *base.Module, l0 int32) {
	a := m.M
	var l, b, d, n, o, p, q, r, s, t, u, e, v, w, x, y int32
	var f, c, z, A, B, C, D, E, F, G, g, h, H, I, i, J int32
	var K, j, L, N, k, O, P int32
	_, _ = z, D
	if l0 == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+162)))
	if l == 1 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if c != 0 {
		goto e
	}
	g = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h != 0 {
		goto g
	}
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i != 0 {
		goto i
	}
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if j != 0 {
		goto k
	}
l:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if k != 0 {
		goto m
	}
n:
	return
b:
	return
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto o
	}
	f = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	goto d
o:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d != 0 {
		goto q
	}
r:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = Fn2980(m, p, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = Fn2945(m, s, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if e != 0 {
		goto s
	}
t:
	x = Fn3532(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = x
	goto p
q:
	n = Fn2962(m, d)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		goto r
	}
a:
	return
s:
	v = Fn3532(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	goto t
e:
	z = Fn2945(m, c, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if B == 1 {
		goto u
	}
v:
	F = Fn3532(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = F
	goto f
u:
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = Fn2980(m, C, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto v
g:
	H = Fn3532(m, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H
	goto h
i:
	J = Fn3532(m, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = J
	goto j
k:
	L = Fn3532(m, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = L
	goto l
m:
	O = Fn3532(m, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = O
	goto n
}
func Fn3056(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, C, b, D, E, g, e, h, F, l, n, G, o, H, I, p int32
	var J, K, i, d, L, N, O, q, P, Q, r, s, f, t, u, R int32
	var S, v, w, j, T, k, x, U, V, y, W, X, Y, Z, aa, ab int32
	var z, ac, ad, A, ae, B int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = Fn3028(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	l = g
e:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b
	n = 8
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	o = b + n
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	p = Fn3111(m, l1, o, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if p == 0 {
		goto f
	}
	B = p
g:
	return B
a:
	return 0
c:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	return 1
d:
	h = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if h != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = b
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = F
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = b
	goto i
f:
	K = 20856832
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i+d-1))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[26]))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[26]))))
	P = *(*int32)(unsafe.Add(a, _consts[27]))
	Q = base.I32_rem_u_s(N*(q*q)+d, P)
	r = Q << 4
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[28])))
	if s == 0 {
		goto b
	}
	f = r + 20856848
	t = s
j:
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d == u {
		goto k
	}
	if uint32(d) < uint32(u) {
		goto b
	}
l:
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	v = S << 4
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[29])))
	if w != 0 {
		f = K + v
		t = w
		goto j
	}
b:
	j = 0
m:
	if j != 0 {
		goto n
	}
	k = 0
o:
	if k == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(y-1) <= 11 {
		goto q
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	Fn3067(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	B = A
	goto g
k:
	R = Fn3001(m, t, i, d)
	a = m.M
	if R == 0 {
		goto l
	}
	j = f
	goto m
n:
	T = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = T
	goto o
p:
	x = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = x
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(U)+51)) = uint8(V)
	return x
q:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = Fn3008(m, W, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		z = 12
		*(*int32)(unsafe.Add(a, uint32(l0)+164)) = z
		ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		ad = 1
		*(*uint8)(unsafe.Add(a, uint32(ac)+51)) = uint8(ad)
		return z
	}
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	return ab
}
func Fn3116(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, n, o, b, p, q, r, s, g, t, d, h, u, v, i int32
	var j, w, e, k, x, y, f, z, A, B, C, D, E, F, G, H int32
	var I, J, K int32
	_ = x
	if l0 == 0 {
		goto e
	}
	c = l0
f:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	switch n - 1 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 8:
		goto k
	case 9:
		goto l
	}
	J = Fn3141(m, c, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return J
e:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = l
	goto f
l:
	H = Fn3131(m, c, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return H
k:
	F = Fn3134(m, c, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return F
j:
	D = Fn3128(m, c, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return D
i:
	B = Fn3147(m, c, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return B
h:
	z = Fn3149(m, c, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return z
g:
	o = *(*int32)(unsafe.Add(a, uint32(c)+84))
	b = Fn2982(m, o, 92)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	r = Fn3142(m, b, l1, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if g == 0 {
		f = b
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = g
m:
	h = Fn3119(m, t, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	Fn3137(m, b, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if i != 0 {
		d = i
		goto m
	}
	f = b
d:
	return f
b:
	f = 0
	goto d
a:
	return 0
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn3143(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	e = j
n:
	k = *(*int32)(unsafe.Add(a, uint32(e)+68))
	x = Fn3122(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if k != 0 {
		e = k
		goto n
	}
	goto b
	goto b
}
func Fn3428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, f, l, n, o, b, c, g, h, d, p, i, e, q, j, r int32
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+116)) = uint8(k)
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	l = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[30])))
	if l != 255 {
		goto a
	}
	if f == 35 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	return l1
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 21043582
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2579
	n = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = n + (o ^ -1)
	return l1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = b + (c ^ -1)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(g) < uint32(b+1) {
		goto d
	}
	e = b
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2580
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e + j
	return l1 + j
d:
	h = g - c + 4097
	d = Fn3530(m, c, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d + h
	i = d + (b - c)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i
	e = i
	goto e
f:
	return 0
}
func Fn3448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, h, i, c, q, r, B, C, D, j, s, t, b, E, F, G int32
	var d, k, u, l, v, w, H, x, y, I, e, J, z, n, o, A int32
	var f, K, g, L, N, O, P int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = l2 - l1
	if h != 0 {
		goto c
	}
d:
	t = p + h
e:
	b = t
f:
	if b == 0 {
		goto g
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if G == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	return l2
c:
	i = l1
	c = p
	q = h
i:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if r == 0 {
		t = c
		goto e
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[26]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[26]))))
	if B != D {
		goto j
	}
	j = 1
	s = q - j
	if s != 0 {
		i = i + j
		c = c + j
		q = s
		goto i
	}
	goto d
j:
	b = 0
	goto f
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, E, l1, 18)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 2577
		return l1
	}
b:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
h:
	d = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if k == d {
		e = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)+16))
	l = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l == 1 {
		goto l
	}
	w = 0
m:
	if w == 0 {
		goto n
	}
	y = v
o:
	I = *(*int32)(unsafe.Add(a, uint32(y)+12))
	e = I
a:
	if e&-3 != 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(z) < uint32(n+6) {
		goto q
	}
	g = n
r:
	L = int32(*(*uint16)(unsafe.Add(a, _consts[31])))
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(L)
	N = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = g + 6
	O = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, O, l1, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2577
	return l1
l:
	w = v
	goto m
n:
	if l == 0 {
		e = d
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	x = *(*int32)(unsafe.Add(a, uint32(H+l<<2-4)))
	if x == 0 {
		e = d
		goto a
	}
	y = x
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2599
	J = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	return l1 + (b - J)
q:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	A = z - o + 4102
	f = Fn3530(m, o, A)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = f
	if f == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = f + A
	g = f + (n - o)
	goto r
}
func Fn3454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, f, l, n, o, b, c, g, h, d, p, i, e, q, j, r int32
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+116)) = uint8(k)
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	l = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[30])))
	if l != 255 {
		goto a
	}
	if f == 35 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	return l1
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 21043582
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2579
	n = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = n + (o ^ -1)
	return l1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = b + (c ^ -1)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(g) < uint32(b+1) {
		goto d
	}
	e = b
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2580
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e + j
	return l1 + j
d:
	h = g - c + 4097
	d = Fn3530(m, c, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d + h
	i = d + (b - c)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i
	e = i
	goto e
f:
	return 0
}
func Fn3640(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, h, i, y, d, z, A, j, k, B, e, f, l, n, o, C int32
	var p, q, r, s, t, u, v, D, E, c, g, F, G, H, I, w int32
	var J, K, x int32
	b = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-3) <= 4294967293 {
		goto d
	}
	d = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto e
	}
	j = 1
	k = Fn9542(m, d, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if k != 0 {
		e = k
		goto c
	}
	p = d
	q = j
	r = 4
f:
	s = 9
	t = p
	u = r
	v = q
g:
	Fn9525(m, s, v, 0, u, t)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
b:
	g = Fn3616(m, c, 2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if g != 0 {
		goto h
	}
i:
	return
j:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	c = E
	goto b
d:
	i = 1
	Fn9524(m, i, 2)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		s = i
		t = b
		u = b
		v = b
		goto g
	}
a:
	return
c:
	if h == 1 {
		c = b
		goto b
	}
	f = l0 - -64
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if l == 6 {
		goto j
	}
	if l == 1 {
		c = b
		goto b
	}
	n = 2
	o = Fn9542(m, f, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if o != 0 {
		c = o
		goto b
	}
	p = f
	q = n
	r = 5
	goto f
e:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	e = A
	goto c
h:
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = *(*int32)(unsafe.Add(a, _consts[33]))
	I = *(*int32)(unsafe.Add(a, _consts[34]))
	w = Fn3691(m, 0, e+16, G, g, g, H, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	K = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if K&64 != 0 {
		goto k
	}
	x = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	goto i
k:
	x = 6
	goto l
}
func Fn3641(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, h, i, y, d, z, A, j, k, B, e, f, l, n, o, C int32
	var p, q, r, s, t, u, v, D, E, c, g, F, G, H, I, w int32
	var J, K, x int32
	b = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-3) <= 4294967293 {
		goto d
	}
	d = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto e
	}
	j = 1
	k = Fn9542(m, d, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if k != 0 {
		e = k
		goto c
	}
	p = d
	q = j
	r = 4
f:
	s = 9
	t = p
	u = r
	v = q
g:
	Fn9525(m, s, v, 0, u, t)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
b:
	g = Fn3616(m, c, 2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if g != 0 {
		goto h
	}
i:
	return
j:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	c = E
	goto b
d:
	i = 1
	Fn9524(m, i, 2)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		s = i
		t = b
		u = b
		v = b
		goto g
	}
a:
	return
c:
	if h == 1 {
		c = b
		goto b
	}
	f = l0 - -64
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if l == 6 {
		goto j
	}
	if l == 1 {
		c = b
		goto b
	}
	n = 2
	o = Fn9542(m, f, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if o != 0 {
		c = o
		goto b
	}
	p = f
	q = n
	r = 5
	goto f
e:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	e = A
	goto c
h:
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = *(*int32)(unsafe.Add(a, _consts[33]))
	I = *(*int32)(unsafe.Add(a, _consts[34]))
	w = Fn3691(m, 1, e+16, G, g, g, H, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	K = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if K&64 != 0 {
		goto k
	}
	x = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	goto i
k:
	x = 6
	goto l
}
func Fn3651(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, h, e, r, s, i, j, g, k, c, d, t, l int32
	var u, v, w, n, f, x int32
	_ = v
	o = m.G0
	b = o - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[35]))
	if h == 0 {
		goto c
	}
	f = h
d:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
e:
	m.G0 = b + 16
	return
b:
	Fn9523(m)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto e
	}
a:
	return
c:
	e = Fn9462(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn11252(m, e, 80, 2652, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[36]))
	if i != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, _consts[35])) = e
	f = e
	goto d
f:
	j = i
	g = 25486388
h:
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = Fn27955(m, k)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	l = d + 16
	if c != 0 {
		goto i
	}
j:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(c+l))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	v = Fn11300(m, e, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n != 0 {
		j = n
		g = g + 4
		goto h
	}
	goto g
i:
	base.MemoryCopy(m, l, k, c)
	goto j
}
func Fn3997(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, f, n, o, p, c, d, q, r, s, t, u int32
	var v, w, e, g, x, y, z, A, B, C, D, h, E, F int32
	_ = z
	i = m.G0
	b = i - 48
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if k == 8 {
		goto c
	}
	f = 0
d:
	n = Fn9561(m, j, f, 9067766, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	d = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(t) <= 1 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+48))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, g, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	Fn4111(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	h = D - 8
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn9438(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 48
	return
c:
	f = l0 + 16
	goto d
a:
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	Fn11869(m, 0, 8914978, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4042(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, i, j, k, f, l, n, o, d, e, p, q, r, s, t int32
	var u, v, w, g, x, y, z, h, A, B, C int32
	c = m.G0
	b = c + -64
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if j == 8 {
		goto c
	}
	f = 0
d:
	l = Fn9561(m, i, f, 9067766, c+-16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(s) <= 1 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	if g == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(h)+856))
	B = *(*int32)(unsafe.Add(a, uint32(A)+84))
	m.T0[B].(func(*base.Module, int32, int32))(m, h, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
c:
	f = l0 + 16
	goto d
a:
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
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
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	Fn11869(m, 0, 8893983, c+-48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	Fn11869(m, 0, 8893983, c+-32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4290(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, r, s, d, j, e, c, t, k, l, n, u, v, w, b, x int32
	var y, z, f, o, A, g, p, h, B, C, q, D, E int32
	_, _ = x, y
	i = *(*int32)(unsafe.Add(a, _consts[39]))
	if i != 0 {
		goto d
	}
e:
	Fn11312(m, 25544080)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	g = *(*int32)(unsafe.Add(a, _consts[40]))
	if g == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[40])) = D
	Fn9438(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto f
d:
	r = *(*int32)(unsafe.Add(a, _consts[41]))
	s = *(*int32)(unsafe.Add(a, _consts[42]))
	d = 0
	j = i
	e = r
	c = s
h:
	if e&4 != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = d
	l = t
	n = c + 24
j:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch u {
	case 0:
		f = e
		goto b
	default:
	case 4:
		goto k
	}
l:
	w = m.G0
	b = w - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	x = Fn12079(m, b+140)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 134217732
	y = Fn12078(m, l, b+136, b)
	a = m.M
	m.G0 = b + 272
	z = *(*int32)(unsafe.Add(a, _consts[41]))
	f = z
b:
	o = j - 1
	if o != 0 {
		d = k
		j = o
		e = f
		c = n
		goto h
	}
	goto e
i:
	k = d + 1
	l = d
	n = c + 16
	goto j
k:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v == 0 {
		f = e
		goto b
	}
	goto l
a:
	return 0
g:
	p = *(*int32)(unsafe.Add(a, _consts[43]))
	if p != 0 {
		goto m
	}
c:
	return 0
m:
	h = p
n:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, _consts[43])) = B
	Fn9438(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[43]))
	if q != 0 {
		h = q
		goto n
	}
	goto c
	goto c
}
func Fn4324(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, c, o, p, q, r, s int32
	var t, u, v, w, x, y, z, d, A, B, C int32
	_ = g
	e = m.G0
	b = e - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[44]))
	g = Fn9569(m, b+16, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn11253(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	Fn9592(m, b+32, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn9586(m, b+32, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn9592(m, b+32, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	c = Fn11845(m, 0, 8568943, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[44]))
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9645(m, p, q, 8638936, 9, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[44]))
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9649(m, s, t, 8866045, 4, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[44]))
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9650(m, v, w, 8848424, 7, c)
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
	d = z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	Fn11796(m, b+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn10004(m, b+16)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn4526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, n, f, h, i, o, p, q, j, r, s, k, t, g, u, v int32
	var w, x, b, c, y, l, z, A, d int32
	_, _ = r, w
	e = 0
	n = m.G0
	f = n - 16
	m.G0 = f
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 1073741822 < uint32(h) {
		d = e
		goto b
	}
	i = l1 + 16
	o = Fn27955(m, i)
	a = m.M
	if o != h {
		goto c
	}
	g = Fn9488(m, 2, h, 3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	w = Fn19882(m, v<<1+3, g, 9265299, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = Fn27955(m, g)
	a = m.M
	c = Fn9485(m, b&-8+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	l = c + 16
	if b != 0 {
		goto d
	}
e:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l+b))) = uint8(z)
	Fn9438(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = c
b:
	m.G0 = f + 16
	return d
c:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	switch p - 1 {
	case 0:
	case 1:
		goto f
	default:
		d = e
		goto b
	}
	k = 0
	Fn8924(m, k, 2, 8540446, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = e
	goto b
f:
	q = *(*int32)(unsafe.Add(a, _consts[44]))
	j = 0
	r = Fn10001(m, q, j, 8540446, j)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		d = e
		goto b
	}
a:
	return 0
d:
	base.MemoryCopy(m, l, g, b)
	goto e
}
func Fn4561(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	_, _ = i, n
	c = m.G0
	a = c - 368
	m.G0 = a
	Fn7596(m)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+100)) = 8928772
	*(*int32)(unsafe.Add(b, uint32(a)+96)) = 8447543
	Fn7598(m, 2, a+96)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+84)) = 25545168
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = 8671057
	Fn7598(m, 2, a+80)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = 8928772
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = 8446646
	Fn7598(m, 2, a - -64)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[45]))
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = h
	i = Fn9111(m, a+112, 256, 8961680, a+48)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 8533686
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = a + 112
	Fn7598(m, 2, a+32)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, _consts[46]))
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l
	n = Fn9111(m, a+112, 256, 8961680, a+16)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = 8533710
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 112
	Fn7598(m, 2, a)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn7599(m)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn9028(m, l0)
	b = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = a + 368
		return
	}
a:
	return
}
func Fn4606(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, p, b, q, g, j, k, c, r, s, t, h, d, e, u, v int32
	var w, x, y, z, f, A, l, B, C, D, n, E, F, G, o int32
	_ = F
	i = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	if l0 == i {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = q
e:
	if 0 < g {
		goto f
	}
g:
	m.G0 = b + 16
	return
d:
	g = 0
	goto e
f:
	j = l2 & 2
	k = l2 & 1
	c = i
h:
	r = Fn11253(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if l0 == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = t
j:
	if h != 0 {
		goto k
	}
l:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = Fn11302(m, E, c, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = c + 1
	if o != g {
		c = o
		goto h
	}
	goto g
a:
	return
i:
	h = 0
	goto j
k:
	d = 0
m:
	e = Fn27114(m, l0, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn27123(m, l0, c, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto n
	}
	f = Fn27121(m, l0, c, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	l = Fn27955(m, f)
	a = m.M
	if k != 0 {
		goto o
	}
c:
	if j == 0 {
		goto b
	}
	Fn9593(m, b, f, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	n = d + 1
	if h != n {
		d = n
		goto m
	}
	goto l
n:
	if k != 0 {
		goto p
	}
q:
	if j == 0 {
		goto b
	}
	Fn9587(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
p:
	x = Fn27955(m, e)
	a = m.M
	Fn9573(m, b, e, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto q
o:
	B = Fn27955(m, e)
	a = m.M
	Fn9578(m, b, e, B, f, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4642(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, ah, p, L, ai, N, aj, A, ak, al, O, P, am, Q, R, S int32
	var T, an, B, c, d, q, ao, ap, C, U, V, f, W, X, D, b int32
	var r, Y, g, Z, E, aa, aq, h, s, ar, t, F, u, ab, v, i int32
	var e, j, G, ac, H, ad, ae, I, J, k, l, w, x, af, y, z int32
	var n, o, as, ag, at, au int32
	K = 0
	ah = m.G0
	p = ah - 16
	m.G0 = p
	L = 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ai != L {
		goto j
	}
	A = l0 + 48
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ak == 6 {
		goto k
	}
	O = 1
	P = Fn9542(m, A, O)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if P != 0 {
		B = P
		goto e
	}
	Q = A
	R = 9
	S = O
	T = 4
l:
	Fn9525(m, R, S, 0, T, Q)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
m:
	m.G0 = p + 16
	return
n:
	Fn11865(m, 1, 8397355, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = B + 16
	d = 0
	if c == d {
		y = d
		goto b
	}
	q = Fn27955(m, c)
	a = m.M
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ao != 92 {
		goto f
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ap != 120 {
		goto f
	}
	C = 1
	U = int32(uint32(q-2) >> (uint(C) % 32))
	if uint32(U) <= uint32(C) {
		goto o
	}
	V = U
p:
	f = Fn27977(m, V)
	a = m.M
	if f == 0 {
		y = d
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if W != 0 {
		goto q
	}
	ab = f
r:
	w = ab - f
	x = f
g:
	af = Fn27980(m, x, w+1)
	a = m.M
	if af == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p+12))) = w
	y = af
b:
	z = y
t:
	if z == 0 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(p)+12))
	o = Fn9485(m, n&-8+24)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	ag = o + 16
	if n != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(n+ag))) = uint8(at)
	Fn27978(m, z)
	a = m.M
	goto m
j:
	N = 1
	Fn9524(m, N, N)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		Q = K
		R = L
		S = K
		T = 0
		goto l
	}
a:
	return
k:
	al = *(*int32)(unsafe.Add(a, uint32(A)))
	B = al
	goto e
f:
	v = Fn27977(m, q+1)
	a = m.M
	if v == 0 {
		y = d
		goto b
	}
	if q == 0 {
		w = d
		x = v
		goto g
	}
	i = d
	e = d
w:
	j = i + 1
	G = c + i
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ac != 92 {
		I = ac
		J = j
		goto h
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c+j))))
	if H == 92 {
		goto x
	}
	if H&252 != 48 {
		goto y
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(G+2))))
	if ad&248 != 48 {
		goto z
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(G+3))))
	if ae&248 != 48 {
		goto A
	}
	I = H<<6 + ad<<3 + ae + 80
	J = i + 4
h:
	*(*uint8)(unsafe.Add(a, uint32(e+v))) = uint8(I)
	k = J
	l = e + 1
c:
	if uint32(k) < uint32(q) {
		i = k
		e = l
		goto w
	}
	w = l
	x = v
	goto g
o:
	V = C
	goto p
q:
	X = W
	D = B + 18
	b = f
B:
	r = D + 1
	Y = X & 255
	if 126 < uint32(Y) {
		goto C
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if g == 0 {
		goto D
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[47]))))
	if Z == 255 {
		goto E
	}
	E = D + 2
	if 126 < uint32(g) {
		h = E
		s = b
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[47]))))
	if aa == 255 {
		h = E
		s = b
		goto d
	}
	aq = aa | Z<<4
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aq)
	h = E
	s = b + 1
d:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	t = ar
	F = h
	u = s
i:
	if t&255 != 0 {
		X = t
		D = F
		b = u
		goto B
	}
	ab = u
	goto r
C:
	h = r
	s = b
	goto d
D:
	t = g
	F = r
	u = b
	goto i
E:
	t = g
	F = r
	u = b
	goto i
x:
	I = 92
	J = i + 2
	goto h
y:
	k = j
	l = e
	goto c
z:
	k = j
	l = e
	goto c
A:
	k = j
	l = e
	goto c
s:
	Fn27978(m, x)
	a = m.M
	z = 0
	goto t
u:
	base.MemoryCopy(m, ag, z, n)
	goto v
}
func Fn4662(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, o, y, c, z, d, b, A, i, e, B, p, C, j, k, q int32
	var r, s, f, t, g, u, D, l, v, w, E, F, n, G, H, I int32
	var h, J, K, L, N int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[48]))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 8 {
		goto e
	}
	n = b
f:
	if n == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9525(m, 3, 1, H+16, 0, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
d:
	o = 1
	Fn9524(m, o, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return
	}
a:
	return
h:
	h = Fn9228(m, 22766752, v, 0, 8622652)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if h != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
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
	l = D
c:
	v = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if v != 0 {
		goto h
	}
	w = 0
	Fn11869(m, w, 8915501, w)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
m:
	F = *(*int32)(unsafe.Add(a, _consts[48]))
	n = F
	goto f
j:
	p = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if p == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+288))
	j = C
	k = p - 1
o:
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	r = base.B2i32(q == b)
	if q == b {
		g = r
		goto b
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto o
	}
	g = r
	goto b
n:
	u = 0
	goto l
g:
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
i:
	K = *(*int32)(unsafe.Add(a, uint32(h)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	L = int32(*(*uint16)(unsafe.Add(a, uint32(h)+64)))
	N = L | 16
	*(*uint16)(unsafe.Add(a, uint32(h)+64)) = uint16(N)
	return
}
func Fn4824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, d, c, e, k, f, l, n, o, p, g, q, r, s, t, h int32
	var b, i, u int32
	var v int64
	j = m.G0
	d = j - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c != 0 {
		goto c
	}
d:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if n != 0 {
		goto e
	}
f:
	if l2 != 0 {
		goto g
	}
h:
	m.G0 = d + 16
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e&64 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	f = k - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto b
	}
	if e&128 != 0 {
		goto i
	}
	Fn9438(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	goto d
i:
	Fn27978(m, c)
	a = m.M
	goto b
a:
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = v
	Fn11796(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto f
g:
	g = l2&-8 + 24
	if l3 != 0 {
		goto j
	}
	s = Fn9485(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 22
	b = s
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	i = b + 16
	if l2 != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = b
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+i))) = uint8(u)
	goto h
j:
	q = Fn9436(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 150
	b = q
	goto k
l:
	base.MemoryCopy(m, i, l0, l2)
	goto m
}
func Fn4937(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, p, q, c, r, d, e, s, h, t, u int32
	var v, w, x, y, i, f, z, g int32
	_, _, _, _ = l, p, u, x
	j = m.G0
	b = j - 144
	m.G0 = b
	if l0 == l1 {
		goto e
	}
	k = Fn27721(m, b+12, 4)
	a = m.M
	if k != 0 {
		goto f
	}
	c = l1 - l0
	if c == -1 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = c + 1
	if e&c == 0 {
		f = d
		goto b
	}
	s = base.I32_rem_u_s(int32(-1), e)
	h = -2 - s
	if uint32(d) <= uint32(h) {
		f = d
		goto b
	}
h:
	t = Fn27721(m, b+12, 4)
	a = m.M
	if t != 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(h) < uint32(i) {
		goto h
	}
	f = i
b:
	z = base.I32_rem_u_s(f, e)
	*(*int32)(unsafe.Add(a, uint32(l2))) = z + l0
c:
	g = 0
d:
	m.G0 = b + 144
	return g
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0
	goto c
f:
	l = Fn9111(m, b+16, 128, 9229879, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[49]))
	p = Fn9980(m, o, b+16, 0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		g = -1
		goto d
	}
a:
	return 0
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	goto c
i:
	u = Fn9111(m, b+16, 128, 9229879, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[49]))
	x = Fn9980(m, w, b+16, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = -1
	goto d
}
func Fn5246(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, f, b, n, o, p, g, q, r, h, s, t, e, u, v, w int32
	var i, c, d, x, j, y, k int32
	l = m.G0
	f = 16
	b = l - f
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[50]))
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
		goto b
	}
	if q == -1 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if s != 8 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(t-8)))
	if e == 0 {
		goto a
	}
	u = Fn5545(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u < 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if w <= 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = Fn9485(m, c&-8+24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(y)
	k = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	m.G0 = b + 16
	return
a:
	k = 2
	goto g
c:
	g = l0 + f
	goto d
b:
	return
e:
	base.MemoryCopy(m, j, i+16, c)
	goto f
}
func Fn5315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, b, w, g, x, d, y, z, h, i, A, e, f, B, j int32
	var k, C, D, l, n, o, p, q, r, s, E, F, t, G, H, I int32
	var u int32
	c = 0
	v = m.G0
	b = v - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 2 {
		goto d
	}
	d = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 6 {
		goto e
	}
	h = 1
	i = Fn9542(m, d, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if i != 0 {
		e = i
		goto b
	}
	l = d
	n = h
	o = 4
f:
	p = l
	q = o
	r = n
	s = 9
g:
	Fn9525(m, s, r, 0, q, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	u = -1
h:
	m.G0 = b + 16
	return u
c:
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 16
	H = Fn5471(m, l1, l5, l3, l2, 8712413, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = H
	u = 0
	goto h
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = F
	goto c
d:
	g = 2
	Fn9524(m, g, g)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		p = c
		q = c
		r = c
		s = 1
		goto g
	}
a:
	return 0
b:
	f = l0 - -64
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if B == 4 {
		goto j
	}
	k = 2
	C = Fn9548(m, f, b+12, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto i
	}
	l = f
	n = k
	o = 0
	goto f
e:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	e = z
	goto b
j:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	t = j
	goto c
}
func Fn5530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, h, i, d, j, k, l, n, o, p, q, e, r, f, s int32
	var t, u, v, w, x, y, z, A, c int32
	var B int64
	_ = z
	g = m.G0
	b = g - 32
	m.G0 = b
	h = Fn5456(m, l2, b+12)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if 0 <= h {
		goto d
	}
e:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if j == 0 {
		goto f
	}
	Fn9588(m, l3, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = -1
b:
	m.G0 = b + 32
	return c
g:
	l = Fn11256(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	o = Fn5529(m, l2, b+16, base.I64_extend_i32_u(d))
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto h
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if w == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	z = Fn11301(m, y, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
j:
	c = 0
	goto b
a:
	return 0
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < d {
		goto g
	}
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	c = -1
	goto b
h:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if q == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	f = r - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11795(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if u == 0 {
		goto k
	}
	Fn9588(m, l3, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = -1
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	c = -1
	goto b
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	B = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = B
	goto j
}
func Fn5552(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, d, n, o, p, q, b, e, r, s, f, c, t, g, h, i int32
	var u, j, v, k, w int32
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l == 6 {
		goto d
	}
	p = Fn11646(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = p
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if e == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = r + s
	c = Fn9485(m, f&-8+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	g = c + 16
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if h != 0 {
		goto f
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i != 0 {
		goto h
	}
i:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(f+g))) = uint8(u)
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j&64 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	k = v - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto c
	}
	if j&128 != 0 {
		goto j
	}
	Fn9438(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	return c
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if n&64 != 0 {
		b = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	b = d
	goto b
a:
	return 0
e:
	return b
f:
	base.MemoryCopy(m, g, e+16, h)
	goto g
h:
	base.MemoryCopy(m, g+h, b+16, i)
	goto i
j:
	Fn27978(m, b)
	a = m.M
	return c
}
func Fn5656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, e, Z, l, g, aS, aa, x, aT, y, z, aU, ab, A, aV, B int32
	var C, aW, ac, p, ad, aX, ae, af, aY, h, ag, aZ, a0, a1, a2, a3 int32
	var a4, ah, a5, ai, a6, a7, a8, f, b, D, q, a9, aj, i, ak, c int32
	var ba, al, am, r, an, E, F, bb, bc, ao, s, ap, bd, G, aq, ar int32
	var as, at, H, be, au, bf, av, t, aw, I, J, bg, bh, ax, u, ay int32
	var bi, K, az, aA, aB, aC, L, bj, aD, bk, aE, aF, N, aG, O, P int32
	var bl, aH, v, aI, aJ, Q, bm, bn, R, aK, aL, S, bo, aM, bp, d int32
	var bq, n, o, j, br, aN, bs, T, U, bt, aO, bu, V, W, bv, aP int32
	var w, aQ, k, X, bw, bx, by, bz, bA, bB, Y int32
	_, _ = a3, bx
	aR = m.G0
	e = aR - 16
	m.G0 = e
	Z = e + 12
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = aS & 4
	if aa != 0 {
		goto k
	}
	A = 3
	if uint32(l) <= uint32(g) {
		h = A
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = g
	C = aV + g*24 + 8
l:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aW != 0 {
		p = B
		ad = A
		goto f
	}
	ac = B + 1
	if l != ac {
		B = ac
		C = C + 24
		goto l
	}
	h = A
b:
	ag = h
m:
	switch ag - 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[51]))
	a3 = Fn9980(m, a2, 8591496, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto c
	}
	Y = -1
g:
	m.G0 = e + 16
	return Y
h:
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = ai
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a7 = Fn5473(m, a6, l3+24, l3+28)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = a7
	f = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	b = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	D = 0
	if b <= D {
		i = D
		goto i
	}
	q = D
p:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f+q))))
	if a9 == 123 {
		i = q
		goto i
	}
	aj = q + 1
	if b != aj {
		q = aj
		goto p
	}
q:
	if b <= 0 {
		goto r
	}
	am = 0
	if b != 1 {
		goto s
	}
	at = f
	H = am
t:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	au = 8
	bf = int32(*(*uint16)(unsafe.Add(a, uint32((be^int32(uint32(H&65280)>>(uint(au)%32)))<<1)+uint32(_consts[52]))))
	d = bf ^ H<<(uint(au)%32)
a:
	bq = d & 16383
	*(*uint16)(unsafe.Add(a, uint32(l3)+36)) = uint16(bq)
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = br & 4
	if aN != 0 {
		goto u
	}
	if uint32(o) <= uint32(j) {
		k = n
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = j
	W = bu + j*24 + 8
v:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bv != 0 {
		w = V
		goto j
	}
	aP = V + 1
	if o != aP {
		V = aP
		W = W + 24
		goto v
	}
	k = n
d:
	X = k
w:
	if X == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	bA = Fn5472(m, bz, X, l3+40, l3+44)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+48)) = bA
	Y = 0
	goto g
n:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = a5
	ai = ah + 16
	goto h
o:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	a0 = Fn9111(m, l3, 22, 8889303, e)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = a0
	ai = l3
	goto h
f:
	if uint32(l) <= uint32(p) {
		h = ad
		goto b
	}
	if aa != 0 {
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = aX + p*24
	af = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if af != 0 {
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aY
A:
	h = 2
	goto b
k:
	x = 3
	if uint32(l) <= uint32(g) {
		h = x
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	y = g
	z = aT + g<<4 + 8
B:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aU != 0 {
		p = y
		ad = x
		goto f
	}
	ab = y + 1
	if l != ab {
		y = ab
		z = z + 16
		goto B
	}
	h = x
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(Z))) = p
	goto A
z:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = af
	ag = 1
	goto m
c:
	return 0
C:
	if c <= 0 {
		goto D
	}
	aE = f + i
	aF = 0
	if c != 1 {
		goto E
	}
	aL = aE
	S = aF
F:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+1)))
	aM = 8
	bp = int32(*(*uint16)(unsafe.Add(a, uint32((bo^int32(uint32(S&65280)>>(uint(aM)%32)))<<1)+uint32(_consts[52]))))
	d = bp ^ S<<(uint(aM)%32)
	goto a
e:
	if b <= 0 {
		goto G
	}
	av = 0
	if b != 1 {
		goto H
	}
	aC = f
	L = av
I:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	aD = 8
	bk = int32(*(*uint16)(unsafe.Add(a, uint32((bj^int32(uint32(L&65280)>>(uint(aD)%32)))<<1)+uint32(_consts[52]))))
	d = bk ^ L<<(uint(aD)%32)
	goto a
J:
	if i^-1+b == c {
		goto e
	}
	if c != 0 {
		goto C
	}
	goto e
i:
	if b == i {
		goto q
	}
	ak = i + 1
	if b <= ak {
		goto e
	}
	c = 0
K:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c+(f+ak)))))
	if ba == 125 {
		goto J
	}
	al = c + 1
	if i^-1+b != al {
		c = al
		goto K
	}
	goto e
r:
	d = 0
	goto a
s:
	r = f
	an = b & 2147483646
	E = am
L:
	F = 1
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(r+F))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ao = 65280
	s = 8
	ap = int32(*(*uint16)(unsafe.Add(a, uint32((bc^int32(uint32(E&ao)>>(uint(s)%32)))<<(uint(F)%32))+uint32(_consts[52]))))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32((bb^int32(uint32((ap^E<<(uint(s)%32))&ao)>>(uint(s)%32)))<<(uint(F)%32))+uint32(_consts[52]))))
	G = bd ^ ap<<(uint(s)%32)
	aq = 2
	ar = r + aq
	as = an - aq
	if as != 0 {
		r = ar
		an = as
		E = G
		goto L
	}
	if b&1 == 0 {
		d = G
		goto a
	}
	at = ar
	H = G
	goto t
G:
	d = 0
	goto a
H:
	t = f
	aw = b & 2147483646
	I = av
M:
	J = 1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(t+J))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ax = 65280
	u = 8
	ay = int32(*(*uint16)(unsafe.Add(a, uint32((bh^int32(uint32(I&ax)>>(uint(u)%32)))<<(uint(J)%32))+uint32(_consts[52]))))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32((bg^int32(uint32((ay^I<<(uint(u)%32))&ax)>>(uint(u)%32)))<<(uint(J)%32))+uint32(_consts[52]))))
	K = bi ^ ay<<(uint(u)%32)
	az = 2
	aA = t + az
	aB = aw - az
	if aB != 0 {
		t = aA
		aw = aB
		I = K
		goto M
	}
	if b&1 == 0 {
		d = K
		goto a
	}
	aC = aA
	L = K
	goto I
D:
	d = 0
	goto a
E:
	N = aE
	aG = c & 2147483646
	O = aF
N:
	P = 1
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(N+P))))
	aH = 65280
	v = 8
	aI = int32(*(*uint16)(unsafe.Add(a, uint32((bl^int32(uint32(O&aH)>>(uint(v)%32)))<<(uint(P)%32))+uint32(_consts[52]))))
	aJ = 2
	Q = N + aJ
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bn = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((aI^O<<(uint(v)%32))&aH)>>(uint(v)%32))^bm)<<(uint(P)%32))+uint32(_consts[52]))))
	R = bn ^ aI<<(uint(v)%32)
	aK = aG - aJ
	if aK != 0 {
		N = Q
		aG = aK
		O = R
		goto N
	}
	if c&1 == 0 {
		d = R
		goto a
	}
	aL = Q
	S = R
	goto F
j:
	if uint32(o) <= uint32(w) {
		k = n
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aN != 0 {
		goto O
	}
	k = aQ + w*24
	goto d
u:
	if uint32(o) <= uint32(j) {
		k = n
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = j
	U = bs + j<<4 + 8
P:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bt != 0 {
		w = T
		goto j
	}
	aO = T + 1
	if o != aO {
		T = aO
		U = U + 16
		goto P
	}
	k = n
	goto d
O:
	X = aQ + w<<4
	goto w
x:
	bw = *(*int32)(unsafe.Add(a, _consts[51]))
	bx = Fn9980(m, bw, 8591496, 0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	Y = -1
	goto g
}
func Fn5929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l, n, o, p, q, r, s, c, t int32
	var e, u, f, v, w, x, y, z int32
	var A int64
	_ = y
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[53])))
	if h == 36 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[55]))) = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
f:
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r)+120)))
	if s != 1 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[56])))
	y = Fn11300(m, x, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
h:
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[55])))
	Fn5459(m, n, d, o, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn9438(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto f
c:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[54])))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[55])))
	d = Fn5452(m, i, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[53])))
	if l == 36 {
		goto e
	}
	goto d
a:
	return
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if t != 10 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if f&65280 != 0 {
		goto j
	}
k:
	Fn11796(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
i:
	A = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
j:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
	goto k
}
func Fn5971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, e, i, j, k, l, n, o, f, p, c, q, d, r, g int32
	var s, t, u, v, w int32
	var x int64
	_ = v
	h = m.G0
	b = h - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[54])))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+158)))
	*(*uint8)(unsafe.Add(a, uint32(e)+158)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[55])))
	l = Fn5505(m, e, b, k, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(o)+120)))
	if l == -1 {
		goto c
	}
	if f&65535 != 1 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[56])))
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
	if f&65535 != 1 {
		goto e
	}
	Fn9588(m, l2+81952, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 10 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if g&65280 != 0 {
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
	x = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
g:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
	goto h
}
func Fn6171(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, C, b, l, D, E, n, F, o, G, p, H, q, h, I, r int32
	var d, J, s, K, i, j, t, u, v, e, w, f, x, L, c, N int32
	var O, P, Q, R, S, T, U, V, g, W, X, y, z, A, B, Y int32
	_ = O
	k = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(C-16)))
	if b == k {
		goto f
	}
	o = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != o {
		goto g
	}
	h = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I != 8 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	d = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if b != d {
		goto h
	}
	c = r
i:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N < 0 {
		goto j
	}
k:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if R&64 != 0 {
		goto l
	}
	g = c
m:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return
b:
	return
f:
	l = *(*int32)(unsafe.Add(a, _consts[57]))
	if l != 0 {
		goto n
	}
o:
	n = 0
	Fn11869(m, n, 8491073, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
n:
	D = *(*int32)(unsafe.Add(a, uint32(l)+16))
	E = *(*int32)(unsafe.Add(a, _consts[58]))
	if D == E {
		goto b
	}
	goto o
a:
	return
e:
	Fn9525(m, z, B, y, 0, A)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
g:
	p = 1
	Fn9524(m, p, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = 0
	y = q
	z = o
	A = k
	B = q
	goto e
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = X + 16
	z = 3
	A = h
	B = 1
	goto e
h:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if J&1 != 0 {
		goto p
	}
	v = d
q:
	e = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.B2i32(e == b)
	if e == b {
		f = w
		goto c
	}
	if e != 0 {
		v = e
		goto q
	}
	f = w
c:
	x = f
r:
	if x == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	c = L
	goto i
p:
	s = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if s == 0 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+288))
	i = K
	j = s - 1
t:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = base.B2i32(t == b)
	if t == b {
		f = u
		goto c
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto t
	}
	f = u
	goto c
s:
	x = 0
	goto r
j:
	O = Fn11492(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q < 0 {
		goto b
	}
	goto k
l:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = Fn11325(m, 25636660, S)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	g = V
	goto m
}
func Fn6229(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, g, o, e, p, q, r, s, t, f, u, h int32
	var c, d, v, i, w int32
	_ = s
	j = m.G0
	b = j - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	l = Fn9560(m, k, 9051863, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = Fn11251(m, 25635220, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn11796(m, f+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = Fn27955(m, h)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto d
	}
e:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(g-16))) = e
	*(*int64)(unsafe.Add(a, uint32(g-12))) = 0
b:
	m.G0 = b + 32
	return
a:
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	r = *(*int32)(unsafe.Add(a, _consts[58]))
	s = Fn10001(m, r, 0, 8440619, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
d:
	base.MemoryCopy(m, i, h, c)
	goto e
}
func Fn6243(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, g, q, h, e, r, s, f, t, u, v, w int32
	var i, j, c, d, x, k, y int32
	_ = v
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	o = Fn9560(m, n, 9051863, b+16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = 25639772
c:
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	if e == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = Fn27948(m, r, q+16)
	a = m.M
	if s != 0 {
		h = e
		goto c
	}
	f = e + 8
e:
	if f == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	c = Fn27955(m, j)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	k = d + 16
	if c != 0 {
		goto g
	}
h:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(c+k))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(g-16))) = f
	*(*int64)(unsafe.Add(a, uint32(g-12))) = 0
b:
	m.G0 = b + 32
	return
a:
	return
d:
	f = 0
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	u = *(*int32)(unsafe.Add(a, _consts[58]))
	v = Fn10001(m, u, 0, 8440614, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	base.MemoryCopy(m, k, j, c)
	goto h
}
func Fn6303(m *base.Module) int32 {
	a := m.M
	var c, i, j, k, e, l, f, n, o, p, q, r, g, s, d, t int32
	var b, u, v, h, w int32
	c = 0
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < c {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, _consts[59]))
	if k != 2 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, _consts[60]))
	if f == 0 {
		d = c
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[61]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+20))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, 25549620, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != -1 {
		d = c
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[57]))
	if r == 0 {
		goto f
	}
c:
	d = -1
b:
	Fn6304(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = 0
	*(*uint16)(unsafe.Add(a, _consts[62])) = uint16(b)
	*(*int32)(unsafe.Add(a, _consts[60])) = b
	*(*uint16)(unsafe.Add(a, _consts[63])) = uint16(b)
	*(*int64)(unsafe.Add(a, _consts[64])) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[65])) = b
	u = 1
	*(*uint8)(unsafe.Add(a, _consts[66])) = uint8(u)
	*(*uint8)(unsafe.Add(a, _consts[67])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[68])) = b
	*(*int64)(unsafe.Add(a, _consts[69])) = 0
	v = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[71])) = v
	h = d
g:
	w = m.G0
	m.G0 = w + 32
	return h
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = 0
	Fn8924(m, e, 2, 8665667, e)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		h = -1
		goto g
	}
a:
	return 0
f:
	g = 0
	Fn8924(m, g, 2, 8923959, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6585(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, v, w, x, h, y, z, d, A, e, l, B, C int32
	var i, D, c, E, j, f, n, k, o, p, g, F, q, r, G, H int32
	var I int32
	var J int64
	_ = G
	s = m.G0
	b = s - 32
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	u = Fn9560(m, t, 8533136, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if h <= 0 {
		goto d
	}
	d = Fn9485(m, h&2147483640+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	e = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	l = d + 16
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	i = base.I32_wrap_i64(J)
	D = m.G0
	c = D - 240
	m.G0 = c
	Fn2143(m, c)
	a = m.M
	E = 7936
	*(*uint16)(unsafe.Add(a, uint32(c)+228)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = e
	if i != 0 {
		goto e
	}
f:
	G = Fn27470(m, c, l, B)
	a = m.M
	m.G0 = c + 240
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l+H))) = uint8(I)
b:
	m.G0 = b + 32
	return
a:
	return
c:
	w = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn6476(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
d:
	y = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn9536(m, y, 1, 9211844, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
e:
	j = e
	f = e
g:
	if j == 136 {
		goto h
	}
	k = j
i:
	o = 136 - k
	p = i - f
	if uint32(o) < uint32(p) {
		goto j
	}
	g = p
k:
	Fn27369(m, c, C+f, k, g)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)+224))
	q = F + g
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = q
	r = g + f
	if uint32(r) < uint32(i) {
		j = q
		f = r
		goto g
	}
	goto f
h:
	Fn27368(m, c)
	a = m.M
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = n
	k = n
	goto i
j:
	g = o
	goto k
}
func Fn6791(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, b, d, p, e, q, f, c, r, s, g, t, h, u, v int32
	var w, i, x, j, y, k, z, l int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = b - 4128
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p == 0 {
		goto d
	}
	f = b - 4096
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c != 0 {
		goto e
	}
f:
	h = b - 4104
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if u != 0 {
		goto g
	}
h:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	i = Fn9241(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	switch i + 1 {
	case 0:
		goto i
	default:
	case 11:
		goto j
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(i&255<<2)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if z&64 != 0 {
		goto l
	}
	l = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	return
c:
	Fn9523(m)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return
	}
a:
	return
d:
	e = 0
	Fn11869(m, e, 8894106, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if r&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	g = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto f
g:
	Fn11796(m, b-4112)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto h
j:
	j = b - 4088
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = y + 1
	goto k
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
l:
	l = 6
	goto m
}
func Fn6839(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, d, e, o, f, g, p, q, r, s, t, u, v int32
	var w, c, x, h, y, z, A, i, B, j, C, D, E, F, G, H int32
	var I, J, K, L int32
	_, _, _, _ = r, y, D, K
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = d - 24
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	g = Fn11253(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	q = *(*int32)(unsafe.Add(a, uint32(d-12)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	r = Fn11300(m, g, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	v = Fn11256(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if f != 0 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = Fn11300(m, C, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn11536(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn11343(m, F, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = Fn11300(m, J, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	m.G0 = b + 16
	return
b:
	Fn9523(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto e
	}
a:
	return
c:
	c = f
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	h = c + 8
	y = Fn11300(m, x, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if A != 0 {
		goto g
	}
h:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j != 0 {
		c = j
		goto f
	}
	goto d
g:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
	goto h
}
func Fn7034(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, r, e, i, s, j, t, u, v, w, k, x, y, b, z int32
	var f, A, l, B, C, g, c, D, E, F, G, n, h, H, o, I int32
	var d int32
	Fn6971(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if q == 0 {
		goto c
	}
	Fn11796(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i == e {
		goto c
	}
	Fn11459(m, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	t = *(*int32)(unsafe.Add(a, uint32(j)+64))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		d = -1
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	x = *(*int32)(unsafe.Add(a, uint32(k)+64))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b = m.T0[y].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if l&65280 != 0 {
		goto d
	}
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	c = 0
	D = *(*int32)(unsafe.Add(a, uint32(g)+256))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, g, b, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = E
	Fn6971(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = n
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == n {
		d = c
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+64))
	o = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if o == 0 {
		d = c
		goto b
	}
	m.T0[o].(func(*base.Module, int32))(m, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = c
b:
	return d
a:
	return 0
d:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B + 1
	goto e
}
func Fn7076(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, e, t, T, u, U, v, w, V, x, y, z, A, W, B, c int32
	var C, X, f, D, Y, Z, aa, E, ab, F, ac, G, H, g, ad, ae int32
	var I, j, k, af, ag, b, J, ah, ai, l, n, aj, K, o, L, h int32
	var i, ak, N, al, am, O, p, P, q, r, s, an, ao, Q, ap, d int32
	var aq, R int32
	_ = ah
	S = m.G0
	e = S - 16
	m.G0 = e
	t = 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T != t {
		goto j
	}
	w = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 8 {
		goto k
	}
	x = 1
	y = w
	z = 9
	A = 18
l:
	Fn9525(m, z, x, 0, A, y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
e:
	m.G0 = e + 16
	return
k:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = B + -64
	C = *(*int32)(unsafe.Add(a, uint32(w)))
	X = *(*int32)(unsafe.Add(a, uint32(B-8)))
	if X == 0 {
		goto m
	}
	af = Fn7066(m, e+8, c, C)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af == -1 {
		goto n
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if J == 0 {
		goto o
	}
	l = J
p:
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(n+(aj|l)<<2)))
	if K == -1 {
		goto q
	}
	o = K + n
	L = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if L == b {
		q = o
		goto f
	}
	h = o
	i = L
r:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ak != l {
		goto c
	}
	if i == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if N != al {
		goto c
	}
	am = Fn27942(m, i+16, b+16, N)
	a = m.M
	if am == 0 {
		q = h
		goto f
	}
c:
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if O == -1 {
		goto s
	}
	p = O + n
	P = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if P != b {
		h = p
		i = P
		goto r
	}
	q = p
f:
	r = q
g:
	s = base.B2i32(r != 0)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if an&64 != 0 {
		d = s
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = ao - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		d = s
		goto a
	}
	Fn9438(m, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	d = s
a:
	aq = *(*int32)(unsafe.Add(a, _consts[57]))
	if aq != 0 {
		goto e
	}
	if d != 0 {
		goto t
	}
	R = 2
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	goto e
j:
	u = 1
	Fn9524(m, u, u)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		v = 0
		x = v
		y = 0
		z = t
		A = v
		goto l
	}
b:
	return
m:
	f = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = 0
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if Y&4 != 0 {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(F+(ac|f)<<2)))
	if G == -1 {
		j = D
		goto d
	}
	H = G
w:
	g = H + F
	ad = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ad != f {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if ae != 0 {
		goto h
	}
	k = g
i:
	d = base.B2i32(k != 0)
	goto a
d:
	k = j
	goto i
v:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(f) < uint32(Z) {
		goto x
	}
y:
	k = 0
	goto i
x:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = aa + f<<4
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if ab != 0 {
		j = E
		goto d
	}
	goto y
z:
	j = D
	goto d
h:
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if I != -1 {
		H = I
		goto w
	}
	goto z
n:
	d = 1
	goto a
o:
	ah = Fn11765(m, b)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = ai
	goto p
q:
	r = 0
	goto g
s:
	r = 0
	goto g
t:
	R = 3
	goto u
}
func Fn7170(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, aE, p, V, aF, W, aG, u, X, Y, Z, aa, ab, aH, aI, v int32
	var w, x, ac, ad, aJ, aK, aL, ae, aM, y, af, ag, ah, ai, aN, z int32
	var aj, aO, ak, aP, aQ, aR, aS, b, q, k, l, e, aT, al, aU, A int32
	var B, aV, am, aW, C, D, aX, an, r, ao, f, s, ap, aY, aZ, aq int32
	var c, g, a0, ar, E, a1, F, G, a2, as, H, a3, I, J, a4, at int32
	var d, au, av, a5, a6, K, L, a7, aw, N, O, a8, ax, h, i, n int32
	var j, a9, ay, ba, P, Q, bb, az, aA, bc, R, S, bd, aB, aC, t int32
	var be, aD, o, bf, bg, bh, T int32
	U = 0
	aE = m.G0
	p = aE - 16
	m.G0 = p
	V = 1
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aF != V {
		goto m
	}
	u = l0 + 48
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if uint32((X-7)&255) < 2 {
		goto n
	}
	Y = u
	Z = 9
	aa = 1
	ab = 6
o:
	Fn9525(m, Z, aa, 0, ab, Y)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto e
	}
f:
	m.G0 = p + 16
	return
n:
	if X&255 == 7 {
		goto p
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[74]))
	if w == v {
		z = v
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ac == 1 {
		ai = x
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+24)))
	if aJ&252 == 204 {
		goto q
	}
	y = x
	af = ac
r:
	switch af - 1 {
	case 0:
		ai = y
		goto i
	case 1:
		goto s
	default:
		z = v
	}
h:
	aj = z
t:
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	Fn8924(m, 0, 8192, 8909445, p)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	aP = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+56))
	aR = m.T0[aQ].(func(*base.Module, int32) int32)(m, ak)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto e
	}
	b = aR
u:
	q = b + 32
v:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	al = aT & 4
	if al != 0 {
		goto w
	}
	if uint32(l) <= uint32(e) {
		f = k
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = e
	D = aW + e*24 + 8
x:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aX != 0 {
		r = C
		goto j
	}
	an = C + 1
	if l != an {
		C = an
		D = D + 24
		goto x
	}
	f = k
a:
	s = f
y:
	if s == 0 {
		goto f
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if ap == 12 {
		goto z
	}
	aq = ap
A:
	if aq == 0 {
		goto B
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ay = a9 & 4
	if ay != 0 {
		goto C
	}
	if uint32(j) < uint32(n) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
b:
	goto f
m:
	W = 1
	Fn9524(m, W, W)
	a = m.M
	aG = m.ExcPending
	if aG == 0 {
		Y = U
		Z = V
		aa = U
		ab = 0
		goto o
	}
e:
	return
p:
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	b = aI
	goto u
i:
	aN = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	z = aN + 16
	goto h
s:
	ag = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ag != 0 {
		goto E
	}
	ah = 8675452
F:
	aj = ah
	goto t
q:
	aK = *(*int32)(unsafe.Add(a, _consts[75]))
	aL = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(aK+aL<<2)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	y = ae
	af = aM
	goto r
E:
	ah = ag + 16
	goto F
j:
	if uint32(l) <= uint32(r) {
		f = k
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if al != 0 {
		goto G
	}
	f = ao + r*24
	goto a
w:
	if uint32(l) <= uint32(e) {
		f = k
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A = e
	B = aU + e<<4 + 8
H:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aV != 0 {
		r = A
		goto j
	}
	am = A + 1
	if l != am {
		A = am
		B = B + 16
		goto H
	}
	f = k
	goto a
G:
	s = ao + r<<4
	goto y
z:
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+8)))
	aq = aZ
	goto A
B:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ar = a0 & 4
	if ar != 0 {
		goto I
	}
	H = -1
	if uint32(c) <= uint32(g) {
		i = H
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = g
	J = a3 + g*24 + 8
J:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if a4 != 0 {
		d = I
		au = H
		goto k
	}
	at = I + 1
	if c != at {
		I = at
		J = J + 24
		goto J
	}
	i = H
c:
	if i == 0 {
		goto v
	}
	goto f
k:
	if uint32(c) <= uint32(d) {
		i = au
		goto c
	}
	av = c - 1
	if ar != 0 {
		goto K
	}
	if d == av {
		h = c
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = a6 + d*24 + 32
	O = d + 1
L:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if a8 == 0 {
		goto M
	}
	h = O
d:
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	i = 0
	goto c
I:
	E = -1
	if uint32(c) <= uint32(g) {
		i = E
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = g
	G = a1 + g<<4 + 8
N:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a2 != 0 {
		d = F
		au = E
		goto k
	}
	as = F + 1
	if c != as {
		F = as
		G = G + 16
		goto N
	}
	i = E
	goto c
O:
	K = a5 + d<<4 + 24
	L = d + 1
P:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if a7 == 0 {
		goto Q
	}
	h = L
	goto d
K:
	if d == av {
		h = c
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto O
Q:
	aw = L + 1
	if aw != c {
		K = K + 16
		L = aw
		goto P
	}
	h = c
	goto d
M:
	ax = O + 1
	if ax != c {
		N = N + 24
		O = ax
		goto L
	}
	h = c
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T
	goto b
l:
	if uint32(n) <= uint32(t) {
		goto R
	}
	if ay != 0 {
		goto S
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aD = be + t*24
	o = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if o != 0 {
		goto T
	}
	bh = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bh
U:
	T = 4
	goto g
D:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	R = j
	S = bc + j*24 + 8
V:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bd != 0 {
		t = R
		goto l
	}
	aB = 1
	aC = R + aB
	if n != aC {
		R = aC
		S = S + 24
		goto V
	}
	T = aB
	goto g
W:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+16))
	P = j
	Q = ba + j<<4 + 8
X:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bb != 0 {
		t = P
		goto l
	}
	az = 1
	aA = P + az
	if n != aA {
		P = aA
		Q = Q + 16
		goto X
	}
	T = az
	goto g
C:
	if uint32(j) < uint32(n) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	goto U
T:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if bf&64 == 0 {
		bg = *(*int32)(unsafe.Add(a, uint32(o)))
		*(*int32)(unsafe.Add(a, uint32(o))) = bg + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
}
func Fn7207(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, v, g, w, h, i, x, j, k, l, n, y, d, o, z, A int32
	var b, p, B, q, r, s, C, e, t, D, c, E, u int32
	var F int64
	f = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != f {
		goto b
	}
	i = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 7 {
		goto c
	}
	j = 6
	k = i
	l = 9
	n = 1
d:
	Fn9525(m, l, n, 0, j, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if o != 0 {
		goto f
	}
g:
	return
b:
	g = 1
	Fn9524(m, g, g)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		h = 0
		j = h
		k = 0
		l = f
		n = h
		goto d
	}
e:
	return
f:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b = A
	p = o
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if B != 0 {
		goto i
	}
	u = p - 1
	if u != 0 {
		b = b + (z<<1&8 ^ 24)
		p = u
		goto h
	}
	goto g
i:
	q = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if q&65280 == 0 {
		c = b
		goto a
	}
	if q&255 == 10 {
		goto j
	}
	e = b
k:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
	c = e
a:
	F = *(*int64)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l1))) = F
	return
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	s = r + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if C == 0 {
		c = s
		goto a
	}
	e = s
	goto k
}
func Fn7262(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, e, l, c, n, o, p, q, f, r, s, d, g, h int32
	var t, u, i, v, w int32
	var x, y, z, A, B, C int64
	_ = v
	j = m.G0
	b = j - 128
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if k != 2 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if o != 7 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	f = l0 - -64
	r = Fn9627(m, f, b+80, b+60, b+56)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto e
	}
	Fn9622(m, b+60)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	i = 0
	v = Fn7263(m, q, b+8, b+60, i, l1, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = b + 128
	return
c:
	e = 2
	Fn9524(m, e, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	return
d:
	Fn9525(m, 9, 1, 0, 6, l0+48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d != 0 {
		goto f
	}
	g = 9
g:
	if d != 0 {
		goto h
	}
	h = 12
i:
	Fn9525(m, g, 2, d, h, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	g = 2
	goto g
h:
	h = 0
	goto i
}
func Fn7264(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, e, l, c, n, o, p, q, f, r, s, d, g, h int32
	var t, u, i, v, w int32
	var x, y, z, A, B, C int64
	_ = v
	j = m.G0
	b = j - 128
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if k != 2 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if o != 7 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	f = l0 - -64
	r = Fn9627(m, f, b+80, b+60, b+56)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto e
	}
	Fn9622(m, b+60)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	i = 0
	v = Fn7263(m, q, b+8, b+60, l1, i, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = b + 128
	return
c:
	e = 2
	Fn9524(m, e, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	return
d:
	Fn9525(m, 9, 1, 0, 6, l0+48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d != 0 {
		goto f
	}
	g = 9
g:
	if d != 0 {
		goto h
	}
	h = 12
i:
	Fn9525(m, g, 2, d, h, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	g = 2
	goto g
h:
	h = 0
	goto i
}
func Fn7283(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, k, l, v, c, w, x, n, o, y, d, p, z, q, r, s int32
	var t, A, e, f, g, h, B, i, j, C, D, u int32
	b = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(k-3) <= 4294967293 {
		goto f
	}
	c = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 6 {
		goto g
	}
	n = 1
	o = Fn9542(m, c, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if o != 0 {
		d = o
		goto c
	}
	e = 9
	f = c
	g = n
	h = 4
d:
	Fn9525(m, e, g, 0, h, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return
b:
	j = Fn7281(m, d+16, z, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if j != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
i:
	i = base.B2i32(t != 0)
	goto b
e:
	i = 0
	goto b
f:
	l = 1
	Fn9524(m, l, 2)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		e = l
		f = b
		g = b
		h = b
		goto d
	}
a:
	return
c:
	p = 1
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k == p {
		goto e
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if q == 3 {
		i = p
		goto b
	}
	r = 2
	if q == r {
		goto e
	}
	s = l0 - -64
	t = Fn9545(m, s, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if t != 2 {
		goto i
	}
	e = 9
	f = s
	g = 2
	h = r
	goto d
g:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	d = x
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	D = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if D&64 != 0 {
		goto j
	}
	u = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	return
j:
	u = 6
	goto k
}
func Fn7294(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, g, t, h, u, f, v, i, j, w, x, k, l, n, o int32
	var y, z, e, p, q, A, B, c, d, C, r, D int32
	_ = A
	s = m.G0
	b = s - 48
	m.G0 = b
	g = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != g {
		goto c
	}
	f = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 4 {
		goto d
	}
	j = 1
	w = Fn9548(m, f, b+44, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto e
	}
	k = j
	l = f
	n = 9
f:
	o = 0
	Fn9525(m, n, k, o, o, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	m.G0 = b + 48
	return
b:
	p = 8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = int32(uint32((e^base.I32_rotr(e, int32(16)))&-16711936)>>(uint(p)%32)) ^ base.I32_rotr(e, p)
	q = 40
	A = Fn27766(m, 1, b+q, b, q)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = Fn27955(m, b)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	r = d + 16
	if c != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(c+r))) = uint8(D)
	goto g
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = z
	goto b
c:
	h = 1
	Fn9524(m, h, h)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		k = 0
		l = 0
		n = g
		goto f
	}
a:
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	e = i
	goto b
h:
	base.MemoryCopy(m, r, b, c)
	goto i
}
func Fn7374(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, j, C, k, D, E, l, F, e, f, g, n, o int32
	var G, H, I, p, J, h, q, r, s, t, K, i, u, L, v, N int32
	var w, O, P, Q, c, d, R, x, S, y int32
	z = m.G0
	b = z - 4112
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+56)))
	if C != 9 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[76]))
	l = *(*int32)(unsafe.Add(a, uint32(j)+48))
	F = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if E != F {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+16))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(v)+84)))
	if N&64 == 0 {
		goto h
	}
	P = Fn9263(m, v, b+15)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto i
	}
	y = 2
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
b:
	m.G0 = b + 4112
	return
e:
	Fn9523(m)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto b
	}
a:
	return
f:
	k = 0
	Fn11869(m, k, 8918136, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
g:
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[74]))
	if f == e {
		i = e
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if n == 1 {
		t = g
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if G&252 == 204 {
		goto k
	}
	h = g
	q = n
l:
	switch q - 1 {
	case 0:
		t = h
		goto d
	case 1:
		goto m
	default:
		i = e
	}
c:
	u = i
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	Fn11871(m, 8915547, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
d:
	K = *(*int32)(unsafe.Add(a, uint32(t)+8))
	i = K + 16
	goto c
m:
	r = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if r != 0 {
		goto o
	}
	s = 8675452
p:
	u = s
	goto n
k:
	H = *(*int32)(unsafe.Add(a, _consts[75]))
	I = *(*int32)(unsafe.Add(a, uint32(o)+16))
	p = *(*int32)(unsafe.Add(a, uint32(H+I<<2)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	h = p
	q = J
	goto l
o:
	s = r + 16
	goto p
h:
	w = 0
	Fn11869(m, w, 8918136, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
i:
	c = Fn27955(m, b+15)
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
	x = d + 16
	if c != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(c+x))) = uint8(S)
	y = 262
	goto j
q:
	base.MemoryCopy(m, x, b+15, c)
	goto r
}
func Fn7479(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, n, d, f, c, o, p, e, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, g, h int32
	_ = C
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	l = Fn11253(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	d = 25642492
d:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto e
	}
f:
	h = d + 4
	if uint32(h) < 25646588 {
		d = h
		goto d
	}
g:
	m.G0 = b + 16
	return
c:
	Fn9523(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto g
	}
a:
	return
e:
	c = f
h:
	o = Fn11253(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 <= e {
		goto i
	}
	Fn9575(m, b, 8410788, 3, base.F64_convert_i32_u(e))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	Fn9574(m, b, 8594091, 6, s&1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	Fn9578(m, b, 8737675, 8, u, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn9572(m, b, 8544516, 7, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	C = Fn11292(m, z, A, B, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		c = g
		goto h
	}
	goto f
i:
	Fn9572(m, b, 8410788, 3, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7712(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, c, j, v, k, w, f, x, l, n, y, z, o, p, q, r int32
	var A, B, e, d, b, C, s, g, h, i, D, t int32
	u = m.G0
	c = u - 16
	m.G0 = c
	j = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != j {
		goto c
	}
	f = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 4 {
		goto d
	}
	n = 1
	y = Fn9548(m, f, c+12, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto e
	}
	o = n
	p = f
	q = 9
f:
	r = 0
	Fn9525(m, q, o, r, r, p)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	return
b:
	if e != 0 {
		goto h
	}
	d = 1
i:
	b = Fn9485(m, d&56+24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	*(*uint8)(unsafe.Add(a, uint32(d+b)+16)) = uint8(s)
	g = e
	h = d + 15
j:
	i = 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g&i)+uint32(_consts[77]))))
	*(*uint8)(unsafe.Add(a, uint32(h+b))) = uint8(D)
	t = int32(uint32(g) >> (uint(i) % 32))
	if t != 0 {
		g = t
		h = h - i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	goto g
e:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = B
	goto b
c:
	k = 1
	Fn9524(m, k, k)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		o = 0
		p = 0
		q = j
		goto f
	}
a:
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	e = l
	goto b
h:
	d = 32 - base.I32_clz(e)
	goto i
}
func Fn8016(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, k, f, l, b, t, c, u, v, d, e, g, n, o, p, h int32
	var q, i, w, j, r, x int32
	if l0 == 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if s == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if f != 0 {
		goto b
	}
c:
	b = Fn9477(m, 4088)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = b
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	d = b
	e = 0
g:
	g = d + 8
	n = e
h:
	o = 4
	p = 0
	*(*int32)(unsafe.Add(a, uint32(g+n<<(uint(o)%32))+8)) = p
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	q = h + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(g+h<<(uint(o)%32))+12)) = p
	if h < e {
		n = q
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = g + e<<4
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	if r&65280 == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = x + 1
a:
	return
b:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l < 255 {
		d = f
		e = l
		goto g
	}
	goto c
d:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	goto f
}
func Fn8118(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, c, k, e, l, n, d, o, p, q, r, s, t int32
	var u, v, w, f, x, y, g, z, A, B, C, D, E, F, G int32
	_, _, _ = u, C, F
	h = m.G0
	b = h - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(c-4)))
	e = 0
	l = *(*int32)(unsafe.Add(a, uint32(c-8)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	d = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, e, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w&64 != 0 {
		goto e
	}
	f = 262
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	x = Fn11253(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	g = Fn11253(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	Fn11291(m, g, 8726661, 3, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = Fn11300(m, B, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23159960
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = Fn11300(m, E, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
c:
	Fn9523(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	return
d:
	p = *(*int32)(unsafe.Add(a, _consts[78]))
	if p != 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[79]))
	u = Fn10001(m, t, 0, 8757044, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	Fn9513(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	f = 6
	goto f
}
func Fn8164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, g, o, p, d, q, r, s, t, u, v, w, x, h, e, f int32
	var i, b, c, y, j, k, l int32
	if l1 != 0 {
		goto e
	}
	e = l0
f:
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	b = i - f
	c = Fn9485(m, b&-8+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	j = c + 16
	if b != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(b+j))) = uint8(k)
	return k
c:
	return l
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+172)))
	if n == 0 {
		goto i
	}
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if x != 0 {
		goto k
	}
	h = 0
l:
	e = l0 + h
	goto f
i:
	g = l0 + 168
	Fn8253(m, l0, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if p == 0 {
		goto d
	}
	d = l0 + 84
	q = Fn8239(m, d, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		l = -1
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = Fn8257(m, d, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	Fn8267(m, d, 23095016)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		base.MemoryFill(m, d, int32(0), int32(84))
		return -1
	}
a:
	return 0
d:
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+172)) = uint8(w)
	goto j
k:
	h = 84
	goto l
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	l = 0
	goto c
g:
	base.MemoryCopy(m, j, f, b)
	goto h
}
func Fn8176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, g, o, p, d, q, r, s, t, u, v, w, x, h, e, f int32
	var i, b, c, y, j, k, l int32
	if l1 != 0 {
		goto e
	}
	e = l0
f:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if i == 0 {
		goto b
	}
	b = i - f
	c = Fn9485(m, b&-8+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	j = c + 16
	if b != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(b+j))) = uint8(k)
	return k
c:
	return l
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+172)))
	if n == 0 {
		goto i
	}
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if x != 0 {
		goto k
	}
	h = 0
l:
	e = l0 + h
	goto f
i:
	g = l0 + 168
	Fn8253(m, l0, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if p == 0 {
		goto d
	}
	d = l0 + 84
	q = Fn8239(m, d, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		l = -1
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = Fn8257(m, d, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	Fn8267(m, d, 23095016)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		base.MemoryFill(m, d, int32(0), int32(84))
		return -1
	}
a:
	return 0
d:
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+172)) = uint8(w)
	goto j
k:
	h = 84
	goto l
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	l = 0
	goto c
g:
	base.MemoryCopy(m, j, f, b)
	goto h
}
func Fn8182(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, g, o, p, d, q, r, s, t, u, v, w, x, h, e, f int32
	var i, b, c, y, j, k, l int32
	if l1 != 0 {
		goto e
	}
	e = l0
f:
	f = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if f == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if i == 0 {
		goto b
	}
	b = i - f
	c = Fn9485(m, b&-8+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	j = c + 16
	if b != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(b+j))) = uint8(k)
	return k
c:
	return l
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+172)))
	if n == 0 {
		goto i
	}
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if x != 0 {
		goto k
	}
	h = 0
l:
	e = l0 + h
	goto f
i:
	g = l0 + 168
	Fn8253(m, l0, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if p == 0 {
		goto d
	}
	d = l0 + 84
	q = Fn8239(m, d, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		l = -1
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = Fn8257(m, d, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	Fn8267(m, d, 23095016)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		base.MemoryFill(m, d, int32(0), int32(84))
		return -1
	}
a:
	return 0
d:
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+172)) = uint8(w)
	goto j
k:
	h = 84
	goto l
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	l = 0
	goto c
g:
	base.MemoryCopy(m, j, f, b)
	goto h
}
func Fn8183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, g, o, p, d, q, r, s, t, u, v, w, x, h, e, f int32
	var i, b, c, y, j, k, l int32
	if l1 != 0 {
		goto e
	}
	e = l0
f:
	f = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if f == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if i == 0 {
		goto b
	}
	b = i - f
	c = Fn9485(m, b&-8+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	j = c + 16
	if b != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(b+j))) = uint8(k)
	return k
c:
	return l
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+172)))
	if n == 0 {
		goto i
	}
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if x != 0 {
		goto k
	}
	h = 0
l:
	e = l0 + h
	goto f
i:
	g = l0 + 168
	Fn8253(m, l0, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if p == 0 {
		goto d
	}
	d = l0 + 84
	q = Fn8239(m, d, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		l = -1
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = Fn8257(m, d, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	Fn8267(m, d, 23095016)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		base.MemoryFill(m, d, int32(0), int32(84))
		return -1
	}
a:
	return 0
d:
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+172)) = uint8(w)
	goto j
k:
	h = 84
	goto l
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	l = 0
	goto c
g:
	base.MemoryCopy(m, j, f, b)
	goto h
}
func Fn8286(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, h, i, e, o, p, q, r, s, f, b, t, j, g, u, c int32
	var v, w, x, k, y, l, z, A, B, C, d int32
	n = m.G0
	h = n - 96
	m.G0 = h
	i = 2
	if l0 == 0 {
		d = i
		goto a
	}
	if l1 == 0 {
		d = i
		goto a
	}
	if l2 == 0 {
		goto g
	}
	e = 0
	if l2 == e {
		f = e
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		f = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if p == 0 {
		f = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		f = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if r == 0 {
		f = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	f = base.B2i32(s != 0)
b:
	if f == 1 {
		b = l2
		goto d
	}
	d = 10
a:
	m.G0 = h + 96
	return d
d:
	if uint32(l1) <= uint32(l0) {
		goto e
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if t|32 == 118 {
		goto e
	}
	d = 1
	goto a
g:
	b = 25489312
	goto d
e:
	j = 3
	g = l1 - l0
	if 4294967290 < uint32(g) {
		d = j
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	c = m.T0[u].(func(*base.Module, int32, int32) int32)(m, b, g+5)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	if c == 0 {
		d = j
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(w)
	x = int32(*(*uint16)(unsafe.Add(a, _consts[81])))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(x)
	k = c + 3
	if g != 0 {
		goto h
	}
i:
	y = 93
	*(*uint16)(unsafe.Add(a, uint32(g+k))) = uint16(y)
	l = Fn8268(m, h+12, c, g+c+4, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if l == 0 {
		goto j
	}
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.T0[B].(func(*base.Module, int32, int32))(m, b, c)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		d = l
		goto a
	}
c:
	return 0
h:
	base.MemoryCopy(m, k, l0, g)
	goto i
j:
	Fn8267(m, h+12, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	goto f
	goto f
}
func Fn8312(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, h, q, r, i, j, s, t, u, k, d, l, v, c, w int32
	var x, e, y, z, f, A, B, g, C, D, n, E, o, F, G int32
	p = m.G0
	b = p - 32
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 280
	if l1 != 0 {
		goto d
	}
	d = h
	l = 2
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if v&4 == 0 {
		f = d
		goto c
	}
	c = Fn9469(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	base.MemoryCopy(m, c, x, int32(156))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if y&64 != 0 {
		f = c
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
	f = c
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	g = 0
	Fn10032(m, f, A, B, g, 2, b, g, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if D == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	o = E - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9438(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l2 != 0 {
		goto f
	}
	r = Fn27955(m, l1)
	a = m.M
	i = r
g:
	j = Fn8306(m, l1, i, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	t = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if u&64 != 0 {
		goto h
	}
	k = 262
i:
	d = t
	l = k
	goto e
f:
	i = l2
	goto g
b:
	return
h:
	k = 6
	goto i
}
func Fn8449(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, X, t, Y, i, g, Z, o, aa, ab, p, ac, ad, ae, u, af int32
	var d, ag, ah, h, ai, q, aj, v, j, r, ak, w, al, am, x, k int32
	var y, an, e, f, z, ao, s, A, B, ap, C, aq, D, E, F, l int32
	var G, n, H, I, J, K, L, N, b, c, O, P, Q, R, S, T int32
	var U, V int32
	var ar, as, at, au, av, aw, ax, ay, az, aA int64
	_ = ad
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if W != 0 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if t == 8 {
		goto e
	}
	i = 0
f:
	g = Fn9457(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	o = Fn12606(m, 6623, 6624, g, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if o == 0 {
		goto g
	}
	p = Fn13117(m, o)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if p != 0 {
		goto h
	}
	ad = Fn12596(m, o)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
d:
	Fn9523(m)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		return
	}
a:
	return
e:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = Y - 8
	goto f
h:
	if t&255 == 8 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, _consts[82]))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = Fn9485(m, (ag-int32(uint32(ah^-1)>>30)&1)<<4+56)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	q = h + 8
	Fn11593(m, q, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = v
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j == v {
		goto b
	}
	r = h + 40
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if ak&2 == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if w == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, _consts[83]))
	am = *(*int32)(unsafe.Add(a, uint32(al+w)))
	x = am
k:
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	y = k + j<<4
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if an != 1 {
		goto l
	}
	F = j & 3
	if F != 0 {
		goto m
	}
	L = r
	N = k
n:
	if uint32((j-1)&268435455) < 3 {
		goto b
	}
	b = L
	c = N
o:
	at = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	O = 24
	av = *(*int64)(unsafe.Add(a, uint32(c+O)))
	*(*int64)(unsafe.Add(a, uint32(b+O))) = av
	P = 16
	aw = *(*int64)(unsafe.Add(a, uint32(c+P)))
	*(*int64)(unsafe.Add(a, uint32(b+P))) = aw
	Q = 40
	ax = *(*int64)(unsafe.Add(a, uint32(c+Q)))
	*(*int64)(unsafe.Add(a, uint32(b+Q))) = ax
	R = 32
	ay = *(*int64)(unsafe.Add(a, uint32(c+R)))
	*(*int64)(unsafe.Add(a, uint32(b+R))) = ay
	S = 48
	az = *(*int64)(unsafe.Add(a, uint32(c+S)))
	*(*int64)(unsafe.Add(a, uint32(b+S))) = az
	T = 56
	aA = *(*int64)(unsafe.Add(a, uint32(c+T)))
	*(*int64)(unsafe.Add(a, uint32(b+T))) = aA
	U = -64
	V = c - U
	if V != y {
		b = b - U
		c = V
		goto o
	}
b:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	return
g:
	Fn9438(m, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto i
j:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
p:
	Fn13124(m, u)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto q
c:
	x = d + 32
	goto k
l:
	e = r
	f = k
r:
	z = 4
	ao = *(*int32)(unsafe.Add(a, uint32(f+z)))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	A = 8
	B = *(*int32)(unsafe.Add(a, uint32(f+A)))
	*(*int32)(unsafe.Add(a, uint32(e+A))) = B
	*(*int32)(unsafe.Add(a, uint32(e+z))) = ao
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if B&65280 != 0 {
		goto s
	}
t:
	C = 12
	aq = *(*int32)(unsafe.Add(a, uint32(f+C)))
	*(*int32)(unsafe.Add(a, uint32(e+C))) = aq
	D = 16
	E = f + D
	if E != y {
		e = e + D
		f = E
		goto r
	}
	goto b
s:
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ap + 1
	goto t
m:
	l = r
	G = F
	n = k
u:
	ar = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l))) = as
	H = 16
	I = l + H
	J = n + H
	K = G - 1
	if K != 0 {
		l = I
		G = K
		n = J
		goto u
	}
	L = I
	N = J
	goto n
}
func Fn8452(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, t, g, u, h, b, i, v, j, k, l, n, w, x, y, z int32
	var o, A, B, c, C, p, D, q, E, d, F, G, H, r, I, J int32
	var e, K, L, s, N int32
	_ = G
	f = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != f {
		goto b
	}
	b = l0 + 48
	i = 9
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == i {
		goto c
	}
	j = 14
	k = b
	l = i
	n = 1
d:
	Fn9525(m, l, n, 0, j, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, _consts[76]))
	z = *(*int32)(unsafe.Add(a, _consts[84]))
	o = Fn11501(m, x, 8701267, y, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if o != 0 {
		goto e
	}
f:
	return
b:
	g = 1
	Fn9524(m, g, g)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		h = 0
		j = h
		k = 0
		l = f
		n = h
		goto d
	}
a:
	return
e:
	B = *(*int32)(unsafe.Add(a, uint32(o)+88))
	c = Fn12606(m, 6625, 6626, B, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	d = Fn13117(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = 0
	K = Fn9570(m, l1, J, e, e, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto i
	}
	Fn13124(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto f
g:
	p = 0
	Fn11869(m, p, 8609106, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
h:
	G = Fn12596(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = 0
	Fn11869(m, r, 8599641, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(s-4))) = 0
	*(*int32)(unsafe.Add(a, uint32(s-8))) = d
	return
}
func Fn8478(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, e, n, o, p, q, r, f, s, t, g, u int32
	var c, v, d, w, x, y, z, A, B int32
	var C, h int64
	i = m.G0
	b = i - 4128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	k = Fn9560(m, j, 9066092, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if n == 0 {
		goto c
	}
	p = Fn8907(m, e+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = 16
	s = Fn8905(m, r+f, b+f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto e
	}
	c = Fn9459(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = Fn27596(m, b+16, 0, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	if d == 0 {
		goto g
	}
	C = *(*int64)(unsafe.Add(a, uint32(d)+48))
	h = C
h:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	z = *(*int32)(unsafe.Add(a, _consts[85]))
	A = Fn11500(m, c, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
b:
	m.G0 = b + 4128
	return
a:
	return
c:
	Fn9538(m, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	g = 0
	Fn8924(m, g, 2, 8395825, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	Fn9438(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	goto b
g:
	h = -1
	goto h
}
func Fn8494(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, o, p, q, g, e, r, s, t, h, u, v, i, w, x int32
	var y, b, z, j, f, k, A, l, B, d int32
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = q - 32
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e != 0 {
		goto e
	}
f:
	Fn11873(m, 8490889, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
d:
	Fn9523(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	return
g:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if t == 0 {
		goto h
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	if v == 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	x = Fn8490(m, g, c+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x != 0 {
		goto j
	}
	f = 2
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k&64 != 0 {
		d = f
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	l = A - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		d = f
		goto c
	}
	if k&128 != 0 {
		goto k
	}
	Fn9438(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = f
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	goto b
e:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if r != 0 {
		goto g
	}
	goto f
h:
	h = 0
	Fn11869(m, h, 8757872, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
i:
	i = 0
	Fn11869(m, i, 8915667, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if z&64 != 0 {
		goto l
	}
	j = 262
m:
	d = j
	goto c
l:
	j = 6
	goto m
k:
	Fn27978(m, b)
	a = m.M
	d = f
	goto c
}
func Fn8519(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, B, C, i, c, D, E, q, F, G, H, r, j int32
	var k, I, s, J, g, h, K, L, t, l, d, n, f, N, o, O int32
	var u, v, p, e, w int32
	var P, x int64
	y = m.G0
	b = y - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 92
	A = Fn9560(m, z, 8701624, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == -1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(C-32)))
	if i != 0 {
		goto f
	}
g:
	Fn11873(m, 8490889, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
c:
	m.G0 = b + 96
	return
b:
	return
h:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i)+14)))
	if E == 1 {
		goto i
	}
	P = int64(*(*int32)(unsafe.Add(a, uint32(b)+92)))
	G = Fn27664(m, c, P, 0, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G != 0 {
		goto j
	}
	x = int64(*(*int32)(unsafe.Add(a, uint32(b)+92)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	k = 0
	I = Fn27541(m, c, x, k, k)
	a = m.M
	if I == k {
		p = -1
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if s&2 != 0 {
		goto k
	}
	if s&8 != 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+64))
	g = J + base.I32_wrap_i64(x)<<4
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+68))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	t = K
	l = L
n:
	d = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if base.B2i32(r == l)&base.B2i32(j == t) == 0 {
		goto o
	}
	o = 0
	if d == o {
		p = o
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	u = O & -17
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = j
	*(*uint8)(unsafe.Add(a, uint32(d+9))) = uint8(l)
	p = o
d:
	e = p
a:
	if e != 0 {
		goto q
	}
	w = 3
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	goto c
f:
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	if c != 0 {
		goto h
	}
	goto g
i:
	q = 0
	Fn11869(m, q, 8915667, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
k:
	Fn27552(m, c+8, 25, 0)
	a = m.M
	e = -1
	goto a
l:
	Fn27552(m, c+8, 34, 0)
	a = m.M
	e = -1
	goto a
m:
	t = -2118778880
	l = 3
	goto n
o:
	if d != 0 {
		f = d
		goto e
	}
	n = Fn27535(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	if n != 0 {
		f = n
		goto e
	}
	Fn27552(m, c+8, 14, 0)
	a = m.M
	e = -1
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = j
	*(*uint8)(unsafe.Add(a, uint32(f+9))) = uint8(r)
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = N | 16
	e = 0
	goto a
p:
	Fn27537(m, d)
	a = m.M
	v = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	e = v
	goto a
q:
	w = 2
	goto r
}
func Fn8839(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, d, b, k, l, e, n, o, p, q, f, r, s, c, t int32
	var g, u, v, w, h, x int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 8 <= uint32(d) {
		goto d
	}
	if d != 7 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(f+4))))
	if r^980444020|(s^12079) != 0 {
		goto a
	}
	c = 76
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(t+c)))
	if g != 0 {
		h = g
		goto e
	}
a:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+556))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.T0[v].(func(*base.Module, int32, int32, int32, int32))(m, l2, 2002, 9209277, 8821724)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	h = 0
e:
	x = m.G0
	m.G0 = x + 32
	return h
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(b+3)))
	if k^1701865840|(l^791624293) == 0 {
		goto g
	}
	e = 76
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(b+4))))
	if n^980444020|(o^12079) == 0 {
		c = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(b+3)))
	if p^2020175477|(q^791624312) == 0 {
		c = e
		goto b
	}
	goto a
g:
	c = 72
	goto b
f:
	return 0
}
func Fn8946(m *base.Module, l0 int32) {
	a := m.M
	var b, u, c, g, h, i, j, v, Q, w, R, x, k, y, z, A int32
	var B, l, C, e, S, D, E, F, T, f, U, V, W, X, Y, Z int32
	var aa, G, ab, H, d, n, o, p, q, I, ac, J, ad, K, r, L int32
	var N, O, P, s, ae, af, t int32
	if l0 == 0 {
		goto b
	}
	b = Fn27955(m, l0)
	a = m.M
	if b == 0 {
		goto b
	}
	u = 9293302
	c = 6
	if l0 == u {
		goto l
	}
	if uint32(b) < uint32(c) {
		goto m
	}
	g = c
n:
	if uint32(c) < uint32(g) {
		goto o
	}
	h = g
p:
	if h == 0 {
		goto c
	}
	i = l0
	j = u
	v = h
q:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[86]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[86]))))
	if w == x {
		goto r
	}
	l = w - x
d:
	if l != 0 {
		goto e
	}
	C = 6
	e = Fn7281(m, l0+C, b-C, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	D = e + 16
	E = 58
	F = Fn27947(m, D, E)
	a = m.M
	T = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if T == E {
		goto s
	}
	f = 0
t:
	if f == 0 {
		goto f
	}
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = Fn9495(m, D, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = W
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if Y == 0 {
		goto f
	}
	Z = Fn9494(m, f+1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = Z
f:
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if G&64 != 0 {
		goto g
	}
	if G&128 != 0 {
		goto u
	}
	Fn9438(m, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
g:
	if f != 0 {
		t = 0
		goto h
	}
e:
	*(*int64)(unsafe.Add(a, _consts[87])) = 0
	H = 9290777
	d = 7
	if l0 == H {
		goto v
	}
	if uint32(b) < uint32(d) {
		goto w
	}
	n = d
x:
	if uint32(d) < uint32(n) {
		goto y
	}
	o = n
z:
	if o == 0 {
		goto i
	}
	p = l0
	q = H
	I = o
A:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[86]))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[86]))))
	if J == K {
		goto B
	}
	s = J - K
j:
	if s != 0 {
		goto k
	}
	ae = Fn9494(m, l0+7)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	t = ae
h:
	*(*int32)(unsafe.Add(a, _consts[89])) = t
	return
k:
	t = 0
	goto h
b:
	*(*int64)(unsafe.Add(a, _consts[87])) = 0
	goto k
l:
	l = 0
	goto d
c:
	if uint32(b) < uint32(c) {
		goto C
	}
	z = 1
D:
	if uint32(c) < uint32(b) {
		goto E
	}
	A = b
F:
	if A != c {
		goto G
	}
	B = 0
H:
	l = B
	goto d
m:
	g = b
	goto n
o:
	h = c
	goto p
r:
	k = 1
	y = v - k
	if y != 0 {
		i = i + k
		j = j + k
		v = y
		goto q
	}
	goto c
C:
	z = -1
	goto D
E:
	A = c
	goto F
G:
	B = z
	goto H
a:
	return
s:
	f = F
	goto t
u:
	Fn27978(m, e)
	a = m.M
	goto g
v:
	s = 0
	goto j
i:
	if uint32(b) < uint32(d) {
		goto I
	}
	N = 1
J:
	if uint32(d) < uint32(b) {
		goto K
	}
	O = b
L:
	if O != d {
		goto M
	}
	P = 0
N:
	s = P
	goto j
w:
	n = b
	goto x
y:
	o = d
	goto z
B:
	r = 1
	L = I - r
	if L != 0 {
		p = p + r
		q = q + r
		I = L
		goto A
	}
	goto i
I:
	N = -1
	goto J
K:
	O = d
	goto L
M:
	P = N
	goto N
}
func Fn9035(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, o, c, h, p, q, f, r, d, e, s, i, t, b, u, v int32
	var j, w, k, x, l, n int32
	_ = u
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g != 0 {
		goto c
	}
d:
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = o
	h = g * 24
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if p == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+20)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if r&64 != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	e = Fn9485(m, d&-8+24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	i = e + 16
	if d != 0 {
		goto g
	}
h:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(d+i))) = uint8(t)
	b = e
i:
	u = Fn11408(m, q, b, l1, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j&64 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	k = w - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto a
	}
	if j&128 != 0 {
		goto j
	}
	Fn9438(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
a:
	l = 24
	n = h - l
	if n != 0 {
		c = c + l
		h = n
		goto e
	}
	goto d
f:
	b = f
	goto i
b:
	return
g:
	base.MemoryCopy(m, i, f+16, d)
	goto h
j:
	Fn27978(m, b)
	a = m.M
	goto a
}
func Fn9290(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, g, b, l, e, n, o, p, q, r, s, h, t, d, u int32
	var v, w, x, i, y, z, j, A, f int32
	var B int64
	k = m.G0
	c = k - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = Fn9460(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(e)
	B = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	n = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(b)+23)) = n
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	p = Fn10034(m, o, b, c+16, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if r&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	h = s - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	d = -1
	if p == d {
		goto d
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if i != 7 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn9291(m, y, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
f:
	Fn11796(m, c+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = j
c:
	m.G0 = c + 32
	return f
a:
	return 0
d:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 16
	Fn9216(m, l0, 0, 2, 1, 39, 9288832, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = d
	goto c
e:
	if i != 0 {
		j = d
		goto f
	}
	f = d
	goto c
}
func Fn9362(m *base.Module, l0 int32) {
	a := m.M
	var h, s, c, i, d, t, b, e, g, j, k, u, v, w, l, f int32
	var n, o, x, y, z, p, A, B, C, D, E, F, G, q, r int32
	_, _, _, _ = y, A, C, E
	h = 0
	s = m.G0
	c = s - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i != 0 {
		goto c
	}
d:
	m.G0 = c + 32
	return
c:
	d = *(*int32)(unsafe.Add(a, _consts[92]))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = t
	e = h
	g = 1
	j = h
	k = i
e:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if u&4 != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = w
	f = v
	n = e
	o = b + 24
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if x != 0 {
		goto h
	}
	q = g
i:
	r = k - 1
	if r != 0 {
		b = o
		e = n
		g = q
		j = f
		k = r
		goto e
	}
	goto d
f:
	l = e
	f = j
	n = e + 1
	o = b + 16
	goto g
h:
	if g == 0 {
		goto j
	}
k:
	if f != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	C = Fn27900(m, d, 8961680, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	E = Fn27911(m, 9154508, 3, 1, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn9363(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = 0
	goto i
j:
	y = Fn27911(m, 9298037, 2, 1, d)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto k
	}
a:
	return
l:
	p = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f + p
	A = Fn27900(m, d, 9281914, c+p)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, c, d, e, l, f, n, b, o, g, h, i, p, q, r, s int32
	var t, u, j, v, w int32
	_ = r
	k = m.G0
	c = k - 16
	m.G0 = c
	d = Fn27955(m, l3)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	f = e + 16
	if d != 0 {
		goto c
	}
d:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	b = Fn9485(m, l2&-8+24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	g = b + 16
	if l2 != 0 {
		goto e
	}
f:
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+g))) = uint8(h)
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(i)+20))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	r = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, b, c, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if t&64 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	j = u - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	Fn11796(m, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = c + 16
		return
	}
a:
	return
c:
	base.MemoryCopy(m, f, l3, d)
	goto d
e:
	base.MemoryCopy(m, g, l1, l2)
	goto f
}
func Fn9609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, d, e, j, c, f, g, h, k, l, n, o, p, q, r int32
	var s int32
	var t int64
	i = m.G0
	b = i - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d&536870912 != 0 {
		goto c
	}
	e = 0
d:
	if e == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	Fn11865(m, l2, 9005730, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = base.B2i32(l3 == 16384)
	goto d
e:
	if d&8192 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	c = *(*int32)(unsafe.Add(a, uint32(j-12)))
	if c&131072 != 0 {
		goto b
	}
	f = 0
	if base.B2i32(l3 != 256)&base.B2i32(c&29392896 != f) == f {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	n = Fn9850(m, b+24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	Fn11863(m, l2, 8918611, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
f:
	g = (l3 ^ 131071) & c
	if c&32768 != 0 {
		goto h
	}
	h = g
i:
	if h == 0 {
		goto b
	}
	goto g
h:
	h = g & 98303
	goto i
a:
	return
}
func Fn9682(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, au, av, b, h, i, aw, o, O, p, q, P, Q, R, ax, ay int32
	var c, j, k, az, r, S, s, t, T, U, aA, u, V, W, v, X int32
	var w, x, Y, Z, aB, y, aa, e, ab, aC, z, ac, ad, A, ae, B int32
	var C, af, ag, ah, aD, aE, d, l, n, aF, D, ai, E, F, aj, ak int32
	var aG, G, al, am, H, an, I, J, ao, ap, aH, K, aq, f, ar, aI int32
	var L, as, g, at, aJ int32
	N = 0
	au = m.G0
	m.G0 = au - 32
	av = m.G0
	if av < N {
		goto g
	}
	b = l0
	h = N
h:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if i != 3 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b = aw
	h = h + 24
	goto h
g:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aJ = m.G0
	m.G0 = aJ + 32
	return at
a:
	at = g + h
	goto d
j:
	g = 12
	goto a
k:
	at = h + 24
	goto d
l:
	if i&128 != 0 {
		goto m
	}
	ad = 8
	A = int32(uint32(i) >> (uint(ad) % 32))
	ae = A<<2 + ad
	if A == 0 {
		g = ae
		goto a
	}
	B = b + 8
	C = ae
	af = A
n:
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	if ag != 0 {
		goto o
	}
	L = C
p:
	as = af - 1
	if as != 0 {
		B = B + 4
		C = L
		af = as
		goto n
	}
	g = L
	goto a
i:
	switch i + -64 {
	case 0, 1:
		goto k
	case 2:
		goto j
	default:
	}
	goto l
m:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = o<<2 + 12
	if o == 0 {
		g = O
		goto a
	}
	p = b + 12
	q = O
	P = o
q:
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if Q != 0 {
		goto r
	}
	z = q
s:
	ac = P - 1
	if ac != 0 {
		p = p + 4
		q = z
		P = ac
		goto q
	}
	g = z
	goto a
r:
	R = 0
	ax = m.G0
	m.G0 = ax - 32
	ay = m.G0
	if ay < R {
		goto t
	}
	c = Q
	j = R
u:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if k != 3 {
		goto v
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c = az
	j = j + 24
	goto u
w:
	z = ab + q
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aC = m.G0
	m.G0 = aC + 32
	goto w
b:
	ab = e + j
	goto e
x:
	e = 12
	goto b
y:
	ab = j + 24
	goto e
z:
	if k&128 != 0 {
		goto A
	}
	W = 8
	v = int32(uint32(k) >> (uint(W) % 32))
	X = v<<2 + W
	if v == 0 {
		e = X
		goto b
	}
	w = c + 8
	x = X
	Y = v
B:
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	if Z != 0 {
		goto C
	}
	y = x
D:
	aa = Y - 1
	if aa != 0 {
		w = w + 4
		x = y
		Y = aa
		goto B
	}
	e = y
	goto b
v:
	switch k + -64 {
	case 0, 1:
		goto y
	case 2:
		goto x
	default:
	}
	goto z
A:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = r<<2 + 12
	if r == 0 {
		e = S
		goto b
	}
	s = c + 12
	t = S
	T = r
E:
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	if U != 0 {
		goto F
	}
	u = t
G:
	V = T - 1
	if V != 0 {
		s = s + 4
		t = u
		T = V
		goto E
	}
	e = u
	goto b
F:
	aA = Fn9682(m, U)
	a = m.M
	u = aA + t
	goto G
C:
	aB = Fn9682(m, Z)
	a = m.M
	y = aB + x
	goto D
o:
	ah = 0
	aD = m.G0
	m.G0 = aD - 32
	aE = m.G0
	if aE < ah {
		goto H
	}
	d = ag
	l = ah
I:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if n != 3 {
		goto J
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d = aF
	l = l + 24
	goto I
K:
	L = ar + C
	goto p
H:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aI = m.G0
	m.G0 = aI + 32
	goto K
c:
	ar = f + l
	goto f
L:
	f = 12
	goto c
M:
	ar = l + 24
	goto f
N:
	if n&128 != 0 {
		goto O
	}
	am = 8
	H = int32(uint32(n) >> (uint(am) % 32))
	an = H<<2 + am
	if H == 0 {
		f = an
		goto c
	}
	I = d + 8
	J = an
	ao = H
P:
	ap = *(*int32)(unsafe.Add(a, uint32(I)))
	if ap != 0 {
		goto Q
	}
	K = J
R:
	aq = ao - 1
	if aq != 0 {
		I = I + 4
		J = K
		ao = aq
		goto P
	}
	f = K
	goto c
J:
	switch n + -64 {
	case 0, 1:
		goto M
	case 2:
		goto L
	default:
	}
	goto N
O:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = D<<2 + 12
	if D == 0 {
		f = ai
		goto c
	}
	E = d + 12
	F = ai
	aj = D
S:
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if ak != 0 {
		goto T
	}
	G = F
U:
	al = aj - 1
	if al != 0 {
		E = E + 4
		F = G
		aj = al
		goto S
	}
	f = G
	goto c
T:
	aG = Fn9682(m, ak)
	a = m.M
	G = aG + F
	goto U
Q:
	aH = Fn9682(m, ap)
	a = m.M
	K = aH + J
	goto R
}
func Fn9782(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q, e, f, g, r, s, c, t int32
	var u, v, h, w, x, d, y, z, A int32
	var B, C int64
	_, _, _, _ = n, t, v, z
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if l != 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[95]))
	if q == 0 {
		goto e
	}
	e = -1
	f = *(*int32)(unsafe.Add(a, _consts[96]))
	if f <= 0 {
		c = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[97]))
	if g == 0 {
		c = e
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[98]))
	s = *(*int32)(unsafe.Add(a, uint32(g+r*(f-1))))
	c = s
a:
	*(*int32)(unsafe.Add(a, _consts[99])) = c
	t = 25636568
	u = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = u - 1
	v = 25636584
	h = *(*int32)(unsafe.Add(a, _consts[95]))
	if h <= 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, _consts[100]))
	x = *(*int32)(unsafe.Add(a, _consts[101]))
	d = w + x*(h-1)
g:
	C = *(*int64)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, _consts[93])) = y
	*(*int64)(unsafe.Add(a, _consts[94])) = C
	z = 25636584
	A = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = A - 1
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
i:
	m.G0 = b + 16
	return
b:
	Fn9523(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto i
	}
j:
	return
c:
	n = 25636544
	o = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[93])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	B = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	Fn11796(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto j
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, _consts[93])) = 0
	goto h
f:
	d = 0
	goto g
}
func Fn9863(m *base.Module, l0 int32) int32 {
	c := m.M
	var f, r, d, k, g, s, l, t, u, v, h, e int32
	var a, n, i, o, b, p, j, q float64
	f = 0
	r = m.G0
	d = r - 16
	m.G0 = d
	k = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+8)))
	switch k - 5 {
	case 0:
		goto e
	default:
		l = k
	case 2:
		e = f
		goto a
	}
f:
	if l != 6 {
		goto b
	}
	*(*int64)(unsafe.Add(c, uint32(d)+8)) = 0
	t = *(*int32)(unsafe.Add(c, uint32(l0)))
	u = Fn11694(m, t, 0, d+8)
	c = m.M
	v = m.ExcPending
	if v != 0 {
		goto g
	}
	switch u {
	case 0:
		e = f
		goto a
	default:
	case 5:
		goto h
	}
b:
	e = 1
a:
	m.G0 = d + 16
	return e
e:
	a = *(*float64)(unsafe.Add(c, uint32(l0)))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(a)<<1) {
		g = 0
		goto c
	}
	if base.F64_lt(a, float64(-2.147483648e+09))|base.F64_gt(a, float64(2.147483647e+09)) != 0 {
		goto i
	}
	g = base.I32_trunc_sat_f64_s(a)
c:
	if base.F64_ne(base.F64_convert_i32_s(g), a) != 0 {
		e = f
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+8)))
	l = s
	goto f
i:
	n = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(a, base.F64_mul(base.F64_trunc(base.F64_mul(a, float64(2.3283064365386963e-10))), n)), a)
	if base.F64_lt(i, float64(0)) != 0 {
		goto j
	}
	o = i
k:
	g = base.I32_trunc_sat_f64_u(o)
	goto c
j:
	o = base.F64_add(base.F64_ceil(i), n)
	goto k
h:
	b = *(*float64)(unsafe.Add(c, uint32(d)+8))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(b)<<1) {
		h = 0
		goto d
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto l
	}
	h = base.I32_trunc_sat_f64_s(b)
d:
	if base.F64_ne(base.F64_convert_i32_s(h), b) != 0 {
		e = f
		goto a
	}
	goto b
g:
	return 0
l:
	p = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), p)), b)
	if base.F64_lt(j, float64(0)) != 0 {
		goto m
	}
	q = j
n:
	h = base.I32_trunc_sat_f64_u(q)
	goto d
m:
	q = base.F64_add(base.F64_ceil(j), p)
	goto n
}
func Fn9907(m *base.Module, l0 int32) {
	a := m.M
	var b, i, j, e, f, g, h, k, l, c, n, o, d, p, q, r int32
	var s int32
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if 3 <= uint32(b-768) {
		goto e
	}
	Fn11865(m, 64, 8434806, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = b
	f = l0
g:
	g = e & 65535
	switch g - 512 {
	case 0, 1, 3:
		goto c
	case 2:
		goto d
	default:
	}
	switch g - 768 {
	case 0, 2:
		goto c
	case 1:
		goto d
	default:
	}
	if b != 256 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if n != 64 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if o != 6 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p != 7 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d+19)))
	if q^1112493127|(r^1397506370) != 0 {
		goto a
	}
	Fn11865(m, 64, 8420952, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if b == 516 {
		goto h
	}
	if b != 550 {
		goto f
	}
h:
	Fn11865(m, 64, 8434757, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
i:
	Fn11865(m, 64, 8434607, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto i
c:
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	e = k
	f = h
	goto g
a:
	return
}
func Fn9962(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, q, c, r, s, t, f, u, g, h, v, w, d, i, x int32
	var e, j, y, b, z, A, B, C, D, k, E, F, G, H, l, n int32
	_ = G
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = Fn11253(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if t&1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if f == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[83]))
	g = *(*int32)(unsafe.Add(a, uint32(u+f)))
	if g != 0 {
		goto h
	}
i:
	v = Fn9563(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if i == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = x
	j = i * 24
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if y == 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if z&64 == 0 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if A == 11 {
		goto k
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = E + 1
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = Fn11301(m, F, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	l = 24
	n = j - l
	if n != 0 {
		e = e + l
		j = n
		goto j
	}
d:
	return
g:
	Fn9523(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		return
	}
a:
	return
b:
	d = c + 132
	goto c
h:
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h != 0 {
		d = h
		goto c
	}
	goto i
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	C = Fn10028(m, b, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto d
	}
	goto f
	goto f
}
func Fn10252(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, c, f, g, n, o, p, h, q, r, s, i, j, t, u int32
	var v, k, w, x int32
	var y, z, A, B, d, e float64
	_ = r
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + l
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 4 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 4 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p <= o {
		goto c
	}
f:
	return l1 + 56
a:
	w = Fn10250(m, l0, l1, c, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	return w
c:
	r = 25491588
	s = *(*int32)(unsafe.Add(a, _consts[102]))
	i = s - 1
	*(*int32)(unsafe.Add(a, _consts[102])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto h
	}
i:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if t == 1 {
		goto j
	}
	k = j
k:
	return k
b:
	if base.F64_gt(e, d) != 0 {
		goto f
	}
	goto c
l:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h != 5 {
		goto m
	}
	A = *(*float64)(unsafe.Add(a, uint32(c)))
	B = *(*float64)(unsafe.Add(a, uint32(b)))
	d = A
	e = B
	goto b
d:
	if f == 5 {
		goto l
	}
	goto a
e:
	if g != 5 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(b)))
	d = base.F64_convert_i32_s(n)
	e = y
	goto b
m:
	if h != 4 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	d = z
	e = base.F64_convert_i32_s(q)
	goto b
h:
	*(*int32)(unsafe.Add(a, _consts[102])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto i
j:
	u = Fn10119(m, l0, j)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		k = u
		goto k
	}
g:
	return 0
}
func Fn10255(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, l, c, f, g, n, o, p, h, q, r, s, i, j, t, u int32
	var v, k, w, x int32
	var y, z, A, B, d, e float64
	_ = r
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + l
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 4 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 4 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p <= o {
		goto c
	}
f:
	return l1 + 56
a:
	w = Fn10250(m, l0, l1, c, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	return w
c:
	r = 25491588
	s = *(*int32)(unsafe.Add(a, _consts[102]))
	i = s - 1
	*(*int32)(unsafe.Add(a, _consts[102])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto h
	}
i:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if t == 1 {
		goto j
	}
	k = j
k:
	return k
b:
	if base.F64_gt(e, d) != 0 {
		goto f
	}
	goto c
l:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h != 5 {
		goto m
	}
	A = *(*float64)(unsafe.Add(a, uint32(c)))
	B = *(*float64)(unsafe.Add(a, uint32(b)))
	d = A
	e = B
	goto b
d:
	if f == 5 {
		goto l
	}
	goto a
e:
	if g != 5 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(b)))
	d = base.F64_convert_i32_s(n)
	e = y
	goto b
m:
	if h != 4 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	d = z
	e = base.F64_convert_i32_s(q)
	goto b
h:
	*(*int32)(unsafe.Add(a, _consts[102])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto i
j:
	u = Fn10119(m, l0, j)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		k = u
		goto k
	}
g:
	return 0
}
func Fn10258(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, c, f, g, o, p, q, h, r, s, t, i, j, u int32
	var v, w, k, x, y int32
	var z, A, B, C, d, e float64
	_ = s
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 4 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 4 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q <= p {
		goto c
	}
f:
	return l1 + 56
a:
	x = Fn10250(m, l0, l1, c, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto g
	}
	return x
c:
	s = 25491588
	t = *(*int32)(unsafe.Add(a, _consts[102]))
	i = t - 1
	*(*int32)(unsafe.Add(a, _consts[102])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto h
	}
i:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if u == 1 {
		goto j
	}
	k = j
k:
	return k
b:
	if base.F64_gt(e, d) != 0 {
		goto f
	}
	goto c
l:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h != 5 {
		goto m
	}
	B = *(*float64)(unsafe.Add(a, uint32(c)))
	C = *(*float64)(unsafe.Add(a, uint32(b)))
	d = B
	e = C
	goto b
d:
	if f == 5 {
		goto l
	}
	goto a
e:
	if g != 5 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(b)))
	d = base.F64_convert_i32_s(o)
	e = z
	goto b
m:
	if h != 4 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	d = A
	e = base.F64_convert_i32_s(r)
	goto b
h:
	*(*int32)(unsafe.Add(a, _consts[102])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto i
j:
	v = Fn10119(m, l0, j)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		k = v
		goto k
	}
g:
	return 0
}
func Fn10263(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, c, f, g, n, o, p, h, q, r, s, i, j, t, u int32
	var v, k, w, x int32
	var y, z, A, B, d, e float64
	_ = r
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + l
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 4 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 4 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p < o {
		goto c
	}
g:
	k = l1 + 56
h:
	return k
a:
	w = Fn10261(m, l0, l1, c, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	return w
c:
	r = 25491588
	s = *(*int32)(unsafe.Add(a, _consts[102]))
	i = s - 1
	*(*int32)(unsafe.Add(a, _consts[102])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto i
	}
j:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if t != 1 {
		k = j
		goto h
	}
	u = Fn10119(m, l0, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	return u
b:
	if base.F64_ge(e, d) != 0 {
		goto g
	}
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h != 5 {
		goto l
	}
	A = *(*float64)(unsafe.Add(a, uint32(c)))
	B = *(*float64)(unsafe.Add(a, uint32(b)))
	d = A
	e = B
	goto b
e:
	if f == 5 {
		goto k
	}
	goto a
f:
	if g != 5 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(b)))
	d = base.F64_convert_i32_s(n)
	e = y
	goto b
l:
	if h != 4 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	d = z
	e = base.F64_convert_i32_s(q)
	goto b
i:
	*(*int32)(unsafe.Add(a, _consts[102])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto j
d:
	return 0
}
func Fn10266(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, l, c, f, g, n, o, p, h, q, r, s, i, j, t, u int32
	var v, k, w, x int32
	var y, z, A, B, d, e float64
	_ = r
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + l
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 4 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 4 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p < o {
		goto c
	}
g:
	k = l1 + 56
h:
	return k
a:
	w = Fn10261(m, l0, l1, c, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	return w
c:
	r = 25491588
	s = *(*int32)(unsafe.Add(a, _consts[102]))
	i = s - 1
	*(*int32)(unsafe.Add(a, _consts[102])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto i
	}
j:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if t != 1 {
		k = j
		goto h
	}
	u = Fn10119(m, l0, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	return u
b:
	if base.F64_ge(e, d) != 0 {
		goto g
	}
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h != 5 {
		goto l
	}
	A = *(*float64)(unsafe.Add(a, uint32(c)))
	B = *(*float64)(unsafe.Add(a, uint32(b)))
	d = A
	e = B
	goto b
e:
	if f == 5 {
		goto k
	}
	goto a
f:
	if g != 5 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(b)))
	d = base.F64_convert_i32_s(n)
	e = y
	goto b
l:
	if h != 4 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	d = z
	e = base.F64_convert_i32_s(q)
	goto b
i:
	*(*int32)(unsafe.Add(a, _consts[102])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto j
d:
	return 0
}
func Fn10349(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, h, i, b, o, e, j, p, q, r, c, s, t, u, v int32
	var d, w, f, x, y, g, k, z, A, B int32
	_ = u
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + i
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch o {
	case 0:
		goto e
	default:
		c = b
	case 10:
		goto f
	}
a:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[104])))
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, c, c, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	d = c
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if w == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + y
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	if k&65280 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = m.G0
	m.G0 = B + 32
	return A + 28
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10097(m, i, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	c = b
	goto a
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	j = e + 8
	p = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if p == 0 {
		c = j
		goto a
	}
	Fn10346(m, e, h, l1, l0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		d = j
		goto g
	}
b:
	return 0
}
func Fn10501(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, q, d, f, g, r, b, h, i, s, t, c, u, v, j int32
	var k, w, e, x, l, y, n, z, A int32
	var B int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + q
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if f == 12 {
		goto c
	}
	b = d
	h = f
d:
	if h&255 == 10 {
		goto e
	}
	c = Fn9460(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 111669149698
	B = *(*int64)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	j = c
f:
	k = o + p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if x == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	n = y - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11795(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	return l1 + 28
c:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	b = g
	h = r
	goto d
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	j = t
	goto f
a:
	return 0
}
func Fn10566(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, q, d, f, g, r, s, c, h, i, t, u, j, v, w int32
	var e, x, b, k, l, y, z, A, B, C, n, D, E, F int32
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + q
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + f
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if r == 0 {
		goto e
	}
	c = g
f:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if h == 8 {
		j = d
		goto c
	}
	if h != 10 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	switch t {
	case 0:
		goto g
	default:
	case 8:
		j = i + 8
		goto c
	}
a:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = m.G0
	m.G0 = F + 32
	return E + 28
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10097(m, f, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = 25636024
		goto f
	}
b:
	return 0
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v == 6 {
		goto h
	}
	e = Fn11641(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	b = e
	k = e
i:
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	y = *(*int32)(unsafe.Add(a, uint32(l)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+44))
	m.T0[z].(func(*base.Module, int32, int32, int32))(m, l, k, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if B&64 != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	n = C - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
g:
	Fn10091(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
h:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	b = 0
	k = w
	goto i
}
func Fn10606(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, p, q, h, r, s, t, d, u, i, v, j, w, x, y int32
	var k, z, e, A, l, B, b, C, f, g, D, n, E, F, G int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p == 12 {
		goto e
	}
	h = c
f:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10605(m, h, l0+r, 2, l1, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if u == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	j = v - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11795(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if z == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	l = A - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if C != 12 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if n&65280 == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = E + 1
d:
	Fn11795(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	return G + 28
e:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	h = q
	goto f
a:
	return 0
}
func Fn10627(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, p, q, h, r, s, t, d, u, i, v, j, w, x, y int32
	var k, z, e, A, l, B, b, C, f, g, D, n, E, F, G int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p == 12 {
		goto e
	}
	h = c
f:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10626(m, h, l0+r, 2, l1, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if u == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	j = v - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11795(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if z == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	l = A - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if C != 12 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if n&65280 == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = E + 1
d:
	Fn11795(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	return G + 28
e:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	h = q
	goto f
a:
	return 0
}
func Fn10708(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, p, q, h, r, s, t, d, u, i, v, j, w, x, y int32
	var k, z, e, A, l, B, b, C, f, g, D, n, E, F, G int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p == 12 {
		goto e
	}
	h = c
f:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10707(m, h, l0+r, 2, l1, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if u == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	j = v - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11795(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if z == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	l = A - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if C != 12 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if n&65280 == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = E + 1
d:
	Fn11795(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	return G + 28
e:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	h = q
	goto f
a:
	return 0
}
func Fn10841(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, e, p, c, h, q, r, s, t, u, v, w, x, y, z, A int32
	var B, f, i, j, C, k, l, D, E, F, n, b, G, H, I, J int32
	var K, L, d, N, O, P, g int32
	o = m.G0
	e = o - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + p
e:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if h == 6 {
		goto f
	}
	switch h {
	case 0:
		goto g
	default:
		f = c
	case 7:
		goto h
	case 8:
		goto i
	case 10:
		goto j
	}
k:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i == 10 {
		goto l
	}
	k = f
	l = i
m:
	switch l&255 - 2 {
	case 0, 1, 16:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	case 6:
		goto s
	case 7:
		goto t
	case 8, 9, 13, 15:
		goto u
	case 10:
		goto v
	case 11:
		goto w
	case 12:
		goto x
	case 14:
		goto y
	case 17:
		goto z
	default:
		n = 8710061
	}
A:
	b = n
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	Fn11869(m, 0, 8838090, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = H
c:
	m.G0 = e + 16
	return g
d:
	if d == 0 {
		goto B
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = P + 28
	goto c
f:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = Fn10839(m, I, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	d = K
	goto d
g:
	Fn10093(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[57]))
	if A == 0 {
		f = 25636024
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = B
	goto c
j:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	c = y + 8
	goto e
h:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = Fn10837(m, u, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	d = w
	goto d
i:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = Fn10840(m, q, r)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		d = s
		goto d
	}
b:
	return 0
n:
	n = 8704188
	goto A
u:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	b = 8493834
	goto a
y:
	b = 8894789
	goto a
x:
	b = 8890053
	goto a
r:
	b = 8414624
	goto a
w:
	b = 8837936
	goto a
v:
	b = 8838188
	goto a
t:
	b = 8868385
	goto a
q:
	b = 8757634
	goto a
p:
	b = 8493975
	goto a
o:
	b = 8459706
	goto a
s:
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	b = F + 16
	goto a
l:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	l = C
	goto m
B:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = N
	goto c
}
func Fn10885(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, d, e, k, f, l, n, o, p, q, r, s, g, t, h int32
	var u, v, w, c, x, y, z, A, B, i int32
	_ = z
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f&65280 != 0 {
		goto d
	}
e:
	if f&255 != 11 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = Fn10028(m, b, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if s == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	h = t - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = w
f:
	m.G0 = b + 32
	return i
d:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n + 1
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2147483392
	c = *(*int32)(unsafe.Add(a, uint32(l)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x&64 == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	z = Fn9946(m, b)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(l0)))
		i = B + 28
		goto f
	}
b:
	return 0
g:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
	goto h
}
func Fn10919(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, d, h, i, j, y, z, g, e, k, l, A, c, n, o, p int32
	var B, q, r, C, D, E, s, b, F, G, H, t, I, u, J, K int32
	var f, L, N, v, O, w int32
	x = m.G0
	d = x - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + h
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if j == 0 {
		goto c
	}
	g = j
	e = i
d:
	k = g & 255
	if k == 8 {
		t = e
		goto b
	}
	if k == 10 {
		goto e
	}
	c = e
	n = g
f:
	if n&255 == 8 {
		t = c
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 10 {
		goto g
	}
	q = c
	r = o
h:
	switch r&255 - 2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	case 8, 9, 13, 15:
		goto q
	case 10:
		goto r
	case 11:
		goto s
	case 12:
		goto t
	case 14:
		goto u
	case 16:
		goto v
	case 17:
		goto w
	default:
		s = 8710061
	}
x:
	b = s
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn11871(m, 8566236, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto y
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = H
z:
	m.G0 = d + 16
	return w
c:
	Fn10097(m, h, l0)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
		g = z
		e = 25636024
		goto d
	}
y:
	return 0
b:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + I
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+16))
	f = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if L&64 != 0 {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = N + 1
	v = 262
B:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = v
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = O + 28
	goto z
e:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	c = l + 8
	n = A
	goto f
v:
	s = 8704188
	goto x
j:
	b = 8779819
	goto a
i:
	b = 8799752
	goto a
q:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	b = 8493834
	goto a
u:
	b = 8894789
	goto a
t:
	b = 8890053
	goto a
n:
	b = 8414624
	goto a
s:
	b = 8837936
	goto a
r:
	b = 8838188
	goto a
p:
	b = 8868385
	goto a
m:
	b = 8757634
	goto a
l:
	b = 8493975
	goto a
k:
	b = 8459706
	goto a
o:
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	b = E + 16
	goto a
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	q = p + 8
	r = B
	goto h
A:
	v = 6
	goto B
}
func Fn10994(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, c, i, j, A, k, l, n, B, b, d, o, C, D, E, p int32
	var F, q, G, r, s, e, H, I, t, g, f, J, K, L, u, v int32
	var N, O, P, w, Q, x, R, y, S, T, h int32
	_, _ = K, O
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + z
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch i - 4 {
	case 0:
		n = c
		goto b
	default:
		k = c
		l = i
	case 6:
		goto f
	}
g:
	if l&255 == 4 {
		n = k
		goto b
	}
	return l1 + 28
b:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(B)))
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	o = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if C&4 != 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q+(G|d)<<2)))
	if r == -1 {
		g = o
		goto a
	}
	s = r
i:
	e = s + q
	H = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if H != d {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if I != 0 {
		goto c
	}
	f = e
d:
	if f != 0 {
		goto j
	}
	O = 25491588
	P = *(*int32)(unsafe.Add(a, _consts[102]))
	w = P - 1
	*(*int32)(unsafe.Add(a, _consts[102])) = w
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if w == 0 {
		goto k
	}
l:
	x = l1 + Q
	R = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if R != 1 {
		h = x
		goto e
	}
	y = x
m:
	S = Fn10119(m, l0, y)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto n
	}
	h = S
e:
	return h
f:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	l = A
	goto g
a:
	f = g
	goto d
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(d) < uint32(D) {
		goto o
	}
p:
	f = 0
	goto d
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = E + d<<4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if F != 0 {
		g = p
		goto a
	}
	goto p
q:
	g = o
	goto a
c:
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t != -1 {
		s = t
		goto i
	}
	goto q
j:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = 25491588
	L = *(*int32)(unsafe.Add(a, _consts[102]))
	u = L - 1
	*(*int32)(unsafe.Add(a, _consts[102])) = u
	if u == 0 {
		goto r
	}
s:
	v = l1 + J
	N = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if N == 1 {
		y = v
		goto m
	}
	h = v
	goto e
r:
	*(*int32)(unsafe.Add(a, _consts[102])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto s
k:
	*(*int32)(unsafe.Add(a, _consts[102])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
n:
	return 0
}
func Fn10996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, c, n, o, F, p, q, r, G, s, b, t, H, I, g, h int32
	var J, u, i, v, d, e, K, w, L, N, x, j, y, k, f, O int32
	var P, Q, z, A, R, S, T, B, U, C, V, D, W, X, l int32
	_, _, _ = H, P, S
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + E
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch n - 6 {
	case 0:
		r = c
		goto b
	default:
		p = c
		q = n
	case 4:
		goto f
	}
g:
	if q&255 == 6 {
		r = p
		goto b
	}
	return l1 + 28
b:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(a, uint32(G)))
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t == 0 {
		goto h
	}
	g = t
i:
	h = *(*int32)(unsafe.Add(a, uint32(s)+16))
	J = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = *(*int32)(unsafe.Add(a, uint32(h+(J|g)<<2)))
	if u == -1 {
		goto j
	}
	i = u + h
	v = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if v == b {
		k = i
		goto c
	}
	d = i
	e = v
k:
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if K != g {
		goto a
	}
	if e == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w != L {
		goto a
	}
	N = Fn27942(m, e+16, b+16, w)
	a = m.M
	if N == 0 {
		k = d
		goto c
	}
a:
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x == -1 {
		goto l
	}
	j = x + h
	y = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if y != b {
		d = j
		e = y
		goto k
	}
	k = j
c:
	f = k
d:
	if f != 0 {
		goto m
	}
	S = 25491588
	T = *(*int32)(unsafe.Add(a, _consts[102]))
	B = T - 1
	*(*int32)(unsafe.Add(a, _consts[102])) = B
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if B == 0 {
		goto n
	}
o:
	C = l1 + U
	V = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if V != 1 {
		l = C
		goto e
	}
	D = C
p:
	W = Fn10119(m, l0, D)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto q
	}
	l = W
e:
	return l
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	p = o + 8
	q = F
	goto g
h:
	H = Fn11765(m, b)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = I
	goto i
j:
	f = 0
	goto d
l:
	f = 0
	goto d
m:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	P = 25491588
	Q = *(*int32)(unsafe.Add(a, _consts[102]))
	z = Q - 1
	*(*int32)(unsafe.Add(a, _consts[102])) = z
	if z == 0 {
		goto r
	}
s:
	A = l1 + O
	R = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if R == 1 {
		D = A
		goto p
	}
	l = A
	goto e
r:
	*(*int32)(unsafe.Add(a, _consts[102])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto s
n:
	*(*int32)(unsafe.Add(a, _consts[102])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
q:
	return 0
}
func Fn11022(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, L, b, c, s, d, i, t, N, u, j, v, e, f, O, w int32
	var P, Q, x, k, y, l, n, R, g, z, S, T, U, A, V, B int32
	var W, C, D, h, X, Y, E, o, p, q, Z, aa, ab, F, G, ac int32
	var ad, ae, H, af, I, ag, J, ah, ai, r int32
	_, _ = aa, ad
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(L)))
	c = K
k:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s != 10 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	c = R + 8
	goto k
a:
	return r
d:
	ah = Fn10119(m, l0, J)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto m
	}
	r = ah
	goto a
e:
	ad = 25491588
	ae = *(*int32)(unsafe.Add(a, _consts[102]))
	H = ae - 1
	*(*int32)(unsafe.Add(a, _consts[102])) = H
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if H == 0 {
		goto n
	}
o:
	I = l1 + af
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if ag != 1 {
		r = I
		goto a
	}
	J = I
	goto d
f:
	if q == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	aa = 25491588
	ab = *(*int32)(unsafe.Add(a, _consts[102]))
	F = ab - 1
	*(*int32)(unsafe.Add(a, _consts[102])) = F
	if F == 0 {
		goto p
	}
q:
	G = l1 + Z
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if ac != 0 {
		J = G
		goto d
	}
	r = G
	goto a
r:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	z = 0
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if S&4 != 0 {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B+(W|g)<<2)))
	if C == -1 {
		o = z
		goto b
	}
	D = C
t:
	h = D + B
	X = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if X != g {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if Y != 0 {
		goto g
	}
	p = h
h:
	q = p
	goto f
l:
	switch s - 4 {
	case 0:
	default:
		goto e
	case 2:
		goto u
	}
	goto r
u:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(i+(t|N)<<2)))
	if u == -1 {
		goto v
	}
	j = u + i
	v = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if v == d {
		l = j
		goto i
	}
	e = j
	f = v
w:
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if O != t {
		goto c
	}
	if f == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w != P {
		goto c
	}
	Q = Fn27942(m, f+16, d+16, w)
	a = m.M
	if Q == 0 {
		l = e
		goto i
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if x == -1 {
		goto x
	}
	k = x + i
	y = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if y != d {
		e = k
		f = y
		goto w
	}
	l = k
i:
	n = l
j:
	q = n
	goto f
v:
	n = 0
	goto j
x:
	n = 0
	goto j
b:
	p = o
	goto h
s:
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(g) < uint32(T) {
		goto y
	}
z:
	p = 0
	goto h
y:
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A = U + g<<4
	V = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if V != 0 {
		o = A
		goto b
	}
	goto z
A:
	o = z
	goto b
g:
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if E != -1 {
		D = E
		goto t
	}
	goto A
p:
	*(*int32)(unsafe.Add(a, _consts[102])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto q
n:
	*(*int32)(unsafe.Add(a, _consts[102])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
m:
	return 0
}
func Fn11224(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, c, f, k, l, n, o, d, p, e, q, g, r, s, h int32
	var t, u, v, i, w, x int32
	_, _ = r, t
	j = m.G0
	b = j - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if c == 0 {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = f
	k = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = l1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	switch n {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	h = o
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	t = Fn11299(m, h, l0, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	i = v + 1
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+132)) = i
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	x = w | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(x)
	m.G0 = b + 16
	return
d:
	d = Fn9462(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	Fn11252(m, d, e, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	r = Fn11299(m, d, g, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+136)) = d
	h = d
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+136)) = l0
	i = 1
	goto f
a:
	return
}
func Fn11251(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, D, s, E, F, G, g, h, H, t, i, u, c, d, I int32
	var j, J, k, l, n, v, w, x, o, y, p, z, q, A, r, K int32
	var e, B, L, C, N int32
	f = 0
	b = Fn11703(m, l1, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s == 0 {
		goto g
	}
	g = s
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(h+(H|g)<<2)))
	if t == -1 {
		e = f
		goto c
	}
	i = t + h
	u = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if u == b {
		r = i
		goto d
	}
	c = i
	d = u
i:
	if d == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if I != g {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j != J {
		goto a
	}
	k = 0
	if j == k {
		p = k
		goto e
	}
	l = d + 16
	n = b + 16
	v = j
j:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if w == x {
		goto k
	}
	p = w - x
e:
	if p == 0 {
		r = c
		goto d
	}
a:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z == -1 {
		e = f
		goto c
	}
	q = z + h
	A = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if A != b {
		c = q
		d = A
		goto i
	}
	r = q
d:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	e = K
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if B&64 != 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	C = L - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto f
	}
	if B&128 != 0 {
		goto l
	}
	Fn9438(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
f:
	return e
b:
	return 0
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = Fn11766(m, b+16, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = G
	goto h
k:
	o = 1
	y = v - o
	if y != 0 {
		l = l + o
		n = n + o
		v = y
		goto j
	}
	p = k
	goto e
l:
	Fn27978(m, b)
	a = m.M
	return e
}
func Fn11347(m *base.Module, l0 int32) int32 {
	var a, b int32
	if l0&4 != 0 {
		a = 8788201
	} else {
		a = 8905830
	}
	if l0&1 != 0 {
		b = 8968932
	} else {
		b = a
	}
	return b
}
func Fn11566(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, g, h, i, j, p, e, k, q, c, r, s, t, u int32
	var l, v, f, w, x, n, y, z, A, B, C, D int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(d)+248))
	if g != 0 {
		goto e
	}
	Fn11561(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h&65280 == 0 {
		c = l1
		goto c
	}
	if h&255 == 10 {
		goto f
	}
	e = l1
g:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
	c = e
c:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	f = 0
	Fn10032(m, v, l0, d, f, l, b, f, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = x - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if A&-1008 == 0 {
		goto i
	}
d:
	Fn11796(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = i + 8
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if p == 0 {
		c = j
		goto c
	}
	e = j
	goto g
a:
	return
h:
	Fn11591(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
i:
	Fn11207(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn11779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, b, e, c, n, f, g, h, o, i, p, j, q int32
	var d, k int64
	l = m.G0
	b = l - 32
	m.G0 = b
	d = base.I64_extend_i32_u(l3) + base.I64_extend_i32_u(l1)
	if uint64(d) < 4294967296 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	i = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	Fn11865(m, i, 9228203, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l5
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(d)
	j = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	Fn11865(m, j, 9228203, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = d + base.I64_extend_i32_u(l5)
	if 4294967296 <= uint64(k) {
		goto c
	}
	e = base.I32_wrap_i64(k)
	c = Fn9485(m, e&-8+24)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	f = c + 16
	if l1 != 0 {
		goto d
	}
e:
	g = l1 + f
	if l3 != 0 {
		goto f
	}
g:
	h = g + l3
	if l5 != 0 {
		goto h
	}
i:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(h+l5))) = uint8(o)
	m.G0 = b + 32
	return c
a:
	return 0
d:
	base.MemoryCopy(m, f, l0, l1)
	goto e
f:
	base.MemoryCopy(m, g, l2, l3)
	goto g
h:
	base.MemoryCopy(m, h, l4, l5)
	goto i
}
func Fn11821(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, d, h, w, i, j, x, k, l, y, c, n, e, z, o, A int32
	var p, B, C, D, q, E, r, F, s, t, f, G, H, u, g, b int32
	var I, J, K, L, N, O, P, Q int32
	var R int64
	_ = P
	v = m.G0
	d = v - 16
	m.G0 = d
	if l1 == 0 {
		goto f
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if i == 10 {
		goto g
	}
	k = l1
	l = i
h:
	if l&255 != 8 {
		goto i
	}
	c = l0 - 48
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	e = int32(uint32(n) >> 3)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if z != 0 {
		goto j
	}
k:
	p = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if B&4 != 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(r+(F|e)<<2)))
	if s == -1 {
		g = p
		goto c
	}
	t = s
m:
	f = t + r
	G = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if G != e {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if H != 0 {
		goto d
	}
	b = f
e:
	if b != 0 {
		goto n
	}
	Fn11809(m, n, c|1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11299(m, c, e, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return
f:
	h = 0
	Fn11869(m, h, 8631161, h)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto b
	}
a:
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	l = x
	goto h
i:
	Fn11871(m, 8491377, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
j:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	goto k
c:
	b = g
	goto e
l:
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(e) < uint32(C) {
		goto o
	}
p:
	b = 0
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = D + e<<4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if E != 0 {
		g = q
		goto c
	}
	goto p
q:
	g = p
	goto c
d:
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if u != -1 {
		t = u
		goto m
	}
	goto q
n:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	Fn11796(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11975(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, f, g, k, h, l, n, o, p, c, q, r, s, t, d int32
	var i, e, u, v, w int32
	_, _ = r, t
	j = m.G0
	b = j - 4128
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[106]))
	if f == -2 {
		goto b
	}
	h = f
c:
	l = *(*int32)(unsafe.Add(a, _consts[107]))
	if l == -2 {
		goto d
	}
	c = h
e:
	if c < 0 {
		goto a
	}
	q = Fn12018(m, c, l0, l1)
	a = m.M
	if q != l1 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, _consts[107]))
	if d < 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = 1
	i = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	e = 0
	u = Fn12025(m, d+i, b+12, e, e, b+4112)
	a = m.M
	if u <= e {
		goto a
	}
g:
	v = *(*int32)(unsafe.Add(a, _consts[107]))
	w = Fn12017(m, v, b+8, 4)
	a = m.M
	if 0 < w {
		goto g
	}
a:
	m.G0 = b + 4128
	return
b:
	g = Fn11990(m, 9067451, 268435456)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, _consts[106])) = g
		h = g
		goto c
	}
h:
	return
d:
	n = Fn11990(m, 9067470, 67108864)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = n
	p = *(*int32)(unsafe.Add(a, _consts[106]))
	c = p
	goto e
f:
	r = 25492664
	s = *(*int32)(unsafe.Add(a, _consts[106]))
	t = Fn12021(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[106])) = -1
	goto a
}
func Fn12022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, d, o, p, e, q, h, i, j, r, f, b, s, k, t, g int32
	var u, l, v, w, x, y, z, c int32
	n = m.G0
	d = n - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2 + 4
	if uint32(l1-5) <= 1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l0 < 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[110]))
	if q <= l0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, _consts[111]))
	if h == 0 {
		goto g
	}
	i = h + l0*20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 <= j {
		f = j
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if r != 1 {
		f = l0
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = 8
	f = -1
c:
	b = f
b:
	if 0 <= b {
		goto h
	}
i:
	c = -1
a:
	m.G0 = d + 16
	return c
d:
	o = Fn12034(m, l0)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		c = o
		goto a
	}
	return 0
e:
	b = l0
	goto b
f:
	b = l0
	goto b
g:
	b = l0
	goto b
h:
	s = *(*int32)(unsafe.Add(a, _consts[112]))
	if b < s {
		goto j
	}
k:
	l = 0
	v = *(*int32)(unsafe.Add(a, _consts[114]))
	if b != v {
		goto l
	}
	switch l1 - 7 {
	case 0:
		goto m
	case 1, 2:
		c = l
		goto a
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	x = Fn27699(m, b, l1, d)
	a = m.M
	c = x
	goto a
n:
	switch l1 - 1 {
	case 0, 1:
		c = k
		goto a
	case 2:
		goto o
	case 3:
		goto p
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = 28
	goto i
j:
	k = 0
	t = *(*int32)(unsafe.Add(a, _consts[113]))
	g = t + b*12
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if u != 0 {
		goto n
	}
	goto k
m:
	w = 2
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(w)
	c = l
	goto a
p:
	z = int32(uint32(e)>>2) & 1
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(z)
	c = k
	goto a
o:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	c = y<<2&4 | 335544320
	goto a
}
func Fn12040(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, n, o, g, h, i, p, c, b, e, j, q, f, k, l int32
	_ = n
	d = 0
	n = base.B2i32(l0 < d)
	if l0 < d {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[110]))
	if o <= l0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[111]))
	if g == 0 {
		goto e
	}
	h = g + l0*20
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 <= i {
		c = i
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if p != 1 {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = 8
	return 0
c:
	return l
a:
	b = Fn27977(m, 40)
	a = m.M
	if b != 0 {
		goto f
	}
	k = 0
g:
	l = k
	goto c
b:
	if l0 < d {
		l = d
		goto c
	}
	c = l0
	goto a
e:
	c = l0
	goto a
f:
	e = Fn27977(m, 4096)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto h
	}
	j = Fn27716(m, c, e, 4096, 0, b+28)
	a = m.M
	if j != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 17592186044416
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	f = b
d:
	k = f
	goto g
h:
	Fn27978(m, b)
	a = m.M
	f = 0
	goto d
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn27978(m, q)
	a = m.M
	Fn27978(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[19])) = j
	f = 0
	goto d
}
func Fn12241(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, d, s, e, f, g, q, t, u, h, i, j, v, k, l, n int32
	var r, w, x, o, p, c int32
	a = 0
	if l1 == a {
		c = a
		goto a
	}
	if uint32(l0) <= 65535 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if j == 0 {
		c = a
		goto a
	}
	if j <= 0 {
		c = a
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	k = j - 1
	l = a
c:
	n = int32(uint32(k+l) >> 1)
	r = v + n<<3
	w = *(*int32)(unsafe.Add(b, uint32(r)))
	if uint32(l0) < uint32(w) {
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(r)+4))
	if uint32(l0) <= uint32(x) {
		goto e
	}
	o = k
	p = n + 1
f:
	if p <= o {
		k = o
		l = p
		goto c
	}
g:
	c = 0
a:
	return c
b:
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	if d == 0 {
		c = a
		goto a
	}
	if d <= 0 {
		c = a
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	e = d - 1
	f = a
h:
	g = int32(uint32(e+f) >> 1)
	q = s + g<<2
	t = int32(*(*uint16)(unsafe.Add(b, uint32(q))))
	if l0 < t {
		goto i
	}
	u = int32(*(*uint16)(unsafe.Add(b, uint32(q)+2)))
	if uint32(l0&65535) <= uint32(u) {
		goto j
	}
	h = e
	i = g + 1
k:
	if i <= h {
		e = h
		f = i
		goto h
	}
	goto g
i:
	h = g - 1
	i = f
	goto k
j:
	return 1
d:
	o = n - 1
	p = l
	goto f
e:
	return 1
}
func Fn12515(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, Q, aH, c, aI, R, ai, S, aj, ak, al, aJ, f, am, q, an int32
	var aK, ao, r, aL, b, aM, ap, T, aN, aO, A, U, i, d, B, k int32
	var aP, aq, C, ar, V, W, D, aQ, E, aR, as, X, l, s, Y, at int32
	var au, aS, aT, t, u, F, av, g, aU, aw, aV, aW, Z, aX, aa, aY int32
	var ax, aZ, h, ay, ab, a0, a1, G, ac, j, e, H, n, a2, az, I int32
	var aA, ad, ae, J, a3, K, a4, aB, af, o, v, ag, aC, aD, a5, a6 int32
	var w, x, L, aE, y, a7, ah, aF, aG, N, O, P, a8, a9, ba int32
	var z int64
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	Q = -1
	aH = *(*int32)(unsafe.Add(a, _consts[115]))
	c = m.T0[aH].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if c == 0 {
		goto u
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = R
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	ai = 9214126
	if l0 == R {
		goto e
	}
	S = Fn27955(m, ai)
	a = m.M
	if S <= 0 {
		goto v
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aj == 0 {
		goto e
	}
	ak = 0
	if ak < S {
		goto w
	}
	al = ak
x:
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	f = l0
	am = aj
y:
	if am&255 != aJ {
		goto i
	}
	if f == ai {
		goto z
	}
	q = 0
A:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f+q))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[116]))))
	if an != aK {
		goto i
	}
	if q == al-1 {
		goto B
	}
	if an != 0 {
		q = q + 1
		goto A
	}
	r = f
b:
	if r == 0 {
		goto C
	}
	ax = Fn12495(m, c, l0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if ax != 0 {
		N = c
		O = p
		P = ax
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ay = 0
	if h == ay {
		goto j
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ab != 0 {
		goto D
	}
j:
	ah = p
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	aF = ah
	aG = 0
E:
	N = 0
	O = aF
	P = aG
f:
	Fn12496(m, N)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[a9].(func(*base.Module, int32))(m, O)
	a = m.M
	ba = m.ExcPending
	if ba == 0 {
		return P
	}
a:
	return 0
u:
	aF = p
	aG = Q
	goto E
e:
	r = R
	goto b
v:
	r = l0
	goto b
w:
	al = S
	goto x
i:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ao != 0 {
		f = f + 1
		am = ao
		goto y
	}
	goto e
z:
	r = f
	goto b
B:
	r = f
	goto b
C:
	aL = *(*int32)(unsafe.Add(a, _consts[117]))
	b = m.T0[aL].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if b == 0 {
		goto F
	}
	ap = 0
	if b == ap {
		goto l
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if T != 0 {
		goto G
	}
l:
	aW = Fn27955(m, b)
	a = m.M
	Z = aW + 1
	aX = *(*int32)(unsafe.Add(a, _consts[115]))
	aa = m.T0[aX].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aa
	if aa == 0 {
		N = c
		O = b
		P = Q
		goto f
	}
	if Z == 0 {
		ah = b
		goto k
	}
	base.MemoryCopy(m, aa, b, Z)
	ah = b
	goto k
F:
	N = c
	O = 0
	P = Q
	goto f
G:
	if T == 47 {
		goto H
	}
	A = b
	U = T
I:
	if U&255 == 0 {
		g = A
		goto c
	}
	i = A
	d = A
	B = U
	k = ap
m:
	switch B&255 - 46 {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
n:
	X = k + 1
L:
	l = i
	s = d + 1
	Y = B
M:
	at = Y & 255
	if at != 0 {
		goto N
	}
	t = l
	u = s - 1
	F = X
g:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if av != 0 {
		i = t
		d = u
		B = av
		k = F
		goto m
	}
	g = t
c:
	if uint32(b) < uint32(g) {
		aw = g
		goto O
	}
	aU = 46
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aU)
	aw = g + 1
O:
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(aV)
	goto l
H:
	aN = 47
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aN)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	A = b + 1
	U = aO
	goto I
J:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch aq - 46 {
	case 0:
		goto P
	case 1:
		as = 2
		goto o
	default:
	}
	if aq == 0 {
		g = i
		goto c
	}
	goto n
K:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	d = d + 1
	B = aP
	goto m
o:
	t = i
	u = d + as
	F = k
	goto g
P:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if C != 0 {
		goto Q
	}
	ar = 0
R:
	if ar != 0 {
		goto n
	}
	if 0 < k {
		goto S
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aR != 47 {
		X = k
		goto L
	}
	if C == 0 {
		g = i
		goto c
	}
	as = 3
	goto o
Q:
	ar = base.B2i32(C != 47)
	goto R
S:
	V = i - 1
	if uint32(V) <= uint32(b) {
		E = V
		goto p
	}
	W = V
T:
	D = W - 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aQ == 47 {
		E = W
		goto p
	}
	if uint32(b) < uint32(D) {
		W = D
		goto T
	}
	E = D
p:
	if C == 0 {
		g = E
		goto c
	}
	t = E
	u = d + 3
	F = k - 1
	goto g
U:
	aT = 47
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aT)
	t = l + 1
	u = s
	F = X
	goto g
N:
	if at == 47 {
		goto U
	}
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(Y)
	au = 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	l = l + au
	s = s + au
	Y = aS
	goto M
D:
	if ab == 47 {
		goto V
	}
	G = h
	ac = ab
W:
	if ac&255 == 0 {
		y = G
		goto d
	}
	j = G
	e = G
	H = ac
	n = ay
q:
	switch H&255 - 46 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
r:
	af = n + 1
Z:
	o = j
	v = e + 1
	ag = H
aa:
	aC = ag & 255
	if aC != 0 {
		goto ab
	}
	w = o
	x = v - 1
	L = af
h:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aE != 0 {
		j = w
		e = x
		H = aE
		n = L
		goto q
	}
	y = w
d:
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(a7)
	goto j
V:
	a0 = 47
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(a0)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	G = h + 1
	ac = a1
	goto W
X:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch az - 46 {
	case 0:
		goto ac
	case 1:
		aB = 2
		goto s
	default:
	}
	if az == 0 {
		y = j
		goto d
	}
	goto r
Y:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	e = e + 1
	H = a2
	goto q
s:
	w = j
	x = e + aB
	L = n
	goto h
ac:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if I != 0 {
		goto ad
	}
	aA = 0
ae:
	if aA != 0 {
		goto r
	}
	if 0 < n {
		goto af
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if a4 != 47 {
		af = n
		goto Z
	}
	if I == 0 {
		y = j
		goto d
	}
	aB = 3
	goto s
ad:
	aA = base.B2i32(I != 47)
	goto ae
af:
	ad = j - 1
	if uint32(ad) <= uint32(h) {
		K = ad
		goto t
	}
	ae = ad
ag:
	J = ae - 1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if a3 == 47 {
		K = ae
		goto t
	}
	if uint32(h) < uint32(J) {
		ae = J
		goto ag
	}
	K = J
t:
	if I == 0 {
		y = K
		goto d
	}
	w = K
	x = e + 3
	L = n - 1
	goto h
ah:
	a6 = 47
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(a6)
	w = o + 1
	x = v
	L = af
	goto h
ab:
	if aC == 47 {
		goto ah
	}
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ag)
	aD = 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	o = o + aD
	v = v + aD
	ag = a5
	goto aa
}
func Fn12534(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, v, f, w, c, x, b, y, n, d, o, e, p, q, z, r int32
	var A, g, h, B, C, s, D, E, F, G, H, I, J, K, i, L int32
	var N, O, j, t, P, k int32
	var u int64
	l = 0
	v = m.G0
	f = v - 16
	m.G0 = f
	if l0 != 0 {
		goto h
	}
	c = l
i:
	x = *(*int32)(unsafe.Add(a, _consts[115]))
	b = m.T0[x].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if b == 0 {
		k = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	if l1 != 0 {
		goto j
	}
k:
	k = b
c:
	m.G0 = f + 16
	return k
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	c = w
	goto i
a:
	return 0
d:
	Fn12535(m, l0, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = 0
	goto c
j:
	n = f + 12
	d = 0
	if l1 == d {
		g = d
		goto b
	}
	if n == 0 {
		g = d
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if o == 58 {
		g = d
		goto b
	}
	e = d
	p = o
l:
	q = p & 255
	if q == 0 {
		goto e
	}
	if q != 58 {
		goto m
	}
	r = l1 + e + 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if A == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	h = r
n:
	if h == 0 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if c == 0 {
		goto p
	}
	H = Fn12158(m, c, l1, s)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	J = Fn12158(m, c, h, -1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = J
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if L != 0 {
		t = i
		goto f
	}
	goto d
f:
	if t == 0 {
		goto d
	}
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	t = j
	goto f
r:
	N = Fn12158(m, c, l1, -1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = N
	goto g
b:
	h = g
	goto n
e:
	g = 0
	goto b
m:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e+(l1+1)))))
	e = e + 1
	p = z
	goto l
o:
	if c != 0 {
		goto r
	}
	B = Fn12622(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = B
	goto g
p:
	D = Fn12621(m, l1, s)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	F = Fn12622(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = F
	goto q
}
func Fn12691(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, p, Y, j, u, Z, v, w, r, x, y, z, aa, ab, f, A int32
	var ac, k, ad, ae, B, af, C, d, D, E, s, F, G, H, ag, ah int32
	var g, I, ai, l, aj, ak, J, al, K, e, L, N, t, O, P, Q int32
	var am, an, h, R, ao, n, ap, aq, S, ar, T, i, o, q, U, V int32
	var W, X, as, at, b int32
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if p == 0 {
		b = c
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(p)+52)))
	if Y&1 != 0 {
		b = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if j == 0 {
		b = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if u == 0 {
		b = c
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if Z != 0 {
		b = c
		goto a
	}
	v = 9016878
	w = 0
	if j == w {
		goto f
	}
	r = Fn27955(m, v)
	a = m.M
	if r <= 0 {
		goto m
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if x == 0 {
		goto f
	}
	y = 0
	if y < r {
		goto n
	}
	z = y
o:
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[119]))))
	f = j
	A = x
p:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(A&255)+uint32(_consts[119]))))
	if ac != ab {
		goto i
	}
	if f == v {
		goto q
	}
	k = 0
r:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f+k))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[119]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[118]))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[119]))))
	if ae != af {
		goto i
	}
	if k == z-1 {
		goto s
	}
	if B != 0 {
		k = k + 1
		goto r
	}
	d = f
b:
	if d == 0 {
		b = c
		goto a
	}
	D = 9023053
	E = 0
	if d == E {
		goto g
	}
	s = Fn27955(m, D)
	a = m.M
	if s <= 0 {
		goto t
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if F == 0 {
		goto g
	}
	G = 0
	if G < s {
		goto u
	}
	H = G
v:
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[119]))))
	g = d
	I = F
w:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(I&255)+uint32(_consts[119]))))
	if ai != ah {
		goto j
	}
	if g == D {
		goto x
	}
	l = 0
y:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g+l))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[119]))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[120]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[119]))))
	if ak != al {
		goto j
	}
	if l == H-1 {
		goto z
	}
	if J != 0 {
		l = l + 1
		goto y
	}
	e = g
c:
	if e == 0 {
		b = c
		goto a
	}
	L = 9155297
	N = 0
	if e == N {
		goto h
	}
	t = Fn27955(m, L)
	a = m.M
	if t <= 0 {
		goto A
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if O == 0 {
		goto h
	}
	P = 0
	if P < t {
		goto B
	}
	Q = P
C:
	am = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[119]))))
	h = e
	R = O
D:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(R&255)+uint32(_consts[119]))))
	if ao != an {
		goto k
	}
	if h == L {
		goto E
	}
	n = 0
F:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h+n))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[119]))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[121]))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[119]))))
	if aq != ar {
		goto k
	}
	if n == Q-1 {
		goto G
	}
	if S != 0 {
		n = n + 1
		goto F
	}
	i = h
d:
	if i == 0 {
		b = c
		goto a
	}
	o = 0
H:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(o+(i+8)))))
	if uint32((q-48)&255) < 10 {
		goto e
	}
	if uint32((q|32-97)&255) < 26 {
		goto e
	}
	U = q - 45
	if int32(1)<<(uint(U)%32)&8197 != 0 {
		goto I
	}
	V = 0
J:
	if V != 0 {
		goto e
	}
	if q == 95 {
		goto e
	}
	W = 0
	if o == W {
		b = W
		goto a
	}
	X = Fn12621(m, i+8, o)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto l
	}
	if X != 0 {
		b = X
		goto a
	}
	Fn12324(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto l
	}
	b = 0
a:
	return b
f:
	d = w
	goto b
m:
	d = j
	goto b
n:
	z = r
	goto o
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if C != 0 {
		f = f + 1
		A = C
		goto p
	}
	goto f
q:
	d = f
	goto b
s:
	d = f
	goto b
g:
	e = E
	goto c
t:
	e = d
	goto c
u:
	H = s
	goto v
j:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if K != 0 {
		g = g + 1
		I = K
		goto w
	}
	goto g
x:
	e = g
	goto c
z:
	e = g
	goto c
h:
	i = N
	goto d
A:
	i = e
	goto d
B:
	Q = t
	goto C
k:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if T != 0 {
		h = h + 1
		R = T
		goto D
	}
	goto h
E:
	i = h
	goto d
G:
	i = h
	goto d
e:
	o = o + 1
	goto H
I:
	V = base.B2i32(uint32(U) <= 13)
	goto J
l:
	return 0
}
func Fn12741(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, p, q, i, d, r, j, k, s, t, u, e, l, n, f, g int32
	var v, w, x, y, b, c, o, z int32
	_, _ = s, x
	h = 0
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < h {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i != 2 {
		goto e
	}
	o = h
f:
	z = m.G0
	m.G0 = z + 32
	return o
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if d == 0 {
		goto g
	}
	if i != 4 {
		goto h
	}
	e = d
i:
	l = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if l != 0 {
		goto j
	}
	n = 1
	f = 2
	g = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if g == 0 {
		b = n
		c = f
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if v == 9 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	w = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = w - 1
	x = Fn12741(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	b = n
	c = f
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	o = b
	goto f
b:
	b = 1
	c = 0
	goto a
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if j != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = j
		goto b
	}
	b = 0
	c = 2
	goto a
h:
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if k != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	s = Fn12729(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	e = u
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = k
	goto b
c:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l
	goto b
k:
	b = 0
	c = f
	goto a
}
func Fn12770(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, o, h, i, j, p, q, k, r, l, s, n, t, u, b int32
	var v, w, x, e, f, c int32
	d = -1
	if l0 == 0 {
		c = d
		goto b
	}
	if l1 == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		c = d
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if l != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if n != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	b = Fn12882(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = b
	if b == 0 {
		c = d
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if w == 0 {
		goto j
	}
k:
	if b != 0 {
		goto l
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = 0
	e = 8
	f = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l0+e))) = f
	c = 0
b:
	return c
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if g != 0 {
		goto m
	}
n:
	h = 124
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if j == i {
		e = h
		f = i
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if p == 0 {
		goto o
	}
p:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = k
	e = h
	f = k
	goto d
m:
	Fn12826(m, g)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
		goto n
	}
a:
	return 0
o:
	Fn12883(m, j)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto p
f:
	Fn12826(m, l)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	goto g
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if t == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto i
q:
	Fn12883(m, n)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto r
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if x == 0 {
		goto c
	}
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8856
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	goto c
}
func Fn13066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, o, p, f, q, g, r, s, b, t, u, v, w, x, h, y int32
	var z, c, A, B, i, C, D, E, j, F, k, G, H, l, d, I int32
	var e, J, K, L int32
	n = Fn12622(m, 9272111)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = p - 1000
	if uint32(f) <= 11 {
		goto c
	}
	g = 8592920
d:
	r = Fn12636(m, n, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = Fn12636(m, r, 8875420)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	switch l3 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		h = b
	}
g:
	y = Fn12636(m, h, 8688724)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
h:
	if l4 != 0 {
		goto i
	}
	i = c
j:
	C = Fn12636(m, i, 9272110)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = E - 1000
	if uint32(j) <= 11 {
		goto k
	}
	k = 8592920
l:
	G = Fn12636(m, C, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l5 != 0 {
		goto m
	}
	l = 9272111
n:
	d = Fn12636(m, G, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = 0
	Fn12955(m, l0, 1717, l1, 0, d, e, e, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if d != 0 {
		goto o
	}
b:
	return
a:
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[122])))
	g = q
	goto d
e:
	w = Fn12636(m, b, 8632284)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto g
f:
	u = Fn12636(m, b, 8688735)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
	goto h
i:
	A = Fn12636(m, c, 8632281)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = A
	goto j
k:
	F = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[122])))
	k = F
	goto l
m:
	l = 8812439
	goto n
o:
	K = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[K].(func(*base.Module, int32))(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13111(m *base.Module, l0 int32) int32 {
	c := m.M
	var f, p, g, d, a, h, i, q, e, r, s, t, u, j, k, v int32
	var b, l, w, x, y, z, n, o, A int32
	f = 1
	p = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	g = p & 15
	if uint32(g) <= uint32(f) {
		goto a
	}
	d = g
b:
	a = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if a <= 0 {
		goto c
	}
	b = a - 1
	l = 100
	w = base.I32_div_u_s(b, l)
	x = base.I32_div_u_s(b, int32(400))
	y = base.I32_rem_u_s(a, l)
	if a&3 == 0 {
		goto d
	}
e:
	z = base.I32_rem_u_s(a, int32(400))
	if z != 0 {
		goto f
	}
	n = 23298800
g:
	o = n
h:
	A = *(*int32)(unsafe.Add(c, uint32(o+d<<2-4)))
	return int32(uint32(b)>>2) - w + x + b*365 + A
a:
	d = f
	goto b
c:
	h = 0
	i = h - a
	q = base.I32_rem_u_s(i, int32(100))
	e = a + 1
	r = base.I32_div_s(e, int32(400))
	s = base.I32_div_s(e, int32(-100))
	t = base.I32_div_s(e, int32(4))
	if a&3 == h {
		goto i
	}
j:
	u = base.I32_rem_u_s(i, int32(400))
	if u != 0 {
		goto k
	}
	j = 23298800
l:
	k = j
m:
	v = *(*int32)(unsafe.Add(c, uint32(k+d<<2-4)))
	return v + (t + a*365 + s + r)
i:
	if q != 0 {
		k = 23298800
		goto m
	}
	goto j
k:
	j = 23298848
	goto l
d:
	if y != 0 {
		o = 23298800
		goto h
	}
	goto e
f:
	n = 23298848
	goto g
}
func Fn13128(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, e, b, o, p, j, q, r, f, s, c, t, u, g, v, h int32
	var w, x, i, y, z, A, k, B, l, C, D, d int32
	_, _ = o, t
	n = m.G0
	e = n - 32
	m.G0 = e
	if l0 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	f = r
e:
	if f == 0 {
		goto f
	}
	g = -1
	if f == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h = v
h:
	if h == 0 {
		d = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if w != 16 {
		d = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = Fn12618(m, x, 9154651)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if i < 0 {
		d = g
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z != 0 {
		goto i
	}
	l = i
j:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12525(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	d = l
a:
	m.G0 = e + 32
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = 9348769
	b = 0
	o = Fn12213(m, b, b, b, b, b, 25, 1, 3, b, b, b, b, b, 8580213, e)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		d = -1
		goto a
	}
b:
	return 0
d:
	f = 0
	goto e
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 9348441
	c = 0
	t = Fn12213(m, c, c, c, s, c, 25, 1, 3, c, c, c, c, c, 8580213, e+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	d = -1
	goto a
g:
	h = 0
	goto h
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = Fn12618(m, A, 9355080)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if k < 0 {
		d = g
		goto a
	}
	l = i + k
	goto j
}
func Fn13151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, n, d, o, p, e, q, r, s, t, u, f int32
	var v, w, g, x, y, z, A, h, B, C, D, c int32
	i = m.G0
	b = i - 16
	m.G0 = b
	j = Fn12469(m, l1, l2, 8850560, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j < 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e != 0 {
		c = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if q != 0 {
		goto f
	}
g:
	x = Fn12469(m, l1, l2, 0, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x < 0 {
		goto h
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = D
b:
	m.G0 = b + 16
	return c
a:
	return 0
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	d = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn12202(m, n, d, o, 11, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto e
f:
	r = Fn12469(m, l1, l2, 8850592, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r < 0 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g != 0 {
		c = g
		goto b
	}
	goto g
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = t + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	f = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn12202(m, u, f, v, 11, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto j
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	h = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn12202(m, A, h, B, 11, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13182(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, g, b, h, i, j, e, k, l, n, o, f, p, q, r, s int32
	var t, u, c int32
	var v, w, x, y, z, A int64
	d = 0
	if l0 == d {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[115]))
	b = m.T0[g].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		c = d
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch i - 1 {
	case 0, 8:
		goto d
	case 1, 2:
		c = b
		goto b
	case 3:
		goto e
	default:
	case 7:
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[t].(func(*base.Module, int32))(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = 0
b:
	return c
c:
	return 0
a:
	return 0
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	return b
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = Fn13176(m, 0, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	return b
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = Fn12622(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[l].(func(*base.Module, int32))(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
h:
	return b
g:
	q = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[q].(func(*base.Module, int32))(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
}
func Fn13203(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, e, f, s, j, k, t, u, g, v, b, l, n, c, w, o int32
	var p, q, h, r, d int32
	i = 0
	if l0 == i {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if u == 18 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g == 0 {
		b = l1
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch v - 14 {
	case 0:
		goto g
	default:
		d = g
	case 3:
		b = l1
		goto b
	}
a:
	return d
c:
	return 0
d:
	return 0
e:
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		d = i
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch s - 2 {
	case 0, 16:
		d = i
		goto a
	default:
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j == f {
		goto h
	}
	k = f
i:
	t = *(*int32)(unsafe.Add(a, uint32(k)+12))
	return t
h:
	k = j
	goto i
f:
	return 0
b:
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if l == b {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if n != 0 {
		goto k
	}
	p = b
l:
	q = p
m:
	h = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if h == 0 {
		goto n
	}
	if h == l {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if r == 0 {
		q = h
		goto m
	}
	d = r
	goto a
g:
	b = g
	goto b
j:
	return 0
p:
	d = c
	goto a
k:
	c = n
q:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch w - 14 {
	case 0, 3:
		goto r
	default:
		goto p
	}
s:
	p = c
	goto l
r:
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if o != 0 {
		c = o
		goto q
	}
	goto s
n:
	return 0
o:
	return 0
}
func Fn13270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, j, k, l, n, d, t, o, p, e, u, q, f, v, r int32
	var g, w, s, h, x, b int32
	if l0 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto e
	}
	if l1 == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(r-3) < 6 {
		goto b
	}
	switch r - 1 {
	case 0, 19:
		goto b
	default:
		b = 0
	}
a:
	return b
d:
	return 0
e:
	return 0
f:
	c = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if c == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 13 < uint32(j) {
		goto h
	}
	k = int32(1) << (uint(j) % 32)
	if k&2146 == 0 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if u == 1 {
		b = e
		goto a
	}
	q = e
k:
	f = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if f == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if v != 1 {
		q = f
		goto k
	}
	b = f
	goto a
g:
	return 0
h:
	return 0
i:
	l = 0
	if k&8704 == l {
		b = l
		goto a
	}
	if c == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto c
	}
	d = n
m:
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t == 1 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if o != 0 {
		d = o
		goto m
	}
c:
	p = 0
o:
	return p
n:
	p = d
	goto o
j:
	return 0
l:
	return 0
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if g == 0 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if w == 1 {
		b = g
		goto a
	}
	s = g
q:
	h = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if h == 0 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if x != 1 {
		s = h
		goto q
	}
	b = h
	goto a
p:
	return 0
r:
	return 0
}
func Fn13375(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, g, n, o, d, p, q, r, e, h, i, s, t, u, v int32
	var w, x, y, c, z, A, B, C, j, D, k, E, b int32
	_ = B
	f = 0
	l = m.G0
	g = l - 16
	m.G0 = g
	if l0 == f {
		b = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		b = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if o == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 3
	b = 1
a:
	m.G0 = g + 16
	return b
i:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if h&1 == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if 0 < u {
		goto k
	}
	if h&2 != 0 {
		goto b
	}
	c = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z)+72))
	B = m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, c, c, c, c, c, g+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if j&2 != 0 {
		k = j
		goto e
	}
	b = -1
	goto a
g:
	d = 0
	if l0 == d {
		e = d
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p != 0 {
		e = d
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if q != 0 {
		e = d
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	e = base.B2i32(r == 0)
d:
	if e == 0 {
		goto i
	}
	goto h
e:
	if k != 3 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if E != 0 {
		goto f
	}
	b = 1
	goto a
b:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	k = D
	goto e
j:
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = h | i
	Fn13390(m, l0, i, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if t <= 0 {
		goto b
	}
	b = -1
	goto a
c:
	return 0
k:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v)+80))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if x == -1 {
		b = -1
		goto a
	}
	goto b
f:
	b = 0
	goto a
}
func Fn13434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, z, A, n, e, B, C, D, i, E, f, g, o, p, q int32
	var r, s, F, G, t, H, j, k, l, h, I, J, K, c, L, N int32
	var O, P, Q, R, S, u, v, d, T, U, V, W, w, X, Y, Z int32
	var aa, ab, ac, x int32
	_ = R
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn16443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if b != 0 {
		goto h
	}
	x = 0
i:
	return x
a:
	return 0
h:
	if b == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	n = A
k:
	if n <= 0 {
		goto c
	}
l:
	e = 0
	if b == e {
		i = e
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B <= e {
		i = e
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C+0)))
	i = D
d:
	E = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if E != 772 {
		goto c
	}
	f = 0
	if b == f {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g <= f {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g-1 != f {
		goto m
	}
	r = g
	s = f
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = base.B2i32(F != 0) | base.B2i32(r < 3)
e:
	if b == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	t = G
p:
	if 0 < t {
		goto l
	}
c:
	if l3 == 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	j = H
r:
	if 0 < j {
		goto s
	}
t:
	d = Fn16443(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if d == 0 {
		goto u
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn16448(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	w = 9048
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if X == w {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if Y < 2 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
f:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn16464(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn16448(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	x = 1
	goto i
j:
	n = -1
	goto k
m:
	p = (g + -1) << 2
	if p != 0 {
		goto v
	}
w:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	r = q
	s = q - 1
	goto n
v:
	base.MemoryCopy(m, o+0, o+4, p)
	goto w
o:
	t = -1
	goto p
q:
	j = -1
	goto r
s:
	k = j + 1
x:
	l = k - 2
	h = 0
	if l3 == h {
		c = h
		goto b
	}
	if l < 0 {
		c = h
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	if I <= l {
		c = h
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J+l<<2)))
	c = K
b:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+1000))
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if L&N != 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+1004))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	Q = *(*int32)(unsafe.Add(a, uint32(P<<3)+uint32(_consts[123])))
	if O&Q != 0 {
		goto g
	}
	R = Fn16452(m, b, c, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
g:
	u = 1
	v = k - u
	if uint32(u) < uint32(v) {
		k = v
		goto x
	}
	goto t
u:
	Fn16448(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return 0
}
func Fn13644(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, B, k, l, C, D, E, F, G, H, I, J, n, o, h, i int32
	var b, j, c, e, f, K, L, N, p, q, r, s, t, u, O, P int32
	var Q, v, w, x, y, z, A, R, S, g int32
	d = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if B == d {
		g = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	C = *(*int32)(unsafe.Add(a, uint32(k)+116))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+40)))
	if D&8 != 0 {
		goto e
	}
	if l == 65536 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = 44
	o = 48
	h = J
g:
	i = n
	b = h
	j = o
	c = h
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1+i)))
	if e == -1 {
		g = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	if f == -1 {
		g = d
		goto a
	}
	if e == 0 {
		goto c
	}
	if c == 0 {
		goto c
	}
	if e != c {
		goto h
	}
	t = 0
i:
	u = t
j:
	if 0 < u {
		g = d
		goto a
	}
c:
	if f == 0 {
		goto d
	}
	if b == 0 {
		goto d
	}
	if f != b {
		goto k
	}
	z = 0
l:
	A = z
m:
	if A < 0 {
		g = d
		goto a
	}
d:
	R = Fn13641(m, l0, 327691, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto n
	}
	g = base.B2i32(R != 0)
a:
	return g
e:
	if l != 131071 {
		G = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		n = 52
		o = 56
		h = G
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+2020))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	i = 52
	b = E
	j = 56
	c = F
	goto b
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+2020))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	i = 44
	b = H
	j = 48
	c = I
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = *(*int32)(unsafe.Add(a, uint32(K)+116))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+40)))
	if N&8 == 0 {
		goto o
	}
	if e == 256 {
		goto p
	}
	q = e
q:
	if c == 256 {
		goto r
	}
	r = c
s:
	if r < q {
		goto t
	}
	s = 1
u:
	t = s
	goto i
o:
	if e < c {
		goto v
	}
	p = 1
w:
	u = p
	goto j
v:
	p = -1
	goto w
p:
	q = 65280
	goto q
r:
	r = 65280
	goto s
t:
	s = -1
	goto u
k:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = *(*int32)(unsafe.Add(a, uint32(O)+116))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+40)))
	if Q&8 == 0 {
		goto x
	}
	if f == 256 {
		goto y
	}
	w = f
z:
	if b == 256 {
		goto A
	}
	x = b
B:
	if x < w {
		goto C
	}
	y = 1
D:
	z = y
	goto l
x:
	if f < b {
		goto E
	}
	v = 1
F:
	A = v
	goto m
E:
	v = -1
	goto F
y:
	w = 65280
	goto z
A:
	x = 65280
	goto B
C:
	y = -1
	goto D
n:
	return 0
}
func Fn13706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, r, f, g, h, s, t, i, u, b, v, j, k, c, w, x int32
	var l, n, y, d, z, o, A, B, p, q, C int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if r == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[124])))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+2232))
	if v == 2 {
		goto d
	}
	c = b
e:
	if c != 0 {
		d = c
		goto b
	}
f:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8988359, 159, 8720616)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l3 != 0 {
		goto g
	}
	l = 10
h:
	n = 0
	Fn13931(m, l0, l, 164, n, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[109])))
	o = z + l1
	if uint64(base.I64_extend_i32_u(d)+base.I64_extend_i32_u(l2)) < uint64(base.I64_extend_i32_u(o)) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[109]))) = o
	return 1
c:
	f = *(*int32)(unsafe.Add(a, uint32(e)+756))
	if f != 0 {
		d = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+1900))
	if g != 0 {
		goto j
	}
k:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8988359, 132, 8995029)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	Fn13931(m, l0, 80, 786691, i, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto f
j:
	h = *(*int32)(unsafe.Add(a, uint32(g)+756))
	if h != 0 {
		d = h
		goto b
	}
	goto k
a:
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(e)+756))
	if uint32(b) < uint32(j) {
		goto l
	}
	k = j
m:
	c = k
	goto e
l:
	k = b
	goto m
g:
	l = 80
	goto h
i:
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8988359, 168, 8720616)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l3 != 0 {
		goto n
	}
	p = 10
o:
	q = 0
	Fn13931(m, l0, p, 164, q, q)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
n:
	p = 80
	goto o
}
func Fn13713(m *base.Module, l0 int32, l1 int32) int32 {
	q := m.M
	var a, d, e, f, g, h, i, j, l, b, n, c, o, p int64
	var k int32
	a = *(*int64)(unsafe.Add(q, uint32(l0)))
	d = 56
	e = 65280
	f = 40
	g = 16711680
	h = 24
	i = 4278190080
	j = 8
	l = a<<(uint(d)%64) | a&e<<(uint(f)%64) | (a&g<<(uint(h)%64) | a&i<<(uint(j)%64)) | (int64(uint64(a)>>(uint(j)%64))&i | int64(uint64(a)>>(uint(h)%64))&g | (int64(uint64(a)>>(uint(f)%64))&e | int64(uint64(a)>>(uint(d)%64))))
	b = *(*int64)(unsafe.Add(q, uint32(l1)))
	n = b<<(uint(d)%64) | b&e<<(uint(f)%64) | (b&g<<(uint(h)%64) | b&i<<(uint(j)%64)) | (int64(uint64(b)>>(uint(j)%64))&i | int64(uint64(b)>>(uint(h)%64))&g | (int64(uint64(b)>>(uint(f)%64))&e | int64(uint64(b)>>(uint(d)%64))))
	c = l - n
	if base.B2i32(c < 0)&base.B2i32(uint64(n) < uint64(l)) != 0 {
		k = 128
		goto a
	}
	if uint64(l) < uint64(n) {
		goto b
	}
c:
	if 128 < c {
		k = 128
		goto a
	}
	o = -128
	if c <= o {
		goto d
	}
	p = c
e:
	k = base.I32_wrap_i64(p)
a:
	return k
b:
	if 0 < c {
		k = -128
		goto a
	}
	goto c
d:
	p = o
	goto e
}
func Fn13835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, l, n, o, b, u, v, w, p, x, g, y, z, A, B, C int32
	var D, E, h, d, q, f, F, G, H, e, I, J, r, i, K, L int32
	var s, N, O, P, Q, c, R, S, j, T, k int32
	var U int64
	if l0 == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+2600))
	if l != 0 {
		b = l
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+596))
	if o != 0 {
		b = o
		goto f
	}
d:
	b = 0
f:
	if b == 0 {
		goto i
	}
	if l2 != 128 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if u != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if v == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	if w != 0 {
		goto c
	}
	p = Fn13781(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if uint32(p) < 2 {
		k = p
		goto g
	}
c:
	g = 626
	y = Fn15882(m, l1, 14, 2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		c = g
		goto b
	}
	A = Fn15871(m, l1, 2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		c = g
		goto b
	}
	C = Fn15871(m, l1, 2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		c = g
		goto b
	}
	if b == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	h = E
k:
	if 0 < h {
		goto l
	}
h:
	i = 643
	K = Fn15872(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		c = i
		goto b
	}
	s = 1
	N = Fn15882(m, l1, 0, s)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		c = i
		goto b
	}
	P = Fn15872(m, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		k = s
		goto g
	}
	c = i
b:
	Fn14959(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn14960(m, 8975409, c, 8625167)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = 0
	Fn13931(m, l0, 80, 786691, j, j)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = j
g:
	return k
i:
	return 2
a:
	return 0
j:
	h = -1
	goto k
l:
	d = 0
m:
	q = 635
	f = 0
	if b == f {
		e = f
		goto e
	}
	if d < 0 {
		e = f
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F <= d {
		e = f
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G+d<<2)))
	e = H
e:
	if e == 0 {
		c = q
		goto b
	}
	U = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	I = Fn15882(m, l1, U, 2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		c = q
		goto b
	}
	r = d + 1
	if h != r {
		d = r
		goto m
	}
	goto h
	goto h
}
func Fn13918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, q, d, e, b, r, s, t, f, u, g, h, v, w, x, i int32
	var y, z, A, c, j, k, B, l, n, o int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125])))
	if p == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto c
	}
d:
	r = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+2281)) = uint8(r)
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8977694, 2362, 8807759)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	Fn13931(m, l0, 50, 110, f, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
b:
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2280)) = uint16(q)
	return 1
e:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	h = e + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + b
	if b == g {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[126])))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125])))
	c = h
	j = b
g:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	B = Fn27941(m, A, k, z)
	a = m.M
	if B != 0 {
		goto h
	}
	l = 1
	n = j - l
	if n != 0 {
		c = c + l
		j = n
		goto g
	}
	o = 2
i:
	*(*uint8)(unsafe.Add(a, uint32(l0)+2281)) = uint8(o)
	return 1
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if d-1 == b {
		goto e
	}
	goto d
a:
	return 0
f:
	v = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+2281)) = uint8(v)
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8977694, 2367, 8807759)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	Fn13931(m, l0, 50, 110, i, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
h:
	*(*uint8)(unsafe.Add(a, uint32(l0)+2280)) = uint8(k)
	o = 1
	goto i
}
func Fn13971(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, j, k, l, e, f, g, n, o, d, p, q, r, h, i int32
	var s, t, u int32
	var v, w int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+2020))
	if c == 0 {
		goto b
	}
	if b == c {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(j)+116))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+40)))
	if l&8 == 0 {
		goto d
	}
	if b == 256 {
		goto e
	}
	e = b
f:
	if c == 256 {
		goto g
	}
	f = c
h:
	if !(e <= f) {
		return 396
	}
b:
	g = 0
	n = Fn13422(m, l0, 9, g, b, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto i
	}
	if n == 0 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if d == 0 {
		goto a
	}
	if b == d {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)+116))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+40)))
	if r&8 == 0 {
		goto k
	}
	if b == 256 {
		goto l
	}
	h = b
m:
	if d == 256 {
		goto n
	}
	i = d
o:
	if i < h {
		goto a
	}
	return 166
d:
	if c <= b {
		goto b
	}
	return 396
e:
	e = 65280
	goto f
g:
	f = 65280
	goto h
i:
	return 0
j:
	return 396
a:
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int64)(unsafe.Add(a, uint32(l0)+2008))
	if v&w != 0 {
		goto p
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if s&2 == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+18)))
	if u&3 == 0 {
		goto c
	}
	return 158
k:
	if b < d {
		goto a
	}
	return 166
l:
	h = 65280
	goto m
n:
	i = 65280
	goto o
p:
	return 258
c:
	return 0
}
func Fn13994(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, e, o, p, f, c, g, b, d, q, r, s, t, h, i int32
	var u, v, w, x, j, k, y int32
	if l1 != 771 {
		goto e
	}
	l = Fn13992(m, l0, 772, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 1
		return
	}
e:
	if 770 < l1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(e)+116))
	p = *(*int32)(unsafe.Add(a, uint32(o)+40))
	if p&8 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 65536 {
		goto f
	}
	if f != 131071 {
		goto g
	}
	c = 23326528
h:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto a
	}
	b = g
	d = c
i:
	if b != 771 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if t != 0 {
		goto k
	}
	h = 4
l:
	i = *(*int32)(unsafe.Add(a, uint32(d+h)))
	if i == 0 {
		goto c
	}
	u = m.T0[i].(func(*base.Module) int32)(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = Fn13971(m, l0, u)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		goto d
	}
c:
	j = d + 12
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k != 0 {
		b = k
		d = j
		goto i
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	return
b:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	return
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if y != 771 {
		goto a
	}
	goto d
f:
	c = 23326464
	goto h
j:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q)+116))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+40)))
	if s&8 == 0 {
		goto m
	}
	if b == 256 {
		goto a
	}
	if 771 <= b {
		goto a
	}
	goto c
m:
	if 771 < b {
		goto c
	}
	goto a
k:
	h = 8
	goto l
}
func Fn14428(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, K, s, t, h, u, i, j, v, k, l, w, n, o, x, y int32
	var b, L, N, c, z, O, d, A, B, C, D, E, F, e, G, H int32
	var f, P, Q, I, p, q, J, g int32
	r = -1
	if l1 == 0 {
		g = r
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if K == 0 {
		goto c
	}
	s = 0
	t = 16
	h = int32(uint32(l1) >> (uint(t) % 32))
	if h != 0 {
		goto d
	}
	u = s
e:
	if h != 0 {
		goto f
	}
	i = l1
g:
	j = int32(uint32(i) >> 8)
	if j != 0 {
		goto h
	}
	v = 0
i:
	if j != 0 {
		goto j
	}
	k = i
k:
	l = int32(uint32(k) >> 4)
	if l != 0 {
		goto l
	}
	w = 0
m:
	if l != 0 {
		goto n
	}
	n = k
o:
	o = int32(uint32(n) >> 2)
	if o != 0 {
		goto p
	}
	x = 0
q:
	if o != 0 {
		goto r
	}
	y = n
s:
	b = 32 - (base.B2i32(l1 != s) | u | v | w | x + base.B2i32(1 < uint32(y)))
	L = Fn14419(m, l0, l0, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto t
	}
	if L == 0 {
		g = r
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c <= 0 {
		goto u
	}
	z = l1 << (uint(b) % 32)
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = c<<2 - 4
	A = 0
	B = O
	C = c + 1
v:
	D = *(*int32)(unsafe.Add(a, uint32(d+B)))
	E = Fn14323(m, A, D, z)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(F+d))) = E
	e = D - E*z
	G = 1
	H = C - G
	if uint32(G) < uint32(H) {
		d = d - 4
		A = e
		B = F
		C = H
		goto v
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f <= 0 {
		p = e
		q = f
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+f<<2-4)))
	if Q != 0 {
		goto w
	}
	I = f - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	p = e
	q = I
b:
	J = int32(uint32(p) >> (uint(b) % 32))
	if q != 0 {
		g = J
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = J
a:
	return g
c:
	return 0
d:
	u = t
	goto e
f:
	i = h
	goto g
h:
	v = 8
	goto i
j:
	k = j
	goto k
l:
	w = 4
	goto m
n:
	n = l
	goto o
p:
	x = 2
	goto q
r:
	y = o
	goto s
t:
	return 0
u:
	p = 0
	q = c
	goto b
w:
	return int32(uint32(e) >> (uint(b) % 32))
}
func Fn14566(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, s, k, t, u, v, l, i, n, w, f, g, x, b, j, h int32
	var y, z, A, c, B, C, D, E, F, G, H, o, p, q, d, I int32
	var J, r, K int32
	e = 0
	if l1 == e {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = Fn16077(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	switch k - 22 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	if k != 1059 {
		goto h
	}
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if l == 0 {
		d = e
		goto b
	}
	i = l
i:
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if n == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	f = w
k:
	g = Fn16445(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if g == 0 {
		d = e
		goto b
	}
	if f <= 0 {
		d = 1
		goto b
	}
	b = 0
n:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	h = 0
	if j == h {
		c = h
		goto c
	}
	if b < 0 {
		c = h
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if y <= b {
		c = h
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z+b<<2)))
	c = A
c:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = Fn16830(m, C, D, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn16528(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	return o
h:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8986778, 507, 8552413)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 46, 152, r, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
b:
	return d
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = u + 12
	goto i
a:
	return 0
j:
	f = -1
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 9549
	goto m
e:
	d = p
	goto b
d:
	p = 1
	q = b + p
	if f != q {
		b = q
		goto n
	}
	goto e
	goto e
}
func Fn14625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, t, f, u, b, v, w, g, h, i, j, k, l, c, x, y int32
	var d, e, z, n, A, B, C, D, o, E, p, q, F, G, H, r int32
	if l3 == 0 {
		goto b
	}
	b = Fn14624(m, l0, l1, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if l0 == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if h != 0 {
		goto e
	}
	i = 9577
f:
	j = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if j != 0 {
		goto g
	}
	k = 9578
h:
	l = i
	c = k
i:
	x = m.T0[c].(func(*base.Module, int32, int32) int32)(m, l0, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto j
	}
	d = 0
	e = b
k:
	z = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = base.I32_div_u_s(n^2147483647, int32(10))
	if B < d {
		goto l
	}
	p = n + d*10
	q = e + 1
	F = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	G = m.T0[c].(func(*base.Module, int32, int32) int32)(m, l0, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		d = p
		e = q
		goto k
	}
	r = p
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = r
	return 1
b:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8987224, 340, 8875460)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 14, 786690, f, f)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
d:
	l = 9577
	c = 9578
	goto i
e:
	i = h
	goto f
g:
	k = j
	goto h
j:
	r = 0
	goto m
l:
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8987224, 359, 8875460)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 14, 121, o, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return 0
}
func Fn15025(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, l, c, n, h, o, i, p, q, r, e, s, j, t, u, f int32
	var v, w, x, y, g, z, A, k, B, C, D, b int32
	d = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n == d {
		b = d
		goto b
	}
	h = Fn15113(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h < 0 {
		b = d
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if p == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if j == 0 {
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if w&8 != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, l1, c+12, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C | 2048
	if l2 == 0 {
		b = k
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	b = k
b:
	m.G0 = c + 16
	return b
a:
	return 0
c:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8975110, 310, 8420027)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 6, 188, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = e
	goto b
d:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8975110, 315, 8420027)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 6, 188, f, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	b = f
	goto b
e:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8975110, 320, 8420027)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 6, 188, g, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = g
	goto b
}
func Fn15175(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, f, p, q, r, g, s, t, h, u, v, w, c int32
	var i, x, j, y, z, A, B, k, C, D, e, E int32
	var d int64
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto c
	}
	b = Fn15839(m, 112, 8987205, 72)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
e:
	e = 0
b:
	E = m.G0
	m.G0 = E + 32
	return e
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	f = Fn16041(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	u = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	v = Fn15809(m, 6, b, b+88)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto g
	}
h:
	Fn15176(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
f:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8987205, 79, 8642266)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 5, 524303, g, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15841(m, b, 8987205, 80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	goto b
g:
	c = b + 8
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 3
	i = -1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if j == 0 {
		goto i
	}
	y = m.T0[j].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto j
	}
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8987205, 102, 8642266)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 5, 786693, k, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto h
i:
	e = b
	goto b
j:
	e = b
	goto b
}
func Fn15254(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, f, p, q, r, g, s, t, h, u, v, w, c int32
	var i, x, j, y, z, A, B, k, C, D, e, E int32
	var d int64
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto c
	}
	b = Fn15839(m, 108, 8987377, 123)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
e:
	e = 0
b:
	E = m.G0
	m.G0 = E + 32
	return e
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	f = Fn16041(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	u = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u & -1025
	v = Fn15807(m, l0, 7, b, b+84)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto g
	}
h:
	Fn15255(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
f:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8987377, 130, 8642295)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 10, 524303, g, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15841(m, b, 8987377, 131)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	goto b
g:
	c = b + 8
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 3
	i = -1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	x = *(*int32)(unsafe.Add(a, uint32(b)+92))
	j = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if j == 0 {
		goto i
	}
	y = m.T0[j].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto j
	}
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8987377, 155, 8642295)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 10, 786693, k, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto h
i:
	e = b
	goto b
j:
	e = b
	goto b
}
func Fn15524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, i, j, r, s, t, g, k, l, u, v, n, o, p, w int32
	var x, b, c, d, y, z, q, A, f int32
	e = 1
	switch l0 - e {
	case 0:
		goto d
	default:
		f = e
	case 3:
		goto e
	case 6, 7:
		goto f
	}
b:
	return f
a:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	Fn14960(m, 8984482, d, 8723258)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	q = 0
	Fn14961(m, 6, c, q, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	f = b
	goto b
f:
	if l1 == 0 {
		goto g
	}
	n = -1
	o = 786691
	p = 342
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if w == 0 {
		b = n
		c = o
		d = p
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if x != 0 {
		f = e
		goto b
	}
	b = n
	c = o
	d = p
	goto a
e:
	if l1 == 0 {
		f = e
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t == 1 {
		goto h
	}
	g = 0
	k = 786691
	l = 329
	u = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if u == g {
		b = g
		c = k
		d = l
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if v == 0 {
		b = g
		c = k
		d = l
		goto a
	}
	f = e
	goto b
d:
	if l1 == 0 {
		goto i
	}
	h = -1
	i = 786691
	j = 311
	r = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if r == 0 {
		b = h
		c = i
		d = j
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if s == 0 {
		b = h
		c = i
		d = j
		goto a
	}
	f = e
	goto b
i:
	b = -2
	c = 147
	d = 306
	goto a
h:
	b = -2
	c = 147
	d = 324
	goto a
g:
	b = -2
	c = 147
	d = 337
	goto a
c:
	return 0
}
func Fn15541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, n, f, g, h, o, i, p, j, k, l, c, q, r, s, d int32
	var t, b int32
	e = Fn15524(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if e <= 0 {
		b = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if base.B2i32(l0 == 1)&base.B2i32(f == 2) == 0 {
		goto e
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if 2 < uint32(g) {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(g<<3)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = h
	o = Fn27955(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = o
c:
	i = Fn15523(m, l0, l1, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if i <= 0 {
		b = i
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if base.B2i32(l0 == 7)&base.B2i32(j == 2) == 0 {
		goto h
	}
i:
	l = 0
	c = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	q = Fn27948(m, c, 9119567)
	a = m.M
	if q == l {
		d = l
		goto d
	}
	r = Fn27948(m, c, 9008762)
	a = m.M
	if r == 0 {
		d = 1
		goto d
	}
	s = Fn27948(m, c, 9008864)
	a = m.M
	if s != 0 {
		goto j
	}
	d = 2
d:
	if l0 != 2 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = 0
	b = 1
a:
	return b
b:
	return 0
e:
	if l0 != 8 {
		goto c
	}
	if f != 1 {
		goto c
	}
	goto f
g:
	return 0
h:
	k = 1
	if l0 != 2 {
		b = k
		goto a
	}
	if j != 1 {
		b = k
		goto a
	}
	goto i
j:
	return 0
k:
	t = *(*int32)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = t
	goto l
}
func Fn15683(m *base.Module, l0 int32) int32 {
	var a int32
	switch l0 - 1126 {
	case 0:
		a = 23445328
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85:
		goto f
	case 86:
		goto g
	case 87:
		goto h
	case 88:
		goto i
	case 89:
		goto j
	case 90:
		goto k
	case 91:
		goto l
	default:
	}
	switch l0 - 1 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
	}
f:
	return 0
a:
	return a
o:
	a = 23445692
	goto a
n:
	return 23445664
m:
	return 23445636
l:
	return 23445608
k:
	return 23445580
j:
	return 23445552
i:
	return 23445524
h:
	return 23445496
g:
	return 23445468
e:
	return 23445440
d:
	return 23445412
c:
	return 23445384
b:
	return 23445356
}
func Fn15768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, c, k, d, e, l, b, n, o, p, f, q, r, s, t, u int32
	var v, g, w, h, x, y, z, A, i int32
	_, _ = n, u
	j = m.G0
	c = j - 32
	m.G0 = c
	if l2 != 0 {
		goto d
	}
	d = 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l3
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10073
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10072
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10071
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10070
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 10069
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	if d == e {
		goto f
	}
	if d == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+40))
	f = p
h:
	q = Fn15755(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn15755(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if q != s {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	u = Fn15766(m, d, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		goto i
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, 0, l2, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = z
j:
	m.G0 = c + 32
	return i
d:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = k
	goto e
f:
	n = Fn15989(m, l0, 10068, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	return 0
g:
	f = 0
	goto h
i:
	w = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	h = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, g, l2, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if h != 0 {
		i = h
		goto j
	}
	goto c
	goto c
}
func Fn15869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, c, i, j, b, k, l, f, n, o, p, q, r, s, t, u int32
	var d, v, g, w, x, e int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto a
	}
	if l3 != 0 {
		goto d
	}
e:
	b = Fn15839(m, 20, 8976472, 380)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + l3
	if l3 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	n = Fn15868(m, l0, l3, c+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p + l3
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q + l3
g:
	r = Fn15868(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		e = 0
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + l1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u + l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if v == 0 {
		goto a
	}
	g = 1
	w = Fn15870(m, l0, d, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		e = g
		goto c
	}
a:
	e = 0
c:
	m.G0 = c + 16
	return e
d:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if j&1 != 0 {
		goto a
	}
	goto e
b:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto g
}
func Fn15974(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, c, s, t, u, d, v, w, x, y, z, A, B, C, D, e int32
	var f, E, F, G, g, H, h, i, I, J, K, j, L, k, l, N int32
	var O, P, n, Q, o, p, R, S, T, q, b int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = Fn15762(m, r, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if base.B2i32(x == 1) == 0 {
		b = 0
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if y&2 != 0 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if base.B2i32(A == 1) == 0 {
		b = 0
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Fn15841(m, B, 8984816, 1379)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	if l0 == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = D
e:
	f = Fn15762(m, e, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if f != 0 {
		goto f
	}
	g = 1
g:
	if l0 == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	h = H
i:
	i = Fn15762(m, h, 10)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if i != 0 {
		goto j
	}
	j = 1
k:
	if l0 == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = L
m:
	l = Fn15762(m, k, 11)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if l != 0 {
		goto n
	}
	n = 1
o:
	if l0 == 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = Q
q:
	p = Fn15762(m, o, 15)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if p != 0 {
		goto r
	}
	q = 1
s:
	b = base.B2i32(g+j+n+q == 4)
b:
	return b
a:
	return 0
c:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8984816, 335, 8805532)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 15, 786691, d, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 0
d:
	e = 0
	goto e
f:
	F = Fn16235(m, f, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = F
	goto g
h:
	h = 0
	goto i
j:
	J = Fn16235(m, i, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = J
	goto k
l:
	k = 0
	goto m
n:
	O = Fn16235(m, l, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = O
	goto o
p:
	o = 0
	goto q
r:
	S = Fn16235(m, p, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	q = S
	goto s
}
func Fn16077(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, l, b, f, d, n, g, h, o, p, q, r, s, t, u, v int32
	var w, x, y, z, i, A, B, C, j, D, E, F, k, c int32
	_ = r
	e = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	if l0 == e {
		c = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != 0 {
		c = f
		goto b
	}
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == d {
		c = d
		goto b
	}
	g = 0
	h = Fn16063(m, b+12, 23531872, 1350, 4, 10212, g, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h != 0 {
		goto d
	}
	r = Fn15816(m, 64)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn16044(m, 25699264, 10203)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[131]))
	if v == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[132]))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == 1 {
		goto e
	}
c:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8976608, 330, 8890336)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 8, 786703, i, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = d
b:
	m.G0 = b + 16
	return c
a:
	return 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = *(*int32)(unsafe.Add(a, uint32(p*24)+uint32(_consts[133])))
	c = q
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int32)(unsafe.Add(a, _consts[134]))
	j = Fn15738(m, C, b+4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if j != 0 {
		goto f
	}
	k = d
g:
	c = k
	goto b
f:
	E = *(*int32)(unsafe.Add(a, uint32(j)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	k = F
	goto g
}
func Fn16116(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, aI, o, aJ, aK, aL, F, f, aM, v, G, aN, aO, H, j int32
	var d, I, J, w, K, L, N, O, aP, aQ, P, Q, aR, aS, R, aT int32
	var aU, b, S, aV, aW, T, g, aX, x, U, aY, aZ, V, k, e, W int32
	var X, y, Y, Z, aa, ab, a0, a1, ac, ad, a2, a3, ae, a4, a5, c int32
	var p, q, a6, a7, z, a8, A int32
	var af, a9, ag, ba, l, B, r, ah, ai, aj, ak, al, C, am, an, ao int64
	var ap, aq, s, ar, as, at, bb, bc, n, D, t, au, av, aw, ax, ay int64
	var E, az, aA, aB, aC, aD, u, aE, aF, aG, aH, bd int64
	_, _, _ = aJ, ba, bc
	h = m.G0
	i = h + -64
	m.G0 = i
	aI = m.G0
	o = aI - 16
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	af = 1000000000
	aJ = Fn27713(m, 0, af, o+8)
	a = m.M
	a9 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	ag = base.I64_div_u_s(a9, af)
	m.G0 = o + 16
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aK == 24 {
		goto j
	}
	F = 0
k:
	if F == 0 {
		goto d
	}
	f = h + -48
	aM = m.G0
	v = aM - 16
	m.G0 = v
	if l0 == 0 {
		goto l
	}
	aO = Fn14522(m, f, l0)
	a = m.M
	H = aO
m:
	m.G0 = v + 16
	if H == 0 {
		goto d
	}
	j = h + -48
	d = 0
	I = *(*int32)(unsafe.Add(a, uint32(j)+20))
	B = base.I64_extend_i32_s(I) + 1900
	if 9999 < uint64(B) {
		b = d
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if J <= 0 {
		b = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)+16))
	r = base.I64_extend_i32_s(w) + 1
	if 12 < uint64(r) {
		b = d
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	L = *(*int32)(unsafe.Add(a, uint32(j)+4))
	N = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ah = int64(1) << (uint(r) % 64)
	if ah&5546 != 0 {
		C = 31
		goto g
	}
	if ah&2640 == 0 {
		goto n
	}
	C = 30
g:
	am = base.I64_extend_i32_s(J)
	if uint64(C) < uint64(am) {
		b = d
		goto a
	}
	if 59 < K {
		b = d
		goto a
	}
	if 59 < L {
		b = d
		goto a
	}
	if 23 < N {
		b = d
		goto a
	}
	an = base.I64_extend_i32_s(K)
	ao = base.I64_extend_i32_s(L)
	ap = base.I64_extend_i32_s(N)
	if an|(ao|ap) < 0 {
		b = d
		goto a
	}
	P = 1
	if P < w {
		goto o
	}
	aq = 9
p:
	Q = 2
	aR = base.I32_div_u_s((base.I32_wrap_i64(aq+r)*153+Q)&65535, int32(5))
	s = B - base.I64_extend_i32_u(base.B2i32(w < Q))
	if s < 0 {
		goto q
	}
	ar = s
r:
	aS = base.I32_div_s(base.I32_extend16_s(base.I32_wrap_i64(ar)), int32(400))
	as = base.I64_extend16_s(base.I64_extend_i32_u(aS))
	at = as*-400 + s
	R = base.I32_extend16_s(base.I32_wrap_i64(at))
	aT = base.I32_div_s(R, int32(4))
	aU = base.I32_div_s(R, int32(-100))
	*(*int64)(unsafe.Add(a, uint32(h+-56))) = ap*3600 + ao*60 + an + (am+base.I64_extend_i32_u(aR)+as*146097+at*365+base.I64_extend16_s(base.I64_extend_i32_u(aT))+base.I64_extend16_s(base.I64_extend_i32_u(aU)))*86400 - 62162121600
	b = P
a:
	if b == 0 {
		goto d
	}
	bb = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if ag+300 < bb {
		goto s
	}
	S = 1
	if l1 == 0 {
		A = S
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aV == 24 {
		goto t
	}
	T = 0
u:
	if T == 0 {
		goto e
	}
	g = h + -48
	aX = m.G0
	x = aX - 16
	m.G0 = x
	if l1 == 0 {
		goto v
	}
	aZ = Fn14522(m, g, l1)
	a = m.M
	V = aZ
w:
	m.G0 = x + 16
	if V == 0 {
		goto e
	}
	k = h + -48
	e = 0
	W = *(*int32)(unsafe.Add(a, uint32(k)+20))
	D = base.I64_extend_i32_s(W) + 1900
	if 9999 < uint64(D) {
		c = e
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if X <= 0 {
		c = e
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)+16))
	t = base.I64_extend_i32_s(y) + 1
	if 12 < uint64(t) {
		c = e
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+8))
	au = int64(1) << (uint(t) % 64)
	if au&5546 != 0 {
		E = 31
		goto i
	}
	if au&2640 == 0 {
		goto x
	}
	E = 30
i:
	az = base.I64_extend_i32_s(X)
	if uint64(E) < uint64(az) {
		c = e
		goto b
	}
	if 59 < Y {
		c = e
		goto b
	}
	if 59 < Z {
		c = e
		goto b
	}
	if 23 < aa {
		c = e
		goto b
	}
	aA = base.I64_extend_i32_s(Y)
	aB = base.I64_extend_i32_s(Z)
	aC = base.I64_extend_i32_s(aa)
	if aA|(aB|aC) < 0 {
		c = e
		goto b
	}
	ac = 1
	if ac < y {
		goto y
	}
	aD = 9
z:
	ad = 2
	a2 = base.I32_div_u_s((base.I32_wrap_i64(aD+t)*153+ad)&65535, int32(5))
	u = D - base.I64_extend_i32_u(base.B2i32(y < ad))
	if u < 0 {
		goto A
	}
	aE = u
B:
	a3 = base.I32_div_s(base.I32_extend16_s(base.I32_wrap_i64(aE)), int32(400))
	aF = base.I64_extend16_s(base.I64_extend_i32_u(a3))
	aG = aF*-400 + u
	ae = base.I32_extend16_s(base.I32_wrap_i64(aG))
	a4 = base.I32_div_s(ae, int32(4))
	a5 = base.I32_div_s(ae, int32(-100))
	*(*int64)(unsafe.Add(a, uint32(i))) = aC*3600 + aB*60 + aA + (az+base.I64_extend_i32_u(a2)+aF*146097+aG*365+base.I64_extend16_s(base.I64_extend_i32_u(a4))+base.I64_extend16_s(base.I64_extend_i32_u(a5)))*86400 - 62162121600
	c = ac
b:
	if c == 0 {
		goto e
	}
	aH = *(*int64)(unsafe.Add(a, uint32(i)))
	if aH < ag-300 {
		goto C
	}
	bd = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if bd <= aH {
		A = S
		goto h
	}
	p = 124
	q = 355
c:
	Fn14959(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto f
	}
	Fn14960(m, 8981391, q, 8394410)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto f
	}
	z = 0
	Fn14961(m, 39, p, z, z)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto f
	}
	A = z
h:
	m.G0 = i - -64
	return A
d:
	p = 123
	q = 326
	goto c
j:
	aL = Fn14522(m, 0, l0)
	a = m.M
	F = aL
	goto k
l:
	G = v + 8
	ba = Fn27709(m, G)
	a = m.M
	l = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(f))) = l
	aN = Fn14515(m, G, f)
	a = m.M
	H = base.B2i32(aN != 0)
	goto m
n:
	if r != 2 {
		b = d
		goto a
	}
	ai = 28
	O = base.I32_wrap_i64(B) & 65535
	aP = base.I32_rem_u_s(O, int32(100))
	if aP != 0 {
		goto D
	}
	aj = ai
E:
	if I&3 != 0 {
		goto F
	}
	ak = aj
G:
	aQ = base.I32_rem_u_s(O, int32(400))
	if aQ != 0 {
		goto H
	}
	al = 29
I:
	C = al
	goto g
D:
	aj = 29
	goto E
F:
	ak = ai
	goto G
H:
	al = ak
	goto I
o:
	aq = 65533
	goto p
q:
	ar = s + 65137
	goto r
s:
	p = 126
	q = 331
	goto c
e:
	p = 122
	q = 345
	goto c
t:
	aW = Fn14522(m, 0, l1)
	a = m.M
	T = aW
	goto u
v:
	U = x + 8
	bc = Fn27709(m, U)
	a = m.M
	n = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(g))) = n
	aY = Fn14515(m, U, g)
	a = m.M
	V = base.B2i32(aY != 0)
	goto w
x:
	if t != 2 {
		c = e
		goto b
	}
	av = 28
	ab = base.I32_wrap_i64(D) & 65535
	a0 = base.I32_rem_u_s(ab, int32(100))
	if a0 != 0 {
		goto J
	}
	aw = av
K:
	if W&3 != 0 {
		goto L
	}
	ax = aw
M:
	a1 = base.I32_rem_u_s(ab, int32(400))
	if a1 != 0 {
		goto N
	}
	ay = 29
O:
	E = ay
	goto i
J:
	aw = 29
	goto K
L:
	ax = av
	goto M
N:
	ay = ax
	goto O
y:
	aD = 65533
	goto z
A:
	aE = u + 65137
	goto B
C:
	p = 125
	q = 350
	goto c
f:
	return 0
}
func Fn16170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var j, b, c, k, l, n, d, o, e, p, f, q, r, g, s, t int32
	var u, v, w, h, x, y, z, A, B, C, D, E, i int32
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	c = Fn14086(m, 4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	e = Fn14121(m, l4, b+12, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		goto d
	}
	t = Fn16168(m, l0, l2, l3, f, e, c+8, c, 1, l5, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8978350, 212, 8419273)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 35, 103, h, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, y, 8978350, 213)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	Fn14084(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = 0
f:
	m.G0 = b + 16
	return i
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15844(m, B, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, D, 8978350, 218)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		i = c
		goto f
	}
a:
	return 0
c:
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8978350, 202, 8419273)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 35, 524301, d, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8978350, 207, 8419273)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 35, 102, g, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16225(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, q, b, r, d, s, e, t, f, u, g, v, h, w, i, x int32
	var j, y, k, z, A, l, n, B, o, p, C, D, E, F int32
	c = Fn15839(m, 12, 8972464, 304)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	o = 0
f:
	return o
c:
	Fn16226(m, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn16043(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15841(m, c, 8972464, 323)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		return 0
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	b = Fn15744(m, 4, 16, 8972464, 274)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
d:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	p = l
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	n = Fn16041(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	if n == 0 {
		p = b
		goto c
	}
	o = c
	goto f
g:
	d = Fn16025(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d == 0 {
		goto b
	}
	e = Fn16041(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto b
	}
	f = Fn16025(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	g = Fn16041(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	h = Fn16025(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if h == 0 {
		goto b
	}
	i = Fn16041(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	if i == 0 {
		goto b
	}
	j = Fn16025(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	if j == 0 {
		goto b
	}
	k = Fn16041(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	if k != 0 {
		goto h
	}
b:
	Fn16226(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn16312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, s, t, b, u, v, w, h, x, i, y, z, A, j, B int32
	var C, k, D, E, F, f, l, g, n, G, H, I, o, J, K, L int32
	var c, p, q, N, O, r, P int32
	d = 0
	e = 1
	if l1 == d {
		c = e
		goto a
	}
	if l2 == 0 {
		c = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t == 0 {
		goto e
	}
	if l2 != 1 {
		goto f
	}
	g = d
	n = e
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = base.I32_rem_u_s(g, H)
	o = G + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1+g))))
	L = J ^ K
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(L)
	c = n
a:
	return c
c:
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	Fn14960(m, 8981192, p, 8675913)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	r = 0
	Fn14961(m, 36, q, r, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	return 0
d:
	p = 425
	q = 786691
	goto c
e:
	p = 430
	q = 142
	goto c
f:
	b = d
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = base.I32_rem_u_s(b, v)
	h = u + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = l1 + b
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	z = x ^ y
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = base.I32_rem_u_s(b+j, B)
	k = A + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i+j))))
	F = D ^ E
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(F)
	f = b + 2
	if l2&-2 != f {
		b = f
		goto h
	}
	l = 1
	if l2&1 == 0 {
		c = l
		goto a
	}
	g = f
	n = l
	goto g
b:
	return 0
}
func Fn16858(m *base.Module, l0 int32) {
	a := m.M
	var g, r, s, h, i, b, t, j, d, e, u, v, w, c, f, k int32
	var x, y, l, n, o, z, A, p, B, q, C, D, E, F, G, H int32
	var I, J, K, L, N, O int32
	_ = x
	g = 0
	r = m.G0
	m.G0 = r - 32
	s = m.G0
	if s < g {
		goto e
	}
	if l0 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = h - i
	if i < h {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	j = t
g:
	if 0 < j {
		goto h
	}
i:
	Fn16448(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn16460(m, D, 10684)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15812(m, 4, l0, l0+68)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn16941(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn16043(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15778(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15841(m, l0, 8974803, 283)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	O = m.G0
	m.G0 = O + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	j = -1
	goto g
h:
	d = g
j:
	e = 0
	if b == e {
		c = e
		goto b
	}
	if d < 0 {
		c = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u <= d {
		c = e
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v+d<<2)))
	c = w
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if k != 0 {
		goto k
	}
	n = f
l:
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o == 0 {
		goto c
	}
	m.T0[o].(func(*base.Module, int32))(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	Fn15841(m, c, 8974803, 43)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = d + 1
	if b == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	q = B
n:
	if p < q {
		d = p
		goto j
	}
	goto i
k:
	x = m.T0[k].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l == 0 {
		goto c
	}
	n = l
	goto l
a:
	return
m:
	q = -1
	goto n
}
func Fn16955(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, x, y, z, A, B, d, C, D, E, k, l, F, e, n, f int32
	var o, p, q, r, g, s, G, t, h, i, u, v, w, j, H, I int32
	var b int32
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	if l2 == 0 {
		b = c
		goto a
	}
	if l1 <= 0 {
		goto c
	}
	if l1&4096 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = Fn16077(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = Fn14063(m, l0+4, l2, -1, l1, y)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	return base.B2i32(A != 0)
a:
	return b
c:
	d = Fn27955(m, l2)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = Fn14081(m, C, l2, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == 0 {
		b = c
		goto a
	}
	k = 1
	switch l1 + 2 {
	case 0:
		goto e
	case 1:
		b = k
		goto a
	default:
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = l1
	b = k
	goto a
b:
	return 0
e:
	l = 19
	if l2 == 0 {
		j = l
		goto d
	}
	if d < 0 {
		goto f
	}
	e = d
g:
	if e <= 0 {
		j = l
		goto d
	}
	n = 0
	f = l2
	o = n
	p = n
	q = e + 1
h:
	r = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if r < 0 {
		goto i
	}
	g = o
j:
	s = r & 255
	if uint32(s) <= 127 {
		goto k
	}
	t = 0
l:
	if t != 0 {
		goto m
	}
	h = 1
n:
	i = 1
	u = q - i
	if uint32(i) < uint32(u) {
		f = f + i
		o = g
		p = h
		q = u
		goto h
	}
	if h != 0 {
		goto o
	}
	v = 19
p:
	if g != 0 {
		goto q
	}
	w = v
r:
	j = w
d:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = j
	return 1
f:
	F = Fn27955(m, l2)
	a = m.M
	e = F
	goto g
i:
	g = 1
	goto j
k:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[135]))))
	t = base.B2i32(2048&G != 0)
	goto l
m:
	h = p
	goto n
o:
	v = 22
	goto p
q:
	w = 20
	goto r
}
func Fn17916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, i, j, g, k, e, l, n, f, o, p, q, r, s, t, u int32
	var v, h, w, d int32
	var b int64
	c = 0
	if l2 == c {
		d = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if i != 0 {
		d = c
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if j != 0 {
		d = c
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if l1 != k {
		d = c
		goto b
	}
	e = Fn15015(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		d = c
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	f = Fn15838(m, n, 8980122, 1864)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = l2 + 88
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = l2 + 56
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+40))
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = b
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = b
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = b
	*(*int64)(unsafe.Add(a, uint32(l2)+80)) = b
	*(*int64)(unsafe.Add(a, uint32(l2)+88)) = b
	*(*int64)(unsafe.Add(a, uint32(l2)+96)) = b
	*(*int64)(unsafe.Add(a, uint32(l2)+104)) = b
	*(*int64)(unsafe.Add(a, uint32(l2)+112)) = b
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = f + s<<9
	t = Fn17917(m, l0, e, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		h = 1
		goto e
	}
c:
	Fn17908(m, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
e:
	Fn15016(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = h
b:
	return d
a:
	return 0
d:
	Fn15841(m, 0, 8980122, 1587)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15841(m, 0, 8980122, 1588)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn18538(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, h, d, e, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x int32
	var y, f, b int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if c == 0 {
		goto b
	}
	y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	d = c
	f = y
	e = 0
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15841(m, i, 8984167, 147)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn15841(m, k, 8984167, 149)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn15841(m, n, 8984167, 150)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn15843(m, p, q, 8984167, 151)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15843(m, s, t, 8984167, 152)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn15843(m, v, w, 8984167, 153)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if e == 0 {
		goto d
	}
e:
	return
b:
	Fn17071(m, l0+8)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		d = 0
		f = 0
		e = 1
		goto c
	}
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d
	goto e
}
func Fn18622(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, q, d, j, g, e, f, r, s, c, k, l, n, t, u, h int32
	var v, o, p, w, x, y, z, A, B, b int32
	i = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	if l0 == i {
		goto e
	}
	if l1 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		goto c
	}
	g = l1
	e = j
	f = i
f:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if r != 115 {
		c = f
		goto d
	}
	s = Fn27948(m, 8774342, e+1)
	a = m.M
	if s != 0 {
		c = f
		goto d
	}
	if f != 0 {
		goto g
	}
	c = g
d:
	k = g + 20
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != 0 {
		g = k
		e = l
		f = c
		goto f
	}
	if c == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 0 {
		goto h
	}
	o = 0
	p = Fn15111(m, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if p <= 0 {
		b = o
		goto b
	}
	x = Fn15914(m, c, p)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		b = o
		goto b
	}
c:
	b = 1
b:
	m.G0 = d + 16
	return b
e:
	b = 0
	goto b
g:
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8966462, 140, 8612918)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	Fn14961(m, 57, 252, 8908320, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = 0
	goto b
h:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8984046, 208, 8772821)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 57, 129, h, h)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		b = h
		goto b
	}
a:
	return 0
}
func Fn18682(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, s, c, j, h, d, e, t, u, b, k, l, n, v, w, i int32
	var x, o, y, p, q, r, z, A, B, C, D, f int32
	g = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	if l0 == g {
		f = g
		goto c
	}
	if l1 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		goto b
	}
	h = l1
	d = j
	e = g
e:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if t != 115 {
		b = e
		goto d
	}
	u = Fn27948(m, 8774342, d+1)
	a = m.M
	if u != 0 {
		b = e
		goto d
	}
	if e != 0 {
		goto f
	}
	b = h
d:
	k = h + 20
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != 0 {
		h = k
		d = l
		e = b
		goto e
	}
	if b == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 0 {
		goto g
	}
	o = Fn15111(m, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	p = 0
	if p < o {
		goto h
	}
	q = p
i:
	r = q
j:
	z = Fn15914(m, b, r)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto b
	}
	f = 0
c:
	m.G0 = c + 16
	return f
f:
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8966804, 335, 8613293)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	Fn14961(m, 57, 252, 8908320, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = 0
	goto c
b:
	f = 1
	goto c
g:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8984331, 441, 8772852)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 129, i, i)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		r = i
		goto j
	}
a:
	return 0
h:
	q = o
	goto i
}
func Fn19134(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, q, d, e, f, g, r, s, t, u, h, v, w, x, i int32
	var y, z, j, k, A, B, C, l, n, D, E, o int32
	var p int64
	c = m.G0
	b = c + -64
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	d = c + -48
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + -52
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(d))) = 8598478
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = p
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == e {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto b
	}
	r = m.T0[g].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8983602, 70, 8462575)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 57, 182, h, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8983602, 117, 8456157)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 201, i, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	j = z - 2
	if j != 0 {
		goto d
	}
	k = -1
e:
	o = k
f:
	m.G0 = b - -64
	return o
b:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, q, c+-48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if n == 0 {
		goto c
	}
	m.T0[n].(func(*base.Module, int32))(m, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = E
	goto f
a:
	return 0
d:
	k = j
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto h
}
func Fn19676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var w, x, c, o, p, g, h, i, j, q, k, a, l, e, r, y int32
	var n, s, z, d, A, t, B, C, D, u, f, v int32
	w = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+14)) = uint8(w)
	if l3 != 0 {
		o = 134217728
		if uint32(o) <= uint32(l3) {
			p = o
		} else {
			p = l3
		}
		h = l1
		j = l2
		k = l3
		l = p
		g = h
		i = j
		q = k
		a = l
		for {
			if a != 0 {
				e = 0
				for {
					r = int32(uint32(e) >> 3)
					y = int32(*(*uint8)(unsafe.Add(b, uint32(i+r))))
					n = e & 7
					s = 128
					z = y << (uint(n) % 32) & s
					*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(z)
					d = 1
					A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
					Fn19669(m, c+15, c+14, d, d, l0+128, l0+32, int32(uint32(A)>>(uint(d)%32))&d)
					b = m.M
					t = g + r
					B = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
					C = int32(*(*uint8)(unsafe.Add(b, uint32(c)+14)))
					D = B&(int32(-129)>>(uint(n)%32)) | int32(uint32(C&s)>>(uint(n)%32))
					*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(D)
					u = e + d
					if a<<3 != u {
						e = u
						continue
					}
					break
					break
				}
			} else {
			}
			f = q - a
			if uint32(f) < uint32(a) {
				v = f
			} else {
				v = a
			}
			if f != 0 {
				h = g + a
				j = i + a
				k = f
				l = v
				g = h
				i = j
				q = k
				a = l
				continue
			}
			break
			break
		}
	} else {
	}
	m.G0 = c + 16
	return 1
}
func Fn19919(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, d, b, c, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z int32
	_, _ = r, t
	e = m.G0
	d = e - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(f) <= uint32(b) {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(g) <= uint32(b) {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(b) < uint32(i) {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = b
a:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = Fn19933(m, x, l1, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = y
	m.G0 = d + 16
	return
c:
	n = *(*int32)(unsafe.Add(a, _consts[136]))
	if n != 0 {
		goto f
	}
g:
	v = *(*int32)(unsafe.Add(a, _consts[138]))
	m.T0[v].(func(*base.Module, int32))(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
d:
	k = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if k == 0 {
		goto c
	}
	Fn19856(m, c, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = b
	goto a
b:
	return
f:
	o = *(*int32)(unsafe.Add(a, _consts[137]))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = 25702016
	s = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = s - p
	t = 25702052
	u = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = u - 1
	goto g
}
func Fn19926(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, q, g, h, r, s, i, e, b, t, j, k, u, v, w, x int32
	var f, y, l, z, n, A, o, B, p, d int32
	c = 0
	if l1 < c {
		d = c
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+152)))
	g = int32(uint32(q)>>2) & 3
	if g != 0 {
		goto d
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+144)))
	if uint32(s) <= uint32(l1) {
		d = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	e = i + l1*40
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if i == 0 {
		f = c
		goto b
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	k = 514
	if j&k != k {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if u != 1 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = v
b:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if uint32(y) <= uint32(t&255) {
		d = f
		goto a
	}
	l = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if z != 0 {
		d = l
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(n)
	A = *(*int32)(unsafe.Add(a, uint32(b)+304))
	o = A - 1
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = o
	if o != 0 {
		goto e
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b)+310)))
	p = B
f:
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(p)
	d = l
a:
	return d
d:
	if g == 1 {
		goto g
	}
	h = 4
h:
	if uint32(h) <= uint32(l1) {
		d = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1<<2+g<<5)+uint32(_consts[141])))
	return r
g:
	h = 8
	goto h
c:
	if j&1 != 0 {
		f = c
		goto b
	}
	w = Fn19870(m, e, 1)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		f = w
		goto b
	}
	return 0
e:
	p = 0
	goto f
}
func Fn19954(m *base.Module, l0 int32) {
	a := m.M
	var f, d, b, c, g, h, i, j, k, e, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E int32
	_, _, _ = i, z, B
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = f - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	if d == 0 {
		goto d
	}
e:
	return
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		goto f
	}
	e = b
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn19979(m, e, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(o) <= uint32(l0) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(p) <= uint32(l0) {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(l0) < uint32(r) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l0
	return
f:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	i = m.T0[h].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l0)))
		e = k
		goto g
	}
a:
	return
b:
	v = *(*int32)(unsafe.Add(a, _consts[136]))
	if v != 0 {
		goto i
	}
j:
	D = *(*int32)(unsafe.Add(a, _consts[138]))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if t == 0 {
		goto b
	}
	Fn19856(m, b, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return
h:
	q = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l0
	return
i:
	w = *(*int32)(unsafe.Add(a, _consts[137]))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 25702016
	A = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = A - x
	B = 25702052
	C = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = C - 1
	goto j
}
func Fn19980(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, b, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z int32
	_, _ = t, v
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto e
	}
	if l0 != 0 {
		goto f
	}
a:
	z = m.G0
	m.G0 = z + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if e&144 == 0 {
		goto g
	}
h:
	Fn19982(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
i:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(h) <= uint32(l0) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(i) <= uint32(l0) {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(l0) < uint32(k) {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l0
	goto a
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto i
	}
	goto h
b:
	return
c:
	p = *(*int32)(unsafe.Add(a, _consts[136]))
	if p != 0 {
		goto k
	}
l:
	x = *(*int32)(unsafe.Add(a, _consts[138]))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if n == 0 {
		goto c
	}
	Fn19856(m, b, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l0
	goto a
k:
	q = *(*int32)(unsafe.Add(a, _consts[137]))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = 25702016
	u = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = u - r
	v = 25702052
	w = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = w - 1
	goto l
}
func Fn20114(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, i, j, d, k, l, n, e, o, y, z, p, q, r, s, t int32
	var u, b, A, B, f, g, h, v, C, D, E, w, x, F int32
	c = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if i == c {
		goto b
	}
	j = i
	d = l1 + 1
	k = c
c:
	l = (k + j&223) * -1640531535
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n != 0 {
		j = n
		d = d + 1
		k = l
		goto c
	}
	e = l
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o != 0 {
		goto e
	}
	q = l0 + 4
	r = l0 + 8
f:
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	if s != 0 {
		goto g
	}
h:
	F = *(*int32)(unsafe.Add(a, _consts[142]))
	return F
b:
	e = c
	goto d
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = base.I32_rem_u_s(e, y)
	p = o + z<<3
	q = p
	r = p + 4
	goto f
g:
	t = r
	u = s
i:
	b = *(*int32)(unsafe.Add(a, uint32(t)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e != A {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = B
	g = l1
j:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if h == v {
		goto k
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[143]))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[143]))))
	if D != E {
		goto a
	}
l:
	w = 1
	f = f + w
	g = g + w
	goto j
a:
	x = u - 1
	if x != 0 {
		t = b
		u = x
		goto i
	}
	goto h
k:
	if h != 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	return C
}
func Fn20128(m *base.Module, l0 int32) {
	a := m.M
	var o, b, e, f, c, g, p, q, r, s, h, d, i, j, k, l int32
	var t, u, v, n, w, x, y, z, A, B, C, D, E, F, G int32
	_, _ = B, D
	o = m.G0
	b = o - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if f != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	m.G0 = b + 32
	return
b:
	c = f
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, _consts[144]))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto e
	}
f:
	x = *(*int32)(unsafe.Add(a, _consts[136]))
	if x != 0 {
		goto g
	}
h:
	F = *(*int32)(unsafe.Add(a, _consts[138]))
	m.T0[F].(func(*base.Module, int32))(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if g != 0 {
		c = g
		goto d
	}
	goto c
a:
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = *(*int32)(unsafe.Add(a, _consts[19]))
	i = *(*int32)(unsafe.Add(a, _consts[145]))
	if i == 0 {
		goto i
	}
	k = i
j:
	if uint32(d) <= 76 {
		goto k
	}
	l = 0
l:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[146]))))
	u = *(*int32)(unsafe.Add(a, uint32(k)+20))
	v = Fn27816(m, t+24457136, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+16))) = v
	if h != 0 {
		goto m
	}
	n = 9355702
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8798107
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 41675
	Fn19851(m, 4106, 8578844, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto f
i:
	j = 25709480
	*(*int32)(unsafe.Add(a, _consts[145])) = j
	k = j
	goto j
k:
	l = d
	goto l
m:
	n = h
	goto n
g:
	y = *(*int32)(unsafe.Add(a, _consts[137]))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 25702016
	C = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = C - z
	D = 25702052
	E = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = E - 1
	goto h
}
func Fn20286(m *base.Module, l0 int32) {
	a := m.M
	var av, l, T, aw, ax, n, t, U, u, V, v, w, W, o, X, Y int32
	var x, y, z, Z, aa, b, A, p, d, f, ab, ay, B, C, g, e int32
	var q, az, D, c, r, aA, ac, E, F, G, ad, ae, af, j, H, ag int32
	var aB, aC, ah, h, ai, s, I, J, K, aD, aE, L, aj, ak, N, al int32
	var am, O, aF, an, aG int32
	var ao, P, ap, Q, aq, R, ar, as, at, au, aH, i, S int64
	var k float64
	av = m.G0
	l = av - 16
	m.G0 = l
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if T&45 != 0 {
		goto m
	}
	aw = Fn20041(m, l0, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto n
	}
	if aw&2 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = l + 8
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	V = 0
	ao = 0
	v = 1
	if u == v {
		goto o
	}
	w = 3 - u
	W = U & -2
	if W <= w {
		y = w
		z = V
		goto c
	}
	o = w
p:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n+o))))
	Y = base.B2i32(X != 0)
	if X != 0 {
		y = o
		z = Y
		goto c
	}
	x = o + 2
	if x < W {
		o = x
		goto p
	}
	y = x
	z = Y
c:
	Z = 1
	aa = y ^ Z
	b = 2
	A = z
	p = n + u&Z
q:
	d = n + aa
	if uint32(d) <= uint32(p) {
		g = p
		e = v
		goto d
	}
	f = p
r:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[147]))))
	if ay&1 != 0 {
		goto s
	}
	switch ab - 43 {
	case 0:
		goto t
	default:
		C = f
	case 2:
		goto u
	}
e:
	g = C
	e = v
d:
	if uint32(d) <= uint32(g) {
		c = g
		goto f
	}
	q = g
v:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if az != 48 {
		c = q
		goto f
	}
	D = q + b
	if uint32(D) < uint32(d) {
		q = D
		goto v
	}
	c = D
f:
	if uint32(d) <= uint32(c) {
		goto w
	}
	r = 0
	P = ao
x:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(r+c))))
	ac = aA - 48
	if 9 < uint32(ac) {
		F = r
		Q = P
		G = A
		goto y
	}
	ap = base.I64_extend_i32_u(ac) + P*10
	E = r + b
	if uint32(c+E) < uint32(d) {
		r = E
		P = ap
		goto x
	}
	F = E
	Q = ap
	G = 1
y:
	if 0 <= Q {
		ad = G
		ae = F
		R = Q
		goto g
	}
	if e != 0 {
		goto z
	}
	aq = int64(-9223372036854775807 - 1)
A:
	af = G
	j = F
	as = aq
B:
	*(*int64)(unsafe.Add(a, uint32(t))) = as
	if j != 0 {
		goto h
	}
	if g != c {
		goto h
	}
	h = -1
a:
	ai = b * 19
	if uint32(j) < uint32(ai) {
		N = h
		goto i
	}
	if uint32(ai) < uint32(j) {
		goto C
	}
	s = 0
	I = c
D:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[148]))))
	aD = base.B2i32(J != K)
	if aD == 0 {
		goto E
	}
F:
	if J != K {
		goto G
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(c+b*18))))
	L = aE - 56
H:
	if L < 0 {
		N = h
		goto i
	}
	if e != 0 {
		goto I
	}
	at = int64(-9223372036854775807 - 1)
J:
	*(*int64)(unsafe.Add(a, uint32(t))) = at
	if e != 0 {
		goto K
	}
	aj = h
L:
	if L != 0 {
		goto M
	}
	ak = aj
N:
	N = ak
i:
	al = N
O:
	if 1 < al {
		goto b
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l)+8))
	S = aH
j:
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	O = 4
k:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	an = aF&-3520 | O
P:
	aG = an & 64493
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(aG)
	m.G0 = l + 16
	return
m:
	an = T
	goto P
b:
	k = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_lt(k, float64(-9.223372036854775e+18)) != 0 {
		i = int64(-9223372036854775807 - 1)
		goto l
	}
	if base.F64_gt(k, float64(9.223372036854775e+18)) != 0 {
		i = 9223372036854775807
		goto l
	}
	i = base.I64_trunc_sat_f64_s(k)
l:
	if base.F64_eq(k, float64(0)) != 0 {
		S = i
		goto j
	}
	am = 8
	if uint64(i-2251799813685248) < 18442240474082181120 {
		O = am
		goto k
	}
	if base.I64_reinterpret_f64(k) != base.I64_reinterpret_f64(base.F64_convert_i64_s(i)) {
		O = am
		goto k
	}
	S = i
	goto j
n:
	return
o:
	aa = U
	b = 1
	A = V
	p = n
	goto q
s:
	B = f + b
	if uint32(B) < uint32(d) {
		f = B
		goto r
	}
	C = B
	goto e
t:
	C = f + b
	goto e
u:
	g = f + b
	e = 0
	goto d
g:
	if e != 0 {
		goto Q
	}
	ar = 0 - R
R:
	af = ad
	j = ae
	as = ar
	goto B
w:
	ad = 1
	ae = 0
	R = ao
	goto g
z:
	aq = 9223372036854775807
	goto A
Q:
	ar = R
	goto R
h:
	if af != 0 {
		h = A
		goto a
	}
	H = j + c
S:
	ag = 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[147]))))
	if aC&ag == 0 {
		h = ag
		goto a
	}
	ah = H + b
	if uint32(ah) < uint32(d) {
		H = ah
		goto S
	}
	h = 0
	goto a
C:
	if e != 0 {
		goto T
	}
	au = int64(-9223372036854775807 - 1)
U:
	*(*int64)(unsafe.Add(a, uint32(t))) = au
	al = 2
	goto O
E:
	if uint32(s) < 17 {
		s = s + 1
		I = I + b
		goto D
	}
	goto F
G:
	L = (base.I32_extend8_s(J) - base.I32_extend8_s(K)) * 10
	goto H
I:
	at = 9223372036854775807
	goto J
K:
	aj = 3
	goto L
M:
	ak = 2
	goto N
T:
	au = 9223372036854775807
	goto U
}
func Fn20315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, e, b, g, d, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, c int32
	_, _ = u, w
	f = m.G0
	e = f - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	b = Fn19933(m, l0, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	d = Fn20316(m, l0, l1, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if l0 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(i) <= uint32(b) {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(j) <= uint32(b) {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(l) {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
	c = d
b:
	m.G0 = e + 16
	return c
a:
	return 0
e:
	c = 7
	goto b
c:
	q = *(*int32)(unsafe.Add(a, _consts[136]))
	if q != 0 {
		goto g
	}
h:
	y = *(*int32)(unsafe.Add(a, _consts[138]))
	m.T0[y].(func(*base.Module, int32))(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = d
	goto b
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if o == 0 {
		goto c
	}
	Fn19856(m, l0, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = d
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	c = d
	goto b
g:
	r = *(*int32)(unsafe.Add(a, _consts[137]))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 25702016
	v = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = v - s
	w = 25702052
	x = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = x - 1
	goto h
}
func Fn20355(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, o, p, g, q, h, r, s, i, j, t, c, k, d, e, u int32
	var v, w, l, x, n, y, z, A, f, B int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+181)))
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+77)))
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(q)
	h = l0 + 4
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+78)))
	if s&1 == 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 2 <= c {
		goto f
	}
g:
	if r&1 == 0 {
		goto h
	}
i:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+95)))
	if z == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A | 16
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = B + 1
	return f
d:
	i = 0
	j = Fn20054(m, b, i, h, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if j != 0 {
		f = j
		goto b
	}
	goto e
c:
	return 0
f:
	k = 4
	d = c<<(uint(k)%32) - k
	e = c + 1
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u+d)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+78)))
	if w&1 == 0 {
		goto k
	}
l:
	n = e - 1
	if 2 < uint32(n) {
		d = d - 16
		e = n
		goto j
	}
	goto g
k:
	l = Fn20054(m, b, e-2, h, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if l != 0 {
		f = l
		goto b
	}
	goto l
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y & -2
	goto i
}
func Fn20380(m *base.Module, l0 int32) {
	a := m.M
	var P, e, Q, R, S, T, o, f, c, g, t, j, b, u, v, w int32
	var x, U, y, z, V, W, A, B, X, Y, Z, aa, C, D, ab, E int32
	var ac, F, ad, G, ae, H, af, ag, ah, ai, h, i, aj, I, J, d int32
	var ak, p, q, r, k, al, am, s, K, an, ao, L, N, l, n, ap int32
	var aq, O int64
	P = m.G0
	e = P - 32
	m.G0 = e
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if Q == 11 {
		goto e
	}
	o = l0 + 168
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = e + 28
	g = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(g) <= uint32(f) {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(o)))
	b = j + f
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	v = int32(uint32(u) >> 4)
	if uint32(u) <= 191 {
		h = v
		i = 1
		goto b
	}
	switch v - 12 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
	C = f + 8
	if uint32(g) <= uint32(C) {
		goto j
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if ab != 0 {
		goto k
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if ac != 0 {
		goto l
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if ad != 0 {
		goto m
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if ae != 0 {
		goto n
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(C+j))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	h = af | (ag<<16 | ah<<24 | ai<<8)
	i = 9
b:
	O = base.I64_extend_i32_u(i) + (base.I64_extend_i32_u(h) + base.I64_extend_i32_u(f))
	if uint64(base.I64_extend_i32_u(g)) < uint64(O) {
		goto o
	}
d:
	I = h
	J = i
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	d = J
a:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	p = d + (f + ak)
	q = 9273204
	r = 4
	k = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if k == 0 {
		l = q
		n = r
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[147]))))
	if am&2 == 0 {
		l = q
		n = r
		goto c
	}
	s = p
	K = k
q:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[147]))))
	if ao&6 == 0 {
		l = q
		n = r
		goto c
	}
	L = 1
	N = K - L
	if N != 0 {
		s = s + L
		K = N
		goto q
	}
	l = 8557735
	n = 2
c:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	Fn20400(m, k+n, l0+40, l, e+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto r
	}
s:
	m.G0 = e + 32
	return
e:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aq = *(*int64)(unsafe.Add(a, uint32(R+S*24-8)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aq
	Fn20400(m, 30, l0+40, 9005770, e)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		goto s
	}
r:
	return
f:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	d = t
	goto a
i:
	A = f + 4
	if uint32(g) <= uint32(A) {
		goto t
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(A+j))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	h = X | (Y<<16 | Z<<24 | aa<<8)
	i = 5
	goto b
h:
	y = f + 2
	if uint32(g) <= uint32(y) {
		goto u
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(y+j))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	h = V | W<<8
	i = 3
	goto b
g:
	w = f + 1
	if !(uint32(g) <= uint32(w)) {
		U = int32(*(*uint8)(unsafe.Add(a, uint32(w+j))))
		h = U
		i = 2
		goto b
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	d = x
	goto a
u:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	d = z
	goto a
t:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	d = B
	goto a
j:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	d = D
	goto a
k:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	d = E
	goto a
l:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	d = F
	goto a
m:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	d = G
	goto a
n:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	d = H
	goto a
o:
	aj = *(*int32)(unsafe.Add(a, uint32(o)+40))
	if uint64(base.I64_extend_i32_u(g-aj)) < uint64(O) {
		I = 0
		J = 0
		goto p
	}
	goto d
	goto d
}
func Fn20410(m *base.Module, l0 int32) {
	a := m.M
	var d, e, c, f, b, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y int32
	_, _ = s, u
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto e
	}
	if l0 != 0 {
		goto f
	}
a:
	y = m.G0
	m.G0 = y + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if 2 <= uint32(c) {
		goto g
	}
	Fn20375(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(g) <= uint32(l0) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(h) <= uint32(l0) {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(l0) < uint32(j) {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l0
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c - 1
	goto a
b:
	return
c:
	o = *(*int32)(unsafe.Add(a, _consts[136]))
	if o != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, _consts[138]))
	m.T0[w].(func(*base.Module, int32))(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if l == 0 {
		goto c
	}
	Fn19856(m, b, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l0
	goto a
i:
	p = *(*int32)(unsafe.Add(a, _consts[137]))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = 25702016
	t = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = t - q
	u = 25702052
	v = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = v - 1
	goto j
}
func Fn20431(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, q, c, r, b, f, j, g, d, h, s, e, t, u, k, v int32
	var l, w, n, x, o, y, z, p, A int32
	i = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if r == i {
		goto a
	}
	f = l1
	g = i
	h = 1
	b = f
	j = g
	d = h
c:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s | 256
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if e == 0 {
		o = d
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if t != 0 {
		k = 9011843
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if u == 0 {
		f = e
		g = b
		h = d + 1
		b = f
		j = g
		d = h
		goto c
	}
	k = 9026684
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	l = (v + 120) & 255
	if uint32(l) <= 2 {
		goto f
	}
	n = 9072463
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	Fn19917(m, l0, 8806022, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	o = d + 1
d:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if y&6 != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(z)+136))
	if p <= 0 {
		goto a
	}
	if o <= p {
		goto a
	}
	Fn19917(m, l0, 9028978, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[149])))
	n = w
	goto g
b:
	return
}
func Fn20479(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, g, o, c, h, p, q, j, k, l, r, e, d, s, i, t int32
	var u, v, b, f int32
	_ = t
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == 0 {
		goto a
	}
	g = Fn20600(m, l0, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if g == l2 {
		goto a
	}
	if l1 == 0 {
		goto c
	}
	c = l1
f:
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h&532480 == 0 {
		goto d
	}
	if h&524288 != 0 {
		goto g
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if q != 114 {
		goto d
	}
	j = c + 12
h:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k != 0 {
		c = k
		goto f
	}
c:
	e = 83
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(d)+112))
	i = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if s <= i {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = i + 1
	v = *(*int32)(unsafe.Add(a, uint32(d)+104))
	b = v + i*20
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(f)
a:
	return
b:
	return
j:
	l = 82
	if h&4194304 != 0 {
		e = l
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if r == 176 {
		e = l
		goto e
	}
	goto c
d:
	goto j
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j = p + 8
	goto h
i:
	t = Fn20060(m, d, e, g, l2, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	return
}
func Fn20531(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, p, b, c, j, q, k, l, n, r, o, s, g, t, u, v int32
	var h, w, f, i, x, y, z, d int32
	_ = x
	e = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	if l0 == e {
		d = e
		goto a
	}
	c = l0
d:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&532480 != 0 {
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	o = r
f:
	switch o&255 - 44 {
	case 0:
		goto g
	default:
		f = c
	case 8:
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	i = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(i)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14117
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(base.B2i32(l2 != i))
	if f == i {
		d = e
		goto a
	}
	x = Fn20461(m, b+4, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	d = z
a:
	m.G0 = b + 32
	return d
e:
	if j&524288 != 0 {
		goto i
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if k != 114 {
		o = k
		goto f
	}
	l = c + 12
j:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		c = n
		goto d
	}
	d = e
	goto a
i:
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = q + 8
	goto j
g:
	g = c
k:
	t = *(*int32)(unsafe.Add(a, uint32(g)+12))
	u = Fn20531(m, t, l1, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	if u != 0 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if w == 44 {
		g = h
		goto k
	}
	f = h
	goto b
h:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = s
	goto b
c:
	return 0
l:
	d = 1
	goto a
}
func Fn20713(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, d int32
	_, _ = q, s
	b = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	c = l1 + 60
	if b != c {
		goto e
	}
f:
	Fn20760(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = d
	*(*uint16)(unsafe.Add(a, uint32(l1)+44)) = uint16(d)
	return
e:
	if l0 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(e) <= uint32(b) {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(f) <= uint32(b) {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(h) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
b:
	w = 3
	*(*uint16)(unsafe.Add(a, uint32(l1)+48)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c
	goto f
c:
	if b == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[136]))
	if l != 0 {
		goto h
	}
i:
	u = *(*int32)(unsafe.Add(a, _consts[138]))
	m.T0[u].(func(*base.Module, int32))(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if j == 0 {
		goto c
	}
	Fn19856(m, l0, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto b
a:
	return
h:
	n = *(*int32)(unsafe.Add(a, _consts[137]))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 25702016
	r = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = r - o
	s = 25702052
	t = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = t - 1
	goto i
}
func Fn20764(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, s, t, u, j, v, w, f, k, x, l, y, z, n int32
	var A, g, h, o, p, B, C, D, E, F, G, H, i, q, r, e int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch s - 168 {
	case 0, 2:
		goto b
	default:
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if z&8 == 0 {
		e = c
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	if n == 0 {
		e = c
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = 8
	h = c
	o = n
	p = c
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B+h))))
	if C == 65534 {
		goto d
	}
	i = o
e:
	q = p + 1
	if uint32(q) < uint32(i) {
		g = g + 16
		h = h + 2
		o = i
		p = q
		goto c
	}
	return 0
a:
	return e
b:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t != u {
		e = c
		goto a
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	if j != 0 {
		goto f
	}
g:
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(y)
	return 2
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	f = v
	k = j
h:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if x == w {
		e = c
		goto a
	}
	l = k - 1
	if l != 0 {
		f = f + 2
		k = l
		goto h
	}
	goto g
i:
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(r)
	e = r
	goto a
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	E = *(*int32)(unsafe.Add(a, uint32(D+g)))
	F = Fn20651(m, 0, l1, E, A)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto j
	}
	if F == 0 {
		goto i
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	i = H
	goto e
j:
	return 0
}
func Fn20820(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, p, q, b int64
	var r, f, c, h, s, t, l, d, u, v, w, x, i, e, n, o int32
	var y, z, A, B, g, C int32
	var j float64
	_ = x
	k = 0
	r = m.G0
	f = r - 16
	m.G0 = f
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if h&36 != 0 {
		goto d
	}
	if h&8 != 0 {
		goto e
	}
	if h&18 == 0 {
		b = k
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s == 0 {
		b = k
		goto a
	}
	t = m.G0
	l = 16
	d = t - l
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	x = Fn20042(m, u, d+8, v, w)
	a = m.M
	q = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + l
	b = q
a:
	i = 0
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if e == i {
		g = i
		goto b
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	o = 514
	if n&o != o {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if y != 1 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = z
b:
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	Fn19851(m, base.I32_wrap_i64(b), 8580213, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto f
	}
	m.G0 = f + 16
	return
d:
	p = *(*int64)(unsafe.Add(a, uint32(c)))
	b = p
	goto a
e:
	j = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(j, float64(-9.223372036854775e+18)) != 0 {
		goto g
	}
	if base.F64_gt(j, float64(9.223372036854775e+18)) != 0 {
		goto h
	}
	b = base.I64_trunc_sat_f64_s(j)
	goto a
g:
	b = int64(-9223372036854775807 - 1)
	goto a
h:
	b = 9223372036854775807
	goto a
c:
	if n&1 != 0 {
		g = i
		goto b
	}
	A = Fn19870(m, e, 1)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		g = A
		goto b
	}
f:
	return
}
func Fn20862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, e, l, c, s, i, d, n, t, j, o, f, u, k, g, v int32
	var h, p, w, x, y, z, b, q, A int32
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+6)))
	if r&1056 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if e == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < l {
		goto d
	}
e:
	Fn20698(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	return 0
b:
	return 1
c:
	return 2
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = 0
	d = l
g:
	n = e + 8 + i*48
	t = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if t != s {
		b = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(n)))
	if j == 0 {
		b = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(o)+280))
	if f == 0 {
		b = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if j == u {
		goto h
	}
	k = f
i:
	g = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if g == 0 {
		b = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if v != j {
		k = g
		goto i
	}
	h = g
	p = k + 12
j:
	if c == 0 {
		b = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(p))) = w
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x + 1
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	b = z
a:
	q = i + 1
	if q < b {
		i = q
		d = b
		goto g
	}
	goto e
h:
	h = f
	p = o + 280
	goto j
f:
	return 0
}
func Fn20995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, n, b, i, o, f, p, q, r, s, t, d, u, v, g, w int32
	var x, e, y, z, A, B int32
	var j, h, k, l int64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	j = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	h = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = Fn21001(m, c, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if i != 0 {
		e = i
		goto a
	}
	f = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p != 0 {
		d = f
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+24))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q == 0 {
		goto e
	}
	if k <= h {
		d = f
		goto c
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = m.T0[r].(func(*base.Module, int32, int32, int32, int64) int32)(m, c, b, 1, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	d = s
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u == 0 {
		e = d
		goto a
	}
	if d != 0 {
		e = d
		goto a
	}
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = m.T0[v].(func(*base.Module, int32, int32, int32, int64) int32)(m, c, b, 0, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x == 0 {
		e = g
		goto a
	}
	if g == 0 {
		goto g
	}
	e = g
a:
	l = *(*int64)(unsafe.Add(a, uint32(b)+24))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y == 0 {
		goto h
	}
	if j <= l {
		goto d
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
d:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = z | base.B2i32(B != 0) | 78
	return e
b:
	return 0
e:
	if k < h {
		goto f
	}
	d = f
	goto c
h:
	if j < l {
		goto i
	}
	goto d
	goto d
}
func Fn21083(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, Q, o, b, R, c, p, e, u, S, f, v, T, w, g, x int32
	var q, y, z, A, B, U, V, h, W, X, C, Y, Z, aa, D, ab int32
	var ac, ad, r, ae, af, ag, ah, ai, aj, ak, al, am, an, E, ao, ap int32
	var d, s, i, F, aq, j, G, ar, H, k, I, t, J, K, L, N int32
	var as, at, l, au, av, O, aw, ax, ay int32
	var az, aA, n, aB, aC, aD, aE int64
	_, _ = ai, ak
	P = m.G0
	m.G0 = P - 32
	Q = m.G0
	if Q < 0 {
		goto g
	}
	o = l1 + l2<<5
	b = o + 8
	R = m.G0
	c = R - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	x = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	q = x & 255
	if 0 <= x {
		goto i
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	z = y & 255
	if 0 <= y {
		goto j
	}
	A = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	if 0 <= A {
		goto k
	}
	B = 1
	U = Fn21085(m, g+B, c+8)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V & 2147483647
	h = U + B
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	W = Fn21085(m, h+g, o+32)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = W + X
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
e:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.G0 = c + 16
	if aa == 0 {
		goto a
	}
	D = l2 + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ab <= D {
		goto a
	}
	Fn21083(m, l0, l1, D)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ad != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r != 0 {
		goto l
	}
m:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	aB = int64(*(*int32)(unsafe.Add(a, uint32(b)+48)))
	aC = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	E = Fn21093(m, l0, aB+(base.I64_extend_i32_s(l2)<<31+aC<<37)+68719476736)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E == 0 {
		goto a
	}
	ap = m.G0
	d = ap - 16
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	k = *(*int32)(unsafe.Add(a, uint32(s)))
	I = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	t = I & 255
	if 0 <= I {
		goto o
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	K = J & 255
	if 0 <= J {
		goto p
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(k)+3)))
	if 0 <= L {
		goto q
	}
	N = 1
	as = Fn21085(m, k+N, d+8)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at & 2147483647
	l = as + N
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	au = Fn21085(m, l+k, o+32)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = au + av
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
f:
	m.G0 = d + 16
a:
	ay = m.G0
	m.G0 = ay + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y + f + 1
	Z = Fn21085(m, v, c+8)
	a = m.M
	az = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aA = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az + aA
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + e + f
	goto e
h:
	u = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if e < u {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto e
s:
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	f = 0
u:
	v = f + (S + e)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if T != 0 {
		goto r
	}
	w = f + 1
	if e-u+w != 0 {
		f = w
		goto u
	}
	goto t
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	h = 2
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q<<7&16256 | z
	h = 3
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z<<7&16256 | q<<14&2080768 | A
	h = 4
	goto c
b:
	return
l:
	ae = *(*int32)(unsafe.Add(a, _consts[136]))
	if ae != 0 {
		goto v
	}
w:
	am = *(*int32)(unsafe.Add(a, _consts[138]))
	m.T0[am].(func(*base.Module, int32))(m, r)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto m
v:
	af = *(*int32)(unsafe.Add(a, _consts[137]))
	ag = m.T0[af].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	ai = 25702016
	aj = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = aj - ag
	ak = 25702052
	al = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = al - 1
	goto w
x:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aw + j + 1
	ax = Fn21085(m, G, d+8)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aE = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD + aE
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax + i + j
	goto f
n:
	F = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if i < F {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto f
y:
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	j = 0
A:
	G = j + (aq + i)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ar != 0 {
		goto x
	}
	H = j + 1
	if i-F+H != 0 {
		j = H
		goto A
	}
	goto z
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	l = 2
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t<<7&16256 | K
	l = 3
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K<<7&16256 | t<<14&2080768 | L
	l = 4
	goto d
}
func Fn21117(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, F, G, p, H, I, q, J, K, g, L, N, O, P, e, Q int32
	var b, R, S, T, r, s, t, h, u, U, v, i, V, W, X, f int32
	var w, j, x, y, z, Y, Z, k, l, n, A, B, aa, c, ab, o int32
	var ac, ad, ae, d, af, C int32
	var D int64
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if E == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if F != 0 {
		goto a
	}
	base.MemoryFill(m, l2, int32(0), int32(104))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = G - p
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+68))
	if I == p {
		goto f
	}
	q = 14172
g:
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = q
h:
	Fn21084(m, l0, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if K != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if g == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if L == 4 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = 4
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+48)) = N + 1
	Fn21103(m, l0, l2, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = m.G0
	e = P - 16
	m.G0 = e
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if Q == 0 {
		goto i
	}
j:
	m.G0 = e + 16
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	if o <= 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ac != 0 {
		goto a
	}
	ad = Fn19861(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if ad == 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	return
a:
	return
f:
	q = 14171
	goto g
b:
	return
i:
	b = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+68))
	if S == 1 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	f = X + b
	w = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	j = w & 255
	if 0 <= w {
		goto n
	}
	x = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	y = x & 255
	if 0 <= x {
		goto o
	}
	z = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	if 0 <= z {
		goto p
	}
	Y = Fn21085(m, f, e+8)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k = Y
	l = Z & 2147483647
d:
	n = l
	A = k + b
q:
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+96)) = int32(uint32(n) >> (uint(B) % 32))
	aa = n & B
	*(*uint8)(unsafe.Add(a, uint32(l2)+100)) = uint8(aa)
	c = A
c:
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = base.I64_extend_i32_s(c)
	goto j
m:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+100)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(l2)+96)) = 1
	r = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	s = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if r < t {
		goto r
	}
	h = t
s:
	if h <= b {
		goto t
	}
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(u+b))))
	if U != 0 {
		goto u
	}
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+100)) = uint8(v)
	i = b + v
	if h <= i {
		goto e
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i+u))))
	if V != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+96)) = 1
	c = b + 2
	goto c
r:
	h = r
	goto s
t:
	c = b
	goto c
u:
	c = b
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+96)) = 0
	c = i
	goto c
n:
	n = j
	A = b + 1
	goto q
o:
	k = 2
	l = j<<7&16256 | y
	goto d
p:
	k = 3
	l = y<<7&16256 | j<<14&2080768 | z
	goto d
v:
	C = base.I32_wrap_i64(D)
	if C != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = d
	goto a
k:
	D = base.I64_extend_i32_u(o+1)<<2 + 8
	d = Fn19863(m, D)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if d != 0 {
		goto v
	}
	goto l
w:
	base.MemoryFill(m, d, int32(0), C)
	goto x
}
func Fn21280(m *base.Module, l0 int32) {
	a := m.M
	var d, b, h, i, e, j, c, f, k, l, n, o, p, q, r, s int32
	var t, u, v, w, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto a
	}
	b = d
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(h) < uint32(i) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == j {
		goto e
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(q) <= uint32(r) {
		goto h
	}
b:
	t = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[t].(func(*base.Module, int32))(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v - 1
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		b = g
		goto d
	}
a:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto f
g:
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(k) <= uint32(f) {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f + 1
k:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p - 1
	goto c
j:
	l = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[l].(func(*base.Module, int32))(m, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto k
	}
i:
	return
l:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	goto c
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if s&2 == 0 {
		goto l
	}
	goto b
	goto b
}
func Fn21375(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, q, d, r, h, n, f, i, j, k, o, s, t, u, v, e int32
	var g, b, w, p, x, y, z, A, B, c int32
	l = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if r&1 != 0 {
		c = l
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if n == 0 {
		goto e
	}
	f = h + 40
	i = 1
	j = n
f:
	k = 0
	o = *(*int32)(unsafe.Add(a, uint32(f-4)))
	if o == k {
		e = k
		g = j
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if s != 0 {
		e = k
		g = j
		goto b
	}
	t = Fn21324(m, o, l1, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+88))
	e = t
	g = v
b:
	if uint32(g) <= uint32(i) {
		b = e
		goto d
	}
	if e == 0 {
		f = f + 28
		i = i + 1
		j = g
		goto f
	}
	b = e
d:
	if l1 == 0 {
		c = b
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if w&8 == 0 {
		c = b
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if p != 0 {
		goto g
	}
	if l0 == 0 {
		c = b
		goto a
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z <= 0 {
		c = b
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn21452(m, l1, l0, 8533795, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	c = b
a:
	m.G0 = d + 16
	return c
e:
	b = l
	goto d
c:
	return 0
g:
	if l0 == 0 {
		c = b
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if 0 < x {
		goto h
	}
	c = b
	goto a
}
func Fn21497(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, o, b, i, j, k, e, p, q, l, r, g, f, s, t, u int32
	var v, h, w, x, y, n, z, A, B, c int32
	d = 0
	o = m.G0
	b = o - 2096
	m.G0 = b
	if l1 == d {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	if i == 0 {
		c = d
		goto a
	}
	j = d
	k = i
c:
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+2080)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(e)
	p = j & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2048
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l0, b+4, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if l != 0 {
		goto d
	}
	g = 43
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if s == 0 {
		c = g
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	if t != 0 {
		c = g
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2048)))
	if u != 0 {
		c = g
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if v != 0 {
		goto e
	}
	h = 8904242
f:
	w = Fn27955(m, f)
	a = m.M
	x = Fn27955(m, h)
	a = m.M
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	n = Fn21496(m, l1, f, w, h, x, y&1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if n != 0 {
		c = n
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	j = B
	k = A
	goto c
a:
	m.G0 = b + 2096
	return c
b:
	return 0
d:
	if l == 2 {
		c = 42
		goto a
	}
	c = 0
	goto a
e:
	h = b + 13
	goto f
}
func Fn21539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var k, b, l, f, n, g, o, h, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, d, c, e, i, j int32
	k = *(*int32)(unsafe.Add(a, _consts[151]))
	b = m.T0[k].(func(*base.Module, int32, int32) int32)(m, 1, l2+72)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	i = 27
	j = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	return i
a:
	return 0
e:
	if l2 != 0 {
		goto g
	}
h:
	if l3 != 0 {
		goto i
	}
j:
	if l5 != 0 {
		goto k
	}
b:
	if l7 == 0 {
		goto c
	}
	h = Fn22113(m, l7, l8)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	if h != 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[r].(func(*base.Module, int32))(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	u = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[u].(func(*base.Module, int32))(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	x = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[x].(func(*base.Module, int32))(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn21512(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn21512(m, b+28)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[B].(func(*base.Module, int32))(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return 27
g:
	base.MemoryCopy(m, b+68, l1, l2)
	goto h
c:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1048576
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = b + 28
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1048576
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	i = d
	j = b
	goto f
i:
	f = Fn22113(m, l3, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	if f == 0 {
		goto d
	}
	goto j
k:
	g = Fn22113(m, l5, l6)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	if g == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn21593(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var q, r, f, e, s, g, b, h, t, i, u, j, k, v, l, w int32
	var c, n, o, d, x int32
	var p int64
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto d
	}
	f = 2
	if l1 != 0 {
		d = f
		goto a
	}
	if l2 != 0 {
		d = f
		goto a
	}
	e = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if s == e {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto e
	}
f:
	o = l0 - -64
	p = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(o))) = p
	d = 0
a:
	x = m.G0
	m.G0 = x + 32
	return d
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b = g
	h = e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = t << 1 & 4
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(u) <= uint32(i) {
		goto c
	}
	j = 2
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k == 0 {
		c = j
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	l = m.T0[k].(func(*base.Module, int32, int64, int32) int32)(m, v, 0, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto h
	}
	switch l + 1 {
	case 0:
		c = j
		goto b
	case 1:
		goto c
	case 2, 3:
		goto i
	default:
	}
	c = 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 1
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n != 0 {
		b = n
		h = c
		goto g
	}
	if c != 0 {
		d = c
		goto a
	}
	goto f
c:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	c = h
	goto b
i:
	c = l
	goto b
h:
	return 0
}
func Fn21852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, b, c, g, e, h, i, d, n, j, o, f, p, k, q, r int32
	var s, t, u int32
	l = m.G0
	b = l - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if g != e {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	f = 1
d:
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(f)
	if l0 == 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if p&8 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if k != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[152]))
	if s <= 0 {
		goto a
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	Fn21456(m, l0, 8950326, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto g
	}
a:
	m.G0 = b + 16
	return 0
h:
	i = g - e
	if uint32(i) < uint32(l3) {
		goto i
	}
	d = l3
j:
	if d != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = d
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	j = n + d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = base.B2i32(j == o)
	goto d
b:
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if h != 0 {
		goto h
	}
	goto c
i:
	d = i
	goto j
k:
	base.MemoryCopy(m, l2, e+h, d)
	goto l
e:
	q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if q <= 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[152]))
	if 0 < r {
		goto f
	}
	goto a
g:
	return 0
}
func Fn21873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var G, H, b, e, j, k, f, l, I, J, n, o, p, q, r, s int32
	var g, t, K, L, u, v, w, x, N, c, y, O, P, d, Q, z int32
	var R, S, A, B, h, C, T, U, D, E, F, V, W, i int32
	G = 0
	H = m.G0
	b = H - 16
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(G)
	e = l0 + 4
e:
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == j {
		goto f
	}
	f = k
	l = j
g:
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	n = I + l - J
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		f = o
		l = n
		goto g
	}
	p = n
h:
	if uint32(l3) <= uint32(p) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == r {
		goto i
	}
	g = s
	t = r
j:
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	u = K + t - L
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if v != 0 {
		g = v
		t = u
		goto j
	}
	w = u
k:
	x = b + 12
	N = m.G0
	c = N - 16
	m.G0 = c
	if l2 != 0 {
		goto l
	}
	y = 0
m:
	if y == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	O = Fn21284(m, e, l3-w, 14558, c+8, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = O
o:
	m.G0 = c + 16
	if d != 0 {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if S != 0 {
		goto e
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B == A {
		goto q
	}
	h = B
	C = A
r:
	T = *(*int32)(unsafe.Add(a, uint32(h)+12))
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	D = T + C - U
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if E != 0 {
		h = E
		C = D
		goto r
	}
	F = D
s:
	if uint32(l3) <= uint32(F) {
		goto b
	}
	Fn21447(m, l2, 8654065, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	i = 15
c:
	m.G0 = b + 16
	return i
d:
	i = 0
	goto c
b:
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(W)
	goto d
f:
	p = 0
	goto h
i:
	w = 0
	goto k
l:
	y = q
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	d = 43
	goto o
a:
	return 0
p:
	if d == 81 {
		goto d
	}
	if uint32(d) <= 101 {
		goto t
	}
	z = 8589576
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	Fn21447(m, l2, 8573679, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	i = 15
	goto c
t:
	Q = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[7])))
	z = Q
	goto u
q:
	F = 0
	goto s
}
func Fn21945(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var g, n, a, i, c, j, b, k, o, d, h, p, l, e int32
	g = 0
	n = int32(*(*uint8)(unsafe.Add(f, uint32(l0))))
	if 25 < uint32((n&223-65)&255) {
		e = g
		goto a
	}
	a = 2
f:
	i = l0 + a
	c = int32(*(*uint8)(unsafe.Add(f, uint32(i-1))))
	if c == 0 {
		e = g
		goto a
	}
	if uint32((c-48)&255) < 10 {
		goto c
	}
	if uint32((c&-33-65)&255) < 26 {
		goto c
	}
	j = c - 43
	if 3 < uint32(j) {
		goto d
	}
	if j == 1 {
		goto d
	}
c:
	if a != 40 {
		goto g
	}
	o = int32(*(*uint8)(unsafe.Add(f, uint32(l0)+40)))
	d = 40
	h = o
b:
	if h != 58 {
		e = g
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(f, uint32(l0+d)+1)))
	if l1&base.B2i32(p != 47) != 0 {
		goto h
	}
	l = d
i:
	e = l
a:
	return e
d:
	d = a - 1
	h = c
	goto b
g:
	b = int32(*(*uint8)(unsafe.Add(f, uint32(i))))
	if b == 0 {
		e = g
		goto a
	}
	if uint32((b-48)&255) < 10 {
		goto e
	}
	if uint32((b&-33-65)&255) < 26 {
		goto e
	}
	k = b - 43
	if 3 < uint32(k) {
		d = a
		h = b
		goto b
	}
	if k == 1 {
		d = a
		h = b
		goto b
	}
e:
	a = a + 2
	goto f
h:
	l = 0
	goto i
}
func Fn22006(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, w, f, x, y, n, z, A, B, C, h, i, o, c, d, j int32
	var D, p, q, r, s, t, E, F, G, H, u, k, g, I, J, K int32
	var e, L, v, N, O, P, Q, b int32
	l = 0
	w = m.G0
	f = w - 16
	m.G0 = f
	x = *(*int32)(unsafe.Add(a, uint32(l0)+960))
	if x == l {
		b = l
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if y&8 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if n != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, _consts[153]))
	if B <= 0 {
		goto b
	}
g:
	Fn21458(m, l0, 8663929, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
b:
	h = 0
	i = f + 8
	o = 16401
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(h)
	if l0 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		goto c
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c)+84)))
	if d == 0 {
		goto h
	}
	j = d << 1
i:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(j+(c+84)))))
	if o == D {
		goto c
	}
	p = j - 2
	if p != 0 {
		j = p
		goto i
	}
	if 14 < uint32(d) {
		goto c
	}
	q = d
j:
	r = 1
	*(*uint16)(unsafe.Add(a, uint32(c+q<<(uint(r)%32))+86)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	s = d + r
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(s)
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(s)
c:
	t = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+964))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+960))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, t, t, E)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	u = f + 8
	k = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	if k == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	if g == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if I != 764702 {
		goto d
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(g)+84)))
	if uint32(J) < uint32(k) {
		goto d
	}
	K = k - 1
	*(*uint16)(unsafe.Add(a, uint32(g)+84)) = uint16(K)
d:
	if G == 0 {
		b = h
		goto a
	}
	e = 42
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if L&8 == 0 {
		b = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if v != 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, _consts[153]))
	if P <= 0 {
		b = e
		goto a
	}
l:
	Fn21458(m, l0, 8775164, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	b = e
a:
	m.G0 = f + 16
	return b
f:
	z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if z <= 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[153]))
	if 0 < A {
		goto g
	}
	goto b
e:
	return 0
h:
	q = h
	goto j
k:
	N = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if N <= 0 {
		b = e
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[153]))
	if 0 < O {
		goto l
	}
	b = e
	goto a
}
func Fn22054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, k, c, g, h, e, l, n, o, p, q, r, f, s, t, i int32
	var u, v, w, x, y, z, A, j, B, C, d int32
	b = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(g)
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if h&g == b {
		d = b
		goto a
	}
	if h&2 != 0 {
		d = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if l != 3 {
		d = b
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[154]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if o == 0 {
		d = b
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+28))
	f = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if l1 == 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if t&8 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if i != 0 {
		goto d
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if w <= 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	Fn21452(m, l1, l0, 8950855, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = p
	if f != 0 {
		goto f
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	j = A << 1
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	C = j | B&253
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(C)
	d = f
a:
	m.G0 = c + 16
	return d
c:
	return 0
d:
	u = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if u <= 0 {
		goto b
	}
	goto e
f:
	j = 2
	goto g
}
func Fn22057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var j, q, c, b, r, s, t, g, u, k, l, e, n, f, o, p int32
	var h, v, w, i, x, y, z, d, A int32
	j = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l5))) = j
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 1 {
		goto c
	}
	n = j
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if f != 0 {
		goto e
	}
	p = l2
	h = l3
f:
	if h == 0 {
		d = n
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+84))
	i = m.T0[w].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, p, h, c+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if i != 0 {
		d = i
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l5)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l5))) = y + z
	d = i
a:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = r
	m.G0 = c + 16
	return d
c:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(t)
	g = Fn22058(m, l0, l1, l2, l3, c+15)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if k != 0 {
		goto g
	}
	l = 81
h:
	if g != 0 {
		goto i
	}
	e = l
j:
	if g != 0 {
		d = e
		goto a
	}
	if k == 0 {
		d = e
		goto a
	}
	n = e
	goto d
b:
	return 0
g:
	l = 0
	goto h
i:
	e = g
	goto j
e:
	if !(uint32(l3) <= uint32(f)) {
		*(*int32)(unsafe.Add(a, uint32(l5))) = f
		o = *(*int32)(unsafe.Add(a, uint32(b)+104))
		*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
		p = l2 + o
		h = l3 - o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f - l3
	*(*int32)(unsafe.Add(a, uint32(l5))) = l3
	d = 0
	goto a
}
func Fn22457(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, e, q, r, s, t, f, g, u, h, v, w, x, y int32
	var z, i, c, A, j, B, C, k, l, D, E, F, n, G, H, I int32
	var d, J int32
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e == 0 {
		goto e
	}
	f = e
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = f - 1
	if h != 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	i = y
	c = z
i:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 91
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = A | u<<8
	l = k - 2
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = l
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m.T0[E].(func(*base.Module, int32, int32))(m, l0, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i - n
	*(*int32)(unsafe.Add(a, uint32(b))) = c + n
	if 3 <= uint32(k) {
		goto j
	}
b:
	d = 1
c:
	J = m.G0
	m.G0 = J + 32
	return d
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = t
	goto f
a:
	return 0
k:
	d = 0
	goto c
g:
	i = h
	c = g + 1
	goto i
h:
	d = 0
	goto c
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	m.T0[H].(func(*base.Module, int32, int32))(m, l0, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, q, c, r, s, t, d, e, f, g, u, v, w, x, h, i int32
	var j, k, n, y, b, z, A, B, C, D, E, o, p int32
	if l4 <= 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if l == 0 {
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(l0)+456))
			c = *(*int32)(unsafe.Add(a, uint32(q)+36))
			r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			t = *(*int32)(unsafe.Add(a, uint32(l1)))
			d = l2
			e = l3
			f = l4
			for {
				g = d << 2
				u = *(*int32)(unsafe.Add(a, uint32(r+g)))
				v = *(*int32)(unsafe.Add(a, uint32(g+s)))
				w = *(*int32)(unsafe.Add(a, uint32(g+t)))
				x = *(*int32)(unsafe.Add(a, uint32(e)))
				h = w
				i = v
				j = u
				k = x
				n = l
				for {
					y = int32(*(*int16)(unsafe.Add(a, uint32(j))))
					b = 2
					z = *(*int32)(unsafe.Add(a, uint32(c+y<<(uint(b)%32))+uint32(_consts[155])))
					A = int32(*(*int16)(unsafe.Add(a, uint32(i))))
					B = *(*int32)(unsafe.Add(a, uint32(c+A<<(uint(b)%32))+uint32(_consts[156])))
					C = int32(*(*int16)(unsafe.Add(a, uint32(h))))
					D = *(*int32)(unsafe.Add(a, uint32(c+C<<(uint(b)%32))))
					E = int32(uint32(z+(B+D)) >> 16)
					*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(E)
					o = n - 1
					if o != 0 {
						h = h + b
						i = i + b
						j = j + b
						k = k + b
						n = o
						continue
					}
					break
					break
				}
				p = 1
				if 2 <= f {
					d = d + p
					e = e + 4
					f = f - p
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var K, L, g, b, n, o, p, q, r, s, t, h, i, N, j, u int32
	var v, w, x, y, z, A, B, C, c, d, k, e, O, D, f, E int32
	var P, F, G, Q, H, l, R, I, J int32
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = (K + L) & 65535
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	b = l5 - 1
	if b == 0 {
	} else {
		n = b & 3
		if n != 0 {
			o = g
			p = l2
			q = b
			r = l4
			s = n
			for {
				t = 4
				h = r + t
				i = p + t
				N = *(*int32)(unsafe.Add(a, uint32(i)))
				j = (N + o) & 65535
				*(*int32)(unsafe.Add(a, uint32(h))) = j
				u = 1
				v = q - u
				w = s - u
				if w != 0 {
					o = j
					p = i
					q = v
					r = h
					s = w
					continue
				}
				break
				break
			}
			x = j
			y = i
			z = v
			A = h
		} else {
			x = g
			y = l2
			z = b
			A = l4
		}
		if uint32(l5-2) < 3 {
		} else {
			B = x
			C = z
			c = 0
			for {
				d = A + c
				k = 4
				e = y + c
				O = *(*int32)(unsafe.Add(a, uint32(e+k)))
				D = O + B
				f = 65535
				*(*int32)(unsafe.Add(a, uint32(d+k))) = D & f
				E = 8
				P = *(*int32)(unsafe.Add(a, uint32(e+E)))
				F = P + D
				*(*int32)(unsafe.Add(a, uint32(d+E))) = F & f
				G = 12
				Q = *(*int32)(unsafe.Add(a, uint32(e+G)))
				H = Q + F
				*(*int32)(unsafe.Add(a, uint32(d+G))) = H & f
				l = 16
				R = *(*int32)(unsafe.Add(a, uint32(e+l)))
				I = (R + H) & f
				*(*int32)(unsafe.Add(a, uint32(d+l))) = I
				J = C - k
				if J != 0 {
					B = I
					C = J
					c = c + l
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, E, f, g, F, l, n, h, o, p, q, r, s, t, i, u int32
	var v, b, c, d, w, j, G, x, y, z, A, H, B, C, k, D int32
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = (e + E) & 65535
	*(*int32)(unsafe.Add(a, uint32(l4))) = f
	g = l5 - 1
	if g == 0 {
	} else {
		if g&1 != 0 {
			F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
			l = *(*int32)(unsafe.Add(a, uint32(l3)+4))
			n = (F + (l + int32(uint32(f-e)>>1))) & 65535
			*(*int32)(unsafe.Add(a, uint32(l4)+4)) = n
			h = 4
			o = n
			p = l5 - 2
			q = l2 + h
			r = l3 + h
			s = l4 + h
			t = l
		} else {
			o = f
			p = g
			q = l2
			r = l3
			s = l4
			t = e
		}
		if l5 == 2 {
		} else {
			i = 8
			u = o
			v = p
			b = q + i
			c = r + i
			d = s + i
			w = t
			for {
				j = 4
				G = *(*int32)(unsafe.Add(a, uint32(b-j)))
				x = *(*int32)(unsafe.Add(a, uint32(c-j)))
				y = 1
				z = 65535
				A = (G + (x + int32(uint32(u-w)>>(uint(y)%32)))) & z
				*(*int32)(unsafe.Add(a, uint32(d-j))) = A
				H = *(*int32)(unsafe.Add(a, uint32(b)))
				B = *(*int32)(unsafe.Add(a, uint32(c)))
				C = (H + (B + int32(uint32(A-x)>>(uint(y)%32)))) & z
				*(*int32)(unsafe.Add(a, uint32(d))) = C
				k = 8
				D = v - 2
				if D != 0 {
					u = C
					v = D
					b = b + k
					c = c + k
					d = d + k
					w = B
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, h, i, j, e, k, f, B, C, l, n, o, p, q, r, s int32
	var b, c, t, u, d, D, E, v, F, G, w, H, I, x, J, K int32
	var y, z, A int32
	if l4 <= 0 {
	} else {
		g = 2
		h = l0 + l1<<(uint(g)%32)
		i = l2 + l3<<(uint(g)%32)
		j = l4 & 3
		if j == 0 {
			q = l4
			r = h
			s = i
		} else {
			e = h
			k = j
			f = i
			for {
				if l5 != 0 {
					B = *(*int32)(unsafe.Add(a, uint32(f)))
					C = *(*int32)(unsafe.Add(a, uint32(e)))
					base.MemoryCopy(m, B, C, l5)
				} else {
				}
				l = 4
				n = f + l
				o = e + l
				p = k - 1
				if p != 0 {
					e = o
					k = p
					f = n
					continue
				}
				break
				break
			}
			q = l4 & -4
			r = o
			s = n
		}
		if uint32(l4) < 4 {
		} else {
			b = r
			c = s
			t = q + 4
			for {
				u = 0
				d = base.B2i32(l5 == u)
				if d == u {
					D = *(*int32)(unsafe.Add(a, uint32(c)))
					E = *(*int32)(unsafe.Add(a, uint32(b)))
					base.MemoryCopy(m, D, E, l5)
				} else {
				}
				if d == 0 {
					v = 4
					F = *(*int32)(unsafe.Add(a, uint32(c+v)))
					G = *(*int32)(unsafe.Add(a, uint32(b+v)))
					base.MemoryCopy(m, F, G, l5)
				} else {
				}
				if d == 0 {
					w = 8
					H = *(*int32)(unsafe.Add(a, uint32(c+w)))
					I = *(*int32)(unsafe.Add(a, uint32(b+w)))
					base.MemoryCopy(m, H, I, l5)
				} else {
				}
				if d == 0 {
					x = 12
					J = *(*int32)(unsafe.Add(a, uint32(c+x)))
					K = *(*int32)(unsafe.Add(a, uint32(b+x)))
					base.MemoryCopy(m, J, K, l5)
				} else {
				}
				y = 16
				z = 4
				A = t - z
				if z < A {
					b = b + y
					c = c + y
					t = A
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, i, j, c float64
	var k, l, n, o, p, q, r, s, e, f, t, u, v, w, x, y int32
	var z, g, h, A, B, b, C int32
	d = float64(0)
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto e
	}
	if l0 == l1 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < n {
		goto g
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if o&1 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+124))
	m.T0[q].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < s {
		goto h
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if e&20 == 4 {
		goto i
	}
	f = -12
j:
	t = f&e | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if u <= 0 {
		goto b
	}
	b = 0
a:
	C = m.G0
	m.G0 = C + 32
	return b
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b = 0
	goto a
g:
	b = 0
	goto a
b:
	i = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	if v&1 == 0 {
		goto k
	}
l:
	j = *(*float64)(unsafe.Add(a, uint32(l1)+128))
	c = j
d:
	b = base.F64_gt(c, i)
	goto a
c:
	return 0
h:
	b = 0
	goto a
i:
	f = -10
	goto j
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+124))
	m.T0[x].(func(*base.Module, int32, int32))(m, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < z {
		c = d
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	if g&20 == 4 {
		goto m
	}
	h = -12
n:
	A = h&g | 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+140)) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < B {
		c = d
		goto d
	}
	goto l
m:
	h = -10
	goto n
}
func Fn22821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, i, j, c float64
	var k, l, n, o, p, q, r, s, e, f, t, u, v, w, x, y int32
	var z, g, h, A, B, b, C int32
	d = float64(0)
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto e
	}
	if l0 == l1 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < n {
		goto g
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if o&1 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+124))
	m.T0[q].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < s {
		goto h
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if e&20 == 4 {
		goto i
	}
	f = -12
j:
	t = f&e | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if u <= 0 {
		goto b
	}
	b = 0
a:
	C = m.G0
	m.G0 = C + 32
	return b
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b = 0
	goto a
g:
	b = 0
	goto a
b:
	i = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	if v&1 == 0 {
		goto k
	}
l:
	j = *(*float64)(unsafe.Add(a, uint32(l1)+128))
	c = j
d:
	b = base.F64_lt(c, i)
	goto a
c:
	return 0
h:
	b = 0
	goto a
i:
	f = -10
	goto j
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+124))
	m.T0[x].(func(*base.Module, int32, int32))(m, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < z {
		c = d
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	if g&20 == 4 {
		goto m
	}
	h = -12
n:
	A = h&g | 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+140)) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < B {
		c = d
		goto d
	}
	goto l
m:
	h = -10
	goto n
}
func Fn22829(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, r, c, s, f, t, u, v, g, w, h, i, j, k, x, l int32
	var y, z, A, n, B, C, D, o, E, d, F, G, p, H, q, I int32
	var b int32
	e = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e < s {
		b = e
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if f&1 == 0 {
		goto c
	}
	l = f
d:
	if l&2 == 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+136))
	p = m.T0[G].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	q = d + p
	*(*int32)(unsafe.Add(a, uint32(c+12))) = q
	if base.B2i32(p < 0)^base.B2i32(q < d) != 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = I
a:
	m.G0 = c + 16
	return b
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+124))
	m.T0[u].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	g = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g < w {
		b = g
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
	k = 0
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k < x {
		b = k
		goto a
	}
	l = j
	goto d
b:
	return 0
h:
	i = -10
	goto i
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+128))
	m.T0[z].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	n = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n < B {
		b = n
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	D = C | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(D)
	o = 0
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o < E {
		b = o
		goto a
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	b = 0
	goto a
}
func Fn22876(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, f, d, v, w, c, x, g, y, e, i, j, k, z int32
	var l, n, A, B, C, D, E, F, o, G, p, H, q, r, I, J int32
	var K, L, N, h, O, P, Q, R, S, T, s int32
	_, _, _, _, _, _ = A, C, I, K, P, S
	t = m.G0
	b = t - 144
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if u <= 0 {
		goto c
	}
d:
	m.G0 = b + 144
	return
c:
	f = -72
e:
	d = b + 80
	v = 64
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(v)
	w = 34
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23886646
	c = b + 16
	x = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	g = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if g == 0 {
		goto f
	}
	e = Fn26892(m, g)
	a = m.M
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if e <= 1023 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	j = i | -32
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 1
i:
	k = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if l < k {
		goto j
	}
	n = l >> 5
k:
	A = Fn26686(m, d, c, k, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn26647(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	o = Fn26638(m, b+16, F, -1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = 0
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	q = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if q < p {
		goto l
	}
	r = q >> 5
m:
	I = Fn26686(m, d, o, p, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn26647(m, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = Fn25405(m, 64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if h != 0 {
		goto n
	}
b:
	Fn26378(m, N, h, l0, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn26647(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = f + 4
	if s != 0 {
		f = s
		goto e
	}
	goto d
f:
	y = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(y)
	goto i
g:
	j = i&31 | e<<5
	goto h
j:
	n = z
	goto k
a:
	return
l:
	r = H
	goto m
n:
	P = Fn26640(m, h, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var s, f, a, h, g, t, i, j, c, d, u, k, l, v, n, w int32
	var o, p, q, e, r int32
	s = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	f = int32(*(*int16)(unsafe.Add(b, uint32(l1)+4)))
	if f < 0 {
		goto c
	}
	a = f >> 5
d:
	if l2 < a {
		goto e
	}
	r = 3
f:
	return r
c:
	a = s
	goto d
e:
	h = 1
	if uint32(l2) < uint32(a) {
		goto g
	}
	g = l2
h:
	if g == l2 {
		e = h
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if f&2 != 0 {
		goto i
	}
	i = t
j:
	j = i + l2<<1
	c = 0
	d = j
k:
	u = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	if 25 < uint32((u&65503-65)&65535) {
		e = 1
		goto a
	}
	k = 65535
	l = c + l2
	if uint32(l+1) < uint32(a) {
		goto l
	}
	n = k
m:
	if uint32(l2) < uint32(a) {
		goto n
	}
	o = k
o:
	if n&65535 != o&65535 {
		goto b
	}
	if a <= l {
		goto b
	}
	p = 1
	q = c + p
	if g-l2 == q {
		e = p
		goto a
	}
	c = q
	d = d + 2
	goto k
a:
	*(*int32)(unsafe.Add(b, uint32(l3))) = e
	r = h
	goto f
g:
	g = a
	goto h
i:
	i = l1 + 6
	goto j
p:
	e = c + 1
	goto a
b:
	goto p
l:
	v = int32(*(*uint16)(unsafe.Add(b, uint32(d+2))))
	n = v
	goto m
n:
	w = int32(*(*uint16)(unsafe.Add(b, uint32(j))))
	o = w
	goto o
}
func Fn23184(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, b, g, j, c, k, l, h int32
	var d int64
	var e float64
	f = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i <= f {
		goto a
	}
	h = f
b:
	return h
a:
	b = l0
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g != 6 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == 0 {
		goto e
	}
	k = Fn12103(m, c, 24307492, 23905572, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	if k != 0 {
		b = c + 8
		goto c
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
h:
	h = 0
	goto b
d:
	switch g - 1 {
	case 0:
	case 1:
		goto i
	default:
		goto g
	case 4:
		goto j
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_gt(e, float64(2.147483647e+09)) != 0 {
		goto k
	}
	if base.F64_lt(e, float64(-2.147483648e+09)) != 0 {
		goto l
	}
	return base.I32_trunc_sat_f64_s(e)
j:
	d = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if 2147483648 <= d {
		goto m
	}
	if d <= -2147483649 {
		goto n
	}
	return base.I32_wrap_i64(d)
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	return j
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	return 2147483647
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	return -2147483648
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	return 2147483647
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	return -2147483648
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto h
f:
	return 0
}
func Fn23256(m *base.Module, l0 int32, l1 float64, l2 int32) {
	a := m.M
	var k, c, b, l, n, o, p, q, r, g, h, s, t, d, u, v int32
	var w, x, y, z, A, B, C, D int32
	var e, i, j, f float64
	_ = o
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < k {
		goto c
	}
	e = base.F64_floor(base.F64_div(l1, float64(8.64e+07)))
	if base.F64_le(e, float64(-2.147483648e+09)) != 0 {
		goto f
	}
	if base.F64_ge(e, float64(2.147483647e+09)) != 0 {
		goto g
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+232)) = l1
	c = base.I32_trunc_sat_f64_s(e)
d:
	b = Fn25405(m, 256)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	o = Fn23248(m, b, n, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < q {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r <= 0 {
		goto i
	}
b:
	w = Fn22823(m, b, 1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = w
	y = Fn22823(m, b, 0, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = c
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.T0[C].(func(*base.Module, int32))(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	return
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = -4358189833072410624
	c = -2147483648
	goto d
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = 4865182203779665184
	c = 2147483647
	goto d
a:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	return
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
i:
	i = float64(1.838821689216e+17)
	if base.F64_gt(l1, i) != 0 {
		goto m
	}
	j = float64(-1.84303902528e+17)
	if base.F64_lt(l1, j) != 0 {
		goto n
	}
	s = Fn25718(m, l1)
	a = m.M
	if s != 0 {
		goto l
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	f = l1
	d = t
e:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = f
	u = d&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(u)
	base.MemoryFill(m, b+4, int32(0), int32(120))
	v = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(v)
	goto b
m:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if g&16 != 0 {
		f = i
		d = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
n:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if h&16 != 0 {
		f = j
		d = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = 1 - A
	goto k
}
func Fn23564(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, r, s, c, t, u, e, b, f, g, h, i, j, k, l int32
	var v int32
	var d, n, o int64
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p == 1 {
		goto a
	}
b:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(c)
	if l1 == -2147483648 {
		goto c
	}
	if l1 < 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	e = l1
f:
	b = e
	f = 0
	g = 64
	n = 0
g:
	h = 10
	i = base.I32_div_u_s(b, h)
	o = base.I64_extend_i32_u(b-i*h)<<60 | int64(uint64(n)>>4)
	j = g - 4
	k = f + 1
	if 9 < uint32(b) {
		b = i
		f = k
		g = j
		n = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = int64(uint64(o) >> (uint(base.I64_extend_i32_u(j)) % 64))
	l = k
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
	Fn23539(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto i
	}
e:
	return
a:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn25407(m, q)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(s)
		goto b
	}
i:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 142929835592
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(t)
	l = 10
	goto h
d:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(u)
	e = 0 - l1
	goto f
}
func Fn23647(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, q, j, k, l, r, s, t, u, d, e, h, n, f, v int32
	var o, p, g, w, x, y, i int32
	_, _ = r, v
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if j < 0 {
		goto d
	}
	k = j >> 5
e:
	if k == 0 {
		goto f
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c + -51
	r = Fn25403(m, c+-60, l0, c+-4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 0 < t {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = 7
	e = 0
h:
	if d <= e {
		goto i
	}
	h = int32(uint32(d+e) >> 1)
	n = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[158])))
	f = Fn27948(m, u, n)
	a = m.M
	v = base.B2i32(0 < f)
	if 0 < f {
		goto j
	}
	o = h
k:
	if 0 < f {
		goto l
	}
	p = e
m:
	if f != 0 {
		d = o
		e = p
		goto h
	}
	g = n
b:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if w == 0 {
		i = g
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn25407(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = g
c:
	m.G0 = b - -64
	return i
d:
	k = q
	goto e
f:
	i = 9355702
	goto c
a:
	return 0
g:
	g = 9355702
	goto b
i:
	g = 9355702
	goto b
j:
	o = d
	goto k
l:
	p = h + 1
	goto m
}
func Fn23777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, e, o, p, q, f, r, s, g, t, u, v, w, h, c int32
	var x, y, i, z, A, j, k, B, C, d, D, E, l, F, G int32
	_, _ = B, D
	n = m.G0
	b = n - 128
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	m.T0[p].(func(*base.Module, int32, int32, int32, int32))(m, e, l1, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = l2 + 96
	Fn23833(m, f, l1, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+184))
	if s == 0 {
		goto c
	}
d:
	m.G0 = b + 128
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+36))
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, g, -8, b - -64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto e
	}
	l = 8
f:
	F = Fn23561(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = F
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = l0 + 4
	goto d
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	c = Fn23532(m, b, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn23833(m, f, c, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 5
	if h == 0 {
		d = i
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < z {
		d = i
		goto b
	}
	Fn24254(m, b - -64, h, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = Fn24664(m, b - -64)
	a = m.M
	if j < 0 {
		goto g
	}
	k = j
h:
	B = Fn26647(m, b - -64)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = k
b:
	D = Fn23530(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = d
	goto f
g:
	k = 5
	goto h
}
func Fn23975(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cF, a8, cG, cH, d, cI, cJ, cK, K, p, cL, aj, a9, cM, ba, ak int32
	var cN, cO, L, bb, b, cP, bc, cQ, cR, cS, N, cT, O, al, bd, cU int32
	var be, bf, bg, q, r, cV, am, bh, cW, bi, an, cX, P, bj, Q, ao int32
	var bk, cY, bl, cZ, c0, e, c1, ap, aq, bm, c2, bn, bo, bp, s, t int32
	var c3, ar, bq, c4, br, as, c5, R, bs, S, at, bt, c6, bu, c7, c8 int32
	var f, c9, au, av, bv, da, bw, bx, by, u, v, db, aw, bz, dc, bA int32
	var ax, dd, T, bB, U, ay, bC, de, bD, df, dg, g, dh, az, aA, bE int32
	var di, bF, bG, bH, w, x, dj, aB, bI, dk, bJ, aC, dl, V, bK, W int32
	var aD, bL, dm, bM, dn, do, h, dp, aE, aF, bN, dq, bO, bP, bQ, y int32
	var z, dr, aG, bR, ds, bS, aH, dt, X, bT, Y, aI, bU, du, bV, dv int32
	var dw, i, dx, aJ, aK, bW, dy, bX, bY, bZ, A, B, dz, aL, b0, dA int32
	var b1, aM, dB, Z, b2, aa, aN, b3, dC, b4, dD, dE, j, dF, aO, aP int32
	var b5, dG, b6, b7, b8, C, D, dH, aQ, b9, dI, ca, aR, dJ, ab, cb int32
	var ac, aS, cc, dK, cd, dL, dM, k, dN, aT, aU, ce, dO, cf, cg, ch int32
	var E, F, dP, aV, ci, dQ, cj, aW, dR, ad, ck, ae, aX, cl, dS, cm int32
	var dT, dU, l, dV, aY, aZ, cn, dW, co, cp, cq, G, H, dX, a0, cr int32
	var dY, cs, a1, dZ, af, ct, ag, a2, cu, d0, cv, d1, d2, n, d3, a3 int32
	var a4, cw, d4, cx, cy, cz, I, J, d5, a5, cA, d6, cB, a6, d7, ah int32
	var cC, ai, a7, cD, d8, cE, d9, ea, o, c int32
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if cF != 0 {
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if a8 == 0 {
		goto x
	}
	cG = Fn24678(m, l1, a8)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto y
	}
	return cG
x:
	d = 1
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	cJ = Fn24678(m, l1, cI)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto y
	}
	if cJ != 0 {
		c = d
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	cL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(p)+4)))
	if aj < 0 {
		goto z
	}
	a9 = aj >> 5
A:
	if uint32(a9) <= uint32(K) {
		L = 65535
		goto l
	}
	cM = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aj&2 != 0 {
		goto B
	}
	ba = cM
C:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1+ba))))
	if ak&64512 != 55296 {
		L = ak
		goto l
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cN <= K+1 {
		L = ak
		goto l
	}
	cO = Fn26664(m, p, K)
	a = m.M
	b = cO
D:
	if uint32(b) <= 55295 {
		goto E
	}
	if uint32(b) <= 65535 {
		goto F
	}
	if 1114111 < uint32(b) {
		N = 4756
		goto m
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[159]))))
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+cR<<1)+uint32(_consts[160]))))
	N = b&31 + cS<<2
m:
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[160]))))
	if cT&31 == 9 {
		c = d
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if O == 0 {
		goto G
	}
	al = 0
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(O)+4)))
	if bd&1 != 0 {
		e = al
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(O)+8))
	be = base.I32_extend16_s(bd)
	if be < 0 {
		goto H
	}
	bf = be >> 5
I:
	if bf == 0 {
		e = al
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bg == q {
		e = al
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	am = int32(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if am < 0 {
		goto J
	}
	bh = am >> 5
K:
	if uint32(bh) <= uint32(q) {
		P = 65535
		goto n
	}
	cW = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if am&2 != 0 {
		goto L
	}
	bi = cW
M:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1+bi))))
	if an&64512 != 55296 {
		P = an
		goto n
	}
	if bg <= q+1 {
		P = an
		goto n
	}
	cX = Fn26664(m, r, q)
	a = m.M
	Q = cX
N:
	ao = Fn26664(m, O, 0)
	a = m.M
	bk = base.B2i32(Q == ao)
	if Q == ao {
		e = bk
		goto b
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if cY&1 == 0 {
		e = bk
		goto b
	}
	bl = 1
	cZ = Fn26039(m, Q, bl)
	a = m.M
	c0 = Fn26039(m, ao, bl)
	a = m.M
	e = base.B2i32(cZ == c0)
b:
	if e != 0 {
		c = d
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	ap = c1 - -64
	aq = 0
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+4)))
	if bm&1 != 0 {
		f = aq
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	bn = base.I32_extend16_s(bm)
	if bn < 0 {
		goto O
	}
	bo = bn >> 5
P:
	if bo == 0 {
		f = aq
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bp == s {
		f = aq
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ar = int32(*(*int16)(unsafe.Add(a, uint32(t)+4)))
	if ar < 0 {
		goto Q
	}
	bq = ar >> 5
R:
	if uint32(bq) <= uint32(s) {
		R = 65535
		goto o
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if ar&2 != 0 {
		goto S
	}
	br = c4
T:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1+br))))
	if as&64512 != 55296 {
		R = as
		goto o
	}
	if bp <= s+1 {
		R = as
		goto o
	}
	c5 = Fn26664(m, t, s)
	a = m.M
	S = c5
U:
	at = Fn26664(m, ap, 0)
	a = m.M
	bt = base.B2i32(S == at)
	if S == at {
		f = bt
		goto c
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if c6&1 == 0 {
		f = bt
		goto c
	}
	bu = 1
	c7 = Fn26039(m, S, bu)
	a = m.M
	c8 = Fn26039(m, at, bu)
	a = m.M
	f = base.B2i32(c7 == c8)
c:
	if f != 0 {
		c = d
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	au = c9 + 128
	av = 0
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(au)+4)))
	if bv&1 != 0 {
		g = av
		goto d
	}
	da = *(*int32)(unsafe.Add(a, uint32(au)+8))
	bw = base.I32_extend16_s(bv)
	if bw < 0 {
		goto V
	}
	bx = bw >> 5
W:
	if bx == 0 {
		g = av
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if by == u {
		g = av
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	db = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aw = int32(*(*int16)(unsafe.Add(a, uint32(v)+4)))
	if aw < 0 {
		goto X
	}
	bz = aw >> 5
Y:
	if uint32(bz) <= uint32(u) {
		T = 65535
		goto p
	}
	dc = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if aw&2 != 0 {
		goto Z
	}
	bA = dc
aa:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1+bA))))
	if ax&64512 != 55296 {
		T = ax
		goto p
	}
	if by <= u+1 {
		T = ax
		goto p
	}
	dd = Fn26664(m, v, u)
	a = m.M
	U = dd
ab:
	ay = Fn26664(m, au, 0)
	a = m.M
	bC = base.B2i32(U == ay)
	if U == ay {
		g = bC
		goto d
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if de&1 == 0 {
		g = bC
		goto d
	}
	bD = 1
	df = Fn26039(m, U, bD)
	a = m.M
	dg = Fn26039(m, ay, bD)
	a = m.M
	g = base.B2i32(df == dg)
d:
	if g != 0 {
		c = d
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	az = dh + 192
	aA = 0
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(az)+4)))
	if bE&1 != 0 {
		h = aA
		goto e
	}
	di = *(*int32)(unsafe.Add(a, uint32(az)+8))
	bF = base.I32_extend16_s(bE)
	if bF < 0 {
		goto ac
	}
	bG = bF >> 5
ad:
	if bG == 0 {
		h = aA
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bH == w {
		h = aA
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	dj = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aB = int32(*(*int16)(unsafe.Add(a, uint32(x)+4)))
	if aB < 0 {
		goto ae
	}
	bI = aB >> 5
af:
	if uint32(bI) <= uint32(w) {
		V = 65535
		goto q
	}
	dk = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if aB&2 != 0 {
		goto ag
	}
	bJ = dk
ah:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1+bJ))))
	if aC&64512 != 55296 {
		V = aC
		goto q
	}
	if bH <= w+1 {
		V = aC
		goto q
	}
	dl = Fn26664(m, x, w)
	a = m.M
	W = dl
ai:
	aD = Fn26664(m, az, 0)
	a = m.M
	bL = base.B2i32(W == aD)
	if W == aD {
		h = bL
		goto e
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if dm&1 == 0 {
		h = bL
		goto e
	}
	bM = 1
	dn = Fn26039(m, W, bM)
	a = m.M
	do = Fn26039(m, aD, bM)
	a = m.M
	h = base.B2i32(dn == do)
e:
	if h != 0 {
		c = d
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aE = dp + 256
	aF = 0
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(aE)+4)))
	if bN&1 != 0 {
		i = aF
		goto f
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	bO = base.I32_extend16_s(bN)
	if bO < 0 {
		goto aj
	}
	bP = bO >> 5
ak:
	if bP == 0 {
		i = aF
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bQ == y {
		i = aF
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	dr = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aG = int32(*(*int16)(unsafe.Add(a, uint32(z)+4)))
	if aG < 0 {
		goto al
	}
	bR = aG >> 5
am:
	if uint32(bR) <= uint32(y) {
		X = 65535
		goto r
	}
	ds = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if aG&2 != 0 {
		goto an
	}
	bS = ds
ao:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1+bS))))
	if aH&64512 != 55296 {
		X = aH
		goto r
	}
	if bQ <= y+1 {
		X = aH
		goto r
	}
	dt = Fn26664(m, z, y)
	a = m.M
	Y = dt
ap:
	aI = Fn26664(m, aE, 0)
	a = m.M
	bU = base.B2i32(Y == aI)
	if Y == aI {
		i = bU
		goto f
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if du&1 == 0 {
		i = bU
		goto f
	}
	bV = 1
	dv = Fn26039(m, Y, bV)
	a = m.M
	dw = Fn26039(m, aI, bV)
	a = m.M
	i = base.B2i32(dv == dw)
f:
	if i != 0 {
		c = d
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aJ = dx + 320
	aK = 0
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+4)))
	if bW&1 != 0 {
		j = aK
		goto g
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	bX = base.I32_extend16_s(bW)
	if bX < 0 {
		goto aq
	}
	bY = bX >> 5
ar:
	if bY == 0 {
		j = aK
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bZ == A {
		j = aK
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	dz = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aL = int32(*(*int16)(unsafe.Add(a, uint32(B)+4)))
	if aL < 0 {
		goto as
	}
	b0 = aL >> 5
at:
	if uint32(b0) <= uint32(A) {
		Z = 65535
		goto s
	}
	dA = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if aL&2 != 0 {
		goto au
	}
	b1 = dA
av:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1+b1))))
	if aM&64512 != 55296 {
		Z = aM
		goto s
	}
	if bZ <= A+1 {
		Z = aM
		goto s
	}
	dB = Fn26664(m, B, A)
	a = m.M
	aa = dB
aw:
	aN = Fn26664(m, aJ, 0)
	a = m.M
	b3 = base.B2i32(aa == aN)
	if aa == aN {
		j = b3
		goto g
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if dC&1 == 0 {
		j = b3
		goto g
	}
	b4 = 1
	dD = Fn26039(m, aa, b4)
	a = m.M
	dE = Fn26039(m, aN, b4)
	a = m.M
	j = base.B2i32(dD == dE)
g:
	if j != 0 {
		c = d
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aO = dF + 384
	aP = 0
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+4)))
	if b5&1 != 0 {
		k = aP
		goto h
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	b6 = base.I32_extend16_s(b5)
	if b6 < 0 {
		goto ax
	}
	b7 = b6 >> 5
ay:
	if b7 == 0 {
		k = aP
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b8 == C {
		k = aP
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	dH = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aQ = int32(*(*int16)(unsafe.Add(a, uint32(D)+4)))
	if aQ < 0 {
		goto az
	}
	b9 = aQ >> 5
aA:
	if uint32(b9) <= uint32(C) {
		ab = 65535
		goto t
	}
	dI = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if aQ&2 != 0 {
		goto aB
	}
	ca = dI
aC:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1+ca))))
	if aR&64512 != 55296 {
		ab = aR
		goto t
	}
	if b8 <= C+1 {
		ab = aR
		goto t
	}
	dJ = Fn26664(m, D, C)
	a = m.M
	ac = dJ
aD:
	aS = Fn26664(m, aO, 0)
	a = m.M
	cc = base.B2i32(ac == aS)
	if ac == aS {
		k = cc
		goto h
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if dK&1 == 0 {
		k = cc
		goto h
	}
	cd = 1
	dL = Fn26039(m, ac, cd)
	a = m.M
	dM = Fn26039(m, aS, cd)
	a = m.M
	k = base.B2i32(dL == dM)
h:
	if k != 0 {
		c = d
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aT = dN + 448
	aU = 0
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(aT)+4)))
	if ce&1 != 0 {
		l = aU
		goto i
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	cf = base.I32_extend16_s(ce)
	if cf < 0 {
		goto aE
	}
	cg = cf >> 5
aF:
	if cg == 0 {
		l = aU
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ch == E {
		l = aU
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	dP = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aV = int32(*(*int16)(unsafe.Add(a, uint32(F)+4)))
	if aV < 0 {
		goto aG
	}
	ci = aV >> 5
aH:
	if uint32(ci) <= uint32(E) {
		ad = 65535
		goto u
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if aV&2 != 0 {
		goto aI
	}
	cj = dQ
aJ:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1+cj))))
	if aW&64512 != 55296 {
		ad = aW
		goto u
	}
	if ch <= E+1 {
		ad = aW
		goto u
	}
	dR = Fn26664(m, F, E)
	a = m.M
	ae = dR
aK:
	aX = Fn26664(m, aT, 0)
	a = m.M
	cl = base.B2i32(ae == aX)
	if ae == aX {
		l = cl
		goto i
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if dS&1 == 0 {
		l = cl
		goto i
	}
	cm = 1
	dT = Fn26039(m, ae, cm)
	a = m.M
	dU = Fn26039(m, aX, cm)
	a = m.M
	l = base.B2i32(dT == dU)
i:
	if l != 0 {
		c = d
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aY = dV + 512
	aZ = 0
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(aY)+4)))
	if cn&1 != 0 {
		n = aZ
		goto j
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	co = base.I32_extend16_s(cn)
	if co < 0 {
		goto aL
	}
	cp = co >> 5
aM:
	if cp == 0 {
		n = aZ
		goto j
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cq == G {
		n = aZ
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	dX = *(*int32)(unsafe.Add(a, uint32(H)+8))
	a0 = int32(*(*int16)(unsafe.Add(a, uint32(H)+4)))
	if a0 < 0 {
		goto aN
	}
	cr = a0 >> 5
aO:
	if uint32(cr) <= uint32(G) {
		af = 65535
		goto v
	}
	dY = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if a0&2 != 0 {
		goto aP
	}
	cs = dY
aQ:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1+cs))))
	if a1&64512 != 55296 {
		af = a1
		goto v
	}
	if cq <= G+1 {
		af = a1
		goto v
	}
	dZ = Fn26664(m, H, G)
	a = m.M
	ag = dZ
aR:
	a2 = Fn26664(m, aY, 0)
	a = m.M
	cu = base.B2i32(ag == a2)
	if ag == a2 {
		n = cu
		goto j
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if d0&1 == 0 {
		n = cu
		goto j
	}
	cv = 1
	d1 = Fn26039(m, ag, cv)
	a = m.M
	d2 = Fn26039(m, a2, cv)
	a = m.M
	n = base.B2i32(d1 == d2)
j:
	if n != 0 {
		c = d
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	a3 = d3 + 576
	a4 = 0
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(a3)+4)))
	if cw&1 != 0 {
		o = a4
		goto k
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	cx = base.I32_extend16_s(cw)
	if cx < 0 {
		goto aS
	}
	cy = cx >> 5
aT:
	if cy == 0 {
		o = a4
		goto k
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cz == I {
		o = a4
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	d5 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	a5 = int32(*(*int16)(unsafe.Add(a, uint32(J)+4)))
	if a5 < 0 {
		goto aU
	}
	cA = a5 >> 5
aV:
	if uint32(cA) <= uint32(I) {
		ah = 65535
		goto w
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if a5&2 != 0 {
		goto aW
	}
	cB = d6
aX:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1+cB))))
	if a6&64512 != 55296 {
		ah = a6
		goto w
	}
	if cz <= I+1 {
		ah = a6
		goto w
	}
	d7 = Fn26664(m, J, I)
	a = m.M
	ai = d7
aY:
	a7 = Fn26664(m, a3, 0)
	a = m.M
	cD = base.B2i32(ai == a7)
	if ai == a7 {
		o = cD
		goto k
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if d8&1 == 0 {
		o = cD
		goto k
	}
	cE = 1
	d9 = Fn26039(m, ai, cE)
	a = m.M
	ea = Fn26039(m, a7, cE)
	a = m.M
	o = base.B2i32(d9 == ea)
k:
	c = o
a:
	return c
y:
	return 0
l:
	if L&63488 == 55296 {
		goto aZ
	}
	bb = L
a0:
	b = bb
	goto D
z:
	a9 = cL
	goto A
B:
	ba = p + 6
	goto C
aZ:
	bb = -1
	goto a0
E:
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[160]))))
	N = b&31 + cP<<2
	goto m
F:
	if uint32(b) < 56320 {
		goto a1
	}
	bc = 0
a2:
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+bc)+uint32(_consts[160]))))
	N = b&31 + cQ<<2
	goto m
a1:
	bc = 640
	goto a2
G:
	return 0
H:
	bf = cU
	goto I
n:
	if P&63488 == 55296 {
		goto a3
	}
	bj = P
a4:
	Q = bj
	goto N
J:
	bh = cV
	goto K
L:
	bi = r + 6
	goto M
a3:
	bj = -1
	goto a4
O:
	bo = c2
	goto P
o:
	if R&63488 == 55296 {
		goto a5
	}
	bs = R
a6:
	S = bs
	goto U
Q:
	bq = c3
	goto R
S:
	br = t + 6
	goto T
a5:
	bs = -1
	goto a6
V:
	bx = da
	goto W
p:
	if T&63488 == 55296 {
		goto a7
	}
	bB = T
a8:
	U = bB
	goto ab
X:
	bz = db
	goto Y
Z:
	bA = v + 6
	goto aa
a7:
	bB = -1
	goto a8
ac:
	bG = di
	goto ad
q:
	if V&63488 == 55296 {
		goto a9
	}
	bK = V
ba:
	W = bK
	goto ai
ae:
	bI = dj
	goto af
ag:
	bJ = x + 6
	goto ah
a9:
	bK = -1
	goto ba
aj:
	bP = dq
	goto ak
r:
	if X&63488 == 55296 {
		goto bb
	}
	bT = X
bc:
	Y = bT
	goto ap
al:
	bR = dr
	goto am
an:
	bS = z + 6
	goto ao
bb:
	bT = -1
	goto bc
aq:
	bY = dy
	goto ar
s:
	if Z&63488 == 55296 {
		goto bd
	}
	b2 = Z
be:
	aa = b2
	goto aw
as:
	b0 = dz
	goto at
au:
	b1 = B + 6
	goto av
bd:
	b2 = -1
	goto be
ax:
	b7 = dG
	goto ay
t:
	if ab&63488 == 55296 {
		goto bf
	}
	cb = ab
bg:
	ac = cb
	goto aD
az:
	b9 = dH
	goto aA
aB:
	ca = D + 6
	goto aC
bf:
	cb = -1
	goto bg
aE:
	cg = dO
	goto aF
u:
	if ad&63488 == 55296 {
		goto bh
	}
	ck = ad
bi:
	ae = ck
	goto aK
aG:
	ci = dP
	goto aH
aI:
	cj = F + 6
	goto aJ
bh:
	ck = -1
	goto bi
aL:
	cp = dW
	goto aM
v:
	if af&63488 == 55296 {
		goto bj
	}
	ct = af
bk:
	ag = ct
	goto aR
aN:
	cr = dX
	goto aO
aP:
	cs = H + 6
	goto aQ
bj:
	ct = -1
	goto bk
aS:
	cy = d4
	goto aT
w:
	if ah&63488 == 55296 {
		goto bl
	}
	cC = ah
bm:
	ai = cC
	goto aY
aU:
	cA = d5
	goto aV
aW:
	cB = J + 6
	goto aX
bl:
	cC = -1
	goto bm
}
func Fn24102(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, c, f, r, g, s, h, t, u, d, i, j, k, l, v, w int32
	var x, b, y, z, e, n, A, o, B, p, C, D, E int32
	_ = D
	q = m.G0
	c = q + -64
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if f == r {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	d = u
c:
	if d != 0 {
		goto d
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = j
	k = j
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = k
	l = l0 + l1<<2 + 80
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l))) = l2
h:
	m.G0 = c - -64
	return
b:
	g = f + 10
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = g
	s = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	h = Fn25406(m, s, g<<2)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+108)) = h
		d = h
		goto c
	}
a:
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(d+i<<2))) = l2
	k = i + 1
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	x = *(*int32)(unsafe.Add(a, uint32(w)+168))
	b = Fn26640(m, c, x+4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if e < 0 {
		goto i
	}
	n = e >> 5
j:
	if n != 0 {
		goto k
	}
	p = 65535
l:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+14)))
	D = Fn26647(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if C != p&65535 {
		goto h
	}
	goto g
i:
	n = z
	goto j
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e&2 != 0 {
		goto m
	}
	o = A
n:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	p = B
	goto l
m:
	o = b + 6
	goto n
}
func Fn24231(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, e, p, q, c, b, r, g, h, s, i, t, u, d, f int32
	var v, w, x, y, z, A, j, k, B, C, D, E, l, F int32
	var G float64
	_ = t
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto b
	}
	e = Fn25405(m, 232)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
d:
	F = m.G0
	m.G0 = F + 32
	return e
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	q = m.G0
	c = q - 16
	m.G0 = c
	b = Fn23199(m, e, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23927372
	g = 76
	h = Fn25528(m, b+g, l0+g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 112
	t = Fn25600(m, b+i, l0+i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 23927428
	G = *(*float64)(unsafe.Add(a, uint32(l0)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+216)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if f == d {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = z
f:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if k == 0 {
		goto g
	}
	D = Fn24246(m, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = D
h:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = l
	m.G0 = c + 16
	goto d
e:
	v = Fn23918(m, h, c+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = v
	goto f
g:
	B = Fn24251(m, h, c+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = B
	goto h
}
func Fn24292(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, c int64
	var j, f, k, l, h, b, n, o, e, p, q, r, i int32
	_, _ = k, q
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = g
	j = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23928524
	f = 0
	k = Fn25527(m, l0+88, 9355702, f, f, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = d
	if l1 == h {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = o
d:
	if e != 0 {
		goto e
	}
b:
	q = Fn26680(m, l0+24)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		i = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+156)) = i
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = i
		return l0
	}
a:
	return 0
c:
	b = Fn25405(m, 824)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	e = b
	goto d
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 35253091565568
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 23928460
	goto g
e:
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p + 1
	goto b
	goto b
}
func Fn24617(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, g, n, o, p, b, c, h, i, q, j, r, d, s, t int32
	var u, e, v, w, f, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K int32
	_, _, _, _ = A, C, E, G
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23937040
	g = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if g != 0 {
		goto d
	}
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if b != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if d != 0 {
		goto h
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if e != 0 {
		goto j
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if f != 0 {
		goto l
	}
b:
	A = Fn25523(m, l0+284)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn26647(m, l0+220)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn26647(m, l0+156)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn26647(m, l0+92)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn22986(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = m.G0
	m.G0 = K + 32
	return I
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = Fn24590(m, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn24872(m, n)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto e
	}
a:
	return 0
f:
	c = 0
m:
	h = c + b
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i != 0 {
		goto n
	}
o:
	j = c + 4
	if j != 152 {
		c = j
		goto m
	}
	Fn25407(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto g
n:
	Fn25951(m, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto o
h:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.T0[t].(func(*base.Module, int32))(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto i
j:
	Fn24607(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn24872(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto k
l:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.T0[y].(func(*base.Module, int32))(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24685(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, p, b, q, g, r, s, h, t, u, i, v, w, x, y, j int32
	var z, A, d, k, B, e, l, n, o, C, c int32
	f = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f < q {
		c = f
		goto a
	}
	g = 1
	r = int32(*(*int8)(unsafe.Add(a, uint32(l0+101))))
	s = int32(*(*int8)(unsafe.Add(a, uint32(l0+119))))
	if s < r {
		goto c
	}
	h = 19
d:
	if h != 19 {
		goto b
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(l0+100))))
	u = int32(*(*int8)(unsafe.Add(a, uint32(l0+119))))
	if u < t {
		goto e
	}
	i = 19
f:
	if i != 19 {
		goto b
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(l0)+119)))
	if v <= 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	c = w
a:
	m.G0 = b + 16
	return c
b:
	x = int32(*(*int8)(unsafe.Add(a, uint32(l0)+100)))
	if 0 < x {
		goto h
	}
	j = g
i:
	z = int32(*(*int8)(unsafe.Add(a, uint32(l0)+101)))
	if 0 < z {
		goto j
	}
	d = 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	switch j {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
n:
	c = 0
	goto a
c:
	h = g
	goto d
e:
	i = 0
	goto f
g:
	c = 1970
	goto a
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = y
	goto i
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = A
	goto k
l:
	e = 0
	l = 1912
	n = e - d
	o = l + n
	*(*int32)(unsafe.Add(a, uint32(b+12))) = o
	if base.B2i32(n < e)^base.B2i32(o < l) != 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = C
	goto a
m:
	k = d + 1911
	*(*int32)(unsafe.Add(a, uint32(b+12))) = k
	if 0^base.B2i32(k < d) == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(b)+12))
		c = B
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	c = e
	goto a
}
func Fn24815(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, x, y, p, q, f, g, z, r, h, A, s, B, C, t, D int32
	var E, b, u, F, G, c, H, d, i, v, j, k, I, J, K, l int32
	var L, N, e, w, O, n, P, Q, R, S int32
	o = 0
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < o {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23939836
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 0 < p {
		goto e
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn25407(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != 0 {
		goto g
	}
h:
	S = m.G0
	m.G0 = S + 32
	return l0
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	q = o
	f = 10
	g = p
i:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = z + f
	h = *(*int32)(unsafe.Add(a, uint32(r-10)))
	if h == 0 {
		b = g
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if A == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	t = C
k:
	m.T0[t].(func(*base.Module, int32))(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = E
b:
	u = q + 1
	if u < b {
		q = u
		f = f + 12
		g = b
		goto i
	}
	goto f
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		t = s
		goto k
	}
	b = g
	goto b
a:
	return 0
g:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < H {
		goto l
	}
	n = c
m:
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	m.T0[Q].(func(*base.Module, int32))(m, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto h
l:
	d = c
	i = 0
n:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto o
	}
	e = d
p:
	w = i + 2
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if w < O {
		d = e
		i = w
		goto n
	}
	n = e
	goto m
o:
	j = i + 1
	k = 0
	if j < k {
		l = k
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if I <= j {
		l = k
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J+j<<2)))
	l = K
c:
	m.T0[v].(func(*base.Module, int32))(m, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = N
	goto p
}
func Fn24995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, b, q, r, s, g, t, u, v, w, x, h, y, z, A, B int32
	var C, D, E, F, i, k, G, e, c, H, d, I, j, J, f, K int32
	var l, n, L, N, O, o int32
	_, _, _, _ = w, C, E, N
	p = m.G0
	b = p - 144
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if q <= 0 {
		goto f
	}
	o = -1
g:
	m.G0 = b + 144
	return o
f:
	r = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 24307284
	if l1|l2 != 0 {
		goto h
	}
i:
	if l0 == 0 {
		goto b
	}
	g = Fn12103(m, l0, 23915624, 23892336, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if g != 0 {
		goto j
	}
	h = Fn12103(m, l0, 23915624, 23933360, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+148))
	m.T0[A].(func(*base.Module, int32, int32))(m, b+16, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn26655(m, b+80, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn26647(m, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	i = b + 80
	k = b + 12
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	e = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if e < 0 {
		goto k
	}
	c = e >> 5
l:
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	if H <= 0 {
		goto m
	}
	l = c
n:
	n = l
o:
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	N = Fn26647(m, b+80)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = n
	goto g
h:
	Fn26681(m, b+80, l1, l2)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto i
	}
a:
	return 0
j:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+272))
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, g, b+80)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
k:
	c = G
	goto l
m:
	if l2 < 0 {
		goto d
	}
	if e&1 != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if l2 == 0 {
		goto e
	}
	if d != 0 {
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	n = c
	goto o
e:
	if c <= 0 {
		f = d
		goto c
	}
	if l2 < c {
		f = d
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if e&2 != 0 {
		goto p
	}
	j = I
q:
	if j == d {
		f = d
		goto c
	}
	Fn26902(m, d, j, c)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	f = J
c:
	K = Fn26906(m, f, l2, c, l3)
	a = m.M
	l = K
	goto n
p:
	j = b + 86
	goto q
}
func Fn25029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, b, B, e, C, q, g, D, E, F, G, H, d, k, I, J int32
	var r, K, L, N, O, P, Q, s, l, h, i, R, n, o, S, p int32
	var t, c, u, v, w, f, j, x, y, T, U, V, W, z, X, Y int32
	var Z, aa, ab, ac, ad, ae int32
	_, _, _, _ = N, Z, ab, ad
	A = m.G0
	b = A - 128
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	if B <= 0 {
		goto f
	}
g:
	k = 0
d:
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	if I <= 0 {
		goto h
	}
i:
	m.G0 = b + 128
	return l2
f:
	if l0 == 0 {
		goto j
	}
	e = 3
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if C != 944111087 {
		d = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q == 0 {
		k = l0
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	if g == 0 {
		d = e
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if D != 944111087 {
		d = e
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if E != 2 {
		d = e
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if F != 0 {
		d = e
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if G != 0 {
		d = e
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	if H == 0 {
		k = l0
		goto d
	}
	d = e
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	goto g
j:
	d = 1
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 24307284
	J = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+68)) = uint16(J)
	r = *(*int32)(unsafe.Add(a, _consts[161]))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, l1, b - -64, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	P = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+68)))
	if s < 0 {
		goto k
	}
	l = s >> 5
l:
	if 0 < l {
		goto m
	}
n:
	z = *(*int32)(unsafe.Add(a, _consts[161]))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, b, l2, l3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	ab = Fn26647(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	ad = Fn26647(m, b - -64)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		goto i
	}
c:
	return 0
k:
	l = Q
	goto l
m:
	h = 0
o:
	i = b - -64
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if n < 0 {
		goto p
	}
	o = n >> 5
q:
	if uint32(o) <= uint32(h) {
		f = 65535
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if n&2 != 0 {
		goto r
	}
	p = S
s:
	t = p + h<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if c&63488 != 55296 {
		f = c
		goto b
	}
	if c&1024 == 0 {
		goto t
	}
	if h <= 0 {
		f = c
		goto b
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(t-2))))
	if w&64512 != 55296 {
		f = c
		goto b
	}
	f = c + w<<10 - 56613888
b:
	j = f
u:
	if uint32(j) < 65536 {
		goto v
	}
	x = 2
w:
	y = x + h
	T = Fn26709(m, j, 5)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	if T == 0 {
		goto x
	}
e:
	if y < l {
		h = y
		goto o
	}
	goto n
p:
	o = R
	goto q
r:
	p = i + 6
	goto s
t:
	u = h + 1
	if u == o {
		f = c
		goto b
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(p+u<<1))))
	if v&64512 != 56320 {
		f = c
		goto b
	}
	j = c<<10 + v - 56613888
	goto u
v:
	x = 1
	goto w
x:
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn25041(m, V, j, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	goto e
	goto e
}
func Fn25032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, b, n, f, o, p, c, q, g, r, h, d, s, e, t, i int32
	var u, j, v, w, x, y, k int32
	var z int64
	_, _ = v, x
	l = m.G0
	b = l - 160
	m.G0 = b
	if l3 <= -2 {
		goto c
	}
	if l3 < 0 {
		goto d
	}
	f = l3
e:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l2
	z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn26649(m, b+96, b+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24307284
	c = Fn25030(m, l0, l1, b+96, b+24, l6)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	r = *(*int32)(unsafe.Add(a, uint32(l6)))
	if r <= g {
		goto f
	}
	j = g
g:
	v = Fn26647(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn26647(m, b+96)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = j
h:
	m.G0 = b + 160
	return k
c:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	k = 0
	goto h
d:
	n = Fn27955(m, l2)
	a = m.M
	f = n
	goto e
a:
	return 0
f:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	d = int32(*(*int16)(unsafe.Add(a, uint32(b)+28)))
	if d&17 != 0 {
		e = h
		goto b
	}
	if d&2 != 0 {
		e = c + 6
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = s
b:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 0 {
		goto i
	}
	i = d >> 5
j:
	Fn26912(m, l4, l5, b+20, e, i, -1, l6)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = u
	goto g
i:
	i = t
	goto j
}
func Fn25120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, C, D, E, F, G, p, f, q, h, H, I, J, c, r, K int32
	var L, s, N, O, P, Q, t, u, i, e, R, j, k, S, l, v int32
	var b, w, x, y, d, g, z, A, T, n, U, V, W, X, Y, Z int32
	var B, aa int32
	_, _ = E, V
	o = 0
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < o {
		goto f
	}
	E = Fn26564(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if 0 < p {
		goto g
	}
h:
	aa = m.G0
	m.G0 = aa + 32
	return l1
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	f = o
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = 0
	if f < h {
		c = h
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if H <= f {
		c = h
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+12))
	J = *(*int32)(unsafe.Add(a, uint32(I+f<<2)))
	c = J
c:
	if l2 != 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if 0 < t {
		goto k
	}
d:
	B = f + 1
	if p != B {
		f = B
		goto i
	}
	goto h
j:
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	s = m.T0[L].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	m.T0[P].(func(*base.Module, int32, int32))(m, s, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
k:
	u = *(*int32)(unsafe.Add(a, uint32(c)+92))
	i = c + 20
	e = u
l:
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if j < 0 {
		goto m
	}
	k = j >> 5
n:
	if uint32(k) <= uint32(e) {
		d = 65535
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if j&2 != 0 {
		goto o
	}
	l = S
p:
	v = l + e<<1
	b = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if b&63488 != 55296 {
		d = b
		goto b
	}
	if b&1024 == 0 {
		goto q
	}
	if e <= 0 {
		d = b
		goto b
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(v-2))))
	if y&64512 != 55296 {
		d = b
		goto b
	}
	d = b + y<<10 - 56613888
b:
	g = d
r:
	if uint32(g) < 65536 {
		goto s
	}
	z = 2
t:
	A = z + e
	T = *(*int32)(unsafe.Add(a, uint32(c)+104))
	n = Fn25123(m, T, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if n == 0 {
		goto u
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+20))
	m.T0[Y].(func(*base.Module, int32, int32))(m, n, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	if A < t+u {
		e = A
		goto l
	}
	goto d
m:
	k = R
	goto n
o:
	l = c + 26
	goto p
q:
	w = e + 1
	if w == k {
		d = b
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l+w<<1))))
	if x&64512 != 56320 {
		d = b
		goto b
	}
	g = b<<10 + x - 56613888
	goto r
s:
	z = 1
	goto t
u:
	V = Fn26533(m, l1, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn25486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, j, b, k, l, n, f, o, p, q, r, d, h, s, t, u int32
	var v, w, i, x, y, g, z, A, B, e int32
	var C int64
	_ = v
	c = 0
	j = m.G0
	b = j - 96
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c < k {
		e = c
		goto b
	}
	if 0 <= l3 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	e = c
b:
	m.G0 = b + 96
	return e
c:
	if l0 == 0 {
		goto g
	}
	f = l0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	o = Fn27955(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	C = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn26429(m, b+36, b+8, b+92)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if 0 < q {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto j
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+36))
	x = Fn25487(m, 8764595, l1, 23949811, 0, i, i, l2, l3, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = x
k:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if z == 0 {
		e = g
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn25407(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = g
	goto b
e:
	if l2 != 0 {
		goto c
	}
	if l3 == 0 {
		goto c
	}
	goto f
g:
	l = Fn25518(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		f = l
		goto h
	}
a:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	g = c
	goto k
j:
	d = b + 20
	h = 8882867
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	s = Fn27955(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = Fn25397(m, b+36, t, u, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn25613(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, l, f, d, n, e, o, g, p, h, q, i, r, j, s, k int32
	var t, b int32
	a = 0
	l = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	f = int32(*(*int16)(unsafe.Add(c, uint32(l0)+12)))
	if f < a {
		d = l
	} else {
		d = f >> 5
	}
	if uint32(d) <= uint32(l1) {
		b = a
	} else {
		n = *(*int32)(unsafe.Add(c, uint32(l0)+24))
		if f&2 != 0 {
			e = l0 + 14
		} else {
			e = n
		}
		o = int32(*(*uint16)(unsafe.Add(c, uint32(e+l1<<1))))
		if o&65503 != 83 {
			b = a
		} else {
			g = l1 + 1
			if uint32(d) <= uint32(g) {
				b = a
			} else {
				p = int32(*(*uint16)(unsafe.Add(c, uint32(e+g<<1))))
				if p&65503 != 69 {
					b = a
				} else {
					h = l1 + 2
					if uint32(d) <= uint32(h) {
						b = a
					} else {
						q = int32(*(*uint16)(unsafe.Add(c, uint32(e+h<<1))))
						if q&65503 != 76 {
							b = a
						} else {
							i = l1 + 3
							if uint32(d) <= uint32(i) {
								b = a
							} else {
								r = int32(*(*uint16)(unsafe.Add(c, uint32(e+i<<1))))
								if r&65503 != 69 {
									b = a
								} else {
									j = l1 + 4
									if uint32(d) <= uint32(j) {
										b = a
									} else {
										s = int32(*(*uint16)(unsafe.Add(c, uint32(e+j<<1))))
										if s&65503 != 67 {
											b = a
										} else {
											k = l1 + 5
											if uint32(d) <= uint32(k) {
												b = a
											} else {
												t = int32(*(*uint16)(unsafe.Add(c, uint32(e+k<<1))))
												b = base.B2i32(t&65503 == 84)
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	return b
}
func Fn25702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, o, p, q, e, r, s, t, u, v, f, w, x, c, y, z int32
	var b, A, B, C, D, E, F, G, H, I, k, J, K, L, N, l int32
	var g, h, O, P, Q, i, n, R, S, T, U, V int32
	var j int64
	_, _, _ = J, L, R
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1114112 <= uint32(l2) {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if p <= l2 {
		goto g
	}
	e = int32(uint32(l2) >> 4)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d+e)+52)))
	if r == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	f = 2
	w = *(*int32)(unsafe.Add(a, uint32(v+e<<(uint(f)%32))))
	x = *(*int32)(unsafe.Add(a, uint32(u+w<<(uint(f)%32)+l2&15<<(uint(f)%32))))
	c = x
b:
	if l1 == 0 {
		goto d
	}
	if c&4194303 != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn26481(m, y, l2, l1|c, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
f:
	o = *(*int32)(unsafe.Add(a, uint32(d+36)))
	c = o
	goto b
g:
	q = *(*int32)(unsafe.Add(a, uint32(d+44)))
	c = q
	goto b
h:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(s+e<<2)))
	c = t
	goto b
d:
	if c&2097152 == 0 {
		goto i
	}
	l = l0 + 8
	g = c & 2097151
	h = 0
	if g < h {
		i = h
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if O <= g {
		i = h
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(P+g<<2)))
	i = Q
e:
	n = i
j:
	R = Fn26533(m, n, l1)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		return
	}
a:
	return
c:
	return
k:
	T = Fn26540(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn24872(m, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
i:
	b = Fn25405(m, 152)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if b == 0 {
		goto l
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24307056
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307000
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < D {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn26481(m, E, l2, F|c&-4194304|2097152, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn27005(m, l0+8, b, l3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < I {
		goto c
	}
	k = c & 2097151
	if k == 0 {
		n = b
		goto j
	}
	J = Fn26533(m, b, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn26533(m, b, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return
l:
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < B {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	return
}
func Fn25825(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, d, j, k, l, e, n, o, p, c, q, r, s, t int32
	var u, v, f, w int32
	var g int64
	_, _, _ = k, o, r
	h = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 24307284
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < i {
		goto b
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = g
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = g
	*(*uint8)(unsafe.Add(a, uint32(l0)+96)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+103)) = b
	d = Fn25405(m, 24)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d
	e = Fn25405(m, 24)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = e
	c = Fn25405(m, 24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c != 0 {
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = c
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < t {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if u == 0 {
		goto e
	}
	if c == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if v != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
d:
	f = l1 - 7
	if 8 < uint32(f) {
		goto b
	}
	if int32(base.Ui32(int32(263))>>(uint(f)%32))&1 == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[162]))))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
b:
	return l0
a:
	return 0
f:
	k = Fn26996(m, d, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto g
h:
	o = Fn26996(m, e, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto i
j:
	r = Fn26996(m, c, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn25829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, j, c, k, f, l, n, o, p, q, r, d, s, t, g int32
	var e, u, v, b, w int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < j {
		goto a
	}
	if 3501 <= l2 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 2 {
		goto f
	}
	if c != 0 {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto a
	}
	e = Fn25829(m, g, l1, l2+1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	if e == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0
a:
	b = l0
c:
	w = m.G0
	m.G0 = w + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 31
	b = l0
	goto c
f:
	f = Fn25828(m, c, l1, l2+1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < n {
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+105)))
	*(*uint16)(unsafe.Add(a, uint32(f)+105)) = uint16(o)
	p = Fn25826(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	Fn24872(m, p)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = f
		goto c
	}
b:
	return 0
g:
	d = Fn25829(m, c, l1, l2+1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	if d == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < t {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	b = l0
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	b = l0
	goto c
}
func Fn25842(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, i, d, b, j, k, l, n, o, p, q, r, f, s, g, c int32
	var t, u, v, w, x, y, z, A, B, h int32
	e = Fn25405(m, 120)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	return
a:
	return
b:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l2 & 65535
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 0 {
		goto e
	}
	f = Fn25405(m, 120)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto f
	}
	c = Fn25825(m, f, 9, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v <= 0 {
		goto g
	}
	w = Fn25826(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn24872(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
h:
	z = Fn25826(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn24872(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return
c:
	b = Fn25825(m, e, 3, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l <= 0 {
		goto d
	}
	n = Fn25826(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn24872(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b
	return
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	goto h
}
func Fn26005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, T, U, n, V, y, z, W, A, X, c, f, o, p, Y, Z int32
	var g, aa, B, C, ab, ac, q, ad, D, E, ae, F, af, d, h, r int32
	var s, ag, ah, t, ai, G, H, aj, i, I, ak, J, K, al, am, u int32
	var an, L, N, ao, O, ap, e, j, v, w, aq, ar, x, as, P, Q int32
	var at, k, R, au, av, l, S, aw int32
	b = l3
	T = m.G0
	m.G0 = T - 32
	U = m.G0
	if U < 0 {
		goto g
	}
	n = l1 + 1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	y = l0 + V<<4 + 502
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if uint32(z) <= uint32(n) {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(W)+72))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	c = X + n*24
	f = n
	o = z
h:
	p = c + 4
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 <= Y {
		l = o
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if l2 < Z {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g <= l2 {
		l = o
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aa == b {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(A+g))) = uint8(b)
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*uint8)(unsafe.Add(a, uint32(A-B))) = uint8(b)
	C = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	ab = m.G0
	m.G0 = ab - 32
	ac = m.G0
	if ac < C {
		goto i
	}
	q = f + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	D = l0 + ad<<4 + 502
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if uint32(E) <= uint32(q) {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	d = af + q*24
	h = q
	r = E
j:
	s = d + 4
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 0 <= ag {
		i = r
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if g < ah {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if t <= g {
		i = r
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if ai == b {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(F+t))) = uint8(b)
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*uint8)(unsafe.Add(a, uint32(F-G))) = uint8(b)
	H = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = H
	Fn26005(m, l0, h, t, b)
	a = m.M
	Fn26005(m, l0, h, H-G, b)
	a = m.M
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	i = aj
e:
	I = h + 1
	if uint32(I) < uint32(i&65535) {
		d = d + 24
		h = I
		r = i
		goto j
	}
b:
	ak = m.G0
	m.G0 = ak + 32
	J = 0
	K = J - B
	al = m.G0
	m.G0 = al - 32
	am = m.G0
	if am < J {
		goto k
	}
	u = f + 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	L = l0 + an<<4 + 502
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if uint32(N) <= uint32(u) {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	e = ap + u*24
	j = u
	v = N
l:
	w = e + 4
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 0 <= aq {
		k = v
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if K < ar {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if x <= K {
		k = v
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if as == b {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(O+x))) = uint8(b)
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*uint8)(unsafe.Add(a, uint32(O-P))) = uint8(b)
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = Q
	Fn26005(m, l0, j, x, b)
	a = m.M
	Fn26005(m, l0, j, Q-P, b)
	a = m.M
	at = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	k = at
f:
	R = j + 1
	if uint32(R) < uint32(k&65535) {
		e = e + 24
		j = R
		v = k
		goto l
	}
c:
	au = m.G0
	m.G0 = au + 32
	av = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	l = av
d:
	S = f + 1
	if uint32(S) < uint32(l&65535) {
		c = c + 24
		f = S
		o = l
		goto h
	}
a:
	aw = m.G0
	m.G0 = aw + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn26058(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, i, f, j, c, k, l, g, h, d, n, b int32
	e = -1
	if l1 == 0 {
		b = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < i {
		b = e
		goto a
	}
	if 1114112 <= uint32(l0) {
		goto c
	}
	if uint32(l0) <= 55295 {
		c = int32(uint32(l0)>>4)&268435454 + 24183168
		goto b
	}
	if uint32(l0) < 56320 {
		goto d
	}
	f = 0
e:
	if uint32(l0) <= 65535 {
		c = int32(uint32(l0)>>4)&268435454 + f + 24183168
		goto b
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[163]))))
	c = int32(uint32(l0)>>4)&126 + j<<1 + 24183168
b:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<3+l0&31<<1)+uint32(_consts[164]))))
	g = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[165])))
	h = g & 1023
	d = g & 4095
	if uint32(d) < 1024 {
		b = h
		goto a
	}
	if uint32(d) < 2048 {
		goto f
	}
	if uint32(d) < 3072 {
		goto g
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[166]))))
	b = n
a:
	return b
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	return -1
d:
	f = 640
	goto e
f:
	return 0
g:
	return 1
}
func Fn26079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, h, b, v, i, c, j, k, w, d, e, l, n, x, o, p int32
	var f, g, q, r, y, s, t int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if h&2 != 0 {
		goto b
	}
	b = u
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = base.I32_extend16_s(h)
	if i < 0 {
		goto d
	}
	c = i >> 5
e:
	j = l3 + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	w = *(*int32)(unsafe.Add(a, uint32(k+l1<<3)))
	d = l1
	e = 0
	l = w
f:
	n = j + l
	if uint32(n) < uint32(c) {
		goto g
	}
	o = 65535
h:
	p = d + 1
	if l2 <= p {
		goto a
	}
	f = k + 8 + d<<3
	g = p
i:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = q + j
	if uint32(r) < uint32(c) {
		goto j
	}
	s = 65535
k:
	if s&65535 == o&65535 {
		goto l
	}
	d = g
	e = e + 1
	l = q
	goto f
b:
	b = l0 + 14
	goto c
d:
	c = v
	goto e
m:
	return e + 1
g:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(b+n<<1))))
	o = x
	goto h
a:
	goto m
j:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(b+r<<1))))
	s = y
	goto k
l:
	t = g + 1
	if l2 <= t {
		goto a
	}
	f = f + 8
	g = t
	goto i
}
func Fn26337(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c <= 0 {
		goto b
	}
c:
	return
b:
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if d != 218 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if e != 39 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if f != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if g != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	switch h - 67 {
	case 0:
		goto d
	default:
	case 17:
		goto e
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	Fn26356(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	goto c
e:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if o != 111 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	if p != 67 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if q != 80 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if r != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24297680
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + s
	return
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if i != 109 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	if j != 110 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if k != 68 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if l != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24297672
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + n
	return
f:
	return
}
func Fn26412(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, F, p, q, c, r, g, s, e, h, i, b, t, u, v int32
	var G, w, j, d, x, H, I, y, z, J, A, l, k, f, B, C int32
	var D, K, E int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q <= 0 {
		goto e
	}
	c = l0 + 8
	r = q - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = int32(*(*int8)(unsafe.Add(a, uint32(g+r))))
	e = s & 255
	if s < 0 {
		goto f
	}
	f = e
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < B {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1 < C {
		goto i
	}
	D = C + base.B2i32(65535 < f)
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D
i:
	if 65536 <= f {
		goto k
	}
	E = f
l:
	return E
d:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F - 4
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o < p {
		goto m
	}
n:
	return (int32(uint32(n)>>10) + 55232) & 65535
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p - 1
	goto n
e:
	return -1
f:
	if e&192 != 128 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h <= 0 {
		goto a
	}
	i = h - 1
	b = int32(*(*uint8)(unsafe.Add(a, uint32(g+i))))
	if uint32((b+62)&255) <= 50 {
		goto o
	}
	if i <= 0 {
		goto a
	}
	if -65 < base.I32_extend8_s(b) {
		goto a
	}
	w = e & 63
	j = h - 2
	d = int32(*(*uint8)(unsafe.Add(a, uint32(g+j))))
	if uint32((d+32)&255) <= 20 {
		goto p
	}
	if j <= 0 {
		goto a
	}
	if -65 < base.I32_extend8_s(d) {
		goto a
	}
	y = h - 3
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g+y))))
	if 4 < uint32((z+16)&255) {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>4))+uint32(_consts[167]))))
	A = z & 7
	if int32(uint32(J)>>(uint(A)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	l = d<<12&258048 | A<<18 | (b<<6&4032 | w)
c:
	k = l
b:
	f = k
	goto g
q:
	l = 65533
	goto c
a:
	goto q
o:
	if uint32(b) <= 223 {
		goto r
	}
	if uint32(b) <= 239 {
		goto s
	}
	u = b & 7
	v = int32(uint32(e)>>4)&11 + 24328617
t:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if int32(uint32(G)>>(uint(u)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	k = 65533
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	k = e&63 | b<<6 - 12288
	goto b
s:
	t = 5
	u = int32(uint32(e)>>(uint(t)%32)) & t
	v = b&15 + 9209741
	goto t
p:
	if uint32(d) <= 239 {
		goto u
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>4))+uint32(_consts[167]))))
	if int32(uint32(I)>>(uint(d&7)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	k = 65533
	goto b
u:
	x = d & 15
	H = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[168]))))
	if int32(uint32(H)>>(uint(int32(uint32(b)>>5))%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	l = b<<6&4032 | x<<12 | w
	goto c
h:
	D = B - 1
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K + 4
	E = f&1023 | 56320
	goto l
}
func Fn26471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, o, d, e, p, i, f, j, k, q, r, s, t, u, b int32
	var v, l, w, x, y, z, n, A, g int32
	_ = y
	h = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == o {
		goto e
	}
f:
	b = Fn25405(m, 56)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+n<<2))) = b
	g = b
c:
	return g
e:
	if c == 8 {
		goto h
	}
	d = c << 1
i:
	if d <= 0 {
		g = h
		goto c
	}
	e = Fn25405(m, d<<2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e == 0 {
		g = h
		goto c
	}
	if c <= 0 {
		goto d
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
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, e, q, k)
d:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if r != 0 {
		goto n
	}
o:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto f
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
g:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 9
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 40
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	y = Fn25397(m, b, w, x, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26531(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, n, g, h, i, c, d, o, p, q, r, j, s, k, t int32
	var u, e, v, l, w int32
	f = 1114113
	if f <= l1 {
		goto e
	}
	b = l1
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n < b {
		goto g
	}
h:
	return 1
e:
	b = f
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
	g = 1114113
	h = b << 1
	if uint32(g) <= uint32(h) {
		goto i
	}
	i = h
j:
	c = i
b:
	d = Fn25405(m, c<<2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = v << 2
	if l != 0 {
		goto l
	}
m:
	if l0+52 != e {
		goto n
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	goto h
i:
	i = g
	goto j
a:
	return 0
k:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if p|q != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if j != 0 {
		goto o
	}
p:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto d
	}
	Fn27001(m, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(u)
	return 0
o:
	Fn25407(m, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto p
l:
	base.MemoryCopy(m, d, e, l)
	goto m
n:
	Fn25407(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn26540(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, d, e, k, b, l, n, o, f, p, c, q, r, s, g int32
	var t, u, v, h, w, x int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = l0 + 52
	if d != e {
		goto c
	}
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b != 0 {
		goto e
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != f {
		goto g
	}
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if c != 0 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g != 0 {
		goto k
	}
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h != 0 {
		goto m
	}
n:
	x = m.G0
	m.G0 = x + 32
	return l0
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn25407(m, d)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto d
	}
a:
	return 0
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.T0[n].(func(*base.Module, int32))(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto f
g:
	Fn25407(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto h
i:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.T0[r].(func(*base.Module, int32))(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto j
k:
	t = Fn26620(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn24872(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto l
m:
	Fn25407(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto n
}
func Fn26590(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var T, b, j, U, l, n, V, o, y, c, z, A, B, f, C, W int32
	var i, h, X, D, E, Y, p, q, Z, r, F, d, G, H, I, g int32
	var J, e, s, aa, t, K, u, k, ab, L, ac, N, O, P, v, ad int32
	var Q, w, R, ae, S, x int32
	if l1&4 == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = T
c:
	if b != 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(W)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if D < 0 {
		goto h
	}
	E = D >> 5
i:
	if E <= i {
		e = -1
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if p < 0 {
		goto j
	}
	q = p >> 5
k:
	if uint32(q) <= uint32(i) {
		g = 65535
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if p&2 != 0 {
		goto l
	}
	r = Z
m:
	F = r + i<<1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if d&63488 != 55296 {
		g = d
		goto a
	}
	if d&1024 == 0 {
		goto n
	}
	if i <= 0 {
		g = d
		goto a
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(F-2))))
	if I&64512 != 55296 {
		g = d
		goto a
	}
	g = d + I<<10 - 56613888
a:
	J = g
o:
	e = J
e:
	s = 0
	if e < s {
		t = s
		goto f
	}
	if uint32(e) <= 255 {
		goto p
	}
	if 27 < uint32(e-8206) {
		t = s
		goto f
	}
	t = base.B2i32(uint32(e-8232) < 4294967272)
f:
	K = t
q:
	if K == 0 {
		goto d
	}
	if uint32(e) < 65536 {
		goto r
	}
	u = 2
s:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k != 0 {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Q = ad + u
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = Q
	w = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = int32(*(*int16)(unsafe.Add(a, uint32(R)+4)))
	if S < w {
		goto u
	}
	x = S >> 5
v:
	if Q <= x {
		b = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = x
	b = w
	goto c
d:
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if l < 0 {
		goto w
	}
	n = l >> 5
x:
	if uint32(n) <= uint32(j) {
		f = 65535
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l&2 != 0 {
		goto y
	}
	o = V
z:
	y = o + j<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if c&63488 != 55296 {
		f = c
		goto b
	}
	if c&1024 == 0 {
		goto A
	}
	if j <= 0 {
		f = c
		goto b
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(y-2))))
	if B&64512 != 55296 {
		f = c
		goto b
	}
	f = c + B<<10 - 56613888
b:
	C = f
B:
	e = C
	goto e
w:
	n = U
	goto x
y:
	o = b + 6
	goto z
A:
	z = j + 1
	if z == n {
		f = c
		goto b
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(o+z<<1))))
	if A&64512 != 56320 {
		f = c
		goto b
	}
	C = c<<10 + A - 56613888
	goto B
h:
	E = X
	goto i
j:
	q = Y
	goto k
l:
	r = h + 6
	goto m
n:
	G = i + 1
	if G == q {
		g = d
		goto a
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(r+G<<1))))
	if H&64512 != 56320 {
		g = d
		goto a
	}
	J = d<<10 + H - 56613888
	goto o
p:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[169]))))
	K = int32(uint32(aa)>>2) & 1
	goto q
r:
	u = 1
	goto s
t:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = ab + u
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = L
	ac = *(*int32)(unsafe.Add(a, uint32(k)+8))
	N = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if N < 0 {
		goto C
	}
	O = N >> 5
D:
	if L != O {
		b = k
		goto c
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = P
	b = P
	goto c
C:
	O = ac
	goto D
u:
	x = ae
	goto v
}
func Fn26620(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j int32
	_ = i
	d = l0 + 4
	b = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if b == 0 {
		goto b
	}
	if b == d {
		goto b
	}
	e = Fn26540(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn24872(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if c == 0 {
		goto c
	}
	if c == l0+192 {
		goto c
	}
	Fn25407(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	i = Fn26540(m, d)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return l0
	}
a:
	return 0
}
func Fn26943(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var t, W, j, X, b, u, Y, h, e, v, Z, k, w, aa, x, y int32
	var ab, ac, z, l, c, f, A, ad, n, B, ae, C, D, af, ag, E int32
	var o, F, d, g, ah, G, H, ai, I, i, J, K, p, L, N, O int32
	var P, q, Q, r, R, S, T, U, s int32
	var V int64
	t = 0
	W = m.G0
	j = W - 16
	m.G0 = j
	X = *(*int32)(unsafe.Add(a, uint32(l5)))
	if t < X {
		s = t
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	u = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 <= l4 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
d:
	if base.B2i32(l1 <= l2)&base.B2i32(0 <= l1) == 0 {
		goto j
	}
	if u < 0 {
		goto k
	}
	h = u >> 5
l:
	V = base.I64_extend_i32_s(h)
	if l1 < V {
		goto m
	}
	c = h
n:
	if l2 < V {
		goto o
	}
	F = h
p:
	d = F - c
	if l3 == 0 {
		r = c
		goto e
	}
	if l4 <= 0 {
		r = c
		goto e
	}
	if d < l4 {
		goto q
	}
	g = l4
r:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if G&2 != 0 {
		goto s
	}
	H = ah
t:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = base.I32_extend16_s(G)
	if I < 0 {
		goto u
	}
	i = I >> 5
v:
	if c < i {
		goto w
	}
	J = i
x:
	K = 0
	if K <= c {
		goto y
	}
	p = K
z:
	L = H + p<<1
	if l3 == L {
		goto b
	}
	N = i - p
	if g < N {
		goto A
	}
	O = N
B:
	P = 0
	if P <= g {
		goto C
	}
	q = P
D:
	if q <= 0 {
		goto b
	}
	Q = q << 1
	if Q == 0 {
		goto b
	}
	base.MemoryCopy(m, l3, L, Q)
b:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l3
	r = c + g
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = r
	if l5 == 0 {
		goto a
	}
	if d < 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < R {
		goto a
	}
	if d < l4 {
		goto E
	}
	if l4 == d {
		goto F
	}
	T = 15
G:
	U = T
H:
	*(*int32)(unsafe.Add(a, uint32(l5))) = U
a:
	s = d
c:
	m.G0 = j + 16
	return s
h:
	if l3 != 0 {
		goto d
	}
	if l4 == 0 {
		goto d
	}
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8
	s = 0
	goto c
k:
	h = Y
	goto l
m:
	e = base.I32_wrap_i64(l1)
	v = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if k < v {
		goto I
	}
	w = k >> 5
J:
	if uint32(e) < uint32(w) {
		goto K
	}
	z = v
L:
	l = z
f:
	c = l
	goto n
I:
	w = Z
	goto J
K:
	if e <= 0 {
		goto M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&2 != 0 {
		goto N
	}
	x = aa
O:
	y = e<<1 + x
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if ab&-1024 != 56320 {
		goto P
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(y-2))))
	z = e - base.B2i32(ac&64512 == 55296)
	goto L
M:
	l = e
	goto f
N:
	x = b + 6
	goto O
P:
	l = e
	goto f
o:
	f = base.I32_wrap_i64(l2)
	A = 0
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if n < A {
		goto Q
	}
	B = n >> 5
R:
	if uint32(f) < uint32(B) {
		goto S
	}
	E = A
T:
	o = E
g:
	F = o
	goto p
Q:
	B = ad
	goto R
S:
	if f <= 0 {
		goto U
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if n&2 != 0 {
		goto V
	}
	C = ae
W:
	D = f<<1 + C
	af = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if af&-1024 != 56320 {
		goto X
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(D-2))))
	E = f - base.B2i32(ag&64512 == 55296)
	goto T
U:
	o = f
	goto g
V:
	C = b + 6
	goto W
X:
	o = f
	goto g
q:
	g = d
	goto r
s:
	H = b + 6
	goto t
u:
	i = ai
	goto v
w:
	J = c
	goto x
y:
	p = J
	goto z
A:
	O = g
	goto B
C:
	q = O
	goto D
E:
	S = 0
	*(*uint16)(unsafe.Add(a, uint32(l3+d<<1))) = uint16(S)
	if R == -124 {
		U = S
		goto H
	}
	goto a
F:
	T = -124
	goto G
}
func Fn27014(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, r, b, e, s, t, u, v, g, i, h, w, x, j, k, f int32
	var l, y, n, z, o, A, B, C, p, q, D, c int32
	d = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e != s {
		c = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if t != 0 {
		goto b
	}
	if e <= 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = v
	i = e
	h = u
d:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if w != x {
		c = d
		goto a
	}
	j = 4
	k = i - 1
	if k != 0 {
		g = g + j
		i = k
		h = h + j
		goto d
	}
	c = 1
a:
	m.G0 = b + 16
	return c
e:
	f = d
	l = d
f:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = y + f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(z+f)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, b+4, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	if B == 0 {
		goto h
	}
	p = 1
	q = l + p
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q < D {
		f = f + 4
		l = q
		goto f
	}
	c = p
	goto a
b:
	if e <= 0 {
		c = 1
		goto a
	}
	goto e
c:
	c = 1
	goto a
h:
	c = 0
	goto a
g:
	return 0
}
func Fn27060(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h, i, b, l, n, o, j int32
	var k int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	if e != 0 {
		c = e
		for {
			f = *(*int32)(unsafe.Add(a, uint32(c)+12))
			Fn27978(m, c)
			a = m.M
			if f != 0 {
				c = f
				continue
			}
			break
			break
		}
	} else {
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+296)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	if g != 0 {
		d = g
		for {
			h = *(*int32)(unsafe.Add(a, uint32(d)))
			Fn27978(m, d)
			a = m.M
			if h != 0 {
				d = h
				continue
			}
			break
			break
		}
	} else {
	}
	i = l0 + 580
	k = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+592)) = k
	b = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+700)) = 4096
	*(*int32)(unsafe.Add(a, uint32(l0)+468)) = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	Fn27978(m, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+500)) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+268)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+608)) = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+478)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	Fn27978(m, n)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+216)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = b
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if o == b {
		*(*int32)(unsafe.Add(a, uint32(l0)+568)) = 0
		j = *(*int32)(unsafe.Add(a, uint32(l0)+576))
		if j != 0 {
			Fn27978(m, j)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(l0)+576)) = 0
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+572)) = 0
	} else {
	}
	return
}
func Fn27062(m *base.Module, l0 int32) {
	a := m.M
	var e, i, b, j, k, c, l, n, o, p, q, r, s, t, u, d int32
	var f, v, g, w, x, y, z, h, A int32
	_ = y
	e = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	if l0 == e {
		goto b
	}
	Fn27047(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+274)))
	if k == 1 {
		goto c
	}
d:
	Fn27042(m, l0, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 1
b:
	m.G0 = b + 16
	return
a:
	return
e:
	s = Fn27043(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if u <= 0 {
		goto b
	}
	d = 8
	f = e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	g = v + d
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	x = *(*int32)(unsafe.Add(a, uint32(g-8)))
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, 1, b+12, w)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = f + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if h < A {
		d = d + 20
		f = h
		goto f
	}
	goto b
c:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+648)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+660)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+640)) = 0
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if l == c {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 8
	o = *(*int32)(unsafe.Add(a, uint32(l0)+516))
	if o == 6 {
		goto i
	}
j:
	p = Fn27045(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 2 {
		goto e
	}
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = -1
	n = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+524)) = uint16(n)
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = 5
	goto j
}
func Fn27091(m *base.Module, l0 int32) {
	a := m.M
	var d, n, e, f, o, b, g, h, i, c, p, j, q, r, k, s int32
	var t, u, v, w, l, x, y, z int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if uint32(d-1) < 6 {
		goto b
	}
	if d == 0 {
		goto e
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = f
	*(*uint16)(unsafe.Add(a, uint32(l0)+280)) = uint16(f)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if o != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 0
	return
b:
	return
c:
	b = l0 + 724
	if b != 0 {
		goto f
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+736)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+680))
	Fn27076(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+684)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+680)) = k
	s = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	Fn27076(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+688)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if u == 2 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 1
	return
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if n == 0 {
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+280)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 7
	goto c
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g != 24330144 {
		goto i
	}
	i = 256
	c = Fn27977(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if c == 0 {
		goto j
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(p)
	j = i
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	goto d
i:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(h)
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = 24330144
	j = 0
	goto k
a:
	return
l:
	l = Fn27073(m, l0, 11)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+680)) = l
	if l == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 2
	goto b
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != 4 {
		goto l
	}
	goto h
m:
	Fn27161(m, l0, 8397341, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn27081(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
}
func Fn27251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, c, b, g, j, d, k, x, y, z, A, l, n, B, C int32
	var D, o, p, E, q, r, f, e, s, t, u, v, w, F int32
	h = 0
	if l2 <= h {
		goto b
	}
	c = l0
	b = l1
	g = h
	j = l2 + 1
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto d
	}
	v = b
	w = g
e:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(F)
	return w
b:
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(i)
	return i
d:
	k = int32(uint32(d) >> 24)
	if k != 0 {
		goto f
	}
	n = int32(uint32(d) >> 16)
	if n != 0 {
		goto g
	}
	p = int32(uint32(d) >> 8)
	if p != 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(d)
	r = 1
	f = r
	e = b + r
a:
	s = f + g
	t = 1
	u = j - t
	if t < u {
		c = c + 4
		b = e
		g = s
		j = u
		goto c
	}
	v = e
	w = s
	goto e
f:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(k)
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(x)
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = int32(uint32(y) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(A)
	l = 4
	f = l
	e = b + l
	goto a
g:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(n)
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = int32(uint32(B) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(D)
	o = 3
	f = o
	e = b + o
	goto a
h:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(E)
	q = 2
	f = q
	e = b + q
	goto a
}
func Fn27596(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, b, k, c, r, s, d, e, g, t, u, h, v, l, w, x int32
	var f, i, y, z, j, A, n, o, p, B int32
	q = m.G0
	b = q - 16
	m.G0 = b
	k = b + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	c = b + 4
	if l0 == 0 {
		goto e
	}
	r = Fn27626(m, l0, 0, 0, -1, 25525128, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = r
f:
	if d == 0 {
		goto g
	}
	l = Fn27597(m, d, l1, b+4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l != 0 {
		o = l
		goto h
	}
	Fn27633(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+4)))
	i = 0
	if f < i {
		j = i
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[170]))
	if y <= f {
		j = i
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[171])))
	j = z
b:
	switch j - 1 {
	case 0, 2:
		goto i
	default:
	}
j:
	if l2 == 0 {
		goto c
	}
	n = f
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
c:
	o = 0
h:
	p = b + 4
	B = *(*int32)(unsafe.Add(a, uint32(p)+8))
	Fn27978(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	m.G0 = b + 16
	return o
e:
	if c != 0 {
		goto l
	}
m:
	d = 0
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 18
	goto m
a:
	return 0
g:
	e = *(*int32)(unsafe.Add(a, uint32(b+4)))
	g = 0
	if e < g {
		h = g
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[170]))
	if t <= e {
		h = g
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(e<<3)+uint32(_consts[171])))
	h = u
d:
	switch h - 1 {
	case 0, 2:
		goto n
	default:
	}
o:
	if l2 != 0 {
		n = e
		goto k
	}
	goto c
n:
	v = *(*int32)(unsafe.Add(a, uint32(b+4)+4))
	*(*int32)(unsafe.Add(a, _consts[19])) = v
	goto o
i:
	A = *(*int32)(unsafe.Add(a, uint32(b+4)+4))
	*(*int32)(unsafe.Add(a, _consts[19])) = A
	goto j
}
func Fn27633(m *base.Module, l0 int32) {
	a := m.M
	var k, l, e, f, n, o, p, q, r, b, s, g, c, t, u, v int32
	var h, w, x int32
	var d, i, j, y int64
	_, _ = o, y
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto e
	}
	if l0 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if e != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if n != 0 {
		goto h
	}
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if q == 1 {
		goto j
	}
k:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if b == 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if s != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if d == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = g
	i = d
l:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if l0 != t {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d - 1
	u = *(*int32)(unsafe.Add(a, uint32(g+base.I32_wrap_i64(d)<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(c))) = u
a:
	y = Fn27609(m, l0, 0, 0, 5)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto n
	}
d:
	Fn27978(m, l0)
	a = m.M
c:
	x = m.G0
	m.G0 = x + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = e - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f
	if f != 0 {
		goto c
	}
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 1
	o = Fn27610(m, l0)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto i
	}
b:
	return
j:
	Fn27652(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto k
m:
	j = i - 1
	if j != 0 {
		c = c + 4
		i = j
		goto l
	}
	goto a
n:
	Fn27633(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn27905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, S, T, U, V, W, p, b, q, w, x, j, y, z, d, A int32
	var r, B, c, X, e, C, Y, Z, aa, ab, D, ac, ad, ae, k, E int32
	var l, s, g, F, n, G, H, f, I, t, u, o, af, ag, ah, v int32
	var ai, J, h, K, aj, L, N, O, i, P, Q, ak int32
	_ = ad
	R = m.G0
	m.G0 = R - 32
	S = m.G0
	if S < 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	if T < 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	V = 25709512
	W = *(*int32)(unsafe.Add(a, _consts[172]))
	if W != V {
		goto f
	}
g:
	p = *(*int32)(unsafe.Add(a, _consts[173]))
	if U&-1073741825 == p {
		l = 0
		goto b
	}
	b = l3 + 68
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q != 0 {
		goto h
	}
	w = p
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = 1
	if q == 0 {
		l = x
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	y = p | 1073741824
	if j != 0 {
		goto j
	}
	z = y
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if j == 0 {
		l = x
		goto b
	}
	d = j
l:
	if d&1073741824 == 0 {
		goto m
	}
	c = d
n:
	X = m.G0
	e = X - 16
	m.G0 = e
	C = -100
o:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if Y != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if Z != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if aa != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if ab != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	D = C + 4
	if D != 0 {
		C = D
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if ac != c {
		goto a
	}
p:
	ad = Fn27966(m, b, c, 0)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if ae == c {
		goto p
	}
a:
	m.G0 = e + 16
q:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != 0 {
		goto r
	}
	E = y
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if k != 0 {
		d = k
		goto l
	}
	l = 1
b:
	s = base.B2i32(l == 0)
t:
	g = l1 * l2
	F = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = F - 1 | F
	n = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n == G {
		goto u
	}
	H = G - n
	if uint32(H) < uint32(g) {
		goto v
	}
	f = g
w:
	if f != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = f + n
	I = l0 + f
	t = g - f
z:
	if t != 0 {
		goto A
	}
B:
	if l1 != 0 {
		goto C
	}
	N = 0
D:
	if s == 0 {
		goto E
	}
F:
	Q = N
G:
	ak = m.G0
	m.G0 = ak + 32
	return Q
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	s = 1
	goto t
f:
	Fn27768(m)
	a = m.M
	goto g
h:
	w = q
	goto i
j:
	z = j
	goto k
m:
	A = d | 1073741824
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == r {
		goto H
	}
	B = r
I:
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if d != r {
		goto q
	}
	c = A
	goto n
H:
	B = A
	goto I
r:
	E = k
	goto s
u:
	I = l0
	t = g
	goto z
v:
	f = H
	goto w
x:
	base.MemoryCopy(m, l0, n, f)
	goto y
A:
	u = I
	o = t
J:
	af = Fn27890(m, l3)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	if af == 0 {
		goto K
	}
L:
	if s == 0 {
		goto M
	}
N:
	aj = base.I32_div_u_s(g-o, l1)
	Q = aj
	goto G
O:
	L = o - v
	if L != 0 {
		u = u + v
		o = L
		goto J
	}
	goto B
c:
	return 0
K:
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	v = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, l3, u, o)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	if v != 0 {
		goto O
	}
	goto L
M:
	J = l3 + 68
P:
	h = *(*int32)(unsafe.Add(a, uint32(J)))
	if h != h {
		goto Q
	}
	K = 0
R:
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if h != h {
		goto P
	}
	goto N
Q:
	K = h
	goto R
C:
	N = l2
	goto D
E:
	O = l3 + 68
S:
	i = *(*int32)(unsafe.Add(a, uint32(O)))
	if i != i {
		goto T
	}
	P = 0
U:
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if i != i {
		goto S
	}
	goto F
T:
	P = i
	goto U
}
