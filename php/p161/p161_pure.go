//go:build !arm64 && !amd64

package p161

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p160"
	"unsafe"
)

func Fn256(m *base.Module, l0 int32) {
	a := m.M
	var q, b, g, h, r, s, i, j, d, t, e, k, l, n, o, u int32
	var v, w, c, x, f, y, z, p, A, B, C, D, E, F int32
	q = m.G0
	b = q - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h != 0 {
		goto c
	}
	i = g
d:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto e
	}
	c = Fn327(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+25)))
	if y == 0 {
		goto f
	}
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if B == 0 {
		goto b
	}
	Fn11805(m, l0+72)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
b:
	m.G0 = b + 48
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn11878(m, E, 8583756, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
c:
	Fn325(m, h)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		i = s
		goto d
	}
a:
	return
e:
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if t == 1 {
		goto h
	}
	e = d
i:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l == 0 {
		goto j
	}
	if k&255 == 2 {
		e = l
		goto i
	}
j:
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if k&255 != 1 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	Fn11878(m, o, 8583862, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	Fn11878(m, o, 8583985, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	base.MemoryCopy(m, c+72, z, int32(104))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = p
	Fn343(m, c, p)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn346(m, c)
	a = m.M
	goto g
}
func Fn278(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ap, D, aq, g, ar, h, b, as, r, i, at, E, au, s, t, F int32
	var G, H, j, I, k, J, av, aw, c, l, n, ax, u, o, ay, K int32
	var az, v, w, L, N, O, p, P, q, Q, aA, x, R, aB, aC, y int32
	var S, T, U, aD, V, aE, W, X, Y, aF, Z, aa, aG, z, A, ab int32
	var e, f, B, ac, aH, ad, ae, af, ag, ah, d, C, ai, aj, ak, aI int32
	var al, am, an, ao int64
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ap != 2 {
		goto i
	}
	h = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if as == 8 {
		goto j
	}
	y = b
k:
	S = 1
	if y != 0 {
		goto l
	}
	T = S
	U = h
m:
	W = T
	X = U
	Y = 9
n:
	Fn9530(m, Y, W, 0, 18, X)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	return
i:
	D = 2
	Fn9529(m, D, D)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	g = 0
	Fn9530(m, 1, g, g, g, g)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		return
	}
b:
	return
f:
	Fn9530(m, 3, ai, aj, 0, ak)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	return
c:
	ab = 16
	e = A - ab
	f = z - ab
	B = 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if aH == B {
		goto o
	}
	if ac&1 != 0 {
		d = B
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(e)))
	ao = *(*int64)(unsafe.Add(a, uint32(f)))
	if uint64(an) < uint64(ao) {
		goto p
	}
	if uint64(ao) < uint64(an) {
		d = B
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(ag) < uint32(ah) {
		d = -1
		goto a
	}
	d = base.B2i32(uint32(ah) < uint32(ag))
a:
	C = d
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	return
h:
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	z = aG
	A = aa
	goto c
q:
	V = l0 - -64
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aE == 8 {
		Z = V
		aa = r
		goto h
	}
	W = 2
	X = V
	Y = 9
	goto n
l:
	aD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ai = S
	aj = aD + 16
	ak = h
	goto f
j:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if b == 0 {
		goto q
	}
	i = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if b != i {
		goto r
	}
	c = b
	l = r
s:
	n = l0 - -64
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ax == 8 {
		goto t
	}
	x = c
u:
	R = 2
	if x == 0 {
		T = R
		U = n
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ai = R
	aj = aB + 16
	ak = n
	goto f
v:
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	y = aC
	goto k
r:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if at&1 != 0 {
		goto w
	}
	H = i
x:
	j = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = base.B2i32(j == b)
	if j == b {
		k = I
		goto d
	}
	if j != 0 {
		H = j
		goto x
	}
	k = I
d:
	J = k
y:
	if J == 0 {
		goto v
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	c = aw
	l = av
	goto s
w:
	E = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if E == 0 {
		goto z
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)+288))
	s = au
	t = E - 1
A:
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	G = base.B2i32(F == b)
	if F == b {
		k = G
		goto d
	}
	if t != 0 {
		s = s + 4
		t = t - 1
		goto A
	}
	k = G
	goto d
z:
	J = 0
	goto y
t:
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if c == 0 {
		z = u
		A = l
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if o == c {
		z = u
		A = l
		goto c
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ay&1 != 0 {
		goto B
	}
	O = o
C:
	p = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = base.B2i32(p == c)
	if p == c {
		q = P
		goto e
	}
	if p != 0 {
		O = p
		goto C
	}
	q = P
e:
	Q = q
D:
	if Q != 0 {
		Z = n
		aa = l
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	x = aA
	goto u
B:
	K = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if K == 0 {
		goto E
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)+288))
	v = az
	w = K - 1
F:
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	N = base.B2i32(L == c)
	if L == c {
		q = N
		goto e
	}
	if w != 0 {
		v = v + 4
		w = w - 1
		goto F
	}
	q = N
	goto e
E:
	Q = 0
	goto D
o:
	ad = -1
	if ac&1 == 0 {
		d = ad
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(f)))
	am = *(*int64)(unsafe.Add(a, uint32(e)))
	if uint64(al) < uint64(am) {
		d = ad
		goto a
	}
	if uint64(am) < uint64(al) {
		d = 1
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(ae) < uint32(af) {
		d = -1
		goto a
	}
	C = base.B2i32(uint32(af) < uint32(ae))
	goto g
p:
	C = -1
	goto g
}
func Fn404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, C, b, D, r, E, g, F, h, s, j, k, l, G, t, u int32
	var n, v, w, H, x, y, I, J, d, i, o, K, L, z, p, N int32
	var O, P, Q, R, S, T, U, V, A, B, W, q, X, e, Y, Z int32
	var aa, ab, c int32
	f = 0
	C = m.G0
	b = C - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	D = Fn28030(m, l0, 9211289)
	a = m.M
	if D != 0 {
		goto h
	}
	g = Fn12574(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if g == 0 {
		d = l0
		i = f
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto e
	}
	s = 8834400
	if h == s {
		goto f
	}
	if h == 0 {
		goto i
	}
	j = h
	k = s
	l = 3
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	u = G - t
	if u != 0 {
		v = u
		goto k
	}
	if l == 0 {
		goto f
	}
	n = 1
	if t != 0 {
		j = j + n
		k = k + n
		l = l - n
		goto j
	}
f:
	v = 0
k:
	w = v
l:
	if w == 0 {
		goto e
	}
	Fn12563(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = l0
	i = f
d:
	o = Fn9264(m, d, b+12, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l2 == 0 {
		goto c
	}
	if o == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	z = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if z == 0 {
		goto c
	}
	p = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, o, N, 2, b+16, p)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != -1 {
		goto c
	}
	if i == 0 {
		c = p
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[Q].(func(*base.Module, int32))(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = p
b:
	m.G0 = b + 160
	return c
h:
	r = 0
	Fn8929(m, r, 2, 8541935, r)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		c = f
		goto b
	}
a:
	return 0
e:
	x = 0
	y = Fn12571(m, l0, x)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn12563(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if y == 0 {
		c = x
		goto b
	}
	d = y
	i = 1
	goto d
i:
	w = -1
	goto l
c:
	S = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if S != 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	if A != 0 {
		q = A
		goto g
	}
	B = Fn9271(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = B
	q = B
g:
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = Fn9269(m, X, l1, 8, 0, q)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if e != 0 {
		goto n
	}
o:
	if i == 0 {
		c = e
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[aa].(func(*base.Module, int32))(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = e
	goto b
m:
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	U = Fn11511(m, 25528256, 8435396, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	q = U
	goto g
n:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+84))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = Z | 128
	goto o
}
func Fn540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var i, w, b, x, j, y, z, k, A, B, C, l, D, n, f, E int32
	var o, p, F, G, H, q, I, r, J, s, K, t, g, d, L, u int32
	var N, O, P, h, e, Q, R, v, S, T, c int32
	i = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l0 == i {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = x
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if z != 1 {
		goto d
	}
	k = 0
	A = Fn15131(m, l1, k, b+12, k, l6)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto d
	}
	Fn446(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 0
	Fn8929(m, l, 2, 8926768, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = -1
b:
	m.G0 = b + 16
	return c
e:
	j = 0
	goto f
d:
	n = (base.B2i32(l7 != 0) | y) & 1
	if n != 0 {
		goto g
	}
	f = 9357320
h:
	if f == 0 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if E&1 == 0 {
		goto c
	}
	o = 0
	if n != 0 {
		goto i
	}
	p = o
j:
	F = Fn15131(m, l1, o, b+12, f, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto c
	}
	Fn446(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = 0
	Fn8929(m, q, 2, 8927553, q)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		c = -1
		goto b
	}
a:
	return 0
c:
	r = l6 + j
	if l0 == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = J & 983047
l:
	if s == 65538 {
		goto m
	}
	g = r
n:
	d = Fn9490(m, g&-8+24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	N = Fn15131(m, l1, d+16, b+12, l5, l6)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4))) = T
	c = u
	goto b
g:
	f = l7
	goto h
i:
	p = l8
	goto j
k:
	s = 0
	goto l
m:
	if l0 == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = K
q:
	g = t + r
	goto n
p:
	t = 0
	goto q
o:
	Fn446(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = -1
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Q&64 != 0 {
		c = h
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	v = R - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		c = h
		goto b
	}
	Fn9443(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = h
	goto b
}
func Fn738(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, c, q, r, e, f, s, t, g, u, b, v, w, x, y, z int32
	var A, B, h, C, D, E, F, G, H, i, I, j, J, K, k, L int32
	var l, N, O, P, Q, R, S, T, U, V, W, d, X, n, o, Y int32
	_, _, _, _ = w, E, S, V
	p = m.G0
	c = p - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = e - 12
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if s != 0 {
		goto d
	}
e:
	g = 0
	Fn11878(m, g, 8916504, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
c:
	Fn9528(m)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto b
	}
a:
	return
f:
	b = e - 16
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = Fn19974(m, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn735(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != -1 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e-8))))
	if t != 0 {
		goto f
	}
	goto e
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	h = Fn19972(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 2 <= uint32(h-100) {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = Fn19974(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	V = Fn9574(m, l1, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d-20))) = b
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d-24))) = X
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(d-16))) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(d-12))) = 4294967295
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = Y + n
	goto b
g:
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	if A == 0 {
		goto i
	}
	goto h
j:
	if h == 1 {
		goto k
	}
l:
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	if G == 0 {
		goto m
	}
n:
	Fn11805(m, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = Fn19974(m, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto l
m:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	j = I
p:
	J = Fn20170(m, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == 0 {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	l = L
r:
	N = Fn19995(m, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	Fn697(m, H, J, 8570344, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto n
o:
	j = 0
	goto p
q:
	l = 0
	goto r
}
func Fn762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, f, g, p, q, d, h, i, r, s, j, k, t, u, e int32
	var l, n, o, v, w, x int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l2 {
	case 0:
		j = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if uint32(j) < uint32(l1) {
			k = -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = k
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
			return k
		}
		*(*int32)(unsafe.Add(a, uint32(l3))) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
		u = t & 65015
		*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(u)
		return 0
	case 1:
		c = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if l1 < 0 {
			if uint32(c) < uint32(0-l1) {
				f = -1
				*(*int32)(unsafe.Add(a, uint32(l3))) = f
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
				return f
			}
			g = l1 + c
			*(*int32)(unsafe.Add(a, uint32(l3))) = g
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
			p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
			q = p & 65015
			*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(q)
			return 0
		}
		d = l1 + c
		h = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if uint32(h) < uint32(d) {
			i = -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = i
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
			return i
		}
		*(*int32)(unsafe.Add(a, uint32(l3))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
		r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
		s = r & 65015
		*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(s)
		return 0
	case 2:
		e = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if 0 < l1 {
			l = -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = l
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
			return l
		}
		if uint32(e) < uint32(0-l1) {
			n = -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = n
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
			return n
		}
		o = l1 + e
		*(*int32)(unsafe.Add(a, uint32(l3))) = o
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
		v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
		w = v & 65015
		*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(w)
		return 0
	default:
		x = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(l3))) = x
		return -1
	}
}
func Fn931(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, p, q, r, s, b, k, t, u, v, w, c, x, y, z, A int32
	var B, g, l, n, d, h, C, D, i, o, E, F, G, e, H, I int32
	var J, j int32
	f = l0
	if f != 0 {
		goto d
	}
	r = Fn9498(m, 1, 76)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = r
e:
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 566
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 567
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 8796093024256
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2048
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b
	if f != 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, _consts[9]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x != 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = B + 2048
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(g) < uint32(l) {
		goto h
	}
	n = g
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	d = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if d != 0 {
		goto j
	}
	E = Fn9452(m, c, 27)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = E
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	I = Fn9490(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = I
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	return b
d:
	p = Fn9519(m, 1, 76)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = p
		goto e
	}
a:
	return 0
f:
	k = Fn9441(m, 2048)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	v = Fn9441(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = v
	goto k
g:
	y = *(*int32)(unsafe.Add(a, uint32(c)+208))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, 2048)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = z
	goto b
h:
	n = l
	goto i
l:
	Fn9440(m, 8904480)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h != 0 {
		goto m
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = h
	e = d
	goto b
m:
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(d)+2044))
	i = C ^ (D ^ (d + 2044))
	o = 8
	if h != int32(uint32((i^base.I32_rotr(i, int32(16)))&-16711936)>>(uint(o)%32))^base.I32_rotr(i, o) {
		goto l
	}
	goto c
	goto c
}
func Fn944(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, s, t, u, i, v, j, w, k, x, d, l, y, z, A int32
	var B, n, o, C, p, e, D, E, f, g, F, q, G, r, h int32
	c = m.G0
	b = c + -64
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + -12
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	t = Fn9565(m, s, 8711471, c+-32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 4 <= uint32(i) {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(j-2147483647) <= 2147483649 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if k == 2147483647 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(i<<5)+uint32(_consts[10])))
	l = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, k, j, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	n = 1
	o = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, A, B+n, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if o != 0 {
		h = o
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == -1 {
		goto h
	}
	f = 1
	g = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, p+f, f, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if g != 0 {
		goto i
	}
	q = 2380953
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 3 {
		goto k
	}
	r = g
l:
	h = r
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = h - l
b:
	m.G0 = b - -64
	return
a:
	return
d:
	Fn9538(m, 1, 9122707, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483646
	Fn9538(m, 2, 8959405, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2147483646
	Fn9538(m, 3, 8957707, c+-48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	Fn11882(m, 8793934, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
h:
	e = 1
	D = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, e, e, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = D
	goto c
i:
	q = g
	goto j
k:
	r = q
	goto l
}
func Fn1009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, b, f, r, k, s, t, l, u, g, v, n, w, x, y int32
	var z, o, p, d, h, A, c, B, q, C, D, i int32
	j = 0
	e = m.G0
	b = e + -64
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	r = *(*int32)(unsafe.Add(a, uint32(f)+28))
	switch r - 2 {
	case 0:
		goto d
	case 1:
		goto e
	default:
		i = j
	}
c:
	m.G0 = b - -64
	return i
d:
	l = 1
	u = *(*int32)(unsafe.Add(a, uint32(l3)+504))
	*(*int32)(unsafe.Add(a, uint32(l3)+504)) = u + l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3 + 504
	g = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if g != 0 {
		goto f
	}
	n = l
g:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	Fn1041(m, l3, f, b, 3, e+-48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if x == 0 {
		goto h
	}
	Fn986(m, l3, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch z - 4 {
	case 0:
		goto i
	default:
		c = 0
	case 2:
		goto j
	}
b:
	Fn11805(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = c
k:
	Fn11805(m, e+-48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn11805(m, e+-32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = q
	goto c
e:
	k = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if k == 0 {
		i = j
		goto c
	}
	s = Fn27972(m, l0, 1, l2, k)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		i = s
		goto c
	}
a:
	return 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	n = 265
	goto g
h:
	q = 268435456
	goto k
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(h-268435456) < 2 {
		c = h
		goto b
	}
	if h == 0 {
		c = h
		goto b
	}
	Fn11882(m, 9106912, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = 268435456
	goto b
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if uint32(l2) < uint32(p) {
		goto l
	}
	d = p
m:
	if d == 0 {
		c = d
		goto b
	}
	base.MemoryCopy(m, l0, o+16, d)
	c = d
	goto b
l:
	d = l2
	goto m
}
func Fn1045(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, x, P, d, Q, e, b, R, S, f, T, y, U, n, o, z int32
	var A, B, g, C, h, D, V, p, W, X, Y, i, c, Z, q, j int32
	var aa, E, ab, r, s, F, G, H, k, I, l, J, ac, t, u, ad int32
	var ae, v, af, ag, ah, w, ai, K, L, N, aj int32
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if O != 2 {
		goto f
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[11]))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R == 8 {
		goto g
	}
	p = b
h:
	if p == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn9530(m, 3, 1, X+16, 0, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return
f:
	x = 2
	Fn9529(m, x, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		return
	}
a:
	return
b:
	i = l0 - -64
	c = *(*int32)(unsafe.Add(a, _consts[12]))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Z == 8 {
		goto j
	}
	w = c
k:
	if w == 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(w)+4))
	K = 0
	L = ai + 16
	N = 3
m:
	Fn9530(m, N, 2, L, K, i)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	return
g:
	if b == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if f == b {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if T&1 != 0 {
		goto n
	}
	B = f
o:
	g = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = base.B2i32(g == b)
	if g == b {
		h = C
		goto c
	}
	if g != 0 {
		B = g
		goto o
	}
	h = C
c:
	D = h
p:
	if D != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[11]))
	p = V
	goto h
n:
	y = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if y == 0 {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+288))
	n = U
	o = y - 1
r:
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	A = base.B2i32(z == b)
	if z == b {
		h = A
		goto c
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto r
	}
	h = A
	goto c
q:
	D = 0
	goto p
i:
	Fn9530(m, 9, 1, 0, 18, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return
j:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if c == 0 {
		t = q
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if j == c {
		t = q
		goto e
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aa&1 != 0 {
		goto s
	}
	H = j
t:
	k = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = base.B2i32(k == c)
	if k == c {
		l = I
		goto d
	}
	if k != 0 {
		H = k
		goto t
	}
	l = I
d:
	J = l
u:
	if J == 0 {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	t = ac
e:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(u-56)))
	ae = *(*int32)(unsafe.Add(a, uint32(t-504)))
	v = Fn21710(m, ad, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u-4))) = v
	if v == 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	return
v:
	ah = *(*int32)(unsafe.Add(a, _consts[12]))
	w = ah
	goto k
s:
	E = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if E == 0 {
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)+288))
	r = ab
	s = E - 1
z:
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	G = base.B2i32(F == c)
	if F == c {
		l = G
		goto d
	}
	if s != 0 {
		r = r + 4
		s = s - 1
		goto z
	}
	l = G
	goto d
y:
	J = 0
	goto u
w:
	Fn11523(m, u-52, i, 690)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto x
l:
	K = 18
	L = 0
	N = 9
	goto m
}
func Fn1432(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, c, E, o, F, d, G, e, p, j, b, f, H, q, I, k int32
	var l, r, s, t, g, u, h, v, J, i, w, K, L, N, O, x int32
	var y, P, Q, R, z, A, S, T, U, V, W, n, B, C int32
	D = m.G0
	c = D - 32
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 1 {
		goto e
	}
	e = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p == 8 {
		goto f
	}
	x = p
g:
	if x&255 != 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = c + 32
	return
e:
	o = 1
	Fn9529(m, o, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto a
	}
b:
	return
i:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z-16)))
	if A == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	n = W
k:
	if n == V {
		C = 3
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if B != 0 {
		n = B
		goto k
	}
	C = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	b = *(*int32)(unsafe.Add(a, _consts[13]))
	if b == 0 {
		i = j
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if f == b {
		i = j
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if H&1 != 0 {
		goto m
	}
	t = f
n:
	g = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(g == b)
	if g == b {
		h = u
		goto c
	}
	if g != 0 {
		t = g
		goto n
	}
	h = u
c:
	v = h
o:
	if v == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	i = J
d:
	w = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if w != 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	Fn11878(m, 0, 9036108, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto a
p:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	x = O
	goto g
m:
	q = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if q == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+288))
	k = I
	l = q - 1
r:
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	s = base.B2i32(r == b)
	if r == b {
		h = s
		goto c
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto r
	}
	h = s
	goto c
q:
	v = 0
	goto o
h:
	y = *(*int32)(unsafe.Add(a, _consts[13]))
	if y == 0 {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Fn9530(m, 4, 1, Q+16, 0, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
s:
	Fn9530(m, 9, 1, 0, 19, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto a
j:
	S = *(*int32)(unsafe.Add(a, uint32(z)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	Fn11878(m, 0, 9036108, c+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, p, b, j, c, e, q, r, s, k, t, f, g, u, v, w int32
	var l, n, x, y, h, i, z, A, o, B, C, D, E int32
	d = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p + d
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l5
	if l3 == 0 {
		goto g
	}
	f = 0
	g = d
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if u&64 == 0 {
		goto h
	}
i:
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3 + 16
	l = f
	n = g
j:
	x = Fn11712(m, l3, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	h = l
	i = n
e:
	if l4 == 0 {
		goto b
	}
	if i != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+80))
	A = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	o = Fn12228(m, z, l4+16, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	return
b:
	return
c:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if C&64 == 0 {
		goto k
	}
l:
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4 + 16
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = c
	n = 0
	goto j
g:
	if l4 == 0 {
		goto b
	}
	goto c
n:
	r = *(*int32)(unsafe.Add(a, uint32(c)+80))
	s = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	k = Fn12228(m, r, l3+16, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if k != 0 {
		goto m
	}
	f = c
	g = 0
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l5
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	if c == 0 {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if e == 0 {
		goto p
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
p:
	if l3 != 0 {
		goto n
	}
	h = c
	i = 0
	goto e
o:
	if l3 == 0 {
		h = c
		i = d
		goto e
	}
	f = 0
	g = d
	goto d
a:
	return
h:
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = v + 1
	goto i
k:
	D = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = D + 1
	goto l
}
func Fn1464(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, e, c, f, A, q, h, r, i, j, B, C, s, g, D, t int32
	var u, E, k, l, b, F, v, G, w, H, I, J, K, L, N, O int32
	var P, Q, R, S, x, n, y, o, p, T, d int32
	z = m.G0
	e = z - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch C - 9 {
	case 0, 4:
		goto h
	default:
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = E
i:
	if k != 0 {
		l = k
		goto c
	}
	d = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	m.G0 = e + 16
	return
c:
	b = l
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if F != 1 {
		goto e
	}
	v = Fn12550(m, b, 8514011, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if v != 0 {
		goto j
	}
k:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if S != 1 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x != 0 {
		b = x
		goto d
	}
e:
	n = b
l:
	y = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if y != 0 {
		b = y
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if c == o {
		goto m
	}
	if o != 0 {
		n = o
		goto l
	}
	p = 0
	Fn11878(m, p, 9225340, p)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = p
	goto b
g:
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if A == 1 {
		goto n
	}
o:
	h = f
p:
	r = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if r != 0 {
		l = r
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if c == i {
		goto q
	}
	if i != 0 {
		h = i
		goto p
	}
	j = 0
	Fn11878(m, j, 9225340, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = j
	goto b
n:
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q != 0 {
		l = q
		goto c
	}
	goto o
q:
	d = 0
	goto b
a:
	return
h:
	if c == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s == 0 {
		goto f
	}
	g = s
r:
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if D == 1 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if t != 0 {
		g = t
		goto r
	}
f:
	u = 0
t:
	k = u
	goto i
s:
	u = g
	goto t
j:
	w = Fn403(m, v, e+15)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+25)))
	N = Fn1584(m, I, w, base.B2i32(L<<8 == 256))
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if P == 1 {
		goto u
	}
v:
	if N != 0 {
		d = b
		goto b
	}
	goto k
u:
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[Q].(func(*base.Module, int32))(m, w)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto v
m:
	d = 0
	goto b
}
func Fn1581(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, H, I, J, l, o, p, K, L, N, O, P, c, q, d int32
	var r, s, e, g, t, u, j, Q, v, w, R, x, S, h, n, y int32
	var z, A, i, k, B, C, T, D, U, V, W, E, F, X, Y, Z int32
	var f, aa, ab, ac, ad, ae, af, ag, ah int32
	_ = af
	G = m.G0
	b = G - 32
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	I = Fn9565(m, H, 8720096, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = l - 16
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if O < 0 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if q != 0 {
		goto i
	}
	d = 9357320
j:
	r = 0
	if d == r {
		goto k
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if s == 0 {
		goto l
	}
	e = d
	g = s
	t = r
m:
	u = e + 1
	if 0 <= base.I32_extend8_s(g) {
		h = u
		goto d
	}
	j = -1
	Q = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if -65 < Q {
		i = j
		goto c
	}
	v = e + 2
	w = 224
	if g&w != w {
		h = v
		goto d
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if -65 < R {
		i = j
		goto c
	}
	x = 240
	if g&x == x {
		goto n
	}
	h = e + 3
d:
	n = t + 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if y != 0 {
		e = h
		g = y
		t = n
		goto m
	}
	z = 0
	if z < n {
		goto o
	}
	A = z
p:
	i = A
c:
	k = i
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if k < B {
		goto q
	}
	V = Fn12707(m, d, B)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	F = Fn12708(m, d, E, k-E)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn12540(m, c, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = V
	Z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f = Fn12486(m, Z, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if f == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = F
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ae != 0 {
		goto s
	}
t:
	Fn1511(m, f, l1, o)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
g:
	K = *(*int32)(unsafe.Add(a, uint32(l)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	Fn11878(m, 0, 9036108, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
h:
	Fn9538(m, 1, 9212670, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
i:
	d = q
	goto j
k:
	k = -1
	goto e
l:
	k = 0
	goto e
n:
	if g&248 != 240 {
		i = j
		goto c
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	if -65 < S {
		i = j
		goto c
	}
	h = e + 4
	goto d
o:
	A = n
	goto p
q:
	C = *(*int32)(unsafe.Add(a, uint32(l-12)))
	if C == 0 {
		goto f
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(C)+24)))
	if T != 2 {
		goto f
	}
	D = 1
	Fn1206(m, D, D)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[ab].(func(*base.Module, int32))(m, F)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn1206(m, 11, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 1
	af = Fn12509(m, c, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 3
	goto t
}
func Fn1798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var r, c, j, k, l, d, f, s, I, t, u, h, n, v, w, x int32
	var g, o, y, z, J, A, e, B, C, D, E, F, p, G, q, i int32
	var H, a int32
	r = Fn28030(m, l3, 8389093)
	b = m.M
	if r != 0 {
		goto b
	}
	p = l1
	G = l2
	q = l3
c:
	i = Fn28022(m, q)
	b = m.M
	if uint32(G) <= uint32(i) {
		a = -1
		goto a
	}
	if i != 0 {
		goto d
	}
e:
	H = 0
	*(*uint8)(unsafe.Add(b, uint32(p+i))) = uint8(H)
	a = H
a:
	return a
b:
	c = -1
	j = l1
	k = l2
	l = l3
	d = r
f:
	f = d - l
	if uint32(k) <= uint32(f) {
		a = c
		goto a
	}
	if f != 0 {
		goto g
	}
h:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	if s == 0 {
		a = c
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
	if I != 63 {
		a = c
		goto a
	}
	t = k - f
	u = j + f
	h = 5
	n = d
i:
	v = h + d
	w = int32(*(*uint8)(unsafe.Add(b, uint32(v-1))))
	if w == 0 {
		a = c
		goto a
	}
	if w != 58 {
		goto j
	}
	g = n
	o = 0
k:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(g+5))))
	if y == 0 {
		a = c
		goto a
	}
	if y != 125 {
		goto l
	}
	if s != 120 {
		a = c
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	A = J & 73
	if A != 0 {
		goto m
	}
	e = o
n:
	if uint32(t) <= uint32(e) {
		a = c
		goto a
	}
	if e != 0 {
		goto o
	}
p:
	C = t - e
	D = e + u
	E = g + 6
	F = Fn28030(m, E, 8389093)
	b = m.M
	if F != 0 {
		j = D
		k = C
		l = E
		d = F
		goto f
	}
	p = D
	G = C
	q = g + 6
	goto c
g:
	base.MemoryCopy(m, j, l, f)
	goto h
j:
	x = 1
	h = h + x
	n = n + x
	goto i
l:
	z = 1
	g = g + z
	o = o + z
	goto k
m:
	e = h - 5
	goto n
o:
	if A != 0 {
		goto q
	}
	B = v
r:
	base.MemoryCopy(m, u, B, e)
	goto p
q:
	B = d + 4
	goto r
d:
	base.MemoryCopy(m, p, q, i)
	goto e
}
func Fn1914(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, c, z, p, A, d, B, e, b, C, D, f, E, q, F, k int32
	var l, r, s, t, g, u, h, v, G, n, H, I, J, o, K, L int32
	var N, O, w, P, Q, i, R, x, j, S, T int32
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 2 {
		goto h
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[14]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 8 {
		goto i
	}
	n = b
j:
	if n == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9530(m, 3, 1, I+16, 0, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	return
h:
	p = 2
	Fn9529(m, p, p)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto a
	}
b:
	return
c:
	o = l0 - -64
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if K == 4 {
		goto l
	}
	N = Fn9553(m, o, c+12, 2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N != 0 {
		goto e
	}
	w = 0
	Fn9530(m, 9, 2, w, w, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto a
i:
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
		goto m
	}
	t = f
n:
	g = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(g == b)
	if g == b {
		h = u
		goto d
	}
	if g != 0 {
		t = g
		goto n
	}
	h = u
d:
	v = h
o:
	if v != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[14]))
	n = G
	goto j
m:
	q = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if q == 0 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+288))
	k = F
	l = q - 1
q:
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	s = base.B2i32(r == b)
	if r == b {
		h = s
		goto d
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto q
	}
	h = s
	goto d
p:
	v = 0
	goto o
k:
	Fn9530(m, 9, 1, 0, 18, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
e:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(Q-8)))
	R = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	if R != 0 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j < 0 {
		goto f
	}
	if x <= j {
		goto f
	}
	if 255 < uint32(j) {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	if S != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i+j<<2)+3088)) = 1
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
l:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	Fn9538(m, 2, 8959838, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn2281(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, d, i, o, p, q, e, j, k, h, l, f, b, c, n int32
	var r, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	g = l1 + 104
	d = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	i = g + d
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	q = o | int32(base.Ui32(int32(128))>>(uint(p&7)%32))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(q)
	e = l1 - -64
	j = d + 1
	if 32 <= d {
		goto c
	}
	if d == 31 {
		goto a
	}
	h = j
d:
	l = 32 - h
	if l == 0 {
		goto a
	}
	base.MemoryFill(m, h+g, int32(0), l)
a:
	r = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+160)) = r
	s = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+152)) = s
	t = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+144)) = t
	u = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l1)+136)) = u
	Fn2280(m, l1)
	a = m.M
	f = 0
e:
	b = l0 + f
	c = l1 + f
	v = int64(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(v)
	w = int64(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(w)
	x = *(*int64)(unsafe.Add(a, uint32(c)))
	y = int64(uint64(x) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(y)
	z = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(z)
	A = *(*int64)(unsafe.Add(a, uint32(c)))
	B = int64(uint64(A) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b+4))) = uint8(B)
	C = *(*int64)(unsafe.Add(a, uint32(c)))
	D = int64(uint64(C) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(D)
	E = *(*int64)(unsafe.Add(a, uint32(c)))
	F = int64(uint64(E) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(F)
	G = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(G)
	n = f + 8
	if n != 64 {
		f = n
		goto e
	}
	base.MemoryFill(m, l1, int32(0), int32(168))
	return
c:
	if 62 < uint32(d) {
		goto b
	}
	k = d ^ 63
	if k == 0 {
		goto b
	}
	base.MemoryFill(m, j+g, int32(0), k)
b:
	Fn2280(m, l1)
	a = m.M
	h = 0
	goto d
}
func Fn2492(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, k, b, l, n, o, p, g, q, r, s, e, f, t, h, u int32
	var i, v, w, x, d, y, z, A, B, C, D, E, F, j, G, H int32
	var I, J int32
	c = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn2376(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 40
	if o == 8 {
		goto c
	}
	g = 0
d:
	q = Fn9566(m, n, g, 8556841, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	f = e - 32
	Fn2376(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = e - 24
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if u == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d = e - 28
	Fn2368(m, b+32, b+36, w, x, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[17])) = z
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < A {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	E = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn25015(m, C, 0, D, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j != 0 {
		goto g
	}
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[17])) = H
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < I {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 48
	return
a:
	return
c:
	g = l0 + 16
	goto d
e:
	i = 0
	Fn11878(m, i, 8598238, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	Fn2384(m, f, 9174506)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	Fn9443(m, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto h
i:
	Fn2384(m, f, 8782683)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2610(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, E, p, F, e, G, f, b, H, I, g, J, q, K, k, l int32
	var r, s, t, h, u, i, v, L, n, N, O, P, j, o, w, Q int32
	var x, R, S, T, c, d, y, z, U, A, V, B, W, C, X, Y int32
	var Z int32
	Fn2376(m, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 2 {
		goto e
	}
	f = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[18]))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 8 {
		goto f
	}
	n = b
g:
	if n == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9530(m, 3, 1, O+16, 0, f)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		return
	}
a:
	return
e:
	p = 2
	Fn9529(m, p, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = 0
	Fn9530(m, 1, e, e, e, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
b:
	j = l0 - -64
	o = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if w != 8 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	c = 0
	d = T
c:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = y - 16
	Fn2376(m, z)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	A = y - 8
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if V == 0 {
		goto j
	}
	if c|d == 0 {
		goto k
	}
	C = Fn2564(m, d, c, z, 2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if C == 0 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn22880(m, Y, C)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
f:
	if b == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if g == b {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if J&1 != 0 {
		goto m
	}
	t = g
n:
	h = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(h == b)
	if h == b {
		i = u
		goto d
	}
	if h != 0 {
		t = h
		goto n
	}
	i = u
d:
	v = i
o:
	if v != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[18]))
	n = L
	goto g
m:
	q = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if q == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+288))
	k = K
	l = q - 1
q:
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	s = base.B2i32(r == b)
	if r == b {
		i = s
		goto d
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto q
	}
	i = s
	goto d
p:
	v = 0
	goto o
h:
	Fn9530(m, 9, 1, 0, 18, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return
i:
	switch w - 1 {
	case 0:
		c = 0
		d = o
		goto c
	default:
	case 5:
		goto r
	}
	x = Fn9547(m, j, 2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if x != 0 {
		c = x
		d = o
		goto c
	}
	Fn9530(m, 9, 2, 0, 35, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return
r:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	c = Q
	d = o
	goto c
j:
	B = 0
	Fn11878(m, B, 8622578, B)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
}
func Fn2699(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, n, o, p, d, q, r, s, t, u, v, w, e, x int32
	var b, f, g, y, z, A, B, C, D, E, h, F, c, i int32
	switch l0 - 4 {
	case 0:
		goto f
	default:
	case 4:
		goto g
	case 12:
		goto h
	case 28:
		goto i
	case 44:
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	return 0
j:
	g = 0
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y <= g {
		goto k
	}
	c = g
l:
	if c != 0 {
		goto m
	}
	i = 0
n:
	return i
g:
	d = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q <= d {
		goto o
	}
	b = d
p:
	if b != 0 {
		goto q
	}
	f = 0
r:
	return f
i:
	o = Fn25529(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return o
f:
	l = Fn25690(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return l
h:
	j = Fn25689(m, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
o:
	r = *(*int32)(unsafe.Add(a, _consts[19]))
	if r == 2 {
		goto b
	}
	s = Fn26563(m, 25708156)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	Fn25527(m, 8969432, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, _consts[20])) = v
	Fn26564(m, 25708156)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = *(*int32)(unsafe.Add(a, _consts[21]))
	b = x
	goto p
b:
	e = *(*int32)(unsafe.Add(a, _consts[20]))
	if e <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto c
q:
	f = b + 16
	goto r
k:
	z = *(*int32)(unsafe.Add(a, _consts[22]))
	if z == 2 {
		goto d
	}
	A = Fn26563(m, 25708164)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto d
	}
	Fn25527(m, 8772328, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, _consts[23])) = D
	Fn26564(m, 25708164)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	F = *(*int32)(unsafe.Add(a, _consts[24]))
	c = F
	goto l
d:
	h = *(*int32)(unsafe.Add(a, _consts[23]))
	if h <= 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	goto e
m:
	i = c + 4
	goto n
}
func Fn2928(m *base.Module, l0 int32) int32 {
	e := m.M
	var t, f, a, k, l, g, b, n, o, h, c, p, q, i, d, r int32
	var s, j int32
	t = *(*int32)(unsafe.Add(e, uint32(l0)))
	f = t - 7
	a = int32(*(*uint8)(unsafe.Add(e, uint32(f))))
	k = a - 48
	if uint32(k&255) <= 9 {
		g = k
	} else {
		if uint32((a-65)&255) <= 5 {
			g = a - 55
		} else {
			if 6 <= uint32((a-97)&255) {
				l = -1
			} else {
				l = a - 87
			}
			g = l
		}
	}
	b = int32(*(*uint8)(unsafe.Add(e, uint32(f-1))))
	n = b - 48
	if uint32(n&255) < 10 {
		h = n
	} else {
		if 6 <= uint32((b-65)&255) {
			if 6 <= uint32((b-97)&255) {
				o = -1
			} else {
				o = b - 87
			}
			h = o
		} else {
			h = b - 55
		}
	}
	c = int32(*(*uint8)(unsafe.Add(e, uint32(f-2))))
	p = c - 48
	if uint32(p&255) < 10 {
		i = p
	} else {
		if 6 <= uint32((c-65)&255) {
			if 6 <= uint32((c-97)&255) {
				q = -1
			} else {
				q = c - 87
			}
			i = q
		} else {
			i = c - 55
		}
	}
	d = int32(*(*uint8)(unsafe.Add(e, uint32(f-3))))
	r = d - 48
	if uint32(r&255) < 10 {
		j = r
	} else {
		if 6 <= uint32((d-65)&255) {
			if 6 <= uint32((d-97)&255) {
				s = -1
			} else {
				s = d - 87
			}
			j = s
		} else {
			j = d - 55
		}
	}
	return j<<12 | (i<<8 | (h<<4 | g))
}
func Fn2963(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, d, n, o, b, D, E, p, F, q, G, h, r, e, H int32
	var I, s, t, u int32
	var i, J, v, j, w, x, y, f, z, A, B, g, k, C, K, L int64
	if l0 != 0 {
		c = base.I32_wrap_i64(int64(uint64(l0) >> 63))
		l = c
		i = l0
		for {
			d = l + 1
			J = base.I64_div_s(i, int64(10))
			if 19 <= uint64(i+9) {
				l = d
				i = J
				continue
			}
			break
			break
		}
		v = l0 >> 63
		j = l0 ^ v - v
		if uint32(l2) < uint32(d) {
			if l2 != d {
				w = j
				n = l2
				for {
					x = base.I64_div_u_s(w, int64(10))
					o = n + 1
					if d != o {
						w = x
						n = o
						continue
					}
					break
					break
				}
				y = x
			} else {
				y = j
			}
			b = l2
			f = y
		} else {
			b = d
			f = j
		}
		if l0 < 0 {
			D = 45
			*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(D)
		} else {
		}
		E = 0
		*(*uint8)(unsafe.Add(a, uint32(l1+b))) = uint8(E)
		if b == c {
			u = c
		} else {
			p = 1
			if (b-c)&p != 0 {
				q = b - 1
				z = 10
				A = base.I64_div_u_s(f, z)
				G = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(f-A*z))+uint32(_consts[25]))))
				*(*uint8)(unsafe.Add(a, uint32(l1+q))) = uint8(G)
				h = q
				B = A
			} else {
				h = b
				B = f
			}
			if b != c+p {
				g = B
				r = c - h
				e = l1 + h - 2
				for {
					k = 10
					C = base.I64_div_u_s(g, k)
					K = base.I64_rem_u_s(C, k)
					H = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(K))+uint32(_consts[25]))))
					*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(H)
					I = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(g-C*k))+uint32(_consts[25]))))
					*(*uint8)(unsafe.Add(a, uint32(e+1))) = uint8(I)
					s = 2
					L = base.I64_div_u_s(g, int64(100))
					t = r + s
					if t != 0 {
						g = L
						r = t
						e = e - s
						continue
					}
					break
					break
				}
			} else {
			}
			u = b
		}
		return u
	}
	if l2 == 0 {
		return 0
	}
	F = 48
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(F)
	return 1
}
func Fn2968(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, H, b, r, j, s, d, t, I, J, c, K, L, u, v int32
	var h, w, k, x, N, y, l, O, z, e, A, P, B, n, C, D int32
	var Q, i, o, R, E, F, S, T, p, U, q, G int32
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if H == f {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R + 1
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if E == 0 {
		goto e
	}
	F = E - 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	T = *(*int32)(unsafe.Add(a, uint32(S+F<<2)))
	p = T
f:
	if p != 0 {
		q = p
		goto c
	}
	return 0
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if G != 0 {
		goto g
	}
h:
	return q
i:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U + 1
	q = o
	goto c
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		i = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = (r + 3) & -4
	t = s + d
	I = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(I) < uint32(t) {
		goto j
	}
	n = j
	C = t
	D = s
k:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = C
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	i = Q + D
a:
	o = i
l:
	if o != 0 {
		goto i
	}
	return 0
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if J == -1 {
		i = f
		goto a
	}
	c = Fn3536(m, 1, 20)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if c == 0 {
		goto m
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(h) <= uint32(d^-1) {
		goto n
	}
	w = v
o:
	if uint32(h) < uint32(d) {
		goto p
	}
	k = h
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	x = Fn3534(m, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto r
	}
	l = Fn3537(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	if l == 0 {
		i = f
		goto a
	}
	e = l
	A = z
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 1
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = e
	C = B + d
	D = B
	goto k
b:
	return 0
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = u
	o = u
	goto l
n:
	w = h
	goto o
p:
	k = w + d
	goto q
r:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	e = c
	A = y
	goto s
e:
	p = 0
	goto f
g:
	base.MemoryFill(m, q, int32(0), G)
	goto h
}
func Fn3278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, t, j, e, k, u, l, n, v, o, f, g, w, p, h int32
	var q, x, r, y, b, c, s int32
	if uint32(l3) <= 127 {
		goto b
	}
	if uint32(l3) <= 2047 {
		goto c
	}
	if uint32(l3) <= 65535 {
		goto d
	}
	if 1114111 < uint32(l3) {
		goto e
	}
	o = 4
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(f+o) {
		goto f
	}
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + g
	w = int32(uint32(l3)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(w)
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + g
	h = 63
	q = 128
	x = int32(uint32(l3)>>12)&h | q
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(x)
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + g
	y = int32(uint32(l3)>>6)&h | q
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(y)
	b = l3&h | -128
	c = o
a:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + 1
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(b)
	return base.I32_extend8_s(c)
b:
	b = l3
	c = 1
	goto a
c:
	i = 2
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if !(uint32(l2) < uint32(d+i)) {
		*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
		t = int32(uint32(l3)>>6) | 192
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(t)
		b = l3&63 | -128
		c = i
		goto a
	}
	return -2
d:
	j = 3
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if !(uint32(l2) < uint32(e+j)) {
		k = 1
		*(*int32)(unsafe.Add(a, uint32(l1))) = e + k
		u = int32(uint32(l3)>>12) | 224
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(u)
		l = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = l + k
		n = 63
		v = int32(uint32(l3)>>6)&n | 128
		*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(v)
		b = l3&n | -128
		c = j
		goto a
	}
	return -2
e:
	return -1
f:
	return -2
}
func Fn3280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, k, l, d, e, f, g, h, n, o, p, q, r, i, j, s int32
	var t, c int32
	a = l3
	if uint32(a) <= 127 {
		goto c
	}
	d = 255
	if 194727 < uint32(a) {
		c = d
		goto a
	}
	if uint32(a) <= 65517 {
		goto d
	}
	if uint32(a) < 131210 {
		c = d
		goto a
	}
	if uint32(a) < 172369 {
		goto e
	}
	if uint32(a) < 194708 {
		c = d
		goto a
	}
	if a == 194727 {
		c = d
		goto a
	}
	e = 25251568
	f = -389416
b:
	g = int32(*(*uint16)(unsafe.Add(b, uint32(f+(e+a<<1)))))
	if g == 65535 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if uint32(l2) < uint32(h+2) {
		c = 254
		goto a
	}
	n = 1
	*(*int32)(unsafe.Add(b, uint32(l1))) = h + n
	o = 65535
	p = 157
	q = base.I32_div_u_s(g&o, p)
	r = q - 127
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(r)
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = i + n
	j = g - q*p
	if uint32(j&o) <= 62 {
		goto f
	}
	t = j + 98
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(t)
g:
	c = 2
a:
	return base.I32_extend8_s(c)
c:
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	l = 1
	*(*int32)(unsafe.Add(b, uint32(l1))) = k + l
	*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(a)
	return l
d:
	if uint32(a-167) < 939 {
		goto h
	}
	if uint32(a) < 8211 {
		c = d
		goto a
	}
	if uint32(a) < 40882 {
		goto i
	}
	if uint32(a) <= 64011 {
		c = d
		goto a
	}
	e = 25166224
	f = -128024
	goto b
h:
	e = 25098992
	f = -334
	goto b
i:
	e = 25100880
	f = -16422
	goto b
e:
	e = 25169248
	f = -262420
	goto b
f:
	s = j | 64
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(s)
	goto g
}
func Fn3372(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, o, p, d, g, q, r, s, h, t, u, v, f, w int32
	var x, y, i, z, A, b, B, C, D, j, e, E int32
	var F, G, c int64
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if n != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	F = *(*int64)(unsafe.Add(a, uint32(l0)+84))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	g = d
e:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 4
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch q - 45 {
	case 0:
		goto f
	default:
	case 17:
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2517
	j = l1
h:
	e = j
b:
	E = m.G0
	m.G0 = E + 32
	return e
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = o
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, r, l1, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	G = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = G
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if t&16 == 0 {
		goto i
	}
	f = h
j:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if w&1 != 0 {
		goto k
	}
	i = f
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
	if b == 0 {
		goto m
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	D = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = D
	e = l1 + 1
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2516
	e = l1 + 1
	goto b
a:
	return 0
i:
	Fn3370(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = v
	goto j
k:
	Fn3371(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = y
	goto l
m:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if C != 0 {
		j = l2
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	e = l2
	goto b
}
func Fn3440(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, p, f, q, r, s, g, t, u, c int32
	var v, w, x, h, d, y int32
	var e int64
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto d
	}
	if l1 == l2 {
		goto e
	}
	b = l1
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch k - 9 {
	case 0, 1, 3, 4, 23:
		goto g
	default:
	case 25:
		goto h
	case 30:
		goto i
	case 53:
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2587
	d = b
a:
	y = m.G0
	m.G0 = y + 32
	return d
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = l1
	goto a
k:
	d = l2
	goto a
c:
	goto k
g:
	h = b + 1
	if h != l2 {
		b = h
		goto f
	}
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, l, b, 21)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if o&16 == 0 {
		goto l
	}
m:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if q&1 != 0 {
		goto n
	}
	g = f
o:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c == 0 {
		goto p
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	x = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = x
	d = b + 1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2586
	d = b + 1
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2585
	d = b + 1
	goto a
b:
	return 0
l:
	Fn3370(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto m
n:
	Fn3371(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = s
	goto o
p:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if w != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	d = l2
	goto a
}
func Fn3558(m *base.Module, l0 int32) int32 {
	b := m.M
	var g, h, i, c, j, k, d, a, e, l, f int32
	if 1114110 < uint32(l0) {
		a = 21198224
		goto a
	}
	if uint32(l0) <= 210041 {
		goto c
	}
	if uint32(l0) < 917505 {
		goto b
	}
	if uint32(l0) <= 983040 {
		goto d
	}
	if uint32(l0) < 1048573 {
		goto b
	}
	d = 21198448
	if uint32(l0) < 1048577 {
		a = d
		goto a
	}
	if uint32(l0) < 1114109 {
		goto b
	}
	if l0 != 1114110 {
		a = d
		goto a
	}
b:
	a = 21198224
a:
	e = int32(*(*uint16)(unsafe.Add(b, uint32(a)+2)))
	if e != 0 {
		goto e
	}
	f = 2
f:
	return f & 255
c:
	if uint32(l0) <= 83526 {
		goto g
	}
	if uint32(l0) < 90368 {
		goto b
	}
	if uint32(l0) <= 101874 {
		goto h
	}
	if uint32(l0) < 110576 {
		goto b
	}
	c = 2
	j = *(*int32)(unsafe.Add(b, uint32(l0<<(uint(c)%32))+uint32(_consts[28])))
	a = j<<(uint(c)%32) + 21198224
	goto a
g:
	if uint32(l0) <= 57344 {
		goto i
	}
	if uint32(l0) < 63743 {
		goto b
	}
	h = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<1)+uint32(_consts[27]))))
	a = h<<2 + 21198224
	goto a
i:
	g = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<1)+uint32(_consts[26]))))
	a = g<<2 + 21198224
	goto a
h:
	i = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<1)+uint32(_consts[29]))))
	a = i<<2 + 21198224
	goto a
d:
	if uint32(l0) <= 917999 {
		goto j
	}
	if l0 != 983040 {
		goto b
	}
	a = 21198448
	goto a
j:
	k = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<1)+uint32(_consts[30]))))
	a = k<<2 + 21198224
	goto a
e:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(e<<2)+uint32(_consts[31]))))
	f = l
	goto f
}
func Fn3661(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, z, A, B, b, h, C, D, n, E, o, p, F, q, f, G int32
	var r, H, I, J, K, d, s, L, c, i, t, N, u, O, P, g int32
	var j, Q, R, S, k, v, e, T, w, U, l, x, V int32
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < 0 {
		goto g
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if A == 10 {
		goto h
	}
	b = l0
i:
	h = m.G0
	C = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(h) <= uint32(C) {
		goto j
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch n - 6 {
	case 0:
		l = 1
		goto a
	case 1, 2:
		goto k
	default:
	}
c:
	m.G0 = h
	x = 0
l:
	V = m.G0
	m.G0 = V + 32
	return x
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = B + 8
	goto i
j:
	Fn10096(m)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto c
	}
d:
	return 0
a:
	m.G0 = h
	x = l
	goto l
k:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if E != 0 {
		goto m
	}
	q = n
n:
	f = 0
	switch q&255 - 7 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		e = f
	}
b:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if T == 0 {
		l = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = U & -33
	l = e
	goto a
m:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p&32 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = p | 32
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	q = F
	goto n
e:
	if d == 0 {
		e = f
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if s == 0 {
		e = f
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c = L
	i = f
	t = s
q:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if N&4 != 0 {
		goto r
	}
	u = c + 24
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if O != 12 {
		g = c
		j = u
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	g = P
	j = u
f:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Q != 0 {
		goto s
	}
	k = i
t:
	v = t - 1
	if v != 0 {
		c = j
		i = k
		t = v
		goto q
	}
	e = k
	goto b
p:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(r)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)+56))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	d = J
	goto e
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	d = G
	goto e
r:
	g = c
	j = c + 16
	goto f
s:
	R = Fn3661(m, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	k = R + i
	goto t
}
func Fn3697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, v, a, w, r, x, f, d, g, h, s, i, y, z, j, k int32
	var l, n, t, o, A, B, p, q, u, C, e int32
	c = 0
	v = m.G0
	a = v - 272
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+264)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+268)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+260)) = l2
	if l1 == c {
		e = c
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(b, uint32(l3)+32))
	r = m.T0[w].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, a+268, a+264, a, 64, a+260)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if r != 0 {
		goto d
	}
e:
	C = *(*int32)(unsafe.Add(b, uint32(a)+264))
	if C != 0 {
		goto b
	}
	e = c
a:
	m.G0 = a + 272
	return e
c:
	return 0
d:
	f = 0
f:
	d = *(*int32)(unsafe.Add(b, uint32(a+f<<2)))
	g = 9684
	h = 10009
g:
	s = int32(uint32(g+h) >> 1)
	i = s & 2147483646
	y = *(*int32)(unsafe.Add(b, uint32(s<<2|4)+uint32(_consts[33])))
	if uint32(y) < uint32(d) {
		goto h
	}
	z = *(*int32)(unsafe.Add(b, uint32(i<<2)+uint32(_consts[33])))
	if uint32(z) <= uint32(d) {
		goto i
	}
	j = g
	k = i - 2
j:
	if j <= k {
		g = j
		h = k
		goto g
	}
	l = 10010
	n = 10945
k:
	t = int32(uint32(l+n) >> 1)
	o = t & 2147483646
	A = *(*int32)(unsafe.Add(b, uint32(t<<2|4)+uint32(_consts[33])))
	if uint32(A) < uint32(d) {
		goto l
	}
	B = *(*int32)(unsafe.Add(b, uint32(o<<2)+uint32(_consts[33])))
	if uint32(B) <= uint32(d) {
		goto m
	}
	p = l
	q = o - 2
n:
	if p <= q {
		l = p
		n = q
		goto k
	}
	e = c
	goto a
h:
	j = i + 2
	k = h
	goto j
i:
	e = 1
	goto a
m:
	u = f + 1
	if u != r {
		f = u
		goto f
	}
	goto e
l:
	p = o + 2
	q = n
	goto n
}
func Fn3758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.M
	var j, s, k, l, e, g, n, o, t, a, u, p, q, v, w, b int32
	var c, f, h, r, i int32
	j = *(*int32)(unsafe.Add(d, uint32(l0)))
	s = *(*int32)(unsafe.Add(d, uint32(l1)))
	k = j + s
	if s == 0 {
		goto c
	}
	if l3 == 0 {
		goto c
	}
	l = l2
	e = j
e:
	g = e + 1
	n = int32(*(*uint8)(unsafe.Add(d, uint32(e))))
	o = base.I32_extend8_s(n)
	if 0 <= o {
		c = g
		f = n
		goto b
	}
	t = 255
	if base.B2i32(uint32((o+95)&t) < 9)|base.B2i32(uint32((o+80)&t) < 72) == 0 {
		b = g
		goto a
	}
	if uint32(k) <= uint32(g) {
		b = g
		goto a
	}
	a = e + 2
	u = int32(*(*uint8)(unsafe.Add(d, uint32(e)+1)))
	if 93 < uint32((u+95)&255) {
		b = a
		goto a
	}
	p = u + n*192
	switch p - 31076 {
	case 0:
		c = a
		f = 12539
		goto b
	default:
	case 6:
		goto f
	}
	q = p - 24768
	if uint32(q-6497) < 10 {
		b = a
		goto a
	}
	v = p - 24832
	if v == 6499 {
		b = a
		goto a
	}
	if uint32(q-7321) < 38 {
		b = a
		goto a
	}
	if uint32(q-7675) < 10 {
		b = a
		goto a
	}
	w = int32(*(*uint16)(unsafe.Add(d, uint32(v<<1)+uint32(_consts[34]))))
	if w != 0 {
		c = a
		f = w
		goto b
	}
	b = a
a:
	c = b
	f = -1
b:
	*(*int32)(unsafe.Add(d, uint32(l))) = f
	h = l + 4
	if uint32(k) <= uint32(c) {
		r = h
		i = c
		goto d
	}
	if uint32(h) < uint32(l2+l3<<2) {
		l = h
		e = c
		goto e
	}
	r = h
	i = c
d:
	*(*int32)(unsafe.Add(d, uint32(l0))) = i
	*(*int32)(unsafe.Add(d, uint32(l1))) = k - i
	return (r - l2) >> 2
c:
	r = l2
	i = j
	goto d
f:
	c = a
	f = 8213
	goto b
}
func Fn3869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, u, v, w, x, y, z, o, O, P, A, B, p, q int32
	var r, C, s, f, b, g, D, Q, R, h, i, E, F, G, H, I int32
	var J, t, S, T, K, L, j, k, N, l, n int32
	c = l1 << 1
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(d-e) < uint32(c) {
		goto d
	}
	p = d
	q = e
e:
	if l1 == 0 {
		l = p
		n = q
		goto a
	}
	r = l0
	C = l1
	s = p
	f = q
	b = c - 2
f:
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(g) <= 65535 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	Fn3937(m, g, 2895, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(b) <= uint32(h-i) {
		j = h
		k = i
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	F = 1
	G = h - E - 16
	H = int32(uint32(G) >> (uint(F) % 32))
	if uint32(b) < uint32(H) {
		goto h
	}
	I = b
i:
	J = I + G
	t = Fn9507(m, E, F, J, 17)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if t == 0 {
		l = h
		n = i
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	K = 16
	L = t + K
	j = L + J
	k = L + (i - T) - K
c:
	N = C - 1
	if N != 0 {
		r = r + 4
		C = N
		s = j
		f = k
		b = b - 2
		goto f
	}
	l = j
	n = k
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	return
d:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = d - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(c) < uint32(x) {
		goto j
	}
	y = c
k:
	z = y + w
	o = Fn9507(m, u, v, z, 17)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if o == 0 {
		l = d
		n = e
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = o
	A = 16
	B = o + A
	p = B + z
	q = B + (e - P) - A
	goto e
j:
	y = x
	goto k
b:
	return
g:
	D = 8
	Q = g<<(uint(D)%32) | int32(uint32(g&65280)>>(uint(D)%32))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(Q)
	j = s
	k = f + 2
	goto c
h:
	I = H
	goto i
}
func Fn3964(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, f, q, r, s, d, e, t, u, v, w, x int32
	var y, z, c, g, A, B, C, D, E, h, F, G, H, I, i, J int32
	var K, L, N, j, O, P, Q, R, k, S, T, U, V, W, X int32
	l = m.G0
	b = l - 48
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[35]))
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
	B = *(*int32)(unsafe.Add(a, uint32(A)+52))
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, g, b+43)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 1 {
		goto h
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	if X == 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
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
	E = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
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
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
}
func Fn3977(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, c, b, o, p, q, j, r, s, t, f, g, u, v, w, x int32
	var y, z, A, B, k, C, D, E, F, l, h, d, e, G, n, H int32
	i = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	q = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if p == 8 {
		goto c
	}
	j = i
d:
	r = Fn9566(m, o, j, 9069318, c+-16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	g = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if g == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(x) <= 1 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	k = *(*int32)(unsafe.Add(a, uint32(B)))
	if k == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(F)+36))
	if l != 0 {
		goto h
	}
	h = 9357320
i:
	d = Fn28022(m, h)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	n = e + 16
	if d != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(d+n))) = uint8(H)
b:
	m.G0 = b - -64
	return
c:
	j = l0 + 16
	goto d
a:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(f)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	Fn11878(m, 0, 8916315, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	Fn11878(m, 0, 8895217, c+-48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	Fn11878(m, 0, 8895217, c+-32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	h = l
	goto i
j:
	base.MemoryCopy(m, n, h, d)
	goto k
}
func Fn3979(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, b, o, p, q, i, r, s, t, f, g, u, v, w, x int32
	var y, z, A, B, j, C, D, E, k, F, G, l, H, d, e, I int32
	var n, J int32
	h = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	q = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if p == 8 {
		goto c
	}
	i = h
d:
	r = Fn9566(m, o, i, 9069318, c+-16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	g = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if g == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(x) <= 1 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	j = *(*int32)(unsafe.Add(a, uint32(B)))
	if j == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	F = *(*int32)(unsafe.Add(a, uint32(k)+856))
	G = *(*int32)(unsafe.Add(a, uint32(F)+92))
	l = m.T0[G].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = Fn28022(m, l)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	n = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(d+n))) = uint8(J)
b:
	m.G0 = b - -64
	return
c:
	i = l0 + 16
	goto d
a:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(f)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	Fn11878(m, 0, 8916315, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	Fn11878(m, 0, 8895217, c+-48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	Fn11878(m, 0, 8895217, c+-32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	base.MemoryCopy(m, n, l, d)
	goto i
}
func Fn3981(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, c, b, o, p, q, j, r, s, t, f, g, u, v, w, x int32
	var y, z, A, B, k, C, D, E, l, F, G, h, H, d, e, I int32
	var n, J int32
	i = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	q = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if p == 8 {
		goto c
	}
	j = i
d:
	r = Fn9566(m, o, j, 9069318, c+-16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	g = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if g == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(x) <= 1 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	k = *(*int32)(unsafe.Add(a, uint32(B)))
	if k == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	F = *(*int32)(unsafe.Add(a, uint32(l)+856))
	G = *(*int32)(unsafe.Add(a, uint32(F)+108))
	h = m.T0[G].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	d = Fn28022(m, h)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	n = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(d+n))) = uint8(J)
b:
	m.G0 = b - -64
	return
c:
	j = l0 + 16
	goto d
a:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(f)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	Fn11878(m, 0, 8916315, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	Fn11878(m, 0, 8895217, c+-48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	Fn11878(m, 0, 8895217, c+-32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	base.MemoryCopy(m, n, h, d)
	goto i
}
func Fn4022(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, f, r, s, t, d, e, u, v, w, x, y int32
	var z, A, c, g, B, C, D, E, h, F, G, H, I, J, i, K int32
	var L, N, O, j, P, Q, R, S, k, T, U, V, W, l, X, Y int32
	var Z, aa, ab int32
	n = m.G0
	b = n - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if p == 8 {
		goto e
	}
	f = 0
f:
	r = Fn9566(m, o, f, 9069318, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(x) <= 1 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+100))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if J&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(i)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+108))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+116))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(k)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+108))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+112))
	Z = m.T0[Y].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn4099(m, R, V, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 48
	return
e:
	f = l0 + 16
	goto f
a:
	return
g:
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	Fn11878(m, 0, 8916315, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
h:
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
}
func Fn4058(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, n, o, p, h, q, r, s, d, f, t, u, v, w, x int32
	var y, z, i, j, A, B, C, k, D, E, F, G, H, I, g, J int32
	var e, K, L, l, N int32
	c = m.G0
	b = c + -64
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if o == 8 {
		goto d
	}
	h = 0
e:
	q = Fn9566(m, n, h, 9069318, c+-16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	f = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if f == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(w) <= 1 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	D = *(*int32)(unsafe.Add(a, uint32(k)+856))
	E = *(*int32)(unsafe.Add(a, uint32(D)+128))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto i
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b - -64
	return
d:
	h = l0 + 16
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
	Fn11878(m, 0, 8895217, c+-48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
h:
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	Fn11878(m, 0, 8895217, c+-32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
j:
	e = Fn9498(m, 1, 12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	L = *(*int32)(unsafe.Add(a, _consts[38]))
	l = Fn4122(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	*(*int32)(unsafe.Add(a, uint32(l-8))) = e
	goto b
i:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	g = Fn4108(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if g != 0 {
		goto j
	}
	goto c
	goto c
}
func Fn4164(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var T, f, x, U, y, V, z, l, W, X, A, B, Y, C, D, E int32
	var F, Z, b, i, aa, n, o, ab, p, q, r, G, H, I, s, J int32
	var t, ac, ad, j, c, ae, af, K, u, L, ag, N, ah, ai, O, aj int32
	var ak, P, d, al, v, Q, am, an, R, ao, ap, S, w, k, aq, ar int32
	var e, as, at, au, av, aw, g int32
	var h int64
	T = m.G0
	f = T - 48
	m.G0 = f
	x = 1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U != x {
		goto j
	}
	l = l0 + 48
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if W == 6 {
		goto k
	}
	A = 1
	B = Fn9547(m, l, A)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if B != 0 {
		b = B
		goto g
	}
	C = A
	D = l
	E = 9
	F = 4
l:
	Fn9530(m, E, C, 0, F, D)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	m.G0 = f + 48
	return
g:
	i = *(*int32)(unsafe.Add(a, _consts[39]))
	if i == 0 {
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aa == 0 {
		goto d
	}
	n = Fn28022(m, i)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[40]))
	if o == 0 {
		goto h
	}
	ab = Fn28022(m, o)
	a = m.M
	if uint32(ab) < uint32(n) {
		goto h
	}
	p = 0
	if n == p {
		t = p
		goto i
	}
	q = o
	r = i
	G = n
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if H == I {
		goto n
	}
	t = H - I
i:
	if t == 0 {
		goto d
	}
h:
	Fn11872(m, 2, 8776255, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
j:
	y = 1
	Fn9529(m, y, y)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		z = 0
		C = z
		D = 0
		E = x
		F = z
		goto l
	}
a:
	return
k:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	b = X
	goto g
d:
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if ad == 0 {
		goto o
	}
	j = 2
	c = Fn4248(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if c == 0 {
		g = j
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[42]))
	K = af + 24
	u = 0
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L == u {
		goto p
	}
	N = L
q:
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	ai = *(*int32)(unsafe.Add(a, _consts[43]))
	O = ai ^ N
	aj = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ak = base.I32_rem_u_s(O, aj)
	P = *(*int32)(unsafe.Add(a, uint32(ah+ak<<2)))
	if P == 0 {
		w = u
		goto e
	}
	d = P
r:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if al != O {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if c != v {
		goto s
	}
t:
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ao != 1 {
		w = R
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(R)+12))
	k = ap
u:
	if k == 0 {
		g = j
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+264)))
	if aq != 0 {
		g = j
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if ar == 1 {
		goto v
	}
w:
	g = 3
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto c
n:
	s = 1
	J = G - s
	if J != 0 {
		q = q + s
		r = r + s
		G = J
		goto m
	}
	t = p
	goto i
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
p:
	ag = Fn11774(m, c)
	a = m.M
	N = ag
	goto q
e:
	k = w
	goto u
x:
	w = u
	goto e
f:
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if S != 0 {
		d = S
		goto r
	}
	goto x
s:
	Q = *(*int32)(unsafe.Add(a, uint32(v)+12))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q != am {
		goto f
	}
	an = Fn28009(m, v+16, c+16, Q)
	a = m.M
	if an != 0 {
		goto f
	}
	goto t
v:
	e = f + 8
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if as&64 == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b
	au = Fn4247(m, k, f+8)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn11770(m, f+8)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if au != 0 {
		g = j
		goto b
	}
	goto w
y:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 1
	goto z
}
func Fn4181(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, v, h, w, x, k, y, l, f, n, b, z, c, A, B, e int32
	var C, D, d, E, o, p, q, r, F, G, g, H, s, t, i, I int32
	var J, u int32
	j = Fn11333(m, 25545976, base.I32_rotl(l0, int32(29)))
	a = m.M
	if j == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	h = v
e:
	if h == 0 {
		goto f
	}
	u = h
g:
	return u
d:
	h = 0
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	k = x | 1
	Fn4236(m, l0, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	f = w&-8 + 24
	n = l + f
	b = *(*int32)(unsafe.Add(a, _consts[45]))
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(n) <= uint32(z) {
		goto h
	}
	c = (n+4112)&-4096 - 17
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if A&64 != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B != 1 {
		goto b
	}
	e = Fn9495(m, b, 1, c, 24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D & -513
	g = e
c:
	*(*int32)(unsafe.Add(a, _consts[45])) = g
	H = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	s = g
	t = H
i:
	i = s + t
	if f != 0 {
		goto j
	}
k:
	I = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = I&-353 | 64
	J = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = J + f
	u = k
	goto g
a:
	return 0
h:
	s = b
	t = l
	goto i
b:
	d = Fn9490(m, c&-24+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(c) < uint32(o) {
		goto l
	}
	p = o
m:
	q = p + 1
	if q != 0 {
		goto n
	}
o:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if F&64 != 0 {
		g = d
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = G - 1
	g = d
	goto c
l:
	p = c
	goto m
n:
	r = 16
	base.MemoryCopy(m, d+r, b+r, q)
	goto o
j:
	base.MemoryCopy(m, i+16, l0, f)
	goto k
}
func Fn4202(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, t, j, k, d, l, n, g, u, o, e, v, c, w, p, x int32
	var y, h, f, z, i, q, A, r, b, B, C, D, E, F, G, H int32
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j&4194304 != 0 {
		goto e
	}
	if j&16777216 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto f
	}
	if e&1 != 0 {
		goto g
	}
	i = l2 + e
	q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if A != 0 {
		goto h
	}
	r = q | 320
i:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r & -33
	b = i
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if B == 0 {
		goto j
	}
	Fn11888(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	H = m.G0
	m.G0 = H + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn4241(m, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[46]))
	Fn12165(m, F, -1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != 0 {
		goto l
	}
	d = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == 0 {
		goto b
	}
	n = d + 4
	g = n
n:
	Fn4202(m, g, l1, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	o = g + 8
	if uint32(o) < uint32(n+l<<3) {
		g = o
		goto n
	}
	goto b
l:
	d = l2 + k
	goto m
a:
	return
f:
	b = 0
	goto c
g:
	v = *(*int32)(unsafe.Add(a, _consts[45]))
	c = v + e&-2
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if w != 0 {
		goto o
	}
	p = Fn4243(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if p != c {
		b = p
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = y + 17
	f = Fn4227(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f == 0 {
		goto k
	}
	if h != 0 {
		goto p
	}
q:
	*(*int64)(unsafe.Add(a, uint32(f))) = 2018634629121
	b = f
	goto c
o:
	b = c
	goto c
p:
	base.MemoryCopy(m, f, c, h)
	goto q
h:
	r = q&-321 | 64
	goto i
j:
	Fn4215(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4316(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, h, i, z, j, A, k, l, n, o, B, C, D, E, c int32
	var d, F, f, p, q, r, s, G, H, I, t, J, u, v, g, w int32
	var K, x int32
	var e int64
	y = m.G0
	b = y - 176
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-3) <= 4294967293 {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 7 {
		goto e
	}
	k = 9
	l = l0 + 48
	n = 1
	o = 6
f:
	Fn9530(m, k, n, 0, o, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 176
	return
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	D = Fn4315(m, C, b+48, 1, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = 0
	c = b + 8
	d = Fn12095(m, b+48, -1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	if d <= 0 {
		goto c
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
c:
	if d == -1 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u != 0 {
		goto i
	}
	v = d
j:
	if d != 0 {
		goto k
	}
	g = v
l:
	if h != 1 {
		goto m
	}
	w = 0
n:
	Fn4313(m, g, b+8, w)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	x = 4
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	goto b
d:
	i = 1
	Fn9529(m, i, 2)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		j = 0
		k = i
		l = 0
		n = j
		o = j
		goto f
	}
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	f = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[48])) = f
	p = *(*int32)(unsafe.Add(a, _consts[49]))
	if p == 0 {
		goto p
	}
	r = p
q:
	if uint32(f) <= 76 {
		goto r
	}
	s = 0
s:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[50]))))
	H = *(*int32)(unsafe.Add(a, uint32(r)+20))
	I = Fn27883(m, G+24459168, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	t = 2
	Fn8929(m, 0, t, 8580673, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	x = t
	goto o
p:
	q = 25711880
	*(*int32)(unsafe.Add(a, _consts[49])) = q
	r = q
	goto q
r:
	s = f
	goto s
i:
	v = u
	goto j
k:
	g = d
	goto l
m:
	w = l0 - -64
	goto n
}
func Fn4469(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, g, h, q, r, s, t, u, i, v, w, c int32
	var x, y, z, j, A, k, e, B, f, C int32
	var d, D, E int64
	l = m.G0
	b = l - 96
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
	o = Fn9565(m, n, 9291260, b+16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g-8)))
	q = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if q == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn4471(m, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if w == 0 {
		goto b
	}
	c = Fn9464(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = c
	D = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c))) = D
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	E = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = E
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z == 25639048 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = C + 1
b:
	m.G0 = b + 96
	return
a:
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(g)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 16
	Fn11878(m, 0, 8895041, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn9628(m, b+24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
d:
	j = Fn9474(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, j, k, int32(156))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	goto e
f:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
	goto g
}
func Fn4480(m *base.Module, l0 int32) {
	a := m.M
	var q, r, b, c, e, s, f, g, t, d, i, u, j, v, w, k int32
	var x, l, y, n, z, A, o, B, C, D, p, E, h, F, G, H int32
	var I, J int32
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto d
	}
e:
	J = m.G0
	m.G0 = J + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if c != 0 {
		goto f
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if o != 0 {
		goto h
	}
i:
	Fn4471(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p != 0 {
		goto j
	}
k:
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if h != 0 {
		goto l
	}
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if H&1 != 0 {
		goto n
	}
	Fn9443(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto e
f:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if e != 0 {
		goto p
	}
	l = c
q:
	Fn11320(m, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if z&1 != 0 {
		goto r
	}
	Fn9443(m, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto g
p:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = s << 1 & 8
	g = 24
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = t + ((g-f)*e + f) - g
	i = e
t:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if u == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if v < 0 {
		goto b
	}
	Fn11507(m, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	k = i - 1
	if k != 0 {
		d = d + (f - g)
		i = k
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	l = x
	goto q
a:
	return
r:
	Fn28045(m, n)
	a = m.M
	goto s
h:
	Fn11320(m, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn28045(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto i
j:
	Fn27116(m, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto k
l:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if F&1 != 0 {
		goto u
	}
	Fn9443(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto m
u:
	Fn28045(m, h)
	a = m.M
	goto v
n:
	Fn28045(m, b)
	a = m.M
	goto o
}
func Fn4516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, f, g, p, q, d, h, i, r, s, j, k, t, u, e int32
	var l, n, o, v, w, x int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l2 {
	case 0:
		j = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if uint32(j) < uint32(l1) {
			k = -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = k
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
			return k
		}
		*(*int32)(unsafe.Add(a, uint32(l3))) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
		u = t & 65527
		*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(u)
		return 0
	case 1:
		c = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if l1 < 0 {
			if uint32(c) < uint32(0-l1) {
				f = -1
				*(*int32)(unsafe.Add(a, uint32(l3))) = f
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
				return f
			}
			g = l1 + c
			*(*int32)(unsafe.Add(a, uint32(l3))) = g
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
			p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
			q = p & 65527
			*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(q)
			return 0
		}
		d = l1 + c
		h = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if uint32(h) < uint32(d) {
			i = -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = i
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
			return i
		}
		*(*int32)(unsafe.Add(a, uint32(l3))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
		r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
		s = r & 65527
		*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(s)
		return 0
	case 2:
		e = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if 0 < l1 {
			l = -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = l
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
			return l
		}
		if uint32(e) < uint32(0-l1) {
			n = -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = n
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
			return n
		}
		o = l1 + e
		*(*int32)(unsafe.Add(a, uint32(l3))) = o
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
		v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
		w = v & 65527
		*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(w)
		return 0
	default:
		x = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(l3))) = x
		return -1
	}
}
func Fn4791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, V, j, e, y, W, X, Y, Z, k, z, A, B, aa, C, ab int32
	var b, f, D, ac, l, E, F, ad, n, o, p, G, H, I, q, J int32
	var r, ae, af, c, K, L, N, O, ag, ah, s, t, ai, P, u, Q int32
	var g, h, aj, R, ak, al, S, v, T, w, i, am, an, ao, U, d int32
	_ = ag
	if l1 == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if B == 0 {
		goto e
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1+B)+15)))
	if aa != 47 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if C == 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	b = 0
	f = ab
	D = C * 24
k:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if ac == 0 {
		c = b
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+48))
	ad = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if uint32(ad) < uint32(l) {
		goto l
	}
	n = 0
	if l == n {
		r = n
		goto f
	}
	o = F + 16
	p = l1 + 16
	G = l
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if H == I {
		goto n
	}
	r = H - I
f:
	if r != 0 {
		goto o
	}
	ae = Fn4792(m, l3, E, l2, l4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	if ae == -1 {
		d = -1
		goto a
	}
	c = b + 1
b:
	K = 24
	L = D - K
	if L != 0 {
		b = c
		f = f + K
		D = L
		goto k
	}
	d = c
a:
	return d
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if x == 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	j = 0
	e = V
	y = x * 24
q:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if W != 0 {
		goto r
	}
	k = j
s:
	z = 24
	A = y - z
	if A != 0 {
		j = k
		e = e + z
		y = A
		goto q
	}
	d = k
	goto a
p:
	return 0
r:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = Fn4792(m, l3, X, l2, l4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if Y == -1 {
		d = -1
		goto a
	}
	k = j + 1
	goto s
c:
	return 0
e:
	N = l0 + 36
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if O == 0 {
		goto t
	}
	s = O
u:
	t = *(*int32)(unsafe.Add(a, uint32(N)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = *(*int32)(unsafe.Add(a, uint32(t+(ai|s)<<2)))
	if P == -1 {
		goto v
	}
	u = P + t
	Q = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if Q == l1 {
		w = u
		goto g
	}
	g = u
	h = Q
w:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aj != s {
		goto d
	}
	if h == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if R != ak {
		goto d
	}
	al = Fn28009(m, h+16, l1+16, R)
	a = m.M
	if al == 0 {
		w = g
		goto g
	}
d:
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if S == -1 {
		goto x
	}
	v = S + t
	T = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if T != l1 {
		g = v
		h = T
		goto w
	}
	w = v
g:
	i = w
h:
	if i == 0 {
		goto y
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	an = Fn4792(m, l3, am, l2, l4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	if an == -1 {
		goto z
	}
	U = 1
A:
	d = U
	goto a
j:
	return 0
l:
	c = b
	goto b
n:
	q = 1
	J = G - q
	if J != 0 {
		o = o + q
		p = p + q
		G = J
		goto m
	}
	r = n
	goto f
o:
	c = b
	goto b
t:
	ag = Fn11774(m, l1)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = ah
	goto u
v:
	i = 0
	goto h
x:
	i = 0
	goto h
y:
	return 0
z:
	U = -1
	goto A
}
func Fn4938(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, B, b, C, l, D, c, E, n, o, F, p, G, d, q, r int32
	var H, s, t, f, I, J, u, K, L, v, w, x, g, h, i, j int32
	var N, O, y, P, Q, R, z, S, k, A int32
	e = 0
	B = m.G0
	b = B - 16
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != 2 {
		goto g
	}
	c = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E != 6 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p != 0 {
		d = p
		goto c
	}
	G = *(*int32)(unsafe.Add(a, 12))
	s = 0
	t = G
i:
	f = l0 - -64
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if I == 4 {
		goto j
	}
	u = 2
	K = Fn9553(m, f, b+12, u)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto d
	}
	v = f
	w = u
	x = 0
k:
	g = v
	h = w
	i = x
	j = 9
e:
	Fn9530(m, j, h, 0, i, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
d:
	if t == 0 {
		goto l
	}
	y = s + 16
	P = Fn8912(m, y)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 21 <= uint32(z) {
		goto n
	}
	S = int32(*(*int16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[51]))))
	k = S
o:
	if 0 <= k {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, _consts[47]))
	if A == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	*(*int32)(unsafe.Add(a, _consts[52])) = A
	goto b
g:
	l = 2
	Fn9529(m, l, l)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		g = e
		h = e
		i = e
		j = 1
		goto e
	}
a:
	return
c:
	q = 16
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = Fn28022(m, d+q)
	a = m.M
	if r == H {
		s = d
		t = r
		goto i
	}
	g = c
	h = 1
	i = q
	j = 9
	goto e
h:
	n = 1
	o = Fn9547(m, c, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if o != 0 {
		d = o
		goto c
	}
	v = c
	w = n
	x = 16
	goto k
j:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	goto d
l:
	Fn9543(m, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	Fn8929(m, 0, 2, 8576910, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	goto b
n:
	*(*int32)(unsafe.Add(a, _consts[47])) = 28
	k = -1
	goto o
}
func Fn5205(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, g, c, o, p, q, h, e, i, r, s, j, t, u, b, v int32
	var w, x, y, z, A, k, l, B, C, D, f, E, F, G, H, I int32
	var J, K, L, N, d int32
	_ = w
	n = m.G0
	g = 16
	c = n - g
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	h = 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + h
	e = 2
	if p == h {
		goto e
	}
	i = 0
f:
	r = Fn9566(m, o, i, 9069318, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		d = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if t == 8 {
		goto g
	}
h:
	v = *(*int32)(unsafe.Add(a, _consts[54]))
	w = Fn9987(m, v, 8413250, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = e
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	m.G0 = c + 16
	return
e:
	i = l0 + g
	goto f
a:
	return
i:
	y = Fn5550(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 0 {
		goto j
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if k&2 != 0 {
		goto k
	}
	if k&1 == 0 {
		d = e
		goto b
	}
	C = Fn5451(m, b, 9352140, 17)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C < 0 {
		d = e
		goto b
	}
	f = Fn5463(m, b, c+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if f == 0 {
		d = e
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if F != 3 {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if G != 43 {
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if H == 79 {
		goto l
	}
d:
	Fn9443(m, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = e
	goto b
g:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	b = *(*int32)(unsafe.Add(a, uint32(u-8)))
	if b != 0 {
		goto i
	}
	goto h
j:
	Fn5017(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = e
	goto b
c:
	Fn5551(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(N)
	d = 3
	goto b
k:
	l = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if l != 0 {
		goto m
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = 0
	goto c
m:
	Fn9443(m, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	goto n
l:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	Fn9443(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 75 {
		d = e
		goto b
	}
	goto c
	goto c
}
func Fn5372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, b, s, i, t, d, u, v, w, j, x, g, k, y, z, e int32
	var l, c, A, B, h, f, n, o, C, D, E, F, G, H, p, I int32
	var J, K, q int32
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 1 {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch v - 6 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	o = 0
	Fn8929(m, o, 2, 8757824, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	q = -1
h:
	m.G0 = b + 16
	return q
e:
	i = 1
	Fn9529(m, i, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto c
	}
a:
	return 0
i:
	p = 0
	Fn8929(m, p, 2, 9288405, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = H
	q = 0
	goto h
f:
	Fn5445(m, b, 1, 9024108, 7)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn5486(m, b, E, l1, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	j = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if j == 0 {
		goto c
	}
	Fn5445(m, b, j, 9024108, 7)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	k = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if k == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e = z
	l = k
	c = 65535
j:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if A == 0 {
		f = c
		goto d
	}
	Fn5487(m, b, e, l1, l4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l4 == 0 {
		f = c
		goto d
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l4))))
	if c == 65535 {
		f = h
		goto d
	}
	if h != c {
		goto i
	}
	f = h
d:
	n = l - 1
	if n != 0 {
		e = e + (y<<1&8 ^ 24)
		l = n
		c = f
		goto j
	}
	goto b
	goto b
}
func Fn5589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, d, g, av, aw, q, ax, ay, az, b, c, aA, aB, H, r, s int32
	var i, aC, I, h, J, e, aD, K, L, j, N, t, u, aE, aF, O int32
	var k, P, aG, v, Q, R, S, T, w, aH, U, aI, V, l, W, x int32
	var y, aJ, aK, X, n, Y, aL, z, Z, aa, ab, ac, A, aM, ad, aN int32
	var ae, af, B, ag, C, D, aO, ah, o, ai, aj, E, aP, aQ, F, ak int32
	var al, G, aR, am, aS, f, an, aT, ao, aU, ap, aq, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, ar, a3, a4, a5, a6, a7, as, a8, a9, ba, at, p int32
	au = m.G0
	d = au - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = Fn11418(m, 8740230, 27)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		p = 0
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+108))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	b = q + az
	c = Fn9490(m, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(aB)+108))
	r = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if r != 0 {
		goto f
	}
g:
	if q != 0 {
		goto h
	}
i:
	s = 0
	if b <= s {
		h = s
		goto e
	}
	i = s
j:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c+i))))
	if aC == 123 {
		h = i
		goto e
	}
	I = i + 1
	if b != I {
		i = I
		goto j
	}
k:
	if b <= 0 {
		goto l
	}
	L = 0
	if b != 1 {
		goto m
	}
	T = c
	w = L
n:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	U = 8
	aI = int32(*(*uint16)(unsafe.Add(a, uint32((aH^int32(uint32(w&65280)>>(uint(U)%32)))<<1)+uint32(_consts[55]))))
	f = aI ^ w<<(uint(U)%32)
b:
	an = Fn11418(m, 8820396, 22)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if an <= 0 {
		goto o
	}
	ap = an
p:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	aq = 0
	aV = Fn5476(m, aq, aq, d+12, 9108561, 8877431, d)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a0 = Fn5932(m, g, base.I32_extend16_s(f&16383), aZ, aV)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if 0 <= a0 {
		goto q
	}
r:
	ar = 0
	Fn8929(m, ar, 8, 8399046, ar)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn9443(m, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	p = -1
d:
	m.G0 = d + 16
	return p
a:
	return 0
f:
	base.MemoryCopy(m, c, H+16, r)
	goto g
h:
	base.MemoryCopy(m, c+r, l1+16, q)
	goto i
s:
	if e <= 0 {
		goto t
	}
	ae = c + h
	af = 0
	if e != 1 {
		goto u
	}
	al = ae
	G = af
v:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	am = 8
	aS = int32(*(*uint16)(unsafe.Add(a, uint32((aR^int32(uint32(G&65280)>>(uint(am)%32)))<<1)+uint32(_consts[55]))))
	f = aS ^ G<<(uint(am)%32)
	goto b
c:
	if b <= 0 {
		goto w
	}
	V = 0
	if b != 1 {
		goto x
	}
	ac = c
	A = V
y:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	ad = 8
	aN = int32(*(*uint16)(unsafe.Add(a, uint32((aM^int32(uint32(A&65280)>>(uint(ad)%32)))<<1)+uint32(_consts[55]))))
	f = aN ^ A<<(uint(ad)%32)
	goto b
z:
	if h^-1+b == e {
		goto c
	}
	if e != 0 {
		goto s
	}
	goto c
e:
	if b == h {
		goto k
	}
	J = h + 1
	if b <= J {
		goto c
	}
	e = 0
A:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e+(c+J)))))
	if aD == 125 {
		goto z
	}
	K = e + 1
	if h^-1+b != K {
		e = K
		goto A
	}
	goto c
l:
	f = 0
	goto b
m:
	j = c
	N = b & 2147483646
	t = L
B:
	u = 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(j+u))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	O = 65280
	k = 8
	P = int32(*(*uint16)(unsafe.Add(a, uint32((aF^int32(uint32(t&O)>>(uint(k)%32)))<<(uint(u)%32))+uint32(_consts[55]))))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32((aE^int32(uint32((P^t<<(uint(k)%32))&O)>>(uint(k)%32)))<<(uint(u)%32))+uint32(_consts[55]))))
	v = aG ^ P<<(uint(k)%32)
	Q = 2
	R = j + Q
	S = N - Q
	if S != 0 {
		j = R
		N = S
		t = v
		goto B
	}
	if b&1 == 0 {
		f = v
		goto b
	}
	T = R
	w = v
	goto n
w:
	f = 0
	goto b
x:
	l = c
	W = b & 2147483646
	x = V
C:
	y = 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l+y))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	X = 65280
	n = 8
	Y = int32(*(*uint16)(unsafe.Add(a, uint32((aK^int32(uint32(x&X)>>(uint(n)%32)))<<(uint(y)%32))+uint32(_consts[55]))))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32((aJ^int32(uint32((Y^x<<(uint(n)%32))&X)>>(uint(n)%32)))<<(uint(y)%32))+uint32(_consts[55]))))
	z = aL ^ Y<<(uint(n)%32)
	Z = 2
	aa = l + Z
	ab = W - Z
	if ab != 0 {
		l = aa
		W = ab
		x = z
		goto C
	}
	if b&1 == 0 {
		f = z
		goto b
	}
	ac = aa
	A = z
	goto y
t:
	f = 0
	goto b
u:
	B = ae
	ag = e & 2147483646
	C = af
D:
	D = 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(B+D))))
	ah = 65280
	o = 8
	ai = int32(*(*uint16)(unsafe.Add(a, uint32((aO^int32(uint32(C&ah)>>(uint(o)%32)))<<(uint(D)%32))+uint32(_consts[55]))))
	aj = 2
	E = B + aj
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((ai^C<<(uint(o)%32))&ah)>>(uint(o)%32))^aP)<<(uint(D)%32))+uint32(_consts[55]))))
	F = aQ ^ ai<<(uint(o)%32)
	ak = ag - aj
	if ak != 0 {
		B = E
		ag = ak
		C = F
		goto D
	}
	if e&1 == 0 {
		f = F
		goto b
	}
	al = E
	G = F
	goto v
o:
	ao = 0
	Fn8929(m, ao, 8, 8553912, ao)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ap = 1440
	goto p
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn9443(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	as = Fn5911(m, g, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if as == 0 {
		goto F
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
	Fn5910(m, as, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		goto G
	}
	at = 0
H:
	p = at
	goto d
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
	if a2 == 0 {
		goto E
	}
	goto r
F:
	p = -1
	goto d
G:
	at = -1
	goto H
}
func Fn5628(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, f, c, q, r, s, g, t, u, h, v, w, i, j, x, b int32
	var d, y, e, z, A, B, C, D, k, E, l, F, G, H, n, I int32
	var o, J, K int32
	_ = B
	p = m.G0
	f = 16
	c = p - f
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if r == 8 {
		goto f
	}
	g = 0
g:
	t = Fn9566(m, q, g, 9069318, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if v != 8 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(w-8)))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if j != 0 {
		goto i
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
c:
	m.G0 = c + 16
	return
f:
	g = l0 + f
	goto g
a:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
i:
	x = m.G0
	b = x - 32
	m.G0 = b
	d = Fn9464(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(e)
	z = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	A = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(d)+19)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	B = Fn10036(m, j, b+16, b, e, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if D == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	l = E - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11804(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if H == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	o = I - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	m.G0 = b + 32
	goto c
}
func Fn5639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, c, n, o, p, q, d, r, f, s, t, u, v, g, w int32
	var h, x, y, z, i, A, j, B, C, D, k, E, l, F, G int32
	_ = t
	e = m.G0
	b = e + -64
	m.G0 = b
	if l3 <= 0 {
		goto b
	}
	c = Fn9464(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	q = int32(*(*uint16)(unsafe.Add(a, _consts[61])))
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	d = Fn9490(m, l1&-8+24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if l1 != 0 {
		goto e
	}
f:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+f))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	t = Fn10036(m, l2, e+-16, e+-32, 2, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if v == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+48))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	h = w - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11804(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if z == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	j = A - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if D == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	l = E - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
a:
	return
e:
	base.MemoryCopy(m, f, l0, l1)
	goto f
}
func Fn5972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q, r, s, f, t, g, u, v int32
	var w, x, y, z, A, c, B, d, C, h, D, E, F, G, H int32
	var e, I, J int64
	_ = G
	i = m.G0
	b = i - 16
	m.G0 = b
	e = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[62])))
	if base.B2i32(2 <= e)&base.B2i32(e&1 == 0) == 0 {
		goto d
	}
	n = Fn11264(m, base.I32_wrap_i64(int64(uint64(e)>>1)))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	p = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[63])))
	I = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[62])))
	q = Fn5532(m, p, b, I)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z)+120)))
	if A != 1 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[64])))
	G = Fn11308(m, F, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j)+120)))
	if k != 1 {
		goto g
	}
	Fn9593(m, l2+81952, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
a:
	return
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if s == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	g = t - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w)+120)))
	if x != 1 {
		goto h
	}
	Fn9593(m, l2+81952, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if B != 10 {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if h&65280 != 0 {
		goto j
	}
k:
	Fn11805(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	J = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
j:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
	goto k
}
func Fn6167(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, c, e, q, r, f, s, t, u, v, w, g, x, y int32
	var d, z, A, B, C, D, E, F, h, i, G, H, j, k, I, l int32
	var J, K, n, L, N, O, P, Q, R int32
	_, _, _ = v, D, Q
	o = m.G0
	b = o - 32
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(p-16)))
	if c == 0 {
		goto c
	}
	t = Fn9574(m, l1, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
	v = 25638380
	w = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(g)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+64))
	d = m.T0[y].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = w
	if d != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	P = *(*int32)(unsafe.Add(a, _consts[65]))
	Q = Fn10008(m, P, 0, 8503603, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	e = *(*int32)(unsafe.Add(a, _consts[8]))
	if e != 0 {
		goto e
	}
f:
	f = 0
	Fn11878(m, f, 8491231, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
e:
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	r = *(*int32)(unsafe.Add(a, _consts[65]))
	if q == r {
		goto b
	}
	goto f
a:
	return
d:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if A&1 == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto h
	}
	i = 0
i:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if G&8 != 0 {
		goto j
	}
	j = 0
k:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(k)+16))
	l = 0
	Fn10039(m, d, k, I, l, h, i, j, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	if K == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = L | 256
	goto b
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int32)(unsafe.Add(a, _consts[65]))
	D = Fn10008(m, C, 0, 9034710, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn11805(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
h:
	i = l0 + 48
	goto i
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	j = H
	goto k
}
func Fn6179(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, s, c, h, t, u, i, v, w, x, y, z, d int32
	var j, A, e, B, k, C, D, E, g, l, f, F, G, n, H, I int32
	var J, K, L, N, o, O int32
	_, _ = D, L
	p = m.G0
	b = p - 16
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(s-16)))
	if c == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if w != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
a:
	m.G0 = b + 16
	return
c:
	Fn9528(m)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto a
	}
b:
	return
d:
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	if h != 0 {
		goto f
	}
g:
	i = 0
	Fn11878(m, i, 8491231, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
f:
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	u = *(*int32)(unsafe.Add(a, _consts[65]))
	if t == u {
		goto a
	}
	goto g
e:
	x = Fn11261(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	z = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if z == 0 {
		goto a
	}
	d = 0
	j = 0
h:
	A = *(*int32)(unsafe.Add(a, uint32(c)+288))
	e = *(*int32)(unsafe.Add(a, uint32(A+d)))
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if B&268435456 != 0 {
		goto i
	}
	k = 25551368
j:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = Fn9574(m, b, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(g-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(g-16))) = e
	*(*int32)(unsafe.Add(a, uint32(g-12))) = e
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = f
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if F&64 != 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
	n = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = n
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+288))
	J = *(*int32)(unsafe.Add(a, uint32(I+d)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	L = Fn11293(m, H, K, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	o = j + 1
	O = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if uint32(o) < uint32(O) {
		d = d + 4
		j = o
		goto h
	}
	goto a
i:
	k = 25551364
	goto j
k:
	n = 6
	goto l
}
func Fn6312(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, c, j, k, f, l, n, o, g, p, q, r, s, t, u int32
	var v, w, x, d, y, z, A, B, C, D, h, E, e int32
	var F int64
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	c = Fn9465(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 5642809480346686303
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	f = Fn8017(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	n = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if n == 1 {
		goto c
	}
d:
	g = Fn8023(m, b+8, b+28, l0+l1, b+4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn8018(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
f:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if t != 0 {
		goto g
	}
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if v == 1 {
		goto i
	}
j:
	d = Fn9465(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = 778
	z = 25551872
	*(*int32)(unsafe.Add(a, _consts[69])) = d
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	F = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = F
	Fn11294(m, 25638224, c, z)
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
	h = D - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	e = 0
	return e - base.B2i32(g == e)&base.B2i32(l1 != e)
a:
	return 0
c:
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(o)
	goto d
e:
	Fn11805(m, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	goto f
g:
	Fn11805(m, 25551872)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto h
i:
	w = Fn11261(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	goto j
}
func Fn6315(m *base.Module) {
	a := m.M
	var r, I, c, J, g, K, e, s, L, N, t, O, u, v, f, h int32
	var P, Q, R, w, b, x, y, S, T, U, z, V, A, B, W, X int32
	var k, l, Y, C, n, D, i, j, Z, E, aa, ab, F, o, G, p int32
	var d, ac, q, ad, H, ae int32
	var af int64
	_ = W
	r = 0
	I = m.G0
	c = I - 32
	m.G0 = c
	J = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if J != 10 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[69]))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if K != 7 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+8))
	s = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	if s&65280 != 0 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if t != 0 {
		goto h
	}
i:
	Fn11805(m, c+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto j
	}
c:
	m.G0 = c + 32
	return
f:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = N + 1
	goto g
h:
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	u = t
	v = r
	f = O
	h = r
k:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if P&4 != 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	R = *(*int32)(unsafe.Add(a, uint32(f)+16))
	w = R
	b = Q
	x = h
	y = f + 24
m:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if S == 0 {
		goto a
	}
	if b == 0 {
		goto n
	}
	U = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if U != 10 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[69]))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if V != 7 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B == 0 {
		goto o
	}
	k = B
p:
	l = *(*int32)(unsafe.Add(a, uint32(A)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l+(Y|k)<<2)))
	if C == -1 {
		goto q
	}
	n = C + l
	D = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if D == b {
		p = n
		goto d
	}
	i = n
	j = D
r:
	Z = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if Z != k {
		goto b
	}
	if j == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if E != aa {
		goto b
	}
	ab = Fn28009(m, j+16, b+16, E)
	a = m.M
	if ab == 0 {
		p = i
		goto d
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if F == -1 {
		goto s
	}
	o = F + l
	G = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if G != b {
		i = o
		j = G
		goto r
	}
	p = o
d:
	d = p
e:
	if d == 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ac != 13 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	af = *(*int64)(unsafe.Add(a, uint32(q)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
a:
	H = u - 1
	if H != 0 {
		u = H
		v = b
		f = y
		h = x
		goto k
	}
	goto i
l:
	w = h
	b = v
	x = h + 1
	y = f + 16
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	Fn8929(m, 0, 2, 8954706, c)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		goto a
	}
j:
	return
o:
	W = Fn11774(m, b)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = X
	goto p
q:
	d = 0
	goto e
s:
	d = 0
	goto e
}
func Fn6419(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, B, j, e, k, l, f, C, n, g, o, h, p, D, E, F int32
	var q, G, H, d, r, s, t, u, b, v, c, I, w, J, K, x int32
	var y, i, L, z, N int32
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = j - 72
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k != 0 {
		goto e
	}
f:
	f = 0
	Fn11878(m, f, 8895068, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = f
g:
	g = *(*int32)(unsafe.Add(a, uint32(j-44)))
	if g != 0 {
		goto h
	}
	d = n
i:
	if d == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r == 0 {
		goto j
	}
	s = Fn28022(m, r)
	a = m.M
	t = 0
	if t < s {
		goto k
	}
	u = t
l:
	b = u
m:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 2 <= uint32(b) {
		goto n
	}
	if b != 0 {
		goto o
	}
	x = 25643204
p:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto c
	}
	i = y
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if L&64 != 0 {
		goto r
	}
	z = 262
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
c:
	return
d:
	Fn9528(m)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		return
	}
a:
	return
e:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != 0 {
		n = l
		goto g
	}
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	N = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	return
h:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o != 0 {
		goto t
	}
u:
	p = 0
	Fn11878(m, p, 8895068, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
v:
	if uint32(g) <= 3 {
		goto w
	}
	q = h
x:
	G = Fn6406(m, e, q, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = G
	goto i
t:
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	if h != 0 {
		goto v
	}
	goto u
w:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[70]))))
	F = *(*int32)(unsafe.Add(a, uint32(h+E)))
	q = F
	goto x
j:
	b = 0
	goto m
k:
	u = s
	goto l
n:
	c = Fn9504(m, b, 1, 24)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	w = c + 16
	if b != 0 {
		goto y
	}
z:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(b+w))) = uint8(J)
	i = c
	goto q
y:
	base.MemoryCopy(m, w, v, b)
	goto z
o:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	x = K<<2 + 25643280
	goto p
r:
	z = 6
	goto s
}
func Fn6489(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, i, b, f, j, k, l, n, o, d, p, q, r, g, s, t int32
	var u, c, v, h, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I int64
	_, _, _ = q, t, E
	e = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	f = 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 40
	k = Fn9565(m, j, 8703147, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(d-65) <= 4294967246 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if g == 0 {
		goto c
	}
	if 4294967246 < uint32(g-65) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[72]))
	t = Fn9987(m, s, 8736253, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
d:
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn6481(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
e:
	p = *(*int32)(unsafe.Add(a, _consts[72]))
	q = Fn9987(m, p, 8736410, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
c:
	c = Fn9490(m, d&120+24)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = c + 16
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	I = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	A = Fn27417(m, h, w, x, I, y, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
		G = *(*int32)(unsafe.Add(a, uint32(b)+36))
		H = 0
		*(*uint8)(unsafe.Add(a, uint32(h+G))) = uint8(H)
		goto b
	}
	Fn9443(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[72]))
	E = Fn9987(m, D, 8591181, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6505(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, g, h, i, j, k, l, n, o, p, q, r, b, s, d int32
	var e, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F int64
	f = m.G0
	c = f - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	h = Fn9565(m, g, 8514543, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l != 64 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if p != 32 {
		goto e
	}
	b = Fn9473(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 412316860416
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	u = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	C = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	E = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(t)
b:
	m.G0 = c + 32
	return
a:
	return
c:
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn6481(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
d:
	n = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn9541(m, n, 1, 8748365, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
e:
	q = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn9541(m, q, 2, 8748634, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6560(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aO, b, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, i, d, w int32
	var a0, x, a1, y, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, z, j int32
	var A, B, C, D, E, k, l, n, F, G, H, I, J, K, L, N int32
	var e, O, P, f, Q, R, g, S, T, h, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, o, p, ar, as, at, au, av, aw, ax, ay, q, r, az, aA, aB int32
	var aC, aD, aE, aF, s, t, aG, aH, aI, aJ, aK, aL, u, v, aM, aN int32
	var c, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl int64
	aO = m.G0
	b = aO - 96
	m.G0 = b
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 40
	aQ = Fn9565(m, aP, 8514543, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == -1 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aU != 24 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aX != 32 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d = *(*int32)(unsafe.Add(a, uint32(b)+36))
	w = 12
	a0 = *(*int32)(unsafe.Add(a, uint32(i+w)))
	x = 8
	a1 = *(*int32)(unsafe.Add(a, uint32(i+x)))
	y = 4
	a2 = *(*int32)(unsafe.Add(a, uint32(i+y)))
	a3 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	a4 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	a5 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	a7 = *(*int32)(unsafe.Add(a, uint32(d+w)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d+x)))
	a9 = *(*int32)(unsafe.Add(a, uint32(d+y)))
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	z = ba
	j = bb
	A = 857760878
	B = 1634760805
	C = 2036477234
	D = a0
	E = a2
	k = a7
	l = a8
	n = a9
	F = a3
	G = a4
	H = a6
	I = 1797285236
	J = a1
	K = a5
	L = 10
f:
	N = j + B
	e = 16
	O = base.I32_rotl(z^N, e)
	P = O + H
	f = 12
	Q = base.I32_rotl(P^j, f)
	R = Q + N
	g = 8
	S = base.I32_rotl(R^O, g)
	T = S + P
	h = 7
	U = base.I32_rotl(T^Q, h)
	V = k + I
	W = base.I32_rotl(D^V, e)
	X = W + F
	Y = base.I32_rotl(X^k, f)
	Z = Y + V
	aa = U + Z
	ab = C + l
	ac = base.I32_rotl(J^ab, e)
	ad = ac + G
	ae = base.I32_rotl(ad^l, f)
	af = ae + ab
	ag = base.I32_rotl(af^ac, g)
	ah = base.I32_rotl(aa^ag, e)
	ai = A + n
	aj = base.I32_rotl(E^ai, e)
	ak = aj + K
	al = base.I32_rotl(ak^n, f)
	am = al + ai
	an = base.I32_rotl(am^aj, g)
	ao = an + ak
	ap = ah + ao
	aq = base.I32_rotl(ap^U, f)
	o = aq + aa
	p = base.I32_rotl(o^ah, g)
	ar = p + ap
	as = base.I32_rotl(W^Z, g)
	at = as + X
	au = base.I32_rotl(at^Y, h)
	av = au + af
	aw = base.I32_rotl(av^an, e)
	ax = aw + T
	ay = base.I32_rotl(ax^au, f)
	q = ay + av
	r = base.I32_rotl(q^aw, g)
	az = r + ax
	aA = ad + ag
	aB = base.I32_rotl(aA^ae, h)
	aC = aB + am
	aD = base.I32_rotl(aC^S, e)
	aE = aD + at
	aF = base.I32_rotl(aE^aB, f)
	s = aF + aC
	t = base.I32_rotl(s^aD, g)
	aG = t + aE
	aH = base.I32_rotl(al^ao, h)
	aI = aH + R
	aJ = base.I32_rotl(aI^as, e)
	aK = aJ + aA
	aL = base.I32_rotl(aK^aH, f)
	u = aL + aI
	v = base.I32_rotl(u^aJ, g)
	aM = v + aK
	aN = L - 1
	if aN != 0 {
		z = t
		j = base.I32_rotl(ar^aq, h)
		A = s
		B = u
		C = q
		D = v
		E = r
		k = base.I32_rotl(az^ay, h)
		l = base.I32_rotl(aG^aF, h)
		n = base.I32_rotl(aM^aL, h)
		F = aG
		G = aM
		H = az
		I = o
		J = p
		K = ar
		L = aN
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+44))) = u
	*(*int32)(unsafe.Add(a, uint32(b+72))) = v
	*(*int32)(unsafe.Add(a, uint32(b+68))) = p
	*(*int32)(unsafe.Add(a, uint32(b+64))) = r
	*(*int32)(unsafe.Add(a, uint32(b+60))) = t
	*(*int32)(unsafe.Add(a, uint32(b+56))) = o
	*(*int32)(unsafe.Add(a, uint32(b+52))) = q
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b+76))) = 1
	bf = *(*int64)(unsafe.Add(a, uint32(i+16)))
	*(*int64)(unsafe.Add(a, uint32(b+88))) = 0
	*(*int64)(unsafe.Add(a, uint32(b+80))) = bf
	c = Fn9470(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 223338299392
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(bd)
	bg = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bl
	be = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = be
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
b:
	m.G0 = b + 96
	return
a:
	return
c:
	aS = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn6481(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
d:
	aV = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn9541(m, aV, 1, 8749345, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
e:
	aY = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn9541(m, aY, 2, 8748181, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6576(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cJ, c, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, ax, bd, b, ay, e, d, c0, c1, X, c2, c3, be, bf, c4 int32
	var Y, G, Z, az, bg, bh, c5, aA, aa, aB, aC, c6, bi, ab, bj, aD int32
	var i, j, bk, bl, c7, c8, bm, bn, c9, da, bo, bp, H, db, dc, bq int32
	var I, ac, J, aE, ad, br, bs, dd, aF, ae, aG, aH, de, bt, af, bu int32
	var aI, k, l, bv, df, bw, bx, dg, dh, by, di, bz, bA, K, dj, dk int32
	var bB, L, ag, N, aJ, ah, bC, bD, dl, aK, ai, aL, aM, dm, bE, aj int32
	var bF, aN, n, o, bG, dn, bH, bI, do, dp, bJ, dq, bK, bL, O, dr int32
	var ds, bM, P, ak, Q, aO, al, bN, bO, dt, aP, am, aQ, aR, du, bP int32
	var an, bQ, aS, p, q, bR, dv, bS, bT, dw, dx, bU, dy, bV, bW, aT int32
	var aU, bX, bY, aV, r, ao, s, dz, dA, dB, bZ, b0, b1, t, aW, u int32
	var ap, dC, dD, dE, b2, b3, b4, v, aX, w, aq, dF, dG, dH, b5, b6 int32
	var b7, x, aY, y, ar, dI, dJ, dK, b8, b9, ca, z, aZ, A, as, dL int32
	var dM, dN, cb, cc, cd, B, a0, C, at, dO, dP, dQ, ce, cf, cg, R int32
	var ch, S, ci, dR, cj, a1, au, ck, g, h, dS, dT, f, a2, cl, D int32
	var av, a3, cm, cn, co, a4, cp, cq, cr, cs, T, U, ct, cu, a5, a6 int32
	var cv, dU, a7, cw, cx, cy, a8, cz, E, F, cA, dV, cB, cC, dW, dX int32
	var cD, dY, cE, cF, aw, a9, cG, ba, bb, cH, dZ, bc, d0, d1, d2, V int32
	var W, d3, cI, d4 int32
	var d5, d6 int64
	_, _, _, _, _, _, _, _ = dB, dE, dH, dK, dN, dQ, dR, d1
	cJ = m.G0
	c = cJ - 112
	m.G0 = c
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 96
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 104
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 108
	cL = Fn9565(m, cK, 8514543, c)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL == -1 {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if cP != 16 {
		goto n
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cU = Fn27546(m, c+80, cS, cT)
	a = m.M
	if cU != 0 {
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+100))
	cY = *(*int32)(unsafe.Add(a, _consts[73]))
	m.T0[cY].(func(*base.Module, int32, int32, int32))(m, c - -64, c+80, cX)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	ax = c + 16
	bd = -64
	b = c - bd
	ay = 0
	e = m.G0
	d = e + bd
	d5 = *(*int64)(unsafe.Add(a, uint32(b)))
	d6 = int64(*(*uint32)(unsafe.Add(a, uint32(b+8))))
	if d5|(d6^4294901760) != 0 {
		goto p
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	Y = c4
	G = ay
	Z = d
	az = 1
q:
	bg = 10
	bh = base.I32_div_u_s(Y, bg)
	c5 = Y - bh*bg | 48
	*(*uint8)(unsafe.Add(a, uint32(G+(e+-4)))) = uint8(c5)
	aA = 1
	aa = G + aA
	if 9 < uint32(Y) {
		Y = bh
		G = aa
		Z = Z + aA
		az = az + aA
		goto q
	}
	if 2147483646 < uint32(G) {
		H = d
		goto d
	}
	if (Z+1)&3 != 0 {
		goto r
	}
	bj = aa
	aD = d
s:
	if uint32(G) < 3 {
		H = aD
		goto d
	}
	i = bj + d + 56
	j = aD
t:
	bk = 3
	bl = j + bk
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(c7)
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(i+bk))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(c8)
	bm = 1
	bn = 2
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(i+bn))))
	*(*uint8)(unsafe.Add(a, uint32(j+bm))) = uint8(c9)
	da = int32(*(*uint8)(unsafe.Add(a, uint32(i+bm))))
	*(*uint8)(unsafe.Add(a, uint32(j+bn))) = uint8(da)
	bo = 4
	bp = j + bo
	if bl != Z {
		i = i - bo
		j = bp
		goto t
	}
	H = bp
d:
	db = 46
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(db)
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	bq = 1
	I = H + bq
	ac = dc
	J = 0
	aE = bq
	ad = I
u:
	br = 10
	bs = base.I32_div_u_s(ac, br)
	dd = ac - bs*br | 48
	*(*uint8)(unsafe.Add(a, uint32(J+(e+-4)))) = uint8(dd)
	aF = 1
	ae = J + aF
	if 9 < uint32(ac) {
		ac = bs
		J = ae
		aE = aE + aF
		ad = ad + aF
		goto u
	}
	if 2147483646 < uint32(J) {
		K = I
		goto e
	}
	if (ad-H)&3 != 0 {
		goto v
	}
	bu = ae
	aI = I
w:
	if uint32(J) < 3 {
		K = aI
		goto e
	}
	k = bu + d + 56
	l = aI
x:
	bv = 3
	df = int32(*(*uint8)(unsafe.Add(a, uint32(k+bv))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(df)
	bw = 1
	bx = 2
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(k+bx))))
	*(*uint8)(unsafe.Add(a, uint32(l+bw))) = uint8(dg)
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(k+bw))))
	*(*uint8)(unsafe.Add(a, uint32(l+bx))) = uint8(dh)
	by = l + bv
	di = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(di)
	bz = 4
	bA = l + bz
	if by != ad {
		k = k - bz
		l = bA
		goto x
	}
	K = bA
e:
	dj = 46
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(dj)
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	bB = 1
	L = K + bB
	ag = dk
	N = 0
	aJ = bB
	ah = L
y:
	bC = 10
	bD = base.I32_div_u_s(ag, bC)
	dl = ag - bD*bC | 48
	*(*uint8)(unsafe.Add(a, uint32(N+(e+-4)))) = uint8(dl)
	aK = 1
	ai = N + aK
	if 9 < uint32(ag) {
		ag = bD
		N = ai
		aJ = aJ + aK
		ah = ah + aK
		goto y
	}
	if 2147483646 < uint32(N) {
		O = L
		goto f
	}
	if (ah-K)&3 != 0 {
		goto z
	}
	bF = ai
	aN = L
A:
	if uint32(N) < 3 {
		O = aN
		goto f
	}
	n = bF + d + 56
	o = aN
B:
	bG = 3
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(n+bG))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(dn)
	bH = 1
	bI = 2
	do = int32(*(*uint8)(unsafe.Add(a, uint32(n+bI))))
	*(*uint8)(unsafe.Add(a, uint32(o+bH))) = uint8(do)
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(n+bH))))
	*(*uint8)(unsafe.Add(a, uint32(o+bI))) = uint8(dp)
	bJ = o + bG
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(dq)
	bK = 4
	bL = o + bK
	if bJ != ah {
		n = n - bK
		o = bL
		goto B
	}
	O = bL
f:
	dr = 46
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(dr)
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	bM = 1
	P = O + bM
	ak = ds
	Q = 0
	aO = bM
	al = P
C:
	bN = 10
	bO = base.I32_div_u_s(ak, bN)
	dt = ak - bO*bN | 48
	*(*uint8)(unsafe.Add(a, uint32(Q+(e+-4)))) = uint8(dt)
	aP = 1
	am = Q + aP
	if 9 < uint32(ak) {
		ak = bO
		Q = am
		aO = aO + aP
		al = al + aP
		goto C
	}
	if 2147483646 < uint32(Q) {
		aT = P
		goto g
	}
	if (al-O)&3 != 0 {
		goto D
	}
	bQ = am
	aS = P
E:
	if uint32(Q) < 3 {
		aT = aS
		goto g
	}
	p = bQ + d + 56
	q = aS
F:
	bR = 3
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(p+bR))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dv)
	bS = 1
	bT = 2
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(p+bT))))
	*(*uint8)(unsafe.Add(a, uint32(q+bS))) = uint8(dw)
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(p+bS))))
	*(*uint8)(unsafe.Add(a, uint32(q+bT))) = uint8(dx)
	bU = q + bR
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(dy)
	bV = 4
	bW = q + bV
	if al != bU {
		p = p - bV
		q = bW
		goto F
	}
	aT = bW
g:
	aU = aT - d
	if uint32(aU) < 46 {
		goto G
	}
	bc = 0
h:
	if bc == 0 {
		goto H
	}
	V = Fn28022(m, c+16)
	a = m.M
	W = Fn9490(m, V&-8+24)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(W))) = 94489280513
	cI = W + 16
	if V != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	d4 = 0
	*(*uint8)(unsafe.Add(a, uint32(V+cI))) = uint8(d4)
b:
	m.G0 = c + 112
	return
a:
	return
m:
	cN = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn6481(m, cN)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto b
n:
	cQ = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn9541(m, cQ, 2, 8747568, 0)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto b
o:
	cV = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn9541(m, cV, 1, 8510929, 0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto b
i:
	if bb != 0 {
		goto K
	}
L:
	dZ = 0
	*(*uint8)(unsafe.Add(a, uint32(ax+cH))) = uint8(dZ)
	bc = ax
	goto h
G:
	bb = aU + 1
	cH = aU
	goto i
j:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if dz|dA != 0 {
		goto M
	}
	if ao < 0 {
		goto N
	}
	b1 = ao
O:
	t = s
	aW = aV
	u = r + 1
	ap = b1
P:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if dC|dD != 0 {
		goto Q
	}
	if ap < 0 {
		goto R
	}
	b4 = ap
S:
	v = t
	aX = aW
	w = u + 1
	aq = b4
T:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if dF|dG != 0 {
		goto U
	}
	if aq < 0 {
		goto V
	}
	b7 = aq
W:
	x = v
	aY = aX
	y = w + 1
	ar = b7
X:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	if dI|dJ != 0 {
		goto Y
	}
	if ar < 0 {
		goto Z
	}
	ca = ar
aa:
	z = x
	aZ = aY
	A = y + 1
	as = ca
ab:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if dL|dM != 0 {
		goto ac
	}
	if as < 0 {
		goto ad
	}
	cd = as
ae:
	B = z
	a0 = aZ
	C = A + 1
	at = cd
af:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	if dO|dP != 0 {
		goto ag
	}
	if at < 0 {
		goto ah
	}
	cg = at
ai:
	R = B
	ch = a0
	S = C + 1
	ci = cg
aj:
	dR = base.B2i32(uint32(R) < uint32(S))
	if uint32(R) < uint32(S) {
		goto ak
	}
	cj = ch
al:
	if uint32(R) < uint32(S) {
		goto am
	}
	a1 = R
an:
	if uint32(a1) < 2 {
		goto ao
	}
	au = cj
ap:
	ck = au + a1
	g = d
	h = ay
aq:
	if au == h {
		goto ar
	}
	if h == 0 {
		f = g
		goto k
	}
	if base.B2i32(h == ck)&base.B2i32(0 <= au) != 0 {
		f = g
		goto k
	}
	dT = 58
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dT)
	f = g + 1
k:
	a2 = 1
	cl = b + h<<(uint(a2)%32)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(cl+a2))))
	a3 = av & 15
	if uint32(a3) < 10 {
		goto as
	}
	cm = a3 + 87
at:
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(cm)
	if uint32(av|D<<8) < 16 {
		T = a2
		U = f
		goto c
	}
	cn = int32(uint32(av) >> 4)
	if uint32(av) < 160 {
		goto au
	}
	co = cn + 87
av:
	*(*uint8)(unsafe.Add(a, uint32(d)+61)) = uint8(co)
	if D == 0 {
		goto aw
	}
	a4 = D & 15
	if uint32(a4) < 10 {
		goto ax
	}
	cp = a4 + 87
ay:
	*(*uint8)(unsafe.Add(a, uint32(d)+62)) = uint8(cp)
	if uint32(D) < 16 {
		goto az
	}
	cq = 4
	cr = int32(uint32(D) >> (uint(cq) % 32))
	if uint32(D) < 160 {
		goto aA
	}
	cs = cr + 87
aB:
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(cs)
	T = cq
	U = f + 3
c:
	ct = U - f
	cu = (ct + 1) & 3
	if cu != 0 {
		goto aC
	}
	a8 = f
	cz = T
aD:
	if uint32(ct) < 3 {
		aw = a8
		a9 = h
		goto l
	}
	E = a8
	F = cz + (e + -8)
aE:
	cA = 3
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(F+cA))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(dV)
	cB = 1
	cC = 2
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(F+cC))))
	*(*uint8)(unsafe.Add(a, uint32(E+cB))) = uint8(dW)
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(F+cB))))
	*(*uint8)(unsafe.Add(a, uint32(E+cC))) = uint8(dX)
	cD = E + cA
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(cD))) = uint8(dY)
	cE = 4
	cF = E + cE
	if cD != U {
		E = cF
		F = F - cE
		goto aE
	}
	aw = cF
	a9 = h
l:
	cG = a9 + 1
	if cG < 8 {
		g = aw
		h = cG
		goto aq
	}
	ba = aw - d
	if uint32(ba) < 46 {
		bb = ba
		cH = ba
		goto i
	}
	bc = 0
	goto h
aF:
	if X != 0 {
		goto aG
	}
	bX = 2
aH:
	bY = 0
	aV = -1
	r = bX
	ao = base.B2i32(X != bY)
	s = bY
	goto j
p:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	X = c0 | c1
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if c2|c3 == 0 {
		goto aF
	}
	be = -1
	if X != 0 {
		goto aI
	}
	bf = 0
aJ:
	aV = bf
	r = ay
	ao = be
	s = base.B2i32(X == 0)
	goto j
aI:
	bf = be
	goto aJ
r:
	aB = 0
	aC = e + -5
aK:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+aC))))
	*(*uint8)(unsafe.Add(a, uint32(aB+d))) = uint8(c6)
	bi = 1
	ab = aB + bi
	if az&3 != ab {
		aB = ab
		aC = aC - bi
		goto aK
	}
	bj = aa - ab
	aD = ab + d
	goto s
v:
	aG = 0
	aH = e + -5
aL:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ae+aH))))
	*(*uint8)(unsafe.Add(a, uint32(aG+I))) = uint8(de)
	bt = 1
	af = aG + bt
	if aE&3 != af {
		aG = af
		aH = aH - bt
		goto aL
	}
	bu = ae - af
	aI = af + I
	goto w
z:
	aL = 0
	aM = e + -5
aM:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(ai+aM))))
	*(*uint8)(unsafe.Add(a, uint32(aL+L))) = uint8(dm)
	bE = 1
	aj = aL + bE
	if aJ&3 != aj {
		aL = aj
		aM = aM - bE
		goto aM
	}
	bF = ai - aj
	aN = aj + L
	goto A
D:
	aQ = 0
	aR = e + -5
aN:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(am+aR))))
	*(*uint8)(unsafe.Add(a, uint32(aQ+P))) = uint8(du)
	bP = 1
	an = aQ + bP
	if aO&3 != an {
		aQ = an
		aR = aR - bP
		goto aN
	}
	bQ = am - an
	aS = an + P
	goto E
aG:
	bX = 1
	goto aH
M:
	dB = base.B2i32(uint32(s) < uint32(r))
	if uint32(s) < uint32(r) {
		goto aO
	}
	bZ = s
aP:
	if uint32(s) < uint32(r) {
		goto aQ
	}
	b0 = aV
aR:
	t = bZ
	aW = b0
	u = 0
	ap = -1
	goto P
aO:
	bZ = r
	goto aP
aQ:
	b0 = ao
	goto aR
N:
	b1 = 2
	goto O
Q:
	dE = base.B2i32(uint32(t) < uint32(u))
	if uint32(t) < uint32(u) {
		goto aS
	}
	b2 = t
aT:
	if uint32(t) < uint32(u) {
		goto aU
	}
	b3 = aW
aV:
	v = b2
	aX = b3
	w = 0
	aq = -1
	goto T
aS:
	b2 = u
	goto aT
aU:
	b3 = ap
	goto aV
R:
	b4 = 3
	goto S
U:
	dH = base.B2i32(uint32(v) < uint32(w))
	if uint32(v) < uint32(w) {
		goto aW
	}
	b5 = v
aX:
	if uint32(v) < uint32(w) {
		goto aY
	}
	b6 = aX
aZ:
	x = b5
	aY = b6
	y = 0
	ar = -1
	goto X
aW:
	b5 = w
	goto aX
aY:
	b6 = aq
	goto aZ
V:
	b7 = 4
	goto W
Y:
	dK = base.B2i32(uint32(x) < uint32(y))
	if uint32(x) < uint32(y) {
		goto a0
	}
	b8 = x
a1:
	if uint32(x) < uint32(y) {
		goto a2
	}
	b9 = aY
a3:
	z = b8
	aZ = b9
	A = 0
	as = -1
	goto ab
a0:
	b8 = y
	goto a1
a2:
	b9 = ar
	goto a3
Z:
	ca = 5
	goto aa
ac:
	dN = base.B2i32(uint32(z) < uint32(A))
	if uint32(z) < uint32(A) {
		goto a4
	}
	cb = z
a5:
	if uint32(z) < uint32(A) {
		goto a6
	}
	cc = aZ
a7:
	B = cb
	a0 = cc
	C = 0
	at = -1
	goto af
a4:
	cb = A
	goto a5
a6:
	cc = as
	goto a7
ad:
	cd = 6
	goto ae
ag:
	dQ = base.B2i32(uint32(B) < uint32(C))
	if uint32(B) < uint32(C) {
		goto a8
	}
	ce = B
a9:
	if uint32(B) < uint32(C) {
		goto ba
	}
	cf = a0
bb:
	R = ce
	ch = cf
	S = 0
	ci = -1
	goto aj
a8:
	ce = C
	goto a9
ba:
	cf = at
	goto bb
ah:
	cg = 7
	goto ai
ak:
	cj = ci
	goto al
am:
	a1 = S
	goto an
ao:
	au = -1
	goto ap
ar:
	dS = 14906
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(dS)
	aw = g + 2
	a9 = ck - 1
	goto l
as:
	cm = a3 | 48
	goto at
au:
	co = cn | 48
	goto av
aw:
	T = 2
	U = f + 1
	goto c
ax:
	cp = a4 | 48
	goto ay
az:
	T = 3
	U = f + 2
	goto c
aA:
	cs = cr | 48
	goto aB
aC:
	a5 = f
	a6 = T
	cv = cu
bc:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(a6+(e+-5)))))
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(dU)
	a7 = 1
	cw = a5 + a7
	cx = a6 - a7
	cy = cv - a7
	if cy != 0 {
		a5 = cw
		a6 = cx
		cv = cy
		goto bc
	}
	a8 = cw
	cz = cx
	goto aD
K:
	base.MemoryCopy(m, ax, d, bb)
	goto L
H:
	d0 = *(*int32)(unsafe.Add(a, _consts[72]))
	d1 = Fn9987(m, d0, 8591181, 0)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto b
I:
	base.MemoryCopy(m, cI, c+16, V)
	goto J
}
func Fn6577(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cJ, c, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, ax, bd, b, ay, e, d, c0, c1, X, c2, c3, be, bf, c4 int32
	var Y, G, Z, az, bg, bh, c5, aA, aa, aB, aC, c6, bi, ab, bj, aD int32
	var i, j, bk, bl, c7, c8, bm, bn, c9, da, bo, bp, H, db, dc, bq int32
	var I, ac, J, aE, ad, br, bs, dd, aF, ae, aG, aH, de, bt, af, bu int32
	var aI, k, l, bv, df, bw, bx, dg, dh, by, di, bz, bA, K, dj, dk int32
	var bB, L, ag, N, aJ, ah, bC, bD, dl, aK, ai, aL, aM, dm, bE, aj int32
	var bF, aN, n, o, bG, dn, bH, bI, do, dp, bJ, dq, bK, bL, O, dr int32
	var ds, bM, P, ak, Q, aO, al, bN, bO, dt, aP, am, aQ, aR, du, bP int32
	var an, bQ, aS, p, q, bR, dv, bS, bT, dw, dx, bU, dy, bV, bW, aT int32
	var aU, bX, bY, aV, r, ao, s, dz, dA, dB, bZ, b0, b1, t, aW, u int32
	var ap, dC, dD, dE, b2, b3, b4, v, aX, w, aq, dF, dG, dH, b5, b6 int32
	var b7, x, aY, y, ar, dI, dJ, dK, b8, b9, ca, z, aZ, A, as, dL int32
	var dM, dN, cb, cc, cd, B, a0, C, at, dO, dP, dQ, ce, cf, cg, R int32
	var ch, S, ci, dR, cj, a1, au, ck, g, h, dS, dT, f, a2, cl, D int32
	var av, a3, cm, cn, co, a4, cp, cq, cr, cs, T, U, ct, cu, a5, a6 int32
	var cv, dU, a7, cw, cx, cy, a8, cz, E, F, cA, dV, cB, cC, dW, dX int32
	var cD, dY, cE, cF, aw, a9, cG, ba, bb, cH, dZ, bc, d0, d1, d2, V int32
	var W, d3, cI, d4 int32
	var d5, d6 int64
	_, _, _, _, _, _, _, _ = dB, dE, dH, dK, dN, dQ, dR, d1
	cJ = m.G0
	c = cJ - 112
	m.G0 = c
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 96
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 104
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 108
	cL = Fn9565(m, cK, 8514543, c)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL == -1 {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if cP != 16 {
		goto n
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cU = Fn27546(m, c+80, cS, cT)
	a = m.M
	if cU != 0 {
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+100))
	cY = *(*int32)(unsafe.Add(a, _consts[74]))
	m.T0[cY].(func(*base.Module, int32, int32, int32))(m, c - -64, c+80, cX)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	ax = c + 16
	bd = -64
	b = c - bd
	ay = 0
	e = m.G0
	d = e + bd
	d5 = *(*int64)(unsafe.Add(a, uint32(b)))
	d6 = int64(*(*uint32)(unsafe.Add(a, uint32(b+8))))
	if d5|(d6^4294901760) != 0 {
		goto p
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	Y = c4
	G = ay
	Z = d
	az = 1
q:
	bg = 10
	bh = base.I32_div_u_s(Y, bg)
	c5 = Y - bh*bg | 48
	*(*uint8)(unsafe.Add(a, uint32(G+(e+-4)))) = uint8(c5)
	aA = 1
	aa = G + aA
	if 9 < uint32(Y) {
		Y = bh
		G = aa
		Z = Z + aA
		az = az + aA
		goto q
	}
	if 2147483646 < uint32(G) {
		H = d
		goto d
	}
	if (Z+1)&3 != 0 {
		goto r
	}
	bj = aa
	aD = d
s:
	if uint32(G) < 3 {
		H = aD
		goto d
	}
	i = bj + d + 56
	j = aD
t:
	bk = 3
	bl = j + bk
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(c7)
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(i+bk))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(c8)
	bm = 1
	bn = 2
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(i+bn))))
	*(*uint8)(unsafe.Add(a, uint32(j+bm))) = uint8(c9)
	da = int32(*(*uint8)(unsafe.Add(a, uint32(i+bm))))
	*(*uint8)(unsafe.Add(a, uint32(j+bn))) = uint8(da)
	bo = 4
	bp = j + bo
	if bl != Z {
		i = i - bo
		j = bp
		goto t
	}
	H = bp
d:
	db = 46
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(db)
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	bq = 1
	I = H + bq
	ac = dc
	J = 0
	aE = bq
	ad = I
u:
	br = 10
	bs = base.I32_div_u_s(ac, br)
	dd = ac - bs*br | 48
	*(*uint8)(unsafe.Add(a, uint32(J+(e+-4)))) = uint8(dd)
	aF = 1
	ae = J + aF
	if 9 < uint32(ac) {
		ac = bs
		J = ae
		aE = aE + aF
		ad = ad + aF
		goto u
	}
	if 2147483646 < uint32(J) {
		K = I
		goto e
	}
	if (ad-H)&3 != 0 {
		goto v
	}
	bu = ae
	aI = I
w:
	if uint32(J) < 3 {
		K = aI
		goto e
	}
	k = bu + d + 56
	l = aI
x:
	bv = 3
	df = int32(*(*uint8)(unsafe.Add(a, uint32(k+bv))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(df)
	bw = 1
	bx = 2
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(k+bx))))
	*(*uint8)(unsafe.Add(a, uint32(l+bw))) = uint8(dg)
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(k+bw))))
	*(*uint8)(unsafe.Add(a, uint32(l+bx))) = uint8(dh)
	by = l + bv
	di = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(di)
	bz = 4
	bA = l + bz
	if by != ad {
		k = k - bz
		l = bA
		goto x
	}
	K = bA
e:
	dj = 46
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(dj)
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	bB = 1
	L = K + bB
	ag = dk
	N = 0
	aJ = bB
	ah = L
y:
	bC = 10
	bD = base.I32_div_u_s(ag, bC)
	dl = ag - bD*bC | 48
	*(*uint8)(unsafe.Add(a, uint32(N+(e+-4)))) = uint8(dl)
	aK = 1
	ai = N + aK
	if 9 < uint32(ag) {
		ag = bD
		N = ai
		aJ = aJ + aK
		ah = ah + aK
		goto y
	}
	if 2147483646 < uint32(N) {
		O = L
		goto f
	}
	if (ah-K)&3 != 0 {
		goto z
	}
	bF = ai
	aN = L
A:
	if uint32(N) < 3 {
		O = aN
		goto f
	}
	n = bF + d + 56
	o = aN
B:
	bG = 3
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(n+bG))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(dn)
	bH = 1
	bI = 2
	do = int32(*(*uint8)(unsafe.Add(a, uint32(n+bI))))
	*(*uint8)(unsafe.Add(a, uint32(o+bH))) = uint8(do)
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(n+bH))))
	*(*uint8)(unsafe.Add(a, uint32(o+bI))) = uint8(dp)
	bJ = o + bG
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(dq)
	bK = 4
	bL = o + bK
	if bJ != ah {
		n = n - bK
		o = bL
		goto B
	}
	O = bL
f:
	dr = 46
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(dr)
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	bM = 1
	P = O + bM
	ak = ds
	Q = 0
	aO = bM
	al = P
C:
	bN = 10
	bO = base.I32_div_u_s(ak, bN)
	dt = ak - bO*bN | 48
	*(*uint8)(unsafe.Add(a, uint32(Q+(e+-4)))) = uint8(dt)
	aP = 1
	am = Q + aP
	if 9 < uint32(ak) {
		ak = bO
		Q = am
		aO = aO + aP
		al = al + aP
		goto C
	}
	if 2147483646 < uint32(Q) {
		aT = P
		goto g
	}
	if (al-O)&3 != 0 {
		goto D
	}
	bQ = am
	aS = P
E:
	if uint32(Q) < 3 {
		aT = aS
		goto g
	}
	p = bQ + d + 56
	q = aS
F:
	bR = 3
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(p+bR))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dv)
	bS = 1
	bT = 2
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(p+bT))))
	*(*uint8)(unsafe.Add(a, uint32(q+bS))) = uint8(dw)
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(p+bS))))
	*(*uint8)(unsafe.Add(a, uint32(q+bT))) = uint8(dx)
	bU = q + bR
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(dy)
	bV = 4
	bW = q + bV
	if al != bU {
		p = p - bV
		q = bW
		goto F
	}
	aT = bW
g:
	aU = aT - d
	if uint32(aU) < 46 {
		goto G
	}
	bc = 0
h:
	if bc == 0 {
		goto H
	}
	V = Fn28022(m, c+16)
	a = m.M
	W = Fn9490(m, V&-8+24)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(W))) = 94489280513
	cI = W + 16
	if V != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	d4 = 0
	*(*uint8)(unsafe.Add(a, uint32(V+cI))) = uint8(d4)
b:
	m.G0 = c + 112
	return
a:
	return
m:
	cN = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn6481(m, cN)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto b
n:
	cQ = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn9541(m, cQ, 2, 8747568, 0)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto b
o:
	cV = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn9541(m, cV, 1, 8510929, 0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto b
i:
	if bb != 0 {
		goto K
	}
L:
	dZ = 0
	*(*uint8)(unsafe.Add(a, uint32(ax+cH))) = uint8(dZ)
	bc = ax
	goto h
G:
	bb = aU + 1
	cH = aU
	goto i
j:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if dz|dA != 0 {
		goto M
	}
	if ao < 0 {
		goto N
	}
	b1 = ao
O:
	t = s
	aW = aV
	u = r + 1
	ap = b1
P:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if dC|dD != 0 {
		goto Q
	}
	if ap < 0 {
		goto R
	}
	b4 = ap
S:
	v = t
	aX = aW
	w = u + 1
	aq = b4
T:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if dF|dG != 0 {
		goto U
	}
	if aq < 0 {
		goto V
	}
	b7 = aq
W:
	x = v
	aY = aX
	y = w + 1
	ar = b7
X:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	if dI|dJ != 0 {
		goto Y
	}
	if ar < 0 {
		goto Z
	}
	ca = ar
aa:
	z = x
	aZ = aY
	A = y + 1
	as = ca
ab:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if dL|dM != 0 {
		goto ac
	}
	if as < 0 {
		goto ad
	}
	cd = as
ae:
	B = z
	a0 = aZ
	C = A + 1
	at = cd
af:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	if dO|dP != 0 {
		goto ag
	}
	if at < 0 {
		goto ah
	}
	cg = at
ai:
	R = B
	ch = a0
	S = C + 1
	ci = cg
aj:
	dR = base.B2i32(uint32(R) < uint32(S))
	if uint32(R) < uint32(S) {
		goto ak
	}
	cj = ch
al:
	if uint32(R) < uint32(S) {
		goto am
	}
	a1 = R
an:
	if uint32(a1) < 2 {
		goto ao
	}
	au = cj
ap:
	ck = au + a1
	g = d
	h = ay
aq:
	if au == h {
		goto ar
	}
	if h == 0 {
		f = g
		goto k
	}
	if base.B2i32(h == ck)&base.B2i32(0 <= au) != 0 {
		f = g
		goto k
	}
	dT = 58
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dT)
	f = g + 1
k:
	a2 = 1
	cl = b + h<<(uint(a2)%32)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(cl+a2))))
	a3 = av & 15
	if uint32(a3) < 10 {
		goto as
	}
	cm = a3 + 87
at:
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(cm)
	if uint32(av|D<<8) < 16 {
		T = a2
		U = f
		goto c
	}
	cn = int32(uint32(av) >> 4)
	if uint32(av) < 160 {
		goto au
	}
	co = cn + 87
av:
	*(*uint8)(unsafe.Add(a, uint32(d)+61)) = uint8(co)
	if D == 0 {
		goto aw
	}
	a4 = D & 15
	if uint32(a4) < 10 {
		goto ax
	}
	cp = a4 + 87
ay:
	*(*uint8)(unsafe.Add(a, uint32(d)+62)) = uint8(cp)
	if uint32(D) < 16 {
		goto az
	}
	cq = 4
	cr = int32(uint32(D) >> (uint(cq) % 32))
	if uint32(D) < 160 {
		goto aA
	}
	cs = cr + 87
aB:
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(cs)
	T = cq
	U = f + 3
c:
	ct = U - f
	cu = (ct + 1) & 3
	if cu != 0 {
		goto aC
	}
	a8 = f
	cz = T
aD:
	if uint32(ct) < 3 {
		aw = a8
		a9 = h
		goto l
	}
	E = a8
	F = cz + (e + -8)
aE:
	cA = 3
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(F+cA))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(dV)
	cB = 1
	cC = 2
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(F+cC))))
	*(*uint8)(unsafe.Add(a, uint32(E+cB))) = uint8(dW)
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(F+cB))))
	*(*uint8)(unsafe.Add(a, uint32(E+cC))) = uint8(dX)
	cD = E + cA
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(cD))) = uint8(dY)
	cE = 4
	cF = E + cE
	if cD != U {
		E = cF
		F = F - cE
		goto aE
	}
	aw = cF
	a9 = h
l:
	cG = a9 + 1
	if cG < 8 {
		g = aw
		h = cG
		goto aq
	}
	ba = aw - d
	if uint32(ba) < 46 {
		bb = ba
		cH = ba
		goto i
	}
	bc = 0
	goto h
aF:
	if X != 0 {
		goto aG
	}
	bX = 2
aH:
	bY = 0
	aV = -1
	r = bX
	ao = base.B2i32(X != bY)
	s = bY
	goto j
p:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	X = c0 | c1
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if c2|c3 == 0 {
		goto aF
	}
	be = -1
	if X != 0 {
		goto aI
	}
	bf = 0
aJ:
	aV = bf
	r = ay
	ao = be
	s = base.B2i32(X == 0)
	goto j
aI:
	bf = be
	goto aJ
r:
	aB = 0
	aC = e + -5
aK:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+aC))))
	*(*uint8)(unsafe.Add(a, uint32(aB+d))) = uint8(c6)
	bi = 1
	ab = aB + bi
	if az&3 != ab {
		aB = ab
		aC = aC - bi
		goto aK
	}
	bj = aa - ab
	aD = ab + d
	goto s
v:
	aG = 0
	aH = e + -5
aL:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ae+aH))))
	*(*uint8)(unsafe.Add(a, uint32(aG+I))) = uint8(de)
	bt = 1
	af = aG + bt
	if aE&3 != af {
		aG = af
		aH = aH - bt
		goto aL
	}
	bu = ae - af
	aI = af + I
	goto w
z:
	aL = 0
	aM = e + -5
aM:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(ai+aM))))
	*(*uint8)(unsafe.Add(a, uint32(aL+L))) = uint8(dm)
	bE = 1
	aj = aL + bE
	if aJ&3 != aj {
		aL = aj
		aM = aM - bE
		goto aM
	}
	bF = ai - aj
	aN = aj + L
	goto A
D:
	aQ = 0
	aR = e + -5
aN:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(am+aR))))
	*(*uint8)(unsafe.Add(a, uint32(aQ+P))) = uint8(du)
	bP = 1
	an = aQ + bP
	if aO&3 != an {
		aQ = an
		aR = aR - bP
		goto aN
	}
	bQ = am - an
	aS = an + P
	goto E
aG:
	bX = 1
	goto aH
M:
	dB = base.B2i32(uint32(s) < uint32(r))
	if uint32(s) < uint32(r) {
		goto aO
	}
	bZ = s
aP:
	if uint32(s) < uint32(r) {
		goto aQ
	}
	b0 = aV
aR:
	t = bZ
	aW = b0
	u = 0
	ap = -1
	goto P
aO:
	bZ = r
	goto aP
aQ:
	b0 = ao
	goto aR
N:
	b1 = 2
	goto O
Q:
	dE = base.B2i32(uint32(t) < uint32(u))
	if uint32(t) < uint32(u) {
		goto aS
	}
	b2 = t
aT:
	if uint32(t) < uint32(u) {
		goto aU
	}
	b3 = aW
aV:
	v = b2
	aX = b3
	w = 0
	aq = -1
	goto T
aS:
	b2 = u
	goto aT
aU:
	b3 = ap
	goto aV
R:
	b4 = 3
	goto S
U:
	dH = base.B2i32(uint32(v) < uint32(w))
	if uint32(v) < uint32(w) {
		goto aW
	}
	b5 = v
aX:
	if uint32(v) < uint32(w) {
		goto aY
	}
	b6 = aX
aZ:
	x = b5
	aY = b6
	y = 0
	ar = -1
	goto X
aW:
	b5 = w
	goto aX
aY:
	b6 = aq
	goto aZ
V:
	b7 = 4
	goto W
Y:
	dK = base.B2i32(uint32(x) < uint32(y))
	if uint32(x) < uint32(y) {
		goto a0
	}
	b8 = x
a1:
	if uint32(x) < uint32(y) {
		goto a2
	}
	b9 = aY
a3:
	z = b8
	aZ = b9
	A = 0
	as = -1
	goto ab
a0:
	b8 = y
	goto a1
a2:
	b9 = ar
	goto a3
Z:
	ca = 5
	goto aa
ac:
	dN = base.B2i32(uint32(z) < uint32(A))
	if uint32(z) < uint32(A) {
		goto a4
	}
	cb = z
a5:
	if uint32(z) < uint32(A) {
		goto a6
	}
	cc = aZ
a7:
	B = cb
	a0 = cc
	C = 0
	at = -1
	goto af
a4:
	cb = A
	goto a5
a6:
	cc = as
	goto a7
ad:
	cd = 6
	goto ae
ag:
	dQ = base.B2i32(uint32(B) < uint32(C))
	if uint32(B) < uint32(C) {
		goto a8
	}
	ce = B
a9:
	if uint32(B) < uint32(C) {
		goto ba
	}
	cf = a0
bb:
	R = ce
	ch = cf
	S = 0
	ci = -1
	goto aj
a8:
	ce = C
	goto a9
ba:
	cf = at
	goto bb
ah:
	cg = 7
	goto ai
ak:
	cj = ci
	goto al
am:
	a1 = S
	goto an
ao:
	au = -1
	goto ap
ar:
	dS = 14906
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(dS)
	aw = g + 2
	a9 = ck - 1
	goto l
as:
	cm = a3 | 48
	goto at
au:
	co = cn | 48
	goto av
aw:
	T = 2
	U = f + 1
	goto c
ax:
	cp = a4 | 48
	goto ay
az:
	T = 3
	U = f + 2
	goto c
aA:
	cs = cr | 48
	goto aB
aC:
	a5 = f
	a6 = T
	cv = cu
bc:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(a6+(e+-5)))))
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(dU)
	a7 = 1
	cw = a5 + a7
	cx = a6 - a7
	cy = cv - a7
	if cy != 0 {
		a5 = cw
		a6 = cx
		cv = cy
		goto bc
	}
	a8 = cw
	cz = cx
	goto aD
K:
	base.MemoryCopy(m, ax, d, bb)
	goto L
H:
	d0 = *(*int32)(unsafe.Add(a, _consts[72]))
	d1 = Fn9987(m, d0, 8591181, 0)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto b
I:
	base.MemoryCopy(m, cI, c+16, V)
	goto J
}
func Fn6582(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cJ, c, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, ax, bd, b, ay, e, d, c0, c1, X, c2, c3, be, bf, c4 int32
	var Y, G, Z, az, bg, bh, c5, aA, aa, aB, aC, c6, bi, ab, bj, aD int32
	var i, j, bk, bl, c7, c8, bm, bn, c9, da, bo, bp, H, db, dc, bq int32
	var I, ac, J, aE, ad, br, bs, dd, aF, ae, aG, aH, de, bt, af, bu int32
	var aI, k, l, bv, df, bw, bx, dg, dh, by, di, bz, bA, K, dj, dk int32
	var bB, L, ag, N, aJ, ah, bC, bD, dl, aK, ai, aL, aM, dm, bE, aj int32
	var bF, aN, n, o, bG, dn, bH, bI, do, dp, bJ, dq, bK, bL, O, dr int32
	var ds, bM, P, ak, Q, aO, al, bN, bO, dt, aP, am, aQ, aR, du, bP int32
	var an, bQ, aS, p, q, bR, dv, bS, bT, dw, dx, bU, dy, bV, bW, aT int32
	var aU, bX, bY, aV, r, ao, s, dz, dA, dB, bZ, b0, b1, t, aW, u int32
	var ap, dC, dD, dE, b2, b3, b4, v, aX, w, aq, dF, dG, dH, b5, b6 int32
	var b7, x, aY, y, ar, dI, dJ, dK, b8, b9, ca, z, aZ, A, as, dL int32
	var dM, dN, cb, cc, cd, B, a0, C, at, dO, dP, dQ, ce, cf, cg, R int32
	var ch, S, ci, dR, cj, a1, au, ck, g, h, dS, dT, f, a2, cl, D int32
	var av, a3, cm, cn, co, a4, cp, cq, cr, cs, T, U, ct, cu, a5, a6 int32
	var cv, dU, a7, cw, cx, cy, a8, cz, E, F, cA, dV, cB, cC, dW, dX int32
	var cD, dY, cE, cF, aw, a9, cG, ba, bb, cH, dZ, bc, d0, d1, d2, V int32
	var W, d3, cI, d4 int32
	var d5, d6 int64
	_, _, _, _, _, _, _, _ = dB, dE, dH, dK, dN, dQ, dR, d1
	cJ = m.G0
	c = cJ - 112
	m.G0 = c
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 96
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 104
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 108
	cL = Fn9565(m, cK, 8514543, c)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL == -1 {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if cP != 32 {
		goto n
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cU = Fn27546(m, c+80, cS, cT)
	a = m.M
	if cU != 0 {
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+100))
	cY = *(*int32)(unsafe.Add(a, _consts[75]))
	m.T0[cY].(func(*base.Module, int32, int32, int32))(m, c - -64, c+80, cX)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	ax = c + 16
	bd = -64
	b = c - bd
	ay = 0
	e = m.G0
	d = e + bd
	d5 = *(*int64)(unsafe.Add(a, uint32(b)))
	d6 = int64(*(*uint32)(unsafe.Add(a, uint32(b+8))))
	if d5|(d6^4294901760) != 0 {
		goto p
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	Y = c4
	G = ay
	Z = d
	az = 1
q:
	bg = 10
	bh = base.I32_div_u_s(Y, bg)
	c5 = Y - bh*bg | 48
	*(*uint8)(unsafe.Add(a, uint32(G+(e+-4)))) = uint8(c5)
	aA = 1
	aa = G + aA
	if 9 < uint32(Y) {
		Y = bh
		G = aa
		Z = Z + aA
		az = az + aA
		goto q
	}
	if 2147483646 < uint32(G) {
		H = d
		goto d
	}
	if (Z+1)&3 != 0 {
		goto r
	}
	bj = aa
	aD = d
s:
	if uint32(G) < 3 {
		H = aD
		goto d
	}
	i = bj + d + 56
	j = aD
t:
	bk = 3
	bl = j + bk
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(c7)
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(i+bk))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(c8)
	bm = 1
	bn = 2
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(i+bn))))
	*(*uint8)(unsafe.Add(a, uint32(j+bm))) = uint8(c9)
	da = int32(*(*uint8)(unsafe.Add(a, uint32(i+bm))))
	*(*uint8)(unsafe.Add(a, uint32(j+bn))) = uint8(da)
	bo = 4
	bp = j + bo
	if bl != Z {
		i = i - bo
		j = bp
		goto t
	}
	H = bp
d:
	db = 46
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(db)
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	bq = 1
	I = H + bq
	ac = dc
	J = 0
	aE = bq
	ad = I
u:
	br = 10
	bs = base.I32_div_u_s(ac, br)
	dd = ac - bs*br | 48
	*(*uint8)(unsafe.Add(a, uint32(J+(e+-4)))) = uint8(dd)
	aF = 1
	ae = J + aF
	if 9 < uint32(ac) {
		ac = bs
		J = ae
		aE = aE + aF
		ad = ad + aF
		goto u
	}
	if 2147483646 < uint32(J) {
		K = I
		goto e
	}
	if (ad-H)&3 != 0 {
		goto v
	}
	bu = ae
	aI = I
w:
	if uint32(J) < 3 {
		K = aI
		goto e
	}
	k = bu + d + 56
	l = aI
x:
	bv = 3
	df = int32(*(*uint8)(unsafe.Add(a, uint32(k+bv))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(df)
	bw = 1
	bx = 2
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(k+bx))))
	*(*uint8)(unsafe.Add(a, uint32(l+bw))) = uint8(dg)
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(k+bw))))
	*(*uint8)(unsafe.Add(a, uint32(l+bx))) = uint8(dh)
	by = l + bv
	di = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(di)
	bz = 4
	bA = l + bz
	if by != ad {
		k = k - bz
		l = bA
		goto x
	}
	K = bA
e:
	dj = 46
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(dj)
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	bB = 1
	L = K + bB
	ag = dk
	N = 0
	aJ = bB
	ah = L
y:
	bC = 10
	bD = base.I32_div_u_s(ag, bC)
	dl = ag - bD*bC | 48
	*(*uint8)(unsafe.Add(a, uint32(N+(e+-4)))) = uint8(dl)
	aK = 1
	ai = N + aK
	if 9 < uint32(ag) {
		ag = bD
		N = ai
		aJ = aJ + aK
		ah = ah + aK
		goto y
	}
	if 2147483646 < uint32(N) {
		O = L
		goto f
	}
	if (ah-K)&3 != 0 {
		goto z
	}
	bF = ai
	aN = L
A:
	if uint32(N) < 3 {
		O = aN
		goto f
	}
	n = bF + d + 56
	o = aN
B:
	bG = 3
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(n+bG))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(dn)
	bH = 1
	bI = 2
	do = int32(*(*uint8)(unsafe.Add(a, uint32(n+bI))))
	*(*uint8)(unsafe.Add(a, uint32(o+bH))) = uint8(do)
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(n+bH))))
	*(*uint8)(unsafe.Add(a, uint32(o+bI))) = uint8(dp)
	bJ = o + bG
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(dq)
	bK = 4
	bL = o + bK
	if bJ != ah {
		n = n - bK
		o = bL
		goto B
	}
	O = bL
f:
	dr = 46
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(dr)
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	bM = 1
	P = O + bM
	ak = ds
	Q = 0
	aO = bM
	al = P
C:
	bN = 10
	bO = base.I32_div_u_s(ak, bN)
	dt = ak - bO*bN | 48
	*(*uint8)(unsafe.Add(a, uint32(Q+(e+-4)))) = uint8(dt)
	aP = 1
	am = Q + aP
	if 9 < uint32(ak) {
		ak = bO
		Q = am
		aO = aO + aP
		al = al + aP
		goto C
	}
	if 2147483646 < uint32(Q) {
		aT = P
		goto g
	}
	if (al-O)&3 != 0 {
		goto D
	}
	bQ = am
	aS = P
E:
	if uint32(Q) < 3 {
		aT = aS
		goto g
	}
	p = bQ + d + 56
	q = aS
F:
	bR = 3
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(p+bR))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dv)
	bS = 1
	bT = 2
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(p+bT))))
	*(*uint8)(unsafe.Add(a, uint32(q+bS))) = uint8(dw)
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(p+bS))))
	*(*uint8)(unsafe.Add(a, uint32(q+bT))) = uint8(dx)
	bU = q + bR
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(dy)
	bV = 4
	bW = q + bV
	if al != bU {
		p = p - bV
		q = bW
		goto F
	}
	aT = bW
g:
	aU = aT - d
	if uint32(aU) < 46 {
		goto G
	}
	bc = 0
h:
	if bc == 0 {
		goto H
	}
	V = Fn28022(m, c+16)
	a = m.M
	W = Fn9490(m, V&-8+24)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(W))) = 94489280513
	cI = W + 16
	if V != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	d4 = 0
	*(*uint8)(unsafe.Add(a, uint32(V+cI))) = uint8(d4)
b:
	m.G0 = c + 112
	return
a:
	return
m:
	cN = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn6481(m, cN)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto b
n:
	cQ = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn9541(m, cQ, 2, 8747460, 0)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto b
o:
	cV = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn9541(m, cV, 1, 8510929, 0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto b
i:
	if bb != 0 {
		goto K
	}
L:
	dZ = 0
	*(*uint8)(unsafe.Add(a, uint32(ax+cH))) = uint8(dZ)
	bc = ax
	goto h
G:
	bb = aU + 1
	cH = aU
	goto i
j:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if dz|dA != 0 {
		goto M
	}
	if ao < 0 {
		goto N
	}
	b1 = ao
O:
	t = s
	aW = aV
	u = r + 1
	ap = b1
P:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if dC|dD != 0 {
		goto Q
	}
	if ap < 0 {
		goto R
	}
	b4 = ap
S:
	v = t
	aX = aW
	w = u + 1
	aq = b4
T:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if dF|dG != 0 {
		goto U
	}
	if aq < 0 {
		goto V
	}
	b7 = aq
W:
	x = v
	aY = aX
	y = w + 1
	ar = b7
X:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	if dI|dJ != 0 {
		goto Y
	}
	if ar < 0 {
		goto Z
	}
	ca = ar
aa:
	z = x
	aZ = aY
	A = y + 1
	as = ca
ab:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if dL|dM != 0 {
		goto ac
	}
	if as < 0 {
		goto ad
	}
	cd = as
ae:
	B = z
	a0 = aZ
	C = A + 1
	at = cd
af:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	if dO|dP != 0 {
		goto ag
	}
	if at < 0 {
		goto ah
	}
	cg = at
ai:
	R = B
	ch = a0
	S = C + 1
	ci = cg
aj:
	dR = base.B2i32(uint32(R) < uint32(S))
	if uint32(R) < uint32(S) {
		goto ak
	}
	cj = ch
al:
	if uint32(R) < uint32(S) {
		goto am
	}
	a1 = R
an:
	if uint32(a1) < 2 {
		goto ao
	}
	au = cj
ap:
	ck = au + a1
	g = d
	h = ay
aq:
	if au == h {
		goto ar
	}
	if h == 0 {
		f = g
		goto k
	}
	if base.B2i32(h == ck)&base.B2i32(0 <= au) != 0 {
		f = g
		goto k
	}
	dT = 58
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dT)
	f = g + 1
k:
	a2 = 1
	cl = b + h<<(uint(a2)%32)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(cl+a2))))
	a3 = av & 15
	if uint32(a3) < 10 {
		goto as
	}
	cm = a3 + 87
at:
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(cm)
	if uint32(av|D<<8) < 16 {
		T = a2
		U = f
		goto c
	}
	cn = int32(uint32(av) >> 4)
	if uint32(av) < 160 {
		goto au
	}
	co = cn + 87
av:
	*(*uint8)(unsafe.Add(a, uint32(d)+61)) = uint8(co)
	if D == 0 {
		goto aw
	}
	a4 = D & 15
	if uint32(a4) < 10 {
		goto ax
	}
	cp = a4 + 87
ay:
	*(*uint8)(unsafe.Add(a, uint32(d)+62)) = uint8(cp)
	if uint32(D) < 16 {
		goto az
	}
	cq = 4
	cr = int32(uint32(D) >> (uint(cq) % 32))
	if uint32(D) < 160 {
		goto aA
	}
	cs = cr + 87
aB:
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(cs)
	T = cq
	U = f + 3
c:
	ct = U - f
	cu = (ct + 1) & 3
	if cu != 0 {
		goto aC
	}
	a8 = f
	cz = T
aD:
	if uint32(ct) < 3 {
		aw = a8
		a9 = h
		goto l
	}
	E = a8
	F = cz + (e + -8)
aE:
	cA = 3
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(F+cA))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(dV)
	cB = 1
	cC = 2
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(F+cC))))
	*(*uint8)(unsafe.Add(a, uint32(E+cB))) = uint8(dW)
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(F+cB))))
	*(*uint8)(unsafe.Add(a, uint32(E+cC))) = uint8(dX)
	cD = E + cA
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(cD))) = uint8(dY)
	cE = 4
	cF = E + cE
	if cD != U {
		E = cF
		F = F - cE
		goto aE
	}
	aw = cF
	a9 = h
l:
	cG = a9 + 1
	if cG < 8 {
		g = aw
		h = cG
		goto aq
	}
	ba = aw - d
	if uint32(ba) < 46 {
		bb = ba
		cH = ba
		goto i
	}
	bc = 0
	goto h
aF:
	if X != 0 {
		goto aG
	}
	bX = 2
aH:
	bY = 0
	aV = -1
	r = bX
	ao = base.B2i32(X != bY)
	s = bY
	goto j
p:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	X = c0 | c1
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if c2|c3 == 0 {
		goto aF
	}
	be = -1
	if X != 0 {
		goto aI
	}
	bf = 0
aJ:
	aV = bf
	r = ay
	ao = be
	s = base.B2i32(X == 0)
	goto j
aI:
	bf = be
	goto aJ
r:
	aB = 0
	aC = e + -5
aK:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+aC))))
	*(*uint8)(unsafe.Add(a, uint32(aB+d))) = uint8(c6)
	bi = 1
	ab = aB + bi
	if az&3 != ab {
		aB = ab
		aC = aC - bi
		goto aK
	}
	bj = aa - ab
	aD = ab + d
	goto s
v:
	aG = 0
	aH = e + -5
aL:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ae+aH))))
	*(*uint8)(unsafe.Add(a, uint32(aG+I))) = uint8(de)
	bt = 1
	af = aG + bt
	if aE&3 != af {
		aG = af
		aH = aH - bt
		goto aL
	}
	bu = ae - af
	aI = af + I
	goto w
z:
	aL = 0
	aM = e + -5
aM:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(ai+aM))))
	*(*uint8)(unsafe.Add(a, uint32(aL+L))) = uint8(dm)
	bE = 1
	aj = aL + bE
	if aJ&3 != aj {
		aL = aj
		aM = aM - bE
		goto aM
	}
	bF = ai - aj
	aN = aj + L
	goto A
D:
	aQ = 0
	aR = e + -5
aN:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(am+aR))))
	*(*uint8)(unsafe.Add(a, uint32(aQ+P))) = uint8(du)
	bP = 1
	an = aQ + bP
	if aO&3 != an {
		aQ = an
		aR = aR - bP
		goto aN
	}
	bQ = am - an
	aS = an + P
	goto E
aG:
	bX = 1
	goto aH
M:
	dB = base.B2i32(uint32(s) < uint32(r))
	if uint32(s) < uint32(r) {
		goto aO
	}
	bZ = s
aP:
	if uint32(s) < uint32(r) {
		goto aQ
	}
	b0 = aV
aR:
	t = bZ
	aW = b0
	u = 0
	ap = -1
	goto P
aO:
	bZ = r
	goto aP
aQ:
	b0 = ao
	goto aR
N:
	b1 = 2
	goto O
Q:
	dE = base.B2i32(uint32(t) < uint32(u))
	if uint32(t) < uint32(u) {
		goto aS
	}
	b2 = t
aT:
	if uint32(t) < uint32(u) {
		goto aU
	}
	b3 = aW
aV:
	v = b2
	aX = b3
	w = 0
	aq = -1
	goto T
aS:
	b2 = u
	goto aT
aU:
	b3 = ap
	goto aV
R:
	b4 = 3
	goto S
U:
	dH = base.B2i32(uint32(v) < uint32(w))
	if uint32(v) < uint32(w) {
		goto aW
	}
	b5 = v
aX:
	if uint32(v) < uint32(w) {
		goto aY
	}
	b6 = aX
aZ:
	x = b5
	aY = b6
	y = 0
	ar = -1
	goto X
aW:
	b5 = w
	goto aX
aY:
	b6 = aq
	goto aZ
V:
	b7 = 4
	goto W
Y:
	dK = base.B2i32(uint32(x) < uint32(y))
	if uint32(x) < uint32(y) {
		goto a0
	}
	b8 = x
a1:
	if uint32(x) < uint32(y) {
		goto a2
	}
	b9 = aY
a3:
	z = b8
	aZ = b9
	A = 0
	as = -1
	goto ab
a0:
	b8 = y
	goto a1
a2:
	b9 = ar
	goto a3
Z:
	ca = 5
	goto aa
ac:
	dN = base.B2i32(uint32(z) < uint32(A))
	if uint32(z) < uint32(A) {
		goto a4
	}
	cb = z
a5:
	if uint32(z) < uint32(A) {
		goto a6
	}
	cc = aZ
a7:
	B = cb
	a0 = cc
	C = 0
	at = -1
	goto af
a4:
	cb = A
	goto a5
a6:
	cc = as
	goto a7
ad:
	cd = 6
	goto ae
ag:
	dQ = base.B2i32(uint32(B) < uint32(C))
	if uint32(B) < uint32(C) {
		goto a8
	}
	ce = B
a9:
	if uint32(B) < uint32(C) {
		goto ba
	}
	cf = a0
bb:
	R = ce
	ch = cf
	S = 0
	ci = -1
	goto aj
a8:
	ce = C
	goto a9
ba:
	cf = at
	goto bb
ah:
	cg = 7
	goto ai
ak:
	cj = ci
	goto al
am:
	a1 = S
	goto an
ao:
	au = -1
	goto ap
ar:
	dS = 14906
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(dS)
	aw = g + 2
	a9 = ck - 1
	goto l
as:
	cm = a3 | 48
	goto at
au:
	co = cn | 48
	goto av
aw:
	T = 2
	U = f + 1
	goto c
ax:
	cp = a4 | 48
	goto ay
az:
	T = 3
	U = f + 2
	goto c
aA:
	cs = cr | 48
	goto aB
aC:
	a5 = f
	a6 = T
	cv = cu
bc:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(a6+(e+-5)))))
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(dU)
	a7 = 1
	cw = a5 + a7
	cx = a6 - a7
	cy = cv - a7
	if cy != 0 {
		a5 = cw
		a6 = cx
		cv = cy
		goto bc
	}
	a8 = cw
	cz = cx
	goto aD
K:
	base.MemoryCopy(m, ax, d, bb)
	goto L
H:
	d0 = *(*int32)(unsafe.Add(a, _consts[72]))
	d1 = Fn9987(m, d0, 8591181, 0)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto b
I:
	base.MemoryCopy(m, cI, c+16, V)
	goto J
}
func Fn6583(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cJ, c, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, ax, bd, b, ay, e, d, c0, c1, X, c2, c3, be, bf, c4 int32
	var Y, G, Z, az, bg, bh, c5, aA, aa, aB, aC, c6, bi, ab, bj, aD int32
	var i, j, bk, bl, c7, c8, bm, bn, c9, da, bo, bp, H, db, dc, bq int32
	var I, ac, J, aE, ad, br, bs, dd, aF, ae, aG, aH, de, bt, af, bu int32
	var aI, k, l, bv, df, bw, bx, dg, dh, by, di, bz, bA, K, dj, dk int32
	var bB, L, ag, N, aJ, ah, bC, bD, dl, aK, ai, aL, aM, dm, bE, aj int32
	var bF, aN, n, o, bG, dn, bH, bI, do, dp, bJ, dq, bK, bL, O, dr int32
	var ds, bM, P, ak, Q, aO, al, bN, bO, dt, aP, am, aQ, aR, du, bP int32
	var an, bQ, aS, p, q, bR, dv, bS, bT, dw, dx, bU, dy, bV, bW, aT int32
	var aU, bX, bY, aV, r, ao, s, dz, dA, dB, bZ, b0, b1, t, aW, u int32
	var ap, dC, dD, dE, b2, b3, b4, v, aX, w, aq, dF, dG, dH, b5, b6 int32
	var b7, x, aY, y, ar, dI, dJ, dK, b8, b9, ca, z, aZ, A, as, dL int32
	var dM, dN, cb, cc, cd, B, a0, C, at, dO, dP, dQ, ce, cf, cg, R int32
	var ch, S, ci, dR, cj, a1, au, ck, g, h, dS, dT, f, a2, cl, D int32
	var av, a3, cm, cn, co, a4, cp, cq, cr, cs, T, U, ct, cu, a5, a6 int32
	var cv, dU, a7, cw, cx, cy, a8, cz, E, F, cA, dV, cB, cC, dW, dX int32
	var cD, dY, cE, cF, aw, a9, cG, ba, bb, cH, dZ, bc, d0, d1, d2, V int32
	var W, d3, cI, d4 int32
	var d5, d6 int64
	_, _, _, _, _, _, _, _ = dB, dE, dH, dK, dN, dQ, dR, d1
	cJ = m.G0
	c = cJ - 112
	m.G0 = c
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 96
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 104
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 108
	cL = Fn9565(m, cK, 8514543, c)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL == -1 {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if cP != 32 {
		goto n
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cU = Fn27546(m, c+80, cS, cT)
	a = m.M
	if cU != 0 {
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+100))
	cY = *(*int32)(unsafe.Add(a, _consts[76]))
	m.T0[cY].(func(*base.Module, int32, int32, int32))(m, c - -64, c+80, cX)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	ax = c + 16
	bd = -64
	b = c - bd
	ay = 0
	e = m.G0
	d = e + bd
	d5 = *(*int64)(unsafe.Add(a, uint32(b)))
	d6 = int64(*(*uint32)(unsafe.Add(a, uint32(b+8))))
	if d5|(d6^4294901760) != 0 {
		goto p
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	Y = c4
	G = ay
	Z = d
	az = 1
q:
	bg = 10
	bh = base.I32_div_u_s(Y, bg)
	c5 = Y - bh*bg | 48
	*(*uint8)(unsafe.Add(a, uint32(G+(e+-4)))) = uint8(c5)
	aA = 1
	aa = G + aA
	if 9 < uint32(Y) {
		Y = bh
		G = aa
		Z = Z + aA
		az = az + aA
		goto q
	}
	if 2147483646 < uint32(G) {
		H = d
		goto d
	}
	if (Z+1)&3 != 0 {
		goto r
	}
	bj = aa
	aD = d
s:
	if uint32(G) < 3 {
		H = aD
		goto d
	}
	i = bj + d + 56
	j = aD
t:
	bk = 3
	bl = j + bk
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(c7)
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(i+bk))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(c8)
	bm = 1
	bn = 2
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(i+bn))))
	*(*uint8)(unsafe.Add(a, uint32(j+bm))) = uint8(c9)
	da = int32(*(*uint8)(unsafe.Add(a, uint32(i+bm))))
	*(*uint8)(unsafe.Add(a, uint32(j+bn))) = uint8(da)
	bo = 4
	bp = j + bo
	if bl != Z {
		i = i - bo
		j = bp
		goto t
	}
	H = bp
d:
	db = 46
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(db)
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	bq = 1
	I = H + bq
	ac = dc
	J = 0
	aE = bq
	ad = I
u:
	br = 10
	bs = base.I32_div_u_s(ac, br)
	dd = ac - bs*br | 48
	*(*uint8)(unsafe.Add(a, uint32(J+(e+-4)))) = uint8(dd)
	aF = 1
	ae = J + aF
	if 9 < uint32(ac) {
		ac = bs
		J = ae
		aE = aE + aF
		ad = ad + aF
		goto u
	}
	if 2147483646 < uint32(J) {
		K = I
		goto e
	}
	if (ad-H)&3 != 0 {
		goto v
	}
	bu = ae
	aI = I
w:
	if uint32(J) < 3 {
		K = aI
		goto e
	}
	k = bu + d + 56
	l = aI
x:
	bv = 3
	df = int32(*(*uint8)(unsafe.Add(a, uint32(k+bv))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(df)
	bw = 1
	bx = 2
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(k+bx))))
	*(*uint8)(unsafe.Add(a, uint32(l+bw))) = uint8(dg)
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(k+bw))))
	*(*uint8)(unsafe.Add(a, uint32(l+bx))) = uint8(dh)
	by = l + bv
	di = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(di)
	bz = 4
	bA = l + bz
	if by != ad {
		k = k - bz
		l = bA
		goto x
	}
	K = bA
e:
	dj = 46
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(dj)
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	bB = 1
	L = K + bB
	ag = dk
	N = 0
	aJ = bB
	ah = L
y:
	bC = 10
	bD = base.I32_div_u_s(ag, bC)
	dl = ag - bD*bC | 48
	*(*uint8)(unsafe.Add(a, uint32(N+(e+-4)))) = uint8(dl)
	aK = 1
	ai = N + aK
	if 9 < uint32(ag) {
		ag = bD
		N = ai
		aJ = aJ + aK
		ah = ah + aK
		goto y
	}
	if 2147483646 < uint32(N) {
		O = L
		goto f
	}
	if (ah-K)&3 != 0 {
		goto z
	}
	bF = ai
	aN = L
A:
	if uint32(N) < 3 {
		O = aN
		goto f
	}
	n = bF + d + 56
	o = aN
B:
	bG = 3
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(n+bG))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(dn)
	bH = 1
	bI = 2
	do = int32(*(*uint8)(unsafe.Add(a, uint32(n+bI))))
	*(*uint8)(unsafe.Add(a, uint32(o+bH))) = uint8(do)
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(n+bH))))
	*(*uint8)(unsafe.Add(a, uint32(o+bI))) = uint8(dp)
	bJ = o + bG
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(dq)
	bK = 4
	bL = o + bK
	if bJ != ah {
		n = n - bK
		o = bL
		goto B
	}
	O = bL
f:
	dr = 46
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(dr)
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	bM = 1
	P = O + bM
	ak = ds
	Q = 0
	aO = bM
	al = P
C:
	bN = 10
	bO = base.I32_div_u_s(ak, bN)
	dt = ak - bO*bN | 48
	*(*uint8)(unsafe.Add(a, uint32(Q+(e+-4)))) = uint8(dt)
	aP = 1
	am = Q + aP
	if 9 < uint32(ak) {
		ak = bO
		Q = am
		aO = aO + aP
		al = al + aP
		goto C
	}
	if 2147483646 < uint32(Q) {
		aT = P
		goto g
	}
	if (al-O)&3 != 0 {
		goto D
	}
	bQ = am
	aS = P
E:
	if uint32(Q) < 3 {
		aT = aS
		goto g
	}
	p = bQ + d + 56
	q = aS
F:
	bR = 3
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(p+bR))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dv)
	bS = 1
	bT = 2
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(p+bT))))
	*(*uint8)(unsafe.Add(a, uint32(q+bS))) = uint8(dw)
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(p+bS))))
	*(*uint8)(unsafe.Add(a, uint32(q+bT))) = uint8(dx)
	bU = q + bR
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(dy)
	bV = 4
	bW = q + bV
	if al != bU {
		p = p - bV
		q = bW
		goto F
	}
	aT = bW
g:
	aU = aT - d
	if uint32(aU) < 46 {
		goto G
	}
	bc = 0
h:
	if bc == 0 {
		goto H
	}
	V = Fn28022(m, c+16)
	a = m.M
	W = Fn9490(m, V&-8+24)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(W))) = 94489280513
	cI = W + 16
	if V != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	d4 = 0
	*(*uint8)(unsafe.Add(a, uint32(V+cI))) = uint8(d4)
b:
	m.G0 = c + 112
	return
a:
	return
m:
	cN = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn6481(m, cN)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto b
n:
	cQ = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn9541(m, cQ, 2, 8747460, 0)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto b
o:
	cV = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn9541(m, cV, 1, 8510929, 0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto b
i:
	if bb != 0 {
		goto K
	}
L:
	dZ = 0
	*(*uint8)(unsafe.Add(a, uint32(ax+cH))) = uint8(dZ)
	bc = ax
	goto h
G:
	bb = aU + 1
	cH = aU
	goto i
j:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if dz|dA != 0 {
		goto M
	}
	if ao < 0 {
		goto N
	}
	b1 = ao
O:
	t = s
	aW = aV
	u = r + 1
	ap = b1
P:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if dC|dD != 0 {
		goto Q
	}
	if ap < 0 {
		goto R
	}
	b4 = ap
S:
	v = t
	aX = aW
	w = u + 1
	aq = b4
T:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if dF|dG != 0 {
		goto U
	}
	if aq < 0 {
		goto V
	}
	b7 = aq
W:
	x = v
	aY = aX
	y = w + 1
	ar = b7
X:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	if dI|dJ != 0 {
		goto Y
	}
	if ar < 0 {
		goto Z
	}
	ca = ar
aa:
	z = x
	aZ = aY
	A = y + 1
	as = ca
ab:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if dL|dM != 0 {
		goto ac
	}
	if as < 0 {
		goto ad
	}
	cd = as
ae:
	B = z
	a0 = aZ
	C = A + 1
	at = cd
af:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	if dO|dP != 0 {
		goto ag
	}
	if at < 0 {
		goto ah
	}
	cg = at
ai:
	R = B
	ch = a0
	S = C + 1
	ci = cg
aj:
	dR = base.B2i32(uint32(R) < uint32(S))
	if uint32(R) < uint32(S) {
		goto ak
	}
	cj = ch
al:
	if uint32(R) < uint32(S) {
		goto am
	}
	a1 = R
an:
	if uint32(a1) < 2 {
		goto ao
	}
	au = cj
ap:
	ck = au + a1
	g = d
	h = ay
aq:
	if au == h {
		goto ar
	}
	if h == 0 {
		f = g
		goto k
	}
	if base.B2i32(h == ck)&base.B2i32(0 <= au) != 0 {
		f = g
		goto k
	}
	dT = 58
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dT)
	f = g + 1
k:
	a2 = 1
	cl = b + h<<(uint(a2)%32)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(cl+a2))))
	a3 = av & 15
	if uint32(a3) < 10 {
		goto as
	}
	cm = a3 + 87
at:
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(cm)
	if uint32(av|D<<8) < 16 {
		T = a2
		U = f
		goto c
	}
	cn = int32(uint32(av) >> 4)
	if uint32(av) < 160 {
		goto au
	}
	co = cn + 87
av:
	*(*uint8)(unsafe.Add(a, uint32(d)+61)) = uint8(co)
	if D == 0 {
		goto aw
	}
	a4 = D & 15
	if uint32(a4) < 10 {
		goto ax
	}
	cp = a4 + 87
ay:
	*(*uint8)(unsafe.Add(a, uint32(d)+62)) = uint8(cp)
	if uint32(D) < 16 {
		goto az
	}
	cq = 4
	cr = int32(uint32(D) >> (uint(cq) % 32))
	if uint32(D) < 160 {
		goto aA
	}
	cs = cr + 87
aB:
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(cs)
	T = cq
	U = f + 3
c:
	ct = U - f
	cu = (ct + 1) & 3
	if cu != 0 {
		goto aC
	}
	a8 = f
	cz = T
aD:
	if uint32(ct) < 3 {
		aw = a8
		a9 = h
		goto l
	}
	E = a8
	F = cz + (e + -8)
aE:
	cA = 3
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(F+cA))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(dV)
	cB = 1
	cC = 2
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(F+cC))))
	*(*uint8)(unsafe.Add(a, uint32(E+cB))) = uint8(dW)
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(F+cB))))
	*(*uint8)(unsafe.Add(a, uint32(E+cC))) = uint8(dX)
	cD = E + cA
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(cD))) = uint8(dY)
	cE = 4
	cF = E + cE
	if cD != U {
		E = cF
		F = F - cE
		goto aE
	}
	aw = cF
	a9 = h
l:
	cG = a9 + 1
	if cG < 8 {
		g = aw
		h = cG
		goto aq
	}
	ba = aw - d
	if uint32(ba) < 46 {
		bb = ba
		cH = ba
		goto i
	}
	bc = 0
	goto h
aF:
	if X != 0 {
		goto aG
	}
	bX = 2
aH:
	bY = 0
	aV = -1
	r = bX
	ao = base.B2i32(X != bY)
	s = bY
	goto j
p:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	X = c0 | c1
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if c2|c3 == 0 {
		goto aF
	}
	be = -1
	if X != 0 {
		goto aI
	}
	bf = 0
aJ:
	aV = bf
	r = ay
	ao = be
	s = base.B2i32(X == 0)
	goto j
aI:
	bf = be
	goto aJ
r:
	aB = 0
	aC = e + -5
aK:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+aC))))
	*(*uint8)(unsafe.Add(a, uint32(aB+d))) = uint8(c6)
	bi = 1
	ab = aB + bi
	if az&3 != ab {
		aB = ab
		aC = aC - bi
		goto aK
	}
	bj = aa - ab
	aD = ab + d
	goto s
v:
	aG = 0
	aH = e + -5
aL:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ae+aH))))
	*(*uint8)(unsafe.Add(a, uint32(aG+I))) = uint8(de)
	bt = 1
	af = aG + bt
	if aE&3 != af {
		aG = af
		aH = aH - bt
		goto aL
	}
	bu = ae - af
	aI = af + I
	goto w
z:
	aL = 0
	aM = e + -5
aM:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(ai+aM))))
	*(*uint8)(unsafe.Add(a, uint32(aL+L))) = uint8(dm)
	bE = 1
	aj = aL + bE
	if aJ&3 != aj {
		aL = aj
		aM = aM - bE
		goto aM
	}
	bF = ai - aj
	aN = aj + L
	goto A
D:
	aQ = 0
	aR = e + -5
aN:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(am+aR))))
	*(*uint8)(unsafe.Add(a, uint32(aQ+P))) = uint8(du)
	bP = 1
	an = aQ + bP
	if aO&3 != an {
		aQ = an
		aR = aR - bP
		goto aN
	}
	bQ = am - an
	aS = an + P
	goto E
aG:
	bX = 1
	goto aH
M:
	dB = base.B2i32(uint32(s) < uint32(r))
	if uint32(s) < uint32(r) {
		goto aO
	}
	bZ = s
aP:
	if uint32(s) < uint32(r) {
		goto aQ
	}
	b0 = aV
aR:
	t = bZ
	aW = b0
	u = 0
	ap = -1
	goto P
aO:
	bZ = r
	goto aP
aQ:
	b0 = ao
	goto aR
N:
	b1 = 2
	goto O
Q:
	dE = base.B2i32(uint32(t) < uint32(u))
	if uint32(t) < uint32(u) {
		goto aS
	}
	b2 = t
aT:
	if uint32(t) < uint32(u) {
		goto aU
	}
	b3 = aW
aV:
	v = b2
	aX = b3
	w = 0
	aq = -1
	goto T
aS:
	b2 = u
	goto aT
aU:
	b3 = ap
	goto aV
R:
	b4 = 3
	goto S
U:
	dH = base.B2i32(uint32(v) < uint32(w))
	if uint32(v) < uint32(w) {
		goto aW
	}
	b5 = v
aX:
	if uint32(v) < uint32(w) {
		goto aY
	}
	b6 = aX
aZ:
	x = b5
	aY = b6
	y = 0
	ar = -1
	goto X
aW:
	b5 = w
	goto aX
aY:
	b6 = aq
	goto aZ
V:
	b7 = 4
	goto W
Y:
	dK = base.B2i32(uint32(x) < uint32(y))
	if uint32(x) < uint32(y) {
		goto a0
	}
	b8 = x
a1:
	if uint32(x) < uint32(y) {
		goto a2
	}
	b9 = aY
a3:
	z = b8
	aZ = b9
	A = 0
	as = -1
	goto ab
a0:
	b8 = y
	goto a1
a2:
	b9 = ar
	goto a3
Z:
	ca = 5
	goto aa
ac:
	dN = base.B2i32(uint32(z) < uint32(A))
	if uint32(z) < uint32(A) {
		goto a4
	}
	cb = z
a5:
	if uint32(z) < uint32(A) {
		goto a6
	}
	cc = aZ
a7:
	B = cb
	a0 = cc
	C = 0
	at = -1
	goto af
a4:
	cb = A
	goto a5
a6:
	cc = as
	goto a7
ad:
	cd = 6
	goto ae
ag:
	dQ = base.B2i32(uint32(B) < uint32(C))
	if uint32(B) < uint32(C) {
		goto a8
	}
	ce = B
a9:
	if uint32(B) < uint32(C) {
		goto ba
	}
	cf = a0
bb:
	R = ce
	ch = cf
	S = 0
	ci = -1
	goto aj
a8:
	ce = C
	goto a9
ba:
	cf = at
	goto bb
ah:
	cg = 7
	goto ai
ak:
	cj = ci
	goto al
am:
	a1 = S
	goto an
ao:
	au = -1
	goto ap
ar:
	dS = 14906
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(dS)
	aw = g + 2
	a9 = ck - 1
	goto l
as:
	cm = a3 | 48
	goto at
au:
	co = cn | 48
	goto av
aw:
	T = 2
	U = f + 1
	goto c
ax:
	cp = a4 | 48
	goto ay
az:
	T = 3
	U = f + 2
	goto c
aA:
	cs = cr | 48
	goto aB
aC:
	a5 = f
	a6 = T
	cv = cu
bc:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(a6+(e+-5)))))
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(dU)
	a7 = 1
	cw = a5 + a7
	cx = a6 - a7
	cy = cv - a7
	if cy != 0 {
		a5 = cw
		a6 = cx
		cv = cy
		goto bc
	}
	a8 = cw
	cz = cx
	goto aD
K:
	base.MemoryCopy(m, ax, d, bb)
	goto L
H:
	d0 = *(*int32)(unsafe.Add(a, _consts[72]))
	d1 = Fn9987(m, d0, 8591181, 0)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto b
I:
	base.MemoryCopy(m, cI, c+16, V)
	goto J
}
func Fn6622(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, u, v, d, w, x, g, h, i, j, k, y, l int32
	var z, A, B, e, n, C, D, f, o, E, F, c, G, H, p, I int32
	var J, q, K int32
	_ = I
	r = m.G0
	b = r - 48
	m.G0 = b
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
	u = Fn9565(m, t, 8990884, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch w - 6 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	Fn9535(m, 1, 34, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
c:
	n = Fn11261(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	D = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if D == 0 {
		goto b
	}
	f = 0
	o = 0
f:
	E = *(*int32)(unsafe.Add(a, uint32(e)+288))
	F = *(*int32)(unsafe.Add(a, uint32(E+f)))
	c = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
	p = 262
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	I = Fn11291(m, n, c, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = o + 1
	K = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if uint32(q) < uint32(K) {
		f = f + 4
		o = q
		goto f
	}
	goto b
e:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	e = B
	goto c
d:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	h = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if i != 0 {
		goto i
	}
	j = 128
j:
	k = Fn10043(m, g, h, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if k != 0 {
		e = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if i != 0 {
		goto k
	}
	l = 9357320
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	Fn8929(m, 0, 2, 8558421, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	j = h
	goto j
k:
	l = 8937201
	goto l
g:
	p = 6
	goto h
}
func Fn6715(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, b, g, s, h, t, u, i, v, e, f, c, j, w, k int32
	var x, l, y, z, A, B, n, C, d, o, D, p, E int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = b - 4128
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(b-4144)))
	i = b - 4120
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = v + 1
	e = b - 4152
	f = b - 4104
e:
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c != 0 {
		goto h
	}
i:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l != 0 {
		goto j
	}
k:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(A)
l:
	if u&4096 == 0 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if B != 46 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b-4103))))
	if n == 0 {
		goto e
	}
	if n != 46 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b-4102))))
	if C == 0 {
		goto e
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if d != 0 {
		goto m
	}
n:
	return
f:
	Fn9528(m)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return
	}
a:
	return
g:
	h = 0
	Fn11878(m, h, 8895340, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
h:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&64 != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	k = w - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	if j&128 != 0 {
		goto o
	}
	Fn9443(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto i
o:
	Fn28045(m, c)
	a = m.M
	goto c
j:
	y = Fn9268(m, l, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto l
	}
	goto k
m:
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o&64 != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	p = D - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto d
	}
	if o&128 != 0 {
		goto p
	}
	Fn9443(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto n
p:
	Fn28045(m, d)
	a = m.M
	goto d
}
func Fn6860(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, d, v, w, x, e, y, g, i, z, j, A, k, l, f, B int32
	var n, h, o, p, q, r, s, b, c, t int32
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	w = Fn9565(m, v, 8702610, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == -1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e < 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = g - 12
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if z != 0 {
		goto a
	}
	j = g - 8
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 <= A {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	k = g - 16
	l = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if e == l {
		goto a
	}
	f = Fn9504(m, e, 16, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	n = e & 7
	if n != 0 {
		goto d
	}
	s = f
e:
	if uint32((e-1)&268435455) < 7 {
		goto a
	}
	b = s
f:
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b+120))) = c
	*(*int32)(unsafe.Add(a, uint32(b+104))) = c
	*(*int32)(unsafe.Add(a, uint32(b+88))) = c
	*(*int32)(unsafe.Add(a, uint32(b+72))) = c
	*(*int32)(unsafe.Add(a, uint32(b+56))) = c
	*(*int32)(unsafe.Add(a, uint32(b+40))) = c
	*(*int32)(unsafe.Add(a, uint32(b+24))) = c
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	t = b + 128
	if t != f+e<<4 {
		b = t
		goto f
	}
a:
	m.G0 = d + 16
	return
b:
	return
c:
	Fn9538(m, 1, 9212670, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
d:
	h = f
	o = n
g:
	p = 1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = p
	q = h + 16
	r = o - p
	if r != 0 {
		h = q
		o = r
		goto g
	}
	s = q
	goto e
}
func Fn6898(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, i, u, d, v, j, c, k, l, w, x, y, n, z int32
	var e, A, f, B, g, C, D, o, p, q, h, E, F, r, G int32
	_ = x
	s = m.G0
	b = s - 32
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 2 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(j-16)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if k&1 != 0 {
		goto e
	}
	if k&2 == 0 {
		goto f
	}
	l = 9224885
g:
	w = *(*int32)(unsafe.Add(a, _consts[77]))
	x = Fn9987(m, w, l, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
d:
	i = 2
	Fn9529(m, i, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto b
	}
a:
	return
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if n&65280 != 0 {
		goto h
	}
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	B = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if f&65280 != 0 {
		goto j
	}
k:
	D = *(*int32)(unsafe.Add(a, uint32(j-8)))
	if D != 0 {
		goto c
	}
	o = 5391
	p = f & 255
	if p == 5 {
		goto l
	}
	q = o
m:
	if p == 4 {
		goto n
	}
	h = q
o:
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if E == 0 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == F {
		goto c
	}
	r = o
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
c:
	Fn6895(m, c, b, l0+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
e:
	l = 9224305
	goto g
h:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	goto i
j:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
	goto k
l:
	q = 5393
	goto m
n:
	h = 5392
	goto o
p:
	r = h
	goto q
}
func Fn6980(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, t, u, b, v, i, w, j, x, c, k, y, z, A, e int32
	var B, C, f, D, E, F, G, l, H, I, d, J, g, K, n, L int32
	var h, o, N, p, O, P, Q, R, q, S int32
	r = m.G0
	m.G0 = r - 32
	s = m.G0
	if s < 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(b-48)))
	if v == -1 {
		goto f
	}
	j = b - 120
	Fn6976(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = b - 96
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(k)+64))
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	m.T0[z].(func(*base.Module, int32))(m, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = b - 56
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
	Fn6976(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+64))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(l)+64))
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	d = m.T0[I].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b-80))) = n
	*(*int32)(unsafe.Add(a, uint32(b-84))) = K
	*(*int32)(unsafe.Add(a, uint32(b-88))) = g
	if n&65280 == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 1
c:
	h = b - 72
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(o)+64))
	p = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if p != 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	q = 4
h:
	*(*int32)(unsafe.Add(a, uint32(b+-64))) = q
b:
	S = m.G0
	m.G0 = S + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9528(m)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto b
	}
a:
	return
f:
	i = 0
	Fn11878(m, i, 8923822, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	m.T0[p].(func(*base.Module, int32, int32))(m, o, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	if P == 0 {
		goto b
	}
	Fn11805(m, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = 0
	goto h
}
func Fn7001(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, c, o, g, p, q, r, d, s, t, u, v, w int32
	var e, x, y, h, z, f, A, B, C, D, E, F, G, H, i, I int32
	var j, J, K int32
	var L int64
	_, _ = s, E
	k = m.G0
	b = k - 96
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(c-48)))
	if o == -1 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c-120)))
	r = *(*int32)(unsafe.Add(a, uint32(c-104)))
	d = 0
	s = Fn11440(m, q, r, d, 8685120, 11, b+80, d, d, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[8]))
	if u != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	L = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	e = *(*int32)(unsafe.Add(a, uint32(c-28)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if x&64 != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
	h = 262
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	z = *(*int32)(unsafe.Add(a, uint32(c-24)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int32)(unsafe.Add(a, uint32(c-40)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c-36)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = Fn9575(m, l1, D, 5, b, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if H == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	j = I - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9443(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
c:
	Fn9528(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	return
d:
	g = 0
	Fn11878(m, g, 8923822, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	Fn11805(m, b+80)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	h = 6
	goto g
}
func Fn7047(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, l, y, n, b, z, A, B, C, D, o, p, d, q, r int32
	var s, t, u, E, c, F, e, G, v, H, I, J, K, L, N, O int32
	var P, Q, w, x, R, S, f, g, h, i, T int32
	_ = R
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(k-3) <= 4294967293 {
		goto g
	}
	n = 9
	b = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch z - 7 {
	case 0:
		o = 1
		goto h
	case 1:
		goto i
	default:
	}
	o = 0
h:
	p = o
j:
	if p == 0 {
		goto k
	}
	d = 1
	if k == d {
		c = d
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if q == 3 {
		c = d
		goto c
	}
	r = 2
	if q == r {
		goto l
	}
	s = 2
	t = l0 - -64
	u = Fn9550(m, t, s)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if u == 2 {
		f = t
		g = r
		h = s
		i = n
		goto b
	}
	c = base.B2i32(u != 0)
c:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F != 7 {
		goto m
	}
	if c == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if v&65280 == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
	return
b:
	Fn9530(m, i, h, 0, g, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return
g:
	l = 1
	Fn9529(m, l, 2)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		f = 0
		g = j
		h = j
		i = l
		goto b
	}
a:
	return
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	C = *(*int32)(unsafe.Add(a, _consts[78]))
	D = Fn11699(m, B, C)
	a = m.M
	p = D
	goto j
k:
	f = b
	g = 10
	h = 1
	i = n
	goto b
e:
	return
f:
	R = Fn7046(m, b, x, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto e
m:
	P = Fn11261(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	if c != 0 {
		goto n
	}
	w = 5442
o:
	x = w
	goto f
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	N = Fn11329(m, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	return
l:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 7 {
		goto d
	}
	J = Fn11261(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	x = 5442
	goto f
n:
	w = 5443
	goto o
}
func Fn7174(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var az, o, P, aA, Q, aB, R, r, S, T, U, V, W, aC, aD, s int32
	var t, u, X, Y, aE, aF, aG, Z, aH, v, aa, ab, ac, ad, aI, w int32
	var ae, aJ, af, aK, aL, aM, aN, b, x, ag, j, k, e, aO, ah, aP int32
	var y, z, aQ, ai, aR, A, B, aS, aj, p, ak, f, l, al, am, aT int32
	var n, an, c, g, aU, ao, C, aV, D, E, aW, ap, F, aX, G, H int32
	var aY, aq, d, ar, as, aZ, a0, I, J, a1, at, K, L, a2, au, h int32
	var i, av, aw, ax, a3, N, ay, a4, q, a5, O int32
	var a6 int64
	az = m.G0
	o = az - 16
	m.G0 = o
	P = 1
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aA != P {
		goto k
	}
	r = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if uint32((S-7)&255) < 2 {
		goto l
	}
	T = 1
	U = r
	V = 9
	W = 6
m:
	Fn9530(m, V, T, 0, W, U)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto d
	}
n:
	m.G0 = o + 16
	return
l:
	if S&255 == 7 {
		goto o
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[79]))
	if t == s {
		w = s
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if X == 1 {
		ad = u
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+24)))
	if aE&252 == 204 {
		goto p
	}
	v = u
	aa = X
q:
	switch aa - 1 {
	case 0:
		ad = v
		goto f
	case 1:
		goto r
	default:
		w = s
	}
e:
	ae = w
s:
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	Fn8929(m, 0, 8192, 8910782, o)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	aK = *(*int32)(unsafe.Add(a, uint32(af)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+56))
	aM = m.T0[aL].(func(*base.Module, int32) int32)(m, af)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto d
	}
	b = aM
t:
	x = b + 32
u:
	ag = 2
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = aO & 4
	if ah != 0 {
		goto v
	}
	if uint32(k) <= uint32(e) {
		f = j
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A = e
	B = aR + e*24 + 8
w:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aS != 0 {
		p = A
		goto g
	}
	aj = A + 1
	if k != aj {
		A = aj
		B = B + 24
		goto w
	}
	f = j
a:
	l = f
x:
	if l == 0 {
		O = ag
		goto h
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if al == 12 {
		goto y
	}
	n = l
	an = al
z:
	if an == 0 {
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if av&65280 == 0 {
		q = n
		goto i
	}
	if av&255 == 10 {
		goto B
	}
	N = n
C:
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = a4 + 1
	q = N
i:
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a6 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = a6
	O = a5
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	goto n
k:
	Q = 1
	Fn9529(m, Q, Q)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		R = 0
		T = R
		U = 0
		V = P
		W = R
		goto m
	}
d:
	return
o:
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	b = aD
	goto t
f:
	aI = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	w = aI + 16
	goto e
r:
	ab = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if ab != 0 {
		goto D
	}
	ac = 8676233
E:
	ae = ac
	goto s
p:
	aF = *(*int32)(unsafe.Add(a, _consts[80]))
	aG = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(aF+aG<<2)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	v = Z
	aa = aH
	goto q
D:
	ac = ab + 16
	goto E
g:
	if uint32(k) <= uint32(p) {
		f = j
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ah != 0 {
		goto F
	}
	f = ak + p*24
	goto a
v:
	if uint32(k) <= uint32(e) {
		f = j
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = e
	z = aP + e<<4 + 8
G:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aQ != 0 {
		p = y
		goto g
	}
	ai = y + 1
	if k != ai {
		y = ai
		z = z + 16
		goto G
	}
	f = j
	goto a
F:
	l = ak + p<<4
	goto x
y:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(am)+8)))
	n = am
	an = aT
	goto z
A:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ao = aU & 4
	if ao != 0 {
		goto H
	}
	F = -1
	if uint32(c) <= uint32(g) {
		i = F
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = g
	H = aX + g*24 + 8
I:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aY != 0 {
		d = G
		ar = F
		goto j
	}
	aq = G + 1
	if c != aq {
		G = aq
		H = H + 24
		goto I
	}
	i = F
b:
	if i == 0 {
		goto u
	}
	O = ag
	goto h
j:
	if uint32(c) <= uint32(d) {
		i = ar
		goto b
	}
	as = c - 1
	if ao != 0 {
		goto J
	}
	if d == as {
		h = c
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = a0 + d*24 + 32
	L = d + 1
K:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if a2 == 0 {
		goto L
	}
	h = L
c:
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	i = 0
	goto b
H:
	C = -1
	if uint32(c) <= uint32(g) {
		i = C
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = g
	E = aV + g<<4 + 8
M:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aW != 0 {
		d = D
		ar = C
		goto j
	}
	ap = D + 1
	if c != ap {
		D = ap
		E = E + 16
		goto M
	}
	i = C
	goto b
N:
	I = aZ + d<<4 + 24
	J = d + 1
O:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if a1 == 0 {
		goto P
	}
	h = J
	goto c
J:
	if d == as {
		h = c
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto N
P:
	at = J + 1
	if at != c {
		I = I + 16
		J = at
		goto O
	}
	h = c
	goto c
L:
	au = L + 1
	if au != c {
		K = K + 24
		L = au
		goto K
	}
	h = c
	goto c
B:
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = aw + 8
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+17)))
	if a3 == 0 {
		q = ax
		goto i
	}
	N = ax
	goto C
}
func Fn7180(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, c, g, t, e, u, h, v, w, b, i, d, x, y, z, A int32
	var B, j, k, C, l, n, D, E, f, o, p, F, G, H, q, I int32
	var J, r, K, L int32
	_ = K
	s = m.G0
	c = s - 80
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	if g&-2 != 2 {
		goto d
	}
	h = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 10 {
		goto e
	}
	b = h
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if i == 7 {
		goto g
	}
	k = i
h:
	if k == 8 {
		goto b
	}
	Fn9530(m, 9, 1, 0, 6, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	m.G0 = c + 80
	return
d:
	Fn9529(m, 2, 3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	Fn9530(m, 1, e, e, e, e)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto c
	}
a:
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	b = w + 8
	goto f
b:
	l = l0 - -64
	n = c + 56
	D = Fn9633(m, l, c+8, n, c+4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto i
	}
	Fn9628(m, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if H == 8 {
		goto j
	}
k:
	if g != 2 {
		goto l
	}
	r = 0
m:
	K = Fn7181(m, c+8, b, r, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(x) < 2 {
		goto b
	}
	y = Fn11286(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if A&64 != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = B - 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if j == 7 {
		goto b
	}
	k = j
	goto h
i:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		goto n
	}
	o = 9
o:
	if f != 0 {
		goto p
	}
	p = 12
q:
	Fn9530(m, o, 2, f, p, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
n:
	o = 2
	goto o
p:
	p = 0
	goto q
j:
	q = 0
	Fn8929(m, q, 8192, 8939953, q)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	if J != 0 {
		goto c
	}
	goto k
l:
	r = l0 + 80
	goto m
}
func Fn7182(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, c, g, t, e, u, h, v, w, b, i, d, x, y, z, A int32
	var B, j, k, C, l, n, D, E, f, o, p, F, G, H, q, I int32
	var J, r, K, L int32
	_ = K
	s = m.G0
	c = s - 80
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	if g&-2 != 2 {
		goto d
	}
	h = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 10 {
		goto e
	}
	b = h
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if i == 7 {
		goto g
	}
	k = i
h:
	if k == 8 {
		goto b
	}
	Fn9530(m, 9, 1, 0, 6, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	m.G0 = c + 80
	return
d:
	Fn9529(m, 2, 3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	Fn9530(m, 1, e, e, e, e)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto c
	}
a:
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	b = w + 8
	goto f
b:
	l = l0 - -64
	n = c + 56
	D = Fn9633(m, l, c+8, n, c+4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto i
	}
	Fn9628(m, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if H == 8 {
		goto j
	}
k:
	if g != 2 {
		goto l
	}
	r = 0
m:
	K = Fn7181(m, c+8, b, r, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(x) < 2 {
		goto b
	}
	y = Fn11286(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if A&64 != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = B - 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if j == 7 {
		goto b
	}
	k = j
	goto h
i:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		goto n
	}
	o = 9
o:
	if f != 0 {
		goto p
	}
	p = 12
q:
	Fn9530(m, o, 2, f, p, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
n:
	o = 2
	goto o
p:
	p = 0
	goto q
j:
	q = 0
	Fn8929(m, q, 8192, 8940062, q)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	if J != 0 {
		goto c
	}
	goto k
l:
	r = l0 + 80
	goto m
}
func Fn7330(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, v, h, w, e, x, y, i, j, z, k, l, n, o, A int32
	var p, B, q, C, r, D, s, b, t, c, E, F, G, H, d, I int32
	var u, J int32
	f = 0
	g = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != g {
		goto c
	}
	e = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 6 {
		goto d
	}
	i = 1
	j = Fn9547(m, e, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if j != 0 {
		p = j
		goto b
	}
	k = e
	l = 9
	n = i
	o = 4
e:
	Fn9530(m, l, n, 0, o, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
b:
	B = *(*int32)(unsafe.Add(a, _consts[81]))
	q = Fn11331(m, B, p)
	a = m.M
	if q == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(C)+20))
	D = *(*int32)(unsafe.Add(a, _consts[71]))
	if r != 0 {
		goto g
	}
	s = D
h:
	b = s
i:
	if b == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t&64 != 0 {
		goto k
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch c {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	if t&128 == 0 {
		goto n
	}
	d = Fn9490(m, c&-8+24)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	u = d + 16
	if c != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(c+u))) = uint8(J)
	return
c:
	h = 1
	Fn9529(m, h, h)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		k = f
		l = g
		n = f
		o = 0
		goto e
	}
a:
	return
d:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	p = y
	goto b
f:
	b = 0
	goto i
g:
	s = r
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return
m:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	G = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	return
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	E = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	return
n:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return
o:
	base.MemoryCopy(m, u, b+16, c)
	goto p
}
func Fn7426(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, w, b, k, x, l, y, z, d, A, B, C, D, n, o, p int32
	var q, e, r, E, F, s, G, H, f, I, J, t, K, L, u, v int32
	var g, h, i, j, N, O, P, Q, R, S, T int32
	c = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k&-2 != 2 {
		goto e
	}
	l = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 9 {
		goto f
	}
g:
	n = 1
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	if o != 0 {
		goto h
	}
	p = 9
i:
	if o != 0 {
		goto j
	}
	q = 14
k:
	g = p
	h = l
	i = n
	j = q
c:
	Fn9530(m, g, i, 0, j, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
l:
	m.G0 = b + 16
	return
b:
	Fn9213(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = Fn9253(m, r, P, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	Fn9216(m, r)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto l
e:
	Fn9529(m, 2, 3)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		g = 1
		h = c
		i = c
		j = 0
		goto c
	}
a:
	return
d:
	e = l0 - -64
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 4 {
		goto m
	}
	s = 2
	G = Fn9553(m, e, b+12, s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		u = e
		v = s
		goto n
	}
o:
	if k == 2 {
		goto b
	}
	f = l0 + 80
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if I == 4 {
		goto p
	}
	t = 3
	K = Fn9553(m, f, b+8, t)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto b
	}
	u = f
	v = t
n:
	g = 9
	h = u
	i = v
	j = 0
	goto c
f:
	z = *(*int32)(unsafe.Add(a, _consts[83]))
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z == A {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, _consts[84]))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B == C {
		goto d
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto g
h:
	p = n
	goto i
j:
	q = 0
	goto k
m:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	goto o
p:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	goto b
}
func Fn7603(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, q, h, e, r, d, s, t, u, i, f, b, v, j, w, c int32
	var x, k, y, l, z, A, B, C, n, D, E, F, G, H, I, J int32
	var K, L, N, o, O, P, Q, p int32
	_, _, _, _, _, _, _, _ = t, z, B, E, G, J, L, P
	g = 0
	q = m.G0
	h = 16
	e = q - h
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	r = m.G0
	d = r - h
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, _consts[85]))
	if s == g {
		goto e
	}
f:
	if 0 < l0 {
		goto g
	}
h:
	O = *(*int32)(unsafe.Add(a, _consts[85]))
	if O == 0 {
		goto i
	}
c:
	p = 16
	m.G0 = d + p
	m.G0 = e + p
	return
e:
	t = Fn8990(m, 9139992, 4)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto f
	}
a:
	return
g:
	i = l0 - 1
	f = l1
	b = g
j:
	v = *(*int32)(unsafe.Add(a, _consts[85]))
	if v == 0 {
		goto k
	}
l:
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, _consts[85]))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if y != 0 {
		goto n
	}
	l = k
o:
	if l == 0 {
		goto p
	}
	B = Fn8990(m, 9300121, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	I = *(*int32)(unsafe.Add(a, _consts[85]))
	if I == 0 {
		goto q
	}
	if b != i {
		goto d
	}
	L = Fn8990(m, 9356698, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	o = b + 1
	if l0 != o {
		f = f + 4
		b = o
		goto j
	}
	goto h
k:
	if b != 0 {
		goto r
	}
	j = 8876762
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	Fn7600(m, 9156258, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto l
r:
	j = 8427329
	goto s
n:
	n = Fn28022(m, c)
	a = m.M
	if k == 0 {
		goto t
	}
	E = Fn8990(m, c, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if i <= b {
		goto b
	}
	G = Fn8990(m, 9296730, 4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
m:
	x = *(*int32)(unsafe.Add(a, _consts[85]))
	l = x
	goto o
p:
	z = Fn8990(m, 9140896, 15)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
t:
	Fn7614(m, c, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
q:
	J = Fn8990(m, 9141238, 6)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto d
i:
	P = Fn8990(m, 9330313, 6)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7731(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ap, cH, cI, cC, c6, cJ, b8, cK, c7, c8, c9, da, b, cL, f, h int32
	var aq, cD, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, b9, i, j, ca, k, cb, l, n, o, p int32
	var q, r, s, t, u, v, aL, w, x, cc, y, cd, z, ce, A, B int32
	var C, D, E, F, G, H, I, J, K, aM, cf, cM, aN, aO, cg, aP int32
	var aQ, ch, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, d int32
	var ci, a4, cj, a5, ck, a6, cl, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, cm, cE, cN, cO, cP, cQ, cR, cS, db, cT, cU, cV, cW, cX, dc int32
	var dd, de, df, dg, c, cY, g, L, bh, cF, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, cn, N int32
	var O, co, P, cp, Q, R, S, T, U, V, W, X, Y, Z, bC, aa int32
	var ab, cq, ac, cr, ad, cs, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, bD, ct, cZ, bE, bF, cu, bG, bH, cv, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, e, cw, bV, cx, bW, cy, bX, cz, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, cA, cG, c0, c1, c2, c3, c4 int32
	var c5, dh, di, cB, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int32
	var dv, dw, dx, dy, dz, dA int32
	ap = l1 + 24
	cH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = 63
	cC = cH & cI
	c6 = 128
	*(*uint8)(unsafe.Add(a, uint32(ap+cC))) = uint8(c6)
	cJ = cC + 1
	b8 = cC ^ cI
	if 7 < uint32(b8) {
		cT = b8
		cU = cH
		cV = cJ
	} else {
		if b8 != 0 {
			base.MemoryFill(m, ap+cJ, int32(0), b8)
		} else {
		}
		cK = 64
		c7 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		c8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		c9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		da = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		b = ap
		cL = cK
		f = c9
		h = c8
		aq = c7
		cD = da
		for {
			ar = *(*int32)(unsafe.Add(a, uint32(b)))
			*(*int32)(unsafe.Add(a, uint32(l1)+88)) = ar
			as = 4
			at = *(*int32)(unsafe.Add(a, uint32(b+as)))
			*(*int32)(unsafe.Add(a, uint32(l1)+92)) = at
			au = *(*int32)(unsafe.Add(a, uint32(b+8)))
			*(*int32)(unsafe.Add(a, uint32(l1)+96)) = au
			av = 12
			aw = *(*int32)(unsafe.Add(a, uint32(b+av)))
			*(*int32)(unsafe.Add(a, uint32(l1)+100)) = aw
			ax = 16
			ay = *(*int32)(unsafe.Add(a, uint32(b+ax)))
			*(*int32)(unsafe.Add(a, uint32(l1)+104)) = ay
			az = 20
			aA = *(*int32)(unsafe.Add(a, uint32(b+az)))
			*(*int32)(unsafe.Add(a, uint32(l1)+108)) = aA
			aB = *(*int32)(unsafe.Add(a, uint32(b+24)))
			*(*int32)(unsafe.Add(a, uint32(l1)+112)) = aB
			aC = *(*int32)(unsafe.Add(a, uint32(b+28)))
			*(*int32)(unsafe.Add(a, uint32(l1)+116)) = aC
			aD = *(*int32)(unsafe.Add(a, uint32(b+32)))
			*(*int32)(unsafe.Add(a, uint32(l1)+120)) = aD
			aE = *(*int32)(unsafe.Add(a, uint32(b+36)))
			*(*int32)(unsafe.Add(a, uint32(l1)+124)) = aE
			aF = *(*int32)(unsafe.Add(a, uint32(b+40)))
			*(*int32)(unsafe.Add(a, uint32(l1)+128)) = aF
			aG = *(*int32)(unsafe.Add(a, uint32(b+44)))
			*(*int32)(unsafe.Add(a, uint32(l1)+132)) = aG
			aH = *(*int32)(unsafe.Add(a, uint32(b+48)))
			*(*int32)(unsafe.Add(a, uint32(l1)+136)) = aH
			aI = *(*int32)(unsafe.Add(a, uint32(b+52)))
			*(*int32)(unsafe.Add(a, uint32(l1)+140)) = aI
			aJ = *(*int32)(unsafe.Add(a, uint32(b+56)))
			*(*int32)(unsafe.Add(a, uint32(l1)+144)) = aJ
			aK = *(*int32)(unsafe.Add(a, uint32(b+60)))
			*(*int32)(unsafe.Add(a, uint32(l1)+148)) = aK
			b9 = 7
			i = base.I32_rotl(ar+(cD+(f&(h^aq)^aq))-680876936, b9) + f
			j = base.I32_rotl(aq+at+(i&(f^h)^h)-389564586, av) + i
			ca = 17
			k = base.I32_rotl(h+au+(j&(i^f)^f)+606105819, ca) + j
			cb = 22
			l = base.I32_rotl(f+aw+(k&(i^j)^i)-1044525330, cb) + k
			n = base.I32_rotl(i+ay+(l&(j^k)^j)-176418897, b9) + l
			o = base.I32_rotl(j+aA+(n&(l^k)^k)+1200080426, av) + n
			p = base.I32_rotl(aB+k+(o&(l^n)^l)-1473231341, ca) + o
			q = base.I32_rotl(l+aC+(p&(n^o)^n)-45705983, cb) + p
			r = base.I32_rotl(n+aD+(q&(o^p)^o)+1770035416, b9) + q
			s = base.I32_rotl(o+aE+(r&(q^p)^p)-1958414417, av) + r
			t = base.I32_rotl(aF+p+(s&(q^r)^q)-42063, ca) + s
			u = base.I32_rotl(q+aG+(t&(r^s)^r)-1990404162, cb) + t
			v = base.I32_rotl(r+aH+(u&(s^t)^s)+1804603682, b9) + u
			aL = base.I32_rotl(s+aI+(v&(u^t)^t)-40341101, av) + v
			w = base.I32_rotl(aJ+t+(aL&(u^v)^u)-1502002290, ca) + aL
			x = base.I32_rotl(u+aK+(w&(v^aL)^v)+1236535329, cb) + w
			cc = 5
			y = base.I32_rotl(v+at+((x^w)&aL^w)-165796510, cc) + x
			cd = 9
			z = base.I32_rotl(aL+aB+((y^x)&w^x)-1069501632, cd) + y
			ce = 14
			A = base.I32_rotl(aG+w+((z^y)&x^y)+643717713, ce) + z
			B = base.I32_rotl(x+ar+((z^A)&y^z)-373897302, az) + A
			C = base.I32_rotl(y+aA+((B^A)&z^A)-701558691, cc) + B
			D = base.I32_rotl(z+aF+((C^B)&A^B)+38016083, cd) + C
			E = base.I32_rotl(aK+A+((D^C)&B^C)-660478335, ce) + D
			F = base.I32_rotl(B+ay+((D^E)&C^D)-405537848, az) + E
			G = base.I32_rotl(C+aE+((F^E)&D^E)+568446438, cc) + F
			H = base.I32_rotl(D+aJ+((G^F)&E^F)-1019803690, cd) + G
			I = base.I32_rotl(aw+E+((H^G)&F^G)-187363961, ce) + H
			J = base.I32_rotl(F+aD+((H^I)&G^H)+1163531501, az) + I
			K = base.I32_rotl(G+aI+((J^I)&H^I)-1444681467, cc) + J
			aM = base.I32_rotl(H+au+((K^J)&I^J)-51403784, cd) + K
			cf = base.I32_rotl(aC+I+((aM^K)&J^K)+1735328473, ce) + aM
			cM = aM ^ cf
			aN = base.I32_rotl(J+aH+(K&cM^aM)-1926607734, az) + cf
			aO = base.I32_rotl(K+aA+(cM^aN)-378558, as) + aN
			cg = 11
			aP = base.I32_rotl(aM+aD+(aN^cf^aO)-2022574463, cg) + aO
			aQ = base.I32_rotl(aG+cf+(aO^aN^aP)+1839030562, ax) + aP
			ch = 23
			aR = base.I32_rotl(aN+aJ+(aO^aP^aQ)-35309556, ch) + aQ
			aS = base.I32_rotl(aO+at+(aR^(aP^aQ))-1530992060, as) + aR
			aT = base.I32_rotl(aP+ay+(aR^aQ^aS)+1272893353, cg) + aS
			aU = base.I32_rotl(aC+aQ+(aS^aR^aT)-155497632, ax) + aT
			aV = base.I32_rotl(aR+aF+(aS^aT^aU)-1094730640, ch) + aU
			aW = base.I32_rotl(aS+aI+(aV^(aT^aU))+681279174, as) + aV
			aX = base.I32_rotl(aT+ar+(aV^aU^aW)-358537222, cg) + aW
			aY = base.I32_rotl(aw+aU+(aW^aV^aX)-722521979, ax) + aX
			aZ = base.I32_rotl(aV+aB+(aW^aX^aY)+76029189, ch) + aY
			a0 = base.I32_rotl(aW+aE+(aZ^(aX^aY))-640364487, as) + aZ
			a1 = base.I32_rotl(aX+aH+(aZ^aY^a0)-421815835, cg) + a0
			a2 = base.I32_rotl(aK+aY+(a0^aZ^a1)+530742520, ax) + a1
			a3 = base.I32_rotl(aZ+au+(a0^a1^a2)-995338651, ch) + a2
			d = -1
			ci = 6
			a4 = base.I32_rotl(a0+ar+(a3|(a1^d)^a2)-198630844, ci) + a3
			cj = 10
			a5 = base.I32_rotl(a1+aC+(a4|(a2^d)^a3)+1126891415, cj) + a4
			ck = 15
			a6 = base.I32_rotl(aJ+a2+(a5|(a3^d)^a4)-1416354905, ck) + a5
			cl = 21
			a7 = base.I32_rotl(a3+aA+(a6|(a4^d)^a5)-57434055, cl) + a6
			a8 = base.I32_rotl(a4+aH+(a7|(a5^d)^a6)+1700485571, ci) + a7
			a9 = base.I32_rotl(a5+aw+(a8|(a6^d)^a7)-1894986606, cj) + a8
			ba = base.I32_rotl(aF+a6+(a9|(a7^d)^a8)-1051523, ck) + a9
			bb = base.I32_rotl(a7+at+(ba|(a8^d)^a9)-2054922799, cl) + ba
			bc = base.I32_rotl(a8+aD+(bb|(a9^d)^ba)+1873313359, ci) + bb
			bd = base.I32_rotl(a9+aK+(bc|(ba^d)^bb)-30611744, cj) + bc
			be = base.I32_rotl(aB+ba+(bd|(bb^d)^bc)-1560198380, ck) + bd
			bf = base.I32_rotl(bb+aI+(be|(bc^d)^bd)+1309151649, cl) + be
			bg = base.I32_rotl(bc+ay+(bf|(bd^d)^be)-145523070, ci) + bf
			cm = base.I32_rotl(bd+aG+(bg|(be^d)^bf)-1120210379, cj) + bg
			cE = base.I32_rotl(au+be+(cm|(bf^d)^bg)+718787259, ck) + cm
			cN = f + cE + base.I32_rotl(bf+aE+(cE|(bg^d)^cm)-343485551, cl)
			cO = cE + h
			cP = cm + aq
			cQ = bg + cD
			cR = -64
			cS = cL + cR
			if cS != 0 {
				b = b - cR
				cL = cS
				f = cN
				h = cO
				aq = cP
				cD = cQ
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = cP
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = cO
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cN
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cQ
		db = *(*int32)(unsafe.Add(a, uint32(l1)))
		cT = cK
		cU = db
		cV = 0
	}
	cW = cT - 8
	if cW != 0 {
		base.MemoryFill(m, ap+cV, int32(0), cW)
	} else {
	}
	cX = cU << 3
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = cX
	*(*int32)(unsafe.Add(a, uint32(l1))) = cX
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	de = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	df = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = ap
	cY = 64
	g = df
	L = de
	bh = dd
	cF = dg
	for {
		bi = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bi
		bj = 4
		bk = *(*int32)(unsafe.Add(a, uint32(c+bj)))
		*(*int32)(unsafe.Add(a, uint32(l1)+92)) = bk
		bl = *(*int32)(unsafe.Add(a, uint32(c+8)))
		*(*int32)(unsafe.Add(a, uint32(l1)+96)) = bl
		bm = 12
		bn = *(*int32)(unsafe.Add(a, uint32(c+bm)))
		*(*int32)(unsafe.Add(a, uint32(l1)+100)) = bn
		bo = 16
		bp = *(*int32)(unsafe.Add(a, uint32(c+bo)))
		*(*int32)(unsafe.Add(a, uint32(l1)+104)) = bp
		bq = 20
		br = *(*int32)(unsafe.Add(a, uint32(c+bq)))
		*(*int32)(unsafe.Add(a, uint32(l1)+108)) = br
		bs = *(*int32)(unsafe.Add(a, uint32(c+24)))
		*(*int32)(unsafe.Add(a, uint32(l1)+112)) = bs
		bt = *(*int32)(unsafe.Add(a, uint32(c+28)))
		*(*int32)(unsafe.Add(a, uint32(l1)+116)) = bt
		bu = *(*int32)(unsafe.Add(a, uint32(c+32)))
		*(*int32)(unsafe.Add(a, uint32(l1)+120)) = bu
		bv = *(*int32)(unsafe.Add(a, uint32(c+36)))
		*(*int32)(unsafe.Add(a, uint32(l1)+124)) = bv
		bw = *(*int32)(unsafe.Add(a, uint32(c+40)))
		*(*int32)(unsafe.Add(a, uint32(l1)+128)) = bw
		bx = *(*int32)(unsafe.Add(a, uint32(c+44)))
		*(*int32)(unsafe.Add(a, uint32(l1)+132)) = bx
		by = *(*int32)(unsafe.Add(a, uint32(c+48)))
		*(*int32)(unsafe.Add(a, uint32(l1)+136)) = by
		bz = *(*int32)(unsafe.Add(a, uint32(c+52)))
		*(*int32)(unsafe.Add(a, uint32(l1)+140)) = bz
		bA = *(*int32)(unsafe.Add(a, uint32(c+56)))
		*(*int32)(unsafe.Add(a, uint32(l1)+144)) = bA
		bB = *(*int32)(unsafe.Add(a, uint32(c+60)))
		*(*int32)(unsafe.Add(a, uint32(l1)+148)) = bB
		cn = 7
		N = base.I32_rotl(bi+(cF+(g&(L^bh)^bh))-680876936, cn) + g
		O = base.I32_rotl(bh+bk+(N&(g^L)^L)-389564586, bm) + N
		co = 17
		P = base.I32_rotl(L+bl+(O&(N^g)^g)+606105819, co) + O
		cp = 22
		Q = base.I32_rotl(g+bn+(P&(N^O)^N)-1044525330, cp) + P
		R = base.I32_rotl(N+bp+(Q&(O^P)^O)-176418897, cn) + Q
		S = base.I32_rotl(O+br+(R&(Q^P)^P)+1200080426, bm) + R
		T = base.I32_rotl(bs+P+(S&(Q^R)^Q)-1473231341, co) + S
		U = base.I32_rotl(Q+bt+(T&(R^S)^R)-45705983, cp) + T
		V = base.I32_rotl(R+bu+(U&(S^T)^S)+1770035416, cn) + U
		W = base.I32_rotl(S+bv+(V&(U^T)^T)-1958414417, bm) + V
		X = base.I32_rotl(bw+T+(W&(U^V)^U)-42063, co) + W
		Y = base.I32_rotl(U+bx+(X&(V^W)^V)-1990404162, cp) + X
		Z = base.I32_rotl(V+by+(Y&(W^X)^W)+1804603682, cn) + Y
		bC = base.I32_rotl(W+bz+(Z&(Y^X)^X)-40341101, bm) + Z
		aa = base.I32_rotl(bA+X+(bC&(Y^Z)^Y)-1502002290, co) + bC
		ab = base.I32_rotl(Y+bB+(aa&(Z^bC)^Z)+1236535329, cp) + aa
		cq = 5
		ac = base.I32_rotl(Z+bk+((ab^aa)&bC^aa)-165796510, cq) + ab
		cr = 9
		ad = base.I32_rotl(bC+bs+((ac^ab)&aa^ab)-1069501632, cr) + ac
		cs = 14
		ae = base.I32_rotl(bx+aa+((ad^ac)&ab^ac)+643717713, cs) + ad
		af = base.I32_rotl(ab+bi+((ad^ae)&ac^ad)-373897302, bq) + ae
		ag = base.I32_rotl(ac+br+((af^ae)&ad^ae)-701558691, cq) + af
		ah = base.I32_rotl(ad+bw+((ag^af)&ae^af)+38016083, cr) + ag
		ai = base.I32_rotl(bB+ae+((ah^ag)&af^ag)-660478335, cs) + ah
		aj = base.I32_rotl(af+bp+((ah^ai)&ag^ah)-405537848, bq) + ai
		ak = base.I32_rotl(ag+bv+((aj^ai)&ah^ai)+568446438, cq) + aj
		al = base.I32_rotl(ah+bA+((ak^aj)&ai^aj)-1019803690, cr) + ak
		am = base.I32_rotl(bn+ai+((al^ak)&aj^ak)-187363961, cs) + al
		an = base.I32_rotl(aj+bu+((al^am)&ak^al)+1163531501, bq) + am
		ao = base.I32_rotl(ak+bz+((an^am)&al^am)-1444681467, cq) + an
		bD = base.I32_rotl(al+bl+((ao^an)&am^an)-51403784, cr) + ao
		ct = base.I32_rotl(bt+am+((bD^ao)&an^ao)+1735328473, cs) + bD
		cZ = bD ^ ct
		bE = base.I32_rotl(an+by+(ao&cZ^bD)-1926607734, bq) + ct
		bF = base.I32_rotl(ao+br+(cZ^bE)-378558, bj) + bE
		cu = 11
		bG = base.I32_rotl(bD+bu+(bE^ct^bF)-2022574463, cu) + bF
		bH = base.I32_rotl(bx+ct+(bF^bE^bG)+1839030562, bo) + bG
		cv = 23
		bI = base.I32_rotl(bE+bA+(bF^bG^bH)-35309556, cv) + bH
		bJ = base.I32_rotl(bF+bk+(bI^(bG^bH))-1530992060, bj) + bI
		bK = base.I32_rotl(bG+bp+(bI^bH^bJ)+1272893353, cu) + bJ
		bL = base.I32_rotl(bt+bH+(bJ^bI^bK)-155497632, bo) + bK
		bM = base.I32_rotl(bI+bw+(bJ^bK^bL)-1094730640, cv) + bL
		bN = base.I32_rotl(bJ+bz+(bM^(bK^bL))+681279174, bj) + bM
		bO = base.I32_rotl(bK+bi+(bM^bL^bN)-358537222, cu) + bN
		bP = base.I32_rotl(bn+bL+(bN^bM^bO)-722521979, bo) + bO
		bQ = base.I32_rotl(bM+bs+(bN^bO^bP)+76029189, cv) + bP
		bR = base.I32_rotl(bN+bv+(bQ^(bO^bP))-640364487, bj) + bQ
		bS = base.I32_rotl(bO+by+(bQ^bP^bR)-421815835, cu) + bR
		bT = base.I32_rotl(bB+bP+(bR^bQ^bS)+530742520, bo) + bS
		bU = base.I32_rotl(bQ+bl+(bR^bS^bT)-995338651, cv) + bT
		e = -1
		cw = 6
		bV = base.I32_rotl(bR+bi+(bU|(bS^e)^bT)-198630844, cw) + bU
		cx = 10
		bW = base.I32_rotl(bS+bt+(bV|(bT^e)^bU)+1126891415, cx) + bV
		cy = 15
		bX = base.I32_rotl(bA+bT+(bW|(bU^e)^bV)-1416354905, cy) + bW
		cz = 21
		bY = base.I32_rotl(bU+br+(bX|(bV^e)^bW)-57434055, cz) + bX
		bZ = base.I32_rotl(bV+by+(bY|(bW^e)^bX)+1700485571, cw) + bY
		b0 = base.I32_rotl(bW+bn+(bZ|(bX^e)^bY)-1894986606, cx) + bZ
		b1 = base.I32_rotl(bw+bX+(b0|(bY^e)^bZ)-1051523, cy) + b0
		b2 = base.I32_rotl(bY+bk+(b1|(bZ^e)^b0)-2054922799, cz) + b1
		b3 = base.I32_rotl(bZ+bu+(b2|(b0^e)^b1)+1873313359, cw) + b2
		b4 = base.I32_rotl(b0+bB+(b3|(b1^e)^b2)-30611744, cx) + b3
		b5 = base.I32_rotl(bs+b1+(b4|(b2^e)^b3)-1560198380, cy) + b4
		b6 = base.I32_rotl(b2+bz+(b5|(b3^e)^b4)+1309151649, cz) + b5
		b7 = base.I32_rotl(b3+bp+(b6|(b4^e)^b5)-145523070, cw) + b6
		cA = base.I32_rotl(b4+bx+(b7|(b5^e)^b6)-1120210379, cx) + b7
		cG = base.I32_rotl(bl+b5+(cA|(b6^e)^b7)+718787259, cy) + cA
		c0 = g + cG + base.I32_rotl(b6+bv+(cG|(b7^e)^cA)-343485551, cz)
		c1 = cG + L
		c2 = cA + bh
		c3 = b7 + cF
		c4 = -64
		c5 = cY + c4
		if c5 != 0 {
			c = c - c4
			cY = c5
			g = c0
			L = c1
			bh = c2
			cF = c3
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = c2
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = c1
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c3
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(dh)
	di = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cB = 8
	dj = int32(uint32(di) >> (uint(cB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(dj)
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(dk)
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(dl)
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(dm)
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	do = int32(uint32(dn) >> (uint(cB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(do)
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(dp)
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(dq)
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(dr)
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dt = int32(uint32(ds) >> (uint(cB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(dt)
	du = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(du)
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(dv)
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(dw)
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dy = int32(uint32(dx) >> (uint(cB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(dy)
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(dz)
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(dA)
	base.MemoryFill(m, l1, int32(0), int32(152))
	return
}
func Fn7903(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, K, q, L, r, g, N, O, s, t, P, u, v, w, x, Q int32
	var c, y, d, R, z, h, e, A, B, i, C, D, j, k, S, E int32
	var F, l, G, b, n, f, T, U, V, W, H, I, J, o, X int32
	p = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != p {
		goto d
	}
	g = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 6 {
		goto e
	}
	s = 1
	t = Fn9547(m, g, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if t != 0 {
		c = t
		goto b
	}
	u = s
	v = g
	w = 9
	x = 4
f:
	Fn9530(m, w, u, 0, x, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
b:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = Fn9490(m, y&-8+24)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	z = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	h = d + 16
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e <= z {
		o = h
		goto c
	}
	A = e + 16
	B = e & 3
	if B != 0 {
		goto g
	}
	l = h
	G = A
h:
	if uint32(e) < 4 {
		o = l
		goto c
	}
	b = l
	n = G + 4
i:
	f = n + c
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f-5))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f-6))))
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f-7))))
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f-8))))
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(W)
	H = 4
	I = b + H
	J = n - H
	if 20 < J {
		b = I
		n = J
		goto i
	}
	o = I
c:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	return
d:
	q = 1
	Fn9529(m, q, q)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		r = 0
		u = r
		v = 0
		w = p
		x = r
		goto f
	}
a:
	return
e:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	c = O
	goto b
g:
	i = h
	C = A
	D = B
j:
	j = 1
	k = C - j
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k+c))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(S)
	E = i + j
	F = D - j
	if F != 0 {
		i = E
		C = k
		D = F
		goto j
	}
	l = E
	G = k
	goto h
}
func Fn7911(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, E, l, F, n, h, G, H, o, p, I, q, r, s, t, J int32
	var i, b, c, K, u, d, L, e, f, j, v, w, x, y, z, A int32
	var B, C, N, D, g, O int32
	k = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != k {
		goto c
	}
	h = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 6 {
		goto d
	}
	o = 1
	p = Fn9547(m, h, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if p != 0 {
		i = p
		goto b
	}
	q = o
	r = 9
	s = h
	t = 4
e:
	Fn9530(m, r, q, 0, t, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = Fn9490(m, b&-8+24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = c + 16
	if b != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(L)
	if b != 0 {
		goto h
	}
	D = u
	g = d
i:
	if D+d != g {
		goto j
	}
k:
	return
c:
	l = 1
	Fn9529(m, l, l)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		n = 0
		q = n
		r = k
		s = 0
		t = n
		goto e
	}
a:
	return
d:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	i = H
	goto b
f:
	base.MemoryCopy(m, d, i+16, b)
	goto g
h:
	e = d
	f = d
	j = b
l:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if v == 92 {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(v)
	y = -1
	z = e + 1
n:
	A = f + 1
	B = y + j
	if B != 0 {
		e = z
		f = A
		j = B
		goto l
	}
	C = A
o:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = N
	g = C
	goto i
m:
	if j == 1 {
		C = f
		goto o
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if w != 48 {
		goto p
	}
	x = 0
q:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(x)
	y = -2
	z = e + 2
	goto n
p:
	x = w
	goto q
j:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g - d
	goto k
}
func Fn7936(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, E, n, F, e, G, H, o, p, I, q, r, s, t, J int32
	var d, f, K, c, L, u, v, w, g, h, b, x, y, i, z, A int32
	var B, C, N, j, O, D int32
	k = 0
	l = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != l {
		goto d
	}
	e = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 6 {
		goto e
	}
	o = 1
	p = Fn9547(m, e, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if p != 0 {
		d = p
		goto b
	}
	q = e
	r = 9
	s = o
	t = 4
f:
	Fn9530(m, r, s, 0, t, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == 0 {
		goto g
	}
	c = Fn9490(m, f&-8+24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	u = c + 16
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v != 0 {
		goto h
	}
	C = u
i:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(N)
	j = c
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	O = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if O&64 != 0 {
		goto k
	}
	D = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	return
d:
	n = 1
	Fn9529(m, n, n)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		q = k
		r = l
		s = k
		t = 0
		goto f
	}
a:
	return
e:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	d = H
	goto b
g:
	K = *(*int32)(unsafe.Add(a, _consts[71]))
	j = K
	goto j
h:
	w = d + 16
	g = u
	h = w
m:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((b-97)&255) <= 25 {
		goto n
	}
	if 25 < uint32((b-65)&255) {
		i = b
		goto c
	}
	if uint32(b&255) < 78 {
		goto o
	}
	y = -78
p:
	i = b + y + 65
c:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(i)
	z = 1
	A = g + z
	B = h + z
	if uint32(B) < uint32(w+v) {
		g = A
		h = B
		goto m
	}
	C = A
	goto i
n:
	if uint32(b&255) < 110 {
		goto q
	}
	x = -110
r:
	i = b + x + 97
	goto c
q:
	x = -84
	goto r
o:
	y = -52
	goto p
k:
	D = 6
	goto l
}
func Fn7946(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, C, b, D, k, E, c, F, l, n, G, o, H, d, p, q int32
	var I, r, s, f, J, K, t, L, N, g, O, P, u, Q, R, v int32
	var w, h, i, j, x, y, z, A, S, B, T, U, V int32
	e = 0
	C = m.G0
	b = C - 16
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 3 {
		goto e
	}
	c = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F != 6 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != 0 {
		d = o
		goto b
	}
	H = *(*int32)(unsafe.Add(a, 12))
	r = 0
	s = H
g:
	f = l0 - -64
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if J == 4 {
		goto h
	}
	t = 2
	L = Fn9553(m, f, b+12, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		v = f
		w = t
		goto i
	}
j:
	g = l0 + 80
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if O == 4 {
		goto k
	}
	u = 3
	Q = Fn9553(m, g, b+8, u)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto c
	}
	v = g
	w = u
i:
	h = v
	i = w
	j = 0
d:
	x = h
	y = i
	z = j
	A = 9
l:
	Fn9530(m, A, y, 0, z, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
m:
	m.G0 = b + 16
	return
c:
	B = *(*int32)(unsafe.Add(a, _consts[86]))
	if B != 0 {
		goto n
	}
o:
	T = Fn9501(m, r+16, s)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = T
	V = 1
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto m
e:
	k = 3
	Fn9529(m, k, k)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		x = e
		y = e
		z = e
		A = 1
		goto l
	}
a:
	return
b:
	p = 16
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = Fn28022(m, d+p)
	a = m.M
	if q == I {
		r = d
		s = q
		goto g
	}
	h = c
	i = 1
	j = p
	goto d
f:
	l = 1
	n = Fn9547(m, c, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if n != 0 {
		d = n
		goto b
	}
	h = c
	i = l
	j = 16
	goto d
h:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	goto j
k:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	goto c
n:
	Fn28045(m, B)
	a = m.M
	goto o
}
func Fn7985(m *base.Module, l0 int32) {
	a := m.M
	var b, q, r, i, s, c, t, u, j, v, d, w, x, k, y, e int32
	var z, A, l, B, f, C, D, n, E, g, F, G, o, H, h, I int32
	var J, p, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if q&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	i = r - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if t&64 != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	j = u - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	Fn9443(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if w&64 != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	k = x - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	Fn9443(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if z&64 != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	l = A - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto e
	}
	Fn9443(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == 0 {
		goto f
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if C&64 != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	n = D - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto f
	}
	Fn9443(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == 0 {
		goto g
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if F&64 != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	o = G - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	if o != 0 {
		goto g
	}
	Fn9443(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == 0 {
		goto h
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if I&64 != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	p = J - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	if p != 0 {
		goto h
	}
	Fn9443(m, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	Fn9443(m, l0)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		return
	}
a:
	return
}
func Fn8050(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, d, w, x, n, o, p, f, b, c, g, i, q, r, s, y int32
	var z, h, j, A, e, B, t, u, k, v, C, D, E int32
	l = Fn28022(m, l0)
	a = m.M
	d = Fn9493(m, l, 2, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	if l == 0 {
		goto g
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(n)
	o = d + 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if p != 0 {
		goto h
	}
	k = o
i:
	v = k - 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if C == 46 {
		goto j
	}
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(E)
	return d
f:
	return 0
g:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(x)
	return d
h:
	f = l0 + 1
	b = o
	c = p
	g = n
k:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b-1))))
	switch c - 43 {
	case 0, 2:
		goto l
	case 1:
		goto c
	default:
	}
	if c != 95 {
		goto c
	}
l:
	if i == 46 {
		e = b
		goto b
	}
m:
	A = 46
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(A)
	e = b + 1
b:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	t = f + 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if u != 0 {
		f = t
		b = e
		c = u
		g = B
		goto k
	}
	k = e
	goto i
c:
	q = 48
	r = c - q
	s = g - q
	if uint32(s) < 10 {
		goto d
	}
	if g == 46 {
		goto d
	}
	if uint32(r&255) < 10 {
		goto n
	}
d:
	if uint32(r&255) < 10 {
		goto a
	}
	if c == 46 {
		goto a
	}
	if 9 < uint32(s) {
		goto a
	}
	if g == 46 {
		goto a
	}
n:
	if i == 46 {
		h = b
		j = c
		goto e
	}
	y = 46
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	h = b + 1
	j = z
e:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(j)
	e = h + 1
	goto b
a:
	if base.B2i32(uint32(c-48) < 10)|base.B2i32(uint32(c|32-97) < 26) != 0 {
		h = b
		j = c
		goto e
	}
	if i != 46 {
		goto m
	}
	e = b
	goto b
j:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(D)
	return d
}
func Fn8441(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, q, a, r, s, t, h, i, u, v, w, x, d, j, y, k int32
	var f, z, A, B, g, C, l, D, n, o, E, e, p int32
	c = 0
	q = m.G0
	a = q - 80
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = c
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+24)))
	t = *(*int32)(unsafe.Add(b, _consts[88]))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = t
	h = 16
	*(*int32)(unsafe.Add(b, uint32(a+h))) = a + 72
	*(*int32)(unsafe.Add(b, uint32(a+20))) = a + 56
	*(*int32)(unsafe.Add(b, uint32(a+24))) = a + 68
	*(*int32)(unsafe.Add(b, uint32(a+28))) = a + 52
	*(*int32)(unsafe.Add(b, uint32(a+32))) = a - -64
	*(*int32)(unsafe.Add(b, uint32(a+36))) = a + 48
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 44
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 76
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = a + 60
	if s == 8 {
		goto d
	}
	i = c
e:
	u = Fn9566(m, r, i, 9288930, a)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(a)+44))
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	d = *(*int32)(unsafe.Add(b, uint32(x-8)))
	if d == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(a)+64))
	f = -1
	z = *(*int32)(unsafe.Add(b, uint32(a)+76))
	A = *(*int32)(unsafe.Add(b, uint32(a)+72))
	B = *(*int32)(unsafe.Add(b, uint32(a)+68))
	g = Fn13210(m, d, z, A, B)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g == -1 {
		e = f
		goto b
	}
	if k != 0 {
		goto g
	}
	n = g
h:
	o = Fn13194(m, d)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if o == -1 {
		e = f
		goto b
	}
	e = o + n
b:
	if e == -1 {
		goto i
	}
	p = 3
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = p
c:
	m.G0 = a + 80
	return
d:
	i = l0 + h
	goto e
a:
	return
f:
	j = 0
	Fn11878(m, j, 8490611, j)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
g:
	l = Fn13202(m, d, k)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l == -1 {
		e = f
		goto b
	}
	n = l + g
	goto h
i:
	p = 2
	goto j
}
func Fn8521(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, b, ak, al, am, an, ao, ap, y, c, aq, ar, N, as, at, au int32
	var av, aw, f, z, O, P, o, ax, p, Q, ay, R, az, q, aA, A int32
	var B, C, S, T, U, D, V, E, r, W, aB, X, Y, Z, k, aC int32
	var g, aD, d, aa, aE, s, aF, ab, ac, ad, aG, aH, F, aI, G, t int32
	var aJ, u, H, aK, l, i, h, aL, ae, aM, e, af, aN, I, aO, ag int32
	var ah, aP, ai, aQ, J, v, aR, w, K, aS, x, n, L int32
	var j int64
	aj = m.G0
	b = aj - 48
	m.G0 = b
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	al = Fn9565(m, ak, 8514543, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == -1 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if an == 0 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(ap-32)))
	if y != 0 {
		goto u
	}
v:
	Fn11882(m, 8491047, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
t:
	Fn9543(m, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
w:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(y)+14)))
	if ar == 1 {
		goto x
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 65536 <= uint32(at) {
		goto y
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j = Fn27660(m, c, av, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if j < 0 {
		goto z
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	O = b + 44
	P = 64
	o = 0
	ax = m.G0
	p = ax - 16
	m.G0 = p
	Q = Fn27608(m, c, j, P, o)
	a = m.M
	if Q == o {
		q = o
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	R = Fn27738(m, ay, p+12, P, c+8)
	a = m.M
	if R == 0 {
		q = o
		goto h
	}
	if O != 0 {
		goto A
	}
B:
	q = R
h:
	m.G0 = p + 16
	if q == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aA != f {
		goto i
	}
	A = 0
	if f == A {
		E = A
		goto j
	}
	B = q
	C = z
	S = f
C:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if T == U {
		goto D
	}
	E = T - U
j:
	if E == 0 {
		goto g
	}
i:
	if f != 0 {
		goto E
	}
	h = 0
	aL = Fn27608(m, c, j, h, h)
	a = m.M
	if aL == h {
		x = -1
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ae&2 != 0 {
		goto F
	}
	if ae&8 != 0 {
		goto G
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+64))
	e = aM + base.I32_wrap_i64(j)<<4
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if af != 0 {
		goto H
	}
I:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag == 0 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	if ah == 0 {
		goto k
	}
	aP = Fn27736(m, ah, h)
	a = m.M
	if aP != 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ai != 0 {
		v = ai
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	J = Fn27602(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = J
	if J != 0 {
		v = J
		goto m
	}
	Fn27619(m, c+8, 14, 0)
	a = m.M
	Fn27737(m, h)
	a = m.M
	n = -1
f:
	if n == 0 {
		goto g
	}
	L = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
	goto b
u:
	c = *(*int32)(unsafe.Add(a, uint32(y)))
	if c != 0 {
		goto w
	}
	goto v
x:
	N = 0
	Fn11878(m, N, 8917025, N)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
y:
	Fn9538(m, 2, 8542017, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	L = 3
	goto n
A:
	az = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(O))) = az
	goto B
D:
	D = 1
	V = S - D
	if V != 0 {
		B = B + D
		C = C + D
		S = V
		goto C
	}
	E = A
	goto j
E:
	r = 0
	W = -1
	aB = Fn27608(m, c, j, r, r)
	a = m.M
	if aB == r {
		l = W
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if X&2 != 0 {
		goto J
	}
	if X&8 != 0 {
		goto K
	}
	if z != 0 {
		goto o
	}
	if f == 0 {
		goto o
	}
	Fn27619(m, c+8, 18, 0)
	a = m.M
	i = -1
d:
	if i == 0 {
		goto g
	}
	L = 2
	goto n
c:
	i = l
	goto d
J:
	Fn27619(m, c+8, 25, 0)
	a = m.M
	i = -1
	goto d
K:
	Fn27619(m, c+8, 34, 0)
	a = m.M
	i = -1
	goto d
o:
	Y = 0
	if f == Y {
		g = r
		goto p
	}
	Z = 0
	k = Fn27740(m, z, f, Z, c+8)
	a = m.M
	if k == Z {
		l = W
		goto c
	}
	aC = Fn27746(m, k, 0)
	a = m.M
	if aC != 3 {
		g = k
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 2
	g = k
p:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+64))
	d = aD + base.I32_wrap_i64(j)<<4
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aa != 0 {
		goto L
	}
	ab = Y
M:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if ac == 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	if ad == 0 {
		goto q
	}
	aG = Fn27736(m, ad, g)
	a = m.M
	if aG != 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = aH
N:
	if F != 0 {
		t = F
		goto s
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	G = Fn27602(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	if G != 0 {
		t = G
		goto s
	}
	Fn27619(m, c+8, 14, 0)
	a = m.M
	Fn27737(m, g)
	a = m.M
	i = -1
	goto d
L:
	aE = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	Fn27737(m, aE)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aF & -5
	ab = s
	goto M
r:
	Fn27737(m, g)
	a = m.M
	u = 0
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if H == u {
		l = u
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(H)))
	if aK != 0 {
		l = u
		goto c
	}
	Fn27604(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	l = u
	goto c
q:
	if g == 0 {
		goto r
	}
	F = ab
	goto N
s:
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = g
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ | 4
	i = 0
	goto d
e:
	n = x
	goto f
F:
	Fn27619(m, c+8, 25, 0)
	a = m.M
	n = -1
	goto f
G:
	Fn27619(m, c+8, 34, 0)
	a = m.M
	n = -1
	goto f
H:
	aN = *(*int32)(unsafe.Add(a, uint32(af)+56))
	Fn27737(m, aN)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aO & -5
	goto I
l:
	Fn27737(m, h)
	a = m.M
	w = 0
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if K == w {
		x = w
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(K)))
	if aS != 0 {
		x = w
		goto e
	}
	Fn27604(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	x = w
	goto e
k:
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = h
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aR | 4
	n = 0
	goto f
}
func Fn8569(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, o, e, f, x, y, h, z, i, A, B, C, p, d, q int32
	var D, j, E, F, G, H, g, r, s, t, c, k, I, l, n, J int32
	var u, K, L, v, N int32
	var O int64
	_ = A
	w = m.G0
	b = w - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	e = l0
	f = 0
d:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if f != 0 {
		goto e
	}
	i = 1
f:
	A = Fn11745(m, b+8, i, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = C
	d = i
g:
	*(*uint8)(unsafe.Add(a, uint32(p+d+15))) = uint8(x)
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if D != 0 {
		e = e + 1
		f = q
		goto d
	}
	if o&1 != 0 {
		goto h
	}
	j = d
i:
	if l1 != 0 {
		goto j
	}
	G = Fn9490(m, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = G
k:
	r = base.B2i32(g != 0) & o
	if r != 0 {
		goto l
	}
	s = 0
m:
	t = s + g
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k != 0 {
		goto n
	}
o:
	if r == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	I = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if I != 1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[91]))
	if l == 0 {
		goto b
	}
	if l1 != 0 {
		goto p
	}
	n = 83
q:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == J {
		goto b
	}
	u = l + n<<3
	O = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = O + 1
b:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if K&64 != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	v = L - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto c
	}
	Fn9443(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return t
e:
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	h = y + 1
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(h) < uint32(z) {
		p = f
		d = h
		goto g
	}
	i = h
	goto f
a:
	return 0
h:
	j = d + 8
	goto i
j:
	E = Fn9441(m, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = E
	goto k
l:
	s = 8
	goto m
n:
	base.MemoryCopy(m, t, c+16, k)
	goto o
p:
	n = 84
	goto q
}
func Fn8967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var y, e, z, f, A, p, B, b, q, g, j, c, C, r, s, d int32
	var k, h, t, u, D, v, w, l, x, n, o, E, i int32
	y = m.G0
	e = y - 16
	m.G0 = e
	if l1 == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = Fn11427(m, l1, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 99 < f {
		b = f
		goto b
	}
	p = -1
	if f == p {
		b = f
		goto b
	}
	Fn11872(m, 2, 9206944, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = p
c:
	m.G0 = e + 16
	return i
b:
	q = 0
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	j = -1
	if base.B2i32(b != j)&base.B2i32(b <= 99) != 0 {
		o = j
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+148))
	C = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if uint32(c) < uint32(C) {
		o = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+156)) = b
	if b != -1 {
		d = b
		goto e
	}
	if uint32(c) < 1073741825 {
		d = 200
		goto e
	}
	r = 1073741824
	if r < c {
		goto h
	}
	s = c + r
i:
	n = s
f:
	*(*int32)(unsafe.Add(a, uint32(g)+152)) = n
	o = 0
d:
	if l5 == 8 {
		i = q
		goto c
	}
	if o != -1 {
		i = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	Fn11872(m, 2, 8956641, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = -1
	goto c
g:
	b = -1
	goto b
a:
	return 0
e:
	k = base.I32_div_u_s(c, int32(100))
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(d)*base.I64_extend_i32_u(k))>>32)) != 0 {
		n = 2147483647
		goto f
	}
	h = 100
	t = base.I32_div_u_s(d, h)
	u = c - k*h
	D = base.I32_div_u_s((d-t*h)*u&65535, h)
	v = t*u + D
	w = v + d*k
	if uint32(w) < uint32(v) {
		goto j
	}
	l = w
k:
	if 2147483647 <= uint32(l) {
		goto l
	}
	x = l
m:
	n = x
	goto f
h:
	s = 2147483647
	goto i
j:
	l = -1
	goto k
l:
	x = 2147483647
	goto m
}
func Fn9298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, h, c, s, g, t, u, v, w, x, y, i, z, e, A int32
	var B, C, D, j, k, E, F, G, l, n, o, f, p, q, H, d int32
	var I int64
	r = m.G0
	b = r - 32
	m.G0 = b
	if l2 != 4097 {
		d = -1
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = Fn9465(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(g)
	I = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	t = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(c)+23)) = t
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	v = Fn10041(m, u, c, b+16, g, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x&64 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	i = y - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	Fn9443(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	e = -1
	if v == e {
		goto e
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	k = 2
	if uint32(k) <= uint32(j-k) {
		goto f
	}
	q = 0
g:
	Fn11805(m, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = q
b:
	m.G0 = b + 32
	return d
a:
	return 0
e:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 16
	Fn9221(m, l0, 0, 2, 1, 39, 9290579, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = e
	goto b
f:
	switch j {
	case 0:
		d = e
		goto b
	default:
	case 6:
		goto d
	}
	E = Fn11649(m, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto d
	}
	Fn11805(m, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = e
	goto b
d:
	l = 4095
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(l) <= uint32(o) {
		goto h
	}
	f = o
i:
	if f != 0 {
		goto j
	}
k:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[94]))) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(l1+f))) = uint8(p)
	q = 4097
	goto g
h:
	f = l
	goto i
j:
	base.MemoryCopy(m, l1, n+16, f)
	goto k
}
func Fn9346(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, g, v, K, L, N, O, P, w, Q, R, S, T, U, V, W int32
	var X, Y, Z, h, aa, ab, ac, x, e, k, i, ad, l, n, d, y int32
	var o, z, p, A, q, B, C, D, r, ae, E, s, F, G, j, af int32
	var c, ag, ah, ai, aj, ak, f int32
	var b, H, t, I, al, u float64
	_, _, _, _, _, _, _ = O, R, U, Y, ab, ah, aj
	J = m.G0
	g = J - 16
	m.G0 = g
	v = -1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch K - 1 {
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
	default:
		f = v
	}
d:
	m.G0 = g + 16
	return f
c:
	f = 0
	goto d
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < k {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if k <= 47 {
		goto m
	}
n:
	l = e + 16
	n = g + 12
	d = 0
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	o = base.B2i32(y == 45)
	z = l + o
	p = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if base.B2i32(p == 48)&base.B2i32(2 <= uint32(i)) != 0 {
		c = d
		goto a
	}
	A = i - o
	if 10 < A {
		c = d
		goto a
	}
	if base.B2i32(A == 10)&base.B2i32(51 <= p) != 0 {
		c = d
		goto a
	}
	q = p - 48
	*(*int32)(unsafe.Add(a, uint32(n))) = q
	if y == 45 {
		goto o
	}
	B = 1
p:
	if i != B {
		goto q
	}
	j = q
r:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if af == 45 {
		goto s
	}
	if j < 0 {
		c = d
		goto a
	}
t:
	c = 1
a:
	if c == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ah = Fn11319(m, x, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	goto c
k:
	b = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(b)<<1) {
		goto u
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto v
	}
	u = b
	h = base.I32_trunc_sat_f64_s(b)
f:
	if base.F64_ne(u, base.F64_convert_i32_s(h)) != 0 {
		f = v
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = Fn11319(m, aa, h)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto c
j:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = Fn11319(m, W, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto c
i:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = Fn11319(m, T, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto c
h:
	w = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = Fn11319(m, Q, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	f = w
	goto d
g:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, _consts[71]))
	O = Fn11316(m, L, N)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		f = 0
		goto d
	}
b:
	return 0
u:
	u = b
	h = 0
	goto f
v:
	H = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), H)), b)
	if base.F64_lt(t, float64(0)) != 0 {
		goto w
	}
	I = t
x:
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	u = al
	h = base.I32_trunc_sat_f64_u(I)
	goto f
w:
	I = base.F64_add(base.F64_ceil(t), H)
	goto x
e:
	aj = Fn11316(m, x, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto c
m:
	if k != 45 {
		goto e
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((ad-58)&255) < 246 {
		goto e
	}
	goto n
o:
	B = 2
	goto p
q:
	C = o ^ -1 + i
	D = q
	r = z + 1
y:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	E = (ae - 48) & 255
	if 9 < uint32(E) {
		c = d
		goto a
	}
	s = D*10 + E
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	F = 1
	G = C - F
	if G != 0 {
		C = G
		D = s
		r = r + F
		goto y
	}
	j = s
	goto r
s:
	if j-1 < 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0 - j
	goto t
}
func Fn9714(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, x, f, C, y, g, D, h, E, i, F, G, H, j, z, b int32
	var I, J, k, K, l, L, n, N, o, O, p, P, Q, R, q, A int32
	var c, S, T, r, U, s, V, B, d, t, W, X, Y, u, e, v int32
	var Z int32
	_, _, _ = F, P, W
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if x == w {
		goto c
	}
	f = w
f:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1+f+16))))
	if 31 < uint32(C) {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = D + 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) < uint32(E) {
		j = h
		z = g
		goto i
	}
	i = h
j:
	F = Fn11745(m, l0, i, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = i
	z = H
i:
	b = 34
	*(*uint8)(unsafe.Add(a, uint32(j+z+15))) = uint8(b)
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = j
	Fn9706(m, l0, b, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		B = b
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = K + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(L) <= uint32(l) {
		d = l
		t = b
		goto b
	}
	u = k
	e = l
	v = b
e:
	*(*uint8)(unsafe.Add(a, uint32(u+e+15))) = uint8(v)
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = e
	return
b:
	W = Fn11745(m, l0, d, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = Y
	e = d
	v = t
	goto e
d:
	d = 1
	t = B
	goto b
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = N + 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) < uint32(O) {
		q = o
		A = n
		goto l
	}
	p = o
m:
	P = Fn11745(m, l0, p, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = p
	A = R
l:
	c = 39
	*(*uint8)(unsafe.Add(a, uint32(q+A+15))) = uint8(c)
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = q
	Fn9715(m, l0, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 0 {
		B = c
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = U + 1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(s) < uint32(V) {
		u = r
		e = s
		v = c
		goto e
	}
	d = s
	t = c
	goto b
g:
	y = f + 1
	if y != x {
		f = y
		goto f
	}
	goto c
h:
	i = 1
	goto j
a:
	return
k:
	p = 1
	goto m
}
func Fn9784(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, C, b, o, D, f, E, F, p, q, G, g, h, H, I, r int32
	var s, J, c, t, u, v, w, x, y, K, z, d, i, L, N, O int32
	var P, Q, R, A, B, j, k, l, n, S int32
	e = 0
	C = m.G0
	b = C - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o&-2 != 2 {
		goto f
	}
	f = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 6 {
		goto g
	}
	p = 1
	q = Fn9547(m, f, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if q == 0 {
		A = f
		B = p
		goto e
	}
	g = q
h:
	h = l0 - -64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H == 6 {
		goto i
	}
	r = 2
	s = Fn9547(m, h, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if s == 0 {
		A = h
		B = r
		goto e
	}
	c = s
j:
	t = 0
	if o == 2 {
		d = t
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if u == 3 {
		d = 0
		goto b
	}
	v = 2
	if u != v {
		goto k
	}
	d = 128
b:
	i = Fn10043(m, g, t, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if i != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn11872(m, 2, 8881823, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
c:
	m.G0 = b + 16
	return
d:
	Fn9530(m, n, k, 0, l, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
f:
	Fn9529(m, 2, 3)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		j = e
		k = e
		l = e
		n = 1
		goto d
	}
a:
	return
e:
	j = A
	k = B
	l = 4
	n = 9
	goto d
g:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	g = F
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	c = I
	goto j
m:
	if y != 0 {
		goto n
	}
	z = 128
o:
	d = z
	goto b
k:
	w = 3
	x = l0 + 80
	y = Fn9550(m, x, w)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if y != 2 {
		goto m
	}
	j = x
	k = w
	l = v
	n = 9
	goto d
n:
	z = 0
	goto o
l:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = Fn9626(m, c+16, N, i, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto p
	}
	Fn9544(m, 2, c, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
}
func Fn9809(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, I, J, K, k, s, t, l, c, n, d, o, L, N, p int32
	var u, v, w, g, h, O, P, Q, x, R, y, S, q, z, T, U int32
	var A, B, C, V, i, D, e, W, r, X, Y, Z, aa, j, ab, ac int32
	var ad, f, E, F, G int32
	H = m.G0
	b = H - 16
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	J = Fn9565(m, I, 9053415, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == -1 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = 8884345
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if t != 0 {
		goto f
	}
	w = s
g:
	g = w
	h = 0
b:
	O = Fn27873(m, h)
	a = m.M
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	Q = Fn27873(m, P)
	a = m.M
	if O-Q == 0 {
		goto h
	}
	y = Fn11259(m, 25637252, k)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if y == 0 {
		goto e
	}
	q = y
i:
	z = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if z != 0 {
		goto j
	}
k:
	A = base.B2i32(z != 0)
	B = *(*int32)(unsafe.Add(a, _consts[95]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if C != 0 {
		goto l
	}
	G = A
m:
	if G&1 != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.G0 = b + 16
	return
a:
	return
f:
	l = k + 17
	c = s
	n = 4
	d = t
n:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if o == 0 {
		g = c
		h = d
		goto b
	}
	if n == 0 {
		g = c
		h = d
		goto b
	}
	if d != o {
		goto o
	}
p:
	p = 1
	u = c + p
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v != 0 {
		l = l + p
		c = u
		n = n - p
		d = v
		goto n
	}
	w = u
	goto g
o:
	L = Fn27873(m, d)
	a = m.M
	N = Fn27873(m, o)
	a = m.M
	if L != N {
		g = c
		h = d
		goto b
	}
	goto p
h:
	x = Fn11258(m, 25637252, 8807159, 4)
	a = m.M
	if x == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	q = R
	goto i
j:
	T = Fn11261(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	goto k
l:
	V = *(*int32)(unsafe.Add(a, uint32(B)+16))
	i = V
	D = C * 24
	e = A
q:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if W == 0 {
		f = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if X != 1 {
		f = e
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)+60))
	if Y != q {
		f = e
		goto c
	}
	if e&1 == 0 {
		goto r
	}
s:
	j = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ab&64 == 0 {
		goto t
	}
u:
	Fn9596(m, l1, j)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = 1
c:
	E = 24
	F = D - E
	if F != 0 {
		i = i + E
		D = F
		e = f
		goto q
	}
	G = f
	goto m
r:
	Z = Fn11261(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	goto s
t:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ac + 1
	goto u
}
func Fn9969(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, k, s, t, u, l, v, w, x, y, g, e, d, n, h int32
	var o, p, i, c, z, q, f, j, A, B, C, D int32
	r = m.G0
	b = r - 32
	m.G0 = b
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = l0
	s = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = s
	t = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(l2)+44)) = base.B2i32(t != -1)
	u = *(*int32)(unsafe.Add(a, _consts[98]))
	l = *(*int32)(unsafe.Add(a, uint32(u+l1<<2)))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if v != k {
		j = 0
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if w&128 != 0 {
		goto c
	}
d:
	y = *(*int32)(unsafe.Add(a, _consts[101]))
	g = y << 2
	e = (g + 7) & -8
	d = *(*int32)(unsafe.Add(a, _consts[102]))
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(e) <= uint32(n-h) {
		goto e
	}
	o = e + 16
	p = n - d
	if uint32(p) < uint32(o) {
		goto f
	}
	i = p
g:
	c = Fn9490(m, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[102])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i + c
	q = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = q + e
	f = q
h:
	if g == 0 {
		j = f
		goto b
	}
	base.MemoryFill(m, f, int32(0), g)
	j = f
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	A = Fn11291(m, l0+44, l, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto i
	}
	m.G0 = b + 32
	return
c:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = x | 1024
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = h + e
	f = h
	goto h
f:
	i = o
	goto g
a:
	return
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	Fn11874(m, 64, 9257716, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10214(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, q, r, s, c, g, h, t, u, v, b, w, x, i, y int32
	var j, z, A, k, l, B, C, D, n, o, E, p, F, G, e int32
	_, _ = z, C
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + f
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch q {
	case 0:
		goto f
	default:
		c = d
	case 10:
		goto g
	}
a:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if g != t {
		b = 0
		goto b
	}
	if uint32(g) < 4 {
		b = 1
		goto b
	}
	u = Fn11691(m, c, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	b = u
b:
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	if w != 0 {
		goto h
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if i != 18 {
		goto i
	}
	if b != 0 {
		goto j
	}
	z = 25493620
	A = *(*int32)(unsafe.Add(a, _consts[103]))
	k = A - 1
	*(*int32)(unsafe.Add(a, _consts[103])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto k
	}
l:
	B = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if B == 1 {
		p = l
		goto d
	}
	e = l
e:
	return e
g:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	c = s + 8
	goto a
f:
	Fn10105(m, f, l0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = 25638056
		goto a
	}
c:
	return 0
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	return x
d:
	F = Fn10127(m, l0, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	e = F
	goto e
m:
	if b == 0 {
		goto n
	}
	C = 25493620
	D = *(*int32)(unsafe.Add(a, _consts[103]))
	n = D - 1
	*(*int32)(unsafe.Add(a, _consts[103])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if n == 0 {
		goto o
	}
p:
	E = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if E != 1 {
		e = o
		goto e
	}
	p = o
	goto d
i:
	if i == 34 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto q
	}
	j = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = j
	return l1 + 28
q:
	j = 3
	goto r
j:
	return l1 + 56
k:
	*(*int32)(unsafe.Add(a, _consts[103])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
n:
	return l1 + 56
o:
	*(*int32)(unsafe.Add(a, _consts[103])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
}
func Fn10220(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, q, r, s, c, g, h, t, u, v, b, w, x, i, y int32
	var j, z, A, k, l, B, C, D, n, o, E, p, F, G, e int32
	_, _ = z, C
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + f
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch q {
	case 0:
		goto f
	default:
		c = d
	case 10:
		goto g
	}
a:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if g != t {
		b = 1
		goto b
	}
	if uint32(g) < 4 {
		b = 0
		goto b
	}
	u = Fn11691(m, c, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	b = u ^ 1
b:
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	if w != 0 {
		goto h
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if i != 18 {
		goto i
	}
	if b != 0 {
		goto j
	}
	z = 25493620
	A = *(*int32)(unsafe.Add(a, _consts[103]))
	k = A - 1
	*(*int32)(unsafe.Add(a, _consts[103])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto k
	}
l:
	B = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if B == 1 {
		p = l
		goto d
	}
	e = l
e:
	return e
g:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	c = s + 8
	goto a
f:
	Fn10105(m, f, l0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = 25638056
		goto a
	}
c:
	return 0
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	return x
d:
	F = Fn10127(m, l0, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	e = F
	goto e
m:
	if b == 0 {
		goto n
	}
	C = 25493620
	D = *(*int32)(unsafe.Add(a, _consts[103]))
	n = D - 1
	*(*int32)(unsafe.Add(a, _consts[103])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if n == 0 {
		goto o
	}
p:
	E = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if E != 1 {
		e = o
		goto e
	}
	p = o
	goto d
i:
	if i == 34 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto q
	}
	j = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = j
	return l1 + 28
q:
	j = 3
	goto r
j:
	return l1 + 56
k:
	*(*int32)(unsafe.Add(a, _consts[103])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
n:
	return l1 + 56
o:
	*(*int32)(unsafe.Add(a, _consts[103])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
}
func Fn10355(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, x, k, y, d, l, n, z, e, o, f, p, A, B, b int32
	var C, D, E, F, c, G, g, H, I, h, q, J, K, i, L, r int32
	var N, s, O, P, Q, j, R, t, S, u, T, U, V, W int32
	_ = E
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = x + l0
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + y
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if l == 12 {
		goto g
	}
	e = d
	o = l
h:
	if o&255 != 10 {
		b = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	p = f + 8
	A = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if A == 0 {
		b = p
		goto b
	}
	Fn10354(m, f, k, l1, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = p
i:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if G == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + I
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if q&65280 == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
c:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if L == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	s = N - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11804(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if R == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	u = S - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11804(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
e:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = m.G0
	m.G0 = W + 32
	return V + 28
f:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[105])))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, b, b, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = b
	goto i
g:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	e = n
	o = z
	goto h
a:
	return 0
}
func Fn10508(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, d, u, v, w, x, e, y, z, f, A, i, B, j, C, D int32
	var E, F, g, k, l, G, b, n, o, H, I, c, J, K, p, L int32
	var h, N, q, O, r, P, Q, s int32
	var R int64
	t = m.G0
	d = t - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = Fn10124(m, l0+4, v, d+12, w+x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + F
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if k == 12 {
		goto e
	}
	b = g
	n = k
f:
	if n&255 == 10 {
		goto g
	}
	c = Fn9465(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 111669149698
	R = *(*int64)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	p = c
h:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if N == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	r = O - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11804(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	s = l1 + 28
i:
	m.G0 = d + 16
	return s
a:
	return 0
d:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if A == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	j = B - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11804(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = E
	goto i
e:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	b = l
	n = G
	goto f
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = H + 1
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	p = I
	goto h
}
func Fn10855(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, Z, e, aa, ab, s, t, f, ac, h, i, d, ad, ae, u, af int32
	var ag, v, l, w, ah, x, y, z, A, c, B, C, j, D, E, F int32
	var G, n, H, I, J, K, o, L, N, O, g, P, Q, R, ai, aj int32
	var S, p, T, U, q, ak, al, V, am, r, an, k, ao, ap, W, aq int32
	var X, ar, Y, as, at int32
	var au, av, aw int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa != 0 {
		goto d
	}
	s = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(ac) < uint32(f) {
		goto f
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if aj&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = t + f*28
b:
	S = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if uint32(f) < uint32(S) {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if q&1 != 0 {
		goto i
	}
	V = q
j:
	*(*int32)(unsafe.Add(a, _consts[79])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if an&260 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(r)+36))
	if k == 0 {
		goto a
	}
	if k&1 != 0 {
		goto k
	}
	W = k
l:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aq == 1 {
		goto m
	}
	X = 25643192
n:
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = W + ar<<2
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if as == 3 {
		goto a
	}
	Fn11611(m, b, Y)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto o
	}
a:
	return am | 1
d:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + ab
	goto e
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if ad&1 == 0 {
		goto p
	}
q:
	u = h << 4
	af = *(*int32)(unsafe.Add(a, uint32(i)+44))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+60))
	v = af + ag
	if d == v {
		goto r
	}
	y = b + u
	z = (v - d) << 4
	if d+1 == h {
		goto s
	}
	A = h - d
	c = y
	B = 0
	C = A & -2
t:
	j = c + z
	D = 40
	E = c + D
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = F
	G = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = G
	n = 32
	au = *(*int64)(unsafe.Add(a, uint32(c+n)))
	*(*int64)(unsafe.Add(a, uint32(j+n))) = au
	H = 24
	I = c + H
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(j+H))) = J
	K = 16
	av = *(*int64)(unsafe.Add(a, uint32(c+K)))
	*(*int64)(unsafe.Add(a, uint32(j+K))) = av
	*(*int32)(unsafe.Add(a, uint32(I))) = G
	o = J | (B | F)
	L = c - n
	N = C - 2
	if N != 0 {
		c = L
		B = o
		C = N
		goto t
	}
	if A&1 == 0 {
		R = o
		goto u
	}
	O = o
	g = L + 32
v:
	P = z + g
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = Q
	aw = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(P))) = aw
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	R = O | Q
u:
	if R&65280 == 0 {
		goto c
	}
w:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ai | 524288
c:
	goto b
p:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + d*28
	goto q
r:
	l = b + u + 41
	w = d - h
x:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ah != 0 {
		goto w
	}
	x = w + 1
	if x != 0 {
		l = l - 16
		w = x
		goto x
	}
	goto c
s:
	O = 0
	g = y + 32
	goto v
g:
	p = f<<4 + b + 56
	T = f - S
y:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	U = T + 1
	if U != 0 {
		p = p + 16
		T = U
		goto y
	}
	goto h
i:
	ak = *(*int32)(unsafe.Add(a, _consts[106]))
	al = *(*int32)(unsafe.Add(a, uint32(ak+q)))
	V = al
	goto j
k:
	ao = *(*int32)(unsafe.Add(a, _consts[106]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+k)))
	W = ap
	goto l
m:
	X = 25643196
	goto n
o:
	return 0
}
func Fn10865(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, r, b, k, l, n, s, t, o, e, f, u, g, v, w, x int32
	var c, h, y, z, d, A, B, C, D, i, E, F, p, G, H, I int32
	var J, q, K, L int32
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
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if w&6 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = 0
b:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 16
	return L + 28
e:
	Fn10105(m, k, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
		o = t
		e = 25638056
		goto f
	}
a:
	return 0
d:
	y = *(*int32)(unsafe.Add(a, uint32(f)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+36))
	d = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, 2, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
	Fn10860(m, f, h, b, l1, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	if c == 0 {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if I&64 != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	q = J - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
g:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	c = 0
	h = u
	goto d
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if B == 15 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if F&33554431 != 0 {
		goto k
	}
	p = 0
l:
	Fn10434(m, d, p, l1, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = 1
	goto c
j:
	Fn10434(m, d, 0, l1, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
k:
	p = i
	goto l
}
func Fn10886(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, d, z, A, b, B, e, C, k, D, h, i, l, n, o, f int32
	var p, g, q, E, F, c, G, H, r, I, s, J, K, t, u, L int32
	var N, O, v, w, P, x, Q, R, j int32
	_, _ = J, N
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + y
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch z {
	case 0:
		goto h
	default:
	case 8:
		goto i
	case 10:
		goto j
	}
b:
	c = 0
c:
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	if G != 0 {
		goto k
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if r != 18 {
		goto l
	}
	if c != 0 {
		goto m
	}
	J = 25493620
	K = *(*int32)(unsafe.Add(a, _consts[103]))
	t = K - 1
	*(*int32)(unsafe.Add(a, _consts[103])) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if t == 0 {
		goto n
	}
o:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if L == 1 {
		x = u
		goto d
	}
	j = u
e:
	return j
h:
	Fn10099(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	goto b
j:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	d = E + 8
	goto g
i:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l0+A)))
	if b == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if b == e {
		c = 1
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if C&1 != 0 {
		goto p
	}
	o = e
q:
	f = *(*int32)(unsafe.Add(a, uint32(o)+8))
	p = base.B2i32(f == b)
	if f == b {
		g = p
		goto a
	}
	if f != 0 {
		o = f
		goto q
	}
	g = p
a:
	q = g
r:
	c = q
	goto c
p:
	k = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if k == 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+288))
	h = D
	i = k - 1
t:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	n = base.B2i32(l == b)
	if l == b {
		g = n
		goto a
	}
	if i != 0 {
		h = h + 4
		i = i - 1
		goto t
	}
	g = n
	goto a
s:
	q = 0
	goto r
f:
	return 0
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	return H
d:
	Q = Fn10127(m, l0, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto f
	}
	j = Q
	goto e
u:
	if c == 0 {
		goto v
	}
	N = 25493620
	O = *(*int32)(unsafe.Add(a, _consts[103]))
	v = O - 1
	*(*int32)(unsafe.Add(a, _consts[103])) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if v == 0 {
		goto w
	}
x:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if P != 1 {
		j = w
		goto e
	}
	x = w
	goto d
l:
	if r == 34 {
		goto u
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto y
	}
	s = 2
z:
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = s
	return l1 + 28
y:
	s = 3
	goto z
m:
	return l1 + 56
n:
	*(*int32)(unsafe.Add(a, _consts[103])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
v:
	return l1 + 56
w:
	*(*int32)(unsafe.Add(a, _consts[103])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto x
}
func Fn10981(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, t, h, u, v, w, i, x, j, d, y, f, z, A, B int32
	var C, D, E, F, G, k, H, l, c, n, o, p, I, g, q, J int32
	var e, K, r, L, N int32
	var O int64
	_ = D
	s = m.G0
	b = s - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = t & -4
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if u != 1 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch v {
	case 0:
		goto f
	case 1:
		goto d
	default:
	}
a:
	k = Fn10103(m, b+12, h, 0, l1, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if k != 0 {
		goto g
	}
	l = 25638056
h:
	c = l
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n&65280 == 0 {
		e = c
		goto e
	}
	if n&255 == 10 {
		goto i
	}
	g = c
j:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = J + 1
	e = g
e:
	O = *(*int64)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + K
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(r))) = O
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 16
	return N + 28
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	j = x + h
	d = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if d == 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if y != 0 {
		c = d
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(j+8)))
	z = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if z&33554431 == 0 {
		c = d
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = Fn9858(m, C, b+12, b+8, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	Fn11878(m, 0, 8656905, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	c = 25638056
	goto c
f:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = 1
	if uint32(i) < uint32(w&15-i) {
		goto a
	}
	goto d
b:
	return 0
g:
	l = k
	goto h
i:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = o + 8
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	if I == 0 {
		e = p
		goto e
	}
	g = p
	goto j
}
func Fn11022(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, q, c, r, s, t, u, v, b, w, d, x, g, y, h, z int32
	var A, B, C, i, D, j, E, F, k, l, G, H, I, n, o, J int32
	var p, K, L, e int32
	_, _ = E, H
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r == 7 {
		goto e
	}
	Fn11021(m, c, f, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	b = 0
f:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if x == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	h = y - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11804(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	if B != 0 {
		goto g
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if i != 18 {
		goto h
	}
	if b != 0 {
		goto i
	}
	E = 25493620
	F = *(*int32)(unsafe.Add(a, _consts[103]))
	k = F - 1
	*(*int32)(unsafe.Add(a, _consts[103])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto j
	}
k:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if G == 1 {
		p = l
		goto c
	}
	e = l
d:
	return e
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = Fn11020(m, s, f, l0)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		b = t
		goto f
	}
a:
	return 0
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	return C
c:
	K = Fn10127(m, l0, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = K
	goto d
l:
	if b == 0 {
		goto m
	}
	H = 25493620
	I = *(*int32)(unsafe.Add(a, _consts[103]))
	n = I - 1
	*(*int32)(unsafe.Add(a, _consts[103])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if n == 0 {
		goto n
	}
o:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if J != 1 {
		e = o
		goto d
	}
	p = o
	goto c
h:
	if i == 34 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto p
	}
	j = 2
q:
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = j
	return l1 + 28
p:
	j = 3
	goto q
i:
	return l1 + 56
j:
	*(*int32)(unsafe.Add(a, _consts[103])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
m:
	return l1 + 56
n:
	*(*int32)(unsafe.Add(a, _consts[103])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
}
func Fn11024(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, f, c, r, s, t, u, v, b, w, d, x, g, y, h, z int32
	var A, B, C, i, D, j, E, F, k, l, G, H, I, n, o, J int32
	var p, K, L, e int32
	_, _ = E, H
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + q
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r == 7 {
		goto e
	}
	Fn11021(m, c, f, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	b = 0
f:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if x == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	h = y - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11804(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	if B != 0 {
		goto g
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if i != 18 {
		goto h
	}
	if b != 0 {
		goto i
	}
	E = 25493620
	F = *(*int32)(unsafe.Add(a, _consts[103]))
	k = F - 1
	*(*int32)(unsafe.Add(a, _consts[103])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto j
	}
k:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if G == 1 {
		p = l
		goto c
	}
	e = l
d:
	return e
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = Fn11020(m, s, f, l0)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		b = t
		goto f
	}
a:
	return 0
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	return C
c:
	K = Fn10127(m, l0, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = K
	goto d
l:
	if b == 0 {
		goto m
	}
	H = 25493620
	I = *(*int32)(unsafe.Add(a, _consts[103]))
	n = I - 1
	*(*int32)(unsafe.Add(a, _consts[103])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if n == 0 {
		goto n
	}
o:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if J != 1 {
		e = o
		goto d
	}
	p = o
	goto c
h:
	if i == 34 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto p
	}
	j = 2
q:
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = j
	return l1 + 28
p:
	j = 3
	goto q
i:
	return l1 + 56
j:
	*(*int32)(unsafe.Add(a, _consts[103])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
m:
	return l1 + 56
n:
	*(*int32)(unsafe.Add(a, _consts[103])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
}
func Fn11028(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, f, r, c, s, t, u, v, w, b, x, d, y, g, z, h int32
	var A, B, C, D, i, E, j, F, G, k, l, H, I, J, n, o int32
	var K, p, L, N, e int32
	_, _ = F, I
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s == 7 {
		goto e
	}
	Fn11021(m, c, f, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = 0
f:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if y == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	h = z - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11804(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	if C != 0 {
		goto g
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if i != 18 {
		goto h
	}
	if b != 0 {
		goto i
	}
	F = 25493620
	G = *(*int32)(unsafe.Add(a, _consts[103]))
	k = G - 1
	*(*int32)(unsafe.Add(a, _consts[103])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto j
	}
k:
	H = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if H == 1 {
		p = l
		goto c
	}
	e = l
d:
	return e
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = Fn11020(m, t, f, l0)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		b = u
		goto f
	}
a:
	return 0
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	return D
c:
	L = Fn10127(m, l0, p)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = L
	goto d
l:
	if b == 0 {
		goto m
	}
	I = 25493620
	J = *(*int32)(unsafe.Add(a, _consts[103]))
	n = J - 1
	*(*int32)(unsafe.Add(a, _consts[103])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if n == 0 {
		goto n
	}
o:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if K != 1 {
		e = o
		goto d
	}
	p = o
	goto c
h:
	if i == 34 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto p
	}
	j = 2
q:
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = j
	return l1 + 28
p:
	j = 3
	goto q
i:
	return l1 + 56
j:
	*(*int32)(unsafe.Add(a, _consts[103])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
m:
	return l1 + 56
n:
	*(*int32)(unsafe.Add(a, _consts[103])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
}
func Fn11169(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, C, f, l, n, o, D, i, E, c, d, F, G, H, p, I int32
	var q, J, r, s, g, K, L, t, j, e, u, v, w, N, k, x int32
	var O, h, P, y, Q, z, R, A, S, T, U, V, W, B int32
	var X int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + C
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if l != 7 {
		goto f
	}
	i = f
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if E != 4 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if F&4 != 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q+(J|c)<<2)))
	if r != -1 {
		goto j
	}
k:
	j = 0
l:
	if j == 0 {
		goto a
	}
	e = j
m:
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if u&65280 == 0 {
		h = e
		goto d
	}
	if u&255 == 10 {
		goto n
	}
	k = e
o:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
	h = k
d:
	X = *(*int64)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + P
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(y))) = X
	B = l1
p:
	return B + 28
b:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = W
	goto p
a:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10088(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10587(m, i, b, 1, l1, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if R == 1 {
		goto q
	}
	A = 0
r:
	Fn10591(m, z, b+A, l1, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	goto b
f:
	if l != 10 {
		z = f
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	o = n + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if D != 7 {
		z = o
		goto e
	}
	i = o
	goto g
i:
	G = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(G) <= uint32(c) {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	p = H + c<<4
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if I != 0 {
		e = p
		goto m
	}
	goto a
j:
	s = r
s:
	g = s + q
	K = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if K != c {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if L == 0 {
		j = g
		goto l
	}
t:
	t = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if t != -1 {
		s = t
		goto s
	}
	goto k
n:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = v + 8
	N = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if N == 0 {
		h = w
		goto d
	}
	k = w
	goto o
q:
	A = 16
	goto r
c:
	return 0
}
func Fn11222(m *base.Module, l0 int32) {
	a := m.M
	var e, o, h, p, b, q, r, s, t, u, v, w, i, f, d, x int32
	var y, j, g, c, z, k, A, l, n, B, C int32
	_ = B
	e = *(*int32)(unsafe.Add(a, _consts[108]))
	if e != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[111]))
	q = *(*int32)(unsafe.Add(a, _consts[112]))
	if b != q {
		goto d
	}
	if uint32(b) < 1073741824 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if r&1 != 0 {
		goto a
	}
	Fn11872(m, 2, 9345990, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	t = 1
	*(*uint8)(unsafe.Add(a, _consts[113])) = uint8(t)
	u = 257
	*(*uint16)(unsafe.Add(a, _consts[114])) = uint16(u)
	v = *(*int32)(unsafe.Add(a, _consts[112]))
	j = v
f:
	g = *(*int32)(unsafe.Add(a, _consts[111]))
	if g == j {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = g + 1
	c = g
b:
	z = *(*int32)(unsafe.Add(a, _consts[109]))
	k = 2
	*(*int32)(unsafe.Add(a, uint32(z+c<<(uint(k)%32)))) = l0 | k
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = 524288
	if uint32(l) <= uint32(c) {
		goto h
	}
	n = c
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A&1023 | n<<10
	B = 25641992
	C = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = C + 1
g:
	return
c:
	o = *(*int32)(unsafe.Add(a, _consts[109]))
	h = 2
	p = *(*int32)(unsafe.Add(a, uint32(o+e<<(uint(h)%32))))
	*(*int32)(unsafe.Add(a, _consts[108])) = int32(uint32(p) >> (uint(h) % 32))
	c = e
	goto b
d:
	*(*int32)(unsafe.Add(a, _consts[111])) = b + 1
	c = b
	goto b
a:
	w = *(*int32)(unsafe.Add(a, _consts[109]))
	i = 131072
	if uint32(b) < uint32(i) {
		goto j
	}
	f = b + i
k:
	if 1073741824 <= uint32(f) {
		goto l
	}
	d = f
m:
	x = Fn9497(m, w, d<<2)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[112])) = d
		*(*int32)(unsafe.Add(a, _consts[109])) = x
		j = d
		goto f
	}
e:
	return
j:
	f = b << 1
	goto k
l:
	d = 1073741824
	goto m
h:
	n = c&524287 | l
	goto i
}
func Fn11662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, j, d, k, l, b, n, o, c, p, q, r, s, t, g, u int32
	var v, w, x, y, h, z, A, B, C, D, E, F, G, H, I, J int32
	var i, K, L, N, e int32
	var O, P int64
	_ = L
	f = 0
	j = m.G0
	d = j - 32
	m.G0 = d
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if k == 10 {
		goto g
	}
	b = l1
h:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if n == 10 {
		goto i
	}
	c = l2
j:
	p = Fn11663(m, l0, b, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		e = f
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 8 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	g = *(*int32)(unsafe.Add(a, uint32(t)+92))
	if g == 0 {
		goto d
	}
	u = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, 12, l0, b, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto c
	}
	e = f
b:
	m.G0 = d + 32
	return e
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = l + 8
	goto h
i:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = o + 8
	goto j
a:
	return 0
c:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if B&254 == 4 {
		goto k
	}
	D = Fn11658(m, b, d+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto l
	}
m:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if F&254 == 4 {
		goto n
	}
	H = Fn11658(m, c, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != -1 {
		goto e
	}
l:
	Fn11659(m, 9227776, b, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = -1
	if l0 == b {
		e = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = i
	goto b
d:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if w != 8 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	h = *(*int32)(unsafe.Add(a, uint32(y)+92))
	if h == 0 {
		goto c
	}
	z = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, 12, l0, b, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		e = f
		goto b
	}
	goto c
e:
	if l0 == b {
		goto o
	}
f:
	L = Fn11663(m, l0, d+16, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = f
	goto b
k:
	O = *(*int64)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = O
	goto m
n:
	P = *(*int64)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(d))) = P
	goto e
o:
	Fn11805(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn11910(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, h, i, j, c, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, d, y, z, A, B, C, D, E, F, G, H, I int32
	var e, J, K, L, N, O int32
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9357320
	g = *(*int32)(unsafe.Add(a, _consts[115]))
	m.T0[g].(func(*base.Module, int32))(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = 25494196
	j = *(*int32)(unsafe.Add(a, _consts[116]))
	c = Fn28022(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	k = *(*int32)(unsafe.Add(a, _consts[117]))
	l = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, 5, 9100960, i, c, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, _consts[117]))
	s = m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, 5, 9111980, 25494196, q, b+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto e
	}
f:
	w = 25494200
	x = *(*int32)(unsafe.Add(a, _consts[118]))
	d = Fn28022(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	y = *(*int32)(unsafe.Add(a, _consts[117]))
	z = m.T0[y].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, 5, 9112908, w, d, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto g
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, _consts[117]))
	F = m.T0[E].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, 5, 9123810, 25494200, D, b+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto i
	}
j:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	J = *(*int32)(unsafe.Add(a, _consts[117]))
	K = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, 5, 9023602, b+8, e, b+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto k
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	o = *(*int32)(unsafe.Add(a, _consts[116]))
	Fn9062(m, 9100960, o, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto d
e:
	u = *(*int32)(unsafe.Add(a, _consts[116]))
	Fn9062(m, 9111980, u, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto f
g:
	B = *(*int32)(unsafe.Add(a, _consts[118]))
	Fn9062(m, 9112908, B, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto h
i:
	H = *(*int32)(unsafe.Add(a, _consts[118]))
	Fn9062(m, 9123810, H, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto j
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9062(m, 9023602, N, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, b, e, g, r, c, s, t, h, f, i, d, j, k, l, u int32
	var v, w, x, y, n, z, A, B, C, D, E, F, o, G, p, H int32
	var I, J, K, L, N, O, P, Q, R int32
	_ = u
	q = m.G0
	b = q - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if e != 0 {
		goto d
	}
e:
	m.G0 = b + 32
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = Fn9500(m, e+16, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	h = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if h != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = 9065029
	u = Fn11852(m, b+20, 0, 8559897, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn28015(m, c, 9108763)
	a = m.M
	if w != 0 {
		goto h
	}
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = y + 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	z = Fn28022(m, n)
	a = m.M
	A = *(*int32)(unsafe.Add(a, _consts[117]))
	B = m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, 5, c, b+28, z, b+24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9064(m, c, D, E, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = G + 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	H = Fn28022(m, p)
	a = m.M
	I = *(*int32)(unsafe.Add(a, _consts[117]))
	J = m.T0[I].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, 5, o, b+28, H, b+24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto j
	}
c:
	Fn9443(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9443(m, Q)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto e
	}
a:
	return 0
f:
	f = 0
k:
	i = f + c
	d = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if d != 45 {
		goto l
	}
	k = 95
m:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(k)
	l = f + 1
	if uint32(l) < uint32(h) {
		f = l
		goto k
	}
	goto g
l:
	if uint32(d-97) < 26 {
		goto n
	}
	j = d
o:
	k = j
	goto m
n:
	j = d & 95
	goto o
h:
	x = Fn28015(m, c, 9091606)
	a = m.M
	if x != 0 {
		goto b
	}
	goto i
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9064(m, o, L, N, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn11945(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, o, p, e, q, i, r, b, j, f, s, t, g, u, v, d int32
	var w, x, k, l, y, z, h, n, A int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(c)+56))
	switch o {
	case 0:
		goto b
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	return 0
f:
	b = *(*int32)(unsafe.Add(a, uint32(c)+48))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = j + l2
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if s&64 != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t != 1 {
		goto d
	}
	g = Fn9496(m, b, 1, f, 24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v & -513
	h = g
e:
	n = h + 16
	if l2 != 0 {
		goto h
	}
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(n+f))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	goto c
b:
	e = Fn9441(m, l2&-8+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 644245094401
	i = e + 16
	if l2 != 0 {
		goto j
	}
k:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+i))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	goto c
g:
	Fn11946(m, c)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	return 0
j:
	base.MemoryCopy(m, i, l1, l2)
	goto k
d:
	d = Fn9441(m, f&-8+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = 644245094401
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = x + 1
	if k != 0 {
		goto l
	}
m:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if y&64 != 0 {
		h = d
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = z - 1
	h = d
	goto e
l:
	l = 16
	base.MemoryCopy(m, d+l, b+l, k)
	goto m
h:
	base.MemoryCopy(m, n+j, l1, l2)
	goto i
}
func Fn12027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, h, i, j, r, d, b, s, t, k, u, l, n, v, e, f int32
	var w, c, g, o, x, p int32
	if l0 < 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[119]))
	if q <= l0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, _consts[120]))
	if h == 0 {
		goto f
	}
	i = h + l0*20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 <= j {
		d = j
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if r != 1 {
		d = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = 8
	d = -1
b:
	b = d
a:
	if b < 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, _consts[121]))
	if s <= b {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[122]))
	k = t + b*12
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if u != 1 {
		goto c
	}
	l = 2147483647
	if uint32(l) <= uint32(l2) {
		goto h
	}
	n = l2
i:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	e = 0
	f = m.Gophper.Sock_send(m, b, l1, n, v<<1&2, e, e)
	a = m.M
	if e <= f {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = 0 - f
	return -1
d:
	b = l0
	goto a
e:
	b = l0
	goto a
f:
	b = l0
	goto a
g:
	return -1
c:
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	g = Fn27784(m, b, c+8, 1, c+4)
	a = m.M
	if g != 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = x
l:
	m.G0 = c + 16
	return p
h:
	n = l
	goto i
j:
	return f
k:
	if g == 76 {
		goto m
	}
	o = g
n:
	*(*int32)(unsafe.Add(a, _consts[47])) = o
	p = -1
	goto l
m:
	o = 8
	goto n
}
func Fn12095(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, n, e, w, x, f, g, b, h, o, p, q, r, y, i int64
	var j, s int64
	var d, t, u, v, z, A, k int32
	_ = z
	c = 1
	d = 9
	l = 0
b:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0+int32(uint32(d-8)>>3)))))
	u = 1
	if int32(uint32(t)>>(uint((d-u)&7)%32))&u != 0 {
		goto c
	}
	n = 0
d:
	e = n | l
	if c == 63 {
		goto e
	}
	if int32(uint32(t)>>(uint(d&7)%32))&1 != 0 {
		goto f
	}
	s = 0
g:
	c = c + 2
	d = d + 2
	l = s | e
	goto b
h:
	return -1
c:
	n = int64(1) << (uint(c) % 64)
	goto d
e:
	v = l1
i:
	z = 25688072
	w = m.Gophper.Sig_take(m)
	a = m.M
	x = *(*int64)(unsafe.Add(a, _consts[123]))
	f = w | x
	*(*int64)(unsafe.Add(a, _consts[123])) = f
	g = e & f
	b = 3
j:
	h = b - 2
	o = int64(1) << (uint(h) % 64)
	if g&o != 0 {
		goto k
	}
	p = int64(2) << (uint(h) % 64)
	if g&p != 0 {
		goto l
	}
	q = int64(4) << (uint(h) % 64)
	if g&q != 0 {
		i = b
		j = q
		goto a
	}
	r = b + 3
	if r != 66 {
		b = r
		goto j
	}
	y = *(*int64)(unsafe.Add(a, _consts[124]))
	if f&(y|e^-1) == 0 {
		goto m
	}
	Fn12086(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = 27
	return -1
o:
	*(*int32)(unsafe.Add(a, _consts[47])) = 6
	goto h
m:
	k = m.Gophper.Sig_wait(m, e, v)
	a = m.M
	if k < 0 {
		goto p
	}
	if k != 0 {
		v = 0
		goto i
	}
	goto o
a:
	*(*int64)(unsafe.Add(a, _consts[123])) = f & (j ^ -1)
	return base.I32_wrap_i64(i)
k:
	i = b - 2
	j = o
	goto a
l:
	i = b - 1
	j = p
	goto a
n:
	return 0
p:
	*(*int32)(unsafe.Add(a, _consts[47])) = 0 - k
	return -1
f:
	s = int64(2) << (uint(c) % 64)
	goto g
}
func Fn12447(m *base.Module, l0 int32) {
	a := m.M
	var p, q, d, r, s, t, u, b, v, e, f, w, g, h, x, c int32
	var i, y, z, A, B, C, j, D, E, F, k, l, G, n, o, H int32
	var I, J int32
	if l0 == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if p == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if r == 0 {
		goto c
	}
	s = Fn12645(m, l0+108, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = s & u
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if f&30 != 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	c = x
f:
	if c == 0 {
		goto d
	}
	i = Fn12689(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	if i != 0 {
		goto d
	}
	Fn12391(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if A != 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+92))
	l = k | 1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	G = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if G != 0 {
		goto j
	}
	o = l
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if H == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o | 2
g:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if I&2 == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J | 4
a:
	return
b:
	return
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = w
	goto f
e:
	c = (0 - f&1) & 9165880
	goto f
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+360)))
	if B&4 != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if C != 0 {
		goto a
	}
	j = Fn12479(m, b, 8709582, 9075822, 8877237)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	if j != 0 {
		goto a
	}
	Fn12391(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	return
j:
	n = k | 9
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	o = n
	goto k
}
func Fn12489(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, p, q, f, l, r, d, g, s, t, u, v, n, w, x int32
	var y, z, b, A, c, B, h, C, D, i, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, o, S, T, U, V, e int32
	_, _, _, _, _ = C, F, K, O, Q
	j = 0
	if l1 == j {
		goto h
	}
	if l2 != 0 {
		d = j
		g = 0
		goto e
	}
	k = 1
	if l0 == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p == 13 {
		f = 4
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if q == 0 {
		goto f
	}
	f = 0
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if l == 0 {
		d = k
		g = f
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = k
	g = f | base.B2i32(r == 2)
e:
	if l1 == 0 {
		goto i
	}
	if d != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 1 < uint32(u-3) {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if v != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if n == 0 {
		goto j
	}
	y = Fn12689(m, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = y
c:
	return e
h:
	return 0
f:
	f = 2
	goto g
i:
	s = Fn12689(m, 9357320)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		e = s
		goto c
	}
a:
	return 0
d:
	b = Fn12199(m, 50)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if b != 0 {
		goto k
	}
l:
	e = 0
	goto c
j:
	w = Fn12689(m, 9357320)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = w
	goto c
k:
	c = l1
m:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch B - 3 {
	case 0, 1:
		goto n
	case 2:
		goto o
	default:
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if o != 0 {
		c = o
		goto m
	}
	S = Fn12201(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn12202(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = S
	goto c
p:
	Fn12202(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto l
o:
	if d == 0 {
		goto q
	}
	K = Fn12212(m, b, 9273732, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = Fn12213(m, b, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn12212(m, b, 9158226, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
n:
	h = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if h == 0 {
		goto b
	}
	if d == 0 {
		goto r
	}
	i = Fn12651(m, h, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if i == 0 {
		goto p
	}
	F = Fn12213(m, b, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[H].(func(*base.Module, int32))(m, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
r:
	C = Fn12213(m, b, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
q:
	Fn12487(m, b, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12858(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, v, b, w, c, x, y, j, k, l, e, n, o, z, d int32
	var p, A, B, q, C, D, E, F, G, f, r, H, s, I, J, K int32
	var t, u, L, g int32
	var N, O int64
	h = 0
	if l0 == h {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != -1 {
		g = i
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[125]))
	b = m.T0[v].(func(*base.Module, int32) int32)(m, 88)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b == 0 {
		g = -1
		goto b
	}
	base.MemoryFill(m, b, int32(0), int32(88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	c = Fn12849(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto e
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if k != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	N = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = O
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	t = Fn12862(m, b)
	a = m.M
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	Fn12853(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t
	g = t
b:
	return g
d:
	return -1
a:
	return 0
e:
	Fn12853(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return -1
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 0 < l {
		goto h
	}
	s = k
i:
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[I].(func(*base.Module, int32))(m, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto g
h:
	e = 0
	n = l
	o = h
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = *(*int32)(unsafe.Add(a, uint32(z+e)))
	if d != 0 {
		goto k
	}
	f = n
l:
	r = o + 1
	if r < f {
		e = e + 4
		n = f
		o = r
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s = H
	goto i
k:
	p = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if p != 0 {
		goto m
	}
n:
	q = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if q != 0 {
		goto o
	}
c:
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[E].(func(*base.Module, int32))(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	f = G
	goto l
m:
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[A].(func(*base.Module, int32))(m, p)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto n
o:
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[C].(func(*base.Module, int32))(m, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var c, g, a, e, d, j, k, l, h, n, o, i, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+28))
	if c <= 127 {
		goto f
	}
	if c <= 511 {
		goto g
	}
	if c == 512 {
		goto h
	}
	if c == 1024 {
		goto i
	}
	if c == 2048 {
		goto j
	}
b:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(l2))) = g
	if l3 != 0 {
		goto k
	}
l:
	if l4 != 0 {
		i = g
		goto c
	}
d:
	f = 1
e:
	return f
c:
	*(*int32)(unsafe.Add(b, uint32(l4))) = i
	goto d
a:
	e = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0+a<<2)+840))
	if d == e {
		f = e
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+36))
	if j != 0 {
		goto m
	}
	h = 1
n:
	if h == 0 {
		f = e
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	if l3 != 0 {
		goto o
	}
p:
	if l4 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0+a<<2)+900))
	i = o
	goto c
j:
	a = 13
	goto a
i:
	a = 12
	goto a
q:
	a = 9
	goto a
h:
	a = 8
	goto a
r:
	a = 6
	goto a
s:
	a = 5
	goto a
t:
	a = 4
	goto a
u:
	a = 3
	goto a
v:
	a = 2
	goto a
w:
	a = 1
	goto a
f:
	switch c {
	case 0:
		goto q
	case 1:
		a = 0
		goto a
	case 2:
		goto w
	default:
		goto b
	case 4:
		goto v
	case 8:
		goto u
	case 16:
		goto t
	case 32:
		goto s
	}
g:
	if c == 128 {
		goto r
	}
	if c != 256 {
		goto b
	}
	a = 7
	goto a
k:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 0
	goto l
m:
	k = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if k == 0 {
		goto x
	}
y:
	h = 1
	goto n
x:
	l = *(*int32)(unsafe.Add(b, uint32(d)+40))
	*(*int32)(unsafe.Add(b, uint32(d)+40)) = l + 1
	goto y
o:
	n = *(*int32)(unsafe.Add(b, uint32(l0+a<<2)+676))
	*(*int32)(unsafe.Add(b, uint32(l3))) = n
	goto p
}
func Fn13921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var v, b, w, x, f, d, y, z, A, B, g, C, h, i, D, E int32
	var j, F, k, G, l, n, o, H, c, p, I, q, r, s, J, K int32
	var t, u, L, N, O, P, Q, e int32
	if l2 == 16384 {
		e = 1
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+2580))
	if v != 0 {
		goto f
	}
	k = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	l = G + 68
	n = int32(uint32(l2^-1)>>7) & 2
	o = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if o != 0 {
		goto g
	}
h:
	s = 0
i:
	if s == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = Fn13940(m, l0, l2, 18, N, O, l3, l4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		e = k
		goto b
	}
c:
	e = 1
b:
	return e
f:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+2100))
	Fn15908(m, w, 8976935, 1831)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+2104)) = uint16(b)
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2100)) = f
	if b == f {
		goto c
	}
	d = Fn15905(m, b, 8976935, 1836)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2100)) = d
	if d == 0 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(b) <= uint32(h) {
		goto l
	}
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1843, 8488086)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = 0
	Fn13998(m, l0, 80, 786691, j, j)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		return 0
	}
a:
	return 0
k:
	z = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2104)) = uint16(z)
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1839, 8488086)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = 0
	Fn13998(m, l0, 80, 524303, g, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
l:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h - b
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + b
	goto c
m:
	base.MemoryCopy(m, d, i, b)
	goto n
g:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	c = H
	p = k
o:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if 18 != I {
		goto d
	}
	if n == 2 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if n == q {
		goto e
	}
	if q != 2 {
		goto d
	}
e:
	s = c
	goto i
d:
	r = p + 1
	if o != r {
		c = c + 36
		p = r
		goto o
	}
	goto h
j:
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1860, 8488086)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	t = 110
	u = 0
	Fn13998(m, l0, t, t, u, u)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return 0
}
func Fn13954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, t, g, d, u, v, b, h, e, f, i, c, j, w, x, k int32
	var y, l, z, A, n, B, o, C, D, E, p, F, q, G, H, r int32
	var I int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if s != 0 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(g) < 2 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	b = u<<8 | v
	if g-2 != b {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	h = 2
	e = d + h
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + b
	if uint32(b) < uint32(h) {
		goto b
	}
	f = e
	i = b
f:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if c != 0 {
		goto g
	}
h:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8979220, 477, 8643232)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	Fn13998(m, l0, 50, 110, k, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
b:
	Fn15026(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15027(m, 8979220, 468, 8643232)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = 0
	Fn13998(m, l0, 50, 110, r, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return 0
c:
	return q
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if t != 0 {
		q = 1
		goto c
	}
	goto e
i:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+916))
	Fn15908(m, z, 8979220, 482)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+916)) = 0
	n = 0
	Fn15908(m, n, 8745505, 487)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+916)) = 0
	o = Fn15922(m, e, b, 8745505, 496)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+916)) = o
	if o != 0 {
		goto j
	}
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8979220, 487, 8643232)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = 0
	Fn13998(m, l0, 80, 786691, p, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = n
	goto c
k:
	l = j - c
	if l != 0 {
		f = c + f + 1
		i = l
		goto f
	}
	goto i
g:
	j = i - 1
	if uint32(c) <= uint32(j) {
		goto k
	}
	goto h
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = b
	return 1
}
func Fn14986(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, e, c, d, n, o, p, q, r, s, g, h, t, u, i int32
	var v, w, f, x, y, z, A, B, j, C, D, E, F, k, G int32
	var H, I, J int64
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	e = m.G0
	c = e + -64
	m.G0 = c
	d = b + 8
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = Fn15829(m, n, 11)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = Fn15854(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = g
	if r != 0 {
		goto c
	}
	h = g
d:
	if h == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w
	H = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = H
	I = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = I
	J = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 9357320
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	y = x & 254
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = Fn15835(m, z, 21, e+-36, e+-32, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = A
f:
	m.G0 = c - -64
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j != 0 {
		goto g
	}
h:
	D = Fn15829(m, l0, 11)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn16304(m, D, 9745, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k != 0 {
		goto i
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	h = o
	goto d
e:
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8983969, 356, 8742156)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 60, 524550, i, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto f
g:
	Fn16304(m, j, 9745, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto h
i:
	Fn16294(m, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, F, e, G, H, o, p, k, q, f, I, r, J, K, L int32
	var N, s, t, u, l, g, O, v, h, P, Q, R, w, x, i, y int32
	var n, z, j, S, A, T, U, V, B, W, C, D, E, X, Y, Z int32
	var d int32
	c = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l0 == c {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	e = F
d:
	if b == 0 {
		d = c
		goto a
	}
	if e == 0 {
		d = c
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = G & -16
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = H - o
	if 0 < p {
		goto e
	}
f:
	if l1 == 0 {
		d = c
		goto a
	}
	if l2 <= 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	u = b + 32
	l = l1
	g = l2
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v = 8192
	if uint32(v) <= uint32(g) {
		goto h
	}
	h = g
i:
	P = Fn15131(m, O, u, b, l, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == 0 {
		goto j
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	i = g - h
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if x < y {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	if 0 < i {
		l = l + h
		g = i
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	X = *(*int32)(unsafe.Add(a, uint32(E)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(E)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Y | Z&15
	d = l2
a:
	return d
c:
	e = 0
	goto d
e:
	k = p
	q = o
m:
	f = Fn14309(m, e, q+(b+32), k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if f <= 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = N + f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	t = k - f
	if 0 < t {
		k = t
		q = s
		goto m
	}
	goto f
b:
	return 0
n:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	J = *(*int32)(unsafe.Add(a, uint32(r)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	L = *(*int32)(unsafe.Add(a, uint32(r)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = K | L&15
	return f
h:
	h = v
	goto i
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = R & -16
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	return w
k:
	n = y
	z = 0
o:
	j = Fn14309(m, e, z+u, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if j <= 0 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = W + j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = n - j
	if 0 < D {
		n = D
		z = C
		goto o
	}
	goto l
p:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	T = *(*int32)(unsafe.Add(a, uint32(A)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	V = *(*int32)(unsafe.Add(a, uint32(A)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = U | V&15
	if l2 == i {
		goto q
	}
	B = l2 - i
r:
	return B
q:
	B = j
	goto r
}
func Fn15281(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, k, l, x, y, z, A, B, f, n, C, g, D, E, o int32
	var F, G, d, H, p, I, q, J, K, r, L, N, O, P, Q, c int32
	var e, R, S, T, U, V, s, W, X, Y, Z, aa, ab, h, ac, ad int32
	var t, ae, i, j, af, u, v, ag int32
	w = m.G0
	b = w - 32
	m.G0 = b
	k = b + 28
	l = b + 8
	if k != 0 {
		goto g
	}
h:
	if l != 0 {
		goto i
	}
j:
	f = b + 16
	n = b + 12
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if g == 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if n == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(n))) = E
b:
	o = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if F != 16 {
		h = o
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = Fn14209(m, b+28, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if d == 0 {
		h = o
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	r = Fn16144(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if r != 920 {
		goto l
	}
	P = Fn15272(m, 0, b+24, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = P
m:
	if c == 0 {
		goto d
	}
	e = Fn14408(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if e != 0 {
		goto n
	}
e:
	Fn15026(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn15027(m, 8987172, 225, 9161992)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	s = 0
	Fn15028(m, 5, 106, s, s)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14404(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
o:
	i = d
	j = c
f:
	Fn15243(m, j)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	u = i
	v = 0
p:
	Fn14154(m, u)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.G0 = b + 32
	return v
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = A
	goto h
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	goto b
c:
	Fn15026(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15027(m, 8987172, 238, 9161992)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	t = 0
	Fn15028(m, 5, 104, t, t)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		i = h
		j = 0
		goto f
	}
a:
	return 0
d:
	h = d
	goto c
l:
	if r != 28 {
		goto d
	}
	N = Fn15270(m, 0, b+24, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
	goto m
q:
	aa = Fn15234(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		u = d
		v = c
		goto p
	}
	i = d
	j = c
	goto f
r:
	Y = Fn15252(m, c, 0, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto q
	}
	goto o
n:
	S = Fn14102(m, d, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto r
	}
	goto e
	goto e
}
func Fn15337(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, x, b, l, n, o, y, z, A, j, p, B, k, C, D, E int32
	var q, F, G, r, H, s, I, c, J, i, K, t, L, e, f, g int32
	var h, N, O, u, P, Q, R, v, S, T, U, V, w int32
	_ = U
	d = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	l = b + 28
	n = b + 8
	if l != 0 {
		goto e
	}
f:
	if n != 0 {
		goto g
	}
h:
	j = b + 16
	p = b + 12
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if k == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if p == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(p))) = D
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch E + 1 {
	case 0, 6:
		goto j
	default:
		e = 0
		f = 105
		g = 61
		h = d
	case 17:
		goto k
	}
b:
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8983772, g, 8866259)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 10, f, u, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn14151(m, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15322(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = d
l:
	m.G0 = b + 32
	return w
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = z
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	goto c
m:
	v = 1
	S = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = S + v
	Fn14151(m, i)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn15670(m, l0, 116, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = v
	goto l
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = Fn14209(m, b+28, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if i == 0 {
		goto n
	}
	t = Fn14102(m, i, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = t
	if t != 0 {
		goto m
	}
	e = c
	f = 108
	g = 71
	h = i
	goto b
j:
	s = Fn15321(m, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if s != 0 {
		c = s
		goto d
	}
	e = 0
	f = 524298
	g = 57
	h = d
	goto b
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	r = Fn15330(m, 0, b+24, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if r != 0 {
		c = r
		goto d
	}
	e = 0
	f = 104
	g = 51
	h = d
	goto b
a:
	return 0
n:
	e = c
	f = 104
	g = 66
	h = d
	goto b
}
func Fn15388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, L, c, f, h, e, N, b, O, P, Q, R, v, w, S, x int32
	var T, U, V, W, n, y, X, Y, Z, aa, ab, ac, z, A, B, ad int32
	var ae, af, C, i, j, ag, ah, ai, aj, ak, al, D, am, E, o, an int32
	var k, F, l, p, q, G, H, ao, ap, r, s, t, I, aq, ar, u int32
	var as, at, J, K, au, g int32
	d = 0
	L = m.G0
	c = L - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	if l0 == d {
		g = d
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		g = d
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if h == 0 {
		g = d
		goto c
	}
	e = Fn15956(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if e == 0 {
		g = d
		goto c
	}
	b = Fn14379(m, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	Fn14384(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn14815(m, h, e, 0, b, c+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+16))
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if w != 0 {
		goto i
	}
	n = 4
j:
	if v != 0 {
		goto k
	}
	A = n
l:
	B = Fn15966(m, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l1, A, B)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	i = B
	j = ae
d:
	Fn15957(m, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn16014(m, i)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15908(m, ai, 8983728, 589)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn15908(m, ak, 8983728, 590)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if b != 0 {
		goto m
	}
e:
	Fn14383(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	g = j
c:
	m.G0 = c + 16
	return g
a:
	return 0
b:
	C = 0
	i = C
	j = C
	goto d
h:
	i = 0
	j = d
	goto d
i:
	S = *(*int32)(unsafe.Add(a, uint32(f)+24))
	x = Fn14893(m, h, w, S, c+12, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = Fn15965(m, e, 8991905, U, x)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto b
	}
	n = 6
	goto j
k:
	y = Fn14861(m, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if y <= 0 {
		goto b
	}
	Y = Fn15963(m, e, v, int32(uint32(y+7)>>3))
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ab = Fn15958(m, e, 8767751, int32(uint32(aa)>>12)&1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		A = n | 129
		goto l
	}
	z = 0
	i = z
	j = z
	goto d
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if D != 0 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	E = am - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	an = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = *(*int32)(unsafe.Add(a, uint32(an+E<<2)))
	if uint32(o) <= uint32(k) {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = o - k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F - l
	p = 1
	q = (F - p) & 15
	if l&p == 0 {
		r = l
		s = q
		goto g
	}
	G = 1
	H = l - G
	if q != 0 {
		r = H
		s = q - G
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	r = H
	s = 15
g:
	if o == k+p {
		goto f
	}
	t = s
	I = r
o:
	if t == 0 {
		goto p
	}
	u = t - 1
q:
	if u != 0 {
		goto r
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	J = 15
s:
	K = I - 2
	if K != 0 {
		t = J
		I = K
		goto o
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D - 1
	goto e
p:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	u = 15
	goto q
r:
	J = u - 1
	goto s
}
func Fn15680(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, y, g, z, c, n, o, A, p, B, q, C, D, E, b, r int32
	var s, h, F, G, i, H, I, d, J, j, t, K, k, L, u, N int32
	var O, v, P, Q, w, R, S, T, U, V, W, X, e, Y, Z, x int32
	var aa, ab, ac, ad, f int32
	_, _, _, _ = H, Y, aa, ac
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l != 0 {
		goto e
	}
	g = 0
f:
	z = m.G0
	c = z - 16
	m.G0 = c
	n = 0
	o = Fn14304(m, l0, 81, n, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = Fn14304(m, l0, 80, 16, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if p <= 0 {
		goto g
	}
	b = l0
	r = 0
h:
	s = 0
	if s < o {
		goto i
	}
	h = s
j:
	F = Fn14304(m, b, 80, 16, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F <= 0 {
		goto k
	}
	d = Fn15214(m, l1, 134, 9019635, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	if d == j {
		k = j
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if t == 0 {
		k = j
		goto d
	}
	K = Fn16528(m, t)
	a = m.M
	k = K
d:
	if k == 0 {
		goto l
	}
	u = Fn15194(m, d, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15206(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if u != -2 {
		e = u
		goto b
	}
m:
	if g != 0 {
		goto n
	}
	w = 0
	R = Fn14316(m, b, w, 128)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		e = w
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = Fn16137(m, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(c))) = 8411363
	W = Fn14335(m, b, 9324485, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = base.B2i32(0 < W)
b:
	Y = Fn14304(m, b, 80, h, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if r == 0 {
		f = e
		goto c
	}
	x = e
o:
	aa = Fn14320(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn14297(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = x
c:
	m.G0 = c + 16
	return f
e:
	y = *(*int32)(unsafe.Add(a, uint32(l)+32))
	g = y
	goto f
a:
	return 0
g:
	q = Fn14296(m, 23331220)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if q == 0 {
		goto p
	}
	D = Fn14319(m, q, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	b = D
	r = 1
	goto h
p:
	f = 0
	goto c
i:
	h = o
	goto j
k:
	i = 0
	H = Fn14304(m, b, 80, h, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if p <= 0 {
		x = i
		goto o
	}
	f = i
	goto c
l:
	Fn15206(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto m
n:
	v = 0
	P = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, l1, v, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = P
	goto b
}
func Fn15714(m *base.Module, l0 int32) {
	a := m.M
	var w, x, b, c, k, l, y, z, A, d, B, e, n, o, C, D int32
	var E, f, F, g, p, q, G, H, I, h, J, i, r, s, K, L int32
	var N, j, O, t, u, v, P, Q int32
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b&49648 != 0 {
		goto h
	}
	if b&2048 != 0 {
		goto i
	}
	if b&12288 != 0 {
		goto j
	}
	if b&1536 != 0 {
		goto k
	}
	if b&6 == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if t == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if v != 0 {
		goto l
	}
a:
	Q = m.G0
	m.G0 = Q + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		d = c
		goto c
	}
	l = 0
	if c == l {
		d = l
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+104))
	m.T0[y].(func(*base.Module, int32))(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = A
c:
	Fn15733(m, d)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
		goto a
	}
b:
	return
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == 0 {
		f = e
		goto d
	}
	o = 0
	if e == o {
		f = o
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+36))
	m.T0[C].(func(*base.Module, int32))(m, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = E
d:
	Fn15491(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto a
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if p == 0 {
		h = g
		goto e
	}
	q = 0
	if g == q {
		h = q
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+40))
	m.T0[G].(func(*base.Module, int32))(m, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = I
e:
	Fn15508(m, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto a
k:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r == 0 {
		j = i
		goto f
	}
	s = 0
	if i == s {
		j = s
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)+40))
	m.T0[K].(func(*base.Module, int32))(m, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = N
f:
	Fn15050(m, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto a
l:
	m.T0[v].(func(*base.Module, int32))(m, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn16055(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, w, x, y, n, z, A, o, B, d, p, e, h, i, C, q int32
	var r, D, f, s, E, F, G, t, j, H, b, I, J, K, L, u int32
	var N, O, P, Q, R, S, T, k, v, U, V, c, g int32
	l = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if base.B2i32(x == 1) == 0 {
		g = l
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	n = 1
	if y&n == 0 {
		g = n
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if base.B2i32(A == 1) == 0 {
		g = 0
		goto c
	}
	o = 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if B&o == 0 {
		c = o
		goto a
	}
	d = 0
	p = *(*int32)(unsafe.Add(a, _consts[130]))
	if p == d {
		c = d
		goto a
	}
	e = 23473312
	h = p
	i = l
e:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if C&1 != 0 {
		goto f
	}
	k = i
g:
	v = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if v != 0 {
		e = e + 20
		h = v
		i = k
		goto e
	}
	if k <= 0 {
		goto h
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	V = U & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(V)
	c = 1
a:
	g = c
c:
	return g
f:
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == q {
		j = q
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = D
	s = r
i:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = Fn28015(m, E, h)
	a = m.M
	if F == 0 {
		goto j
	}
	t = s - 1
	if t != 0 {
		f = f + 20
		s = t
		goto i
	}
	j = 0
d:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b = Fn16049(m, h, H, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if b == 0 {
		c = d
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	K = Fn15023(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	u = 0
	N = Fn16053(m, b, u, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = Fn16524(m, Q, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R == 0 {
		goto l
	}
	k = i + 1
	goto g
j:
	G = *(*int32)(unsafe.Add(a, uint32(f+12)))
	j = G
	goto d
b:
	return 0
k:
	Fn16042(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	c = d
	goto a
l:
	Fn16042(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	c = d
	goto a
h:
	c = 0
	goto a
}
func Fn17570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, c, i, j, k, l, n, d, o, p, e, q, r, s, t int32
	var f, u, v, w, x, b, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = 4
	i = 252645135
	j = (g ^ int32(uint32(h)>>(uint(c)%32))) & i
	k = j<<(uint(c)%32) ^ h
	l = 65535
	n = g ^ j
	d = 16
	o = k&l ^ int32(uint32(n)>>(uint(d)%32))
	p = o ^ k
	e = 2
	q = o<<(uint(d)%32) ^ n
	r = 858993459
	s = (int32(uint32(p)>>(uint(e)%32)) ^ q) & r
	t = s ^ q
	f = 8
	u = s<<(uint(e)%32) ^ p
	v = 16711935
	w = (int32(uint32(t)>>(uint(f)%32)) ^ u) & v
	x = w ^ u
	b = 1
	y = w<<(uint(f)%32) ^ t
	z = 1431655765
	A = (int32(uint32(x)>>(uint(b)%32)) ^ y) & z
	*(*int32)(unsafe.Add(a, uint32(l0))) = A ^ y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A<<(uint(b)%32) ^ x
	Fn17569(m, l0, l1, b)
	a = m.M
	Fn17569(m, l0, l2, 0)
	a = m.M
	Fn17569(m, l0, l3, b)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = (B ^ int32(uint32(C)>>(uint(b)%32))) & z
	E = D ^ B
	F = D<<(uint(b)%32) ^ C
	G = (int32(uint32(E)>>(uint(f)%32)) ^ F) & v
	H = G ^ F
	I = G<<(uint(f)%32) ^ E
	J = (int32(uint32(H)>>(uint(e)%32)) ^ I) & r
	K = J<<(uint(e)%32) ^ H
	L = I ^ J
	N = K&l ^ int32(uint32(L)>>(uint(d)%32))
	O = N ^ K
	P = N<<(uint(d)%32) ^ L
	Q = (int32(uint32(O)>>(uint(c)%32)) ^ P) & i
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q ^ P
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q<<(uint(c)%32) ^ O
	return
}
func Fn17571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, i, c, j, k, l, n, o, d, p, q, e, r, s, t int32
	var u, f, v, w, x, y, b, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R int32
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = 4
	j = 252645135
	k = (h ^ int32(uint32(i)>>(uint(c)%32))) & j
	l = k<<(uint(c)%32) ^ i
	n = 65535
	o = h ^ k
	d = 16
	p = l&n ^ int32(uint32(o)>>(uint(d)%32))
	q = p ^ l
	e = 2
	r = p<<(uint(d)%32) ^ o
	s = 858993459
	t = (int32(uint32(q)>>(uint(e)%32)) ^ r) & s
	u = t ^ r
	f = 8
	v = t<<(uint(e)%32) ^ q
	w = 16711935
	x = (int32(uint32(u)>>(uint(f)%32)) ^ v) & w
	y = x ^ v
	b = 1
	z = x<<(uint(f)%32) ^ u
	A = 1431655765
	B = (int32(uint32(y)>>(uint(b)%32)) ^ z) & A
	*(*int32)(unsafe.Add(a, uint32(l0))) = B ^ z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B<<(uint(b)%32) ^ y
	Fn17569(m, l0, l3, g)
	a = m.M
	Fn17569(m, l0, l2, b)
	a = m.M
	Fn17569(m, l0, l1, g)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = (C ^ int32(uint32(D)>>(uint(b)%32))) & A
	F = E ^ C
	G = E<<(uint(b)%32) ^ D
	H = (int32(uint32(F)>>(uint(f)%32)) ^ G) & w
	I = H ^ G
	J = H<<(uint(f)%32) ^ F
	K = (int32(uint32(I)>>(uint(e)%32)) ^ J) & s
	L = K<<(uint(e)%32) ^ I
	N = K ^ J
	O = L&n ^ int32(uint32(N)>>(uint(d)%32))
	P = O ^ L
	Q = O<<(uint(d)%32) ^ N
	R = (int32(uint32(P)>>(uint(c)%32)) ^ Q) & j
	*(*int32)(unsafe.Add(a, uint32(l0))) = R ^ Q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = R<<(uint(c)%32) ^ P
	return
}
func Fn17662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, d, b, h, e int32
	var c, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int64
	var y int64
	f = Fn17655(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if f != 0 {
		d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+232)))
		b = l0 + 232
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+4)) = c
		*(*int32)(unsafe.Add(a, uint32(b))) = 16842816
		*(*int64)(unsafe.Add(a, uint32(b)+12)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+20)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+28)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+36)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+44)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+52)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
		if d != 0 {
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(d)
		} else {
		}
		base.MemoryFill(m, l0 - -64, int32(0), int32(168))
		i = *(*int64)(unsafe.Add(a, _consts[131]))
		*(*int64)(unsafe.Add(a, uint32(l0)+56)) = i
		j = *(*int64)(unsafe.Add(a, _consts[132]))
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = j
		k = *(*int64)(unsafe.Add(a, _consts[133]))
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = k
		l = *(*int64)(unsafe.Add(a, _consts[134]))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = l
		n = *(*int64)(unsafe.Add(a, _consts[135]))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = n
		o = *(*int64)(unsafe.Add(a, _consts[136]))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = o
		p = *(*int64)(unsafe.Add(a, _consts[137]))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
		q = *(*int64)(unsafe.Add(a, _consts[138]))
		*(*int64)(unsafe.Add(a, uint32(l0))) = q
		h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		*(*int32)(unsafe.Add(a, uint32(l0)+228)) = h
		r = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = r ^ 7640891576956012808
		s = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s ^ -4942790177534073029
		t = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = t ^ 4354685564936845355
		u = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = u ^ -6534734903238641935
		v = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = v ^ 5840696475078001361
		w = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = w ^ -7276294671716946913
		x = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = x ^ 2270897969802886507
		y = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(l0)+56)) = y ^ 6620516959819538809
		e = 1
	} else {
		e = 0
	}
	return e
}
func Fn17806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E int32
	if l1 == 0 {
		goto d
	}
	if l2 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 120 <= uint32(b) {
		goto b
	}
	return 0
c:
	return 1
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 120
	goto c
d:
	if l2 != 0 {
		goto a
	}
	return 0
b:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 3564095757214632019
	c = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l1)+76)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l1)+100)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l1)+108)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(l1)+112)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l1)+116)) = E
	if l2 == 0 {
		goto c
	}
	goto a
	goto a
}
func Fn17847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, f, k, c, d, l, g, n, o, p, q, r, s, t, u, v int32
	var w, x, y, h, z, A, B, C, D, E, e, F, G, H, I, J int32
	var K, L, P, N, b, i, O int32
	var Q int64
	if uint32(l3) <= uint32(l2) {
		j = int32(uint32(l3) >> 3)
		f = l1
		k = l2
		for {
			if j != 0 {
				c = f
				d = l0
				l = j
				for {
					Q = *(*int64)(unsafe.Add(a, uint32(d)))
					g = 4
					n = *(*int32)(unsafe.Add(a, uint32(c+g)))
					o = -1431655766
					p = 3
					q = -858993460
					r = 5
					s = -252645136
					t = n & o * p & q * r & s
					u = 17
					v = *(*int32)(unsafe.Add(a, uint32(c)))
					w = 16
					x = 1431655765
					y = n & x
					h = 1
					z = 858993459
					A = (int32(uint32(y)>>(uint(h)%32)) | y) & z
					B = 2
					C = 252645135
					D = (int32(uint32(A)>>(uint(B)%32)) | A) & C
					E = (int32(uint32(D)>>(uint(g)%32)) | D) & 16711935
					e = 8
					F = v & x
					G = (int32(uint32(F)>>(uint(h)%32)) | F) & z
					H = (int32(uint32(G)>>(uint(B)%32)) | G) & C
					I = int32(uint32(H)>>(uint(g)%32)) | H
					*(*int64)(unsafe.Add(a, uint32(d))) = Q ^ (base.I64_extend_i32_u(t*u&-16777216|int32(uint32(v&o*p&q*r&s*u&-16711936*257)>>(uint(w)%32))|t*4352&16711680)<<32 | base.I64_extend_i32_u((int32(uint32(E)>>(uint(e)%32))|E)<<(uint(w)%32)|(I&255|int32(uint32(I)>>(uint(e)%32))&65280)))
					J = c + e
					K = l - h
					if K != 0 {
						c = J
						d = d + e
						l = K
						continue
					}
					break
					break
				}
				L = J
			} else {
				L = f
			}
			P = m.G0
			N = 208
			b = P - N
			m.G0 = b
			Fn17849(m, b, l0, 0)
			a = m.M
			Fn17849(m, l0, b, 1)
			a = m.M
			Fn17849(m, b, l0, 2)
			a = m.M
			Fn17849(m, l0, b, 3)
			a = m.M
			Fn17849(m, b, l0, 4)
			a = m.M
			Fn17849(m, l0, b, 5)
			a = m.M
			Fn17849(m, b, l0, 6)
			a = m.M
			Fn17849(m, l0, b, 7)
			a = m.M
			Fn17849(m, b, l0, 8)
			a = m.M
			Fn17849(m, l0, b, 9)
			a = m.M
			Fn17849(m, b, l0, 10)
			a = m.M
			Fn17849(m, l0, b, 11)
			a = m.M
			Fn17849(m, b, l0, 12)
			a = m.M
			Fn17849(m, l0, b, 13)
			a = m.M
			Fn17849(m, b, l0, 14)
			a = m.M
			Fn17849(m, l0, b, 15)
			a = m.M
			Fn17849(m, b, l0, 16)
			a = m.M
			Fn17849(m, l0, b, 17)
			a = m.M
			Fn17849(m, b, l0, 18)
			a = m.M
			Fn17849(m, l0, b, 19)
			a = m.M
			Fn17849(m, b, l0, 20)
			a = m.M
			Fn17849(m, l0, b, 21)
			a = m.M
			Fn17849(m, b, l0, 22)
			a = m.M
			Fn17849(m, l0, b, 23)
			a = m.M
			m.G0 = b + N
			i = k - l3
			if uint32(l3) <= uint32(i) {
				f = L
				k = i
				continue
			}
			break
			break
		}
		O = i
	} else {
		O = l2
	}
	return O
}
func Fn18181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var k, c, l, n, e, o, p, q, r, s, f, t, u, d, v, w int32
	var x, h, i, y, z, A, j, B, C, D, E, F, G, H, I, J int32
	var K, L, N, g, O, b int32
	_, _, _ = w, C, J
	k = m.G0
	c = k - 16
	m.G0 = c
	if l3 != 0 {
		goto c
	}
	if l4&1 != 0 {
		goto d
	}
	if l4&132 != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1511, 8860641)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 57, 524550, g, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	b = g
b:
	m.G0 = c + 16
	return b
c:
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1511, 8860641)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 57, 524550, e, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = e
		goto b
	}
a:
	return 0
d:
	p = Fn18164(m, l0, l1, l2, 408, 9012181, 0, 11832, l5, l6, 11840, 11841)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = p
	goto b
e:
	if l2 == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn17133(m, u, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	i = Fn14800(m, l2, c+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i <= 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = Fn14309(m, d, E, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15908(m, H, 8974017, 396)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn14297(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = base.B2i32(0 < F)
	goto b
f:
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 786690, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = f
	goto b
g:
	w = Fn14297(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = 0
	goto b
h:
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8974017, 391, 8635351)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 524345, j, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn14297(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = h
	goto b
}
func Fn18186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var k, c, l, n, e, o, p, q, r, s, f, t, u, d, v, w int32
	var x, h, i, y, z, A, j, B, C, D, E, F, G, H, I, J int32
	var K, L, N, g, O, b int32
	_, _, _ = w, C, J
	k = m.G0
	c = k - 16
	m.G0 = c
	if l3 != 0 {
		goto c
	}
	if l4&1 != 0 {
		goto d
	}
	if l4&132 != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1513, 8860679)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 57, 524550, g, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	b = g
b:
	m.G0 = c + 16
	return b
c:
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1513, 8860679)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 57, 524550, e, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = e
		goto b
	}
a:
	return 0
d:
	p = Fn18164(m, l0, l1, l2, 408, 9012415, 0, 11832, l5, l6, 11840, 11841)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = p
	goto b
e:
	if l2 == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn17133(m, u, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	i = Fn14800(m, l2, c+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i <= 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = Fn14309(m, d, E, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15908(m, H, 8974017, 396)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn14297(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = base.B2i32(0 < F)
	goto b
f:
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 786690, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = f
	goto b
g:
	w = Fn14297(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = 0
	goto b
h:
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8974017, 391, 8635351)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 524345, j, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn14297(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = h
	goto b
}
func Fn18419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var k, c, l, n, e, o, p, q, r, s, f, t, u, d, v, w int32
	var x, h, i, y, z, A, j, B, C, D, E, F, G, H, I, J int32
	var K, L, N, g, O, b int32
	_, _, _ = w, C, J
	k = m.G0
	c = k - 16
	m.G0 = c
	if l3 != 0 {
		goto c
	}
	if l4&1 != 0 {
		goto d
	}
	if l4&132 != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1739, 8860760)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 57, 524550, g, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	b = g
b:
	m.G0 = c + 16
	return b
c:
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1739, 8860760)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 57, 524550, e, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = e
		goto b
	}
a:
	return 0
d:
	p = Fn18164(m, l0, l1, l2, 408, 9012181, 0, 11832, l5, l6, 11840, 11841)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = p
	goto b
e:
	if l2 == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn17133(m, u, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	i = Fn14800(m, l2, c+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i <= 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = Fn14309(m, d, E, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15908(m, H, 8974017, 396)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn14297(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = base.B2i32(0 < F)
	goto b
f:
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 786690, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = f
	goto b
g:
	w = Fn14297(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = 0
	goto b
h:
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8974017, 391, 8635351)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 524345, j, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn14297(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = h
	goto b
}
func Fn18429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var k, c, l, n, e, o, p, q, r, s, f, t, u, d, v, w int32
	var x, h, i, y, z, A, j, B, C, D, E, F, G, H, I, J int32
	var K, L, N, g, O, b int32
	_, _, _ = w, C, J
	k = m.G0
	c = k - 16
	m.G0 = c
	if l3 != 0 {
		goto c
	}
	if l4&1 != 0 {
		goto d
	}
	if l4&132 != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1759, 8860847)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 57, 524550, g, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	b = g
b:
	m.G0 = c + 16
	return b
c:
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1759, 8860847)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 57, 524550, e, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = e
		goto b
	}
a:
	return 0
d:
	p = Fn18164(m, l0, l1, l2, 408, 9012181, 0, 11832, l5, l6, 11840, 11841)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = p
	goto b
e:
	if l2 == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn17133(m, u, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	i = Fn14800(m, l2, c+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i <= 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = Fn14309(m, d, E, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15908(m, H, 8974017, 396)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn14297(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = base.B2i32(0 < F)
	goto b
f:
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 786690, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = f
	goto b
g:
	w = Fn14297(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = 0
	goto b
h:
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8974017, 391, 8635351)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 524345, j, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn14297(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = h
	goto b
}
func Fn18969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, v, b, o, p, d, h, j, q, e, w, x, y, c, r, f int32
	var z, A, k, B, s, l, t, n, C, D, E, i int32
	var F, G, H, I, u, J, K int64
	g = 0
	v = m.G0
	b = v - 112
	m.G0 = b
	if l1&3 == g {
		i = g
		goto a
	}
	if l0 == 0 {
		i = g
		goto a
	}
	if l1&1 == 0 {
		c = g
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if o == 0 {
		goto d
	}
	p = 32
	d = b + p
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8934631
	h = b + 52
	j = 1
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if q == 0 {
		c = j
		goto b
	}
	e = b + 12
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(e))) = 8426841
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = y
	F = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(h))) = G
	c = j + 1
b:
	if l1&2 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r == 0 {
		goto c
	}
	f = b + 12
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(f))) = 8991905
	k = b + 32 + c*20
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = B
	H = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(k))) = I
	s = c + 1
f:
	l = b + 12
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 0
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l))) = u
	t = b + 32
	n = t + s*20
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = C
	J = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(n))) = K
	D = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, t, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto g
	}
	i = D
a:
	m.G0 = b + 112
	return i
d:
	h = b + 32
	j = 0
	goto e
c:
	if c != 0 {
		s = c
		goto f
	}
	i = 0
	goto a
g:
	return 0
}
func Fn19382(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, d, f, r, g, c, s, t, u, h, v, e, w int32
	var x, y, z, i, j, A, k, B, l, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S int32
	var n int64
	o = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if o != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if p != 0 {
		goto c
	}
	b = Fn15922(m, l0, 364, 8984915, 664)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = n
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto d
	}
	g = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if c != 0 {
		goto f
	}
	h = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = h
	v = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if v != 0 {
		goto h
	}
i:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 0 {
		goto j
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if k == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	l = Fn15922(m, k, B, 8984915, 689)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l
	if l == 0 {
		goto b
	}
	return b
c:
	return 0
a:
	return 0
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+336))
	Fn15083(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn15079(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15908(m, H, 8984915, 647)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+344))
	Fn15908(m, J, 8984915, 648)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn14824(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+352))
	Fn14404(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+356))
	Fn14404(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15908(m, b, 8984915, 652)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
d:
	f = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f + 1
	if base.B2i32(0 < f) == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = r
	goto e
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if s == 0 {
		goto m
	}
n:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	h = u
	goto g
m:
	t = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = t + 1
	goto n
h:
	e = Fn15082(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = e
	if e == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	y = Fn15097(m, e, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	goto i
j:
	j = Fn15919(m, i, 8984915, 686)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if j == 0 {
		goto b
	}
	goto k
l:
	return b
}
func Fn19612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, B, b, C, D, E, r, F, G, H, I, f, h, J, i, K int32
	var s, t, L, u, v, N, w, O, P, j, Q, R, S, x, T, U int32
	var V, W, X, Y, Z, g, aa, ab, ac, k, ad, d, l, y, z, A int32
	var n, ae, af, ag, ah, o, p, ai, q, aj, ak, e int32
	c = 0
	B = m.G0
	b = B - 32
	m.G0 = b
	if l0 == c {
		e = c
		goto b
	}
	if l1 == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	f = H
	h = I
h:
	J = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	i = Fn15868(m, J)
	a = m.M
	K = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	s = Fn15868(m, K)
	a = m.M
	if i != s {
		u = s
		goto i
	}
	t = 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if L != 0 {
		f = f + t
		h = h + t
		goto h
	}
	u = i
i:
	if i-u != 0 {
		e = c
		goto b
	}
	v = Fn17961(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	if v == 0 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+580)) = 0
	w = l0 + 324
	O = Fn15942(m, b+4, w, 256)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto e
	}
	j = b + 4
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+144))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	x = S - 1460
	if 11 < uint32(x) {
		g = c
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[139])))
	U = Fn18739(m, j)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		g = c
		goto d
	}
	W = Fn18734(m, j, -1, T, 11)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		g = c
		goto d
	}
	Y = Fn18740(m, j)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	g = base.B2i32(Y != 0)
d:
	if g == 0 {
		goto e
	}
	aa = Fn15947(m, b+4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto k
	}
e:
	Fn15955(m, b+4)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	aj = Fn19616(m, l0, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	e = aj
b:
	m.G0 = b + 32
	return e
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C != 0 {
		goto j
	}
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8985012, 177, 8474472)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 57, 114, r, r)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		e = c
		goto b
	}
a:
	return 0
k:
	k = l0 + 580
	if k == 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b+4)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
l:
	d = b + 4
	l = 0
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y == l {
		goto m
	}
	n = y
n:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if ae&1 != 0 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = n + ah
f:
	p = o
p:
	Fn15955(m, b+4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if p == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if q == 0 {
		goto c
	}
	if q == 0 {
		goto c
	}
	base.MemoryCopy(m, w, p, q)
	goto c
m:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z == 0 {
		o = l
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if A == 0 {
		o = l
		goto f
	}
	n = A
	goto n
o:
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = n + af - ag
	goto p
}
func Fn19897(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, b, g, r, s, c, t, u, v, w, x, y, z, A, B int32
	var C, D, E, F, G, h, i, j, H, I, f, d, e, k, J, K int32
	var L, N, O, l, n, o, P int32
	var Q, R int64
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto d
	}
	b = l0 + 56
	if l2 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	s = r | 64
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(s)
	c = l0 + 72
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.T0[g].(func(*base.Module, int32, int32, int32))(m, b, c, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q + 1
	if uint32(l2) <= 65279 {
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	y = x ^ -1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	A = z ^ 254
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	C = B ^ int32(uint32(l2)>>24)
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	E = D ^ int32(uint32(l2)>>16)
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	G = F ^ int32(uint32(l2)>>8)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(G)
	h = 21
	i = 6
f:
	j = b + h
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	I = H ^ l2
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(I)
	f = l1
	d = l2 - 1
	e = i
g:
	k = c + e
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	L = J ^ K
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(L)
	if 14 < uint32(e) {
		goto c
	}
	if d == 0 {
		goto c
	}
	n = e + 1
h:
	o = 1
	f = f + o
	d = d - o
	e = n
	goto g
d:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	P = m.G0
	m.G0 = P + 32
	return 1
a:
	goto i
b:
	return 0
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	w = v ^ int32(uint32(l2)>>8)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(w)
	h = 17
	i = 2
	goto f
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.T0[g].(func(*base.Module, int32, int32, int32))(m, c, c, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R + 1
	l = 0
	if d == l {
		goto a
	}
	n = l
	goto h
}
func Fn20113(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, n, o, p, e, F, q, r, c, G, s, t, u, v, H, I int32
	var f, g, h, w, J, K, x, y, z, A, d, B, L, N, i, j int32
	var k, C, O, P, D, E, l int32
	b = 0
	if l1 == b {
		c = b
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if n == 0 {
		c = b
		goto b
	}
	o = n
	p = b
	e = l1 + 1
e:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o&255)+uint32(_consts[140]))))
	q = F + p
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if r != 0 {
		o = r
		p = q
		e = e + 1
		goto e
	}
	c = q
b:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+34)))
	s = c & 255
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c&15)+64)))
	v = t + u*12
	H = int32(*(*uint8)(unsafe.Add(a, uint32(v)+7)))
	if s != H {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	f = I
	g = l1
f:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if h == w {
		goto g
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[140]))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[140]))))
	if J != K {
		goto c
	}
h:
	x = 1
	f = f + x
	g = g + x
	goto f
a:
	return l
c:
	y = 1
	z = base.I32_extend16_s(G)
	if z <= y {
		goto i
	}
	A = z
j:
	d = 0
k:
	B = t + d*12
	L = int32(*(*uint8)(unsafe.Add(a, uint32(B)+7)))
	if L != s {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	i = N
	j = l1
l:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if k == C {
		goto m
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[140]))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[140]))))
	if O != P {
		goto d
	}
n:
	D = 1
	i = i + D
	j = j + D
	goto l
g:
	if h != 0 {
		goto h
	}
	l = u
	goto a
i:
	A = y
	goto j
o:
	l = -1
	goto a
d:
	E = d + 1
	if E != A {
		d = E
		goto k
	}
	goto o
m:
	if k != 0 {
		goto n
	}
	l = d
	goto a
}
func Fn20259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, l, E, F, n, e, G, ar, H, o, I, J, g, p, as, at int32
	var K, L, N, O, au, av, h, i, q, j, P, r, s, Q, R, f int32
	var t, u, S, T, k, U, v, aw, w, ax, V, W, b, X, x, ay int32
	var az, Y, Z, aA, aB, aa, ab, aC, aD, ac, ad, aE, aF, ae, af, aG int32
	var aH, ag, ah, aI, aJ, ai, aj, aK, aL, ak, al, aM, aN, y, am, an int32
	var z, A, aO, B, ao, aP, C, ap, D, aq, c int32
	var aQ, aR int64
	d = 0
	aQ = *(*int64)(unsafe.Add(a, uint32(l0)+84))
	aR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aQ != aR {
		c = d
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l4)))
		E = 8
		F = int32(uint32((l^base.I32_rotr(l, int32(16)))&-16711936)>>(uint(E)%32)) ^ base.I32_rotr(l, E)
		if F == 0 {
			c = d
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
			if n == 0 {
				c = d
			} else {
				e = l0 + 76
				G = *(*int32)(unsafe.Add(a, uint32(l0)+80))
				ar = *(*int32)(unsafe.Add(a, uint32(l0)+76))
				H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
				if H != 0 {
					o = *(*int32)(unsafe.Add(a, uint32(l4)))
					I = 16
					J = -16711936
					g = 8
					p = *(*int32)(unsafe.Add(a, uint32(l4)+4))
					K = int32(uint32((o^base.I32_rotr(o, I))&J)>>(uint(g)%32)) ^ base.I32_rotr(o, g)
					L = int32(uint32((p^base.I32_rotr(p, I))&J)>>(uint(g)%32)) ^ base.I32_rotr(p, g)
				} else {
					as = *(*int32)(unsafe.Add(a, uint32(l4)))
					at = *(*int32)(unsafe.Add(a, uint32(l4)+4))
					K = as
					L = at
				}
				N = K + (G + ar)
				*(*int32)(unsafe.Add(a, uint32(l0)+76)) = N
				*(*int32)(unsafe.Add(a, uint32(l0)+80)) = L + G + N
				O = 0
				if e == O {
					h = O
					i = 0
				} else {
					au = *(*int32)(unsafe.Add(a, uint32(e)+4))
					av = *(*int32)(unsafe.Add(a, uint32(e)))
					h = au
					i = av
				}
				q = l3 + n
				if base.B2i32(H == 0) == 0 {
					j = l3
					P = i
					r = h
					for {
						s = *(*int32)(unsafe.Add(a, uint32(j+4)))
						Q = 16
						R = -16711936
						f = 8
						t = *(*int32)(unsafe.Add(a, uint32(j)))
						u = P + r + (int32(uint32((t^base.I32_rotr(t, Q))&R)>>(uint(f)%32)) ^ base.I32_rotr(t, f))
						S = int32(uint32((s^base.I32_rotr(s, Q))&R)>>(uint(f)%32)) ^ base.I32_rotr(s, f) + r + u
						T = j + f
						if uint32(T) < uint32(q) {
							j = T
							P = u
							r = S
							continue
						}
						break
						break
					}
					z = u
					A = S
				} else {
					if n&63 != 0 {
						k = l3
						U = i
						v = h
						for {
							aw = *(*int32)(unsafe.Add(a, uint32(k)))
							w = aw + (U + v)
							ax = *(*int32)(unsafe.Add(a, uint32(k+4)))
							V = w + (ax + v)
							W = k + 8
							if uint32(W) < uint32(q) {
								k = W
								U = w
								v = V
								continue
							}
							break
							break
						}
						z = w
						A = V
					} else {
						b = l3
						X = i
						x = h
						for {
							ay = *(*int32)(unsafe.Add(a, uint32(b+4)))
							az = *(*int32)(unsafe.Add(a, uint32(b)))
							Y = az + (X + x)
							Z = ay + x + Y
							aA = *(*int32)(unsafe.Add(a, uint32(b+12)))
							aB = *(*int32)(unsafe.Add(a, uint32(b+8)))
							aa = Y + aB + Z
							ab = Z + aA + aa
							aC = *(*int32)(unsafe.Add(a, uint32(b+20)))
							aD = *(*int32)(unsafe.Add(a, uint32(b+16)))
							ac = aa + aD + ab
							ad = ab + aC + ac
							aE = *(*int32)(unsafe.Add(a, uint32(b+28)))
							aF = *(*int32)(unsafe.Add(a, uint32(b+24)))
							ae = ac + aF + ad
							af = ad + aE + ae
							aG = *(*int32)(unsafe.Add(a, uint32(b+36)))
							aH = *(*int32)(unsafe.Add(a, uint32(b+32)))
							ag = ae + aH + af
							ah = af + aG + ag
							aI = *(*int32)(unsafe.Add(a, uint32(b+44)))
							aJ = *(*int32)(unsafe.Add(a, uint32(b+40)))
							ai = ag + aJ + ah
							aj = ah + aI + ai
							aK = *(*int32)(unsafe.Add(a, uint32(b+52)))
							aL = *(*int32)(unsafe.Add(a, uint32(b+48)))
							ak = ai + aL + aj
							al = aj + aK + ak
							aM = *(*int32)(unsafe.Add(a, uint32(b+60)))
							aN = *(*int32)(unsafe.Add(a, uint32(b+56)))
							y = ak + aN + al
							am = al + aM + y
							an = b - -64
							if uint32(an) < uint32(q) {
								b = an
								X = y
								x = am
								continue
							}
							break
							break
						}
						z = y
						A = am
					}
				}
				*(*int32)(unsafe.Add(a, uint32(e)+4)) = A
				*(*int32)(unsafe.Add(a, uint32(e))) = z
				aO = *(*int32)(unsafe.Add(a, uint32(l0)+76))
				B = *(*int32)(unsafe.Add(a, uint32(l4)+16))
				ao = 8
				if aO != int32(uint32((B^base.I32_rotr(B, int32(16)))&-16711936)>>(uint(ao)%32))^base.I32_rotr(B, ao) {
					c = d
				} else {
					aP = *(*int32)(unsafe.Add(a, uint32(l0)+80))
					C = *(*int32)(unsafe.Add(a, uint32(l4)+20))
					ap = 8
					if aP != int32(uint32((C^base.I32_rotr(C, int32(16)))&-16711936)>>(uint(ap)%32))^base.I32_rotr(C, ap) {
						c = d
					} else {
						*(*int32)(unsafe.Add(a, uint32(l1))) = F
						D = *(*int32)(unsafe.Add(a, uint32(l4)+4))
						aq = 8
						*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32((D^base.I32_rotr(D, int32(16)))&-16711936)>>(uint(aq)%32)) ^ base.I32_rotr(D, aq)
						c = 1
					}
				}
			}
		}
	}
	return c
}
func Fn20398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var z, e, A, f, b, d, l, n, o, g, h, p, B, C, q, i int32
	var r, s, D, t, j, k, E, u, F, G, H, v, I, J, K, L int32
	var N, w, c, O, P, Q, R, x, y int32
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	e = l4 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	f = l2 + A
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	if b == d {
		goto c
	}
	t = b - d
	if base.B2i32(7 < uint32(d))&base.B2i32(8 <= uint32(b)) != 0 {
		c = t
		goto a
	}
	if 7 < uint32(b) {
		goto d
	}
	j = t
e:
	if 7 < uint32(d) {
		goto f
	}
	k = j
g:
	if k <= 0 {
		goto h
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if E < 0 {
		goto i
	}
	u = k
j:
	c = u
a:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = *(*int32)(unsafe.Add(a, uint32(O)+28))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+16))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if R != 0 {
		goto k
	}
	x = c
l:
	y = x
m:
	return y
h:
	N = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if N < 0 {
		goto n
	}
	w = j
o:
	c = w
	goto a
b:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(F)+28))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G)+6)))
	if uint32(H) < 2 {
		y = 0
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I == 0 {
		goto p
	}
q:
	K = Fn20332(m, l3, l2, v, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto r
	}
	return K
c:
	if uint32((b-7)&255) < 250 {
		goto b
	}
	l = 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))))
	if uint32(n) <= uint32(l) {
		goto s
	}
	o = n
t:
	g = f
	h = e
	p = o
u:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	q = B - C
	if q == 0 {
		goto v
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if 0 <= base.I32_extend8_s(s^D) {
		c = q
		goto a
	}
	c = s>>7 | 1
	goto a
s:
	o = l
	goto t
v:
	i = 1
	r = p - i
	if r != 0 {
		g = g + i
		h = h + i
		p = r
		goto u
	}
	goto b
d:
	j = -1
	goto e
f:
	k = 1
	goto g
i:
	u = -1
	goto j
p:
	Fn20346(m, l5, l4, v)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 1
		goto q
	}
r:
	return 0
n:
	w = 1
	goto o
k:
	x = 0 - c
	goto l
}
func Fn20673(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, h, k, l, c, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, f, E, e, i, g, j int32
	_, _ = y, A
	d = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+146)))
	if h == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	Fn19926(m, k, h*5)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if c == 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(n) <= uint32(c) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(o) <= uint32(c) {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(c) < uint32(q) {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c
a:
	*(*uint16)(unsafe.Add(a, uint32(l0)+144)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+146)) = uint16(d)
	f = Fn19943(m, b, base.I64_extend_i32_u(d*200))
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = f
	if d <= 0 {
		goto e
	}
	if f == 0 {
		goto e
	}
	e = f + 24
	i = d*5 + 1
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, uint32(e-4))) = b
	g = 1
	*(*uint16)(unsafe.Add(a, uint32(e-8))) = uint16(g)
	j = i - g
	if uint32(g) < uint32(j) {
		e = e + 40
		i = j
		goto g
	}
e:
	return
b:
	return
c:
	u = *(*int32)(unsafe.Add(a, _consts[142]))
	if u != 0 {
		goto h
	}
i:
	C = *(*int32)(unsafe.Add(a, _consts[143]))
	m.T0[C].(func(*base.Module, int32))(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if s == 0 {
		goto c
	}
	Fn19923(m, b, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	goto a
h:
	v = *(*int32)(unsafe.Add(a, _consts[144]))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = 25704416
	z = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, _consts[145])) = z - w
	A = 25704452
	B = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = B - 1
	goto i
}
func Fn20710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, s, c, b, j, t, u, k, l, v, w, x, y, z, A, h int32
	var n, B, o, p, C, d, q, D, e, i, E, f, F, G, r int32
	_ = y
	g = 0
	s = m.G0
	c = s - 32
	m.G0 = c
	if l1 == g {
		h = g
		goto c
	}
	b = l1
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j&532480 == 0 {
		goto d
	}
	if j&524288 != 0 {
		goto g
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if u != 114 {
		goto d
	}
	k = b + 12
h:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != 0 {
		b = l
		goto f
	}
	h = g
c:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if n == 0 {
		goto i
	}
	p = n - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(p)
	C = *(*int32)(unsafe.Add(a, uint32(l0+p&255<<2)+136))
	d = C
j:
	q = Fn20667(m, l0, h, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if d == q {
		goto k
	}
	e = 0
	if d == e {
		f = e
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(i) {
		f = e
		goto b
	}
	E = i + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l0+i<<2)+136)) = d
	f = e
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	r = q
l:
	m.G0 = c + 32
	return r
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	F = Fn20713(m, l0, b, -1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = F
	goto l
n:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if v&128 == 0 {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if w == 176 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 14067
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 14068
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(x)
	y = Fn20528(m, c+4, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if A != 0 {
		goto m
	}
e:
	h = b
	goto c
d:
	goto n
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = t + 8
	goto h
a:
	return 0
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	o = B + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = o
	d = o
	goto j
k:
	f = d
	goto b
}
func Fn20821(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, g, b, e, h, i, f, j, k, c, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N int32
	_, _, _, _ = q, s, H, J
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < g {
		goto d
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if k != 0 {
		goto f
	}
g:
	if l0 == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(w) <= uint32(l1) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(x) <= uint32(l1) {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l1) < uint32(z) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l1
	return
d:
	b = l1 + 92
	e = d
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn20047(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	f = e + 1
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f < j {
		b = b + 4
		e = f
		goto i
	}
	goto e
a:
	return
f:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if c != 0 {
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = 0
	goto g
j:
	l = *(*int32)(unsafe.Add(a, _consts[142]))
	if l != 0 {
		goto l
	}
m:
	u = *(*int32)(unsafe.Add(a, _consts[143]))
	m.T0[u].(func(*base.Module, int32))(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto k
l:
	n = *(*int32)(unsafe.Add(a, _consts[144]))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 25704416
	r = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, _consts[145])) = r - o
	s = 25704452
	t = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = t - 1
	goto m
b:
	D = *(*int32)(unsafe.Add(a, _consts[142]))
	if D != 0 {
		goto n
	}
o:
	L = *(*int32)(unsafe.Add(a, _consts[143]))
	m.T0[L].(func(*base.Module, int32))(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if B == 0 {
		goto b
	}
	Fn19923(m, l0, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	return
n:
	E = *(*int32)(unsafe.Add(a, _consts[144]))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 25704416
	I = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, _consts[145])) = I - F
	J = 25704452
	K = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = K - 1
	goto o
}
func Fn20910(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, p, q, b, r int64
	var s, t, u, c, i, v, w, o, d, x, y, z, A, f, B, C int32
	var D, E, F, g, j, G, e, H, I, J, K int32
	var k, L, N, h, l float64
	_ = A
	n = 0
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = Fn20107(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	switch t - 1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
d:
	return
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if j&8 != 0 {
		goto h
	}
	if j&36 != 0 {
		goto i
	}
	if j&18 == 0 {
		h = float64(0)
		goto c
	}
	N = Fn19936(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	h = N
c:
	l = m.T0[F].(func(*base.Module, float64) float64)(m, h)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if H&144 != 0 {
		goto j
	}
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(J)
e:
	if base.F64_ne(l, l) != 0 {
		goto d
	}
	K = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(K)
	*(*float64)(unsafe.Add(a, uint32(e))) = l
	goto d
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if i&36 != 0 {
		goto k
	}
	if i&8 != 0 {
		goto l
	}
	if i&18 == 0 {
		b = n
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v == 0 {
		b = n
		goto a
	}
	w = m.G0
	o = 16
	d = w - o
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	A = Fn20109(m, x, d+8, y, z)
	a = m.M
	q = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + o
	b = q
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if B&144 != 0 {
		goto m
	}
	D = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(D)
	*(*int64)(unsafe.Add(a, uint32(f))) = b
	return
b:
	return
k:
	p = *(*int64)(unsafe.Add(a, uint32(c)))
	b = p
	goto a
l:
	k = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(k, float64(-9.223372036854775e+18)) != 0 {
		goto n
	}
	if base.F64_gt(k, float64(9.223372036854775e+18)) != 0 {
		goto o
	}
	b = base.I64_trunc_sat_f64_s(k)
	goto a
n:
	b = int64(-9223372036854775807 - 1)
	goto a
o:
	b = 9223372036854775807
	goto a
m:
	Fn19987(m, f, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	return
h:
	L = *(*float64)(unsafe.Add(a, uint32(g)))
	h = L
	goto c
i:
	r = *(*int64)(unsafe.Add(a, uint32(g)))
	h = base.F64_convert_i64_s(r)
	goto c
j:
	Fn19989(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn21183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, d, g, V, W, A, B, X, Y, Z, k, e, C, r, D, aa int32
	var b, ab, l, n, s, o, ac, t, E, ad, ae, F, G, h, u, p int32
	var H, af, I, J, ag, ah, ai, K, q, L, N, v, w, O, aj, x int32
	var P, y, f, ak, al, am, an, ao, ap, aq, ar, Q, as, R, at, au int32
	var S, i, av, T int32
	var c, z, U int64
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j == 0 {
		goto b
	}
	if l2 != 0 {
		goto c
	}
	d = l1
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if V == 1 {
		goto e
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	k = g + (j ^ -1)
	e = Z + k<<1
	if e <= 127 {
		goto f
	}
	if 16384 <= uint32(e) {
		goto g
	}
	if k != 0 {
		goto h
	}
i:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = d + as
	at = e & 127
	*(*uint8)(unsafe.Add(a, uint32(R)+1)) = uint8(at)
	au = int32(uint32(e)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(au)
	S = 2
j:
	i = g + S - 1
a:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l2 == 0 {
		goto k
	}
l:
	return i - av
b:
	return 0
c:
	d = l2
	goto d
e:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if W == 0 {
		i = g
		goto a
	}
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(g+d))) = uint8(A)
	B = g + 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if X != A {
		Y = 0
		*(*uint8)(unsafe.Add(a, uint32(B+d))) = uint8(Y)
		i = g + 2
		goto a
	}
	i = B
	goto a
f:
	*(*uint8)(unsafe.Add(a, uint32(j+d))) = uint8(e)
	i = g
	goto a
g:
	if uint32(e) < 268435456 {
		goto m
	}
	C = 5
n:
	if uint32(e) < 2097152 {
		goto o
	}
	r = C
p:
	if k != 0 {
		goto q
	}
r:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = d + aa
	c = base.I64_extend_i32_u(e)
	if uint64(c) <= 72057594037927935 {
		goto s
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(c)
	y = base.I32_wrap_i64(c)
	f = 128
	ak = int32(uint32(y)>>8) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(ak)
	al = int32(uint32(y)>>15) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(al)
	am = int32(uint32(y)>>22) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(am)
	an = base.I32_wrap_i64(int64(uint64(c)>>29)) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(an)
	ao = base.I32_wrap_i64(int64(uint64(c)>>36)) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(ao)
	ap = base.I32_wrap_i64(int64(uint64(c)>>43)) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(ap)
	aq = base.I32_wrap_i64(int64(uint64(c)>>50)) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aq)
	ar = base.I32_wrap_i64(int64(uint64(c)>>57)) | f
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ar)
t:
	S = r
	goto j
m:
	C = 4
	goto n
o:
	r = 3
	goto p
q:
	D = j + d
	base.MemoryCopy(m, D+r, D+1, k)
	goto r
s:
	ab = m.G0
	l = ab - 16
	z = c
	n = 1
	s = l + 3
	o = 0
u:
	ac = base.I32_wrap_i64(z) | 128
	*(*uint8)(unsafe.Add(a, uint32(o+(l+6)))) = uint8(ac)
	t = 1
	E = o + t
	U = int64(uint64(z) >> 7)
	if U != 0 {
		z = U
		n = n + t
		s = s + t
		o = E
		goto u
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	ae = ad & 127
	*(*uint8)(unsafe.Add(a, uint32(l)+6)) = uint8(ae)
	F = n & 3
	G = 0
	if 4 <= uint32(n) {
		goto v
	}
	L = o
	N = G
w:
	v = b + N
	w = l + 6 + L
	O = F
x:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aj)
	x = 1
	P = O - x
	if P != 0 {
		v = v + x
		w = w - x
		O = P
		goto x
	}
y:
	goto t
v:
	h = s
	u = G
z:
	p = b + u
	H = 3
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h+H))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(af)
	I = 1
	J = 2
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h+J))))
	*(*uint8)(unsafe.Add(a, uint32(p+I))) = uint8(ag)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h+I))))
	*(*uint8)(unsafe.Add(a, uint32(p+J))) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(p+H))) = uint8(ai)
	K = 4
	q = u + K
	if n&-4 != q {
		h = h - K
		u = q
		goto z
	}
	if F == 0 {
		goto y
	}
	L = q ^ -1 + E
	N = q
	goto w
h:
	Q = j + d
	base.MemoryCopy(m, Q+2, Q+1, k)
	goto i
k:
	T = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+24)) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = i
	goto l
}
func Fn21345(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, q, r, d, s, j, t, u, b, e, v, w, k, x, h, y int32
	var z, A, l, n, o, B, i, C, D, E, c, p, g int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(j) < uint32(t) {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if u&1 != 0 {
		goto c
	}
	return 0
a:
	return g
e:
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(q) < uint32(r) {
		g = f
		goto a
	}
	goto f
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
i:
	g = c
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	c = d
	goto b
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b != 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if 4294967275 < uint32(o) {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, _consts[147]))
	i = m.T0[B].(func(*base.Module, int32, int32) int32)(m, 1, o+20)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	if i == 0 {
		g = 0
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E + 1
	c = i
	goto b
j:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 4294967275 < uint32(k) {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, _consts[147]))
	h = m.T0[x].(func(*base.Module, int32, int32) int32)(m, 1, k+20)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if h == 0 {
		g = 0
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = h
	n = A
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n + 1
	c = l
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w - 1
	l = e
	n = j
	goto n
m:
	return 0
d:
	return 0
k:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	goto i
}
func Fn21563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var y, z, I, J, K, L, A, N, B, O, C, P int64
	var Q, b, R, i, S, T, U, V, e, W, r, j, f, X, D, c int32
	var s, g, Y, Z, aa, h, ab, k, t, u, v, E, ac, ad, ae, F int32
	var w, x, l, G, n, o, p, af, ag, ah, H, q, ai, aj, d int32
	_, _ = S, U
	y = 0
	Q = m.G0
	b = Q - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	R = m.G0
	i = R - 16
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = y
	z = 1000000000
	S = Fn27780(m, 0, z, i+8)
	a = m.M
	I = *(*int64)(unsafe.Add(a, uint32(i)+8))
	J = base.I64_div_u_s(I, z)
	m.G0 = i + 16
	if 17 < uint32(l4) {
		d = 43
		goto a
	}
	if l4 != 0 {
		goto f
	}
g:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(b+16+l4))) = uint8(T)
	K = *(*int64)(unsafe.Add(a, uint32(b)+16))
	L = int64(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if K^7310584013770223221|(L^100) == 0 {
		goto h
	}
	U = Fn21750(m, b+16, b+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+8))
	B = N
i:
	e = 0
	if B <= J {
		d = e
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	r = base.B2i32(W == 46)
	j = l2 - r
	if j == 0 {
		d = e
		goto a
	}
	f = l1 + r
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f+j-1))))
	if X == 46 {
		goto j
	}
	c = j
k:
	s = r | l5
	g = Fn21561(m, l0, f, c, s)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if g == 0 {
		goto l
	}
	h = g + 25
	ab = Fn28022(m, h)
	a = m.M
	if ab != c {
		d = e
		goto a
	}
	if f == 0 {
		goto e
	}
	if h == 0 {
		goto e
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if c == 0 {
		goto m
	}
	if k == 0 {
		goto n
	}
	t = f + 1
	u = h
	v = c
	E = k
o:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[148]))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[148]))))
	if ac != ae {
		goto p
	}
	F = 1
	w = u + F
	x = v - F
	l = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if l == 0 {
		n = w
		o = l
		p = x
		goto c
	}
	G = 1
	if v != G {
		t = t + G
		u = w
		v = x
		E = l
		goto o
	}
	n = w
	o = l
	p = x
c:
	if p == 0 {
		goto q
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[148]))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[148]))))
	q = base.B2i32(af == ah)
d:
	if q == 0 {
		d = e
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+8))
	P = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if P < C {
		goto r
	}
s:
	if s == 0 {
		d = e
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	aj = ai | 1
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(aj)
	d = e
a:
	m.G0 = b + 48
	return d
f:
	base.MemoryCopy(m, b+16, l3, l4)
	goto g
h:
	A = 9223372036854775807
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	B = A
	goto i
b:
	return 0
j:
	D = j - 1
	if D == 0 {
		d = e
		goto a
	}
	c = D
	goto k
l:
	O = *(*int64)(unsafe.Add(a, uint32(b)+8))
	Z = Fn21560(m, l0, f, c, s, O)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	d = Z
	goto a
e:
	H = 0
	q = base.B2i32(f|h == H) & base.B2i32(c != H)
	goto d
m:
	n = h
	o = k
	p = c
	goto c
n:
	n = h
	o = k
	p = c
	goto c
p:
	q = 0
	goto d
q:
	q = 1
	goto d
r:
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = C
	goto s
}
func Fn21802(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, e, b, z, o, f, p, q, g, A, h, i, r, d, s int32
	var B, j, t, C, D, k, l, E, u, F, v, G, w, H, I, J int32
	var K, L, N, x, O, P, Q, n int32
	var R, S int64
	y = m.G0
	c = y - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn22008(m, e, 8673860)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(o)
	if b == o {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 14732
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 14733
	f = 0
	if e == f {
		d = f
		goto c
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(e+p)+192))
	if q == p {
		d = f
		goto c
	}
	g = q
f:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(A)+4))
	i = base.B2i32(h&10 == 2)
	if h&10 == 2 {
		d = i
		goto c
	}
	if h&1 != 0 {
		d = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if r != 0 {
		g = r
		goto f
	}
	d = i
c:
	if d != 0 {
		goto g
	}
h:
	j = l0 + 1056
	Fn22200(m, j)
	a = m.M
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	R = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	D = C | 2
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(D)
	k = b + 32
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 65536
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	l = b + 48
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 65536
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	u = 1
	F = E | u
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(F)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if v == u {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if G&8 == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if w != 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, _consts[149]))
	if J <= 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 9209770
	K = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	Fn21526(m, l0, 9006936, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
a:
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(N)
	x = 0
	O = Fn21783(m, l0, b, x, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(base.B2i32(Q == 0))
	n = O
d:
	m.G0 = c + 16
	return n
b:
	return 0
e:
	n = 2
	goto d
g:
	s = Fn21457(m, l0, 0, 1, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if s != 0 {
		n = s
		goto d
	}
	goto h
i:
	H = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if H <= 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[149]))
	if 0 < I {
		goto j
	}
	goto a
	goto a
}
func Fn21842(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var t, B, C, D, E, F, h, G, H, d, I, i, j, J, K, k int64
	var u, v, L, l, w, n, e, o, x, y, p, q, z, N, r, O int64
	var A, P, f, Q, R, s, S, T, g, U, c int64
	var V, b, W, X int32
	t = 0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if V&1 != 0 {
		c = t
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if B == 0 {
		c = t
		goto a
	}
	b = l0 + 56
	C = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	if C == D {
		goto f
	}
g:
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	h = E - F
	if 9223372036853 < h {
		goto h
	}
	if h < -9223372036853 {
		goto i
	}
	G = int64(*(*int32)(unsafe.Add(a, uint32(l1)+8)))
	H = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	d = G + h*1000000 - H
c:
	if d < 0 {
		goto b
	}
	I = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	i = I + d
	j = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if i < j {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	k = base.I64_div_s(i, j)
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = i - k*j
	u = 9223372036854775807
	v = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	L = base.I64_div_s(u, k)
	if L < v {
		goto j
	}
	l = v * k
k:
	w = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	n = l + w
	if base.B2i32(w < 0)^base.B2i32(n < l) != 0 {
		goto l
	}
	e = n
m:
	o = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if e < o {
		goto n
	}
	x = o
o:
	if o == 0 {
		goto p
	}
	y = x
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = y
b:
	p = 0
	q = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if p < q {
		c = p
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	N = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	r = z - N
	if 0 <= q {
		f = r
		goto d
	}
	O = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	A = base.I64_div_s(q*-100, O)
	if A == 0 {
		f = r
		goto d
	}
	P = base.I64_div_s(A*z, int64(100))
	f = P + r
d:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	R = *(*int64)(unsafe.Add(a, uint32(b)))
	s = Q - R
	if 9223372036853 < s {
		goto r
	}
	if s < -9223372036853 {
		goto s
	}
	S = int64(*(*int32)(unsafe.Add(a, uint32(l1)+8)))
	T = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	g = S + s*1000000 - T
e:
	if f <= g {
		c = p
		goto a
	}
	U = base.I64_div_u_s(f-g+999, int64(1000))
	c = U
a:
	return c
f:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if W == X {
		goto b
	}
	goto g
h:
	d = 9223372036854775807
	goto c
i:
	d = int64(-9223372036854775807 - 1)
	goto c
j:
	l = u
	goto k
l:
	e = n>>63 ^ int64(-9223372036854775807-1)
	goto m
n:
	x = e
	goto o
p:
	y = e
	goto q
r:
	g = 9223372036854775807
	goto e
s:
	g = int64(-9223372036854775807 - 1)
	goto e
}
func Fn21850(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var g, k, O, h, i, l, j, n, P, f, Q, R, S, o, T, U int32
	var c, p, V, q, d, r, s, W, t int32
	var u, v, e, X, Y, w, Z, aa, ab, ac, ad, x, ae, af, ag int64
	y = m.G0
	b = y - 16
	m.G0 = b
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	z = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	A = *(*int32)(unsafe.Add(a, _consts[151]))
	m.T0[A].(func(*base.Module, int32))(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	D = *(*int32)(unsafe.Add(a, _consts[151]))
	m.T0[D].(func(*base.Module, int32))(m, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	G = *(*int32)(unsafe.Add(a, _consts[151]))
	m.T0[G].(func(*base.Module, int32))(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	J = *(*int32)(unsafe.Add(a, _consts[151]))
	m.T0[J].(func(*base.Module, int32))(m, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	Fn21881(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+159)))
	if N&4 != 0 {
		goto b
	}
c:
	Fn22076(m, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+156)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(l0)+78)) = uint16(f)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+124)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+132)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = f
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+157)))
	R = Q & 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+157)) = uint16(R)
	S = *(*int32)(unsafe.Add(a, uint32(l1)+1029))
	o = 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+159)))
	U = int32(uint32(S)>>26)&o | T&244
	*(*uint8)(unsafe.Add(a, uint32(l0)+159)) = uint8(U)
	c = l1 + 1216
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if p&o != f {
		goto d
	}
e:
	d = l1 + 1112
	r = 0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	if s&1 != r {
		goto f
	}
g:
	m.G0 = b + 16
	return
a:
	return
b:
	g = l0 + 92
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	goto c
h:
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	i = k
	j = O
	h = i
	l = j
j:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	if n != 0 {
		i = n
		j = h
		h = i
		l = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto i
d:
	X = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = Y
	V = p&254 | f
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 1000000
	w = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w
	Z = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = w
	q = l1 + 1272
	aa = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(q))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = ab
	goto e
f:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = ad
	W = s&254 | r
	*(*uint8)(unsafe.Add(a, uint32(d)+72)) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 1000000
	x = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = x
	ae = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = x
	t = l1 + 1168
	af = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(t))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ag
	goto g
}
func Fn21881(m *base.Module, l0 int32) {
	a := m.M
	var k, d, l, e, n, o, p, q, f, r, s, t, u, v, w, g int32
	var b, x, y, z, A, B, C, h, i, c, D, E, F, G, H, I int32
	var j, J, K int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	d = k & 134217728
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+277)))
	if l&128 != 0 {
		goto e
	}
	if d == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if f != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[152]))
	if t <= 0 {
		goto c
	}
g:
	Fn21523(m, l0, 8520730, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	w = v & 223
	*(*uint8)(unsafe.Add(a, uint32(l0)+279)) = uint8(w)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if g == 0 {
		goto b
	}
	b = g
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	m.T0[z].(func(*base.Module, int32, int32))(m, l0, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[151]))
	m.T0[B].(func(*base.Module, int32))(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if h != 0 {
		b = h
		goto h
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if i != 0 {
		goto i
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+204)))
	K = J & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+204)) = uint8(K)
	return
e:
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if e != 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, _consts[152]))
	if p <= 0 {
		goto b
	}
k:
	Fn21523(m, l0, 8616200, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
j:
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n <= 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[152]))
	if 0 < o {
		goto k
	}
	goto b
a:
	return
f:
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if r <= 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[152]))
	if 0 < s {
		goto g
	}
	goto c
i:
	c = i
l:
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	m.T0[F].(func(*base.Module, int32, int32))(m, l0, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[151]))
	m.T0[H].(func(*base.Module, int32))(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if j != 0 {
		c = j
		goto l
	}
	goto d
	goto d
}
func Fn22224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	g := m.M
	var i, h, a, b, o, j, k, f, l, d, n, c, e int32
	i = *(*int32)(unsafe.Add(g, uint32(l2)))
	h = *(*int32)(unsafe.Add(g, uint32(l3)))
	if uint32(l1) <= uint32(h) {
		c = i
		e = h
		goto a
	}
	a = i
	b = h
c:
	o = int32(*(*uint8)(unsafe.Add(g, uint32(l0+b))))
	j = o - 43
	k = j & 255
	if 58 < uint32(k) {
		c = a
		e = b
		goto a
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(288230376218853357))>>(uint(base.I64_extend_i32_u(j))%64)))&1 == 0 {
		c = a
		e = b
		goto a
	}
	f = int32(*(*uint16)(unsafe.Add(g, uint32(k<<1)+uint32(_consts[153]))))
	switch f&60 | a&3 - 4 {
	case 0:
		goto d
	default:
		c = a
		e = b
	case 2:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 12:
		goto i
	case 28:
		goto j
	case 29:
		goto k
	}
a:
	*(*int32)(unsafe.Add(g, uint32(l3))) = e
	*(*int32)(unsafe.Add(g, uint32(l2))) = c
	return int32(uint32(c)>>3) & 1
l:
	c = d
	e = l1
	goto a
b:
	n = b + 1
	if l1 != n {
		a = d
		b = n
		goto c
	}
	goto l
h:
	d = a | 72
	goto b
e:
	if a&60 != 0 {
		c = a
		e = b
		goto a
	}
	d = a | 4
	goto b
k:
	if a&8 == 0 {
		c = a
		e = b
		goto a
	}
	d = a&448 | 2
	goto b
g:
	d = a | f | 64
	goto b
j:
	if a&8 == 0 {
		c = a
		e = b
		goto a
	}
	d = a&448 | 2
	goto b
f:
	if a&16 != 0 {
		goto m
	}
	l = a
n:
	d = l | f | 64
	goto b
i:
	if a&16 != 0 {
		c = a
		e = b
		goto a
	}
	if a&8 != 0 {
		d = a | f
		goto b
	}
	d = a&448 | f | 1
	goto b
d:
	if a&60 != 0 {
		c = a
		e = b
		goto a
	}
	d = a | f
	goto b
m:
	l = a&384 | 17
	goto n
}
func Fn22331(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, f, x, g, y, j, c, d, e, k, z, A, B, C, h int32
	var D, l, n, E, o, F, G, H, p, q, I, r, J, K, L, s int32
	var t, N, u, O, P, i, v, Q, R, S int32
	w = m.G0
	b = w - 96
	m.G0 = b
	f = Fn22308(m, l0, l1, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if f != 0 {
		goto e
	}
	Fn22232(m, l0, 8877693)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn22232(m, l0, 8750738)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	g = 0
	if l2 == g {
		c = g
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if y == 0 {
		c = g
		goto c
	}
	j = Fn28022(m, l2)
	a = m.M
	if uint32(2147483646-f) < uint32(j) {
		goto f
	}
	c = j
c:
	if l0 != 0 {
		goto g
	}
h:
	m.G0 = b + 96
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 1951942004
	d = f + 1
	e = d + c
	*(*uint8)(unsafe.Add(a, uint32(b)+91)) = uint8(e)
	k = 8
	z = int32(uint32(e) >> (uint(k) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+90)) = uint8(z)
	A = int32(uint32(e) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+89)) = uint8(A)
	B = int32(uint32(e) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(B)
	Fn22317(m, l0, b+88, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 1950701684
	h = 0
	D = Fn13342(m, h, h, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = D
	l = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	n = 768
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if E&32 != 0 {
		goto i
	}
	o = base.B2i32(l&2048 == 0)
j:
	if o == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	G = Fn13342(m, F, b+92, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = G
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 66
	if d != 0 {
		goto l
	}
m:
	if l2 == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	Fn22317(m, l0, l2, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	t = 768
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if N&32 != 0 {
		goto n
	}
	u = base.B2i32(s&2048 == 0)
o:
	if u == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	P = Fn13342(m, O, l2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = P
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 130
	i = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	v = 8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = int32(uint32((i^base.I32_rotr(i, int32(16)))&-16711936)>>(uint(v)%32)) ^ base.I32_rotr(i, v)
	Fn22317(m, l0, b+88, 4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto h
i:
	o = base.B2i32(l&n != n)
	goto j
l:
	Fn22317(m, l0, b, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	q = 768
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if I&32 != 0 {
		goto p
	}
	r = base.B2i32(p&2048 == 0)
q:
	if r == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	K = Fn13342(m, J, b, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = K
d:
	goto m
p:
	r = base.B2i32(p&q != q)
	goto q
n:
	u = base.B2i32(s&t != t)
	goto o
}
func Fn22477(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, E, F, G, l, n, H, b, c, d, o, I, p, q, e int32
	var r, s, t, u, v, J, K, L, w, x, N, f, g, h, y, O int32
	var z, A, i, B, C, D int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 100 {
		goto b
	}
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if l == 0 {
		goto d
	}
	b = l
e:
	c = -256
	d = b
f:
	o = 1
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	p = I * l1
	q = base.I32_div_s(p+50, int32(100))
	if q <= o {
		goto g
	}
	e = q
h:
	if 32767 <= e {
		goto i
	}
	r = e
j:
	if 25549 < p {
		goto k
	}
	s = r
l:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(s)
	t = c + 4
	if t != 0 {
		c = t
		d = d + 2
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u != 100 {
		goto m
	}
n:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if w == 0 {
		goto o
	}
	f = w
p:
	g = -256
	h = f
q:
	y = 1
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[155])))
	z = O * l1
	A = base.I32_div_s(z+50, int32(100))
	if A <= y {
		goto r
	}
	i = A
s:
	if 32767 <= i {
		goto t
	}
	B = i
u:
	if 25549 < z {
		goto v
	}
	C = B
w:
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(C)
	D = g + 4
	if D != 0 {
		g = D
		h = h + 2
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = 0
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 20
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.T0[F].(func(*base.Module, int32))(m, l0)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto c
	}
a:
	return
d:
	n = Fn22475(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = n
	b = n
	goto e
g:
	e = o
	goto h
i:
	r = 32767
	goto j
k:
	s = 255
	goto l
m:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = 20
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	m.T0[K].(func(*base.Module, int32))(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto n
o:
	x = Fn22475(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = x
	f = x
	goto p
r:
	i = y
	goto s
t:
	B = 32767
	goto u
v:
	C = 255
	goto w
}
func Fn22485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, A, B, f, g, c, h, i, C, O, D, j, k, E, l, n int32
	var d, F, G, o, p, e, q, r, H, P, I, s, t, J, K, u int32
	var v, w, L, N, x, y, z int32
	b = 0
	if b < l2 {
		A = 32
		if A <= l2 {
			B = A
		} else {
			B = l2
		}
		f = b
		g = b
		c = b
		h = l1
		i = l4
		C = b
		for {
			O = *(*int32)(unsafe.Add(a, uint32(h)))
			D = int32(*(*int16)(unsafe.Add(a, uint32(l0+O<<1))))
			j = D >> 31
			k = int32(uint32(D^j-j) >> (uint(l3) % 32))
			if k != 0 {
				E = 1
				l = int32(int64((j+E)<<(uint(c)%32)) | int64(f))
				n = int32(int64(g) | int64(E<<(uint(c)%32)))
			} else {
				l = f
				n = g
			}
			*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(k)
			if k == 1 {
				d = c
			} else {
				d = C
			}
			F = c + 1
			if B != F {
				f = l
				g = n
				c = F
				h = h + 4
				i = i + 2
				C = d
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(a, uint32(l5)+8)) = l
		*(*int32)(unsafe.Add(a, uint32(l5))) = n
		G = 0
		if l2 < 33 {
			x = G
			y = 0
			z = d
		} else {
			o = G
			p = 0
			e = 32
			q = l4 - -64
			r = l1 + 128
			H = d
			for {
				P = *(*int32)(unsafe.Add(a, uint32(r)))
				I = int32(*(*int16)(unsafe.Add(a, uint32(l0+P<<1))))
				s = I >> 31
				t = int32(uint32(I^s-s) >> (uint(l3) % 32))
				if t != 0 {
					J = 1
					K = e - 32
					u = int32(int64(o) | int64(J<<(uint(K)%32)))
					v = int32(int64((s+J)<<(uint(K)%32)) | int64(p))
				} else {
					u = o
					v = p
				}
				*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(t)
				if t == 1 {
					w = e
				} else {
					w = H
				}
				L = e + 1
				if l2 != L {
					o = u
					p = v
					e = L
					q = q + 2
					r = r + 4
					H = w
					continue
				}
				break
				break
			}
			x = u
			y = v
			z = w
		}
	} else {
		N = 0
		*(*int32)(unsafe.Add(a, uint32(l5)+8)) = N
		*(*int32)(unsafe.Add(a, uint32(l5))) = N
		x = b
		y = b
		z = b
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = x
	return z
}
func Fn22802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, d, z, g, h, i, j, q, k, r, l, e, A, n, B, C int32
	var D, E, F, G, s, t, u, b, f, v, w, H, c, I, o, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, x, y int32
	p = 0
	if l3 <= p {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if d == 0 {
		} else {
			z = *(*int32)(unsafe.Add(a, uint32(l0)+460))
			g = *(*int32)(unsafe.Add(a, uint32(z)+28))
			h = *(*int32)(unsafe.Add(a, uint32(g)+8))
			i = *(*int32)(unsafe.Add(a, uint32(g)+4))
			j = *(*int32)(unsafe.Add(a, uint32(g)))
			q = 1
			k = p
			for {
				r = k << 2
				l = *(*int32)(unsafe.Add(a, uint32(l2+r)))
				e = *(*int32)(unsafe.Add(a, uint32(r+l1)))
				if d&q != 0 {
					A = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
					n = 1
					B = int32(*(*uint16)(unsafe.Add(a, uint32(h+A<<(uint(n)%32)))))
					C = int32(*(*int16)(unsafe.Add(a, uint32(e)+2)))
					D = int32(*(*uint16)(unsafe.Add(a, uint32(i+C<<(uint(n)%32)))))
					E = int32(*(*int16)(unsafe.Add(a, uint32(e))))
					F = int32(*(*uint16)(unsafe.Add(a, uint32(j+E<<(uint(n)%32)))))
					G = B + (D + F)
					*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(G)
					s = e + 6
					t = l + 2
					u = d - q
				} else {
					s = e
					t = l
					u = d
				}
				if d != 1 {
					b = s
					f = t
					v = u
					for {
						w = 4
						H = int32(*(*int16)(unsafe.Add(a, uint32(b+w))))
						c = 1
						I = int32(*(*uint16)(unsafe.Add(a, uint32(h+H<<(uint(c)%32)))))
						o = 2
						J = int32(*(*int16)(unsafe.Add(a, uint32(b+o))))
						K = int32(*(*uint16)(unsafe.Add(a, uint32(i+J<<(uint(c)%32)))))
						L = int32(*(*int16)(unsafe.Add(a, uint32(b))))
						N = int32(*(*uint16)(unsafe.Add(a, uint32(j+L<<(uint(c)%32)))))
						O = I + (K + N)
						*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(O)
						P = int32(*(*int16)(unsafe.Add(a, uint32(b+10))))
						Q = int32(*(*uint16)(unsafe.Add(a, uint32(h+P<<(uint(c)%32)))))
						R = int32(*(*int16)(unsafe.Add(a, uint32(b+8))))
						S = int32(*(*uint16)(unsafe.Add(a, uint32(i+R<<(uint(c)%32)))))
						T = int32(*(*int16)(unsafe.Add(a, uint32(b+6))))
						U = int32(*(*uint16)(unsafe.Add(a, uint32(j+T<<(uint(c)%32)))))
						V = Q + (S + U)
						*(*uint16)(unsafe.Add(a, uint32(f+o))) = uint16(V)
						x = v - o
						if x != 0 {
							b = b + 12
							f = f + w
							v = x
							continue
						}
						break
						break
					}
				} else {
				}
				y = k + 1
				if y != l3 {
					k = y
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, q, c, r, b, s, i, t, u, j, v, w, x, y, z, k int32
	var g, A, d, B, C, D, E, F, G, H, I, J, K, e, L, N int32
	var O, l, P, n, f int32
	var Q, o, p float64
	h = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h < r {
		f = h
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = Fn22960(m, s, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < u {
		goto b
	}
	if i != 0 {
		f = i
		goto c
	}
	j = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(c+12))) = j
	if 1^base.B2i32(j < l1) != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = Fn22980(m, l0, v, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn22980(m, l0, l1, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 1
	g = Fn22975(m, b, base.F64_convert_i32_s(w+k), k, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = Fn22975(m, b, base.F64_convert_i32_s(g+25), 1, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn22975(m, b, base.F64_convert_i32_s(y+1), 0, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < E {
		goto b
	}
	Q = *(*float64)(unsafe.Add(a, _consts[156]))
	o = base.F64_div(base.F64_convert_i32_s(C-g), Q)
	if base.F64_ge(o, float64(0)) != 0 {
		goto f
	}
	p = float64(-0.5)
g:
	if base.I32_trunc_sat_f64_s(base.F64_add(o, p)) != 12 {
		e = d
		goto d
	}
	F = Fn22981(m, b, g, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto h
	}
i:
	J = Fn22975(m, b, base.F64_convert_i32_s(d+25), 1, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = J
d:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < L {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn22961(m, N, l1, e, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = 0
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if P <= l {
		goto j
	}
	n = l
k:
	f = n
c:
	m.G0 = c + 16
	return f
a:
	return 0
b:
	f = 0
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
f:
	p = float64(0.5)
	goto g
h:
	H = Fn22981(m, b, d, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		e = d
		goto d
	}
	goto i
j:
	n = e
	goto k
}
func Fn22994(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, b, v, w int32
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c <= 0 {
		goto d
	}
e:
	return
a:
	Fn22892(m, l0, 2, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	Fn22892(m, l0, 22, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	return
c:
	Fn22892(m, l0, 22, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	Fn22925(m, l0, l1, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	return
d:
	d = Fn28022(m, l1)
	a = m.M
	if d != 4 {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if e != 77 {
		goto c
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if f != 76 {
		goto c
	}
	g = Fn28015(m, l1, 9086207)
	a = m.M
	if g == 0 {
		goto f
	}
	h = Fn28015(m, l1, 9086197)
	a = m.M
	if h == 0 {
		goto g
	}
	i = Fn28015(m, l1, 9086187)
	a = m.M
	if i == 0 {
		goto h
	}
	j = Fn28015(m, l1, 9086182)
	a = m.M
	if j == 0 {
		goto i
	}
	k = Fn28015(m, l1, 9086177)
	a = m.M
	if k == 0 {
		goto j
	}
	l = Fn28015(m, l1, 9086172)
	a = m.M
	if l == 0 {
		goto k
	}
	n = Fn28015(m, l1, 9086167)
	a = m.M
	if n == 0 {
		goto l
	}
	o = Fn28015(m, l1, 9086162)
	a = m.M
	if o == 0 {
		goto m
	}
	p = Fn28015(m, l1, 9086157)
	a = m.M
	if p == 0 {
		goto n
	}
	q = Fn28015(m, l1, 9086212)
	a = m.M
	if q == 0 {
		goto o
	}
	r = Fn28015(m, l1, 9086202)
	a = m.M
	if r == 0 {
		goto p
	}
	s = Fn28015(m, l1, 9086192)
	a = m.M
	if s == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto e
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
b:
	return
}
func Fn23282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var y, b, d, z, e, A, B, C, D, l, E, n, F, G, H, c int32
	var f, o, g, h, i, j, I, k, p, J, q, K, r, L, s, t int32
	var N, u, v, w, x int32
	y = l5
	b = l4 - l3
	d = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < d {
		goto a
	}
	if l1 != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	e = z - b
	if e < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = e
	A = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = A + b
	c = e
	f = d
c:
	if 0 < f {
		goto a
	}
	if b <= 0 {
		goto a
	}
	o = 1
	g = l3 << (uint(o) % 32)
	h = l3
	i = c << (uint(o) % 32)
	j = c
d:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if k < 0 {
		goto e
	}
	p = k >> 5
f:
	if uint32(h) < uint32(p) {
		goto g
	}
	r = 65535
h:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if s != 0 {
		goto i
	}
	t = l0 + 4
j:
	*(*uint16)(unsafe.Add(a, uint32(t+i))) = uint16(r)
	N = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if s != 0 {
		goto k
	}
	u = l0 + 84
l:
	*(*uint8)(unsafe.Add(a, uint32(u+j))) = uint8(y)
	v = 2
	w = 1
	x = h + w
	if l4 != x {
		g = g + v
		h = x
		i = i + v
		j = j + w
		goto d
	}
a:
	return b
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if l1 != B {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if D != 0 {
		goto n
	}
	l = 40
o:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	n = E + l1
	if !(l-n < b) {
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l1 + b
		c = n
		f = d
		goto c
	}
m:
	F = Fn23280(m, l0, l1, b, l6)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(l6)))
	c = F
	f = H
	goto c
n:
	l = C
	goto o
p:
	return 0
e:
	p = I
	goto f
g:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if k&2 != 0 {
		goto q
	}
	q = J
r:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(q+g))))
	r = K
	goto h
q:
	q = l2 + 6
	goto r
i:
	t = L
	goto j
k:
	u = N
	goto l
}
func Fn23563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, v, b, w, k, l, f, c, g, n, o, x, h, i, y, p int32
	var z, A, q, r, B, s, t, j, C, D, E, F, u, d int32
	var G, H int64
	e = 0
	v = m.G0
	b = v - 48
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if k < e {
		goto c
	}
	l = k >> 5
d:
	if l == 0 {
		d = e
		goto a
	}
	f = e
	c = 0
	g = e
	n = e
	o = e
e:
	if c < 0 {
		goto f
	}
	if c != 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if s < 0 {
		goto h
	}
	t = s >> 5
i:
	if t <= 0 {
		d = f
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn23561(m, b+32, b, l0, l2)
	a = m.M
	j = 0
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < C {
		d = j
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	E = *(*int32)(unsafe.Add(a, uint32(b)+36))
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if u != l1 {
		f = j
		c = F
		g = D
		n = E
		o = u
		goto e
	}
	d = 1
a:
	m.G0 = b + 48
	return d
c:
	l = w
	goto d
f:
	d = f
	goto a
g:
	switch g {
	case 0:
	default:
		goto b
	case 2:
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if q < 0 {
		goto k
	}
	r = q >> 5
l:
	if c < r {
		goto b
	}
	d = f
	goto a
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if h < 0 {
		goto m
	}
	i = h >> 5
n:
	if uint32(i) <= uint32(c) {
		goto b
	}
	if c != i-1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h&2 != 0 {
		goto o
	}
	p = y
p:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1+p))))
	if z != 39 {
		goto b
	}
	d = 0
	goto a
m:
	i = x
	goto n
o:
	p = l0 + 6
	goto p
k:
	r = A
	goto l
h:
	t = B
	goto i
}
func Fn23696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, n, o, p, g, q, r, i, d, s, j, b, t, u, e, v int32
	var k, h, w, x int32
	var l, c int64
	_ = u
	f = 0
	n = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+40)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(f)
	o = 65533
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 23910780
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 24309316
	Fn26696(m, l0+36)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+164)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = -2
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = g
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = g
	r = 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+156)) = uint16(r)
	i = l0 + 200
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(i))) = 23914528
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 23913264
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+224)) = uint8(s)
	j = 23911688
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = j
	*(*uint8)(unsafe.Add(a, uint32(l0)+216)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = j
	b = l0 + 248
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = -4294967296
	*(*uint16)(unsafe.Add(a, uint32(b)+68)) = uint16(d)
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b))) = 23912744
	u = Fn23775(m, l0+332)
	a = m.M
	e = l0 + 344
	v = 17
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(v)
	k = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = 23905156
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+416)) = c
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+408)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(l0)+400)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = h
	*(*uint8)(unsafe.Add(a, uint32(l0)+368)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = l0 + 376
	*(*int64)(unsafe.Add(a, uint32(l0)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+456)) = c
	w = Fn23697(m, l0, l1, 1, l2)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = w
		return l0
	}
a:
	return 0
}
func Fn23845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, z, b, A, B, c, f, C, p, D, E, F, g, G, q, H int32
	var d, I, J, r, K, e, h, L, s, N, O, P, Q, i, R, t int32
	var S, u, T, U, V, W, X, j, Y, Z, aa, ab, k, v, w, x int32
	var y, l, ac, ad, n, ae, af int32
	_, _ = aa, ae
	o = 0
	z = m.G0
	b = z + -64
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	switch B {
	case 0, 3:
		goto j
	case 1, 4:
		goto k
	case 2:
		p = o
		goto f
	case 5, 6:
		goto l
	case 7, 8:
		goto m
	default:
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	g = l0 + 264
	Fn23887(m, A, 1, p, D, E, F, 0, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = l0 + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	d = Fn23560(m, g, l1, l2, q, H, l4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	switch K {
	case 0, 3:
		goto o
	case 1, 4:
		goto p
	case 2:
		s = r
		goto g
	case 5, 6:
		goto q
	case 7, 8:
		goto r
	default:
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto n
d:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f+c))))
	p = C
	goto f
m:
	if 4 <= uint32(c) {
		goto b
	}
	f = 23914464
	goto d
l:
	if 4 <= uint32(c) {
		goto b
	}
	f = 23914460
	goto d
k:
	if 4 <= uint32(c) {
		goto b
	}
	f = 23914456
	goto d
j:
	if 4 <= uint32(c) {
		goto b
	}
	f = 23914452
	goto d
a:
	return 0
s:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	Fn23887(m, J, r, s, N, O, P, 0, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = l3 + d
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	t = Fn23560(m, g, l1, i, q, R, l4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+40))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto t
	}
	k = o
u:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	w = i + k
	x = l2 + d
	y = w - x
	l = 0
	if d <= l {
		n = l
		goto h
	}
	if y <= 0 {
		n = l
		goto h
	}
	ac = Fn23799(m, l1, x, 0, v, l4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	n = ac
h:
	if t <= 0 {
		goto i
	}
	if y <= 0 {
		goto i
	}
	ae = Fn23799(m, l1, n+w, 1, v, l4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
i:
	m.G0 = b - -64
	return t + d + k
g:
	goto s
e:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h+e))))
	s = L
	goto g
r:
	if 4 <= uint32(e) {
		goto c
	}
	h = 23914464
	goto e
q:
	if 4 <= uint32(e) {
		goto c
	}
	h = 23914460
	goto e
p:
	if 4 <= uint32(e) {
		goto c
	}
	h = 23914456
	goto e
o:
	if 4 <= uint32(e) {
		goto c
	}
	h = 23914452
	goto e
t:
	X = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	j = 0
	Y = Fn23283(m, l1, l2+d, i, b, j, j, j, l4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn26714(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	k = Y
	goto u
}
func Fn24349(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, c, i, s, t, u, v, d, e, j, k, w, f, g, x, l int32
	var y, z, A, b, n, o, h, p, q, B, C int32
	var D, E int64
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r <= 0 {
		goto b
	}
c:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if c == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if t == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	j = d + e
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if j <= k {
		goto f
	}
	f = (j + 3) & -4
	g = Fn25472(m, f<<2+256)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if y != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g
	b = g
	n = f
j:
	o = 2
	base.MemoryCopy(m, b+n<<(uint(o)%32), c, int32(256))
	h = e << (uint(o) % 32)
	if h != 0 {
		goto k
	}
l:
	p = b + h
	q = d << 2
	if q != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = B + C<<2
	goto c
d:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	D = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = E
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = w
	n = k
	goto j
a:
	return
g:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	return
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn25474(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto i
k:
	base.MemoryCopy(m, b, v, h)
	goto l
m:
	base.MemoryCopy(m, p, u, q)
	goto n
}
func Fn24400(m *base.Module, l0 int32) {
	a := m.M
	var ab, h, i, f, b, j, ac, o, x, ad, y, ae, z, d, k, p int32
	var af, A, B, ag, C, l, D, E, q, F, G, H, I, r, J, K int32
	var L, c, ah, s, t, g, N, O, ai, P, aj, Q, e, u, ak, R int32
	var S, al, T, n, U, V, v, W, X, Y, Z, w, aa, am, an int32
	ab = m.G0
	h = ab - 16
	m.G0 = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i != 0 {
		*(*int32)(unsafe.Add(a, uint32(i))) = 0
		f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
		b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if f < 16 {
			d = 0
		} else {
			j = f - 15
			ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
			o = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
			if o < 0 {
				x = ac
			} else {
				x = o >> 5
			}
			if uint32(x) <= uint32(j) {
				d = j
			} else {
				ad = *(*int32)(unsafe.Add(a, uint32(b)+16))
				if o&2 != 0 {
					y = b + 6
				} else {
					y = ad
				}
				ae = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1+y))))
				if ae&64512 == 56320 {
					z = f - 14
				} else {
					z = j
				}
				d = z
			}
		}
		k = f - d
		p = i + 8
		af = *(*int32)(unsafe.Add(a, uint32(b)+16))
		A = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
		if A&2 != 0 {
			B = b + 6
		} else {
			B = af
		}
		ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
		C = base.I32_extend16_s(A)
		if C < 0 {
			l = ag
		} else {
			l = C >> 5
		}
		if d < l {
			D = d
		} else {
			D = l
		}
		E = 0
		if E <= d {
			q = D
		} else {
			q = E
		}
		F = B + q<<1
		if p == F {
		} else {
			G = l - q
			if k < G {
				H = k
			} else {
				H = G
			}
			I = 0
			if I <= k {
				r = H
			} else {
				r = I
			}
			if r <= 0 {
			} else {
				J = r << 1
				if J == 0 {
				} else {
					base.MemoryCopy(m, p, F, J)
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
		K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		L = 0
		*(*uint16)(unsafe.Add(a, uint32(K+k<<1+8))) = uint16(L)
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
		s = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
		if s < L {
			t = ah
		} else {
			t = s >> 5
		}
		g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		N = t - g
		if N < 16 {
			e = N
		} else {
			O = g + 14
			if uint32(t) <= uint32(O) {
				e = 15
			} else {
				ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
				if s&2 != 0 {
					P = c + 6
				} else {
					P = ai
				}
				aj = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1+P))))
				if aj&64512 == 55296 {
					Q = 14
				} else {
					Q = 15
				}
				e = Q
			}
		}
		u = K + 40
		ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
		R = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
		if R&2 != 0 {
			S = c + 6
		} else {
			S = ak
		}
		al = *(*int32)(unsafe.Add(a, uint32(c)+8))
		T = base.I32_extend16_s(R)
		if T < 0 {
			n = al
		} else {
			n = T >> 5
		}
		if g < n {
			U = g
		} else {
			U = n
		}
		V = 0
		if V <= g {
			v = U
		} else {
			v = V
		}
		W = S + v<<1
		if u == W {
		} else {
			X = n - v
			if e < X {
				Y = e
			} else {
				Y = X
			}
			Z = 0
			if Z <= e {
				w = Y
			} else {
				w = Z
			}
			if w <= 0 {
			} else {
				aa = w << 1
				if aa == 0 {
				} else {
					base.MemoryCopy(m, u, W, aa)
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
		am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		an = 0
		*(*uint16)(unsafe.Add(a, uint32(am+e<<1+40))) = uint16(an)
	} else {
	}
	m.G0 = h + 16
	return
}
func Fn24488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, c, L, k, N, O, l, P, Q, R, S, u, T, U, V, W int32
	var b, X, n, Y, f, v, w, Z, x, o, y, p, e, z, A, aa int32
	var B, ab, d, C, D, E, g, ac, h, F, ad, q, i, r, G, H int32
	var I, j, ae, J, af, s, ag, ah, ai, aj, ak, al, am, t, an, ao int32
	var ap, aq int32
	_, _, _, _, _, _, _ = N, af, ag, aj, al, an, ap
	K = m.G0
	c = K - 160
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < L {
		goto f
	}
	if l2 < 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	if l == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+20))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R <= l2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+24))
	V = m.T0[U].(func(*base.Module, int32, int32) int32)(m, u, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = V
	b = c + 96
	X = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	n = *(*int32)(unsafe.Add(a, uint32(c+92)))
	if n == 0 {
		goto g
	}
	f = Fn26959(m, n)
	a = m.M
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if f <= 1023 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	w = v | -32
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 1
j:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	y = o >> 5
	if o < 0 {
		goto k
	}
	p = y
l:
	e = p + 1
	z = 0
	if 64 <= p {
		goto m
	}
	d = c + 16
	C = o
	D = y
	E = x
n:
	if C < 0 {
		goto o
	}
	g = D
p:
	ac = m.G0
	h = ac - 16
	m.G0 = h
	if e < 0 {
		goto d
	}
	if e != 0 {
		goto q
	}
	F = 1
r:
	if F == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if q < 0 {
		goto s
	}
	i = q >> 5
t:
	if z < i {
		goto u
	}
	r = i
v:
	G = i - r
	if g < G {
		goto w
	}
	H = G
x:
	I = 0
	if I <= g {
		goto y
	}
	j = I
z:
	if j <= e {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	af = Fn26974(m, d, e, j, h+12)
	a = m.M
d:
	m.G0 = h + 16
	s = 0
	ag = Fn25594(m, l0, d, s, s, s)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if c+16 != d {
		goto C
	}
e:
	aj = Fn26714(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	m.G0 = c + 160
	return
f:
	k = 0
	N = Fn25594(m, l0, 9357320, k, k, k)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		goto c
	}
a:
	return
D:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	t = 0
	an = Fn25594(m, l0, 9357320, t, t, t)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn26714(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	al = Fn25592(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
g:
	Y = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(Y)
	goto j
h:
	w = v&31 | f<<5
	goto i
k:
	p = x
	goto l
m:
	A = Fn25472(m, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if A == 0 {
		goto D
	}
	B = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = A
	C = B
	D = B >> 5
	E = ab
	goto n
o:
	g = E
	goto p
q:
	F = d
	goto r
s:
	i = ad
	goto t
u:
	r = z
	goto v
w:
	H = g
	goto x
y:
	j = H
	goto z
A:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if q&2 != 0 {
		goto E
	}
	J = ae
F:
	Fn26466(m, r<<1+J, d, j)
	a = m.M
	goto B
E:
	J = c + 102
	goto F
C:
	Fn25474(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn24547(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, c, r, b, s, g, t, u, h, v, w, x, i, y, z int32
	var j, A, B, d, C, D, E, F, G, e, H, k, I, J, K, l int32
	var n, L, N, o, O, f, P, Q, R, S, T int32
	_, _, _, _ = t, v, y, J
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto c
	}
	c = Fn25472(m, 284)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	T = m.G0
	m.G0 = T + 32
	return c
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	b = Fn23052(m, c, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 23935776
	g = 96
	t = Fn26707(m, b+g, l0+g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 160
	v = Fn26707(m, b+h, l0+h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = x
	i = 232
	y = Fn25595(m, b+i, l0+i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = j
	A = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = B
	d = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if d != 0 {
		goto f
	}
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if G != 0 {
		goto h
	}
i:
	l = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if l <= 0 {
		goto b
	}
	n = Fn25472(m, l*12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = n
	N = *(*int32)(unsafe.Add(a, uint32(b)+268))
	o = N * 12
	if o == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	base.MemoryCopy(m, n, O, o)
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if f != 0 {
		goto j
	}
k:
	goto e
f:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	goto g
h:
	e = Fn25472(m, 68)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if e != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = e
	goto i
l:
	k = 4
	I = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	J = Fn26707(m, e+k, I+k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto m
j:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+16))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = R
	goto k
}
func Fn24630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var ah, bg, ai, n, bh, bi, v, w, x, aj, b, ak, c, d, al, bj int32
	var H, bk, y, am, an, o, ao, ap, bl, aq, I, bm, ar, bn, J, K int32
	var L, N, as, z, at, O, P, au, bo, A, bp, Q, av, aw, ax, bq int32
	var ay, br, az, aA, aB, aC, R, S, bs, T, aD, aE, bt, aF, B, e int32
	var i, r, aG, aH, f, aI, aJ, bu, aK, aL, bv, bw, bx, j, aM, s int32
	var aN, U, by, bz, C, bA, D, aO, aP, p, aQ, aR, bB, aS, V, bC int32
	var aT, bD, W, X, Y, Z, aU, E, aV, aa, ab, aW, bE, F, bF, ac int32
	var aX, aY, aZ, bG, a0, bH, a1, a2, a3, a4, ad, ae, bI, af, a5, a6 int32
	var bJ, a7, G, g, k, t, a8, a9, h, ba, bb, bK, bc, bd, bL, bM int32
	var bN, l, be, u, bf, ag, bO, q int32
	ah = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l9)))
	if ah < bg {
		q = ah
		goto a
	}
	if 1 < uint32(l1) {
		goto b
	}
	if 11 < uint32(l3) {
		goto b
	}
	if l4 <= 0 {
		goto b
	}
	if 86399999 < uint32(l6) {
		goto b
	}
	if uint32((l5-8)&255) < 249 {
		goto b
	}
	if l7 < l4 {
		goto b
	}
	ai = 31
	if uint32(ai-l8|(ai-l7)) < 4 {
		goto j
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l9))) = 1
	return -1
a:
	return q
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	if bh == 0 {
		q = n
		goto a
	}
	if l1 != 1 {
		q = n
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if l2 < bi {
		q = n
		goto a
	}
	v = 0
	w = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	x = int32(*(*int8)(unsafe.Add(a, uint32(l0)+84)))
	aj = base.B2i32(x < w)
	b = base.I32_extend8_s(l7)
	ak = base.I32_extend8_s(l8)
	c = base.I32_extend8_s(l4)
	d = base.I32_extend8_s(l5)
	al = v - n
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bj == 2 {
		goto k
	}
	H = v
l:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	y = int32(*(*int8)(unsafe.Add(a, uint32(l0)+70)))
	am = int32(*(*int8)(unsafe.Add(a, uint32(l0)+69)))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	o = l6 + H
	if 86400000 <= o {
		goto m
	}
	if 0 <= o {
		B = l3
		e = c
		i = d
		r = o
		goto g
	}
	aA = l3
	aB = c
	aC = d
	R = o
n:
	S = aB - 1
	bs = base.B2i32(base.I32_extend8_s(S) <= 0)
	if base.I32_extend8_s(S) <= 0 {
		goto o
	}
	T = S
p:
	aD = R + 86400000
	aE = aA - bs
	bt = base.I32_rem_s(base.I32_extend8_s(aC)+5, int32(7))
	aF = bt + 1
	if uint32(R) < 4208567296 {
		aA = aE
		aB = T
		aC = aF
		R = aD
		goto n
	}
	B = aE
	e = T
	i = aF
	r = aD
g:
	aG = base.I32_extend8_s(B)
	if aG < w {
		s = -1
		goto e
	}
	aH = 1
	if w < aG {
		s = aH
		goto e
	}
	if am < b {
		goto q
	}
	f = b
r:
	switch bk - 1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	default:
		j = 0
	}
c:
	aM = base.I32_extend8_s(e)
	if aM < j {
		goto w
	}
	if j < aM {
		s = aH
		goto e
	}
	if r < an {
		s = -1
		goto e
	}
	s = base.B2i32(an < r)
e:
	aN = s
x:
	U = base.B2i32(0 <= aN)
	if aj != U {
		goto y
	}
	ag = v
z:
	if U&base.B2i32(w <= x)&ag|aj&(U|ag) == 0 {
		q = n
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	q = bO + n
	goto a
k:
	H = al
	goto l
m:
	ao = 86400000
	ap = l6 + H - ao
	bl = base.I32_div_u_s(ap, ao)
	if bl&1 == 0 {
		goto A
	}
	J = l3
	K = c
	L = d
	N = o
B:
	if uint32(ap) < 86400000 {
		B = J
		e = K
		i = L
		r = N
		goto g
	}
	as = J
	z = K
	at = L
	O = N
C:
	P = 1
	au = 2
	bo = base.B2i32(b < base.I32_extend8_s(z+P))
	if b < base.I32_extend8_s(z+P) {
		goto D
	}
	A = z + au
E:
	bp = base.B2i32(b < base.I32_extend8_s(A))
	if b < base.I32_extend8_s(A) {
		goto F
	}
	Q = A
G:
	av = as + bo + bp
	aw = O - 172800000
	ax = 7
	bq = base.I32_rem_s(base.I32_extend8_s(at), ax)
	ay = 1
	br = base.I32_rem_s(base.I32_extend8_s(bq+ay), ax)
	az = br + ay
	if 259199999 < O {
		as = av
		z = Q
		at = az
		O = aw
		goto C
	}
	B = av
	e = Q
	i = az
	r = aw
	goto g
A:
	aq = 1
	I = c + aq
	bm = base.B2i32(b < base.I32_extend8_s(I))
	if b < base.I32_extend8_s(I) {
		goto H
	}
	ar = I
I:
	bn = base.I32_rem_s(d, int32(7))
	J = l3 + bm
	K = ar
	L = bn + 1
	N = o - 86400000
	goto B
H:
	ar = aq
	goto I
D:
	A = au
	goto E
F:
	Q = P
	goto G
o:
	T = ak
	goto p
q:
	f = am
	goto r
v:
	bx = base.I32_rem_s(base.I32_extend8_s(i)+(f-y)-base.I32_extend8_s(e)+49, int32(7))
	j = f - bx
	goto c
u:
	bw = base.I32_rem_s(base.I32_extend8_s(e)+(y-(f+base.I32_extend8_s(i)))+49, int32(7))
	j = bw + f
	goto c
t:
	aI = f * 7
	if 0 < f {
		goto J
	}
	aK = 7
	aL = b + aK
	bv = base.I32_rem_s(aL+base.I32_extend8_s(i)-(y+base.I32_extend8_s(e)), aK)
	j = aL + aI - bv
	goto c
s:
	j = f
	goto c
J:
	aJ = 7
	bu = base.I32_rem_s(base.I32_extend8_s(e)+(y+base.I32_extend8_s(i^-1))+aJ, aJ)
	j = aI + bu - 6
	goto c
w:
	aN = -1
	goto x
y:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	switch by {
	case 0:
		goto K
	default:
		C = v
	case 2:
		goto L
	}
i:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	D = int32(*(*int8)(unsafe.Add(a, uint32(l0)+86)))
	aO = int32(*(*int8)(unsafe.Add(a, uint32(l0)+85)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	p = l6 + C
	if 86400000 <= p {
		goto M
	}
	if 0 <= p {
		G = l3
		g = c
		k = d
		t = p
		goto h
	}
	a2 = l3
	a3 = c
	a4 = d
	ad = p
N:
	ae = a3 - 1
	bI = base.B2i32(base.I32_extend8_s(ae) <= 0)
	if base.I32_extend8_s(ae) <= 0 {
		goto O
	}
	af = ae
P:
	a5 = ad + 86400000
	a6 = a2 - bI
	bJ = base.I32_rem_s(base.I32_extend8_s(a4)+5, int32(7))
	a7 = bJ + 1
	if uint32(ad) < 4208567296 {
		a2 = a6
		a3 = af
		a4 = a7
		ad = a5
		goto N
	}
	G = a6
	g = af
	k = a7
	t = a5
h:
	a8 = base.I32_extend8_s(G)
	if a8 < x {
		u = -1
		goto f
	}
	a9 = 1
	if x < a8 {
		u = a9
		goto f
	}
	if aO < b {
		goto Q
	}
	h = b
R:
	switch bA - 1 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	default:
		l = 0
	}
d:
	be = base.I32_extend8_s(g)
	if be < l {
		goto W
	}
	if l < be {
		u = a9
		goto f
	}
	if t < aP {
		u = -1
		goto f
	}
	u = base.B2i32(aP < t)
f:
	bf = u
X:
	ag = int32(uint32(bf) >> 31)
	goto z
L:
	C = al
	goto i
K:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	C = bz
	goto i
M:
	aQ = 86400000
	aR = l6 + C - aQ
	bB = base.I32_div_u_s(aR, aQ)
	if bB&1 == 0 {
		goto Y
	}
	W = l3
	X = c
	Y = d
	Z = p
Z:
	if uint32(aR) < 86400000 {
		G = W
		g = X
		k = Y
		t = Z
		goto h
	}
	aU = W
	E = X
	aV = Y
	aa = Z
aa:
	ab = 1
	aW = 2
	bE = base.B2i32(b < base.I32_extend8_s(E+ab))
	if b < base.I32_extend8_s(E+ab) {
		goto ab
	}
	F = E + aW
ac:
	bF = base.B2i32(b < base.I32_extend8_s(F))
	if b < base.I32_extend8_s(F) {
		goto ad
	}
	ac = F
ae:
	aX = aU + bE + bF
	aY = aa - 172800000
	aZ = 7
	bG = base.I32_rem_s(base.I32_extend8_s(aV), aZ)
	a0 = 1
	bH = base.I32_rem_s(base.I32_extend8_s(bG+a0), aZ)
	a1 = bH + a0
	if 259199999 < aa {
		aU = aX
		E = ac
		aV = a1
		aa = aY
		goto aa
	}
	G = aX
	g = ac
	k = a1
	t = aY
	goto h
Y:
	aS = 1
	V = c + aS
	bC = base.B2i32(b < base.I32_extend8_s(V))
	if b < base.I32_extend8_s(V) {
		goto af
	}
	aT = V
ag:
	bD = base.I32_rem_s(d, int32(7))
	W = l3 + bC
	X = aT
	Y = bD + 1
	Z = p - 86400000
	goto Z
af:
	aT = aS
	goto ag
ab:
	F = aW
	goto ac
ad:
	ac = ab
	goto ae
O:
	af = ak
	goto P
Q:
	h = aO
	goto R
V:
	bN = base.I32_rem_s(base.I32_extend8_s(k)+(h-D)-base.I32_extend8_s(g)+49, int32(7))
	l = h - bN
	goto d
U:
	bM = base.I32_rem_s(base.I32_extend8_s(g)+(D-(h+base.I32_extend8_s(k)))+49, int32(7))
	l = bM + h
	goto d
T:
	ba = h * 7
	if 0 < h {
		goto ah
	}
	bc = 7
	bd = b + bc
	bL = base.I32_rem_s(bd+base.I32_extend8_s(k)-(D+base.I32_extend8_s(g)), bc)
	l = bd + ba - bL
	goto d
S:
	l = h
	goto d
ah:
	bb = 7
	bK = base.I32_rem_s(base.I32_extend8_s(g)+(D+base.I32_extend8_s(k^-1))+bb, bb)
	l = ba + bK - 6
	goto d
W:
	bf = -1
	goto X
}
func Fn25164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, f, g, y, z, h, A, i, j, B, C, D int32
	var E, F, k, G, l, n, H, I, J, o, p, K, L, N, q, O int32
	var r, s, P, Q, t, R, S, T, c, d, e, U, V, W, X int32
	_, _, _, _, _ = v, B, H, P, R
	u = m.G0
	b = u - 16
	m.G0 = b
	v = Fn26720(m, l3, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if f < 0 {
		goto d
	}
	g = f >> 5
e:
	if g == 0 {
		goto f
	}
g:
	D = 45
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(D)
	E = Fn26695(m, l3, b+10, 0, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if l < k {
		goto h
	}
	n = l >> 5
i:
	H = Fn26753(m, E, l1, k, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if o < 0 {
		goto j
	}
	p = o >> 5
k:
	if p != 0 {
		goto l
	}
m:
	t = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(t)
	R = Fn26695(m, l3, b+14, t, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	c = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if c < 0 {
		goto n
	}
	d = c >> 5
o:
	e = d - 1
	if e != 0 {
		goto c
	}
	if c&1 == 0 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if U&1 != 0 {
		goto p
	}
b:
	m.G0 = b + 16
	return
a:
	return
d:
	g = x
	goto e
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if y&1 != 0 {
		goto q
	}
r:
	h = 0
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if i < h {
		goto s
	}
	j = i >> 5
t:
	B = Fn26711(m, l3, h, j, 23945314, 0, 3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto g
q:
	z = 2
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(z)
	goto r
s:
	j = A
	goto t
h:
	n = G
	goto i
j:
	p = J
	goto k
l:
	K = 47
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(K)
	L = Fn26695(m, l3, b+12, 0, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = 0
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if r < q {
		goto u
	}
	s = r >> 5
v:
	P = Fn26753(m, L, l2, q, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto m
u:
	s = O
	goto v
c:
	if d == 0 {
		goto b
	}
	if d <= 1024 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = e
	X = c | 65504
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(X)
	goto b
n:
	d = T
	goto o
p:
	V = 2
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(V)
	goto b
w:
	W = c&31 | e<<5
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(W)
	goto b
}
func Fn25257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, y, z, b, k, A, f, l, B, n, C, g, o, D, p, E int32
	var c, q, e, h, r, F, i, s, G, t, H, j, u, I, v, J int32
	var w, d, K, L, N, O int32
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < 0 {
		goto c
	}
	z = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	b = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if l4 <= b {
		goto a
	}
	k = l2 + 6
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if f < 0 {
		goto d
	}
	l = f >> 5
e:
	if uint32(b) < uint32(l) {
		goto f
	}
	g = 65535
g:
	o = 1
	D = Fn26114(m, g, o)
	a = m.M
	if int32(uint32(D)>>24)&o == 0 {
		goto a
	}
	p = 1
	E = Fn26114(m, g, p)
	a = m.M
	if int32(uint32(E)>>25)&p == 0 {
		goto a
	}
	if l4 < b {
		goto h
	}
	c = l4
i:
	if c == b+1 {
		goto j
	}
	q = 1
	e = q
	h = b<<(uint(q)%32) + 2
k:
	r = e + b
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if i < 0 {
		goto l
	}
	s = i >> 5
m:
	if uint32(r) < uint32(s) {
		goto n
	}
	j = 65535
o:
	if e == 0 {
		goto p
	}
q:
	v = 1
	J = Fn26114(m, j, v)
	a = m.M
	if int32(uint32(J)>>25)&v == 0 {
		d = r
		goto b
	}
	w = e + 1
	if b-c+w != 0 {
		e = w
		h = h + 2
		goto k
	}
	d = c
b:
	if d == b {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = d
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.T0[L].(func(*base.Module, int32, int32, int32, int32))(m, l2, b, d, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto r
	}
a:
	O = m.G0
	m.G0 = O + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = A
	goto e
f:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if f&2 != 0 {
		goto s
	}
	n = B
t:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1+n))))
	g = C
	goto g
s:
	n = k
	goto t
h:
	c = b
	goto i
j:
	d = c
	goto b
l:
	s = F
	goto m
n:
	G = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if i&2 != 0 {
		goto u
	}
	t = G
v:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(t+h))))
	j = H
	goto o
u:
	t = k
	goto v
p:
	u = 1
	I = Fn26114(m, j, u)
	a = m.M
	if int32(uint32(I)>>24)&u == 0 {
		goto a
	}
	goto q
r:
	return
}
func Fn25571(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, p, g, h, q, i, j, r, s, t, u, v, w, x, y int32
	var z, A, d, B, C, D, E, F, k, l, n, e, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, o, T, U, V, W, X, Y, Z int32
	var c int32
	_, _, _, _, _ = u, L, P, U, W
	f = m.G0
	b = f + -64
	m.G0 = b
	p = Fn28015(m, 8454427, l1)
	a = m.M
	if p != 0 {
		goto h
	}
i:
	j = Fn26705(m, b, l1, -1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn26722(m, l2, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn26714(m, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = s
c:
	m.G0 = b - -64
	return c
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if w != 513 {
		goto d
	}
	Fn25562(m, l0+44, 8448488, 0, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if y&1 != 0 {
		goto d
	}
	z = Fn25566(m, l0, 0, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
	goto c
h:
	g = 95
	h = Fn28014(m, l1, g)
	a = m.M
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if q == g {
		goto k
	}
	i = 0
l:
	if i == 0 {
		goto j
	}
	goto i
k:
	i = h
	goto l
a:
	return 0
d:
	d = l0 + 44
	Fn25562(m, d, 8551572, 0, l1, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if C&1 == 0 {
		goto b
	}
	Fn25606(m, b, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	switch E {
	case 0:
		n = 9357320
		goto e
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Y = Fn25566(m, l0, 0, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = Y
	goto c
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if G != 513 {
		goto g
	}
	Fn25562(m, d, 8448488, 0, e, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if I&1 != 0 {
		goto g
	}
	J = Fn25566(m, l0, 0, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn25590(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = J
	goto c
e:
	e = n
	goto f
m:
	n = f + -45
	goto e
n:
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if k != 0 {
		goto o
	}
	l = 9357320
p:
	e = l
	goto f
o:
	l = k
	goto p
g:
	Fn25562(m, d, 8551572, 0, e, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn25590(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if R&1 == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if S != 768 {
		goto b
	}
	o = Fn26705(m, b, l1, -1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn26708(m, l2, o, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn26714(m, o)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, c, w, x, d, y, z, g, A, k, l, B, n, o, h, p int32
	var q, b, C, e, D, i, j, r, s, f, t, u int32
	if 65536 <= l1 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+200)))
	switch w {
	case 0:
		goto f
	case 1:
		goto g
	default:
		u = -1
	}
h:
	return u
a:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if q == 0 {
		goto i
	}
	b = 0
	C = m.G0
	e = C - 16
	m.G0 = e
	D = Fn26248(m, q, l1, b, b, b, b, e+12, l3, 1)
	a = m.M
	if D < 2 {
		f = b
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = int32(uint32(i)>>24) & 31
	if 3 < uint32(j) {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = i & 16777215
	r = 0
	if i < r {
		goto j
	}
	s = r - j
k:
	f = s
b:
	m.G0 = e + 16
	t = f >> 31
	u = f ^ t - t
	goto h
d:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+201)))
	if v&1 == 0 {
		goto a
	}
	goto e
g:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	k = 2
	l = 1
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c+l1>>10<<(uint(l)%32)))))
	n = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(l1)>>(uint(k)%32))&252+B<<(uint(k)%32))))
	o = l1 & 15
	h = int32(*(*uint16)(unsafe.Add(a, uint32(A+n<<5&2097120+o<<(uint(l)%32)))))
	if int32(uint32(n)>>(uint(o)%32))&65536 == 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	if uint32(h) < 256 {
		goto n
	}
	p = 2
o:
	return p
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	d = 1
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c+l1>>10<<(uint(d)%32)))))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(l1)>>3)&126+y<<(uint(d)%32)))))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(x+l1&15<<(uint(d)%32)+z<<(uint(d)%32)))))
	if l3 != 0 {
		goto p
	}
	if uint32(g&65535) < 3072 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g & 255
	return 1
p:
	if 2047 < uint32(g&65535) {
		goto q
	}
	goto a
l:
	if l3 != 0 {
		goto c
	}
	if uint32(l1-57344) < 6400 {
		goto c
	}
	if 131071 < uint32(l1-983040) {
		goto a
	}
c:
	if h == 0 {
		goto a
	}
	goto m
n:
	p = 1
	goto o
i:
	return 0
j:
	s = j
	goto k
}
func Fn26385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, f, g, K, o, h, e, i, j, c, s, t, u, L, v, k int32
	var d, w, N, O, x, y, P, z, p, b, Q, R, S, T, U, l int32
	var V, A, W, B, C, q, D, E, X, r, F, G, Y, H, Z, I int32
	var aa, n int32
	_ = K
	J = m.G0
	f = J - 16
	m.G0 = f
	g = l3 - l2
	K = base.B2i32(g < 8)
	if g < 8 {
		goto e
	}
	o = 7
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	if g < 8 {
		goto g
	}
	h = l3 - 7
h:
	e = f + 12
	if l1&192 != 128 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i <= 0 {
		goto a
	}
	j = i - 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(h+j))))
	if uint32((c+62)&255) <= 50 {
		goto i
	}
	if j <= 0 {
		goto a
	}
	if -65 < base.I32_extend8_s(c) {
		goto a
	}
	v = l1 & 63
	k = i - 2
	d = int32(*(*uint8)(unsafe.Add(a, uint32(h+k))))
	if uint32((d+32)&255) <= 20 {
		goto j
	}
	if k <= 0 {
		goto a
	}
	if -65 < base.I32_extend8_s(d) {
		goto a
	}
	x = i - 3
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h+x))))
	if 4 < uint32((y+16)&255) {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>4))+uint32(_consts[157]))))
	z = y & 7
	if int32(uint32(P)>>(uint(z)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	p = d<<12&258048 | z<<18 | (c<<6&4032 | v)
d:
	b = p
b:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(b) <= 65535 {
		goto k
	}
	if uint32(b) <= 1114111 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = aa - 1
c:
	m.G0 = f + 16
	return o - Q | n<<3
e:
	o = g
	goto f
g:
	h = l2
	goto h
m:
	p = -1
	goto d
a:
	goto m
i:
	if uint32(c) <= 223 {
		goto n
	}
	if uint32(c) <= 239 {
		goto o
	}
	t = c & 7
	u = int32(uint32(l1)>>4)&11 + 24330649
p:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if int32(uint32(L)>>(uint(t)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	b = -1
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	b = l1&63 | c<<6 - 12288
	goto b
o:
	s = 5
	t = int32(uint32(l1)>>(uint(s)%32)) & s
	u = c&15 + 9211293
	goto p
j:
	if uint32(d) <= 239 {
		goto q
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>4))+uint32(_consts[157]))))
	if int32(uint32(O)>>(uint(d&7)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	b = -1
	goto b
q:
	w = d & 15
	N = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[158]))))
	if int32(uint32(N)>>(uint(int32(uint32(c)>>5))%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	p = c<<6&4032 | w<<12 | v
	goto d
k:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R+int32(uint32(b)>>5)&134217726))))
	n = S + b&63
	goto c
l:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if T <= b {
		goto r
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if V != 0 {
		goto s
	}
	A = 2040
t:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l+int32(uint32(b)>>13)&524286+A))))
	B = int32(*(*int16)(unsafe.Add(a, uint32(l+int32(uint32(b)>>8)&62+W<<1))))
	C = B & 65535
	q = int32(uint32(b) >> 4)
	D = q & 31
	if 0 <= B {
		goto u
	}
	r = 1
	F = 2
	G = l + C&32767<<(uint(r)%32) + q&24<<(uint(r)%32) + int32(uint32(D)>>(uint(F)%32))&6
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	H = q & 7 << (uint(r) % 32)
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(G+H)+2)))
	I = Y<<(uint(H+F)%32)&196608 | Z
v:
	n = I + b&15
	goto c
r:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = U - 2
	goto c
s:
	A = 128
	goto t
u:
	E = 1
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l+D<<(uint(E)%32)+C<<(uint(E)%32)))))
	I = X
	goto v
}
func Fn26411(m *base.Module) int32 {
	a := m.M
	var b, x, c, d, y, e, f, z, g, h, A, i, j, B, k, l int32
	var C, n, o, D, p, q, E, r, s, F, t, u, G, v, w, H int32
	b = *(*int32)(unsafe.Add(a, _consts[159]))
	if b != 0 {
		goto c
	}
d:
	c = 0
	*(*int32)(unsafe.Add(a, _consts[160])) = c
	d = *(*int32)(unsafe.Add(a, _consts[161]))
	if d == c {
		goto a
	}
	Fn26423(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(a, _consts[161])) = e
	f = *(*int32)(unsafe.Add(a, _consts[163]))
	if f == e {
		goto a
	}
	Fn26423(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(a, _consts[163])) = g
	h = *(*int32)(unsafe.Add(a, _consts[164]))
	if h == g {
		goto a
	}
	Fn26423(m, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	i = 0
	*(*int32)(unsafe.Add(a, _consts[164])) = i
	j = *(*int32)(unsafe.Add(a, _consts[165]))
	if j == i {
		goto a
	}
	Fn26423(m, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, _consts[165])) = k
	l = *(*int32)(unsafe.Add(a, _consts[166]))
	if l == k {
		goto a
	}
	Fn26423(m, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	n = 0
	*(*int32)(unsafe.Add(a, _consts[166])) = n
	o = *(*int32)(unsafe.Add(a, _consts[167]))
	if o == n {
		goto a
	}
	Fn26423(m, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	p = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = p
	q = *(*int32)(unsafe.Add(a, _consts[168]))
	if q == p {
		goto a
	}
	Fn26423(m, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	r = 0
	*(*int32)(unsafe.Add(a, _consts[168])) = r
	s = *(*int32)(unsafe.Add(a, _consts[169]))
	if s == r {
		goto a
	}
	Fn26423(m, s)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	t = 0
	*(*int32)(unsafe.Add(a, _consts[169])) = t
	u = *(*int32)(unsafe.Add(a, _consts[170]))
	if u == t {
		goto a
	}
	Fn26423(m, u)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	v = 0
	*(*int32)(unsafe.Add(a, _consts[170])) = v
	w = *(*int32)(unsafe.Add(a, _consts[171]))
	if w == v {
		goto a
	}
	Fn26423(m, w)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[171])) = 0
a:
	*(*int32)(unsafe.Add(a, _consts[162])) = 0
	return 1
c:
	Fn26438(m, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, _consts[159])) = 0
		goto d
	}
b:
	return 0
}
func Fn26644(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, A, p, q, k, h, r, c, s, d, t, b, e, u, v, i int32
	var f, w, B, g, j, l, C, D, E, F, G, H, I, x, y, z int32
	var J, K, n int32
	_ = H
	o = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if A != 0 {
		goto h
	}
	J = Fn26645(m, l0, l1, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	n = J
f:
	return n
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if p <= 0 {
		n = l1
		goto f
	}
	q = p
	k = o
	h = o
i:
	r = 1
	c = h + r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(s+h<<(uint(r)%32)))))
	if d&64512 != 55296 {
		b = d
		e = c
		goto d
	}
	if c == q {
		b = d
		e = c
		goto d
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<1))))
	if t&64512 != 56320 {
		b = d
		e = c
		goto d
	}
	b = d<<10 + t - 56613888
	e = h + 2
d:
	if l2 != 0 {
		goto j
	}
	u = 0
	if b < 32 {
		goto k
	}
	if uint32(b) < 127 {
		i = u
		goto e
	}
	if uint32(b) < 160 {
		goto l
	}
	if uint32(b) < 55296 {
		i = u
		goto e
	}
	v = 65534
	if b&v == v {
		goto m
	}
	if uint32(b) < 57344 {
		goto n
	}
	if uint32(b-64976) < 32 {
		i = 1
		goto e
	}
	i = base.B2i32(1114111 < uint32(b))
e:
	f = i
b:
	w = f
o:
	if w != 0 {
		goto p
	}
	H = Fn26725(m, l1, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	if b == 92 {
		goto q
	}
	x = 0
r:
	y = x
s:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e < z {
		q = z
		k = y
		h = e
		goto i
	}
	n = l1
	goto f
j:
	w = base.B2i32(uint32(b-127) < 4294967201)
	goto o
k:
	f = 1
	goto b
l:
	f = 1
	goto b
m:
	f = 1
	goto b
n:
	f = 1
	goto b
p:
	if k&-2147483647 != 1 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if g < 0 {
		goto t
	}
	j = g >> 5
u:
	l = j - 1
	if l != 0 {
		goto g
	}
	if g&1 == 0 {
		goto g
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if C&1 != 0 {
		goto v
	}
a:
	Fn27029(m, l1, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	y = 0
	goto s
g:
	if j == 0 {
		goto a
	}
	if j <= 1024 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	F = g | 65504
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(F)
	goto a
t:
	j = B
	goto u
v:
	D = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(D)
	goto a
w:
	E = g&31 | l<<5
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(E)
	goto a
c:
	return 0
q:
	x = k + 1
	goto r
}
func Fn26734(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var z, o, p, d, l, q, g, A, e, a, r, B, s, t, h, C int32
	var u, j, v, w, n, i, x, k, D, E, y, f, c int32
	z = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	o = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	p = base.I32_extend16_s(o)
	if p < 0 {
		goto d
	}
	d = p >> 5
e:
	if l1 < d {
		goto f
	}
	l = d
g:
	q = 0
	if q <= l1 {
		goto h
	}
	g = q
i:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if o&2 != 0 {
		goto j
	}
	e = A
k:
	if 0 < l2 {
		goto l
	}
	if l2 == 0 {
		c = g
		goto a
	}
	if g <= 0 {
		c = g
		goto a
	}
	n = 0 - l2
	i = l
m:
	x = 1
	k = i - x
	D = int32(*(*uint16)(unsafe.Add(b, uint32(e+k<<(uint(x)%32)))))
	if D&64512 != 56320 {
		goto n
	}
	if uint32(i) < 2 {
		f = k
		goto b
	}
	E = int32(*(*uint16)(unsafe.Add(b, uint32(e+i<<1-4))))
	if E&64512 == 55296 {
		goto o
	}
	y = k
p:
	f = y
b:
	if n < 2 {
		c = f
		goto a
	}
	if 0 < f {
		n = n - 1
		i = f
		goto m
	}
	c = f
a:
	return c
d:
	d = z
	goto e
f:
	l = l1
	goto g
h:
	g = l
	goto i
j:
	e = l0 + 6
	goto k
l:
	a = g
	r = l2 + 1
q:
	if a < d {
		goto r
	}
	if 0 <= d {
		c = a
		goto a
	}
	s = int32(*(*uint16)(unsafe.Add(b, uint32(e+a<<1))))
	if s == 0 {
		c = a
		goto a
	}
	t = s
s:
	h = a + 1
	if t&64512 != 55296 {
		j = h
		goto c
	}
	if h == d {
		j = h
		goto c
	}
	C = int32(*(*uint16)(unsafe.Add(b, uint32(e+h<<1))))
	if C&64512 == 56320 {
		goto t
	}
	u = h
u:
	j = u
c:
	v = 1
	w = r - v
	if v < w {
		a = j
		r = w
		goto q
	}
	c = j
	goto a
r:
	B = int32(*(*uint16)(unsafe.Add(b, uint32(e+a<<1))))
	t = B
	goto s
t:
	u = a + 2
	goto u
n:
	f = k
	goto b
o:
	y = i - 2
	goto p
}
func Fn26795(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, o, f, g, h, p, i, j, q, r, k, s, c, l, t, n int32
	var u, v, w, x, y, b, z, d int32
	if 55296 <= uint32(l1) {
		goto c
	}
	c = 1
	l = int32(uint32(l1)>>4) & 268435454
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[172]))))
	n = l1 & 31
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<3+n<<(uint(c)%32))+uint32(_consts[172]))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[174]))))
	if v&c != 0 {
		d = c
		goto b
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[175]))))
	b = w<<2 + n
a:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[175]))))
	d = base.B2i32(z&31 == 9)
b:
	return d
d:
	if 1114111 < uint32(l1) {
		b = 4756
		goto a
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[176]))))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+x<<1)+uint32(_consts[175]))))
	b = l1&31 + y<<2
	goto a
c:
	if uint32(l1) <= 65535 {
		goto e
	}
	if 1114111 < uint32(l1) {
		i = 6052
		goto f
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[173]))))
	f = o
	g = int32(uint32(l1)>>5) & 63
g:
	h = 1
	p = int32(*(*uint16)(unsafe.Add(a, uint32(g<<(uint(h)%32)+f<<(uint(h)%32))+uint32(_consts[172]))))
	i = l1&31 + p<<2
f:
	j = 1
	q = int32(*(*uint16)(unsafe.Add(a, uint32(i<<(uint(j)%32))+uint32(_consts[172]))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[174]))))
	if r&j != 0 {
		d = 1
		goto b
	}
	if 65535 < uint32(l1) {
		goto d
	}
	if uint32(l1) < 56320 {
		goto h
	}
	k = 0
i:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+k)+uint32(_consts[175]))))
	b = l1&31 + s<<2
	goto a
e:
	if uint32(l1) < 56320 {
		goto j
	}
	e = 0
k:
	f = int32(uint32(l1) >> 5)
	g = e
	goto g
j:
	e = 320
	goto k
h:
	k = 640
	goto i
}
func Fn27021(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, G, j, d, q, H, I, J, K, g, k, b, l, r, L, N int32
	var e, O, h, s, t, u, P, v, Q, w, x, n, o, p, c, y int32
	var R, S, z, A, B, C, D int32
	var i, E, F int64
	_, _ = J, R
	f = 0
	G = *(*int32)(unsafe.Add(a, uint32(l5)))
	if G <= f {
		goto e
	}
	D = f
f:
	return D
e:
	if l4 < 0 {
		goto c
	}
	if l2 < l1 {
		goto c
	}
	j = 0
	if base.B2i32(l3 == j)&base.B2i32(l4 != j) == j {
		goto g
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	return 0
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	i = int64(*(*int32)(unsafe.Add(a, uint32(l0)+80)))
	if l1 < i {
		goto h
	}
	E = i
i:
	if 0 <= l1 {
		goto j
	}
	q = 0
k:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+64))
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, d, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l2 < i {
		goto l
	}
	F = i
m:
	if 0 <= l2 {
		goto n
	}
	k = 0
o:
	if k <= g {
		goto p
	}
	b = f
	l = g
	r = g
q:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+24))
	e = m.T0[N].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if uint32(e) < 65536 {
		goto r
	}
	h = 2
s:
	s = h + b
	if s <= l4 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 15
	n = s
	o = l + h
	p = r
u:
	if o < k {
		b = n
		l = o
		r = p
		goto q
	}
	c = n
	y = p
v:
	R = Fn27020(m, l0, base.I64_extend_i32_s(y), 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if l5 == 0 {
		goto a
	}
	if c < 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < z {
		goto a
	}
	if c < l4 {
		goto w
	}
	if l4 == c {
		goto x
	}
	B = 15
y:
	C = B
z:
	*(*int32)(unsafe.Add(a, uint32(l5))) = C
a:
	D = c
	goto f
h:
	E = l1
	goto i
j:
	q = base.I32_wrap_i64(E)
	goto k
b:
	return 0
l:
	F = l2
	goto m
n:
	k = base.I32_wrap_i64(F)
	goto o
p:
	c = f
	y = g
	goto v
d:
	x = l + h
	n = w
	o = x
	p = x
	goto u
r:
	h = 1
	goto s
t:
	if !(uint32(e) <= 65535) {
		u = l3 + b<<1
		P = int32(uint32(e)>>10) - 10304
		*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(P)
		v = 2
		Q = e&1023 | 56320
		*(*uint16)(unsafe.Add(a, uint32(u+v))) = uint16(Q)
		w = b + v
		goto d
	}
	t = 1
	*(*uint16)(unsafe.Add(a, uint32(l3+b<<(uint(t)%32)))) = uint16(e)
	w = b + t
	goto d
w:
	A = 0
	*(*uint16)(unsafe.Add(a, uint32(l3+c<<1))) = uint16(A)
	if z == -124 {
		C = A
		goto z
	}
	goto a
x:
	B = -124
	goto y
}
func Fn27227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var O, b, s, l, P, Q, R, n, t, u, S, v, o, T, e, U int32
	var V, f, p, g, i, j, w, x, y, h, k, z, A, B, W, C int32
	var X, q, r, D, Y, E, F, Z, c, G, aa, ab, ac, d int32
	var H, I, J, K, ad, ae, L, af, N int64
	_ = U
	O = m.G0
	b = O - 288
	m.G0 = b
	if l0 == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+512))
	if s != -1 {
		n = s
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if l == -1 {
		goto i
	}
	if l1 == 0 {
		n = l
		goto b
	}
	Q = Fn27245(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if Q == 0 {
		n = l
		goto b
	}
	d = 1
a:
	m.G0 = b + 288
	return d
h:
	d = -1
	goto a
b:
	if l1 != 0 {
		goto j
	}
	t = 4098
k:
	if l2 != 0 {
		goto l
	}
	u = 4097
m:
	H = l3 + 1
n:
	if l1|l2 == 0 {
		goto o
	}
	S = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+286)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = n
	*(*uint16)(unsafe.Add(a, uint32(b)+284)) = uint16(u)
	if uint64(H) <= 1 {
		goto p
	}
	v = 16
	o = b + v
	T = m.G0
	e = T - v
	m.G0 = e
	if o != 0 {
		goto q
	}
r:
	m.G0 = e + 16
	ad = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+16))
	L = ad + ae*1000000
	if l3 <= L {
		f = 0
		goto d
	}
	af = base.I64_div_s(l3-L, int64(1000))
	f = base.I32_wrap_i64(af)
d:
	p = b + 280
	g = 1
	i = p
	j = 1
s:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 <= w {
		goto t
	}
	if uint32(j) < uint32(g) {
		goto e
	}
u:
	Z = Fn12033(m, p, g, f)
	a = m.M
	c = Z
f:
	G = *(*int32)(unsafe.Add(a, _consts[47]))
	if base.B2i32(c < 0)&base.B2i32(G == 27) != 0 {
		goto n
	}
	if 0 <= c {
		d = c
		goto a
	}
	aa = Fn27384(m, G, b+16, 256)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(b))) = 8489703
	Fn27228(m, l0, 8576552, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	d = c
	goto a
i:
	Fn27228(m, l0, 8484572, 0)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		d = -1
		goto a
	}
c:
	return 0
j:
	t = 4099
	goto k
l:
	u = t
	goto m
o:
	d = 0
	goto a
p:
	if base.I32_wrap_i64(H)-1 != 0 {
		f = -1
		goto d
	}
	f = 0
	goto d
q:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	U = Fn27780(m, 0, 1000, e+8)
	a = m.M
	I = *(*int64)(unsafe.Add(a, uint32(e)+8))
	J = 1000000000
	K = base.I64_div_u_s(I, J)
	*(*int64)(unsafe.Add(a, uint32(o))) = K
	V = base.I32_div_u_s(base.I32_wrap_i64(I-K*J), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = base.I64_extend_i32_u(V)
	goto r
e:
	i = i + 8
	j = j + 1
	goto s
g:
	if x == y {
		goto u
	}
	h = Fn28044(m, 8)
	a = m.M
	if h != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = 48
	c = -1
	goto f
t:
	x = Fn12040(m, w)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(g) <= uint32(j) {
		goto g
	}
	if x != y {
		goto g
	}
	goto e
v:
	k = 0
	z = g
w:
	A = k + h
	N = *(*int64)(unsafe.Add(a, uint32(p+k)))
	*(*int64)(unsafe.Add(a, uint32(A))) = N
	B = base.I32_wrap_i64(N)
	if 0 <= B {
		goto x
	}
y:
	C = z - 1
	if C != 0 {
		k = k + 8
		z = C
		goto w
	}
	X = Fn12033(m, h, g, f)
	a = m.M
	q = h + 6
	r = b + 286
	D = 1
z:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(Y)
	E = 8
	F = D - 1
	if F != 0 {
		q = q + E
		r = r + E
		D = F
		goto z
	}
	Fn28045(m, h)
	a = m.M
	c = X
	goto f
x:
	W = Fn12040(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = W
	goto y
}
func Fn27412(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.M
	var ct, I, J, E, cu, K, cv, L, N, cw, O, P, cx, o, A, j int32
	var Z, a, aa, ab, f, ac, ad, s, ae, af, ag, ah, ai, aj, ak, al int32
	var am, t, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, cy, F, cz, Q, cA, R, cB, S int32
	var cC, p, B, k, aJ, b, aK, aL, g, aM, aN, u, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, v, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, cD, G, cE, T int32
	var cF, U, cG, V, cH, q, C, l, bj, c, bk, bl, h, bm, bn, w int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, x, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var cI, H, cJ, W, cK, X, cL, Y, cM, r, D, n, bT, d, bU, bV int32
	var i, bW, bX, y, bY, bZ, b0, b1, b2, b3, b4, b5, b6, z, b7, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var cp, cq, cr, cs int32
	ct = *(*int32)(unsafe.Add(e, uint32(l2)))
	I = *(*int32)(unsafe.Add(e, uint32(l1)+12))
	J = 8
	E = 255
	cu = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(I)>>(uint(J)%32))&E)+uint32(_consts[177]))))
	K = *(*int32)(unsafe.Add(e, uint32(l1)))
	cv = int32(*(*uint8)(unsafe.Add(e, uint32(K&E)+uint32(_consts[177]))))
	L = *(*int32)(unsafe.Add(e, uint32(l1)+8))
	N = 16
	cw = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(L)>>(uint(N)%32))&E)+uint32(_consts[177]))))
	O = *(*int32)(unsafe.Add(e, uint32(l1)+4))
	P = 24
	cx = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(O)>>(uint(P)%32)))+uint32(_consts[177]))))
	o = cu<<(uint(J)%32) | cv | cw<<(uint(N)%32) | cx<<(uint(P)%32)
	A = int32(uint32(o) >> (uint(P) % 32))
	j = 1
	Z = A << (uint(j) % 32)
	a = 27
	aa = Z ^ o>>31&a
	ab = aa ^ A
	f = 7
	ac = ab << (uint(j) % 32)
	ad = int32(uint32(base.I32_extend8_s(ab))>>(uint(f)%32))&a ^ ac
	s = int32(uint32(o) >> (uint(N) % 32))
	ae = s << (uint(j) % 32)
	af = int32(uint32(base.I32_extend8_s(s))>>(uint(f)%32))&a ^ ae
	ag = af << (uint(j) % 32)
	ah = ag ^ int32(uint32(base.I32_extend8_s(ae))>>(uint(f)%32))&a
	ai = ah ^ s
	aj = o << (uint(j) % 32)
	ak = aj ^ int32(uint32(base.I32_extend8_s(o))>>(uint(f)%32))&a
	al = ak << (uint(j) % 32)
	am = al ^ int32(uint32(base.I32_extend8_s(aj))>>(uint(f)%32))&a
	t = int32(uint32(o) >> (uint(J) % 32))
	an = t << (uint(j) % 32)
	ao = int32(uint32(base.I32_extend8_s(t))>>(uint(f)%32))&a ^ an
	ap = ao ^ t
	aq = ap << (uint(j) % 32)
	ar = int32(uint32(base.I32_extend8_s(ap))>>(uint(f)%32))&a ^ aq
	as = ar ^ t
	at = o ^ ak
	au = at << (uint(j) % 32)
	av = int32(uint32(base.I32_extend8_s(at))>>(uint(f)%32))&a ^ au
	aw = av ^ o
	ax = ao << (uint(j) % 32)
	ay = ax ^ int32(uint32(base.I32_extend8_s(an))>>(uint(f)%32))&a
	az = ay ^ t
	aA = s ^ af
	aB = aA << (uint(j) % 32)
	aC = int32(uint32(base.I32_extend8_s(aA))>>(uint(f)%32))&a ^ aB
	aD = aa << (uint(j) % 32)
	aE = aD ^ int32(uint32(base.I32_extend8_s(Z))>>(uint(f)%32))&a
	aF = A ^ aE
	aG = s ^ aC
	aH = o ^ am
	aI = A ^ ad
	*(*int32)(unsafe.Add(e, uint32(l0))) = ct ^ (((ad^ai)<<(uint(j)%32)^(int32(uint32(base.I32_extend8_s(ac))>>(uint(f)%32))&a^(int32(uint32(base.I32_extend8_s(al))>>(uint(f)%32))&a^am<<(uint(j)%32)))^int32(uint32(base.I32_extend8_s(ai))>>(uint(f)%32))&a^as<<(uint(j)%32)^int32(uint32(base.I32_extend8_s(as))>>(uint(f)%32))&a^o^A^s)&E<<(uint(J)%32) | ((aw^(az^aC))<<(uint(j)%32)^(int32(uint32(base.I32_extend8_s(aB))>>(uint(f)%32))&a^(int32(uint32(base.I32_extend8_s(aD))>>(uint(f)%32))&a^aE<<(uint(j)%32)))^int32(uint32(base.I32_extend8_s(az))>>(uint(f)%32))&a^int32(uint32(base.I32_extend8_s(aw))>>(uint(f)%32))&a^A^s^t)&E | (int32(uint32(base.I32_extend8_s(ax))>>(uint(f)%32))&a^(int32(uint32(base.I32_extend8_s(au))>>(uint(f)%32))&a^aF<<(uint(j)%32))^ay<<(uint(j)%32)^int32(uint32(base.I32_extend8_s(aF))>>(uint(f)%32))&a^(av^aG)<<(uint(j)%32)^int32(uint32(base.I32_extend8_s(aG))>>(uint(f)%32))&a^o^A^t)&E<<(uint(N)%32) | (int32(uint32(base.I32_extend8_s(aq))>>(uint(f)%32))&a^(int32(uint32(base.I32_extend8_s(ag))>>(uint(f)%32))&a^(ah^aH)<<(uint(j)%32)^int32(uint32(base.I32_extend8_s(aH))>>(uint(f)%32))&a)^(aI^ar)<<(uint(j)%32)^int32(uint32(base.I32_extend8_s(aI))>>(uint(f)%32))&a^o^s^t)<<(uint(P)%32))
	cy = *(*int32)(unsafe.Add(e, uint32(l2)+4))
	F = 255
	cz = int32(*(*uint8)(unsafe.Add(e, uint32(O&F)+uint32(_consts[177]))))
	Q = 8
	cA = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(K)>>(uint(Q)%32))&F)+uint32(_consts[177]))))
	R = 16
	cB = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(I)>>(uint(R)%32))&F)+uint32(_consts[177]))))
	S = 24
	cC = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(L)>>(uint(S)%32)))+uint32(_consts[177]))))
	p = cz | cA<<(uint(Q)%32) | cB<<(uint(R)%32) | cC<<(uint(S)%32)
	B = int32(uint32(p) >> (uint(S) % 32))
	k = 1
	aJ = B << (uint(k) % 32)
	b = 27
	aK = aJ ^ p>>31&b
	aL = aK ^ B
	g = 7
	aM = aL << (uint(k) % 32)
	aN = int32(uint32(base.I32_extend8_s(aL))>>(uint(g)%32))&b ^ aM
	u = int32(uint32(p) >> (uint(R) % 32))
	aO = u << (uint(k) % 32)
	aP = int32(uint32(base.I32_extend8_s(u))>>(uint(g)%32))&b ^ aO
	aQ = aP << (uint(k) % 32)
	aR = aQ ^ int32(uint32(base.I32_extend8_s(aO))>>(uint(g)%32))&b
	aS = aR ^ u
	aT = p << (uint(k) % 32)
	aU = aT ^ int32(uint32(base.I32_extend8_s(p))>>(uint(g)%32))&b
	aV = aU << (uint(k) % 32)
	aW = aV ^ int32(uint32(base.I32_extend8_s(aT))>>(uint(g)%32))&b
	v = int32(uint32(p) >> (uint(Q) % 32))
	aX = v << (uint(k) % 32)
	aY = int32(uint32(base.I32_extend8_s(v))>>(uint(g)%32))&b ^ aX
	aZ = aY ^ v
	a0 = aZ << (uint(k) % 32)
	a1 = int32(uint32(base.I32_extend8_s(aZ))>>(uint(g)%32))&b ^ a0
	a2 = a1 ^ v
	a3 = p ^ aU
	a4 = a3 << (uint(k) % 32)
	a5 = int32(uint32(base.I32_extend8_s(a3))>>(uint(g)%32))&b ^ a4
	a6 = a5 ^ p
	a7 = aY << (uint(k) % 32)
	a8 = a7 ^ int32(uint32(base.I32_extend8_s(aX))>>(uint(g)%32))&b
	a9 = a8 ^ v
	ba = u ^ aP
	bb = ba << (uint(k) % 32)
	bc = int32(uint32(base.I32_extend8_s(ba))>>(uint(g)%32))&b ^ bb
	bd = aK << (uint(k) % 32)
	be = bd ^ int32(uint32(base.I32_extend8_s(aJ))>>(uint(g)%32))&b
	bf = B ^ be
	bg = u ^ bc
	bh = p ^ aW
	bi = B ^ aN
	*(*int32)(unsafe.Add(e, uint32(l0)+4)) = cy ^ (((aN^aS)<<(uint(k)%32)^(int32(uint32(base.I32_extend8_s(aM))>>(uint(g)%32))&b^(int32(uint32(base.I32_extend8_s(aV))>>(uint(g)%32))&b^aW<<(uint(k)%32)))^int32(uint32(base.I32_extend8_s(aS))>>(uint(g)%32))&b^a2<<(uint(k)%32)^int32(uint32(base.I32_extend8_s(a2))>>(uint(g)%32))&b^p^B^u)&F<<(uint(Q)%32) | ((a6^(a9^bc))<<(uint(k)%32)^(int32(uint32(base.I32_extend8_s(bb))>>(uint(g)%32))&b^(int32(uint32(base.I32_extend8_s(bd))>>(uint(g)%32))&b^be<<(uint(k)%32)))^int32(uint32(base.I32_extend8_s(a9))>>(uint(g)%32))&b^int32(uint32(base.I32_extend8_s(a6))>>(uint(g)%32))&b^B^u^v)&F | (int32(uint32(base.I32_extend8_s(a7))>>(uint(g)%32))&b^(int32(uint32(base.I32_extend8_s(a4))>>(uint(g)%32))&b^bf<<(uint(k)%32))^a8<<(uint(k)%32)^int32(uint32(base.I32_extend8_s(bf))>>(uint(g)%32))&b^(a5^bg)<<(uint(k)%32)^int32(uint32(base.I32_extend8_s(bg))>>(uint(g)%32))&b^p^B^v)&F<<(uint(R)%32) | (int32(uint32(base.I32_extend8_s(a0))>>(uint(g)%32))&b^(int32(uint32(base.I32_extend8_s(aQ))>>(uint(g)%32))&b^(aR^bh)<<(uint(k)%32)^int32(uint32(base.I32_extend8_s(bh))>>(uint(g)%32))&b)^(bi^a1)<<(uint(k)%32)^int32(uint32(base.I32_extend8_s(bi))>>(uint(g)%32))&b^p^u^v)<<(uint(S)%32))
	cD = *(*int32)(unsafe.Add(e, uint32(l2)+8))
	G = 255
	cE = int32(*(*uint8)(unsafe.Add(e, uint32(L&G)+uint32(_consts[177]))))
	T = 8
	cF = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(O)>>(uint(T)%32))&G)+uint32(_consts[177]))))
	U = 16
	cG = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(K)>>(uint(U)%32))&G)+uint32(_consts[177]))))
	V = 24
	cH = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(I)>>(uint(V)%32)))+uint32(_consts[177]))))
	q = cE | cF<<(uint(T)%32) | cG<<(uint(U)%32) | cH<<(uint(V)%32)
	C = int32(uint32(q) >> (uint(V) % 32))
	l = 1
	bj = C << (uint(l) % 32)
	c = 27
	bk = bj ^ q>>31&c
	bl = bk ^ C
	h = 7
	bm = bl << (uint(l) % 32)
	bn = int32(uint32(base.I32_extend8_s(bl))>>(uint(h)%32))&c ^ bm
	w = int32(uint32(q) >> (uint(U) % 32))
	bo = w << (uint(l) % 32)
	bp = int32(uint32(base.I32_extend8_s(w))>>(uint(h)%32))&c ^ bo
	bq = bp << (uint(l) % 32)
	br = bq ^ int32(uint32(base.I32_extend8_s(bo))>>(uint(h)%32))&c
	bs = br ^ w
	bt = q << (uint(l) % 32)
	bu = bt ^ int32(uint32(base.I32_extend8_s(q))>>(uint(h)%32))&c
	bv = bu << (uint(l) % 32)
	bw = bv ^ int32(uint32(base.I32_extend8_s(bt))>>(uint(h)%32))&c
	x = int32(uint32(q) >> (uint(T) % 32))
	bx = x << (uint(l) % 32)
	by = int32(uint32(base.I32_extend8_s(x))>>(uint(h)%32))&c ^ bx
	bz = by ^ x
	bA = bz << (uint(l) % 32)
	bB = int32(uint32(base.I32_extend8_s(bz))>>(uint(h)%32))&c ^ bA
	bC = bB ^ x
	bD = q ^ bu
	bE = bD << (uint(l) % 32)
	bF = int32(uint32(base.I32_extend8_s(bD))>>(uint(h)%32))&c ^ bE
	bG = bF ^ q
	bH = by << (uint(l) % 32)
	bI = bH ^ int32(uint32(base.I32_extend8_s(bx))>>(uint(h)%32))&c
	bJ = bI ^ x
	bK = w ^ bp
	bL = bK << (uint(l) % 32)
	bM = int32(uint32(base.I32_extend8_s(bK))>>(uint(h)%32))&c ^ bL
	bN = bk << (uint(l) % 32)
	bO = bN ^ int32(uint32(base.I32_extend8_s(bj))>>(uint(h)%32))&c
	bP = C ^ bO
	bQ = w ^ bM
	bR = q ^ bw
	bS = C ^ bn
	*(*int32)(unsafe.Add(e, uint32(l0)+8)) = cD ^ (((bn^bs)<<(uint(l)%32)^(int32(uint32(base.I32_extend8_s(bm))>>(uint(h)%32))&c^(int32(uint32(base.I32_extend8_s(bv))>>(uint(h)%32))&c^bw<<(uint(l)%32)))^int32(uint32(base.I32_extend8_s(bs))>>(uint(h)%32))&c^bC<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(bC))>>(uint(h)%32))&c^q^C^w)&G<<(uint(T)%32) | ((bG^(bJ^bM))<<(uint(l)%32)^(int32(uint32(base.I32_extend8_s(bL))>>(uint(h)%32))&c^(int32(uint32(base.I32_extend8_s(bN))>>(uint(h)%32))&c^bO<<(uint(l)%32)))^int32(uint32(base.I32_extend8_s(bJ))>>(uint(h)%32))&c^int32(uint32(base.I32_extend8_s(bG))>>(uint(h)%32))&c^C^w^x)&G | (int32(uint32(base.I32_extend8_s(bH))>>(uint(h)%32))&c^(int32(uint32(base.I32_extend8_s(bE))>>(uint(h)%32))&c^bP<<(uint(l)%32))^bI<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(bP))>>(uint(h)%32))&c^(bF^bQ)<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(bQ))>>(uint(h)%32))&c^q^C^x)&G<<(uint(U)%32) | (int32(uint32(base.I32_extend8_s(bA))>>(uint(h)%32))&c^(int32(uint32(base.I32_extend8_s(bq))>>(uint(h)%32))&c^(br^bR)<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(bR))>>(uint(h)%32))&c)^(bS^bB)<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(bS))>>(uint(h)%32))&c^q^w^x)<<(uint(V)%32))
	cI = *(*int32)(unsafe.Add(e, uint32(l2)+12))
	H = 255
	cJ = int32(*(*uint8)(unsafe.Add(e, uint32(I&H)+uint32(_consts[177]))))
	W = 8
	cK = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(L)>>(uint(W)%32))&H)+uint32(_consts[177]))))
	X = 16
	cL = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(O)>>(uint(X)%32))&H)+uint32(_consts[177]))))
	Y = 24
	cM = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(K)>>(uint(Y)%32)))+uint32(_consts[177]))))
	r = cJ | cK<<(uint(W)%32) | cL<<(uint(X)%32) | cM<<(uint(Y)%32)
	D = int32(uint32(r) >> (uint(Y) % 32))
	n = 1
	bT = D << (uint(n) % 32)
	d = 27
	bU = bT ^ r>>31&d
	bV = bU ^ D
	i = 7
	bW = bV << (uint(n) % 32)
	bX = int32(uint32(base.I32_extend8_s(bV))>>(uint(i)%32))&d ^ bW
	y = int32(uint32(r) >> (uint(X) % 32))
	bY = y << (uint(n) % 32)
	bZ = int32(uint32(base.I32_extend8_s(y))>>(uint(i)%32))&d ^ bY
	b0 = bZ << (uint(n) % 32)
	b1 = b0 ^ int32(uint32(base.I32_extend8_s(bY))>>(uint(i)%32))&d
	b2 = b1 ^ y
	b3 = r << (uint(n) % 32)
	b4 = b3 ^ int32(uint32(base.I32_extend8_s(r))>>(uint(i)%32))&d
	b5 = b4 << (uint(n) % 32)
	b6 = b5 ^ int32(uint32(base.I32_extend8_s(b3))>>(uint(i)%32))&d
	z = int32(uint32(r) >> (uint(W) % 32))
	b7 = z << (uint(n) % 32)
	b8 = int32(uint32(base.I32_extend8_s(z))>>(uint(i)%32))&d ^ b7
	b9 = b8 ^ z
	ca = b9 << (uint(n) % 32)
	cb = int32(uint32(base.I32_extend8_s(b9))>>(uint(i)%32))&d ^ ca
	cc = cb ^ z
	cd = r ^ b4
	ce = cd << (uint(n) % 32)
	cf = int32(uint32(base.I32_extend8_s(cd))>>(uint(i)%32))&d ^ ce
	cg = cf ^ r
	ch = b8 << (uint(n) % 32)
	ci = ch ^ int32(uint32(base.I32_extend8_s(b7))>>(uint(i)%32))&d
	cj = ci ^ z
	ck = y ^ bZ
	cl = ck << (uint(n) % 32)
	cm = int32(uint32(base.I32_extend8_s(ck))>>(uint(i)%32))&d ^ cl
	cn = bU << (uint(n) % 32)
	co = cn ^ int32(uint32(base.I32_extend8_s(bT))>>(uint(i)%32))&d
	cp = D ^ co
	cq = y ^ cm
	cr = r ^ b6
	cs = D ^ bX
	*(*int32)(unsafe.Add(e, uint32(l0)+12)) = cI ^ (((bX^b2)<<(uint(n)%32)^(int32(uint32(base.I32_extend8_s(bW))>>(uint(i)%32))&d^(int32(uint32(base.I32_extend8_s(b5))>>(uint(i)%32))&d^b6<<(uint(n)%32)))^int32(uint32(base.I32_extend8_s(b2))>>(uint(i)%32))&d^cc<<(uint(n)%32)^int32(uint32(base.I32_extend8_s(cc))>>(uint(i)%32))&d^r^D^y)&H<<(uint(W)%32) | ((cg^(cj^cm))<<(uint(n)%32)^(int32(uint32(base.I32_extend8_s(cl))>>(uint(i)%32))&d^(int32(uint32(base.I32_extend8_s(cn))>>(uint(i)%32))&d^co<<(uint(n)%32)))^int32(uint32(base.I32_extend8_s(cj))>>(uint(i)%32))&d^int32(uint32(base.I32_extend8_s(cg))>>(uint(i)%32))&d^D^y^z)&H | (int32(uint32(base.I32_extend8_s(ch))>>(uint(i)%32))&d^(int32(uint32(base.I32_extend8_s(ce))>>(uint(i)%32))&d^cp<<(uint(n)%32))^ci<<(uint(n)%32)^int32(uint32(base.I32_extend8_s(cp))>>(uint(i)%32))&d^(cf^cq)<<(uint(n)%32)^int32(uint32(base.I32_extend8_s(cq))>>(uint(i)%32))&d^r^D^z)&H<<(uint(X)%32) | (int32(uint32(base.I32_extend8_s(ca))>>(uint(i)%32))&d^(int32(uint32(base.I32_extend8_s(b0))>>(uint(i)%32))&d^(b1^cr)<<(uint(n)%32)^int32(uint32(base.I32_extend8_s(cr))>>(uint(i)%32))&d)^(cs^cb)<<(uint(n)%32)^int32(uint32(base.I32_extend8_s(cs))>>(uint(i)%32))&d^r^y^z)<<(uint(Y)%32))
	return
}
func Fn27642(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	a := m.M
	var P, d, k, v, l, n, c, w, Q, x, y, z, R, A, S, T int32
	var U, V, W, X, o, Y, Z, B, C, D, E, F, G, H, aa, p int32
	var q, I, r, s, ab, h, j, ac, J, ad, ae, t, K, b, f, af int32
	var ag, u, e, L, ah, N, i, O int32
	var ai, g, aj int64
	P = m.G0
	d = P - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l2
	k = d + 4
	v = l0 + 8
	l = m.G0
	n = l + -64
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+56)) = l2
	c = Fn27853(m, l+-8, l+-56)
	a = m.M
	if c == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if x <= 79 {
		goto h
	}
	z = x
i:
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = 5
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = R<<(uint(A)%32) + S<<11 + int32(uint32(T)>>1)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = V + (z<<9 + W<<(uint(A)%32)) + 24608
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(X)
	o = 0
c:
	m.G0 = n - -64
	if o < 0 {
		goto j
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	B = d + 8
	C = 18
	ai = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(ai) <= uint64(l1) {
		p = C
		goto d
	}
	D = base.I32_wrap_i64(l1)
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	F = *(*int32)(unsafe.Add(a, uint32(E+D<<4)+4))
	if F != 0 {
		q = F
		goto e
	}
	G = E + D<<4
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == 0 {
		p = C
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(G)+12)))
	if aa&1 == 0 {
		q = H
		goto e
	}
	p = 23
d:
	Fn27619(m, l0+8, p, 0)
	a = m.M
	q = 0
e:
	if q != 0 {
		goto k
	}
	N = -1
l:
	i = N
a:
	O = i
m:
	m.G0 = d + 16
	return O
g:
	*(*int32)(unsafe.Add(a, uint32(k))) = 2162688
	w = -1
	if v == 0 {
		o = w
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn27619(m, v, 18, Q)
	a = m.M
	o = w
	goto c
h:
	y = 80
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	z = y
	goto i
j:
	O = -1
	goto m
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if I&2 != 0 {
		goto n
	}
	if I&8 != 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	h = ab + base.I32_wrap_i64(l1)<<4
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == 0 {
		goto b
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(j)+84)))
	if ac != 1 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if J != 0 {
		goto p
	}
q:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ae != 0 {
		goto b
	}
	t = l0 + 8
	if t != 0 {
		goto r
	}
s:
	i = -1
	goto a
n:
	r = l0 + 8
	if r != 0 {
		goto t
	}
u:
	i = -1
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = 25
	goto u
o:
	s = l0 + 8
	if s != 0 {
		goto v
	}
w:
	i = -1
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = 34
	goto w
b:
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if K != 0 {
		e = K
		goto f
	}
	b = Fn28044(m, 104)
	a = m.M
	if b != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b
	if b != 0 {
		e = b
		goto f
	}
	u = l0 + 8
	if u != 0 {
		goto z
	}
A:
	i = -1
	goto a
p:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ad&64 != 0 {
		goto b
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = 28
	goto s
f:
	*(*uint16)(unsafe.Add(a, uint32(e)+22)) = uint16(Z)
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(Y)
	if B != 0 {
		goto B
	}
	L = 0
C:
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(L)
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ah | 32
	N = 0
	goto l
x:
	if j != 0 {
		goto D
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	f = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 656191
	af = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(af)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = -2118778880
E:
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto y
D:
	base.MemoryCopy(m, b, j, int32(104))
	goto E
z:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = 14
	goto A
B:
	aj = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = aj
	L = 1
	goto C
}
func Fn27793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, b, g, h, e, r, i, s, f int32
	var c, t, u, v, w, j, d, k, l, n, o, p, x, y, z int64
	q = m.G0
	b = q + -64
	m.G0 = b
	g = -1
	h = Fn27785(m, l0, (l3^g)&1, l1, b)
	a = m.M
	if h != 0 {
		*(*int32)(unsafe.Add(a, _consts[47])) = h
		f = g
	} else {
		c = 0
		*(*int64)(unsafe.Add(a, uint32(l2)+24)) = c
		t = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l2)+16)) = t
		u = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l2)+8)) = u
		v = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l2))) = v
		*(*int64)(unsafe.Add(a, uint32(l2)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+56)) = c
		w = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l2)+48)) = w
		*(*int64)(unsafe.Add(a, uint32(l2)+64)) = c
		e = 0
		*(*int32)(unsafe.Add(a, uint32(l2)+100)) = e
		*(*int32)(unsafe.Add(a, uint32(l2)+84)) = e
		j = *(*int64)(unsafe.Add(a, uint32(b)+56))
		d = 1000000000
		k = base.I64_div_u_s(j, d)
		*(*int64)(unsafe.Add(a, uint32(l2)+104)) = k
		l = *(*int64)(unsafe.Add(a, uint32(b)+48))
		n = base.I64_div_u_s(l, d)
		*(*int64)(unsafe.Add(a, uint32(l2)+88)) = n
		o = *(*int64)(unsafe.Add(a, uint32(b)+40))
		p = base.I64_div_u_s(o, d)
		*(*int64)(unsafe.Add(a, uint32(l2)+72)) = p
		x = o - p*d
		*(*uint32)(unsafe.Add(a, uint32(l2)+80)) = uint32(x)
		y = l - n*d
		*(*uint32)(unsafe.Add(a, uint32(l2)+96)) = uint32(y)
		z = j - k*d
		*(*uint32)(unsafe.Add(a, uint32(l2)+112)) = uint32(z)
		*(*int32)(unsafe.Add(a, uint32(l2)+140)) = e
		*(*int64)(unsafe.Add(a, uint32(l2)+132)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+124)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+116)) = c
		r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
		i = (r - 2) & 255
		if 5 < uint32(i) {
			f = e
		} else {
			s = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[178]))))
			*(*int32)(unsafe.Add(a, uint32(l2+24))) = s
			f = e
		}
	}
	m.G0 = b - -64
	return f
}
func Fn27928(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, g, h, i, s, j, e, k, l, n, f, t, o, p, q int32
	var u, r, b int32
	if l1 == 0 {
		goto c
	}
	if l2 == 0 {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	d = base.I32_extend8_s(c)
	if 0 <= d {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[49]))
	if g != 0 {
		goto e
	}
	h = 25711880
	*(*int32)(unsafe.Add(a, _consts[49])) = h
	i = h
f:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if s == 0 {
		goto g
	}
	j = c - 194
	if 50 < uint32(j) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[179])))
	if uint32(l2) <= 3 {
		goto h
	}
i:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	n = int32(uint32(l) >> 3)
	if 7 < uint32(n-16|(n+e>>26)) {
		goto a
	}
	f = l - 128 | e<<6
	if 0 <= f {
		goto j
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	o = t - 128
	if 63 < uint32(o) {
		goto a
	}
	p = f << 6
	q = o | p
	if 0 <= p {
		goto k
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	r = u - 128
	if 63 < uint32(r) {
		goto a
	}
	if l0 == 0 {
		b = 4
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = r | q<<6
	return 4
c:
	return 0
b:
	return b
a:
	*(*int32)(unsafe.Add(a, _consts[47])) = 25
	b = -1
	goto b
d:
	if l0 != 0 {
		goto l
	}
m:
	return base.B2i32(d != 0)
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	goto m
e:
	i = g
	goto f
g:
	if l0 == 0 {
		b = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d & 57343
	return 1
h:
	k = 6
	if e<<(uint(l2*k-k)%32) < 0 {
		goto a
	}
	goto i
j:
	if l0 == 0 {
		b = 2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	return 2
k:
	if l0 == 0 {
		b = 3
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	return 3
}
func Fn27949(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, z, A, i, j, B, k, b, l, o, p, f, q, r, d, s int32
	var n, t, c, C, e, u, D, E, F, G, v, H, I, w, J, K int32
	var g, x, h int32
	y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	z = 25711912
	A = *(*int32)(unsafe.Add(a, _consts[180]))
	if A != z {
		goto e
	}
f:
	k = *(*int32)(unsafe.Add(a, _consts[181]))
	if y&-1073741825 == k {
		h = 0
		goto b
	}
	b = l0 + 68
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l != 0 {
		goto g
	}
	o = k
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	p = 1
	if l == 0 {
		h = p
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	q = k | 1073741824
	if f != 0 {
		goto i
	}
	r = q
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if f == 0 {
		h = p
		goto b
	}
	d = f
k:
	if d&1073741824 == 0 {
		goto l
	}
	c = d
m:
	C = m.G0
	e = C - 16
	m.G0 = e
	u = -100
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if D != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if E != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if G != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	v = u + 4
	if v != 0 {
		u = v
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H != c {
		goto a
	}
o:
	I = m.G0
	w = I - 16
	m.G0 = w
	if 0|b&3 != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if c != J {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i = 25711912
	*(*int32)(unsafe.Add(a, _consts[180])) = i
	*(*int32)(unsafe.Add(a, _consts[182])) = 0
	j = 8388608
	*(*int32)(unsafe.Add(a, _consts[183])) = j
	*(*int32)(unsafe.Add(a, _consts[184])) = j
	B = *(*int32)(unsafe.Add(a, _consts[185]))
	*(*int32)(unsafe.Add(a, _consts[186])) = B
	*(*int32)(unsafe.Add(a, _consts[187])) = j
	*(*int32)(unsafe.Add(a, _consts[188])) = i
	*(*int32)(unsafe.Add(a, _consts[189])) = i
	goto f
b:
	return h
g:
	o = l
	goto h
i:
	r = f
	goto j
p:
	h = 1
	goto b
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g != 0 {
		goto q
	}
	x = q
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if g != 0 {
		d = g
		goto k
	}
	goto p
l:
	s = d | 1073741824
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == n {
		goto s
	}
	t = n
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if d != n {
		goto d
	}
	c = s
	goto m
s:
	t = s
	goto t
a:
	m.G0 = e + 16
	goto d
u:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K == c {
		goto o
	}
	goto a
c:
	m.G0 = w + 16
	goto u
q:
	x = g
	goto r
}
