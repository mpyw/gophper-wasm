//go:build !arm64 && !amd64

package p165

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p164"
	"math"
	"unsafe"
)

func Fn149(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, n, D, i, E, o, F, G, t, H, I, p, g, h, c, u int32
	var b, J, j, K, v, L, q, r, w, x, y, k, z, l, A, N int32
	var B, C, O, P, Q, d, e, f, R, S, T int32
	_ = S
	s = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(n) {
		goto e
	}
	if n == 0 {
		goto f
	}
	o = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 6 {
		goto g
	}
	t = Fn9547(m, o, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if t != 0 {
		p = t
		goto d
	}
	Fn9530(m, 9, 1, 0, 4, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
e:
	Fn9529(m, 0, 2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = 0
	Fn9530(m, 1, i, i, i, i)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		return
	}
a:
	return
b:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = Fn143(m, R-8, e, f, 0, d, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return
f:
	d = 0
	e = s
	f = s
	goto b
d:
	g = p + 16
	h = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if n != 2 {
		goto h
	}
	c = l0 - -64
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if u == 8 {
		goto i
	}
	B = u
j:
	if B&255 == 1 {
		d = 0
		e = g
		f = h
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if C == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Fn9530(m, 4, 2, P+16, 0, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
g:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	p = G
	goto d
h:
	d = 0
	e = g
	f = h
	goto b
i:
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	if b == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if b == j {
		goto m
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if K&1 != 0 {
		goto n
	}
	y = j
o:
	k = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = base.B2i32(k == b)
	if k == b {
		l = z
		goto c
	}
	if k != 0 {
		y = k
		goto o
	}
	l = z
c:
	A = l
p:
	if A != 0 {
		goto q
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	B = N
	goto j
l:
	d = c
	e = g
	f = h
	goto b
m:
	d = c
	e = g
	f = h
	goto b
n:
	v = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if v == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+288))
	q = L
	r = v - 1
s:
	w = *(*int32)(unsafe.Add(a, uint32(q)))
	x = base.B2i32(w == b)
	if w == b {
		l = x
		goto c
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto s
	}
	l = x
	goto c
r:
	A = 0
	goto p
q:
	d = c
	e = g
	f = h
	goto b
k:
	Fn9530(m, 9, 2, 0, 19, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
}
func Fn192(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, t, b, u, k, v, d, w, x, l, y, z, e, A, B, n int32
	var C, D, f, E, F, o, G, H, g, h, p, q, r, s, I, J int32
	var i, K, c, L, N, O int32
	var P, Q, R int64
	j = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 3 {
		goto e
	}
	d = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 4 {
		goto f
	}
	l = 1
	y = Fn9553(m, d, b+12, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		g = d
		h = l
		goto b
	}
g:
	e = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A == 4 {
		goto h
	}
	n = 2
	C = Fn9553(m, e, b+8, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		g = e
		h = n
		goto b
	}
i:
	f = l0 + 80
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if E == 4 {
		goto j
	}
	o = 3
	G = Fn9553(m, f, b+4, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto c
	}
	g = f
	h = o
b:
	p = g
	q = h
	r = 9
k:
	s = 0
	Fn9530(m, r, q, s, s, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
l:
	m.G0 = b + 16
	return
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = Fn88(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(i-8)))
	if c == 0 {
		goto m
	}
	P = int64(*(*int32)(unsafe.Add(a, uint32(b)+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = P
	Q = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q
	R = int64(*(*int32)(unsafe.Add(a, uint32(b)+12)))
	*(*int64)(unsafe.Add(a, uint32(c))) = R
	Fn343(m, c, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto l
e:
	k = 3
	Fn9529(m, k, k)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		p = j
		q = j
		r = 1
		goto k
	}
a:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	goto g
h:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	goto i
j:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	goto c
m:
	L = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Fn151(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn212(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, n, d, o, p, q, c, r, s, t, u, e int32
	var f, v, w, x, y, g, z, A, B, C, h, D int32
	var E, F int64
	i = m.G0
	b = i - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if k == 8 {
		goto c
	}
	d = 0
d:
	o = Fn9566(m, j, d, 9067960, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == -1 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c-24))))
	if r == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c-20)))
	switch x - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
a:
	m.G0 = b + 32
	return
c:
	d = l0 + 16
	goto d
b:
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn151(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
f:
	v = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn151(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
h:
	C = *(*int32)(unsafe.Add(a, uint32(c-16)))
	h = 4
	D = *(*int32)(unsafe.Add(a, uint32(c-h)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = C + D*3600
	goto a
g:
	F = *(*int64)(unsafe.Add(a, uint32(c-16)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(F)
	goto a
i:
	E = *(*int64)(unsafe.Add(a, uint32(f)+176))
	y = *(*int32)(unsafe.Add(a, uint32(c-16)))
	g = Fn315(m, E, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	Fn333(m, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn225(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, x, b, g, h, y, d, z, A, i, j, B, e, C, f, D int32
	var E, k, F, G, l, n, o, p, q, r, s, H, t, I, u, J int32
	var K, v, w, L, N, O, P, Q, R int32
	c = 0
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g-3) <= 4294967293 {
		goto e
	}
	d = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto f
	}
	i = 1
	j = Fn9547(m, d, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if j != 0 {
		e = j
		goto d
	}
	l = d
	n = i
	o = 4
g:
	p = 9
	q = o
	r = l
	s = n
h:
	Fn9530(m, p, s, 0, q, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	if t != 0 {
		goto i
	}
	u = I
j:
	J = Fn9574(m, l1, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(v-24))) = 0
	w = v - 32
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	N = Fn226(m, w, L, e+16, C, b+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn227(m, w, P, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
e:
	h = 1
	Fn9529(m, h, 2)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		p = h
		q = 0
		r = c
		s = c
		goto h
	}
a:
	return
d:
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g == 1 {
		goto c
	}
	f = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 4 {
		goto k
	}
	k = 2
	F = Fn9553(m, f, b+8, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto c
	}
	l = f
	n = k
	o = 0
	goto g
f:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	e = A
	goto d
k:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	goto c
i:
	u = t
	goto j
}
func Fn227(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, c, p, q, r, s, f, t, g, u, e, h, i, j int32
	var d, v, w, x, y, k, z, l, A, B int32
	_, _ = r, x
	n = m.G0
	b = n - 32
	m.G0 = b
	if 2147483656 < uint32(l2-2147483640) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o != 0 {
		goto c
	}
	c = Fn10026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2147483640
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = Fn10008(m, q, 0, 8957797, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f&64 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	g = t - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto a
	}
	if f&128 != 0 {
		goto d
	}
	Fn9443(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	return
c:
	e = 1
	h = int32(uint32(l1)>>(uint(e)%32)) & e
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(h)
	i = (l1 ^ -1) & e
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(i)
	j = l2 + h + i
	if 2147483640 <= j {
		goto e
	}
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	goto a
b:
	return
d:
	Fn28045(m, c)
	a = m.M
	goto a
e:
	d = Fn10026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2147483640
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	x = Fn10008(m, w, 0, 9231947, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k&64 != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	if k&128 != 0 {
		goto f
	}
	Fn9443(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
f:
	Fn28045(m, d)
	a = m.M
	goto a
}
func Fn248(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	var k, l, n, o, p, q, r, s int64
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch d - 3 {
	case 0:
		goto b
	default:
		b = c
	case 2:
		goto c
	case 4:
		goto d
	case 5:
		goto e
	case 8:
		goto f
	case 13:
		goto g
	case 15:
		goto h
	}
a:
	return b
g:
	r = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int64)(unsafe.Add(a, uint32(l0+24)))
	b = base.B2i32(r^6874010861743337065|(s^7310575178854198885) == 0)
	goto a
h:
	o = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int64)(unsafe.Add(a, uint32(l0+24)))
	q = int64(*(*uint16)(unsafe.Add(a, uint32(l0+32))))
	return base.B2i32(o^6874010861743337065|(p^7017839073089909875)|(q^25972) == 0)
f:
	l = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int64)(unsafe.Add(a, uint32(l0+19)))
	if l^7954890152741135730|(n^8315161612809040501) != 0 {
		b = c
		goto a
	}
	return 1
e:
	k = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if k != 7809653462537629289 {
		b = c
		goto a
	}
	return 1
b:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	if i^28261|(j^100) != 0 {
		b = c
		goto a
	}
	return 1
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0+19)))
	if g^1920103779|(h^1953391986) != 0 {
		b = c
		goto a
	}
	return 1
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if e^1918989427|(f^116) != 0 {
		b = c
		goto a
	}
	return 1
}
func Fn264(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, j, k, u, d, v, l, w, x, y, e, n, z, o, f int32
	var A, p, B, C, D, c, E, q, g, h, i, r, F, G, s, H int32
	t = m.G0
	b = t - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j-3) <= 4294967293 {
		goto e
	}
	d = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 4 {
		goto f
	}
	w = Fn9553(m, d, b+12, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		o = 9
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = y
h:
	if 0 <= e {
		goto i
	}
	n = 1
	Fn9538(m, n, 9212670, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = n
g:
	g = d
	h = o
	i = 1
b:
	r = 0
	Fn9530(m, h, i, r, r, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
d:
	Fn265(m, l1, e, s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
j:
	if uint32(c) < 1000000000 {
		s = c
		goto d
	}
	Fn9538(m, 2, 9210797, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
e:
	k = 1
	Fn9529(m, k, 2)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		g = 0
		h = k
		i = 0
		goto b
	}
a:
	return
i:
	if j == 1 {
		goto k
	}
	f = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A == 4 {
		goto l
	}
	B = Fn9553(m, f, b+8, 2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		q = 9
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = D
n:
	if 0 <= c {
		goto j
	}
	Fn9538(m, 2, 9212670, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = 1
m:
	g = f
	h = q
	i = 2
	goto b
f:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	e = l
	goto h
k:
	s = 0
	goto d
l:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	c = p
	goto n
}
func Fn345(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var c, g, h, z, A, B int32
	var d, i, j, k, l, n, e, o, p, q, b, C, D, r, E, f int64
	var F, G, s, t, u, v, w, x, y, H int64
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c
	d = 86400
	i = base.I64_div_s(l1, d)
	j = l1 - i*d
	k = j >> 63
	l = k&d + j
	g = base.I32_wrap_i64(l)
	h = 60
	z = base.I32_rem_u_s(g, h)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(z)
	A = base.I32_div_u_s(g, int32(3600))
	n = base.I64_extend_i32_u(A)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = n
	B = base.I32_div_s(base.I32_wrap_i64(n*4294963696+l), h)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(B)
	e = i + k
	o = e + 719468
	if e < -719468 {
		p = e + 573372
	} else {
		p = o
	}
	q = base.I64_div_s(p, int64(146097))
	b = q*-146097 + o
	C = base.I64_div_u_s(b, int64(36524))
	D = base.I64_div_u_s(b, int64(146096))
	r = 1460
	E = base.I64_div_u_s(b, r)
	f = b + C - (D + E)
	F = base.I64_div_u_s(f, r)
	G = base.I64_div_u_s(f, int64(36500))
	s = base.I64_div_u_s(f, int64(365))
	t = b - F + G + s*-365
	u = t*5 + 2
	if uint64(u) < 1530 {
		v = 3
	} else {
		v = -9
	}
	w = 153
	x = base.I64_div_u_s(u, w)
	y = v + x
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	H = base.I64_div_u_s(x*w+2, int64(5))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = t - H + 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(base.B2i32(y < 3)) + (s + q*400)
	return
}
func Fn356(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, V, b, q, W, X, Y, r, Z, aa, ab, ac, ad, ae, af, e int32
	var s, t, u, v, f, ag, c, j, ah, ai, aj, w, d, k, ak, al int32
	var am, x, y int32
	var z, A, B, C, an, l, D, ao, ap, g, E, F, n, aq, ar, as int64
	var o, G, at, au, h, H, I, p, av, aw, J, K, ax, ay int64
	var L, N, O, P, Q, R, az, aA, S, T, U float64
	_ = ag
	i = 0
	V = m.G0
	b = V - 16
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	if q != W {
		e = i
		goto a
	}
	switch q - 1 {
	case 0, 1:
		goto b
	case 2:
		goto c
	default:
		e = i
	}
a:
	s = e
d:
	if s != 0 {
		goto e
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	S = base.F64_abs(base.F64_div(base.F64_convert_i64_s(ax-ay), float64(86400)))
	T = float64(2.147483647e+09)
	if base.F64_le(S, T) != 0 {
		goto f
	}
	U = T
g:
	y = base.I32_trunc_sat_f64_s(U)
h:
	m.G0 = b + 16
	return y
c:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = Fn28015(m, ac, ae)
	a = m.M
	if af != 0 {
		e = i
		goto a
	}
	e = 1
	goto a
b:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	r = 3600
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	s = base.B2i32(X+Y*r == Z+aa*r)
	goto d
e:
	z = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	A = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	if z == A {
		goto i
	}
	if z < A {
		goto j
	}
	u = 1
k:
	v = u
l:
	f = v
m:
	ag = base.B2i32(f < 0)
	if f < 0 {
		goto n
	}
	c = l1
o:
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	w = b + 8
	L = base.F64_div(base.F64_convert_i32_s(aj), float64(3.6e+09))
	N = base.F64_div(base.F64_convert_i32_s(ai), float64(3600))
	O = base.F64_div(base.F64_convert_i32_s(ah), float64(60))
	if 0 <= j {
		goto p
	}
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_sub(base.F64_sub(base.F64_sub(base.F64_convert_i32_s(j), O), N), L)
q:
	if f < 0 {
		goto r
	}
	d = l0
s:
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+32))
	al = *(*int32)(unsafe.Add(a, uint32(d)+40))
	am = *(*int32)(unsafe.Add(a, uint32(d)+48))
	P = base.F64_div(base.F64_convert_i32_s(am), float64(3.6e+09))
	Q = base.F64_div(base.F64_convert_i32_s(al), float64(3600))
	R = base.F64_div(base.F64_convert_i32_s(ak), float64(60))
	if 0 <= k {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_sub(base.F64_sub(base.F64_sub(base.F64_convert_i32_s(k), R), Q), P)
u:
	an = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 2 < l {
		goto v
	}
	D = 9
w:
	ao = base.I64_div_s((D+l)*153+2, int64(5))
	ap = *(*int64)(unsafe.Add(a, uint32(l0)))
	g = ap - base.I64_extend_i32_u(base.B2i32(l < 3))
	if g < 0 {
		goto x
	}
	E = g
y:
	F = base.I64_div_s(E, int64(400))
	n = F*-400 + g
	aq = base.I64_div_s(n, int64(4))
	ar = base.I64_div_s(n, int64(-100))
	as = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 2 < o {
		goto z
	}
	G = 9
A:
	at = base.I64_div_s((G+o)*153+2, int64(5))
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	h = au - base.I64_extend_i32_u(base.B2i32(o < 3))
	if h < 0 {
		goto B
	}
	H = h
C:
	I = base.I64_div_s(H, int64(400))
	p = I*-400 + h
	av = base.I64_div_s(p, int64(4))
	aw = base.I64_div_s(p, int64(-100))
	J = an + ao + F*146097 + aq + n*365 + ar - 719469 - (as + at + I*146097 + av + p*365 + aw - 719469)
	K = J >> 63
	x = base.I32_wrap_i64(J ^ K - K)
	az = *(*float64)(unsafe.Add(a, uint32(b)))
	aA = *(*float64)(unsafe.Add(a, uint32(b)+8))
	y = x - base.B2i32(0 < x)&base.F64_lt(az, aA)
	goto h
i:
	B = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	C = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	if B == C {
		v = 0
		goto l
	}
	if B < C {
		goto D
	}
	t = 1
E:
	f = t
	goto m
D:
	t = -1
	goto E
j:
	u = -1
	goto k
n:
	c = l0
	goto o
p:
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_add(base.F64_add(base.F64_add(O, base.F64_convert_i32_u(j)), N), L)
	goto q
r:
	d = l1
	goto s
t:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_add(base.F64_add(R, base.F64_convert_i32_u(k)), Q), P)
	goto u
v:
	D = -3
	goto w
x:
	E = g - 399
	goto y
z:
	G = -3
	goto A
B:
	H = h - 399
	goto C
f:
	U = S
	goto g
}
func Fn504(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, l, c, n, o, p, q, r, s, f, t, b, g, u, h, i int32
	var v, w, x, y, z, A, B, j, d, C, D, E, k, F, G, H int32
	e = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(e)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 15
	o = Fn9565(m, n, 8990918, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != -1 {
		goto c
	}
d:
	m.G0 = c + 16
	return
a:
	return
c:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	r = Fn11261(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if q != 0 {
		goto e
	}
	f = 306
f:
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	if g == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+52))
	h = u
h:
	i = Fn15810(m, h, 4, 8978908, 338)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if i != 0 {
		goto i
	}
j:
	m.G0 = b + 32
	goto d
e:
	f = 305
	goto f
g:
	h = 0
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10218
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn15807(m, w, 10216, 10217, b+20)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn27998(m, y, z, 4, 10219)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < B {
		goto k
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15908(m, G, 8978908, 349)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto j
k:
	j = 0
	d = e
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C+d)))
	m.T0[f].(func(*base.Module, int32, int32))(m, D, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = j + 1
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k < F {
		j = k
		d = d + 4
		goto l
	}
	goto b
	goto b
}
func Fn581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, n, b, o, g, j, h, p, k, q, r, s, e, t, f, u int32
	var v, w, x, i, y, z, A, B, C, D, E, l, F, G, c int32
	d = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	g = Fn15875(m, l0+24, o)
	a = m.M
	if g == 0 {
		c = d
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if j == 0 {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(j)+100))
	if h == 0 {
		c = d
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if p == 0 {
		c = d
		goto b
	}
	k = 0
	q = Fn590(m, g, h+4, k, k, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		c = d
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if s == 1 {
		c = d
		goto b
	}
	e = Fn418(m, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = Fn419(m, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	if f == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(l3) <= uint32(i) {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(l5) < uint32(A) {
		goto f
	}
	if i != 0 {
		goto g
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+D))) = uint8(E)
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l != 0 {
		goto i
	}
j:
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn11805(m, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = F
b:
	m.G0 = b + 48
	return c
a:
	return 0
c:
	Fn11805(m, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = d
	goto b
d:
	Fn11805(m, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn11882(m, 8392413, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = d
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	Fn11882(m, 8540385, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn11805(m, b+32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = d
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	Fn11882(m, 8540510, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn11805(m, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = d
	goto b
g:
	base.MemoryCopy(m, l2, f+16, i)
	goto h
i:
	base.MemoryCopy(m, l4, e+16, l)
	goto j
}
func Fn615(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.M
	var a, b, e, h, i, n, f, c, d, j, o, k, l int32
	a = l0
	b = 0
c:
	e = *(*int32)(unsafe.Add(g, uint32(a)))
	h = int32(uint32(e) >> 16)
	switch h - 32768 {
	case 0:
		f = 0
		goto b
	case 1:
		goto d
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 26, 34, 35, 36, 37, 38, 39, 40:
		goto e
	case 3:
		goto f
	default:
	case 13:
		goto g
	case 24:
		goto h
	case 25:
		goto i
	case 41, 45, 47, 49, 51:
		goto j
	}
	if e < 0 {
		c = a
		d = b
		goto a
	}
	k = a
	l = b
k:
	a = k + 4
	b = l
	goto c
a:
	j = h & 32767
	if 63 < uint32(j) {
		goto l
	}
	o = int32(*(*uint8)(unsafe.Add(g, uint32(j)+uint32(_consts[8]))))
	k = c + o<<2
	l = d
	goto k
b:
	return f
g:
	if l1 != 1 {
		c = a
		d = b
		goto a
	}
	f = a
	goto b
i:
	if b == 0 {
		goto m
	}
	c = a
	d = b - 1
	goto a
d:
	if l1|b != 0 {
		c = a
		d = b
		goto a
	}
	f = a
	goto b
e:
	c = a
	d = b + 1
	goto a
j:
	n = *(*int32)(unsafe.Add(g, uint32(a)+4))
	c = a + n<<2
	d = b
	goto a
h:
	switch e&65535 - 15 {
	case 0, 1:
		goto n
	default:
		c = a
		d = b
		goto a
	case 12, 13:
		goto o
	}
f:
	if 9 < uint32(e&65534) {
		goto p
	}
	i = 0
q:
	c = a + i
	d = b
	goto a
p:
	i = 4
	goto q
o:
	c = a + 8
	d = b
	goto a
n:
	c = a + 4
	d = b
	goto a
m:
	return a
l:
	return 0
}
func Fn863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var C, D, E, c, l, F, f, g, n, o, p, q, r, s, h, G int32
	var t, b, i, u, H, I, J, K, L, N, O, j, P, v, Q, R int32
	var d, k, S, T, w, U, e, x, V, y, z, W, X, A, B int32
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if C != 0 {
		goto f
	}
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l != 0 {
		goto g
	}
	h = c
h:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if G != 0 {
		goto i
	}
	t = h
j:
	b = t
c:
	if l5 != 0 {
		goto k
	}
	if b == 0 {
		goto d
	}
l:
	j = 0
e:
	P = *(*int32)(unsafe.Add(a, uint32(l4)))
	v = Fn902(m, l0, b, l2, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if v != 0 {
		goto m
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	w = S + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(w+k-1))))
	if U != 0 {
		goto b
	}
	e = k - 1
n:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	x = e - 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x+w))))
	if V != 0 {
		goto b
	}
	if e != 0 {
		e = x
		goto n
	}
b:
	if j != 0 {
		goto o
	}
p:
	return 0
f:
	if l6 != 0 {
		goto q
	}
	Fn9538(m, 1, 8450683, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return -1
q:
	Fn11882(m, 8450683, 0)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return -1
	}
a:
	return 0
g:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = c
	g = F
	n = l
r:
	if 214748364 < f {
		b = c
		goto c
	}
	o = f * 10
	p = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if p^2147483647 < o {
		b = c
		goto c
	}
	q = 1
	r = o + p
	s = n - q
	if s != 0 {
		f = r
		g = g + q
		n = s
		goto r
	}
	h = r
	goto h
i:
	t = 0 - h
	goto j
d:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(J) <= 1 {
		goto s
	}
t:
	if l6 != 0 {
		goto u
	}
	Fn9538(m, 1, 8844696, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return -1
v:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto d
k:
	if 0 < b {
		goto w
	}
	if 0 <= b {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = l3 + 10
	if uint32(l3) < 2147483638 {
		j = 1
		goto e
	}
	Fn11882(m, 8844718, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return -1
w:
	i = l3 * b
	*(*int32)(unsafe.Add(a, uint32(l4))) = i
	u = 0
	if base.B2i32(uint32(l3) <= uint32(i))&base.B2i32(u <= i) != 0 {
		j = u
		goto e
	}
	Fn11882(m, 8844718, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return -1
s:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if L == 0 {
		goto l
	}
	goto t
u:
	Fn11882(m, 8844696, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return -1
m:
	Fn852(m, v, l6^1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return -1
o:
	y = *(*int32)(unsafe.Add(a, uint32(l4)))
	z = 10
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	A = y - X
	if uint32(z) <= uint32(A) {
		goto x
	}
	B = A
y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = y - B
	goto p
x:
	B = z
	goto y
}
func Fn883(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, f, H, o, p, q, g, e, r, i, j, s, I, J, k, t int32
	var u, v, l, w, b, c, K, d, L, x, N, O, y, P, Q, z int32
	var R, S, A, T, U, B, V, W, C, X, Y, D, Z, aa, E, F int32
	var G, n int32
	if uint32(l1+4) <= uint32(l2) {
		h = l0
		f = l1
		for {
			H = *(*int32)(unsafe.Add(a, uint32(f)))
			*(*int32)(unsafe.Add(a, uint32(h))) = H ^ 808464432
			o = 4
			p = f + o
			q = h + o
			if uint32(f+8) <= uint32(l2) {
				h = q
				f = p
				continue
			}
			break
			break
		}
		g = q
		e = p
	} else {
		g = l0
		e = l1
	}
	if uint32(l2) <= uint32(e) {
		n = g
	} else {
		r = (l2 - e) & 7
		if r == 0 {
			l = g
			w = e
		} else {
			i = g
			j = e
			s = r
			for {
				I = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
				J = I ^ 48
				*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(J)
				k = 1
				t = j + k
				u = i + k
				v = s - k
				if v != 0 {
					i = u
					j = t
					s = v
					continue
				}
				break
				break
			}
			l = u
			w = t
		}
		if 4294967288 < uint32(e-l2) {
			n = l
		} else {
			b = l
			c = w
			for {
				K = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
				d = 48
				L = K ^ d
				*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(L)
				x = 1
				N = int32(*(*uint8)(unsafe.Add(a, uint32(c+x))))
				O = N ^ d
				*(*uint8)(unsafe.Add(a, uint32(b+x))) = uint8(O)
				y = 2
				P = int32(*(*uint8)(unsafe.Add(a, uint32(c+y))))
				Q = P ^ d
				*(*uint8)(unsafe.Add(a, uint32(b+y))) = uint8(Q)
				z = 3
				R = int32(*(*uint8)(unsafe.Add(a, uint32(c+z))))
				S = R ^ d
				*(*uint8)(unsafe.Add(a, uint32(b+z))) = uint8(S)
				A = 4
				T = int32(*(*uint8)(unsafe.Add(a, uint32(c+A))))
				U = T ^ d
				*(*uint8)(unsafe.Add(a, uint32(b+A))) = uint8(U)
				B = 5
				V = int32(*(*uint8)(unsafe.Add(a, uint32(c+B))))
				W = V ^ d
				*(*uint8)(unsafe.Add(a, uint32(b+B))) = uint8(W)
				C = 6
				X = int32(*(*uint8)(unsafe.Add(a, uint32(c+C))))
				Y = X ^ d
				*(*uint8)(unsafe.Add(a, uint32(b+C))) = uint8(Y)
				D = 7
				Z = int32(*(*uint8)(unsafe.Add(a, uint32(c+D))))
				aa = Z ^ d
				*(*uint8)(unsafe.Add(a, uint32(b+D))) = uint8(aa)
				E = 8
				F = b + E
				G = c + E
				if G != l2 {
					b = F
					c = G
					continue
				}
				break
				break
			}
			n = F
		}
	}
	return n
}
func Fn1012(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, y, z, o, A, d, B, e, b, C, j, f, D, p, E, k int32
	var l, q, r, s, g, t, h, u, F, i, G, H, c, I, J, K int32
	var v, L, N, n, O, P, Q, R, S, T, w, U, V int32
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 1 {
		goto g
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[9]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 8 {
		goto h
	}
	n = b
i:
	if n == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9530(m, 3, 1, P+16, 0, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	V = m.G0
	m.G0 = V + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	o = 1
	Fn9529(m, o, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto b
	}
a:
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
c:
	Fn9985(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = 0
	Fn8929(m, w, 2, 8835785, w)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if R&-1008 != 0 {
		goto c
	}
	Fn11215(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
h:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
		i = j
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if f == b {
		i = j
		goto e
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if D&1 != 0 {
		goto m
	}
	s = f
n:
	g = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = base.B2i32(g == b)
	if g == b {
		h = t
		goto d
	}
	if g != 0 {
		s = g
		goto n
	}
	h = t
d:
	u = h
o:
	if u == 0 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	i = F
e:
	G = *(*int32)(unsafe.Add(a, uint32(i)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	c = m.T0[H].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	if J == 0 {
		goto k
	}
	if c == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	v = K - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto l
	}
	Fn11600(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
p:
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	n = N
	goto i
m:
	p = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if p == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+288))
	k = E
	l = p - 1
r:
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	r = base.B2i32(q == b)
	if q == b {
		h = r
		goto d
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto r
	}
	h = r
	goto d
q:
	u = 0
	goto o
j:
	Fn9530(m, 9, 1, 0, 18, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, e, o, c, p, f, q, g, r, s, t, u, h, i int32
	var v, j, w, x, d, y, z, k int32
	l = m.G0
	b = l - 80
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if n == 0 {
		goto c
	}
	e = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+504))
	*(*int32)(unsafe.Add(a, uint32(l0)+504)) = o + e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 504
	c = Fn9490(m, l3&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	f = c + 16
	if l3 != 0 {
		goto d
	}
e:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+f))) = uint8(q)
	g = 4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	Fn1041(m, l0, l0+160, b, g, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if s == 0 {
		d = e
		goto b
	}
	Fn986(m, l0, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if u == 4 {
		goto f
	}
	j = 0
	Fn11878(m, j, 9094128, j)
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
	d = e
b:
	Fn11805(m, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn11805(m, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = d
g:
	m.G0 = b + 80
	return k
c:
	k = 1
	goto g
a:
	return 0
d:
	base.MemoryCopy(m, f, l2, l3)
	goto e
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(h) < 2 {
		d = h
		goto b
	}
	i = 0
	Fn11878(m, i, 9094128, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = 1
	goto b
}
func Fn1079(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, i, y, d, z, A, j, k, B, l, e, C, D, n, o, E int32
	var p, f, F, G, q, r, H, g, h, s, t, u, v, I, b, J int32
	var K, L, N, O, P, w, x, Q, R int32
	c = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i&-2 != 2 {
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
	if k == 0 {
		g = d
		h = j
		goto c
	}
	l = k
f:
	e = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C == 6 {
		goto g
	}
	n = 2
	o = Fn9547(m, e, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if o == 0 {
		g = e
		h = n
		goto c
	}
	p = o
h:
	if i == 2 {
		b = c
		goto b
	}
	f = l0 + 80
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if F == 6 {
		goto i
	}
	q = 3
	r = Fn9547(m, f, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if r != 0 {
		b = r
		goto b
	}
	g = f
	h = q
c:
	s = g
	t = 4
	u = h
	v = 9
j:
	Fn9530(m, v, u, 0, t, s)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
b:
	J = *(*int32)(unsafe.Add(a, _consts[11]))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9656(m, J, K, 8999763, 4, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[11]))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9656(m, N, O, 8823312, 8, p)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	if b != 0 {
		goto k
	}
	Fn9657(m, x, w, 8821760, 4, 8701135)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
d:
	Fn9529(m, 2, 3)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		s = 0
		t = c
		u = c
		v = 1
		goto j
	}
a:
	return
e:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	l = A
	goto f
g:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	p = D
	goto h
i:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	b = G
	goto b
k:
	Fn9656(m, x, w, 8821760, 4, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
}
func Fn1155(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, d, r, s, t, u, c, e, v, w, x, f, g, h int32
	var i, j, k, y, z, A, B, C, D, E, F, l, n, o, G, H int32
	p = m.G0
	b = p - 48
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2&1 != 0 {
		goto d
	}
	d = 25535640
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	s = Fn9565(m, q, 9069318, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	e = *(*int32)(unsafe.Add(a, uint32(c-16)))
	if e == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if int32(1)<<(uint(g)%32)&30272 != 0 {
		goto g
	}
	h = 0
h:
	if h == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(c-12)))
	if l != 0 {
		goto j
	}
c:
	o = 9909848
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	Fn1206(m, 9, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 48
	return
d:
	d = 25535688
	goto e
a:
	return
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	Fn11878(m, 0, 9036108, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	h = base.B2i32(uint32(g) <= 14)
	goto h
i:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = i - 16
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = Fn1152(m, f, j, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
l:
	y = *(*int32)(unsafe.Add(a, uint32(i)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	Fn11878(m, 0, 9036108, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
m:
	if l2&1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto b
	}
	Fn1206(m, 11, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
j:
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n != 0 {
		o = n
		goto k
	}
	goto c
	goto c
}
func Fn1219(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, q, r, n, s, t, u, v, w, b, x, c, d, g, h, y int32
	var o, z, A, B, C, i, D, E, p, e, F, G, H, I, j, k int32
	var J, K, L, l, N, O int32
	_ = u
	f = 0
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < f {
		goto d
	}
	n = l0 - -64
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if s == 0 {
		goto e
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(n)))
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	O = m.G0
	m.G0 = O + 32
	return 0
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	u = Fn9574(m, n, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	b = w - 72
	x = m.G0
	c = x - 16
	m.G0 = c
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y + o
	z = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = z + o
	Fn11260(m, b, d, d, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	i = Fn12550(m, C, 8514011, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if i != 0 {
		goto g
	}
h:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(p)
	j = p
	k = f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if J == 1 {
		goto i
	}
c:
	m.G0 = c + 16
	goto f
a:
	return 0
j:
	e = Fn403(m, i, c+15)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if e == 0 {
		goto k
	}
	Fn1583(m, b, e, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn9499(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = e
	k = H
	goto b
g:
	E = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if E != 0 {
		goto j
	}
	goto h
k:
	j = 0
	k = f
	goto b
i:
	K = *(*int32)(unsafe.Add(a, _consts[13]))
	m.T0[K].(func(*base.Module, int32))(m, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1251(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, s, t, u, e, h, v, w, x, y, z, A, d, B, C int32
	var i, j, k, D, E, f, l, F, n, G, H, o, p, q, I, g int32
	var r int32
	c = m.G0
	b = c + -64
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+-32))) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c + -16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -12
	t = Fn9565(m, s, 8991954, c+-48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(e-16)))
	if h == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = Fn12550(m, y, z, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(e-12)))
	if i != 0 {
		goto g
	}
h:
	k = 9909848
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	Fn1206(m, 8, D)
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
d:
	v = *(*int32)(unsafe.Add(a, uint32(e)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	Fn11878(m, 0, 9036108, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
j:
	f = *(*int32)(unsafe.Add(a, uint32(e-12)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+40))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	if F == 1 {
		goto k
	}
	if l != 2 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Fn12623(m, G, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 0
l:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = o
c:
	if f == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	q = 2
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if I == q {
		goto m
	}
	g = 3
n:
	if uint32(g) < uint32(p) {
		goto o
	}
	r = g
p:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	goto b
e:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if C != 16 {
		goto j
	}
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j != 0 {
		k = j
		goto i
	}
	goto h
k:
	n = 2
	if l != n {
		o = n
		goto l
	}
	goto c
m:
	g = q
	goto n
o:
	r = p
	goto p
}
func Fn1366(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, l, j, n, f, o, c, w, k, p, q, x, r, s, y int32
	var z, A, d, B, t, C, g, h, u, i, D, E, v int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = Fn28022(m, e)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if j == 0 {
		goto a
	}
	n = 1
	f = Fn28022(m, j)
	a = m.M
	o = f + n
	c = Fn9493(m, n, b, o&-8+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	k = b + o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	p = c + 16
	if f != 0 {
		goto e
	}
f:
	q = f + p
	x = 58
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(x)
	r = b + 1
	if r == 0 {
		goto g
	}
	base.MemoryCopy(m, q+1, e, r)
	g = c
	h = k
c:
	if l1 != 0 {
		goto h
	}
i:
	return g
a:
	if b == 1 {
		goto j
	}
	d = Fn9490(m, b&-8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	t = d + 16
	if b != 0 {
		goto k
	}
l:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(b+t))) = uint8(C)
	g = d
	h = b
	goto c
b:
	return 0
e:
	base.MemoryCopy(m, p, j, f)
	goto f
g:
	g = c
	h = k
	goto c
j:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if l1 == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[15])))
		return A
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[14]))))
	z = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[15])))
	return z
k:
	base.MemoryCopy(m, t, e, b)
	goto l
h:
	u = g + 16
	if h != 0 {
		goto m
	}
d:
	goto i
m:
	i = u
n:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(E)
	v = i + 1
	if uint32(v) < uint32(u+h) {
		i = v
		goto n
	}
	goto d
	goto d
}
func Fn1590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, c, f, af, ag, ah, ai, aj, b, ak, al, p, k, am, an, q int32
	var r, ao, I, ap, s, t, aq, J, u, K, L, d, g, ar, N, as int32
	var v, w, at, O, au, x, y, av, P, e, Q, aw, ax, z, A, ay int32
	var R, B, C, az, S, h, T, U, aA, l, i, aB, V, aC, D, E int32
	var aD, W, aE, F, G, aF, X, n, aG, Y, Z, aH, o, aI, aJ, aa int32
	var H, aK, aL, ab, aM, ac, aN, aO, aP, ad, aQ, j int32
	_ = aA
	ae = m.G0
	c = ae - 32
	m.G0 = c
	f = Fn1587(m, l1, c+23)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	if ag == 1 {
		goto l
	}
	b = l0 - 72
	if l2 != 0 {
		goto m
	}
	Fn1589(m, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ad = 0
	if f < ad {
		j = ad
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	j = base.B2i32(uint32(f) < uint32(aQ))
c:
	m.G0 = c + 32
	return j
a:
	return 0
l:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	Fn11879(m, ai, l1, 3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	j = 0
	goto c
m:
	Fn1589(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if f < 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	if uint32(al) <= uint32(f) {
		goto g
	}
	p = c + 28
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if am&4 != 0 {
		goto n
	}
	if k != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
h:
	if f != 0 {
		goto p
	}
q:
	aA = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = aB & 4
	if V != 0 {
		goto r
	}
	if uint32(l) <= uint32(i) {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = i
	G = aE + i*24 + 8
s:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aF != 0 {
		n = F
		goto i
	}
	X = F + 1
	if l != X {
		F = X
		G = G + 24
		goto s
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aI&64 != 0 {
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ + 1
	aa = 262
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
v:
	H = Fn11668(m, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aL == 0 {
		j = H
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = aM - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		j = H
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11804(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	j = H
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto v
f:
	*(*int32)(unsafe.Add(a, uint32(p))) = u
	goto h
j:
	u = k
	goto f
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = 0
	t = ap + 8
w:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aq != 0 {
		u = s
		goto f
	}
	J = s + 1
	if k != J {
		s = J
		t = t + 24
		goto w
	}
	goto j
x:
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = 0
	r = an + 8
y:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ao != 0 {
		u = q
		goto f
	}
	I = q + 1
	if k != I {
		q = I
		r = r + 16
		goto y
	}
	goto j
n:
	if k != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto h
p:
	K = f + 1
z:
	L = c + 28
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = *(*int32)(unsafe.Add(a, uint32(L)))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = ar & 4
	if N != 0 {
		goto A
	}
	if uint32(d) <= uint32(g) {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = g
	y = au + g*24 + 8
B:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if av != 0 {
		e = x
		goto k
	}
	P = x + 1
	if d != P {
		x = P
		y = y + 24
		goto B
	}
d:
	T = 1
	U = K - T
	if uint32(T) < uint32(U) {
		K = U
		goto z
	}
	goto q
k:
	if uint32(d) <= uint32(e) {
		goto d
	}
	Q = d - 1
	if N != 0 {
		goto C
	}
	if e == Q {
		h = d
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = ax + e*24 + 32
	C = e + 1
D:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if az == 0 {
		goto E
	}
	h = C
e:
	*(*int32)(unsafe.Add(a, uint32(L))) = h
	goto d
A:
	if uint32(d) <= uint32(g) {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = g
	w = as + g<<4 + 8
F:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if at != 0 {
		e = v
		goto k
	}
	O = v + 1
	if d != O {
		v = O
		w = w + 16
		goto F
	}
	goto d
G:
	z = aw + e<<4 + 24
	A = e + 1
H:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ay == 0 {
		goto I
	}
	h = A
	goto e
C:
	if e == Q {
		h = d
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto G
I:
	R = A + 1
	if R != d {
		z = z + 16
		A = R
		goto H
	}
	h = d
	goto e
E:
	S = C + 1
	if S != d {
		B = B + 24
		C = S
		goto D
	}
	h = d
	goto e
i:
	if uint32(l) <= uint32(n) {
		goto b
	}
	if V != 0 {
		goto J
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = aG + n*24
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if Z != 0 {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	*(*int32)(unsafe.Add(a, 0)) = aH
L:
	goto b
r:
	if uint32(l) <= uint32(i) {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = i
	E = aC + i<<4 + 8
M:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aD != 0 {
		n = D
		goto i
	}
	W = D + 1
	if l != W {
		D = W
		E = E + 16
		goto M
	}
	goto b
J:
	*(*int32)(unsafe.Add(a, 0)) = n
	goto L
K:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = Z
	goto b
t:
	aa = 6
	goto u
}
func Fn1677(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, f, u, k, v, l, g, n, w, o, d, x, p, e, y int32
	var h, q, r, z, A, s, B, t, i, C int32
	var j float64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if f == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	w = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if w != 8 {
		goto d
	}
	p = l
e:
	e = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if e == 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if y != 1 {
		p = e
		goto e
	}
	i = e
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1122
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = i
	return l1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if u != 0 {
		goto g
	}
	k = 1124
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	return v
g:
	k = 1133
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	h = *(*int32)(unsafe.Add(a, uint32(n)+28))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j = base.F64_div(base.F64_sub(base.F64_convert_i32_u(f), base.F64_convert_i32_s(z)), base.F64_convert_i32_s(q))
	if base.F64_ge(j, float64(0)) == 0 {
		goto a
	}
	if base.F64_ne(base.F64_sub(j, base.F64_trunc(j)), float64(0)) != 0 {
		goto a
	}
j:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if A != 0 {
		goto k
	}
	s = 1123
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	return g
d:
	o = l
m:
	d = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if d == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if x != 1 {
		o = d
		goto m
	}
	i = d
	goto f
a:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if B != 0 {
		goto n
	}
	t = 1124
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	return g
i:
	r = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if r < 0 {
		goto a
	}
	if r == f {
		goto j
	}
	goto a
k:
	s = 1132
	goto l
n:
	t = 1133
	goto o
}
func Fn1768(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, b, l, n, o, d, p, q, h, i, r, s, t, u, v int32
	var w, f, x, j, y, z, A, B, g, C, D, E, e int32
	c = 0
	if l0 == c {
		goto e
	}
	k = m.G0
	b = k - 320
	m.G0 = b
	base.MemoryFill(m, b+176, int32(0), int32(144))
	l = Fn1755(m, l0, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		e = c
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	d = Fn9490(m, o+129)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		e = c
		goto b
	}
	q = m.G0
	h = 192
	i = q - h
	m.G0 = i
	m.G0 = i + h
	*(*int32)(unsafe.Add(a, _consts[16])) = 0
	r = Fn9247(m, l1, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if 0 <= r {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if t&2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	u = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn1749(m, l0, u, 9261259, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = c
d:
	Fn9443(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g == 0 {
		e = c
		goto b
	}
	D = Fn1756(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = D
b:
	m.G0 = b + 320
	return e
e:
	return 0
a:
	return 0
c:
	base.MemoryCopy(m, b+176, b+32, int32(144))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	f = Fn9240(m, l1, d, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if f < 0 {
		goto f
	}
	base.MemoryFill(m, f+d, int32(0), int32(129))
	A = Fn1754(m, l0, l1, b+176, d, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = base.B2i32(A != -1)
	goto d
f:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	y = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn1749(m, l0, y, 9262069, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = j
	goto d
}
func Fn1931(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, A, d, B, c, b, C, D, e, E, o, F, h, i, p, q int32
	var r, f, s, g, t, G, j, H, u, I, J, v, w, x, K, L int32
	var N, O, P, Q, k, R, y, l, S, z int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-3) <= 4294967293 {
		goto f
	}
	c = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[17]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 8 {
		goto g
	}
	j = b
h:
	if j != 0 {
		goto i
	}
	Fn9530(m, 9, 1, 0, 18, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
f:
	Fn9529(m, 1, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		return
	}
a:
	return
b:
	S = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[18])))
	if S != 0 {
		goto j
	}
	z = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	return
c:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(R-8)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[18]))) = k
	l = y
	goto b
l:
	k = 0
	goto c
m:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(P-8)))
	l = Q
	goto b
i:
	N = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Fn9530(m, 3, 1, N+16, 0, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
d:
	u = 1
	if n == u {
		goto n
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if v == 3 {
		k = u
		goto c
	}
	switch v - 1 {
	case 0:
		goto m
	case 1:
		goto l
	default:
	}
	w = l0 - -64
	x = Fn9550(m, w, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if x == 2 {
		goto o
	}
	k = base.B2i32(x != 0)
	goto c
g:
	if b == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if e == b {
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if E&1 != 0 {
		goto p
	}
	r = e
q:
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(f == b)
	if f == b {
		g = s
		goto e
	}
	if f != 0 {
		r = f
		goto q
	}
	g = s
e:
	t = g
r:
	if t != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[17]))
	j = G
	goto h
p:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+288))
	h = F
	i = o - 1
t:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = base.B2i32(p == b)
	if p == b {
		g = q
		goto e
	}
	if i != 0 {
		h = h + 4
		i = i - 1
		goto t
	}
	g = q
	goto e
s:
	t = 0
	goto r
n:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(I-8)))
	l = J
	goto b
o:
	Fn9530(m, 9, 2, 0, 3, w)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return
j:
	z = 3
	goto k
}
func Fn2101(m *base.Module, l0 int32) {
	a := m.M
	var d, e, ak, al, B, o, p, f, q, C, am, an, D, b, E, F int32
	var ao, ap, aq, ar, G, H, as, r, I, J, at, au, K, s, g, L int32
	var c, N, t, av, O, aw, ax, ay, az, aA, aB, aC, P, Q, aD, u int32
	var R, S, aE, h, aF, aG, aH, T, i, v, U, V, j, k, W, aI int32
	var aJ, X, Y, Z, aa, aK, w, ab, ac, aL, ad, l, x, aM, ae, n int32
	var y, af, aN, aO, z, ag, ah, aP, A, ai, aj int32
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	if ak != 0 {
		if e < 2 {
		} else {
			al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			B = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
			o = e
			p = al
			f = d
			for {
				if 0 < p {
					q = 2
					C = B + (f^-1)<<(uint(q)%32)
					am = *(*int32)(unsafe.Add(a, uint32(C+o<<(uint(q)%32))))
					an = *(*int32)(unsafe.Add(a, uint32(B+f<<(uint(q)%32))))
					D = 0
					b = D
					E = D
					for {
						F = b + an
						ao = *(*int32)(unsafe.Add(a, uint32(F)))
						ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						aq = *(*int32)(unsafe.Add(a, uint32(C+ap<<2)))
						ar = *(*int32)(unsafe.Add(a, uint32(aq+b)))
						*(*int32)(unsafe.Add(a, uint32(F))) = ar
						*(*int32)(unsafe.Add(a, uint32(b+am))) = ao
						G = E + 1
						H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						if G < H {
							b = b + 4
							E = G
							continue
						}
						break
						break
					}
					as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					r = as
					I = H
				} else {
					r = o
					I = p
				}
				J = f + 1
				at = base.I32_div_s(r, int32(2))
				if J < at {
					o = r
					p = I
					f = J
					continue
				}
				break
				break
			}
		}
	} else {
		if e < 2 {
		} else {
			au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			K = e
			s = au
			g = d
			for {
				if 0 < s {
					L = (g ^ -1) << 2
					c = 0
					for {
						N = *(*int32)(unsafe.Add(a, uint32(l0)))
						t = 2
						av = *(*int32)(unsafe.Add(a, uint32(N+g<<(uint(t)%32))))
						O = av + c
						aw = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
						ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						ay = *(*int32)(unsafe.Add(a, uint32(N+ax<<(uint(t)%32)+L)))
						az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+c))))
						*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(az)
						aA = *(*int32)(unsafe.Add(a, uint32(l0)))
						aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						aC = *(*int32)(unsafe.Add(a, uint32(aA+aB<<(uint(t)%32)+L)))
						*(*uint8)(unsafe.Add(a, uint32(aC+c))) = uint8(aw)
						P = c + 1
						Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						if P < Q {
							c = P
							continue
						}
						break
						break
					}
					aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					u = aD
					R = Q
				} else {
					u = K
					R = s
				}
				S = g + 1
				aE = base.I32_div_s(u, int32(2))
				if S < aE {
					K = u
					s = R
					g = S
					continue
				}
				break
				break
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	if aF != 0 {
		if h <= 0 {
		} else {
			aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			aH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
			T = h
			i = aG
			v = d
			for {
				if 2 <= i {
					U = 2
					V = *(*int32)(unsafe.Add(a, uint32(aH+v<<(uint(U)%32))))
					j = V
					k = V + i<<(uint(U)%32) - 4
					W = 0
					for {
						aI = *(*int32)(unsafe.Add(a, uint32(j)))
						aJ = *(*int32)(unsafe.Add(a, uint32(k)))
						*(*int32)(unsafe.Add(a, uint32(j))) = aJ
						*(*int32)(unsafe.Add(a, uint32(k))) = aI
						X = 4
						Y = 1
						Z = W + Y
						aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						if Z < aa>>(uint(Y)%32) {
							j = j + X
							k = k - X
							W = Z
							continue
						}
						break
						break
					}
					aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					w = aK
					ab = aa
				} else {
					w = T
					ab = i
				}
				ac = v + 1
				if ac < w {
					T = w
					i = ab
					v = ac
					continue
				}
				break
				break
			}
		}
	} else {
		if h <= 0 {
		} else {
			aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			ad = h
			l = aL
			x = d
			for {
				if 2 <= l {
					aM = *(*int32)(unsafe.Add(a, uint32(l0)))
					ae = *(*int32)(unsafe.Add(a, uint32(aM+x<<2)))
					n = ae + l - 1
					y = 0
					for {
						af = y + ae
						aN = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
						aO = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
						*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aO)
						*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aN)
						z = 1
						ag = y + z
						ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						if ag < ah>>(uint(z)%32) {
							n = n - z
							y = ag
							continue
						}
						break
						break
					}
					aP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					A = aP
					ai = ah
				} else {
					A = ad
					ai = l
				}
				aj = x + 1
				if aj < A {
					ad = A
					l = ai
					x = aj
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn2309(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, F, e, G, H, n, o, I, p, f, J, K, q, r, L int32
	var g, N, s, t, u, v, w, O, c, x, y, P, Q, h, i, R int32
	var z, A, j, k, l, B, C, D, E, S int32
	b = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(d-5) <= 4294967292 {
		goto g
	}
	e = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 6 {
		goto h
	}
	n = 1
	o = Fn9547(m, e, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if o == 0 {
		z = e
		A = n
		goto c
	}
	p = o
i:
	f = l0 - -64
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if J == 6 {
		goto j
	}
	q = 2
	r = Fn9547(m, f, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if r == 0 {
		z = f
		A = q
		goto c
	}
	g = r
k:
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if d == 2 {
		goto l
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if s == 3 {
		c = 1
		goto d
	}
	t = 2
	if s != t {
		goto m
	}
	c = 0
d:
	x = 4
	if d != x {
		h = c
		i = 0
		goto e
	}
	y = l0 + 96
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if P != 7 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	h = c
	i = Q
e:
	Fn2310(m, l1, p, g+16, N, h, 0, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
f:
	Fn9530(m, E, D, 0, C, B)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return
g:
	Fn9529(m, 2, 4)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		B = b
		C = b
		D = b
		E = 1
		goto f
	}
a:
	return
b:
	B = j
	C = k
	D = l
	E = 9
	goto f
c:
	j = z
	k = 4
	l = A
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	p = H
	goto i
j:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	g = K
	goto k
l:
	h = b
	i = 0
	goto e
m:
	u = 3
	v = l0 + 80
	w = Fn9550(m, v, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if w == 2 {
		j = v
		k = t
		l = u
		goto b
	}
	c = base.B2i32(w != 0)
	goto d
n:
	j = y
	k = 6
	l = x
	goto b
}
func Fn2311(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, F, e, G, H, n, o, I, p, f, J, K, q, r, L int32
	var g, N, s, t, u, v, w, O, c, x, y, P, Q, h, i, R int32
	var z, A, j, k, l, B, C, D, E, S int32
	b = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(d-5) <= 4294967292 {
		goto g
	}
	e = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 6 {
		goto h
	}
	n = 1
	o = Fn9547(m, e, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if o == 0 {
		z = e
		A = n
		goto c
	}
	p = o
i:
	f = l0 - -64
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if J == 6 {
		goto j
	}
	q = 2
	r = Fn9547(m, f, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if r == 0 {
		z = f
		A = q
		goto c
	}
	g = r
k:
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if d == 2 {
		goto l
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if s == 3 {
		c = 1
		goto d
	}
	t = 2
	if s != t {
		goto m
	}
	c = 0
d:
	x = 4
	if d != x {
		h = c
		i = b
		goto e
	}
	y = l0 + 96
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if P != 7 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	h = c
	i = Q
e:
	Fn2310(m, l1, p, g+16, N, h, 1, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
f:
	Fn9530(m, E, D, 0, C, B)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return
g:
	Fn9529(m, 2, 4)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		B = b
		C = b
		D = b
		E = 1
		goto f
	}
a:
	return
b:
	B = j
	C = k
	D = l
	E = 9
	goto f
c:
	j = z
	k = 4
	l = A
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	p = H
	goto i
j:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	g = K
	goto k
l:
	h = b
	i = b
	goto e
m:
	u = 3
	v = l0 + 80
	w = Fn9550(m, v, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if w == 2 {
		j = v
		k = t
		l = u
		goto b
	}
	c = base.B2i32(w != 0)
	goto d
n:
	j = y
	k = 6
	l = x
	goto b
}
func Fn2377(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, g, q, b, r, s, t, i, u, v, w, j, x, c, d, y int32
	var k, z, e, l, A, n, B, C, D, h, f, E, F, o, G int32
	p = m.G0
	g = p - 16
	m.G0 = g
	if l1 != 0 {
		goto f
	}
g:
	m.G0 = g + 16
	return
f:
	q = *(*int32)(unsafe.Add(a, _consts[21]))
	if q != 0 {
		goto h
	}
	c = Fn28022(m, l1)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	k = d + 16
	if c != 0 {
		goto i
	}
j:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(c+k))) = uint8(z)
	e = d
b:
	if l0 != 0 {
		h = l0
		goto d
	}
	l = *(*int32)(unsafe.Add(a, _consts[22]))
	if l != 0 {
		goto k
	}
e:
	n = 25538388
	B = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if B != 1 {
		h = n
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn10009(m, C, e, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = n
d:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if f == 0 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if E&64 != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	o = F - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		goto c
	}
	Fn9443(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	goto g
h:
	b = Fn10026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = Fn28022(m, l1)
	a = m.M
	i = Fn11788(m, b+16, s, 9299103, 4, l1, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if v&64 != 0 {
		e = i
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	j = w - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		e = i
		goto b
	}
	Fn9443(m, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		e = i
		goto b
	}
a:
	return
i:
	base.MemoryCopy(m, k, l1, c)
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	Fn8929(m, 0, l, 8580673, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2493(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, o, b, p, q, r, s, h, t, u, v, f, i, w, j, k int32
	var x, y, g, l, z, A, B, C, c, d, D, n, E int32
	e = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn2376(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if r == 8 {
		goto c
	}
	h = 0
d:
	t = Fn9566(m, q, h, 8702598, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	i = f - 32
	Fn2376(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(f-24)))
	if j == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = f - 28
	l = Fn25016(m, j, y, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[26])) = A
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < B {
		goto f
	}
	c = Fn28022(m, l)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	n = d + 16
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(c+n))) = uint8(E)
b:
	m.G0 = b + 32
	return
a:
	return
c:
	h = l0 + 16
	goto d
e:
	k = 0
	Fn11878(m, k, 8598238, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	Fn2384(m, i, 8842238)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	base.MemoryCopy(m, n, l, c)
	goto h
}
func Fn2527(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, A, b, i, B, j, C, e, D, E, k, l, F, n, o, p int32
	var q, G, f, r, c, s, g, t, u, H, v, h, I, w, J, x int32
	var K, L, N, y, O, z, P int32
	d = 0
	A = m.G0
	b = A - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	i = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != i {
		goto f
	}
	e = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 6 {
		goto g
	}
	k = 1
	l = Fn9547(m, e, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l != 0 {
		f = l
		goto c
	}
	n = e
	o = k
	p = 9
	q = 4
h:
	Fn9530(m, p, o, 0, q, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	r = f + 16
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = 0
	if c == s {
		goto i
	}
	g = s
j:
	t = r + g
	u = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if u < 0 {
		goto d
	}
	if u == 13 {
		goto k
	}
l:
	v = g + 1
	if c != v {
		g = v
		goto j
	}
	h = c
e:
	if 0 <= h {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	Fn2368(m, b+12, b+8, r, c, b+4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < w {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = Fn2548(m, L, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z != 0 {
		goto o
	}
p:
	if 0 <= y {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	j = 1
	Fn9529(m, j, j)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		n = d
		o = d
		p = i
		q = 0
		goto h
	}
a:
	return
g:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	f = E
	goto c
i:
	h = c
	goto e
d:
	h = -1
	goto e
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	if H == 10 {
		goto d
	}
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
n:
	*(*int32)(unsafe.Add(a, _consts[26])) = w
	Fn2377(m, 0, 9174582)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
r:
	Fn9443(m, x)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto s
o:
	Fn9443(m, z)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	goto b
}
func Fn2585(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, p, b, q, r, s, t, h, u, v, w, c, i, x, j, k int32
	var y, z, A, B, l, d, C, e, D, n, f, E, F, G, H, I int32
	var o, J, K int32
	_, _ = A, J
	g = 0
	p = m.G0
	b = p - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	Fn2376(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	t = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 76
	if s == 8 {
		goto d
	}
	h = 0
e:
	u = Fn9566(m, r, h, 9069318, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	i = c - 16
	Fn2376(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if j == 0 {
		goto f
	}
	z = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24309316
	A = Fn26720(m, b+12, j+4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	d = base.I32_extend16_s(l)
	if l&17 != 0 {
		e = 0
		goto c
	}
	if d&2 != 0 {
		e = b + 18
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = C
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d < 0 {
		goto g
	}
	n = d >> 5
h:
	f = c - 12
	E = Fn2370(m, e, n, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, _consts[26])) = G
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < H {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	o = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	J = Fn26714(m, b+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
a:
	return
d:
	h = l0 + 16
	goto e
f:
	k = 0
	Fn11878(m, k, 8818437, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
g:
	n = D
	goto h
i:
	Fn2384(m, i, 9165565)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 2
	goto j
}
func Fn2606(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, q, b, f, g, r, s, t, u, h, v, w, x, y, i, z int32
	var A, c, j, B, k, l, C, n, o, D, d, E, F, p, G, H int32
	var I, J, K int32
	e = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn2376(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	u = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if t == 8 {
		goto c
	}
	h = 0
d:
	v = Fn9566(m, s, h, 8719932, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 24 <= uint32(x) {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = *(*int32)(unsafe.Add(a, uint32(A)))
	j = c - 16
	Fn2376(m, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if k == 0 {
		goto f
	}
	n = 1
	o = k + f>>(uint(n)%32)
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = c - 12
	if f&n != 0 {
		goto g
	}
	p = g
h:
	G = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, o, D, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[26])) = I
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < J {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
b:
	m.G0 = b + 32
	return
a:
	return
c:
	h = l1 + 16
	goto d
e:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if y == 8 {
		goto j
	}
	i = 2
k:
	Fn9538(m, i, 8890048, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
j:
	i = 1
	goto k
f:
	l = 0
	Fn11878(m, l, 8622578, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
g:
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	F = *(*int32)(unsafe.Add(a, uint32(E+g)))
	p = F
	goto h
i:
	Fn2384(m, j, 8924711)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
}
func Fn2626(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, q, b, e, f, r, s, t, u, g, v, w, x, y, h, z int32
	var A, c, i, B, j, k, C, l, n, D, E, F, o, G, H, p int32
	var I, J, K int32
	d = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn2376(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	u = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if t == 8 {
		goto c
	}
	g = 0
d:
	v = Fn9566(m, s, g, 8719932, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 24 <= uint32(x) {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = *(*int32)(unsafe.Add(a, uint32(A)))
	i = c - 16
	Fn2376(m, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if j == 0 {
		goto f
	}
	l = 1
	n = j + e>>(uint(l)%32)
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if e&l != 0 {
		goto g
	}
	o = f
h:
	G = m.T0[o].(func(*base.Module, int32, int32) int32)(m, n, D)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = c - 12
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, _consts[26])) = I
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 < J {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
b:
	m.G0 = b + 32
	return
a:
	return
c:
	g = l1 + 16
	goto d
e:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if y == 8 {
		goto j
	}
	h = 2
k:
	Fn9538(m, h, 8890048, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
j:
	h = 1
	goto k
f:
	k = 0
	Fn11878(m, k, 8622578, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
g:
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	F = *(*int32)(unsafe.Add(a, uint32(E+f)))
	o = F
	goto h
i:
	Fn2384(m, i, 8924711)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
}
func Fn2669(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, o, b, p, q, r, s, h, t, u, v, f, i, w, j, k int32
	var x, y, g, l, z, A, B, C, c, d, D, n, E int32
	e = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn2376(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if r == 8 {
		goto c
	}
	h = 0
d:
	t = Fn9566(m, q, h, 8702598, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	i = f - 16
	Fn2376(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if j == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = f - 12
	l = Fn25016(m, j, y, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[26])) = A
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < B {
		goto f
	}
	c = Fn28022(m, l)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	n = d + 16
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(c+n))) = uint8(E)
b:
	m.G0 = b + 32
	return
a:
	return
c:
	h = l0 + 16
	goto d
e:
	k = 0
	Fn11878(m, k, 8598123, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	Fn2384(m, i, 8842238)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	base.MemoryCopy(m, n, l, c)
	goto h
}
func Fn2866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, h, c, p, i, q, r, s, t, u, v, j, w, k, f int32
	var x, y, l, z, g, n, o, A, B, d int32
	e = m.G0
	b = e + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	h = 4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	c = Fn9490(m, l4&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	i = c + 16
	if l4 != 0 {
		goto c
	}
d:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(i+l4))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e + -16
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	r = Fn10037(m, l0, l0+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto e
	}
	Fn11805(m, e+-16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if y == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	g = 1
	n = z - g
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		d = g
		goto b
	}
	o = g
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = o
b:
	m.G0 = b - -64
	return d
a:
	return 0
c:
	base.MemoryCopy(m, i, l3, l4)
	goto d
e:
	*(*int32)(unsafe.Add(a, _consts[26])) = 5
	Fn2377(m, 0, 8926685)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn11805(m, e+-16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if v == 0 {
		d = 0
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	k = w - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	f = 0
	if k == f {
		o = f
		goto g
	}
	d = f
	goto b
f:
	d = 1
	goto b
}
func Fn3046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, q, r, g, s, t, u, v, h, w, x, y, c, z, d, f int32
	var i, A, j, e, B, C, D, E, k, F, l, n, G, H, I, J int32
	var K, o, p, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+51)))
	if r == 1 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if u != 10 {
		c = l1
		goto b
	}
	Fn3072(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = Fn3071(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h != 0 {
		c = h
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+52))
	return base.B2i32(y != 0)
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+24))
	A = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(A) < uint32(i) {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if j != 20 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn3115(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*uint8)(unsafe.Add(a, uint32(p)+51)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l2
	return 1
d:
	g = Fn3051(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g != 0 {
		c = g
		goto b
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	return 1
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	goto f
h:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	return 1
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if B != 1 {
		l = e - 12
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		G = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(n)+4)) = G
		H = *(*int32)(unsafe.Add(a, uint32(e-8)))
		*(*int32)(unsafe.Add(a, uint32(n)+16)) = H
		return 1
	}
	if j != 28 {
		goto i
	}
	k = e
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k - 12
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 2106
	return 1
i:
	C = Fn3051(m, l0, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = E
	goto j
}
func Fn3124(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, p, q, r, c, s, k, d, t, f, u, g, v, w, e int32
	var x, h, y, z, A, B, i, C, D, E, F, G, j, l, H, n int32
	var I, J, K, L, N, O int32
	_, _ = J, N
	o = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	b = Fn2987(m, o, 76)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 2
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	c = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l0 == s {
		h = c
		goto d
	}
	if c != 37 {
		goto f
	}
	k = 0
g:
	if 36 < uint32(c) {
		goto h
	}
	d = c*40 + 20862240
i:
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if uint32(t) < 37 {
		h = c
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if 17 <= uint32(f) {
		goto j
	}
	g = d
k:
	if f == 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	w = *(*int32)(unsafe.Add(a, _consts[30]))
	e = Fn2978(m, v, w, g, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = e
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	y = Fn3147(m, b, l1, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if A == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	i = Fn2987(m, B, 8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	if i == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	F = Fn3002(m, i, D, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	return b
c:
	return 0
a:
	return 0
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn3148(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	if n != 0 {
		goto m
	}
e:
	L = *(*int32)(unsafe.Add(a, uint32(l)+84))
	N = Fn2989(m, L, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
f:
	k = c
	goto g
h:
	d = k
	goto i
j:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	g = u
	goto k
l:
	return b
m:
	I = *(*int32)(unsafe.Add(a, uint32(l)+88))
	J = Fn2989(m, I, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn3223(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, f, c, j, g, h, k, l, n, i, o, p, q, e, d int32
	_ = j
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = int32(*(*int8)(unsafe.Add(b, uint32(a))))
	c = f & 255
	if 0 <= f {
		goto b
	}
	if c&224 == 192 {
		goto c
	}
	if c&240 == 224 {
		goto d
	}
	if c&248 == 240 {
		goto e
	}
	d = a + 1
a:
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	return 2097151
b:
	j = base.B2i32(l1-a <= 0)
	if l1-a <= 0 {
		goto f
	}
	g = a + 1
g:
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	if l1-a <= 0 {
		goto h
	}
	h = c
i:
	return h
f:
	g = l1
	goto g
h:
	h = 2097151
	goto i
c:
	if l1-a < 2 {
		d = l1
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = a + 2
	return c<<6&1984 | k&127
d:
	if l1-a < 3 {
		d = l1
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = a + 3
	i = 127
	return n&i | (c<<12&61440 | l&i<<6)
e:
	if l1-a < 4 {
		d = l1
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = a + 4
	e = 127
	return q&e | (c<<18&1835008 | o&e<<12 | p&e<<6)
}
func Fn3610(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, d, g, h, i, x, e, j, k, l, y, n, o, p, q, z int32
	var r, s, f, A, t, B, C, D, u, b, c, E, v, F int32
	w = m.G0
	d = w - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(g) {
		goto e
	}
	if g == 0 {
		goto b
	}
	e = l0 + 48
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if j == 6 {
		goto f
	}
	k = 1
	if j == k {
		goto b
	}
	l = Fn9547(m, e, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l != 0 {
		s = l
		goto d
	}
	n = 9
	o = 5
	p = e
	q = k
g:
	Fn9530(m, n, q, 0, o, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	return
b:
	D = *(*int32)(unsafe.Add(a, _consts[31]))
	u = *(*int32)(unsafe.Add(a, uint32(D)+4))
	b = Fn28022(m, u)
	a = m.M
	c = Fn9490(m, b&-8+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	v = c + 16
	if b != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(b+v))) = uint8(F)
	goto c
d:
	f = s + 16
	A = Fn28022(m, f)
	a = m.M
	t = Fn3940(m, f, A)
	a = m.M
	if t == 0 {
		goto j
	}
	C = 1
	*(*uint8)(unsafe.Add(a, _consts[32])) = uint8(C)
	*(*int32)(unsafe.Add(a, _consts[31])) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
f:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if r == 0 {
		goto b
	}
	s = r
	goto d
e:
	h = 1
	i = 0
	Fn9529(m, i, h)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		n = h
		o = i
		p = 0
		q = 0
		goto g
	}
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	Fn9538(m, 1, 8684265, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
h:
	base.MemoryCopy(m, v, u, b)
	goto i
}
func Fn3685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var S, b, r, c, s, e, f, t, T, u, U, v, g, w, h, x int32
	var y, z, i, j, A, V, B, W, C, k, D, l, E, X, d, F int32
	var G, n, o, H, Y, I, Z, J, p, K, q, L, aa, N, O, P int32
	var Q, ab, ac, ad int32
	var R int64
	S = m.G0
	b = S - 16
	m.G0 = b
	if l1 != 0 {
		goto f
	}
	R = 270582939649
	*(*int64)(unsafe.Add(a, _consts[33])) = R
	*(*int64)(unsafe.Add(a, _consts[34])) = R
a:
	m.G0 = b + 16
	return 0
f:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if r != 4 {
		d = r
		goto b
	}
	c = l1 + 16
	s = 8818017
	if c == s {
		goto g
	}
	e = c
	f = s
	t = 4
h:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[35]))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[35]))))
	if u == v {
		goto i
	}
	h = u - v
c:
	if h == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if y != 4 {
		d = y
		goto b
	}
	z = 8751914
	if c == z {
		goto k
	}
	i = c
	j = z
	A = 4
l:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[35]))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[35]))))
	if B == C {
		goto m
	}
	l = B - C
d:
	if l == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = X
b:
	if d == 6 {
		goto o
	}
	N = d
p:
	O = 1
	*(*int32)(unsafe.Add(a, _consts[34])) = O
	*(*int32)(unsafe.Add(a, _consts[33])) = O
	if N == 0 {
		goto a
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	Q = Fn28007(m, l1+16, b+12, P)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = Q
	*(*int32)(unsafe.Add(a, _consts[37])) = Q
	goto a
g:
	h = 0
	goto c
r:
	h = 0
	goto c
i:
	g = 1
	w = t - g
	if w != 0 {
		e = e + g
		f = f + g
		t = w
		goto h
	}
	goto r
j:
	x = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = x
	*(*int32)(unsafe.Add(a, _consts[33])) = x
	goto a
k:
	l = 0
	goto d
s:
	l = 0
	goto d
m:
	k = 1
	D = A - k
	if D != 0 {
		i = i + k
		j = j + k
		A = D
		goto l
	}
	goto s
n:
	E = 2
	*(*int32)(unsafe.Add(a, _consts[34])) = E
	*(*int32)(unsafe.Add(a, _consts[33])) = E
	goto a
o:
	F = l1 + 16
	G = 8392832
	if F == G {
		goto t
	}
	n = F
	o = G
	H = 6
u:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[35]))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[35]))))
	if I == J {
		goto v
	}
	q = I - J
e:
	if q == 0 {
		goto w
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = aa
	goto p
t:
	q = 0
	goto e
x:
	q = 0
	goto e
v:
	p = 1
	K = H - p
	if K != 0 {
		n = n + p
		o = o + p
		H = K
		goto u
	}
	goto x
w:
	L = 3
	*(*int32)(unsafe.Add(a, _consts[34])) = L
	*(*int32)(unsafe.Add(a, _consts[33])) = L
	goto a
q:
	return 0
}
func Fn3733(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, e, f, c, g, h, i, p, j, q, d, k, l, n int32
	if uint32(l0-10153) <= 184 {
		goto a
	}
	if uint32(l0-10529) <= 171 {
		goto b
	}
	if uint32(l0-10905) <= 156 {
		goto c
	}
	n = 0
d:
	return n
a:
	if base.B2i32(l0 != 10263)&base.B2i32(9 < uint32(l0-10275)) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[38]))))
	if 57344 < uint32(b) {
		goto f
	}
	e = b
g:
	if 61440 < uint32(b) {
		goto h
	}
	f = e
i:
	return f
e:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[38]))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	return 8419
f:
	e = b | 983040
	goto g
h:
	f = b | 65536
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[39]))))
	if 57344 < uint32(c) {
		goto j
	}
	g = c
k:
	if 61440 < uint32(c) {
		goto l
	}
	h = g
m:
	return h
j:
	g = c | 983040
	goto k
l:
	h = c | 65536
	goto m
c:
	if uint32(l0-11010) <= 9 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[42]))))
	if 57344 < uint32(d) {
		goto o
	}
	k = d
p:
	if 61440 < uint32(d) {
		goto q
	}
	l = k
r:
	n = l
	goto d
n:
	i = l0 << 1
	p = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[40]))))
	j = 127397
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + j
	q = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[41]))))
	return q + j
o:
	k = d | 983040
	goto p
q:
	l = d | 65536
	goto r
}
func Fn4118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, b, l, u, I, J, n, o, K, v, p, w, g, h, L, x int32
	var N, O, y, q, z, r, i, d, s, P, Q, R, A, S, B, T int32
	var C, D, U, V, e, j, E, W, k, X, F, Y, Z, aa, ab, c int32
	var ac, G, ad, t, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, f int32
	_, _, _ = I, al, aq
	H = m.G0
	b = H - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	if l == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u == 0 {
		goto k
	}
	n = u
l:
	o = *(*int32)(unsafe.Add(a, uint32(l)+16))
	K = *(*int32)(unsafe.Add(a, uint32(l)+12))
	v = *(*int32)(unsafe.Add(a, uint32(o+(K|n)<<2)))
	if v == -1 {
		goto m
	}
	p = v + o
	w = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if w == l1 {
		r = p
		goto g
	}
	g = p
	h = w
n:
	L = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if L != n {
		goto d
	}
	if h == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if x != N {
		goto d
	}
	O = Fn28009(m, h+16, l1+16, x)
	a = m.M
	if O == 0 {
		r = g
		goto g
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if y == -1 {
		goto o
	}
	q = y + o
	z = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if z != l1 {
		g = q
		h = z
		goto n
	}
	r = q
g:
	i = r
h:
	if i == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if P == 0 {
		goto p
	}
	A = l0 - 8
	S = m.G0
	B = S - 16
	m.G0 = B
	T = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if T != 0 {
		goto q
	}
r:
	D = 0
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if U != 0 {
		c = D
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if V == 0 {
		c = D
		goto a
	}
	c = -1
a:
	m.G0 = B + 16
	if c == 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ac&33554431 == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	if G&65280 != 0 {
		goto s
	}
t:
	af = *(*int32)(unsafe.Add(a, _consts[21]))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ai = Fn10072(m, c, b+16, int32(uint32(ah)>>31))
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai != 0 {
		goto u
	}
	Fn11805(m, b+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	f = 25638072
c:
	m.G0 = b + 32
	return f
f:
	as = Fn11562(m, l0, l1, l2, l3)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	f = as
	goto c
k:
	I = Fn11774(m, l1)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = J
	goto l
m:
	i = 0
	goto h
o:
	i = 0
	goto h
p:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	Fn11878(m, 0, 9032815, b)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		f = 25638072
		goto c
	}
b:
	return 0
i:
	ap = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, A, l2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	f = l2
	goto c
v:
	e = *(*int32)(unsafe.Add(a, uint32(C)))
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if j&14 == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, _consts[43]))
	if E == 0 {
		goto w
	}
	k = E
x:
	X = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if X == k {
		goto e
	}
	if j&8 != 0 {
		goto y
	}
z:
	if j&4 != 0 {
		goto A
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	ab = Fn11551(m, aa, k)
	a = m.M
	if ab == 0 {
		goto j
	}
e:
	c = e
	goto a
q:
	C = Fn11331(m, d+88, l1)
	a = m.M
	if C != 0 {
		goto v
	}
	goto r
j:
	c = -1
	goto a
w:
	W = Fn10033(m)
	a = m.M
	k = W
	goto x
y:
	F = Fn11550(m, k, d, l1)
	a = m.M
	if F != 0 {
		goto B
	}
	if j&1 != 0 {
		goto e
	}
	goto z
B:
	c = F
	goto a
A:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if Y != d {
		c = 0
		goto a
	}
	goto j
s:
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ae + 1
	goto t
u:
	ak = *(*int32)(unsafe.Add(a, uint32(s)+4))
	al = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, A, b+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	Fn11805(m, b+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	f = l2
	goto c
}
func Fn4261(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, d, h, i, j, k, l, b, n, o, p, q, r, s, e int32
	var t, u, f, v, w, x, y int32
	_ = x
	base.MemoryFill(m, int32(25545760), int32(0), int32(304))
	c = Fn9441(m, 32792)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 140737488355328
	*(*int64)(unsafe.Add(a, uint32(c))) = 644245094401
	*(*int32)(unsafe.Add(a, _consts[44])) = c
	d = Fn11257(m, 25637252, 8843959, 12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+84))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+76)))
	Fn11412(m, 22752256, i, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if l != 1 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[46]))
	n = Fn28015(m, b, 8729724)
	a = m.M
	if n == 0 {
		goto b
	}
	o = Fn28015(m, b, 8596561)
	a = m.M
	if o == 0 {
		goto b
	}
	p = Fn28015(m, b, 8730510)
	a = m.M
	if p == 0 {
		goto b
	}
	q = Fn28015(m, b, 8730501)
	a = m.M
	if q != 0 {
		goto c
	}
b:
	Fn11872(m, 2, 8900961, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if s != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[46]))
	t = Fn28015(m, e, 8729724)
	a = m.M
	if t != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, _consts[48])) = 9089919
	f = 0
	*(*uint8)(unsafe.Add(a, _consts[49])) = uint8(f)
	Fn11523(m, 25641804, f, 3182)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		return 0
	}
a:
	return 0
d:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if w != 0 {
		goto g
	}
h:
	return 0
e:
	u = Fn28015(m, e, 8767405)
	a = m.M
	if u != 0 {
		goto d
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	x = 25648840
	y = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[52])) = y
	*(*int32)(unsafe.Add(a, _consts[51])) = 3183
	goto h
}
func Fn4313(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, g, d, h, c, i, j, k, b, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F int32
	if l0 <= 0 {
		goto b
	}
	if l2 == 0 {
		goto b
	}
	e = Fn11261(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if g == 10 {
		goto c
	}
	c = l2
d:
	Fn11806(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	b = c
e:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9577(m, b, 8634180, 5, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn9577(m, b, 8634146, 5, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9577(m, b, 8867211, 4, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	switch l0 - 4 {
	case 0, 3, 4, 7:
		goto f
	default:
	case 6, 8:
		goto g
	case 13:
		goto h
	case 25:
		goto i
	}
b:
	return
a:
	return
j:
	j = Fn9646(m, d, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	b = d + 8
	goto e
c:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h != 0 {
		goto j
	}
	c = d + 8
	goto d
i:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	Fn9577(m, b, 8885974, 4, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
f:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn9577(m, b, 8619772, 4, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
g:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn9577(m, b, 8891283, 3, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn9577(m, b, 8890990, 3, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn9577(m, b, 8498271, 6, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn9577(m, b, 8891283, 3, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn9577(m, b, 8890990, 3, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
}
func Fn4349(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, f, p, q, h, g, r, s, t, u, i, j, b, c, v, k int32
	var w, x, l, d, e, y, n, z int32
	o = m.G0
	f = o - 16
	m.G0 = f
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(h-8)))
	r = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if r == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if i != 0 {
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	if x == 0 {
		goto f
	}
	l = g + 32
	d = Fn28022(m, l)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	n = e + 16
	if d != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(d+n))) = uint8(z)
a:
	m.G0 = f + 16
	return
c:
	Fn9528(m)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto a
	}
b:
	return
d:
	s = *(*int32)(unsafe.Add(a, uint32(h)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = t + 16
	Fn11878(m, 0, 8895041, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
e:
	j = i + 8
	b = Fn28022(m, j)
	a = m.M
	c = Fn9490(m, b&-8+24)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	k = c + 16
	if b != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(b+k))) = uint8(w)
	goto a
i:
	base.MemoryCopy(m, k, j, b)
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
g:
	base.MemoryCopy(m, n, l, d)
	goto h
}
func Fn4464(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, n, o, f, b, p, q, r, s, t, u, v, g, d, w int32
	var h, x, y, z, A, B, i, C, j, D, E, k, e, F, G, H int32
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(f-8)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, _consts[53])))
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(t)
	u = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v != 0 {
		goto g
	}
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	i = Fn27208(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if i != 0 {
		goto i
	}
	e = 0
	Fn4470(m, b, e, 7, e, e, 8979600, 1144)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn28015(m, b+32, 9211274)
	a = m.M
	if G != 0 {
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 32
	return
e:
	Fn9528(m)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	return
f:
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 16
	Fn11878(m, 0, 8895041, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
g:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	h = w - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h == g {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y&-1008 != 0 {
		goto d
	}
	Fn11215(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto h
k:
	Fn11600(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	j = Fn11854(m, 0, 8433263, c+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	E = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if E&64 != 0 {
		goto l
	}
	k = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	goto b
l:
	k = 6
	goto m
j:
	Fn4332(m, b, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, z, d, q, r, A, B, f, C, s, t, D, g, h, i, u int32
	var v, w, j, x, k, c, E, l, F, G, H, y, I, J, n, e int32
	var o, K, b int32
	_ = I
	p = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	if l6 != 0 {
		goto f
	}
g:
	if l2 == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	f = Fn4882(m, l0, l1, l2+16, B, l6)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if f == 0 {
		goto i
	}
	s = 1
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if D != l1 {
		e = s
		goto d
	}
	g = 0
	if l1 == g {
		k = g
		goto e
	}
	h = t + 16
	i = l0
	u = l1
j:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if v == w {
		goto k
	}
	k = v - w
e:
	if k != 0 {
		e = s
		goto d
	}
	c = f
l:
	if l3 != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if E != 0 {
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c)+228)))
	if l&8 != 0 {
		goto a
	}
	if l&64 == 0 {
		goto m
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if G != 1 {
		goto a
	}
n:
	H = Fn11258(m, c+36, 8629929, 14)
	a = m.M
	if H != 0 {
		goto a
	}
	y = -1
	if l6 == 0 {
		b = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	I = Fn11852(m, l6, 0, 8779440, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	b = y
b:
	m.G0 = d + 16
	return b
f:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 0
	goto g
d:
	if l5 != 0 {
		goto o
	}
p:
	o = -1
	if base.B2i32(e == 0)|int32(uint32(l4&8)>>3) != 0 {
		b = o
		goto b
	}
	if l6 == 0 {
		b = o
		goto b
	}
	Fn9443(m, l6)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	b = o
	goto b
h:
	q = 0
	r = Fn4882(m, l0, l1, q, q, l6)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if r != 0 {
		c = r
		goto l
	}
	e = p
	goto d
c:
	return 0
i:
	e = p
	goto d
k:
	j = 1
	x = u - j
	if x != 0 {
		h = h + j
		i = i + j
		u = x
		goto j
	}
	k = g
	goto e
a:
	n = 0
	if l5 == n {
		b = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = c
	b = n
	goto b
m:
	if l&32 == 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if F&1 != 0 {
		goto n
	}
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	goto p
}
func Fn4878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, s, t, l, n, i, g, u, v, e, w, x, o, y, c, p int32
	var b, q, z, A, B, C, D, h, E, F, G, r, f, H, d, I int32
	var J, K, j int32
	k = Fn4876(m, l0, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if k == 0 {
		goto f
	}
	if l2 != 0 {
		goto g
	}
	b = l0
h:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+106)))
	if q&8 != 0 {
		j = 0
		goto d
	}
	if q&256 != 0 {
		goto i
	}
	r = b + 56
j:
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	switch l1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
		d = 0
	}
c:
	if d < f {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I+f < d {
		j = -1
		goto d
	}
	J = Fn9253(m, k, d, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = J
d:
	return j
a:
	return 0
f:
	return -1
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if t == 0 {
		c = l0
		goto b
	}
	l = l0
	n = l0
o:
	i = 0
	g = Fn4875(m, l)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if g == 0 {
		c = i
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+92))
	if v == 0 {
		goto p
	}
	e = Fn4875(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if e == 0 {
		c = i
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if x == 0 {
		goto q
	}
	o = Fn4875(m, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if o != e {
		l = e
		n = o
		goto o
	}
	c = i
b:
	if c != 0 {
		goto r
	}
	p = l0
s:
	b = p
	goto h
p:
	c = g
	goto b
q:
	c = e
	goto b
r:
	p = c
	goto s
i:
	z = *(*int32)(unsafe.Add(a, _consts[56]))
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	B = *(*int32)(unsafe.Add(a, uint32(A)+224))
	C = *(*int32)(unsafe.Add(a, uint32(z+B*12)+8))
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	h = C + D<<3
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if E != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if F != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = G
e:
	r = h + 4
	goto j
k:
	d = f
	goto c
l:
	d = f
	goto c
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	d = H + f
	goto c
n:
	return -1
}
func Fn4920(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, c, q, g, r, e, s, d, t, u, v, w, x, h, i, y int32
	var j, k, z, A, B, l, b, C, D, n, o, E, F, f, G, H int32
	var I int32
	_ = H
	p = m.G0
	c = p - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 1 {
		goto f
	}
	d = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch t - 4 {
	case 0:
		goto g
	default:
	case 5:
		goto h
	}
	w = Fn9553(m, d, c+28, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		goto i
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if h == 10 {
		goto j
	}
	j = d
	k = h
k:
	switch k&255 - 2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	case 7:
		goto s
	case 8, 9, 13, 15:
		goto t
	case 10:
		goto u
	case 11:
		goto v
	case 12:
		goto w
	case 14:
		goto x
	case 16:
		goto y
	case 17:
		goto z
	default:
		l = 8710982
	}
A:
	b = l
a:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	Fn8929(m, 0, 2, 8681814, c+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D != 4 {
		goto B
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	f = n
d:
	if 0 <= f {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	Fn8929(m, 0, 2, 8959761, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	*(*int32)(unsafe.Add(a, _consts[57])) = 8
c:
	m.G0 = c + 32
	return
f:
	g = 1
	Fn9529(m, g, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	e = 0
	Fn9530(m, 1, e, e, e, e)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto c
	}
b:
	return
e:
	H = 25711524
	*(*int32)(unsafe.Add(a, _consts[16])) = 59
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[57])) = I
	goto c
i:
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = F
	goto d
B:
	o = Fn11642(m, d, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	f = o
	goto d
h:
	u = Fn4921(m, d, c+28)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
y:
	l = 8705109
	goto A
m:
	b = 8780740
	goto a
l:
	b = 8800673
	goto a
t:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	b = 8493992
	goto a
x:
	b = 8896023
	goto a
w:
	b = 8891287
	goto a
q:
	b = 8414685
	goto a
v:
	b = 8839066
	goto a
u:
	b = 8839331
	goto a
s:
	b = 8869551
	goto a
p:
	b = 8758555
	goto a
o:
	b = 8494133
	goto a
n:
	b = 8459864
	goto a
r:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b = B + 16
	goto a
j:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	j = i + 8
	k = y
	goto k
}
func Fn5346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, w, b, x, l, y, f, z, A, n, o, B, p, q, C, g int32
	var h, i, j, D, d, r, E, F, G, s, H, t, I, e, u, J int32
	var K, v, L, N, k int32
	c = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 2 {
		goto f
	}
	f = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto g
	}
	n = 1
	o = Fn9547(m, f, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o != 0 {
		p = o
		goto b
	}
	g = f
	h = 4
	i = n
	j = 9
c:
	Fn9530(m, j, i, 0, h, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = -1
d:
	m.G0 = b + 16
	return k
h:
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if r == 0 {
		k = -1
		goto d
	}
	E = Fn28022(m, l2)
	a = m.M
	Fn5445(m, b, r+1, l2, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn5486(m, b, p, l1, l6)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if s != 0 {
		goto i
	}
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l5))) = N
	k = 0
	goto d
f:
	l = 2
	Fn9529(m, l, l)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		g = c
		h = c
		i = c
		j = 1
		goto c
	}
a:
	return 0
b:
	q = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C == 7 {
		goto h
	}
	g = q
	h = 6
	i = 2
	j = 9
	goto c
g:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	p = A
	goto b
i:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l3 != 0 {
		goto k
	}
	t = 0
l:
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = I
	u = s
m:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if J != 0 {
		goto n
	}
e:
	v = u - 1
	if v != 0 {
		e = e + (H<<1&8 ^ 24)
		u = v
		goto m
	}
	goto j
k:
	t = l1
	goto l
n:
	Fn5483(m, b, e, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var c, k, a, d, l, n, o, e, f, g, h, p, q, r, s, t int32
	var i, j int32
	c = 0
	k = m.G0
	a = k - 96
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+84)) = c
	d = -1
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = d
	*(*uint8)(unsafe.Add(b, uint32(a)+79)) = uint8(c)
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a - -64))) = a + 79
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = a + 92
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 88
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = a + 84
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = a + 80
	n = Fn9565(m, l, 8992971, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != -1 {
		goto b
	}
	j = d
c:
	m.G0 = a + 96
	return j
a:
	return 0
b:
	e = *(*int32)(unsafe.Add(b, uint32(a)+80))
	f = *(*int32)(unsafe.Add(b, uint32(a)+84))
	g = *(*int32)(unsafe.Add(b, uint32(a)+88))
	h = *(*int32)(unsafe.Add(b, uint32(a)+92))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(a)+79)))
	if p == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = h
	s = Fn5476(m, l1, l4, l2, 9024099, 8937445, a+32)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = s
e:
	*(*int32)(unsafe.Add(b, uint32(l3))) = i
	j = 0
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(a+20))) = 3
	*(*int32)(unsafe.Add(b, uint32(a+16))) = 9028390
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(a))) = h
	q = Fn5476(m, l1, l4, l2, 9024099, 8554250, a)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = q
	goto e
}
func Fn5408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.M
	var i, a, c, j, k, l, d, n, e, o, p, q, r, s, t, u int32
	var v, w, x, y, f, z, A, g, B, C, D, h int32
	i = m.G0
	a = i - 80
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 0
	c = -1
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a+16))) = a + 52
	*(*int32)(unsafe.Add(b, uint32(a+20))) = a + 40
	*(*int32)(unsafe.Add(b, uint32(a+24))) = a + 36
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 60
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 48
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 56
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = a + 44
	k = Fn9565(m, j, 8702508, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto b
	}
	h = c
c:
	m.G0 = a + 80
	return h
a:
	return 0
b:
	if l3 != 0 {
		goto d
	}
	d = 4
e:
	n = *(*int32)(unsafe.Add(b, uint32(a)+36))
	if n < 0 {
		goto f
	}
	e = d
g:
	o = Fn28022(m, l2)
	b = m.M
	Fn5445(m, a - -64, e, l2, o)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(a)+60))
	r = *(*int32)(unsafe.Add(b, uint32(a)+48))
	Fn5485(m, a - -64, q, r, l1, l6)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(a)+56))
	u = *(*int32)(unsafe.Add(b, uint32(a)+44))
	Fn5446(m, a - -64, t, u)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(a)+52))
	x = *(*int32)(unsafe.Add(b, uint32(a)+40))
	Fn5446(m, a - -64, w, x)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+36))
	if 0 <= f {
		goto h
	}
i:
	C = *(*int32)(unsafe.Add(b, uint32(a)+64))
	*(*int32)(unsafe.Add(b, uint32(l4))) = C
	D = *(*int32)(unsafe.Add(b, uint32(a)+68))
	*(*int32)(unsafe.Add(b, uint32(l5))) = D
	h = 0
	goto c
d:
	d = 5
	goto e
f:
	e = 3
	goto g
h:
	if l3 != 0 {
		goto j
	}
	g = f
k:
	Fn5481(m, a - -64, g)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto i
j:
	Fn5446(m, a - -64, 9024139, 5)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(a)+36))
	g = A
	goto k
}
func Fn5429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, u, b, j, v, e, w, x, k, l, y, n, o, p, q, r int32
	var s, z, f, g, h, i, A, c, B, C, D, E, F, G, t int32
	d = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&-2 != 2 {
		goto e
	}
	e = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 6 {
		goto f
	}
	k = 1
	l = Fn9547(m, e, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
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
	Fn9530(m, i, g, 0, h, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	t = -1
g:
	m.G0 = b + 16
	return t
b:
	Fn5445(m, b, c|2, 9045699, 6)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn5486(m, b, n, l1, l4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn5483(m, b, l0 - -64, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = G
	t = 0
	goto g
j:
	c = base.B2i32(s != 0)
	goto b
k:
	c = 0
	goto b
e:
	Fn9529(m, 2, 3)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		f = d
		g = d
		h = d
		i = 1
		goto d
	}
a:
	return 0
c:
	if j == 2 {
		c = 0
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if o == 3 {
		c = 1
		goto b
	}
	p = 2
	if o == p {
		goto k
	}
	q = 3
	r = l0 + 80
	s = Fn9550(m, r, q)
	a = m.M
	z = m.ExcPending
	if z != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	n = x
	goto c
h:
	Fn5446(m, b, 9050932, 10)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = -559038242
	goto i
}
func Fn5434(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, r, c, d, s, g, h, t, u int32
	var v, e, f, w, i, x int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	l = Fn9565(m, k, 8580701, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+108))
	if o != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = Fn9490(m, e&-8+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	i = f + 16
	if e != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(e+i))) = uint8(x)
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	p = Fn5478(m, l2, b+12, b+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = Fn9490(m, c&-8+24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c+g))) = uint8(h)
	if p == h {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
g:
	base.MemoryCopy(m, g, r, c)
	goto h
e:
	base.MemoryCopy(m, i, v, e)
	goto f
}
func Fn5462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, f, d, l, n, c, e, o, h, p, q, r, s, g, t int32
	var i, u, v, w, x, y, z, j int32
	_ = x
	k = m.G0
	b = k - 32
	m.G0 = b
	if 0 < l2 {
		goto e
	}
f:
	m.G0 = b + 32
	return
e:
	f = 0
g:
	d = Fn5463(m, l0, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	switch l3 - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto b
	default:
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 2 <= uint32(c) {
		goto k
	}
	if c == 0 {
		goto l
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	s = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[15])))
	g = s
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if t&64 != 0 {
		goto m
	}
	i = 262
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
o:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = Fn11309(m, w, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
p:
	j = f + 1
	if l2 != j {
		f = j
		goto g
	}
	goto f
a:
	return
h:
	Fn9593(m, l1, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto p
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5464(m, l0, d, u, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto o
i:
	if f&1 == 0 {
		goto b
	}
	goto c
j:
	if f&1 == 0 {
		goto c
	}
	goto b
k:
	e = Fn9493(m, c, 1, 24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	h = e + 16
	if c != 0 {
		goto q
	}
r:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c+h))) = uint8(p)
	g = e
	goto d
q:
	base.MemoryCopy(m, h, d, c)
	goto r
l:
	q = *(*int32)(unsafe.Add(a, _consts[58]))
	g = q
	goto d
m:
	i = 6
	goto n
}
func Fn5540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, b, j, k, l, e, n, o, p, d, q, h, r, f, s, t int32
	var u, v, g, w, x, y, z, A, B, C, D, E, F, G, c int32
	var H int64
	_ = z
	i = m.G0
	b = i - 32
	m.G0 = b
	switch l4 + 559038242 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	default:
	}
	if l4 != 0 {
		goto g
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+158)))
	k = Fn5469(m, l1, l2, 0, j, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
b:
	m.G0 = b + 32
	return c
g:
	F = Fn5542(m, l1, l2, l3, 4163)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = F
	goto b
f:
	D = Fn5542(m, l1, l2, l3, 4162)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = D
	goto b
e:
	B = Fn5468(m, b, l1, l2, l3, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
	goto b
d:
	f = Fn5463(m, l2, b+28)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5464(m, l2, f, t, b+8)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 0
i:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if w == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	z = Fn11309(m, y, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = g
	goto b
c:
	e = Fn5463(m, l2, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e != 0 {
		goto k
	}
	d = 0
l:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if q == 0 {
		goto m
	}
	Fn9593(m, l3, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
n:
	c = d - 1
	goto b
a:
	return 0
k:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	Fn9443(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = base.B2i32(o == 43)
	goto l
m:
	if d != 0 {
		goto o
	}
	h = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	goto n
o:
	h = 3
	goto p
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	g = -1
	goto i
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	H = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = H
	c = g
	goto b
}
func Fn5598(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, x, k, y, z, l, A, B, e, f, n, o, C int32
	var g, h, p, i, q, D, E, F, r, c, d, G, H, s, I, j int32
	var J, t, K int32
	u = m.G0
	b = u - 32
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	x = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if w == 8 {
		goto c
	}
	k = 0
d:
	y = Fn9566(m, v, k, 9042823, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	if y == -1 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if A == 8 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = b + 32
	return
c:
	k = l0 + 16
	goto d
e:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if n < o {
		goto j
	}
k:
	c = 0
l:
	if c == 0 {
		goto m
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if G != 10 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if t&65280 == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	goto a
g:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	e = *(*int32)(unsafe.Add(a, uint32(B-8)))
	if e != 0 {
		goto i
	}
	goto h
j:
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = C
	h = n
	p = o
o:
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if i != f {
		goto p
	}
q:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = F - h
	goto l
b:
	r = p - 1
	if r != 0 {
		g = g + 4
		h = h - 16
		p = r
		goto o
	}
	goto k
p:
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if q != D {
		goto b
	}
	E = Fn28009(m, f+16, i+16, q)
	a = m.M
	if E != 0 {
		goto b
	}
	goto q
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
n:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if s&65280 == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
	goto a
}
func Fn5925(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, b, f, o, g, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, c, h, C, i, D, e, E, F, G, d, j, H, k int32
	var I, J int32
	var K int64
	_ = E
	Fn5926(m, l0, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(n)+108))
	if b == 0 {
		goto b
	}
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
		goto f
	}
	Fn9443(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn5442(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn9443(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn11320(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	Fn11320(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[61])))
	if c == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h&64 != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	i = C - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	if h&128 != 0 {
		goto g
	}
	Fn9443(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[62])))
	if e == 0 {
		goto d
	}
	K = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[63])))
	if K != 0 {
		goto h
	}
	d = e
i:
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j&64 != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	k = H - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	if j&128 != 0 {
		goto j
	}
	Fn9443(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	if l1 != 0 {
		goto k
	}
e:
	return
a:
	return
f:
	Fn28045(m, b)
	a = m.M
	goto b
g:
	Fn28045(m, c)
	a = m.M
	goto c
h:
	E = Fn11316(m, 25638516, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[62])))
	d = G
	goto i
j:
	Fn28045(m, d)
	a = m.M
	goto d
k:
	Fn9443(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn6360(m *base.Module) {
	a := m.M
	var e, l, b, f, n, o, c, p, g, q, h, r, s, t, u, i int32
	var v, w, x, d, y, z, j, A, k, B, C int32
	var D, E, F, G int64
	_ = B
	e = 0
	l = m.G0
	b = l - 1264
	m.G0 = b
	base.MemoryFill(m, b+560, e, int32(144))
	f = *(*int32)(unsafe.Add(a, _consts[64]))
	if f == e {
		goto b
	}
	n = Fn12073(m, f, b+560)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	D = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+39)) = D
	E = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	c = b + 704
	F = *(*int64)(unsafe.Add(a, uint32(b+648)))
	p = Fn27849(m, F, c)
	a = m.M
	if p < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 24460886
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	g = c
d:
	if g == 0 {
		goto e
	}
	h = b + 32 | 15
	r = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = r
	G = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b+20))) = base.I64_rotl(G, int64(32))
	s = *(*int32)(unsafe.Add(a, uint32(b)+716))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	t = *(*int32)(unsafe.Add(a, uint32(b)+724))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 1900
	u = *(*int32)(unsafe.Add(a, uint32(b)+728))
	i = 2
	v = *(*int32)(unsafe.Add(a, uint32(u<<(uint(i)%32))+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = *(*int32)(unsafe.Add(a, uint32(b)+720))
	x = *(*int32)(unsafe.Add(a, uint32(w<<(uint(i)%32))+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	d = Fn9114(m, b+752, 512, 9026400, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
g:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(h+d))) = uint8(z)
h:
	j = b + 32
	A = Fn28022(m, j)
	a = m.M
	k = 1
	B = Fn9100(m, j, A, k, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = b + 1264
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, _consts[16])) = 61
	g = 0
	goto d
e:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(q)
	goto h
f:
	base.MemoryCopy(m, h, b+752, d)
	goto g
}
func Fn6365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var r, h, c, s, i, t, u, v, w, x, y, d, z, j, A, B int32
	var k, l, C, e, n, o, p, D, f, q, g, E, F, G, H, b int32
	r = m.G0
	h = 16
	c = r - h
	m.G0 = c
	if l5 != h {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if s&1 == 0 {
		goto d
	}
	i = 0
	Fn11878(m, i, 8689981, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	b = -1
a:
	m.G0 = c + 16
	return b
d:
	u = *(*int32)(unsafe.Add(a, _consts[69]))
	if u == 2 {
		goto f
	}
	if l5 == 8 {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if w&1 == 0 {
		goto e
	}
	Fn6320(m, 8462171)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		b = -1
		goto a
	}
b:
	return 0
f:
	Fn6322(m, 2, 8776889)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	b = -1
	goto a
e:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l1 + 16
	z = Fn28022(m, d)
	a = m.M
	if y != z {
		goto g
	}
	switch l5 - 16 {
	case 0, 16:
		goto h
	default:
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2+l3))) = l1
	b = 0
	goto a
g:
	j = -1
	if l5 == 8 {
		b = j
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	Fn8929(m, 0, 2, 8540894, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	b = j
	goto a
h:
	k = 59
	l = Fn28014(m, d, k)
	a = m.M
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if C == k {
		goto i
	}
	e = 0
j:
	if e != 0 {
		goto k
	}
	g = d
l:
	E = *(*int32)(unsafe.Add(a, _consts[72]))
	if E == 0 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if F == 0 {
		goto c
	}
	G = Fn8912(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G != 0 {
		b = -1
		goto a
	}
	goto c
i:
	e = l
	goto j
k:
	n = e + 1
	o = 59
	p = Fn28014(m, n, o)
	a = m.M
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if D == o {
		goto m
	}
	f = 0
n:
	if f != 0 {
		goto o
	}
	q = n
p:
	g = q
	goto l
m:
	f = p
	goto n
o:
	q = f + 1
	goto p
}
func Fn6372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, b, i, e, j, k, l, n, o, f, p, q, d, r, s, t int32
	var u, g, v, w, x, y, z, c int32
	h = m.G0
	b = h - 32
	m.G0 = b
	if l5 != 16 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if i&1 == 0 {
		goto c
	}
	e = 0
	Fn11878(m, e, 8689981, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = -1
b:
	m.G0 = b + 32
	return c
c:
	k = *(*int32)(unsafe.Add(a, _consts[69]))
	if k == 2 {
		goto f
	}
	if l5 == 8 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if n&1 == 0 {
		goto d
	}
	Fn6320(m, 8462171)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		c = -1
		goto b
	}
a:
	return 0
f:
	Fn6322(m, 2, 8776889)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = -1
	goto b
d:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	p = int32(*(*int8)(unsafe.Add(a, uint32(l1)+16)))
	if 57 < p {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = 0
	r = Fn11638(m, l1+16, q, b+28, d, d, b+24, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 4 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if t == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1073741822
	Fn8929(m, 0, 2, 8959629, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = -1
	goto b
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 1073741823 <= uint32(w) {
		goto h
	}
	y = Fn11434(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
	goto b
e:
	g = 0
	Fn8929(m, g, 2, 8459755, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = -1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1073741822
	Fn8929(m, 0, 2, 8959629, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = -1
	goto b
}
func Fn6483(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, R, S, T, U, V, k, q, r, s, W, c, t, X, Y int32
	var Z, g, aa, ab, d, e, ac, u, ad, ae, v, af, ag, ah, l, w int32
	var h, n, x, y, z, o, f, ai, A, B, aj, i, C, D, ak, E int32
	var F, al, G, H, p, I, J, j, K, L, am, N, O, P int32
	_ = Y
	Q = m.G0
	b = Q - 16
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	S = Fn9565(m, R, 8389974, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == -1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if q == 10 {
		goto d
	}
	c = k
	t = q
e:
	if t&255 != 6 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aa != 0 {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e = Fn9490(m, d&-8+24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	u = e + 16
	if d != 0 {
		goto i
	}
j:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(d+u))) = uint8(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if ae != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	l = ah
m:
	w = l + 16
	h = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = 0
	if h == n {
		goto b
	}
	x = h & 3
	y = 1
	if 4 <= uint32(h) {
		goto n
	}
	I = y
	J = n
o:
	j = w + J
	K = I
	L = x
p:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	N = K + am
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(N)
	O = 1
	P = L - O
	if P != 0 {
		j = j + O
		K = int32(uint32(N) >> 8)
		L = P
		goto p
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn6481(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	s = r + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	W = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	c = s
	t = W
	goto e
f:
	X = *(*int32)(unsafe.Add(a, _consts[73]))
	Y = Fn9987(m, X, 8918072, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
g:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(ab) < 2 {
		l = g
		goto m
	}
	goto h
i:
	base.MemoryCopy(m, u, g+16, d)
	goto j
k:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = af - 1
	goto l
n:
	z = y
	o = n
q:
	f = w + o
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	A = z + ai
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(A)
	B = f + 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	i = 8
	C = aj + int32(uint32(A)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(C)
	D = f + 2
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	E = ak + int32(uint32(C)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(E)
	F = f + 3
	al = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	G = al + int32(uint32(E)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(G)
	H = int32(uint32(G) >> (uint(i) % 32))
	p = o + 4
	if h&-4 != p {
		z = H
		o = p
		goto q
	}
	if x == 0 {
		goto b
	}
	I = H
	J = p
	goto o
}
func Fn6552(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, r, s, e, t, u, v, w, x, c, y, z int32
	var A, d, B, f, C, g, D, h, i, E, j, F, k, G, l int32
	n = m.G0
	b = n - 32
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	p = Fn9565(m, o, 8514543, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e != t {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	x = m.G0
	c = x - 16
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(z)
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(A)
	if e != 0 {
		goto f
	}
b:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = G + (l + l) - 1
c:
	m.G0 = b + 32
	return
a:
	return
d:
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn6481(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
e:
	u = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn9541(m, u, 1, 8737624, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
f:
	d = e - 1
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(C+d))))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(D+d))))
	i = 8
	E = B | f&int32(uint32(g-h)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(E)
	j = 1
	F = f & int32(uint32(g^h-j)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(F)
	k = d - j
	if k != -1 {
		d = k
		goto g
	}
	goto b
	goto b
}
func Fn6862(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, w, f, e, x, g, y, z, A, B, C, h, k, D, E, i int32
	var F, G, H, l, I, n, J, o, K, p, q, b, L, r, s, N int32
	var O, c, d, j, P, Q, R, S, T, t, U, u int32
	_, _ = F, R
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = Fn11544(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = f - 16
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+24))
	A = Fn11264(m, y+z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < C {
		goto e
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if o != 0 {
		goto g
	}
h:
	return
d:
	Fn9528(m)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return
	}
a:
	return
e:
	h = 0
	k = 0
i:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(f-12)))
	i = E + h
	F = Fn11308(m, D, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i+9))))
	if H != 0 {
		goto j
	}
k:
	n = k + 1
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if n < J {
		h = h + 16
		k = n
		goto i
	}
	goto f
j:
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = I + 1
	goto k
g:
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	p = o
	q = 0
	b = K
l:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if L&4 != 0 {
		goto m
	}
	r = b + 24
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if N != 12 {
		c = b
		d = s
		j = r
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	c = O
	d = s
	j = r
c:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if P == 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = Fn11292(m, Q, d, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if T == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = U + 1
b:
	u = p - 1
	if u != 0 {
		p = u
		q = d
		b = j
		goto l
	}
	goto h
m:
	c = b
	d = q
	j = b + 16
	goto c
}
func Fn6864(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, v, i, f, w, g, x, b, y, z, d, A, B, C, j, c int32
	var k, l, n, o, p, D, q, r, E, s, F, h, G, H, e, t int32
	var I int32
	var J int64
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = i - 12
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
	return
c:
	Fn9528(m)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		return
	}
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I + (e - t)
	return
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = h + d
	t = H
	goto b
d:
	g = i - 16
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	b = Fn11264(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	Fn11270(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if A <= 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	j = 0
	c = j
	k = j
	l = C
g:
	n = c + l
	J = *(*int64)(unsafe.Add(a, uint32(n)))
	o = c + (B + d<<4)
	p = 8
	D = *(*int32)(unsafe.Add(a, uint32(n+p)))
	*(*int32)(unsafe.Add(a, uint32(o+p))) = D
	*(*int64)(unsafe.Add(a, uint32(o))) = J
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = q + c
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r+9))))
	if E != 0 {
		goto h
	}
i:
	h = k + 1
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if h < G {
		c = c + 16
		k = h
		l = q
		goto g
	}
	goto e
f:
	e = d
	t = d
	goto b
h:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
	goto i
}
func Fn7283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, l, n, o, f, p, q, r, g, h, b, i, s, t, c, d int32
	var u, e, j int32
	k = *(*int32)(unsafe.Add(a, _consts[21]))
	if k != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, _consts[75]))
	if h != 0 {
		goto g
	}
h:
	if l1 == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b == 0 {
		goto c
	}
	switch l5 - 2 {
	case 0, 6:
		c = b
		goto d
	case 1, 2, 3, 4, 5:
		goto i
	default:
	}
	if l5 == 64 {
		c = b
		goto d
	}
i:
	i = 0
	Fn8929(m, i, 8192, 8912387, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = t
d:
	d = Fn9441(m, c+1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto j
	}
k:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(e+d))) = uint8(j)
	return j
b:
	return 0
f:
	l = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if l != 0 {
		goto l
	}
m:
	if l1 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if o == 0 {
		goto b
	}
	switch l5 - 2 {
	case 0, 6:
		goto e
	case 1, 2, 3, 4, 5:
		goto n
	default:
	}
	if l5 == 64 {
		goto e
	}
n:
	f = 0
	Fn8929(m, f, 8192, 8912387, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, _consts[76])) = l1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if q&64 != 0 {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
	g = 262
p:
	*(*int32)(unsafe.Add(a, _consts[74])) = g
	return 0
l:
	Fn11805(m, 25553896)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, _consts[74])) = 0
		goto m
	}
a:
	return 0
o:
	g = 6
	goto p
g:
	Fn28045(m, h)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, _consts[75])) = 0
	goto b
j:
	base.MemoryCopy(m, d, l1+16, e)
	goto k
}
func Fn7557(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, B, c, e, l, C, f, D, E, n, o, F, p, g, G, H int32
	var q, I, J, h, r, s, t, K, i, j, k, u, v, w, x, L int32
	var N, d, O, y, z, P, Q, A int32
	b = 0
	B = m.G0
	c = B - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 11
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(e-4) <= 4294967292 {
		goto f
	}
	f = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 6 {
		goto g
	}
	n = 1
	o = Fn9547(m, f, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if o != 0 {
		p = o
		goto c
	}
	i = f
	j = n
	k = 4
d:
	u = 9
	v = i
	w = k
	x = j
h:
	Fn9530(m, u, x, 0, w, v)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
i:
	m.G0 = c + 16
	return
b:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d != 0 {
		goto j
	}
	y = 0
k:
	z = Fn7549(m, p, 1, O, y)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	Q = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if Q&64 != 0 {
		goto l
	}
	A = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	goto i
n:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	d = N
	goto b
f:
	l = 1
	Fn9529(m, l, 3)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		u = l
		v = b
		w = b
		x = b
		goto h
	}
a:
	return
c:
	if e == 1 {
		d = b
		goto b
	}
	g = l0 - -64
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 4 {
		goto o
	}
	q = 2
	I = Fn9553(m, g, c+12, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto e
	}
	i = g
	j = q
	k = 0
	goto d
g:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	p = E
	goto c
e:
	if e != 3 {
		d = b
		goto b
	}
	h = l0 + 80
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if r == 6 {
		goto n
	}
	if r == 1 {
		d = b
		goto b
	}
	s = 3
	t = Fn9547(m, h, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if t != 0 {
		d = t
		goto b
	}
	i = h
	j = s
	k = 5
	goto d
o:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	goto e
j:
	y = d + 16
	goto k
l:
	A = 6
	goto m
}
func Fn7581(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, F, b, u, G, H, l, v, I, e, h, c, J, d, K, L int32
	var N, O, w, n, P, x, i, Q, y, j, k, R, S, o, z, T int32
	var A, B, U, C, D, V, p, q, r, E, s, t, W, f int32
	g = 0
	F = m.G0
	b = F - 16
	m.G0 = b
	if l1 != 0 {
		goto f
	}
g:
	u = 0
	G = Fn9253(m, l0, u, u)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		f = g
		goto b
	}
	l = 0
	v = Fn9249(m, l0, l, l, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if v == 0 {
		f = g
		goto b
	}
	e = v
	h = g
	c = g
h:
	J = *(*int32)(unsafe.Add(a, _consts[77]))
	if J != 0 {
		C = h
		D = c
		goto c
	}
	d = Fn9499(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 12
	L = Fn27986(m, e, 8956006, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 2 {
		j = h
		k = c
		goto d
	}
	O = Fn28022(m, d)
	a = m.M
	w = Fn28010(m, d, 95, O+1)
	a = m.M
	if w != 0 {
		goto i
	}
	n = d
j:
	P = Fn28015(m, 8738386, n)
	a = m.M
	if P == 0 {
		goto k
	}
	i = h
l:
	Q = Fn28015(m, 8478836, n)
	a = m.M
	if Q != 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i != 0 {
		A = y
		B = i
		goto e
	}
	j = 0
	k = y
d:
	Fn9443(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = 0
	z = Fn9249(m, l0, o, o, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if z != 0 {
		e = z
		h = j
		c = k
		goto h
	}
	p = j
	q = k
n:
	r = 0
	E = base.B2i32(p == r) | base.B2i32(q == r)
	if E != 0 {
		goto o
	}
	s = 16
p:
	if l1 == 0 {
		f = s
		goto b
	}
	if E != 0 {
		f = s
		goto b
	}
	t = Fn9498(m, 1, 24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	f = 16
b:
	m.G0 = b + 16
	return f
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto g
a:
	return 0
c:
	Fn9443(m, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	p = C
	q = D
	goto n
q:
	Fn9443(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	C = B
	D = A
	goto c
e:
	goto q
i:
	n = w + 1
	goto j
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
		A = c
		B = x
		goto e
	}
	i = x
	goto l
m:
	j = i
	k = c
	goto d
o:
	s = r
	goto p
}
func Fn7599(m *base.Module, l0 int32) {
	a := m.M
	var k, b, l, n, o, e, p, c, q, f, g, d, r, s, h, t int32
	var u, v, w, x, y, z, A, B, i, C, D, E, F, G, H, I int32
	var J, j, K, L, N int32
	_, _ = A, H
	k = m.G0
	b = k - 80
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l == 0 {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(a, _consts[78]))
	if o == 0 {
		goto f
	}
	Fn7601(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	Fn7602(m, 1, b - -64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[78]))
	if z != 0 {
		goto c
	}
	A = Fn8990(m, 9331314, 9)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if i != 0 {
		goto g
	}
	Fn7601(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8671857
	Fn7603(m, 2, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[78]))
	if G == 0 {
		goto h
	}
i:
	Fn9033(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = *(*int32)(unsafe.Add(a, _consts[78]))
	if K == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	Fn7600(m, 9315432, b+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if n == 0 {
		goto j
	}
	goto e
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = Fn28022(m, e)
	a = m.M
	c = Fn7989(m, e, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = c + 16
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		goto l
	}
m:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	Fn7600(m, 9337695, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto c
	}
a:
	return
l:
	d = f
n:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(s)
	h = d + 1
	if uint32(h) < uint32(f+g) {
		d = h
		goto n
	}
	goto m
g:
	m.T0[i].(func(*base.Module, int32))(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
h:
	H = Fn8990(m, 9331314, 9)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	Fn7600(m, 9330288, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7819(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, i, y, j, k, z, A, c, B, C, D, E, l, n int32
	var o, p, d, q, F, r, s, G, H, e, f, g, h, I, J, t int32
	var K, L, N, u, O, P, v int32
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 2 {
		goto f
	}
	k = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 9 {
		goto g
	}
h:
	l = 1
	n = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn9530(m, f, e, 0, h, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
d:
	if t <= 0 {
		goto m
	}
	Fn9213(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = Fn9243(m, q, 5, N, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn9216(m, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	if u <= 0 {
		goto n
	}
	v = u
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	goto c
p:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = J
	goto d
f:
	i = 2
	Fn9529(m, i, i)
	a = m.M
	y = m.ExcPending
	if y == 0 {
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
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F == 4 {
		goto q
	}
	s = 2
	G = Fn9553(m, d, b+12, s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto p
	}
	e = s
	f = 9
	g = d
	h = 0
	goto b
g:
	A = *(*int32)(unsafe.Add(a, _consts[79]))
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if A == B {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, _consts[80]))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C == D {
		goto e
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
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
	Fn9538(m, 2, 9213396, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
n:
	v = -1
	goto o
}
func Fn7914(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, G, b, i, H, j, k, I, J, l, n, o, c, p, K int32
	var q, r, L, N, s, t, u, d, v, O, w, x, P, Q, y, z int32
	var A, B, R, e, f, C, D, E, F, S int32
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-5) <= 4294967293 {
		goto d
	}
	b = l0 + 48
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if i != 6 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	l = J
f:
	n = l
	o = 0
g:
	c = l0 - -64
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if p != 6 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	s = N
i:
	t = s
	u = 0
j:
	d = l0 + 80
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if v != 6 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	y = Q
l:
	z = y
	A = 0
m:
	if h != 3 {
		goto n
	}
	B = 0
o:
	Fn7915(m, l1, o, n, u, t, A, z, B, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
c:
	Fn9530(m, F, E, 0, C, D)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return
d:
	Fn9529(m, 3, 4)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		C = 0
		D = g
		E = g
		F = 1
		goto c
	}
a:
	return
b:
	C = 26
	D = e
	E = f
	F = 9
	goto c
e:
	if i == 7 {
		goto p
	}
	j = 1
	k = Fn9547(m, b, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if k != 0 {
		l = k
		goto f
	}
	e = b
	f = j
	goto b
p:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	n = 0
	o = H
	goto g
h:
	if p == 7 {
		goto q
	}
	q = 2
	r = Fn9547(m, c, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if r == 0 {
		e = c
		f = q
		goto b
	}
	s = r
	goto i
q:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	t = 0
	u = K
	goto j
k:
	if v == 7 {
		goto r
	}
	w = 3
	x = Fn9547(m, d, w)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if x == 0 {
		e = d
		f = w
		goto b
	}
	y = x
	goto l
r:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	z = 0
	A = O
	goto m
n:
	B = l0 + 96
	goto o
}
func Fn7963(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, E, l, F, n, G, o, p, q, r, H, b, s, I, f int32
	var J, t, g, h, d, u, K, v, w, x, y, L, c, e, z, N int32
	var A, O, P, B, C, D, i int32
	j = 0
	k = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != k {
		goto c
	}
	n = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 7 {
		goto d
	}
	o = n
	p = 9
	q = 6
	r = 1
e:
	Fn9530(m, p, r, 0, q, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto f
	}
	return
d:
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if s == 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if I&4 != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if y == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = L + 20
	e = 0
	z = y * 24
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c-12))))
	if N != 0 {
		goto i
	}
	B = e
j:
	C = 24
	D = z - C
	if D != 0 {
		c = c + C
		e = B
		z = D
		goto h
	}
a:
	i = 3
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	return
c:
	l = 1
	Fn9529(m, l, l)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		o = j
		p = k
		q = j
		r = 0
		goto e
	}
f:
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if f == s {
		goto a
	}
	if f == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = 0
	g = J + 8
	h = t
	d = t
	u = f << 4
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if K != 0 {
		goto m
	}
	v = d
n:
	w = 16
	x = u - w
	if x != 0 {
		g = g + w
		h = h + 1
		d = v
		u = x
		goto l
	}
	goto a
m:
	if h != d {
		goto k
	}
	v = d + 1
	goto n
i:
	A = 2
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O != 0 {
		i = A
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c-4)))
	if P != e {
		i = A
		goto b
	}
	B = e + 1
	goto j
}
func Fn7968(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, d, k, A, l, n, o, p, q, r, B, s, t, g, C int32
	var D, h, e, u, f, E, F, i, v, G, c, H, I, J, K, w int32
	var L, x, j, y int32
	z = m.G0
	b = z - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(d-4) <= 4294967292 {
		goto e
	}
	l = l0 + 48
	n = 1
	if d == n {
		u = 0
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if o == 3 {
		h = d
		e = n
		goto b
	}
	p = 2
	if o == p {
		goto f
	}
	q = l0 - -64
	r = Fn9550(m, q, 2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if r != 2 {
		goto g
	}
	s = 9
	t = q
	g = p
h:
	Fn9530(m, s, g, 0, g, t)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	m.G0 = b + 16
	return
c:
	if j != 0 {
		goto j
	}
	y = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	goto i
l:
	i = 0
	v = Fn9632(m, l, i, e, b+12, i, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	H = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if H != 0 {
		goto m
	}
	Fn11806(m, c+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	L = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if L&64 != 0 {
		goto n
	}
	x = 262
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	j = v
	goto c
d:
	f = 0
	E = Fn9632(m, l, f, u, f, f, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = E
	goto c
b:
	if 3 <= uint32(h) {
		goto l
	}
	u = e
	goto d
f:
	h = d
	e = 0
	goto b
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = D
	e = base.B2i32(r != 0)
	goto b
e:
	k = 1
	Fn9529(m, k, 3)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		s = k
		t = 0
		g = 0
		goto h
	}
a:
	return
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9643(m, c, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = v
	goto c
n:
	x = 6
	goto o
j:
	y = 3
	goto k
}
func Fn8142(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, G, o, H, i, p, q, r, I, s, t, u, v, J, w int32
	var x, K, L, d, y, N, z, e, f, O, g, b, j, P, Q, R int32
	var A, B, C, c, h, S, T, U, D, E, V, W, k, X, F, Y int32
	_ = T
	l = 0
	n = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != n {
		goto i
	}
	i = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p == 6 {
		goto j
	}
	q = 1
	if p == q {
		goto e
	}
	r = Fn9547(m, i, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if r != 0 {
		d = r
		goto f
	}
	s = 9
	t = i
	u = q
	v = 5
k:
	Fn9530(m, s, u, 0, v, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
c:
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	if F&65280 == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Y + 1
	goto c
f:
	y = 0
	N = m.G0
	z = 16
	e = N - z
	m.G0 = e
	f = d + z
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = f + O
	if f == y {
		goto l
	}
	if g == 0 {
		goto m
	}
	if uint32(g) <= uint32(f) {
		c = 1
		goto b
	}
	b = f
n:
	j = 0
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch P - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		A = b
		goto h
	default:
		c = j
	case 4:
		goto o
	}
b:
	h = c
d:
	if h == 0 {
		goto p
	}
	D = y
q:
	m.G0 = e + 16
	if D == -1 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(E)+16))
	Fn9656(m, V, E, 8399437, 5, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto g
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(x)+16))
	Fn9652(m, K, x, 8399437, 5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto g
j:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w != 0 {
		d = w
		goto f
	}
	goto e
i:
	o = 1
	Fn9529(m, o, o)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		s = n
		t = l
		u = l
		v = 0
		goto k
	}
a:
	return
l:
	h = 0
	goto d
m:
	h = 0
	goto d
r:
	c = B
	goto b
h:
	B = 1
	C = A + B
	if uint32(C) < uint32(g) {
		b = C
		goto n
	}
	goto r
o:
	if g-b < 3 {
		goto s
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch Q - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto t
	default:
		c = j
		goto b
	}
s:
	h = 0
	goto d
t:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	switch R - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		A = b + 2
		goto h
	default:
		c = j
		goto b
	}
p:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8399437
	S = *(*int32)(unsafe.Add(a, _consts[81]))
	T = Fn10008(m, S, 0, 8923221, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	D = -1
	goto q
}
func Fn8143(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, G, o, H, i, p, q, r, I, s, t, u, v, J, w int32
	var x, K, L, d, y, N, z, e, f, O, g, b, j, P, Q, R int32
	var A, B, C, c, h, S, T, U, D, E, V, W, k, X, F, Y int32
	_ = T
	l = 0
	n = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != n {
		goto i
	}
	i = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p == 6 {
		goto j
	}
	q = 1
	if p == q {
		goto e
	}
	r = Fn9547(m, i, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if r != 0 {
		d = r
		goto f
	}
	s = 9
	t = i
	u = q
	v = 5
k:
	Fn9530(m, s, u, 0, v, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
c:
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	if F&65280 == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Y + 1
	goto c
f:
	y = 0
	N = m.G0
	z = 16
	e = N - z
	m.G0 = e
	f = d + z
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = f + O
	if f == y {
		goto l
	}
	if g == 0 {
		goto m
	}
	if uint32(g) <= uint32(f) {
		c = 1
		goto b
	}
	b = f
n:
	j = 0
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch P - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		A = b
		goto h
	default:
		c = j
	case 4:
		goto o
	}
b:
	h = c
d:
	if h == 0 {
		goto p
	}
	D = y
q:
	m.G0 = e + 16
	if D == -1 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(E)+16))
	Fn9656(m, V, E, 8466634, 8, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto g
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(x)+16))
	Fn9652(m, K, x, 8466634, 8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto g
j:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w != 0 {
		d = w
		goto f
	}
	goto e
i:
	o = 1
	Fn9529(m, o, o)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		s = n
		t = l
		u = l
		v = 0
		goto k
	}
a:
	return
l:
	h = 0
	goto d
m:
	h = 0
	goto d
r:
	c = B
	goto b
h:
	B = 1
	C = A + B
	if uint32(C) < uint32(g) {
		b = C
		goto n
	}
	goto r
o:
	if g-b < 3 {
		goto s
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch Q - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto t
	default:
		c = j
		goto b
	}
s:
	h = 0
	goto d
t:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	switch R - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		A = b + 2
		goto h
	default:
		c = j
		goto b
	}
p:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8466634
	S = *(*int32)(unsafe.Add(a, _consts[81]))
	T = Fn10008(m, S, 0, 8923221, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	D = -1
	goto q
}
func Fn8183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, i, p, q, d, r, s, t, u, v, w, x, y, j, e, f int32
	var g, h, b, c, z, k, l, A, n int32
	if l1 != 0 {
		goto f
	}
	e = l0
g:
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g == 0 {
		goto b
	}
	h = Fn28008(m, f, 58, g-f)
	a = m.M
	if h == 0 {
		goto c
	}
	b = g + (h ^ -1)
	if b <= 0 {
		goto c
	}
	c = Fn9490(m, b&2147483640+24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	k = c + 16
	if b != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b+k))) = uint8(l)
	return l
d:
	return n
f:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+172)))
	if o == 0 {
		goto j
	}
k:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if y != 0 {
		goto l
	}
	j = 0
m:
	e = l0 + j
	goto g
j:
	i = l0 + 168
	Fn8258(m, l0, i)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if q == 0 {
		goto e
	}
	d = l0 + 84
	r = Fn8244(m, d, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		n = -1
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = Fn8262(m, d, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto e
	}
	Fn8272(m, d, 23096680)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		base.MemoryFill(m, d, int32(0), int32(84))
		return -1
	}
a:
	return 0
e:
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+172)) = uint8(x)
	goto k
l:
	j = 84
	goto m
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	n = 0
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	A = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	return 0
h:
	base.MemoryCopy(m, k, h+1, b)
	goto i
}
func Fn8409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, f, i, q, r, g, j, k, s, l, t, d, b, u, e, c int32
	var v, w, n, o, p, x int32
	h = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == h {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i != 0 {
		goto d
	}
	g = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == g {
		goto e
	}
	k = m.T0[j].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if k != -1 {
		d = k
		b = g
		goto a
	}
	l = 0
	Fn11878(m, l, 8479745, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	return -1
a:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch u - 5 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto f
	case 1:
		goto g
	case 13:
		goto h
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	return 0
c:
	d = 0
	b = h
	goto a
d:
	q = m.T0[i].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		d = 0
		b = q
		goto a
	}
b:
	return 0
e:
	d = 0
	b = g
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	x = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	return 0
f:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if d != 0 {
		goto j
	}
	p = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = p
	return 0
g:
	if b == 0 {
		goto i
	}
	e = Fn28022(m, b)
	a = m.M
	c = Fn9504(m, e, 1, 24)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if c == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	n = c + 16
	if e != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(e+n))) = uint8(o)
	return o
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	w = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	return 0
m:
	base.MemoryCopy(m, n, b, e)
	goto n
j:
	p = 3
	goto k
}
func Fn8428(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, w, x, y, k, z, A, B, C, d, l, D, f, n, o int32
	var g, E, h, p, q, F, r, i, j, G, s, H, t, u, I, e int32
	var v int32
	c = m.G0
	b = c + -64
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	y = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(c+-32))) = c + -8
	*(*int32)(unsafe.Add(a, uint32(c+-28))) = c + -16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + -12
	if x == 8 {
		goto e
	}
	k = 0
f:
	z = Fn9566(m, w, k, 8514542, c+-48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+44))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	d = *(*int32)(unsafe.Add(a, uint32(C-8)))
	if d == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if f == 0 {
		goto h
	}
	n = 1
	o = 0
	g = Fn12324(m, f, -1, o)
	a = m.M
	if g == o {
		h = n
		goto d
	}
	if f == g {
		h = n
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = base.B2i32(E&255 != 0)
d:
	p = h
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p != 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	i = -1
	j = Fn13208(m, d, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if j == -1 {
		e = i
		goto c
	}
	if r != 0 {
		goto k
	}
	t = j
l:
	u = Fn13193(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if u == -1 {
		e = i
		goto c
	}
	e = u + t
c:
	if e == -1 {
		goto m
	}
	v = 3
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
b:
	m.G0 = b - -64
	return
e:
	k = l0 + 16
	goto f
a:
	return
g:
	l = 0
	Fn11878(m, l, 8490611, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
h:
	p = -1
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = 8485721
	Fn9538(m, 2, 8684177, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
k:
	s = Fn13202(m, d, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if s == -1 {
		e = i
		goto c
	}
	t = s + j
	goto l
m:
	v = 2
	goto n
}
func Fn8444(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, v, w, x, j, y, z, A, B, e, k, C, g, l, n int32
	var h, D, i, o, p, E, f, q, r, F, s, G, t, H, d, u int32
	c = m.G0
	b = c + -64
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	x = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(c+-32))) = c + -8
	*(*int32)(unsafe.Add(a, uint32(c+-28))) = c + -16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + -12
	if w == 8 {
		goto e
	}
	j = 0
f:
	y = Fn9566(m, v, j, 8514542, c+-48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = *(*int32)(unsafe.Add(a, uint32(B-8)))
	if e == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if g == 0 {
		goto h
	}
	l = 1
	n = 0
	h = Fn12324(m, g, -1, n)
	a = m.M
	if h == n {
		i = l
		goto d
	}
	if g == h {
		i = l
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = base.B2i32(D&255 != 0)
d:
	o = i
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o != 0 {
		goto j
	}
	f = -1
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if q == 0 {
		d = f
		goto b
	}
	r = Fn13211(m, e, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if r == -1 {
		d = f
		goto b
	}
	s = Fn13202(m, e, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if s == -1 {
		d = f
		goto b
	}
	t = Fn13197(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if t == -1 {
		d = f
		goto b
	}
	d = s + r + t
b:
	if d == -1 {
		goto k
	}
	u = 3
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
c:
	m.G0 = b - -64
	return
e:
	j = l0 + 16
	goto f
a:
	return
g:
	k = 0
	Fn11878(m, k, 8490611, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
h:
	o = -1
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = 8826148
	Fn9538(m, 2, 8684177, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
k:
	u = 2
	goto l
}
func Fn8447(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, v, w, x, j, y, z, A, B, e, k, C, g, l, n int32
	var h, D, i, o, p, E, f, q, r, F, s, G, t, H, d, u int32
	c = m.G0
	b = c + -64
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	x = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(c+-32))) = c + -8
	*(*int32)(unsafe.Add(a, uint32(c+-28))) = c + -16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + -12
	if w == 8 {
		goto e
	}
	j = 0
f:
	y = Fn9566(m, v, j, 8514542, c+-48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = *(*int32)(unsafe.Add(a, uint32(B-8)))
	if e == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if g == 0 {
		goto h
	}
	l = 1
	n = 0
	h = Fn12324(m, g, -1, n)
	a = m.M
	if h == n {
		i = l
		goto d
	}
	if g == h {
		i = l
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = base.B2i32(D&255 != 0)
d:
	o = i
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o != 0 {
		goto j
	}
	f = -1
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if q == 0 {
		d = f
		goto b
	}
	r = Fn13212(m, e, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if r == -1 {
		d = f
		goto b
	}
	s = Fn13202(m, e, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if s == -1 {
		d = f
		goto b
	}
	t = Fn13198(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if t == -1 {
		d = f
		goto b
	}
	d = s + r + t
b:
	if d == -1 {
		goto k
	}
	u = 3
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
c:
	m.G0 = b - -64
	return
e:
	j = l0 + 16
	goto f
a:
	return
g:
	k = 0
	Fn11878(m, k, 8490611, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
h:
	o = -1
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = 8826148
	Fn9538(m, 2, 8684177, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
k:
	u = 2
	goto l
}
func Fn8513(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, c, d, k, e, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	f = m.G0
	b = f - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	h = Fn9565(m, g, 8702592, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(j-32)))
	if c != 0 {
		goto c
	}
d:
	Fn11882(m, 8491047, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
a:
	return
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+92))
	p = Fn27730(m, d, e+16, o, b+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto g
	}
	r = Fn11261(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9582(m, l1, 8827883, 4, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9577(m, l1, 8418710, 5, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn9577(m, l1, 8963984, 3, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9577(m, l1, 8774738, 4, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9577(m, l1, 8820207, 5, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9577(m, l1, 8773562, 9, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(b)+76)))
	Fn9577(m, l1, 8879947, 11, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto e
	}
	goto d
f:
	Fn9543(m, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn8529(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, r, s, t, u, v, w, x, y, z, A, h, c, B, C int32
	var l, D, E, F, g, G, n, o, H, i, p, I, j, f, J, e int32
	var q int32
	var k, K int64
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d + -12
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d + -16
	s = Fn9565(m, r, 8702532, d+-32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w <= -2 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 65536 <= uint32(y) {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(A-32)))
	if h != 0 {
		goto h
	}
i:
	Fn11882(m, 8491047, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
a:
	return
e:
	Fn9543(m, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9538(m, 2, 8959271, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65535
	Fn9538(m, 3, 8432941, d+-48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
j:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	if C == 1 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	k = Fn27660(m, c, E, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if k < 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	G = *(*int32)(unsafe.Add(a, uint32(b)+48))
	K = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if uint64(K) <= uint64(k) {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if n&2 != 0 {
		goto n
	}
	if n&8 != 0 {
		goto o
	}
	if g != 0 {
		goto p
	}
	o = 1
q:
	if o == 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+64))
	i = H + base.I32_wrap_i64(k)<<4
	p = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if p != 0 {
		f = p
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	j = Fn27602(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	if j != 0 {
		f = j
		goto d
	}
	Fn27619(m, c+8, 14, 0)
	a = m.M
	e = -1
c:
	if e != 0 {
		goto s
	}
	q = 3
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	goto b
h:
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c != 0 {
		goto j
	}
	goto i
k:
	l = 0
	Fn11878(m, l, 8917025, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	Fn27619(m, c+8, 18, 0)
	a = m.M
	e = -1
	goto c
n:
	Fn27619(m, c+8, 25, 0)
	a = m.M
	e = -1
	goto c
o:
	Fn27619(m, c+8, 34, 0)
	a = m.M
	e = -1
	goto c
p:
	o = base.B2i32(g&65535 == 8) | base.B2i32(4294967293 < uint32(g))
	goto q
r:
	Fn27619(m, c+8, 16, 0)
	a = m.M
	e = -1
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = G & 65535
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = J | 1
	e = 0
	goto c
s:
	q = 2
	goto t
}
func Fn9106(m *base.Module) {
	a := m.M
	var c, d, b, e, f, g int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[83]))
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[84]))
	m.T0[b].(func(*base.Module, int32))(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
d:
	g = m.G0
	m.G0 = g + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto d
c:
	return
}
func Fn9319(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, w, c, j, k, l, n, x, y, o, z, A, B, d, C, D int32
	var E, F, g, p, G, H, I, J, h, q, K, r, s, t, L, N int32
	var u, O, P, Q, e, R, S, T, U, i, v, V, W, X, Y, b int32
	f = 0
	w = m.G0
	c = w - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if j == f {
		b = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if k == 0 {
		b = f
		goto a
	}
	l = 8484688
	n = 8768697
	x = *(*int32)(unsafe.Add(a, uint32(k)+8))
	y = Fn28022(m, l)
	a = m.M
	o = Fn11258(m, x, l, y)
	a = m.M
	if o == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	A = Fn28022(m, n)
	a = m.M
	B = Fn11258(m, z, n, A)
	a = m.M
	d = B
d:
	if d != 0 {
		goto e
	}
f:
	h = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if q != 0 {
		goto g
	}
	r = h
h:
	s = 8484688
	t = 8768716
	L = *(*int32)(unsafe.Add(a, uint32(r)+8))
	N = Fn28022(m, s)
	a = m.M
	u = Fn11258(m, L, s, N)
	a = m.M
	if u == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	P = Fn28022(m, t)
	a = m.M
	Q = Fn11258(m, O, t, P)
	a = m.M
	e = Q
j:
	if e == 0 {
		b = h
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if R == 4 {
		goto k
	}
	T = Fn11642(m, e, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	i = T
l:
	if i <= 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = i
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Y | 64
	b = h
a:
	m.G0 = c + 32
	return b
c:
	d = 0
	goto d
e:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if C == 4 {
		goto n
	}
	E = Fn11642(m, d, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	g = E
o:
	if g <= 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = g
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = J | 32
	goto f
n:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	g = D
	goto o
b:
	return 0
p:
	p = -1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if G&4 == 0 {
		b = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2147483647
	H = Fn11854(m, 0, 8959330, c+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = H
	b = p
	goto a
g:
	K = *(*int32)(unsafe.Add(a, uint32(q)+16))
	r = K
	goto h
i:
	e = 0
	goto j
k:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	i = S
	goto l
m:
	v = -1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if V&4 == 0 {
		b = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	W = Fn11854(m, 0, 8959380, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = W
	b = v
	goto a
}
func Fn9514(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, u, v, w, x, y, z, d, e, f, k, l, A, g, n int32
	var o, h, i, B, C, p, D, j, q, E, r, F, s, t int32
	c = 0
	b = *(*int32)(unsafe.Add(a, _consts[85]))
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u != 0 {
		goto d
	}
	d = c
	e = c
	f = c
	k = c
	l = c
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+233)))
	if A == 1 {
		goto f
	}
g:
	Fn9445(m, b, l0, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l0 == 0 {
		goto h
	}
i:
	return
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+224))
	w = *(*int32)(unsafe.Add(a, uint32(b)+220))
	x = *(*int32)(unsafe.Add(a, uint32(b)+216))
	y = *(*int32)(unsafe.Add(a, uint32(b)+208))
	z = *(*int32)(unsafe.Add(a, uint32(b)+212))
	d = z
	e = x
	f = y
	k = w
	l = v
	goto e
f:
	g = c
j:
	n = g << 2
	o = *(*int32)(unsafe.Add(a, uint32(b+20+n)))
	if o == 0 {
		goto b
	}
	h = o
k:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[86])))
	p = h + C - 4
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	j = B ^ D ^ p
	q = 8
	if int32(uint32((j^base.I32_rotr(j, int32(16)))&-16711936)>>(uint(q)%32))^base.I32_rotr(j, q) == i {
		h = i
		goto k
	}
	Fn9440(m, 8904480)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto g
b:
	r = g + 1
	if r != 30 {
		g = r
		goto j
	}
	goto l
a:
	return
h:
	if e != 0 {
		goto c
	}
	if d != 0 {
		goto c
	}
	s = 0
	if f == s {
		t = s
		goto m
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	t = 1
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	goto i
}
func Fn9676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, e, h, f, i, j, g, d, l, c, n, o, p, q, b, r int32
	k = l0
	e = *(*int32)(unsafe.Add(a, _consts[87]))
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 24 <= uint32(h-f) {
		goto b
	}
	i = 40
	j = h - e
	if uint32(j) <= uint32(i) {
		goto c
	}
	g = j
d:
	d = Fn9490(m, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[87])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + g
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 40
	c = d + 16
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	if l1 != 0 {
		goto g
	}
	if l2 != 0 {
		goto h
	}
	if l3 == 0 {
		b = 25637640
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	switch q + -64 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	b = l3 + 4
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 24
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
		goto k
	case 1:
		goto l
	default:
	}
	b = l1 + 4
	goto a
l:
	b = l1 + 20
	goto a
k:
	b = l1 + 20
	goto a
h:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	switch p + -64 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	b = l2 + 4
	goto a
n:
	b = l2 + 20
	goto a
m:
	b = l2 + 20
	goto a
j:
	b = l3 + 20
	goto a
i:
	b = l3 + 20
	goto a
}
func Fn9737(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, Y, c, A, Z, b, B, aa, ab, ac, ad, ae, af, ag, ah, j int32
	var k, ai, aj, ak, al, am, an, l, n, o, ao, C, p, q, r, D int32
	var E, F, s, G, t, ap, aq, ar, as, d, u, at, au, H, g, av int32
	var aw, v, ax, ay, I, h, J, az, K, e, L, N, aA, O, P, f int32
	var Q, R, aB, aC, aD, w, x, S, aE, T, aF, aG, aH, U, aI, V int32
	var aJ, i, y, W, X int32
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if z != 0 {
		goto f
	}
g:
	return 0
f:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = Y
	A = z * 24
h:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if Z == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if B == 0 {
		goto i
	}
j:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ab != ac {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ad != ae {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if af != ag {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if B != ah {
		goto k
	}
	return c
a:
	W = 24
	X = A - W
	if X != 0 {
		c = c + W
		A = X
		goto h
	}
	goto g
k:
	d = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if u != 0 {
		goto l
	}
	g = d
m:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if v != 0 {
		goto n
	}
	h = 0
o:
	J = 1
	if g != 0 {
		goto p
	}
	e = av
	L = J
	N = d
q:
	if h != 0 {
		goto r
	}
	P = J
	f = aw
	Q = d
s:
	if e == f {
		y = 1
		goto c
	}
	if (Q|N)&L&P&1 == 0 {
		i = d
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if R != aB {
		i = d
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aC != aD {
		i = d
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if w != x {
		goto t
	}
u:
	if R == 2 {
		goto v
	}
	if g != 0 {
		goto w
	}
	U = e + 56
x:
	aI = *(*int32)(unsafe.Add(a, uint32(U)))
	if h != 0 {
		goto y
	}
	V = f + 56
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	i = base.B2i32(aI == aJ)
b:
	y = i
c:
	if y == 0 {
		goto a
	}
	return c
A:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k)+6)))
	if ai&4 == 0 {
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	if aj&4 == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ak != al {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if am != an {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if l == n {
		goto B
	}
	o = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if o != ao {
		goto a
	}
	C = 16
	p = 0
	if o == p {
		t = p
		goto e
	}
	q = l + C
	r = n + C
	D = o
C:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if E == F {
		goto D
	}
	t = E - F
e:
	if t != 0 {
		goto a
	}
	return c
i:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aa == 0 {
		goto A
	}
	goto j
d:
	if j != k {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ap != aq {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ar != as {
		goto a
	}
	return c
B:
	return c
D:
	s = 1
	G = D - s
	if G != 0 {
		q = q + s
		r = r + s
		D = G
		goto C
	}
	t = p
	goto e
l:
	at = *(*int32)(unsafe.Add(a, uint32(u)+16))
	au = *(*int32)(unsafe.Add(a, _consts[88]))
	if at == au {
		goto E
	}
	H = 0
F:
	g = H
	goto m
E:
	H = u
	goto F
n:
	ax = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ay = *(*int32)(unsafe.Add(a, _consts[88]))
	if ax == ay {
		goto G
	}
	I = 0
H:
	h = I
	goto o
G:
	I = v
	goto H
p:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g)+54)))
	K = int32(uint32(az) >> 7)
	e = g + 48
	L = K
	N = K
	goto q
r:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+54)))
	O = int32(uint32(aA) >> 7)
	P = O
	f = h + 48
	Q = O
	goto s
t:
	S = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if S != aE {
		i = d
		goto b
	}
	T = 16
	aF = Fn28009(m, w+T, x+T, S)
	a = m.M
	if aF != 0 {
		i = d
		goto b
	}
	goto u
v:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+68))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+68))
	y = base.B2i32(aG == aH)
	goto c
w:
	U = g + 212
	goto x
y:
	V = h + 212
	goto z
}
func Fn9905(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, p, d, z, q, A, B, r, C, D, E, e, f, F, s, g int32
	var h, i, t, u, v, j, w, k, c, l, n, G, H, x, I, y int32
	var b, J, K, L, N, O, P, Q int32
	o = *(*int32)(unsafe.Add(a, _consts[89]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+76))
	if p == 0 {
		goto d
	}
	r = p
e:
	C = Fn11293(m, r, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[90]))
	e = *(*int32)(unsafe.Add(a, uint32(E)+88))
	if l0 == e {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == F {
		goto f
	}
g:
	c = *(*int32)(unsafe.Add(a, _consts[89]))
	l = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l + 1
	n = *(*int32)(unsafe.Add(a, _consts[91]))
	if uint32(l) < uint32(n) {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = n << 2
	H = *(*int32)(unsafe.Add(a, uint32(c)+68))
	x = Fn9491(m, H, n*112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = x
	y = x
i:
	b = y + l*28
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2231
	J = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	K = Fn9901(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	N = *(*int32)(unsafe.Add(a, _consts[89]))
	O = *(*int32)(unsafe.Add(a, uint32(N)+76))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C - P | l2
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if d != 0 {
		goto j
	}
k:
	q = Fn11261(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = q
	r = q
	goto e
j:
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z | 16384
	goto k
a:
	return
b:
	Fn11874(m, 64, 8841195, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	s = 16
	g = 0
	if f == g {
		k = g
		goto c
	}
	h = l0 + s
	i = e + s
	t = f
l:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if u == v {
		goto m
	}
	k = u - v
c:
	if k == 0 {
		goto b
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
h:
	G = *(*int32)(unsafe.Add(a, uint32(c)+68))
	y = G
	goto i
}
func Fn10083(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, z, b, A, k, l, B, d, n, C, g, D, o, E, F, p int32
	var q, e, G, r, s, H, I, J, K, L, N, O, t, u, P, Q int32
	var R, h, i, S, T, U, V, v, W, X, Y, j, Z, aa, w, x int32
	var ab, ac, y, ad, f int32
	c = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	if l0 == c {
		f = c
		goto b
	}
	k = 10
	if l0 == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = B
	n = l << 4
e:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if C == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if D != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	E = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if E != k {
		goto c
	}
	F = Fn28009(m, o+16, 8914330, k)
	a = m.M
	if F == 0 {
		e = g
		goto f
	}
c:
	p = 16
	q = n - p
	if q != 0 {
		d = d + p
		n = q
		goto e
	}
d:
	e = 0
f:
	if e == 0 {
		f = c
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if G == 0 {
		f = c
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[58]))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	H = *(*int32)(unsafe.Add(a, _consts[93]))
	I = Fn9725(m, b+16, H, e, l1, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != -1 {
		goto g
	}
	y = -1
h:
	Fn11805(m, b+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = y
b:
	m.G0 = b + 32
	return f
a:
	return 0
g:
	K = *(*int32)(unsafe.Add(a, _consts[93]))
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = *(*int32)(unsafe.Add(a, _consts[90]))
	O = *(*int32)(unsafe.Add(a, uint32(N)+112))
	t = 0
	u = Fn9659(m, K, L, O, t, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if Q == 6 {
		goto i
	}
	h = r
j:
	i = 0
	S = *(*int32)(unsafe.Add(a, _consts[93]))
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	U = *(*int32)(unsafe.Add(a, _consts[90]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+340))
	v = Fn9659(m, S, T, V, i, i)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if X == 6 {
		goto k
	}
	j = r
l:
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if aa != 0 {
		goto m
	}
	w = 9357320
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	if Z != 0 {
		goto o
	}
	x = 9357320
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	ab = Fn11854(m, 0, 9031698, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ab
	y = i
	goto h
i:
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	h = R
	goto j
k:
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	j = Y
	goto l
m:
	w = 9299655
	goto n
o:
	x = 9294647
	goto p
}
func Fn10202(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, o, p, h, i, j, q, r, s, t, u, v, w int32
	var x, y, z, A, k, B, c, C, D, l int32
	var d, E, n float64
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f == 3 {
		k = 2
		goto d
	}
	if uint32(f) < 4 {
		k = 3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = e
f:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if g != 10 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	b = y + 8
	goto f
e:
	return l + 28
c:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = c
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = D
	goto e
b:
	c = 3
	goto c
d:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = k
	l = l1
	goto e
a:
	c = 2
	goto c
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if A == 0 {
		goto b
	}
	goto a
g:
	switch g - 3 {
	case 0:
		goto a
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
	case 5:
		goto l
	case 6:
		goto m
	default:
		goto b
	}
	goto h
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if x == 0 {
		goto b
	}
	goto a
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if t == 3283 {
		goto a
	}
	u = Fn11669(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto n
	}
	if u == 0 {
		goto b
	}
	goto a
k:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 1 < uint32(i) {
		goto a
	}
	j = 3
	if i == 0 {
		c = j
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if q != 48 {
		goto a
	}
	c = j
	goto c
j:
	d = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(d, d) != 0 {
		goto o
	}
	n = d
p:
	if base.F64_eq(n, float64(0)) != 0 {
		goto b
	}
	goto a
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o != 0 {
		goto a
	}
	goto b
o:
	Fn11645(m, 18)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		E = *(*float64)(unsafe.Add(a, uint32(b)))
		n = E
		goto p
	}
n:
	return 0
}
func Fn10231(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, w, c, o, p, x, y, z, q, A, B, d, e, C, D, f int32
	var E, r, g, h, i, s, t, u, j, v, k, F, G, H, I, J int32
	var K int32
	var L, N, O, P, l, n float64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + w
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 4 {
		goto g
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 4 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if y != z {
		goto a
	}
b:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+K)+8)) = 3
	return l1 + 28
c:
	I = Fn10224(m, l0, l1, c, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto e
	}
	return I
a:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = 2
	return l1 + 28
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if B != 6 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		goto b
	}
	C = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if C <= 57 {
		goto j
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != E {
		goto a
	}
	r = 16
	g = 0
	if f == g {
		k = g
		goto f
	}
	h = d + r
	i = e + r
	s = f
l:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if t == u {
		goto m
	}
	k = t - u
f:
	if k == 0 {
		goto b
	}
	goto a
d:
	if base.F64_eq(n, l) != 0 {
		goto b
	}
	goto a
n:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 5 {
		goto o
	}
	O = *(*float64)(unsafe.Add(a, uint32(c)))
	P = *(*float64)(unsafe.Add(a, uint32(b)))
	l = O
	n = P
	goto d
g:
	switch o - 5 {
	case 0:
		goto n
	case 1:
		goto i
	default:
		goto c
	}
h:
	if p != 5 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*float64)(unsafe.Add(a, uint32(b)))
	l = base.F64_convert_i32_s(x)
	n = L
	goto d
o:
	if q != 4 {
		goto c
	}
	N = *(*float64)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	l = N
	n = base.F64_convert_i32_s(A)
	goto d
p:
	F = Fn11716(m, d, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	if F != 0 {
		goto b
	}
	goto a
j:
	D = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if D < 58 {
		goto p
	}
	goto k
m:
	j = 1
	v = s - j
	if v != 0 {
		h = h + j
		i = i + j
		s = v
		goto l
	}
	k = g
	goto f
e:
	return 0
}
func Fn10237(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, x, c, o, p, y, z, A, q, B, C, d, e, D, E int32
	var f, F, r, g, h, i, s, t, u, j, v, k, G, H, I, J int32
	var K, L int32
	var N, O, P, Q, l, n float64
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + x
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 4 {
		goto g
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 4 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if z != A {
		goto a
	}
b:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = 3
	return l1 + 28
c:
	J = Fn10224(m, l0, l1, c, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	return J
a:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = 2
	return l1 + 28
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if C != 6 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		goto b
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if D <= 57 {
		goto j
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != F {
		goto a
	}
	r = 16
	g = 0
	if f == g {
		k = g
		goto f
	}
	h = d + r
	i = e + r
	s = f
l:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if t == u {
		goto m
	}
	k = t - u
f:
	if k == 0 {
		goto b
	}
	goto a
d:
	if base.F64_eq(n, l) != 0 {
		goto b
	}
	goto a
n:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 5 {
		goto o
	}
	P = *(*float64)(unsafe.Add(a, uint32(c)))
	Q = *(*float64)(unsafe.Add(a, uint32(b)))
	l = P
	n = Q
	goto d
g:
	switch o - 5 {
	case 0:
		goto n
	case 1:
		goto i
	default:
		goto c
	}
h:
	if p != 5 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*float64)(unsafe.Add(a, uint32(b)))
	l = base.F64_convert_i32_s(y)
	n = N
	goto d
o:
	if q != 4 {
		goto c
	}
	O = *(*float64)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	l = O
	n = base.F64_convert_i32_s(B)
	goto d
p:
	G = Fn11716(m, d, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	if G != 0 {
		goto b
	}
	goto a
j:
	E = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if E < 58 {
		goto p
	}
	goto k
m:
	j = 1
	v = s - j
	if v != 0 {
		h = h + j
		i = i + j
		s = v
		goto l
	}
	k = g
	goto f
e:
	return 0
}
func Fn10248(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, w, c, o, p, x, y, z, q, A, B, d, e, C, D, f int32
	var E, r, g, h, i, s, t, u, j, v, k, F, G, H, I, J int32
	var K int32
	var L, N, O, P, l, n float64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + w
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 4 {
		goto g
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 4 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if y == z {
		goto a
	}
b:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+K)+8)) = 3
	return l1 + 28
c:
	I = Fn10241(m, l0, l1, c, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto e
	}
	return I
a:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = 2
	return l1 + 28
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if B != 6 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		goto a
	}
	C = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if C <= 57 {
		goto j
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != E {
		goto b
	}
	r = 16
	g = 0
	if f == g {
		k = g
		goto f
	}
	h = d + r
	i = e + r
	s = f
l:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if t == u {
		goto m
	}
	k = t - u
f:
	if k != 0 {
		goto b
	}
	goto a
d:
	if base.F64_ne(n, l) != 0 {
		goto b
	}
	goto a
n:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 5 {
		goto o
	}
	O = *(*float64)(unsafe.Add(a, uint32(c)))
	P = *(*float64)(unsafe.Add(a, uint32(b)))
	l = O
	n = P
	goto d
g:
	switch o - 5 {
	case 0:
		goto n
	case 1:
		goto i
	default:
		goto c
	}
h:
	if p != 5 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*float64)(unsafe.Add(a, uint32(b)))
	l = base.F64_convert_i32_s(x)
	n = L
	goto d
o:
	if q != 4 {
		goto c
	}
	N = *(*float64)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	l = N
	n = base.F64_convert_i32_s(A)
	goto d
p:
	F = Fn11716(m, d, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	if F == 0 {
		goto b
	}
	goto a
j:
	D = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if D < 58 {
		goto p
	}
	goto k
m:
	j = 1
	v = s - j
	if v != 0 {
		h = h + j
		i = i + j
		s = v
		goto l
	}
	k = g
	goto f
e:
	return 0
}
func Fn10254(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, x, c, o, p, y, z, A, q, B, C, d, e, D, E int32
	var f, F, r, g, h, i, s, t, u, j, v, k, G, H, I, J int32
	var K, L int32
	var N, O, P, Q, l, n float64
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + x
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 4 {
		goto g
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 4 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if z == A {
		goto a
	}
b:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = 3
	return l1 + 28
c:
	J = Fn10241(m, l0, l1, c, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	return J
a:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = 2
	return l1 + 28
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if C != 6 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		goto a
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if D <= 57 {
		goto j
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != F {
		goto b
	}
	r = 16
	g = 0
	if f == g {
		k = g
		goto f
	}
	h = d + r
	i = e + r
	s = f
l:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if t == u {
		goto m
	}
	k = t - u
f:
	if k != 0 {
		goto b
	}
	goto a
d:
	if base.F64_ne(n, l) != 0 {
		goto b
	}
	goto a
n:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 5 {
		goto o
	}
	P = *(*float64)(unsafe.Add(a, uint32(c)))
	Q = *(*float64)(unsafe.Add(a, uint32(b)))
	l = P
	n = Q
	goto d
g:
	switch o - 5 {
	case 0:
		goto n
	case 1:
		goto i
	default:
		goto c
	}
h:
	if p != 5 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*float64)(unsafe.Add(a, uint32(b)))
	l = base.F64_convert_i32_s(y)
	n = N
	goto d
o:
	if q != 4 {
		goto c
	}
	O = *(*float64)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	l = O
	n = base.F64_convert_i32_s(B)
	goto d
p:
	G = Fn11716(m, d, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	if G == 0 {
		goto b
	}
	goto a
j:
	E = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if E < 58 {
		goto p
	}
	goto k
m:
	j = 1
	v = s - j
	if v != 0 {
		h = h + j
		i = i + j
		s = v
		goto l
	}
	k = g
	goto f
e:
	return 0
}
func Fn10461(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, p, q, i, j, k, r, s, t, u, v, w int32
	var x, y, z, A, B, l, C, c, D, E, n int32
	var d, F, o float64
	e = 3
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == e {
		l = e
		goto d
	}
	if uint32(g) < 4 {
		l = 2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = f
f:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if h != 10 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	b = z + 8
	goto f
e:
	return n + 28
c:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = E
	goto e
b:
	c = 2
	goto c
d:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = l
	n = l1
	goto e
a:
	c = 3
	goto c
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if B == 0 {
		goto b
	}
	goto a
g:
	switch h - 3 {
	case 0:
		goto a
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
	case 5:
		goto l
	case 6:
		goto m
	default:
		goto b
	}
	goto h
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y == 0 {
		goto b
	}
	goto a
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+72))
	if u == 3283 {
		goto a
	}
	v = Fn11669(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto n
	}
	if v == 0 {
		goto b
	}
	goto a
k:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 1 < uint32(j) {
		goto a
	}
	k = 2
	if j == 0 {
		c = k
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if r != 48 {
		goto a
	}
	c = k
	goto c
j:
	d = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(d, d) != 0 {
		goto o
	}
	o = d
p:
	if base.F64_eq(o, float64(0)) != 0 {
		goto b
	}
	goto a
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p != 0 {
		goto a
	}
	goto b
o:
	Fn11645(m, 18)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		F = *(*float64)(unsafe.Add(a, uint32(b)))
		o = F
		goto p
	}
n:
	return 0
}
func Fn10484(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, G, H, s, t, I, d, j, u, J, v, k, w, f, g, K int32
	var x, L, N, y, l, z, n, h, O, P, e, Q, o, R, S, A int32
	var T, U, V, c, i, W, B, X, Y, C, D, E, p, Z, q, aa int32
	var ab, b, F, ac int32
	r = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = *(*int32)(unsafe.Add(a, uint32(G+H)))
	if s == r {
		goto f
	}
	c = s
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(c)+44))
	B = i + W + 3
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if X != 1 {
		goto h
	}
	E = B
i:
	p = E << 4
	Z = *(*int32)(unsafe.Add(a, _consts[94]))
	q = *(*int32)(unsafe.Add(a, _consts[95]))
	if uint32(Z-q) < uint32(p) {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = q + p
	b = q
	F = r
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	return l1 + 28
f:
	t = *(*int32)(unsafe.Add(a, _consts[96]))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(I)+16))
	j = *(*int32)(unsafe.Add(a, uint32(t)+16))
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = *(*int32)(unsafe.Add(a, uint32(j+(u|J)<<2)))
	if v == -1 {
		goto l
	}
	k = v + j
	w = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if w == d {
		n = k
		goto b
	}
	f = k
	g = w
m:
	K = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if K != u {
		goto a
	}
	if g == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x != L {
		goto a
	}
	N = Fn28009(m, g+16, d+16, x)
	a = m.M
	if N == 0 {
		n = f
		goto b
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if y == -1 {
		goto n
	}
	l = y + j
	z = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if z != d {
		f = l
		g = z
		goto m
	}
	n = l
b:
	h = n
c:
	if h == 0 {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if Q != 2 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if o&1 != 0 {
		goto p
	}
	A = o
q:
	if A != 0 {
		goto d
	}
	Fn10117(m, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
d:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(U+V))) = e
	c = e
	goto g
l:
	h = 0
	goto c
n:
	h = 0
	goto c
o:
	O = Fn10485(m, l0, l1)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		return O
	}
e:
	return 0
p:
	R = *(*int32)(unsafe.Add(a, _consts[97]))
	S = *(*int32)(unsafe.Add(a, uint32(R+o)))
	A = S
	goto q
h:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+60))
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(C) < uint32(i) {
		goto r
	}
	D = i
s:
	E = Y + B - D
	goto i
r:
	D = C
	goto s
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aa = Fn10060(m, p)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto e
	}
	b = aa
	F = 262144
	goto k
}
func Fn10545(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, f, o, i, p, d, q, r, s, t, g, j, u, e, v int32
	var k, w, c, x, y, z, A, B, C, l, D, n, E, F, G int32
	var H int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + h
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if o&1 != 0 {
		goto d
	}
	if f == 0 {
		goto e
	}
	g = b
	j = f
f:
	if j&255 == 10 {
		goto g
	}
	e = g
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if v == 0 {
		c = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	c = e
b:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0+x)))
	z = Fn11308(m, y, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto c
	}
	Fn10094(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if C == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	n = D - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11804(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	return G + 28
d:
	switch f {
	case 0:
		goto i
	default:
	case 10:
		goto j
	}
k:
	d = Fn9465(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	H = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = H
	c = b
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto k
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	c = b
	goto b
a:
	return 0
e:
	Fn10105(m, h, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	g = 25638056
	j = t
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	e = u + 8
	goto h
}
func Fn10925(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, d, B, e, g, j, C, c, k, l, n, D, o, p, E, F int32
	var G, q, b, H, I, r, J, h, K, s, L, t, N, O, P, u int32
	var Q, v, R, S, f, T, U, w, V, i, W, x, X, y, Y, Z int32
	var aa, z int32
	A = m.G0
	d = A - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + B
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if g == 8 {
		u = e
		goto c
	}
	if g == 10 {
		goto f
	}
	c = e
	k = g
g:
	if k&255 == 8 {
		u = c
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == 10 {
		goto h
	}
	o = c
	p = l
i:
	switch p&255 - 2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8, 9, 13, 15:
		goto r
	case 10:
		goto s
	case 11:
		goto t
	case 12:
		goto u
	case 14:
		goto v
	case 16:
		goto w
	case 17:
		goto x
	default:
		q = 8710982
	}
y:
	b = q
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn11880(m, 8566507, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = r
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if K == r {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	t = L - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11804(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = P
z:
	m.G0 = d + 16
	return z
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = l0 + Q
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	f = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if T&64 != 0 {
		goto A
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = U + 1
	w = 262
B:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = w
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if W == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	y = X - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11804(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
e:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = aa + 28
	goto z
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	c = j + 8
	k = C
	goto g
w:
	q = 8705109
	goto y
k:
	b = 8780740
	goto a
j:
	b = 8800673
	goto a
r:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	b = 8493992
	goto a
v:
	b = 8896023
	goto a
u:
	b = 8891287
	goto a
o:
	b = 8414685
	goto a
t:
	b = 8839066
	goto a
s:
	b = 8839331
	goto a
q:
	b = 8869551
	goto a
n:
	b = 8758555
	goto a
m:
	b = 8494133
	goto a
l:
	b = 8459864
	goto a
p:
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b = G + 16
	goto a
h:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = n + 8
	p = D
	goto i
b:
	return 0
A:
	w = 6
	goto B
}
func Fn11391(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, d, r, s, t, u, c, v, w, x, f, g, y, R, z, S int32
	var A, h, B, i, T, U, b, C, D, V, E, F, G, j, k, H int32
	var W, I, X, J, l, K, n, Y, L, e, Z, N, aa, ab, O, o int32
	var ac, p, ad, q, ae, af, P, ag, ah int32
	_ = ag
	Q = m.G0
	d = Q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, _consts[99]))
	if r == 0 {
		goto a
	}
	if l0 == r {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = *(*int32)(unsafe.Add(a, _consts[90]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+260))
	c = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if s == c {
		goto g
	}
	b = s
	C = t
h:
	D = *(*int32)(unsafe.Add(a, uint32(C)+264))
	V = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if V == b {
		goto i
	}
j:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Y == 1 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[99]))
	e = *(*int32)(unsafe.Add(a, uint32(L)+180))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = 136
	if Z&N != N {
		goto k
	}
	if e == 0 {
		goto l
	}
	P = e
m:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	ag = Fn11291(m, P, l1, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	return
g:
	v = 16
	w = l1 + v
	x = u + v
	if w == x {
		goto n
	}
	if c == 0 {
		goto c
	}
	f = w
	g = x
	y = c
o:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[35]))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[35]))))
	if z == A {
		goto p
	}
	i = z - A
d:
	if i == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[90]))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = U
	C = T
	goto h
n:
	i = 0
	goto d
c:
	i = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto d
p:
	h = 1
	B = y - h
	if B != 0 {
		f = f + h
		g = g + h
		y = B
		goto o
	}
	goto c
i:
	E = 16
	F = l1 + E
	G = D + E
	if F == G {
		goto q
	}
	if b == 0 {
		goto e
	}
	j = F
	k = G
	H = b
r:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[35]))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[35]))))
	if I == J {
		goto s
	}
	n = I - J
f:
	if n == 0 {
		goto a
	}
	goto j
q:
	n = 0
	goto f
e:
	n = base.B2i32(uint32(b) < uint32(b)) - base.B2i32(uint32(b) < uint32(b))
	goto f
s:
	l = 1
	K = H - l
	if K != 0 {
		j = j + l
		k = k + l
		H = K
		goto r
	}
	goto e
k:
	if e != 0 {
		goto t
	}
	o = L
u:
	*(*int32)(unsafe.Add(a, _consts[99])) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ac & -8388609
	goto a
t:
	Fn11320(m, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	Fn9487(m, e)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		O = *(*int32)(unsafe.Add(a, _consts[99]))
		*(*int32)(unsafe.Add(a, uint32(O)+180)) = 0
		o = O
		goto u
	}
b:
	return
l:
	p = Fn9467(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	q = 0
	Fn11260(m, p, q, q, q)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(af)+180)) = p
	P = p
	goto m
}
func Fn11475(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, b, l, n, o, p int64
	var q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int32
	_, _, _, _, _, _ = q, r, s, u, v, z
	c = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	d = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
	f = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = f
	q = 25642756
	g = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = g
	*(*int32)(unsafe.Add(a, _consts[105])) = 0
	*(*int64)(unsafe.Add(a, _consts[106])) = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = 4
	h = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = h
	r = 25642792
	i = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = i
	*(*int32)(unsafe.Add(a, _consts[109])) = 0
	*(*int64)(unsafe.Add(a, _consts[110])) = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = 8
	s = 25642788
	t = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = t
	u = 25642780
	j = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = j
	v = 25642772
	k = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = k
	w = 0
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(w)
	b = 0
	*(*int64)(unsafe.Add(a, _consts[112])) = b
	*(*int64)(unsafe.Add(a, _consts[113])) = b
	l = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = l
	n = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = n
	o = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = o
	x = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = x
	y = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y
	z = 25637636
	p = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = 0
	A = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = A
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = base.I64_rotl(p, int64(32))
	B = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = B
	C = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = C
	D = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = D
	E = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = E
	return
}
func Fn11512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, l, e, n, o, O, P, aO, aP, aQ, Q, aR, R, S, T int32
	var U, p, V, aS, W, f, aT, q, r, s, X, Y, aU, aV, aW, Z int32
	var aX, t, aa, ab, ac, ad, aY, u, ae, aZ, a0, v, g, w, x, af int32
	var ag, a1, a2, a3, ah, a4, ai, aj, ak, al, y, am, a5, an, h, a6 int32
	var z, A, B, ao, ap, a7, a8, a9, aq, ba, C, ar, as, at, au, bb int32
	var D, av, bc, k, aw, bd, be, E, i, F, G, ax, ay, bf, bg, bh int32
	var az, bi, aA, aB, aC, aD, H, aE, bj, aF, j, bk, I, J, K, aG int32
	var aH, bl, bm, bn, aI, bo, L, aJ, aK, aL, aM, bp, N, aN, bq, c int32
	d = m.G0
	b = d + -64
	m.G0 = b
	if l0 == 0 {
		goto p
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if a0 != 9 {
		goto q
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aw == l2 {
		goto r
	}
	if l3 != aw {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)+16))
	c = be
a:
	m.G0 = b - -64
	return c
p:
	l = 0
	if l1 == l {
		c = l
		goto a
	}
	e = d + -4
	n = *(*int32)(unsafe.Add(a, _consts[21]))
	if n == 0 {
		goto s
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if O != 1 {
		goto t
	}
	U = o
u:
	p = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if e != 0 {
		goto v
	}
w:
	if p == 0 {
		goto x
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = aS + 16
b:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[21]))
	if r == q {
		u = q
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if X == 1 {
		ad = s
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+24)))
	if aU&252 == 204 {
		goto y
	}
	t = s
	aa = X
z:
	switch aa - 1 {
	case 0:
		ad = t
		goto h
	case 1:
		goto A
	default:
		u = q
	}
g:
	ae = u
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn11880(m, 8931327, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto e
	}
	c = l
	goto a
i:
	W = 9357320
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	f = W
	goto b
s:
	if e != 0 {
		goto i
	}
	f = 9357320
	goto b
C:
	if e != 0 {
		goto i
	}
	f = 9357320
	goto b
t:
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(P)+24)))
	if aO&252 == 204 {
		goto D
	}
	R = o
	S = O
E:
	T = 1
	if uint32(T) < uint32((S-T)&255) {
		goto C
	}
	U = R
	goto u
D:
	aP = *(*int32)(unsafe.Add(a, _consts[124]))
	aQ = *(*int32)(unsafe.Add(a, uint32(P)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(aP+aQ<<2)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	R = Q
	S = aR
	goto E
v:
	if p != 0 {
		goto F
	}
	V = 9357320
G:
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	goto w
F:
	V = 9159636
	goto G
x:
	f = 9357320
	goto b
h:
	aY = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	u = aY + 16
	goto g
A:
	ab = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ab != 0 {
		goto H
	}
	ac = 8676233
I:
	ae = ac
	goto B
y:
	aV = *(*int32)(unsafe.Add(a, _consts[124]))
	aW = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(aV+aW<<2)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	t = Z
	aa = aX
	goto z
H:
	ac = ab + 16
	goto I
e:
	return 0
q:
	v = 0
	if l1 == v {
		c = v
		goto a
	}
	g = d + -4
	w = *(*int32)(unsafe.Add(a, _consts[21]))
	if w == 0 {
		goto J
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if af != 1 {
		goto K
	}
	al = x
L:
	y = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if g != 0 {
		goto M
	}
N:
	if y == 0 {
		goto O
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h = a5 + 16
c:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[21]))
	if A == z {
		D = z
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ao == 1 {
		au = B
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+24)))
	if a7&252 == 204 {
		goto P
	}
	C = B
	ar = ao
Q:
	switch ar - 1 {
	case 0:
		au = C
		goto k
	case 1:
		goto R
	default:
		D = z
	}
j:
	av = D
S:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	Fn11880(m, 8869225, d+-32)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto e
	}
	c = v
	goto a
l:
	an = 9357320
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	h = an
	goto c
J:
	if g != 0 {
		goto l
	}
	h = 9357320
	goto c
T:
	if g != 0 {
		goto l
	}
	h = 9357320
	goto c
K:
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+24)))
	if a1&252 == 204 {
		goto U
	}
	ai = x
	aj = af
V:
	ak = 1
	if uint32(ak) < uint32((aj-ak)&255) {
		goto T
	}
	al = ai
	goto L
U:
	a2 = *(*int32)(unsafe.Add(a, _consts[124]))
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(a2+a3<<2)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	ai = ah
	aj = a4
	goto V
M:
	if y != 0 {
		goto W
	}
	am = 9357320
X:
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	goto N
W:
	am = 9159636
	goto X
O:
	h = 9357320
	goto c
k:
	bb = *(*int32)(unsafe.Add(a, uint32(au)+8))
	D = bb + 16
	goto j
R:
	as = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if as != 0 {
		goto Y
	}
	at = 8676233
Z:
	av = at
	goto S
P:
	a8 = *(*int32)(unsafe.Add(a, _consts[124]))
	a9 = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(a8+a9<<2)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	C = aq
	ar = ba
	goto Q
Y:
	at = as + 16
	goto Z
f:
	E = 0
	if l1 == E {
		c = E
		goto a
	}
	i = d + -4
	F = *(*int32)(unsafe.Add(a, _consts[21]))
	if F == 0 {
		goto aa
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ax != 1 {
		goto ab
	}
	aD = G
ac:
	H = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if i != 0 {
		goto ad
	}
ae:
	if H == 0 {
		goto af
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)+4))
	j = bj + 16
d:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[21]))
	if J == I {
		N = I
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aG == 1 {
		aM = K
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(J)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+24)))
	if bl&252 == 204 {
		goto ag
	}
	L = K
	aJ = aG
ah:
	switch aJ - 1 {
	case 0:
		aM = L
		goto n
	case 1:
		goto ai
	default:
		N = I
	}
m:
	aN = N
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	Fn11880(m, 8869280, d+-48)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto e
	}
	c = E
	goto a
r:
	bd = *(*int32)(unsafe.Add(a, uint32(k)+16))
	c = bd
	goto a
o:
	aF = 9357320
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	j = aF
	goto d
aa:
	if i != 0 {
		goto o
	}
	j = 9357320
	goto d
ak:
	if i != 0 {
		goto o
	}
	j = 9357320
	goto d
ab:
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+24)))
	if bf&252 == 204 {
		goto al
	}
	aA = G
	aB = ax
am:
	aC = 1
	if uint32(aC) < uint32((aB-aC)&255) {
		goto ak
	}
	aD = aA
	goto ac
al:
	bg = *(*int32)(unsafe.Add(a, _consts[124]))
	bh = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	az = *(*int32)(unsafe.Add(a, uint32(bg+bh<<2)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	aA = az
	aB = bi
	goto am
ad:
	if H != 0 {
		goto an
	}
	aE = 9357320
ao:
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	goto ae
an:
	aE = 9159636
	goto ao
af:
	j = 9357320
	goto d
n:
	bp = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	N = bp + 16
	goto m
ai:
	aK = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if aK != 0 {
		goto ap
	}
	aL = 8676233
aq:
	aN = aL
	goto aj
ag:
	bm = *(*int32)(unsafe.Add(a, _consts[124]))
	bn = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(bm+bn<<2)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	L = aI
	aJ = bo
	goto ah
ap:
	aL = aK + 16
	goto aq
}
func Fn11731(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, g, h, d, i, j, e, k, l, a, n, o, f, p, q int32
	if l0 <= 127 {
		goto c
	}
	if l0 <= 4095 {
		goto d
	}
	if 32767 < l0 {
		goto e
	}
	if l0 == 4096 {
		goto f
	}
	a = 232
a:
	n = *(*int32)(unsafe.Add(b, _consts[90]))
	o = *(*int32)(unsafe.Add(b, uint32(n+a)))
	f = Fn9669(m, o)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = 1
	*(*uint16)(unsafe.Add(b, uint32(f)+2)) = uint16(q)
	return f
g:
	a = 244
	goto a
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e = Fn9675(m, 1)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = 15
	*(*uint16)(unsafe.Add(b, uint32(e)+2)) = uint16(l)
	return e
j:
	d = Fn9675(m, 1)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = 7
	*(*uint16)(unsafe.Add(b, uint32(d)+2)) = uint16(j)
	return d
f:
	c = Fn9675(m, 1)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = 12
	*(*uint16)(unsafe.Add(b, uint32(c)+2)) = uint16(h)
	return c
k:
	a = 252
	goto a
e:
	if l0 == 32768 {
		goto i
	}
	a = 236
	goto a
l:
	a = 212
	goto a
m:
	a = 120
	goto a
n:
	a = 220
	goto a
o:
	a = 216
	goto a
p:
	a = 240
	goto a
c:
	switch l0 - 3 {
	case 0, 2, 3, 4, 6, 7, 8, 10, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60:
		goto h
	case 1:
		goto p
	case 5:
		goto g
	case 9:
		goto l
	case 13:
		goto o
	case 29:
		goto n
	case 61:
		goto m
	default:
		a = 248
		goto a
	}
d:
	if l0 == 128 {
		goto j
	}
	if l0 != 256 {
		goto k
	}
	a = 16
	goto a
b:
	return 0
}
func Fn11775(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, p, C, D, E, F, G, H, I, J, e, q, r int32
	var s, f, c, t, d, K, g, u, L, h, v, N, i, w, O, j int32
	var x, P, k, y, Q, z, A, R, B int32
	l = 5381
	if 8 <= uint32(l1) {
		goto g
	}
	c = l0
	t = l1
	d = l
h:
	switch t - 1 {
	case 0:
		z = c
		A = d
		goto a
	case 1:
		k = c
		y = d
		goto b
	case 2:
		j = c
		x = d
		goto c
	case 3:
		i = c
		w = d
		goto d
	case 4:
		h = c
		v = d
		goto e
	case 5:
		g = c
		u = d
		goto f
	case 6:
		goto i
	default:
		B = d
	}
j:
	return B | -2147483648
g:
	b = l0
	n = l1
	o = l
k:
	p = 7
	C = int32(*(*int8)(unsafe.Add(a, uint32(b+p))))
	D = int32(*(*int8)(unsafe.Add(a, uint32(b+6))))
	E = int32(*(*int8)(unsafe.Add(a, uint32(b+5))))
	F = int32(*(*int8)(unsafe.Add(a, uint32(b+4))))
	G = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
	H = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	I = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	J = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	e = 33
	q = C + (D+(E+(F+(G+(H+(I+(J+o*e)*e)*e)*e)*e)*e)*e)*e
	r = 8
	s = b + r
	f = n - r
	if uint32(p) < uint32(f) {
		b = s
		n = f
		o = q
		goto k
	}
	c = s
	t = f
	d = q
	goto h
a:
	R = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	B = R + A*33
	goto j
b:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	z = k + 1
	A = Q + y*33
	goto a
c:
	P = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	k = j + 1
	y = P + x*33
	goto b
d:
	O = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	j = i + 1
	x = O + w*33
	goto c
e:
	N = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	i = h + 1
	w = N + v*33
	goto d
f:
	L = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	h = g + 1
	v = L + u*33
	goto e
i:
	K = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	g = c + 1
	u = K + d*33
	goto f
}
func Fn11828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, c, k, B, n, o, C, p, q, r, D, d, i, g, s, E int32
	var F, G, t, H, u, I, v, w, j, J, K, x, l, f, y, L int32
	var N, O, b, P, h, Q, R, S, T, U, z, V, e int32
	var W int64
	A = m.G0
	c = A - 32
	m.G0 = c
	if l1 == 0 {
		goto f
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if n == 10 {
		goto g
	}
	p = l1
	q = n
h:
	if q&255 != 8 {
		goto i
	}
	d = l0 - 48
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	g = int32(uint32(i) >> 3)
	s = 0
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if E&4 != 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = *(*int32)(unsafe.Add(a, uint32(u+(I|g)<<2)))
	if v == -1 {
		l = s
		goto c
	}
	w = v
k:
	j = w + u
	J = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if J != g {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if K != 0 {
		goto d
	}
	f = j
e:
	y = 1
	if uint32(l2-y) <= uint32(y) {
		goto l
	}
	if f != 0 {
		e = f
		goto a
	}
	if l2 == 3 {
		e = 0
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	U = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	z = 0
	Fn11878(m, z, 8631773, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	e = z
a:
	m.G0 = c + 32
	return e
f:
	k = 0
	Fn11878(m, k, 8631748, k)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		e = k
		goto a
	}
b:
	return 0
g:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	p = o + 8
	q = C
	goto h
i:
	r = 0
	Fn11880(m, 8491535, r)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	e = r
	goto a
c:
	f = l
	goto e
j:
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(g) < uint32(F) {
		goto m
	}
n:
	f = 0
	goto e
m:
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = G + g<<4
	H = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if H != 0 {
		l = t
		goto c
	}
	goto n
o:
	l = s
	goto c
d:
	x = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if x != -1 {
		w = x
		goto k
	}
	goto o
l:
	if f == 0 {
		goto p
	}
	b = f
q:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if P == 10 {
		e = b
		goto a
	}
	h = Fn9465(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 111669149697
	W = *(*int64)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	e = b
	goto a
p:
	Fn11818(m, i, d|1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	N = Fn11307(m, d, g, c+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	b = N
	goto q
}
func Fn11963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, d, i, j, k, u, v, w, b, c, l, n, o, x, y, z int32
	var e, h, p, q, r, A, B, C, s, D, t, f int32
	_ = D
	g = 0
	if uint32(l1) < uint32(l2) {
		goto b
	}
c:
	f = 1
a:
	return f
b:
	d = l1
d:
	i = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	j = i & 255
	if 0 <= i {
		goto e
	}
	k = d + 4
	if uint32(l2) <= uint32(k) {
		goto f
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	b = u | (j<<24&2130706432 | v<<16 | w<<8)
	c = k
g:
	if uint32(l2) <= uint32(c) {
		f = g
		goto a
	}
	l = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	n = l & 255
	if 0 <= l {
		goto h
	}
	o = c + 4
	if uint32(l2) <= uint32(o) {
		f = g
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	e = o
	h = x | (n<<24&2130706432 | y<<16 | z<<8)
i:
	p = b + h
	if uint32(l2-e) < uint32(p) {
		f = g
		goto a
	}
	if 3 <= uint32(b) {
		goto j
	}
	s = b
k:
	D = Fn11964(m, l0+8268, s, e, b, b+e, h)
	a = m.M
	t = e + p
	if uint32(t) < uint32(l2) {
		d = t
		goto d
	}
	goto c
e:
	b = j
	c = d + 1
	goto g
f:
	return 0
h:
	e = c + 1
	h = n
	goto i
j:
	q = e + b
	r = 2
	A = int32(*(*uint8)(unsafe.Add(a, uint32(q-r))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(q-1))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	s = b + A<<4 + (B+C)<<(uint(r)%32)
	goto k
}
func Fn12004(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, c, n, b, j, x, y, o, z, d, A, p, B, C, D, e int32
	var E, q, F, G, H, f, I, r, J, K, L, g, N, s, O, P int32
	var Q, h, R, t, S, T, U, i, V, u, W, X, k, Y, Z, v int32
	var l int32
	w = m.G0
	c = w - 16
	m.G0 = c
	n = Fn28022(m, l0)
	a = m.M
	if uint32(n) < 6 {
		goto a
	}
	b = l0 + n
	j = b - 6
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(j+4))))
	if x^1482184792|(y^22616) != 0 {
		goto a
	}
	o = 100
c:
	z = m.G0
	d = z - 16
	m.G0 = d
d:
	A = Fn27788(m, d+12, 4)
	a = m.M
	if A != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(p) < 4 {
		goto d
	}
	m.G0 = d + 16
	B = base.I32_rem_u_s(p, int32(62))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(C)
	D = m.G0
	e = D - 16
	m.G0 = e
f:
	E = Fn27788(m, e+12, 4)
	a = m.M
	if E != 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(q) < 4 {
		goto f
	}
	m.G0 = e + 16
	F = base.I32_rem_u_s(q, int32(62))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(b-5))) = uint8(G)
	H = m.G0
	f = H - 16
	m.G0 = f
h:
	I = Fn27788(m, f+12, 4)
	a = m.M
	if I != 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(r) < 4 {
		goto h
	}
	m.G0 = f + 16
	J = base.I32_rem_u_s(r, int32(62))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(b-4))) = uint8(K)
	L = m.G0
	g = L - 16
	m.G0 = g
j:
	N = Fn27788(m, g+12, 4)
	a = m.M
	if N != 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(s) < 4 {
		goto j
	}
	m.G0 = g + 16
	O = base.I32_rem_u_s(s, int32(62))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(b-3))) = uint8(P)
	Q = m.G0
	h = Q - 16
	m.G0 = h
l:
	R = Fn27788(m, h+12, 4)
	a = m.M
	if R != 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(t) < 4 {
		goto l
	}
	m.G0 = h + 16
	S = base.I32_rem_u_s(t, int32(62))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(b-2))) = uint8(T)
	U = m.G0
	i = U - 16
	m.G0 = i
n:
	V = Fn27788(m, i+12, 4)
	a = m.M
	if V != 0 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(u) < 4 {
		goto n
	}
	m.G0 = i + 16
	W = base.I32_rem_u_s(u, int32(62))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(b-1))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(c))) = 384
	k = Fn12042(m, l0, 335564800, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto p
	}
	if 0 <= k {
		l = k
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[16]))
	if Z != 20 {
		l = k
		goto b
	}
	v = o - 1
	if v != 0 {
		o = v
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 20
q:
	l = -1
b:
	m.G0 = c + 16
	return l
a:
	*(*int32)(unsafe.Add(a, _consts[16])) = 28
	goto q
e:
	base.Wasm_trap_unreachable()
	for {
	}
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
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	return 0
}
func Fn12024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, d, t, i, j, k, u, f, b, v, w, l, x, n, o, p int32
	var y, q, g, z, c, A, r, B, h, e int32
	s = m.G0
	d = s - 176
	m.G0 = d
	if l0 < 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[126]))
	if t <= l0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, _consts[127]))
	if i == 0 {
		goto h
	}
	j = i + l0*20
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 <= k {
		f = k
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if u != 1 {
		f = l0
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8
	f = -1
c:
	b = f
a:
	if b < 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, _consts[128]))
	if v <= b {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[129]))
	l = w + b*12
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if x != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	n = 2147483647
	if uint32(n) <= uint32(l2) {
		goto j
	}
	o = l2
k:
	p = l3 & 1
	if l3&64 == 0 {
		goto l
	}
m:
	q = p | 2
n:
	g = m.Gophper.Sock_recv(m, b, l1, o, q, d+16, int32(159), d+12)
	a = m.M
	if 0 <= g {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 0 - g
	e = -1
b:
	m.G0 = d + 176
	return e
f:
	b = l0
	goto a
g:
	b = l0
	goto a
h:
	b = l0
	goto a
i:
	e = -1
	goto b
d:
	z = m.G0
	c = z - 16
	m.G0 = c
	if 4 <= uint32(l3) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	A = m.Wasi_snapshot_preview1.Sock_recv(m, b, c+8, int32(1), l3, c+4, c+2)
	a = m.M
	r = A & 65535
	if r != 0 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = B
e:
	m.G0 = c + 16
	e = h
	goto b
j:
	o = n
	goto k
l:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if y != 1 {
		q = p
		goto n
	}
	goto m
o:
	e = g
	goto b
p:
	*(*int32)(unsafe.Add(a, _consts[16])) = 58
	h = -1
	goto e
q:
	*(*int32)(unsafe.Add(a, _consts[16])) = r
	h = -1
	goto e
}
func Fn12239(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, x, b, y, z, d, e, A, f, g, B, h, i, C, j int32
	var k, D, l, n, E, o, p, F, q, G, r, H, c, s, t, I int32
	var u, J int32
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[130]))
	b = m.T0[x].(func(*base.Module, int32) int32)(m, 80)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	t = 0
f:
	u = t
g:
	J = m.G0
	m.G0 = J + 32
	return u
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn12232(m, b)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		u = 0
		goto g
	}
a:
	return 0
e:
	base.MemoryFill(m, b, int32(0), int32(80))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto h
	}
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if f != 0 {
		goto j
	}
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if h != 0 {
		goto l
	}
m:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j != 0 {
		goto n
	}
o:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l != 0 {
		goto p
	}
q:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if o != 0 {
		goto r
	}
s:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q != 0 {
		goto t
	}
u:
	t = b
	goto f
h:
	e = Fn12689(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if e == 0 {
		goto b
	}
	goto i
j:
	g = Fn12689(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	if g == 0 {
		goto b
	}
	goto k
l:
	i = Fn12689(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	if i == 0 {
		goto b
	}
	goto m
n:
	k = Fn12689(m, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	if k == 0 {
		goto b
	}
	goto o
p:
	n = Fn12689(m, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	if n == 0 {
		goto b
	}
	goto q
r:
	p = Fn12689(m, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	if p == 0 {
		goto b
	}
	goto s
t:
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	r = Fn12522(m, q, G, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	c = r
v:
	if c != 0 {
		goto w
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	goto u
w:
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if s != 0 {
		c = s
		goto v
	}
	goto c
	goto c
}
func Fn12407(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var s, t, d, u, v, e, w, x, y, j, a, k, l, n, o, p int32
	var h, z, A, f, B, C, q, i, r, b, g, D int32
	if l0 == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	t = m.G0
	d = t - 32
	m.G0 = d
	if l1 == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(c, uint32(l0)+512))
	v = *(*int32)(unsafe.Add(c, uint32(l0)+516))
	e = Fn12245(m, l1, 1, u, v, d+28)
	c = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if e != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(c, uint32(d)+28))
	f = Fn12405(m, s, A)
	c = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	switch f - 1524 {
	case 0:
		goto k
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto e
	case 19:
		i = 2
		goto f
	default:
	}
	if f == 0 {
		goto d
	}
	if f != 1500 {
		goto e
	}
k:
	C = *(*int32)(unsafe.Add(c, uint32(l0)+104))
	if C != 0 {
		goto l
	}
	q = 1
m:
	i = q
f:
	switch f - 1 {
	case 0:
		goto n
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		r = 8783152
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
		goto g
	case 115:
		goto aw
	case 116:
		goto ax
	case 117:
		goto ay
	default:
	}
	switch f - 1500 {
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
		goto g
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
	r = 8849150
r:
	b = r
a:
	g = 0
	*(*int32)(unsafe.Add(c, uint32(d)+20)) = g
	*(*int32)(unsafe.Add(c, uint32(d)+16)) = b
	Fn12393(m, l0, 8, f, i, g, g, g, g, 9315432, d+16)
	c = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
d:
	m.G0 = d + 32
	return
i:
	return
c:
	return
j:
	x = base.B2i32(e != 32)
	if x == 0 {
		goto bu
	}
	switch e - 1 {
	case 0:
		goto bv
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto bw
	case 3:
		goto bx
	case 4:
		goto by
	case 5:
		j = 8783152
		goto bz
	case 6:
		goto bA
	case 7:
		goto bB
	case 8:
		goto bC
	case 17:
		goto bD
	case 18:
		goto bE
	case 19:
		goto bF
	case 20:
		goto bG
	case 22:
		goto bH
	case 23:
		goto bI
	case 24:
		goto bJ
	case 31:
		goto bK
	case 32:
		goto bL
	case 33:
		goto bM
	case 35, 36:
		goto bN
	case 37:
		goto bO
	case 38:
		goto bP
	case 42:
		goto bQ
	case 43:
		goto bR
	case 45:
		goto bS
	case 47:
		goto bT
	case 48:
		goto bU
	case 49:
		goto bV
	case 50:
		goto bW
	case 51:
		goto bX
	case 53:
		goto bY
	case 54:
		goto bZ
	case 55:
		goto b0
	case 56:
		goto b1
	case 58:
		goto b2
	case 59:
		goto b3
	case 60:
		goto b4
	case 61:
		goto b5
	case 63:
		goto b6
	case 66:
		goto b7
	case 68:
		goto b8
	case 69:
		goto b9
	case 70:
		goto ca
	case 72:
		goto cb
	case 73:
		goto cc
	case 74:
		goto cd
	case 77:
		goto ce
	case 78:
		goto cf
	case 79:
		goto cg
	case 80:
		goto ch
	case 81:
		goto ci
	case 82:
		goto cj
	case 83:
		goto ck
	case 84:
		goto cl
	case 85:
		goto cm
	case 87:
		goto cn
	case 88:
		goto co
	case 91:
		goto cp
	case 94:
		goto cq
	case 95:
		goto cr
	case 109:
		goto cs
	case 113:
		goto ct
	case 114:
		goto h
	case 115:
		goto cu
	case 116:
		goto cv
	case 117:
		goto cw
	default:
	}
	switch e - 1500 {
	case 0:
		goto cx
	case 1:
		goto cy
	case 2:
		goto cz
	case 3:
		goto cA
	case 4:
		goto cB
	case 5:
		goto cC
	case 6:
		goto cD
	case 7:
		goto cE
	case 8:
		goto cF
	case 9:
		goto cG
	case 10:
		goto cH
	case 11:
		goto cI
	case 12:
		goto cJ
	case 13:
		goto cK
	case 14:
		goto cL
	case 15:
		goto h
	case 16:
		goto cM
	case 17:
		goto cN
	case 18:
		goto cO
	case 19:
		goto cP
	case 20:
		goto cQ
	case 21:
		goto cR
	case 22:
		goto cS
	case 23:
		goto cT
	case 24:
		goto cU
	case 25:
		goto cV
	case 26:
		goto cW
	case 27:
		goto cX
	case 28:
		goto cY
	case 29:
		goto cZ
	case 30:
		goto c0
	case 31:
		goto c1
	case 32:
		goto c2
	case 33:
		goto c3
	case 34:
		goto c4
	case 35:
		goto c5
	case 36:
		goto c6
	case 37:
		goto c7
	case 38:
		goto c8
	case 39:
		goto c9
	case 40:
		goto da
	case 41:
		goto db
	case 42:
		goto dc
	case 43:
		goto dd
	case 44:
		goto de
	case 45:
		goto df
	case 46:
		goto dg
	case 47:
		goto dh
	case 48:
		goto di
	case 49:
		goto dj
	case 50:
		goto dk
	case 51:
		goto dl
	case 52:
		goto dm
	case 53:
		goto dn
	case 54:
		goto do
	case 55:
		goto dp
	case 56:
		goto dq
	case 57:
		goto dr
	default:
	}
bw:
	j = 8849150
bz:
	a = j
b:
	k = *(*int32)(unsafe.Add(c, uint32(l0)+32))
	*(*int32)(unsafe.Add(c, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(c, uint32(d))) = a
	if k != 0 {
		goto ds
	}
	l = 1
dt:
	n = 3
	if k != 0 {
		goto du
	}
	o = n
dv:
	if e != 32 {
		goto dw
	}
	p = o
dx:
	h = 0
	Fn12393(m, l0, l, e, p, l1, h, h, h, 9313836, d)
	c = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	goto d
bu:
	Fn12309(m, l0, 32, 9314136, l1, 0)
	c = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	goto d
dr:
	a = 8705372
	goto b
dq:
	a = 8403390
	goto b
dp:
	a = 8797792
	goto b
do:
	a = 8797866
	goto b
dn:
	a = 8720747
	goto b
dm:
	a = 8914424
	goto b
dl:
	a = 8908609
	goto b
dk:
	a = 8484656
	goto b
dj:
	a = 8591578
	goto b
di:
	a = 8711045
	goto b
dh:
	a = 8436836
	goto b
dg:
	a = 8591656
	goto b
df:
	a = 8591383
	goto b
de:
	a = 8589915
	goto b
dd:
	a = 8392765
	goto b
dc:
	a = 8722360
	goto b
db:
	a = 8438022
	goto b
da:
	a = 8511833
	goto b
c9:
	a = 8723254
	goto b
c8:
	a = 8698931
	goto b
c7:
	a = 8844622
	goto b
c6:
	a = 8817127
	goto b
c5:
	a = 8899119
	goto b
c4:
	a = 8510796
	goto b
c3:
	a = 8660561
	goto b
c2:
	a = 8903238
	goto b
c1:
	a = 8391061
	goto b
c0:
	a = 8396221
	goto b
cZ:
	a = 8905222
	goto b
cY:
	a = 8873814
	goto b
cX:
	a = 8875556
	goto b
cW:
	a = 8839939
	goto b
cV:
	a = 8589450
	goto b
cU:
	a = 8395835
	goto b
cT:
	a = 8873838
	goto b
cS:
	a = 8698858
	goto b
cR:
	a = 8751694
	goto b
cQ:
	a = 8736943
	goto b
cP:
	a = 8533830
	goto b
cO:
	a = 8547924
	goto b
cN:
	a = 8396347
	goto b
cM:
	a = 8589069
	goto b
cL:
	a = 8712721
	goto b
cK:
	a = 8510709
	goto b
cJ:
	a = 8845017
	goto b
cI:
	a = 8510917
	goto b
cH:
	a = 8501176
	goto b
cG:
	a = 8590756
	goto b
cF:
	a = 8935961
	goto b
cE:
	a = 8543838
	goto b
cD:
	a = 8929153
	goto b
cC:
	a = 8394606
	goto b
cB:
	a = 8849449
	goto b
cA:
	a = 8583321
	goto b
cz:
	a = 8839376
	goto b
cy:
	a = 8931064
	goto b
cx:
	a = 8592838
	goto b
bC:
	a = 8602389
	goto b
bK:
	a = 8763428
	goto b
cv:
	a = 8392796
	goto b
cu:
	a = 8552143
	goto b
h:
	a = 8464349
	goto b
ct:
	a = 8936248
	goto b
ch:
	a = 8763089
	goto b
cs:
	a = 8751793
	goto b
cr:
	a = 8670256
	goto b
cm:
	a = 8721832
	goto b
cl:
	a = 8937337
	goto b
by:
	a = 8464831
	goto b
bx:
	a = 8391081
	goto b
ce:
	a = 9266922
	goto b
cf:
	a = 8827326
	goto b
bL:
	a = 9287843
	goto b
bM:
	a = 9272893
	goto b
cd:
	a = 9270200
	goto b
cc:
	a = 8881637
	goto b
b4:
	a = 8908880
	goto b
bH:
	a = 9270217
	goto b
ci:
	a = 8818044
	goto b
b1:
	a = 8908325
	goto b
b0:
	a = 8918549
	goto b
b2:
	a = 8916617
	goto b
cq:
	a = 8907959
	goto b
b3:
	a = 8481290
	goto b
cw:
	a = 8481430
	goto b
cj:
	a = 8908250
	goto b
cb:
	a = 9270187
	goto b
bG:
	a = 8481369
	goto b
bZ:
	a = 8908404
	goto b
bY:
	a = 8908442
	goto b
b8:
	a = 8908287
	goto b
bX:
	a = 8908364
	goto b
bW:
	a = 8661045
	goto b
b7:
	a = 8661005
	goto b
bV:
	a = 8660963
	goto b
cp:
	a = 8896529
	goto b
ck:
	a = 8918363
	goto b
bU:
	a = 8661506
	goto b
bT:
	a = 8807457
	goto b
b6:
	a = 8827872
	goto b
bS:
	a = 8826295
	goto b
cg:
	a = 9236958
	goto b
ca:
	a = 8753954
	goto b
b9:
	a = 8754105
	goto b
b5:
	a = 8460419
	goto b
bR:
	a = 8908507
	goto b
bQ:
	a = 8908477
	goto b
bO:
	a = 8539076
	goto b
bP:
	a = 8908583
	goto b
cn:
	a = 8481327
	goto b
bN:
	a = 8908554
	goto b
co:
	a = 8626875
	goto b
bJ:
	a = 9270242
	goto b
bI:
	a = 8826919
	goto b
bF:
	a = 8746451
	goto b
bE:
	a = 8746413
	goto b
bD:
	a = 8464776
	goto b
bv:
	a = 8591181
	goto b
bB:
	a = 8784159
	goto b
bA:
	a = 8783187
	goto b
ds:
	l = 5
	goto dt
du:
	o = 2
	goto dv
dw:
	p = n
	goto dx
e:
	i = 3
	goto f
l:
	q = 2
	goto m
bt:
	b = 8705372
	goto a
bs:
	b = 8403390
	goto a
br:
	b = 8797792
	goto a
bq:
	b = 8797866
	goto a
bp:
	b = 8720747
	goto a
bo:
	b = 8914424
	goto a
bn:
	b = 8908609
	goto a
bm:
	b = 8484656
	goto a
bl:
	b = 8591578
	goto a
bk:
	b = 8711045
	goto a
bj:
	b = 8436836
	goto a
bi:
	b = 8591656
	goto a
bh:
	b = 8591383
	goto a
bg:
	b = 8589915
	goto a
bf:
	b = 8392765
	goto a
be:
	b = 8722360
	goto a
bd:
	b = 8438022
	goto a
bc:
	b = 8511833
	goto a
bb:
	b = 8723254
	goto a
ba:
	b = 8698931
	goto a
a9:
	b = 8844622
	goto a
a8:
	b = 8817127
	goto a
a7:
	b = 8899119
	goto a
a6:
	b = 8510796
	goto a
a5:
	b = 8660561
	goto a
a4:
	b = 8903238
	goto a
a3:
	b = 8391061
	goto a
a2:
	b = 8396221
	goto a
a1:
	b = 8905222
	goto a
a0:
	b = 8873814
	goto a
aZ:
	b = 8875556
	goto a
aY:
	b = 8839939
	goto a
aX:
	b = 8589450
	goto a
aW:
	b = 8395835
	goto a
aV:
	b = 8873838
	goto a
aU:
	b = 8698858
	goto a
aT:
	b = 8751694
	goto a
aS:
	b = 8736943
	goto a
aR:
	b = 8533830
	goto a
aQ:
	b = 8547924
	goto a
aP:
	b = 8396347
	goto a
aO:
	b = 8589069
	goto a
aN:
	b = 8712721
	goto a
aM:
	b = 8510709
	goto a
aL:
	b = 8845017
	goto a
aK:
	b = 8510917
	goto a
aJ:
	b = 8501176
	goto a
aI:
	b = 8590756
	goto a
aH:
	b = 8935961
	goto a
aG:
	b = 8543838
	goto a
aF:
	b = 8929153
	goto a
aE:
	b = 8394606
	goto a
aD:
	b = 8849449
	goto a
aC:
	b = 8583321
	goto a
aB:
	b = 8839376
	goto a
aA:
	b = 8931064
	goto a
az:
	b = 8592838
	goto a
u:
	b = 8602389
	goto a
C:
	b = 8763428
	goto a
ax:
	b = 8392796
	goto a
aw:
	b = 8552143
	goto a
g:
	b = 8464349
	goto a
av:
	b = 8936248
	goto a
aj:
	b = 8763089
	goto a
au:
	b = 8751793
	goto a
at:
	b = 8670256
	goto a
ao:
	b = 8721832
	goto a
an:
	b = 8937337
	goto a
q:
	b = 8464831
	goto a
p:
	b = 8391081
	goto a
ag:
	b = 9266922
	goto a
ah:
	b = 8827326
	goto a
D:
	b = 9287843
	goto a
E:
	b = 9272893
	goto a
af:
	b = 9270200
	goto a
ae:
	b = 8881637
	goto a
W:
	b = 8908880
	goto a
z:
	b = 9270217
	goto a
ak:
	b = 8818044
	goto a
T:
	b = 8908325
	goto a
S:
	b = 8918549
	goto a
U:
	b = 8916617
	goto a
as:
	b = 8907959
	goto a
V:
	b = 8481290
	goto a
ay:
	b = 8481430
	goto a
al:
	b = 8908250
	goto a
ad:
	b = 9270187
	goto a
y:
	b = 8481369
	goto a
R:
	b = 8908404
	goto a
Q:
	b = 8908442
	goto a
aa:
	b = 8908287
	goto a
P:
	b = 8908364
	goto a
O:
	b = 8661045
	goto a
Z:
	b = 8661005
	goto a
N:
	b = 8660963
	goto a
ar:
	b = 8896529
	goto a
am:
	b = 8918363
	goto a
M:
	b = 8661506
	goto a
L:
	b = 8807457
	goto a
Y:
	b = 8827872
	goto a
K:
	b = 8826295
	goto a
ai:
	b = 9236958
	goto a
ac:
	b = 8753954
	goto a
ab:
	b = 8754105
	goto a
X:
	b = 8460419
	goto a
J:
	b = 8908507
	goto a
I:
	b = 8908477
	goto a
G:
	b = 8539076
	goto a
H:
	b = 8908583
	goto a
ap:
	b = 8481327
	goto a
F:
	b = 8908554
	goto a
aq:
	b = 8626875
	goto a
B:
	b = 9270242
	goto a
A:
	b = 8826919
	goto a
x:
	b = 8746451
	goto a
w:
	b = 8746413
	goto a
v:
	b = 8464776
	goto a
n:
	b = 8591181
	goto a
t:
	b = 8784159
	goto a
s:
	b = 8783187
	goto a
}
func Fn12471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, C, D, E, F, b, G, u, H, v, I, f, j, k, l, n int32
	var w, J, x, c, K, g, d, o, p, q, r, y, L, z, e, N int32
	var A, O, P, B, Q, R, S, T, s, h, U int32
	var t int64
	i = 0
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < i {
		goto i
	}
	if l0 != 0 {
		goto j
	}
k:
	F = *(*int32)(unsafe.Add(a, _consts[130]))
	b = m.T0[F].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if b == 0 {
		s = i
		goto f
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 18
	if l1 != 0 {
		goto l
	}
m:
	if l2 != 0 {
		goto n
	}
o:
	if l0 == 0 {
		goto p
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
		goto q
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j == k {
		goto r
	}
	if j == 0 {
		goto s
	}
	if k == 0 {
		goto t
	}
	l = j
	n = k
u:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if w != J {
		goto v
	}
	x = 1
	if w != 0 {
		l = l + x
		n = n + x
		goto u
	}
	c = 1
b:
	if c != 0 {
		goto w
	}
x:
	g = f
g:
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
		goto y
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o == p {
		goto z
	}
	if o == 0 {
		goto A
	}
	if p == 0 {
		goto B
	}
	q = o
	r = p
C:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if y != L {
		goto D
	}
	z = 1
	if y != 0 {
		q = q + z
		r = r + z
		goto C
	}
	e = 1
c:
	if e == 0 {
		g = d
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N == 0 {
		g = d
		goto g
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A != 0 {
		goto E
	}
F:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if B != 0 {
		goto G
	}
h:
	S = *(*int32)(unsafe.Add(a, _consts[13]))
	m.T0[S].(func(*base.Module, int32))(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = 0
f:
	h = s
e:
	U = m.G0
	m.G0 = U + 32
	return h
i:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	h = b
	goto e
j:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if E != 1 {
		s = i
		goto f
	}
	goto k
a:
	return 0
l:
	u = Fn12689(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	if u == 0 {
		goto d
	}
	goto m
n:
	v = Fn12689(m, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	if v == 0 {
		goto d
	}
	goto o
p:
	h = b
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b
	h = b
	goto e
r:
	c = 1
	goto b
s:
	c = 0
	goto b
t:
	c = 0
	goto b
v:
	c = 0
	goto b
w:
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if K != 0 {
		goto d
	}
	goto x
z:
	e = 1
	goto c
A:
	e = 0
	goto c
B:
	e = 0
	goto c
D:
	e = 0
	goto c
E:
	O = *(*int32)(unsafe.Add(a, _consts[13]))
	m.T0[O].(func(*base.Module, int32))(m, A)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto F
G:
	Q = *(*int32)(unsafe.Add(a, _consts[13]))
	m.T0[Q].(func(*base.Module, int32))(m, B)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn12610(m *base.Module, l0 int32) {
	a := m.M
	var q, L, c, N, r, d, s, O, P, Q, R, S, b, t, e, u int32
	var f, T, v, w, n, x, U, V, W, g, y, h, z, i, X, A int32
	var B, o, C, Y, Z, aa, j, D, k, E, l, ab, F, G, p, H int32
	var ac, ad, ae, af, ag, I, ah, ai, J, aj, ak, K, al, am, an, ao int32
	if l0 != 0 {
		goto i
	}
j:
	return
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if q != 0 {
		goto k
	}
	c = 0
l:
	Fn12516(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if r != 0 {
		goto m
	}
n:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if c != 0 {
		goto o
	}
	if b != 0 {
		goto p
	}
q:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if I != 0 {
		goto r
	}
s:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if J == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[13]))
	m.T0[aj].(func(*base.Module, int32))(m, J)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if K != 0 {
		goto t
	}
c:
	an = *(*int32)(unsafe.Add(a, _consts[13]))
	m.T0[an].(func(*base.Module, int32))(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto j
k:
	L = *(*int32)(unsafe.Add(a, uint32(q)+80))
	c = L
	goto l
a:
	return
m:
	d = r
u:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, _consts[13]))
	m.T0[P].(func(*base.Module, int32))(m, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[13]))
	m.T0[R].(func(*base.Module, int32))(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if s != 0 {
		d = s
		goto u
	}
	goto n
o:
	if b == 0 {
		goto d
	}
	t = -1
	if b == 0 {
		n = t
		goto e
	}
	e = c
v:
	if e == 0 {
		n = t
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if u != 0 {
		goto w
	}
x:
	w = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if w != 0 {
		e = w
		goto v
	}
	n = 0
e:
	x = n
y:
	if x != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	V = *(*int32)(unsafe.Add(a, _consts[13]))
	m.T0[V].(func(*base.Module, int32))(m, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto f
	}
	y = -1
	if g == 0 {
		o = y
		goto g
	}
	h = c
z:
	if h == 0 {
		o = y
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if z != 0 {
		goto A
	}
B:
	B = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if B != 0 {
		h = B
		goto z
	}
	o = 0
g:
	C = o
C:
	if C != 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = *(*int32)(unsafe.Add(a, _consts[13]))
	m.T0[Z].(func(*base.Module, int32))(m, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if j == 0 {
		goto b
	}
	D = -1
	if j == 0 {
		p = D
		goto h
	}
	k = c
D:
	if k == 0 {
		p = D
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if E != 0 {
		goto E
	}
F:
	G = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if G != 0 {
		k = G
		goto D
	}
	p = 0
h:
	H = p
G:
	if H != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ad = *(*int32)(unsafe.Add(a, _consts[13]))
	m.T0[ad].(func(*base.Module, int32))(m, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
w:
	f = u
H:
	if uint32(b) < uint32(f+20) {
		goto I
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if !(uint32(T) < uint32(b)) {
		x = 1
		goto y
	}
I:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if v != 0 {
		f = v
		goto H
	}
	goto x
A:
	i = z
J:
	if uint32(g) < uint32(i+20) {
		goto K
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if !(uint32(X) < uint32(g)) {
		C = 1
		goto C
	}
K:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A != 0 {
		i = A
		goto J
	}
	goto B
E:
	l = E
L:
	if uint32(j) < uint32(l+20) {
		goto M
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if !(uint32(ab) < uint32(j)) {
		H = 1
		goto G
	}
M:
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if F != 0 {
		l = F
		goto L
	}
	goto F
p:
	af = *(*int32)(unsafe.Add(a, _consts[13]))
	m.T0[af].(func(*base.Module, int32))(m, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto q
r:
	ah = *(*int32)(unsafe.Add(a, _consts[13]))
	m.T0[ah].(func(*base.Module, int32))(m, I)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto s
t:
	al = *(*int32)(unsafe.Add(a, _consts[13]))
	m.T0[al].(func(*base.Module, int32))(m, K)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12641(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, A, d, c, B, f, p, C, q, r, s, D, E, t, u, g int32
	var F, G, b, v, h, j, k, w, H, I, J, K, L, i, l, x int32
	var y, n, z, e int32
	_ = F
	o = 0
	A = m.G0
	d = A - 16
	m.G0 = d
	if l0 == o {
		goto e
	}
	c = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if B <= 0 {
		e = c
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
		e = c
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if p == 0 {
		b = c
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if C != 4 {
		b = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if q == 0 {
		b = c
		goto a
	}
	r = 0
	s = Fn12843(m, q, r, r)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	if 0 < s {
		b = c
		goto a
	}
	if s == -5 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	g = 0
	F = Fn12600(m, l0, t, 504, 2, u, g, g, g, 9317660, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	b = g
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v <= 0 {
		e = b
		goto b
	}
	h = v - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = h
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	k = j + h*12
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	if w == 0 {
		i = h
		l = j
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(w)+36))
	if H != 4 {
		i = h
		l = j
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Fn12842(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	i = K
	l = L
d:
	x = 12
	y = l + i*x
	n = 0
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = n
	if n < i {
		goto g
	}
	z = n
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z
	e = b
b:
	m.G0 = d + 16
	return e
e:
	e = o
	goto b
c:
	return 0
f:
	Fn12597(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	b = 0
	goto a
g:
	z = y - x
	goto h
}
func Fn12726(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, g, n, h, o, p, q, r, s, t, d, e, u, i, z int32
	var b, c, f, v, w, A, B, j, x, y, C int32
	if l0 == 0 {
		goto d
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k == 0 {
		goto a
	}
	l = 1
	g = l0 + l
	n = k
	h = l
e:
	o = 0
	p = n & 255
	q = p - 9
	if 23 < uint32(q) {
		goto f
	}
	r = 1
	if r<<(uint(q)%32)&8388627 == 0 {
		d = r
		e = o
		goto b
	}
	s = base.B2i32(h == 0) & base.B2i32(p == 32)
	if s != 0 {
		goto g
	}
	t = h
h:
	d = s
	e = t
b:
	if d != 0 {
		goto i
	}
j:
	if d == 0 {
		goto a
	}
	if e != 0 {
		goto a
	}
	return 0
d:
	return 0
a:
	i = Fn12689(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto k
	}
	b = l0
	c = i
	f = 0
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch v {
	case 0:
		goto l
	default:
	case 9, 10, 13, 32:
		goto m
	}
	if f != 0 {
		goto n
	}
	j = c
	x = v
o:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(x)
	y = 1
	b = b + y
	c = j + y
	f = 0
	goto c
f:
	d = 1
	e = o
	goto b
g:
	t = 1
	goto h
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if u&255 != 0 {
		g = g + 1
		n = u
		h = e
		goto e
	}
	goto j
k:
	return 0
l:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
	return i
m:
	if c != i {
		goto p
	}
	w = f
q:
	b = b + 1
	f = w
	goto c
p:
	w = 1
	goto q
n:
	A = 32
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	j = c + 1
	x = B
	goto o
}
func Fn13126(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, p, I, v, w, J, K, x, y, L, z, d, N, O, A int32
	var e, f, P, Q, B, k, l, C, R, q, S, T, g, r, U, V int32
	var h, s, t, D, W, E, i, F, X, G, H, Y, Z, aa, n, ab int32
	var u, ac, o, j int32
	b = l0
	c = l1
j:
	if b == 0 {
		goto k
	}
	p = 0
	if b == p {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	v = I
m:
	w = Fn13157(m, v)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	if c == 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	x = K
o:
	y = Fn13157(m, x)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	z = 0
	if w == z {
		e = z
		goto d
	}
	d = w
p:
	N = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if N == 46 {
		e = d
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+49)))
	if O&64 != 0 {
		e = d
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if A != 0 {
		d = A
		goto p
	}
	e = 0
d:
	if y == 0 {
		k = p
		goto e
	}
	f = y
q:
	P = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if P == 46 {
		goto r
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+49)))
	if Q&64 != 0 {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if B != 0 {
		f = B
		goto q
	}
	k = p
e:
	l = 0
	if k != e {
		j = l
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if C != 1 {
		goto t
	}
u:
	q = 0
	if b == q {
		g = q
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	switch S - 1 {
	case 0, 1, 15, 16, 17, 19, 21, 22, 23, 25, 28, 45:
		goto v
	default:
		g = q
	}
f:
	r = 0
	if c == r {
		h = r
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	switch U - 1 {
	case 0, 1, 15, 16, 17, 19, 21, 22, 23, 25, 28, 45:
		goto w
	default:
		h = r
	}
g:
	if g == h {
		goto x
	}
	if g == 0 {
		goto y
	}
	if h == 0 {
		goto z
	}
	s = g
	t = h
A:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if D != W {
		goto B
	}
	E = 1
	if D != 0 {
		s = s + E
		t = t + E
		goto A
	}
	i = 1
b:
	if i == 0 {
		j = l
		goto a
	}
C:
	if b == 0 {
		goto D
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = ab
E:
	if c == 0 {
		goto F
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = ac
G:
	if u != 0 {
		goto H
	}
	j = base.B2i32(o == 0)
a:
	return j
k:
	return 0
l:
	v = 0
	goto m
c:
	return 0
n:
	x = 0
	goto o
r:
	k = f
	goto e
s:
	k = f
	goto e
h:
	F = -2
	if b == 0 {
		n = F
		goto i
	}
	if c == 0 {
		n = F
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	G = 0
	H = 1
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = Fn13176(m, X, b, G, H, Y, c, G, H)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	n = Z
i:
	if n == 0 {
		goto C
	}
	if n != -2 {
		j = l
		goto a
	}
	return -1
t:
	if C != 46 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if R != 1 {
		goto h
	}
	goto u
v:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = T
	goto f
w:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = V
	goto g
x:
	i = 1
	goto b
y:
	i = 0
	goto b
z:
	i = 0
	goto b
B:
	i = 0
	goto b
D:
	u = 0
	goto E
F:
	o = 0
	goto G
H:
	if o != 0 {
		b = u
		c = o
		goto j
	}
	j = l
	goto a
}
func Fn13303(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, n, o, p, i, f, d, j, q, r, k, s, b, t, g int32
	var u, v, w, h, x int32
	var e int64
	l = m.G0
	c = l - 32
	m.G0 = c
	if l0 == 0 {
		goto b
	}
	if l1 != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o < 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+200))
	if f == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if d == 0 {
		goto c
	}
	j = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r - j
	h = d
d:
	Fn13234(m, l0, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8503873
	Fn13230(m, l0, 12, 9315432, c+16)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8592135
	Fn13230(m, l0, 23, 9315432, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
c:
	k = 0
	s = *(*int32)(unsafe.Add(a, _consts[130]))
	b = m.T0[s].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		h = k
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+132))
	v = *(*int32)(unsafe.Add(a, uint32(g)+128))
	Fn12269(m, u, 0, v, 12, g+136)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = k
	goto d
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	h = b
	goto d
}
func Fn13373(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, e, r, s, t, u, v, w, x, f, y, z, A, B, g, h int32
	var i, b, j, C, k, D, E, F, c, G, H, I, l, J, K, L int32
	var N, O, P, n, Q, R, S, T, o, p, d int32
	var U int64
	_, _ = t, L
	if l0 == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 7247 {
		goto f
	}
	j = -2
	if l0 == 0 {
		d = j
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C != 31153 {
		d = j
		goto b
	}
	k = 0
	U = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if U == 0 {
		c = k
		goto c
	}
	D = Fn13383(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != -1 {
		c = k
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = F
c:
	G = Fn13384(m, l0, 4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == -1 {
		goto g
	}
	l = c
h:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != 0 {
		goto i
	}
j:
	n = 0
	Fn13375(m, l0, n, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn28045(m, R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	T = Fn12030(m, S)
	a = m.M
	Fn28045(m, l0)
	a = m.M
	o = -1
	if T == o {
		goto k
	}
	p = l
l:
	d = p
b:
	return d
e:
	return -2
f:
	e = -2
	if l0 == 0 {
		b = e
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r != 7247 {
		b = e
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto m
	}
n:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	f = 0
	Fn13375(m, l0, f, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn28045(m, z)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = Fn12030(m, A)
	a = m.M
	Fn28045(m, l0)
	a = m.M
	g = -5
	if x == g {
		goto o
	}
	h = 0
p:
	if B != 0 {
		goto q
	}
	i = h
r:
	b = i
d:
	return b
m:
	t = Fn13360(m, l0+112)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		Fn28045(m, v)
		a = m.M
		w = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		Fn28045(m, w)
		a = m.M
		goto n
	}
a:
	return 0
o:
	h = g
	goto p
q:
	i = -1
	goto r
g:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	l = I
	goto h
i:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if K == 0 {
		goto s
	}
t:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn28045(m, P)
	a = m.M
	goto j
s:
	L = Fn13345(m, l0+112)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn28045(m, O)
	a = m.M
	goto t
k:
	p = o
	goto l
}
func Fn13378(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, d, o, p, q, r, s, t, u, c, v, g, w, h, x, y int32
	var e, i, j, k, z, b, A, l, B, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	d = 0
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if o != 0 {
		goto c
	}
	p = Fn13380(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == -1 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if t != 0 {
		b = d
		goto a
	}
	Fn13375(m, l0, -5, 8833368)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	b = d
a:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	l = f - A
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	B = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B - l
	if b == 1 {
		goto f
	}
	if b != 0 {
		goto g
	}
	n = 0
h:
	return n
c:
	c = Fn13358(m, l0+112, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if uint32(g) < uint32(f) {
		goto i
	}
j:
	switch c + 4 {
	case 0:
		goto k
	case 1:
		goto l
	case 2, 6:
		goto m
	default:
	}
	if g == 0 {
		b = c
		goto a
	}
	if c != 1 {
		d = c
		goto d
	}
	b = c
	goto a
b:
	return 0
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	b = r
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto j
l:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if y == 1 {
		goto n
	}
	i = -3
	j = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if j != 0 {
		goto o
	}
	k = 8592816
p:
	Fn13375(m, l0, i, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	b = i
	goto a
k:
	h = -4
	Fn13375(m, l0, h, 8397351)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	b = h
	goto a
m:
	Fn13375(m, l0, -2, 8452954)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	b = c
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	b = e
	goto a
o:
	k = j
	goto p
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	return 0
g:
	n = -1
	goto h
}
func Fn13426(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, o, p, g, q, r, s, h, t, i, u, v, w, d, x int32
	var y, z, j, A, e, B, C, f, D, E, F, G, H, I, J, K int32
	var L, N, k, O, l, P, Q, R, b int32
	_ = Q
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	if o != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	g = Fn14304(m, p, 3, 0, c+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g <= 0 {
		goto e
	}
	i = Fn15082(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = i
	if i == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = Fn13449(m, l0)
	a = m.M
	j = z & 255
	if uint32(j) <= 14 {
		goto g
	}
	e = 0
h:
	if e == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	F = Fn15089(m, E, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto j
	}
d:
	Fn15026(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15027(m, 8987940, 104, 8553125)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = 0
	Fn13998(m, l0, 80, 786691, k, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	b = 0
b:
	m.G0 = c + 16
	return b
c:
	l = 1
	if l1 != 0 {
		b = l
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	Q = Fn14297(m, P)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+292)) = 0
		b = l
		goto b
	}
a:
	return 0
e:
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8987940, 86, 8553125)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	Fn13998(m, l0, 80, 332, h, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = 0
	goto b
f:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8987940, 92, 8553125)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	Fn13998(m, l0, 80, 524294, d, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = d
	goto b
g:
	A = *(*int32)(unsafe.Add(a, uint32(y+j<<2)+840))
	e = A
	goto h
i:
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8987940, 99, 8553125)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = 0
	Fn13998(m, l0, 80, 297, f, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = f
	goto b
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = Fn15090(m, H, I, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn13665(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, r, n, s, t, i, u, v, j, e, w, x, y, f, z, A int32
	var B, C, b, D, k, E, c, o, F, G, H, I, J, K, L, l int32
	var N, O, p, P, g, q, Q, R, S, T, h int32
	_ = B
	d = 0
	if l0 == d {
		h = d
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		h = d
		goto b
	}
	if l1 != 0 {
		goto h
	}
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if s == 0 {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if t&1 != 0 {
		goto c
	}
	i = 0
	if l0 == i {
		j = i
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u != 0 {
		j = i
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	j = v
f:
	if j != 0 {
		goto c
	}
	e = 0
	if l0 == e {
		f = e
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w != 0 {
		f = e
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if x != 0 {
		f = e
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	f = base.B2i32(y == 0)
d:
	if f != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	B = Fn13664(m, z, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == D {
		goto g
	}
	k = 0
	if l0 == k {
		g = k
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E != 0 {
		g = k
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == c {
		q = 1
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if F == G {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.T0[H].(func(*base.Module, int32))(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = K
l:
	N = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if N == o {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if o != O {
		g = l
		goto e
	}
	p = 40
n:
	P = *(*int32)(unsafe.Add(a, uint32(p+b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = P
	g = l
e:
	q = g
j:
	if q != 0 {
		goto g
	}
	Fn13655(m, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return 0
b:
	return h
h:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+800))
	*(*int32)(unsafe.Add(a, uint32(l1)+800)) = n + 1
	if n <= 0 {
		h = d
		goto b
	}
	goto i
a:
	return 0
g:
	if l1 != 0 {
		goto o
	}
p:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	Fn13655(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1896)) = l1
	h = 1
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	l = 1
	goto l
m:
	p = 44
	goto n
o:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+680))
	*(*int32)(unsafe.Add(a, uint32(l0)+1992)) = R
	goto p
}
func Fn13695(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, d, g, h, q, e, i, r, j, k, s, t, l, b, u, v int32
	var w, x, y, n, c, z, f, A, B, o int32
	p = m.G0
	d = p - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+980))
	if h == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+976))
	e = q + 12
	i = h
d:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(e+4))))
	if l1 != r {
		goto e
	}
	k = 8
	s = l1<<(uint(k)%32) | int32(uint32(l1)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	l = 0
	if l1 == l {
		f = l
		goto c
	}
	b = 0
f:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))))
	if u == l1 {
		goto g
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))))
	if v == l1 {
		goto h
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))))
	if w == l1 {
		goto i
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))))
	if x == l1 {
		goto j
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))))
	if y == l1 {
		goto k
	}
	n = b + 40
	if n != 360 {
		b = n
		goto f
	}
	f = 0
c:
	A = Fn13489(m, l0, l2, t, f, d+14)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto l
	}
	o = A
m:
	m.G0 = d + 16
	return o
b:
	o = 0
	goto m
e:
	j = i - 1
	if j != 0 {
		e = e + 40
		i = j
		goto d
	}
	goto b
a:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	f = z
	goto c
h:
	c = b + 23323720
	goto a
i:
	c = b + 23323728
	goto a
j:
	c = b + 23323736
	goto a
k:
	c = b + 23323744
	goto a
g:
	c = b + 23323712
	goto a
l:
	return 0
}
func Fn13783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32, l18 int32, l19 int32, l20 int32, l21 int32, l22 int32, l23 int32, l24 int32, l25 int32, l26 int32, l27 int32, l28 int32, l29 int32, l30 int32, l31 int32) int32 {
	a := m.M
	var l, e, n, f, o, b, p, q, r, s, g, t, h, c, u, i int32
	var v, w, x, j, y, k, z, A, B, d int32
	_, _ = p, A
	l = l6
	e = Fn13809(m, l0, l1, l2, l3, l4, l5, l15, l16, l18, l21, l22, l23, l26, l27, l28, l29, l31)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e != 1 {
		d = e
		goto b
	}
	f = Fn13415(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l31)))
	*(*int32)(unsafe.Add(a, uint32(b)+2616)) = f
	if f == 0 {
		goto d
	}
	h = 1
	*(*int32)(unsafe.Add(a, uint32(b)+2656)) = h
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	switch l2 - 65277 {
	case 0, 2:
		goto e
	case 1:
		goto c
	default:
	}
	if l2 == 131071 {
		c = 23326832
		goto f
	}
	if l2 != 256 {
		goto c
	}
e:
	c = 23326516
f:
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = c
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	i = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, b, l5, l9, l10, l11, l12, l13, l14, l15, l16, l17, l18, l19)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i == 1 {
		d = 1
		goto b
	}
	k = i
g:
	z = *(*int32)(unsafe.Add(a, uint32(l31)))
	A = Fn13784(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l31))) = 0
	d = k
b:
	return d
a:
	return 0
d:
	p = Fn13784(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l31))) = 0
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8983902, 603, 8596098)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 20, 524308, g, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return -2
c:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8983902, 622, 8596098)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 20, 786691, j, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = -2
	goto g
}
func Fn13898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, f, h, i, s, t, k, u, v, g, w, l, x, y, z, n int32
	var A, c, e, B, C, o, D, p, E, q, F, G, d, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, j, X, b int32
	r = m.G0
	f = r - 16
	m.G0 = f
	h = *(*int32)(unsafe.Add(a, uint32(l0)+2036))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(i)+116))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+40)))
	if t&8 == 0 {
		goto h
	}
	g = 2
	if h == 256 {
		b = g
		goto b
	}
	if 65277 < h {
		b = g
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == 131071 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l == 256 {
		b = g
		goto b
	}
	if 65277 < l {
		b = g
		goto b
	}
f:
	if l2 != 128 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if x != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if y == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	if z != 0 {
		goto e
	}
	n = Fn13848(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if uint32(n) < 2 {
		b = n
		goto b
	}
e:
	c = f + 12
	e = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(e)+18)))
	switch B&3 - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if C != 1 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if o == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	D = *(*int32)(unsafe.Add(a, uint32(e)+48))
	d = D
c:
	H = Fn15949(m, l1, 13, 2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto d
	}
	J = Fn15938(m, l1, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto d
	}
	L = Fn15938(m, l1, 2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	P = Fn13725(m, l0, l1, O, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto d
	}
	R = Fn15939(m, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto d
	}
	T = Fn15939(m, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		b = 1
		goto b
	}
d:
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15027(m, 8976935, 458, 8536884)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	j = 0
	Fn13998(m, l0, 80, 786691, j, j)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	b = j
b:
	m.G0 = f + 16
	return b
h:
	k = 2
	if h < 771 {
		b = k
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u == 65536 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 771 <= v {
		goto f
	}
	b = k
	goto b
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23323702
	d = 1
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23323700
	d = 1
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23323700
	d = 2
	goto c
g:
	p = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		F = *(*int32)(unsafe.Add(a, uint32(q)+972))
		*(*int32)(unsafe.Add(a, uint32(c))) = F
		G = *(*int32)(unsafe.Add(a, uint32(q)+964))
		d = G
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	E = *(*int32)(unsafe.Add(a, uint32(e)+40))
	d = E
	goto c
}
func Fn13961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, b, i, e, q, j, d, r, k, l, s, t, f, u, v, g int32
	var n, w, x, o, y, z, A, B, C, D, h, E, c int32
	p = m.G0
	b = p - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(i) < 2 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	d = q<<8 | j
	if i-2 != d {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	l = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	if d == k {
		goto c
	}
	if j&1 == 0 {
		goto e
	}
c:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1221, 8522013)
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
	c = f
b:
	m.G0 = b + 16
	return c
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if v != 0 {
		goto f
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+2168))
	Fn15908(m, y, 8979220, 1226)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+2164)) = 0
	A = Fn13726(m, b+4, l0+2168, l0+2164)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		c = 1
		goto b
	}
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1239, 8522013)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = 0
	Fn13998(m, l0, 80, 786691, h, h)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		c = h
		goto b
	}
a:
	return 0
f:
	g = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(n)+116))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+40)))
	if x&8 != 0 {
		c = g
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o < 772 {
		c = g
		goto b
	}
	if o == 65536 {
		c = g
		goto b
	}
	goto d
	goto d
}
func Fn13970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, L, b, N, d, e, O, P, z, A, Q, R, S, T, n, U int32
	var V, g, W, o, h, B, X, i, p, C, D, Y, j, E, Z, F int32
	var k, q, aa, ab, ac, G, r, s, ad, t, H, ae, I, u, af, ag int32
	var ah, f, ai, aj, ak, v, al, am, an, ao, ap, aq, ar, as, w, J int32
	var at, K, au, av, aw, ax, c, ay, az, x, aA, l int32
	y = 0
	L = m.G0
	b = L - 16
	m.G0 = b
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+930)))
	if N == y {
		goto i
	}
	d = b + 12
	e = b + 8
	O = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O)+18)))
	switch P&3 - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+2160))
	if z == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	S = *(*int32)(unsafe.Add(a, uint32(l0)+2156))
	*(*int32)(unsafe.Add(a, uint32(e))) = S
c:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if T == 0 {
		goto n
	}
	n = 0
	if l0 == n {
		g = n
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if U != 0 {
		g = n
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = V
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if W != 0 {
		goto o
	}
p:
	K = 1730
	au = Fn15939(m, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		c = K
		goto b
	}
	aw = Fn15939(m, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		c = K
		goto b
	}
	l = 1
e:
	m.G0 = b + 16
	return l
i:
	l = 2
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23323626
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23323624
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23323624
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	goto c
m:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(A)+400))
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(A)+396))
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	goto c
b:
	Fn15026(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn15027(m, 8979220, c, 8522045)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	x = 0
	Fn13998(m, l0, 80, 786691, x, x)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	l = x
	goto e
n:
	c = 1692
	goto b
o:
	o = 0
	h = 1
	B = y
q:
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(X+o))))
	p = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+980))
	if D == p {
		k = p
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(C)+976))
	j = Y
	E = D
r:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(j+16))))
	if i != Z {
		goto s
	}
	k = j
h:
	if k == 0 {
		goto t
	}
	q = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+116))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+40))
	G = k + ac&8
	r = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if r < q {
		f = q
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if s < 0 {
		f = q
		goto d
	}
	if s != 0 {
		goto u
	}
	t = 1
v:
	if r != 0 {
		goto w
	}
	u = t
x:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+116))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+40)))
	if ah&8 != 0 {
		f = u
		goto d
	}
	f = u
d:
	if f == 0 {
		w = h
		goto f
	}
	ai = Fn13695(m, l0, i, 131076)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		w = h
		goto f
	}
	if h != 0 {
		goto y
	}
z:
	ar = Fn15949(m, l1, base.I64_extend_i32_u(i), 2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		w = 0
		goto f
	}
	c = 1723
	goto b
f:
	J = B + 1
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(J) < uint32(at) {
		o = o + 2
		h = w
		B = J
		goto q
	}
	goto p
s:
	F = E - 1
	if F != 0 {
		j = j + 40
		E = F
		goto r
	}
	k = p
	goto h
t:
	f = 0
	goto d
u:
	ad = Fn14040(m, l0, g, s)
	a = m.M
	t = base.B2i32(ad <= 0)
	goto v
w:
	H = 0
	ae = Fn14040(m, l0, g, r)
	a = m.M
	if H <= ae {
		goto A
	}
	I = H
B:
	u = I
	goto x
A:
	I = t
	goto B
a:
	return 0
y:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+930)))
	if i == ak {
		goto C
	}
	v = 1716
	al = Fn15949(m, l1, 10, 2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		c = v
		goto b
	}
	an = Fn15938(m, l1, 2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		c = v
		goto b
	}
	ap = Fn15938(m, l1, 2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		c = v
		goto b
	}
	goto z
C:
	l = 2
	goto e
}
func Fn14277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, G, H, I, l, f, p, h, c, J, K, L, N, v, n int32
	var i, e, w, x, q, O, y, r, j, z, s, P, A, B, t, Q int32
	var R, k, S, C, T, U, V, D, u, o, E, W, X, Y, F, d int32
	g = 0
	if l1 == g {
		d = g
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b == 0 {
		d = g
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if G == 0 {
		d = g
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = H & -16
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = l1
	f = l2
	p = g
	h = I
d:
	if h != 0 {
		goto e
	}
	n = l
	i = f
	e = p
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x < i {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = Fn14306(m, w, R, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if k <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	l = n
	f = i
	p = e
	h = k
	goto d
a:
	return d
i:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	W = *(*int32)(unsafe.Add(a, uint32(E)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Y = *(*int32)(unsafe.Add(a, uint32(E)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = X | Y&15
	if 0 <= u {
		d = o
		goto a
	}
	if 0 < o {
		goto j
	}
	F = u
k:
	return F
e:
	if h < f {
		goto l
	}
	c = f
m:
	if c != 0 {
		goto n
	}
o:
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L + c
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N - c
	v = p + c
	if f <= h {
		d = v
		goto a
	}
	n = l + c
	i = f - c
	e = v
	goto f
l:
	c = h
	goto m
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, l, J+K, c)
	goto o
c:
	goto i
g:
	q = Fn14306(m, w, n, i)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if q <= 0 {
		u = q
		o = e
		goto c
	}
	y = n
	r = i
	j = q
	z = e
p:
	s = j + z
	if r == j {
		d = s
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	A = y + j
	B = r - j
	t = Fn14306(m, P, A, B)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if 0 < t {
		y = A
		r = B
		j = t
		z = s
		goto p
	}
	u = t
	o = s
	goto c
b:
	return 0
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	T = *(*int32)(unsafe.Add(a, uint32(C)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	V = *(*int32)(unsafe.Add(a, uint32(C)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = U | V&15
	if 0 <= k {
		d = e
		goto a
	}
	if 0 < e {
		goto q
	}
	D = k
r:
	d = D
	goto a
q:
	D = e
	goto r
j:
	F = o
	goto k
}
func Fn14318(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, b, j, k, l, t, u, n, v, d, o, e, w, x, y, z int32
	var f, A, B, C, p, q, g, D, h, r, i, E, F, G, H, c int32
	s = m.G0
	b = s - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	j = -2
	if l0 == 0 {
		c = j
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 0 {
		goto c
	}
	if l1 != 14 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if l != 0 {
		goto d
	}
c:
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8988591, 715, 8703701)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 32, 121, n, n)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = j
b:
	m.G0 = b + 16
	return c
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o == 0 {
		goto e
	}
	if d == 0 {
		goto f
	}
g:
	e = 0
	w = m.T0[d].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 6, b+12, e, 14, e, 1, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = w
h:
	if f <= 0 {
		c = f
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+44))
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = B
	q = C
i:
	g = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l0, 14, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == 0 {
		goto j
	}
	if h == 0 {
		goto k
	}
l:
	i = 0
	E = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 134, b+12, i, 14, i, g, i)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		c = E
		goto b
	}
a:
	return 0
f:
	y = m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, 6, b+12, 14, 0, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = y
	goto h
e:
	if d != 0 {
		goto g
	}
	p = l
	q = l2
	goto i
k:
	G = m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, 134, b+12, 14, 0, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = G
	goto b
j:
	if h != 0 {
		goto l
	}
	c = g
	goto b
}
func Fn14360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, k, l, n, o, g, p, d, q, w, e, x, r, h, y, s int32
	var c, i, b, z, A, B, C, t, D, f, j, E, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = *(*int32)(unsafe.Add(a, uint32(v+int32(uint32(k^-1)>>7)&4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k & -16
	n = 2147483647
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(n) <= uint32(o) {
		goto b
	}
	g = o
c:
	p = l2 - 1
	if g < p {
		goto d
	}
	d = p
e:
	if d <= 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = 0
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e+w))))
	if x != 10 {
		goto h
	}
	h = e + 1
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = *(*int32)(unsafe.Add(a, uint32(y+int32(uint32(s^-1)>>7)&4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s & -16
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(h) < uint32(i) {
		goto j
	}
	b = i
k:
	if l1 == 0 {
		goto a
	}
	if b <= 0 {
		goto a
	}
	if b != 0 {
		goto l
	}
m:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = A - b
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B - b
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C + b
	j = b
n:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+j))) = uint8(E)
	u = j
o:
	return u
b:
	g = n
	goto c
d:
	d = g
	goto e
f:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(q)
	return q
h:
	r = e + 1
	if d != r {
		e = r
		goto g
	}
	h = d
	goto i
j:
	b = h
	goto k
a:
	if i == 0 {
		goto p
	}
	f = b
q:
	if f <= 0 {
		u = f
		goto o
	}
	j = f
	goto n
l:
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, l1, z, b)
	goto m
p:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if t != 0 {
		D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = D | 9
		f = t
		goto q
	}
	return 0
}
func Fn14833(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, aM, aN, ce, cf, cg, c, ch, b, ci, cj, ck, cl, cm, cn int32
	var co, cp, cq, cr, f, aO, aP, y, j, cs, g, aQ, aR, aS, ct, cu int32
	var z, A, aT, aU, aV, aW, aX, k, l, cv, cw, h, aY, aZ, B, n int32
	var cx, i, a0, a1, a2, cy, cz, C, D, a3, a4, a5, a6, a7, o, p int32
	var cA, a8, cB, E, F, G, cC, a9, cD, H, q, ba, bb, bc, I, bd int32
	var be, J, K, bf, bg, L, N, bh, O, P, bi, Q, R, bj, bk, bl int32
	var bm, bn, bo, bp, bq, cE, S, br, bs, T, bt, U, V, bu, W, X int32
	var bv, Y, Z, bw, bx, aa, ab, ac, ad, cF, by, cG, ae, r, bz, bA int32
	var bB, af, bC, bD, ag, ah, bE, bF, ai, aj, bG, ak, al, bH, am, an int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, cH, ao, bQ, bR, ap, bS, aq, ar int32
	var bT, as, at, bU, au, av, bV, bW, aw, bX, cI, bY, ax, cJ, s, bZ int32
	var t, ay, az, b0, b1, cK, cL, aA, aB, aC, b2, cM, cN, aD, cO, cP int32
	var b3, b4, b5, cQ, b6, aE, cR, u, b7, v, aF, aG, b8, b9, cS, cT int32
	var aH, aI, aJ, ca, cU, cV, aK, cW, cX, cb, cc, cY, cZ, c0, c1, d int32
	var e, c2, c3, aL, c4, cd int32
	w = 786690
	x = 458
	if l0 == 0 {
		d = x
		e = w
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aM == 0 {
		d = x
		e = w
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aN == 0 {
		d = x
		e = w
		goto c
	}
	ce = Fn14875(m, aM, aN)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce != 0 {
		goto s
	}
	Fn14384(m, l1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	c = Fn14386(m, l1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	b = Fn14386(m, l1)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cl = Fn14874(m, cj, ck, c, b, l1)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl == 0 {
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if cp == 406 {
		goto t
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a8 = Fn14868(m, cA)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = F - 1
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if cC&4 != 0 {
		goto u
	}
	if F == 0 {
		goto v
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(cE+G<<2)))
	br = 0
	bs = 16
	T = int32(uint32(S) >> (uint(bs) % 32))
	if T != 0 {
		goto w
	}
	bt = br
x:
	if T != 0 {
		goto y
	}
	U = S
z:
	V = int32(uint32(U) >> 8)
	if V != 0 {
		goto A
	}
	bu = 0
B:
	if V != 0 {
		goto C
	}
	W = U
D:
	X = int32(uint32(W) >> 4)
	if X != 0 {
		goto E
	}
	bv = 0
F:
	if X != 0 {
		goto G
	}
	Y = W
H:
	Z = int32(uint32(Y) >> 2)
	if Z != 0 {
		goto I
	}
	bw = 0
J:
	if Z != 0 {
		goto K
	}
	bx = Y
L:
	aa = G<<5 | base.B2i32(S != br) | bt | bu | bv | bw + base.B2i32(1 < uint32(bx))
h:
	if a8 < aa {
		goto b
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = ac - 1
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if cF&4 != 0 {
		goto M
	}
	if ac == 0 {
		goto N
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = *(*int32)(unsafe.Add(a, uint32(cH+ad<<2)))
	bQ = 0
	bR = 16
	ap = int32(uint32(ao) >> (uint(bR) % 32))
	if ap != 0 {
		goto O
	}
	bS = bQ
P:
	if ap != 0 {
		goto Q
	}
	aq = ao
R:
	ar = int32(uint32(aq) >> 8)
	if ar != 0 {
		goto S
	}
	bT = 0
T:
	if ar != 0 {
		goto U
	}
	as = aq
V:
	at = int32(uint32(as) >> 4)
	if at != 0 {
		goto W
	}
	bU = 0
X:
	if at != 0 {
		goto Y
	}
	au = as
Z:
	av = int32(uint32(au) >> 2)
	if av != 0 {
		goto aa
	}
	bV = 0
ab:
	if av != 0 {
		goto ac
	}
	bW = au
ad:
	aw = ad<<5 | base.B2i32(ao != bQ) | bS | bT | bU | bV + base.B2i32(1 < uint32(bW))
i:
	if aw <= a8 {
		goto j
	}
b:
	if l1 != 0 {
		goto ae
	}
k:
	d = 470
	e = 146
c:
	Fn15026(m)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	Fn15027(m, 8974425, d, 8724034)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	aL = 0
	Fn15028(m, 16, e, aL, aL)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	cd = aL
af:
	return cd
a:
	return 0
s:
	d = 464
	e = 106
	goto c
j:
	if l1 != 0 {
		goto ag
	}
l:
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c0 = Fn14873(m, cY, cZ, l1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if 0 < c0 {
		cd = 1
		goto af
	}
	d = 476
	e = 107
	goto c
t:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cq != 0 {
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(cr)+40))
	if f != 0 {
		goto ah
	}
	aO = 0
ai:
	if aO == 0 {
		goto aj
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y != 0 {
		goto ak
	}
	j = 1
al:
	cs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if y != cs {
		k = j
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aQ < g {
		k = j
		goto d
	}
	if y != 0 {
		goto am
	}
	aR = -1
an:
	if g < aQ {
		goto m
	}
	if g <= 0 {
		goto ao
	}
	aS = g<<2 - 4
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	z = aS + ct
	A = cu + aS
	aT = g + 1
ap:
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(aV) < uint32(aU) {
		k = j
		goto d
	}
	if uint32(aU) < uint32(aV) {
		goto m
	}
	aW = 4
	aX = aT - 1
	if 2 <= aX {
		z = z - aW
		A = A - aW
		aT = aX
		goto ap
	}
	l = 0
f:
	if 0 <= l {
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cv != 0 {
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(cw)+40))
	if h != 0 {
		goto aq
	}
	aY = 0
ar:
	if aY == 0 {
		goto as
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if B != 0 {
		goto at
	}
	n = 1
au:
	cx = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if B != cx {
		o = n
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if a0 < i {
		o = n
		goto e
	}
	if B != 0 {
		goto av
	}
	a1 = -1
aw:
	if i < a0 {
		goto n
	}
	if i <= 0 {
		goto ax
	}
	a2 = i<<2 - 4
	cy = *(*int32)(unsafe.Add(a, uint32(b)))
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	C = a2 + cy
	D = cz + a2
	a3 = i + 1
ay:
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(a5) < uint32(a4) {
		o = n
		goto e
	}
	if uint32(a4) < uint32(a5) {
		goto n
	}
	a6 = 4
	a7 = a3 - 1
	if 2 <= a7 {
		C = C - a6
		D = D - a6
		a3 = a7
		goto ay
	}
	p = 0
g:
	if 0 <= p {
		goto b
	}
	goto j
ah:
	aO = c
	goto ai
aj:
	if c != 0 {
		goto az
	}
	aP = base.B2i32(f != 0)
aA:
	l = aP
	goto f
az:
	aP = -1
	goto aA
ak:
	j = -1
	goto al
d:
	l = k
	goto f
am:
	aR = 1
	goto an
m:
	k = aR
	goto d
ao:
	l = 0
	goto f
aq:
	aY = b
	goto ar
as:
	if b != 0 {
		goto aB
	}
	aZ = base.B2i32(h != 0)
aC:
	p = aZ
	goto g
aB:
	aZ = -1
	goto aC
at:
	n = -1
	goto au
e:
	p = o
	goto g
av:
	a1 = 1
	goto aw
n:
	o = a1
	goto e
ax:
	p = 0
	goto g
u:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < a9 {
		goto aD
	}
	bp = E
aE:
	if F != 0 {
		goto aF
	}
	bq = 0
aG:
	aa = bq
	goto h
aD:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	H = cD
	q = G
	ba = E
	bb = a9
	bc = E
aH:
	if q != 0 {
		goto aI
	}
	I = -1
aJ:
	bd = 0
	be = 16
	J = *(*int32)(unsafe.Add(a, uint32(H)))
	K = int32(uint32(J) >> (uint(be) % 32))
	if K != 0 {
		goto aK
	}
	bf = bd
aL:
	bg = 0
	if K != 0 {
		goto aM
	}
	L = J
aN:
	N = int32(uint32(L) >> 8)
	if N != 0 {
		goto aO
	}
	bh = bg
aP:
	if N != 0 {
		goto aQ
	}
	O = L
aR:
	P = int32(uint32(O) >> 4)
	if P != 0 {
		goto aS
	}
	bi = 0
aT:
	if P != 0 {
		goto aU
	}
	Q = O
aV:
	R = int32(uint32(Q) >> 2)
	if R != 0 {
		goto aW
	}
	bj = 0
aX:
	if R != 0 {
		goto aY
	}
	bk = Q
aZ:
	if q != 0 {
		goto a0
	}
	bl = bf | base.B2i32(J != bg) | bh | bi | bj + base.B2i32(1 < uint32(bk))
a1:
	bm = (I^-1)&32 + ba + bl
	bn = 1
	bo = bb - bn
	if bo != 0 {
		H = H + 4
		q = q - bn
		ba = bm
		bb = bo
		bc = I
		goto aH
	}
	bp = bm
	goto aE
aI:
	I = bc
	goto aJ
aK:
	bf = be
	goto aL
aM:
	L = K
	goto aN
aO:
	bh = 8
	goto aP
aQ:
	O = N
	goto aR
aS:
	bi = 4
	goto aT
aU:
	Q = P
	goto aV
aW:
	bj = 2
	goto aX
aY:
	bk = R
	goto aZ
a0:
	bl = bd
	goto a1
aF:
	bq = bp
	goto aG
v:
	aa = 0
	goto h
w:
	bt = bs
	goto x
y:
	U = T
	goto z
A:
	bu = 8
	goto B
C:
	W = V
	goto D
E:
	bv = 4
	goto F
G:
	Y = X
	goto H
I:
	bw = 2
	goto J
K:
	bx = Z
	goto L
M:
	by = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < by {
		goto a2
	}
	bO = ab
a3:
	if ac != 0 {
		goto a4
	}
	bP = 0
a5:
	aw = bP
	goto i
a2:
	cG = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = cG
	r = ad
	bz = ab
	bA = by
	bB = ab
a6:
	if r != 0 {
		goto a7
	}
	af = -1
a8:
	bC = 0
	bD = 16
	ag = *(*int32)(unsafe.Add(a, uint32(ae)))
	ah = int32(uint32(ag) >> (uint(bD) % 32))
	if ah != 0 {
		goto a9
	}
	bE = bC
ba:
	bF = 0
	if ah != 0 {
		goto bb
	}
	ai = ag
bc:
	aj = int32(uint32(ai) >> 8)
	if aj != 0 {
		goto bd
	}
	bG = bF
be:
	if aj != 0 {
		goto bf
	}
	ak = ai
bg:
	al = int32(uint32(ak) >> 4)
	if al != 0 {
		goto bh
	}
	bH = 0
bi:
	if al != 0 {
		goto bj
	}
	am = ak
bk:
	an = int32(uint32(am) >> 2)
	if an != 0 {
		goto bl
	}
	bI = 0
bm:
	if an != 0 {
		goto bn
	}
	bJ = am
bo:
	if r != 0 {
		goto bp
	}
	bK = bE | base.B2i32(ag != bF) | bG | bH | bI + base.B2i32(1 < uint32(bJ))
bq:
	bL = (af^-1)&32 + bz + bK
	bM = 1
	bN = bA - bM
	if bN != 0 {
		ae = ae + 4
		r = r - bM
		bz = bL
		bA = bN
		bB = af
		goto a6
	}
	bO = bL
	goto a3
a7:
	af = bB
	goto a8
a9:
	bE = bD
	goto ba
bb:
	ai = ah
	goto bc
bd:
	bG = 8
	goto be
bf:
	ak = aj
	goto bg
bh:
	bH = 4
	goto bi
bj:
	am = al
	goto bk
bl:
	bI = 2
	goto bm
bn:
	bJ = an
	goto bo
bp:
	bK = bC
	goto bq
a4:
	bP = bO
	goto a5
N:
	aw = 0
	goto i
O:
	bS = bR
	goto P
Q:
	aq = ap
	goto R
S:
	bT = 8
	goto T
U:
	as = ar
	goto V
W:
	bU = 4
	goto X
Y:
	au = at
	goto Z
aa:
	bV = 2
	goto ab
ac:
	bW = av
	goto ad
ae:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if bX != 0 {
		goto br
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bY = cI - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = bY
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	s = *(*int32)(unsafe.Add(a, uint32(cJ+bY<<2)))
	if uint32(ax) <= uint32(s) {
		goto o
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = ax - s
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bZ - t
	ay = 1
	az = (bZ - ay) & 15
	if t&ay == 0 {
		aA = t
		aB = az
		goto p
	}
	b0 = 1
	b1 = t - b0
	if az != 0 {
		aA = b1
		aB = az - b0
		goto p
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+320))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cL
	aA = b1
	aB = 15
p:
	if ax == s+ay {
		goto o
	}
	aC = aB
	b2 = aA
bs:
	if aC == 0 {
		goto bt
	}
	aD = aC - 1
bu:
	if aD != 0 {
		goto bv
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+320))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cP
	b3 = 15
bw:
	b4 = b2 - 2
	if b4 != 0 {
		aC = b3
		b2 = b4
		goto bs
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = s
	goto k
br:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = bX - 1
	goto k
bt:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+320))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cN
	aD = 15
	goto bu
bv:
	b3 = aD - 1
	goto bw
ag:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b5 != 0 {
		goto bx
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b6 = cQ - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = b6
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	u = *(*int32)(unsafe.Add(a, uint32(cR+b6<<2)))
	if uint32(aE) <= uint32(u) {
		goto q
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = aE - u
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b7 - v
	aF = 1
	aG = (b7 - aF) & 15
	if v&aF == 0 {
		aH = v
		aI = aG
		goto r
	}
	b8 = 1
	b9 = v - b8
	if aG != 0 {
		aH = b9
		aI = aG - b8
		goto r
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+320))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cT
	aH = b9
	aI = 15
r:
	if aE == u+aF {
		goto q
	}
	aJ = aI
	ca = aH
by:
	if aJ == 0 {
		goto bz
	}
	aK = aJ - 1
bA:
	if aK != 0 {
		goto bB
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+320))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cX
	cb = 15
bC:
	cc = ca - 2
	if cc != 0 {
		aJ = cb
		ca = cc
		goto by
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = u
	goto l
bx:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = b5 - 1
	goto l
bz:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+320))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cV
	aK = 15
	goto bA
bB:
	cb = aK - 1
	goto bC
}
func Fn14926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, aV, aW, o, p, q, aX, X, aY, r, h, Y, Z, aa, s, ab int32
	var ac, t, u, ad, ae, v, w, af, x, y, ag, z, A, ah, ai, aj int32
	var ak, al, am, an, ao, aZ, B, ap, aq, C, ar, D, E, as, F, G int32
	var at, H, I, au, av, J, a0, a1, a2, aw, a3, a4, ax, a5, a6, K int32
	var a7, b, ay, a8, d, a9, ba, bb, bc, bd, be, bf, az, bg, aA, bh int32
	var bi, bj, bk, bl, bm, bn, bo, aB, aC, bp, bq, br, bs, f, aD, aE int32
	var L, i, bt, g, aF, aG, aH, bu, bv, N, O, aI, aJ, aK, aL, aM int32
	var j, k, e, aN, bw, aO, P, bx, l, aP, n, Q, R, aQ, aR, by int32
	var bz, S, T, U, aS, bA, bB, V, bC, bD, aT, aU, bE, W, bF int32
	c = 0
	aV = m.G0
	m.G0 = aV - 32
	aW = m.G0
	if aW < c {
		goto l
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = p - 1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aX&4 != 0 {
		goto m
	}
	if p == 0 {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(aZ+q<<2)))
	ap = 0
	aq = 16
	C = int32(uint32(B) >> (uint(aq) % 32))
	if C != 0 {
		goto o
	}
	ar = ap
p:
	if C != 0 {
		goto q
	}
	D = B
r:
	E = int32(uint32(D) >> 8)
	if E != 0 {
		goto s
	}
	as = 0
t:
	if E != 0 {
		goto u
	}
	F = D
v:
	G = int32(uint32(F) >> 4)
	if G != 0 {
		goto w
	}
	at = 0
x:
	if G != 0 {
		goto y
	}
	H = F
z:
	I = int32(uint32(H) >> 2)
	if I != 0 {
		goto A
	}
	au = 0
B:
	if I != 0 {
		goto C
	}
	av = H
D:
	J = q<<5 | base.B2i32(B != ap) | ar | as | at | au + base.B2i32(1 < uint32(av))
e:
	if 3 <= J {
		goto E
	}
F:
	Fn15026(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn15027(m, 8982627, 151, 8775591)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ax = 0
	Fn15028(m, 16, 103, ax, ax)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	W = 0
f:
	bF = m.G0
	m.G0 = bF + 32
	return W
l:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if l4 != 0 {
		b = l4
		ay = c
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	K = Fn14379(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if K != 0 {
		b = K
		ay = K
		goto g
	}
	W = 0
	goto f
m:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < X {
		goto H
	}
	an = o
I:
	if p != 0 {
		goto J
	}
	ao = 0
K:
	J = ao
	goto e
H:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = aY
	h = q
	Y = o
	Z = X
	aa = o
L:
	if h != 0 {
		goto M
	}
	s = -1
N:
	ab = 0
	ac = 16
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	u = int32(uint32(t) >> (uint(ac) % 32))
	if u != 0 {
		goto O
	}
	ad = ab
P:
	ae = 0
	if u != 0 {
		goto Q
	}
	v = t
R:
	w = int32(uint32(v) >> 8)
	if w != 0 {
		goto S
	}
	af = ae
T:
	if w != 0 {
		goto U
	}
	x = v
V:
	y = int32(uint32(x) >> 4)
	if y != 0 {
		goto W
	}
	ag = 0
X:
	if y != 0 {
		goto Y
	}
	z = x
Z:
	A = int32(uint32(z) >> 2)
	if A != 0 {
		goto aa
	}
	ah = 0
ab:
	if A != 0 {
		goto ac
	}
	ai = z
ad:
	if h != 0 {
		goto ae
	}
	aj = ad | base.B2i32(t != ae) | af | ag | ah + base.B2i32(1 < uint32(ai))
af:
	ak = (s^-1)&32 + Y + aj
	al = 1
	am = Z - al
	if am != 0 {
		r = r + 4
		h = h - al
		Y = ak
		Z = am
		aa = s
		goto L
	}
	an = ak
	goto I
M:
	s = aa
	goto N
O:
	ad = ac
	goto P
Q:
	v = u
	goto R
S:
	af = 8
	goto T
U:
	x = w
	goto V
W:
	ag = 4
	goto X
Y:
	z = y
	goto Z
aa:
	ah = 2
	goto ab
ac:
	ai = A
	goto ad
ae:
	aj = ab
	goto af
J:
	ao = an
	goto K
n:
	J = 0
	goto e
o:
	ar = aq
	goto p
q:
	D = C
	goto r
s:
	as = 8
	goto t
u:
	F = E
	goto v
w:
	at = 4
	goto x
y:
	H = G
	goto z
A:
	au = 2
	goto B
C:
	av = I
	goto D
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a0 <= 0 {
		goto ag
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	aw = a2 & 1
ah:
	if aw != 0 {
		goto G
	}
	goto F
ag:
	aw = 0
	goto ah
a:
	return 0
g:
	Fn14384(m, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	d = Fn14386(m, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if d == 0 {
		e = c
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bb = Fn14411(m, ba, l1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		e = c
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = 0
	be = Fn14451(m, d, l2, l1, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		e = c
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(bg)+144))
	if aA != 0 {
		goto ai
	}
	bj = Fn14411(m, az, d)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		e = c
		goto b
	}
aj:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bm = Fn14451(m, bl, l3, l1, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		e = c
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(bo)+144))
	if aB != 0 {
		goto ak
	}
al:
	br = Fn14496(m, d, 3)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		e = c
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f != 0 {
		goto am
	}
	aD = 0
an:
	if aD == 0 {
		goto ao
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if L != 0 {
		goto ap
	}
	i = 1
aq:
	bt = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if L != bt {
		j = i
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aF < g {
		j = i
		goto c
	}
	if L != 0 {
		goto ar
	}
	aG = -1
as:
	if g < aF {
		goto h
	}
	if g <= 0 {
		goto at
	}
	aH = g<<2 - 4
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	N = aH + bu
	O = bv + aH
	aI = g + 1
au:
	aJ = *(*int32)(unsafe.Add(a, uint32(N)))
	aK = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(aK) < uint32(aJ) {
		j = i
		goto c
	}
	if uint32(aJ) < uint32(aK) {
		goto h
	}
	aL = 4
	aM = aI - 1
	if 2 <= aM {
		N = N - aL
		O = O - aL
		aI = aM
		goto au
	}
	k = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = base.B2i32(k == 0)
	e = 1
b:
	if b != 0 {
		goto av
	}
i:
	Fn14383(m, ay)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	W = e
	goto f
ai:
	bh = m.T0[aA].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, az, d, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto aj
	}
	e = c
	goto b
ak:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bp = m.T0[aB].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, aC, aC, b)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		e = c
		goto b
	}
	goto al
am:
	aD = d
	goto an
ao:
	if d != 0 {
		goto aw
	}
	aE = base.B2i32(f != 0)
ax:
	k = aE
	goto d
aw:
	aE = -1
	goto ax
ap:
	i = -1
	goto aq
c:
	k = j
	goto d
ar:
	aG = 1
	goto as
h:
	j = aG
	goto c
at:
	k = 0
	goto d
av:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aN != 0 {
		goto ay
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aO = bw - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aO
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = *(*int32)(unsafe.Add(a, uint32(bx+aO<<2)))
	if uint32(P) <= uint32(l) {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = P - l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP - n
	Q = 1
	R = (aP - Q) & 15
	if n&Q == 0 {
		S = n
		T = R
		goto k
	}
	aQ = 1
	aR = n - aQ
	if R != 0 {
		S = aR
		T = R - aQ
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	S = aR
	T = 15
k:
	if P == l+Q {
		goto j
	}
	U = T
	aS = S
az:
	if U == 0 {
		goto aA
	}
	V = U - 1
aB:
	if V != 0 {
		goto aC
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	aT = 15
aD:
	aU = aS - 2
	if aU != 0 {
		U = aT
		aS = aU
		goto az
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	goto i
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN - 1
	goto i
aA:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	V = 15
	goto aB
aC:
	aT = V - 1
	goto aD
}
func Fn15051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, b, n, o, e, p, q, r, s, f, t, u, v, w, g, x int32
	var d, h, y, z, A, B, C, i, j, D, E, F, G, H, I, k int32
	var J, K, L, c int32
	_, _ = y, K
	l = m.G0
	b = l - 16
	m.G0 = b
	if l0 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q != 512 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if u == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = Fn15030(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if l1 != 0 {
		goto g
	}
	i = 0
h:
	j = m.T0[B].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, A, l1, l2, i, l3, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 0 < j {
		goto c
	}
	E = Fn15032(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto c
	}
	Fn15026(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15027(m, 8979728, 240, 8451834)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h != 0 {
		goto i
	}
	k = 9357320
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	Fn15028(m, 6, 232, 8560665, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	K = Fn15033(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = j
b:
	m.G0 = b + 16
	return c
d:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8979728, 222, 8451834)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 6, 150, e, e)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		c = -2
		goto b
	}
a:
	return 0
e:
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8979728, 227, 8451834)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 6, 151, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = -1
	goto b
f:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8979728, 232, 8451834)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 6, 150, g, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = -2
	goto b
g:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = C
	goto h
i:
	k = h
	goto j
}
func Fn15053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, b, n, o, e, p, q, r, s, f, t, u, v, w, g, x int32
	var d, h, y, z, A, B, C, i, j, D, E, F, G, H, I, k int32
	var J, K, L, c int32
	_, _ = y, K
	l = m.G0
	b = l - 16
	m.G0 = b
	if l0 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q != 1024 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if u == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = Fn15030(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if l1 != 0 {
		goto g
	}
	i = 0
h:
	j = m.T0[B].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, A, l1, l2, i, l3, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 0 < j {
		goto c
	}
	E = Fn15032(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto c
	}
	Fn15026(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15027(m, 8979728, 284, 8452595)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h != 0 {
		goto i
	}
	k = 9357320
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	Fn15028(m, 6, 232, 8560679, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	K = Fn15033(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = j
b:
	m.G0 = b + 16
	return c
d:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8979728, 265, 8452595)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 6, 150, e, e)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		c = -2
		goto b
	}
a:
	return 0
e:
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8979728, 270, 8452595)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 6, 151, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = -1
	goto b
f:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8979728, 275, 8452595)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 6, 150, g, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = -2
	goto b
g:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = C
	goto h
i:
	k = h
	goto j
}
func Fn15284(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, d, c, o, p, q, g, r, h, s, t, u, v, w, e int32
	var x, y, i, z, A, f, B, j, C, D, E, F, k, G, H, I int32
	var J, K, L, N, O, P, Q, R, l int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = Fn14150(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	h = c + 8
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s == 23383644 {
		goto d
	}
	v = Fn15271(m, d, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = v
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e <= 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+68))
	f = Fn14101(m, A, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	j = Fn14210(m, f, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14151(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if j <= 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = Fn16134(m, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = Fn17077(m, l0, J, 16, c, L, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		l = 1
		goto h
	}
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15908(m, P, 8983707, 152)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14151(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = 0
h:
	m.G0 = b + 16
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
	Fn15027(m, 8983707, 124, 8865571)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 5, 524301, g, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
d:
	t = Fn15273(m, d, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = t
	goto e
f:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8983707, 129, 8865571)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 5, 524301, i, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8983707, 143, 8865571)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 5, 524301, k, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15444(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, i, j, k, c, d, l, n, o, p, q, r, s, t, u int32
	var v, e, w, x, f, y, z, g int32
	var A, B, C, D, E, F, G, H int64
	b = Fn15906(m, 84, 8987148, 105)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	g = 0
f:
	return g
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	A = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	k = j & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(k)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		goto g
	}
c:
	if l1&2 == 0 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if n&1 == 0 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(o)
	B = *(*int64)(unsafe.Add(a, uint32(l0)+57))
	*(*int64)(unsafe.Add(a, uint32(b)+57)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l0)+49))
	*(*int64)(unsafe.Add(a, uint32(b)+49)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l0)+41))
	*(*int64)(unsafe.Add(a, uint32(b)+41)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l0)+33))
	*(*int64)(unsafe.Add(a, uint32(b)+33)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l0)+25))
	*(*int64)(unsafe.Add(a, uint32(b)+25)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l0)+17))
	*(*int64)(unsafe.Add(a, uint32(b)+17)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l0)+9))
	*(*int64)(unsafe.Add(a, uint32(b)+9)) = H
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	q = p | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(q)
d:
	if l1&1 == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r == 0 {
		goto b
	}
	s = Fn15440(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto h
	}
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8987148, 133, 8625335)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 16, 524304, e, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
i:
	Fn15439(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
b:
	g = b
	goto f
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if f == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	base.MemoryCopy(m, y, z, f)
	goto b
g:
	d = Fn15919(m, c, 8987148, 119)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if d == 0 {
		goto i
	}
	goto c
	goto c
}
func Fn15482(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, n, b, f, o, p, c, q, r, s, g, t, u, v, w, x int32
	var y, z, A, B, C, D, E, h, i, F, G, j, H, I, J, K int32
	var k, L, N, O, l, P, Q, d int32
	_ = A
	e = 0
	n = m.G0
	b = n - 112
	m.G0 = b
	f = b + 108
	if f != 0 {
		goto d
	}
e:
	c = Fn15661(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	v = Fn16144(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn15662(m, c, v)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(h)+160))
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if j != 0 {
		goto i
	}
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8974298, 56, 8412720)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 6, 144, l, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	Fn15665(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = e
c:
	m.G0 = b + 112
	return d
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	goto e
a:
	return 0
f:
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8974298, 36, 8412720)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 6, 524294, g, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = e
	goto c
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	A = Fn14109(m, b+16, 80, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8974298, 42, 8412720)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	Fn15028(m, 6, 118, 8560572, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	F = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, l0, l1, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	d = c
	goto c
i:
	H = m.T0[j].(func(*base.Module, int32, int32) int32)(m, c, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto j
	}
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8974298, 52, 8412720)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 6, 145, k, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
j:
	d = c
	goto c
}
func Fn15597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, l, n, o, h, p, q, r, s, t, d, u, v, i, w, x int32
	var e, y, f, b, z, j, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, k, c int32
	g = Fn15591(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g <= 0 {
		c = g
		goto b
	}
	switch l0 - 1 {
	case 0:
		goto f
	default:
	case 7:
		goto g
	}
c:
	b = Fn15590(m, l0, l1, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if b <= 0 {
		c = b
		goto b
	}
	switch l0 - 2 {
	case 0:
		goto h
	default:
		c = b
	case 5:
		goto i
	}
b:
	return c
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = f
	goto c
g:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if v != 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if i != 0 {
		goto j
	}
	e = 9357320
k:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = e
	y = Fn28022(m, e)
	a = m.M
	f = y
	goto d
f:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	switch n - 1 {
	case 0:
		goto l
	case 1:
	default:
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if h == 0 {
		goto m
	}
	s = Fn15176(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = d
	u = Fn28022(m, d)
	a = m.M
	f = u
	goto d
l:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = l2 + 40
	f = 50
	goto d
m:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	q = Fn16136(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
	goto n
j:
	w = Fn15176(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = w
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = k
	c = b
	goto b
i:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if H != 2 {
		c = b
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	L = Fn15573(m, J, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = L
	k = 0
	goto e
h:
	j = 1
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if A != j {
		c = b
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	E = Fn15573(m, C, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(G))) = E
	k = j
	goto e
}
func Fn15609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, l, n, o, h, p, q, r, s, t, d, u, v, i, w, x int32
	var e, y, f, b, z, j, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, k, c int32
	g = Fn15591(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g <= 0 {
		c = g
		goto b
	}
	switch l0 - 1 {
	case 0:
		goto f
	default:
	case 7:
		goto g
	}
c:
	b = Fn15590(m, l0, l1, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if b <= 0 {
		c = b
		goto b
	}
	switch l0 - 2 {
	case 0:
		goto h
	default:
		c = b
	case 5:
		goto i
	}
b:
	return c
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = f
	goto c
g:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if v != 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if i != 0 {
		goto j
	}
	e = 9357320
k:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = e
	y = Fn28022(m, e)
	a = m.M
	f = y
	goto d
f:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	switch n - 1 {
	case 0:
		goto l
	case 1:
	default:
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if h == 0 {
		goto m
	}
	s = Fn15175(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = d
	u = Fn28022(m, d)
	a = m.M
	f = u
	goto d
l:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = l2 + 40
	f = 50
	goto d
m:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	q = Fn16136(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
	goto n
j:
	w = Fn15175(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = w
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = k
	c = b
	goto b
i:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if H != 2 {
		c = b
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	L = Fn15570(m, J, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = L
	k = 0
	goto e
h:
	j = 1
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if A != j {
		c = b
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	E = Fn15570(m, C, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(G))) = E
	k = j
	goto e
}
func Fn15681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, A, b, k, l, n, B, C, D, o, p, g, E, F, q, G int32
	var d, r, s, t, e, u, v, H, I, c, J, w, K, h, i, L int32
	var N, O, P, Q, R, x, S, T, y, U, V, W, X, f, z, Y int32
	var Z int32
	_, _, _ = I, L, Q
	if l0 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+92))
	if z == 0 {
		goto f
	}
	Y = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 3, 0, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return Y
d:
	return 0
e:
	A = m.G0
	b = A - 96
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if k == 0 {
		goto g
	}
	l = 0
	base.MemoryFill(m, b, l, int32(80))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == l {
		goto h
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	p = *(*int32)(unsafe.Add(a, uint32(n)+92))
	if p == o {
		goto i
	}
	g = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 3, 0, b+92)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if g <= 0 {
		c = g
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	q = Fn16136(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = 0
j:
	r = b + d
	s = q + d
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if t == 0 {
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(t)
	e = d + 1
	if 79 != e {
		d = e
		goto j
	}
	u = b + e
	v = q + e
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(H)
	I = Fn28022(m, v)
	a = m.M
	c = g
b:
	if 0 < c {
		goto m
	}
n:
	f = c
c:
	m.G0 = b + 96
	return f
g:
	f = 0
	goto c
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	C = Fn15523(m, k, B, b, 80)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		c = C
		goto b
	}
a:
	return 0
i:
	c = -2
	goto b
k:
	u = r
	v = s
	goto l
m:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	w = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if w == 0 {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(w)+40))
	h = K
p:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	L = Fn15030(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn15101(m, h, b, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn15031(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = Fn15854(m, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15079(m, O)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = Fn15853(m, x, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if y == 0 {
		f = i
		goto c
	}
	V = Fn15852(m, x, y, 10075, b+92)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		f = i
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	goto n
o:
	h = 0
	goto p
f:
	return -2
}
func Fn15720(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, u, j, v, k, w, x, y, z, A, f, B, l, C, n int32
	var D, E, F, G, H, g, I, o, J, p, K, L, N, O, P, h int32
	var Q, q, R, r, S, T, U, V, W, c, i, X, s, Y, t, Z int32
	var aa, ab, ac, ad, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b&2048 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if u == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+108))
	k = v
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+48))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, w, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return z
b:
	if b&49648 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+124))
	if B == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)+108))
	n = C
j:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+124))
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, D, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return G
g:
	k = 0
	goto h
a:
	return 0
c:
	if b&1536 == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if I == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if o == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)+108))
	p = J
l:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)+60))
	O = m.T0[N].(func(*base.Module, int32, int32) int32)(m, K, p)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return O
i:
	n = 0
	goto j
d:
	if b&6 == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+76))
	if Q == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if q == 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)+108))
	r = R
n:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+76))
	V = m.T0[U].(func(*base.Module, int32, int32) int32)(m, S, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return V
k:
	p = 0
	goto l
e:
	c = 0
	if b&12288 == c {
		d = c
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		d = c
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if X == 0 {
		d = c
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if s == 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(s)+108))
	t = Y
p:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+60))
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, Z, t)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = ac
f:
	return d
m:
	r = 0
	goto n
o:
	t = 0
	goto p
}
func Fn15777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, a1, b, cF, cG, e, c, cH, cI, i, p, q, cJ, a2, cK, r int32
	var j, a3, a4, a5, s, a6, a7, t, u, a8, a9, v, w, ba, x, y int32
	var bb, z, A, bc, bd, be, bf, bg, bh, bi, bj, cL, B, bk, bl, C int32
	var bm, D, E, bn, F, G, bo, H, I, bp, bq, J, f, K, L, N int32
	var cM, br, cN, O, k, bs, bt, bu, P, bv, bw, Q, R, bx, by, S int32
	var T, bz, U, V, bA, W, X, bB, bC, bD, bE, bF, bG, bH, bI, cO int32
	var Y, bJ, bK, Z, bL, aa, ab, bM, ac, ad, bN, ae, af, bO, bP, ag int32
	var cP, cQ, cR, l, ah, ai, cS, bQ, cT, aj, n, bR, bS, bT, ak, bU int32
	var bV, al, am, bW, bX, an, ao, bY, ap, aq, bZ, ar, as, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, cU, at, b8, b9, au, ca, av, aw, cb, ax, ay int32
	var cc, az, aA, cd, ce, aB, g, aC, aD, aE, cV, cf, cW, aF, o, cg int32
	var ch, ci, aG, cj, ck, aH, aI, cl, cm, aJ, aK, cn, aL, aM, co, aN int32
	var aO, cp, cq, cr, cs, ct, cu, cv, cw, cX, aP, cx, cy, aQ, cz, aR int32
	var aS, cA, aT, aU, cB, aV, aW, cC, cD, aX, cY, cZ, cE, c0, c1, c2 int32
	var aY, c3, aZ, c4, a0 int32
	var d int64
	h = 0
	a1 = m.G0
	b = a1 + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	if l1 == h {
		a0 = h
		goto c
	}
	cF = Fn15766(m, b, l1)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == 0 {
		a0 = h
		goto c
	}
	if l3 != 0 {
		goto i
	}
	e = a1 + -4
j:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if cH&4 != 0 {
		goto k
	}
	if c == 0 {
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cR == 0 {
		goto b
	}
	l = 0
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = ah - 1
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if cS&4 != 0 {
		goto l
	}
	if ah == 0 {
		goto m
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(cU+ai<<2)))
	b8 = 0
	b9 = 16
	au = int32(uint32(at) >> (uint(b9) % 32))
	if au != 0 {
		goto n
	}
	ca = b8
o:
	if au != 0 {
		goto p
	}
	av = at
q:
	aw = int32(uint32(av) >> 8)
	if aw != 0 {
		goto r
	}
	cb = 0
s:
	if aw != 0 {
		goto t
	}
	ax = av
u:
	ay = int32(uint32(ax) >> 4)
	if ay != 0 {
		goto v
	}
	cc = 0
w:
	if ay != 0 {
		goto x
	}
	az = ax
y:
	aA = int32(uint32(az) >> 2)
	if aA != 0 {
		goto z
	}
	cd = 0
A:
	if aA != 0 {
		goto B
	}
	ce = az
C:
	aB = ai<<5 | base.B2i32(at != b8) | ca | cb | cc | cd + base.B2i32(1 < uint32(ce))
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = 0
	aD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aE = aD - 1
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if cV&4 != 0 {
		goto D
	}
	if aD == 0 {
		goto E
	}
	cX = *(*int32)(unsafe.Add(a, uint32(g)))
	aP = *(*int32)(unsafe.Add(a, uint32(cX+aE<<2)))
	cx = 0
	cy = 16
	aQ = int32(uint32(aP) >> (uint(cy) % 32))
	if aQ != 0 {
		goto F
	}
	cz = cx
G:
	if aQ != 0 {
		goto H
	}
	aR = aP
I:
	aS = int32(uint32(aR) >> 8)
	if aS != 0 {
		goto J
	}
	cA = 0
K:
	if aS != 0 {
		goto L
	}
	aT = aR
M:
	aU = int32(uint32(aT) >> 4)
	if aU != 0 {
		goto N
	}
	cB = 0
O:
	if aU != 0 {
		goto P
	}
	aV = aT
Q:
	aW = int32(uint32(aV) >> 2)
	if aW != 0 {
		goto R
	}
	cC = 0
S:
	if aW != 0 {
		goto T
	}
	cD = aV
U:
	aX = aE<<5 | base.B2i32(aP != cx) | cz | cA | cB | cC + base.B2i32(1 < uint32(cD))
e:
	cY = Fn15770(m, l0, b, l, l2, aB, aX, e, 0)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	cE = cY
V:
	if cE == 0 {
		goto b
	}
	aZ = 1
f:
	Fn15757(m, b)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	a0 = aZ
c:
	m.G0 = b - -64
	return a0
a:
	return 0
i:
	e = l3
	goto j
b:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if c0&8 == 0 {
		goto W
	}
	Fn15026(m)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	Fn15027(m, 8986069, 125, 8793595)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	aY = 0
	Fn15028(m, 5, 120, aY, aY)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	aZ = aY
	goto f
k:
	if c != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2048
	goto b
Z:
	i = 0
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = p - 1
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if cJ&4 != 0 {
		goto aa
	}
	if p == 0 {
		goto ab
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(cL+q<<2)))
	bk = 0
	bl = 16
	C = int32(uint32(B) >> (uint(bl) % 32))
	if C != 0 {
		goto ac
	}
	bm = bk
ad:
	if C != 0 {
		goto ae
	}
	D = B
af:
	E = int32(uint32(D) >> 8)
	if E != 0 {
		goto ag
	}
	bn = 0
ah:
	if E != 0 {
		goto ai
	}
	F = D
aj:
	G = int32(uint32(F) >> 4)
	if G != 0 {
		goto ak
	}
	bo = 0
al:
	if G != 0 {
		goto am
	}
	H = F
an:
	I = int32(uint32(H) >> 2)
	if I != 0 {
		goto ao
	}
	bp = 0
ap:
	if I != 0 {
		goto aq
	}
	bq = H
ar:
	J = q<<5 | base.B2i32(B != bk) | bm | bn | bo | bp + base.B2i32(1 < uint32(bq))
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	N = L - 1
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if cM&4 != 0 {
		goto as
	}
	if L == 0 {
		goto at
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(cO+N<<2)))
	bJ = 0
	bK = 16
	Z = int32(uint32(Y) >> (uint(bK) % 32))
	if Z != 0 {
		goto au
	}
	bL = bJ
av:
	if Z != 0 {
		goto aw
	}
	aa = Y
ax:
	ab = int32(uint32(aa) >> 8)
	if ab != 0 {
		goto ay
	}
	bM = 0
az:
	if ab != 0 {
		goto aA
	}
	ac = aa
aB:
	ad = int32(uint32(ac) >> 4)
	if ad != 0 {
		goto aC
	}
	bN = 0
aD:
	if ad != 0 {
		goto aE
	}
	ae = ac
aF:
	af = int32(uint32(ae) >> 2)
	if af != 0 {
		goto aG
	}
	bO = 0
aH:
	if af != 0 {
		goto aI
	}
	bP = ae
aJ:
	ag = N<<5 | base.B2i32(Y != bJ) | bL | bM | bN | bO + base.B2i32(1 < uint32(bP))
h:
	cP = Fn15773(m, l0, b, i, J, ag, e, 0)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cE = cP
	goto V
X:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cI != 0 {
		goto Z
	}
	goto Y
aa:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < a2 {
		goto aK
	}
	bi = i
aL:
	if p != 0 {
		goto aM
	}
	bj = 0
aN:
	J = bj
	goto g
aK:
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	r = cK
	j = q
	a3 = i
	a4 = a2
	a5 = i
aO:
	if j != 0 {
		goto aP
	}
	s = -1
aQ:
	a6 = 0
	a7 = 16
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	u = int32(uint32(t) >> (uint(a7) % 32))
	if u != 0 {
		goto aR
	}
	a8 = a6
aS:
	a9 = 0
	if u != 0 {
		goto aT
	}
	v = t
aU:
	w = int32(uint32(v) >> 8)
	if w != 0 {
		goto aV
	}
	ba = a9
aW:
	if w != 0 {
		goto aX
	}
	x = v
aY:
	y = int32(uint32(x) >> 4)
	if y != 0 {
		goto aZ
	}
	bb = 0
a0:
	if y != 0 {
		goto a1
	}
	z = x
a2:
	A = int32(uint32(z) >> 2)
	if A != 0 {
		goto a3
	}
	bc = 0
a4:
	if A != 0 {
		goto a5
	}
	bd = z
a6:
	if j != 0 {
		goto a7
	}
	be = a8 | base.B2i32(t != a9) | ba | bb | bc + base.B2i32(1 < uint32(bd))
a8:
	bf = (s^-1)&32 + a3 + be
	bg = 1
	bh = a4 - bg
	if bh != 0 {
		r = r + 4
		j = j - bg
		a3 = bf
		a4 = bh
		a5 = s
		goto aO
	}
	bi = bf
	goto aL
aP:
	s = a5
	goto aQ
aR:
	a8 = a7
	goto aS
aT:
	v = u
	goto aU
aV:
	ba = 8
	goto aW
aX:
	x = w
	goto aY
aZ:
	bb = 4
	goto a0
a1:
	z = y
	goto a2
a3:
	bc = 2
	goto a4
a5:
	bd = A
	goto a6
a7:
	be = a6
	goto a8
aM:
	bj = bi
	goto aN
ab:
	J = 0
	goto g
ac:
	bm = bl
	goto ad
ae:
	D = C
	goto af
ag:
	bn = 8
	goto ah
ai:
	F = E
	goto aj
ak:
	bo = 4
	goto al
am:
	H = G
	goto an
ao:
	bp = 2
	goto ap
aq:
	bq = I
	goto ar
as:
	br = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 < br {
		goto a9
	}
	bH = K
ba:
	if L != 0 {
		goto bb
	}
	bI = 0
bc:
	ag = bI
	goto h
a9:
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	O = cN
	k = N
	bs = K
	bt = br
	bu = K
bd:
	if k != 0 {
		goto be
	}
	P = -1
bf:
	bv = 0
	bw = 16
	Q = *(*int32)(unsafe.Add(a, uint32(O)))
	R = int32(uint32(Q) >> (uint(bw) % 32))
	if R != 0 {
		goto bg
	}
	bx = bv
bh:
	by = 0
	if R != 0 {
		goto bi
	}
	S = Q
bj:
	T = int32(uint32(S) >> 8)
	if T != 0 {
		goto bk
	}
	bz = by
bl:
	if T != 0 {
		goto bm
	}
	U = S
bn:
	V = int32(uint32(U) >> 4)
	if V != 0 {
		goto bo
	}
	bA = 0
bp:
	if V != 0 {
		goto bq
	}
	W = U
br:
	X = int32(uint32(W) >> 2)
	if X != 0 {
		goto bs
	}
	bB = 0
bt:
	if X != 0 {
		goto bu
	}
	bC = W
bv:
	if k != 0 {
		goto bw
	}
	bD = bx | base.B2i32(Q != by) | bz | bA | bB + base.B2i32(1 < uint32(bC))
bx:
	bE = (P^-1)&32 + bs + bD
	bF = 1
	bG = bt - bF
	if bG != 0 {
		O = O + 4
		k = k - bF
		bs = bE
		bt = bG
		bu = P
		goto bd
	}
	bH = bE
	goto ba
be:
	P = bu
	goto bf
bg:
	bx = bw
	goto bh
bi:
	S = R
	goto bj
bk:
	bz = 8
	goto bl
bm:
	U = T
	goto bn
bo:
	bA = 4
	goto bp
bq:
	W = V
	goto br
bs:
	bB = 2
	goto bt
bu:
	bC = X
	goto bv
bw:
	bD = bv
	goto bx
bb:
	bI = bH
	goto bc
at:
	ag = 0
	goto h
au:
	bL = bK
	goto av
aw:
	aa = Z
	goto ax
ay:
	bM = 8
	goto az
aA:
	ac = ab
	goto aB
aC:
	bN = 4
	goto aD
aE:
	ae = ad
	goto aF
aG:
	bO = 2
	goto aH
aI:
	bP = af
	goto aJ
l:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < bQ {
		goto by
	}
	b6 = l
bz:
	if ah != 0 {
		goto bA
	}
	b7 = 0
bB:
	aB = b7
	goto d
by:
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = cT
	n = ai
	bR = l
	bS = bQ
	bT = l
bC:
	if n != 0 {
		goto bD
	}
	ak = -1
bE:
	bU = 0
	bV = 16
	al = *(*int32)(unsafe.Add(a, uint32(aj)))
	am = int32(uint32(al) >> (uint(bV) % 32))
	if am != 0 {
		goto bF
	}
	bW = bU
bG:
	bX = 0
	if am != 0 {
		goto bH
	}
	an = al
bI:
	ao = int32(uint32(an) >> 8)
	if ao != 0 {
		goto bJ
	}
	bY = bX
bK:
	if ao != 0 {
		goto bL
	}
	ap = an
bM:
	aq = int32(uint32(ap) >> 4)
	if aq != 0 {
		goto bN
	}
	bZ = 0
bO:
	if aq != 0 {
		goto bP
	}
	ar = ap
bQ:
	as = int32(uint32(ar) >> 2)
	if as != 0 {
		goto bR
	}
	b0 = 0
bS:
	if as != 0 {
		goto bT
	}
	b1 = ar
bU:
	if n != 0 {
		goto bV
	}
	b2 = bW | base.B2i32(al != bX) | bY | bZ | b0 + base.B2i32(1 < uint32(b1))
bW:
	b3 = (ak^-1)&32 + bR + b2
	b4 = 1
	b5 = bS - b4
	if b5 != 0 {
		aj = aj + 4
		n = n - b4
		bR = b3
		bS = b5
		bT = ak
		goto bC
	}
	b6 = b3
	goto bz
bD:
	ak = bT
	goto bE
bF:
	bW = bV
	goto bG
bH:
	an = am
	goto bI
bJ:
	bY = 8
	goto bK
bL:
	ap = ao
	goto bM
bN:
	bZ = 4
	goto bO
bP:
	ar = aq
	goto bQ
bR:
	b0 = 2
	goto bS
bT:
	b1 = as
	goto bU
bV:
	b2 = bU
	goto bW
bA:
	b7 = b6
	goto bB
m:
	aB = 0
	goto d
n:
	ca = b9
	goto o
p:
	av = au
	goto q
r:
	cb = 8
	goto s
t:
	ax = aw
	goto u
v:
	cc = 4
	goto w
x:
	az = ay
	goto y
z:
	cd = 2
	goto A
B:
	ce = aA
	goto C
D:
	cf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < cf {
		goto bX
	}
	cv = aC
bY:
	if aD != 0 {
		goto bZ
	}
	cw = 0
b0:
	aX = cw
	goto e
bX:
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = cW
	o = aE
	cg = aC
	ch = cf
	ci = aC
b1:
	if o != 0 {
		goto b2
	}
	aG = -1
b3:
	cj = 0
	ck = 16
	aH = *(*int32)(unsafe.Add(a, uint32(aF)))
	aI = int32(uint32(aH) >> (uint(ck) % 32))
	if aI != 0 {
		goto b4
	}
	cl = cj
b5:
	cm = 0
	if aI != 0 {
		goto b6
	}
	aJ = aH
b7:
	aK = int32(uint32(aJ) >> 8)
	if aK != 0 {
		goto b8
	}
	cn = cm
b9:
	if aK != 0 {
		goto ca
	}
	aL = aJ
cb:
	aM = int32(uint32(aL) >> 4)
	if aM != 0 {
		goto cc
	}
	co = 0
cd:
	if aM != 0 {
		goto ce
	}
	aN = aL
cf:
	aO = int32(uint32(aN) >> 2)
	if aO != 0 {
		goto cg
	}
	cp = 0
ch:
	if aO != 0 {
		goto ci
	}
	cq = aN
cj:
	if o != 0 {
		goto ck
	}
	cr = cl | base.B2i32(aH != cm) | cn | co | cp + base.B2i32(1 < uint32(cq))
cl:
	cs = (aG^-1)&32 + cg + cr
	ct = 1
	cu = ch - ct
	if cu != 0 {
		aF = aF + 4
		o = o - ct
		cg = cs
		ch = cu
		ci = aG
		goto b1
	}
	cv = cs
	goto bY
b2:
	aG = ci
	goto b3
b4:
	cl = ck
	goto b5
b6:
	aJ = aI
	goto b7
b8:
	cn = 8
	goto b9
ca:
	aL = aK
	goto cb
cc:
	co = 4
	goto cd
ce:
	aN = aM
	goto cf
cg:
	cp = 2
	goto ch
ci:
	cq = aO
	goto cj
ck:
	cr = cj
	goto cl
bZ:
	cw = cv
	goto b0
E:
	aX = 0
	goto e
F:
	cz = cy
	goto G
H:
	aR = aQ
	goto I
J:
	cA = 8
	goto K
L:
	aT = aS
	goto M
N:
	cB = 4
	goto O
P:
	aV = aU
	goto Q
R:
	cC = 2
	goto S
T:
	cD = aW
	goto U
W:
	aZ = 0
	goto f
}
func Fn16193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, f, t, k, l, d, u, e, v, c, w, n, o, g, p int32
	var h, x, y, z, A, B, C, D, i, E, q, F, G, r, H, I int32
	var s int32
	if l3 != 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	f = 0
e:
	t = 25701696
	k = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if k != 0 {
		goto f
	}
	l = 0
g:
	if k != 0 {
		goto h
	}
	d = 9159180
i:
	u = m.G0
	e = u - 1024
	m.G0 = e
	v = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	c = Fn16559(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	n = -1
	if v != 0 {
		goto k
	}
	o = d
l:
	if d != 0 {
		goto m
	}
	g = o
n:
	p = 1023
	if p <= l1 {
		goto o
	}
	h = l1
p:
	x = Fn16562(m, c, g, 0, l0, f, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x < 0 {
		i = n
		goto b
	}
	if l2 != 0 {
		goto q
	}
r:
	B = Fn16565(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15911(m, e, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = B
b:
	Fn16561(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = i
s:
	m.G0 = e + 1024
	if q != 0 {
		goto t
	}
	I = Fn28022(m, l0)
	a = m.M
	s = I
u:
	return s
c:
	j = Fn28022(m, l3)
	a = m.M
	if j < l1 {
		goto v
	}
	b = l1
w:
	if b == 0 {
		s = b
		goto u
	}
	base.MemoryCopy(m, l0, l3, b)
	return b
v:
	b = j
	goto w
d:
	f = 4
	goto e
f:
	l = t
	goto g
h:
	d = l
	goto i
a:
	return 0
j:
	q = -1
	goto s
k:
	o = 25701696
	goto l
m:
	g = d
	goto n
o:
	h = p
	goto p
q:
	z = Fn16564(m, c, g, 0, e, f, h, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 0 {
		i = n
		goto b
	}
	goto r
t:
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8988655, 64, 8725205)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 9, 109, r, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l1 != 0 {
		goto x
	}
y:
	return -1
x:
	base.MemoryFill(m, l0, int32(0), l1)
	goto y
}
func Fn16409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, b, w, x, c, y, d, z, A, f, B, C, D, E, F, G int32
	var g, H, I, h, i, J, K, j, k, L, l, n, N, o, p, O int32
	var q, P, Q, R, S, T, U, V, W, r, X, Y, Z, s, t, aa int32
	var ab, e int32
	var u, ac, ad, ae, af, ag, ah, ai, aj int64
	v = m.G0
	b = v - 32
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = Fn16444(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if c == d {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = C & -61441
	D = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = D | l2
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = Fn16426(m, b+8, b+4, l0, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	if l2 != 4096 {
		goto f
	}
	i = b + 8
	if i == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(b+24)))
	K = *(*int32)(unsafe.Add(a, _consts[137]))
	ag = *(*int64)(unsafe.Add(a, uint32(i)))
	ah = *(*int64)(unsafe.Add(a, _consts[138]))
	ai = *(*int64)(unsafe.Add(a, uint32(b+16)))
	aj = *(*int64)(unsafe.Add(a, _consts[139]))
	j = base.B2i32(base.I64_extend_i32_u(J^K)|(ag^ah|(ai^aj)) == 0)
h:
	if j != 0 {
		goto c
	}
	k = b + 8
	if k == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	l = L
j:
	n = b + 8
	if n == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)+8))
	o = N
l:
	p = b + 8
	if p == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = O
n:
	P = Fn16136(m, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn15572(m, P)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn16136(m, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn15572(m, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = Fn16382(m, R, V, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = r
	if r == 0 {
		goto b
	}
c:
	Y = Fn16422(m, c, l0, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto b
	}
	if l2 != 0 {
		goto o
	}
	s = 6
p:
	t = Fn15670(m, w, s, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if t != 0 {
		e = t
		goto d
	}
b:
	Fn16445(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = 0
d:
	m.G0 = b + 32
	return e
a:
	return 0
e:
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8983749, 862, 8694994)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 5, 524292, f, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = 0
	goto d
f:
	if l2 != 0 {
		goto b
	}
	g = b + 8
	if g == 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+24)))
	I = *(*int32)(unsafe.Add(a, _consts[137]))
	ac = *(*int64)(unsafe.Add(a, uint32(g)))
	ad = *(*int64)(unsafe.Add(a, _consts[138]))
	ae = *(*int64)(unsafe.Add(a, uint32(b+16)))
	af = *(*int64)(unsafe.Add(a, _consts[139]))
	h = base.B2i32(base.I64_extend_i32_u(H^I)|(ac^ad|(ae^af)) == 0)
r:
	if h != 0 {
		goto c
	}
	goto b
q:
	h = 1
	goto r
g:
	j = 1
	goto h
i:
	l = 64
	goto j
k:
	o = 64
	goto l
m:
	q = 20
	goto n
o:
	if l2 != 4096 {
		goto b
	}
	s = 912
	goto p
}
func Fn16599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, u, b, c, k, v, w, x, y, l, z, A, n, o, p, g int32
	var h, i, j, q, r, B, C, D, E, F, G, s, H, I, f, t int32
	var J, K, e int32
	_ = y
	d = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c <= d {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = Fn14316(m, l0, l2, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v <= 0 {
		e = d
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	y = base.B2i32(c == 1)
	if c == 1 {
		goto d
	}
	l = 9159778
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	z = Fn14335(m, l0, 8558377, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z <= 0 {
		e = d
		goto b
	}
	if c == 1 {
		goto c
	}
	n = 0
	if n < c {
		goto f
	}
	o = n
g:
	p = 1
	g = -1
	h = p
	i = k + 1
	j = c - 2
	q = o - p
h:
	r = 24
	B = base.I32_div_u_s(h, r)
	if g+B*r == 0 {
		goto i
	}
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if j != 0 {
		goto k
	}
	s = 9357320
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = Fn14335(m, l0, 8558377, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H <= 0 {
		e = d
		goto b
	}
	f = 1
	t = q - f
	if t != 0 {
		g = g - f
		h = h + f
		i = i + f
		j = j - f
		q = t
		goto h
	}
c:
	J = Fn14309(m, l0, 9356698, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = base.B2i32(J == 1)
b:
	m.G0 = b + 32
	return e
a:
	return 0
d:
	l = 9357320
	goto e
f:
	o = c
	goto g
i:
	C = Fn14309(m, l0, 9356698, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C <= 0 {
		e = d
		goto b
	}
	E = Fn14316(m, l0, l2, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E <= 0 {
		e = d
		goto b
	}
	goto j
k:
	s = 9159778
	goto l
}
func Fn16626(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, v, b, w, q, j, c, h, x, y, z, g, A, d, B, C int32
	var D, r, E, i, F, G, H, e, I, J, K, L, N, O, s, k int32
	var P, Q, R, S, T, U, t, V, u, l, W, n, o, X, f int32
	_, _ = J, R
	p = 0
	v = m.G0
	b = v - 96
	m.G0 = b
	if l1 == p {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = w
g:
	if 0 < q {
		goto h
	}
	if l2 != 0 {
		f = l2
		goto b
	}
	l = Fn16511(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if l != 0 {
		goto i
	}
j:
	f = l
b:
	m.G0 = b + 96
	return f
e:
	o = 0
	if l2 != 0 {
		f = o
		goto b
	}
	if n == 0 {
		f = o
		goto b
	}
	Fn16527(m, n, 9610)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = o
	goto b
f:
	q = -1
	goto g
h:
	j = l2
	c = p
k:
	h = 0
	if l1 == h {
		g = h
		goto c
	}
	if c < 0 {
		g = h
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if x <= c {
		g = h
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y+c<<2)))
	g = z
c:
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = Fn16813(m, A, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d == 0 {
		goto l
	}
	i = 0
	if d == i {
		e = i
		goto d
	}
	if c < 0 {
		e = i
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F <= c {
		e = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G+c<<2)))
	e = H
d:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = Fn14109(m, b+16, 80, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn28022(m, b+16)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = Fn28022(m, N)
	a = m.M
	s = L + O + 4
	k = Fn15905(m, s, 8980500, 84)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if k == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	R = Fn14337(m, k, s, 8579209, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn15908(m, T, 8980500, 88)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	t = c + 1
	if l1 == 0 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = V
o:
	if t < u {
		j = d
		c = t
		goto k
	}
	f = d
	goto b
a:
	return 0
l:
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8980500, 77, 9040586)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 34, 524301, r, r)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = j
	goto e
m:
	n = d
	goto e
n:
	u = -1
	goto o
i:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 10475
	goto j
}
func Fn18138(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, t, b, p, d, g, h, i, k, l, u, v, w, q, x, y int32
	var z, n, o, e, f, r, s, A, B, C, D, j int32
	c = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	if l0 == c {
		j = c
		goto b
	}
	if l1 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p == 0 {
		goto c
	}
	d = l1
	g = p
	h = c
	i = c
	k = c
	l = c
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch u - 100 {
	case 0:
		goto i
	default:
		n = h
		o = i
		e = k
		f = l
	case 12:
		goto j
	}
d:
	r = d + 20
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != 0 {
		d = r
		g = s
		h = n
		i = o
		k = e
		l = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 36
	if e == 0 {
		goto e
	}
	A = Fn15991(m, e, b+12, 256)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto e
	}
	j = 0
b:
	m.G0 = b + 16
	return j
c:
	j = 1
	goto b
f:
	n = h
	o = i
	e = k
	f = l
	goto d
g:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8966598, q, 8611609)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn15028(m, 57, 252, 8909657, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	goto b
j:
	w = Fn28015(m, 8549721, g+1)
	a = m.M
	if w != 0 {
		goto f
	}
	if i == 0 {
		n = h
		o = d
		e = d
		f = l
		goto d
	}
	q = 55
	goto g
i:
	v = Fn28015(m, 8803040, g+1)
	a = m.M
	if v != 0 {
		goto f
	}
	if h == 0 {
		n = d
		o = i
		e = k
		f = d
		goto d
	}
	q = 44
	goto g
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 4
	if f == 0 {
		goto c
	}
	C = Fn15991(m, f, b+12, 32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto c
	}
	j = 0
	goto b
}
func Fn18200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var o, b, h, p, q, r, s, t, u, i, j, d, v, w, x, y int32
	var z, A, B, C, D, E, k, l, f, F, G, H, g, n, I, J int32
	var K, e, L, c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	h = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	p = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if p != 0 {
		goto d
	}
	if l4 == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	B = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, A, b+4, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = D
	l = E
g:
	f = Fn18458(m, l1, l2, l, k, l5, l6)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f != 0 {
		goto h
	}
	g = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	switch I - 6 {
	case 0:
		goto i
	default:
		e = g
	case 10:
		goto j
	}
c:
	Fn14170(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = e
b:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	if l4 != 0 {
		goto k
	}
	i = h
	j = 0
l:
	d = Fn18457(m, l1, l2, j, i, l5, l6)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto m
	}
	x = Fn17030(m, l0, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn16210(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = x
	goto b
k:
	q = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	r = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, q, b+12, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = t
	j = u
	goto l
a:
	return 0
n:
	c = 0
	goto b
m:
	Fn16210(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = 0
	goto b
e:
	k = -1
	l = 0
	goto g
f:
	c = 0
	goto b
h:
	G = Fn14548(m, 10268, l0, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = G
	goto c
j:
	Fn14151(m, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = g
	goto c
i:
	Fn14113(m, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = g
	goto c
}
func Fn18561(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, s, t, c, g, j, u, d, h, k, v, l, e, w, x int32
	var y, n, o, p, q, z, r, i, A, B, C, D, E, F, G, H int32
	var I int32
	var J, K, L, N int64
	f = 0
	b = Fn15906(m, 36, 8984384, 205)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	r = f
e:
	return r
b:
	Fn14824(m, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn14824(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15079(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn15910(m, F, G, 8984384, 192)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15908(m, b, 8984384, 194)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		return 0
	}
a:
	return 0
d:
	J = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto f
	}
	d = f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto h
	}
	l = 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e != 0 {
		goto j
	}
	n = 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == 0 {
		goto c
	}
	q = Fn15922(m, o, p, 8984384, 238)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q == 0 {
		i = d
		goto b
	}
c:
	r = b
	goto e
f:
	j = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = j + 1
	if base.B2i32(0 < j) == 0 {
		i = f
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = u
	goto g
h:
	k = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = k + 1
	if base.B2i32(0 < k) == 0 {
		i = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = v
	goto i
j:
	w = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if w == 0 {
		goto l
	}
m:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = y
	goto k
l:
	x = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = x + 1
	goto m
}
func Fn18578(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, c, n, o, d, p, q, r, b, s, f, t, u, v, w int32
	var g, x, y, z, A, B, C, D, e, h, E, F, i, G int32
	var H, j int64
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto c
	}
	c = Fn15906(m, 12, 8984476, 149)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	i = 0
f:
	G = m.G0
	m.G0 = G + 32
	return i
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	H = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c))) = H
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if r == 0 {
		goto b
	}
	b = Fn15905(m, 8, 8988799, 63)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	f = base.I32_wrap_i64(j)
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t + 1
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+24))
	g = m.T0[w].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	if g != 0 {
		e = b
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+28))
	m.T0[z].(func(*base.Module, int32))(m, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15503(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15908(m, b, 8988799, 53)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	e = 0
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	if e != 0 {
		goto h
	}
	Fn15908(m, c, 8984476, 157)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto e
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = E + 1
	i = c
	goto f
}
func Fn19206(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, p, q, e, r, s, h, i, t, u, v, w, f, x int32
	var y, z, j, A, B, C, D, k, l, E, F, G, g, H, d int32
	var c int64
	n = m.G0
	b = n - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if o == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = 8735719
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto b
	}
	t = m.T0[i].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8985154, 70, 8462733)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 182, f, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8985154, 97, 8735527)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 201, j, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = f
c:
	m.G0 = b + 48
	return d
e:
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8985154, 91, 8735527)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 57, 199, e, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		d = e
		goto c
	}
a:
	return 0
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, s, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l == 0 {
		goto d
	}
	m.T0[l].(func(*base.Module, int32))(m, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	if C != 0 {
		d = 1
		goto c
	}
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8985154, 103, 8735527)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 57, 199, g, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = g
	goto c
}
func Fn19211(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, n, o, p, c, q, r, s, d, t, u, v, e, w, x, y int32
	var f, z, A, B, g, C, D, E, h, F, G, H, i, I, J, K int32
	var j, L, N, O, k, P, Q, l, R, S int32
	var T, U int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	o = Fn15976(m, b, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		return 0
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	r = Fn15976(m, c, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	return 0
a:
	return 0
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	u = Fn15981(m, d, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		return 0
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	x = Fn15981(m, e, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		return 0
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if f == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	A = Fn15981(m, f, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		return 0
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if g == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	D = Fn15981(m, g, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		return 0
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if h == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	G = Fn15981(m, h, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		return 0
	}
h:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if i == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	J = Fn15981(m, i, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		return 0
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if j == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	N = Fn15981(m, j, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		return 0
	}
j:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if k == 0 {
		goto k
	}
	T = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	P = Fn15987(m, k, T)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		return 0
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if l == 0 {
		goto l
	}
	U = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	R = Fn15987(m, l, U)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		return 0
	}
l:
	return 1
}
func Fn19641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, t, b, u, v, w, x, y, z, A, o, B, C, D, p, E int32
	var F, g, G, H, I, J, K, L, e, N, O, P, h, Q, d, i int32
	var q, r, s, j, R, S, T, U, k, l, V, n, W, X, Y, Z int32
	var f int32
	c = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	v = u | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(v)
	w = Fn19637(m, l0, l2, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		f = c
		goto c
	}
	y = Fn19642(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		f = c
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if A == 0 {
		goto g
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = 0
	p = l0 + 63
	E = Fn15942(m, b+4, p, 256)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto e
	}
	g = b + 4
	if D != 1143 {
		e = c
		goto d
	}
	G = Fn18739(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		e = c
		goto d
	}
	I = Fn18734(m, g, -1, 23721120, 10)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		e = c
		goto d
	}
	K = Fn18740(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = base.B2i32(K != 0)
d:
	if e == 0 {
		goto e
	}
	N = Fn15947(m, b+4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto i
	}
e:
	Fn15955(m, b+4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	Y = Fn15085(m, W, X, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = base.B2i32(Y != 0)
c:
	m.G0 = b + 32
	return f
a:
	return 0
g:
	o = Fn15082(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = o
	if o == 0 {
		f = c
		goto c
	}
	goto h
i:
	h = l0 + 320
	if h == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b+4)+12))
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
j:
	d = b + 4
	i = 0
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q == i {
		goto k
	}
	j = q
l:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if R&1 != 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = j + U
f:
	l = k
n:
	Fn15955(m, b+4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if n == 0 {
		goto b
	}
	if n == 0 {
		goto b
	}
	base.MemoryCopy(m, p, l, n)
	goto b
k:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r == 0 {
		k = i
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s == 0 {
		k = i
		goto f
	}
	j = s
	goto l
m:
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = j + S - T
	goto n
}
func Fn19874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, l, n, o, p, h, i, q, r, d, s, e, t, u, v, w int32
	var x, j, k, y, z, f, A, g, B, c int32
	b = 0
	if l1 == b {
		c = b
		goto a
	}
	if l2 == 0 {
		c = b
		goto a
	}
	l = Fn28015(m, l2, 8512598)
	a = m.M
	if l == 0 {
		goto d
	}
	u = Fn28015(m, l2, 8473252)
	a = m.M
	if u != 0 {
		c = b
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15910(m, v, w, 8990345, 186)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 0 {
		goto c
	}
	f = Fn15905(m, j, 8990345, 194)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	if f == 0 {
		c = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
c:
	c = 1
a:
	return c
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15910(m, n, o, 8990345, 186)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 0 {
		goto c
	}
	d = Fn15905(m, h, 8990345, 194)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	if d == 0 {
		c = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	goto c
b:
	return 0
h:
	i = Fn15905(m, 1, 8990345, 191)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	if i != 0 {
		goto c
	}
	c = b
	goto a
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, d, t, e)
	goto j
e:
	k = Fn15905(m, 1, 8990345, 191)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	if k != 0 {
		goto c
	}
	c = b
	goto a
f:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, f, B, g)
	goto g
}
func Fn19913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, c, i, j, w, x, k, y, l, n, z, A, B, e, o int32
	var p, q, f, g, d, r, C, D, s, E, t, u, v, F, G, H int32
	if 1073741824 <= uint32(l3) {
		goto c
	}
	f = l1
	g = l2
	d = l3
d:
	if d != 0 {
		goto e
	}
f:
	return 1
c:
	h = l0 + 32
	b = l1
	c = l2
	i = l3
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if j != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if z&2 != 0 {
		goto i
	}
	Fn17278(m, c, b, 1073741824, n, h, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	e = 1073741824
	o = b + e
	p = c + e
	q = i - e
	if i < e {
		b = o
		c = p
		i = q
		goto g
	}
	f = o
	g = p
	d = q
	goto d
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	k = 1
	m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, c, b, 1073741824, w, h, int32(uint32(x)>>(uint(k)%32))&k)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto b
	}
a:
	return 0
i:
	Fn17277(m, c, b, 1073741824, n, h, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if r != 0 {
		goto j
	}
	t = l0 + 32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if F&2 != 0 {
		goto k
	}
	Fn17278(m, g, f, d, v, t, u)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto f
j:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	s = 1
	m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, g, f, d, C, l0+32, int32(uint32(D)>>(uint(s)%32))&s)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return 1
k:
	Fn17277(m, g, f, d, v, t, u)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return 1
}
func Fn20158(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, j, c, g, d, e, k, h, l, n, o, i, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	_, _, _ = l, B, D
	b = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if b != 0 {
		goto e
	}
f:
	return
e:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+408)) = f
	j = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if f < j {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(q) <= uint32(b) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(r) <= uint32(b) {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(t) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = 0
	goto f
g:
	c = b
	g = 0
j:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(k+l1)))
	if h == 0 {
		goto d
	}
	l = m.T0[h].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	Fn20021(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	i = g + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if i < p {
		c = c + 4
		g = i
		goto j
	}
	goto h
a:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if v != 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, _consts[140]))
	if x != 0 {
		goto l
	}
m:
	F = *(*int32)(unsafe.Add(a, _consts[141]))
	m.T0[F].(func(*base.Module, int32))(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto b
k:
	Fn19923(m, l0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
l:
	y = *(*int32)(unsafe.Add(a, _consts[142]))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 25704416
	C = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[143])) = C - z
	D = 25704452
	E = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, _consts[144])) = E - 1
	goto m
}
func Fn20185(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, g, b, d, l, e, c, n, o, p, q, r, s, t, u, v int32
	var h, w, x, i, y, j, z, f, A, B, C int32
	var D, E int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if k != 0 {
		goto f
	}
g:
	return
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto h
	}
i:
	if l1 != 0 {
		f = l1
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if E == 0 {
		goto j
	}
	h = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = *(*int32)(unsafe.Add(a, _consts[145]))
	i = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, w, 1, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if i == 0 {
		f = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if j != 0 {
		goto k
	}
l:
	f = 1
a:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	B = *(*int32)(unsafe.Add(a, _consts[146]))
	m.T0[B].(func(*base.Module, int32, int32))(m, A, f+1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto g
h:
	b = g
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(l) <= uint32(l1) {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b == n {
		goto n
	}
o:
	if d == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = e
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
e:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	q = p&65520 | 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(q)
	D = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if D != 0 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if r == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+52))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, _consts[147]))
	m.T0[u].(func(*base.Module, int32, int32, int32))(m, s, t, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
c:
	if d != 0 {
		b = d
		goto m
	}
	goto i
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	goto o
d:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = d
	goto e
q:
	o = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+41)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	if e == 0 {
		goto q
	}
	goto d
b:
	return
j:
	f = 0
	goto a
k:
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	base.MemoryFill(m, z, int32(0), j)
	goto l
}
func Fn20186(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, o, p, h, q, r, s, c, t, u, v, w, x, f, y, z int32
	var A, g, B, C, i, D, b, d int32
	var j, k, l, n int64
	_ = z
	e = 0
	o = *(*int32)(unsafe.Add(a, _consts[140]))
	if o != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, _consts[151]))
	i = m.T0[C].(func(*base.Module, int32) int32)(m, 512)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if i == 0 {
		d = e
		goto b
	}
	b = i
d:
	base.MemoryFill(m, b, int32(0), int32(512))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	d = b
b:
	return d
e:
	p = *(*int32)(unsafe.Add(a, _consts[148]))
	h = m.T0[p].(func(*base.Module, int32) int32)(m, 512)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[149]))
	if uint32(r) <= 511 {
		goto f
	}
g:
	j = *(*int64)(unsafe.Add(a, _consts[150]))
	if j <= 0 {
		goto c
	}
	k = base.I64_extend_i32_s(h)
	l = int64(*(*uint32)(unsafe.Add(a, _consts[143])))
	if j-k <= l {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = 0
c:
	s = *(*int32)(unsafe.Add(a, _consts[151]))
	c = m.T0[s].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		d = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[142]))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[143]))
	f = v + x
	*(*int32)(unsafe.Add(a, _consts[143])) = f
	y = *(*int32)(unsafe.Add(a, _consts[153]))
	if uint32(y) < uint32(f) {
		goto i
	}
j:
	z = 25704452
	A = *(*int32)(unsafe.Add(a, _consts[144]))
	g = A + 1
	*(*int32)(unsafe.Add(a, _consts[144])) = g
	B = *(*int32)(unsafe.Add(a, _consts[154]))
	if uint32(g) <= uint32(B) {
		b = c
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = g
	b = c
	goto d
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, _consts[149])) = 512
	goto g
h:
	*(*int32)(unsafe.Add(a, _consts[152])) = 1
	n = *(*int64)(unsafe.Add(a, _consts[155]))
	if n == 0 {
		goto c
	}
	if l < n-k {
		goto c
	}
	d = e
	goto b
i:
	*(*int32)(unsafe.Add(a, _consts[153])) = f
	goto j
}
func Fn20312(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, i, j, d, k, l, e, n, o, p, f, q, g, r, s, t int32
	var u, v, w, x int32
	var c float64
	var h int64
	_ = t
	if 67 <= l1 {
		goto d
	}
	if l1 != 66 {
		goto a
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if d&2 != 0 {
		goto b
	}
	if d&44 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if 32 <= k {
		goto e
	}
	n = Fn19985(m, l0, 32, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if n != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = p
g:
	Fn20305(m, f, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(g)
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	s = r&64977 | 514
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(s)
	if l2 == g {
		goto b
	}
	t = Fn20065(m, l0, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
b:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	x = w & 65491
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(x)
a:
	return
d:
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if b&4 != 0 {
		goto a
	}
	if b&40 == 0 {
		goto h
	}
	if 69 < uint32(l1) {
		goto a
	}
	if b&32 == 0 {
		goto i
	}
j:
	j = b&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(j)
	return
h:
	if b&2 == 0 {
		goto a
	}
	Fn20110(m, l0, 1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
c:
	return
i:
	c = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_gt(base.F64_abs(c), float64(9.223372036854775e+18)) != 0 {
		goto a
	}
	if base.F64_ne(c, base.F64_trunc(c)) != 0 {
		goto a
	}
	h = base.I64_trunc_sat_f64_s(c)
	if 18446744073709551613 < uint64(h+9223372036854775807) {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto j
f:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(v)
	goto b
e:
	l = d & 45
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(l)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	f = e
	goto g
}
func Fn20424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, s, c, t, h, u, i, d, b, j, v, w, k, l, n, o int32
	var p, e, q, r, x, f int32
	g = 0
	s = m.G0
	c = s - 16
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 4607182418800017408
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if t == g {
		f = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < h {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = 2147483647
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 4746794007244308480
	return 0
a:
	return f
e:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = 20
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 4626322717216342016
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = n + l<<3
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(o-4))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(o-8))) = p
	e = 0
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q == e {
		f = e
		goto a
	}
	r = n + q<<3
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(r-4))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(r-8))) = 2
	f = e
	goto a
c:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	d = 0
	b = u
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j < i {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if v != 2 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	if w == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+8+(j-i)<<2))) = d + 1
b:
	k = d + 1
	if h != k {
		d = k
		b = b + 12
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != 0 {
		goto e
	}
	goto d
g:
	return 19
}
func Fn20638(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, k, g, d, h, e, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, i, C, f, D, E int32
	b = l0
a:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	c = j
g:
	switch c - 139 {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto b
	case 29:
		goto i
	case 31:
		goto j
	case 33:
		goto k
	case 38:
		goto c
	case 39:
		goto l
	default:
	}
	if c == 36 {
		goto m
	}
b:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(b)+5)))
	if A&1056 != 0 {
		goto n
	}
	if c == 176 {
		goto o
	}
d:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	f = C
e:
	return base.I32_extend8_s(f)
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = Fn20481(m, D, 0)
	a = m.M
	return base.I32_extend8_s(E)
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y+8)))
	b = z
	goto a
k:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if x != 88 {
		goto b
	}
	goto c
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	v = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<4+8)))
	b = w
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q+8)))
	b = r
	goto a
f:
	h = 68
	e = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	if e < 0 {
		f = h
		goto e
	}
	l = int32(*(*int16)(unsafe.Add(a, uint32(d)+34)))
	if l <= e {
		f = h
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n+e*12)+5)))
	return base.I32_extend8_s(o)
j:
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if g == 0 {
		goto b
	}
	d = g
	goto f
i:
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = k
	goto f
n:
	B = *(*int32)(unsafe.Add(a, uint32(b+12)))
	b = B
	goto a
o:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if i != 176 {
		c = i
		goto g
	}
	goto d
	goto d
}
func Fn21018(m *base.Module, l0 int32) {
	a := m.M
	var k, l, d, n, o, b, p, g, h, c, q, r, s, t, u, e int32
	var i, j, v, w, x, y, z, A, f, B, C, D, E, F, G, H int32
	var I, J, K, L int32
	_, _ = F, H
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(n) <= uint32(o) {
		goto b
	}
e:
	b = *(*int32)(unsafe.Add(a, uint32(d)+48))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	if p != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q - 1
	r = *(*int32)(unsafe.Add(a, uint32(c)+56))
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+52))
	u = base.I32_rem_u_s(s, t)
	e = r + u<<2
f:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	j = i + 16
	if b != i {
		e = j
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = w - 1
	Fn21021(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(z) < uint32(y) {
		goto e
	}
b:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if A != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if f == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[140]))
	if B != 0 {
		goto g
	}
h:
	J = *(*int32)(unsafe.Add(a, _consts[141]))
	m.T0[J].(func(*base.Module, int32))(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = 0
c:
	L = m.G0
	m.G0 = L + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	C = *(*int32)(unsafe.Add(a, _consts[142]))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 25704416
	G = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[143])) = G - D
	H = 25704452
	I = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, _consts[144])) = I - 1
	goto h
}
func Fn21021(m *base.Module, l0 int32) {
	a := m.M
	var g, h, c, i, j, b, k, l, n, o, p, q, d, r, s, e int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var f, J, K int32
	_, _, _, _, _, _ = n, p, r, x, D, F
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if i != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[156]))
	if uint32(b) < uint32(k) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[157]))
	if uint32(l) <= uint32(b) {
		goto b
	}
	n = 25704872
	o = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	*(*int32)(unsafe.Add(a, _consts[158])) = b
	p = 25704420
	q = *(*int32)(unsafe.Add(a, _consts[159]))
	d = 1
	*(*int32)(unsafe.Add(a, _consts[159])) = q - d
	r = 25704876
	s = *(*int32)(unsafe.Add(a, _consts[160]))
	e = s + d
	*(*int32)(unsafe.Add(a, _consts[160])) = e
	t = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, _consts[162])) = base.B2i32(e < t)
a:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = J - 1
	K = m.G0
	m.G0 = K + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l0
	goto a
b:
	u = *(*int32)(unsafe.Add(a, _consts[142]))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	x = 25704424
	y = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, _consts[163])) = y - v
	z = *(*int32)(unsafe.Add(a, _consts[140]))
	if z != 0 {
		goto f
	}
g:
	H = *(*int32)(unsafe.Add(a, _consts[141]))
	m.T0[H].(func(*base.Module, int32))(m, b)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto a
	}
c:
	return
f:
	A = *(*int32)(unsafe.Add(a, _consts[142]))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	D = 25704416
	E = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[143])) = E - B
	F = 25704452
	G = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, _consts[144])) = G - 1
	goto g
}
func Fn21130(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, o, g, p, q, d, r, s, b, t, j, e, c, u, v, k int32
	var l, n, h, w, x, y, z, A, B, C, D, E, F, i int32
	_, _ = A, C
	f = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(o)+16))
	p = base.I32_div_s(g+3, int32(2))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != 0 {
		goto c
	}
	d = p << 3
	r = Fn19928(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto e
	}
f:
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
c:
	if l1 != 0 {
		h = f
		goto b
	}
	i = f
d:
	return i
b:
	w = *(*int32)(unsafe.Add(a, _consts[140]))
	if w != 0 {
		goto g
	}
h:
	E = *(*int32)(unsafe.Add(a, _consts[141]))
	m.T0[E].(func(*base.Module, int32))(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = h
	goto d
i:
	if d != 0 {
		goto j
	}
k:
	if g <= 0 {
		goto l
	}
	j = 4
	e = 0
	c = f
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c < u {
		goto n
	}
o:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
	*(*int32)(unsafe.Add(a, uint32(b+j+k<<2))) = e
	l = c
p:
	n = e + 1
	if g != n {
		e = n
		c = l
		goto m
	}
	h = b
	goto b
a:
	return 0
e:
	b = Fn19930(m, base.I64_extend_i32_u(d))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b != 0 {
		goto i
	}
	goto f
j:
	base.MemoryFill(m, b, int32(0), d)
	goto k
l:
	if l1 != 0 {
		h = b
		goto b
	}
	i = b
	goto d
q:
	l = c + 1
	goto p
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1+j+c<<2)))
	if e == v {
		goto q
	}
	goto o
g:
	x = *(*int32)(unsafe.Add(a, _consts[142]))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 25704416
	B = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[143])) = B - y
	C = 25704452
	D = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, _consts[144])) = D - 1
	goto h
}
func Fn21181(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, B, q, b, C, D, h, an, E, F, G, H, ao, ap, d, i int32
	var aq, I, j, ar, k, as, r, s, t, at, au, J, K, av, aw, L int32
	var u, N, O, e, ax, P, ay, az, aA, Q, c, aB, R, S, l, aC int32
	var T, U, V, W, aD, aE, f, n, aF, X, o, aG, p, aH, v, w int32
	var x, aI, aJ, Y, Z, aK, aL, aa, y, ab, ac, g, ad, aM, aN, aO int32
	var ae, af, ag, aP, aQ, z, ah, ai, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1 int32
	var aj, ak, al, am, a2 int64
	A = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if 2 <= A {
		goto i
	}
j:
	ag = l1 + 80
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP)+4)))
	z = ag + aQ*104
	a2 = *(*int64)(unsafe.Add(a, uint32(z)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = a2
	ah = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(base.B2i32(ah == ai))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	if aR == ai {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aS != 0 {
		goto b
	}
	if ah == 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)+96))
	if aT == 0 {
		goto k
	}
b:
	aU = Fn21157(m, l1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto l
	}
k:
	Fn21144(m, l0, l1, 0, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	return
i:
	B = l1 + 80
	q = A
m:
	b = q - 1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	D = 2
	h = C + b<<(uint(D)%32)
	an = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	E = base.I32_div_s(an, D)
	if E <= b {
		goto n
	}
	H = C + b<<3
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(H)+4)))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	d = ao
	i = ap
o:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(aq)
	I = l1 + 80
	j = I + i*104
	ar = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ar != 0 {
		goto p
	}
	O = d
q:
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(O)
	e = 0
d:
	if e == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ax == 0 {
		goto r
	}
s:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	Q = base.I32_div_s(aA+e, int32(2))
	if Q < b {
		goto c
	}
	c = Q
t:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aB != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	S = 2
	l = R + c<<(uint(S)%32)
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	T = base.I32_div_s(aC, S)
	if T <= c {
		goto u
	}
	W = R + c<<3
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(W)+4)))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	f = aD
	n = aE
v:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(aF)
	X = l1 + 80
	o = X + n*104
	aG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aG != 0 {
		goto w
	}
	ac = f
x:
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(ac)
	g = 0
e:
	if g != 0 {
		goto y
	}
	ae = c
z:
	af = base.I32_div_s(ae, int32(2))
	if b <= af {
		c = af
		goto t
	}
c:
	if 2 < q {
		q = b
		goto m
	}
	goto j
n:
	F = 1
	G = (b - E) << (uint(F) % 32)
	d = G | F
	i = G
	goto o
p:
	k = I + d*104
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if as == 0 {
		goto A
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+76))
	s = *(*int32)(unsafe.Add(a, uint32(k)+76))
	if r < s {
		goto B
	}
	t = s
C:
	if 0 < t {
		goto D
	}
E:
	K = r - s
	if K != 0 {
		u = K
		goto f
	}
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(av)
	aj = *(*int64)(unsafe.Add(a, uint32(j)+88))
	ak = *(*int64)(unsafe.Add(a, uint32(k)+88))
	if aj == ak {
		goto F
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if aw == base.B2i32(ak < aj) {
		goto G
	}
	L = 1
H:
	u = L
f:
	if u < 0 {
		goto I
	}
	N = d
J:
	O = N
	goto q
A:
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(i)
	e = 0
	goto d
B:
	t = r
	goto C
D:
	at = *(*int32)(unsafe.Add(a, uint32(j)+72))
	au = *(*int32)(unsafe.Add(a, uint32(k)+72))
	J = Fn28009(m, at, au, t)
	a = m.M
	if J != 0 {
		u = J
		goto f
	}
	goto E
F:
	e = d
	goto d
G:
	L = -1
	goto H
I:
	N = i
	goto J
r:
	P = B + e*104
	ay = *(*int32)(unsafe.Add(a, uint32(P)+36))
	m.T0[ay].(func(*base.Module, int32, int32, int32))(m, l0, P, 0)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		goto s
	}
a:
	return
u:
	U = 1
	V = (c - T) << (uint(U) % 32)
	f = V | U
	n = V
	goto v
w:
	p = X + f*104
	aH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aH == 0 {
		goto K
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)+76))
	w = *(*int32)(unsafe.Add(a, uint32(p)+76))
	if v < w {
		goto L
	}
	x = w
M:
	if 0 < x {
		goto N
	}
O:
	Z = v - w
	if Z != 0 {
		y = Z
		goto g
	}
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(aK)
	al = *(*int64)(unsafe.Add(a, uint32(o)+88))
	am = *(*int64)(unsafe.Add(a, uint32(p)+88))
	if al == am {
		goto P
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if aL == base.B2i32(am < al) {
		goto Q
	}
	aa = 1
R:
	y = aa
g:
	if y < 0 {
		goto S
	}
	ab = f
T:
	ac = ab
	goto x
K:
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(n)
	g = 0
	goto e
L:
	x = v
	goto M
N:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+72))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+72))
	Y = Fn28009(m, aI, aJ, x)
	a = m.M
	if Y != 0 {
		y = Y
		goto g
	}
	goto O
P:
	g = f
	goto e
Q:
	aa = -1
	goto R
S:
	ab = n
	goto T
y:
	ad = B + g*104
	aM = *(*int32)(unsafe.Add(a, uint32(ad)+36))
	m.T0[aM].(func(*base.Module, int32, int32, int32))(m, l0, ad, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	ae = aO + g
	goto z
l:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aX == 0 {
		goto U
	}
h:
	return
U:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(aY)+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	m.T0[a0].(func(*base.Module, int32, int32))(m, l1, ag+aZ*104)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn21189(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, d, y, z, A, B, C, D, l, n, o, E, F, p, q int32
	var r, f, b, g, s, G, c, e, t, u, H, h, v, i, w int32
	var I, x, J, K int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = int64(*(*int32)(unsafe.Add(a, uint32(k)+8)))
	x = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if x+base.I64_extend_i32_s(d) <= I {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn21207(m, j, l1, A, l0+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D
	return
e:
	K = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d <= 0 {
		i = l
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	o = n + 4
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	p = F + base.I32_wrap_i64(x)
	q = o
	r = 0
	f = p
	b = l
	g = 0
f:
	s = f + 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	c = r + G - 2
	e = q
g:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if t < c {
		goto h
	}
	if c == t {
		goto i
	}
	h = b
	v = g
j:
	if uint32(s) < uint32(p+d) {
		q = e
		r = c
		f = s
		b = h
		g = v
		goto f
	}
	i = h
a:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i - w
	return
b:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if d <= z {
		goto e
	}
	goto c
d:
	return
h:
	u = e + 4
	if u != o+E<<2 {
		e = u
		goto g
	}
	i = b
	goto a
i:
	H = c - g + 2
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(H)
	h = b + 1
	v = c
	goto j
}
func Fn21272(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, B, C, D, q, r, h, E, b, d, F, i, j, k, l, s int32
	var t, u, n, v, e, w, o, G, x, H, y, I, J, p, K, L int32
	var z, A, N, f int32
	var c int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if B != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+72))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	q = g + D*104
	r = *(*int32)(unsafe.Add(a, uint32(q)+152))
	if r != 0 {
		goto f
	}
	h = 0
g:
	E = *(*int32)(unsafe.Add(a, uint32(q)+156))
	b = E - 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d < 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b < d {
		goto h
	}
	i = d
i:
	j = 0
	if i == j {
		e = j
		goto c
	}
	k = F
	l = h
	s = i
j:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if t == u {
		goto k
	}
	e = t - u
c:
	if 0 <= e {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
a:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = w
	if b == w {
		f = 0
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(b) <= uint32(o) {
		goto n
	}
	if o != 0 {
		goto o
	}
	x = 64
p:
	c = base.I64_extend_i32_s(x)
q:
	if uint64(c) < uint64(base.I64_extend_i32_u(b)) {
		c = c << 1
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	y = 7
	I = Fn19928(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	if I != 0 {
		f = y
		goto b
	}
	p = Fn19932(m, H, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	if p == 0 {
		f = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = p
	*(*uint32)(unsafe.Add(a, uint32(l0)+64)) = uint32(c)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	z = p
	A = L
r:
	if b != 0 {
		goto s
	}
t:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = N + b
u:
	f = 0
b:
	return f
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	goto u
f:
	h = r + 1
	goto g
h:
	i = b
	goto i
k:
	n = 1
	v = s - n
	if v != 0 {
		k = k + n
		l = l + n
		s = v
		goto j
	}
	e = j
	goto c
l:
	if e != 0 {
		goto a
	}
	if b <= d {
		goto a
	}
	goto m
n:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	z = G
	A = 0
	goto r
o:
	x = o
	goto p
d:
	return 0
s:
	base.MemoryCopy(m, z+A, h, b)
	goto t
}
func Fn21412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, c, b, h, i, j, d, k, l, n, o, p, q, r, s, f int32
	var t, e, u, v, w int32
	var x, y int64
	g = m.G0
	c = g - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch l2 - 256 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto a
	case 3:
		goto d
	default:
	}
	if l2 != 4 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if q&1 == 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if r != 0 {
		goto a
	}
	base.MemoryCopy(m, l1+2088, b+84, int32(98))
a:
	m.G0 = c + 16
	return 0
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if s&1 == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+237)))
	if f&32 != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+236)))
	if t&254 == 4 {
		goto e
	}
	e = b + 200
f:
	x = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = y
	Fn21768(m, l1, 5, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto g
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+237)))
	w = v | 32
	*(*uint8)(unsafe.Add(a, uint32(b)+237)) = uint8(w)
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = -1
	goto a
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(h+i<<2+216))) = j
	d = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+178)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+130)) = uint8(d)
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+237)))
	l = k | 16
	*(*uint8)(unsafe.Add(a, uint32(b)+237)) = uint8(l)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if n&1 == d {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, l1+2088, p+84, int32(98))
	goto a
e:
	if f&1 == 0 {
		goto a
	}
	e = b + 216
	goto f
g:
	return 0
}
func Fn21444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, s, t, u, c, j, f, k, l, v, h, w, n, x, g, o int32
	var i, y, d, p, z, A, B, C, D, q, r, E, F, G, H, e int32
	var I int32
	_ = G
	b = 0
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < b {
		goto f
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if u&1 != 0 {
		e = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if l2 != 259 {
		goto g
	}
	if j == 0 {
		e = b
		goto a
	}
	g = c + 36
	o = b
h:
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	y = m.G0
	d = y - 16
	m.G0 = d
	if i == 0 {
		goto e
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+52))
	B = m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, l1, 16, d+12, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = base.B2i32(D != 0)
i:
	m.G0 = d + 16
	if q == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	G = Fn21377(m, F, l1, 1, 259, l3, l4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
c:
	e = 0
a:
	I = m.G0
	m.G0 = I + 32
	return e
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if j == 0 {
		e = b
		goto a
	}
	f = c + 40
	k = b
k:
	l = *(*int32)(unsafe.Add(a, uint32(f-4)))
	if l == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if v != 0 {
		goto d
	}
	h = Fn21377(m, l, l1, 0, l2, l3, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if h == 81 {
		goto d
	}
	if h != 0 {
		e = h
		goto a
	}
d:
	n = k + 1
	x = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if uint32(n) < uint32(x) {
		f = f + 28
		k = n
		goto k
	}
	goto c
b:
	return 0
e:
	q = 0
	goto i
j:
	r = o + 1
	E = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if uint32(r) < uint32(E) {
		g = g + 28
		o = r
		goto h
	}
	goto c
	goto c
}
func Fn21821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, d, b, c, e, f, g, h, n, i, o, j, p, q, r, s int32
	var t, u, v, w, k, x, y int32
	l = m.G0
	d = 32
	b = l - d
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l2)+440))
	if c&544 == d {
		goto f
	}
	f = c
g:
	g = int32(uint32(f^-1)>>9) & 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g*5 + 23806479
	h = Fn21784(m, l0, l1, 8580673, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+136)) = g
	if l0 == 0 {
		goto d
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if i == 32 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if o&8 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if j != 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, _consts[164]))
	if r <= 0 {
		goto b
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9018038
	s = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	Fn21526(m, l0, 9006936, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
b:
	u = 32
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(u)
j:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if w&8 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if k != 0 {
		goto k
	}
e:
	Fn21517(m, l0, 8403567, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
a:
	m.G0 = b + 32
	return h
f:
	e = c | 512
	*(*int32)(unsafe.Add(a, uint32(l2)+440)) = e
	f = e
	goto g
c:
	return 0
d:
	v = 32
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(v)
	if l0 == 0 {
		goto a
	}
	goto j
h:
	p = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if p <= 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[164]))
	if 0 < q {
		goto i
	}
	goto b
k:
	x = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if x <= 0 {
		goto a
	}
	goto e
	goto e
}
func Fn21837(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var b, d, s, t, h, i, j, k, e, c, l, f, n, g, o, p int64
	var u, q, r, v int64
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 1000000
	b = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	d = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = t
	if uint64(l2-9223372036854776) < 18437520701672696842 {
		goto a
	}
	if b == 0 {
		goto a
	}
	if 100 <= uint64(l2) {
		goto b
	}
	k = 1
c:
	e = l2 - k
	c = base.I64_div_s(e*1000, b)
	if c < 2 {
		goto a
	}
	if uint64(c) <= 999 {
		goto d
	}
	l = 1000
	f = base.I64_div_u_s(c, l)
	n = c - f*l
	g = base.I64_div_u_s(n, f)
	if uint64(n) < uint64(f) {
		goto a
	}
	o = b * g
	if uint64(o+999) < 1999 {
		goto a
	}
	p = 1000
	u = base.I64_div_s(o, p)
	q = u + b
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = g*p + 1000000
	if d == 0 {
		goto a
	}
	r = d * g
	if uint64(r+999) < 1999 {
		goto a
	}
	v = base.I64_div_s(r, int64(1000))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = v + d
a:
	return
b:
	h = 4096
	i = base.I64_div_u_s(l2, int64(100))
	if uint64(h) <= uint64(i) {
		goto e
	}
	j = i
f:
	k = j
	goto c
e:
	j = h
	goto f
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c * 1000
	return
}
func Fn21841(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, c, C, D, E, F, G, o, H, I, d int32
	var J, K, L, p, N, O, P, Q, g, R, S, e, T, h, i, U int64
	var V, j, q, r, W, k, s, l, f, n, t, u, v, w, x, y int64
	_ = F
	z = m.G0
	b = z - 16
	m.G0 = b
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A&1 != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if J == 0 {
		goto b
	}
	B = m.G0
	c = B - 32
	m.G0 = c
	C = Fn27772(m, 24459136, c+16)
	a = m.M
	if C == 0 {
		goto d
	}
	F = Fn27771(m, c)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = L
	o = G
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	m.G0 = c + 32
	N = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	O = *(*int64)(unsafe.Add(a, uint32(b)))
	if N == O {
		goto f
	}
g:
	d = l0 + 56
	P = *(*int64)(unsafe.Add(a, uint32(b)))
	Q = *(*int64)(unsafe.Add(a, uint32(d)))
	g = P - Q
	if 9223372036853 < g {
		goto h
	}
	if g < -9223372036853 {
		goto i
	}
	R = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	S = int64(*(*int32)(unsafe.Add(a, uint32(d)+8)))
	e = R + g*1000000 - S
c:
	if e < 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	h = T + e
	i = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if h < i {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d))) = V
	j = base.I64_div_s(h, i)
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = h - j*i
	q = 9223372036854775807
	r = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	W = base.I64_div_s(q, j)
	if W < r {
		goto j
	}
	k = r * j
k:
	s = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	l = k + s
	if base.B2i32(s < 0)^base.B2i32(l < k) != 0 {
		goto l
	}
	f = l
m:
	n = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if f < n {
		goto n
	}
	t = n
o:
	if n == 0 {
		goto p
	}
	u = t
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = u
a:
	v = int64(-9223372036854775807 - 1)
	w = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	x = base.I64_extend_i32_u(l1)
	if w <= x|v {
		goto r
	}
	y = w - x
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = y
b:
	m.G0 = b + 16
	return
d:
	K = *(*int64)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	E = base.I32_div_s(D, int32(1000))
	p = K
	o = E
	goto e
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H == I {
		goto a
	}
	goto g
h:
	e = 9223372036854775807
	goto c
i:
	e = int64(-9223372036854775807 - 1)
	goto c
j:
	k = q
	goto k
l:
	f = l>>63 ^ int64(-9223372036854775807-1)
	goto m
n:
	t = f
	goto o
p:
	u = f
	goto q
r:
	y = v
	goto s
}
func Fn21912(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var u, O, k, v, l, w, x int64
	var P, b, n, f, Q, o, y, z, c, g, p, R, A, B, C, D int32
	var S, T, U, V, E, q, i, W, X, Y, Z, r, F, G, d, h int32
	var s, aa, H, I, J, K, ab, ac, L, ad, t, j, ae, af, ag, ah int32
	var N, ai, e int32
	u = 0
	P = m.G0
	b = P - 4128
	m.G0 = b
	n = 26
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int64)(unsafe.Add(a, uint32(f)+32))
	if O != u {
		e = n
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if Q == 0 {
		goto g
	}
	o = b + 16
	y = 0
	z = 16402
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(y)
	if l0 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		goto c
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c)+84)))
	if g == 0 {
		goto i
	}
	p = g << 1
j:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(p+(c+84)))))
	if z == R {
		goto c
	}
	A = p - 2
	if A != 0 {
		p = A
		goto j
	}
	if 14 < uint32(g) {
		goto c
	}
	B = g
k:
	C = 1
	*(*uint16)(unsafe.Add(a, uint32(c+B<<(uint(C)%32))+86)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	D = g + C
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(D)
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(D)
c:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	U = m.T0[T].(func(*base.Module, int32, int64, int32) int32)(m, S, l2, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	E = b + 16
	q = int32(*(*uint16)(unsafe.Add(a, uint32(E)+4)))
	if q == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(E)))
	if i == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if W != 764702 {
		goto d
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(i)+84)))
	if uint32(X) < uint32(q) {
		goto d
	}
	Y = q - 1
	*(*uint16)(unsafe.Add(a, uint32(i)+84)) = uint16(Y)
d:
	switch U {
	case 0:
		goto h
	default:
	case 2:
		goto g
	}
	Fn21514(m, l0, 8701525, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	e = n
a:
	m.G0 = b + 4128
	return e
h:
	N = 0
	w = *(*int64)(unsafe.Add(a, uint32(f)+24))
	if w <= 0 {
		e = N
		goto a
	}
	x = w - l2
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = x
	if 0 < x {
		e = N
		goto a
	}
	Fn21514(m, l0, 8936825, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	e = 18
	goto a
g:
	k = u
l:
	v = l2 - k
	if v <= 4096 {
		goto m
	}
	r = 4096
n:
	F = 0
	G = 16388
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = uint16(F)
	if l0 == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto e
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(d)+84)))
	if h == 0 {
		goto o
	}
	s = h << 1
p:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(s+(d+84)))))
	if G == aa {
		goto e
	}
	H = s - 2
	if H != 0 {
		s = H
		goto p
	}
	if 14 < uint32(h) {
		goto e
	}
	I = h
q:
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(d+I<<(uint(J)%32))+86)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = d
	K = h + J
	*(*uint16)(unsafe.Add(a, uint32(d)+84)) = uint16(K)
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = uint16(K)
e:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+16))
	L = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, b+16, 1, r, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	l = k + base.I64_extend_i32_u(L)
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))))
	if t == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	if j == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if ae != 764702 {
		goto f
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(j)+84)))
	if uint32(af) < uint32(t) {
		goto f
	}
	ag = t - 1
	*(*uint16)(unsafe.Add(a, uint32(j)+84)) = uint16(ag)
f:
	if uint32(r) <= uint32(L-1) {
		goto r
	}
	if l < l2 {
		k = l
		goto l
	}
	goto h
i:
	B = y
	goto k
b:
	return 0
m:
	r = base.I32_wrap_i64(v)
	goto n
o:
	I = F
	goto q
r:
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	Fn21514(m, l0, 8436958, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	e = n
	goto a
}
func Fn21963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) {
	a := m.M
	var f, g, h, c, b, i, j, d, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, e, E, F, G, H int32
	var I, J int32
	f = l1
	g = l2
	h = m.G0
	c = h - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(b)+453)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(b)+452)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = l3
	i = *(*int32)(unsafe.Add(a, uint32(b)+36))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = *(*int32)(unsafe.Add(a, uint32(j)+52))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	l = k & 231
	*(*uint8)(unsafe.Add(a, uint32(l0)+279)) = uint8(l)
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	o = n&65534 | base.B2i32(d != 0)
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(o)
	if l3 <= 0 {
		goto b
	}
	if d != 0 {
		goto b
	}
	if 0 <= l3 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1192)) = 0
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	s = r & -5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(s)
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+52))
	if v == 0 {
		goto e
	}
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+452)))
	if x != 255 {
		goto g
	}
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+453)))
	if A == 255 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+199)))
	C = B | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+199)) = uint8(C)
c:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if D&8 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if e != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, _consts[168]))
	if G <= 0 {
		goto a
	}
j:
	H = int32(*(*int8)(unsafe.Add(a, uint32(b)+452)))
	I = int32(*(*int8)(unsafe.Add(a, uint32(b)+453)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	Fn21522(m, l0, 8951458, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto k
	}
a:
	m.G0 = c + 16
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+1192)) = l3
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	q = p | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(q)
	goto b
e:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if w&1 != 0 {
		goto c
	}
	goto f
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+199)))
	z = y | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+199)) = uint8(z)
	goto h
i:
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if E <= 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[168]))
	if 0 < F {
		goto j
	}
	goto a
k:
	return
}
func Fn22130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, o, d, p, q, r, h, s, b, t, u, i, j, c, v, w int32
	var x, k, y, z, A, l, B, C, D, E, F, G, H, I, J, K int32
	var L, f, g int32
	var n int64
	e = 0
	o = m.G0
	d = o - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	p = *(*int32)(unsafe.Add(a, uint32(l2)+440))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2068)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2065)))
	h = 27
	s = *(*int32)(unsafe.Add(a, _consts[169]))
	b = m.T0[s].(func(*base.Module, int32, int32) int32)(m, 1, 128)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b == 0 {
		f = h
		g = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if r&1 != 0 {
		goto c
	}
	i = 23810916
d:
	if int32(uint32(q&8)>>3) != 0 {
		goto e
	}
	j = 23810916
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p << 15 >> 31 & j
	c = b + 68
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 65536
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = *(*int32)(unsafe.Add(a, _consts[169]))
	k = m.T0[x].(func(*base.Module, int32, int32) int32)(m, 1, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if k == 0 {
		goto g
	}
	l = Fn21369(m, d+12, 25521180, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l != 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = 0
	g = L
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = d + 16
	return f
a:
	return 0
c:
	i = 23810880
	goto d
e:
	j = i
	goto f
g:
	z = *(*int32)(unsafe.Add(a, _consts[171]))
	m.T0[z].(func(*base.Module, int32))(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = h
	g = e
	goto b
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	D = *(*int32)(unsafe.Add(a, _consts[171]))
	m.T0[D].(func(*base.Module, int32))(m, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Fn21339(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	H = *(*int32)(unsafe.Add(a, _consts[171]))
	m.T0[H].(func(*base.Module, int32))(m, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[171]))
	m.T0[J].(func(*base.Module, int32))(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = l
	g = e
	goto b
}
func Fn22361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, C, n, c, o, p, f, g, h, q, r, i, b, e, s, D int32
	var t, E, u, v, F, w, G, j, x, y, k, l, z, H, A, B int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = n << 1
	o = 3
	p = d & o
	f = l1
	g = l3
	h = l4
b:
	q = *(*int32)(unsafe.Add(a, uint32(C+g<<2)))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	i = 0
	if base.B2i32(uint32(d) < 4) == i {
		goto c
	}
	x = r
	y = i
d:
	k = q + y<<1
	l = x
	z = p
e:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(H)
	A = z - 1
	if A != 0 {
		k = k + 2
		l = c + l
		z = A
		goto e
	}
f:
	B = 1
	if 2 <= h {
		f = f + 4
		g = g + B
		h = h - B
		goto b
	}
a:
	return
c:
	b = q
	e = r
	s = i
g:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(D)
	t = c + e
	E = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(b+2))) = uint16(E)
	u = 4
	v = c + t
	F = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	*(*uint16)(unsafe.Add(a, uint32(b+u))) = uint16(F)
	w = c + v
	G = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(G)
	j = s + u
	if d&-4 != j {
		b = b + 8
		e = c + w
		s = j
		goto g
	}
	if p == 0 {
		goto f
	}
	x = n<<(uint(o)%32) + e
	y = j
	goto d
}
func Fn22406(m *base.Module, l0 int32) {
	a := m.M
	var g, w, b, h, x, d, i, j, y, z, e, k, A, l, n, o int32
	var B, p, C, D, f, q, E, r, s, t, F, u, G, H, v, I int32
	var c int64
	g = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if g < x {
		goto b
	}
c:
	m.G0 = b + 32
	return
b:
	d = l0 + 248
	i = g
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(j)+24))
	z = *(*int32)(unsafe.Add(a, uint32(j)+20))
	e = z << 2
	k = e + (b + 16)
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if A == 0 {
		goto e
	}
f:
	f = y << 2
	q = b + f
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if E == 0 {
		goto g
	}
h:
	v = i + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if v < I {
		d = d + 4
		i = v
		goto d
	}
	goto c
e:
	l = e + (l0 + 88)
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto i
	}
	p = n
j:
	C = *(*int32)(unsafe.Add(a, uint32(e+(h+84))))
	Fn22402(m, l0, p, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto f
i:
	o = Fn22476(m, l0)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		*(*int32)(unsafe.Add(a, uint32(l))) = o
		p = o
		goto j
	}
a:
	return
g:
	r = f + (l0 + 104)
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == 0 {
		goto k
	}
	u = s
l:
	G = *(*int32)(unsafe.Add(a, uint32(f+(h+100))))
	Fn22402(m, l0, u, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	goto h
k:
	t = Fn22476(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = t
	u = t
	goto l
}
func Fn22424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, H, I, c, n, o, p, q, r, s, f, g, h, i, t, u int32
	var v, w, x, y, b, z, j, d, A, B, k, C, D, E, J, F int32
	var l, K, G, L, N, O int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = e - H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	c = l5 - 1
	if c == 0 {
	} else {
		n = c & 3
		if n != 0 {
			o = l2
			p = c
			q = l4
			r = n
			s = e
			for {
				f = q + 4
				g = 1
				h = o + g
				i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
				*(*int32)(unsafe.Add(a, uint32(f))) = i - s
				t = p - g
				u = r - g
				if u != 0 {
					o = h
					p = t
					q = f
					r = u
					s = i
					continue
				}
				break
				break
			}
			v = h
			w = t
			x = f
			y = i
		} else {
			v = l2
			w = c
			x = l4
			y = e
		}
		if uint32(l5-2) < 3 {
		} else {
			b = x + 16
			z = y
			j = 0
			for {
				d = v + j
				A = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
				*(*int32)(unsafe.Add(a, uint32(b-12))) = A - z
				B = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
				*(*int32)(unsafe.Add(a, uint32(b-8))) = B - A
				k = 4
				C = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
				*(*int32)(unsafe.Add(a, uint32(b-k))) = C - B
				D = int32(*(*uint8)(unsafe.Add(a, uint32(d+k))))
				*(*int32)(unsafe.Add(a, uint32(b))) = D - C
				E = j + k
				if w != E {
					b = b + 16
					z = D
					j = E
					continue
				}
				break
				break
			}
		}
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if J == 0 {
	} else {
		F = I + l1<<2
		l = F + 52
		K = *(*int32)(unsafe.Add(a, uint32(l)))
		G = K - 1
		*(*int32)(unsafe.Add(a, uint32(l))) = G
		if G != 0 {
		} else {
			L = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			N = *(*int32)(unsafe.Add(a, uint32(l0)+264))
			O = base.I32_div_u_s(L, N)
			*(*int32)(unsafe.Add(a, uint32(l))) = O
			*(*int32)(unsafe.Add(a, uint32(F+12))) = 15033
		}
	}
	return
}
func Fn22429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, k, l, G, f, n, o, g, p, q, r, s, t, u, v, b int32
	var c, d, w, x, y, e, z, A, B, C, h, D, H, E, i, I int32
	var F, J, K, L int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	l = j - k
	*(*int32)(unsafe.Add(a, uint32(l4))) = l
	G = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	f = l5 - 1
	if f == 0 {
	} else {
		if f&1 != 0 {
			n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
			o = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
			g = 1
			*(*int32)(unsafe.Add(a, uint32(l4)+4)) = n - (o + l>>(uint(g)%32))
			p = l2 + g
			q = l3 + g
			r = l4 + 4
			s = o
			t = l5 - 2
			u = n
		} else {
			p = l2
			q = l3
			r = l4
			s = k
			t = f
			u = j
		}
		if l5 == 2 {
		} else {
			v = 2
			b = p + v
			c = q + v
			d = r + 8
			w = s
			x = t
			y = u
			for {
				e = 1
				z = int32(*(*uint8)(unsafe.Add(a, uint32(b-e))))
				A = int32(*(*uint8)(unsafe.Add(a, uint32(c-e))))
				*(*int32)(unsafe.Add(a, uint32(d-4))) = z - ((y-w)>>(uint(e)%32) + A)
				B = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
				C = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
				*(*int32)(unsafe.Add(a, uint32(d))) = B - ((z-A)>>(uint(e)%32) + C)
				h = 2
				D = x - h
				if D != 0 {
					b = b + h
					c = c + h
					d = d + 8
					w = C
					x = D
					y = B
					continue
				}
				break
				break
			}
		}
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if H == 0 {
	} else {
		E = G + l1<<2
		i = E + 52
		I = *(*int32)(unsafe.Add(a, uint32(i)))
		F = I - 1
		*(*int32)(unsafe.Add(a, uint32(i))) = F
		if F != 0 {
		} else {
			J = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			K = *(*int32)(unsafe.Add(a, uint32(l0)+264))
			L = base.I32_div_u_s(J, K)
			*(*int32)(unsafe.Add(a, uint32(i))) = L
			*(*int32)(unsafe.Add(a, uint32(E+12))) = 15033
		}
	}
	return
}
func Fn22440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, k, l, H, e, n, o, f, p, q, r, s, t, u, v, b int32
	var c, d, w, x, y, g, h, z, A, B, C, D, E, I, F, i int32
	var J, G, K, L, N int32
	j = int32(*(*int16)(unsafe.Add(a, uint32(l2))))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l3))))
	l = j - k
	*(*int32)(unsafe.Add(a, uint32(l4))) = l
	H = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	e = l5 - 1
	if e == 0 {
	} else {
		if e&1 != 0 {
			n = int32(*(*int16)(unsafe.Add(a, uint32(l2)+2)))
			o = int32(*(*int16)(unsafe.Add(a, uint32(l3)+2)))
			*(*int32)(unsafe.Add(a, uint32(l4)+4)) = n - (o + l>>1)
			f = 2
			p = l2 + f
			q = l3 + f
			r = l4 + 4
			s = o
			t = l5 - f
			u = n
		} else {
			p = l2
			q = l3
			r = l4
			s = k
			t = e
			u = j
		}
		if l5 == 2 {
		} else {
			v = 4
			b = p + v
			c = q + v
			d = r + 8
			w = s
			x = t
			y = u
			for {
				g = 4
				h = 2
				z = int32(*(*int16)(unsafe.Add(a, uint32(b-h))))
				A = 1
				B = int32(*(*int16)(unsafe.Add(a, uint32(c-h))))
				*(*int32)(unsafe.Add(a, uint32(d-g))) = z - ((y-w)>>(uint(A)%32) + B)
				C = int32(*(*int16)(unsafe.Add(a, uint32(b))))
				D = int32(*(*int16)(unsafe.Add(a, uint32(c))))
				*(*int32)(unsafe.Add(a, uint32(d))) = C - ((z-B)>>(uint(A)%32) + D)
				E = x - h
				if E != 0 {
					b = b + g
					c = c + g
					d = d + 8
					w = D
					x = E
					y = C
					continue
				}
				break
				break
			}
		}
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if I == 0 {
	} else {
		F = H + l1<<2
		i = F + 52
		J = *(*int32)(unsafe.Add(a, uint32(i)))
		G = J - 1
		*(*int32)(unsafe.Add(a, uint32(i))) = G
		if G != 0 {
		} else {
			K = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			L = *(*int32)(unsafe.Add(a, uint32(l0)+264))
			N = base.I32_div_u_s(K, L)
			*(*int32)(unsafe.Add(a, uint32(i))) = N
			*(*int32)(unsafe.Add(a, uint32(F+12))) = 15044
		}
	}
	return
}
func Fn22450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, k, l, H, e, n, o, f, p, q, r, s, t, u, v, b int32
	var c, d, w, x, y, g, h, z, A, B, C, D, E, I, F, i int32
	var J, G, K, L, N int32
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	l = j - k
	*(*int32)(unsafe.Add(a, uint32(l4))) = l
	H = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	e = l5 - 1
	if e == 0 {
	} else {
		if e&1 != 0 {
			n = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+2)))
			o = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+2)))
			*(*int32)(unsafe.Add(a, uint32(l4)+4)) = n - (o + l>>1)
			f = 2
			p = l2 + f
			q = l3 + f
			r = l4 + 4
			s = o
			t = l5 - f
			u = n
		} else {
			p = l2
			q = l3
			r = l4
			s = k
			t = e
			u = j
		}
		if l5 == 2 {
		} else {
			v = 4
			b = p + v
			c = q + v
			d = r + 8
			w = s
			x = t
			y = u
			for {
				g = 4
				h = 2
				z = int32(*(*uint16)(unsafe.Add(a, uint32(b-h))))
				A = 1
				B = int32(*(*uint16)(unsafe.Add(a, uint32(c-h))))
				*(*int32)(unsafe.Add(a, uint32(d-g))) = z - ((y-w)>>(uint(A)%32) + B)
				C = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
				D = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
				*(*int32)(unsafe.Add(a, uint32(d))) = C - ((z-B)>>(uint(A)%32) + D)
				E = x - h
				if E != 0 {
					b = b + g
					c = c + g
					d = d + 8
					w = D
					x = E
					y = C
					continue
				}
				break
				break
			}
		}
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if I == 0 {
	} else {
		F = H + l1<<2
		i = F + 52
		J = *(*int32)(unsafe.Add(a, uint32(i)))
		G = J - 1
		*(*int32)(unsafe.Add(a, uint32(i))) = G
		if G != 0 {
		} else {
			K = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			L = *(*int32)(unsafe.Add(a, uint32(l0)+264))
			N = base.I32_div_u_s(K, L)
			*(*int32)(unsafe.Add(a, uint32(i))) = N
			*(*int32)(unsafe.Add(a, uint32(F+12))) = 15055
		}
	}
	return
}
func Fn22481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, t, u, b, c, i, j, A, k, l, n, B, d, v, w, e int32
	var f, o, p, C, q, r, s, D, g, x, y, z int32
	h = 0
	if h < l2 {
		t = 32
		if t <= l2 {
			u = t
		} else {
			u = l2
		}
		b = l4
		c = h
		i = l1
		j = h
		for {
			A = *(*int32)(unsafe.Add(a, uint32(i)))
			k = int32(*(*int16)(unsafe.Add(a, uint32(l0+A<<1))))
			if k == 0 {
				d = c
			} else {
				l = k >> 31
				n = int32(uint32(k^l-l) >> (uint(l3) % 32))
				if n == 0 {
					d = c
				} else {
					*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(n)
					B = n ^ l
					*(*uint16)(unsafe.Add(a, uint32(b+128))) = uint16(B)
					d = int32(int64(c) | int64(int32(1)<<(uint(j)%32)))
				}
			}
			v = j + 1
			if u != v {
				b = b + 2
				c = d
				i = i + 4
				j = v
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(a, uint32(l5))) = d
		w = 0
		if 33 <= l2 {
			e = l4 + 192
			f = w
			o = l1 + 128
			p = 0
			for {
				C = *(*int32)(unsafe.Add(a, uint32(o)))
				q = int32(*(*int16)(unsafe.Add(a, uint32(l0+C<<1))))
				if q == 0 {
					g = f
				} else {
					r = q >> 31
					s = int32(uint32(q^r-r) >> (uint(l3) % 32))
					if s == 0 {
						g = f
					} else {
						D = s ^ r
						*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(D)
						*(*uint16)(unsafe.Add(a, uint32(e-128))) = uint16(s)
						g = int32(int64(f) | int64(int32(1)<<(uint(p)%32)))
					}
				}
				x = p + 1
				if l2-32 != x {
					e = e + 2
					f = g
					o = o + 4
					p = x
					continue
				}
				break
				break
			}
			y = g
		} else {
			y = w
		}
		*(*int32)(unsafe.Add(a, uint32(l5)+4)) = y
		return
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = z
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = z
	return
}
func Fn22607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var y, z, e, p, q, b, f, A, B, r, c, s, t, u, v, w int32
	var d, g, h, i, C, j, D, k, n, E, F, o, G, H, l, I int32
	var J, x int32
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = (y + z) & 65535
	e = l5 - 1
	if e == 0 {
	} else {
		p = e & 3
		if p != 0 {
			q = e
			b = 0
			for {
				f = 4
				A = *(*int32)(unsafe.Add(a, uint32(l2+b+f)))
				B = *(*int32)(unsafe.Add(a, uint32(l3+b+f)))
				*(*int32)(unsafe.Add(a, uint32(l4+b+f))) = (A + B) & 65535
				r = q - 1
				c = b + f
				if p<<2 != c {
					q = r
					b = c
					continue
				}
				break
				break
			}
			s = r
			t = l2 + c
			u = l3 + c
			v = l4 + c
		} else {
			s = e
			t = l2
			u = l3
			v = l4
		}
		if uint32(l5-2) < 3 {
		} else {
			w = s
			d = 0
			for {
				g = v + d
				h = 4
				i = t + d
				C = *(*int32)(unsafe.Add(a, uint32(i+h)))
				j = u + d
				D = *(*int32)(unsafe.Add(a, uint32(j+h)))
				k = 65535
				*(*int32)(unsafe.Add(a, uint32(g+h))) = (C + D) & k
				n = 8
				E = *(*int32)(unsafe.Add(a, uint32(i+n)))
				F = *(*int32)(unsafe.Add(a, uint32(j+n)))
				*(*int32)(unsafe.Add(a, uint32(g+n))) = (E + F) & k
				o = 12
				G = *(*int32)(unsafe.Add(a, uint32(i+o)))
				H = *(*int32)(unsafe.Add(a, uint32(j+o)))
				*(*int32)(unsafe.Add(a, uint32(g+o))) = (G + H) & k
				l = 16
				I = *(*int32)(unsafe.Add(a, uint32(i+l)))
				J = *(*int32)(unsafe.Add(a, uint32(j+l)))
				*(*int32)(unsafe.Add(a, uint32(g+l))) = (I + J) & k
				x = w - h
				if x != 0 {
					w = x
					d = d + l
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn23138(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, c, q, j, r, s, t, k, b, u, g, d, h, f, v, l int32
	var w, x, y, z, n, A, i, B, o, C, D, E, F, G, H, I int32
	var e int64
	_, _, _, _ = u, D, F, H
	p = m.G0
	c = p - 400
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < q {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if j == 0 {
		goto e
	}
	if l3 != 0 {
		goto c
	}
	if 4294967294 < uint64(l1+2147483647) {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[172]))))
	if s&1 == 0 {
		goto c
	}
	Fn23130(m, l0, base.I32_wrap_i64(l1), base.I32_wrap_i64(int64(uint64(l1)>>63)), l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = c + 400
	return l2
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	Fn26696(m, l2)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto b
	}
a:
	return 0
c:
	k = 8
	b = c + k
	*(*int32)(unsafe.Add(a, uint32(b))) = 23897712
	u = Fn23272(m, c+12)
	a = m.M
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+148)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c + 160
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b))) = 23913396
	d = c + 296
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(h)
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = e
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(d))) = 23910404
	f = c + 360
	v = 17
	*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(v)
	l = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(f))) = 23905156
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 9357320
	Fn23613(m, d, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Fn23654(m, x+752, b, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l3 == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < z {
		goto d
	}
	n = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = Fn23308(m, c+376, l3, l4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if n < 0 {
		goto f
	}
	o = n >> 5
g:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	Fn23299(m, b, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn23309(m, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = 24309368
	F = Fn23295(m, b, c+376, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn23827(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
f:
	o = A
	goto g
}
func Fn23581(m *base.Module, l0 int32) {
	a := m.M
	var l, n, D, o, p, E, q, r, e, s, F, t, f, g, u int64
	var h, b, i, c, v, w, x, j, y, z, A, B, k, C, d int32
	l = 0
	h = 0
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if b == h {
		goto a
	}
	if base.I32_extend16_s(b) <= 0 {
		goto a
	}
	i = base.I32_extend16_s(b)
	if b != 1 {
		goto b
	}
	s = l
	y = h
c:
	z = l0 + 4 + y<<2
	F = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	t = F*10 + s
	*(*int32)(unsafe.Add(a, uint32(z))) = base.I32_wrap_i64(t) & 268435455
	f = int64(uint64(t) >> 28)
d:
	if f == 0 {
		goto a
	}
	if uint32(b) <= 127 {
		goto e
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	n = l
	c = l0 + 8
	v = h
g:
	w = c - 4
	D = int64(*(*uint32)(unsafe.Add(a, uint32(w))))
	o = 10
	p = D*o + n
	x = 268435455
	*(*int32)(unsafe.Add(a, uint32(w))) = base.I32_wrap_i64(p) & x
	E = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	q = 28
	r = E*o + int64(uint64(p)>>(uint(q)%64))
	*(*int32)(unsafe.Add(a, uint32(c))) = base.I32_wrap_i64(r) & x
	e = int64(uint64(r) >> (uint(q) % 64))
	j = v + 2
	if i&32766 != j {
		n = e
		c = c + 8
		v = j
		goto g
	}
	if b&1 == 0 {
		f = e
		goto d
	}
	s = e
	y = j
	goto c
e:
	A = 128
	if uint32(b) <= uint32(A) {
		goto h
	}
	B = b
i:
	g = f
	k = i<<2 + l0 + 4
	C = i
j:
	*(*int32)(unsafe.Add(a, uint32(k))) = base.I32_wrap_i64(g) & 268435455
	d = C + 1
	u = int64(uint64(g) >> 28)
	if u == 0 {
		goto k
	}
	if d != B {
		g = u
		k = k + 4
		C = d
		goto j
	}
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(d)
	goto f
h:
	B = A
	goto i
k:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(d)
	return
}
func Fn23686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, c, P, Q, R, S, T, U, V, W, k, v, X, w, l, x int32
	var y, Y, z, Z, aa, A, B, d, ab, ac, ad, ae, af, e, ag, C int32
	var f, D, n, ah, ai, h, aj, E, o, ak, al, g, i, F, p, G int32
	var am, H, an, ao, I, ap, aq, ar, as, at, au, av, j, q, aw, ax int32
	var ay, az, r, s, aA, J, t, K, L, aB, N, aC, aD, O, u int32
	var aE int64
	b = m.G0
	c = b + -64
	m.G0 = c
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+40))
	m.T0[Q].(func(*base.Module, int32, int32, int32))(m, b+-16, l2, l4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < S {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(c)+56))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if V+W <= U {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8
a:
	m.G0 = c - -64
	return
b:
	return
e:
	k = b + -16
	v = 0
	X = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if X <= v {
		B = v
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if w != 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+0)))
	A = aa
h:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = A
	B = 1
f:
	if B == 0 {
		goto a
	}
	d = 1
i:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	m.T0[ac].(func(*base.Module, int32, int32, int32))(m, b+-40, l2, l4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ae {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if af != 1 {
		goto j
	}
	e = b + -40
	ag = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ag <= 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if C != 0 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = 0
	o = *(*int32)(unsafe.Add(a, uint32(aj+E)))
	if E <= o {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	g = h
	i = al + o&2147483647
c:
	*(*int32)(unsafe.Add(a, uint32(b+-44))) = i
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if F != 0 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(an+0)))
	I = ao
o:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = I
k:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+-48, l4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(at+au<<2))) = ar
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = b + -56
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	if q == 0 {
		goto p
	}
	aw = Fn28022(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aw
q:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aE
	Fn25431(m, av, c, ax, l4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = az + 1
	r = b + -16
	s = 0
	if d < s {
		u = s
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if aA <= d {
		u = s
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if J != 0 {
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+d<<2)))
	O = aD
s:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = O
	u = 1
d:
	if u != 0 {
		d = d + 1
		goto i
	}
	goto a
g:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(w+0))))
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if y <= l {
		goto t
	}
	z = l
u:
	A = z | 1610612736
	goto h
t:
	Y = *(*int32)(unsafe.Add(a, uint32(x)+28))
	z = Y + (l - y)
	goto u
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	goto a
l:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	D = *(*int32)(unsafe.Add(a, uint32(f)+20))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(C+0))))
	if !(n < D) {
		ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
		g = f
		i = ai + n - D
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = f
	i = ah + n
	goto c
m:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g = h
	i = ak + o
	goto c
n:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(F+0))))
	G = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if G <= p {
		goto v
	}
	H = p
w:
	I = H | 1610612736
	goto o
v:
	am = *(*int32)(unsafe.Add(a, uint32(g)+28))
	H = am + (p - G)
	goto w
p:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	goto q
r:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(J+d<<1))))
	K = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+32))
	if L <= t {
		goto x
	}
	N = t
y:
	O = N | 1610612736
	goto s
x:
	aB = *(*int32)(unsafe.Add(a, uint32(K)+28))
	N = aB + (t - L)
	goto y
}
func Fn23744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, v, f, w, x, y, z, A, B int32
	var i, j, C, D, E, F, G, H, I, J, K, L, N, O, P, k int32
	var c, d, g, Q, R, S, T, U, e, h, l, V, W, X, Y, Z int32
	var aa int32
	var n int64
	_, _ = X, Z
	o = m.G0
	b = o - 128
	m.G0 = b
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch p - 100 {
	case 0:
		goto j
	default:
	case 3:
		goto k
	case 12:
		goto l
	}
b:
	v = Fn24732(m, l1, l4)
	a = m.M
	f = v
c:
	w = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < w {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x+f<<6)+4)))
	if y&1 == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+44))
	m.T0[A].(func(*base.Module, int32, int32, int32))(m, b+96, l2, l4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if C == i {
		goto f
	}
	D = Fn23745(m, l0, b+96, j, b+72, l2, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = Fn28015(m, F, 8597890)
	a = m.M
	if G == 0 {
		goto f
	}
	H = Fn23745(m, l0, b+96, 8597890, b+72, l2, l4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto g
	}
f:
	J = Fn23745(m, l0, b+96, 9006627, b+72, l2, l4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto d
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+16))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+124, l4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	k = 8
	c = b + k
	d = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	g = *(*int32)(unsafe.Add(a, uint32(b+120)))
	if g == 0 {
		goto m
	}
	if d < -1 {
		goto e
	}
	if 0&base.B2i32(d == -1) != 0 {
		goto e
	}
	if d == -1 {
		goto n
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(g+d<<1))))
	if R != 0 {
		goto e
	}
	e = d
	h = 8
h:
	if e <= 1023 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	l = h | -32
p:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 1
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = Fn26722(m, W+f<<6, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn26714(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	m.G0 = b + 128
	return
l:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if s != 101 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if t != 114 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if u != 0 {
		goto b
	}
	f = 9
	goto c
k:
	r = Fn28015(m, l1+1, 8615684)
	a = m.M
	if r != 0 {
		goto b
	}
	f = 10
	goto c
j:
	q = Fn28015(m, l1+1, 8700705)
	a = m.M
	if q != 0 {
		goto b
	}
	f = 8
	goto c
a:
	return
m:
	Q = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(Q)
	goto i
n:
	if d != -1 {
		e = d
		h = 8
		goto h
	}
	T = Fn26959(m, g)
	a = m.M
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	e = T
	h = U
	goto h
e:
	S = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(S)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto i
o:
	l = h&31 | e<<5
	goto p
}
func Fn23905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, f, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, g, x, y, z, A, B, C, e, D, c, E int32
	var d, F, G, H, I, J int64
	h = m.G0
	b = h - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.T0[j].(func(*base.Module, int32, int32, int32, int32))(m, f, l1, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < l {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+188)) = l2 + 212
b:
	m.G0 = b + 48
	return
a:
	return
f:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if v == 0 {
		goto g
	}
	B = Fn23899(m, l2+96, l1, l0+4, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = 0 - B
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+200)) = l0
	*(*int32)(unsafe.Add(a, uint32(l2)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(l2)+188)) = l2 + 192
	D = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = D + e
	c = b + 8
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(E)
	F = *(*int64)(unsafe.Add(a, uint32(b)+37))
	*(*int64)(unsafe.Add(a, uint32(l2)+125)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+120)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+104)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+96)) = J
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto f
	}
	goto e
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if w != 1 {
		goto h
	}
	g = l2 + 96
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if x == 3 {
		y = int32(*(*int16)(unsafe.Add(a, uint32(g)+12)))
		z = int32(*(*int8)(unsafe.Add(a, uint32(l0)+8)))
		*(*int32)(unsafe.Add(a, uint32(l1)+40)) = 0 - (y - z)
		e = 0
		goto c
	}
h:
	Fn23900(m, l2+96, l1, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = 0
	goto c
}
func Fn23910(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v int32
	_, _, _, _, _, _, _, _, _ = d, f, h, j, l, o, q, s, u
	c = m.G0
	b = c - 48
	m.G0 = b
	switch l0 {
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
	case 8:
		goto k
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 48
	return
c:
	u = Fn26695(m, l1, 23915656, 0, -1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23915656
	goto a
k:
	s = Fn26695(m, l1, 23915918, 0, -1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 23915918
	goto a
j:
	q = Fn26695(m, l1, 23915890, 0, -1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 23915890
	goto a
i:
	o = Fn26695(m, l1, 23915834, 0, -1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 23915834
	goto a
h:
	l = Fn26695(m, l1, 23915800, 0, -1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 23915800
	goto a
g:
	j = Fn26695(m, l1, 23915754, 0, -1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 23915754
	goto a
f:
	h = Fn26695(m, l1, 23915722, 0, -1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23915722
	goto a
e:
	f = Fn26695(m, l1, 23915700, 0, -1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23915700
	goto a
d:
	d = Fn26695(m, l1, 23915676, 0, -1)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23915676
		goto a
	}
b:
	return
}
func Fn24031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, w, b, i, x, n, j, y, z, A, o, B, C, p, D, E int32
	var F, G, c, H, k, I, g, q, r, J, K, L, N, O, P, Q int32
	var R, S, T, U, s, V, W, t, X, Y, Z, aa, d, ab, l, ac int32
	var h, u, v, ad, ae, af, ag, ah, e int32
	_, _, _, _ = K, N, ae, ag
	f = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	i = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if x != i {
		j = i
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	if n&64 != 0 {
		j = i
		goto c
	}
	j = int32(uint32(n&128) >> 7)
c:
	if j == 0 {
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+140)))
	if P&1 == 0 {
		e = f
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Q == 0 {
		e = f
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = Fn24032(m, R, l2+72)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		e = f
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	t = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, l1, l2, l3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if U == Y {
		e = t
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	d = b + 12
	ab = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
	l = *(*int32)(unsafe.Add(a, uint32(b+76)))
	if l == 0 {
		goto e
	}
	h = Fn26959(m, l)
	a = m.M
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if h <= 1023 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	v = u | -32
g:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h + 1
h:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	ae = Fn26722(m, l2+136, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = Fn26714(m, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	e = t
a:
	m.G0 = b + 80
	return e
d:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+76)))
	if y&1 == 0 {
		e = f
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z == 0 {
		e = f
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	p = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, l1, l2, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if A == E {
		e = p
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	c = b + 12
	H = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	k = *(*int32)(unsafe.Add(a, uint32(b+76)))
	if k == 0 {
		goto i
	}
	g = Fn26959(m, k)
	a = m.M
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if g <= 1023 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	r = q | -32
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g + 1
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	K = Fn26722(m, l2+72, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = Fn26714(m, c)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		e = p
		goto a
	}
b:
	return 0
i:
	I = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(I)
	goto l
j:
	r = q&31 | g<<5
	goto k
e:
	ac = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ac)
	goto h
f:
	v = u&31 | h<<5
	goto g
}
func Fn24171(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var K, L, t, u, v, h, i, j, w, N, k, b, c, l, O, P int32
	var Q, R, n, o, S, T, U, V, x, y, z, A, p, B, f, C int32
	var D, W, X, e int32
	var d, g, E, q, r, F, G, H, I, J, s, Y, Z, aa int64
	_ = N
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if K != 0 {
		goto d
	}
	if l1 < 0 {
		goto e
	}
	d = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if 0 < u {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	e = X
a:
	return e
d:
	L = Fn24172(m, l0, base.F64_convert_i64_s(l1))
	a = m.M
	return L
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if t != 0 {
		e = t
		goto a
	}
	d = 0 - l1
	goto f
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	h = 0
	i = u
h:
	j = int32(uint32(h+i) >> 1)
	w = *(*int32)(unsafe.Add(a, uint32(v+j<<2)))
	g = *(*int64)(unsafe.Add(a, uint32(w)))
	if g == d {
		e = w
		goto a
	}
	N = base.B2i32(d < g)
	if d < g {
		goto i
	}
	k = j + 1
j:
	if d < g {
		goto k
	}
	b = i
l:
	if k < b {
		h = k
		i = b
		goto h
	}
	if b == 0 {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(v+b<<2-4)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if l != 0 {
		goto n
	}
o:
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if o == n {
		f = n
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+56))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if U == 0 {
		f = n
		goto b
	}
p:
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	if y == x {
		goto q
	}
	E = base.I64_extend_i32_u(y)
	if z&1 != 0 {
		goto r
	}
	q = 1
s:
	A = int32(uint32(z) >> 1)
	if A != 0 {
		goto t
	}
	J = q
u:
	s = J
v:
	Y = base.I64_rem_s(d, s)
	if Y != 0 {
		f = x
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(c)))
	aa = base.I64_rem_s(Z, s)
	f = base.B2i32(aa != 0)
b:
	if f == 0 {
		e = c
		goto a
	}
	if b == 1 {
		goto w
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if D == C {
		e = C
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(D+b<<2-8)))
	return W
i:
	k = h
	goto j
k:
	b = j
	goto l
m:
	return 0
n:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+56))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if Q != 0 {
		goto p
	}
	goto o
c:
	return 0
q:
	s = 0
	goto v
r:
	q = E
	goto s
t:
	p = A
	r = E
	F = q
x:
	G = r * r
	if p&1 != 0 {
		goto y
	}
	H = 1
z:
	I = H * F
	B = int32(uint32(p)>>1) & 32767
	if B != 0 {
		p = B
		r = G
		F = I
		goto x
	}
	J = I
	goto u
y:
	H = G
	goto z
w:
	return 0
}
func Fn24187(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, c, s, t, u, v, w, x, y, z, A, f, B, i, C, D int32
	var E, F, g, G, H, d, I, J, K, L, N, h, O, j, k, P int32
	var Q, R, S int32
	var b, l, e, n float64
	var o, p, q int64
	_, _, _ = K, P, R
	r = m.G0
	c = r + -64
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < s {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+36))
	b = m.T0[u].(func(*base.Module, int32, float64) float64)(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if base.F64_eq(base.F64_abs(b), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if base.F64_eq(base.F64_floor(b), b) != 0 {
		goto f
	}
	if f == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn24173(m, f, b, l2, E+l3, l4, l5)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	return
a:
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = Fn24174(m, w, math.Float64frombits(uint64(0x7ff0000000000000)))
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn24284(m, x, b, l2, z+l3, l4, l5)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto b
	}
	G = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	H = m.G0
	d = H - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(d))) = 23897620
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+32))
	K = m.T0[J].(func(*base.Module, int32, float64, int32, int32) int32)(m, g, b, c, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.G0 = d + 16
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = 0
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if j < h {
		goto g
	}
	k = j >> 5
h:
	P = Fn26751(m, l2, N+l3, h, c, h, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn26714(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
f:
	if f == 0 {
		goto c
	}
	B = Fn25785(m, b)
	a = m.M
	if B != 0 {
		goto i
	}
	l = float64(-1.8014398509481984e+16)
	if base.F64_lt(b, l) != 0 {
		e = l
		goto d
	}
	if base.F64_gt(b, float64(1.8014398509481984e+16)) == 0 {
		e = b
		goto d
	}
	e = float64(1.8014398509481984e+16)
d:
	i = base.F64_lt(e, float64(0))
	if i != 0 {
		goto j
	}
	n = e
k:
	o = base.I64_trunc_sat_f64_s(base.F64_floor(n))
	if i != 0 {
		goto l
	}
	p = o
m:
	q = p
n:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn24170(m, f, q, l2, C+l3, l4, l5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
i:
	q = 0
	goto n
j:
	n = base.F64_neg(e)
	goto k
l:
	p = 0 - o
	goto m
g:
	k = O
	goto h
}
func Fn24748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, as, at, C, au, D, v, E, f, w, F, G, H, o, av, x int32
	var I, aw, J, ax, b, K, p, L, N, ay, O, az, c, aA, P, aB int32
	var aC, aD, i, j, Q, R, d, q, S, T, U, aE, V, aF, aG, y int32
	var W, X, Y, aH, Z, aI, aJ, r, g, aK, aa, aL, aM, aN, k, l int32
	var ab, ac, e, s, ad, ae, af, aO, ag, aP, aQ, z, ah, ai, aj, aR int32
	var ak, aS, aT, t, h, al, aU, aV, am, an, ao, ap, A, aW, aq, B int32
	var ar, u int32
	n = 0
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = as - at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if D < n {
		goto m
	}
	v = D >> 5
n:
	if C < v {
		goto o
	}
	E = v
p:
	if E <= 0 {
		u = n
		goto g
	}
	f = n
	w = n
q:
	F = 65535
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = f + G
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(o)+8))
	x = int32(*(*int16)(unsafe.Add(a, uint32(o)+4)))
	if x < 0 {
		goto r
	}
	I = x >> 5
s:
	if uint32(H) < uint32(I) {
		goto t
	}
	b = F
u:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	L = p >> 5
	if p < 0 {
		goto v
	}
	N = L
w:
	if uint32(f) < uint32(N) {
		goto x
	}
	c = F
y:
	if l2 == 0 {
		goto h
	}
	if c == b {
		goto h
	}
	if uint32(b) <= 55295 {
		goto z
	}
	if uint32(b) <= 65535 {
		goto A
	}
	if 1114111 < uint32(b) {
		i = 3596
		goto c
	}
	if 919551 < uint32(b) {
		i = 13540
		goto c
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[173]))))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+aC<<1)+uint32(_consts[174]))))
	i = b&31 + aD<<2
c:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[174]))))
	if j&8 == 0 {
		goto B
	}
	Q = int32(uint32(j)>>3) & 8190
	R = int32(*(*int16)(unsafe.Add(a, uint32(Q)+uint32(_consts[175]))))
	if 0 <= R {
		goto i
	}
	if b == 73 {
		goto C
	}
	if b != 304 {
		goto i
	}
	g = 105
a:
	if uint32(c) <= 55295 {
		goto D
	}
	if uint32(c) <= 65535 {
		goto E
	}
	if 1114111 < uint32(c) {
		k = 3596
		goto d
	}
	if 919551 < uint32(c) {
		k = 13540
		goto d
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[173]))))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+aM<<1)+uint32(_consts[174]))))
	k = c&31 + aN<<2
d:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[174]))))
	if l&8 == 0 {
		goto F
	}
	ab = int32(uint32(l)>>3) & 8190
	ac = int32(*(*int16)(unsafe.Add(a, uint32(ab)+uint32(_consts[175]))))
	if 0 <= ac {
		goto j
	}
	if c == 73 {
		goto G
	}
	if c != 304 {
		goto j
	}
	h = 105
b:
	if g != h {
		u = f
		goto g
	}
	al = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = al
	an = aU
	ao = al >> 5
	ap = aV
H:
	A = f + 1
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aq = aW - ap
	if am < 0 {
		goto I
	}
	B = ao
J:
	if aq < B {
		goto K
	}
	ar = B
L:
	if A < ar {
		f = A
		w = w + 2
		goto q
	}
	u = A
g:
	return u
m:
	v = au
	goto n
o:
	E = C
	goto p
r:
	I = av
	goto s
t:
	aw = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if x&2 != 0 {
		goto M
	}
	J = aw
N:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1+J))))
	b = ax
	goto u
M:
	J = o + 6
	goto N
v:
	N = K
	goto w
x:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if p&2 != 0 {
		goto O
	}
	O = ay
P:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(O+w))))
	c = az
	goto y
O:
	O = l1 + 6
	goto P
h:
	if c != b {
		u = f
		goto g
	}
	am = p
	an = K
	ao = L
	ap = G
	goto H
e:
	g = r
	goto a
z:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[174]))))
	i = b&31 + aA<<2
	goto c
A:
	if uint32(b) < 56320 {
		goto Q
	}
	P = 0
R:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+P)+uint32(_consts[174]))))
	i = b&31 + aB<<2
	goto c
Q:
	P = 640
	goto R
B:
	if j&2 == 0 {
		r = b
		goto e
	}
	g = b + base.I32_extend16_s(j)>>7
	goto a
i:
	d = R & 65535
	if d&512 != 0 {
		r = b
		goto e
	}
	q = Q + 24077218
	if d&16 != 0 {
		goto S
	}
	S = 0
T:
	if S == 0 {
		goto U
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d&15)+uint32(_consts[176]))))
	U = 0
	if d&256 == U {
		goto V
	}
	V = q + T<<2
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(V)+2)))
	y = aF<<16 | aG
W:
	if d&1024 != 0 {
		goto X
	}
	W = y
Y:
	g = W + b
	goto a
C:
	g = 305
	goto a
k:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(X)%32))^int64(int32(-1)))&d)+uint32(_consts[176]))))
	if d&256 == 0 {
		goto Z
	}
	Z = q + Y<<2
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+2)))
	r = aI<<16 | aJ
	goto e
aa:
	if d&1 == 0 {
		r = b
		goto e
	}
	X = 0
	goto k
S:
	S = j & 2
	goto T
U:
	if d&2 == 0 {
		goto aa
	}
	X = 1
	goto k
V:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(q+T<<1))))
	y = aE
	goto W
X:
	W = U - y
	goto Y
Z:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(q+Y<<1))))
	g = aH
	goto a
f:
	h = t
	goto b
D:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[174]))))
	k = c&31 + aK<<2
	goto d
E:
	if uint32(c) < 56320 {
		goto ab
	}
	aa = 0
ac:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+aa)+uint32(_consts[174]))))
	k = c&31 + aL<<2
	goto d
ab:
	aa = 640
	goto ac
F:
	if l&2 == 0 {
		t = c
		goto f
	}
	h = c + base.I32_extend16_s(l)>>7
	goto b
j:
	e = ac & 65535
	if e&512 != 0 {
		t = c
		goto f
	}
	s = ab + 24077218
	if e&16 != 0 {
		goto ad
	}
	ad = 0
ae:
	if ad == 0 {
		goto af
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[176]))))
	af = 0
	if e&256 == af {
		goto ag
	}
	ag = s + ae<<2
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+2)))
	z = aP<<16 | aQ
ah:
	if e&1024 != 0 {
		goto ai
	}
	ah = z
aj:
	h = ah + c
	goto b
G:
	h = 305
	goto b
l:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(ai)%32))^int64(int32(-1)))&e)+uint32(_consts[176]))))
	if e&256 == 0 {
		goto ak
	}
	ak = s + aj<<2
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+2)))
	t = aS<<16 | aT
	goto f
al:
	if e&1 == 0 {
		t = c
		goto f
	}
	ai = 0
	goto l
ad:
	ad = l & 2
	goto ae
af:
	if e&2 == 0 {
		goto al
	}
	ai = 1
	goto l
ag:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(s+ae<<1))))
	z = aO
	goto ah
ai:
	ah = af - z
	goto aj
ak:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(s+aj<<1))))
	h = aR
	goto b
I:
	B = an
	goto J
K:
	ar = aq
	goto L
}
func Fn24902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, q, c, r, s, t, d, u, v, k, l, w, x, y, n, o int32
	var h, f, z, i, A, B, j, C, D, b, E, F, G, p, H, I int32
	var J, g int32
	var K, L, N int64
	_, _ = A, I
	e = 0
	q = m.G0
	c = q + -64
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e < r {
		g = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s == 0 {
		goto d
	}
	j = e
e:
	C = Fn24781(m, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = Fn25472(m, 32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(F)
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	G = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	if j != 0 {
		goto g
	}
	p = 0
h:
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(p)
	Fn26445(m, l0, C, b, l3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = b
b:
	m.G0 = c - -64
	return g
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	g = 0
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	I = Fn26714(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = 0
	goto b
d:
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	d = Fn24914(m, l2, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if k < 0 {
		goto j
	}
	l = k >> 5
k:
	if l <= 0 {
		i = e
		goto c
	}
	w = Fn26747(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if n < 0 {
		goto l
	}
	o = n >> 5
m:
	h = o<<1 + 2
	f = Fn25472(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f == 0 {
		goto i
	}
	if h == 0 {
		i = f
		goto c
	}
	base.MemoryCopy(m, f, w, h)
	i = f
c:
	A = Fn26714(m, d)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		j = i
		goto e
	}
a:
	return 0
j:
	l = v
	goto k
l:
	o = y
	goto m
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	p = 1
	goto h
}
func Fn25463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, u, k, b, l, c, v, n, o, d, e, w, x, y, z, p int32
	var q, f, A, r, s, g, h, B, C, D, E, t, i int32
	j = 0
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	if j < u {
		i = j
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 <= k {
		i = 1
		goto b
	}
	if l2 != 0 {
		goto h
	}
	b = l1 + k
i:
	if b <= l1 {
		goto c
	}
	if b <= 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = Fn25472(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	if l < 0 {
		goto d
	}
	n = l + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n < o {
		goto j
	}
	d = o
k:
	if d < b {
		goto l
	}
	e = b
m:
	if e == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, c, w, e)
d:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if x != 0 {
		goto n
	}
o:
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return p
b:
	return i
c:
	if l1 <= 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = Fn25472(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	if q < 0 {
		goto f
	}
	r = q + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r < s {
		goto p
	}
	g = s
q:
	if g < l1 {
		goto r
	}
	h = l1
s:
	if h == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, f, B, h)
f:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if C != 0 {
		goto t
	}
g:
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	return t
h:
	b = l2
	goto i
a:
	return 0
j:
	d = n
	goto k
l:
	e = d
	goto m
n:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn25474(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto o
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	i = 0
	goto b
p:
	g = r
	goto q
r:
	h = g
	goto s
t:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn25474(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn25777(m *base.Module, l0 int32, l1 int32) int32 {
	t := m.M
	var g, h, i, e, j, a, n, b, f, k, l, c, o, d, p, q int32
	var r, s int32
	g = l0
	h = l1
e:
	i = g
	e = 256
f:
	j = int32(*(*uint8)(unsafe.Add(t, uint32(i))))
	a = base.I32_extend8_s(j)
	switch j - 32 {
	case 0, 13:
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto g
	default:
	}
	if j == 95 {
		goto a
	}
g:
	if 4 < uint32((a-9)&255) {
		goto h
	}
a:
	i = i + 1
	e = e + 256
	goto f
i:
	return s
h:
	if a != 0 {
		goto j
	}
	b = e
k:
	f = 256
	k = h
l:
	l = int32(*(*uint8)(unsafe.Add(t, uint32(k))))
	c = base.I32_extend8_s(l)
	switch l - 32 {
	case 0, 13:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto m
	default:
	}
	if l == 95 {
		goto b
	}
m:
	if 4 < uint32((c-9)&255) {
		goto n
	}
b:
	f = f + 256
	k = k + 1
	goto l
j:
	if uint32((a-65)&255) < 26 {
		goto o
	}
	n = a
p:
	b = n&255 + e
	goto k
o:
	n = a | 32
	goto p
n:
	if c != 0 {
		goto q
	}
	d = f
r:
	if (d|b)&255 == 0 {
		goto s
	}
	if d != b {
		goto t
	}
c:
	r = 8
	g = g + b>>(uint(r)%32)
	h = h + d>>(uint(r)%32)
	goto e
q:
	if uint32((c-65)&255) < 26 {
		goto u
	}
	o = c
v:
	d = o&255 + f
	goto r
u:
	o = c | 32
	goto v
d:
	goto i
s:
	s = 0
	goto d
t:
	p = 255
	q = b&p - d&p
	if q != 0 {
		s = q
		goto d
	}
	goto c
	goto c
}
func Fn25840(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, u, b, v, w, k, x, e, y, z, A, B, C, D, E, F int32
	var G, l, f, n, g, h, H, I, J, c, K, L, N, O, o, p int32
	var P, Q, d, R, i, S, T, U, q, V, r, s, W, t int32
	j = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	Fn26561(m, 25708648)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w != 0 {
		goto b
	}
	k = Fn25472(m, 24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	e = Fn26922(m, k, 15819, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z <= 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.T0[B].(func(*base.Module, int32))(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	D = *(*int32)(unsafe.Add(a, _consts[177]))
	Fn27846(m, D)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if E <= 0 {
		goto g
	}
	t = j
h:
	m.G0 = b + 16
	return t
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto b
g:
	Fn26561(m, 25708680)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if 0 < l {
		goto i
	}
j:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+16))
	d = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if S != 0 {
		goto k
	}
	Fn27071(m, i, d, b+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	q = 0
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if V <= q {
		goto l
	}
	r = q
m:
	s = r
n:
	W = *(*int32)(unsafe.Add(a, _consts[178]))
	Fn27846(m, W)
	a = m.M
	t = s
	goto h
i:
	f = l + 1
o:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = f - 2
	h = 0
	if g < h {
		c = h
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if H <= g {
		c = h
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)+12))
	J = *(*int32)(unsafe.Add(a, uint32(I+g<<2)))
	c = J
d:
	if c != 0 {
		goto p
	}
q:
	o = 1
	p = f - o
	if uint32(o) < uint32(p) {
		f = p
		goto o
	}
	goto j
p:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		s = c
		goto n
	}
	goto q
k:
	Fn27072(m, i, d, b+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
l:
	r = d
	goto m
}
func Fn25890(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, n, o, p, q, c, r, s, t int32
	var d, u, e, v, w, x, y, z, A, B, C, D int32
	var E int64
	_, _ = x, z
	f = m.G0
	b = f - 80
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < g {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h == 45472 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
a:
	m.G0 = b + 80
	return
e:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+100)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if k != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if n != 0 {
		goto h
	}
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	c = Fn26382(m, 0, -1, l1+p, q, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < s {
		goto a
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(c)+23)))
	if t&-3 != 0 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+40))
	e = l1 + u
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	v = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	E = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	Fn26716(m, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = Fn26722(m, l0+36, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = Fn26714(m, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+48))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = int32(uint32(D) >> 2)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1 + C
	goto a
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if i == 6 {
		goto e
	}
	goto d
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1 + l
	goto g
h:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1 + o
	goto i
b:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	goto a
}
func Fn26140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aD, b, T, q, aE, r, U, aF, V, aG, i, s, aH, c, aI, W int32
	var t, j, X, Y, u, Z, aa, ab, v, ac, w, x, aJ, aK, y, aL int32
	var z, ad, aM, ae, aN, k, A, aO, d, aP, af, B, l, ag, ah, C int32
	var ai, aj, ak, D, al, E, F, aQ, aR, G, am, n, H, aS, o, aT int32
	var I, J, aU, f, an, K, ao, aV, L, p, N, ap, aq, ar, e, aW int32
	var as, O, aX, g, aY, P, Q, at, au, R, av, S, aw, ax, ay, az int32
	var aA, h, aB, aC, aZ, a0, a1, a2 int32
	_, _, _, _ = aJ, aQ, aZ, a1
	aD = m.G0
	b = aD - 128
	m.G0 = b
	T = 65535
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if r < 0 {
		goto e
	}
	U = r >> 5
f:
	if uint32(q) < uint32(U) {
		goto g
	}
	i = T
h:
	s = q + 1
	aH = m.G0
	c = aH - 16
	m.G0 = c
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	t = base.I32_extend16_s(W)
	if t < 0 {
		goto i
	}
	j = t >> 5
j:
	if s < j {
		goto k
	}
	X = j
l:
	Y = 0
	if Y <= s {
		goto m
	}
	u = Y
n:
	if W&17 == 0 {
		goto o
	}
p:
	w = -2
	x = l0 + 6
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x + u<<1
	aJ = Fn26703(m, b - -64, 0, c+12, w)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aK
	m.G0 = c + 16
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if z < 0 {
		goto q
	}
	ad = z >> 5
r:
	if uint32(y) < uint32(ad) {
		goto s
	}
	k = T
t:
	A = y + 1
	aO = m.G0
	d = aO - 16
	m.G0 = d
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	B = base.I32_extend16_s(af)
	if B < 0 {
		goto u
	}
	l = B >> 5
v:
	if A < l {
		goto w
	}
	ag = l
x:
	ah = 0
	if ah <= A {
		goto y
	}
	C = ah
z:
	if af&17 == 0 {
		goto A
	}
B:
	E = -2
	F = l0 + 6
c:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F + C<<1
	aQ = Fn26703(m, b, 0, d+12, E)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aR
	m.G0 = d + 16
	G = int32(*(*int16)(unsafe.Add(a, uint32(b)+68)))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if am&1 != 0 {
		goto C
	}
	n = b - -64
	H = 0
	aS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G < H {
		goto D
	}
	o = G >> 5
E:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = base.I32_extend16_s(am)
	if I&2 != 0 {
		goto F
	}
	J = aT
G:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if I < 0 {
		goto H
	}
	f = I >> 5
I:
	an = 0
	if an < f {
		goto J
	}
	K = an
K:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if ao&1 != 0 {
		h = 255
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	L = base.I32_extend16_s(ao)
	if L < 0 {
		goto L
	}
	p = L >> 5
M:
	if H < p {
		goto N
	}
	N = p
O:
	ap = p - N
	if o < ap {
		goto P
	}
	aq = ap
Q:
	ar = 0
	if ar <= o {
		goto R
	}
	e = ar
S:
	if J == 0 {
		goto T
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)+16))
	as = f & (f >> 31) << 1
	O = J + as
	if K < 0 {
		goto U
	}
	g = K
V:
	aY = base.B2i32(e < g)
	P = base.B2i32(g < e) - aY
	if e < g {
		goto W
	}
	Q = g
X:
	if Q <= 0 {
		h = P
		goto a
	}
	if L&2 != 0 {
		goto Y
	}
	at = aW
Z:
	au = N<<1 + at
	if au == O {
		h = P
		goto a
	}
	R = au
	av = Q + 1
	S = O
aa:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if aw == ax {
		goto ab
	}
	h = int32(uint32(aw-ax)>>15) | 1
a:
	aB = base.I32_extend8_s(h)
ac:
	aC = aB
ad:
	aZ = Fn26714(m, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto d
	}
	a1 = Fn26714(m, b - -64)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto d
	}
	m.G0 = b + 128
	return aC
e:
	U = aE
	goto f
g:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r&2 != 0 {
		goto ae
	}
	V = aF
af:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1+V))))
	i = aG
	goto h
ae:
	V = l0 + 6
	goto af
i:
	j = aI
	goto j
k:
	X = s
	goto l
m:
	u = X
	goto n
o:
	Z = j - u
	if i < Z {
		goto ag
	}
	aa = Z
ah:
	ab = 0
	if ab <= i {
		goto ai
	}
	v = ab
aj:
	if t&2 != 0 {
		goto ak
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ac != 0 {
		w = v
		x = ac
		goto b
	}
	goto p
ag:
	aa = i
	goto ah
ai:
	v = aa
	goto aj
ak:
	w = v
	x = l0 + 6
	goto b
q:
	ad = aL
	goto r
s:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z&2 != 0 {
		goto al
	}
	ae = aM
am:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1+ae))))
	k = aN
	goto t
al:
	ae = l0 + 6
	goto am
u:
	l = aP
	goto v
w:
	ag = A
	goto x
y:
	C = ag
	goto z
A:
	ai = l - C
	if k < ai {
		goto an
	}
	aj = ai
ao:
	ak = 0
	if ak <= k {
		goto ap
	}
	D = ak
aq:
	if B&2 != 0 {
		goto ar
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 0 {
		E = D
		F = al
		goto c
	}
	goto B
an:
	aj = k
	goto ao
ap:
	D = aj
	goto aq
ar:
	E = D
	F = l0 + 6
	goto c
C:
	aC = (G ^ -1) & 1
	goto ad
D:
	o = aS
	goto E
F:
	J = b + 6
	goto G
H:
	f = aU
	goto I
J:
	K = f
	goto K
L:
	p = aV
	goto M
N:
	N = H
	goto O
P:
	aq = o
	goto Q
R:
	e = aq
	goto S
T:
	aB = base.I32_extend8_s(base.B2i32(e != 0))
	goto ac
U:
	aX = Fn26959(m, O+as)
	a = m.M
	g = aX
	goto V
W:
	Q = e
	goto X
Y:
	at = n + 6
	goto Z
ab:
	ay = 2
	az = 1
	aA = av - az
	if az < aA {
		R = R + ay
		av = aA
		S = S + ay
		goto aa
	}
	h = P
	goto a
d:
	return 0
}
func Fn26210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, u, c, v, w, f, b, x, g, h, y, z, i, A, j, B int32
	var k, C, l, D, n, E, o, F, p, G, q, H, r, I, s, J int32
	var t, K, d int32
	e = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e < v {
		d = e
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if w == 0 {
		goto d
	}
	f = l1 + 520
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, f, b, int32(104))
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+34)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if g != 0 {
		goto e
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto g
	}
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k != 0 {
		goto i
	}
j:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l != 0 {
		goto k
	}
l:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n != 0 {
		goto m
	}
n:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if o != 0 {
		goto o
	}
p:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if p != 0 {
		goto q
	}
r:
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if q != 0 {
		goto s
	}
t:
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if r != 0 {
		goto u
	}
v:
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if s != 0 {
		goto w
	}
x:
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if t != 0 {
		goto y
	}
c:
	d = l1
b:
	m.G0 = c + 16
	return d
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 624
	d = e
	goto b
e:
	h = 260
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	y = Fn26194(m, g, l1+h, c+12, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+560)) = y
	i = 0
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if i < A {
		d = i
		goto b
	}
	goto f
a:
	return 0
g:
	Fn26225(m, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto h
i:
	Fn26225(m, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto j
k:
	Fn26225(m, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto l
m:
	Fn26225(m, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto n
o:
	Fn26225(m, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto p
q:
	Fn26225(m, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto r
s:
	Fn26225(m, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto t
u:
	Fn26225(m, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto v
w:
	Fn26225(m, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto x
y:
	Fn26225(m, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn26367(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, c, b, h, p, i, q, r, s, t, u, d, e, v, w, x int32
	var y, g, z, A, B, f, C, D, j, k, l, n, E, F, G int32
	o = m.G0
	c = o - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	if p == 0 {
		goto a
	}
	i = b + 66
	q = *(*int32)(unsafe.Add(a, uint32(h)+224))
	if q != 0 {
		goto e
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b)+112)))
	if 256 <= uint32(s) {
		goto a
	}
	d = i
	e = 1
b:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(v)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+200)))
	if w == 12 {
		goto f
	}
	l = e
	n = d
g:
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if E <= 0 {
		goto h
	}
c:
	m.G0 = c + 16
	return
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = int32(*(*int8)(unsafe.Add(a, uint32(b)+61)))
	d = t
	e = u
	goto b
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	if r == 0 {
		goto a
	}
	d = i
	e = 1
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto c
f:
	switch e - 1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
		goto i
	}
d:
	k = c + 12
	l = j - k
	n = k
	goto g
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(A) <= 1 {
		goto l
	}
	f = c + 12
m:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(D)
	j = f + 2
	goto d
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 2 {
		goto n
	}
	g = c + 12
o:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(z)
	j = g + 1
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	y = 15
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(y)
	g = c + 13
	goto o
l:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2
	B = 14
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(B)
	f = c + 13
	goto m
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn26235(m, F, n, l, l0+16, G, l0+24, l1, l2)
	a = m.M
	goto c
}
func Fn26443(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, b, w, x, y, p, i, q, j, c, d, k, l, r, g, z int32
	var s, A, B, C, n, e, f, t, D, o, u, h, E int32
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	x = m.T0[w].(func(*base.Module, int32) int32)(m, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = x & 2147483647
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = base.I32_rem_s(i^67108864, q)
	c = j
	d = -1
	k = q
	l = 0
d:
	r = p + c*12
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	if i == g {
		goto e
	}
	if 0 <= g {
		e = d
		f = k
		goto c
	}
	if d < 0 {
		goto f
	}
	n = d
g:
	if g == -2147483647 {
		h = n
		goto a
	}
	e = n
	f = k
c:
	if l == 0 {
		goto h
	}
	o = l
i:
	u = base.I32_rem_s(c+o, f)
	if u != j {
		c = u
		d = e
		k = f
		l = o
		goto d
	}
	if 0 <= e {
		h = e
		goto a
	}
	if g == -2147483647 {
		h = j
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
a:
	E = *(*int32)(unsafe.Add(a, uint32(p+h*12)+4))
	m.G0 = b + 32
	return E
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, b+12, b+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		e = d
		f = C
		goto c
	}
	h = c
	goto a
f:
	n = c
	goto g
h:
	t = 1
	D = base.I32_rem_s(i, f-t)
	o = D + t
	goto i
}
func Fn26691(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var f, g, w, x, k, e, c, l, y, n, o, z, p, i, A, q int32
	var r, s, j, h, t, B, u, a, b, C, D, v int32
	f = int32(*(*int8)(unsafe.Add(d, uint32(l1))))
	g = f & 255
	if 0 <= f {
		goto c
	}
	e = 1
	c = 65533
	if l2 == e {
		a = e
		b = c
		goto a
	}
	if 4294967264 <= uint32(f) {
		goto d
	}
	if uint32(f) < 4294967234 {
		a = e
		b = c
		goto a
	}
	h = e
	t = g & 31
e:
	B = int32(*(*uint8)(unsafe.Add(d, uint32(l1+h))))
	u = (B ^ -128) & 255
	if 63 < uint32(u) {
		a = h
		b = c
		goto a
	}
	a = h + 1
	b = t<<6 | u
a:
	C = Fn26618(m, l0, b)
	d = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 0 {
		goto f
	}
	v = 0 - a
g:
	return v
c:
	w = Fn26618(m, l0, g)
	d = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		goto h
	}
	k = -1
i:
	return k
b:
	return 0
h:
	k = 1
	goto i
d:
	if uint32(f) <= 4294967279 {
		goto j
	}
	if 4294967284 < uint32(f) {
		a = e
		b = c
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(d, uint32(l1)+1)))
	z = int32(*(*int8)(unsafe.Add(d, uint32(int32(uint32(o)>>4))+uint32(_consts[180]))))
	p = g - 240
	if int32(uint32(z)>>(uint(p)%32))&1 == 0 {
		a = e
		b = c
		goto a
	}
	i = 2
	if l2 == i {
		a = i
		b = c
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(d, uint32(l1)+2)))
	q = A ^ -128
	if 63 < uint32(q&255) {
		a = i
		b = c
		goto a
	}
	r = q
	s = o&63 | p<<6
	j = 3
k:
	if j == l2 {
		goto l
	}
	h = j
	t = r&255 | s<<6
	goto e
j:
	l = g & 15
	y = int32(*(*uint8)(unsafe.Add(d, uint32(l)+uint32(_consts[179]))))
	n = int32(*(*uint8)(unsafe.Add(d, uint32(l1)+1)))
	if int32(uint32(y)>>(uint(int32(uint32(n)>>5))%32))&1 == 0 {
		a = e
		b = c
		goto a
	}
	r = n & 63
	s = l
	j = 2
	goto k
l:
	a = l2
	b = c
	goto a
f:
	v = a
	goto g
}
func Fn26939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var e, u, f, v, l, i, n, w, g, o, x, j, y, z, d, k int32
	var c, A, B, p, C, b, q, r, s, t, h int32
	e = 0
	u = m.G0
	f = u - 608
	m.G0 = f
	v = *(*int32)(unsafe.Add(a, uint32(l6)))
	if e < v {
		h = e
		goto e
	}
	if l2 < 0 {
		goto f
	}
	l = 0
	if base.B2i32(l1 == l)&base.B2i32(l2 != l) != 0 {
		goto f
	}
	if l3 == 0 {
		goto f
	}
	if -2 < l4 {
		goto i
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	h = e
e:
	m.G0 = f + 608
	return h
i:
	if l4 == -1 {
		goto j
	}
	g = l4
k:
	if l1 == 0 {
		goto g
	}
	if base.B2i32(uint32(l3) < uint32(l1+l2<<1))&base.B2i32(uint32(l1) <= uint32(l3)) == 0 {
		goto l
	}
m:
	if uint32(l2) < 301 {
		d = f
		goto h
	}
	o = Fn25472(m, l2<<1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if o != 0 {
		d = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	h = e
	goto e
j:
	i = 0
n:
	n = i + 2
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l3+i))))
	if w != 0 {
		i = n
		goto n
	}
	g = (n - 2) >> 1
	goto k
c:
	if l6 == 0 {
		goto d
	}
	if b < 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < q {
		goto d
	}
	if b < l2 {
		goto o
	}
	if l2 == b {
		goto p
	}
	s = 15
q:
	t = s
r:
	*(*int32)(unsafe.Add(a, uint32(l6))) = t
d:
	h = b
	goto e
h:
	k = 0
	c = m.T0[l5].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, k, k, d, l2, l3, g, k, l6)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if l1 == d {
		b = c
		goto c
	}
	if l2 < c {
		goto a
	}
	if c <= 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < B {
		goto a
	}
	if c <= 0 {
		goto a
	}
	p = c << 1
	if p == 0 {
		goto a
	}
	base.MemoryCopy(m, l1, d, p)
a:
	if d == f {
		b = c
		goto c
	}
	Fn25474(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	b = c
	goto c
g:
	j = 0
	y = m.T0[l5].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, j, j, l1, l2, l3, g, j, l6)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	b = y
	goto c
l:
	if uint32(l1) < uint32(l3) {
		goto g
	}
	if uint32(l3+g<<1) <= uint32(l1) {
		goto g
	}
	goto m
b:
	return 0
o:
	r = 0
	*(*uint16)(unsafe.Add(a, uint32(l1+b<<1))) = uint16(r)
	if q == -124 {
		t = r
		goto r
	}
	goto d
p:
	s = -124
	goto q
}
func Fn26945(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, F, G, H, I, r, J, K, b, L, N, O, P, s, i, j int32
	var t, Q, u, k, v, w, R, x, S, y, T, U, z, A, l, B int32
	var n, c, V, d, C, W, o, e, p, D, f, X, E, Y, Z, g int32
	var q, aa int32
	_, _ = L, Y
	h = 0
	F = m.G0
	m.G0 = F - 32
	G = m.G0
	if G < h {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+28))
	r = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if r == 0 {
		g = h
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < K {
		g = h
		goto b
	}
	b = l0 + 4
	L = Fn26720(m, b, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < O {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if s < 0 {
		goto g
	}
	i = s >> 5
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if j <= i {
		goto i
	}
j:
	if l1 != 0 {
		goto k
	}
l:
	l = 0
	B = 2147483647
	n = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	V = m.G0
	d = V - 16
	m.G0 = d
	if c < l {
		goto c
	}
	if c != 0 {
		goto m
	}
	C = 1
n:
	if C == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if o < 0 {
		goto o
	}
	e = o >> 5
p:
	if l < e {
		goto q
	}
	p = e
r:
	D = e - p
	if B < D {
		goto s
	}
	f = D
t:
	if f <= c {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	Y = Fn26974(m, n, c, f, d+12)
	a = m.M
c:
	m.G0 = d + 16
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	g = Z
b:
	q = g
d:
	aa = m.G0
	m.G0 = aa + 32
	return q
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	q = 0
	goto d
g:
	i = P
	goto h
i:
	t = i + 1
	Q = base.I32_div_s(j, int32(2))
	u = Q + j
	if u < t {
		goto w
	}
	k = u
x:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	w = l0 + 68
	if v != w {
		goto y
	}
z:
	x = Fn25472(m, k)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = x
	if x == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = k
	y = 0
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if y < T {
		g = y
		goto b
	}
	goto j
w:
	k = t
	goto x
y:
	Fn25474(m, v)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 32
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = w
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	q = 0
	goto d
k:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if z < 0 {
		goto B
	}
	A = z >> 5
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	goto l
B:
	A = U
	goto C
m:
	C = n
	goto n
o:
	e = W
	goto p
q:
	p = l
	goto r
s:
	f = B
	goto t
u:
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if o&2 != 0 {
		goto D
	}
	E = X
E:
	Fn26466(m, p<<1+E, n, f)
	a = m.M
	goto v
D:
	E = l0 + 10
	goto E
}
func Fn27011(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, I, i, J, b, K, t, e, c, d, u, L, j, v, N, w int32
	var x, O, P, y, k, l, z, Q, n, A, R, B, C, S, T, D int32
	var o, p, U, V, W, E, q, f, X, r, F, s int32
	var h, G, H int64
	_ = U
	g = 0
	I = m.G0
	i = I - 16
	m.G0 = i
	J = *(*int32)(unsafe.Add(a, uint32(l5)))
	if g < J {
		s = g
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l3 != 0 {
		goto b
	}
	if l4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
b:
	if l2 < l1 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if t < 0 {
		goto g
	}
	e = t >> 5
h:
	h = base.I64_extend_i32_s(e)
	if l2 < h {
		goto i
	}
	G = h
j:
	if 0 <= l2 {
		goto k
	}
	c = 0
l:
	if l1 < h {
		goto m
	}
	H = h
n:
	if 0 <= l1 {
		goto o
	}
	d = 0
p:
	if d < e {
		goto q
	}
	l = d
r:
	if c < e {
		goto s
	}
	p = c
t:
	U = Fn26711(m, b, l, p-l, l3, 0, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l3
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	q = base.I32_extend16_s(E)
	if q < 0 {
		goto v
	}
	f = q >> 5
w:
	if E&17 != 0 {
		r = g
		goto c
	}
	if q&2 != 0 {
		goto x
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = X
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_s(f)
	F = f - e
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = F + p
	s = F
a:
	m.G0 = i + 16
	return s
f:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8
	s = g
	goto a
g:
	e = K
	goto h
i:
	G = l2
	goto j
k:
	c = base.I32_wrap_i64(G)
	goto l
m:
	H = l1
	goto n
o:
	d = base.I32_wrap_i64(H)
	goto p
q:
	u = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if j < u {
		goto y
	}
	v = j >> 5
z:
	if uint32(d) < uint32(v) {
		goto A
	}
	y = u
B:
	k = y
d:
	l = k
	goto r
y:
	v = L
	goto z
A:
	if d <= 0 {
		goto C
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if j&2 != 0 {
		goto D
	}
	w = N
E:
	x = d<<1 + w
	O = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if O&-1024 != 56320 {
		goto F
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(x-2))))
	y = d - base.B2i32(P&64512 == 55296)
	goto B
C:
	k = d
	goto d
D:
	w = b + 6
	goto E
F:
	k = d
	goto d
s:
	z = 0
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if n < z {
		goto G
	}
	A = n >> 5
H:
	if uint32(c) < uint32(A) {
		goto I
	}
	D = z
J:
	o = D
e:
	p = o
	goto t
G:
	A = Q
	goto H
I:
	if c <= 0 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if n&2 != 0 {
		goto L
	}
	B = R
M:
	C = c<<1 + B
	S = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if S&-1024 != 56320 {
		goto N
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(C-2))))
	D = c - base.B2i32(T&64512 == 55296)
	goto J
K:
	o = c
	goto e
L:
	B = b + 6
	goto M
N:
	o = c
	goto e
u:
	return 0
v:
	f = W
	goto w
x:
	r = b + 6
	goto c
}
func Fn27109(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, d, p, q, r, s, e, f, t, g, u, h, b, i, v, j int32
	var c, k, w, l, x, n, y, z, A int32
	_, _ = p, u
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+707)))
	if o != 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	if d != 0 {
		goto c
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	if f == 0 {
		goto b
	}
	Fn17095(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+716)) = 0
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if g != -1 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = -1
	if l1 != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+660)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if h != 0 {
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+320)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if j != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+508))
	if l != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+512)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+504)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	if n != 0 {
		goto o
	}
p:
	return
c:
	p = Fn13564(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	Fn13533(m, r)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		e = 0
		*(*uint16)(unsafe.Add(a, uint32(l0)+707)) = uint16(e)
		*(*int32)(unsafe.Add(a, uint32(l0)+712)) = e
		goto d
	}
a:
	return
e:
	u = Fn12030(m, g)
	a = m.M
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+648)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+640)) = 0
	goto h
i:
	b = h
q:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn28045(m, v)
	a = m.M
	Fn28045(m, b)
	a = m.M
	if i != 0 {
		b = i
		goto q
	}
	goto j
k:
	c = j
r:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn28045(m, w)
	a = m.M
	Fn28045(m, c)
	a = m.M
	if k != 0 {
		c = k
		goto r
	}
	goto l
m:
	m.T0[l].(func(*base.Module, int32))(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+508)) = 0
	goto n
o:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+692))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	m.T0[z].(func(*base.Module, int32))(m, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+696)) = 0
	goto p
}
func Fn27944(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, z, c, A, B, k, b, l, n, o, C, p, D, e, f, q int32
	var r, E, s, F, G, H, t, I, J, K, u, v, L, d, w, x int32
	var N, O, g, y, h, i int32
	_, _ = F, J
	j = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	A = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	B = Fn28008(m, 8995088, A, 4)
	a = m.M
	if B == j {
		goto e
	}
	k = 0
	b = Fn28044(m, 1160)
	a = m.M
	if b == k {
		i = k
		goto b
	}
	l = 0
	base.MemoryFill(m, b, l, int32(128))
	n = 43
	o = Fn28014(m, l1, n)
	a = m.M
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if C == n {
		goto f
	}
	p = l
g:
	if p == 0 {
		goto h
	}
	f = j
i:
	q = 101
	r = Fn28014(m, l1, q)
	a = m.M
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if E == q {
		goto j
	}
	s = 0
k:
	if s != 0 {
		goto l
	}
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if H == 97 {
		goto n
	}
	v = f
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 136
	if v&8 != 0 {
		goto c
	}
	L = m.G0
	d = L - 32
	m.G0 = d
	w = Fn27781(m, l0, d+8)
	a = m.M
	if w != 0 {
		g = w
		goto a
	}
	x = 59
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if N != 2 {
		g = x
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if O&36 != 0 {
		g = x
		goto a
	}
	y = 1
p:
	m.G0 = d + 32
	if y == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 10
c:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 18450
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 18451
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 18452
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 18453
	h = *(*int32)(unsafe.Add(a, _consts[181]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	if h != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, _consts[181])) = b
	i = b
b:
	m.G0 = c + 32
	return i
e:
	*(*int32)(unsafe.Add(a, _consts[16])) = 28
	i = 0
	goto b
f:
	p = o
	goto g
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if D == 114 {
		goto s
	}
	e = 4
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = e
	goto i
s:
	e = 8
	goto t
j:
	s = r
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	F = Fn12031(m, l0, 2, c+16)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto m
	}
d:
	return 0
n:
	t = Fn12031(m, l0, 3, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	if t&1 == 0 {
		goto u
	}
v:
	u = f | 128
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = u
	goto o
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = t | 1
	J = Fn12031(m, l0, 4, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	goto v
a:
	*(*int32)(unsafe.Add(a, _consts[16])) = g
	y = 0
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = b
	goto r
}
func Fn27948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, b, d, g, o, C, D, i, j, p, q, c, e, k, r, s int32
	var E, F, f, G, t, h, u, v, H, w, x, I, y, J, z, A int32
	var l, K, n int32
	_ = D
	B = m.G0
	b = B - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = g - d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	D = base.B2i32(d == g)
	if d == g {
		goto b
	}
	i = b
c:
	if d == g {
		goto d
	}
	j = 2
e:
	p = Fn12028(m, C, i, j)
	a = m.M
	q = l2 + o
	if p != q {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	K = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l + K
	n = l2
a:
	m.G0 = b + 16
	return n
b:
	i = b | 8
	goto c
d:
	j = 1
	goto e
f:
	c = p
	e = i
	k = j
	r = q
h:
	if c < 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = base.B2i32(uint32(f) < uint32(c))
	if uint32(f) < uint32(c) {
		goto j
	}
	t = 0
k:
	h = e + t
	if uint32(f) < uint32(c) {
		goto l
	}
	u = 0
m:
	v = c - u
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = v + H
	if uint32(f) < uint32(c) {
		goto n
	}
	w = 4
o:
	x = e + w
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = I - v
	y = r - c
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	z = k - G
	A = Fn12028(m, J, h, z)
	a = m.M
	if y != A {
		c = A
		e = h
		k = z
		r = y
		goto h
	}
	goto g
i:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = E | 32
	if k == 2 {
		n = s
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = l2 - F
	goto a
j:
	t = 8
	goto k
l:
	u = f
	goto m
n:
	w = 12
	goto o
}
func Fn27978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, V, W, X, Y, Z, aa, u, b, v, y, z, l, A, B, f int32
	var C, w, D, d, ab, g, E, ac, ad, ae, af, F, ag, ah, ai, n int32
	var G, o, H, c, I, J, K, x, aj, L, ak, N, p, al, am, an int32
	var O, ao, i, ap, P, q, aq, Q, ar, as, r, s, t, e, at, j int32
	var R, k, S, T, au, U, av int32
	_ = ah
	h = 0
	V = m.G0
	m.G0 = V - 32
	W = m.G0
	if W < h {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	if X < 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	Z = 25711912
	aa = *(*int32)(unsafe.Add(a, _consts[182]))
	if aa != Z {
		goto g
	}
h:
	u = *(*int32)(unsafe.Add(a, _consts[183]))
	if Y&-1073741825 == u {
		o = 0
		goto b
	}
	b = l3 + 68
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if v != 0 {
		goto i
	}
	y = u
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	z = 1
	if v == 0 {
		o = z
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	A = u | 1073741824
	if l != 0 {
		goto k
	}
	B = A
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if l == 0 {
		o = z
		goto b
	}
	f = l
m:
	if f&1073741824 == 0 {
		goto n
	}
	d = f
o:
	ab = m.G0
	g = ab - 16
	m.G0 = g
	E = -100
p:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if ac != d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if ad != d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if ae != d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if af != d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	F = E + 4
	if F != 0 {
		E = F
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if ag != d {
		goto a
	}
q:
	ah = Fn28033(m, b, d, 0)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai == d {
		goto q
	}
a:
	m.G0 = g + 16
r:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		goto s
	}
	G = A
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if n != 0 {
		f = n
		goto m
	}
	o = 1
b:
	H = base.B2i32(o == 0)
u:
	c = l1 * l2
	I = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if I != 0 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = J - 1 | J
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	if K&8 != 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = x
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = x + aj
	L = 0
x:
	if L != 0 {
		j = h
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	N = ak
y:
	p = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(N-p) < uint32(c) {
		goto z
	}
	if c == 0 {
		r = l0
		s = h
		t = p
		e = c
		goto d
	}
	O = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	if ao < O {
		r = l0
		s = h
		t = p
		e = c
		goto d
	}
	i = O
A:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i+(l0+c)-1))))
	if ap == 10 {
		goto B
	}
	P = i - 1
	if c+P != 0 {
		i = P
		goto A
	}
	r = l0
	s = h
	t = p
	e = c
d:
	if e != 0 {
		goto C
	}
D:
	at = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = at + e
	j = e + s
c:
	if H == 0 {
		goto E
	}
F:
	if c == j {
		goto G
	}
	au = base.I32_div_u_s(j, l1)
	U = au
H:
	av = m.G0
	m.G0 = av + 32
	return U
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	H = 1
	goto u
g:
	Fn27835(m)
	a = m.M
	goto h
i:
	y = v
	goto j
k:
	B = l
	goto l
n:
	C = f | 1073741824
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if f == w {
		goto I
	}
	D = w
J:
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if f != w {
		goto r
	}
	d = C
	goto o
I:
	D = C
	goto J
s:
	G = n
	goto t
v:
	N = I
	goto y
w:
	*(*int32)(unsafe.Add(a, uint32(l3))) = K | 32
	L = -1
	goto x
z:
	al = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	am = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, l3, l0, c)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		j = am
		goto c
	}
K:
	return 0
B:
	q = i + c
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	Q = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, l3, l0, q)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto K
	}
	if uint32(Q) < uint32(q) {
		j = Q
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	r = l0 + q
	s = q
	t = as
	e = 0 - i
	goto d
C:
	base.MemoryCopy(m, t, r, e)
	goto D
E:
	R = l3 + 68
L:
	k = *(*int32)(unsafe.Add(a, uint32(R)))
	if k != k {
		goto M
	}
	S = 0
N:
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if k != k {
		goto L
	}
	goto F
M:
	S = k
	goto N
G:
	if l1 != 0 {
		goto O
	}
	T = 0
P:
	U = T
	goto H
O:
	T = l2
	goto P
}
