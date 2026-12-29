//go:build !arm64 && !amd64

package p164

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p163"
	"unsafe"
)

func Fn119(m *base.Module, l0 int32) {
	a := m.M
	var t, b, n, c, u, v, w, x, y, z, o, A, f, B, g, d int32
	var C, p, D, q, h, i, E, j, F, r, k, l, s, G, H, e int32
	var I, J, K int32
	t = m.G0
	b = t - 80
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if n == 0 {
		goto d
	}
	c = n
e:
	Fn7601(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 8930257
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8447036
	Fn7603(m, 2, b - -64)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9188759
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8670533
	Fn7603(m, 2, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8671503
	Fn7603(m, 2, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8802353
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if z != 0 {
		goto f
	}
	o = 8717750
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	Fn7603(m, 2, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if f != 0 {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	if g == 0 {
		goto j
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if H != 0 {
		e = g
		goto c
	}
b:
	e = 9127308
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = 8817535
	Fn7603(m, 2, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn7604(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn9033(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.G0 = b + 80
	return
d:
	c = 9749860
	goto e
a:
	return
f:
	o = 8717082
	goto g
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if B != 0 {
		e = f
		goto c
	}
	goto i
j:
	d = Fn11258(m, 25636068, 8817521, 14)
	a = m.M
	if d == 0 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if C != 6 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if D == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q != 0 {
		goto k
	}
l:
	s = 0
m:
	if s == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	e = G + 16
	goto c
k:
	h = 0
	i = q - 1
n:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = int32(uint32(h+i) >> 1)
	F = *(*int32)(unsafe.Add(a, uint32(E+j<<3)))
	r = Fn338(m, p+16, F)
	a = m.M
	if r < 0 {
		goto o
	}
	if r == 0 {
		goto p
	}
	k = j + 1
	l = i
q:
	if k <= l {
		h = k
		i = l
		goto n
	}
	goto l
o:
	k = h
	l = j - 1
	goto q
p:
	s = 1
	goto m
}
func Fn184(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, e, c, o, p, q, f, r, s, t, g, h, i, u, v, w int32
	var x, y, z, d, b, j, A, B, C, D, k, l, E, F, G, H int32
	var I int32
	var J, K int64
	_ = y
	n = m.G0
	e = 16
	c = n - e
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if p == 8 {
		goto d
	}
	f = 0
e:
	r = Fn9566(m, o, f, 9069318, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == -1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	h = g - 8
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+212))
	if w != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = c + 16
	return
d:
	f = l0 + e
	goto e
b:
	return
f:
	u = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Fn151(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
g:
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = Fn9574(m, l1, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = b - 24
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if A != 1 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b-20)))
	if B != 2 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b-8)))
	Fn9443(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
c:
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(k)
	l = *(*int32)(unsafe.Add(a, uint32(d)+216))
	*(*int32)(unsafe.Add(a, uint32(b-20))) = l
	switch l - k {
	case 0:
		goto h
	case 1:
	case 2:
		goto i
	default:
		goto a
	}
	K = int64(*(*int32)(unsafe.Add(a, uint32(d)+56)))
	*(*int64)(unsafe.Add(a, uint32(b-16))) = K
	F = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(b-4))) = F
	G = *(*int32)(unsafe.Add(a, uint32(d)+60))
	H = Fn9499(m, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b-8))) = H
	goto a
h:
	J = int64(*(*int32)(unsafe.Add(a, uint32(d)+56)))
	*(*int64)(unsafe.Add(a, uint32(b-16))) = J
	goto a
i:
	E = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(b-16))) = E
	goto a
}
func Fn314(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var w, d, O, g, P, b, x, Q, R, S, l, y, h, z, T, U int32
	var A, i, V, W, n, o, p, q, X, r, e, B, Y, Z, aa, ab int32
	var j, ac, c, C, ad, ae, af, ag, ah, s, D, f, E, ai, aj, F int32
	var k, ak, al, am, an, G int32
	var H, t, I, ao, ap, J, K, u, aq, L, ar, v, N, as, at int64
	_ = X
	w = 0
	H = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	if H != 0 {
		goto d
	}
e:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if O != 0 {
		goto f
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	if ap != 1 {
		G = 0
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = int64(-9223372036854775807 - 1)
	V = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	return V
c:
	return G
g:
	J = *(*int64)(unsafe.Add(a, uint32(d)))
	if l1 < J {
		goto h
	}
	n = base.I32_wrap_i64(H) - 1
	K = *(*int64)(unsafe.Add(a, uint32(d+n<<3)))
	if l1 < K {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if ab != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = K
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(al+am-1))))
	G = ak + an*20
	goto c
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if d != 0 {
		goto g
	}
	goto e
f:
	*(*int64)(unsafe.Add(a, uint32(l2))) = int64(-9223372036854775807 - 1)
	g = 0
	P = m.G0
	b = P - 336
	m.G0 = b
	base.MemoryFill(m, b+8, g, int32(104))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	Q = *(*int32)(unsafe.Add(a, uint32(x)+36))
	if Q == g {
		goto k
	}
	Fn345(m, b+112, l1)
	a = m.M
	t = *(*int64)(unsafe.Add(a, uint32(b)+112))
	I = 1
	l = b + 8
	Fn320(m, l0, t-I, l)
	a = m.M
	Fn320(m, l0, t, l)
	a = m.M
	Fn320(m, l0, t+I, l)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(y) < 2 {
		i = g
		goto a
	}
	h = b - -64
	z = y - 1
l:
	ao = *(*int64)(unsafe.Add(a, uint32(h-40)))
	if l1 < ao {
		goto m
	}
	A = z - 1
	if A != 0 {
		h = h + 8
		z = A
		goto l
	}
	i = g
a:
	m.G0 = b + 336
	return i
k:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	S = *(*int32)(unsafe.Add(a, uint32(x)+40))
	i = R + S*20
	goto a
m:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	i = T + U*20
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = int64(-9223372036854775807 - 1)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	return W
i:
	if 2 <= uint32(n) {
		goto n
	}
	B = w
	L = J
o:
	*(*int64)(unsafe.Add(a, uint32(l2))) = L
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+B))))
	return Y + aa*20
n:
	o = w
	p = n
p:
	q = int32(uint32(o+p) >> 1)
	u = *(*int64)(unsafe.Add(a, uint32(d+q<<3)))
	X = base.B2i32(l1 < u)
	if l1 < u {
		goto q
	}
	r = p
r:
	if l1 < u {
		goto s
	}
	e = q
t:
	if 1 < uint32(r-e) {
		o = e
		p = r
		goto p
	}
	aq = *(*int64)(unsafe.Add(a, uint32(d+e<<3)))
	B = e
	L = aq
	goto o
q:
	r = q
	goto r
s:
	e = o
	goto t
j:
	j = 0
	ac = m.G0
	c = ac - 336
	m.G0 = c
	base.MemoryFill(m, c+8, j, int32(104))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	ad = *(*int32)(unsafe.Add(a, uint32(C)+36))
	if ad == j {
		goto u
	}
	Fn345(m, c+112, l1)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(c)+112))
	N = 1
	s = c + 8
	Fn320(m, l0, v-N, s)
	a = m.M
	Fn320(m, l0, v, s)
	a = m.M
	Fn320(m, l0, v+N, s)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(D) < 2 {
		k = j
		goto b
	}
	f = c - -64
	E = D - 1
v:
	as = *(*int64)(unsafe.Add(a, uint32(f-40)))
	if l1 < as {
		goto w
	}
	F = E - 1
	if F != 0 {
		f = f + 8
		E = F
		goto v
	}
	k = j
b:
	m.G0 = c + 336
	return k
u:
	if l2 != 0 {
		goto x
	}
y:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ah = *(*int32)(unsafe.Add(a, uint32(C)+40))
	k = ag + ah*20
	goto b
x:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ar = *(*int64)(unsafe.Add(a, uint32(ae+af<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ar
	goto y
w:
	if l2 != 0 {
		goto z
	}
A:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	k = ai + aj*20
	goto b
z:
	at = *(*int64)(unsafe.Add(a, uint32(f-48)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = at
	goto A
}
func Fn497(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, c, s, t, h, u, i, j, v, b, k, w, g, x, y, l int32
	var z, d, n, A, o, p, B, e, f, C, q, D int32
	r = m.G0
	c = r - 256
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto c
	}
	h = Fn15016(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, _consts[6]))
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 256
	return
c:
	Fn9528(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto b
	}
a:
	return
d:
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	if i == 0 {
		goto h
	}
	b = i
i:
	k = h
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g = base.I32_rem_s(w+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if x == g {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+g<<2))) = k
	l = Fn15016(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l != 0 {
		k = l
		goto j
	}
	goto e
h:
	j = Fn9519(m, 1, 72)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = j
	b = j
	goto i
k:
	y = base.I32_rem_s(base.I32_extend8_s(g+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	goto l
m:
	o = base.I32_rem_s(n+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = o
	p = *(*int32)(unsafe.Add(a, uint32(d+o<<2)))
	if p != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	n = *(*int32)(unsafe.Add(a, uint32(d)+68))
	A = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if n != A {
		goto m
	}
	goto g
n:
	Fn15022(m, p, c, 256)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = Fn28022(m, c)
	a = m.M
	f = Fn9490(m, e&-8+24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	q = f + 16
	if e != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(e+q))) = uint8(D)
	goto b
o:
	base.MemoryCopy(m, q, c, e)
	goto p
}
func Fn524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, A, c, B, C, f, D, E, F, G, H, b, I, J, K, L int32
	var n, e, N, O, o, k, p, l, P, q, r, s, t, u, v, Q int32
	var j, w, R, S, T, U, x, V, y, z, W, X, Y, g, h, i int32
	var Z, aa, ab int32
	_, _ = R, Z
	d = 0
	A = m.G0
	c = A - 4144
	m.G0 = c
	B = Fn447(m, l0, l1, c+48, l2, d, d, d, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		g = d
		h = d
		i = d
		goto b
	}
	f = Fn14348(m, c+48, 8623239)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	b = Fn16191(m, f, 0, G, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	if b == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	n = L
h:
	e = Fn16512(m, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if e != 0 {
		goto i
	}
j:
	if e != 0 {
		goto k
	}
	Fn446(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	g = b
	h = d
	i = f
b:
	Z = Fn14297(m, i)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn16515(m, g)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		m.G0 = c + 4144
		return h
	}
a:
	return 0
e:
	Fn446(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 48
	Fn8929(m, 0, 2, 8579680, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = d
	h = d
	i = 0
	goto b
f:
	Fn446(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 48
	Fn8929(m, 0, 2, 8579707, c+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = 0
	h = d
	i = f
	goto b
g:
	n = -1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 302
	goto j
k:
	if b == 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	o = O
m:
	if o != 0 {
		goto c
	}
n:
	if e == 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	y = V
p:
	if y != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 48
	z = 0
	Fn8929(m, z, 2, 8579652, c+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn16515(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = b
	h = z
	i = f
	goto b
l:
	o = -1
	goto m
c:
	k = 0
	if b == k {
		j = k
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p == 0 {
		j = k
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	q = 1
	r = p - q
	if r != 0 {
		goto r
	}
	u = q
	v = k
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u | base.B2i32(Q != 0)
	j = P
d:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if w != 0 {
		goto t
	}
u:
	Fn14251(m, j)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if b == 0 {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	x = U
w:
	if x != 0 {
		goto c
	}
	goto n
r:
	s = r << 2
	if s != 0 {
		goto x
	}
y:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = base.B2i32(t < 3)
	v = t - 1
	goto s
x:
	base.MemoryCopy(m, l, l+4, s)
	goto y
t:
	R = Fn16524(m, e, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto u
v:
	x = -1
	goto w
o:
	y = -1
	goto p
q:
	g = b
	h = e
	i = f
	goto b
}
func Fn528(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, w, d, b, x, y, g, p, z, A, e, q, B, h, C, D int32
	var r, E, i, F, G, s, j, H, I, t, J, k, K, L, u, N int32
	var O, l, n, v, P, Q, R, f, S, T, U, c int32
	o = 0
	w = m.G0
	d = w - 16
	m.G0 = d
	b = Fn16511(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
h:
	if b == 0 {
		c = o
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if y == 7 {
		goto i
	}
	j = Fn522(m, l0, d+15, 5, 0, 8501572)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if j == 0 {
		goto j
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if I == 0 {
		goto k
	}
	k = j
l:
	K = Fn16524(m, b, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K <= 0 {
		u = k
		goto c
	}
	c = b
b:
	m.G0 = d + 16
	return c
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 303
	goto h
d:
	Fn446(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = b
	goto b
c:
	Fn17095(m, u)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn446(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	l = 0
	if b == l {
		f = l
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n == 0 {
		f = l
		goto f
	}
	v = n - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = base.B2i32(P != 0) | base.B2i32(n < 3)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q+v<<2)))
	f = R
f:
	if f != 0 {
		goto m
	}
	Fn16515(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = o
	goto b
i:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if p == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	A = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e = A
	q = p
o:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if B != 0 {
		goto p
	}
q:
	s = q - 1
	if s != 0 {
		e = e + (z<<1&8 ^ 24)
		q = s
		goto o
	}
	c = b
	goto b
n:
	c = b
	goto b
p:
	h = Fn522(m, e, d+15, 5, 1, 8501572)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if h == 0 {
		goto r
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if D == 0 {
		goto s
	}
	i = h
t:
	F = Fn16524(m, b, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F <= 0 {
		u = i
		goto c
	}
	goto q
r:
	c = b
	goto b
s:
	r = Fn17096(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if r == 0 {
		goto d
	}
	i = r
	goto t
j:
	c = b
	goto b
k:
	t = Fn17096(m, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	k = t
	goto l
m:
	Fn17095(m, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, l, n, o, e, f, b, p, q, r, s, t, g, u, v int32
	var h, w, x, y, z, d, A, B, C, i, j, D, E, F int32
	var G int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if k == 118 {
		l = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
		e = l
	} else {
		n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
		o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
		e = n | o<<8
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	if f == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 80
	p = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r - s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(t)>>(uint(g)%32)) + g
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	h = 8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u | v<<(uint(h)%32)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w | x<<(uint(h)%32)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if y == 118 {
		z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
		d = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
		i = d
		j = d
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
		A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
		B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = A | B<<8
		C = *(*int32)(unsafe.Add(a, uint32(l2)))
		i = c + 10
		j = C - 11
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	G = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = -1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	E = m.T0[f].(func(*base.Module, int32, int32) int32)(m, b, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = G
	return E
}
func Fn879(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, J, b, o, K, p, L, q, N, r, s, t, u, O, v, P int32
	var c, w, Q, R, g, h, S, x, i, y, e, f, T, z, U, V int32
	var A, j, B, k, d, W, C, D, E, F, X, Y, Z, aa, l, G int32
	var ab, ac, H, ad, ae, af, I, ag, ah, ai int32
	_, _ = Q, ag
	n = 0
	J = m.G0
	b = J - 16
	m.G0 = b
	o = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != o {
		goto h
	}
	q = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 7 {
		goto i
	}
	r = q
	s = 9
	t = 6
	u = 1
j:
	Fn9530(m, s, u, 0, t, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
i:
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	c = *(*int32)(unsafe.Add(a, uint32(P)+92))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w == 0 {
		goto k
	}
	g = w
l:
	h = *(*int32)(unsafe.Add(a, uint32(v)+16))
	S = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = *(*int32)(unsafe.Add(a, uint32(h+(S|g)<<2)))
	if x == -1 {
		goto m
	}
	i = x + h
	y = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if y == c {
		k = i
		goto e
	}
	e = i
	f = y
n:
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if T != g {
		goto c
	}
	if f == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z != U {
		goto c
	}
	V = Fn28009(m, f+16, c+16, z)
	a = m.M
	if V == 0 {
		k = e
		goto e
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if A == -1 {
		goto o
	}
	j = A + h
	B = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if B != c {
		e = j
		f = B
		goto n
	}
	k = j
e:
	d = k
f:
	if d == 0 {
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if W != 6 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = E - 8
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if X != 0 {
		goto p
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	G = C + 16
	ab = Fn910(m, b+12, G, G+D, l, b+8, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto q
	}
g:
	Fn895(m, b+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	ae = *(*int32)(unsafe.Add(a, _consts[11]))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	I = 0
	ag = Fn10008(m, I, I, 8492287, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
h:
	p = 1
	Fn9529(m, p, p)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		r = n
		s = o
		t = n
		u = 0
		goto j
	}
a:
	return
r:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(F))) = ai
	*(*int32)(unsafe.Add(a, uint32(E-12))) = H
	goto b
k:
	Q = Fn11774(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = R
	goto l
m:
	d = 0
	goto f
o:
	d = 0
	goto f
p:
	Y = *(*int32)(unsafe.Add(a, _consts[11]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Fn10068(m, Z+16, 8784536)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 <= H {
		goto r
	}
	goto g
	goto g
}
func Fn956(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, s, i, t, g, u, j, c, d, v, k, w int32
	var l, e, f, x, n, y, h int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	q = Fn9565(m, p, 8702573, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != -1 {
		goto c
	}
d:
	m.G0 = b + 16
	return
a:
	return
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = 7
	t = base.I32_rem_s(s, i)
	g = base.I32_rem_u_s((t+8)&255, i)
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch u - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	h = 4
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	goto d
f:
	l = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[13])))
	e = Fn28022(m, l)
	a = m.M
	f = Fn9490(m, e&-8+24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	n = f + 16
	if e != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(e+n))) = uint8(y)
	h = 262
	goto b
e:
	j = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[12])))
	c = Fn28022(m, j)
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
	k = d + 16
	if c != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(c+k))) = uint8(w)
	h = 262
	goto b
i:
	base.MemoryCopy(m, k, j, c)
	goto j
g:
	base.MemoryCopy(m, n, l, e)
	goto h
}
func Fn1058(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, b, d, A, B, o, p, C, D, E, e, F, q, r, G, H int32
	var I, f, J, g, s, t, h, i, c, K, u, L, N, O, j, P int32
	var Q, v, k, w, l, x, n, y, R int32
	var S int64
	z = m.G0
	b = z - 16
	m.G0 = b
	d = 25639280
	A = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[15])) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	if B == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	if o != 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if q == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[15]))
	G = *(*int32)(unsafe.Add(a, _consts[16]))
	if r == G {
		goto e
	}
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	J = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = J + 16
a:
	g = l0 - 52
	s = b + 12
	if s != 0 {
		goto g
	}
	t = g + 24
h:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	if h != 0 {
		goto i
	}
	i = 0
j:
	if i != 0 {
		goto k
	}
l:
	y = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	R = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (R - y) >> 4
	m.G0 = b + 16
	return 0
c:
	p = *(*int32)(unsafe.Add(a, _consts[15]))
	C = *(*int32)(unsafe.Add(a, _consts[16]))
	if p == C {
		goto m
	}
	e = p
n:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	F = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = F + 16
	goto d
m:
	Fn11225(m, d)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, _consts[15]))
		e = E
		goto n
	}
b:
	return 0
e:
	Fn11225(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[15]))
	f = I
	goto f
g:
	t = s
	goto h
i:
	i = h + 8
	goto j
k:
	c = i
o:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if K != 0 {
		goto p
	}
q:
	v = b + 12
	if v != 0 {
		goto r
	}
	k = g + 24
s:
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if w == 0 {
		goto t
	}
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto u
	}
	x = 0
v:
	n = x
w:
	if n != 0 {
		c = n
		goto o
	}
	goto l
p:
	u = *(*int32)(unsafe.Add(a, _consts[15]))
	L = *(*int32)(unsafe.Add(a, _consts[16]))
	if u == L {
		goto x
	}
	j = u
y:
	S = *(*int64)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(j))) = S
	Q = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = Q + 16
	goto q
x:
	Fn11225(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[15]))
	j = O
	goto y
r:
	k = v
	goto s
t:
	n = 0
	goto w
u:
	x = l + 8
	goto v
}
func Fn1253(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, u, v, w, e, h, x, y, z, A, i, j, B, C, D int32
	var d, E, F, k, l, n, G, H, f, o, I, p, J, K, q, r int32
	var s, L, g, t int32
	c = m.G0
	b = c + -64
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + -5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	v = Fn9565(m, u, 8994828, c+-32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(e-16)))
	if h == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = *(*int32)(unsafe.Add(a, uint32(A)))
	j = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if j == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+20))
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if E != F {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(e-12)))
	o = *(*int32)(unsafe.Add(a, uint32(d)+40))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
	if I == 1 {
		goto g
	}
	if o != 2 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Fn12623(m, J, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = 0
h:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = q
c:
	if f == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	s = 2
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if L == s {
		goto i
	}
	g = 3
j:
	if uint32(g) < uint32(r) {
		goto k
	}
	t = g
l:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
b:
	m.G0 = b - -64
	return
a:
	return
d:
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	Fn11878(m, 0, 9036108, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
e:
	B = *(*int32)(unsafe.Add(a, uint32(i)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	Fn11878(m, 0, 9036108, c+-48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(e-12)))
	if k != 0 {
		goto m
	}
n:
	n = 9909848
o:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	Fn1206(m, 8, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
m:
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l != 0 {
		n = l
		goto o
	}
	goto n
g:
	p = 2
	if o != p {
		q = p
		goto h
	}
	goto c
i:
	g = s
	goto j
k:
	t = r
	goto l
}
func Fn1411(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, c, A, k, B, d, C, e, l, b, D, f, E, n, F, i int32
	var j, o, p, q, g, r, h, s, G, t, u, H, I, J, v, w int32
	var K, L, N, x, y, O, P, Q, R, S int32
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 1 {
		goto e
	}
	e = l0 + 48
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if l == 8 {
		goto f
	}
	t = l
g:
	if t&255 != 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = c + 32
	return
e:
	k = 1
	Fn9529(m, k, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto a
	}
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v-16)))
	if w == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(x-16)))
	if y == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if R == S {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
f:
	b = *(*int32)(unsafe.Add(a, _consts[17]))
	if b == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if f == b {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if E&1 != 0 {
		goto l
	}
	q = f
m:
	g = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = base.B2i32(g == b)
	if g == b {
		h = r
		goto d
	}
	if g != 0 {
		q = g
		goto m
	}
	h = r
d:
	s = h
n:
	if s != 0 {
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	t = G
	goto g
l:
	n = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if n == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+288))
	i = F
	j = n - 1
p:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	p = base.B2i32(o == b)
	if o == b {
		h = p
		goto d
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto p
	}
	h = p
	goto d
o:
	s = 0
	goto n
h:
	u = *(*int32)(unsafe.Add(a, _consts[17]))
	if u == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Fn9530(m, 4, 1, I+16, 0, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
q:
	Fn9530(m, 9, 1, 0, 19, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
i:
	K = *(*int32)(unsafe.Add(a, uint32(v)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	Fn11878(m, 0, 9036108, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto a
j:
	O = *(*int32)(unsafe.Add(a, uint32(x)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	Fn11878(m, 0, 9036108, c+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
}
func Fn1520(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, O, P, b, Q, g, d, R, v, S, n, o, w, x, y, h int32
	var z, i, A, j, e, T, B, U, p, q, C, D, E, k, F, l int32
	var G, H, I, f, r, s, t, V, W, X, Y, Z, c, J, aa, u int32
	var ab, K, ac, ad, ae, af, ag, ah, ai, aj, L, ak, al int32
	N = m.G0
	m.G0 = N - 32
	O = m.G0
	if O < 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn1540(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, _consts[18]))
	if g == d {
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if R&1 != 0 {
		goto i
	}
	y = g
j:
	h = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = base.B2i32(h == d)
	if h == d {
		i = z
		goto d
	}
	if h != 0 {
		y = h
		goto j
	}
	i = z
d:
	A = i
k:
	if A != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, _consts[17]))
	if j == e {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if T&1 != 0 {
		goto l
	}
	E = j
m:
	k = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = base.B2i32(k == e)
	if k == e {
		l = F
		goto e
	}
	if k != 0 {
		E = k
		goto m
	}
	l = F
e:
	G = l
n:
	if G == 0 {
		goto b
	}
c:
	H = l0 - 16
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(I)))
	if f == 0 {
		goto b
	}
	r = 0
	s = l0 - 12
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == r {
		c = r
		goto f
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(t)+24)))
	if V != 2 {
		c = r
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch W - 9 {
	case 0, 4:
		goto o
	default:
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c = Z
f:
	if c != 0 {
		goto p
	}
	J = 0
q:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+32))
	u = Fn1541(m, J, f, aa, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if u == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if K == ac {
		goto r
	}
s:
	Fn399(m, b, K)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn397(m, b, u, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ag == ah {
		goto g
	}
	Fn1513(m, H, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
g:
	if c == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = c
b:
	L = b + 16
	Fn11608(m, L, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = m.G0
	m.G0 = al + 32
	return L
h:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
i:
	v = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if v == 0 {
		goto t
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+288))
	n = S
	o = v - 1
u:
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	x = base.B2i32(w == d)
	if w == d {
		i = x
		goto d
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto u
	}
	i = x
	goto d
t:
	A = 0
	goto k
l:
	B = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if B == 0 {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+288))
	p = U
	q = B - 1
w:
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	D = base.B2i32(C == e)
	if C == e {
		l = D
		goto e
	}
	if q != 0 {
		p = p + 4
		q = q - 1
		goto w
	}
	l = D
	goto e
v:
	G = 0
	goto n
o:
	X = Fn1571(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = X
	goto f
p:
	J = c + 8
	goto q
r:
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	goto s
}
func Fn1530(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, C, b, D, j, d, E, k, e, l, n, o, h, p, q, r int32
	var s, t, u, F, v, f, G, w, H, x, I, J, K, y, L, c int32
	var N, g, z, O, A, P, Q, R, B, S, T, U, V int32
	i = l0 - 16
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn1533(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = l0 - 24
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	if d != 0 {
		goto c
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if k == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	if e == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	if l != 0 {
		goto e
	}
f:
	o = e + 32
	s = 0
	t = o
	u = o
g:
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	v = 0
	f = *(*int32)(unsafe.Add(a, uint32(e)+36))
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = Fn12471(m, v, G, v)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if x != 0 {
		goto h
	}
	y = 8527647
i:
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = Fn12496(m, F, 0, y, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 18
	g = b - 16
	z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if z == O {
		goto j
	}
k:
	Fn399(m, g, z)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn397(m, g, c, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	B = 12
	S = *(*int32)(unsafe.Add(a, uint32(l0-B)))
	T = *(*int32)(unsafe.Add(a, uint32(b-B)))
	if S == T {
		goto b
	}
	Fn1513(m, i, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	Fn11608(m, b, l0)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		return b
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b-24))) = d
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E + 1
	goto d
l:
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	p = 32
	q = e + p
	if h != 0 {
		goto m
	}
	r = q
n:
	s = h
	t = q
	u = r
	goto g
e:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		goto l
	}
	goto f
m:
	r = h + p
	goto n
h:
	I = Fn12689(m, x)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = I
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	y = K
	goto i
j:
	A = 12
	P = *(*int32)(unsafe.Add(a, uint32(l0-A)))
	*(*int32)(unsafe.Add(a, uint32(b-A))) = P
	goto k
}
func Fn1790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64) int32 {
	a := m.M
	var j, c, e, k, l, n, o, h, f, p, q, r, s, d int32
	var i, t, u, b, g int64
	_, _ = n, r
	j = m.G0
	c = j - 32
	m.G0 = c
	i = 4294967295
	if base.B2i32(18446744067267100673 < uint64(l4-i))&base.B2i32(18446744067267100674 <= uint64(l3-i)) == 0 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l4 == 0 {
		b = l3
		goto a
	}
	switch h&7 - 1 {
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
	default:
	}
	b = l3 & l4
a:
	f = 1
	g = b ^ base.I64_extend_i32_s(base.I32_extend8_s(h<<(uint(f)%32))>>7)
	if 4294967295 <= g {
		goto k
	}
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(g)
	d = 0
b:
	m.G0 = c + 32
	return d
c:
	e = 1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if k&e == 0 {
		d = e
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int64)(unsafe.Add(a, uint32(c))) = l3
	l = *(*int32)(unsafe.Add(a, _consts[19]))
	n = Fn27967(m, l, 9323933, c)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		d = e
		goto b
	}
l:
	return 0
j:
	u = base.I64_rem_s(l3, l4)
	b = u
	goto a
i:
	t = base.I64_div_s(l3, l4)
	b = t
	goto a
h:
	b = l3 * l4
	goto a
g:
	b = l3 - l4
	goto a
f:
	b = l3 + l4
	goto a
e:
	b = l3 ^ l4
	goto a
d:
	b = l3 | l4
	goto a
k:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if p&1 == 0 {
		d = f
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	q = *(*int32)(unsafe.Add(a, _consts[19]))
	r = Fn27967(m, q, 9323912, c+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto l
	}
	d = f
	goto b
}
func Fn1812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, q, r, g, h, e, i, s, t, c, j, k, l, u, n, b int32
	var d, v, w, x, y, z, A, B, o, C, f, D, E, F int32
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if r == 7 {
		goto f
	}
	Fn1808(m, l0, l1, l2, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	F = m.G0
	m.G0 = F + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h&32 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h | 32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if i != 0 {
		goto g
	}
	f = e
h:
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = D & -33
	goto b
g:
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c = t
	j = i
i:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	switch k {
	case 0:
		goto c
	default:
		n = k
		b = c
	case 10:
		goto j
	}
k:
	if n&255 == 7 {
		goto l
	}
	Fn1808(m, b, l1, l2, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	o = j - 1
	if o != 0 {
		c = c + (s<<1&8 ^ 24)
		j = o
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = C
	goto h
j:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	n = u
	b = l + 8
	goto k
l:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(v) < 2 {
		goto d
	}
	w = Fn11286(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if y&64 != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = z - 1
d:
	Fn1812(m, b, l1, l2, l3)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto c
	}
a:
	return
}
func Fn1967(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bb, d, bc, Z, bd, g, be, h, c, bf, bg, i, bh, aa, bi, B int32
	var C, ab, ac, ad, j, ae, k, af, bj, D, bk, bl, bm, E, bn, ag int32
	var bo, bp, ah, bq, br, ai, bs, b, aj, l, bt, bu, bv, ak, n, F int32
	var al, am, o, p, an, bw, bx, ao, ap, aq, ar, by, G, as, at, bz int32
	var au, q, H, bA, av, r, I, aw, bB, bC, J, ax, ay, bD, K, az int32
	var aA, aB, s, bE, bF, bG, aC, t, L, aD, aE, u, v, aF, bH, bI int32
	var aG, aH, aI, aJ, bJ, N, aK, aL, bK, aM, w, O, bL, aN, x, P int32
	var aO, bM, bN, Q, aP, aQ, bO, R, aR, aS, bP, aT, y, bQ, bR, aU int32
	var S, T, z, U, aV, bS, bT, aW, e, aX, aY, bU, bV, bW, bX, aZ int32
	var a0, bY, V, a1, a2, bZ, b0, a3, W, A, a4, f, a5, X, b1, a6 int32
	var b2, b3, b4, b5, b6, b7, b8, a7, a8, b9, Y, a9, ba, ca int32
	bb = m.G0
	d = bb - 16
	m.G0 = d
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bc != 2 {
		goto i
	}
	h = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[20]))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bf == 8 {
		goto j
	}
	D = c
k:
	if D == 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Fn9530(m, 3, 1, bl+16, 0, h)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return
i:
	Z = 2
	Fn9529(m, Z, Z)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	g = 0
	Fn9530(m, 1, g, g, g, g)
	a = m.M
	be = m.ExcPending
	if be == 0 {
		goto b
	}
a:
	return
c:
	E = l0 - -64
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bn == 4 {
		goto m
	}
	bo = Fn9553(m, E, d+12, 2)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = br
o:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	b = *(*int32)(unsafe.Add(a, uint32(bs-8)))
	switch ai - 1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
	Fn9538(m, 2, 9090897, 0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto b
j:
	if c == 0 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	if i == c {
		goto c
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bh&1 != 0 {
		goto s
	}
	ad = i
t:
	j = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ae = base.B2i32(j == c)
	if j == c {
		k = ae
		goto d
	}
	if j != 0 {
		ad = j
		goto t
	}
	k = ae
d:
	af = k
u:
	if af != 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, _consts[20]))
	D = bj
	goto k
s:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if aa == 0 {
		goto v
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)+288))
	B = bi
	C = aa - 1
w:
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	ac = base.B2i32(ab == c)
	if ab == c {
		k = ac
		goto d
	}
	if C != 0 {
		B = B + 4
		C = C - 1
		goto w
	}
	k = ac
	goto d
v:
	af = 0
	goto u
l:
	Fn9530(m, 9, 1, 0, 18, h)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
m:
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ag
	ai = ag
	goto o
n:
	ah = 0
	Fn9530(m, 9, 2, ah, ah, E)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
q:
	aT = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if bQ != 0 {
		goto x
	}
	if y < 2 {
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a3 = y
	W = b0
	A = aT
y:
	if 0 < W {
		goto z
	}
	Y = a3
	a9 = W
A:
	ba = A + 1
	ca = base.I32_div_s(Y, int32(2))
	if ba < ca {
		a3 = Y
		W = a9
		A = ba
		goto y
	}
f:
	goto e
r:
	aB = 0
	Fn2099(m, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if bE != 0 {
		goto B
	}
	if s <= 0 {
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = s
	w = bK
	O = aB
C:
	if 2 <= w {
		goto D
	}
	R = aM
	aR = w
E:
	aS = O + 1
	if aS < R {
		aM = R
		w = aR
		O = aS
		goto C
	}
g:
	goto e
p:
	aj = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if bt != 0 {
		goto F
	}
	if l <= 0 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	au = l
	q = bz
	H = aj
G:
	if 2 <= q {
		goto H
	}
	K = au
	az = q
I:
	aA = H + 1
	if aA < K {
		au = K
		q = az
		H = aA
		goto G
	}
h:
	goto e
F:
	if l <= 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	ak = l
	n = bu
	F = aj
J:
	if 2 <= n {
		goto K
	}
	G = ak
	as = n
L:
	at = F + 1
	if at < G {
		ak = G
		n = as
		F = at
		goto J
	}
	goto h
K:
	al = 2
	am = *(*int32)(unsafe.Add(a, uint32(bv+F<<(uint(al)%32))))
	o = am
	p = am + n<<(uint(al)%32) - 4
	an = 0
M:
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bx
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	ao = 4
	ap = 1
	aq = an + ap
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aq < ar>>(uint(ap)%32) {
		o = o + ao
		p = p - ao
		an = aq
		goto M
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = by
	as = ar
	goto L
H:
	bA = *(*int32)(unsafe.Add(a, uint32(b)))
	av = *(*int32)(unsafe.Add(a, uint32(bA+H<<2)))
	r = av + q - 1
	I = 0
N:
	aw = I + av
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(bC)
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(bB)
	J = 1
	ax = I + J
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ax < ay>>(uint(J)%32) {
		r = r - J
		I = ax
		goto N
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = bD
	az = ay
	goto I
B:
	if s <= 0 {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	aC = s
	t = bF
	L = aB
O:
	if 2 <= t {
		goto P
	}
	N = aC
	aK = t
Q:
	aL = L + 1
	if aL < N {
		aC = N
		t = aK
		L = aL
		goto O
	}
	goto g
P:
	aD = 2
	aE = *(*int32)(unsafe.Add(a, uint32(bG+L<<(uint(aD)%32))))
	u = aE
	v = aE + t<<(uint(aD)%32) - 4
	aF = 0
R:
	bH = *(*int32)(unsafe.Add(a, uint32(u)))
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bI
	*(*int32)(unsafe.Add(a, uint32(v))) = bH
	aG = 4
	aH = 1
	aI = aF + aH
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aI < aJ>>(uint(aH)%32) {
		u = u + aG
		v = v - aG
		aF = aI
		goto R
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = bJ
	aK = aJ
	goto Q
D:
	bL = *(*int32)(unsafe.Add(a, uint32(b)))
	aN = *(*int32)(unsafe.Add(a, uint32(bL+O<<2)))
	x = aN + w - 1
	P = 0
S:
	aO = P + aN
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(bN)
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bM)
	Q = 1
	aP = P + Q
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aP < aQ>>(uint(Q)%32) {
		x = x - Q
		P = aP
		goto S
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = bO
	aR = aQ
	goto E
x:
	if y < 2 {
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	S = y
	T = bR
	z = aT
T:
	if 0 < T {
		goto U
	}
	V = S
	a1 = T
V:
	a2 = z + 1
	bZ = base.I32_div_s(V, int32(2))
	if a2 < bZ {
		S = V
		T = a1
		z = a2
		goto T
	}
	goto f
U:
	U = 2
	aV = aU + (z^-1)<<(uint(U)%32)
	bS = *(*int32)(unsafe.Add(a, uint32(aV+S<<(uint(U)%32))))
	bT = *(*int32)(unsafe.Add(a, uint32(aU+z<<(uint(U)%32))))
	aW = 0
	e = aW
	aX = aW
W:
	aY = e + bT
	bU = *(*int32)(unsafe.Add(a, uint32(aY)))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(aV+bV<<2)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+e)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = bX
	*(*int32)(unsafe.Add(a, uint32(e+bS))) = bU
	aZ = aX + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aZ < a0 {
		e = e + 4
		aX = aZ
		goto W
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = bY
	a1 = a0
	goto V
z:
	a4 = (A ^ -1) << 2
	f = 0
X:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	X = 2
	b1 = *(*int32)(unsafe.Add(a, uint32(a5+A<<(uint(X)%32))))
	a6 = b1 + f
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(a5+b3<<(uint(X)%32)+a4)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4+f))))
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(b5)
	b6 = *(*int32)(unsafe.Add(a, uint32(b)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(b6+b7<<(uint(X)%32)+a4)))
	*(*uint8)(unsafe.Add(a, uint32(b8+f))) = uint8(b2)
	a7 = f + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a7 < a8 {
		f = a7
		goto X
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Y = b9
	a9 = a8
	goto A
}
func Fn1986(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, p, c, q, r, i, s, j, t, u, v, w, x, y, z, A int32
	var B, C, k, D, f, d, e, E, F, G, H, I, J, K, L, l int32
	var g, n, o, b int32
	h = 0
	p = m.G0
	c = p - 16
	m.G0 = c
	if l2 != 0 {
		goto e
	}
	y = Fn2052(m, l1+12, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 0 {
		b = h
		goto a
	}
	A = Fn2053(m, l1+4112, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == 0 {
		b = h
		goto a
	}
f:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[21])))
	if C != 0 {
		b = 1
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[23])))
	if 0 <= k {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[23]))) = -1
i:
	f = -1024
j:
	d = 0
	e = l1 + f
	E = Fn2052(m, e+1040, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 0 {
		b = d
		goto a
	}
	G = Fn2052(m, e+2064, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G == 0 {
		b = d
		goto a
	}
	I = Fn2052(m, e+3088, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == 0 {
		b = d
		goto a
	}
	if l2 != 0 {
		goto k
	}
d:
	l = f + 4
	if l != 0 {
		f = l
		goto j
	}
	g = 1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n <= 0 {
		b = g
		goto a
	}
	o = n << 2
	if o == 0 {
		b = g
		goto a
	}
	base.MemoryFill(m, l1+3088, int32(0), o)
	b = g
a:
	m.G0 = c + 16
	return b
e:
	q = Fn2052(m, c+12, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[21])))
	if i != s {
		goto c
	}
	if i == 0 {
		goto l
	}
m:
	w = Fn2055(m, l1+4112, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		goto f
	}
c:
	b = 0
	goto a
b:
	return 0
l:
	j = l1 + 12
	t = Fn2053(m, j, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 256 < v {
		goto c
	}
	goto m
g:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k < D {
		goto i
	}
	goto h
k:
	K = Fn2052(m, e+7224, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		b = d
		goto a
	}
	goto d
	goto d
}
func Fn2117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, w, e, p, b, c, i, j, f, x, y, z, q, A, r, B int32
	var s, C, t, l, d, g, k, u, n, h, v int32
	o = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	if w != o {
		return l2<<8 + l1<<16 + l3 + l4<<24
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < e {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	n = e
e:
	h = l0 + n<<2
	*(*int32)(unsafe.Add(a, uint32(h+1040))) = l2
	*(*int32)(unsafe.Add(a, uint32(h+16))) = l1
	*(*int32)(unsafe.Add(a, uint32(h+2064))) = l3
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24]))) = l4
	*(*int32)(unsafe.Add(a, uint32(h+3088))) = 0
	return n
b:
	return v
c:
	p = -1
	b = l0 + 6200
	c = o
	i = p
	j = p
	f = 260100
f:
	x = *(*int32)(unsafe.Add(a, uint32(b-3112)))
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23])))
	if c == y {
		d = i
		g = j
		k = f
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b-5160)))
	q = z - l2
	A = *(*int32)(unsafe.Add(a, uint32(b-6184)))
	r = A - l1
	B = *(*int32)(unsafe.Add(a, uint32(b-4136)))
	s = B - l3
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	t = C - l4
	l = q*q + r*r + s*s + t*t
	if f <= l {
		d = i
		g = j
		k = f
		goto a
	}
	if l != 0 {
		d = i
		g = c
		k = l
		goto a
	}
	v = c
	goto b
h:
	if d != -1 {
		n = d
		goto e
	}
	if e == 256 {
		v = g
		goto b
	}
	goto d
a:
	u = c + 1
	if e != u {
		b = b + 4
		c = u
		i = d
		j = g
		f = k
		goto f
	}
	goto h
g:
	d = c
	g = j
	k = f
	goto a
}
func Fn2407(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, e, o, f, p, q, c, r, s, t, u, i, h, v, b, w int32
	var j, x, g, k, y, l, z, d int32
	var A, B, C, D, E int64
	n = m.G0
	e = n - 16
	m.G0 = e
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if o == 6 {
		goto c
	}
	c = Fn11650(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = Fn2369(m, c+16, s, e+12)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 < i {
		goto e
	}
	g = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k&64 != 0 {
		d = g
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	l = y - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		d = g
		goto a
	}
	if k&128 != 0 {
		goto g
	}
	Fn9443(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	d = g
a:
	m.G0 = e + 16
	return d
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if p&64 != 0 {
		d = f
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
	d = f
	goto a
b:
	return 0
d:
	d = 0
	goto a
e:
	h = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn2376(m, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	b = Fn9469(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(j)
	A = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	x = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 188978561024
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	g = j
	goto f
g:
	Fn28045(m, c)
	a = m.M
	d = g
	goto a
}
func Fn2479(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, c, s, t, u, v, e, w, x, y, i, f, j, z, A, g int32
	var k, l, n, B, C, D, E, F, o, G, h, b, H, I, J, K int32
	var L, N, O, P, p, d, Q, R, S, T, q int32
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto e
	}
	Fn2376(m, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = m.G0
	e = v - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	w = Fn26253(m, e+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint16)(unsafe.Add(a, _consts[32])))
	m.G0 = e + 16
	if w != 0 {
		goto f
	}
	i = 0
g:
	f = i & 65535
	j = Fn11264(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	Fn11270(m, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	g = 0
h:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	l = g & 65535
	n = c + 12
	B = Fn26253(m, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		h = k
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(l) < uint32(D-1) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 8
	h = 0
d:
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < b {
		goto j
	}
	Fn9597(m, l1, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	q = g + 1
	if uint32(q&65535) < uint32(f) {
		g = q
		goto h
	}
c:
	m.G0 = c + 16
	return
e:
	Fn9528(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto c
	}
a:
	return
f:
	i = y - 1
	goto g
i:
	E = *(*int32)(unsafe.Add(a, _consts[33]))
	F = *(*int32)(unsafe.Add(a, _consts[34]))
	o = 1
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F+l<<(uint(o)%32)))))
	h = E + G<<(uint(o)%32)
	goto d
j:
	if uint32(b) <= 31 {
		goto k
	}
	if uint32(b+128) <= 8 {
		goto l
	}
	if uint32(b-65536) <= 34 {
		goto m
	}
	if uint32(b-65792) <= 32 {
		goto n
	}
	if uint32(b-66048) <= 13 {
		goto o
	}
	if uint32(b-66304) <= 21 {
		goto p
	}
	if uint32(b-66560) <= 8 {
		goto q
	}
	if b&-2 == 66816 {
		goto r
	}
	p = 9007263
s:
	d = p
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn2456(m, 0, b, 8577432, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11322(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
k:
	H = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[35])))
	d = H
	goto b
l:
	I = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[36])))
	d = I
	goto b
m:
	J = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[37])))
	d = J
	goto b
n:
	K = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[38])))
	d = K
	goto b
o:
	L = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[39])))
	d = L
	goto b
p:
	N = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[40])))
	d = N
	goto b
q:
	O = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[41])))
	d = O
	goto b
r:
	P = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[42])))
	p = P
	goto s
}
func Fn2486(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, e, h, r, s, t, f, i, j, c, u, g, k int32
	var v, w, d, l, x, y, n, z int32
	o = m.G0
	b = o - 32
	m.G0 = b
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch p - 1 {
	case 0:
		goto a
	default:
	case 3:
		goto d
	case 5:
		goto e
	case 6:
		goto f
	}
	Fn2456(m, l2, 1, 8601964, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	return
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if k == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	w = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d = w
	l = k
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if x != 0 {
		goto h
	}
c:
	n = l - 1
	if n != 0 {
		d = d + (v<<1&8 ^ 24)
		l = n
		goto g
	}
	goto a
e:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = t - f
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if i < c {
		goto i
	}
	if c != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = c + f
	goto a
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = q - e
	if !(h <= 0) {
		s = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = e + 1
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(s)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	Fn2456(m, l2, 15, 8840187, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto a
	}
b:
	return
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn2456(m, l2, 15, 8840187, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
j:
	base.MemoryCopy(m, f, j+16, c)
	goto k
h:
	Fn2486(m, d, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn2851(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, c, q, r, g, h, i, s, f, t, d, u int32
	var e, v, j, w, k int32
	l = m.G0
	b = l - 16
	m.G0 = b
	Fn2376(m, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn2852(m, l0, b+12)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != -1 {
		goto b
	}
	k = 1
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	m.G0 = b + 16
	return
a:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(c) <= 127 {
		goto d
	}
	if uint32(c) <= 2047 {
		goto e
	}
	if uint32(c) <= 65535 {
		goto f
	}
	r = int32(uint32(c)>>12)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(r)
	g = b + 9
	h = int32(uint32(c)>>18) | -16
	i = 3
g:
	s = int32(uint32(c)>>6)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(h)
	f = i
h:
	t = c&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b+7+f))) = uint8(t)
	d = f + 1
i:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(d+(b+7)))) = uint8(u)
	e = Fn9464(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	j = e + 16
	if d != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(w)
	k = 262
	goto c
d:
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(c)
	d = 1
	goto i
e:
	q = int32(uint32(c)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(q)
	f = 1
	goto h
f:
	g = b + 8
	h = int32(uint32(c)>>12) | -32
	i = 2
	goto g
j:
	base.MemoryCopy(m, j, b+7, d)
	goto k
}
func Fn3001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, p, f, y, g, z, A, h, i, q, r, s, b, c, d, B int32
	var C, t, D, E, u, F, G, v, H, I, j, k, l, n, w, J int32
	var K, o, x, L, N int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(-2-l3) < uint32(e) {
		goto a
	}
	p = l3 + e + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(f-4)))
	if uint32(y) < uint32(p) {
		goto c
	}
	h = e
	i = f
d:
	q = h + i
	if l3 == 0 {
		goto b
	}
	r = l3 & 3
	s = 0
	if 4 <= uint32(l3) {
		goto e
	}
	k = s
f:
	l = l2 + k
	n = i + (k + h)
	w = r
g:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[43]))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(K)
	o = 1
	x = w - o
	if x != 0 {
		l = l + o
		n = n + o
		w = x
		goto g
	}
b:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+q))) = uint8(L)
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N + l3
a:
	return
c:
	g = Fn2988(m, l1, f, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = A
	i = g
	goto d
h:
	return
e:
	b = s
i:
	c = b + q
	d = l2 + b
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[43]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
	t = 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d+t))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[43]))))
	*(*uint8)(unsafe.Add(a, uint32(c+t))) = uint8(E)
	u = 2
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d+u))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[43]))))
	*(*uint8)(unsafe.Add(a, uint32(c+u))) = uint8(G)
	v = 3
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d+v))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[43]))))
	*(*uint8)(unsafe.Add(a, uint32(c+v))) = uint8(I)
	j = b + 4
	if l3&-4 != j {
		b = j
		goto i
	}
	if r == 0 {
		goto b
	}
	k = j
	goto f
}
func Fn3525(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, h, i, C, D, E, F, G, j, k, H, d, l, n, I int32
	var J, o, K, e, L, p, q, r, N, O, P, Q, f, s, t, R int32
	var S, u, T, g, U, v, w, x, V, W, X, Y, y, z, Z, b int32
	var c, aa int32
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	switch h - 1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	switch h - 161 {
	case 0:
		goto h
	default:
	case 12:
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = z - 1
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = Z
j:
	b = 1
a:
	c = b
b:
	aa = m.G0
	m.G0 = aa + 32
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if s == 0 {
		goto k
	}
	t = s - 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R+t<<2)))
	u = S
l:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = T
	g = 1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(U)+136))
	if v == 0 {
		b = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if w == 0 {
		b = g
		goto a
	}
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0, u)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = x
	if x == 0 {
		b = g
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if W == 0 {
		goto m
	}
n:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(Y)+144)) = 3
	c = 1
	goto b
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l == 0 {
		goto o
	}
	n = l - 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(I+n<<2)))
	o = J
p:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = K
	e = 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(L)+136))
	if p == 0 {
		b = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		b = e
		goto a
	}
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = r
	if r == 0 {
		b = e
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if O == 0 {
		goto q
	}
r:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(Q)+144)) = 3
	c = 1
	goto b
f:
	Fn3472(m, l0, l1, 28)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = k - 1
s:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = H
	c = 0
	goto b
g:
	i = Fn3479(m, l0, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = i
	if i == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if D == 0 {
		goto t
	}
u:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+144)) = 3
	c = 1
	goto b
c:
	return 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto u
o:
	o = 0
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto r
k:
	u = 0
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto n
	goto d
}
func Fn3671(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, g, C, e, j, D, k, l, E, F, c, d, n, h, o, p int32
	var q, G, r, s, t, u, v, w, x, H, I, f, i, J, K, L int32
	var y, N, O, z, P, Q, A, R, S, B int32
	b = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(g) {
		goto f
	}
	if g == 0 {
		goto g
	}
	e = l0 + 48
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if j != 6 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	c = b
	d = F
c:
	n = 0
	if g != 2 {
		f = n
		goto b
	}
	h = l0 - -64
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if o == 6 {
		goto i
	}
	if o == 1 {
		f = n
		goto b
	}
	p = 2
	q = Fn9547(m, h, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if q != 0 {
		f = q
		goto b
	}
	r = h
	s = p
	t = 5
j:
	u = r
	v = t
	w = s
	x = 9
k:
	Fn9530(m, x, w, 0, v, u)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
d:
	return
e:
	A = 0
	Fn8929(m, A, 8192, 8910538, A)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[44]))
	if S != 0 {
		goto l
	}
	B = 3
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	goto d
g:
	P = Fn3621(m, 0, 2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto d
	}
	goto e
b:
	i = Fn3621(m, f, 2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if i == 0 {
		goto d
	}
	if c != 0 {
		goto n
	}
	if d == 0 {
		goto e
	}
	N = Fn3673(m, d, i)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto o
	}
	z = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	return
i:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	f = I
	goto b
f:
	Fn9529(m, 0, 2)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		u = b
		v = 0
		w = b
		x = 1
		goto k
	}
a:
	return
h:
	switch j - 1 {
	case 0:
		c = b
		d = b
		goto c
	default:
	case 6:
		goto q
	}
	k = 1
	l = Fn9547(m, e, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l != 0 {
		c = b
		d = l
		goto c
	}
	r = e
	s = k
	t = 27
	goto j
q:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	c = D
	d = b
	goto c
n:
	K = Fn3672(m, c, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto r
	}
	y = 2
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	return
r:
	y = 3
	goto s
o:
	z = 3
	goto p
l:
	B = 2
	goto m
}
func Fn3793(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, k, l, b, c, n, o, p, i, q, r, s, t, j, d, e int32
	var f, u, v, w, x, y, z, g, A int32
	_, _, _ = s, u, y
	h = 0
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < h {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if b != 0 {
		goto h
	}
	if l0 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
c:
	g = 0
d:
	A = m.G0
	m.G0 = A + 32
	return g
g:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2767
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = f
	u = Fn3794(m, d, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2768
	if l0 != 0 {
		goto c
	}
	if e != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, 0, w)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	g = 0
	goto d
f:
	d = j
	e = 1
	f = 0
	goto a
h:
	if uint32(b-65377) <= 62 {
		goto j
	}
	i = b
k:
	d = i
	e = h
	f = l0
	goto a
j:
	c = b - 65376
	if 62 < uint32(l0-65377) {
		goto b
	}
	if l0 == 65438 {
		goto l
	}
	if l0 != 65439 {
		goto b
	}
	if !(4 < uint32(b-65418)) {
		o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))))
		j = o + 12290
		goto f
	}
b:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))))
	i = p | 12288
	goto k
l:
	if base.B2i32(4 < uint32(b-65418))&base.B2i32(15 <= uint32(b-65398)) == 0 {
		goto m
	}
	if c != 19 {
		goto b
	}
	d = 12532
	e = 1
	f = 0
	goto a
m:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))))
	j = n + 12289
	goto f
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, 0, q)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		g = 0
		goto d
	}
e:
	return 0
}
func Fn3912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, g, q, j, b, k, h, r, l, i, c, e, s, o, t, d int32
	var f, u, p, v, w, x, y, z, A, B int32
	n = l0 + l1
	if l1 == 0 {
		b = n
		goto a
	}
	g = n
d:
	q = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if -65 < q {
		b = g
		goto a
	}
	j = g - 1
	if uint32(l0) < uint32(j) {
		g = j
		goto d
	}
	b = j
a:
	k = l2 + b
	if uint32(k) < uint32(l3) {
		goto e
	}
	d = l3 - b
	if 2 <= uint32(d) {
		goto f
	}
	if l3 == b {
		goto g
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	y = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[46])))
	return y
h:
	if i == b {
		goto i
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	B = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[46])))
	return B
e:
	if l2 == 0 {
		i = k
		goto b
	}
	h = k
j:
	r = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if -65 < r {
		i = h
		goto b
	}
	l = h - 1
	if uint32(b) < uint32(l) {
		h = l
		goto j
	}
	i = l
b:
	c = i - b
	if uint32(c) < 2 {
		goto h
	}
	e = Fn9493(m, c, 1, 24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	o = e + 16
	if c != 0 {
		goto k
	}
l:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(t)
	return e
c:
	return 0
k:
	base.MemoryCopy(m, o, b, c)
	goto l
f:
	f = Fn9493(m, d, 1, 24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	p = f + 16
	if d != 0 {
		goto m
	}
n:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(d+p))) = uint8(v)
	return f
m:
	base.MemoryCopy(m, p, b, d)
	goto n
g:
	w = *(*int32)(unsafe.Add(a, _consts[47]))
	return w
i:
	z = *(*int32)(unsafe.Add(a, _consts[47]))
	return z
}
func Fn3966(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, n, o, p, c, d, q, r, e, f, s, t, g, h, u, v int32
	var i, j, w, x, k, l, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if n&64 == 0 {
		goto b
	}
c:
	Fn9602(m, l0, 8827883, 4, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c != 0 {
		goto d
	}
	d = 9357320
e:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	Fn9604(m, l0, 8823882, 7, d, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if e != 0 {
		goto f
	}
	f = 9357320
g:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	Fn9604(m, l0, 8838654, 5, f, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if g != 0 {
		goto h
	}
	h = 9357320
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	Fn9604(m, l0, 8837780, 8, h, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i != 0 {
		goto j
	}
	j = 9357320
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	Fn9604(m, l0, 8771839, 3, j, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if k != 0 {
		goto l
	}
	l = 9357320
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	Fn9604(m, l0, 8994167, 2, l, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn9603(m, l0, 8746615, 7, 8771839)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn9600(m, l0, 8735937, 10, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Fn9600(m, l0, 8738019, 6, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	Fn9600(m, l0, 8594400, 9, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	Fn9600(m, l0, 8537559, 5, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	Fn9600(m, l0, 8815075, 4, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	Fn9600(m, l0, 8533055, 8, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 1
	goto c
a:
	return
d:
	d = c
	goto e
f:
	f = e
	goto g
h:
	h = g
	goto i
j:
	j = i
	goto k
l:
	l = k
	goto m
}
func Fn3968(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, l, n, o, g, p, q, h, r, i, s, t, e, f, u int32
	var v, w, x, y, z, A, d, B, C, D, E, j, F, G, H, k int32
	var I, J, K int32
	c = m.G0
	b = c + -64
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + -8
	if n == 8 {
		goto c
	}
	g = 0
d:
	p = Fn9566(m, l, g, 8719932, c+-32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if h < 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(x) <= 1 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+60))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C <= h {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	H = *(*int32)(unsafe.Add(a, uint32(d)+84))
	k = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if k == 0 {
		goto i
	}
	Fn9576(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn3966(m, l1, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
c:
	g = l0 + 16
	goto d
a:
	return
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if r == 8 {
		goto j
	}
	i = 2
k:
	Fn9538(m, i, 9212670, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
j:
	i = 1
	goto k
f:
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	Fn11878(m, 0, 8916315, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	Fn11878(m, 0, 8895217, c+-48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
h:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if E == 8 {
		goto l
	}
	j = 2
m:
	Fn9538(m, j, 8482156, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
l:
	j = 1
	goto m
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn3989(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, f, q, r, s, d, e, t, u, v, w, x int32
	var y, z, c, g, A, B, C, D, E, h, F, G, H, I, i, J int32
	var K, L, N, j, O, P, Q, R, k, S, T, U, V, W int32
	l = m.G0
	b = l - 48
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if o == 8 {
		goto d
	}
	f = 0
e:
	q = Fn9566(m, n, f, 9069318, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(w) <= 1 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+28))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 48
	return
d:
	f = l0 + 16
	goto e
a:
	return
f:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	Fn11878(m, 0, 8916315, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
h:
	E = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if E&1 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+108))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(i)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+116))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(j)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+108))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+112))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn4099(m, L, Q, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4613(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, c, B, o, C, d, D, e, b, E, F, f, G, p, H, i int32
	var j, q, r, s, g, t, h, u, I, k, J, K, L, l, N, O int32
	var P, Q, v, R, w, n, x, S, y, T, z, U int32
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 2 {
		goto f
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[51]))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 8 {
		goto g
	}
	k = b
h:
	if k == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn9530(m, 3, 1, K+16, 0, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
f:
	o = 2
	Fn9529(m, o, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto b
	}
a:
	return
c:
	l = l0 - -64
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if N == 4 {
		goto j
	}
	P = Fn9553(m, l, c+12, 2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto e
	}
	v = 0
	Fn9530(m, 9, 2, v, v, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
g:
	if b == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if f == b {
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if G&1 != 0 {
		goto k
	}
	s = f
l:
	g = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = base.B2i32(g == b)
	if g == b {
		h = t
		goto d
	}
	if g != 0 {
		s = g
		goto l
	}
	h = t
d:
	u = h
m:
	if u != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[51]))
	k = I
	goto h
k:
	p = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if p == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+288))
	i = H
	j = p - 1
o:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = base.B2i32(q == b)
	if q == b {
		h = r
		goto d
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto o
	}
	h = r
	goto d
n:
	u = 0
	goto m
i:
	Fn9530(m, 9, 1, 0, 18, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, uint32(w-12)))
	if n == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= y {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	goto e
p:
	x = 0
	Fn11878(m, x, 8916769, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
s:
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(w-8))) = U
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
q:
	if n == 0 {
		goto t
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	z = T
u:
	if y < z {
		goto s
	}
	goto r
t:
	z = 0
	goto u
}
func Fn4788(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, p, q, r, s, t, d, u, v, w, e, h, x, i, y int32
	var z, A, j, B, C, f, k, D, l, E, g, F, n, G, H, c int32
	_ = B
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	p = Fn8040(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	Fn8035(m, b, l1, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8042(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	d = -1
	u = *(*int32)(unsafe.Add(a, _consts[52]))
	if u != 0 {
		c = d
		goto a
	}
	Fn4817(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[52]))
	if w != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if n&65280 != 0 {
		goto e
	}
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = H
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	return 0
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if h&64 != 0 {
		c = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	i = x - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if i != 0 {
		c = d
		goto a
	}
	if h&128 != 0 {
		goto g
	}
	Fn9443(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	c = d
	goto a
g:
	Fn28045(m, e)
	a = m.M
	c = d
	goto a
d:
	A = *(*int32)(unsafe.Add(a, _consts[53]))
	j = 0
	B = Fn10008(m, A, j, 9257167, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if k&64 != 0 {
		c = d
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	l = D - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	if l != 0 {
		c = d
		goto a
	}
	if k&128 != 0 {
		goto h
	}
	Fn9443(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	c = d
	goto a
h:
	Fn28045(m, f)
	a = m.M
	c = d
	goto a
e:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
	goto f
}
func Fn4834(m *base.Module) {
	a := m.M
	var o, b, d, p, q, r, s, e, t, f, u, v, w, g, x, h int32
	var y, c, i, z, j, A, B, C, D, k, l, n int32
	o = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if o == 0 {
		goto b
	}
c:
	return
b:
	*(*int64)(unsafe.Add(a, _consts[55])) = 0
	b = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = b
	d = 25637252
	p = Fn11258(m, d, 9189791, 3)
	a = m.M
	*(*uint8)(unsafe.Add(a, _consts[57])) = uint8(base.B2i32(p != b))
	q = Fn11258(m, d, 8993153, 4)
	a = m.M
	r = 1
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(r)
	*(*uint8)(unsafe.Add(a, _consts[58])) = uint8(base.B2i32(q != b))
	*(*uint16)(unsafe.Add(a, _consts[59])) = uint16(b)
	Fn11260(m, 25547364, 5, 3680, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	Fn11260(m, 25547320, 5, e, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	Fn11260(m, 25547412, 5, f, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if v == 1 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(a, _consts[61])) = 0
	n = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = n
	*(*uint8)(unsafe.Add(a, _consts[63])) = uint8(n)
	goto c
a:
	return
d:
	w = *(*int32)(unsafe.Add(a, _consts[64]))
	g = Fn9498(m, w, 12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[65]))
	if h != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, _consts[66])) = g
	goto e
f:
	y = *(*int32)(unsafe.Add(a, _consts[67]))
	c = y
	i = h * 24
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if z != 0 {
		goto i
	}
j:
	k = 24
	l = i - k
	if l != 0 {
		c = c + k
		i = l
		goto h
	}
	goto g
i:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(j)+60))
	B = Fn9498(m, A, 8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)+224))
	*(*int32)(unsafe.Add(a, uint32(g+D*12)+8)) = B
	goto j
}
func Fn4842(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, A, c, q, j, r, k, l, B, s, C, d, D, E, g, F int32
	var n, G, H, I, J, K, L, N, O, t, u, P, Q, R, h, e int32
	var S, T, v, w, o, U, i, V, f, W, X, x, y, z, Y, b int32
	_ = Q
	p = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	q = *(*int32)(unsafe.Add(a, _consts[68]))
	if q != 0 {
		d = q
		goto c
	}
	j = 0
	r = *(*int32)(unsafe.Add(a, _consts[69]))
	if r == j {
		d = j
		goto c
	}
	k = r
d:
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l != 0 {
		goto e
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if s != 0 {
		k = s
		goto d
	}
	d = j
c:
	if d == 0 {
		goto g
	}
	g = d + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = 0
	G = Fn4832(m, g, F, l0, n, 8, n, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G == 0 {
		b = p
		goto a
	}
	I = Fn9960(m, 9006436, 24)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == 0 {
		goto h
	}
	N = Fn8912(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N != 0 {
		b = -1
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	u = Fn9269(m, g, 8992232, 26, c+12, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if u == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w != 0 {
		goto j
	}
	o = d
k:
	U = *(*int32)(unsafe.Add(a, uint32(o)+12))
	i = Fn4836(m, u, o+16, U, l0, 0, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 0 {
		b = i
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if W&64 != 0 {
		b = i
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	x = X - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		b = i
		goto a
	}
	y = f
	z = i
l:
	Fn9443(m, y)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	b = z
a:
	m.G0 = c + 16
	return b
m:
	C = *(*int32)(unsafe.Add(a, uint32(l)+104))
	d = C
	goto c
e:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if B != 1 {
		goto m
	}
	goto f
g:
	D = Fn9499(m, 8645455)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = D
		b = -1
		goto a
	}
b:
	return 0
h:
	K = Fn9499(m, 8621447)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	b = -1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	Q = Fn11852(m, l1, 0, 9280592, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	h = -1
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		b = h
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if S&64 != 0 {
		b = h
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	v = T - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v == 0 {
		y = e
		z = h
		goto l
	}
	b = h
	goto a
j:
	o = w
	goto k
}
func Fn5010(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, v, w, x, d, y, z, f, e int32
	var A, h, c, i int32
	var B, C, D, E, j, g, k, l, n int64
	o = m.G0
	b = o - 192
	m.G0 = b
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if p == 0 {
		goto d
	}
e:
	if l2 != 0 {
		goto f
	}
g:
	m.G0 = b + 192
	return
d:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+139)) = uint8(q)
h:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+139)))
	if r != 0 {
		goto c
	}
	s = Fn4940(m, b+160, 32, b, 128)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+184))
	g = B
i:
	k = *(*int64)(unsafe.Add(a, uint32(b)+176))
	l = *(*int64)(unsafe.Add(a, uint32(b)+168))
	n = *(*int64)(unsafe.Add(a, uint32(b)+160))
	if n != 0 {
		goto b
	}
	if l != 0 {
		goto b
	}
	if k != 0 {
		goto b
	}
	if g == 0 {
		goto h
	}
b:
	d = l0 + 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = n
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(y)
	goto e
c:
	C = Fn4980(m, b+139)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	D = Fn4980(m, b+139)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	E = Fn4980(m, b+139)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	j = Fn4980(m, b+139)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
		g = j
		goto i
	}
a:
	return
f:
	z = *(*int32)(unsafe.Add(a, _consts[70]))
	f = l1
	e = l2
j:
	m.T0[z].(func(*base.Module, int32, int32))(m, b, l0+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = 8
	if uint32(h) <= uint32(e) {
		goto k
	}
	c = e
l:
	if c != 0 {
		goto m
	}
n:
	i = e - c
	if i != 0 {
		f = c + f
		e = i
		goto j
	}
	goto g
k:
	c = h
	goto l
m:
	base.MemoryCopy(m, f, b, c)
	goto n
}
func Fn5013(m *base.Module, l0 int32) {
	a := m.M
	var b, t, g, u, c, v, i, h, j, w, d, k, x, l, y, n int32
	var z, e, o, A, p, B, C, D, q, E, f, r, F, s, G, H int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b != 0 {
		goto e
	}
f:
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if r&64 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	s = F - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto a
	}
	if r&128 != 0 {
		goto i
	}
	Fn9443(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
a:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn28045(m, H)
	a = m.M
	Fn28045(m, b)
	a = m.M
	goto f
g:
	g = 0
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = u + g*24
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if v != 0 {
		goto k
	}
l:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o&64 != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	p = A - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		goto c
	}
	if o&128 != 0 {
		goto m
	}
	Fn9443(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
c:
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn28045(m, C)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn28045(m, D)
	a = m.M
	q = g + 1
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(q) < uint32(E) {
		g = q
		goto j
	}
	goto h
k:
	i = 0
	h = i
	j = i
n:
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = *(*int32)(unsafe.Add(a, uint32(w+h)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k&64 != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	l = x - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto d
	}
	if k&128 != 0 {
		goto o
	}
	Fn9443(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
d:
	n = j + 1
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(n) < uint32(z) {
		h = h + 8
		j = n
		goto n
	}
	goto l
o:
	Fn28045(m, d)
	a = m.M
	goto d
b:
	return
m:
	Fn28045(m, e)
	a = m.M
	goto c
i:
	Fn28045(m, f)
	a = m.M
	goto a
}
func Fn5017(m *base.Module, l0 int32) {
	a := m.M
	var i, b, j, c, d, k, l, n, o, e, p, q, f, r, s, t int32
	var g, h, u, v, w, x, y, z, A, B, C, D int32
	_, _, _, _, _, _, _ = k, n, p, r, u, w, A
	i = m.G0
	b = i - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	switch j - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = t + 16
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	w = Fn11852(m, b+76, 0, 8413273, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, _consts[71]))
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	A = Fn9987(m, y, z, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9443(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.G0 = b + 80
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if e != 0 {
		goto f
	}
	f = 0
	r = Fn11852(m, b+76, f, 8794116, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if d != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	n = Fn11852(m, b+76, 0, 8890427, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d + 16
	k = Fn11852(m, b+76, 0, 9266026, b+48)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e + 16
	p = Fn11852(m, b+76, 0, 9265428, b - -64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	u = Fn11852(m, b+76, 0, 8413224, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, z, b, A, g, B, e, C, D, h, i, E, j, f, F, G int32
	var k, l, H, n, o, p, q, r, s, I, t, J, K, L, u, v int32
	var N, O, P, w, Q, x, y, R, S, T, c int32
	d = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 2 {
		goto e
	}
	e = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 6 {
		goto f
	}
	h = 1
	i = Fn9547(m, e, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if i == 0 {
		n = e
		o = h
		goto g
	}
	j = i
h:
	f = l0 - -64
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F == 6 {
		goto i
	}
	k = 2
	l = Fn9547(m, f, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l != 0 {
		t = l
		goto c
	}
	n = f
	o = k
g:
	p = 4
	q = n
	r = o
	s = 9
j:
	Fn9530(m, s, r, 0, p, q)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = -1
b:
	m.G0 = b + 32
	return c
c:
	J = Fn28022(m, l2)
	a = m.M
	Fn5445(m, b+16, 2, l2, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn5486(m, b+16, j, l1, l5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	u = 0
	if l5 != 0 {
		goto k
	}
	v = u
l:
	Fn5486(m, b+16, t, l1, v)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if l5 == 0 {
		goto d
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l5))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	if O == P {
		goto d
	}
	w = 0
	Fn8929(m, w, 2, 8454809, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	x = -1
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if y == 0 {
		c = x
		goto b
	}
	Fn9443(m, y)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = x
	goto b
e:
	g = 2
	Fn9529(m, g, g)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		p = 0
		q = d
		r = d
		s = 1
		goto j
	}
a:
	return 0
f:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	j = D
	goto h
i:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	t = G
	goto c
k:
	v = b + 14
	goto l
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l3))) = S
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l4))) = T
	c = u
	goto b
}
func Fn5367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, c, f, T, n, U, g, o, p, h, i, q, r, V, s int32
	var t, u, v, w, x, y, d, e, z, A, W, B, C, X, D, E int32
	var Y, F, G, Z, H, I, j, aa, ab, ac, J, ad, K, L, ae, af int32
	var k, N, ag, O, P, Q, ah, ai, aj, ak, R, al, am, an, l int32
	var ao, ap, aq, ar, as int64
	S = m.G0
	b = S - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	f = Fn9490(m, c<<4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[69]))
	U = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if uint32(U) < uint32(c) {
		j = -1
		goto b
	}
	g = 0
	if c == g {
		j = g
		goto b
	}
	o = n + 48
	p = c & 3
	if p == 0 {
		goto f
	}
	h = f
	i = o
	q = p
g:
	ao = *(*int64)(unsafe.Add(a, uint32(i)))
	r = 8
	V = *(*int32)(unsafe.Add(a, uint32(i+r)))
	*(*int32)(unsafe.Add(a, uint32(h+r))) = V
	*(*int64)(unsafe.Add(a, uint32(h))) = ao
	s = 16
	t = i + s
	u = h + s
	v = q - 1
	if v != 0 {
		h = u
		i = t
		q = v
		goto g
	}
	w = u
	x = t
	y = c & -4
h:
	if uint32(c) < 4 {
		j = g
		goto b
	}
	d = w
	e = x
	z = y
i:
	ap = *(*int64)(unsafe.Add(a, uint32(e)))
	A = 8
	W = *(*int32)(unsafe.Add(a, uint32(e+A)))
	*(*int32)(unsafe.Add(a, uint32(d+A))) = W
	*(*int64)(unsafe.Add(a, uint32(d))) = ap
	B = 16
	aq = *(*int64)(unsafe.Add(a, uint32(e+B)))
	C = 24
	X = *(*int32)(unsafe.Add(a, uint32(e+C)))
	*(*int32)(unsafe.Add(a, uint32(d+C))) = X
	*(*int64)(unsafe.Add(a, uint32(d+B))) = aq
	D = 32
	ar = *(*int64)(unsafe.Add(a, uint32(e+D)))
	E = 40
	Y = *(*int32)(unsafe.Add(a, uint32(e+E)))
	*(*int32)(unsafe.Add(a, uint32(d+E))) = Y
	*(*int64)(unsafe.Add(a, uint32(d+D))) = ar
	F = 48
	as = *(*int64)(unsafe.Add(a, uint32(e+F)))
	G = 56
	Z = *(*int32)(unsafe.Add(a, uint32(e+G)))
	*(*int32)(unsafe.Add(a, uint32(d+G))) = Z
	*(*int64)(unsafe.Add(a, uint32(d+F))) = as
	H = -64
	I = z - 4
	if I != 0 {
		d = d - H
		e = e - H
		z = I
		goto i
	}
	j = g
b:
	if j == -1 {
		goto c
	}
	if c < 3 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aa == 6 {
		goto j
	}
c:
	Fn9443(m, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	l = -1
d:
	m.G0 = b + 32
	return l
j:
	if l4 != 0 {
		goto k
	}
	J = 0
l:
	Fn5445(m, b+16, c, 9065388, 5)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	K = 16
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Fn5446(m, b+K, L+K, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	k = f + 16
	N = c - 1
m:
	Fn5487(m, b+16, k, l1, J)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if l4 != 0 {
		goto n
	}
o:
	R = N - 1
	if R != 0 {
		k = k + 16
		N = R
		goto m
	}
	Fn9443(m, f)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		am = *(*int32)(unsafe.Add(a, uint32(b)+16))
		*(*int32)(unsafe.Add(a, uint32(l2))) = am
		an = *(*int32)(unsafe.Add(a, uint32(b)+20))
		*(*int32)(unsafe.Add(a, uint32(l3))) = an
		l = 0
		goto d
	}
a:
	return 0
f:
	w = f
	x = o
	y = c
	goto h
k:
	ac = 65535
	*(*uint16)(unsafe.Add(a, uint32(l4))) = uint16(ac)
	J = b + 14
	goto l
n:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l4))))
	if P == 65535 {
		goto e
	}
	if O == P {
		goto e
	}
	Q = 0
	Fn8929(m, Q, 2, 9288360, Q)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9443(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	l = -1
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(l4))) = uint16(O)
	goto o
}
func Fn5382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, y, b, d, g, z, e, A, B, h, i, C, j, f, D, E int32
	var k, F, G, l, n, o, p, q, r, s, H, t, u, I, J, K int32
	var v, L, N, w, O, P, x int32
	c = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if uint32(d-3) <= 4294967293 {
		goto d
	}
	e = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto e
	}
	h = 1
	i = Fn9547(m, e, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if i != 0 {
		j = i
		goto c
	}
	l = e
	n = h
	o = 4
f:
	p = 9
	q = l
	r = o
	s = n
g:
	Fn9530(m, p, s, 0, r, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	x = -1
h:
	m.G0 = b + 32
	return x
b:
	t = 2
	if d == t {
		goto i
	}
	u = 1
j:
	I = Fn28022(m, l2)
	a = m.M
	Fn5445(m, b+16, u, l2, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn5486(m, b+16, j, l1, l5)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	v = 0
	if d == 2 {
		goto k
	}
	w = v
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l3))) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l4))) = P
	*(*int32)(unsafe.Add(a, uint32(l6))) = w
	x = v
	goto h
d:
	g = 1
	Fn9529(m, g, 2)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		p = g
		q = c
		r = c
		s = c
		goto g
	}
a:
	return 0
c:
	if d == 1 {
		goto b
	}
	f = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 4 {
		goto m
	}
	k = 2
	F = Fn9553(m, f, b+12, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto b
	}
	l = f
	n = k
	o = 0
	goto f
e:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	j = B
	goto c
m:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	goto b
i:
	u = t
	goto j
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5481(m, b+16, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = -559038242
	goto l
}
func Fn5410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, b, c, n, o, p, q, e, f, g, r, h, i, s, j, t int32
	var u, v, w, x, y, z, A, B, C, D, k, E, F, d int32
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	c = -1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	o = Fn9565(m, n, 8709963, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		d = c
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if f <= 0 {
		d = c
		goto b
	}
	g = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if g <= r {
		goto c
	}
	h = g
d:
	i = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i <= s {
		goto e
	}
	j = i
f:
	Fn5445(m, b+32, f<<1+h+j|1, 9126633, 5)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 <= u {
		goto g
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 0 <= y {
		goto i
	}
j:
	C = Fn5411(m, b+32, e, l1, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if C < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	F = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l3))) = F
	d = 0
b:
	m.G0 = b + 48
	return d
a:
	return 0
c:
	h = 2
	goto d
e:
	j = 2
	goto f
g:
	Fn5446(m, b+32, 9024139, 5)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5481(m, b+32, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto h
i:
	Fn5446(m, b+32, 9087803, 5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn5481(m, b+32, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto j
k:
	Fn9443(m, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = c
	goto b
}
func Fn6240(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, u, f, g, v, w, h, x, y, z, i, j, A int32
	var d, k, B, C, c, D, e, E, l, n, o, F, G, H, I, J int32
	var K, p, q int32
	_ = J
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(u-16)))
	if f == 0 {
		goto f
	}
	y = Fn11261(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	i = *(*int32)(unsafe.Add(a, _consts[72]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if j == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+16))
	d = A
	k = j * 24
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if B == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+84))
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C != int32(uint32(D)>>8) {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if l&65280 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n&15 != 8 {
		goto h
	}
	o = 0
i:
	if o == 0 {
		goto j
	}
	Fn11809(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = Fn11293(m, H, I, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	p = 24
	q = k - p
	if q != 0 {
		d = d + p
		k = q
		goto g
	}
b:
	m.G0 = b + 16
	return
e:
	Fn9528(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto b
	}
a:
	return
f:
	g = *(*int32)(unsafe.Add(a, _consts[52]))
	if g != 0 {
		goto k
	}
l:
	h = 0
	Fn11878(m, h, 8491231, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
k:
	v = *(*int32)(unsafe.Add(a, uint32(g)+16))
	w = *(*int32)(unsafe.Add(a, _consts[73]))
	if v == w {
		goto b
	}
	goto l
h:
	o = n & 128
	goto i
j:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
	goto d
}
func Fn6596(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, b, N, O, P, Q, R, S, T, l, U, V, c, t, W, u int32
	var v, f, X, n, g, w, h, x, y, z, d, o, A, i, e, Y int32
	var j, Z, aa, B, C, ab, ac, ad, D, E, ae, af, ag, F, G, ah int32
	var ai, aj, p, q, k, r, H, ak, al, am, s, I, an, J, K, ao int32
	var ap, aq int32
	var ar int64
	_ = ap
	L = m.G0
	b = L - 32
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	O = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 20
	P = Fn9565(m, N, 8556841, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	l = base.I32_wrap_i64(ar)
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	c = V - 256
	t = c + 228
	W = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if W != 0 {
		goto e
	}
	v = 0
f:
	if l != 0 {
		goto g
	}
h:
	if v == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, _consts[75]))
	ap = Fn9987(m, ao, 8591181, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
d:
	R = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn6481(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
e:
	Fn27438(m, c)
	a = m.M
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c+224))) = u
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(u)
	v = -1
	goto f
g:
	f = c + 224
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	n = X
	g = 0
i:
	if n == 168 {
		goto j
	}
	h = n
k:
	x = g + T
	y = 168 - h
	z = l - g
	if uint32(y) < uint32(z) {
		goto l
	}
	d = z
m:
	o = 0
	if d == o {
		goto c
	}
	A = d & 3
	if 4 <= uint32(d) {
		goto n
	}
	q = o
o:
	k = c + (h + q)
	r = x + q
	H = A
p:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	am = ak ^ al
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(am)
	s = 1
	I = H - s
	if I != 0 {
		k = k + s
		r = r + s
		H = I
		goto p
	}
c:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	J = an + d
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	K = g + d
	if uint32(K) < uint32(l) {
		n = J
		g = K
		goto i
	}
	goto h
j:
	Fn27438(m, c)
	a = m.M
	w = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	h = w
	goto k
l:
	d = y
	goto m
n:
	i = o
q:
	e = i + (c + h)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	j = x + i
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aa = Y ^ Z
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aa)
	B = 1
	C = e + B
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j+B))))
	ad = ab ^ ac
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(ad)
	D = 2
	E = e + D
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j+D))))
	ag = ae ^ af
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ag)
	F = 3
	G = e + F
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j+F))))
	aj = ah ^ ai
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aj)
	p = i + 4
	if d&-4 != p {
		i = p
		goto q
	}
	if A == 0 {
		goto c
	}
	q = p
	goto o
}
func Fn6600(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, b, N, O, P, Q, R, S, T, l, U, V, c, t, W, u int32
	var v, f, X, n, g, w, h, x, y, z, d, o, A, i, e, Y int32
	var j, Z, aa, B, C, ab, ac, ad, D, E, ae, af, ag, F, G, ah int32
	var ai, aj, p, q, k, r, H, ak, al, am, s, I, an, J, K, ao int32
	var ap, aq int32
	var ar int64
	_ = ap
	L = m.G0
	b = L - 32
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	O = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 20
	P = Fn9565(m, N, 8556841, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	l = base.I32_wrap_i64(ar)
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	c = V - 256
	t = c + 228
	W = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if W != 0 {
		goto e
	}
	v = 0
f:
	if l != 0 {
		goto g
	}
h:
	if v == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, _consts[75]))
	ap = Fn9987(m, ao, 8591181, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
d:
	R = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn6481(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
e:
	Fn27438(m, c)
	a = m.M
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c+224))) = u
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(u)
	v = -1
	goto f
g:
	f = c + 224
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	n = X
	g = 0
i:
	if n == 136 {
		goto j
	}
	h = n
k:
	x = g + T
	y = 136 - h
	z = l - g
	if uint32(y) < uint32(z) {
		goto l
	}
	d = z
m:
	o = 0
	if d == o {
		goto c
	}
	A = d & 3
	if 4 <= uint32(d) {
		goto n
	}
	q = o
o:
	k = c + (h + q)
	r = x + q
	H = A
p:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	am = ak ^ al
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(am)
	s = 1
	I = H - s
	if I != 0 {
		k = k + s
		r = r + s
		H = I
		goto p
	}
c:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	J = an + d
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	K = g + d
	if uint32(K) < uint32(l) {
		n = J
		g = K
		goto i
	}
	goto h
j:
	Fn27438(m, c)
	a = m.M
	w = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	h = w
	goto k
l:
	d = y
	goto m
n:
	i = o
q:
	e = i + (c + h)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	j = x + i
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aa = Y ^ Z
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aa)
	B = 1
	C = e + B
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j+B))))
	ad = ab ^ ac
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(ad)
	D = 2
	E = e + D
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j+D))))
	ag = ae ^ af
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ag)
	F = 3
	G = e + F
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j+F))))
	aj = ah ^ ai
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aj)
	p = i + 4
	if d&-4 != p {
		i = p
		goto q
	}
	if A == 0 {
		goto c
	}
	q = p
	goto o
}
func Fn6621(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, t, u, d, v, w, f, g, h, i, j, x, k int32
	var y, z, A, l, B, C, n, e, D, c, E, F, o, G, H, p int32
	_ = G
	q = m.G0
	b = q - 48
	m.G0 = b
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
	t = Fn9565(m, s, 8990884, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch v - 6 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	Fn9535(m, 1, 34, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
c:
	B = Fn11261(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n == 0 {
		goto b
	}
	e = n
f:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if E&64 != 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
	o = 262
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	G = Fn11291(m, D, c, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if p != 0 {
		e = p
		goto f
	}
	goto b
e:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	l = A
	goto c
d:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	g = 0
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if h != 0 {
		goto i
	}
	i = 128
j:
	j = Fn10043(m, f, g, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if j != 0 {
		l = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if h != 0 {
		goto k
	}
	k = 9357320
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	Fn8929(m, 0, 2, 8558421, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	i = g
	goto j
k:
	k = 8937201
	goto l
g:
	o = 6
	goto h
}
func Fn6627(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, c, g, r, s, h, t, u, d, i, v, w int32
	var f, j, x, y, k, e, z, A, B, l int32
	var C int64
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	p = Fn9565(m, o, 9291181, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != -1 {
		goto c
	}
d:
	m.G0 = b + 16
	return
a:
	return
c:
	c = *(*int32)(unsafe.Add(a, _consts[77]))
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g != 0 {
		goto e
	}
	if c == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = c
	j = w
g:
	if j&64 == 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if y&64 != 0 {
		goto j
	}
	k = 262
k:
	l = k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	goto d
f:
	e = Fn9465(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+25)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	C = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = C
	B = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(B)
	l = 262
	goto l
e:
	if c == 0 {
		d = g
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if r&64 != 0 {
		d = g
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	h = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		d = g
		goto b
	}
	Fn9443(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = u
b:
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&64 == 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, _consts[77])) = d
	f = d
	j = i
	goto g
m:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	goto n
h:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
	goto i
j:
	k = 6
	goto k
}
func Fn6689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, e, f, g, h, p, q, r, i, j, k, s, l, t, u, n int32
	var v, w, b, x, y, d, z, A, B, C, D, E, c int32
	var F int64
	o = m.G0
	e = o - 16
	m.G0 = e
	f = l0 - 56
	g = l0 - 24
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto d
	}
	if l2 != 3 {
		j = h
		goto e
	}
f:
	q = Fn6639(m, 1, l0, l1, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		c = 25638056
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if i == 0 {
		goto c
	}
	j = i
e:
	if l1 == 0 {
		goto g
	}
	k = l1
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = 0
	Fn10039(m, j, l0, s, l3, 1, k, l, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if u != 0 {
		goto i
	}
	n = 25638056
j:
	c = n
a:
	m.G0 = e + 16
	return c
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	D = Fn6643(m, f, C, l1, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	c = D
	goto a
k:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b = Fn6643(m, f, w, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if 5 < uint32(l2) {
		c = b
		goto a
	}
	if int32(1)<<(uint(l2)%32)&38 == 0 {
		c = b
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if y == 10 {
		c = b
		goto a
	}
	if b == 25638056 {
		c = b
		goto a
	}
	d = Fn9465(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149697
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	c = b
	goto a
d:
	if l2 != 3 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	if p != 0 {
		goto f
	}
	goto c
b:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	k = e
	goto h
i:
	n = l3
	goto j
}
func Fn6949(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, e, f, t, g, h, i, u, v, w, j, x, y, z, k int32
	var A, B, C, D, c, E, F, l, G, n, d, H, o, I, p, J int32
	var K, q, L, N, O, b, P, Q, R, S int32
	_ = E
	r = m.G0
	m.G0 = r - 32
	s = m.G0
	if s < 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto g
	}
	n = e
h:
	d = Fn9491(m, n, 40)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(o)+64))
	p = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if p != 0 {
		goto i
	}
c:
	K = *(*int32)(unsafe.Add(a, _consts[52]))
	if K != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q == 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if L != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	b = 0
	Fn10039(m, q, N, O, b, b, b, b, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(Q)
	Fn6950(m, l0, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
j:
	S = m.G0
	m.G0 = S + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = 0
	Fn11878(m, f, 8923822, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto j
	}
a:
	return
g:
	h = l0 + 44
	i = g
k:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u+i*40)))
	Fn11467(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j - 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11805(m, x+j*40+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[52]))
	if z != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	if k != 0 {
		goto l
	}
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = 0
	E = Fn11440(m, C, D, h, 8685162, 11, c, c, c, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l != 0 {
		i = l
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = G
	goto h
l:
	A = *(*int32)(unsafe.Add(a, uint32(k)+12))
	B = *(*int32)(unsafe.Add(a, _consts[80]))
	if A == B {
		goto d
	}
	goto m
i:
	m.T0[p].(func(*base.Module, int32))(m, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7038(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, s, c, t, h, u, i, d, j, v, w, x int32
	var y, e, z, A, B, C, D, E, k, F, G, H, I, J, f, K int32
	var L, N, O, l, P, Q, R, S, n, T, U, V, g, W, X, Y int32
	var Z, aa, ab int32
	_ = W
	o = m.G0
	b = o - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	r = Fn9565(m, p, 9069318, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c-48)))
	if t == -1 {
		goto e
	}
	i = c - 40
	d = c - 24
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(j)+64))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c-96)))
	if e != 0 {
		goto f
	}
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn6646(m, i, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(k)+64))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	m.T0[G].(func(*base.Module, int32))(m, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(c-96)))
	if f != 0 {
		goto i
	}
j:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(l)+64))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto k
	}
d:
	g = c - 120
l:
	W = Fn7039(m, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if Y != aa {
		goto l
	}
	Fn7040(m, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
e:
	h = 0
	Fn11878(m, h, 8923822, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn6646(m, i, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto h
f:
	z = *(*int32)(unsafe.Add(a, uint32(e)+64))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	goto g
i:
	K = *(*int32)(unsafe.Add(a, uint32(f)+64))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	goto j
k:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(n)+64))
	U = *(*int32)(unsafe.Add(a, uint32(T)+20))
	m.T0[U].(func(*base.Module, int32))(m, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7093(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, c, t, u, v, h, w, i, x, y, d, e, j int32
	var z, f, g, A, B, C, k, D, l, E, n, F, G, o, p, H int32
	var I, J, K, L, N, O, P, Q, R int32
	_, _, _, _ = B, F, I, Q
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = Fn11261(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	v = *(*int32)(unsafe.Add(a, uint32(c-40)))
	h = Fn11264(m, v<<1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int32)(unsafe.Add(a, uint32(c-44)))
	if i != 0 {
		goto c
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = Fn11308(m, H, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn11544(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn11351(m, K, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = Fn11308(m, P, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
e:
	m.G0 = b + 32
	return
b:
	Fn9528(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto e
	}
a:
	return
c:
	x = *(*int32)(unsafe.Add(a, uint32(c-56)))
	y = *(*int32)(unsafe.Add(a, uint32(c-48)))
	d = y
	e = h
	j = i
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if z != 0 {
		goto g
	}
	o = e
h:
	p = j - 1
	if p != 0 {
		d = d + (x<<1&8 ^ 24)
		e = o
		j = p
		goto f
	}
	goto d
g:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	B = Fn11308(m, e, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = f + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if D != 0 {
		goto i
	}
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = Fn11308(m, n, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = n
	goto h
i:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = E + 1
	goto j
}
func Fn7421(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, z, c, o, d, A, p, e, B, f, C, D, q, r, E, s int32
	var g, F, t, u, v, w, h, i, j, k, G, H, I, J, l, K int32
	var L, x, n, N, O, y, P, Q, R, S int32
	b = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	o = 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(d) <= uint32(o) {
		goto e
	}
	p = l0 + 48
	e = 9
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B != e {
		goto f
	}
	f = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C == 6 {
		goto g
	}
	q = 2
	r = Fn9547(m, f, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if r != 0 {
		s = r
		goto c
	}
	u = q
	v = e
	w = 4
h:
	h = u
	i = f
	j = v
	k = w
d:
	Fn9530(m, j, h, 0, k, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
i:
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	I = *(*int32)(unsafe.Add(a, _consts[82]))
	J = *(*int32)(unsafe.Add(a, _consts[83]))
	l = Fn11509(m, H, 8835941, I, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	Fn9213(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	x = 0
	n = Fn9249(m, l, x, x, c+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn9216(m, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if n == 0 {
		goto j
	}
	if g != 0 {
		goto k
	}
	y = 0
l:
	P = Fn7774(m, n, s+16, g, y, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn9443(m, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if P != -3 {
		goto b
	}
	Fn9522(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
e:
	Fn9529(m, 2, -1)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		h = 0
		i = b
		j = 1
		k = b
		goto d
	}
a:
	return
f:
	h = o
	i = p
	j = e
	k = 14
	goto d
c:
	g = d - 2
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if F&8 == 0 {
		goto i
	}
	if g != 0 {
		goto m
	}
	t = 2
n:
	u = t
	v = 10
	w = b
	goto h
g:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	s = D
	goto c
m:
	t = d
	goto n
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	y = l0 + 80
	goto l
}
func Fn7684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, k, l, n, o, p, q, r, s, b, t, e, u, v, w, c int32
	var x, f, y, d, z, g, A int32
	var h, i float64
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if j != 5 {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(h, h) != 0 {
		goto c
	}
	Fn9538(m, 2, 9076256, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return
c:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if l != 5 {
		goto d
	}
	i = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(i, i) != 0 {
		goto d
	}
	Fn9538(m, 3, 9076256, 0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
a:
	return
d:
	o = Fn11685(m, l3, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto e
	}
	r = Fn11685(m, l3, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto f
	}
	v = Fn11685(m, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if g&65280 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
b:
	return
e:
	Fn9538(m, 2, 9228953, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
f:
	b = *(*int32)(unsafe.Add(a, uint32(l3)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if e&65280 == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 1
	return
g:
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if f&65280 == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
	return
}
func Fn7818(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, k, z, l, n, A, B, c, C, D, E, F, o, p int32
	var q, r, d, e, G, s, t, H, I, f, g, h, i, J, K, j int32
	var L, u, N, O, P, Q, v, R, w int32
	x = m.G0
	b = x - 16
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 2 {
		goto e
	}
	n = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 9 {
		goto f
	}
g:
	o = 1
	p = *(*int32)(unsafe.Add(a, _consts[52]))
	if p != 0 {
		goto h
	}
	q = 9
i:
	if p != 0 {
		goto j
	}
	r = 14
k:
	f = o
	g = q
	h = n
	i = r
b:
	Fn9530(m, g, f, 0, i, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
l:
	m.G0 = b + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	Fn9213(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if j == 0 {
		goto m
	}
	P = Fn9243(m, e, 3, 2, b+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = P
n:
	Fn9216(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	if v != 0 {
		goto o
	}
	w = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	goto l
q:
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = K
	goto c
e:
	k = 2
	Fn9529(m, k, k)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		l = 0
		f = l
		g = 1
		h = 0
		i = l
		goto b
	}
a:
	return
d:
	d = l0 - -64
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 4 {
		goto r
	}
	t = 2
	H = Fn9553(m, d, b+12, t)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto q
	}
	f = t
	g = 9
	h = d
	i = 0
	goto b
f:
	B = *(*int32)(unsafe.Add(a, _consts[82]))
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B == C {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[83]))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if D == E {
		goto d
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto g
h:
	q = o
	goto i
j:
	r = 0
	goto k
r:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	j = s
	goto c
m:
	u = 0
	N = Fn9243(m, e, 3, u, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	v = N
	goto n
o:
	w = -1
	goto p
}
func Fn7820(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, k, A, l, n, B, C, c, D, E, F, G, o, p int32
	var q, r, d, e, H, s, t, I, J, f, g, h, i, K, L, j int32
	var N, u, O, P, v, Q, R, w, S, x int32
	y = m.G0
	b = y - 16
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 2 {
		goto e
	}
	n = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 9 {
		goto f
	}
g:
	o = 1
	p = *(*int32)(unsafe.Add(a, _consts[52]))
	if p != 0 {
		goto h
	}
	q = 9
i:
	if p != 0 {
		goto j
	}
	r = 14
k:
	f = o
	g = q
	h = n
	i = r
b:
	Fn9530(m, g, f, 0, i, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
l:
	m.G0 = b + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	Fn9213(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if j == 0 {
		goto m
	}
	v = 2
	Q = Fn9243(m, e, v, v, b+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = Q
n:
	Fn9216(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	if w != 0 {
		goto o
	}
	x = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	goto l
q:
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = L
	goto c
e:
	k = 2
	Fn9529(m, k, k)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		l = 0
		f = l
		g = 1
		h = 0
		i = l
		goto b
	}
a:
	return
d:
	d = l0 - -64
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H == 4 {
		goto r
	}
	t = 2
	I = Fn9553(m, d, b+12, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto q
	}
	f = t
	g = 9
	h = d
	i = 0
	goto b
f:
	C = *(*int32)(unsafe.Add(a, _consts[82]))
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C == D {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[83]))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E == F {
		goto d
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
h:
	q = o
	goto i
j:
	r = 0
	goto k
r:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	j = s
	goto c
m:
	u = 0
	O = Fn9243(m, e, 2, u, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	w = O
	goto n
o:
	x = -1
	goto p
}
func Fn8137(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, E, n, F, g, o, p, q, G, r, s, t, u, H, v int32
	var w, I, J, c, d, K, x, e, f, L, h, N, y, i, O, z int32
	var A, b, P, Q, R, B, C, S, T, j, U, D, V int32
	_ = Q
	k = 0
	l = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != l {
		goto g
	}
	g = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if o == 6 {
		goto h
	}
	p = 1
	if o == p {
		goto d
	}
	q = Fn9547(m, g, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if q != 0 {
		c = q
		goto e
	}
	r = 9
	s = g
	t = p
	u = 5
i:
	Fn9530(m, r, t, 0, u, s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
c:
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if D&65280 == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = V + 1
	goto c
e:
	d = 0
	K = m.G0
	x = 16
	e = K - x
	m.G0 = e
	f = c + x
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = f + L
	if f == d {
		b = d
		goto b
	}
	if uint32(h) <= uint32(f) {
		b = d
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch N - 65 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57:
		goto j
	default:
		b = d
	}
b:
	if b != 1 {
		goto k
	}
	B = d
l:
	m.G0 = e + 16
	if B == -1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = *(*int32)(unsafe.Add(a, uint32(C)+16))
	Fn9656(m, S, C, 8822900, 6, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto f
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(w)+16))
	Fn9652(m, I, w, 8822900, 6)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto f
h:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if v != 0 {
		c = v
		goto e
	}
	goto d
g:
	n = 1
	Fn9529(m, n, n)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		r = l
		s = k
		t = k
		u = 0
		goto i
	}
a:
	return
j:
	y = c + 17
	if uint32(h) <= uint32(y) {
		b = 1
		goto b
	}
	i = y
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch O - 43 {
	case 0, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79:
		goto n
	default:
		b = 0
		goto b
	}
o:
	b = z
	goto b
n:
	z = 1
	A = i + z
	if A != h {
		i = A
		goto m
	}
	goto o
k:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8822900
	P = *(*int32)(unsafe.Add(a, _consts[84]))
	Q = Fn10008(m, P, 0, 8923221, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	B = -1
	goto l
}
func Fn8138(m *base.Module, l0 int32, l1 int32) {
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
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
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
	if h != 1 {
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
	Fn9656(m, V, E, 8636040, 8, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto g
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(x)+16))
	Fn9652(m, K, x, 8636040, 8)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 8636040
	S = *(*int32)(unsafe.Add(a, _consts[84]))
	T = Fn10008(m, S, 0, 8923221, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	D = -1
	goto q
}
func Fn8184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, h, p, q, f, r, s, t, u, v, w, x, y, i, b, c int32
	var g, z, A, j, B, C, d, e, D, k, l, n int32
	if l1 != 0 {
		goto d
	}
	b = l0
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if g == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if z == 0 {
		goto f
	}
g:
	j = 1
	B = Fn11788(m, 9007856, j, c, g-c, 9007719, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
h:
	n = 0
i:
	return n
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+172)))
	if o == 0 {
		goto j
	}
k:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if y != 0 {
		goto l
	}
	i = 0
m:
	b = l0 + i
	goto e
j:
	h = l0 + 168
	Fn8258(m, l0, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if q == 0 {
		goto c
	}
	f = l0 + 84
	r = Fn8244(m, f, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		n = -1
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	u = Fn8262(m, f, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto c
	}
	Fn8272(m, f, 23096680)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		base.MemoryFill(m, f, int32(0), int32(84))
		return -1
	}
a:
	return 0
c:
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+172)) = uint8(x)
	goto k
l:
	i = 84
	goto m
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	goto h
n:
	d = g - c
	e = Fn9490(m, d&-8+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	k = e + 16
	if d != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(l)
	return l
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if A == 0 {
		goto n
	}
	goto g
o:
	base.MemoryCopy(m, k, c, d)
	goto p
}
func Fn8265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, o, p, c int32
	if uint32(l2) <= uint32(l1) {
		goto b
	}
	b = l2 - l1
	if b <= 1 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	switch h - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto d
	default:
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8272(m, o, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1 + c
	return 0
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8272(m, d, l3)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
		return 0
	}
a:
	return 0
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8272(m, f, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	return 0
d:
	if b == 2 {
		goto e
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	switch k - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto f
	default:
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8272(m, l, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1 + 2
	return 0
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
f:
	return l1 + 3
}
func Fn8347(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, p, q, c, r, s, f, t, u, g, v, h int32
	var i, d, e, w, j, x, y int32
	k = m.G0
	b = k - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	o = Fn9565(m, l, 8719932, b)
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch r - 1 {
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
	}
	Fn9538(m, 2, 8470332, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	return
b:
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(c-276)))
	d = Fn28022(m, i)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	j = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(x)
	goto a
g:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c-9))))
	if v != 0 {
		goto j
	}
	h = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	goto a
f:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c-11))))
	if u != 0 {
		goto l
	}
	g = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto a
e:
	t = *(*int32)(unsafe.Add(a, uint32(c-28)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	goto a
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c-8))))
	if s != 0 {
		goto n
	}
	f = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	goto a
n:
	f = 3
	goto o
l:
	g = 3
	goto m
j:
	h = 3
	goto k
h:
	base.MemoryCopy(m, j, i, d)
	goto i
}
func Fn8469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var G, b, j, t, H, I, k, l, J, u, n, v, e, f, K, w int32
	var L, N, x, o, y, p, g, z, q, A, B, O, P, r, C, Q int32
	var R, h, s, S, c, d, T, D, U, V, i, E, W, X, F int32
	_ = H
	G = m.G0
	b = G - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	if j == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto h
	}
	k = t
i:
	l = *(*int32)(unsafe.Add(a, uint32(j)+16))
	J = *(*int32)(unsafe.Add(a, uint32(j)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l+(J|k)<<2)))
	if u == -1 {
		goto j
	}
	n = u + l
	v = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if v == l1 {
		p = n
		goto e
	}
	e = n
	f = v
k:
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if K != k {
		goto a
	}
	if f == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w != L {
		goto a
	}
	N = Fn28009(m, f+16, l1+16, w)
	a = m.M
	if N == 0 {
		p = e
		goto e
	}
a:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if x == -1 {
		goto l
	}
	o = x + l
	y = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if y != l1 {
		e = o
		f = y
		goto k
	}
	p = o
e:
	g = p
f:
	if g == 0 {
		goto d
	}
	z = l0 - 32
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	B = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if B != 0 {
		goto m
	}
	r = 0
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if C == r {
		goto n
	}
	Q = m.T0[C].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	h = r
	s = Q
g:
	S = *(*int32)(unsafe.Add(a, uint32(q)+8))
	switch S - 4 {
	case 0:
		goto o
	default:
		i = 1
	case 2:
		goto p
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = i
	if l4 != 0 {
		goto q
	}
	E = 25638056
r:
	F = E
s:
	m.G0 = b + 16
	return F
d:
	W = Fn11558(m, l0, l1, l2, l3, l4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	F = W
	goto s
h:
	H = Fn11774(m, l1)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = I
	goto i
j:
	g = 0
	goto f
l:
	g = 0
	goto f
m:
	O = m.T0[B].(func(*base.Module, int32, int32) int32)(m, z, b+12)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		h = O
		s = A
		goto g
	}
b:
	return 0
n:
	h = r
	s = 0
	goto g
o:
	*(*int32)(unsafe.Add(a, uint32(l4))) = s
	i = 4
	goto c
p:
	if h == 0 {
		V = *(*int32)(unsafe.Add(a, _consts[47]))
		*(*int32)(unsafe.Add(a, uint32(l4))) = V
		i = 6
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = Fn9490(m, c&-8+24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	D = d + 16
	if c != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l4))) = d
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(c+D))) = uint8(U)
	i = 262
	goto c
t:
	base.MemoryCopy(m, D, h, c)
	goto u
q:
	E = l4
	goto r
}
func Fn8495(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, p, e, b, d, j, q, r, s, t, k, u, f, v, w, x int32
	var y, g, l, z, A, B, C, c, n, D, o, E, i, F, G, H int32
	var I int32
	h = 0
	p = m.G0
	e = p - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == h {
		g = h
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		g = h
		goto c
	}
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(j)
	q = Fn27593(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	g = j
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l != 0 {
		goto f
	}
g:
	if b == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		goto h
	}
i:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	*(*uint16)(unsafe.Add(a, uint32(b)+13)) = uint16(i)
	G = Fn8462(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G|F&1 == 0 {
		goto d
	}
	Fn11862(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	s = Fn27734(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	k = 0
	Fn8929(m, k, 2, 8580673, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = d + 8
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = v
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = w
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn28045(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	Fn27612(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = k
	goto c
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn7456(m, 1, l, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn9443(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto g
d:
	m.G0 = e + 16
	return g
h:
	if l1 != 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n&64 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	o = D - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto b
	}
	if n&128 != 0 {
		goto k
	}
	Fn9443(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
k:
	Fn28045(m, c)
	a = m.M
	goto b
}
func Fn8504(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, g, j, k, h, l, y, c, d, z, n, o, A int32
	var p, q, i, B, C, r, D, e, f, E, s, t, u, F int32
	v = m.G0
	b = v - 16
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(g-32)))
	if j == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto b
	}
	h = k + 8
	l = Fn27623(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = Fn28022(m, l)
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
	n = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(c+n))) = uint8(o)
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Fn28045(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
c:
	m.G0 = b + 16
	return
d:
	Fn9528(m)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto c
	}
a:
	return
b:
	p = b + 4
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	q = 4
	i = b + q
	B = *(*int32)(unsafe.Add(a, uint32(g-8)))
	C = *(*int32)(unsafe.Add(a, uint32(g-q)))
	if i != 0 {
		goto g
	}
h:
	r = Fn27623(m, b+4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = Fn28022(m, r)
	a = m.M
	f = Fn9490(m, e&-8+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	s = f + 16
	if e != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(e+s))) = uint8(t)
	u = b + 4
	F = *(*int32)(unsafe.Add(a, uint32(u)+8))
	Fn28045(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = t
	goto c
e:
	base.MemoryCopy(m, n, l, c)
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	goto h
i:
	base.MemoryCopy(m, s, r, e)
	goto j
}
func Fn8673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, c, I, q, r, i, d, j, e, k, J, K, l, s, t int32
	var u, g, h, L, N, O, v, w, x, P, Q, R, n, S, y, z int32
	var T, o, A, B, U, C, V, W, D, E, X, p, Y, F, G, Z int32
	var H, aa, ab, ac, ad int32
	f = m.G0
	b = f + -64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if I != 9 {
		goto d
	}
	q = 8438768
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if r != 0 {
		goto h
	}
	u = q
i:
	g = u
	h = 0
b:
	L = Fn27873(m, h)
	a = m.M
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	O = Fn27873(m, N)
	a = m.M
	if L-O != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	if v != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 15
	w = 8723550
	*(*int32)(unsafe.Add(a, uint32(l3))) = w
	x = w
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	P = Fn11852(m, l0, 0, 8562137, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
c:
	m.G0 = b - -64
	return
d:
	if l4 != 0 {
		goto l
	}
	n = 3306
m:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if S != 91 {
		goto n
	}
	D = 93
	E = Fn28014(m, c, D)
	a = m.M
	X = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if X == D {
		goto o
	}
	p = 0
p:
	if p == 0 {
		goto e
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if Y == 58 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	ac = Fn11852(m, l0, 0, 8430736, f+-48)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac
	goto c
h:
	i = c + 1
	d = q
	j = 8
	e = r
q:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if k == 0 {
		g = d
		h = e
		goto b
	}
	if j == 0 {
		g = d
		h = e
		goto b
	}
	if e != k {
		goto r
	}
s:
	l = 1
	s = d + l
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if t != 0 {
		i = i + l
		d = s
		j = j - l
		e = t
		goto q
	}
	u = s
	goto i
r:
	J = Fn27873(m, e)
	a = m.M
	K = Fn27873(m, k)
	a = m.M
	if J != K {
		g = d
		h = e
		goto b
	}
	goto s
j:
	x = v
	goto k
a:
	return
l:
	n = l4
	goto m
f:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	aa = Fn11852(m, l0, 0, 8562155, f+-32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa
	goto c
g:
	F = 58
	G = Fn28014(m, c, F)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if Z == F {
		goto t
	}
	H = 0
u:
	if H == 0 {
		goto e
	}
	goto f
n:
	y = 58
	z = Fn28014(m, c, y)
	a = m.M
	T = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if T == y {
		goto v
	}
	o = 0
w:
	if o == 0 {
		goto g
	}
	A = 58
	B = Fn28014(m, o+1, A)
	a = m.M
	U = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if U == A {
		goto x
	}
	C = 0
y:
	if C == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	V = Fn11852(m, l0, 0, 8431258, f+-16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V
	goto c
v:
	o = z
	goto w
x:
	C = B
	goto y
o:
	p = E
	goto p
t:
	H = G
	goto u
}
func Fn8678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var n, b, o, i, p, j, q, k, l, r, s, d, t, f, u, v int32
	var w, x, c, y, z, g, A, B, h, C, D, E, e int32
	var F, G, H, I, J int64
	_, _ = w, B
	n = m.G0
	b = n - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	if l1 != 0 {
		goto d
	}
	i = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	if l2 != 0 {
		goto f
	}
	j = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l8
	if l8 != 0 {
		goto h
	}
	k = 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	if l0 != 0 {
		c = l0
		goto c
	}
	l = 0
	r = 25492436
	s = *(*int32)(unsafe.Add(a, _consts[86]))
	d = m.T0[s].(func(*base.Module, int32, int32) int32)(m, r, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		e = l
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		c = d
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+856))
	v = *(*int32)(unsafe.Add(a, uint32(u)+244))
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, f, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = d
c:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	F = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	g = m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, c, b+32, b+24, b+16, b+8, l7, b, l9)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = base.B2i32(g != 1)
	if g != 1 {
		goto j
	}
	h = 0
k:
	if l0 != 0 {
		e = h
		goto b
	}
	if g != 1 {
		e = h
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	m.T0[D].(func(*base.Module, int32))(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = 0
b:
	m.G0 = b + 80
	return e
d:
	o = Fn28022(m, l1)
	a = m.M
	i = o
	goto e
f:
	p = Fn28022(m, l2)
	a = m.M
	j = p
	goto g
h:
	q = Fn28022(m, l8)
	a = m.M
	k = q
	goto i
a:
	return 0
j:
	h = c
	goto k
}
func Fn8684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, l, b, n, o, e, p, q, r, f, h, g, i, j, s, t int32
	var u, v, w, x, y, z, A, B, C, k, D, E, F, G, H, I int32
	var J, K, d int32
	_, _, _, _, _ = s, v, x, A, J
	c = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if n&2 == c {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		d = c
		goto a
	}
	e = l0 + 20
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(q) <= uint32(p) {
		d = c
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if r&1 != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if f == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto c
	}
	g = f + 4
	i = h
e:
	if l3 != i {
		goto f
	}
	s = Fn11755(m, e, 23118140)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if u&2 == 0 {
		d = c
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	v = Fn11755(m, l0+36, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	d = c
a:
	m.G0 = b + 32
	return d
c:
	x = Fn11755(m, e, b+28)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if z&2 != 0 {
		goto g
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if C != 0 {
		goto i
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	J = m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, H-1, 0, 8560047, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	d = 1
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if j != 0 {
		g = g + 4
		i = j
		goto e
	}
	goto c
b:
	return 0
g:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	A = Fn11755(m, l0+36, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto h
i:
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	D = Fn28022(m, k)
	a = m.M
	E = Fn11258(m, l0+52, k, D)
	a = m.M
	if E == 0 {
		d = c
		goto a
	}
	goto d
	goto d
}
func Fn8808(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, z, b, A, o, f, g, p, B, h, C, q, D, r, E, F int32
	var G, d, s, H, I, J, K, L, i, N, t, O, P, j, u, k int32
	var e, l, Q, R, S, v, T, w, x, y, U, n int32
	c = 0
	z = m.G0
	b = z - 16
	m.G0 = b
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if A == 1 {
		goto e
	}
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	J = m.T0[I].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b+8, 0, b+15)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		n = c
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if L&1 == 0 {
		n = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = *(*int32)(unsafe.Add(a, _consts[87]))
	t = m.T0[N].(func(*base.Module, int32) int32)(m, i<<2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if i != 0 {
		goto g
	}
c:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(U)
	n = t
b:
	m.G0 = b + 16
	return n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o != 0 {
		goto h
	}
i:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(H)
	goto f
h:
	f = c
	g = o
	p = c
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = B + f
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h+9))))
	if C == 0 {
		d = g
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	r = D - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		d = g
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11804(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = G
d:
	s = p + 1
	if uint32(s) < uint32(d) {
		f = f + 16
		g = d
		p = s
		goto j
	}
	goto i
a:
	return 0
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = 0
	u = i
	k = t
	e = P
k:
	l = j + e
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	switch Q - 1 {
	case 0:
		w = 0
		x = e
		goto l
	default:
	case 5:
		v = e
		goto m
	}
	Fn11647(m, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = S
m:
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	w = T + 16
	x = v
l:
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	y = u - 1
	if y != 0 {
		j = j + 16
		u = y
		k = k + 4
		e = x
		goto k
	}
	goto c
	goto c
}
func Fn8975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, b, f, q, r, g, s, h, i, t, u, j, v, k, l, w int32
	var x, n, y, z, c, d, A, o, B, e int32
	p = m.G0
	b = p - 288
	m.G0 = b
	if l3 != 0 {
		goto d
	}
e:
	if l2 == 0 {
		goto b
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	switch r - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
b:
	m.G0 = b + 288
	return
d:
	f = Fn9490(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	if l1 != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l1
	goto e
a:
	return
i:
	base.MemoryCopy(m, f, l0, l1)
	goto j
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	goto b
h:
	n = l0 + 2
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if y != 0 {
		goto k
	}
	c = l1 - 2
l:
	d = Fn9490(m, c&-8+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	o = d + 16
	if c != 0 {
		goto m
	}
n:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(B)
	e = d
	goto c
g:
	j = Fn27833(m, 2, l0+8, b+32, 256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	l = 8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = (k<<(uint(l)%32) | int32(uint32(k)>>(uint(l)%32))) & 65535
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	w = Fn11854(m, 0, 8953755, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = w
	goto c
f:
	g = Fn27833(m, 1, l0+4, b+32, 256)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	i = 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = (h<<(uint(i)%32) | int32(uint32(h)>>(uint(i)%32))) & 65535
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	t = Fn11854(m, 0, 8953744, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = t
	goto c
k:
	z = Fn28022(m, n)
	a = m.M
	c = z
	goto l
m:
	base.MemoryCopy(m, o, n, c)
	goto n
}
func Fn9089(m *base.Module, l0 int32) {
	a := m.M
	var f, g, y, n, o, z, p, d, h, q, r, s, A, i, t, j int32
	var b, c, B, u, v, w, C, k, D, l, E, x, e, F, G, H int32
	f = 0
d:
	g = f + 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+f))))
	if y == 32 {
		f = g
		goto d
	}
	if g == 1 {
		goto b
	}
	n = 1
	o = l0 + g - n
	z = Fn28022(m, o)
	a = m.M
	p = z + n
	if p == 0 {
		goto b
	}
	base.MemoryCopy(m, l0, o, p)
b:
	d = l0
e:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch h - 32 {
	case 0, 14:
		goto f
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto a
	default:
	}
	if h != 91 {
		goto g
	}
	q = 0
h:
	if q != 0 {
		goto a
	}
	r = 91
	s = Fn28014(m, l0, r)
	a = m.M
	A = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if A == r {
		goto i
	}
	i = 0
j:
	if i != 0 {
		goto k
	}
l:
	return
a:
	d = d + 1
	goto e
f:
	H = 95
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(H)
	goto a
g:
	q = h
	goto h
i:
	i = s
	goto j
k:
	t = i
m:
	j = t + 1
	b = 0
n:
	c = b + j
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	u = B - 9
	if 23 < uint32(u) {
		goto c
	}
	if int32(1)<<(uint(u)%32)&8388627 == 0 {
		goto c
	}
	b = b + 1
	goto n
o:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(G)
	goto l
p:
	v = 93
	w = Fn28014(m, c, v)
	a = m.M
	C = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if C == v {
		goto q
	}
	k = 0
r:
	if k != 0 {
		goto s
	}
	D = Fn28022(m, c)
	a = m.M
	l = D + j + b
t:
	if b != 0 {
		goto u
	}
	e = l
v:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if F == 91 {
		t = e
		goto m
	}
	goto o
c:
	goto p
q:
	k = w
	goto r
s:
	l = k + 1
	goto t
u:
	E = Fn28022(m, c)
	a = m.M
	x = E + 1
	if x != 0 {
		goto w
	}
x:
	e = l - b
	goto v
w:
	base.MemoryCopy(m, j, c, x)
	goto x
}
func Fn9192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, b, g, k, h, q, r, s, c, d, t, u, v, l, w, x int32
	var n, y, z, A, B, C, D, E, e, F, G, H, o, i, I, J int32
	var f, K, j, L int32
	p = m.G0
	b = p - 272
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 0 <= k {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	D = Fn27972(m, l1, 1, l2, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if F < 0 {
		goto h
	}
	H = Fn27949(m, e)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if H == 0 {
		i = o
		goto c
	}
	Fn27950(m, e)
	a = m.M
	i = o
c:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	J = int32(uint32(i)>>4)&1<<3&8 | I&65527
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(J)
	f = D
b:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if K == 1 {
		goto i
	}
d:
	m.G0 = b + 272
	return f
g:
	h = Fn12026(m, k, l1, l2)
	a = m.M
	if h != -1 {
		c = h
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[88]))
	if q != 27 {
		c = h
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	s = Fn12026(m, r, l1, l2)
	a = m.M
	c = s
e:
	if c < 0 {
		goto j
	}
	if c != 0 {
		f = c
		goto b
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	B = A | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(B)
	f = 0
	goto b
j:
	d = *(*int32)(unsafe.Add(a, _consts[88]))
	if d == 6 {
		f = 0
		goto b
	}
	if d == 27 {
		goto f
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+85)))
	if t&1 != 0 {
		goto k
	}
	u = Fn8977(m, d, b+16, 256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	l = 0
	Fn9221(m, l0, l, 8, l, 3, 8569040, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[88]))
	n = x
l:
	if n == 8 {
		goto f
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	z = y | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(z)
f:
	f = c
	goto b
k:
	n = d
	goto l
a:
	return 0
h:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	i = G
	goto c
i:
	j = 0
	Fn7456(m, j, j, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn9212(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, c, o, p, q, f, r, d, s, g, e, t, u int32
	var v, w, x, y, z, A, B, C, D, E, h, i, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, j int32
	_, _ = p, Q
	k = m.G0
	b = k - 32
	m.G0 = b
	l = Fn11261(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	if l1 != 0 {
		goto b
	}
c:
	m.G0 = b + 32
	return
a:
	return
b:
	c = l1
d:
	o = *(*int32)(unsafe.Add(a, _consts[90]))
	p = Fn9574(m, b, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(f-1) <= 77 {
		goto e
	}
	d = 0
f:
	s = *(*int32)(unsafe.Add(a, _consts[91]))
	if d != 0 {
		goto g
	}
	g = 8969948
h:
	e = Fn9977(m, s, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	v = *(*int32)(unsafe.Add(a, _consts[90]))
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9651(m, v, w, 8867211, 4, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn11805(m, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[90]))
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn9656(m, z, A, 8849590, 7, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[90]))
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h != 0 {
		goto i
	}
	i = 9357320
j:
	Fn9657(m, D, E, 8828443, 11, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[90]))
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn9655(m, G, H, 8393215, 8, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[90]))
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	Fn9654(m, K, L, 8753455, 11, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = Fn11309(m, P, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if j != 0 {
		c = j
		goto d
	}
	goto c
e:
	r = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[92])))
	d = r
	goto f
g:
	g = d
	goto h
i:
	i = h
	goto j
}
func Fn9244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, u, c, n, v, w, x, y, z, A, B, d, C, i, D, j int32
	var e, f, o, E, F, b, G, p, H, q, r, k, I, s, l, g int32
	var h, J, K, L, N, O int32
	_ = z
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if n == 0 {
		d = c
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if v&1 != 0 {
		d = c
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if w == x {
		d = c
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	z = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, y, 0, l0+104)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = B
b:
	if d == 23128220 {
		goto f
	}
	i = l2
g:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	if l2 == 0 {
		goto h
	}
	j = l1
	e = l2
	f = 0
i:
	if uint32(i) < uint32(e) {
		goto j
	}
	o = e
k:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	b = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, l0, j, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if b <= 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = H + b
	q = b + f
	r = e - b
	if r != 0 {
		j = j + b
		e = r
		f = q
		goto i
	}
	k = q
d:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	if (I^D)&8 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if s == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if l == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	if g == 0 {
		goto a
	}
	h = 0
	J = *(*int32)(unsafe.Add(a, uint32(g)+16))
	K = *(*int32)(unsafe.Add(a, uint32(g)+20))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, l, 8, h, h, h, J, K, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
a:
	O = m.G0
	m.G0 = O + 32
	return k
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	i = C
	goto g
h:
	k = 0
	goto d
j:
	o = i
	goto k
l:
	if f != 0 {
		goto m
	}
	p = b
n:
	k = p
	goto d
m:
	p = f
	goto n
}
func Fn9348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, c, n, z, i, t, A, B, C, D, E, F, G, H, I, j int32
	var J, K, u, f, o, L, N, O, P, Q, R, e, p, g, S, q int32
	var T, v, U, h, V, w, r, W, X, k, Y, Z, aa, l, x, ab int32
	var ac, ad, b int32
	var d, ae, s float64
	y = m.G0
	c = y - 16
	m.G0 = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if base.B2i32(n != 253)&base.B2i32(n != 7) == 0 {
		goto h
	}
	h = -1
	if l3 == 0 {
		b = h
		goto a
	}
	if n != 6 {
		b = h
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch V - 4 {
	case 0:
		goto i
	default:
		b = h
	case 2:
		goto j
	}
a:
	m.G0 = c + 16
	return b
c:
	b = -1
	goto a
h:
	z = m.G0
	i = z - 16
	m.G0 = i
	t = -1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch A - 2 {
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
	default:
		p = t
	}
e:
	m.G0 = i + 16
	if p != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 0 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if S == 254 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	if v&65280 != 0 {
		goto p
	}
q:
	b = 0
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	p = 0
	goto e
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < o {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o <= 47 {
		goto r
	}
s:
	O = Fn11349(m, f+16, L, i+12)
	a = m.M
	if O == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Q = Fn11333(m, u, P)
	a = m.M
	e = Q
	goto b
n:
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(d)<<1) {
		goto t
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto u
	}
	j = base.I32_trunc_sat_f64_s(d)
	s = d
f:
	if base.F64_ne(s, base.F64_convert_i32_s(j)) != 0 {
		p = t
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = Fn11333(m, J, j)
	a = m.M
	e = K
	goto b
m:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = Fn11333(m, F, G)
	a = m.M
	e = H
	goto b
l:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = Fn11333(m, D, 1)
	a = m.M
	e = E
	goto b
k:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = Fn11333(m, B, 0)
	a = m.M
	e = C
	goto b
t:
	j = 0
	s = d
	goto f
u:
	I = Fn11723(m, d)
	a = m.M
	ae = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = I
	s = ae
	goto f
d:
	R = Fn11331(m, u, f)
	a = m.M
	e = R
	goto b
r:
	if o != 45 {
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((N-58)&255) < 246 {
		goto d
	}
	goto s
p:
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = U + 1
	goto q
g:
	if l < 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if uint32(ab) <= uint32(l) {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(x+l)+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac<<2)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad
	b = 0
	goto a
j:
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = int32(*(*int8)(unsafe.Add(a, uint32(r)+16)))
	if 57 < W {
		b = h
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)+12))
	k = 0
	Y = Fn11638(m, r+16, X, c+8, k, k, k, k)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto v
	}
	if Y != 4 {
		b = h
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = aa
	goto g
i:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	l = w
	goto g
v:
	return 0
}
func Fn9355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aY, o, ad, aZ, i, j, a0, a1, a2, ae, a3, af, a4, ag, ah, p int32
	var a5, a6, ai, A, B, k, C, aj, a7, a8, a9, ak, ba, al, bb, am int32
	var an, q, bc, bd, ao, D, E, l, r, ap, be, bf, bg, aq, bh, ar int32
	var bi, as, at, s, bj, bk, au, F, G, d, n, av, bl, bm, bn, aw int32
	var bo, ax, bp, ay, az, t, bq, br, aA, H, I, e, b, J, u, bs int32
	var K, L, g, aB, N, aC, O, aD, P, aE, aF, aG, Q, bt, aH, R int32
	var aI, aJ, v, bu, f, w, aK, bv, bw, bx, aL, by, aM, bz, aN, aO int32
	var x, bA, bB, aP, S, T, aQ, bC, bD, U, V, bE, aR, W, aS, y int32
	var z, bF, aT, bG, bH, aU, X, aV, Y, Z, h, aa int32
	var c, aW, ab, aX, bI, ac float64
	_ = bC
	aY = m.G0
	o = aY - 16
	m.G0 = o
	ad = -1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch aZ - 2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	default:
		aa = ad
	}
j:
	m.G0 = o + 16
	return aa
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	aa = 0
	goto j
B:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = int32(*(*int8)(unsafe.Add(a, uint32(b)+16)))
	if 57 < J {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if J <= 47 {
		goto C
	}
D:
	K = b + 16
	L = o + 12
	g = 0
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	N = base.B2i32(aB == 45)
	aC = K + N
	O = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	if base.B2i32(O == 48)&base.B2i32(2 <= uint32(u)) != 0 {
		f = g
		goto b
	}
	aD = u - N
	if 10 < aD {
		f = g
		goto b
	}
	if base.B2i32(aD == 10)&base.B2i32(51 <= O) != 0 {
		f = g
		goto b
	}
	P = O - 48
	*(*int32)(unsafe.Add(a, uint32(L))) = P
	if aB == 45 {
		goto E
	}
	aE = 1
F:
	if u != aE {
		goto G
	}
	v = P
H:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bu == 45 {
		goto I
	}
	if v < 0 {
		f = g
		goto b
	}
J:
	f = 1
b:
	if f == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aK = 0
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bv&4 != 0 {
		goto K
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+(bz|w)<<2)))
	if aN == -1 {
		S = aK
		goto d
	}
	aO = aN
L:
	x = aO + aM
	bA = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if bA != w {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if bB != 0 {
		goto k
	}
	T = x
l:
	h = T
	goto a
A:
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c)<<1) {
		goto M
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto N
	}
	d = base.I32_trunc_sat_f64_s(c)
	ac = c
m:
	if base.F64_ne(ac, base.F64_convert_i32_s(d)) != 0 {
		aa = ad
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = 0
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if bl&4 != 0 {
		goto O
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+(bp|d)<<2)))
	if ay == -1 {
		H = av
		goto e
	}
	az = ay
P:
	t = az + ax
	bq = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if bq != d {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if br != 0 {
		goto n
	}
	I = t
o:
	h = I
	goto a
z:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	ap = 0
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if be&4 != 0 {
		goto Q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+12))
	as = *(*int32)(unsafe.Add(a, uint32(ar+(bi|r)<<2)))
	if as == -1 {
		F = ap
		goto f
	}
	at = as
R:
	s = at + ar
	bj = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if bj != r {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if bk != 0 {
		goto p
	}
	G = s
q:
	h = G
	goto a
y:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = 1
	aj = 0
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if a7&4 != 0 {
		goto S
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+12))
	am = *(*int32)(unsafe.Add(a, uint32(al+(bb|C)<<2)))
	if am == -1 {
		D = aj
		goto g
	}
	an = am
T:
	q = an + al
	bc = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bc != C {
		goto r
	}
	bd = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if bd != 0 {
		goto r
	}
	E = q
s:
	h = E
	goto a
x:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if a0&4 != 0 {
		goto U
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(af+(a4|j)<<2)))
	if ag == -1 {
		A = j
		goto h
	}
	ah = ag
V:
	p = ah + af
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a5 != j {
		goto t
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if a6 != 0 {
		goto t
	}
	B = p
u:
	h = B
	goto a
h:
	B = A
	goto u
U:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(j) < uint32(a1) {
		goto W
	}
X:
	B = 0
	goto u
W:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ae = a2 + 0
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if a3 != 0 {
		A = ae
		goto h
	}
	goto X
Y:
	A = j
	goto h
t:
	ai = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ai != -1 {
		ah = ai
		goto V
	}
	goto Y
g:
	E = D
	goto s
S:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(C) < uint32(a8) {
		goto Z
	}
aa:
	E = 0
	goto s
Z:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ak = a9 + 16
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+8)))
	if ba != 0 {
		D = ak
		goto g
	}
	goto aa
ab:
	D = aj
	goto g
r:
	ao = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ao != -1 {
		an = ao
		goto T
	}
	goto ab
f:
	G = F
	goto q
Q:
	bf = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(r) < uint32(bf) {
		goto ac
	}
ad:
	G = 0
	goto q
ac:
	bg = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aq = bg + r<<4
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+8)))
	if bh != 0 {
		F = aq
		goto f
	}
	goto ad
ae:
	F = ap
	goto f
p:
	au = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if au != -1 {
		at = au
		goto R
	}
	goto ae
M:
	d = 0
	ac = c
	goto m
N:
	aW = float64(4.294967296e+09)
	ab = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), aW)), c)
	if base.F64_lt(ab, float64(0)) != 0 {
		goto af
	}
	aX = ab
ag:
	bI = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = base.I32_trunc_sat_f64_u(aX)
	ac = bI
	goto m
af:
	aX = base.F64_add(base.F64_ceil(ab), aW)
	goto ag
e:
	I = H
	goto o
O:
	bm = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(d) < uint32(bm) {
		goto ah
	}
ai:
	I = 0
	goto o
ah:
	bn = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aw = bn + d<<4
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+8)))
	if bo != 0 {
		H = aw
		goto e
	}
	goto ai
aj:
	H = av
	goto e
n:
	aA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aA != -1 {
		az = aA
		goto P
	}
	goto aj
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aQ == 0 {
		goto ak
	}
	U = aQ
al:
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(V+(bE|U)<<2)))
	if aR == -1 {
		goto am
	}
	W = aR + V
	aS = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if aS == b {
		Y = W
		goto v
	}
	y = W
	z = aS
an:
	bF = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bF != U {
		goto i
	}
	if z == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aT != bG {
		goto i
	}
	bH = Fn28009(m, z+16, b+16, aT)
	a = m.M
	if bH == 0 {
		Y = y
		goto v
	}
i:
	aU = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if aU == -1 {
		goto ao
	}
	X = aU + V
	aV = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if aV != b {
		y = X
		z = aV
		goto an
	}
	Y = X
v:
	Z = Y
w:
	h = Z
	goto a
C:
	if J != 45 {
		goto c
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if uint32((bs-58)&255) < 246 {
		goto c
	}
	goto D
E:
	aE = 2
	goto F
G:
	aF = N ^ -1 + u
	aG = P
	Q = aC + 1
ap:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aH = (bt - 48) & 255
	if 9 < uint32(aH) {
		f = g
		goto b
	}
	R = aG*10 + aH
	*(*int32)(unsafe.Add(a, uint32(L))) = R
	aI = 1
	aJ = aF - aI
	if aJ != 0 {
		aF = aJ
		aG = R
		Q = Q + aI
		goto ap
	}
	v = R
	goto H
I:
	if v-1 < 0 {
		f = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 0 - v
	goto J
d:
	T = S
	goto l
K:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(w) < uint32(bw) {
		goto aq
	}
ar:
	T = 0
	goto l
aq:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = bx + w<<4
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+8)))
	if by != 0 {
		S = aL
		goto d
	}
	goto ar
as:
	S = aK
	goto d
k:
	aP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aP != -1 {
		aO = aP
		goto L
	}
	goto as
ak:
	bC = Fn11774(m, b)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = bD
	goto al
am:
	Z = 0
	goto w
ao:
	Z = 0
	goto w
}
func Fn9490(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, v, b, w, x, y, z, k, d, f, l, g, n, o, A, h int32
	var p, q, r, e, i, B, s, C, j, t, D, E, F, G, H, I int32
	var J, c, K int32
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[93]))
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w != 0 {
		goto d
	}
	k = 8
	if uint32(l0) <= uint32(k) {
		goto e
	}
	d = l0
f:
	if uint32(l0) <= 3072 {
		goto g
	}
	if uint32(l0) <= 2093056 {
		goto h
	}
	H = Fn9454(m, b, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = H
b:
	K = m.G0
	m.G0 = K + 32
	return c
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+208))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		c = y
		goto b
	}
a:
	return 0
e:
	d = k
	goto f
i:
	Fn9440(m, 8904480)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f = d - 1
	if uint32(l0) <= 64 {
		goto j
	}
	l = base.I32_clz(f)
	g = int32(uint32(f)>>(uint(29-l)%32)) - l<<2 + 104
k:
	n = g << 2
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[94])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = o + A
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(h) < uint32(p) {
		goto l
	}
	q = h
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	r = b + n + 20
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	if e != 0 {
		goto n
	}
	D = Fn9452(m, b, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = D
	goto b
j:
	g = int32(uint32(f) >> 3)
	goto k
l:
	q = p
	goto m
n:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	c = e
	goto b
o:
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = e + o - 4
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	j = B ^ (C ^ s)
	t = 8
	if i != int32(uint32((j^base.I32_rotr(j, int32(16)))&-16711936)>>(uint(t)%32))^base.I32_rotr(j, t) {
		goto i
	}
	goto p
h:
	F = Fn9453(m, b, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = F
	goto b
}
func Fn9622(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, b, k, l, n, o, p, e, q, g, r, s, t, u, h int32
	var v, w, x, y, z, d, A, B, C, D, E, F, i, G, f, H int32
	var I, J, K int32
	var L, N int64
	_, _ = s, C
	j = m.G0
	c = j - 16
	m.G0 = c
	b = Fn9441(m, 332)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.MemoryCopy(m, b, l0, int32(332))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	Fn9862(m, b, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn11888(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1 | q | 397320
	g = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if g != 0 {
		goto e
	}
	h = e
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+76)))
	x = Fn11712(m, v, base.B2i32(w == 1))
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[96]))
	d = m.T0[z].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	C = Fn11293(m, B, d, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if E&64 != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	i = F - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto c
	}
	Fn28045(m, d)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if G == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if H == 10 {
		goto g
	}
d:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if I&2 != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn11375(m, b, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return b
a:
	return 0
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+76)))
	s = Fn9609(m, b, g, b+44, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[95]))
	h = u
	goto f
g:
	L = *(*int64)(unsafe.Add(a, uint32(f)+16))
	N = int64(*(*uint16)(unsafe.Add(a, uint32(f+24))))
	if L^7089061012371043411|(N^25964) == 0 {
		goto b
	}
	goto d
	goto d
}
func Fn9630(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, K, L, t, e, N, O, i, P, Q, u, f, v, R, w int32
	var c, x, y, S, z, A, d, B, C, T, U, V, j, k, l, W int32
	var D, n, o, p, E, F, G, q, H, r, X, Y, I, Z, J, aa int32
	var g, s int32
	b = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h != 0 {
		goto d
	}
	e = b
e:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i != 0 {
		goto f
	}
	f = 0
g:
	v = 1
	if e != 0 {
		goto h
	}
	c = N
	x = v
	y = b
i:
	if f != 0 {
		goto j
	}
	A = v
	d = O
	B = b
k:
	if c == d {
		s = 1
		goto b
	}
	if (B|y)&x&A&1 == 0 {
		g = b
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if C != T {
		g = b
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if U != V {
		g = b
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j != k {
		goto l
	}
m:
	if C == 2 {
		goto n
	}
	if e != 0 {
		goto o
	}
	I = c + 56
p:
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if f != 0 {
		goto q
	}
	J = d + 56
r:
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	g = base.B2i32(Z == aa)
a:
	s = g
b:
	return s
d:
	K = *(*int32)(unsafe.Add(a, uint32(h)+16))
	L = *(*int32)(unsafe.Add(a, _consts[99]))
	if K == L {
		goto s
	}
	t = 0
t:
	e = t
	goto e
s:
	t = h
	goto t
f:
	P = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Q = *(*int32)(unsafe.Add(a, _consts[99]))
	if P == Q {
		goto u
	}
	u = 0
v:
	f = u
	goto g
u:
	u = i
	goto v
h:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+54)))
	w = int32(uint32(R) >> 7)
	c = e + 48
	x = w
	y = w
	goto i
j:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+54)))
	z = int32(uint32(S) >> 7)
	A = z
	d = f + 48
	B = z
	goto k
l:
	l = *(*int32)(unsafe.Add(a, uint32(j)+12))
	W = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l != W {
		g = b
		goto a
	}
	D = 16
	n = 0
	if l == n {
		r = n
		goto c
	}
	o = j + D
	p = k + D
	E = l
w:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if F == G {
		goto x
	}
	r = F - G
c:
	if r != 0 {
		g = b
		goto a
	}
	goto m
x:
	q = 1
	H = E - q
	if H != 0 {
		o = o + q
		p = p + q
		E = H
		goto w
	}
	r = n
	goto c
n:
	X = *(*int32)(unsafe.Add(a, uint32(c)+68))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+68))
	s = base.B2i32(X == Y)
	goto b
o:
	I = e + 212
	goto p
q:
	J = f + 212
	goto r
}
func Fn9736(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, aK, d, b, aL, ah, B, o, aM, aN, C, D, aO, ai, aP, E int32
	var F, aQ, aj, G, p, q, f, aR, ak, aS, H, I, aT, al, aU, J int32
	var K, aV, am, s, an, g, L, ao, t, ap, aW, u, aX, aY, N, aZ int32
	var a0, O, v, a1, a2, a3, a4, a5, a6, aq, a7, ar, as, at, a8, a9 int32
	var P, Q, ba, au, R, av, w, x, bb, aw, bc, bd, ax, S, ay, T int32
	var y, be, az, c, h, bf, aA, bg, U, V, bh, aB, bi, W, X, bj int32
	var aC, e, aD, bk, bl, Y, Z, bm, aE, aa, ab, bn, aF, i, j, r int32
	var k, bo, aG, bp, ac, ad, bq, aH, br, ae, af, bs, aI, z, aJ, l int32
	var ag, n int32
	_ = a8
	A = 0
	aK = m.G0
	d = aK - 32
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, _consts[100]))
	if b == A {
		n = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aL&64 != 0 {
		goto r
	}
	ah = 262
s:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ah
	B = d + 12
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aM&4 != 0 {
		goto t
	}
	if o != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
h:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ak = aR & 4
	if ak != 0 {
		goto v
	}
	if uint32(q) <= uint32(f) {
		g = p
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = f
	K = aU + f*24 + 8
w:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aV != 0 {
		s = J
		goto i
	}
	am = J + 1
	if q != am {
		J = am
		K = K + 24
		goto w
	}
	g = p
b:
	L = g
x:
	if L == 0 {
		goto y
	}
	ao = L
z:
	t = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+6)))
	if aW&4 == 0 {
		O = ap
		goto j
	}
	u = Fn9474(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	base.MemoryCopy(m, u, aY, int32(156))
	N = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if aZ&64 != 0 {
		O = u
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = a0 + 1
	O = u
j:
	v = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	Fn10039(m, O, a1, a2, v, 1, d+16, v, v)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[52]))
	if a4 != 0 {
		n = v
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if a5&32 == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[101]))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(a6) <= uint32(int32(uint32(aq-1)>>2)) {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[102]))
	ar = *(*int32)(unsafe.Add(a, uint32(a7+aq)))
	if ar != 0 {
		n = ar
		goto a
	}
l:
	as = *(*int32)(unsafe.Add(a, _consts[103]))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if at == 0 {
		goto A
	}
	P = at
B:
	Q = *(*int32)(unsafe.Add(a, uint32(as)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(as)+12))
	au = *(*int32)(unsafe.Add(a, uint32(Q+(ba|P)<<2)))
	if au == -1 {
		goto C
	}
	R = au + Q
	av = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if av == l1 {
		T = R
		goto m
	}
	w = R
	x = av
D:
	bb = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bb != P {
		goto f
	}
	if x == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aw != bc {
		goto f
	}
	bd = Fn28009(m, x+16, l1+16, aw)
	a = m.M
	if bd == 0 {
		T = w
		goto m
	}
f:
	ax = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if ax == -1 {
		goto E
	}
	S = ax + Q
	ay = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if ay != l1 {
		w = S
		x = ay
		goto D
	}
	T = S
m:
	y = T
n:
	if y != 0 {
		goto F
	}
	az = d + 12
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = *(*int32)(unsafe.Add(a, uint32(az)))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = bf & 4
	if aA != 0 {
		goto G
	}
	if uint32(c) <= uint32(h) {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	W = h
	X = bi + h*24 + 8
H:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bj != 0 {
		e = W
		goto o
	}
	aC = W + 1
	if c != aC {
		W = aC
		X = X + 24
		goto H
	}
c:
	j = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aG = bo & 4
	if aG != 0 {
		goto I
	}
	if uint32(r) <= uint32(k) {
		l = j
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ae = k
	af = br + k*24 + 8
J:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bs != 0 {
		z = ae
		goto p
	}
	aI = ae + 1
	if r != aI {
		ae = aI
		af = af + 24
		goto J
	}
	l = j
d:
	ag = l
K:
	if ag != 0 {
		ao = ag
		goto z
	}
	n = j
a:
	m.G0 = d + 32
	return n
r:
	ah = 6
	goto s
g:
	*(*int32)(unsafe.Add(a, uint32(B))) = G
	goto h
q:
	G = o
	goto g
u:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = 0
	F = aP + 8
L:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aQ != 0 {
		G = E
		goto g
	}
	aj = E + 1
	if o != aj {
		E = aj
		F = F + 24
		goto L
	}
	goto q
M:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = 0
	D = aN + 8
N:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aO != 0 {
		G = C
		goto g
	}
	ai = C + 1
	if o != ai {
		C = ai
		D = D + 16
		goto N
	}
	goto q
t:
	if o != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	goto h
i:
	if uint32(q) <= uint32(s) {
		g = p
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ak != 0 {
		goto O
	}
	g = an + s*24
	goto b
v:
	if uint32(q) <= uint32(f) {
		g = p
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = f
	I = aS + f<<4 + 8
P:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aT != 0 {
		s = H
		goto i
	}
	al = H + 1
	if q != al {
		H = al
		I = I + 16
		goto P
	}
	g = p
	goto b
O:
	L = an + s<<4
	goto x
y:
	n = A
	goto a
k:
	return 0
A:
	a8 = Fn11774(m, l1)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = a9
	goto B
C:
	y = 0
	goto n
E:
	y = 0
	goto n
F:
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	n = be
	goto a
o:
	if uint32(c) <= uint32(e) {
		goto c
	}
	aD = c - 1
	if aA != 0 {
		goto Q
	}
	if e == aD {
		i = c
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aa = bl + e*24 + 32
	ab = e + 1
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bn == 0 {
		goto S
	}
	i = ab
e:
	*(*int32)(unsafe.Add(a, uint32(az))) = i
	goto c
G:
	if uint32(c) <= uint32(h) {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	U = h
	V = bg + h<<4 + 8
T:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bh != 0 {
		e = U
		goto o
	}
	aB = U + 1
	if c != aB {
		U = aB
		V = V + 16
		goto T
	}
	goto c
U:
	Y = bk + e<<4 + 24
	Z = e + 1
V:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bm == 0 {
		goto W
	}
	i = Z
	goto e
Q:
	if e == aD {
		i = c
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto U
W:
	aE = Z + 1
	if aE != c {
		Y = Y + 16
		Z = aE
		goto V
	}
	i = c
	goto e
S:
	aF = ab + 1
	if aF != c {
		aa = aa + 24
		ab = aF
		goto R
	}
	i = c
	goto e
p:
	if uint32(r) <= uint32(z) {
		l = j
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aG != 0 {
		goto X
	}
	l = aJ + z*24
	goto d
I:
	if uint32(r) <= uint32(k) {
		l = j
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ac = k
	ad = bp + k<<4 + 8
Y:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bq != 0 {
		z = ac
		goto p
	}
	aH = ac + 1
	if r != aH {
		ac = aH
		ad = ad + 16
		goto Y
	}
	l = j
	goto d
X:
	ag = aJ + z<<4
	goto K
}
func Fn9862(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, d, i, j, k, c, e, l int32
	var f, b int64
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 17592186044417
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if h&4 != 0 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	d = base.B2i32(g == 1)
	Fn11260(m, l0+88, 8, 0, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn11260(m, l0+132, 8, 0, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn11260(m, l0+44, 8, 3166, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 23223184
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+304)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f
	if l1 == c {
		goto b
	}
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+188)) = b
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+196)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+204)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+212)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+220)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+228)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+244)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+252)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+260)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+268)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+276)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+284)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+292)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = e
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l != 1 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+320)) = 0
b:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1073745920
	goto d
a:
	return
}
func Fn10356(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, k, l, w, x, d, y, e, n, o, z, f, p, g, q int32
	var A, B, b, C, D, E, F, c, G, h, H, I, i, r, J, K int32
	var j, L, s, N, t, O, P, Q, R int32
	_ = E
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + k
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if w == 0 {
		goto f
	}
	d = l
g:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + y
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if n == 12 {
		goto h
	}
	f = e
	p = n
i:
	if p&255 != 10 {
		b = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	q = g + 8
	A = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if A == 0 {
		b = q
		goto b
	}
	Fn10354(m, g, d, l1, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = q
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if G == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + I
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	if r&65280 == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = J + 1
c:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if L == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	t = N - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11804(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = m.G0
	m.G0 = R + 32
	return Q + 28
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10105(m, k, l0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		d = 25638056
		goto g
	}
a:
	return 0
b:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[105])))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, b, b, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = b
	goto j
h:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	f = o
	p = z
	goto i
}
func Fn10365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, c, f, F, ac, d, q, j, ad, r, s, g, G, t, H, u int32
	var I, v, J, K, L, w, ae, N, x, O, P, k, af, e, ag, ah int32
	var ai, aj, ak, b, Q, al, am, y, z, an, R, A, S, l, n, ao int32
	var T, ap, aq, U, B, V, C, o, ar, as, h, at, au, av, W, aw int32
	var X, ax, Y, Z, p, ay, az, aa, D, aA, E, aB, aC, i int32
	_ = al
	ab = m.G0
	c = ab - 16
	m.G0 = c
	f = l1
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if F != 4 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
f:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if at&4 != 0 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(X+(ax|h)<<2)))
	if Y != -1 {
		goto n
	}
g:
	D = 0
o:
	if D != 0 {
		i = D
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = aA
h:
	aB = Fn10087(m, l0, E)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto d
	}
	i = aB
b:
	m.G0 = c + 16
	return i
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q == 0 {
		goto p
	}
	y = Q
q:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = *(*int32)(unsafe.Add(a, uint32(z+(an|y)<<2)))
	if R == -1 {
		goto r
	}
	A = R + z
	S = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if S == b {
		C = A
		goto i
	}
	l = A
	n = S
s:
	ao = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ao != y {
		goto e
	}
	if n == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if T != ap {
		goto e
	}
	aq = Fn28009(m, n+16, b+16, T)
	a = m.M
	if aq == 0 {
		C = l
		goto i
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if U == -1 {
		goto t
	}
	B = U + z
	V = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if V != b {
		l = B
		n = V
		goto s
	}
	C = B
i:
	o = C
j:
	if o != 0 {
		i = o
		goto b
	}
	ar = Fn10089(m, l0, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	i = ar
	goto b
u:
	ah = Fn10098(m, l0, f, c, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	switch ah - 4 {
	case 0:
		goto v
	default:
	case 2:
		goto w
	}
	i = 0
	goto b
x:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	f = ag + 8
	goto k
y:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	q = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < q {
		b = d
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q <= 47 {
		goto z
	}
A:
	r = d + 16
	s = c + 12
	g = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	t = base.B2i32(G == 45)
	H = r + t
	u = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	if base.B2i32(u == 48)&base.B2i32(2 <= uint32(j)) != 0 {
		e = g
		goto a
	}
	I = j - t
	if 10 < I {
		e = g
		goto a
	}
	if base.B2i32(I == 10)&base.B2i32(51 <= u) != 0 {
		e = g
		goto a
	}
	v = u - 48
	*(*int32)(unsafe.Add(a, uint32(s))) = v
	if G == 45 {
		goto B
	}
	J = 1
C:
	if j != J {
		goto D
	}
	k = v
E:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if af == 45 {
		goto F
	}
	if k < 0 {
		e = g
		goto a
	}
G:
	e = 1
a:
	if e != 0 {
		goto f
	}
	b = d
	goto c
l:
	switch F - 6 {
	case 0:
		goto y
	default:
		goto u
	case 4:
		goto x
	}
z:
	if q != 45 {
		b = d
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((ad-58)&255) < 246 {
		b = d
		goto c
	}
	goto A
B:
	J = 2
	goto C
D:
	K = t ^ -1 + j
	L = v
	w = H + 1
H:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	N = (ae - 48) & 255
	if 9 < uint32(N) {
		e = g
		goto a
	}
	x = L*10 + N
	*(*int32)(unsafe.Add(a, uint32(s))) = x
	O = 1
	P = K - O
	if P != 0 {
		K = P
		L = x
		w = w + O
		goto H
	}
	k = x
	goto E
F:
	if k-1 < 0 {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0 - k
	goto G
v:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ak
	goto f
w:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	b = aj
	goto c
d:
	return 0
p:
	al = Fn11774(m, b)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = am
	goto q
r:
	o = 0
	goto j
t:
	o = 0
	goto j
m:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(au) <= uint32(h) {
		E = h
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = av + h<<4
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if aw == 0 {
		E = h
		goto h
	}
	i = W
	goto b
n:
	Z = Y
I:
	p = Z + X
	ay = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if ay != h {
		goto J
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if az == 0 {
		D = p
		goto o
	}
J:
	aa = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aa != -1 {
		Z = aa
		goto I
	}
	goto g
	goto g
}
func Fn10434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, e, i, p, q, d, r, j, k, s, t, u, c, v, w, x int32
	var y, l, b, z, f, A, B, g, n, C int32
	var o float64
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if h != 4 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if r&1 == 0 {
		goto g
	}
	k = d - 1
	if k < d {
		l = k
		goto c
	}
	o = float64(-2.147483649e+09)
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	if l1 == 0 {
		b = l0
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if s&32 != 0 {
		b = l0
		goto a
	}
	t = Fn11183(m, l1, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	b = l0
a:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+27)))
	if z == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	g = l3 + B
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	if n&65280 == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = C + 1
d:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	b = l0
	goto a
e:
	if l1 != 0 {
		goto i
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if w&1 == 0 {
		goto j
	}
	Fn11704(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	b = c
	goto a
f:
	if h != 10 {
		c = l0
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = e + 8
	p = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if p == 0 {
		c = i
		goto e
	}
	Fn11182(m, e, 0, l2, l3)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = i
		goto a
	}
b:
	return
g:
	j = d + 1
	if d <= j {
		l = j
		goto c
	}
	o = float64(2.147483648e+09)
	goto h
i:
	Fn11184(m, l1, c, 0, l2, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	b = c
	goto a
j:
	Fn11702(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	b = c
	goto a
}
func Fn10838(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, e, d, s, t, c, u, g, h, i, v, w, x, y, j, k int32
	var z, l, n, A, B, C, o, b, D, E, F, G, H, I, J, p int32
	var q, K, L, N, f int32
	var O int64
	_ = I
	r = m.G0
	e = r - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s == 7 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j == 10 {
		goto e
	}
	l = d
	n = j
f:
	switch n&255 - 2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	case 8, 9, 13, 15:
		goto o
	case 10:
		goto p
	case 11:
		goto q
	case 12:
		goto r
	case 14:
		goto s
	case 16:
		goto t
	case 17:
		goto u
	default:
		o = 8710982
	}
v:
	b = o
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	Fn11872(m, 2, 8679651, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+12)) = -1
	G = *(*int32)(unsafe.Add(a, _consts[52]))
	if G != 0 {
		goto w
	}
	I = 25493620
	J = *(*int32)(unsafe.Add(a, _consts[106]))
	p = J - 1
	*(*int32)(unsafe.Add(a, _consts[106])) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p == 0 {
		goto x
	}
y:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if K != 1 {
		f = q
		goto c
	}
	L = Fn10127(m, l0, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	f = L
c:
	m.G0 = e + 16
	return f
d:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = Fn9465(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 111669149697
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = O
	h = l0 + t
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	i = Fn11286(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	w = Fn11282(m, i, 0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+y)+12)) = w
		f = l1 + 28
		goto c
	}
b:
	return 0
t:
	o = 8705109
	goto v
h:
	b = 8780740
	goto a
g:
	b = 8800673
	goto a
o:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	b = 8493992
	goto a
s:
	b = 8896023
	goto a
r:
	b = 8891287
	goto a
l:
	b = 8414685
	goto a
q:
	b = 8839066
	goto a
p:
	b = 8839331
	goto a
n:
	b = 8869551
	goto a
k:
	b = 8758555
	goto a
j:
	b = 8494133
	goto a
i:
	b = 8459864
	goto a
m:
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b = C + 16
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	l = k + 8
	n = z
	goto f
w:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = H
	goto c
x:
	*(*int32)(unsafe.Add(a, _consts[106])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto y
}
func Fn10875(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, r, b, k, l, n, s, t, o, e, f, u, g, v, w, c int32
	var h, x, y, d, z, A, B, i, C, D, p, E, F, G, H, q int32
	var I, J int32
	j = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + k
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if n == j {
		goto e
	}
	o = n
	e = l
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o&255 == 6 {
		goto g
	}
	g = Fn11650(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if g != 0 {
		c = g
		h = g
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+w)+8)) = 0
b:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 16
	return J + 28
e:
	Fn10105(m, k, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
		o = t
		e = 25638056
		goto f
	}
a:
	return 0
d:
	x = *(*int32)(unsafe.Add(a, uint32(f)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+36))
	d = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, 2, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
	Fn10870(m, f, h, b, l1, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	if c == 0 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	q = H - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
g:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	c = 0
	h = u
	goto d
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if A == 15 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if D&33554431 != 0 {
		goto k
	}
	p = 0
l:
	Fn10436(m, d, p, l1, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
i:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = 1
	goto c
j:
	Fn10436(m, d, 0, l1, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
k:
	p = i
	goto l
}
func Fn10937(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, l, n, o, p, q, r, s, t, u, f, v, w, c, d, x int32
	var g, y, z, e, A, h, B, i, C, D, E, j, F, G, H, k int32
	var I int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if l&2 != 0 {
		goto d
	}
	Fn11805(m, b+56)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn11805(m, b+72)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	if s&16 != 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + u
	I = *(*int64)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + w
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	if g&65280 != 0 {
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if A == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	i = B - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11804(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if E != 4 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if j <= F {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
c:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if G != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return 1
d:
	n = Fn10932(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return n
	}
a:
	return 0
e:
	Fn11872(m, 8, 8871852, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
g:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 1
	goto h
i:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + H
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	goto j
}
func Fn11197(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, g, o, d, p, h, q, r, e, i, j, s, t, c int32
	var u, v, w, x, y, z, k, A, f, B int32
	var C, D, E, F, G, H, I, J int64
	l = m.G0
	b = l - 80
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if n != 1 {
		goto c
	}
	h = l0 + 48
	q = Fn9633(m, h, b+32, b+12, b+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto d
	}
	Fn9628(m, b+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if u == 0 {
		goto e
	}
f:
	w = *(*int32)(unsafe.Add(a, _consts[109]))
	Fn11878(m, w, 8873261, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
c:
	g = 1
	Fn9529(m, g, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e != 0 {
		goto g
	}
	i = 9
h:
	if e != 0 {
		goto i
	}
	j = 12
j:
	Fn9530(m, i, 1, e, j, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
g:
	i = 2
	goto h
i:
	j = 0
	goto j
k:
	C = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = J
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+129)))
	if z != 0 {
		goto l
	}
m:
	f = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if f == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B + 1
	goto b
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if v == 0 {
		goto k
	}
	goto f
l:
	k = *(*int32)(unsafe.Add(a, uint32(c)+120))
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = A + 1
	goto m
}
func Fn11199(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, g, c, k, l, n, o, p, q, r, s, t, h, u, v int32
	var w, i, x, f, y, z, A, B, d, C int32
	var e int64
	j = m.G0
	b = j - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g) <= 1 {
		goto c
	}
	Fn9529(m, 0, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	c = *(*int32)(unsafe.Add(a, _consts[110]))
	if c == 0 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if n&4 != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[111]))
	if q != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+184))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = h
	u = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = u
	v = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = h
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
h:
	Fn11196(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = *(*int32)(unsafe.Add(a, _consts[109]))
	Fn11878(m, k, 8619612, 0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	return
e:
	o = *(*int32)(unsafe.Add(a, _consts[109]))
	Fn11878(m, o, 8619573, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
f:
	r = *(*int32)(unsafe.Add(a, _consts[109]))
	Fn11878(m, r, 8434255, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if i&65280 == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	Fn11196(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11200(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, g, l, n, o, c, p, q, r, s, t, h, i, u, v int32
	var j, w, f, x, y, z, A, d, B int32
	var e int64
	k = m.G0
	b = k - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g) <= 1 {
		goto c
	}
	Fn9529(m, 0, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	l = *(*int32)(unsafe.Add(a, _consts[111]))
	if l != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if p == 2 {
		goto e
	}
f:
	r = *(*int32)(unsafe.Add(a, _consts[109]))
	Fn11878(m, r, 8935170, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
d:
	n = *(*int32)(unsafe.Add(a, _consts[109]))
	Fn11878(m, n, 8434255, 0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	return
g:
	t = *(*int32)(unsafe.Add(a, uint32(c)+184))
	h = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = h
	i = *(*int32)(unsafe.Add(a, _consts[110]))
	if i != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, _consts[110])) = c
	u = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = u
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	v = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if g != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
k:
	Fn11196(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if q == 0 {
		goto g
	}
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(i)+180)) = h
	goto i
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if j&65280 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
	Fn11196(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, s, O, P, Q, R, S, T, U, V, e, t, u int32
	var v, h, c, w, d, W, i, x, X, j, y, Y, k, z, Z, l int32
	var A, aa, n, B, ab, C, D, ac, E, o, F, ad, ae, af, ag, ah int32
	var ai, aj, G, H, ak, I, al, am, J, an, ao, ap, aq, f, K, ar int32
	var L, g, as, at, au, N, av, aw, ax int32
	var ay int64
	_, _ = ae, ai
	p = 5381
	if 8 <= uint32(l2) {
		goto i
	}
	c = l1
	w = l2
	d = p
j:
	switch w - 1 {
	case 0:
		C = c
		D = d
		goto b
	case 1:
		n = c
		B = d
		goto c
	case 2:
		l = c
		A = d
		goto d
	case 3:
		k = c
		z = d
		goto e
	case 4:
		j = c
		y = d
		goto f
	case 5:
		i = c
		x = d
		goto g
	case 6:
		goto k
	default:
		E = d
	}
l:
	o = E | -2147483648
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if F&12 != 0 {
		goto m
	}
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ag) < uint32(ah) {
		goto h
	}
	ai = Fn11295(m, l0, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G + H
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ak + H
	I = l2&-8 + 24
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = am & 128
	if J != 0 {
		goto o
	}
	ap = Fn9490(m, I)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	f = ap
p:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = J | 22
	K = f + 16
	if l2 != 0 {
		goto q
	}
r:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+K))) = uint8(ar)
	L = G * 24
	g = al + L
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = o
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = as & -17
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(g))) = ay
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = (au | o) << 2
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(N+av)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ax+N))) = L
	return
i:
	b = l1
	q = l2
	r = p
s:
	s = 7
	O = int32(*(*int8)(unsafe.Add(a, uint32(b+s))))
	P = int32(*(*int8)(unsafe.Add(a, uint32(b+6))))
	Q = int32(*(*int8)(unsafe.Add(a, uint32(b+5))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(b+4))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	e = 33
	t = O + (P+(Q+(R+(S+(T+(U+(V+r*e)*e)*e)*e)*e)*e)*e)*e
	u = 8
	v = b + u
	h = q - u
	if uint32(s) < uint32(h) {
		b = v
		q = h
		r = t
		goto s
	}
	c = v
	w = h
	d = t
	goto j
b:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	E = ac + D*33
	goto l
c:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	C = n + 1
	D = ab + B*33
	goto b
d:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	n = l + 1
	B = aa + A*33
	goto c
e:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	l = k + 1
	A = Z + z*33
	goto d
f:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	k = j + 1
	z = Y + y*33
	goto e
g:
	X = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	j = i + 1
	y = X + x*33
	goto f
k:
	W = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	i = c + 1
	x = W + d*33
	goto g
m:
	if F&8 != 0 {
		goto t
	}
	ae = Fn11274(m, l0, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto n
t:
	Fn11272(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		goto h
	}
a:
	return
o:
	an = Fn9441(m, I)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = an
	goto p
q:
	base.MemoryCopy(m, K, l1, l2)
	goto r
}
func Fn11361(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, e, A, l, B, C, f, D, E, F, b, G, n, H, o, p int32
	var I, g, J, K, q, L, N, O, P, Q, R, S, d, r, T, s int32
	var t, u, h, i, v, U, w, V, x, j, y, k, c int32
	_ = L
	z = m.G0
	e = z - 16
	m.G0 = e
	A = *(*int32)(unsafe.Add(a, _consts[113]))
	l = A & 32768
	B = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if B != 0 {
		goto e
	}
	if l != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, _consts[97]))
	f = Fn11259(m, C, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if l2 == 0 {
		c = f
		goto a
	}
	if f != 0 {
		c = f
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	Fn11874(m, 64, 9036311, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = e + 16
	return c
e:
	b = Fn10043(m, l1, 0, 1152)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	n = 0
	H = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if base.B2i32(l == n)&base.B2i32(H == 1) == n {
		goto h
	}
	if b == 0 {
		goto f
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if O == 1 {
		goto i
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if Q&32 == 0 {
		c = b
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+320))
	S = *(*int32)(unsafe.Add(a, _consts[115]))
	if R == S {
		c = b
		goto a
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if d != T {
		goto c
	}
	s = 16
	t = r + s
	u = l1 + s
	if t == u {
		goto j
	}
	if d == 0 {
		goto d
	}
	h = t
	i = u
	v = d
k:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[116]))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[116]))))
	if w == x {
		goto l
	}
	k = w - x
g:
	if k == 0 {
		c = l0
		goto a
	}
c:
	c = 0
	goto a
b:
	return 0
h:
	if b != 0 {
		c = b
		goto a
	}
	if l2 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[117]))
	if o != 0 {
		goto m
	}
	p = Fn9467(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = p
	g = 0
	Fn11260(m, p, g, g, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[117]))
	q = K
n:
	L = Fn11305(m, q, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto c
m:
	q = o
	goto n
i:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if P&16 != 0 {
		goto f
	}
	c = b
	goto a
j:
	k = 0
	goto g
d:
	k = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto g
l:
	j = 1
	y = v - j
	if y != 0 {
		h = h + j
		i = i + j
		v = y
		goto k
	}
	goto d
	goto d
}
func Fn11383(m *base.Module, l0 int32) {
	a := m.M
	var v, w, k, l, x, e, n, f, c, o, g, p, q, h, b, y int32
	var r, d, z, s, t, i, A, u, j, B, C, D int32
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k&4194304 != 0 {
		goto d
	}
	if k&16777216 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if B&64 != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = C + 1
a:
	D = m.G0
	m.G0 = D + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	e = x << 3
	n = e | 4
	f = e + 8
	c = *(*int32)(unsafe.Add(a, _consts[118]))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(f) <= uint32(o-g) {
		goto e
	}
	p = e + 24
	q = o - c
	if uint32(q) < uint32(p) {
		goto f
	}
	h = q
g:
	b = Fn9490(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, _consts[118])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + b
	r = b + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = r + f
	d = r
h:
	if n != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z&-30408705 | 5242880
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s == 0 {
		goto a
	}
	t = d + 4
	i = t
k:
	Fn11383(m, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	u = i + 8
	if uint32(u) < uint32(t+s<<3) {
		i = u
		goto k
	}
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = g + f
	d = g
	goto h
f:
	h = p
	goto g
b:
	return
i:
	base.MemoryCopy(m, d, l, n)
	goto j
}
func Fn11442(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, d, p, q, r, h, s, e, t, b, i, u, v, j, k, f int32
	var w, x, y, z, A, B, C, D, E, F, c, G, H, l int32
	var g, I, n float64
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	q = *(*int32)(unsafe.Add(a, uint32(p)+244))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	s = *(*int32)(unsafe.Add(a, uint32(h)+16))
	e = 0
	Fn10039(m, r, h, s, d, e, e, e, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	b = d
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if i != 10 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	b = H + 8
	goto f
d:
	m.G0 = d + 16
	return l
e:
	l = -1
	goto d
b:
	return 0
h:
	l = c - 1
	goto d
g:
	switch i - 3 {
	case 0:
		goto c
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
	default:
	}
o:
	c = 0
a:
	Fn11805(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto h
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c = base.B2i32(F != 0)
	goto a
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+72))
	if B == 3283 {
		goto p
	}
	C = Fn11669(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	c = C
	goto a
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+24))
	c = base.B2i32(y != 0)
	goto a
c:
	c = 1
	goto a
k:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < uint32(k) {
		goto c
	}
	f = 0
	if k == f {
		c = f
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if w == 48 {
		c = f
		goto a
	}
	goto c
j:
	g = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(g, g) != 0 {
		goto q
	}
	n = g
r:
	if base.F64_ne(n, float64(0)) != 0 {
		goto c
	}
	goto o
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	c = base.B2i32(u != 0)
	goto a
q:
	Fn11645(m, 18)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)))
	n = I
	goto r
p:
	c = 1
	goto a
}
func Fn11527(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, z, l, e, f, n, A, B, o, p, c, q, r, g, d int32
	var h, C, s, D, i, E, t, F, u, v, j, G, w, H, x, y int32
	var I, J, K int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k != 0 {
		goto b
	}
c:
	return
b:
	b = Fn9490(m, k<<2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 0 {
		goto d
	}
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn11753(m, b, A, 4, l1, 8537)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 0
	p = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 2 <= uint32(c) {
		goto f
	}
	x = p
g:
	y = b + x<<2 - 4
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	Fn9443(m, b)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		goto c
	}
a:
	return
d:
	e = l
	f = b
h:
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n != 0 {
		e = n
		f = f + 4
		goto h
	}
	goto e
f:
	if c != 2 {
		goto i
	}
	v = p
j:
	j = b + v<<2
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	w = *(*int32)(unsafe.Add(a, uint32(j-4)))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = w
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(w))) = H
k:
	x = c
	goto g
i:
	q = 1
	r = c - q
	g = 0
	d = b
l:
	h = d + 4
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = s
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(s))) = D
	i = d + 8
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = t
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(t))) = F
	u = g + 2
	if r&-2 != u {
		g = u
		d = i
		goto l
	}
	if r&q == 0 {
		goto k
	}
	v = g + 3
	goto j
}
func Fn11553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, H, c, I, J, K, L, g, b, N, s, O, j, P, t, Q int32
	var u, v, R, S, h, k, w, T, l, U, x, V, W, X, Y, d int32
	var Z, aa, y, ab, n, ac, z, ad, ae, A, af, ag, o, ah, B, ai int32
	var C, D, aj, ak, i, p, E, al, q, am, F, an, ao, ap, aq, e int32
	var ar, G, f int32
	_ = J
	r = 0
	H = m.G0
	c = H - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if I == r {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = m.G0
	B = ah - 16
	m.G0 = B
	ai = *(*int32)(unsafe.Add(a, uint32(o)+112))
	if ai != 0 {
		goto k
	}
l:
	D = 0
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aj != 0 {
		e = D
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ak == 0 {
		e = D
		goto b
	}
	e = -1
b:
	m.G0 = B + 16
	switch e + 1 {
	case 0:
		f = e
		goto a
	case 1:
		goto m
	default:
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = 1
	f = ar&G - G
a:
	m.G0 = c + 16
	return f
j:
	if l2 != 0 {
		f = r
		goto a
	}
	J = Fn9858(m, l1, c+12, c+8, c+4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = Fn9490(m, g&-8+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	s = b + 16
	if g != 0 {
		goto n
	}
o:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(g+s))) = uint8(O)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = m.G0
	t = P - 16
	m.G0 = t
	Q = *(*int32)(unsafe.Add(a, uint32(j)+112))
	if Q != 0 {
		goto p
	}
q:
	v = 0
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if R != 0 {
		d = v
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if S == 0 {
		d = v
		goto c
	}
	d = -1
c:
	m.G0 = t + 16
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Z&64 != 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	y = aa - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto h
	}
	Fn9443(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
h:
	n = -1
	if 4294967293 < uint32(d-1) {
		f = n
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = ac & 4
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if ae != 42 {
		goto r
	}
	if z != 0 {
		f = n
		goto a
	}
s:
	f = 0
	goto a
d:
	return 0
n:
	base.MemoryCopy(m, s, L, g)
	goto o
t:
	h = *(*int32)(unsafe.Add(a, uint32(u)))
	k = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if k&14 == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[119]))
	if w == 0 {
		goto u
	}
	l = w
v:
	U = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if U == l {
		goto e
	}
	if k&8 != 0 {
		goto w
	}
x:
	if k&4 != 0 {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)+32))
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	Y = Fn11551(m, X, l)
	a = m.M
	if Y == 0 {
		goto i
	}
e:
	d = h
	goto c
p:
	u = Fn11331(m, j+88, b)
	a = m.M
	if u != 0 {
		goto t
	}
	goto q
i:
	d = -1
	goto c
u:
	T = Fn10033(m)
	a = m.M
	l = T
	goto v
w:
	x = Fn11550(m, l, j, b)
	a = m.M
	if x != 0 {
		goto z
	}
	if k&1 != 0 {
		goto e
	}
	goto x
z:
	d = x
	goto c
y:
	V = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if V != j {
		d = 0
		goto c
	}
	goto i
r:
	if z == 0 {
		f = n
		goto a
	}
	A = 17
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = Fn28015(m, l1+A, af+A)
	a = m.M
	if ag == 0 {
		goto s
	}
	f = n
	goto a
m:
	f = 0
	goto a
A:
	i = *(*int32)(unsafe.Add(a, uint32(C)))
	p = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if p&14 == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[119]))
	if E == 0 {
		goto B
	}
	q = E
C:
	am = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if am == q {
		goto f
	}
	if p&8 != 0 {
		goto D
	}
E:
	if p&4 != 0 {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	aq = Fn11551(m, ap, q)
	a = m.M
	if aq == 0 {
		goto g
	}
f:
	e = i
	goto b
k:
	C = Fn11331(m, o+88, l1)
	a = m.M
	if C != 0 {
		goto A
	}
	goto l
g:
	e = -1
	goto b
B:
	al = Fn10033(m)
	a = m.M
	q = al
	goto C
D:
	F = Fn11550(m, q, o, l1)
	a = m.M
	if F != 0 {
		goto G
	}
	if p&1 != 0 {
		goto f
	}
	goto E
G:
	e = F
	goto b
F:
	an = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if an != o {
		e = 0
		goto b
	}
	goto g
	goto g
}
func Fn11792(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, z, A, B, f, o, p, g, C, h, d, D, q, r, s, t int32
	var i, j, b, k, c, E, F, u, v, G, e, l, w, x, H, y int32
	n = l1 & 3
	if n != 0 {
		goto e
	}
	f = l0
f:
	o = int32(uint32(l1) >> 2)
	if o == 0 {
		y = f
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[120]))
	if p == 0 {
		goto g
	}
	q = p
	r = 1
h:
	s = f
	t = o
	i = q
	j = r
c:
	if j == 0 {
		goto i
	}
	b = s
	k = t
	c = i
j:
	if k&1 != 0 {
		goto k
	}
	e = b
l:
	l = int32(uint32(k) >> 1)
	if l == 0 {
		y = e
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w != 0 {
		b = e
		k = l
		c = w
		goto j
	}
	x = Fn11793(m, c, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	s = e
	t = l
	i = x
	j = 0
	goto c
e:
	z = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[121])))
	A = Fn11790(m, l0, z, 0)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		f = A
		goto f
	}
a:
	return 0
b:
	return y
g:
	g = *(*int32)(unsafe.Add(a, _consts[122]))
	if g != 0 {
		goto m
	}
	h = Fn28044(m, 28)
	a = m.M
	if h == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 8589934593
	d = h
o:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 625
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[120])) = d
	q = d
	r = 0
	goto h
n:
	Fn11874(m, 1, 8397417, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[122])) = C
	d = g
	goto o
i:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	j = 1
	goto c
k:
	E = Fn11793(m, b, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 8 <= u {
		goto p
	}
	v = u << 2
	G = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[123]))) = b
d:
	e = E
	goto l
p:
	Fn28045(m, b)
	a = m.M
	goto d
}
func Fn11853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, c, r, s, h, t, i, j, k, b, d, u, v, w, g, x int32
	var y, e, z, l, n, o, p, A, B, f int32
	q = m.G0
	c = q - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	r = *(*int32)(unsafe.Add(a, _consts[124]))
	m.T0[r].(func(*base.Module, int32, int32, int32))(m, c+8, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if l0 == 0 {
		j = i
		goto c
	}
	if uint32(i) <= uint32(l0) {
		j = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l0
	j = l0
c:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(j+h)+16)) = uint8(k)
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b == k {
		f = k
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(u) <= uint32(d) {
		goto f
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if v&64 != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w != 1 {
		goto d
	}
	g = Fn9495(m, b, 1, d, 24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y & -513
	f = g
a:
	m.G0 = c + 16
	return f
b:
	return 0
e:
	t = *(*int32)(unsafe.Add(a, _consts[47]))
	f = t
	goto a
f:
	f = b
	goto a
d:
	e = Fn9490(m, d&-8+24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(l) {
		goto g
	}
	n = l
h:
	o = n + 1
	if o != 0 {
		goto i
	}
j:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if A&64 != 0 {
		f = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = B - 1
	f = e
	goto a
g:
	n = d
	goto h
i:
	p = 16
	base.MemoryCopy(m, e+p, b+p, o)
	goto j
}
func Fn12299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, af, g, ag, A, B, C, D, i, E, F, G, j, H, I, J int32
	var K, h, k, L, l, N, O, P, n, Q, R, o, p, c, S, T int32
	var q, r, s, U, V, W, X, ah, t, Y, u, Z, v, aa, b, ab int32
	var ai, aj, ak, al, w, am, an, ac, d, x, ad, y, z, ae, ao, ap int32
	var e int32
	f = 0
	af = m.G0
	g = af - 16
	m.G0 = g
	if l0 == f {
		e = f
		goto a
	}
	if l1 == 0 {
		e = f
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ag == 0 {
		e = f
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = base.I32_rotl(A, int32(15))
	C = A ^ 15104
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if D != 0 {
		goto i
	}
	J = B
	K = C
j:
	h = K * 9
	k = base.I32_rotl(J+h, int32(7)) * 5
	if l2 == 0 {
		o = k
		p = h
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if L == 0 {
		o = k
		p = h
		goto d
	}
	l = l2 + 1
	N = L
	O = k
	P = h
k:
	n = (P + N&255) * 9
	Q = base.I32_rotl(n+O, int32(7)) * 5
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if R != 0 {
		l = l + 1
		N = R
		O = Q
		P = n
		goto k
	}
	o = Q
	p = n
d:
	c = 0
	S = p * 9
	T = 5
	q = base.I32_rotl(o+S, int32(7)) * T
	r = q ^ S + base.I32_rotl(q, int32(14))
	s = r ^ q + base.I32_rotl(r, int32(26))
	U = s ^ r + base.I32_rotl(s, T)
	V = U ^ s + base.I32_rotl(U, int32(24))
	W = g + 12
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = ah - 1
	Y = t & V
	u = X + Y*20
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	if Z == c {
		goto l
	}
	v = 0
	aa = Z
	b = u
m:
	if aa != V|-2147483648 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ai == 0 {
		goto c
	}
	if l1 != ab {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aj != l2 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ak == c {
		goto e
	}
c:
	al = Fn28015(m, ab, l1)
	a = m.M
	if al != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l2 == 0 {
		goto f
	}
	if w == 0 {
		goto f
	}
	am = Fn28015(m, w, l2)
	a = m.M
	if am == 0 {
		goto g
	}
b:
	ac = v + (Y + 1)
	if ac&t != 0 {
		goto n
	}
	d = X
o:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x == 0 {
		y = d
		z = c
		goto h
	}
	ad = v + 1
	if uint32(ad) <= uint32((ac-x)&t) {
		v = ad
		aa = x
		b = d
		goto m
	}
	y = d
	z = c
h:
	*(*int32)(unsafe.Add(a, uint32(W))) = z
	ae = y
p:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ao == 0 {
		e = c
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	e = ap
a:
	m.G0 = g + 16
	return e
i:
	i = l1 + 1
	E = D
	F = B
	G = C
q:
	j = (G + E&255) * 9
	H = base.I32_rotl(j+F, int32(7)) * 5
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if I != 0 {
		i = i + 1
		E = I
		F = H
		G = j
		goto q
	}
	J = H
	K = j
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	ae = u
	goto p
e:
	y = b
	z = 1
	goto h
g:
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c|an != 0 {
		goto b
	}
	goto e
f:
	if l2|w != 0 {
		goto b
	}
	goto g
n:
	d = b + 20
	goto o
}
func Fn12347(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, g, h, i, j, k, l, n, d, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, e, F, G, H, I int32
	var J, K, L, f, N, O, P, Q, R, S, T int32
	_, _, _ = q, s, z
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if g != 118 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if h != 101 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if i != 114 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if j != 115 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if k != 105 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if l != 111 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if n != 110 {
		goto b
	}
	d = 7
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + d
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if p == 0 {
		goto c
	}
d:
	s = Fn12316(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if w != 61 {
		goto e
	}
	Fn12401(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn12316(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	switch D - 34 {
	case 0:
		goto f
	default:
	case 5:
		goto g
	}
	Fn12396(m, l0, 33, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	return 0
c:
	q = Fn12398(m, l0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto d
	}
a:
	return 0
e:
	Fn12396(m, l0, 75, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
g:
	Fn12401(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = Fn12349(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if Q != 39 {
		goto h
	}
	Fn12401(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return f
f:
	Fn12401(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = Fn12349(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if I != 34 {
		goto i
	}
	Fn12401(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return e
i:
	Fn12396(m, l0, 34, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return e
h:
	Fn12396(m, l0, 34, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return f
}
func Fn12544(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, u, B, P, h, i, j, k, Q, C, c, d, b, l, v, D int32
	var n, R, o, w, x, E, S, F, e, G, H, y, T, I, U, V int32
	var W, X, Y, p, J, K, L, q, r, s, N, f, z, A, O, t int32
	g = 0
	u = 1
	if l1 == g {
		t = u
		goto b
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	if l0 == B {
		t = u
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if P == 18 {
		t = u
		goto b
	}
	h = l0
	i = g
	j = g
	k = g
g:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if Q != 1 {
		f = i
		z = j
		A = k
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if C == 0 {
		f = i
		z = j
		A = k
		goto c
	}
	c = i
	d = j
	b = k
	l = C
h:
	if 0 < d {
		goto i
	}
j:
	if d < b {
		goto k
	}
	if b <= 0 {
		goto l
	}
	if 536870911 < uint32(b) {
		goto m
	}
	H = 1
	y = int32(uint32(b+H)>>(uint(H)%32)) + b
n:
	T = *(*int32)(unsafe.Add(a, _consts[125]))
	I = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, y<<2+4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	if I != 0 {
		p = I
		J = y
		goto f
	}
	V = *(*int32)(unsafe.Add(a, _consts[126]))
	m.T0[V].(func(*base.Module, int32))(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
o:
	t = -1
b:
	return t
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	return base.B2i32(f == 0)
c:
	O = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if O != 0 {
		h = O
		i = f
		j = z
		k = A
		goto g
	}
	goto p
q:
	f = q
	z = r
	A = s
	goto c
e:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if N != 0 {
		c = q
		d = r
		b = s
		l = N
		goto h
	}
	goto q
i:
	v = c
	D = d
r:
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	o = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if n == o {
		q = c
		r = d
		s = b
		goto e
	}
	if n == o {
		goto s
	}
	if n == 0 {
		goto t
	}
	if o == 0 {
		goto u
	}
	w = n
	x = o
v:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if E != S {
		goto w
	}
	F = 1
	if E != 0 {
		w = w + F
		x = x + F
		goto v
	}
	e = 1
a:
	if e != 0 {
		q = c
		r = d
		s = b
		goto e
	}
	G = D - 1
	if G != 0 {
		v = v + 4
		D = G
		goto r
	}
	goto j
s:
	e = 1
	goto a
t:
	e = 0
	goto a
u:
	e = 0
	goto a
w:
	e = 0
	goto a
f:
	K = 2
	*(*int32)(unsafe.Add(a, uint32(p+d<<(uint(K)%32)))) = l
	L = d + 1
	*(*int32)(unsafe.Add(a, uint32(p+L<<(uint(K)%32)))) = 0
	q = p
	r = L
	s = J
	goto e
k:
	p = c
	J = b
	goto f
m:
	X = *(*int32)(unsafe.Add(a, _consts[126]))
	m.T0[X].(func(*base.Module, int32))(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	goto o
l:
	y = 10
	goto n
d:
	return 0
}
func Fn12788(m *base.Module, l0 int32) {
	a := m.M
	var b, h, c, i, s, t, j, u, v, w, k, x, y, e, z, A int32
	var f, l, B, n, o, C, D, p, E, F, q, G, H, g, I, J int32
	var r, K, L, N int32
	var d int64
	if l0 != 0 {
		goto d
	}
e:
	return
d:
	b = l0
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if c != 0 {
		goto g
	}
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k != 0 {
		goto i
	}
j:
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if e != 0 {
		goto k
	}
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r != 0 {
		goto m
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -1
	d = -1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	L = *(*int32)(unsafe.Add(a, _consts[126]))
	m.T0[L].(func(*base.Module, int32))(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if h != 0 {
		b = h
		goto f
	}
	goto e
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i != 0 {
		goto n
	}
o:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j != 0 {
		goto p
	}
q:
	v = *(*int32)(unsafe.Add(a, _consts[126]))
	m.T0[v].(func(*base.Module, int32))(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto h
n:
	s = *(*int32)(unsafe.Add(a, _consts[126]))
	m.T0[s].(func(*base.Module, int32))(m, i)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto o
	}
a:
	return
p:
	Fn12220(m, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto q
i:
	x = *(*int32)(unsafe.Add(a, _consts[126]))
	m.T0[x].(func(*base.Module, int32))(m, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto j
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z != 0 {
		g = e
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if A <= 0 {
		g = e
		goto c
	}
	f = 8
	l = 0
r:
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = B + f
	o = *(*int32)(unsafe.Add(a, uint32(n-4)))
	if o != 0 {
		goto s
	}
t:
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if p != 0 {
		goto u
	}
v:
	q = l + 1
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if q < G {
		f = f + 12
		l = q
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = H
c:
	I = *(*int32)(unsafe.Add(a, _consts[126]))
	m.T0[I].(func(*base.Module, int32))(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto l
s:
	C = *(*int32)(unsafe.Add(a, _consts[126]))
	m.T0[C].(func(*base.Module, int32))(m, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto t
u:
	E = *(*int32)(unsafe.Add(a, _consts[126]))
	m.T0[E].(func(*base.Module, int32))(m, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto v
m:
	Fn12220(m, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12836(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, D, E, e, F, f, G, s, c, H, n, t, o, p, u, I int32
	var v, g, J, h, w, q, r, x, K, y, i, z, A, L, N, O int32
	var P, Q, R, d, j, S, B, T, C, U, k, V, W, X, l, Y int32
	b = 0
	D = m.G0
	m.G0 = D - 32
	E = m.G0
	if E < b {
		goto j
	}
	if l0 == 0 {
		l = b
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if e == 0 {
		l = b
		goto c
	}
	if e == 0 {
		d = b
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if F == 18 {
		d = b
		goto b
	}
	f = e
k:
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if G != 1 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if s == 0 {
		goto f
	}
	c = s
l:
	H = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if H == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = 8765525
	if n == t {
		goto m
	}
	if n == 0 {
		goto n
	}
	o = n
	p = t
o:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if u != I {
		goto p
	}
	v = 1
	if u != 0 {
		o = o + v
		p = p + v
		goto o
	}
	g = 1
d:
	if g == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+36))
	h = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if h == 8874834 {
		goto h
	}
	w = 8874834
	if h == w {
		goto q
	}
	if h == 0 {
		goto r
	}
	q = h
	r = w
s:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if x != K {
		goto t
	}
	y = 1
	if x != 0 {
		q = q + y
		r = r + y
		goto s
	}
	i = 1
e:
	if i != 0 {
		goto h
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if z != 0 {
		c = z
		goto l
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if A != 0 {
		f = A
		goto k
	}
	d = b
b:
	j = d
u:
	if j == 0 {
		l = b
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	B = Fn12225(m, S, j, -1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if B == 0 {
		goto v
	}
w:
	W = *(*int32)(unsafe.Add(a, _consts[126]))
	m.T0[W].(func(*base.Module, int32))(m, j)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = B
c:
	Y = m.G0
	m.G0 = Y + 32
	return l
j:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch L - 2 {
	case 0:
		goto y
	default:
		d = b
		goto b
	case 14:
		goto z
	}
h:
	goto x
m:
	g = 1
	goto d
n:
	g = 0
	goto d
p:
	g = 0
	goto d
q:
	i = 1
	goto e
r:
	i = 0
	goto e
t:
	i = 0
	goto e
z:
	P = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Q = Fn12689(m, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = Q
	goto b
y:
	N = Fn12523(m, c)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		j = N
		goto u
	}
a:
	return 0
v:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if C != 0 {
		goto A
	}
	k = 0
	Fn12269(m, k, k, k, 1, k)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto w
A:
	Fn12391(m, C)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn12875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, n, b, o, g, p, q, r, s, i, h, j, t, d, u, v int32
	var k, w, x, l, y, z, A, B, e int32
	var c int64
	f = 0
	if l0 == f {
		e = f
		goto b
	}
	if l1 == 0 {
		e = f
		goto b
	}
	if l3 == 0 {
		e = f
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[127]))
	b = m.T0[n].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	if l4 != 0 {
		goto d
	}
e:
	r = Fn12689(m, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	l = r
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	y = Fn12873(m, l0, l1, l2, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 0 {
		goto g
	}
	if l2 != 0 {
		e = l2
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = B
b:
	return e
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	g = 0
	Fn12269(m, g, g, g, 14, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
h:
	i = Fn28022(m, l4)
	a = m.M
	h = Fn28022(m, l3)
	a = m.M
	j = i + h
	t = *(*int32)(unsafe.Add(a, _consts[127]))
	d = m.T0[t].(func(*base.Module, int32) int32)(m, j+2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	if h != 0 {
		goto j
	}
k:
	k = d + h
	w = 124
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(w)
	if i != 0 {
		goto l
	}
m:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(d+j+1))) = uint8(x)
	l = d
	goto f
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if q != 0 {
		goto h
	}
	goto e
i:
	Fn12859(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 0
j:
	base.MemoryCopy(m, d, l3, h)
	goto k
l:
	base.MemoryCopy(m, k+1, l4, i)
	goto m
g:
	Fn12859(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
}
func Fn12906(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, w, x, e, y, b, k, l, n, c, f, d, o, g, p, z int32
	var q, h, A, B, i, r, C, s, D, E, t, u, v, F int32
	j = 0
	if l1 == j {
		goto c
	}
	w = Fn28022(m, l1)
	a = m.M
	x = *(*int32)(unsafe.Add(a, _consts[127]))
	e = m.T0[x].(func(*base.Module, int32) int32)(m, w+1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	i = 0
	if l0 != 0 {
		goto e
	}
	t = i
	u = j
	v = i
f:
	Fn12269(m, u, t, v, 19, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return 0
c:
	return 0
a:
	return 0
d:
	b = l1
g:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	l = k - 9
	if int32(1)<<(uint(l)%32)&8388627 != 0 {
		goto h
	}
	n = 0
i:
	if n != 0 {
		goto j
	}
	c = k
	f = b
	d = e
k:
	switch c & 255 {
	case 0:
		goto b
	default:
	case 9, 10, 13, 32:
		goto l
	}
	q = c
	h = f + 1
m:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(q)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	c = A
	f = h
	d = d + 1
	goto k
h:
	n = base.B2i32(uint32(l) <= 23)
	goto i
j:
	b = b + 1
	goto g
n:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(B)
	return e
b:
	goto n
o:
	q = 32
	h = g
	goto m
l:
	o = c
	g = f
p:
	switch o & 255 {
	case 0:
		goto b
	default:
		goto o
	case 9, 10, 13, 32:
	}
	p = g + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	o = z
	g = p
	goto p
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		goto q
	}
	s = i
r:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = D + 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = s
	u = r
	v = E
	goto f
q:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = C
	goto r
}
func Fn12999(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, n, c, A, d, o, e, p, q, r, f, g, h, s, B, t int32
	var b, C, u, D, E, i, v, w, x, j, F, G, H, I, J, K int32
	var L, k, N, O, y, P, Q, l int32
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if z != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if x != 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	k = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if k != 0 {
		goto g
	}
h:
	Fn12994(m, l0, 8875212, 8840232)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return 0
c:
	return l
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if n < 0 {
		l = 0
		goto c
	}
	c = n
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	d = *(*int32)(unsafe.Add(a, uint32(A+c<<2)))
	o = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if 0 < o {
		goto j
	}
k:
	w = 0
	if w < c {
		c = c - 1
		goto i
	}
	l = w
	goto c
j:
	e = 4
	p = o
	q = 0
l:
	r = *(*int32)(unsafe.Add(a, uint32(d)+64))
	f = *(*int32)(unsafe.Add(a, uint32(r+e-4)))
	if l1 == 0 {
		goto m
	}
	if l1 == f {
		goto n
	}
	if l1 == 0 {
		goto o
	}
	if f == 0 {
		goto p
	}
	g = l1
	h = f
q:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if s != B {
		goto r
	}
	t = 1
	if s != 0 {
		g = g + t
		h = h + t
		goto q
	}
	b = 1
b:
	if b == 0 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+64))
	u = C
t:
	D = *(*int32)(unsafe.Add(a, uint32(e+u)))
	return D
d:
	v = q + 2
	if v < i<<1 {
		e = e + 8
		p = i
		q = v
		goto l
	}
	goto k
s:
	E = *(*int32)(unsafe.Add(a, uint32(d)+68))
	i = E
	goto d
m:
	if f == 0 {
		u = r
		goto t
	}
	i = p
	goto d
n:
	b = 1
	goto b
o:
	b = 0
	goto b
p:
	b = 0
	goto b
r:
	b = 0
	goto b
f:
	j = Fn12821(m, x, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if j == 0 {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	H = Fn12225(m, G, j, -1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[126]))
	m.T0[J].(func(*base.Module, int32))(m, j)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		return H
	}
a:
	return 0
u:
	return 0
v:
	y = Fn12546(m, k, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if y == 0 {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(y)+8))
	l = Q
	goto c
g:
	N = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if N != 0 {
		goto v
	}
	goto h
w:
	return 0
}
func Fn13050(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, j, c, k, l, n, o, b, p, q, r, s, t, u, d int32
	var g, v, w, x, y, e, f, z int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j != 4 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if c&536870912 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = c | 536870912
	if c&64 != 0 {
		goto g
	}
	if c&128 != 0 {
		goto h
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if b == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q == 1 {
		d = b
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+51)))
	if r&32 != 0 {
		d = b
		goto e
	}
	s = Fn13050(m, l0, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == -1 {
		e = -1
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	d = u
e:
	g = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if g&256 != 0 {
		goto j
	}
	if g&64 != 0 {
		goto k
	}
	if g&128 == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = y | 128
a:
	e = 0
c:
	f = e
d:
	z = m.G0
	m.G0 = z + 32
	return f
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if k != 0 {
		e = 0
		goto c
	}
	Fn12994(m, l0, 8819948, 8922714)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		f = -1
		goto d
	}
b:
	return 0
h:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if n != 0 {
		e = 0
		goto c
	}
	Fn12994(m, l0, 8819948, 8922650)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	f = -1
	goto d
i:
	Fn12994(m, l0, 8819948, 8922750)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	f = -1
	goto d
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = v | 256
	goto a
k:
	w = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = x | 64
	goto a
}
func Fn13206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, q, f, d, r, s, t, u, v, w, h, i, x, j, y, z int32
	var A, B, e, C, D, b, E, F, k, G, H, I, J, K, l, n int32
	var L, N, O, P, Q, R, S, o, T, U, p, V, W, X, c int32
	_, _ = E, W
	g = 0
	q = m.G0
	f = q - 16
	m.G0 = f
	d = -1
	if l0 == g {
		c = d
		goto b
	}
	if l2 == 0 {
		c = d
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == 0 {
		c = d
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if s == 0 {
		c = d
		goto b
	}
	if l1 != 0 {
		goto c
	}
	h = g
d:
	i = Fn12703(m, h, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = Fn13204(m, l0, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[126]))
	m.T0[z].(func(*base.Module, int32))(m, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if j < 0 {
		c = d
		goto b
	}
	if l3 != 0 {
		goto e
	}
f:
	c = j
b:
	m.G0 = f + 16
	return c
c:
	t = Fn12689(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn12703(m, t, 9159778)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		h = v
		goto d
	}
a:
	return 0
e:
	B = *(*int32)(unsafe.Add(a, _consts[127]))
	e = m.T0[B].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	k = Fn12689(m, 8527647)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if l1 != 0 {
		goto h
	}
	l = k
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	n = Fn12689(m, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	if n == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	p = U
l:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = Fn12593(m, V, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto f
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(f))) = 9349656
	b = 0
	E = Fn12280(m, b, b, b, D, b, 25, 2, 3, b, b, b, b, b, 8580673, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = d
	goto b
h:
	H = Fn12703(m, k, 9159778)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn12703(m, H, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = J
	goto i
j:
	Fn13189(m, l0, 2, 9349656)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, _consts[126]))
	m.T0[P].(func(*base.Module, int32))(m, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[126]))
	m.T0[R].(func(*base.Module, int32))(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = d
	goto b
k:
	p = 0
	goto l
}
func Fn13234(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, p, q, r, i, b, s, j, k, l, n, f, t, u, g, v int32
	var d, w, x, y, z, e, A, B, C, D, E, o, h int32
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i < b {
		goto f
	}
	if b <= 0 {
		goto g
	}
	if 999999 < uint32(b) {
		goto h
	}
	j = 1000000
	k = 1
	l = int32(uint32(b+k) >> (uint(k) % 32))
	if uint32(j-l) < uint32(b) {
		goto i
	}
	n = l + b
j:
	f = n
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = *(*int32)(unsafe.Add(a, _consts[125]))
	g = m.T0[u].(func(*base.Module, int32, int32) int32)(m, t, f<<2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if g != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != 0 {
		goto m
	}
n:
	Fn13232(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
b:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+132))
	q = *(*int32)(unsafe.Add(a, uint32(c)+128))
	Fn12269(m, p, 0, q, 12, c+136)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return
	}
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(h<<2+o))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = s
	h = i
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = g
	h = E
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto o
	}
d:
	Fn13232(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
g:
	f = 10
	goto k
i:
	n = j
	goto j
m:
	w = *(*int32)(unsafe.Add(a, uint32(d)+132))
	x = *(*int32)(unsafe.Add(a, uint32(d)+128))
	Fn12269(m, w, 0, x, 12, d+136)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto n
o:
	A = *(*int32)(unsafe.Add(a, uint32(e)+132))
	B = *(*int32)(unsafe.Add(a, uint32(e)+128))
	Fn12269(m, A, 0, B, 12, e+136)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn14141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, b, e, p, h, q, r, f, s, i, n, o, t, u, v, g int32
	var w, j, k, l, x, y, z, A, d int32
	_, _, _ = p, s, w
	a = l2
	if l0 != 0 {
		goto c
	}
	if 128 <= uint32(a) {
		b = 4
		goto b
	}
	return 1
b:
	if uint32(a) <= 2047 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	if 1114111 < uint32(a) {
		goto f
	}
	g = 4
	w = base.B2i32(uint32(b) < uint32(g))
	if uint32(b) < uint32(g) {
		goto g
	}
	j = g
h:
	if l0 == 0 {
		d = j
		goto a
	}
	if uint32(b) < uint32(g) {
		d = j
		goto a
	}
	k = 63
	l = 128
	x = a&k | l
	*(*uint8)(unsafe.Add(c, uint32(l0)+3)) = uint8(x)
	y = int32(uint32(a)>>18) | 240
	*(*uint8)(unsafe.Add(c, uint32(l0))) = uint8(y)
	z = int32(uint32(a)>>6)&k | l
	*(*uint8)(unsafe.Add(c, uint32(l0)+2)) = uint8(z)
	A = int32(uint32(a)>>12)&k | l
	*(*uint8)(unsafe.Add(c, uint32(l0)+1)) = uint8(A)
	d = 4
a:
	return d
i:
	if 127 < uint32(a) {
		b = l1
		goto b
	}
	*(*uint8)(unsafe.Add(c, uint32(l0))) = uint8(a)
	return 1
c:
	if 0 < l1 {
		goto i
	}
	return -1
d:
	e = 2
	p = base.B2i32(uint32(b) < uint32(e))
	if uint32(b) < uint32(e) {
		goto j
	}
	h = e
k:
	if l0 == 0 {
		d = h
		goto a
	}
	if uint32(b) < uint32(e) {
		d = h
		goto a
	}
	q = a&63 | 128
	*(*uint8)(unsafe.Add(c, uint32(l0)+1)) = uint8(q)
	r = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(c, uint32(l0))) = uint8(r)
	return 2
j:
	h = -1
	goto k
e:
	if a&63488 == 55296 {
		goto l
	}
	f = 3
	s = base.B2i32(uint32(b) < uint32(f))
	if uint32(b) < uint32(f) {
		goto m
	}
	i = f
n:
	if l0 == 0 {
		d = i
		goto a
	}
	if uint32(b) < uint32(f) {
		d = i
		goto a
	}
	n = 63
	o = 128
	t = a&n | o
	*(*uint8)(unsafe.Add(c, uint32(l0)+2)) = uint8(t)
	u = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(c, uint32(l0))) = uint8(u)
	v = int32(uint32(a)>>6)&n | o
	*(*uint8)(unsafe.Add(c, uint32(l0)+1)) = uint8(v)
	return 3
l:
	return -2
m:
	i = -1
	goto n
f:
	return -2
g:
	j = -1
	goto h
}
func Fn14314(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, d, q, r, i, s, j, t, u, k, v, w, b, e, l, x int32
	var y, f, z, g, A, B, C, D, n, E, F, o, G, H, h, c int32
	p = m.G0
	d = p - 16
	m.G0 = d
	if l1 == 0 {
		goto e
	}
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(j)
	if l0 == j {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w != 0 {
		goto g
	}
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8988591, 633, 8819104)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 32, 120, n, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = -1
b:
	m.G0 = d + 16
	return c
e:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8988591, 619, 8819104)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 32, 786690, i, i)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = -1
		goto b
	}
a:
	return 0
f:
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8988591, 629, 8819104)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 32, 786690, k, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = -1
	goto b
c:
	c = h - l1
	goto b
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if F&128 != 0 {
		h = b
		goto c
	}
	o = 0
	G = Fn14304(m, l0, 2, o, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		c = f
		goto b
	}
	h = b
	goto c
g:
	b = l1
	e = 1024
i:
	l = Fn14307(m, l0, b, 1, d+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < l {
		goto j
	}
	f = l
k:
	if f <= 0 {
		goto l
	}
	g = b + 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if A != 10 {
		goto m
	}
d:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(B)
	h = g
	goto c
j:
	f = y
	goto k
l:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(z)
	goto h
m:
	if 2 < e {
		b = g
		e = e - 1
		goto i
	}
	goto d
	goto d
}
func Fn14403(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, Y, y, Z, f, b, z, A, B, g, C, D, h, i int32
	var E, F, j, k, G, l, n, H, o, p, I, J, K, L, N, O int32
	var P, Q, aa, q, R, S, r, T, s, t, U, u, v, V, w, x int32
	var W, X int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = d - 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if Y&4 != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if 0 < y {
			Z = *(*int32)(unsafe.Add(a, uint32(l0)))
			f = Z
			b = e
			z = c
			A = y
			B = c
			for {
				if b != 0 {
					g = B
				} else {
					g = -1
				}
				C = 0
				D = 16
				h = *(*int32)(unsafe.Add(a, uint32(f)))
				i = int32(uint32(h) >> (uint(D) % 32))
				if i != 0 {
					E = D
				} else {
					E = C
				}
				F = 0
				if i != 0 {
					j = i
				} else {
					j = h
				}
				k = int32(uint32(j) >> 8)
				if k != 0 {
					G = 8
				} else {
					G = F
				}
				if k != 0 {
					l = k
				} else {
					l = j
				}
				n = int32(uint32(l) >> 4)
				if n != 0 {
					H = 4
				} else {
					H = 0
				}
				if n != 0 {
					o = n
				} else {
					o = l
				}
				p = int32(uint32(o) >> 2)
				if p != 0 {
					I = 2
				} else {
					I = 0
				}
				if p != 0 {
					J = p
				} else {
					J = o
				}
				if b != 0 {
					K = C
				} else {
					K = E | base.B2i32(h != F) | G | H | I + base.B2i32(1 < uint32(J))
				}
				L = (g^-1)&32 + z + K
				N = 1
				O = A - N
				if O != 0 {
					f = f + 4
					b = b - N
					z = L
					A = O
					B = g
					continue
				}
				break
				break
			}
			P = L
		} else {
			P = c
		}
		if d != 0 {
			Q = P
		} else {
			Q = 0
		}
		return Q
	}
	if d == 0 {
		return 0
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(aa+e<<2)))
	R = 0
	S = 16
	r = int32(uint32(q) >> (uint(S) % 32))
	if r != 0 {
		T = S
	} else {
		T = R
	}
	if r != 0 {
		s = r
	} else {
		s = q
	}
	t = int32(uint32(s) >> 8)
	if t != 0 {
		U = 8
	} else {
		U = 0
	}
	if t != 0 {
		u = t
	} else {
		u = s
	}
	v = int32(uint32(u) >> 4)
	if v != 0 {
		V = 4
	} else {
		V = 0
	}
	if v != 0 {
		w = v
	} else {
		w = u
	}
	x = int32(uint32(w) >> 2)
	if x != 0 {
		W = 2
	} else {
		W = 0
	}
	if x != 0 {
		X = x
	} else {
		X = w
	}
	return e<<5 | base.B2i32(q != R) | T | U | V | W + base.B2i32(1 < uint32(X))
}
func Fn14485(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, k, f, b, I, J, K, g, h, i, l, n, c, L, o, p int32
	var q, r, s, t, j, u, v, d, e, w, x, y, z, A, B, C int32
	var D, E, F, N, G int32
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if H == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l0 != l1 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = 1
	i = b - h
	l = 2
	n = i << (uint(l) % 32)
	c = *(*int32)(unsafe.Add(a, uint32(n+f)))
	*(*int32)(unsafe.Add(a, uint32(g+n))) = int32(uint32(c) >> (uint(h) % 32))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = L - base.B2i32(c == h)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	if l <= b {
		goto d
	}
	G = o
e:
	if G == 0 {
		goto f
	}
g:
	return 1
a:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	return 1
b:
	I = Fn14412(m, l0, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto h
	}
	if I == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K
	goto c
h:
	return 0
i:
	return 0
d:
	if i&1 != 0 {
		goto j
	}
	t = c
	j = i
k:
	if b != 2 {
		goto l
	}
m:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = N
	goto e
j:
	p = 2
	q = b - p
	r = q << (uint(p) % 32)
	s = *(*int32)(unsafe.Add(a, uint32(r+f)))
	*(*int32)(unsafe.Add(a, uint32(g+r))) = c<<31 | int32(uint32(s)>>1)
	t = s
	j = q
	goto k
l:
	u = 2
	v = j<<(uint(u)%32) - 8
	d = f + v
	e = v + g
	w = t
	x = j + u
n:
	y = 4
	z = 31
	A = *(*int32)(unsafe.Add(a, uint32(d+y)))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(e+y))) = w<<(uint(z)%32) | int32(uint32(A)>>(uint(B)%32))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A<<(uint(z)%32) | int32(uint32(C)>>(uint(B)%32))
	D = 8
	E = 2
	F = x - E
	if E < F {
		d = d - D
		e = e - D
		w = C
		x = F
		goto n
	}
	goto m
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto g
}
func Fn15180(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, l, n, o, p, E, F, i, G, q, H, r, I int32
	var J, K, L, N, g, c, s, j, t, O, u, v, w, h, P, Q int32
	var x, y, z, A, B, R, S, C, T, U, k int32
	var D int64
	d = 0
	e = m.G0
	b = e + -64
	m.G0 = b
	if l0 == d {
		g = d
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if base.B2i32(l != 256)&base.B2i32(l != 128) != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if n == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+132))
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if p == 0 {
		goto a
	}
	E = m.T0[o].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	c = E
h:
	if c == 0 {
		goto d
	}
	if c == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s == 0 {
		goto e
	}
	j = c
	t = s
i:
	O = Fn28015(m, 8774738, t)
	a = m.M
	if O == 0 {
		goto j
	}
	u = j + 20
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		j = u
		t = v
		goto i
	}
e:
	w = 0
k:
	if w == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	h = e + -48
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e + -52
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(h))) = 8774738
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = D
	P = Fn15103(m, l0, e+-48)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	x = -1
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if y <= 0 {
		goto l
	}
	z = y
m:
	if P != 1 {
		goto n
	}
	A = z
o:
	k = A
f:
	m.G0 = b - -64
	return k
d:
	if l0 != 0 {
		goto p
	}
g:
	Fn15026(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	Fn15027(m, 8988440, 796, 8773354)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	C = 0
	Fn15028(m, 6, 159, C, C)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	k = -1
	goto f
c:
	c = g
	goto h
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == 0 {
		g = d
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+100))
	if G == 0 {
		g = d
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if q == 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+108))
	r = H
r:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+100))
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, I, r)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		g = L
		goto c
	}
b:
	return 0
q:
	r = 0
	goto r
j:
	w = j
	goto k
l:
	z = x
	goto m
n:
	A = x
	goto o
s:
	U = *(*int32)(unsafe.Add(a, uint32(B)+8))
	k = U
	goto f
p:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B != 0 {
		goto s
	}
	goto g
	goto g
}
func Fn15200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, n, e, o, p, q, h, r, s, i, d, f, g, t int32
	var u, v, w, x, j, y, z, A, B, c int32
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	l = Fn14335(m, l0, 9315432, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l <= 0 {
		goto d
	}
	if l3 == 0 {
		goto c
	}
	e = 0
	o = Fn14335(m, l0, 9300056, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o <= 0 {
		c = e
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if l3-1 != 0 {
		goto e
	}
	h = 9357320
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	r = Fn14335(m, l0, 8558377, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r <= 0 {
		c = e
		goto b
	}
	if l3 == 1 {
		goto c
	}
	i = 1
	d = 0
g:
	f = d + 1
	if f&15 == 0 {
		goto h
	}
i:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d+(l2+i)))))
	if d == l3-2 {
		goto j
	}
	j = 9159778
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	y = Fn14335(m, l0, 8558377, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if 0 < y {
		goto l
	}
	c = 0
b:
	m.G0 = b + 48
	return c
a:
	return 0
d:
	c = 0
	goto b
c:
	A = Fn14335(m, l0, 9356698, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = base.B2i32(0 < A)
	goto b
e:
	h = 9159778
	goto f
h:
	g = 0
	t = Fn14335(m, l0, 9356698, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t <= 0 {
		c = g
		goto b
	}
	v = Fn14335(m, l0, 9300056, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v <= 0 {
		c = g
		goto b
	}
	goto i
j:
	j = 9357320
	goto k
l:
	if l3-i == f {
		goto c
	}
	d = f
	goto g
}
func Fn15201(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, f, h, b, q, g, r, s, t, u, v, i, w, x, y int32
	var z, A, j, B, C, k, D, E, F, l, G, H, n, I, J, o int32
	var p, K, L, e int32
	d = m.G0
	c = d + -64
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if f != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = Fn15199(m, l0, 9299974, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i != 0 {
		goto h
	}
i:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = Fn15199(m, l0, 9299986, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j != 0 {
		goto j
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if k != 0 {
		goto l
	}
m:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if l != -1 {
		goto n
	}
o:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if n != -1 {
		goto p
	}
e:
	o = 1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if p == 0 {
		e = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	K = Fn14335(m, l0, 9327400, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if 0 < K {
		e = o
		goto d
	}
c:
	e = 0
d:
	m.G0 = c - -64
	return e
g:
	switch f - 1126 {
	case 0:
		h = 23447360
		goto f
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85:
		goto u
	case 86:
		goto v
	case 87:
		goto w
	case 88:
		goto x
	case 89:
		goto y
	case 90:
		goto z
	case 91:
		goto A
	default:
	}
	switch f - 1 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
	}
u:
	b = 0
a:
	if b == 0 {
		goto E
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	g = q
F:
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	r = Fn14335(m, l0, 9314453, d+-16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r <= 0 {
		goto c
	}
	e = 1
	goto d
f:
	b = h
	goto a
D:
	h = 23447724
	goto f
C:
	b = 23447696
	goto a
B:
	b = 23447668
	goto a
A:
	b = 23447640
	goto a
z:
	b = 23447612
	goto a
y:
	b = 23447584
	goto a
x:
	b = 23447556
	goto a
w:
	b = 23447528
	goto a
v:
	b = 23447500
	goto a
t:
	b = 23447472
	goto a
s:
	b = 23447444
	goto a
r:
	b = 23447416
	goto a
q:
	b = 23447388
	goto a
E:
	g = 0
	goto F
b:
	return 0
h:
	w = Fn15199(m, l0, 9299968, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		goto c
	}
	goto i
j:
	B = Fn15199(m, l0, 9299980, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == 0 {
		goto c
	}
	goto k
l:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	E = Fn15200(m, l0, 9159610, k, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 0 {
		goto c
	}
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	G = Fn14335(m, l0, 9327340, d+-32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G <= 0 {
		goto c
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	I = Fn14335(m, l0, 9327352, d+-48)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I <= 0 {
		goto c
	}
	goto e
	goto e
}
func Fn15283(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, y, b, l, n, o, z, A, B, f, p, C, g, D, E, F int32
	var q, G, r, H, I, J, K, L, c, s, t, u, N, d, O, v int32
	var P, h, i, j, k, Q, R, w, S, T, U, V, W, X, Y, Z int32
	var x int32
	_ = Y
	e = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	l = b + 28
	n = b + 8
	if l != 0 {
		goto d
	}
e:
	if n != 0 {
		goto f
	}
g:
	f = b + 16
	p = b + 12
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if g == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if p == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(p))) = E
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if F != 16 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H == 23383644 {
		goto j
	}
	K = Fn15270(m, 0, b+24, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = K
k:
	s = 104
	if c != 0 {
		goto l
	}
	t = s
	u = 86
m:
	h = u
	i = 0
	j = t
	k = e
c:
	Fn15026(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15027(m, 8983707, h, 8866245)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 5, j, w, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn14151(m, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15243(m, i)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = e
n:
	m.G0 = b + 32
	return x
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = A
	goto e
f:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	goto b
o:
	Fn14151(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = Fn15670(m, l0, X, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	x = 1
	goto n
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = Fn14209(m, b+28, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d == 0 {
		goto p
	}
	v = Fn14102(m, d, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = v
	if v != 0 {
		goto o
	}
	h = 97
	i = c
	j = 109
	k = d
	goto c
i:
	t = 105
	u = 77
	goto m
j:
	I = Fn15272(m, 0, b+24, r)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		c = I
		goto k
	}
a:
	return 0
p:
	h = 91
	i = c
	j = s
	k = e
	goto c
}
func Fn15552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, b, c, n, o, g, p, h, q, r, f, s, t, u, d, v int32
	var i, w, x, y, z, j, A, B, C, D, E, F, k, G, H, I int32
	var J, K, L, N, e int32
	_, _ = w, H
	l = m.G0
	b = l - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h&2048 != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t != 256 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if u == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if d == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if v == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h | 2048
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = Fn15030(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	z = *(*int32)(unsafe.Add(a, uint32(d)+100))
	j = m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, y, l1, l2, l3, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 0 < j {
		goto d
	}
	B = Fn15032(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto d
	}
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8979676, 570, 8404963)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i != 0 {
		goto g
	}
	k = 9357320
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	Fn15028(m, 6, 234, 8560584, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	H = Fn15033(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = j
c:
	m.G0 = b + 16
	return e
e:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8979676, 549, 8404963)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 6, 134, g, g)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		e = -1
		goto c
	}
a:
	return 0
f:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8979676, 554, 8404963)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 6, 188, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = f
	goto c
b:
	J = Fn15548(m, l0, l3, l4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J <= 0 {
		goto i
	}
	L = Fn15551(m, l0, l1, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = L
	goto c
g:
	k = i
	goto h
i:
	e = -1
	goto c
}
func Fn15656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, h, q, r, s, t, u, v, w, x, d, e, f, y, i int32
	var z, A, j, k, l, B, C, b, D, E, n, F, g, G, H, c int32
	if l1 == 0 {
		goto d
	}
	if l4 == 0 {
		goto d
	}
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8988551, 1495, 8808957)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 6, 786691, h, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
d:
	if l0 == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		goto g
	}
h:
	Fn15660(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 != v {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w != 0 {
		c = 1
		goto c
	}
b:
	if l2 != 0 {
		goto j
	}
	l = 0
	if l1 == l {
		b = l
		goto e
	}
	B = Fn15479(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = B
e:
	if l4|b == 0 {
		goto k
	}
	g = 1
	if l0 == 0 {
		c = g
		goto c
	}
	if l4 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	if b != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	c = g
c:
	return c
a:
	return 0
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if s == 0 {
		goto i
	}
	goto h
j:
	if l3 == -1 {
		goto o
	}
	d = l3
p:
	e = 56
q:
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if y&1 != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	z = Fn28022(m, i)
	a = m.M
	if z != d {
		goto f
	}
	A = Fn15932(m, i, l2, d)
	a = m.M
	if A == 0 {
		k = f
		goto r
	}
f:
	j = e - 4
	if j != -4 {
		e = j
		goto q
	}
	k = 0
r:
	b = k
	goto e
o:
	x = Fn28022(m, l2)
	a = m.M
	d = x
	goto p
k:
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8988551, 1534, 8808957)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 6, 156, n, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return 0
l:
	G = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = G + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l4
	goto m
n:
	if l1 != 0 {
		c = g
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	return 1
}
func Fn15691(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, A, b, n, o, e, h, B, C, D, p, E, q, f, g, F int32
	var G, H, i, r, s, I, t, J, K, j, k, u, l, v, L, w int32
	var N, O, x, P, y, Q, R, d int32
	var z, S, T int64
	c = 0
	A = m.G0
	b = A - 2128
	m.G0 = b
	if l1 == c {
		d = c
		goto a
	}
	if l2 == 0 {
		d = c
		goto a
	}
	n = b + 32
	o = 2048
	base.MemoryFill(m, n, int32(0), o)
	e = b + 2080
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	h = b + 12
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	z = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(h))) = z
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = B
	S = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+2108)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+2100)) = T
	C = Fn15684(m, l0, b+2080)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 0 {
		i = 0
		r = c
		goto c
	}
	p = b + 2080
	if p == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+16))
	q = base.B2i32(E != -1)
f:
	if q == 0 {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+2096))
	if f == 0 {
		d = c
		goto a
	}
	g = Fn15906(m, f, 8988551, 2166)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if g == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = g
	G = Fn15684(m, l0, b+2080)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G != 0 {
		i = g
		r = f
		goto c
	}
	k = g
	u = f
	l = 0
g:
	v = b + 2080
	if v == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(v)+16))
	w = base.B2i32(L != -1)
i:
	if w != 0 {
		goto j
	}
	Fn15908(m, k, 8988551, 2184)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	d = l
a:
	m.G0 = b + 2128
	return d
k:
	x = b + 2080
	if x == 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)+16))
	y = base.B2i32(P != -1)
m:
	if y != 0 {
		goto n
	}
d:
	d = j
	goto a
c:
	s = b + 2080
	if s == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)+16))
	t = base.B2i32(I != -1)
p:
	if t != 0 {
		goto q
	}
	j = c
r:
	if i == 0 {
		goto k
	}
	k = i
	u = r
	l = j
	goto g
b:
	return 0
e:
	q = 0
	goto f
o:
	t = 0
	goto p
q:
	J = Fn15988(m, b+2080, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	j = J
	goto r
h:
	w = 0
	goto i
j:
	Fn15910(m, k, u, 8988551, 2182)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	d = l
	goto a
l:
	y = 0
	goto m
n:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+2092))
	Fn15911(m, b+32, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn15794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var q, b, h, i, e, r, c, f, s, d, g, t, j, k, u, v int32
	var w, l, n, x, y, o, z int32
	var A, B, C, D, E, F, p, G, H int64
	q = m.G0
	b = q - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l3
	h = b + 32
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 140
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = 8855566
	i = b + 52
	if l4 != 0 {
		goto c
	}
	c = i
d:
	if l6 != 0 {
		goto e
	}
	d = c
f:
	if l8 != 0 {
		goto g
	}
	j = d
h:
	k = b + 12
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	p = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(k))) = p
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	G = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(j))) = H
	v = Fn15499(m, l0, l1, l2, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = 0
	n = base.B2i32(l < v)
	if n == l {
		goto i
	}
b:
	m.G0 = b + 144
	return n
c:
	e = b + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(e))) = 8473252
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = r
	A = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(i))) = B
	c = b + 72
	goto d
e:
	f = b + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l7
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l6
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(f))) = 8410798
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	C = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(c))) = D
	d = c + 20
	goto f
g:
	g = b + 12
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l9
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l8
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(g))) = 8636847
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	E = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(d))) = F
	j = d + 20
	goto h
a:
	return 0
i:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8982889, 269, 8778953)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 57, 164, o, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15816(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, d, x, o, p, q, r, i, j, f, s, k, t, u, y int32
	var z, l, v, g, h, n, w, A, B, C, c int32
	b = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == b {
		c = b
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	o = 1
	p = e - o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + o
	if x != 2 {
		c = b
		goto a
	}
	if p == 0 {
		c = b
		goto a
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	r = 2
	i = e - r
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	j = d + r
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	f = q & 255
	if 0 <= q {
		goto d
	}
	switch f - 129 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		c = b
	}
a:
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	if g == 0 {
		c = b
		goto a
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if w < 0 {
		c = b
		goto a
	}
	if g == 1 {
		goto c
	}
	if w != 0 {
		goto c
	}
	A = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	if 0 <= A {
		c = b
		goto a
	}
c:
	B = Fn14416(m, h, g, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	c = base.B2i32(B != 0)
	goto a
d:
	if uint32(i) < uint32(f) {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + j
	g = f
	h = j
	n = i - f
	goto b
f:
	if uint32(e) < 4 {
		c = b
		goto a
	}
	u = e - 4
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	l = y | z<<8
	if uint32(u) < uint32(l) {
		c = b
		goto a
	}
	v = d + 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + l
	g = l
	h = v
	n = u - l
	goto b
e:
	if i == 0 {
		c = b
		goto a
	}
	s = e - 3
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32(s) < uint32(k) {
		c = b
		goto a
	}
	t = d + 3
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + k
	g = k
	h = t
	n = s - k
	goto b
g:
	return 0
}
func Fn15817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, q, b, e, r, k, l, h, n, f, i, o, s, t, j, p int32
	var g, u, v, w, x, y, z, d int32
	c = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	if l3 <= c {
		d = c
		goto a
	}
	if l3 == 1 {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if r != 48 {
		d = c
		goto a
	}
	k = 2
	l = l3 - k
	h = e + k
	n = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	f = n & 255
	if 0 <= n {
		goto d
	}
	switch f - 129 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		d = c
	}
a:
	m.G0 = b + 16
	return d
b:
	u = Fn15816(m, b+4, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	if u == 0 {
		d = c
		goto a
	}
	w = Fn15816(m, b+4, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if w == 0 {
		d = c
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if y != 0 {
		d = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	d = g - z
	goto a
d:
	if uint32(l) < uint32(f) {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = f + h
	goto b
f:
	if uint32(l3) < 4 {
		d = c
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	j = s | t<<8
	if uint32(l3-4) < uint32(j) {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	p = e + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	g = j + p
	goto b
e:
	if l == 0 {
		d = c
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(l3-3) < uint32(i) {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	o = e + 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	g = i + o
	goto b
c:
	return 0
}
func Fn16324(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, z, A, l, d, B, j, n, o, C, p, q, D, b, c, f int32
	var k, r, s, t, u, v, w, e, g, h, E, x, y int32
	var F, G, H int64
	i = 0
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = z + A
	d = Fn15905(m, (l-base.B2i32(l != i))*24+32, 8986130, 549)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if d != 0 {
		goto c
	}
d:
	return d
b:
	return 0
c:
	j = 8
	n = l1 + j
	o = l0 + j
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	p = C & -2
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = 0
	c = i
	f = d + j
	k = i
	r = p
e:
	if D <= c {
		goto f
	}
	if q <= b {
		goto g
	}
	s = 24
	t = o + c*s
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = n + b*s
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if u <= w {
		goto h
	}
	e = v
	g = b + 1
	h = c
a:
	F = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(f))) = H
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	x = 1
	y = E&x | r
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(y)
	b = g
	c = h
	f = f + 24
	k = k + x
	r = y
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	goto d
f:
	if q <= b {
		goto i
	}
	e = n + b*24
	g = b + 1
	h = c
	goto a
g:
	e = o + c*24
	g = b
	h = c + 1
	goto a
h:
	e = t
	g = b + base.B2i32(u == w)
	h = c + 1
	goto a
}
func Fn16404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, p, b, q, r, s, h, t, u, v, w, x, i, j, y, z int32
	var k, A, B, g, C, l, D, c, E, F, G, n, e, f, H, o int32
	d = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = Fn16144(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 912 {
		goto e
	}
	o = d
f:
	m.G0 = b + 16
	return o
a:
	return 0
e:
	h = Fn16428(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	u = Fn16429(m, h, b, b+4, b+8, b+12)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		f = d
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w < 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x == 1 {
		goto h
	}
	i = 604
	j = 139
i:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8983749, i, 8700356)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 4, j, k, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = d
b:
	Fn16413(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = f
	goto f
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	g = Fn15178(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g <= 0 {
		f = d
		goto b
	}
	l = 2
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	c = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(l) < uint32(c-672) {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if c != F {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if G == g {
		n = l
		goto j
	}
d:
	n = 0
j:
	if c != 4 {
		goto k
	}
	e = 39
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 912
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	f = 1
	goto b
g:
	i = 596
	j = 150
	goto i
l:
	e = g << 2
	goto c
k:
	if c == 64 {
		e = c
		goto c
	}
	if c != 114 {
		goto l
	}
	e = 68
	goto c
}
func Fn16645(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, q, r, s, j, e, f, t, u, v, g, c, k, h, w, l int32
	var x, y, z, A, B, C, D, E, F, d, G, H, I, n, o, J int32
	var p, i, K int32
	b = Fn16863(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if b == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		goto b
	}
	if b == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	j = s
h:
	if j <= 0 {
		i = 1
		goto e
	}
	e = 0
i:
	f = 0
	if b == f {
		g = f
		goto d
	}
	if e < 0 {
		g = f
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t <= e {
		g = f
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u+e<<2)))
	g = v
d:
	c = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto j
	}
	l = k
k:
	x = Fn28015(m, 8914410, c)
	a = m.M
	if x == 0 {
		d = 23555408
		goto a
	}
	y = Fn28015(m, 8800712, c)
	a = m.M
	if y == 0 {
		d = 23555420
		goto a
	}
	z = Fn28015(m, 8800752, c)
	a = m.M
	if z == 0 {
		d = 23555432
		goto a
	}
	A = Fn28015(m, 8933968, c)
	a = m.M
	if A == 0 {
		d = 23555444
		goto a
	}
	B = Fn28015(m, 8935987, c)
	a = m.M
	if B == 0 {
		d = 23555456
		goto a
	}
	C = Fn28015(m, 8660757, c)
	a = m.M
	if C == 0 {
		d = 23555468
		goto a
	}
	D = Fn28015(m, 8886518, c)
	a = m.M
	if D == 0 {
		d = 23555480
		goto a
	}
	E = Fn28015(m, 8641832, c)
	a = m.M
	if E == 0 {
		d = 23555492
		goto a
	}
	F = Fn28015(m, 8800765, c)
	a = m.M
	if F != 0 {
		goto b
	}
	d = 23555504
a:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	H = Fn14174(m, l, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	if H == 0 {
		goto b
	}
	n = 1
	o = e + n
	if b == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	p = J
m:
	if o < p {
		e = o
		goto i
	}
	i = n
e:
	Fn16527(m, b, 9610)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		return i
	}
c:
	return 0
f:
	return 0
b:
	i = 0
	goto e
g:
	j = -1
	goto h
j:
	h = Fn14153(m, 3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if h == 0 {
		goto b
	}
	l = h
	goto k
l:
	p = -1
	goto m
}
func Fn16854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, f, s, x, n, b, o, y, t, z, q, e, c, A, r, B int32
	var p, C, D, E, u, F, v, G, H, g, h, i, I, J, j, k int32
	var l, K, L, N, w int32
	d = 0
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l0 == d {
		b = d
		goto d
	}
	s = Fn15919(m, l0, 8982278, 47)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if s != 0 {
		b = s
		goto d
	}
	n = 0
	if f == n {
		g = n
		h = d
		i = n
		goto b
	}
	j = n
	k = d
	l = n
c:
	Fn15908(m, j, 8982278, 74)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15908(m, l, 8982278, 75)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15908(m, k, 8982278, 76)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = 0
g:
	return w
b:
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn16515(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	j = g
	k = h
	l = i
	goto c
d:
	if l1 == 0 {
		e = d
		goto e
	}
	o = 0
	y = Fn28008(m, l1, o, l2)
	a = m.M
	if y != 0 {
		goto h
	}
	t = Fn15920(m, l1, l2, 8982278, 53)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if t != 0 {
		e = t
		goto e
	}
	q = 0
	if f == q {
		g = o
		h = q
		i = b
		goto b
	}
	j = o
	k = q
	l = b
	goto c
a:
	return 0
e:
	c = Fn15905(m, 12, 8982278, 57)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	if f != 0 {
		goto j
	}
	p = Fn16511(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if p != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	if p != 0 {
		v = p
		goto f
	}
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8982278, 60, 8781155)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 34, 524303, u, u)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = c
	h = e
	i = b
	goto b
h:
	if f == 0 {
		g = o
		h = d
		i = b
		goto b
	}
	j = o
	k = d
	l = b
	goto c
i:
	r = 0
	if f == r {
		g = r
		h = e
		i = b
		goto b
	}
	j = r
	k = e
	l = b
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	G = Fn16524(m, v, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		w = 1
		goto g
	}
	if f != 0 {
		j = c
		k = e
		l = b
		goto c
	}
	g = c
	h = e
	i = b
	goto b
j:
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	v = B
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 10695
	goto l
}
func Fn17332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var y, b, c, g, h, e, d, i, z, A, B, C, D, E, F, G int32
	var j, H, k, l, n, o, p, q, f, r, s, I, t, J, u, K int32
	var L, v, w, N, x int32
	var O, P, Q, R int64
	y = m.G0
	b = y - 32
	m.G0 = b
	if l4&7 != 0 {
		goto a
	}
	if uint32(l4+2147483639) <= 2147483662 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	c = l4 - 8
	if c != 0 {
		goto c
	}
d:
	if c == 0 {
		goto a
	}
	g = int32(uint32(c)>>3) * 6
	h = 0
e:
	e = l2 + l4 - 16
	d = g
	i = 0
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	A = z ^ d
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(A)
	if 256 <= uint32(d) {
		goto g
	}
h:
	P = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	j = b + 16
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, j, j, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e))) = Q
	k = 8
	l = d - 1
	n = i + k
	if uint32(n) < uint32(c) {
		e = e - k
		d = l
		i = n
		goto f
	}
	o = h + 1
	if o != 6 {
		g = l
		h = o
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	if l1 != 0 {
		goto i
	}
	p = 23609864
j:
	q = 0
	f = q
	r = q
k:
	s = b + 8 + f
	I = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	t = p + f
	J = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	u = 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(s+u))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(t+u))))
	v = r | (I ^ J) | (K ^ L)
	w = f + 2
	if 8 != w {
		f = w
		r = v
		goto k
	}
	if v == 0 {
		x = c
		goto l
	}
	Fn15911(m, l2, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
a:
	x = 0
l:
	m.G0 = b + 32
	return x
c:
	base.MemoryCopy(m, l2, l3+8, c)
	goto d
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	C = B ^ int32(uint32(d)>>8)
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	E = D ^ int32(uint32(d)>>16)
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	G = F ^ int32(uint32(d)>>24)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(G)
	goto h
b:
	return 0
i:
	p = l1
	goto j
}
func Fn17858(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, ag, k, r, s, ah, t, ai, aj, u, l, v, f, g, w int32
	var n, x, y, z, A, B, C, D, E, F, G, H, I, o, J, K int32
	var L, N, O, P, h, Q, R, S, T, U, V, W, X, d, ak, Y int32
	var Z, aa, ab, i, e, p, q, ac, ad, j, ae, af int32
	var al int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if ag != 3 {
		goto b
	}
	if c == 0 {
		goto c
	}
	if uint32(l2) < uint32(c) {
		goto d
	}
	d = c
e:
	if d != 0 {
		goto f
	}
g:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	Y = l1 + d
	Z = l2 - d
	aa = ak - d
	ab = 1
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = aa
	i = Y
	e = Z
	p = ab
i:
	if e == 0 {
		goto a
	}
	if uint32(e) < uint32(b) {
		goto j
	}
	q = base.I32_rem_u_s(e, b)
	ac = e - q
	Fn17850(m, l0, i, ac, b, p)
	a = m.M
	if q == 0 {
		goto a
	}
	ad = i + ac
	j = q
	ae = 1
k:
	af = l0 + 200
	Fn17850(m, l0, af, b, b, ae)
	a = m.M
	if j != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = b - j
a:
	return 1
b:
	k = l0 + 200
	r = k + c
	s = b - c
	if s != 0 {
		goto n
	}
o:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+380)))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ah)
	t = k + b - 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aj = ai | 128
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aj)
	if uint32(b) <= uint32(b) {
		goto p
	}
q:
	Y = l1
	Z = l2
	aa = 0
	ab = 0
	goto h
n:
	base.MemoryFill(m, r, int32(0), s)
	goto o
p:
	u = int32(uint32(b) >> 3)
	l = k
	v = b
r:
	if u != 0 {
		goto s
	}
	W = l
t:
	Fn17848(m, l0)
	a = m.M
	X = v - b
	if uint32(b) <= uint32(X) {
		l = W
		v = X
		goto r
	}
	goto q
s:
	f = l
	g = l0
	w = u
u:
	al = *(*int64)(unsafe.Add(a, uint32(g)))
	n = 4
	x = *(*int32)(unsafe.Add(a, uint32(f+n)))
	y = -1431655766
	z = 3
	A = -858993460
	B = 5
	C = -252645136
	D = x & y * z & A * B & C
	E = 17
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = 16
	H = 1431655765
	I = x & H
	o = 1
	J = 858993459
	K = (int32(uint32(I)>>(uint(o)%32)) | I) & J
	L = 2
	N = 252645135
	O = (int32(uint32(K)>>(uint(L)%32)) | K) & N
	P = (int32(uint32(O)>>(uint(n)%32)) | O) & 16711935
	h = 8
	Q = F & H
	R = (int32(uint32(Q)>>(uint(o)%32)) | Q) & J
	S = (int32(uint32(R)>>(uint(L)%32)) | R) & N
	T = int32(uint32(S)>>(uint(n)%32)) | S
	*(*int64)(unsafe.Add(a, uint32(g))) = al ^ (base.I64_extend_i32_u(D*E&-16777216|int32(uint32(F&y*z&A*B&C*E&-16711936*257)>>(uint(G)%32))|D*4352&16711680)<<32 | base.I64_extend_i32_u((int32(uint32(P)>>(uint(h)%32))|P)<<(uint(G)%32)|(T&255|int32(uint32(T)>>(uint(h)%32))&65280)))
	U = f + h
	V = w - o
	if V != 0 {
		f = U
		g = g + h
		w = V
		goto u
	}
	W = U
	goto t
c:
	i = l1
	e = l2
	p = 1
	goto i
d:
	d = l2
	goto e
f:
	base.MemoryCopy(m, l1, l0+b-c+200, d)
	goto g
j:
	ad = i
	j = e
	ae = p
	goto k
l:
	base.MemoryCopy(m, ad, af, j)
	goto m
}
func Fn17949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, d, j, o, b, c, k, f, p, l, q, r, s, t, u, v int32
	var g, h, w, x, y, z, A, B, C, D, i, E, F, G, H, I int32
	var J, K, n, L int32
	_, _, _, _, _, _ = x, z, B, F, H, J
	e = m.G0
	d = e + -64
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(j)+144))
	b = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(j)+148))
	p = *(*int32)(unsafe.Add(a, uint32(f)+28))
	l = *(*int32)(unsafe.Add(a, uint32(f)+20))
	q = *(*int32)(unsafe.Add(a, uint32(f)+40))
	m.T0[q].(func(*base.Module, int32, int32))(m, d, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.T0[s].(func(*base.Module, int32, int32))(m, d, 5)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.T0[u].(func(*base.Module, int32, int32))(m, d, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 0
	h = l4
b:
	m.T0[l].(func(*base.Module, int32, int32))(m, d, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.MemoryCopy(m, c, k, int32(400))
	x = Fn17854(m, c, d, 32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn17854(m, c, l1, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn17855(m, c, e+-32, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.T0[l].(func(*base.Module, int32, int32))(m, l3, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = 0
c:
	m.T0[p].(func(*base.Module, int32, int32))(m, l3, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.MemoryCopy(m, c, k, int32(400))
	F = Fn17854(m, c, l3, 32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn17854(m, c, e+-32, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn17855(m, c, e+-32, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = i + 1
	if n != 15 {
		i = n
		goto c
	}
	if b != 0 {
		goto d
	}
e:
	if g != b<<1+2 {
		g = g + 1
		h = h + b
		goto b
	}
	Fn15911(m, e+-32, 32)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		m.G0 = d - -64
		return 1
	}
a:
	return 0
d:
	base.MemoryCopy(m, h, e+-32, b)
	goto e
}
func Fn18100(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, s, b, j, t, k, e, u, l, n, v, w, x, y, z, g int32
	var A, o, B, C, D, E, F, G, H, I, J, K, L, p, N, O int32
	var c, P, Q, h, R, S, i, T, U, q, f, V, W, X, r int32
	d = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j == d {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = t
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	e = Fn14168(m, l0, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if e == 0 {
		f = d
		goto b
	}
	l = b + 28
	n = b + 24
	if l != 0 {
		goto f
	}
g:
	if n != 0 {
		goto h
	}
i:
	g = b + 16
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if o == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(g))) = B
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if C != -1 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = Fn16144(m, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	N = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if K != N {
		f = d
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	c = Fn17966(m, k, l2+4, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if c == 0 {
		f = d
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = *(*int32)(unsafe.Add(a, uint32(c)+144))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if h == S<<2 {
		goto l
	}
	q = 0
m:
	if q != 0 {
		goto n
	}
	f = c
b:
	Fn14170(m, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn17967(m, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = d
o:
	m.G0 = b + 32
	return r
d:
	k = 0
	goto e
n:
	Fn14170(m, e)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		r = c
		goto o
	}
a:
	return 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = y
	goto g
h:
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(n))) = z
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	goto c
k:
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8974580, 659, 9162840)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	Fn15028(m, 57, 249, 8408551, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = d
	goto b
l:
	if h != 0 {
		goto p
	}
q:
	i = 1
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = i
	T = *(*int32)(unsafe.Add(a, uint32(c)+144))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = c + U<<(uint(i)%32)
	q = i
	goto m
p:
	base.MemoryCopy(m, c, Q, h)
	goto q
}
func Fn18162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, r, b, g, s, l, t, u, n, e, v, w, x, y, z, A int32
	var B, o, C, p, c, D, E, F, G, H, I, J, K, L, q, N int32
	var h, i, O, P, Q, d, R, j, S, f int32
	var T, U, V, W int64
	k = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	g = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	l = s & 61440
	if l != 4096 {
		goto e
	}
	if g == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	u = *(*int32)(unsafe.Add(a, _consts[129]))
	T = *(*int64)(unsafe.Add(a, uint32(g)))
	U = *(*int64)(unsafe.Add(a, _consts[130]))
	V = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	W = *(*int64)(unsafe.Add(a, _consts[131]))
	n = base.B2i32(base.I64_extend_i32_u(t^u)|(T^U|(V^W)) == 0)
g:
	if n != 0 {
		goto h
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	v = Fn15945(m, b+4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		j = e
		goto d
	}
	x = Fn19885(m, b+4, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		d = e
		goto b
	}
	z = Fn15947(m, b+4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		d = e
		goto b
	}
	if b == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+4)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	o = 1
j:
	if o == 0 {
		d = e
		goto b
	}
	Fn15955(m, b+4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p == 0 {
		goto k
	}
	c = Fn15905(m, p, 8974017, 951)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c == 0 {
		d = c
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = Fn15942(m, b+4, c, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		d = c
		goto b
	}
	H = Fn19885(m, b+4, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		d = c
		goto b
	}
	J = Fn15947(m, b+4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		d = c
		goto b
	}
	if b == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(b+4)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	q = 1
m:
	if q == 0 {
		d = c
		goto b
	}
	Fn15955(m, b+4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = c
n:
	i = Fn14150(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if i == 0 {
		j = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 16
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14152(m, i, h, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	f = 1
c:
	m.G0 = b + 32
	return f
e:
	if l != 0 {
		f = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	f = 1
	goto c
f:
	n = 1
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	f = 1
	goto c
d:
	Fn15908(m, j, 8974017, 984)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		f = k
		goto c
	}
a:
	return 0
b:
	Fn15955(m, b+4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	j = d
	goto d
i:
	o = 0
	goto j
k:
	h = 0
	goto n
l:
	q = 0
	goto m
}
func Fn18202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, b, i, q, r, s, t, u, v, j, k, d, w, x, y, z int32
	var A, B, C, D, E, F, l, n, f, G, g, H, I, h, o, J int32
	var K, L, e, N, c int32
	p = m.G0
	b = p - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	i = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	q = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if q != 0 {
		goto d
	}
	if l4 == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	C = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, B, b+4, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = E
	n = F
g:
	f = Fn18458(m, l1, l2, n, l, l5, l6)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f != 0 {
		goto h
	}
	h = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	switch J - 6 {
	case 0:
		goto i
	default:
		e = h
	case 10:
		goto j
	}
c:
	Fn14170(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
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
	j = i
	k = 0
l:
	d = Fn18457(m, l1, l2, k, j, l5, l6)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto m
	}
	y = Fn16211(m, l0, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn16210(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = y
	goto b
k:
	r = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	s = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, r, b+12, b+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = u
	k = v
	goto l
a:
	return 0
n:
	c = 0
	goto b
m:
	Fn16210(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 0
	goto b
e:
	l = -1
	n = 0
	goto g
f:
	c = 0
	goto b
h:
	g = 0
	H = Fn16200(m, 10268, 9012442, l0, f, g, g, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = H
	goto c
j:
	Fn14151(m, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = h
	goto c
i:
	Fn14113(m, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = h
	goto c
}
func Fn18487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, l, c, i, n, o, d, p, j, q, e, r, s, t, f, u int32
	var k, v, w, x, y, z, A, B, C, D, g, E, F, G, H, I int32
	var J, b int32
	h = 0
	l = m.G0
	c = l - 32
	m.G0 = c
	if l1 != 0 {
		goto d
	}
	i = h
e:
	if i == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if uint32(j) <= 3 {
		goto g
	}
	e = h
h:
	if l2&1 != 0 {
		goto i
	}
	if l2&2 == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if B&1 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	F = Fn14335(m, l0, 9338104, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if 0 < F {
		goto c
	}
	b = 0
b:
	m.G0 = c + 32
	return b
d:
	i = l0
	goto e
f:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8976417, 395, 8435663)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 57, 786690, d, d)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		b = d
		goto b
	}
a:
	return 0
g:
	q = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[132])))
	e = q
	goto h
c:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	I = Fn15200(m, l0, 9159475, l1+9, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	b = base.B2i32(I != 0)
	goto b
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if r == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	k = 0
	v = Fn14335(m, l0, 9338084, c+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v <= 0 {
		b = k
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	z = Fn15200(m, l0, 9158318, x, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		b = k
		goto b
	}
	goto c
k:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8976417, 416, 8435663)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 221, f, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	b = f
	goto b
j:
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8976417, 427, 8435663)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 57, 220, g, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	b = g
	goto b
}
func Fn18709(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, e, f, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, g, h, d, i, B, C, j, D, k, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S int32
	var T, c int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn15906(m, 48, 8985518, 334)
	a = m.M
	n = m.ExcPending
	if n != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != 0 {
		goto e
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = Fn17145(m, p, q, b+24, b+28)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	v = Fn17145(m, t, u, b+32, b+36)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = Fn17145(m, x, y, b+16, b+20)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	g = 8
	h = b + g
	d = l0 + g
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i != 0 {
		goto g
	}
	j = 0
h:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	k = 1
i:
	if k != 0 {
		T = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
		return b
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15554(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn17138(m, b+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15910(m, I, J, 8985518, 374)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn15910(m, L, N, 8985518, 375)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn15910(m, P, Q, 8985518, 376)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	Fn15908(m, b, 8985518, 387)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
e:
	f = Fn15555(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		goto b
	}
	goto f
g:
	B = Fn15087(m, i)
	a = m.M
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(d)+4))
		j = C
		goto h
	}
	k = 0
	goto i
}
func Fn18946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, w, b, p, q, f, e, c, g, j, k, x, y, z, r, A int32
	var s, B, t, C, D, E, l, n, h, i, u, v, F, G, o int32
	d = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	if l0 == d {
		o = d
		goto c
	}
	if l1&1 == 0 {
		o = d
		goto c
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	if l2 == p {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if q == 0 {
		goto e
	}
	f = 0
	e = l2
	c = q
	g = d
	j = d
	k = d
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if x != 112 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if y != 114 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch z - 105 {
	case 0:
		goto h
	default:
		l = f
		n = g
		h = j
		i = k
	case 6:
		goto i
	}
d:
	u = e + 20
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		f = l
		e = u
		c = v
		g = n
		j = h
		k = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
e:
	F = Fn18942(m, l0, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	o = F
c:
	m.G0 = b + 32
	return o
a:
	l = f
	n = g
	h = j
	i = k
	goto d
f:
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	Fn15027(m, 8965821, t, 8611173)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn15028(m, 57, 252, 8909657, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	o = 0
	goto c
i:
	B = Fn28015(m, 8549723, c+3)
	a = m.M
	if B != 0 {
		goto a
	}
	if g == 0 {
		l = f
		n = e
		h = j
		i = e
		goto d
	}
	t = 63
	goto f
h:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if r != 118 {
		goto j
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	s = A
k:
	if s != 0 {
		goto a
	}
	if f == 0 {
		l = e
		n = g
		h = e
		i = k
		goto d
	}
	t = 52
	goto f
j:
	s = 118 - r
	goto k
b:
	return 0
}
func Fn19025(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, p, f, q, d, h, l, b, r, s, g, t, n, u, i, o int32
	var v, w, j, x, y, z, k, A, B, C, D, E, c int32
	e = 0
	p = m.G0
	f = p - 16
	m.G0 = f
	if l0 == e {
		c = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q&3 == 2 {
		c = e
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(l) <= 4 {
		goto d
	}
e:
	Fn15908(m, d, 8977280, 108)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = e
b:
	m.G0 = f + 16
	return c
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	g = l * 28
	t = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[133])))
	n = t - 1454
	if uint32(n) <= 2 {
		goto g
	}
	i = 0
h:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 23700224
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if v&3 == o {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	j = Fn15186(m, h, d, w, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
	k = Fn15186(m, h, d, z, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if j == 0 {
		goto c
	}
	if k == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	c = b
	goto b
d:
	b = Fn15905(m, 28, 8977280, 95)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
	goto e
a:
	return 0
g:
	u = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[136])))
	i = u
	goto h
i:
	c = b
	goto b
c:
	Fn15908(m, d, 8977280, 80)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15665(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15665(m, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15908(m, b, 8977280, 83)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = 0
	goto b
}
func Fn19140(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, F, k, t, f, g, d, e, h, G, H, I, u, J, K, L int32
	var i, b, c, v, w, x, N, l, O, y, p, z, P, q, A, Q int32
	var R, B, S, n, T, C, r, D, U, s, E, V, W, o int32
	j = 0
	F = m.G0
	k = F - 16
	m.G0 = k
	if l0 == j {
		goto e
	}
	if l1 == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t == 0 {
		goto c
	}
	f = l1
	g = t
	d = j
	e = j
	h = j
i:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch G - 98 {
	case 0:
		goto j
	default:
		i = d
		b = e
		c = h
	case 17:
		goto k
	}
b:
	v = f + 20
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != 0 {
		f = v
		g = w
		d = i
		e = b
		h = c
		goto i
	}
	if b != 0 {
		goto l
	}
m:
	if c == 0 {
		goto c
	}
	B = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(S)))
	if n == B {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	C = T
o:
	if C != 0 {
		goto p
	}
	E = 0
q:
	V = Fn15981(m, c, E)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		o = B
		goto d
	}
c:
	o = 1
d:
	m.G0 = k + 16
	return o
e:
	o = 0
	goto d
f:
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8965381, u, 8614228)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	Fn15028(m, 57, 252, 8909657, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto e
k:
	I = Fn28015(m, 8775263, g+1)
	a = m.M
	if I != 0 {
		i = d
		b = e
		c = h
		goto b
	}
	if e == 0 {
		i = d
		b = f
		c = h
		goto b
	}
	u = 74
	goto f
j:
	H = Fn28015(m, 8773922, g+1)
	a = m.M
	if H != 0 {
		i = d
		b = e
		c = h
		goto b
	}
	if d == 0 {
		i = f
		b = e
		c = f
		goto b
	}
	u = 50
	goto f
a:
	return 0
l:
	x = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	if l == x {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	y = O
s:
	if y != 0 {
		goto t
	}
	A = 0
u:
	Q = Fn15981(m, b, A)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		o = x
		goto d
	}
	goto m
r:
	y = 0
	goto s
t:
	p = 0
	if l == p {
		q = p
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if z == 0 {
		q = p
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(z)+4))
	q = P
g:
	A = q
	goto u
n:
	C = 0
	goto o
p:
	r = 0
	if n == r {
		s = r
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D == 0 {
		s = r
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(D)+4))
	s = U
h:
	E = s
	goto q
}
func Fn19171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, r, d, h, e, i, s, t, c, j, b, u, v, k, w, l int32
	var n, x, o, y, z, p, q, A, B, C, D, E, F, f, G int32
	g = 0
	r = m.G0
	d = r - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = d + 8
	i = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = t << 3
f:
	if c == 0 {
		b = i
		goto b
	}
	if uint32(c) < 256 {
		b = i
		goto b
	}
	if uint32(c) < 65536 {
		b = 2
		goto b
	}
	if uint32(c) < 16777216 {
		goto g
	}
	j = 4
h:
	b = j
b:
	if 4 <= uint32(b) {
		goto i
	}
	l = b - 1
	*(*uint8)(unsafe.Add(a, uint32(e+l))) = uint8(c)
	if l == 0 {
		goto c
	}
	n = b - 2
	x = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(e+n))) = uint8(x)
	if n == 0 {
		goto c
	}
	o = b - 3
	y = int32(uint32(c) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(y)
	if o == 0 {
		goto c
	}
	z = int32(uint32(c) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b+e-4))) = uint8(z)
c:
	*(*uint8)(unsafe.Add(a, uint32(b+e))) = uint8(b)
	p = 1
	*(*int32)(unsafe.Add(a, uint32(d+12))) = b + p
	q = p
j:
	if q == 0 {
		f = g
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = Fn15090(m, h, d+8, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		f = g
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = Fn15093(m, h, l1, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = base.B2i32(E != 0)
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	m.G0 = d + 16
	return f
e:
	c = 0
	goto f
g:
	j = 3
	goto h
i:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8986865, 54, 8856483)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 57, 202, k, k)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		q = 0
		goto j
	}
a:
	return 0
}
func Fn19220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, u, d, v, c, e, w, f, x, g, y, h, z, i, A, j int32
	var B, k, C, l, D, n, E, o, F, p, G, q, H, r, I, s int32
	var J, K, t, L, N int32
	if l1 == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+75)))
	d = u + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(d)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+74)))
	c = 8
	e = v + int32(uint32(d)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+74)) = uint8(e)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	f = w + int32(uint32(e)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(f)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	g = x + int32(uint32(f)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(g)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+71)))
	h = y + int32(uint32(g)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+71)) = uint8(h)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+70)))
	i = z + int32(uint32(h)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(i)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	j = A + int32(uint32(i)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(j)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	k = B + int32(uint32(j)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(k)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	l = C + int32(uint32(k)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(l)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	n = D + int32(uint32(l)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+66)) = uint8(n)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	o = E + int32(uint32(n)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(o)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	p = F + int32(uint32(o)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(p)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	q = G + int32(uint32(p)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(q)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	r = H + int32(uint32(q)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(r)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	s = I + int32(uint32(r)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(s)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	K = J + int32(uint32(s)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(K)
	t = 0
	L = Fn19233(m, l0, l1, l2, l3, l4, t, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		return 0
	}
	return L
}
func Fn19679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var n, c, o, d, p, e, b, q, r, s, t, u, h, v, w, x int32
	var y, z, A, i, B, C, D, E, j, F, G, H, I, J, K, L int32
	var N, O, k, P, f, g, Q, R, S, T, U, l int32
	_, _ = G, Q
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn17133(m, o, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	if d == e {
		f = e
		g = e
		goto b
	}
	b = Fn14499(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
d:
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8983353, 327, 8866108)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 9, 524295, h, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = b
	g = d
b:
	Q = Fn14297(m, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn14500(m, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = 0
e:
	m.G0 = c + 16
	return l
a:
	return 0
f:
	T = Fn19674(m, l0, 5, 8425754, 9011231, b, l3, l4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = T
	goto e
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = Fn14308(m, d, w, 2048, c+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C == 0 {
		goto i
	}
	G = Fn14297(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = Fn14501(m, b, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J == L {
		goto f
	}
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8983353, 346, 8866108)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 9, 524295, k, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = b
	g = e
	goto b
c:
	r = Fn14501(m, b, 2048)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto g
	}
	goto d
h:
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8983353, 333, 8866108)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 32, 524320, i, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = b
	g = d
	goto b
i:
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8983353, 338, 8866108)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 9, 524556, j, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = b
	g = d
	goto b
}
func Fn19880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, o, p, q, r, f, s, t, u, v, g, w, d, x, y, h int32
	var z, i, A, B, C, j, D, E, F, k, G, b, H, e, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, c, V, l int32
	n = Fn19881(m, l0, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto c
	}
	l = 0
d:
	return l
a:
	return 0
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if d == 0 {
		goto g
	}
	i = Fn15178(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if i <= 0 {
		goto h
	}
	if uint32(l2) < uint32(i) {
		goto i
	}
	b = Fn15082(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if b == 0 {
		goto j
	}
	e = 0
	I = Fn15089(m, b, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		c = e
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = Fn15090(m, b, K, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		c = e
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = Fn15090(m, b, P, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		c = e
		goto b
	}
	T = Fn15092(m, b, l1, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = base.B2i32(T != 0)
b:
	Fn15083(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = c
	goto d
e:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8985639, 148, 8778727)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 130, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
f:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8985639, 153, 8778727)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 57, 131, g, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
g:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8985639, 159, 8778727)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 57, 122, h, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
h:
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8985639, 164, 8778727)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 142, j, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 0
i:
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8985639, 168, 8778727)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 57, 202, k, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return 0
j:
	c = 0
	goto b
}
func Fn20038(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, n, o, g, p, q, r, e, h, s, i, j, t, u, b int32
	var k, c, v, w, x, l, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K int32
	_, _ = E, G
	if l0 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto d
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if q != 0 {
		goto f
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != 0 {
		goto h
	}
	b = g
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if k != 101 {
		goto j
	}
	c = 0
k:
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	if c == 0 {
		goto l
	}
m:
	Fn19992(m, b, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = x
n:
	Fn19996(m, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[137]))
	if A != 0 {
		goto o
	}
p:
	I = *(*int32)(unsafe.Add(a, _consts[138]))
	m.T0[I].(func(*base.Module, int32))(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	Fn19996(m, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return c
c:
	return 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p - 1
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	e = r + 96
q:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if l0 != h {
		e = h + 48
		goto q
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	goto g
h:
	j = 0
	Fn20039(m, i, j, j)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(l0)))
		b = u
		goto i
	}
a:
	return 0
j:
	c = k
	goto k
r:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = -1
	l = b
	goto n
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if v == 0 {
		goto r
	}
	goto m
o:
	B = *(*int32)(unsafe.Add(a, _consts[139]))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 25704416
	F = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = F - C
	G = 25704452
	H = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = H - 1
	goto p
}
func Fn20039(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, d, b, v, h, e, i, w, j, k, x, y, z, A, B, l int32
	var C, D, E, f, c, F, G, H, n, o, g, p, q, I, J, r int32
	var s, t, K, L, N, O, P, Q, R int32
	var S int64
	_ = x
	u = m.G0
	d = u - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	if l1 == 0 {
		goto d
	}
	j = l1
	k = l2
e:
	x = Fn20040(m, l0, j, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if z == 2 {
		goto f
	}
g:
	Fn20034(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.G0 = d + 16
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == 0 {
		goto b
	}
	e = 0
	i = Fn20035(m, h, e, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	j = i
	k = e
	goto e
a:
	return
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn20037(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(l)+220))
	D = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, 1, d+12, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if F == 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b
	H = 100
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = n
	o = n
i:
	g = *(*int32)(unsafe.Add(a, uint32(o)+28))
	p = 8
	q = int32(uint32((g^base.I32_rotr(g, int32(16)))&-16711936)>>(uint(p)%32)) ^ base.I32_rotr(g, p)
	if q != 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+28))
	r = J
k:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int32)(unsafe.Add(a, uint32(c)+72))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	Fn19977(m, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+228))
	S = *(*int64)(unsafe.Add(a, uint32(L)+16))
	if S != 0 {
		goto c
	}
	Fn20041(m, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(O)
	P = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn20033(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	goto g
h:
	G = *(*int32)(unsafe.Add(a, uint32(c)+56))
	o = G
	goto i
j:
	r = q
	goto k
}
func Fn20062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d int64
	var b, k, l, n, o, p, q, r, s, e, t, u, v, w, g, f int32
	var h, x, y, z, A, c, i, B, j, C, D, E, F, G int32
	_, _, _ = u, y, F
	d = base.I64_extend_i32_s(l2)
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch l3 - 1 {
	case 0:
		goto e
	default:
	case 15:
		goto f
	}
	r = Fn19988(m, b, l1, d, l3, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r
b:
	switch e {
	case 0:
		goto g
	default:
	case 18:
		goto h
	}
	Fn20064(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
f:
	n = Fn20063(m, b, l1, d, l4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	q = p | 512
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(q)
	e = n
	goto b
e:
	k = Fn20063(m, b, l1, d, l4)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		e = k
		goto b
	}
a:
	return
g:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if f&2 == 0 {
		goto i
	}
	h = g & 255
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if h == x {
		c = f
		goto c
	}
	y = Fn20065(m, b, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	c = A
c:
	if c&18 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c&1024 != 0 {
		goto j
	}
	j = i
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+120))
	if j <= D {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = Fn19988(m, E, 8766842, -1, 1, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = Fn19988(m, t, 8766842, -1, 1, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
i:
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(g)
	c = f
	goto c
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	j = B + i
	goto k
}
func Fn20071(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) {
	a := m.M
	var n, o, d, e, p, q, r, s, t, b, f, u, g, h, v, w int32
	var x, i, y, z, A, j, k, B, C, D, E, F, G int32
	var c, l int64
	_ = r
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto d
	}
	switch l4 - 1 {
	case 0, 15:
		c = l2
		e = l4
		goto e
	default:
	}
	if l4 == 4 {
		goto f
	}
	d = l4
g:
	c = l2 & -2
	e = d
e:
	if 2147483648 <= uint64(c) {
		goto h
	}
	Fn20062(m, l0, l1, base.I32_wrap_i64(c), e, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if f&25090 != 2 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if u != 1 {
		goto a
	}
	if f&4096 != 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if B <= k {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(C+k))) = uint8(D)
c:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	F = E | 512
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(F)
a:
	G = m.G0
	m.G0 = G + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d = 2
	goto g
h:
	if uint32(l3-1) <= 4294967293 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = Fn19988(m, q, 8766842, -1, 1, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
j:
	m.T0[l3].(func(*base.Module, int32))(m, l1)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto k
	}
b:
	return
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if g == 14052 {
		goto l
	}
	j = g
m:
	if j == 14053 {
		goto c
	}
	goto a
l:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h != 0 {
		goto n
	}
	l = 0
o:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint64(base.I64_extend_i32_s(i+1)) <= uint64(l) {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+36))
	j = A
	goto m
n:
	v = *(*int32)(unsafe.Add(a, _consts[139]))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	l = base.I64_extend_i32_s(w)
	goto o
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(y+i))) = uint8(z)
	goto c
}
func Fn20136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, c, k, r, b, l, d, n, o, s, t, u, e, v, w, x int32
	var y, z, f, A, h, B, i, C, g, p, D, E, F, j int32
	var G int64
	_ = x
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = 1
	if l2|l3 < 0 {
		f = l
		goto b
	}
	G = int64(*(*int32)(unsafe.Add(a, uint32(l0))))
	if G < base.I64_extend_i32_u(l3)+base.I64_extend_i32_u(l2) {
		f = l
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto g
	}
h:
	f = 4
b:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	Fn19992(m, b, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = f
c:
	if g == 0 {
		goto i
	}
d:
	E = Fn19983(m, b, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = E
e:
	m.G0 = c + 16
	return j
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 106384
	*(*int32)(unsafe.Add(a, uint32(c))) = 8796958
	k = 21
	Fn19918(m, k, 9006668, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		j = k
		goto e
	}
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	if e == 0 {
		goto k
	}
	i = e
l:
	Fn19992(m, b, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = i
	goto c
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	s = *(*int32)(unsafe.Add(a, uint32(o)+4))
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = m.T0[l4].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, u+l3, l2, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e != 4 {
		goto j
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+151)))
	if w != 0 {
		goto m
	}
n:
	Fn19921(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto h
m:
	x = Fn19982(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = -1
	g = h
	goto c
k:
	h = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if B == h {
		goto o
	}
	i = h
	goto l
i:
	p = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if D == p {
		j = p
		goto e
	}
	goto d
	goto d
}
func Fn20427(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, i, j, k, l, n, o, p, q, r, s int32
	var c, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O int32
	_, _, _, _, _, _, _ = g, n, p, x, z, H, J
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = Fn19978(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	D = *(*int32)(unsafe.Add(a, _consts[137]))
	if D != 0 {
		goto g
	}
h:
	L = *(*int32)(unsafe.Add(a, _consts[138]))
	m.T0[L].(func(*base.Module, int32))(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = m.G0
	m.G0 = O + 32
	return 0
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	i = *(*int32)(unsafe.Add(a, _consts[137]))
	if i != 0 {
		goto i
	}
j:
	r = *(*int32)(unsafe.Add(a, _consts[138]))
	m.T0[r].(func(*base.Module, int32))(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
i:
	j = *(*int32)(unsafe.Add(a, _consts[139]))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 25704416
	o = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = o - k
	p = 25704452
	q = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = q - 1
	goto j
e:
	t = *(*int32)(unsafe.Add(a, _consts[137]))
	if t != 0 {
		goto k
	}
l:
	B = *(*int32)(unsafe.Add(a, _consts[138]))
	m.T0[B].(func(*base.Module, int32))(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto f
k:
	u = *(*int32)(unsafe.Add(a, _consts[139]))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 25704416
	y = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = y - v
	z = 25704452
	A = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = A - 1
	goto l
g:
	E = *(*int32)(unsafe.Add(a, _consts[139]))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 25704416
	I = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = I - F
	J = 25704452
	K = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = K - 1
	goto h
}
func Fn20433(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, B, h, n, C, b, i, c, d, o, p, q, D, E, e, f int32
	var r, s, F, t, G, H, j, u, v, w, k, x, y, z, I, l int32
	var A int32
	g = 0
	B = m.G0
	h = B - 16
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = -1
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g < n {
		C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		b = C
		i = g
		c = g
		d = g
		for {
			o = *(*int32)(unsafe.Add(a, uint32(b)))
			if o < 8 {
				e = c
				f = d
			} else {
				p = o - 8
				q = int32(1) << (uint(p) % 32)
				D = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
				if D == 0 {
					e = c
					f = int32(int64(q) | int64(d))
				} else {
					E = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
					if E != 2 {
						e = c
						f = d
					} else {
						*(*int32)(unsafe.Add(a, uint32(h+8+p<<2))) = i
						e = int32(int64(q) | int64(c))
						f = d
					}
				}
			}
			r = i + 1
			if n != r {
				b = b + 12
				i = r
				c = e
				d = f
				continue
			}
			break
			break
		}
		s = base.B2i32(f&(e^-1) == 0)
	} else {
		s = 1
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F <= 0 {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		G = *(*int32)(unsafe.Add(a, uint32(t)))
		if 0 <= G {
		} else {
			H = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
			if H != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 1
			}
		}
	}
	if s != 0 {
		j = 0
		u = *(*int32)(unsafe.Add(a, uint32(h)+8))
		if u < j {
			l = j
		} else {
			*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 4607182418800017408
			v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
			w = v + u<<3
			k = 1
			*(*uint8)(unsafe.Add(a, uint32(w)+4)) = uint8(k)
			*(*int32)(unsafe.Add(a, uint32(w))) = k
			x = *(*int32)(unsafe.Add(a, uint32(h)+12))
			if x < 0 {
				l = k
			} else {
				y = 3
				z = v + x<<(uint(y)%32)
				I = 1
				*(*uint8)(unsafe.Add(a, uint32(z)+4)) = uint8(I)
				*(*int32)(unsafe.Add(a, uint32(z))) = 2
				l = y
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l
		A = j
	} else {
		A = 19
	}
	return A
}
func Fn20518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, v, i, b, w, j, x, c, k, y, z, l, n, e, A, o int32
	var f, g, h, p, q, B, r, s, t, C int32
	var d int64
	u = l1
	if l2 != 0 {
		goto b
	}
	i = 0
c:
	b = Fn19943(m, l0, base.I64_extend_i32_u(i+52))
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	if b != 0 {
		goto e
	}
f:
	return b
b:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = v + 1
	goto c
d:
	return 0
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	x = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(x)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(u)
	if i == j {
		goto a
	}
	c = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if k != 0 {
		goto g
	}
	l = j
h:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l+c))) = uint8(n)
	if l3 == n {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	A = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[142]))))
	if 0 <= A {
		goto a
	}
	if e == 34 {
		goto i
	}
	o = 67108864
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if e == 91 {
		goto k
	}
	f = e
l:
	g = 1
	h = c
m:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g+c))))
	if f == p {
		goto n
	}
	r = p
	s = g
o:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(r)
	t = 1
	g = s + t
	h = h + t
	goto m
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	goto f
g:
	if k != 0 {
		goto p
	}
q:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	l = z
	goto h
p:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	base.MemoryCopy(m, c, y, k)
	goto q
i:
	o = 67108992
	goto j
k:
	f = 93
	goto l
r:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(C)
	goto a
n:
	q = g + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c+q))))
	if B != f {
		goto r
	}
	r = f
	s = q
	goto o
}
func Fn20683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, e, f, q, g, r, j, k, s, t, u, v, c, h int32
	var w, x, y, z, A, B, l, C, D, E, i, F, n, G, H, I int32
	var d int32
	_, _ = u, G
	o = m.G0
	b = o - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = p + l2*12
	f = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if q != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if g == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r < f {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(g+f<<4-8)))
	if j == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+84)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	u = Fn20154(m, k, j, s, t, b+12)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if w != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	l = A + B*20
	*(*int32)(unsafe.Add(a, uint32(l-4))) = c
	C = 245
	*(*uint8)(unsafe.Add(a, uint32(l-19))) = uint8(C)
a:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if D != 69 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if E == 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if F <= i {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = i + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	d = I + i*20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = 89
c:
	m.G0 = b + 16
	return
b:
	return
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+528))
	if x == 0 {
		goto f
	}
	Fn20290(m, h, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
f:
	Fn20047(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
e:
	n = 0
	G = Fn20127(m, l0, 89, l3, n, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn21050(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, k, f, g, h, l, n, o, i, p, q, r, j, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var e int32
	var J, K int64
	_, _ = D, F
	d = m.G0
	b = d + -64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d+-12))) = g
	*(*int32)(unsafe.Add(a, uint32(d+-16))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	h = Fn21051(m, k, 0, 9157899, d+-32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if h != 0 {
		e = h
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if n != 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if q == 0 {
		goto e
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn21047(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn21048(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn21049(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[137]))
	if z != 0 {
		goto g
	}
h:
	H = *(*int32)(unsafe.Add(a, _consts[138]))
	m.T0[H].(func(*base.Module, int32))(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = 0
b:
	m.G0 = b - -64
	return e
a:
	return 0
c:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	i = Fn21051(m, o, 0, 9158003, d+-48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if i != 0 {
		e = i
		goto b
	}
	goto d
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	j = Fn21051(m, r, 0, 9157708, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if j != 0 {
		e = j
		goto b
	}
	goto f
g:
	A = *(*int32)(unsafe.Add(a, _consts[139]))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 25704416
	E = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = E - B
	F = 25704452
	G = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = G - 1
	goto h
}
func Fn21087(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, an, ao, ap, C, i, aq, q, D, h, ar, E, as, d, e, r int32
	var F, G, H, s, I, j, J, l, K, t, L, N, u, n, O, P int32
	var Q, R, S, T, at, U, c, au, v, b, w, av, f, x, V, W int32
	var X, y, Y, k, Z, o, aa, z, ab, ac, A, p, ad, ae, af, ag int32
	var ah, ai, aw, aj, g, ak, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, al, am, aJ int32
	_, _ = aC, aE
	B = 0
	an = m.G0
	m.G0 = an - 32
	ao = m.G0
	if ao < B {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ap == 0 {
		goto f
	}
	am = B
g:
	aJ = m.G0
	m.G0 = aJ + 32
	return am
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	q = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	D = q << 3
	if D != 0 {
		goto h
	}
i:
	h = Fn21160(m, i, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if E == 0 {
		goto j
	}
	if h == 0 {
		al = E
		goto k
	}
c:
	ay = *(*int32)(unsafe.Add(a, _consts[137]))
	if ay != 0 {
		goto l
	}
m:
	aG = *(*int32)(unsafe.Add(a, _consts[138]))
	m.T0[aG].(func(*base.Module, int32))(m, h)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)+44))
	al = aI
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 0
	am = al
	goto g
h:
	base.MemoryFill(m, C, int32(0), D)
	goto i
d:
	return 0
j:
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if as == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = l0 + 16
	r = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if 0 <= r {
		goto n
	}
	F = 255
	G = r & F
	H = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	s = H & F
	if 0 <= H {
		goto o
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	j = (I&127 | G<<14) & 2080895
	if 0 <= I {
		goto p
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	l = (s<<14 | J&127) & 2080895
	if 0 <= J {
		goto q
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	t = K | j<<14
	L = base.I32_extend8_s(K)
	if 0 <= L {
		goto r
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	u = N&255 | l<<14
	n = l | j<<7
	if 0 <= N {
		goto s
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	P = O&255 | t<<14
	if 0 <= O {
		goto t
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	S = R&255 | u<<14
	T = P & 2080895
	if 0 <= R {
		goto u
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	U = 15
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(S<<8&532709120|(at|T<<(uint(U)%32))) | base.I64_extend_i32_u(int32(uint32(L)>>3)&U|n<<4)<<32
	c = 9
a:
	au = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if au <= c {
		goto c
	}
	if q <= 0 {
		goto c
	}
	v = c
	b = C
	w = 1
v:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	f = av + v
	x = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 <= x {
		goto w
	}
	V = 255
	W = x & V
	X = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	y = X & V
	if 0 <= X {
		goto x
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	k = (Y&127 | W<<14) & 2080895
	if 0 <= Y {
		goto y
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	o = (y<<14 | Z&127) & 2080895
	if 0 <= Z {
		goto z
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	z = aa | k<<14
	ab = base.I32_extend8_s(aa)
	if 0 <= ab {
		goto A
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(f)+5)))
	A = ac&255 | o<<14
	p = o | k<<7
	if 0 <= ac {
		goto B
	}
	ad = int32(*(*int8)(unsafe.Add(a, uint32(f)+6)))
	ae = ad&255 | z<<14
	if 0 <= ad {
		goto C
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(f)+7)))
	ah = ag&255 | A<<14
	ai = ae & 2080895
	if 0 <= ag {
		goto D
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	aj = 15
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(ah<<8&532709120|(aw|ai<<(uint(aj)%32))) | base.I64_extend_i32_u(int32(uint32(ab)>>3)&aj|p<<4)<<32
	g = 9
b:
	ak = g + v
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ax <= ak {
		goto c
	}
	if w < q {
		v = ak
		b = b + 8
		w = w + 1
		goto v
	}
	goto c
n:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(r) & 255
	c = 1
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(G<<7&16256 | s)
	c = 2
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(j | s<<7&16256)
	c = 3
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(l | j<<7)
	c = 4
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(t|l<<7) | base.I64_extend_i32_u(int32(uint32(j)>>18))<<32
	c = 5
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(u|t<<7&266354560) | base.I64_extend_i32_u(int32(uint32(n)>>18))<<32
	c = 6
	goto a
t:
	Q = 7
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(P&-266354561|u<<(uint(Q)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(n)>>11))<<32
	c = Q
	goto a
u:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(S&-266354561|T<<7) | base.I64_extend_i32_u(int32(uint32(n)>>4))<<32
	c = 8
	goto a
w:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(x) & 255
	g = 1
	goto b
x:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(W<<7&16256 | y)
	g = 2
	goto b
y:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(k | y<<7&16256)
	g = 3
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(o | k<<7)
	g = 4
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(z|o<<7) | base.I64_extend_i32_u(int32(uint32(k)>>18))<<32
	g = 5
	goto b
B:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(A|z<<7&266354560) | base.I64_extend_i32_u(int32(uint32(p)>>18))<<32
	g = 6
	goto b
C:
	af = 7
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(ae&-266354561|A<<(uint(af)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(p)>>11))<<32
	g = af
	goto b
D:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(ah&-266354561|ai<<7) | base.I64_extend_i32_u(int32(uint32(p)>>4))<<32
	g = 8
	goto b
l:
	az = *(*int32)(unsafe.Add(a, _consts[139]))
	aA = m.T0[az].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto d
	}
	aC = 25704416
	aD = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = aD - aA
	aE = 25704452
	aF = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = aF - 1
	goto m
}
func Fn21112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, b, p, q, c, r, e, s, h, t, i, j, u, d, v, w int32
	var k, f, g, l, x, y, n, z int32
	_ = x
	o = m.G0
	b = o - 32
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+160)) = l4
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = Fn21079(m, q, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	e = c & 255
	s = *(*int32)(unsafe.Add(a, uint32(l4)))
	if s != 0 {
		goto c
	}
	if c == 0 {
		goto c
	}
	if e == 11 {
		goto f
	}
	switch c - 100 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	if c == 516 {
		d = 9088135
		goto a
	}
	j = 8590136
	if 28 < uint32(e) {
		d = j
		goto a
	}
	if int32(1)<<(uint(e)%32)&21037060 != 0 {
		d = j
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[143])))
	d = u
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	v = Fn19948(m, 8571395, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = v
	f = c
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if l != 0 {
		goto i
	}
e:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = n
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(z)+160)) = n
	m.G0 = b + 32
	return f
b:
	return 0
c:
	if e != 11 {
		goto j
	}
	k = 0
k:
	f = k
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	h = Fn19948(m, 8562390, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = h
	if h != 0 {
		goto l
	}
	i = 7
m:
	f = i
	goto d
l:
	i = 0
	goto m
h:
	d = 8839872
	goto a
g:
	d = 8839561
	goto a
j:
	k = c
	goto k
i:
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = 0
	x = Fn20134(m, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn21159(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var u, R, S, d, v, T, U, e, w, V int64
	var ax, x, W, ay, az, aA, b, X, aB, aC, aD, j, k, y, o, aE int32
	var z, A, aF, aG, Y, Z, h, B, p, aa, aH, ab, ac, aI, aJ, aK int32
	var ad, q, ae, af, C, D, ag, aL, E, ah, F, f, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, ai, G, aU, aj, ak, aV, c, al, aW, aX, aY, l int32
	var n, H, r, aZ, I, J, a0, a1, am, an, i, K, s, ao, a2, ap int32
	var aq, a3, a4, a5, ar, t, as, at, L, N, au, a6, O, av, P, g int32
	var a7, a8, a9, ba, bb, bc, bd, be, aw, Q, bf int32
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	if u <= l2 {
		goto c
	}
d:
	return
c:
	R = 9223372032559808512
	S = l2 & R
	if S == u&R {
		goto e
	}
	x = 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W + x
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(W+ay))) = uint8(x)
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = az + aA
	d = l2 >> 32
	if uint64(d) <= 127 {
		goto f
	}
	if uint64(d) <= 16383 {
		goto g
	}
	if uint64(d) <= 72057594037927935 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(d)
	F = base.I32_wrap_i64(d)
	f = 128
	aM = int32(uint32(F)>>8) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(aM)
	aN = int32(uint32(F)>>15) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(aN)
	aO = int32(uint32(F)>>22) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(aO)
	aP = base.I32_wrap_i64(int64(uint64(d)>>29)) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(aP)
	aQ = base.I32_wrap_i64(int64(uint64(d)>>36)) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(aQ)
	aR = base.I32_wrap_i64(int64(uint64(d)>>43)) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aR)
	aS = base.I32_wrap_i64(int64(uint64(d)>>50)) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aS)
	aT = base.I32_wrap_i64(int64(uint64(d)>>57)) | f
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aT)
	ai = 9
i:
	G = ai
a:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = aU + G
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aj
	ak = aj
	U = S
j:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = aV + ak
	e = l2 - U + 2
	if uint64(e) <= 127 {
		goto k
	}
	if uint64(e) <= 16383 {
		goto l
	}
	if uint64(e) <= 72057594037927935 {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(e)
	P = base.I32_wrap_i64(e)
	g = 128
	a7 = int32(uint32(P)>>8) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(a7)
	a8 = int32(uint32(P)>>15) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(a8)
	a9 = int32(uint32(P)>>22) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(a9)
	ba = base.I32_wrap_i64(int64(uint64(e)>>29)) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(ba)
	bb = base.I32_wrap_i64(int64(uint64(e)>>36)) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(bb)
	bc = base.I32_wrap_i64(int64(uint64(e)>>43)) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(bc)
	bd = base.I32_wrap_i64(int64(uint64(e)>>50)) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bd)
	be = base.I32_wrap_i64(int64(uint64(e)>>57)) | g
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(be)
	aw = 9
n:
	Q = aw
b:
	*(*int64)(unsafe.Add(a, uint32(l1))) = l2
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bf + Q
	goto d
e:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = ax
	U = u
	goto j
f:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(d)
	G = x
	goto a
g:
	X = base.I32_wrap_i64(d)
	aB = X & 127
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aB)
	aC = int32(uint32(X)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aC)
	G = 2
	goto a
h:
	aD = m.G0
	j = aD - 16
	v = d
	k = 1
	y = j + 3
	o = 0
o:
	aE = base.I32_wrap_i64(v) | 128
	*(*uint8)(unsafe.Add(a, uint32(o+(j+6)))) = uint8(aE)
	z = 1
	A = o + z
	T = int64(uint64(v) >> 7)
	if T != 0 {
		v = T
		k = k + z
		y = y + z
		o = A
		goto o
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	aG = aF & 127
	*(*uint8)(unsafe.Add(a, uint32(j)+6)) = uint8(aG)
	Y = k & 3
	Z = 0
	if 4 <= uint32(k) {
		goto p
	}
	ae = o
	af = Z
q:
	C = b + af
	D = j + 6 + ae
	ag = Y
r:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aL)
	E = 1
	ah = ag - E
	if ah != 0 {
		C = C + E
		D = D - E
		ag = ah
		goto r
	}
s:
	ai = A
	goto i
p:
	h = y
	B = Z
t:
	p = b + B
	aa = 3
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h+aa))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aH)
	ab = 1
	ac = 2
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(h+ac))))
	*(*uint8)(unsafe.Add(a, uint32(p+ab))) = uint8(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(h+ab))))
	*(*uint8)(unsafe.Add(a, uint32(p+ac))) = uint8(aJ)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(p+aa))) = uint8(aK)
	ad = 4
	q = B + ad
	if k&-4 != q {
		h = h - ad
		B = q
		goto t
	}
	if Y == 0 {
		goto s
	}
	ae = q ^ -1 + A
	af = q
	goto q
k:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e)
	Q = 1
	goto b
l:
	al = base.I32_wrap_i64(e)
	aW = al & 127
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(aW)
	aX = int32(uint32(al)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aX)
	Q = 2
	goto b
m:
	aY = m.G0
	l = aY - 16
	w = e
	n = 1
	H = l + 3
	r = 0
u:
	aZ = base.I32_wrap_i64(w) | 128
	*(*uint8)(unsafe.Add(a, uint32(r+(l+6)))) = uint8(aZ)
	I = 1
	J = r + I
	V = int64(uint64(w) >> 7)
	if V != 0 {
		w = V
		n = n + I
		H = H + I
		r = J
		goto u
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	a1 = a0 & 127
	*(*uint8)(unsafe.Add(a, uint32(l)+6)) = uint8(a1)
	am = n & 3
	an = 0
	if 4 <= uint32(n) {
		goto v
	}
	as = r
	at = an
w:
	L = c + at
	N = l + 6 + as
	au = am
x:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(a6)
	O = 1
	av = au - O
	if av != 0 {
		L = L + O
		N = N - O
		au = av
		goto x
	}
y:
	aw = J
	goto n
v:
	i = H
	K = an
z:
	s = c + K
	ao = 3
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(i+ao))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(a2)
	ap = 1
	aq = 2
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i+aq))))
	*(*uint8)(unsafe.Add(a, uint32(s+ap))) = uint8(a3)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(i+ap))))
	*(*uint8)(unsafe.Add(a, uint32(s+aq))) = uint8(a4)
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(s+ao))) = uint8(a5)
	ar = 4
	t = K + ar
	if n&-4 != t {
		i = i - ar
		K = t
		goto z
	}
	if am == 0 {
		goto y
	}
	as = t ^ -1 + J
	at = t
	goto w
}
func Fn21409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, q, f, h, g, l, c, r, s, n, t, u, v, w, d, x int32
	var y, o, z, A, B, e, C, D, p, E, F, G, i, j, H, I int32
	var b int32
	k = 0
	q = m.G0
	f = q - 16
	m.G0 = f
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(h)+80))
	if g == -1 {
		b = k
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h)+237)))
	if l&2 != 0 {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if w&1 == 0 {
		goto f
	}
	if l&16 != 0 {
		b = k
		goto a
	}
	e = Fn21865(m, l1, l2, g, 1, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if l1 == 0 {
		b = e
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if D&8 == 0 {
		b = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if p != 0 {
		goto g
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if G <= 0 {
		b = e
		goto a
	}
	i = e
	j = 8952996
d:
	H = *(*int32)(unsafe.Add(a, uint32(h)+80))
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	Fn21519(m, l1, l0, j, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	b = i
a:
	m.G0 = f + 16
	return b
e:
	c = Fn21865(m, l1, l2, g, 1, 2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if l1 == 0 {
		b = c
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if s&8 == 0 {
		b = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if n != 0 {
		goto h
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v <= 0 {
		b = c
		goto a
	}
	i = c
	j = 8952956
	goto d
b:
	return 0
h:
	t = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if t <= 0 {
		b = c
		goto a
	}
	goto i
f:
	d = Fn21865(m, l1, l2, g, 2, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if l1 == 0 {
		b = d
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if y&8 == 0 {
		b = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if o != 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B <= 0 {
		b = d
		goto a
	}
	i = d
	j = 8952885
	goto d
j:
	z = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if z <= 0 {
		b = d
		goto a
	}
	goto k
g:
	E = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if E <= 0 {
		b = e
		goto a
	}
	goto c
	goto c
}
func Fn21830(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, h, i, j, d, k, e, l, g, n, f, a int32
	b = 0
	h = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+4)))
	i = int32(*(*uint8)(unsafe.Add(c, uint32(h)+uint32(_consts[144]))))
	if i != 115 {
		a = b
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	d = int32(*(*uint8)(unsafe.Add(c, uint32(j)+uint32(_consts[144]))))
	k = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	e = int32(*(*uint8)(unsafe.Add(c, uint32(k)+uint32(_consts[144]))))
	l = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	g = int32(*(*uint8)(unsafe.Add(c, uint32(l)+uint32(_consts[144]))))
	n = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+3)))
	f = int32(*(*uint8)(unsafe.Add(c, uint32(n)+uint32(_consts[144]))))
	if f == 112 {
		goto b
	}
	switch g - 109 {
	case 0:
		goto c
	default:
		a = b
	case 3:
		goto d
	case 6:
		goto e
	}
a:
	return a
b:
	switch g - 104 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		a = b
		goto a
	case 4:
		goto h
	case 11:
	}
	if e != 109 {
		a = b
		goto a
	}
	if d != 116 {
		a = b
		goto a
	}
	return 23807264
g:
	if e != 109 {
		a = b
		goto a
	}
	if d != 97 {
		a = b
		goto a
	}
	return 23806848
h:
	if e != 100 {
		a = b
		goto a
	}
	if d != 97 {
		a = b
		goto a
	}
	return 23806912
f:
	if e != 116 {
		a = b
		goto a
	}
	if d != 116 {
		a = b
		goto a
	}
	return 23806784
e:
	if e != 111 {
		a = b
		goto a
	}
	if d != 99 {
		a = b
		goto a
	}
	if f != 107 {
		a = b
		goto a
	}
	a = 23807296
	goto a
c:
	if e != 113 {
		a = b
		goto a
	}
	if d != 116 {
		a = b
		goto a
	}
	if f != 116 {
		a = b
		goto a
	}
	return 23806976
d:
	if e != 111 {
		a = b
		goto a
	}
	if d != 112 {
		a = b
		goto a
	}
	if f != 51 {
		a = b
		goto a
	}
	return 23807040
}
func Fn22246(m *base.Module, l0 int32) {
	a := m.M
	var j, y, b, k, l, z, A, d, c, n, o, p, q, e, B, r int32
	var s, f, t, C, D, u, v, g, w, x, E, h, F, i int32
	var G int64
	j = 0
	y = m.G0
	b = y - 864
	m.G0 = b
	if l0 != 0 {
		goto d
	}
e:
	m.G0 = b + 864
	return
d:
	k = 856
	base.MemoryCopy(m, b+8, l0, k)
	base.MemoryFill(m, l0, int32(0), k)
	l = *(*int32)(unsafe.Add(a, uint32(b)+768))
	if l != 0 {
		goto f
	}
	Fn28045(m, l0)
	a = m.M
g:
	A = m.G0
	d = A - 192
	m.G0 = d
	c = b + 8
	n = b + 176
	o = -1
	p = j
	q = j
h:
	if o != 1 {
		goto i
	}
	f = p
	t = q
j:
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+180))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 14868
	*(*int32)(unsafe.Add(a, uint32(n))) = d + 16
	Fn22247(m, c, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto k
	}
a:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = i
l:
	m.G0 = d + 192
	goto e
f:
	m.T0[l].(func(*base.Module, int32, int32))(m, b+8, l0)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto g
	}
b:
	return
i:
	if c == 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if e == 0 {
		goto a
	}
	if c == e {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if B == 0 {
		goto a
	}
	r = d + 16
	s = d + 12
	if s != 0 {
		*(*int32)(unsafe.Add(a, uint32(r)+4)) = 1
		*(*int32)(unsafe.Add(a, uint32(r))) = s
		f = e
		t = 0
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	D = int32(m.ExcTag)
	G = int64(m.ExcVals[0])
	m.ExcPending = 0
	if D != 0 {
		m.ExcPending = 1
		goto b
	}
	u = int32(G)
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(u+4)))
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	w = d + 12
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if x == 0 {
		goto c
	}
	if w == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if E == w {
		goto m
	}
	h = 0
n:
	if h == 0 {
		goto o
	}
	o = h
	p = f
	q = v
	goto h
c:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	h = x
	goto n
o:
	Fn12165(m, g, v)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, i, c, j, k, l, f, n, o, g, p, q, r, s, t, h int32
	var u, d, e, v, w, x, y, z int32
	b = l3
	i = m.G0
	c = i - 768
	m.G0 = c
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if j == 3 {
		goto e
	}
	if 256 < uint32(b) {
		goto f
	}
g:
	if b != 0 {
		goto h
	}
	f = 1
i:
	if f != 0 {
		goto j
	}
k:
	Fn22232(m, l0, 8787314)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 768
	return
f:
	Fn22234(m, l0, 8737555)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
e:
	if 0 <= b {
		goto l
	}
m:
	Fn22232(m, l0, 8737555)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if b <= int32(1)<<(uint(k)%32) {
		goto g
	}
	goto m
a:
	return
c:
	Fn22217(m, l0, l1, 4096, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	Fn22247(m, l0, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn22248(m, l0, 768)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+420)) = s
	h = Fn22248(m, l0, 768)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(l1)+20)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+424)) = uint16(b)
	if b == 0 {
		goto d
	}
	d = b * 3
	e = 0
	v = base.B2i32(d == e)
	if v == e {
		goto n
	}
o:
	if d == e {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	base.MemoryCopy(m, w, c, d)
d:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = x | 4096
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y | 8
	goto b
p:
	g = b * 3
	if g == 0 {
		goto c
	}
	base.MemoryCopy(m, c, l2, g)
	goto c
h:
	f = l2
	goto i
j:
	if b != 0 {
		goto p
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+744)))
	if n&1 != 0 {
		goto c
	}
	goto k
n:
	base.MemoryCopy(m, h, c, d)
	goto o
}
func Fn22346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, h, i, j, k, y, n, z, o, A, p, q, r, c, b, s int32
	var B, t, e, C, u, v, D, E, F, G, w, l, f, g, H, I int32
	var J, x int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto a
	}
	h = l1
	i = l3
	j = l4
b:
	k = i << 2
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = *(*int32)(unsafe.Add(a, uint32(k+y)))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = *(*int32)(unsafe.Add(a, uint32(z+k)))
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(A+k)))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	r = 0
	if d != 1 {
		goto c
	}
	f = r
	g = q
d:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(f+p))) = uint8(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f+o))) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(f+n))) = uint8(J)
e:
	x = 1
	if 2 <= j {
		h = h + 4
		i = i + x
		j = j - x
		goto b
	}
a:
	return
c:
	c = r
	b = q
f:
	s = c + p
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(B)
	t = c + o
	e = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b+e))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(C)
	u = c + n
	v = 2
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b+v))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	*(*uint8)(unsafe.Add(a, uint32(s+e))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	*(*uint8)(unsafe.Add(a, uint32(t+e))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	*(*uint8)(unsafe.Add(a, uint32(u+e))) = uint8(G)
	w = b + 6
	l = c + v
	if d&-2 != l {
		c = l
		b = w
		goto f
	}
	if d&1 == 0 {
		goto e
	}
	f = l
	g = w
	goto d
}
func Fn22347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, h, i, j, k, y, n, z, o, A, p, q, r, c, b, s int32
	var B, t, e, C, u, v, D, E, F, G, w, l, f, g, H, I int32
	var J, x int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto a
	}
	h = l1
	i = l3
	j = l4
b:
	k = i << 2
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = *(*int32)(unsafe.Add(a, uint32(k+y)))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = *(*int32)(unsafe.Add(a, uint32(z+k)))
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(A+k)))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	r = 0
	if d != 1 {
		goto c
	}
	f = r
	g = q
d:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(f+p))) = uint8(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f+o))) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(f+n))) = uint8(J)
e:
	x = 1
	if 2 <= j {
		h = h + 4
		i = i + x
		j = j - x
		goto b
	}
a:
	return
c:
	c = r
	b = q
f:
	s = c + p
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(B)
	t = c + o
	e = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b+e))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(C)
	u = c + n
	v = 2
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b+v))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	*(*uint8)(unsafe.Add(a, uint32(s+e))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	*(*uint8)(unsafe.Add(a, uint32(t+e))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	*(*uint8)(unsafe.Add(a, uint32(u+e))) = uint8(G)
	w = b + 8
	l = c + v
	if d&-2 != l {
		c = l
		b = w
		goto f
	}
	if d&1 == 0 {
		goto e
	}
	f = l
	g = w
	goto d
}
func Fn22348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, h, i, j, k, y, n, z, o, A, p, q, r, c, b, s int32
	var t, B, u, e, C, v, D, E, F, G, w, l, f, g, H, I int32
	var J, x int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto a
	}
	h = l1
	i = l3
	j = l4
b:
	k = i << 2
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = *(*int32)(unsafe.Add(a, uint32(k+y)))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = *(*int32)(unsafe.Add(a, uint32(z+k)))
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(A+k)))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	r = 0
	if d != 1 {
		goto c
	}
	f = r
	g = q
d:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(f+p))) = uint8(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f+o))) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(f+n))) = uint8(J)
e:
	x = 1
	if 2 <= j {
		h = h + 4
		i = i + x
		j = j - x
		goto b
	}
a:
	return
c:
	c = r
	b = q
f:
	s = c + p
	t = 2
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b+t))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(B)
	u = c + o
	e = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b+e))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(C)
	v = c + n
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	*(*uint8)(unsafe.Add(a, uint32(s+e))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	*(*uint8)(unsafe.Add(a, uint32(u+e))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	*(*uint8)(unsafe.Add(a, uint32(v+e))) = uint8(G)
	w = b + 6
	l = c + t
	if d&-2 != l {
		c = l
		b = w
		goto f
	}
	if d&1 == 0 {
		goto e
	}
	f = l
	g = w
	goto d
}
func Fn22349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, h, i, j, k, y, n, z, o, A, p, q, r, c, b, s int32
	var t, B, u, e, C, v, D, E, F, G, w, l, f, g, H, I int32
	var J, x int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto a
	}
	h = l1
	i = l3
	j = l4
b:
	k = i << 2
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = *(*int32)(unsafe.Add(a, uint32(k+y)))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = *(*int32)(unsafe.Add(a, uint32(z+k)))
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(A+k)))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	r = 0
	if d != 1 {
		goto c
	}
	f = r
	g = q
d:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(f+p))) = uint8(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f+o))) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(f+n))) = uint8(J)
e:
	x = 1
	if 2 <= j {
		h = h + 4
		i = i + x
		j = j - x
		goto b
	}
a:
	return
c:
	c = r
	b = q
f:
	s = c + p
	t = 2
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b+t))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(B)
	u = c + o
	e = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b+e))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(C)
	v = c + n
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	*(*uint8)(unsafe.Add(a, uint32(s+e))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	*(*uint8)(unsafe.Add(a, uint32(u+e))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	*(*uint8)(unsafe.Add(a, uint32(v+e))) = uint8(G)
	w = b + 8
	l = c + t
	if d&-2 != l {
		c = l
		b = w
		goto f
	}
	if d&1 == 0 {
		goto e
	}
	f = l
	g = w
	goto d
}
func Fn22350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, h, i, j, k, y, n, z, o, A, p, q, r, c, b, s int32
	var B, t, u, C, v, e, D, E, F, G, w, l, f, g, H, I int32
	var J, x int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto a
	}
	h = l1
	i = l3
	j = l4
b:
	k = i << 2
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = *(*int32)(unsafe.Add(a, uint32(k+y)))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = *(*int32)(unsafe.Add(a, uint32(z+k)))
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(A+k)))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	r = 0
	if d != 1 {
		goto c
	}
	f = r
	g = q
d:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	*(*uint8)(unsafe.Add(a, uint32(f+p))) = uint8(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(f+o))) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f+n))) = uint8(J)
e:
	x = 1
	if 2 <= j {
		h = h + 4
		i = i + x
		j = j - x
		goto b
	}
a:
	return
c:
	c = r
	b = q
f:
	s = c + p
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(B)
	t = c + o
	u = 2
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b+u))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(C)
	v = c + n
	e = 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b+e))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	*(*uint8)(unsafe.Add(a, uint32(s+e))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	*(*uint8)(unsafe.Add(a, uint32(t+e))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	*(*uint8)(unsafe.Add(a, uint32(v+e))) = uint8(G)
	w = b + 8
	l = c + u
	if d&-2 != l {
		c = l
		b = w
		goto f
	}
	if d&1 == 0 {
		goto e
	}
	f = l
	g = w
	goto d
}
func Fn22351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, h, i, j, k, y, n, z, o, A, p, q, r, c, b, s int32
	var e, B, t, u, C, v, D, E, F, G, w, l, f, g, H, I int32
	var J, x int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto a
	}
	h = l1
	i = l3
	j = l4
b:
	k = i << 2
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = *(*int32)(unsafe.Add(a, uint32(k+y)))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = *(*int32)(unsafe.Add(a, uint32(z+k)))
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(A+k)))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	r = 0
	if d != 1 {
		goto c
	}
	f = r
	g = q
d:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f+p))) = uint8(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(f+o))) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	*(*uint8)(unsafe.Add(a, uint32(f+n))) = uint8(J)
e:
	x = 1
	if 2 <= j {
		h = h + 4
		i = i + x
		j = j - x
		goto b
	}
a:
	return
c:
	c = r
	b = q
f:
	s = c + p
	e = 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b+e))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(B)
	t = c + o
	u = 2
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b+u))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(C)
	v = c + n
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	*(*uint8)(unsafe.Add(a, uint32(s+e))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	*(*uint8)(unsafe.Add(a, uint32(t+e))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	*(*uint8)(unsafe.Add(a, uint32(v+e))) = uint8(G)
	w = b + 8
	l = c + u
	if d&-2 != l {
		c = l
		b = w
		goto f
	}
	if d&1 == 0 {
		goto e
	}
	f = l
	g = w
	goto d
}
func Fn22507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Z, aa, g, ab, d, j, t, u, v, w, k, l, ac, ad, x, y int32
	var z, A, B, C, D, e, E, f, F, h, ae, af, G, ag, ah, H int32
	var ai, aj, I, ak, al, J, K, L, N, am, O, P, n, i, o, p int32
	var Q, an, q, c, r, R, S, T, U, V, b, W, s, X, Y int32
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g <= 0 {
	} else {
		d = ab << 1
		j = 0
		t = l2 + j
		u = l3 + j
		v = g & 3
		if v == j {
			B = g
			C = u
			D = t
		} else {
			w = v
			k = u
			l = t
			for {
				if d != 0 {
					ac = *(*int32)(unsafe.Add(a, uint32(k)))
					ad = *(*int32)(unsafe.Add(a, uint32(l)))
					base.MemoryCopy(m, ac, ad, d)
				} else {
				}
				x = 4
				y = k + x
				z = l + x
				A = w - 1
				if A != 0 {
					w = A
					k = y
					l = z
					continue
				}
				break
				break
			}
			B = g & -4
			C = y
			D = z
		}
		if uint32(g) < 4 {
		} else {
			e = C
			E = B + 4
			f = D
			for {
				F = 0
				h = base.B2i32(d == F)
				if h == F {
					ae = *(*int32)(unsafe.Add(a, uint32(e)))
					af = *(*int32)(unsafe.Add(a, uint32(f)))
					base.MemoryCopy(m, ae, af, d)
				} else {
				}
				if h == 0 {
					G = 4
					ag = *(*int32)(unsafe.Add(a, uint32(e+G)))
					ah = *(*int32)(unsafe.Add(a, uint32(f+G)))
					base.MemoryCopy(m, ag, ah, d)
				} else {
				}
				if h == 0 {
					H = 8
					ai = *(*int32)(unsafe.Add(a, uint32(e+H)))
					aj = *(*int32)(unsafe.Add(a, uint32(f+H)))
					base.MemoryCopy(m, ai, aj, d)
				} else {
				}
				if h == 0 {
					I = 12
					ak = *(*int32)(unsafe.Add(a, uint32(e+I)))
					al = *(*int32)(unsafe.Add(a, uint32(f+I)))
					base.MemoryCopy(m, ak, al, d)
				} else {
				}
				J = 16
				K = 4
				L = E - K
				if K < L {
					e = e + J
					E = L
					f = f + J
					continue
				}
				break
				break
			}
		}
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if N <= 0 {
	} else {
		am = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		if aa != 0 {
			O = 0
		} else {
			O = 3
		}
		P = am << (uint(O) % 32)
		n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		i = P - n
		if i <= 0 {
		} else {
			o = i & 7
			p = 0
			for {
				Q = 2
				an = *(*int32)(unsafe.Add(a, uint32(l3+p<<(uint(Q)%32))))
				q = an + n<<1
				c = int32(*(*uint16)(unsafe.Add(a, uint32(q-Q))))
				if o != 0 {
					r = q
					R = o
					for {
						*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(c)
						S = r + 2
						T = R - 1
						if T != 0 {
							r = S
							R = T
							continue
						}
						break
						break
					}
					U = S
					V = i - o
				} else {
					U = q
					V = i
				}
				if base.B2i32(4294967288 < uint32(n-P)) == 0 {
					b = U
					W = V + 8
					for {
						*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(c)
						s = 8
						*(*uint16)(unsafe.Add(a, uint32(b+s))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+4))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+2))) = uint16(c)
						X = W - s
						if s < X {
							b = b + 16
							W = X
							continue
						}
						break
						break
					}
				} else {
				}
				Y = p + 1
				if Y != N {
					p = Y
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, e, d, v, w, x, y, f, g, h, i, z, A, B, C, D int32
	var E, F, j, b, k, l, q, G, n, H, o, r, I, J, c, K int32
	var s, L, N, O, P, t, u int32
	if l4 <= 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if p == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)+324))
			d = *(*int32)(unsafe.Add(a, uint32(l0)+456))
			v = *(*int32)(unsafe.Add(a, uint32(d)+32))
			w = *(*int32)(unsafe.Add(a, uint32(d)+28))
			x = *(*int32)(unsafe.Add(a, uint32(d)+24))
			y = *(*int32)(unsafe.Add(a, uint32(d)+20))
			f = l2
			g = l3
			h = l4
			for {
				i = f << 2
				z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				A = *(*int32)(unsafe.Add(a, uint32(i+z)))
				B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				C = *(*int32)(unsafe.Add(a, uint32(B+i)))
				D = *(*int32)(unsafe.Add(a, uint32(l1)))
				E = *(*int32)(unsafe.Add(a, uint32(D+i)))
				F = *(*int32)(unsafe.Add(a, uint32(g)))
				j = A
				b = F
				k = C
				l = E
				q = p
				for {
					G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
					n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
					H = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
					o = 2
					r = H << (uint(o) % 32)
					I = *(*int32)(unsafe.Add(a, uint32(y+r)))
					J = int32(*(*uint8)(unsafe.Add(a, uint32(n+(e+I)))))
					*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(J)
					c = 1
					K = *(*int32)(unsafe.Add(a, uint32(w+r)))
					s = G << (uint(o) % 32)
					L = *(*int32)(unsafe.Add(a, uint32(v+s)))
					N = int32(*(*uint8)(unsafe.Add(a, uint32(n+(e+(K+L)>>16)))))
					*(*uint8)(unsafe.Add(a, uint32(b+c))) = uint8(N)
					O = *(*int32)(unsafe.Add(a, uint32(s+x)))
					P = int32(*(*uint8)(unsafe.Add(a, uint32(n+(e+O)))))
					*(*uint8)(unsafe.Add(a, uint32(b+o))) = uint8(P)
					t = q - c
					if t != 0 {
						j = j + c
						b = b + 3
						k = k + c
						l = l + c
						q = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= h {
					f = f + u
					g = g + 4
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
func Fn22549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, h, i, j, k, y, n, z, o, A, p, q, r, c, b, s int32
	var B, e, t, C, u, v, D, E, F, G, w, l, f, g, H, I int32
	var J, x int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if d == 0 {
		goto a
	}
	h = l2
	i = l3
	j = l4
b:
	k = h << 2
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(k+y)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(z+k)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(A+k)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = 0
	if d != 1 {
		goto c
	}
	f = r
	g = q
d:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f+p))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f+o))))
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f+n))))
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(J)
e:
	x = 1
	if 2 <= j {
		h = h + x
		i = i + 4
		j = j - x
		goto b
	}
a:
	return
c:
	c = r
	b = q
f:
	s = c + p
	B = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(B)
	e = 1
	t = c + o
	C = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(b+e))) = uint8(C)
	u = 2
	v = c + n
	D = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(b+u))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(s+e))))
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(t+e))))
	*(*uint8)(unsafe.Add(a, uint32(b+4))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(v+e))))
	*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(G)
	w = b + 6
	l = c + u
	if d&-2 != l {
		c = l
		b = w
		goto f
	}
	if d&1 == 0 {
		goto e
	}
	f = l
	g = w
	goto d
}
func Fn22551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, h, i, j, k, y, n, z, o, A, p, q, r, c, b, s int32
	var t, B, e, u, C, v, D, E, F, G, w, l, f, g, H, I int32
	var J, x int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if d == 0 {
		goto a
	}
	h = l2
	i = l3
	j = l4
b:
	k = h << 2
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(k+y)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(z+k)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(A+k)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = 0
	if d != 1 {
		goto c
	}
	f = r
	g = q
d:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f+p))))
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f+o))))
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f+n))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(J)
e:
	x = 1
	if 2 <= j {
		h = h + x
		i = i + 4
		j = j - x
		goto b
	}
a:
	return
c:
	c = r
	b = q
f:
	s = 2
	t = c + p
	B = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(b+s))) = uint8(B)
	e = 1
	u = c + o
	C = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(b+e))) = uint8(C)
	v = c + n
	D = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(t+e))))
	*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(u+e))))
	*(*uint8)(unsafe.Add(a, uint32(b+4))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(v+e))))
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(G)
	w = b + 6
	l = c + s
	if d&-2 != l {
		c = l
		b = w
		goto f
	}
	if d&1 == 0 {
		goto e
	}
	f = l
	g = w
	goto d
}
func Fn22557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, e, d, v, w, x, y, f, g, h, i, z, A, B, C, D int32
	var E, F, j, b, k, l, q, G, n, o, H, r, I, J, c, K int32
	var s, L, N, O, P, t, u int32
	if l4 <= 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if p == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)+324))
			d = *(*int32)(unsafe.Add(a, uint32(l0)+456))
			v = *(*int32)(unsafe.Add(a, uint32(d)+32))
			w = *(*int32)(unsafe.Add(a, uint32(d)+28))
			x = *(*int32)(unsafe.Add(a, uint32(d)+24))
			y = *(*int32)(unsafe.Add(a, uint32(d)+20))
			f = l2
			g = l3
			h = l4
			for {
				i = f << 2
				z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				A = *(*int32)(unsafe.Add(a, uint32(i+z)))
				B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				C = *(*int32)(unsafe.Add(a, uint32(B+i)))
				D = *(*int32)(unsafe.Add(a, uint32(l1)))
				E = *(*int32)(unsafe.Add(a, uint32(D+i)))
				F = *(*int32)(unsafe.Add(a, uint32(g)))
				j = A
				b = F
				k = C
				l = E
				q = p
				for {
					G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
					n = 2
					o = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
					H = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
					r = H << (uint(n) % 32)
					I = *(*int32)(unsafe.Add(a, uint32(y+r)))
					J = int32(*(*uint8)(unsafe.Add(a, uint32(o+(e+I)))))
					*(*uint8)(unsafe.Add(a, uint32(b+n))) = uint8(J)
					c = 1
					K = *(*int32)(unsafe.Add(a, uint32(w+r)))
					s = G << (uint(n) % 32)
					L = *(*int32)(unsafe.Add(a, uint32(v+s)))
					N = int32(*(*uint8)(unsafe.Add(a, uint32(o+(e+(K+L)>>16)))))
					*(*uint8)(unsafe.Add(a, uint32(b+c))) = uint8(N)
					O = *(*int32)(unsafe.Add(a, uint32(s+x)))
					P = int32(*(*uint8)(unsafe.Add(a, uint32(o+(e+O)))))
					*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(P)
					t = q - c
					if t != 0 {
						j = j + c
						b = b + 3
						k = k + c
						l = l + c
						q = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= h {
					f = f + u
					g = g + 4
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
func Fn22795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, c, x, f, g, h, i, o, j, p, k, d, y, z, A, B int32
	var C, D, E, q, r, s, b, e, t, l, F, G, u, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, v, w int32
	n = 0
	if l3 <= n {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if c == 0 {
		} else {
			x = *(*int32)(unsafe.Add(a, uint32(l0)+460))
			f = *(*int32)(unsafe.Add(a, uint32(x)+28))
			g = *(*int32)(unsafe.Add(a, uint32(f)+8))
			h = *(*int32)(unsafe.Add(a, uint32(f)+4))
			i = *(*int32)(unsafe.Add(a, uint32(f)))
			o = 1
			j = n
			for {
				p = j << 2
				k = *(*int32)(unsafe.Add(a, uint32(l2+p)))
				d = *(*int32)(unsafe.Add(a, uint32(p+l1)))
				if c&o != 0 {
					y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
					z = int32(*(*uint8)(unsafe.Add(a, uint32(g+y))))
					A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
					B = int32(*(*uint8)(unsafe.Add(a, uint32(h+A))))
					C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
					D = int32(*(*uint8)(unsafe.Add(a, uint32(i+C))))
					E = z + (B + D)
					*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(E)
					q = d + 3
					r = k + 1
					s = c - o
				} else {
					q = d
					r = k
					s = c
				}
				if c != 1 {
					b = q
					e = r
					t = s
					for {
						l = 2
						F = int32(*(*uint8)(unsafe.Add(a, uint32(b+l))))
						G = int32(*(*uint8)(unsafe.Add(a, uint32(g+F))))
						u = 1
						H = int32(*(*uint8)(unsafe.Add(a, uint32(b+u))))
						I = int32(*(*uint8)(unsafe.Add(a, uint32(h+H))))
						J = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
						K = int32(*(*uint8)(unsafe.Add(a, uint32(i+J))))
						L = G + (I + K)
						*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(L)
						N = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
						O = int32(*(*uint8)(unsafe.Add(a, uint32(g+N))))
						P = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
						Q = int32(*(*uint8)(unsafe.Add(a, uint32(h+P))))
						R = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
						S = int32(*(*uint8)(unsafe.Add(a, uint32(i+R))))
						T = O + (Q + S)
						*(*uint8)(unsafe.Add(a, uint32(e+u))) = uint8(T)
						v = t - l
						if v != 0 {
							b = b + 6
							e = e + l
							t = v
							continue
						}
						break
						break
					}
				} else {
				}
				w = j + 1
				if w != l3 {
					j = w
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22877(m *base.Module, l0 int32) int32 {
	a := m.M
	var aP, aQ, N, O, b, u, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var P, a1, a2, Q, R, c, v, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, S, bd, be, T, U, d, w, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, V, bp, bq, W, X, e, x, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, Y, bB, bC, Z, aa, f, y, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, ab, bN, bO, ac, ad, g, z, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, ae, bZ, b0, af, ag, h, A, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, ah, cb, cc, ai, aj, i, B, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, ak, cn, co, al, am, j, C, cp, cq int32
	var cr, cs, ct, cu, cv, cw, cx, cy, an, cz, cA, ao, ap, k, D, cB int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, aq, cL, cM, ar, as, l, E int32
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, at, cX, cY, au, av, n int32
	var F, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, aw, c9, da, ax, ay int32
	var o, G, db, dc, dd, de, df, dg, dh, di, dj, dk, az, dl, dm, aA int32
	var aB, p, H, dn, do, dp, dq, dr, ds, dt, du, dv, dw, aC, dx, dy int32
	var aD, aE, q, I, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, aF, dJ int32
	var dK, aG, aH, r, J, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, aI int32
	var dV, dW, aJ, aK, s, K, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var aL, d7, d8, aM, aN, t, L, d9, ea, eb, ec, ed, ee, ef, eg, eh int32
	var ei, aO, ej int32
	if l0 == 0 {
		goto s
	}
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aQ != 0 {
		goto t
	}
	aY = aP
u:
	if aY&255 != 0 {
		goto v
	}
	aZ = 0
w:
	a0 = aZ
x:
	P = a0
a:
	if P == 0 {
		goto y
	}
	if l0 == 0 {
		goto z
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a2 != 0 {
		goto A
	}
	ba = a1
B:
	if ba&255 != 0 {
		goto C
	}
	bb = 0
D:
	bc = bb
E:
	S = bc
b:
	if S == 0 {
		goto F
	}
	if l0 == 0 {
		goto G
	}
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if be != 0 {
		goto H
	}
	bm = bd
I:
	if bm&255 != 0 {
		goto J
	}
	bn = 0
K:
	bo = bn
L:
	V = bo
c:
	if V == 0 {
		goto M
	}
	if l0 == 0 {
		goto N
	}
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bq != 0 {
		goto O
	}
	by = bp
P:
	if by&255 != 0 {
		goto Q
	}
	bz = 0
R:
	bA = bz
S:
	Y = bA
d:
	if Y == 0 {
		goto T
	}
	if l0 == 0 {
		goto U
	}
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[149])))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bC != 0 {
		goto V
	}
	bK = bB
W:
	if bK&255 != 0 {
		goto X
	}
	bL = 0
Y:
	bM = bL
Z:
	ab = bM
e:
	if ab == 0 {
		goto aa
	}
	if l0 == 0 {
		goto ab
	}
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bO != 0 {
		goto ac
	}
	bW = bN
ad:
	if bW&255 != 0 {
		goto ae
	}
	bX = 0
af:
	bY = bX
ag:
	ae = bY
f:
	if ae == 0 {
		goto ah
	}
	if l0 == 0 {
		goto ai
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[151])))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if b0 != 0 {
		goto aj
	}
	b8 = bZ
ak:
	if b8&255 != 0 {
		goto al
	}
	b9 = 0
am:
	ca = b9
an:
	ah = ca
g:
	if ah == 0 {
		goto ao
	}
	if l0 == 0 {
		goto ap
	}
	cb = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cc != 0 {
		goto aq
	}
	ck = cb
ar:
	if ck&255 != 0 {
		goto as
	}
	cl = 0
at:
	cm = cl
au:
	ak = cm
h:
	if ak == 0 {
		goto av
	}
	if l0 == 0 {
		goto aw
	}
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if co != 0 {
		goto ax
	}
	cw = cn
ay:
	if cw&255 != 0 {
		goto az
	}
	cx = 0
aA:
	cy = cx
aB:
	an = cy
i:
	if an == 0 {
		goto aC
	}
	if l0 == 0 {
		goto aD
	}
	cz = int32(*(*uint8)(unsafe.Add(a, _consts[154])))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cA != 0 {
		goto aE
	}
	cI = cz
aF:
	if cI&255 != 0 {
		goto aG
	}
	cJ = 0
aH:
	cK = cJ
aI:
	aq = cK
j:
	if aq == 0 {
		goto aJ
	}
	if l0 == 0 {
		goto aK
	}
	cL = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cM != 0 {
		goto aL
	}
	cU = cL
aM:
	if cU&255 != 0 {
		goto aN
	}
	cV = 0
aO:
	cW = cV
aP:
	at = cW
k:
	if at == 0 {
		goto aQ
	}
	if l0 == 0 {
		goto aR
	}
	cX = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cY != 0 {
		goto aS
	}
	c6 = cX
aT:
	if c6&255 != 0 {
		goto aU
	}
	c7 = 0
aV:
	c8 = c7
aW:
	aw = c8
l:
	if aw == 0 {
		goto aX
	}
	if l0 == 0 {
		goto aY
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if da != 0 {
		goto aZ
	}
	di = c9
a0:
	if di&255 != 0 {
		goto a1
	}
	dj = 0
a2:
	dk = dj
a3:
	az = dk
m:
	if az == 0 {
		goto a4
	}
	if l0 == 0 {
		goto a5
	}
	dl = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if dm != 0 {
		goto a6
	}
	du = dl
a7:
	if du&255 != 0 {
		goto a8
	}
	dv = 0
a9:
	dw = dv
ba:
	aC = dw
n:
	if aC == 0 {
		goto bb
	}
	if l0 == 0 {
		goto bc
	}
	dx = int32(*(*uint8)(unsafe.Add(a, _consts[159])))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if dy != 0 {
		goto bd
	}
	dG = dx
be:
	if dG&255 != 0 {
		goto bf
	}
	dH = 0
bg:
	dI = dH
bh:
	aF = dI
o:
	if aF == 0 {
		goto bi
	}
	if l0 == 0 {
		goto bj
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, _consts[160])))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if dK != 0 {
		goto bk
	}
	dS = dJ
bl:
	if dS&255 != 0 {
		goto bm
	}
	dT = 0
bn:
	dU = dT
bo:
	aI = dU
p:
	if aI == 0 {
		goto bp
	}
	if l0 == 0 {
		goto bq
	}
	dV = int32(*(*uint8)(unsafe.Add(a, _consts[161])))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if dW != 0 {
		goto br
	}
	d4 = dV
bs:
	if d4&255 != 0 {
		goto bt
	}
	d5 = 0
bu:
	d6 = d5
bv:
	aL = d6
q:
	if aL == 0 {
		goto bw
	}
	if l0 == 0 {
		goto bx
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, _consts[162])))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if d8 != 0 {
		goto by
	}
	eg = d7
bz:
	if eg&255 != 0 {
		goto bA
	}
	eh = 0
bB:
	ei = eh
bC:
	aO = ei
r:
	if aO != 0 {
		goto bD
	}
	ej = 17
bE:
	return ej
s:
	P = -1
	goto a
t:
	N = l0 + 1
	O = 23888669
	b = aP
	u = aQ
bF:
	if b&255 == 0 {
		goto bG
	}
	if uint32((u-65)&255) < 26 {
		goto bH
	}
	aR = u
bI:
	aS = 255
	if uint32((b-65)&aS) < 26 {
		goto bJ
	}
	aT = b
bK:
	aU = aR&aS - aT&255
	if aU != 0 {
		a0 = aU
		goto x
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aX = 1
	if aW != 0 {
		N = N + aX
		O = O + aX
		b = aV
		u = aW
		goto bF
	}
	aY = aV
	goto u
bG:
	P = 1
	goto a
bH:
	aR = u | 32
	goto bI
bJ:
	aT = b | 32
	goto bK
v:
	aZ = -1
	goto w
y:
	return 0
z:
	S = -1
	goto b
A:
	Q = l0 + 1
	R = 8800898
	c = a1
	v = a2
bL:
	if c&255 == 0 {
		goto bM
	}
	if uint32((v-65)&255) < 26 {
		goto bN
	}
	a3 = v
bO:
	a4 = 255
	if uint32((c-65)&a4) < 26 {
		goto bP
	}
	a5 = c
bQ:
	a6 = a3&a4 - a5&255
	if a6 != 0 {
		bc = a6
		goto E
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	a9 = 1
	if a8 != 0 {
		Q = Q + a9
		R = R + a9
		c = a7
		v = a8
		goto bL
	}
	ba = a7
	goto B
bM:
	S = 1
	goto b
bN:
	a3 = v | 32
	goto bO
bP:
	a5 = c | 32
	goto bQ
C:
	bb = -1
	goto D
F:
	return 1
G:
	V = -1
	goto c
H:
	T = l0 + 1
	U = 8443384
	d = bd
	w = be
bR:
	if d&255 == 0 {
		goto bS
	}
	if uint32((w-65)&255) < 26 {
		goto bT
	}
	bf = w
bU:
	bg = 255
	if uint32((d-65)&bg) < 26 {
		goto bV
	}
	bh = d
bW:
	bi = bf&bg - bh&255
	if bi != 0 {
		bo = bi
		goto L
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	bl = 1
	if bk != 0 {
		T = T + bl
		U = U + bl
		d = bj
		w = bk
		goto bR
	}
	bm = bj
	goto I
bS:
	V = 1
	goto c
bT:
	bf = w | 32
	goto bU
bV:
	bh = d | 32
	goto bW
J:
	bn = -1
	goto K
M:
	return 2
N:
	Y = -1
	goto d
O:
	W = l0 + 1
	X = 8964331
	e = bp
	x = bq
bX:
	if e&255 == 0 {
		goto bY
	}
	if uint32((x-65)&255) < 26 {
		goto bZ
	}
	br = x
b0:
	bs = 255
	if uint32((e-65)&bs) < 26 {
		goto b1
	}
	bt = e
b2:
	bu = br&bs - bt&255
	if bu != 0 {
		bA = bu
		goto S
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bx = 1
	if bw != 0 {
		W = W + bx
		X = X + bx
		e = bv
		x = bw
		goto bX
	}
	by = bv
	goto P
bY:
	Y = 1
	goto d
bZ:
	br = x | 32
	goto b0
b1:
	bt = e | 32
	goto b2
Q:
	bz = -1
	goto R
T:
	return 3
U:
	ab = -1
	goto e
V:
	Z = l0 + 1
	aa = 8688978
	f = bB
	y = bC
b3:
	if f&255 == 0 {
		goto b4
	}
	if uint32((y-65)&255) < 26 {
		goto b5
	}
	bD = y
b6:
	bE = 255
	if uint32((f-65)&bE) < 26 {
		goto b7
	}
	bF = f
b8:
	bG = bD&bE - bF&255
	if bG != 0 {
		bM = bG
		goto Z
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bJ = 1
	if bI != 0 {
		Z = Z + bJ
		aa = aa + bJ
		f = bH
		y = bI
		goto b3
	}
	bK = bH
	goto W
b4:
	ab = 1
	goto e
b5:
	bD = y | 32
	goto b6
b7:
	bF = f | 32
	goto b8
X:
	bL = -1
	goto Y
aa:
	return 4
ab:
	ae = -1
	goto f
ac:
	ac = l0 + 1
	ad = 8713348
	g = bN
	z = bO
b9:
	if g&255 == 0 {
		goto ca
	}
	if uint32((z-65)&255) < 26 {
		goto cb
	}
	bP = z
cc:
	bQ = 255
	if uint32((g-65)&bQ) < 26 {
		goto cd
	}
	bR = g
ce:
	bS = bP&bQ - bR&255
	if bS != 0 {
		bY = bS
		goto ag
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bV = 1
	if bU != 0 {
		ac = ac + bV
		ad = ad + bV
		g = bT
		z = bU
		goto b9
	}
	bW = bT
	goto ad
ca:
	ae = 1
	goto f
cb:
	bP = z | 32
	goto cc
cd:
	bR = g | 32
	goto ce
ae:
	bX = -1
	goto af
ah:
	return 5
ai:
	ah = -1
	goto g
aj:
	af = l0 + 1
	ag = 8970215
	h = bZ
	A = b0
cf:
	if h&255 == 0 {
		goto cg
	}
	if uint32((A-65)&255) < 26 {
		goto ch
	}
	b1 = A
ci:
	b2 = 255
	if uint32((h-65)&b2) < 26 {
		goto cj
	}
	b3 = h
ck:
	b4 = b1&b2 - b3&255
	if b4 != 0 {
		ca = b4
		goto an
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	b7 = 1
	if b6 != 0 {
		af = af + b7
		ag = ag + b7
		h = b5
		A = b6
		goto cf
	}
	b8 = b5
	goto ak
cg:
	ah = 1
	goto g
ch:
	b1 = A | 32
	goto ci
cj:
	b3 = h | 32
	goto ck
al:
	b9 = -1
	goto am
ao:
	return 6
ap:
	ak = -1
	goto h
aq:
	ai = l0 + 1
	aj = 8424883
	i = cb
	B = cc
cl:
	if i&255 == 0 {
		goto cm
	}
	if uint32((B-65)&255) < 26 {
		goto cn
	}
	cd = B
co:
	ce = 255
	if uint32((i-65)&ce) < 26 {
		goto cp
	}
	cf = i
cq:
	cg = cd&ce - cf&255
	if cg != 0 {
		cm = cg
		goto au
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	cj = 1
	if ci != 0 {
		ai = ai + cj
		aj = aj + cj
		i = ch
		B = ci
		goto cl
	}
	ck = ch
	goto ar
cm:
	ak = 1
	goto h
cn:
	cd = B | 32
	goto co
cp:
	cf = i | 32
	goto cq
as:
	cl = -1
	goto at
av:
	return 7
aw:
	an = -1
	goto i
ax:
	al = l0 + 1
	am = 8800840
	j = cn
	C = co
cr:
	if j&255 == 0 {
		goto cs
	}
	if uint32((C-65)&255) < 26 {
		goto ct
	}
	cp = C
cu:
	cq = 255
	if uint32((j-65)&cq) < 26 {
		goto cv
	}
	cr = j
cw:
	cs = cp&cq - cr&255
	if cs != 0 {
		cy = cs
		goto aB
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	cv = 1
	if cu != 0 {
		al = al + cv
		am = am + cv
		j = ct
		C = cu
		goto cr
	}
	cw = ct
	goto ay
cs:
	an = 1
	goto i
ct:
	cp = C | 32
	goto cu
cv:
	cr = j | 32
	goto cw
az:
	cx = -1
	goto aA
aC:
	return 8
aD:
	aq = -1
	goto j
aE:
	ao = l0 + 1
	ap = 8689109
	k = cz
	D = cA
cx:
	if k&255 == 0 {
		goto cy
	}
	if uint32((D-65)&255) < 26 {
		goto cz
	}
	cB = D
cA:
	cC = 255
	if uint32((k-65)&cC) < 26 {
		goto cB
	}
	cD = k
cC:
	cE = cB&cC - cD&255
	if cE != 0 {
		cK = cE
		goto aI
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	cH = 1
	if cG != 0 {
		ao = ao + cH
		ap = ap + cH
		k = cF
		D = cG
		goto cx
	}
	cI = cF
	goto aF
cy:
	aq = 1
	goto j
cz:
	cB = D | 32
	goto cA
cB:
	cD = k | 32
	goto cC
aG:
	cJ = -1
	goto aH
aJ:
	return 9
aK:
	at = -1
	goto k
aL:
	ar = l0 + 1
	as = 8969462
	l = cL
	E = cM
cD:
	if l&255 == 0 {
		goto cE
	}
	if uint32((E-65)&255) < 26 {
		goto cF
	}
	cN = E
cG:
	cO = 255
	if uint32((l-65)&cO) < 26 {
		goto cH
	}
	cP = l
cI:
	cQ = cN&cO - cP&255
	if cQ != 0 {
		cW = cQ
		goto aP
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	cT = 1
	if cS != 0 {
		ar = ar + cT
		as = as + cT
		l = cR
		E = cS
		goto cD
	}
	cU = cR
	goto aM
cE:
	at = 1
	goto k
cF:
	cN = E | 32
	goto cG
cH:
	cP = l | 32
	goto cI
aN:
	cV = -1
	goto aO
aQ:
	return 10
aR:
	aw = -1
	goto l
aS:
	au = l0 + 1
	av = 8970067
	n = cX
	F = cY
cJ:
	if n&255 == 0 {
		goto cK
	}
	if uint32((F-65)&255) < 26 {
		goto cL
	}
	cZ = F
cM:
	c0 = 255
	if uint32((n-65)&c0) < 26 {
		goto cN
	}
	c1 = n
cO:
	c2 = cZ&c0 - c1&255
	if c2 != 0 {
		c8 = c2
		goto aW
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	c5 = 1
	if c4 != 0 {
		au = au + c5
		av = av + c5
		n = c3
		F = c4
		goto cJ
	}
	c6 = c3
	goto aT
cK:
	aw = 1
	goto l
cL:
	cZ = F | 32
	goto cM
cN:
	c1 = n | 32
	goto cO
aU:
	c7 = -1
	goto aV
aX:
	return 11
aY:
	az = -1
	goto m
aZ:
	ax = l0 + 1
	ay = 8699372
	o = c9
	G = da
cP:
	if o&255 == 0 {
		goto cQ
	}
	if uint32((G-65)&255) < 26 {
		goto cR
	}
	db = G
cS:
	dc = 255
	if uint32((o-65)&dc) < 26 {
		goto cT
	}
	dd = o
cU:
	de = db&dc - dd&255
	if de != 0 {
		dk = de
		goto a3
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	dh = 1
	if dg != 0 {
		ax = ax + dh
		ay = ay + dh
		o = df
		G = dg
		goto cP
	}
	di = df
	goto a0
cQ:
	az = 1
	goto m
cR:
	db = G | 32
	goto cS
cT:
	dd = o | 32
	goto cU
a1:
	dj = -1
	goto a2
a4:
	return 12
a5:
	aC = -1
	goto n
a6:
	aA = l0 + 1
	aB = 9205400
	p = dl
	H = dm
cV:
	if p&255 == 0 {
		goto cW
	}
	if uint32((H-65)&255) < 26 {
		goto cX
	}
	dn = H
cY:
	do = 255
	if uint32((p-65)&do) < 26 {
		goto cZ
	}
	dp = p
c0:
	dq = dn&do - dp&255
	if dq != 0 {
		dw = dq
		goto ba
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	dt = 1
	if ds != 0 {
		aA = aA + dt
		aB = aB + dt
		p = dr
		H = ds
		goto cV
	}
	du = dr
	goto a7
cW:
	aC = 1
	goto n
cX:
	dn = H | 32
	goto cY
cZ:
	dp = p | 32
	goto c0
a8:
	dv = -1
	goto a9
bb:
	return 13
bc:
	aF = -1
	goto o
bd:
	aD = l0 + 1
	aE = 8730496
	q = dx
	I = dy
c1:
	if q&255 == 0 {
		goto c2
	}
	if uint32((I-65)&255) < 26 {
		goto c3
	}
	dz = I
c4:
	dA = 255
	if uint32((q-65)&dA) < 26 {
		goto c5
	}
	dB = q
c6:
	dC = dz&dA - dB&255
	if dC != 0 {
		dI = dC
		goto bh
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	dF = 1
	if dE != 0 {
		aD = aD + dF
		aE = aE + dF
		q = dD
		I = dE
		goto c1
	}
	dG = dD
	goto be
c2:
	aF = 1
	goto o
c3:
	dz = I | 32
	goto c4
c5:
	dB = q | 32
	goto c6
bf:
	dH = -1
	goto bg
bi:
	return 14
bj:
	aI = -1
	goto p
bk:
	aG = l0 + 1
	aH = 9002020
	r = dJ
	J = dK
c7:
	if r&255 == 0 {
		goto c8
	}
	if uint32((J-65)&255) < 26 {
		goto c9
	}
	dL = J
da:
	dM = 255
	if uint32((r-65)&dM) < 26 {
		goto db
	}
	dN = r
dc:
	dO = dL&dM - dN&255
	if dO != 0 {
		dU = dO
		goto bo
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	dR = 1
	if dQ != 0 {
		aG = aG + dR
		aH = aH + dR
		r = dP
		J = dQ
		goto c7
	}
	dS = dP
	goto bl
c8:
	aI = 1
	goto p
c9:
	dL = J | 32
	goto da
db:
	dN = r | 32
	goto dc
bm:
	dT = -1
	goto bn
bp:
	return 15
bq:
	aL = -1
	goto q
br:
	aJ = l0 + 1
	aK = 9003805
	s = dV
	K = dW
dd:
	if s&255 == 0 {
		goto de
	}
	if uint32((K-65)&255) < 26 {
		goto df
	}
	dX = K
dg:
	dY = 255
	if uint32((s-65)&dY) < 26 {
		goto dh
	}
	dZ = s
di:
	d0 = dX&dY - dZ&255
	if d0 != 0 {
		d6 = d0
		goto bv
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	d3 = 1
	if d2 != 0 {
		aJ = aJ + d3
		aK = aK + d3
		s = d1
		K = d2
		goto dd
	}
	d4 = d1
	goto bs
de:
	aL = 1
	goto q
df:
	dX = K | 32
	goto dg
dh:
	dZ = s | 32
	goto di
bt:
	d5 = -1
	goto bu
bw:
	return 16
bx:
	aO = -1
	goto r
by:
	aM = l0 + 1
	aN = 9001620
	t = d7
	L = d8
dj:
	if t&255 == 0 {
		goto dk
	}
	if uint32((L-65)&255) < 26 {
		goto dl
	}
	d9 = L
dm:
	ea = 255
	if uint32((t-65)&ea) < 26 {
		goto dn
	}
	eb = t
do:
	ec = d9&ea - eb&255
	if ec != 0 {
		ei = ec
		goto bC
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	ef = 1
	if ee != 0 {
		aM = aM + ef
		aN = aN + ef
		t = ed
		L = ee
		goto dj
	}
	eg = ed
	goto bz
dk:
	aO = 1
	goto r
dl:
	d9 = L | 32
	goto dm
dn:
	eb = t | 32
	goto do
bA:
	eh = -1
	goto bB
bD:
	ej = -1
	goto bE
}
func Fn23099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var X, b, Y, Z, aa, ab, g, D, ac, E, h, F, u, ad, ae, o int32
	var af, G, v, ag, ah, i, p, H, w, I, ai, J, aj, ak, K, L int32
	var N, al, j, x, am, an, O, ao, ap, aq, ar, as, at, au, c, d int32
	var av, q, aw, ax, ay, az, aA, f, r, P, aB, aC, aD, aE, aF, Q int32
	var k, e, y, aG, R, l, S, z, aH, aI, s, aJ, A, aK, aL, n int32
	var t, T, B, U, aM, V, aN, aO, W, C int32
	_ = aD
	X = m.G0
	b = X - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l1
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+44))
	m.T0[Z].(func(*base.Module, int32, int32, int32))(m, b+76, l2, l4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ab {
		goto b
	}
	g = b + 76
	D = 0
	ac = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ac <= D {
		L = D
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if E != 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G = 0
	v = *(*int32)(unsafe.Add(a, uint32(af+G)))
	if G <= v {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)+12))
	i = o
	p = ah + v&2147483647
c:
	*(*int32)(unsafe.Add(a, uint32(b+100))) = p
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if H != 0 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+0)))
	K = ak
o:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = K
	L = 1
k:
	if L == 0 {
		goto b
	}
	N = 0
p:
	al = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = 0
	x = 23893600
q:
	if int32(1)<<(uint(j)%32)&134030132 != 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(x)))
	an = Fn28015(m, al, am)
	a = m.M
	if an != 0 {
		goto g
	}
	O = j + (l0 + 8)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ao != 0 {
		goto d
	}
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+108, l4)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	c = b + 12
	d = *(*int32)(unsafe.Add(a, uint32(b)+108))
	av = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	q = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if q == 0 {
		goto r
	}
	if d < -1 {
		goto e
	}
	if 0&base.B2i32(d == -1) != 0 {
		goto e
	}
	if d == -1 {
		goto s
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(q+d<<1))))
	if ax != 0 {
		goto e
	}
	f = d
	r = 8
h:
	if f <= 1023 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	P = r | -32
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + 1
i:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	Fn23100(m, aq, j, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn26714(m, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aF <= 0 {
		goto d
	}
b:
	m.G0 = b + 112
	return
a:
	return
l:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	F = *(*int32)(unsafe.Add(a, uint32(h)+20))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(E+0))))
	if !(u < F) {
		ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
		i = h
		p = ae + u - F
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = h
	p = ad + u
	goto c
m:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i = o
	p = ag + v
	goto c
n:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(H+0))))
	I = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if I <= w {
		goto v
	}
	J = w
w:
	K = J | 1610612736
	goto o
v:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+28))
	J = ai + (w - I)
	goto w
x:
	k = b + 76
	e = N + 1
	y = 0
	if e < y {
		C = y
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aG <= e {
		C = y
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if R != 0 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	A = *(*int32)(unsafe.Add(a, uint32(aJ+e<<2)))
	if 0 <= A {
		goto z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	n = s
	t = aL + A&2147483647
f:
	*(*int32)(unsafe.Add(a, uint32(b+100))) = t
	T = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if T != 0 {
		goto A
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+e<<2)))
	W = aO
B:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = W
	C = 1
j:
	if C != 0 {
		N = e
		goto p
	}
	goto b
d:
	goto x
g:
	Q = j + 1
	if Q != 29 {
		j = Q
		x = x + 4
		goto q
	}
	goto d
r:
	aw = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aw)
	goto i
s:
	if d != -1 {
		f = d
		r = 8
		goto h
	}
	az = Fn26959(m, q)
	a = m.M
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	f = az
	r = aA
	goto h
e:
	ay = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ay)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto i
t:
	P = r&31 | f<<5
	goto u
y:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l)+20))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(R+e<<1))))
	if !(z < S) {
		aI = *(*int32)(unsafe.Add(a, uint32(l)+12))
		n = l
		t = aI + z - S
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = l
	t = aH + z
	goto f
z:
	aK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	n = s
	t = aK + A
	goto f
A:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(T+e<<1))))
	U = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if U <= B {
		goto C
	}
	V = B
D:
	W = V | 1610612736
	goto B
C:
	aM = *(*int32)(unsafe.Add(a, uint32(n)+28))
	V = aM + (B - U)
	goto D
}
func Fn23309(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, d, e, j, b, c, r, f, h, s, k, t, l, u, v int32
	var w, x, y, z, n, A, g, i, B, C, D, o, E int32
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23897888
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto g
	}
h:
	E = m.G0
	m.G0 = E + 32
	return l0
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e = l0 + 16
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
		goto a
	}
	if 0 < j {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c == 0 {
		goto i
	}
	if c&3 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.T0[v].(func(*base.Module, int32))(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
l:
	goto h
c:
	goto l
d:
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	if g != 0 {
		goto o
	}
	o = -1
p:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	goto c
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.T0[y].(func(*base.Module, int32))(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	n = 0
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if n < A {
		goto c
	}
	g = n
	goto d
e:
	if b == 0 {
		goto c
	}
	goto k
a:
	if j <= 0 {
		g = b
		goto d
	}
	goto e
q:
	f = r + 12
	h = 2
r:
	if h+1 < c {
		goto s
	}
	k = 0
t:
	t = *(*int32)(unsafe.Add(a, uint32(f-4)))
	if t < k {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto e
j:
	if c < 3 {
		g = b
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto q
s:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	k = s
	goto t
u:
	l = h + 4
	if c <= l {
		goto a
	}
	f = f + 16
	h = l
	goto r
b:
	return 0
m:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.T0[C].(func(*base.Module, int32))(m, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto n
o:
	o = 0
	goto p
}
func Fn23326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
	a := m.M
	var l, n, g, o, K, p, L, q, r, c, s, N, t, O, u, v int64
	var P, w, Q, x, y, h, R, e int64
	var S, b, T, i, z, U, A, V, f, B, W, j, d, C, D, X int32
	var E, F, G, Y, Z, k, H, I, J int32
	l = 0
	S = m.G0
	b = S - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	T = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < T {
		e = l
		goto a
	}
	if 12 <= uint32(l2) {
		goto c
	}
	j = l1
d:
	n = base.I64_extend_i32_s(j)
	g = n - 1
	o = 4
	if 0 <= g {
		goto e
	}
	p = 1
	L = base.I64_div_s(g+p, o)
	q = L - p
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	D = base.B2i32(C <= d)
	*(*uint8)(unsafe.Add(a, uint32(l0)+248)) = uint8(D)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+249)))
	if X != 0 {
		goto g
	}
	F = D
h:
	G = j & 3
	r = q + n*365 + 1721058
	if F == 0 {
		goto i
	}
	if G != 0 {
		k = 0
		goto b
	}
	Y = base.I32_rem_s(d, int32(100))
	if Y != 0 {
		k = 1
		goto b
	}
	Z = base.I32_rem_s(d, int32(400))
	k = base.B2i32(Z == 0)
b:
	c = base.I64_extend_i32_s(d) - 1
	s = 400
	if 0 <= c {
		goto j
	}
	t = 1
	O = base.I64_div_s(c+t, s)
	u = O - t
k:
	v = 100
	if 0 <= c {
		goto l
	}
	w = 1
	Q = base.I64_div_s(c+w, v)
	x = Q - w
m:
	y = 32
	H = k
	h = ((u-x)<<(uint(y)%64)+8589934592)>>(uint(y)%64) + r
n:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if I == 0 {
		e = h
		goto a
	}
	if H != 0 {
		goto o
	}
	J = 23898336
p:
	R = int64(*(*int16)(unsafe.Add(a, uint32(I<<1+J))))
	e = h + R
a:
	m.G0 = b + 16
	return e
q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	e = l
	goto a
c:
	i = 12
	z = b + 8
	if 0 <= l2 {
		goto r
	}
	A = 1
	V = base.I32_div_s(l2+A, i)
	f = V - A
s:
	if z != 0 {
		goto t
	}
u:
	B = f + l1
	*(*int32)(unsafe.Add(a, uint32(b+12))) = B
	if base.B2i32(l1 < 0)^base.B2i32(B < f) != 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = W
	goto d
r:
	U = base.I32_div_s(l2, i)
	f = U
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(z))) = l2 - i*f
	goto u
e:
	K = base.I64_div_s(g, o)
	q = K
	goto f
g:
	E = base.B2i32(d < C)
	*(*uint8)(unsafe.Add(a, uint32(l0)+248)) = uint8(E)
	F = E
	goto h
i:
	H = base.B2i32(G == 0)
	h = r
	goto n
j:
	N = base.I64_div_s(c, s)
	u = N
	goto k
l:
	P = base.I64_div_s(c, v)
	x = P
	goto m
o:
	J = 23898304
	goto p
}
func Fn23372(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, b int32
	var s int32
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c <= 0 {
		goto b
	}
c:
	return
a:
	Fn22892(m, l0, 2, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	return
b:
	d = Fn28022(m, l1)
	a = m.M
	if 1 < uint32(d-3) {
		goto e
	}
	e = Fn28015(m, l1, 9205395)
	a = m.M
	if e == 0 {
		goto f
	}
	f = Fn28015(m, l1, 9196168)
	a = m.M
	if f == 0 {
		goto g
	}
	g = Fn28015(m, l1, 9188735)
	a = m.M
	if g == 0 {
		goto h
	}
	h = Fn28015(m, l1, 9183815)
	a = m.M
	if h == 0 {
		goto i
	}
	i = Fn28015(m, l1, 9177907)
	a = m.M
	if i == 0 {
		goto j
	}
	j = Fn28015(m, l1, 9086177)
	a = m.M
	if j == 0 {
		goto k
	}
	k = Fn28015(m, l1, 9175084)
	a = m.M
	if k == 0 {
		goto l
	}
	l = Fn28015(m, l1, 9167289)
	a = m.M
	if l == 0 {
		goto m
	}
	n = Fn28015(m, l1, 9164907)
	a = m.M
	if n == 0 {
		goto n
	}
	o = Fn28015(m, l1, 9160772)
	a = m.M
	if o == 0 {
		goto o
	}
	p = Fn28015(m, l1, 9210016)
	a = m.M
	if p == 0 {
		goto p
	}
	q = Fn28015(m, l1, 9204913)
	a = m.M
	if q == 0 {
		goto q
	}
	r = Fn28015(m, l1, 9193757)
	a = m.M
	if r == 0 {
		b = 12
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto c
f:
	b = 0
	goto a
g:
	b = 1
	goto a
h:
	b = 2
	goto a
i:
	b = 3
	goto a
j:
	b = 4
	goto a
k:
	b = 5
	goto a
l:
	b = 6
	goto a
m:
	b = 7
	goto a
n:
	b = 8
	goto a
o:
	b = 9
	goto a
p:
	b = 10
	goto a
q:
	b = 11
	goto a
d:
	return
}
func Fn23539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, c, h, u, i, v, d, w, j, k, x, y, z, A, B int32
	var C, l, n, D, E, F, o, G, p, e, q, H, f, I, r, J int32
	var K, L, N, O, P, s, t, Q, R int32
	_, _, _, _ = z, E, L, Q
	g = m.G0
	b = g + -64
	m.G0 = b
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if 32 <= uint32(c) {
		goto e
	}
	D = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	E = Fn23268(m, l1, l2, b, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	G = *(*int32)(unsafe.Add(a, uint32(l4)))
	if G <= o {
		goto f
	}
g:
	Q = Fn26714(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
e:
	h = 0
	u = *(*int32)(unsafe.Add(a, uint32(l4)))
	if h < u {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c&17 != 0 {
		d = h
		goto c
	}
	if c&2 != 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	d = v
c:
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	j = base.I32_extend16_s(c)
	if j < 0 {
		goto i
	}
	k = j >> 5
j:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, i, d, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if l < 0 {
		goto k
	}
	n = l >> 5
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B + n
	goto b
h:
	d = l3 + 6
	goto c
i:
	k = w
	goto j
a:
	return
k:
	n = C
	goto l
f:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	e = base.I32_extend16_s(p)
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p&17 != 0 {
		f = o
		goto d
	}
	if e&2 != 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = H
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e < 0 {
		goto n
	}
	r = e >> 5
o:
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+20))
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, q, f, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if s < 0 {
		goto p
	}
	t = s >> 5
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O + t
	goto g
m:
	f = g + -58
	goto d
n:
	r = I
	goto o
p:
	t = P
	goto q
}
func Fn23636(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, v, w, x, y, z, A, B, C, j, c, f, D, k, l, E int32
	var d, n, g, h, F, G, e, o, p, q, r, s, H, b int32
	var t, I, u int64
	i = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if x != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if B != 0 {
		goto f
	}
	j = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		b = j
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if 0 <= f+D {
		goto d
	}
	b = 0
a:
	return b & 1
c:
	return 0
e:
	b = i
	goto a
f:
	b = i
	goto a
d:
	k = f + c - 1
	if k < 18 {
		b = j
		goto a
	}
	l = 0
	if k != 18 {
		b = l
		goto a
	}
	if 0 < c {
		goto g
	}
h:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	b = H
	goto a
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	d = 18 - f
	n = l
	g = 72 - f<<2
	h = 23910608
	t = base.I64_extend_i32_u(c)
i:
	if E&1 != 0 {
		goto j
	}
	if 15 < uint32(d) {
		e = 0
		goto b
	}
	I = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	e = base.I32_wrap_i64(int64(uint64(I)>>(uint(base.I64_extend_i32_u(g))%64))) & 15
b:
	o = base.I32_extend8_s(e)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	q = base.I32_extend8_s(p)
	r = base.B2i32(o < q) | base.B2i32(o <= q)&n
	if e&255 != p {
		b = r
		goto a
	}
	s = 1
	u = t - 1
	if u != 0 {
		d = d - s
		n = r
		g = g - 4
		h = h + s
		t = u
		goto i
	}
	goto h
j:
	if uint32(c) <= uint32(d) {
		e = 0
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+d))))
	e = G
	goto b
}
func Fn23741(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, b, j, k, l, c, z, A, B, C, D, E, n, o, d int32
	var p, q, F, e, G, H, I, J, f, r, K, L, N, s, t, g int32
	var u, v, O, h, P, Q, R, S, i, w, T, U, V, W int32
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23912096
	b = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if b != 0 {
		goto d
	}
e:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	if C != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < n {
		goto h
	}
i:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if K != 0 {
		goto j
	}
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < s {
		goto l
	}
m:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if T != 0 {
		goto n
	}
b:
	W = m.G0
	m.G0 = W + 32
	return l0
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = b - 4
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k != 0 {
		goto o
	}
p:
	Fn24939(m, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto e
o:
	l = 12
	c = k*l + b - l
q:
	z = Fn23502(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if b != z {
		c = c - 12
		goto q
	}
	goto p
a:
	return 0
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	Fn25474(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
h:
	o = 0
	d = o
	p = o
	q = n
r:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(F+d)))
	if e != 0 {
		goto s
	}
	f = q
t:
	r = p + 1
	if r < f {
		d = d + 4
		p = r
		q = f
		goto r
	}
	goto i
s:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	m.T0[H].(func(*base.Module, int32))(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = J
	goto t
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Fn25474(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto k
l:
	t = 0
	g = t
	u = t
	v = s
u:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(O+g)))
	if h != 0 {
		goto v
	}
	i = v
w:
	w = u + 1
	if w < i {
		g = g + 4
		u = w
		v = i
		goto u
	}
	goto m
v:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	m.T0[Q].(func(*base.Module, int32))(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = S
	goto w
n:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn25474(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var u, b, v, w, f, g, x, h, i, j, e, y, z, A, B, C int32
	var k, D, E, F, l, n, d, o, G, p, q, r, H, s, t, c int32
	var I, J int32
	_, _ = D, I
	u = m.G0
	b = u + -64
	m.G0 = b
	v = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	if l2|l3 < 0 {
		c = l2
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if f < 0 {
		goto d
	}
	g = f >> 5
e:
	if g < l2 {
		c = l2
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	h = int32(*(*int16)(unsafe.Add(a, uint32(l0)+96)))
	if h < 0 {
		goto f
	}
	i = h >> 5
g:
	if i < l3 {
		c = l2
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if j == 0 {
		goto c
	}
	e = Fn12170(m, j, 23917656, 23894368, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if e == 0 {
		goto c
	}
	if l4 != 0 {
		goto h
	}
	B = Fn23152(m, e, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	k = B
i:
	D = Fn26720(m, b, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if l < 0 {
		goto j
	}
	n = l >> 5
k:
	if n <= 0 {
		c = l2
		goto a
	}
	d = Fn24713(m, b, l0+92, l3)
	a = m.M
	o = Fn24713(m, b, l1, l2)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if p < 0 {
		goto l
	}
	q = p >> 5
m:
	r = Fn24713(m, b, l1, l2-q)
	a = m.M
	if base.B2i32(o == d)&base.B2i32(0 <= o|d) != 0 {
		c = l2
		goto a
	}
	if r != d {
		c = l2
		goto a
	}
	if r|d < 0 {
		c = l2
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if s < 0 {
		goto n
	}
	t = s >> 5
o:
	c = l2 - t
a:
	I = Fn26714(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	m.G0 = b - -64
	return c
d:
	g = w
	goto e
f:
	i = x
	goto g
b:
	return 0
h:
	z = Fn23154(m, e, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	k = z
	goto i
j:
	n = F
	goto k
l:
	q = G
	goto m
n:
	t = H
	goto o
}
func Fn25070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	a := m.M
	var o, p, q, r, s, b, t, u, v, w, e, f, x, y, z, A int32
	var B int32
	var g, i, j, k, l, n, c, d, h int64
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < o {
		h = 9223372036854775807
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 0
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	q = Fn24264(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	b = Fn24265(m, s, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	v = Fn24264(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b == -1 {
		goto h
	}
	g = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	switch e {
	case 0:
		j = g
		k = g
		goto i
	case 1:
		i = g
		goto j
	default:
	}
	i = base.I64_extend_i32_u(b << 16 & 16711680)
j:
	j = base.I64_extend_i32_u(int32(uint32(b)>>8)&255) << 32
	k = i
i:
	f = int32(uint32(b) >> 16)
	l = base.I64_extend_i32_u(f)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if x == 0 {
		goto c
	}
	if f == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	if uint32(b) < uint32(y) {
		goto k
	}
c:
	if f != 0 {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+281)))
	if z == 0 {
		goto d
	}
	c = 0
e:
	if c == 0 {
		goto g
	}
	d = c
f:
	if l1 != 0 {
		goto l
	}
m:
	if l2 == 0 {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	h = d
b:
	return h
a:
	return 0
h:
	d = 9223372036854775807
	goto f
d:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+281)) = uint8(B)
	if 2 < e {
		goto n
	}
	n = 0
o:
	c = j | (l<<48 | n) | k
	goto e
k:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+281)) = uint8(A)
	if 2 < e {
		d = l
		goto f
	}
	c = 0
	goto e
n:
	n = 65535
	goto o
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	goto m
}
func Fn25082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, f, u, v, b, g, c, h, d, e, i, j, k, l, n, o int32
	var w, p, q, x, y, z, A, B, r, s, C int32
	*(*int32)(unsafe.Add(a, uint32(l0)+1556)) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+1048))
	f = t + 32
	*(*int32)(unsafe.Add(a, uint32(l0)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+1536)) = l0
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u)+10)))
	if v == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g <= 0 {
		goto b
	}
	c = b
	h = f
d:
	d = 8
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if uint32((e-12593)&65535) < 30 {
		goto e
	}
	i = 3
f:
	if uint32((e-4352)&65535) < 95 {
		goto g
	}
	j = i
h:
	if uint32((e-12645)&65535) < 34 {
		goto i
	}
	k = j
j:
	l = h + k
	n = c + 2
	if uint32(n) < uint32(b+g<<1) {
		c = n
		h = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1540)) = l
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+1544)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)+3120))
	*(*int32)(unsafe.Add(a, uint32(l0)+1552)) = o
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < w {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+3124))
	if p == 0 {
		goto k
	}
	Fn25065(m, p, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	if r < 97 {
		goto c
	}
	s = Fn25472(m, r<<4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1536)) = s
	if s != 0 {
		goto c
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
c:
	return l0
e:
	i = d
	goto f
g:
	j = d
	goto h
i:
	k = d
	goto j
k:
	q = Fn25472(m, 288)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if q != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+3124)) = 0
	goto m
a:
	return 0
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+3120))
	z = Fn25064(m, q, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+3124)) = z
	goto l
}
func Fn25426(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, l, t, B, C, J, i, u, v, w, am, K, L, N, O int32
	var j, P, D, E, x, an, F, G, Q, H, b, k, ao, g, ap, aq int32
	var ar, R, S, T, as, U, y, z, d, e, V, W, X, c, at, Y int32
	var Z, f, au, av, aw, aa, ab, ac, ax, n, o, I, ad, ae, A, af int32
	var h, ag, ay, ah, ai, aj, ak, p, al, q int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == 0 {
		goto h
	}
	s = r + 1
	l = int32(uint32(l1)>>23)&256 + l1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= B {
		goto i
	}
	if 16 <= uint32(t) {
		goto j
	}
	E = t
	x = s
k:
	if E != 0 {
		goto l
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	F = an
	G = x + 1
m:
	Q = F + 1
	if 5 <= F {
		goto n
	}
	V = Q
	W = G
o:
	X = V + 1
	c = W
p:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if at == l {
		goto q
	}
	ae = c + 2
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(A) < 162 {
		h = ae
		goto e
	}
	if uint32(A) <= 215 {
		h = c + 3
		goto e
	}
	if uint32(A) <= 251 {
		h = c + 4
		goto e
	}
	af = 1
	h = ae + int32(uint32(A)>>(uint(af)%32))&af + 3
e:
	ag = X - 1
	if 2 < ag {
		X = ag
		c = h
		goto p
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ay == l {
		goto r
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = aj
s:
	p = ak
c:
	return p
h:
	return 0
b:
	return q
f:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = al
	q = al
	goto b
i:
	if t != l {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B - C
	if B != 0 {
		q = C
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if uint32(J) < 32 {
		q = C
		goto b
	}
	return J&1 ^ 3
j:
	i = t
	u = r
	v = s
t:
	w = i & 255
	if uint32(w) <= 31 {
		goto u
	}
	if i&1 != 0 {
		goto f
	}
	if uint32(w) < 162 {
		j = v
		goto g
	}
	if uint32(w) <= 215 {
		j = u + 2
		goto g
	}
	if uint32(w) <= 251 {
		j = u + 3
		goto g
	}
	O = 1
	j = v + int32(uint32(i)>>(uint(O)%32))&O + 3
g:
	P = j + 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 16 <= uint32(D) {
		i = D
		u = j
		v = P
		goto t
	}
	E = D
	x = P
	goto k
u:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if l != am {
		goto f
	}
	K = u + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i - 17
	L = 1
	if i&255 != 16 {
		q = L
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if uint32(N) < 32 {
		q = L
		goto b
	}
	return N&1 ^ 3
l:
	F = E
	G = x
	goto m
n:
	H = Q
	b = G
v:
	k = int32(uint32(H) >> 1)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if l < ao {
		goto w
	}
	U = b + 2
	y = H - k
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(z) < 192 {
		d = y
		e = U
		goto a
	}
	if uint32(z) <= 239 {
		d = y
		e = b + 3
		goto a
	}
	if uint32(z) <= 253 {
		d = y
		e = b + 4
		goto a
	}
	d = y
	e = U + z&1 + 3
a:
	if 5 < d {
		H = d
		b = e
		goto v
	}
	V = d
	W = e
	goto o
w:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(g) < 192 {
		goto x
	}
	if uint32(g) <= 239 {
		goto y
	}
	if uint32(g) <= 253 {
		goto z
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if g == 254 {
		d = k
		e = b + 5 + (S<<8 | T<<16 | R)
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	d = k
	e = b + 6 + (as | (S<<16 | T<<24 | R<<8))
	goto a
x:
	d = k
	e = b + 2 + g
	goto a
y:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	d = k
	e = ap | g<<8 + b - 49149
	goto a
z:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	d = k
	e = aq | (g<<16 | ar<<8) + b - 15728636
	goto a
q:
	Y = 1
	Z = c + Y
	f = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if f&Y != 0 {
		goto A
	}
	if uint32(f) <= 161 {
		goto B
	}
	if uint32(f) <= 215 {
		goto C
	}
	if uint32(f) <= 251 {
		goto D
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if f == 252 {
		goto E
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	n = ax | (ab<<16 | ac<<24 | aa<<8)
	o = c + 6
d:
	I = n + o
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if uint32(ad) < 32 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	p = ad&1 ^ 3
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	p = 2
	goto c
B:
	n = int32(uint32(f)>>1) - 16
	o = c + 2
	goto d
C:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	n = au + f<<7 - 20736
	o = c + 3
	goto d
D:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	n = av | (f<<15 + aw<<8) - 7077888
	o = c + 4
	goto d
E:
	n = ab<<8 | ac<<16 | aa
	o = c + 5
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	p = 1
	goto c
r:
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if uint32(ai) < 32 {
		ak = ah
		goto s
	}
	p = ai&1 ^ 3
	goto c
}
func Fn25708(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, C, n, D, o, p, E, F, G, c, j, H, I, d, J, q int32
	var K, r, s, k, t, u, L, l, v, w, N, x, O, y, P, e int32
	var f, Q, g, z, R, S, A, T, B, U, V, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if l1 < C {
		i = 1
		goto a
	}
	if uint32(l1) <= 65535 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+32))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(l1) <= 1114111 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = j
	f = P - 1
b:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(e+f<<1))))
	g = Q
f:
	z = g & 65535
	R = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	if uint32(z) < uint32(R) {
		i = 1
		goto a
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	if uint32(S) <= uint32(z) {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	B = T + g&65534
	U = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if U&128 == 0 {
		h = 1
		goto c
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(B-2))))
	h = base.B2i32(uint32(V) < 256)
c:
	i = h
a:
	return i
d:
	n = 1
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(D+int32(uint32(l1)>>8)))))
	if o == 0 {
		h = n
		goto c
	}
	if int32(1)<<(uint(int32(uint32(l1)>>5)&7)%32)&o == 0 {
		h = n
		goto c
	}
	if l1&64512 == 55296 {
		g = 1
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E+int32(uint32(l1)>>5)&134217726))))
	G = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = G
	f = F + l1&63
	goto b
e:
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if H <= l1 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if J != 0 {
		goto i
	}
	q = 2040
j:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(d+l1>>14<<1+q))))
	r = int32(*(*int16)(unsafe.Add(a, uint32(d+int32(uint32(l1)>>8)&62+K<<1))))
	s = r & 65535
	k = int32(uint32(l1) >> 4)
	t = k & 31
	if 0 <= r {
		goto k
	}
	l = 1
	v = 2
	w = d + s&32767<<(uint(l)%32) + k&24<<(uint(l)%32) + int32(uint32(t)>>(uint(v)%32))&6
	N = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	x = k & 7 << (uint(l) % 32)
	O = int32(*(*uint16)(unsafe.Add(a, uint32(w+x)+2)))
	y = N<<(uint(x+v)%32)&196608 | O
l:
	e = j
	f = y + l1&15
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = j
	f = I - 2
	goto b
i:
	q = 128
	goto j
k:
	u = 1
	L = int32(*(*uint16)(unsafe.Add(a, uint32(d+t<<(uint(u)%32)+s<<(uint(u)%32)))))
	y = L
	goto l
g:
	A = g & 65535
	i = base.B2i32(uint32(A) < 64513) | base.B2i32(A == 65024)
	goto a
}
func Fn25874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, y, z, c, A, d, e, o, b, p, g, B, h, j, C, D int32
	var q, E, F, r, G, H, s, I, k, t, u, l, n, v, J, K int32
	var w, x, i int32
	f = 0
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f < y {
		i = f
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	c = *(*int32)(unsafe.Add(a, uint32(z)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	d = *(*int32)(unsafe.Add(a, uint32(c+A<<2)))
	if l2 < d {
		goto b
	}
	e = d
c:
	if e <= 0 {
		i = d
		goto a
	}
	o = e & 3
	if 4 <= uint32(e) {
		goto d
	}
	t = f
e:
	u = t << 2
	l = l1 + u
	n = u + c + 4
	v = o
f:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	K = *(*int32)(unsafe.Add(a, uint32(n+J<<2)))
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	w = 4
	x = v - 1
	if x != 0 {
		l = l + w
		n = n + w
		v = x
		goto f
	}
	i = d
a:
	return i
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	e = l2
	goto c
d:
	b = 0
	p = f
g:
	g = l1 + b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	h = 2
	j = 4
	C = *(*int32)(unsafe.Add(a, uint32(c+(b+B<<(uint(h)%32))+j)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	q = 8
	E = *(*int32)(unsafe.Add(a, uint32(c+(b+D<<(uint(h)%32))+q)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	r = 12
	G = *(*int32)(unsafe.Add(a, uint32(c+(b+F<<(uint(h)%32))+r)))
	*(*int32)(unsafe.Add(a, uint32(g+q))) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	s = 16
	I = *(*int32)(unsafe.Add(a, uint32(c+(b+H<<(uint(h)%32))+s)))
	*(*int32)(unsafe.Add(a, uint32(g+r))) = I
	k = p + j
	if e&2147483644 != k {
		b = b + s
		p = k
		goto g
	}
	if o == 0 {
		i = d
		goto a
	}
	t = k
	goto e
}
func Fn26195(m *base.Module, l0 int32) {
	a := m.M
	var e, k, b, f, d, l, n, o, g, c, p, q, r, s, t, h int32
	var u, i, v, j, w, x, y, z int32
	var A, B, C, D, E, F int64
	e = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l0 == e {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f != 17890 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 17891 {
		goto f
	}
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	h = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if h != 0 {
		goto h
	}
i:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i != l0+108 {
		goto j
	}
k:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if w != 0 {
		goto l
	}
c:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if y != 0 {
		goto b
	}
	Fn25474(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
d:
	A = *(*int64)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	B = *(*int64)(unsafe.Add(a, _consts[165]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, _consts[166]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.T0[f].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, n, b, d, d, 4, b+28)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto e
	}
a:
	return
f:
	D = *(*int64)(unsafe.Add(a, _consts[167]))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	p = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	E = *(*int64)(unsafe.Add(a, _consts[169]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, _consts[170]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, q, b, c, c, c, 4, b+28)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto g
h:
	m.T0[h].(func(*base.Module, int32))(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto i
j:
	Fn25474(m, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto k
l:
	Fn26224(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn26251(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, k, c, v, h, d, w, x, D, l, n, E, y, o, g int32
	var i, p, z, q, F, A, G, r, s, b, e, f, B, C, j, H int32
	t = 0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u == t {
		j = l0
		goto b
	}
	k = l1
	c = u
	v = t
	h = l0
h:
	d = k + 1
	if base.I32_extend8_s(c) < 0 {
		goto d
	}
	w = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c&255)+uint32(_consts[171]))))
	switch x {
	case 0:
		goto d
	case 1:
		goto i
	case 2:
		b = d
		e = c
		f = w
		goto a
	default:
	}
	b = d
	e = x
	f = 0
a:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(e)
	B = h + 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if C != 0 {
		k = b
		c = C
		v = f
		h = B
		goto h
	}
	j = B
b:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(H)
	return l0
c:
	b = g
	e = i
	f = s
	goto a
j:
	s = 1
	goto c
e:
	if o&255 == 0 {
		j = h
		goto b
	}
	g = k + 2
	i = o
k:
	if base.I32_extend8_s(i) < 0 {
		goto f
	}
	p = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i&255)+uint32(_consts[171]))))
	switch z {
	case 0:
		goto f
	case 1:
		goto l
	case 2:
		goto j
	default:
		b = g
		e = z
		f = p
		goto a
	}
i:
	if v&255 != 0 {
		b = d
		e = c
		f = w
		goto a
	}
	l = 0
	n = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if n < l {
		b = d
		e = c
		f = l
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[171]))))
	y = 1
	if uint32(y) < uint32((E-y)&255) {
		b = d
		e = c
		f = l
		goto a
	}
	o = n
	goto e
d:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	o = D
	goto e
m:
	j = h
	goto b
g:
	if r&255 != 0 {
		g = g + 1
		i = r
		goto k
	}
	goto m
f:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	r = G
	goto g
l:
	q = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if q < 0 {
		s = p
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[171]))))
	A = 1
	if uint32((F-A)&255) <= uint32(A) {
		r = q
		goto g
	}
	s = p
	goto c
}
func Fn26408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var n, c, o, b, f, p, q, g, r, s, d, t, u, v, w, x int32
	var y, h, e, z, i, A, B, j, C, D, k, E int32
	var F, G, l int64
	_, _ = w, A
	n = l5
	c = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = c
	f = 40
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = f
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = f
	*(*uint16)(unsafe.Add(a, uint32(l0)+88)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+144)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l0 + 33
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = l0 + 89
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = l0 + 145
	if l1 != 0 {
		goto b
	}
	p = Fn25792(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = p
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if l2 != 0 {
		goto d
	}
e:
	y = Fn28022(m, l3)
	a = m.M
	h = Fn28010(m, l3, 47, y+1)
	a = m.M
	if h != 0 {
		goto f
	}
	e = l3
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	z = Fn28022(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	if e != l3 {
		goto h
	}
	j = l0
i:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	if l4 != 0 {
		goto j
	}
	k = 9357320
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	E = Fn28022(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	G = *(*int64)(unsafe.Add(a, uint32(b)))
	l = G
k:
	*(*uint8)(unsafe.Add(a, uint32(l0)+192)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = l
	m.G0 = b + 16
	return l0
b:
	g = l1
	goto c
a:
	return 0
d:
	r = Fn25467(m, l0+136, 47, l6)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = b + 8
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	if l2 == 0 {
		goto l
	}
	t = Fn28022(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
m:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = Fn25464(m, r, u, v, l6)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto m
f:
	e = h + 1
	goto g
h:
	i = l0 + 24
	A = Fn25464(m, i, l3, e-l3, l6)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = i
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	if l4 == 0 {
		goto n
	}
	D = Fn28022(m, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
o:
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	l = F
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto o
}
func Fn26455(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, x, y, z, q, h, r, i, f, c, j, k, l, g, A int32
	var s, B, C, D, n, d, e, t, E, o, u, p, v, F int32
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	y = m.T0[x].(func(*base.Module, int32) int32)(m, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = y & 2147483647
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = base.I32_rem_s(h^67108864, r)
	f = i
	c = -1
	j = r
	k = 0
d:
	l = q + f*12
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	if h == g {
		goto e
	}
	if 0 <= g {
		d = c
		e = j
		goto b
	}
	if c < 0 {
		goto f
	}
	n = c
g:
	if g == -2147483647 {
		p = n
		goto c
	}
	d = n
	e = j
b:
	if k == 0 {
		goto h
	}
	o = k
i:
	u = base.I32_rem_s(f+o, e)
	if u != i {
		f = u
		c = d
		j = e
		k = o
		goto d
	}
	if 0 <= d {
		p = d
		goto c
	}
	if g != -2147483647 {
		goto j
	}
	p = i
c:
	v = q + p*12
k:
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	m.G0 = b + 32
	return int32(uint32(F^-1) >> 31)
a:
	return 0
j:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, b+12, b+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		v = l
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = c
	e = D
	goto b
f:
	n = f
	goto g
h:
	t = 1
	E = base.I32_rem_s(h, e-t)
	o = E + t
	goto i
}
func Fn26514(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, v, b, w, x, f, y, l, g, c, z, h, A, n, o, d int32
	var B, p, i, q, r, j, C, s, t, u, D, e, E, F, G int32
	var H int64
	k = 0
	v = m.G0
	b = v - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	if l0 == k {
		goto e
	}
	f = l0
f:
	y = Fn28022(m, f)
	a = m.M
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 29
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(l)
	g = b + 80
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(g))) = 23950596
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	H = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	c = 0
	Fn26497(m, b+8, g, c, c, c, c, b+76)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	h = 9357320
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 0 < A {
		e = h
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o = 9005865
	d = 24300292
g:
	B = Fn28015(m, n, o)
	a = m.M
	if B == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	i = d + 4
	if p != 0 {
		o = p
		d = i
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if q == 0 {
		e = h
		goto a
	}
	r = q
	j = i
i:
	C = Fn28015(m, n, r)
	a = m.M
	if C == 0 {
		u = j
		goto c
	}
	s = j + 4
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 0 {
		r = t
		j = s
		goto i
	}
	e = h
a:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if E != 0 {
		goto j
	}
d:
	m.G0 = b + 96
	return e
e:
	w = Fn25585(m)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		f = w
		goto f
	}
b:
	return 0
c:
	D = *(*int32)(unsafe.Add(a, uint32((u-24300288)<<14>>16<<2)+uint32(_consts[172])))
	e = D
	goto a
h:
	u = d - 4
	goto c
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn25474(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn26587(m *base.Module, l0 int32) {
	a := m.M
	var K, L, N, O, o, P, p, q, r, s, e, c, t, u, v, w int32
	var x, Q, y, f, l, R, z, g, A, B, C, D, S, E, h, n int32
	var T, F, i, d, j, G, U, V, W, X, Y, Z, b, aa, ab, ac int32
	var H, ad, ae, af, ag, ah, I, k, J, ai int32
	var aj int64
	K = m.G0
	m.G0 = K - 32
	L = m.G0
	if L < 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = base.I32_div_s(o*P, int32(100))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if q < p {
		goto h
	}
	r = q
i:
	s = O - (o + r)
	if s <= 0 {
		goto a
	}
	e = l0 + 8
	c = s
	t = 10
j:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = v + 1
	x = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if x <= w {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	y = 12
	f = Q + v*y + y
	l = w
l:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 <= R {
		goto m
	}
	z = l + 1
	if z < x {
		f = f + 12
		l = z
		goto l
	}
	g = 0
d:
	if g == 0 {
		goto n
	}
	d = g
o:
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if U == 0 {
		goto p
	}
q:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if W != 0 {
		goto r
	}
	b = j
s:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn26454(m, aa, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = ac - 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	if H != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad - 1
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ae == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
b:
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aj + 1
	I = c - 1
	if I == 0 {
		goto a
	}
	k = I
c:
	J = t - 1
	if J != 0 {
		c = k
		t = J
		goto j
	}
a:
	ai = m.G0
	m.G0 = ai + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r = p
	goto i
k:
	g = 0
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	g = f
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = B + 1
	D = *(*int32)(unsafe.Add(a, uint32(A)+28))
	if D <= C {
		goto u
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	E = 12
	h = S + B*E + E
	n = C
v:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 <= T {
		goto w
	}
	F = n + 1
	if F < D {
		h = h + 12
		n = F
		goto v
	}
	i = 0
f:
	if i == 0 {
		goto a
	}
	d = i
	goto o
u:
	i = 0
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	i = h
	goto f
p:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == V {
		k = c
		goto c
	}
	goto q
r:
	X = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if X != 1 {
		k = c
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if Y != 0 {
		k = c
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = Z
	goto s
e:
	return
t:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	m.T0[ag].(func(*base.Module, int32))(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn26694(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, z, j, e, A, k, f, l, B, n, o, p, q, C, D int32
	var E, g, c, F, r, s, t, G, H, h, I, i, d, J, u, v int32
	var w, K, L, x, N, O, P, Q int32
	_, _, _ = C, N, P
	y = m.G0
	b = y - 80
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if j < 0 {
		goto b
	}
	e = j >> 5
c:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if k < 0 {
		goto d
	}
	f = k >> 5
e:
	l = e + f
	*(*int32)(unsafe.Add(a, uint32(b+76))) = l
	if base.B2i32(f < 0)^base.B2i32(l < e) != 0 {
		goto f
	}
	n = 2147483647
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o != n {
		goto g
	}
	q = n
h:
	C = Fn26698(m, b+12, q, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if g < 0 {
		goto i
	}
	c = g >> 5
j:
	if c != 0 {
		goto k
	}
	h = b + 12
l:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if i < 0 {
		goto m
	}
	d = i >> 5
n:
	if d != 0 {
		goto o
	}
	x = h
p:
	N = Fn26707(m, l0, x)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn26714(m, b+12)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
q:
	m.G0 = b + 80
	return
b:
	e = z
	goto c
d:
	f = A
	goto e
f:
	B = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(B)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	goto q
g:
	p = o + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	q = p
	goto h
a:
	return
i:
	c = E
	goto j
k:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g&2 != 0 {
		goto r
	}
	r = F
s:
	s = 0
	if s < c {
		goto t
	}
	t = s
u:
	G = Fn26695(m, b+12, r, c&(c>>31), t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = G
	goto l
r:
	r = l1 + 6
	goto s
t:
	t = c
	goto u
m:
	d = I
	goto n
o:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if i&2 != 0 {
		goto v
	}
	u = J
w:
	v = 0
	if v < d {
		goto x
	}
	w = v
y:
	K = Fn26695(m, h, u, d&(d>>31), w)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	x = K
	goto p
v:
	u = l2 + 6
	goto w
x:
	w = d
	goto y
}
func Fn26798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, d, p, q, r, e, f, g, h, s, i, j, t, k, l int32
	var u, v, b, w, c int32
	if 55296 <= uint32(l1) {
		goto c
	}
	e = 1
	f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[173]))))
	g = 31
	h = l1 & g
	s = int32(*(*uint16)(unsafe.Add(a, uint32(f<<3+h<<(uint(e)%32))+uint32(_consts[173]))))
	if s&g == 12 {
		c = e
		goto a
	}
	b = f<<2 + h
b:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[173]))))
	c = int32(base.Ui32(int32(-323586)) >> (uint(w) % 32))
a:
	return c & 1
d:
	if uint32(l1) < 56320 {
		goto e
	}
	i = 0
f:
	j = int32(uint32(l1)>>4)&268435454 + i
	t = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[173]))))
	k = 31
	l = l1 & k
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<3+l<<1)+uint32(_consts[173]))))
	if u&k == 12 {
		c = 1
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[173]))))
	b = v<<2 + l
	goto b
c:
	if uint32(l1) < 65536 {
		goto d
	}
	if uint32(l1) <= 1114111 {
		goto g
	}
	d = 4756
h:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[173]))))
	if p&31 == 12 {
		c = 1
		goto a
	}
	if 1114111 < uint32(l1) {
		b = 4756
		goto b
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[174]))))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+q<<1)+uint32(_consts[173]))))
	b = l1&31 + r<<2
	goto b
g:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[174]))))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+n<<1)+uint32(_consts[173]))))
	d = l1&31 + o<<2
	goto h
e:
	i = 640
	goto f
}
func Fn26866(m *base.Module) int32 {
	a := m.M
	var H, c, I, J, K, p, q, r, s, t, L, u, d, i, N, v int32
	var e, j, w, b, O, P, Q, R, k, S, x, T, l, U, y, f int32
	var z, V, W, n, A, B, C, D, E, X, F, g, o, Y, G, h int32
	var Z, aa, ab int32
	H = m.G0
	c = H - 16
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, _consts[175]))
	if I != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, _consts[176])) = 0
	m.G0 = c + 16
	return 1
f:
	Fn26561(m, 25711268)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[175]))
	if K == 0 {
		goto b
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	p = *(*int32)(unsafe.Add(a, _consts[175]))
	q = c + 12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = r + 1
	t = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if t <= s {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	u = 12
	d = L + r*u + u
	i = s
j:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 <= N {
		goto k
	}
	v = i + 1
	if v < t {
		d = d + 12
		i = v
		goto j
	}
	e = 0
c:
	if e == 0 {
		goto b
	}
	j = e
	w = 0
l:
	b = *(*int32)(unsafe.Add(a, uint32(j)+4))
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O == 0 {
		goto m
	}
	n = w
n:
	A = *(*int32)(unsafe.Add(a, _consts[175]))
	B = c + 12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = C + 1
	E = *(*int32)(unsafe.Add(a, uint32(A)+28))
	if E <= D {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	F = 12
	g = X + C*F + F
	o = D
p:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 <= Y {
		goto q
	}
	G = o + 1
	if G < E {
		g = g + 12
		o = G
		goto p
	}
	h = 0
d:
	if h != 0 {
		j = h
		w = n
		goto l
	}
	if n&255 != 0 {
		goto h
	}
b:
	Z = *(*int32)(unsafe.Add(a, _consts[177]))
	Fn27846(m, Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, _consts[175]))
	Fn26438(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		*(*int32)(unsafe.Add(a, _consts[175])) = 0
		goto g
	}
a:
	return 0
i:
	e = 0
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	e = d
	goto c
m:
	P = *(*int32)(unsafe.Add(a, _consts[175]))
	Fn26454(m, P, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn26886(m, b+20)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == 0 {
		goto e
	}
	if k == b+60 {
		goto e
	}
	Fn25474(m, k)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if x != 0 {
		goto r
	}
s:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l != 0 {
		goto t
	}
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if y != 0 {
		goto v
	}
w:
	Fn25474(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	n = 1
	goto n
r:
	Fn25474(m, x)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto s
t:
	U = *(*int32)(unsafe.Add(a, uint32(l)+64))
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = U - 1
	goto u
v:
	f = y
x:
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if z != 0 {
		f = z
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = V - 1
	goto w
o:
	h = 0
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(B))) = o
	h = g
	goto d
}
func Fn26897(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, C, l, b, D, E, n, o, p, q, r, F, G, s, t, u int32
	var v, H, I, w, x, y, j, k, z, c, d, e, f, g, h int32
	var A, B int64
	i = 0
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i < C {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l & 268435455
	switch int32(uint32(l)>>28) - 2 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	return
b:
	c = 0
	d = c
	e = c
	f = c
	g = c
	h = i
	goto a
g:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	w = 2
	x = I + b<<(uint(w)%32)
	y = x + w
	j = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	k = 1
	z = 0
	d = z
	e = j
	f = z
	g = y + j<<(uint(k)%32) + (j^-1)&k<<(uint(k)%32)
	h = y
	goto a
e:
	if b == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	s = 2
	t = G + b<<(uint(s)%32)
	u = t + 4
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	e = v
	f = 0
	g = u + v<<(uint(s)%32)
	h = i
	goto a
f:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	n = 1
	o = E + b<<(uint(n)%32)
	p = o + 2
	q = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	r = 0
	d = r
	e = q
	f = p + q<<(uint(n)%32)
	g = r
	h = p
	goto a
d:
	if b != 0 {
		goto g
	}
	goto b
	goto b
}
func Fn26933(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, j, k, l, v, c, n, o, h, p, d, q, e, r, s, i int32
	var t, f, u, b int32
	g = l1
	if g < 0 {
		goto c
	}
	if g != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = int32(*(*int8)(unsafe.Add(a, uint32(l0)+24)))
	if 0 <= v {
		e = l
		goto b
	}
	c = l
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c <= n {
		goto f
	}
	o = 1
	h = c - o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(p+h<<(uint(o)%32)))))
	if h <= n {
		b = d
		goto a
	}
	if d&64512 != 56320 {
		b = d
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p+c<<1-4))))
	if q&64512 != 55296 {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c - 2
	return d + q<<10 - 56613888
a:
	return b
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r <= e {
		goto g
	}
	s = 1
	i = e + s
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(t+e<<(uint(s)%32)))))
	if f&64512 != 55296 {
		b = f
		goto a
	}
	if r == i {
		b = f
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t+i<<1))))
	if u&64512 != 56320 {
		b = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + 2
	b = f<<10 + u - 56613888
	goto a
c:
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(g)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	c = j
	goto e
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(g)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	e = k
	goto b
f:
	return -1
g:
	return -1
}
func Fn27014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, g, h, i, o, j, p, q, r int64
	var b, z, A, B, C, D, s, t, c, E, d, e, f, F, u, G int32
	var v, H, w, I, x, k, l, J, y, K, L int32
	n = 0
	b = Fn27000(m, l0, l1, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < A {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	g = m.T0[C].(func(*base.Module, int32) int64)(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	t = base.I32_wrap_i64(g)
	c = Fn25472(m, t<<1+2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	h = base.I64_extend32_s(g)
	if h <= 0 {
		goto c
	}
	i = g & 3
	if 4 <= uint64(h) {
		goto e
	}
	p = n
f:
	x = base.I32_wrap_i64(p) << 1
	k = x + c
	l = s + x
	q = i
g:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(J)
	y = 2
	r = q - 1
	if r != 0 {
		k = k + y
		l = l + y
		q = r
		goto g
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	K = 0
	*(*uint16)(unsafe.Add(a, uint32(c+t<<1))) = uint16(K)
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L | 32
b:
	return b
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	return b
e:
	d = 0
	o = n
h:
	e = c + d
	f = d + s
	F = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(F)
	u = 2
	G = int32(*(*uint16)(unsafe.Add(a, uint32(f+u))))
	*(*uint16)(unsafe.Add(a, uint32(e+u))) = uint16(G)
	v = 4
	H = int32(*(*uint16)(unsafe.Add(a, uint32(f+v))))
	*(*uint16)(unsafe.Add(a, uint32(e+v))) = uint16(H)
	w = 6
	I = int32(*(*uint16)(unsafe.Add(a, uint32(f+w))))
	*(*uint16)(unsafe.Add(a, uint32(e+w))) = uint16(I)
	j = o + 4
	if h-i != j {
		d = d + 8
		o = j
		goto h
	}
	if i == 0 {
		goto c
	}
	p = j
	goto f
}
func Fn27151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, t, d, u, v, w, x, y, g, j, k, z, A, b, B, l int32
	var n, C, D, E, o, F, G, e, H, I, J, K, p, L, N, q int32
	var O, r, P, h, i, Q, R, S, s, T, c int32
	f = 0
	t = m.G0
	d = t - 16
	m.G0 = d
	u = Fn27152(m, l0, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		c = f
		goto b
	}
	if l1 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if x != 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if g == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = A
	b = g
h:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	B = 81
	l = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	n = l + 5
	C = Fn27214(m, n, l0)
	a = m.M
	if C != 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	*(*uint8)(unsafe.Add(a, uint32(D+E))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+664)) = l + 1
	o = 0
j:
	if o < 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	G = Fn28022(m, l1)
	a = m.M
	e = G + 1
	H = Fn27214(m, F+e, l0)
	a = m.M
	if H != 0 {
		goto k
	}
	if e != 0 {
		goto l
	}
m:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = K + e
	p = 0
n:
	if p < 0 {
		goto c
	}
	L = Fn27224(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto o
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q != 0 {
		goto p
	}
q:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = b
	c = 0
b:
	m.G0 = d + 16
	return c
a:
	return 0
e:
	Fn27228(m, l0, 8599291, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8399506
	Fn27228(m, l0, 8854617, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = f
	goto b
g:
	j = Fn28044(m, 12)
	a = m.M
	if j != 0 {
		b = j
		goto h
	}
	k = 0
	Fn27228(m, l0, 8397351, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = k
	goto b
o:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	P = Fn28022(m, l1)
	a = m.M
	h = P + 1
	i = Fn28044(m, h)
	a = m.M
	if i == r {
		goto d
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, i, l1, h)
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	Q = Fn27229(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if 0 <= Q {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s != 0 {
		goto t
	}
u:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	goto r
i:
	o = -1
	goto j
k:
	p = -1
	goto n
l:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	base.MemoryCopy(m, I+J, l1, e)
	goto m
p:
	Fn28045(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto q
s:
	Fn27153(m, l0, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = 1
	goto b
t:
	Fn28045(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto u
}
func Fn27236(m *base.Module, l0 int32) int32 {
	a := m.M
	var aS, q, B, aT, aU, g, U, V, r, W, l, aV, X, aW, C, Y int32
	var aX, D, b, Z, aY, aZ, a0, aa, ab, s, ac, n, a1, ad, a2, E int32
	var ae, a3, a4, c, af, a5, a6, h, a7, ag, ah, F, ai, aj, G, ak int32
	var al, am, H, an, e, i, t, ao, ap, aq, I, ar, as, J, u, at int32
	var K, v, w, L, au, av, aw, ax, o, p, d, a8, ay, az, N, aA int32
	var aB, O, aC, aD, aE, P, aF, f, j, x, aG, aH, aI, Q, aJ, aK int32
	var R, y, aL, S, z, A, T, aM, aN, aO, aP, a9, aQ, k, aR int32
	aS = m.G0
	q = aS - 16
	m.G0 = q
	B = -1
	aT = Fn27219(m, q+12, 4, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		k = B
		goto b
	}
	g = l0 + 740
	U = -1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	if V <= r {
		C = U
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	l = 0
l:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l+(W+r)))))
	if aV != 0 {
		goto m
	}
	Fn27256(m, g)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	Fn27261(m, g, W+aW, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = l + r + 1
	C = 0
g:
	if C != 0 {
		k = B
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = Fn28022(m, Y)
	a = m.M
	D = aX + 1
	b = Fn28044(m, D)
	a = m.M
	if b == 0 {
		goto h
	}
	if D == 0 {
		goto h
	}
	base.MemoryCopy(m, b, Y, D)
h:
	if b == 0 {
		goto n
	}
	aa = -1
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	if ab <= s {
		E = aa
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	n = 0
o:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(n+(ac+s)))))
	if a1 != 0 {
		goto p
	}
	Fn27256(m, g)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	Fn27261(m, g, ac+a2, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = n + s + 1
	E = 0
i:
	if E != 0 {
		goto q
	}
	ae = Fn28022(m, b)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	a4 = Fn28022(m, a3)
	a = m.M
	c = Fn28044(m, ae+a4+18)
	a = m.M
	if c == 0 {
		goto r
	}
	h = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if (b^h)&3 != 0 {
		goto s
	}
	if b&3 == 0 {
		e = b
		i = h
		goto e
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ag)
	if ag == 0 {
		goto c
	}
	ah = c + 17
	F = b + 1
	if F&3 == 0 {
		goto t
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(ai)
	if ai == 0 {
		goto c
	}
	aj = c + 18
	G = b + 2
	if G&3 == 0 {
		goto u
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(ak)
	if ak == 0 {
		goto c
	}
	al = 3
	am = c + 19
	H = b + al
	if H&al == 0 {
		goto v
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(an)
	if an == 0 {
		goto c
	}
	e = b + 4
	i = c + 20
e:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = -2139062144
	if (16843008-t|t)&ao != ao {
		K = e
		v = t
		w = i
		goto j
	}
	ap = e
	aq = t
	I = i
w:
	*(*int32)(unsafe.Add(a, uint32(I))) = aq
	ar = 4
	as = I + ar
	J = ap + ar
	u = *(*int32)(unsafe.Add(a, uint32(J)))
	at = -2139062144
	if (16843008-u|u)&at == at {
		ap = J
		aq = u
		I = as
		goto w
	}
	K = J
	v = u
	w = as
j:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(v)
	if v&255 == 0 {
		goto c
	}
	L = K + 1
	au = w
x:
	av = 1
	aw = au + av
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(ax)
	if ax != 0 {
		L = L + av
		au = aw
		goto x
	}
c:
	o = h + ae
	p = o + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+740))
	if (d^p)&3 != 0 {
		goto y
	}
	if d&3 == 0 {
		f = d
		j = p
		goto f
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ay)
	if ay == 0 {
		goto d
	}
	az = o + 2
	N = d + 1
	if N&3 == 0 {
		goto z
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(aA)
	if aA == 0 {
		goto d
	}
	aR = 3
	aB = o + aR
	O = d + 2
	if O&aR == 0 {
		goto A
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(aC)
	if aC == 0 {
		goto d
	}
	aD = 3
	aE = o + 4
	P = d + aD
	if P&aD == 0 {
		goto B
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(aF)
	if aF == 0 {
		goto d
	}
	f = d + 4
	j = o + 5
f:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = -2139062144
	if (16843008-x|x)&aG != aG {
		S = f
		z = x
		A = j
		goto k
	}
	aH = f
	aI = x
	Q = j
C:
	*(*int32)(unsafe.Add(a, uint32(Q))) = aI
	aJ = 4
	aK = Q + aJ
	R = aH + aJ
	y = *(*int32)(unsafe.Add(a, uint32(R)))
	aL = -2139062144
	if (16843008-y|y)&aL == aL {
		aH = R
		aI = y
		Q = aK
		goto C
	}
	S = R
	z = y
	A = aK
k:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(z)
	if z&255 == 0 {
		goto d
	}
	T = S + 1
	aM = A
D:
	aN = 1
	aO = aM + aN
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(aP)
	if aP != 0 {
		T = T + aN
		aM = aO
		goto D
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a9
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if aQ != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = c
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = c
	Fn28045(m, b)
	a = m.M
	k = 0
b:
	m.G0 = q + 16
	return k
a:
	return 0
m:
	X = l + 1
	if V-r != X {
		l = X
		goto l
	}
	C = U
	goto g
n:
	Z = 0
	Fn27228(m, l0, 8397351, Z)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn27148(m, l0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 2
	Fn27109(m, l0, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 1
	k = Z
	goto b
p:
	ad = n + 1
	if ab-s != ad {
		n = ad
		goto o
	}
	E = aa
	goto i
q:
	Fn28045(m, b)
	a = m.M
	k = B
	goto b
r:
	Fn28045(m, b)
	a = m.M
	af = 0
	Fn27228(m, l0, 8397351, af)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn27240(m, l0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	k = af
	goto b
s:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	K = b
	v = a7
	w = h
	goto j
t:
	e = F
	i = ah
	goto e
u:
	e = G
	i = aj
	goto e
v:
	e = H
	i = am
	goto e
y:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	S = d
	z = a8
	A = p
	goto k
z:
	f = N
	j = az
	goto f
A:
	f = O
	j = aB
	goto f
B:
	f = P
	j = aE
	goto f
E:
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = c
	goto F
}
func Fn27284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, j, c, f, o, d, i, p, q, r, s, e, b, g, k, l int32
	var t, u, v, n, w int32
	if 0 < l1 {
		goto b
	}
	l = l2
c:
	return l - l2
a:
	if l3 != 0 {
		goto d
	}
e:
	return -1
f:
	if l3 < b-l2+4 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>18))+uint32(_consts[178]))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(t)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>12)&63)+uint32(_consts[178]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(u)
	if g == 0 {
		goto g
	}
	n = 61
h:
	w = 61
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(n)
	return b + 4 - l2
b:
	h = l0
	j = 0
	c = l2
	f = 2
i:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	d = int32(int64(o<<(uint(f<<3)%32)) | int64(j))
	if 0 < f {
		goto j
	}
	if l3 < c+(4-l2) {
		goto a
	}
	i = 63
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d&i)+uint32(_consts[178]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(p)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>18))+uint32(_consts[178]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&i)+uint32(_consts[178]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>12)&i)+uint32(_consts[178]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(s)
	e = 0
	b = c + 4
	g = 2
k:
	k = h + 1
	if uint32(k) < uint32(l0+l1) {
		h = k
		j = e
		c = b
		f = g
		goto i
	}
	if g != 2 {
		goto f
	}
	l = b
	goto c
j:
	e = d
	b = c
	g = f - 1
	goto k
g:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>6)&63)+uint32(_consts[178]))))
	n = v
	goto h
d:
	base.MemoryFill(m, l2, int32(0), l3)
	goto e
}
func Fn27299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, j, c, k, d, v, f, b, w, x, y, z, A, B, C, h int32
	var g, l, n, D, E, o, F, G, p, q, r, s, t, u, H, i int32
	e = Fn28022(m, l0)
	a = m.M
	j = e + l2
	c = Fn28044(m, j+1)
	a = m.M
	if c == 0 {
		goto d
	}
	if e != 0 {
		goto e
	}
f:
	if l2 != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3499117
	k = l3 + 3
	d = 0
	v = m.G0
	f = v - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l4))) = d
	b = Fn27358(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b == 0 {
		goto i
	}
	x = Fn27359(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x < 0 {
		goto b
	}
	z = Fn27360(m, b, c, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 0 {
		goto b
	}
	B = Fn27361(m, b, f, 16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B < 0 {
		goto b
	}
	h = d
	g = k
j:
	l = 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f+h))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n&15)+uint32(_consts[179]))))
	*(*uint8)(unsafe.Add(a, uint32(g+l))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>4))+uint32(_consts[179]))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(E)
	o = h + l
	if o != 16 {
		h = o
		g = g + 2
		goto j
	}
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+32)) = uint8(F)
	Fn27362(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 1
c:
	m.G0 = f + 16
	Fn28045(m, c)
	a = m.M
	return i
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8397351
	return 0
e:
	base.MemoryCopy(m, c, l0, e)
	goto f
g:
	base.MemoryCopy(m, e+c, l1, l2)
	goto h
a:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8397351
	i = d
	goto c
b:
	if b == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p != 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q == 1 {
		goto m
	}
	r = 8511979
n:
	if q == 2 {
		goto o
	}
	s = r
p:
	t = s
q:
	u = t
r:
	*(*int32)(unsafe.Add(a, uint32(l4))) = u
	Fn27362(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	i = d
	goto c
k:
	u = 8397351
	goto r
l:
	t = p
	goto q
m:
	r = 8712135
	goto n
o:
	s = 8806031
	goto p
}
func Fn27672(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, d, o, C, i, D, E, F, G, p, H, e, I, f, J int32
	var q, K, c, r, L, j, N, O, P, Q, s int32
	var R, t, u, k, g, S, v, w, T, x, U, V, W, X, Y, Z int64
	var y, z, l, h, aa, A, B, ab int64
	_ = I
	n = 0
	b = Fn27673(m, n, 0, l1)
	a = m.M
	if b == n {
		goto a
	}
	d = Fn28044(m, 56)
	a = m.M
	if d == 0 {
		goto c
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b
	H = m.G0
	e = H - 16
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	x = 1000000000
	I = Fn27780(m, p, x, e+8)
	a = m.M
	U = *(*int64)(unsafe.Add(a, uint32(e)+8))
	V = base.I64_div_u_s(U, x)
	m.G0 = e + 16
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = V
	f = d + 24
	if l0 != 0 {
		goto d
	}
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	q = Fn27701(m, 18418, d, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	if q != 0 {
		s = q
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if c != 0 {
		goto h
	}
i:
	Fn28045(m, d)
	a = m.M
a:
	s = 0
g:
	return s
c:
	if l1 != 0 {
		goto j
	}
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if o == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = 0
	t = *(*int64)(unsafe.Add(a, uint32(b)+24))
	u = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if uint64(u) < uint64(t) {
		goto m
	}
	k = u
n:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	g = k
o:
	S = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(g) < uint64(S) {
		goto p
	}
q:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn28045(m, F)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn28045(m, G)
	a = m.M
	Fn28045(m, b)
	a = m.M
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = 14
	goto k
l:
	R = *(*int64)(unsafe.Add(a, uint32(b)+24))
	g = R
	goto o
m:
	k = t
	goto n
p:
	i = base.I32_wrap_i64(g) << 4
	v = g
r:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(D+i)))
	Fn28045(m, E)
	a = m.M
	w = v + 1
	T = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(w) < uint64(T) {
		i = i + 16
		v = w
		goto r
	}
	goto q
d:
	W = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(f))) = Y
	goto e
f:
	return 0
h:
	r = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if r == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(L)+32)) = 0
	y = *(*int64)(unsafe.Add(a, uint32(c)+24))
	z = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if uint64(z) < uint64(y) {
		goto t
	}
	l = z
u:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	h = l
v:
	aa = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(h) < uint64(aa) {
		goto w
	}
b:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn28045(m, P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn28045(m, Q)
	a = m.M
	Fn28045(m, c)
	a = m.M
	goto i
s:
	Z = *(*int64)(unsafe.Add(a, uint32(c)+24))
	h = Z
	goto v
t:
	l = y
	goto u
w:
	A = h
	j = base.I32_wrap_i64(h) << 4
x:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(N+j)))
	Fn28045(m, O)
	a = m.M
	B = A + 1
	ab = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(B) < uint64(ab) {
		A = B
		j = j + 16
		goto x
	}
	goto b
	goto b
}
func Fn27712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) {
	a := m.M
	var C, b, c, d, e, f, D, g, h, E, F, i, j, k, G, l int32
	var H, I, n, o, J, K, p, L, N, q, r, O, P, s, t, u int32
	var Q, v, R, S, w, x, T, U, y, z int32
	var A, B int64
	C = m.G0
	b = C - 16
	m.G0 = b
	if l3 != 0 {
		c = l2
		A = l3
		d = l1
		for {
			e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
			if l1 != 0 {
				f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				D = *(*int32)(unsafe.Add(a, uint32(l0)))
				*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(e)
				g = b + 14
				if g == 0 {
					i = 0
				} else {
					h = D ^ -1 ^ -1
					E = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
					F = *(*int32)(unsafe.Add(a, uint32((E^h)&255<<2)+uint32(_consts[180])))
					i = F ^ int32(uint32(h)>>8) ^ -1
				}
				j = -1
				k = i ^ j
				*(*int32)(unsafe.Add(a, uint32(l0))) = k
				G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				l = (G+k&255)*134775813 + 1
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
				H = int32(uint32(l) >> 24)
				*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(H)
				I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				n = b + 14
				if n == 0 {
					p = 0
				} else {
					o = I ^ j ^ -1
					J = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
					K = *(*int32)(unsafe.Add(a, uint32((J^o)&255<<2)+uint32(_consts[180])))
					p = K ^ int32(uint32(o)>>8) ^ -1
				}
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p ^ -1
				L = e ^ int32(uint32((f|2)*(f&65533^3))>>8)
				*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(L)
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(e)
				N = *(*int32)(unsafe.Add(a, uint32(l0)))
				q = b + 15
				if q == 0 {
					s = 0
				} else {
					r = N ^ -1 ^ -1
					O = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
					P = *(*int32)(unsafe.Add(a, uint32((O^r)&255<<2)+uint32(_consts[180])))
					s = P ^ int32(uint32(r)>>8) ^ -1
				}
				t = -1
				u = s ^ t
				*(*int32)(unsafe.Add(a, uint32(l0))) = u
				Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				v = (Q+u&255)*134775813 + 1
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
				R = int32(uint32(v) >> 24)
				*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(R)
				S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				w = b + 15
				if w == 0 {
					y = 0
				} else {
					x = S ^ t ^ -1
					T = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
					U = *(*int32)(unsafe.Add(a, uint32((T^x)&255<<2)+uint32(_consts[180])))
					y = U ^ int32(uint32(x)>>8) ^ -1
				}
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y ^ -1
			}
			z = 1
			B = A - 1
			if B != 0 {
				c = c + z
				A = B
				d = d + z
				continue
			}
			break
			break
		}
	} else {
	}
	m.G0 = b + 16
	return
}
func Fn28023(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.M
	var k, l, g, b, h, a, d, n, o, i, p, q, r, e, c, s int32
	var j, t int32
	if l2 == 0 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(f, uint32(l0))))
	if k != 0 {
		goto c
	}
	r = l1
d:
	e = r
	c = 0
a:
	if uint32(c-65) < 26 {
		goto e
	}
	s = c
f:
	j = int32(*(*uint8)(unsafe.Add(f, uint32(e))))
	if uint32(j-65) < 26 {
		goto g
	}
	t = j
h:
	return s - t
b:
	return 0
c:
	l = 1
	g = l0 + l
	b = l1
	h = l2 - l
	a = k
i:
	d = int32(*(*uint8)(unsafe.Add(f, uint32(b))))
	if d == 0 {
		e = b
		c = a
		goto a
	}
	if h == 0 {
		e = b
		c = a
		goto a
	}
	if a != d {
		goto j
	}
k:
	i = 1
	p = b + i
	q = int32(*(*uint8)(unsafe.Add(f, uint32(g))))
	if q != 0 {
		g = g + i
		b = p
		h = h - i
		a = q
		goto i
	}
	r = p
	goto d
j:
	if uint32(a-65) < 26 {
		goto l
	}
	n = a
m:
	if uint32(d-65) < 26 {
		goto n
	}
	o = d
o:
	if n != o {
		e = b
		c = a
		goto a
	}
	goto k
l:
	n = a | 32
	goto m
n:
	o = d | 32
	goto o
e:
	s = c | 32
	goto f
g:
	t = j | 32
	goto h
}
