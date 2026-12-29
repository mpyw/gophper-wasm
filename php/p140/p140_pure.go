//go:build !arm64 && !amd64

package p140

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p139"
	"unsafe"
)

func Fn422(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, j, k, l, w, h, x, y, n, z, A, o, p, q, r int32
	var B, C, i, s, D, E, F, G, g, H, I, J, K, c, L, t int32
	var N, O, P, Q, d, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, e, ad, ae, f, af, u, ag, ah, ai, aj int32
	_, _, _, _, _, _, _ = E, J, O, T, Y, ab, ah
	v = m.G0
	b = v - 16
	m.G0 = b
	j = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j) <= uint32(k) {
		goto d
	}
	if k == 0 {
		goto c
	}
	h = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 4 {
		goto e
	}
	n = 1
	z = Fn9553(m, h, b+12, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto c
	}
	o = 9
	p = h
	q = n
f:
	r = 0
	Fn9530(m, o, q, r, r, p)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = C - 8
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if s == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch G {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	Fn9538(m, 1, 9078391, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
d:
	l = 1
	Fn9529(m, 0, l)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		o = l
		p = 0
		q = 0
		goto f
	}
a:
	return
e:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	goto c
g:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	E = Fn9987(m, D, 8892710, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
i:
	d = Fn14296(m, 23331388)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	W = Fn13676(m, d, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto k
	}
	e = Fn14304(m, d, 3, 0, b+4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = Fn9490(m, e&-8+24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	u = f + 16
	if e != 0 {
		goto l
	}
m:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(e+u))) = uint8(ag)
	ah = Fn14297(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto b
h:
	g = Fn13459(m, s, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if g <= 0 {
		goto n
	}
	c = Fn9490(m, g&2147483640+24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	t = c + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	O = Fn13459(m, N, b+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(g+t))) = uint8(Q)
	goto b
n:
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	J = Fn9987(m, I, 8665913, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
j:
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	T = Fn9987(m, S, 9068330, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
k:
	Y = Fn14297(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = Fn9987(m, aa, 9078444, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
l:
	base.MemoryCopy(m, u, ae, e)
	goto m
}
func Fn827(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, n, o, p, q, d, r, s, e, t, u, v, w, c int32
	var x, f, y, z, A, B, C, D, g, h int32
	var i, j int64
	_, _ = v, A
	k = m.G0
	b = k - 416
	m.G0 = b
	Fn11412(m, 9899568, l1, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, b+84, int32(0), int32(332))
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, 8618941, 13, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = 9899648
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	d = Fn9623(m, b+84, 0, 73760)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	Fn9624(m, d, 1, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	v = Fn9635(m, d, u, b - -64, 641, e, b+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	c = Fn9441(m, 24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(c))) = 644245094401
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(f)
	y = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(y)
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	j = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	A = Fn9635(m, d, c, b+40, 641, f, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if C&64 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	g = D - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	Fn28045(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, _consts[6])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+252)) = 501
	h = 25533828
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = h
	base.MemoryCopy(m, h, int32(23223184), int32(92))
	*(*int32)(unsafe.Add(a, _consts[7])) = 502
	*(*int32)(unsafe.Add(a, _consts[8])) = 503
	*(*int32)(unsafe.Add(a, _consts[9])) = 504
	*(*int32)(unsafe.Add(a, _consts[10])) = 505
	*(*int32)(unsafe.Add(a, _consts[11])) = 16
	*(*int32)(unsafe.Add(a, _consts[12])) = 506
	*(*int32)(unsafe.Add(a, _consts[13])) = 507
	*(*int32)(unsafe.Add(a, _consts[14])) = 508
	*(*int32)(unsafe.Add(a, _consts[15])) = 509
	*(*int32)(unsafe.Add(a, _consts[16])) = 510
	*(*int32)(unsafe.Add(a, _consts[17])) = 511
	*(*int32)(unsafe.Add(a, _consts[18])) = 512
	m.G0 = b + 416
	return 0
a:
	return 0
}
func Fn858(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, J, b, i, K, d, L, j, N, O, v, P, Q, k, w, l int32
	var R, S, T, U, x, V, e, c, W, n, f, X, y, Y, o, p int32
	var z, A, B, g, C, h, D, Z, aa, q, ab, E, ac, ad, r, F int32
	var G, ae, s, t, af, H, ag, I, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as int32
	u = 0
	J = m.G0
	b = J - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = u
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-4) <= 4294967292 {
		goto i
	}
	j = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 6 {
		goto j
	}
	v = Fn9547(m, j, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if v != 0 {
		k = v
		goto f
	}
	Fn9530(m, 9, 1, 0, 4, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = b + 272
	return
i:
	Fn9529(m, 1, 3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto b
	}
a:
	return
f:
	w = 1
	if i == w {
		s = w
		goto c
	}
	l = l0 - -64
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if R == 4 {
		goto k
	}
	T = Fn9553(m, l, b+268, 2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto g
	}
	x = 0
	Fn9530(m, 9, 2, x, x, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
j:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	k = O
	goto f
c:
	*(*int32)(unsafe.Add(a, _consts[19])) = b
	t = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b+260))) = t
	af = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = af + 1
	H = k + 16
	ag = *(*int32)(unsafe.Add(a, uint32(k)+12))
	I = 0
	ah = Fn910(m, b+264, H, H+ag, I, I, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+264))
	al = *(*int32)(unsafe.Add(a, uint32(b)+268))
	am = Fn908(m, ak, al, s, b+260)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ap = Fn901(m, ao, am)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = ap
h:
	Fn895(m, b+264)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn895(m, b+260)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[19])) = 0
	goto b
g:
	if i != 3 {
		s = 1
		goto c
	}
	e = l0 + 80
	c = *(*int32)(unsafe.Add(a, _consts[21]))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if W == 8 {
		goto m
	}
	q = c
n:
	if q == 0 {
		goto o
	}
	E = 3
	ac = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Fn9530(m, E, E, ac+16, 0, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
k:
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = S
	goto g
d:
	F = 8
	G = *(*int32)(unsafe.Add(a, uint32(r-F)))
	if uint32(G-1) < uint32(F) {
		s = G
		goto c
	}
	Fn9538(m, 3, 8854528, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
m:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		r = n
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if f == c {
		r = n
		goto d
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if X&1 != 0 {
		goto p
	}
	B = f
q:
	g = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = base.B2i32(g == c)
	if g == c {
		h = C
		goto e
	}
	if g != 0 {
		B = g
		goto q
	}
	h = C
e:
	D = h
r:
	if D != 0 {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, _consts[21]))
	q = aa
	goto n
p:
	y = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if y == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+288))
	o = Y
	p = y - 1
u:
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	A = base.B2i32(z == c)
	if z == c {
		h = A
		goto e
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto u
	}
	h = A
	goto e
t:
	D = 0
	goto r
s:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	r = Z
	goto d
o:
	Fn9530(m, 9, 3, 0, 18, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
l:
	Fn9538(m, 1, 8923640, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn1302(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, d, ah, A, B, c, b, e, f, n, C, D, E, F, ai, G int32
	var o, p, q, H, i, I, J, K, L, aj, N, O, ak, r, P, Q int32
	var R, S, T, s, al, U, t, u, v, V, j, W, X, Y, w, am int32
	var Z, x, an, y, aa, ab, ac, k, l, g, z, h, ad, ae, ao, af int32
	var ap int32
	ag = m.G0
	d = ag - 16
	m.G0 = d
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = l2 - ah
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(A) < uint32(B) {
		goto c
	}
	c = B
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n != 0 {
		goto e
	}
	if uint32(c) <= uint32(b) {
		g = e
		z = b
		h = f
		goto b
	}
	R = 1
	S = b + R
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if (c-b)&R != 0 {
		goto f
	}
	t = e
	u = b
	v = f
g:
	if S == c {
		k = t
		l = v
		goto a
	}
	V = t
	j = u + T
	W = v
	X = c - u
h:
	Y = 1
	w = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	am = base.B2i32(w&255 == 10)
	if w&255 == 10 {
		goto i
	}
	Z = W + base.B2i32(-65 < w)
j:
	x = int32(*(*int8)(unsafe.Add(a, uint32(j+1))))
	an = base.B2i32(x&255 == 10)
	if x&255 == 10 {
		goto k
	}
	y = Z + base.B2i32(-65 < x)
l:
	aa = V + am + an
	ab = 2
	ac = X - ab
	if ac != 0 {
		V = aa
		j = j + ab
		W = y
		X = ac
		goto h
	}
	k = aa
	l = y
a:
	g = k
	z = c
	h = l
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ae) <= 48 {
		goto m
	}
	af = 8590136
n:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	Fn378(m, ad, g, h, 9304127, d)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto o
	}
	m.G0 = d + 16
	return
c:
	c = A
	goto d
e:
	if uint32(c) <= uint32(b) {
		g = e
		z = b
		h = f
		goto b
	}
	C = 1
	D = b + C
	if (c-b)&C != 0 {
		goto p
	}
	o = e
	p = b
	q = f
q:
	if D == c {
		k = o
		l = q
		goto a
	}
	H = o
	i = n + p<<2
	I = q
	J = c - p
r:
	K = 2
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	aj = base.B2i32(L == 10)
	if L == 10 {
		goto s
	}
	N = I + K
t:
	O = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ak = base.B2i32(O == 10)
	if O == 10 {
		goto u
	}
	r = N
v:
	P = H + aj + ak
	Q = J - 2
	if Q != 0 {
		H = P
		i = i + 8
		I = r
		J = Q
		goto r
	}
	k = P
	l = r
	goto a
p:
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(n+b<<2)))
	ai = base.B2i32(F == 10)
	if F == 10 {
		goto w
	}
	G = f + E
x:
	o = e + ai
	p = D
	q = G
	goto q
w:
	G = E
	goto x
s:
	N = K
	goto t
u:
	r = 1
	goto v
f:
	s = int32(*(*int8)(unsafe.Add(a, uint32(b+T))))
	al = base.B2i32(s&255 == 10)
	if s&255 == 10 {
		goto y
	}
	U = f + base.B2i32(-65 < s)
z:
	t = e + al
	u = S
	v = U
	goto g
y:
	U = 1
	goto z
i:
	Z = Y
	goto j
k:
	y = Y
	goto l
m:
	ao = *(*int32)(unsafe.Add(a, uint32(ae<<2)+uint32(_consts[22])))
	af = ao
	goto n
o:
	return
}
func Fn1719(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, d, G, H, I, e, J, k, r, K, L, N, O, P, s, Q int32
	var l, g, b, R, t, S, T, U, V, W, n, X, Y, o, Z, aa int32
	var u, v, ab, w, ac, ad, ae, x, af, ag, y, ah, ai, aj, p, ak int32
	var al, q, am, an, ao, j, h, i, ap, z, aq, A, ar, B, C, as int32
	var D, E, at, au, av, F, c, aw int32
	_, _ = af, an
	f = m.G0
	d = f + -64
	m.G0 = d
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = f + -4
	H = Fn9565(m, G, 8389974, f+-16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == -1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+60))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch J - 6 {
	case 0:
		goto i
	default:
	case 3:
		goto j
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if B == 10 {
		goto k
	}
	D = e
	E = B
l:
	switch E&255 - 2 {
	case 0:
		goto m
	case 1:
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
	case 16:
		goto z
	case 17:
		goto A
	default:
		F = 8710982
	}
B:
	c = F
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	Fn9537(m, 1, 8681291, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
c:
	m.G0 = d - -64
	return
a:
	return
d:
	b = Fn1722(m, 16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if b == 0 {
		goto C
	}
	T = Fn1767(m, b, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == -1 {
		goto D
	}
	if l != 0 {
		goto E
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+104))
	x = 0
	af = Fn9253(m, g, x, x)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	y = Fn1768(m, b, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if y == 0 {
		goto F
	}
G:
	an = Fn9253(m, g, ae, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	j = y
H:
	if j != 0 {
		goto I
	}
	A = 2
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	Fn1766(m, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
j:
	O = *(*int32)(unsafe.Add(a, _consts[23]))
	P = *(*int32)(unsafe.Add(a, _consts[24]))
	s = Fn11512(m, e, 8702188, O, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
	l = 0
	g = s
	goto d
i:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if r == 0 {
		goto K
	}
	L = Fn28022(m, k+16)
	a = m.M
	if L == r {
		goto L
	}
	Fn9537(m, 1, 8540610, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
K:
	Fn9543(m, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
L:
	l = k
	g = 0
	goto d
C:
	t = 0
	Fn8929(m, t, 2, 8802265, t)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
D:
	if b == 0 {
		goto M
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if V&1 == 0 {
		goto N
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+36))
	n = W
e:
	if b == 0 {
		goto O
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if X&1 == 0 {
		goto P
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = Y
f:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	Fn8929(m, 0, 2, 8561913, f+-48)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn1766(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
M:
	n = 28
	goto e
N:
	n = 0
	goto e
O:
	o = 8685773
	goto f
P:
	o = 0
	goto f
E:
	u = *(*int32)(unsafe.Add(a, _consts[25]))
	if u == 0 {
		goto Q
	}
	w = u
R:
	ac = Fn1717(m, b, l, w)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	j = ac
	goto H
Q:
	v = Fn9271(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = v
	w = v
	goto R
F:
	if b == 0 {
		goto S
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if ai&1 == 0 {
		goto T
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	p = aj
g:
	if b == 0 {
		goto U
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if ak&1 == 0 {
		goto V
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = al
h:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = p
	Fn8929(m, 0, 2, 8561913, f+-32)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto G
S:
	p = 28
	goto g
T:
	p = 0
	goto g
U:
	q = 8685773
	goto h
V:
	q = 0
	goto h
I:
	h = Fn28022(m, j)
	a = m.M
	i = Fn9490(m, h&-8+24)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	z = i + 16
	if h != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(h+z))) = uint8(aq)
	A = 262
	goto J
W:
	base.MemoryCopy(m, z, j, h)
	goto X
z:
	F = 8705109
	goto B
n:
	c = 8780740
	goto b
m:
	c = 8800673
	goto b
u:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	c = 8493992
	goto b
y:
	c = 8896023
	goto b
x:
	c = 8891287
	goto b
r:
	c = 8414685
	goto b
w:
	c = 8839066
	goto b
v:
	c = 8839331
	goto b
t:
	c = 8869551
	goto b
q:
	c = 8758555
	goto b
p:
	c = 8494133
	goto b
o:
	c = 8459864
	goto b
s:
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+16))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	c = av + 16
	goto b
k:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	D = C + 8
	E = as
	goto l
}
func Fn1742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var j, f, c, L, N, k, l, t, O, u, d, v, w, x, y, n int32
	var o, P, z, g, h, Q, A, B, C, p, D, R, b, q, S, T int32
	var E, F, G, U, e, V, W, X, Y, H, I, Z, r, s, aa, J int32
	var K, ab, i int64
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = j
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+30)))
	c = int32(1) << (uint(f) % 32)
	L = base.B2i32(l3 == -2)
	if l3 == -2 {
		d = j
		goto f
	}
	if l3 < 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	k = j
	l = l3
l:
	if 9999 < uint32(k) {
		goto c
	}
	if uint32(int32(uint32(N<<(uint(f)%32))>>2)) <= uint32(l) {
		goto c
	}
	t = k + 1
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = *(*int32)(unsafe.Add(a, uint32(O+l<<2)))
	if 0 <= u {
		k = t
		l = u
		goto l
	}
	d = t
f:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = c
	v = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if uint32(l4) < uint32(v) {
		goto m
	}
	w = l4
n:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = w
	if l4 != 0 {
		goto o
	}
	x = 1
p:
	if x != 0 {
		goto q
	}
	n = 0
	if d == -1 {
		r = n
		goto d
	}
	o = Fn9504(m, d, c, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto g
	}
	if o != 0 {
		goto r
	}
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l5))) = K
	s = n
h:
	Fn9443(m, s)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	J = -1
s:
	return J
c:
	*(*int32)(unsafe.Add(a, _consts[26])) = 28
	d = -1
	goto f
m:
	w = v
	goto n
o:
	x = L
	goto p
q:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = y
	*(*int64)(unsafe.Add(a, uint32(l5)+4)) = 0
	s = y
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l5)+4)) = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = 28
	s = r
	goto h
t:
	g = l3
	h = 0
u:
	Q = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if uint32(Q) <= uint32(h) {
		goto a
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+30)))
	if uint32(int32(base.Ui32(int32(-1))>>(uint(A)%32))) < uint32(g) {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l5)))
	C = int32(int64(B) + int64(h<<(uint(f)%32)))
	p = (g + 1) << (uint(A) % 32)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if D == 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(R) < uint32(int32(int64(p)+int64(c))) {
		goto i
	}
	if c == 0 {
		goto j
	}
	base.MemoryCopy(m, C, int32(int64(p)+int64(D)), c)
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = *(*int32)(unsafe.Add(a, uint32(Y+g<<2)))
	if 0 <= H {
		goto v
	}
	return 0
g:
	return 0
r:
	z = d << (uint(f) % 32)
	if z != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l5))) = o
	if l3 < 0 {
		J = n
		goto s
	}
	goto t
w:
	base.MemoryFill(m, o, int32(0), z)
	goto x
y:
	*(*int32)(unsafe.Add(a, _consts[26])) = 28
	r = B
	goto d
a:
	Z = *(*int32)(unsafe.Add(a, uint32(l5)))
	r = Z
	goto d
i:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == -1 {
		goto y
	}
	q = 0
	S = base.B2i32(b < q)
	if b < q {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, _consts[27]))
	if T <= b {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, _consts[28]))
	if E == 0 {
		goto z
	}
	F = E + b*20
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 0 <= G {
		e = G
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if U != 1 {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = 8
	i = -1
e:
	if i == -1 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = Fn12026(m, W, C, c)
	a = m.M
	if X != c {
		goto a
	}
	goto j
b:
	V = Fn12009(m, e)
	a = m.M
	if V != 0 {
		goto A
	}
	ab = Fn27777(m, e, base.I64_extend_i32_s(p), q)
	a = m.M
	i = ab
	goto e
k:
	if S == 0 {
		e = b
		goto b
	}
	i = -1
	goto e
z:
	e = b
	goto b
A:
	*(*int32)(unsafe.Add(a, _consts[26])) = 70
	i = -1
	goto e
v:
	I = h + 1
	if I == 10000 {
		goto a
	}
	g = H
	h = I
	goto u
}
func Fn1875(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var av, T, aw, o, ax, p, b, ay, az, q, aA, U, aB, G, H, V int32
	var W, X, r, Y, s, Z, aa, I, aC, aD, aE, c, J, aF, K, t int32
	var aG, ab, aH, L, N, ac, ad, ae, u, af, v, ag, aI, ah, aJ, aK int32
	var aL, O, aM, ai, aj, ak, aN, aO, w, aP, al, d, f, aQ, aR, aS int32
	var x, g, aT, P, y, aU, aV, aW, aX, z, A, B, C, am, aY, j int32
	var an, e, h, D, E, k, aZ, a0, a1, ao, a2, ap, a3, aq, a4, ar int32
	var Q, i, l, F, as, R, n, at, S, au, a5 int32
	av = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if av != 2 {
		goto k
	}
	p = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[29]))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ay == 8 {
		goto l
	}
	I = b
m:
	if I == 0 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Fn9530(m, 3, 1, aD+16, 0, p)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	return
k:
	T = 2
	Fn9529(m, T, T)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	o = 0
	Fn9530(m, 1, o, o, o, o)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		return
	}
a:
	return
b:
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	al = 8
	d = *(*int32)(unsafe.Add(a, uint32(aP-al)))
	f = *(*int32)(unsafe.Add(a, uint32(w-al)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30]))) = f
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	if aQ != 0 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	if aR != 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aS <= 0 {
		goto d
	}
	x = 5156
	g = 0
o:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	if aT != 0 {
		goto p
	}
	y = x + f
	aU = *(*int32)(unsafe.Add(a, uint32(y+1044)))
	aV = *(*int32)(unsafe.Add(a, uint32(y-3092)))
	aW = *(*int32)(unsafe.Add(a, uint32(y-4116)))
	aX = *(*int32)(unsafe.Add(a, uint32(y-5140)))
	z = aU
	A = aV
	B = aW
	C = aX
q:
	am = 0
	aY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	if aY == am {
		goto r
	}
	S = B<<8 + C<<16 + A + z<<24
g:
	*(*int32)(unsafe.Add(a, uint32(x+d))) = S
	au = g + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if au < a5 {
		x = x + 4
		g = au
		goto o
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
s:
	aO = *(*int32)(unsafe.Add(a, uint32(ah)))
	w = aO
	goto b
h:
	if O == 0 {
		goto t
	}
	aM = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ai = 0
	aj = aM + 16
	ak = 3
u:
	Fn9530(m, ak, 2, aj, ai, J)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	return
v:
	aL = *(*int32)(unsafe.Add(a, _consts[29]))
	O = aL
	goto h
w:
	ah = l0 - -64
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aJ == 8 {
		goto s
	}
	Fn9530(m, 9, 2, 0, 18, ah)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	return
i:
	J = l0 - -64
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aF != 8 {
		O = c
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if c == 0 {
		w = K
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if t == c {
		w = K
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aG&1 != 0 {
		goto x
	}
	ae = t
y:
	u = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	af = base.B2i32(u == c)
	if u == c {
		v = af
		goto e
	}
	if u != 0 {
		ae = u
		goto y
	}
	v = af
e:
	ag = v
z:
	if ag == 0 {
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(J)))
	w = aI
	goto b
l:
	if b == 0 {
		goto w
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(az)+16))
	if q == b {
		c = b
		goto i
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aA&1 != 0 {
		goto A
	}
	X = q
B:
	r = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Y = base.B2i32(r == b)
	if r == b {
		s = Y
		goto f
	}
	if r != 0 {
		X = r
		goto B
	}
	s = Y
f:
	Z = s
C:
	aa = *(*int32)(unsafe.Add(a, _consts[29]))
	if Z != 0 {
		c = aa
		goto i
	}
	I = aa
	goto m
A:
	U = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if U == 0 {
		goto D
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)+288))
	G = aB
	H = U - 1
E:
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	W = base.B2i32(V == b)
	if V == b {
		s = W
		goto f
	}
	if H != 0 {
		G = G + 4
		H = H - 1
		goto E
	}
	s = W
	goto f
D:
	Z = 0
	goto C
n:
	Fn9530(m, 9, 1, 0, 18, p)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	return
x:
	ab = *(*int32)(unsafe.Add(a, uint32(t)+272))
	if ab == 0 {
		goto F
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)+288))
	L = aH
	N = ab - 1
G:
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	ad = base.B2i32(ac == c)
	if ac == c {
		v = ad
		goto e
	}
	if N != 0 {
		L = L + 4
		N = N - 1
		goto G
	}
	v = ad
	goto e
F:
	ag = 0
	goto z
t:
	ai = 18
	aj = 0
	ak = 9
	goto u
p:
	P = 255
	z = int32(uint32(g) >> 24)
	A = g & P
	B = int32(uint32(g)>>8) & P
	C = int32(uint32(g)>>16) & P
	goto q
r:
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < j {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j + 1
	R = j
J:
	n = d + R<<2
	*(*int32)(unsafe.Add(a, uint32(n+1040))) = B
	*(*int32)(unsafe.Add(a, uint32(n+16))) = C
	*(*int32)(unsafe.Add(a, uint32(n+2064))) = A
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[32]))) = z
	*(*int32)(unsafe.Add(a, uint32(n+3088))) = 0
	S = R
	goto g
j:
	S = at
	goto g
H:
	an = -1
	e = d + 6200
	h = am
	D = an
	E = an
	k = 260100
K:
	aZ = *(*int32)(unsafe.Add(a, uint32(e-3112)))
	if aZ != 0 {
		goto L
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	if h == a0 {
		i = D
		l = E
		F = k
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e-5160)))
	ao = a1 - B
	a2 = *(*int32)(unsafe.Add(a, uint32(e-6184)))
	ap = a2 - C
	a3 = *(*int32)(unsafe.Add(a, uint32(e-4136)))
	aq = a3 - A
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = a4 - z
	Q = ao*ao + ap*ap + aq*aq + ar*ar
	if k <= Q {
		i = D
		l = E
		F = k
		goto c
	}
	if Q != 0 {
		i = D
		l = h
		F = Q
		goto c
	}
	at = h
	goto j
M:
	if i != -1 {
		R = i
		goto J
	}
	if j == 256 {
		at = l
		goto j
	}
	goto I
c:
	as = h + 1
	if j != as {
		e = e + 4
		h = as
		D = i
		E = l
		k = F
		goto K
	}
	goto M
L:
	i = h
	l = E
	F = k
	goto c
}
func Fn1876(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aw, T, ax, o, ay, p, b, az, aA, q, aB, U, aC, G, H, V int32
	var W, X, r, Y, s, Z, aa, I, aD, aE, aF, c, J, aG, K, t int32
	var aH, ab, aI, L, N, ac, ad, ae, u, af, v, ag, aJ, ah, aK, aL int32
	var aM, O, aN, ai, aj, ak, aO, aP, w, aQ, al, d, f, aR, aS, aT int32
	var x, g, aU, P, y, am, aV, aW, aX, aY, z, A, B, C, an, aZ int32
	var j, ao, e, h, D, E, k, a0, a1, a2, ap, a3, aq, a4, ar, a5 int32
	var as, Q, i, l, F, at, R, n, au, S, av, a6 int32
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aw != 2 {
		goto k
	}
	p = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[29]))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if az == 8 {
		goto l
	}
	I = b
m:
	if I == 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Fn9530(m, 3, 1, aE+16, 0, p)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	return
k:
	T = 2
	Fn9529(m, T, T)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	o = 0
	Fn9530(m, 1, o, o, o, o)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		return
	}
a:
	return
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	al = 8
	d = *(*int32)(unsafe.Add(a, uint32(aQ-al)))
	f = *(*int32)(unsafe.Add(a, uint32(w-al)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34]))) = f
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	if aR != 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	if aS != 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aT <= 0 {
		goto d
	}
	x = 4132
	g = 0
o:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	if aU != 0 {
		goto p
	}
	y = x + f
	am = 2068
	aV = *(*int32)(unsafe.Add(a, uint32(y+am)))
	aW = *(*int32)(unsafe.Add(a, uint32(y-am)))
	aX = *(*int32)(unsafe.Add(a, uint32(y-3092)))
	aY = *(*int32)(unsafe.Add(a, uint32(y-4116)))
	z = aV
	A = aW
	B = aX
	C = aY
q:
	an = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	if aZ == an {
		goto r
	}
	S = B<<8 + C<<16 + A + z<<24
g:
	*(*int32)(unsafe.Add(a, uint32(x+d))) = S
	av = g + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if av < a6 {
		x = x + 4
		g = av
		goto o
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
s:
	aP = *(*int32)(unsafe.Add(a, uint32(ah)))
	w = aP
	goto b
h:
	if O == 0 {
		goto t
	}
	aN = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ai = 0
	aj = aN + 16
	ak = 3
u:
	Fn9530(m, ak, 2, aj, ai, J)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	return
v:
	aM = *(*int32)(unsafe.Add(a, _consts[29]))
	O = aM
	goto h
w:
	ah = l0 - -64
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aK == 8 {
		goto s
	}
	Fn9530(m, 9, 2, 0, 18, ah)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	return
i:
	J = l0 - -64
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aG != 8 {
		O = c
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if c == 0 {
		w = K
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if t == c {
		w = K
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aH&1 != 0 {
		goto x
	}
	ae = t
y:
	u = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	af = base.B2i32(u == c)
	if u == c {
		v = af
		goto e
	}
	if u != 0 {
		ae = u
		goto y
	}
	v = af
e:
	ag = v
z:
	if ag == 0 {
		goto v
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(J)))
	w = aJ
	goto b
l:
	if b == 0 {
		goto w
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if q == b {
		c = b
		goto i
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aB&1 != 0 {
		goto A
	}
	X = q
B:
	r = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Y = base.B2i32(r == b)
	if r == b {
		s = Y
		goto f
	}
	if r != 0 {
		X = r
		goto B
	}
	s = Y
f:
	Z = s
C:
	aa = *(*int32)(unsafe.Add(a, _consts[29]))
	if Z != 0 {
		c = aa
		goto i
	}
	I = aa
	goto m
A:
	U = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if U == 0 {
		goto D
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)+288))
	G = aC
	H = U - 1
E:
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	W = base.B2i32(V == b)
	if V == b {
		s = W
		goto f
	}
	if H != 0 {
		G = G + 4
		H = H - 1
		goto E
	}
	s = W
	goto f
D:
	Z = 0
	goto C
n:
	Fn9530(m, 9, 1, 0, 18, p)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	return
x:
	ab = *(*int32)(unsafe.Add(a, uint32(t)+272))
	if ab == 0 {
		goto F
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)+288))
	L = aI
	N = ab - 1
G:
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	ad = base.B2i32(ac == c)
	if ac == c {
		v = ad
		goto e
	}
	if N != 0 {
		L = L + 4
		N = N - 1
		goto G
	}
	v = ad
	goto e
F:
	ag = 0
	goto z
t:
	ai = 18
	aj = 0
	ak = 9
	goto u
p:
	P = 255
	z = int32(uint32(g) >> 24)
	A = g & P
	B = int32(uint32(g)>>8) & P
	C = int32(uint32(g)>>16) & P
	goto q
r:
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < j {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j + 1
	R = j
J:
	n = d + R<<2
	*(*int32)(unsafe.Add(a, uint32(n+1040))) = B
	*(*int32)(unsafe.Add(a, uint32(n+16))) = C
	*(*int32)(unsafe.Add(a, uint32(n+2064))) = A
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[32]))) = z
	*(*int32)(unsafe.Add(a, uint32(n+3088))) = 0
	S = R
	goto g
j:
	S = au
	goto g
H:
	ao = -1
	e = d + 6200
	h = an
	D = ao
	E = ao
	k = 260100
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(e-3112)))
	if a0 != 0 {
		goto L
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	if h == a1 {
		i = D
		l = E
		F = k
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e-5160)))
	ap = a2 - B
	a3 = *(*int32)(unsafe.Add(a, uint32(e-6184)))
	aq = a3 - C
	a4 = *(*int32)(unsafe.Add(a, uint32(e-4136)))
	ar = a4 - A
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	as = a5 - z
	Q = ap*ap + aq*aq + ar*ar + as*as
	if k <= Q {
		i = D
		l = E
		F = k
		goto c
	}
	if Q != 0 {
		i = D
		l = h
		F = Q
		goto c
	}
	au = h
	goto j
M:
	if i != -1 {
		R = i
		goto J
	}
	if j == 256 {
		au = l
		goto j
	}
	goto I
c:
	at = h + 1
	if j != at {
		e = e + 4
		h = at
		D = i
		E = l
		k = F
		goto K
	}
	goto M
L:
	i = h
	l = E
	F = k
	goto c
}
func Fn1924(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, b, ab, H, ac, h, ad, i, c, ae, af, j, ag, I, ah, p int32
	var q, J, K, L, k, N, l, O, ai, r, aj, s, ak, al, am, an int32
	var P, ao, ap, aq, t, ar, as, at, au, Q, av, u, aw, ax, ay, az int32
	var R, aA, v, aB, aC, aD, aE, S, aF, w, aG, T, aH, aI, U, aJ int32
	var aK, x, aL, n, d, e, f, g, y, V, z, A, aM, W, B, C int32
	var X, D, E, aN, Y, F, o, G, Z int32
	aa = m.G0
	b = aa - 32
	m.G0 = b
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ab != 6 {
		goto k
	}
	i = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[29]))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ae == 8 {
		goto l
	}
	r = c
m:
	if r != 0 {
		goto n
	}
	Fn9530(m, 9, 1, 0, 18, i)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
k:
	H = 6
	Fn9529(m, H, H)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	h = 0
	Fn9530(m, 1, h, h, h, h)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		goto b
	}
a:
	return
e:
	t = l0 + 80
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ar == 4 {
		goto o
	}
	at = Fn9553(m, t, b+24, 3)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto f
	}
	Q = 0
	Fn9530(m, 9, 3, Q, Q, t)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
n:
	ap = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn9530(m, 3, 1, ap+16, 0, i)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
c:
	s = l0 - -64
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ak == 4 {
		goto p
	}
	am = Fn9553(m, s, b+28, 2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto e
	}
	P = 0
	Fn9530(m, 9, 2, P, P, s)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
l:
	if c == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	j = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if j == c {
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ag&1 != 0 {
		goto q
	}
	L = j
r:
	k = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = base.B2i32(k == c)
	if k == c {
		l = N
		goto d
	}
	if k != 0 {
		L = k
		goto r
	}
	l = N
d:
	O = l
s:
	if O != 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, _consts[29]))
	r = ai
	goto m
q:
	I = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if I == 0 {
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+288))
	p = ah
	q = I - 1
u:
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	K = base.B2i32(J == c)
	if J == c {
		l = K
		goto d
	}
	if q != 0 {
		p = p + 4
		q = q - 1
		goto u
	}
	l = K
	goto d
t:
	O = 0
	goto s
p:
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	goto e
f:
	u = l0 + 96
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aw == 4 {
		goto v
	}
	ay = Fn9553(m, u, b+20, 4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto g
	}
	R = 0
	Fn9530(m, 9, 4, R, R, u)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
o:
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	goto f
g:
	v = l0 + 112
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aB == 4 {
		goto w
	}
	aD = Fn9553(m, v, b+16, 5)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto h
	}
	S = 0
	Fn9530(m, 9, 5, S, S, v)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
v:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax
	goto g
h:
	w = l0 + 128
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if aG == 4 {
		goto x
	}
	aH = Fn9553(m, w, b+12, 6)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto y
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = aK
z:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	n = *(*int32)(unsafe.Add(a, uint32(aL-8)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d != f {
		goto i
	}
	if e != g {
		goto i
	}
	Fn2120(m, n, d, e, x)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
w:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	goto h
x:
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	x = T
	goto z
y:
	U = 0
	Fn9530(m, 9, 6, U, U, w)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
i:
	if e < g {
		goto B
	}
	y = g
C:
	V = 0
	if V < y {
		goto D
	}
	z = V
E:
	if g < e {
		goto F
	}
	A = g
G:
	aM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	W = aM - 1
	if A < W {
		goto H
	}
	B = W
I:
	if B < z {
		goto j
	}
	if d < f {
		goto J
	}
	C = f
K:
	X = 0
	if X < C {
		goto L
	}
	D = X
M:
	if f < d {
		goto N
	}
	E = f
O:
	aN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = aN - 1
	if E < Y {
		goto P
	}
	F = Y
Q:
	if F < D {
		goto j
	}
	o = z
R:
	G = D
S:
	Fn2120(m, n, G, o, x)
	a = m.M
	Z = G + 1
	if F+1 != Z {
		G = Z
		goto S
	}
	if o < B {
		o = o + 1
		goto R
	}
j:
	goto A
B:
	y = e
	goto C
D:
	z = y
	goto E
F:
	A = e
	goto G
H:
	B = A
	goto I
J:
	C = d
	goto K
L:
	D = C
	goto M
N:
	E = d
	goto O
P:
	F = E
	goto Q
}
func Fn2304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, W, b, k, X, Y, u, l, n, o, v, w, x, p, Z, d int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, q, N int32
	var c, e, f, O, aa, ab, r, P, j, ac, ad, ae, af, ag, ah, Q int32
	var R, ai, aj, S, T, U, g, ak, V, al, am, an, ao, h, ap, s int32
	var aq, ar, as, at, i, au int64
	_, _, _ = ad, ag, an
	t = 0
	W = m.G0
	b = W - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == t {
		goto d
	}
	X = Fn11261(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	u = l2
	l = 0
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if n != 0 {
		goto g
	}
h:
	s = 0
e:
	m.G0 = b + 48
	return s
d:
	s = -1
	goto e
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	ap = *(*int32)(unsafe.Add(a, uint32(b)+44))
	u = ap
	l = h
	goto f
i:
	g = Fn9490(m, c&-8+24)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	V = g + 16
	if c != 0 {
		goto j
	}
k:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(V+c))) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = Fn11308(m, am, b+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	h = c + f
	goto b
g:
	if n != 46 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+40))
	S = *(*int32)(unsafe.Add(a, uint32(b)+36))
	T = (S - 1) & l
	if T != 0 {
		goto m
	}
	U = 0
n:
	if aj != U+l {
		s = -1
		goto e
	}
	goto h
l:
	o = b + 44
	v = b + 40
	w = b + 36
	x = 0
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[35]))))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = d
	y = *(*int32)(unsafe.Add(a, uint32(v)))
	z = y & (d - 1)
	if z != 0 {
		goto o
	}
	A = x
p:
	*(*int32)(unsafe.Add(a, uint32(v))) = A + y
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(d) < uint32(B) {
		goto q
	}
	C = d
r:
	*(*int32)(unsafe.Add(a, uint32(w))) = C
	D = p + 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if 9 < uint32((E-48)&255) {
		goto s
	}
	F = E
	G = x
	H = D
t:
	I = 10
	J = 255
	K = 48
	L = G*I + F&J - K
	q = H + 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if uint32((N-K)&J) < uint32(I) {
		F = N
		G = L
		H = q
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	c = L
u:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	O = c*e + f
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	if uint32(ab) < uint32(O) {
		goto d
	}
	if uint32((n-65)&255) < 26 {
		h = O
		goto b
	}
	if base.B2i32(e == 1)&base.B2i32(2 <= uint32(c)) != 0 {
		goto i
	}
	if c == 0 {
		h = f
		goto b
	}
	r = f
	P = c
v:
	j = r + k
	switch e - 2 {
	case 0:
		goto w
	default:
	case 2:
		goto x
	case 6:
		goto y
	}
	at = int64(*(*uint8)(unsafe.Add(a, uint32(j))))
	i = at
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(i)
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = Fn11308(m, ac, b+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if e == 8 {
		goto z
	}
A:
	Q = e + r
	R = P - 1
	if R != 0 {
		r = Q
		P = R
		goto v
	}
	h = Q
	goto b
o:
	A = d - z
	goto p
q:
	C = B
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	c = 1
	goto u
y:
	as = *(*int64)(unsafe.Add(a, uint32(j)))
	i = as
	goto c
x:
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	i = ar
	goto c
w:
	aq = int64(*(*uint16)(unsafe.Add(a, uint32(j))))
	i = aq
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	au = int64(uint64(i) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(au)
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = Fn11308(m, af, b+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto A
m:
	U = S - T
	goto n
j:
	base.MemoryCopy(m, V, f+k, c)
	goto k
}
func Fn2310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var F, e, b, G, H, I, J, K, q, L, g, r, h, s, N, t int32
	var u, v, O, P, c, Q, R, k, S, w, T, U, l, V, x, W int32
	var X, Y, Z, y, aa, ab, ac, z, d, ad, n, ae, af, ag, ah, A int32
	var ai, o, aj, f, ak, B, C, i, j, D, al, am, p, an, ao, E int32
	var ap, aq, ar int32
	_ = W
	F = m.G0
	e = F - 1024
	m.G0 = e
	b = Fn11259(m, 25538200, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	if l5 == 0 {
		g = 0
		goto c
	}
	I = Fn28022(m, l2)
	a = m.M
	if I != l3 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, _consts[25]))
	q = Fn9269(m, l2, 8992232, 8, 0, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if q != 0 {
		g = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
b:
	m.G0 = e + 1024
	return
a:
	return
e:
	Fn9538(m, 1, 8697465, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if h != 0 {
		goto g
	}
	O = Fn9498(m, 1, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = O
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.T0[Q].(func(*base.Module, int32, int32))(m, c, l6)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if l5 != 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[ab].(func(*base.Module, int32, int32, int32))(m, c, l2, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	d = Fn9490(m, z&-8+24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	n = d + 16
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.T0[ae].(func(*base.Module, int32, int32))(m, n, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ag != 0 {
		goto k
	}
	A = c
l:
	Fn9443(m, A)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l4 != 0 {
		goto m
	}
	f = Fn9493(m, o, 2, 24)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o << 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	B = f + 16
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if C != 0 {
		goto n
	}
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(B+ap<<1))) = uint8(aq)
	Fn9443(m, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	goto b
f:
	Fn9538(m, 2, 8540610, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
g:
	s = Fn9498(m, 1, h+r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	t = 1
	u = h - s&(h-t)
	v = s + u
	*(*uint8)(unsafe.Add(a, uint32(v-t))) = uint8(u)
	c = v
	goto h
i:
	k = Fn9240(m, g, e, 1024)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if 0 < k {
		goto o
	}
	x = k
p:
	W = Fn9235(m, g, 3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= x {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Y != 0 {
		goto q
	}
	y = c
r:
	Fn9443(m, y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto b
o:
	w = k
s:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[T].(func(*base.Module, int32, int32, int32))(m, c, e, w)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = Fn9240(m, g, e, 1024)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if 0 < l {
		w = l
		goto s
	}
	x = l
	goto p
q:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c-1))))
	y = c - Z
	goto r
k:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c-1))))
	A = c - ah
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(n+o))) = uint8(aj)
	goto b
n:
	i = B
	j = n
	D = C
t:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(al)>>4))+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(am)
	p = 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an&15)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(i+p))) = uint8(ao)
	E = D - p
	if E != 0 {
		i = i + 2
		j = j + p
		D = E
		goto t
	}
	goto d
	goto d
}
func Fn2483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var x, b, h, y, c, d, z, k, A, B, l, n, e, C, o, D int32
	var E, p, q, F, f, G, r, s, t, H, g, I, J, i, K, L int32
	var j, N, O, u, P, Q, R, S, T, U, v, V, W, w, X, Y int32
	var Z, aa int32
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, _consts[37]))
	l = B
	n = 6
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	if l2 != 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, _consts[37]))
	p = E
	q = 6
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	F = *(*int32)(unsafe.Add(a, uint32(l5)))
	f = Fn9465(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	s = 4
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(f))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(t)+6)))
	if H&s == r {
		j = t
		goto b
	}
	g = Fn9474(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, g, J, int32(156))
	i = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if K&64 != 0 {
		j = g
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = L + 1
	j = g
b:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = 0
	Fn10039(m, j, N, O, b - -64, 4, b, u, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if Q != 0 {
		goto i
	}
j:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	switch T - 4 {
	case 0:
		goto k
	default:
	case 6:
		goto l
	}
c:
	Fn11805(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn11805(m, b+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn11805(m, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn11805(m, b+48)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.G0 = b + 80
	return
e:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = y - h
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
		goto m
	}
n:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(c+k))) = uint8(A)
	l = d
	n = 262
	goto f
a:
	return
m:
	base.MemoryCopy(m, k, h, c)
	goto n
g:
	e = Fn9490(m, l3&-8+24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	o = e + 16
	if l3 != 0 {
		goto o
	}
p:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+o))) = uint8(D)
	p = e
	q = 262
	goto h
o:
	base.MemoryCopy(m, o, l2, l3)
	goto p
i:
	Fn2485(m, b - -64, l1, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn11805(m, b - -64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(l5))) = w
	goto c
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+48))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if V != 4 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = W
	goto d
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+48))
	w = U
	goto d
}
func Fn2807(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, an, b, ao, N, O, ap, P, aq, l, ar, Q, R, as, S, at int32
	var n, T, U, au, w, x, y, z, av, A, V, W, aw, ax, X, o int32
	var ay, az, aA, aB, aC, aD, aE, aF, p, B, C, Y, D, d, e, E int32
	var aG, aH, Z, aa, ab, q, r, aI, aJ, aK, ac, c, aL, aM, ad, ae int32
	var s, af, F, aN, f, aO, ag, aP, G, aQ, aR, g, aS, aT, ah, t int32
	var H, aU, h, aV, ai, aW, I, aX, aY, i, J, aj, aZ, ak, u, K int32
	var a0, j, a1, al, a2, L, a3, a4, k, a5, a6, am, a7 int32
	_ = ay
	v = 0
	an = m.G0
	b = an - 16
	m.G0 = b
	Fn2376(m, v)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	O = 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ap != O {
		goto l
	}
	l = l0 + 48
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ar != 6 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if S != 0 {
		n = S
		goto i
	}
	at = *(*int32)(unsafe.Add(a, 12))
	A = at
	V = 0
n:
	if A != 0 {
		goto o
	}
	W = Fn2387(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn28022(m, W)
	a = m.M
	X = ax
	o = W
p:
	if 157 <= uint32(X) {
		goto q
	}
	aE = Fn11261(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aE
	p = 0
	B = 8689900
r:
	C = 0
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if Y == C {
		q = B
		r = C
		goto c
	}
	D = o + 1
	d = B
	e = Y
s:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if E == 0 {
		goto t
	}
	if e == E {
		goto j
	}
	aG = Fn27873(m, e)
	a = m.M
	aH = Fn27873(m, E)
	a = m.M
	if aG == aH {
		goto j
	}
	q = d
	r = e
c:
	aI = Fn27873(m, r)
	a = m.M
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aK = Fn27873(m, aJ)
	a = m.M
	if aI-aK != 0 {
		goto u
	}
	if p&131072 == 0 {
		goto b
	}
v:
	c = Fn2788(m, o, 8470767, b+12, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aM <= 0 {
		goto d
	}
	ad = c + 16
	ae = 9006626
	s = b + 8
	if ad != 0 {
		F = ad
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if af != 0 {
		F = af
		goto k
	}
	g = 0
e:
	aS = Fn28022(m, g)
	a = m.M
	Fn9598(m, l1, g, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ah = 9006626
	t = b + 8
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if H != 0 {
		goto w
	}
	i = 0
f:
	if i == 0 {
		goto x
	}
	J = i
y:
	aj = Fn28022(m, J)
	a = m.M
	if uint32(aj) < 2 {
		goto d
	}
	Fn9598(m, l1, J, aj)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ak = 9006626
	u = b + 8
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if K != 0 {
		goto z
	}
	k = 0
g:
	if k != 0 {
		J = k
		goto y
	}
d:
	if c == 0 {
		goto b
	}
x:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a5&64 != 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	am = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
h:
	Fn9530(m, x, w, 0, z, y)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
l:
	P = 1
	Fn9529(m, P, P)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	w = 0
	x = O
	y = v
	z = v
	goto h
i:
	T = 16
	U = *(*int32)(unsafe.Add(a, uint32(n)+12))
	au = Fn28022(m, n+T)
	a = m.M
	if U == au {
		A = U
		V = n
		goto n
	}
	w = 1
	x = 9
	y = l
	z = T
	goto h
m:
	Q = 1
	R = Fn9547(m, l, Q)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if R != 0 {
		n = R
		goto i
	}
	w = Q
	x = 9
	y = l
	z = 16
	goto h
o:
	X = A
	o = V + 16
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = 156
	ay = Fn11852(m, b+4, 0, 8518154, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2381(m, 1, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9443(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
A:
	q = aa
	r = C
	goto c
t:
	q = d
	r = e
	goto c
j:
	Z = 1
	aa = d + Z
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ab != 0 {
		D = D + Z
		d = aa
		e = ab
		goto s
	}
	goto A
u:
	ac = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[38])))
	if ac != 0 {
		p = p + 4
		B = ac
		goto r
	}
	goto v
k:
	aN = Fn28029(m, F, ae)
	a = m.M
	f = aN + F
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aO == 0 {
		goto B
	}
	aP = Fn28017(m, f, ae)
	a = m.M
	G = aP + f
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aQ != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	g = f
	goto e
B:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = ag
	g = ag
	goto e
C:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
	g = f
	goto e
w:
	aU = Fn28029(m, H, ah)
	a = m.M
	h = aU + H
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aV == 0 {
		goto D
	}
	aW = Fn28017(m, h, ah)
	a = m.M
	I = aW + h
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aX != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	i = h
	goto f
D:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	i = ai
	goto f
E:
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
	i = h
	goto f
z:
	a0 = Fn28029(m, K, ak)
	a = m.M
	j = a0 + K
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if a1 == 0 {
		goto F
	}
	a2 = Fn28017(m, j, ak)
	a = m.M
	L = a2 + j
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if a3 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	k = j
	goto g
F:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	k = al
	goto g
G:
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
	k = j
	goto g
}
func Fn2909(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, H, b, I, o, J, p, K, g, q, r, s, t, L, N, u int32
	var v, w, x, O, y, P, Q, k, l, R, S, c, T, z, U, V int32
	var W, h, X, A, i, B, C, Y, d, Z, aa, ab, D, E, F, ac int32
	var n, ad, e, ae, f, af, G, ag int32
	j = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	Fn2376(m, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -1
	o = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != o {
		goto f
	}
	g = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if q == 6 {
		goto g
	}
	if q == 4 {
		goto h
	}
	t = 1
	L = Fn9560(m, g, b+24, b+20, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto i
	}
	u = g
	v = t
	w = 9
	x = 28
j:
	Fn9530(m, w, v, 0, x, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	R = Fn2855(m, b+28, k, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == -1 {
		goto k
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(c) <= 55295 {
		goto l
	}
	if uint32(c) <= 65535 {
		goto m
	}
	if 1114111 < uint32(c) {
		h = 3796
		goto d
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[39]))))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+V<<1)+uint32(_consts[40]))))
	h = c&31 + W<<2
d:
	X = int32(*(*int16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[40]))))
	A = X >> 13
	if A == -4 {
		goto n
	}
	d = c + A
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Z != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto b
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = Q
	l = P
	goto c
g:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	k = y
	l = -1
	goto c
f:
	p = 1
	Fn9529(m, p, p)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	u = j
	v = j
	w = o
	x = 0
	goto j
h:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	k = r
	l = s
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
l:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[40]))))
	h = c&31 + T<<2
	goto d
m:
	if uint32(c) < 56320 {
		goto p
	}
	z = 0
q:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+z)+uint32(_consts[40]))))
	h = c&31 + U<<2
	goto d
p:
	z = 640
	goto q
n:
	i = -156
r:
	B = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[41])))
	C = B & 2097151
	if C == c {
		goto s
	}
	if C <= c {
		goto t
	}
u:
	d = c
	goto e
s:
	Y = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>19)&8188)+uint32(_consts[42])))
	d = Y & 2097151
	goto e
t:
	if i != 0 {
		i = i + 4
		goto r
	}
	goto u
o:
	if uint32(d) <= 127 {
		goto v
	}
	if uint32(d) <= 2047 {
		goto w
	}
	if uint32(d) <= 65535 {
		goto x
	}
	ab = int32(uint32(d)>>12)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ab)
	D = b + 17
	E = int32(uint32(d)>>18) | -16
	F = 3
y:
	ac = int32(uint32(d)>>6)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(E)
	n = F
z:
	ad = d&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b+15+n))) = uint8(ad)
	e = n + 1
A:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(e+(b+15)))) = uint8(ae)
	f = Fn9464(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	G = f + 16
	if e != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(e+G))) = uint8(ag)
	goto b
v:
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(d)
	e = 1
	goto A
w:
	aa = int32(uint32(d)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(aa)
	n = 1
	goto z
x:
	D = b + 16
	E = int32(uint32(d)>>12) | -32
	F = 2
	goto y
B:
	base.MemoryCopy(m, G, b+15, e)
	goto C
}
func Fn2961(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, i, u, v, w, x, b, j, d, e, y, z, A, B, C, D int32
	var E, F, G, f, k, l, c, n, H, I, J, g, o, K, L, N int32
	var O, P, h, p, q, r, s, Q, R int32
	var S, T, U, V, W, X int64
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t - 1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 0 {
		goto g
	}
	if b != 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if o == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	V = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = W
	X = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = X
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn2969(m, O, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = l1
j:
	p = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if p != 0 {
		goto k
	}
l:
	q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = h
	return j
f:
	u = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = u
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn2969(m, w, i)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return v
	}
a:
	return 0
b:
	return j
g:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if b == 0 {
		goto m
	}
	if e == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	S = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = U
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn2969(m, F, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = l1
o:
	k = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if k != 0 {
		goto p
	}
q:
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = f
	return j
m:
	if e != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn2969(m, A, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return j
r:
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l1 == y {
		goto s
	}
t:
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if z != l1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	goto t
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn2969(m, C, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = E
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = f
	goto q
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn2969(m, Q, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	goto c
u:
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = g
	if g == 0 {
		goto c
	}
	s = r
	goto e
h:
	c = b
v:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n != 0 {
		c = n
		goto v
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if c != b {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = g
	if g != 0 {
		s = l1
		goto e
	}
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn2969(m, K, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = N
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = h
	goto l
}
func Fn3069(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, w, J, e, x, d, y, f, z, A, K, B, C, L, N, g int32
	var h, i, j, O, D, P, E, k, l, n, o, Q, F, R, G, p int32
	var S, q, T, H, U, V, r, W, X, Y, Z, s, t, aa, ab, ac int32
	var ad, ae, I, af, ag, ah, c, ai int32
	var u, v float64
	b = l1
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w != 10 {
		goto i
	}
	Fn3072(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	I = Fn3071(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if I != 0 {
		b = I
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+52))
	return ah
d:
	Fn3072(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	return 0
b:
	return c
c:
	c = 12
	goto b
i:
	switch w - 1 {
	case 0:
		goto j
	default:
		goto c
	case 10:
		goto k
	case 11:
		goto l
	case 13:
		goto m
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aa|32 != 110 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ac = Fn3070(m, l0, l2, t+1, t+ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return ac
l:
	H = 12
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if U != 43 {
		c = H
		goto b
	}
	Fn3072(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	r = Fn3071(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if r == 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)+56))
	if Z != 1 {
		c = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	s = r
	goto e
m:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if S != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	v = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if base.F64_gt(v, float64(2.147483647e+09)) != 0 {
		q = 2147483647
		goto f
	}
	if base.F64_lt(v, float64(-2.147483648e+09)) != 0 {
		q = -2147483647
		goto f
	}
	q = base.I32_trunc_sat_f64_s(v)
f:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = q
	Fn3072(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return 0
j:
	x = 1
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = d + x
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if z&223 != 78 {
		goto o
	}
	B = y
	C = x
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = C
	L = Fn3070(m, l0, l2, B, f+d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return L
k:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if J != 0 {
		goto c
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if base.F64_gt(u, float64(2.147483647e+09)) != 0 {
		e = 2147483647
		goto g
	}
	if base.F64_lt(u, float64(-2.147483648e+09)) != 0 {
		e = -2147483647
		goto g
	}
	e = base.I32_trunc_sat_f64_s(u)
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	s = b + 32
	goto e
q:
	g = 12
	switch f - 3 {
	case 0:
		goto r
	case 1:
		goto s
	default:
		c = g
		goto b
	}
o:
	if z != 45 {
		goto q
	}
	A = 12
	if uint32(f) < 2 {
		c = A
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if K&223 != 78 {
		c = A
		goto b
	}
	B = d + 2
	C = -1
	goto p
a:
	return 0
s:
	l = d
	n = 20860254
	o = 3
t:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[43]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[43]))))
	if F != G {
		goto u
	}
	p = 1
	if o != 0 {
		l = l + p
		n = n + p
		o = o - p
		goto t
	}
u:
	if base.B2i32(F == G) == 0 {
		c = g
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = 2
	goto d
r:
	h = d
	i = 20860250
	j = 2
v:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[43]))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[43]))))
	if D != E {
		goto w
	}
	k = 1
	if j != 0 {
		h = h + k
		i = i + k
		j = j - k
		goto v
	}
w:
	if base.B2i32(D == E) == 0 {
		c = g
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = 4294967298
	goto d
n:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+52))
	return Y
}
func Fn3717(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.M
	var j, b, e, h, k, f, A, p, q, l, r, s, t, B, n, u int32
	var o, i, v, w, x, y, z, C, D, c, d, a int32
	if l1 == 0 {
		goto d
	}
	j = l0 + l1
	b = l0
	e = 0
e:
	h = b + 1
	k = int32(*(*uint8)(unsafe.Add(g, uint32(b))))
	switch k - 14 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	case 13:
		goto h
	}
	o = base.I32_extend8_s(k)
	if 1 < uint32(e-3) {
		goto c
	}
	if 93 < uint32((o-33)&255) {
		goto c
	}
	i = 0
	if h == j {
		a = i
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(g, uint32(b)+1)))
	if 93 < uint32((v-33)&255) {
		a = i
		goto a
	}
	w = b + 2
	x = k*94 + v
	y = x - 3135
	z = x - 3102
	if e == 3 {
		goto i
	}
	if 7243 < uint32(z) {
		a = i
		goto a
	}
	D = int32(*(*uint16)(unsafe.Add(g, uint32(y<<1)+uint32(_consts[44]))))
	if D == 0 {
		a = i
		goto a
	}
	c = w
	d = 4
b:
	if uint32(c) < uint32(j) {
		b = c
		e = d
		goto e
	}
	a = base.B2i32(d == 0)
a:
	return a
d:
	return 1
j:
	c = n
	d = 2
	goto b
g:
	u = 0
	if e == 5 {
		c = h
		d = u
		goto b
	}
	a = u
	goto a
f:
	if e != 0 {
		goto k
	}
	c = h
	d = 5
	goto b
h:
	f = 0
	if e == 5 {
		a = f
		goto a
	}
	if j-h < 2 {
		a = f
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(g, uint32(b)+1)))
	switch A - 36 {
	case 0:
		goto l
	default:
		a = f
		goto a
	case 4:
	}
	B = int32(*(*uint8)(unsafe.Add(g, uint32(b)+2)))
	n = b + 3
	switch B - 66 {
	case 0, 6:
		goto m
	default:
		a = f
		goto a
	case 7:
		goto j
	case 8:
		c = n
		d = 1
		goto b
	}
l:
	p = b + 3
	q = int32(*(*uint8)(unsafe.Add(g, uint32(b)+2)))
	if q&253 == 64 {
		goto n
	}
	if q != 40 {
		a = f
		goto a
	}
	if p == j {
		a = f
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(g, uint32(b)+3)))
	r = l + -64
	if 4 < uint32(r) {
		a = f
		goto a
	}
	if int32(1)<<(uint(r)%32)&21 == 0 {
		a = f
		goto a
	}
	if l == 68 {
		goto o
	}
	s = e
p:
	if l&253 == 64 {
		goto q
	}
	t = s
r:
	c = b + 4
	d = t
	goto b
n:
	c = p
	d = 3
	goto b
o:
	s = 4
	goto p
q:
	t = 3
	goto r
m:
	c = n
	d = 0
	goto b
k:
	return 0
c:
	if 0 <= o {
		goto s
	}
	if uint32((o+95)&255) <= 62 {
		c = h
		d = e
		goto b
	}
	return 0
i:
	if 7840 < uint32(z) {
		a = i
		goto a
	}
	C = int32(*(*uint16)(unsafe.Add(g, uint32(y<<1)+uint32(_consts[45]))))
	if C == 0 {
		a = i
		goto a
	}
	c = w
	d = 3
	goto b
s:
	c = h
	d = e
	goto b
}
func Fn3777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, t, i, b, d, j, l, c, u, D, E, F, q, v, w, x int32
	var y, z, r, s, A, B, e, G, C, f, n, g, h, k, o int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = p + t
	if t == 0 {
		goto g
	}
	if l3 == 0 {
		goto g
	}
	b = l2
	d = p
j:
	j = d + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if l == 126 {
		goto k
	}
	q = base.I32_extend8_s(l)
	v = 255
	w = (q - 33) & v
	if base.B2i32(8 < uint32(w))&base.B2i32(71 < uint32((q-48)&v)) != 0 {
		goto h
	}
	if uint32(i) <= uint32(j) {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l4)))
	if x != 1 {
		C = x
		goto i
	}
	y = -1
	if 93 < uint32(w) {
		e = y
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 93 < uint32((z-33)&255) {
		e = y
		goto b
	}
	r = l*192 + z
	switch r - 6372 {
	case 0:
		e = 12539
		goto b
	default:
	case 6:
		goto l
	case 8:
		goto m
	}
	s = r - 192
	if s&32736 == 7200 {
		goto c
	}
	if uint32(s-6368) < 11 {
		goto c
	}
	A = r - 128
	if A == 6499 {
		goto c
	}
	if uint32(s-7547) < 10 {
		goto c
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[46]))))
	if B != 0 {
		e = B
		goto b
	}
c:
	e = -1
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	n = d + 2
d:
	g = n
	h = b + 4
e:
	if uint32(i) <= uint32(g) {
		k = g
		o = h
		goto f
	}
	if uint32(h) < uint32(l2+l3<<2) {
		b = h
		d = g
		goto j
	}
	k = g
	o = h
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l1))) = i - k
	return (o - l2) >> 2
g:
	k = p
	o = l2
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	n = f
	goto d
k:
	if j == i {
		goto n
	}
	c = d + 2
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch u - 123 {
	case 0:
		goto o
	case 1:
		f = c
		goto a
	case 2:
		goto p
	case 3:
		goto q
	default:
	}
	if u == 10 {
		g = c
		h = b
		goto e
	}
	f = c
	goto a
n:
	k = i
	o = b
	goto f
q:
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	if F != 0 {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 126
	n = c
	goto d
o:
	E = *(*int32)(unsafe.Add(a, uint32(l4)))
	if E != 0 {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	g = c
	h = b
	goto e
p:
	D = *(*int32)(unsafe.Add(a, uint32(l4)))
	if D != 1 {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	g = c
	h = b
	goto e
i:
	if C != 0 {
		f = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	n = j
	goto d
h:
	if q < 0 {
		f = j
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l4)))
	C = G
	goto i
m:
	e = 8741
	goto b
l:
	e = 8213
	goto b
}
func Fn3996(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, s, b, t, u, v, h, w, x, y, d, e, z, A, B, C int32
	var D, E, F, c, f, G, H, I, J, i, K, L, N, O, P, j int32
	var k, Q, R, S, T, U, V, W, X, l, Y, Z, aa, ab, ac, n int32
	var ad, ae, af, ag, ah, o, ai, aj, ak, al, am, p, an, ao, ap, aq int32
	var ar, as, q, at, au, av, aw, ax, ay, az, r, aA, aB, aC, aD, aE int32
	_ = N
	g = 0
	s = m.G0
	b = s - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	v = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 68
	if u == 8 {
		goto e
	}
	h = g
f:
	w = Fn9566(m, t, h, 8556841, b+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(C) <= 1 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J != 0 {
		goto j
	}
	j = f
k:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	S = *(*int32)(unsafe.Add(a, uint32(k)+856))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, k, Q, R)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(q)+856))
	au = *(*int32)(unsafe.Add(a, uint32(at)+132))
	av = m.T0[au].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto c
	}
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if ax&4 == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+856))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+136))
	aC = m.T0[aB].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn4100(m, ay, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 80
	return
e:
	h = l0 + 16
	goto f
a:
	return
g:
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	Fn11878(m, 0, 8916315, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
i:
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	Fn11878(m, 0, 8895217, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
j:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(i)+856))
	L = *(*int32)(unsafe.Add(a, uint32(K)+140))
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, i, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	j = P
	goto k
l:
	W = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if W&1 == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+856))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+68))
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+856))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+76))
	af = m.T0[ae].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+856))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+68))
	ak = m.T0[aj].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(p)+856))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+72))
	ap = m.T0[ao].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn4099(m, af, ak, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn3998(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, t, b, u, v, w, l, x, y, z, f, h, A, B, C, D int32
	var E, F, G, n, H, I, J, K, o, c, L, N, O, p, q, P int32
	var Q, R, S, i, T, U, g, V, W, e, X, Y, d, Z, r, s int32
	var aa, ab, j int32
	k = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	w = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 68
	if v == 8 {
		goto e
	}
	l = k
f:
	x = Fn9566(m, u, l, 8556841, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(z)))
	h = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if h == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(D) <= 1 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if H == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = Fn9493(m, 2, o, 24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 39
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o<<1 + 2
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(O)))
	q = c + 17
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	R = *(*int32)(unsafe.Add(a, uint32(p)+856))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, q, P, Q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 39
	*(*uint16)(unsafe.Add(a, uint32(i+q))) = uint16(U)
	g = i + 2
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if V&64 != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W != 1 {
		goto c
	}
	e = Fn9495(m, c, 1, g, 24)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Y & -513
	j = e
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
b:
	m.G0 = b + 80
	return
e:
	l = l0 + 16
	goto f
a:
	return
g:
	A = *(*int32)(unsafe.Add(a, uint32(f)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	Fn11878(m, 0, 8916315, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
h:
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
i:
	I = *(*int32)(unsafe.Add(a, uint32(f)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	Fn11878(m, 0, 8895217, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
c:
	d = Fn9490(m, g&-8+24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	r = i + 3
	if r != 0 {
		goto j
	}
k:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aa&64 != 0 {
		j = d
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ab - 1
	j = d
	goto d
j:
	s = 16
	base.MemoryCopy(m, d+s, c+s, r)
	goto k
}
func Fn4012(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, c, h, d, f, i, s, j, t, u, v, e, g int32
	var w, x, y, z, A, B, C, D, k, E, F, G, H, I, J, l int32
	var n, o, K, L, N, O, P, Q, R, S, T, U, V int32
	_ = R
	p = m.G0
	b = p - 160
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	c = b + 128
	h = 4
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = c | h
	d = b + 96
	*(*int32)(unsafe.Add(a, uint32(b+68))) = d | h
	f = 8
	*(*int32)(unsafe.Add(a, uint32(b+72))) = c | f
	*(*int32)(unsafe.Add(a, uint32(b+76))) = d | f
	i = 12
	*(*int32)(unsafe.Add(a, uint32(b+80))) = c | i
	*(*int32)(unsafe.Add(a, uint32(b+84))) = d | i
	*(*int32)(unsafe.Add(a, uint32(b+88))) = b + 144
	*(*int32)(unsafe.Add(a, uint32(b+92))) = b + 112
	s = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 156
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	if r == f {
		goto c
	}
	j = 0
d:
	t = Fn9566(m, q, j, 9288952, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+156))
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	g = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if g == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if z == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	k = *(*int32)(unsafe.Add(a, uint32(D)))
	if k != 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	Fn11878(m, 0, 8895217, b+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	m.G0 = b + 160
	return
c:
	j = l0 + 16
	goto d
a:
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	Fn11878(m, 0, 8916315, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto h
	}
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto j
	}
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto l
	}
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto n
	}
o:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I != 0 {
		goto p
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l
	n = l
q:
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+128))
	L = *(*int32)(unsafe.Add(a, uint32(b)+132))
	N = *(*int32)(unsafe.Add(a, uint32(b)+136))
	O = *(*int32)(unsafe.Add(a, uint32(b)+140))
	P = *(*int32)(unsafe.Add(a, uint32(o)+856))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+184))
	R = m.T0[Q].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, o, K, L, N, O, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	goto o
p:
	J = *(*int32)(unsafe.Add(a, uint32(b)+144))
	n = J
	goto q
}
func Fn4189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var z, A, n, B, C, o, D, b, p, E, q, F, G, r, d, g int32
	var h, H, I, s, e, J, c, i, K, f, L, t, N, O, l, j int32
	var P, u, k, v, Q, w, R, x, S, T, y, U, V, W, X int32
	z = m.G0
	m.G0 = z - 32
	A = m.G0
	if A < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l4
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n&8 != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if uint32(p) <= uint32(b) {
		goto f
	}
g:
	q = *(*int32)(unsafe.Add(a, _consts[49]))
	F = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if uint32(F) <= uint32(b) {
		goto h
	}
i:
	if b != 0 {
		goto j
	}
	d = 0
k:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n&4 != 0 {
		goto l
	}
	if g == 0 {
		goto a
	}
	e = d
m:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if J != 0 {
		goto n
	}
o:
	y = e + 24
	if uint32(y) < uint32(d+g*24) {
		e = y
		goto m
	}
a:
	X = m.G0
	m.G0 = X + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	B = *(*int32)(unsafe.Add(a, _consts[49]))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if C != 0 {
		goto p
	}
	o = B + 100
q:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o - D<<2
	goto a
p:
	o = 22753756
	goto q
r:
	Fn4241(m, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn12165(m, V, -1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(b) <= uint32(p+E) {
		goto a
	}
	goto g
h:
	G = *(*int32)(unsafe.Add(a, uint32(q)+132))
	if uint32(b) < uint32(G) {
		goto a
	}
	goto i
j:
	r = l2 + b
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	d = r
	goto k
l:
	if g == 0 {
		goto a
	}
	h = d
s:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if H != 0 {
		goto t
	}
u:
	s = h + 16
	if uint32(s) < uint32(d+g<<4) {
		h = s
		goto s
	}
	goto a
t:
	m.T0[l3].(func(*base.Module, int32, int32, int32))(m, h, l1, l2)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto u
	}
b:
	return
n:
	c = e + 20
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto c
	}
	if i&1 != 0 {
		goto v
	}
	k = i + l2
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	v = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if Q == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v | 64
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = R & -257
x:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = S & -33
c:
	m.T0[l3].(func(*base.Module, int32, int32, int32))(m, e, l1, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto o
v:
	K = *(*int32)(unsafe.Add(a, _consts[52]))
	f = K + i&-2
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if L != 0 {
		goto y
	}
	t = Fn4243(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if f == t {
		goto z
	}
	u = t
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	goto c
z:
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	l = O + 17
	j = Fn4227(m, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if j == 0 {
		goto r
	}
	if l != 0 {
		goto B
	}
C:
	*(*int64)(unsafe.Add(a, uint32(j))) = 2018634629121
	u = j
	goto A
B:
	base.MemoryCopy(m, j, f, l)
	goto C
w:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v | 320
	goto x
}
func Fn4659(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, s, Q, e, R, f, c, S, T, g, U, t, V, k, l, u int32
	var v, w, h, x, i, y, W, n, X, Y, Z, o, aa, ab, z, ac int32
	var ad, A, ae, b, B, af, p, ag, ah, j, ai, aj, C, ak, D, E int32
	var al, am, F, an, G, ao, ap, aq, ar, as, H, at, au, av, q, aw int32
	var I, ax, d, J, K, L, N, ay, az, aA, O, aB, r int32
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != 2 {
		goto k
	}
	f = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[53]))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S == 8 {
		goto l
	}
	n = c
m:
	if n == 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9530(m, 3, 1, Y+16, 0, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return
k:
	s = 2
	Fn9529(m, s, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = 0
	Fn9530(m, 1, e, e, e, e)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		return
	}
a:
	return
b:
	o = l0 - -64
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa == 6 {
		goto o
	}
	z = Fn9547(m, o, 2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if z != 0 {
		A = z
		goto f
	}
	Fn9530(m, 9, 2, 0, 4, o)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return
l:
	if c == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if g == c {
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if U&1 != 0 {
		goto p
	}
	w = g
q:
	h = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = base.B2i32(h == c)
	if h == c {
		i = x
		goto c
	}
	if h != 0 {
		w = h
		goto q
	}
	i = x
c:
	y = i
r:
	if y != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[53]))
	n = W
	goto m
p:
	t = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if t == 0 {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+288))
	k = V
	l = t - 1
t:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	v = base.B2i32(u == c)
	if u == c {
		i = v
		goto c
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto t
	}
	i = v
	goto c
s:
	y = 0
	goto r
n:
	Fn9530(m, 9, 1, 0, 18, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return
f:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	b = *(*int32)(unsafe.Add(a, uint32(ae-16)))
	if b == 0 {
		goto u
	}
	p = 0
	if b == p {
		j = p
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if ag == 1 {
		j = p
		goto g
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+275)))
	j = ah
g:
	if j != 0 {
		goto h
	}
	ai = Fn27191(m, b, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != -1 {
		goto h
	}
	C = 0
	Fn8929(m, C, 8, 8854349, C)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
o:
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	A = ab
	goto f
u:
	B = 0
	Fn11878(m, B, 8916859, B)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return
h:
	D = A + 16
	E = Fn27163(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if E != 0 {
		goto v
	}
w:
	G = Fn27150(m, b, D)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if j != 0 {
		goto x
	}
	if G != 0 {
		goto d
	}
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if ar&2 == 0 {
		goto i
	}
	if b == 0 {
		goto y
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+256))
	H = as
z:
	if H == 0 {
		goto i
	}
	Fn27129(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
i:
	au = Fn27150(m, b, D)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
v:
	Fn27143(m, E)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	F = 0
	Fn8929(m, F, 8, 9107476, F)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto w
e:
	switch r + 1 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return
x:
	if G == 0 {
		goto C
	}
	ap = Fn27193(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	r = ap
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
d:
	q = Fn27193(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	switch q + 1 {
	case 0:
		goto D
	case 1:
		goto j
	default:
	}
	I = 10000
	ax = m.G0
	d = ax - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	J = 1000000
	K = base.I32_div_u_s(I, J)
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(K)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = (I - K*J) * 1000
	L = Fn27774(m, d)
	a = m.M
	if L != 0 {
		goto E
	}
F:
	m.G0 = d + 16
	goto d
y:
	H = 1
	goto z
j:
	az = Fn27191(m, b, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		r = q
		goto e
	}
	O = 0
	Fn8929(m, O, 8, 8854391, O)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	r = q
	goto e
D:
	N = 0
	Fn8929(m, N, 8, 8610164, N)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto j
E:
	*(*int32)(unsafe.Add(a, _consts[26])) = L
	goto F
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
}
func Fn4665(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, v, H, f, I, g, c, J, K, h, L, w, N, n, o int32
	var x, y, z, i, A, j, B, O, p, P, Q, R, q, S, T, U int32
	var V, C, W, X, e, D, Y, Z, aa, ab, ac, d, ad, ae, af, ag int32
	var ah, ai, aj, ak, r, E, k, al, am, an, s, ao, ap, aq, ar, as int32
	var at, au, av, t, F, l, aw, ax, ay, u, az, aA, aB int32
	var aC, aD float64
	_ = ab
	G = m.G0
	b = G - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(v-3) <= 4294967293 {
		goto j
	}
	g = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[53]))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 8 {
		goto k
	}
	p = c
l:
	if p == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn9530(m, 3, 1, Q+16, 0, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
j:
	Fn9529(m, 1, 2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = 0
	Fn9530(m, 1, f, f, f, f)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto b
	}
a:
	return
c:
	if v == 1 {
		goto d
	}
	q = l0 - -64
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if S == 4 {
		goto n
	}
	U = Fn9553(m, q, b+12, 2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto d
	}
	C = 0
	Fn9530(m, 9, 2, C, C, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
k:
	if c == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if h == c {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if L&1 != 0 {
		goto o
	}
	z = h
p:
	i = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(i == c)
	if i == c {
		j = A
		goto e
	}
	if i != 0 {
		z = i
		goto p
	}
	j = A
e:
	B = j
q:
	if B != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[53]))
	p = O
	goto l
o:
	w = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if w == 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+288))
	n = N
	o = w - 1
s:
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	y = base.B2i32(x == c)
	if x == c {
		j = y
		goto e
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto s
	}
	j = y
	goto e
r:
	B = 0
	goto q
m:
	Fn9530(m, 9, 1, 0, 18, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
d:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	e = *(*int32)(unsafe.Add(a, uint32(X-16)))
	if e == 0 {
		goto t
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if Z&3 == 0 {
		goto u
	}
	ab = Fn27161(m, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = Fn27173(m, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if d == 0 {
		goto v
	}
	ae = Fn11261(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if ag&2 == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn9589(m, l1, 0, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn9585(m, l1, 1, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	r = 0
	if e == r {
		s = r
		goto g
	}
	E = e + 580
w:
	k = *(*int32)(unsafe.Add(a, uint32(E)))
	if k == 0 {
		s = r
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+4))
	am = Fn28015(m, al, 8669135)
	a = m.M
	if am != 0 {
		E = k
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)+8))
	s = an
g:
	aC = Fn11789(m, s, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if base.F64_ge(aC, float64(9)) == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn9589(m, l1, 2, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
f:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if ar&1 == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn9582(m, l1, 8849590, 7, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn9577(m, l1, 8891283, 3, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	t = 0
	if e == t {
		u = t
		goto i
	}
	F = e + 580
x:
	l = *(*int32)(unsafe.Add(a, uint32(F)))
	if l == 0 {
		u = t
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ax = Fn28015(m, aw, 8669135)
	a = m.M
	if ax != 0 {
		F = l
		goto x
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)+8))
	u = ay
i:
	aD = Fn11789(m, u, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if base.F64_ge(aD, float64(9)) == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn9582(m, l1, 8938281, 7, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
h:
	Fn28045(m, d)
	a = m.M
	goto b
n:
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	goto d
t:
	D = 0
	Fn11878(m, D, 8916859, D)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
u:
	Fn9538(m, 2, 9090969, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4674(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, c, r, J, d, K, e, b, L, N, f, O, s, P, j, k int32
	var t, u, v, g, w, h, x, Q, l, R, S, T, n, U, y, z int32
	var V, A, i, B, W, X, o, C, Y, Z, p, aa, ab, ac, ad, D int32
	var ae, af, ag, ah, ai, aj, q, E, ak, al, am, F, an, ao, ap, aq int32
	var ar, as, at, au, G, H, av int32
	I = m.G0
	c = I - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(r-5) <= 4294967293 {
		goto i
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[53]))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 8 {
		goto j
	}
	l = b
k:
	if l == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9530(m, 3, 1, S+16, 0, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
i:
	Fn9529(m, 3, 4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		goto b
	}
a:
	return
c:
	n = l0 - -64
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if U != 6 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if A != 0 {
		i = A
		goto f
	}
	o = 0
n:
	C = l0 + 80
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if Y != 7 {
		goto o
	}
	if r == 3 {
		goto d
	}
	p = l0 + 96
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aa == 4 {
		goto p
	}
	ac = Fn9553(m, p, c+12, 4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto d
	}
	D = 0
	Fn9530(m, 9, 4, D, D, p)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
j:
	if b == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if f == b {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if O&1 != 0 {
		goto q
	}
	v = f
r:
	g = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.B2i32(g == b)
	if g == b {
		h = w
		goto e
	}
	if g != 0 {
		v = g
		goto r
	}
	h = w
e:
	x = h
s:
	if x != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[53]))
	l = Q
	goto k
q:
	s = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if s == 0 {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+288))
	j = P
	k = s - 1
u:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	u = base.B2i32(t == b)
	if t == b {
		h = u
		goto e
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto u
	}
	h = u
	goto e
t:
	x = 0
	goto s
l:
	Fn9530(m, 9, 1, 0, 18, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
g:
	Fn9530(m, 9, G, 0, H, n)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
f:
	B = 16
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = Fn28022(m, i+B)
	a = m.M
	if W == X {
		o = i
		goto n
	}
	G = 2
	H = B
	goto g
m:
	y = 2
	z = Fn9547(m, n, y)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if z != 0 {
		i = z
		goto f
	}
	G = y
	H = 16
	goto g
o:
	Fn9530(m, 9, 3, 0, 6, C)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
d:
	af = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if af == 0 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ah&-15 != 0 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(aj-16)))
	if q == 0 {
		goto x
	}
	al = Fn4675(m, q)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto y
	}
h:
	ao = Fn11261(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ao
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = Fn4672(m, q, o, C, l1, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != -1 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11322(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	goto d
v:
	Fn9543(m, 2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
w:
	Fn9538(m, 4, 9081942, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
x:
	E = 0
	Fn11878(m, E, 8916859, E)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
y:
	F = 0
	Fn8929(m, F, 8, 8654617, F)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn5003(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, V, b, s, W, t, X, u, v, w, k, Y, x, y, Z, aa int32
	var z, A, B, C, ab, ac, c, D, ad, d, ae, e, af, ag, ah, ai int32
	var l, E, F, G, H, I, J, K, g, n, f, h, o, L, p, N int32
	var aj, ak, al, am, an, ao, O, P int32
	var q, Q, R, i, j, S, T, ap, U int64
	r = 0
	V = m.G0
	b = V - 32
	m.G0 = b
	s = 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if W != s {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u-12)))
	w = *(*int32)(unsafe.Add(a, uint32(u-16)))
	k = l0 + 48
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y == 4 {
		goto g
	}
	y = 1
	Z = Fn9553(m, k, b+28, y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto h
	}
	z = y
	A = k
	B = 9
i:
	C = 0
	Fn9530(m, B, z, C, C, A)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	D = 0
	if c <= D {
		goto j
	}
	d = Fn9490(m, c&2147483640+24)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	if 8 <= uint32(c) {
		goto k
	}
	G = D
	Q = 0
	H = r
l:
	I = G
	R = Q
	J = H
	K = 1
m:
	g = I
	n = K
	i = R
	f = J
d:
	if n == 0 {
		goto n
	}
	if uint32(g) < uint32(c) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(c+d)+16)) = uint8(ao)
	goto b
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = ac
	goto c
f:
	t = 1
	Fn9529(m, t, t)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		z = 0
		A = r
		B = s
		goto i
	}
a:
	return
g:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	c = x
	goto c
j:
	Fn9538(m, 1, 9213396, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
k:
	e = 0
p:
	af = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.T0[af].(func(*base.Module, int32, int32))(m, b+8, v)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[55]))
	if ah != 0 {
		goto q
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l != 8 {
		goto r
	}
	E = 16
	*(*int64)(unsafe.Add(a, uint32(e+d+E))) = q
	F = e + 8
	if uint32(e+E) <= uint32(c) {
		e = F
		goto p
	}
	G = F
	Q = q
	H = l
	goto l
q:
	Fn9443(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
r:
	I = e
	R = q
	J = l
	K = 0
	goto m
e:
	g = O
	n = 1
	i = U
	f = P
	goto d
n:
	if f == 0 {
		O = g
		U = i
		P = f
		goto e
	}
	h = g
	j = i
	o = f
s:
	*(*uint8)(unsafe.Add(a, uint32(d+16+h))) = uint8(j)
	L = h + 1
	if uint32(c) <= uint32(L) {
		T = j
		N = o
		goto t
	}
	S = int64(uint64(j) >> 8)
	p = o - 1
	if p != 0 {
		h = L
		j = S
		o = p
		goto s
	}
	T = S
	N = p
t:
	O = h + 1
	U = T
	P = N
	goto e
u:
	n = 0
	i = ap
	f = al
	goto d
o:
	aj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.T0[aj].(func(*base.Module, int32, int32))(m, b+8, v)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+8))
	am = *(*int32)(unsafe.Add(a, _consts[55]))
	if am == 0 {
		goto u
	}
	Fn9443(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, Q, b, o, w, R, p, S, T, x, y, U, z, q, A, B int32
	var C, V, D, e, E, W, X, g, Y, r, F, G, H, Z, s, t int32
	var f, d, u, v, aa, ab, ac, ad, ae, af, I, ag, ah, h, J, ai int32
	var aj, K, L, ak, al, i, N, am, an, O, ao, ap, j, k, l, n int32
	var aq, P int32
	c = 0
	Q = m.G0
	b = Q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o-4) <= 4294967292 {
		goto h
	}
	p = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S == 6 {
		goto i
	}
	x = 1
	y = Fn9547(m, p, x)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if y != 0 {
		z = y
		goto c
	}
	j = p
	k = 4
	l = 9
	n = x
b:
	Fn9530(m, l, n, 0, k, j)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	P = -1
j:
	m.G0 = b + 16
	return P
h:
	w = 1
	Fn9529(m, w, 3)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		j = c
		k = c
		l = w
		n = c
		goto b
	}
a:
	return 0
c:
	q = 1
	if o == q {
		goto k
	}
	A = l0 - -64
	B = 9
	C = 6
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if V != 7 {
		goto l
	}
	D = 3
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	if o != D {
		goto m
	}
	E = l0 + 80
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if W != 7 {
		j = E
		k = C
		l = B
		n = D
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	g = X
n:
	if e != 0 {
		goto o
	}
	r = 2
p:
	F = 0
	G = base.B2i32(e == F)
	if g == F {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+24))
	s = r
	t = G
	f = g
	d = e
	u = 0
	v = Z
d:
	aa = Fn28022(m, l2)
	a = m.M
	Fn5445(m, b, s+v, l2, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn5484(m, b, z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if t != 0 {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Fn5481(m, b, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if I == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = ah
	J = I
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if ai != 0 {
		goto t
	}
u:
	K = J - 1
	if K != 0 {
		h = h + (ag<<1&8 ^ 24)
		J = K
		goto s
	}
e:
	if u != 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if L == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = *(*int32)(unsafe.Add(a, uint32(f)+16))
	i = al
	N = L
v:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if am != 0 {
		goto w
	}
g:
	O = N - 1
	if O != 0 {
		i = i + (ak<<1&8 ^ 24)
		N = O
		goto v
	}
f:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ap
	P = 0
	goto j
i:
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	z = T
	goto c
k:
	s = 2
	t = 1
	f = c
	d = c
	u = q
	v = 0
	goto d
l:
	j = A
	k = C
	l = B
	n = 2
	goto b
m:
	g = 0
	goto n
o:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+24))
	r = Y + 2
	goto p
q:
	H = 0
	s = r
	t = G
	f = H
	d = e
	u = q
	v = H
	goto d
r:
	Fn5481(m, b, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto e
t:
	Fn5487(m, b, h, l1, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto u
w:
	Fn5483(m, b, i, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn5379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, L, b, u, j, N, g, O, P, v, w, Q, k, R, l, n int32
	var o, p, S, q, x, e, y, T, U, z, A, V, W, r, B, X int32
	var C, D, h, c, E, Y, Z, aa, i, F, G, H, ab, ac, I, ad int32
	var ae, af, J, ag, ah, s, t, ai, K, aj, ak, f int32
	d = 0
	L = m.G0
	b = L - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	u = 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j) <= uint32(u) {
		goto g
	}
	g = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 6 {
		goto h
	}
	v = 1
	w = Fn9547(m, g, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if w != 0 {
		k = w
		goto d
	}
	l = g
	n = 9
	o = 4
	p = v
e:
	Fn9530(m, n, p, 0, o, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = -1
b:
	m.G0 = b + 16
	return f
i:
	q = l0 - -64
	x = 1
	e = j - x
	if e == x {
		goto j
	}
	if e&1 != 0 {
		f = -1
		goto b
	}
	Fn5445(m, b, e|1, 9029077, 4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn5486(m, b, k, l1, l4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if e <= 0 {
		goto c
	}
	s = 0
	t = q
k:
	Fn5483(m, b, t, (0-s&1)&l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	K = s + 1
	if e != K {
		s = K
		t = t + 16
		goto k
	}
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ak
	f = 0
	goto b
g:
	Fn9529(m, 2, -1)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		l = d
		n = u
		o = d
		p = d
		goto e
	}
a:
	return 0
d:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if R&8 == 0 {
		goto i
	}
	l = g
	n = 10
	o = d
	p = j
	goto e
h:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	k = P
	goto d
j:
	y = -1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if T != 7 {
		f = y
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	z = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if z == 0 {
		f = y
		goto b
	}
	A = 1
	Fn5445(m, b, z<<(uint(A)%32)|A, 9029077, 4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn5486(m, b, k, l1, l4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	B = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if B == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)+16))
	C = 0
	D = C
	h = C
	c = X
	E = B
l:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if Y&4 != 0 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = Z
	F = h
	G = aa
	H = c + 24
n:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch ab {
	case 0:
		goto o
	default:
		I = c
	case 10:
		goto p
	}
q:
	if i == 0 {
		goto r
	}
	Fn5484(m, b, i)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
f:
	Fn5483(m, b, I, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
o:
	J = E - 1
	if J != 0 {
		D = i
		h = F
		c = H
		E = J
		goto l
	}
	goto c
m:
	i = D
	F = h + 1
	G = h
	H = c + 16
	goto n
p:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	I = ac + 8
	goto q
r:
	Fn5481(m, b, G)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn5611(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, x, j, y, z, k, A, B, c, d, C, D, E int32
	var e, f, F, l, G, H, I, J, g, h, i, n, K, L, N, O int32
	var o, P, Q, p, R, S, q, T, r, U, V, W, s, X, t, Y int32
	var Z int32
	_ = L
	u = m.G0
	b = u - 96
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	x = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	if w == 8 {
		goto e
	}
	j = 0
f:
	y = Fn9566(m, v, j, 8556841, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if A == 8 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 96
	return
e:
	j = l0 + 16
	goto f
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	d = Fn9464(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1398359371
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = Fn9490(m, e&-8+24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	l = f + 16
	if e != 0 {
		goto k
	}
l:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(e+l))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	H = Fn11261(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < J {
		goto m
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	r = T - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if W == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	t = X - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
h:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	c = *(*int32)(unsafe.Add(a, uint32(B-8)))
	if c != 0 {
		goto j
	}
	goto i
k:
	base.MemoryCopy(m, l, E, e)
	goto l
m:
	g = 0
	h = g
	i = g
	n = g
n:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = Fn10036(m, K+h, b+56, b+80, 1, b+32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(O+i)))
	P = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn9584(m, l1, o+16, P, b+80)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	p = n + 1
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if p < R {
		h = h + 16
		i = i + 4
		n = p
		goto n
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if S == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn6213(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, af, z, h, A, i, B, ag, ah, C, ai, aj, D, ak, E, F int32
	var al, am, j, G, c, an, H, ao, q, r, I, J, K, k, L, l int32
	var N, d, ap, aq, O, ar, P, as, at, e, b, Q, R, f, S, au int32
	var T, U, av, aw, s, t, ax, V, u, W, n, o, ay, X, az, aA int32
	var Y, v, Z, w, p, aB, g, aC, aD, aE, aF, aa, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, x, aQ, ab, ac, ad, ae, aR int32
	_, _, _, _ = av, aE, aH, aL
	y = 0
	af = m.G0
	z = 16
	h = af - z
	m.G0 = h
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(A-z)))
	if i == y {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aj != 2 {
		goto m
	}
	F = l0 + 48
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if al != 8 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	j = *(*int32)(unsafe.Add(a, uint32(am)+16))
	G = A - 12
	c = *(*int32)(unsafe.Add(a, uint32(G)))
	if j == c {
		goto g
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if an&1 != 0 {
		goto o
	}
	K = j
p:
	k = *(*int32)(unsafe.Add(a, uint32(K)+8))
	L = base.B2i32(k == c)
	if k == c {
		l = L
		goto c
	}
	if k != 0 {
		K = k
		goto p
	}
	l = L
c:
	N = l
q:
	if N != 0 {
		goto g
	}
	d = Fn10026(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	Fn11872(m, 8192, 8911809, h)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if O&64 != 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	P = ar - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto d
	}
	if O&128 != 0 {
		goto r
	}
	Fn9443(m, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
d:
	at = *(*int32)(unsafe.Add(a, _consts[55]))
	if at != 0 {
		goto b
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	b = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = l0 - -64
	R = *(*int32)(unsafe.Add(a, uint32(G)))
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	S = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if R != S {
		goto s
	}
	if e == 0 {
		goto e
	}
	g = e
h:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aC&16 != 0 {
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if aa == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if aG != 0 {
		goto u
	}
e:
	aH = 25638380
	aI = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = R
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+24))
	aL = m.T0[aK].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, b, Q, i+8)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = aI
b:
	m.G0 = h + 16
	return
l:
	B = *(*int32)(unsafe.Add(a, _consts[55]))
	if B != 0 {
		goto v
	}
w:
	C = 0
	Fn11878(m, C, 8491231, C)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
v:
	ag = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ah = *(*int32)(unsafe.Add(a, _consts[58]))
	if ag == ah {
		goto b
	}
	goto w
a:
	return
i:
	Fn9530(m, ab, ac, 0, ad, ae)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
m:
	D = 2
	Fn9529(m, D, D)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	E = 0
	ab = 1
	ac = E
	ad = E
	ae = y
	goto i
n:
	ab = 9
	ac = 1
	ad = 18
	ae = F
	goto i
o:
	H = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if H == 0 {
		goto x
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)+288))
	q = ao
	r = H - 1
y:
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	J = base.B2i32(I == c)
	if I == c {
		l = J
		goto c
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto y
	}
	l = J
	goto c
x:
	N = 0
	goto q
r:
	Fn28045(m, d)
	a = m.M
	goto d
u:
	aN = Fn11578(m, g, 1, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	x = 0
	Fn10039(m, aN, f, aP, x, 1, Q, x, x)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
s:
	if e != 0 {
		goto z
	}
A:
	T = S + 88
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U == 0 {
		goto B
	}
	s = U
C:
	t = *(*int32)(unsafe.Add(a, uint32(T)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = *(*int32)(unsafe.Add(a, uint32(t+(ax|s)<<2)))
	if V == -1 {
		goto D
	}
	u = V + t
	W = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if W == b {
		w = u
		goto j
	}
	n = u
	o = W
E:
	ay = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ay != s {
		goto f
	}
	if o == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if X != az {
		goto f
	}
	aA = Fn28009(m, o+16, b+16, X)
	a = m.M
	if aA == 0 {
		w = n
		goto j
	}
f:
	Y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if Y == -1 {
		goto F
	}
	v = Y + t
	Z = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if Z != b {
		n = v
		o = Z
		goto E
	}
	w = v
j:
	p = w
k:
	if p == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	g = aB
	goto h
z:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if au&4 != 0 {
		g = e
		goto h
	}
	goto A
B:
	av = Fn11774(m, b)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = aw
	goto C
D:
	p = 0
	goto k
F:
	p = 0
	goto k
t:
	aD = *(*int32)(unsafe.Add(a, _consts[58]))
	aE = Fn9987(m, aD, 8549548, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6391(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, b, K, g, c, L, s, f, e, t, d, N, u, l, h, i int32
	var v, j, n, w, x, O, y, P, z, o, A, B, C, D, p, E int32
	var Q, F, R, q, r, G, S, T, H, U, V, W, X, Y, I, Z int32
	var k int32
	J = m.G0
	b = J - 4256
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	g = 3
f:
	c = Fn6310(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryFill(m, b+16, int32(0), int32(144))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(f) <= uint32(e) {
		k = c
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if uint32(d+(f+e<<1)-4086) < 4294963199 {
		k = c
		goto b
	}
	if d != 0 {
		goto h
	}
i:
	N = 47
	*(*uint8)(unsafe.Add(a, uint32(b+160+d))) = uint8(N)
	u = d + 1
	l = c + 16
	if e <= 0 {
		q = u
		r = d
		goto c
	}
	if e == 1 {
		goto j
	}
	h = l
	i = d
	v = e & 2147483646
k:
	j = b + 160 + i
	n = 2
	w = 47
	*(*uint8)(unsafe.Add(a, uint32(j+n))) = uint8(w)
	x = 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(j+x))) = uint8(O)
	y = 4
	*(*uint8)(unsafe.Add(a, uint32(j+y))) = uint8(w)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h+x))))
	*(*uint8)(unsafe.Add(a, uint32(j+3))) = uint8(P)
	z = h + n
	o = i + y
	A = v - n
	if A != 0 {
		h = z
		i = o
		v = A
		goto k
	}
	B = i + 5
	if e&1 == 0 {
		q = B
		r = o
		goto c
	}
	C = z
	D = B
	p = o
l:
	E = b + 160
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(E+D))) = uint8(Q)
	F = p + 2
	R = 47
	*(*uint8)(unsafe.Add(a, uint32(F+E))) = uint8(R)
	q = p + 3
	r = F
c:
	G = b + 160 + q
	S = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	*(*uint8)(unsafe.Add(a, uint32(G)+4)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(G))) = T
	H = b + r + 166
	if f != 0 {
		goto m
	}
n:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(H+f))) = uint8(U)
	V = Fn12073(m, b+160, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		k = c
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if X&64 != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	I = Y - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto d
	}
	Fn9443(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
d:
	if 0 < g {
		goto e
	}
o:
	k = 0
b:
	m.G0 = b + 4256
	return k
e:
	g = g - 1
	goto f
a:
	return 0
g:
	if g <= 0 {
		goto o
	}
	goto e
h:
	base.MemoryCopy(m, b+160, t+16, d)
	goto i
j:
	C = l
	D = u
	p = d
	goto l
m:
	base.MemoryCopy(m, H, l, f)
	goto n
}
func Fn6643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, b, P, Q, p, R, d, w, x, S, y, T, U, V, W, z int32
	var f, A, X, Y, q, r, Z, B, s, C, i, j, aa, D, ab, ac int32
	var E, t, F, u, g, ad, h, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, e, ao, k, ap, aq, G, ar, l, H, as, at, au, I, av, J int32
	var aw, K, L, n, ax, ay, N, v, o, az, aA, aB, aC, aD, aE, aF int32
	var c int32
	_ = X
	O = m.G0
	b = O - 112
	m.G0 = b
	P = Fn6640(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	p = 25638056
	if l2 == 0 {
		c = p
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if R == 0 {
		c = p
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(P)))
	if d == 0 {
		c = p
		goto b
	}
	w = 1
	x = l3 - w
	if uint32(w) < uint32(x) {
		goto h
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if S == 0 {
		goto h
	}
	y = 0
	Fn11878(m, y, 8905544, y)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = 25638072
b:
	m.G0 = b + 112
	return c
a:
	return 0
h:
	U = Fn6641(m, b+100, l0, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == -1 {
		goto p
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if f != 0 {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	H = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if as&4 != 0 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J+(aw|l)<<2)))
	if K == -1 {
		v = H
		goto d
	}
	L = K
s:
	n = L + J
	ax = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ax != l {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ay != 0 {
		goto i
	}
	o = n
j:
	if o != 0 {
		c = o
		goto b
	}
	switch l3 {
	case 0:
		goto t
	case 1:
		goto k
	case 2:
		goto u
	case 3, 5:
		goto e
	default:
		c = 0
		goto b
	}
p:
	Fn11879(m, l1, l2, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if uint32(x) < 2 {
		goto v
	}
	z = 25638056
w:
	c = z
	goto b
v:
	z = 25638072
	goto w
q:
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if A == 0 {
		goto x
	}
	q = A
y:
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(r+(Z|q)<<2)))
	if B == -1 {
		goto z
	}
	s = B + r
	C = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if C == f {
		u = s
		goto l
	}
	i = s
	j = C
A:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aa != q {
		goto f
	}
	if j == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if D != ab {
		goto f
	}
	ac = Fn28009(m, j+16, f+16, D)
	a = m.M
	if ac == 0 {
		u = i
		goto l
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if E == -1 {
		goto B
	}
	t = E + r
	F = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if F != f {
		i = t
		j = F
		goto A
	}
	u = t
l:
	g = u
m:
	if g != 0 {
		goto C
	}
	switch l3 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto D
	case 3, 5:
		goto g
	default:
		e = 0
	}
c:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	if ao != 1 {
		c = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ap&64 != 0 {
		c = e
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	G = aq - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		c = e
		goto b
	}
	Fn9443(m, k)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	c = e
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	al = *(*int32)(unsafe.Add(a, uint32(b)+100))
	am = Fn11293(m, d, al, b+80)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = am
	goto c
D:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	Fn11872(m, 2, 9284545, b+48)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto o
g:
	e = 25638056
	goto c
n:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah
	Fn11872(m, 2, 9284545, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto g
x:
	X = Fn11774(m, f)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	q = Y
	goto y
z:
	g = 0
	goto m
B:
	g = 0
	goto m
C:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ad != 12 {
		e = g
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ae != 0 {
		e = h
		goto c
	}
	switch l3 {
	case 0:
		goto n
	case 1:
	case 2:
		goto E
	case 3, 5:
		goto g
	default:
		e = h
		goto c
	}
F:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	e = h
	goto c
E:
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	Fn11872(m, 2, 9284545, b - -64)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto F
d:
	o = v
	goto j
r:
	at = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(l) < uint32(at) {
		goto G
	}
H:
	o = 0
	goto j
G:
	au = *(*int32)(unsafe.Add(a, uint32(d)+16))
	I = au + l<<4
	av = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if av != 0 {
		v = I
		goto d
	}
	goto H
I:
	v = H
	goto d
i:
	N = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if N != -1 {
		L = N
		goto s
	}
	goto I
k:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aE = Fn11310(m, d, aD, b+80)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	c = aE
	goto b
u:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB
	Fn11872(m, 2, 8954683, b+16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto k
e:
	c = 25638056
	goto b
t:
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	Fn11872(m, 2, 8954683, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn6808(m *base.Module, l0 int32) {
	a := m.M
	var x, y, h, i, z, A, b, j, B, k, C, c, l, D, n, E int32
	var F, d, o, G, p, H, e, q, I, r, J, f, s, K, t, L int32
	var u, g, N, O, v, P, w, Q, R, S int32
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0-4164)))
	if h == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto g
	}
	m.T0[i].(func(*base.Module, int32))(m, l0-4168)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
g:
	Fn11604(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0-4160)))
	if b == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j&64 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	k = B - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto c
	}
	if j&128 != 0 {
		goto j
	}
	Fn9443(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0-4152)))
	if c == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l&64 != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	n = D - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto d
	}
	if l&128 != 0 {
		goto k
	}
	Fn9443(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(l0-4148)))
	switch F - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
b:
	S = m.G0
	m.G0 = S + 32
	return
i:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	Fn28045(m, b)
	a = m.M
	goto c
k:
	Fn28045(m, c)
	a = m.M
	goto d
m:
	e = *(*int32)(unsafe.Add(a, uint32(l0-4116)))
	if e == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q&64 != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	r = I - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto e
	}
	if q&128 != 0 {
		goto n
	}
	Fn9443(m, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0-4156)))
	if f == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if s&64 != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	t = K - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	if s&128 != 0 {
		goto o
	}
	Fn9443(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	u = l0 - 4096
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	if g != 0 {
		goto p
	}
q:
	w = l0 - 4104
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if Q == 0 {
		goto b
	}
	Fn11805(m, l0-4112)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	goto b
l:
	d = *(*int32)(unsafe.Add(a, uint32(l0-4124)))
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o&64 != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	p = G - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	if o&128 != 0 {
		goto r
	}
	Fn9443(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
r:
	Fn28045(m, d)
	a = m.M
	goto b
n:
	Fn28045(m, e)
	a = m.M
	goto e
o:
	Fn28045(m, f)
	a = m.M
	goto f
p:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if N&64 != 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	v = O - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto h
	}
	Fn9443(m, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	goto q
}
func Fn7069(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, W, b, X, B, Y, Z, aa, ab, ac, ad, C, d, D, ae, af int32
	var t, u, ag, E, v, F, i, j, ah, G, ai, aj, H, w, I, x int32
	var k, l, J, ak, al, am, K, an, L, ao, N, O, n, ap, aq, P int32
	var y, o, Q, ar, c, as, z, at, R, au, av, aw, S, ax, T, p int32
	var A, ay, q, r, s, U, az, aA, aB, aC, aD, e, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, f, aN, aO, aP, V, aQ, g int32
	var aR int64
	_ = ae
	h = 0
	W = m.G0
	b = W - 32
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, _consts[61]))
	if X != 0 {
		goto m
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if Z&2 == 0 {
		goto n
	}
	ac = Fn7071(m, b+8, l0, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == -1 {
		g = h
		goto b
	}
	C = b + 8
	d = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if d != 0 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	J = 0
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ak&4 != 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(L+(ao|l)<<2)))
	if N == -1 {
		y = J
		goto c
	}
	O = N
q:
	n = O + L
	ap = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ap != l {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if aq != 0 {
		goto e
	}
	o = n
f:
	if o != 0 {
		Q = o
		goto g
	}
	c = 0
h:
	if c != 0 {
		goto r
	}
	S = 1
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax + S
	if l2 == 0 {
		q = S
		r = h
		s = h
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A&65280 == 0 {
		q = A
		r = p
		s = T
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ay + 1
	q = A
	r = p
	s = T
i:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if U != 0 {
		goto s
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aI&128 != 0 {
		goto t
	}
	aL = Fn9464(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	f = aL
u:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	aN = Fn11310(m, l0, aH, b+16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aN)))
	V = aP
v:
	Fn7072(m, b+8)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	g = V
b:
	m.G0 = b + 32
	return g
m:
	B = 0
	Fn11878(m, B, 8905601, B)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		g = h
		goto b
	}
a:
	return 0
n:
	aa = Fn7070(m, l0, l1, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = aa
	goto b
g:
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	c = ar
	goto h
o:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D == 0 {
		goto w
	}
	t = D
x:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(u+(ag|t)<<2)))
	if E == -1 {
		goto y
	}
	v = E + u
	F = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if F == d {
		x = v
		goto j
	}
	i = v
	j = F
z:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ah != t {
		goto d
	}
	if j == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if G != ai {
		goto d
	}
	aj = Fn28009(m, j+16, d+16, G)
	a = m.M
	if aj == 0 {
		x = i
		goto j
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if H == -1 {
		goto A
	}
	w = H + u
	I = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if I != d {
		i = w
		j = I
		goto z
	}
	x = w
j:
	k = x
k:
	if k != 0 {
		Q = k
		goto g
	}
	c = 0
	goto h
w:
	ae = Fn11774(m, d)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = af
	goto x
y:
	k = 0
	goto k
A:
	k = 0
	goto k
c:
	o = y
	goto f
p:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l) < uint32(al) {
		goto B
	}
C:
	o = 0
	goto f
B:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = am + l<<4
	an = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if an != 0 {
		y = K
		goto c
	}
	goto C
D:
	y = J
	goto c
e:
	P = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if P != -1 {
		O = P
		goto q
	}
	goto D
r:
	aR = *(*int64)(unsafe.Add(a, uint32(c)+8))
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	if l2 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
l:
	Fn7072(m, b+8)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn11805(m, b+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	g = c
	goto b
E:
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	at = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	if R&65280 == 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = au + 1
	goto l
s:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if az&128 != 0 {
		goto F
	}
	aC = Fn9464(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	e = aC
G:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	aE = Fn11293(m, l0, U, b+16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aE)))
	V = aG
	goto v
F:
	aA = Fn9441(m, 24)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	e = aA
	goto G
t:
	aJ = Fn9441(m, 24)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	f = aJ
	goto u
}
func Fn7098(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aQ, c, ag, aR, t, aS, u, e, aT, C, v, aU, ah, aV, D, E int32
	var ai, aj, ak, w, al, x, am, aW, y, aX, F, aY, aZ, a0, G, an int32
	var ao, a1, a2, a3, a4, z, H, ap, a5, aq, a6, ar, as, at, a7, b int32
	var au, av, aw, g, o, a8, a9, I, J, ba, ax, bb, K, L, bc, ay int32
	var N, p, q, h, bd, az, be, O, P, bf, aA, bg, Q, R, bh, aB int32
	var A, aC, i, S, aD, aE, aF, bi, bj, bk, bl, bm, bn, d, j, bo int32
	var aG, bp, T, U, bq, aH, br, V, W, bs, aI, f, aJ, bt, bu, X int32
	var Y, bv, aK, Z, aa, bw, aL, k, r, s, l, bx, aM, by, ab, ac int32
	var bz, aN, bA, ad, ae, bB, aO, B, aP, n, af, bC, bD, bE, bF, bG int32
	_, _, _ = bm, bC, bF
	aQ = m.G0
	c = aQ - 32
	m.G0 = c
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ag-3) <= 4294967293 {
		goto r
	}
	u = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[62]))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aT == 8 {
		goto s
	}
	F = e
t:
	if F == 0 {
		goto u
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Fn9530(m, 3, 1, aZ+16, 0, u)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
r:
	Fn9529(m, 1, 2)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	t = 0
	Fn9530(m, 1, t, t, t, t)
	a = m.M
	aS = m.ExcPending
	if aS == 0 {
		goto b
	}
a:
	return
i:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bF = Fn7069(m, bE+-64, y, 0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
v:
	G = l0 - -64
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if an != 6 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ao
	z = ao
x:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = H + -64
	if z == 0 {
		as = H
		at = ap
		goto j
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if a5&64 != 0 {
		goto y
	}
	aq = 262
z:
	b = ap
	au = z
	av = H
	aw = aq
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = au
	g = av - 16
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a8&4 != 0 {
		goto B
	}
	if o != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
k:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	az = bd & 4
	if az != 0 {
		goto D
	}
	if uint32(q) <= uint32(h) {
		i = p
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = h
	R = bg + h*24 + 8
E:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bh != 0 {
		A = Q
		goto l
	}
	aB = Q + 1
	if q != aB {
		Q = aB
		R = R + 24
		goto E
	}
	i = p
c:
	S = i
F:
	if S != 0 {
		goto G
	}
H:
	bC = Fn7069(m, b, y, c+16)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
s:
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if e == 0 {
		y = C
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if v == e {
		y = C
		goto m
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aU&1 != 0 {
		goto I
	}
	ak = v
J:
	w = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	al = base.B2i32(w == e)
	if w == e {
		x = al
		goto g
	}
	if w != 0 {
		ak = w
		goto J
	}
	x = al
g:
	am = x
K:
	if am == 0 {
		goto L
	}
	aW = *(*int32)(unsafe.Add(a, uint32(u)))
	y = aW
m:
	if ag != 1 {
		goto v
	}
	goto i
L:
	aX = *(*int32)(unsafe.Add(a, _consts[62]))
	F = aX
	goto t
I:
	ah = *(*int32)(unsafe.Add(a, uint32(v)+272))
	if ah == 0 {
		goto M
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)+288))
	D = aV
	E = ah - 1
N:
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	aj = base.B2i32(ai == e)
	if ai == e {
		x = aj
		goto g
	}
	if E != 0 {
		D = D + 4
		E = E - 1
		goto N
	}
	x = aj
	goto g
M:
	am = 0
	goto K
u:
	Fn9530(m, 9, 1, 0, 18, u)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
j:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = at
	au = a7
	av = as
	aw = 4
	goto A
O:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a6
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = ar
	at = ar + -64
	goto j
P:
	a1 = Fn9560(m, G, c+12, c+8, 2)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		goto Q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = a4
	goto x
w:
	switch an - 1 {
	case 0:
		goto i
	default:
		goto P
	case 3:
		goto O
	}
Q:
	Fn9530(m, 9, 2, 0, 29, G)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
y:
	aq = 6
	goto z
h:
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	goto k
n:
	N = o
	goto h
C:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = 0
	L = bb + 8
R:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bc != 0 {
		N = K
		goto h
	}
	ay = K + 1
	if o != ay {
		K = ay
		L = L + 24
		goto R
	}
	goto n
S:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = 0
	J = a9 + 8
T:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ba != 0 {
		N = I
		goto h
	}
	ax = I + 1
	if o != ax {
		I = ax
		J = J + 16
		goto T
	}
	goto n
B:
	if o != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto k
l:
	if uint32(q) <= uint32(A) {
		i = p
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if az != 0 {
		goto U
	}
	i = aC + A*24
	goto c
D:
	if uint32(q) <= uint32(h) {
		i = p
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = h
	P = be + h<<4 + 8
V:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bf != 0 {
		A = O
		goto l
	}
	aA = O + 1
	if q != aA {
		O = aA
		P = P + 16
		goto V
	}
	i = p
	goto c
U:
	S = aC + A<<4
	goto F
G:
	aD = S
W:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	aF = *(*int32)(unsafe.Add(a, uint32(aD)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+16)))
	if aE != bi {
		goto o
	}
	if 4 <= uint32(aE) {
		goto X
	}
Y:
	bl = *(*int32)(unsafe.Add(a, _consts[63]))
	bm = Fn9987(m, bl, 8590569, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
o:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aG = bo & 4
	if aG != 0 {
		goto Z
	}
	if uint32(d) <= uint32(j) {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+16))
	V = j
	W = br + j*24 + 8
aa:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bs != 0 {
		f = V
		goto p
	}
	aI = V + 1
	if d != aI {
		V = aI
		W = W + 24
		goto aa
	}
d:
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aM = bx & 4
	if aM != 0 {
		goto ab
	}
	if uint32(s) <= uint32(l) {
		n = r
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ad = l
	ae = bA + l*24 + 8
ac:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if bB != 0 {
		B = ad
		goto q
	}
	aO = ad + 1
	if s != aO {
		ad = aO
		ae = ae + 24
		goto ac
	}
	n = r
e:
	af = n
ad:
	if af != 0 {
		aD = af
		goto W
	}
	goto H
X:
	bj = Fn11691(m, c+16, aF+8)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		goto o
	}
	goto Y
p:
	if uint32(d) <= uint32(f) {
		goto d
	}
	aJ = d - 1
	if aG != 0 {
		goto ae
	}
	if f == aJ {
		k = d
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Z = bu + f*24 + 32
	aa = f + 1
af:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bw == 0 {
		goto ag
	}
	k = aa
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	goto d
Z:
	if uint32(d) <= uint32(j) {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = j
	U = bp + j<<4 + 8
ah:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bq != 0 {
		f = T
		goto p
	}
	aH = T + 1
	if d != aH {
		T = aH
		U = U + 16
		goto ah
	}
	goto d
ai:
	X = bt + f<<4 + 24
	Y = f + 1
aj:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bv == 0 {
		goto ak
	}
	k = Y
	goto f
ae:
	if f == aJ {
		k = d
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto ai
ak:
	aK = Y + 1
	if aK != d {
		X = X + 16
		Y = aK
		goto aj
	}
	k = d
	goto f
ag:
	aL = aa + 1
	if aL != d {
		Z = Z + 24
		aa = aL
		goto af
	}
	k = d
	goto f
q:
	if uint32(s) <= uint32(B) {
		n = r
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aM != 0 {
		goto al
	}
	n = aP + B*24
	goto e
ab:
	if uint32(s) <= uint32(l) {
		n = r
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = l
	ac = by + l<<4 + 8
am:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bz != 0 {
		B = ab
		goto q
	}
	aN = ab + 1
	if s != aN {
		ab = aN
		ac = ac + 16
		goto am
	}
	n = r
	goto e
al:
	af = aP + B<<4
	goto ad
}
func Fn7372(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, o, p, G, e, H, q, r, I, s, J, f, t, u, K, c int32
	var v, w, x, y, g, h, i, j, L, N, O, P, z, A, Q, n int32
	var B, b, R, S, k, C, T, U, V, W, X, D, d, Y, E, Z int32
	var aa, F, ab, ac, ad, ae, af int32
	_ = W
	l = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o-3) <= 4294967293 {
		goto f
	}
	e = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H != 6 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s != 0 {
		f = s
		goto d
	}
	J = *(*int32)(unsafe.Add(a, 12))
	c = J
	v = 0
h:
	if o == 1 {
		goto e
	}
	w = l0 - -64
	x = 9
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if y == x {
		goto i
	}
	if y == 1 {
		goto e
	}
	g = w
	h = x
	i = 2
	j = 15
b:
	Fn9530(m, h, i, 0, j, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return
c:
	B = v + 16
	b = Fn9267(m, B, 8, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if b == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S | 128
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	C = *(*int32)(unsafe.Add(a, _consts[64]))
	if C != 0 {
		goto k
	}
l:
	if k != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, _consts[64])) = k
	if l2 != 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
	af = ae | 16
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(af)
	return
e:
	z = *(*int32)(unsafe.Add(a, _consts[25]))
	if z != 0 {
		n = z
		goto c
	}
	A = Fn9271(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = A
	n = A
	goto c
i:
	N = *(*int32)(unsafe.Add(a, _consts[65]))
	O = Fn11511(m, w, 8435396, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = O
	goto c
f:
	p = 1
	Fn9529(m, p, 2)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		g = l
		h = p
		i = l
		j = l
		goto b
	}
a:
	return
d:
	t = 16
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = Fn28022(m, f+t)
	a = m.M
	if u == K {
		c = u
		v = f
		goto h
	}
	g = e
	h = 9
	i = 1
	j = t
	goto b
g:
	q = 1
	r = Fn9547(m, e, q)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if r != 0 {
		f = r
		goto d
	}
	g = e
	h = 9
	i = q
	j = 16
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
k:
	Fn11505(m, C)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto l
m:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = U + 1
	goto n
o:
	V = *(*int32)(unsafe.Add(a, _consts[66]))
	W = Fn9574(m, l1, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = Fn9490(m, c&-8+24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	E = d + 16
	if c != 0 {
		goto p
	}
q:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(E+c))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = d
	aa = *(*int32)(unsafe.Add(a, uint32(b)+88))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(F)+56)) = 265
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = aa
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
	ac = ab | 16
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(ac)
	return
p:
	base.MemoryCopy(m, E, B, c)
	goto q
}
func Fn7927(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, J, d, K, q, L, j, N, O, r, s, P, b, k, Q, t int32
	var u, R, S, v, w, x, y, z, A, B, T, U, e, V, l, W int32
	var X, Y, c, Z, C, f, aa, D, E, g, n, o, ab, F, h, G int32
	var H, i, I, ac int32
	p = 0
	J = m.G0
	d = J - 16
	m.G0 = d
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != 2 {
		goto g
	}
	j = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 6 {
		goto h
	}
	r = 1
	s = Fn9547(m, j, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if s != 0 {
		b = s
		goto d
	}
	y = 9
	z = j
	A = r
	B = 4
i:
	Fn9530(m, y, A, 0, B, z)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	return
e:
	if e < 0 {
		goto j
	}
	if e != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	W = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	goto a
m:
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = U
	goto e
f:
	y = x
	z = v
	A = w
	B = 0
	goto i
g:
	q = 2
	Fn9529(m, q, q)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		v = p
		w = p
		x = 1
		goto f
	}
b:
	return
d:
	k = l0 - -64
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Q == 4 {
		goto n
	}
	u = 2
	R = Fn9553(m, k, d+12, u)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R != 0 {
		goto m
	}
	v = k
	w = u
	x = 9
	goto f
h:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	b = O
	goto d
n:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	e = t
	goto e
j:
	Fn9538(m, 2, 9212670, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
o:
	if e == 1 {
		goto p
	}
	c = Fn9504(m, l, e, 24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e * l
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa&512 | 22
	D = 16
	E = b + D
	g = c + D
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = f * n
	if f == C {
		goto q
	}
	if f != 0 {
		goto r
	}
s:
	if uint32(o) <= uint32(f) {
		goto c
	}
	F = g + o
	h = f + g
t:
	G = h - g
	H = F - h
	if G < H {
		goto u
	}
	i = H
v:
	if i != 0 {
		goto w
	}
x:
	I = h + i
	if uint32(I) < uint32(F) {
		h = I
		goto t
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(c+o)+16)) = uint8(ac)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l != 0 {
		goto o
	}
	goto l
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if X&64 == 0 {
		Y = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = Y + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
q:
	if n == 0 {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	base.MemoryFill(m, g, ab, n)
	goto c
r:
	base.MemoryCopy(m, g, E, f)
	goto s
u:
	i = G
	goto v
w:
	base.MemoryCopy(m, h, g, i)
	goto x
}
func Fn8038(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, e, x, n, y, i, z, o, T, g, U, V, f, c, W, X int32
	var h, Y, Z, b, A, d, B, j, p, C, D, aa, q, ab, ac, k int32
	var E, r, F, G, ad, s, l, H, t, I, u, ae, v, af, ag, J int32
	var ah, w, K, L, N, ai, O, P, aj, Q, ak, al, am, R, an int32
	var ao, ap, aq int64
	_ = af
	S = m.G0
	e = S - 32
	m.G0 = e
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(x)+16))
	y = *(*int32)(unsafe.Add(a, _consts[67]))
	if n == y {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if Y&64 != 0 {
		b = h
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
	b = h
b:
	A = e + 31
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d < 0 {
		goto f
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+31)) = uint8(ac)
	k = d
	E = A
g:
	r = E - 1
	F = 10
	G = base.I32_div_u_s(k, F)
	ad = k - G*F | 48
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ad)
	if 9 < uint32(k) {
		k = G
		E = r
		goto g
	}
	s = r
h:
	l = A - s
	H = d + l + 6
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t != 0 {
		goto i
	}
	v = H
j:
	af = Fn11745(m, l0, v, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(J)+12))
	w = J
	K = v
	L = ah
k:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = K
	N = w + L
	ai = 14927
	*(*uint16)(unsafe.Add(a, uint32(N)+16)) = uint16(ai)
	O = N + 18
	if l != 0 {
		goto l
	}
m:
	P = O + l
	aj = 8762
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(aj)
	Q = P + 2
	if d != 0 {
		goto n
	}
o:
	ak = 14882
	*(*uint16)(unsafe.Add(a, uint32(Q+d))) = uint16(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if al&64 != 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	R = am - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		goto d
	}
	Fn9443(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
d:
	m.G0 = e + 32
	return base.B2i32(n == y)
e:
	i = 0
	z = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if z == i {
		f = i
		goto a
	}
	o = Fn11258(m, z, 8829164, 27)
	a = m.M
	if o == 0 {
		f = i
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if T != 6 {
		f = i
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if U&64 != 0 {
		f = g
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = V + 1
	f = g
a:
	if f != 0 {
		b = f
		goto b
	}
	c = Fn9466(m)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 94489280512
		*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
		X = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+38)) = uint8(X)
		ao = *(*int64)(unsafe.Add(a, _consts[68]))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = ao
		ap = *(*int64)(unsafe.Add(a, _consts[69]))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
		aq = *(*int64)(unsafe.Add(a, _consts[70]))
		*(*int64)(unsafe.Add(a, uint32(c)+30)) = aq
		b = c
		goto b
	}
c:
	return 0
f:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+31)) = uint8(B)
	j = B - d
	p = e + 30
p:
	C = 10
	D = base.I32_div_u_s(j, C)
	aa = j - D*C | 48
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aa)
	q = p - 1
	if 9 < uint32(j) {
		j = D
		p = q
		goto p
	}
	ab = 45
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ab)
	s = q
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = I + H
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(u) < uint32(ae) {
		w = t
		K = u
		L = I
		goto k
	}
	v = u
	goto j
l:
	base.MemoryCopy(m, O, s, l)
	goto m
n:
	base.MemoryCopy(m, Q, b+16, d)
	goto o
}
func Fn8193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var g, e, h, i, j, k, l, n, c, f, a, b, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	_, _ = i, z
	g = m.G0
	e = g - 32
	m.G0 = e
	h = *(*int32)(unsafe.Add(d, _consts[71]))
	i = Fn9574(m, e+16, h)
	d = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(d, _consts[71]))
	l = *(*int32)(unsafe.Add(d, uint32(e)+16))
	Fn9657(m, k, l, 8435234, 7, l2)
	d = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	c = 1
	switch l1 - c {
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
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 10:
		goto n
	case 11:
		goto o
	case 12:
		goto p
	case 13:
		goto q
	case 14:
		goto r
	case 15:
		goto s
	case 16:
		goto t
	case 17:
		goto u
	case 18:
		goto v
	case 19:
		goto w
	case 20:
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
	case 26:
		goto D
	case 27:
		goto E
	default:
		a = 8730389
		b = c
	}
a:
	*(*int32)(unsafe.Add(d, uint32(l3))) = a
	o = *(*int32)(unsafe.Add(d, _consts[72]))
	p = Fn9977(m, o, a)
	d = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(d, uint32(e)+8)) = 776
	*(*int32)(unsafe.Add(d, uint32(e))) = p
	r = *(*int32)(unsafe.Add(d, _consts[71]))
	s = *(*int32)(unsafe.Add(d, uint32(e)+16))
	t = *(*int32)(unsafe.Add(d, _consts[3]))
	u = *(*int32)(unsafe.Add(d, uint32(t)+20))
	Fn9650(m, r, s, u, e)
	d = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(d, _consts[71]))
	x = *(*int32)(unsafe.Add(d, uint32(e)+16))
	Fn9654(m, w, x, 8806039, 7, b)
	d = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	z = Fn11308(m, l0, e+16)
	d = m.M
	A = m.ExcPending
	if A == 0 {
		m.G0 = e + 32
		return b
	}
c:
	return 0
b:
	a = f
	b = 0
	goto a
E:
	f = 8439384
	goto b
D:
	f = 8597990
	goto b
C:
	a = 8892590
	b = c
	goto a
B:
	a = 8847624
	b = c
	goto a
A:
	a = 8754347
	b = c
	goto a
z:
	f = 8533218
	goto b
y:
	f = 8499065
	goto b
x:
	a = 8704118
	b = c
	goto a
w:
	f = 8499262
	goto b
v:
	f = 8475264
	goto b
u:
	a = 8501912
	b = c
	goto a
t:
	a = 8451105
	b = c
	goto a
s:
	a = 8457980
	b = c
	goto a
r:
	a = 8552727
	b = c
	goto a
q:
	a = 8552751
	b = c
	goto a
p:
	a = 8457986
	b = c
	goto a
o:
	a = 8668333
	b = c
	goto a
n:
	a = 8552733
	b = c
	goto a
m:
	a = 8668357
	b = c
	goto a
l:
	a = 8916234
	b = c
	goto a
k:
	a = 8451130
	b = c
	goto a
j:
	f = 8451070
	goto b
i:
	a = 8451149
	b = c
	goto a
h:
	a = 8501895
	b = c
	goto a
g:
	f = 8451042
	goto b
f:
	a = 8457936
	b = c
	goto a
e:
	a = 8457957
	b = c
	goto a
d:
	f = 8865803
	goto b
}
func Fn8330(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, k, b, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, h, A, B, d, C, D, e, E, f, i, F, G, j, H, I int32
	var J, K, L, N int32
	var c, O, P int64
	g = 0
	k = m.G0
	b = k - 160
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 156
	o = Fn9561(m, l, 9291253, b+48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 156
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 76
	w = Fn9561(m, u, 9042823, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	J = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 156
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 72
	K = Fn9565(m, I, 8389927, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == -1 {
		goto a
	}
	Fn9537(m, 2, 8710335, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
a:
	m.G0 = b + 160
	return
b:
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+156))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r - 280
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = t
	O = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l2))) = P
	goto a
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+156))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z - 280
	h = 0
	Fn8929(m, h, 8192, 9184059, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[55]))
	if B != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if C == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if e == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	i = Fn11259(m, f+44, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if i == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	goto a
e:
	Fn9538(m, 2, 8880194, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
f:
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d + j
	*(*int32)(unsafe.Add(a, uint32(b))) = G + j
	Fn9538(m, 2, 8440510, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn8397(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, x, y, z, A, B, b, C, D, E, c, o, F, G, p, l int32
	var H, I, J, K, L, N, O, P, f, g, Q, q, R, j, S, T int32
	var r, n, U, s, t, V, W, X, Y, Z, aa, ab, k, d, h, e int32
	var ac, ad, u, ae, v, w, af, ag, ah, ai int32
	_ = aa
	i = 0
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < i {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(B-16)))
	if b == 0 {
		goto f
	}
	if b == 0 {
		k = i
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if C == 0 {
		k = i
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if D != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if E == 0 {
		k = i
		goto b
	}
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(o)+212))
	if 1 < F {
		f = c
		goto c
	}
	if c == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if G != 0 {
		goto d
	}
	p = c
l:
	l = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if l == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if H == 0 {
		p = l
		goto l
	}
	f = c
c:
	if f != 0 {
		goto d
	}
	d = 0
e:
	if d == 0 {
		goto f
	}
	h = Fn28022(m, d)
	a = m.M
	e = Fn9504(m, h, 1, 24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if e == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	u = e + 16
	if h != 0 {
		goto n
	}
o:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(h+u))) = uint8(ae)
	v = e
	w = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	af = *(*int32)(unsafe.Add(a, _consts[74]))
	m.T0[af].(func(*base.Module, int32))(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
h:
	ai = m.G0
	m.G0 = ai + 32
	return
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn9528(m)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto h
	}
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ah = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	d = 0
	goto e
b:
	d = k
	goto e
d:
	g = Fn12662(m, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if g == 0 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	r = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if r != 0 {
		goto s
	}
t:
	t = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if t != 0 {
		goto u
	}
v:
	X = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Y = Fn12201(m, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn12663(m, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	k = Y
	goto b
w:
	P = *(*int32)(unsafe.Add(a, uint32(b)+64))
	f = P
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(o)+56))
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I < J {
		f = c
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K == 3 {
		f = c
		goto c
	}
	L = Fn12797(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L < 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O != 3 {
		goto k
	}
	goto w
r:
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if q != 0 {
		goto x
	}
	j = 0
	Fn12269(m, j, j, j, 1, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	d = 0
	goto e
x:
	Fn12391(m, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto y
s:
	n = r
z:
	Fn12809(m, b, g, n)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if s != 0 {
		n = s
		goto z
	}
	goto t
u:
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn12392(m, V, t)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto v
m:
	ad = *(*int32)(unsafe.Add(a, _consts[37]))
	v = ad
	w = 6
	goto p
n:
	base.MemoryCopy(m, u, d, h)
	goto o
}
func Fn8438(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, r, e, K, L, N, s, O, P, Q, R, b, t, S, u, T int32
	var h, v, U, V, l, c, W, X, n, d, Y, o, Z, w, aa, x int32
	var ab, i, y, ac, ad, j, ae, p, af, ag, z, ah, ai, aj, A, ak int32
	var B, al, f, C, am, an, q, k, ao, ap, D, aq, E, F, G, ar int32
	var H, g, I int32
	_ = W
	J = m.G0
	r = 16
	e = J - r
	m.G0 = e
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	N = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	if L == 8 {
		goto h
	}
	s = 0
i:
	O = Fn9566(m, K, s, 9069318, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == -1 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	b = *(*int32)(unsafe.Add(a, uint32(R-8)))
	if b == 0 {
		goto j
	}
	u = 0
	T = m.G0
	h = T - 16
	m.G0 = h
	if b != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 9350298
	c = 0
	W = Fn12280(m, c, c, c, c, c, 25, 1, 3, c, c, c, c, c, 8580673, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	g = -1
c:
	m.G0 = h + 16
	if g == -1 {
		goto l
	}
	I = 3
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
f:
	m.G0 = e + 16
	return
h:
	s = l0 + r
	goto i
a:
	return
j:
	t = 0
	Fn11878(m, t, 8490611, t)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto f
g:
	g = H + E
	goto c
e:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ao == 0 {
		goto n
	}
	E = k
o:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F == 0 {
		goto p
	}
	G = Fn12664(m, F)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if 0 <= G {
		H = G
		goto g
	}
	goto b
q:
	n = l
	d = u
r:
	if n == 0 {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)+8))
	o = Y
t:
	if o == 0 {
		k = d
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)+4))
	switch Z - 1 {
	case 0, 1, 2:
		goto u
	case 3, 4:
		goto v
	case 5:
		goto w
	case 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto x
	case 15:
		goto y
	default:
		f = d
	}
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if C == 0 {
		goto z
	}
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	q = an
A:
	if q != 0 {
		n = q
		d = f
		goto r
	}
	k = f
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v == 0 {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	l = V
C:
	if l != 0 {
		goto q
	}
	k = u
	goto e
B:
	l = 0
	goto C
s:
	o = 0
	goto t
y:
	B = Fn13195(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if B < 0 {
		goto b
	}
	f = B + d
	goto d
x:
	A = Fn13194(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if A < 0 {
		goto b
	}
	f = A + d
	goto d
w:
	i = -1
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y == 0 {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	j = ad
E:
	if j == 0 {
		g = i
		goto c
	}
	if j == 0 {
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)+8))
	p = ae
G:
	if p == 0 {
		g = i
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if af != 6 {
		g = i
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	z = Fn12685(m, ag, 9155984)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if z < 0 {
		g = i
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn12592(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = d + z
	goto d
v:
	x = Fn13193(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if x < 0 {
		goto b
	}
	f = x + d
	goto d
u:
	w = Fn13192(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if w < 0 {
		goto b
	}
	f = w + d
	goto d
D:
	j = 0
	goto E
F:
	p = 0
	goto G
z:
	q = 0
	goto A
n:
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	D = Fn12685(m, ap, 9356698)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if D < 0 {
		goto b
	}
	E = D + k
	goto o
p:
	H = 0
	goto g
l:
	I = 2
	goto m
}
func Fn8769(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, N, f, c, p, h, q, O, P, Q, R, S, r, T, U, V int32
	var s, e, t, u, v, i, w, x, W, y, X, Y, Z, j, z, aa int32
	var A, ab, ac, ad, k, B, l, C, ae, af, ag, g, D, d, E, ah int32
	var F, ai, aj, ak, G, al, am, n, H, I, o, an, J, ao, ap, b int32
	var K, aq int32
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < 0 {
		goto e
	}
	f = 1
	if l0 == 0 {
		b = f
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		b = f
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p == 0 {
		b = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+80))
	q = *(*int32)(unsafe.Add(a, uint32(h)+556))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if O == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	m.T0[R].(func(*base.Module, int32))(m, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(p)+128))
	T = *(*int32)(unsafe.Add(a, uint32(r)+556))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.T0[U].(func(*base.Module, int32))(m, r)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if s != 0 {
		goto g
	}
	l = 0
	if l1 == l {
		b = l
		goto a
	}
	C = l
h:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+140))
	m.T0[af].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	b = C
a:
	K = b
i:
	aq = m.G0
	m.G0 = aq + 32
	return K
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = 0
	if g != 1 {
		goto j
	}
	I = D
k:
	o = l1 + I*24
	an = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if an != 0 {
		goto l
	}
m:
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(ap)
	K = 0
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	g = s
	goto c
f:
	P = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.T0[P].(func(*base.Module, int32, int32, int32, int32))(m, h, 2030, 9210829, 8919842)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if l1 != 0 {
		C = f
		goto h
	}
	b = f
	goto a
b:
	return 0
g:
	if l1 == 0 {
		b = f
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if t == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if u != 0 {
		goto n
	}
	A = t
o:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+140))
	m.T0[ac].(func(*base.Module, int32, int32))(m, l0, A)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == k {
		b = k
		goto a
	}
	g = B
	goto c
n:
	v = 0
	i = v
	w = v
	x = u
p:
	W = *(*int32)(unsafe.Add(a, uint32(e)+36))
	y = W + i
	X = int32(*(*uint8)(unsafe.Add(a, uint32(y+16))))
	if X == 1 {
		goto q
	}
	j = x
r:
	z = w + 1
	if uint32(z) < uint32(j) {
		i = i + 24
		w = z
		x = j
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+36))
	A = aa
	goto o
q:
	Fn11805(m, y)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	j = Z
	goto r
j:
	d = l1
	E = D
s:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	if ah != 0 {
		goto t
	}
u:
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(d+16))) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d+33))))
	if ak != 0 {
		goto v
	}
w:
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(d+40))) = uint8(am)
	n = E + 2
	if g&-2 != n {
		d = d + 48
		E = n
		goto s
	}
	H = 0
	if g&1 == H {
		b = H
		goto a
	}
	I = n
	goto k
t:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ai + 1
	goto u
v:
	G = *(*int32)(unsafe.Add(a, uint32(d+24)))
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = al + 1
	goto w
l:
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ao + 1
	goto m
}
func Fn9198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, e, g, f, F, G, H, j, h, k, I, d, l, n, o, J int32
	var p, q, K, L, r, c, N, O, P, Q, i, R, s, t, u, S int32
	var T, v, U, V, w, x, y, z, W, A, B, C, X, Y, Z, aa int32
	var D, ab, ac, b int32
	E = m.G0
	e = E - 48
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	if f != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = I
e:
	l = -2
	switch l1 - 1 {
	case 0:
		goto f
	default:
		b = l
	case 2:
		goto g
	case 5:
		goto h
	case 9:
		goto i
	case 10:
		goto j
	case 13:
		goto k
	}
a:
	m.G0 = e + 48
	return b
d:
	F = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if F < 0 {
		goto l
	}
	H = Fn27949(m, f)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if H == 0 {
		h = j
		goto c
	}
	Fn27950(m, f)
	a = m.M
	h = j
c:
	if h < 0 {
		goto m
	}
	k = h
n:
	d = k
	goto e
l:
	G = *(*int32)(unsafe.Add(a, uint32(f)+56))
	h = G
	goto c
m:
	*(*int32)(unsafe.Add(a, _consts[26])) = 8
	k = -1
	goto n
j:
	B = -1
	if d == B {
		b = B
		goto a
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = C
	X = Fn12031(m, d, 3, e+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Fn9579(m, l3, 8437919, 9, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	Fn9579(m, l3, 8930665, 7, base.B2i32(X&4 == 0))
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	D = 3
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	Fn9579(m, l3, 8769666, D, int32(uint32(ab&8)>>(uint(D)%32)))
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	b = C
	goto a
i:
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		b = l
		goto a
	}
k:
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
		b = -1
		goto a
	}
h:
	i = -1
	if d == i {
		b = i
		goto a
	}
	if l3 == 1 {
		goto t
	}
	R = Fn12069(m, d, l2)
	a = m.M
	if R != 0 {
		b = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	b = 0
	goto a
g:
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
		goto u
	}
	if l3 == 0 {
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
		b = -1
		goto a
	}
f:
	n = -1
	if d == n {
		b = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	o = Fn12031(m, d, 3, e+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if l2 != 0 {
		goto y
	}
	p = 4
z:
	*(*int32)(unsafe.Add(a, uint32(e))) = o&-5 | p
	q = -1
	K = Fn12031(m, d, 4, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == -1 {
		goto A
	}
	r = int32(uint32(o^q)>>2) & 1
B:
	b = r
	goto a
b:
	return 0
y:
	p = 0
	goto z
A:
	r = q
	goto B
u:
	b = -1
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = -1
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Q | 64
	b = 0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = -1
	O = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if O == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 10
C:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = P | 64
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = N | 64
	b = 0
	goto a
t:
	b = 0
	goto a
s:
	U = Fn9199(m, l0, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U != 0 {
		goto D
	}
	w = 0
E:
	b = w
	goto a
r:
	u = 0
	S = Fn9199(m, l0, u)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S != 0 {
		goto F
	}
	v = u
G:
	b = v
	goto a
q:
	s = -1
	if d == s {
		goto H
	}
	t = 0
I:
	b = t
	goto a
H:
	t = s
	goto I
F:
	v = -1
	goto G
D:
	w = -1
	goto E
p:
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	if z < 0 {
		b = -1
		goto a
	}
	W = Fn12046(m, d, base.I64_extend_i32_u(z))
	a = m.M
	if W != 0 {
		goto J
	}
	A = 0
K:
	b = A
	goto a
o:
	x = -1
	if d == x {
		goto L
	}
	y = 0
M:
	b = y
	goto a
L:
	y = x
	goto M
J:
	A = -1
	goto K
}
func Fn9385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var j, e, k, a, l, f, n, c, d, t, g, u, v, w, o, x int32
	var h, y, z, A, p, q, i, r, s int32
	j = 0
	e = l2 | l3
	if int32(uint32(e&256)>>8) != 0 {
		goto g
	}
	k = j
h:
	if l5&65536 != 0 {
		goto i
	}
	a = k
j:
	l = 1
	f = 2
	n = 1022
	c = l3<<(uint(l)%32)&f | l3&n
	d = l2<<(uint(l)%32)&f | l2&n
	switch l1 - f {
	case 0, 1:
		goto k
	case 2, 10:
		goto l
	case 3:
		goto m
	case 4, 5:
		goto n
	case 6, 51:
		s = -1073741760
		goto c
	case 7, 8, 9:
		goto o
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50:
		goto p
	default:
	}
	if d != 16 {
		goto d
	}
	if c != 16 {
		goto d
	}
	if l4 < 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	g = t + l4*24
	u = int32(*(*uint8)(unsafe.Add(b, uint32(g)+4)))
	if u&1 == 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(g)+17)))
	if w != 1 {
		goto q
	}
a:
	return a | 48
g:
	k = 1073742084
	goto h
i:
	a = j
	goto j
c:
	return s
q:
	s = a | 16
	goto c
p:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	return a | 16
o:
	if l2&l3&64 != 0 {
		goto r
	}
	i = a
s:
	if (c|d)&958 != 0 {
		goto t
	}
	r = i
u:
	return r
m:
	return a | 16
l:
	q = 32
	if base.B2i32(d != q)&base.B2i32(c != q) == 0 {
		goto v
	}
	return a | 48
k:
	if d != 16 {
		goto e
	}
	if c != 16 {
		goto e
	}
	if l4 < 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	h = x + l4*24
	y = int32(*(*uint8)(unsafe.Add(b, uint32(h)+4)))
	if y&1 == 0 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(h)+16)))
	if z != 0 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(h)+17)))
	if A != 1 {
		goto w
	}
b:
	return a | 48
d:
	o = 32
	if base.B2i32(d != o)&base.B2i32(c != o) == 0 {
		goto x
	}
	if d != 128 {
		goto f
	}
	if c != 128 {
		goto f
	}
	return e&553646080 | a | 1073741952
x:
	return a | 32
f:
	if l2&l3&128 != 0 {
		return e&553646080 | a | 1073742000
	}
	return a | 48
e:
	p = 32
	if base.B2i32(d != p)&base.B2i32(c != p) == 0 {
		goto y
	}
	return a | 48
w:
	return a | 16
y:
	return a | 32
v:
	return a | 32
r:
	i = a | -1073741760
	goto s
t:
	r = i | 16
	goto u
}
func Fn9413(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, d, u, v, w, e, x, y, z, A, f, B, C, D, g, E int32
	var h, i, F, G, H, c, j, I, J, b, k, K, l, L, n, o int32
	var N, p, q, O, r, s, P int32
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	switch t - 42 {
	case 0, 120:
		goto b
	case 1, 2, 4, 5, 35, 83, 109, 110, 127, 156, 161, 166:
		goto c
	default:
	case 36, 84:
		goto d
	case 65:
		goto e
	case 145, 146, 153:
		goto f
	}
a:
	return
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(G+H<<4)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if j != 0 {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = 28
	s = base.I32_div_s(l1+O-q, r)
	P = *(*int32)(unsafe.Add(a, uint32(l2+s<<2)))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = q + (s-P)*r - l1
	goto a
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = 28
	i = base.I32_div_s(l1+E-g, h)
	F = *(*int32)(unsafe.Add(a, uint32(l2+i<<2)))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = g + (i-F)*h - l1
	return
e:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if A&1 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	C = base.I32_div_s(f-B, int32(7))
	D = *(*int32)(unsafe.Add(a, uint32(l2+C)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f + D*-28
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	y = base.I32_div_s(e-x, int32(7))
	z = *(*int32)(unsafe.Add(a, uint32(l2+y)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e + z*-28
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	v = base.I32_div_s(d-u, int32(7))
	w = *(*int32)(unsafe.Add(a, uint32(l2+v)))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d + w*-28
	return
g:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b = J
	k = j
i:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if K != 0 {
		goto j
	}
k:
	p = k - 1
	if p != 0 {
		b = b + (I<<1&8 ^ 24)
		k = p
		goto i
	}
	goto h
j:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	n = 28
	o = base.I32_div_s(l1+L-l, n)
	N = *(*int32)(unsafe.Add(a, uint32(l2+o<<2)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l + (o-N)*n - l1
	goto k
}
func Fn9442(m *base.Module, l0 int32) {
	a := m.M
	var b, d, h, e, i, c, f, j, g, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		goto f
	}
g:
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d&64 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	e = h - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	if d&128 != 0 {
		goto h
	}
	Fn9443(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto e
h:
	Fn28045(m, b)
	a = m.M
	goto a
c:
	return
f:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f&64 != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	g = j - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	if f&128 != 0 {
		goto i
	}
	Fn9443(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto g
i:
	Fn28045(m, c)
	a = m.M
	goto b
}
func Fn9757(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, F, b, j, G, f, H, I, k, l, J, c, n, o, p, q int32
	var r, K, s, t, u, v, w, x, y, L, d, N, O, P, z, A int32
	var B, e, g, Q, R, S, T, U, V, C, W, X, Y, Z, D, aa int32
	var h, ab, ac, ad, ae, af, E int32
	i = 0
	F = m.G0
	b = F - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&-2 != 2 {
		goto h
	}
	f = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 6 {
		goto i
	}
	k = 1
	l = Fn9547(m, f, k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto e
	}
	s = f
	t = 4
	u = k
j:
	v = s
	w = t
	x = u
	y = 9
k:
	Fn9530(m, y, x, 0, w, v)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N == 3 {
		goto l
	}
m:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(z) < 2 {
		goto d
	}
	A = c + 16
	B = A + z
	e = A
n:
	if uint32(B-2) < uint32(e) {
		goto d
	}
	g = Fn28008(m, e, 58, B-1-e)
	a = m.M
	if g == 0 {
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if Q != 58 {
		e = g + 1
		goto n
	}
	Fn9538(m, 1, 8470115, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
o:
	d = 0
	goto c
h:
	Fn9529(m, 2, 3)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		v = i
		w = 0
		x = i
		y = 1
		goto k
	}
a:
	return
e:
	if j == 2 {
		d = 0
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if n == 3 {
		d = 1
		goto c
	}
	o = 2
	if n == o {
		goto o
	}
	p = 3
	q = l0 + 80
	r = Fn9550(m, q, p)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if r == 2 {
		s = q
		t = o
		u = p
		goto j
	}
	d = base.B2i32(r != 0)
	goto c
i:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	c = I
	goto e
l:
	Fn11872(m, 8192, 8399562, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[55]))
	if P != 0 {
		goto b
	}
	goto m
d:
	if d != 0 {
		goto p
	}
q:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if U != 7 {
		goto f
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	if V == 0 {
		goto f
	}
	C = l0 - -64
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	X = Fn9758(m, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto b
	}
	Fn9759(m, b, C)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2147483392
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ac&64 == 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	ae = Fn9952(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto t
	}
	E = 2
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	goto b
p:
	Fn11872(m, 2, 9211331, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[55]))
	if T != 0 {
		goto b
	}
	goto q
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if D&65280 == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ab + 1
	goto g
r:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
	goto s
t:
	E = 3
	goto u
}
func Fn9918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, c, h, f, i, t, u, v, w, x, y, z, A, B, C, D int32
	var b, E, j, F, G, k, H, I, J, g, l, n, K, L, N, O int32
	var P, o, p, Q, R, d, e, q, S, T, r, U, V, W, X int32
	s = m.G0
	c = s - 48
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if base.B2i32(4 <= uint32(i-512))&base.B2i32(2 < uint32(i-768)) == 0 {
		goto e
	}
f:
	Fn9928(m, c+24, f, 512)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(w) < uint32(c) {
		goto g
	}
	Fn9882(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	u = t | 32768
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(u)
	goto f
a:
	return 0
g:
	x = *(*int32)(unsafe.Add(a, _consts[77]))
	Fn9910(m, c, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn9911(m, x, c, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l4 != 0 {
		goto h
	}
	C = Fn9866(m, l0, 173, c, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = C
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if E == 1 {
		goto j
	}
k:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if n == 1 {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(n)
	Q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
c:
	if l3 == 0 {
		goto d
	}
	switch l2 - 1 {
	case 0, 3:
		goto m
	default:
	}
d:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if d == 173 {
		goto n
	}
	e = 3
o:
	switch l2 - 1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	default:
	}
	q = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(q)
b:
	m.G0 = c + 48
	return b
h:
	A = Fn9927(m, l0, 173, c, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = A
	goto i
j:
	j = *(*int32)(unsafe.Add(a, _consts[78]))
	F = *(*int32)(unsafe.Add(a, uint32(j)+124))
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = F + G<<4
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if H != 6 {
		goto u
	}
	g = j
v:
	l = *(*int32)(unsafe.Add(a, uint32(g)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = l + 12
	goto k
u:
	Fn11647(m, k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[78]))
	g = J
	goto v
l:
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(c)+32))
	N = Fn9923(m, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if P == 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[78]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = p + 4
	goto c
m:
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R | 1
	goto d
n:
	e = 1
	goto o
t:
	W = e*5 + d
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(W)
	goto b
s:
	V = e<<2 + d
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(V)
	goto b
r:
	r = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(r)
	U = e*3 + d
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(U)
	goto b
q:
	T = e<<1 + d
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(T)
	goto b
p:
	S = e + d
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(S)
	goto b
}
func Fn10350(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, n, B, C, D, o, E, p, q, r, s, F, G, H, I int32
	var c, t, g, u, J, K, L, N, O, h, P, Q, R, S, T, v int32
	var U, i, V, d, j, W, w, X, e, Y, k, Z, aa, l, x, ab int32
	var f, ac, y, ad, ae, af, ag, z int32
	A = m.G0
	b = A - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if B != 1 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch C {
	case 0:
		goto i
	case 1:
		goto e
	default:
	}
c:
	r = b + 12
	s = Fn10103(m, r, n, 1, l1, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if s != 0 {
		c = s
		t = r
		goto f
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if G&6 != 0 {
		goto j
	}
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = I
l:
	m.G0 = b + 16
	return z
f:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	J = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if J&33554431 != 0 {
		goto m
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if N == 0 {
		d = c
		goto g
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if O == 10 {
		goto n
	}
	i = c
o:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	d = i
g:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	W = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if w&65280 == 0 {
		e = d
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 1
	e = d
d:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Y == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + aa
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	if x&65280 == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ab + 1
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	y = ac - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y == 0 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ae&-1008 != 0 {
		goto b
	}
	Fn11215(m, f)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = ag + 56
	goto l
e:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = E + n
	q = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if q == 0 {
		goto c
	}
	c = q
	t = p + 8
	goto f
i:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = 1
	if uint32(o) < uint32(D&15-o) {
		goto c
	}
	goto e
a:
	return 0
j:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = 0
	goto k
m:
	K = Fn10323(m, u, c, g, b+8, 1, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = K
	goto d
n:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if P != 0 {
		goto q
	}
	v = h + 8
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if U == 0 {
		d = v
		goto g
	}
	i = v
	goto o
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	S = Fn10107(m, c, g, 1, int32(uint32(R)>>31), b+8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = S
	goto d
p:
	Fn11804(m, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, D, E, F, G, g, t, b, h, H, i, j, I, o, p, c int32
	var J, K, L, N, O, d, P, Q, R, u, S, k, v, T, U, l int32
	var q, w, r, V, W, e, s, x, y, X, Y, f, n, z, A, B int32
	var Z int64
	C = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	E = Fn10109(m, l0, l2, int32(uint32(D)>>31), 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto e
	}
	B = 25638056
f:
	return B
a:
	return 0
e:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if G != 10 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if t&1 == 0 {
		goto g
	}
	b = t & -2
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 1 {
		goto h
	}
	i = b + 8
	if h == 0 {
		p = i
		goto c
	}
	j = i
i:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if I == l0 {
		p = j
		goto c
	}
	o = j + 4
	if uint32(o) < uint32(i+h<<2) {
		j = o
		goto i
	}
	p = o
c:
	c = h - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	J = *(*int32)(unsafe.Add(a, uint32(i+c<<2)))
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	if uint32(c) < 4 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if K != c<<2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c << 1
	L = Fn9491(m, b, c<<3+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = L | 1
b:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if O != 10 {
		goto j
	}
	if l1 == l2 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	k = u
	v = S + 1
l:
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if T != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	l = k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if q != 0 {
		goto p
	}
	A = l0
q:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = A
	B = l1
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	goto b
h:
	Fn9443(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	goto b
j:
	d = Fn9465(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 778
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Z
	k = d
	v = 2
	goto l
k:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = R
	goto o
m:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = U
	goto n
p:
	w = 1
	if q&w == 0 {
		goto r
	}
	e = q & -2
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if s != x {
		f = e
		n = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s << 1
	y = Fn9491(m, e, s<<3+8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	f = y
	n = Y
d:
	z = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = n + z
	*(*int32)(unsafe.Add(a, uint32(f+n<<2)+8)) = l0
	A = f | z
	goto q
r:
	r = Fn9464(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(r))) = 17179869185
	f = r
	n = w
	goto d
}
func Fn10738(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, c, w, i, H, I, f, J, K, g, L, j, k, e, l, n int32
	var N, o, p, q, x, y, z, r, A, s, O, P, Q, R, B, t int32
	var S, T, C, b, D, U, u, V, d, h, E, W, F, X, G, Y int32
	var Z, aa, ab int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = w | 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = H + I
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if i == J {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g != 0 {
		goto i
	}
j:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t&16384 == 0 {
		u = v
		goto k
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch S - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
		b = g
	}
a:
	D = b + 1
	if D != 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = U
k:
	V = *(*int32)(unsafe.Add(a, uint32(u)+24))
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = V & 2147483647
b:
	return l1 + 28
n:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(D) <= 12 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(F) <= uint32(b) {
		goto p
	}
	G = b
q:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+28))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+G*20)+11)))
	if Z&6 == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aa | -2147483648
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = K
	goto a
i:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(L)))
	k = w
	e = 0
r:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != j {
		goto s
	}
t:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch O - 1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
		b = e
		goto a
	}
w:
	goto j
f:
	B = e + 1
	if g != B {
		k = k + 20
		e = B
		goto r
	}
	goto w
s:
	n = *(*int32)(unsafe.Add(a, uint32(j)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if n != N {
		goto f
	}
	o = 0
	if n == o {
		s = o
		goto g
	}
	p = j + 16
	q = l + 16
	x = n
x:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if y == z {
		goto y
	}
	s = y - z
g:
	if s != 0 {
		goto f
	}
	goto t
y:
	r = 1
	A = x - r
	if A != 0 {
		p = p + r
		q = q + r
		x = A
		goto x
	}
	s = o
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	b = e
	goto a
u:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if R&8 != 0 {
		b = e
		goto a
	}
	goto c
v:
	P = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if P == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if Q&64 == 0 {
		goto c
	}
	b = e
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	b = C
	goto a
l:
	if t&524288 != 0 {
		b = g
		goto a
	}
	goto d
m:
	if t&4194304 == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if T == 0 {
		goto d
	}
	b = g
	goto a
o:
	E = *(*int32)(unsafe.Add(a, uint32(d)+24))
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if int32(uint32(W)>>(uint(b<<1)%32))&768 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = E & 2147483647
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = E | -2147483648
	goto b
e:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ab & 2147483647
	goto b
p:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if X&64 == 0 {
		goto e
	}
	G = F
	goto q
}
func Fn10908(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, f, k, l, F, n, g, G, H, I, J, h, K int32
	var c, o, p, L, q, N, O, P, Q, e, R, S, r, T, b, U int32
	var i, V, s, W, t, X, Y, Z, aa, u, ab, v, ac, ad, w, x int32
	var ae, af, ag, y, z, ah, A, ai, aj, j, d, ak int32
	_, _ = ac, af
	B = m.G0
	m.G0 = B - 32
	C = m.G0
	if C < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + E
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if k != 8 {
		goto h
	}
	n = f
i:
	g = l0 + D
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if G != 6 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	c = 0
	o = H
k:
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = L & 1
	N = *(*int32)(unsafe.Add(a, uint32(p)+20))
	O = *(*int32)(unsafe.Add(a, uint32(N)+40))
	P = m.T0[O].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, o, q, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	e = P ^ q
	if c == 0 {
		b = e
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if R&64 != 0 {
		b = e
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	r = S - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		b = e
		goto a
	}
	Fn9443(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	b = e
a:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if V == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	t = W - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11804(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
d:
	Z = *(*int32)(unsafe.Add(a, _consts[55]))
	if Z != 0 {
		goto l
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if u != 18 {
		goto m
	}
	if b != 0 {
		goto n
	}
	ac = 25493620
	ad = *(*int32)(unsafe.Add(a, _consts[79]))
	w = ad - 1
	*(*int32)(unsafe.Add(a, _consts[79])) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if w == 0 {
		goto o
	}
p:
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if ae == 1 {
		A = x
		goto e
	}
	j = x
f:
	d = j
c:
	ak = m.G0
	m.G0 = ak + 32
	return d
g:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = Fn11650(m, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if h == 0 {
		b = 0
		goto a
	}
	c = h
	o = h
	goto k
q:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = J & 1
	goto a
r:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = I & 1
	goto a
h:
	if k != 10 {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if F != 8 {
		goto r
	}
	n = l + 8
	goto i
b:
	return 0
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = aa
	goto c
e:
	ai = Fn10127(m, l0, A)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	j = ai
	goto f
s:
	if b == 0 {
		goto t
	}
	af = 25493620
	ag = *(*int32)(unsafe.Add(a, _consts[79]))
	y = ag - 1
	*(*int32)(unsafe.Add(a, _consts[79])) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if y == 0 {
		goto u
	}
v:
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if ah != 1 {
		j = z
		goto f
	}
	A = z
	goto e
m:
	if u == 34 {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto w
	}
	v = 2
x:
	*(*int32)(unsafe.Add(a, uint32(l0+ab)+8)) = v
	d = l1 + 28
	goto c
w:
	v = 3
	goto x
n:
	d = l1 + 56
	goto c
o:
	*(*int32)(unsafe.Add(a, _consts[79])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
t:
	d = l1 + 56
	goto c
u:
	*(*int32)(unsafe.Add(a, _consts[79])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto v
}
func Fn11048(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, w, x, y, k, c, d, e, z, A, f, B, C, D, b, E int32
	var F, G, g, H, l, I, n, J, K, L, N, o, p, h, O, P int32
	var q, Q, r, R, S, T, U, V, W, X, Y, i, Z, s, aa, t int32
	var ab, ac, ad, ae, u, af, ag, ah, v, ai int32
	_ = ad
	j = 0
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + y
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if d&6 != 0 {
		goto g
	}
	switch d - 1 {
	case 0:
		goto h
	default:
		b = j
	case 7:
		goto i
	}
a:
	E = *(*int32)(unsafe.Add(a, _consts[55]))
	if E != 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, _consts[81]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = *(*int32)(unsafe.Add(a, uint32(N+o<<2)))
	h = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if h&1 != 0 {
		goto k
	}
	q = h
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Q == 1 {
		goto m
	}
	r = 25643192
n:
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	S = *(*int32)(unsafe.Add(a, uint32(q+R<<2)))
	if S != 3 {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, _consts[82]))
	V = *(*int32)(unsafe.Add(a, uint32(U+o<<2)))
	m.T0[V].(func(*base.Module, int32, int32))(m, k, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
p:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if X&6 == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if Z == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	t = aa - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11804(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
c:
	ad = 25493620
	ae = *(*int32)(unsafe.Add(a, _consts[79]))
	u = ae - 1
	*(*int32)(unsafe.Add(a, _consts[79])) = u
	if u == 0 {
		goto q
	}
r:
	af = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if af == 1 {
		goto s
	}
e:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = ah + 28
t:
	ai = m.G0
	m.G0 = ai + 32
	return v
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if d == 2 {
		goto u
	}
	e = l0 + c
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if z != 10 {
		b = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	b = A + 8
	goto a
u:
	b = l0 + c
	goto a
i:
	f = l0 + c
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch B {
	case 0:
		goto v
	default:
		b = f
		goto a
	case 10:
		goto w
	}
h:
	b = c
	goto a
w:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	b = D + 8
	goto a
v:
	Fn10105(m, c, l0)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		b = 25638056
		goto a
	}
b:
	return 0
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if F&6 == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if H == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	n = I - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn11804(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = L
	goto t
k:
	O = *(*int32)(unsafe.Add(a, _consts[83]))
	P = *(*int32)(unsafe.Add(a, uint32(O+h)))
	q = P
	goto l
m:
	r = 25643196
	goto n
o:
	Fn10079(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[79])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto r
s:
	Fn10114(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn11387(m *base.Module, l0 int32) {
	a := m.M
	var o, H, c, d, I, J, K, p, L, q, N, r, s, e, O, P int32
	var t, i, j, k, u, Q, R, f, v, S, b, T, l, w, U, V int32
	var W, x, X, y, Y, z, Z, aa, ab, ac, n, g, ad, ae, af, ag int32
	var ah, ai, aj, A, B, ak, al, am, C, an, h, ao, D, ap, aq, ar int32
	var E, as, at, au, av, F, aw, ax, G, ay, az, aA, aB int32
	var aC, aD, aE, aF int64
	_, _, _ = U, aw, aA
	o = 0
	H = m.G0
	c = H - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, _consts[84]))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if I&4 != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q+(N|l0)<<2)))
	if r == -1 {
		i = o
		goto c
	}
	s = r
g:
	e = s + q
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if O != l0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if P != 0 {
		goto d
	}
	j = e
e:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	u = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if u != 0 {
		goto h
	}
i:
	Fn11379(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = az&-524297 | 8
	aA = Fn11319(m, d, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.G0 = c + 32
	return
c:
	j = i
	goto e
f:
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(l0) < uint32(J) {
		goto j
	}
k:
	j = 0
	goto e
j:
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	p = K + l0<<4
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if L != 0 {
		i = p
		goto c
	}
	goto k
l:
	i = o
	goto c
d:
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t != -1 {
		s = t
		goto g
	}
	goto l
h:
	Q = *(*int32)(unsafe.Add(a, uint32(k)+8))
	R = *(*int32)(unsafe.Add(a, uint32(k)+16))
	f = R
	v = u
m:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if S == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	switch T {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = *(*int32)(unsafe.Add(a, uint32(am)+28))
	an = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if an&33554431 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if ao&33554431 != 0 {
		goto r
	}
	E = h
s:
	Fn11359(m, E)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	goto i
b:
	G = v - 1
	if G != 0 {
		f = f + (Q<<1&8 ^ 24)
		v = G
		goto m
	}
	goto t
p:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = 1
	aw = Fn11372(m, at, au, av, F, F)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
q:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if ad&33554431 != 0 {
		goto u
	}
	A = n
	B = g
v:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn11377(m, B, A, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	x = b + 160
	X = *(*int32)(unsafe.Add(a, uint32(b)+316))
	y = b + 4
	Y = *(*int32)(unsafe.Add(a, uint32(b)+320))
	z = Fn11388(m, x, X, y, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if z == 2 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+316))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Fn11389(m, x, aa, y, ab, z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w&524288 == 0 {
		goto b
	}
	U = 25637960
	V = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = w << 8 >> 31 & l
	Fn11387(m, l)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		*(*int32)(unsafe.Add(a, _consts[85])) = V
		goto b
	}
a:
	return
u:
	ae = *(*int32)(unsafe.Add(a, uint32(n)+24))
	af = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aC = *(*int64)(unsafe.Add(a, uint32(g)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(n)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aD
	ag = Fn11360(m, af, c+24, ae, c+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 2 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = aj
	B = ai
	goto v
r:
	D = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aE = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(C+4)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aF
	ap = Fn11360(m, D, c+8, D, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 2 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = ar
	goto s
}
func Fn11609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, E, F, G, H, b, I, J, i, K, p, d, q, r, L, N int32
	var O, j, s, P, Q, t, R, u, c, k, f, v, S, T, U, w int32
	var g, x, y, V, z, W, l, e, X, Y, Z, aa, ab, ac, ad, A int32
	var ae, af, ag, ah, ai, aj, B, ak, n, al, am, h, C, an, D, ao int32
	var ap int32
	_, _, _ = P, aa, ah
	o = 0
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < o {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	b = m.T0[H].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[55]))
	if J != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	if K&32 == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if p == 0 {
		goto e
	}
	d = b + 44
	q = p
	r = o
g:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d-4))))
	if L != 0 {
		goto h
	}
	j = q
i:
	s = r + 1
	if uint32(s) < uint32(j) {
		d = d + 16
		q = j
		r = s
		goto g
	}
e:
	P = 25638380
	Q = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if t == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	u = 0
	c = R
	k = t - 1
	f = u
	v = u
j:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if S&4 != 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = U
	g = T
	x = f
	y = c + 24
l:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch V {
	case 0:
		goto m
	default:
		l = c
	case 10:
		goto n
	}
o:
	if g == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+24))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, g, l, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
d:
	aj = *(*int32)(unsafe.Add(a, _consts[55]))
	if aj != 0 {
		goto c
	}
m:
	if k == 0 {
		goto c
	}
	c = y
	k = k - 1
	f = x
	v = g
	goto j
f:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ap = m.G0
	m.G0 = ap + 32
	return b
a:
	return 0
b:
	goto q
h:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = N | 2
	O = *(*int32)(unsafe.Add(a, uint32(i)+24))
	j = O
	goto i
c:
	*(*int32)(unsafe.Add(a, _consts[57])) = Q
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n)+18)))
	if al&32 == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if am == 0 {
		goto b
	}
	h = b + 44
	C = 0
r:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = an & -3
	D = C + 1
	ao = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if uint32(D) < uint32(ao) {
		h = h + 16
		C = D
		goto r
	}
	goto b
s:
	B = 0
	Fn11878(m, B, 8549380, B)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
k:
	w = f
	g = v
	x = f + 1
	y = c + 16
	goto l
n:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if W != 1 {
		goto s
	}
	l = z + 8
	goto o
p:
	e = Fn11648(m, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, e, l, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ac&64 != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	A = ad - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto d
	}
	Fn9443(m, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn11643(m *base.Module, l0 int32) {
	a := m.M
	var p, b, g, q, r, s, t, c, u, v, w, h, x, y, z, A int32
	var i, B, C, D, E, F, G, H, I, J, K, j, L, d, k, N int32
	var O, e, f, P, l, Q int32
	var R, n, S, o float64
	var T int64
	p = m.G0
	b = p - 32
	m.G0 = b
c:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if g != 10 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k == 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k - 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if l&65280 == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Q + 1
	goto c
a:
	m.G0 = b + 32
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
d:
	switch g - 3 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto a
	case 3:
		goto i
	case 4:
		goto j
	case 5:
	case 6:
		goto k
	default:
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(i)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+72))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, i, b+16, 5)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == -1 {
		goto l
	}
m:
	Fn11805(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	j = 5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	S = *(*float64)(unsafe.Add(a, uint32(b)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if L == j {
		goto n
	}
	o = float64(1)
o:
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	goto a
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	Fn11805(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	if z != 0 {
		goto p
	}
	n = float64(0)
q:
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	goto a
i:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = Fn11789(m, c+16, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = R
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if v&64 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	h = w - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(t)
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	Fn11805(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(r)
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto a
b:
	return
p:
	n = float64(1)
	goto q
l:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	I = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	Fn11872(m, 2, 8565988, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto m
n:
	o = S
	goto o
e:
	T = *(*int64)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	Fn9486(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn11646(m *base.Module, l0 int32) {
	a := m.M
	var v, b, i, w, x, y, j, z, k, A, B, l, n, c, C, D int32
	var e, E, F, o, G, H, I, J, p, q, K, L, N, O, P, Q int32
	var R, S, T, U, r, s, d, t, V, W, f, g, X, u, Y int32
	var h float64
	var Z int64
	v = m.G0
	b = v - 32
	m.G0 = b
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i != 10 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if t == 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t - 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	u = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if u&65280 == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Y + 1
	goto c
a:
	m.G0 = b + 32
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto a
e:
	switch i - 2 {
	case 0, 1:
		goto a
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
	case 7:
		goto l
	default:
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(q)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)+72))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, q, b+16, 18)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N == -1 {
		goto m
	}
n:
	Fn11805(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r&-2 != 2 {
		goto o
	}
	s = r
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	goto a
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+24))
	Fn11805(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I != 0 {
		goto q
	}
	p = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	goto a
j:
	n = 2
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch C {
	case 0:
		e = n
		goto d
	case 1:
		goto s
	default:
	}
t:
	e = 3
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if E&64 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	o = F - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
i:
	h = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_ne(h, h) != 0 {
		goto u
	}
v:
	if base.F64_ne(h, float64(0)) != 0 {
		goto w
	}
	l = 2
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	goto a
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z != 0 {
		goto y
	}
	k = 2
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	goto a
l:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	Fn11805(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		goto A
	}
	j = 2
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	goto a
b:
	return
A:
	j = 3
	goto B
y:
	k = 3
	goto z
u:
	Fn11645(m, 18)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	Fn11805(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto v
w:
	l = 3
	goto x
s:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if D == 48 {
		e = n
		goto d
	}
	goto t
q:
	p = 3
	goto r
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+16))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	S = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	Fn11872(m, 2, 8565988, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto n
o:
	s = 3
	goto p
f:
	Z = *(*int64)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	Fn9486(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn11728(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, ap, e, b, f, A, l, aq, B, C, D, r, E, ar, as, F int32
	var at, G, c, au, av, H, aw, I, J, K, s, L, ax, ay, az, h int32
	var t, N, aA, O, aB, aC, aD, n, P, Q, aE, R, aF, S, o, aG int32
	var aH, i, T, aI, aJ, U, aK, aL, aM, aN, V, W, j, u, aO, aP int32
	var aQ, aR, v, X, aS, Y, Z, aa, w, ab, aT, aU, ac, aV, ad, d int32
	var aW, aX, ae, aY, af, ag, ah, x, ai, aZ, a0, a1, k, y, aj, a2 int32
	var ak, a3, a4, a5, p, al, am, a6, an, a7, ao, q, a8, a9, g int32
	var ba, bb int64
	z = 0
	ap = m.G0
	e = ap - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b&33554431 == z {
		goto h
	}
	if b&262144 != 0 {
		goto g
	}
	f = b & 262143
	if f != 0 {
		goto i
	}
	A = 0
j:
	if A != 0 {
		goto g
	}
	if f&(f-1) == 0 {
		goto c
	}
	if f == 12 {
		goto c
	}
	if f == 1022 {
		goto c
	}
g:
	l = Fn9680(m, 144)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if b&4194304 != 0 {
		goto k
	}
	if b&16777216 == 0 {
		i = l
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if au&64 == 0 {
		goto l
	}
m:
	H = Fn9669(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+260))
	s = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if I == s {
		goto n
	}
	h = I
	t = J
o:
	N = *(*int32)(unsafe.Add(a, uint32(t)+264))
	aA = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if aA == h {
		goto p
	}
	n = h
	P = t
q:
	Q = *(*int32)(unsafe.Add(a, uint32(P)+84))
	aE = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if aE != n {
		goto r
	}
	R = 16
	aF = Fn11678(m, c+R, n, Q+R, n)
	a = m.M
	if aF != 0 {
		goto s
	}
	S = 3
t:
	o = S
e:
	*(*uint16)(unsafe.Add(a, uint32(H)+2)) = uint16(base.B2i32(o != 0))
	aG = Fn9684(m, l, H)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	i = aG
d:
	T = 12
	if b&T != T {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, _consts[3]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+212))
	U = Fn9669(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 1
	*(*uint16)(unsafe.Add(a, uint32(U)+2)) = uint16(aL)
	aM = Fn9684(m, i, U)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	V = aM
	W = b & 262131
v:
	j = 1
	u = V
w:
	if j&W != 0 {
		goto x
	}
	v = u
y:
	if uint32(j) < 131072 {
		j = j << 1
		u = v
		goto w
	}
	g = v
b:
	m.G0 = e + 16
	return g
h:
	g = z
	goto b
c:
	if b&524288 != 0 {
		goto z
	}
	if b&16777216 != 0 {
		goto A
	}
	a8 = Fn11731(m, f)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	g = a8
	goto b
i:
	A = b & 29360128
	goto j
a:
	return 0
k:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == 0 {
		i = l
		goto d
	}
	D = B + 4
	r = D
	E = l
B:
	ba = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ba
	ar = Fn11728(m, e+8)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	F = Fn9684(m, E, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	G = r + 8
	if uint32(G) < uint32(D+C<<3) {
		r = G
		E = F
		goto B
	}
	i = F
	goto d
l:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
	goto m
n:
	L = 16
	ax = Fn11678(m, c+L, s, K+L, s)
	a = m.M
	if ax != 0 {
		ay = *(*int32)(unsafe.Add(a, _consts[3]))
		az = *(*int32)(unsafe.Add(a, uint32(c)+12))
		h = az
		t = ay
		goto o
	}
	o = 1
	goto e
p:
	O = 16
	aB = Fn11678(m, c+O, h, N+O, h)
	a = m.M
	if aB != 0 {
		aC = *(*int32)(unsafe.Add(a, _consts[3]))
		aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
		n = aD
		P = aC
		goto q
	}
	o = 2
	goto e
r:
	o = 0
	goto e
s:
	S = 0
	goto t
u:
	V = i
	W = b & 262143
	goto v
x:
	aO = Fn11731(m, j)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn9684(m, u, aO)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	v = aQ
	goto y
z:
	X = Fn9680(m, 145)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z == 0 {
		g = X
		goto b
	}
	aa = Y + 4
	w = aa
	ab = X
C:
	bb = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bb
	aT = Fn11728(m, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ac = Fn9684(m, ab, aT)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ad = w + 8
	if uint32(ad) < uint32(aa+Z<<3) {
		w = ad
		ab = ac
		goto C
	}
	g = ac
	goto b
A:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aW&64 == 0 {
		goto D
	}
E:
	ae = Fn9669(m, d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+260))
	x = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if af == x {
		goto F
	}
	k = af
	y = ag
G:
	aj = *(*int32)(unsafe.Add(a, uint32(y)+264))
	a2 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if a2 == k {
		goto H
	}
	p = k
	al = y
I:
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	a6 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if a6 != p {
		goto J
	}
	an = 16
	a7 = Fn11678(m, d+an, p, am+an, p)
	a = m.M
	if a7 != 0 {
		goto K
	}
	ao = 3
L:
	q = ao
f:
	*(*uint16)(unsafe.Add(a, uint32(ae)+2)) = uint16(base.B2i32(q != 0))
	g = ae
	goto b
D:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aX + 1
	goto E
F:
	ai = 16
	aZ = Fn11678(m, d+ai, x, ah+ai, x)
	a = m.M
	if aZ != 0 {
		a0 = *(*int32)(unsafe.Add(a, _consts[3]))
		a1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
		k = a1
		y = a0
		goto G
	}
	q = 1
	goto f
H:
	ak = 16
	a3 = Fn11678(m, d+ak, k, aj+ak, k)
	a = m.M
	if a3 != 0 {
		a4 = *(*int32)(unsafe.Add(a, _consts[3]))
		a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
		p = a5
		al = a4
		goto I
	}
	q = 2
	goto f
J:
	q = 0
	goto f
K:
	ao = 0
	goto L
}
func Fn11781(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, g, w, x, b, y, z, Y, Z, aa, ab, ac, ad, ae, af, e int32
	var A, B, C, h, D, c, d, ag, i, E, ah, j, F, ai, k, G int32
	var aj, l, H, ak, n, I, al, J, K, am, o, L, N, an, O, P int32
	var p, ao, q, ap, r, s, t, Q, R, S, u, T, v, U, f, aq int32
	var V, ar, as, at, W int32
	_ = as
	X = m.G0
	g = X - 16
	m.G0 = g
	w = 5381
	if 8 <= uint32(l1) {
		goto j
	}
	D = l1
	c = l0
	d = w
k:
	switch D - 1 {
	case 0:
		J = c
		K = d
		goto a
	case 1:
		n = c
		I = d
		goto b
	case 2:
		l = c
		H = d
		goto c
	case 3:
		k = c
		G = d
		goto d
	case 4:
		j = c
		F = d
		goto e
	case 5:
		i = c
		E = d
		goto f
	case 6:
		goto l
	default:
		o = d
	}
m:
	L = o | -2147483648
	N = *(*int32)(unsafe.Add(a, _consts[88]))
	an = *(*int32)(unsafe.Add(a, _consts[89]))
	O = *(*int32)(unsafe.Add(a, uint32(N+(o|an)<<2)))
	if O != -1 {
		goto n
	}
o:
	f = Fn9441(m, l1&-8+24)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	V = f + 16
	if l1 != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = L
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+V))) = uint8(ar)
	*(*int64)(unsafe.Add(a, uint32(f))) = 2018634629121
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	as = Fn11292(m, 25643212, f, g)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto g
	}
	W = f
r:
	m.G0 = g + 16
	return W
j:
	x = l1
	b = l0
	y = w
s:
	z = 7
	Y = int32(*(*int8)(unsafe.Add(a, uint32(b+z))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(b+6))))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(b+5))))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(b+4))))
	ac = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
	ad = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	ae = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	af = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	e = 33
	A = Y + (Z+(aa+(ab+(ac+(ad+(ae+(af+y*e)*e)*e)*e)*e)*e)*e)*e
	B = 8
	C = b + B
	h = x - B
	if uint32(z) < uint32(h) {
		x = h
		b = C
		y = A
		goto s
	}
	D = h
	c = C
	d = A
	goto k
a:
	am = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	o = am + K*33
	goto m
b:
	al = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	J = n + 1
	K = al + I*33
	goto a
c:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	n = l + 1
	I = ak + H*33
	goto b
d:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	l = k + 1
	H = aj + G*33
	goto c
e:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	k = j + 1
	G = ai + F*33
	goto d
f:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	j = i + 1
	F = ah + E*33
	goto e
l:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	i = c + 1
	E = ag + d*33
	goto f
n:
	P = O
t:
	p = P + N
	ao = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if ao != L {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ap != l1 {
		goto h
	}
	r = 0
	if l1 == r {
		v = r
		goto i
	}
	s = q + 16
	t = l0
	Q = l1
u:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if R == S {
		goto v
	}
	v = R - S
i:
	if v == 0 {
		W = q
		goto r
	}
h:
	U = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if U != -1 {
		P = U
		goto t
	}
	goto o
v:
	u = 1
	T = Q - u
	if T != 0 {
		s = s + u
		t = t + u
		Q = T
		goto u
	}
	v = r
	goto i
g:
	return 0
p:
	base.MemoryCopy(m, V, l0, l1)
	goto q
}
func Fn12196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, J, e, k, i, f, j, v, l, w, x, y, z, n, o, p int32
	var K, A, L, N, O, B, P, Q, R, S, T, b, C, q, U, V int32
	var W, D, r, d, E, X, Y, Z, aa, ab, ac, ad, F, s, c, t int32
	var ae, af, ag, ah, G, u, ai, aj, ak, al, g int32
	var H, I int64
	_ = ak
	h = 0
	J = m.G0
	e = J - 16
	m.G0 = e
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	if l2 == h {
		g = h
		goto a
	}
	k = l2
	i = h
	f = 9
	j = h
i:
	v = 0
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch l - 114 {
	case 0:
		n = v
		o = f
		p = j
		goto d
	case 1:
		goto j
	case 2, 3, 4:
		goto k
	case 5:
		goto l
	default:
	}
	if l == 0 {
		goto m
	}
k:
	w = base.I32_extend8_s(l) - 48
	if uint32(w) < 10 {
		goto n
	}
	x = f
o:
	y = x
	z = j
p:
	n = i
	o = y
	p = z
d:
	k = k + 1
	i = n
	f = o
	j = p
	goto i
a:
	m.G0 = e + 16
	return g
m:
	K = Fn28022(m, e)
	a = m.M
	if i != 0 {
		goto q
	}
	A = 114
r:
	*(*uint16)(unsafe.Add(a, uint32(K+e))) = uint16(A)
	L = Fn28022(m, e)
	a = m.M
	N = 98
	*(*uint16)(unsafe.Add(a, uint32(L+e))) = uint16(N)
	if l3 == 0 {
		goto s
	}
	S = Fn27944(m, l1, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	b = S
e:
	if b == 0 {
		g = v
		goto a
	}
	if i != 0 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab < 0 {
		goto u
	}
	ad = Fn27949(m, b)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if ad == 0 {
		s = F
		goto f
	}
	Fn27950(m, b)
	a = m.M
	s = F
f:
	if int32(uint32(s)>>5)&1 != 0 {
		goto b
	}
	c = Fn28044(m, 5068)
	a = m.M
	if c == 0 {
		goto b
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[90]))) = uint8(t)
	I = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))) = I
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[92]))) = I
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[93]))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	ae = Fn12191(m, c+5012, j)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	if ae != 0 {
		G = c
		goto g
	}
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[90]))) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96]))) = c + 4
	g = c
	goto a
j:
	y = f
	z = 1
	goto p
l:
	n = 1
	o = f
	p = j
	goto d
n:
	x = w
	goto o
q:
	A = 119
	goto r
s:
	if l0 != 0 {
		goto v
	}
w:
	if i != 0 {
		goto x
	}
	B = 24630640
y:
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	b = P
	goto e
z:
	Q = Fn27962(m, l0, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	b = Q
	goto e
v:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if O != 0 {
		goto z
	}
	goto w
x:
	B = 24630644
	goto y
c:
	return 0
b:
	u = 0
	ai = *(*int32)(unsafe.Add(a, _consts[97]))
	if b == ai {
		g = u
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[98]))
	if b == aj {
		g = u
		goto a
	}
	ak = Fn27952(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	g = u
	goto a
g:
	Fn28045(m, G)
	a = m.M
	goto b
t:
	C = 1
	if f <= C {
		goto A
	}
	q = f
B:
	if uint32(q-10) < 4294967287 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if U < 0 {
		goto C
	}
	W = Fn27949(m, b)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if W == 0 {
		r = D
		goto h
	}
	Fn27950(m, b)
	a = m.M
	r = D
h:
	if int32(uint32(r)>>5)&1 != 0 {
		goto b
	}
	d = Fn28044(m, 5068)
	a = m.M
	if d == 0 {
		goto b
	}
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[90]))) = uint8(E)
	H = 0
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[91]))) = H
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94]))) = E
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[92]))) = H
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[93]))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Y = Fn12184(m, d+5012, q, 30)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if Y != 0 {
		G = d
		goto g
	}
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[90]))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95]))) = 0
	g = d
	goto a
A:
	q = C
	goto B
C:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	r = V
	goto h
u:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	s = ac
	goto f
}
func Fn12256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.M
	var p, q, w, x, N, r, a, b, g, O, y, P, z, A, j, B int32
	var C, s, t, k, D, h, i, E, F, Q, R, G, H, I, J, l int32
	var u, n, v, d, e, f, K, L, o int32
	_ = P
	p = -1
	if l1 == 0 {
		o = p
		goto b
	}
	if l2 == 0 {
		o = p
		goto b
	}
	if l4 == 0 {
		o = p
		goto b
	}
	if l3 == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(c, uint32(l4)))
	if w <= 0 {
		n = l1
		v = l3
		goto c
	}
	x = w + l3
	N = *(*int32)(unsafe.Add(c, uint32(l2)))
	r = l1 + N&-2
	a = l1
	b = l3
e:
	g = int32(*(*int8)(unsafe.Add(c, uint32(b))))
	if 0 <= g {
		goto f
	}
	y = g & 255
	if uint32(g) <= 4294967263 {
		goto g
	}
	P = base.B2i32(uint32(g) < 4294967280)
	if uint32(g) < 4294967280 {
		goto h
	}
	z = 65536
i:
	if uint32(g) < 4294967280 {
		goto j
	}
	A = 4
k:
	j = A
	B = z
	C = y & 15
l:
	if x-b < j {
		n = a
		v = b
		goto c
	}
	s = C
	t = 1
m:
	k = -2
	D = int32(*(*uint8)(unsafe.Add(c, uint32(t+b))))
	if D&192 != 128 {
		d = a
		e = b
		f = k
		goto a
	}
	h = s << 6
	i = h | D&63
	E = t + 1
	if j != E {
		s = i
		t = E
		goto m
	}
	if uint32(i) < uint32(B) {
		d = a
		e = b
		f = k
		goto a
	}
	if 1114111 < uint32(h) {
		d = a
		e = b
		f = k
		goto a
	}
	if s&67108832 == 864 {
		d = a
		e = b
		f = k
		goto a
	}
	if uint32(h) <= 65535 {
		goto n
	}
	if r-a < 4 {
		goto o
	}
	*(*uint8)(unsafe.Add(c, uint32(a)+2)) = uint8(i)
	F = i - 65536
	Q = int32(uint32(F) >> 10)
	*(*uint8)(unsafe.Add(c, uint32(a))) = uint8(Q)
	R = int32(uint32(F)>>18) | 216
	*(*uint8)(unsafe.Add(c, uint32(a)+1)) = uint8(R)
	G = 3
	H = G
	I = int32(uint32(h)>>8)&G | -36
	J = 4
p:
	*(*uint8)(unsafe.Add(c, uint32(a+H))) = uint8(I)
	l = b + j
	u = a + J
q:
	if uint32(l) < uint32(x) {
		a = u
		b = l
		goto e
	}
	n = u
	v = l
c:
	d = n
	e = v
	f = n - l1
a:
	*(*int32)(unsafe.Add(c, uint32(l2))) = d - l1
	K = f
	L = e - l3
r:
	*(*int32)(unsafe.Add(c, uint32(l4))) = L
	o = K
b:
	return o
d:
	q = 0
	*(*int32)(unsafe.Add(c, uint32(l2))) = q
	K = q
	L = q
	goto r
f:
	if !(uint32(r) <= uint32(a)) {
		O = 0
		*(*uint8)(unsafe.Add(c, uint32(a)+1)) = uint8(O)
		*(*uint8)(unsafe.Add(c, uint32(a))) = uint8(g)
		l = b + 1
		u = a + 2
		goto q
	}
	d = a
	e = b
	f = -3
	goto a
g:
	if !(uint32(g) < 4294967234) {
		j = 2
		B = 128
		C = y & 31
		goto l
	}
	d = a
	e = b
	f = -2
	goto a
h:
	z = 2048
	goto i
j:
	A = 3
	goto k
n:
	if !(uint32(r) <= uint32(a)) {
		*(*uint8)(unsafe.Add(c, uint32(a))) = uint8(i)
		H = 1
		I = int32(uint32(h) >> 8)
		J = 2
		goto p
	}
	d = a
	e = b
	f = -3
	goto a
o:
	d = a
	e = b
	f = -3
	goto a
}
func Fn12402(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, p, q, z, A, j, r, s, b, k, t, g, c, d int32
	var B, C, h, l, u, n, v, w, D, E, x, F, y, i int32
	_ = z
	e = 0
	if l0 == e {
		i = e
		goto b
	}
	if l1 == 0 {
		i = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if f == 0 {
		i = e
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+20))
	p = *(*int32)(unsafe.Add(a, uint32(f)+16))
	q = o - p
	if uint32(q) <= 249 {
		goto e
	}
	b = p
	k = f
	t = o
	g = q
f:
	c = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	d = c & 255
	if 0 <= c {
		goto g
	}
	if uint32(g) < 2 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if h&192 != 128 {
		goto a
	}
	if uint32(c) <= 4294967263 {
		goto h
	}
	if g == 2 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if l&192 != 128 {
		goto a
	}
	if uint32(c) <= 4294967279 {
		goto i
	}
	if uint32(g) < 4 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if v&192 != 128 {
		goto a
	}
	w = h<<12&258048 | d<<18&3932160
	if uint32(w-1114112) < 4293918720 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 4
	return l<<6&4032 | v&63 | w
b:
	return i
e:
	z = Fn12398(m, l0)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		r = *(*int32)(unsafe.Add(a, uint32(j)+20))
		s = *(*int32)(unsafe.Add(a, uint32(j)+16))
		b = s
		k = j
		t = r
		g = r - s
		goto f
	}
d:
	return 0
c:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	i = y
	goto b
g:
	if !(uint32(c) <= 31) {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 1
		return d
	}
	switch d {
	case 0:
		goto j
	default:
	case 13:
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	return d
j:
	if uint32(t) <= uint32(b) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	Fn12396(m, l0, 9, 9322939)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	return 0
k:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if B == 10 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	return 10
l:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = b + 1
	goto m
a:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+52)))
	if D&32 == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	return 2097152
h:
	if uint32(c) < 4294967234 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	return h&63 | d<<6&1984
i:
	u = d << 12 & 61440
	n = u | h<<6&4032
	if uint32(n) < 2048 {
		goto a
	}
	if base.B2i32(uint32(u) < 57344)&base.B2i32(55296 <= uint32(n)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	return l&63 | n
n:
	Fn12392(m, l0, 81)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	F = *(*int32)(unsafe.Add(a, uint32(x)+52))
	*(*int32)(unsafe.Add(a, uint32(x)+52)) = F | 32
	goto o
}
func Fn12529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, Q, R, f, S, v, w, T, ay, U, j, az, V, d, aA, W int32
	var b, aB, X, g, x, y, z, Y, aC, Z, h, k, aa, l, aD, ab int32
	var A, B, aE, ac, n, ad, ae, C, D, af, o, E, F, G, ag, aF int32
	var ah, i, p, ai, q, aG, aj, H, I, aH, ak, r, al, am, J, K int32
	var an, L, ao, N, O, ap, aI, aq, s, t, aJ, aK, ar, e, as, aL int32
	var c, aM, at, aN, au, aO, av, aP, aQ, aw, aR, aS, aT, aU, ax int32
	var P int64
	u = 1
	if l2 == 0 {
		e = u
		goto b
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = Q
	if l0 == Q {
		e = u
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if R == 18 {
		e = u
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f != 0 {
		goto s
	}
	V = R
t:
	d = l0
u:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aA == 1 {
		goto v
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ar != 0 {
		d = ar
		goto u
	}
	return 0
w:
	as = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if as == 0 {
		goto x
	}
	ax = as
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ax
	return 0
b:
	return e
s:
	S = 8874834
	if l1 == S {
		goto z
	}
	if l1 == 0 {
		goto A
	}
	v = l1
	w = S
B:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if T != ay {
		goto C
	}
	U = 1
	if T != 0 {
		v = v + U
		w = w + U
		goto B
	}
	j = 1
f:
	if j != 0 {
		goto w
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = az
	goto t
z:
	j = 1
	goto f
A:
	j = 0
	goto f
C:
	j = 0
	goto f
v:
	W = base.B2i32(V != 2)
	b = d
D:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aB == 1 {
		goto E
	}
F:
	L = 0
	if f != 0 {
		e = L
		goto b
	}
	ao = 8874834
	if l1 == ao {
		goto G
	}
	if l1 == 0 {
		goto H
	}
	N = l1
	O = ao
I:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ap != aI {
		goto J
	}
	aq = 1
	if ap != 0 {
		N = N + aq
		O = O + aq
		goto I
	}
	s = 1
g:
	if s == 0 {
		e = L
		goto b
	}
	t = Fn12528(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if t == 0 {
		goto K
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	e = L
	goto b
E:
	X = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if X != 0 {
		goto L
	}
M:
	if l0 == b {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if o == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E == l1 {
		goto N
	}
	if E == 0 {
		goto O
	}
	if l1 == 0 {
		goto P
	}
	F = E
	G = l1
Q:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ag != aF {
		goto R
	}
	ah = 1
	if ag != 0 {
		F = F + ah
		G = G + ah
		goto Q
	}
	i = 1
d:
	if i == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if W|p == 0 {
		goto c
	}
	ai = 0
	if l0 == b {
		goto S
	}
	q = l0
T:
	aG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	switch aG - 1 {
	case 0:
		goto U
	default:
	case 4, 16:
		goto V
	}
j:
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if r != b {
		goto W
	}
	al = 0
X:
	if al != 0 {
		q = r
		goto T
	}
	if r != b {
		goto Y
	}
	am = 1
Z:
	K = am
k:
	if K != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return 0
L:
	g = X
aa:
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if x == l1 {
		goto ab
	}
	if x == 0 {
		goto ac
	}
	if l1 == 0 {
		goto ad
	}
	y = x
	z = l1
ae:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if Y != aC {
		goto af
	}
	Z = 1
	if Y != 0 {
		y = y + Z
		z = z + Z
		goto ae
	}
	h = 1
e:
	if h == 0 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if W|k == 0 {
		goto l
	}
	aa = 0
	if l0 == b {
		goto ag
	}
	l = l0
ah:
	aD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	switch aD - 1 {
	case 0:
		goto ai
	default:
	case 4, 16:
		goto aj
	}
m:
	n = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if n != b {
		goto ak
	}
	ad = 0
al:
	if ad != 0 {
		l = n
		goto ah
	}
	if n != b {
		goto am
	}
	ae = 1
an:
	D = ae
n:
	if D == 1 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = g
		return 0
	}
l:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if af != 0 {
		g = af
		goto aa
	}
	goto M
ab:
	h = 1
	goto e
ac:
	h = 0
	goto e
ad:
	h = 0
	goto e
af:
	h = 0
	goto e
ag:
	D = 1
	goto n
h:
	D = C
	goto n
aj:
	C = -1
	goto h
ai:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+48))
	if ab == 0 {
		goto m
	}
	A = ab
ao:
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if k|B == 0 {
		C = aa
		goto h
	}
	if k == 0 {
		goto o
	}
	if B == 0 {
		goto o
	}
	aE = Fn12692(m, B, k)
	a = m.M
	if aE != 0 {
		C = aa
		goto h
	}
o:
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	if ac != 0 {
		A = ac
		goto ao
	}
	goto m
ak:
	ad = n
	goto al
am:
	ae = -1
	goto an
c:
	an = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if an != 0 {
		b = an
		goto D
	}
	goto F
N:
	i = 1
	goto d
O:
	i = 0
	goto d
P:
	i = 0
	goto d
R:
	i = 0
	goto d
S:
	K = 1
	goto k
i:
	K = J
	goto k
V:
	J = -1
	goto i
U:
	aj = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if aj == 0 {
		goto j
	}
	H = aj
ap:
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if p|I == 0 {
		J = ai
		goto i
	}
	if p == 0 {
		goto p
	}
	if I == 0 {
		goto p
	}
	aH = Fn12692(m, I, p)
	a = m.M
	if aH != 0 {
		J = ai
		goto i
	}
p:
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if ak != 0 {
		H = ak
		goto ap
	}
	goto j
W:
	al = r
	goto X
Y:
	am = -1
	goto Z
G:
	s = 1
	goto g
H:
	s = 0
	goto g
J:
	s = 0
	goto g
a:
	return 0
K:
	return -1
x:
	aL = *(*int32)(unsafe.Add(a, _consts[99]))
	c = m.T0[aL].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if c != 0 {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = 0
	return -1
as:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = c
	ax = c
	goto y
aq:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = P
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 18
	at = Fn12689(m, 8874834)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
	if at != 0 {
		goto at
	}
q:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aw == 0 {
		goto r
	}
	aR = *(*int32)(unsafe.Add(a, _consts[74]))
	m.T0[aR].(func(*base.Module, int32))(m, aw)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
r:
	aT = *(*int32)(unsafe.Add(a, _consts[74]))
	m.T0[aT].(func(*base.Module, int32))(m, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto ar
at:
	au = Fn12689(m, 8709409)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au
	if au != 0 {
		goto as
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if av == 0 {
		goto r
	}
	aP = *(*int32)(unsafe.Add(a, _consts[74]))
	m.T0[aP].(func(*base.Module, int32))(m, av)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto q
	goto q
}
func Fn12625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, E, q, ao, e, ap, b, aq, F, ar, as, at, au, av, G, aw int32
	var H, ax, ay, f, I, J, K, L, N, O, r, P, Q, s, R, S int32
	var t, T, U, V, W, u, v, w, x, X, Y, y, Z, aa, ab, c int32
	var ac, z, ad, az, aA, aB, aC, aD, aE, ae, A, B, af, aF, d, o int32
	var aG, aH, aI, aJ, n, ag, aK, ah, i, aL, aM, aN, aO, aP, aQ, j int32
	var aR, ai, C, g, D, aS, aT, aU, aj, aV, aW, aX, p, aY, k, ak int32
	var al, aZ, a0, am, a1, a2, a3, a4, l int32
	var an int64
	h = 0
	if l1 == h {
		l = h
		goto d
	}
	if l2 == 0 {
		l = h
		goto d
	}
	if l3 == 0 {
		l = h
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if E == 0 {
		goto n
	}
	e = E
o:
	ap = *(*int32)(unsafe.Add(a, _consts[99]))
	b = m.T0[ap].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if b == 0 {
		g = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	F = Fn12689(m, l2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	if F == 0 {
		goto p
	}
	if l0 == 0 {
		goto e
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if as&2 == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+436))
	if au != 5 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	G = Fn12689(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	if G != 0 {
		H = 0
		goto h
	}
	D = b
q:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if aS&2 != 0 {
		goto r
	}
	aj = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, aj, aV, aW, 23, aj)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	k = D
i:
	ak = 0
	if k == ak {
		l = ak
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if al != 0 {
		goto s
	}
t:
	am = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if am != 0 {
		goto u
	}
j:
	a3 = *(*int32)(unsafe.Add(a, _consts[74]))
	m.T0[a3].(func(*base.Module, int32))(m, k)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	l = 0
d:
	return l
v:
	p = 0
	Fn12269(m, p, p, p, 23, p)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	k = g
	goto i
b:
	if l0 == 0 {
		goto v
	}
	D = g
	goto q
n:
	q = Fn12285(m, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = q
	if q == 0 {
		g = h
		goto b
	}
	e = q
	goto o
a:
	return 0
p:
	g = b
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	ay = Fn12532(m, ax, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	f = 0
	if e == f {
		d = f
		goto c
	}
	if l2 == 0 {
		d = f
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if I == 0 {
		d = f
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = base.I32_rotl(J, int32(15))
	L = J ^ 15104
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if N != 0 {
		goto w
	}
	t = L
	T = K
x:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = t * 81
	W = 7
	u = 5
	v = base.I32_rotl(V+base.I32_rotl(T+t*9, W)*u, W) * u
	w = v ^ V + base.I32_rotl(v, int32(14))
	x = w ^ v + base.I32_rotl(w, int32(26))
	X = x ^ w + base.I32_rotl(x, u)
	Y = X ^ x + base.I32_rotl(X, int32(24))
	y = I - 1
	Z = Y & y
	aa = U + Z*20
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab == 0 {
		d = f
		goto c
	}
	c = aa
	ac = ab
	z = 0
y:
	if ac != Y|-2147483648 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if az == 0 {
		goto g
	}
	if l2 != ad {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aA != 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aB == 0 {
		goto k
	}
g:
	aC = Fn28015(m, ad, l2)
	a = m.M
	if aC != 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aD != 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aE == 0 {
		goto k
	}
f:
	ae = z + (Z + 1)
	if ae&y != 0 {
		goto z
	}
	A = U
A:
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		d = f
		goto c
	}
	af = z + 1
	if uint32(af) <= uint32((ae-B)&y) {
		c = A
		ac = B
		z = af
		goto y
	}
	d = f
c:
	if d != 0 {
		n = d
		goto l
	}
	o = Fn12585(m, 8847, 8848)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if o == 0 {
		goto B
	}
	aH = Fn12289(m, e, l2, o)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if 0 < aH {
		n = o
		goto l
	}
	Fn12589(m, o)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	g = b
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	H = l3
	goto h
l:
	ag = 1
	if n == 0 {
		C = ag
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = aK
C:
	i = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if i != aL {
		goto D
	}
E:
	aQ = *(*int32)(unsafe.Add(a, _consts[99]))
	j = m.T0[aQ].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if j == 0 {
		C = ag
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	C = 0
m:
	if C == 0 {
		l = b
		goto d
	}
	g = b
	goto b
w:
	O = N
	r = l2 + 1
	P = L
	Q = K
F:
	s = (P + O&255) * 9
	R = base.I32_rotl(s+Q, int32(7)) * 5
	S = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if S != 0 {
		O = S
		r = r + 1
		P = s
		Q = R
		goto F
	}
	t = s
	T = R
	goto x
G:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = aF
	goto c
k:
	goto G
z:
	A = c + 20
	goto A
B:
	g = b
	goto b
D:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aO = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, aM, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if 0 < aO {
		ah = i
		goto C
	}
	goto E
r:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12391(m, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	k = D
	goto i
s:
	aZ = *(*int32)(unsafe.Add(a, _consts[74]))
	m.T0[aZ].(func(*base.Module, int32))(m, al)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto t
u:
	a1 = *(*int32)(unsafe.Add(a, _consts[74]))
	m.T0[a1].(func(*base.Module, int32))(m, am)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn12733(m *base.Module) {
	a := m.M
	var J, K, L, i, j, x, p, N, q, y, r, s, O, z, P, A int32
	var f, t, Q, R, b, S, k, T, u, B, l, d, g, C, U, D int32
	var h, E, V, F, v, W, X, Y, c, Z, n, aa, ab, ac, G, ad int32
	var ae, o, w, H, af int32
	var e, I int64
	J = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if J == 0 {
		goto f
	}
g:
	return
f:
	Fn12462(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[101]))
	if L != 0 {
		goto d
	}
	i = 9051364
	j = 0
	Fn27800(m)
	a = m.M
	x = Fn28014(m, i, 61)
	a = m.M
	if i == x {
		goto h
	}
	p = x - i
	N = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[102]))))
	if N != 0 {
		f = j
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[103]))
	if q == 0 {
		f = j
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	if y == 0 {
		f = j
		goto b
	}
	r = y
	s = q + 4
i:
	O = Fn28025(m, i, r, p)
	a = m.M
	if O == 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if A != 0 {
		r = A
		s = s + 4
		goto i
	}
	f = j
b:
	t = f
l:
	Q = *(*int32)(unsafe.Add(a, _consts[104]))
	R = *(*int32)(unsafe.Add(a, _consts[99]))
	b = m.T0[R].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if b == 0 {
		goto m
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 10
	if t != 0 {
		goto n
	}
	u = 8746526
o:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if B != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, _consts[101])) = b
d:
	af = 1
	*(*uint8)(unsafe.Add(a, _consts[100])) = uint8(af)
	goto g
a:
	return
h:
	t = 0
	goto l
r:
	f = z + 1
	goto b
j:
	z = r + p
	P = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if P == 61 {
		goto r
	}
	goto k
m:
	k = 0
	Fn12269(m, k, k, k, 20, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
n:
	u = t
	goto o
p:
	l = B
	d = u
	g = b + 60
e:
	switch l & 255 {
	case 0:
		o = d
		w = g
		goto c
	default:
	case 9, 10, 13, 32:
		goto s
	}
	D = l
	h = 0
t:
	switch D & 255 {
	case 0, 9, 10, 13, 32:
		goto u
	default:
	}
	E = 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d+h+E))))
	D = V
	h = h + E
	goto t
c:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if H != 0 {
		l = H
		d = o
		g = w
		goto e
	}
	goto q
s:
	C = d + 1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	l = U
	d = C
	goto e
u:
	F = d + h
	v = Fn12688(m, d, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if v == 0 {
		goto v
	}
	X = *(*int32)(unsafe.Add(a, _consts[104]))
	Y = *(*int32)(unsafe.Add(a, _consts[99]))
	c = m.T0[Y].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if c == 0 {
		goto w
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c))) = I
	ab = Fn12689(m, v)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ab
	G = c
x:
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	ad = *(*int32)(unsafe.Add(a, _consts[74]))
	m.T0[ad].(func(*base.Module, int32))(m, v)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	o = F
	w = G
	goto c
v:
	o = F
	w = g
	goto c
w:
	n = 0
	Fn12269(m, n, n, n, 20, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	G = g
	goto x
}
func Fn12802(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, O, e, t, P, Q, R, l, S, T, U, V, W, X, u, v int32
	var n, w, Y, c, x, y, o, z, h, A, i, Z, B, C, p, D int32
	var aa, E, ab, ac, ad, ae, b, F, af, ag, d, f, G, j, H, k int32
	var ah, I, J, q, K, ai, L, aj, ak, al, r, g, N, am, an, ao int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s != 0 {
		goto l
	}
	e = 0
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch t - 2 {
	case 0:
		goto n
	default:
	case 12:
		goto o
	case 16:
		goto p
	}
	if t == 5 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if l1 == S {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
d:
	U = *(*int32)(unsafe.Add(a, _consts[105]))
	if U == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, _consts[106]))
	if V == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, _consts[106]))
	m.T0[W].(func(*base.Module, int32))(m, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 20 < uint32(u) {
		goto b
	}
	if int32(1)<<(uint(u)%32)&1572866 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if v == 0 {
		goto b
	}
	n = v
s:
	w = *(*int32)(unsafe.Add(a, uint32(n)+24))
	Fn12805(m, l0, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if w != 0 {
		n = w
		goto s
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if c == l1+44 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = 1
	o = x - y
	if base.B2i32(uint32(o) <= 19)&(int32(base.Ui32(int32(786449))>>(uint(o)%32))&y) != 0 {
		goto t
	}
	if c == 0 {
		b = x
		goto g
	}
	if e != 0 {
		goto u
	}
	E = c
v:
	ab = *(*int32)(unsafe.Add(a, _consts[74]))
	m.T0[ab].(func(*base.Module, int32))(m, E)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = ad
g:
	if 20 < uint32(b) {
		d = b
		goto c
	}
	if int32(1)<<(uint(b)%32)&1572866 == 0 {
		d = b
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if F == 0 {
		d = b
		goto c
	}
	Fn12474(m, F)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = ag
c:
	switch d - 3 {
	case 0, 5:
		r = d
		goto h
	default:
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 0 {
		r = d
		goto h
	}
	if e != 0 {
		goto w
	}
	L = f
x:
	aj = *(*int32)(unsafe.Add(a, _consts[74]))
	m.T0[aj].(func(*base.Module, int32))(m, L)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
y:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = al
h:
	switch r - 1 {
	case 0, 2:
		goto z
	default:
	}
i:
	an = *(*int32)(unsafe.Add(a, _consts[74]))
	m.T0[an].(func(*base.Module, int32))(m, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	return
l:
	O = *(*int32)(unsafe.Add(a, uint32(s)+296))
	e = O
	goto m
n:
	Fn12805(m, l0, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
p:
	Fn12472(m, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
o:
	Fn12476(m, l1)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		return
	}
a:
	return
q:
	Fn12806(m, l0, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto r
t:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[107]))))
	b = ae
	goto g
u:
	z = -1
	if c == 0 {
		p = z
		goto j
	}
	h = e
A:
	if h == 0 {
		p = z
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if A != 0 {
		goto B
	}
C:
	C = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if C != 0 {
		h = C
		goto A
	}
	p = 0
j:
	D = p
D:
	if D != 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	E = aa
	goto v
B:
	i = A
E:
	if uint32(c) < uint32(i+20) {
		goto F
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if !(uint32(Z) < uint32(c)) {
		D = 1
		goto D
	}
F:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if B != 0 {
		i = B
		goto E
	}
	goto C
w:
	G = -1
	if f == 0 {
		q = G
		goto k
	}
	j = e
G:
	if j == 0 {
		q = G
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if H != 0 {
		goto H
	}
I:
	J = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if J != 0 {
		j = J
		goto G
	}
	q = 0
k:
	K = q
J:
	if K != 0 {
		goto y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = ai
	goto x
H:
	k = H
K:
	if uint32(f) < uint32(k+20) {
		goto L
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if !(uint32(ah) < uint32(f)) {
		K = 1
		goto J
	}
L:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if I != 0 {
		k = I
		goto K
	}
	goto I
z:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+368))
	if 99 < N {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+372))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(g)+372)) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+368)) = N + 1
	return
}
func Fn12810(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, B, c, C, r, D, E, F, G, b, H, I, J, K, L, s int32
	var t, d, N, O, P, u, v, w, f, Q, R, S, j, T, U, k int32
	var V, W, X, l, n, Y, Z, o, x, g, aa, p, ab, ac, q, ad int32
	var ae, h, af, ag, y, e, z, ah, ai, aj, ak, al, am, an, ao, A int32
	var ap int64
	_ = V
	i = 0
	if l0 == i {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, _consts[99]))
	c = m.T0[B].(func(*base.Module, int32) int32)(m, 200)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	A = 0
g:
	return A
e:
	return 0
a:
	return 0
f:
	base.MemoryFill(m, c, int32(0), int32(200))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	r = Fn12199(m, 50)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = r
	if r == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, _consts[99]))
	b = m.T0[G].(func(*base.Module, int32) int32)(m, 128)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	if b == 0 {
		goto i
	}
	if b == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 8836
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 8837
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 8819
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8818
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = -554844497
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 8826
	*(*int32)(unsafe.Add(a, uint32(b))) = 8804
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8824
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8809
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8808
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8807
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8806
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8805
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8813
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8812
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8810
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 8825
	s = 8821
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8820
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8817
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8816
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 8815
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8814
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 8811
	t = 8802
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 8801
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8823
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 8822
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
j:
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ap = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 8880
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 8881
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ap
	N = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if N == -554844497 {
		goto k
	}
	u = i
	v = i
l:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = u
	w = 8884
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	Q = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(d)+100))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = 8885
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if j == f {
		k = f
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j)+20)))
	if T&3 != 0 {
		k = f
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	k = U
b:
	if uint32(k) <= 3 {
		goto m
	}
n:
	X = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = *(*int32)(unsafe.Add(a, uint32(X)+16))
	n = 0
	if l == n {
		o = n
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+20)))
	if Y&3 != 0 {
		o = n
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	o = Z
c:
	x = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if 4 <= uint32(o) {
		goto o
	}
	h = 0
	af = Fn12377(m, x, h, h, h, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	y = h
	e = af
p:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = y
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	if e == z {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+364)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+272)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+436)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+172)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(e)+296))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ao
	A = c
	goto g
h:
	E = *(*int32)(unsafe.Add(a, _consts[74]))
	m.T0[E].(func(*base.Module, int32))(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return 0
i:
	I = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Fn12202(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[74]))
	m.T0[K].(func(*base.Module, int32))(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return 0
k:
	O = *(*int32)(unsafe.Add(a, uint32(d)+116))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = 8882
	P = *(*int32)(unsafe.Add(a, uint32(d)+120))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = 8883
	u = O
	v = P
	goto l
m:
	V = Fn12683(m, l0, 4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto n
o:
	g = 0
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	p = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if p == g {
		q = g
		goto d
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p)+20)))
	if ab&3 != 0 {
		q = g
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	q = ac
d:
	ad = Fn12377(m, x, g, q, 4, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	y = 4
	e = ad
	goto p
q:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Fn12202(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ak = *(*int32)(unsafe.Add(a, _consts[74]))
	m.T0[ak].(func(*base.Module, int32))(m, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[74]))
	m.T0[am].(func(*base.Module, int32))(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	return 0
}
func Fn12891(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, h, b, s, i, l, t, n, d, o, u, p, e, q, v, r int32
	var f, j, w, x, y, z, c, B, C, k, D, g int32
	A = m.G0
	h = A - 16
	m.G0 = h
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32((i-48)&255) < 10 {
		l = -48
		goto c
	}
	if uint32((i-65)&255) < 6 {
		l = -55
		goto c
	}
	if 6 <= uint32((i-97)&255) {
		goto g
	}
	l = -87
c:
	t = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	n = (i + l) << 4
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if 10 <= uint32((d-48)&255) {
		goto h
	}
	o = d + n - 48
d:
	u = b + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	p = o << 4
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if 10 <= uint32((e-48)&255) {
		goto i
	}
	q = e + p - 48
e:
	v = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + v
	r = q << (uint(v) % 32)
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if 10 <= uint32((f-48)&255) {
		goto j
	}
	g = r + f - 48
a:
	m.G0 = h + 16
	return g
b:
	w = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = 8476227
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	z = -1
	c = 0
	B = Fn12280(m, c, c, c, c, c, 14, w, 3, c, y, x, c, j-x+1, 9314194, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto f
	}
	if 0 <= B {
		g = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	k = 0
	Fn12269(m, k, k, k, 14, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto f
	}
	g = z
	goto a
g:
	j = b
	goto b
h:
	if !(6 <= uint32((d-65)&255)) {
		o = d + n - 55
		goto d
	}
	if 5 < uint32((d-97)&255) {
		j = s
		goto b
	}
	o = d + n - 87
	goto d
i:
	if !(6 <= uint32((e-65)&255)) {
		q = e + p - 55
		goto e
	}
	if 5 < uint32((e-97)&255) {
		j = t
		goto b
	}
	q = e + p - 87
	goto e
j:
	if !(6 <= uint32((f-65)&255)) {
		g = r + f - 55
		goto a
	}
	if 5 < uint32((f-97)&255) {
		j = u
		goto b
	}
	g = r + f - 87
	goto a
f:
	return 0
}
func Fn12955(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, L, c, N, p, e, q, O, b, P, w, r, s, x, Q, y int32
	var h, z, R, S, A, t, u, B, T, C, i, U, V, W, X, f int32
	var Y, Z, aa, ab, j, D, E, ac, d, ad, F, g, k, l, ae, af int32
	var n, ag, ah, o, G, H, ai, I, aj, ak, J, al, K, am, an, ao int32
	var ap, aq, ar, as int32
	_ = am
	v = 0
	L = m.G0
	c = L - 48
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if N == v {
		goto b
	}
	p = l0
	e = -1
	q = v
g:
	O = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b = Fn12551(m, O, 8819684)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if b != 0 {
		goto h
	}
	if q != 0 {
		goto i
	}
j:
	j = e
	D = 1
k:
	E = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if E != 0 {
		p = E
		e = j
		q = D
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn12917(m, l1, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	if j == 1 {
		goto l
	}
	F = 19
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	g = l0
	k = 0
n:
	l = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if l != 0 {
		goto o
	}
	G = k
p:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = d
	H = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if H != 0 {
		g = H
		k = G
		goto n
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	if j == 1 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if ai != 0 {
		goto f
	}
	I = Fn12285(m, 10)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = I
	if I != 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = 0
	Fn12912(m, l1, ak, 1046, 9322718, J, J)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	return
a:
	return
h:
	w = 8874268
	if b == w {
		goto r
	}
	if b == 0 {
		goto s
	}
	r = b
	s = w
t:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if x != Q {
		goto u
	}
	y = 1
	if x != 0 {
		r = r + y
		s = s + y
		goto t
	}
	h = 1
d:
	if h != 0 {
		goto v
	}
	A = 8780587
	if b == A {
		goto w
	}
	if b == 0 {
		goto x
	}
	t = b
	u = A
y:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if B != T {
		goto z
	}
	C = 1
	if B != 0 {
		t = t + C
		u = u + C
		goto y
	}
	i = 1
e:
	if i != 0 {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12912(m, l1, W, 1114, 9348264, l2, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = e
c:
	Y = *(*int32)(unsafe.Add(a, _consts[74]))
	m.T0[Y].(func(*base.Module, int32))(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	j = f
	D = q
	goto k
r:
	h = 1
	goto d
s:
	h = 0
	goto d
u:
	h = 0
	goto d
v:
	if e != 0 {
		goto B
	}
	z = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12912(m, l1, R, 1010, 9347522, l2, z)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = z
	goto c
B:
	f = 1
	goto c
w:
	i = 1
	goto e
x:
	i = 0
	goto e
z:
	i = 0
	goto e
A:
	if e != 1 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12912(m, l1, U, 1010, 9347522, l2, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = 1
	goto c
C:
	f = 0
	goto c
i:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12912(m, l1, aa, 1054, 9321075, l2, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto j
l:
	F = 17
	goto m
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if ae != 0 {
		goto D
	}
	o = l
E:
	if k == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = o
G:
	G = o
	goto p
D:
	af = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = Fn12917(m, l1, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if n == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 18
	ah = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ah
	o = n
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	goto G
f:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = K + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	am = Fn27984(m, c+16, 32, 8951072, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ap = Fn12294(m, ao, c+16, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if 0 <= ap {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12912(m, l1, ar, 1046, 9322759, c+16, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13058(m *base.Module, l0 int32) int32 {
	a := m.M
	var n int64
	var o, p, q, c, D, E, F, G, H, k, I, J, r, d, K, L int32
	var N, s, t, u, e, f, v, w, x, h, g, y, b, O, i, P int32
	var Q, R, S, T, U, z, j, V, W, l, X, A, B, Y, Z, C int32
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = n
	o = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = n
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p == 0 {
		goto d
	}
	B = p
e:
	Y = *(*int32)(unsafe.Add(a, uint32(B)+48))
	Fn12300(m, Y, 8905, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	C = 0
f:
	return C
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if q != 0 {
		b = q
		goto b
	}
	c = Fn12987(m, 9227881)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = c
	if c == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = c
h:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s
	f = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if f == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	v = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if v != 0 {
		e = v
		goto h
	}
i:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = c
j:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = x
	g = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if g == 0 {
		b = c
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	y = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if y != 0 {
		h = y
		goto j
	}
	b = c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	O = *(*int32)(unsafe.Add(a, _consts[99]))
	i = m.T0[O].(func(*base.Module, int32) int32)(m, 84)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if i == 0 {
		goto k
	}
	z = 0
	base.MemoryFill(m, i, z, int32(84))
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = j
	if j == z {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = V + 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
	W = *(*int32)(unsafe.Add(a, uint32(b)+80))
	l = Fn13008(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	B = A
	goto e
a:
	return 0
g:
	E = Fn12689(m, 9299373)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn12703(m, E, 8434129)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = Fn12703(m, G, 9344683)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch J - 1 {
	case 0:
		goto n
	case 1:
		r = 1818
		goto c
	default:
	}
o:
	if k == 0 {
		C = -1
		goto f
	}
	L = *(*int32)(unsafe.Add(a, _consts[74]))
	m.T0[L].(func(*base.Module, int32))(m, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return -1
c:
	d = 0
	Fn12997(m, l0, 2, r, d, d, k, 8433394, d, d, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto o
n:
	r = 3069
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q + 1
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn12269(m, R, S, T, 16, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	return -1
m:
	return -1
}
func Fn13169(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, j, k, F, l, n, G, f, o, p, q, r, H, s, t int32
	var I, u, v, w, x, y, g, z, A, B, J, c int32
	var h, C, D, E, i, e float64
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32((j-58)&255) < 246 {
		c = d
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32((k-58)&255) < 246 {
		c = d
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if F != 58 {
		c = d
		goto a
	}
	l = j*10 + k
	if 552 < uint32(l) {
		goto d
	}
	n = l << 9 & 15872
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = n | G&-15873 ^ 8192
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if uint32((o-58)&255) < 246 {
		c = d
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if uint32((p-58)&255) < 246 {
		c = d
		goto a
	}
	q = o*10 + p
	if 587 < uint32(q) {
		goto e
	}
	r = q<<14 - 8650752
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r | f&-1032193
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if H != 58 {
		c = d
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if uint32((s-58)&255) < 246 {
		c = d
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if uint32((t-58)&255) < 246 {
		c = d
		goto a
	}
	h = base.F64_convert_i32_u(s*10 + t - 528)
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = h
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if I != 46 {
		goto f
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if 9 < uint32((u-48)&255) {
		c = d
		goto a
	}
	v = b + 9
	w = u
	C = h
	D = float64(1)
g:
	x = 255
	y = 48
	E = base.F64_div(D, float64(10))
	i = base.F64_add(base.F64_mul(base.F64_convert_i32_u(w&x-y), E), C)
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = i
	g = v + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32((z-y)&x) < 10 {
		v = g
		w = z
		C = i
		D = E
		goto g
	}
	A = g
	e = i
h:
	B = 12288
	if f&B == B {
		goto b
	}
	if base.F64_ge(e, float64(0)) == 0 {
		goto b
	}
	if base.F64_lt(e, float64(60)) != 0 {
		goto c
	}
b:
	if n != 4096 {
		goto i
	}
	if r&1032192 != 0 {
		goto j
	}
	if base.F64_eq(e, float64(0)) != 0 {
		goto c
	}
	return 2
a:
	return c
d:
	return 2
e:
	return 2
f:
	A = b + 8
	e = h
	goto h
c:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if 1680 < uint32(base.I32_extend16_s(J<<3)>>4+840) {
		c = 2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	c = 0
	goto a
i:
	return 2
j:
	return 2
}
func Fn13384(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, T, U, V, W, o, X, d, p, q, Y, r, s, e, f, t int32
	var u, v, w, Z, aa, ab, ac, ad, g, ae, x, y, af, ag, ah, ai int32
	var b, z, A, B, h, C, D, aj, E, F, G, H, i, I, J, K int32
	var L, ak, al, am, an, ao, j, N, ap, k, O, P, c, Q, aq, ar int32
	var R, S, l int32
	_ = ah
	n = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T == n {
		goto d
	}
e:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if W != 0 {
		goto f
	}
	y = l0 + 112
	af = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if af != 0 {
		goto g
	}
h:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	b = ai
	z = n
i:
	if b != 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(B) < uint32(A) {
		goto l
	}
	k = b
m:
	if k != 0 {
		c = k
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	c = O
b:
	Q = Fn13348(m, y, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if Q == -2 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if c != R {
		b = R
		z = Q
		goto i
	}
	S = 0
	if l1 != 4 {
		l = S
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 1
	l = S
c:
	return l
d:
	U = Fn13382(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == -1 {
		l = -1
		goto c
	}
	goto e
a:
	return 0
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if o == 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d = o
	p = X
p:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = q
	*(*int32)(unsafe.Add(a, _consts[26])) = q
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = 1073741824
	if uint32(r) <= uint32(d) {
		goto q
	}
	s = d
r:
	e = Fn12027(m, Y, p, s)
	a = m.M
	if e < 0 {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	g = ad - e
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = g
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	x = ae + e
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = x
	if g != 0 {
		d = g
		p = x
		goto p
	}
	return 0
o:
	return 0
q:
	s = r
	goto r
s:
	f = *(*int32)(unsafe.Add(a, _consts[26]))
	if f == 6 {
		goto t
	}
u:
	t = *(*int32)(unsafe.Add(a, _consts[108]))
	if t == 0 {
		goto v
	}
	v = t
w:
	if uint32(f) <= 76 {
		goto x
	}
	w = 0
y:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[109]))))
	aa = *(*int32)(unsafe.Add(a, uint32(v)+20))
	ab = Fn27883(m, Z+24459168, aa)
	a = m.M
	Fn13375(m, l0, -1, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	return -1
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto u
v:
	u = 25711880
	*(*int32)(unsafe.Add(a, _consts[108])) = u
	v = u
	goto w
x:
	w = f
	goto y
g:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if ag|l1 != 0 {
		ah = Fn13346(m, y)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
		goto h
	}
	return 0
j:
	if l1 == 0 {
		c = b
		goto b
	}
	if base.B2i32(l1 != 4)|base.B2i32(z == 1) == 0 {
		c = b
		goto b
	}
	goto k
l:
	h = B
	C = A
z:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = D
	*(*int32)(unsafe.Add(a, _consts[26])) = D
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = 1073741824
	F = C - h
	if E <= F {
		goto A
	}
	G = F
B:
	H = Fn12027(m, aj, h, G)
	a = m.M
	if H < 0 {
		goto C
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = ao + H
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	N = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if uint32(j) < uint32(N) {
		h = j
		C = N
		goto z
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	k = ap
	goto m
A:
	G = E
	goto B
C:
	i = *(*int32)(unsafe.Add(a, _consts[26]))
	if i == 6 {
		goto D
	}
E:
	I = *(*int32)(unsafe.Add(a, _consts[108]))
	if I == 0 {
		goto F
	}
	K = I
G:
	if uint32(i) <= 76 {
		goto H
	}
	L = 0
I:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[109]))))
	al = *(*int32)(unsafe.Add(a, uint32(K)+20))
	am = Fn27883(m, ak+24459168, al)
	a = m.M
	Fn13375(m, l0, -1, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	return -1
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto E
F:
	J = 25711880
	*(*int32)(unsafe.Add(a, _consts[108])) = J
	K = J
	goto G
H:
	L = i
	goto I
n:
	Fn13375(m, l0, -2, 8452993)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	return -1
}
func Fn14042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, f, p, q, g, b, r, s, t, h, u, i, j, v, w int32
	var k, x, y, l, z, A, B, n, C, e int32
	var c, D, E, F, G, H, I, J, K int64
	o = m.G0
	d = o - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(f)+116))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+40)))
	if q&8 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g < 772 {
		goto b
	}
	if g == 65536 {
		goto b
	}
	c = 2314885530818453536
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l1))) = c
	b = l1 - -64
	r = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(r-43) <= 1 {
		goto e
	}
	t = int32(*(*uint16)(unsafe.Add(a, _consts[110])))
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(t)
	H = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
f:
	h = l1 + 98
	u = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	switch u - 33 {
	case 0, 10:
		goto g
	default:
	}
	j = d + 12
	v = Fn13597(m, l0, h, 64, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto c
	}
	k = j
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = x + 98
	e = 1
d:
	m.G0 = d + 16
	return e
c:
	e = 0
	goto d
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	l = Fn14304(m, y, 3, 0, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if 0 < l {
		goto i
	}
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8988631, 305, 8996958)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = 0
	Fn13998(m, l0, 80, 786691, n, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
e:
	s = int32(*(*uint16)(unsafe.Add(a, _consts[115])))
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(s)
	D = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	G = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	goto f
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+1852))
	if i != 0 {
		goto j
	}
k:
	k = l0 + 1852
	goto h
j:
	base.MemoryCopy(m, h, l0+1788, i)
	goto k
a:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	e = 1
	goto d
}
func Fn14093(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, F, b, o, p, q, G, H, I, J, K, L, N, O, P, r int32
	var Q, s, R, S, t, T, d, u, v, U, V, f, g, h, w, x int32
	var y, i, z, j, k, W, A, X, Y, B, Z, C, aa, ab, l, ac int32
	var ad, ae, af, n, ag, D, ah, ai, aj, ak, E, al, c int32
	e = 0
	F = m.G0
	b = F - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(e)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+420))
	if p == e {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+916))
	if q == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	I = *(*int32)(unsafe.Add(a, uint32(o)+424))
	J = m.T0[p].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, G, b+12, b+11, q, H, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	switch J {
	case 0:
		goto e
	default:
	case 3:
		goto c
	}
	Fn15026(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15027(m, 8979249, 2452, 8643252)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	n = 0
	Fn13998(m, l0, 120, 235, n, n)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = n
b:
	m.G0 = b + 16
	return c
f:
	Fn15026(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn15027(m, 8979249, 2435, 8643252)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	E = 0
	Fn13998(m, l0, 80, 786691, E, E)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = k
	goto b
c:
	D = 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+760))
	if ai == 0 {
		c = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2236)) = 0
	c = D
	goto b
e:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+908))
	Fn15908(m, L, 8979249, 2405)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	r = Fn15922(m, O, P, 8979249, 2406)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+908)) = r
	if r == 0 {
		goto g
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	*(*int32)(unsafe.Add(a, uint32(l0)+912)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+904)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	v = *(*int32)(unsafe.Add(a, uint32(u)+760))
	if v != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2236)) = 0
	A = 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if X != 0 {
		c = A
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = Fn15922(m, Y, d, 8979249, 2439)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	*(*int32)(unsafe.Add(a, uint32(C)+760)) = B
	if B == 0 {
		goto i
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	*(*int32)(unsafe.Add(a, uint32(C)+764)) = ad
	c = A
	goto b
a:
	return 0
g:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+912)) = s
	Fn15026(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15027(m, 8979249, 2409, 8643252)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = 0
	Fn13998(m, l0, 80, 786691, t, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = s
	goto b
h:
	U = *(*int32)(unsafe.Add(a, uint32(u)+764))
	if U != d {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = 0
	if d == f {
		j = f
		goto d
	}
	g = V
	h = v
	w = d
k:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if x == y {
		goto l
	}
	j = x - y
d:
	if j == 0 {
		c = 1
		goto b
	}
j:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2236)) = k
	W = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if W == k {
		goto f
	}
	c = 1
	goto b
l:
	i = 1
	z = w - i
	if z != 0 {
		g = g + i
		h = h + i
		w = z
		goto k
	}
	j = f
	goto d
i:
	Fn15026(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn15027(m, 8979249, 2442, 8643252)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	l = 0
	Fn13998(m, l0, 80, 786691, l, l)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	c = l
	goto b
}
func Fn14184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, b, h, q, g, d, y, z, A, B, i, C, e, D, E, F int32
	var G, j, H, I, J, K, k, L, N, O, P, Q, f, r, s, R int32
	var S, l, T, U, V, W, X, n, Y, t, Z, o, u, v, aa, ab int32
	var p, ac, w, c int32
	x = m.G0
	b = x - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	q = l3 & 1
	if 0 < l2 {
		goto f
	}
	v = h
g:
	if q == 0 {
		w = v
		goto d
	}
	Fn15026(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn15027(m, 8988075, 1133, 8489643)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 13, 137, p, p)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	c = p
b:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	c = 1
	goto b
f:
	g = l2
	d = h
h:
	if g == 1 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if y != 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if z != 0 {
		goto c
	}
	if q != 0 {
		goto i
	}
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8988075, 1107, 8489643)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 13, 159, i, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = i
	goto b
j:
	v = o
	goto g
c:
	e = 0
	D = Fn14182(m, b+8, e, e, b+6, b+7, b+12, g, -1, e, e, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto k
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if I != 0 {
		goto l
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = r + f
	if s < 0 {
		goto m
	}
	U = Fn14502(m, l0, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + t
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = g + d - o
	if 0 < u {
		g = u
		d = o
		goto h
	}
	goto j
i:
	w = d + 2
	goto d
a:
	return 0
k:
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8988075, 1116, 8489643)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 13, 524554, j, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = j
	goto b
l:
	if base.B2i32(uint32(l4) < 5) == 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	P = Fn14184(m, l0, b+12, N, O, l4+1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto e
	}
	c = 0
	goto b
q:
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8988075, 1123, 8489643)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 13, 197, k, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = k
	goto b
m:
	Fn15026(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15027(m, 8988075, 1147, 8996945)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 13, 231, l, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = l
	goto b
n:
	Fn15026(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15027(m, 8988075, 1151, 8996945)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 13, 524295, n, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = n
	goto b
o:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, Z+r, t, f)
	goto p
}
func Fn14563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, G, c, w, H, I, o, J, p, K, L, N, q, O, d, P int32
	var h, Q, x, R, S, T, U, y, V, r, z, e, s, f, i, t int32
	var j, A, k, l, B, W, X, C, Y, Z, D, u, aa, ab, ac, ad int32
	var g, E, ae, b, F, af, ag, ah, ai, aj, ak, v int32
	_, _ = ah, aj
	n = 0
	G = m.G0
	c = G - 1024
	m.G0 = c
	if l1 != 0 {
		goto h
	}
	w = n
i:
	if w == 0 {
		goto j
	}
	p = Fn14296(m, 23331164)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if p == 0 {
		goto k
	}
	d = Fn14319(m, p, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if l2&128 != 0 {
		goto e
	}
	if l2&1 != 0 {
		goto l
	}
m:
	y = Fn14313(m, l0, c, 1024)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if y <= 0 {
		b = 1
		goto b
	}
	r = l2 & 524288
	z = y
	e = n
n:
	s = 0
	f = z
o:
	i = 1
	t = 0
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c+f-i))))
	if j == 10 {
		k = i
		l = t
		goto d
	}
	if s != 0 {
		goto p
	}
	if j != 13 {
		goto f
	}
	k = 0
	l = 1
d:
	B = 1
	if B < f {
		s = k
		f = f - B
		goto o
	}
	if r != 0 {
		goto q
	}
	if l != 0 {
		g = e
		goto c
	}
	W = Fn14312(m, d, 9352412)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W < 0 {
		b = 0
		goto b
	}
	g = e
c:
	E = Fn14313(m, l0, c, 1024)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if 0 < E {
		z = E
		e = g
		goto n
	}
	b = 1
b:
	F = 0
	af = Fn14304(m, d, 11, F, F)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn14320(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn14297(m, p)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	v = b & base.B2i32(0 < af)
g:
	m.G0 = c + 1024
	return v
h:
	w = l0
	goto i
j:
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8986562, 538, 8400623)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 13, 786690, o, o)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		v = o
		goto g
	}
a:
	return 0
k:
	Fn15026(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15027(m, 8986562, 548, 8400623)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 13, 524320, q, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	v = q
	goto g
e:
	h = Fn14306(m, l0, c, 1024)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	x = base.B2i32(h <= 0)
	if h <= 0 {
		b = x
		goto b
	}
	R = Fn14309(m, d, c, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == h {
		goto e
	}
	b = x
	goto b
l:
	T = Fn14312(m, d, 9352375)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T < 0 {
		b = n
		goto b
	}
	goto m
f:
	if r != 0 {
		goto r
	}
	u = e
s:
	aa = Fn14309(m, d, c, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != f {
		goto t
	}
	if s == 0 {
		g = u
		goto c
	}
	ac = Fn14312(m, d, 9352412)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac < 0 {
		b = 0
		goto b
	}
	g = u
	goto c
p:
	if j == 13 {
		k = i
		l = t
		goto d
	}
	A = 0
	if base.B2i32(r == A)|base.B2i32(j != 32) == A {
		k = i
		l = t
		goto d
	}
	goto f
q:
	g = e + 1
	goto c
r:
	if 0 < e {
		goto u
	}
v:
	u = 0
	goto s
u:
	C = e
w:
	Y = Fn14312(m, d, 9352412)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y < 0 {
		b = 0
		goto b
	}
	D = C - 1
	if D != 0 {
		C = D
		goto w
	}
	goto v
t:
	b = 0
	goto b
}
func Fn14746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var x, d, y, g, o, h, p, c, b, z, A, B, C, D, q, r int32
	var e, s, E, F, k, G, H, I, t, u, J, K, i, L, N, O int32
	var P, Q, j, R, v, w, S, T, U, V, f, W, X, Y, l, Z int32
	var n int32
	x = m.G0
	d = x - 16
	m.G0 = d
	if l5 == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l5)+48))
	g = y
i:
	if l2 == 0 {
		goto j
	}
	if l2 < 0 {
		goto c
	}
	if base.B2i32(l2 == 1)&base.B2i32(0 < l3) != 0 {
		goto c
	}
	h = 0
	p = l2 + 7
	c = int32(uint32(p) >> 3)
	b = Fn15905(m, c, 8987290, 45)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if b == 0 {
		f = h
		goto b
	}
	if l0 != 0 {
		goto k
	}
	J = Fn16360(m, g, b, c, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J <= 0 {
		f = h
		goto b
	}
d:
	i = p & 7
	if l3 < 0 {
		goto l
	}
	if l3 != 0 {
		goto m
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	j = int32(int64(Q) | int64(int32(1)<<(uint(i)%32)))
e:
	R = int32(int64(int32(510)<<(uint(i)%32))^int64(int32(-1))) & j
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(R)
	if l4 != 0 {
		goto n
	}
o:
	U = Fn14416(m, b, c, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = base.B2i32(U != 0)
b:
	Fn15910(m, b, c, 8987290, 93)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	n = f
g:
	m.G0 = d + 16
	return n
h:
	g = 0
	goto i
c:
	Fn15026(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15027(m, 8987290, 98, 8885315)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 3, 118, l, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	n = l
	goto g
j:
	if l3 != -1 {
		goto c
	}
	if l4 != 0 {
		goto c
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = o
	n = 1
	goto g
a:
	return 0
k:
	A = Fn16356(m, g, b, c, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A <= 0 {
		f = h
		goto b
	}
	if l0 != 1 {
		goto d
	}
	C = Fn16360(m, g, d+15, 1, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C <= 0 {
		f = h
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if uint32(q) < 42 {
		goto p
	}
	if 83 < uint32(q) {
		goto q
	}
	r = 255
r:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(r)
q:
	if c == 1 {
		goto d
	}
	e = b
	s = c - 1
s:
	E = Fn16360(m, g, d+15, 1, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E <= 0 {
		f = h
		goto b
	}
	k = int32(*(*int8)(unsafe.Add(a, uint32(d)+15)))
	if k < 0 {
		goto t
	}
	if uint32(k) <= 41 {
		goto u
	}
	if 83 < uint32(k) {
		goto f
	}
	I = 255
	*(*uint8)(unsafe.Add(a, uint32(e+1))) = uint8(I)
f:
	t = 1
	u = s - t
	if u != 0 {
		e = e + t
		s = u
		goto s
	}
	goto d
p:
	r = 0
	goto r
t:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(e+1))) = uint8(G)
	goto f
u:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(e+1))) = uint8(H)
	goto f
l:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	j = L
	goto e
m:
	if i != 0 {
		P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		j = int32(int64(P) | int64(int32(3)<<(uint(i-1)%32)))
		goto e
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	O = N | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(O)
	j = 1
	goto e
n:
	v = 1
	w = b + c - v
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	T = S | v
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(T)
	goto o
}
func Fn15583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var b, C, d, D, n, E, F, o, G, j, H, c, I, J, K, p int32
	var L, q, e, N, O, P, r, Q, s, R, S, T, U, t, V, u int32
	var W, X, Y, v, Z, aa, ab, ac, w, ad, ae, af, ag, k, ah, ai int32
	var aj, x, ak, y, al, am, an, z, ao, A, ap, aq, ar, as, at, au int32
	var av, B, aw, ax, l, ay, f, g, h, i, az, aA, aB int32
	b = 0
	C = m.G0
	d = C - 80
	m.G0 = d
	if l0 == b {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = D
g:
	if n == 0 {
		goto h
	}
	j = Fn15174(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if 65 <= uint32(j) {
		goto i
	}
	c = Fn14139(m, 23351032, l3)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if c != 0 {
		goto j
	}
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8990008, 202, 8419997)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 6, 114, p, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = j
k:
	f = 0
	g = q
	h = b
	i = b
b:
	Fn15911(m, d+16, g)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn14639(m, f)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn15079(m, h)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.G0 = d + 80
	return i
c:
	f = c
	g = e
	h = 0
	i = b
	goto b
i:
	Fn15864(m, 9228665, 8990008, 195)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e = Fn15174(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if e < 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s == 0 {
		goto d
	}
	R = Fn14100(m, s)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == e {
		goto d
	}
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8990008, 216, 8419997)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	t = 0
	Fn15028(m, 6, 123, t, t)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
f:
	n = 0
	goto g
h:
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8990008, 191, 8419997)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 6, 131, o, o)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		q = 0
		goto k
	}
a:
	return 0
l:
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15027(m, 8990008, 208, 8419997)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 6, 130, r, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = c
	g = j
	h = b
	i = b
	goto b
d:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u != 0 {
		goto m
	}
	v = 163
n:
	Z = Fn15192(m, v, d+12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = Fn16136(m, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	k = Fn15101(m, l7, af, l8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if k == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if al != 4 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = Fn14100(m, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn15579(m, l1, l2, ap, aq, as, k, e, d+16, l7, l8)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		l = b
		goto e
	}
	B = 0
	aw = Fn15127(m, l0, B, d+16, B, l6)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	l = aw
e:
	f = c
	g = e
	h = k
	i = l
	goto b
m:
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	X = Fn16144(m, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	v = X
	goto n
o:
	Fn15026(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15027(m, 8990008, 226, 8419997)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 6, 125, w, w)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
p:
	Fn15026(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn15027(m, 8990008, 232, 8419997)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 6, 125, x, x)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
q:
	Fn15026(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn15027(m, 8990008, 237, 8419997)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	z = 0
	Fn15028(m, 6, 126, z, z)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	l = b
	goto e
}
func Fn15877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, V, f, H, W, u, X, Y, Z, I, aa, J, ab, K, L, ac int32
	var v, N, ad, w, b, O, ae, g, x, h, y, j, af, ag, ah, k int32
	var P, l, n, z, ai, Q, A, o, aj, ak, al, p, B, am, an, d int32
	var C, D, E, ao, R, F, q, ap, aq, ar, r, i, s, S, as, at int32
	var au, av, aw, G, ax, ay, T, U, t, az, c int32
	_ = ax
	e = 0
	V = m.G0
	f = V - 48
	m.G0 = f
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	W = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if W == e {
		goto j
	}
	u = Fn15830(m, H)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if u == 0 {
		c = e
		goto b
	}
	if 18 <= uint32(l0) {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if J == 0 {
		c = e
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(ab == 1) == 0 {
		c = e
		goto b
	}
	K = u + l0<<2
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if L == 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	v = ac
m:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if N == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	w = ad
o:
	if w < v {
		goto p
	}
	b = v
q:
	if 0 < b {
		goto r
	}
	c = base.B2i32(b == 0)
b:
	m.G0 = f + 48
	return c
j:
	c = 1
	goto b
a:
	return 0
k:
	Fn15026(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn15027(m, 8989130, 37, 8723797)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	I = 0
	Fn15028(m, 15, 524550, I, I)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = e
	goto b
l:
	v = -1
	goto m
n:
	w = -1
	goto o
p:
	b = w
	goto q
r:
	if 10 <= uint32(b) {
		goto s
	}
	g = f
t:
	x = g
	h = e
u:
	y = *(*int32)(unsafe.Add(a, uint32(K+4)))
	j = 0
	if y == j {
		k = j
		goto c
	}
	if h < 0 {
		k = j
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	if af <= h {
		k = j
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+h<<2)))
	k = ah
c:
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	P = h + 1
	if b != P {
		x = x + 4
		h = P
		goto u
	}
	l = b - 1
	n = 0
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if z == n {
		B = n
		goto f
	}
	if z == 0 {
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	Q = ai
w:
	if Q < b {
		B = n
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = 0
	if A == o {
		p = o
		goto d
	}
	if l < 0 {
		p = o
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	if aj <= l {
		p = o
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(A)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak+l<<2)))
	p = al
d:
	B = p
f:
	am = Fn15878(m, l1, l, B)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		t = n
		goto g
	}
	d = 0
	C = g
x:
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if E == D {
		i = D
		goto h
	}
	if E == 0 {
		goto y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	R = ao
z:
	if R <= d {
		i = D
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = 0
	if F == q {
		r = q
		goto e
	}
	if d < 0 {
		r = q
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	if ap <= d {
		r = q
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+d<<2)))
	r = ar
e:
	i = r
h:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = i
	s = *(*int32)(unsafe.Add(a, uint32(C)))
	if s == 0 {
		G = i
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if S == 0 {
		G = i
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	at = *(*int32)(unsafe.Add(a, uint32(s)+4))
	au = m.T0[S].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l1, l2, f+44, d, as, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto A
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)+44))
	G = aw
i:
	ax = Fn15878(m, l1, d, G)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	T = 1
	U = d + T
	if b != U {
		d = U
		C = C + 4
		goto x
	}
	t = T
g:
	if f == g {
		c = t
		goto b
	}
	Fn15908(m, g, 8989130, 336)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	c = t
	goto b
B:
	c = e
	goto b
s:
	O = Fn15810(m, b, 4, 8989130, 304)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if O == 0 {
		goto B
	}
	g = O
	goto t
v:
	Q = -1
	goto w
y:
	R = -1
	goto z
A:
	t = 0
	goto g
}
func Fn16459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, aw, e, k, ax, ay, az, f, A, aA, aB, aC, g, L, aD, aE int32
	var aF, aG, aH, aI, aJ, l, n, N, O, P, Q, R, aK, o, p, S int32
	var T, U, V, W, aL, aM, X, aN, Y, q, aO, aP, aQ, B, C, aR int32
	var aS, aT, D, r, aU, aV, aW, E, aX, aY, s, t, Z, aa, ab, ac int32
	var ad, aZ, u, v, ae, af, ag, ah, ai, a0, w, x, aj, ak, al, am int32
	var an, a1, j, b, a2, ao, F, G, ap, a3, a4, a5, i, H, I, aq int32
	var a6, a7, a8, y, J, K, ar, a9, ba, bb, z, h, bc, bd, as, be int32
	var at, bf, bg, bh, au, bi, bj, bk, bl, av, bm, d int32
	_ = bg
	c = 0
	if l1 == c {
		d = c
		goto a
	}
	if l2 == 0 {
		d = c
		goto a
	}
	if l3 == 0 {
		d = c
		goto a
	}
	if l1 == 0 {
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = aw
s:
	if e < 2 {
		d = c
		goto a
	}
	k = 0
	if l1 == k {
		f = k
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ax <= k {
		f = k
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay+0)))
	f = az
e:
	A = 0
	if l1 == A {
		g = A
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aA <= 1 {
		g = A
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	g = aC
f:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f|L == 0 {
		d = c
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g|aD == 0 {
		d = c
		goto a
	}
	if f != 0 {
		goto t
	}
u:
	if g != 0 {
		goto v
	}
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = aJ + 1
	l = 0
	if l1 == l {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n <= l {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n-1 != l {
		goto x
	}
	Q = n
	R = l
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = base.B2i32(aK != 0) | base.B2i32(Q < 3)
g:
	o = 0
	if l1 == o {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p <= o {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p-1 != o {
		goto z
	}
	V = p
	W = o
A:
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = base.B2i32(aL != 0) | base.B2i32(V < 3)
h:
	if l2 == 0 {
		goto B
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = aM
C:
	if X != e {
		goto c
	}
	if l3 == 0 {
		goto D
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l3)))
	Y = aN
E:
	if e != Y+1 {
		goto c
	}
	q = 0
	if l2 == q {
		B = q
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aO <= q {
		B = q
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+0)))
	B = aQ
i:
	C = 0
	if l2 == C {
		D = C
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aR <= 1 {
		D = C
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	D = aT
j:
	r = 0
	if l3 == r {
		E = r
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aU <= r {
		E = r
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+0)))
	E = aW
k:
	aX = Fn16450(m, l0, B, D, E)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if aX == 0 {
		d = c
		goto a
	}
	s = 0
	if l2 == s {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if t <= s {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if t-1 != s {
		goto F
	}
	ac = t
	ad = s
G:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ad
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = base.B2i32(aZ != 0) | base.B2i32(ac < 3)
l:
	u = 0
	if l2 == u {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v <= u {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if v-1 != u {
		goto H
	}
	ah = v
	ai = u
I:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ai
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = base.B2i32(a0 != 0) | base.B2i32(ah < 3)
m:
	w = 0
	if l3 == w {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	if x <= w {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if x-1 != w {
		goto J
	}
	am = x
	an = w
K:
	*(*int32)(unsafe.Add(a, uint32(l3))) = an
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = base.B2i32(a1 != 0) | base.B2i32(am < 3)
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if e == 2 {
		goto n
	}
	b = Fn16512(m, e)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if b != 0 {
		goto L
	}
M:
	if b != 0 {
		goto N
	}
O:
	if b == 0 {
		d = c
		goto a
	}
	ao = e - 2
P:
	F = 0
	if l1 == F {
		i = F
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if G == 0 {
		i = F
		goto o
	}
	ap = G - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ap
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = base.B2i32(a3 != 0) | base.B2i32(G < 3)
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+ap<<2)))
	i = a5
o:
	H = 0
	if l2 == H {
		y = H
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if I == 0 {
		y = H
		goto p
	}
	aq = I - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = base.B2i32(a6 != 0) | base.B2i32(I < 3)
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+aq<<2)))
	y = a8
p:
	J = 0
	if l3 == J {
		z = J
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	if K == 0 {
		z = J
		goto q
	}
	ar = K - 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = ar
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = base.B2i32(a9 != 0) | base.B2i32(K < 3)
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+ar<<2)))
	z = bb
q:
	if i == 0 {
		goto d
	}
	if y == 0 {
		goto d
	}
	if z == 0 {
		goto d
	}
	h = Fn15906(m, 20, 8988908, 795)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	bd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bd | 4
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	be = *(*int32)(unsafe.Add(a, uint32(as)+16))
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = be | 4
	at = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(at)+16))
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = bf | 4
	bg = Fn16524(m, b, h)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	au = ao - 1
	if au != 0 {
		ao = au
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = b
	bi = Fn16470(m, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	if bi != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = j
d:
	if b != 0 {
		goto Q
	}
R:
	Fn16527(m, b, 10393)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	return 0
a:
	return d
r:
	e = -1
	goto s
t:
	Fn14404(m, L)
	a = m.M
	aE = m.ExcPending
	if aE == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
		aF = *(*int32)(unsafe.Add(a, uint32(f)+16))
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = aF | 4
		goto u
	}
b:
	return 0
v:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn14404(m, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	aI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aI | 4
	goto w
x:
	O = (n + -1) << 2
	if O != 0 {
		goto S
	}
T:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = P
	R = P - 1
	goto y
S:
	base.MemoryCopy(m, N+0, N+4, O)
	goto T
z:
	T = (p + -1) << 2
	if T != 0 {
		goto U
	}
V:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = U
	W = U - 1
	goto A
U:
	base.MemoryCopy(m, S+0, S+4, T)
	goto V
B:
	X = -1
	goto C
D:
	Y = -1
	goto E
F:
	aa = (t + -1) << 2
	if aa != 0 {
		goto W
	}
X:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	ac = ab
	ad = ab - 1
	goto G
W:
	base.MemoryCopy(m, Z+0, Z+4, aa)
	goto X
H:
	af = (v + -1) << 2
	if af != 0 {
		goto Y
	}
Z:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	ah = ag
	ai = ag - 1
	goto I
Y:
	base.MemoryCopy(m, ae+0, ae+4, af)
	goto Z
J:
	ak = (x + -1) << 2
	if ak != 0 {
		goto aa
	}
ab:
	al = *(*int32)(unsafe.Add(a, uint32(l3)))
	am = al
	an = al - 1
	goto K
aa:
	base.MemoryCopy(m, aj+0, aj+4, ak)
	goto ab
n:
	if j != 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = base.B2i32(e != 2)
	av = 1
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = bm + av
	d = av
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10392
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10391
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10391
	goto R
ac:
	if j != 0 {
		goto ae
	}
af:
	Fn16527(m, j, 10388)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 10391
	goto af
}
func Fn16679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, s, t, D, E, F, u, G, v, g, h, ad, ae, H, d, i int32
	var c, af, ag, I, k, l, J, K, n, w, L, ah, e, x, ai, aj int32
	var b, ak, o, al, am, N, an, ao, ap, O, aq, P, ar, as, p, Q int32
	var R, S, y, q, at, au, av, aw, z, ax, T, ay, az, A, U, aA int32
	var V, aB, j, W, X, Y, B, r, aC, aD, aE, aF, aG, Z, aH, aI int32
	var C, aa, ab, aJ, ac, aK, aL int32
	f = 0
	if l3 == f {
		v = f
		goto f
	}
	s = l1
	t = l2
	D = l3
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if E == F {
		goto k
	}
	v = E - F
f:
	if 0 < v {
		goto d
	}
	g = 0
	if l3 == g {
		d = g
		goto g
	}
	h = g
l:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1+h))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l2+h))))
	if ad != ae {
		d = h
		goto g
	}
	H = h + 1
	if l3 != H {
		h = H
		goto l
	}
	d = l3
g:
	i = -1
	if l3 == 0 {
		goto m
	}
	c = l3 - 1
n:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c))))
	if af != 0 {
		goto o
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l2+c))))
	if ag != 255 {
		goto p
	}
	I = 1
	if 2 <= c+I {
		c = c - I
		goto n
	}
	k = -1
	l = g
e:
	if d < k {
		e = i
		goto b
	}
	if l <= d {
		goto q
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l2+d))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1+d))))
	n = J ^ K
	w = base.I32_rotl(n-1, int32(31))
	if 63 < uint32(w) {
		e = i
		goto b
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(-9223372034707259253))>>(uint(base.I64_extend_i32_u(w))%64)))&1 == 0 {
		e = i
		goto b
	}
	if K&n&255 != 0 {
		e = i
		goto b
	}
	L = 255
	if n&J&L != n&L {
		e = i
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[120]))))
	e = ah | d<<3
b:
	x = e
r:
	if 0 <= x {
		goto s
	}
	b = Fn14198(m, 23555992)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	o = Fn14198(m, 23555912)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if o == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if am != 0 {
		goto t
	}
	N = Fn14153(m, 3)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(ao))) = N
	if N == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = ap
u:
	aq = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aq == 0 {
		goto v
	}
w:
	if l3 == 0 {
		goto x
	}
	p = l3
y:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p+(l1-1)))))
	R = base.B2i32(Q == 0)
	if Q != 0 {
		goto z
	}
	S = p - 1
	if S != 0 {
		p = S
		goto y
	}
	y = R
	q = f
h:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = Fn14148(m, au, l1, q)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto c
	}
	z = 0
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = z | ay&-16 | 8
	if y == 0 {
		goto A
	}
B:
	if l3 == 0 {
		goto C
	}
	j = l3
D:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j+(l2-1)))))
	X = base.B2i32(W != 255)
	if W != 255 {
		goto E
	}
	Y = 1
	if Y < j {
		j = j - Y
		goto D
	}
	B = X
	r = z
i:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aE = Fn14148(m, aD, l2, r)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = 0 | aH&-16 | 8
	if B != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return 1
d:
	return 0
k:
	u = 1
	G = D - u
	if G != 0 {
		s = s + u
		t = t + u
		D = G
		goto j
	}
	v = f
	goto f
m:
	k = -1
	l = g
	goto e
o:
	k = c
	l = c + 1
	goto e
p:
	k = c
	l = c + 1
	goto e
q:
	x = d << 3
	goto r
s:
	ai = Fn16676(m, l0, l1, x, l3)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		return ai
	}
a:
	return 0
c:
	Fn14193(m, b, 23555992)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto d
t:
	O = o
	goto u
v:
	P = Fn14153(m, 3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = P
	if P == 0 {
		goto c
	}
	goto w
x:
	y = 1
	q = f
	goto h
z:
	y = R
	q = p
	goto h
A:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1+q-1))))
	A = -8
H:
	U = A + 1
	if az<<(uint(A+9)%32)&255 != 0 {
		A = U
		goto H
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aB | (0 - U)
	goto B
C:
	B = 0
	r = z
	goto i
E:
	B = X
	r = j
	goto i
F:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l2+r-1))))
	C = -8
I:
	aa = C + 1
	ab = int32(base.Ui32(int32(255)) >> (uint(C+9) % 32))
	if ab&aI != ab {
		C = aa
		goto I
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aK | (0 - aa)
	goto G
}
func Fn16761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, u, G, H, I, v, d, J, K, L, k, w, N, O int32
	var l, P, Q, R, n, S, x, e, y, f, o, T, U, p, V, W int32
	var X, Y, Z, aa, z, c, ab, ac, g, ad, ae, af, h, ag, ah, q int32
	var ai, r, aj, A, i, B, j, s, ak, al, t, am, an, ao, ap, aq int32
	var ar, as, C, at, D int32
	_, _, _, _, _, _, _, _ = G, N, Q, W, ab, ag, an, ar
	E = m.G0
	b = E - 80
	m.G0 = b
	if l0 == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = F
h:
	if 0 < u {
		goto i
	}
j:
	if l0 == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = I
l:
	if v <= 0 {
		goto c
	}
	d = 0
	if l0 == d {
		k = d
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J <= d {
		k = d
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K+0)))
	k = L
d:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9357320
	w = l2 + 2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	N = Fn14335(m, l1, 8558373, b+48)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if P != 7 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	S = *(*int32)(unsafe.Add(a, uint32(n)+8))
	x = 4
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	if x <= e {
		goto n
	}
	y = e
o:
	if 16 <= e {
		goto p
	}
	f = y
q:
	o = Fn16874(m, S, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)+8))
	p = Fn16874(m, U+f, e-f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
	if p == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	W = Fn14335(m, l1, 8562052, b+32)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	Fn15908(m, o, 8978623, 247)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn15908(m, p, 8978623, 248)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
r:
	if l0 == 0 {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = aa
t:
	if z < 2 {
		goto c
	}
	c = 1
u:
	ab = Fn14312(m, l1, 9356698)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = 0
	if l0 == g {
		h = g
		goto b
	}
	if c < 0 {
		h = g
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ad <= c {
		h = g
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae+c<<2)))
	h = af
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	ag = Fn14335(m, l1, 8558373, b+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if ai == 7 {
		goto v
	}
	ar = Fn16818(m, l1, q)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
w:
	C = c + 1
	if l0 == 0 {
		goto x
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = at
y:
	if C < D {
		c = C
		goto u
	}
c:
	m.G0 = b + 80
	return
g:
	u = -1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	G = Fn14335(m, l1, 9338688, b - -64)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto j
	}
a:
	return
k:
	v = -1
	goto l
m:
	Q = Fn16818(m, l1, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto r
n:
	y = x
	goto o
p:
	f = 16
	goto q
s:
	z = -1
	goto t
v:
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	A = 4
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	if A <= i {
		goto z
	}
	B = i
A:
	if 16 <= i {
		goto B
	}
	j = B
C:
	s = Fn16874(m, aj, j)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = Fn16874(m, al+j, i-j)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	if t == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	an = Fn14335(m, l1, 8562052, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
f:
	Fn15908(m, s, 8978623, 247)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn15908(m, t, 8978623, 248)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto w
z:
	B = A
	goto A
B:
	j = 16
	goto C
x:
	D = -1
	goto y
}
func Fn17339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, s, t, u, v, h, w, x, y, i, z, c, A, B, j, C int32
	var D, E, k, F, l, n, G, H, I, o, J, K, L, p, N, O int32
	var P, e, Q, R, S, q, T, U, V, r, W, f, g, b, X int32
	d = 0
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < d {
		goto h
	}
	if l5 == 0 {
		goto i
	}
	if uint32(l3) < uint32(l5) {
		goto j
	}
	if l4 == 0 {
		g = d
		goto c
	}
	if l5 < 0 {
		goto k
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if c&2 == 0 {
		goto l
	}
	if l5&7 == 0 {
		goto e
	}
	if c&1 != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8980091, 192, 8717360)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 57, 230, k, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	b = 0
b:
	X = m.G0
	m.G0 = X + 32
	return b
h:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = g
	goto b
f:
	g = 1
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto f
j:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8980091, 266, 8607655)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 57, 106, h, h)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		b = 0
		goto b
	}
a:
	return 0
k:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8980091, 180, 8717360)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 230, i, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = 0
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	goto f
m:
	f = l5 - 8
	goto d
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if G != 0 {
		goto n
	}
	if c&8 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	e = m.T0[P].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0+128, (l0+32)&(c<<29>>31), l1, l4, l5, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if e == 0 {
		goto p
	}
	if 0 <= e {
		f = e
		goto d
	}
	Fn15026(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn15027(m, 8980091, 234, 8717360)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 57, 217, r, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	b = 0
	goto b
e:
	if l1 != 0 {
		goto g
	}
	if c&1 != 0 {
		goto q
	}
	l = l5
r:
	n = l + 8
	if n <= 0 {
		g = d
		goto c
	}
	f = n
	goto d
s:
	if l1 == 0 {
		goto m
	}
	goto g
l:
	if base.B2i32(l5&7 == 0)&base.B2i32(16 <= uint32(l5)) != 0 {
		goto s
	}
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8980091, 186, 8717360)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 230, j, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = 0
	goto b
q:
	l = (l5 + 7) & -8
	goto r
n:
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8980091, 218, 8717360)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 57, 240, o, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	b = 0
	goto b
o:
	Fn15026(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15027(m, 8980091, 222, 8717360)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 57, 114, p, p)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	b = 0
	goto b
p:
	Fn15026(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15027(m, 8980091, 230, 8717360)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 57, 102, q, q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	b = 0
	goto b
}
func Fn18118(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, D, y, z, c, V, q, b, W, E, e, X, F, f, Y, A int32
	var s, B, G, Z, g, aa, ab, r, ac, H, t, ad, ae, af, ag, u int32
	var v, I, w, ah, ai, aj, ak, J, al, x, am, an, C, K, L, N int32
	var O, P, Q, R, S, T, h, i, j, k, l, n, o, p, ao, ap int32
	var U, aq, ar, as, at, au, av, aw, ax int32
	d = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = 524298
	z = 431
	c = Fn15321(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	K = z
	L = y
	N = d
g:
	O = d
	P = 0
	Q = K
	R = L
	S = N
h:
	T = 0
	h = T
	i = T
	j = O
	k = P
	l = Q
	n = R
	o = S
	p = d
b:
	Fn15026(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn15027(m, 8977702, l, 8616375)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	U = 0
	Fn15028(m, 9, n, U, U)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn15322(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn14406(m, o)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn14406(m, j)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn14406(m, k)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn14406(m, i)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn14406(m, h)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn14383(m, p)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		return 0
	}
a:
	return 0
f:
	q = int32(uint32(l1+7) >> 3)
	b = Fn14421(m, D, q, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	E = D + q
	e = Fn14421(m, E, 20, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	F = E + 20
	f = Fn14421(m, F, q, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if f == 0 {
		goto i
	}
	s = F + q
	if l2 != 0 {
		goto j
	}
	g = Fn14421(m, s, 20, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if g == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ab | 4
	r = Fn14407(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if r != 0 {
		goto l
	}
	H = g
m:
	h = H
	i = 0
	j = e
	k = f
	l = 434
	n = 524291
	o = b
	p = d
	goto b
d:
	K = 434
	L = 524291
	N = b
	goto g
i:
	A = 0
	h = A
	i = A
	j = e
	k = A
	l = 434
	n = 524291
	o = b
	p = d
	goto b
e:
	w = 0
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b|ah == w {
		x = w
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e|ai == 0 {
		x = w
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f|aj == 0 {
		x = w
		goto c
	}
	Fn15758(m, c+8, b, e, f)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	J = 1
	al = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = al + J
	x = J
c:
	if x == 0 {
		goto n
	}
	am = Fn15325(m, c, v, u)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	return c
l:
	t = Fn14380(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if t == 0 {
		goto p
	}
	ae = Fn14397(m, r, f, g, b, t)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto q
	}
	Fn14383(m, t)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	u = g
	v = r
	I = s + 20
	goto e
j:
	B = 0
	G = Fn14421(m, s, q, B)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if G == 0 {
		H = B
		goto m
	}
	u = B
	v = G
	I = s + q
	goto e
k:
	O = e
	P = f
	Q = 434
	R = 524291
	S = b
	goto h
p:
	h = g
	i = r
	j = e
	k = f
	l = 434
	n = 524291
	o = b
	p = d
	goto b
q:
	h = g
	i = r
	j = e
	k = f
	l = 434
	n = 524291
	o = b
	p = t
	goto b
n:
	h = u
	i = v
	j = e
	k = f
	l = z
	n = y
	o = b
	p = d
	goto b
o:
	C = 0
	h = u
	i = v
	j = C
	k = C
	l = z
	n = y
	o = C
	p = d
	goto b
}
func Fn18771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var j, A, b, q, k, c, B, C, D, r, l, E, F, G, n, H int32
	var I, J, o, K, d, s, t, p, u, v, L, N, O, P, i, Q int32
	var w, e, x, y, R, z, S, T, U, V, W, X, f, g, h, Y int32
	var Z int32
	j = 0
	A = m.G0
	b = A - 368
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	B = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	C = Fn15441(m, l3, l2, B, b+176, b, 112)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto e
	}
	l = 0
	if q != 0 {
		goto f
	}
	d = c
	s = j
g:
	t = d + c
	if uint32(t) <= 168 {
		goto h
	}
	w = l
i:
	f = w
	g = d
	h = 0
b:
	Fn15911(m, b+176, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn15498(m, h)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		m.G0 = b + 368
		return f
	}
a:
	return 0
e:
	r = 0
	f = r
	g = r
	h = j
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l4)+72))
	F = Fn15441(m, l5, l4, E, b+176+c, b, 112-c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n != 0 {
		goto k
	}
l:
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8981544, 153, 8406643)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 57, 220, o, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = l
	g = c
	h = o
	goto b
j:
	f = l
	g = c
	h = j
	goto b
m:
	d = c << 1
	s = n + 9
	goto g
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if H&1 != 0 {
		goto m
	}
	goto l
n:
	e = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if 64 < uint32(e) {
		goto c
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	y = 8
	R = x<<(uint(y)%32) | int32(uint32(x&65280)>>(uint(y)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+366)) = uint16(R)
	z = 0
	S = Fn15795(m, i, b+288, e, z, z, 23686748, b+366, 2, 8720739, b+176, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto o
	}
	V = Fn15796(m, i, l1, e, b+288, e, 23686748, b+366, 2, 8483598, b, t)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15911(m, b+288, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if V == 0 {
		goto c
	}
	f = 1
	g = d
	h = i
	goto b
h:
	p = 0
	u = base.B2i32(c == p)
	if u == p {
		goto p
	}
q:
	if u == 0 {
		goto r
	}
s:
	if q == 0 {
		goto d
	}
	if c == p {
		goto d
	}
	base.MemoryCopy(m, b+c<<1, s, c)
d:
	v = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = Fn15797(m, L, N, O, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
	w = v
	goto i
p:
	base.MemoryCopy(m, b, l6, c)
	goto q
r:
	base.MemoryCopy(m, c+b, l7, c)
	goto s
c:
	f = v
	g = d
	h = i
	goto b
o:
	Fn15911(m, b+288, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn18913(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, I, s, z, c, h, l, i, j, k, n, o, J, K, L, N int32
	var u, O, P, Q, b, p, q, r, d, e, A, B, R, C, S, T int32
	var t, v, U, w, V, D, E, W, F, X, Y, x, Z, G, aa, ab int32
	var ac, ad, H, ae, af, ag, ah, ai, y, aj, ak, g int32
	f = 0
	I = m.G0
	s = I - 16
	m.G0 = s
	if l0 == f {
		goto k
	}
	if l1 == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		goto b
	}
	c = l1
	h = z
	l = f
	i = f
	j = f
	k = f
	n = f
	o = f
l:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch J - 100 {
	case 0:
		goto m
	default:
		b = l
		p = i
		q = j
		r = k
		d = n
		e = o
	case 3:
		goto n
	case 12:
		goto o
	}
d:
	A = c + 20
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != 0 {
		c = A
		h = B
		l = b
		i = p
		j = q
		k = r
		n = d
		o = e
		goto l
	}
	if d == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch R {
	case 0:
		C = 9160523
		goto h
	case 1:
		goto p
	default:
	}
i:
	Fn15026(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15027(m, 8977326, 596, 8530933)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 57, 524550, x, x)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	g = x
c:
	m.G0 = s + 16
	return g
k:
	g = 0
	goto c
b:
	g = 1
	goto c
e:
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15027(m, 8965924, u, 8614789)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	Fn15028(m, 57, 252, 8909657, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = 0
	goto c
q:
	if k == 0 {
		b = l
		p = i
		q = j
		r = c
		d = n
		e = c
		goto d
	}
	u = 552
	goto e
f:
	b = l
	p = i
	q = j
	r = k
	d = n
	e = o
	goto d
o:
	N = Fn28015(m, 8549721, h+1)
	a = m.M
	if N == 0 {
		goto q
	}
	goto f
n:
	L = Fn28015(m, 8625056, h+1)
	a = m.M
	if L != 0 {
		goto f
	}
	if j == 0 {
		b = l
		p = i
		q = c
		r = k
		d = c
		e = o
		goto d
	}
	u = 541
	goto e
m:
	K = Fn28015(m, 8695952, h+1)
	a = m.M
	if K != 0 {
		goto f
	}
	if i == 0 {
		b = c
		p = c
		q = j
		r = k
		d = n
		e = o
		goto d
	}
	u = 530
	goto e
a:
	return 0
g:
	if e != 0 {
		goto r
	}
j:
	if b == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if af == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ag == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15908(m, ah, 8977326, 612)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y
	aj = Fn15993(m, b, l0+16, y, l0+20)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		g = y
		goto c
	}
	goto b
h:
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if S != 4 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = T
	v = C
s:
	U = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	w = Fn15868(m, U)
	a = m.M
	V = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	D = Fn15868(m, V)
	a = m.M
	if w != D {
		F = D
		goto t
	}
	E = 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if W != 0 {
		t = t + E
		v = v + E
		goto s
	}
	F = w
t:
	if w-F == 0 {
		goto g
	}
	goto i
p:
	C = 9163792
	goto h
r:
	G = 0
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aa != 4 {
		g = G
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15908(m, ab, 8977326, 604)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = Fn15919(m, ad, 8977326, 605)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	if H == 0 {
		g = G
		goto c
	}
	goto j
	goto j
}
func Fn18960(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, F, s, z, e, d, k, h, i, j, l, n, G, H, I, J int32
	var A, K, B, L, v, N, O, P, b, o, p, q, f, g, C, D int32
	var Q, R, S, w, T, U, x, V, E, W, X, t, u, Y, Z, aa int32
	var ab, ac, y, ad, r int32
	c = 0
	F = m.G0
	s = F - 16
	m.G0 = s
	if l0 == c {
		goto g
	}
	if l1 == 0 {
		t = c
		u = c
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		t = c
		u = c
		goto e
	}
	e = l1
	d = z
	k = c
	h = c
	i = c
	j = c
	l = c
	n = c
h:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch G - 99 {
	case 0:
		goto i
	default:
		b = k
		o = h
		p = i
		q = j
		f = l
		g = n
	case 13:
		goto j
	}
b:
	C = e + 20
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D != 0 {
		e = C
		d = D
		k = b
		h = o
		i = p
		j = q
		l = f
		n = g
		goto h
	}
	if b == 0 {
		t = f
		u = g
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Q != 5 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = Fn15905(m, U, 8977227, 429)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	if x == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if E != 0 {
		goto m
	}
n:
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = X
	t = f
	u = g
e:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = Fn17137(m, l0+16, t, u, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto o
	}
	Fn15026(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15027(m, 8977227, 463, 8530974)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	y = 0
	Fn15028(m, 57, 524550, y, y)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	r = y
c:
	m.G0 = s + 16
	return r
g:
	r = 0
	goto c
d:
	b = k
	o = h
	p = i
	q = j
	f = l
	g = n
	goto b
f:
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8965821, v, 8614872)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	Fn15028(m, 57, 252, 8909657, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = 0
	goto c
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if I != 114 {
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	switch J - 105 {
	case 0:
		goto p
	default:
		b = k
		o = h
		p = i
		q = j
		f = l
		g = n
		goto b
	case 6:
		goto q
	}
i:
	H = Fn28015(m, 8608071, d+1)
	a = m.M
	if H != 0 {
		goto d
	}
	if h == 0 {
		b = k
		o = e
		p = i
		q = j
		f = e
		g = n
		goto b
	}
	v = 355
	goto f
q:
	L = Fn28015(m, 8549723, d+3)
	a = m.M
	if L != 0 {
		goto d
	}
	if i == 0 {
		b = k
		o = h
		p = e
		q = j
		f = l
		g = e
		goto b
	}
	v = 385
	goto f
p:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if A != 118 {
		goto r
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	B = K
s:
	if B != 0 {
		goto d
	}
	if j == 0 {
		b = e
		o = h
		p = i
		q = e
		f = l
		g = n
		goto b
	}
	v = 374
	goto f
r:
	B = 118 - A
	goto s
a:
	return 0
k:
	Fn15026(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15027(m, 8977227, 426, 8644841)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 57, 524550, w, w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = w
	goto c
l:
	r = 0
	goto c
m:
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	base.MemoryCopy(m, x, W, E)
	goto n
o:
	r = 1
	goto c
}
func Fn19058(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, al, br, bs, am, an, ao, d, bt, bu, ap, E, q, bv, i, aq int32
	var ar, as, bw, bx, F, G, at, au, av, aw, ax, r, s, j, k, ay int32
	var az, H, t, by, l, aA, aB, aC, bz, bA, I, J, aD, aE, aF, aG int32
	var aH, u, v, n, aI, b, bB, w, e, bC, K, L, N, bD, aJ, bE int32
	var O, x, aK, aL, aM, P, aN, aO, Q, R, aP, aQ, S, T, aR, U int32
	var V, aS, W, X, aT, aU, aV, aW, aX, aY, aZ, a0, bF, Y, a1, a2 int32
	var Z, a3, aa, ab, a4, ac, ad, a5, ae, af, a6, a7, y, bG, bH, a8 int32
	var bI, a9, bJ, bK, bL, ba, bM, bN, bb, bO, c, bP, bQ, bR, bc, bS int32
	var bd, ag, z, bT, o, be, bf, bg, bU, bV, ah, ai, bh, bi, bj, bk int32
	var bl, A, B, bW, bX, bm, bY, bZ, C, b0, f, b1, b2, b3, b4, bn int32
	var b5, b6, b7, b8, aj, b9, ca, bo, cb, ak, cc, cd, ce, bp, cf, cg int32
	var bq, ch, g, ci, cj, h, D int32
	_, _ = bu, bS
	p = 0
	if l1&131 == p {
		goto s
	}
	al = 3
	if l1&al == al {
		goto t
	}
	am = 1
	if l1&am != 0 {
		goto u
	}
	if l1&2 == 0 {
		D = am
		goto g
	}
v:
	b = 0
	bB = m.G0
	w = bB - 16
	m.G0 = w
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == b {
		h = b
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bC == 0 {
		h = b
		goto b
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = L - 1
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if bD&4 != 0 {
		goto w
	}
	if L == 0 {
		goto x
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(bF+N<<2)))
	a1 = 0
	a2 = 16
	Z = int32(uint32(Y) >> (uint(a2) % 32))
	if Z != 0 {
		goto y
	}
	a3 = a1
z:
	if Z != 0 {
		goto A
	}
	aa = Y
B:
	ab = int32(uint32(aa) >> 8)
	if ab != 0 {
		goto C
	}
	a4 = 0
D:
	if ab != 0 {
		goto E
	}
	ac = aa
F:
	ad = int32(uint32(ac) >> 4)
	if ad != 0 {
		goto G
	}
	a5 = 0
H:
	if ad != 0 {
		goto I
	}
	ae = ac
J:
	af = int32(uint32(ae) >> 2)
	if af != 0 {
		goto K
	}
	a6 = 0
L:
	if af != 0 {
		goto M
	}
	a7 = ae
N:
	y = N<<5 | base.B2i32(Y != a1) | a3 | a4 | a5 | a6 + base.B2i32(1 < uint32(a7))
l:
	if 16385 <= y {
		goto O
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if bJ <= 0 {
		goto P
	}
	bK = *(*int32)(unsafe.Add(a, uint32(a9)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	ba = bL & 1
Q:
	if ba == 0 {
		goto R
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bP <= 0 {
		goto S
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bc = bR & 1
T:
	if bc != 0 {
		goto U
	}
V:
	Fn15026(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Fn15027(m, 8983230, 314, 8970289)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bm = 0
	Fn15028(m, 4, 178, bm, bm)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	h = b
b:
	m.G0 = w + 16
	D = h
g:
	return D
s:
	return 1
t:
	br = Fn16432(m, l0)
	a = m.M
	bs = m.ExcPending
	if bs == 0 {
		return base.B2i32(0 < br)
	}
a:
	return 0
u:
	an = l1 & 2
	ao = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d == ao {
		n = p
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bt == 0 {
		n = p
		goto h
	}
	bu = 23346280
	if d == 0 {
		goto W
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E != 0 {
		goto X
	}
	q = 1
Y:
	bv = *(*int32)(unsafe.Add(a, _consts[121]))
	if E != bv {
		r = q
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, _consts[122]))
	if aq < i {
		r = q
		goto d
	}
	if E != 0 {
		goto Z
	}
	ar = -1
aa:
	if i < aq {
		goto m
	}
	if i <= 0 {
		goto ab
	}
	as = i<<2 - 4
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	bx = *(*int32)(unsafe.Add(a, _consts[123]))
	F = as + bw
	G = bx + as
	at = i + 1
ac:
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(av) < uint32(au) {
		r = q
		goto d
	}
	if uint32(au) < uint32(av) {
		goto m
	}
	aw = 4
	ax = at - 1
	if 2 <= ax {
		F = F - aw
		G = G - aw
		at = ax
		goto ac
	}
	s = 0
i:
	if s < 0 {
		n = p
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto ad
	}
	ay = 0
ae:
	if ay == 0 {
		goto af
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if H != 0 {
		goto ag
	}
	t = 1
ah:
	by = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if H != by {
		u = t
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aA < l {
		u = t
		goto e
	}
	if H != 0 {
		goto ai
	}
	aB = -1
aj:
	if l < aA {
		goto n
	}
	if l <= 0 {
		goto ak
	}
	aC = l<<2 - 4
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	I = aC + bz
	J = bA + aC
	aD = l + 1
al:
	aE = *(*int32)(unsafe.Add(a, uint32(I)))
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(aF) < uint32(aE) {
		u = t
		goto e
	}
	if uint32(aE) < uint32(aF) {
		goto n
	}
	aG = 4
	aH = aD - 1
	if 2 <= aH {
		I = I - aG
		J = J - aG
		aD = aH
		goto al
	}
	v = 0
j:
	n = int32(uint32(v) >> 31)
h:
	aI = base.B2i32(an == ao) & n
	if an == 0 {
		D = aI
		goto g
	}
	if n != 0 {
		goto v
	}
	D = aI
	goto g
W:
	if d != 0 {
		goto am
	}
	ap = 1
an:
	s = ap
	goto i
am:
	ap = -1
	goto an
X:
	q = -1
	goto Y
d:
	s = r
	goto i
Z:
	ar = 1
	goto aa
m:
	r = ar
	goto d
ab:
	s = 0
	goto i
ad:
	ay = j
	goto ae
af:
	if j != 0 {
		goto ao
	}
	az = base.B2i32(k != 0)
ap:
	v = az
	goto j
ao:
	az = -1
	goto ap
ag:
	t = -1
	goto ah
e:
	v = u
	goto j
ai:
	aB = 1
	goto aj
n:
	u = aB
	goto e
ak:
	v = 0
	goto j
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < aJ {
		goto aq
	}
	aZ = K
ar:
	if L != 0 {
		goto as
	}
	a0 = 0
at:
	y = a0
	goto l
aq:
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	O = bE
	x = N
	aK = K
	aL = aJ
	aM = K
au:
	if x != 0 {
		goto av
	}
	P = -1
aw:
	aN = 0
	aO = 16
	Q = *(*int32)(unsafe.Add(a, uint32(O)))
	R = int32(uint32(Q) >> (uint(aO) % 32))
	if R != 0 {
		goto ax
	}
	aP = aN
ay:
	aQ = 0
	if R != 0 {
		goto az
	}
	S = Q
aA:
	T = int32(uint32(S) >> 8)
	if T != 0 {
		goto aB
	}
	aR = aQ
aC:
	if T != 0 {
		goto aD
	}
	U = S
aE:
	V = int32(uint32(U) >> 4)
	if V != 0 {
		goto aF
	}
	aS = 0
aG:
	if V != 0 {
		goto aH
	}
	W = U
aI:
	X = int32(uint32(W) >> 2)
	if X != 0 {
		goto aJ
	}
	aT = 0
aK:
	if X != 0 {
		goto aL
	}
	aU = W
aM:
	if x != 0 {
		goto aN
	}
	aV = aP | base.B2i32(Q != aQ) | aR | aS | aT + base.B2i32(1 < uint32(aU))
aO:
	aW = (P^-1)&32 + aK + aV
	aX = 1
	aY = aL - aX
	if aY != 0 {
		O = O + 4
		x = x - aX
		aK = aW
		aL = aY
		aM = P
		goto au
	}
	aZ = aW
	goto ar
av:
	P = aM
	goto aw
ax:
	aP = aO
	goto ay
az:
	S = R
	goto aA
aB:
	aR = 8
	goto aC
aD:
	U = T
	goto aE
aF:
	aS = 4
	goto aG
aH:
	W = V
	goto aI
aJ:
	aT = 2
	goto aK
aL:
	aU = X
	goto aM
aN:
	aV = aN
	goto aO
as:
	a0 = aZ
	goto at
x:
	y = 0
	goto l
y:
	a3 = a2
	goto z
A:
	aa = Z
	goto B
C:
	a4 = 8
	goto D
E:
	ac = ab
	goto F
G:
	a5 = 4
	goto H
I:
	ae = ad
	goto J
K:
	a6 = 2
	goto L
M:
	a7 = af
	goto N
O:
	Fn15026(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn15027(m, 8983230, 294, 8970289)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	a8 = 0
	Fn15028(m, 4, 105, a8, a8)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	h = b
	goto b
P:
	ba = 0
	goto Q
R:
	Fn15026(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn15027(m, 8983230, 309, 8970289)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bb = 0
	Fn15028(m, 4, 174, bb, bb)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	h = b
	goto b
aP:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = Fn14379(m, bZ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	f = Fn14407(m)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if C == 0 {
		g = b
		goto c
	}
	if f == 0 {
		g = b
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b3 = Fn14464(m, f, b2, 23378812, C)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 != 0 {
		goto aQ
	}
o:
	Fn15026(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn15027(m, 8983230, 329, 8970289)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	bo = 0
	Fn15028(m, 4, 174, bo, bo)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	g = b
c:
	Fn14406(m, f)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	Fn14383(m, C)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	h = g
	goto b
S:
	bc = 0
	goto T
U:
	bS = 23346280
	if c == 0 {
		goto aR
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ag != 0 {
		goto aS
	}
	z = 1
aT:
	bT = *(*int32)(unsafe.Add(a, _consts[121]))
	if ag != bT {
		A = z
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, _consts[122]))
	if be < o {
		A = z
		goto f
	}
	if ag != 0 {
		goto aU
	}
	bf = -1
aV:
	if o < be {
		goto p
	}
	if o <= 0 {
		goto aW
	}
	bg = o<<2 - 4
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	bV = *(*int32)(unsafe.Add(a, _consts[123]))
	ah = bg + bU
	ai = bV + bg
	bh = o + 1
aX:
	bi = *(*int32)(unsafe.Add(a, uint32(ah)))
	bj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(bj) < uint32(bi) {
		A = z
		goto f
	}
	if uint32(bi) < uint32(bj) {
		goto p
	}
	bk = 4
	bl = bh - 1
	if 2 <= bl {
		ah = ah - bk
		ai = ai - bk
		bh = bl
		goto aX
	}
	B = 0
k:
	if 0 < B {
		goto aP
	}
	goto V
aR:
	if c != 0 {
		goto aY
	}
	bd = 1
aZ:
	B = bd
	goto k
aY:
	bd = -1
	goto aZ
aS:
	z = -1
	goto aT
f:
	B = A
	goto k
aU:
	bf = 1
	goto aV
p:
	A = bf
	goto f
aW:
	B = 0
	goto k
a0:
	ak = 1
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cd = Fn15226(m, cc, 5, C, 0, ak, w+12)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd != 1 {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bp == 2 {
		g = ak
		goto c
	}
	if 511 < y {
		goto q
	}
	if bp == 1 {
		g = ak
		goto c
	}
q:
	Fn15026(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn15027(m, 8983230, 340, 8970289)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	bq = 0
	Fn15028(m, 4, 174, bq, bq)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	g = 0
	goto c
aQ:
	bn = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if b5 != 1 {
		aj = bn
		goto r
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if b7 != 1 {
		aj = bn
		goto r
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aj = base.B2i32(b8 == 0)
r:
	if aj != 0 {
		goto a0
	}
	goto o
	goto o
}
func Fn19294(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, E, w, z, d, b, i, j, k, l, n, o, p, q, F, G int32
	var H, I, J, A, B, K, y, L, x, N, O, P, r, s, t, u int32
	var e, f, g, h, C, D, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, v int32
	c = 0
	E = m.G0
	w = E - 16
	m.G0 = w
	if l0 == c {
		v = c
		goto b
	}
	if l1 == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		goto e
	}
	d = l1
	b = z
	i = c
	j = c
	k = c
	l = c
	n = c
	o = c
	p = c
	q = c
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch F - 103 {
	case 0:
		goto j
	default:
		r = i
		s = j
		t = k
		u = l
		e = n
		f = o
		g = p
		h = q
	case 6:
		goto k
	case 12:
		goto l
	}
c:
	C = d + 20
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D != 0 {
		d = C
		b = D
		i = r
		j = s
		k = t
		l = u
		n = e
		o = f
		p = g
		q = h
		goto i
	}
	if g == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = Fn15976(m, g, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto g
	}
	v = 0
b:
	m.G0 = w + 16
	return v
e:
	v = 1
	goto b
d:
	r = i
	s = j
	t = k
	u = l
	e = n
	f = o
	g = p
	h = q
	goto c
f:
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8967468, x, 8613758)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b
	Fn15028(m, 57, 252, 8909657, w)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = 0
	goto b
l:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if I != 116 {
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	switch J - 97 {
	case 0:
		goto m
	default:
		r = i
		s = j
		t = k
		u = l
		e = n
		f = o
		g = p
		h = q
		goto c
	case 17:
		goto n
	}
k:
	H = Fn28015(m, 8443834, b+1)
	a = m.M
	if H != 0 {
		goto d
	}
	if j == 0 {
		r = i
		s = d
		t = k
		u = l
		e = n
		f = d
		g = p
		h = q
		goto c
	}
	x = 78
	goto f
j:
	G = Fn28015(m, 8790327, b+1)
	a = m.M
	if G != 0 {
		goto d
	}
	if k == 0 {
		r = i
		s = j
		t = d
		u = l
		e = d
		f = o
		g = p
		h = q
		goto c
	}
	x = 67
	goto f
n:
	L = Fn28015(m, 8738237, b+3)
	a = m.M
	if L != 0 {
		goto d
	}
	if l == 0 {
		r = i
		s = j
		t = k
		u = d
		e = n
		f = o
		g = p
		h = d
		goto c
	}
	x = 108
	goto f
m:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if A != 116 {
		goto o
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if B != 101 {
		goto p
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	y = K
h:
	if y != 0 {
		goto d
	}
	if i == 0 {
		r = d
		s = j
		t = k
		u = l
		e = n
		f = o
		g = d
		h = q
		goto c
	}
	x = 97
	goto f
o:
	y = 116 - A
	goto h
p:
	y = 101 - B
	goto h
a:
	return 0
g:
	if h == 0 {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = Fn15981(m, h, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		v = 0
		goto b
	}
q:
	if f == 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = Fn15981(m, f, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		v = 0
		goto b
	}
r:
	if e == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = Fn15981(m, e, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto e
	}
	v = 0
	goto b
}
func Fn19759(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, c, p, R, S, q, T, r, U, s, V, t, W, u, X, v int32
	var Y, w, Z, x, aa, y, ab, z, ac, A, ad, B, ae, C, af, D int32
	var g, h, i, j, k, l, n, o, b, d, e, f, E, F, G, H int32
	var I, J, K, L, N, O, P int32
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = 8
	p = Q << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p | R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	q = S << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = q
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	r = q | T
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = r
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	s = U << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	t = s | V
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	u = W << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = u
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	v = u | X
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = v
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	w = Y << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = w
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	x = w | Z
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = x
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	y = aa << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = y
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	z = y | ab
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = z
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	A = ac << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = A
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	B = A | ad
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = B
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	C = ae << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = C
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	D = C | af
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = D
	g = -160
	h = t
	i = v
	j = r
	k = x
	l = z
	n = B
	o = D
	for {
		b = l1 + g
		d = 9
		e = 7
		f = 65535
		E = (n<<(uint(d)%32) | int32(uint32(o)>>(uint(e)%32))) & f
		*(*int32)(unsafe.Add(a, uint32(b+212))) = E
		F = (l<<(uint(d)%32) | int32(uint32(n)>>(uint(e)%32))) & f
		*(*int32)(unsafe.Add(a, uint32(b+208))) = F
		G = (k<<(uint(d)%32) | int32(uint32(l)>>(uint(e)%32))) & f
		*(*int32)(unsafe.Add(a, uint32(b+204))) = G
		H = (i<<(uint(d)%32) | int32(uint32(k)>>(uint(e)%32))) & f
		*(*int32)(unsafe.Add(a, uint32(b+200))) = H
		I = (h<<(uint(d)%32) | int32(uint32(i)>>(uint(e)%32))) & f
		*(*int32)(unsafe.Add(a, uint32(b+196))) = I
		*(*int32)(unsafe.Add(a, uint32(b+192))) = (j<<(uint(d)%32) | int32(uint32(h)>>(uint(e)%32))) & f
		if g != 0 {
			J = *(*int32)(unsafe.Add(a, uint32(b+160)))
			K = 9
			L = 7
			N = 65535
			O = (J<<(uint(K)%32) | int32(uint32(j)>>(uint(L)%32))) & N
			*(*int32)(unsafe.Add(a, uint32(b+220))) = O
			P = (o<<(uint(K)%32) | int32(uint32(J)>>(uint(L)%32))) & N
			*(*int32)(unsafe.Add(a, uint32(b+216))) = P
			g = g + 32
			h = H
			i = G
			j = I
			k = F
			l = E
			n = P
			o = O
			continue
		}
		break
		break
	}
	return
}
func Fn20317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, A, c, n, o, p, q, B, r, s, t, C, d, e int32
	var D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S, T int32
	var U, u, V, W, X, Y, f, v, Z, b, w, x, aa, h int32
	var y, g, i, z int64
	_, _ = P, R
	j = l2
	k = l3
	l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if 0 < l1 {
		goto e
	}
	c = l
f:
	n = j<<3 + 96
	y = base.I64_extend_i32_u(n)
	if k != 0 {
		goto g
	}
	g = y + 200
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	p = l1 << 2
	q = *(*int32)(unsafe.Add(a, uint32(o+p)))
	if q != 0 {
		goto i
	}
	s = o
j:
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if g <= base.I64_extend_i32_s(t) {
		goto k
	}
	if t <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if e == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(D) <= uint32(d) {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+348))
	if uint32(E) <= uint32(d) {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+352))
	if uint32(d) < uint32(G) {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	*(*int32)(unsafe.Add(a, uint32(e)+336)) = d
a:
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if u != 0 {
		goto m
	}
	X = Fn19930(m, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	f = X
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	if f == 0 {
		goto o
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+24)) = uint32(g)
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	b = f
	w = Z
p:
	x = 2
	*(*int32)(unsafe.Add(a, uint32(w+l1<<(uint(x)%32)))) = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(j)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + j<<(uint(x)%32) + 84
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(k)
	if k == 0 {
		goto q
	}
r:
	return b
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = l + (A-l1)*40
	goto f
g:
	g = y
	goto h
i:
	Fn20292(m, l0, q)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+96))
		*(*int32)(unsafe.Add(a, uint32(r+p))) = 0
		s = r
		goto j
	}
b:
	return 0
k:
	C = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b = C
	w = s
	goto p
c:
	if d == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[124]))
	if K != 0 {
		goto s
	}
t:
	T = *(*int32)(unsafe.Add(a, _consts[125]))
	m.T0[T].(func(*base.Module, int32))(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	goto a
d:
	I = *(*int32)(unsafe.Add(a, uint32(e)+528))
	if I == 0 {
		goto c
	}
	Fn19923(m, e, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
l:
	F = *(*int32)(unsafe.Add(a, uint32(e)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	*(*int32)(unsafe.Add(a, uint32(e)+344)) = d
	goto a
s:
	L = *(*int32)(unsafe.Add(a, _consts[126]))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = 25704416
	Q = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, _consts[127])) = Q - N
	R = 25704452
	S = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, _consts[128])) = S - 1
	goto t
m:
	V = Fn19943(m, u, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	f = V
	goto n
o:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	return v
q:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = aa + n
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	z = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(h))) = z
	goto r
}
func Fn20464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, K, e, g, x, y, L, p, z, N, A, q, r, s, d int32
	var h, k, t, B, u, i, j, O, P, Q, R, C, S, T, l, v int32
	var D, E, w, F, G, H, I, n, c, U, o, V, W, X, Y, Z int32
	var aa, ab, ac, J, ad int32
	b = l2
	f = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if K == f {
		goto f
	}
	J = f
g:
	return J
h:
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+35)) = uint8(ad)
	return 0
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = e + l1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(x) < 192 {
		p = 0
		goto c
	}
	y = int32(uint32(x)>>4) - 12
	if 2 < uint32(y) {
		p = -8
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[129])))
	p = L
c:
	if uint32(b) < 12 {
		q = f
		r = f
		s = 0
		goto d
	}
	if uint32(b) < 256 {
		goto i
	}
	N = base.B2i32(uint32(b) < 65536)
	if uint32(b) < 65536 {
		goto j
	}
	A = 4
k:
	q = f
	r = N
	s = A
d:
	d = p + s
	if d != 0 {
		goto l
	}
	c = g
m:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	o = U & 15
	if uint32(b) <= 11 {
		goto n
	}
	if q != 0 {
		goto o
	}
	if r != 0 {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(b)
	Z = int32(uint32(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(Z)
	aa = int32(uint32(b) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(aa)
	ab = int32(uint32(b) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ab)
	ac = o | 224
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ac)
	J = d
	goto g
i:
	z = 1
	q = z
	r = f
	s = z
	goto d
j:
	A = 2
	goto k
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = h + d
	if 0 < d {
		goto q
	}
	H = d + (l1 ^ -1) + h
	if H == 0 {
		n = g
		goto a
	}
	I = 1
	base.MemoryCopy(m, g+I, g-d+I, H)
	n = g
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	c = n
	goto m
q:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(k) {
		goto r
	}
	D = e
	E = h
s:
	w = l1 + D
	F = E + (l1 ^ -1)
	if F == 0 {
		n = w
		goto a
	}
	G = w + 1
	base.MemoryCopy(m, G+d, G, F)
	n = w
	goto a
r:
	B = 100
	if t != 0 {
		goto t
	}
	u = B
u:
	if uint32(u) < uint32(k) {
		goto v
	}
	i = u
w:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, uint32(j)+356))
	if uint32(O) <= uint32(e) {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)+348))
	if uint32(P) <= uint32(e) {
		goto x
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+352))
	if uint32(e) < uint32(Q) {
		goto b
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(j)+310)))
	if uint32(i) <= uint32(R) {
		l = e
		v = h
		goto e
	}
b:
	C = Fn19944(m, j, e, base.I64_extend_i32_u(i))
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto y
	}
	if C == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = C
	v = T
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	D = l
	E = v
	goto s
t:
	u = t << 1
	goto u
v:
	i = k + B
	goto w
x:
	if 129 <= uint32(i) {
		goto b
	}
	l = e
	v = h
	goto e
y:
	return 0
n:
	V = o | b<<4
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(V)
	return d
o:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(b)
	W = o | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(W)
	return d
p:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(b)
	X = int32(uint32(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(X)
	Y = o | 208
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(Y)
	return d
}
func Fn20612(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, k, l, g, n, e, o, p, q, r, s, t, u, b, v int32
	var h, j, w, x, y, z, A, B, C, D, f int32
	var d, E, F, G, H, I, J, K, L, N, O, P, Q, R, S, T int64
	var U int64
	_ = o
	i = m.G0
	c = i + -64
	m.G0 = c
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if k == 44 {
		f = 0
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 14142
	e = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	o = Fn20528(m, i+-56, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	if q == 0 {
		f = e
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r&536870913 == 536870912 {
		f = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if s != 0 {
		f = e
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	b = Fn19943(m, u, 52)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if b == 0 {
		f = e
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	j = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	w = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(w)
	x = 156
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 276826112
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	y = *(*int32)(unsafe.Add(a, uint32(g)+28))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	E = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+32))
	G = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+24))
	I = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+8))
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)))
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = h
	P = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = U
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = Fn20522(m, A, y, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = B
	f = e
a:
	m.G0 = c - -64
	return f
b:
	return 0
}
func Fn20765(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, e, b, H, I, J, s, K, h, L, N, O, d, P int32
	var i, o, p, t, u, Q, R, v, S, T, U, V, j, w, x, y int32
	var k, q, z, W, X, A, r, B, Y, C, Z, l, aa, D, E, F int32
	var ab, ac, ad int32
	var n, G int64
	_ = U
	f = 0
	g = m.G0
	c = g + -64
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if e == f {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+20))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if I&64 != 0 {
		d = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	s = Fn20735(m, J, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if s == 0 {
		d = f
		goto d
	}
	h = Fn20582(m, b, 14132, s)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if h == 0 {
		d = f
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if N == 0 {
		goto g
	}
h:
	d = h
d:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < P {
		goto i
	}
j:
	if d == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if ac != d {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ad
b:
	m.G0 = c - -64
	return
a:
	return
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h
	goto h
i:
	i = g + -60
	o = g + -20
	p = f
k:
	t = e + 12 + p*24
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	n = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(i))) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	if d != 0 {
		goto l
	}
	v = b
m:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if T != 0 {
		goto b
	}
	U = Fn20571(m, l0, u)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if j == 0 {
		goto c
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = w
	G = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(o))) = G
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 14108
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if x <= w {
		goto c
	}
	y = j + 8
	k = x
	q = y
n:
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if z != 0 {
		goto o
	}
	if k < 2 {
		goto e
	}
p:
	k = k - 1
	q = q + 16
	goto n
l:
	Fn20583(m, b, u, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	v = R
	goto m
c:
	F = p + 1
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if F < ab {
		p = F
		goto k
	}
	goto j
q:
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if A <= 0 {
		goto c
	}
	r = 0
r:
	B = y + r<<4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if Y&3 != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if C == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(B)+4))
	l = C
s:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if Z == aa {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if D != 0 {
		l = D
		goto s
	}
f:
	E = r + 1
	if E != A {
		r = E
		goto r
	}
	goto c
e:
	goto q
o:
	W = Fn20528(m, g+-28, z)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto e
	}
	if 1 < k {
		goto p
	}
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	goto f
}
func Fn21016(m *base.Module, l0 int32) {
	a := m.M
	var s, t, c, u, d, j, e, v, k, l, f, w, n, b, x, y int32
	var g, o, p, z, A, B, C, D, E, q, F, G, r, H, h, I int32
	var J, K, L, N, O, P, Q, R, S, i, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	_, _, _, _, _, _, _ = v, N, P, X, Z, ah, aj
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if u == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	j = int32(uint32(d) >> 1)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	v = base.B2i32(uint32(e) < uint32(d))
	if uint32(e) < uint32(d) {
		goto d
	}
	k = j
e:
	if uint32(e) < uint32(d) {
		goto f
	}
	l = j - 1
g:
	f = k
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	n = w + f<<2
i:
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	if b != 0 {
		goto j
	}
	if f == l {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	C = base.I32_rem_u_s(f+1, B)
	f = C
	goto h
c:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	an = m.G0
	m.G0 = an + 32
	return
b:
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = D - E
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = F - G
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q - r + 10
	Fn21018(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if h != 0 {
		goto l
	}
m:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		goto n
	}
o:
	ad = *(*int32)(unsafe.Add(a, _consts[124]))
	if ad != 0 {
		goto p
	}
q:
	al = *(*int32)(unsafe.Add(a, _consts[125]))
	m.T0[al].(func(*base.Module, int32))(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto k
d:
	k = 0
	goto e
f:
	l = e
	goto g
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(n))) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = y - 1
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g != 0 {
		goto r
	}
s:
	Fn21021(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto i
r:
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(p)+44))
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = z - 1
	goto s
a:
	return
l:
	I = *(*int32)(unsafe.Add(a, _consts[124]))
	if I != 0 {
		goto t
	}
u:
	R = *(*int32)(unsafe.Add(a, _consts[125]))
	m.T0[R].(func(*base.Module, int32))(m, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto m
t:
	J = *(*int32)(unsafe.Add(a, _consts[126]))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 25704416
	O = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, _consts[127])) = O - K
	P = 25704452
	Q = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, _consts[128])) = Q - 1
	goto u
n:
	T = *(*int32)(unsafe.Add(a, _consts[124]))
	if T != 0 {
		goto v
	}
w:
	ab = *(*int32)(unsafe.Add(a, _consts[125]))
	m.T0[ab].(func(*base.Module, int32))(m, i)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto o
v:
	U = *(*int32)(unsafe.Add(a, _consts[126]))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 25704416
	Y = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, _consts[127])) = Y - V
	Z = 25704452
	aa = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, _consts[128])) = aa - 1
	goto w
p:
	ae = *(*int32)(unsafe.Add(a, _consts[126]))
	af = m.T0[ae].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 25704416
	ai = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, _consts[127])) = ai - af
	aj = 25704452
	ak = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, _consts[128])) = ak - 1
	goto q
}
func Fn21495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, b, n, J, d, K, L, h, f, o, p, N, O, P, q, r int32
	var s, t, i, u, j, k, v, e, w, l, x, y, Q, z, R, S int32
	var A, T, U, g, V, W, X, B, C, D, Y, Z, aa, E, ab, ac int32
	var F, ad, G, ae, H, af, ag, ah, ai, c int32
	_ = K
	I = m.G0
	b = I - 16
	m.G0 = b
	n = 3
	if l0 == 0 {
		c = n
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J != 2115074590 {
		c = n
		goto a
	}
	d = l0 + 12
	K = Fn27844(m, d)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = 0
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	o = f & 128
	p = f & 15
	if p == h {
		j = h
		k = h
		goto f
	}
	N = 25711912
	O = *(*int32)(unsafe.Add(a, _consts[130]))
	if O != N {
		goto j
	}
k:
	P = *(*int32)(unsafe.Add(a, _consts[131]))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if P != q&1073741823 {
		goto g
	}
	if f&3 != 1 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r - 1
l:
	if 1 < uint32(L) {
		c = 2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	l = 1
	switch l1 - l {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	default:
		c = l
	}
a:
	m.G0 = b + 16
	return c
g:
	goto l
f:
	v = l0 + 16
r:
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	if e == e {
		goto s
	}
	w = e
t:
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if e != e {
		goto r
	}
	if p == 0 {
		goto i
	}
	if o == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k)+80)) = 0
i:
	goto g
j:
	Fn27835(m)
	a = m.M
	goto k
h:
	if o != 0 {
		goto u
	}
v:
	s = q << 1 & (f << 29) >> 31 & 2147483647
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	u = 25711912
	if i == 25711984 {
		j = s
		k = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i-4))) = t
	j = s
	k = u
	goto f
u:
	*(*int32)(unsafe.Add(a, _consts[132])) = l0 + 28
	goto v
s:
	w = j
	goto t
e:
	c = 0
	goto a
b:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = int32(int64(ai) | int64(int32(1)<<(uint(y)%32)))
	goto e
w:
	ag = Fn22156(m, 25, l0+160)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	if ag == 0 {
		goto b
	}
	c = 4
	goto a
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 4
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = af
	goto e
p:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 4
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ae
	goto e
o:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 4
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ad
	goto e
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	switch C - 2 {
	case 0:
		goto x
	case 1, 3:
		goto c
	case 2:
		goto y
	default:
		c = l
		goto a
	case 5:
		goto z
	}
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 4
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	switch y - 2 {
	case 0:
		goto A
	case 1:
		goto b
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		c = 5
		goto a
	case 5:
		goto D
	default:
	}
	c = 1
	goto a
B:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if X == 0 {
		goto w
	}
	goto b
C:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if U&2 != 0 {
		goto b
	}
	g = l0 + 56
	Fn21547(m, g, 103, 14623, 14624, 14625)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = l0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+68)))
	W = V | 2
	*(*uint8)(unsafe.Add(a, uint32(g)+68)) = uint8(W)
	goto b
D:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if S != 0 {
		goto b
	}
	A = Fn21558(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = A
	if A != 0 {
		goto b
	}
	c = 4
	goto a
A:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if Q != 0 {
		goto b
	}
	z = Fn21486(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = z
	if z != 0 {
		goto b
	}
	c = 4
	goto a
d:
	return 0
c:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac & base.I32_rotl(int32(-2), C)
	goto e
y:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if E == 0 {
		goto c
	}
	Fn22157(m, E)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = 0
	goto c
z:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if Z == 0 {
		goto c
	}
	Fn21559(m, l0+156)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	goto c
x:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if D == 0 {
		goto c
	}
	Fn21490(m, D)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	goto c
}
func Fn21800(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, Q, f, g, R, S, T, U, l, V, W, X, Y, Z, n int32
	var aa, c, ab, o, p, q, r, s, t, h, ac, u, ad, v, ae, af int32
	var ag, ah, ai, w, d, aj, ak, al, am, x, y, z, A, B, C, D int32
	var i, E, F, j, G, an, H, ao, ap, aq, ar, as, I, at, au, av int32
	var aw, J, e int32
	var K, L, k, N, ax, O, ay int64
	_, _ = X, aq
	P = m.G0
	b = P - 32
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(Q)+216))
	g = l1 + 48
	R = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if R == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if 251 < uint32((T-52)&255) {
		goto d
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if U&8 == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if l != 0 {
		goto k
	}
l:
	Fn21517(m, l0, 8489375, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
e:
	X = Fn21797(m, l0, b+16, b+28)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	e = 10
c:
	m.G0 = b + 32
	return e
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if Z == 0 {
		goto m
	}
n:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ad&8 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if v != 0 {
		goto o
	}
p:
	Fn21517(m, l0, 8673880, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
f:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if uint32(ag) < 4 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	d = ah + w
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if uint32(ai-w) < 4 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 9 < uint32((aj-48)&255) {
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 9 < uint32((ak-48)&255) {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if 9 < uint32((al-48)&255) {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if am != 32 {
		goto a
	}
	x = b + 28
	y = b + 16
	L = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = L
	z = 8
	A = *(*int32)(unsafe.Add(a, uint32(x)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if uint32((B-58)&255) < 246 {
		j = z
		goto g
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[133]))))
	if C == 0 {
		j = z
		goto g
	}
	D = C
	i = A + 1
	k = L
q:
	N = base.I64_extend_i32_u(D) & 15
	ax = base.I64_div_s(999-N, int64(10))
	if ax < k {
		goto r
	}
	O = k*10 + N
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32((E-58)&255) < 246 {
		goto s
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[133]))))
	if F != 0 {
		D = F
		i = i + 1
		k = O
		goto q
	}
s:
	*(*int32)(unsafe.Add(a, uint32(x))) = i
	*(*int64)(unsafe.Add(a, uint32(y))) = O
	j = 0
g:
	G = j
t:
	if G != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if ay != 226 {
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if an&8 == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if H != 0 {
		goto u
	}
v:
	Fn21517(m, l0, 8392240, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
h:
	e = 0
	goto c
k:
	V = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if V <= 0 {
		goto e
	}
	goto l
b:
	return 0
m:
	n = -1
	K = 0
	aa = m.G0
	c = aa - 32
	m.G0 = c
	if f&n == n {
		goto w
	}
	if f == -1 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 513
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	o = 1
y:
	p = Fn21856(m, c, o, K)
	a = m.M
	if p <= 0 {
		h = p
		goto i
	}
	if f == -1 {
		goto z
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	r = base.B2i32(q&12289 != 0)
	if q&16896 != 0 {
		goto A
	}
	s = r
B:
	t = s
C:
	h = t
i:
	m.G0 = c + 32
	if h == -1 {
		goto D
	}
	u = 0
	if h&1 == u {
		e = u
		goto c
	}
	goto n
w:
	ab = Fn22204(m, K)
	a = m.M
	h = ab
	goto i
x:
	o = 0
	goto y
z:
	t = 0
	goto C
A:
	s = r | 4
	goto B
D:
	Fn21514(m, l0, 8489430, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	e = 10
	goto c
o:
	ae = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ae <= 0 {
		goto f
	}
	goto p
a:
	aq = Fn21797(m, l0, b+16, b+28)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if as&8 == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if I != 0 {
		goto E
	}
F:
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	Fn21517(m, l0, 8950512, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
j:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 399 < aw {
		goto G
	}
	J = 8
H:
	e = J
	goto c
r:
	G = 7
	goto t
u:
	ao = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if ao <= 0 {
		goto h
	}
	goto v
E:
	at = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if at <= 0 {
		goto j
	}
	goto F
G:
	J = 10
	goto H
}
func Fn21849(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, b, K, j, L, N, O, P, Q, k, l, e, R, S, T, n int32
	var o, c, p, U, d, h, q, i, r, V, s, t, W, X, u, Y int32
	var Z, aa, v, ab, ac, ad, w, ae, af, x, ag, y, z, f, ah, A int32
	var B, ai, aj, C, D, g, ak, E, F, al, am, G int32
	var H, I, an int64
	_, _ = ai, al
	J = m.G0
	b = J - 32
	m.G0 = b
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	j = K | 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(j)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+199)))
	N = L & 253
	*(*uint8)(unsafe.Add(a, uint32(l0)+199)) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 10 <= uint32(O) {
		goto d
	}
	k = j
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if l != 0 {
		goto f
	}
g:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	if o&512 != 0 {
		goto h
	}
	I = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	if I != 0 {
		goto i
	}
	if o&8 != 0 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ad&8 == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if w != 0 {
		goto j
	}
k:
	an = Fn21904(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if an == 0 {
		goto l
	}
	x = 8819642
m:
	Fn21517(m, l0, x, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+192))
	if z != 0 {
		goto n
	}
o:
	D = *(*int32)(unsafe.Add(a, uint32(y)+196))
	if D != 0 {
		goto p
	}
q:
	m.G0 = b + 32
	return 0
d:
	Fn21769(m, l0, 9)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
		k = Q
		goto e
	}
b:
	return 0
f:
	e = l
r:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+36))
	m.T0[S].(func(*base.Module, int32, int32, int32))(m, l0, e, int32(uint32(k)>>9)&1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n != 0 {
		e = n
		goto r
	}
	goto g
h:
	c = l0 + 212
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	s = V & 134217728
	H = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	if H != 0 {
		goto u
	}
	if s == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if u != 0 {
		goto v
	}
w:
	Fn21517(m, l0, 8938328, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto a
s:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = p
	i = U
	d = h
	q = i
x:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if r != 0 {
		h = r
		i = d
		d = h
		q = i
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto t
u:
	if s == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if t != 0 {
		goto y
	}
z:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	Fn21517(m, l0, 8541211, b+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto a
y:
	W = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if W <= 0 {
		goto a
	}
	goto z
v:
	Y = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if Y <= 0 {
		goto a
	}
	goto w
i:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aa&8 == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if v != 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	Fn21517(m, l0, 8541355, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto a
A:
	ab = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ab <= 0 {
		goto a
	}
	goto B
j:
	ae = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if ae <= 0 {
		goto a
	}
	goto k
l:
	x = 8771320
	goto m
n:
	f = z
C:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(ah)+40))
	if A != 14583 {
		goto D
	}
E:
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if C != 0 {
		f = C
		goto C
	}
	goto o
D:
	B = 0
	ai = m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, l0, 8, B, B)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto E
p:
	g = D
F:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(ak)+40))
	if E != 14583 {
		goto G
	}
c:
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if G != 0 {
		g = G
		goto F
	}
	goto q
G:
	F = 0
	al = m.T0[E].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, l0, 8, F, F)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn21996(m *base.Module, l0 int32) {
	a := m.M
	var b, j, k, l, n, o, p, e, g, h, q, r, s, f, i, t int32
	var u, c, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var d int64
	b = l0 + 780
	Fn21986(m, b, 46)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn21986(m, b, 3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn21986(m, b, 51)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn21986(m, b, 49)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn21986(m, b, 16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	e = 0
	g = p
	h = -1
c:
	q = *(*int32)(unsafe.Add(a, uint32(e+g)))
	r = *(*int32)(unsafe.Add(a, _consts[134]))
	m.T0[r].(func(*base.Module, int32))(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(f+e))) = 0
	i = h + 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[135]))))
	if uint32(i) < uint32(u) {
		e = e + 4
		g = f
		h = i
		goto c
	}
	c = l0 + 792
	if c != f {
		goto d
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	x = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 832
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 824
	y = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	z = *(*int32)(unsafe.Add(a, _consts[134]))
	m.T0[z].(func(*base.Module, int32))(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+844))
	C = *(*int32)(unsafe.Add(a, _consts[134]))
	m.T0[C].(func(*base.Module, int32))(m, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+844)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+848))
	F = *(*int32)(unsafe.Add(a, _consts[134]))
	m.T0[F].(func(*base.Module, int32))(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+848)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+852))
	I = *(*int32)(unsafe.Add(a, _consts[134]))
	m.T0[I].(func(*base.Module, int32))(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+852)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	L = *(*int32)(unsafe.Add(a, _consts[134]))
	m.T0[L].(func(*base.Module, int32))(m, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+856)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+860))
	P = *(*int32)(unsafe.Add(a, _consts[134]))
	m.T0[P].(func(*base.Module, int32))(m, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+860)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+864))
	S = *(*int32)(unsafe.Add(a, _consts[134]))
	m.T0[S].(func(*base.Module, int32))(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+864)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+868))
	V = *(*int32)(unsafe.Add(a, _consts[134]))
	m.T0[V].(func(*base.Module, int32))(m, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+868)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0)+872))
	Y = *(*int32)(unsafe.Add(a, _consts[134]))
	m.T0[Y].(func(*base.Module, int32))(m, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+872)) = 0
	Fn21529(m, l0+1932)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn21529(m, l0+1920)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	Fn21638(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	af = *(*int32)(unsafe.Add(a, _consts[134]))
	m.T0[af].(func(*base.Module, int32))(m, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+496)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+2020))
	Fn21936(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+2020)) = 0
		return
	}
a:
	return
d:
	v = *(*int32)(unsafe.Add(a, _consts[134]))
	m.T0[v].(func(*base.Module, int32))(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22039(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, h, k, o, r, u, x, A, D, G, J, N, Q, T, W, Z
	c = m.G0
	b = c - 256
	m.G0 = b
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = d
	e = Fn21683(m, l1, 3, 8421946, b+240)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = g
	h = Fn21683(m, l1+2, 3, 8421946, b+224)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = j
	k = Fn21683(m, l1+4, 3, 8421946, b+208)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = n
	o = Fn21683(m, l1+6, 3, 8421946, b+192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = q
	r = Fn21683(m, l1+8, 3, 8421946, b+176)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = t
	u = Fn21683(m, l1+10, 3, 8421946, b+160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = w
	x = Fn21683(m, l1+12, 3, 8421946, b+144)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	A = Fn21683(m, l1+14, 3, 8421946, b+128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	D = Fn21683(m, l1+16, 3, 8421946, b+112)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = Fn21683(m, l1+18, 3, 8421946, b+96)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	J = Fn21683(m, l1+20, 3, 8421946, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	N = Fn21683(m, l1+22, 3, 8421946, b - -64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	Q = Fn21683(m, l1+24, 3, 8421946, b+48)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	T = Fn21683(m, l1+26, 3, 8421946, b+32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	W = Fn21683(m, l1+28, 3, 8421946, b+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	Z = Fn21683(m, l1+30, 3, 8421946, b)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		m.G0 = b + 256
		return
	}
a:
	return
}
func Fn22300(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, y, b, n, z, A, o, p, B, C, D, E, k, F, G, g int32
	var H, f, I, q, r, J, s, K, L, t, N, O, u, h, P, v int32
	var e, Q, R, S, w, T, U, i, V, W, x, l, X, Y, Z, aa int32
	var ab, j, ac, c int32
	_, _, _ = z, B, Z
	d = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+788))
	switch n {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
	o = 1
	p = n - o
	*(*int32)(unsafe.Add(a, uint32(l0)+788)) = p
	if p != o {
		goto d
	}
	B = Fn22261(m, l0, l2, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn22242(m, l0, 8844093)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = d
b:
	m.G0 = b + 32
	return c
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+792))
	if uint32(E) < uint32(l2) {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	if k != 0 {
		goto h
	}
i:
	g = Fn22250(m, l0, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	if l2 != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+824)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+820)) = g
	f = g
l:
	Fn22254(m, l0, f, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if l2 == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	r = 768
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if J&32 != 0 {
		goto m
	}
	s = base.B2i32(q&2048 == 0)
n:
	if s == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	L = Fn13342(m, K, f, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = L
f:
	t = 0
	N = Fn22261(m, l0, t, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		c = d
		goto b
	}
	u = 8877797
	if l2 == 0 {
		j = u
		goto c
	}
	h = 0
o:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h+f))))
	if P == 0 {
		e = h
		goto p
	}
	v = h + 1
	if l2 != v {
		h = v
		goto o
	}
	e = l2
p:
	if uint32(e-80) < 4294967217 {
		j = u
		goto c
	}
	if uint32(l2) < uint32(e+3) {
		goto q
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e+f)+1)))
	if R != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -1
	w = e + 2
	T = Fn22288(m, l0, l2, w, b+28)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 1 {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	j = W
c:
	Fn22242(m, l0, j)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	c = d
	goto b
g:
	z = Fn22261(m, l0, l2, 0)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		c = d
		goto b
	}
a:
	return 0
e:
	Z = Fn22261(m, l0, l2, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn22242(m, l0, 8397351)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = d
	goto b
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+824))
	if uint32(l2) <= uint32(F) {
		f = k
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+820)) = 0
	Fn22247(m, l0, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto i
j:
	base.MemoryFill(m, g, int32(0), l2)
	goto k
m:
	s = base.B2i32(q&r != r)
	goto n
q:
	Fn22242(m, l0, 8910231)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = d
	goto b
r:
	Fn22242(m, l0, 8812315)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = d
	goto b
t:
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(i+x+w))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i + e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	X = Fn22305(m, l0, l1, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		j = 8397351
		goto c
	}
	c = 3
	goto b
s:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	if i != 0 {
		goto t
	}
	Fn22242(m, l0, 8495963)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = d
	goto b
}
func Fn22873(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, q, r, s, t, u, b, v, w, e, x, f, y, g, z int32
	var h, A, i, B, C, D, E, F, c, G, H, I, d, J, K, L int32
	var N, O, P, j, Q, R, k, S, T, U, V, W, l, X, n, Y int32
	var Z int32
	var aa, ab, ac int64
	var ad float64
	_, _ = r, t
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = 0
	q = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23884776
	r = Fn25592(m, l0+160)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn25592(m, l0+196)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if l0 != l1 {
		goto c
	}
d:
	Z = m.G0
	m.G0 = Z + 32
	return l0
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	b = 4
	base.MemoryCopy(m, l0+b, l1+b, int32(96))
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+108)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = ac
	ad = *(*float64)(unsafe.Add(a, uint32(l1)+128))
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = ad
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	e = v&-2 | w&1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(e)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	f = e&-5 | x&b
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(f)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	g = f&-3 | y&2
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(g)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	h = g&-9 | z&8
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(h)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	i = h&-17 | A&16
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(i)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	C = i&31 | B&224
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(C)
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+141)))
	F = D&65528 | E&7
	*(*uint16)(unsafe.Add(a, uint32(l0)+141)) = uint16(F)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	if d != 0 {
		goto g
	}
h:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+141)))
	j = O&-121 | P&120
	*(*uint16)(unsafe.Add(a, uint32(l0)+141)) = uint16(j)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+143)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+143)) = uint8(Q)
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+141)))
	k = R&1920 | j&-1921
	*(*uint16)(unsafe.Add(a, uint32(l0)+141)) = uint16(k)
	S = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = S
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+141)))
	U = T&30720 | k&34815
	*(*uint16)(unsafe.Add(a, uint32(l0)+141)) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+124)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(W)
	l = 160
	Fn25597(m, l0+l, l1+l)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = 196
	Fn25597(m, l0+n, l1+n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
e:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	m.T0[H].(func(*base.Module, int32))(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto f
g:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+48))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = L
	goto h
}
func Fn23366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
	a := m.M
	var k, Q, l, n, o, R, p, q, r, s, t, S, u, v, w, T int64
	var x, c int64
	var U, b, V, y, z, A, d, B, C, D, e, E, f, g, F, G int32
	var H, I, W, X, Y, Z, aa, J, K, ab, ac, ad, ae, af, L, ag int32
	var h, i, N, O, j, ah, ai, P int32
	k = 0
	U = m.G0
	b = U - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	V = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < V {
		c = k
		goto a
	}
	if uint32(l2-235) <= 4294966826 {
		goto g
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 <= d {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b+12))) = C
	if 1^base.B2i32(C < B) == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	c = 0
a:
	m.G0 = b + 16
	return c
g:
	y = base.I32_div_s(l2, int32(235))
	z = y * 19
	A = l1 + z
	*(*int32)(unsafe.Add(a, uint32(b+12))) = A
	if base.B2i32(z < 0)^base.B2i32(A < l1) == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2 - y*235
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	c = k
	goto a
d:
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = Fn23361(m, W, l4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	s = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < Z {
		c = s
		goto a
	}
	t = base.I64_extend_i32_s(X)
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aa != 0 {
		goto k
	}
	x = t
l:
	c = x + 347997
	goto a
m:
	f = d
n:
	R = int64(*(*int32)(unsafe.Add(a, uint32(b)+12)))
	p = 12
	q = base.I64_rem_s(R*p+17, int64(19))
	if q < 0 {
		goto o
	}
	r = p
p:
	if q < r {
		goto q
	}
	g = -13
r:
	F = f + g
	*(*int32)(unsafe.Add(a, uint32(b+8))) = F
	if base.B2i32(g < 0)^base.B2i32(F < f) != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = G + 1
	*(*int32)(unsafe.Add(a, uint32(b+12))) = H
	if 0^base.B2i32(H < G) != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 13 <= I {
		f = I
		goto n
	}
	goto d
h:
	if uint32(d) < 13 {
		goto d
	}
	goto m
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = int64(*(*int32)(unsafe.Add(a, uint32(b)+12)))
	l = 12
	n = base.I64_rem_s(Q*l+17, int64(19))
	if n < 0 {
		goto s
	}
	o = l
t:
	if n < o {
		goto u
	}
	e = 13
v:
	E = D + e
	*(*int32)(unsafe.Add(a, uint32(b+8))) = E
	if base.B2i32(e < 0)^base.B2i32(E < D) == 0 {
		goto c
	}
	goto j
s:
	o = -7
	goto t
u:
	e = 12
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	c = 0
	goto a
e:
	goto w
o:
	r = -7
	goto p
q:
	g = -12
	goto r
b:
	return 0
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l4)))
	if K < ab {
		j = K
		goto f
	}
	ac = Fn23361(m, J+1, l4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = Fn23361(m, J, l4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	L = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l4)))
	if L < ag {
		j = L
		goto f
	}
	h = ac - ae
	if 380 < h {
		goto x
	}
	i = h
y:
	if i == 355 {
		goto z
	}
	N = 1
A:
	if i != 353 {
		goto B
	}
	O = 0
C:
	j = O
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ah {
		c = s
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = int64(*(*int32)(unsafe.Add(a, uint32(b)+12)))
	u = 12
	v = base.I64_rem_s(S*u+17, int64(19))
	if v < 0 {
		goto D
	}
	w = u
E:
	if v < w {
		goto F
	}
	P = 23899568
G:
	T = int64(*(*int16)(unsafe.Add(a, uint32(ai*6+P+j<<1))))
	x = T + t
	goto l
x:
	i = h - 30
	goto y
z:
	N = 2
	goto A
B:
	O = N
	goto C
D:
	w = -7
	goto E
F:
	P = 23899664
	goto G
}
func Fn23692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, c, aX, aY, aZ, a0, h, ad, a1, ae, i, af, F, a2, a3, v int32
	var a4, ag, G, a5, a6, j, w, ah, H, ai, a7, aj, a8, a9, ak, al int32
	var am, ba, bb, d, bc, an, bd, be, bf, bg, k, ao, bh, ap, l, aq int32
	var I, bi, bj, x, bk, ar, J, bl, bm, n, y, as, K, at, bn, au int32
	var bo, bp, av, aw, ax, z, ay, bq, br, az, L, bs, aA, bt, bu, bv int32
	var bw, aB, bx, by, N, O, aC, P, aD, Q, bz, aE, R, o, aF, bA int32
	var A, aG, aH, aI, g, p, e, S, bB, aJ, q, aK, T, bC, bD, B int32
	var bE, U, bF, bG, r, C, aL, V, aM, bH, aN, bI, bJ, aO, W, aP int32
	var bK, aQ, bL, X, bM, bN, s, f, Y, bO, aR, t, aS, Z, bP, bQ int32
	var D, bR, aa, bS, bT, u, E, aT, ab, aU, bU, aV, bV, bW, aW, ac int32
	b = m.G0
	c = b + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l1
	aX = *(*int32)(unsafe.Add(a, uint32(l2)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+44))
	m.T0[aY].(func(*base.Module, int32, int32, int32))(m, b+-28, l2, l4)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < a0 {
		goto a
	}
	h = b + -28
	ad = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if a1 <= ad {
		al = ad
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if ae != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ag = 0
	G = *(*int32)(unsafe.Add(a, uint32(a4+ag)))
	if ag <= G {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = v
	w = a6 + G&2147483647
d:
	*(*int32)(unsafe.Add(a, uint32(b+-4))) = w
	ah = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ah != 0 {
		goto p
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+0)))
	ak = a9
q:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = ak
	al = 1
m:
	if al == 0 {
		goto a
	}
	am = 0
r:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bb = Fn28022(m, ba)
	a = m.M
	d = base.I32_extend8_s(bb - 1)
	if 19 < d {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(bc+d+676))))
	bd = *(*int32)(unsafe.Add(a, uint32(l2)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+44))
	m.T0[be].(func(*base.Module, int32, int32, int32))(m, b+-52, l2, l4)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bg {
		goto a
	}
	k = b + -52
	ao = 0
	bh = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bh <= ao {
		aw = ao
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if ap != 0 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ar = 0
	J = *(*int32)(unsafe.Add(a, uint32(bk+ar)))
	if ar <= J {
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, uint32(x)+12))
	n = x
	y = bm + J&2147483647
e:
	*(*int32)(unsafe.Add(a, uint32(b+-4))) = y
	as = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if as != 0 {
		goto v
	}
	bo = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+0)))
	av = bp
w:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = av
	aw = 1
s:
	if aw != 0 {
		goto x
	}
	aP = an
y:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = bK + d + 676
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if bL != 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(aP)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bM = int32(*(*int8)(unsafe.Add(a, uint32(X)+697)))
	if bM < d {
		goto z
	}
A:
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(X)+698)) = uint8(bN)
h:
	s = b + -28
	f = am + 1
	Y = 0
	if f < Y {
		ac = Y
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if bO <= f {
		ac = Y
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if aR != 0 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bR+f<<2)))
	if 0 <= aa {
		goto C
	}
	bT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	u = D
	E = bT + aa&2147483647
f:
	*(*int32)(unsafe.Add(a, uint32(b+-4))) = E
	aT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aT != 0 {
		goto D
	}
	bV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+f<<2)))
	aW = bW
E:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aW
	ac = 1
i:
	if ac != 0 {
		am = f
		goto r
	}
a:
	m.G0 = c - -64
	return
c:
	return
n:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	af = *(*int32)(unsafe.Add(a, uint32(i)+20))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(ae+0))))
	if !(F < af) {
		a3 = *(*int32)(unsafe.Add(a, uint32(i)+12))
		j = i
		w = a3 + F - af
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = i
	w = a2 + F
	goto d
o:
	a5 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j = v
	w = a5 + G
	goto d
p:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(ah+0))))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if ai <= H {
		goto F
	}
	aj = H
G:
	ak = aj | 1610612736
	goto q
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	aj = a7 + (H - ai)
	goto G
t:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+20))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(ap+0))))
	if !(I < aq) {
		bj = *(*int32)(unsafe.Add(a, uint32(l)+12))
		n = l
		y = bj + I - aq
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = l
	y = bi + I
	goto e
u:
	bl = *(*int32)(unsafe.Add(a, uint32(x)+4))
	n = x
	y = bl + J
	goto e
v:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(as+0))))
	at = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if at <= K {
		goto H
	}
	au = K
I:
	av = au | 1610612736
	goto w
H:
	bn = *(*int32)(unsafe.Add(a, uint32(n)+28))
	au = bn + (K - at)
	goto I
x:
	ax = d ^ -1
	z = an
	ay = 0
J:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	br = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < br {
		L = 5
		goto j
	}
	az = Fn24730(m, bq)
	a = m.M
	if 0 <= az {
		L = az
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	L = 5
j:
	bs = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bs {
		goto a
	}
	aA = (L + d<<3) << 2
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aA+bt+4)))
	if bu != 0 {
		g = z
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l2)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	aB = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+-56, l4)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < by {
		goto a
	}
	N = aB
	O = 23911416
K:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if P == 0 {
		goto L
	}
	aD = 2
	if aC == P {
		N = N + aD
		O = O + aD
		goto K
	}
L:
	if P-aC == 0 {
		goto M
	}
	Q = aB
N:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bz+aA+4))) = Q
	if z&255 != 0 {
		g = z
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aE <= 0 {
		goto O
	}
	R = Q
	o = 0
	aF = aE
P:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if bA == 48 {
		goto Q
	}
	if o <= 0 {
		A = o
		goto k
	}
	g = o + ax
b:
	p = b + -52
	e = ay + 1
	S = 0
	if e < S {
		W = S
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bB <= e {
		W = S
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if aJ != 0 {
		goto R
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	U = *(*int32)(unsafe.Add(a, uint32(bE+e<<2)))
	if 0 <= U {
		goto S
	}
	bG = *(*int32)(unsafe.Add(a, uint32(B)+12))
	r = B
	C = bG + U&2147483647
g:
	*(*int32)(unsafe.Add(a, uint32(b+-4))) = C
	aL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aL != 0 {
		goto T
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+e<<2)))
	aO = bJ
U:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aO
	W = 1
l:
	if W != 0 {
		z = g
		ay = e
		goto J
	}
	aP = g
	goto y
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	Q = 23911646
	goto N
O:
	g = 0
	goto b
V:
	aH = 0
	if aH < A {
		goto W
	}
	aI = aH
X:
	g = aI
	goto b
k:
	aG = aF - 1
	if aG != 0 {
		R = R + 2
		o = A
		aF = aG
		goto P
	}
	goto V
Q:
	A = o + 1
	goto k
W:
	aI = A + ax
	goto X
R:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+20))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(aJ+e<<1))))
	if !(T < aK) {
		bD = *(*int32)(unsafe.Add(a, uint32(q)+12))
		r = q
		C = bD + T - aK
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = q
	C = bC + T
	goto g
S:
	bF = *(*int32)(unsafe.Add(a, uint32(B)+4))
	r = B
	C = bF + U
	goto g
T:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(aL+e<<1))))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if aM <= V {
		goto Y
	}
	aN = V
Z:
	aO = aN | 1610612736
	goto U
Y:
	bH = *(*int32)(unsafe.Add(a, uint32(r)+28))
	aN = bH + (V - aM)
	goto Z
z:
	*(*uint8)(unsafe.Add(a, uint32(X)+697)) = uint8(d)
	goto A
B:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(t)+20))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(aR+f<<1))))
	if !(Z < aS) {
		bQ = *(*int32)(unsafe.Add(a, uint32(t)+12))
		u = t
		E = bQ + Z - aS
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = t
	E = bP + Z
	goto f
C:
	bS = *(*int32)(unsafe.Add(a, uint32(D)+4))
	u = D
	E = bS + aa
	goto f
D:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aT+f<<1))))
	aU = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if aU <= ab {
		goto aa
	}
	aV = ab
ab:
	aW = aV | 1610612736
	goto E
aa:
	bU = *(*int32)(unsafe.Add(a, uint32(u)+28))
	aV = bU + (ab - aU)
	goto ab
}
func Fn23720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, b, D, E, j, k, l, n, c, F, G, H, o, d, p, I int32
	var J, K, L, N, O, g, q, P, h, r, Q, s, t, R, S, T int32
	var U, e, u, V, W, X, Y, Z, v, w, aa, ab, ac, ad, ae, af int32
	var i, ag, x, ah, f, y, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, z, A, at, au, av, aw, ax, ay, az, aA int32
	var B int64
	_, _, _, _, _, _, _ = L, T, Y, aa, al, an, av
	C = m.G0
	b = C - 112
	m.G0 = b
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	switch D {
	case 0:
		l = 9357320
		goto b
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = Fn26851(m, 8473587, n, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < G {
		goto j
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 65
	d = b + 48
	p = 8507219
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	I = Fn28022(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = I
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = Fn25464(m, b+56, J, K, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch O {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
m:
	e = b + 24
	u = 9214099
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	V = Fn28022(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = V
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = Fn25464(m, b+56, W, X, l4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	v = base.I32_wrap_i64(B)
	w = base.I32_wrap_i64(int64(uint64(B) >> 32))
	aa = Fn25464(m, b+56, v, w, l4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = Fn26852(m, c, ad, b+16, b+20)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if i <= 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ag == 1 {
		goto d
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	ah = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(x)
	f = b + 8
	y = 9214089
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	ai = Fn28022(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	al = Fn25464(m, b+56, aj, ak, l4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn25464(m, b+56, v, w, l4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aq = Fn26852(m, c, ap, b+16, l4)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l4)))
	z = as
	A = aq
n:
	if 0 < z {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	av = Fn26701(m, l0, A, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
p:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if ax == 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn25474(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
e:
	if c != 0 {
		goto q
	}
f:
	m.G0 = b + 112
	return
b:
	n = l
	goto c
h:
	l = l2 + 19
	goto b
i:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	j = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if j != 0 {
		goto r
	}
	k = 9357320
s:
	n = k
	goto c
r:
	k = j
	goto s
a:
	return
j:
	H = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	goto e
g:
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	T = Fn25464(m, b+56, R, S, l4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto m
l:
	h = b + 32
	r = 8448813
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	Q = Fn28022(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Q
	s = b + 36
	t = h
	goto g
k:
	g = b + 40
	q = 8423087
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	P = Fn28022(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = P
	s = b + 44
	t = g
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = i
	z = i
	A = ae
	goto n
o:
	at = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	goto p
q:
	Fn26834(m, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn23777(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, H, b, I, J, K, L, N, O, s, t, P, Q, R, S, e int32
	var u, T, U, f, V, v, W, X, o, Y, Z, aa, ab, ac, w, g int32
	var x, ad, ae, h, af, y, ag, ah, p, ai, aj, ak, al, am, z, i int32
	var A, an, ao, j, ap, B, aq, ar, q, as, at, au, av, aw, C, k int32
	var D, ax, ay, l, az, E, aA, aB, r, aC, n, aD, aE, aF, aG, F int32
	var G, c int32
	d = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b+20))) = d
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+28))
	m.T0[J].(func(*base.Module, int32, int32))(m, l0, b+20)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+28))
	m.T0[N].(func(*base.Module, int32, int32))(m, l1, b+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s|t == 0 {
		goto d
	}
	if s == 0 {
		c = d
		goto b
	}
	if t == 0 {
		c = d
		goto b
	}
	e = 0
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+8))
	f = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, u, 0, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	o = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, v, 0, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if f != o {
		goto f
	}
g:
	w = e + 1
	if w != 8 {
		e = w
		goto e
	}
	g = 0
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	h = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, x, 1, g)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	p = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, y, 1, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if h != p {
		goto i
	}
j:
	z = g + 1
	if z != 8 {
		g = z
		goto h
	}
	i = 0
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	an = *(*int32)(unsafe.Add(a, uint32(A)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+8))
	j = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, A, 2, i)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	q = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, B, 2, i)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if j != q {
		goto l
	}
m:
	C = i + 1
	if C != 8 {
		i = C
		goto k
	}
	k = 0
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	l = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, D, 3, k)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(E)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	r = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, E, 3, k)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if l != r {
		goto o
	}
c:
	F = 1
	G = k + F
	if G != 8 {
		k = G
		goto n
	}
	c = F
b:
	m.G0 = b + 32
	return c
a:
	return 0
d:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+32))
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = R
	goto b
f:
	if f == 0 {
		c = d
		goto b
	}
	if o == 0 {
		c = d
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	ab = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, f, o)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		c = d
		goto b
	}
	goto g
i:
	if h == 0 {
		c = d
		goto b
	}
	if p == 0 {
		c = d
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	al = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, h, p)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		c = d
		goto b
	}
	goto j
l:
	if j == 0 {
		c = d
		goto b
	}
	if q == 0 {
		c = d
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+32))
	av = m.T0[au].(func(*base.Module, int32, int32) int32)(m, j, q)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		c = d
		goto b
	}
	goto m
o:
	n = 0
	if l == n {
		c = n
		goto b
	}
	if r == 0 {
		c = n
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+32))
	aF = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, l, r)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		c = n
		goto b
	}
	goto c
	goto c
}
func Fn24401(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, S, r, s, T, u, v, w, x, t, G, H, U, I, V, j int32
	var y, W, z, J, l, A, X, B, C, k, c, Y, D, b, K, d int32
	var Z, g, aa, L, ab, n, N, ac, o, E, ad, O, P, e, f, ae int32
	var F, af, Q, R, h, i, p int32
	_, _ = ad, af
	q = -1
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < S {
		p = q
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(s)+4)))
	if u < 0 {
		goto f
	}
	v = u >> 5
g:
	if v <= r {
		k = s
		c = r
		goto d
	}
	w = s
	x = r << 1
	t = r
	G = v
	H = u
h:
	if uint32(t) < uint32(G) {
		goto i
	}
	j = 65535
j:
	y = 0
	if j < y {
		z = y
		goto e
	}
	if uint32(j) <= 255 {
		goto k
	}
	if 27 < uint32(j-8206) {
		z = y
		goto e
	}
	z = base.B2i32(uint32(j-8232) < 4294967272)
e:
	J = z
l:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if J == 0 {
		k = l
		c = t
		goto d
	}
	A = t + 1
	X = *(*int32)(unsafe.Add(a, uint32(l)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if B < 0 {
		goto m
	}
	C = B >> 5
n:
	if A < C {
		w = l
		x = x + 2
		t = A
		G = C
		H = B
		goto h
	}
	k = l
	c = A
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	Y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if D < 0 {
		goto o
	}
	b = D >> 5
p:
	if b <= c {
		p = q
		goto c
	}
	if uint32(b) <= uint32(c) {
		p = q
		goto c
	}
	K = 1
	d = c + K
	Z = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if D&2 != 0 {
		goto q
	}
	g = Z
r:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(g+c<<1))))
	switch aa - 44 {
	case 0:
		goto s
	default:
		p = q
	case 15:
		h = d
		i = K
		goto a
	case 16:
		goto t
	case 17:
		goto u
	}
c:
	return p
f:
	v = T
	goto g
i:
	U = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if H&2 != 0 {
		goto v
	}
	I = U
w:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(I+x))))
	j = V
	goto j
v:
	I = w + 6
	goto w
k:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[136]))))
	J = int32(uint32(W)>>2) & 1
	goto l
m:
	C = X
	goto n
o:
	b = Y
	goto p
a:
	p = (h-c)<<8 | i
	goto c
u:
	if base.B2i32(b <= d)|base.B2i32(uint32(b) <= uint32(d)) != 0 {
		h = d
		i = 15
		goto a
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(g+d<<1))))
	af = base.B2i32(F == 42)
	if F == 42 {
		goto x
	}
	Q = d
y:
	if F == 42 {
		goto z
	}
	R = 15
A:
	h = Q
	i = R
	goto a
s:
	h = d
	i = 2
	goto a
t:
	L = 0
	if base.B2i32(b <= d)|base.B2i32(uint32(b) <= uint32(d)) != 0 {
		e = d
		f = L
		goto b
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(g+d<<1))))
	if ab != 60 {
		e = d
		f = L
		goto b
	}
	n = c + 2
	if base.B2i32(b <= n)|base.B2i32(uint32(b) <= uint32(n)) != 0 {
		goto B
	}
	N = 1
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(g+n<<(uint(N)%32)))))
	if ac != 60 {
		e = n
		f = N
		goto b
	}
	o = c + 3
	if base.B2i32(b <= o)|base.B2i32(uint32(b) <= uint32(o)) != 0 {
		e = o
		f = 2
		goto b
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(g+o<<1))))
	ad = base.B2i32(E == 60)
	if E == 60 {
		goto C
	}
	O = o
D:
	if E == 60 {
		goto E
	}
	P = 2
F:
	e = O
	f = P
b:
	if base.B2i32(b <= e)|base.B2i32(uint32(b) <= uint32(e)) != 0 {
		h = e
		i = f
		goto a
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(g+e<<1))))
	if ae != 42 {
		h = e
		i = f
		goto a
	}
	h = e + 1
	i = f | 16
	goto a
q:
	g = k + 6
	goto r
B:
	e = n
	f = 1
	goto b
C:
	O = c + 4
	goto D
E:
	P = 3
	goto F
x:
	Q = c + 2
	goto y
z:
	R = 31
	goto A
}
func Fn24584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, v, b, w, f, l, x, g, e, h, y, n, o, p, q, r int32
	var z, A, B, C, D, i, j, s, E, F, G, H, I, J, K, L int32
	var N, O, P, d int32
	var Q, R, S, T, k, t, u int64
	_, _ = C, K
	c = 0
	v = m.G0
	b = v - 480
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c < w {
		d = c
		goto b
	}
	if l1 != 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	d = c
b:
	m.G0 = b + 480
	return d
c:
	if l2 < 0 {
		goto d
	}
	g = l2
e:
	if g == 0 {
		goto f
	}
	e = 1
	h = l1 + g<<(uint(e)%32)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(y)+16))
	o = int32(uint32(n)>>(uint(e)%32)) & e
	if n&e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = l1
	*(*uint8)(unsafe.Add(a, uint32(b)+372)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 0
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = 23944864
	s = 40
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + s
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 24309316
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+472)) = uint8(F)
	G = *(*int32)(unsafe.Add(a, uint32(j)+24))
	H = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+412)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = G
	S = Fn24266(m, b, l3)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	T = Fn24266(m, b, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn25123(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = S
	t = T
h:
	u = 4311744768
	if base.B2i32(t == u)&base.B2i32(k != u) == 0 {
		goto i
	}
	Fn24585(m, l0, base.I32_wrap_i64(int64(uint64(k)>>32)), l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int32)(unsafe.Add(a, uint32(O)+20))
	d = P
	goto b
d:
	f = 0
j:
	l = f + 2
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l1+f))))
	if x != 0 {
		f = l
		goto j
	}
	g = (l - 2) >> 1
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	d = c
	goto b
g:
	*(*uint8)(unsafe.Add(a, uint32(b)+372)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 0
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = 23944792
	r = 40
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + r
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	Q = Fn24266(m, b, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	R = Fn24266(m, b, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn24238(m, b)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		k = Q
		t = R
		goto h
	}
a:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 21
	d = c
	goto b
}
func Fn25755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var J, c, K, L, j, N, O, P, Q, R, d, S, T, b, U, V int32
	var W, X, h, Y, q, Z, r, s, k, t, u, aa, l, v, w, ab int32
	var x, ac, y, ad, i, ae, e, f, z, A, af, ag, ah, ai, B, aj int32
	var n, ak, al, C, D, am, an, E, ao, F, ap, aq, ar, as, G, H int32
	var o, p, at, I, au, av, g int32
	J = m.G0
	c = J - 16
	m.G0 = c
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(l2) < uint32(K) {
		e = l1
		f = l2
		goto d
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(L) <= uint32(l2) {
		goto e
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(R) <= uint32(l2) {
		e = l1
		f = l2
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	b = l1 + int32(uint32(l2)>>3) - T
	if uint32(b) <= 65535 {
		goto f
	}
	if uint32(b) <= 1114111 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = ad - 1
c:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(S+i<<1))))
	e = b
	f = ae
d:
	z = f & 65535
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(z) < uint32(A) {
		goto h
	}
	if z != A {
		goto i
	}
j:
	n = e - 44032
	ak = base.I32_div_s(n, int32(588))
	al = ak + 4352
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(al)
	C = 28
	D = base.I32_div_s(n, C)
	am = base.I32_rem_s(D, int32(21))
	an = am + 4449
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(an)
	E = n - D*C
	if E != 0 {
		goto k
	}
	F = c + 14
l:
	ap = Fn25743(m, l3, c+10, F, l4)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	g = ap
b:
	m.G0 = c + 16
	return g
e:
	if 64511 < uint32(l2) {
		goto m
	}
	j = 0
n:
	if l1 <= 65535 {
		goto o
	}
	P = Fn25740(m, l3, l1, j&255, l4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = P
	goto b
m:
	j = int32(uint32(l2) >> 1)
	goto n
o:
	N = Fn25742(m, l3, l1&65535, j&255, l4)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		g = N
		goto b
	}
a:
	return 0
f:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U+int32(uint32(b)>>5)&134217726))))
	i = V + b&63
	goto c
g:
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if W <= b {
		goto p
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+22)))
	if Y != 0 {
		goto q
	}
	q = 2040
r:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(h+b>>14<<1+q))))
	r = int32(*(*int16)(unsafe.Add(a, uint32(h+int32(uint32(b)>>8)&62+Z<<1))))
	s = r & 65535
	k = int32(uint32(b) >> 4)
	t = k & 31
	if 0 <= r {
		goto s
	}
	l = 1
	v = 2
	w = h + s&32767<<(uint(l)%32) + k&24<<(uint(l)%32) + int32(uint32(t)>>(uint(v)%32))&6
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	x = k & 7 << (uint(l) % 32)
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(w+x)+2)))
	y = ab<<(uint(x+v)%32)&196608 | ac
t:
	i = y + b&15
	goto c
p:
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = X - 2
	goto c
q:
	q = 128
	goto r
s:
	u = 1
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(h+t<<(uint(u)%32)+s<<(uint(u)%32)))))
	y = aa
	goto t
h:
	if e <= 65535 {
		goto u
	}
	ah = Fn25740(m, l3, e, 0, l4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = ah
	goto b
u:
	af = Fn25742(m, l3, e&65535, 0, l4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	g = af
	goto b
v:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(B) < uint32(G) {
		goto w
	}
	H = as + (f - G)
x:
	o = ar + H&65534
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if p&128 != 0 {
		goto y
	}
	I = 0
z:
	au = Fn25741(m, l3, o+2, p&31, 1, I&255, int32(uint32(p)>>8), l4)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	g = au
	goto b
i:
	B = f & 65535
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if B != aj|1 {
		goto v
	}
	goto j
k:
	ao = E + 4519
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(ao)
	F = c + 16
	goto l
w:
	H = f
	goto x
y:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(o-1))))
	I = at
	goto z
}
func Fn25768(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, i, f, u, O, P, v, Q, h, w, x, g, R, S, j, T int32
	var y, U, z, A, o, B, C, V, p, D, E, W, F, X, G, Y int32
	var q, Z, k, l, c, n, aa, ab, b, ac, H, I, ad, J, ae, af int32
	var ag, ah, ai, aj, K, r, ak, L, N, s, al, t, e int32
	if uint32(l2) <= uint32(l1) {
		e = l1
		goto a
	}
	d = l1
c:
	i = d + 2
	f = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if f&63488 != 55296 {
		goto g
	}
	v = 0
	if base.B2i32(f&1024 == v)&base.B2i32(l2 != i) == v {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if w&64512 != 56320 {
		q = h
		goto d
	}
	x = d + 4
	g = f<<10 + w - 56613888
	R = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if R <= g {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+22)))
	if T != 0 {
		goto j
	}
	y = 2040
k:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(j+g>>14<<1+y))))
	z = int32(*(*int16)(unsafe.Add(a, uint32(j+int32(uint32(g)>>8)&62+U<<1))))
	A = z & 65535
	o = int32(uint32(g) >> 4)
	B = o & 31
	if 0 <= z {
		goto l
	}
	p = 1
	D = 2
	E = j + A&32767<<(uint(p)%32) + o&24<<(uint(p)%32) + int32(uint32(B)>>(uint(D)%32))&6
	W = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	F = o & 7 << (uint(p) % 32)
	X = int32(*(*uint16)(unsafe.Add(a, uint32(E+F)+2)))
	G = W<<(uint(F+D)%32)&196608 | X
m:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = g
	l = Y
	c = x
	n = G + g&15
b:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if uint32(k) < uint32(aa) {
		e = d
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b = int32(*(*uint16)(unsafe.Add(a, uint32(ab+n<<1))))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if uint32(b) < uint32(ac) {
		e = d
		goto a
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	I = base.B2i32(uint32(H) <= uint32(b))
	if I == 0 {
		goto n
	}
	if uint32(b) < 64513 {
		e = d
		goto a
	}
	if b == 65024 {
		e = d
		goto a
	}
o:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(b) <= uint32(ag) {
		goto p
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if ah|1 == b {
		goto q
	}
	if I == 0 {
		goto r
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(aj) <= uint32(b) {
		t = base.B2i32(b == 65024) | base.B2i32(uint32(b) < 64513)
		goto e
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(K) <= uint32(b) {
		r = K
		goto f
	}
	t = base.B2i32(uint32(b&6) < 3)
e:
	if t != 0 {
		goto s
	}
	if uint32(c) < uint32(l2) {
		d = c
		goto c
	}
	e = c
a:
	return e
t:
	e = c
	goto a
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O+int32(uint32(f)>>5)&2046))))
	k = f
	l = u
	c = i
	n = P + f&63
	goto b
d:
	Z = *(*int32)(unsafe.Add(a, uint32(q)+12))
	k = f
	l = q
	c = i
	n = Z - 1
	goto b
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	q = Q
	goto d
i:
	S = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = g
	l = h
	c = x
	n = S - 2
	goto b
j:
	y = 128
	goto k
l:
	C = 1
	V = int32(*(*uint16)(unsafe.Add(a, uint32(j+B<<(uint(C)%32)+A<<(uint(C)%32)))))
	G = V
	goto m
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	J = ad + b&65534
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ae&128 == 0 {
		e = d
		goto a
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(J-2))))
	if 256 <= uint32(af) {
		goto o
	}
	e = d
	goto a
p:
	return c
q:
	return c
u:
	if uint32(c) < uint32(l2) {
		d = c
		goto c
	}
	goto t
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(b) < uint32(r&65535) {
		goto v
	}
	L = b + H - r
w:
	N = ak + L&65534
	s = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if 511 < uint32(s) {
		goto u
	}
	if uint32(s) < 256 {
		goto x
	}
	if s&128 == 0 {
		goto y
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(N-2))))
	t = base.B2i32(uint32(al) < 256)
	goto e
r:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	r = ai
	goto f
v:
	L = b
	goto w
x:
	return c
y:
	return c
s:
	return c
}
func Fn25778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, f, q, r, g, j, s, t, k, u, v, w, x, y int32
	var z, h, A, B, C, i, l, I, D, E, n, J, o, F, G, p int32
	var K, H, a int32
	c = 0
	if l0 < c {
		a = c
		goto a
	}
	if uint32(l0) < 76 {
		d = 3
		e = 0
		goto b
	}
	if uint32(l0) < 4096 {
		a = c
		goto a
	}
	if uint32(l0) < 4123 {
		goto d
	}
	if uint32(l0) < 8192 {
		a = c
		goto a
	}
	if l0 == 8192 {
		goto e
	}
	if uint32(l0) < 12288 {
		a = c
		goto a
	}
	if l0 == 12288 {
		goto f
	}
	if uint32(l0) < 16384 {
		a = c
		goto a
	}
	if uint32(l0) < 16398 {
		goto g
	}
	if l0&2147483646 != 28672 {
		a = c
		goto a
	}
	d = 251
	e = -28672
b:
	f = *(*int32)(unsafe.Add(b, uint32((e+l0)<<3+d<<2)+uint32(_consts[137])))
	if f == 0 {
		goto h
	}
	q = 2
	r = f + q
	g = *(*int32)(unsafe.Add(b, uint32(f<<(uint(q)%32))+uint32(_consts[137])))
	if g <= 15 {
		goto i
	}
	z = r
	h = f<<2 + 23991416
j:
	A = *(*int32)(unsafe.Add(b, uint32(h)))
	if l1 < A {
		goto k
	}
	if l1 == A {
		goto l
	}
	B = z + 1
	if B < f+g-14 {
		z = B
		h = h + 4
		goto j
	}
	return 0
a:
	return a
d:
	d = 157
	e = -4096
	goto b
e:
	d = 213
	e = -8192
	goto b
f:
	d = 217
	e = -12288
	goto b
g:
	d = 221
	e = -16384
	goto b
h:
	return 0
c:
	i = 0
	l = *(*int32)(unsafe.Add(b, uint32(C)))
	if l == i {
		a = i
		goto a
	}
	if l2 < 0 {
		a = i
		goto a
	}
	I = int32(*(*int8)(unsafe.Add(b, uint32(l)+uint32(_consts[138]))))
	if I <= l2 {
		a = i
		goto a
	}
	D = l + 24013761
	if l2 != 0 {
		goto m
	}
	p = D
n:
	K = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if K != 0 {
		goto o
	}
	H = 0
p:
	a = H
	goto a
i:
	if g <= 0 {
		goto q
	}
	j = r
	s = g + 1
r:
	t = j << 2
	k = *(*int32)(unsafe.Add(b, uint32(t)+uint32(_consts[139])))
	if l1 < k {
		goto s
	}
	u = 2
	v = j + u
	w = *(*int32)(unsafe.Add(b, uint32(t)+uint32(_consts[137])))
	if l1 < w {
		C = (v+l1-k)<<(uint(u)%32) + 23991408
		goto c
	}
	x = 1
	y = s - x
	if x < y {
		j = v - k + w
		s = y
		goto r
	}
	return 0
q:
	return 0
s:
	return 0
l:
	C = h + g<<2 + -64
	goto c
k:
	return 0
m:
	E = l2 + 1
	n = D
t:
	J = Fn28022(m, n)
	b = m.M
	o = 1
	F = J + n + o
	G = E - o
	if uint32(o) < uint32(G) {
		E = G
		n = F
		goto t
	}
	p = F
	goto n
o:
	H = p
	goto p
}
func Fn25867(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, e, O, P, Q, R, s, S, T, t, b, c, u, U, V, f int32
	var d, v, w, g, x, y, h, i, z, A, B, C, D, k, W, j int32
	var l, E, F, X, Y, n, Z, o, aa, G, ab, ac, ad, p, H, ae int32
	var af, ag, I, q, J, K, L, ah, ai, aj, r int32
	var ak int64
	_ = W
	N = m.G0
	e = N - 16
	m.G0 = e
	if l1 < 0 {
		goto g
	}
	s = l0 + 112
	Fn26986(m, s, base.I64_extend_i32_u(l1))
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ak = Fn26985(m, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	b = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	c = base.I32_wrap_i64(ak)
	u = e + 12
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	if t < U {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c == V {
		goto c
	}
	f = b + 24
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = f + d<<2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if c < w {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = f + g<<2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y < c {
		goto d
	}
	if c == w {
		goto h
	}
	if c == y {
		goto i
	}
	if d != g {
		goto j
	}
	E = d
k:
	F = (E - 1) & 127
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	n = f + F<<2
e:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+288)) = uint8(aa)
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if G == ab {
		goto l
	}
	I = 1
	q = (G + I) & 127
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	J = *(*int32)(unsafe.Add(a, uint32(b+q<<2)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+232)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	K = o
	L = b + q<<(uint(I)%32) + 536
m:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	*(*int32)(unsafe.Add(a, uint32(K)+236)) = ah
b:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+288)))
	if ai != 0 {
		r = -1
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	r = aj
f:
	m.G0 = e + 16
	return r
g:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+40))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		r = Q
		goto f
	}
a:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	n = x
	goto e
d:
	X = Fn25886(m, b, c, u)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto b
	}
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	n = v
	goto e
j:
	h = d
	i = g
n:
	if i < h {
		goto o
	}
	z = 0
p:
	A = 2
	B = base.I32_div_s(h+i+z, A)
	C = 127
	D = B & C
	k = *(*int32)(unsafe.Add(a, uint32(f+D<<(uint(A)%32))))
	W = base.B2i32(c < k)
	if c < k {
		goto q
	}
	j = (B + 1) & C
r:
	if c < k {
		goto s
	}
	l = i
t:
	if j != l {
		h = j
		i = l
		goto n
	}
	E = j
	goto k
o:
	z = 128
	goto p
q:
	j = h
	goto r
s:
	l = D
	goto t
l:
	ac = Fn25887(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = 1
	ae = ac ^ H
	*(*uint8)(unsafe.Add(a, uint32(p)+288)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+232)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = p
	L = b + ag<<(uint(H)%32) + 536
	goto m
}
func Fn26198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, E, b, F, n, o, e, G, H, I, p, J, K, q, L, i int32
	var r, N, j, s, t, u, v, f, O, P, w, x, y, Q, R, z int32
	var A, k, l, c, g, S, B, T, C, D, h int32
	var U, V, W int64
	d = 0
	E = m.G0
	b = E - 1040
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = l1
	if l5 == d {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < F {
		h = d
		goto c
	}
	if l0 == 0 {
		goto a
	}
	if l2 < 0 {
		goto a
	}
	n = 0
	if base.B2i32(l1 == n)&base.B2i32(l2 != n) != 0 {
		goto a
	}
	if l4 < -1 {
		goto a
	}
	if l3 != 0 {
		goto e
	}
	if l4 == 0 {
		goto e
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	h = d
c:
	m.G0 = b + 1040
	return h
g:
	h = d
	goto c
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o != 17891 {
		goto h
	}
i:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+253)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = -1
	*(*uint16)(unsafe.Add(a, uint32(l0)+63)) = uint16(p)
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	K = *(*int32)(unsafe.Add(a, uint32(J)+20))
	q = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if q != 0 {
		goto j
	}
k:
	if l4 == -1 {
		goto l
	}
	j = l4
m:
	if j <= 0 {
		goto n
	}
	s = l3 + j<<1
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = 0
	if l2 != 0 {
		goto o
	}
	f = d
p:
	Fn26199(m, l0, b+1032, l1+f, b+1028, s, 1, b+1036)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	w = P - l1
	x = *(*int32)(unsafe.Add(a, uint32(b)+1036))
	if x == 15 {
		goto q
	}
	k = w
	l = x
r:
	if l <= 0 {
		c = k
		g = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = l
	c = k
	g = f
f:
	if l5 == 0 {
		goto b
	}
	if c < 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < S {
		goto b
	}
	if c < g {
		goto s
	}
	if g == c {
		goto t
	}
	C = 15
u:
	D = C
v:
	*(*int32)(unsafe.Add(a, uint32(l5))) = D
b:
	h = c
	goto c
h:
	U = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = e
	G = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	V = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, H, b, e, e, e, 3, b+1036)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto i
	}
d:
	return 0
j:
	m.T0[q].(func(*base.Module, int32, int32))(m, l0, 2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	goto k
l:
	i = 0
w:
	r = i + 2
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l3+i))))
	if N != 0 {
		i = r
		goto w
	}
	j = (r - 2) >> 1
	goto m
n:
	c = 0
	g = l2
	goto f
o:
	if 2147483648 < uint32(l1) {
		goto x
	}
	t = l1 + 2147483647
y:
	u = t - l1
	if l2 < u {
		goto z
	}
	v = u
A:
	f = v
	goto p
x:
	t = -1
	goto y
z:
	v = l2
	goto A
q:
	y = w
B:
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = b
	Fn26199(m, l0, b+1032, b+1024, b+1028, s, 1, b+1036)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	z = R - b + y
	A = *(*int32)(unsafe.Add(a, uint32(b)+1036))
	if A == 15 {
		y = z
		goto B
	}
	k = z
	l = A
	goto r
s:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+c))) = uint8(B)
	T = *(*int32)(unsafe.Add(a, uint32(l5)))
	if T == -124 {
		D = B
		goto v
	}
	goto b
t:
	C = -124
	goto u
}
func Fn26355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, t, X, aD, z, aE, Y, A, B, aF, c, Z, u, aa, ab, H int32
	var ac, ad, I, J, K, L, aG, C, N, ae, af, aH, aI, O, ag, o int32
	var ah, aJ, aK, b, v, aL, w, ai, d, aM, aN, aj, ak, al, p, q int32
	var am, P, an, e, f, ao, Q, R, x, g, aO, S, y, ap, aP, aq int32
	var r, h, i, ar, aQ, as, aR, T, aS, at, U, V, aT, D, E, au int32
	var s, l, av, aw, F, j, n, W, ax, ay, az, aA, aB, aC, k int32
	_, _ = aG, aT
	G = 0
	t = 65535
	if l2 <= G {
		k = t
		goto b
	}
	X = l0 + 28
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Y = aD
	A = G
	B = G
h:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1+A))))
	c = *(*int32)(unsafe.Add(a, uint32(aE+Y<<10+aF<<2)))
	if 0 <= c {
		goto i
	}
	switch int32(uint32(c)>>20) & 15 {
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
		b = 65534
		goto a
	default:
		k = t
	}
b:
	return k
i:
	Z = A + 1
	if l2 != Z {
		Y = int32(uint32(c) >> 24)
		A = Z
		B = c&16777215 + B
		goto h
	}
	k = t
	goto b
a:
	if l2-1 != A {
		k = t
		goto b
	}
	if b != 65534 {
		k = b
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if v == 0 {
		k = 65534
		goto b
	}
	aL = m.G0
	w = aL - 16
	m.G0 = w
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ai
	if l2 <= ai {
		goto p
	}
	d = 0
	if v == d {
		W = d
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if aM <= 0 {
		W = d
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aj = 0
	ak = d
	al = d
	p = d
	q = d
q:
	am = v + aN + aj<<2
	P = *(*int32)(unsafe.Add(a, uint32(am)))
	an = P & 16777215
	if an == 0 {
		e = ak
		f = al
		goto r
	}
	e = p + q
	f = an
r:
	if p < l2 {
		goto s
	}
	if d <= q {
		goto t
	}
	ao = d + q
	Q = p
	R = q + 1
u:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	g = am + 4
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	S = int32(uint32(aO) >> 24)
	if uint32(x) < uint32(S) {
		j = e
		n = f
		goto c
	}
	y = int32(uint32(P) >> 24)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(g+y<<2-1))))
	if uint32(ap) < uint32(x) {
		j = e
		n = f
		goto c
	}
	if y != ap-S+1 {
		goto v
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g+(x-S)<<2)))
	aw = aP
w:
	F = aw & 16777215
	if F == 0 {
		j = e
		n = f
		goto c
	}
	if uint32(F) < 2031616 {
		aj = F
		ak = e
		al = f
		p = Q
		q = R
		goto q
	}
	j = Q + R
	n = F
c:
	if j == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w+12))) = n & -8388609
	W = j
e:
	ax = W
y:
	ay = 65534
	az = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if 3145728 <= uint32(az) {
		goto z
	}
	aA = az - 2031616
A:
	if ax != l2 {
		goto B
	}
	aB = aA
C:
	aC = aB
D:
	m.G0 = w + 16
	k = aC
	goto b
m:
	b = c&1048575 + 65536
	goto a
l:
	b = c & 65535
	goto a
k:
	b = c&1048575 + 65536
	goto a
o:
	ag = c&65535 + B
	o = int32(*(*uint16)(unsafe.Add(a, uint32(z+ag<<1))))
	if uint32(o) < 55296 {
		b = o
		goto a
	}
	ah = ag + 1
	if uint32(o) <= 57343 {
		goto E
	}
	if o&65534 == 57344 {
		goto F
	}
	if base.B2i32(o == 65535) == 0 {
		b = 65534
		goto a
	}
	k = t
	goto b
j:
	b = c & 65535
	goto a
n:
	u = c&65535 + B
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(z+u<<1))))
	if aa != 65534 {
		b = aa
		goto a
	}
	ab = 65534
	H = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if H == 0 {
		O = ab
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(X)+20))
	ad = 0
	if H != 1 {
		goto G
	}
	ae = ad
H:
	af = ac + ae<<3
	aH = *(*int32)(unsafe.Add(a, uint32(af)))
	if u != aH {
		O = ab
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(af)+4))
	O = aI
f:
	b = O
	goto a
G:
	I = ad
	J = H
I:
	K = int32(uint32(I+J) >> 1)
	L = *(*int32)(unsafe.Add(a, uint32(ac+K<<3)))
	aG = base.B2i32(uint32(u) < uint32(L))
	if uint32(u) < uint32(L) {
		goto J
	}
	C = K
K:
	if uint32(u) < uint32(L) {
		goto L
	}
	N = J
M:
	if uint32(C) < uint32(N-1) {
		I = C
		J = N
		goto I
	}
	ae = C
	goto H
J:
	C = I
	goto K
L:
	N = K
	goto M
E:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(z+ah<<1))))
	b = aJ + o<<10&1047552 + 9216
	goto a
F:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(z+ah<<1))))
	b = aK
	goto a
p:
	aC = 65535
	goto D
v:
	aq = 0
	if uint32(P) < 33554432 {
		s = y
		l = aq
		goto d
	}
	r = x << 24
	h = y
	i = aq
	ar = y
N:
	if uint32(ar) <= 4 {
		goto O
	}
	at = 2
	U = base.I32_div_s(h+i, at)
	V = *(*int32)(unsafe.Add(a, uint32(g+U<<(uint(at)%32))))
	aT = base.B2i32(uint32(r|16777215) < uint32(V))
	if uint32(r|16777215) < uint32(V) {
		goto P
	}
	D = h
Q:
	if uint32(r|16777215) < uint32(V) {
		goto R
	}
	E = U
S:
	au = D - E
	if 1 < au {
		h = D
		i = E
		ar = au
		goto N
	}
	s = D
	l = E
d:
	if s <= l {
		j = e
		n = f
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(g+l<<2)))
	if int32(uint32(av)>>24) != x {
		j = e
		n = f
		goto c
	}
	aw = av
	goto w
t:
	j = e
	n = f
	goto c
s:
	ao = l1 + p
	Q = p + 1
	R = q
	goto u
O:
	aQ = *(*int32)(unsafe.Add(a, uint32(g+i<<2)))
	if uint32(r) <= uint32(aQ) {
		s = h
		l = i
		goto d
	}
	as = i + 1
	aR = *(*int32)(unsafe.Add(a, uint32(g+as<<2)))
	if uint32(r) <= uint32(aR) {
		goto T
	}
	T = i + 2
	if h <= T {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g+T<<2)))
	if uint32(aS) < uint32(r) {
		goto g
	}
	s = h
	l = T
	goto d
T:
	s = h
	l = as
	goto d
g:
	s = h
	l = i + 3
	goto d
P:
	D = U
	goto Q
R:
	E = i
	goto S
x:
	ax = 0
	goto y
z:
	aA = ay
	goto A
B:
	aB = ay
	goto C
}
func Fn26522(m *base.Module) int32 {
	a := m.M
	var q, P, b, r, s, f, t, Q, g, u, R, S, T, h, v, U int32
	var V, W, X, c, w, x, y, i, z, Y, A, Z, aa, j, B, ab int32
	var ac, ad, ae, d, C, D, E, k, F, af, G, ag, ah, l, H, ai int32
	var aj, ak, al, e, I, J, K, n, L, am, o, an, ao, ap, aq, p int32
	var N, ar, as, at, au, O int32
	q = *(*int32)(unsafe.Add(a, _consts[144]))
	if q != 0 {
		goto c
	}
d:
	b = *(*int32)(unsafe.Add(a, _consts[145]))
	if b != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, _consts[145])) = 0
	c = *(*int32)(unsafe.Add(a, _consts[146]))
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, _consts[146])) = 0
	d = *(*int32)(unsafe.Add(a, _consts[147]))
	if d != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[147])) = 0
	e = *(*int32)(unsafe.Add(a, _consts[148]))
	if e != 0 {
		goto k
	}
l:
	O = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = O
	*(*int32)(unsafe.Add(a, _consts[148])) = O
	return 1
c:
	Fn26438(m, q)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		*(*int32)(unsafe.Add(a, _consts[144])) = 0
		goto d
	}
a:
	return 0
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < r {
		goto m
	}
n:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if U != 0 {
		goto o
	}
p:
	Fn24939(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto f
m:
	s = 0
	f = 0
	t = r
q:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(Q+f)))
	if g != 0 {
		goto r
	}
	h = t
s:
	v = s + 1
	if v < h {
		s = v
		f = f + 4
		t = h
		goto q
	}
	goto n
r:
	u = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if u != 0 {
		goto t
	}
u:
	Fn24939(m, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	h = T
	goto s
t:
	Fn26438(m, u)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto u
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn25474(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto p
g:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < w {
		goto v
	}
w:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if ab != 0 {
		goto x
	}
y:
	Fn24939(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto h
v:
	x = 0
	y = w
	i = x
	z = x
z:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(Y+i)))
	if A != 0 {
		goto A
	}
	j = y
B:
	B = z + 1
	if B < j {
		y = j
		i = i + 4
		z = B
		goto z
	}
	goto w
A:
	Fn24939(m, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	j = aa
	goto B
x:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn25474(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto y
i:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < C {
		goto C
	}
D:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if ai != 0 {
		goto E
	}
F:
	Fn24939(m, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto j
C:
	D = 0
	E = C
	k = D
	F = D
G:
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(af+k)))
	if G != 0 {
		goto H
	}
	l = E
I:
	H = F + 1
	if H < l {
		E = l
		k = k + 4
		F = H
		goto G
	}
	goto D
H:
	Fn24939(m, G)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	l = ah
	goto I
E:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn25474(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto F
k:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < I {
		goto J
	}
K:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if ar != 0 {
		goto L
	}
b:
	Fn24939(m, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto l
J:
	J = 0
	K = J
	n = J
	L = I
M:
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = *(*int32)(unsafe.Add(a, uint32(am+n)))
	if o != 0 {
		goto N
	}
	p = L
O:
	N = K + 1
	if N < p {
		K = N
		n = n + 4
		L = p
		goto M
	}
	goto K
N:
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn24939(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn24939(m, o)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	p = aq
	goto O
L:
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn25474(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn27104(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, cE, c, cF, aj, be, bf, bg, bh, bi, cG, i, j, ak, al, bj int32
	var am, bk, bl, an, k, l, n, ao, ap, aq, o, p, bm, bn, ar, bo int32
	var bp, bq, as, at, cH, cI, cJ, au, br, bs, bt, cK, bu, bv, bw, bx int32
	var cL, q, r, av, aw, by, ax, bz, bA, ay, s, t, u, v, w, x int32
	var y, z, bB, bC, az, bD, bE, bF, aA, aB, cM, cN, cO, b, cP, A int32
	var aC, cQ, B, C, aD, aE, bG, aF, bH, bI, aG, D, E, F, bJ, bK int32
	var bL, G, H, bM, bN, aH, bO, bP, bQ, aI, aJ, cR, cS, cT, cU, cV int32
	var I, aK, cW, J, K, aL, aM, bR, aN, bS, bT, aO, L, N, O, bU int32
	var bV, bW, P, Q, bX, bY, aP, bZ, b0, b1, aQ, aR, cX, cY, b2, cZ int32
	var c0, c1, c2, R, aS, c3, S, T, aT, aU, b3, aV, b4, b5, aW, U int32
	var V, W, b6, b7, b8, X, Y, b9, ca, aX, cb, cc, cd, aY, aZ, c4 int32
	var c5, a0, ce, cf, c6, cg, c7, c8, c9, da, a1, ch, ci, cj, db, ck int32
	var cl, dc, cm, cn, co, cp, dd, Z, aa, a2, a3, cq, a4, cr, cs, a5 int32
	var ab, ac, ad, e, f, g, ae, af, ct, cu, a6, cv, cw, cx, a7, a8 int32
	var de, df, dg, a9, dh, di, ag, ba, cy, dj, dk, ah, dl, dm, dn, do int32
	var cz, bb, cA, ai, cB, bc, cC, cD, bd, dp, dq, dr, ds, h int32
	_, _, _, _, _, _, _, _ = cI, cN, cS, cY, c5, c9, df, ds
	d = 0
	cE = m.G0
	c = cE - 32
	m.G0 = c
	cF = *(*int32)(unsafe.Add(a, _consts[26]))
	if l0 == d {
		goto v
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if cJ == 0 {
		goto w
	}
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	b = Fn12011(m, cO, 6)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto f
	}
	if b == -1 {
		goto x
	}
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if cT == 3 {
		goto c
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if cU == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	cV = Fn12023(m, b, 2147483647, 9, c, 4)
	a = m.M
	if 0 <= cV {
		goto c
	}
	I = 9298628
	aK = 255
	if (l1^I)&3 != 0 {
		goto y
	}
	cW = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if cW == 0 {
		L = l1
		N = I
		O = aK
		goto g
	}
	J = l1
	K = I
	aL = aK
z:
	aM = *(*int32)(unsafe.Add(a, uint32(K)))
	bR = -2139062144
	if (16843008-aM|aM)&bR != bR {
		bU = J
		bV = K
		bW = aL
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aM
	aN = 4
	bS = J + aN
	bT = K + aN
	aO = aL - aN
	if 3 < uint32(aO) {
		J = bS
		K = bT
		aL = aO
		goto z
	}
	L = bS
	N = bT
	O = aO
g:
	if O == 0 {
		aQ = L
		aR = N
		goto h
	}
	bU = L
	bV = N
	bW = O
A:
	P = bU
	Q = bV
	bX = bW
B:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(bY)
	if bY == 0 {
		aQ = P
		aR = Q
		goto h
	}
	aP = 1
	bZ = P + aP
	b0 = Q + aP
	b1 = bX - aP
	if b1 != 0 {
		P = bZ
		Q = b0
		bX = b1
		goto B
	}
	aQ = bZ
	aR = b0
h:
	cX = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(cX)
	cY = Fn28022(m, aR)
	a = m.M
d:
	dg = Fn28022(m, l1)
	a = m.M
	a9 = 254 - dg
	if 0 <= a9 {
		goto C
	}
D:
	if b == -1 {
		h = d
		goto a
	}
	ds = Fn12030(m, b)
	a = m.M
	h = d
a:
	*(*int32)(unsafe.Add(a, _consts[26])) = cF
	m.G0 = c + 32
	return h
v:
	aj = 8931235
	be = 255
	if (l1^aj)&3 != 0 {
		goto E
	}
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[151])))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bf)
	if bf == 0 {
		goto F
	}
	bg = l1 + 1
	bh = 254
	bi = 8931236
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if cG == 0 {
		k = bg
		l = bi
		n = bh
		goto i
	}
	i = bg
	j = bi
	ak = bh
G:
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	bj = -2139062144
	if (16843008-al|al)&bj != bj {
		ao = i
		ap = j
		aq = ak
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	am = 4
	bk = i + am
	bl = j + am
	an = ak - am
	if 3 < uint32(an) {
		i = bk
		j = bl
		ak = an
		goto G
	}
	k = bk
	l = bl
	n = an
i:
	if n == 0 {
		as = k
		at = l
		goto k
	}
	ao = k
	ap = l
	aq = n
j:
	o = ao
	p = ap
	bm = aq
H:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bn)
	if bn == 0 {
		as = o
		at = p
		goto k
	}
	ar = 1
	bo = o + ar
	bp = p + ar
	bq = bm - ar
	if bq != 0 {
		o = bo
		p = bp
		bm = bq
		goto H
	}
	as = bo
	at = bp
k:
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(cH)
	cI = Fn28022(m, at)
	a = m.M
	h = d
	goto a
E:
	k = l1
	l = aj
	n = be
	goto i
F:
	ao = l1
	ap = aj
	aq = be
	goto j
w:
	au = 8898418
	br = 255
	if (l1^au)&3 != 0 {
		goto I
	}
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bs)
	if bs == 0 {
		goto J
	}
	bt = l1 + 1
	cK = 8898419
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[154])))
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(bu)
	if bu == 0 {
		v = bt
		w = cK
		x = 254
		goto e
	}
	bv = l1 + 2
	bw = 253
	bx = 8898420
	cL = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	if cL == 0 {
		s = bv
		t = bx
		u = bw
		goto l
	}
	q = bv
	r = bx
	av = bw
K:
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	by = -2139062144
	if (16843008-aw|aw)&by != by {
		v = q
		w = r
		x = av
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	ax = 4
	bz = q + ax
	bA = r + ax
	ay = av - ax
	if 3 < uint32(ay) {
		q = bz
		r = bA
		av = ay
		goto K
	}
	s = bz
	t = bA
	u = ay
l:
	if u == 0 {
		aA = s
		aB = t
		goto m
	}
	v = s
	w = t
	x = u
e:
	y = v
	z = w
	bB = x
L:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bC)
	if bC == 0 {
		aA = y
		aB = z
		goto m
	}
	az = 1
	bD = y + az
	bE = z + az
	bF = bB - az
	if bF != 0 {
		y = bD
		z = bE
		bB = bF
		goto L
	}
	aA = bD
	aB = bE
m:
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(cM)
	cN = Fn28022(m, aB)
	a = m.M
	h = d
	goto a
I:
	s = l1
	t = au
	u = br
	goto l
J:
	v = l1
	w = au
	x = br
	goto e
f:
	return 0
x:
	A = 9298676
	aC = 255
	if (l1^A)&3 != 0 {
		goto M
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	if cQ == 0 {
		D = l1
		E = A
		F = aC
		goto n
	}
	B = l1
	C = A
	aD = aC
N:
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	bG = -2139062144
	if (16843008-aE|aE)&bG != bG {
		bJ = B
		bK = C
		bL = aD
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aE
	aF = 4
	bH = B + aF
	bI = C + aF
	aG = aD - aF
	if 3 < uint32(aG) {
		B = bH
		C = bI
		aD = aG
		goto N
	}
	D = bH
	E = bI
	F = aG
n:
	if F == 0 {
		aI = D
		aJ = E
		goto o
	}
	bJ = D
	bK = E
	bL = F
O:
	G = bJ
	H = bK
	bM = bL
P:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(bN)
	if bN == 0 {
		aI = G
		aJ = H
		goto o
	}
	aH = 1
	bO = G + aH
	bP = H + aH
	bQ = bM - aH
	if bQ != 0 {
		G = bO
		H = bP
		bM = bQ
		goto P
	}
	aI = bO
	aJ = bP
o:
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(cR)
	cS = Fn28022(m, aJ)
	a = m.M
	goto d
M:
	D = l1
	E = A
	F = aC
	goto n
c:
	b2 = l0 + 88
Q:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	c0 = Fn12013(m, b, l0, cZ)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto f
	}
	if 0 <= c0 {
		goto R
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[26]))
	if c2 == 27 {
		goto Q
	}
	R = 9298708
	aS = 255
	if (l1^R)&3 != 0 {
		goto S
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if c3 == 0 {
		U = l1
		V = R
		W = aS
		goto p
	}
	S = l1
	T = R
	aT = aS
T:
	aU = *(*int32)(unsafe.Add(a, uint32(T)))
	b3 = -2139062144
	if (16843008-aU|aU)&b3 != b3 {
		b6 = S
		b7 = T
		b8 = aT
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aU
	aV = 4
	b4 = S + aV
	b5 = T + aV
	aW = aT - aV
	if 3 < uint32(aW) {
		S = b4
		T = b5
		aT = aW
		goto T
	}
	U = b4
	V = b5
	W = aW
p:
	if W == 0 {
		aY = U
		aZ = V
		goto q
	}
	b6 = U
	b7 = V
	b8 = W
U:
	X = b6
	Y = b7
	b9 = b8
V:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(ca)
	if ca == 0 {
		aY = X
		aZ = Y
		goto q
	}
	aX = 1
	cb = X + aX
	cc = Y + aX
	cd = b9 - aX
	if cd != 0 {
		X = cb
		Y = cc
		b9 = cd
		goto V
	}
	aY = cb
	aZ = cc
q:
	c4 = 0
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(c4)
	c5 = Fn28022(m, aZ)
	a = m.M
	goto d
y:
	L = l1
	N = I
	O = aK
	goto g
R:
	a0 = *(*int32)(unsafe.Add(a, uint32(b2)))
	ce = 8
	cf = int32(uint32((a0^base.I32_rotr(a0, int32(16)))&-16711936)>>(uint(ce)%32)) ^ base.I32_rotr(a0, ce)
W:
	c6 = Fn12025(m, b, b2, cf, 0)
	a = m.M
	if c6 == cf {
		goto r
	}
	da = *(*int32)(unsafe.Add(a, _consts[26]))
	if da == 27 {
		goto W
	}
	a1 = 9298741
	ch = 255
	if (l1^a1)&3 != 0 {
		goto X
	}
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ci)
	if ci == 0 {
		goto Y
	}
	cj = l1 + 1
	db = 9298742
	ck = int32(*(*uint8)(unsafe.Add(a, _consts[159])))
	*(*uint8)(unsafe.Add(a, uint32(cj))) = uint8(ck)
	if ck == 0 {
		e = cj
		f = db
		g = 254
		goto b
	}
	cl = l1 + 2
	dc = 9298743
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[160])))
	*(*uint8)(unsafe.Add(a, uint32(cl))) = uint8(cm)
	if cm == 0 {
		e = cl
		f = dc
		g = 253
		goto b
	}
	cn = l1 + 3
	co = 252
	cp = 9298744
	dd = int32(*(*uint8)(unsafe.Add(a, _consts[161])))
	if dd == 0 {
		ab = cn
		ac = cp
		ad = co
		goto s
	}
	Z = cn
	aa = cp
	a2 = co
Z:
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	cq = -2139062144
	if (16843008-a3|a3)&cq != cq {
		e = Z
		f = aa
		g = a2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a3
	a4 = 4
	cr = Z + a4
	cs = aa + a4
	a5 = a2 - a4
	if 3 < uint32(a5) {
		Z = cr
		aa = cs
		a2 = a5
		goto Z
	}
	ab = cr
	ac = cs
	ad = a5
s:
	if ad == 0 {
		a7 = ab
		a8 = ac
		goto t
	}
	e = ab
	f = ac
	g = ad
b:
	ae = e
	af = f
	ct = g
aa:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(cu)
	if cu == 0 {
		a7 = ae
		a8 = af
		goto t
	}
	a6 = 1
	cv = ae + a6
	cw = af + a6
	cx = ct - a6
	if cx != 0 {
		ae = cv
		af = cw
		ct = cx
		goto aa
	}
	a7 = cv
	a8 = cw
t:
	de = 0
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(de)
	df = Fn28022(m, a8)
	a = m.M
	goto d
S:
	U = l1
	V = R
	W = aS
	goto p
r:
	cg = 0
	c7 = Fn12024(m, b, c, 1, cg)
	a = m.M
	if c7 < cg {
		goto ab
	}
ac:
	c9 = Fn12030(m, b)
	a = m.M
	h = 1
	goto a
ab:
	c8 = *(*int32)(unsafe.Add(a, _consts[26]))
	if c8 == 27 {
		goto r
	}
	goto ac
X:
	ab = l1
	ac = a1
	ad = ch
	goto s
Y:
	e = l1
	f = a1
	g = ch
	goto b
C:
	dh = *(*int32)(unsafe.Add(a, _consts[26]))
	di = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(di)
	ag = dh
	ba = c + 25
ad:
	cy = 10
	dj = base.I32_rem_s(ag, cy)
	dk = dj + 48
	*(*uint8)(unsafe.Add(a, uint32(ba+5))) = uint8(dk)
	ah = ba - 1
	dl = base.I32_div_u_s(ag, cy)
	if 9 < ag {
		ag = dl
		ba = ah
		goto ad
	}
	dm = int32(*(*uint16)(unsafe.Add(a, _consts[162])))
	*(*uint16)(unsafe.Add(a, uint32(ah)+4)) = uint16(dm)
	dn = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, uint32(ah))) = dn
	do = Fn28022(m, l1)
	a = m.M
	cz = do + l1
	if a9 == 0 {
		bd = cz
		goto u
	}
	bb = ah
	cA = a9
	ai = cz
ae:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if cB == 0 {
		bd = ai
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(cB)
	bc = 1
	cC = ai + bc
	cD = cA - bc
	if cD != 0 {
		bb = bb + bc
		cA = cD
		ai = cC
		goto ae
	}
	bd = cC
u:
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(dp)
	dq = Fn28022(m, l1)
	a = m.M
	dr = 10
	*(*uint16)(unsafe.Add(a, uint32(dq+l1))) = uint16(dr)
	goto D
}
func Fn27304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var P, c, o, b, Q, R, S, T, U, V, W, X, Y, p, q, r int32
	var s, t, u, v, w, x, y, Z, aa, ab, ac, ad, ae, h, e, d int32
	var af, f, ag, ah, z, A, ai, aj, ak, B, C, al, am, an, D, E int32
	var ao, ap, aq, i, j, g, F, k, ar, as, at, l, G, H, au, I int32
	var J, K, L, N, O, av, n int32
	P = m.G0
	c = P - 80
	m.G0 = c
	o = Fn28022(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 16777216
	b = Fn27364(m, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	R = Fn27365(m, b, l0, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R < 0 {
		goto b
	}
	T = Fn27366(m, b, l3, l4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T < 0 {
		goto b
	}
	V = Fn27366(m, b, c+76, 4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V < 0 {
		goto b
	}
	X = Fn27367(m, b, c, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if 0 <= X {
		goto g
	}
b:
	if b == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p != 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == 1 {
		goto j
	}
	r = 8511979
k:
	if q == 2 {
		goto l
	}
	s = r
m:
	t = s
n:
	u = t
o:
	*(*int32)(unsafe.Add(a, uint32(l7))) = u
p:
	Fn27368(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	n = -1
d:
	m.G0 = c + 80
	return n
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 8397351
	n = -1
	goto d
g:
	v = 0
	w = base.B2i32(l2 == v)
	if w == v {
		goto q
	}
r:
	if 2 <= l5 {
		goto s
	}
t:
	Fn27368(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	n = 0
	goto d
h:
	u = 8397351
	goto o
i:
	t = p
	goto n
j:
	r = 8712135
	goto k
l:
	s = 8806031
	goto m
q:
	base.MemoryCopy(m, l6, c, l2)
	goto r
c:
	if b == 0 {
		goto u
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if I != 0 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if J == 1 {
		goto w
	}
	K = 8511979
x:
	if J == 2 {
		goto y
	}
	L = K
z:
	N = L
A:
	O = N
B:
	*(*int32)(unsafe.Add(a, uint32(l7))) = O
	goto p
s:
	x = l2 & 3
	y = 1
C:
	Z = Fn27365(m, b, l0, o)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z < 0 {
		goto c
	}
	ab = Fn27366(m, b, c, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab < 0 {
		goto c
	}
	ad = Fn27367(m, b, c+32, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad < 0 {
		goto c
	}
	if l2 <= 0 {
		goto e
	}
	h = 0
	if base.B2i32(uint32(l2) < 4) == h {
		goto D
	}
	j = h
E:
	g = j + l6
	F = x
	k = c + 32 + j
F:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	at = ar ^ as
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(at)
	l = 1
	G = F - l
	if G != 0 {
		g = g + l
		F = G
		k = k + l
		goto F
	}
e:
	if w == 0 {
		goto G
	}
H:
	H = y + 1
	if H != l5 {
		y = H
		goto C
	}
	goto t
D:
	e = h
I:
	d = e + l6
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	f = c + 32 + e
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ah = af ^ ag
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ah)
	z = 1
	A = d + z
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f+z))))
	ak = ai ^ aj
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(ak)
	B = 2
	C = d + B
	al = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f+B))))
	an = al ^ am
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(an)
	D = 3
	E = d + D
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f+D))))
	aq = ao ^ ap
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aq)
	i = e + 4
	if l2&2147483644 != i {
		e = i
		goto I
	}
	if x == 0 {
		goto e
	}
	j = i
	goto E
G:
	base.MemoryCopy(m, c, c+32, l2)
	goto H
u:
	O = 8397351
	goto B
v:
	N = I
	goto A
w:
	K = 8712135
	goto x
y:
	L = 8806031
	goto z
}
func Fn27418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, l, n, b, i, j, o, d, c, p, e, q, r, s, k int32
	var t, f int32
	g = -1
	if 64 < uint32(l2) {
		f = g
		goto b
	}
	if uint32(l3-65) < 4294967232 {
		f = g
		goto b
	}
	if l2 != 0 {
		goto d
	}
	h = 0
e:
	if h == 0 {
		goto f
	}
	n = m.G0
	b = n - 128
	m.G0 = b
	if uint32((l3-65)&255) <= 191 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	if uint32((l2-65)&255) <= 191 {
		goto a
	}
	i = 0
	base.MemoryFill(m, l0 - -64, i, int32(293))
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(l0+48))) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(l0+32))) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(l3) | base.I64_extend_i32_u(l2)<<8 ^ 7640891576939301128
	base.MemoryFill(m, b, i, int32(128))
	if l2 != 0 {
		goto g
	}
h:
	j = 128
	base.MemoryCopy(m, l0+96, b, j)
	*(*int32)(unsafe.Add(a, uint32(l0+352))) = j
	o = m.G0
	d = o - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	c = 0
i:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(p+c))) = uint8(e)
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(q+c+1))) = uint8(e)
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(r+c+2))) = uint8(e)
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(s+c+3))) = uint8(e)
	k = c + 4
	if 128 != k {
		c = k
		goto i
	}
	m.G0 = b + 128
j:
	f = 0
b:
	return f
d:
	h = l1
	goto e
f:
	if !(uint32((l3-65)&255) <= 191) {
		base.MemoryFill(m, l0 - -64, int32(0), int32(293))
		*(*int64)(unsafe.Add(a, uint32(l0+56))) = 6620516959819538809
		*(*int64)(unsafe.Add(a, uint32(l0+48))) = 2270897969802886507
		*(*int64)(unsafe.Add(a, uint32(l0+40))) = -7276294671716946913
		*(*int64)(unsafe.Add(a, uint32(l0+32))) = 5840696475078001361
		*(*int64)(unsafe.Add(a, uint32(l0+24))) = -6534734903238641935
		*(*int64)(unsafe.Add(a, uint32(l0+16))) = 4354685564936845355
		*(*int64)(unsafe.Add(a, uint32(l0+8))) = -4942790177534073029
		*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(l3) ^ 7640891576939301128
		goto j
	}
	Fn27549(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
a:
	Fn27549(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.MemoryCopy(m, b, l1, l2)
	goto h
}
func Fn27943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, ax, b, w, G, ay, H, I, J, q, K, r, az, c, l, aA int32
	var L, n, x, y, N, O, P, aB, Q, R, S, T, z, aC, U, V int32
	var W, aD, X, o, i, Y, s, Z, A, aa, k, ab, aE, t, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, d, aU, ac int32
	var aV, aW, aX, aY, ad, aZ, a0, a1, a2, ae, a3, a4, a5, af, f, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, e, bj, ag, bk int32
	var bl, bm, bn, ah, bo, bp, bq, br, ai, bs, bt, bu, aj, g, ak, h int32
	var B, C, al, am, an, bv, ao, ap, aq, ar, D, bw, as, at, au, bx int32
	var av, p, j, by, E, aw, u, v int32
	F = 0
	ax = m.G0
	b = ax - 32
	m.G0 = b
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if w == 94 {
		goto q
	}
	if w == 33 {
		goto q
	}
	G = 1
	H = w
	I = G
	J = F
	q = l0 + G
v:
	K = H & 255
	if K != 45 {
		goto w
	}
	if l1 == 45 {
		goto g
	}
	r = q + 1
r:
	az = int32(*(*int8)(unsafe.Add(a, uint32(r-1))))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = az
	c = r
s:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch l - 91 {
	case 0:
		goto x
	case 1:
		goto t
	case 2:
		v = J
		goto l
	default:
	}
	if l != 45 {
		goto t
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aA == 93 {
		goto m
	}
	L = 0
	n = c + 1
	if n == L {
		goto y
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	y = base.I32_extend8_s(x)
	if 0 <= y {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, _consts[108]))
	if N != 0 {
		goto A
	}
	O = 25711880
	*(*int32)(unsafe.Add(a, _consts[108])) = O
	P = O
B:
	aB = *(*int32)(unsafe.Add(a, uint32(P)))
	if aB == 0 {
		goto C
	}
	Q = x - 194
	if 50 < uint32(Q) {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[164])))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	T = int32(uint32(S) >> 3)
	if 7 < uint32(T-16|(T+R>>26)) {
		goto n
	}
	z = S - 128 | R<<6
	if 0 <= z {
		goto D
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	U = aC - 128
	if 63 < uint32(U) {
		goto n
	}
	V = z << 6
	W = U | V
	if 0 <= V {
		goto E
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	X = aD - 128
	if 63 < uint32(X) {
		goto n
	}
	if b == 0 {
		o = 4
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = X | W<<6
	i = 4
h:
	if i < 0 {
		v = L
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if s <= Y {
		goto F
	}
G:
	c = c + i
	goto s
q:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	H = ay
	I = F
	J = 1
	q = l0 + 2
	goto v
l:
	m.G0 = b + 32
	return v
g:
	v = I
	goto l
w:
	if K != 93 {
		r = q
		goto r
	}
	if l1 == 93 {
		goto g
	}
	r = q + 1
	goto r
o:
	c = u + 1
	goto s
u:
	if E == l1 {
		goto g
	}
	if E == l2 {
		goto g
	}
	u = aw
	goto o
H:
	ak = 0
	h = b + 28
	if c == ak {
		goto I
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	C = base.I32_extend8_s(B)
	if 0 <= C {
		goto J
	}
	al = *(*int32)(unsafe.Add(a, _consts[108]))
	if al != 0 {
		goto K
	}
	am = 25711880
	*(*int32)(unsafe.Add(a, _consts[108])) = am
	an = am
L:
	bv = *(*int32)(unsafe.Add(a, uint32(an)))
	if bv == 0 {
		goto M
	}
	ao = B - 194
	if 50 < uint32(ao) {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao<<2)+uint32(_consts[164])))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ar = int32(uint32(aq) >> 3)
	if 7 < uint32(ar-16|(ar+ap>>26)) {
		goto p
	}
	D = aq - 128 | ap<<6
	if 0 <= D {
		goto N
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	as = bw - 128
	if 63 < uint32(as) {
		goto p
	}
	at = D << 6
	au = as | at
	if 0 <= at {
		goto O
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	av = bx - 128
	if 63 < uint32(av) {
		goto p
	}
	if h == 0 {
		p = 4
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = av | au<<6
	j = 4
i:
	if j < 0 {
		v = ak
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+28))
	E = by
	aw = j + c - 1
	goto u
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	E = l
	aw = c
	goto u
t:
	if base.I32_extend8_s(l) < 0 {
		goto H
	}
	goto m
x:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aa = A - 46
	if 15 < uint32(aa) {
		goto m
	}
	if int32(1)<<(uint(aa)%32)&36865 == 0 {
		goto m
	}
	k = 0
P:
	ab = k + c
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ab+2))))
	if A == aE {
		goto Q
	}
R:
	k = k + 1
	goto P
y:
	i = 0
	goto h
j:
	i = o
	goto h
n:
	*(*int32)(unsafe.Add(a, _consts[26])) = 25
	o = -1
	goto j
z:
	if b != 0 {
		goto S
	}
T:
	i = base.B2i32(y != 0)
	goto h
S:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	goto T
A:
	P = N
	goto B
C:
	if b == 0 {
		o = 1
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = y & 57343
	i = 1
	goto h
D:
	if b == 0 {
		o = 2
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	i = 2
	goto h
E:
	if b == 0 {
		o = 3
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	i = 3
	goto h
F:
	Z = Y - s
	if uint32(l1-s) <= uint32(Z) {
		goto g
	}
	if uint32(l2-s) <= uint32(Z) {
		goto g
	}
	goto G
U:
	if A != 58 {
		u = t
		goto o
	}
	if 15 < k {
		u = t
		goto o
	}
	if k != 0 {
		goto V
	}
W:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(k+b))) = uint8(aG)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch aH - 97 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	default:
	case 6:
		goto ab
	case 11:
		goto ac
	case 15:
		goto ad
	case 18:
		goto ae
	case 20:
		goto af
	case 23:
		goto ag
	}
e:
	d = 0
a:
	switch d - 1 {
	case 0:
		goto ah
	case 1:
		goto ai
	case 2:
		goto aj
	case 3:
		goto ak
	case 4:
		goto al
	case 5:
		goto am
	case 6:
		goto an
	case 7:
		goto ao
	case 8:
		goto ap
	case 9:
		goto aq
	case 10:
		goto ar
	case 11:
		goto as
	default:
		af = 0
	}
at:
	f = af
c:
	if f != 0 {
		goto g
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch a6 - 97 {
	case 0:
		goto au
	case 1:
		goto av
	case 2:
		goto aw
	case 3:
		goto ax
	default:
	case 6:
		goto ay
	case 11:
		goto az
	case 15:
		goto aA
	case 18:
		goto aB
	case 20:
		goto aC
	case 23:
		goto aD
	}
f:
	e = 0
b:
	switch e - 1 {
	case 0:
		goto aE
	case 1:
		goto aF
	case 2:
		goto aG
	case 3:
		goto aH
	case 4:
		goto aI
	case 5:
		goto aJ
	case 6:
		goto aK
	case 7:
		goto aL
	case 8:
		goto aM
	case 9:
		goto aN
	case 10:
		goto aO
	case 11:
		goto aP
	default:
		aj = 0
	}
aQ:
	g = aj
d:
	if g != 0 {
		goto g
	}
	u = t
	goto o
Q:
	t = ab + 3
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aF == 93 {
		goto U
	}
	goto R
V:
	base.MemoryCopy(m, b, c+2, k)
	goto W
ag:
	aT = Fn28015(m, b, 24630626)
	a = m.M
	if aT != 0 {
		goto e
	}
	d = 12
	goto a
af:
	aS = Fn28015(m, b, 24630620)
	a = m.M
	if aS != 0 {
		goto e
	}
	d = 11
	goto a
ae:
	aR = Fn28015(m, b, 24630614)
	a = m.M
	if aR != 0 {
		goto e
	}
	d = 10
	goto a
ad:
	aP = Fn28015(m, b, 24630602)
	a = m.M
	if aP == 0 {
		goto aR
	}
	aQ = Fn28015(m, b, 24630608)
	a = m.M
	if aQ != 0 {
		goto e
	}
	d = 9
	goto a
ac:
	aO = Fn28015(m, b, 24630596)
	a = m.M
	if aO != 0 {
		goto e
	}
	d = 7
	goto a
ab:
	aN = Fn28015(m, b, 24630590)
	a = m.M
	if aN != 0 {
		goto e
	}
	d = 6
	goto a
aa:
	aM = Fn28015(m, b, 24630584)
	a = m.M
	if aM != 0 {
		goto e
	}
	d = 5
	goto a
Z:
	aL = Fn28015(m, b, 24630578)
	a = m.M
	if aL != 0 {
		goto e
	}
	d = 4
	goto a
Y:
	aK = Fn28015(m, b, 24630572)
	a = m.M
	if aK != 0 {
		goto e
	}
	d = 3
	goto a
X:
	aI = Fn28015(m, b, 24630560)
	a = m.M
	if aI == 0 {
		goto aS
	}
	aJ = Fn28015(m, b, 24630566)
	a = m.M
	if aJ != 0 {
		goto e
	}
	d = 2
	goto a
aS:
	d = 1
	goto a
aR:
	d = 8
	goto a
as:
	a5 = Fn27872(m, l1)
	a = m.M
	af = a5
	goto at
ar:
	a4 = Fn27932(m, l1)
	a = m.M
	f = base.B2i32(a4 != l1)
	goto c
aq:
	a3 = Fn27936(m, l1)
	a = m.M
	f = a3
	goto c
ap:
	if uint32(l1) <= 131071 {
		goto aT
	}
	ae = 0
aU:
	f = ae
	goto c
ao:
	a0 = Fn27937(m, l1)
	a = m.M
	f = a0
	goto c
an:
	aZ = Fn27934(m, l1)
	a = m.M
	f = base.B2i32(aZ != l1)
	goto c
am:
	aX = Fn27936(m, l1)
	a = m.M
	if aX != 0 {
		goto aV
	}
	aY = Fn27937(m, l1)
	a = m.M
	ad = base.B2i32(aY != 0)
aW:
	f = ad
	goto c
al:
	f = base.B2i32(uint32(l1-48) < 10)
	goto c
ak:
	f = base.B2i32(uint32(l1) < 32) | base.B2i32(uint32(l1-127) < 33) | base.B2i32(l1&-2 == 8232) | base.B2i32(uint32(l1-65529) < 3)
	goto c
aj:
	aW = Fn27865(m, l1)
	a = m.M
	f = aW
	goto c
ai:
	aV = Fn27935(m, l1)
	a = m.M
	f = aV
	goto c
ah:
	if 10 <= uint32(l1-48) {
		goto aX
	}
	ac = 1
aY:
	f = ac
	goto c
aX:
	aU = Fn27935(m, l1)
	a = m.M
	ac = base.B2i32(aU != 0)
	goto aY
aV:
	ad = 0
	goto aW
aT:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1)>>8))+uint32(_consts[165]))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1)>>3)&31|a1<<5)+uint32(_consts[165]))))
	ae = int32(uint32(a2)>>(uint(l1&7)%32)) & 1
	goto aU
aD:
	bi = Fn28015(m, b, 24630626)
	a = m.M
	if bi != 0 {
		goto f
	}
	e = 12
	goto b
aC:
	bh = Fn28015(m, b, 24630620)
	a = m.M
	if bh != 0 {
		goto f
	}
	e = 11
	goto b
aB:
	bg = Fn28015(m, b, 24630614)
	a = m.M
	if bg != 0 {
		goto f
	}
	e = 10
	goto b
aA:
	be = Fn28015(m, b, 24630602)
	a = m.M
	if be == 0 {
		goto aZ
	}
	bf = Fn28015(m, b, 24630608)
	a = m.M
	if bf != 0 {
		goto f
	}
	e = 9
	goto b
az:
	bd = Fn28015(m, b, 24630596)
	a = m.M
	if bd != 0 {
		goto f
	}
	e = 7
	goto b
ay:
	bc = Fn28015(m, b, 24630590)
	a = m.M
	if bc != 0 {
		goto f
	}
	e = 6
	goto b
ax:
	bb = Fn28015(m, b, 24630584)
	a = m.M
	if bb != 0 {
		goto f
	}
	e = 5
	goto b
aw:
	ba = Fn28015(m, b, 24630578)
	a = m.M
	if ba != 0 {
		goto f
	}
	e = 4
	goto b
av:
	a9 = Fn28015(m, b, 24630572)
	a = m.M
	if a9 != 0 {
		goto f
	}
	e = 3
	goto b
au:
	a7 = Fn28015(m, b, 24630560)
	a = m.M
	if a7 == 0 {
		goto a0
	}
	a8 = Fn28015(m, b, 24630566)
	a = m.M
	if a8 != 0 {
		goto f
	}
	e = 2
	goto b
a0:
	e = 1
	goto b
aZ:
	e = 8
	goto b
aP:
	bu = Fn27872(m, l2)
	a = m.M
	aj = bu
	goto aQ
aO:
	bt = Fn27932(m, l2)
	a = m.M
	g = base.B2i32(bt != l2)
	goto d
aN:
	bs = Fn27936(m, l2)
	a = m.M
	g = bs
	goto d
aM:
	if uint32(l2) <= 131071 {
		goto a1
	}
	ai = 0
a2:
	g = ai
	goto d
aL:
	bp = Fn27937(m, l2)
	a = m.M
	g = bp
	goto d
aK:
	bo = Fn27934(m, l2)
	a = m.M
	g = base.B2i32(bo != l2)
	goto d
aJ:
	bm = Fn27936(m, l2)
	a = m.M
	if bm != 0 {
		goto a3
	}
	bn = Fn27937(m, l2)
	a = m.M
	ah = base.B2i32(bn != 0)
a4:
	g = ah
	goto d
aI:
	g = base.B2i32(uint32(l2-48) < 10)
	goto d
aH:
	g = base.B2i32(uint32(l2) < 32) | base.B2i32(uint32(l2-127) < 33) | base.B2i32(l2&-2 == 8232) | base.B2i32(uint32(l2-65529) < 3)
	goto d
aG:
	bl = Fn27865(m, l2)
	a = m.M
	g = bl
	goto d
aF:
	bk = Fn27935(m, l2)
	a = m.M
	g = bk
	goto d
aE:
	if 10 <= uint32(l2-48) {
		goto a5
	}
	ag = 1
a6:
	g = ag
	goto d
a5:
	bj = Fn27935(m, l2)
	a = m.M
	ag = base.B2i32(bj != 0)
	goto a6
a3:
	ah = 0
	goto a4
a1:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l2)>>8))+uint32(_consts[165]))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l2)>>3)&31|bq<<5)+uint32(_consts[165]))))
	ai = int32(uint32(br)>>(uint(l2&7)%32)) & 1
	goto a2
I:
	j = 0
	goto i
k:
	j = p
	goto i
p:
	*(*int32)(unsafe.Add(a, _consts[26])) = 25
	p = -1
	goto k
J:
	if h != 0 {
		goto a7
	}
a8:
	j = base.B2i32(C != 0)
	goto i
a7:
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	goto a8
K:
	an = al
	goto L
M:
	if h == 0 {
		p = 1
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C & 57343
	j = 1
	goto i
N:
	if h == 0 {
		p = 2
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	j = 2
	goto i
O:
	if h == 0 {
		p = 3
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	j = 3
	goto i
}
func Fn28040(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var h, E, F, G, H, b, i, I, J, K, L, d, s, j, N, e int32
	var k, l, t, u, n, O, P, Q, R, f, v, w, o, x, p, S int32
	var T, U, V, q, y, r, W, X, Y, Z, z, aa, ab int32
	var ac, A, B, g, c, ad, C, ae, D int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if h != E {
		goto e
	}
	G = Fn28002(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	b = G
f:
	switch b - 43 {
	case 0, 2:
		goto g
	default:
	}
	e = b
	k = b - 58
	l = 0
d:
	if uint32(k) < 4294967286 {
		goto b
	}
	if 9 < uint32(e-48) {
		c = 0
		goto c
	}
	t = e
	u = 0
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if n != O {
		goto i
	}
	Q = Fn28002(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = Q
j:
	v = 48
	w = f - v
	o = t + u*10 - v
	if base.B2i32(uint32(w) <= 9)&base.B2i32(o < 214748364) != 0 {
		t = f
		u = o
		goto h
	}
	A = base.I64_extend_i32_s(o)
	if 9 < uint32(w) {
		c = A
		goto c
	}
	x = f
	B = A
k:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if p != S {
		goto l
	}
	U = Fn28002(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	q = U
m:
	y = q - 48
	g = base.I64_extend_i32_u(x) + B*10 - 48
	if base.B2i32(uint32(y) <= 9)&base.B2i32(g < 92233720368547758) != 0 {
		x = q
		B = g
		goto k
	}
	if 9 < uint32(y) {
		c = g
		goto c
	}
n:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if r != W {
		goto o
	}
	Y = Fn28002(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = Y
p:
	if uint32(z-48) < 10 {
		goto n
	}
	c = g
c:
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if 0 <= ad {
		goto q
	}
r:
	if l != 0 {
		goto s
	}
	C = c
t:
	D = C
u:
	return D
b:
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if ae < 0 {
		D = int64(-9223372036854775807 - 1)
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab - 1
	return int64(-9223372036854775807 - 1)
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if i != I {
		goto v
	}
	K = Fn28002(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = K
w:
	s = base.B2i32(b == 45)
	j = d - 58
	if l1 == 0 {
		e = d
		k = j
		l = s
		goto d
	}
	if 4294967285 < uint32(j) {
		e = d
		k = j
		l = s
		goto d
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if ac < 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N - 1
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	b = F
	goto f
a:
	return 0
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i + 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	d = J
	goto w
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n + 1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	f = P
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p + 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = T
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r + 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	z = X
	goto p
q:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa - 1
	goto r
s:
	C = 0 - c
	goto t
}
