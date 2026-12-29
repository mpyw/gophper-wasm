//go:build !arm64 && !amd64

package p172

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p171"
	"unsafe"
)

func Fn214(m *base.Module, l0 int32, l1 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if i == 8 {
		goto c
	}
	f = 0
d:
	k = Fn9566(m, h, f, 9069318, b)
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
	s = Fn11261(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	d = c - 16
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn9582(m, l1, 8866446, 12, u+104)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*float64)(unsafe.Add(a, uint32(w)+112))
	Fn9580(m, l1, 8851548, 8, D)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*float64)(unsafe.Add(a, uint32(y)+120))
	Fn9580(m, l1, 8851598, 9, E)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+128))
	Fn9582(m, l1, 8504518, 8, B)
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
	Fn151(m, p)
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
func Fn703(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, e, c, f, l, n, o, b, g, h, i, p, q, r, s int32
	var d int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(e-68)))
	if c == 0 {
		goto e
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e-72))))
	if n == 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return
d:
	Fn9528(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
e:
	f = 0
	Fn11878(m, f, 8916504, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
f:
	o = m.G0
	b = o - 32
	m.G0 = b
	g = 7
	if c == 0 {
		d = g
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+97)))
	switch h - 109 {
	case 0, 9:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto g
	default:
	}
	if h == 186 {
		goto c
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8892582
	i = 21
	Fn19918(m, i, 8599197, b+16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 190223
	*(*int32)(unsafe.Add(a, uint32(b))) = 8796958
	Fn19918(m, 21, 9006668, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = i
b:
	m.G0 = b + 32
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	return
c:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if r != 0 {
		d = g
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+64))
	d = s
	goto b
}
func Fn733(m *base.Module, l0 int32, l1 int32) {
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
	w = Fn9553(m, d, b+12, i)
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
	Fn9530(m, k, j, n, n, l)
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
	Fn11878(m, o, 8916504, o)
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
	Fn9529(m, g, g)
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
	Fn9538(m, 1, 8506467, 0)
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
	F = Fn20102(m, p, e)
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
	Fn11878(m, q, 8916344, q)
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
func Fn745(m *base.Module, l0 int32, l1 int32) {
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
	Fn11878(m, j, 8916423, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
c:
	Fn9528(m)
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
	H = Fn19974(m, G)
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
	Fn9443(m, r)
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
	Fn9443(m, d)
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
	j = Fn9565(m, i, 8702515, b)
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
	p = Fn777(m, n, o, b+24, b+16, 47, e)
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
	d = Fn9490(m, c&-8+24)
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
	Fn9443(m, f)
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
	Fn9538(m, 2, 9212670, 0)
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
func Fn781(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn9565(m, i, 8702515, b)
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
	p = Fn777(m, n, o, b+24, b+16, -15, e)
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
	d = Fn9490(m, c&-8+24)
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
	Fn9443(m, f)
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
	Fn9538(m, 2, 9212670, 0)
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
func Fn782(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn9565(m, i, 8702515, b)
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
	p = Fn777(m, n, o, b+24, b+16, 31, e)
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
	d = Fn9490(m, c&-8+24)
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
	Fn9443(m, f)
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
	Fn9538(m, 2, 9212670, 0)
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
func Fn783(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn9565(m, i, 8702515, b)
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
	p = Fn777(m, n, o, b+24, b+16, 15, e)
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
	d = Fn9490(m, c&-8+24)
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
	Fn9443(m, f)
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
	Fn9538(m, 2, 9212670, 0)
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
func Fn901(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn9490(m, X&-8+24)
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
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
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
func Fn1310(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, j, k, l, n, o, p, q, r, d, s, e, f, g, t int32
	var u, v, h, w, x, y, z, A, B, C, i int32
	_, _ = y, B
	c = m.G0
	b = c + -64
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	k = Fn9565(m, j, 8632053, c+-48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if n == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q = Fn375(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = Fn9269(m, p, 8990974, 8, 0, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = e - 16
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 717
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	w = Fn1312(m, c+-40, f, h, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+104))
	B = Fn9235(m, d, 3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	i = 4
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
b:
	m.G0 = b - -64
	return
a:
	return
c:
	Fn9543(m, 1)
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
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	Fn11878(m, 0, 9036108, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	y = Fn9235(m, d, 3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 2
	goto g
}
func Fn1340(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn1337(m, l0, d, F, 0)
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
	Fn1206(m, 11, 1)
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
	J = Fn1493(m, i, g, I, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto j
	}
	Fn12516(m, c)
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
	Fn12477(m, n)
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
	x = Fn1347(m, w+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+32))
	e = Fn12496(m, z, x, 8411944, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = Fn1337(m, l0, e, C, 0)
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
	Fn12477(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return -1
f:
	Fn1206(m, 13, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return -1
l:
	Fn1206(m, 11, 1)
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
	Fn12477(m, g)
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
func Fn1459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn11215(m, o)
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
	Fn11215(m, k)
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
	Fn11600(m, k)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto b
	}
d:
	return
g:
	Fn11600(m, o)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn1462(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, y, g, o, p, z, b, A, q, h, B, r, s, C, k, c int32
	var e, D, t, E, u, F, G, H, I, J, K, L, N, O, P, i int32
	var Q, v, f, l, w, n, x, R, j int32
	d = 0
	y = m.G0
	g = y - 16
	m.G0 = g
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == d {
		b = d
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		b = d
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	b = z
c:
	if b == 0 {
		j = d
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch A - 9 {
	case 0, 4:
		goto h
	default:
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = C
i:
	if k == 0 {
		j = d
		goto b
	}
	c = k
	e = d
d:
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if D != 1 {
		f = e
		goto e
	}
	t = Fn12550(m, c, 8514011, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if t != 0 {
		goto j
	}
	i = e
k:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Q != 1 {
		f = i
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v != 0 {
		c = v
		e = i
		goto d
	}
	f = i
e:
	l = c
l:
	w = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if w != 0 {
		c = w
		e = f
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if n == b {
		j = f
		goto b
	}
	if n != 0 {
		l = n
		goto l
	}
	x = 0
	Fn11878(m, x, 9225340, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	j = f
b:
	m.G0 = g + 16
	return j
h:
	if b == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q == 0 {
		goto f
	}
	h = q
m:
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if B == 1 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if r != 0 {
		h = r
		goto m
	}
f:
	s = 0
o:
	k = s
	goto i
n:
	s = h
	goto o
a:
	return 0
j:
	u = Fn403(m, t, g+15)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+25)))
	K = Fn1584(m, G, u, base.B2i32(J<<8 == 256))
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	if N == 1 {
		goto p
	}
g:
	i = e + K&1
	goto k
p:
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[O].(func(*base.Module, int32))(m, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn1968(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, l, z, c, A, d, b, B, C, e, D, n, E, h, i, o int32
	var p, q, f, r, g, s, F, j, G, t, u, v, H, w, I, J int32
	var K, k, L, x, N int32
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 2 {
		goto e
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[3]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 8 {
		goto f
	}
	j = b
g:
	if j != 0 {
		goto h
	}
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
e:
	l = 2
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
	if A == 0 {
		return
	}
a:
	return
b:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(L-8)))
	N = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	if N != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
k:
	k = 0
	goto b
h:
	J = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Fn9530(m, 3, 1, J+16, 0, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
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
		goto k
	}
	u = l0 - -64
	v = Fn9550(m, u, 2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if v == 2 {
		goto l
	}
	k = base.B2i32(v != 0)
	goto b
f:
	if b == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if e == b {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if D&1 != 0 {
		goto m
	}
	q = e
n:
	f = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = base.B2i32(f == b)
	if f == b {
		g = r
		goto d
	}
	if f != 0 {
		q = f
		goto n
	}
	g = r
d:
	s = g
o:
	if s != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	j = F
	goto g
m:
	n = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if n == 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+288))
	h = E
	i = n - 1
q:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	p = base.B2i32(o == b)
	if o == b {
		g = p
		goto d
	}
	if i != 0 {
		h = h + 4
		i = i - 1
		goto q
	}
	g = p
	goto d
p:
	s = 0
	goto o
l:
	w = 2
	Fn9530(m, 9, w, 0, w, u)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
i:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5]))) = k
	goto j
}
func Fn2397(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, j, b, k, l, n, o, g, p, q, r, c, d, s, h, t int32
	var u, i, v, w, e, x, y, z, A, B int32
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
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if n == 8 {
		goto c
	}
	g = 0
d:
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
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	d = c - 16
	Fn2376(m, d)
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
	x = Fn24995(m, h, w, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[7])) = z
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
	*(*int32)(unsafe.Add(a, _consts[7])) = t
	Fn2384(m, d, 8895340)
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
f:
	Fn2384(m, d, 8783710)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2477(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, d, p, q, r, g, e, s, t, h, u, i, v, w, b, x int32
	var c, j, k, y, z, A, B, C, f, D, l, E, n int32
	o = m.G0
	d = o - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	p = Fn26230(m, d+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, _consts[8])))
	if p != 0 {
		goto c
	}
	g = 0
d:
	e = g & 65535
	m.G0 = d + 16
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto e
	}
	h = 0
	Fn2376(m, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = Fn11264(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	Fn11270(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 < e {
		goto f
	}
g:
	return
a:
	return
c:
	g = r
	goto d
e:
	Fn9528(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
f:
	b = h
h:
	x = m.G0
	c = x - 16
	m.G0 = c
	if uint32(b) <= 65535 {
		goto i
	}
j:
	l = 0
k:
	m.G0 = c + 16
	Fn9597(m, l1, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = b + 1
	if e != n {
		b = n
		goto h
	}
	goto g
i:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	k = c + 12
	y = Fn26230(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		f = j
		goto b
	}
	A = int32(*(*uint16)(unsafe.Add(a, _consts[8])))
	if uint32(b) < uint32(A) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 8
	f = 0
b:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if D <= 0 {
		l = f
		goto k
	}
	goto j
l:
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	C = *(*int32)(unsafe.Add(a, uint32(B+b<<2)))
	f = C
	goto b
}
func Fn2633(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, l, b, n, o, p, q, g, r, s, t, h, u, e, i, v int32
	var w, x, j, y, c, d, z, k, A int32
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	Fn2376(m, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if p == 8 {
		goto c
	}
	g = 0
d:
	r = Fn9566(m, o, g, 9069318, b)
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
	Fn2376(m, h-16)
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
	c = Fn28022(m, j)
	a = m.M
	d = Fn9490(m, c&-8+24)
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
	Fn11878(m, i, 8622578, i)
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
func Fn2715(m *base.Module, l0 int32) {
	a := m.M
	var j, k, f, l, n, o, g, p, q, d, r, h, s, t, e, u int32
	var v, w, b, c, x, i, y, z int32
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	m.T0[n].(func(*base.Module, int32))(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+56))
	d = m.T0[q].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+52))
	e = m.T0[t].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if e == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	switch v - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b = e - d
	c = Fn9490(m, b&-8+24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	i = c + 16
	if b != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(b+i))) = uint8(y)
b:
	z = m.G0
	m.G0 = z + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = d
	goto c
g:
	base.MemoryCopy(m, i, d+w+16, b)
	goto h
}
func Fn2717(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, s, b, t, e, f, u, g, d, h, i, j, v, k, l, n int32
	var o, w, p, x, y, q, r, z, A, B, C, D, E, F, G, H int32
	_ = C
	c = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	Fn2376(m, c)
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
	j = Fn9547(m, d, 1)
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
	Fn9530(m, k, n, 0, o, l)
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
	Fn25605(m, b+8, r)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn25401(m, b+8, b+44)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn25590(m, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[7])) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 0 < F {
		goto i
	}
	Fn2702(m, l1, A, 1)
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
	x = Fn2387(m)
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
	Fn9529(m, 0, f)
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
	Fn2377(m, 0, 8586491)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto d
}
func Fn2718(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, s, b, t, e, f, u, g, d, h, i, j, v, k, l, n int32
	var o, w, p, x, y, q, r, z, A, B, C, D, E, F, G, H int32
	_ = C
	c = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	Fn2376(m, c)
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
	j = Fn9547(m, d, 1)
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
	l = i
	n = d
	o = 5
h:
	Fn9530(m, k, l, 0, o, n)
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
	Fn25605(m, b+8, r)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn25402(m, b+8, 2, b+44)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn25590(m, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[7])) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 0 < F {
		goto i
	}
	Fn2702(m, l1, A, 1)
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
	x = Fn2387(m)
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
	Fn9529(m, 0, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
	k = f
	l = g
	n = c
	o = g
	goto h
i:
	Fn2377(m, 0, 8586491)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto d
}
func Fn2719(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, s, b, t, e, f, u, g, d, h, i, j, v, k, l, n int32
	var o, w, p, x, y, q, r, z, A, B, C, D, E, F, G, H int32
	_ = C
	c = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	Fn2376(m, c)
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
	j = Fn9547(m, d, 1)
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
	Fn9530(m, k, n, 0, o, l)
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
	Fn25605(m, b+8, r)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn25405(m, b+8, b+44)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn25590(m, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[7])) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 0 < F {
		goto i
	}
	Fn2702(m, l1, A, 1)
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
	x = Fn2387(m)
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
	Fn9529(m, 0, f)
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
	Fn2377(m, 0, 8586491)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto d
}
func Fn2720(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, s, b, t, e, f, u, g, d, h, i, j, v, k, l, n int32
	var o, w, p, x, y, q, r, z, A, B, C, D, E, F, G, H int32
	_ = C
	c = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	Fn2376(m, c)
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
	j = Fn9547(m, d, 1)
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
	Fn9530(m, k, n, 0, o, l)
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
	Fn25605(m, b+8, r)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn25406(m, b+8, b+44)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn25590(m, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[7])) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 0 < F {
		goto i
	}
	Fn2702(m, l1, A, 1)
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
	x = Fn2387(m)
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
	Fn9529(m, 0, f)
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
	Fn2377(m, 0, 8586491)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto d
}
func Fn2721(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, s, b, t, e, f, u, g, d, h, i, j, v, k, l, n int32
	var o, w, p, x, y, q, r, z, A, B, C, D, E, F, G, H int32
	_ = C
	c = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	Fn2376(m, c)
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
	j = Fn9547(m, d, 1)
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
	l = i
	n = d
	o = 5
h:
	Fn9530(m, k, l, 0, o, n)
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
	Fn25605(m, b+8, r)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn25402(m, b+8, 4, b+44)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn25590(m, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[7])) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 0 < F {
		goto i
	}
	Fn2702(m, l1, A, 1)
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
	x = Fn2387(m)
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
	Fn9529(m, 0, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
	k = f
	l = g
	n = c
	o = g
	goto h
i:
	Fn2377(m, 0, 8586491)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto d
}
func Fn2834(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, e, o, p, q, f, r, s, t, u, g, v, w, x int32
	var y, h, c, d, z, i, A, B, j, k int32
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = Fn26846(m, o, p, q, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
b:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if y == 1 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	j = B
	k = 4
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	m.G0 = b + 16
	return
a:
	return
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if t == 1 {
		goto f
	}
g:
	Fn2838(m, l0+88, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	if f == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	g = u
i:
	v = Fn9499(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = v
	goto g
h:
	g = 0
	goto i
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = Fn28022(m, h)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto j
	}
k:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(A)
	j = d
	k = 262
	goto e
j:
	base.MemoryCopy(m, i, h, c)
	goto k
}
func Fn2973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, g, w, b, i, j, k, c, d, e, x, y, l, z, A, n int32
	var B, C, o, D, E, h, p, f, q, F, G, r, s, t, u int32
	if 17 <= uint32(l3) {
		goto a
	}
	if l3 == 0 {
		t = l1
		goto b
	}
	b = l1
c:
	i = 3
	j = l3 & i
	k = 0
	if uint32(i) <= uint32(l3-1) {
		goto d
	}
	p = k
e:
	f = p
	q = j
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f+l2))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(f+b))) = uint8(G)
	r = 1
	s = q - r
	if s != 0 {
		f = f + r
		q = s
		goto f
	}
g:
	t = b
b:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(t+l3))) = uint8(u)
	return u
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = Fn2986(m, v, l3+1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if g != 0 {
		b = g
		goto c
	}
	return 2
h:
	return 0
d:
	c = k
i:
	d = c + b
	e = c + l2
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(y)
	l = 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e+l))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(A)
	n = 2
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e+n))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(d+n))) = uint8(C)
	o = 3
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e+o))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(d+o))) = uint8(E)
	h = c + 4
	if l3&-4 != h {
		c = h
		goto i
	}
	if j == 0 {
		goto g
	}
	p = h
	goto e
}
func Fn3014(m *base.Module, l0 int32) {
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
	q = Fn2985(m, p, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = Fn2950(m, s, 1)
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
	x = Fn3537(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = x
	goto p
q:
	n = Fn2967(m, d)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		goto r
	}
a:
	return
s:
	v = Fn3537(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	goto t
e:
	z = Fn2950(m, c, 0)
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
	F = Fn3537(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = F
	goto f
u:
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = Fn2985(m, C, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto v
g:
	H = Fn3537(m, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H
	goto h
i:
	J = Fn3537(m, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = J
	goto j
k:
	L = Fn3537(m, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = L
	goto l
m:
	O = Fn3537(m, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = O
	goto n
}
func Fn3054(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, h, b, i, j, r, s, k, g, l, t, d, n, e, o int32
	var u, p, v, q int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
	} else {
		if l1 == f {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(f)+24))
			h = 511
			b = *(*int32)(unsafe.Add(a, uint32(l1)+24))
			i = 261632
			j = 133955584
			r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			if r == 0 {
				g = c&h + b&h | (c&i + b&i | (c&j + b&j | b&-134217728))
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				if s == 1 {
					g = b | c
				} else {
					if uint32(b) < uint32(c) {
						k = c
					} else {
						k = b
					}
					g = k
				}
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+24)) = g
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		*(*int32)(unsafe.Add(a, uint32(t)+28)) = l
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	d = l1
	for {
		n = *(*int32)(unsafe.Add(a, uint32(d)+16))
		if n != 0 {
			d = n
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	if e != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(e)+24))
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if u == 7 {
			p = o*36 + 20859488
		} else {
			p = o*36 + 20860192
		}
		v = *(*int32)(unsafe.Add(a, uint32(p)+16))
		q = v
	} else {
		q = 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	return
}
func Fn3061(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, C, b, D, E, g, e, h, F, l, n, G, o, H, I, p int32
	var J, K, i, d, L, N, O, q, P, Q, r, s, f, t, u, R int32
	var S, v, w, j, T, k, x, U, V, y, W, X, Y, Z, aa, ab int32
	var z, ac, ad, A, ae, B int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = Fn3033(m, C)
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
	p = Fn3116(m, l1, o, I)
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
	K = 20858496
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i+d-1))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[11]))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[11]))))
	P = *(*int32)(unsafe.Add(a, _consts[12]))
	Q = base.I32_rem_u_s(N*(q*q)+d, P)
	r = Q << 4
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[13])))
	if s == 0 {
		goto b
	}
	f = r + 20858512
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
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[14])))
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
	Fn3072(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	B = A
	goto g
k:
	R = Fn3006(m, t, i, d)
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
	Y = Fn3013(m, W, X)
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
func Fn3121(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = Fn3146(m, c, l1)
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
	H = Fn3136(m, c, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return H
k:
	F = Fn3139(m, c, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return F
j:
	D = Fn3133(m, c, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return D
i:
	B = Fn3152(m, c, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return B
h:
	z = Fn3154(m, c, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return z
g:
	o = *(*int32)(unsafe.Add(a, uint32(c)+84))
	b = Fn2987(m, o, 92)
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
	r = Fn3147(m, b, l1, 0)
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
	h = Fn3124(m, t, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	Fn3142(m, b, h)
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
	Fn3148(m, b)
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
	x = Fn3127(m, e)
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
func Fn3433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, f, l, n, o, b, c, g, h, d, p, i, e, q, j, r int32
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+116)) = uint8(k)
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	l = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[15])))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 21045246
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
	d = Fn3535(m, c, h)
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
func Fn3459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, f, l, n, o, b, c, g, h, d, p, i, e, q, j, r int32
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+116)) = uint8(k)
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	l = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[15])))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 21045246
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
	d = Fn3535(m, c, h)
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
func Fn3645(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn9547(m, d, j)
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
	Fn9530(m, s, v, 0, u, t)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
b:
	g = Fn3621(m, c, 2)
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
	Fn9529(m, i, 2)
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
	o = Fn9547(m, f, n)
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
	H = *(*int32)(unsafe.Add(a, _consts[16]))
	I = *(*int32)(unsafe.Add(a, _consts[17]))
	w = Fn3696(m, 0, e+16, G, g, g, H, I)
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
func Fn3646(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn9547(m, d, j)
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
	Fn9530(m, s, v, 0, u, t)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
b:
	g = Fn3621(m, c, 2)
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
	Fn9529(m, i, 2)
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
	o = Fn9547(m, f, n)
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
	H = *(*int32)(unsafe.Add(a, _consts[16]))
	I = *(*int32)(unsafe.Add(a, _consts[17]))
	w = Fn3696(m, 1, e+16, G, g, g, H, I)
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
func Fn3656(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[18]))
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
	Fn9528(m)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto e
	}
a:
	return
c:
	e = Fn9467(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn11260(m, e, 80, 2652, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[19]))
	if i != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, _consts[18])) = e
	f = e
	goto d
f:
	j = i
	g = 25488420
h:
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = Fn28022(m, k)
	a = m.M
	d = Fn9490(m, c&-8+24)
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
	v = Fn11308(m, e, b)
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
func Fn3687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var I, b, J, o, c, K, L, f, p, N, q, O, g, r, i, h int32
	var s, t, j, u, P, k, v, w, x, y, z, d, A, B, C, l int32
	var Q, R, S, T, U, D, E, F, V, n, W, X, G, H, Y, e int32
	I = m.G0
	b = I - 160
	m.G0 = b
	if l1 != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = J
i:
	c = Fn7835(m, o, 3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L == 0 {
		E = 0
		goto d
	}
	f = -1
	p = c + 16
	N = *(*int32)(unsafe.Add(a, _consts[20]))
	q = Fn599(m, p, f, 8, b+152, b+156, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if q != 0 {
		E = q
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+152))
	r = b + 16
	if 100 <= g {
		goto j
	}
	if 0 <= g {
		goto k
	}
	i = 0 - g
	h = 9766592
l:
	if i <= 0 {
		goto m
	}
	s = h
	t = i
n:
	j = s
	u = t + 1
o:
	P = Fn28022(m, j)
	a = m.M
	k = P + j + 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if v != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	R = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 16
	Fn8929(m, 0, 2, 8578111, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if T&64 != 0 {
		e = f
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	D = U - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D == 0 {
		H = f
		goto e
	}
	e = f
b:
	m.G0 = b + 160
	return e
e:
	Fn9443(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = H
	goto b
d:
	F = *(*int32)(unsafe.Add(a, _consts[21]))
	if F != 0 {
		goto r
	}
f:
	n = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = E
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if W&64 != 0 {
		e = n
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	G = X - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		e = n
		goto b
	}
	H = n
	goto e
h:
	o = l1
	goto i
a:
	return 0
c:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(r+l))) = uint8(Q)
	goto q
g:
	d = 1
	A = z
s:
	*(*uint8)(unsafe.Add(a, uint32(r+d-1))) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(y+d))))
	if B == 0 {
		goto t
	}
	C = d + 1
	if C != 128 {
		d = C
		A = B
		goto s
	}
	l = 127
	goto c
m:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if x != 0 {
		y = h
		z = x
		goto g
	}
	l = 0
	goto c
j:
	i = g - 100
	h = 9762048
	goto l
k:
	s = 9769109
	t = 1
	goto n
p:
	w = u - 1
	if 2 <= w {
		j = k
		u = w
		goto o
	}
	y = k
	z = v
	goto g
t:
	l = d
	goto c
r:
	Fn595(m, F)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn3958(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, j, k, l, f, n, o, p, d, e, q, r, s, t, u int32
	var v, w, x, g, y, z, A, h, B, C, D, E, i int32
	c = m.G0
	b = c + -64
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if k == 8 {
		goto c
	}
	f = 0
d:
	n = Fn9566(m, j, f, 9069318, c+-16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(t) <= 1 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	if g == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(h)+856))
	C = *(*int32)(unsafe.Add(a, uint32(B)+60))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto h
	}
	i = 3
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
b:
	m.G0 = b - -64
	return
c:
	f = l0 + 16
	goto d
a:
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	Fn11878(m, 0, 8916315, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
f:
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	Fn11878(m, 0, 8895217, c+-48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	Fn11878(m, 0, 8895217, c+-32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
h:
	i = 2
	goto i
}
func Fn3986(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, j, k, l, f, n, o, p, d, e, q, r, s, t, u int32
	var v, w, x, g, y, z, A, h, B, C, D, E, i int32
	c = m.G0
	b = c + -64
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if k == 8 {
		goto c
	}
	f = 0
d:
	n = Fn9566(m, j, f, 9069318, c+-16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(t) <= 1 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	if g == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(h)+856))
	C = *(*int32)(unsafe.Add(a, uint32(B)+36))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto h
	}
	i = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
b:
	m.G0 = b - -64
	return
c:
	f = l0 + 16
	goto d
a:
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	Fn11878(m, 0, 8916315, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
f:
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	Fn11878(m, 0, 8895217, c+-48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	Fn11878(m, 0, 8895217, c+-32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
h:
	i = 3
	goto i
}
func Fn4002(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, f, n, o, p, c, d, q, r, s, t, u int32
	var v, w, e, g, x, y, z, A, B, C, D, h, E, F int32
	_ = z
	i = m.G0
	b = i - 48
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if k == 8 {
		goto c
	}
	f = 0
d:
	n = Fn9566(m, j, f, 9069318, b+32)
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
	Fn4116(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	h = D - 8
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn9443(m, E)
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
	Fn11878(m, 0, 8916315, b)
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
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4329(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, c, o, p, q, r, s int32
	var t, u, v, w, x, y, z, d, A, B, C int32
	_ = g
	e = m.G0
	b = e - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[24]))
	g = Fn9574(m, b+16, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn11261(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	Fn9597(m, b+32, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn9591(m, b+32, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn9597(m, b+32, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	c = Fn11854(m, 0, 8569279, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[24]))
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9651(m, p, q, 8639572, 9, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[24]))
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9655(m, s, t, 8867211, 4, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[24]))
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9656(m, v, w, 8849590, 7, c)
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
	Fn10011(m, b+16)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn4407(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, t, b, k, u, v, w, l, x, y, e, f, z, n int32
	var o, d, g, p, A, h, B, C, D, E, F, G, H, i, q, j int32
	var I, J int64
	_ = F
	r = m.G0
	c = r - 16
	m.G0 = c
	if l1 != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	k = b + 88
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if 1073741824 <= uint32(u) {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if l != 0 {
		e = l
		goto b
	}
	x = Fn11542(m, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
b:
	f = Fn11286(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if n <= 0 {
		j = f
		goto c
	}
	o = 0
	d = o
	g = o
	p = n
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = *(*int32)(unsafe.Add(a, uint32(A+d)))
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if B == 11 {
		goto h
	}
d:
	Fn4373(m, b, c, g, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	E = *(*int32)(unsafe.Add(a, uint32(D+d)))
	F = Fn11293(m, f, E, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i = H
i:
	q = g + 1
	if q < i {
		d = d + 12
		g = q
		p = i
		goto g
	}
	j = f
c:
	m.G0 = c + 16
	return j
e:
	s = Fn11595(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		j = s
		goto c
	}
a:
	return 0
f:
	v = Fn11503(m, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = v
	goto b
h:
	I = *(*int64)(unsafe.Add(a, uint32(h)+16))
	J = *(*int64)(unsafe.Add(a, uint32(h+19)))
	if I^8247308598697620849|(J^7453010373643565426) == 0 {
		i = p
		goto i
	}
	goto d
	goto d
}
func Fn4446(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, n, e, o, p, q, r, s, t, d, f, u, v, w, x, g int32
	var y, h, z, A, c, B, C, D, E, F, i, G, H, I, J, j int32
	var K, L, N, O, P, Q, R, k, S, T, U, l int32
	var V int64
	_ = w
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+100))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn4363(m, l0, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if 0 < t {
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+80))
	c = m.T0[A].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if c == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+88))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if F&4 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	G = *(*int32)(unsafe.Add(a, uint32(i)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+100))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+16))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4428(m, P, l0, 8977052, 175)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		return 0
	}
a:
	return 0
c:
	d = 0
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+72))
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, f, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = d + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g < y {
		d = g
		goto e
	}
	goto d
b:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(R)+28))
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+88))
	V = m.T0[T].(func(*base.Module, int32) int64)(m, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = base.I32_wrap_i64(V)
	if l != -1 {
		goto f
	}
g:
	return 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l
	goto g
}
func Fn4566(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	_, _ = i, n
	c = m.G0
	a = c - 368
	m.G0 = a
	Fn7601(m)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+100)) = 8930257
	*(*int32)(unsafe.Add(b, uint32(a)+96)) = 8447701
	Fn7603(m, 2, a+96)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+84)) = 25547200
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = 8671838
	Fn7603(m, 2, a+80)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = 8930257
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = 8446804
	Fn7603(m, 2, a - -64)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[25]))
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = h
	i = Fn9116(m, a+112, 256, 8963206, a+48)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 8533882
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = a + 112
	Fn7603(m, 2, a+32)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, _consts[26]))
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l
	n = Fn9116(m, a+112, 256, 8963206, a+16)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = 8533906
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 112
	Fn7603(m, 2, a)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn7604(m)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn9033(m, l0)
	b = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = a + 368
		return
	}
a:
	return
}
func Fn4611(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	r = Fn11261(m)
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
	F = Fn11310(m, E, c, b)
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
	e = Fn27181(m, l0, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn27190(m, l0, c, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto n
	}
	f = Fn27188(m, l0, c, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	l = Fn28022(m, f)
	a = m.M
	if k != 0 {
		goto o
	}
c:
	if j == 0 {
		goto b
	}
	Fn9598(m, b, f, l)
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
	Fn9592(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
p:
	x = Fn28022(m, e)
	a = m.M
	Fn9578(m, b, e, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto q
o:
	B = Fn28022(m, e)
	a = m.M
	Fn9583(m, b, e, B, f, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4647(m *base.Module, l0 int32, l1 int32) {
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
	P = Fn9547(m, A, O)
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
	Fn9530(m, R, S, 0, T, Q)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
m:
	m.G0 = p + 16
	return
n:
	Fn11874(m, 1, 8397365, 0)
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
	q = Fn28022(m, c)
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
	f = Fn28044(m, V)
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
	af = Fn28047(m, x, w+1)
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
	o = Fn9490(m, n&-8+24)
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
	Fn28045(m, z)
	a = m.M
	goto m
j:
	N = 1
	Fn9529(m, N, N)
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
	v = Fn28044(m, q+1)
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
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[27]))))
	if Z == 255 {
		goto E
	}
	E = D + 2
	if 126 < uint32(g) {
		h = E
		s = b
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[27]))))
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
	Fn28045(m, x)
	a = m.M
	z = 0
	goto t
u:
	base.MemoryCopy(m, ag, z, n)
	goto v
}
func Fn4667(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, o, y, c, z, d, b, A, i, e, B, p, C, j, k, q int32
	var r, s, f, t, g, u, D, l, v, w, E, F, n, G, H, I int32
	var h, J, K, L, N int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[28]))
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
	Fn9530(m, 3, 1, H+16, 0, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
d:
	o = 1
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
h:
	h = Fn9233(m, 22768416, v, 0, 8623239)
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
	Fn11878(m, w, 8916859, w)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
m:
	F = *(*int32)(unsafe.Add(a, _consts[28]))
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
	Fn9530(m, 9, 1, 0, 18, d)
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
func Fn4827(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, c, b, f, j, g, k, l, n, o, p, e, q, h, r, d int32
	var s, t int32
	var u int64
	i = m.G0
	c = i - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b != 0 {
		goto d
	}
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l != 0 {
		goto f
	}
g:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	if h&65280 == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if d != 0 {
		goto h
	}
i:
	m.G0 = c + 16
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f&64 != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	g = j - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto a
	}
	if f&128 != 0 {
		goto j
	}
	Fn9443(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto e
j:
	Fn28045(m, b)
	a = m.M
	goto a
c:
	return
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	u = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c))) = u
	Fn11805(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	goto g
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if s&64 == 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	goto i
k:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	goto l
}
func Fn4829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn9443(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	goto d
i:
	Fn28045(m, c)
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
	Fn11805(m, d)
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
	s = Fn9490(m, g)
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
	q = Fn9441(m, g)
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
func Fn4942(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = Fn27788(m, b+12, 4)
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
	t = Fn27788(m, b+12, 4)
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
	l = Fn9116(m, b+16, 128, 9231431, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[29]))
	p = Fn9987(m, o, b+16, 0)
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
	u = Fn9116(m, b+16, 128, 9231431, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[29]))
	x = Fn9987(m, w, b+16, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = -1
	goto d
}
func Fn5320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	i = Fn9547(m, d, h)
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
	Fn9530(m, s, r, 0, q, p)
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
	H = Fn5476(m, l1, l5, l3, l2, 8713334, b)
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
	Fn9529(m, g, g)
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
	C = Fn9553(m, f, b+12, k)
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
func Fn5533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	l = Fn11264(m, int32(uint32(d)>>1))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	o = Fn5532(m, l2, b+16, base.I64_extend_i32_u(d))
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
	if d&-2147483647 == 0 {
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
func Fn5661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a2 = *(*int32)(unsafe.Add(a, _consts[30]))
	a3 = Fn9987(m, a2, 8592083, 0)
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
	a7 = Fn5478(m, a6, l3+24, l3+28)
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
	bf = int32(*(*uint16)(unsafe.Add(a, uint32((be^int32(uint32(H&65280)>>(uint(au)%32)))<<1)+uint32(_consts[31]))))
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
	bA = Fn5477(m, bz, X, l3+40, l3+44)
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
	a0 = Fn9116(m, l3, 22, 8890537, e)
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
	bp = int32(*(*uint16)(unsafe.Add(a, uint32((bo^int32(uint32(S&65280)>>(uint(aM)%32)))<<1)+uint32(_consts[31]))))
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
	bk = int32(*(*uint16)(unsafe.Add(a, uint32((bj^int32(uint32(L&65280)>>(uint(aD)%32)))<<1)+uint32(_consts[31]))))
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
	ap = int32(*(*uint16)(unsafe.Add(a, uint32((bc^int32(uint32(E&ao)>>(uint(s)%32)))<<(uint(F)%32))+uint32(_consts[31]))))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32((bb^int32(uint32((ap^E<<(uint(s)%32))&ao)>>(uint(s)%32)))<<(uint(F)%32))+uint32(_consts[31]))))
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
	ay = int32(*(*uint16)(unsafe.Add(a, uint32((bh^int32(uint32(I&ax)>>(uint(u)%32)))<<(uint(J)%32))+uint32(_consts[31]))))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32((bg^int32(uint32((ay^I<<(uint(u)%32))&ax)>>(uint(u)%32)))<<(uint(J)%32))+uint32(_consts[31]))))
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
	aI = int32(*(*uint16)(unsafe.Add(a, uint32((bl^int32(uint32(O&aH)>>(uint(v)%32)))<<(uint(P)%32))+uint32(_consts[31]))))
	aJ = 2
	Q = N + aJ
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bn = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((aI^O<<(uint(v)%32))&aH)>>(uint(v)%32))^bm)<<(uint(P)%32))+uint32(_consts[31]))))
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
	bw = *(*int32)(unsafe.Add(a, _consts[30]))
	bx = Fn9987(m, bw, 8592083, 0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	Y = -1
	goto g
}
func Fn5934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l, n, o, p, q, r, s, c, t int32
	var e, u, f, v, w, x, y, z int32
	var A int64
	_ = y
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[32])))
	if h == 36 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[34]))) = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
f:
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r)+120)))
	if s != 1 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[35])))
	y = Fn11308(m, x, b)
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
	o = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[34])))
	Fn5464(m, n, d, o, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto f
c:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[33])))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[34])))
	d = Fn5457(m, i, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[32])))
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
	Fn11805(m, b)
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
func Fn6039(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, o, d, f, p, q, g, r, s, e, t, u, v, h, i int32
	var j, b, c, w, k, x int32
	_ = u
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(o-16)))
	if d == 0 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if s != 1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if e != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
f:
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
c:
	f = *(*int32)(unsafe.Add(a, _consts[36]))
	if f != 0 {
		goto g
	}
h:
	g = 0
	Fn11878(m, g, 8491231, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
g:
	p = *(*int32)(unsafe.Add(a, uint32(f)+16))
	q = *(*int32)(unsafe.Add(a, _consts[37]))
	if p == q {
		goto f
	}
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
e:
	t = *(*int32)(unsafe.Add(a, _consts[38]))
	u = Fn9574(m, l1, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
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
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	k = c + 16
	if b != 0 {
		goto i
	}
j:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(b+k))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = c
	return
i:
	base.MemoryCopy(m, k, j, b)
	goto j
}
func Fn6075(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, e, f, p, q, g, r, h, c, s, t, u int32
	var v, w, x, y, d, z, i int32
	var j, A, B int64
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(o-16)))
	if e == 0 {
		goto e
	}
	j = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	h = base.I32_wrap_i64(int64(uint64(j) >> 32))
	if h&2097152 != 0 {
		goto f
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	x = Fn9856(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z&64 != 0 {
		goto g
	}
	i = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
b:
	m.G0 = b + 16
	return
d:
	Fn9528(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	return
e:
	f = *(*int32)(unsafe.Add(a, _consts[36]))
	if f != 0 {
		goto i
	}
j:
	g = 0
	Fn11878(m, g, 8491231, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(f)+16))
	q = *(*int32)(unsafe.Add(a, _consts[37]))
	if p == q {
		goto b
	}
	goto j
f:
	if h&2 == 0 {
		v = *(*int32)(unsafe.Add(a, _consts[39]))
		w = *(*int32)(unsafe.Add(a, uint32(v)+228))
		d = w
		goto c
	}
	c = Fn9465(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(t)
	A = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = A
	u = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(u)
	d = c
	goto c
g:
	i = 6
	goto h
}
func Fn6192(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, r, j, k, s, t, l, u, b, g, h, i, f, v, n int32
	var c, d, e, w, o, x, y, z int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if j == 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = 0
	if h == i {
		c = i
		goto a
	}
	f = h
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f+(g-1)))))
	if 92 != v {
		goto f
	}
	c = g + f - 1
a:
	if c != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if y&64 != 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
i:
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
	k = *(*int32)(unsafe.Add(a, _consts[36]))
	if k != 0 {
		goto j
	}
k:
	l = 0
	Fn11878(m, l, 8491231, l)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	return
j:
	s = *(*int32)(unsafe.Add(a, uint32(k)+16))
	t = *(*int32)(unsafe.Add(a, _consts[37]))
	if s == t {
		goto i
	}
	goto k
f:
	n = f - 1
	if n != 0 {
		f = n
		goto e
	}
	c = i
	goto a
g:
	d = g + h + (c ^ -1)
	e = Fn9490(m, d&-8+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	o = e + 16
	if d != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(d+o))) = uint8(x)
	return
l:
	base.MemoryCopy(m, o, c+1, d)
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn6234(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, g, o, e, p, q, r, s, t, f, u, h int32
	var c, d, v, i, w int32
	_ = s
	j = m.G0
	b = j - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	l = Fn9565(m, k, 9053415, b+16)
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
	e = Fn11259(m, 25637252, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn11805(m, f+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = Fn28022(m, h)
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
	r = *(*int32)(unsafe.Add(a, _consts[37]))
	s = Fn10008(m, r, 0, 8440727, b)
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
func Fn6287(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, r, j, k, s, t, l, u, b, g, h, i, f, v, n int32
	var c, d, e, w, o, x, y, z int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if j == 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(j)+16))
	g = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = 0
	if h == i {
		c = i
		goto a
	}
	f = h
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f+(g-1)))))
	if 92 != v {
		goto f
	}
	c = g + f - 1
a:
	if c != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if y&64 != 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
i:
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
	k = *(*int32)(unsafe.Add(a, _consts[36]))
	if k != 0 {
		goto j
	}
k:
	l = 0
	Fn11878(m, l, 8491231, l)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	return
j:
	s = *(*int32)(unsafe.Add(a, uint32(k)+16))
	t = *(*int32)(unsafe.Add(a, _consts[37]))
	if s == t {
		goto i
	}
	goto k
f:
	n = f - 1
	if n != 0 {
		f = n
		goto e
	}
	c = i
	goto a
g:
	d = c - g ^ -1 + h
	e = Fn9490(m, d&-8+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	o = e + 16
	if d != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(d+o))) = uint8(x)
	return
l:
	base.MemoryCopy(m, o, c+1, d)
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn6456(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, i, v, w, c, x, y, z, A, B, C, j, D, d, k int32
	var e, f, E, l, F, G, n, g, o, H, p, q, r, I, s, J int32
	var h, t int32
	_ = x
	u = m.G0
	b = u - 16
	m.G0 = b
	i = l0 - 8
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if v != 0 {
		goto c
	}
	d = l0 - 72
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		goto d
	}
e:
	f = 0
	Fn11878(m, f, 8895068, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = f
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
f:
	t = 0
g:
	m.G0 = b + 16
	return t
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = 0
	x = Fn11440(m, l0, w, i, 8456596, 5, b, c, c, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch z {
	case 0:
		t = -1
		goto g
	default:
	case 4:
		goto h
	}
	B = Fn11642(m, b, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = B
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	Fn11805(m, b)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto f
	}
a:
	return 0
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	j = A
	goto i
j:
	l = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	if uint32(l) <= 3 {
		goto k
	}
	n = e
l:
	g = 0
	o = Fn6406(m, d, n, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if o == 0 {
		h = g
		goto b
	}
	p = g
	q = o
m:
	r = p + 1
	I = *(*int32)(unsafe.Add(a, uint32(q)+24))
	s = Fn6406(m, d, I, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if s != 0 {
		p = r
		q = s
		goto m
	}
	h = r
	goto b
d:
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	if e != 0 {
		goto j
	}
	goto e
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[42]))))
	G = *(*int32)(unsafe.Add(a, uint32(e+F)))
	n = G
	goto l
}
func Fn6470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, D, c, b, E, h, F, n, G, v, o, i, p, q, w, H int32
	var x, e, I, r, J, s, t, u, y, K, z, f, d, A, j, g int32
	var B, C, k int32
	l = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 0 {
		goto j
	}
	if l1 != 0 {
		k = 0
		goto e
	}
	if l3 != 0 {
		B = l2
		C = l
		goto f
	}
	k = l2
e:
	return k
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = C
	k = B
	goto e
b:
	if l3 == 0 {
		k = g
		goto e
	}
	B = g
	C = j
	goto f
k:
	c = l2
	b = l
l:
	if l1 < 0 {
		goto g
	}
	if b <= l1 {
		goto g
	}
	j = b
	g = c
	goto b
j:
	if l2 != 0 {
		goto k
	}
	j = l
	g = 0
	goto b
m:
	j = d
	g = 0
	goto b
g:
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if E != 1 {
		d = b
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+36))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n == 0 {
		goto n
	}
	if h == 0 {
		d = b
		goto a
	}
o:
	if F != 0 {
		goto p
	}
	v = 8
q:
	o = *(*int32)(unsafe.Add(a, uint32(h+v)))
	if n != 0 {
		goto r
	}
	i = 0
s:
	if o == i {
		goto t
	}
	if o == 0 {
		goto u
	}
	if i == 0 {
		goto v
	}
	p = o
	q = i
w:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if w != H {
		goto x
	}
	x = 1
	if w != 0 {
		p = p + x
		q = q + x
		goto w
	}
	e = 1
c:
	if e == 0 {
		d = b
		goto a
	}
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	switch I - 1 {
	case 0:
		goto y
	case 1:
		goto i
	default:
		d = b
	}
a:
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if A != 0 {
		c = A
		b = d
		goto l
	}
	goto m
n:
	if h == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if G != 0 {
		goto o
	}
	goto h
p:
	v = 12
	goto q
r:
	i = n + 16
	goto s
t:
	e = 1
	goto c
u:
	e = 0
	goto c
v:
	e = 0
	goto c
x:
	e = 0
	goto c
i:
	if l1 == b {
		goto z
	}
	d = b + 1
	goto a
y:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = J + 16
	if r == s {
		goto A
	}
	if r == 0 {
		goto B
	}
	if s == 0 {
		goto C
	}
	t = r
	u = s
D:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if y != K {
		goto E
	}
	z = 1
	if y != 0 {
		t = t + z
		u = u + z
		goto D
	}
	f = 1
d:
	if f == 0 {
		d = b
		goto a
	}
	goto i
A:
	f = 1
	goto d
B:
	f = 0
	goto d
C:
	f = 0
	goto d
E:
	f = 0
	goto d
z:
	j = l1
	g = c
	goto b
}
func Fn6506(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o, p, c, q, d, e, r, s int32
	var f int32
	var t, u, v, w int64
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
	if n != 64 {
		goto d
	}
	c = Fn9468(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = *(*int64)(unsafe.Add(a, uint32(d+32)))
	u = *(*int64)(unsafe.Add(a, uint32(d+40)))
	v = *(*int64)(unsafe.Add(a, uint32(d+48)))
	e = c + 16
	w = *(*int64)(unsafe.Add(a, uint32(d+56)))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(e))) = t
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s&64 != 0 {
		goto e
	}
	f = 262
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
b:
	m.G0 = b + 16
	return
a:
	return
c:
	k = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn6481(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	o = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn9541(m, o, 1, 8748365, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	f = 6
	goto f
}
func Fn6903(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, j, k, l, e, n, o, f, p, g, q, r, b, s, h, t int32
	var c, u, i, v int32
	d = 3
	if l2&d == d {
		goto c
	}
	if l2&1 != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if i&65280 == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
a:
	return
c:
	j = Fn11261(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if l != 0 {
		goto e
	}
f:
	Fn9584(m, l0, 8999763, 4, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	f = l1 + 16
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if p != 0 {
		goto g
	}
h:
	Fn9584(m, l0, 8393060, 8, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return
	}
b:
	return
e:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n + 1
	goto f
g:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	goto h
d:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if h&65280 == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 1
	return
}
func Fn7019(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, h, D, r, E, F, G, H, I, J, K, L, N, O, P int32
	var s, e, i, f, Q, j, k, d, t, l, u, n, v, o, w, x int32
	var y, p, R, z, q, A, B, g, S, c, T, U, V, W, X int32
	_, _, _ = O, U, W
	C = m.G0
	b = C - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(h-48)))
	if D == -1 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 24
	G = Fn9565(m, F, 9053415, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G == -1 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h-39))))
	if I&1 == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(h-16)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	i = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < i {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i <= 47 {
		goto g
	}
h:
	j = e + 16
	k = b + 28
	d = 0
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	l = base.B2i32(t == 45)
	u = j + l
	n = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if base.B2i32(n == 48)&base.B2i32(2 <= uint32(f)) != 0 {
		c = d
		goto a
	}
	v = f - l
	if 10 < v {
		c = d
		goto a
	}
	if base.B2i32(v == 10)&base.B2i32(51 <= n) != 0 {
		c = d
		goto a
	}
	o = n - 48
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	if t == 45 {
		goto i
	}
	w = 1
j:
	if f != w {
		goto k
	}
	g = o
l:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if S == 45 {
		goto m
	}
	if g < 0 {
		c = d
		goto a
	}
n:
	c = 1
a:
	if c == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	U = Fn11319(m, s, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
c:
	m.G0 = b + 32
	return
e:
	r = 0
	Fn11878(m, r, 8923822, r)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto c
	}
b:
	return
f:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(J)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	N = *(*int32)(unsafe.Add(a, _consts[44]))
	O = Fn10008(m, N, 0, 9231555, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto c
d:
	W = Fn11316(m, s, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto c
g:
	if i != 45 {
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((Q-58)&255) < 246 {
		goto d
	}
	goto h
i:
	w = 2
	goto j
k:
	x = l ^ -1 + f
	y = o
	p = u + 1
o:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	z = (R - 48) & 255
	if 9 < uint32(z) {
		c = d
		goto a
	}
	q = y*10 + z
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	A = 1
	B = x - A
	if B != 0 {
		x = B
		y = q
		p = p + A
		goto o
	}
	g = q
	goto l
m:
	if g-1 < 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0 - g
	goto n
}
func Fn7039(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, r, e, i, s, j, t, u, v, w, k, x, y, b, z int32
	var f, A, l, B, C, g, c, D, E, F, G, n, h, H, o, I int32
	var d int32
	Fn6976(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if q == 0 {
		goto c
	}
	Fn11805(m, l0)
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
	Fn11467(m, i)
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
	Fn6976(m, l0)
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
func Fn7081(m *base.Module, l0 int32, l1 int32) {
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
	Fn9530(m, z, x, 0, A, y)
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
	af = Fn7071(m, e+8, c, C)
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
	am = Fn28009(m, i+16, b+16, N)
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
	Fn9443(m, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	d = s
a:
	aq = *(*int32)(unsafe.Add(a, _consts[36]))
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
	Fn9529(m, u, u)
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
	ah = Fn11774(m, b)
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
func Fn7267(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn9633(m, f, b+80, b+60, b+56)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto e
	}
	Fn9628(m, b+60)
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
	v = Fn7268(m, q, b+8, b+60, i, l1, i)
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
	Fn9529(m, e, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	return
d:
	Fn9530(m, 9, 1, 0, 6, l0+48)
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
	Fn9530(m, g, 2, d, h, f)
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
func Fn7269(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn9633(m, f, b+80, b+60, b+56)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto e
	}
	Fn9628(m, b+60)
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
	v = Fn7268(m, q, b+8, b+60, l1, i, i)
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
	Fn9529(m, e, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	return
d:
	Fn9530(m, 9, 1, 0, 6, l0+48)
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
	Fn9530(m, g, 2, d, h, f)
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
func Fn7288(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn9547(m, c, n)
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
	Fn9530(m, e, g, 0, h, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return
b:
	j = Fn7286(m, d+16, z, i)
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
	Fn9529(m, l, 2)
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
	t = Fn9550(m, s, 2)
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
func Fn7299(m *base.Module, l0 int32, l1 int32) {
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
	w = Fn9553(m, f, b+44, j)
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
	Fn9530(m, n, k, o, o, l)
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
	A = Fn27833(m, 1, b+q, b, q)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = Fn28022(m, b)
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
	Fn9529(m, h, h)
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
func Fn7364(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, b, f, j, k, l, c, z, g, A, B, h, n, o, i, d int32
	var p, C, q, e, D, r, s, E, F, t, u, v, w, x int32
	y = m.G0
	b = y - 1024
	m.G0 = b
	if l2 != 0 {
		goto a
	}
b:
	x = 0
c:
	m.G0 = b + 1024
	return x
a:
	f = 0
d:
	j = 1024
	k = l2 - f
	if uint32(j) <= uint32(k) {
		goto e
	}
	l = k
f:
	c = Fn9240(m, l1, b, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto g
	}
	if c == 0 {
		x = -1
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c&1 != 0 {
		goto h
	}
	h = g
	n = b
	o = c
i:
	if c != 1 {
		goto j
	}
	v = h
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	w = c + f
	if uint32(w) < uint32(l2) {
		f = w
		goto d
	}
	goto b
e:
	l = j
	goto f
g:
	return 0
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	B = *(*int32)(unsafe.Add(a, uint32((A^g)&255<<2)+uint32(_consts[45])))
	h = B ^ int32(uint32(g)>>8)
	n = b | 1
	o = c - 1
	goto i
j:
	i = h
	d = n
	p = o
l:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	q = 255
	e = 2
	D = *(*int32)(unsafe.Add(a, uint32((C^i)&q<<(uint(e)%32))+uint32(_consts[45])))
	r = 8
	s = D ^ int32(uint32(i)>>(uint(r)%32))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	F = *(*int32)(unsafe.Add(a, uint32((s^E)&q<<(uint(e)%32))+uint32(_consts[45])))
	t = F ^ int32(uint32(s)>>(uint(r)%32))
	u = p - e
	if u != 0 {
		i = t
		d = d + e
		p = u
		goto l
	}
	v = t
	goto k
}
func Fn7379(m *base.Module, l0 int32, l1 int32) {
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
	E = *(*int32)(unsafe.Add(a, _consts[46]))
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
	P = Fn9268(m, v, b+15)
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
	Fn9528(m)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto b
	}
a:
	return
f:
	k = 0
	Fn11878(m, k, 8919494, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
g:
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[47]))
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
	Fn11880(m, 8916905, b)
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
	s = 8676233
p:
	u = s
	goto n
k:
	H = *(*int32)(unsafe.Add(a, _consts[48]))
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
	Fn11878(m, w, 8919494, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
i:
	c = Fn28022(m, b+15)
	a = m.M
	d = Fn9490(m, c&-8+24)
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
func Fn7484(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn11261(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	d = 25644524
d:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto e
	}
f:
	h = d + 4
	if uint32(h) < 25648620 {
		d = h
		goto d
	}
g:
	m.G0 = b + 16
	return
c:
	Fn9528(m)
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
	o = Fn11261(m)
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
	Fn9580(m, b, 8410798, 3, base.F64_convert_i32_u(e))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	Fn9579(m, b, 8594678, 6, s&1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	Fn9583(m, b, 8738596, 8, u, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn9577(m, b, 8544712, 7, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	C = Fn11300(m, z, A, B, b)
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
	Fn9577(m, b, 8410798, 3, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7717(m *base.Module, l0 int32, l1 int32) {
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
	y = Fn9553(m, f, c+12, n)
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
	Fn9530(m, q, o, r, r, p)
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
	b = Fn9490(m, d&56+24)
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
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g&i)+uint32(_consts[49]))))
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
	Fn9529(m, k, k)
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
func Fn7801(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, s, i, j, b, t, u, d, k, v, w, e, x, f, y int32
	var l, z, c, n, A, o, B, p, q, r, C int32
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if h == g {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = g
	j = h
	b = s
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if t&4 != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = u
	k = b + 24
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch v {
	case 0:
		goto a
	default:
		e = b
	case 10:
		goto i
	}
j:
	if d == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if x != 7 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if y&4 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if l == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = z
	n = l * 24
k:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if A == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if o == 0 {
		goto c
	}
	Fn9273(m, l0, d+16, o+16, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
c:
	p = 24
	q = n - p
	if q != 0 {
		c = c + p
		n = q
		goto k
	}
a:
	r = j - 1
	if r != 0 {
		i = d
		j = r
		b = k
		goto f
	}
	return 0
e:
	return 0
b:
	Fn11882(m, 8781393, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	return -1
g:
	d = i
	k = b + 16
	goto h
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	e = w + 8
	goto j
d:
	return 0
}
func Fn7851(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, c, A, e, B, C, D, l, E, n, o, F, G, d, f int32
	var p, H, g, h, i, q, r, I, J, K, s, L, j, t, u, v int32
	var w, N, k, x, O, P, Q, y, R int32
	z = m.G0
	b = z - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if A == 6 {
		d = l1
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	if e&65280 != 0 {
		goto f
	}
	l = e
g:
	if l&255 == 6 {
		goto h
	}
	n = b + 16
	o = Fn9559(m, n, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if o != 0 {
		d = n
		f = o
		goto b
	}
	Fn9535(m, 1, 4, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	y = b + 16
i:
	Fn11805(m, y)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
j:
	m.G0 = b + 32
	return
b:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if p != 7 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn7848(m, f, P, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	if d != b+16 {
		goto j
	}
	y = d
	goto i
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	l = D
	goto g
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = b + 16
	f = E
	goto b
a:
	return
k:
	if p != 1 {
		goto l
	}
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[47]))
	if h == g {
		k = g
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if q == 1 {
		w = i
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	if I&252 == 204 {
		goto m
	}
	j = i
	t = q
n:
	switch t - 1 {
	case 0:
		w = j
		goto e
	case 1:
		goto o
	default:
		k = g
	}
d:
	x = k
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	Fn11880(m, 8682150, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
l:
	Fn9535(m, 2, 7, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
e:
	N = *(*int32)(unsafe.Add(a, uint32(w)+8))
	k = N + 16
	goto d
o:
	u = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if u != 0 {
		goto q
	}
	v = 8676233
r:
	x = v
	goto p
m:
	J = *(*int32)(unsafe.Add(a, _consts[48]))
	K = *(*int32)(unsafe.Add(a, uint32(r)+16))
	s = *(*int32)(unsafe.Add(a, uint32(J+K<<2)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	j = s
	t = L
	goto n
q:
	v = u + 16
	goto r
}
func Fn8021(m *base.Module, l0 int32, l1 int32) {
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
	b = Fn9482(m, 4088)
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
func Fn8123(m *base.Module, l0 int32, l1 int32) {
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
	x = Fn11261(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	g = Fn11261(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	Fn11299(m, g, 8727582, 3, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = Fn11308(m, B, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23161624
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = Fn11308(m, E, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
c:
	Fn9528(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	return
d:
	p = *(*int32)(unsafe.Add(a, _consts[50]))
	if p != 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[51]))
	u = Fn10008(m, t, 0, 8757965, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	Fn9518(m)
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
func Fn8169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn9490(m, b&-8+24)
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
	Fn8258(m, l0, g)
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
	q = Fn8244(m, d, l0)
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
	t = Fn8262(m, d, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	Fn8272(m, d, 23096680)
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
func Fn8181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn9490(m, b&-8+24)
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
	Fn8258(m, l0, g)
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
	q = Fn8244(m, d, l0)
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
	t = Fn8262(m, d, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	Fn8272(m, d, 23096680)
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
func Fn8187(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn9490(m, b&-8+24)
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
	Fn8258(m, l0, g)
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
	q = Fn8244(m, d, l0)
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
	t = Fn8262(m, d, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	Fn8272(m, d, 23096680)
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
func Fn8188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn9490(m, b&-8+24)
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
	Fn8258(m, l0, g)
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
	q = Fn8244(m, d, l0)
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
	t = Fn8262(m, d, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	Fn8272(m, d, 23096680)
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
func Fn8198(m *base.Module, l0 int32) {
	a := m.M
	var z, h, A, i, d, b, B, n, C, j, k, o, p, q, e, r int32
	var f, s, D, E, t, u, g, F, l, v, G, H, c, w, I, J int32
	var x, K, L, N, y, O, P int32
	_ = L
	z = m.G0
	h = z - 16
	m.G0 = h
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[36]))
	if i == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b = *(*int32)(unsafe.Add(a, _consts[52]))
	if d != b {
		goto d
	}
	t = i
	u = b
e:
	g = Fn9660(m, u, t, 8515749, 6, 1, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if v != 0 {
		goto f
	}
g:
	Fn11805(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = P + 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
a:
	m.G0 = h + 16
	return
d:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if B&1 != 0 {
		goto h
	}
	q = d
i:
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = base.B2i32(e == b)
	if e == b {
		f = r
		goto c
	}
	if e != 0 {
		q = e
		goto i
	}
	f = r
c:
	s = f
j:
	if s == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[52]))
	E = *(*int32)(unsafe.Add(a, _consts[36]))
	t = E
	u = D
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if n == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+288))
	j = C
	k = n - 1
l:
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	p = base.B2i32(o == b)
	if o == b {
		f = p
		goto c
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto l
	}
	f = p
	goto c
k:
	s = 0
	goto j
b:
	return
f:
	G = *(*int32)(unsafe.Add(a, uint32(l)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l)+16))
	c = H
	w = v
m:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if I != 0 {
		goto n
	}
o:
	y = w - 1
	if y != 0 {
		c = c + (G<<1&8 ^ 24)
		w = y
		goto m
	}
	goto g
n:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	if J != 0 {
		goto p
	}
q:
	L = Fn11308(m, l0, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto o
p:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
	goto q
}
func Fn8279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, g, d, h, c, i, j, e, f, k, l, n, o int32
	if uint32(l1) < uint32(l2) {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8272(m, i, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	return 0
b:
	return 0
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8272(m, n, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	goto b
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = b + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	k = Fn8276(m, l0, f, l2, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return k
d:
	b = l1
h:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch g - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto i
	default:
		goto f
	case 25:
		goto j
	case 31:
		goto g
	}
k:
	goto e
c:
	if uint32(c) < uint32(l2) {
		b = c
		goto h
	}
	goto k
j:
	c = b + 1
	goto c
i:
	d = Fn8275(m, l0, b, l2, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d != 0 {
		c = d
		goto c
	}
	goto b
a:
	return 0
}
func Fn8317(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	c = Fn9474(m)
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
	Fn10039(m, f, A, B, g, 2, b, g, g)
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
	Fn9443(m, F)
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
	r = Fn28022(m, l1)
	a = m.M
	i = r
g:
	j = Fn8311(m, l1, i, q)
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
func Fn8457(m *base.Module, l0 int32, l1 int32) {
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
	Fn9530(m, l, n, 0, j, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, _consts[46]))
	z = *(*int32)(unsafe.Add(a, _consts[53]))
	o = Fn11509(m, x, 8702188, y, z)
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
	Fn9529(m, g, g)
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
	c = Fn12673(m, 6625, 6626, B, 0)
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
	d = Fn13184(m, c)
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
	K = Fn9575(m, l1, J, e, e, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto i
	}
	Fn13191(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto f
g:
	p = 0
	Fn11878(m, p, 8609693, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
h:
	G = Fn12663(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = 0
	Fn11878(m, r, 8600228, r)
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
func Fn8483(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn9565(m, j, 9067644, b)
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
	p = Fn8912(m, e+16)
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
	s = Fn8910(m, r+f, b+f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto e
	}
	c = Fn9464(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = Fn27663(m, b+16, 0, b+12)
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
	z = *(*int32)(unsafe.Add(a, _consts[54]))
	A = Fn11508(m, c, z)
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
	Fn9543(m, 1)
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
	Fn8929(m, g, 2, 8395835, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	Fn9443(m, c)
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
func Fn8499(m *base.Module, l0 int32, l1 int32) {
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
	Fn11882(m, 8491047, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
d:
	Fn9528(m)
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
	x = Fn8495(m, g, c+12)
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
	Fn9443(m, b)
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
	Fn11878(m, h, 8758793, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
i:
	i = 0
	Fn11878(m, i, 8917025, i)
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
	Fn28045(m, b)
	a = m.M
	d = f
	goto c
}
func Fn8511(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, j, b, k, l, n, d, o, p, e, q, r, f, g, s, h int32
	var t, u, v, w, i int32
	var x, y int64
	c = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	l = Fn9565(m, k, 8711414, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if o == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if e < 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = r - 32
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	if s != 1 {
		goto c
	}
	h = 0
	Fn11878(m, h, 8917025, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
d:
	Fn9543(m, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	Fn9538(m, 2, 9212670, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
c:
	x = int64(*(*int32)(unsafe.Add(a, uint32(b)+40)))
	y = int64(*(*int32)(unsafe.Add(a, uint32(b)+36)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	v = Fn8508(m, f, d+16, 0, x, y, e, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto f
	}
	i = 3
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	goto b
f:
	i = 2
	goto g
}
func Fn8512(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, f, d, c, o, p, g, q, r, h, e, s int32
	var t, u, v, w int32
	var i int64
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8192
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	l = Fn9565(m, k, 8702582, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(f-32)))
	if d != 0 {
		goto c
	}
d:
	Fn11882(m, 8491047, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	if p == 1 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = 0
	e = Fn8551(m, r, h, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = Fn27634(m, c, t, e, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f-16))) = i
	if i == -1 {
		goto h
	}
	if c != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
c:
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if c != 0 {
		goto e
	}
	goto d
f:
	g = 0
	Fn11878(m, g, 8917025, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	Fn27700(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	Fn27617(m, c+8)
	a = m.M
	goto j
}
func Fn8524(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn9565(m, z, 8702545, b)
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
	Fn11882(m, 8491047, 0)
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
	G = Fn27731(m, c, P, 0, b+16)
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
	I = Fn27608(m, c, x, k, k)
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
	Fn11878(m, q, 8917025, q)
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
	Fn27619(m, c+8, 25, 0)
	a = m.M
	e = -1
	goto a
l:
	Fn27619(m, c+8, 34, 0)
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
	n = Fn27602(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	if n != 0 {
		f = n
		goto e
	}
	Fn27619(m, c+8, 14, 0)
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
	Fn27604(m, d)
	a = m.M
	v = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	e = v
	goto a
q:
	w = 2
	goto r
}
func Fn8728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, d, e, f, o, g, p, q, r, s, t, h, u, b, i int32
	var j, v, w, x, y, z, A, c, k, B int32
	var C int64
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto d
	}
	d = 1
	if l1 != 202 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(b) < 4096 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, _consts[57]))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, j, b, i&1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
c:
	c = 0
b:
	k = c
g:
	B = m.G0
	m.G0 = B + 32
	return k
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if l1 != 35 {
		goto h
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if g != 0 {
		goto i
	}
j:
	if l2 != 0 {
		goto k
	}
	h = 0
l:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = h
	k = 0
	goto g
h:
	if l1 != 1 {
		c = d
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = C | 1
	goto c
i:
	p = *(*int32)(unsafe.Add(a, _consts[55]))
	m.T0[p].(func(*base.Module, int32, int32))(m, g, f&1)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto j
	}
a:
	return 0
k:
	r = *(*int32)(unsafe.Add(a, _consts[56]))
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l2, f&1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = s
	goto l
f:
	v = *(*int32)(unsafe.Add(a, _consts[58]))
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, b, i&1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	goto c
}
func Fn8844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.T0[v].(func(*base.Module, int32, int32, int32, int32))(m, l2, 2002, 9210829, 8822645)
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
func Fn8909(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, l, b, g, n, o, p, h, q, c, r, i, j, s, d, t int32
	var k, u, v, w, x, y, z, e int32
	f = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[59]))
	if g == f {
		e = f
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if n == 0 {
		e = f
		goto b
	}
	o = Fn28022(m, l0)
	a = m.M
	if 4096 <= uint32(o) {
		goto f
	}
	h = Fn9499(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = h
g:
	if c == 0 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if r == 0 {
		goto c
	}
	i = 58
	j = Fn28014(m, c, i)
	a = m.M
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if s == i {
		goto h
	}
	d = 0
i:
	if d != 0 {
		goto j
	}
	k = 0
k:
	u = Fn8911(m, c, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		c = k
		goto g
	}
	Fn9443(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 0
b:
	m.G0 = b + 32
	return e
d:
	e = -1
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 4096
	Fn8929(m, 0, 2, 8578143, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, _consts[60])) = 28
		goto d
	}
a:
	return 0
c:
	if l1 != 0 {
		goto l
	}
e:
	Fn9443(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = 63
	goto d
h:
	d = j
	goto i
j:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(t)
	k = d + 1
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	x = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	Fn8929(m, 0, 2, 9234750, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn9015(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, c, j, k, l, n, o, e, p, q, f, r, s int32
	var t, u int32
	var d int64
	_ = l
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, _consts[61]))
	if c == 0 {
		goto f
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if k&16 != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 16
	Fn8929(m, 8704738, 8, 9242723, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 48
	return
e:
	Fn9528(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto b
	}
a:
	return
f:
	Fn8929(m, 8704738, 8, 8788447, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	l = Fn8993(m, c, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if o&1 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e == 0 {
		goto c
	}
	Fn9443(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
c:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if q&1 == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if f == 0 {
		goto d
	}
	Fn9443(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
}
func Fn9250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, ag, I, J, l, ah, K, f, ai, aj, L, q, r, s, N, ak int32
	var O, al, t, n, am, u, v, w, P, Q, R, x, S, y, T, z int32
	var an, b, U, c, A, d, V, W, X, g, B, p, ao, h, Y, ap int32
	var aq, Z, ar, aa, C, D, E, F, ab, as, G, ac, H, e, o, at int32
	var au, ad, ae, av, aw, af, i, j int32
	k = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	J = ag - I
	if uint32(J) < uint32(l1) {
		goto e
	}
	l = l1
f:
	if uint32(l) <= uint32(l2) {
		j = k
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	K = ah + I
	f = K + l2
	if l4 == 1 {
		goto g
	}
	L = l - l2
	if uint32(L) < uint32(l4) {
		j = k
		goto a
	}
	q = l + K
	if base.B2i32(1023 < uint32(L))&base.B2i32(9 <= uint32(l4)) == 0 {
		goto h
	}
	z = 0
	an = m.G0
	b = an - 1024
	m.G0 = b
	U = l4 - 1
	if uint32(q-f) <= uint32(U) {
		goto i
	}
	c = l4 + 1
	A = -1024
j:
	d = b + A
	*(*int32)(unsafe.Add(a, uint32(d+1052))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1048))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1044))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1040))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1036))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1032))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1028))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1024))) = c
	V = A + 32
	if V != 0 {
		A = V
		goto j
	}
	W = 3
	X = l4 & W
	if uint32(W) <= uint32(U) {
		goto k
	}
	D = z
l:
	E = l4 - D
	F = l3 + D
	ab = X
m:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*int32)(unsafe.Add(a, uint32(b+as<<2))) = E
	G = 1
	ac = ab - G
	if ac != 0 {
		E = E - G
		F = F + G
		ab = ac
		goto m
	}
n:
	H = q - l4
	if uint32(H) < uint32(f) {
		goto o
	}
	e = f
p:
	o = 0
q:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l3+o))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e+o))))
	if at != au {
		goto r
	}
	ad = o + 1
	if l4 != ad {
		o = ad
		goto q
	}
	i = e
b:
	m.G0 = b + 1024
	j = i
a:
	return j
e:
	l = J
	goto f
g:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(l3))))
	aj = Fn28008(m, f, ai, l-l2)
	a = m.M
	return aj
h:
	r = q - l4
	if uint32(r) < uint32(f) {
		j = k
		goto a
	}
	s = 1
	N = l4 - 2
	ak = int32(*(*int8)(unsafe.Add(a, uint32(l3))))
	O = l4 - s
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l3+O))))
	t = f
s:
	n = Fn28008(m, t, ak, r+s-t)
	a = m.M
	if n == 0 {
		j = k
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n+O))))
	if al != am {
		goto c
	}
	u = 0
	if N == u {
		y = u
		goto d
	}
	v = l3 + s
	w = n + 1
	P = N
t:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if Q == R {
		goto u
	}
	y = Q - R
d:
	if y != 0 {
		goto c
	}
	return n
v:
	j = k
	goto a
c:
	T = n + 1
	if uint32(T) <= uint32(r) {
		t = T
		goto s
	}
	goto v
u:
	x = 1
	S = P - x
	if S != 0 {
		v = v + x
		w = w + x
		P = S
		goto t
	}
	y = u
	goto d
i:
	i = z
	goto b
k:
	g = l4
	B = z
w:
	p = l3 + B
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	h = 2
	*(*int32)(unsafe.Add(a, uint32(b+ao<<(uint(h)%32)))) = g
	Y = 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(p+Y))))
	*(*int32)(unsafe.Add(a, uint32(b+ap<<(uint(h)%32)))) = g - Y
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(p+h))))
	*(*int32)(unsafe.Add(a, uint32(b+aq<<(uint(h)%32)))) = g - h
	Z = 3
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(p+Z))))
	*(*int32)(unsafe.Add(a, uint32(b+ar<<(uint(h)%32)))) = g - Z
	aa = 4
	C = B + aa
	if l4&-4 != C {
		g = g - aa
		B = C
		goto w
	}
	if X == 0 {
		goto n
	}
	D = C
	goto l
o:
	i = 0
	goto b
x:
	i = ae
	goto b
r:
	if l4 == o {
		goto y
	}
	ae = 0
	if e == H {
		i = ae
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e+l4))))
	aw = *(*int32)(unsafe.Add(a, uint32(b+av<<2)))
	af = e + aw
	if uint32(af) <= uint32(H) {
		e = af
		goto p
	}
	goto x
y:
	i = e
	goto b
}
func Fn9295(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, g, b, l, e, n, o, p, q, r, s, h, t, d, u int32
	var v, w, x, i, y, z, j, A, f int32
	var B int64
	k = m.G0
	c = k - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = Fn9465(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(e)
	B = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	n = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(b)+23)) = n
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	p = Fn10041(m, o, b, c+16, e, e)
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
	Fn9443(m, b)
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
	Fn9296(m, y, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
f:
	Fn11805(m, c+16)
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
	Fn9221(m, l0, 0, 2, 1, 39, 9290450, c)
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
func Fn9367(m *base.Module, l0 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[64]))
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
	C = Fn27967(m, d, 8963206, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	E = Fn27978(m, 9156060, 3, 1, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn9368(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = 0
	goto i
j:
	y = Fn27978(m, 9299655, 2, 1, d)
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
	A = Fn27967(m, d, 9283532, c+p)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9451(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, d, j, e, k, l, s, f, n, o, p, c, g, t, q int32
	var u, h, r, v, w, x, y, z, A, B int32
	i = 8
	if uint32(l1) <= uint32(i) {
		goto b
	}
	b = l1
c:
	if uint32(l1) <= 3072 {
		goto d
	}
	if uint32(l1) <= 2093056 {
		goto e
	}
	z = Fn9454(m, l0, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return z
b:
	b = i
	goto c
f:
	Fn9440(m, 8904480)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = b - 1
	if uint32(l1) <= 64 {
		goto g
	}
	j = base.I32_clz(d)
	e = int32(uint32(d)>>(uint(29-j)%32)) - j<<2 + 104
h:
	k = e << 2
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[65])))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = l + s
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(f) < uint32(n) {
		goto i
	}
	o = f
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	p = l0 + k + 20
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	if c != 0 {
		goto k
	}
	v = Fn9452(m, l0, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return v
g:
	e = int32(uint32(d) >> 3)
	goto h
i:
	o = n
	goto j
k:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	return c
l:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = c + l - 4
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	h = t ^ (u ^ q)
	r = 8
	if g != int32(uint32((h^base.I32_rotr(h, int32(16)))&-16711936)>>(uint(r)%32))^base.I32_rotr(h, r) {
		goto f
	}
	goto m
a:
	return 0
e:
	x = Fn9453(m, l0, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return x
}
func Fn9603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, c, d, e, l, f, n, b, o, g, h, i, p, q, r, s int32
	var t, u, j, v, w int32
	_ = r
	k = m.G0
	c = k - 16
	m.G0 = c
	d = Fn28022(m, l3)
	a = m.M
	e = Fn9490(m, d&-8+24)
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
	b = Fn9490(m, l2&-8+24)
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
	Fn9443(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	Fn11805(m, c)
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
func Fn9615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn11874(m, l2, 9007282, b+32)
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
	n = Fn9856(m, b+24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	Fn11872(m, l2, 8919969, b)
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
func Fn9658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, c, d, k, e, f, l, n, b, o, g, h, p, q, r, s int32
	var t, u, i, v int32
	_, _ = l, r
	j = m.G0
	c = j - 16
	m.G0 = c
	d = Fn9490(m, l5&-8+24)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 22
	e = d + 16
	if l5 != 0 {
		goto c
	}
d:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l5+e))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	l = 25638380
	n = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	b = Fn9490(m, l3&-8+24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	g = b + 16
	if l3 != 0 {
		goto e
	}
f:
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+g))) = uint8(h)
	p = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	r = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, b, c, h)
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
	i = u - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[66])) = n
	m.G0 = c + 16
	return
a:
	return
c:
	base.MemoryCopy(m, e, l4, l5)
	goto d
e:
	base.MemoryCopy(m, g, l2, l3)
	goto f
}
func Fn9673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, e, h, f, i, j, g, b, l, c, n, o, p, d, q int32
	k = l0
	e = *(*int32)(unsafe.Add(a, _consts[67]))
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 16 <= uint32(h-f) {
		goto b
	}
	i = 32
	j = h - e
	if uint32(j) <= uint32(i) {
		goto c
	}
	g = j
d:
	b = Fn9490(m, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[67])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + g
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	c = b + 16
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	if l1 != 0 {
		goto g
	}
	if l2 == 0 {
		d = 25637640
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	switch p + -64 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	d = l2 + 4
a:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 16
	c = f
	goto f
c:
	g = i
	goto d
e:
	return 0
g:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch o + -64 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	d = l1 + 4
	goto a
k:
	d = l1 + 20
	goto a
j:
	d = l1 + 20
	goto a
i:
	d = l2 + 20
	goto a
h:
	d = l2 + 20
	goto a
}
func Fn9688(m *base.Module, l0 int32) int32 {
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
	aA = Fn9688(m, U)
	a = m.M
	u = aA + t
	goto G
C:
	aB = Fn9688(m, Z)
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
	aG = Fn9688(m, ak)
	a = m.M
	G = aG + F
	goto U
Q:
	aH = Fn9688(m, ap)
	a = m.M
	K = aH + J
	goto R
}
func Fn9869(m *base.Module, l0 int32) int32 {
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
	u = Fn11703(m, t, 0, d+8)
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
func Fn9913(m *base.Module, l0 int32) {
	a := m.M
	var b, i, j, e, f, g, h, k, l, c, n, o, d, p, q, r int32
	var s int32
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if 3 <= uint32(b-768) {
		goto e
	}
	Fn11874(m, 64, 8434914, 0)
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
	Fn11874(m, 64, 8421013, 0)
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
	Fn11874(m, 64, 8434865, 0)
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
	Fn11874(m, 64, 8434715, 0)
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
func Fn9968(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn11261(m)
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
	u = *(*int32)(unsafe.Add(a, _consts[68]))
	g = *(*int32)(unsafe.Add(a, uint32(u+f)))
	if g != 0 {
		goto h
	}
i:
	v = Fn9568(m, c)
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
	G = Fn11309(m, F, b)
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
	Fn9528(m)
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
	C = Fn10035(m, b, B)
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
func Fn10060(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, e, c, f, k, l, n, d, o, p, q, r, s, t, b int32
	var i, g int32
	_, _ = l, q
	h = *(*int32)(unsafe.Add(a, _consts[69]))
	j = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	e = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(e-16) <= uint32(l0) {
		goto c
	}
	c = e
d:
	if c == 16384 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, _consts[75]))
	if d == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o-d != c {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, _consts[75])) = p
	q = 25639496
	r = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = r - 1
	b = d
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, _consts[69])) = b
	i = b + c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	g = b + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, _consts[73])) = i
	*(*int32)(unsafe.Add(a, _consts[70])) = l0 + g
	return g
c:
	c = (l0 + e + 15) & (0 - e)
	goto d
a:
	s = Fn9490(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	b = s
	goto b
e:
	f = *(*int32)(unsafe.Add(a, _consts[72]))
	if f == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, _consts[72])) = k
	l = 25639504
	n = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = n - 1
	b = f
	goto b
f:
	return 0
}
func Fn10062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, k, e, l, f, n, o, p, q, g, r, s, h, t, u int32
	var d, i, v, j, w int32
	c = m.G0
	b = c + -64
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[47]))
	e = *(*int32)(unsafe.Add(a, uint32(k)+32))
	Fn10063(m, l0, l1, l3, c+-4, c+-8, c+-12, c+-16, c+-20)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if n == 1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+20))
	q = *(*int32)(unsafe.Add(a, uint32(f)+104))
	g = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	Fn9537(m, l2, 8958718, c+-48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = g
d:
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&64 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	j = v - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto c
	}
	if i&128 != 0 {
		goto e
	}
	Fn9443(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	m.G0 = b - -64
	return
a:
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	Fn9537(m, l2, 8682086, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = h
	goto d
e:
	Fn28045(m, d)
	a = m.M
	goto c
}
func Fn10126(m *base.Module, l0 int32) {
	a := m.M
	var n, o, g, p, q, h, i, r, s, t, j, u, v, w, k, c int32
	var b, x, d, y, e, z, A, l, f, B, C, D, E int32
	_, _ = p, z
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto c
	}
	g = m.G0
	p = 25493620
	q = *(*int32)(unsafe.Add(a, _consts[77]))
	h = q - 1
	*(*int32)(unsafe.Add(a, _consts[77])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		goto d
	}
e:
	r = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if r == 1 {
		goto f
	}
	j = i
g:
	u = *(*int32)(unsafe.Add(a, _consts[79]))
	if uint32(g) <= uint32(u) {
		goto h
	}
	k = j
i:
	c = l0
	b = k
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	d = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if d&1 == 0 {
		b = d
		goto a
	}
	e = d & -2
	if e != 0 {
		goto j
	}
	m.G0 = g
	E = m.G0
	m.G0 = E + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[77])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto e
f:
	s = Fn10127(m, l0, i)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		j = s & -2
		goto g
	}
b:
	return
h:
	Fn10096(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = w
	goto i
j:
	z = 25493620
	A = *(*int32)(unsafe.Add(a, _consts[77]))
	l = A - 1
	*(*int32)(unsafe.Add(a, _consts[77])) = l
	f = *(*int32)(unsafe.Add(a, _consts[47]))
	if l == 0 {
		goto k
	}
l:
	B = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if B != 1 {
		c = f
		b = e
		goto a
	}
	C = Fn10127(m, f, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	c = f
	b = C & -2
	goto a
k:
	*(*int32)(unsafe.Add(a, _consts[77])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
}
func Fn10132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, c, i, j, q, r, d, e, f, k, l, n, s, t, o int32
	var u, v int32
	var w, x, y, z, g, h float64
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + p
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 4 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j != 4 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + r
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	k = f + e
	if base.B2i32(e < 0) != base.B2i32(k < f) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	l = 4
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	return l1 + 28
a:
	u = Fn10131(m, l0, l1, c, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto g
	}
	return u
b:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + t
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_add(g, h)
	return l1 + 28
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 5 {
		goto i
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(b)))
	g = y
	h = z
	goto b
c:
	if i == 5 {
		goto h
	}
	goto a
d:
	if j != 5 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*float64)(unsafe.Add(a, uint32(b)))
	g = base.F64_convert_i32_s(q)
	h = w
	goto b
e:
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_add(base.F64_convert_i32_s(f), base.F64_convert_i32_s(e))
	l = 5
	goto f
i:
	if n != 4 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	g = x
	h = base.F64_convert_i32_s(s)
	goto b
g:
	return 0
}
func Fn10134(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, p, c, i, j, q, r, d, e, f, k, l, n, s, t, o int32
	var u, v int32
	var w, x, y, z, g, h float64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + p
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 4 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j != 4 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + r
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	k = f + e
	if base.B2i32(e < 0) != base.B2i32(k < f) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	l = 4
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	return l1 + 28
a:
	u = Fn10131(m, l0, l1, c, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto g
	}
	return u
b:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + t
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_add(g, h)
	return l1 + 28
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 5 {
		goto i
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(b)))
	g = y
	h = z
	goto b
c:
	if i == 5 {
		goto h
	}
	goto a
d:
	if j != 5 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*float64)(unsafe.Add(a, uint32(b)))
	g = base.F64_convert_i32_s(q)
	h = w
	goto b
e:
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_add(base.F64_convert_i32_s(f), base.F64_convert_i32_s(e))
	l = 5
	goto f
i:
	if n != 4 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	g = x
	h = base.F64_convert_i32_s(s)
	goto b
g:
	return 0
}
func Fn10138(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, c, i, j, q, r, d, e, f, k, l, n, s, t, o int32
	var u, v int32
	var w, x, y, z, g, h float64
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + p
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 4 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j != 4 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + r
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	k = e - f
	if base.B2i32(e < f) != base.B2i32(k < 0) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	l = 4
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	return l1 + 28
a:
	u = Fn10137(m, l0, l1, c, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto g
	}
	return u
b:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + t
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_sub(g, h)
	return l1 + 28
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 5 {
		goto i
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(b)))
	g = y
	h = z
	goto b
c:
	if i == 5 {
		goto h
	}
	goto a
d:
	if j != 5 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*float64)(unsafe.Add(a, uint32(b)))
	g = base.F64_convert_i32_s(q)
	h = w
	goto b
e:
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_sub(base.F64_convert_i32_s(e), base.F64_convert_i32_s(f))
	l = 5
	goto f
i:
	if n != 4 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	g = x
	h = base.F64_convert_i32_s(s)
	goto b
g:
	return 0
}
func Fn10139(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, p, c, i, j, q, r, d, e, f, k, l, n, s, t, o int32
	var u, v int32
	var w, x, y, z, g, h float64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + p
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 4 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j != 4 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + r
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	k = e - f
	if base.B2i32(e < f) != base.B2i32(k < 0) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	l = 4
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	return l1 + 28
a:
	u = Fn10137(m, l0, l1, c, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto g
	}
	return u
b:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + t
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_sub(g, h)
	return l1 + 28
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 5 {
		goto i
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(b)))
	g = y
	h = z
	goto b
c:
	if i == 5 {
		goto h
	}
	goto a
d:
	if j != 5 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*float64)(unsafe.Add(a, uint32(b)))
	g = base.F64_convert_i32_s(q)
	h = w
	goto b
e:
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_sub(base.F64_convert_i32_s(e), base.F64_convert_i32_s(f))
	l = 5
	goto f
i:
	if n != 4 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	g = x
	h = base.F64_convert_i32_s(s)
	goto b
g:
	return 0
}
func Fn10260(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = Fn10258(m, l0, l1, c, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	return w
c:
	r = 25493620
	s = *(*int32)(unsafe.Add(a, _consts[77]))
	i = s - 1
	*(*int32)(unsafe.Add(a, _consts[77])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto h
	}
i:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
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
	*(*int32)(unsafe.Add(a, _consts[77])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto i
j:
	u = Fn10127(m, l0, j)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		k = u
		goto k
	}
g:
	return 0
}
func Fn10261(m *base.Module, l0 int32, l1 int32) int32 {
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
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 4 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p <= o {
		goto c
	}
h:
	r = 25493620
	s = *(*int32)(unsafe.Add(a, _consts[77]))
	i = s - 1
	*(*int32)(unsafe.Add(a, _consts[77])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto i
	}
j:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if t != 1 {
		k = j
		goto d
	}
	u = Fn10127(m, l0, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	return u
a:
	w = Fn10258(m, l0, l1, c, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	return w
d:
	return k
c:
	k = l1 + 56
	goto d
b:
	if base.F64_gt(e, d) != 0 {
		goto h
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
f:
	if f == 5 {
		goto k
	}
	goto a
g:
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
	*(*int32)(unsafe.Add(a, _consts[77])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto j
e:
	return 0
}
func Fn10263(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = Fn10258(m, l0, l1, c, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	return w
c:
	r = 25493620
	s = *(*int32)(unsafe.Add(a, _consts[77]))
	i = s - 1
	*(*int32)(unsafe.Add(a, _consts[77])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto h
	}
i:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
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
	*(*int32)(unsafe.Add(a, _consts[77])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto i
j:
	u = Fn10127(m, l0, j)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		k = u
		goto k
	}
g:
	return 0
}
func Fn10264(m *base.Module, l0 int32, l1 int32) int32 {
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
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 4 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p <= o {
		goto c
	}
h:
	r = 25493620
	s = *(*int32)(unsafe.Add(a, _consts[77]))
	i = s - 1
	*(*int32)(unsafe.Add(a, _consts[77])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto i
	}
j:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if t != 1 {
		k = j
		goto d
	}
	u = Fn10127(m, l0, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	return u
a:
	w = Fn10258(m, l0, l1, c, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	return w
d:
	return k
c:
	k = l1 + 56
	goto d
b:
	if base.F64_gt(e, d) != 0 {
		goto h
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
f:
	if f == 5 {
		goto k
	}
	goto a
g:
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
	*(*int32)(unsafe.Add(a, _consts[77])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto j
e:
	return 0
}
func Fn10266(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = Fn10258(m, l0, l1, c, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto g
	}
	return x
c:
	s = 25493620
	t = *(*int32)(unsafe.Add(a, _consts[77]))
	i = t - 1
	*(*int32)(unsafe.Add(a, _consts[77])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto h
	}
i:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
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
	*(*int32)(unsafe.Add(a, _consts[77])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto i
j:
	v = Fn10127(m, l0, j)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		k = v
		goto k
	}
g:
	return 0
}
func Fn10271(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = Fn10269(m, l0, l1, c, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	return w
c:
	r = 25493620
	s = *(*int32)(unsafe.Add(a, _consts[77]))
	i = s - 1
	*(*int32)(unsafe.Add(a, _consts[77])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto i
	}
j:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if t != 1 {
		k = j
		goto h
	}
	u = Fn10127(m, l0, j)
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
	*(*int32)(unsafe.Add(a, _consts[77])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto j
d:
	return 0
}
func Fn10272(m *base.Module, l0 int32, l1 int32) int32 {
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
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 4 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p < o {
		goto c
	}
h:
	r = 25493620
	s = *(*int32)(unsafe.Add(a, _consts[77]))
	i = s - 1
	*(*int32)(unsafe.Add(a, _consts[77])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto i
	}
j:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if t != 1 {
		k = j
		goto d
	}
	u = Fn10127(m, l0, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	return u
a:
	w = Fn10269(m, l0, l1, c, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	return w
d:
	return k
c:
	k = l1 + 56
	goto d
b:
	if base.F64_ge(e, d) != 0 {
		goto h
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
f:
	if f == 5 {
		goto k
	}
	goto a
g:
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
	*(*int32)(unsafe.Add(a, _consts[77])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto j
e:
	return 0
}
func Fn10274(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = Fn10269(m, l0, l1, c, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	return w
c:
	r = 25493620
	s = *(*int32)(unsafe.Add(a, _consts[77]))
	i = s - 1
	*(*int32)(unsafe.Add(a, _consts[77])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto i
	}
j:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if t != 1 {
		k = j
		goto h
	}
	u = Fn10127(m, l0, j)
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
	*(*int32)(unsafe.Add(a, _consts[77])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto j
d:
	return 0
}
func Fn10275(m *base.Module, l0 int32, l1 int32) int32 {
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
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 4 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p < o {
		goto c
	}
h:
	r = 25493620
	s = *(*int32)(unsafe.Add(a, _consts[77]))
	i = s - 1
	*(*int32)(unsafe.Add(a, _consts[77])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto i
	}
j:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if t != 1 {
		k = j
		goto d
	}
	u = Fn10127(m, l0, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	return u
a:
	w = Fn10269(m, l0, l1, c, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	return w
d:
	return k
c:
	k = l1 + 56
	goto d
b:
	if base.F64_ge(e, d) != 0 {
		goto h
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
f:
	if f == 5 {
		goto k
	}
	goto a
g:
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
	*(*int32)(unsafe.Add(a, _consts[77])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto j
e:
	return 0
}
func Fn10277(m *base.Module, l0 int32, l1 int32) int32 {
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
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 4 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q < p {
		goto c
	}
g:
	k = l1 + 56
h:
	return k
a:
	x = Fn10269(m, l0, l1, c, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	return x
c:
	s = 25493620
	t = *(*int32)(unsafe.Add(a, _consts[77]))
	i = t - 1
	*(*int32)(unsafe.Add(a, _consts[77])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto i
	}
j:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if u != 1 {
		k = j
		goto h
	}
	v = Fn10127(m, l0, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	return v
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
	B = *(*float64)(unsafe.Add(a, uint32(c)))
	C = *(*float64)(unsafe.Add(a, uint32(b)))
	d = B
	e = C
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
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(b)))
	d = base.F64_convert_i32_s(o)
	e = z
	goto b
l:
	if h != 4 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	d = A
	e = base.F64_convert_i32_s(r)
	goto b
i:
	*(*int32)(unsafe.Add(a, _consts[77])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto j
d:
	return 0
}
func Fn10574(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10105(m, f, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = 25638056
		goto f
	}
b:
	return 0
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v == 6 {
		goto h
	}
	e = Fn11650(m, c)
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
	Fn9443(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
g:
	Fn10099(m, l0)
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
func Fn10614(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10613(m, h, l0+r, 2, l1, l0)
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
	Fn11804(m, w)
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
	Fn11804(m, e)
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
func Fn10635(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10634(m, h, l0+r, 2, l1, l0)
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
	Fn11804(m, w)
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
	Fn11804(m, e)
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
func Fn10716(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10715(m, h, l0+r, 2, l1, l0)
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
	Fn11804(m, w)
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
	Fn11804(m, e)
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
func Fn10893(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn10035(m, b, p)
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
	Fn11804(m, u)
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
	z = Fn9952(m, b)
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
func Fn11002(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = 25493620
	P = *(*int32)(unsafe.Add(a, _consts[77]))
	w = P - 1
	*(*int32)(unsafe.Add(a, _consts[77])) = w
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if w == 0 {
		goto k
	}
l:
	x = l1 + Q
	R = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if R != 1 {
		h = x
		goto e
	}
	y = x
m:
	S = Fn10127(m, l0, y)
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
	K = 25493620
	L = *(*int32)(unsafe.Add(a, _consts[77]))
	u = L - 1
	*(*int32)(unsafe.Add(a, _consts[77])) = u
	if u == 0 {
		goto r
	}
s:
	v = l1 + J
	N = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if N == 1 {
		y = v
		goto m
	}
	h = v
	goto e
r:
	*(*int32)(unsafe.Add(a, _consts[77])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto s
k:
	*(*int32)(unsafe.Add(a, _consts[77])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
n:
	return 0
}
func Fn11030(m *base.Module, l0 int32, l1 int32) int32 {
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
	ah = Fn10127(m, l0, J)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto m
	}
	r = ah
	goto a
e:
	ad = 25493620
	ae = *(*int32)(unsafe.Add(a, _consts[77]))
	H = ae - 1
	*(*int32)(unsafe.Add(a, _consts[77])) = H
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if H == 0 {
		goto n
	}
o:
	I = l1 + af
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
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
	aa = 25493620
	ab = *(*int32)(unsafe.Add(a, _consts[77]))
	F = ab - 1
	*(*int32)(unsafe.Add(a, _consts[77])) = F
	if F == 0 {
		goto p
	}
q:
	G = l1 + Z
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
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
	Q = Fn28009(m, f+16, d+16, w)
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
	*(*int32)(unsafe.Add(a, _consts[77])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto q
n:
	*(*int32)(unsafe.Add(a, _consts[77])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
m:
	return 0
}
func Fn11273(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, l, g, n, o, p, q, r, b, s, h, t, u, v, w, e int32
	var i, j, f, k int32
	var c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if l&128 != 0 {
		goto c
	}
	if d == 8 {
		goto d
	}
	h = d << 5
	if l1 != 0 {
		goto e
	}
	v = Fn9490(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = v
f:
	if e != 0 {
		i = e
		goto b
	}
	return -1
b:
	j = 0 - d<<1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16
	f = d << 3
	k = i + f
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	if f != 0 {
		goto g
	}
h:
	return 0
c:
	g = Fn9441(m, d<<5)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g != 0 {
		i = g
		goto b
	}
	return -1
a:
	return 0
d:
	if l1 != 0 {
		goto i
	}
	q = Fn9477(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = q
j:
	if b == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -16
	s = 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(s)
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
i:
	o = Fn9502(m, 256)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	b = o
	goto j
k:
	return -1
e:
	t = Fn9502(m, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = t
	goto f
g:
	base.MemoryFill(m, k+j<<2, int32(255), f)
	goto h
}
func Fn11574(m *base.Module, l0 int32, l1 int32) {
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
	Fn11569(m, d)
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
	Fn10039(m, v, l0, d, f, l, b, f, f)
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
	Fn11805(m, b)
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
	Fn11600(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
i:
	Fn11215(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn11788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn11874(m, i, 9229755, b)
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
	Fn11874(m, j, 9229755, b+16)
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
	c = Fn9490(m, e&-8+24)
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
func Fn11984(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, f, g, k, h, l, n, o, p, c, q, r, s, t, d int32
	var i, e, u, v, w int32
	_, _ = r, t
	j = m.G0
	b = j - 4128
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[81]))
	if f == -2 {
		goto b
	}
	h = f
c:
	l = *(*int32)(unsafe.Add(a, _consts[82]))
	if l == -2 {
		goto d
	}
	c = h
e:
	if c < 0 {
		goto a
	}
	q = Fn12027(m, c, l0, l1)
	a = m.M
	if q != l1 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, _consts[82]))
	if d < 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = 1
	i = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	e = 0
	u = Fn12034(m, d+i, b+12, e, e, b+4112)
	a = m.M
	if u <= e {
		goto a
	}
g:
	v = *(*int32)(unsafe.Add(a, _consts[82]))
	w = Fn12026(m, v, b+8, 4)
	a = m.M
	if 0 < w {
		goto g
	}
a:
	m.G0 = b + 4128
	return
b:
	g = Fn11999(m, 9069003, 268435456)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, _consts[81])) = g
		h = g
		goto c
	}
h:
	return
d:
	n = Fn11999(m, 9069022, 67108864)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = n
	p = *(*int32)(unsafe.Add(a, _consts[81]))
	c = p
	goto e
f:
	r = 25494696
	s = *(*int32)(unsafe.Add(a, _consts[81]))
	t = Fn12030(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[81])) = -1
	goto a
}
func Fn12031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = *(*int32)(unsafe.Add(a, _consts[85]))
	if q <= l0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, _consts[86]))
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
	*(*int32)(unsafe.Add(a, _consts[60])) = 8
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
	o = Fn12043(m, l0)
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
	s = *(*int32)(unsafe.Add(a, _consts[87]))
	if b < s {
		goto j
	}
k:
	l = 0
	v = *(*int32)(unsafe.Add(a, _consts[89]))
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
	x = Fn27766(m, b, l1, d)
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
	*(*int32)(unsafe.Add(a, _consts[60])) = 28
	goto i
j:
	k = 0
	t = *(*int32)(unsafe.Add(a, _consts[88]))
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
func Fn12049(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, n, o, g, h, i, p, c, b, e, j, q, f, k, l int32
	_ = n
	d = 0
	n = base.B2i32(l0 < d)
	if l0 < d {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[85]))
	if o <= l0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[86]))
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
	*(*int32)(unsafe.Add(a, _consts[60])) = 8
	return 0
c:
	return l
a:
	b = Fn28044(m, 40)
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
	e = Fn28044(m, 4096)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto h
	}
	j = Fn27783(m, c, e, 4096, 0, b+28)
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
	Fn28045(m, b)
	a = m.M
	f = 0
	goto d
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn28045(m, q)
	a = m.M
	Fn28045(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[60])) = j
	f = 0
	goto d
}
func Fn12332(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, I, g, i, J, c, w, j, k, x, K, d, y, z, A, B int32
	var l, C, n, L, N, o, e, p, D, E, F, G, O, q, b, P int32
	var r, Q, R, s, f, S, T, H, U, V, W, t, u, v int32
	h = 0
	I = m.G0
	g = I - 16
	m.G0 = g
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i == h {
		v = h
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if J != 38 {
		v = h
		goto c
	}
	c = i + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if w&524288 != 0 {
		goto g
	}
	j = 50000
h:
	k = int32(uint32(w)>>15) & 4
	x = 0
	K = m.G0
	d = K - 16
	m.G0 = d
	y = (x - k&1) & 58
	z = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if z < x {
		goto i
	}
	B = z & 255
	if y == B {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	l = B
j:
	C = 2
	n = int32(uint32(k)>>(uint(C)%32)) & 1
	if k&C != 0 {
		goto k
	}
	N = Fn12326(m, l, n)
	a = m.M
	if N == 0 {
		b = c
		goto a
	}
l:
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(j) < uint32(o) {
		goto f
	}
	e = c + o
	p = j - o
m:
	D = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= D {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 4
	F = Fn12706(m, e, d+12)
	a = m.M
	if F < 0 {
		b = e
		goto a
	}
	G = F
o:
	O = Fn12325(m, G, n)
	a = m.M
	if O == 0 {
		b = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(p) < uint32(q) {
		goto f
	}
	e = e + q
	p = p - q
	goto m
c:
	m.G0 = g + 16
	return v
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	v = u
	goto c
p:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if T != 59 {
		goto q
	}
	t = b + 1
	u = r
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(g))) = 9322222
	f = 0
	Fn12393(m, l0, 1, 68, 3, f, f, f, f, 8580673, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	t = s
	u = f
	goto d
g:
	j = 10000000
	goto h
r:
	if b == 0 {
		goto s
	}
	if c == b {
		s = c
		goto e
	}
	r = Fn12688(m, c, b-c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if r != 0 {
		goto p
	}
	Fn12391(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	s = b
	goto e
a:
	m.G0 = d + 16
	goto r
i:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 4
	A = Fn12706(m, c, d+12)
	a = m.M
	if 0 <= A {
		l = A
		goto j
	}
	b = c
	goto a
k:
	L = Fn12325(m, l, n)
	a = m.M
	if L != 0 {
		goto l
	}
	b = c
	goto a
f:
	b = 0
	goto a
n:
	E = D & 255
	if y == E {
		b = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	G = E
	goto o
s:
	Fn12396(m, l0, 110, 8829252)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		s = c
		goto e
	}
b:
	return 0
q:
	H = 0
	Fn12396(m, l0, 23, H)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[V].(func(*base.Module, int32))(m, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	t = b
	u = H
	goto d
}
func Fn12537(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, d, K, t, c, L, j, u, k, l, v, N, w, e, O, f int32
	var x, n, o, y, P, z, g, A, Q, R, S, T, U, V, b, B int32
	var p, q, C, W, D, h, E, r, s, F, X, G, i, Y, Z, H int32
	var I, aa, ab int32
	if l0 == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if J != 1 {
		goto a
	}
	d = l0
l:
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K != 1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if t == 0 {
		goto b
	}
	c = t
m:
	L = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if L == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = 8875622
	if j == u {
		goto n
	}
	if j == 0 {
		goto o
	}
	k = j
	l = u
p:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v != N {
		goto q
	}
	w = 1
	if v != 0 {
		k = k + w
		l = l + w
		goto p
	}
	e = 1
c:
	if e == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+36))
	f = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if f == 8874834 {
		goto i
	}
	x = 8874834
	if f == x {
		goto r
	}
	if f == 0 {
		goto s
	}
	n = f
	o = x
t:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if y != P {
		goto u
	}
	z = 1
	if y != 0 {
		n = n + z
		o = o + z
		goto t
	}
	g = 1
d:
	if g != 0 {
		goto i
	}
h:
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if A != 0 {
		c = A
		goto m
	}
b:
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if H != 0 {
		d = H
		goto l
	}
a:
	return -1
j:
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[aa].(func(*base.Module, int32))(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto e
	}
	return I
v:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch Q - 2 {
	case 0:
		goto w
	default:
		goto a
	case 14:
		goto x
	}
i:
	goto v
n:
	e = 1
	goto c
o:
	e = 0
	goto c
q:
	e = 0
	goto c
r:
	g = 1
	goto d
s:
	g = 0
	goto d
u:
	g = 0
	goto d
k:
	if b == 0 {
		goto a
	}
	B = 8775954
	if b == B {
		goto y
	}
	if b == 0 {
		goto z
	}
	p = b
	q = B
A:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if C != W {
		goto B
	}
	D = 1
	if C != 0 {
		p = p + D
		q = q + D
		goto A
	}
	h = 1
f:
	if h != 0 {
		goto C
	}
	E = 8472840
	if b == E {
		goto D
	}
	if b == 0 {
		goto E
	}
	r = b
	s = E
F:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if F != X {
		goto G
	}
	G = 1
	if F != 0 {
		r = r + G
		s = s + G
		goto F
	}
	i = 1
g:
	if i != 0 {
		goto H
	}
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[Y].(func(*base.Module, int32))(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto e
	}
	goto b
x:
	T = *(*int32)(unsafe.Add(a, uint32(c)+48))
	U = Fn12689(m, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto e
	}
	b = U
	goto k
w:
	R = Fn12523(m, c)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		b = R
		goto k
	}
e:
	return 0
y:
	h = 1
	goto f
z:
	h = 0
	goto f
B:
	h = 0
	goto f
C:
	I = 1
	goto j
D:
	i = 1
	goto g
E:
	i = 0
	goto g
G:
	i = 0
	goto g
H:
	I = 0
	goto j
}
func Fn12803(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, n, i, f, o, p, g, q, j, r, k, s, c, t, d int32
	var u, v, e, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if h < b {
		goto d
	}
	if b <= 0 {
		goto e
	}
	if 536870911 < uint32(b) {
		goto f
	}
	i = 1
	f = int32(uint32(b+i)>>(uint(i)%32)) + b
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	p = *(*int32)(unsafe.Add(a, _consts[90]))
	g = m.T0[p].(func(*base.Module, int32, int32) int32)(m, o, f<<2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j == 0 {
		goto i
	}
	Fn12391(m, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	return -1
b:
	*(*int32)(unsafe.Add(a, uint32(l+e<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = l1
	return e
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	e = h
	l = n
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = g
	v = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	e = v
	l = g
	goto b
i:
	d = 0
	Fn12269(m, d, d, d, 1, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto j
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k != 0 {
		goto k
	}
	c = 0
	Fn12269(m, c, c, c, 1, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	return -1
e:
	f = 10
	goto g
a:
	return 0
k:
	Fn12391(m, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12837(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn12949(m, l1)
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
	Fn12893(m, g)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
		goto n
	}
a:
	return 0
o:
	Fn12950(m, j)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto p
f:
	Fn12893(m, l)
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
	Fn12950(m, n)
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8879
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	goto c
}
func Fn12859(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, i, s, c, j, t, u, v, w, x, d, k, l int32
	var y, z, n, o, A, B, p, q, C, D, E, e, r, F, G, H int32
	var I int32
	f = 0
	if l0 != 0 {
		goto e
	}
f:
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < g {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l != 0 {
		goto i
	}
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n != 5 {
		e = n
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o != 0 {
		goto k
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[C].(func(*base.Module, int32))(m, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = E
c:
	if e != 136 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if r == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[F].(func(*base.Module, int32))(m, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[H].(func(*base.Module, int32))(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto f
g:
	b = f
	h = g
	i = f
l:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = *(*int32)(unsafe.Add(a, uint32(s+b)))
	if c != 0 {
		goto m
	}
	d = h
n:
	k = i + 1
	if k < d {
		b = b + 4
		h = d
		i = k
		goto l
	}
	goto h
m:
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j != 0 {
		goto o
	}
p:
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[v].(func(*base.Module, int32))(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = x
	goto n
o:
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[t].(func(*base.Module, int32))(m, j)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto p
	}
a:
	return
i:
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[y].(func(*base.Module, int32))(m, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto j
k:
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[A].(func(*base.Module, int32))(m, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p != 5 {
		e = p
		goto c
	}
	goto d
	goto d
}
func Fn13008(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, e, o, p, f, q, g, r, c, s, t, u, v, h int32
	var w, i, x, d, y, z, k, A int32
	var j int64
	l = *(*int32)(unsafe.Add(a, _consts[91]))
	b = m.T0[l].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	p = *(*int32)(unsafe.Add(a, _consts[91]))
	f = m.T0[p].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	v = *(*int32)(unsafe.Add(a, _consts[91]))
	h = m.T0[v].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if l0 == k {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = A + 1
b:
	return b
a:
	return 0
c:
	e = 0
	Fn12269(m, e, e, e, 16, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
d:
	g = 0
	Fn12269(m, g, g, g, 16, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	Fn12269(m, c, c, c, 16, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[t].(func(*base.Module, int32))(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
e:
	i = 0
	Fn12269(m, i, i, i, 16, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn12269(m, d, d, d, 16, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn12990(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
	goto b
}
func Fn13178(m *base.Module, l0 int32) int32 {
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
	n = 23300832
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
	j = 23300832
l:
	k = j
m:
	v = *(*int32)(unsafe.Add(c, uint32(k+d<<2-4)))
	return v + (t + a*365 + s + r)
i:
	if q != 0 {
		k = 23300832
		goto m
	}
	goto j
k:
	j = 23300880
	goto l
d:
	if y != 0 {
		o = 23300832
		goto h
	}
	goto e
f:
	n = 23300880
	goto g
}
func Fn13195(m *base.Module, l0 int32) int32 {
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
	i = Fn12685(m, x, 9156203)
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
	Fn12592(m, C)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 9350387
	b = 0
	o = Fn12280(m, b, b, b, b, b, 25, 1, 3, b, b, b, b, b, 8580673, e)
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
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 9350059
	c = 0
	t = Fn12280(m, c, c, c, s, c, 25, 1, 3, c, c, c, c, c, 8580673, e+16)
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
	k = Fn12685(m, A, 9356698)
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
func Fn13218(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, n, d, o, p, e, q, r, s, t, u, f int32
	var v, w, g, x, y, z, A, h, B, C, D, c int32
	i = m.G0
	b = i - 16
	m.G0 = b
	j = Fn12536(m, l1, l2, 8851726, b+12)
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
	x = Fn12536(m, l1, l2, 0, b+12)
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
	Fn12269(m, n, d, o, 11, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto e
f:
	r = Fn12536(m, l1, l2, 8851758, b+12)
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
	Fn12269(m, u, f, v, 11, f)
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
	Fn12269(m, A, h, B, 11, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13270(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13337(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, z, A, n, e, B, C, D, i, E, f, g, o, p, q int32
	var r, s, F, G, t, H, j, k, l, h, I, J, K, c, L, N int32
	var O, P, Q, R, S, u, v, d, T, U, V, W, w, X, Y, Z int32
	var aa, ab, ac, x int32
	_ = R
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn16510(m, y)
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
	d = Fn16510(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if d == 0 {
		goto u
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn16515(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	w = 9071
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
	Fn16531(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn16515(m, ab)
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
	Q = *(*int32)(unsafe.Add(a, uint32(P<<3)+uint32(_consts[92])))
	if O&Q != 0 {
		goto g
	}
	R = Fn16519(m, b, c, 0)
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
	Fn16515(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return 0
}
func Fn13694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, k, l, E, g, n, F, o, f, i, G, H, I, p, d, c int32
	var J, K, L, q, r, s, t, u, v, j, w, N, O, P, x, y int32
	var z, A, B, C, D, e, Q, R, S, b int32
	h = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+980))
	if l == h {
		f = h
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+976))
	g = E
	n = l
c:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(g+16))))
	if l1 != F {
		goto d
	}
	f = g
b:
	if l4 != 0 {
		goto e
	}
f:
	if f == 0 {
		goto g
	}
	i = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G)+116))
	I = *(*int32)(unsafe.Add(a, uint32(H)+40))
	p = f + I&8
	d = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if d < i {
		b = i
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if c < 0 {
		b = i
		goto a
	}
	if c != 0 {
		goto h
	}
	j = 1
i:
	if d != 0 {
		goto j
	}
	e = j
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+116))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+40)))
	if S&8 != 0 {
		b = e
		goto a
	}
	if l4 == 0 {
		b = e
		goto a
	}
	if l3 != 772 {
		b = e
		goto a
	}
	if e == 0 {
		b = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = base.B2i32(uint32(c-772) < 4294966525)
	b = 1
a:
	if l5 != 0 {
		goto l
	}
m:
	return b
d:
	o = n - 1
	if o != 0 {
		g = g + 40
		n = o
		goto c
	}
	f = h
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto f
g:
	b = 0
	goto a
h:
	if l2 != c {
		goto n
	}
	u = 0
o:
	v = u
p:
	j = base.B2i32(v <= 0)
	goto i
n:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J)+116))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+40)))
	if L&8 == 0 {
		goto q
	}
	if l2 == 256 {
		goto r
	}
	r = l2
s:
	if c == 256 {
		goto t
	}
	s = c
u:
	if s < r {
		goto v
	}
	t = 1
w:
	u = t
	goto o
q:
	if l2 < c {
		goto x
	}
	q = 1
y:
	v = q
	goto p
x:
	q = -1
	goto y
r:
	r = 65280
	goto s
t:
	s = 65280
	goto u
v:
	t = -1
	goto w
j:
	w = 0
	if l3 != d {
		goto z
	}
	B = w
A:
	C = B
B:
	if 0 <= C {
		goto C
	}
	D = w
D:
	e = D
	goto k
z:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = *(*int32)(unsafe.Add(a, uint32(N)+116))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+40)))
	if P&8 == 0 {
		goto E
	}
	if l3 == 256 {
		goto F
	}
	y = l3
G:
	if d == 256 {
		goto H
	}
	z = d
I:
	if z < y {
		goto J
	}
	A = 1
K:
	B = A
	goto A
E:
	if l3 < d {
		goto L
	}
	x = 1
M:
	C = x
	goto B
L:
	x = -1
	goto M
F:
	y = 65280
	goto G
H:
	z = 65280
	goto I
J:
	A = -1
	goto K
C:
	D = j
	goto D
l:
	*(*int32)(unsafe.Add(a, uint32(l5))) = f
	goto m
}
func Fn13711(m *base.Module, l0 int32, l1 int32) int32 {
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
	R = Fn13708(m, l0, 327691, l1)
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
func Fn13773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, r, f, g, h, s, t, i, u, b, v, j, k, c, w, x int32
	var l, n, y, d, z, o, A, B, p, q, C int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if r == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[93])))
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
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8989911, 159, 8721537)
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
	Fn13998(m, l0, l, 164, n, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[84])))
	o = z + l1
	if uint64(base.I64_extend_i32_u(d)+base.I64_extend_i32_u(l2)) < uint64(base.I64_extend_i32_u(o)) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[84]))) = o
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
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8989911, 132, 8996581)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	Fn13998(m, l0, 80, 786691, i, i)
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
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8989911, 168, 8721537)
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
	Fn13998(m, l0, p, 164, q, q)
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
func Fn13780(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	p = Fn13848(m, l0, l1)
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
	y = Fn15949(m, l1, 14, 2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		c = g
		goto b
	}
	A = Fn15938(m, l1, 2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		c = g
		goto b
	}
	C = Fn15938(m, l1, 2)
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
	K = Fn15939(m, l1)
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
	N = Fn15949(m, l1, 0, s)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		c = i
		goto b
	}
	P = Fn15939(m, l1)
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
	Fn15026(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15027(m, 8976935, c, 8625754)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = 0
	Fn13998(m, l0, 80, 786691, j, j)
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
	I = Fn15949(m, l1, U, 2)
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
func Fn13985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, q, d, e, b, r, s, t, f, u, g, h, v, w, x, i int32
	var y, z, A, c, j, k, B, l, n, o int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[94])))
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
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8979220, 2362, 8808680)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	Fn13998(m, l0, 50, 110, f, f)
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
	z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95])))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[94])))
	c = h
	j = b
g:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	B = Fn28008(m, A, k, z)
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
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8979220, 2367, 8808680)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	Fn13998(m, l0, 50, 110, i, i)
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
func Fn14038(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn13489(m, l0, 9, g, b, g)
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
func Fn14384(m *base.Module, l0 int32) {
	a := m.M
	var f, l, n, b, o, p, d, c, q, g, h, i, r, s, e, j int32
	var t, u, k, v, w int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if f == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f + 1
	return
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b != o {
		goto f
	}
	if b != 0 {
		goto g
	}
	d = 32
h:
	c = Fn15810(m, d, 4, 8974875, 273)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		goto b
	}
	i = h << 2
	if i == 0 {
		goto b
	}
	base.MemoryCopy(m, c, g, i)
b:
	Fn15908(m, g, 8974875, 277)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = s
	j = c
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e + 1
	*(*int32)(unsafe.Add(a, uint32(j+e<<2))) = n
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l == 0 {
		goto e
	}
	goto d
i:
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8974875, 193, 8450358)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 3, 109, k, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = w + 1
	return
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = b
	j = p
	goto j
g:
	d = int32(uint32(b*3) >> 1)
	goto h
a:
	return
}
func Fn14692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, t, f, u, b, v, w, g, h, i, j, k, l, c, x, y int32
	var d, e, z, n, A, B, C, D, o, E, p, q, F, G, H, r int32
	if l3 == 0 {
		goto b
	}
	b = Fn14691(m, l0, l1, l2)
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
	i = 9600
f:
	j = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if j != 0 {
		goto g
	}
	k = 9601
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
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8988776, 340, 8876626)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 14, 786690, f, f)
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
	l = 9600
	c = 9601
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
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8988776, 359, 8876626)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 14, 121, o, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return 0
}
func Fn15081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, i, c, j, e, k, l, n, o, p, q, r, s, f, t, u int32
	var d, v, g, w, x, y, z, A, B, C, D, E, h, F, G int32
	b = Fn15906(m, 24, 8976636, 107)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8976636, 88, 8419131)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 13, 524294, h, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15712(m, 0)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		return 0
	}
a:
	return 0
b:
	c = Fn15713(m, l2, l0, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8976636, 88, 8419131)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 13, 524294, d, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = d
d:
	Fn15712(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x&1024 == 0 {
		goto e
	}
f:
	Fn15078(m, b, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15911(m, b, 24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15908(m, b, 8976636, 116)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
c:
	if l1 != 0 {
		goto g
	}
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if p&4 == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		goto k
	}
	f = 0
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s&-1025 | f
	return b
g:
	e = -1
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = Fn15725(m, c, e, e, 15, k, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n <= 0 {
		g = c
		goto d
	}
	goto h
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15712(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto j
k:
	f = 1024
	goto l
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15712(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto f
}
func Fn15092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = Fn15180(m, l0)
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
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8976636, 310, 8420088)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 6, 188, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = e
	goto b
d:
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8976636, 315, 8420088)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 6, 188, f, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	b = f
	goto b
e:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8976636, 320, 8420088)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 6, 188, g, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = g
	goto b
}
func Fn15321(m *base.Module, l0 int32) int32 {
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
	b = Fn15906(m, 108, 8988929, 123)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	u = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u & -1025
	v = Fn15874(m, l0, 7, b, b+84)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto g
	}
h:
	Fn15322(m, b)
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
	Fn15027(m, 8988929, 130, 8643000)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 10, 524303, g, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15908(m, b, 8988929, 131)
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
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8988929, 155, 8643000)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 10, 786693, k, k)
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
func Fn15608(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, n, f, g, h, o, i, p, j, k, l, c, q, r, s, d int32
	var t, b int32
	e = Fn15591(m, l0, l1)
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
	h = *(*int32)(unsafe.Add(a, uint32(g<<3)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = h
	o = Fn28022(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = o
c:
	i = Fn15590(m, l0, l1, l2)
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
	q = Fn28015(m, c, 9121119)
	a = m.M
	if q == l {
		d = l
		goto d
	}
	r = Fn28015(m, c, 9010314)
	a = m.M
	if r == 0 {
		d = 1
		goto d
	}
	s = Fn28015(m, c, 9010416)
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
	t = *(*int32)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = t
	goto l
}
func Fn15750(m *base.Module, l0 int32) int32 {
	var a int32
	switch l0 - 1126 {
	case 0:
		a = 23447360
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
	a = 23447724
	goto a
n:
	return 23447696
m:
	return 23447668
l:
	return 23447640
k:
	return 23447612
j:
	return 23447584
i:
	return 23447556
h:
	return 23447528
g:
	return 23447500
e:
	return 23447472
d:
	return 23447444
c:
	return 23447416
b:
	return 23447388
}
func Fn15782(m *base.Module) int32 {
	a := m.M
	var b, n, o, p, q, r, s, t, u, v, w, d, x, e, y, z int32
	var f, A, g, B, h, C, D, E, F, G, H, I, J, K, L, i int32
	var c, j, N, O, k, P, Q, l, R, S, T, U, V, W int32
	_, _, _, _, _, _, _, _, _ = p, s, v, E, H, K, N, P, R
	b = Fn15906(m, 20, 8988162, 169)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = Fn15080(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = Fn15080(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = Fn15080(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x == d {
		goto e
	}
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z == 0 {
		goto g
	}
h:
	g = 1
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if B != 0 {
		c = g
		goto b
	}
	h = Fn15082(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if h != 0 {
		c = g
		goto b
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = Fn15080(m, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = Fn15080(m, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = Fn15080(m, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	c = i
b:
	if c != 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = Fn15080(m, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = Fn15080(m, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = Fn15080(m, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Fn15083(m, j)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15083(m, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn15083(m, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15908(m, b, 8988162, 199)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		return 0
	}
a:
	return 0
d:
	return 0
e:
	e = Fn15082(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if e == 0 {
		goto c
	}
	goto f
g:
	f = Fn15082(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if f == 0 {
		goto c
	}
	goto h
i:
	return b
}
func Fn15835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10096
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10095
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10094
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10093
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 10092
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
	q = Fn15822(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn15822(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if q != s {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	u = Fn15833(m, d, b)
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
	n = Fn16056(m, l0, 10091, b)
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
func Fn15936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b = Fn15906(m, 20, 8977998, 380)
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
	n = Fn15935(m, l0, l3, c+12)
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
	r = Fn15935(m, l0, l1, l2)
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
	w = Fn15937(m, l0, d, g)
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
func Fn16041(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, c, s, t, u, d, v, w, x, y, z, A, B, C, D, e int32
	var f, E, F, G, g, H, h, i, I, J, K, j, L, k, l, N int32
	var O, P, n, Q, o, p, R, S, T, q, b int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = Fn15829(m, r, 1)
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
	Fn15908(m, B, 8986368, 1379)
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
	f = Fn15829(m, e, 0)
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
	i = Fn15829(m, h, 10)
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
	l = Fn15829(m, k, 11)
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
	p = Fn15829(m, o, 15)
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
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8986368, 335, 8806453)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 15, 786691, d, d)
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
	F = Fn16302(m, f, l0)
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
	J = Fn16302(m, i, l0)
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
	O = Fn16302(m, l, l0)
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
	S = Fn16302(m, p, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	q = S
	goto s
}
func Fn16049(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, k, c, l, n, o, p, d, q, e, r, f, s, g, t, u int32
	var v, w, h, x, i, y, z, j int32
	b = Fn15906(m, 116, 8986368, 453)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	j = 0
d:
	return j
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	c = Fn16108(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if c == 0 {
		goto e
	}
	e = Fn16108(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	if e == 0 {
		goto b
	}
	f = Fn16108(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		goto b
	}
	g = Fn16509(m, l2, 10152, 10145)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if g != 0 {
		goto f
	}
b:
	Fn16042(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8986368, 472, 8425019)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 15, 524303, h, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
e:
	Fn16042(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8986368, 461, 8425019)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 15, 524303, d, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
f:
	i = Fn15919(m, l0, 8986368, 475)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
		j = b
		goto d
	}
	Fn16042(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
}
func Fn16134(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, i, j, k, l, n, o, p, q, r, e, s, t, f int32
	var u, v, w, x, d, y, c int32
	_ = i
	g = m.G0
	b = g - 32
	m.G0 = b
	if l0 != 0 {
		goto e
	}
f:
	c = l0*24 + 23476304
b:
	m.G0 = b + 32
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b
	i = Fn15883(m, 64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn16111(m, 25701664, 10226)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[99]))
	if n == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[100]))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 1 {
		goto g
	}
d:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8978134, 271, 8726801)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 8, 786703, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = 0
	goto b
e:
	if 1501 < uint32(l0) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0*24)+uint32(_consts[101])))
	if h == 0 {
		goto c
	}
	goto f
a:
	return 0
g:
	t = *(*int32)(unsafe.Add(a, _consts[102]))
	f = Fn15805(m, t, b+24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if f != 0 {
		goto h
	}
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8978134, 279, 8726801)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 8, 101, d, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = d
	goto b
h:
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = v
	goto b
}
func Fn16144(m *base.Module, l0 int32) int32 {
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
	h = Fn16130(m, b+12, 23533904, 1350, 4, 10235, g, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h != 0 {
		goto d
	}
	r = Fn15883(m, 64)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn16111(m, 25701664, 10226)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[99]))
	if v == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[100]))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == 1 {
		goto e
	}
c:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8978134, 330, 8891570)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 8, 786703, i, i)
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
	q = *(*int32)(unsafe.Add(a, uint32(p*24)+uint32(_consts[101])))
	c = q
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int32)(unsafe.Add(a, _consts[102]))
	j = Fn15805(m, C, b+4)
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
func Fn16237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var j, b, c, k, l, n, d, o, e, p, f, q, r, g, s, t int32
	var u, v, w, h, x, y, z, A, B, C, D, E, i int32
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	c = Fn14153(m, 4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	e = Fn14188(m, l4, b+12, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		goto d
	}
	t = Fn16235(m, l0, l2, l3, f, e, c+8, c, 1, l5, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8979876, 212, 8419334)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 35, 103, h, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15908(m, y, 8979876, 213)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	Fn14151(m, c)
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
	Fn15911(m, B, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15908(m, D, 8979876, 218)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		i = c
		goto f
	}
a:
	return 0
c:
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8979876, 202, 8419334)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 35, 524301, d, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8979876, 207, 8419334)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 35, 102, g, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16292(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, q, b, r, d, s, e, t, f, u, g, v, h, w, i, x int32
	var j, y, k, z, A, l, n, B, o, p, C, D, E, F int32
	c = Fn15906(m, 12, 8973990, 304)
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
	Fn16293(m, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn16110(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15908(m, c, 8973990, 323)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		return 0
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	b = Fn15811(m, 4, 16, 8973990, 274)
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
	n = Fn16108(m)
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
	d = Fn16092(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d == 0 {
		goto b
	}
	e = Fn16108(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto b
	}
	f = Fn16092(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	g = Fn16108(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	h = Fn16092(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if h == 0 {
		goto b
	}
	i = Fn16108(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	if i == 0 {
		goto b
	}
	j = Fn16092(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	if j == 0 {
		goto b
	}
	k = Fn16108(m)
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
	Fn16293(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn16379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	Fn15027(m, 8982718, p, 8676694)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	r = 0
	Fn15028(m, 36, q, r, r)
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
func Fn16609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, o, h, f, p, q, r, d, s, t, u, v, w, i, x int32
	var y, z, A, B, C, j, e, D, E, g, F, G, H, c, I, J int32
	var K, L, N, O, P, Q, R, S, k, T, l int32
	_, _, _, _, _, _, _ = s, v, y, D, I, L, P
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
	f = 0
	if l1 == f {
		d = f
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p <= f {
		d = f
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q+0)))
	d = r
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	s = Fn14335(m, l2, 9296937, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = Fn14110(m, l2, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = l3 + 2
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x != 0 {
		goto g
	}
h:
	if l1 == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = C
j:
	if j < 2 {
		goto c
	}
	e = 1
k:
	D = Fn14312(m, l2, 9356698)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = 0
	if l1 == g {
		c = g
		goto b
	}
	if e < 0 {
		c = g
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if F <= e {
		c = g
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G+e<<2)))
	c = H
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	I = Fn14335(m, l2, 9296937, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = Fn14110(m, l2, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if O != 0 {
		goto l
	}
m:
	k = e + 1
	if l1 == 0 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = T
o:
	if k < l {
		e = k
		goto k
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
	y = Fn14312(m, l2, 9356698)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn16610(m, l2, A, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto h
i:
	j = -1
	goto j
l:
	P = Fn14312(m, l2, 9356698)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn16610(m, l2, R, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto m
n:
	l = -1
	goto o
}
func Fn16867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	l := m.M
	var a, d, n, o, p, g, b, A, q, r, s, t, u, h, i, v int32
	var j, c, e, w, x, y, f, z, k int32
	_ = A
	if l4&32768 != 0 {
		goto d
	}
	s = l0
	t = l1
e:
	if t == l3 {
		u = s
		goto b
	}
	return 0
b:
	if l3 == 0 {
		goto f
	}
	h = u
	i = l2
	v = l3
g:
	j = 0
	c = int32(*(*uint8)(unsafe.Add(l, uint32(h))))
	if c == j {
		k = j
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(l, uint32(i))))
	if e != c {
		goto h
	}
i:
	f = 1
	z = v - f
	if z != 0 {
		h = h + f
		i = i + f
		v = z
		goto g
	}
	k = f
c:
	return k
d:
	if uint32(l1) <= uint32(l3) {
		g = l0
		b = l1
		goto a
	}
	a = l0
	d = l1
j:
	n = int32(*(*uint8)(unsafe.Add(l, uint32(a))))
	if n == 0 {
		g = a
		b = d
		goto a
	}
	if base.B2i32(l4&16 != 0)&base.B2i32(n == 46) != 0 {
		g = a
		b = d
		goto a
	}
	o = 1
	p = d - o
	if uint32(l3) < uint32(p) {
		a = a + o
		d = p
		goto j
	}
	u = l0 + (l1 - l3)
	goto b
a:
	A = base.B2i32(l3 == b)
	if l3 == b {
		goto k
	}
	q = l1
l:
	if l3 == b {
		goto m
	}
	r = l0
n:
	s = r
	t = q
	goto e
k:
	q = l3
	goto l
m:
	r = g
	goto n
f:
	return 1
h:
	if uint32((e-65)&255) < 26 {
		goto o
	}
	w = e
p:
	x = 255
	if uint32((c-65)&x) < 26 {
		goto q
	}
	y = c
r:
	if w&x != y {
		k = j
		goto c
	}
	goto i
o:
	w = e | 32
	goto p
q:
	y = c | 32
	goto r
}
func Fn17022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	y = Fn16144(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = Fn14130(m, l0+4, l2, -1, l1, y)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	return base.B2i32(A != 0)
a:
	return b
c:
	d = Fn28022(m, l2)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = Fn14148(m, C, l2, d)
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
	F = Fn28022(m, l2)
	a = m.M
	e = F
	goto g
i:
	g = 1
	goto j
k:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[103]))))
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
func Fn17331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, o, b, g, h, i, e, c, j, p, q, r, s, t, u, v int32
	var w, x, k, l, n, f int32
	var y, z, A, B int64
	d = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	if l4&7 != 0 {
		f = d
		goto a
	}
	if uint32(l4+2147483647) < 2147483663 {
		f = d
		goto a
	}
	if l4 != 0 {
		goto b
	}
c:
	if l1 != 0 {
		goto d
	}
	g = 23609864
e:
	y = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	h = 1
	i = d
f:
	e = 0
	c = h
g:
	j = e + l2 + 8
	z = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, b, b, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto h
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	r = q ^ c
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(r)
	if 256 <= uint32(c) {
		goto i
	}
j:
	A = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = A
	k = c + 1
	l = e + 8
	if uint32(l) < uint32(l4) {
		e = l
		c = k
		goto g
	}
	n = i + 1
	if n != 6 {
		h = k
		i = n
		goto f
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = B
	f = l4 + 8
a:
	m.G0 = b + 16
	return f
b:
	base.MemoryCopy(m, l2+8, l3, l4)
	goto c
d:
	g = l1
	goto e
h:
	return 0
i:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	t = s ^ int32(uint32(c)>>8)
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(t)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	v = u ^ int32(uint32(c)>>16)
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(v)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	x = w ^ int32(uint32(c)>>24)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(x)
	goto j
}
func Fn17983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn15082(m)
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
	f = Fn15905(m, n, 8981648, 1864)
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
	t = Fn17984(m, l0, e, l2)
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
	Fn17975(m, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
e:
	Fn15083(m, e)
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
	Fn15908(m, 0, 8981648, 1587)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15908(m, 0, 8981648, 1588)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn17996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, h, b, i, g, j, d, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, e, D, f int32
	_ = o
	c = 0
	h = m.G0
	b = h - 5664
	m.G0 = b
	if l0 == c {
		f = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	if i == 0 {
		f = c
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l1 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if l2 != j {
		goto d
	}
	d = Fn15082(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	n = *(*int32)(unsafe.Add(a, uint32(g)+52))
	o = Fn16360(m, l, l0, 32, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = c
b:
	m.G0 = b + 5664
	return f
e:
	q = *(*int32)(unsafe.Add(a, uint32(g)+32))
	switch q - 1454 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
		e = c
	}
c:
	Fn15083(m, d)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		f = e
		goto b
	}
a:
	return 0
h:
	z = Fn17997(m, l0, l1, b+4096, b, d, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15911(m, b, 4096)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15911(m, b+4096, 1568)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = z
	goto c
g:
	v = Fn17997(m, l0, l1, b+4096, b, d, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15911(m, b, 3072)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15911(m, b+4096, 1088)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = v
	goto c
f:
	r = Fn17997(m, l0, l1, b+4096, b, d, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15911(m, b, 2048)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15911(m, b+4096, 768)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = r
	goto c
}
func Fn18605(m *base.Module, l0 int32, l1 int32) {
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
	Fn15908(m, i, 8985719, 147)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn15908(m, k, 8985719, 149)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn15908(m, n, 8985719, 150)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn15910(m, p, q, 8985719, 151)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15910(m, s, t, 8985719, 152)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn15910(m, v, w, 8985719, 153)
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
	Fn17138(m, l0+8)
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
func Fn18689(m *base.Module, l0 int32, l1 int32) int32 {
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
	s = Fn28015(m, 8775263, e+1)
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
	p = Fn15178(m, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if p <= 0 {
		b = o
		goto b
	}
	x = Fn15981(m, c, p)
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
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8967988, 140, 8613505)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	Fn15028(m, 57, 252, 8909657, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = 0
	goto b
h:
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8985598, 208, 8773742)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 57, 129, h, h)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		b = h
		goto b
	}
a:
	return 0
}
func Fn18725(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, i, d, e, j, f, g, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F int32
	var c int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn15906(m, 28, 8985262, 132)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
e:
	return 0
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != 0 {
		goto h
	}
c:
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
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = Fn17145(m, q, r, b+20, b+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		return b
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15554(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15554(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15910(m, z, A, 8985262, 156)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn15910(m, C, D, 8985262, 157)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	Fn15908(m, b, 8985262, 145)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto e
f:
	e = Fn15555(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto b
	}
	goto g
h:
	g = Fn15555(m, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if g == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn18749(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn28015(m, 8775263, d+1)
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
	o = Fn15178(m, n)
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
	z = Fn15981(m, b, r)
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
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8968330, 335, 8613880)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	Fn15028(m, 57, 252, 8909657, c)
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
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8985883, 441, 8773773)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 129, i, i)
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
func Fn19201(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 8599065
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
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8985154, 70, 8462733)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 57, 182, h, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8985154, 117, 8456315)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 201, i, i)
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
func Fn19993(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, uint32(l1<<2+g<<5)+uint32(_consts[104])))
	return r
g:
	h = 8
	goto h
c:
	if j&1 != 0 {
		f = c
		goto b
	}
	w = Fn19937(m, e, 1)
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
func Fn20021(m *base.Module, l0 int32) {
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
	Fn20046(m, e, l)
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
	v = *(*int32)(unsafe.Add(a, _consts[105]))
	if v != 0 {
		goto i
	}
j:
	D = *(*int32)(unsafe.Add(a, _consts[106]))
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
	Fn19923(m, b, l0)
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
	w = *(*int32)(unsafe.Add(a, _consts[107]))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 25704416
	A = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = A - x
	B = 25704452
	C = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, _consts[109])) = C - 1
	goto j
}
func Fn20047(m *base.Module, l0 int32) {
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
	Fn20049(m, l0)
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
	p = *(*int32)(unsafe.Add(a, _consts[105]))
	if p != 0 {
		goto k
	}
l:
	x = *(*int32)(unsafe.Add(a, _consts[106]))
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
	Fn19923(m, b, l0)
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
	q = *(*int32)(unsafe.Add(a, _consts[107]))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = 25704416
	u = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = u - r
	v = 25704452
	w = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, _consts[109])) = w - 1
	goto l
}
func Fn20073(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, k, l, f, d, n, o, p, q, r, c, g, h, s, t, u int32
	var v, e, i, w, j, x, y, z, A, B int32
	var C, D int64
	_, _, _ = p, t, A
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if k&144 != 0 {
		goto e
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	d = f & -4097
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(d)
	if f&18 == 0 {
		c = d
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if n&32 != 0 {
		c = d
		goto b
	}
	o = d | 16384
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(o)
	p = Fn20060(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	c = r
b:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if c&2 == 0 {
		goto g
	}
	h = g & 255
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if h == s {
		e = c
		goto c
	}
	t = Fn20065(m, b, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	e = v
c:
	if e&18 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e&1024 != 0 {
		goto h
	}
	j = i
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+120))
	if j <= y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = Fn19988(m, z, 8766842, -1, 1, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	return
e:
	Fn19989(m, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto f
	}
a:
	return
g:
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(g)
	e = c
	goto c
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	j = w + i
	goto i
}
func Fn20140(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, c, j, k, l, f, n, o, p, g, q, e, r, s, t, u int32
	var v, w, x, y, z, A, d, h, B, C, D, b int32
	var E int64
	_, _ = v, x
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if j == 4 {
		goto c
	}
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	f = *(*int32)(unsafe.Add(a, _consts[110]))
	if f != 0 {
		goto d
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	g = Fn20363(m, l0, p, E, 0, c+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if g != 0 {
		b = g
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 0 {
		goto f
	}
g:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B == 0 {
		b = d
		goto a
	}
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if C != 0 {
		b = d
		goto a
	}
	D = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(D)
	b = d
a:
	m.G0 = c + 16
	return b
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = k
	goto a
d:
	n = m.T0[f].(func(*base.Module, int32) int32)(m, 410)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		b = 10
		goto a
	}
	goto e
b:
	return 0
f:
	r = *(*int32)(unsafe.Add(a, _consts[105]))
	if r != 0 {
		goto j
	}
k:
	z = *(*int32)(unsafe.Add(a, _consts[106]))
	m.T0[z].(func(*base.Module, int32))(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto g
j:
	s = *(*int32)(unsafe.Add(a, _consts[107]))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = 25704416
	w = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = w - t
	x = 25704452
	y = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, _consts[109])) = y - 1
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	goto i
}
func Fn20181(m *base.Module, l0 int32, l1 int32) int32 {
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
	F = *(*int32)(unsafe.Add(a, _consts[111]))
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
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[112]))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[112]))))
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
func Fn20195(m *base.Module, l0 int32) {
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
	q = *(*int32)(unsafe.Add(a, _consts[113]))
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
	x = *(*int32)(unsafe.Add(a, _consts[105]))
	if x != 0 {
		goto g
	}
h:
	F = *(*int32)(unsafe.Add(a, _consts[106]))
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
	d = *(*int32)(unsafe.Add(a, _consts[60]))
	i = *(*int32)(unsafe.Add(a, _consts[114]))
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
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[115]))))
	u = *(*int32)(unsafe.Add(a, uint32(k)+20))
	v = Fn27883(m, t+24459168, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+16))) = v
	if h != 0 {
		goto m
	}
	n = 9357320
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8799028
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 41675
	Fn19918(m, 4106, 8579304, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto f
i:
	j = 25711880
	*(*int32)(unsafe.Add(a, _consts[114])) = j
	k = j
	goto j
k:
	l = d
	goto l
m:
	n = h
	goto n
g:
	y = *(*int32)(unsafe.Add(a, _consts[107]))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 25704416
	C = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = C - z
	D = 25704452
	E = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, _consts[109])) = E - 1
	goto h
}
func Fn20302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, o, g, j, k, p, c, q, b, l, r, d, s, t, u, v int32
	var w, e, x, y, z, h, A, f int32
	var n, B int64
	i = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if o == i {
		goto e
	}
	g = i
	j = -1
f:
	k = j + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if p <= k {
		goto g
	}
	c = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	b = *(*int32)(unsafe.Add(a, uint32(q+g)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l == c {
		f = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s < 2 {
		f = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 1
	switch l1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+84))
	e = w
b:
	if e == 0 {
		h = c
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if x <= l2 {
		h = c
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = n & -268435457
	y = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = B | n&268435456
	h = y
c:
	Fn20021(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	f = h
a:
	if f == 0 {
		g = g + 4
		j = k
		goto f
	}
	return f
e:
	return 0
g:
	return 0
i:
	v = *(*int32)(unsafe.Add(a, uint32(d)+88))
	e = v
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2 + 1
	u = *(*int32)(unsafe.Add(a, uint32(d)+80))
	e = u
	goto b
d:
	return 0
}
func Fn20353(m *base.Module, l0 int32) {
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
	aw = Fn20108(m, l0, l0)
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
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[116]))))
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
	K = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[117]))))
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
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[116]))))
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
func Fn20422(m *base.Module, l0 int32) int32 {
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
	j = Fn20121(m, b, i, h, i)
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
	l = Fn20121(m, b, e-2, h, 0)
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
func Fn20447(m *base.Module, l0 int32) {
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
	q = 9274822
	r = 4
	k = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if k == 0 {
		l = q
		n = r
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[116]))))
	if am&2 == 0 {
		l = q
		n = r
		goto c
	}
	s = p
	K = k
q:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[116]))))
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
	l = 8557931
	n = 2
c:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	Fn20467(m, k+n, l0+40, l, e+16)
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
	Fn20467(m, 30, l0+40, 9007322, e)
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
func Fn20465(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, e, o, j, k, f, d, c, b, p, q, r, s, t, u, v int32
	var w, g, x, h, y, l, z, A int32
	var n int64
	i = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if !(uint32(o) <= uint32(e)) {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e + 1
		A = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*uint8)(unsafe.Add(a, uint32(A+e))) = uint8(i)
		return
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k != 0 {
		goto d
	}
	f = 100
e:
	if uint32(f) < uint32(j+1) {
		goto f
	}
	d = f
g:
	n = base.I64_extend_i32_u(d)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(r) <= uint32(b) {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(s) <= uint32(b) {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(b) < uint32(t) {
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c)+310)))
	if uint32(d) <= uint32(u) {
		h = b
		goto b
	}
a:
	v = Fn19944(m, c, b, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto j
	}
	g = v
k:
	if g != 0 {
		h = g
		goto b
	}
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+35)) = uint8(x)
c:
	return
d:
	f = k << 1
	goto e
f:
	d = j + 101
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if y != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(l+z))) = uint8(i)
	goto c
h:
	p = Fn19943(m, c, n)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		g = p
		goto k
	}
j:
	return
i:
	if 129 <= uint32(d) {
		goto a
	}
	h = b
	goto b
}
func Fn20477(m *base.Module, l0 int32) {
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
	Fn20442(m, l0)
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
	o = *(*int32)(unsafe.Add(a, _consts[105]))
	if o != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, _consts[106]))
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
	Fn19923(m, b, l0)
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
	p = *(*int32)(unsafe.Add(a, _consts[107]))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = 25704416
	t = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = t - q
	u = 25704452
	v = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, _consts[109])) = v - 1
	goto j
}
func Fn20498(m *base.Module, l0 int32, l1 int32) {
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
		k = 9013395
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
	k = 9028236
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	l = (v + 120) & 255
	if uint32(l) <= 2 {
		goto f
	}
	n = 9074015
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	Fn19984(m, l0, 8806943, c)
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
	Fn19984(m, l0, 9030530, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[118])))
	n = w
	goto g
b:
	return
}
func Fn20502(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, r, j, s, c, d, t, u, b, k, i, v, e, f, g, l int32
	var n, w, o, p, q, x, y, z, A int32
	h = 0
	if l1 == h {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j == 0 {
		b = h
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d = Fn19943(m, s, base.I64_extend_i32_u(c)+1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	if d == 0 {
		b = h
		goto c
	}
	if c != 0 {
		goto e
	}
f:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(d+c))) = uint8(u)
	b = d
c:
	k = l1 + r<<4 - 4
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	if b == 0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	v = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[116]))))
	if 0 <= v {
		goto b
	}
	if i == 91 {
		goto g
	}
	e = i
h:
	f = 1
	g = b
i:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f+b))))
	if e == l {
		goto j
	}
	o = f
	p = l
k:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(p)
	q = 1
	f = o + q
	g = g + q
	goto i
a:
	return
d:
	return
e:
	base.MemoryCopy(m, d, j, c)
	goto f
b:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if uint32(y) < 2 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn20506(m, l0, z, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	goto a
g:
	e = 93
	goto h
l:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(x)
	goto b
j:
	n = f + 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b+n))))
	if w != e {
		goto l
	}
	o = n
	p = e
	goto k
}
func Fn20546(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, g, o, c, h, p, q, j, k, l, r, e, d, s, i, t int32
	var u, v, b, f int32
	_ = t
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == 0 {
		goto a
	}
	g = Fn20667(m, l0, l1, l2)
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
	t = Fn20127(m, d, e, g, l2, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	return
}
func Fn20584(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, F, G, r, f, b, H, I, g, s, h, i, j, t, J, K int32
	var u, L, N, v, O, w, x, P, Q, y, k, c, R, S, l, z int32
	var n, o, p, A, T, U, B, V, W, C, X, Y, Z, D, d, aa int32
	var E, e, ab int32
	q = 0
	F = m.G0
	m.G0 = F - 32
	G = m.G0
	if G < q {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < r {
		goto h
	}
i:
	e = 0
e:
	ab = m.G0
	m.G0 = ab + 32
	return e
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	f = q
j:
	b = l1 + 8 + f*48
	if b == l0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H != I {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s == 0 {
		goto k
	}
	if g == 0 {
		goto b
	}
	h = g
	i = s
l:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if j == t {
		goto m
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[112]))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[112]))))
	if J != K {
		goto b
	}
n:
	u = 1
	h = h + u
	i = i + u
	goto l
a:
	E = f + 1
	if E != r {
		f = E
		goto j
	}
	goto i
b:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if L&4 == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+44))
	v = *(*int32)(unsafe.Add(a, uint32(N)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(v)+5)))
	if O&8 == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+24))
	x = 0
	P = m.G0
	m.G0 = P - 32
	Q = m.G0
	if Q < x {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 0 < y {
		goto p
	}
q:
	d = 0
f:
	aa = m.G0
	m.G0 = aa + 32
	if d == 0 {
		goto a
	}
	e = 1
	goto e
k:
	if g != 0 {
		goto b
	}
	e = 1
	goto e
m:
	if j != 0 {
		goto n
	}
	e = 1
	goto e
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	k = x
r:
	c = w + 8 + k*48
	if c == l0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R != S {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z == 0 {
		goto s
	}
	if l == 0 {
		goto d
	}
	n = l
	o = z
t:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if p == A {
		goto u
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[112]))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[112]))))
	if T != U {
		goto d
	}
v:
	B = 1
	n = n + B
	o = o + B
	goto t
c:
	D = k + 1
	if D != y {
		k = D
		goto r
	}
	goto q
d:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if V&4 == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+44))
	C = *(*int32)(unsafe.Add(a, uint32(W)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C)+5)))
	if X&8 == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(C)+24))
	Z = Fn20584(m, l0, Y)
	a = m.M
	if Z == 0 {
		goto c
	}
	d = 1
	goto f
s:
	if l != 0 {
		goto d
	}
	d = 1
	goto f
u:
	if p != 0 {
		goto v
	}
	d = 1
	goto f
}
func Fn20598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14140
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(base.B2i32(l2 != i))
	if f == i {
		d = e
		goto a
	}
	x = Fn20528(m, b+4, f)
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
	u = Fn20598(m, t, l1, l2)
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
func Fn20762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, o, b, j, p, q, g, r, s, k, e, f, l, h, n, t int32
	var u, v, w, i, c int32
	d = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	if l2 == d {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if p != 0 {
		c = d
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if 1 < uint32(q) {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if r < g {
		goto c
	}
	if g <= 0 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = l2 + 20
	f = 1
	l = g
d:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if h != 0 {
		goto e
	}
	i = l
f:
	if f < i {
		e = e + 16
		f = f + 1
		l = i
		goto d
	}
	c = 0
a:
	m.G0 = b + 32
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	Fn19984(m, l0, 8797095, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = 1
		goto a
	}
b:
	return 0
e:
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if n < h {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(e-12)))
	Fn20751(m, l0, k, h-1, u, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = w
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	Fn19984(m, l0, 8959430, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	c = 1
	goto a
}
func Fn20780(m *base.Module, l0 int32, l1 int32) {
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
	Fn20827(m, l0, l1)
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
	l = *(*int32)(unsafe.Add(a, _consts[105]))
	if l != 0 {
		goto h
	}
i:
	u = *(*int32)(unsafe.Add(a, _consts[106]))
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
	Fn19923(m, l0, b)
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
	n = *(*int32)(unsafe.Add(a, _consts[107]))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 25704416
	r = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = r - o
	s = 25704452
	t = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, _consts[109])) = t - 1
	goto i
}
func Fn20831(m *base.Module, l0 int32, l1 int32) int32 {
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
	F = Fn20718(m, 0, l1, E, A)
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
func Fn20872(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, i, j, w, x, y, z, c, e, k, l, g, n, o, p, q int32
	var d, h, r, s, t, u, f, A, B, C int32
	var v int64
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b == 0 {
		goto a
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	j = 514
	if i&j != j {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if w != 1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = x
c:
	if c == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if e == 0 {
		goto a
	}
	if 192 <= uint32(e) {
		goto d
	}
	u = e
e:
	v = base.I64_extend_i32_s(u)
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if A&144 != 0 {
		goto f
	}
	C = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(C)
	*(*int64)(unsafe.Add(a, uint32(f))) = v
a:
	return
b:
	if i&1 != 0 {
		goto a
	}
	y = Fn19937(m, b, 1)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		c = y
		goto c
	}
g:
	return
d:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[119]))))
	l = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if l <= -65 {
		goto h
	}
	d = k
i:
	h = 65533
	if d&-2048 == 55296 {
		goto j
	}
	r = d
k:
	if uint32(d) < 128 {
		goto l
	}
	s = r
m:
	if d&-2 == 65534 {
		goto n
	}
	t = s
o:
	u = t
	goto e
h:
	g = c + 2
	n = l
	o = k
p:
	p = n&63 | o<<6
	q = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if q < -64 {
		g = g + 1
		n = q
		o = p
		goto p
	}
	d = p
	goto i
j:
	r = h
	goto k
l:
	s = h
	goto m
n:
	t = h
	goto o
f:
	Fn19987(m, f, v)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	return
}
func Fn20929(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn20765(m, l0, l1)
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
func Fn21150(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	U = Fn21152(m, g+B, c+8)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V & 2147483647
	h = U + B
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	W = Fn21152(m, h+g, o+32)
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
	Fn21150(m, l0, l1, D)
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
	E = Fn21160(m, l0, aB+(base.I64_extend_i32_s(l2)<<31+aC<<37)+68719476736)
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
	as = Fn21152(m, k+N, d+8)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at & 2147483647
	l = as + N
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	au = Fn21152(m, l+k, o+32)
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
	Z = Fn21152(m, v, c+8)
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
	ae = *(*int32)(unsafe.Add(a, _consts[105]))
	if ae != 0 {
		goto v
	}
w:
	am = *(*int32)(unsafe.Add(a, _consts[106]))
	m.T0[am].(func(*base.Module, int32))(m, r)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto m
v:
	af = *(*int32)(unsafe.Add(a, _consts[107]))
	ag = m.T0[af].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	ai = 25704416
	aj = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = aj - ag
	ak = 25704452
	al = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, _consts[109])) = al - 1
	goto w
x:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aw + j + 1
	ax = Fn21152(m, G, d+8)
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
func Fn21184(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = 14195
g:
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = q
h:
	Fn21151(m, l0, l2)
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
	Fn21170(m, l0, l2, 0)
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
	ad = Fn19928(m)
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
	q = 14194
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
	Y = Fn21152(m, f, e+8)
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
	d = Fn19930(m, D)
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
func Fn21311(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, d, e, c, i, j, k, l, n, f, o, p, q, r, s int32
	var t, u, v, w, x, y, z, g int32
	_, _, _ = k, u, w
	h = m.G0
	b = h - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+28))) = e
	*(*int32)(unsafe.Add(a, uint32(b+24))) = d
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+16))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	c = Fn19948(m, 9158070, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	k = Fn20134(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = 0
	o = Fn19975(m, n, c, f, f, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[105]))
	if q != 0 {
		goto c
	}
d:
	y = *(*int32)(unsafe.Add(a, _consts[106]))
	m.T0[y].(func(*base.Module, int32))(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = o
e:
	m.G0 = b + 48
	return g
a:
	return 0
b:
	g = 7
	goto e
c:
	r = *(*int32)(unsafe.Add(a, _consts[107]))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 25704416
	v = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = v - s
	w = 25704452
	x = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, _consts[109])) = x - 1
	goto d
}
func Fn21445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, q, r, s, g, n, h, c, o, d, t, e, u, b, v, w int32
	var x, y, z, i, A, f, p, j, B, C, D, E, k, F int32
	l = 0
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < l {
		goto f
	}
	if l2 != 7 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if s&1 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if n == 0 {
		goto a
	}
	h = n
	c = g + 40
	o = l
g:
	d = *(*int32)(unsafe.Add(a, uint32(c-4)))
	if d == 0 {
		f = h
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t != 0 {
		f = h
		goto b
	}
	e = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if d == e {
		i = e
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+52))
	x = m.T0[w].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, l1, 7, b+12, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if x != 0 {
		i = e
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = base.B2i32(z != 0)
c:
	m.G0 = b + 16
	if i != 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+88))
	f = A
b:
	p = o + 1
	if uint32(p) < uint32(f) {
		h = f
		c = c + 28
		o = p
		goto g
	}
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+52))
	D = m.T0[C].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, j, l1, l2, l3, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	k = D
e:
	F = m.G0
	m.G0 = F + 32
	return k
f:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	k = 0
	goto e
d:
	return 0
i:
	k = 48
	goto e
}
func Fn21536(m *base.Module) int32 {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var c, d int32
	_, _, _ = f, j, p
	e = m.G0
	b = e - 16
	m.G0 = b
	f = 25704944
	g = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = 1
	if g != 0 {
		goto a
	}
e:
	l = *(*int32)(unsafe.Add(a, _consts[121]))
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[122])) = 2630
	*(*int32)(unsafe.Add(a, _consts[121])) = 1
	*(*int32)(unsafe.Add(a, _consts[123])) = 2633
	*(*int32)(unsafe.Add(a, _consts[124])) = 2631
	*(*int32)(unsafe.Add(a, _consts[125])) = 14639
	*(*int32)(unsafe.Add(a, _consts[126])) = 2632
	n = Fn22111(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if n != 0 {
		goto b
	}
	p = 25704948
	q = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = q - 1
	*(*int32)(unsafe.Add(a, _consts[120])) = 0
	d = 0
f:
	m.G0 = b + 16
	return d
a:
	h = *(*int32)(unsafe.Add(a, _consts[120]))
	if h != 0 {
		goto d
	}
g:
	j = 25704944
	k = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = 1
	if k != 0 {
		goto a
	}
	goto e
d:
	Fn27768(m)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[120]))
	if i != 0 {
		goto d
	}
	goto g
b:
	*(*int32)(unsafe.Add(a, _consts[120])) = 0
	r = Fn21999(m, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r != 0 {
		goto h
	}
	c = t
i:
	d = c
	goto f
c:
	return 0
h:
	c = 0
	goto i
}
func Fn21564(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = 8905476
f:
	w = Fn28022(m, f)
	a = m.M
	x = Fn28022(m, h)
	a = m.M
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	n = Fn21563(m, l1, f, w, h, x, y&1)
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
func Fn21593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, aB, b, h, z, A, B, P, aC, aD, aE, Q, C, D, i, R int32
	var j, k, l, aF, aG, aH, S, n, T, o, E, p, U, e, V, aI int32
	var q, F, W, X, Y, Z, aJ, r, aa, ab, ac, ad, f, s, t, G int32
	var H, I, ae, aK, aL, aM, af, J, K, u, ag, v, w, x, aN, aO int32
	var aP, ah, y, aQ, L, N, aR, g, ai, aj, ak, al, aS, am, an, ao int32
	var ap, aT, aq, ar, aU, O, as, at, au, av, aV, aw, ax, ay, az, d int32
	var aA int64
	c = 0
	aB = m.G0
	b = aB - 32
	m.G0 = b
	if l0 == c {
		goto h
	}
	if l1 == 0 {
		goto h
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l2 == 0 {
		goto k
	}
	if h == 0 {
		goto l
	}
	z = l0 + 1
	A = l1
	B = l2
	P = h
m:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[127]))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[127]))))
	if aC != aE {
		goto n
	}
	Q = 1
	C = A + Q
	D = B - Q
	i = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if i == 0 {
		j = C
		k = i
		l = D
		goto b
	}
	R = 1
	if B != R {
		z = z + R
		A = C
		B = D
		P = i
		goto m
	}
	j = C
	k = i
	l = D
b:
	if l == 0 {
		goto o
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[127]))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[127]))))
	n = base.B2i32(aF == aH)
c:
	if n == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + l2
	T = b + 28
	o = b + 20
	E = *(*int32)(unsafe.Add(a, uint32(T)))
	p = Fn28017(m, E, 9352412)
	a = m.M
	if p != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = p
	U = 2
q:
	if U != 0 {
		d = c
		goto a
	}
	e = b + 20
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if V == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	q = V - 1
	F = aI
r:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if base.B2i32(W != 32)&base.B2i32(W != 9) == 0 {
		goto s
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	r = q
t:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(r+aJ))))
	if base.B2i32(aa != 32)&base.B2i32(aa != 9) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	ab = r - 1
	if ab != -1 {
		r = ab
		goto t
	}
d:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(ac) < uint32(l4) {
		d = c
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	f = ad
	s = ac
u:
	if f == 0 {
		goto i
	}
	if l3 == 0 {
		goto i
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l4 == 0 {
		goto v
	}
	if t == 0 {
		goto w
	}
	G = f + 1
	H = l3
	I = l4
	ae = t
x:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[127]))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[127]))))
	if aK != aM {
		goto y
	}
	af = 1
	J = H + af
	K = I - af
	u = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if u == 0 {
		v = J
		w = u
		x = K
		goto e
	}
	ag = 1
	if I != ag {
		G = G + ag
		H = J
		I = K
		ae = u
		goto x
	}
	v = J
	w = u
	x = K
e:
	if x == 0 {
		goto z
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[127]))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[127]))))
	y = base.B2i32(aN == aP)
f:
	if y == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(aQ+l4))))
	if 44 < uint64(aA) {
		goto g
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(17596481021441))>>(uint(aA)%64)))&1 == 0 {
		goto g
	}
	d = 1
a:
	m.G0 = b + 32
	return d
h:
	S = 0
	n = base.B2i32(l0|l1 == S) & base.B2i32(l2 != S)
	goto c
k:
	j = l1
	k = h
	l = l2
	goto b
l:
	j = l1
	k = h
	l = l2
	goto b
n:
	n = 0
	goto c
o:
	n = 1
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	*(*int32)(unsafe.Add(a, uint32(T))) = p + E
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = p
	U = 0
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	X = 1
	Y = F + X
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	Z = q - X
	if Z != -1 {
		q = Z
		F = Y
		goto r
	}
	goto d
A:
	d = c
	goto a
g:
	L = b + 28
	N = b + 12
	aR = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(N))) = 0
	g = 0
B:
	ai = g + aR
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if aj == 0 {
		goto j
	}
	if aj == 44 {
		goto j
	}
	ak = 1
	al = g + ak
	if uint32(al) <= uint32(s) {
		g = al
		goto B
	}
	am = ak
C:
	an = am
D:
	if an != 0 {
		d = c
		goto a
	}
	ao = b + 28
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if aT == 44 {
		goto E
	}
	aq = 5
F:
	if aq != 0 {
		d = c
		goto a
	}
G:
	ar = b + 28
	aU = *(*int32)(unsafe.Add(a, uint32(ar)))
	O = aU
H:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if base.B2i32(as != 32)&base.B2i32(as != 9) == 0 {
		goto I
	}
	au = b + 28
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if aV == 44 {
		goto J
	}
	aw = 5
K:
	if aw == 0 {
		goto G
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ay = ax - f
	if uint32(s) < uint32(ay) {
		d = c
		goto a
	}
	az = s - ay
	if uint32(l4) <= uint32(az) {
		f = ax
		s = az
		goto u
	}
	goto A
i:
	ah = 0
	y = base.B2i32(f|l3 == ah) & base.B2i32(l4 != ah)
	goto f
v:
	v = l3
	w = t
	x = l4
	goto e
w:
	v = l3
	w = t
	x = l4
	goto e
y:
	y = 0
	goto f
z:
	y = 1
	goto f
L:
	if g == 0 {
		goto M
	}
	aS = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aS
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(L))) = ai
	am = 0
	goto C
j:
	goto L
M:
	an = 2
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap + 1
	aq = 0
	goto F
I:
	at = O + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = at
	O = at
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(au))) = av + 1
	aw = 0
	goto K
}
func Fn21919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, _consts[128]))
	if s <= 0 {
		goto a
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	Fn21523(m, l0, 8951852, b)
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
	r = *(*int32)(unsafe.Add(a, _consts[128]))
	if 0 < r {
		goto f
	}
	goto a
g:
	return 0
}
func Fn21940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	O = Fn21351(m, e, l3-w, 14581, c+8, x)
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
	Fn21514(m, l2, 8654820, 0)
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
	z = 8590163
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	Fn21514(m, l2, 8574096, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	i = 15
	goto c
t:
	Q = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[129])))
	z = Q
	goto u
q:
	F = 0
	goto s
}
func Fn22012(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn22037(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, e, h, i, l, n, o, d, c, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, f, j, C, g int32
	k = m.G0
	b = k - 32
	m.G0 = b
	e = b + 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 2048
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if h != 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, _consts[125]))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 9357320)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = n
c:
	m.G0 = b + 32
	return g
g:
	d = l0
	c = h
h:
	if c == 34 {
		goto d
	}
	if c == 92 {
		goto d
	}
	if c != 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+16)))
	g = p
	goto c
f:
	i = b + 13
	goto g
a:
	return 0
j:
	g = 0
	goto c
e:
	goto j
b:
	if f != 0 {
		goto e
	}
	j = d + 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	d = j
	c = C
	goto h
i:
	if uint32((c-127)&255) <= 160 {
		goto k
	}
	A = Fn22169(m, b+16, d, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
	goto b
d:
	q = Fn22169(m, b+16, 9007777, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto e
	}
	s = Fn22169(m, b+16, d, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = s
	goto b
k:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(u)
	v = int32(*(*uint16)(unsafe.Add(a, _consts[131])))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(v)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c&15)+uint32(_consts[132]))))
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>4))+uint32(_consts[132]))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(x)
	y = Fn22169(m, b+16, b+12, 3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = y
	goto b
}
func Fn22073(m *base.Module, l0 int32) int32 {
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
	B = *(*int32)(unsafe.Add(a, _consts[133]))
	if B <= 0 {
		goto b
	}
g:
	Fn21525(m, l0, 8664684, 0)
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
	P = *(*int32)(unsafe.Add(a, _consts[133]))
	if P <= 0 {
		b = e
		goto a
	}
l:
	Fn21525(m, l0, 8776085, 0)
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
	A = *(*int32)(unsafe.Add(a, _consts[133]))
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
	O = *(*int32)(unsafe.Add(a, _consts[133]))
	if 0 < O {
		goto l
	}
	b = e
	goto a
}
func Fn22124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	g = Fn22125(m, l0, l1, l2, l3, c+15)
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
func Fn22611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn22825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn22943(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23888678
	c = b + 16
	x = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	g = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if g == 0 {
		goto f
	}
	e = Fn26959(m, g)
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
	A = Fn26753(m, d, c, k, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn26714(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	o = Fn26705(m, b+16, F, -1)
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
	I = Fn26753(m, d, o, p, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn26714(m, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = Fn25472(m, 64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if h != 0 {
		goto n
	}
b:
	Fn26445(m, N, h, l0, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn26714(m, d)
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
	P = Fn26707(m, h, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn23251(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn12170(m, c, 24309524, 23907604, 0)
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
func Fn23714(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = Fn25470(m, c+-60, l0, c+-4)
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
	n = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[135])))
	f = Fn28015(m, u, n)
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
	Fn25474(m, x)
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
	i = 9357320
	goto c
a:
	return 0
g:
	g = 9357320
	goto b
i:
	g = 9357320
	goto b
j:
	o = d
	goto k
l:
	p = h + 1
	goto m
}
func Fn24042(m *base.Module, l0 int32, l1 int32) int32 {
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
	cG = Fn24745(m, l1, a8)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto y
	}
	return cG
x:
	d = 1
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	cJ = Fn24745(m, l1, cI)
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
	cO = Fn26731(m, p, K)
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
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[136]))))
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+cR<<1)+uint32(_consts[137]))))
	N = b&31 + cS<<2
m:
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[137]))))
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
	cX = Fn26731(m, r, q)
	a = m.M
	Q = cX
N:
	ao = Fn26731(m, O, 0)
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
	cZ = Fn26106(m, Q, bl)
	a = m.M
	c0 = Fn26106(m, ao, bl)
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
	c5 = Fn26731(m, t, s)
	a = m.M
	S = c5
U:
	at = Fn26731(m, ap, 0)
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
	c7 = Fn26106(m, S, bu)
	a = m.M
	c8 = Fn26106(m, at, bu)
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
	dd = Fn26731(m, v, u)
	a = m.M
	U = dd
ab:
	ay = Fn26731(m, au, 0)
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
	df = Fn26106(m, U, bD)
	a = m.M
	dg = Fn26106(m, ay, bD)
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
	dl = Fn26731(m, x, w)
	a = m.M
	W = dl
ai:
	aD = Fn26731(m, az, 0)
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
	dn = Fn26106(m, W, bM)
	a = m.M
	do = Fn26106(m, aD, bM)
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
	dt = Fn26731(m, z, y)
	a = m.M
	Y = dt
ap:
	aI = Fn26731(m, aE, 0)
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
	dv = Fn26106(m, Y, bV)
	a = m.M
	dw = Fn26106(m, aI, bV)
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
	dB = Fn26731(m, B, A)
	a = m.M
	aa = dB
aw:
	aN = Fn26731(m, aJ, 0)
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
	dD = Fn26106(m, aa, b4)
	a = m.M
	dE = Fn26106(m, aN, b4)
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
	dJ = Fn26731(m, D, C)
	a = m.M
	ac = dJ
aD:
	aS = Fn26731(m, aO, 0)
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
	dL = Fn26106(m, ac, cd)
	a = m.M
	dM = Fn26106(m, aS, cd)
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
	dR = Fn26731(m, F, E)
	a = m.M
	ae = dR
aK:
	aX = Fn26731(m, aT, 0)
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
	dT = Fn26106(m, ae, cm)
	a = m.M
	dU = Fn26106(m, aX, cm)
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
	dZ = Fn26731(m, H, G)
	a = m.M
	ag = dZ
aR:
	a2 = Fn26731(m, aY, 0)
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
	d1 = Fn26106(m, ag, cv)
	a = m.M
	d2 = Fn26106(m, a2, cv)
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
	d7 = Fn26731(m, J, I)
	a = m.M
	ai = d7
aY:
	a7 = Fn26731(m, a3, 0)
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
	d9 = Fn26106(m, ai, cE)
	a = m.M
	ea = Fn26106(m, a7, cE)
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
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[137]))))
	N = b&31 + cP<<2
	goto m
F:
	if uint32(b) < 56320 {
		goto a1
	}
	bc = 0
a2:
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+bc)+uint32(_consts[137]))))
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
func Fn24169(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	h = Fn25473(m, s, g<<2)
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
	b = Fn26707(m, c, x+4)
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
	D = Fn26714(m, b)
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
func Fn24247(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, b, i, j, k, l, d, n, o, p, e, q, r, c int32
	var s int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	g = Fn26618(m, f, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if g != 0 {
		return 1
	}
	if l2 == 0 {
		return 0
	}
	if l1 <= 1631 {
		return base.B2i32(uint32(l1-48) < 10)
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(l1) <= 55295 {
		j = *(*int32)(unsafe.Add(a, uint32(b)))
		k = int32(*(*uint16)(unsafe.Add(a, uint32(j+int32(uint32(l1)>>4)&268435454))))
		c = l1&31 + k<<2
	} else {
		if uint32(l1) <= 65535 {
			l = *(*int32)(unsafe.Add(a, uint32(b)))
			if uint32(l1) < 56320 {
				d = 640
			} else {
				d = 0
			}
			n = int32(*(*uint16)(unsafe.Add(a, uint32(l+d+int32(uint32(l1)>>4)&268435454))))
			c = l1&31 + n<<2
		} else {
			if 1114111 < uint32(l1) {
				c = 128
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(b)+32))
				if o <= l1 {
					p = *(*int32)(unsafe.Add(a, uint32(b)+36))
					c = p
				} else {
					e = *(*int32)(unsafe.Add(a, uint32(b)))
					q = int32(*(*uint16)(unsafe.Add(a, uint32(e+int32(uint32(l1)>>10)&4194302)+uint32(_consts[94]))))
					r = int32(*(*uint16)(unsafe.Add(a, uint32(e+int32(uint32(l1)>>4)&126+q<<1))))
					c = l1&31 + r<<2
				}
			}
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(i+c<<2)))
	return base.B2i32(s&207 == 202)
}
func Fn24289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, w, b, x, g, y, k, h, c, i, l, n, z, A, o, B int32
	var p, q, C, D, r, E, F, s, t, u, G, v, j, d, e, H int32
	var I int32
	_, _ = C, H
	f = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = -1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if k < f {
		goto c
	}
	h = k >> 5
d:
	if h <= l3 {
		d = f
		e = g
		goto a
	}
	c = l3
	i = 0 - l3
	l = h
e:
	n = b + 16
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if z&1 != 0 {
		goto f
	}
g:
	o = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if p < o {
		goto h
	}
	q = p >> 5
i:
	C = Fn26751(m, b+16, o, q, l1, c, i+l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	r = Fn24286(m, l0, b+16, l2, b+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < F {
		goto j
	}
	if r != 0 {
		goto k
	}
	s = 0
	t = 1
	u = c + t
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if v < s {
		goto l
	}
	j = v >> 5
m:
	if u < j {
		c = u
		i = i - t
		l = j
		goto e
	}
	d = s
	e = g
a:
	*(*int32)(unsafe.Add(a, uint32(l4))) = d
	H = Fn26714(m, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	m.G0 = b + 80
	return e
c:
	h = y
	goto d
f:
	A = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(A)
	goto g
h:
	q = B
	goto i
b:
	return 0
j:
	d = 0
	e = g
	goto a
k:
	d = r
	e = c
	goto a
l:
	j = G
	goto m
}
func Fn24298(m *base.Module, l0 int32) int32 {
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
	e = Fn25472(m, 232)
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
	b = Fn23266(m, e, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23929404
	g = 76
	h = Fn25595(m, b+g, l0+g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 112
	t = Fn25667(m, b+i, l0+i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 23929460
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
	D = Fn24313(m, k)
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
	v = Fn23985(m, h, c+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = v
	goto f
g:
	B = Fn24318(m, h, c+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = B
	goto h
}
func Fn24454(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var C, r, s, e, j, t, a, c, u, f, k, v, w, l, n, x int32
	var y, z, o, p, A, B, g, d, D, h, q, i int32
	_ = D
	C = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	r = 1
	s = C - r
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if s <= j+r {
		i = j
		goto a
	}
	t = 4
	a = j
	c = s
d:
	u = 2
	f = base.I32_div_s(a+c, u)
	k = f << (uint(u) % 32)
	v = *(*int32)(unsafe.Add(b, uint32(e+k)))
	if v&128 == 0 {
		g = f
		d = v
		goto b
	}
	w = f + 1
	if w == c {
		goto c
	}
	l = k + (e + t)
	n = w
e:
	x = *(*int32)(unsafe.Add(b, uint32(l)))
	if x&128 != 0 {
		goto f
	}
	g = n
	d = x
b:
	D = base.B2i32(uint32(l1) < uint32(d&-256))
	if uint32(l1) < uint32(d&-256) {
		goto g
	}
	h = g
h:
	if uint32(l1) < uint32(d&-256) {
		goto i
	}
	q = c
j:
	if h+1 < q {
		a = h
		c = q
		goto d
	}
	i = h
a:
	return i
c:
	z = f - 1
	if z == a {
		i = a
		goto a
	}
	o = k + (e - t)
	p = z
k:
	A = *(*int32)(unsafe.Add(b, uint32(o)))
	if A&128 == 0 {
		g = p
		d = A
		goto b
	}
	B = p - 1
	if B != a {
		o = o - 4
		p = B
		goto k
	}
	i = a
	goto a
f:
	y = n + 1
	if y != c {
		l = l + 4
		n = y
		goto e
	}
	goto c
g:
	h = a
	goto h
i:
	q = g
	goto j
}
func Fn24493(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, c, k, d, l, f, n, b, o, g, p, q, r, s, t, u int32
	var v, w, x, y, z, A, i, h, B, C int32
	var e int64
	_, _ = t, y
	j = m.G0
	c = j - 112
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < k {
		goto b
	}
	if l1 == int64(-9223372036854775807-1) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if i < 0 {
		goto d
	}
	h = i >> 5
e:
	Fn24170(m, l2, l1, l3, h, 0, l4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn24494(m, l0, h, l3, l4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = c + 112
	return
c:
	d = Fn23983(m, l0+128, 1, l4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	f = Fn23241(m, c+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(c))) = 23897620
	b = Fn25472(m, 64)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(g)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b))) = 23910404
	Fn23613(m, b, int64(-9223372036854775807-1))
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn23262(m, f, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	t = m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, f, l3, c, l4)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
g:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.T0[w].(func(*base.Module, int32))(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn23248(m, f)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto b
	}
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto g
d:
	h = A
	goto e
}
func Fn24752(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn24882(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23941868
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 0 < p {
		goto e
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn25474(m, F)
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
func Fn25096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 24309316
	J = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+68)) = uint16(J)
	r = *(*int32)(unsafe.Add(a, _consts[138]))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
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
	z = *(*int32)(unsafe.Add(a, _consts[138]))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, b, l2, l3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	ab = Fn26714(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	ad = Fn26714(m, b - -64)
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
	T = Fn26776(m, j, 5)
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
	Fn25108(m, V, j, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	goto e
	goto e
}
func Fn25099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Fn26716(m, b+96, b+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24309316
	c = Fn25097(m, l0, l1, b+96, b+24, l6)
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
	v = Fn26714(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn26714(m, b+96)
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
	n = Fn28022(m, l2)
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
	Fn26979(m, l4, l5, b+20, e, i, -1, l6)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = u
	goto g
i:
	i = t
	goto j
}
func Fn25553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	o = Fn28022(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	C = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn26496(m, b+36, b+8, b+92)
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
	x = Fn25554(m, 8765516, l1, 23951843, 0, i, i, l2, l3, l4)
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
	Fn25474(m, A)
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
	l = Fn25585(m)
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
	h = 8884054
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	s = Fn28022(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = Fn25464(m, b+36, t, u, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn25637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l11)))
	if 0 < b {
		goto b
	}
	if 11 < l1 {
		goto c
	}
	if 5 < l3 {
		goto c
	}
	if l5 < 4 {
		goto e
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l11))) = 1
	return
b:
	return
e:
	if 0 < l1 {
		goto f
	}
g:
	if 0 < l3 {
		goto h
	}
i:
	if 0 < l5 {
		goto j
	}
k:
	if 0 < l7 {
		goto l
	}
m:
	if l9 <= 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l10)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	m.T0[C].(func(*base.Module, int32, int32, int32))(m, l10, l8, l9)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(l10)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[d].(func(*base.Module, int32, int32, int32))(m, l10, l0, l1)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto g
	}
a:
	return
h:
	f = *(*int32)(unsafe.Add(a, uint32(l10)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.T0[g].(func(*base.Module, int32, int32, int32))(m, l10, 9006627, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l10)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, l10, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto i
j:
	l = *(*int32)(unsafe.Add(a, uint32(l10)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	m.T0[n].(func(*base.Module, int32, int32, int32))(m, l10, 9006627, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l10)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	m.T0[q].(func(*base.Module, int32, int32, int32))(m, l10, l4, l5)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto k
l:
	if l5 == 0 {
		goto n
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(l10)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	m.T0[w].(func(*base.Module, int32, int32, int32))(m, l10, 9006627, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l10)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	m.T0[z].(func(*base.Module, int32, int32, int32))(m, l10, l6, l7)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto m
n:
	s = *(*int32)(unsafe.Add(a, uint32(l10)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.T0[t].(func(*base.Module, int32, int32, int32))(m, l10, 9006627, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn25716(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, z, b, A, p, q, k, B, C, D, E, F, G, H, r, s int32
	var I, J, K, t, u, c, L, g, h, N, v, d, O, e, i, P int32
	var l, n, w, j, x, Q, R, S, o int32
	var y int64
	_ = R
	f = 0
	z = m.G0
	b = z - 112
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f < A {
		o = f
		goto b
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if p&17 == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	o = f
b:
	m.G0 = b + 112
	return o
c:
	B = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 24309316
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = y
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 48
	E = Fn25737(m, b+12, 5, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto h
	}
	t = f
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if u != 0 {
		goto j
	}
k:
	R = Fn26714(m, b+48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = t
	goto b
f:
	if p&2 != 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if q != 0 {
		k = q
		goto c
	}
	goto g
l:
	k = l1 + 6
	goto c
a:
	return 0
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if r < 0 {
		goto m
	}
	s = r >> 5
n:
	I = int32(*(*int8)(unsafe.Add(a, uint32(l0)+8)))
	J = Fn25762(m, G, k, k+s<<1, I, 0, b+12, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	t = J
	goto i
m:
	s = H
	goto n
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = (L - u) >> 1
	if g < -1 {
		goto d
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if h&16 == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = h & 2
	if v != 0 {
		goto o
	}
	d = N
p:
	if g == -1 {
		goto q
	}
	if g < d {
		goto r
	}
	w = d
s:
	j = w
t:
	if j <= 1023 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	x = h | -32
v:
	Q = x & 65519
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(Q)
d:
	goto k
o:
	d = 29
	goto p
q:
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if v != 0 {
		goto w
	}
	e = O
x:
	if d <= 0 {
		n = e
		goto e
	}
	i = e
y:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if P == 0 {
		n = i
		goto e
	}
	l = i + 2
	if uint32(l) < uint32(e+d<<1) {
		i = l
		goto y
	}
	n = l
e:
	j = (n - e) >> 1
	goto t
w:
	e = c + 6
	goto x
r:
	w = g
	goto s
u:
	x = h&31 | j<<5
	goto v
}
func Fn25752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, p, B, k, f, C, D, q, r, s, l, E, F int32
	var G, H, t, c, I, g, h, J, u, d, K, e, i, L, n, o int32
	var v, j, w, N int32
	var x int64
	_ = G
	y = m.G0
	b = y - 48
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < z {
		goto f
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if p&17 != 0 {
		goto c
	}
	if l1 == l2 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = base.I32_extend16_s(p)
	if k&2 != 0 {
		goto g
	}
	f = B
h:
	if f != 0 {
		goto i
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	Fn26696(m, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
f:
	Fn26696(m, l2)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto b
	}
a:
	return
i:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if q&1 != 0 {
		goto j
	}
	r = q & 30
k:
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(r)
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = x
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(s)
	if k < s {
		goto l
	}
	l = k >> 5
m:
	E = Fn25737(m, b+12, l, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto n
	}
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if t == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = (I - t) >> 1
	if g < -1 {
		goto d
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if h&16 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = h & 2
	if u != 0 {
		goto p
	}
	d = J
q:
	if g == -1 {
		goto r
	}
	if g < d {
		goto s
	}
	v = d
t:
	j = v
u:
	if j <= 1023 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	w = h | -32
w:
	N = w & 65519
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(N)
d:
	goto b
g:
	f = l1 + 6
	goto h
j:
	r = 2
	goto k
l:
	l = D
	goto m
n:
	G = Fn25753(m, l0, f, f+l<<1, b+12, l3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto o
p:
	d = 29
	goto q
r:
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u != 0 {
		goto x
	}
	e = K
y:
	if d <= 0 {
		o = e
		goto e
	}
	i = e
z:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if L == 0 {
		o = i
		goto e
	}
	n = i + 2
	if uint32(n) < uint32(e+d<<1) {
		i = n
		goto z
	}
	o = n
e:
	j = (o - e) >> 1
	goto u
x:
	e = c + 6
	goto y
s:
	v = g
	goto t
v:
	w = h&31 | j<<5
	goto w
}
func Fn25763(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, C, l, D, E, n, o, c, d, F, G, e, H, p, I int32
	var q, r, i, s, t, J, j, u, v, K, w, L, x, N, y, O int32
	var f, g, z, P, A, Q, B, R, S, h int32
	k = 1
	if l1 == l2 {
		h = k
		goto a
	}
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
	if uint32(b) < uint32(C) {
		h = k
		goto a
	}
	if b&63488 != 55296 {
		goto d
	}
	if b&1024 != 0 {
		goto b
	}
	n = l1 + 2
	if n == l2 {
		goto b
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if o&64512 != 56320 {
		goto b
	}
	c = b<<10 + o - 56613888
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if F <= c {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+22)))
	if H != 0 {
		goto f
	}
	p = 2040
g:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(e+c>>14<<1+p))))
	q = int32(*(*int16)(unsafe.Add(a, uint32(e+int32(uint32(c)>>8)&62+I<<1))))
	r = q & 65535
	i = int32(uint32(c) >> 4)
	s = i & 31
	if 0 <= q {
		goto h
	}
	j = 1
	u = 2
	v = e + r&32767<<(uint(j)%32) + i&24<<(uint(j)%32) + int32(uint32(s)>>(uint(u)%32))&6
	K = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	w = i & 7 << (uint(j) % 32)
	L = int32(*(*uint16)(unsafe.Add(a, uint32(v+w)+2)))
	x = K<<(uint(w+u)%32)&196608 | L
i:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = N
	g = x + c&15
c:
	z = 1
	P = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(P+g<<(uint(z)%32)))))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if uint32(A) < uint32(Q) {
		h = z
		goto a
	}
	B = A & 65535
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	h = base.B2i32(uint32(R) <= uint32(B)) & base.B2i32(uint32(B) < uint32(S))
a:
	return h
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D+int32(uint32(b)>>5)&2046))))
	f = l
	g = E + b&63
	goto c
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	O = *(*int32)(unsafe.Add(a, uint32(y)+12))
	f = y
	g = O - 1
	goto c
e:
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = d
	g = G - 2
	goto c
f:
	p = 128
	goto g
h:
	t = 1
	J = int32(*(*uint16)(unsafe.Add(a, uint32(e+s<<(uint(t)%32)+r<<(uint(t)%32)))))
	x = J
	goto i
}
func Fn25769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn26548(m, y, l2, l1|c, l3)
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
	R = Fn26600(m, n, l1)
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
	T = Fn26607(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn24939(m, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
i:
	b = Fn25472(m, 152)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309032
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < D {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn26548(m, E, l2, F|c&-4194304|2097152, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn27072(m, l0+8, b, l3)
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
	J = Fn26600(m, b, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn26600(m, b, l1)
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
func Fn25779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, Z, b, h, C, D, E, F, u, G, i, v, w, n, H, o int32
	var p, x, q, y, z, I, e, r, s, t, aa, J, K, L, N, f int32
	var O, A, P, Q, ab, R, j, g, S, T, U, V, c, ac, d, ad int32
	var ae, af, W, X, Y, ag, k, l, ah, ai int32
	_ = ah
	B = 0
	Z = m.G0
	b = Z - 16
	m.G0 = b
	h = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	C = l0 + 23997456
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	if l1 == B {
		l = h
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if D == 0 {
		l = h
		goto b
	}
	E = D
	F = l1
	u = 1
h:
	G = E
	i = F + 1
i:
	v = base.I32_extend8_s(G)
	if uint32((v-65)&255) < 26 {
		goto j
	}
	w = v
k:
	n = w & 255
	switch n - 32 {
	case 0, 13:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto l
	default:
	}
	if n == 95 {
		goto g
	}
l:
	if 4 < uint32((w-9)&255) {
		goto m
	}
g:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if H != 0 {
		G = H
		i = i + 1
		goto i
	}
	T = u
n:
	if T < 2 {
		l = h
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = 1
	c = U + V
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	d = int32(uint32(ac) >> (uint(V) % 32))
	if d <= 80 {
		goto o
	}
	if uint32(d) <= 107 {
		goto p
	}
	if uint32(d) <= 125 {
		goto q
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if d == 126 {
		goto r
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	k = ag | (X<<16 | Y<<24 | W<<8)
c:
	l = k
b:
	ah = Fn23438(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto s
	}
	m.G0 = b + 16
	return l
m:
	if u&1 == 0 {
		l = h
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o == 0 {
		goto t
	}
	p = o + 1
	x = int32(uint32(n)>>23)&256 + n
	q = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= y {
		goto u
	}
	if 16 <= uint32(q) {
		goto v
	}
	P = q
	Q = p
w:
	ab = Fn25425(m, b, Q, P, x)
	a = m.M
	g = ab
d:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if S != 0 {
		E = S
		F = i
		u = g
		goto h
	}
	T = g
	goto n
j:
	w = v | 32
	goto k
t:
	g = 0
	goto d
a:
	g = j
	goto d
e:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	j = R
	goto a
u:
	if q != x {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	z = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y - z
	if y != 0 {
		j = z
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if uint32(I) < 32 {
		j = z
		goto a
	}
	g = I&1 ^ 3
	goto d
v:
	e = q
	r = o
	s = p
x:
	t = e & 255
	if uint32(t) <= 31 {
		goto y
	}
	if e&1 != 0 {
		goto e
	}
	if uint32(t) < 162 {
		f = s
		goto f
	}
	if uint32(t) <= 215 {
		f = r + 2
		goto f
	}
	if uint32(t) <= 251 {
		f = r + 3
		goto f
	}
	N = 1
	f = s + int32(uint32(e)>>(uint(N)%32))&N + 3
f:
	O = f + 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 16 <= uint32(A) {
		e = A
		r = f
		s = O
		goto x
	}
	P = A
	Q = O
	goto w
y:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if x != aa {
		goto e
	}
	J = r + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e - 17
	K = 1
	if e&255 != 16 {
		j = K
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if uint32(L) < 32 {
		j = K
		goto a
	}
	g = L&1 ^ 3
	goto d
o:
	k = d - 16
	goto c
p:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	k = ad | d<<8 - 20736
	goto c
q:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	k = ae | (d<<16 | af<<8) - 7077888
	goto c
r:
	k = X<<8 | Y<<16 | W
	goto c
s:
	return 0
}
func Fn25892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, d, j, k, l, e, n, o, p, c, q, r, s, t int32
	var u, v, f, w int32
	var g int64
	_, _, _ = k, o, r
	h = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 24309316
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
	d = Fn25472(m, 24)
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
	e = Fn25472(m, 24)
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
	c = Fn25472(m, 24)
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
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[139]))))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
b:
	return l0
a:
	return 0
f:
	k = Fn27063(m, d, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto g
h:
	o = Fn27063(m, e, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto i
j:
	r = Fn27063(m, c, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn25896(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn25896(m, g, l1, l2+1)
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
	f = Fn25895(m, c, l1, l2+1)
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
	p = Fn25893(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	Fn24939(m, p)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = f
		goto c
	}
b:
	return 0
g:
	d = Fn25896(m, c, l1, l2+1)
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
func Fn25909(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, i, d, b, j, k, l, n, o, p, q, r, f, s, g, c int32
	var t, u, v, w, x, y, z, A, B, h int32
	e = Fn25472(m, 120)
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
	f = Fn25472(m, 120)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto f
	}
	c = Fn25892(m, f, 9, g)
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
	w = Fn25893(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn24939(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
h:
	z = Fn25893(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn24939(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return
c:
	b = Fn25892(m, e, 3, d)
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
	n = Fn25893(m, b)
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
func Fn26146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn26479(m *base.Module, l0 int32) int32 {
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
	J = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>4))+uint32(_consts[140]))))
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
	v = int32(uint32(e)>>4)&11 + 24330649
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
	v = b&15 + 9211293
	goto t
p:
	if uint32(d) <= 239 {
		goto u
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>4))+uint32(_consts[140]))))
	if int32(uint32(I)>>(uint(d&7)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	k = 65533
	goto b
u:
	x = d & 15
	H = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[141]))))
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
func Fn26545(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, i, b, j, c, k, l, n, f, o, p, g, q, r, d, s int32
	var t, u, v, w, x, y int32
	var h int64
	e = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e < i {
		d = e
		goto b
	}
	b = Fn25472(m, 69684)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	g = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g < q {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	return 0
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn25474(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn25474(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn25474(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn24939(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
b:
	return d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16384
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4096
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < r {
		goto c
	}
	d = b
	goto b
a:
	return 0
e:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c < k {
		goto c
	}
	l = Fn25472(m, 16384)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	f = Fn25472(m, 65536)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if f != 0 {
		goto g
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto c
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p != 0 {
		goto f
	}
	goto d
	goto d
}
func Fn26657(m *base.Module, l0 int32, l1 int32) {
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
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[142]))))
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
func Fn26766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var y, b, o, z, h, c, p, q, i, r, s, t, d, e, A, u int32
	var v, j, k, f, w, l, x, B, n, g int32
	y = m.G0
	b = y - 16
	m.G0 = b
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if o&1 != 0 {
		g = 255
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = base.I32_extend16_s(o)
	if h < 0 {
		goto c
	}
	c = h >> 5
d:
	if l1 < c {
		goto e
	}
	p = c
f:
	q = 0
	if q <= l1 {
		goto g
	}
	i = q
h:
	r = c - i
	if l2 < r {
		goto i
	}
	s = r
j:
	t = 0
	if t <= l2 {
		goto k
	}
	d = t
l:
	if l3 != 0 {
		goto m
	}
	e = 0
n:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h&2 != 0 {
		goto o
	}
	u = A
p:
	v = i<<1 + u
	if l3 != 0 {
		goto q
	}
	j = 0
r:
	k = l3 + j<<1
	if v != k {
		goto s
	}
	if e < 0 {
		goto t
	}
	n = e
u:
	if d == n {
		goto b
	}
	g = int32(uint32(d-n)>>24) | 1
a:
	m.G0 = b + 16
	return base.I32_extend8_s(g)
c:
	c = z
	goto d
e:
	p = l1
	goto f
g:
	i = p
	goto h
i:
	s = l2
	goto j
k:
	d = s
	goto l
m:
	e = l5
	goto n
b:
	g = 0
	goto a
o:
	u = l0 + 6
	goto p
q:
	j = l4
	goto r
s:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	w = Fn26940(m, v, d, k, e, 65536, f, f, b+12)
	a = m.M
	if w == f {
		goto b
	}
	g = int32(uint32(w)>>24) | 1
	goto a
t:
	l = 0
v:
	x = l + 2
	B = int32(*(*uint16)(unsafe.Add(a, uint32(k+j<<1+l))))
	if B != 0 {
		l = x
		goto v
	}
	n = (x - 2) >> 1
	goto u
}
func Fn26898(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, k, h, l, n, o, p, i, q, r, d, j, s int32
	var t, u, v, w, x, c int32
	b = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = e & 268435455
	if f == b {
		c = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e) <= 268435455 {
		goto b
	}
	if e&-268435456 != 1610612736 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if f < i {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = r + (f-i)<<1
d:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if j != 56323 {
		goto e
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if v != 8709 {
		c = b
		goto a
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if w != 8709 {
		c = b
		goto a
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	c = base.B2i32(x == 8709)
a:
	return c
b:
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = k + e<<2
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if l != 3 {
		c = b
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if n != 8709 {
		c = b
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if o != 8709 {
		c = b
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	return base.B2i32(p == 8709)
c:
	q = *(*int32)(unsafe.Add(a, uint32(g)+24))
	d = q + f<<1
	goto d
e:
	if j != 8709 {
		c = b
		goto a
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if s != 8709 {
		c = b
		goto a
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if t != 8709 {
		c = b
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	return base.B2i32(u == 0)
}
func Fn27081(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn27129(m *base.Module, l0 int32) {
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
	Fn27114(m, l0)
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
	Fn27109(m, l0, 1)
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
	s = Fn27110(m, l0)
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
	p = Fn27112(m, l0)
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
func Fn27700(m *base.Module, l0 int32) {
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
	y = Fn27676(m, l0, 0, 0, 5)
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
	Fn28045(m, l0)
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
	o = Fn27677(m, l0)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto i
	}
b:
	return
j:
	Fn27719(m, l0)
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
	Fn27700(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn27972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	V = 25711912
	W = *(*int32)(unsafe.Add(a, _consts[143]))
	if W != V {
		goto f
	}
g:
	p = *(*int32)(unsafe.Add(a, _consts[144]))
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
	ad = Fn28033(m, b, c, 0)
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
	Fn27835(m)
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
	af = Fn27957(m, l3)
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
