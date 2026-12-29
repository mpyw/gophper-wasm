//go:build !arm64 && !amd64

package p173

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p172"
	"unsafe"
)

func Fn95(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn11590(m, l0, l1)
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
	Fn11878(m, t, 8508990, 0)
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
	Fn11878(m, w, 8508931, 0)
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
	F = Fn28015(m, C, E)
	a = m.M
	return base.B2i32(F != 0)
h:
	g = 8
	y = *(*int32)(unsafe.Add(a, uint32(b-g)))
	z = *(*int32)(unsafe.Add(a, uint32(c-g)))
	A = Fn28015(m, y, z)
	a = m.M
	return base.B2i32(A != 0)
}
func Fn172(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn9547(m, i, l)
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
	Fn9530(m, g, e, 0, f, d)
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
	u = 9749860
i:
	H = Fn308(m, o+16, s, b+12, u)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn171(m, l1, H, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto f
d:
	k = 2
	Fn9529(m, k, k)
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
	F = Fn28022(m, s)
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
	q = Fn9547(m, c, p)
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
func Fn198(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, r, b, g, s, h, t, d, u, i, j, v, w, k, l, n int32
	var o, x, y, c, z, A, p, q, B, C, e, D int32
	f = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	g = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != g {
		goto d
	}
	d = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 4 {
		goto e
	}
	j = 1
	v = Fn9553(m, d, b+12, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto f
	}
	k = d
	l = 9
	n = j
g:
	o = 0
	Fn9530(m, l, n, o, o, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	if 1000000 <= uint32(c) {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p-8)))
	if q == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = base.I64_extend_i32_u(c)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = D + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = y
	goto c
d:
	h = 1
	Fn9529(m, h, h)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		k = f
		l = g
		n = f
		goto g
	}
a:
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = i
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn9541(m, z, 1, 8683517, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
i:
	B = *(*int32)(unsafe.Add(a, uint32(p)+16))
	Fn151(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn202(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, r, b, j, s, k, t, c, u, l, n, v, o, d, p, w int32
	var x, f, g, h, i, y, q, z, A, B, C, D, E, F, G, H int32
	var I, J int32
	_ = A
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
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	A = Fn9574(m, l1, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = Fn203(m, C-24, q, b+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	Fn8929(m, 0, 2, 8580673, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn11805(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.G0 = b + 16
	return
b:
	Fn9530(m, g, i, 0, h, f)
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
		f = e
		g = j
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
	f = c
	g = 9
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
	f = c
	g = 9
	h = 16
	i = l
	goto b
}
func Fn237(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn9547(m, c, p)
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
	Fn9530(m, s, t, 0, u, r)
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
	f = 9749860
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
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	if z != 0 {
		goto m
	}
n:
	N = Fn9500(m, e, H)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = N
	goto c
d:
	o = 1
	Fn9529(m, o, o)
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
	x = Fn338(m, e, J)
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
	Fn8929(m, 0, 8, 8892144, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
m:
	Fn9443(m, z)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 0
	goto n
}
func Fn294(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	j = Fn9491(m, t, 512)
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
	D = Fn9499(m, l2)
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
func Fn295(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	j = Fn9491(m, t, 512)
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
	w = Fn9499(m, 8920951)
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
	D = Fn9499(m, l2)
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
func Fn301(m *base.Module, l0 int32) int64 {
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
	f = Fn9498(m, 1, c)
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
	o = Fn28041(m, f, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	Fn9443(m, f)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		p = Fn27915(m, float64(10), base.F64_convert_i32_s(7-c))
		a = m.M
		return base.I64_trunc_sat_f64_s(base.F64_mul(o, p))
	}
b:
	return 0
i:
	base.MemoryCopy(m, f, b, h)
	goto j
}
func Fn315(m *base.Module, l0 int64, l1 int32) int32 {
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
	c = Fn332(m)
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
	B = 9026568
m:
	af = Fn9499(m, B)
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
	L = Fn322(m, l1, l0, 0)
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
	U = Fn322(m, l1, l0, d)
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
func Fn320(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var U, aS, aT, s, V, t, W, X, Y, l, u, v, aU, aV, aW, Z int64
	var aX, aY, w, aa, aZ, a0, x, ab, y, ac, ad, ae, n, z, a1, a2 int64
	var A, a3, a4, a5, a6 int64
	var af, e, ag, ah, b, c, h, a7, ai, a8, a9, i, B, ba, aj, bb int32
	var ak, bc, bd, be, al, C, am, D, o, E, bf, an, ao, F, ap, aq int32
	var G, H, ar, as, at, au, f, av, bg, p, bh, aw, bi, bj, I, ax int32
	var ay, J, bk, az, d, j, bl, aA, bm, bn, k, K, bo, aB, bp, aC int32
	var bq, br, bs, aD, L, aE, N, q, O, bt, aF, aG, P, aH, aI, Q int32
	var R, aJ, aK, aL, aM, g, aN, bu, r, bv, aO, bw, bx, S, aP, aQ int32
	var T, by, aR int32
	U = 0
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = l2 + af<<3
	ag = e + 56
	ah = e + 8
	b = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	c = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l1&3 != U {
		h = 0
		goto c
	}
	aS = base.I64_rem_s(l1, int64(100))
	if aS != 0 {
		h = 1
		goto c
	}
	aT = base.I64_rem_s(l1, int64(400))
	h = base.B2i32(aT == 0)
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	switch a7 - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
		l = U
	}
a:
	u = l
d:
	v = l1 - 1
	aU = base.I64_div_s(v, int64(4))
	aV = base.I64_div_s(v, int64(-100))
	aW = base.I64_div_s(v, int64(400))
	Z = (l1*365+aU+aV+aW)*86400 - 62167132800
	aX = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	w = u + Z + aX - aY
	d = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aa = 0
	if l1&3 != aa {
		j = 0
		goto e
	}
	aZ = base.I64_rem_s(l1, int64(100))
	if aZ != 0 {
		j = 1
		goto e
	}
	a0 = base.I64_rem_s(l1, int64(400))
	j = base.B2i32(a0 == 0)
e:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bl - 1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
		n = aa
	}
b:
	z = n
f:
	a1 = int64(*(*int32)(unsafe.Add(a, uint32(d)+16)))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	A = z + Z + a1 - a2
	if w < A {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(ah))) = A
	*(*int64)(unsafe.Add(a, uint32(e+16))) = w
	a5 = int64(*(*int32)(unsafe.Add(a, uint32(b)+44)))
	*(*int64)(unsafe.Add(a, uint32(e+64))) = a5
	a6 = int64(*(*int32)(unsafe.Add(a, uint32(b)+40)))
	*(*int64)(unsafe.Add(a, uint32(ag))) = a6
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = af + 2
	return
k:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = base.I32_wrap_i64(l1 - base.I64_extend_i32_u(base.B2i32(i < 3)))
	ba = base.I32_div_s(B, int32(400))
	aj = base.I32_rem_s(B, int32(100))
	bb = base.I32_div_s(B, int32(-100))
	ak = 1
	bc = base.I32_rem_s(i+9, int32(12))
	bd = base.I32_div_s(base.I32_extend16_s(bc*26+24), int32(10))
	be = base.I32_div_s(base.I32_extend8_s(aj), int32(4))
	al = 7
	C = base.I32_rem_s(ba+aj+bb<<(uint(ak)%32)+base.I32_extend16_s(bd+ak)+base.I32_extend8_s(be), al)
	if C < 0 {
		goto q
	}
	am = C
r:
	D = a9 - am
	if D < 0 {
		goto s
	}
	o = D
t:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E < 2 {
		G = o
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h*48+i<<2)+uint32(_consts[6])))
	an = 7
	ao = E - 1
	F = o
u:
	ap = F + 7
	if bf <= ap {
		G = F
		goto g
	}
	aq = ao - 1
	if aq != 0 {
		ao = aq
		F = ap
		goto u
	}
	G = o + E*an - an
g:
	s = base.I64_extend_i32_s(G * 86400)
	H = i - 1
	if H <= 0 {
		l = s
		goto a
	}
	ar = 3
	as = H & ar
	at = h * 48
	au = 0
	if uint32(ar) <= uint32(i-2) {
		goto v
	}
	ax = au
	W = s
w:
	ay = as
	J = at + ax<<2 + 9749888
	X = W
x:
	bk = *(*int32)(unsafe.Add(a, uint32(J)))
	Y = X + base.I64_extend_i32_s(bk*86400)
	az = ay - 1
	if az != 0 {
		ay = az
		J = J + 4
		X = Y
		goto x
	}
	l = Y
	goto a
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = base.I64_extend_i32_s(a8 * 86400)
	goto d
i:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = (base.I64_extend_i32_u(h&base.B2i32(59 < ai)) + base.I64_extend_i32_s(ai-1)) * 86400
	goto d
q:
	am = C + al
	goto r
s:
	o = D + 7
	goto t
v:
	f = at + 9749888
	av = au
	V = s
y:
	bg = *(*int32)(unsafe.Add(a, uint32(f+12)))
	p = 86400
	bh = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aw = 4
	bi = *(*int32)(unsafe.Add(a, uint32(f+aw)))
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	t = base.I64_extend_i32_s(bg*p) + (base.I64_extend_i32_s(bh*p) + (base.I64_extend_i32_s(bi*p) + (V + base.I64_extend_i32_s(bj*p))))
	I = av + aw
	if H&2147483644 != I {
		f = f + 16
		av = I
		V = t
		goto y
	}
	if as == 0 {
		l = t
		goto a
	}
	ax = I
	W = t
	goto w
n:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = base.I32_wrap_i64(l1 - base.I64_extend_i32_u(base.B2i32(k < 3)))
	bo = base.I32_div_s(K, int32(400))
	aB = base.I32_rem_s(K, int32(100))
	bp = base.I32_div_s(K, int32(-100))
	aC = 1
	bq = base.I32_rem_s(k+9, int32(12))
	br = base.I32_div_s(base.I32_extend16_s(bq*26+24), int32(10))
	bs = base.I32_div_s(base.I32_extend8_s(aB), int32(4))
	aD = 7
	L = base.I32_rem_s(bo+aB+bp<<(uint(aC)%32)+base.I32_extend16_s(br+aC)+base.I32_extend8_s(bs), aD)
	if L < 0 {
		goto z
	}
	aE = L
A:
	N = bn - aE
	if N < 0 {
		goto B
	}
	q = N
C:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if O < 2 {
		Q = q
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j*48+k<<2)+uint32(_consts[6])))
	aF = 7
	aG = O - 1
	P = q
D:
	aH = P + 7
	if bt <= aH {
		Q = P
		goto h
	}
	aI = aG - 1
	if aI != 0 {
		aG = aI
		P = aH
		goto D
	}
	Q = q + O*aF - aF
h:
	x = base.I64_extend_i32_s(Q * 86400)
	R = k - 1
	if R <= 0 {
		n = x
		goto b
	}
	aJ = 3
	aK = R & aJ
	aL = j * 48
	aM = 0
	if uint32(aJ) <= uint32(k-2) {
		goto E
	}
	aP = aM
	ac = x
F:
	aQ = aK
	T = aL + aP<<2 + 9749888
	ad = ac
G:
	by = *(*int32)(unsafe.Add(a, uint32(T)))
	ae = ad + base.I64_extend_i32_s(by*86400)
	aR = aQ - 1
	if aR != 0 {
		aQ = aR
		T = T + 4
		ad = ae
		goto G
	}
	n = ae
	goto b
m:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = base.I64_extend_i32_s(bm * 86400)
	goto f
l:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = (base.I64_extend_i32_u(j&base.B2i32(59 < aA)) + base.I64_extend_i32_s(aA-1)) * 86400
	goto f
z:
	aE = L + aD
	goto A
B:
	q = N + 7
	goto C
E:
	g = aL + 9749888
	aN = aM
	ab = x
H:
	bu = *(*int32)(unsafe.Add(a, uint32(g+12)))
	r = 86400
	bv = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aO = 4
	bw = *(*int32)(unsafe.Add(a, uint32(g+aO)))
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	y = base.I64_extend_i32_s(bu*r) + (base.I64_extend_i32_s(bv*r) + (base.I64_extend_i32_s(bw*r) + (ab + base.I64_extend_i32_s(bx*r))))
	S = aN + aO
	if R&2147483644 != S {
		g = g + 16
		aN = S
		ab = y
		goto H
	}
	if aK == 0 {
		n = y
		goto b
	}
	aP = S
	ac = y
	goto F
o:
	*(*int64)(unsafe.Add(a, uint32(ah))) = w
	*(*int64)(unsafe.Add(a, uint32(e+16))) = A
	a3 = int64(*(*int32)(unsafe.Add(a, uint32(b)+44)))
	*(*int64)(unsafe.Add(a, uint32(ag))) = a3
	a4 = int64(*(*int32)(unsafe.Add(a, uint32(b)+40)))
	*(*int64)(unsafe.Add(a, uint32(e+64))) = a4
	goto p
}
func Fn681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, c, p, d, e, j, f, k, b, q, r, l, s, n, t int32
	var o, u, v, w, x, g int32
	h = *(*int32)(unsafe.Add(a, _consts[7]))
	if h != 0 {
		goto d
	}
e:
	u = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn622(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 0
	Fn11805(m, 25533112)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn11805(m, 25533128)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = g
	*(*int32)(unsafe.Add(a, _consts[10])) = g
	return g
d:
	i = *(*int32)(unsafe.Add(a, _consts[11]))
	c = i
f:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if j != -1 {
		goto g
	}
h:
	Fn9443(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
c:
	o = c + 24
	if o != i+h*24 {
		c = o
		goto f
	}
	goto e
g:
	f = e
	k = j + 1
i:
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if b == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if q&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	l = r - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	n = k - 1
	if n != 0 {
		f = f + 4
		k = n
		goto i
	}
	goto h
a:
	return 0
}
func Fn708(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, f, n, e, o, c, d, p, g, q, r, s int32
	var h, t, u, v int32
	_ = t
	i = m.G0
	b = i - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	k = Fn9565(m, j, 9067644, b+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	v = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
b:
	m.G0 = b + 32
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 16
	e = Fn19948(m, 8624135, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[13]))
	h = 0
	t = Fn10008(m, s, h, 8757185, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
d:
	c = Fn28022(m, e)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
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
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c+g))) = uint8(q)
	Fn19931(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
e:
	base.MemoryCopy(m, g, e, c)
	goto f
}
func Fn774(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, e, l, c, n, f, o, d, p, q, g int32
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	j = Fn9565(m, i, 8702566, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(e-10) <= 4294967284 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch c - 15 {
	case 0, 16:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto e
	default:
	}
	if c == -15 {
		goto c
	}
e:
	Fn9538(m, 2, 9106202, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
d:
	Fn9538(m, 3, 9161221, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = Fn775(m, f+16, o, c, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q&64 != 0 {
		goto g
	}
	g = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	g = 6
	goto h
}
func Fn778(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, e, l, c, n, f, o, d, p, q, g int32
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -15
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	j = Fn9565(m, i, 8709968, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(e-10) <= 4294967284 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch c - 15 {
	case 0, 16:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto e
	default:
	}
	if c == -15 {
		goto c
	}
e:
	Fn9538(m, 3, 9106202, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
d:
	Fn9538(m, 2, 9161221, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = Fn775(m, f+16, o, c, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q&64 != 0 {
		goto g
	}
	g = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	g = 6
	goto h
}
func Fn779(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, e, l, c, n, f, o, d, p, q, g int32
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 31
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	j = Fn9565(m, i, 8709968, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(e-10) <= 4294967284 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch c - 15 {
	case 0, 16:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto e
	default:
	}
	if c == -15 {
		goto c
	}
e:
	Fn9538(m, 3, 9106202, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
d:
	Fn9538(m, 2, 9161221, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = Fn775(m, f+16, o, c, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q&64 != 0 {
		goto g
	}
	g = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	g = 6
	goto h
}
func Fn780(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, e, l, c, n, f, o, d, p, q, g int32
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	j = Fn9565(m, i, 8709968, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(e-10) <= 4294967284 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch c - 15 {
	case 0, 16:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto e
	default:
	}
	if c == -15 {
		goto c
	}
e:
	Fn9538(m, 3, 9106202, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
d:
	Fn9538(m, 2, 9161221, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = Fn775(m, f+16, o, c, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q&64 != 0 {
		goto g
	}
	g = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	g = 6
	goto h
}
func Fn945(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn9565(m, g, 8711465, c+-32)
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
	o = *(*int32)(unsafe.Add(a, uint32(d<<5)+uint32(_consts[14])))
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
	Fn9538(m, 1, 9122707, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483646
	Fn9538(m, 2, 8959405, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2147483646
	Fn9538(m, 4, 8957707, c+-48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1031(m *base.Module, l0 int32, l1 int32) {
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
	v = Fn9553(m, f, b+12, k)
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
	Fn9530(m, o, l, p, p, n)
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
	e = 8590163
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
	Fn9529(m, i, i)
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
	z = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[15])))
	e = z
	goto i
j:
	c = Fn28022(m, e)
	a = m.M
	d = Fn9490(m, c&-8+24)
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
func Fn1065(m *base.Module, l0 int32, l1 int32) {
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
	v = Fn9553(m, f, b+12, k)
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
	Fn9530(m, o, l, p, p, n)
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
	e = 8641286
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
	Fn9529(m, i, i)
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
	z = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[16])))
	e = z
	goto i
j:
	c = Fn28022(m, e)
	a = m.M
	d = Fn9490(m, c&-8+24)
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
func Fn1295(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = Fn12550(m, p, 8894451, 0)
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
	i = *(*int32)(unsafe.Add(a, _consts[17]))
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
	I = Fn12692(m, H, i)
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
	u = Fn12550(m, K, 8827883, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if u == 0 {
		goto e
	}
	N = Fn1089(m, u, o)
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
	E = Fn1089(m, q, o)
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
func Fn1348(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	B = *(*int32)(unsafe.Add(a, _consts[12]))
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
	ab = Fn28009(m, h+16, c+16, F)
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
	an = Fn28009(m, k+16, b+16, O)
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
	e = Fn9464(m)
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
	ar = Fn11292(m, i, b, d)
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
	W = Fn11774(m, c)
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
	t = Fn9467(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	I = 0
	Fn11260(m, t, I, 726, I)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	ae = Fn11292(m, n, c, d)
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
	ai = Fn11774(m, b)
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
func Fn1396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn1206(m, 7, l2)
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
	Fn1206(m, 4, l2)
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
	Fn1206(m, 3, l2)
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
	Fn8929(m, o, 2, 8391099, o)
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
	Fn1206(m, 3, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
w:
	Fn1206(m, 3, l2)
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
	Fn1206(m, 3, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, e, d, f, F, G, g, H, n, I, k, l, o, p, q, h int32
	var r, i, s, J, t, u, K, v, w, L, N, O, x, b, P, Q int32
	var R, S, T, y, z, U, A, B, V, W, X, C, c, Y, D, j int32
	E = m.G0
	e = E - 48
	m.G0 = e
	if l1 != 0 {
		goto g
	}
h:
	j = 0
c:
	m.G0 = e + 48
	return j
g:
	d = l0
	f = 0
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	switch F - 6 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if y == 10 {
		goto l
	}
	A = d
	B = y
m:
	switch B&255 - 2 {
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
		C = 8710982
	}
A:
	c = C
a:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	Fn9537(m, f+1, 8681333, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	j = -1
	goto c
e:
	D = f + 1
	if l1 != D {
		d = d + 16
		f = D
		goto i
	}
	goto h
j:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if 0 <= R {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 2147483647
	Fn9538(m, f+1, 8747017, e+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	j = -1
	goto c
k:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	g = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if g == l2 {
		goto e
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if H&1 != 0 {
		goto B
	}
	q = g
C:
	h = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = base.B2i32(h == l2)
	if h == l2 {
		i = r
		goto f
	}
	if h != 0 {
		q = h
		goto C
	}
	i = r
f:
	s = i
D:
	if s != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if t == 10 {
		goto E
	}
	v = d
	w = t
F:
	switch w&255 - 2 {
	case 0, 1, 16:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto J
	case 5:
		goto K
	case 6:
		goto L
	case 7:
		goto M
	case 8, 9, 13, 15:
		goto N
	case 10:
		goto O
	case 11:
		goto P
	case 12:
		goto Q
	case 14:
		goto R
	case 17:
		goto S
	default:
		x = 8710982
	}
T:
	b = x
b:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = J
	Fn9537(m, f+1, 8681333, e+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	j = -1
	goto c
B:
	n = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if n == 0 {
		goto U
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+288))
	k = I
	l = n - 1
V:
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	p = base.B2i32(o == l2)
	if o == l2 {
		i = p
		goto f
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto V
	}
	i = p
	goto f
U:
	s = 0
	goto D
G:
	x = 8705109
	goto T
N:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	b = 8493992
	goto b
R:
	b = 8896023
	goto b
Q:
	b = 8891287
	goto b
K:
	b = 8414685
	goto b
P:
	b = 8839066
	goto b
O:
	b = 8839331
	goto b
M:
	b = 8869551
	goto b
J:
	b = 8758555
	goto b
I:
	b = 8494133
	goto b
H:
	b = 8459864
	goto b
L:
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+16))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	b = O + 16
	goto b
E:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	v = u + 8
	w = K
	goto F
d:
	return 0
n:
	C = 8705109
	goto A
u:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	c = 8493992
	goto a
y:
	c = 8896023
	goto a
x:
	c = 8891287
	goto a
r:
	c = 8414685
	goto a
w:
	c = 8839066
	goto a
v:
	c = 8839331
	goto a
t:
	c = 8869551
	goto a
q:
	c = 8758555
	goto a
p:
	c = 8494133
	goto a
o:
	c = 8459864
	goto a
s:
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	c = X + 16
	goto a
l:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	A = z + 8
	B = U
	goto m
}
func Fn1498(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	h = 25535640
h:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	i = q
i:
	r = Fn1497(m, l1, l2, i)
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
	b = Fn1491(m, e, c, l1, l2)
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
	y = Fn1492(m, w, c, b, 0, x)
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
	Fn12477(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	return
f:
	o = *(*int32)(unsafe.Add(a, _consts[18]))
	i = o
	goto i
g:
	h = 25535688
	goto h
a:
	return
j:
	Fn1560(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = Fn1493(m, B, b, c, 0)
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
	J = *(*int32)(unsafe.Add(a, _consts[19]))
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
	Fn12516(m, d)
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
	Fn12477(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, o, d, z, p, q, A, B, i, j, C, r, k, s, e int32
	var f, D, t, E, F, u, l, v, n, g, G, h, H, w, I, J int32
	var K, L, N, O, P, x, Q, R, S, c int32
	_ = A
	y = m.G0
	b = y - 16
	m.G0 = b
	o = l0 - 8
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	if d == 0 {
		goto d
	}
	if l3 == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	if z != d {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if p != 0 {
		w = p
		goto h
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q == 0 {
		goto i
	}
	i = q
j:
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = *(*int32)(unsafe.Add(a, uint32(j+(C|i)<<2)))
	if r == -1 {
		goto k
	}
	k = r + j
	s = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if s == l1 {
		n = k
		goto f
	}
	e = k
	f = s
l:
	D = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if D != i {
		goto c
	}
	if f == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if t != E {
		goto c
	}
	F = Fn28009(m, f+16, l1+16, t)
	a = m.M
	if F == 0 {
		n = e
		goto f
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if u == -1 {
		goto m
	}
	l = u + j
	v = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if v != l1 {
		e = l
		f = v
		goto l
	}
	n = l
f:
	g = n
g:
	if g != 0 {
		goto n
	}
	h = 0
o:
	if l3 != 0 {
		goto p
	}
q:
	if h == 0 {
		goto d
	}
	w = h
h:
	if l2 == 2 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l0-16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	default:
		x = 0
	}
v:
	Fn11805(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = x
b:
	m.G0 = b + 16
	return c
d:
	R = Fn11592(m, l0, l1, l2, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = base.B2i32(R != 0)
	goto b
i:
	A = Fn11774(m, l1)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = B
	goto j
k:
	g = 0
	goto g
m:
	g = 0
	goto g
n:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	h = G
	goto o
p:
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l3))) = H
	goto q
r:
	c = 1
	goto b
a:
	return 0
s:
	c = 0
	goto b
t:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	x = base.B2i32(P != 1)
	goto v
u:
	L = Fn11668(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = L
	goto b
}
func Fn1537(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	var r, s, t, u, v, w, x, y, z, A, B, C, D, E, F int32
	Fn11320(m, 25535936)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn11320(m, 25535888)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn11320(m, 25535988)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn11320(m, 25535792)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn11320(m, 25535840)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn11320(m, 25535644)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn11320(m, 25535692)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn11320(m, 25536840)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn11320(m, 25536888)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn11320(m, 25535740)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn11320(m, 25536036)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn11320(m, 25536088)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn11320(m, 25536148)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn11320(m, 25536196)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn11320(m, 25536244)
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn11320(m, 25536292)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn11320(m, 25536340)
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn11320(m, 25536388)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn11320(m, 25536440)
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn11320(m, 25536488)
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn11320(m, 25536552)
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn11320(m, 25536600)
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn11320(m, 25536648)
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn11320(m, 25536696)
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn11320(m, 25536744)
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn11320(m, 25536792)
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn11320(m, 25536936)
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn11320(m, 25536984)
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn11320(m, 25537188)
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn11320(m, 25537136)
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn11320(m, 25535564)
	F = m.ExcPending
	if F == 0 {
		return 0
	}
a:
	return 0
}
func Fn1542(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, n, d, o, f, p, g, h, q, i, j, r, s, t, k int32
	var e int32
	var b float64
	l = m.G0
	c = l - 16
	m.G0 = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch n - 4 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	s = Fn11642(m, l0, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	k = s
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
a:
	e = 0
c:
	m.G0 = c + 16
	return e
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = r
	goto f
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 58 <= o {
		goto g
	}
	f = 1
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = 0
	h = Fn11638(m, d+16, p, l1, c+8, f, g, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if h == 5 {
		goto h
	}
	if h != 0 {
		goto a
	}
	e = f
	goto c
g:
	e = 1
	goto c
b:
	return 0
h:
	b = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if uint64(base.I64_reinterpret_f64(b)<<1) <= 18437736874454810623 {
		goto i
	}
	j = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	goto a
i:
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) == 0 {
		j = base.I32_trunc_sat_f64_s(b)
		goto j
	}
	if base.F64_gt(b, float64(0)) != 0 {
		goto k
	}
	i = -2147483648
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto a
k:
	i = 2147483647
	goto l
}
func Fn1668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, n, e, z, i, c, b, o, p, L, A, B, q, r, s int32
	var N, C, O, D, t, E, P, F, j, k, u, G, l, d, H, v int32
	var w, x, Q, I, R, J, y, K, S, f int32
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(h) < uint32(n) {
		f = g
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = e + h
	if h != 0 {
		goto d
	}
	l = e
	d = n
e:
	if z-l != d {
		f = g
		goto a
	}
	if d == 0 {
		f = g
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 != 0 {
		goto f
	}
	S = Fn28009(m, l, H, d)
	a = m.M
	f = base.B2i32(S == 0)
a:
	return f
d:
	i = e
	c = e
	b = n
	o = h
	p = e
g:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	A = L - 9
	if 23 < uint32(A) {
		j = c
		k = b
		goto b
	}
	if int32(1)<<(uint(A)%32)&8388635 == 0 {
		j = c
		k = b
		goto b
	}
	if p-c != b {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 != 0 {
		goto h
	}
	P = Fn28009(m, c, B, b)
	a = m.M
	if base.B2i32(P == 0) == 0 {
		goto c
	}
	return 1
i:
	l = j
	d = k
	goto e
b:
	u = 1
	G = i + u
	if uint32(G) < uint32(z) {
		i = G
		c = j
		b = k
		o = o - u
		p = p + u
		goto g
	}
	goto i
c:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(o) < uint32(F) {
		f = g
		goto a
	}
	j = i + 1
	k = F
	goto b
h:
	if b == 0 {
		goto j
	}
	q = c
	r = B
	s = b - 1
k:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[20]))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[20]))))
	if C != D {
		goto l
	}
	t = 1
	if s != 0 {
		q = q + t
		r = r + t
		s = s - t
		goto k
	}
l:
	E = base.B2i32(C == D)
m:
	if E == 0 {
		goto c
	}
	return 1
j:
	E = 1
	goto m
f:
	if d == 0 {
		goto n
	}
	v = l
	w = H
	x = d - 1
o:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[20]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[20]))))
	if I != J {
		goto p
	}
	y = 1
	if x != 0 {
		v = v + y
		w = w + y
		x = x - y
		goto o
	}
p:
	K = base.B2i32(I == J)
q:
	return K
n:
	K = 1
	goto q
}
func Fn1762(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q, r, d, e, c, f, g, h int32
	var s, t int32
	_ = s
	i = m.G0
	b = i - 48
	m.G0 = b
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+11)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+13)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+14)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+15)))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+6)))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = 8
	g = 8
	h = 8
	*(*int32)(unsafe.Add(a, uint32(b+40))) = r
	*(*int32)(unsafe.Add(a, uint32(b+36))) = q
	*(*int32)(unsafe.Add(a, uint32(b+32))) = p
	*(*int32)(unsafe.Add(a, uint32(b+28))) = o
	*(*int32)(unsafe.Add(a, uint32(b+24))) = n
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l
	*(*int32)(unsafe.Add(a, uint32(b+16))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = (d<<(uint(h)%32) | int32(uint32(d)>>(uint(h)%32))) & 65535
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = (e<<(uint(g)%32) | int32(uint32(e)>>(uint(g)%32))) & 65535
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32((c^base.I32_rotr(c, int32(16)))&-16711936)>>(uint(f)%32)) ^ base.I32_rotr(c, f)
	s = Fn9116(m, l0, l1, 9013976, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1817(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b != 0 {
		goto b
	}
	d = Fn11261(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	Fn9597(m, l1, 8459864)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn9597(m, l1, 8689595)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn9597(m, l1, 8494133)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn9597(m, l1, 8624248)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn9597(m, l1, 8675908)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn9597(m, l1, 8703598)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn9597(m, l1, 8713769)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn9597(m, l1, 8629793)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn9597(m, l1, 8973590)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9597(m, l1, 8758555)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn9597(m, l1, 8920322)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn9597(m, l1, 8935112)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn9597(m, l1, 8521707)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn9597(m, l1, 8521702)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn9597(m, l1, 8425724)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn9597(m, l1, 8713791)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn9597(m, l1, 8703640)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn9597(m, l1, 8459093)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn9597(m, l1, 8494045)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn9597(m, l1, 8551178)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn9597(m, l1, 8726179)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
b:
	Fn9528(m)
	a = m.M
	c = m.ExcPending
	if c == 0 {
		return
	}
a:
	return
}
func Fn1866(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, l, y, c, z, d, b, A, B, e, C, n, D, h, i, o int32
	var p, q, f, r, g, s, E, j, F, t, u, v, G, w, H, I int32
	var J, k, K, L int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 2 {
		goto e
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[21]))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 8 {
		goto f
	}
	j = b
g:
	if j != 0 {
		goto h
	}
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
e:
	l = 2
	Fn9529(m, l, l)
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
b:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(K-8)))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[22]))) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
i:
	k = 0
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Fn9530(m, 3, 1, I+16, 0, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if t == 3 {
		k = 1
		goto b
	}
	if t == 2 {
		goto i
	}
	u = l0 - -64
	v = Fn9550(m, u, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if v == 2 {
		goto j
	}
	k = base.B2i32(v != 0)
	goto b
f:
	if b == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if e == b {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if C&1 != 0 {
		goto k
	}
	q = e
l:
	f = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = base.B2i32(f == b)
	if f == b {
		g = r
		goto d
	}
	if f != 0 {
		q = f
		goto l
	}
	g = r
d:
	s = g
m:
	if s != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[21]))
	j = E
	goto g
k:
	n = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if n == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+288))
	h = D
	i = n - 1
o:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	p = base.B2i32(o == b)
	if o == b {
		g = p
		goto d
	}
	if i != 0 {
		h = h + 4
		i = i - 1
		goto o
	}
	g = p
	goto d
n:
	s = 0
	goto m
j:
	w = 2
	Fn9530(m, 9, w, 0, w, u)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
}
func Fn1867(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, l, y, c, z, d, b, A, B, e, C, n, D, h, i, o int32
	var p, q, f, r, g, s, E, j, F, t, u, v, G, w, H, I int32
	var J, k, K, L int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 2 {
		goto e
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[21]))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 8 {
		goto f
	}
	j = b
g:
	if j != 0 {
		goto h
	}
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
e:
	l = 2
	Fn9529(m, l, l)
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
b:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(K-8)))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[23]))) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
i:
	k = 0
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Fn9530(m, 3, 1, I+16, 0, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if t == 3 {
		k = 1
		goto b
	}
	if t == 2 {
		goto i
	}
	u = l0 - -64
	v = Fn9550(m, u, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if v == 2 {
		goto j
	}
	k = base.B2i32(v != 0)
	goto b
f:
	if b == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if e == b {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if C&1 != 0 {
		goto k
	}
	q = e
l:
	f = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = base.B2i32(f == b)
	if f == b {
		g = r
		goto d
	}
	if f != 0 {
		q = f
		goto l
	}
	g = r
d:
	s = g
m:
	if s != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[21]))
	j = E
	goto g
k:
	n = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if n == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+288))
	h = D
	i = n - 1
o:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	p = base.B2i32(o == b)
	if o == b {
		g = p
		goto d
	}
	if i != 0 {
		h = h + 4
		i = i - 1
		goto o
	}
	g = p
	goto d
n:
	s = 0
	goto m
j:
	w = 2
	Fn9530(m, 9, w, 0, w, u)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
}
func Fn2001(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
	if e < q {
		b = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25])))
	if r < e {
		b = f
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	if d < s {
		b = f
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[27])))
	if t < d {
		b = f
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[28])))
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
	v = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[29])))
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
func Fn2343(m *base.Module, l0 int32, l1 int32) {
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
	N = Fn9565(m, L, 9288473, c+16)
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
	Fn8929(m, 0, t, 8518263, c)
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
	e = Fn27876(m, 20813664, u)
	a = m.M
	if e == z {
		goto k
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[30])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x + 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	if y == d {
		J = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	l = 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	W = Fn27878(m, e, b+20, b+16, b+12, b+l)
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
	X = Fn27878(m, e, F, G, b+12, b+H)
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
	Y = *(*int32)(unsafe.Add(a, _consts[30]))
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
	Fn27880(m, e)
	a = m.M
	q = f
r:
	m.G0 = b + 32
	Z = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Fn2345(m, q, 20813664, Z)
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
	g = *(*int32)(unsafe.Add(a, _consts[31]))
	if g != 0 {
		goto s
	}
t:
	h = *(*int32)(unsafe.Add(a, _consts[32]))
	if h != 0 {
		goto u
	}
v:
	i = *(*int32)(unsafe.Add(a, _consts[33]))
	if i != 0 {
		goto w
	}
x:
	j = 9165880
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
	V = *(*int32)(unsafe.Add(a, _consts[30]))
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
func Fn2400(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, j, b, k, l, n, o, g, p, q, r, e, h, s, c, t int32
	var u, i, v, w, x, d, y, z, A int32
	f = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn2376(m, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if n == 8 {
		goto d
	}
	g = 0
e:
	p = Fn9566(m, l, g, 8719932, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	h = e - 16
	Fn2376(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if c == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	x = m.G0
	d = x - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	if c != 0 {
		goto g
	}
c:
	m.G0 = d + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 32
	return
a:
	return
d:
	g = l0 + 16
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(e-12)))
	*(*int32)(unsafe.Add(a, _consts[35])) = t
	Fn2384(m, h, 8895340)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	Fn11878(m, i, 8895340, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+92))
	m.T0[z].(func(*base.Module, int32, int32, int32, int32))(m, c, 5, w, d+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2406(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, i, d, j, k, l, n, e, o, p, f, c, q, r int32
	var s int32
	var t float64
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if h != 6 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = Fn2414(m, d+16, int32(uint32(j)>>1), b+12, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	switch k {
	case 0:
		goto f
	default:
	case 4:
		goto g
	case 5:
		goto h
	}
i:
	if l0 != l1 {
		goto j
	}
	c = l1
a:
	Fn11805(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	m.G0 = b + 16
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if r == 4 {
		goto k
	}
l:
	return l1
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	goto i
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	f = 4
	goto c
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	c = l0
	goto a
e:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if i != 0 {
		goto d
	}
	c = l0
	goto a
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if n == 0 {
		c = l0
		goto a
	}
	goto d
h:
	t = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l1))) = t
	f = 5
	goto c
b:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_s(s)
	goto l
}
func Fn2549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.M
	var p, a, b, c, d, q, r, D, f, g, E, s, t, u, v, h int32
	var i, j, k, l, w, x, y, n, z, o, A, B, C int32
	if 0 <= l4 {
		goto c
	}
	p = l0 + l1
	if uint32(0-l4) < uint32(l3) {
		goto d
	}
	a = l0
	b = p + l4
e:
	if l3 == 1 {
		goto f
	}
	c = a
	d = b
g:
	if uint32(c) <= uint32(d) {
		goto h
	}
	return -1
a:
	return C
h:
	u = 0
	if u < l4 {
		goto i
	}
	v = u
j:
	h = d
	i = d + v - c
k:
	j = 0
	if l3 == j {
		o = j
		goto b
	}
	k = h
	l = l2
	w = l3
l:
	x = int32(*(*uint8)(unsafe.Add(e, uint32(k))))
	y = int32(*(*uint8)(unsafe.Add(e, uint32(l))))
	if x == y {
		goto m
	}
	o = x - y
b:
	if o == 0 {
		goto n
	}
	A = 1
	B = h - A
	if uint32(c) <= uint32(B) {
		h = B
		i = i - A
		goto k
	}
	C = -1
	goto a
f:
	if uint32(b) < uint32(a) {
		goto o
	}
	q = 0
	if q < l4 {
		goto p
	}
	r = q
q:
	D = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	f = b
	g = b + r - a
r:
	E = int32(*(*uint8)(unsafe.Add(e, uint32(f))))
	if D == E {
		goto s
	}
	s = 1
	t = f - s
	if uint32(a) <= uint32(t) {
		f = t
		g = g - s
		goto r
	}
	C = -1
	goto a
c:
	a = l0 + l4
	b = l0 + l1 - l3
	goto e
d:
	c = l0
	d = p - l3
	goto g
o:
	return -1
p:
	r = l4
	goto q
s:
	return g
i:
	v = l4
	goto j
m:
	n = 1
	z = w - n
	if z != 0 {
		k = k + n
		l = l + n
		w = z
		goto l
	}
	o = j
	goto b
n:
	return i
}
func Fn2611(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, v, g, w, h, x, e, f, i, y, j, k, z, l, n, o int32
	var p, A, B, c, d, q, r, C, s, D, t, E, u, F, G, H int32
	b = 0
	Fn2376(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != g {
		goto c
	}
	e = l0 + 48
	f = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if i == 8 {
		goto d
	}
	switch i - 1 {
	case 0:
		c = f
		d = b
		goto b
	default:
	case 5:
		goto e
	}
	j = 1
	k = Fn9547(m, e, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if k != 0 {
		c = f
		d = k
		goto b
	}
	l = 9
	n = e
	o = j
	p = 35
f:
	Fn9530(m, l, o, 0, p, n)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return
	}
a:
	return
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = q - 16
	Fn2376(m, r)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = q - 8
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if D == 0 {
		goto g
	}
	if c|d == 0 {
		goto h
	}
	u = Fn2564(m, c, d, r, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if u == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn22880(m, G, u)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
d:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	c = B
	d = b
	goto b
c:
	h = 1
	Fn9529(m, h, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = g
	n = b
	o = b
	p = 0
	goto f
e:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	c = f
	d = y
	goto b
g:
	t = 0
	Fn11878(m, t, 8622578, t)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
}
func Fn2619(m *base.Module, l0 int32, l1 int32) {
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
	Fn2376(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 27
	if o == 8 {
		goto c
	}
	e = 0
d:
	q = Fn9566(m, n, e, 9289259, b)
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
	Fn2376(m, f-16)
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
	Fn22898(m, c, h)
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
	Fn11878(m, g, 8622578, g)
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
	Fn9538(m, i, 8890048, 0)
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
func Fn2636(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, l, b, n, o, p, e, f, q, r, s, t, g, u, v, h int32
	var w, x, i, y, c, j, z, A, B, C, D, E, k int32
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
	e = *(*int32)(unsafe.Add(a, _consts[36]))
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
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	g = t - 8
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if u == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn2376(m, i-16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(i-8)))
	if c == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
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
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if v == 8 {
		goto i
	}
	h = 2
j:
	Fn9541(m, 0, h, 8895051, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
i:
	h = 1
	goto j
f:
	j = 0
	Fn11878(m, j, 8622578, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	k = 3
	goto h
}
func Fn2729(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, u, b, e, f, v, g, w, h, x, d, y, z, i, A, B int32
	var j, k, l, n, C, o, D, p, q, E, r, s, F, G, H, t int32
	var I, J int32
	c = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn2376(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if w != g {
		goto d
	}
	d = l1 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if y == 4 {
		goto e
	}
	i = 1
	A = Fn9553(m, d, b+12, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto b
	}
	j = d
	k = i
	l = 9
f:
	n = 0
	Fn9530(m, l, k, n, n, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
a:
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn2376(m, o-40)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(o-32)))
	if p == 0 {
		goto g
	}
	r = 1
	s = p + e>>(uint(r)%32)
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e&r != 0 {
		goto h
	}
	t = f
i:
	I = m.T0[t].(func(*base.Module, int32, int32) int32)(m, s, F)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = I
	goto c
d:
	h = 1
	Fn9529(m, h, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = c
	k = c
	l = g
	goto f
e:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	goto b
g:
	q = 0
	Fn11878(m, q, 8586591, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
h:
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	H = *(*int32)(unsafe.Add(a, uint32(G+f)))
	t = H
	goto i
}
func Fn2742(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, d, h, q, e, i, r, s, t, u, v, f int32
	var w, x, c, y, j, g, z, k int32
	l = m.G0
	b = l - 16
	m.G0 = b
	Fn2376(m, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = d - 40
	Fn2376(m, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d-32)))
	if e == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+100))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, e, b+12)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 2147483647 <= uint32(f) {
		goto e
	}
	c = Fn9490(m, f&2147483640+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	j = c + 16
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(g+j))) = uint8(z)
	k = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
b:
	m.G0 = b + 16
	return
a:
	return
c:
	Fn9528(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
d:
	i = 0
	Fn11878(m, i, 8586591, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
e:
	w = *(*int32)(unsafe.Add(a, uint32(d-36)))
	Fn2382(m, h, w, 8844993)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 2
	goto h
f:
	base.MemoryCopy(m, j, u, g)
	goto g
}
func Fn3077(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, i, j, d, k, l, f, n, g, o, e, h, p, q, r, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if uint32(c) < uint32(i) {
		b = l1
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = j + c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	k = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if d == k {
		goto d
	}
e:
	switch d - 2 {
	case 0, 21:
		goto f
	default:
		b = l1
	case 19:
		e = 22
		goto b
	case 20, 22, 24:
		goto g
	case 23:
		goto h
	case 25:
		goto c
	}
a:
	return b
c:
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+49)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2145
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = c
	b = l0 + 48
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if l == 0 {
		goto c
	}
	goto e
b:
	h = Fn3016(m, l0, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto i
	}
	if h != 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = q + 1
	return l1
f:
	e = 24
	goto b
g:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if f == 0 {
		b = l1
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	g = n - 4
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if o != d {
		b = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = f - 1
	return l1
h:
	e = 26
	goto b
i:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = h
	return 0
}
func Fn3201(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, o, j, d, e, f, k, b, l, n, g, h, c int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = j + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	e = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	f = base.I32_extend8_s(e)
	if 0 <= f {
		goto e
	}
	if uint32((f+1)&255) < 130 {
		c = 2097151
		goto a
	}
	if l2 != d {
		k = f
		b = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = e
	c = 3145727
a:
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	n = l - 65
	if 189 < uint32(n) {
		goto c
	}
	g = k&255*190 + n - 24510
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	if 23749 < uint32(g) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	if h != 2097151 {
		c = h
		goto a
	}
c:
	if base.I32_extend8_s(l) < 0 {
		c = 2097151
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 2097151
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = i
	b = o
	goto b
e:
	return e
}
func Fn3276(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, c, k, l, d, n, o, i, p, e, j, q, r, s int32
	var t, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(g) < uint32(l2) {
		goto b
	}
c:
	return 0
b:
	h = g
d:
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(b) <= 127 {
		goto e
	}
	if b&-128 == 63360 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(p) < uint32(e+j) {
		goto h
	}
	if e != 0 {
		goto i
	}
j:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r + s
a:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = t + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if uint32(f) < uint32(l2) {
		h = f
		goto d
	}
	goto c
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != k {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 1
		l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*uint8)(unsafe.Add(a, uint32(l+c))) = uint8(b)
		goto a
	}
	return 15
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != n {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 1
		o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*uint8)(unsafe.Add(a, uint32(o+d))) = uint8(b)
		goto a
	}
	return 15
g:
	return 1
h:
	return 15
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, q+j, i, e)
	goto j
}
func Fn3453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	B = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[20]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[20]))))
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
	Fn3119(m, E, l1, 18)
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
	L = int32(*(*uint16)(unsafe.Add(a, _consts[38])))
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(L)
	N = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = g + 6
	O = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, O, l1, 4)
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
	f = Fn3535(m, o, A)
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
func Fn3603(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, b, f, k, g, l, d, c, n, o, h, p int32
	var i int64
	e = *(*int32)(unsafe.Add(a, _consts[40]))
	if e != 0 {
		goto d
	}
e:
	i = 0
	*(*int64)(unsafe.Add(a, _consts[41])) = i
	*(*int64)(unsafe.Add(a, _consts[42])) = i
	*(*int32)(unsafe.Add(a, _consts[43])) = 0
	b = *(*int32)(unsafe.Add(a, _consts[44]))
	if b != 0 {
		goto f
	}
g:
	d = 0
	*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(d)
	*(*uint16)(unsafe.Add(a, _consts[46])) = uint16(d)
	*(*int32)(unsafe.Add(a, _consts[47])) = d
	*(*uint8)(unsafe.Add(a, _consts[48])) = uint8(d)
	c = *(*int32)(unsafe.Add(a, _consts[49]))
	if c != 0 {
		goto h
	}
i:
	return 0
d:
	Fn9443(m, e)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*(*int64)(unsafe.Add(a, _consts[40])) = 0
		goto e
	}
b:
	return 0
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f&64 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	g = k - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto a
	}
	if f&128 != 0 {
		goto j
	}
	Fn9443(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, _consts[44])) = 0
	goto g
j:
	Fn28045(m, b)
	a = m.M
	goto a
h:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	h = o - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	Fn11322(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[49])) = 0
	goto i
}
func Fn3945(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, b, B, c int32
	d = 22738924
	e = *(*int32)(unsafe.Add(a, _consts[50]))
	if l0 == e {
		b = d
		goto a
	}
	f = 22738812
	g = *(*int32)(unsafe.Add(a, _consts[51]))
	if l0 == g {
		b = f
		goto a
	}
	h = 22738840
	i = *(*int32)(unsafe.Add(a, _consts[52]))
	if l0 == i {
		b = h
		goto a
	}
	j = 22738952
	k = *(*int32)(unsafe.Add(a, _consts[53]))
	if l0 == k {
		b = j
		goto a
	}
	l = 22738980
	n = *(*int32)(unsafe.Add(a, _consts[54]))
	if l0 == n {
		b = l
		goto a
	}
	o = 22738784
	p = *(*int32)(unsafe.Add(a, _consts[55]))
	if l0 == p {
		b = o
		goto a
	}
	q = 22738756
	r = *(*int32)(unsafe.Add(a, _consts[56]))
	if l0 == r {
		b = q
		goto a
	}
	s = 22738896
	t = *(*int32)(unsafe.Add(a, _consts[57]))
	if l0 == t {
		b = s
		goto a
	}
	u = 22739064
	v = *(*int32)(unsafe.Add(a, _consts[58]))
	if l0 == v {
		b = u
		goto a
	}
	w = 22739008
	x = *(*int32)(unsafe.Add(a, _consts[59]))
	if l0 == x {
		b = w
		goto a
	}
	y = 22739036
	z = *(*int32)(unsafe.Add(a, _consts[60]))
	if l0 == z {
		b = y
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[61]))
	if A != l0 {
		c = 9357320
		goto b
	}
	b = 22738868
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = B
b:
	return c
}
func Fn4047(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, i, j, k, f, l, n, o, d, e, p, q, r, s, t int32
	var u, v, w, g, x, y, z, h, A, B, C int32
	c = m.G0
	b = c + -64
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if j == 8 {
		goto c
	}
	f = 0
d:
	l = Fn9566(m, i, f, 9069318, c+-16)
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
	Fn11878(m, 0, 8916315, b)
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
	Fn11878(m, 0, 8895217, c+-48)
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
	Fn11878(m, 0, 8895217, c+-32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4285(m *base.Module, l0 int32) {
	a := m.M
	var i, s, b, j, t, g, u, v, w, k, l, x, n, y, c, o int32
	var z, p, d, e, A, B, C, D, h, f, E, F, G, q, r int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if i != 0 {
		goto f
	}
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if x == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if n == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = y
	o = n * 24
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if z == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		h = d
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if A&16 != 0 {
		h = d
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+84))
	Fn4236(m, B, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+36))
	h = D
d:
	f = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if f == 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if E&16 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+84))
	Fn4236(m, F, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
a:
	q = 24
	r = o - q
	if r != 0 {
		c = c + q
		o = r
		goto h
	}
c:
	return
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	b = s
	j = i * 24
i:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if t == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if u&16 != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+84))
	Fn4236(m, v, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
e:
	k = 24
	l = j - k
	if l != 0 {
		b = b + k
		j = l
		goto i
	}
	goto g
b:
	return
}
func Fn4295(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, r, s, d, j, e, c, t, k, l, n, u, v, w, b, x int32
	var y, z, f, o, A, g, p, h, B, C, q, D, E int32
	_, _ = x, y
	i = *(*int32)(unsafe.Add(a, _consts[63]))
	if i != 0 {
		goto d
	}
e:
	Fn11320(m, 25546112)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	g = *(*int32)(unsafe.Add(a, _consts[64]))
	if g == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[64])) = D
	Fn9443(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto f
d:
	r = *(*int32)(unsafe.Add(a, _consts[65]))
	s = *(*int32)(unsafe.Add(a, _consts[66]))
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
	x = Fn12088(m, b+140)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 134217732
	y = Fn12087(m, l, b+136, b)
	a = m.M
	m.G0 = b + 272
	z = *(*int32)(unsafe.Add(a, _consts[65]))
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
	p = *(*int32)(unsafe.Add(a, _consts[67]))
	if p != 0 {
		goto m
	}
c:
	return 0
m:
	h = p
n:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, _consts[67])) = B
	Fn9443(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[67]))
	if q != 0 {
		h = q
		goto n
	}
	goto c
	goto c
}
func Fn4325(m *base.Module, l0 int32) {
	a := m.M
	var e, u, b, i, v, w, x, j, y, c, d, k, l, z, A, B int32
	var C, D, E, n, f, g, o, p, q, h, r, F, s, t, G, H int32
	_ = C
	e = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	i = Fn9499(m, 9357320)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn7601(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8930257
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8447099
	Fn7603(m, 2, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[68]))
	if j != 0 {
		goto b
	}
	q = i
	h = e
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8516169
	if h != 0 {
		goto d
	}
	r = 9357320
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	Fn7603(m, 2, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if s != 0 {
		goto f
	}
	t = q
g:
	Fn9443(m, t)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn7604(m)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		m.G0 = b + 48
		return
	}
a:
	return
b:
	y = *(*int32)(unsafe.Add(a, _consts[69]))
	c = y
	d = i
	k = e
	l = j * 24
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if z != 0 {
		goto i
	}
	f = d
	g = k
j:
	o = 24
	p = l - o
	if p != 0 {
		c = c + o
		d = f
		k = g
		l = p
		goto h
	}
	q = f
	h = g
	goto c
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	C = Fn11852(m, b+44, 0, 8579423, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	f = n
	g = n
	goto j
d:
	r = h + 2
	goto e
f:
	t = s
	goto g
}
func Fn4488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, b, e, i, j, k, l, n, o, p, q, f, r, s, t int32
	var u, g, v, c int32
	d = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l1 - 1 {
	case 0:
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		c = d
		goto a
	case 19:
		goto e
	default:
	}
	switch l1 - 1000 {
	case 0:
		goto f
	default:
		c = d
	case 2:
		goto g
	}
a:
	m.G0 = b + 16
	return c
c:
	c = 1
	goto a
g:
	t = Fn4343(m, b+8, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = g
	goto c
d:
	p = Fn4344(m, b+15, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 0
	f = 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	s = r ^ f
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(s)
	c = f
	goto a
f:
	l = Fn4344(m, b+15, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		c = d
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	*(*uint8)(unsafe.Add(a, uint32(e)+33)) = uint8(o)
	goto c
e:
	i = Fn4344(m, b+15, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == 0 {
		c = d
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(k)
	goto c
b:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn11882(m, 8959709, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	c = d
	goto a
}
func Fn4531(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	o = Fn28022(m, i)
	a = m.M
	if o != h {
		goto c
	}
	g = Fn9493(m, 2, h, 3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	w = Fn19949(m, v<<1+3, g, 9266917, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = Fn28022(m, g)
	a = m.M
	c = Fn9490(m, b&-8+24)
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
	Fn9443(m, g)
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
	Fn8929(m, k, 2, 8540642, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = e
	goto b
f:
	q = *(*int32)(unsafe.Add(a, _consts[70]))
	j = 0
	r = Fn10008(m, q, j, 8540642, j)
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
func Fn4988(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, s, b, t, g, u, c, v, w, h, x, y, d, z, i, j int32
	var A, B, k, l, n, o, p, q, C, D, e, r, E, F, G, H int32
	f = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 2 {
		goto d
	}
	c = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 4 {
		goto e
	}
	h = 1
	x = Fn9553(m, c, b+12, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		k = c
		l = h
		goto f
	}
g:
	d = l0 - -64
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if z == 4 {
		goto h
	}
	j = 2
	A = Fn9553(m, d, b+8, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto i
	}
	k = d
	l = j
f:
	n = k
	o = l
	p = 9
j:
	q = 0
	Fn9530(m, p, o, q, q, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e < r {
		goto k
	}
	F = Fn4942(m, r, e, b+4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	goto b
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = D
	goto c
d:
	g = 2
	Fn9529(m, g, g)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		n = f
		o = f
		p = 1
		goto j
	}
a:
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	goto g
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	e = i
	goto c
k:
	Fn9538(m, 1, 9229005, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5251(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, f, b, n, o, p, g, q, r, h, s, t, e, u, v, w int32
	var i, c, d, x, j, y, k int32
	l = m.G0
	f = 16
	b = l - f
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[71]))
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
	u = Fn5550(m, e)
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
	d = Fn9490(m, c&-8+24)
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
func Fn5321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, s, b, t, f, u, d, v, w, g, x, y, e, z, h, i int32
	var A, B, j, k, l, n, o, p, C, D, q, E, F, G, r int32
	c = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 2 {
		goto c
	}
	d = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 4 {
		goto d
	}
	g = 1
	x = Fn9553(m, d, b+12, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		j = d
		k = g
		goto e
	}
f:
	e = l0 - -64
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if z == 4 {
		goto g
	}
	i = 2
	A = Fn9553(m, e, b+8, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto h
	}
	j = e
	k = i
e:
	l = j
	n = k
	o = 9
i:
	p = 0
	Fn9530(m, o, n, p, p, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	r = -1
j:
	m.G0 = b + 16
	return r
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	F = Fn5476(m, l1, 0, l3, l2, 8713330, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = F
	r = 0
	goto j
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = D
	goto b
c:
	f = 2
	Fn9529(m, f, f)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		l = c
		n = c
		o = 1
		goto i
	}
a:
	return 0
d:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	goto f
g:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	q = h
	goto b
}
func Fn5497(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, c, r, i, s, k, z, e, A, t, B, l, C, D, f, E int32
	var F, b, G, u, v, H, d, n, I, J, o, K, L, N, O, P int32
	var Q, R, w, j, p, S, g, T, x, U, q, V, W, h int32
	var X float64
	y = m.G0
	c = y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	r = 9352412
	i = c + 12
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
c:
	if f != 0 {
		goto f
	}
g:
	m.G0 = c + 16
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
	goto c
h:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	f = t
	goto c
i:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(i))) = l + 1
	f = e
	goto c
f:
	E = Fn11261(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	b = f
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if G == 35 {
		goto b
	}
	u = 58
	v = Fn28014(m, b, u)
	a = m.M
	H = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if H == u {
		goto k
	}
	d = 0
l:
	if d != 0 {
		goto m
	}
	Fn9597(m, l1, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	w = 9352412
	j = c + 12
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	if p != 0 {
		goto n
	}
	h = 0
d:
	if h != 0 {
		b = h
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
	I = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if 57 < I {
		goto o
	}
	J = Fn28022(m, n)
	a = m.M
	o = 0
	K = Fn11638(m, n, J, c+8, c, o, o, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	switch K - 4 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
o:
	Fn9582(m, l1, b, d-b, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
q:
	X = *(*float64)(unsafe.Add(a, uint32(c)))
	Fn9580(m, l1, b, d-b, X)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
p:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn9577(m, l1, b, d-b, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
n:
	S = Fn28029(m, p, w)
	a = m.M
	g = S + p
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if T == 0 {
		goto r
	}
	U = Fn28017(m, g, w)
	a = m.M
	q = U + g
	V = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if V != 0 {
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
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(j))) = q + 1
	h = g
	goto d
}
func Fn5535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, h, i, d, j, k, l, n, o, p, q, e, r, f, s int32
	var t, u, v, w, x, y, z, A, c int32
	var B int64
	_ = z
	g = m.G0
	b = g - 32
	m.G0 = b
	h = Fn5461(m, l2, b+12)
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
	Fn9593(m, l3, 0)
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
	l = Fn11264(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	o = Fn5534(m, l2, b+16, base.I64_extend_i32_u(d))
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
	z = Fn11309(m, y, b+16)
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
	Fn11804(m, s)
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
	Fn9593(m, l3, 0)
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
func Fn5557(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, d, n, o, p, q, b, e, r, s, f, c, t, g, h, i int32
	var u, j, v, k, w int32
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l == 6 {
		goto d
	}
	p = Fn11655(m, l1)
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
	c = Fn9490(m, f&-8+24)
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
	Fn9443(m, b)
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
	Fn28045(m, b)
	a = m.M
	return c
}
func Fn5976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, e, i, j, k, l, n, o, f, p, c, q, d, r, g int32
	var s, t, u, v, w int32
	var x int64
	_ = v
	h = m.G0
	b = h - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[72])))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+158)))
	*(*uint8)(unsafe.Add(a, uint32(e)+158)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[73])))
	l = Fn5510(m, e, b, k, l3)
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
	u = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[74])))
	v = Fn11308(m, u, b)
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
	Fn9593(m, l2+81952, 0)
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
	Fn11805(m, b)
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
func Fn6079(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, d, e, r, s, f, t, u, v, g, h, i int32
	var c, j, w, x, y, z, k int32
	var l, A int64
	_ = y
	n = m.G0
	b = n - 32
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(q-16)))
	if d == 0 {
		goto d
	}
	u = Fn11261(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto b
	}
	i = g + 4
	c = i
e:
	l = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	j = base.I32_wrap_i64(int64(uint64(l) >> 32))
	if j&2097152 != 0 {
		goto f
	}
g:
	A = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn6059(m, b, b+16, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = Fn11308(m, x, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = c + 8
	if uint32(k) < uint32(i+h<<3) {
		c = k
		goto e
	}
b:
	m.G0 = b + 32
	return
c:
	Fn9528(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[75]))
	if e != 0 {
		goto h
	}
i:
	f = 0
	Fn11878(m, f, 8491231, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
h:
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s = *(*int32)(unsafe.Add(a, _consts[76]))
	if r == s {
		goto b
	}
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j & -2097153
	goto g
}
func Fn6176(m *base.Module, l0 int32, l1 int32) {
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
	l = *(*int32)(unsafe.Add(a, _consts[75]))
	if l != 0 {
		goto n
	}
o:
	n = 0
	Fn11878(m, n, 8491231, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
n:
	D = *(*int32)(unsafe.Add(a, uint32(l)+16))
	E = *(*int32)(unsafe.Add(a, _consts[76]))
	if D == E {
		goto b
	}
	goto o
a:
	return
e:
	Fn9530(m, z, B, y, 0, A)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
g:
	p = 1
	Fn9529(m, p, p)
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
	O = Fn11500(m, c)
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
	T = Fn11333(m, 25638692, S)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	g = V
	goto m
}
func Fn6248(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, g, q, h, e, r, s, f, t, u, v, w int32
	var i, j, c, d, x, k, y int32
	_ = v
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	o = Fn9565(m, n, 9053415, b+16)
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
	h = 25641804
c:
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	if e == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = Fn28015(m, r, q+16)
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
	c = Fn28022(m, j)
	a = m.M
	d = Fn9490(m, c&-8+24)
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
	u = *(*int32)(unsafe.Add(a, _consts[76]))
	v = Fn10008(m, u, 0, 8440722, b)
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
func Fn6257(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, b, N, O, v, P, Q, R, S, T, U, V, W, h, c, w int32
	var p, i, x, q, y, X, j, f, z, k, A, B, C, r, D, d int32
	var s, l, E, t, F, Y, n, g, G, o, H, I, J, u, K, e int32
	var Z, aa, ab int32
	var ac, ad int64
	_ = R
	L = m.G0
	b = L - 112
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v-24))))
	if P != 10 {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if T == 0 {
		goto e
	}
f:
	h = b + 20
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 3285377520
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(h))) = -1167088121787636991
	c = b + 20
	w = 32
	p = v - w
	i = 4
	x = 0
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	y = q + w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = X + base.B2i32(uint32(y) < uint32(q)) + x
	j = int32(uint32(q)>>3) & 63
	f = 64 - j
	if uint32(f) <= uint32(i) {
		goto g
	}
	C = j
	r = x
h:
	D = i - r
	if D != 0 {
		goto i
	}
j:
	d = b + 20
	s = 25551385
	l = 16
	E = 0
	t = *(*int32)(unsafe.Add(a, uint32(d)+20))
	F = t + 128
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = F
	Y = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y + base.B2i32(uint32(F) < uint32(t)) + E
	n = int32(uint32(t)>>3) & 63
	g = 64 - n
	if uint32(g) <= uint32(l) {
		goto k
	}
	J = n
	u = E
l:
	K = l - u
	if K != 0 {
		goto m
	}
n:
	Fn7777(m, b, b+20)
	a = m.M
	e = Fn9466(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	ac = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ad
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ab
b:
	m.G0 = b + 112
	return
c:
	Fn9528(m)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		goto b
	}
a:
	return
d:
	Q = *(*int32)(unsafe.Add(a, _consts[76]))
	R = Fn9987(m, Q, 8492069, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
e:
	U = Fn4941(m, 25551385, 16, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == -1 {
		goto b
	}
	W = 1
	*(*uint8)(unsafe.Add(a, _consts[77])) = uint8(W)
	goto f
g:
	z = b + 48
	if f != 0 {
		goto o
	}
p:
	Fn7776(m, c, z)
	a = m.M
	if uint32(j^127) < uint32(i) {
		goto q
	}
	B = f
r:
	C = 0
	r = B
	goto h
o:
	base.MemoryCopy(m, z+j, p, f)
	goto p
q:
	k = f
s:
	Fn7776(m, c, p+k)
	a = m.M
	A = k - -64
	if uint32(k+127) < uint32(i) {
		k = A
		goto s
	}
	B = A
	goto r
i:
	base.MemoryCopy(m, c+C+28, p+r, D)
	goto j
k:
	G = b + 48
	if g != 0 {
		goto t
	}
u:
	Fn7776(m, d, G)
	a = m.M
	if uint32(n^127) < uint32(l) {
		goto v
	}
	I = g
w:
	J = 0
	u = I
	goto l
t:
	base.MemoryCopy(m, G+n, s, g)
	goto u
v:
	o = g
x:
	Fn7776(m, d, s+o)
	a = m.M
	H = o - -64
	if uint32(o+127) < uint32(l) {
		o = H
		goto x
	}
	I = H
	goto w
m:
	base.MemoryCopy(m, d+J+28, s+u, K)
	goto n
}
func Fn6308(m *base.Module) int32 {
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
	k = *(*int32)(unsafe.Add(a, _consts[78]))
	if k != 2 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, _consts[79]))
	if f == 0 {
		d = c
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[80]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+20))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, 25551652, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != -1 {
		d = c
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[75]))
	if r == 0 {
		goto f
	}
c:
	d = -1
b:
	Fn6309(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = 0
	*(*uint16)(unsafe.Add(a, _consts[81])) = uint16(b)
	*(*int32)(unsafe.Add(a, _consts[79])) = b
	*(*uint16)(unsafe.Add(a, _consts[82])) = uint16(b)
	*(*int64)(unsafe.Add(a, _consts[83])) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[84])) = b
	u = 1
	*(*uint8)(unsafe.Add(a, _consts[85])) = uint8(u)
	*(*uint8)(unsafe.Add(a, _consts[86])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[87])) = b
	*(*int64)(unsafe.Add(a, _consts[88])) = 0
	v = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[90])) = v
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
	Fn8929(m, e, 2, 8666422, e)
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
	Fn8929(m, g, 2, 8925444, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	j = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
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
	l = *(*int32)(unsafe.Add(a, _consts[78]))
	if l == 2 {
		goto f
	}
	if l5 == 8 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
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
	if d != 32 {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		goto e
	}
	if uint32(d-257) < 4294967061 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if s == 0 {
		goto i
	}
e:
	h = 0
	Fn8929(m, h, 2, 9173415, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = -1
	goto b
g:
	Fn8929(m, 8660018, 8192, 8912429, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, _consts[93])) = d
	c = 0
	goto b
}
func Fn6416(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, b, r, s, t, u, d, v, f, g, w, h, i, j, x int32
	var k, l, c, y, n, e, o, z, A, B, C, D, E int32
	p = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(p)
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 14
	t = Fn9565(m, s, 8994728, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	if v == 1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(d-72)))
	if h != 0 {
		goto f
	}
g:
	j = 0
	Fn11878(m, j, 8895068, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	z = *(*int32)(unsafe.Add(a, uint32(d-68)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+24)))
	B = Fn11261(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	Fn6417(m, o, D, base.B2i32(A == 2), l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l == 0 {
		goto d
	}
	c = l
j:
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y == 1 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if n != 0 {
		c = n
		goto j
	}
d:
	e = 0
l:
	if e != 0 {
		o = e
		goto c
	}
	goto h
e:
	f = *(*int32)(unsafe.Add(a, uint32(d-68)))
	if f != 0 {
		goto i
	}
	g = 0
	Fn11878(m, g, 8895068, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i != 0 {
		o = i
		goto c
	}
	goto g
k:
	e = c
	goto l
}
func Fn6590(m *base.Module, l0 int32, l1 int32) {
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
	u = Fn9565(m, t, 8533332, b)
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
	d = Fn9490(m, h&2147483640+24)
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
	Fn2148(m, c)
	a = m.M
	E = 7936
	*(*uint16)(unsafe.Add(a, uint32(c)+228)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = e
	if i != 0 {
		goto e
	}
f:
	G = Fn27537(m, c, l, B)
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
	w = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn6481(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
d:
	y = *(*int32)(unsafe.Add(a, _consts[94]))
	Fn9541(m, y, 1, 9213396, 0)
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
	Fn27436(m, c, C+f, k, g)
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
	Fn27435(m, c)
	a = m.M
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = n
	k = n
	goto i
j:
	g = o
	goto k
}
func Fn6664(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, v, w, h, i, j, k, l, n, o, e, x, p, y, z, b int32
	var q, c, r, A, f, s, B, C, D, E, d, t, F, u int32
	g = 0
	v = Fn6640(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h&33554432 != 0 {
		goto d
	}
	n = l0
	o = h
e:
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	if o&16777216 == 0 {
		goto f
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if p == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b = z
	q = p
	c = g
	r = g
i:
	if y&4 != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = A
	s = b + 24
k:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch B {
	case 0:
		d = c
		goto a
	default:
	case 12:
		goto l
	}
b:
	d = c + 1
a:
	t = q - 1
	if t != 0 {
		b = s
		q = t
		c = d
		r = f
		goto i
	}
	u = d
m:
	return u
c:
	return 0
d:
	i = l0
n:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = j - 56
	l = *(*int32)(unsafe.Add(a, uint32(j-32)))
	if l&33554432 != 0 {
		i = k
		goto n
	}
	n = k
	o = l
	goto e
o:
	F = *(*int32)(unsafe.Add(a, uint32(e)+24))
	u = F
	goto m
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if x != 8 {
		goto o
	}
	goto g
h:
	return 0
j:
	f = r
	s = b + 16
	goto k
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if D == 0 {
		d = c
		goto a
	}
	if f == 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if E == 0 {
		d = c
		goto a
	}
	goto b
	goto b
}
func Fn6750(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, k, l, b, n, o, p, q, r, f, g, h, s, t, d int32
	var e, u, i, v int32
	j = m.G0
	c = j - 4096
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(b-4148)))
	if n != 1 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b-4152)))
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b-4104))))
	if p == 0 {
		goto a
	}
	q = Fn6726(m, b-4168)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == -1 {
		goto c
	}
a:
	f = *(*int32)(unsafe.Add(a, uint32(b-4156)))
	if f == 0 {
		goto f
	}
	h = f
g:
	s = Fn11816(m, h+16, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		goto d
	}
	d = Fn28022(m, c)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	i = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(d+i))) = uint8(v)
c:
	m.G0 = c + 4096
	return
e:
	Fn9528(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
b:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
f:
	g = *(*int32)(unsafe.Add(a, uint32(b-4152)))
	if g == 0 {
		goto d
	}
	h = g
	goto g
h:
	base.MemoryCopy(m, i, c, d)
	goto i
}
func Fn6796(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn9246(m, w)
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
	k = *(*int32)(unsafe.Add(a, uint32(i&255<<2)+uint32(_consts[95])))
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
	Fn9528(m)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return
	}
a:
	return
d:
	e = 0
	Fn11878(m, e, 8895340, e)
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
	Fn9443(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto f
g:
	Fn11805(m, b-4112)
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
func Fn6844(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn11261(m)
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
	r = Fn11308(m, g, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	v = Fn11264(m, u)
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
	D = Fn11308(m, C, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn11544(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn11351(m, F, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = Fn11308(m, J, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	m.G0 = b + 16
	return
b:
	Fn9528(m)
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
	y = Fn11308(m, x, h)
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
func Fn7175(m *base.Module, l0 int32, l1 int32) {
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
	Fn9530(m, Z, aa, 0, ab, Y)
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
	w = *(*int32)(unsafe.Add(a, _consts[96]))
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
	Fn8929(m, 0, 8192, 8910782, p)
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
	Fn9529(m, W, W)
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
	ah = 8676233
F:
	aj = ah
	goto t
q:
	aK = *(*int32)(unsafe.Add(a, _consts[97]))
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
func Fn7196(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, q, c, j, r, k, s, l, t, u, b, n, o, p, v, d int32
	var w, x, y, z, A, B, e, f, g, h, C, D, E, F int32
	var G int64
	i = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	j = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != j {
		goto d
	}
	l = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 10 {
		goto e
	}
	b = l
f:
	n = 1
	o = 6
	p = 9
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if v != 7 {
		e = o
		f = b
		g = p
		h = n
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(w) < 2 {
		goto b
	}
	x = Fn11286(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if z&64 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A - 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if B == 7 {
		goto b
	}
	e = o
	f = b
	g = p
	h = n
c:
	Fn9530(m, g, h, 0, e, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 22790000
	D = Fn4977(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	G = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = G
	Fn7195(m, c, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto g
d:
	k = 1
	Fn9529(m, k, k)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		e = 0
		f = i
		g = j
		h = i
		goto c
	}
a:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	b = u + 8
	goto f
}
func Fn7212(m *base.Module, l0 int32, l1 int32) {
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
	Fn9530(m, l, n, 0, j, k)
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
	Fn9529(m, g, g)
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
func Fn7602(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, i, b, j, k, l, d, g, e, n, c, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, h, D, E, F int32
	_, _, _, _, _, _, _, _ = k, p, s, u, x, z, B, E
	f = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[98]))
	if j == f {
		goto d
	}
e:
	if 0 < l0 {
		goto f
	}
g:
	D = *(*int32)(unsafe.Add(a, _consts[98]))
	if D == 0 {
		goto h
	}
b:
	m.G0 = b + 16
	return
d:
	k = Fn8990(m, 9156373, 14)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto e
	}
a:
	return
f:
	d = f
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 4
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e != 0 {
		goto j
	}
k:
	c = 9300121
l:
	o = *(*int32)(unsafe.Add(a, _consts[98]))
	if o == 0 {
		goto m
	}
	w = Fn28022(m, c)
	a = m.M
	x = Fn8990(m, c, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d < l0-1 {
		goto n
	}
	B = Fn8990(m, 9356698, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	h = d + 1
	if l0 != h {
		d = h
		goto i
	}
	goto g
j:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if n != 0 {
		c = e
		goto l
	}
	goto k
m:
	p = Fn8990(m, 9140912, 4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn28022(m, c)
	a = m.M
	s = Fn8990(m, c, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn8990(m, 9140917, 5)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
n:
	z = Fn8990(m, 9296730, 4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
h:
	E = Fn8990(m, 9330313, 6)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7679(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, f, q, g, r, h, c, s, i, t, u, j, k, l, n int32
	var v, w, d, x, e, o int32
	var y float64
	p = m.G0
	b = p - 16
	m.G0 = b
	f = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != f {
		goto d
	}
	c = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s&254 == 4 {
		goto e
	}
	i = 1
	t = Fn9557(m, c, b+12, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t != 0 {
		goto f
	}
	j = i
	k = c
	l = 9
	n = 22
g:
	Fn9530(m, l, j, 0, n, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if x == 4 {
		goto h
	}
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_abs(y)
	goto a
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = w
	goto c
d:
	g = 1
	Fn9529(m, g, g)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		h = 0
		j = h
		k = 0
		l = f
		n = h
		goto g
	}
b:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = c
	goto c
h:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != -2147483648 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		o = e >> 31
		*(*int32)(unsafe.Add(a, uint32(l1))) = e ^ o - o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4746794007248502784
	goto a
}
func Fn7753(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, E, j, r, s, F, k, d, b, G, t, u, H, v, I, J int32
	var l, n, K, w, o, x, g, h, L, y, N, O, z, p, A, q int32
	var e, P, Q, f, B, R, C, S, D, T, U, c int32
	_, _ = H, I
	i = 0
	if l0 == i {
		c = l1
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(E) < 3 {
		c = l1
		goto a
	}
	j = l0 + 17
	r = 36
	s = Fn28014(m, j, r)
	a = m.M
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if F == r {
		goto i
	}
	k = 0
j:
	if k == 0 {
		c = l1
		goto a
	}
	d = k - j
	b = Fn9490(m, d&-8+24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	t = b + 16
	if d != 0 {
		goto k
	}
l:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(d+t))) = uint8(u)
	H = 25564048
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v == u {
		goto m
	}
	l = v
n:
	n = *(*int32)(unsafe.Add(a, _consts[99]))
	K = *(*int32)(unsafe.Add(a, _consts[100]))
	w = *(*int32)(unsafe.Add(a, uint32(n+(K|l)<<2)))
	if w == -1 {
		goto o
	}
	o = w + n
	x = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if x == b {
		q = o
		goto e
	}
	g = o
	h = x
p:
	L = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if L != l {
		goto c
	}
	if h == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if y != N {
		goto c
	}
	O = Fn28009(m, h+16, b+16, y)
	a = m.M
	if O == 0 {
		q = g
		goto e
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if z == -1 {
		goto q
	}
	p = z + n
	A = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if A != b {
		g = p
		h = A
		goto p
	}
	q = p
e:
	e = q
f:
	if e == 0 {
		f = i
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if P != 13 {
		f = i
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	f = Q
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if B&64 != 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	C = R - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto d
	}
	if B&128 != 0 {
		goto r
	}
	Fn9443(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
d:
	if f == 0 {
		c = l1
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if D != 0 {
		goto s
	}
h:
	c = f
a:
	return c
i:
	k = s
	goto j
b:
	return 0
k:
	base.MemoryCopy(m, t, j, d)
	goto l
m:
	I = Fn11774(m, b)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = J
	goto n
o:
	e = 0
	goto f
q:
	e = 0
	goto f
r:
	Fn28045(m, b)
	a = m.M
	goto d
s:
	T = m.T0[D].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T == 0 {
		c = l1
		goto a
	}
	goto h
	goto h
}
func Fn7807(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, e, r, f, s, g, h, i, t, j, k, l, n, u, c int32
	var v, w, x, y, d, z, A, B, C, o, D, p, E, F int32
	q = m.G0
	b = q - 16
	m.G0 = b
	e = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != e {
		goto d
	}
	h = l0 + 48
	i = 9
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == i {
		goto e
	}
	j = 14
	k = i
	l = h
	n = 1
f:
	Fn9530(m, k, n, 0, j, l)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
e:
	c = Fn7799(m, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	x = Fn11261(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z != 6337 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn9634(m, A, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn9584(m, l1, 8664846, 12, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	o = c + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if D != 0 {
		goto h
	}
i:
	Fn9584(m, l1, 8524441, 7, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
d:
	f = 1
	Fn9529(m, f, f)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		g = 0
		j = g
		k = e
		l = 0
		n = g
		goto f
	}
a:
	return
g:
	Fn9537(m, 1, 8433668, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
	goto i
}
func Fn7810(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, u, v, w, n, f, o, p, x, g, q, r, s, t, h int32
	var i, j, k, y, z, b, c, A, B, C, D, E, l, F int32
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(e) {
		goto g
	}
	if e == 0 {
		goto h
	}
	n = l0 + 48
	f = 7
	o = 9
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p != f {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	g = x
j:
	q = 2
	r = 0
	if e != q {
		b = r
		goto b
	}
	s = l0 - -64
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if t == 7 {
		goto k
	}
	if t == 1 {
		b = r
		goto b
	}
	h = s
	i = f
	j = q
	k = o
e:
	Fn9530(m, k, j, 0, i, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
c:
	return
d:
	F = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	goto c
b:
	c = Fn9271(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if g != 0 {
		goto l
	}
f:
	if b == 0 {
		l = c
		goto d
	}
	D = Fn7804(m, c, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto c
	}
	l = c
	goto d
k:
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	b = z
	goto b
g:
	Fn9529(m, 0, 2)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		h = d
		i = d
		j = d
		k = 1
		goto e
	}
a:
	return
h:
	v = Fn9271(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = v
	goto d
i:
	if p == 1 {
		g = 0
		goto j
	}
	h = n
	i = f
	j = 1
	k = o
	goto e
l:
	B = Fn7801(m, c, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto c
	}
	goto f
	goto f
}
func Fn8076(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, h, u, i, v, e, w, j, k, x, y, l, n, o, p int32
	var z, A, q, r, B, f, g, c, d, C, s, D int32
	t = m.G0
	b = t - 16
	m.G0 = b
	h = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != h {
		goto c
	}
	e = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 4 {
		goto d
	}
	k = 1
	x = Fn9553(m, e, b+12, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto e
	}
	l = k
	n = e
	o = 9
f:
	p = 0
	Fn9530(m, o, l, p, p, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
g:
	m.G0 = b + 16
	return
b:
	r = q - 260
	if uint32(r) <= 151 {
		goto h
	}
	f = 0
i:
	if f != 0 {
		goto j
	}
	g = 9069494
k:
	c = Fn28022(m, g)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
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
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(c+s))) = uint8(D)
	goto g
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = A
	goto b
c:
	i = 1
	Fn9529(m, i, i)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		l = 0
		n = 0
		o = h
		goto f
	}
a:
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	q = j
	goto b
h:
	B = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[101])))
	f = B
	goto i
j:
	g = f
	goto k
l:
	base.MemoryCopy(m, s, g, c)
	goto m
}
func Fn8241(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, n, f, o, p, q, r, h, i, g, s, j, t, d, u, v int32
	var w, x, e, y, z, A, B, k, l, c int32
	b = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if n == b {
		c = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
		c = b
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o != 0 {
		c = b
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p != 0 {
		c = b
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q != 0 {
		c = b
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		c = b
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(i) <= uint32(h) {
		c = b
		goto a
	}
	g = h
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if s != 58 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l1, 16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if d != 0 {
		goto e
	}
	l = 0
f:
	c = l
a:
	return c
d:
	j = g + 1
	if i != j {
		g = j
		goto c
	}
	c = b
	goto a
b:
	return 0
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if w == 1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 9226931
	*(*int32)(unsafe.Add(a, uint32(d))) = 9226930
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d
	k = 1
i:
	l = k
	goto f
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l1, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if e != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.T0[A].(func(*base.Module, int32, int32))(m, l1, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	k = 0
	goto i
j:
	z = 46
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	goto h
}
func Fn8291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = 25491344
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
	w = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(w)
	x = int32(*(*uint16)(unsafe.Add(a, _consts[103])))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(x)
	k = c + 3
	if g != 0 {
		goto h
	}
i:
	y = 93
	*(*uint16)(unsafe.Add(a, uint32(g+k))) = uint16(y)
	l = Fn8273(m, h+12, c, g+c+4, b)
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
	Fn8272(m, h+12, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	goto f
	goto f
}
func Fn8322(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, h, p, q, i, r, s, t, j, d, k, u, c, v, w int32
	var e, x, y, f, z, A, g, B, C, l, D, n, E, F int32
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 280
	if l1 != 0 {
		goto d
	}
	d = h
	k = 2
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if u&4 == 0 {
		f = d
		goto c
	}
	c = Fn9474(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	base.MemoryCopy(m, c, w, int32(156))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if x&64 != 0 {
		f = c
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
	f = c
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	g = 0
	Fn10039(m, f, z, A, g, 2, b, g, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if C == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	n = D - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9443(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	return
d:
	p = Fn28022(m, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = Fn8311(m, l1, p, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	s = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if t&64 != 0 {
		goto f
	}
	j = 262
g:
	d = s
	k = j
	goto e
b:
	return
f:
	j = 6
	goto g
}
func Fn8439(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, i, j, k, e, l, n, o, p, f, g, q, r, s int32
	var t, u, v, h int32
	d = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c+-48))) = c + -8
	*(*int32)(unsafe.Add(a, uint32(c+-44))) = c + -20
	*(*int32)(unsafe.Add(a, uint32(c+-40))) = c + -12
	*(*int32)(unsafe.Add(a, uint32(c+-36))) = c + -24
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -16
	if j == 8 {
		goto c
	}
	e = d
d:
	l = Fn9566(m, i, e, 9288911, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	f = *(*int32)(unsafe.Add(a, uint32(p-8)))
	if f == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	u = Fn13210(m, f, r, s, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto f
	}
	h = 3
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
b:
	m.G0 = b - -64
	return
c:
	e = l0 + 16
	goto d
a:
	return
e:
	g = 0
	Fn11878(m, g, 8490611, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	h = 2
	goto g
}
func Fn8454(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn9462(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	o = Fn12673(m, 6623, 6624, g, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if o == 0 {
		goto g
	}
	p = Fn13184(m, o)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if p != 0 {
		goto h
	}
	ad = Fn12663(m, o)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
d:
	Fn9528(m)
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
	d = *(*int32)(unsafe.Add(a, _consts[104]))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = Fn9490(m, (ag-int32(uint32(ah^-1)>>30)&1)<<4+56)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	q = h + 8
	Fn11602(m, q, d)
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
	al = *(*int32)(unsafe.Add(a, _consts[105]))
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
	Fn9443(m, g)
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
	Fn13191(m, u)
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
func Fn8485(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, i, j, k, l, n, o, b, p, f, q, d, r, s, t int32
	var u, v, w, x, y, g, z, A, B, C, D, e int32
	var E, F, G, H, I int64
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	j = Fn9565(m, i, 8623239, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, _consts[106]))
	b = Fn11510(m, n, 8396881, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	f = 2
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q == 0 {
		e = f
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+8))
	F = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(F) <= uint64(E) {
		e = f
		goto b
	}
	d = Fn9470(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int64)(unsafe.Add(a, uint32(b)+8))
	t = Fn27731(m, s, G, 0, d+8)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int64)(unsafe.Add(a, uint32(b)+8))
	g = Fn27644(m, y, H, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g == 0 {
		goto d
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I + 1
	A = *(*int32)(unsafe.Add(a, _consts[107]))
	B = Fn11508(m, d, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	e = 265
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
c:
	m.G0 = c + 16
	return
a:
	return
d:
	Fn9443(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = f
	goto b
}
func Fn8516(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, n, b, o, p, q, r, h, f, s, i, j, k, t, u, e int32
	var c, d, v, l, w int32
	var x int64
	g = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 12
	p = Fn9565(m, o, 8702573, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(r-32)))
	if h != 0 {
		goto c
	}
d:
	Fn11882(m, 8491047, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
e:
	x = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = f + 8
	k = Fn27608(m, f, x, i, j)
	a = m.M
	if k == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)+48))
	u = Fn27738(m, t, 0, i, j)
	a = m.M
	e = u
g:
	if e != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
c:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if f != 0 {
		goto e
	}
	goto d
f:
	e = 0
	goto g
h:
	c = Fn28022(m, e)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	v = m.ExcPending
	if v != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(c+l))) = uint8(w)
	goto b
i:
	base.MemoryCopy(m, l, e, c)
	goto j
}
func Fn8531(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, z, A, B, C, D, h, c, E, F, l, G, H, I int32
	var J, d, K, L, N, n, o, O, p, P, f, i, Q, q, R, S int32
	var r, j, e, s, T, t, g, u, v int32
	var k, w, U int64
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	z = Fn9565(m, y, 8702532, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if B == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(D-32)))
	if h != 0 {
		goto g
	}
h:
	Fn11882(m, 8491047, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
f:
	Fn9543(m, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	if F == 1 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = Fn27660(m, c, H, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if k < 0 {
		goto k
	}
	w = int64(*(*int32)(unsafe.Add(a, uint32(b)+20)))
	J = m.G0
	d = J - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = w
	K = Fn27609(m, w, d+4, c+8)
	a = m.M
	if K < 0 {
		goto l
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	n = d + 8
	o = 0
	O = Fn27608(m, c, k, o, o)
	a = m.M
	if O != 0 {
		goto m
	}
	t = -1
n:
	g = t
c:
	u = g
o:
	m.G0 = d + 16
	if u != 0 {
		goto p
	}
	v = 3
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c != 0 {
		goto i
	}
	goto h
j:
	l = 0
	Fn11878(m, l, 8917025, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	u = -1
	goto o
m:
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if p&2 != 0 {
		goto r
	}
	if p&8 != 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+64))
	f = P + base.I32_wrap_i64(k)<<4
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i == 0 {
		goto d
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(i)+84)))
	if Q != 1 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if q != 0 {
		goto t
	}
u:
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if S != 0 {
		goto d
	}
	Fn27619(m, c+8, 28, 0)
	a = m.M
	g = -1
	goto c
r:
	Fn27619(m, c+8, 25, 0)
	a = m.M
	g = -1
	goto c
s:
	Fn27619(m, c+8, 34, 0)
	a = m.M
	g = -1
	goto c
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if r != 0 {
		e = r
		goto e
	}
	j = Fn27602(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	if j != 0 {
		e = j
		goto e
	}
	Fn27619(m, c+8, 14, 0)
	a = m.M
	g = -1
	goto c
t:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if R&64 != 0 {
		goto d
	}
	goto u
e:
	*(*uint16)(unsafe.Add(a, uint32(e)+22)) = uint16(N)
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(L)
	if n != 0 {
		goto v
	}
	s = 0
w:
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(s)
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = T | 32
	t = 0
	goto n
v:
	U = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = U
	s = 1
	goto w
p:
	v = 2
	goto q
}
func Fn8588(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, b, h, n, o, p, q, r, s, i, t, u, v, w, x int32
	var y, f, z, A, c, d, B, j, C, D, k, E, g int32
	e = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	r = *(*int32)(unsafe.Add(a, uint32(q)+180))
	s = *(*int32)(unsafe.Add(a, uint32(h)+72))
	i = m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, h, 9, e, e, e, l0+692, n, o, p, r, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if i != 0 {
		g = i
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(u)+48))
	m.T0[v].(func(*base.Module, int32))(m, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, b+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if k == 0 {
		g = f
		goto b
	}
	m.T0[k].(func(*base.Module, int32))(m, b+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = f
b:
	m.G0 = b + 32
	return g
a:
	return 0
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = Fn9490(m, c&-8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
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
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(C)
	goto d
e:
	base.MemoryCopy(m, j, A, c)
	goto f
}
func Fn8951(m *base.Module, l0 int32) {
	a := m.M
	var b, u, c, g, h, i, j, v, Q, w, R, x, k, y, z, A int32
	var B, l, C, e, S, D, E, F, T, f, U, V, W, X, Y, Z int32
	var aa, G, ab, H, d, n, o, p, q, I, ac, J, ad, K, r, L int32
	var N, O, P, s, ae, af, t int32
	if l0 == 0 {
		goto b
	}
	b = Fn28022(m, l0)
	a = m.M
	if b == 0 {
		goto b
	}
	u = 9294920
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
	w = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[108]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[108]))))
	if w == x {
		goto r
	}
	l = w - x
d:
	if l != 0 {
		goto e
	}
	C = 6
	e = Fn7286(m, l0+C, b-C, 0)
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
	F = Fn28014(m, D, E)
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
	W = Fn9500(m, D, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = W
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if Y == 0 {
		goto f
	}
	Z = Fn9499(m, f+1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[110])) = Z
f:
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if G&64 != 0 {
		goto g
	}
	if G&128 != 0 {
		goto u
	}
	Fn9443(m, e)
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
	*(*int64)(unsafe.Add(a, _consts[109])) = 0
	H = 9292395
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
	J = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[108]))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[108]))))
	if J == K {
		goto B
	}
	s = J - K
j:
	if s != 0 {
		goto k
	}
	ae = Fn9499(m, l0+7)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	t = ae
h:
	*(*int32)(unsafe.Add(a, _consts[111])) = t
	return
k:
	t = 0
	goto h
b:
	*(*int64)(unsafe.Add(a, _consts[109])) = 0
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
	Fn28045(m, e)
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
func Fn9040(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	e = Fn9490(m, d&-8+24)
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
	u = Fn11416(m, q, b, l1, l2)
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
	Fn9443(m, b)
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
	Fn28045(m, b)
	a = m.M
	goto a
}
func Fn9349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, h, i, ag, ah, c, b, q, j, ai, r, s, e, I, t, J int32
	var u, K, v, L, N, O, w, aj, P, x, Q, R, k, ak, d, l int32
	var S, al, am, an, T, ao, U, ap, V, W, n, aq, ar, X, y, z int32
	var Y, as, at, A, B, au, Z, C, aa, o, p, av, ab, aw, ax, ac int32
	var D, ad, E, F, f, ay, G, az, ae, H, aA, g int32
	_ = as
	af = m.G0
	h = af - 16
	m.G0 = h
	i = -1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ag != 252 {
		g = i
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ah != 6 {
		g = i
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = int32(*(*int8)(unsafe.Add(a, uint32(b)+16)))
	if 57 < q {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q <= 47 {
		goto j
	}
k:
	r = b + 16
	s = h + 12
	e = 0
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	t = base.B2i32(I == 45)
	J = r + t
	u = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	if base.B2i32(u == 48)&base.B2i32(2 <= uint32(j)) != 0 {
		d = e
		goto a
	}
	K = j - t
	if 10 < K {
		d = e
		goto a
	}
	if base.B2i32(K == 10)&base.B2i32(51 <= u) != 0 {
		d = e
		goto a
	}
	v = u - 48
	*(*int32)(unsafe.Add(a, uint32(s))) = v
	if I == 45 {
		goto l
	}
	L = 1
m:
	if j != L {
		goto n
	}
	k = v
o:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ak == 45 {
		goto p
	}
	if k < 0 {
		d = e
		goto a
	}
q:
	d = 1
a:
	if d == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = 0
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if al&4 != 0 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = *(*int32)(unsafe.Add(a, uint32(U+(ap|l)<<2)))
	if V == -1 {
		y = S
		goto d
	}
	W = V
s:
	n = W + U
	aq = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aq != l {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ar != 0 {
		goto f
	}
	z = n
g:
	f = z
t:
	if f == 0 {
		g = i
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ay == 254 {
		g = i
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	H = 0
	if ae&65280 == H {
		g = H
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aA + 1
	g = H
b:
	m.G0 = h + 16
	return g
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Y == 0 {
		goto u
	}
	A = Y
v:
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(B+(au|A)<<2)))
	if Z == -1 {
		goto w
	}
	C = Z + B
	aa = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if aa == b {
		E = C
		goto h
	}
	o = C
	p = aa
x:
	av = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if av != A {
		goto e
	}
	if p == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ab != aw {
		goto e
	}
	ax = Fn28009(m, p+16, b+16, ab)
	a = m.M
	if ax == 0 {
		E = o
		goto h
	}
e:
	ac = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ac == -1 {
		goto y
	}
	D = ac + B
	ad = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ad != b {
		o = D
		p = ad
		goto x
	}
	E = D
h:
	F = E
i:
	f = F
	goto t
j:
	if q != 45 {
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if uint32((ai-58)&255) < 246 {
		goto c
	}
	goto k
l:
	L = 2
	goto m
n:
	N = t ^ -1 + j
	O = v
	w = J + 1
z:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	P = (aj - 48) & 255
	if 9 < uint32(P) {
		d = e
		goto a
	}
	x = O*10 + P
	*(*int32)(unsafe.Add(a, uint32(s))) = x
	Q = 1
	R = N - Q
	if R != 0 {
		N = R
		O = x
		w = w + Q
		goto z
	}
	k = x
	goto o
p:
	if k-1 < 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0 - k
	goto q
d:
	z = y
	goto g
r:
	am = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(l) < uint32(am) {
		goto A
	}
B:
	z = 0
	goto g
A:
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = an + l<<4
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if ao != 0 {
		y = T
		goto d
	}
	goto B
C:
	y = S
	goto d
f:
	X = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if X != -1 {
		W = X
		goto s
	}
	goto C
u:
	as = Fn11774(m, b)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = at
	goto v
w:
	F = 0
	goto i
y:
	F = 0
	goto i
}
func Fn9372(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, b, i, j, k, l, n, d, o, p, q, r, s int32
	var t, u, e, v, w, x, y int32
	_, _, _, _, _, _, _ = i, l, o, q, t, v, x
	f = m.G0
	c = f - 32
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if g == 1 {
		goto d
	}
e:
	b = *(*int32)(unsafe.Add(a, _consts[112]))
	i = Fn27978(m, 9007789, 7, 1, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if k == 1 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == -2147483648 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	q = Fn27967(m, b, 9226364, c+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if s == 1 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 2147483647 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	x = Fn27967(m, b, 9007556, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
d:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if h != 0 {
		goto b
	}
	goto e
a:
	return
f:
	l = Fn27978(m, 9226460, 4, 1, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
g:
	o = Fn27978(m, 9226369, 5, 1, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
h:
	t = Fn27978(m, 9007658, 3, 1, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
i:
	v = Fn27978(m, 9007581, 4, 1, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, c, d, k, e, l, b, n, f, g, h, o, p, q, r, s int32
	var t, i, u, v int32
	_ = q
	j = m.G0
	c = j - 16
	m.G0 = c
	d = Fn9490(m, l4&-8+24)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	e = d + 16
	if l4 != 0 {
		goto c
	}
d:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l4+e))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	b = Fn9490(m, l2&-8+24)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	f = b + 16
	if l2 != 0 {
		goto e
	}
f:
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+f))) = uint8(g)
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(h)+20))
	p = *(*int32)(unsafe.Add(a, uint32(o)+24))
	q = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, b, c, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if s&64 != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	i = t - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	Fn11805(m, c)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = c + 16
		return
	}
a:
	return
c:
	base.MemoryCopy(m, e, l3, l4)
	goto d
e:
	base.MemoryCopy(m, f, l1, l2)
	goto f
}
func Fn9715(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, f, b, g, r, h, s, i, t, u, v, c, n, w, o, j int32
	var x, y, k, z, d, A, B, C, e, l, D, p, E int32
	_, _ = t, A
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if q != 0 {
		goto d
	}
e:
	return
d:
	f = 0
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f+(l1+16)))))
	if base.B2i32(g != 92)&base.B2i32(g != 39) == 0 {
		goto g
	}
	if b == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = y + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) < uint32(z) {
		e = k
		l = b
		goto a
	}
	d = k
b:
	A = Fn11745(m, l0, d, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = d
	l = C
a:
	*(*uint8)(unsafe.Add(a, uint32(e+l+15))) = uint8(g)
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = e
	p = f + 1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(p) < uint32(E) {
		f = p
		goto f
	}
	goto e
g:
	if b == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) < uint32(s) {
		c = h
		n = b
		goto j
	}
	i = h
k:
	t = Fn11745(m, l0, i, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = i
	n = v
j:
	w = 92
	*(*uint8)(unsafe.Add(a, uint32(c+n+15))) = uint8(w)
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c
	j = c + 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(x) <= uint32(j) {
		d = j
		goto b
	}
	e = j
	l = o
	goto a
i:
	i = 1
	goto k
c:
	return
h:
	d = 1
	goto b
}
func Fn9758(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, q, e, f, r, s, b, g, h, i, t, j, d, u, k int32
	var v, l, w, x, y, n, c, z, A int32
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q | 32
	e = 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == 0 {
		c = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = s
	g = f
d:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	switch h {
	case 0:
		goto a
	default:
		j = h
		d = b
	case 10:
		goto e
	}
f:
	if j&255 != 7 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if u == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if v&32 != 0 {
		goto g
	}
	x = Fn9758(m, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto h
	}
	if x != 0 {
		goto a
	}
	c = 0
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z & -33
	A = m.G0
	m.G0 = A + 32
	return c
c:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c = e
	goto b
a:
	n = g - 1
	if n != 0 {
		b = b + (r<<1&8 ^ 24)
		g = n
		goto d
	}
	goto i
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	j = t
	d = i + 8
	goto f
g:
	l = 0
	Fn9538(m, 2, 8414466, l)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		c = l
		goto b
	}
h:
	return 0
}
func Fn9788(m *base.Module, l0 int32, l1 int32) {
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
	l = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if l != 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[115]))
	if q == 0 {
		goto e
	}
	e = -1
	f = *(*int32)(unsafe.Add(a, _consts[116]))
	if f <= 0 {
		c = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[117]))
	if g == 0 {
		c = e
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[118]))
	s = *(*int32)(unsafe.Add(a, uint32(g+r*(f-1))))
	c = s
a:
	*(*int32)(unsafe.Add(a, _consts[119])) = c
	t = 25638600
	u = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = u - 1
	v = 25638616
	h = *(*int32)(unsafe.Add(a, _consts[115]))
	if h <= 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, _consts[120]))
	x = *(*int32)(unsafe.Add(a, _consts[121]))
	d = w + x*(h-1)
g:
	C = *(*int64)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, _consts[113])) = y
	*(*int64)(unsafe.Add(a, _consts[114])) = C
	z = 25638616
	A = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = A - 1
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
i:
	m.G0 = b + 16
	return
b:
	Fn9528(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto i
	}
j:
	return
c:
	n = 25638576
	o = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	B = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	Fn11805(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto j
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, _consts[113])) = 0
	goto h
f:
	d = 0
	goto g
}
func Fn9829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, h, i, d, e, j, u, k, v, l, f, n, g, c, b, w int32
	var o, p, q, r, x, s, y, z, A, B, C int32
	var D, E, F, G, H, I, J int64
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if t != 8 {
		goto a
	}
	h = l1 + 16
	i = 8842614
	if h == i {
		goto d
	}
	d = h
	e = i
	j = 8
e:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[108]))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[108]))))
	if k == l {
		goto f
	}
	g = k - l
b:
	if g != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn9474(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(c)+52))
	q = p & 30720
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q | 786433
	r = 0
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if base.B2i32(p&67108864 == r)&base.B2i32(x == o) == r {
		goto g
	}
h:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 7392
	y = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	z = *(*int32)(unsafe.Add(a, _consts[123]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	return b
a:
	B = Fn11583(m, l0, l1, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	return B
d:
	g = 0
	goto b
i:
	g = 0
	goto b
f:
	f = 1
	n = j - f
	if n != 0 {
		d = d + f
		e = e + f
		j = n
		goto e
	}
	goto i
c:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q | 67895297
	goto h
}
func Fn10357(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[124])))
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
	Fn10105(m, i, l0)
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
	Fn10354(m, e, h, l1, l0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		d = j
		goto g
	}
b:
	return 0
}
func Fn10489(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, B, C, q, r, D, c, g, s, E, t, h, u, e, f, F int32
	var v, G, H, w, i, x, j, k, d, I, l, J, K, y, L, N int32
	var O, z, P, n, Q, o, R, S, b, A, T int32
	p = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = *(*int32)(unsafe.Add(a, uint32(B+C)))
	if q == p {
		goto f
	}
	z = q
g:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, _consts[125]))
	o = *(*int32)(unsafe.Add(a, _consts[126]))
	if uint32(Q-o) < uint32(n) {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[126])) = o + n
	b = o
	A = p
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	return l1 + 28
f:
	r = *(*int32)(unsafe.Add(a, _consts[127]))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(D)))
	g = *(*int32)(unsafe.Add(a, uint32(r)+16))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = *(*int32)(unsafe.Add(a, uint32(g+(s|E)<<2)))
	if t == -1 {
		goto j
	}
	h = t + g
	u = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if u == c {
		j = h
		goto b
	}
	e = h
	f = u
k:
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if F != s {
		goto a
	}
	if f == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v != G {
		goto a
	}
	H = Fn28009(m, f+16, c+16, v)
	a = m.M
	if H == 0 {
		j = e
		goto b
	}
a:
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if w == -1 {
		goto l
	}
	i = w + g
	x = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if x != c {
		e = i
		f = x
		goto k
	}
	j = i
b:
	k = j
c:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if I != 2 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if l&1 != 0 {
		goto m
	}
	y = l
n:
	if y != 0 {
		goto d
	}
	Fn10117(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto e
	}
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(N+O))) = d
	z = d
	goto g
j:
	k = 0
	goto c
l:
	k = 0
	goto c
m:
	J = *(*int32)(unsafe.Add(a, _consts[105]))
	K = *(*int32)(unsafe.Add(a, uint32(J+l)))
	y = K
	goto n
e:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = Fn10060(m, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	b = R
	A = 262144
	goto i
}
func Fn10509(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn9465(m)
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
	Fn11804(m, z)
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
func Fn10510(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, d, j, k, l, n, e, o, p, q, b, r, f, s, t, c int32
	var u, v, g, h int32
	var w int64
	i = m.G0
	d = i - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = Fn10124(m, l0+4, k, d+12, l+n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch r {
	case 0:
		goto c
	default:
	case 10:
		goto d
	}
e:
	c = Fn9465(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	w = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	g = c
f:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	h = l1 + 28
g:
	m.G0 = d + 16
	return h
a:
	return 0
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = p
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto e
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	g = t
	goto f
}
func Fn10849(m *base.Module, l0 int32, l1 int32) int32 {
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
		n = 8710982
	}
A:
	b = n
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	Fn11878(m, 0, 8839233, e)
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
	K = Fn10847(m, I, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	d = K
	goto d
g:
	Fn10101(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[75]))
	if A == 0 {
		f = 25638056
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
	w = Fn10845(m, u, v)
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
	s = Fn10848(m, q, r)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		d = s
		goto d
	}
b:
	return 0
n:
	n = 8705109
	goto A
u:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	b = 8493992
	goto a
y:
	b = 8896023
	goto a
x:
	b = 8891287
	goto a
r:
	b = 8414685
	goto a
w:
	b = 8839066
	goto a
v:
	b = 8839331
	goto a
t:
	b = 8869551
	goto a
q:
	b = 8758555
	goto a
p:
	b = 8494133
	goto a
o:
	b = 8459864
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
func Fn10927(m *base.Module, l0 int32, l1 int32) int32 {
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
		s = 8710982
	}
x:
	b = s
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn11880(m, 8566507, d)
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
	Fn10105(m, h, l0)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
		g = z
		e = 25638056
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
	s = 8705109
	goto x
j:
	b = 8780740
	goto a
i:
	b = 8800673
	goto a
q:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	b = 8493992
	goto a
u:
	b = 8896023
	goto a
t:
	b = 8891287
	goto a
n:
	b = 8414685
	goto a
s:
	b = 8839066
	goto a
r:
	b = 8839331
	goto a
p:
	b = 8869551
	goto a
m:
	b = 8758555
	goto a
l:
	b = 8494133
	goto a
k:
	b = 8459864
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
func Fn10984(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, f, s, t, u, g, v, h, i, w, j, b, k, l int32
	var n, x, e, o, y, c, z, p, A, B int32
	var C int64
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = r & -4
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if s != 1 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch t {
	case 0:
		goto d
	case 1:
		goto b
	default:
	}
a:
	i = Fn10103(m, d+12, f, 3, l1, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	if i != 0 {
		goto f
	}
	j = 25638056
g:
	b = j
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k&65280 == 0 {
		c = b
		goto c
	}
	if k&255 == 10 {
		goto i
	}
	e = b
j:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
	c = e
c:
	C = *(*int64)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(p))) = C
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	return B + 28
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	h = *(*int32)(unsafe.Add(a, uint32(v+f+4)))
	if h != 0 {
		b = h
		goto h
	}
	goto a
d:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = 1
	if uint32(g) < uint32(u&15-g) {
		goto a
	}
	goto b
e:
	return 0
f:
	j = i
	goto g
i:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	n = l + 8
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if x == 0 {
		c = n
		goto c
	}
	e = n
	goto j
}
func Fn11001(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, j, z, k, l, n, A, b, d, o, B, C, D, p, E int32
	var q, F, r, s, e, G, H, t, h, f, I, J, K, u, v, L int32
	var N, O, w, P, x, Q, y, R, S, i int32
	_, _ = J, N
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if g == 4 {
		n = c
		goto b
	}
	if g == 10 {
		goto f
	}
	k = c
	l = g
g:
	if l&255 == 4 {
		n = k
		goto b
	}
	return l1 + 28
b:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(A)))
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	o = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if B&4 != 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q+(F|d)<<2)))
	if r == -1 {
		h = o
		goto a
	}
	s = r
i:
	e = s + q
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if G != d {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if H != 0 {
		goto c
	}
	f = e
d:
	if f != 0 {
		goto j
	}
	N = 25493620
	O = *(*int32)(unsafe.Add(a, _consts[129]))
	w = O - 1
	*(*int32)(unsafe.Add(a, _consts[129])) = w
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if w == 0 {
		goto k
	}
l:
	x = l1 + P
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if Q != 1 {
		i = x
		goto e
	}
	y = x
m:
	R = Fn10127(m, l0, y)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto n
	}
	i = R
e:
	return i
f:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	l = z
	goto g
a:
	f = h
	goto d
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(d) < uint32(C) {
		goto o
	}
p:
	f = 0
	goto d
o:
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = D + d<<4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if E != 0 {
		h = p
		goto a
	}
	goto p
q:
	h = o
	goto a
c:
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t != -1 {
		s = t
		goto i
	}
	goto q
j:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = 25493620
	K = *(*int32)(unsafe.Add(a, _consts[129]))
	u = K - 1
	*(*int32)(unsafe.Add(a, _consts[129])) = u
	if u == 0 {
		goto r
	}
s:
	v = l1 + I
	L = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if L == 1 {
		y = v
		goto m
	}
	i = v
	goto e
r:
	*(*int32)(unsafe.Add(a, _consts[129])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto s
k:
	*(*int32)(unsafe.Add(a, _consts[129])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
n:
	return 0
}
func Fn11004(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = Fn28009(m, e+16, b+16, w)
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
	S = 25493620
	T = *(*int32)(unsafe.Add(a, _consts[129]))
	B = T - 1
	*(*int32)(unsafe.Add(a, _consts[129])) = B
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if B == 0 {
		goto n
	}
o:
	C = l1 + U
	V = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if V != 1 {
		l = C
		goto e
	}
	D = C
p:
	W = Fn10127(m, l0, D)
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
	H = Fn11774(m, b)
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
	P = 25493620
	Q = *(*int32)(unsafe.Add(a, _consts[129]))
	z = Q - 1
	*(*int32)(unsafe.Add(a, _consts[129])) = z
	if z == 0 {
		goto r
	}
s:
	A = l1 + O
	R = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if R == 1 {
		D = A
		goto p
	}
	l = A
	goto e
r:
	*(*int32)(unsafe.Add(a, _consts[129])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto s
n:
	*(*int32)(unsafe.Add(a, _consts[129])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
q:
	return 0
}
func Fn11039(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, n, b, d, e, o, f, p, g, q, h, i, r, s, t, u int32
	var v, w, x, j, k, y, z, A, l int32
	_ = w
	c = 2
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + n
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if uint32(c) <= uint32(d) {
		goto d
	}
	f = b
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = q & 3
	if h != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if s&4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10099(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[75]))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = v
g:
	return l
a:
	w = 25493620
	x = *(*int32)(unsafe.Add(a, _consts[129]))
	j = x - 1
	*(*int32)(unsafe.Add(a, _consts[129])) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == 0 {
		goto h
	}
i:
	y = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if y != 1 {
		l = k
		goto g
	}
	z = Fn10127(m, l0, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	return z
c:
	return l1 + 28
d:
	if d != 10 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if 2 <= uint32(o) {
		goto c
	}
	f = e + 8
	goto e
f:
	if h != 1 {
		goto j
	}
	i = c
k:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	goto a
j:
	i = 3
	goto k
b:
	return 0
h:
	*(*int32)(unsafe.Add(a, _consts[129])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto i
}
func Fn11232(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn11307(m, h, l0, b)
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
	d = Fn9467(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	Fn11260(m, d, e, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	r = Fn11307(m, d, g, b)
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
func Fn11259(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, D, s, E, F, G, g, h, H, t, i, u, c, d, I int32
	var j, J, k, l, n, v, w, x, o, y, p, z, q, A, r, K int32
	var e, B, L, C, N int32
	f = 0
	b = Fn11712(m, l1, f)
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
	Fn9443(m, b)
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
	F = Fn11775(m, b+16, E)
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
	Fn28045(m, b)
	a = m.M
	return e
}
func Fn11292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, l, c, n, o, p, q, r, s, t, u, v, w, x, d int32
	var e, y, f, g, b, h, z, i, A, B int32
	var C int64
	_, _, _ = n, p, t
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == 0 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c&12 != 0 {
		goto e
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(r) < uint32(s) {
		goto a
	}
	t = Fn11295(m, l0, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if v&64 == 0 {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y + e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = d * 24
	b = f + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = f + (h|z)<<2
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	return b
c:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = Fn11775(m, l1+16, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	goto d
e:
	if c&8 != 0 {
		goto i
	}
	p = Fn11274(m, l0, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto f
i:
	n = Fn11273(m, l0, 0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto a
	}
b:
	return 0
g:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w + 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x & -17
	goto h
}
func Fn11570(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, e, f, g, h, i, o, d, j, p, c, q, r, s, k int32
	var t, u, v, w, l, x, y, z, A, B, C int32
	n = m.G0
	b = n - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(e)+248))
	if f != 0 {
		goto e
	}
	Fn11569(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
e:
	if l1 != 0 {
		goto f
	}
	k = 1
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn10040(m, u, l0, b, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = w - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	if l == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z&-1008 == 0 {
		goto i
	}
c:
	Fn11805(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g&65280 == 0 {
		c = l1
		goto d
	}
	if g&255 == 10 {
		goto j
	}
	d = l1
k:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
	c = d
d:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = s
	goto g
j:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = h + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if o == 0 {
		c = i
		goto d
	}
	d = i
	goto k
a:
	return
h:
	Fn11600(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
i:
	Fn11215(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn11748(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) {
	a := m.M
	var w, b, i, j, x, y, c, e, k, f, z, g, A, B, l, C int32
	var d, n, o, p, q, r, D, s, h, E, F, G, t, H, u, v int32
	var I, J int32
	_, _, _ = x, A, F
	w = m.G0
	b = w - 1088
	m.G0 = b
	i = 1
	if uint32(l2) <= uint32(i) {
		goto c
	}
	j = l2
d:
	x = Fn11802(m, l1, j, 46, 69, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = Fn28022(m, b)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto e
	}
	g = c
f:
	A = Fn11745(m, l0, g, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(l)+12))
	d = g
	n = l
	o = C
g:
	if c != 0 {
		goto h
	}
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = d
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(l1)<<1) {
		goto b
	}
	if l3 == 0 {
		goto b
	}
	q = 46
	r = Fn28014(m, b, q)
	a = m.M
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if D == q {
		goto j
	}
	s = 0
k:
	if s != 0 {
		goto b
	}
	h = d + 2
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(E) <= uint32(h) {
		goto l
	}
	u = p
	v = d
m:
	I = 12334
	*(*uint16)(unsafe.Add(a, uint32(u+v)+16)) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = h
b:
	m.G0 = b + 1088
	return
c:
	j = i
	goto d
a:
	return
e:
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = k + c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(f) < uint32(z) {
		d = f
		n = e
		o = k
		goto g
	}
	g = f
	goto f
h:
	base.MemoryCopy(m, n+o+16, b, c)
	goto i
j:
	s = r
	goto k
l:
	F = Fn11745(m, l0, h, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = t
	v = H
	goto m
}
func Fn11830(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn11818(m, n, c|1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11307(m, c, e, l2)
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
	Fn11878(m, h, 8631748, h)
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
	Fn11880(m, 8491535, 0)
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
	Fn11805(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12308(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12446(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, f, d, o, e, p, q, b, r, s, t, u, v, c int32
	var w, g, x, h, i, j, y, z, A, B int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto e
	}
	if l0 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if n != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = Fn12483(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	if b == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = int32(uint32(s)>>15) & 4
	t = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if v == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	if c == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if x != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i == 0 {
		goto a
	}
	j = Fn12583(m, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+72)) = j
	if j != 0 {
		goto a
	}
d:
	Fn12391(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
a:
	B = m.G0
	m.G0 = B + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto g
	}
	e = f
h:
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = 128
	p = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = p
	goto c
g:
	d = Fn12742(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	if d == 0 {
		goto d
	}
	e = d
	goto h
b:
	return
	goto c
}
func Fn12582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aH = *(*int32)(unsafe.Add(a, _consts[131]))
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
	ai = 9215678
	if l0 == R {
		goto e
	}
	S = Fn28022(m, ai)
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
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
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
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[132]))))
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
	ax = Fn12562(m, c, l0)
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
	Fn12563(m, N)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[19]))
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
	aL = *(*int32)(unsafe.Add(a, _consts[133]))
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
	aW = Fn28022(m, b)
	a = m.M
	Z = aW + 1
	aX = *(*int32)(unsafe.Add(a, _consts[131]))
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
func Fn12601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, _consts[131]))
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
	Fn12602(m, l0, b)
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
	H = Fn12225(m, c, l1, s)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	J = Fn12225(m, c, h, -1)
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
	N = Fn12225(m, c, l1, -1)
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
	B = Fn12689(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = B
	goto g
p:
	D = Fn12688(m, l1, s)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	F = Fn12689(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = F
	goto q
}
func Fn12615(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, p, q, r, b, s, e, f, t, g, h, u, i, j, v, k int32
	var w, x, l, y, z, n, A, B, C, D, o, c, E int32
	d = 0
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < d {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, _consts[131]))
	b = m.T0[r].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
	o = d
h:
	c = o
c:
	E = m.G0
	m.G0 = E + 32
	return c
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto k
	}
l:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == 0 {
		goto m
	}
	j = Fn12689(m, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if j == 0 {
		goto d
	}
	c = b
	goto c
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l != 0 {
		goto n
	}
o:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 0 {
		goto p
	}
e:
	C = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[C].(func(*base.Module, int32))(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = 0
	goto h
i:
	f = Fn12689(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f == 0 {
		goto b
	}
	goto j
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[w].(func(*base.Module, int32))(m, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
k:
	h = Fn12689(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if h == 0 {
		goto d
	}
	goto l
m:
	c = b
	goto c
n:
	y = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[y].(func(*base.Module, int32))(m, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto o
p:
	A = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[A].(func(*base.Module, int32))(m, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn12643(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, k, g, d, l, n, e, o, p, q, r, s, t, u, h int32
	var v, w, x, i, y, z, A, B, j, c int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f < b {
		goto c
	}
	if b <= 0 {
		goto d
	}
	if 536870911 < uint32(b) {
		goto e
	}
	g = 1
	d = int32(uint32(b+g)>>(uint(g)%32)) + b
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(a, _consts[134]))
	e = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l, d<<2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e != 0 {
		goto g
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if p&2 == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12391(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return -1
b:
	*(*int32)(unsafe.Add(a, uint32(j+c<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	return c
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = k
	c = f
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = e
	c = B
	goto b
h:
	i = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, i, y, z, 23, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return -1
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if s&2 != 0 {
		goto i
	}
	h = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, h, v, w, 23, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return -1
d:
	d = 4
	goto f
a:
	return 0
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12391(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return -1
}
func Fn12748(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, e, f, o, x, p, c, y, q, r, g, h, s, z, t int32
	var d, u, b, A, v, i, B, C, j, D, E, F, k, w, G int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l <= 2 {
		goto e
	}
	q = l
f:
	if 9 < q {
		goto d
	}
g:
	r = 8411944
	if l1 == r {
		goto h
	}
	if l1 == 0 {
		goto i
	}
	g = l1
	h = r
j:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if s != z {
		goto k
	}
	t = 1
	if s != 0 {
		g = g + t
		h = h + t
		goto j
	}
	d = 1
a:
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 10
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if u < b {
		goto l
	}
	if b <= 0 {
		goto m
	}
	if 536870911 < uint32(b) {
		goto n
	}
	v = 1
	i = int32(uint32(b+v)>>(uint(v)%32)) + b
o:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	C = *(*int32)(unsafe.Add(a, _consts[134]))
	j = m.T0[C].(func(*base.Module, int32, int32) int32)(m, B, i<<2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if j == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = j
	F = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	k = F
	w = j
q:
	*(*int32)(unsafe.Add(a, uint32(w+k<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = k + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = l1
	return
e:
	n = 8949749
	if l1 == n {
		goto r
	}
	if l1 == 0 {
		goto s
	}
	e = l1
	f = n
t:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if o != x {
		goto u
	}
	p = 1
	if o != 0 {
		e = e + p
		f = f + p
		goto t
	}
	c = 1
c:
	if c != 0 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	q = y
	goto f
r:
	c = 1
	goto c
s:
	c = 0
	goto c
u:
	c = 0
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 3
	goto g
h:
	d = 1
	goto a
i:
	d = 0
	goto a
k:
	d = 0
	goto a
n:
	Fn12391(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	return
l:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	k = u
	w = A
	goto q
m:
	i = 10
	goto o
b:
	return
p:
	Fn12391(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	return
}
func Fn12758(m *base.Module, l0 int32) int32 {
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
	v = 9018430
	w = 0
	if j == w {
		goto f
	}
	r = Fn28022(m, v)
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
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[136]))))
	f = j
	A = x
p:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(A&255)+uint32(_consts[136]))))
	if ac != ab {
		goto i
	}
	if f == v {
		goto q
	}
	k = 0
r:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f+k))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[136]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[135]))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[136]))))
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
	D = 9024605
	E = 0
	if d == E {
		goto g
	}
	s = Fn28022(m, D)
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
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[136]))))
	g = d
	I = F
w:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(I&255)+uint32(_consts[136]))))
	if ai != ah {
		goto j
	}
	if g == D {
		goto x
	}
	l = 0
y:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g+l))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[136]))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[137]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[136]))))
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
	L = 9156849
	N = 0
	if e == N {
		goto h
	}
	t = Fn28022(m, L)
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
	am = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[136]))))
	h = e
	R = O
D:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(R&255)+uint32(_consts[136]))))
	if ao != an {
		goto k
	}
	if h == L {
		goto E
	}
	n = 0
F:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h+n))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[136]))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[138]))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[136]))))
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
	X = Fn12688(m, i+8, o)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto l
	}
	if X != 0 {
		b = X
		goto a
	}
	Fn12391(m, l0)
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
func Fn12760(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, n, o, K, as, L, b, at, N, p, q, O, au, P, c, av int32
	var Q, r, s, R, aw, S, d, ax, T, t, u, U, ay, V, e, az int32
	var W, v, w, X, aA, Y, f, aB, Z, x, y, aa, aC, ab, g, aD int32
	var ac, z, A, ad, aE, ae, h, aF, af, B, C, ag, aG, ah, i, aH int32
	var ai, D, E, aj, aI, ak, j, aJ, al, F, G, am, aK, an, k, aL int32
	var ao, H, I, ap, aM, aq, l, ar, aN int32
	J = 8426889
	if J == l0 {
		goto l
	}
	if l0 == 0 {
		goto m
	}
	n = J
	o = l0
n:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if K != as {
		goto o
	}
	L = 1
	if K != 0 {
		n = n + L
		o = o + L
		goto n
	}
	b = 1
a:
	if b != 0 {
		goto p
	}
	N = 8877321
	if N == l0 {
		goto q
	}
	if l0 == 0 {
		goto r
	}
	p = N
	q = l0
s:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if O != au {
		goto t
	}
	P = 1
	if O != 0 {
		p = p + P
		q = q + P
		goto s
	}
	c = 1
b:
	if c != 0 {
		goto u
	}
	Q = 8739670
	if Q == l0 {
		goto v
	}
	if l0 == 0 {
		goto w
	}
	r = Q
	s = l0
x:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if R != aw {
		goto y
	}
	S = 1
	if R != 0 {
		r = r + S
		s = s + S
		goto x
	}
	d = 1
c:
	if d != 0 {
		goto z
	}
	T = 8581996
	if T == l0 {
		goto A
	}
	if l0 == 0 {
		goto B
	}
	t = T
	u = l0
C:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if U != ay {
		goto D
	}
	V = 1
	if U != 0 {
		t = t + V
		u = u + V
		goto C
	}
	e = 1
d:
	if e != 0 {
		goto E
	}
	W = 8949737
	if W == l0 {
		goto F
	}
	if l0 == 0 {
		goto G
	}
	v = W
	w = l0
H:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if X != aA {
		goto I
	}
	Y = 1
	if X != 0 {
		v = v + Y
		w = w + Y
		goto H
	}
	f = 1
e:
	if f != 0 {
		goto J
	}
	Z = 8411394
	if Z == l0 {
		goto K
	}
	if l0 == 0 {
		goto L
	}
	x = Z
	y = l0
M:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aa != aC {
		goto N
	}
	ab = 1
	if aa != 0 {
		x = x + ab
		y = y + ab
		goto M
	}
	g = 1
f:
	if g != 0 {
		goto O
	}
	ac = 8454432
	if ac == l0 {
		goto P
	}
	if l0 == 0 {
		goto Q
	}
	z = ac
	A = l0
R:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ad != aE {
		goto S
	}
	ae = 1
	if ad != 0 {
		z = z + ae
		A = A + ae
		goto R
	}
	h = 1
g:
	if h != 0 {
		goto T
	}
	af = 8838654
	if af == l0 {
		goto U
	}
	if l0 == 0 {
		goto V
	}
	B = af
	C = l0
W:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ag != aG {
		goto X
	}
	ah = 1
	if ag != 0 {
		B = B + ah
		C = C + ah
		goto W
	}
	i = 1
h:
	if i != 0 {
		goto Y
	}
	ai = 8949749
	if ai == l0 {
		goto Z
	}
	if l0 == 0 {
		goto aa
	}
	D = ai
	E = l0
ab:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aj != aI {
		goto ac
	}
	ak = 1
	if aj != 0 {
		D = D + ak
		E = E + ak
		goto ab
	}
	j = 1
i:
	if j != 0 {
		goto ad
	}
	al = 8411944
	if al == l0 {
		goto ae
	}
	if l0 == 0 {
		goto af
	}
	F = al
	G = l0
ag:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if am != aK {
		goto ah
	}
	an = 1
	if am != 0 {
		F = F + an
		G = G + an
		goto ag
	}
	k = 1
j:
	if k != 0 {
		goto ai
	}
	ao = 8709582
	if ao == l0 {
		goto aj
	}
	if l0 == 0 {
		goto ak
	}
	H = ao
	I = l0
al:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ap != aM {
		goto am
	}
	aq = 1
	if ap != 0 {
		H = H + aq
		I = I + aq
		goto al
	}
	l = 1
k:
	if l != 0 {
		goto an
	}
	ar = 23285304
ao:
	aN = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	return aN
l:
	b = 1
	goto a
m:
	b = 0
	goto a
o:
	b = 0
	goto a
p:
	at = *(*int32)(unsafe.Add(a, _consts[139]))
	return at
q:
	c = 1
	goto b
r:
	c = 0
	goto b
t:
	c = 0
	goto b
u:
	av = *(*int32)(unsafe.Add(a, _consts[140]))
	return av
v:
	d = 1
	goto c
w:
	d = 0
	goto c
y:
	d = 0
	goto c
z:
	ax = *(*int32)(unsafe.Add(a, _consts[141]))
	return ax
A:
	e = 1
	goto d
B:
	e = 0
	goto d
D:
	e = 0
	goto d
E:
	az = *(*int32)(unsafe.Add(a, _consts[142]))
	return az
F:
	f = 1
	goto e
G:
	f = 0
	goto e
I:
	f = 0
	goto e
J:
	aB = *(*int32)(unsafe.Add(a, _consts[143]))
	return aB
K:
	g = 1
	goto f
L:
	g = 0
	goto f
N:
	g = 0
	goto f
O:
	aD = *(*int32)(unsafe.Add(a, _consts[144]))
	return aD
P:
	h = 1
	goto g
Q:
	h = 0
	goto g
S:
	h = 0
	goto g
T:
	aF = *(*int32)(unsafe.Add(a, _consts[145]))
	return aF
U:
	i = 1
	goto h
V:
	i = 0
	goto h
X:
	i = 0
	goto h
Y:
	aH = *(*int32)(unsafe.Add(a, _consts[146]))
	return aH
Z:
	j = 1
	goto i
aa:
	j = 0
	goto i
ac:
	j = 0
	goto i
ad:
	aJ = *(*int32)(unsafe.Add(a, _consts[147]))
	return aJ
ae:
	k = 1
	goto j
af:
	k = 0
	goto j
ah:
	k = 0
	goto j
ai:
	aL = *(*int32)(unsafe.Add(a, _consts[148]))
	return aL
aj:
	l = 1
	goto k
ak:
	l = 0
	goto k
am:
	l = 0
	goto k
an:
	ar = 23285296
	goto ao
}
func Fn12808(m *base.Module, l0 int32) int32 {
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
	x = Fn12808(m, l0)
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
	s = Fn12796(m, l0)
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
func Fn12890(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, c, g, r, d, i, s, j, t, k, u, v, h, l, n, o int32
	var p, b, w, x, e, y, f int32
	q = m.G0
	c = q - 16
	m.G0 = c
	g = Fn12891(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g&-1024 != 55296 {
		f = g
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if s != 92 {
		h = i
		goto c
	}
	j = d + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if t != 117 {
		h = j
		goto c
	}
	k = Fn12891(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if k&-1024 == 56320 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = v
c:
	l = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 8473601
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = -1
	b = 0
	w = Fn12280(m, b, b, b, b, b, 14, l, 3, b, o, n, b, h-n, 9314194, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 0 <= w {
		f = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	e = 0
	Fn12269(m, e, e, e, 14, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = p
b:
	m.G0 = c + 16
	return f
a:
	return 0
d:
	f = g<<10 + k - 56613888
	goto b
}
func Fn12968(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var af, ag, j, r, s, t, N, ah, O, e, f, u, ai, v, w, x int32
	var y, P, aj, Q, g, k, l, ak, R, h, al, am, S, an, ao, z int32
	var A, ap, B, aq, ar, n, o, as, T, C, at, U, V, D, au, W int32
	var b, E, av, X, Y, i, aw, ax, Z, ay, az, F, G, aA, H, aB int32
	var aC, p, q, aD, aa, I, aE, ab, ac, J, aF, ad, c, K, aG, ae int32
	var d, L, aH int32
	af = m.G0
	m.G0 = af - 32
	ag = m.G0
	if ag < 0 {
		goto r
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == r {
		goto s
	}
	if j == 0 {
		goto t
	}
	if r == 0 {
		goto u
	}
	s = j
	t = r
v:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if N != ah {
		goto w
	}
	O = 1
	if N != 0 {
		s = s + O
		t = t + O
		goto v
	}
	e = 1
e:
	if e != 0 {
		goto i
	}
	L = 0
j:
	aH = m.G0
	m.G0 = aH + 32
	return L
r:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ai == 0 {
		goto x
	}
	v = 0
	if u == v {
		d = v
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if f == w {
		goto y
	}
	if f == 0 {
		goto z
	}
	if w == 0 {
		goto A
	}
	x = f
	y = w
B:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if P != aj {
		goto C
	}
	Q = 1
	if P != 0 {
		x = x + Q
		y = y + Q
		goto B
	}
	g = 1
f:
	if g == 0 {
		d = v
		goto a
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if k == 0 {
		goto g
	}
	l = 0
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	switch ak - 2 {
	case 0:
		goto D
	default:
		d = l
	case 15:
		goto E
	}
a:
	L = d
	goto j
s:
	e = 1
	goto e
t:
	e = 0
	goto e
u:
	e = 0
	goto e
w:
	e = 0
	goto e
x:
	if u == 0 {
		goto k
	}
	L = 0
	goto j
y:
	g = 1
	goto f
z:
	g = 0
	goto f
A:
	g = 0
	goto f
C:
	g = 0
	goto f
g:
	d = 1
	goto a
E:
	Y = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if Y == 0 {
		d = l
		goto a
	}
	i = Y
F:
	aw = m.G0
	m.G0 = aw - 32
	ax = m.G0
	if ax < 0 {
		goto G
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if Z == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = Fn12692(m, Z, ay)
	a = m.M
	if az != 0 {
		goto l
	}
	K = 0
m:
	aG = m.G0
	m.G0 = aG + 32
	if K != 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if ae != 0 {
		i = ae
		goto F
	}
	d = l
	goto a
D:
	R = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if R == 0 {
		goto g
	}
	h = R
H:
	al = m.G0
	m.G0 = al - 32
	am = m.G0
	if am < 0 {
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if S == 0 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = Fn12692(m, S, an)
	a = m.M
	if ao != 0 {
		goto n
	}
	E = 0
o:
	av = m.G0
	m.G0 = av + 32
	if E != 0 {
		d = l
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if X != 0 {
		h = X
		goto H
	}
	goto g
I:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if z == 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ap == 0 {
		goto J
	}
	B = 0
	if A == B {
		b = B
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ar = Fn12692(m, z, aq)
	a = m.M
	if ar == 0 {
		b = B
		goto b
	}
p:
	n = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if n == 0 {
		goto h
	}
	o = 0
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	switch as - 2 {
	case 0:
		goto K
	default:
		b = o
	case 15:
		goto L
	}
b:
	E = b
	goto o
J:
	if A == 0 {
		goto p
	}
	E = 0
	goto o
h:
	b = 1
	goto b
L:
	V = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if V == 0 {
		b = o
		goto b
	}
	D = V
M:
	au = Fn12968(m, D, l1)
	a = m.M
	if au != 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(D)+32))
	if W != 0 {
		D = W
		goto M
	}
	b = o
	goto b
K:
	T = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if T == 0 {
		goto h
	}
	C = T
N:
	at = Fn12968(m, C, l1)
	a = m.M
	if at != 0 {
		b = o
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(C)+32))
	if U != 0 {
		C = U
		goto N
	}
	goto h
G:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if F == 0 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aA == 0 {
		goto O
	}
	H = 0
	if G == H {
		c = H
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aC = Fn12692(m, F, aB)
	a = m.M
	if aC == 0 {
		c = H
		goto c
	}
q:
	p = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if p == 0 {
		goto d
	}
	q = 0
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	switch aD - 2 {
	case 0:
		goto P
	default:
		c = q
	case 15:
		goto Q
	}
c:
	K = c
	goto m
O:
	if G == 0 {
		goto q
	}
	K = 0
	goto m
d:
	c = 1
	goto c
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if ac == 0 {
		c = q
		goto c
	}
	J = ac
R:
	aF = Fn12968(m, J, l1)
	a = m.M
	if aF != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(J)+32))
	if ad != 0 {
		J = ad
		goto R
	}
	c = q
	goto c
P:
	aa = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if aa == 0 {
		goto d
	}
	I = aa
S:
	aE = Fn12968(m, I, l1)
	a = m.M
	if aE != 0 {
		c = q
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if ab != 0 {
		I = ab
		goto S
	}
	goto d
	goto d
}
func Fn13013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var c, o, d, p, q, g, r, s, t, e, h, f, u, v, i, j int32
	var b, w, x, y, z, A, B, k, l, n, C int32
	c = 0
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 != 0 {
		goto c
	}
	e = c
	h = c
	f = 0
d:
	if f|e == 0 {
		goto e
	}
	i = f
	j = h
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l8
	b = 0
	w = Fn12272(m, e, i, j, l0, l1, 16, l2, l3, b, b, l4, l5, l6, b, b, l7, l8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 0 <= w {
		goto b
	}
	if l0 != 0 {
		goto g
	}
	k = 0
	l = c
	n = 0
h:
	Fn12269(m, n, l, k, 16, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 2 {
		goto b
	}
	if l3 != 1 {
		goto i
	}
	g = 12
j:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	e = r
	h = s
	f = t
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q + 1
	g = 8
	goto j
e:
	u = *(*int32)(unsafe.Add(a, _consts[149]))
	v = *(*int32)(unsafe.Add(a, _consts[150]))
	i = v
	j = u
	goto f
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = z
	l = A
	n = B
	goto h
}
func Fn13020(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, p, b, q, r, c, s, i, j, k, t, u, v, w, l, x int32
	var y, z, A, B, n, C, D, d, e, f, g, E, o, F, G, H int32
	var I int32
	h = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn13006(m, b+12, l0, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i != 0 {
		goto f
	}
	if c != 0 {
		e = h
		f = c
		goto b
	}
	A = Fn12703(m, 0, 9247502)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = A
c:
	e = d
	f = d
b:
	g = 0
	Fn12997(m, l0, 2, 3035, l1, g, 9343353, s, f, g, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o != 0 {
		goto g
	}
h:
	if e != 0 {
		goto i
	}
d:
	m.G0 = b + 16
	return
a:
	return
e:
	C = Fn12703(m, n, 9247502)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = C
	goto c
f:
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j == 0 {
		goto j
	}
	t = Fn12689(m, 8389274)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn12703(m, t, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = Fn12703(m, v, 8389020)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		n = l
		goto e
	}
	y = Fn12703(m, l, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = y
	goto c
j:
	k = 0
	if c != 0 {
		e = k
		f = c
		goto b
	}
	n = k
	goto e
g:
	F = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[F].(func(*base.Module, int32))(m, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto h
i:
	H = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[H].(func(*base.Module, int32))(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn13042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var o, c, p, q, g, b, h, r, i, s, t, u, v, j, w, x int32
	var y, k, z, A, e, l, f, d, B, n, C, D, E, F int32
	_ = p
	o = m.G0
	c = o - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	p = Fn13005(m, c+28, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if l7 == 0 {
		goto e
	}
	h = l7
f:
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if l5 == 0 {
		goto g
	}
	s = Fn12689(m, 8389274)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = Fn12703(m, s, l5)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	j = Fn12703(m, u, 8389020)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if l4 == 0 {
		k = j
		goto c
	}
	x = Fn12703(m, j, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = x
h:
	l = e
	f = e
i:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c+16))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	Fn13013(m, l0, l2, 3004, 2, d, d, d, 9341319, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if n != 0 {
		goto j
	}
k:
	if f != 0 {
		goto l
	}
d:
	m.G0 = c + 32
	return
b:
	return
e:
	switch l6 - 1 {
	case 0, 3:
		g = 8650675
		goto m
	case 1:
		goto n
	case 2, 8, 9, 10, 11, 12, 18, 19, 20:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	case 7:
		goto s
	case 13:
		goto t
	case 14:
		goto u
	case 15:
		goto v
	case 16:
		goto w
	case 17:
		goto x
	case 21:
		goto y
	case 22:
		goto z
	case 23:
		goto A
	case 24:
		goto B
	case 25:
		goto C
	default:
	}
	switch l6 - 2000 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
o:
	g = 8463366
m:
	b = g
a:
	h = b
	goto f
E:
	b = 8651692
	goto a
D:
	b = 8872065
	goto a
n:
	b = 9228615
	goto a
A:
	b = 8458368
	goto a
z:
	b = 8458344
	goto a
y:
	b = 8458395
	goto a
B:
	b = 8836371
	goto a
s:
	b = 9237283
	goto a
r:
	b = 9239795
	goto a
q:
	b = 9239772
	goto a
x:
	b = 8661463
	goto a
v:
	b = 8650280
	goto a
w:
	b = 8650257
	goto a
u:
	b = 8661484
	goto a
C:
	b = 8797997
	goto a
t:
	b = 8661443
	goto a
p:
	b = 8650389
	goto a
c:
	z = Fn12703(m, k, 9247502)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	e = z
	goto h
g:
	i = 0
	if l4 != 0 {
		l = l4
		f = i
		goto i
	}
	k = i
	goto c
j:
	C = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[C].(func(*base.Module, int32))(m, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto k
l:
	E = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[E].(func(*base.Module, int32))(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn13133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, o, p, f, q, g, r, s, b, t, u, v, w, x, h, y int32
	var z, c, A, B, i, C, D, E, j, F, k, G, H, l, d, I int32
	var e, J, K, L int32
	n = Fn12689(m, 9273729)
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
	g = 8593507
d:
	r = Fn12703(m, n, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = Fn12703(m, r, 8876586)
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
	y = Fn12703(m, h, 8689505)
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
	C = Fn12703(m, i, 9273728)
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
	k = 8593507
l:
	G = Fn12703(m, C, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l5 != 0 {
		goto m
	}
	l = 9273729
n:
	d = Fn12703(m, G, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = 0
	Fn13022(m, l0, 1717, l1, 0, d, e, e, e)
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
	q = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[151])))
	g = q
	goto d
e:
	w = Fn12703(m, b, 8632920)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto g
f:
	u = Fn12703(m, b, 8689516)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
	goto h
i:
	A = Fn12703(m, c, 8632917)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = A
	goto j
k:
	F = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[151])))
	k = F
	goto l
m:
	l = 8813360
	goto n
o:
	K = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[K].(func(*base.Module, int32))(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13151(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, p, b, q, r, g, s, h, d, j, t, u, v, w, k, x int32
	var y, z, l, c, A, n, B, C, e, i, D, E, F, o, G, H int32
	f = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	Fn13006(m, b+12, l0, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = Fn12703(m, r, 9343355)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = 0
	if l2 == h {
		l = f
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if j == 0 {
		goto f
	}
	t = Fn12689(m, 8389274)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn12703(m, t, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = Fn12703(m, v, 8389020)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		n = k
		goto c
	}
	y = Fn12703(m, k, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = y
g:
	i = 0
	Fn12997(m, l0, 2, l1, h, h, g, e, i, i, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[E].(func(*base.Module, int32))(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o != 0 {
		goto h
	}
e:
	m.G0 = b + 16
	return
a:
	return
c:
	B = Fn12703(m, n, 9247502)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B
	goto g
b:
	c = 0
	Fn12997(m, l0, 2, l1, c, c, g, l, c, c, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
f:
	if d != 0 {
		l = d
		goto b
	}
	n = 0
	goto c
h:
	G = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[G].(func(*base.Module, int32))(m, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn13201(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, s, i, t, u, d, v, e, w, j, x, y, f, z, g int32
	var A, k, B, l, C, n, D, o, E, F, p, G, H, q, I, J int32
	var r, K, b int32
	h = 0
	c = -1
	if l0 == h {
		b = c
		goto a
	}
	if l1 == 0 {
		b = c
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if s == 0 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
e:
	if d == 0 {
		b = c
		goto a
	}
	if d == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = v
g:
	if e == 0 {
		b = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch w - 1 {
	case 0:
		n = h
		goto c
	case 1:
		goto h
	default:
		b = c
	}
a:
	return b
d:
	d = 0
	goto e
f:
	e = 0
	goto g
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = Fn12685(m, D, 9300121)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if o < 0 {
		b = c
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = Fn12685(m, F, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if p < 0 {
		b = c
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = Fn12685(m, H, 9156951)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if q < 0 {
		b = c
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = Fn12653(m, J, 1, l0+28)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if r < 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 2
	b = n + o + p + q + r
	goto a
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
j:
	if f == 0 {
		b = c
		goto a
	}
	if f == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = z
l:
	if g == 0 {
		b = c
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if A != 2 {
		b = c
		goto a
	}
	k = 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = Fn12653(m, B, k, l0+28)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if l < 0 {
		b = c
		goto a
	}
	n = l
	goto c
i:
	f = 0
	goto j
k:
	g = 0
	goto l
b:
	return 0
}
func Fn13249(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, g, b, h, i, j, e, k, l, n, o, f, p, q, r, s int32
	var t, u, c int32
	var v, w, x, y, z, A int64
	d = 0
	if l0 == d {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[131]))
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
	t = *(*int32)(unsafe.Add(a, _consts[19]))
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
	f = Fn13243(m, 0, o)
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
	e = Fn12689(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, _consts[19]))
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
	q = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[q].(func(*base.Module, int32))(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
}
func Fn13340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, c, s, b, t, f, g, u, v, h, w, x, i, j, e, k int32
	var y, z, l, n, o, p, q, d, A, B, C int32
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
		goto c
	}
	Fn12271(m, b+136)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 13
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = Fn12689(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = h
	if h == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = x - i
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(e)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = k
	y = *(*int32)(unsafe.Add(a, uint32(e)+128))
	z = *(*int32)(unsafe.Add(a, uint32(e)+132))
	l = y
	n = i
	o = j
	p = k
	q = z
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	d = 0
	A = Fn12280(m, q, d, l, d, p, 13, l1, 2, d, l3, n, d, o, l2, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if 0 <= A {
		goto b
	}
d:
	Fn13228(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = 0
	l = g
	n = f
	o = t - f
	p = 0
	q = g
	goto e
a:
	return
}
func Fn13438(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	switch l1 - 6 {
	case 0:
		goto b
	default:
		b = 0
	case 47:
		goto c
	case 57:
		goto d
	case 66:
		goto e
	case 69:
		goto f
	case 70:
		goto g
	case 71:
		goto h
	case 73:
		goto i
	}
j:
	return b
a:
	b = 1
	goto j
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = l2
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+528)) = l2
	f = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	*(*int32)(unsafe.Add(a, uint32(l0)+576)) = f | 32
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = l2
	e = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	*(*int32)(unsafe.Add(a, uint32(l0)+576)) = e | 32
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+524)) = l2
	d = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	*(*int32)(unsafe.Add(a, uint32(l0)+576)) = d | 32
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = l2
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = l2
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l2
	goto a
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	goto a
}
func Fn13442(m *base.Module, l0 int32) int32 {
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
	Fn13457(m, l0, i, 0)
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
func Fn13615(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, v, w, j, x, y, k, b, z, l, A, B, c, C, n, D int32
	var E, F, G, H, o, p, e, q, g, I, J, K, h, L, r, s int32
	var N, t, O, P, i, Q, d, u, R int32
	f = 0
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < f {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != 0 {
		goto e
	}
	k = 1
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b != 0 {
		goto g
	}
	u = k
h:
	R = m.G0
	m.G0 = R + 32
	return base.B2i32(0 < u)
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	x = Fn13568(m, j, l1)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		k = x
		goto f
	}
a:
	return 0
g:
	if b == 0 {
		d = f
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if z != 0 {
		d = f
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = *(*int32)(unsafe.Add(a, uint32(b)+1008))
	B = *(*int32)(unsafe.Add(a, uint32(b)+1784))
	c = Fn13503(m, l, A, b+1000, b+1004, l1, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c == 0 {
		d = f
		goto b
	}
	n = 1
	D = *(*int32)(unsafe.Add(a, uint32(l)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+104))
	F = m.T0[E].(func(*base.Module) int32)(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F <= 0 {
		d = n
		goto b
	}
	if c == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	o = H
j:
	if 0 < o {
		goto k
	}
l:
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15027(m, 8988676, 3587, 8441985)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 20, 185, i, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = i
b:
	u = d
	goto h
i:
	o = -1
	goto j
k:
	p = 0
	e = p
	q = p
m:
	g = 0
	if c == g {
		h = g
		goto c
	}
	if e < 0 {
		h = g
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I <= e {
		h = g
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J+e<<2)))
	h = K
c:
	L = *(*int32)(unsafe.Add(a, uint32(h)+32))
	r = q + base.B2i32(L < 772)
	s = e + 1
	if c == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	t = N
o:
	if s < t {
		e = s
		q = r
		goto m
	}
	if r != 0 {
		d = n
		goto b
	}
	goto l
n:
	t = -1
	goto o
}
func Fn13620(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, i, p, j, q, r, s, t, u, v, w, x, c, k, b int32
	var l, n, f, e, d, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto f
	}
	i = h + 8
g:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	q = Fn28015(m, 8818615, l1)
	a = m.M
	if q == 0 {
		c = 23321552
		goto a
	}
	r = Fn28015(m, 9184970, l1)
	a = m.M
	if r == 0 {
		c = 23321560
		goto a
	}
	s = Fn28015(m, 9197393, l1)
	a = m.M
	if s == 0 {
		c = 23321568
		goto a
	}
	t = Fn28015(m, 9206613, l1)
	a = m.M
	if t == 0 {
		c = 23321576
		goto a
	}
	u = Fn28015(m, 9196652, l1)
	a = m.M
	if u == 0 {
		c = 23321584
		goto a
	}
	v = Fn28015(m, 9189185, l1)
	a = m.M
	if v == 0 {
		c = 23321592
		goto a
	}
	w = Fn28015(m, 9197392, l1)
	a = m.M
	if w == 0 {
		c = 23321600
		goto a
	}
	x = Fn28015(m, 9196651, l1)
	a = m.M
	if x != 0 {
		goto h
	}
	c = 23321608
a:
	k = 0
	b = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k <= b {
		goto i
	}
	o = k
j:
	return o
e:
	i = g + 4
	goto g
f:
	return 0
h:
	return 0
i:
	l = 0
	if b == l {
		goto k
	}
	n = b - 769
	if uint32(b-65277) < 3 {
		goto d
	}
	if uint32(n) < 4 {
		goto d
	}
	if b != 256 {
		d = l
		goto b
	}
d:
	f = 1
	if j != 131071 {
		goto l
	}
	if uint32(b-65277) < 3 {
		e = b
		goto c
	}
	if b != 256 {
		d = f
		goto b
	}
	e = b
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	d = 1
b:
	o = d
	goto j
k:
	e = 0
	goto c
l:
	if j != 65536 {
		d = f
		goto b
	}
	if uint32(n) < 4 {
		e = b
		goto c
	}
	d = f
	goto b
}
func Fn13806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var j, k, c, g, l, n, o, p, q, r, h, s, b, t, d, e int32
	var u, v, w, x, y, z, f, i, A int32
	var B int64
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+2432))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2428))
	if uint32(g) <= uint32(c) {
		goto e
	}
	b = l0 + c*44
	t = *(*int32)(unsafe.Add(a, uint32(b)+1020))
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+2432)) = c + d
	e = b + 1020
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	u = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(b)+1036))
	w = *(*int32)(unsafe.Add(a, uint32(b)+1028))
	*(*int32)(unsafe.Add(a, uint32(l5))) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+1040))
	*(*int32)(unsafe.Add(a, uint32(l4))) = v + x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if y == 0 {
		f = d
		goto b
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(e)+32)))
	*(*uint16)(unsafe.Add(a, uint32(l6))) = uint16(z)
	B = *(*int64)(unsafe.Add(a, uint32(e)+34))
	*(*int64)(unsafe.Add(a, uint32(l7))) = B
	f = d
b:
	i = f
f:
	A = m.G0
	m.G0 = A + 32
	return i
c:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	if g != l {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	h = m.T0[r].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h == 1 {
		goto d
	}
	f = h
	goto b
g:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8980751, 1083, 8878793)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 321)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		i = -2
		goto f
	}
a:
	return 0
}
func Fn13894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, b, k, t, h, u, v, w, x, i, j, l, y, z, n, A int32
	var B, o, C, D, E, F, p, G, f, g, H, I, J, K, q, L int32
	var N, O, P, Q, R, c, d, S, T, r, U, e int32
	s = m.G0
	b = s - 16
	m.G0 = b
	k = Fn14039(m, l0, b+4, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if k != 0 {
		c = 270
		d = k
		goto b
	}
	h = 2
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = Fn13895(m, l0, h, u, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		e = h
		goto c
	}
	i = b + 12
	j = b + 8
	l = *(*int32)(unsafe.Add(a, uint32(l0)+2144))
	if l != 0 {
		goto f
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2012)))
	if z&16 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 23323631
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C == 0 {
		e = h
		goto c
	}
	if l2 != 128 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if D != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if E == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	if F != 0 {
		goto d
	}
	p = Fn13848(m, l0, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if uint32(p) < 2 {
		e = p
		goto c
	}
d:
	f = 786691
	g = 289
	H = Fn15949(m, l1, 11, 2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		c = g
		d = f
		goto b
	}
	J = Fn15938(m, l1, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		c = g
		d = f
		goto b
	}
	q = 1
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = Fn15952(m, l1, L, N, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		c = g
		d = f
		goto b
	}
	Q = Fn15939(m, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		e = q
		goto c
	}
	c = g
	d = f
b:
	Fn15026(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15027(m, 8976935, c, 8509278)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = 0
	Fn13998(m, l0, 80, d, r, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = 0
c:
	m.G0 = b + 16
	return e
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	y = *(*int32)(unsafe.Add(a, uint32(l0)+2140))
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(i))) = 23323628
	n = 3
	A = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+18)))
	if B&n != 0 {
		goto h
	}
	o = n
i:
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	goto e
h:
	o = 2
	goto i
}
func Fn13951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, b, g, e, l, n, c, o, h, p, q, f, r, s, t, i int32
	var u, v, w, x, j, y, d int32
	k = m.G0
	b = k - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(g) < 2 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	c = l<<8 | n
	if g-2 != c {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	h = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + c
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
	Fn15027(m, 8979220, 317, 8536912)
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
	if s == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if t == 0 {
		goto d
	}
	d = 1
	goto b
a:
	return 0
d:
	i = 0
	u = Fn13727(m, l0, b+4, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto f
	}
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8979220, 328, 8536912)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	Fn13998(m, l0, 50, 110, j, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = i
	goto b
f:
	d = 1
	goto b
}
func Fn13984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, b, e, t, u, f, v, w, x, g, h, i, y, z, A, j int32
	var B, C, D, c, k, E, F, l, G, H, I, n, o, p, J, K int32
	var L, N, O, P, Q, R, q, S, T, U, V, W, X, d, Y, r int32
	var Z int64
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2281)))
	if s != 2 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+1952))
	if b&1 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(e)+116))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+40)))
	if u&8 != 0 {
		goto c
	}
	if b&8 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f < 772 {
		goto c
	}
	if f == 65536 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if v != 3 {
		goto b
	}
c:
	if b&4 != 0 {
		goto j
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	g = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if g&80 != 0 {
		goto b
	}
	h = 1
	if base.B2i32(g&4 == 0)|int32(uint32(b&2)>>(uint(h)%32)) != 0 {
		i = h
		goto l
	}
b:
	i = 0
l:
	if i == 0 {
		goto m
	}
n:
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8979220, 2297, 8808712)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	Fn13998(m, l0, 43, 110, j, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2280)))
	if C == 0 {
		goto o
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+1952))
	if c&1 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(k)+116))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+40)))
	if F&8 != 0 {
		goto e
	}
	if c&8 == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l < 772 {
		goto e
	}
	if l == 65536 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if G != 3 {
		goto d
	}
e:
	if c&4 != 0 {
		goto p
	}
q:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	n = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if n&80 != 0 {
		goto d
	}
	o = 1
	if base.B2i32(n&4 == 0)|int32(uint32(c&2)>>(uint(o)%32)) != 0 {
		p = o
		goto r
	}
d:
	p = 0
r:
	if p == 0 {
		goto s
	}
h:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2281)))
	if K != 1 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[152])))
	if L != 0 {
		goto t
	}
i:
	N = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2280)) = uint16(N)
	return 2
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+2632))
	if 0 < w {
		goto b
	}
	goto k
m:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if y != 2 {
		goto g
	}
	goto n
a:
	return 0
o:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+2281)) = uint8(D)
	return 2
t:
	O = Fn15949(m, l1, 19, 2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto f
	}
	Q = Fn15938(m, l1, 2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto f
	}
	q = 1
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+2280)))
	S = Fn15949(m, l1, Z, q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto f
	}
	U = Fn15939(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		r = q
		goto u
	}
f:
	Fn15026(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15027(m, 8979220, 2323, 8808712)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = 0
	Fn13998(m, l0, 80, 786691, d, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	r = d
u:
	return r
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+2632))
	if 0 < H {
		goto d
	}
	goto q
s:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if J != 2 {
		goto i
	}
	goto h
	goto h
}
func Fn14061(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, e, o, p, f, c, g, b, d, q, r, s, t, h, i int32
	var u, v, w, x, j, k, y int32
	if l1 != 771 {
		goto e
	}
	l = Fn14059(m, l0, 772, 0)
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
	c = 23328560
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
	w = Fn14038(m, l0, u)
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
	c = 23328496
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
func Fn14080(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, i, j, c, k, d, l, n, e, o, p, q, r, f, s, t int32
	var u, v, w, x, g, y, z, A, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+720))
	if b == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(d)+116))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+40)))
	if n&8 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e < 772 {
		goto b
	}
	if e == 65536 {
		goto b
	}
	o = Fn15949(m, l1, 0, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8979249, 4176, 8794261)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn13998(m, l0, 80, 786691, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
e:
	Fn15026(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15027(m, 8979249, 4167, 8794261)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	Fn13998(m, l0, 80, 786691, c, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return 0
	}
a:
	return 0
b:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2282)))
	switch t {
	case 0:
		goto f
	default:
	case 2:
		goto g
	}
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8979249, 4193, 8794261)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	Fn13998(m, l0, 80, 786691, g, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
c:
	return h
d:
	h = 1
	goto c
f:
	z = Fn14054(m, l0, l1, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		h = 0
		goto c
	}
	goto d
g:
	u = Fn14053(m, l0, l1, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto d
	}
	return 0
}
func Fn14495(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = Fn14486(m, l0, l0, b)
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
	E = Fn14390(m, A, D, z)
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
func Fn14596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, c, e, n, o, h, f, p, q, i, d, j, g, k, r, s int32
	var t, u, v, w, x, y, b int32
	l = m.G0
	c = l - 16
	m.G0 = c
	if 21 <= l1 {
		goto e
	}
	f = l1
f:
	p = Fn14309(m, l0, 23350928, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != f {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	d = 0
	j = base.B2i32(i&64 == d) & base.B2i32(l2 != d)
	g = base.B2i32(i&256 == d) & base.B2i32(l3 != d)
	if g != 0 {
		goto d
	}
	if j != 0 {
		goto d
	}
	b = 1
b:
	m.G0 = c + 16
	return b
e:
	e = l1
h:
	n = Fn14309(m, l0, 23350928, 20)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 20 {
		goto i
	}
	h = e - 20
	if 40 < e {
		e = h
		goto h
	}
	f = h
	goto f
a:
	return 0
i:
	b = 0
	goto b
g:
	b = 0
	goto b
d:
	if j != 0 {
		goto j
	}
	if g == 0 {
		goto c
	}
	v = Fn14312(m, l0, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if !(0 < v) {
		b = 0
		goto b
	}
c:
	x = Fn14309(m, l0, 9299296, 2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = base.B2i32(x == 2)
	goto b
j:
	k = 0
	r = Fn14312(m, l0, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r <= 0 {
		b = k
		goto b
	}
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	t = Fn14335(m, l0, 9234928, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if 0 < t {
		goto c
	}
	b = k
	goto b
}
func Fn14633(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn16144(m, s)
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
	g = Fn16512(m, f)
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
	E = Fn16897(m, C, D, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn16595(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	return o
h:
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8988330, 507, 8552609)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 46, 152, r, r)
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
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 9572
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
func Fn14726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, o, b, p, q, g, r, h, s, i, t, c, j, u, v, w int32
	var x, k, l, n, y, d, e, z, A, B, C int32
	f = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	g = Fn15101(m, p, 9173235, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h != 0 {
		goto e
	}
f:
	i = Fn15905(m, 32, 8974820, 229)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if i != 0 {
		c = i
		goto c
	}
	d = 0
	e = f
b:
	Fn15079(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15908(m, d, 8974820, 252)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15908(m, B, 8974820, 253)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		m.G0 = b + 16
		return e
	}
a:
	return 0
d:
	d = 0
	e = f
	goto b
c:
	j = Fn17068(m, l1, b+12)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if j <= 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = Fn15099(m, v, j, c, b+8, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto h
	}
	k = 1
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c == n {
		d = l
		e = k
		goto b
	}
	Fn15908(m, n, 8974820, 243)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 32
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	d = l
	e = k
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 31 < uint32(s) {
		c = h
		goto c
	}
	goto f
g:
	d = c
	e = f
	goto b
h:
	d = c
	e = f
	goto b
}
func Fn14751(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, B, b, C, D, E, d, F, G, H, I, i, s, j, k int32
	var J, K, l, n, L, e, t, u, N, O, o, v, p, P, w, x int32
	var y, c, Q, f, q, R, z, r, A int32
	_ = B
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	B = base.B2i32(g < h)
	if g < h {
		goto a
	}
	b = l1
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = Fn14412(m, l0, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if D == 0 {
		goto d
	}
	if g < h {
		goto e
	}
	d = l2
f:
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F <= 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	i = G
	s = 0
	j = H
	k = I
h:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(i))) = J ^ K
	l = 4
	n = s + 1
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n < L {
		i = i + l
		s = n
		j = j + l
		k = k + l
		goto h
	}
	e = n
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e < t {
		goto j
	}
	c = t
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	if 0 < c {
		goto l
	}
	A = c
m:
	if A == 0 {
		goto n
	}
o:
	return 1
a:
	b = l2
	goto b
c:
	return 0
d:
	return 0
e:
	d = l1
	goto f
g:
	e = 0
	goto i
j:
	u = e << 2
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = u + N
	v = e
	p = O + u
p:
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	w = 4
	x = v + 1
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if x < y {
		o = o + w
		v = x
		p = p + w
		goto p
	}
	c = y
	goto k
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = c
	q = Q + c<<2 - 4
q:
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if R != 0 {
		r = f
		goto r
	}
	z = 1
	if z < f {
		f = f - z
		q = q - 4
		goto q
	}
	r = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	A = r
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto o
}
func Fn14801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, f, l, e, c, n, o, p, g, q, r, s, t, u int32
	var b, v, w, x, y, z, d, A, h, B, C int32
	if l1 != 0 {
		goto c
	}
d:
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8990280, 1105, 8517601)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 16, 786690, f, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
e:
	if l0 != 0 {
		goto f
	}
g:
	c = Fn14823(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	r = Fn14797(m, c+8, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		b = c
		goto b
	}
	if l0 == 0 {
		h = c
		goto i
	}
	d = c
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A == d {
		goto k
	}
	h = d
i:
	Fn14824(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
c:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i != 0 {
		goto e
	}
	goto d
a:
	return 0
k:
	C = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = C + 1
	return 0
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if w == 1172 {
		goto l
	}
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z + 1
	if l0 != 0 {
		goto n
	}
o:
	return b
p:
	t = Fn14797(m, e+8, l1, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		d = e
		goto j
	}
	b = e
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto p
	}
	goto g
h:
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8990280, 1111, 8517601)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 16, 524304, g, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x | 4
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y + 1
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	goto o
}
func Fn14927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, i, j, k, l, c, n, o, p, f, q, d, g, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, e, L, b, N int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto h
	}
	if l1 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = Fn14411(m, l1, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto d
	}
	b = 0
b:
	N = m.G0
	m.G0 = N + 32
	return b
h:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = 0
	if l2|l3 == c {
		e = c
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+148))
	if o != 0 {
		goto i
	}
	if l2 == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	E = Fn14411(m, l2, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto e
	}
	Fn14383(m, 0)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		b = 0
		goto b
	}
a:
	return 0
c:
	Fn14383(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	b = 1
	goto b
i:
	if l4 != 0 {
		d = c
		g = l4
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	f = Fn14379(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f != 0 {
		d = f
		g = f
		goto f
	}
	b = 0
	goto b
f:
	if l2 == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+148))
	u = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l2, r, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto g
	}
	Fn14383(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = 0
	goto b
g:
	if l3 == 0 {
		e = d
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+148))
	A = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l3, x, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		e = d
		goto c
	}
	Fn14383(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = 0
	goto b
e:
	if l3 == 0 {
		e = c
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	I = Fn14411(m, l3, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		e = c
		goto c
	}
	Fn14383(m, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = 0
	goto b
}
func Fn15056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, d, s, t, g, u, e, h, b, i, j, k, c, v, l, w int32
	var x, y, z, A, n, B, C, o, p, q, D, E, r, F int32
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(f) < uint32(d) {
		goto b
	}
	e = f - d
	if e != 0 {
		goto c
	}
	h = 1
d:
	if h != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8989805, 129, 8609545)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 32, 786691, r, r)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return -1
b:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8989805, 123, 8609545)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 32, 786691, g, g)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		return -1
	}
a:
	return 0
c:
	h = l2
	goto d
e:
	if e != 0 {
		goto f
	}
g:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = q
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	return 1
f:
	b = e
	i = d
h:
	j = 2147483647
	if uint32(j) <= uint32(b) {
		goto i
	}
	k = b
j:
	c = Fn14309(m, l1, l2+i, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c <= 0 {
		goto k
	}
	if uint32(b) < uint32(c) {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	o = C + c
	*(*int32)(unsafe.Add(a, uint32(l4))) = o
	p = b - c
	if p != 0 {
		b = p
		i = o
		goto h
	}
	goto g
i:
	k = j
	goto j
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	w = *(*int32)(unsafe.Add(a, uint32(l)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	y = *(*int32)(unsafe.Add(a, uint32(l)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x | y&15
	return c
l:
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8989805, 143, 8609545)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 32, 786691, n, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return -1
}
func Fn15106(m *base.Module, l0 int32) int32 {
	e := m.M
	var c, a, d, b int32
	c = 0
	if l0 <= 987 {
		goto c
	}
	switch l0 - 1102 {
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
	switch l0 - 988 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	switch l0 - 1193 {
	case 0:
		goto j
	case 1:
		goto k
	default:
		b = c
	}
b:
	return b
a:
	d = *(*int32)(unsafe.Add(e, uint32(a)))
	b = d
	goto b
k:
	a = 23374192
	goto a
j:
	a = 23374184
	goto a
g:
	a = 23374176
	goto a
f:
	a = 23374168
	goto a
e:
	a = 23374160
	goto a
d:
	a = 23374152
	goto a
i:
	a = 23374144
	goto a
h:
	a = 23374136
	goto a
l:
	a = 23374128
	goto a
m:
	a = 23374120
	goto a
n:
	a = 23374112
	goto a
o:
	a = 23374104
	goto a
p:
	a = 23374096
	goto a
q:
	a = 23374088
	goto a
c:
	switch l0 - 797 {
	case 0:
		goto q
	case 1:
		goto p
	case 2:
		goto o
	case 3:
		goto n
	case 4:
		goto m
	case 5, 6, 7, 8, 9, 10, 11, 12:
		b = c
		goto b
	case 13:
		goto l
	default:
	}
	if l0 == 163 {
		a = 23374080
		goto a
	}
	b = c
	goto b
}
func Fn15112(m *base.Module, l0 int32) int32 {
	e := m.M
	var c, a, d, b int32
	c = 0
	switch l0 - 713 {
	case 0:
		goto c
	case 1, 4, 5, 6, 7, 9, 11, 12, 15:
		b = c
		goto b
	case 2:
		goto d
	case 3:
		goto e
	case 8:
		goto f
	case 10:
		a = 23376224
		goto a
	case 13:
		goto g
	case 14:
		goto h
	case 16:
		goto i
	case 17:
		goto j
	case 18:
		goto k
	case 19:
		goto l
	case 20:
		goto m
	case 21:
		goto n
	default:
	}
	switch l0 - 409 {
	case 0:
		goto o
	default:
		b = c
	case 6:
		goto p
	}
b:
	return b
a:
	d = *(*int32)(unsafe.Add(e, uint32(a)))
	b = d
	goto b
e:
	a = 23376336
	goto a
d:
	a = 23376328
	goto a
p:
	a = 23376320
	goto a
c:
	a = 23376312
	goto a
o:
	a = 23376304
	goto a
m:
	a = 23376296
	goto a
k:
	a = 23376288
	goto a
i:
	a = 23376280
	goto a
g:
	a = 23376272
	goto a
f:
	a = 23376264
	goto a
n:
	a = 23376256
	goto a
l:
	a = 23376248
	goto a
j:
	a = 23376240
	goto a
h:
	a = 23376232
	goto a
}
func Fn15242(m *base.Module, l0 int32) int32 {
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
	b = Fn15906(m, 112, 8988757, 72)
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
	f = Fn16108(m)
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
	h = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	u = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	v = Fn15876(m, 6, b, b+88)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto g
	}
h:
	Fn15243(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
f:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8988757, 79, 8642971)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 5, 524303, g, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15908(m, b, 8988757, 80)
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
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8988757, 102, 8642971)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 5, 786693, k, k)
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
func Fn15364(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, o, b, e, p, q, r, s, h, t, i, u, c, v, j, w int32
	var f, x, y, z, k, A, B, C, l, n, D, E, F, g int32
	d = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	p = Fn15365(m, b+8, b+12, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto e
	}
	i = Fn14802(m, e, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if i <= 0 {
		f = d
		goto b
	}
	c = Fn15905(m, i, 8983728, 83)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	j = Fn14802(m, e, b+4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 < j {
		goto f
	}
	f = c
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = x
	n = f
g:
	if l == 16 {
		goto h
	}
c:
	Fn15908(m, n, 8983728, 96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = 0
d:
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
	Fn15027(m, 8983728, 77, 8865539)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 16, 524304, h, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = d
	goto d
f:
	y = Fn16134(m, 408)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = Fn17077(m, l0, y, k, A, c, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		g = 1
		goto d
	}
	l = k
	n = c
	goto g
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn14151(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn15412(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, aQ, d, h, aa, ab, ac, ad, ae, f, i, q, r, s, af int32
	var ag, aR, aS, aT, aU, aV, aW, aX, aY, ah, c, ai, aj, b, ak, t int64
	var al, g, am, e, an, ao, u, v, ap, aq, ar, w, x, as, at, au int64
	var y, z, av, aw, aZ, ax, A, ay, B, az, aA, aB, C, D, aC, aD int64
	var aE, E, F, aF, aG, G, H, I, j, J, aH, K, L, aI, N, O int64
	var aJ, P, Q, aK, R, S, aL, T, U, aM, V, W, k, l, n, aN int64
	var aO, X, Y, a0, a1, o, p, aP int64
	Z = 0
	ag = 0
	aQ = m.G0
	d = aQ - 80
	m.G0 = d
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aY
	h = d + 16
	ah = *(*int64)(unsafe.Add(a, uint32(h)+56))
	c = 56
	ai = int64(uint64(ah) >> (uint(c) % 64))
	aj = *(*int64)(unsafe.Add(a, uint32(h)))
	b = 72057594037927935
	ak = ai + aj&b
	t = ak - b
	al = t & b
	g = 1
	am = base.I64_extend_i32_u(base.B2i32(uint64(t) < uint64(ak))) - g
	e = 8
	an = am<<(uint(e)%64) | int64(uint64(t)>>(uint(c)%64))
	aa = d + 24
	ao = *(*int64)(unsafe.Add(a, uint32(aa)))
	u = an + (ao&b + int64(uint64(aj)>>(uint(c)%64)))
	v = u - b
	ap = am + base.I64_extend_i32_u(base.B2i32(uint64(u) < uint64(an))) + base.I64_extend_i32_u(base.B2i32(uint64(v) < uint64(u))) - g
	aq = ap<<(uint(e)%64) | int64(uint64(v)>>(uint(c)%64))
	ab = d + 32
	ar = *(*int64)(unsafe.Add(a, uint32(ab)))
	w = aq + (int64(uint64(ao)>>(uint(c)%64)) + ar&b)
	x = w - b
	as = ap>>(uint(c)%64) + base.I64_extend_i32_u(base.B2i32(uint64(w) < uint64(aq))) + base.I64_extend_i32_u(base.B2i32(uint64(x) < uint64(w))) - g
	at = as<<(uint(e)%64) | int64(uint64(x)>>(uint(c)%64))
	ac = d + 40
	au = *(*int64)(unsafe.Add(a, uint32(ac)))
	y = at + (au&b + int64(uint64(ar)>>(uint(c)%64)))
	z = y - b
	av = as>>(uint(c)%64) + base.I64_extend_i32_u(base.B2i32(uint64(y) < uint64(at))) + base.I64_extend_i32_u(base.B2i32(uint64(z) < uint64(y))) - g
	aw = av<<(uint(e)%64) | int64(uint64(z)>>(uint(c)%64))
	aZ = *(*int64)(unsafe.Add(a, uint32(h)+32))
	ax = aZ + ai
	A = aw + (int64(uint64(au)>>(uint(c)%64)) + ax&b)
	ay = 72057594037927934
	B = A - ay
	az = av>>(uint(c)%64) + base.I64_extend_i32_u(base.B2i32(uint64(A) < uint64(aw))) + base.I64_extend_i32_u(base.B2i32(uint64(B) < uint64(A))) - g
	aA = az<<(uint(e)%64) | int64(uint64(B)>>(uint(c)%64))
	ad = d + 56
	aB = *(*int64)(unsafe.Add(a, uint32(ad)))
	C = aA + (int64(uint64(ax)>>(uint(c)%64)) + aB&b)
	D = C - b
	aC = az>>(uint(c)%64) + base.I64_extend_i32_u(base.B2i32(uint64(C) < uint64(aA))) + base.I64_extend_i32_u(base.B2i32(uint64(D) < uint64(C))) - g
	aD = aC<<(uint(e)%64) | int64(uint64(D)>>(uint(c)%64))
	ae = d + 64
	aE = *(*int64)(unsafe.Add(a, uint32(ae)))
	E = aD + (aE&b + int64(uint64(aB)>>(uint(c)%64)))
	F = E - b
	aF = aC>>(uint(c)%64) + base.I64_extend_i32_u(base.B2i32(uint64(E) < uint64(aD))) + base.I64_extend_i32_u(base.B2i32(uint64(F) < uint64(E))) - g
	aG = aF<<(uint(e)%64) | int64(uint64(F)>>(uint(c)%64))
	G = aG + (ah&b + int64(uint64(aE)>>(uint(c)%64)))
	H = G - b
	I = (aF>>(uint(c)%64)+base.I64_extend_i32_u(base.B2i32(uint64(G) < uint64(aG)))+base.I64_extend_i32_u(base.B2i32(uint64(H) < uint64(G))))<<(uint(e)%64) | int64(uint64(H)>>(uint(c)%64)) - 256
	j = I & b
	J = al + j
	*(*int64)(unsafe.Add(a, uint32(h))) = J & b
	aH = base.I64_extend_i32_u(base.B2i32(uint64(J) < uint64(al)))<<(uint(e)%64) | int64(uint64(J)>>(uint(c)%64))
	K = aH + v&b
	L = K + j
	*(*int64)(unsafe.Add(a, uint32(aa))) = L & b
	aI = (base.I64_extend_i32_u(base.B2i32(uint64(K) < uint64(aH)))+base.I64_extend_i32_u(base.B2i32(uint64(L) < uint64(K))))<<(uint(e)%64) | int64(uint64(L)>>(uint(c)%64))
	N = aI + x&b
	O = N + j
	*(*int64)(unsafe.Add(a, uint32(ab))) = O & b
	aJ = (base.I64_extend_i32_u(base.B2i32(uint64(N) < uint64(aI)))+base.I64_extend_i32_u(base.B2i32(uint64(O) < uint64(N))))<<(uint(e)%64) | int64(uint64(O)>>(uint(c)%64))
	P = aJ + z&b
	Q = P + j
	*(*int64)(unsafe.Add(a, uint32(ac))) = Q & b
	aK = (base.I64_extend_i32_u(base.B2i32(uint64(P) < uint64(aJ)))+base.I64_extend_i32_u(base.B2i32(uint64(Q) < uint64(P))))<<(uint(e)%64) | int64(uint64(Q)>>(uint(c)%64))
	R = aK + B&b
	S = R + I&ay
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = S & b
	aL = (base.I64_extend_i32_u(base.B2i32(uint64(R) < uint64(aK)))+base.I64_extend_i32_u(base.B2i32(uint64(S) < uint64(R))))<<(uint(e)%64) | int64(uint64(S)>>(uint(c)%64))
	T = aL + D&b
	U = T + j
	*(*int64)(unsafe.Add(a, uint32(ad))) = U & b
	aM = (base.I64_extend_i32_u(base.B2i32(uint64(T) < uint64(aL)))+base.I64_extend_i32_u(base.B2i32(uint64(U) < uint64(T))))<<(uint(e)%64) | int64(uint64(U)>>(uint(c)%64))
	V = aM + F&b
	W = V + j
	*(*int64)(unsafe.Add(a, uint32(ae))) = W & b
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = ((base.I64_extend_i32_u(base.B2i32(uint64(V) < uint64(aM)))+base.I64_extend_i32_u(base.B2i32(uint64(W) < uint64(V))))<<(uint(e)%64) | int64(uint64(W)>>(uint(c)%64)) + H + I) & b
	f = 0
	k = ag
	l = ag
	i = Z
	q = Z
	for {
		if 7 < uint32(f) {
			r = f
			o = k
			p = l
			s = i
		} else {
			if 7 < uint32(i) {
				r = f
				o = k
				p = l
				s = i
			} else {
				n = *(*int64)(unsafe.Add(a, uint32(d+16+i<<3)))
				aN = 0
				if f&64 != 0 {
					X = 0
					Y = n << (uint(base.I64_extend_i32_u(f+-64)) % 64)
				} else {
					if f == 0 {
						X = n
						Y = aN
					} else {
						aO = base.I64_extend_i32_u(f)
						X = n << (uint(aO) % 64)
						Y = aN<<(uint(aO)%64) | int64(uint64(n)>>(uint(base.I64_extend_i32_u(64-f))%64))
					}
				}
				*(*int64)(unsafe.Add(a, uint32(d))) = X
				*(*int64)(unsafe.Add(a, uint32(d)+8)) = Y
				a0 = *(*int64)(unsafe.Add(a, uint32(d)+8))
				a1 = *(*int64)(unsafe.Add(a, uint32(d)))
				r = f | 56
				o = a0 | k
				p = a1 | l
				s = i + 1
			}
		}
		*(*uint8)(unsafe.Add(a, uint32(l0+q))) = uint8(p)
		aP = 8
		af = q + 1
		if af != 56 {
			f = r - 8
			k = int64(uint64(o) >> (uint(aP) % 64))
			l = o<<56 | int64(uint64(p)>>(uint(aP)%64))
			i = s
			q = af
			continue
		}
		break
		break
	}
	m.G0 = d + 80
	return
}
func Fn15448(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, n, g, b, d, o, p, q, r, s, h, t, i, c, u int32
	var v, w, j, k, x, y, l, z int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e == 0 {
		goto d
	}
	f = 32
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	switch g - 1034 {
	case 0:
		b = f
		goto b
	case 1:
		goto e
	default:
	}
	if g == 1087 {
		b = f
		goto b
	}
	b = 57
b:
	d = Fn15922(m, e+9, b, 8983828, 41)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = Fn16134(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 32
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	switch i - 1034 {
	case 0:
		c = h
		goto c
	case 1:
		goto g
	default:
	}
	if i == 1087 {
		c = h
		goto c
	}
	c = 57
c:
	u = Fn17077(m, l0, r, -1, 0, d, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto h
	}
	Fn15908(m, d, 8983828, 47)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 48
	k = 524299
i:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8983828, j, 8865556)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 16, k, l, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
d:
	j = 37
	k = 116
	goto i
e:
	b = 56
	goto b
a:
	return 0
f:
	return 0
g:
	c = 56
	goto c
h:
	return 1
}
func Fn15591(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	Fn15027(m, 8986034, d, 8724179)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	q = 0
	Fn15028(m, 6, c, q, q)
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
func Fn15593(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, b, p, q, e, i, r, f, j, c, k, l, n, L, s, t int32
	var N, O, P, u, v, Q, w, R, x, S, T, y, U, V, W, z int32
	var A, B, C, X, D, Y, E, o, d, F, G, Z, aa, H, ab, I int32
	var J, g int32
	var h int64
	K = m.G0
	b = K - 144
	m.G0 = b
	p = 1
	if l1 == 0 {
		g = p
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == 0 {
		g = p
		goto b
	}
	e = b + 4
	i = l1
	r = q
j:
	f = 0
	base.MemoryFill(m, b+40, f, int32(104))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = f
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	j = 23445568
	c = f
	k = f
k:
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	n = -1
	L = base.B2i32(l == n)
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155])))
	if L == base.B2i32(s != n) {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156])))
	if t != -1 {
		goto l
	}
m:
	if l == n {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if O == l {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if P != s {
		goto a
	}
f:
	u = j + k*40
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if v != 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if w != 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if B == 0 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157])))
	if C != 0 {
		goto q
	}
r:
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[158])))
	if D == 0 {
		goto s
	}
	Y = Fn15931(m, B, D)
	a = m.M
	if Y == 0 {
		o = u
		goto c
	}
a:
	E = c + 40
	if 1680 != E {
		c = E
		k = k + 1
		goto k
	}
	d = 0
d:
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F
	if F != 1 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if G == 0 {
		goto e
	}
	Z = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, 0, d, b+40)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if H != 0 {
		goto t
	}
h:
	I = i + 20
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J != 0 {
		i = I
		r = J
		goto j
	}
	g = Z
b:
	m.G0 = b + 144
	return g
u:
	g = -2
	goto b
e:
	goto u
c:
	d = o
	goto d
s:
	o = j + c
	goto c
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if N&t == 0 {
		goto a
	}
	goto m
n:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[159])))
	if v != Q {
		goto a
	}
	o = u
	goto c
o:
	R = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157])))
	switch R {
	case 0, 2:
	default:
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[160])))
	if x == 0 {
		goto i
	}
	S = Fn15931(m, w, x)
	a = m.M
	if S != 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = 0
	A = T
v:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	d = j + c
	goto d
i:
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[161])))
	if y == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = Fn15931(m, U, y)
	a = m.M
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	z = W
	A = 0
	goto v
p:
	d = 0
	goto d
q:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if X != C {
		goto a
	}
	goto r
g:
	return 0
t:
	Fn15908(m, H, 8986034, 719)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto g
	}
	goto h
	goto h
}
func Fn15728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, b, n, o, p, h, q, r, s, f, t, u, v, w, x, y int32
	var z, A, c, B, C, e, i, D, j, g, E, F, G, d int32
	var k, H, I int64
	_, _, _ = r, u, w
	l = m.G0
	b = l - 80
	m.G0 = b
	if l0 != 0 {
		goto c
	}
d:
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8988734, 699, 8886189)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 6, 147, h, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = -2
b:
	m.G0 = b + 80
	return d
e:
	if l2 != 0 {
		goto f
	}
	c = b + 32
	if l1 != 0 {
		goto g
	}
	e = 9357320
h:
	i = 0
	if e == i {
		j = i
		goto i
	}
	D = Fn28022(m, e)
	a = m.M
	j = D
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 8445663
	g = b + 12
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(g))) = k
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	H = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = I
	F = Fn15718(m, l0, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = F
	goto b
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n&l3 != 0 {
		goto e
	}
	goto d
a:
	return 0
f:
	r = Fn15030(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = Fn15726(m, l0, -1, l3, l4, l1, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f == -2 {
		goto j
	}
	w = Fn15033(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if f <= 0 {
		d = f
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y == 0 {
		d = 1
		goto b
	}
k:
	z = Fn15724(m, l0, -1, l3, l4, 0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
	goto b
j:
	u = Fn15031(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto k
g:
	B = Fn15176(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B
	goto h
}
func Fn15797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, i, s, t, u, j, v, c, w, x, d, l, y, n, g int32
	var e, o, z, p, A, h, k, B, C, D, E, f int32
	var F, G, q, H, I int64
	r = m.G0
	b = r - 96
	m.G0 = b
	i = Fn15501(m, l2, l0, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if i == 0 {
		goto c
	}
	c = Fn15497(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15503(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l1 == 0 {
		f = c
		goto b
	}
	if c == 0 {
		f = c
		goto b
	}
	d = b + 32
	l = 0
	if l1 == l {
		n = l
		goto d
	}
	y = Fn28022(m, l1)
	a = m.M
	n = y
d:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 8445663
	g = b + 52
	if l3 != 0 {
		goto e
	}
	h = g
f:
	k = b + 12
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	q = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(k))) = q
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = B
	H = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(h))) = I
	C = Fn15500(m, c, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 0 < C {
		f = c
		goto b
	}
	Fn15498(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = 0
b:
	m.G0 = b + 96
	return f
a:
	return 0
c:
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8982889, 401, 8792294)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 15, 524557, j, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = j
	goto b
e:
	e = b + 12
	o = 0
	if l3 == o {
		p = o
		goto g
	}
	z = Fn28022(m, l3)
	a = m.M
	p = z
g:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(e))) = 8549627
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = A
	F = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(g))) = G
	h = b + 72
	goto f
}
func Fn15805(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, f, g, u, v, w, x, c, y, h, z, A, B, i int32
	var C, j, k, b, d, l, e, D, n, E, F, G, H, I, J, K int32
	var L, o, p, N, q, O int32
	r = m.G0
	m.G0 = r - 32
	s = m.G0
	if s < 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if t != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto h
	}
	w = m.T0[f].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	h = base.I32_rem_u_s(c, y)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(h) < uint32(z) {
		goto j
	}
	i = h
k:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = C + i<<2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto c
	}
	d = k
	e = j
	b = d
	l = e
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if D != c {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n != 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, I, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o != 0 {
		d = o
		e = b + 4
		b = d
		l = e
		goto l
	}
c:
	q = 0
n:
	O = m.G0
	m.G0 = O + 32
	return q
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	goto g
h:
	u = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l1, f)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		c = u
		goto i
	}
a:
	return 0
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	B = base.I32_rem_u_s(c, A)
	i = B
	goto k
o:
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if p == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	q = N
	goto n
b:
	goto o
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, E, l1, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn15831(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, s, t, u, v, w, x, f, y, g, c, h, i, z, j int32
	var k, l, A, B, C, D, E, F, n, G, o, b, H, p, q, r int32
	d = 0
	if l0 == d {
		goto d
	}
	if l0 == 25698476 {
		goto e
	}
	A = Fn16111(m, 25698644, 10089)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		b = d
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[163]))
	if C == 0 {
		b = d
		goto b
	}
	D = Fn16111(m, 25698652, 10090)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		b = d
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[164]))
	if F == 0 {
		b = d
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[165]))
	if uint32(n) <= 255 {
		goto f
	}
	o = 0
g:
	b = o
b:
	H = int32(*(*uint8)(unsafe.Add(a, _consts[162])))
	if H&1 != 0 {
		goto h
	}
	p = b
i:
	if b != 0 {
		goto j
	}
	q = p
k:
	if l0 == q {
		goto l
	}
	r = 8433714
m:
	return r
d:
	e = 0
	s = Fn16111(m, 25698644, 10089)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		c = e
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[163]))
	if u == 0 {
		c = e
		goto c
	}
	v = Fn16111(m, 25698652, 10090)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		c = e
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[164]))
	if x == 0 {
		c = e
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[165]))
	if uint32(f) <= 255 {
		goto n
	}
	g = 0
o:
	c = g
c:
	h = 8433779
	i = 8433742
	z = int32(*(*uint8)(unsafe.Add(a, _consts[162])))
	if z&1 != 0 {
		goto p
	}
	j = i
q:
	if c != 0 {
		goto r
	}
	k = j
s:
	if c == 25698476 {
		goto t
	}
	l = k
u:
	return l
a:
	return 0
n:
	y = *(*int32)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[166])))
	g = y
	goto o
p:
	j = h
	goto q
r:
	k = i
	goto s
t:
	l = h
	goto u
e:
	return 8433779
f:
	G = *(*int32)(unsafe.Add(a, uint32(n<<3)+uint32(_consts[166])))
	o = G
	goto g
h:
	p = 25698476
	goto i
j:
	q = b
	goto k
l:
	r = 8433742
	goto m
}
func Fn15927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, c, d, f, j, k, t, u, l, v, n, w, g, o, x int32
	var h, y, z, p, A, q, i, r, B, C, s, D, E int32
	b = l0
	e = l3
	c = 0
b:
	d = e
c:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if f == 0 {
		goto d
	}
	j = d + 1
	if f == 58 {
		d = j
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if k == 0 {
		goto e
	}
	n = (k - 48) & 255
	if uint32(n) <= 54 {
		goto f
	}
	g = -1
g:
	o = (f - 48) & 255
	if uint32(o) <= 54 {
		goto h
	}
	h = -1
i:
	if g|h < 0 {
		goto j
	}
	q = d + 2
	i = c + 1
	r = 0
	if b == r {
		b = r
		e = q
		c = i
		goto b
	}
	if uint32(l1) < uint32(i) {
		goto k
	}
	E = h<<4 | g
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(E)
	b = b + 1
	e = q
	c = i
	goto b
d:
	if l2 != 0 {
		goto l
	}
m:
	return 1
e:
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8979343, 229, 8630098)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 15, 103, l, l)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		return 0
	}
a:
	return 0
f:
	w = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[167])))
	g = w
	goto g
h:
	x = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[167])))
	h = x
	goto i
j:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8979343, 235, 8630098)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 15, 102, p, p)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
k:
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8979343, 241, 8630098)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = 0
	Fn15028(m, 15, 116, s, s)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	goto m
}
func Fn16139(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, i, b, f, j, k, l, n, o, p, q, r, s, t, u, v int32
	var c, w, x, g, y, z, A, h, d int32
	_ = n
	e = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
	f = Fn16130(m, b+20, 23518336, 1493, 4, 10233, e, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	n = Fn15883(m, 64)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn16111(m, 25701664, 10226)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[169]))
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[170]))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 1 {
		goto e
	}
b:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8978134, 599, 8891548)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 8, 786703, c, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = c
c:
	m.G0 = b + 48
	return d
a:
	return 0
d:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	l = *(*int32)(unsafe.Add(a, uint32(k*24)+uint32(_consts[168])))
	d = l
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 24
	x = *(*int32)(unsafe.Add(a, _consts[171]))
	g = Fn15805(m, x, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if g != 0 {
		goto f
	}
	h = 0
g:
	d = h
	goto c
f:
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	h = A
	goto g
}
func Fn16140(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, i, b, f, j, k, l, n, o, p, q, r, s, t, u, v int32
	var c, w, x, g, y, z, A, h, d int32
	_ = n
	e = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
	f = Fn16130(m, b+20, 23512352, 1493, 4, 10234, e, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	n = Fn15883(m, 64)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn16111(m, 25701664, 10226)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[169]))
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[170]))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 1 {
		goto e
	}
b:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8978134, 574, 8891559)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 8, 786703, c, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = c
c:
	m.G0 = b + 48
	return d
a:
	return 0
d:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	l = *(*int32)(unsafe.Add(a, uint32(k*24)+uint32(_consts[168])))
	d = l
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 24
	x = *(*int32)(unsafe.Add(a, _consts[171]))
	g = Fn15805(m, x, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if g != 0 {
		goto f
	}
	h = 0
g:
	d = h
	goto c
f:
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	h = A
	goto g
}
func Fn16183(m *base.Module, l0 int32, l1 int32) int32 {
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
	aJ = Fn27780(m, 0, af, o+8)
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
	aO = Fn14589(m, f, l0)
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
	aZ = Fn14589(m, g, l1)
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
	Fn15026(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto f
	}
	Fn15027(m, 8982943, q, 8394420)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto f
	}
	z = 0
	Fn15028(m, 39, p, z, z)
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
	aL = Fn14589(m, 0, l0)
	a = m.M
	F = aL
	goto k
l:
	G = v + 8
	ba = Fn27776(m, G)
	a = m.M
	l = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(f))) = l
	aN = Fn14582(m, G, f)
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
	aW = Fn14589(m, 0, l1)
	a = m.M
	T = aW
	goto u
v:
	U = x + 8
	bc = Fn27776(m, U)
	a = m.M
	n = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(g))) = n
	aY = Fn14582(m, U, g)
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
func Fn16267(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, n, o, p, j, q, r, s, t, u, k, v, h, c, w int32
	var x, y, z, A, B, C, d, e, f, D, E, i, F, G, H, l int32
	g = 0
	b = Fn14198(m, 23330696)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14113(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn16134(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if 0 < l2 {
		goto d
	}
e:
	B = Fn16524(m, l0, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		l = 1
		goto f
	}
	d = 524303
	e = g
	f = 89
b:
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8979274, f, 8631550)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 33, d, i, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14151(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn14239(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = i
f:
	return l
a:
	return 0
c:
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8979274, 66, 8631550)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 33, 524301, j, j)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
d:
	k = Fn14198(m, 23330376)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	h = 524301
	if k == 0 {
		d = h
		e = g
		f = 73
		goto b
	}
	c = Fn14153(m, 2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		d = h
		e = g
		f = 77
		goto b
	}
	x = Fn14099(m, c, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		z = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(z)+4)) = c
		A = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(A))) = 2
		goto e
	}
	d = h
	e = c
	f = 81
	goto b
}
func Fn16341(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, l, d, n, b, o, p, q, r, s, e, f, t, g, u int32
	var h, i, v, w, x, y, j, z, A, B, C, D int32
	c = 0
	if l0 == c {
		goto b
	}
	b = Fn15906(m, 20, 8987268, 350)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
d:
	return 0
b:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8987268, 346, 8425337)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 6, 218, d, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	if l1 == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = p + 1
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = r
	f = s
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+108))
	h = u
h:
	i = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, h, f, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if i != 0 {
		goto i
	}
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8987268, 371, 8425337)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 6, 524294, j, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.T0[A].(func(*base.Module, int32))(m, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15908(m, b, 8987268, 374)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn16342(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
e:
	e = c
	f = 0
	goto f
g:
	h = 0
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w + 1
	return b
}
func Fn16925(m *base.Module, l0 int32) {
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
	Fn16515(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn16527(m, D, 10707)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15879(m, 4, l0, l0+68)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn17008(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn16110(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15845(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15908(m, l0, 8976329, 283)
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
	Fn15908(m, c, 8976329, 43)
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
func Fn16979(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, f, b, r, g, h, s, t, u, v, w, x, y, z, A int32
	var B, e, C, D, i, c, E, j, k, l, n, F, o, G, d, H int32
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	b = Fn15906(m, 8, 8976329, 637)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
f:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if b == g {
		goto g
	}
	h = Fn16928(m, l1, 1, f, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h == 1 {
		goto h
	}
	o = h
i:
	Fn16923(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = o
b:
	H = m.G0
	m.G0 = H + 32
	return d
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto f
g:
	d = -1
	goto b
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = Fn16980(m, l1, x, -1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	Fn16923(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = 1
	goto b
c:
	e = Fn16933(m, l1, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e == 0 {
		goto j
	}
	i = 0
	c = Fn16981(m, l1, i, e, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if c != 0 {
		goto k
	}
	n = i
l:
	Fn16595(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = n
	goto i
j:
	Fn16923(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = -1
	goto b
k:
	j = 1
	k = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = k + j
	if 0 < k {
		goto m
	}
	l = -1
n:
	n = l
	goto l
m:
	l = j
	goto n
}
func Fn17337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var V, W, aE, X, Y, Z, aF, aG, aH, b, d, aa, ab, t, l, n int32
	var e, o, u, v, w, x, y, z, A, ac, B, f, aI, k, C, aJ int32
	var aK, ad, aL, aM, D, aN, ae, aO, af, ag, E, ah, ai, p, F, aj int32
	var q, h, ak, al, am, an, G, g, aP, H, aQ, aR, aS, aT, I, J int32
	var K, L, aU, ao, ap, N, aq, ar, r, O, as, s, i, at, au, av int32
	var aw, P, c, aV, Q, aW, aX, aY, aZ, R, S, T, j, a0, a1, U int32
	var a2, a3, a4, ax, a5, ay, a6, az, aA, a7, aB, a8, a9, ba, bb, aC int32
	var bc, bd, aD, be int32
	_ = a7
	V = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	aE = W&253 | l6<<1
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(aE)
	if l6 != 0 {
		goto f
	}
	X = 11030
g:
	if l6 != 0 {
		goto h
	}
	Y = 11032
i:
	if W&1 != 0 {
		goto j
	}
	Z = Y
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = Z
	if l3 != 0 {
		goto l
	}
m:
	if l1 != 0 {
		goto n
	}
o:
	ba = Fn17344(m, l0, l5)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aC = ba
p:
	return aC
f:
	X = 11029
	goto g
h:
	Y = 11031
	goto i
j:
	Z = X
	goto k
q:
	Fn15026(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn15027(m, 8980091, 124, 8474191)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aD = 0
	Fn15028(m, 57, 105, aD, aD)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	return 0
l:
	aF = Fn17617(m, l0, l3, l4)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		aC = V
		goto p
	}
	goto m
a:
	return 0
n:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l2 != aH {
		goto q
	}
	b = l0 + 128
	d = l2 << 3
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	ab = 0
	if base.B2i32(aa&64 == ab)^int32(uint32(aa&2)>>1) == ab {
		goto r
	}
	a7 = Fn17226(m, l1, d, b)
	a = m.M
	aB = 10979
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aB
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	a9 = a8 | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(a9)
	goto o
r:
	if l1 == 0 {
		goto b
	}
	if b == 0 {
		goto b
	}
	if d == 128 {
		goto c
	}
	if d == 256 {
		goto c
	}
	if d == 192 {
		goto c
	}
t:
	aB = 10919
	goto s
b:
	goto t
c:
	if d == 128 {
		goto u
	}
	if d == 192 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 14
d:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = 16
	n = -16711936
	e = 8
	o = int32(uint32((t^base.I32_rotr(t, l))&n)>>(uint(e)%32)) ^ base.I32_rotr(t, e)
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = int32(uint32((u^base.I32_rotr(u, l))&n)>>(uint(e)%32)) ^ base.I32_rotr(u, e)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = int32(uint32((w^base.I32_rotr(w, l))&n)>>(uint(e)%32)) ^ base.I32_rotr(w, e)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = int32(uint32((y^base.I32_rotr(y, l))&n)>>(uint(e)%32)) ^ base.I32_rotr(y, e)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	if d == 128 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = 16
	ai = -16711936
	p = 8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = int32(uint32((E^base.I32_rotr(E, ah))&ai)>>(uint(p)%32)) ^ base.I32_rotr(E, p)
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aj = int32(uint32((F^base.I32_rotr(F, ah))&ai)>>(uint(p)%32)) ^ base.I32_rotr(F, p)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	if d == 192 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aq = 16
	ar = -16711936
	r = 8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = int32(uint32((N^base.I32_rotr(N, aq))&ar)>>(uint(r)%32)) ^ base.I32_rotr(N, r)
	O = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	as = int32(uint32((O^base.I32_rotr(O, aq))&ar)>>(uint(r)%32)) ^ base.I32_rotr(O, r)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as
	if d != 256 {
		goto b
	}
	s = -192
	i = as
	at = z
	au = o
	av = v
	aw = x
	P = 23603104
y:
	c = s + b
	aV = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = 1020
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>22)&Q)+uint32(_consts[172]))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>14)&Q)+uint32(_consts[173]))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&Q)+uint32(_consts[174]))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(i&255<<2)+uint32(_consts[175]))))
	R = aV ^ (aW ^ (aX<<24 ^ au ^ aY<<16 ^ aZ<<8))
	*(*int32)(unsafe.Add(a, uint32(c+224))) = R
	S = R ^ av
	*(*int32)(unsafe.Add(a, uint32(c+228))) = S
	T = S ^ aw
	*(*int32)(unsafe.Add(a, uint32(c+232))) = T
	j = at ^ T
	*(*int32)(unsafe.Add(a, uint32(c+236))) = j
	if s == 0 {
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(j&255<<2)+uint32(_consts[172]))))
	a1 = *(*int32)(unsafe.Add(a, uint32(c+208)))
	U = 1020
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>22)&U)+uint32(_consts[173]))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>14)&U)+uint32(_consts[174]))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&U)+uint32(_consts[175]))))
	ax = a0 ^ (a1 ^ a2<<24 ^ a3<<16 ^ a4<<8)
	*(*int32)(unsafe.Add(a, uint32(c+240))) = ax
	a5 = *(*int32)(unsafe.Add(a, uint32(c+212)))
	ay = a5 ^ ax
	*(*int32)(unsafe.Add(a, uint32(c+244))) = ay
	a6 = *(*int32)(unsafe.Add(a, uint32(c+216)))
	az = a6 ^ ay
	*(*int32)(unsafe.Add(a, uint32(c+248))) = az
	aA = i ^ az
	*(*int32)(unsafe.Add(a, uint32(c+252))) = aA
	s = s + 32
	i = aA
	at = j
	au = R
	av = S
	aw = T
	P = P + 4
	goto y
u:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 10
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 12
	goto d
e:
	goto b
w:
	A = -160
	ac = o
	B = 23603104
z:
	f = b + A
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	k = *(*int32)(unsafe.Add(a, uint32(f+172)))
	C = 1020
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>14)&C)+uint32(_consts[173]))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&C)+uint32(_consts[174]))))
	ad = 16
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(k&255<<2)+uint32(_consts[175]))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>22)&C)+uint32(_consts[172]))))
	D = aI ^ (aJ<<24 ^ ac ^ aK<<(uint(ad)%32) ^ aL<<8 ^ aM)
	*(*int32)(unsafe.Add(a, uint32(f+176))) = D
	aN = *(*int32)(unsafe.Add(a, uint32(f+164)))
	ae = aN ^ D
	*(*int32)(unsafe.Add(a, uint32(f+180))) = ae
	aO = *(*int32)(unsafe.Add(a, uint32(f+168)))
	af = aO ^ ae
	*(*int32)(unsafe.Add(a, uint32(f+184))) = af
	*(*int32)(unsafe.Add(a, uint32(f+188))) = k ^ af
	ag = A + ad
	if ag != 0 {
		A = ag
		ac = D
		B = B + 4
		goto z
	}
	goto e
x:
	q = -168
	h = aj
	ak = z
	al = o
	am = v
	an = x
	G = 23603104
A:
	g = q + b
	aP = *(*int32)(unsafe.Add(a, uint32(G)))
	H = 1020
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>22)&H)+uint32(_consts[172]))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>14)&H)+uint32(_consts[173]))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>6)&H)+uint32(_consts[174]))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(h&255<<2)+uint32(_consts[175]))))
	I = aP ^ (aQ ^ (aR<<24 ^ al ^ aS<<16 ^ aT<<8))
	*(*int32)(unsafe.Add(a, uint32(g+192))) = I
	J = I ^ am
	*(*int32)(unsafe.Add(a, uint32(g+196))) = J
	K = J ^ an
	*(*int32)(unsafe.Add(a, uint32(g+200))) = K
	L = ak ^ K
	*(*int32)(unsafe.Add(a, uint32(g+204))) = L
	if q == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g+184)))
	ao = aU ^ L
	*(*int32)(unsafe.Add(a, uint32(g+208))) = ao
	ap = h ^ ao
	*(*int32)(unsafe.Add(a, uint32(g+212))) = ap
	q = q + 24
	h = ap
	ak = L
	al = I
	am = J
	an = K
	G = G + 4
	goto A
}
func Fn17378(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, p, b, j, d, g, h, k, q, l, e, n, o, r, s, t int32
	var u, i, v, w, x, y, z, A, c int32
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
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		goto b
	}
	d = l1
	g = j
	h = f
	k = f
e:
	q = Fn28015(m, 8686214, g)
	a = m.M
	if q != 0 {
		goto f
	}
	if h != 0 {
		goto g
	}
	l = d
	e = d
h:
	n = d + 20
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o != 0 {
		d = n
		g = o
		h = l
		k = e
		goto e
	}
	if e == 0 {
		goto b
	}
	r = Fn15979(m, e, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if w == x {
		goto b
	}
	c = 0
c:
	m.G0 = b + 16
	return c
d:
	c = 0
	goto c
g:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8966221, 38, 8611515)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn15028(m, 57, 252, 8909657, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = 0
	goto c
b:
	c = 1
	goto c
f:
	l = h
	e = k
	goto h
a:
	return 0
i:
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8978159, 261, 8529367)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 103, i, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = i
	goto c
}
func Fn17672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, b, e, k, l, f, n, g, h, o, i, p, j, q int32
	if l2 == 0 {
		goto d
	}
	c = l3 << 3
	if c == 0 {
		b = 1
		goto a
	}
	if uint32(c) < 256 {
		b = 1
		goto a
	}
	if uint32(c) < 65536 {
		b = 2
		goto a
	}
	if uint32(c) < 16777216 {
		goto e
	}
	d = 4
f:
	b = d
a:
	e = b + l3 + 1
	if 516 < uint32(e) {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(b)
	g = l0 + b
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(c)
	h = b - 1
	if h == 0 {
		goto b
	}
	o = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l0+h))) = uint8(o)
	i = b - 2
	if i == 0 {
		goto b
	}
	p = int32(uint32(c) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(l0+i))) = uint8(p)
	j = b - 3
	if j == 0 {
		goto b
	}
	q = int32(uint32(c) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l0+j))) = uint8(q)
b:
	if l3 != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	return 1
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return 1
e:
	d = 3
	goto f
g:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	Fn15027(m, 8986865, 92, 8755553)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	f = 0
	Fn15028(m, 57, 202, f, f)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
c:
	return 0
h:
	base.MemoryCopy(m, g+1, l2, l3)
	goto i
}
func Fn17739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, i, j, k, l, f, n, d, o, g, e, p, q, h, r, s int32
	var t, u, c int32
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if i != 0 {
		c = b
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if j != 0 {
		c = b
		goto a
	}
	if l5 != 0 {
		goto e
	}
f:
	if l4 != 32 {
		goto g
	}
	f = 0
h:
	if f != 0 {
		c = b
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if n != 0 {
		c = b
		goto a
	}
	if l5 == 0 {
		goto d
	}
	d = Fn15905(m, l6, 8974479, 52)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = d
	g = 0
	if d == g {
		h = g
		goto i
	}
	if l6 == 0 {
		goto d
	}
	base.MemoryCopy(m, d, l5, l6)
d:
	if l3 == 0 {
		goto c
	}
	e = Fn15905(m, l4, 8974479, 59)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = e
	if e != 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	h = q
i:
	Fn15915(m, h, l6, 8974479, 69)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	Fn15915(m, s, l4, 8974479, 70)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+148)) = 0
	return 0
a:
	return c
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if l6 != l {
		c = b
		goto a
	}
	goto f
g:
	f = l3
	goto h
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = (u | l1) & (l2 ^ -1)
	c = 1
	goto a
j:
	if l4 == 0 {
		goto c
	}
	base.MemoryCopy(m, e, l3, l4)
	goto c
b:
	return 0
}
func Fn17942(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, i, e, j, k, c, l, d, n, f, o, p, q, r, s, g int32
	var h int32
	var t int64
	_ = r
	b = Fn15906(m, 400, 8989967, 337)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
c:
	if b != 0 {
		goto d
	}
	h = 0
e:
	return h
a:
	return 0
b:
	e = 0
	base.MemoryFill(m, b, e, int32(200))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = 4294967295
	j = 31
	*(*uint8)(unsafe.Add(a, uint32(b)+380)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 136
	t = *(*int64)(unsafe.Add(a, _consts[176]))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	k = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = k
	goto c
d:
	c = Fn15922(m, b, 400, 8984233, 436)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = Fn15905(m, 400, 8984233, 437)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
	f = 0
g:
	if f == 0 {
		goto h
	}
	r = Fn17854(m, c, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 400
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	h = 1
	goto e
f:
	f = c
	goto g
h:
	Fn15908(m, b, 8984233, 439)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15908(m, c, 8984233, 440)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15908(m, d, 8984233, 441)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
}
func Fn18737(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, f, e, n, d, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, g, B, h, C, D, i, E, j, F, G, H, I, b int32
	var k int32
	c = 0
	l = m.G0
	f = 16
	e = l - f
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	n = m.G0
	d = n - f
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	if c <= l1 {
		goto c
	}
d:
	q = Fn15948(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		b = c
		goto a
	}
	s = Fn18738(m, l0, e+12, d+4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		b = c
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&128 != 0 {
		goto e
	}
f:
	x = Fn15939(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		b = c
		goto a
	}
	z = Fn15949(m, l0, 2, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		b = c
		goto a
	}
	if l1 < 0 {
		goto g
	}
	g = d + 12
	if g == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	h = 1
i:
	if h == 0 {
		b = c
		goto a
	}
	C = Fn15939(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == 0 {
		b = c
		goto a
	}
	i = d + 8
	if i == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	j = 1
k:
	if j == 0 {
		b = c
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F == G {
		b = 1
		goto a
	}
	H = Fn15949(m, l0, base.I64_extend_i32_u(l1|160), 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	b = base.B2i32(H != 0)
a:
	k = 16
	m.G0 = d + k
	m.G0 = e + k
	return b
c:
	if 30 < uint32(l1) {
		b = c
		goto a
	}
	o = Fn15948(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		b = c
		goto a
	}
	goto d
b:
	return 0
e:
	v = Fn15949(m, l0, 0, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v == 0 {
		b = c
		goto a
	}
	goto f
g:
	b = 1
	goto a
h:
	h = 0
	goto i
j:
	j = 0
	goto k
}
func Fn19191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, p, q, b, i, c, j, d, k, l, n, e, f int32
	var r, s, t, u, v, w, x, y, o, g, z, A, B, C, D, E int64
	var F, G int64
	h = 0
	p = Fn19192(m, l0, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		f = h
		goto a
	}
	if l1 == 0 {
		goto c
	}
	if l2 != 16 {
		f = h
		goto a
	}
	b = l0 + 8
	i = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if i != 0 {
		goto d
	}
	c = 2
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if j != 0 {
		goto f
	}
	d = 4
g:
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto h
	}
	k = 4
i:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	if c != 0 {
		goto j
	}
	l = 2
k:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if n != 0 {
		goto l
	}
	e = 16
m:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o ^ 8317987319222330741
	if e == 16 {
		goto n
	}
o:
	z = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = G
	f = 1
a:
	return f
b:
	return 0
c:
	r = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	return 1
d:
	c = i
	goto e
f:
	d = j
	goto g
h:
	k = d
	goto i
j:
	l = c
	goto k
l:
	e = n
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g ^ 7237128888997146499
	goto o
}
func Fn19250(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, k, p, e, f, q, r, s, l, g, h, t, u, v, n int32
	var i, j, w, x, y, o, b, z int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == c {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	if p != 1 {
		return 0
	}
c:
	e = 0
d:
	f = e + d
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	if q != 0 {
		b = c
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f+17))))
	if r != 0 {
		b = c
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f+18))))
	if s != 0 {
		b = c
		goto a
	}
	l = e + 3
	if l != 111 {
		e = l
		goto d
	}
	g = 0
e:
	h = g + d
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h+127))))
	if t != 0 {
		b = c
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h+128))))
	if u != 0 {
		b = c
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h+129))))
	if v != 0 {
		b = c
		goto a
	}
	n = g + 3
	if n != 111 {
		g = n
		goto e
	}
	i = 0
f:
	j = i + d
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j+238))))
	if w != 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j+239))))
	if x != 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j+240))))
	if y != 0 {
		goto b
	}
	o = i + 3
	if o != 111 {
		i = o
		goto f
	}
	b = 1
a:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z == 0 {
	}
g:
	return b
h:
	b = 0
	goto a
b:
	goto h
	goto g
}
func Fn19743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
					Fn19736(m, c+15, c+14, d, d, l0+128, l0+32, int32(uint32(A)>>(uint(d)%32))&d)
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
func Fn19986(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	y = Fn20000(m, x, l1, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = y
	m.G0 = d + 16
	return
c:
	n = *(*int32)(unsafe.Add(a, _consts[178]))
	if n != 0 {
		goto f
	}
g:
	v = *(*int32)(unsafe.Add(a, _consts[180]))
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
	Fn19923(m, c, b)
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
	o = *(*int32)(unsafe.Add(a, _consts[179]))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = 25704416
	s = *(*int32)(unsafe.Add(a, _consts[181]))
	*(*int32)(unsafe.Add(a, _consts[181])) = s - p
	t = 25704452
	u = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, _consts[182])) = u - 1
	goto g
}
func Fn20129(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, r, h, s, t, u, i, j, v, k, c, d, b, l, n, w int32
	var o, e, x, y, z, f, p, A, q int32
	g = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if r < h+l1 {
		goto b
	}
	i = h
c:
	j = 20
	v = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	k = v + i*j
	c = l2
	d = g
d:
	b = k + d
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	n = 1
	w = int32(*(*int8)(unsafe.Add(a, uint32(c+n))))
	*(*int32)(unsafe.Add(a, uint32(b+4))) = w
	o = b + 8
	e = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[183]))))
	if x&n == 0 {
		goto a
	}
	if e <= 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(o))) = y + e
a:
	z = int32(*(*int8)(unsafe.Add(a, uint32(c+3))))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = z
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = f
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(b+2))) = uint16(f)
	p = d + 20
	if l1*j != p {
		c = c + 4
		d = p
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = A + l1
	q = k
e:
	return q
b:
	s = Fn20117(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	if s != 0 {
		q = g
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	i = u
	goto c
f:
	return 0
}
func Fn20190(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, X, Y, Z, l, aa, q, ab, r, ac, s, ad, ae, af, ag int64
	var aF, aG, t, ah, j, u, aH, v, w, x, y, ai, aI, aj, ak, aJ int32
	var aK, aL, f, z, aM, A, B, al, aN, am, an, ao, C, D, aO, E int32
	var ap, F, G, aq, aP, H, ar, aQ, I, as, c, d, g, at, aR, J int32
	var K, h, e, n, aS, L, b, o, aT, au, N, O, P, av, aw, ax int32
	var k, Q, ay, aU, aV, az, i, aA, p, R, S, T, aW, aX, U, aB int32
	var aC, V, aD, aE int32
	_ = aK
	W = 0
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aF != 48 {
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if aG|32 != 120 {
		goto b
	}
	t = 1
l:
	ah = 1
	j = t + ah
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+t+ah))))
	if u == 48 {
		t = j
		goto l
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[184]))))
	if aH&8 == 0 {
		goto m
	}
	v = u
	w = j
	X = W
n:
	x = 1
	Y = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(v<<(uint(x)%32)))>>7)&9+v)&15) | X<<4
	y = w + x
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0+w+x))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[184]))))
	if aI&8 != 0 {
		v = ai
		w = y
		X = Y
		goto n
	}
	aj = y
	Z = Y
	ak = l0 + y
o:
	*(*int64)(unsafe.Add(a, uint32(l1))) = Z
	if 16 < aj-j {
		aE = 2
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	return base.B2i32(aJ != 0)
c:
	return aE
b:
	aK = 9160106
	aL = m.G0
	f = aL - 32
	l = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(f))) = l
	z = int32(*(*uint8)(unsafe.Add(a, _consts[185])))
	if z == 0 {
		goto p
	}
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[186])))
	if aM != 0 {
		goto q
	}
	G = 0
r:
	aq = G + 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+G))))
	if aP == z {
		G = aq
		goto r
	}
	H = aq - 1
d:
	ar = H & 1073741823
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ar))))
	I = 0
	as = 1
	aa = 0
	c = 1
	d = l0 + (ar + base.B2i32(aQ != I))
	if uint32(d) <= uint32(l0) {
		h = l0
		e = as
		goto e
	}
	g = l0
s:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[184]))))
	if aR&1 != 0 {
		goto t
	}
	switch at - 43 {
	case 0:
		goto u
	default:
		K = g
	case 2:
		goto v
	}
f:
	h = K
	e = as
e:
	if uint32(d) <= uint32(h) {
		b = h
		goto g
	}
	n = h
w:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aS != 48 {
		b = n
		goto g
	}
	L = n + c
	if uint32(L) < uint32(d) {
		n = L
		goto w
	}
	b = L
g:
	if uint32(d) <= uint32(b) {
		goto x
	}
	o = 0
	q = aa
y:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(o+b))))
	au = aT - 48
	if 9 < uint32(au) {
		O = o
		r = q
		P = I
		goto z
	}
	ab = base.I64_extend_i32_u(au) + q*10
	N = o + c
	if uint32(b+N) < uint32(d) {
		o = N
		q = ab
		goto y
	}
	O = N
	r = ab
	P = 1
z:
	if 0 <= r {
		av = P
		aw = O
		s = r
		goto h
	}
	if e != 0 {
		goto A
	}
	ac = int64(-9223372036854775807 - 1)
B:
	ax = P
	k = O
	ae = ac
C:
	*(*int64)(unsafe.Add(a, uint32(l1))) = ae
	if k != 0 {
		goto i
	}
	if h != b {
		goto i
	}
	i = -1
a:
	aA = 19
	if uint32(k) < uint32(aA) {
		V = i
		goto j
	}
	if uint32(aA) < uint32(k) {
		goto D
	}
	p = 0
	R = b
E:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[187]))))
	aW = base.B2i32(S != T)
	if aW == 0 {
		goto F
	}
G:
	if S != T {
		goto H
	}
	aX = int32(*(*int8)(unsafe.Add(a, uint32(b+18))))
	U = aX - 56
I:
	if U < 0 {
		V = i
		goto j
	}
	if e != 0 {
		goto J
	}
	af = int64(-9223372036854775807 - 1)
K:
	*(*int64)(unsafe.Add(a, uint32(l1))) = af
	if e != 0 {
		goto L
	}
	aB = i
M:
	if U != 0 {
		goto N
	}
	aC = aB
O:
	V = aC
j:
	aD = V
P:
	aE = aD
	goto c
m:
	aj = j
	Z = W
	ak = l0 + j
	goto o
p:
	H = 0
	goto d
q:
	A = 9160107
	B = z
Q:
	al = f + int32(uint32(B)>>3)&28
	aN = *(*int32)(unsafe.Add(a, uint32(al)))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(al))) = int32(int64(aN) | int64(am<<(uint(B)%32)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if an != 0 {
		A = A + am
		B = an
		goto Q
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ao == 0 {
		F = l0
		goto k
	}
	C = l0
	D = ao
R:
	aO = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(D)>>3)&28)))
	if int32(uint32(aO)>>(uint(D)%32))&1 == 0 {
		F = C
		goto k
	}
	E = C + 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ap != 0 {
		C = E
		D = ap
		goto R
	}
	F = E
k:
	H = F - l0
	goto d
t:
	J = g + c
	if uint32(J) < uint32(d) {
		g = J
		goto s
	}
	K = J
	goto f
u:
	K = g + c
	goto f
v:
	h = g + c
	e = 0
	goto e
h:
	if e != 0 {
		goto S
	}
	ad = 0 - s
T:
	ax = av
	k = aw
	ae = ad
	goto C
x:
	av = 1
	aw = 0
	s = aa
	goto h
A:
	ac = 9223372036854775807
	goto B
S:
	ad = s
	goto T
i:
	if ax != 0 {
		i = I
		goto a
	}
	Q = k + b
U:
	ay = 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[184]))))
	if aV&ay == 0 {
		i = ay
		goto a
	}
	az = Q + c
	if uint32(az) < uint32(d) {
		Q = az
		goto U
	}
	i = 0
	goto a
D:
	if e != 0 {
		goto V
	}
	ag = int64(-9223372036854775807 - 1)
W:
	*(*int64)(unsafe.Add(a, uint32(l1))) = ag
	aD = 2
	goto P
F:
	if uint32(p) < 17 {
		p = p + 1
		R = R + c
		goto E
	}
	goto G
H:
	U = (base.I32_extend8_s(S) - base.I32_extend8_s(T)) * 10
	goto I
J:
	af = 9223372036854775807
	goto K
L:
	aB = 3
	goto M
N:
	aC = 2
	goto O
V:
	ag = 9223372036854775807
	goto W
}
func Fn20382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, e, b, g, d, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, c int32
	_, _ = u, w
	f = m.G0
	e = f - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	b = Fn20000(m, l0, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	d = Fn20383(m, l0, l1, b)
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
	q = *(*int32)(unsafe.Add(a, _consts[178]))
	if q != 0 {
		goto g
	}
h:
	y = *(*int32)(unsafe.Add(a, _consts[180]))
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
	Fn19923(m, l0, b)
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
	r = *(*int32)(unsafe.Add(a, _consts[179]))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 25704416
	v = *(*int32)(unsafe.Add(a, _consts[181]))
	*(*int32)(unsafe.Add(a, _consts[181])) = v - s
	w = 25704452
	x = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, _consts[182])) = x - 1
	goto h
}
func Fn20576(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, i, c, j, k, g, l, d, n, o, p, q, r, s, t, h int32
	var e, u, v int32
	var f, w int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != 0 {
		goto c
	}
	c = 1
d:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if j&4 != 0 {
		goto e
	}
	g = c
f:
	if l2 != 0 {
		goto g
	}
	d = 1
h:
	f = base.I64_extend_i32_u(g) + base.I64_extend_i32_u(d)
	if b == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(p) <= uint32(b) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(q) <= uint32(b) {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(r) {
		goto a
	}
	w = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+310)))
	if uint64(f) <= uint64(w) {
		e = b
		goto b
	}
a:
	s = Fn19944(m, l0, b, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto k
	}
	h = s
l:
	if h == 0 {
		goto m
	}
	e = h
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if d != 0 {
		goto n
	}
o:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	v = u | 512
	*(*uint16)(unsafe.Add(a, uint32(l1)+10)) = uint16(v)
m:
	return
c:
	i = Fn28022(m, b)
	a = m.M
	c = i&1073741823 + 1
	goto d
e:
	k = Fn28022(m, b+c)
	a = m.M
	g = c + k&1073741823 + 1
	goto f
g:
	l = Fn28022(m, l2)
	a = m.M
	d = l&1073741823 + 1
	goto h
i:
	n = Fn19943(m, l0, f)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		h = n
		goto l
	}
k:
	return
j:
	if 129 <= uint64(f) {
		goto a
	}
	e = b
	goto b
n:
	base.MemoryCopy(m, e+g, l2, d)
	goto o
}
func Fn20583(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s int32
	_, _, _, _ = h, k, o, r
	c = m.G0
	b = c - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if e != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if f&128 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14135
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if g&4 != 0 {
		goto c
	}
d:
	j = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14137
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14138
	k = Fn20571(m, b+4, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14130
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14131
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	o = Fn20571(m, b+4, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14139
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14113
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14135
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	r = Fn20571(m, b+4, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14136
	h = Fn20571(m, b+4, l1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto d
	}
b:
	return
}
func Fn20652(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, g, h, b, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B int32
	_, _, _ = g, v, x
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(e)+28))
	g = Fn20167(m, f+40, l1+100, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b != 0 {
		goto e
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(j) <= uint32(l1) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(k) <= uint32(l1) {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l1) < uint32(n) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l1
b:
	B = m.G0
	m.G0 = B + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	Fn20133(m, l0, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto f
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if p != 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, _consts[178]))
	if r != 0 {
		goto i
	}
j:
	z = *(*int32)(unsafe.Add(a, _consts[180]))
	m.T0[z].(func(*base.Module, int32))(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	goto b
h:
	Fn19923(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, _consts[179]))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 25704416
	w = *(*int32)(unsafe.Add(a, _consts[181]))
	*(*int32)(unsafe.Add(a, _consts[181])) = w - t
	x = 25704452
	y = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, _consts[182])) = y - 1
	goto j
}
func Fn20684(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, f, e, b, l, n, g, o, p, d, q, r, h, s, t int32
	var i, u, v, w, x, y, z, c, A int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	e = 10 - f
	b = Fn20304(m, j, k, base.I64_extend_i32_u(e<<2))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = b
	if b == 0 {
		goto d
	}
	if -90 < f {
		c = b
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	g = 100
	o = base.I32_div_s(n, g)
	p = base.I32_div_u_s(e, g)
	if p <= o {
		c = b
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+296))
	if q != 0 {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if h == 0 {
		c = b
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s == 9 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	i = t + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i
	u = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(i) < uint32(u) {
		c = b
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+376))
	w = m.T0[h].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 9
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = y + 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	c = z
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e
	A = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	*(*int32)(unsafe.Add(a, uint32(c+l2<<2))) = A
	return
b:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 9
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = r + 1
	goto f
}
func Fn20795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, H, I, J, b, d, j, k, l, n, o, p, K, L, N, q int32
	var r, O, s, e, f, t, P, Q, R, c, g, u, v, w, x, y int32
	var z, S, T, U, A, B, V, C, h, W, D, E, X, Y, F, G int32
	var Z, aa int32
	i = 0
	H = m.G0
	m.G0 = H - 32
	I = m.G0
	if I < i {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < J {
		goto e
	}
f:
	aa = m.G0
	m.G0 = aa + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b = l2 + 8
	d = i
g:
	if l3 == d {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(b)+13)))
	if k&128 != 0 {
		goto h
	}
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = n + 1
	o = 2
	p = 4
	*(*int32)(unsafe.Add(a, uint32(l1+j<<(uint(o)%32)+p))) = n
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = *(*int32)(unsafe.Add(a, uint32(l1+K<<(uint(o)%32)+p)))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(b)+13)))
	q = N
	r = L
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	if q&4 == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+44))
	s = *(*int32)(unsafe.Add(a, uint32(O)))
	if s == 0 {
		goto a
	}
	e = s
k:
	f = *(*int32)(unsafe.Add(a, uint32(e)+24))
	t = 0
	P = m.G0
	m.G0 = P - 32
	Q = m.G0
	if Q < t {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < R {
		goto m
	}
n:
	Y = m.G0
	m.G0 = Y + 32
	F = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if F != 0 {
		e = F
		goto k
	}
a:
	G = d + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if G < Z {
		b = b + 48
		d = G
		goto g
	}
	goto f
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1+j<<2+4)))
	if l != 0 {
		q = k
		r = l
		goto j
	}
	goto i
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	c = f + 8
	g = t
o:
	if -1 == g {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c)+13)))
	if v&128 != 0 {
		goto p
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = x + 1
	y = 2
	z = 4
	*(*int32)(unsafe.Add(a, uint32(l1+u<<(uint(y)%32)+z))) = x
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = *(*int32)(unsafe.Add(a, uint32(l1+S<<(uint(y)%32)+z)))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c)+13)))
	A = U
	B = T
q:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	if A&4 == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+44))
	C = *(*int32)(unsafe.Add(a, uint32(V)))
	if C == 0 {
		goto b
	}
	h = C
r:
	W = *(*int32)(unsafe.Add(a, uint32(h)+24))
	Fn20795(m, l0, l1, W, -1)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if D != 0 {
		h = D
		goto r
	}
b:
	E = g + 1
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if E < X {
		c = c + 48
		g = E
		goto o
	}
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1+u<<2+4)))
	if w != 0 {
		A = v
		B = w
		goto q
	}
	goto c
	goto c
}
func Fn20824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, n, o, p, i, q, f, r, s, t, g, u, h, v, w, c int32
	var j, d, x, y, z, A, B, C, D, k, E, e, l, F int32
	b = 0
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < b {
		goto d
	}
	if l1&64 != 0 {
		e = b
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if q == 44 {
		goto e
	}
	h = l3
f:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if v <= 0 {
		e = b
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	c = w
	j = b
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if x&1 != 0 {
		goto h
	}
	if l1&32 != 0 {
		goto a
	}
i:
	z = Fn20721(m, i, d, h, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z == 0 {
		goto a
	}
	B = Fn20721(m, i, d, h, -1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if B != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	if D&128 != 0 {
		goto a
	}
	e = 1
b:
	l = e
j:
	F = m.G0
	m.G0 = F + 32
	return l
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = l3
k:
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = Fn20824(m, l0, l1, l2, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if s == 0 {
		e = b
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+16))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if u == 44 {
		f = g
		goto k
	}
	h = g
	goto f
c:
	return 0
l:
	l = 0
	goto j
a:
	k = j + 1
	E = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if k < E {
		c = c + 48
		j = k
		goto g
	}
	goto l
h:
	y = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if y == l0 {
		goto i
	}
	goto a
	goto a
}
func Fn20837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, o, p, q, r, s, t, u, c, e, f, g, b, v, w, h int32
	var i, x, y, j, z, A, B, k, C, l, D, E, F, n, G int32
	_ = E
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto d
	}
	c = d
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if e != 0 {
		goto f
	}
	f = l0
g:
	g = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if g != 0 {
		goto h
	}
i:
	i = Fn20836(m, l0, l1, l2, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(y)+68)) = -1
	if i == 0 {
		goto b
	}
	j = i
j:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z != 0 {
		goto k
	}
	k = 0
l:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	l = C + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l
	D = *(*int32)(unsafe.Add(a, uint32(j)+8))
	E = Fn20544(m, c, 50, l3, l5, l, D, -4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if n <= 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*uint16)(unsafe.Add(a, uint32(G+n*20-18))) = uint16(k)
b:
	return
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if o != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+80)))
	if q&8 != 0 {
		goto c
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	s = r | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(s)
c:
	t = Fn20115(m, l0)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		c = t
		goto e
	}
a:
	return
f:
	f = e
	goto g
h:
	b = g
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if l1 == v {
		goto n
	}
o:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h != 0 {
		b = h
		goto m
	}
	goto i
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w == l4 {
		j = b
		goto j
	}
	goto o
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+33)))
	k = base.B2i32(B&32 == 0)
	goto l
}
func Fn20856(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, s, b, t, c, u, d, v, g, w, h, x, y, e, i, z int32
	var A, j, B, C int32
	var D, k, l, n, o, p, q, r int64
	f = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = Fn20050(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g = 100
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v*g + g
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if w != 0 {
		goto b
	}
	h = 16
c:
	D = *(*int64)(unsafe.Add(a, uint32(c+h)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	Fn19939(m, b+24, 8429447, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 < y {
		goto d
	}
e:
	Fn20857(m, l0, b+24)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		m.G0 = b + 48
		return
	}
a:
	return
b:
	h = 8
	goto c
d:
	e = f
	i = f
f:
	k = 1
	l = *(*int64)(unsafe.Add(a, uint32(c)+16))
	z = *(*int32)(unsafe.Add(a, uint32(c)+40))
	n = *(*int64)(unsafe.Add(a, uint32(z+e)))
	o = n + k
	if uint64(o*11) < uint64(l*10) {
		goto g
	}
	p = k
h:
	q = base.I64_div_u_s(l+n, o)
	if q == 2 {
		goto i
	}
	r = q
j:
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn19939(m, b+24, 8429446, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = i + 1
	B = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if j < B {
		e = e + 8
		i = j
		goto f
	}
	goto e
g:
	p = 2
	goto h
i:
	r = p
	goto j
}
func Fn20887(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	x = Fn20109(m, u, d+8, v, w)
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
	Fn19918(m, base.I32_wrap_i64(b), 8580673, f)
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
	A = Fn19937(m, e, 1)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		g = A
		goto b
	}
f:
	return
}
func Fn20914(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, l, n, o, p, c, g, q, d, h, r, s, t, b, u int32
	var v, w, x int32
	var y, z, e, A, B, f, i float64
	var C, D int64
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = Fn20107(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if uint32(k-3) < 4294967294 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = Fn20107(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if uint32(o-3) < 4294967294 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if g&8 != 0 {
		goto f
	}
	if g&36 != 0 {
		goto g
	}
	if g&18 == 0 {
		e = float64(0)
		goto c
	}
	z = Fn19936(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = z
c:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if h&8 != 0 {
		goto h
	}
	if h&36 != 0 {
		goto i
	}
	if h&18 == 0 {
		f = float64(0)
		goto d
	}
	B = Fn19936(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = B
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	i = m.T0[t].(func(*base.Module, float64, float64) float64)(m, e, f)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if u&144 != 0 {
		goto j
	}
	w = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(w)
e:
	if base.F64_ne(i, i) != 0 {
		goto b
	}
	x = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(x)
	*(*float64)(unsafe.Add(a, uint32(b))) = i
b:
	return
a:
	return
f:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	e = y
	goto c
g:
	C = *(*int64)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i64_s(C)
	goto c
h:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	f = A
	goto d
i:
	D = *(*int64)(unsafe.Add(a, uint32(d)))
	f = base.F64_convert_i64_s(D)
	goto d
j:
	Fn19989(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn21014(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, d, b, k, l, c, n, o, e, p, f, g, q, h, r, s int32
	var i int32
	j = *(*int32)(unsafe.Add(a, _consts[188]))
	d = j*52 + 68
	b = Fn19930(m, base.I64_extend_i32_u(d))
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	i = 0
c:
	return i
a:
	return 0
b:
	if d != 0 {
		goto d
	}
e:
	l = *(*int32)(unsafe.Add(a, _consts[188]))
	if l != 0 {
		goto f
	}
	c = 25704784
g:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c)+34)))
	if n == 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = base.B2i32(l2 != 0)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + l1 + 32
	Fn21015(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if l2 != 0 {
		goto j
	}
	h = b + 40
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r != 0 {
		goto l
	}
	Fn21016(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	goto c
d:
	base.MemoryFill(m, b, int32(0), d)
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 10
	c = b + 68
	goto g
h:
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+34)) = uint16(o)
	e = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e
	goto i
j:
	f = 10
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g + f
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q - g
	h = c + 16
	goto k
l:
	return b
}
func Fn21062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn21068(m, c, b)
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
func Fn21289(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, d, e, c, j, k, l, n, o, f, h, p, q, r, s int32
	var t, u, v, w, x, y, z, A, g int32
	_, _, _ = l, u, w
	i = m.G0
	b = i - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = e
	*(*int32)(unsafe.Add(a, uint32(b+16))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	c = Fn19948(m, 9157775, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	l = Fn20134(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = 0
	h = Fn19975(m, o, c, f, f, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[178]))
	if q != 0 {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, _consts[180]))
	m.T0[y].(func(*base.Module, int32))(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if h != 0 {
		g = h
		goto b
	}
	Fn21288(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 0
b:
	m.G0 = b + 32
	return g
a:
	return 0
c:
	g = 7
	goto b
d:
	r = *(*int32)(unsafe.Add(a, _consts[179]))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 25704416
	v = *(*int32)(unsafe.Add(a, _consts[181]))
	*(*int32)(unsafe.Add(a, _consts[181])) = v - s
	w = 25704452
	x = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, _consts[182])) = x - 1
	goto e
}
func Fn21347(m *base.Module, l0 int32) {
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
	t = *(*int32)(unsafe.Add(a, _consts[189]))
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
	l = *(*int32)(unsafe.Add(a, _consts[189]))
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
func Fn21442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	t = Fn21391(m, o, l1, l2)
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
	Fn21519(m, l1, l0, 8533991, d)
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
func Fn21606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var k, b, l, f, n, g, o, h, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, d, c, e, i, j int32
	k = *(*int32)(unsafe.Add(a, _consts[190]))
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
	h = Fn22180(m, l7, l8)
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
	r = *(*int32)(unsafe.Add(a, _consts[189]))
	m.T0[r].(func(*base.Module, int32))(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	u = *(*int32)(unsafe.Add(a, _consts[189]))
	m.T0[u].(func(*base.Module, int32))(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	x = *(*int32)(unsafe.Add(a, _consts[189]))
	m.T0[x].(func(*base.Module, int32))(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn21579(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn21579(m, b+28)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[189]))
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
	f = Fn22180(m, l3, l4)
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
	g = Fn22180(m, l5, l6)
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
func Fn21638(m *base.Module, l0 int32) {
	a := m.M
	var d, g, h, b, i, j, k, e, l, n, o, p, q, r, s, t int32
	var u, v, w, x int32
	var c, f int64
	if l0 != 0 {
		goto c
	}
d:
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto e
	}
f:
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
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn21936(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = l0 + 72
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if l&1 != 0 {
		goto g
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	q = *(*int32)(unsafe.Add(a, _consts[189]))
	m.T0[q].(func(*base.Module, int32))(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, _consts[189]))
	m.T0[t].(func(*base.Module, int32))(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	w = *(*int32)(unsafe.Add(a, _consts[189]))
	m.T0[w].(func(*base.Module, int32))(m, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.MemoryFill(m, l0, int32(0), int32(368))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = f
	goto d
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.T0[d].(func(*base.Module, int32))(m, g)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto f
	}
a:
	return
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn21936(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21660(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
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
func Fn21774(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, e, h, l, c, n, o, p, q, d, r, s, t, i, u, v int32
	var b int32
	var w, j, x, y, z, A, B, C, f, g, D int64
	k = m.G0
	e = k - 16
	m.G0 = e
	h = Fn21761(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if h != 0 {
		b = h
		goto a
	}
	c = 0
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+277)))
	if n&2 != 0 {
		b = c
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1010)))
	if o == 0 {
		b = c
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(l0)+456))
	if w == 0 {
		b = c
		goto a
	}
	p = Fn21839(m, l0+1216)
	a = m.M
	if p != 0 {
		b = c
		goto a
	}
	q = Fn21839(m, l0+1112)
	a = m.M
	if q != 0 {
		b = c
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(l0)+1304))
	if j < 0 {
		goto c
	}
	d = l0 + 1544
	x = *(*int64)(unsafe.Add(a, uint32(l0)+456))
	if j < x {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
c:
	Fn21722(m, l0, 5, 1000, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	b = c
a:
	m.G0 = e + 16
	return b
b:
	return 0
e:
	y = *(*int64)(unsafe.Add(a, uint32(d)))
	if y == 0 {
		goto f
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	C = *(*int64)(unsafe.Add(a, uint32(d)))
	f = B - C
	if 9223372036854774 < f {
		goto g
	}
	if f < -9223372036854774 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = base.I32_div_s(r-s, int32(1000))
	g = base.I64_extend_i32_s(t) + f*1000
d:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1010)))
	if g < base.I64_extend_i32_u(i*1000) {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l0)+456))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(e))) = D
	Fn21514(m, l0, 8553835, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	b = 28
	goto a
f:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = A
	goto c
g:
	g = 9223372036854775807
	goto d
h:
	g = int64(-9223372036854775807 - 1)
	goto d
}
func Fn21790(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, b, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+108))
	f = *(*int32)(unsafe.Add(a, _consts[189]))
	m.T0[f].(func(*base.Module, int32))(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	*(*uint16)(unsafe.Add(a, uint32(l2)+148)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l2)+108)) = b
	h = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	i = *(*int32)(unsafe.Add(a, _consts[189]))
	m.T0[i].(func(*base.Module, int32))(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+100)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	l = *(*int32)(unsafe.Add(a, _consts[189]))
	m.T0[l].(func(*base.Module, int32))(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+88)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	p = *(*int32)(unsafe.Add(a, _consts[189]))
	m.T0[p].(func(*base.Module, int32))(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+92)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	s = *(*int32)(unsafe.Add(a, _consts[189]))
	m.T0[s].(func(*base.Module, int32))(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+96)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	v = *(*int32)(unsafe.Add(a, _consts[189]))
	m.T0[v].(func(*base.Module, int32))(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	y = *(*int32)(unsafe.Add(a, _consts[189]))
	m.T0[y].(func(*base.Module, int32))(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+120)) = 0
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+80)))
	if A&1 != 0 {
		goto c
	}
d:
	D = *(*int32)(unsafe.Add(a, _consts[189]))
	m.T0[D].(func(*base.Module, int32))(m, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = m.G0
	m.G0 = F + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	Fn21972(m, l2+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn21972(m, l2+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.MemoryFill(m, l2, int32(0), int32(88))
	goto d
}
func Fn22078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, V, am, W, an, X, f, ao, b, ap, i, C, D, E, Y, aq int32
	var ar, as, Z, F, G, j, aa, k, l, n, at, au, av, ab, o, aw int32
	var ac, H, ax, ay, e, I, p, az, ad, J, q, K, L, N, ae, aA int32
	var aB, aC, af, O, P, r, ag, s, t, u, aD, aE, aF, ah, v, g int32
	var h, w, Q, R, S, ai, aG, aH, aI, aj, T, U, x, ak, y, z int32
	var A, aJ, aK, aL, al, B, d int32
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	if l2 == 0 {
		d = c
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if V == 0 {
		d = c
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if am == 0 {
		d = c
		goto a
	}
	W = 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1-W))))
	X = 46
	f = l1 - base.B2i32(an == X)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l2+l3-W))))
	b = l3 - base.B2i32(ao == X)
	if V&255 == 42 {
		goto l
	}
m:
	if f != b {
		d = c
		goto a
	}
	if l2 == 0 {
		goto h
	}
	if l0 == 0 {
		goto h
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if b == 0 {
		goto n
	}
	if i == 0 {
		goto o
	}
	C = l2 + 1
	D = l0
	E = b
	Y = i
p:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[191]))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[191]))))
	if aq != as {
		goto q
	}
	Z = 1
	F = D + Z
	G = E - Z
	j = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if j == 0 {
		k = F
		l = j
		n = G
		goto b
	}
	aa = 1
	if E != aa {
		C = C + aa
		D = F
		E = G
		Y = j
		goto p
	}
	k = F
	l = j
	n = G
b:
	if n == 0 {
		goto r
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[191]))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[191]))))
	o = base.B2i32(at == av)
c:
	return base.B2i32(o != 0)
a:
	return d
s:
	aw = m.G0
	ac = 16
	H = aw - ac
	m.G0 = H
	ax = Fn22176(m, 1, l2, H+12)
	a = m.M
	m.G0 = H + ac
	if 0 < ax {
		d = c
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ay == 46 {
		d = c
		goto a
	}
	e = Fn28008(m, l0, 46, f)
	a = m.M
	if e != 0 {
		goto t
	}
u:
	if f != b {
		d = c
		goto a
	}
	if l2 == 0 {
		goto i
	}
	if l0 == 0 {
		goto i
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if b == 0 {
		goto v
	}
	if q == 0 {
		goto w
	}
	K = l2 + 1
	L = l0
	N = b
	ae = q
x:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[191]))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[191]))))
	if aA != aC {
		goto y
	}
	af = 1
	O = L + af
	P = N - af
	r = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if r == 0 {
		s = O
		t = r
		u = P
		goto d
	}
	ag = 1
	if N != ag {
		K = K + ag
		L = O
		N = P
		ae = r
		goto x
	}
	s = O
	t = r
	u = P
d:
	if u == 0 {
		goto z
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[191]))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[191]))))
	v = base.B2i32(aD == aF)
e:
	return base.B2i32(v != 0)
l:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ap == 46 {
		goto s
	}
	goto m
h:
	ab = 0
	o = base.B2i32(l2|l0 == ab) & base.B2i32(b != ab)
	goto c
n:
	k = l0
	l = i
	n = b
	goto b
o:
	k = l0
	l = i
	n = b
	goto b
q:
	o = 0
	goto c
r:
	o = 1
	goto c
A:
	g = Fn28008(m, l2, 46, b)
	a = m.M
	if g == 0 {
		d = c
		goto a
	}
	h = l2 - g + b
	if h != l0+f-e {
		d = c
		goto a
	}
	if g == 0 {
		goto j
	}
	if e == 0 {
		goto j
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if h == 0 {
		goto B
	}
	if w == 0 {
		goto C
	}
	Q = g + 1
	R = e
	S = h
	ai = w
D:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[191]))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[191]))))
	if aG != aI {
		goto E
	}
	aj = 1
	T = R + aj
	U = S - aj
	x = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if x == 0 {
		y = T
		z = x
		A = U
		goto f
	}
	ak = 1
	if S != ak {
		Q = Q + ak
		R = T
		S = U
		ai = x
		goto D
	}
	y = T
	z = x
	A = U
f:
	if A == 0 {
		goto F
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[191]))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[191]))))
	B = base.B2i32(aJ == aL)
g:
	d = base.B2i32(B != 0)
	goto a
t:
	I = 0
	if f == I {
		J = I
		goto k
	}
	p = l0 + f - 1
G:
	if uint32(p) < uint32(l0) {
		J = I
		goto k
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ad = p - 1
	if az != 46 {
		p = ad
		goto G
	}
	J = ad + 1
k:
	if J != e {
		goto A
	}
	goto u
i:
	ah = 0
	v = base.B2i32(l2|l0 == ah) & base.B2i32(b != ah)
	goto e
v:
	s = l0
	t = q
	u = b
	goto d
w:
	s = l0
	t = q
	u = b
	goto d
y:
	v = 0
	goto e
z:
	v = 1
	goto e
j:
	al = 0
	B = base.B2i32(g|e == al) & base.B2i32(h != al)
	goto g
B:
	y = e
	z = w
	A = h
	goto f
C:
	y = e
	z = w
	A = h
	goto f
E:
	B = 0
	goto g
F:
	B = 1
	goto g
}
func Fn22121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, _consts[192]))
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
	Fn21519(m, l1, l0, 8952381, c)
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
func Fn22324(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, g, h, i, j, d, e, c, f, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	_ = i
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto b
	}
	Fn22216(m, b, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+220)))
	if h&2 != 0 {
		goto d
	}
e:
	d = b + 288
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto f
	}
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+396))
	Fn22247(m, b, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Fn22247(m, b, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+400))
	Fn22247(m, b, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+404))
	Fn22247(m, b, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+728))
	Fn22247(m, b, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)+580))
	Fn22247(m, b, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)+420))
	Fn22247(m, b, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = 0
	Fn22246(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	return
a:
	return
d:
	i = Fn13345(m, b+232)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	c = e
g:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn22247(m, b, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f != 0 {
		c = f
		goto g
	}
	goto c
	goto c
}
func Fn22524(m *base.Module, l0 int32) int32 {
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
func Fn22561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
					z = *(*int32)(unsafe.Add(a, uint32(c+y<<(uint(b)%32))+uint32(_consts[193])))
					A = int32(*(*int16)(unsafe.Add(a, uint32(i))))
					B = *(*int32)(unsafe.Add(a, uint32(c+A<<(uint(b)%32))+uint32(_consts[194])))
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
func Fn22606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn22628(m *base.Module, l0 int32) {
	a := m.M
	var j, k, l, n, o, p, c, d, q, e, r, s, t, u, v, w int32
	var x, f, g, y, b, z, h, A, B, C, i, D int32
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	m.T0[o].(func(*base.Module, int32))(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	q = base.I32_rem_u_s(c, d)
	if q != 0 {
		goto d
	}
	f = c
	g = d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	y = base.I32_div_u_s(f, g)
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = y
	b = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if 2 <= z {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if A != 1 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
b:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	D = m.G0
	m.G0 = D + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 129
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	f = x
	g = w
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	goto b
g:
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto b
}
func Fn22632(m *base.Module, l0 int32) {
	a := m.M
	var j, k, l, n, o, p, c, d, q, e, r, s, t, u, v, w int32
	var x, f, g, y, b, z, h, A, B, C, i, D int32
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	m.T0[o].(func(*base.Module, int32))(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	q = base.I32_rem_u_s(c, d)
	if q != 0 {
		goto d
	}
	f = c
	g = d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	y = base.I32_div_u_s(f, g)
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = y
	b = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if 2 <= z {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if A != 1 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
b:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	D = m.G0
	m.G0 = D + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 127
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	f = x
	g = w
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	goto b
g:
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto b
}
func Fn22702(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, i, j, k, l, n, o, p, q, r, s, c, t int32
	var u, v, d, w, x, e, y, z, A int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	switch l1 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	case 3:
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 4
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
a:
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	A = m.G0
	m.G0 = A + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if v == 0 {
		goto h
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15399
	goto a
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if s == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15398
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if h == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+452))
		r = *(*int32)(unsafe.Add(a, uint32(q)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15397
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+28))
	o = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, j, 0, k, 1)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
		goto a
	}
b:
	return
i:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 4
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.T0[t].(func(*base.Module, int32))(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto j
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 4
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	m.T0[w].(func(*base.Module, int32))(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn22706(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, i, j, k, l, n, o, p, q, r, s, c, t int32
	var u, v, d, w, x, e, y, z, A int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	switch l1 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	case 3:
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 4
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
a:
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	A = m.G0
	m.G0 = A + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if v == 0 {
		goto h
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15403
	goto a
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if s == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15402
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if h == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+452))
		r = *(*int32)(unsafe.Add(a, uint32(q)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15401
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+28))
	o = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, j, 0, k, 1)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
		goto a
	}
b:
	return
i:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 4
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.T0[t].(func(*base.Module, int32))(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto j
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 4
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	m.T0[w].(func(*base.Module, int32))(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn22884(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, q, b, r, s, t, u, v, w, x, y, d, g, h, z, i int32
	var A, B, C, D, e, j, k, E, l, n, o, f int32
	var F, G, p float64
	c = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		f = c
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if v&1 == 0 {
		goto d
	}
	i = c
e:
	F = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	if A&1 == 0 {
		goto f
	}
	l = i
g:
	G = *(*float64)(unsafe.Add(a, uint32(l1)+128))
	n = l
	p = G
h:
	if base.F64_eq(F, p) != 0 {
		o = n
		goto c
	}
	f = 0
b:
	m.G0 = b + 16
	return f
a:
	return 0
c:
	f = base.B2i32(o <= 0)
	goto b
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+124))
	m.T0[x].(func(*base.Module, int32, int32))(m, l0, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < d {
		o = d
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if g&20 == 4 {
		goto i
	}
	h = -12
j:
	z = h&g | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(z)
	i = d
	goto e
i:
	h = -10
	goto j
f:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+124))
	m.T0[C].(func(*base.Module, int32, int32))(m, l1, b+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < e {
		n = e
		p = float64(0)
		goto h
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	if j&20 == 4 {
		goto k
	}
	k = -12
l:
	E = k&j | 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+140)) = uint8(E)
	l = e
	goto g
k:
	k = -10
	goto l
}
func Fn22887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn22888(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn22896(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn23032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, E, b, F, G, c, H, u, I, J, e, d, v, K, w, f int32
	var L, l, n, N, o, x, O, P, p, y, Q, R, q, z, S, T int32
	var g, h, A, i, U, B, j, V, C, r, D, k, s, W, X int32
	var Y int64
	t = 0
	E = m.G0
	b = E - 32
	m.G0 = b
	F = 17
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(F)
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23905156
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23892412
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < G {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		goto a
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if H == 0 {
		goto a
	}
	u = 1
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if I == 0 {
		n = u
		goto b
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if J == 0 {
		n = u
		goto b
	}
	e = c
	d = 3
d:
	if d < 0 {
		goto e
	}
	if d == 0 {
		goto f
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	w = d - 1
	f = K
g:
	if uint32(f) <= 127 {
		goto h
	}
i:
	l = 0
c:
	if l != 0 {
		goto j
	}
	n = 26
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 377962889304
k:
	g = l0 + 12
	h = b + 28
	A = 6
l:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(i) <= 127 {
		goto m
	}
n:
	B = 0
o:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(B)
	j = int32(*(*uint16)(unsafe.Add(a, uint32(g+2))))
	if uint32(j) <= 127 {
		goto p
	}
q:
	C = 0
r:
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(C)
	r = 2
	D = A - r
	if r < D {
		g = g + 4
		h = h + r
		A = D
		goto l
	}
	k = b + 20
	s = b + 28
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	if s == 0 {
		goto s
	}
	W = Fn28022(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = W
t:
	Y = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn23507(m, l0, b+8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto u
	}
	m.G0 = b + 32
	return l0
j:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if uint32((o-97)&65535) < 26 {
		goto v
	}
	x = o
w:
	O = x & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(O)
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(P)+2)))
	if uint32((p-97)&65535) < 26 {
		goto x
	}
	y = p
y:
	Q = y & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(R)+4)))
	if uint32((q-97)&65535) < 26 {
		goto z
	}
	z = q
A:
	S = z & 65535
	T = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(T)
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(S)
	goto k
e:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if v != 0 {
		w = d
		f = v
		goto g
	}
	l = 1
	goto c
f:
	l = 1
	goto c
h:
	L = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>3)&8188)+uint32(_consts[195])))
	if int32(uint32(L)>>(uint(f)%32))&1 != 0 {
		e = e + 2
		d = w
		goto d
	}
	goto i
v:
	x = o - 32
	goto w
x:
	y = p - 32
	goto y
z:
	z = q - 32
	goto A
m:
	U = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>3)&8188)+uint32(_consts[195])))
	if int32(uint32(U)>>(uint(i)%32))&1 != 0 {
		B = i
		goto o
	}
	goto n
p:
	V = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>3)&8188)+uint32(_consts[195])))
	if int32(uint32(V)>>(uint(j)%32))&1 != 0 {
		C = j
		goto r
	}
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	goto t
u:
	return 0
}
func Fn23198(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, o, b, p, q, r, s, e, f, t, u, g, h, i, j, v int32
	var w, k, l, n, x, y, z, A, B, C, c int32
	var D int64
	_, _ = q, v
	d = 0
	o = m.G0
	b = o - 352
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = d
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(d)
	q = Fn25464(m, l1, 23894432, -1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < s {
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = e
	f = 23894465
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch t {
	case 0:
		i = 9357320
		goto c
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	m.G0 = b + 352
	return
d:
	v = Fn26875(m, b+80, 258, e, f, f, j, 0, b+348)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+337)) = uint8(k)
	l = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if l <= k {
		goto h
	}
	c = l
i:
	if c <= 0 {
		goto b
	}
	if c == 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	goto b
c:
	j = i
	goto d
f:
	i = l0 + 19
	goto c
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if g != 0 {
		goto j
	}
	h = 9357320
k:
	j = h
	goto d
j:
	h = g
	goto k
h:
	n = 8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23894465
	D = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn26494(m, b+24, b+80, b+n, b+348)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn25459(m, l1, b+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if z != 0 {
		goto l
	}
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+348))
	c = C
	goto i
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn25474(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn23323(m *base.Module, l0 int32, l1 float64, l2 int32) {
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
	b = Fn25472(m, 256)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	o = Fn23315(m, b, n, l2)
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
	w = Fn22890(m, b, 1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = w
	y = Fn22890(m, b, 0, l2)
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
	s = Fn25785(m, l1)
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
func Fn23631(m *base.Module, l0 int32, l1 int32) {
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
	Fn23606(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto i
	}
e:
	return
a:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn25474(m, q)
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
func Fn23844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn23900(m, f, l1, l3)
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
	F = Fn23628(m, l1)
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
	c = Fn23599(m, b, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn23900(m, f, c, l3)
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
	Fn24321(m, b - -64, h, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = Fn24731(m, b - -64)
	a = m.M
	if j < 0 {
		goto g
	}
	k = j
h:
	B = Fn26714(m, b - -64)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = k
b:
	D = Fn23597(m, c)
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
func Fn23952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, l, b, h, e, i, n, o, p, q, r, c, s, t, u, v int32
	var w, f, j, x, y, z, A, B, d, C, D, E, F, G, H, I int32
	var J, K, k, L, N, O int32
	_, _, _, _ = q, v, A, F
	g = 0
	l = m.G0
	b = l - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	h = 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 49
	e = b + 32
	i = 9213865
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	n = Fn28022(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = Fn25464(m, b+h, o, p, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = b + 24
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	if l1 == 0 {
		goto c
	}
	s = Fn28022(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = Fn25464(m, b+40, t, u, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = b + 16
	j = 9213888
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	x = Fn28022(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = Fn25464(m, b+40, y, z, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = b + 8
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	if l2 == 0 {
		goto e
	}
	C = Fn28022(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
f:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = Fn25464(m, b+40, D, E, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	if H <= 0 {
		goto g
	}
	k = 23917296
h:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if L != 0 {
		goto i
	}
b:
	m.G0 = b + 96
	return k
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto f
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+40))
	J = Fn26852(m, l0, I, 0, l4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = J
	goto h
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn25474(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24030(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, y, c, z, h, A, e, l, n, B, C, d, D, i, E int32
	var f, o, p, F, q, G, r, s, H, t, j, I, k, u, J, v int32
	var K, L, w, N, g, O, P, Q, R int32
	_, _ = O, Q
	x = m.G0
	b = x - 144
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	c = b + 76
	z = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	h = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if h == 0 {
		goto c
	}
	e = Fn26959(m, h)
	a = m.M
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if e <= 1023 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	n = l | -32
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 1
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = C
	d = b + 12
	D = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
	i = *(*int32)(unsafe.Add(a, uint32(b+140)))
	if i == 0 {
		goto g
	}
	f = Fn26959(m, i)
	a = m.M
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if f <= 1023 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	p = o | -32
i:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f + 1
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if q&1 != 0 {
		goto k
	}
	r = 0
	s = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if s&1 != 0 {
		g = r
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = base.I32_extend16_s(q)
	if t < 0 {
		goto l
	}
	j = t >> 5
m:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = base.I32_extend16_s(s)
	if k < 0 {
		goto n
	}
	u = k >> 5
o:
	if j != u {
		g = r
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if k&2 != 0 {
		goto p
	}
	v = J
q:
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if L&2 != 0 {
		goto r
	}
	w = K
s:
	N = Fn28009(m, w, v, j<<1)
	a = m.M
	g = base.B2i32(base.B2i32(N == 0) != 0)
a:
	O = Fn26714(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = Fn26714(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	m.G0 = b + 144
	return g & 1
c:
	A = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(A)
	goto f
d:
	n = l&31 | e<<5
	goto e
g:
	E = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(E)
	goto j
h:
	p = o&31 | f<<5
	goto i
k:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	g = G
	goto a
l:
	j = H
	goto m
n:
	u = I
	goto o
p:
	v = b + 18
	goto q
r:
	w = b + 82
	goto s
b:
	return 0
}
func Fn24046(m *base.Module, l0 int32) {
	a := m.M
	var b, j, k, f, g, c, h, l, d, n, o, p, q, e, i, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	_, _, _, _, _, _ = u, w, y, A, C, E
	b = 0
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < b {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+1216))
	if 0 < f {
		goto d
	}
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1228)))
	if r != 0 {
		goto f
	}
b:
	u = Fn24049(m, l0+376)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = 23919564
	w = Fn26714(m, l0+308)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = 23919564
	y = Fn26714(m, l0+236)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 23919564
	A = Fn26714(m, l0+160)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 23919564
	C = Fn26714(m, l0+84)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 23919564
	E = Fn26714(m, l0+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = m.G0
	m.G0 = G + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = f
	c = b
	h = b
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+1220))
	d = *(*int32)(unsafe.Add(a, uint32(l+c)))
	if d != 0 {
		goto h
	}
	e = g
i:
	i = h + 1
	if i < e {
		g = e
		c = c + 4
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
		q = *(*int32)(unsafe.Add(a, uint32(l0)+1216))
		e = q
		goto i
	}
a:
	return
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+1220))
	Fn25474(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24129(m *base.Module, l0 int32) {
	a := m.M
	var b, r, s, t, c, u, v, w, d, x, y, z, e, A, B, C int32
	var j, k, f, l, n, D, g, E, F, G, H, h, o, I, p, J int32
	var q int32
	var i int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if b != 0 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if c != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if d != 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if e != 0 {
		goto h
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if j != 0 {
		goto j
	}
k:
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+140)) = uint16(q)
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+132)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = i
	*(*uint16)(unsafe.Add(a, uint32(l0)+128)) = uint16(q)
	return
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.T0[s].(func(*base.Module, int32))(m, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto c
	}
a:
	return
d:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.T0[v].(func(*base.Module, int32))(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto e
f:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.T0[y].(func(*base.Module, int32))(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto g
h:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.T0[B].(func(*base.Module, int32))(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
j:
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+140)))
	if 0 < k {
		goto l
	}
	p = j
m:
	Fn25474(m, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto k
l:
	f = 0
	l = k
	n = 0
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	g = *(*int32)(unsafe.Add(a, uint32(D+f)))
	if g != 0 {
		goto o
	}
	h = l
p:
	o = n + 1
	if o < h {
		f = f + 4
		l = h
		n = o
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	p = I
	goto m
o:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.T0[F].(func(*base.Module, int32))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*int16)(unsafe.Add(a, uint32(l0)+140)))
	h = H
	goto p
}
func Fn24359(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23930556
	f = 0
	k = Fn25594(m, l0+88, 9357320, f, f, f)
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
	q = Fn26747(m, l0+24)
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
	b = Fn25472(m, 824)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 23930492
	goto g
e:
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p + 1
	goto b
	goto b
}
func Fn24534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, z, A, i, t, u, j, d, v, k, B, C, D, l, e, n int32
	var f, b, w, x, o, g, y, p, E, F, G, q, r, s, H, h int32
	c = 0
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if z <= c {
		goto e
	}
f:
	return
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if t == 0 {
		f = i
		b = c
		goto a
	}
	if i <= 0 {
		f = i
		b = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if u <= 0 {
		f = i
		b = c
		goto a
	}
	j = l2
	d = c
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	k = 0
	if d < k {
		l = k
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if B <= d {
		l = k
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(v)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C+d<<2)))
	l = D
c:
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	e = d + 1
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	if n <= e {
		f = n
		b = e
		goto a
	}
	if e < u {
		j = j + 4
		d = e
		goto g
	}
	f = n
	b = e
a:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if w == 0 {
		goto h
	}
	if f <= b {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x <= 0 {
		goto j
	}
	o = l2 + b<<2
	g = 0
k:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	p = 0
	if g < p {
		q = p
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if E <= g {
		q = p
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(y)+12))
	G = *(*int32)(unsafe.Add(a, uint32(F+g<<2)))
	q = G
d:
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	r = g + 1
	s = r + b
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	if H <= s {
		h = s
		goto b
	}
	if r < x {
		o = o + 4
		g = r
		goto k
	}
	h = s
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	goto f
h:
	h = b
	goto b
i:
	h = b
	goto b
j:
	h = b
	goto b
}
func Fn24646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, g, d, h, j, e, k, b, l, c, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, f int32
	_, _, _ = o, r, t
	i = m.G0
	g = 256
	d = i - g
	m.G0 = d
	h = l0 + 12
	Fn22883(m, h, d, g, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e < k {
		f = e
		goto b
	}
	b = Fn25472(m, 580)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 23937488
	c = b + 16
	n = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+168)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(c))) = 23937508
	o = Fn25592(m, b+332)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+356)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = 24309316
	r = Fn25592(m, b+508)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn25592(m, b+544)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn24649(m, c, h, d, l2, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < w {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A + 1
	f = b
b:
	m.G0 = d + 256
	return f
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	f = e
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.T0[y].(func(*base.Module, int32))(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = e
	goto b
}
func Fn24684(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23939072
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
	A = Fn25590(m, l0+284)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn26714(m, l0+220)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn26714(m, l0+156)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn26714(m, l0+92)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn23053(m, l0)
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
	n = Fn24657(m, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn24939(m, n)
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
	Fn25474(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto g
n:
	Fn26018(m, i)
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
	Fn24674(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn24939(m, e)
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
func Fn25062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 24309316
	if l1|l2 != 0 {
		goto h
	}
i:
	if l0 == 0 {
		goto b
	}
	g = Fn12170(m, l0, 23917656, 23894368, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if g != 0 {
		goto j
	}
	h = Fn12170(m, l0, 23917656, 23935392, 0)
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
	C = Fn26722(m, b+80, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn26714(m, b+16)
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
	N = Fn26714(m, b+80)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = n
	goto g
h:
	Fn26748(m, b+80, l1, l2)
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
	Fn26969(m, d, j, c)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	f = J
c:
	K = Fn26973(m, f, l2, c, l3)
	a = m.M
	l = K
	goto n
p:
	j = b + 86
	goto q
}
func Fn25108(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, i, r, s, e, f, j, g, t, d, u, c, h, k, v int32
	var w, x, l, n, y, z, A, o, p, B, C int32
	_, _, _ = v, y, B
	q = m.G0
	b = q - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+16))
	e = 0
	f = s
c:
	j = 2
	g = base.I32_div_s(e+f, j)
	t = *(*int32)(unsafe.Add(a, uint32(i+g<<(uint(j)%32))))
	d = t & 16777215
	u = base.B2i32(l1 < d)
	if l1 < d {
		goto d
	}
	c = g
e:
	if u|base.B2i32(uint32(d) < uint32(l1)) == 0 {
		goto f
	}
	if l1 < d {
		goto g
	}
	h = f
h:
	if 1 < h-c {
		e = c
		f = h
		goto c
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(i+c<<2)))
	if l1 != k&16777215 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(x+c<<1))))
	n = int32(uint32(k) >> 24)
	if n == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = 1
	p = A + l<<(uint(o)%32)
	B = Fn26695(m, l2, p, 0, n+o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
a:
	m.G0 = b + 16
	return
d:
	c = e
	goto e
g:
	h = g
	goto h
i:
	v = Fn26725(m, l2, l1)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto a
	}
b:
	return
j:
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(l)
	y = Fn26695(m, l2, b+14, 0, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn25187(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	E = Fn26631(m, l1)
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
	n = Fn25190(m, T, g)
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
	V = Fn26600(m, l1, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn25280(m *base.Module, l0 int32) {
	a := m.M
	var y, z, c, A, B, g, C, l, d, n, D, h, i, E, e, j int32
	var o, p, q, r, s, t, b, F, f, u, G, H, I, J, K, v int32
	var w, L, N, O, k, x, P int32
	_, _ = A, J
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+261)) = uint8(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+260)))
	if z != 0 {
		goto b
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+136)))
	if v&1 != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	k = base.I32_extend16_s(v)
	if k < 0 {
		goto d
	}
	x = k >> 5
e:
	if x != 0 {
		goto f
	}
g:
	return
b:
	c = l0 + 132
	A = Fn26720(m, c, l0+68)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto h
	}
	g = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l0)+136)))
	if l < g {
		goto i
	}
	d = l >> 5
j:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if n&1 != 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = base.I32_extend16_s(n)
	if h&2 != 0 {
		goto l
	}
	i = D
m:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h < 0 {
		goto n
	}
	e = h >> 5
o:
	if g < e {
		goto p
	}
	j = e
q:
	o = e - j
	if d < o {
		goto r
	}
	p = o
s:
	q = 0
	if q <= d {
		goto t
	}
	r = q
u:
	s = Fn26962(m, i+j<<1, 95, r)
	a = m.M
	if s != 0 {
		goto v
	}
	t = -1
w:
	b = t
x:
	if 0 < b {
		goto y
	}
	J = Fn26720(m, c, l0+196)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		return
	}
h:
	return
i:
	d = C
	goto j
k:
	b = -1
	goto x
l:
	i = l0 + 138
	goto m
n:
	e = E
	goto o
p:
	j = g
	goto q
r:
	p = d
	goto s
t:
	r = p
	goto u
v:
	t = (s - i) >> 1
	goto w
y:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l0)+136)))
	if f < 0 {
		goto z
	}
	u = f >> 5
A:
	if uint32(u) <= uint32(b) {
		goto a
	}
	if uint32(b) <= 1023 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = b
	H = f | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+136)) = uint16(H)
a:
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+261)) = uint8(I)
	return
z:
	u = F
	goto A
B:
	G = f&31 | b<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+136)) = uint16(G)
	goto a
c:
	w = l0 + 132
	L = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if L&1 != 0 {
		goto C
	}
D:
	return
C:
	N = 2
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(N)
	goto D
d:
	x = O
	goto e
f:
	P = k & 30
	*(*uint16)(unsafe.Add(a, uint32(l0)+136)) = uint16(P)
	goto g
}
func Fn25642(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, r, s, t, u, c, g, h, d, i, v, w, j, x int32
	var y, z, e, k, l, f, n, A, B, o, C, D, E, F, G, H int32
	var I int32
	_ = D
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn26834(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if c != 0 {
		goto e
	}
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	Fn25474(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if e != 0 {
		goto g
	}
h:
	D = Fn23438(m, l0+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn26438(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn26438(m, H)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		return l0
	}
a:
	return 0
c:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 0 {
		goto i
	}
j:
	Fn24939(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn25474(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto j
e:
	g = c - 4
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h != 0 {
		goto k
	}
l:
	Fn24939(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto f
k:
	d = h * 28
m:
	i = d + c
	v = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if v != 0 {
		goto n
	}
o:
	j = d - 28
	if j != 0 {
		d = j
		goto m
	}
	goto l
n:
	Fn25661(m, i-28)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto o
g:
	k = e - 4
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != 0 {
		goto p
	}
q:
	Fn24939(m, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto h
p:
	f = l * 28
r:
	n = f + e
	A = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if A != 0 {
		goto s
	}
b:
	o = f - 28
	if o != 0 {
		f = o
		goto r
	}
	goto q
s:
	Fn25661(m, n-28)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25680(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn25688(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, d, i, j, k, l, n, o, p, q, r, s, t, e int32
	var u, v, w, x, y, z, A, c, B, C, f, D, E, F, G int32
	_ = i
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g <= 0 {
		goto b
	}
c:
	return 0
b:
	b = Fn25472(m, 56)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 23990828
	i = 23953872
	j = *(*int32)(unsafe.Add(a, _consts[196]))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(j)
	k = *(*int32)(unsafe.Add(a, _consts[197]))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(k)
	l = *(*int32)(unsafe.Add(a, _consts[198]))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(l)
	n = *(*int32)(unsafe.Add(a, _consts[199]))
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(n)
	o = *(*int32)(unsafe.Add(a, _consts[200]))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(o)
	p = *(*int32)(unsafe.Add(a, _consts[201]))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(p)
	q = *(*int32)(unsafe.Add(a, _consts[202]))
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(q)
	r = *(*int32)(unsafe.Add(a, _consts[203]))
	*(*uint16)(unsafe.Add(a, uint32(b)+18)) = uint16(r)
	s = *(*int32)(unsafe.Add(a, _consts[204]))
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(s)
	t = *(*int32)(unsafe.Add(a, _consts[205]))
	*(*uint16)(unsafe.Add(a, uint32(b)+22)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 23953960
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 23954000
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 23969840
	e = int32(*(*uint16)(unsafe.Add(a, _consts[206])))
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(e)
	u = *(*int32)(unsafe.Add(a, _consts[207]))
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(u)
	v = *(*int32)(unsafe.Add(a, _consts[208]))
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(v)
	w = int32(uint32(e)>>3) - 65
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < x {
		goto e
	}
	c = Fn25472(m, 44)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.T0[F].(func(*base.Module, int32))(m, b)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto c
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	return 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.T0[z].(func(*base.Module, int32))(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(C)
	f = 23970324
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 23970184
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 23970464
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	return c
}
func Fn26014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, h, b, r, i, s, t, u, v, w, x, y, z, A, j, B int32
	var k, C, l, e, D, f, n, o, E, p, F, G, q, H, I, J int32
	var K, L, N, d, O, P, g int32
	_, _ = z, O
	c = 0
	h = m.G0
	b = h + -64
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c < r {
		g = c
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if i != -1 {
		goto d
	}
e:
	w = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l1, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+80)))
	if j&1 != 0 {
		goto f
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if k&1 != 0 {
		d = c
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	l = base.I32_extend16_s(j)
	if l < 0 {
		goto g
	}
	e = l >> 5
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = base.I32_extend16_s(k)
	if f < 0 {
		goto i
	}
	n = f >> 5
j:
	if e != n {
		d = c
		goto b
	}
	o = l0 + 76
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&2 != 0 {
		goto k
	}
	p = E
l:
	F = *(*int32)(unsafe.Add(a, uint32(o)+16))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if G&2 != 0 {
		goto m
	}
	q = F
n:
	H = Fn28009(m, q, p, e<<1)
	a = m.M
	if base.B2i32(H == 0) == 0 {
		d = c
		goto b
	}
o:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+56))
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, l2, I)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
b:
	O = Fn26714(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = d
c:
	m.G0 = b - -64
	return g
d:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+40))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != i {
		g = c
		goto c
	}
	goto e
a:
	return 0
f:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if B&1 != 0 {
		goto o
	}
	d = c
	goto b
g:
	e = C
	goto h
i:
	n = D
	goto j
k:
	p = h + -58
	goto l
m:
	q = l0 + 82
	goto n
}
func Fn26072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn26072(m, l0, h, t, b)
	a = m.M
	Fn26072(m, l0, h, H-G, b)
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
	Fn26072(m, l0, j, x, b)
	a = m.M
	Fn26072(m, l0, j, Q-P, b)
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
func Fn26125(m *base.Module, l0 int32, l1 int32) int32 {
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
		c = int32(uint32(l0)>>4)&268435454 + 24185200
		goto b
	}
	if uint32(l0) < 56320 {
		goto d
	}
	f = 0
e:
	if uint32(l0) <= 65535 {
		c = int32(uint32(l0)>>4)&268435454 + f + 24185200
		goto b
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[209]))))
	c = int32(uint32(l0)>>4)&126 + j<<1 + 24185200
b:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<3+l0&31<<1)+uint32(_consts[210]))))
	g = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[211])))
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
	n = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[212]))))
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
func Fn26404(m *base.Module, l0 int32, l1 int32) {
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
	Fn26423(m, l0)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24299712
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24299704
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + n
	return
f:
	return
}
func Fn26465(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, e, f, h, v, i, j, k, l, n, o, p, b, c, q, w int32
	var r, x, s, y, t, z, d, A, B, C, D, u int32
	if l2 <= 0 {
	} else {
		g = l2 & 7
		if g == 0 {
			n = l0
			o = l1
			p = l2
		} else {
			e = l0
			f = l1
			h = g
			for {
				v = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
				*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(v)
				i = f + 2
				j = 1
				k = e + j
				l = h - j
				if l != 0 {
					e = k
					f = i
					h = l
					continue
				}
				break
				break
			}
			n = k
			o = i
			p = l2 & -8
		}
		if uint32(l2) < 8 {
		} else {
			b = n
			c = o
			q = p + 8
			for {
				w = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
				*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(w)
				r = 2
				x = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
				*(*uint16)(unsafe.Add(a, uint32(c+r))) = uint16(x)
				s = 4
				y = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
				*(*uint16)(unsafe.Add(a, uint32(c+s))) = uint16(y)
				t = 6
				z = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
				*(*uint16)(unsafe.Add(a, uint32(c+t))) = uint16(z)
				d = 8
				A = int32(*(*uint8)(unsafe.Add(a, uint32(b+s))))
				*(*uint16)(unsafe.Add(a, uint32(c+d))) = uint16(A)
				B = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
				*(*uint16)(unsafe.Add(a, uint32(c+10))) = uint16(B)
				C = int32(*(*uint8)(unsafe.Add(a, uint32(b+t))))
				*(*uint16)(unsafe.Add(a, uint32(c+12))) = uint16(C)
				D = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
				*(*uint16)(unsafe.Add(a, uint32(c+14))) = uint16(D)
				u = q - d
				if d < u {
					b = b + d
					c = c + 16
					q = u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn26466(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, r, h, i, j, k, l, c, d, n, e, s, o, f, t, p int32
	var g, q int32
	if l2 <= 0 {
		goto a
	}
	if l2&1 != 0 {
		goto c
	}
	j = l0
	k = l1
	l = l2
d:
	if l2 == 1 {
		goto a
	}
	c = j
	d = k
	n = l + 2
e:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if uint32(e) <= 127 {
		goto f
	}
g:
	o = 0
h:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(o)
	f = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if uint32(f) <= 127 {
		goto i
	}
b:
	p = 0
j:
	*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(p)
	g = 2
	q = n - g
	if g < q {
		c = c + 4
		d = d + g
		n = q
		goto e
	}
a:
	return
c:
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(b) <= 127 {
		goto k
	}
l:
	h = 0
m:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(h)
	i = 1
	j = l0 + 2
	k = l1 + i
	l = l2 - i
	goto d
k:
	r = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b)>>3)&8188)+uint32(_consts[195])))
	if int32(uint32(r)>>(uint(b)%32))&1 != 0 {
		h = b
		goto m
	}
	goto l
f:
	s = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>3)&8188)+uint32(_consts[195])))
	if int32(uint32(s)>>(uint(e)%32))&1 != 0 {
		o = e
		goto h
	}
	goto g
i:
	t = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>3)&8188)+uint32(_consts[195])))
	if int32(uint32(t)>>(uint(f)%32))&1 != 0 {
		p = f
		goto j
	}
	goto b
	goto b
}
func Fn26530(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, g, e, f, i, l, n, h, j, c, o, p, q, r, s int32
	var t, u, b int32
	if 0 <= l1 {
		g = l1
		e = l1
		goto b
	}
	d = Fn28022(m, l0)
	a = m.M
	if 0 <= d {
		goto e
	}
	k = Fn28022(m, l0)
	a = m.M
	g = d
	e = k
b:
	if 3 < uint32(e-5) {
		goto c
	}
	f = l0
	i = e
f:
	l = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(uint32((l&223-65)&255) < 26) == 0 {
		goto g
	}
h:
	h = 1
	j = i - h
	if j != 0 {
		f = f + h
		i = j
		goto f
	}
	b = h
a:
	return b
c:
	c = 0
	if g != 4 {
		b = c
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 9 < uint32((o-48)&255) {
		b = c
		goto a
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(l0)+1)))
	if base.B2i32(uint32((p&223-65)&255) < 26) == 0 {
		goto i
	}
j:
	r = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	if base.B2i32(uint32((r&223-65)&255) < 26) == 0 {
		goto k
	}
l:
	t = int32(*(*int8)(unsafe.Add(a, uint32(l0)+3)))
	if base.B2i32(uint32((t&223-65)&255) < 26) == 0 {
		goto m
	}
d:
	b = 1
	goto a
e:
	g = d
	e = d
	goto b
g:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 9 < uint32((n-48)&255) {
		goto c
	}
	goto h
i:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if 9 < uint32((q-48)&255) {
		b = c
		goto a
	}
	goto j
k:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if 9 < uint32((s-48)&255) {
		b = c
		goto a
	}
	goto l
m:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if 9 < uint32((u-48)&255) {
		b = c
		goto a
	}
	goto d
	goto d
}
func Fn26538(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = Fn25472(m, 56)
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
	e = Fn25472(m, d<<2)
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
	Fn25474(m, s)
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
	y = Fn25464(m, b, w, x, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26585(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, I, q, f, r, d, s, t, u, v, J, w, g, l, K, x int32
	var h, y, z, A, B, L, C, i, n, N, D, j, e, o, E, O int32
	var P, Q, R, S, c, T, U, V, k, F, W, X, Y, Z, aa, b int32
	var G, H int32
	p = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if q <= p {
		goto f
	}
	f = l0 + 8
	r = q
	d = p
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = t + 1
	v = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if v <= u {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	w = 12
	g = J + t*w + w
	l = u
i:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 <= K {
		goto j
	}
	x = l + 1
	if x < v {
		g = g + 12
		l = x
		goto i
	}
	h = 0
b:
	if h == 0 {
		goto k
	}
	e = h
l:
	if l1 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if O == 0 {
		goto m
	}
n:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if Q == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if R != 1 {
		b = d
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if S != 0 {
		b = d
		goto a
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn26454(m, T, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = 1
	F = V - k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	if F != 0 {
		b = k
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = W - 1
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if X == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	b = k
a:
	G = r - 1
	if G != 0 {
		r = G
		d = b
		goto g
	}
	H = b
p:
	return base.I32_extend8_s(H)
f:
	return 0
h:
	h = 0
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	h = g
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = z + 1
	B = *(*int32)(unsafe.Add(a, uint32(y)+28))
	if B <= A {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	C = 12
	i = L + z*C + C
	n = A
r:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 <= N {
		goto s
	}
	D = n + 1
	if D < B {
		i = i + 12
		n = D
		goto r
	}
	j = 0
e:
	if j == 0 {
		H = d
		goto p
	}
	e = j
	goto l
q:
	j = 0
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	j = i
	goto e
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if o == P {
		b = d
		goto a
	}
	goto n
d:
	return 0
o:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	m.T0[Z].(func(*base.Module, int32))(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	b = k
	goto a
}
func Fn26598(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn25472(m, c<<2)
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
	Fn27068(m, k)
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
	Fn25474(m, j)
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
	Fn25474(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn26607(m *base.Module, l0 int32) int32 {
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
	Fn25474(m, d)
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
	Fn25474(m, f)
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
	t = Fn26687(m, g)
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
	goto l
m:
	Fn25474(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto n
}
func Fn26613(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, i, j, e, k, l, n, b, o, p, z, A, B, q, C, D int32
	var E, F, G, f, g, r, s, d, t, u, H, I, v, w, h, x int32
	var J, y int32
	c = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = 2
	e = base.I32_div_s(i, j)
	if i < j {
		h = c
		goto a
	}
	k = 3
	l = e & k
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(k) <= uint32(e-1) {
		goto b
	}
	r = c
	s = c
c:
	d = n + s<<3
	t = r
	u = l
d:
	H = *(*int32)(unsafe.Add(a, uint32(d+4)))
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	v = H + t - I
	w = u - 1
	if w != 0 {
		d = d + 8
		t = v
		u = w
		goto d
	}
	h = v
a:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if x != 0 {
		goto e
	}
	y = c
f:
	return y + h
b:
	b = n
	o = c
	p = c
g:
	z = *(*int32)(unsafe.Add(a, uint32(b+28)))
	A = *(*int32)(unsafe.Add(a, uint32(b+20)))
	B = *(*int32)(unsafe.Add(a, uint32(b+12)))
	q = 4
	C = *(*int32)(unsafe.Add(a, uint32(b+q)))
	D = *(*int32)(unsafe.Add(a, uint32(b+24)))
	E = *(*int32)(unsafe.Add(a, uint32(b+16)))
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(b+8)))
	f = z + (A + (B + (C + o))) - (D + (E + (F + G)))
	g = p + q
	if e&1073741820 != g {
		b = b + 32
		o = f
		p = g
		goto g
	}
	if l == 0 {
		h = f
		goto a
	}
	r = f
	s = g
	goto c
e:
	J = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = J
	goto f
}
func Fn26687(m *base.Module, l0 int32) int32 {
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
	e = Fn26607(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn24939(m, e)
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
	Fn25474(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	i = Fn26607(m, d)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return l0
	}
a:
	return 0
}
func Fn26988(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, c, f, b, g, s, t, u, v, w int32
	var x, y, z, A, h, B, C, D, E, F, d, i, j int32
	var G, k int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if e == l {
		goto b
	}
	c = e
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = int32(*(*uint16)(unsafe.Add(a, uint32(f+c<<1))))
	if b&64512 != 55296 {
		goto d
	}
	g = c + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g < s {
		goto e
	}
	k = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	w = m.T0[v].(func(*base.Module, int32, int64, int32) int32)(m, l0, k, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	h = 0
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	D = m.T0[C].(func(*base.Module, int32, int64, int32) int32)(m, l0, k, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = F - 1
	if D == 0 {
		j = -1
		goto h
	}
	d = h
i:
	if d&64512 == 56320 {
		goto j
	}
	i = b
k:
	j = i
h:
	return j
b:
	G = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(n)+24))
	p = m.T0[o].(func(*base.Module, int32, int64, int32) int32)(m, l0, G, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = r
	goto c
a:
	return 0
l:
	return -1
d:
	return b
e:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(f+g<<1))))
	d = t
	goto i
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(y+z<<1))))
	h = A
	goto g
j:
	i = b<<10 + d - 56613888
	goto k
}
func Fn27010(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn27127(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h, i, b, l, n, o, j int32
	var k int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	if e != 0 {
		c = e
		for {
			f = *(*int32)(unsafe.Add(a, uint32(c)+12))
			Fn28045(m, c)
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
			Fn28045(m, d)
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
	Fn28045(m, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+500)) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+268)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+608)) = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+478)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	Fn28045(m, n)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+216)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = b
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if o == b {
		*(*int32)(unsafe.Add(a, uint32(l0)+568)) = 0
		j = *(*int32)(unsafe.Add(a, uint32(l0)+576))
		if j != 0 {
			Fn28045(m, j)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(l0)+576)) = 0
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+572)) = 0
	} else {
	}
	return
}
func Fn27158(m *base.Module, l0 int32) {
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
	Fn27143(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+684)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+680)) = k
	s = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	Fn27143(m, s)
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
	if g != 24332176 {
		goto i
	}
	i = 256
	c = Fn28044(m, i)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 24332176
	j = 0
	goto k
a:
	return
l:
	l = Fn27140(m, l0, 11)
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
	Fn27228(m, l0, 8397351, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn27148(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
}
func Fn27175(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, f, o, b, i, p, q, r, s, d, t, j, c, u, v int32
	var w, x, y, g, z, e, h, k int32
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	if l0 != 0 {
		goto d
	}
	k = -2
e:
	return k
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if 2 <= uint32(l-5) {
		goto f
	}
	f = Fn27241(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f < 0 {
		e = f
		goto b
	}
	b = f
g:
	if b == 0 {
		goto h
	}
	if 5 <= uint32(b) {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	Fn27222(m, l0, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
j:
	g = Fn27241(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if 0 <= g {
		b = g
		goto g
	}
	e = g
b:
	h = e
c:
	k = h
	goto e
f:
	Fn27228(m, l0, 8510731, 0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return -2
	}
a:
	return 0
h:
	i = -2
	p = Fn27230(m, 1, 0, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		e = i
		goto b
	}
	r = Fn27226(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if 0 <= r {
		goto j
	}
	e = i
	goto b
i:
	d = Fn28044(m, b-3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if d == 0 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	c = b - 4
	if c != 0 {
		goto l
	}
m:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(c+d))) = uint8(v)
	Fn27222(m, l0, j+c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = c
	goto c
k:
	Fn27228(m, l0, 8397351, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = -2
	goto c
l:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	base.MemoryCopy(m, d, u+j, c)
	goto m
}
func Fn27289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, w, X, Y, x, Z, l, b, aa, n, c, ab, y, o, f, ac int32
	var z, A, p, B, C, q, D, E, F, r, G, d, e, h, H, I int32
	var J, s, K, L, t, i, N, u, j, k, v, O, P, Q, R, ad int32
	var S, ae, af, T, U, ag, ah, g, V int32
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	W = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if W == 3 {
		goto g
	}
	if l0 != 0 {
		goto h
	}
	U = 0
i:
	ag = Fn12035(m, U, l1, l2, l3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto j
	}
	g = ag
b:
	return g
g:
	w = -4
	X = Fn28022(m, l1)
	a = m.M
	if 107 < uint32(X) {
		g = w
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if Y != 3 {
		g = w
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	l = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(32)))
	b = Fn28044(m, l)
	a = m.M
	if b == 0 {
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b-4))))
	if aa&3 == 0 {
		goto d
	}
	if l == 0 {
		goto d
	}
	base.MemoryFill(m, b, int32(0), l)
d:
	if b == 0 {
		g = -10
		goto b
	}
	n = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(112)))
	c = Fn28044(m, n)
	a = m.M
	if c == 0 {
		goto e
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c-4))))
	if ab&3 == 0 {
		goto e
	}
	if n == 0 {
		goto e
	}
	base.MemoryFill(m, c, int32(0), n)
e:
	if c == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	if x != 0 {
		goto l
	}
	y = 6
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	o = 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 112
	f = c + 2
	if (l1^f)&o != 0 {
		goto n
	}
	if l1&3 == 0 {
		d = l1
		e = f
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(z)
	if z == 0 {
		goto a
	}
	V = 3
	A = c + V
	p = l1 + 1
	if p&V == 0 {
		goto o
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(B)
	if B == 0 {
		goto a
	}
	C = c + 4
	q = l1 + 2
	if q&3 == 0 {
		goto p
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(D)
	if D == 0 {
		goto a
	}
	E = 3
	F = c + 5
	r = l1 + E
	if r&E == 0 {
		goto q
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(G)
	if G == 0 {
		goto a
	}
	d = l1 + 4
	e = c + 6
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	H = -2139062144
	if (16843008-h|h)&H != H {
		u = d
		j = h
		k = e
		goto f
	}
	I = d
	J = h
	s = e
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = J
	K = 4
	L = s + K
	t = I + K
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	N = -2139062144
	if (16843008-i|i)&N == N {
		I = t
		J = i
		s = L
		goto r
	}
	u = t
	j = i
	k = L
f:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(j)
	if j&255 == 0 {
		goto a
	}
	v = u + 1
	O = k
s:
	P = 1
	Q = O + P
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(R)
	if R != 0 {
		v = v + P
		O = Q
		goto s
	}
a:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ad != 64 {
		g = 0
		goto b
	}
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(S)
	ae = Fn28022(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae + 2
	return S
k:
	Fn28045(m, b)
	a = m.M
	return -10
l:
	y = x
	goto m
n:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	u = l1
	j = ac
	k = f
	goto f
o:
	d = p
	e = A
	goto c
p:
	d = q
	e = C
	goto c
q:
	d = r
	e = F
	goto c
h:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if af != 0 {
		goto t
	}
	T = 0
u:
	U = T
	goto i
t:
	T = l0
	goto u
j:
	return 0
}
func Fn27292(m *base.Module, l0 int32) {
	a := m.M
	var f, n, c, g, b, h, o, p, d, i, q, r, s, t, j, u int32
	var e, k, v, w, x, l, y, z, A, B, C, D, E, F, G int32
	f = 0
	if l0 == f {
		goto a
	}
	if l0 == 25711388 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if n&2 != 0 {
		goto c
	}
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if b != 0 {
		goto e
	}
f:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if o == 1 {
		goto g
	}
h:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if G&1 != 0 {
		goto i
	}
	base.MemoryFill(m, l0, int32(0), int32(68))
a:
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if c != 0 {
		goto j
	}
k:
	goto d
j:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g != 24332176 {
		goto l
	}
m:
	Fn28045(m, c)
	a = m.M
	goto k
l:
	Fn28045(m, g)
	a = m.M
	goto m
e:
	if b != 0 {
		goto n
	}
o:
	goto f
n:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h != 24332176 {
		goto p
	}
q:
	Fn28045(m, b)
	a = m.M
	goto o
p:
	Fn28045(m, h)
	a = m.M
	goto q
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = p + 4
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i != 24332176 {
		goto r
	}
s:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 24332176
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn28045(m, q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn28045(m, s)
	a = m.M
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if t&4 == 0 {
		goto b
	}
	j = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if u < j {
		goto b
	}
	e = j
	k = f
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = *(*int32)(unsafe.Add(a, uint32(w+e)))
	Fn28045(m, x)
	a = m.M
	l = k + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l <= y {
		e = e + 4
		k = l
		goto t
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn28045(m, A)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	Fn28045(m, C)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	Fn28045(m, E)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn28045(m, F)
	a = m.M
	goto h
r:
	Fn28045(m, i)
	a = m.M
	goto s
i:
	Fn28045(m, l0)
	a = m.M
	return
}
func Fn27317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var l, n, a, c, e, d, f, t, u, o, v, p, w, i, j, k int32
	var q, r, s, g, h int32
	l = 0
	if l2 <= l {
		goto c
	}
	a = l0
	c = l1
	e = l2
	d = l
d:
	f = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	switch f - 142 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	if f == 0 {
		g = c
		h = d
		goto a
	}
	if base.I32_extend8_s(f) < 0 {
		goto g
	}
	i = f
	j = -1
	k = a + 1
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	q = d + 1
	r = c + 4
	s = e + j
	if 0 < s {
		a = k
		c = r
		e = s
		d = q
		goto d
	}
	g = r
	h = q
a:
	*(*int32)(unsafe.Add(b, uint32(g))) = 0
	return h
c:
	n = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	return n
f:
	if uint32(e) < 3 {
		g = c
		h = d
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	o = u<<8 | 9371648
	*(*int32)(unsafe.Add(b, uint32(c))) = o
	v = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	i = o | v
	j = -3
	k = a + 3
	goto b
e:
	if e == 1 {
		g = c
		h = d
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	i = t | 36352
	j = -2
	k = a + 2
	goto b
g:
	if e == 1 {
		g = c
		h = d
		goto a
	}
	p = f << 8
	*(*int32)(unsafe.Add(b, uint32(c))) = p
	w = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	i = p | w
	j = -2
	k = a + 2
	goto b
}
func Fn27318(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn27460(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var o, p, q, b, ac, ad, ae, af, r, ag, ah, ai, c, s, k, aj int32
	var t, ak, u, v, al, am, an, ao, w, e, x, y, l, z, A, f int32
	var B, C, D, E, F, G, H, I, J, K, L, g, N, h, O, P int32
	var ap, Q, R, S, T, aq, d, i, ar, as, U, at, au, V, av, aw int32
	var ax, W, ay, az, aA, X, aB, aC, Y, aD, aE, aF, aG, aH int32
	var j, aI, n, aJ, aK, aL, Z, aa, ab, aM int64
	o = 0
	p = m.G0
	q = -64
	b = (p - 192) & q
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	ac = *(*int32)(unsafe.Add(a, uint32(l3+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	aI = *(*int64)(unsafe.Add(a, uint32(l3+20)))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = aI
	ad = *(*int32)(unsafe.Add(a, uint32(l3+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae & 67108863
	af = *(*int32)(unsafe.Add(a, uint32(l3+3)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = int32(uint32(af)>>2) & 67108611
	r = 6
	ag = *(*int32)(unsafe.Add(a, uint32(l3+r)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = int32(uint32(ag)>>4) & 67092735
	ah = *(*int32)(unsafe.Add(a, uint32(l3+9)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = int32(uint32(ah)>>(uint(r)%32)) & 66076671
	ai = *(*int32)(unsafe.Add(a, uint32(l3+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = int32(uint32(ai)>>8) & 1048575
	c = b - q
	Fn27458(m, c, l1, l2)
	a = m.M
	n = *(*int64)(unsafe.Add(a, uint32(c+56)))
	if n != j {
		s = c - -64
		k = base.I32_wrap_i64(n)
		aj = 1
		*(*uint8)(unsafe.Add(a, uint32(s+k))) = uint8(aj)
		if 15 < uint64(n+1) {
		} else {
			t = 15 - k
			if t == 0 {
			} else {
				base.MemoryFill(m, c+k+65, int32(0), t)
			}
		}
		ak = 1
		*(*uint8)(unsafe.Add(a, uint32(c+80))) = uint8(ak)
		Fn27464(m, c, s, 16)
		a = m.M
	} else {
	}
	u = 52
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(c+u))))
	aK = int64(*(*uint32)(unsafe.Add(a, uint32(c+48))))
	aL = int64(*(*uint32)(unsafe.Add(a, uint32(c+44))))
	v = 20
	al = *(*int32)(unsafe.Add(a, uint32(c+v)))
	am = *(*int32)(unsafe.Add(a, uint32(c+36)))
	an = *(*int32)(unsafe.Add(a, uint32(c+32)))
	ao = *(*int32)(unsafe.Add(a, uint32(c+28)))
	w = *(*int32)(unsafe.Add(a, uint32(c+24)))
	e = 26
	x = ao + int32(uint32(w)>>(uint(e)%32))
	y = an + int32(uint32(x)>>(uint(e)%32))
	l = am + int32(uint32(y)>>(uint(e)%32))
	z = 5
	A = al + int32(uint32(l)>>(uint(e)%32))*z
	f = 67108863
	B = A & f
	C = B + z
	D = w&f + int32(uint32(A)>>(uint(e)%32))
	E = int32(uint32(C)>>(uint(e)%32)) + D
	F = x & f
	G = int32(uint32(E)>>(uint(e)%32)) + F
	H = y & f
	I = int32(uint32(G)>>(uint(e)%32)) + H
	J = int32(uint32(I)>>(uint(e)%32)) + l&f
	K = J - 67108864
	L = 31
	g = K >> (uint(L) % 32)
	N = int32(uint32(K)>>(uint(L)%32)) - 1
	h = N & f
	O = g&D | h&E
	P = O<<(uint(e)%32) | (h&C | g&B)
	ap = *(*int32)(unsafe.Add(a, uint32(c+40)))
	Q = P + ap
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	R = g&F | h&G
	Z = base.I64_extend_i32_u(base.B2i32(uint32(Q) < uint32(P))) + (aL + base.I64_extend_i32_u(int32(uint32(O)>>6)|R<<(uint(v)%32)))
	*(*uint32)(unsafe.Add(a, uint32(b+u))) = uint32(Z)
	S = g&H | h&I
	aa = 32
	ab = aK + base.I64_extend_i32_u(S<<14|int32(uint32(R)>>12)) + int64(uint64(Z)>>(uint(aa)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+56))) = uint32(ab)
	aM = aJ + base.I64_extend_i32_u((N&J|g&l)<<8|int32(uint32(S)>>18)) + int64(uint64(ab)>>(uint(aa)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+60))) = uint32(aM)
	Fn27550(m, c, 88)
	a = m.M
	T = 0
	aq = m.G0
	d = aq - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 48
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(T)
	i = T
	for {
		ar = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
		as = *(*int32)(unsafe.Add(a, uint32(d)+12))
		U = as + i
		at = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
		au = *(*int32)(unsafe.Add(a, uint32(d)+8))
		V = au + i
		av = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
		aw = ar | (at ^ av)
		*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aw)
		ax = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
		W = 1
		ay = int32(*(*uint8)(unsafe.Add(a, uint32(U+W))))
		az = int32(*(*uint8)(unsafe.Add(a, uint32(V+W))))
		aA = ax | (ay ^ az)
		*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aA)
		X = i + 2
		if X != 16 {
			i = X
			continue
		}
		break
		break
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aB)
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	Y = 1
	aD = aC - Y
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aD)
	aE = int32(*(*uint16)(unsafe.Add(a, _consts[213])))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	aG = int32(uint32(aE)>>2) ^ int32(uint32(aF)>>15)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aG)
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	m.G0 = p
	return aH - Y
}
func Fn27663(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn27693(m, l0, 0, 0, -1, 25527160, c)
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
	l = Fn27664(m, d, l1, b+4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l != 0 {
		o = l
		goto h
	}
	Fn27700(m, d)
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
	y = *(*int32)(unsafe.Add(a, _consts[214]))
	if y <= f {
		j = i
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[215])))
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
	Fn28045(m, B)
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
	t = *(*int32)(unsafe.Add(a, _consts[214]))
	if t <= e {
		h = g
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(e<<3)+uint32(_consts[215])))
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
	*(*int32)(unsafe.Add(a, _consts[30])) = v
	goto o
i:
	A = *(*int32)(unsafe.Add(a, uint32(b+4)+4))
	*(*int32)(unsafe.Add(a, _consts[30])) = A
	goto j
}
func Fn27830(m *base.Module, l0 int32) {
	var a, b int32
	Fn27828(m)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn27956(m)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn27787(m, l0)
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
