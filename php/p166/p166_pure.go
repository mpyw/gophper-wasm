//go:build !arm64 && !amd64

package p166

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p165"
	"unsafe"
)

func Fn188(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, y, z, n, o, A, B, C, p, q, c, D, E, r int32
	var f, F, g, G, H, h, I int32
	var s, e, J, K, i, j, d, L, k, t, u, l, v int64
	w = m.G0
	b = w - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	n = 16
	*(*int32)(unsafe.Add(a, uint32(b+n))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	if y == 8 {
		goto c
	}
	o = 0
d:
	A = Fn9561(m, x, o, 8701630, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != -1 {
		goto e
	}
f:
	m.G0 = b + 48
	return
c:
	o = l0 + n
	goto d
a:
	return
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	p = *(*int32)(unsafe.Add(a, uint32(C)))
	q = p - 8
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	if c == 0 {
		goto g
	}
	s = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	e = int64(*(*int32)(unsafe.Add(a, uint32(b)+40)))
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	J = int64(*(*int32)(unsafe.Add(a, uint32(b)+36)))
	K = int64(*(*int32)(unsafe.Add(a, uint32(b)+32)))
	base.MemoryFill(m, c+72, int32(0), int32(104))
	i = base.I64_rem_s(e, int64(100))
	j = base.I64_rem_s(e, int64(400))
	if e&3 == 0 {
		goto h
	}
i:
	f = 9365792
b:
	d = 7
	L = int64(*(*int32)(unsafe.Add(a, uint32(f)+4)))
	k = 63
	t = i>>(uint(k)%64)&100 + i
	F = base.I32_div_u_s(base.I32_wrap_i64(j>>(uint(k)%64)&400+j)&65535, int32(100))
	u = base.I64_rem_s(L+(t+int64(uint64(t)>>2)-base.I64_extend_i32_u(F<<1))+d, d)
	l = u>>(uint(k)%64)&d + u
	if 4 < l {
		goto j
	}
	v = l
k:
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+88)) = J*d + K - v - 7
	Fn338(m, g, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	goto f
g:
	D = *(*int32)(unsafe.Add(a, uint32(p)+16))
	Fn146(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto l
h:
	r = 9365728
	if i != 0 {
		f = r
		goto b
	}
	if j == 0 {
		f = r
		goto b
	}
	goto i
j:
	v = l - d
	goto k
}
func Fn736(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, t, b, h, u, i, v, j, f, w, x, k, y, z, l, n int32
	var o, p, A, B, q, C, r, D, E, F, g, G, c, d, H, s int32
	var I int32
	e = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	h = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != h {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 4 {
		goto e
	}
	k = 1
	y = Fn9548(m, f, b+12, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
	l = 9
	n = f
	o = k
f:
	p = 0
	Fn9525(m, l, o, p, p, n)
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
		goto g
	}
h:
	r = 0
	Fn11869(m, r, 8915086, r)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
d:
	i = 1
	Fn9524(m, i, i)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		l = h
		n = e
		o = e
		goto f
	}
a:
	return
e:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	goto c
i:
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = Fn19926(m, E, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if g == 0 {
		goto j
	}
	c = Fn27955(m, g)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	s = d + 16
	if c != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(c+s))) = uint8(I)
	goto b
g:
	q = *(*int32)(unsafe.Add(a, uint32(j-20)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if C != 0 {
		goto i
	}
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	base.MemoryCopy(m, s, g, c)
	goto l
}
func Fn766(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, b, p, q, r, s, e, t, f, g, u, h, i, c, v int32
	var j, w, x, k, l, y, z, d, A, B, C, D, E, F, G, H int32
	_, _ = B, G
	n = 0
	o = m.G0
	b = o - 8224
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(n)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8220
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8216
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	q = Fn9560(m, p, 8989352, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if s != 0 {
		goto c
	}
	e = 8
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if f == 0 {
		goto e
	}
	h = f
f:
	i = 0
	c = Fn812(m, i, t, 8990680, e, i, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	j = Fn11253(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	Fn11262(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = b + 16
	l = 0
	base.MemoryFill(m, k, l, int32(8192))
	y = Fn9244(m, c, k, 8191, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto h
	}
i:
	G = Fn9230(m, c, 3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = b + 8224
	return
a:
	return
c:
	e = 9
	goto d
e:
	g = Fn9266(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = g
	h = g
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	d = 0
j:
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	if A != 0 {
		goto k
	}
	Fn9584(m, l1, d, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn9244(m, c, b+16, 8191, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		d = d + 1
		goto j
	}
	goto i
k:
	B = Fn9230(m, c, 3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var F, b, n, G, H, I, o, J, h, i, p, q, r, d, s, K int32
	var j, L, N, O, t, e, f, P, u, Q, R, S, T, U, V, W int32
	var v, X, Y, Z, aa, ab, ac, c, w, x, y, ad, ae, af, z, ag int32
	var k, l, A, B, C, g, D, E int32
	_ = N
	F = m.G0
	b = F - 16
	m.G0 = b
	n = 1
	G = *(*int32)(unsafe.Add(a, _consts[4]))
	if l1 == G {
		d = n
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = H + I
	if o == 0 {
		d = n
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = J
	i = o - 1
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	q = base.B2i32(p == 0)
	if p != 0 {
		d = q
		goto b
	}
	r = 1
	if i != 0 {
		h = h + r
		i = i - r
		goto e
	}
	d = q
b:
	if d != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = j
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L + 1
	N = Fn881(m, l0, l1, b+12, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = l4 + K
	if uint32(t) < uint32(s) {
		goto f
	}
	e = t
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l2 != 0 {
		goto h
	}
	v = Fn899(m, f, l1, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn890(m, b+12)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	Z = Fn906(m, l0, v, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn890(m, l3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = Z
	Fn890(m, b+12)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
i:
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(l4) < uint32(w) {
		goto j
	}
	x = w
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	y = 1
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	if c == ad {
		g = y
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = ae + af
	if z == 0 {
		g = y
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = ag
	l = z - 1
l:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	B = base.B2i32(A == 0)
	if A != 0 {
		g = B
		goto c
	}
	C = 1
	if l != 0 {
		k = k + C
		l = l - C
		goto l
	}
	g = B
c:
	if g == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = E
d:
	m.G0 = b + 16
	return d ^ 1
a:
	return 0
f:
	e = s
	goto g
h:
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P + 1
	u = Fn899(m, f, l1, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn890(m, b+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	S = Fn906(m, l0, u, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn890(m, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = S
	Fn890(m, b+12)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn890(m, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	goto i
j:
	x = l4
	goto k
}
func Fn938(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, c, f, g, h, q, i, r, s, t, j, k, u int32
	var l, d, e, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	n = m.G0
	b = n - 32
	m.G0 = b
	o = Fn11253(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	c = l0 << 5
	f = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	g = f + 1
	h = Fn11256(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	i = Fn11256(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	Fn11262(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn11262(m, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 1
	if f <= j {
		goto b
	}
	k = f
c:
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	l = 0
	d = 4
d:
	e = l + 1
	v = *(*int32)(unsafe.Add(a, uint32(d+u)))
	Fn9584(m, b+16, e, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	y = *(*int32)(unsafe.Add(a, uint32(x+d)))
	Fn9584(m, b, e, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e != k {
		l = e
		d = d + 4
		goto d
	}
	Fn9579(m, l1, 8534906, 6, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn9579(m, l1, 8534900, 12, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	Fn9572(m, l1, 8734263, 14, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	Fn9577(m, l1, 8822914, 7, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	Fn9577(m, l1, 8704747, 9, G)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
b:
	k = j
	goto c
}
func Fn1011(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var q int64
	var d, b, e, i, r, f, s, c, t, u, g, v, w, h, x, y int32
	var j, z, k, A, B, C, l, D, E, n, F, o, G, p int32
	q = l1
	d = m.G0
	b = d + -64
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e == 0 {
		goto d
	}
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+456)) = uint8(i)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+504))
	*(*int32)(unsafe.Add(a, uint32(l0)+504)) = r + i
	f = 4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(q)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 504
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if s&f == 0 {
		h = e
		goto b
	}
	c = Fn9469(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	base.MemoryCopy(m, c, u, int32(156))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if v&64 != 0 {
		h = c
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = w + 1
	h = c
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	j = 0
	Fn10032(m, h, x, y, b, 3, d+-48, j, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+456)) = uint8(k)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if A == k {
		goto e
	}
	Fn981(m, l0, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if C == 4 {
		goto f
	}
	Fn11871(m, 9085952, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	n = 2
g:
	Fn11796(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = n
h:
	Fn11796(m, d+-48)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = o
i:
	m.G0 = b - -64
	return p
d:
	p = 2
	goto i
a:
	return 0
e:
	o = 2
	goto h
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(l) < 3 {
		n = l
		goto g
	}
	Fn11873(m, 9085952, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1042(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, S, c, A, T, B, U, C, d, b, V, k, e, W, D, X int32
	var l, n, E, F, G, f, H, g, I, Y, o, h, Z, J, aa, ab int32
	var K, L, p, q, i, ac, N, ad, ae, af, ag, O, r, P, s, Q int32
	var t, ah, u, R, ai, v, w, x, y, z, aj int32
	_ = af
	j = 0
	S = m.G0
	c = S - 16
	m.G0 = c
	A = 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T != A {
		goto f
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[11]))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 8 {
		goto g
	}
	u = b
h:
	R = 1
	if u == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = R
	w = 3
	x = d
	y = ai + 16
	z = 0
c:
	Fn9525(m, w, v, y, z, x)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	return
f:
	B = 1
	Fn9524(m, B, B)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		C = 0
		v = C
		w = A
		x = j
		y = j
		z = C
		goto c
	}
a:
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		o = k
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if e == b {
		o = k
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if W&1 != 0 {
		goto j
	}
	G = e
k:
	f = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = base.B2i32(f == b)
	if f == b {
		g = H
		goto b
	}
	if f != 0 {
		G = f
		goto k
	}
	g = H
b:
	I = g
l:
	if I == 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	o = Y
e:
	h = o - 52
	Z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	J = Fn11256(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	Fn11262(m, J)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	K = c + 12
	if K != 0 {
		goto n
	}
	L = h + 24
o:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(L))) = p
	if p != 0 {
		goto p
	}
	q = 0
q:
	if q == 0 {
		goto d
	}
	i = q
r:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if ac != 0 {
		goto s
	}
t:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = Fn11300(m, ae, i)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	O = c + 12
	if O != 0 {
		goto u
	}
	r = h + 24
v:
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	if P == 0 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto x
	}
	Q = 0
y:
	t = Q
z:
	if t != 0 {
		i = t
		goto r
	}
	goto d
m:
	ah = *(*int32)(unsafe.Add(a, _consts[11]))
	u = ah
	goto h
j:
	D = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if D == 0 {
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+288))
	l = X
	n = D - 1
B:
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	F = base.B2i32(E == b)
	if E == b {
		g = F
		goto b
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto B
	}
	g = F
	goto b
A:
	I = 0
	goto l
n:
	L = K
	goto o
p:
	q = p + 8
	goto q
s:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
	goto t
u:
	r = O
	goto v
w:
	t = 0
	goto z
x:
	Q = s + 8
	goto y
i:
	v = R
	w = 9
	x = d
	y = j
	z = 18
	goto c
}
func Fn1100(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, o, p, q, i, r, b, s, j, t, u, v, w, x, y int32
	var k, e, z, A, f, g, l, B, h, C, D int32
	var d int64
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	p = Fn9560(m, o, 8495975, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	b = m.T0[r].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
	k = 0
g:
	e = k
b:
	if e == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = A - 16
	g = 0
	if f == g {
		h = g
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == 0 {
		h = g
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	h = B
d:
	if h != 0 {
		goto i
	}
e:
	Fn392(m, f, e, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	return
a:
	return
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23247727
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8
	if i != 0 {
		goto j
	}
k:
	u = *(*int32)(unsafe.Add(a, _consts[13]))
	if u == 0 {
		e = b
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	if v == 0 {
		e = b
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[14]))
	m.T0[w].(func(*base.Module, int32))(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = b
	goto b
l:
	Fn12410(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	goto g
j:
	j = Fn12622(m, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if j == 0 {
		goto l
	}
	goto k
h:
	Fn1201(m, 11, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
i:
	Fn397(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1129(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, C, c, n, D, o, E, d, F, G, p, q, H, r, s, t int32
	var u, I, e, v, f, w, J, K, L, g, b, x, y, h, N, i int32
	var z, O, P, Q, R, S, j, T, U, V, A, W, X, Y, B, Z int32
	var aa, k, ab, ac int32
	l = 0
	C = m.G0
	c = C - 16
	m.G0 = c
	n = 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != n {
		goto e
	}
	d = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 6 {
		goto f
	}
	p = 1
	q = Fn9542(m, d, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if q != 0 {
		e = q
		goto c
	}
	r = 9
	s = d
	t = p
	u = 4
g:
	Fn9525(m, r, t, 0, u, s)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = v - 16
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	b = e + 16
	if b == 0 {
		goto i
	}
	x = 1
	y = 0
	h = Fn12257(m, b, -1, y)
	a = m.M
	if h == y {
		i = x
		goto d
	}
	if b == h {
		i = x
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = base.B2i32(N&255 != 0)
d:
	z = i
j:
	if z != 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if P == 13 {
		goto l
	}
	B = 0
	Z = Fn12429(m, g, B, b, B)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	k = Z
m:
	if k == 0 {
		goto n
	}
	Fn1506(m, k, l1, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	o = 1
	Fn9524(m, o, o)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		r = n
		s = l
		t = l
		u = 0
		goto g
	}
a:
	return
f:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	e = G
	goto c
h:
	J = *(*int32)(unsafe.Add(a, uint32(v)+16))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	Fn11869(m, 0, 9034556, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
i:
	z = -1
	goto j
k:
	Fn1201(m, 5, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
l:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = Fn11702(m, b, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn1342(m, R+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if j != 0 {
		goto o
	}
	A = b
p:
	W = Fn12431(m, g, U, A, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn9438(m, j)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = W
	goto m
o:
	A = j
	goto p
n:
	Fn1201(m, 11, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1160(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, n, b, o, p, q, r, s, d, e, t, u, v, f, g, h int32
	var i, j, w, x, y, z, k, A, B, C, D, E, l, F, G int32
	_ = y
	c = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 36
	p = Fn9560(m, o, 8701602, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if r == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if e == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = d - 12
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h != 0 {
		goto e
	}
f:
	j = 9908232
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if x&4 != 0 {
		goto h
	}
	k = c
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	B = *(*int32)(unsafe.Add(a, uint32(f)+60))
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	l = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, f, w&1, B)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if G&4 != 0 {
		goto j
	}
k:
	if l == -1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
b:
	m.G0 = b + 48
	return
a:
	return
c:
	Fn9538(m, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
d:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	Fn11869(m, 0, 9034556, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
e:
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i != 0 {
		j = i
		goto g
	}
	goto f
h:
	y = 25695184
	z = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = 1
	k = z
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[15])) = k
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn1198(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, t, u, v, w, x, h, i, f, y, j, z, k, A, B, l int32
	var d, n, o, p, b, c, C, q, D, E, F, G, e, H, r, s int32
	g = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	u = *(*int32)(unsafe.Add(a, uint32(t-16)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+36))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+21)))
	if w == g {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	i = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if i != 0 {
		goto e
	}
	s = g
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	return
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if y != 2 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(h-12)))
	if j == 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if z != 2 {
		goto a
	}
	k = Fn1361(m, f, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if B&64 != 0 {
		goto g
	}
	l = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	return
a:
	d = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d == 0 {
		goto i
	}
	n = Fn27955(m, d)
	a = m.M
	o = 0
	if o < n {
		goto j
	}
	p = o
k:
	b = p
l:
	if 2 <= uint32(b) {
		goto m
	}
	if b == 0 {
		goto n
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	G = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[17])))
	e = G
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if H&64 != 0 {
		goto o
	}
	r = 262
p:
	s = r
	goto f
b:
	return
g:
	l = 6
	goto h
i:
	b = 0
	goto l
j:
	p = n
	goto k
m:
	c = Fn9488(m, b, 1, 24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	q = c + 16
	if b != 0 {
		goto q
	}
r:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(b+q))) = uint8(D)
	e = c
	goto c
q:
	base.MemoryCopy(m, q, d, b)
	goto r
n:
	E = *(*int32)(unsafe.Add(a, _consts[16]))
	e = E
	goto c
o:
	r = 6
	goto p
}
func Fn1237(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, E, F, G, c, j, p, H, I, J, d, q, r, s, t int32
	var K, f, L, N, u, O, k, v, l, n, w, P, x, g, o, Q int32
	var y, e, R, S, z, A, h, B, T, C, i, U, V, W int32
	D = m.G0
	b = D - 48
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 36
	F = Fn9560(m, E, 8580226, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F == -1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = c - 16
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	if p == 0 {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(c-12)))
	if q == 0 {
		goto j
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+24)))
	s = 2
	t = base.B2i32(r == s)
	if r != s {
		f = t
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if K != 0 {
		f = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	f = 1
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	N = *(*int32)(unsafe.Add(a, uint32(b)+36))
	u = Fn12483(m, d, L, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if u == 0 {
		goto k
	}
	Fn1506(m, u, l1, j)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
a:
	m.G0 = b + 48
	return
c:
	return
i:
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	Fn11869(m, 0, 9034556, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	goto a
j:
	f = 0
	goto d
k:
	if f != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+36))
	v = 9212347
	if k == v {
		goto l
	}
	if k == 0 {
		goto m
	}
	l = k
	n = v
n:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if w != P {
		goto o
	}
	x = 1
	if w != 0 {
		l = l + x
		n = n + x
		goto n
	}
	g = 1
e:
	if g == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if d == 0 {
		goto b
	}
	if o != 0 {
		goto p
	}
q:
	y = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if y == 0 {
		goto b
	}
	e = y
r:
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if R != 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if S == 0 {
		goto f
	}
	i = e
g:
	if i == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
	Fn1554(m, d, i, l1, j)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	goto a
l:
	g = 1
	goto e
m:
	g = 0
	goto e
o:
	g = 0
	goto e
b:
	i = 0
	goto g
s:
	A = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if A == 0 {
		goto b
	}
	h = A
t:
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if B == 0 {
		goto h
	}
	T = Fn12625(m, o, B)
	a = m.M
	if T == 0 {
		goto h
	}
	i = h
	goto g
p:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if Q != 0 {
		goto s
	}
	goto q
f:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z != 0 {
		e = z
		goto r
	}
	goto b
h:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if C != 0 {
		h = C
		goto t
	}
	goto b
	goto b
}
func Fn1574(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, o, p, q, i, r, b, s, j, t, u, v, w, x, y int32
	var k, e, z, A, f, g, l, B, h, C, D int32
	var d int64
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	p = Fn9560(m, o, 8495975, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	b = m.T0[r].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
	k = 0
g:
	e = k
b:
	if e == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = A - 16
	g = 0
	if f == g {
		h = g
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == 0 {
		h = g
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	h = B
d:
	if h != 0 {
		goto i
	}
e:
	Fn392(m, f, e, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	return
a:
	return
f:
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
	if i != 0 {
		goto j
	}
k:
	u = *(*int32)(unsafe.Add(a, _consts[13]))
	if u == 0 {
		e = b
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	if v == 0 {
		e = b
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[14]))
	m.T0[w].(func(*base.Module, int32))(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = b
	goto b
l:
	Fn12410(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	goto g
j:
	j = Fn12622(m, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if j == 0 {
		goto l
	}
	goto k
h:
	Fn1201(m, 11, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
i:
	Fn397(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1946(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, G, b, u, H, v, I, w, d, c, J, j, e, K, x, L int32
	var k, l, y, z, A, f, B, g, C, N, n, D, h, O, P, Q int32
	var R, E, S, T, U, V, W, X, Y, Z, aa, ab, ac, o, F, ad int32
	var p, q, r, s, t, ae int32
	i = 0
	G = m.G0
	b = G - 16
	m.G0 = b
	u = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != u {
		goto e
	}
	d = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[18]))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 8 {
		goto f
	}
	o = c
g:
	F = 1
	if o == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = F
	q = 3
	r = d
	s = ad + 16
	t = 0
c:
	Fn9525(m, q, p, s, t, r)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
i:
	m.G0 = b + 16
	return
e:
	v = 1
	Fn9524(m, v, v)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		w = 0
		p = w
		q = u
		r = i
		s = i
		t = w
		goto c
	}
a:
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		n = j
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if e == c {
		n = j
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if K&1 != 0 {
		goto j
	}
	A = e
k:
	f = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(f == c)
	if f == c {
		g = B
		goto b
	}
	if f != 0 {
		A = f
		goto k
	}
	g = B
b:
	C = g
l:
	if C == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	n = N
d:
	D = 8
	h = *(*int32)(unsafe.Add(a, uint32(n-D)))
	O = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = O
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b+D))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b+4))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	E = Fn11253(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	Fn11262(m, E)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9580(m, l1, 0, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9580(m, l1, 1, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9580(m, l1, 2, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9580(m, l1, 3, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto i
m:
	ac = *(*int32)(unsafe.Add(a, _consts[18]))
	o = ac
	goto g
j:
	x = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if x == 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+288))
	k = L
	l = x - 1
o:
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	z = base.B2i32(y == c)
	if y == c {
		g = z
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto o
	}
	g = z
	goto b
n:
	C = 0
	goto l
h:
	p = F
	q = 9
	r = d
	s = i
	t = 18
	goto c
}
func Fn2122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var e, q, c, a, f, r, g, h, z, s, i, j, t, k, l, A int32
	var u, n, d, o, v, w, x, p, y int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[23])))
	if 2 <= e {
		goto b
	}
	if l3 < l2 {
		goto c
	}
	w = l2
d:
	if l2 < l3 {
		goto e
	}
	x = l2
f:
	p = w
g:
	Fn2115(m, l0, l1, p, l4)
	b = m.M
	y = p + 1
	if x+1 != y {
		p = y
		goto g
	}
a:
	return
b:
	q = int32(uint32(e) >> 1)
	c = l1 + e + (q ^ -1)
	a = l1 - q
	if l2 != l3 {
		goto h
	}
	if a == c {
		Fn2115(m, l0, a, l3, l4)
		b = m.M
		return
	}
h:
	if l2 < l3 {
		goto i
	}
	f = l3
j:
	r = 0
	if r < f {
		goto k
	}
	g = r
l:
	if l3 < l2 {
		goto m
	}
	h = l3
n:
	z = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	s = z - 1
	if h < s {
		goto o
	}
	i = s
p:
	if i < g {
		goto a
	}
	if a < c {
		goto q
	}
	j = c
r:
	t = 0
	if t < j {
		goto s
	}
	k = t
t:
	if c < a {
		goto u
	}
	l = c
v:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	u = A - 1
	if l < u {
		goto w
	}
	n = u
x:
	if n < k {
		goto a
	}
	d = g
y:
	o = k
z:
	Fn2115(m, l0, o, d, l4)
	b = m.M
	v = o + 1
	if n+1 != v {
		o = v
		goto z
	}
	if d < i {
		d = d + 1
		goto y
	}
	goto a
i:
	f = l2
	goto j
k:
	g = f
	goto l
m:
	h = l2
	goto n
o:
	i = h
	goto p
q:
	j = a
	goto r
s:
	k = j
	goto t
u:
	l = a
	goto v
w:
	n = l
	goto x
c:
	w = l3
	goto d
e:
	x = l3
	goto f
}
func Fn2123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var e, q, c, a, f, r, g, h, z, s, i, j, t, k, l, A int32
	var u, n, d, o, v, w, x, p, y int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[23])))
	if 2 <= e {
		goto b
	}
	if l3 < l2 {
		goto c
	}
	w = l2
d:
	if l2 < l3 {
		goto e
	}
	x = l2
f:
	p = w
g:
	Fn2115(m, l0, p, l1, l4)
	b = m.M
	y = p + 1
	if x+1 != y {
		p = y
		goto g
	}
a:
	return
b:
	q = int32(uint32(e) >> 1)
	c = l1 + e + (q ^ -1)
	a = l1 - q
	if l2 != l3 {
		goto h
	}
	if a == c {
		Fn2115(m, l0, l3, a, l4)
		b = m.M
		return
	}
h:
	if l2 < l3 {
		goto i
	}
	f = l3
j:
	r = 0
	if r < f {
		goto k
	}
	g = r
l:
	if l3 < l2 {
		goto m
	}
	h = l3
n:
	z = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	s = z - 1
	if h < s {
		goto o
	}
	i = s
p:
	if i < g {
		goto a
	}
	if a < c {
		goto q
	}
	j = c
r:
	t = 0
	if t < j {
		goto s
	}
	k = t
t:
	if c < a {
		goto u
	}
	l = c
v:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	u = A - 1
	if l < u {
		goto w
	}
	n = u
x:
	if n < k {
		goto a
	}
	d = g
y:
	o = k
z:
	Fn2115(m, l0, d, o, l4)
	b = m.M
	v = o + 1
	if n+1 != v {
		o = v
		goto z
	}
	if d < i {
		d = d + 1
		goto y
	}
	goto a
i:
	f = l2
	goto j
k:
	g = f
	goto l
m:
	h = l2
	goto n
o:
	i = h
	goto p
q:
	j = a
	goto r
s:
	k = j
	goto t
u:
	l = a
	goto v
w:
	n = l
	goto x
c:
	w = l3
	goto d
e:
	x = l3
	goto f
}
func Fn2405(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, w, b, x, h, y, i, z, d, A, B, j, k, C, l, n int32
	var o, p, D, e, q, E, F, G, H, I, J, f, r, K, s, L int32
	var t, N, O, P, u, g, Q, R, S, T, U, v int32
	_ = E
	c = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	Fn2371(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != h {
		goto d
	}
	d = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto e
	}
	j = 1
	k = Fn9542(m, d, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k != 0 {
		e = k
		goto c
	}
	l = 9
	n = d
	o = j
	p = 4
f:
	Fn9525(m, l, o, 0, p, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	v = -1
g:
	m.G0 = b + 16
	return v
a:
	return 0
c:
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 157 <= uint32(q) {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = f - 16
	Fn2371(m, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = f - 8
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	if L != 0 {
		goto i
	}
	if q != 0 {
		goto j
	}
	O = Fn2382(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	u = O
k:
	g = f - 12
	Q = Fn24939(m, u, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Q
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[24])) = S
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if T <= 0 {
		v = 0
		goto g
	}
	Fn2379(m, r, 8587498)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
d:
	i = 1
	Fn9524(m, i, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = h
	n = c
	o = c
	p = 0
	goto f
e:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	e = B
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = 156
	E = Fn11843(m, b+12, 0, 8517996, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn2376(m, 1, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
i:
	t = 0
	Fn11869(m, t, 8905416, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
j:
	u = e + 16
	goto k
}
func Fn2455(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, h, o, b, p, q, r, i, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, j, d, H, I, J, K, L, N int32
	var O, P, Q, k, e, l, R, S, T, U, V, W, X, Y, Z, n int32
	var aa, g int32
	_, _ = s, R
	f = m.G0
	c = f + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	h = Fn26126(m, l2, f+-4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if b == -122 {
		goto g
	}
	if b <= 0 {
		goto e
	}
	if l0 != 0 {
		goto h
	}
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
	k = 9005711
q:
	e = k
b:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	l = 0
	R = Fn11843(m, f+-8, l, 8578812, f+-48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+60))
	U = *(*int32)(unsafe.Add(a, uint32(c)+56))
	Fn2376(m, T, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+56))
	Fn9438(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = l
d:
	m.G0 = c - -64
	return g
a:
	return 0
e:
	if l0 != 0 {
		goto r
	}
s:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n != 0 {
		goto t
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	g = 1
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	p = Fn26134(m, h, f+-8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if 0 < r {
		goto u
	}
	i = p
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	s = Fn11843(m, f+-12, 0, 8567117, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+60))
	v = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Fn2376(m, u, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Fn9438(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
u:
	i = 9234736
	goto v
h:
	if uint32(b) <= 31 {
		goto w
	}
	if uint32(b+128) <= 8 {
		goto x
	}
	if uint32(b-65536) <= 34 {
		goto y
	}
	if uint32(b-65792) <= 32 {
		goto z
	}
	if uint32(b-66048) <= 13 {
		goto A
	}
	if uint32(b-66304) <= 21 {
		goto B
	}
	if uint32(b-66560) <= 8 {
		goto C
	}
	if b&-2 == 66816 {
		goto D
	}
	j = 9005711
E:
	d = j
c:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b
	Fn2451(m, l0, b, 8576972, f+-32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = 0
	goto d
w:
	z = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[25])))
	d = z
	goto c
x:
	A = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[26])))
	d = A
	goto c
y:
	B = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[27])))
	d = B
	goto c
z:
	C = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[28])))
	d = C
	goto c
A:
	D = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[29])))
	d = D
	goto c
B:
	E = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[30])))
	d = E
	goto c
C:
	F = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[31])))
	d = F
	goto c
D:
	G = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[32])))
	j = G
	goto E
i:
	I = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[25])))
	e = I
	goto b
j:
	J = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[26])))
	e = J
	goto b
k:
	K = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[27])))
	e = K
	goto b
l:
	L = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[28])))
	e = L
	goto b
m:
	N = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[29])))
	e = N
	goto b
n:
	O = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[30])))
	e = O
	goto b
o:
	P = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[31])))
	e = P
	goto b
p:
	Q = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[32])))
	k = Q
	goto q
r:
	Y = Fn2463(m, l0, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		g = 0
		goto d
	}
	goto s
t:
	Fn26128(m, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn2700(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, c, n, h, o, p, q, r, s, f, t, i, u, g, v int32
	var w, x, y, j, d, e, z, k, A, B, C int32
	_, _, _, _ = o, q, v, B
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	c = Fn11253(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	q = Fn11292(m, c, 8891910, 5, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0-16))))
	if s == 0 {
		goto d
	}
	f = l0 - 24
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0-15))))
	if t == 0 {
		g = f
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u + 1
	g = f
b:
	v = Fn11292(m, c, 8436020, 4, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(x-4)))
	j = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d = Fn27955(m, j)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	k = e + 16
	if d != 0 {
		goto e
	}
f:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	B = Fn11292(m, c, 8814154, 4, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
g:
	m.G0 = b + 16
	return c
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = Fn11292(m, c, 8891910, 5, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = b
	goto b
e:
	base.MemoryCopy(m, k, j, d)
	goto f
}
func Fn2859(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, x, b, y, g, h, i, z, d, A, B, j, k, C, l, e int32
	var D, n, o, E, F, p, q, r, s, t, u, v, G, H, f, I int32
	var J, K, L, w, N int32
	c = 0
	x = m.G0
	b = x - 16
	m.G0 = b
	Fn2371(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-3) <= 4294967293 {
		goto e
	}
	d = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto f
	}
	j = 1
	k = Fn9542(m, d, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k != 0 {
		l = k
		goto c
	}
	p = d
	q = j
	r = 4
g:
	s = 9
	t = r
	u = p
	v = q
h:
	Fn9525(m, s, v, 0, t, u)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return
a:
	return
b:
	I = Fn26507(m, f, l+16, b+8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[24])) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < L {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	goto d
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = H
	goto b
e:
	i = 1
	Fn9524(m, i, 2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	s = i
	t = 0
	u = c
	v = c
	goto h
c:
	if h == 1 {
		f = 0
		goto b
	}
	e = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 4 {
		goto k
	}
	o = 2
	E = Fn9548(m, e, b+12, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto j
	}
	p = e
	q = o
	r = 0
	goto g
f:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	l = B
	goto c
k:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	f = n
	goto b
i:
	w = 0
	Fn2372(m, w, w)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto d
}
func Fn2868(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, x, b, y, i, j, z, e, A, B, k, C, D, f, E, l int32
	var n, F, G, o, p, q, r, s, t, H, I, g, c, u, v, h int32
	var w int32
	d = 0
	x = m.G0
	b = x - 16
	m.G0 = b
	Fn2371(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 10
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-3) <= 4294967293 {
		goto d
	}
	e = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 4 {
		goto e
	}
	k = 1
	C = Fn9548(m, e, b+12, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		o = e
		p = k
		goto f
	}
g:
	if i == 1 {
		goto h
	}
	f = l0 - -64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 4 {
		goto i
	}
	n = 2
	F = Fn9548(m, f, b+8, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto j
	}
	o = f
	p = n
f:
	q = 9
	r = o
	s = p
k:
	t = 0
	Fn9525(m, q, s, t, t, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
l:
	m.G0 = b + 16
	return
a:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = 0
	v = base.I32_extend8_s(g)
	if 34 < uint32((v-2)&255) {
		h = u
		goto c
	}
	if uint32(v) <= uint32(c) {
		h = u
		goto c
	}
	if c <= 9 {
		w = c + 48
		goto m
	}
	h = c + 87
c:
	w = h
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	goto l
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = I
	goto b
d:
	j = 1
	Fn9524(m, j, 2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = j
	r = d
	s = d
	goto k
e:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	goto g
h:
	g = 10
	goto b
i:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	g = l
	goto b
}
func Fn2930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, H, c, b, I, J, g, i, K, f, j, q, r, d, s, L int32
	var h, N, O, P, t, u, v, w, x, k, Q, y, z, e, R, S int32
	var T, U, V, A, W, B, X, C int32
	var Y, Z, aa, ab, ac, l, D, n, E, F, G, o, ad, ae, af int64
	_ = U
	p = 0
	H = m.G0
	c = H - 160
	m.G0 = c
	b = c + 32
	base.MemoryFill(m, b, p, int32(128))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1 + l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0
	Y = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = Z
	aa = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = aa
	ab = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = ab
	I = Fn2914(m, c+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto d
	}
	C = 0
e:
	m.G0 = c + 160
	return C
a:
	return 0
d:
	g = c + 32
	i = c + 8
	K = *(*int32)(unsafe.Add(a, uint32(g)+68))
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	ac = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ac
	l = 1
	f = *(*int32)(unsafe.Add(a, uint32(g)+28))
	j = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(j) <= uint32(f) {
		o = l
		goto c
	}
	q = j - f
	r = q & 3
	if uint32(f-j) <= 4294967292 {
		goto f
	}
	w = f
	E = l
g:
	x = r
	k = w
	F = E
h:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	G = F + base.I64_extend_i32_u(base.B2i32(-65 < Q))
	y = 1
	z = x - y
	if z != 0 {
		x = z
		k = k + y
		F = G
		goto h
	}
	o = G
c:
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = o
	if l3&4194304 == 0 {
		goto i
	}
	e = Fn2931(m, c+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[37]))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = Fn9980(m, S, e+16, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if A&64 != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	B = W - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto b
	}
	if A&128 != 0 {
		goto j
	}
	Fn9438(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	C = -1
	goto e
f:
	d = f
	D = l
	s = q & -4
k:
	L = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	h = -65
	N = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	O = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	P = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	n = base.I64_extend_i32_u(base.B2i32(h < L)) + (base.I64_extend_i32_u(base.B2i32(h < N)) + (base.I64_extend_i32_u(base.B2i32(h < O)) + (D + base.I64_extend_i32_u(base.B2i32(h < P)))))
	t = 4
	u = d + t
	v = s - t
	if v != 0 {
		d = u
		D = n
		s = v
		goto k
	}
	if r == 0 {
		o = n
		goto c
	}
	w = u
	E = n
	goto g
i:
	ad = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, _consts[38])) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, _consts[39])) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, _consts[40])) = af
	goto b
j:
	Fn27978(m, e)
	a = m.M
	goto b
}
func Fn2973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, p, q, r, s, t, u, g, h, b, i, v, j, w, x, y int32
	var k, z, A, c, B, C, D, E, F, l, G, n, H, d, I, J int32
	var K, L, N, e, O, f, P int32
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = base.I32_rem_u_s(r, u)
	h = *(*int32)(unsafe.Add(a, uint32(t+g<<2)))
	if h != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn2963(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if d == 0 {
		e = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l3
	J = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, l2, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn2964(m, L, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = n
c:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(O+g<<2))) = e
	f = e
b:
	P = m.G0
	m.G0 = P + 32
	return f
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	b = h
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 17 <= uint32(i) {
		goto i
	}
	j = b
j:
	if l3 != i {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, j, l2, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
	f = b
	goto b
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn2963(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c != 0 {
		goto l
	}
m:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	f = l
	goto b
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	j = v
	goto j
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k != 0 {
		b = k
		goto h
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l3
	C = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l2, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn2964(m, E, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	f = c
	goto b
g:
	e = d
	goto c
}
func Fn3216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, j, w, k, x, l, n, o, p, e, d, f, b, g, q, h int32
	var y, i, r, s, t, u, v int32
	c = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	k = 1
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = x
	n = c
	o = j - k
	p = k
c:
	e = p
	d = l
	f = n
	b = o
a:
	if e == 0 {
		goto d
	}
	h = d + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	i = y | b<<8
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto e
	}
	if b&16777208 != 216 {
		v = i
		goto f
	}
	u = 220
	if b&u == u {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	if uint32(h) < uint32(l2) {
		goto h
	}
i:
	v = 3145727
f:
	return v
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = c
	n = w
	o = c
	p = 0
	goto c
j:
	e = 1
	d = g
	b = q
	goto a
h:
	e = 0
	f = h
	goto a
d:
	g = f + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(g) < uint32(l2) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = q + 1
	goto i
e:
	s = i - 56320
	if !(uint32(s) <= 1023) {
		*(*int32)(unsafe.Add(a, uint32(l1))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b + 1
		return 2097151
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	t = r<<10 + s - 56557568
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	return t
g:
	return 2097151
}
func Fn3217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, j, w, k, x, l, n, o, p, e, d, f, g, h, q, i int32
	var y, b, r, s, t, u, v int32
	c = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	k = 1
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = x
	n = c
	o = j - k
	p = k
c:
	e = p
	d = l
	f = n
	g = o
a:
	if e == 0 {
		goto d
	}
	i = d + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	b = y<<8 + g
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto e
	}
	if b&-2048 != 55296 {
		v = b
		goto f
	}
	u = 56320
	if b&u == u {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	if uint32(i) < uint32(l2) {
		goto h
	}
i:
	v = 3145727
f:
	return v
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = c
	n = w
	o = c
	p = 0
	goto c
j:
	e = 1
	d = h
	g = q
	goto a
h:
	e = 0
	f = i
	goto a
d:
	h = f + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(h) < uint32(l2) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = q + 1
	goto i
e:
	s = b - 56320
	if !(uint32(s) <= 1023) {
		*(*int32)(unsafe.Add(a, uint32(l1))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g + 1
		return 2097151
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	t = r<<10 + s - 56557568
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	return t
g:
	return 2097151
}
func Fn3341(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, g, o, p, q, r, s, t, u, v, w, x, y, z, A, d int32
	var h, B, i, C, j, k, D, E, F, b, c, G, e, H, I, f int32
	var J, K int32
	var l, L int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if 2 <= uint32(n) {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if d == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if E == 0 {
		goto b
	}
	Fn3348(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int64)(unsafe.Add(a, uint32(l0)+92))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = L
	G = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0
	H = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	f = Fn3361(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f != 0 {
		goto f
	}
g:
	return f
c:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+124)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l0 == o {
		goto h
	}
i:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = l
	goto d
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn2979(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Fn2979(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	Fn2971(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	Fn2971(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Fn2971(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	Fn2971(m, z)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto i
	}
a:
	return 0
j:
	Fn3349(m, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return i
e:
	h = Fn3346(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = h
	i = Fn3347(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if i != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	D = *(*int32)(unsafe.Add(a, uint32(k)+120))
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = D | 16
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4
	goto g
}
func Fn3371(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, l, n, d, e, o, b, x, p, y, q, f, r, s, g int32
	var h, t, c, z, u, A, v, i, w int32
	j = 60
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if k != j {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(s) < uint32(g+1) {
		goto c
	}
	v = j
	i = g
d:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(v)
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i + w
	return l1 + w
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2517
	return l1
b:
	l = 33
	if k != l {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(n) < uint32(d+1) {
		goto h
	}
	q = l
	f = d
i:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2523
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = f + r
	return l1 + r
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	o = n - e + 4097
	b = Fn3530(m, e, o)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = b + o
	p = b + (d - e)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = p
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	q = y
	f = p
	goto i
a:
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	t = s - h + 4097
	c = Fn3530(m, h, t)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = c
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c + t
	u = c + (g - h)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = u
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	v = A
	i = u
	goto d
}
func Fn3497(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, b, h, w, x, y, z, A, B, C, D, l, E, F, G, H int32
	var I, J, n, K, L, d, i, o, p, e, j, k, q, r, N, f int32
	var g, s, O, t, P, Q, u, R, S, T, U, c int32
	v = m.G0
	b = v - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	switch h - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto d
	case 3:
		goto i
	case 4:
		goto j
	default:
	}
	if h == 101 {
		goto k
	}
	if h != 138 {
		goto d
	}
	w = Fn3513(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
b:
	m.G0 = b + 16
	return c
e:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if S == 0 {
		goto l
	}
m:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(U)+144)) = 3
	c = 1
	goto b
c:
	c = 1
	goto b
d:
	Fn3467(m, l0, l1, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+88))
	n = Fn3354(m, l1, b+8, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = n
	if n != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = b + 8
	i = 0
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o == i {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	e = i
	j = i
	k = o
o:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j+p))))
	r = q - 9
	if 23 < uint32(r) {
		f = e
		g = k
		goto f
	}
	if int32(1)<<(uint(r)%32)&8388635 == 0 {
		f = e
		g = k
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(e+p))) = uint8(q)
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = e + 1
	g = N
f:
	s = j + 1
	if uint32(s) < uint32(g) {
		e = f
		j = s
		k = g
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
p:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if O != 0 {
		goto q
	}
	u = 0
r:
	if L == u {
		goto c
	}
	goto d
g:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+144)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto c
k:
	l = 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if E&l != 0 {
		goto s
	}
	F = Fn3505(m, l0, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = F
	goto b
j:
	Fn3467(m, l0, l1, 34)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
i:
	y = Fn3476(m, l0, l1, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if A == 0 {
		goto t
	}
u:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+144)) = 3
	c = 1
	goto b
a:
	return 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto u
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2620
	c = l
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto p
q:
	t = Fn3475(m, l0, b+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = t
	if t != 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = Q
	goto r
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto m
}
func Fn3612(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, v, b, j, w, k, x, g, y, z, l, n, A, o, p, q int32
	var r, B, s, f, C, t, D, h, E, c, F, G, d, e, H, u int32
	var I int32
	i = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	j = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != j {
		goto d
	}
	g = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 6 {
		goto e
	}
	l = 1
	n = Fn9542(m, g, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if n != 0 {
		s = n
		goto c
	}
	o = g
	p = 9
	q = l
	r = 4
f:
	Fn9525(m, p, q, 0, r, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	f = s + 16
	C = Fn27955(m, f)
	a = m.M
	t = Fn3935(m, f, C)
	a = m.M
	if t == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if h != 0 {
		goto h
	}
i:
	c = 0
j:
	if c != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	Fn8924(m, 0, 2, 9278145, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	k = 1
	Fn9524(m, k, k)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		o = i
		p = j
		q = i
		r = 0
		goto f
	}
a:
	return
e:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	s = z
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn9533(m, 1, 8683484, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
m:
	d = Fn27955(m, c)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	u = e + 16
	if d != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(d+u))) = uint8(I)
	goto b
h:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if E != 0 {
		c = h
		goto j
	}
	goto i
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if F != 0 {
		goto m
	}
	goto l
n:
	base.MemoryCopy(m, u, c, d)
	goto o
}
func Fn3713(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var a, g, c, h, i, j, q, r, l, s, n, k, o, p, t, d int32
	var e, b int32
	a = 0
	if l1 == a {
		goto d
	}
	g = l0 + l1
	c = l0
	h = a
e:
	i = c + 1
	j = int32(*(*uint8)(unsafe.Add(f, uint32(c))))
	if j == 27 {
		goto f
	}
	k = base.I32_extend8_s(j)
	if k&-2 == 14 {
		b = a
		goto a
	}
	if h != 3 {
		goto c
	}
	if 93 < uint32((k-33)&255) {
		goto c
	}
	if i == g {
		b = a
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(f, uint32(c)+1)))
	if 93 < uint32((o-33)&255) {
		b = a
		goto a
	}
	p = j*94 + o - 3102
	if 7840 < uint32(p) {
		b = a
		goto a
	}
	t = int32(*(*uint16)(unsafe.Add(f, uint32(p<<1)+uint32(_consts[41]))))
	if t == 0 {
		b = a
		goto a
	}
	d = c + 2
	e = 3
b:
	if uint32(d) < uint32(g) {
		c = d
		h = e
		goto e
	}
	b = base.B2i32(e == 0)
a:
	return b
d:
	return 1
f:
	if g-i < 2 {
		b = a
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(f, uint32(c)+1)))
	switch q - 36 {
	case 0:
		goto g
	default:
		b = a
		goto a
	case 4:
	}
	s = int32(*(*uint8)(unsafe.Add(f, uint32(c)+2)))
	n = c + 3
	switch s - 66 {
	case 0:
		goto h
	default:
		b = a
		goto a
	case 8:
		d = n
		e = 1
		goto b
	}
g:
	r = int32(*(*uint8)(unsafe.Add(f, uint32(c)+2)))
	if r&253 != 64 {
		b = a
		goto a
	}
	l = 3
	d = c + l
	e = l
	goto b
h:
	d = n
	e = 0
	goto b
c:
	if k < 0 {
		b = a
		goto a
	}
	d = i
	e = h
	goto b
}
func Fn3967(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, k, l, n, g, o, p, h, q, i, r, s, e, f, t int32
	var u, v, w, x, y, z, d, A, B, C, D, j, E, F, G, H int32
	var I int32
	_ = H
	c = m.G0
	b = c + -64
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + -8
	if l == 8 {
		goto c
	}
	g = 0
d:
	o = Fn9561(m, k, g, 8719011, c+-32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if h < 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(w) <= 1 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(d)+60))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if uint32(B) <= uint32(h) {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	G = *(*int32)(unsafe.Add(a, uint32(d)+72))
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, d, F)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b - -64
	return
c:
	g = l0 + 16
	goto d
a:
	return
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if q == 8 {
		goto i
	}
	i = 2
j:
	Fn9533(m, i, 9211118, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
i:
	i = 1
	goto j
f:
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	Fn11869(m, 0, 8914978, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	Fn11869(m, 0, 8893983, c+-48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if D == 8 {
		goto k
	}
	j = 2
l:
	Fn9533(m, j, 8481998, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
k:
	j = 1
	goto l
}
func Fn3995(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, e, o, p, q, c, d, r, s, t, u, v int32
	var w, x, f, y, g, z, A, h, B, C, D, E, F, G, i int32
	j = m.G0
	b = j - 80
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 72
	if l == 8 {
		goto c
	}
	e = 0
d:
	o = Fn9561(m, k, e, 8533135, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	d = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if d == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(u) <= 1 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if f < 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	D = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+76))
	F = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, f, B, C)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto h
	}
	i = 3
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
b:
	m.G0 = b + 80
	return
c:
	e = l0 + 16
	goto d
a:
	return
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	Fn11869(m, 0, 8914978, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if y == 8 {
		goto j
	}
	g = 2
k:
	Fn9533(m, g, 9211118, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
j:
	g = 1
	goto k
h:
	i = 2
	goto i
}
func Fn4008(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, k, l, n, f, o, p, q, d, e, r, s, t, u, v int32
	var w, x, y, g, z, A, B, h, C, D, E, F, i, G, j int32
	c = m.G0
	b = c + -64
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if l == 8 {
		goto c
	}
	f = 0
d:
	o = Fn9561(m, k, f, 9067766, c+-16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(u) <= 1 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(y)))
	if g == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(h)+856))
	D = *(*int32)(unsafe.Add(a, uint32(C)+96))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, h, c+-8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b - -64
	return
c:
	f = l0 + 16
	goto d
a:
	return
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	Fn11869(m, 0, 8914978, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	Fn11869(m, 0, 8893983, c+-48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	Fn11869(m, 0, 8893983, c+-32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	G = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if G&64 != 0 {
		goto i
	}
	j = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	goto b
i:
	j = 6
	goto j
}
func Fn4018(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, g, p, q, r, e, f, s, t, u, v, w int32
	var x, y, z, h, A, B, i, C, c, d, D, j, E int32
	k = m.G0
	b = k - 48
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if n == 8 {
		goto c
	}
	g = 0
d:
	p = Fn9561(m, l, g, 9067766, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(v) <= 1 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+116))
	i = m.T0[B].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = Fn27955(m, i)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(E)
b:
	m.G0 = b + 48
	return
c:
	g = l0 + 16
	goto d
a:
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	Fn11869(m, 0, 8914978, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(e)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
g:
	base.MemoryCopy(m, j, i, c)
	goto h
}
func Fn4070(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, f, h, i, s, t, u, v, j, k, w, l, n, x, y int32
	var z, o, A, B, g, C, d, e, D, p, q, E, b int32
	r = m.G0
	c = r - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto c
	}
d:
	i = -1
	if l2 != 0 {
		b = i
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	Fn11869(m, 0, 8914978, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	b = i
a:
	m.G0 = c + 32
	return b
e:
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(v) <= 1 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if l == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	A = *(*int32)(unsafe.Add(a, uint32(o)+856))
	B = *(*int32)(unsafe.Add(a, uint32(A)+108))
	g = m.T0[B].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if g != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	b = 0
	goto a
c:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if h != 0 {
		goto e
	}
	goto d
b:
	return 0
f:
	j = -1
	if l2 != 0 {
		b = j
		goto a
	}
	k = 0
	Fn11869(m, k, 8479398, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	b = j
	goto a
g:
	n = -1
	if l2 != 0 {
		b = n
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	Fn11869(m, 0, 8893983, c+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	b = n
	goto a
h:
	d = Fn27955(m, g)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	p = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	q = e + 16
	if d != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d+q))) = uint8(E)
	b = p
	goto a
i:
	base.MemoryCopy(m, q, g, d)
	goto j
}
func Fn4117(m *base.Module, l0 int32) int32 {
	a := m.M
	var bg, bh, n, bi, o, bj, Z, aa, bk, e, ab, bl, bm, G, H, bn int32
	var ac, I, ad, p, q, bo, ae, bp, bq, af, J, ag, K, r, br, ah int32
	var L, bs, ai, s, N, bt, aj, bu, bv, ak, t, al, bw, f, g, am int32
	var bx, O, an, ao, by, ap, bz, aq, ar, as, u, at, v, au, av, aw int32
	var ax, ay, az, b, c, aA, aB, aC, aD, aE, aF, aG, aH, aI, h, bA int32
	var aJ, bB, P, Q, aK, aL, aM, w, aN, x, aO, aP, i, bC, aQ, bD int32
	var R, S, aR, aS, aT, y, aU, z, aV, aW, j, bE, aX, bF, T, U int32
	var aY, aZ, a0, A, a1, B, a2, a3, k, bG, a4, bH, V, W, a5, a6 int32
	var a7, C, a8, D, a9, l, bI, ba, bJ, X, Y, bb, bc, bd, E, be int32
	var F, bf, d int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int64
	_, _ = bk, bl
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = Fn9485(m, (bg-int32(uint32(bh^-1)>>30)&1)<<4+56)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	o = l0
m:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bj != 1 {
		goto n
	}
o:
	aa = 0
	bk = 25538280
	e = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ab == aa {
		goto p
	}
	G = ab
q:
	H = *(*int32)(unsafe.Add(a, _consts[45]))
	bn = *(*int32)(unsafe.Add(a, _consts[46]))
	ac = *(*int32)(unsafe.Add(a, uint32(H+(bn|G)<<2)))
	if ac == -1 {
		goto r
	}
	I = ac + H
	ad = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if ad == e {
		K = I
		goto j
	}
	p = I
	q = ad
s:
	bo = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bo != G {
		goto b
	}
	if q == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ae != bp {
		goto b
	}
	bq = Fn27942(m, q+16, e+16, ae)
	a = m.M
	if bq == 0 {
		K = p
		goto j
	}
b:
	af = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if af == -1 {
		goto t
	}
	J = af + H
	ag = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if ag != e {
		p = J
		q = ag
		goto s
	}
	K = J
j:
	r = K
k:
	if r != 0 {
		goto u
	}
	ah = aa
v:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ah
	L = n + 8
	Fn11593(m, L, l0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto i
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = ai
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s == ai {
		goto c
	}
	N = n + 40
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if bt&2 == 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if aj == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, _consts[47]))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+aj)))
	ak = bv
w:
	t = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = t + s<<4
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bw != 1 {
		goto x
	}
	as = s & 3
	if as != 0 {
		goto y
	}
	ay = N
	az = t
z:
	if uint32((s-1)&268435455) < 3 {
		goto c
	}
	b = ay
	c = az
A:
	bM = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bN
	aA = 24
	bO = *(*int64)(unsafe.Add(a, uint32(c+aA)))
	*(*int64)(unsafe.Add(a, uint32(b+aA))) = bO
	aB = 16
	bP = *(*int64)(unsafe.Add(a, uint32(c+aB)))
	*(*int64)(unsafe.Add(a, uint32(b+aB))) = bP
	aC = 40
	bQ = *(*int64)(unsafe.Add(a, uint32(c+aC)))
	*(*int64)(unsafe.Add(a, uint32(b+aC))) = bQ
	aD = 32
	bR = *(*int64)(unsafe.Add(a, uint32(c+aD)))
	*(*int64)(unsafe.Add(a, uint32(b+aD))) = bR
	aE = 48
	bS = *(*int64)(unsafe.Add(a, uint32(c+aE)))
	*(*int64)(unsafe.Add(a, uint32(b+aE))) = bS
	aF = 56
	bT = *(*int64)(unsafe.Add(a, uint32(c+aF)))
	*(*int64)(unsafe.Add(a, uint32(b+aF))) = bT
	aG = -64
	aH = c - aG
	if aH != al {
		b = b - aG
		c = aH
		goto A
	}
c:
	aI = 25538328
	h = *(*int32)(unsafe.Add(a, _consts[44]))
	if l0 == h {
		d = aI
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bA&1 != 0 {
		goto B
	}
	aM = l0
C:
	w = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	aN = base.B2i32(w == h)
	if w == h {
		x = aN
		goto d
	}
	if w != 0 {
		aM = w
		goto C
	}
	x = aN
d:
	aO = x
D:
	if aO != 0 {
		d = aI
		goto a
	}
	aP = 25538436
	i = *(*int32)(unsafe.Add(a, _consts[48]))
	if l0 == i {
		d = aP
		goto a
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if bC&1 != 0 {
		goto E
	}
	aT = l0
F:
	y = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aU = base.B2i32(y == i)
	if y == i {
		z = aU
		goto e
	}
	if y != 0 {
		aT = y
		goto F
	}
	z = aU
e:
	aV = z
G:
	if aV != 0 {
		d = aP
		goto a
	}
	aW = 25538544
	j = *(*int32)(unsafe.Add(a, _consts[43]))
	if l0 == j {
		d = aW
		goto a
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if bE&1 != 0 {
		goto H
	}
	a0 = l0
I:
	A = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	a1 = base.B2i32(A == j)
	if A == j {
		B = a1
		goto f
	}
	if A != 0 {
		a0 = A
		goto I
	}
	B = a1
f:
	a2 = B
J:
	if a2 != 0 {
		d = aW
		goto a
	}
	a3 = 25538652
	k = *(*int32)(unsafe.Add(a, _consts[42]))
	if l0 == k {
		d = a3
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if bG&1 != 0 {
		goto K
	}
	a7 = l0
L:
	C = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	a8 = base.B2i32(C == k)
	if C == k {
		D = a8
		goto g
	}
	if C != 0 {
		a7 = C
		goto L
	}
	D = a8
g:
	a9 = D
M:
	if a9 != 0 {
		d = a3
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[49]))
	if l != l0 {
		goto N
	}
O:
	d = 25538760
a:
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = d
	return L
i:
	return 0
n:
	Z = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if Z != 0 {
		o = Z
		goto m
	}
	goto o
p:
	bl = Fn11765(m, e)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = bm
	goto q
r:
	r = 0
	goto k
t:
	r = 0
	goto k
u:
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	ah = br
	goto v
l:
	ak = l0 + 32
	goto w
x:
	f = N
	g = t
P:
	am = 4
	bx = *(*int32)(unsafe.Add(a, uint32(g+am)))
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	an = 8
	ao = *(*int32)(unsafe.Add(a, uint32(g+an)))
	*(*int32)(unsafe.Add(a, uint32(f+an))) = ao
	*(*int32)(unsafe.Add(a, uint32(f+am))) = bx
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if ao&65280 != 0 {
		goto Q
	}
R:
	ap = 12
	bz = *(*int32)(unsafe.Add(a, uint32(g+ap)))
	*(*int32)(unsafe.Add(a, uint32(f+ap))) = bz
	aq = 16
	ar = g + aq
	if ar != al {
		f = f + aq
		g = ar
		goto P
	}
	goto c
Q:
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = by + 1
	goto R
y:
	u = N
	at = as
	v = t
S:
	bK = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(u))) = bL
	au = 16
	av = u + au
	aw = v + au
	ax = at - 1
	if ax != 0 {
		u = av
		at = ax
		v = aw
		goto S
	}
	ay = av
	az = aw
	goto z
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if aJ == 0 {
		goto T
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	P = bB
	Q = aJ - 1
U:
	aK = *(*int32)(unsafe.Add(a, uint32(P)))
	aL = base.B2i32(aK == h)
	if aK == h {
		x = aL
		goto d
	}
	if Q != 0 {
		P = P + 4
		Q = Q - 1
		goto U
	}
	x = aL
	goto d
T:
	aO = 0
	goto D
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if aQ == 0 {
		goto V
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	R = bD
	S = aQ - 1
W:
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	aS = base.B2i32(aR == i)
	if aR == i {
		z = aS
		goto e
	}
	if S != 0 {
		R = R + 4
		S = S - 1
		goto W
	}
	z = aS
	goto e
V:
	aV = 0
	goto G
H:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if aX == 0 {
		goto X
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	T = bF
	U = aX - 1
Y:
	aY = *(*int32)(unsafe.Add(a, uint32(T)))
	aZ = base.B2i32(aY == j)
	if aY == j {
		B = aZ
		goto f
	}
	if U != 0 {
		T = T + 4
		U = U - 1
		goto Y
	}
	B = aZ
	goto f
X:
	a2 = 0
	goto J
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if a4 == 0 {
		goto Z
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	V = bH
	W = a4 - 1
aa:
	a5 = *(*int32)(unsafe.Add(a, uint32(V)))
	a6 = base.B2i32(a5 == k)
	if a5 == k {
		D = a6
		goto g
	}
	if W != 0 {
		V = V + 4
		W = W - 1
		goto aa
	}
	D = a6
	goto g
Z:
	a9 = 0
	goto M
N:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if bI&1 != 0 {
		goto ab
	}
	bd = l0
ac:
	E = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	be = base.B2i32(E == l)
	if E == l {
		F = be
		goto h
	}
	if E != 0 {
		bd = E
		goto ac
	}
	F = be
h:
	bf = F
ad:
	if bf == 0 {
		d = 25538864
		goto a
	}
	goto O
ab:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if ba == 0 {
		goto ae
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	X = bJ
	Y = ba - 1
af:
	bb = *(*int32)(unsafe.Add(a, uint32(X)))
	bc = base.B2i32(bb == l)
	if bb == l {
		F = bc
		goto h
	}
	if Y != 0 {
		X = X + 4
		Y = Y - 1
		goto af
	}
	F = bc
	goto h
ae:
	bf = 0
	goto ad
}
func Fn4119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, b, l, H, I, af, ag, n, o, ah, J, p, K, d, e, ai int32
	var L, aj, ak, N, q, O, r, s, P, t, Q, al, am, u, v, an int32
	var R, w, S, f, g, ao, T, ap, aq, U, x, V, y, h, ar, as int32
	var at, au, W, av, z, aw, ax, ay, A, X, az, aA, B, C, aB, Y int32
	var D, Z, i, j, aC, aa, aD, aE, ab, E, ac, F, k, aF, aG, aH int32
	var aI, ad, aJ, G, aK, aL, aM, aN, c int32
	_, _, _ = af, al, az
	ae = m.G0
	b = ae - 16
	m.G0 = b
	l = l0 - 4
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I == 0 {
		goto p
	}
	n = I
q:
	o = *(*int32)(unsafe.Add(a, uint32(H)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(o+(ah|n)<<2)))
	if J == -1 {
		goto r
	}
	p = J + o
	K = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if K == l1 {
		r = p
		goto f
	}
	d = p
	e = K
s:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ai != n {
		goto c
	}
	if e == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if L != aj {
		goto c
	}
	ak = Fn27942(m, e+16, l1+16, L)
	a = m.M
	if ak == 0 {
		r = d
		goto f
	}
c:
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if N == -1 {
		goto t
	}
	q = N + o
	O = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if O != l1 {
		d = q
		e = O
		goto s
	}
	r = q
f:
	s = r
g:
	if s != 0 {
		goto u
	}
	aM = Fn11584(m, l0, l1, l2, l3)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	c = base.B2i32(aM != 0)
b:
	m.G0 = b + 16
	return c
p:
	af = Fn11765(m, l1)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = ag
	goto q
r:
	s = 0
	goto g
t:
	s = 0
	goto g
u:
	P = 1
	switch l2 - P {
	case 0:
		goto v
	case 1:
		c = P
		goto b
	default:
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if A == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if X == 0 {
		goto w
	}
	B = X
x:
	C = *(*int32)(unsafe.Add(a, uint32(A)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(C+(aB|B)<<2)))
	if Y == -1 {
		goto y
	}
	D = Y + C
	Z = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if Z == l1 {
		F = D
		goto i
	}
	i = D
	j = Z
z:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aC != B {
		goto d
	}
	if j == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aa != aD {
		goto d
	}
	aE = Fn27942(m, j+16, l1+16, aa)
	a = m.M
	if aE == 0 {
		F = i
		goto i
	}
d:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ab == -1 {
		goto A
	}
	E = ab + C
	ac = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if ac != l1 {
		i = E
		j = ac
		goto z
	}
	F = E
i:
	k = F
j:
	if k == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, l0-8, b, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto B
	}
	c = 0
	goto b
v:
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	if t == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Q == 0 {
		goto C
	}
	u = Q
D:
	v = *(*int32)(unsafe.Add(a, uint32(t)+16))
	an = *(*int32)(unsafe.Add(a, uint32(t)+12))
	R = *(*int32)(unsafe.Add(a, uint32(v+(an|u)<<2)))
	if R == -1 {
		goto E
	}
	w = R + v
	S = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if S == l1 {
		y = w
		goto l
	}
	f = w
	g = S
F:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ao != u {
		goto e
	}
	if g == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if T != ap {
		goto e
	}
	aq = Fn27942(m, g+16, l1+16, T)
	a = m.M
	if aq == 0 {
		y = f
		goto l
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if U == -1 {
		goto G
	}
	x = U + v
	V = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if V != l1 {
		f = x
		g = V
		goto F
	}
	y = x
l:
	h = y
m:
	if h == 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, l0-8, b, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto H
	}
	c = 0
	goto b
n:
	aw = Fn11659(m, z)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn11796(m, z)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	c = aw
	goto b
H:
	z = b
	goto n
k:
	W = Fn11550(m, l0, l1, 3, l3, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if W != 25636024 {
		z = W
		goto n
	}
	c = 0
	goto b
C:
	al = Fn11765(m, l1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = am
	goto D
E:
	h = 0
	goto m
G:
	h = 0
	goto m
a:
	return 0
o:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	Fn11796(m, G)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	c = base.B2i32(aK != 1)
	goto b
B:
	G = b
	goto o
h:
	ad = Fn11550(m, l0, l1, 3, l3, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if ad != 25636024 {
		G = ad
		goto o
	}
	c = 0
	goto b
w:
	az = Fn11765(m, l1)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = aA
	goto x
y:
	k = 0
	goto j
A:
	k = 0
	goto j
}
func Fn4401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var v, c, b, w, x, y, z, A, e, B, C, p, D, f, g, h int32
	var i, E, j, k, l, q, r, s, n, t, o, u, F, d int32
	var G, H int64
	v = m.G0
	c = v - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w != 11 {
		goto d
	}
	G = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	H = *(*int64)(unsafe.Add(a, uint32(l1+19)))
	if G^8247308598697620849|(H^7453010373643565426) != 0 {
		goto d
	}
	x = Fn11550(m, b+88, l1, l2, l3, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
c:
	m.G0 = c + 16
	return d
d:
	z = Fn11694(m, l1, c+12, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 4 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if p <= 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = D
	g = 0
h:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == l1 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i == E {
		goto i
	}
j:
	u = g + 1
	if p != u {
		f = f + 12
		g = u
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 1
	d = l4
	goto c
a:
	return 0
g:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e < 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if B <= e {
		goto b
	}
	Fn4368(m, b, l4, e, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = l4
	goto c
k:
	Fn4368(m, b, l4, g, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l4 != 0 {
		d = l4
		goto c
	}
	goto b
e:
	goto k
i:
	j = 0
	if i == j {
		o = j
		goto f
	}
	k = h + 16
	l = l1 + 16
	q = i
l:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if r == s {
		goto m
	}
	o = r - s
f:
	if o == 0 {
		goto e
	}
	goto j
m:
	n = 1
	t = q - n
	if t != 0 {
		k = k + n
		l = l + n
		q = t
		goto l
	}
	o = j
	goto f
}
func Fn4477(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, o, d, y, U, V, W, e, X, b, Y, p, Z, aa, f, g int32
	var z, h, ab, q, ac, ad, ae, af, ag, ah, i, c, r, A, B, C int32
	var ai, D, E, F, G, H, s, I, J, K, L, aj, N, t, O, P int32
	var ak, al, j, Q, am, an, ao, k, ap, l, u, aq, v, w, ar, R int32
	var n, as, S, at, au, T int32
	x = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	y = 4
	if d == x {
		e = y
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+256))
	if U != 0 {
		e = y
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+260))
	if V != 0 {
		e = 1
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+264))
	e = W
c:
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	b = Fn27097(m, X, l1+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if b == 0 {
		goto i
	}
	if b == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = aa
k:
	if uint32(f-3) <= 4294967293 {
		goto l
	}
	ae = Fn27119(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = ae
	if f == 1 {
		goto m
	}
	P = x
n:
	Fn27076(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(al)))
	Q = 4
	if j == 0 {
		k = Q
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)+256))
	if am != 0 {
		k = Q
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)+260))
	if an != 0 {
		k = 1
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)+264))
	k = ao
d:
	if k != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(ap)+36))
	if l == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if u == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	v = aq << 1 & 8
	w = 24
	ar = *(*int32)(unsafe.Add(a, uint32(l)+16))
	R = u
	n = ar + ((w-v)*u + v) - w
o:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if as == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	at = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if at < 0 {
		goto e
	}
	Fn11499(m, S)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
e:
	T = R - 1
	if T != 0 {
		R = T
		n = n + (v - w)
		goto o
	}
b:
	return P
a:
	return 0
i:
	p = 0
	Fn4465(m, l0, p, 7, p, p, 8978074, 406)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return -1
j:
	f = 7
	goto k
l:
	g = 0
	if b == g {
		q = g
		goto f
	}
	z = b + 132
p:
	h = *(*int32)(unsafe.Add(a, uint32(z)))
	if h == 0 {
		q = g
		goto f
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(h)+4)))
	if 67 != ab {
		z = h
		goto p
	}
	q = h + 5
f:
	Fn4465(m, l0, g, f, q, 0, 8978074, 411)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn27076(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return -1
m:
	ag = Fn27120(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	i = ag
g:
	c = i + 1
	r = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	A = r & 255
	if A == 32 {
		i = c
		goto g
	}
	if 4294967290 < uint32(r-14) {
		i = c
		goto g
	}
	B = 1
	switch A - 43 {
	case 0:
		C = B
		goto h
	default:
	case 2:
		goto q
	}
	D = c - 1
	E = r
	F = B
r:
	G = 0
	H = E - 48
	if uint32(H) <= 9 {
		goto s
	}
	t = G
t:
	if F != 0 {
		goto u
	}
	O = t
v:
	P = O
	goto n
h:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	D = c
	E = ai
	F = C
	goto r
q:
	C = 0
	goto h
s:
	s = D + 1
	I = H
	J = G
w:
	K = 10
	L = J*K - I
	aj = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	N = aj - 48
	if uint32(N) < uint32(K) {
		s = s + 1
		I = N
		J = L
		goto w
	}
	t = L
	goto t
u:
	O = 0 - t
	goto v
}
func Fn4495(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, q, k, r, c, d, s, l, t, i, u, v, w, f, g int32
	var x, e, n, o, y, p, z, h, A, B, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = Fn27114(m, j, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = Fn27955(m, k)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	l = d + 16
	if c != 0 {
		goto d
	}
e:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c+l))) = uint8(t)
	i = q + l1*12
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = Fn27118(m, u, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = 0
	x = m.G0
	e = x - 16
	m.G0 = e
	if f == g {
		h = g
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = 0
	if base.B2i32(l1 < n)&base.B2i32(o <= l1) == o {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if p == 0 {
		h = g
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(p+l1*28)+24))
	h = z
b:
	m.G0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = Fn27117(m, A, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(D+l1<<2))) = B
	return 1
c:
	return 0
a:
	return 0
d:
	base.MemoryCopy(m, l, k, c)
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n - 1
	Fn27078(m, f+100, 8952559, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = g
	goto b
}
func Fn4810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, u, d, v, w, i, x, y, z, e, A, B int32
	var j, h, C, k, l, g, D, f, E, F, n, o, p, G, b int32
	_ = y
	q = m.G0
	c = q - 16
	m.G0 = c
	if l5 != 0 {
		goto e
	}
f:
	r = Fn27963(m, l0, 8620502)
	a = m.M
	s = Fn4827(m, l0, l1, l2, base.B2i32(r == 0), l3, l4, l5)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		goto g
	}
	if l5 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l5)))
	if u == 0 {
		goto c
	}
	b = -1
a:
	m.G0 = c + 16
	return b
e:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	goto f
b:
	return 0
g:
	b = 0
	goto a
c:
	d = -1
	v = Fn8907(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v != 0 {
		b = d
		goto a
	}
	i = Fn9264(m, l0, 8990680, 18, c+12, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if i == 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != 0 {
		goto i
	}
	k = l1
	l = l0
j:
	g = Fn4831(m, i, l, k, l2, l4, l5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 0 {
		b = g
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if E&64 != 0 {
		b = g
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	n = F - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		b = g
		goto a
	}
	o = f
	p = g
k:
	Fn9438(m, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	b = p
	goto a
h:
	if l3&8 == 0 {
		goto d
	}
	if l5 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	y = Fn11843(m, l5, 0, 9278974, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		b = d
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if A&64 != 0 {
		b = d
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	j = B - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j == 0 {
		o = e
		p = d
		goto k
	}
	b = d
	goto a
i:
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = C
	l = h + 16
	goto j
}
func Fn4835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var E, b, F, s, t, l, e, n, f, o, G, H, p, u, v, w int32
	var h, i, I, J, K, x, y, j, q, L, N, z, k, O, r, A int32
	var g, c, P, B, C, D, Q, R, S, T, d int32
	E = m.G0
	b = E - 16
	m.G0 = b
	if l5 != 0 {
		goto e
	}
f:
	F = Fn27955(m, l0)
	a = m.M
	if F != l1 {
		d = 0
		goto a
	}
	s = 9214035
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if t != 0 {
		goto g
	}
	w = s
h:
	h = w
	i = 0
b:
	I = Fn27806(m, i)
	a = m.M
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	K = Fn27806(m, J)
	a = m.M
	x = I - K
	if x != 0 {
		goto i
	}
	y = 7
j:
	j = l0 + y
	if x != 0 {
		goto k
	}
	q = l1 - 7
l:
	L = Fn4826(m, j, q, b+12, b+8, l3, l4, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if L != -1 {
		r = z
		goto d
	}
	if z == -1 {
		r = 0
		goto d
	}
	k = 0
	if l5 == k {
		d = k
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if O != 0 {
		d = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j
	d = k
a:
	m.G0 = b + 16
	return d
e:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	goto f
g:
	l = l0 + 1
	e = s
	n = 6
	f = t
m:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if o == 0 {
		h = e
		i = f
		goto b
	}
	if n == 0 {
		h = e
		i = f
		goto b
	}
	if f != o {
		goto n
	}
o:
	p = 1
	u = e + p
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v != 0 {
		l = l + p
		e = u
		n = n - p
		f = v
		goto m
	}
	w = u
	goto h
n:
	G = Fn27806(m, f)
	a = m.M
	H = Fn27806(m, o)
	a = m.M
	if G != H {
		h = e
		i = f
		goto b
	}
	goto o
i:
	y = 0
	goto j
k:
	q = l1
	goto l
c:
	return 0
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = A - j + r
	c = Fn9485(m, g&-8+24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	B = c + 16
	if g != 0 {
		goto p
	}
q:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(g+B))) = uint8(C)
	if l2 == C {
		d = c
		goto a
	}
	D = r + A
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if Q != 0 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = T
	d = c
	goto a
p:
	base.MemoryCopy(m, B, j, g)
	goto q
r:
	R = Fn4834(m, D, q-g, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = R
	d = c
	goto a
}
func Fn4881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, o, c, p, q, r, b, f, s, g, t, u int32
	var v, h, w, x, y, z, A, d, B, C, D, e int32
	_ = k
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if i == 2 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if b != 0 {
		goto d
	}
e:
	h = Fn9183(m, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = h
	if h == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = z
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+106)))
	d = 2
	B = A | d
	*(*uint16)(unsafe.Add(a, uint32(l1)+106)) = uint16(B)
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+228)))
	D = C | d
	*(*uint16)(unsafe.Add(a, uint32(l0)+228)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 438
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 0
g:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = e
	return e
c:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	k = Fn9250(m, j, 0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = n
		o = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+106)))
		c = 2
		p = o | c
		*(*uint16)(unsafe.Add(a, uint32(l1)+106)) = uint16(p)
		q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+228)))
		r = q | c
		*(*uint16)(unsafe.Add(a, uint32(l0)+228)) = uint16(r)
		*(*int32)(unsafe.Add(a, uint32(l1)+72)) = c
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 438
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 0
		goto g
	}
a:
	return 0
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	g = s - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	if f&128 != 0 {
		goto h
	}
	Fn9438(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = 0
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+106)))
	v = u << 25 >> 31 & 48
	*(*uint8)(unsafe.Add(a, uint32(l1)+96)) = uint8(v)
	goto e
h:
	Fn27978(m, b)
	a = m.M
	goto b
f:
	x = Fn9494(m, 8831182)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	return -1
}
func Fn4909(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, p, b, q, f, r, c, s, t, g, u, v, d, w, x, h int32
	var y, z, i, j, k, l, n, o, A, B, C, D, E, F int32
	e = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 2 {
		goto d
	}
	c = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 4 {
		goto e
	}
	g = 1
	u = Fn9548(m, c, b+28, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		i = c
		j = g
		goto f
	}
g:
	d = l0 - -64
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if w == 4 {
		goto h
	}
	h = 2
	y = Fn9548(m, d, b+24, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
	i = d
	j = h
f:
	k = i
	l = j
	n = 9
i:
	o = 0
	Fn9525(m, n, l, o, o, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if B < 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if D < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = 63
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	F = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[52])) = F
	goto b
d:
	f = 2
	Fn9524(m, f, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		k = e
		l = e
		n = 1
		goto i
	}
a:
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	goto g
h:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	goto c
j:
	*(*int64)(unsafe.Add(a, uint32(b))) = 9223372032559808512
	Fn9533(m, 1, 8957673, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 9223372032559808512
	Fn9533(m, 2, 8957673, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4977(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, r, b, s, t, u, k, v, w, x, y, c, d, l, e int32
	var f, n, g, h, i, o int32
	var z, A, j int64
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto b
	}
	r = m.G0
	b = r - 16
	m.G0 = b
	s = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if s == 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	k = 8
	v = Fn4936(m, b+k, k, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != -1 {
		goto d
	}
	A = Fn4975(m, 25545718)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = A
e:
	y = 1
	*(*uint8)(unsafe.Add(a, _consts[53])) = uint8(y)
	c = base.I32_wrap_i64(j)
	d = base.I32_wrap_i64(int64(uint64(j) >> 32))
f:
	l = base.I32_div_s(d, int32(52774))
	e = (d+l*-52774)*40692 + l*-3791
	if e < 0 {
		goto g
	}
	f = e
h:
	*(*int32)(unsafe.Add(a, _consts[55])) = f
	n = base.I32_div_s(c, int32(53668))
	g = (n*-53668+c)*40014 + n*-12211
	if g < 0 {
		goto i
	}
	h = g
j:
	*(*int32)(unsafe.Add(a, _consts[54])) = h
	m.G0 = b + 16
	i = h - f
	if i <= 0 {
		goto k
	}
	o = i
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_mul(base.F64_convert_i64_u(base.I64_extend_i32_s(o)), float64(4.656613e-10))
	return
b:
	Fn9523(m)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
a:
	return
c:
	t = *(*int32)(unsafe.Add(a, _consts[54]))
	u = *(*int32)(unsafe.Add(a, _consts[55]))
	c = t
	d = u
	goto f
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+8))
	j = z
	goto e
g:
	f = e + 2147483399
	goto h
i:
	h = g + 2147483563
	goto j
k:
	o = i + 2147483562
	goto l
}
func Fn4982(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, c, f, s, g, t, e, u, h, i, v, w, j, k, l, n int32
	var x, y, d, z, b, A, o, B, C, D, E, F, p, G, H, I int32
	var J, q int32
	r = m.G0
	c = r - 16
	m.G0 = c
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
	v = Fn9548(m, e, c+12, i)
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
	m.G0 = c + 16
	return
c:
	if d <= 0 {
		goto h
	}
	b = Fn9485(m, d&2147483640+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	o = b + 16
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = Fn4936(m, o, B, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(o+H))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if J&64 != 0 {
		goto j
	}
	q = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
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
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = h
	goto c
h:
	Fn9533(m, 1, 9211844, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if E&64 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	p = F - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
j:
	q = 6
	goto k
}
func Fn5425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, b, j, w, e, x, y, k, l, z, n, o, p, q, r int32
	var s, A, f, g, h, i, B, d, C, D, E, t, F, G, u int32
	c = 0
	v = m.G0
	b = v - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&-2 != 2 {
		goto e
	}
	e = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 6 {
		goto f
	}
	k = 1
	l = Fn9542(m, e, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l != 0 {
		n = l
		goto c
	}
	f = e
	g = k
	h = 4
	i = 9
d:
	Fn9525(m, i, g, 0, h, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	u = -1
g:
	m.G0 = b + 16
	return u
b:
	Fn5440(m, b, 2, 9052292, 8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn5481(m, b, n, l1, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn5478(m, b, l0 - -64, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
	t = -559038242
i:
	*(*int32)(unsafe.Add(a, uint32(l5))) = t
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = G
	u = c
	goto g
j:
	d = base.B2i32(s != 0)
	goto b
k:
	d = 0
	goto b
e:
	Fn9524(m, 2, 3)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		f = c
		g = c
		h = c
		i = 1
		goto d
	}
a:
	return 0
c:
	if j == 2 {
		d = 0
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if o == 3 {
		d = 1
		goto b
	}
	p = 2
	if o == p {
		goto k
	}
	q = 3
	r = l0 + 80
	s = Fn9545(m, r, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if s != 2 {
		goto j
	}
	f = r
	g = q
	h = p
	i = 9
	goto d
f:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	n = y
	goto c
h:
	t = 0
	goto i
}
func Fn5544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, l, d, n, j, c, h, g, e, f, o, k, p, i int32
	b = Fn9493(m, 1, 176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = Fn9485(m, l1&-8+24)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if l1 != 0 {
		goto c
	}
d:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*uint8)(unsafe.Add(a, uint32(l1+j))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	h = l7 * 1000
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	g = b + 48
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(base.B2i32(l5 != c))
	if l5 == c {
		goto b
	}
	if l6 == 0 {
		goto b
	}
	e = Fn27955(m, l6)
	a = m.M
	f = Fn9485(m, e&-8+24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	k = f + 16
	if e != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(k+e))) = uint8(p)
b:
	i = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = l4
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	return b
a:
	return 0
c:
	base.MemoryCopy(m, j, l0, l1)
	goto d
e:
	base.MemoryCopy(m, k, l6, e)
	goto f
}
func Fn5569(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, g, h, i, j, k, l, d, n, o, p, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, f, E int32
	var F, G int64
	c = m.G0
	b = c + -64
	m.G0 = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if g != 1 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 4294967336
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 9191118
	h = Fn5471(m, l0, 0, c+-4, 9134866, 9038556, c+-32)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k = Fn5446(m, l0, j, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k < 0 {
		goto c
	}
	d = Fn5458(m, l0, c+-8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(o)
	Fn9438(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9438(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if s != 1 {
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 4294967391
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = 8883963
	t = Fn5471(m, l0, 0, c+-4, 9082827, 9038556, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	w = Fn5446(m, l0, v, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w < 0 {
		goto d
	}
	e = Fn5458(m, l0, c+-8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(z)
	Fn9438(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9438(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if D != 1 {
		goto b
	}
	f = 0
	Fn8924(m, f, 2, 8722925, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
a:
	return
}
func Fn5908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, c, f, h, g, b, p, q, r, d, s, t, u, i, v, w int32
	var j, x, k, y, z, A, B, l, e int32
	var n int64
	o = m.G0
	c = o - 1040
	m.G0 = c
	if l1 != 0 {
		goto d
	}
e:
	e = 0
c:
	m.G0 = c + 1040
	return e
d:
	f = -1
	h = l1
	g = l2
f:
	b = Fn9493(m, 1, 40)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	q = Fn5451(m, l0, b, c+1032)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		e = f
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+1032))
	n = base.I64_extend_i32_s(d)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	switch s - 36 {
	case 0:
		goto g
	default:
		e = f
		goto c
	case 6:
		goto h
	case 7, 9:
		goto i
	case 22:
		goto j
	}
k:
	goto e
a:
	return 0
b:
	l = h - 1
	if l != 0 {
		h = l
		g = g + 4
		goto f
	}
	goto k
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	if d <= 0 {
		goto b
	}
	k = Fn9493(m, d, 4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	A = Fn5908(m, l0, z, k, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if 0 <= A {
		goto b
	}
	e = f
	goto c
g:
	if d < 0 {
		goto b
	}
	j = Fn5452(m, l0, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if j != 0 {
		goto b
	}
	e = f
	goto c
i:
	t = Fn5444(m, l0, c, 1024, c+1036)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t < 0 {
		e = f
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+1036))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(i)
	if l3 == 0 {
		goto b
	}
	v = Fn9495(m, c, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	goto b
}
func Fn6238(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, R, S, s, t, T, U, u, V, W, X, v, w, Y, d, x int32
	var Z, g, aa, y, h, z, A, k, B, l, e, f, n, ab, ac, C int32
	var D, E, i, j, ad, ae, af, b, F, ag, G, H, I, o, p, J int32
	var ah, K, ai, L, q, N, r, aj, c, ak, al, am, O, P int32
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Q != 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(S-16)))
	if s == 0 {
		goto j
	}
	W = Fn11253(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	v = *(*int32)(unsafe.Add(a, _consts[56]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if w == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v)+16))
	d = Y
	x = w * 24
k:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if Z == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aa != 1 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+324))
	if y == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d+20)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	A = *(*int32)(unsafe.Add(a, uint32(s)+20))
	k = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if B == k {
		i = A
		j = k
		goto c
	}
	l = z + 1
	e = A
	f = B
l:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if n == 0 {
		goto m
	}
	if f == n {
		goto e
	}
	ab = Fn27806(m, f)
	a = m.M
	ac = Fn27806(m, n)
	a = m.M
	if ab == ac {
		goto e
	}
	i = e
	j = f
c:
	ad = Fn27806(m, j)
	a = m.M
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	af = Fn27806(m, ae)
	a = m.M
	if ad-af != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+12))
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if b != ag {
		c = h
		goto f
	}
	G = 16
	H = F + G
	I = h + G
	if H == I {
		goto n
	}
	if b == 0 {
		goto g
	}
	o = H
	p = I
	J = b
o:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[57]))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[57]))))
	if K == L {
		goto p
	}
	r = K - L
h:
	if r != 0 {
		c = h
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aj
f:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ak&64 == 0 {
		goto q
	}
r:
	Fn9591(m, l1, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
a:
	O = 24
	P = x - O
	if P != 0 {
		d = d + O
		x = P
		goto k
	}
d:
	return
i:
	Fn9523(m)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		return
	}
b:
	return
j:
	t = *(*int32)(unsafe.Add(a, _consts[58]))
	if t != 0 {
		goto s
	}
t:
	u = 0
	Fn11869(m, u, 8491073, u)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	return
s:
	T = *(*int32)(unsafe.Add(a, uint32(t)+16))
	U = *(*int32)(unsafe.Add(a, _consts[59]))
	if T == U {
		goto d
	}
	goto t
u:
	i = D
	j = k
	goto c
m:
	i = e
	j = f
	goto c
e:
	C = 1
	D = e + C
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if E != 0 {
		l = l + C
		e = D
		f = E
		goto l
	}
	goto u
n:
	r = 0
	goto h
g:
	r = base.B2i32(uint32(b) < uint32(b)) - base.B2i32(uint32(b) < uint32(b))
	goto h
p:
	q = 1
	N = J - q
	if N != 0 {
		o = o + q
		p = p + q
		J = N
		goto o
	}
	goto g
q:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
	goto r
}
func Fn6489(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, o, p, q, r, s, t, u, v, e, w, g, x, y, d int32
	var z, j, b, A, h, f, B, i, C, D, E, k, F, G, H, I int32
	var J, K, L int32
	var l, N, O, P, Q, R, S, T, U, V, W, X, Y int64
	_ = J
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	p = Fn9560(m, o, 8580241, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t != 32 {
		goto d
	}
	e = Fn9466(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 274877906944
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	g = e + 16
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = m.G0
	d = y + -64
	m.G0 = d
	z = m.G0
	j = 208
	b = z - j
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	N = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	P = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	Fn27355(m, b, x, 32)
	a = m.M
	Fn27357(m, b, d)
	a = m.M
	m.G0 = b + j
	V = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(g))) = Y
	A = m.G0
	h = A - 16
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	f = 0
e:
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(B+f))) = uint8(i)
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(C+f+1))) = uint8(i)
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(D+f+2))) = uint8(i)
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(E+f+3))) = uint8(i)
	k = f + 4
	if 64 != k {
		f = k
		goto e
	}
	F = Fn27443(m, e+48, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.G0 = d - -64
	if F != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+80)) = uint8(L)
b:
	m.G0 = c + 16
	return
a:
	return
c:
	r = *(*int32)(unsafe.Add(a, _consts[58]))
	Fn6476(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
d:
	u = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn9536(m, u, 1, 8749036, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	Fn9438(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[68]))
	J = Fn9980(m, I, 8590594, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6532(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, q, r, f, s, t, d, u, v, w, g, h int32
	var i, j, e, c, x, y, z, A, B, C, D, k int32
	_, _ = v, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	o = Fn9560(m, n, 8702431, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f&-7 != 1 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 3221225447 <= uint32(d) {
		goto e
	}
	g = base.I32_div_u_s(d, int32(3))
	h = g*-3 + d
	if f&2 != 0 {
		goto f
	}
	i = 4
g:
	if h&3 != 0 {
		goto h
	}
	j = 0
i:
	e = j + g<<2
	c = Fn9485(m, e&-8+24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	B = Fn27477(m, c+16, e+1, y, z, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if D&64 != 0 {
		goto j
	}
	k = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
b:
	m.G0 = b + 32
	return
a:
	return
c:
	q = *(*int32)(unsafe.Add(a, _consts[58]))
	Fn6476(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
d:
	s = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn9536(m, s, 2, 8605246, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
e:
	u = *(*int32)(unsafe.Add(a, _consts[68]))
	v = Fn9980(m, u, 8424405, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	i = h + 1
	goto g
h:
	j = i
	goto i
j:
	k = 6
	goto k
}
func Fn6545(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, d, p, q, r, s, t, u, v, w, e, x, h, y, z, c int32
	var A, j, b, B, C, D, E, F, g, f, G, i, H, I, J, k int32
	var K, L, l int32
	var n, N, O, P, Q, R, S, T, U, V, W, X, Y int64
	o = m.G0
	d = o - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	q = Fn9560(m, p, 8580241, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if u != 64 {
		goto d
	}
	e = Fn9463(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	h = e + 16
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = m.G0
	c = z + -64
	m.G0 = c
	A = m.G0
	j = 208
	b = A - j
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	N = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	P = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	Fn27355(m, b, y, 32)
	a = m.M
	Fn27357(m, b, c)
	a = m.M
	m.G0 = b + j
	V = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = W
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	C = B & 248
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
	X = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(h))) = X
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	E = D&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(E)
	Y = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = Y
	F = m.G0
	g = F - 16
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	f = 0
e:
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(G+f))) = uint8(i)
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(H+f+1))) = uint8(i)
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(I+f+2))) = uint8(i)
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(J+f+3))) = uint8(i)
	k = f + 4
	if 64 != k {
		f = k
		goto e
	}
	m.G0 = c - -64
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if L&64 != 0 {
		goto f
	}
	l = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
b:
	m.G0 = d + 16
	return
a:
	return
c:
	s = *(*int32)(unsafe.Add(a, _consts[58]))
	Fn6476(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
d:
	v = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn9536(m, v, 1, 8747444, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	l = 6
	goto g
}
func Fn6582(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, g, h, q, e, i, j, r, s, t, d, u, v, w, x int32
	var c, y, k, z, A, l, n, o, f, B int32
	_ = v
	p = m.G0
	b = p - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(g) {
		goto e
	}
	if g == 0 {
		d = 1
		goto c
	}
	e = l0 + 48
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if i != 4 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	d = 0
c:
	u = *(*int32)(unsafe.Add(a, _consts[69]))
	v = Fn9569(m, l1, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = x - 256
	if d != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(k-128) <= 4294967168 {
		goto h
	}
	Fn2143(m, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c+229))) = uint8(k)
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c+228))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c+224))) = l
b:
	m.G0 = b + 16
	return
d:
	Fn9525(m, n, f, 0, f, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
e:
	h = 1
	Fn9524(m, 0, h)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		n = h
		o = 0
		f = 0
		goto d
	}
a:
	return
i:
	s = Fn9548(m, e, b+12, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		n = 9
		o = e
		f = j
		goto d
	}
	d = 0
	goto c
f:
	j = 1
	if i != j {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	d = 1
	goto c
g:
	Fn2143(m, c)
	a = m.M
	y = 7936
	*(*uint16)(unsafe.Add(a, uint32(c+228))) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(c+224))) = 0
	goto b
h:
	z = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn9536(m, z, 1, 8771691, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6586(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, g, h, q, e, i, j, r, s, t, d, u, v, w, x int32
	var c, y, k, z, A, l, n, o, f, B int32
	_ = v
	p = m.G0
	b = p - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(g) {
		goto e
	}
	if g == 0 {
		d = 1
		goto c
	}
	e = l0 + 48
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if i != 4 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	d = 0
c:
	u = *(*int32)(unsafe.Add(a, _consts[70]))
	v = Fn9569(m, l1, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = x - 256
	if d != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(k-128) <= 4294967168 {
		goto h
	}
	Fn2143(m, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c+229))) = uint8(k)
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c+228))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c+224))) = l
b:
	m.G0 = b + 16
	return
d:
	Fn9525(m, n, f, 0, f, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
e:
	h = 1
	Fn9524(m, 0, h)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		n = h
		o = 0
		f = 0
		goto d
	}
a:
	return
i:
	s = Fn9548(m, e, b+12, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		n = 9
		o = e
		f = j
		goto d
	}
	d = 0
	goto c
f:
	j = 1
	if i != j {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	d = 1
	goto c
g:
	Fn2143(m, c)
	a = m.M
	y = 7936
	*(*uint16)(unsafe.Add(a, uint32(c+228))) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(c+224))) = 0
	goto b
h:
	z = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn9536(m, z, 1, 8771691, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6590(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, g, h, q, e, i, j, r, s, t, d, u, v, w, x int32
	var c, y, k, z, A, l, n, o, f, B int32
	_ = v
	p = m.G0
	b = p - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(g) {
		goto e
	}
	if g == 0 {
		d = 1
		goto c
	}
	e = l0 + 48
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if i != 4 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	d = 0
c:
	u = *(*int32)(unsafe.Add(a, _consts[71]))
	v = Fn9569(m, l1, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = x - 256
	if d != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(k-128) <= 4294967168 {
		goto h
	}
	Fn2143(m, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c+229))) = uint8(k)
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c+228))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c+224))) = l
b:
	m.G0 = b + 16
	return
d:
	Fn9525(m, n, f, 0, f, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
e:
	h = 1
	Fn9524(m, 0, h)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		n = h
		o = 0
		f = 0
		goto d
	}
a:
	return
i:
	s = Fn9548(m, e, b+12, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		n = 9
		o = e
		f = j
		goto d
	}
	d = 0
	goto c
f:
	j = 1
	if i != j {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	d = 1
	goto c
g:
	Fn2143(m, c)
	a = m.M
	y = 7936
	*(*uint16)(unsafe.Add(a, uint32(c+228))) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(c+224))) = 0
	goto b
h:
	z = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn9536(m, z, 1, 8771691, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6594(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, g, h, q, e, i, j, r, s, t, d, u, v, w, x int32
	var c, y, k, z, A, l, n, o, f, B int32
	_ = v
	p = m.G0
	b = p - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(g) {
		goto e
	}
	if g == 0 {
		d = 1
		goto c
	}
	e = l0 + 48
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if i != 4 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	d = 0
c:
	u = *(*int32)(unsafe.Add(a, _consts[72]))
	v = Fn9569(m, l1, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = x - 256
	if d != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(k-128) <= 4294967168 {
		goto h
	}
	Fn2143(m, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c+229))) = uint8(k)
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c+228))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c+224))) = l
b:
	m.G0 = b + 16
	return
d:
	Fn9525(m, n, f, 0, f, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
e:
	h = 1
	Fn9524(m, 0, h)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		n = h
		o = 0
		f = 0
		goto d
	}
a:
	return
i:
	s = Fn9548(m, e, b+12, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		n = 9
		o = e
		f = j
		goto d
	}
	d = 0
	goto c
f:
	j = 1
	if i != j {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	d = 1
	goto c
g:
	Fn2143(m, c)
	a = m.M
	y = 7936
	*(*uint16)(unsafe.Add(a, uint32(c+228))) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(c+224))) = 0
	goto b
h:
	z = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn9536(m, z, 1, 8771691, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6674(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, b, x, c, P, Q, f, R, S, T, y, U, V, g, k, z int32
	var W, X, A, l, i, Y, Z, n, o, aa, B, ab, p, q, ac, C int32
	var r, ad, ae, D, af, ag, ah, ai, aj, E, ak, al, F, am, G, d int32
	var e, an, H, ao, s, t, ap, I, J, aq, u, v, ar, K, h, as int32
	var w, at, au, L, j, N, av, aw, ax int32
	_, _, _ = ad, as, aw
	O = m.G0
	b = O - 32
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = x - 56
	P = Fn6635(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	S = Fn9560(m, R, 8719175, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == -1 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if y < 0 {
		goto f
	}
	U = Fn6635(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(U)))
	k = x - 36
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if z == -1 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, _consts[73]))
	A = 4
	l = X + z*12 + A
	i = *(*int32)(unsafe.Add(a, uint32(g)+20))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Y&A != 0 {
		goto k
	}
	if i != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
g:
	ad = Fn6647(m, c, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D - 1
	if D <= 0 {
		goto m
	}
	af = Fn6635(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(af)))
	ai = Fn6675(m, c, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto h
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	av = *(*int32)(unsafe.Add(a, _consts[74]))
	aw = Fn10001(m, av, 0, 8844877, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
e:
	m.G0 = b + 32
	return
a:
	return
j:
	Fn6646(m, g, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	goto g
i:
	r = i
	goto c
l:
	ab = *(*int32)(unsafe.Add(a, uint32(g)+16))
	p = 0
	q = ab + 8
n:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ac != 0 {
		r = p
		goto c
	}
	C = p + 1
	if i != C {
		p = C
		q = q + 24
		goto n
	}
	goto i
o:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	n = 0
	o = Z + 8
p:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aa != 0 {
		r = n
		goto c
	}
	B = n + 1
	if i != B {
		n = B
		o = o + 16
		goto p
	}
	goto i
k:
	if i != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	goto g
m:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if E == -1 {
		goto q
	}
	F = E
r:
	am = *(*int32)(unsafe.Add(a, _consts[73]))
	G = 4
	d = *(*int32)(unsafe.Add(a, uint32(f)+20))
	e = *(*int32)(unsafe.Add(a, uint32(am+F*12+G)))
	an = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = an & G
	if H == 0 {
		goto s
	}
	J = 3
	if uint32(d) <= uint32(e) {
		j = J
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	u = e
	v = aq + e<<4 + 8
t:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ar != 0 {
		h = u
		goto d
	}
	K = u + 1
	if d != K {
		u = K
		v = v + 16
		goto t
	}
	j = J
b:
	N = j
u:
	if N != 3 {
		goto e
	}
	goto f
q:
	Fn6646(m, f, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	F = al
	goto r
d:
	as = base.B2i32(uint32(d) <= uint32(h))
	if uint32(d) <= uint32(h) {
		goto v
	}
	w = 2
w:
	if H != 0 {
		j = w
		goto b
	}
	if uint32(d) <= uint32(h) {
		j = w
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)+16))
	au = *(*int32)(unsafe.Add(a, uint32(at+h*24)+20))
	if au != 0 {
		goto x
	}
	L = 2
y:
	j = L
	goto b
s:
	if uint32(d) <= uint32(e) {
		h = e
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+16))
	s = e
	t = ao + e*24 + 8
z:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ap != 0 {
		h = s
		goto d
	}
	I = s + 1
	if d != I {
		s = I
		t = t + 24
		goto z
	}
	N = 3
	goto u
v:
	w = 3
	goto w
x:
	L = 1
	goto y
}
func Fn6785(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, j, b, d, k, l, n, e, o, p, q, f, g, r, s, t int32
	var h, u, i, v, w, x int32
	c = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	l = Fn9560(m, k, 9030132, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if e != 0 {
		goto c
	}
	f = 44
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if g != 0 {
		goto e
	}
	h = 34
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = Fn7437(m, u, 3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i == -500 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if w != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(d-4056))) = i
	*(*uint8)(unsafe.Add(a, uint32(d-4059))) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(d-4060))) = uint8(f)
b:
	m.G0 = b + 48
	return
a:
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if o == 1 {
		q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		f = q
		goto d
	}
	Fn9533(m, 1, 8601750, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if r == 1 {
		t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
		h = t
		goto f
	}
	Fn9533(m, 2, 8601750, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
g:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(d-4052))) = uint8(x)
	goto h
}
func Fn6842(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, c, r, h, s, t, u, i, v, w, d, x, e int32
	var y, z, A, B, C, j, D, f, g, k, l, E, F, G, n, H int32
	var I, J int32
	_ = E
	o = m.G0
	b = o - 32
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(c-24)))
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1073741824 <= uint32(s) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if i != 0 {
		d = i
		goto b
	}
	v = Fn11534(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
b:
	x = *(*int32)(unsafe.Add(a, uint32(d)+24))
	e = Fn11256(m, x+2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn11320(m, e, d, 1894)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c-12)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn6886(m, B, 8537363, 5, e, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = Fn11253(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if h != 0 {
		goto e
	}
f:
	I = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn6886(m, I, 8441292, 6, e, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
g:
	m.G0 = b + 32
	return
c:
	Fn9523(m)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto g
	}
a:
	return
d:
	t = Fn11495(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
	goto b
e:
	f = h
	g = 0
h:
	k = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = f + 8
	E = Fn11302(m, j, g, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if G != 0 {
		goto i
	}
j:
	if k != 0 {
		f = k
		g = g + 1
		goto h
	}
	goto f
i:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = H + 1
	goto j
}
func Fn7012(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, G, H, f, I, s, J, K, L, N, O, P, Q, g int32
	var R, t, S, u, e, j, h, T, k, l, d, v, n, w, o, x int32
	var p, y, z, A, q, U, B, r, C, D, i, V, c, W, X, Y int32
	var Z, aa int32
	_, _, _ = P, X, Z
	E = m.G0
	b = E - 48
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 40
	G = Fn9560(m, F, 8389914, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G == -1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(f-48)))
	if I == -1 {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f-39))))
	if K&1 == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+36))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if R != 0 {
		goto g
	}
h:
	u = *(*int32)(unsafe.Add(a, uint32(f-16)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < j {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j <= 47 {
		goto i
	}
j:
	k = e + 16
	l = b + 44
	d = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	n = base.B2i32(v == 45)
	w = k + n
	o = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	if base.B2i32(o == 48)&base.B2i32(2 <= uint32(h)) != 0 {
		c = d
		goto a
	}
	x = h - n
	if 10 < x {
		c = d
		goto a
	}
	if base.B2i32(x == 10)&base.B2i32(51 <= o) != 0 {
		c = d
		goto a
	}
	p = o - 48
	*(*int32)(unsafe.Add(a, uint32(l))) = p
	if v == 45 {
		goto k
	}
	y = 1
l:
	if h != y {
		goto m
	}
	i = p
n:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if V == 45 {
		goto o
	}
	if i < 0 {
		c = d
		goto a
	}
p:
	c = 1
a:
	if c == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	X = Fn11302(m, u, W, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
c:
	m.G0 = b + 48
	return
b:
	return
e:
	s = 0
	Fn11869(m, s, 8922423, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto c
f:
	L = *(*int32)(unsafe.Add(a, uint32(f)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	O = *(*int32)(unsafe.Add(a, _consts[76]))
	P = Fn10001(m, O, 0, 9230003, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto c
g:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = S + 1
	goto h
d:
	Z = Fn11285(m, u, e, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto c
i:
	if j != 45 {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((T-58)&255) < 246 {
		goto d
	}
	goto j
k:
	y = 2
	goto l
m:
	z = n ^ -1 + h
	A = p
	q = w + 1
q:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	B = (U - 48) & 255
	if 9 < uint32(B) {
		c = d
		goto a
	}
	r = A*10 + B
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	C = 1
	D = z - C
	if D != 0 {
		z = D
		A = r
		q = q + C
		goto q
	}
	i = r
	goto n
o:
	if i-1 < 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0 - i
	goto p
}
func Fn7017(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, o, p, q, f, r, j, s, b, d, k, l, t, g, e int32
	var u, v, w, x, y, z, A, B, C, D, h, i int32
	_, _ = v, y
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	p = Fn9560(m, o, 8719175, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(f-48)))
	if r == -1 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = 1
	k = b & d
	l = 2
	if uint32(l) <= uint32(int32(uint32(b)>>(uint(d)%32))&d+k+int32(uint32(b)>>(uint(l)%32))&d+int32(uint32(b)>>3)&d) {
		goto g
	}
	g = f - 40
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if k != 0 {
		goto c
	}
	if e&1 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[77]))
	v = Fn9980(m, u, 8835640, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
a:
	return
f:
	j = 0
	Fn11869(m, j, 8922423, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
g:
	Fn9533(m, 1, 9059232, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
c:
	if b&8 != 0 {
		goto d
	}
	if e&8 == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[77]))
	y = Fn9980(m, x, 8835590, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
d:
	if b&256 == 0 {
		h = b
		i = e
		goto e
	}
	if e&256 != 0 {
		h = b
		i = e
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(f-16)))
	Fn11315(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	h = D
	i = C
e:
	*(*int32)(unsafe.Add(a, uint32(g))) = h&65535 | i&-65536
	goto b
}
func Fn7050(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, t, f, u, j, v, w, b, c, k, l, d, x, y, z, A int32
	var e, B, C, n, D, E, o, F, g, p, G, H, I, J, h, K int32
	var q, r, L, s, N, O, P int32
	i = 25637248
	t = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[79])) = t
	f = l0 - 88
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if u == 0 {
		goto a
	}
	j = l0 - 84
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if v < 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[79]))
	b = w
	c = 0
	k = -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	d = l + c
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d+17))))
	if x != 0 {
		goto d
	}
	g = b
	p = l
e:
	G = *(*int32)(unsafe.Add(a, uint32(p+c)))
	H = *(*int32)(unsafe.Add(a, _consts[80]))
	if H == g {
		goto f
	}
	h = g
g:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	K = *(*int32)(unsafe.Add(a, _consts[79]))
	q = K + 16
	*(*int32)(unsafe.Add(a, _consts[79])) = q
	r = k + 1
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if r < L {
		b = q
		c = c + 40
		k = r
		goto c
	}
a:
	s = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	N = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (N - s) >> 4
	O = Fn11536(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	return O
d:
	y = *(*int32)(unsafe.Add(a, _consts[80]))
	if y == b {
		goto h
	}
	e = b
i:
	B = *(*int32)(unsafe.Add(a, uint32(d+8)))
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	n = 16
	D = *(*int32)(unsafe.Add(a, uint32(d+n)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	E = *(*int32)(unsafe.Add(a, _consts[79]))
	o = E + n
	*(*int32)(unsafe.Add(a, _consts[79])) = o
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	g = o
	p = F
	goto e
h:
	Fn11217(m, i)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = *(*int32)(unsafe.Add(a, _consts[79]))
		e = A
		goto i
	}
b:
	return 0
f:
	Fn11217(m, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[79]))
	h = J
	goto g
}
func Fn7286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, c int32
	var b, f, e int64
	d = 0
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(d)
	b = 0
	*(*int64)(unsafe.Add(a, _consts[82])) = b
	base.MemoryFill(m, int32(25551956), d, int32(260))
	*(*int32)(unsafe.Add(a, _consts[83])) = d
	*(*int64)(unsafe.Add(a, _consts[84])) = b
	*(*int64)(unsafe.Add(a, _consts[85])) = b
	*(*int64)(unsafe.Add(a, _consts[86])) = b
	*(*int64)(unsafe.Add(a, _consts[87])) = b
	*(*int64)(unsafe.Add(a, _consts[88])) = b
	*(*int64)(unsafe.Add(a, _consts[89])) = b
	*(*int64)(unsafe.Add(a, _consts[90])) = b
	*(*int64)(unsafe.Add(a, _consts[91])) = b
	*(*int64)(unsafe.Add(a, _consts[92])) = b
	*(*int64)(unsafe.Add(a, _consts[93])) = b
	*(*int32)(unsafe.Add(a, _consts[94])) = d
	f = -1
	*(*int64)(unsafe.Add(a, _consts[95])) = f
	*(*int32)(unsafe.Add(a, _consts[96])) = -1
	*(*int64)(unsafe.Add(a, _consts[97])) = f
	Fn11252(m, 25551900, 1, 5665, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	c = 0
	*(*int32)(unsafe.Add(a, _consts[98])) = c
	e = 0
	*(*int64)(unsafe.Add(a, _consts[99])) = e
	*(*int32)(unsafe.Add(a, _consts[100])) = c
	*(*int64)(unsafe.Add(a, _consts[101])) = e
	*(*int32)(unsafe.Add(a, _consts[102])) = c
	*(*int64)(unsafe.Add(a, _consts[103])) = e
	*(*int32)(unsafe.Add(a, _consts[104])) = c
	*(*int32)(unsafe.Add(a, _consts[105])) = c
	*(*int64)(unsafe.Add(a, _consts[2])) = e
	*(*int32)(unsafe.Add(a, _consts[106])) = c
	return c
}
func Fn7398(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, y, b, k, z, l, A, c, B, n, o, C, p, D, d, q int32
	var r, E, g, h, i, j, F, s, t, G, u, v, H, I, w, J int32
	var e, K, L, N, O, P, x int32
	_ = L
	f = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	k = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != k {
		goto e
	}
	c = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B != 6 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p != 0 {
		d = p
		goto d
	}
	D = *(*int32)(unsafe.Add(a, 12))
	s = 0
	t = D
g:
	if t == 0 {
		goto h
	}
	u = s + 16
	v = Fn12048(m, u, 8622652)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if v == 0 {
		goto i
	}
	w = Fn9185(m, v, 8990680)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = Fn9252(m, w, -1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn9230(m, w, 3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if O == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if P&64 != 0 {
		goto j
	}
	x = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
b:
	m.G0 = b + 16
	return
c:
	Fn9525(m, h, j, 0, i, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
e:
	l = 1
	Fn9524(m, l, l)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		g = f
		h = k
		i = f
		j = f
		goto c
	}
a:
	return
d:
	q = 16
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = Fn27955(m, d+q)
	a = m.M
	if r == E {
		s = d
		t = r
		goto g
	}
	g = c
	h = 9
	i = q
	j = 1
	goto c
f:
	n = 1
	o = Fn9542(m, c, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if o != 0 {
		d = o
		goto d
	}
	g = c
	h = 9
	i = 16
	j = n
	goto c
h:
	Fn9538(m, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	Fn8924(m, 0, 2, 9263787, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	x = 6
	goto k
}
func Fn7410(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, y, i, z, j, k, A, B, d, C, D, E, F, l, n, o int32
	var p, q, r, s, G, b, H, t, I, e, u, f, v, J, c, g int32
	var K, L, w, N, O, P, Q, R, x int32
	h = 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != h {
		goto d
	}
	k = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 9 {
		goto e
	}
f:
	l = *(*int32)(unsafe.Add(a, _consts[58]))
	if l != 0 {
		goto g
	}
	n = 9
h:
	if l != 0 {
		goto i
	}
	o = 14
j:
	p = o
	q = n
	r = k
	s = 1
k:
	Fn9525(m, q, s, 0, p, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(d)+16))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if H&128 != 0 {
		goto l
	}
	e = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == e {
		c = e
		g = 1
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if f == 0 {
		c = e
		g = 1
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+24))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
	c = f
	g = 0
c:
	Fn9208(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
	if L&1 != 0 {
		goto m
	}
	w = 67
n:
	N = Fn9230(m, b, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn9209(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if g == 0 {
		goto o
	}
p:
	if N != 0 {
		goto q
	}
	x = 3
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	return
d:
	i = 1
	Fn9524(m, i, i)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		j = 0
		p = j
		q = h
		r = 0
		s = j
		goto k
	}
a:
	return
e:
	B = *(*int32)(unsafe.Add(a, _consts[107]))
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B == C {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[108]))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D == E {
		goto b
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto f
g:
	n = 1
	goto h
i:
	o = 0
	goto j
l:
	t = 0
	Fn8924(m, t, 2, 8914910, t)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
m:
	w = 83
	goto n
o:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn11497(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto p
q:
	x = 2
	goto r
}
func Fn7412(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, t, f, u, g, h, v, w, c, x, y, z, A, i, j, k int32
	var l, n, o, p, B, d, q, b, r, C, D, E, F, G, H, I int32
	var J, K, L, s, N, O int32
	e = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != e {
		goto e
	}
	h = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 9 {
		goto f
	}
g:
	i = *(*int32)(unsafe.Add(a, _consts[58]))
	if i != 0 {
		goto h
	}
	j = 9
i:
	if i != 0 {
		goto j
	}
	k = 14
k:
	l = k
	n = h
	o = j
	p = 1
l:
	Fn9525(m, o, p, 0, l, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if q == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if b == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
	Fn9208(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = 1
	E = *(*int32)(unsafe.Add(a, uint32(d)+88))
	Fn11499(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = 0
	Fn9209(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn11497(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	O = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	return
e:
	f = 1
	Fn9524(m, f, f)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		g = 0
		l = g
		n = 0
		o = e
		p = g
		goto l
	}
a:
	return
f:
	w = *(*int32)(unsafe.Add(a, _consts[107]))
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == x {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[108]))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y == z {
		goto b
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto g
h:
	j = 1
	goto i
j:
	k = 0
	goto k
c:
	Fn9208(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = 1
	K = *(*int32)(unsafe.Add(a, uint32(d)+88))
	Fn11499(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = s
	Fn9209(m, s)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7523(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, p, b, d, h, q, i, r, j, k, s, t, u, v, w, x int32
	var y, z, f, A, g, l, B, n, C, e, D, E, F, G, o int32
	_, _ = D, F
	c = 0
	p = m.G0
	b = p - 528
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if d == c {
		goto e
	}
	h = l1 + 66
	q = Fn27950(m, h, 9225989)
	a = m.M
	i = q + h
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if r != 0 {
		goto f
	}
	j = 0
g:
	if j == 0 {
		e = c
		goto b
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(k)
	s = Fn9244(m, d, b+16, 511, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		g = c
		goto d
	}
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if 9 < uint32((u-48)&255) {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if 9 < uint32((v-48)&255) {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if 9 < uint32((w-48)&255) {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	if x == 32 {
		goto i
	}
c:
	y = Fn9244(m, d, b+16, 511, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto h
	}
	g = c
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if l != 0 {
		goto j
	}
	n = c
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 16
	Fn9215(m, l0, n, 8, 2, 1, 60, 8561694, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = -1
b:
	D = Fn9240(m, d, 9350293, 6)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn9230(m, d, 3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 0
	o = e
l:
	m.G0 = b + 528
	return o
e:
	o = c
	goto l
f:
	j = i
	goto g
a:
	return 0
i:
	f = Fn27940(m, b+16, 0, 10)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f == 226 {
		e = c
		goto b
	}
	if f == 250 {
		e = c
		goto b
	}
	g = f
	goto d
j:
	B = *(*int32)(unsafe.Add(a, uint32(l)+16))
	n = B
	goto k
}
func Fn7791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, f, i, u, j, v, e, k, b, l, w, n, x, y, o, z int32
	var A, B, c, g, p, h, C, q, D, d, r, s int32
	t = m.G0
	f = t - 16
	m.G0 = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i != 0 {
		goto d
	}
	s = 0
e:
	m.G0 = f + 16
	return s
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = l1 + 4
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = v
	k = i
	b = 0
f:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l == 0 {
		d = b
		goto a
	}
	if l == 10 {
		goto g
	}
	n = e
h:
	x = *(*int32)(unsafe.Add(a, _consts[107]))
	y = *(*int32)(unsafe.Add(a, _consts[108]))
	o = Fn11504(m, n, 8701267, x, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if o == 0 {
		d = b
		goto a
	}
	A = Fn9138(m, o, 536870915, f+12, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 0 {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if c == -1 {
		d = b
		goto a
	}
	if 1023 < c {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = j + g<<2
	if g != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
c:
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if D < c {
		goto k
	}
l:
	d = b + 1
a:
	r = k - 1
	if r != 0 {
		e = e + (u<<1&8 ^ 24)
		k = r
		b = d
		goto f
	}
	s = base.B2i32(d != 0)
	goto e
g:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	n = w + 8
	goto h
b:
	return 0
i:
	h = j
m:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if C == c {
		goto c
	}
	q = h + 4
	if uint32(q) < uint32(p) {
		h = q
		goto m
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	goto l
}
func Fn7804(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, u, f, v, g, h, w, i, j, k, l, x, n, o, p, y int32
	var b, c, q, r, z, d, s, A, B, C, D, E, F, G, H, I int32
	var J, t, K int32
	e = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != e {
		goto d
	}
	h = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 7 {
		goto e
	}
	i = 1
	j = 9
	k = h
	l = 6
f:
	Fn9525(m, j, i, 0, l, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
e:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if o == 0 {
		goto g
	}
	b = o
h:
	c = Fn11250(m, n, 8701267, 6)
	a = m.M
	if c == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q == 10 {
		goto i
	}
	d = c
	s = q
j:
	if s&255 != 7 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = Fn11250(m, A, 8851582, 10)
	a = m.M
	if B != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = Fn11250(m, C, 8805520, 11)
	a = m.M
	if D != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = Fn11250(m, E, 8603814, 13)
	a = m.M
	if F == 0 {
		goto b
	}
c:
	Fn11873(m, 8433781, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
d:
	f = 1
	Fn9524(m, f, f)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		g = 0
		i = g
		j = e
		k = 0
		l = g
		goto f
	}
a:
	return
g:
	p = Fn9266(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = p
	b = p
	goto h
b:
	H = Fn7796(m, b, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != -1 {
		goto k
	}
l:
	return
i:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	d = r + 8
	s = z
	goto j
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	goto l
}
func Fn7819(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, g, h, x, i, j, k, l, n, o, p, q, y, b, d, z int32
	var A, B, r, C, D, E, F, G, H, I, J, s, t, K, e, L int32
	var u, N, O, P, f, Q, v, w int32
	c = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g-3) <= 4294967293 {
		goto e
	}
	if g == 1 {
		b = c
		goto b
	}
	j = l0 - -64
	k = 9
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if l == k {
		goto f
	}
	if l == 1 {
		b = c
		goto b
	}
	n = j
	o = 15
	p = k
	q = 2
g:
	Fn9525(m, p, q, 0, o, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
b:
	d = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch z - 6 {
	case 0:
		goto h
	default:
	case 3:
		goto i
	}
	E = Fn11640(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto c
	}
h:
	Fn9208(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if b != 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	if s != 0 {
		e = s
		goto d
	}
	t = Fn9266(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = t
	e = t
d:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	u = 0
	N = Fn9259(m, L+16, u, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn9209(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = N
k:
	if f != 0 {
		goto l
	}
	w = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
c:
	return
e:
	h = 1
	Fn9524(m, h, 2)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		i = 0
		n = i
		o = c
		p = h
		q = i
		goto g
	}
a:
	return
f:
	b = j
	goto b
i:
	A = *(*int32)(unsafe.Add(a, _consts[107]))
	B = *(*int32)(unsafe.Add(a, _consts[108]))
	r = Fn11504(m, d, 8701267, A, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)+40))
	f = D
	goto k
j:
	H = *(*int32)(unsafe.Add(a, _consts[111]))
	I = Fn11503(m, b, 8435288, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = I
	goto d
l:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if Q != 0 {
		goto n
	}
	v = 3
o:
	w = v
	goto m
n:
	v = 2
	goto o
}
func Fn7822(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, i, x, j, k, y, z, c, A, B, C, D, l, n int32
	var o, p, d, q, E, r, s, F, G, e, f, g, h, H, I, t int32
	var J, K, L, N, O, u, P int32
	v = m.G0
	b = v - 16
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 2 {
		goto f
	}
	k = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 9 {
		goto g
	}
h:
	l = 1
	n = *(*int32)(unsafe.Add(a, _consts[58]))
	if n != 0 {
		goto i
	}
	o = 9
j:
	if n != 0 {
		goto k
	}
	p = 14
l:
	e = l
	f = o
	g = k
	h = p
b:
	Fn9525(m, f, e, 0, h, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
d:
	if 3 <= uint32(t) {
		goto m
	}
	Fn9208(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = Fn9279(m, q, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto n
	}
	u = 3
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	Fn9211(m, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
p:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = I
	goto d
f:
	i = 2
	Fn9524(m, i, i)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		j = 0
		e = j
		f = 1
		g = 0
		h = j
		goto b
	}
a:
	return
e:
	d = l0 - -64
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 4 {
		goto q
	}
	s = 2
	F = Fn9548(m, d, b+12, s)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto p
	}
	e = s
	f = 9
	g = d
	h = 0
	goto b
g:
	z = *(*int32)(unsafe.Add(a, _consts[107]))
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z == A {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, _consts[108]))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B == C {
		goto e
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
i:
	o = l
	goto j
k:
	p = 0
	goto l
q:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	t = r
	goto d
m:
	Fn9533(m, 2, 9052067, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
n:
	u = 2
	goto o
}
func Fn7886(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, u, i, v, f, w, x, j, k, y, l, n, o, p, z int32
	var b, c, A, q, r, B, C, d, D, s, E, e, F, t int32
	g = 0
	h = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != h {
		goto d
	}
	f = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 6 {
		goto e
	}
	j = 1
	k = Fn9542(m, f, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if k != 0 {
		b = k
		goto b
	}
	l = f
	n = 9
	o = j
	p = 4
f:
	Fn9525(m, n, o, 0, p, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto g
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[112]))))
	if r == q {
		goto h
	}
	d = Fn9485(m, c&-8+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	s = d + 16
	if c != 0 {
		goto i
	}
j:
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(r)
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(c+s))) = uint8(E)
	e = d
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if F&64 != 0 {
		goto k
	}
	t = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	return
d:
	i = 1
	Fn9524(m, i, i)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		l = g
		n = h
		o = g
		p = 0
		goto f
	}
a:
	return
e:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	b = x
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	A = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	return
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if B&64 == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = C + 1
		e = b
		goto c
	}
	e = b
	goto c
i:
	base.MemoryCopy(m, s, b+16, c)
	goto j
k:
	t = 6
	goto l
}
func Fn7920(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, w, x, y, k, z, c, A, l, n, B, o, C, d, p, q int32
	var D, r, s, t, u, E, F, e, G, b, H, I, J, v, K, L int32
	var N, O, g, h, i, j, P, Q int32
	f = 0
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < f {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 2 {
		goto f
	}
	c = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A != 6 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != 0 {
		d = o
		goto c
	}
	C = *(*int32)(unsafe.Add(a, 12))
	r = C
	s = 0
h:
	t = l0 - -64
	u = Fn11253(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F == 10 {
		goto i
	}
	b = t
j:
	Fn11797(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = b
k:
	K = Fn9495(m, s+16, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[113]))
	m.T0[N].(func(*base.Module, int32, int32, int32))(m, 3, K, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	Q = m.G0
	m.G0 = Q + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn9525(m, g, j, 0, i, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto d
f:
	k = 2
	Fn9524(m, k, k)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		g = 1
		h = 0
		i = f
		j = f
		goto b
	}
a:
	return
c:
	p = 16
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = Fn27955(m, d+p)
	a = m.M
	if q == D {
		r = q
		s = d
		goto h
	}
	g = 9
	h = c
	i = p
	j = 1
	goto b
g:
	l = 1
	n = Fn9542(m, c, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if n != 0 {
		d = n
		goto c
	}
	g = 9
	h = c
	i = 16
	j = l
	goto b
l:
	I = Fn9640(m, e, u)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == -1 {
		goto d
	}
	v = e + 8
	goto k
i:
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	G = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if G != 0 {
		goto l
	}
	b = e + 8
	goto j
}
func Fn8032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, e, s, Q, R, k, S, t, T, u, U, v, V, f, l, w int32
	var W, x, n, y, h, i, X, z, Y, Z, A, o, B, p, q, C int32
	var D, aa, E, b, c, F, ab, ac, ad, G, ae, H, af, I, J, j int32
	var ag, ah, K, r, g, L, N, ai, aj, ak, al, am, an, ao, O, ap int32
	var d int32
	_, _ = al, an
	P = m.G0
	e = P - 16
	m.G0 = e
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = Q + 1
	if s != 10 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = 8
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if aa == D {
		goto k
	}
	E = l1
l:
	b = E
a:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	F = 0
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ab&4 != 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H+(af|c)<<2)))
	if I == -1 {
		r = F
		goto c
	}
	J = I
n:
	j = J + H
	ag = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ag != c {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if ah != 0 {
		goto e
	}
	g = j
f:
	if g != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	al = Fn11299(m, l0, c, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto g
	}
	an = Fn11299(m, l0, c+1, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
	d = 0
b:
	m.G0 = e + 16
	return d
j:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if R != 8 {
		d = 0
		goto b
	}
	if l2 != 0 {
		b = l1
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if S != 1 {
		b = l1
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if t != 0 {
		goto p
	}
q:
	u = *(*int32)(unsafe.Add(a, uint32(k)+16))
	U = *(*int32)(unsafe.Add(a, uint32(u)+232))
	if U != 0 {
		b = l1
		goto a
	}
	v = u + 44
	V = *(*int32)(unsafe.Add(a, _consts[114]))
	f = *(*int32)(unsafe.Add(a, uint32(V)+268))
	l = *(*int32)(unsafe.Add(a, uint32(v)+16))
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l+(w|W)<<2)))
	if x == -1 {
		goto r
	}
	n = x + l
	y = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if y == f {
		p = n
		goto h
	}
	h = n
	i = y
s:
	X = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if X != w {
		goto d
	}
	if i == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if z != Y {
		goto d
	}
	Z = Fn27942(m, i+16, f+16, z)
	a = m.M
	if Z == 0 {
		p = h
		goto h
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if A == -1 {
		goto t
	}
	o = A + l
	B = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if B != f {
		h = o
		i = B
		goto s
	}
	p = o
h:
	q = p
i:
	if q != 0 {
		b = l1
		goto a
	}
	d = 0
	goto b
p:
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if T != 1 {
		b = l1
		goto a
	}
	goto q
r:
	q = 0
	goto i
t:
	q = 0
	goto i
k:
	E = C + D
	goto l
c:
	g = r
	goto f
m:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(c) < uint32(ac) {
		goto u
	}
v:
	g = 0
	goto f
u:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = ad + c<<4
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if ae != 0 {
		r = G
		goto c
	}
	goto v
w:
	r = F
	goto c
e:
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if K != -1 {
		J = K
		goto n
	}
	goto w
o:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if s != 10 {
		goto x
	}
	N = -1
	if L == N {
		d = N
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ai - 1
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	d = aj
	goto b
x:
	d = L
	goto b
g:
	return 0
}
func Fn8085(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, D, c, E, j, F, G, p, H, I, q, d, r, k, b, e int32
	var J, s, K, l, n, t, u, v, f, w, g, x, L, N, y, z int32
	var O, P, Q, h, A, o, B, C, R int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-4) <= 4294967292 {
		goto e
	}
	j = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 6 {
		goto f
	}
	p = Fn9542(m, j, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if p != 0 {
		q = p
		goto d
	}
	Fn9525(m, 9, 1, 0, 4, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
e:
	Fn9524(m, 1, 3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		return
	}
a:
	return
d:
	if i != 1 {
		goto g
	}
	o = 0
	B = 0
h:
	if o != 0 {
		goto i
	}
	C = 0
j:
	Fn8077(m, l0, l1, q, C, l2, l2, B)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
f:
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	q = G
	goto d
g:
	d = l0 - -64
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if r == 8 {
		goto k
	}
	y = r
l:
	if y&255 == 1 {
		h = 0
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[115]))
	if z == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Fn9525(m, 4, 2, P+16, 0, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
b:
	if i == 3 {
		goto n
	}
	A = 0
o:
	o = h
	B = A
	goto h
k:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	b = *(*int32)(unsafe.Add(a, _consts[115]))
	if b == 0 {
		h = k
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if e == b {
		h = k
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if J&1 != 0 {
		goto p
	}
	v = e
q:
	f = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.B2i32(f == b)
	if f == b {
		g = w
		goto c
	}
	if f != 0 {
		v = f
		goto q
	}
	g = w
c:
	x = g
r:
	if x != 0 {
		goto s
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	y = N
	goto l
p:
	s = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if s == 0 {
		goto t
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+288))
	l = K
	n = s - 1
u:
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	u = base.B2i32(t == b)
	if t == b {
		g = u
		goto c
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto u
	}
	g = u
	goto c
t:
	x = 0
	goto r
s:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	h = L
	goto b
m:
	Fn9525(m, 9, 2, 0, 19, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
n:
	A = l0 + 80
	goto o
i:
	C = o - 8
	goto j
}
func Fn8357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, b, e, u, k, v, f, l, c, n, w, x, y, z, o, g int32
	var h, d, p, A, B, C, D, q, i, r, s, E, F, G, H, j int32
	t = m.G0
	b = t - 16
	m.G0 = b
	if l2 != 0 {
		goto c
	}
	G = Fn9494(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = G
b:
	m.G0 = b + 16
	return j
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	e = Fn27955(m, l2)
	a = m.M
	Fn11741(m, b, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e != 0 {
		goto d
	}
e:
	f = e + k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = Fn27955(m, l)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		goto f
	}
g:
	Fn11741(m, b, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = y
	g = z
h:
	if c != 0 {
		goto i
	}
j:
	h = c + g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	d = Fn27955(m, l1)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p != 0 {
		goto k
	}
l:
	Fn11741(m, b, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = C
	i = D
m:
	if d != 0 {
		goto n
	}
o:
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s == r {
		j = r
		goto b
	}
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(s+i+d))) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	j = F
	goto b
a:
	return 0
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryCopy(m, v+k, l2, e)
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(c) < uint32(w-f) {
		o = n
		g = f
		goto h
	}
	goto g
i:
	base.MemoryCopy(m, o+g, l, c)
	goto j
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(d) < uint32(A-h) {
		q = p
		i = h
		goto m
	}
	goto l
n:
	base.MemoryCopy(m, q+i, l1, d)
	goto o
}
func Fn8657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, p, q, r, e, s, t, d, u, f, g, h, i, v, w int32
	var c, x, y, j, z, A, B, k, l, C, D, E, F, G, H, I int32
	var J, K, n int32
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	q = *(*int32)(unsafe.Add(a, uint32(p)+212))
	m.T0[q].(func(*base.Module, int32, int32, int32))(m, l0, b+24, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e != 0 {
		goto c
	}
d:
	d = Fn8656(m, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	f = 9355702
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g != 0 {
		goto g
	}
	h = 9355702
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if l1 != 0 {
		goto i
	}
	i = 8564013
j:
	v = Fn11843(m, b+20, 0, i, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if d != 0 {
		goto m
	}
n:
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if k == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, l0, k, v)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9438(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = H
p:
	m.G0 = b + 32
	return n
a:
	return 0
c:
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(e+s)+16)) = uint8(t)
	goto d
e:
	f = d
	goto f
g:
	h = g + 16
	goto h
i:
	i = 8563978
	goto j
k:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x&64 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	j = y - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto l
m:
	A = *(*int32)(unsafe.Add(a, _consts[116]))
	m.T0[A].(func(*base.Module, int32))(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto n
o:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	C = *(*int32)(unsafe.Add(a, uint32(l)+556))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.T0[D].(func(*base.Module, int32, int32, int32, int32))(m, l, 2008, 9209277, 8397355)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 1
	goto p
}
func Fn8979(m *base.Module) {
	a := m.M
	var k, l, n, o, p, q, g, r, s, c, d, t, u, e, v, w int32
	var x, h, y, z, f, A, b, i, B, j, C int32
	_, _, _, _ = n, q, t, x
	k = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if k&16 != 0 {
		goto d
	}
e:
	b = *(*int32)(unsafe.Add(a, _consts[118]))
	if b != 0 {
		goto f
	}
g:
	return
d:
	Fn8980(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[119])) = 0
	n = 25633888
	o = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = o ^ 1048576
	p = *(*int32)(unsafe.Add(a, _consts[121]))
	if p == 0 {
		goto c
	}
	q = 25633856
	g = *(*int32)(unsafe.Add(a, _consts[122]))
	if g <= 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, _consts[121]))
	s = *(*int32)(unsafe.Add(a, _consts[123]))
	c = r + s*(g-1)
i:
	if c == 0 {
		goto c
	}
	d = c
j:
	t = 25633856
	u = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = u - 1
	*(*int32)(unsafe.Add(a, _consts[119])) = 0
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto k
	}
l:
	x = 25633856
	h = *(*int32)(unsafe.Add(a, _consts[122]))
	if h <= 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, _consts[121]))
	z = *(*int32)(unsafe.Add(a, _consts[123]))
	f = y + z*(h-1)
n:
	if f != 0 {
		d = f
		goto j
	}
c:
	Fn11750(m, 25633856)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto e
	}
a:
	return
h:
	c = 0
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	Fn8981(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn9438(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto l
m:
	f = 0
	goto n
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i&64 != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	j = B - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto b
	}
	if i&128 != 0 {
		goto o
	}
	Fn9438(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[118])) = 0
	goto g
o:
	Fn27978(m, b)
	a = m.M
	goto b
}
func Fn9194(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, g, k, l, y, z, n, o, A, h, B, C, p, D, E, c int32
	var F, G, H, q, d, r, I, b, J, K, s, t, u, L, e, N int32
	var i, v, w, j, O, f int32
	x = m.G0
	g = x - 16
	m.G0 = g
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = -1
	y = Fn9138(m, l0, 0, g+12, 8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == -1 {
		f = l
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o != 0 {
		goto g
	}
h:
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	if c != 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b = I
j:
	if l1 != 0 {
		goto k
	}
	O = Fn12038(m, b)
	a = m.M
	f = O
c:
	m.G0 = g + 16
	return f
b:
	return 0
g:
	A = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	if A == 1 {
		goto l
	}
	p = o
m:
	D = Fn27888(m, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		f = l
		goto c
	}
	goto h
l:
	h = 0
	Fn7451(m, h, h, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	p = C
	goto m
i:
	F = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if F < 0 {
		goto n
	}
	H = Fn27882(m, c)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if H == 0 {
		d = q
		goto d
	}
	Fn27883(m, c)
	a = m.M
	d = q
d:
	if d < 0 {
		goto o
	}
	r = d
p:
	b = r
	goto j
n:
	G = *(*int32)(unsafe.Add(a, uint32(c)+56))
	d = G
	goto d
o:
	*(*int32)(unsafe.Add(a, _consts[51])) = 8
	r = -1
	goto p
k:
	J = base.B2i32(b < 0)
	if b < 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, _consts[125]))
	if K <= b {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[126]))
	if s == 0 {
		goto q
	}
	t = s + b*20
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if 0 <= u {
		e = u
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if L != 1 {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = 8
	j = -1
f:
	f = j
	goto c
a:
	N = m.Wasi_snapshot_preview1.Fd_datasync(m, e)
	a = m.M
	i = N & 65535
	if i != 0 {
		goto r
	}
	w = 0
s:
	j = w
	goto f
e:
	if J == 0 {
		e = b
		goto a
	}
	j = -1
	goto f
q:
	e = b
	goto a
r:
	if i == 76 {
		goto t
	}
	v = i
u:
	*(*int32)(unsafe.Add(a, _consts[51])) = v
	w = -1
	goto s
t:
	v = 8
	goto u
}
func Fn9268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, d, b, o, i, p, q, r, s, g, t, j, u, v, w, x int32
	var y, z, e, A, B, f, C, k, D, c, E, l, F, G, H, I int32
	var h, J, K, L int32
	_ = K
	n = m.G0
	d = n - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(o) < 2 {
		goto d
	}
	i = Fn11278(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if q&64 != 0 {
		g = i
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r - 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = s
b:
	t = Fn27955(m, l1)
	a = m.M
	j = Fn11250(m, g, l1, t)
	a = m.M
	if j == 0 {
		goto e
	}
	e = j
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if A == 10 {
		goto g
	}
	f = l3
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if C != 0 {
		goto i
	}
j:
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(E) < 2 {
		goto k
	}
	l = Fn11278(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		h = l
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = H - 1
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	h = I
c:
	J = Fn27955(m, l2)
	a = m.M
	K = Fn11292(m, h, l2, J, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.G0 = d + 16
	return
d:
	g = b
	goto b
a:
	return
e:
	u = Fn11253(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = Fn27955(m, l1)
	a = m.M
	y = Fn11292(m, w, l1, x, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = y
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = B + 8
	goto h
i:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	goto j
k:
	h = c
	goto c
}
func Fn9320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, g, l, d, e, n, h, o, p, q, r, i, s, f, t, j int32
	var k, c int32
	b = 0
	if b <= l2 {
		c = b
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)))
		l = *(*int32)(unsafe.Add(a, uint32(g)+40))
		d = l + l1<<5
		e = *(*int32)(unsafe.Add(a, uint32(d)+8))
		if e < 0 {
			c = b
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(g)+36))
			h = n + e*36
			o = *(*int32)(unsafe.Add(a, uint32(h)+20))
			if o != l1 {
				c = b
			} else {
				p = *(*int32)(unsafe.Add(a, uint32(d)+20))
				if p != 0 {
					c = b
				} else {
					q = *(*int32)(unsafe.Add(a, uint32(d)+12))
					r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
					i = *(*int32)(unsafe.Add(a, uint32(r)+68))
					s = base.I32_div_s(l3-i, int32(28))
					if q != s {
						c = b
					} else {
						f = i + e*28
						t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
						switch t - 22 {
						case 0, 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 12, 13, 38, 51, 107, 108, 109, 110, 111, 129, 138, 144:
							j = 0
							*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
							*(*uint8)(unsafe.Add(a, uint32(f)+27)) = uint8(j)
							k = -1
							*(*int32)(unsafe.Add(a, uint32(h)+20)) = k
							*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
							c = 1
						default:
							c = b
						}
					}
				}
			}
		}
	}
	return c
}
func Fn9336(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, p, e, f, h, q, i, r, s, t, j, u, k, v, w int32
	var x, l, y, n, z, A, B, C, D, E, o, F, d, c int32
	b = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(g)+44))
	e = p + l1*24
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f&1022 == b {
		c = b
		goto a
	}
	if f&1 != 0 {
		c = b
		goto a
	}
	if f&1020 == 0 {
		goto c
	}
	if f&1018 == 0 {
		goto d
	}
	if f&1014 == 0 {
		goto e
	}
	if f&1006 != 0 {
		c = b
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if C&1 == 0 {
		c = b
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if D != 0 {
		c = b
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if E != 0 {
		c = b
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if o != F {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	d = 4
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = d
	c = l2
a:
	return c
c:
	h = 1
	q = *(*int32)(unsafe.Add(a, uint32(g)+40))
	i = *(*int32)(unsafe.Add(a, uint32(q+l1<<5)+8))
	if i < 0 {
		d = h
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+68))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+i*28)+24)))
	if t != 124 {
		d = h
		goto b
	}
	c = b
	goto a
d:
	j = 2
	u = *(*int32)(unsafe.Add(a, uint32(g)+40))
	k = *(*int32)(unsafe.Add(a, uint32(u+l1<<5)+8))
	if k < 0 {
		d = j
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+68))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+k*28)+24)))
	if x != 124 {
		d = j
		goto b
	}
	c = b
	goto a
e:
	l = 3
	y = *(*int32)(unsafe.Add(a, uint32(g)+40))
	n = *(*int32)(unsafe.Add(a, uint32(y+l1<<5)+8))
	if n < 0 {
		d = l
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+68))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+n*28)+24)))
	if B != 124 {
		d = l
		goto b
	}
	c = b
	goto a
}
func Fn9552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, n, f, g, h, o, e, c, p, q, r, i, j, s, k int32
	var t, u, v, d int32
	var w float64
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[127]))
	f = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g == 0 {
		goto d
	}
	h = 0
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if o < h {
		d = h
		goto b
	}
d:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if e == 6 {
		goto f
	}
	if uint32(e) <= 2 {
		goto g
	}
	if e != 3 {
		d = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	d = 1
b:
	m.G0 = b + 16
	return d
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = Fn11694(m, c, b+12, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	switch p - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	d = 0
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&64 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	k = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto a
	}
	if j&128 != 0 {
		goto j
	}
	Fn9438(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	goto a
i:
	w = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = w
	i = 5
	goto e
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	i = 4
	goto e
c:
	return 0
j:
	Fn27978(m, c)
	a = m.M
	goto a
g:
	if e != 1 {
		goto k
	}
	u = Fn9544(m, 8493834, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	if u == 0 {
		d = 0
		goto b
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
}
func Fn9600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var J, d, r, s, b, k, t, K, u, l, v, g, n, L, h, N int32
	var w, x, o, y, p, e, f, q, O, P, z, A, B, i, j, Q int32
	var R, S, c, C, T, D, E, F int32
	var G, U, H, V, I, W int64
	J = m.G0
	d = J - 32
	m.G0 = d
	if l1 != 0 {
		goto e
	}
f:
	m.G0 = d + 32
	return
e:
	r = 24
	s = l0 + l1*r
	b = l0
	k = l0 + r
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(t)+72))
	if K != 0 {
		goto a
	}
	u = t
h:
	l = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if l == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == 0 {
		goto a
	}
	g = l
	n = v
i:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	switch L - 1 {
	case 0, 2:
		goto j
	default:
	}
k:
	D = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if D != 0 {
		g = g + 16
		n = D
		goto i
	}
a:
	E = 24
	F = b + E
	if uint32(F) < uint32(s) {
		b = F
		k = k + E
		goto g
	}
	goto f
j:
	h = k
l:
	if uint32(s) <= uint32(h) {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	w = h + 24
	x = *(*int32)(unsafe.Add(a, uint32(N)+20))
	o = 0
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y == o {
		i = x
		j = o
		goto b
	}
	p = n + 1
	e = x
	f = y
m:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if q == 0 {
		goto n
	}
	if f == q {
		goto c
	}
	O = Fn27806(m, f)
	a = m.M
	P = Fn27806(m, q)
	a = m.M
	if O == P {
		goto c
	}
	i = e
	j = f
b:
	Q = Fn27806(m, j)
	a = m.M
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	S = Fn27806(m, R)
	a = m.M
	if Q-S != 0 {
		h = w
		goto l
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	c = w - 24
	U = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	H = *(*int64)(unsafe.Add(a, uint32(b)+8))
	V = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	I = *(*int64)(unsafe.Add(a, uint32(b)))
	W = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(c))) = I
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = I
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(C)+72))
	if T == 0 {
		u = C
		goto h
	}
	goto a
d:
	i = A
	j = o
	goto b
n:
	i = e
	j = f
	goto b
c:
	z = 1
	A = e + z
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if B != 0 {
		p = p + z
		e = A
		f = B
		goto m
	}
	goto d
	goto d
}
func Fn9601(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, p, c, q, g, i, d, h, r, s, j, t, u, k, l int32
	var v, n, w, x, o, y, z, A, B, C, D, E, F, G, e int32
	f = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = m.G0
	c = p - 32
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q != 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if i == 0 {
		goto c
	}
	d = g
	h = i
f:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	if r == 1 {
		goto g
	}
h:
	k = d + 16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != 0 {
		d = k
		h = l
		goto f
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if n == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m.T0[n].(func(*base.Module, int32))(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if o == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = b
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	A = m.T0[o].(func(*base.Module, int32, int32) int32)(m, y, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = 0
	e = f
b:
	m.G0 = c + 32
	return base.B2i32(e != 0)
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	Fn11865(m, 16, 8828697, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	Fn11863(m, 32, 8935590, c+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	e = -1
	goto b
g:
	s = Fn27955(m, h)
	a = m.M
	j = Fn11249(m, 25635220, h, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if u == 0 {
		goto e
	}
	goto h
a:
	return 0
}
func Fn9747(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, P, c, Q, o, R, f, S, T, p, q, U, g, h, V, W int32
	var r, s, X, i, j, Y, t, u, Z, aa, ab, b, ac, v, w, d int32
	var x, e, k, y, z, l, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, ad int32
	n = 0
	P = m.G0
	c = P - 16
	m.G0 = c
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Q != 3 {
		goto f
	}
	f = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S == 6 {
		goto g
	}
	p = 1
	q = Fn9542(m, f, p)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if q == 0 {
		F = f
		G = p
		goto b
	}
	g = q
h:
	h = l0 - -64
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if V == 6 {
		goto i
	}
	r = 2
	s = Fn9542(m, h, r)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if s == 0 {
		F = h
		G = r
		goto b
	}
	i = s
j:
	j = l0 + 80
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if Y == 4 {
		goto k
	}
	u = 3
	Z = Fn9548(m, j, c+12, u)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		H = j
		I = u
		J = 0
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = ab
l:
	if b < 0 {
		goto m
	}
	v = 16
	w = g + v
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	x = i + v
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if w == x {
		goto n
	}
	if uint32(d) < uint32(e) {
		goto o
	}
	k = e
p:
	if uint32(b) < uint32(k) {
		goto q
	}
	y = k
r:
	z = Fn27942(m, w, x, y)
	a = m.M
	if z != 0 {
		goto s
	}
	if uint32(b) < uint32(e) {
		goto t
	}
	l = e
u:
	if uint32(d) < uint32(l) {
		goto v
	}
	A = 1
w:
	if uint32(b) < uint32(d) {
		goto x
	}
	B = d
y:
	if B != l {
		goto z
	}
	C = 0
A:
	D = C
B:
	E = D
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
d:
	m.G0 = c + 16
	return
e:
	Fn9525(m, O, N, 0, K, L)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto d
f:
	o = 3
	Fn9524(m, o, o)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		K = 0
		L = n
		N = n
		O = 1
		goto e
	}
a:
	return
c:
	K = J
	L = H
	N = I
	O = 9
	goto e
b:
	H = F
	I = G
	J = 4
	goto c
g:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	g = T
	goto h
i:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	i = W
	goto j
k:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	b = t
	goto l
m:
	Fn9533(m, 3, 9211118, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto d
n:
	E = 0
	goto C
o:
	k = d
	goto p
q:
	y = b
	goto r
s:
	D = z
	goto B
t:
	l = b
	goto u
v:
	A = -1
	goto w
x:
	B = b
	goto y
z:
	C = A
	goto A
}
func Fn9749(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, U, c, V, t, W, f, X, Y, u, v, Z, g, h, aa, ab int32
	var w, x, ac, i, j, ad, y, z, ae, af, ag, b, ah, A, B, d int32
	var C, e, k, l, n, o, D, ai, E, aj, F, p, G, q, H, I int32
	var J, r, K, L, N, O, P, Q, R, S, T, ak int32
	s = 0
	U = m.G0
	c = U - 16
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V != 3 {
		goto h
	}
	f = l0 + 48
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X == 6 {
		goto i
	}
	u = 1
	v = Fn9542(m, f, u)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if v == 0 {
		K = f
		L = u
		goto b
	}
	g = v
j:
	h = l0 - -64
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa == 6 {
		goto k
	}
	w = 2
	x = Fn9542(m, h, w)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if x == 0 {
		K = h
		L = w
		goto b
	}
	i = x
l:
	j = l0 + 80
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ad == 4 {
		goto m
	}
	z = 3
	ae = Fn9548(m, j, c+12, z)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		N = j
		O = z
		P = 0
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = ag
n:
	if b < 0 {
		goto o
	}
	A = 16
	B = g + A
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	C = i + A
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if B == C {
		goto p
	}
	if uint32(d) < uint32(e) {
		goto q
	}
	k = e
r:
	if uint32(b) < uint32(k) {
		goto s
	}
	l = k
t:
	if l == 0 {
		goto d
	}
	n = B
	o = C
	D = l
u:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[57]))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[57]))))
	if E == F {
		goto v
	}
	r = E - F
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
f:
	m.G0 = c + 16
	return
g:
	Fn9525(m, T, S, 0, Q, R)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto f
h:
	t = 3
	Fn9524(m, t, t)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		Q = 0
		R = s
		S = s
		T = 1
		goto g
	}
a:
	return
c:
	Q = P
	R = N
	S = O
	T = 9
	goto g
b:
	N = K
	O = L
	P = 4
	goto c
i:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	g = Y
	goto j
k:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	i = ab
	goto l
m:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	b = y
	goto n
o:
	Fn9533(m, 3, 9211118, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto f
p:
	r = 0
	goto e
d:
	if uint32(b) < uint32(e) {
		goto w
	}
	q = e
x:
	if uint32(d) < uint32(q) {
		goto y
	}
	H = 1
z:
	if uint32(b) < uint32(d) {
		goto A
	}
	I = d
B:
	if I != q {
		goto C
	}
	J = 0
D:
	r = J
	goto e
q:
	k = d
	goto r
s:
	l = b
	goto t
v:
	p = 1
	G = D - p
	if G != 0 {
		n = n + p
		o = o + p
		D = G
		goto u
	}
	goto d
w:
	q = b
	goto x
y:
	H = -1
	goto z
A:
	I = b
	goto B
C:
	J = H
	goto D
}
func Fn10108(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, t, l, u, v, w, x, b, y, g, z, A, n, e, d, o int32
	var h, p, q, i, c, B, r, C, f, j, s, D int32
	k = *(*int32)(unsafe.Add(a, _consts[129]))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if t == 92 {
		goto c
	}
	w = Fn11249(m, k, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	b = w
d:
	if b == 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if y != 2 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if g&1 == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[47]))
	A = *(*int32)(unsafe.Add(a, uint32(z+g)))
	if A != 0 {
		goto a
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = (n + 7) & -8
	d = *(*int32)(unsafe.Add(a, _consts[130]))
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(e) <= uint32(o-h) {
		goto g
	}
	p = e + 16
	q = o - d
	if uint32(q) < uint32(p) {
		goto h
	}
	i = q
i:
	c = Fn9485(m, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[130])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i + c
	r = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = r + e
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = r
	j = C
j:
	if j != 0 {
		goto k
	}
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if s&1 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
a:
	return b
c:
	l = 1
	u = Fn11249(m, k, l0+l, l1-l)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		b = u
		goto d
	}
b:
	return 0
e:
	if g == 0 {
		goto f
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = h + e
	f = h
	j = n
	goto j
h:
	i = p
	goto i
k:
	base.MemoryFill(m, f, int32(0), j)
	goto l
m:
	D = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(D+s))) = f
	return b
}
func Fn10345(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, j, u, d, k, l, v, e, n, f, o, w, x, b, y int32
	var z, A, B, c, C, g, D, E, h, p, F, G, i, H, q, I int32
	var r, J, K, L, N int32
	_ = A
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + u
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if k == 12 {
		goto f
	}
	e = d
	n = k
g:
	if n&255 != 10 {
		b = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	o = f + 8
	w = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if w == 0 {
		b = o
		goto b
	}
	Fn10346(m, f, j, l1, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = o
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if C == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + E
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if p&65280 == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = F + 1
c:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if H == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	r = I - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11795(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = m.G0
	m.G0 = N + 32
	return L + 28
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[131])))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, b, b, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = b
	goto h
f:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	e = l
	n = v
	goto g
a:
	return 0
}
func Fn10422(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, p, h, i, j, q, d, r, e, s, t, u, v int32
	var c, f, w, x, g, k, y, z, A int32
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if n == 4 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch r {
	case 0:
		goto d
	default:
		c = d
	case 10:
		goto e
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + x
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	if k&65280 != 0 {
		goto f
	}
g:
	Fn11693(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	return A + 28
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = i + 1
	if j < i {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
j:
	return l1 + 28
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(b))) = 4746794007248502784
	goto j
d:
	Fn10091(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	c = d
	goto b
e:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if s == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn11174(m, e, l0+t, l1, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto h
k:
	c = e + 8
	goto b
a:
	return 0
f:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	goto g
}
func Fn10424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, p, h, i, j, q, d, r, e, s, t, u, v int32
	var c, f, w, x, g, k, y, z, A int32
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if n == 4 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch r {
	case 0:
		goto d
	default:
		c = d
	case 10:
		goto e
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + x
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	if k&65280 != 0 {
		goto f
	}
g:
	Fn11695(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	return A + 28
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = i - 1
	if i <= j {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
j:
	return l1 + 28
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(b))) = -4476578029604175872
	goto j
d:
	Fn10091(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	c = d
	goto b
e:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if s == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn11174(m, e, l0+t, l1, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto h
k:
	c = e + 8
	goto b
a:
	return 0
f:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	goto g
}
func Fn10560(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, u, e, v, w, c, h, i, x, y, d, j, k, z, l int32
	var A, B, f, C, b, n, o, D, E, F, G, H, p, I, J, g int32
	var K, q, L, r, N, O, P, Q int32
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if v == 12 {
		goto e
	}
	c = e
f:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + h
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if x == 0 {
		goto g
	}
	d = i
h:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if j != 8 {
		goto i
	}
	l = c
j:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if A == 6 {
		goto k
	}
	f = Fn11641(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	b = f
	n = f
l:
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	D = *(*int32)(unsafe.Add(a, uint32(o)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+44))
	m.T0[E].(func(*base.Module, int32, int32, int32))(m, o, n, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if G&64 != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	p = H - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
a:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if K == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	r = L - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn11795(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = m.G0
	m.G0 = Q + 32
	return P + 28
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	c = w
	goto f
g:
	Fn10097(m, h, l0)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		d = 25636024
		goto h
	}
b:
	return 0
i:
	if j != 10 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if z != 8 {
		goto a
	}
	l = k + 8
	goto j
k:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	b = 0
	n = B
	goto l
}
func Fn10790(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, w, x, y, b, k, f, h, l, z, d, i, n, j, A, B int32
	var e, C, D, E, o, p, F, G, H, q, I, J, K, L, g, N int32
	var r, s, t, c, u, O int32
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < 0 {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if x == 0 {
		goto e
	}
	b = l1
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if k != 8 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(q)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+48))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, q, b, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	c = base.B2i32(K != 0)
a:
	u = c
h:
	O = m.G0
	m.G0 = O + 32
	return u
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10093(m, l2)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		b = 25636024
		goto f
	}
b:
	return 0
c:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if g < 0 {
		goto i
	}
	t = g
j:
	if uint32(t) < uint32(r) {
		c = 1
		goto a
	}
k:
	u = 0
	goto h
g:
	f = 0
	if k != 6 {
		c = f
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if h != 4 {
		goto l
	}
	p = b
m:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	g = F
	goto c
n:
	G = Fn11633(m, d, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	g = G
	goto c
l:
	if h == 10 {
		goto o
	}
	d = b
	i = h
p:
	n = i & 255
	if 6 <= uint32(n) {
		goto q
	}
	o = i
r:
	if o&255 != 4 {
		goto n
	}
	p = d
	goto m
o:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	d = l + 8
	i = z
	goto p
q:
	if n != 6 {
		c = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	A = int32(*(*int8)(unsafe.Add(a, uint32(j)+16)))
	if 57 < A {
		c = f
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e = 0
	C = Fn11629(m, j+16, B, e, e, e, e, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 4 {
		c = f
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	o = E
	goto r
i:
	s = r + g
	if s < 0 {
		goto k
	}
	t = s
	goto j
}
func Fn10891(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, d, q, e, r, s, t, u, c, f, v, w, x int32
	var g, h, y, z, A, i, j, B, k, l, C, D int32
	_, _ = w, z
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if p == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	e = q - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
a:
	t = *(*int32)(unsafe.Add(a, _consts[58]))
	if t != 0 {
		goto d
	}
	c = n & 1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if f != 18 {
		goto e
	}
	if c != 0 {
		goto f
	}
	w = 25491588
	x = *(*int32)(unsafe.Add(a, _consts[132]))
	g = x - 1
	*(*int32)(unsafe.Add(a, _consts[132])) = g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if g == 0 {
		goto g
	}
h:
	y = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if y != 1 {
		k = h
		goto b
	}
	l = h
i:
	C = Fn10119(m, l0, l)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return C
	}
c:
	return 0
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	return u
b:
	return k
j:
	if c == 0 {
		goto k
	}
	z = 25491588
	A = *(*int32)(unsafe.Add(a, _consts[132]))
	i = A - 1
	*(*int32)(unsafe.Add(a, _consts[132])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto l
	}
m:
	B = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if B == 1 {
		l = j
		goto i
	}
	k = j
	goto b
e:
	if f == 34 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+v)+8)) = c | 2
	return l1 + 28
f:
	return l1 + 56
g:
	*(*int32)(unsafe.Add(a, _consts[132])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto h
k:
	return l1 + 56
l:
	*(*int32)(unsafe.Add(a, _consts[132])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
}
func Fn10987(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, f, h, i, o, d, p, q, r, s, t, g, j, u int32
	var c, v, k, w, e, x, y, z int32
	var A int64
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + n
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h&1 != 0 {
		goto d
	}
	if f != 0 {
		goto e
	}
	if h&2 != 0 {
		c = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10093(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[58]))
	if s != 0 {
		goto f
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	g = 25636024
	j = t
g:
	if j&255 != 10 {
		c = g
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	c = u + 8
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if v == 0 {
		e = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	e = c
b:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn9830(m, l0+l, x&-4, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return l1 + 28
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	return z
d:
	switch f {
	case 0:
		goto h
	default:
	case 10:
		goto i
	}
j:
	d = Fn9460(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	A = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = A
	e = b
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto j
i:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o + 1
	e = b
	goto b
a:
	return 0
e:
	g = b
	j = f
	goto g
}
func Fn11096(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, o, p, e, q, r, s, b, t, u, v, h, w, x int32
	var f, y, i, z, j, A, B, C, D, k, l, E, F, G, n int32
	_ = C
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if g&6 != 0 {
		goto d
	}
	e = l0 + c
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch q {
	case 0:
		goto e
	default:
		b = e
	case 10:
		goto f
	}
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if t == 7 {
		goto g
	}
	h = 0
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if y == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	j = z - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11795(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
b:
	if h != 0 {
		goto i
	}
	C = 25491588
	D = *(*int32)(unsafe.Add(a, _consts[132]))
	k = D - 1
	*(*int32)(unsafe.Add(a, _consts[132])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto j
	}
k:
	E = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if E == 1 {
		goto l
	}
	n = l
m:
	return n
d:
	if g == 2 {
		goto n
	}
	d = l0 + c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if o != 10 {
		b = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	b = p + 8
	goto a
n:
	b = l0 + c
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	b = s + 8
	goto a
e:
	Fn10097(m, c, l0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = 25636024
		goto a
	}
c:
	return 0
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	h = base.B2i32(v == 0)
	goto h
i:
	return l1 + 56
j:
	*(*int32)(unsafe.Add(a, _consts[132])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
l:
	F = Fn10119(m, l0, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	n = F
	goto m
}
func Fn11097(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, o, p, e, q, r, s, b, t, u, v, h, w, x int32
	var f, y, i, z, j, A, B, C, D, k, l, E, F, G, n int32
	_ = C
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if g&6 != 0 {
		goto d
	}
	e = l0 + c
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch q {
	case 0:
		goto e
	default:
		b = e
	case 10:
		goto f
	}
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if t == 7 {
		goto g
	}
	h = 0
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if y == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	j = z - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11795(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
b:
	if h == 0 {
		goto i
	}
	C = 25491588
	D = *(*int32)(unsafe.Add(a, _consts[132]))
	k = D - 1
	*(*int32)(unsafe.Add(a, _consts[132])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto j
	}
k:
	E = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if E == 1 {
		goto l
	}
	n = l
m:
	return n
d:
	if g == 2 {
		goto n
	}
	d = l0 + c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if o != 10 {
		b = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	b = p + 8
	goto a
n:
	b = l0 + c
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	b = s + 8
	goto a
e:
	Fn10097(m, c, l0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = 25636024
		goto a
	}
c:
	return 0
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	h = base.B2i32(v == 0)
	goto h
i:
	return l1 + 56
j:
	*(*int32)(unsafe.Add(a, _consts[132])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
l:
	F = Fn10119(m, l0, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	n = F
	goto m
}
func Fn11099(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, o, p, e, q, r, s, b, t, u, v, h, w, x int32
	var f, y, i, z, j, A, B, C, D, k, l, E, F, G, n int32
	_ = C
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if g&6 != 0 {
		goto d
	}
	e = l0 + c
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch q {
	case 0:
		goto e
	default:
		b = e
	case 10:
		goto f
	}
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if t == 7 {
		goto g
	}
	h = 1
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if y == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	j = z - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11795(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
b:
	if h != 0 {
		goto i
	}
	C = 25491588
	D = *(*int32)(unsafe.Add(a, _consts[132]))
	k = D - 1
	*(*int32)(unsafe.Add(a, _consts[132])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto j
	}
k:
	E = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if E == 1 {
		goto l
	}
	n = l
m:
	return n
d:
	if g == 2 {
		goto n
	}
	d = l0 + c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if o != 10 {
		b = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	b = p + 8
	goto a
n:
	b = l0 + c
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	b = s + 8
	goto a
e:
	Fn10097(m, c, l0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = 25636024
		goto a
	}
c:
	return 0
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	h = base.B2i32(v != 0)
	goto h
i:
	return l1 + 56
j:
	*(*int32)(unsafe.Add(a, _consts[132])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
l:
	F = Fn10119(m, l0, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	n = F
	goto m
}
func Fn11100(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, o, p, e, q, r, s, b, t, u, v, h, w, x int32
	var f, y, i, z, j, A, B, C, D, k, l, E, F, G, n int32
	_ = C
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if g&6 != 0 {
		goto d
	}
	e = l0 + c
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch q {
	case 0:
		goto e
	default:
		b = e
	case 10:
		goto f
	}
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if t == 7 {
		goto g
	}
	h = 1
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if y == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	j = z - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11795(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
b:
	if h == 0 {
		goto i
	}
	C = 25491588
	D = *(*int32)(unsafe.Add(a, _consts[132]))
	k = D - 1
	*(*int32)(unsafe.Add(a, _consts[132])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto j
	}
k:
	E = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if E == 1 {
		goto l
	}
	n = l
m:
	return n
d:
	if g == 2 {
		goto n
	}
	d = l0 + c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if o != 10 {
		b = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	b = p + 8
	goto a
n:
	b = l0 + c
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	b = s + 8
	goto a
e:
	Fn10097(m, c, l0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = 25636024
		goto a
	}
c:
	return 0
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	h = base.B2i32(v != 0)
	goto h
i:
	return l1 + 56
j:
	*(*int32)(unsafe.Add(a, _consts[132])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
l:
	F = Fn10119(m, l0, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	n = F
	goto m
}
func Fn11158(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, e, f, x, y, b, c, z, A, B, k, C, l, D, n, o int32
	var g, E, F, p, i, d, q, r, s, G, j, t, H, h, I, u int32
	var J, K, L, N, O, P, v int32
	var Q int64
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + w
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if x == 7 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10583(m, f, e, l1, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = P
f:
	return v + 28
b:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10080(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10579(m, f, e, 14, l1, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
e:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if y != 4 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if z&4 != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l+(D|b)<<2)))
	if n != -1 {
		goto i
	}
j:
	i = 0
k:
	if i == 0 {
		goto b
	}
	d = i
l:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q&65280 == 0 {
		h = d
		goto d
	}
	if q&255 == 10 {
		goto m
	}
	j = d
n:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
	h = j
d:
	Q = *(*int64)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + I
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(u))) = Q
	v = l1
	goto f
h:
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(A) <= uint32(b) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = B + b<<4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if C != 0 {
		d = k
		goto l
	}
	goto b
i:
	o = n
o:
	g = o + l
	E = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if E != b {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if F == 0 {
		i = g
		goto k
	}
p:
	p = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if p != -1 {
		o = p
		goto o
	}
	goto j
m:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = r + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if G == 0 {
		h = s
		goto d
	}
	j = s
	goto n
a:
	return 0
}
func Fn11165(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, l, n, o, p, q, b, r, h, s, t, c, u, v, i, j int32
	var w, e, f, x, y, g, k, z int32
	var A int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if int32(uint32(n)>>(uint(o<<1+6)%32))&3 != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + w
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = d + y
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	if k&65280 == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
a:
	return l1 + 28
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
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
	c = Fn9460(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	A = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	i = c
g:
	j = d + p
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto e
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = s + 1
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	i = t
	goto g
f:
	return 0
}
func Fn11175(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, c, q, g, r, h, s, t, u, v, w, e, i, x, j int32
	var y, z, A, B, f, k, C, l, n, D, o, d int32
	var E int64
	_, _ = t, y
	p = m.G0
	b = p - 48
	m.G0 = b
	E = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	c = Fn9850(m, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if s&1 == 0 {
		goto d
	}
	y = Fn9852(m, g, b+44, b+40, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn11871(m, 8782161, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = -2147483648
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k&64 != 0 {
		d = f
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	l = C - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		d = f
		goto b
	}
	if k&128 != 0 {
		o = f
		goto c
	}
	n = f
e:
	Fn9438(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = n
b:
	m.G0 = b + 48
	return d
a:
	return 0
c:
	Fn27978(m, c)
	a = m.M
	d = o
	goto b
d:
	t = Fn9852(m, g, b+44, b+40, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	v = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Fn11871(m, 8782001, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 2147483647
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i&64 != 0 {
		d = e
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	j = x - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		d = e
		goto b
	}
	if i&128 == 0 {
		n = e
		goto e
	}
	o = e
	goto c
}
func Fn11332(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, r, k, s, f, g, t, l, n, u, h, i, v, o, p int32
	var e, w, q, d, x, y, z, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = r & 4
	if k != 0 {
		goto c
	}
	if uint32(b) < uint32(c) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	return
b:
	if uint32(c) <= uint32(e) {
		goto e
	}
	if k != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = w + e*24
	d = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if d != 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
h:
	j = 4
	goto a
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = b
	i = u + b*24 + 8
i:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if v != 0 {
		e = h
		goto b
	}
	o = 1
	p = h + o
	if c != p {
		h = p
		i = i + 24
		goto i
	}
	j = o
	goto a
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = b
	g = s + b<<4 + 8
k:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if t != 0 {
		e = f
		goto b
	}
	l = 1
	n = f + l
	if c != n {
		f = n
		g = g + 16
		goto k
	}
	j = l
	goto a
c:
	if uint32(b) < uint32(c) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto h
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if x&64 == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = y + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn11386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, c, w, b, x, d, e, l, f, y, g, z, A, n, B, o int32
	var p, q, r, C, s, D, t, E, h, F, i, G, j, H, I, J int32
	var u, k, K, L int32
	var N int64
	_, _ = z, H
	v = m.G0
	c = v - 16
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w&33554431 == 0 {
		goto c
	}
	N = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = N
	b = Fn9847(m, c+8, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto d
	}
	g = d
e:
	z = Fn11736(m, l0, g, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = g
	p = n
	q = B
f:
	if d != 0 {
		goto g
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = o
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s&64 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	t = D - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto b
	}
	if s&128 != 0 {
		goto i
	}
	Fn9438(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	if l3 != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = F + 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) < uint32(G) {
		u = h
		k = i
		goto k
	}
	j = i
l:
	H = Fn11736(m, l0, j, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = J
	k = j
k:
	K = 32
	*(*uint8)(unsafe.Add(a, uint32(u+k+15))) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = k
c:
	m.G0 = c + 16
	return
a:
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = l + d
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(f) < uint32(y) {
		o = f
		p = e
		q = l
		goto f
	}
	g = f
	goto e
g:
	r = 16
	base.MemoryCopy(m, p+q+r, b+r, d)
	goto h
i:
	Fn27978(m, b)
	a = m.M
	goto b
j:
	j = 1
	goto l
}
func Fn11486(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, p, h, q, r, e, c, i, d, s, t int32
	var u, v, f, w, x, y, z, A, B, C, g int32
	_, _, _, _, _ = k, o, w, z, B
	j = m.G0
	b = j - 320
	m.G0 = b
	k = 25640760
	l = *(*int32)(unsafe.Add(a, _consts[135]))
	if l == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, _consts[135]))
	if h <= 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, _consts[137]))
	r = *(*int32)(unsafe.Add(a, _consts[138]))
	e = q + r*(h-1)
h:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(c == 123)&base.B2i32(l0 != 125) != 0 {
		goto b
	}
	if base.B2i32(c == 91)&base.B2i32(l0 != 93) != 0 {
		goto b
	}
	if l0 == 41 {
		goto c
	}
	if c != 40 {
		goto c
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	d = Fn27917(m, b - -64, 256, 9267547, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[139]))
	if t != i {
		goto i
	}
	f = d
j:
	if l0 != 0 {
		goto k
	}
d:
	y = *(*int32)(unsafe.Add(a, _consts[136]))
	z = Fn9980(m, y, b - -64, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = -1
e:
	m.G0 = b + 320
	return g
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	n = *(*int32)(unsafe.Add(a, _consts[136]))
	o = Fn10001(m, n, 0, 9267561, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		g = -1
		goto e
	}
a:
	return 0
c:
	B = 25640760
	C = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, _consts[135])) = C - 1
	g = 0
	goto e
g:
	e = 0
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	u = Fn27917(m, b - -64 + d, 256-d, 8957236, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = u + d
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	w = Fn27917(m, b - -64 + f, 256-f, 9267468, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn11591(m *base.Module, l0 int32) {
	a := m.M
	var o, p, b, q, f, r, s, t, u, g, v, h, w, c, d, x int32
	var y, z, A, i, B, C, j, e, D, E, F, G, H, k, I, l int32
	var J, K, L, N, n, O int32
	_, _, _ = E, G, K
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b&15 == 1 {
		goto b
	}
	if b&256 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b | 256
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if f == 7275 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	m.T0[f].(func(*base.Module, int32))(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = u - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	h = g
g:
	if h != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[140]))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(w+c<<2))) = l0 | 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d&512 == 0 {
		goto h
	}
	i = d
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1024 <= uint32(i) {
		goto j
	}
k:
	Fn9438(m, l0-C)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 25636656
	L = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = c
	N = *(*int32)(unsafe.Add(a, _consts[140]))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(N+c<<2))) = L<<(uint(n)%32) | n
b:
	O = m.G0
	m.G0 = O + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = v
	goto g
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+192))
	if s == 0 {
		goto c
	}
	goto f
a:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d | 512
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = A
	goto i
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j & 1023
	e = int32(uint32(j)>>10) & 1048575
	D = *(*int32)(unsafe.Add(a, _consts[142]))
	if 524288 <= uint32(D) {
		goto l
	}
	E = 25639944
	F = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[143])) = e
	G = 25639960
	H = *(*int32)(unsafe.Add(a, _consts[144]))
	k = 1
	*(*int32)(unsafe.Add(a, _consts[144])) = H - k
	I = *(*int32)(unsafe.Add(a, _consts[145]))
	l = 2
	*(*int32)(unsafe.Add(a, uint32(I+e<<(uint(l)%32)))) = F<<(uint(l)%32) | k
m:
	goto k
l:
	Fn11210(m, l0, e)
	a = m.M
	goto m
}
func Fn11605(m *base.Module) {
	a := m.M
	var A, g, B, b, c, d, C, D, h, i, j, E, k, l, n, o int32
	var p, F, q, r, e, s, G, t, u, v, H, f, w, x, I, y int32
	var J, z int32
	_ = A
	A = 25636356
	g = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = 0
	B = *(*int32)(unsafe.Add(a, _consts[127]))
	if g != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, _consts[127])) = B
	return
c:
	b = g
e:
	*(*int32)(unsafe.Add(a, _consts[127])) = b
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if d&1 != 0 {
		goto f
	}
	h = d
g:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if i == 1 {
		goto h
	}
	j = 25641160
i:
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	k = 2
	l = *(*int32)(unsafe.Add(a, _consts[147]))
	n = l << (uint(k) % 32)
	o = h + E<<(uint(k)%32) + n
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	switch p {
	case 0, 2:
		f = c
		w = i
		goto j
	default:
	}
	m.T0[p].(func(*base.Module, int32, int32))(m, b, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l == 1 {
		goto b
	}
	q = 4
	r = n - q
	e = o + q
k:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto b
	}
	m.T0[s].(func(*base.Module, int32, int32))(m, b, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = 4
	u = r - t
	if u != 0 {
		r = u
		e = e + t
		goto k
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	f = v
	w = H
j:
	if w&255 == 1 {
		goto l
	}
	x = f + 60
m:
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	y = 4
	J = *(*int32)(unsafe.Add(a, uint32(f)+44))
	z = *(*int32)(unsafe.Add(a, uint32(b+I<<(uint(y)%32)+J<<(uint(y)%32)+32)))
	if z != 0 {
		b = z
		goto e
	}
	goto d
f:
	C = *(*int32)(unsafe.Add(a, _consts[47]))
	D = *(*int32)(unsafe.Add(a, uint32(C+d)))
	h = D
	goto g
h:
	j = 25641164
	goto i
a:
	return
l:
	x = b + 28
	goto m
}
func Fn11818(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, E, e, l, F, n, o, G, p, q, H, I, d int32
	var i, f, r, J, K, L, s, N, t, O, u, v, g, P, Q, w int32
	var j, c, R, S, T, U, x, y, z, V, k, A, W, h, X int32
	var Y int64
	B = m.G0
	b = B - 32
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	D = Fn9560(m, C, 8389964, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if e == 0 {
		goto g
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if n == 10 {
		goto h
	}
	p = e
	q = n
i:
	if q&255 != 8 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = I - 48
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	f = int32(uint32(i) >> 3)
	r = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if J&4 != 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t+(O|f)<<2)))
	if u == -1 {
		j = r
		goto c
	}
	v = u
l:
	g = v + t
	P = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if P != f {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if Q != 0 {
		goto d
	}
	c = g
e:
	if c == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x&65280 == 0 {
		h = c
		goto f
	}
	if x&255 == 10 {
		goto n
	}
	k = c
o:
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
	h = k
f:
	Y = *(*int64)(unsafe.Add(a, uint32(h)))
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l1))) = Y
b:
	m.G0 = b + 32
	return
a:
	return
g:
	l = 0
	Fn11869(m, l, 8631161, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	p = o + 8
	q = G
	goto i
j:
	Fn11871(m, 8491377, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
c:
	c = j
	goto e
k:
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(f) < uint32(K) {
		goto p
	}
q:
	c = 0
	goto e
p:
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = L + f<<4
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if N != 0 {
		j = s
		goto c
	}
	goto q
r:
	j = r
	goto c
d:
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if w != -1 {
		v = w
		goto l
	}
	goto r
m:
	R = *(*int32)(unsafe.Add(a, uint32(i)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	Fn11869(m, 0, 8631186, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
n:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = y + 8
	V = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if V == 0 {
		h = z
		goto f
	}
	k = z
	goto o
}
func Fn11823(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, l, z, n, o, A, e, B, g, p, C, D, E, q, F int32
	var r, G, s, t, h, H, I, u, i, f, b, v, J, K, w, x int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, c int32
	var j, Y, y float64
	d = 0
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if k == 10 {
		goto g
	}
	n = l1
	o = k
h:
	if o&255 != 8 {
		goto i
	}
	e = l0 - 48
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	g = int32(uint32(B) >> 3)
	p = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if C&4 != 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	s = *(*int32)(unsafe.Add(a, uint32(r+(G|g)<<2)))
	if s == -1 {
		i = p
		goto c
	}
	t = s
k:
	h = t + r
	H = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if H != g {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if I != 0 {
		goto d
	}
	f = h
e:
	if f == 0 {
		c = d
		goto a
	}
	if l2 != 0 {
		goto l
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	c = base.B2i32(X != 1)
a:
	return c
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	n = l + 8
	o = z
	goto h
i:
	Fn11871(m, 8491377, 0)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return 0
	}
f:
	return 0
c:
	f = i
	goto e
j:
	D = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(g) < uint32(D) {
		goto m
	}
n:
	f = 0
	goto e
m:
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	q = E + g<<4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if F != 0 {
		i = q
		goto c
	}
	goto n
o:
	i = p
	goto c
d:
	u = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if u != -1 {
		t = u
		goto k
	}
	goto o
l:
	b = f
p:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if v == 10 {
		W = *(*int32)(unsafe.Add(a, uint32(b)))
		b = W + 8
		goto p
	}
	switch v - 3 {
	case 0:
		goto b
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
	default:
		c = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+8))
	return base.B2i32(V != 0)
u:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+20))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	if R == 3283 {
		c = 1
		goto a
	}
	S = Fn11660(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	return S
t:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+24))
	return base.B2i32(O != 0)
b:
	return 1
s:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if 1 < uint32(x) {
		goto b
	}
	if x == 0 {
		c = d
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if L == 48 {
		c = d
		goto a
	}
	goto b
r:
	j = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(j, j) != 0 {
		goto v
	}
	y = j
w:
	if base.F64_ne(y, float64(0)) != 0 {
		goto b
	}
	c = d
	goto a
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	return base.B2i32(J != 0)
v:
	Fn11636(m, 18)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)))
	y = Y
	goto w
}
func Fn12053(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, t, i, j, u, k, g, l, c, n, b, o, d, v, p, w int32
	var x, y, h, q, e, r, z, s int32
	f = 0
	t = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if t == f {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(a, _consts[149]))
	if l0 == 0 {
		goto a
	}
	if l0 < c {
		goto d
	}
	if c <= 0 {
		goto a
	}
	n = c & 3
	if 4 <= uint32(c) {
		goto e
	}
	q = f
f:
	e = q << 2
	r = n
g:
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(e+l1))) = z
	s = r - 1
	if s != 0 {
		e = e + 4
		r = s
		goto g
	}
a:
	return c
b:
	i = 64
	j = m.Gophper.User_ids(m, int32(25665104), i)
	a = m.M
	u = 1
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(u)
	k = 0
	if k < j {
		goto h
	}
	g = k
i:
	if 64 <= g {
		goto j
	}
	l = g
k:
	*(*int32)(unsafe.Add(a, _consts[149])) = l
	goto c
h:
	g = j
	goto i
j:
	l = i
	goto k
d:
	*(*int32)(unsafe.Add(a, _consts[51])) = 28
	return -1
e:
	b = 0
	o = f
l:
	d = b + l1
	v = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	p = 4
	w = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(d+p))) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = y
	h = o + p
	if c&2147483644 != h {
		b = b + 16
		o = h
		goto l
	}
	if n == 0 {
		goto a
	}
	q = h
	goto f
}
func Fn12225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, n, u, e, o, f, p, g, q, b, r, v, w, x, y, h int32
	var z, i, A, s, c, j, t, k, l int32
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = u - 1
	o = e & l4
	f = n + o*20
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if p == d {
		goto h
	}
	g = 0
	q = p
	b = f
i:
	if q != l4|-2147483648 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v == 0 {
		goto b
	}
	if l1 != r {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w != l2 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x == l3 {
		goto c
	}
b:
	y = Fn27948(m, r, l1)
	a = m.M
	if y != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l2 == 0 {
		goto d
	}
	if h == 0 {
		goto d
	}
	z = Fn27948(m, h, l2)
	a = m.M
	if z == 0 {
		goto e
	}
a:
	s = g + (o + 1)
	if s&e != 0 {
		goto j
	}
	c = n
k:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == 0 {
		k = c
		l = d
		goto f
	}
	t = g + 1
	if uint32(t) <= uint32((s-j)&e) {
		g = t
		q = j
		b = c
		goto i
	}
	k = c
	l = d
f:
	*(*int32)(unsafe.Add(a, uint32(l5))) = l
	return k
h:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	return f
c:
	k = b
	l = 1
	goto f
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l3 == 0 {
		goto g
	}
	if i == 0 {
		goto g
	}
	A = Fn27948(m, i, l3)
	a = m.M
	if A != 0 {
		goto a
	}
	goto c
d:
	if l2|h != 0 {
		goto a
	}
	goto e
g:
	if l3|i != 0 {
		goto a
	}
	goto c
j:
	c = b + 20
	goto k
}
func Fn12234(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, c, k, B, l, n, d, C, o, b, p, D, q, r, s int32
	var t, E, F, u, v, w, x, f, g, G, h, e, H, I, y, J int32
	var z, A, K int32
	i = 0
	if l0 == i {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = c + j*20
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B == 0 {
		goto e
	}
	l = c
f:
	n = l + 20
	if uint32(n) < uint32(k) {
		goto g
	}
	d = c
h:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C != 0 {
		l = d
		goto f
	}
	o = d
i:
	b = o
	p = i
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if D == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if q == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn12305(m, q, l1, r, s, t)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F == 0 {
		goto a
	}
	u = s
	v = t
	w = r
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if x == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if w != g {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != u {
		goto m
	}
	if h == v {
		goto a
	}
	e = h
d:
	Fn12305(m, x, l1, g, f, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I != 0 {
		u = f
		v = e
		w = g
		goto k
	}
a:
	y = b + 20
	if uint32(k) <= uint32(y) {
		goto n
	}
	z = y
o:
	A = p + 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(A) < uint32(K) {
		b = z
		p = A
		goto j
	}
b:
	return
e:
	o = c
	goto i
g:
	d = n
	goto h
c:
	return
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = G
	goto d
m:
	e = h
	goto d
n:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = J
	goto o
}
func Fn12266(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, f, v, b, w, x, y, z, A, B, c, g, r, s, C, D int32
	var E, l, q, F, d, G, H, I, J, K, L, e, k, N, h, n int32
	var O, P, Q, i, R, t, o, S, p, T, j int32
	u = m.G0
	f = u - 32
	m.G0 = f
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if v&16 == 0 {
		goto j
	}
k:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if s != 0 {
		goto l
	}
	l = 0
m:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q != 1 {
		h = l
		n = q
		goto g
	}
	if l != 0 {
		h = l
		n = q
		goto g
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if F&16 == 0 {
		goto n
	}
	d = 0
	if l1 == d {
		e = d
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch G - 97 {
	case 0:
		goto o
	default:
		e = d
	case 6:
		goto p
	case 11:
		goto q
	case 16:
		goto r
	}
a:
	k = e
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = k
	n = N
g:
	if n != 1 {
		i = h
		goto i
	}
	if h != 0 {
		i = h
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if O != l0 {
		goto h
	}
	P = Fn12372(m, l0, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	i = P
i:
	if i != 0 {
		goto s
	}
h:
	Fn12253(m, l0, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	j = 0
c:
	m.G0 = f + 32
	return j
j:
	b = 0
	if l1 == b {
		c = b
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch w - 97 {
	case 0:
		goto t
	default:
		c = b
	case 6:
		goto u
	case 11:
		goto v
	case 16:
		goto w
	}
b:
	g = c
f:
	if g != 0 {
		j = g
		goto c
	}
	goto k
w:
	B = Fn12625(m, l1, 8453920)
	a = m.M
	if B == 0 {
		c = b
		goto b
	}
	c = 25496288
	goto b
t:
	z = Fn12625(m, l1, 8627710)
	a = m.M
	if z != 0 {
		goto x
	}
	A = Fn12625(m, l1, 8523172)
	a = m.M
	if A == 0 {
		c = b
		goto b
	}
	g = 25496208
	goto f
u:
	y = Fn12625(m, l1, 8478903)
	a = m.M
	if y == 0 {
		c = b
		goto b
	}
	g = 25496048
	goto f
v:
	x = Fn12625(m, l1, 8473150)
	a = m.M
	if x == 0 {
		c = b
		goto b
	}
	g = 25495968
	goto f
x:
	g = 25496128
	goto f
s:
	t = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if t == 3 {
		goto y
	}
	if l2 == 0 {
		j = i
		goto c
	}
	if t != 2 {
		j = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	p = 0
	Fn12326(m, l0, 1, 29, 3, l1, p, p, p, 9344992, f+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	j = p
	goto c
l:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = m.T0[s].(func(*base.Module, int32, int32) int32)(m, C, l1)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		l = D
		goto m
	}
e:
	return 0
n:
	h = 0
	n = 1
	goto g
r:
	L = Fn12625(m, l1, 8453920)
	a = m.M
	if L == 0 {
		e = d
		goto a
	}
	e = 25496288
	goto a
o:
	J = Fn12625(m, l1, 8627710)
	a = m.M
	if J != 0 {
		goto z
	}
	K = Fn12625(m, l1, 8523172)
	a = m.M
	if K == 0 {
		e = d
		goto a
	}
	k = 25496208
	goto d
p:
	I = Fn12625(m, l1, 8478903)
	a = m.M
	if I == 0 {
		e = d
		goto a
	}
	k = 25496048
	goto d
q:
	H = Fn12625(m, l1, 8473150)
	a = m.M
	if H == 0 {
		e = d
		goto a
	}
	k = 25495968
	goto d
z:
	k = 25496128
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	o = 0
	Fn12326(m, l0, 1, 28, 3, l1, o, o, o, 9308819, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	j = o
	goto c
}
func Fn12338(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, C, h, b, D, E, q, j, r, k, l, F, G, s, H, t int32
	var u, v, w, I, e, n, J, o, K, L, c, x, N, O, d, P int32
	var y, Q, R, S, T, z, U, V, W, A, X, B, i, p, Y, f int32
	g = 0
	C = m.G0
	h = C - 16
	m.G0 = h
	if l0 != 0 {
		goto f
	}
g:
	Fn12184(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = 115
b:
	m.G0 = h + 16
	return f
h:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = E | 1
	q = 0
	if l1 == q {
		e = q
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = 9164328
	if j != r {
		goto i
	}
j:
	v = 0
k:
	w = v
l:
	if w != 0 {
		e = l1
		goto d
	}
	Fn12184(m, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = 0
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == n {
		f = g
		goto b
	}
	if n != 0 {
		goto m
	}
	o = Fn12132(m, 6000)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(x) < uint32(N) {
		goto o
	}
	B = g
	i = o
p:
	if i == 0 {
		goto e
	}
	if l0 == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p + Y
e:
	f = B
	goto b
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto h
	}
	goto g
a:
	return 0
i:
	if j == 0 {
		goto q
	}
	k = j
	l = r
r:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[154]))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[154]))))
	t = G - H
	if t != 0 {
		v = t
		goto k
	}
	u = 1
	if s != 0 {
		k = k + u
		l = l + u
		goto r
	}
	goto j
q:
	w = -1
	goto l
m:
	Fn12184(m, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = g
	goto b
n:
	Fn12184(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = 2
	goto b
o:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = O - x
	if c == 0 {
		goto c
	}
	if d == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if P&3 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(y) < uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y - d
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + d
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R - d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = S + d
	T = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if T&64 != 0 {
		goto s
	}
	z = 4000
t:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	U = Fn12182(m, b, h+12, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto u
	}
	A = g
v:
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = A
	i = X
	goto p
s:
	z = -1
	goto t
u:
	W = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = W
	goto v
}
func Fn12438(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, C, D, s, E, t, d, e, j, F, f, k, G, H, I, u int32
	var l, v, w, n, J, K, o, x, c, p, L, N, g, q, O, P int32
	var Q, y, r, z, A, h, R, S, B, i, T int32
	b = 0
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < b {
		goto f
	}
	if l0 == 0 {
		i = b
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s == 18 {
		i = b
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if E == l1 {
		i = b
		goto b
	}
	if s != 1 {
		c = b
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if t == 0 {
		c = b
		goto d
	}
	d = b
	e = t
g:
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j == 0 {
		n = d
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if F == 18 {
		n = d
		goto e
	}
	f = j
	k = 0
h:
	G = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if l1 != G {
		goto i
	}
	l = k
j:
	v = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if v != 0 {
		f = v
		k = l
		goto h
	}
	if l < 0 {
		goto k
	}
	w = d
l:
	n = w
e:
	J = Fn12439(m, e, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J < 0 {
		goto m
	}
	o = n
n:
	x = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if x != 0 {
		d = o
		e = x
		goto g
	}
	c = o
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == 0 {
		h = c
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if L == 5 {
		h = c
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if N == 18 {
		h = c
		goto c
	}
	g = p
	q = 0
o:
	O = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if l1 != O {
		goto p
	}
	r = q
q:
	z = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if z != 0 {
		g = z
		q = r
		goto o
	}
	if r < 0 {
		goto r
	}
	A = c
s:
	h = A
c:
	R = Fn12439(m, l0, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R < 0 {
		goto t
	}
	B = h
u:
	i = B
b:
	T = m.G0
	m.G0 = T + 32
	return i
f:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	H = Fn12438(m, f, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H < 0 {
		goto v
	}
	u = k
w:
	l = u
	goto j
a:
	return 0
v:
	u = -1
	goto w
k:
	w = -1
	goto l
m:
	o = -1
	goto n
p:
	P = Fn12438(m, g, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P < 0 {
		goto x
	}
	y = q
y:
	r = y
	goto q
x:
	y = -1
	goto y
r:
	A = -1
	goto s
t:
	B = -1
	goto u
}
func Fn12616(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, e, f, x, n, g, y, z, A, o, i, B, b, C, D, E int32
	var F, j, G, H, I, k, c, J, p, l, K, L, q, r, s, N int32
	var h, t, O, P, u, Q, R, S, v, d int32
	w = m.G0
	e = w - 16
	m.G0 = e
	f = -1
	if l0 == 0 {
		d = f
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 0 {
		d = f
		goto a
	}
	n = 4000
	if l1 <= n {
		goto h
	}
	g = l1
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if y == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o != 0 {
		b = o
		goto c
	}
	i = Fn12132(m, 6000)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
	if i != 0 {
		b = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 2
	d = f
a:
	m.G0 = e + 16
	return d
h:
	g = n
	goto i
e:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if O == 0 {
		d = t
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if P != 0 {
		goto l
	}
	u = g
m:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	Q = Fn12182(m, l0, e+12, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if Q != 0 {
		goto n
	}
	v = S
o:
	d = v
	goto a
j:
	t = 0
	goto e
c:
	C = Fn12137(m, b, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C < 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = 0
	if b == j {
		k = j
		goto f
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if G&3 != 0 {
		k = j
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = H + I
f:
	c = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, F, k, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if 0 < c {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 8844
	if 0 <= c {
		goto g
	}
	if c == -1 {
		goto q
	}
	p = 0 - c
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = p
s:
	d = -1
	goto a
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = A
	goto c
b:
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 2
	d = f
	goto a
g:
	l = -1
	if b == 0 {
		h = l
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if K&7 != 0 {
		h = l
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(L-q) < uint32(c) {
		h = l
		goto d
	}
	r = c + q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(N+r))) = uint8(s)
	h = s
d:
	if 0 <= h {
		t = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 2
	goto s
q:
	p = 1500
	goto r
l:
	u = -1
	goto m
n:
	v = -1
	goto o
}
func Fn12635(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, l, n, b, q, h, r, s, e, t, i, u, v, j, o int32
	var f, p, w, g, x, y, d int32
	c = 0
	if l2 < c {
		goto d
	}
	b = l2
e:
	if l0 != 0 {
		goto f
	}
	if l1 != 0 {
		goto g
	}
	return 0
a:
	return d
h:
	j = Fn27955(m, l0)
	a = m.M
	if b^2147483647 < j {
		d = c
		goto a
	}
	o = 0
	if o < j {
		goto i
	}
	f = o
j:
	p = f + b
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	g = m.T0[w].(func(*base.Module, int32) int32)(m, p+1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if g == 0 {
		d = c
		goto a
	}
	if f != 0 {
		goto k
	}
l:
	if b != 0 {
		goto m
	}
n:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(g+p))) = uint8(y)
	d = g
	goto a
c:
	e = Fn27955(m, l0)
	a = m.M
	if e < 0 {
		d = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	i = m.T0[t].(func(*base.Module, int32) int32)(m, e+1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if i == 0 {
		d = c
		goto a
	}
	if e != 0 {
		goto o
	}
p:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(i+e))) = uint8(v)
	return i
f:
	if l1 == 0 {
		goto c
	}
	if b != 0 {
		goto h
	}
	goto c
g:
	q = *(*int32)(unsafe.Add(a, _consts[12]))
	h = m.T0[q].(func(*base.Module, int32) int32)(m, b+1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if h == 0 {
		d = c
		goto a
	}
	if b != 0 {
		goto q
	}
r:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(h+b))) = uint8(s)
	return h
s:
	if l0 != 0 {
		goto c
	}
	return 0
d:
	if l1 == 0 {
		goto s
	}
	k = Fn27955(m, l1)
	a = m.M
	l = 0
	if l < k {
		goto t
	}
	n = l
u:
	b = n
	goto e
t:
	n = k
	goto u
b:
	return 0
q:
	base.MemoryCopy(m, h, l1, b)
	goto r
o:
	base.MemoryCopy(m, i, l0, e)
	goto p
i:
	f = j
	goto j
k:
	base.MemoryCopy(m, g, l0, f)
	goto l
m:
	base.MemoryCopy(m, f+g, l1, b)
	goto n
}
func Fn12782(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, c, p, k, i, q, r, l, s, d, t, u, b, v, e int32
	var w, j, x, f, y, g, z int32
	var h int64
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if c <= p {
		goto d
	}
e:
	u = *(*int32)(unsafe.Add(a, _consts[12]))
	b = m.T0[u].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = 3
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j + 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(x+j<<2))) = b
	g = b
b:
	z = m.G0
	m.G0 = z + 32
	return g
c:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	f = 0
	Fn12202(m, f, f, f, 14, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	goto b
d:
	if c <= 0 {
		goto h
	}
	if 536870911 < uint32(c) {
		goto g
	}
	k = 1
	i = int32(uint32(c+k)>>(uint(k)%32)) + c
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	r = *(*int32)(unsafe.Add(a, _consts[155]))
	l = m.T0[r].(func(*base.Module, int32, int32) int32)(m, q, i<<2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if l == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l
	goto e
h:
	i = 4
	goto i
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	d = 0
	Fn12202(m, d, d, d, 14, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	e = 0
	Fn12202(m, e, e, e, 14, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
	goto b
}
func Fn12786(m *base.Module, l0 int32) {
	a := m.M
	var f, v, w, g, h, c, i, j, x, b, k, y, z, l, A, B int32
	var C, D, E, d, n, F, o, G, H, p, I, q, e, r, J, K int32
	var L, s, N, O, t, P, Q, u, R, S, T, U int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto c
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if g != 0 {
		goto e
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if p != 0 {
		goto g
	}
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if u != 0 {
		goto i
	}
b:
	T = *(*int32)(unsafe.Add(a, _consts[156]))
	m.T0[T].(func(*base.Module, int32))(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return
c:
	v = *(*int32)(unsafe.Add(a, _consts[156]))
	m.T0[v].(func(*base.Module, int32))(m, f)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto d
	}
a:
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < h {
		goto j
	}
	o = g
k:
	G = *(*int32)(unsafe.Add(a, _consts[156]))
	m.T0[G].(func(*base.Module, int32))(m, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto f
j:
	c = 0
	i = h
	j = 0
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b = *(*int32)(unsafe.Add(a, uint32(x+c)))
	if b != 0 {
		goto m
	}
	d = i
n:
	n = j + 1
	if n < d {
		c = c + 4
		i = d
		j = n
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	o = F
	goto k
m:
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if k != 0 {
		goto o
	}
p:
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if l != 0 {
		goto q
	}
r:
	C = *(*int32)(unsafe.Add(a, _consts[156]))
	m.T0[C].(func(*base.Module, int32))(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = E
	goto n
o:
	y = *(*int32)(unsafe.Add(a, _consts[156]))
	m.T0[y].(func(*base.Module, int32))(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto p
q:
	A = *(*int32)(unsafe.Add(a, _consts[156]))
	m.T0[A].(func(*base.Module, int32))(m, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto r
g:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 0 < I {
		goto s
	}
	t = p
t:
	P = *(*int32)(unsafe.Add(a, _consts[156]))
	m.T0[P].(func(*base.Module, int32))(m, t)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto h
s:
	q = 0
	e = q
	r = q
u:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	K = *(*int32)(unsafe.Add(a, uint32(J+e)))
	Fn12792(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = r + 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if s < N {
		e = e + 4
		r = s
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	t = O
	goto t
i:
	R = *(*int32)(unsafe.Add(a, _consts[156]))
	m.T0[R].(func(*base.Module, int32))(m, u)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12875(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, n, d, o, f, p, g, q, r, s, h, t, u, v, w, x int32
	var y, z, e, A, i, j, B, k, C, D, E, F, G, H, I, J int32
	var b, l int32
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
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, _consts[156]))
	m.T0[u].(func(*base.Module, int32))(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[156]))
	m.T0[w].(func(*base.Module, int32))(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b+l<<2))) = l1
	goto d
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if y < z {
		b = c
		goto b
	}
	e = Fn12620(m, c, 4, l0+76, 40)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = e
	b = e
	goto b
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if c != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = 171798691840
	n = *(*int32)(unsafe.Add(a, _consts[12]))
	d = m.T0[n].(func(*base.Module, int32) int32)(m, 160)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = d
	if d != 0 {
		b = d
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto i
	}
	g = 0
j:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12202(m, f, g, r, 19, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if h != 0 {
		b = h
		goto b
	}
	goto f
a:
	return
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = p
	goto j
h:
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == i {
		goto k
	}
	k = i
l:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = C + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12202(m, j, k, D, 19, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, _consts[156]))
	m.T0[G].(func(*base.Module, int32))(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[156]))
	m.T0[I].(func(*base.Module, int32))(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
k:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = B
	goto l
}
func Fn12981(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, j, o, p, q, r, s, k, t, b, d, g, e, l, n int32
	var h, u, i, v, w int32
	f = 0
	c = l1
f:
	if c == 0 {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j != 26 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k != 0 {
		c = k
		goto f
	}
	b = f
a:
	d = l1
h:
	g = 0
	if d == g {
		i = g
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 26 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n != 0 {
		d = n
		goto h
	}
	i = g
c:
	v = Fn12936(m, l0, b, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto j
	}
	return v
k:
	b = 9001877
	goto a
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b = t
	goto a
l:
	if j != 2000 {
		b = f
		goto a
	}
	goto d
g:
	switch j - 1 {
	case 0:
		goto k
	case 1, 2, 5, 6, 7, 8, 9, 10, 11, 12, 18, 19, 20:
		b = f
		goto a
	case 3, 4:
		goto m
	case 13:
		goto n
	case 14:
		goto o
	case 15:
		goto p
	case 16, 21, 22, 23:
	case 17:
		goto d
	default:
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b = s
	goto a
m:
	r = *(*int32)(unsafe.Add(a, uint32(c)+112))
	b = r
	goto a
p:
	q = *(*int32)(unsafe.Add(a, uint32(c)+52))
	b = q
	goto a
o:
	p = *(*int32)(unsafe.Add(a, uint32(c)+56))
	b = p
	goto a
n:
	o = *(*int32)(unsafe.Add(a, uint32(c)+52))
	b = o
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(d+h)))
	i = u
	goto c
e:
	if e != 2000 {
		i = g
		goto c
	}
	h = 12
	goto b
q:
	h = 16
	goto b
r:
	h = 8
	goto b
i:
	if 24 < uint32(e) {
		goto e
	}
	l = int32(1) << (uint(e) % 32)
	if l&114738 != 0 {
		goto r
	}
	if l&29491200 != 0 {
		goto q
	}
	if e != 18 {
		goto e
	}
	h = 4
	goto b
j:
	return 0
}
func Fn13164(m *base.Module, l0 int32) {
	a := m.M
	var i, c, j, d, e, k, v, l, n, w, x, y, b, o, z, p int32
	var A, f, q, B, g, h, C, D, E, F, r, G, H, s, I, t int32
	var J, K, u, L, N, O, P int32
	i = 0
	if l0 != 0 {
		goto f
	}
g:
	return
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto h
	}
	if c <= 0 {
		goto b
	}
	f = 28
	q = i
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = B + f
	h = *(*int32)(unsafe.Add(a, uint32(g-4)))
	if h == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(g-28)))
	if C == 11 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, _consts[156]))
	m.T0[E].(func(*base.Module, int32))(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r != 0 {
		goto k
	}
l:
	s = q + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s < I {
		f = f + 40
		q = s
		goto i
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t != 0 {
		goto m
	}
n:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u != 0 {
		goto o
	}
d:
	O = *(*int32)(unsafe.Add(a, _consts[156]))
	m.T0[O].(func(*base.Module, int32))(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto g
h:
	if 0 < c {
		goto p
	}
	p = j
q:
	Fn12153(m, p)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
p:
	d = 24
	e = c
	k = i
r:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = v + d
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		b = e
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l-24)))
	if w != 11 {
		b = e
		goto e
	}
	Fn13165(m, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = y
e:
	o = k + 1
	if o < b {
		d = d + 40
		e = b
		k = o
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = z
	goto q
a:
	return
j:
	Fn13165(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
k:
	G = *(*int32)(unsafe.Add(a, _consts[156]))
	m.T0[G].(func(*base.Module, int32))(m, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto l
m:
	J = *(*int32)(unsafe.Add(a, _consts[156]))
	m.T0[J].(func(*base.Module, int32))(m, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto n
o:
	L = *(*int32)(unsafe.Add(a, _consts[156]))
	m.T0[L].(func(*base.Module, int32))(m, u)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn13187(m *base.Module, l0 int32) {
	a := m.M
	var d, g, b, h, e, i, q, r, s, j, t, u, v, w, k, c int32
	var l, f, n, x, y, z, o, A, B, C, D, E, F, G, H, p int32
	var I, J, K, L, N, O, P int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if d != 0 {
		goto d
	}
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Fn12220(m, G, 8810)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = p
	I = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn12220(m, I, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn12220(m, K, 8923)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	Fn12204(m, l0+136)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[156]))
	m.T0[O].(func(*base.Module, int32))(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
d:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g != 0 {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k != 0 {
		goto h
	}
i:
	E = *(*int32)(unsafe.Add(a, _consts[156]))
	m.T0[E].(func(*base.Module, int32))(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto e
f:
	b = g
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e != 0 {
		goto k
	}
l:
	v = *(*int32)(unsafe.Add(a, _consts[156]))
	m.T0[v].(func(*base.Module, int32))(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h != 0 {
		b = h
		goto j
	}
	goto g
k:
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if i != 0 {
		goto m
	}
	j = e
n:
	t = *(*int32)(unsafe.Add(a, _consts[156]))
	m.T0[t].(func(*base.Module, int32))(m, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto l
m:
	q = *(*int32)(unsafe.Add(a, _consts[156]))
	m.T0[q].(func(*base.Module, int32))(m, i)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+4))
		j = s
		goto n
	}
a:
	return
h:
	c = k
o:
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		goto p
	}
q:
	C = *(*int32)(unsafe.Add(a, _consts[156]))
	m.T0[C].(func(*base.Module, int32))(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto o
	}
	goto i
p:
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if n != 0 {
		goto r
	}
	o = f
s:
	A = *(*int32)(unsafe.Add(a, _consts[156]))
	m.T0[A].(func(*base.Module, int32))(m, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto q
r:
	x = *(*int32)(unsafe.Add(a, _consts[156]))
	m.T0[x].(func(*base.Module, int32))(m, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = z
	goto s
}
func Fn13194(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, c, o, j, k, p, e, q, r, s, f, t, u, v, b int32
	var w, l, n, x, y, z, g, A, B, C int32
	var d int64
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == h {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(i)+200))
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o == 0 {
		goto b
	}
	if l1 != 0 {
		goto d
	}
	j = 9355702
e:
	k = Fn12622(m, j)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if k == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = 4
	t = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u - 1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = k
	return f
b:
	v = *(*int32)(unsafe.Add(a, _consts[12]))
	b = m.T0[v].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto i
	}
c:
	return h
d:
	j = l1
	goto e
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+132))
	r = *(*int32)(unsafe.Add(a, uint32(e)+128))
	Fn12202(m, q, 0, r, 12, e+136)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
j:
	return 0
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	if l1 != 0 {
		goto k
	}
	l = 9355702
l:
	n = Fn12622(m, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n != 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, _consts[156]))
	m.T0[y].(func(*base.Module, int32))(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
k:
	l = l1
	goto l
m:
	return b
i:
	A = *(*int32)(unsafe.Add(a, uint32(g)+132))
	B = *(*int32)(unsafe.Add(a, uint32(g)+128))
	Fn12202(m, A, 0, B, 12, g+136)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13246(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, D, j, E, q, F, G, d, H, I, J, K, L, N, k, O int32
	var P, e, r, s, Q, b, R, S, l, T, t, U, V, f, W, X int32
	var Y, Z, aa, ab, n, ac, ad, g, u, v, ae, w, af, ag, ah, x int32
	var ai, c, aj, ak, o, al, y, am, an, h, ao, ap, aq, ar, as, at int32
	var p, au, av, i, z, A, aw, B, ax, ay, az, aA, aB int32
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch E - 10 {
	case 0:
		goto h
	case 1:
		goto d
	default:
	}
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto i
	}
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if s != -1 {
		goto k
	}
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x != -1 {
		goto m
	}
n:
	if e == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+212))
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = aA - 1
d:
	aB = m.G0
	m.G0 = aB + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q == -1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F != -1 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	d = G + q*40
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if H != 10 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if I != 6 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J != -1 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if K != 1 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = N - 4
	if 9 < uint32(k) {
		goto a
	}
	if int32(base.Ui32(int32(519))>>(uint(k)%32))&1 == 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[157]))))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = O
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	goto a
i:
	r = *(*int32)(unsafe.Add(a, uint32(e)+212))
	if 4999 < r {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = r + 1
	goto j
k:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b = Q + s*40
	R = m.G0
	m.G0 = R - 32
	S = m.G0
	if S < 0 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	switch T - 10 {
	case 0:
		goto p
	case 1:
		goto e
	default:
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto q
	}
r:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v != -1 {
		goto s
	}
t:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w != -1 {
		goto u
	}
v:
	if g == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+212))
	*(*int32)(unsafe.Add(a, uint32(g)+212)) = ag - 1
e:
	ah = m.G0
	m.G0 = ah + 32
	goto l
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == -1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U != -1 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f = V + t*40
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if W != 10 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if X != 6 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if Y != -1 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if Z != 1 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = ab - 4
	if 9 < uint32(n) {
		goto b
	}
	if int32(base.Ui32(int32(519))>>(uint(n)%32))&1 == 0 {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[157]))))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	goto b
q:
	u = *(*int32)(unsafe.Add(a, uint32(g)+212))
	if 4999 < u {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+212)) = u + 1
	goto r
s:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Fn13246(m, l0, ae+v*40)
	a = m.M
	goto t
u:
	af = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Fn13246(m, l0, af+w*40)
	a = m.M
	goto v
m:
	ai = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c = ai + x*40
	aj = m.G0
	m.G0 = aj - 32
	ak = m.G0
	if ak < 0 {
		goto w
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	switch al - 10 {
	case 0:
		goto x
	case 1:
		goto f
	default:
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != 0 {
		goto y
	}
z:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A != -1 {
		goto A
	}
B:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B != -1 {
		goto C
	}
D:
	if i == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)+212))
	*(*int32)(unsafe.Add(a, uint32(i)+212)) = ay - 1
f:
	az = m.G0
	m.G0 = az + 32
	goto n
w:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y == -1 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if am != -1 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)+8))
	h = an + y*40
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if ao != 10 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ap != 6 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aq != -1 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ar != 1 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if as != 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = at - 4
	if 9 < uint32(p) {
		goto c
	}
	if int32(base.Ui32(int32(519))>>(uint(p)%32))&1 == 0 {
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[157]))))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au
	av = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = av
	goto c
y:
	z = *(*int32)(unsafe.Add(a, uint32(i)+212))
	if 4999 < z {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+212)) = z + 1
	goto z
A:
	aw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Fn13246(m, l0, aw+A*40)
	a = m.M
	goto B
C:
	ax = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Fn13246(m, l0, ax+B*40)
	a = m.M
	goto D
}
func Fn13497(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, e, s, k, t, u, v, w, l, x, f, y, z, g, A int32
	var B, C, D, E, F, G, H, I, n, J, K, L, N, O, d, P int32
	var Q, h, R, o, p, q, i, j, c int32
	r = m.G0
	b = r - 32
	m.G0 = b
	e = -1
	if l0 == 0 {
		c = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s != 0 {
		c = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	t = base.B2i32(k == 1)
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = t
	if k == 1 {
		c = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if u == 0 {
		goto g
	}
	f = 0
	if l0 == f {
		g = f
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y != 0 {
		g = f
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	g = z
c:
	if g == 0 {
		goto h
	}
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8987124, 2979, 8640844)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 20, 407, n, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
i:
	i = e
	j = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = j
	c = i
b:
	m.G0 = b + 32
	return c
g:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8987124, 2960, 8640844)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 20, 276, l, l)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto i
	}
a:
	return 0
e:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if P != 1 {
		c = d
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if Q != 0 {
		c = d
		goto b
	}
	h = Fn14951(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if h == 0 {
		i = d
		j = 2
		goto d
	}
	o = 2
	if h&-8388608 == 16777216 {
		goto j
	}
	p = 1
k:
	if h < 0 {
		goto l
	}
	q = p
m:
	i = d
	j = q
	goto d
f:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = *(*int32)(unsafe.Add(a, uint32(K)+60))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = N
	goto e
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2017)))
	if A&1 == 0 {
		goto f
	}
	B = Fn14208(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	F = Fn13485(m, l0, b+12, 9063)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = F
	goto e
j:
	p = o
	goto k
l:
	q = o
	goto m
}
func Fn13740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, b, h, i, j, e, k, l, n, o, p, q, r, s, c int32
	var t, u, f, v, w, x, y, z, A, B, C, D int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2432))
	if uint32(d) < uint32(g) {
		goto d
	}
e:
	Fn14959(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8979225, 1119, 8877608)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 317)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return -2
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(e) < uint32(l2) {
		goto g
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if o&2 != 0 {
		goto h
	}
	c = e
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c - l2
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t + l2
	if c != l2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	f = u + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+2436)) = f
	v = *(*int32)(unsafe.Add(a, uint32(l0)+2432))
	if v != f {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w&16 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+1008))
	if x != 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if y&2 != 0 {
		goto j
	}
c:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+992))
	Fn15841(m, C, 8979225, 284)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+2444)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+992)) = 0
b:
	return 1
d:
	b = l0 + d*44 + 1020
	if l1 == b {
		goto f
	}
	goto e
a:
	return 0
g:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8979225, 1125, 8877608)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return -2
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15844(m, p+q, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = s
	goto i
j:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+992))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+1000))
	Fn15844(m, z, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13768(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, l, u, d, n, v, e, o, w, f, p, x, g, q, y, h int32
	var r, z, i, s, A, j, t, B, k, C, D, E, c int32
	b = 1
	l = l0 + 2459
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	d = u + b
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(d)
	if d&255 == d {
		c = b
		goto a
	}
	n = l0 + 2458
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	e = v + 1
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(e)
	if e&255 == e {
		c = b
		goto a
	}
	o = l0 + 2457
	w = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	f = w + 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(f)
	if f&255 == f {
		c = b
		goto a
	}
	p = l0 + 2456
	x = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	g = x + 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(g)
	if g&255 == g {
		c = b
		goto a
	}
	q = l0 + 2455
	y = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	h = y + 1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(h)
	if h&255 == h {
		c = b
		goto a
	}
	r = l0 + 2454
	z = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	i = z + 1
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(i)
	if i&255 == i {
		c = b
		goto a
	}
	s = l0 + 2453
	A = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	j = A + 1
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(j)
	if j&255 == j {
		c = b
		goto a
	}
	t = l0 + 2452
	B = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	k = B + 1
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(k)
	if k&255 == k {
		c = b
		goto a
	}
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	Fn14960(m, 8979225, 2075, 8581311)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	Fn13731(m, l0, 80, 327)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	c = 0
a:
	return c
b:
	return 0
}
func Fn14212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, A, B, h, i, e, j, r, C, D, c, k, s, p, l, q int32
	var n, d, f, o, t, E, u, v, F, G, H, I, g, J, w, K int32
	var L, N, x, y, z int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = A & -16
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = l1
	i = B
	e = 0
	j = l2 - 1
b:
	if 0 < i {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	g = Fn14239(m, G, H, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	if g <= 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	i = g
	goto b
f:
	return z
c:
	if j <= 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = 1
h:
	k = h + c
	s = 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c+(C+D)-s))))
	*(*uint8)(unsafe.Add(a, uint32(k-s))) = uint8(p)
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = base.B2i32(p == 10)
	if p == 10 {
		n = l
		d = c
		f = k
		o = q
		goto a
	}
	if l <= c {
		n = l
		d = c
		f = k
		o = q
		goto a
	}
	if c < j {
		c = c + 1
		goto h
	}
	n = l
	d = c
	f = k
	o = q
a:
	t = n - d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E + d
	u = d + e
	if o == 0 {
		goto i
	}
j:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(F)
	return u
g:
	r = 0
	n = i
	d = r
	f = h
	o = r
	goto a
i:
	v = j - d
	if v != 0 {
		h = f
		i = t
		e = u
		j = v
		goto b
	}
	goto j
d:
	return 0
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	K = *(*int32)(unsafe.Add(a, uint32(w)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	N = *(*int32)(unsafe.Add(a, uint32(w)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = L | N&15
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(x)
	if x < e {
		goto k
	}
	y = g
l:
	if g < 0 {
		goto m
	}
	z = e
n:
	goto f
k:
	y = e
	goto l
m:
	z = y
	goto n
}
func Fn14290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, r, d, s, b, t, u, v, e, w, x, f, y, c, g int32
	var h, z, i, j, k, l, A, B, C, D, E, F, G, n, o int32
	var H, I int64
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	if p&2 != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t & -16
	if l2 <= 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if y == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if h == i {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if j != 0 {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	B = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = B
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	D = Fn14435(m, C, l2+f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(n))) = I
	return l2
c:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8979957, 222, 8786994)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 32, 126, d, d)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return -1
	}
a:
	return 0
d:
	return 0
e:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8979957, 229, 8786994)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 32, 786690, e, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return -1
f:
	base.MemoryCopy(m, i, h, j)
	goto g
h:
	return -1
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	base.MemoryCopy(m, G+f, l1, l2)
	goto j
}
func Fn14364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, d, i, z, j, k, e, l, A, n, b, o, p, q, r, s int32
	var f, g, t, u, v, w, x, y, c int32
	if 0 <= l3 {
		goto b
	}
	h = 2
	d = l2<<(uint(h)%32) - l3<<(uint(h)%32) + l1 - 4
	i = l3
d:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z == 0 {
		goto e
	}
	return -1
b:
	if l3 <= 0 {
		goto c
	}
	k = 2
	e = l3<<(uint(k)%32) + l2<<(uint(k)%32) + l0 - 4
	l = l3 + 1
f:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if A == 0 {
		goto g
	}
	return 1
e:
	j = i + 1
	if j != 0 {
		d = d - 4
		i = j
		goto d
	}
	goto b
c:
	b = 0
	if l2 == b {
		c = b
		goto a
	}
	o = (l2 - 1) << 2
	p = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	q = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	if p != q {
		goto h
	}
	if l2 < 2 {
		c = b
		goto a
	}
	s = l2<<2 - 8
	f = l0 + s
	g = l1 + s
	t = l2 - 1
i:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if u == v {
		goto j
	}
	if uint32(v) < uint32(u) {
		goto k
	}
	y = -1
l:
	c = y
a:
	return c
g:
	n = l - 1
	if 2 <= n {
		e = e - 4
		l = n
		goto f
	}
	goto c
h:
	if uint32(q) < uint32(p) {
		goto m
	}
	r = -1
n:
	return r
m:
	r = 1
	goto n
j:
	w = 4
	x = t - 1
	if 0 < x {
		f = f - w
		g = g - w
		t = x
		goto i
	}
	c = b
	goto a
k:
	y = 1
	goto l
}
func Fn14539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, o, b, p, h, q, r, s, t, c, u, v, w, x, y, z int32
	var i, j, d, A, B, C, D, E, F, G, H, f, k, l, I, J int32
	var K, n, L, N, O, P, Q, g int32
	_ = N
	e = 0
	o = m.G0
	b = o - 80
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	h = Fn15107(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l3 < 0 {
		g = e
		goto c
	}
	if 64 < uint32(h) {
		g = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	s = Fn15429(m, r, b+16, b+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s <= 0 {
		goto d
	}
	c = 0
	u = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	v = Fn15060(m, u, c, b+16, c, l5)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		f = c
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	y = Fn15064(m, x, 0, b+8, l2, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		f = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(l3) < uint32(i) {
		goto f
	}
	j = l3
g:
	d = Fn15838(m, j, 8981903, 235)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	D = Fn15064(m, C, d, b+8, l2, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		k = B
		l = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15844(m, b+16, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = 1
h:
	L = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	N = Fn15056(m, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	Fn15645(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+20)) = 0
	g = n
c:
	m.G0 = b + 80
	return g
a:
	return 0
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15844(m, b+16, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15843(m, l, k, 8981903, 248)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = e
	goto h
b:
	k = 0
	l = f
	goto e
d:
	f = 0
	goto b
f:
	j = i
	goto g
}
func Fn14641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, j, d, k, l, n, f, g, o, p, q, c, b, r, i, s int32
	var t, u, v, w, x, y, z, A, B, C, e int32
	h = 0
	j = m.G0
	d = j - 16
	m.G0 = d
	k = Fn16044(m, 25696040, 9589)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		e = h
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[158]))
	if n == 0 {
		e = h
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[159]))
	if f == 0 {
		goto f
	}
	p = Fn16443(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = p
g:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	if c == 0 {
		goto c
	}
	b = Fn15839(m, 24, 8985552, 318)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	i = Fn15852(m, l1, 8985552, 322)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if i == 0 {
		goto d
	}
	t = Fn16457(m, c, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, _consts[159])) = v
	w = *(*int32)(unsafe.Add(a, _consts[160]))
	Fn16037(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn16448(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = b
b:
	m.G0 = d + 16
	return e
a:
	return 0
f:
	g = Fn16444(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g != 0 {
		goto h
	}
i:
	c = g
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 9591
	goto i
e:
	Fn16448(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = 0
	goto b
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15841(m, z, 8985552, 341)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15841(m, b, 8985552, 342)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto e
c:
	goto e
}
func Fn14764(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, D, h, E, F, u, v, G, c, o, i, H, I, J, w int32
	var K, d, p, L, N, O, x, y, P, j, z, Q, R, A, S, B int32
	var e, f, k, l, n, T, U, C, V, W, q, r, s, t, X, Y int32
	var Z, aa int32
	_ = V
	b = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	h = Fn14314(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if h == 0 {
		k = b
		l = b
		n = b
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto g
	}
	c = u
h:
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if o == 0 {
		goto d
	}
	if F&4 != 0 {
		goto i
	}
	w = Fn14343(m, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if w == 0 {
		goto d
	}
	d = w
e:
	p = 0
	L = Fn14681(m, c, d, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		e = p
		f = d
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if O == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x == 0 {
		goto j
	}
	j = x
k:
	z = 0
	Q = Fn14812(m, g, j, c, z, z, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	A = 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = S + A
	q = p
	r = d
	s = A
	t = b
f:
	Fn14787(m, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14337(m, t)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn14316(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn14339(m, r)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return s
c:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn14346(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if C == 0 {
		q = k
		r = l
		s = b
		t = n
		goto f
	}
	V = Fn14804(m, g, C)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		q = k
		r = l
		s = b
		t = n
		goto f
	}
a:
	return 0
g:
	v = Fn14341(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if v == 0 {
		k = b
		l = b
		n = b
		goto c
	}
	c = v
	goto h
b:
	k = e
	l = f
	n = c
	goto c
d:
	B = 0
	e = B
	f = B
	goto b
i:
	i = Fn14340(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if i == 0 {
		goto d
	}
	I = Fn14383(m, i, o, 23344248)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		d = i
		goto e
	}
	e = 0
	f = i
	goto b
j:
	y = Fn14790(m, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if y == 0 {
		e = p
		f = d
		goto b
	}
	j = y
	goto k
l:
	e = j
	f = d
	goto b
}
func Fn15416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, r, b, k, s, t, u, v, w, g, x, l, d, y, h, n int32
	var z, i, A, o, p, B, f, C, D, j, E, F, q, G, H, I int32
	var J, e int32
	c = 0
	r = m.G0
	b = r - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	if l0 == c {
		e = c
		goto b
	}
	k = b + 60
	if k != 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	v = Fn16076(m, b, 50, u, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		e = c
		goto b
	}
	g = Fn14102(m, l0, b+68)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g <= 0 {
		e = c
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if l == 0 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	d = Fn14935(m, b+76, 9060949, 8637626, b, 135, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	h = 0
	if d == h {
		i = h
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n == 0 {
		i = h
		goto c
	}
	z = Fn16461(m, n)
	a = m.M
	i = z
c:
	if i == 0 {
		goto h
	}
	f = d
i:
	C = Fn14897(m, f, b+72, b - -64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		q = f
		goto j
	}
	j = f
d:
	E = Fn15415(m, l0, l1, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	q = j
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn15843(m, G, g, 8972772, 112)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14922(m, q)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = J
b:
	m.G0 = b + 80
	return e
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	goto f
a:
	return 0
g:
	j = 0
	goto d
h:
	Fn14922(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 0
	p = Fn14935(m, b+76, 9060949, 8637626, o, 135, l1, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if p == 0 {
		j = o
		goto d
	}
	f = p
	goto i
}
func Fn15455(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, u, c, l, e, i, g, f, v, n, h, w, x, y, z, A int32
	var B, C, D, E, o, F, p, q, r, j, G, s, t, k, H, I int32
	var J, K, L, d int32
	b = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	if l1 == b {
		d = b
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if l == 0 {
		d = b
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g != 0 {
		goto e
	}
	f = i
f:
	v = *(*int32)(unsafe.Add(a, uint32(f)+132))
	if e != 0 {
		goto g
	}
	n = v
h:
	if n != 0 {
		goto i
	}
	h = f
j:
	w = *(*int32)(unsafe.Add(a, uint32(i)+12))
	x = Fn15464(m, h, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto k
	}
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8986732, 490, 8400581)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 6, 101, o, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = b
b:
	m.G0 = c + 16
	return d
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if H != 0 {
		goto d
	}
	I = Fn15590(m, l0, k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto d
	}
	Fn15467(m, k, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = b
	goto b
i:
	j = Fn15474(m, f, l, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if j == 0 {
		d = b
		goto b
	}
	s = j
	t = j
	k = f
	goto c
e:
	if g != i {
		h = g
		goto j
	}
	f = g
	goto f
g:
	n = 0
	goto h
l:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		goto m
	}
	q = p
n:
	if e != 0 {
		goto o
	}
	r = p
p:
	s = r
	t = q
	k = h
	goto c
a:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	z = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	B = Fn15473(m, z, A, l2, 9749, c+4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto l
	}
	d = b
	goto b
m:
	q = 0
	goto n
o:
	r = e
	goto p
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = s
	Fn15447(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = 1
	goto b
}
func Fn15610(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, o, az, p, aA, N, O, aB, P, aC, c, q, aD, r, aE, Q int32
	var R, aF, S, aG, d, s, aH, t, aI, T, U, aJ, V, aK, e, u int32
	var aL, v, aM, W, X, aN, Y, aO, f, w, aP, x, aQ, Z, aa, aR int32
	var ab, aS, g, y, aT, z, aU, ac, ad, aV, ae, aW, h, A, aX, B int32
	var aY, af, ag, aZ, ah, a0, i, C, a1, D, a2, ai, aj, a3, ak, a4 int32
	var j, E, a5, F, a6, al, am, a7, an, a8, k, G, a9, H, ba, ao int32
	var ap, bb, aq, bc, l, I, bd, J, be, ar, as, bf, at, bg, n, K int32
	var bh, L, bi, au, av, bj, aw, bk, bl, bm, ax, bn, bo, bp, bq, br int32
	var ay int32
	b = l0
	o = 9132780
b:
	az = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	p = Fn15801(m, az)
	a = m.M
	aA = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	N = Fn15801(m, aA)
	a = m.M
	if p != N {
		P = N
		goto c
	}
	O = 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aB != 0 {
		b = b + O
		o = o + O
		goto b
	}
	P = p
c:
	if p-P == 0 {
		goto d
	}
	c = l0
	q = 9038709
e:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	r = Fn15801(m, aD)
	a = m.M
	aE = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	Q = Fn15801(m, aE)
	a = m.M
	if r != Q {
		S = Q
		goto f
	}
	R = 1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aF != 0 {
		c = c + R
		q = q + R
		goto e
	}
	S = r
f:
	if r-S == 0 {
		goto g
	}
	d = l0
	s = 9127648
h:
	aH = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	t = Fn15801(m, aH)
	a = m.M
	aI = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	T = Fn15801(m, aI)
	a = m.M
	if t != T {
		V = T
		goto i
	}
	U = 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aJ != 0 {
		d = d + U
		s = s + U
		goto h
	}
	V = t
i:
	if t-V == 0 {
		goto j
	}
	e = l0
	u = 9159121
k:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	v = Fn15801(m, aL)
	a = m.M
	aM = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	W = Fn15801(m, aM)
	a = m.M
	if v != W {
		Y = W
		goto l
	}
	X = 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aN != 0 {
		e = e + X
		u = u + X
		goto k
	}
	Y = v
l:
	if v-Y == 0 {
		goto m
	}
	f = l0
	w = 9162297
n:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	x = Fn15801(m, aP)
	a = m.M
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	Z = Fn15801(m, aQ)
	a = m.M
	if x != Z {
		ab = Z
		goto o
	}
	aa = 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aR != 0 {
		f = f + aa
		w = w + aa
		goto n
	}
	ab = x
o:
	if x-ab == 0 {
		goto p
	}
	g = l0
	y = 9159098
q:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	z = Fn15801(m, aT)
	a = m.M
	aU = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	ac = Fn15801(m, aU)
	a = m.M
	if z != ac {
		ae = ac
		goto r
	}
	ad = 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aV != 0 {
		g = g + ad
		y = y + ad
		goto q
	}
	ae = z
r:
	if z-ae == 0 {
		goto s
	}
	h = l0
	A = 9162276
t:
	aX = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	B = Fn15801(m, aX)
	a = m.M
	aY = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	af = Fn15801(m, aY)
	a = m.M
	if B != af {
		ah = af
		goto u
	}
	ag = 1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aZ != 0 {
		h = h + ag
		A = A + ag
		goto t
	}
	ah = B
u:
	if B-ah == 0 {
		goto v
	}
	i = l0
	C = 9190154
w:
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	D = Fn15801(m, a1)
	a = m.M
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	ai = Fn15801(m, a2)
	a = m.M
	if D != ai {
		ak = ai
		goto x
	}
	aj = 1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if a3 != 0 {
		i = i + aj
		C = C + aj
		goto w
	}
	ak = D
x:
	if D-ak == 0 {
		goto y
	}
	j = l0
	E = 9092375
z:
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	F = Fn15801(m, a5)
	a = m.M
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	al = Fn15801(m, a6)
	a = m.M
	if F != al {
		an = al
		goto A
	}
	am = 1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if a7 != 0 {
		j = j + am
		E = E + am
		goto z
	}
	an = F
A:
	if F-an == 0 {
		goto B
	}
	k = l0
	G = 9092348
C:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	H = Fn15801(m, a9)
	a = m.M
	ba = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	ao = Fn15801(m, ba)
	a = m.M
	if H != ao {
		aq = ao
		goto D
	}
	ap = 1
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bb != 0 {
		k = k + ap
		G = G + ap
		goto C
	}
	aq = H
D:
	if H-aq == 0 {
		goto E
	}
	l = l0
	I = 9013152
F:
	bd = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	J = Fn15801(m, bd)
	a = m.M
	be = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	ar = Fn15801(m, be)
	a = m.M
	if J != ar {
		at = ar
		goto G
	}
	as = 1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bf != 0 {
		l = l + as
		I = I + as
		goto F
	}
	at = J
G:
	if J-at == 0 {
		goto H
	}
	n = l0
	K = 9132865
I:
	bh = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	L = Fn15801(m, bh)
	a = m.M
	bi = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	au = Fn15801(m, bi)
	a = m.M
	if L != au {
		aw = au
		goto J
	}
	av = 1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bj != 0 {
		n = n + av
		K = K + av
		goto I
	}
	aw = L
J:
	if L-aw == 0 {
		goto K
	}
	bl = Fn16072(m, l0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ax = Fn15421(m, bl)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if ax != 0 {
		goto L
	}
	bo = Fn16073(m, l0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = Fn15421(m, bo)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ay = bq
M:
	return ay
d:
	aC = *(*int32)(unsafe.Add(a, _consts[161]))
	return aC
g:
	aG = *(*int32)(unsafe.Add(a, _consts[162]))
	return aG
j:
	aK = *(*int32)(unsafe.Add(a, _consts[163]))
	return aK
m:
	aO = *(*int32)(unsafe.Add(a, _consts[164]))
	return aO
p:
	aS = *(*int32)(unsafe.Add(a, _consts[165]))
	return aS
s:
	aW = *(*int32)(unsafe.Add(a, _consts[166]))
	return aW
v:
	a0 = *(*int32)(unsafe.Add(a, _consts[167]))
	return a0
y:
	a4 = *(*int32)(unsafe.Add(a, _consts[168]))
	return a4
B:
	a8 = *(*int32)(unsafe.Add(a, _consts[169]))
	return a8
E:
	bc = *(*int32)(unsafe.Add(a, _consts[170]))
	return bc
H:
	bg = *(*int32)(unsafe.Add(a, _consts[171]))
	return bg
K:
	bk = *(*int32)(unsafe.Add(a, _consts[172]))
	return bk
a:
	return 0
L:
	ay = ax
	goto M
}
func Fn15627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, n, b, o, p, q, f, r, s, t, h, u, v, w, j, x int32
	var y, z, A, B, c, C, k, D, E, F, l, G, H, I, J, K int32
	var L, d, e, N, i int32
	g = 0
	n = m.G0
	b = n - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o&512 != 0 {
		goto e
	}
	f = Fn15015(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	v = Fn15030(m, f, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto g
	}
	j = l0
h:
	x = Fn15025(m, j, b+16, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15016(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if x != 0 {
		goto c
	}
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	Fn15645(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = e
	goto d
c:
	A = Fn15623(m, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	c = Fn15646(m, l4, l3, l5)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	D = Fn15670(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D <= 0 {
		goto j
	}
	if l0 == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = F
l:
	G = Fn15660(m, c, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G <= 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = Fn15672(m, c, l1, b+8, b+16, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J <= 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	d = c
	e = 1
	goto b
e:
	p = Fn15025(m, l0, b+16, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto c
	}
	d = 0
	e = g
	goto b
a:
	return 0
f:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8979530, 36, 8420086)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 6, 524294, h, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = h
	goto d
g:
	j = f
	goto h
i:
	k = 0
	d = k
	e = k
	goto b
j:
	d = c
	e = 0
	goto b
k:
	l = 0
	goto l
m:
	d = c
	e = 0
	goto b
n:
	d = c
	e = 0
	goto b
}
func Fn15777(m *base.Module, l0 int32) {
	a := m.M
	var o, p, i, b, j, k, c, q, r, s, t, u, g, d, v, w int32
	var x, y, z, h, e, A, B, C, D, E, l, f, F, G, H, I int32
	var n, J, K, L, N int32
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != -1 {
		goto d
	}
e:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15841(m, J, 8985144, 306)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15841(m, l0, 8985144, 307)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = m.G0
	m.G0 = N + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b = 64
	j = i + 1
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(k+b-56)))
	if c != 0 {
		goto g
	}
	g = k
h:
	d = *(*int32)(unsafe.Add(a, uint32(g+b-40)))
	if d != 0 {
		goto i
	}
	h = g
j:
	e = *(*int32)(unsafe.Add(a, uint32(h+b-24)))
	if e != 0 {
		goto k
	}
	l = h
l:
	f = *(*int32)(unsafe.Add(a, uint32(l+b-8)))
	if f != 0 {
		goto m
	}
b:
	n = j - 1
	if n != 0 {
		b = b - -64
		j = n
		goto f
	}
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.T0[r].(func(*base.Module, int32))(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15841(m, c, 8985144, 715)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = u
		goto h
	}
a:
	return
i:
	v = *(*int32)(unsafe.Add(a, uint32(d)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.T0[w].(func(*base.Module, int32))(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15841(m, d, 8985144, 715)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = z
	goto j
k:
	A = *(*int32)(unsafe.Add(a, uint32(e)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.T0[B].(func(*base.Module, int32))(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15841(m, e, 8985144, 715)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = E
	goto l
m:
	F = *(*int32)(unsafe.Add(a, uint32(f)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m.T0[G].(func(*base.Module, int32))(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15841(m, f, 8985144, 715)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, n, o, f, p, q, r, s, g, t, b, u, v, w, x, h int32
	var y, i, z, c, d, A, j, k, B, C, l, D, E int32
	if l1|l3 != 0 {
		goto c
	}
	e = 0
d:
	if e == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l4 != q {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = base.B2i32(b == 0)
	if l3 != 0 {
		goto g
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v == 0 {
		goto i
	}
	if l1 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i != 0 {
		goto j
	}
	c = b + (base.B2i32(l4 == 4) | u)
	d = Fn15838(m, c, 8977195, 1364)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	j = c
	k = d
l:
	if uint32(j) < uint32(b) {
		goto m
	}
	if b == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, k, E, b)
b:
	return 1
c:
	e = l0
	goto d
e:
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8977195, 1337, 8716637)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 15, 786690, f, f)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		return 0
	}
a:
	return 0
f:
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8977195, 1341, 8716637)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 15, 129, g, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	goto h
i:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8977195, 1356, 8716637)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 15, 786690, h, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
j:
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = z
	k = i
	goto l
k:
	return 0
m:
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8977195, 1373, 8716637)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 15, 116, l, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 0
}
func Fn15977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, d, c, r, s, t, g, u, v, w, x, y, z, A, j, B int32
	var k, C, D, l, E, n, F, G, H, e, I, h, f, J, K, L int32
	var b, N, o, p, O, P, Q, R, i int32
	_ = x
	q = m.G0
	d = q - 128
	m.G0 = d
	c = Fn15762(m, l0, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	base.MemoryFill(m, d+12, int32(0), int32(116))
	if l2 != 0 {
		goto d
	}
	v = Fn15761(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto d
	}
	x = Fn15816(m, 64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l1
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if base.B2i32(A == 1) == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	k = B
j:
	if k != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if base.B2i32(D == 1) == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = E
l:
	if n != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn16464(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = Fn16455(m, H, d+12)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if e == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = 0
	if h == f {
		b = f
		goto c
	}
	if e < 0 {
		b = f
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if J <= e {
		b = f
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K+e<<2)))
	b = L
c:
	if b == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = 1
	p = N + o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if O&o == 0 {
		goto f
	}
	P = Fn15964(m, b, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto f
	}
	Fn15975(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	i = 0
g:
	m.G0 = d + 128
	return i
a:
	return 0
h:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8984816, 335, 8805532)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 15, 786691, g, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = g
	goto g
i:
	k = 1
	goto j
k:
	n = 1
	goto l
f:
	if p != 0 {
		i = b
		goto g
	}
	goto b
	goto b
}
func Fn16063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var g, h, a, o, b, d, u, v, w, x, i, j, k, p, q, r int32
	var s, e, c, y, z, A, B, t, l, n, f int32
	g = 0
	if l2 == g {
		goto f
	}
	if 0 < l2 {
		goto g
	}
	if l6&2 != 0 {
		n = 0
		goto a
	}
	f = g
b:
	return f
f:
	return 0
a:
	f = n + l1
	goto b
d:
	if l6&2 == 0 {
		f = d
		goto b
	}
	if q != 0 {
		f = d
		goto b
	}
	r = 0
	if b <= r {
		n = r
		goto a
	}
	s = 1
	e = l1 + l3*(a+int32(uint32(o)>>(uint(s)%32))-s)
	c = b
h:
	if l5 != 0 {
		goto i
	}
	A = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l0, e)
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if A != 0 {
		l = c
		goto e
	}
j:
	t = 1
	if t < c {
		e = 0 - l3 + e
		c = c - t
		goto h
	}
	l = 0
e:
	n = l3 * l
	goto a
g:
	h = l2
	a = g
k:
	o = h - a
	b = a + int32(uint32(o)>>1)
	d = l1 + b*l3
	if l5 != 0 {
		goto l
	}
	w = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l0, d)
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	i = w
m:
	if 0 <= i {
		goto n
	}
	j = a
	k = b
o:
	if j < k {
		h = k
		a = j
		goto k
	}
	p = 1
	if l6&p != 0 {
		q = p
		goto d
	}
	return 0
l:
	u = m.T0[l5].(func(*base.Module, int32, int32, int32) int32)(m, l4, l0, d)
	v = m.ExcPending
	if v == 0 {
		i = u
		goto m
	}
c:
	return 0
n:
	if i != 0 {
		j = b + 1
		k = h
		goto o
	}
	q = 0
	goto d
i:
	y = m.T0[l5].(func(*base.Module, int32, int32, int32) int32)(m, l4, l0, e)
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y == 0 {
		goto j
	}
	l = c
	goto e
}
func Fn16166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, k, l, n, g, o, p, q, r, s, e, t, h, u, v, i int32
	var w, x, y, z, b, A, B, C, D, j, E, F, d, G, H, I int32
	var J, K, L, f int32
	c = Fn14131(m, 23540460)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	p = Fn16067(m, 158)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	r = Fn14092(m, l1, 23565700, c+4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto f
	}
	h = 32
g:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8986052, h, 8767350)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 35, 524301, i, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14126(m, c, 23540460)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = 0
d:
	if b == 0 {
		goto b
	}
	if l2 != 0 {
		goto h
	}
i:
	if l4 != 0 {
		goto j
	}
k:
	if l0 == 0 {
		f = b
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		goto l
	}
	d = Fn16444(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if d != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d == 0 {
		goto b
	}
	H = Fn16457(m, d, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		f = b
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn16448(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
b:
	Fn16158(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = 0
c:
	return f
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8986052, 27, 8767350)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 35, 524301, g, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = 0
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	y = Fn16067(m, 152)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	b = e
	goto d
f:
	e = Fn14131(m, 23540536)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e != 0 {
		goto o
	}
	h = 36
	goto g
h:
	A = Fn16164(m, b, l2, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	goto i
j:
	C = Fn16163(m, b, l4, l5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	goto k
l:
	E = Fn16457(m, j, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	f = b
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 10260
	goto n
}
func Fn16209(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, d, o, e, p, q, f, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, g, E, h, i, j, F, b, G, H, k, I, J int32
	var K, c, L, l int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn16077(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	switch l1 - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8987398, 66, 8702880)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 33, 110, c, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = c
e:
	return l
a:
	return 0
d:
	if d == 22 {
		goto f
	}
	Fn14959(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn14960(m, 8987398, 60, 8702880)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 33, 104, k, k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return 0
c:
	if d == 22 {
		goto g
	}
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8987398, 45, 8702880)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 33, 104, g, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return 0
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	if l2 == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	u = Fn16077(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 21 {
		l = l2
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	Fn14084(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = 0
	return l2
h:
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8987398, 32, 8702880)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 33, 122, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
i:
	return 0
f:
	h = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		b = h
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if j == 0 {
		b = h
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+20))
	b = base.B2i32(F == 0)
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	return b
}
func Fn16569(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, d, p, q, j, e, f, r, s, t, b, g, u, v, w int32
	var x, y, z, A, B, k, C, l, D, E, n, F, G, H, I, J int32
	var K, L, i, N, h int32
	o = m.G0
	c = o - 16
	m.G0 = c
	d = Fn14131(m, 23552104)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
	Fn14959(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14960(m, 8977120, 66, 9037795)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 34, 524301, i, i)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = i
b:
	m.G0 = c + 16
	return h
a:
	return 0
g:
	if l2 == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = q
i:
	if j <= 0 {
		h = d
		goto b
	}
	e = 0
j:
	f = 0
	if l2 == f {
		b = f
		goto c
	}
	if e < 0 {
		b = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r <= e {
		b = f
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s+e<<2)))
	b = t
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if u != 67 {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if v != 65 {
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if w != 0 {
		goto d
	}
	x = Fn16794(m, b, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto e
	}
f:
	Fn14126(m, d, 23552104)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = 0
	goto b
h:
	j = -1
	goto i
k:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8977120, 78, 9037795)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 34, 106, n, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 9155146
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(c))) = 9155195
	Fn14957(m, 4, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto f
e:
	k = e + 1
	if l2 == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = C
m:
	if k < l {
		e = k
		goto j
	}
	h = d
	goto b
d:
	z = Fn27948(m, g, 8685900)
	a = m.M
	if z != 0 {
		goto k
	}
	A = Fn16795(m, b, d+4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto f
	}
	goto e
l:
	l = -1
	goto m
}
func Fn16903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, x, c, k, y, l, z, q, e, h, A, B, C, f, D, E int32
	var F, r, G, s, n, H, o, I, t, g, i, J, K, L, b, N int32
	var O, p, P, Q, R, S, u, T, U, v, V, w, d int32
	var W, X, Y, Z int64
	j = 0
	x = m.G0
	c = x - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y == j {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if H != 20 {
		d = j
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l0 == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = I
h:
	if t <= 0 {
		d = j
		goto a
	}
	g = 0
i:
	i = 0
	if l0 == i {
		b = i
		goto c
	}
	if g < 0 {
		b = i
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J <= g {
		b = i
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K+g<<2)))
	b = L
c:
	if b != 0 {
		goto j
	}
k:
	v = g + 1
	if l0 == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = V
m:
	if v < w {
		g = v
		goto i
	}
n:
	d = 0
a:
	m.G0 = c + 32
	return d
f:
	l = 0
	if l0 == l {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = z
p:
	if q <= 0 {
		n = l
		goto e
	}
	e = l
q:
	h = 0
	if l0 == h {
		f = h
		goto d
	}
	if e < 0 {
		f = h
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A <= e {
		f = h
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B+e<<2)))
	f = C
d:
	D = *(*int32)(unsafe.Add(a, uint32(f)+40))
	E = Fn16823(m, D, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 0 {
		goto r
	}
	r = e + 1
	if l0 == 0 {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = G
t:
	if r < s {
		e = r
		goto q
	}
	n = 0
e:
	d = n
	goto a
o:
	q = -1
	goto p
r:
	n = f
	goto e
b:
	return 0
s:
	s = -1
	goto t
g:
	t = -1
	goto h
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+216))
	O = *(*int32)(unsafe.Add(a, uint32(b)+220))
	p = Fn15034(m, N, 9201853, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if p == 0 {
		goto n
	}
	Q = Fn16960(m, b, p, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	Fn15012(m, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if Q == 0 {
		d = 0
		goto a
	}
	u = 16
	T = *(*int32)(unsafe.Add(a, uint32(o+u)))
	U = *(*int32)(unsafe.Add(a, uint32(c+u)))
	W = *(*int64)(unsafe.Add(a, uint32(o)))
	X = *(*int64)(unsafe.Add(a, uint32(c)))
	Y = *(*int64)(unsafe.Add(a, uint32(o+8)))
	Z = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if base.I64_extend_i32_u(T^U)|(W^X|(Y^Z)) == 0 {
		d = b
		goto a
	}
	goto k
l:
	w = -1
	goto m
}
func Fn17077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var d, j, b, k, l, n, o, g, p, e, q, r, s, t, u, h int32
	var v, w, x, y, z, A, B, C, f, i, D, E, F, G, H, I int32
	var J, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l6
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if l1 == d {
		goto c
	}
	if l5 != 0 {
		goto c
	}
	k = Fn15941(m, l1, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	c = 0
b:
	m.G0 = b + 16
	return c
c:
	if l4 == 0 {
		goto d
	}
	n = Fn15941(m, l4, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	c = 0
	goto b
a:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g != 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == 0 {
		c = 1
		goto b
	}
h:
	if l2 == 0 {
		goto e
	}
	y = Fn15941(m, l2, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto e
	}
	c = 0
	goto b
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	e = Fn15496(m, l7, g, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15487(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e != 0 {
		goto i
	}
	h = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	Fn15498(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == 0 {
		c = 0
		goto b
	}
	goto h
i:
	t = Fn15486(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = t
	goto j
e:
	if l3 == 0 {
		f = l6
		goto f
	}
	if l6 != 0 {
		f = l6
		goto f
	}
	A = Fn15941(m, l3, b+4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = C
f:
	i = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = Fn17076(m, D, E, f, F, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15487(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	c = i
	goto b
k:
	c = 0
	goto b
l:
	c = 1
	goto b
}
func Fn17611(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, r, c, s, t, u, v, w, e, f, j, x, g, h, i, k int32
	var l, y, z, A, B, C, n, D, E, F, o, G, H, I, p, J int32
	var K, L, N, q, b int32
	d = 0
	r = m.G0
	c = r - 192
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+552))
	if s != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if t == 0 {
		goto e
	}
f:
	v = Fn17622(m, l0, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v == 0 {
		b = d
		goto a
	}
	base.MemoryFill(m, c+16, int32(0), int32(168))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+540))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	j = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(j)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	g = int32(uint32(1600-x<<(uint(j)%32)) >> 3)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(g)
	if f != 0 {
		goto g
	}
	h = 2
h:
	if e != 0 {
		goto i
	}
	i = 2
j:
	k = 2
	l = base.I32_rem_u_s(h+i+k, g)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = Fn15023(m, z, c+14, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == 0 {
		b = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != 0 {
		goto k
	}
	n = 23640492
l:
	D = Fn15023(m, C, n, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == 0 {
		b = d
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto m
	}
	o = 23640492
n:
	G = Fn15023(m, F, o, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G == 0 {
		b = d
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l != 0 {
		goto o
	}
	p = 0
p:
	J = Fn15023(m, I, c+16, p)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J != 0 {
		goto c
	}
	b = d
a:
	m.G0 = c + 192
	return b
d:
	b = 1
	goto a
c:
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+552)) = q
	b = q
	goto a
q:
	L = Fn17622(m, l0, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		goto c
	}
	b = d
	goto a
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+540))
	if u == 0 {
		goto q
	}
	goto f
b:
	return 0
g:
	h = f
	goto h
i:
	i = e
	goto j
k:
	n = y
	goto l
m:
	o = l0 + 20
	goto n
o:
	p = g - l
	goto p
}
func Fn17721(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, t int64
	var e, g, p, f, u, d, b, h, q, i, r, j, s, k, c, l int32
	if l2 == 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	o = n + base.I64_extend_i32_u(l2)<<3
	if uint64(o) < uint64(n) {
		goto d
	}
e:
	e = l0 + 80
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = o
	g = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if g != 0 {
		goto f
	}
	d = l1
	b = l2
g:
	if uint32(b) < 128 {
		k = d
		c = b
		goto b
	}
	if d&7 != 0 {
		goto h
	}
	Fn17720(m, l0, d, int32(uint32(b)>>7))
	a = m.M
	s = b & 127
	k = d + b - s
	c = s
b:
	if c == 0 {
		goto a
	}
	if c == 0 {
		l = c
		goto c
	}
	base.MemoryCopy(m, e, k, c)
	l = c
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = l
a:
	return 1
d:
	t = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = t + 1
	goto e
f:
	p = g + e
	f = 128 - g
	if uint32(l2) < uint32(f) {
		goto i
	}
	if f != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = 0
	Fn17720(m, l0, e, 1)
	a = m.M
	d = l1 + f
	b = l2 - f
	goto g
i:
	if l2 != 0 {
		goto l
	}
m:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	l = u + l2
	goto c
l:
	base.MemoryCopy(m, p, l1, l2)
	goto m
j:
	base.MemoryCopy(m, p, l1, f)
	goto k
h:
	h = d
	q = b
n:
	i = 128
	base.MemoryCopy(m, e, h, i)
	Fn17720(m, l0, e, 1)
	a = m.M
	r = h + i
	j = q - i
	if 127 < uint32(j) {
		h = r
		q = j
		goto n
	}
	k = r
	c = j
	goto b
}
func Fn17834(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, s, g, l, n, b, e, f, i, t, u, v, o, w, x, y int32
	var h, c, p, q, r, z, A, B, C, j, D, d int32
	k = 0
	s = m.G0
	g = s - 16
	m.G0 = g
	if l0 == k {
		goto d
	}
	l = 1
	if l1 == 0 {
		d = l
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n == 0 {
		d = l
		goto b
	}
	b = l1
	e = 0
	f = n
	i = k
g:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch t - 115 {
	case 0:
		goto h
	default:
		h = e
		c = i
	case 5:
		goto i
	}
c:
	p = b + 20
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != 0 {
		b = p
		e = h
		f = q
		i = c
		goto g
	}
	r = 1
	if c == 0 {
		d = r
		goto b
	}
	z = Fn15912(m, c, l0+372)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		d = r
		goto b
	}
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8974375, 709, 8529740)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 103, j, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = j
b:
	m.G0 = g + 16
	return d
d:
	d = 0
	goto b
e:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8963949, o, 8612047)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	Fn14961(m, 57, 252, 8908320, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
j:
	if e == 0 {
		h = b
		c = b
		goto c
	}
	o = 121
	goto e
f:
	h = e
	c = i
	goto c
i:
	v = Fn27948(m, 8685916, f+1)
	a = m.M
	if v == 0 {
		goto j
	}
	goto f
h:
	u = Fn27948(m, 8774342, f+1)
	a = m.M
	if u != 0 {
		goto f
	}
	if e == 0 {
		h = b
		c = b
		goto c
	}
	o = 110
	goto e
a:
	return 0
}
func Fn17912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, s, h, y, c, t, i, j, k, u, b, d, e, v, w, l int32
	var n, x, z, f, o int32
	var p, q, r, A, B, C, D int64
	g = 0
	s = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if s == g {
		o = g
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l2)))
		y = *(*int32)(unsafe.Add(a, uint32(h)+12))
		if l1 != y {
			o = g
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(l2)+24))
			t = *(*int32)(unsafe.Add(a, uint32(h)+40))
			if 0 < t {
				i = s
				j = t
				k = l0
				for {
					u = 0
					b = u
					p = 0
					d = k
					e = u
					for {
						v = b + 12
						q = int64(*(*uint16)(unsafe.Add(a, uint32(i+e))))
						if b <= 51 {
							r = q<<(uint(base.I64_extend_i32_u(b))%64) | p
							l = d
							n = v
						} else {
							*(*int64)(unsafe.Add(a, uint32(d))) = q<<(uint(base.I64_extend_i32_u(b))%64) | p
							w = d + 8
							if v == 64 {
								r = 0
								l = w
								n = 0
							} else {
								r = int64(uint64(q) >> (uint(base.I64_extend_i32_u(64-b)) % 64))
								l = w
								n = b - 52
							}
						}
						if uint32(e) < 510 {
							b = n
							p = r
							d = l
							e = e + 2
							continue
						}
						break
						break
					}
					x = 1
					if x < j {
						i = i + 512
						j = j - x
						k = k + 384
						continue
					}
					break
					break
				}
			} else {
			}
			z = *(*int32)(unsafe.Add(a, uint32(h)+24))
			f = l0 + z
			A = *(*int64)(unsafe.Add(a, uint32(c)+24))
			*(*int64)(unsafe.Add(a, uint32(f)+24)) = A
			B = *(*int64)(unsafe.Add(a, uint32(c)+16))
			*(*int64)(unsafe.Add(a, uint32(f)+16)) = B
			C = *(*int64)(unsafe.Add(a, uint32(c)+8))
			*(*int64)(unsafe.Add(a, uint32(f)+8)) = C
			D = *(*int64)(unsafe.Add(a, uint32(c)))
			*(*int64)(unsafe.Add(a, uint32(f))) = D
			o = 1
		}
	}
	return o
}
func Fn17926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, i, j, k, l, n, o, p, q, d, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D int64
	e = m.G0
	b = e - 144
	m.G0 = b
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	c = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	w = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	z = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	f = Fn17921(m, b+16, b+80, 64, l4, l5)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	i = Fn17927(m, l0, l2, b+48, l3, l4, l5)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15844(m, b+80, 64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = D
	d = 1
d:
	Fn15844(m, b+16, 64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.G0 = b + 144
	return d
b:
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8980122, 1478, 8630950)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l5)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	Fn14961(m, 15, 786691, 8661335, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		d = 0
		goto d
	}
a:
	return 0
c:
	Fn15844(m, b+80, 64)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18624(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, p, q, r, s, t, u, v, w, x, e int32
	var f, d, g, y, z, h, A, i, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O int32
	var P, c int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn15839(m, 48, 8984005, 87)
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
	o = Fn17078(m, l, n, b+12, b+16)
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
	s = Fn17078(m, q, r, b+20, b+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	w = Fn17078(m, u, v, b+28, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	i = 1
g:
	if i != 0 {
		B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
		P = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
		return b
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn17068(m, b+4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15843(m, E, F, 8984005, 134)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn15843(m, H, I, 8984005, 135)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn15843(m, K, L, 8984005, 136)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	Fn15841(m, b, 8984005, 124)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
e:
	y = Fn15062(m, g)
	a = m.M
	if y != 0 {
		z = *(*int32)(unsafe.Add(a, uint32(d)+4))
		h = z
		goto f
	}
	i = 0
	goto g
}
func Fn20040(m *base.Module, l0 int32) int32 {
	a := m.M
	var av, l, R, aw, ax, n, S, t, T, u, v, U, o, V, W, w int32
	var x, y, X, Y, b, z, p, d, f, Z, ay, A, B, g, e, q int32
	var az, C, c, r, aA, aa, D, E, F, ab, ac, ad, j, G, ae, aB int32
	var aC, af, h, ag, s, H, I, J, aD, aE, K, ah, ai, L, aj, N int32
	var aF, ak, al, am, aG int32
	var an, k, ao, O, ap, P, aq, Q, ar, as, at, au int64
	var i float64
	av = m.G0
	l = av - 16
	m.G0 = l
	an = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if int64(1)<<(uint(an)%64)&1125899907104772 == 0 {
		goto m
	}
	R = Fn20041(m, l0, l+8)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto n
	}
	if R <= 0 {
		goto o
	}
	i = *(*float64)(unsafe.Add(a, uint32(l)+8))
	if R&2 != 0 {
		goto b
	}
	if base.F64_lt(i, float64(-9.223372036854775e+18)) != 0 {
		k = int64(-9223372036854775807 - 1)
		goto c
	}
	if base.F64_gt(i, float64(9.223372036854775e+18)) != 0 {
		k = 9223372036854775807
		goto c
	}
	k = base.I64_trunc_sat_f64_s(i)
c:
	if base.F64_ne(i, float64(0)) != 0 {
		goto p
	}
q:
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	N = 4
d:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	ak = N | aF&-3
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(ak)
	al = ak
r:
	am = al & 63
s:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[173]))))
	m.G0 = l + 16
	return aG
m:
	am = base.I32_wrap_i64(an & 63)
	goto s
n:
	return 0
o:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	al = ax
	goto r
b:
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	N = 8
	goto d
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	T = 0
	ao = 0
	u = 1
	if t == u {
		goto t
	}
	v = 3 - t
	U = S & -2
	if U <= v {
		x = v
		y = T
		goto f
	}
	o = v
u:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(n+o))))
	W = base.B2i32(V != 0)
	if V != 0 {
		x = o
		y = W
		goto f
	}
	w = o + 2
	if w < U {
		o = w
		goto u
	}
	x = w
	y = W
f:
	X = 1
	Y = x ^ X
	b = 2
	z = y
	p = n + t&X
v:
	d = n + Y
	if uint32(d) <= uint32(p) {
		g = p
		e = u
		goto g
	}
	f = p
w:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[174]))))
	if ay&1 != 0 {
		goto x
	}
	switch Z - 43 {
	case 0:
		goto y
	default:
		B = f
	case 2:
		goto z
	}
h:
	g = B
	e = u
g:
	if uint32(d) <= uint32(g) {
		c = g
		goto i
	}
	q = g
A:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if az != 48 {
		c = q
		goto i
	}
	C = q + b
	if uint32(C) < uint32(d) {
		q = C
		goto A
	}
	c = C
i:
	if uint32(d) <= uint32(c) {
		goto B
	}
	r = 0
	O = ao
C:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(r+c))))
	aa = aA - 48
	if 9 < uint32(aa) {
		E = r
		P = O
		F = z
		goto D
	}
	ap = base.I64_extend_i32_u(aa) + O*10
	D = r + b
	if uint32(c+D) < uint32(d) {
		r = D
		O = ap
		goto C
	}
	E = D
	P = ap
	F = 1
D:
	if 0 <= P {
		ab = F
		ac = E
		Q = P
		goto j
	}
	if e != 0 {
		goto E
	}
	aq = int64(-9223372036854775807 - 1)
F:
	ad = F
	j = E
	as = aq
G:
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	if j != 0 {
		goto k
	}
	if g != c {
		goto k
	}
	h = -1
a:
	ag = b * 19
	if uint32(j) < uint32(ag) {
		L = h
		goto l
	}
	if uint32(ag) < uint32(j) {
		goto H
	}
	s = 0
	H = c
I:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[175]))))
	aD = base.B2i32(I != J)
	if aD == 0 {
		goto J
	}
K:
	if I != J {
		goto L
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(c+b*18))))
	K = aE - 56
M:
	if K < 0 {
		L = h
		goto l
	}
	if e != 0 {
		goto N
	}
	at = int64(-9223372036854775807 - 1)
O:
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	if e != 0 {
		goto P
	}
	ah = h
Q:
	if K != 0 {
		goto R
	}
	ai = ah
S:
	L = ai
l:
	aj = L
T:
	if aj != 0 {
		goto b
	}
	N = 4
	goto d
p:
	if uint64(k-2251799813685248) < 18442240474082181120 {
		goto e
	}
	if base.I64_reinterpret_f64(i) != base.I64_reinterpret_f64(base.F64_convert_i64_s(k)) {
		goto e
	}
	goto q
t:
	Y = S
	b = 1
	z = T
	p = n
	goto v
x:
	A = f + b
	if uint32(A) < uint32(d) {
		f = A
		goto w
	}
	B = A
	goto h
y:
	B = f + b
	goto h
z:
	g = f + b
	e = 0
	goto g
j:
	if e != 0 {
		goto U
	}
	ar = 0 - Q
V:
	ad = ab
	j = ac
	as = ar
	goto G
B:
	ab = 1
	ac = 0
	Q = ao
	goto j
E:
	aq = 9223372036854775807
	goto F
U:
	ar = Q
	goto V
k:
	if ad != 0 {
		h = z
		goto a
	}
	G = j + c
W:
	ae = 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[174]))))
	if aC&ae == 0 {
		h = ae
		goto a
	}
	af = G + b
	if uint32(af) < uint32(d) {
		G = af
		goto W
	}
	h = 0
	goto a
H:
	if e != 0 {
		goto X
	}
	au = int64(-9223372036854775807 - 1)
Y:
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	aj = 2
	goto T
J:
	if uint32(s) < 17 {
		s = s + 1
		H = H + b
		goto I
	}
	goto K
L:
	K = (base.I32_extend8_s(I) - base.I32_extend8_s(J)) * 10
	goto M
N:
	at = 9223372036854775807
	goto O
P:
	ah = 3
	goto Q
R:
	ai = 2
	goto S
X:
	au = 9223372036854775807
	goto Y
}
func Fn20133(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, b, v, w, d, h, i, j, k, l, x, y, z, n, o int32
	var A, B, C, D, E, F, G, H, I, J, K, L, p, e, q, r int32
	var s, t, N, O, P, u, Q, R, S, f int32
	_ = H
	g = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = Fn12038(m, v)
	a = m.M
	if w != 0 {
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if B&8 == 0 {
		f = g
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	D = *(*int32)(unsafe.Add(a, _consts[178]))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, C, c+-4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	H = Fn12038(m, G)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	J = *(*int32)(unsafe.Add(a, _consts[179]))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = *(*int32)(unsafe.Add(a, _consts[51]))
	q = *(*int32)(unsafe.Add(a, _consts[176]))
	if q == 0 {
		goto e
	}
	s = q
f:
	if uint32(e) <= 76 {
		goto g
	}
	t = 0
h:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[177]))))
	O = *(*int32)(unsafe.Add(a, uint32(s)+20))
	P = Fn27816(m, N+24457136, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+-48))) = P
	if p != 0 {
		goto i
	}
	u = 9355702
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8798107
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = 44145
	Fn19851(m, 4106, 8578844, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	S = R & 65527
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(S)
	f = g
b:
	m.G0 = b - -64
	return f
d:
	d = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = *(*int32)(unsafe.Add(a, _consts[176]))
	if i == 0 {
		goto k
	}
	k = i
l:
	if uint32(d) <= 76 {
		goto m
	}
	l = 0
n:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[177]))))
	y = *(*int32)(unsafe.Add(a, uint32(k)+20))
	z = Fn27816(m, x+24457136, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+-16))) = z
	if h != 0 {
		goto o
	}
	n = 9355702
p:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8963137
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 44131
	o = 1034
	Fn19851(m, o, 8578844, c+-32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = o
	goto b
k:
	j = 25709480
	*(*int32)(unsafe.Add(a, _consts[176])) = j
	k = j
	goto l
m:
	l = d
	goto n
o:
	n = h
	goto p
a:
	return 0
e:
	r = 25709480
	*(*int32)(unsafe.Add(a, _consts[176])) = r
	s = r
	goto f
g:
	t = e
	goto h
i:
	u = p
	goto j
}
func Fn20283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, c, j, b, k, t, u, f, v, g, l, d, n, w, x, h int32
	var y, i, o, z, p, q, A, r, B, C, D, E, e int32
	s = m.G0
	c = s - 16
	m.G0 = c
	j = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l1) <= uint32(j) {
		goto b
	}
	f = l1
c:
	*(*int32)(unsafe.Add(a, uint32(l4)+112)) = l3
	v = 255
	*(*uint8)(unsafe.Add(a, uint32(l4)+68)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l4)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(l4)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = l0
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(g)
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l != 0 {
		goto d
	}
	p = j
	q = g
e:
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = q
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	if l2 != 0 {
		goto f
	}
	E = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(E)
	e = 0
a:
	m.G0 = c + 16
	return e
b:
	if l1 != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+48))
		f = base.B2i32(u != 0)
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 77946
	*(*int32)(unsafe.Add(a, uint32(c))) = 8645452
	k = 11
	Fn19851(m, k, 9005116, c)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		e = k
		goto a
	}
g:
	return 0
d:
	d = l
	n = g
h:
	w = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if f == w {
		goto i
	}
	i = n
j:
	o = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if o != 0 {
		d = o
		n = i
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = i | 1
	q = z
	goto e
i:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	h = 32
	y = x | h
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(h)
	i = h
	goto j
f:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(p)
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B != 0 {
		e = r
		goto a
	}
	C = Fn20284(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto g
	}
	e = C
	goto a
}
func Fn20372(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, j, P, Q, k, R, S, q, T, U, V, e, r, n, s, l int32
	var d, f, t, b, u, v, w, x, W, y, z, X, Y, A, B, Z int32
	var aa, ab, ac, C, D, ad, E, ae, F, af, G, ag, H, ah, ai, aj int32
	var ak, g, h, al, I, J, c, o, K, p, L, am, i int32
	var an, N int64
	O = m.G0
	j = O - 16
	m.G0 = j
	an = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if int64(1)<<(uint(an)%64)&281474976776193 == 0 {
		i = 0
		goto c
	}
	P = Fn19983(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if k&2 == 0 {
		goto g
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if R != 1 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = S
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e
	if e == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	s = n & 15
	if 12 < uint32(s) {
		goto b
	}
	l = 0
	d = j + 12
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(f) <= uint32(l) {
		goto i
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b+l))))
	v = int32(uint32(u) >> 4)
	if uint32(u) <= 191 {
		g = v
		h = 1
		goto d
	}
	switch v - 12 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	C = 8
	if uint32(f) <= uint32(C) {
		goto m
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if ad != 0 {
		goto n
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if ae != 0 {
		goto o
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if af != 0 {
		goto p
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if ag != 0 {
		goto q
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(C+b))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	g = ah | (ai<<16 | aj<<24 | ak<<8)
	h = 9
d:
	N = base.I64_extend_i32_u(h) + (base.I64_extend_i32_u(g) + base.I64_extend_i32_u(l))
	if uint64(base.I64_extend_i32_u(f)) < uint64(N) {
		goto r
	}
s:
	I = g
	J = h
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	c = J
a:
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if o+c != e {
		goto b
	}
	if o != 0 {
		goto u
	}
	K = 0
v:
	if K != 0 {
		goto b
	}
	p = 1
	if 7 < uint32(o) {
		i = p
		goto c
	}
	if n&223 != 91 {
		goto w
	}
h:
	L = 0
	am = Fn20385(m, l1, L, e, 1)
	a = m.M
	if am == L {
		i = p
		goto c
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	i = 0
c:
	m.G0 = j + 16
	return i
f:
	return 0
g:
	if k&16 != 0 {
		goto x
	}
	if k&1 != 0 {
		goto b
	}
	U = Fn19987(m, l0, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	e = U
	goto e
x:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k&1024 == 0 {
		e = q
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = T + q
	goto e
i:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	c = t
	goto a
l:
	A = 4
	if uint32(f) <= uint32(A) {
		goto y
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(A+b))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	g = Z | (aa<<16 | ab<<24 | ac<<8)
	h = 5
	goto d
k:
	y = 2
	if uint32(f) <= uint32(y) {
		goto z
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(y+b))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	g = X | Y<<8
	h = 3
	goto d
j:
	w = 1
	if !(uint32(f) <= uint32(w)) {
		W = int32(*(*uint8)(unsafe.Add(a, uint32(w+b))))
		g = W
		h = 2
		goto d
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	c = x
	goto a
z:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	c = z
	goto a
y:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	c = B
	goto a
m:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	c = D
	goto a
n:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	c = E
	goto a
o:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	c = F
	goto a
p:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	c = G
	goto a
q:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	c = H
	goto a
r:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint64(base.I64_extend_i32_u(f-al)) < uint64(N) {
		I = l
		J = 0
		goto t
	}
	goto s
u:
	K = base.B2i32(uint32(s) <= 2)
	goto v
w:
	if uint32((n-58)&255) < 246 {
		i = p
		goto c
	}
	goto h
	goto h
}
func Fn20445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, d, c, h, i, j, k, e, f, l, n, o, b, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F int32
	_, _ = A, C
	if l2 == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = Fn20562(m, l0, l1, g, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = k * 48
	if e != 0 {
		goto f
	}
g:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	o = l | n&64
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(o)
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(p) <= uint32(l2) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(q) <= uint32(l2) {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(l2) < uint32(s) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l2
	return c
d:
	return l1
a:
	return 0
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn20319(m, i, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return l1
f:
	f = 8
	base.MemoryCopy(m, c+d*48+f, l2+f, e)
	goto g
b:
	w = *(*int32)(unsafe.Add(a, _consts[180]))
	if w != 0 {
		goto i
	}
j:
	E = *(*int32)(unsafe.Add(a, _consts[181]))
	m.T0[E].(func(*base.Module, int32))(m, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return c
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if u == 0 {
		goto b
	}
	Fn19856(m, b, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return c
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l2
	return c
i:
	x = *(*int32)(unsafe.Add(a, _consts[182]))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 25702016
	B = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, _consts[183])) = B - y
	C = 25702052
	D = *(*int32)(unsafe.Add(a, _consts[184]))
	*(*int32)(unsafe.Add(a, _consts[184])) = D - 1
	goto j
}
func Fn20453(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, e, c, h, f, i, j, k, l, n, o, p, q, r, s, t int32
	var u, b, v, w, x, y int32
	var d int64
	_ = j
	g = m.G0
	e = g - 16
	m.G0 = e
	if l2 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if f != 0 {
		goto e
	}
f:
	j = Fn20515(m, l0, 14089, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	m.G0 = e + 16
	return
d:
	Fn20066(m, c, l2)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto a
	}
b:
	return
g:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if l&1 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if o == 167 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	Fn19917(m, l0, 9255863, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	Fn20066(m, c, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i != 0 {
		goto g
	}
	goto f
c:
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if s < r {
		goto h
	}
	b = Fn19876(m, c, 52)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if b == 0 {
		goto i
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	x = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(x)
	y = 146
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 131072
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b
	goto a
h:
	Fn19917(m, l0, 8796205, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	Fn20066(m, c, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
i:
	Fn20066(m, c, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn20487(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, i, d, b, k, e, f, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, g, D, E, F, c int32
	_, _ = x, z
	h = 0
	j = Fn27955(m, l1)
	a = m.M
	i = Fn27943(m, l1, 95, j+1)
	a = m.M
	if i == 0 {
		c = h
		goto b
	}
	d = i - l1
	b = Fn19876(m, l0, base.I64_extend_i32_s(d)+1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		c = h
		goto b
	}
	if d != 0 {
		goto f
	}
g:
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(e)
	f = Fn20055(m, l0, b, e)
	a = m.M
	if l0 == e {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(l) <= uint32(b) {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(n) <= uint32(b) {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(p) {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
c:
	g = 0
	if f == g {
		c = g
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+43)))
	if D != 1 {
		c = g
		goto b
	}
	E = Fn20627(m, l0, f, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = E
b:
	return c
a:
	return 0
f:
	base.MemoryCopy(m, b, l1, d)
	goto g
d:
	t = *(*int32)(unsafe.Add(a, _consts[180]))
	if t != 0 {
		goto i
	}
j:
	B = *(*int32)(unsafe.Add(a, _consts[181]))
	m.T0[B].(func(*base.Module, int32))(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if r == 0 {
		goto d
	}
	Fn19856(m, l0, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto c
i:
	u = *(*int32)(unsafe.Add(a, _consts[182]))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 25702016
	y = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, _consts[183])) = y - v
	z = 25702052
	A = *(*int32)(unsafe.Add(a, _consts[184]))
	*(*int32)(unsafe.Add(a, _consts[184])) = A - 1
	goto j
}
func Fn20740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, e, f, c, i, j, g, k, b, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, d int32
	_, _ = x, z
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+48)))
	if l2 <= h {
		d = 0
		goto c
	}
	e = 7
	f = (l2 + e) & -8
	c = Fn19876(m, l0, base.I64_extend_i32_u(f<<2))
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if c == 0 {
		d = e
		goto c
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+48)))
	g = j << 2
	if g != 0 {
		goto f
	}
g:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if b == l1+60 {
		goto a
	}
	if l0 == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(l) <= uint32(b) {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(n) <= uint32(b) {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(p) {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
a:
	*(*uint16)(unsafe.Add(a, uint32(l1)+48)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c
	d = 0
c:
	return d
b:
	return 0
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	base.MemoryCopy(m, c, k, g)
	goto g
d:
	if b == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[180]))
	if t != 0 {
		goto i
	}
j:
	B = *(*int32)(unsafe.Add(a, _consts[181]))
	m.T0[B].(func(*base.Module, int32))(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if r == 0 {
		goto d
	}
	Fn19856(m, l0, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto a
i:
	u = *(*int32)(unsafe.Add(a, _consts[182]))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = 25702016
	y = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, _consts[183])) = y - v
	z = 25702052
	A = *(*int32)(unsafe.Add(a, _consts[184]))
	*(*int32)(unsafe.Add(a, _consts[184])) = A - 1
	goto j
}
func Fn20827(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, p, q, c, j, f, r int64
	var d, g, s, t, k, e, u, v, w, x, b, y, l, z, A, B int32
	var C, D, n, o, E, F, G, H, I int32
	var h float64
	_, _ = x, E
	i = 0
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if g&36 != 0 {
		goto d
	}
	if g&8 != 0 {
		goto e
	}
	if g&18 == 0 {
		c = i
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s == 0 {
		c = i
		goto a
	}
	t = m.G0
	k = 16
	e = t - k
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	x = Fn20042(m, u, e+8, v, w)
	a = m.M
	q = *(*int64)(unsafe.Add(a, uint32(e)+8))
	m.G0 = e + k
	c = q
a:
	j = 0
	if j < c {
		goto f
	}
	f = j
g:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	r = int64(*(*int32)(unsafe.Add(a, uint32(y)+120)))
	if uint64(f) <= uint64(r) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	E = Fn19921(m, b, 8765921, -1, 1, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if H&1 != 0 {
		goto i
	}
c:
	return
d:
	p = *(*int64)(unsafe.Add(a, uint32(d)))
	c = p
	goto a
e:
	h = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(h, float64(-9.223372036854775e+18)) != 0 {
		goto j
	}
	if base.F64_gt(h, float64(9.223372036854775e+18)) != 0 {
		goto k
	}
	c = base.I64_trunc_sat_f64_s(h)
	goto a
j:
	c = int64(-9223372036854775807 - 1)
	goto a
k:
	c = 9223372036854775807
	goto a
f:
	f = c
	goto g
h:
	l = base.I32_wrap_i64(f)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if z&144 == 0 {
		goto l
	}
m:
	Fn19982(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
n:
	C = 1040
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(C)
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	n = 0
	if n < l {
		goto o
	}
	o = n
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	return
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if A == 0 {
		goto n
	}
	goto m
b:
	return
o:
	o = l
	goto p
i:
	Fn19995(m, l0, 8765921, -1, 1, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn20831(m *base.Module, l0 int32) {
	a := m.M
	var h, l, n, o, p, b, q, r, i, s, t, u, c, v, w, x int32
	var y, d, z, A, B, C, e, D, E, F int32
	var G, j int64
	var f, k, g float64
	_ = t
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(h)+16)))
	if 0 <= l {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b = p
d:
	if b == 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if G <= 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if q != 0 {
		goto e
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if D&144 != 0 {
		goto f
	}
	F = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(F)
	*(*int64)(unsafe.Add(a, uint32(e))) = j
a:
	return
c:
	n = Fn20016(m, l0, 0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = n
		goto d
	}
b:
	return
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if r != 0 {
		goto g
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)))
	k = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if uint64(base.I64_reinterpret_f64(k)<<1) <= 18437736874454810623 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if z&144 != 0 {
		goto i
	}
	B = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(B)
j:
	if base.F64_ne(f, f) != 0 {
		goto a
	}
	C = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(C)
	*(*float64)(unsafe.Add(a, uint32(d))) = f
	return
g:
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = Fn19921(m, s, 8424091, -1, i, -1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	return
h:
	g = base.F64_add(k, f)
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if v&144 != 0 {
		goto k
	}
	x = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(x)
l:
	if base.F64_ne(g, g) != 0 {
		goto a
	}
	y = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(y)
	*(*float64)(unsafe.Add(a, uint32(c))) = g
	return
k:
	Fn19922(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto l
i:
	Fn19922(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto j
f:
	Fn19920(m, e, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	return
}
func Fn20910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, d, g, c, b, x, y, z, k, l, n, h, i, o, p, q int32
	var r, j, e, s, A, B, t, u, C, v, f int32
	w = m.G0
	d = w - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	g = l0
	c = l1
	b = 0
b:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	y = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[185]))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l == 48 {
		goto c
	}
	n = l - 49
	h = g
	i = n
	o = 0
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((p-58)&255) < 246 {
		f = b
		goto a
	}
	q = 1
	r = o*10 + p - 48
	if i&255 != 0 {
		h = h + q
		i = i - q
		o = r
		goto d
	}
	j = g + n&255 + 1
	e = r
e:
	if e < base.I32_extend8_s(x-48) {
		f = b
		goto a
	}
	if z < e {
		f = b
		goto a
	}
	if k == 0 {
		goto f
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if k != B {
		f = b
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t + u
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(C))) = e
	v = 1
	g = j + v
	c = c + u
	b = b + v
	goto b
g:
	return f
a:
	goto g
c:
	j = g
	e = 0
	goto e
f:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s + 4
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	f = b + 1
	goto a
}
func Fn21228(m *base.Module, l0 int32, l1 float64, l2 int32) int32 {
	a := m.M
	var b, e, f, l, n, g, o, h, p, i, d, q, c, r, s, j int32
	var t, u, v, w, x, y, z, A, B int32
	var k float64
	var C, D, E int64
	_ = x
	b = l2
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if e != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == 0 {
		goto e
	}
	h = l0 + b<<2
	p = *(*int32)(unsafe.Add(a, uint32(h)+84))
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = p + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto a
	}
	d = i
f:
	k = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_gt(k, l1) == 0 {
		goto g
	}
h:
	if e == 0 {
		goto a
	}
	c = Fn21249(m, l0, l1, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if c == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = c - s
	if j <= 95 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	x = Fn21231(m, v, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	C = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(c))) = E
a:
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(b)
	*(*float64)(unsafe.Add(a, uint32(l0)+40)) = l1
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(z)
	return l0 + 40
c:
	A = Fn21249(m, l0, l1, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	return A
d:
	f = l0 + b<<2
	l = *(*int32)(unsafe.Add(a, uint32(f)+84))
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = l + 1
	d = l0 + 40
	goto f
e:
	g = l0 + b<<2
	o = *(*int32)(unsafe.Add(a, uint32(g)+84))
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = o + 1
	goto a
g:
	if base.F64_ne(l1, k) != 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if uint32(q) <= uint32(b) {
		goto c
	}
	goto h
b:
	return 0
i:
	return 0
j:
	t = base.I32_div_s(j, int32(6))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(t+l0+68))) = u
	goto k
}
func Fn21343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, n, b, o, p, i, q, r, j, f, s, k, g, t, u, v int32
	var h, d, w, l, x, y, z, A, B, e, C, D int32
	_ = s
	c = 0
	n = m.G0
	b = n - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l5))) = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	i = o + p<<2 + 216
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(r)+80))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	f = Fn12016(m, j, l2, l3, c)
	a = m.M
	s = base.B2i32(c <= f)
	if c <= f {
		goto e
	}
	k = c
f:
	*(*int32)(unsafe.Add(a, uint32(l5))) = k
	if c <= f {
		h = c
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[51]))
	if uint32(g) <= 27 {
		goto g
	}
h:
	t = Fn22116(m, g, b+32, 256)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	Fn21447(m, l1, 8573959, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+1580)) = g
	d = 55
i:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if w&8 == 0 {
		e = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if l != 0 {
		goto j
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z <= 0 {
		e = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	Fn21452(m, l1, l0, 8428446, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	e = d
a:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	*(*int32)(unsafe.Add(a, uint32(C+D<<2+216))) = q
	m.G0 = b + 288
	return e
c:
	if l1 == 0 {
		e = h
		goto a
	}
	d = h
	goto i
e:
	k = f
	goto f
g:
	if int32(1)<<(uint(g)%32)&201326656 != 0 {
		h = 81
		goto c
	}
	goto h
b:
	return 0
j:
	x = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if x <= 0 {
		e = d
		goto a
	}
	goto d
	goto d
}
func Fn21347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, q, r, g, s, t, h, i, u, v, w, j, k, x int32
	var l, y, e, z, A, B, C, c, D int32
	var E, F, f, d, n int64
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch l2 - 2 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	case 6:
		goto f
	case 8:
		goto g
	case 12:
		goto h
	case 14:
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+52))
	B = m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, l1, l2, l3, l4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto k
	}
	c = B
a:
	D = m.G0
	m.G0 = D + 32
	return c
c:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == 25518256 {
		goto l
	}
	l = l0 + 17
m:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*int32)(unsafe.Add(a, uint32(l3))) = y & 1
	c = 0
	goto a
f:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	base.MemoryCopy(m, l4, b+84, int32(98))
	c = k
	goto a
d:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+237)))
	if t&1 != 0 {
		goto n
	}
	j = -1
o:
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	c = 0
	goto a
g:
	g = 0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = (b + 16) & (g - s&1)
	c = g
	goto a
h:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+236)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = r
	c = 0
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l4))) = q
	c = 0
	goto a
n:
	h = b + 216
	i = b + 184
	E = *(*int64)(unsafe.Add(a, uint32(h)))
	F = *(*int64)(unsafe.Add(a, uint32(i)))
	f = E - F
	if 9223372036854774 < f {
		goto p
	}
	if f < -9223372036854774 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	v = *(*int32)(unsafe.Add(a, uint32(i)+8))
	w = base.I32_div_s(u-v, int32(1000))
	d = base.I64_extend_i32_s(w) + f*1000
b:
	if 2147483647 <= d {
		goto r
	}
	n = d
s:
	j = base.I32_wrap_i64(n)
	goto o
p:
	d = 9223372036854775807
	goto b
q:
	d = int64(-9223372036854775807 - 1)
	goto b
r:
	n = 2147483647
	goto s
l:
	l = b + 237
	goto m
j:
	c = 48
	goto a
k:
	return 0
}
func Fn21481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, i, o, p, d, q, j, r, s, t, u, e, k, b, l, v int32
	var w, x, y, f, n, z, A, B, C, D, c, E, F, G, g int32
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == h {
		goto c
	}
	j = i
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, r)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = j + t<<2
	k = e
e:
	b = *(*int32)(unsafe.Add(a, uint32(k)))
	if b == 0 {
		goto f
	}
	l = b + 16
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, v, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		k = b
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
i:
	g = l3
b:
	return g
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, _consts[186]))
	d = m.T0[p].(func(*base.Module, int32, int32) int32)(m, o, 4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d == 0 {
		g = h
		goto b
	}
	j = d
	goto d
a:
	return 0
f:
	D = *(*int32)(unsafe.Add(a, _consts[187]))
	c = m.T0[D].(func(*base.Module, int32) int32)(m, l2+20)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if c == 0 {
		g = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	if l2 != 0 {
		goto j
	}
k:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G + 1
	goto i
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.T0[B].(func(*base.Module, int32))(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto h
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.T0[n].(func(*base.Module, int32, int32, int32))(m, l, z, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto m
j:
	base.MemoryCopy(m, c+16, l1, l2)
	goto k
}
func Fn21505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, c, k, i, p, q, r, s, l, t, b, d, e, j, u, v int32
	var n, w, x, f, g, y, z, h int32
	o = m.G0
	c = o - 16
	m.G0 = c
	if l2&1 != 0 {
		goto e
	}
	k = 0
f:
	if k == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[188]))) = l4
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[189]))) = l3
	l = 3
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if t == l {
		goto h
	}
	y = Fn21506(m, l0, l1, l2, 2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = y
b:
	m.G0 = c + 16
	return h
e:
	k = l4
	goto f
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	r = m.T0[q].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, i, l2, l3, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = r
	goto b
i:
	h = 23
	goto b
a:
	return 0
h:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[190])))
	if uint32(l4) < uint32(b) {
		goto j
	}
	d = b
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[188]))) = l4 - d
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[190]))) = b - d
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[189]))) = d + l3
	if uint32(l4) < uint32(b) {
		f = 0
		g = l
		goto c
	}
	e = 0
	if uint32(b) < uint32(l4) {
		goto l
	}
	j = e
m:
	u = Fn13293(m, l1+16408)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if uint32(b) < uint32(l4) {
		f = j
		g = e
		goto c
	}
	if u == 0 {
		f = j
		g = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[191])))
	if n != 0 {
		goto n
	}
	Fn21447(m, l0, 9221605, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	f = 61
	g = e
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = g
	h = f
	goto b
j:
	d = l4
	goto k
l:
	j = 23
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	Fn21447(m, l0, 8573175, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn21659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, n, d, b, o, h, p, q, r, i, s, t, u, v, w, x int32
	var j, y, f, k, z, g, A, B, l, C, D, c int32
	e = 0
	n = m.G0
	d = n - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == e {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+736))
	if h == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+488)))
	if q&32 != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if i != 0 {
		goto f
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+736))
	x = *(*int32)(unsafe.Add(a, _consts[187]))
	j = m.T0[x].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+232)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+736))
	if j == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+236)) = k
	g = f
i:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(g)+488)))
	B = A | 32
	*(*uint16)(unsafe.Add(a, uint32(g)+488)) = uint16(B)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l)+232))
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	D = *(*int32)(unsafe.Add(a, uint32(l)+236))
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	c = 0
b:
	m.G0 = d + 16
	return c
c:
	Fn21447(m, l0, 8834381, 0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		c = 2
		goto b
	}
a:
	return 0
d:
	Fn21447(m, l0, 9210723, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = 2
	goto b
e:
	Fn21447(m, l0, 8895057, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 81
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if uint32(h) <= uint32(s) {
		g = b
		goto i
	}
	t = *(*int32)(unsafe.Add(a, _consts[192]))
	m.T0[t].(func(*base.Module, int32))(m, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(v)+232)) = 0
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	Fn21447(m, l0, 8540274, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = 27
	goto b
}
func Fn21685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ax, f, ac, h, g, ay, ad, N, O, az, o, ae, af, ag, ah, aA int32
	var ai, aj, E, k, p, q, b, d, P, Q, ak, al, am, aB, an, i int32
	var R, ao, r, l, ap, s, t, u, v, F, G, S, T, H, aC, aD int32
	var w, x, c, e, U, V, aq, ar, as, aE, at, j, W, au, y, n int32
	var av, z, A, B, C, I, J, X, Y, K, L, aF, Z, aa, aw, aG int32
	var ab, aH, aI, aJ, D int32
	var aK, aL int64
	ax = m.G0
	f = ax - 80
	m.G0 = f
	ac = 2
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if h == 0 {
		D = ac
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		D = ac
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ay == 91 {
		goto s
	}
	if l2 == 0 {
		goto h
	}
	w = l1 + 12
	x = l1 + 20
	c = 0
	if w != 0 {
		goto t
	}
u:
	if x != 0 {
		goto v
	}
w:
	if g == 0 {
		z = c
		A = c
		B = c
		C = c
		goto b
	}
	e = c
x:
	U = h + e
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if V == 0 {
		goto y
	}
	if uint32((V-48)&255) < 10 {
		goto i
	}
	switch V - 37 {
	case 0:
		goto z
	default:
		z = e
		A = e
		B = c
		C = c
	case 9, 21, 28, 29, 30, 31, 32, 33, 60, 61, 62, 63, 64, 65:
		goto i
	}
b:
	if g != A {
		K = c
		goto f
	}
	I = z
	J = B
	X = C
j:
	if w == 0 {
		goto k
	}
	if I == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(w))) = h
k:
	Y = 1
	if x == 0 {
		K = Y
		goto f
	}
	if J == 0 {
		K = Y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(x))) = X
	K = Y
f:
	if K == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(L) <= 45 {
		goto A
	}
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+46)) = uint8(aJ)
l:
	D = 0
a:
	m.G0 = f + 80
	return D
s:
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = h + ad
	N = f + 76
	O = f + 16
	az = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(O))) = 0
	o = 0
B:
	ae = o + az
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if af == 0 {
		goto m
	}
	if af == 93 {
		goto m
	}
	ag = 1
	ah = o + ag
	if uint32(ah) <= uint32(g-ad) {
		o = ah
		goto B
	}
	ai = ag
C:
	aj = ai
D:
	if aj == 0 {
		goto E
	}
F:
	D = 3
	goto a
G:
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+46)) = uint8(aD)
	goto l
H:
	if o == 0 {
		goto I
	}
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aA
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(N))) = ae
	ai = 0
	goto C
m:
	goto H
I:
	aj = 2
	goto D
E:
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	k = *(*int32)(unsafe.Add(a, uint32(f)+20))
	p = l1 + 12
	q = l1 + 20
	b = 0
	if p != 0 {
		goto J
	}
K:
	if q != 0 {
		goto L
	}
M:
	if k == 0 {
		s = b
		t = b
		u = b
		v = b
		goto c
	}
	d = b
N:
	P = E + d
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if Q == 0 {
		goto O
	}
	if uint32((Q-48)&255) < 10 {
		goto n
	}
	switch Q - 37 {
	case 0:
		goto P
	default:
		s = d
		t = d
		u = b
		v = b
	case 9, 21, 28, 29, 30, 31, 32, 33, 60, 61, 62, 63, 64, 65:
		goto n
	}
c:
	if k != t {
		H = b
		goto g
	}
	F = s
	G = u
	S = v
o:
	if p == 0 {
		goto p
	}
	if F == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(p))) = E
p:
	T = 1
	if q == 0 {
		H = T
		goto g
	}
	if G == 0 {
		H = T
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	H = T
g:
	if H != 0 {
		goto G
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_rotl(aK, int64(32))
	Fn21447(m, l0, 9259438, f)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto Q
	}
	goto F
J:
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	goto K
L:
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	goto M
P:
	al = 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(P+al))))
	if am != 50 {
		goto R
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(P+2))))
	an = 53 - aB
S:
	if an != 0 {
		goto T
	}
	i = d + 3
U:
	R = i + E
	if uint32(k) <= uint32(i) {
		s = d
		t = i
		u = b
		v = R
		goto c
	}
	ao = k - i
	r = b
V:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(r+(E+i)))))
	if l == 0 {
		goto q
	}
	if uint32((l&223-65)&255) < 26 {
		goto d
	}
	if uint32((l-48)&255) < 10 {
		goto d
	}
	if uint32(l-45) < 2 {
		goto d
	}
	if l == 126 {
		goto d
	}
	if l != 95 {
		goto q
	}
d:
	ap = r + 1
	if ao != ap {
		r = ap
		goto V
	}
	F = d
	G = ao
	S = R
	goto o
W:
	F = k
	G = b
	S = b
	goto o
O:
	s = d
	t = d
	u = b
	v = b
	goto c
n:
	ak = d + 1
	if k != ak {
		d = ak
		goto N
	}
	goto W
R:
	an = 50 - am
	goto S
T:
	i = d + al
	goto U
q:
	s = d
	t = i + r
	u = r
	v = R
	goto c
Q:
	return 0
h:
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = aL
	goto l
t:
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(x))) = 0
	goto w
z:
	ar = 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(U+ar))))
	if as != 50 {
		goto X
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(U+2))))
	at = 53 - aE
Y:
	if at != 0 {
		goto Z
	}
	j = e + 3
aa:
	W = j + h
	if uint32(g) <= uint32(j) {
		z = e
		A = j
		B = c
		C = W
		goto b
	}
	au = g - j
	y = c
ab:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(y+(h+j)))))
	if n == 0 {
		goto r
	}
	if uint32((n&223-65)&255) < 26 {
		goto e
	}
	if uint32((n-48)&255) < 10 {
		goto e
	}
	if uint32(n-45) < 2 {
		goto e
	}
	if n == 126 {
		goto e
	}
	if n != 95 {
		goto r
	}
e:
	av = y + 1
	if au != av {
		y = av
		goto ab
	}
	I = e
	J = au
	X = W
	goto j
ac:
	I = g
	J = c
	X = c
	goto j
y:
	z = e
	A = e
	B = c
	C = c
	goto b
i:
	aq = e + 1
	if g != aq {
		e = aq
		goto x
	}
	goto ac
X:
	at = 50 - as
	goto Y
Z:
	j = e + ar
	goto aa
r:
	z = e
	A = j + y
	B = y
	C = W
	goto b
A:
	if L != 0 {
		goto ad
	}
ae:
	Z = 0
	aa = 16
	aw = f + aa
	*(*uint8)(unsafe.Add(a, uint32(aw+L))) = uint8(Z)
	aG = m.G0
	ab = aG - aa
	m.G0 = ab
	aH = Fn22109(m, 1, aw, ab+12)
	a = m.M
	m.G0 = ab + aa
	aI = base.B2i32(Z < aH) ^ 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+46)) = uint8(aI)
	D = Z
	goto a
ad:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, f+16, aF, L)
	goto ae
}
func Fn21916(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, o, p, I, g, q, r, d, h, s, b, c, t, u, v, J int32
	var K, L, w, N, O, P, x, Q, R, y, S, T, U, z, V, W int32
	var X, i, j, k, A, l, B, C, Y, n, D, E, F, G, e, H int32
	var Z, aa, ab, ac, ad int32
	f = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+62)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[193]))))
	g = I & l1
	q = o + g<<2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == f {
		F = l1
		G = l2
		e = g
		H = f
	} else {
		d = l1
		h = l2
		s = o
		b = g
		c = f
		t = p
		u = q
		v = r
		for {
			J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			K = int32(*(*uint8)(unsafe.Add(a, uint32(J+b))))
			if uint32(K) < uint32(c&255) {
				*(*int32)(unsafe.Add(a, uint32(u))) = h
				L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				w = L + b
				N = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
				O = N ^ c
				*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(O)
				P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				x = P + b
				Q = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
				*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(c)
				R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				y = R + b
				S = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
				T = S ^ d
				*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(T)
				U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				z = U + b
				V = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
				*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(d)
				W = *(*int32)(unsafe.Add(a, uint32(l0)))
				X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+62)))
				i = d ^ V
				j = v
				k = W
				A = c ^ Q
				l = X
			} else {
				i = d
				j = h
				k = s
				A = c
				l = t
			}
			B = 1
			C = A + B
			Y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[193]))))
			n = Y & (b + B)
			D = k + n<<2
			E = *(*int32)(unsafe.Add(a, uint32(D)))
			if E != 0 {
				d = i
				h = j
				s = k
				b = n
				c = C
				t = l
				u = D
				v = E
				continue
			}
			break
			break
		}
		F = i
		G = j
		e = n
		H = C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(Z+e))) = uint8(F)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aa+e<<2))) = G
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ab+e))) = uint8(H)
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+60)))
	ad = ac + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+60)) = uint16(ad)
	return
}
func Fn22071(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, f, k, g, t, l, u, c, d, h, i, v, w, x, y int32
	var n, o, p, z, A, j, q, r, e, B, C int32
	_ = y
	s = m.G0
	b = s - 224
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[194]))
	k = *(*int32)(unsafe.Add(a, _consts[195]))
	if k == 23808756 {
		goto c
	}
	g = k
d:
	t = *(*int32)(unsafe.Add(a, _consts[196]))
	if g != t {
		goto e
	}
f:
	if l1 != 0 {
		goto g
	}
h:
	m.G0 = b + 224
	return 0
c:
	g = f
	goto d
e:
	*(*int32)(unsafe.Add(a, _consts[196])) = g
	l = 25702704
	u = 0
	*(*uint8)(unsafe.Add(a, _consts[197])) = uint8(u)
	if f != 0 {
		goto i
	}
	r = l
j:
	*(*int32)(unsafe.Add(a, _consts[198])) = r - 25702704
	goto f
i:
	c = l
	d = f
	h = 25519144
k:
	i = *(*int32)(unsafe.Add(a, _consts[196]))
	v = *(*int32)(unsafe.Add(a, uint32(d)+24))
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, b+16, 200)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto l
	}
	j = c
m:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		c = j
		d = q
		h = h + 4
		goto k
	}
	r = j
	goto j
a:
	return 0
l:
	y = base.B2i32(d == i)
	if d == i {
		goto n
	}
	n = 9258561
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if d == i {
		goto p
	}
	o = 9258762
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if c == 25702704 {
		goto r
	}
	p = 9298503
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 16
	z = Fn21616(m, c, 25702904-c, 8558521, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = z + c
	goto m
n:
	n = 9355702
	goto o
p:
	o = 9355702
	goto q
r:
	p = 9355702
	goto s
g:
	e = *(*int32)(unsafe.Add(a, _consts[198]))
	if uint32(e) < uint32(l1) {
		goto t
	}
	if l1 != 0 {
		goto u
	}
b:
	goto h
t:
	if e != 0 {
		goto v
	}
w:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+e))) = uint8(B)
	goto b
v:
	base.MemoryCopy(m, l0, int32(25702704), e)
	goto w
u:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(C)
	goto b
}
func Fn22090(m *base.Module, l0 int32) {
	a := m.M
	var d, o, p, c, e, q, b, r, f, g, h, s, i, j, t, u int32
	var v, k, w, x, y, z, A, B, C, D, l, n, E, F, G, H int32
	var I, J int32
	d = 0
	if l0 == d {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o != 922961 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p != 0 {
		goto d
	}
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, _consts[192]))
	m.T0[G].(func(*base.Module, int32))(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[192]))
	m.T0[I].(func(*base.Module, int32))(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	return
d:
	c = 108
	e = d
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = q + c
	Fn21570(m, b-96)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = b - 80
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g != 0 {
		goto g
	}
h:
	i = b - 108
	*(*int32)(unsafe.Add(a, uint32(b-76))) = 0
	j = b - 104
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	u = *(*int32)(unsafe.Add(a, _consts[192]))
	m.T0[u].(func(*base.Module, int32))(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	k = b - 100
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	x = *(*int32)(unsafe.Add(a, _consts[192]))
	m.T0[x].(func(*base.Module, int32))(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	A = *(*int32)(unsafe.Add(a, _consts[192]))
	m.T0[A].(func(*base.Module, int32))(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	D = C & 254
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(D)
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b-4))) = l
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	n = e + 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(n) < uint32(E) {
		c = c + 112
		e = n
		goto f
	}
	goto e
a:
	return
g:
	h = *(*int32)(unsafe.Add(a, uint32(b-76)))
	if h != 0 {
		goto i
	}
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto h
i:
	m.T0[h].(func(*base.Module, int32))(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn22102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, u, k, f, d, b, v, w, x, g, c, l, n, o, p, e int32
	var q, y, h, z, A, B, C, i, D, r, s, j, E int32
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = k + l2
	d = f + 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(b) < uint32(d) {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g != 0 {
		goto e
	}
	n = 32
	if uint32(d) <= uint32(n) {
		goto f
	}
	o = d
g:
	if uint32(b) < 32 {
		goto h
	}
	p = o
i:
	e = p
j:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != g {
		goto k
	}
	i = q
l:
	if l2 != 0 {
		goto m
	}
	r = i
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(r+f))) = uint8(s)
	j = s
a:
	E = m.G0
	m.G0 = E + 32
	return j
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, _consts[192]))
	m.T0[w].(func(*base.Module, int32))(m, v)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		j = 100
		goto a
	}
b:
	return 0
e:
	c = g
o:
	if uint32(c) < uint32(d) {
		c = c << 1
		goto o
	}
	if uint32(c) < uint32(b) {
		goto p
	}
	l = b
q:
	e = l
	goto j
p:
	l = c
	goto q
f:
	o = n
	goto g
h:
	p = b
	goto i
k:
	y = *(*int32)(unsafe.Add(a, _consts[199]))
	h = m.T0[y].(func(*base.Module, int32, int32) int32)(m, q, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if h != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
		*(*int32)(unsafe.Add(a, uint32(l0))) = h
		i = h
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, _consts[192]))
	m.T0[B].(func(*base.Module, int32))(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	j = 27
	goto a
m:
	if l2 != 0 {
		goto r
	}
s:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = D
	goto n
r:
	base.MemoryCopy(m, i+k, l1, l2)
	goto s
}
func Fn22285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, v, e, f, g, h, i, w, x, y, z, A, B, C, j, b int32
	var k, l, s, d, D, n, E, c, F, o, G, H, p, I, q, J int32
	var K, L, N, O, P, Q, R, S, t, u int32
	if l4 <= 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if r == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			e = *(*int32)(unsafe.Add(a, uint32(v)+20))
			f = l1
			g = l3
			h = l4
			for {
				i = g << 2
				w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
				x = *(*int32)(unsafe.Add(a, uint32(i+w)))
				y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y+i)))
				A = *(*int32)(unsafe.Add(a, uint32(l2)))
				B = *(*int32)(unsafe.Add(a, uint32(A+i)))
				C = *(*int32)(unsafe.Add(a, uint32(f)))
				j = x
				b = C
				k = z
				l = B
				s = r
				for {
					d = 2
					D = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
					n = e + D<<(uint(d)%32)
					E = *(*int32)(unsafe.Add(a, uint32(n)+2048))
					c = 1
					F = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
					o = e + F<<(uint(d)%32)
					G = *(*int32)(unsafe.Add(a, uint32(o)+1024))
					H = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
					p = e + H<<(uint(d)%32)
					I = *(*int32)(unsafe.Add(a, uint32(p)))
					q = 16
					J = int32(uint32(E+(G+I)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(J)
					K = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[200])))
					L = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[201])))
					N = *(*int32)(unsafe.Add(a, uint32(p)+3072))
					O = int32(uint32(K+(L+N)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(O)
					P = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[202])))
					Q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[203])))
					R = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[200])))
					S = int32(uint32(P+(Q+R)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(S)
					t = s - c
					if t != 0 {
						j = j + c
						b = b + 3
						k = k + c
						l = l + c
						s = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= h {
					f = f + 4
					g = g + u
					h = h - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, v, e, f, g, h, i, w, x, y, z, A, B, C, j, b int32
	var k, l, s, d, D, n, E, c, F, o, G, H, p, I, q, J int32
	var K, L, N, O, P, Q, R, S, t, u int32
	if l4 <= 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if r == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			e = *(*int32)(unsafe.Add(a, uint32(v)+20))
			f = l1
			g = l3
			h = l4
			for {
				i = g << 2
				w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
				x = *(*int32)(unsafe.Add(a, uint32(i+w)))
				y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y+i)))
				A = *(*int32)(unsafe.Add(a, uint32(l2)))
				B = *(*int32)(unsafe.Add(a, uint32(A+i)))
				C = *(*int32)(unsafe.Add(a, uint32(f)))
				j = x
				b = C
				k = z
				l = B
				s = r
				for {
					d = 2
					D = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
					n = e + D<<(uint(d)%32)
					E = *(*int32)(unsafe.Add(a, uint32(n)+2048))
					c = 1
					F = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
					o = e + F<<(uint(d)%32)
					G = *(*int32)(unsafe.Add(a, uint32(o)+1024))
					H = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
					p = e + H<<(uint(d)%32)
					I = *(*int32)(unsafe.Add(a, uint32(p)))
					q = 16
					J = int32(uint32(E+(G+I)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(J)
					K = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[200])))
					L = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[201])))
					N = *(*int32)(unsafe.Add(a, uint32(p)+3072))
					O = int32(uint32(K+(L+N)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(O)
					P = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[202])))
					Q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[203])))
					R = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[200])))
					S = int32(uint32(P+(Q+R)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(S)
					t = s - c
					if t != 0 {
						j = j + c
						b = b + 4
						k = k + c
						l = l + c
						s = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= h {
					f = f + 4
					g = g + u
					h = h - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, v, e, f, g, h, i, w, x, y, z, A, B, C, j, b int32
	var k, l, s, D, d, n, E, c, F, o, G, H, p, I, q, J int32
	var K, L, N, O, P, Q, R, S, t, u int32
	if l4 <= 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if r == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			e = *(*int32)(unsafe.Add(a, uint32(v)+20))
			f = l1
			g = l3
			h = l4
			for {
				i = g << 2
				w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
				x = *(*int32)(unsafe.Add(a, uint32(i+w)))
				y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y+i)))
				A = *(*int32)(unsafe.Add(a, uint32(l2)))
				B = *(*int32)(unsafe.Add(a, uint32(A+i)))
				C = *(*int32)(unsafe.Add(a, uint32(f)))
				j = x
				b = C
				k = z
				l = B
				s = r
				for {
					D = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
					d = 2
					n = e + D<<(uint(d)%32)
					E = *(*int32)(unsafe.Add(a, uint32(n)+2048))
					c = 1
					F = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
					o = e + F<<(uint(d)%32)
					G = *(*int32)(unsafe.Add(a, uint32(o)+1024))
					H = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
					p = e + H<<(uint(d)%32)
					I = *(*int32)(unsafe.Add(a, uint32(p)))
					q = 16
					J = int32(uint32(E+(G+I)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(J)
					K = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[200])))
					L = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[201])))
					N = *(*int32)(unsafe.Add(a, uint32(p)+3072))
					O = int32(uint32(K+(L+N)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(O)
					P = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[202])))
					Q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[203])))
					R = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[200])))
					S = int32(uint32(P+(Q+R)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(S)
					t = s - c
					if t != 0 {
						j = j + c
						b = b + 3
						k = k + c
						l = l + c
						s = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= h {
					f = f + 4
					g = g + u
					h = h - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, v, e, f, g, h, i, w, x, y, z, A, B, C, j, b int32
	var k, l, s, D, d, n, E, c, F, o, G, H, p, I, q, J int32
	var K, L, N, O, P, Q, R, S, t, u int32
	if l4 <= 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if r == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			e = *(*int32)(unsafe.Add(a, uint32(v)+20))
			f = l1
			g = l3
			h = l4
			for {
				i = g << 2
				w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
				x = *(*int32)(unsafe.Add(a, uint32(i+w)))
				y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y+i)))
				A = *(*int32)(unsafe.Add(a, uint32(l2)))
				B = *(*int32)(unsafe.Add(a, uint32(A+i)))
				C = *(*int32)(unsafe.Add(a, uint32(f)))
				j = x
				b = C
				k = z
				l = B
				s = r
				for {
					D = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
					d = 2
					n = e + D<<(uint(d)%32)
					E = *(*int32)(unsafe.Add(a, uint32(n)+2048))
					c = 1
					F = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
					o = e + F<<(uint(d)%32)
					G = *(*int32)(unsafe.Add(a, uint32(o)+1024))
					H = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
					p = e + H<<(uint(d)%32)
					I = *(*int32)(unsafe.Add(a, uint32(p)))
					q = 16
					J = int32(uint32(E+(G+I)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(J)
					K = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[200])))
					L = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[201])))
					N = *(*int32)(unsafe.Add(a, uint32(p)+3072))
					O = int32(uint32(K+(L+N)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(O)
					P = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[202])))
					Q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[203])))
					R = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[200])))
					S = int32(uint32(P+(Q+R)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(S)
					t = s - c
					if t != 0 {
						j = j + c
						b = b + 4
						k = k + c
						l = l + c
						s = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= h {
					f = f + 4
					g = g + u
					h = h - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, v, e, f, g, h, w, i, x, y, z, A, B, C, j, b int32
	var k, l, s, d, D, n, E, c, F, o, G, H, p, I, q, J int32
	var K, L, N, O, P, Q, R, S, t, u int32
	if l4 <= 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if r == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			e = *(*int32)(unsafe.Add(a, uint32(v)+20))
			f = l1
			g = l3
			h = l4
			for {
				w = *(*int32)(unsafe.Add(a, uint32(f)))
				i = g << 2
				x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
				y = *(*int32)(unsafe.Add(a, uint32(i+x)))
				z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z+i)))
				B = *(*int32)(unsafe.Add(a, uint32(l2)))
				C = *(*int32)(unsafe.Add(a, uint32(B+i)))
				j = y
				b = w + 3
				k = C
				l = A
				s = r
				for {
					d = 2
					D = int32(*(*uint8)(unsafe.Add(a, uint32(b-d))))
					n = e + D<<(uint(d)%32)
					E = *(*int32)(unsafe.Add(a, uint32(n)+2048))
					c = 1
					F = int32(*(*uint8)(unsafe.Add(a, uint32(b-c))))
					o = e + F<<(uint(d)%32)
					G = *(*int32)(unsafe.Add(a, uint32(o)+1024))
					H = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
					p = e + H<<(uint(d)%32)
					I = *(*int32)(unsafe.Add(a, uint32(p)))
					q = 16
					J = int32(uint32(E+(G+I)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(J)
					K = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[200])))
					L = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[201])))
					N = *(*int32)(unsafe.Add(a, uint32(p)+3072))
					O = int32(uint32(K+(L+N)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(O)
					P = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[202])))
					Q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[203])))
					R = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[200])))
					S = int32(uint32(P+(Q+R)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(S)
					t = s - c
					if t != 0 {
						j = j + c
						b = b + 4
						k = k + c
						l = l + c
						s = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= h {
					f = f + 4
					g = g + u
					h = h - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, v, e, f, g, h, w, i, x, y, z, A, B, C, j, b int32
	var k, l, s, d, D, n, E, c, F, o, G, H, p, I, q, J int32
	var K, L, N, O, P, Q, R, S, t, u int32
	if l4 <= 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if r == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			e = *(*int32)(unsafe.Add(a, uint32(v)+20))
			f = l1
			g = l3
			h = l4
			for {
				w = *(*int32)(unsafe.Add(a, uint32(f)))
				i = g << 2
				x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
				y = *(*int32)(unsafe.Add(a, uint32(i+x)))
				z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z+i)))
				B = *(*int32)(unsafe.Add(a, uint32(l2)))
				C = *(*int32)(unsafe.Add(a, uint32(B+i)))
				j = y
				b = w + 1
				k = C
				l = A
				s = r
				for {
					d = 2
					D = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
					n = e + D<<(uint(d)%32)
					E = *(*int32)(unsafe.Add(a, uint32(n)+2048))
					c = 1
					F = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
					o = e + F<<(uint(d)%32)
					G = *(*int32)(unsafe.Add(a, uint32(o)+1024))
					H = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
					p = e + H<<(uint(d)%32)
					I = *(*int32)(unsafe.Add(a, uint32(p)))
					q = 16
					J = int32(uint32(E+(G+I)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(J)
					K = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[200])))
					L = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[201])))
					N = *(*int32)(unsafe.Add(a, uint32(p)+3072))
					O = int32(uint32(K+(L+N)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(O)
					P = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[202])))
					Q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[203])))
					R = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[200])))
					S = int32(uint32(P+(Q+R)) >> (uint(q) % 32))
					*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(S)
					t = s - c
					if t != 0 {
						j = j + c
						b = b + 4
						k = k + c
						l = l + c
						s = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= h {
					f = f + 4
					g = g + u
					h = h - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, J, K, d, k, l, n, o, p, q, f, g, h, r, s, t int32
	var u, v, w, x, c, y, b, z, A, B, i, C, D, E, F, G int32
	var L, H, j, N, I, O, P, Q int32
	e = int32(*(*int16)(unsafe.Add(a, uint32(l2))))
	J = int32(*(*int16)(unsafe.Add(a, uint32(l3))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = e - J
	K = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	d = l5 - 1
	if d == 0 {
	} else {
		k = d & 3
		if k != 0 {
			l = l2
			n = d
			o = l4
			p = k
			q = e
			for {
				f = o + 4
				g = l + 2
				h = int32(*(*int16)(unsafe.Add(a, uint32(g))))
				*(*int32)(unsafe.Add(a, uint32(f))) = h - q
				r = 1
				s = n - r
				t = p - r
				if t != 0 {
					l = g
					n = s
					o = f
					p = t
					q = h
					continue
				}
				break
				break
			}
			u = g
			v = s
			w = f
			x = h
		} else {
			u = l2
			v = d
			w = l4
			x = e
		}
		if uint32(l5-2) < 3 {
		} else {
			c = u
			y = v
			b = w + 16
			z = x
			for {
				A = int32(*(*int16)(unsafe.Add(a, uint32(c+2))))
				*(*int32)(unsafe.Add(a, uint32(b-12))) = A - z
				B = 8
				i = 4
				C = int32(*(*int16)(unsafe.Add(a, uint32(c+i))))
				*(*int32)(unsafe.Add(a, uint32(b-B))) = C - A
				D = int32(*(*int16)(unsafe.Add(a, uint32(c+6))))
				*(*int32)(unsafe.Add(a, uint32(b-i))) = D - C
				E = c + B
				F = int32(*(*int16)(unsafe.Add(a, uint32(E))))
				*(*int32)(unsafe.Add(a, uint32(b))) = F - D
				G = y - i
				if G != 0 {
					c = E
					y = G
					b = b + 16
					z = F
					continue
				}
				break
				break
			}
		}
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if L == 0 {
	} else {
		H = K + l1<<2
		j = H + 52
		N = *(*int32)(unsafe.Add(a, uint32(j)))
		I = N - 1
		*(*int32)(unsafe.Add(a, uint32(j))) = I
		if I != 0 {
		} else {
			O = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			P = *(*int32)(unsafe.Add(a, uint32(l0)+264))
			Q = base.I32_div_u_s(O, P)
			*(*int32)(unsafe.Add(a, uint32(j))) = Q
			*(*int32)(unsafe.Add(a, uint32(H+12))) = 15021
		}
	}
	return
}
func Fn22378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, J, K, d, k, l, n, o, p, q, f, g, h, r, s, t int32
	var u, v, w, x, c, y, b, z, A, B, i, C, D, E, F, G int32
	var L, H, j, N, I, O, P, Q int32
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = e - J
	K = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	d = l5 - 1
	if d == 0 {
	} else {
		k = d & 3
		if k != 0 {
			l = l2
			n = d
			o = l4
			p = k
			q = e
			for {
				f = o + 4
				g = l + 2
				h = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
				*(*int32)(unsafe.Add(a, uint32(f))) = h - q
				r = 1
				s = n - r
				t = p - r
				if t != 0 {
					l = g
					n = s
					o = f
					p = t
					q = h
					continue
				}
				break
				break
			}
			u = g
			v = s
			w = f
			x = h
		} else {
			u = l2
			v = d
			w = l4
			x = e
		}
		if uint32(l5-2) < 3 {
		} else {
			c = u
			y = v
			b = w + 16
			z = x
			for {
				A = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
				*(*int32)(unsafe.Add(a, uint32(b-12))) = A - z
				B = 8
				i = 4
				C = int32(*(*uint16)(unsafe.Add(a, uint32(c+i))))
				*(*int32)(unsafe.Add(a, uint32(b-B))) = C - A
				D = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
				*(*int32)(unsafe.Add(a, uint32(b-i))) = D - C
				E = c + B
				F = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
				*(*int32)(unsafe.Add(a, uint32(b))) = F - D
				G = y - i
				if G != 0 {
					c = E
					y = G
					b = b + 16
					z = F
					continue
				}
				break
				break
			}
		}
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if L == 0 {
	} else {
		H = K + l1<<2
		j = H + 52
		N = *(*int32)(unsafe.Add(a, uint32(j)))
		I = N - 1
		*(*int32)(unsafe.Add(a, uint32(j))) = I
		if I != 0 {
		} else {
			O = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			P = *(*int32)(unsafe.Add(a, uint32(l0)+264))
			Q = base.I32_div_u_s(O, P)
			*(*int32)(unsafe.Add(a, uint32(j))) = Q
			*(*int32)(unsafe.Add(a, uint32(H+12))) = 15032
		}
	}
	return
}
func Fn22475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var H, I, f, g, h, i, j, b, k, t, J, u, l, n, c, v int32
	var o, d, w, p, e, x, y, z, A, q, B, C, D, E, F, r int32
	var G, K, s int32
	if 0 < l4 {
		H = *(*int32)(unsafe.Add(a, uint32(l1)))
		I = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		f = l2
		g = l3
		h = l4
		i = I
		for {
			j = *(*int32)(unsafe.Add(a, uint32(H+f<<2)))
			b = *(*int32)(unsafe.Add(a, uint32(g)))
			if b&3 != 0 {
				k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
				t = 3
				J = k<<(uint(t)%32)&2016 | int32(uint32(k)>>(uint(t)%32)) | k<<8&63488
				*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(J)
				u = 1
				l = b + 2
				n = j + u
				c = i - u
			} else {
				l = b
				n = j
				c = i
			}
			v = int32(uint32(c) >> 1)
			if v != 0 {
				o = l
				d = n
				w = v
				for {
					p = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
					e = 3
					x = 2016
					y = 8
					z = 63488
					A = 1
					q = int32(*(*uint8)(unsafe.Add(a, uint32(d+A))))
					*(*int32)(unsafe.Add(a, uint32(o))) = p<<(uint(e)%32)&x | int32(uint32(p)>>(uint(e)%32)) | p<<(uint(y)%32)&z | (q<<(uint(y)%32)&z|q<<(uint(e)%32)&x|int32(uint32(q)>>(uint(e)%32)))<<16
					B = d + 2
					C = o + 4
					D = w - A
					if D != 0 {
						o = C
						d = B
						w = D
						continue
					}
					break
					break
				}
				E = C
				F = B
			} else {
				E = l
				F = n
			}
			if c&1 != 0 {
				r = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
				G = 3
				K = r<<(uint(G)%32)&2016 | int32(uint32(r)>>(uint(G)%32)) | r<<8&63488
				*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(K)
			} else {
			}
			s = 1
			if uint32(s) < uint32(h) {
				f = f + s
				g = g + 4
				h = h - s
				i = c
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, G, f, g, h, i, j, b, k, u, H, l, n, c, v, o int32
	var d, w, p, e, x, q, y, r, z, A, B, C, D, s, E, I int32
	var t int32
	if 0 < l4 {
		F = *(*int32)(unsafe.Add(a, uint32(l1)))
		G = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		f = l2
		g = l3
		h = l4
		i = G
		for {
			j = *(*int32)(unsafe.Add(a, uint32(F+f<<2)))
			b = *(*int32)(unsafe.Add(a, uint32(g)))
			if b&3 != 0 {
				k = int32(*(*int16)(unsafe.Add(a, uint32(j))))
				u = 3
				H = k<<(uint(u)%32)&2016 | int32(uint32(k)>>(uint(u)%32)) | k<<8&63488
				*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(H)
				l = b + 4
				n = j + 2
				c = i - 1
			} else {
				l = b
				n = j
				c = i
			}
			v = int32(uint32(c) >> 1)
			if v != 0 {
				o = l
				d = n
				w = v
				for {
					p = int32(*(*int16)(unsafe.Add(a, uint32(d))))
					e = 3
					x = 2016
					q = 8
					y = 63488
					r = int32(*(*int16)(unsafe.Add(a, uint32(d+2))))
					*(*int32)(unsafe.Add(a, uint32(o))) = p<<(uint(e)%32)&x | int32(uint32(p)>>(uint(e)%32)) | p<<(uint(q)%32)&y | (r<<(uint(e)%32)&x|int32(uint32(r)>>(uint(e)%32))|r<<(uint(q)%32)&y)<<16
					z = d + 4
					A = o + q
					B = w - 1
					if B != 0 {
						o = A
						d = z
						w = B
						continue
					}
					break
					break
				}
				C = A
				D = z
			} else {
				C = l
				D = n
			}
			if c&1 != 0 {
				s = int32(*(*int16)(unsafe.Add(a, uint32(D))))
				E = 3
				I = s<<(uint(E)%32)&2016 | int32(uint32(s)>>(uint(E)%32)) | s<<8&63488
				*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(I)
			} else {
			}
			t = 1
			if uint32(t) < uint32(h) {
				f = f + t
				g = g + 4
				h = h - t
				i = c
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, G, f, g, h, i, j, b, k, u, H, l, n, c, v, o int32
	var d, w, p, e, x, q, y, r, z, A, B, C, D, s, E, I int32
	var t int32
	if 0 < l4 {
		F = *(*int32)(unsafe.Add(a, uint32(l1)))
		G = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		f = l2
		g = l3
		h = l4
		i = G
		for {
			j = *(*int32)(unsafe.Add(a, uint32(F+f<<2)))
			b = *(*int32)(unsafe.Add(a, uint32(g)))
			if b&3 != 0 {
				k = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
				u = 3
				H = k<<(uint(u)%32)&2016 | int32(uint32(k)>>(uint(u)%32)) | k<<8&63488
				*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(H)
				l = b + 4
				n = j + 2
				c = i - 1
			} else {
				l = b
				n = j
				c = i
			}
			v = int32(uint32(c) >> 1)
			if v != 0 {
				o = l
				d = n
				w = v
				for {
					p = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
					e = 3
					x = 2016
					q = 8
					y = 63488
					r = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
					*(*int32)(unsafe.Add(a, uint32(o))) = (p<<(uint(e)%32)&x|int32(uint32(p)>>(uint(e)%32))|p<<(uint(q)%32)&y)<<16 | (r<<(uint(e)%32)&x | int32(uint32(r)>>(uint(e)%32)) | r<<(uint(q)%32)&y)
					z = d + 4
					A = o + q
					B = w - 1
					if B != 0 {
						o = A
						d = z
						w = B
						continue
					}
					break
					break
				}
				C = A
				D = z
			} else {
				C = l
				D = n
			}
			if c&1 != 0 {
				s = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
				E = 3
				I = s<<(uint(E)%32)&2016 | int32(uint32(s)>>(uint(E)%32)) | s<<8&63488
				*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(I)
			} else {
			}
			t = 1
			if uint32(t) < uint32(h) {
				f = f + t
				g = g + 4
				h = h - t
				i = c
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, k, l, n, o, p, d, e, h, f, q, D, E, b, F, G int32
	var r, H, s, t, I, u, v, w, J, K, c, L, N, x, O, y int32
	var z, i, P, j, A, B, C int32
	g = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if k <= g {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l1)+40))
		if l == 0 {
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(l3)))
			o = 1
			p = k
			d = l
			e = g
			h = g
			for {
				if o != 0 {
					f = l2 + h<<2
					q = *(*int32)(unsafe.Add(a, uint32(f)))
					if d != 0 {
						D = *(*int32)(unsafe.Add(a, uint32(f-4)))
						E = *(*int32)(unsafe.Add(a, uint32(n+e<<2)))
						b = 0
						for {
							F = int32(*(*uint8)(unsafe.Add(a, uint32(b+D))))
							G = int32(*(*uint8)(unsafe.Add(a, uint32(b+q))))
							r = 1
							H = int32(uint32(F+G*3+r) >> 2)
							*(*uint8)(unsafe.Add(a, uint32(b+E))) = uint8(H)
							s = b + r
							t = *(*int32)(unsafe.Add(a, uint32(l1)+40))
							if uint32(s) < uint32(t) {
								b = s
								continue
							}
							break
							break
						}
						I = *(*int32)(unsafe.Add(a, uint32(f)))
						u = I
						v = t
					} else {
						u = q
						v = d
					}
					if v == 0 {
						i = 0
					} else {
						w = 4
						J = *(*int32)(unsafe.Add(a, uint32(f+w)))
						K = *(*int32)(unsafe.Add(a, uint32(n+e<<2+w)))
						c = 0
						for {
							L = int32(*(*uint8)(unsafe.Add(a, uint32(c+J))))
							N = int32(*(*uint8)(unsafe.Add(a, uint32(c+u))))
							x = 2
							O = int32(uint32(L+N*3+x) >> (uint(x) % 32))
							*(*uint8)(unsafe.Add(a, uint32(c+K))) = uint8(O)
							y = c + 1
							z = *(*int32)(unsafe.Add(a, uint32(l1)+40))
							if uint32(y) < uint32(z) {
								c = y
								continue
							}
							break
							break
						}
						i = z
					}
					P = *(*int32)(unsafe.Add(a, uint32(l0)+312))
					j = P
					A = i
					B = i
				} else {
					j = p
					A = d
					B = 0
				}
				C = e + 2
				if C < j {
					o = B
					p = j
					d = A
					e = C
					h = h + 1
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22667(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, b, d, o, p, g, h, q, i, j, r, s, e, f, k int32
	var l, t, u, v, w, x int32
	var y, z, A, B int64
	_, _ = u, w
	n = m.G0
	c = n - 48
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d <= 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if o < d {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	i = p + d<<2
d:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != 0 {
		e = j
		goto e
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	e = s
e:
	f = e
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if k == 0 {
		goto c
	}
	l = f + 1
	if k != 37 {
		f = l
		goto f
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if t != 115 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b + 24
	u = Fn27917(m, l1, 200, e, c+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto g
	}
h:
	m.G0 = c + 48
	return
b:
	g = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if d < h {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if q < d {
		goto a
	}
	i = g + (d-h)<<2
	goto d
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	A = *(*int64)(unsafe.Add(a, uint32(b)+40))
	B = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c+24))) = B
	*(*int64)(unsafe.Add(a, uint32(c+16))) = A
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(c))) = y
	w = Fn27917(m, l1, 200, e, c)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto h
	}
g:
	return
}
func Fn22877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, w, c, x, i, y, e, z, A, B, C, D, d, E, F, G int32
	var H, I, b, j, g, J, K, L, N, k, O, l, n, P, Q, R int32
	var S, T, U, V, o, p, q, r, W, X, Y, f, Z, s, aa, t int32
	var u, ab, ac, ad, ae, af, ag, v int32
	_, _, _, _, _, _, _ = C, H, P, R, ab, ad, af
	h = 0
	w = m.G0
	c = w - 112
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	if x <= h {
		goto f
	}
	v = h
g:
	m.G0 = c + 112
	return v
f:
	i = Fn12103(m, l1, 24040952, 24041172, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = Fn25525(m, c+76)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+48))
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, i, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = Fn25405(m, 64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	F = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	G = 64
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(G)
	H = Fn26628(m, d, c+12, 0, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 23886646
	b = c + 12
	j = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	g = *(*int32)(unsafe.Add(a, uint32(c+j)))
	if g == 0 {
		goto i
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(g+18))))
	if K != 0 {
		goto j
	}
	N = 296
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10
b:
	k = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if l < k {
		goto k
	}
	n = l >> 5
l:
	P = Fn26686(m, d, b, k, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn26647(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	switch U {
	case 0:
		q = 9355702
		goto c
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	af = Fn25523(m, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	v = d
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto d
i:
	J = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(J)
	goto b
j:
	L = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(L)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto b
k:
	n = O
	goto l
e:
	W = Fn22793(m, r)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[204])))
	f = Fn26638(m, c+12, Y, -1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	s = 0
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if t < s {
		goto o
	}
	u = t >> 5
p:
	ab = Fn26686(m, d, f, s, u)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn26647(m, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto d
c:
	r = q
	goto e
m:
	q = e + 19
	goto c
n:
	V = *(*int32)(unsafe.Add(a, uint32(e)+28))
	o = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if o != 0 {
		goto q
	}
	p = 9355702
r:
	r = p
	goto e
q:
	p = o
	goto r
o:
	u = aa
	goto p
}
func Fn22990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var v, w, x, y, z, A, e, f, l, B, C, D, c, E, g, F int32
	var n, o, G, H, h, I, J, K, L, N, O, P, Q, R, S, b int32
	var T, U, p, q, V, W, i, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah int32
	var ai, d, r, s, j, t, u, k float64
	_, _, _ = O, Q, ac
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l4)))
	if x <= 0 {
		goto k
	}
e:
	ah = m.G0
	m.G0 = ah + 32
	return l2
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	switch y {
	case 0, 1:
		goto l
	case 2:
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto e
f:
	A = m.G0
	e = A - 272
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+268)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(l-4)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	D = *(*int32)(unsafe.Add(a, _consts[205]))
	if C == D {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b = m.T0[S].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l4)))
	if U <= 0 {
		goto o
	}
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Z <= 0 {
		goto p
	}
g:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	m.T0[af].(func(*base.Module, int32))(m, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
d:
	m.G0 = e + 272
	goto e
l:
	ai = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	d = ai
	goto f
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = base.F64_convert_i32_s(z)
	goto f
n:
	c = Fn23253(m, e+8, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = e + 268
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F <= 0 {
		goto q
	}
c:
	K = *(*int32)(unsafe.Add(a, uint32(e)+268))
	if K <= 0 {
		goto r
	}
s:
	Q = Fn22805(m, c)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto d
	}
a:
	return 0
t:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto c
q:
	r = float64(1.838821689216e+17)
	if base.F64_gt(d, r) != 0 {
		goto u
	}
	s = float64(-1.84303902528e+17)
	if base.F64_lt(d, s) != 0 {
		goto v
	}
	G = Fn25718(m, d)
	a = m.M
	if G != 0 {
		goto t
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	j = d
	h = H
h:
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = j
	I = h&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(I)
	base.MemoryFill(m, c+4, int32(0), int32(120))
	J = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(J)
	goto c
u:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if n&16 != 0 {
		j = r
		h = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto c
v:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if o&16 != 0 {
		j = s
		h = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto c
r:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+36))
	O = m.T0[N].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, c, l2, l3, l4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto s
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
o:
	t = float64(1.838821689216e+17)
	if base.F64_gt(d, t) != 0 {
		goto x
	}
	u = float64(-1.84303902528e+17)
	if base.F64_lt(d, u) != 0 {
		goto y
	}
	V = Fn25718(m, d)
	a = m.M
	if V != 0 {
		goto w
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	k = d
	i = W
i:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = k
	X = i&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(X)
	base.MemoryFill(m, b+4, int32(0), int32(120))
	Y = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(Y)
	goto b
x:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if p&16 != 0 {
		k = t
		i = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
y:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if q&16 != 0 {
		k = u
		i = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
p:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b, l2, l3, l4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn23282(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, v, b, w, n, c, x, o, y, j, d, z, p, A, e, f int32
	var B, q, C, k, g, D, r, E, h, s, t, u, l int32
	i = 0
	v = m.G0
	b = v - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i < w {
		l = i
	} else {
		n = l0 + 719162
		*(*int32)(unsafe.Add(a, uint32(b+12))) = n
		if 0^base.B2i32(n < l0) != 0 {
			*(*int32)(unsafe.Add(a, uint32(l2))) = 1
			l = i
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(b)+12))
			if 0 <= c {
				x = base.I32_div_u_s(c, int32(146097))
				j = x
			} else {
				o = -1
				y = base.I32_div_u_s(c^o, int32(146097))
				j = y ^ o
			}
			d = j*-146097 + c
			if 0 <= d {
				z = base.I32_div_u_s(d, int32(36524))
				e = z
			} else {
				p = -1
				A = base.I32_div_u_s(d^p, int32(36524))
				e = A ^ p
			}
			f = e*-36524 + d
			if 0 <= f {
				B = base.I32_div_u_s(f, int32(1461))
				k = B
			} else {
				q = -1
				C = base.I32_div_u_s(f^q, int32(1461))
				k = C ^ q
			}
			g = k*-1461 + f
			if 0 <= g {
				D = base.I32_div_u_s(g, int32(365))
				h = D
			} else {
				r = -1
				E = base.I32_div_u_s(g^r, int32(365))
				h = E ^ r
			}
			s = 4
			t = base.B2i32(e != s) & base.B2i32(h != s)
			if t != 0 {
				u = h*65171 + g + 1
			} else {
				u = 366
			}
			*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(u)
			l = e*100 + j*400 + k<<2 + h + t
		}
	}
	m.G0 = b + 16
	return l
}
func Fn23732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ai, b, aj, ak, al, z, A, am, an, ao, ap, aq, B, k, C, p int32
	var t, ar, u, as, q, l, e, D, at, E, F, g, G, au, av, aw int32
	var H, I, J, c, K, ax, L, N, h, O, P, Q, ay, az, aA, aB int32
	var aC, aD, R, S, T, d, U, aE, V, W, i, X, aF, aG, aH, Y int32
	var n, Z, r, v, aI, w, aJ, s, o, f, aa, aK, ab, ac, j, ad int32
	var ae, aL, aM, aN, aO, x, af, aP, aQ, aR, aS, aT, ag, aU, aV, ah int32
	var aW, aX, y int32
	_, _, _ = aS, aU, aW
	ai = m.G0
	b = ai - 368
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if al != 0 {
		goto k
	}
	z = l0 + 84
l:
	A = aj + z + l1
	if l2 == 0 {
		goto m
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if an == 39 {
		goto n
	}
	y = 0
f:
	m.G0 = b + 368
	return y
k:
	z = ak
	goto l
g:
	Q = 0
	Fn23729(m, b+216, l3, Q, l2, l4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn26551(m, b+216, P)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto o
	}
	ah = Q
p:
	aW = Fn26540(m, b+216)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	y = ah
	goto f
n:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aw != 0 {
		goto q
	}
	H = l0 + 4
r:
	I = au<<1 + H
	J = I + l1<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if c&63488 != 55296 {
		h = c
		goto b
	}
	if c&1024 == 0 {
		goto s
	}
	if l1 <= 0 {
		h = c
		goto b
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(J-2))))
	if N&64512 != 55296 {
		h = c
		goto b
	}
	h = c + N<<10 - 56613888
b:
	O = h
t:
	P = O
	goto g
u:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aq != 0 {
		goto v
	}
	B = l0 + 4
w:
	k = ao<<1 + B
	C = 1
	p = l1 - C
	t = int32(*(*uint16)(unsafe.Add(a, uint32(k+p<<(uint(C)%32)))))
	if l1 < 2 {
		q = t
		l = p
		goto h
	}
	if t&64512 != 56320 {
		q = t
		l = p
		goto h
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(k+l1<<1-4))))
	if ar&64512 == 55296 {
		goto x
	}
	u = p
y:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(k+u<<1))))
	q = as
	l = u
h:
	e = q & 65535
	if q&63488 != 55296 {
		g = e
		goto c
	}
	if e&1024 == 0 {
		goto z
	}
	if l <= 0 {
		g = e
		goto c
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(k+l<<1-2))))
	if F&64512 != 55296 {
		g = e
		goto c
	}
	g = e + F<<10 - 56613888
c:
	G = g
A:
	P = G
	goto g
m:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(A-1))))
	if am == 39 {
		goto u
	}
	y = 0
	goto f
v:
	B = ap
	goto w
x:
	u = l1 - 2
	goto y
z:
	D = l + 1
	at = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if D == at {
		g = e
		goto c
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(k+D<<1))))
	if E&64512 != 56320 {
		g = e
		goto c
	}
	G = e<<10 + E - 56613888
	goto A
q:
	H = av
	goto r
s:
	K = l1 + 1
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if K == ax {
		h = c
		goto b
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(I+K<<1))))
	if L&64512 != 56320 {
		h = c
		goto b
	}
	O = c<<10 + L - 56613888
	goto t
a:
	return 0
o:
	if l2 == 0 {
		goto B
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aH != 0 {
		goto C
	}
	Y = l0 + 4
D:
	n = aF<<1 + Y
	Z = 1
	r = l1 - Z
	v = int32(*(*uint16)(unsafe.Add(a, uint32(n+r<<(uint(Z)%32)))))
	if l1 < 2 {
		s = v
		o = r
		goto i
	}
	if v&64512 != 56320 {
		s = v
		o = r
		goto i
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(n+l1<<1-4))))
	if aI&64512 == 55296 {
		goto E
	}
	w = r
F:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(n+w<<1))))
	s = aJ
	o = w
i:
	f = s & 65535
	if s&63488 != 55296 {
		j = f
		goto d
	}
	if f&1024 == 0 {
		goto G
	}
	if o <= 0 {
		j = f
		goto d
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(n+o<<1-2))))
	if ac&64512 != 55296 {
		j = f
		goto d
	}
	j = f + ac<<10 - 56613888
d:
	ad = j
H:
	ae = ad
I:
	Fn23729(m, b - -64, l3, 1, l2, l4)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = Fn26551(m, b - -64, ae)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto J
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aO {
		goto K
	}
	if l2 == 1 {
		goto L
	}
	x = l3 + 2360
j:
	af = Fn26640(m, b, x)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn23214(m, l0, l1, af, 0, l4)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn26647(m, af)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ag = aQ
M:
	aU = Fn26540(m, b - -64)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ah = ag
	goto p
B:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aD != 0 {
		goto N
	}
	R = l0 + 4
O:
	S = aB<<1 + R
	T = S + l1<<1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if d&63488 != 55296 {
		i = d
		goto e
	}
	if d&1024 == 0 {
		goto P
	}
	if l1 <= 0 {
		i = d
		goto e
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(T-2))))
	if W&64512 != 55296 {
		i = d
		goto e
	}
	i = d + W<<10 - 56613888
e:
	X = i
Q:
	ae = X
	goto I
N:
	R = aC
	goto O
P:
	U = l1 + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if U == aE {
		i = d
		goto e
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(S+U<<1))))
	if V&64512 != 56320 {
		i = d
		goto e
	}
	X = d<<10 + V - 56613888
	goto Q
C:
	Y = aG
	goto D
E:
	w = l1 - 2
	goto F
G:
	aa = o + 1
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if aa == aK {
		j = f
		goto d
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(n+aa<<1))))
	if ab&64512 != 56320 {
		j = f
		goto d
	}
	ad = f<<10 + ab - 56613888
	goto H
J:
	ag = 0
	goto M
K:
	x = l3 + 1860
	goto j
L:
	x = l3 + 2168
	goto j
}
func Fn23880(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, o, p, f, q, r, d, s, c, t, u, g, b, h, i, j int32
	var v, k, w, x, y, l, n, z int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p != 1 {
		goto a
	}
	if e&112 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if q != 0 {
		goto d
	}
	d = f
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s <= d {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	n = 1024
g:
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = n | z
f:
	return
a:
	c = e & -128
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch u {
	case 0:
		goto h
	default:
	case 5, 7:
		goto b
	case 6:
		goto i
	}
c:
	l = c | 64
j:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(l)
	n = 2592
	goto g
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = f - r + 1
	goto e
b:
	g = l0 + 9
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if 2 <= b {
		goto k
	}
	i = b
	j = g
l:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[206]))))
	k = 1
	w = v - k
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x - y + k
	l = c
	goto j
h:
	if c&255 != 0 {
		goto b
	}
	goto c
i:
	if c&255 != 0 {
		goto c
	}
	goto b
k:
	h = b - 1
	if h != 0 {
		goto m
	}
n:
	i = 1
	j = l0 + b + 8
	goto l
m:
	base.MemoryFill(m, g, int32(9), h)
	goto n
}
func Fn23890(m *base.Module, l0 int32, l1 float64, l2 int32) {
	a := m.M
	var l, b, c, n, d, o, e, p, q, r, s, g, h, t, i, j int32
	var f, u, v, w, x, y int32
	var k, z int64
	l = m.G0
	b = l - 48
	m.G0 = b
	k = base.I64_reinterpret_f64(l1)
	if 18437736874454810624 <= uint64(k<<1) {
		goto c
	}
	Fn23528(m, l1, b+16, 23, b+15, b+8, b+4)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c <= 34 {
		goto d
	}
	d = Fn25405(m, c+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	z = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = z
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if q != 0 {
		goto f
	}
g:
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	g = d
	h = c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = h
	Fn23875(m, g, b+16, l0+60)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if i&1 != 0 {
		goto h
	}
	if i == 0 {
		goto i
	}
	j = 16
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u + (v - w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	y = x | base.I32_wrap_i64(int64(uint64(k)>>56))&128
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(y)
k:
	m.G0 = b + 48
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	goto k
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = n
	h = 34
	goto b
a:
	return
e:
	g = e
	h = c
	goto b
f:
	Fn25407(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto g
h:
	j = 65808
	goto j
}
func Fn24521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, v, c, b, w, x, l, g, h, i, n, o, p, j, q, k int32
	var r, y, z, s, d, A, B, C, D, E, t, F, f, G, H, I int32
	var e, J, K, L, N int32
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < u {
		goto b
	}
	if 0 <= l2 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	return
b:
	return
c:
	if l2 == 1 {
		goto i
	}
	c = l2
j:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if w == c {
		goto k
	}
l:
	r = l0 + 8
	if c != 1 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y != -1 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if b == s {
		goto b
	}
	d = Fn24305(m, r)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d == 0 {
		goto m
	}
	Fn24282(m, d, s, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = Fn24299(m, C, d, d+56)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = D
	return
f:
	if l1 != 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	goto g
i:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = base.B2i32(v != 103)
	goto j
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l = c << 2
	g = 0
	if l == g {
		k = g
		goto e
	}
	h = l1
	i = x
	n = l
n:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if o == p {
		goto o
	}
	k = o - p
e:
	if k == 0 {
		goto b
	}
	goto l
o:
	j = 1
	q = n - j
	if q != 0 {
		h = h + j
		i = i + j
		n = q
		goto n
	}
	k = g
	goto e
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E < 2 {
		goto p
	}
	t = Fn25405(m, 824)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if t == 0 {
		goto h
	}
	f = Fn24281(m, t, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn25951(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I + 1
	e = f
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn24285(m, e, J, l1, c, l3)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		N = Fn24299(m, L, e, e+56)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(e)+52)) = N
		goto b
	}
a:
	return
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	return
p:
	e = b
	goto q
}
func Fn24644(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, t, b, d, u, h, v, l, n, i, w, j, e, x, o, p int32
	var y, q, z, k, f, r, A, s, B, C, g int32
	_ = y
	c = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	d = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if d&17 != 0 {
		h = c
		goto b
	}
	if d&2 != 0 {
		h = l0 + 6
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = u
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 0 {
		goto d
	}
	l = d >> 5
e:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	i = base.I32_extend16_s(n)
	if n&17 != 0 {
		j = c
		goto c
	}
	if i&2 != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	j = w
c:
	e = 0
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i < e {
		goto g
	}
	o = i >> 5
h:
	p = 0
	y = Fn26873(m, h+l1<<1, l-l1, j, o, p, b+8, b+4, b+12)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if k < p {
		goto i
	}
	f = k >> 5
j:
	if q != f {
		goto k
	}
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = C
a:
	m.G0 = b + 16
	return g
d:
	l = v
	goto e
f:
	j = l2 + 6
	goto c
g:
	o = x
	goto h
i:
	f = z
	goto j
k:
	if f == 0 {
		g = e
		goto a
	}
	r = f - 1
	if q != r {
		g = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if k&2 != 0 {
		goto m
	}
	s = A
n:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1+s))))
	if B != 46 {
		g = e
		goto a
	}
	goto l
m:
	s = l2 + 6
	goto n
}
func Fn24692(m *base.Module) int32 {
	a := m.M
	var j, k, b, l, n, o, e, p, q, r, s, t, u, v, w, x int32
	var y, z, f, g, A, B, c, C, D, d, E, F, h, G int32
	var i int64
	_, _ = t, y
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[207]))
	if b != 0 {
		goto c
	}
d:
	e = 0
	*(*int32)(unsafe.Add(a, _consts[208])) = e
	*(*int32)(unsafe.Add(a, _consts[207])) = e
	p = int32(*(*uint8)(unsafe.Add(a, _consts[209])))
	if p != 0 {
		goto e
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, _consts[211])) = i
	*(*int64)(unsafe.Add(a, _consts[212])) = i
	g = 0
	*(*int32)(unsafe.Add(a, _consts[213])) = g
	*(*int32)(unsafe.Add(a, _consts[214])) = g
	A = *(*int32)(unsafe.Add(a, _consts[215]))
	Fn25407(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = 0
	*(*int32)(unsafe.Add(a, _consts[216])) = c
	*(*int32)(unsafe.Add(a, _consts[215])) = c
	*(*int32)(unsafe.Add(a, _consts[217])) = c
	C = *(*int32)(unsafe.Add(a, _consts[218]))
	Fn25407(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, _consts[219])) = d
	*(*int32)(unsafe.Add(a, _consts[218])) = d
	*(*int32)(unsafe.Add(a, _consts[220])) = d
	E = *(*int32)(unsafe.Add(a, _consts[221]))
	Fn25407(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, _consts[222])) = h
	*(*int32)(unsafe.Add(a, _consts[221])) = h
	G = m.G0
	m.G0 = G + 32
	return 1
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.T0[n].(func(*base.Module, int32))(m, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto d
	}
a:
	return 0
e:
	q = 25704636
	r = *(*int32)(unsafe.Add(a, _consts[210]))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 25704500
	w = *(*int32)(unsafe.Add(a, _consts[223]))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, _consts[224])) = f
	*(*uint8)(unsafe.Add(a, _consts[209])) = uint8(f)
	goto f
}
func Fn24730(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, q, r, s, t, u, v, w, x, y, z, A, B, b, d int32
	var C, h, i, c, e, f, D, E, F, g, j, G, k, l, H, I int32
	var n int32
	o = Fn24732(m, l0+188, 1, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+808)) = o
	q = Fn24732(m, l0+252, 2, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+812)) = q
	s = Fn24732(m, l0+316, 1, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+816)) = s
	u = Fn24732(m, l0+380, 2, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+820)) = u
	w = Fn24732(m, l0+444, 0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+824)) = w
	y = Fn24732(m, l0+508, 0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+828)) = y
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < A {
		goto b
	}
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+832)) = uint8(B)
	b = 0
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0+808+b<<2)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if C <= 0 {
		goto e
	}
	i = 0
	c = i
	e = i
f:
	f = 0
	if c < f {
		g = f
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if D <= c {
		g = f
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E+c<<2)))
	g = F
d:
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if j != 0 {
		goto g
	}
	if e != 0 {
		goto h
	}
	k = 0
i:
	l = c + 1
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l < H {
		c = l
		e = k
		goto f
	}
h:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+832)))
	if I != 0 {
		goto b
	}
	n = b + 1
	if n != 6 {
		b = n
		goto c
	}
b:
	return
a:
	return
e:
	h = b + 1
	if h == 6 {
		goto b
	}
	b = h
	goto c
g:
	if e == 0 {
		k = base.B2i32(j == 1)
		goto i
	}
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+832)) = uint8(G)
	return
}
func Fn24745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var u, b, v, w, h, d, x, y, z, A, e, i, B, f, C, D int32
	var E, g, F, G, H, j, k, I, J, K, L, c, N, O, l, P int32
	var n, o, Q, R, S, p, T, q, r, U, V int32
	var W, X, s, Y int64
	var Z, t float64
	_, _, _ = x, Q, U
	u = m.G0
	b = u - 336
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < v {
		goto b
	}
	w = m.G0
	h = 16
	d = w - h
	m.G0 = d
	x = Fn27704(m, d)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(d)))
	X = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + h
	s = 1000
	Y = base.I64_div_s(X, s)
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if y != 6 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if A == 6 {
		goto d
	}
	e = 0
e:
	if e == 0 {
		goto b
	}
	i = Fn12103(m, e, 24307492, 23938628, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if i == 0 {
		goto f
	}
	t = base.F64_convert_i64_s(W*s + Y)
	g = i
g:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	m.T0[G].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, g, t, 0, b+332, b+328, l4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = b - -64
	k = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	if j == k {
		goto h
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+328))
	L = *(*int32)(unsafe.Add(a, uint32(b)+332))
	c = Fn24741(m, l0, K+L, 0, b, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < O {
		goto c
	}
	l = 0
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if n < l {
		goto j
	}
	o = n >> 5
k:
	Q = Fn26686(m, l2, c, l, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if S != 17 {
		goto c
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = p
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if q < p {
		goto l
	}
	r = q >> 5
m:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = r
c:
	U = Fn26647(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	m.G0 = b + 336
	return l2
d:
	e = z
	goto e
a:
	return 0
f:
	f = Fn12103(m, e, 24307492, 23882972, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+136))
	Z = Fn22818(m, f, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	t = Z
	g = D
	goto g
h:
	I = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(I)
	goto i
j:
	o = P
	goto k
l:
	r = T
	goto m
}
func Fn24993(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var c, J, K, L, N, O int32
	_ = N
	d = m.G0
	b = d - 16
	m.G0 = b
	switch l1 - 3 {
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
	default:
	case 8:
		goto i
	case 16:
		goto j
	}
	if l0 == 0 {
		goto b
	}
	c = Fn12103(m, l0, 23915624, 23892336, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+148))
	N = m.T0[L].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, l1, l2, b+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+140))
	m.T0[H].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+120))
	m.T0[B].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+116))
	m.T0[E].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+120))
	m.T0[y].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+116))
	m.T0[v].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+112))
	m.T0[p].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+108))
	m.T0[s].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+112))
	m.T0[l].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+108))
	m.T0[i].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+96))
	m.T0[f].(func(*base.Module, int32, int32))(m, l0, base.B2i32(l2 != 0))
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto b
	}
a:
	return
}
func Fn25183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, b, r, c, s, t, u, f, v, w, x, y, g, z, A, d int32
	var B, h, C, i, j, D, E, F, G, k, H, I, l, J, K, L int32
	var e, N, n, O, o, p, P, Q, R, S, T, U int32
	_, _, _, _, _, _ = x, D, F, P, R, T
	q = m.G0
	b = q - 80
	m.G0 = b
	r = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24307284
	c = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if c&1 != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c < 0 {
		goto d
	}
	f = c >> 5
e:
	if f == 0 {
		goto b
	}
	v = c & 30
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(v)
b:
	w = 38
	*(*uint16)(unsafe.Add(a, uint32(b)+78)) = uint16(w)
	x = Fn26628(m, l1, b+78, 0, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+52))
	d = m.T0[A].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = 0
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if i < h {
		goto f
	}
	j = i >> 5
g:
	D = Fn26686(m, l1, d, h, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn26628(m, l1, 23944200, 0, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23944200
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+20))
	l = m.T0[I].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	e = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, l, b+12, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = 0
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if o < n {
		goto h
	}
	p = o >> 5
i:
	P = Fn26686(m, l1, e, n, p)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn26628(m, l1, 23944206, 0, 2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23944206
	T = Fn26647(m, b+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.G0 = b + 80
	return l1
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if s&1 != 0 {
		goto j
	}
k:
	goto b
j:
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(t)
	goto k
d:
	f = u
	goto e
a:
	return 0
f:
	j = C
	goto g
h:
	p = O
	goto i
}
func Fn25218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var f, a, c, g, h, i, j, k, l, d, e, n, o, p, q, r int32
	var s, t, u, v, w, x, y int32
	_, _, _, _ = r, t, v, x
	f = m.G0
	a = f - 272
	m.G0 = a
	c = Fn25405(m, 84)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 24307284
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = 0
	h = 2
	*(*uint16)(unsafe.Add(b, uint32(c)+8)) = uint16(h)
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = l1
	*(*int32)(unsafe.Add(b, uint32(c))) = 3
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+52))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 2
	*(*uint16)(unsafe.Add(b, uint32(a)+212)) = uint16(d)
	e = 24307284
	*(*int32)(unsafe.Add(b, uint32(a)+208)) = e
	*(*uint16)(unsafe.Add(b, uint32(a)+148)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(a)+144)) = e
	*(*uint16)(unsafe.Add(b, uint32(a)+84)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = e
	Fn25096(m, k, a+208, a+144, a+80, a+79)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 2
	*(*uint16)(unsafe.Add(b, uint32(a)+16)) = uint16(o)
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 24307284
	Fn25097(m, a+208, a+144, a+80, a+12)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn25219(m, l0, a+12, a+208, a+144, a+80, c, l2)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn26647(m, a+12)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn26647(m, a+80)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn26647(m, a+144)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn26647(m, a+208)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	m.G0 = a + 272
	return
a:
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 7
	goto c
}
func Fn25605(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aa, e, s, t, ab, j, u, v, ac, w, ad, x, b, y, c, k int32
	var f, ae, z, A, af, B, g, C, D, l, E, F, G, H, n, I int32
	var J, ag, o, p, K, L, N, ah, O, ai, P, d, h, aj, Q, R int32
	var ak, S, i, T, U, q, V, W, X, Y, r, Z, al int32
	aa = m.G0
	e = aa - 16
	m.G0 = e
	if l1 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l2
		if l2 < 16 {
			b = l2
		} else {
			s = 15
			t = l2 - s
			ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			j = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
			if j < 0 {
				u = ab
			} else {
				u = j >> 5
			}
			if uint32(u) <= uint32(t) {
				b = s
			} else {
				v = 14
				ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
				if j&2 != 0 {
					w = l0 + v
				} else {
					w = ac
				}
				ad = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1+w))))
				if ad&64512 == 56320 {
					x = v
				} else {
					x = 15
				}
				b = x
			}
		}
		y = 8
		c = l0 + y
		k = l2 - b
		f = l1 + y
		ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
		z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
		if z&2 != 0 {
			A = l0 + 14
		} else {
			A = ae
		}
		af = *(*int32)(unsafe.Add(a, uint32(c)+8))
		B = base.I32_extend16_s(z)
		if B < 0 {
			g = af
		} else {
			g = B >> 5
		}
		if k < g {
			C = k
		} else {
			C = g
		}
		D = 0
		if D <= k {
			l = C
		} else {
			l = D
		}
		E = A + l<<1
		if f == E {
		} else {
			F = g - l
			if b < F {
				G = b
			} else {
				G = F
			}
			H = 0
			if H <= b {
				n = G
			} else {
				n = H
			}
			if n <= 0 {
			} else {
				I = n << 1
				if I == 0 {
				} else {
					base.MemoryCopy(m, f, E, I)
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
		J = 0
		*(*uint16)(unsafe.Add(a, uint32(f+b<<1))) = uint16(J)
		ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		o = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
		if o < J {
			p = ag
		} else {
			p = o >> 5
		}
		K = p - l2
		if K < 16 {
			d = K
		} else {
			L = l2 + 14
			if uint32(p) <= uint32(L) {
				d = 15
			} else {
				N = 14
				ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
				if o&2 != 0 {
					O = l0 + N
				} else {
					O = ah
				}
				ai = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1+O))))
				if ai&64512 == 55296 {
					P = N
				} else {
					P = 15
				}
				d = P
			}
		}
		h = l1 + 40
		aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
		Q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
		if Q&2 != 0 {
			R = l0 + 14
		} else {
			R = aj
		}
		ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
		S = base.I32_extend16_s(Q)
		if S < 0 {
			i = ak
		} else {
			i = S >> 5
		}
		if l2 < i {
			T = l2
		} else {
			T = i
		}
		U = 0
		if U <= l2 {
			q = T
		} else {
			q = U
		}
		V = R + q<<1
		if h == V {
		} else {
			W = i - q
			if d < W {
				X = d
			} else {
				X = W
			}
			Y = 0
			if Y <= d {
				r = X
			} else {
				r = Y
			}
			if r <= 0 {
			} else {
				Z = r << 1
				if Z == 0 {
				} else {
					base.MemoryCopy(m, h, V, Z)
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
		al = 0
		*(*uint16)(unsafe.Add(a, uint32(h+d<<1))) = uint16(al)
	} else {
	}
	m.G0 = e + 16
	return
}
func Fn25693(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, C, e, k, l, D, d, n, o, b, c, E, F, G, H, I int32
	var f, J, p, K, q, r, h, s, t, L, i, u, v, N, w, O int32
	var x, P, g, Q, j, R, y, z, A, S, T, U, V, W int32
	_ = U
	B = m.G0
	m.G0 = B - 32
	C = m.G0
	if C < 0 {
		goto c
	}
	e = l1
d:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if l&1 != 0 {
		goto e
	}
	d = k
	n = 4
f:
	o = 1
	b = int32(uint32(d) >> (uint(o) % 32))
	if d&o != 0 {
		goto g
	}
h:
	U = Fn26533(m, l2, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if 0 <= base.I32_extend16_s(l) {
		e = e + n
		goto d
	}
	W = m.G0
	m.G0 = W + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	d = D | k&63<<16
	n = 6
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(d) <= 131071 {
		goto i
	}
	if uint32(d) <= 2228223 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = P - 1
a:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(E+g<<1))))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(j) < uint32(y) {
		goto k
	}
	z = R + (j - y)
l:
	A = Q + z&65534
	S = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	Fn25693(m, l0, A+S&31<<1+2, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto h
i:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F+int32(uint32(d)>>6)&65534))))
	g = G + b&63
	goto a
j:
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if H <= b {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if J != 0 {
		goto n
	}
	p = 2040
o:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(f+b>>14<<1+p))))
	q = int32(*(*int16)(unsafe.Add(a, uint32(f+int32(uint32(b)>>8)&62+K<<1))))
	r = q & 65535
	h = int32(uint32(b) >> 4)
	s = h & 31
	if 0 <= q {
		goto p
	}
	i = 1
	u = 2
	v = f + r&32767<<(uint(i)%32) + h&24<<(uint(i)%32) + int32(uint32(s)>>(uint(u)%32))&6
	N = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	w = h & 7 << (uint(i) % 32)
	O = int32(*(*uint16)(unsafe.Add(a, uint32(v+w)+2)))
	x = N<<(uint(w+u)%32)&196608 | O
q:
	g = x + b&15
	goto a
m:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = I - 2
	goto a
n:
	p = 128
	goto o
p:
	t = 1
	L = int32(*(*uint16)(unsafe.Add(a, uint32(f+s<<(uint(t)%32)+r<<(uint(t)%32)))))
	x = L
	goto q
k:
	z = j
	goto l
b:
	return
}
func Fn25776(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, i, j, k, l, n, g, o, p, e, q, r, s, t, u, v int32
	var c, w, x, y, h, b, z, f, A, B, C, D, E, F, G, H int32
	d = 0
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < d {
		goto f
	}
	if l1 != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
d:
	Fn26494(m, 25706248)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n != 0 {
		goto b
	}
	g = Fn25405(m, 24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g == 0 {
		goto g
	}
	e = Fn26855(m, g, 15796, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r <= 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.T0[t].(func(*base.Module, int32))(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = *(*int32)(unsafe.Add(a, _consts[225]))
	Fn27779(m, v)
	a = m.M
	c = Fn25405(m, 8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c != 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < y {
		b = l1
		goto c
	}
	h = l1
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	b = h
c:
	Fn26494(m, 25706312)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if A != 0 {
		goto k
	}
	Fn27004(m, f, c, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
l:
	D = *(*int32)(unsafe.Add(a, _consts[226]))
	Fn27779(m, D)
	a = m.M
	if b != 0 {
		goto m
	}
e:
	H = m.G0
	m.G0 = H + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = 24038668
	if l1 != 0 {
		b = d
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if x <= 0 {
		h = d
		goto j
	}
	b = d
	goto c
k:
	Fn27005(m, f, c, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto l
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.T0[F].(func(*base.Module, int32))(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn25834(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, e, p, f, c, g, q, r, s, t, d int32
	var h, i, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R int32
	_, _, _, _, _, _, _, _, _, _, _ = u, w, y, A, C, E, G, I, K, N, P
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24039224
	b = *(*int32)(unsafe.Add(a, uint32(l0)+720))
	if b != 0 {
		goto c
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	if e != 0 {
		goto e
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	if 0 < f {
		goto g
	}
h:
	u = Fn26540(m, l0+2096)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn26540(m, l0+1944)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn26540(m, l0+1792)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn26540(m, l0+1640)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn26540(m, l0+1488)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn26540(m, l0+1336)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn26540(m, l0+1184)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn26540(m, l0+1032)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn26540(m, l0+880)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn26540(m, l0+728)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn26647(m, l0+40)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = m.G0
	m.G0 = R + 32
	return l0
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.T0[n].(func(*base.Module, int32))(m, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto d
	}
a:
	return 0
e:
	Fn26371(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+724)) = 0
	goto f
g:
	c = f
i:
	g = *(*int32)(unsafe.Add(a, uint32(l0+312+c<<2)))
	if g != 0 {
		goto j
	}
	d = c
k:
	h = 1
	i = d - h
	*(*int32)(unsafe.Add(a, uint32(l0)+712)) = i
	if h < d {
		c = i
		goto i
	}
	goto h
j:
	q = Fn25826(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn24872(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	d = t
	goto k
}
func Fn26065(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, f, y, z, T, aG, A, B, U, C, b, V, aH, r, aI int32
	var aJ, aK, D, E, F, W, i, o, X, Y, Z, c, aL, aa, s, ab int32
	var aM, aN, aO, G, H, ac, ad, ae, af, aP, ag, j, ah, aQ, ai, aj int32
	var ak, t, u, k, aR, I, J, al, K, d, am, aS, v, aT, aU, aV int32
	var L, N, O, an, l, p, ao, ap, aq, e, aW, ar, w, as, aX, aY int32
	var aZ, P, Q, at, au, av, aw, a0, ax, n, ay, a1, az, aA, aB, x int32
	var R, S, a2, aC, aD, aE, aF, q int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto o
	}
	h = g + 2
	f = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= y {
		goto p
	}
	if uint32(f) < 48 {
		goto q
	}
	if uint32(f) < 64 {
		goto r
	}
	if base.I32_extend16_s(f) < 0 {
		goto b
	}
	u = f & 63
	if uint32(f) < 16448 {
		k = h
		goto g
	}
	if 32704 <= uint32(f) {
		goto s
	}
	k = g + 4
g:
	if 47 < uint32(u) {
		R = k
		S = u
		goto h
	}
	if u != 0 {
		goto t
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	I = aR
	J = k + 2
u:
	al = I + 1
	if 5 <= I {
		goto v
	}
	ao = al
	ap = J
w:
	aq = ao + 1
	e = ap
x:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if aW == l1 {
		goto y
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	ax = a0 & 32767
	if uint32(ax) < 16384 {
		n = e + 4
		goto i
	}
	if ax != 32767 {
		n = e + 6
		goto i
	}
	n = e + 8
i:
	ay = aq - 1
	if 2 < ay {
		aq = ay
		e = n
		goto x
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if a1 == l1 {
		goto z
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = aA
A:
	x = aB
c:
	return x
o:
	return 0
a:
	return q
b:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aF
	q = aF
	goto a
p:
	if l1 != f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y - z
	if y != 0 {
		q = z
		goto a
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(T) < 64 {
		q = z
		goto a
	}
	return int32(uint32(T)>>15) ^ 3
q:
	if f != 0 {
		goto B
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	A = aG
	B = g + 4
C:
	U = A + 1
	if 5 <= A {
		goto D
	}
	X = U
	Y = B
E:
	Z = X + 1
	c = Y
F:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if aL == l1 {
		goto G
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	ag = aP & 32767
	if uint32(ag) < 16384 {
		j = c + 4
		goto j
	}
	if ag != 32767 {
		j = c + 6
		goto j
	}
	j = c + 8
j:
	ah = Z - 1
	if 2 < ah {
		Z = ah
		c = j
		goto F
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if aQ == l1 {
		goto H
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = aj
I:
	t = ak
d:
	return t
B:
	A = f
	B = h
	goto C
D:
	C = U
	b = B
J:
	V = int32(uint32(C) >> 1)
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if l1 < aH {
		goto K
	}
	F = C - V
	W = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if uint32(W) < 64512 {
		goto L
	}
	if W == 65535 {
		goto M
	}
	i = F
	o = b + 6
e:
	if 5 < i {
		C = i
		b = o
		goto J
	}
	X = i
	Y = o
	goto E
K:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if uint32(r) < 64512 {
		D = r
		E = b + 4
		goto k
	}
	if r == 65535 {
		goto N
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	D = aK | r<<16 + 67108864
	E = b + 6
k:
	i = V
	o = E + D<<1
	goto e
N:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	D = aI | aJ<<16
	E = b + 8
	goto k
L:
	i = F
	o = b + 4
	goto e
M:
	i = F
	o = b + 8
	goto e
G:
	aa = c + 2
	s = int32(*(*int16)(unsafe.Add(a, uint32(aa))))
	if s < 0 {
		goto O
	}
	ab = s & 65535
	if uint32(s) < 16384 {
		G = ab
		H = c + 4
		goto l
	}
	if s != 32767 {
		goto P
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	G = aN | aO<<16
	H = c + 8
l:
	ac = 1
	ad = H + G<<(uint(ac)%32)
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if 64 <= uint32(ae) {
		goto Q
	}
	af = ac
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ad
	t = af
	goto d
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa
	t = 2
	goto d
P:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	G = aM | ab<<16 - 1073741824
	H = c + 6
	goto l
Q:
	af = int32(uint32(ae)>>15) ^ 3
	goto R
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j + 2
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	if uint32(ai) < 64 {
		ak = 1
		goto I
	}
	t = int32(uint32(ai)>>15) ^ 3
	goto d
h:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if l1 != a2 {
		goto b
	}
	aC = R + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S - 49
	aD = 1
	if S != 48 {
		q = aD
		goto a
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	if uint32(aE) < 64 {
		q = aD
		goto a
	}
	return int32(uint32(aE)>>15) ^ 3
r:
	R = h
	S = f
	goto h
s:
	k = g + 6
	goto g
t:
	I = u
	J = k
	goto u
v:
	K = al
	d = J
S:
	am = int32(uint32(K) >> 1)
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if l1 < aS {
		goto T
	}
	O = K - am
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if uint32(an) < 64512 {
		goto U
	}
	if an == 65535 {
		goto V
	}
	l = O
	p = d + 6
f:
	if 5 < l {
		K = l
		d = p
		goto S
	}
	ao = l
	ap = p
	goto w
T:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if uint32(v) < 64512 {
		L = v
		N = d + 4
		goto m
	}
	if v == 65535 {
		goto W
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	L = aV | v<<16 + 67108864
	N = d + 6
m:
	l = am
	p = N + L<<1
	goto f
W:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	L = aT | aU<<16
	N = d + 8
	goto m
U:
	l = O
	p = d + 4
	goto f
V:
	l = O
	p = d + 8
	goto f
y:
	ar = e + 2
	w = int32(*(*int16)(unsafe.Add(a, uint32(ar))))
	if w < 0 {
		goto X
	}
	as = w & 65535
	if uint32(w) < 16384 {
		P = as
		Q = e + 4
		goto n
	}
	if w != 32767 {
		goto Y
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	P = aY | aZ<<16
	Q = e + 8
n:
	at = 1
	au = Q + P<<(uint(at)%32)
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	if 64 <= uint32(av) {
		goto Z
	}
	aw = at
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = au
	x = aw
	goto c
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ar
	x = 2
	goto c
Y:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	P = aX | as<<16 - 1073741824
	Q = e + 6
	goto n
Z:
	aw = int32(uint32(av)>>15) ^ 3
	goto aa
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n + 2
	az = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	if uint32(az) < 64 {
		aB = 1
		goto A
	}
	x = int32(uint32(az)>>15) ^ 3
	goto c
}
func Fn26078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, n, o, d, y, p, e, z, q, A, c, f, g, B, h, r int32
	var s, t, b, i, j, u, C, v, D, w, x, k int32
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	n = l & 2
	o = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	d = *(*int32)(unsafe.Add(a, uint32(o+l1<<3)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = base.I32_extend16_s(l)
	if p < 0 {
		goto b
	}
	e = p >> 5
c:
	if uint32(d) < uint32(e) {
		goto d
	}
	c = 65535
e:
	f = l3 + 1
	if f < c {
		goto f
	}
	g = f
g:
	if c <= f {
		k = g
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n != 0 {
		goto h
	}
	h = B
i:
	r = 1
	s = 4
	t = *(*int32)(unsafe.Add(a, uint32(o+l2<<3)))
	b = l3 + 2
	i = (t+l3)<<(uint(r)%32) + h + s
	j = h + (l3+d)<<(uint(r)%32) + s
j:
	u = 65535
	if uint32(b+d) < uint32(e) {
		goto k
	}
	v = u
l:
	if uint32(b+t) < uint32(e) {
		goto m
	}
	w = u
n:
	if v&65535 == w&65535 {
		goto o
	}
	k = b - 1
a:
	return k
b:
	e = y
	goto c
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n != 0 {
		goto p
	}
	q = z
q:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1+q))))
	c = A
	goto e
p:
	q = l0 + 14
	goto q
f:
	g = c
	goto g
h:
	h = l0 + 14
	goto i
k:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	v = C
	goto l
m:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	w = D
	goto n
o:
	x = 2
	if c <= b {
		k = g
		goto a
	}
	b = b + 1
	i = i + x
	j = j + x
	goto j
}
func Fn26153(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, p, g, q, r, s, h, i, t, d, u, c, v, w, x, y int32
	var b, j, k, z, A, l, B, n, C, D, E, F, G, o, H, I int32
	var J, K, e int32
	f = 0
	if l1 == f {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < p {
		e = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if q == 0 {
		goto c
	}
	r = Fn26154(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
d:
	return 0
b:
	return e
c:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[227]))
	if i != 0 {
		goto e
	}
f:
	c = Fn26154(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		e = h
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < w {
		e = h
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if x != 0 {
		goto g
	}
	y = m.G0
	b = y - 16
	m.G0 = b
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = *(*int32)(unsafe.Add(a, _consts[227]))
	if k == j {
		goto h
	}
	o = k
i:
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn26378(m, o, I+4, c, b+12)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
j:
	m.G0 = b + 16
	return c
a:
	return 0
k:
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K + 1
	e = d
	goto b
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = Fn26376(m, i, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d != 0 {
		goto k
	}
	goto f
g:
	return c
h:
	z = Fn26186(m, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = 0
	B = int32(*(*uint16)(unsafe.Add(a, _consts[228])))
	if z != 0 {
		goto l
	}
	n = l
m:
	C = Fn26368(m, 15808, 15809, l, n&65535<<1, b+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[227])) = C
	Fn26125(m, 21, 17882)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < F {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, _consts[227]))
	o = G
	goto i
l:
	n = B
	goto m
}
func Fn26177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b, c, d int32
	if 2 < l5 {
		goto b
	}
	if l5 != 0 {
		goto d
	}
	if l4 <= 8202 {
		goto e
	}
	switch l4 - 8203 {
	case 0, 1, 2, 3, 4, 31, 32, 33, 34, 35:
		goto a
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30:
		goto c
	default:
	}
	if l4 == 12644 {
		goto a
	}
c:
	b = l4 & -16
	if b == 8288 {
		goto a
	}
	if b == 65024 {
		goto a
	}
	if l4 == 65279 {
		goto a
	}
	if l4 == 65440 {
		goto a
	}
	if l4&-4096 == 917504 {
		goto a
	}
	if uint32(l4-119155) < 8 {
		goto a
	}
	if uint32(l4-65520) < 9 {
		goto a
	}
	if l4&-4 != 113824 {
		goto d
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 0
	return
b:
	return
d:
	if l0 != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 0
	Fn26165(m, l1, l6)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto h
	}
	goto b
e:
	if l4 <= 6067 {
		goto i
	}
	if uint32(l4-6155) < 5 {
		goto a
	}
	if 2 <= uint32(l4-6068) {
		goto c
	}
	goto a
i:
	if l4 <= 4446 {
		goto j
	}
	if 2 <= uint32(l4-4447) {
		goto c
	}
	goto a
j:
	if l4 == 173 {
		goto a
	}
	if l4 == 847 {
		goto a
	}
	if l4 != 1564 {
		goto c
	}
	goto a
f:
	if l5 != 0 {
		goto b
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c != 105 {
		goto b
	}
	goto g
h:
	return
}
func Fn26304(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, c, b, q, r, s, g, h, e, d, i, t, u int32
	var j, f, k, l, n, o int64
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p == 0 {
		goto c
	}
d:
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b = Fn25405(m, 84)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	if b != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
g:
	t = 255
	*(*uint8)(unsafe.Add(a, uint32(l0)+61)) = uint8(t)
	u = 65533
	*(*uint16)(unsafe.Add(a, uint32(l0)+108)) = uint16(u)
	goto d
e:
	return
f:
	if c == 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if r != 106 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if s != 97 {
		goto a
	}
	j = 433760635709555203
	g = 1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if h == 0 {
		e = g
		f = j
		goto b
	}
	if h == 95 {
		e = g
		f = j
		goto b
	}
a:
	e = 0
	f = 73751958669950983
b:
	*(*uint8)(unsafe.Add(a, uint32(b)+74)) = uint8(e)
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+65)) = d
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(i)
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(d)
	k = *(*int64)(unsafe.Add(a, _consts[229]))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	l = *(*int64)(unsafe.Add(a, _consts[230]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int64)(unsafe.Add(a, _consts[231]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, _consts[232]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d
	goto g
}
func Fn27383(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, n, w, o, x, y, p, z, f, A, B, q, c, g, h int32
	var r, C, s, D, E, F, i, G, H, t, d, j, k, u, I, J int32
	var K, L, l, N, O, v int32
	b = l1
	e = 0
	for {
		n = l0 + e
		w = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		o = b + 1
		x = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
		y = w | x<<8&3840
		*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(y)
		p = 2
		z = int32(*(*uint8)(unsafe.Add(a, uint32(b+p))))
		f = 4
		A = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
		B = z<<(uint(f)%32) | int32(uint32(A)>>(uint(f)%32))
		*(*uint16)(unsafe.Add(a, uint32(n+p))) = uint16(B)
		q = e + f
		if q != 512 {
			b = b + 3
			e = q
			continue
		}
		break
		break
	}
	c = l0 + 514
	g = 0
	for {
		h = l1 + g
		r = h + 385
		C = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
		s = 384
		D = int32(*(*uint8)(unsafe.Add(a, uint32(h+s))))
		E = C<<8&3840 | D
		*(*uint16)(unsafe.Add(a, uint32(c-2))) = uint16(E)
		F = int32(*(*uint8)(unsafe.Add(a, uint32(h+386))))
		i = 4
		G = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
		H = F<<(uint(i)%32) | int32(uint32(G)>>(uint(i)%32))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(H)
		t = g + 3
		if t != s {
			c = c + i
			g = t
			continue
		}
		break
		break
	}
	d = l0 + 1026
	j = 0
	for {
		k = l1 + j
		u = k + 769
		I = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
		J = int32(*(*uint8)(unsafe.Add(a, uint32(k+768))))
		K = I<<8&3840 | J
		*(*uint16)(unsafe.Add(a, uint32(d-2))) = uint16(K)
		L = int32(*(*uint8)(unsafe.Add(a, uint32(k+770))))
		l = 4
		N = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
		O = L<<(uint(l)%32) | int32(uint32(N)>>(uint(l)%32))
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(O)
		v = j + 3
		if v != 384 {
			d = d + l
			j = v
			continue
		}
		break
		break
	}
	return
}
func Fn27620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, p, b, f, g, q, r, h, i, s, j, k, t, l, u int32
	var v, e, n, w, x, y, z, A, B, o int32
	if l1 == 0 {
		goto c
	}
	if 4294967293 < uint32(l2) {
		goto b
	}
	if l2&65535 == 8 {
		goto b
	}
	d = l0 + 8
	if d != 0 {
		goto d
	}
e:
	return 0
c:
	c = l0 + 8
	if c != 0 {
		goto f
	}
g:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 18
	goto g
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = Fn27977(m, 8240)
	a = m.M
	if b != 0 {
		goto h
	}
i:
	e = l0 + 8
	if e != 0 {
		goto j
	}
k:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 16
	goto e
l:
	n = Fn27640(m, l0, l1, 18406, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if n != 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	m.T0[z].(func(*base.Module, int32))(m, x)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn27978(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	Fn27978(m, b)
	a = m.M
	o = 0
n:
	return o
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	if l3 != 0 {
		goto o
	}
	f = 25525036
p:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(g)
	q = base.B2i32(4294967293 < uint32(l2))
	r = l3 & q
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(r)
	h = 1
	i = l3 & h
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(i)
	s = int32(uint32(p)>>2) & h
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(s)
	if 4294967293 < uint32(l2) {
		goto q
	}
	j = l2
r:
	if i != 0 {
		goto s
	}
	k = 25525036
t:
	t = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, j&65535, l4, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = l
	if l != 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn27978(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	Fn27978(m, b)
	a = m.M
	goto i
o:
	f = 25524996
	goto p
q:
	j = 8
	goto r
s:
	k = 25524996
	goto t
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 14
	goto k
m:
	o = n
	goto n
}
func Fn27810(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, G, g, t, b, u, d, v, c, w, h, i, x, e, j, f int32
	var k, y, z, A, B, H, I, l, J, n, K, C, L, o, p, D int32
	var E, q, N, F, r int32
	s = 24459584
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if G != 0 {
		goto e
	}
	g = s
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	b = s
	u = 117
g:
	if t == 0 {
		z = b
		goto a
	}
	d = t
	v = u
	c = g
	w = b
b:
	h = d | 32
	if 244 < uint32((d-59)&255) {
		e = c
		j = h
		goto c
	}
	if 228 < uint32((h-124)&255) {
		e = c
		j = h
		goto c
	}
	i = c + 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x != 0 {
		d = x
		c = i
		goto b
	}
	e = i
	j = 32
c:
	if j&255 != v {
		goto d
	}
	f = w + 1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if k == 0 {
		z = f
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if y != 0 {
		d = k
		v = y
		c = e + 1
		w = f
		goto b
	}
	A = k
	B = f
h:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if A != H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if I != 0 {
		goto i
	}
	C = b
j:
	return C - 24459583
e:
	g = l0
	goto f
k:
	return -1
d:
	L = Fn27955(m, b)
	a = m.M
	o = L + b
	p = o + 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if D == 0 {
		goto l
	}
	F = p
	r = D
m:
	if r != 0 {
		b = F
		u = r
		goto g
	}
	goto k
a:
	A = 0
	B = z
	goto h
i:
	l = b
n:
	J = Fn27955(m, l)
	a = m.M
	n = J + l + 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if K != 0 {
		l = n
		goto n
	}
	C = n
	goto j
l:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if 128 < uint32(E) {
		goto o
	}
	q = p + E*-5 + 322
p:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	F = q
	r = N
	goto m
o:
	q = o + 3
	goto p
}
