//go:build !arm64 && !amd64

package p143

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p142"
	"unsafe"
)

func Fn633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var i, a, c, y, g, z, A, j, B, k, C, h, l, D, n, E int32
	var o, F, p, G, d, e, q, r, H, s, t, u, I, v, w, f int32
	var x int32
	if l4 != 0 {
		goto d
	}
	p = l0 - 1
	G = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	d = p
	e = G
b:
	if l1 == 2 {
		goto e
	}
	t = 1
	switch e - 10 {
	case 0:
		goto f
	case 1, 2, 3:
		f = t
		goto a
	default:
	}
	if uint32(e-8232) < 2 {
		goto g
	}
	if e == 133 {
		goto h
	}
	return 0
d:
	i = l0
i:
	a = i - 1
	c = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if c&192 == 128 {
		i = a
		goto i
	}
	if uint32(c) < 192 {
		d = a
		e = c
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	g = y & 63
	if c&32 == 0 {
		goto j
	}
	if c&16 == 0 {
		goto k
	}
	if c&8 == 0 {
		goto l
	}
	k = 4
	C = int32(*(*uint8)(unsafe.Add(b, uint32(a+k))))
	h = 63
	l = C & h
	D = int32(*(*uint8)(unsafe.Add(b, uint32(a+3))))
	n = D & h
	E = int32(*(*uint8)(unsafe.Add(b, uint32(a+2))))
	o = E & h
	if c&k == 0 {
		goto m
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(a+5))))
	d = a
	e = F&63 | (c<<30&1073741824 | g<<24 | o<<18 | n<<12 | l<<6)
	goto b
j:
	d = a
	e = c<<6&1984 | g
	goto b
k:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(a+2))))
	d = a
	e = z&63 | (c<<12&61440 | g<<6)
	goto b
l:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(a+3))))
	j = 63
	B = int32(*(*uint8)(unsafe.Add(b, uint32(a+2))))
	d = a
	e = A&j | (c<<18&1835008 | g<<12 | B&j<<6)
	goto b
m:
	d = a
	e = c<<24&50331648 | g<<18 | o<<12 | n<<6 | l
	goto b
c:
	return x
a:
	*(*int32)(unsafe.Add(b, uint32(l3))) = f
	x = 1
	goto c
e:
	q = 1
	switch e - 10 {
	case 0:
	default:
		x = 0
		goto c
	case 3:
		f = q
		goto a
	}
	if uint32(d) <= uint32(l2) {
		f = q
		goto a
	}
	r = 1
	H = int32(*(*uint8)(unsafe.Add(b, uint32(d-r))))
	if H == 13 {
		goto n
	}
	s = r
o:
	f = s
	goto a
n:
	s = 2
	goto o
g:
	f = 3
	goto a
h:
	if l4 != 0 {
		goto p
	}
	w = 1
q:
	f = w
	goto a
f:
	if uint32(d) <= uint32(l2) {
		f = t
		goto a
	}
	u = 1
	I = int32(*(*uint8)(unsafe.Add(b, uint32(d-u))))
	if I == 13 {
		goto r
	}
	v = u
s:
	f = v
	goto a
r:
	v = 2
	goto s
p:
	w = 2
	goto q
}
func Fn937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, b, u, v, w, l, x, y, n, o, e, Z, z, A, g, B int32
	var C, D, E, f, aa, ab, ac, ad, ae, af, ag, ah, ai, F, G, H int32
	var I, aj, J, ak, al, c, am, h, K, an, ao, p, L, N, q, r int32
	var ap, O, i, P, Q, R, aq, S, T, U, ar, as, at, au, V, W int32
	var av, X, aw, ax, d, ay, j, Y, az, aA, s, t int32
	k = 0
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b == k {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if u == 0 {
		goto d
	}
	v = 2
	w = l5 & v
	if w != 0 {
		goto e
	}
	l = l5 & 1
f:
	if l != 0 {
		goto g
	}
	x = 0
h:
	y = u
	n = 1
	o = k
i:
	e = Fn9150(m, y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if z != 0 {
		goto j
	}
	q = n
	r = o
k:
	Fn9152(m, e)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if O != 0 {
		y = O
		n = q
		o = r
		goto i
	}
	i = q
	P = r
	Q = w
l:
	if Q != 0 {
		goto m
	}
	R = 1
	if l5&R == 0 {
		t = i
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if aq&4 != 0 {
		t = i
		goto b
	}
	S = R
	T = 2
n:
	U = i
o:
	ar = Fn12187(m, b, S)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	au = at | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(au)
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(W) < uint32(V) {
		goto p
	}
	s = U
q:
	if ar == T {
		U = s
		goto o
	}
	t = s
b:
	if l4 != 0 {
		goto r
	}
s:
	return t
c:
	return 0
d:
	i = 1
	P = k
	Q = l5 & 2
	goto l
e:
	l = v
	goto f
g:
	x = 4
	goto h
a:
	return 0
j:
	A = z
	g = 0
	B = n
	C = o
t:
	D = A - g
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(D) < uint32(E) {
		goto u
	}
	f = E
v:
	if f != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	ad = ac&251 | x
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(ad)
	ae = Fn12187(m, b, l)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if 3 <= uint32(ae-1) {
		goto y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	F = f - ah
	G = F + g
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(I) < uint32(H) {
		goto z
	}
	p = B
A:
	L = F + C
	N = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(G) < uint32(N) {
		A = N
		g = G
		B = p
		C = L
		goto t
	}
	q = p
	r = L
	goto k
u:
	f = D
	goto v
w:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	base.MemoryCopy(m, aa, ab+g, f)
	goto x
y:
	Fn9152(m, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return 0
z:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	J = H - I
	ak = Fn9500(m, aj, J)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = Fn9149(m, l0, ak, J, 1, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if c != h {
		goto B
	}
C:
	an = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	p = 2
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	if h != 0 {
		goto D
	}
	K = l3
E:
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = c
	goto C
D:
	K = h
	goto E
m:
	S = 2
	T = 3
	goto n
p:
	av = *(*int32)(unsafe.Add(a, uint32(b)+52))
	X = V - W
	aw = Fn9500(m, av, X)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = Fn9149(m, l0, aw, X, 1, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if d != j {
		goto F
	}
G:
	az = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	s = 2
	goto q
F:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	if j != 0 {
		goto H
	}
	Y = l3
I:
	*(*int32)(unsafe.Add(a, uint32(Y))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = d
	goto G
H:
	Y = j
	goto I
r:
	*(*int32)(unsafe.Add(a, uint32(l4))) = P
	goto s
}
func Fn1056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, b, q, r, h, i, c, D, E, j, s, k, t, l, F, u int32
	var G, H, I, J, d, K, L, v, N, O, n, P, w, x, Q, e int32
	var R, S, o, T, U, p, V, W, y, X, Y, z, Z, A, aa, ab int32
	var ac, f, ad, ae, af, ag, ah, B, ai, g int32
	var aj, ak, al, am, an, ao int64
	_ = H
	C = m.G0
	b = C - 96
	m.G0 = b
	q = l4 + 4
	if b != 0 {
		goto e
	}
	r = l4 + 28
f:
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	if h != 0 {
		goto g
	}
	i = 0
h:
	if i != 0 {
		goto i
	}
j:
	g = 1
b:
	m.G0 = b + 96
	return g
k:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	u = b + 80
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	H = Fn9574(m, u, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	d = J - 504
	Fn998(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	Fn999(m, d, F-504)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	v = Fn11264(m, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	Fn11270(m, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if l2 != 0 {
		goto l
	}
m:
	aj = *(*int64)(unsafe.Add(a, uint32(c)))
	ak = *(*int64)(unsafe.Add(a, uint32(c)+8))
	al = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	an = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	x = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(x)+6)))
	if Q&4 == 0 {
		p = x
		goto c
	}
	e = Fn9474(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	base.MemoryCopy(m, e, S, int32(156))
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if T&64 != 0 {
		p = e
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = U + 1
	p = e
c:
	V = *(*int32)(unsafe.Add(a, uint32(l4)+44))
	W = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	y = 0
	Fn10039(m, p, V, W, b+48, 3, b, y, y)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if Y == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	A = Z - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn11804(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if ac == 0 {
		goto n
	}
	f = b + 48
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ad == 4 {
		goto o
	}
	af = Fn11642(m, f, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn11805(m, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = af
p:
	if B != 1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	g = 1
	goto b
e:
	r = b
	goto f
g:
	i = h + 8
	goto h
i:
	c = i
r:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D-504)))
	if E == l0 {
		goto k
	}
	if b != 0 {
		goto s
	}
	j = l4 + 28
t:
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if s == 0 {
		goto u
	}
	k = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto v
	}
	t = 0
w:
	l = t
x:
	if l != 0 {
		c = l
		goto r
	}
	goto j
s:
	j = b
	goto t
u:
	l = 0
	goto x
v:
	t = k + 8
	goto w
a:
	return 0
l:
	n = 0
y:
	Fn9589(m, b - -64, n, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	w = n + 1
	if l2 != w {
		n = w
		goto y
	}
	goto m
n:
	g = 1
	goto b
o:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	B = ae
	goto p
q:
	Fn11522(m, q, b+80)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = 0
	goto b
}
func Fn1182(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, ao, b, ap, aq, ar, as, at, w, K, au, av, aw, i, ax, e int32
	var L, j, ay, x, N, y, z, az, aA, O, aB, P, Q, R, S, T int32
	var U, k, aC, A, V, B, C, aD, aE, W, aF, X, Y, Z, aa, ab int32
	var ac, l, n, t, aG, u, aH, aI, aJ, D, v, aK, aL, ad, f, aM int32
	var o, p, E, ae, q, r, F, af, ag, G, H, aN, s, ah, aO, aP int32
	var c, ai, aj, ak, al, aQ, aR, g, am, I, aS, an, aT, aU, aV, aW int32
	var J, aX, aY, aZ, a0, a1, a2, h int32
	d = 0
	ao = m.G0
	b = ao - 32
	m.G0 = b
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 24
	aq = Fn9565(m, ap, 8632053, b+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == -1 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if as == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(w-16)))
	if K == 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(K)))
	ax = m.G0
	e = ax - 32
	m.G0 = e
	if i == 0 {
		c = d
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if L == 0 {
		c = d
		goto b
	}
	j = L
k:
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ay == 1 {
		goto l
	}
m:
	T = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if T != 0 {
		j = T
		goto k
	}
	c = d
b:
	m.G0 = e + 32
	ai = *(*int32)(unsafe.Add(a, uint32(w-12)))
	if ai != 0 {
		goto n
	}
o:
	ak = 9909848
p:
	al = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	aR = m.G0
	g = aR - 16
	m.G0 = g
	am = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = am
	I = -1
	if al == am {
		h = I
		goto d
	}
	if i == 0 {
		h = I
		goto d
	}
	Fn12462(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if c != 0 {
		goto q
	}
	an = 9081882
r:
	aT = Fn12246(m, an, 1, g+12)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		h = I
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+36))
	J = Fn12671(m, al, aV, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if J == 0 {
		goto s
	}
	Fn12765(m, J, i, 0, aQ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn12663(m, J)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	h = a1
d:
	m.G0 = g + 16
	if h == -1 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
c:
	m.G0 = b + 32
	return
a:
	return
i:
	Fn9543(m, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
j:
	au = *(*int32)(unsafe.Add(a, uint32(w)+16))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	Fn11878(m, 0, 9036108, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
u:
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if U == 0 {
		c = d
		goto b
	}
	k = U
v:
	aC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aC == 1 {
		goto w
	}
x:
	ab = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if ab != 0 {
		k = ab
		goto v
	}
	c = d
	goto b
l:
	x = *(*int32)(unsafe.Add(a, uint32(j)+8))
	N = 8709582
	if x != N {
		goto y
	}
z:
	R = 0
A:
	S = R
B:
	if S == 0 {
		goto u
	}
	goto m
y:
	if x == 0 {
		goto C
	}
	y = x
	z = N
D:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[1]))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[1]))))
	P = aA - aB
	if P != 0 {
		R = P
		goto A
	}
	Q = 1
	if O != 0 {
		y = y + Q
		z = z + Q
		goto D
	}
	goto z
C:
	S = -1
	goto B
E:
	ac = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ac == 0 {
		c = d
		goto b
	}
	l = ac
F:
	n = e + 12
	t = 0
	aG = m.G0
	u = aG - 16
	m.G0 = u
	aH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aH != 1 {
		s = t
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aJ = Fn12695(m, aI, 8995615)
	a = m.M
	if aJ != 0 {
		s = t
		goto e
	}
	D = Fn12763(m, l, u+12)
	a = m.M
	if D == 0 {
		s = t
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if v == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aK != 3 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aL != 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v)+40))
	if ad != 0 {
		f = ad
		goto G
	}
f:
	f = 9357320
G:
	aM = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aM == 0 {
		goto H
	}
	aN = Fn12761(m, f, e+20)
	a = m.M
	if aN == 0 {
		s = t
		goto e
	}
I:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	s = 1
e:
	m.G0 = u + 16
	if s == 0 {
		goto J
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = aO + aP
	goto b
w:
	A = *(*int32)(unsafe.Add(a, uint32(k)+8))
	V = 8949749
	if A != V {
		goto K
	}
L:
	Z = 0
M:
	aa = Z
N:
	if aa == 0 {
		goto E
	}
	goto x
K:
	if A == 0 {
		goto O
	}
	B = A
	C = V
P:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[1]))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[1]))))
	X = aE - aF
	if X != 0 {
		Z = X
		goto M
	}
	Y = 1
	if W != 0 {
		B = B + Y
		C = C + Y
		goto P
	}
	goto L
O:
	aa = -1
	goto N
H:
	o = Fn28022(m, f)
	a = m.M
	if o == 0 {
		goto Q
	}
	p = 0
R:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p+f))))
	if E != 32 {
		goto S
	}
T:
	ae = p + 1
	if o != ae {
		p = ae
		goto R
	}
	q = o
g:
	r = o
U:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r+(f-1)))))
	if F != 32 {
		goto V
	}
W:
	af = r - 1
	if af != 0 {
		r = af
		goto U
	}
	ag = q
X:
	G = ag
	H = 0
h:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = G
	goto I
Q:
	ag = 0
	goto X
S:
	if E == 11 {
		q = p
		goto g
	}
	if uint32((E-14)&255) < 251 {
		q = p
		goto g
	}
	goto T
V:
	if F == 11 {
		G = q
		H = r
		goto h
	}
	if uint32((F-14)&255) < 251 {
		G = q
		H = r
		goto h
	}
	goto W
J:
	ah = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if ah != 0 {
		l = ah
		goto F
	}
	c = d
	goto b
n:
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aj != 0 {
		ak = aj
		goto p
	}
	goto o
q:
	an = c
	goto r
s:
	aY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn12251(m, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	h = 0
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn1185(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, F, b, u, G, H, I, J, c, K, L, d, N, v, O, j int32
	var k, w, x, y, g, z, h, A, B, l, P, Q, e, n, R, S int32
	var T, U, o, C, V, f, p, i, W, X, q, r, D, Y, s, Z int32
	var aa, E, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am int64
	_, _ = ac, af
	t = 0
	F = m.G0
	b = F - 48
	m.G0 = b
	if l2&1 != 0 {
		goto f
	}
	u = 25535640
g:
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 40
	I = Fn9565(m, H, 9291319, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == -1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if K&64 != 0 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if d == 0 {
		e = t
		goto c
	}
	if d != c {
		goto i
	}
	l = d
j:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if P&64 == 0 {
		e = l
		goto c
	}
	Fn9538(m, 2, 8513410, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
f:
	u = 25535688
	goto g
a:
	return
h:
	Fn9538(m, 1, 8513410, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
k:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	Fn9541(m, 0, 2, 8683967, b+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if R == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(n-12)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	V = m.G0
	f = V - 16
	m.G0 = f
	if o == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p == 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != 0 {
		goto n
	}
	r = p
o:
	if e == 0 {
		goto d
	}
	D = Fn9467(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	s = 0
	Fn11260(m, D, s, s, s)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	E = aa
p:
	ab = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	ac = Fn11293(m, E, ab, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	m.G0 = f + 16
	if l2&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
i:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if N&1 != 0 {
		goto q
	}
	y = d
r:
	g = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = base.B2i32(g == c)
	if g == c {
		h = z
		goto e
	}
	if g != 0 {
		y = g
		goto r
	}
	h = z
e:
	A = h
s:
	if A == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if B == 0 {
		e = t
		goto c
	}
	l = B
	goto j
q:
	v = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if v == 0 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+288))
	j = O
	k = v - 1
u:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	x = base.B2i32(w == c)
	if w == c {
		h = x
		goto e
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto u
	}
	h = x
	goto e
t:
	A = 0
	goto s
l:
	S = *(*int32)(unsafe.Add(a, uint32(n)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	Fn11878(m, 0, 9036108, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
v:
	ae = *(*int32)(unsafe.Add(a, uint32(C)+4))
	af = Fn11316(m, q, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto d
n:
	if e == 0 {
		goto v
	}
	E = q
	goto p
m:
	i = Fn9463(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = i
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = X
	am = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(i))) = am
	r = i
	goto o
}
func Fn1195(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, W, c, A, X, n, Y, o, B, p, Z, C, aa, D, s, E int32
	var t, b, ab, u, ac, ad, ae, g, F, af, G, ag, ah, H, ai, h int32
	var i, I, aj, J, ak, al, K, am, e, v, L, w, an, x, ao, ap int32
	var N, aq, O, P, Q, ar, as, at, R, y, q, au, d, f, av, aw int32
	var ax, k, ay, az, j, aA, S, T, U, V, aB, aC, l, z int32
	_, _, _ = ad, ao, as
	r = 0
	W = m.G0
	c = W - 16
	m.G0 = c
	if l0 == r {
		n = r
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A == 0 {
		n = r
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	n = X
f:
	if n == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if o == 0 {
		goto d
	}
	if o == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if B != 0 {
		goto k
	}
l:
	aa = *(*int32)(unsafe.Add(a, uint32(o)+44))
	D = aa
m:
	s = D
n:
	if s == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if E == 0 {
		goto d
	}
	t = E
o:
	b = Fn12662(m, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if b != 0 {
		goto p
	}
q:
	R = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if R != 0 {
		t = R
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == 0 {
		goto d
	}
	q = 0
	au = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*uint8)(unsafe.Add(a, uint32(y+au)+16)) = uint8(q)
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == q {
		l = q
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(av) <= uint32(f) {
		goto r
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aw&64 != 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax != 1 {
		goto g
	}
	k = Fn9495(m, d, 1, f, 24)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = f
	az = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = az & -513
	l = k
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	z = q
h:
	m.G0 = c + 16
	return z
i:
	Fn1206(m, 11, 1)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		z = -1
		goto h
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	z = 0
	goto h
j:
	s = 0
	goto n
k:
	p = B
s:
	Z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if Z == 14 {
		D = p
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if C != 0 {
		p = C
		goto s
	}
	goto l
p:
	u = 0
	Fn12787(m, b, u, t, u, u)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn12664(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	g = 0
	if b == g {
		h = g
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if F == 0 {
		h = g
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if af != 0 {
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ah != 0 {
		h = g
		goto b
	}
	H = F
u:
	ai = Fn12206(m, H)
	a = m.M
	h = ai
b:
	i = 0
	if b == i {
		e = i
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if I == 0 {
		e = i
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aj != 0 {
		goto v
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if al != 0 {
		e = i
		goto c
	}
	K = I
w:
	am = Fn12209(m, K)
	a = m.M
	e = am
c:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v != 0 {
		goto x
	}
	x = e
y:
	ao = Fn11745(m, c+8, x, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = x
	P = N
	Q = aq
z:
	if e != 0 {
		goto A
	}
B:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = O
	as = Fn12663(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto q
t:
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if G == 0 {
		h = g
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag != 0 {
		h = g
		goto b
	}
	H = G
	goto u
v:
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if J == 0 {
		e = i
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ak != 0 {
		e = i
		goto c
	}
	K = J
	goto w
x:
	L = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = L + e
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(w) < uint32(an) {
		O = w
		P = v
		Q = L
		goto z
	}
	x = w
	goto y
A:
	base.MemoryCopy(m, P+Q+16, h, e)
	goto B
r:
	l = d
	goto e
g:
	j = Fn9490(m, f&-8+24)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(f) < uint32(S) {
		goto C
	}
	T = S
D:
	U = T + 1
	if U != 0 {
		goto E
	}
F:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aB&64 != 0 {
		l = j
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aC - 1
	l = j
	goto e
C:
	T = f
	goto D
E:
	V = 16
	base.MemoryCopy(m, j+V, d+V, U)
	goto F
}
func Fn1211(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, d, b, A, B, C, D, E, l, n, o, F, G, H, I, e int32
	var p, g, J, q, c, K, L, N, r, O, P, s, Q, h, t, u int32
	var v, w, R, S, T, U, x, V, W, X, Y, Z, aa, ab, y, i int32
	var ac, j, ad, z, ae, af, ag, ah, ai, aj, ak, al, k, am, an, ao int32
	var ap, aq, ar, as, at, au int32
	_, _, _ = ag, ai, ak
	f = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -8
	D = Fn9565(m, B, 9291212, d+-48)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if l != 0 {
		goto d
	}
	e = f
e:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	g = Fn1571(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if g != 0 {
		goto f
	}
	q = 0
g:
	c = Fn12483(m, 9212236)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if c == 0 {
		k = 11
		goto c
	}
	L = Fn12689(m, 9165880)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = L
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	O = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if O != 0 {
		goto h
	}
	i = f
i:
	ac = *(*int32)(unsafe.Add(a, _consts[6]))
	j = Fn1545(m, l1, ac, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 9928960
	ae = 2
	*(*uint8)(unsafe.Add(a, uint32(z)+24)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = g
	if e != 0 {
		goto j
	}
k:
	if i == 0 {
		goto b
	}
	ak = Fn12514(m, c, i)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
a:
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if o != 0 {
		I = *(*int32)(unsafe.Add(a, uint32(o)))
		e = I
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	Fn11878(m, 0, 9036108, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
f:
	q = g + 8
	goto g
c:
	Fn1206(m, k, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ao = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[ao].(func(*base.Module, int32))(m, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ar = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[ar].(func(*base.Module, int32))(m, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn12484(m, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn1574(m, g)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s = Fn1554(m, P, r, d+-16, d+-20)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if s != 0 {
		k = s
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if h == 0 {
		goto l
	}
	t = Fn28022(m, h)
	a = m.M
	u = 0
	if u < t {
		goto m
	}
	v = u
n:
	w = v
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = Fn1350(m, q, h, w, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+48))
	x = Fn12496(m, c, S, U, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if x == 0 {
		k = 11
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+48))
	X = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[X].(func(*base.Module, int32))(m, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aa = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[aa].(func(*base.Module, int32))(m, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	i = x
	goto i
l:
	w = 0
	goto o
m:
	v = t
	goto n
j:
	ag = Fn1152(m, e, j, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn12514(m, c, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = c
	goto k
}
func Fn1580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, J, b, v, K, i, L, o, p, N, j, e, O, q, k, w int32
	var r, P, s, Q, R, x, S, y, z, A, B, t, C, l, u, T int32
	var c, d, U, V, W, g, X, Y, h, Z, D, E, F, G, aa, ab int32
	var ac, f, ad, H, I int32
	_ = Q
	n = 0
	J = m.G0
	b = J - 16
	m.G0 = b
	if l0 == n {
		i = n
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v == 0 {
		i = n
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	i = K
c:
	if i == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = i
f:
	p = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if p != 0 {
		goto g
	}
h:
	j = o
	e = 0
i:
	O = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(O-3) <= 1 {
		goto j
	}
	l = e
k:
	if l != 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, _consts[4]))
	f = ac
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ad&64 != 0 {
		goto m
	}
	H = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	I = 0
o:
	m.G0 = b + 16
	return I
e:
	Fn1206(m, 11, 1)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		I = -1
		goto o
	}
b:
	return 0
g:
	N = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(N-3) < 2 {
		o = p
		goto f
	}
	goto h
j:
	q = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if q != 0 {
		goto p
	}
	t = e
q:
	C = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if C != 0 {
		j = C
		e = t
		goto i
	}
	l = t
	goto k
p:
	k = Fn28022(m, q)
	a = m.M
	if e != 0 {
		goto r
	}
	s = k
s:
	Q = Fn11745(m, b+8, s, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = x
	z = s
	A = S
t:
	if k != 0 {
		goto u
	}
v:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = z
	t = B
	goto q
r:
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	r = w + k
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(r) < uint32(P) {
		y = e
		z = r
		A = w
		goto t
	}
	s = r
	goto s
u:
	base.MemoryCopy(m, y+A+16, q, k)
	goto v
l:
	u = 0
	T = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(l+T)+16)) = uint8(u)
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == u {
		f = u
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(U) <= uint32(d) {
		goto w
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if V&64 != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W != 1 {
		goto d
	}
	g = Fn9495(m, c, 1, d, 24)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	Y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Y & -513
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	f = g
	goto a
w:
	f = c
	goto a
d:
	h = Fn9490(m, d&-8+24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(d) < uint32(D) {
		goto x
	}
	E = D
y:
	F = E + 1
	if F != 0 {
		goto z
	}
A:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aa&64 == 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	f = h
	goto a
x:
	E = d
	goto y
z:
	G = 16
	base.MemoryCopy(m, h+G, c+G, F)
	goto A
B:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ab - 1
	goto C
m:
	H = 6
	goto n
}
func Fn1736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, b, d, w, L, N, O, l, g, e, x, n, y, z, o, A int32
	var p, B, q, C, r, D, s, P, E, F, f, c, t, Q, R, S int32
	var u, T, U, G, V, W, X, h, H, j, Y, Z, i, k, aa, ab int32
	var ac, ad, ae, I, af, ag, J, v int32
	K = m.G0
	b = K - 608
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if w != 0 {
		goto i
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if O != 45 {
		goto j
	}
	E = b + 96
	F = b + 608
	f = d + 32
	c = E
k:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if t == 0 {
		j = c
		goto c
	}
	if 95 <= uint32((t-32)&255) {
		goto l
	}
m:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(t)
	h = c + 1
n:
	if uint32(F-1) <= uint32(h) {
		j = h
		goto c
	}
	H = f + 1
	if uint32(H) < uint32(d+160) {
		f = H
		c = h
		goto k
	}
	j = h
c:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	Fn1776(m, 8550331, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
d:
	v = -1
f:
	m.G0 = b + 608
	return v
i:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	Fn1776(m, 8960054, b+80)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto d
	}
a:
	return 0
b:
	k = Fn28006(m, i, b+96, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if 256 <= uint32(k) {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	switch ad {
	case 0, 9, 10, 11, 12, 13, 32:
		goto p
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	Fn1776(m, 9261276, b+48)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
e:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(J)
	goto d
j:
	l = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if 0 < l {
		goto q
	}
	r = l
	D = l2
r:
	if r == 0 {
		i = D
		goto b
	}
	s = r
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = base.I32_extend8_s(s)
	Fn1776(m, 9268795, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto d
q:
	g = l
	e = l2 + 1
s:
	x = g & 255
	if uint32(x-9) < 5 {
		goto h
	}
	n = x - 32
	if 15 < uint32(n) {
		s = g
		goto g
	}
	if n == 0 {
		goto h
	}
	if int32(1)<<(uint(n)%32)&44032 == 0 {
		s = g
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(g)
	y = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if y <= 0 {
		i = e
		goto b
	}
	z = y
	o = e
t:
	A = z & 255
	if base.B2i32(5 <= uint32(A-9))&base.B2i32(A != 32) != 0 {
		i = o
		goto b
	}
	p = o + 1
	B = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if 0 < B {
		z = B
		o = p
		goto t
	}
	i = p
	goto b
u:
	r = q
	D = C - 1
	goto r
h:
	q = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	C = e + 1
	if 0 < q {
		g = q
		e = C
		goto s
	}
	goto u
v:
	if uint32(F-4) <= uint32(c) {
		j = c
		goto c
	}
	R = 92
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	u = 48
	T = int32(uint32(S)>>6) | u
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	G = 7
	V = int32(uint32(U)>>3)&G | u
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	X = W&G | u
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(X)
	h = c + 4
	goto n
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if Q&256 == 0 {
		goto v
	}
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	Fn1776(m, 9260763, b+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto e
p:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(k)
	I = 0
	if k != 0 {
		v = I
		goto f
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if af != 47 {
		v = I
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 47
	Fn1776(m, 8431602, b - -64)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, c, E, e, q, r, F, s, t, G, f, H, g, I, J, h int32
	var i, j, u, v, K, L, N, w, O, k, x, y, z, A, P, l int32
	var B, Q, n, R, S, T, U, V, o, W, p, X, Y, Z, d, C int32
	var aa, ab, ac, ad, ae, af, ag, ah, b int32
	D = m.G0
	c = D - 16
	m.G0 = c
	if l2 == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = Fn11258(m, E, 8624257, 6)
	a = m.M
	if e == 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if q == 10 {
		goto f
	}
	s = e
	t = q
g:
	if t&255 != 6 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	f = Fn648(m, G, c+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if f != 0 {
		goto h
	}
	g = 0
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	if I != 0 {
		b = g
		goto a
	}
	if l1&268435456 == 0 {
		goto i
	}
	Fn11805(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
a:
	m.G0 = c + 16
	return b
h:
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = Fn649(m, V, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if o == 0 {
		goto j
	}
	d = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ab = *(*int32)(unsafe.Add(a, _consts[10]))
	ac = Fn629(m, f, C+16, aa, d, d, o, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	Fn650(m, o)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if 0 <= ac {
		b = d
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[9]))
	if af != 0 {
		b = d
		goto a
	}
	if l1&268435456 != 0 {
		goto k
	}
	Fn11805(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = d
	goto a
i:
	Fn11805(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = g
	goto a
c:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	if i == h {
		l = h
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u == 1 {
		A = j
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(v)+24)))
	if K&252 == 204 {
		goto n
	}
	k = j
	x = u
o:
	switch x - 1 {
	case 0:
		A = k
		goto e
	case 1:
		goto p
	default:
		l = h
	}
d:
	B = l
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	Fn11882(m, 8753995, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	n = 0
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	if R != 0 {
		b = n
		goto a
	}
	if l1&268435456 != 0 {
		goto r
	}
	Fn11805(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = n
	goto a
f:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	t = F
	goto g
b:
	return 0
e:
	P = *(*int32)(unsafe.Add(a, uint32(A)+8))
	l = P + 16
	goto d
p:
	y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if y != 0 {
		goto t
	}
	z = 8676233
u:
	B = z
	goto q
n:
	L = *(*int32)(unsafe.Add(a, _consts[11]))
	N = *(*int32)(unsafe.Add(a, uint32(v)+16))
	w = *(*int32)(unsafe.Add(a, uint32(L+N<<2)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	k = w
	x = O
	goto o
t:
	z = y + 16
	goto u
r:
	Fn11805(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = n
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = g
	goto a
j:
	p = 0
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	if X != 0 {
		b = p
		goto a
	}
	if l1&268435456 != 0 {
		goto v
	}
	Fn11805(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = p
	goto a
v:
	Fn11805(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = p
	goto a
k:
	Fn11805(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = d
	goto a
}
func Fn1915(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, b, aa, H, ab, l, ac, n, c, ad, ae, o, af, I, ag, y int32
	var z, J, K, L, p, N, q, O, ah, A, ai, aj, ak, B, al, am int32
	var an, ao, P, ap, C, aq, ar, as, at, Q, au, D, av, aw, ax, ay int32
	var R, az, r, aA, s, aB, t, aC, aD, e, u, aE, h, S, d, f int32
	var v, w, i, aF, aG, aH, T, aI, U, aJ, V, aK, W, E, g, j int32
	var x, X, F, k, Y, G int32
	Z = m.G0
	b = Z - 48
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aa != 4 {
		goto k
	}
	n = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[12]))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ad == 8 {
		goto l
	}
	A = c
m:
	if A == 0 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Fn9530(m, 3, 1, aj+16, 0, n)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
k:
	H = 4
	Fn9529(m, H, H)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	l = 0
	Fn9530(m, 1, l, l, l, l)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		goto b
	}
a:
	return
d:
	B = l0 - -64
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if al == 4 {
		goto o
	}
	an = Fn9553(m, B, b+44, 2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto f
	}
	P = 0
	Fn9530(m, 9, 2, P, P, B)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
l:
	if c == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if o == c {
		goto d
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if af&1 != 0 {
		goto p
	}
	L = o
q:
	p = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = base.B2i32(p == c)
	if p == c {
		q = N
		goto e
	}
	if p != 0 {
		L = p
		goto q
	}
	q = N
e:
	O = q
r:
	if O != 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, _consts[12]))
	A = ah
	goto m
p:
	I = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if I == 0 {
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)+288))
	y = ag
	z = I - 1
t:
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	K = base.B2i32(J == c)
	if J == c {
		q = K
		goto e
	}
	if z != 0 {
		y = y + 4
		z = z - 1
		goto t
	}
	q = K
	goto e
s:
	O = 0
	goto r
n:
	Fn9530(m, 9, 1, 0, 18, n)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
f:
	C = l0 + 80
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aq == 4 {
		goto u
	}
	as = Fn9553(m, C, b+40, 3)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto g
	}
	Q = 0
	Fn9530(m, 9, 3, Q, Q, C)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
o:
	am = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am
	goto f
g:
	D = l0 + 96
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if av == 4 {
		goto v
	}
	ax = Fn9553(m, D, b+36, 4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto h
	}
	R = 0
	Fn9530(m, 9, 4, R, R, D)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
u:
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ar
	goto g
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 256 <= uint32(r) {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 256 <= uint32(s) {
		goto x
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if 256 <= uint32(t) {
		goto y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	e = *(*int32)(unsafe.Add(a, uint32(aD-8)))
	u = 0
	aE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	if aE == u {
		goto z
	}
	G = s<<8 + r<<16 + t + 0
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	goto b
v:
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw
	goto h
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = 255
	Fn9538(m, 2, 9238263, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 255
	Fn9538(m, 3, 9238263, b+16)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 255
	Fn9538(m, 4, 9238263, b+32)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
z:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 < h {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h + 1
	F = h
C:
	k = e + F<<2
	*(*int32)(unsafe.Add(a, uint32(k+1040))) = s
	*(*int32)(unsafe.Add(a, uint32(k+16))) = r
	*(*int32)(unsafe.Add(a, uint32(k+2064))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14]))) = u
	*(*int32)(unsafe.Add(a, uint32(k+3088))) = 0
	G = F
	goto i
j:
	G = Y
	goto i
A:
	S = -1
	d = e + 6200
	f = u
	v = S
	w = S
	i = 260100
D:
	aF = *(*int32)(unsafe.Add(a, uint32(d-3112)))
	if aF != 0 {
		goto E
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	if f == aG {
		g = v
		j = w
		x = i
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d-5160)))
	T = aH - s
	aI = *(*int32)(unsafe.Add(a, uint32(d-6184)))
	U = aI - r
	aJ = *(*int32)(unsafe.Add(a, uint32(d-4136)))
	V = aJ - t
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	W = aK - u
	E = T*T + U*U + V*V + W*W
	if i <= E {
		g = v
		j = w
		x = i
		goto c
	}
	if E != 0 {
		g = v
		j = f
		x = E
		goto c
	}
	Y = f
	goto j
F:
	if g != -1 {
		F = g
		goto C
	}
	if h == 256 {
		Y = j
		goto j
	}
	goto B
c:
	X = f + 1
	if h != X {
		d = d + 4
		f = X
		v = g
		w = j
		i = x
		goto D
	}
	goto F
E:
	g = f
	j = w
	x = i
	goto c
}
func Fn2484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var w, b, l, x, y, n, g, o, c, d, p, h, e, z, q, A int32
	var f, B, r, C, s, D, i, E, F, j, G, H, k, I, J, t int32
	var K, L, N, O, P, Q, u, R, S, v, T, U, V, W int32
	var X int64
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	l = Fn11264(m, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	Fn11270(m, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = b + 16
	if 0 < l3 {
		goto f
	}
g:
	q = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	A = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	f = Fn9465(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(f))) = 111669149697
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = C
	X = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s)+6)))
	if D&4 == r {
		k = s
		goto c
	}
	i = Fn9474(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	base.MemoryCopy(m, i, F, int32(156))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if G&64 != 0 {
		k = i
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = H + 1
	k = i
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	t = 0
	Fn10039(m, k, I, J, b - -64, 4, b, t, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if L != 0 {
		goto h
	}
i:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	switch P - 4 {
	case 0:
		goto j
	default:
	case 6:
		goto k
	}
d:
	Fn11805(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn11805(m, n)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn11805(m, b+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn11805(m, b+48)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		m.G0 = b + 80
		return
	}
a:
	return
f:
	g = 0
l:
	o = 1
	c = g + o
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l2+g<<(uint(o)%32)))))
	if d&64512 != 55296 {
		h = d
		e = c
		goto b
	}
	if l3 == c {
		h = d
		e = c
		goto b
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l2+c<<1))))
	if p&64512 != 56320 {
		h = d
		e = c
		goto b
	}
	h = d<<10 + p - 56613888
	e = g + 2
b:
	Fn9591(m, n, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e < l3 {
		g = e
		goto l
	}
	goto g
h:
	Fn2486(m, b - -64, l1, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn11805(m, b - -64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(l6))) = v
	goto d
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if R != 4 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = S
	goto e
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	v = Q
	goto e
}
func Fn3136(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, u, c, v, b, w, x, y, z, A, h, B, C, D, E, F int32
	var f, i, e, G, j, H, I, J, K, k, L, l, n, N, O, o int32
	var P, Q, R, p, q, S, T, U, V, r, W, X, Y, s, Z, aa int32
	var ab, ac, t, ad, ae, af, d int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap int64
	g = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	b = Fn2987(m, v, 72)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 16
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	y = Fn3147(m, b, l1, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if E == l0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if f != 37 {
		goto g
	}
	i = 0
h:
	if 36 < uint32(f) {
		goto i
	}
	e = f*40 + 20862240
j:
	if e == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	k = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 17 <= uint32(k) {
		goto l
	}
	l = e
m:
	n = Fn3126(m, K, l, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if n != 0 {
		p = n
		goto c
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(c))) = al
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = *(*int32)(unsafe.Add(a, uint32(O)+88))
	Fn3148(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2997(m, c+8, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn2997(m, c, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = c + 16
	return d
a:
	return 0
d:
	d = g
	goto b
e:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(c))) = ah
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = *(*int32)(unsafe.Add(a, uint32(A)+88))
	Fn3148(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn2997(m, c+8, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2997(m, c, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = g
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	q = 56
	S = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	T = Fn3002(m, b+q, l1+q, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto n
	}
	s = -64
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aa = Fn3002(m, b-s, l1-s, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto o
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(c))) = ap
	ac = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	Fn3148(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn2997(m, c+8, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn2997(m, c, t)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	d = 0
	goto b
f:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	p = F
	goto c
g:
	i = f
	goto h
i:
	e = i
	goto j
k:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(c))) = aj
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = *(*int32)(unsafe.Add(a, uint32(G)+88))
	Fn3148(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2997(m, c+8, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn2997(m, c, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = 0
	goto b
l:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	l = L
	goto m
n:
	am = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(c))) = an
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = *(*int32)(unsafe.Add(a, uint32(V)+88))
	Fn3148(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn2997(m, c+8, r)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn2997(m, c, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = 0
	goto b
o:
	d = b
	goto b
}
func Fn3239(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, e, v, w, c, d, f, n, x, g, o, y, z, A int32
	var B, h, p, C, q, r, s, D, t, E, u, i, F, G, H, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(k) < uint32(l2) {
		goto d
	}
e:
	return 0
d:
	l = k
f:
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(b) <= 127 {
		goto g
	}
	if 194727 < uint32(b) {
		goto a
	}
	if uint32(b) <= 65517 {
		goto h
	}
	if uint32(b) < 131210 {
		goto a
	}
	if uint32(b) < 172369 {
		goto i
	}
	if uint32(b) < 194708 {
		goto a
	}
	if b == 194727 {
		goto a
	}
	c = 25251568
	d = -389416
b:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(d+(c+b<<1)))))
	if f != 65535 {
		goto j
	}
a:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(x) < uint32(g+o) {
		goto l
	}
	if g != 0 {
		goto m
	}
n:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z + A
c:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = H + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if uint32(j) < uint32(l2) {
		l = j
		goto f
	}
	goto e
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != v {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
		w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*uint8)(unsafe.Add(a, uint32(w+e))) = uint8(b)
		goto c
	}
	return 15
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(B) < uint32(h+2) {
		goto o
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + p
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = 65535
	r = 157
	s = base.I32_div_u_s(f&q, r)
	D = s - 127
	*(*uint8)(unsafe.Add(a, uint32(C+h))) = uint8(D)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + p
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = t + E
	i = f - s*r
	if uint32(i&q) <= 62 {
		goto p
	}
	G = i + 98
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(G)
	goto c
h:
	if uint32(b-167) < 939 {
		goto q
	}
	if uint32(b) < 8211 {
		goto a
	}
	if uint32(b) < 40882 {
		goto r
	}
	if uint32(b) <= 64011 {
		goto a
	}
	c = 25166224
	d = -128024
	goto b
q:
	c = 25098992
	d = -334
	goto b
r:
	c = 25100880
	d = -16422
	goto b
i:
	c = 25169248
	d = -262420
	goto b
k:
	return 1
l:
	return 15
m:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, y+o, n, g)
	goto n
o:
	return 15
p:
	F = i | 64
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(F)
	goto c
}
func Fn3399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, r, s, t, h, u, v, w, i, x, y, b, z, A, B int32
	var C, D, E, F, g, G, j, H, I, k, J, l, n, K, L, o int32
	var N, O, c, P, Q, R, S, T, d, U int32
	var e, f int64
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch r {
	case 0:
		goto d
	default:
	case 9, 10, 12, 13, 32:
		goto e
	case 62:
		goto f
	}
g:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, S, l1, 41)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2533
	d = l1
b:
	U = m.G0
	m.G0 = U + 32
	return d
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if C != 1 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3119(m, D, E, 14)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	G = *(*int32)(unsafe.Add(a, uint32(g)+44))
	j = G | 4
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = j
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if H&16 != 0 {
		goto h
	}
	Fn3370(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = *(*int32)(unsafe.Add(a, uint32(k)+44))
	l = k
	n = J
i:
	if n&1 != 0 {
		goto j
	}
	o = l
k:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, l0, o, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c == 0 {
		goto l
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = R
	d = l2
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if s&16 == 0 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h)+44)))
	if u&1 != 0 {
		goto o
	}
	i = h
p:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
	if b == 0 {
		goto q
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = B
	d = l1 + 1
	goto b
e:
	d = l1 + 1
	goto b
m:
	Fn3370(m, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto n
	}
a:
	return 0
o:
	Fn3371(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = w
	goto p
q:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if A == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		d = l2
		goto b
	}
	d = l2
	goto b
h:
	l = g
	n = j
	goto i
j:
	Fn3371(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = L
	goto k
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if Q == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		d = l2
		goto b
	}
	d = l2
	goto b
}
func Fn3460(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, D, q, r, s, h, i, t, e, E, u, F, j, v, w, f int32
	var x, y, G, H, I, k, J, K, L, z, N, O, l, P, Q, b int32
	var R, A, n, o, B, g, S, p, T, c, U int32
	var d int64
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if q != 62 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = y
	if x == y {
		b = f
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if G&16 == 0 {
		goto f
	}
	k = f
g:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k)+44)))
	if J&1 != 0 {
		goto h
	}
	z = k
i:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, l0, z, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l
	if l != 0 {
		b = l
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if Q != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	c = l2
a:
	U = m.G0
	m.G0 = U + 32
	return c
d:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
m:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(A) < uint32(n+2) {
		goto n
	}
	p = n
o:
	T = 23901
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2588
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = p + 2
	c = l1
	goto a
e:
	r = 93
	if q != r {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(s) < uint32(h+1) {
		goto p
	}
	j = h
	v = r
q:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(v)
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = j + w
	c = l1 + w
	goto a
p:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	t = s - i + 4097
	e = Fn3535(m, i, t)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = e
	if e == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = e + t
	u = e + (h - i)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = u
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	j = u
	v = F
	goto q
b:
	return 0
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = R
	c = l1 + 1
	goto a
f:
	Fn3370(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = I
	goto g
h:
	Fn3371(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	z = L
	goto i
j:
	c = l2
	goto a
n:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	B = A - o + 4098
	g = Fn3535(m, o, B)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
	if g == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = g + B
	p = g + (n - o)
	goto o
}
func Fn3508(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, u, J, K, g, v, w, d, L, N, O, P, Q, x int32
	var e, y, R, S, T, U, z, V, A, W, b, c, X, Y, B, Z int32
	var aa, h, i, ab, ac, C, ad, ae, af, D, E, F, j, k, l, ag int32
	var f, n, ah, o, p, ai, q, G, aj, ak, al, am, H, I int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if t == 1 {
		goto h
	}
	u = 0
i:
	if u == 0 {
		goto j
	}
	g = r
k:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch v - 3 {
	case 0:
		w = 2621
		goto d
	case 1:
		goto l
	default:
	}
m:
	d = Fn3475(m, l0, l1, v)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if d == 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if Q != 4 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(x) <= 197 {
		goto o
	}
	e = 0
p:
	if e == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+92))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = Fn3539(m, S, T, y, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if z != 0 {
		goto q
	}
b:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = A
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if W&2 != 0 {
		goto r
	}
s:
	return 1
h:
	u = r
	goto i
j:
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	K = *(*int32)(unsafe.Add(a, uint32(J+t<<2-4)))
	g = K
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = w
	goto m
l:
	w = 2622
	goto d
a:
	return 0
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 8589934592
	N = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if N == 0 {
		goto t
	}
u:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(P)+144)) = 3
	return 1
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto u
o:
	e = x<<3 + 25485808
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = z
	goto b
r:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		goto v
	}
	B = A
w:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if Z != 161 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if aa != 4 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(h+c<<2-4)))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ab == 161 {
		goto x
	}
	C = c - 1
	if C == 0 {
		goto c
	}
	Fn3472(m, l0, l1, 22)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h+C<<2)))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	D = ae
	E = af
y:
	F = 2
	j = D
	k = c - F
	l = c<<(uint(F)%32) + h - 8
z:
	ag = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if E == ag {
		goto A
	}
	if k == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	aj = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if aj != 2 {
		j = G
		k = k - 1
		l = l - 4
		goto z
	}
c:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	al = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	return al
v:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+c<<2-4)))
	B = Y
	goto w
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if I == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I - 1
f:
	goto s
B:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H - 1
C:
	return 1
x:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ac == 4 {
		goto B
	}
	if c != 1 {
		D = i
		E = 161
		goto y
	}
	goto c
A:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if n != 0 {
		goto D
	}
g:
	return 1
D:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	o = ah + n<<2 - 4
	p = n
E:
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if j != ai {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p - 1
	goto g
G:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	goto g
F:
	q = p - 1
	if q != 0 {
		o = o - 4
		p = q
		goto E
	}
	goto G
	goto f
}
func Fn3513(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, aX, i, Y, j, aY, k, Z, l, aa, ab, aZ, ac, ad, a0, n int32
	var ae, af, ag, o, a1, ah, p, a2, a3, ai, aj, ak, a4, a5, al, a6 int32
	var a7, a8, c, q, a9, r, s, am, ba, bb, an, d, t, bc, u, v int32
	var bd, w, ao, ap, aq, ar, x, be, y, as, z, at, au, bf, av, aw int32
	var bg, A, ax, ay, az, B, bh, aA, C, bi, bj, aB, aC, aD, bk, bl int32
	var aE, bm, bn, bo, e, D, bp, E, F, aF, bq, br, aG, f, G, bs int32
	var H, I, bt, J, aH, K, bu, L, aI, N, aJ, aK, bv, aL, aM, bw int32
	var O, aN, aO, aP, P, bx, aQ, Q, by, bz, aR, aS, aT, bA, bB, aU int32
	var bC, bD, bE, g, R, bF, S, T, aV, bG, bH, aW, h, U, bI, V int32
	var W, bJ, X, bK, bL, bM int32
	_, _, _ = a3, bj, bz
	b = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if aX&1 != 0 {
		goto x
	}
	ao = b - 179
	if int32(1)<<(uint(ao)%32)&1251 != 0 {
		goto y
	}
	ap = 0
z:
	if ap == 0 {
		goto A
	}
B:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if x == 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(ar)))
	y = be + x<<2 - 4
	as = x
C:
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	at = *(*int32)(unsafe.Add(a, uint32(z)+12))
	au = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if base.B2i32(35 == au)&base.B2i32(at == 2) != 0 {
		aw = z
		goto D
	}
	bf = Fn3355(m, au, at, 64)
	a = m.M
	if bf != 0 {
		goto g
	}
	av = as - 1
	if av != 0 {
		y = y - 4
		as = av
		goto C
	}
g:
	aw = 0
D:
	if aw == 0 {
		goto E
	}
	A = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if ay == A {
		goto b
	}
	az = ay
	B = ax
F:
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	aA = *(*int32)(unsafe.Add(a, uint32(bh+az<<2-4)))
	C = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	switch C - 113 {
	case 0, 29, 30, 32, 41, 42, 43, 44:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 31, 33, 34, 35, 36, 37, 38, 39, 40:
		goto b
	default:
	}
	switch C - 44 {
	case 0, 9:
		goto h
	default:
	}
b:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(aD)))
	bl = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(bk+bl<<2-4)))
	bm = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if bm == 35 {
		goto G
	}
H:
	Fn3472(m, l0, l1, 22)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
I:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if D == 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	E = bp + D<<2 - 4
	F = D
J:
	aF = *(*int32)(unsafe.Add(a, uint32(E)))
	bq = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if bq != 35 {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if br != 2 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F - 1
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if G != 0 {
		goto K
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2614
	return 0
f:
	Fn3472(m, l0, l1, 1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	return 1
c:
	bK = Fn3510(m, l0, l1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	return bK
l:
	switch b - 31 {
	case 0, 9, 10:
		goto f
	case 1, 2, 3, 5, 6, 7, 8:
		goto c
	case 4:
		goto L
	default:
	}
	if b == 101 {
		goto f
	}
	goto c
x:
	i = b - 178
	if 11 < uint32(i) {
		goto l
	}
	if int32(1)<<(uint(i)%32)&2502 != 0 {
		goto f
	}
	if i != 0 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if j == 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(Y)))
	k = aY + j<<2 - 4
	Z = j
M:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if base.B2i32(35 == ab)&base.B2i32(aa == 2) != 0 {
		ad = l
		goto N
	}
	aZ = Fn3355(m, ab, aa, 64)
	a = m.M
	if aZ != 0 {
		goto m
	}
	ac = Z - 1
	if ac != 0 {
		k = k - 4
		Z = ac
		goto M
	}
m:
	ad = 0
N:
	if ad == 0 {
		goto O
	}
	n = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if af == n {
		goto d
	}
	ag = af
	o = ae
P:
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	ah = *(*int32)(unsafe.Add(a, uint32(a1+ag<<2-4)))
	p = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	switch p - 113 {
	case 0, 29, 30, 32, 41, 42, 43, 44:
		goto n
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 31, 33, 34, 35, 36, 37, 38, 39, 40:
		goto d
	default:
	}
	switch p - 44 {
	case 0, 9:
		goto n
	default:
	}
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	al = *(*int32)(unsafe.Add(a, uint32(a4+a5<<2-4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if a6 == 35 {
		goto Q
	}
R:
	Fn3472(m, l0, l1, 22)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
S:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q == 0 {
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	r = a9 + q<<2 - 4
	s = q
T:
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	ba = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if ba != 35 {
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if bb != 2 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s - 1
o:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t != 0 {
		goto U
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2614
	return 0
O:
	Fn3472(m, l0, l1, 25)
	a = m.M
	a0 = m.ExcPending
	if a0 == 0 {
		return 1
	}
a:
	return 0
n:
	if n == p {
		goto V
	}
W:
	a3 = Fn2957(m, o)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if aj != 0 {
		ag = aj
		o = ai
		goto P
	}
	goto d
V:
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if a2 == n {
		goto d
	}
	goto W
Q:
	a7 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if a7 == 2 {
		goto S
	}
	goto R
X:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto o
p:
	an = s - 1
	if an != 0 {
		r = r - 4
		s = an
		goto T
	}
	goto X
U:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	u = bc + t<<2 - 4
	v = t
Y:
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if bd != 25540088 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v - 1
	goto q
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	goto q
Z:
	w = v - 1
	if w != 0 {
		u = u - 4
		v = w
		goto Y
	}
	goto aa
y:
	ap = base.B2i32(uint32(ao) <= 10)
	goto z
A:
	aq = b - 35
	if 6 < uint32(aq) {
		goto c
	}
	if int32(1)<<(uint(aq)%32)&97 == 0 {
		goto c
	}
	goto B
E:
	Fn3472(m, l0, l1, 25)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	return 1
h:
	if A == C {
		goto ab
	}
ac:
	bj = Fn2957(m, B)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if aC != 0 {
		az = aC
		B = aB
		goto F
	}
	goto b
ab:
	bi = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if bi == A {
		goto b
	}
	goto ac
G:
	bn = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if bn == 2 {
		goto I
	}
	goto H
ad:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	goto i
j:
	aG = F - 1
	if aG != 0 {
		E = E - 4
		F = aG
		goto J
	}
	goto ad
K:
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	H = bs + G<<2 - 4
	I = G
ae:
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if bt != 25540088 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I - 1
	goto k
ag:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = J
	goto k
af:
	J = I - 1
	if J != 0 {
		H = H - 4
		I = J
		goto ae
	}
	goto ag
L:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if K == 0 {
		goto r
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aH)))
	L = bu + K<<2 - 4
	aI = K
ah:
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	aJ = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if base.B2i32(35 == aK)&base.B2i32(aJ == 2) != 0 {
		aM = N
		goto ai
	}
	bv = Fn3355(m, aK, aJ, 64)
	a = m.M
	if bv != 0 {
		goto r
	}
	aL = aI - 1
	if aL != 0 {
		L = L - 4
		aI = aL
		goto ah
	}
r:
	aM = 0
ai:
	if aM == 0 {
		goto aj
	}
	O = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if aO == O {
		goto e
	}
	aP = aO
	P = aN
ak:
	bx = *(*int32)(unsafe.Add(a, uint32(P)))
	aQ = *(*int32)(unsafe.Add(a, uint32(bx+aP<<2-4)))
	Q = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	switch Q - 113 {
	case 0, 29, 30, 32, 41, 42, 43, 44:
		goto s
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 31, 33, 34, 35, 36, 37, 38, 39, 40:
		goto e
	default:
	}
	switch Q - 44 {
	case 0, 9:
		goto s
	default:
	}
e:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(aT)))
	bB = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(bA+bB<<2-4)))
	bC = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if bC == 35 {
		goto al
	}
am:
	Fn3472(m, l0, l1, 22)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
an:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if R == 0 {
		goto t
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	S = bF + R<<2 - 4
	T = R
ao:
	aV = *(*int32)(unsafe.Add(a, uint32(S)))
	bG = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if bG != 35 {
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if bH != 2 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = T - 1
t:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if U != 0 {
		goto ap
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2614
	return 1
aj:
	Fn3472(m, l0, l1, 25)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	return 1
s:
	if O == Q {
		goto aq
	}
ar:
	bz = Fn2957(m, P)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if aS != 0 {
		aP = aS
		P = aR
		goto ak
	}
	goto e
aq:
	by = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if by == O {
		goto e
	}
	goto ar
al:
	bD = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	if bD == 2 {
		goto an
	}
	goto am
as:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	goto t
u:
	aW = T - 1
	if aW != 0 {
		S = S - 4
		T = aW
		goto ao
	}
	goto as
ap:
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	V = bI + U<<2 - 4
	W = U
at:
	bJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if bJ != 25540088 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = W - 1
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = X
	goto v
au:
	X = W - 1
	if X != 0 {
		V = V - 4
		W = X
		goto at
	}
	goto w
	goto w
}
func Fn3882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, D, E, p, q, h, r, i, b, F, s, j, G, t, u, c int32
	var f, H, v, I, J, K, L, w, x, k, y, l, d, N, z, n int32
	var A, O, o, e, g, P, B, Q, R, S, T int32
	if base.B2i32(1 < l3-l0)&base.B2i32(2 <= uint32(l2)) == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	p = D | E<<8
	if p == 65534 {
		goto c
	}
	w = 2
	if uint32(l1) <= uint32(w) {
		goto d
	}
	x = l1
e:
	if p == 65279 {
		goto f
	}
	k = l1
g:
	y = l3 - (l0 + k)
	if uint32(l2) < uint32(y) {
		goto h
	}
	l = y
i:
	if 2 <= uint32(l) {
		goto j
	}
k:
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	return N
b:
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	return C
c:
	q = 2
	if uint32(l1) <= uint32(q) {
		goto l
	}
	h = l1
m:
	r = l3 - (l0 + h)
	if uint32(l2) < uint32(r) {
		goto n
	}
	i = r
o:
	if 2 <= uint32(i) {
		goto p
	}
q:
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	return F
r:
	s = b + i&-2
	if uint32(l3) < uint32(s) {
		goto s
	}
	j = s
t:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j-1))))
	if G&252 == 216 {
		goto u
	}
	t = 0
v:
	u = j + t
	c = u - b
	if 2 <= uint32(c) {
		goto w
	}
	if b == u {
		goto x
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	L = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[16])))
	return L
l:
	h = q
	goto m
n:
	i = l2
	goto o
p:
	b = l0 + h&-2
	if 1 < l3-b {
		goto r
	}
	goto q
s:
	j = l3
	goto t
u:
	t = -2
	goto v
w:
	f = Fn9493(m, c, 1, 24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	v = f + 16
	if c != 0 {
		goto y
	}
z:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(v+c))) = uint8(I)
	return f
a:
	return 0
y:
	base.MemoryCopy(m, v, b, c)
	goto z
x:
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	return J
A:
	z = d + l&-2
	if uint32(l3) < uint32(z) {
		goto B
	}
	n = z
C:
	A = n - 2
	O = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if O&252 == 216 {
		goto D
	}
	o = n
E:
	e = o - d
	if 2 <= uint32(e) {
		goto F
	}
	if d == o {
		goto G
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	T = *(*int32)(unsafe.Add(a, uint32(S<<2)+uint32(_consts[16])))
	return T
d:
	x = w
	goto e
f:
	k = x
	goto g
h:
	l = l2
	goto i
j:
	d = l0 + k&-2
	if 1 < l3-d {
		goto A
	}
	goto k
B:
	n = l3
	goto C
D:
	o = A
	goto E
F:
	g = Fn9493(m, e, 1, 24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	B = g + 16
	if e != 0 {
		goto H
	}
I:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(B+e))) = uint8(Q)
	return g
H:
	base.MemoryCopy(m, B, d, e)
	goto I
G:
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	return R
}
func Fn3950(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, B, C, D, n, E, F, G, h, i, H, I, J, K, L int32
	var N, O, P, j, o, Q, R, S, T, U, f, p, q, V, W, g int32
	var X, r, d, e, s, t, Y, u, v, Z, k, l, w, x, aa, y int32
	var ab, ac, ad, ae, z, A int32
	var af, ag, ah int64
	c = m.G0
	b = c + -64
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	D = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -12
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + -8
	if C == 8 {
		goto d
	}
	n = 0
e:
	E = Fn9566(m, B, n, 9227545, c+-32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	i = *(*int32)(unsafe.Add(a, uint32(h-8)))
	if i == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(K) <= 1 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = *(*int32)(unsafe.Add(a, uint32(o)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+100))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if P != S {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	V = *(*int32)(unsafe.Add(a, uint32(q)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+132))
	g = m.T0[W].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if g != 0 {
		goto i
	}
	A = 2
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
b:
	m.G0 = b - -64
	return
d:
	n = l0 + 16
	goto e
a:
	return
f:
	H = *(*int32)(unsafe.Add(a, uint32(h)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	Fn11878(m, 0, 8916315, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
g:
	L = *(*int32)(unsafe.Add(a, uint32(h)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	Fn11878(m, 0, 8895217, c+-48)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
h:
	Fn11881(m, 8467683, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
i:
	if f == 0 {
		goto c
	}
	r = 0
	if f != 1 {
		goto k
	}
	l = r
l:
	w = p + l<<4
	ah = *(*int64)(unsafe.Add(a, uint32(w)))
	x = g + l*24
	aa = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(x))) = ah
c:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+68))
	ad = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, y, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto m
	}
	z = 3
n:
	A = z
	goto j
k:
	d = p
	e = g
	s = r
o:
	af = *(*int64)(unsafe.Add(a, uint32(d)))
	t = 8
	Y = *(*int32)(unsafe.Add(a, uint32(d+t)))
	*(*int32)(unsafe.Add(a, uint32(e+t))) = Y
	*(*int64)(unsafe.Add(a, uint32(e))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(d+16)))
	u = 32
	v = 24
	Z = *(*int32)(unsafe.Add(a, uint32(d+v)))
	*(*int32)(unsafe.Add(a, uint32(e+u))) = Z
	*(*int64)(unsafe.Add(a, uint32(e+v))) = ag
	k = s + 2
	if f&-2 != k {
		d = d + u
		e = e + 48
		s = k
		goto o
	}
	if f&1 == 0 {
		goto c
	}
	l = k
	goto l
m:
	z = 2
	goto n
}
func Fn4015(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, u, v, w, g, x, y, z, e, f, A, B, C, D, E int32
	var F, G, d, h, i, H, j, I, k, J, l, K, L, n, N, o int32
	var p, O, P, Q, R, S, q, T, U, V, W, r, X, Y, Z, aa int32
	var s, ab, ac, ad, ae, t, af, ag, ah, ai, aj int32
	c = m.G0
	b = c + -64
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	w = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + -16
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + -8
	if v == 8 {
		goto e
	}
	g = 0
f:
	x = Fn9566(m, u, g, 8713218, c+-32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(z)))
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(D) <= 1 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	switch h {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L == 8 {
		goto k
	}
	n = 2
l:
	Fn9538(m, n, 9108868, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
e:
	g = l0 + 16
	goto f
a:
	return
g:
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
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
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	Fn11878(m, 0, 8895217, c+-48)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
c:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(p)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+124))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, p, h, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
n:
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(i)
	o = c + -12
	goto c
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if 2 <= uint32(k) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	o = c + -12
	goto c
i:
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(i) < 2 {
		goto n
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if H == 8 {
		goto p
	}
	j = 3
q:
	Fn9538(m, j, 9091472, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
p:
	j = 2
	goto q
o:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if J == 8 {
		goto r
	}
	l = 3
s:
	Fn9538(m, l, 9108950, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
r:
	l = 2
	goto s
k:
	n = 1
	goto l
m:
	S = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if S&1 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(q)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+108))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+116))
	Z = m.T0[Y].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+108))
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+112))
	ah = m.T0[ag].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn4099(m, Z, ad, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4221(m *base.Module, l0 int32) {
	a := m.M
	var I, J, h, d, i, l, K, j, n, o, p, L, q, r, N, O int32
	var P, Q, s, R, S, T, U, t, u, v, w, x, V, y, z, e int32
	var A, W, b, B, X, Y, C, Z, g, aa, ab, D, ac, ad, c, ae int32
	var af, ag, E, ah, ai, aj, ak, al, F, am, G, an, k, f, ao, ap int32
	var aq, H, ar int32
	I = m.G0
	m.G0 = I - 32
	J = m.G0
	if J < 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h&4194304 != 0 {
		goto k
	}
	v = h
l:
	if v&4194304 != 0 {
		goto m
	}
	y = l0
	z = l0 + 8
n:
	e = y
o:
	A = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if A&4194304 != 0 {
		goto p
	}
	if A&16777216 == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, _consts[19]))
	X = *(*int32)(unsafe.Add(a, uint32(B)+128))
	if uint32(b) < uint32(X) {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(B)+132))
	if uint32(Y) <= uint32(b) {
		goto e
	}
	f = b
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	ao = *(*int32)(unsafe.Add(a, _consts[20]))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+264)))
	if ap != 0 {
		goto c
	}
	Fn4215(m, f)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
c:
	H = e + 8
	if uint32(H) < uint32(z) {
		e = H
		goto o
	}
	ar = m.G0
	m.G0 = ar + 32
	return
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h&1048576 == 0 {
		goto q
	}
r:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = Fn4231(m, d, N<<3|4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = Q & -1048577
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	t = s
	u = O
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	v = t
	goto l
t:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = Fn4229(m, d, R<<3|4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = U
	u = S
	goto s
q:
	i = *(*int32)(unsafe.Add(a, _consts[21]))
	if i == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if l <= 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	j = K
	n = l
u:
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if uint32(d) < uint32(p) {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(p+L) <= uint32(d) {
		goto f
	}
	r = 1
v:
	if r == 0 {
		goto t
	}
	goto r
d:
	r = 0
	goto v
f:
	q = n - 1
	if q != 0 {
		j = j + 4
		n = q
		goto u
	}
	goto d
a:
	return
m:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = w + 4
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	y = x
	z = x + V<<3
	goto n
p:
	Fn4221(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
e:
	C = Fn11333(m, 25545976, base.I32_rotl(b, int32(29)))
	a = m.M
	if C == 0 {
		goto w
	}
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	g = Z
x:
	if g != 0 {
		goto y
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn4231(m, b, ad+17)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if af&64 != 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	E = ag - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto g
	}
	Fn9443(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
g:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ai == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = 86
	am = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if am != 0 {
		k = F
		goto h
	}
	G = *(*int32)(unsafe.Add(a, _consts[20]))
	if G != 0 {
		goto B
	}
i:
	k = 342
h:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k | al&512
	f = c
	goto b
w:
	g = 0
	goto x
y:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aa&64 != 0 {
		f = g
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	D = ab - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		f = g
		goto b
	}
	Fn9443(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	f = g
	goto b
z:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = Fn11775(m, c+16, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak
	goto A
B:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(G)+264)))
	if an != 0 {
		k = F
		goto h
	}
	goto i
	goto i
}
func Fn4511(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, k, A, g, B, C, l, n, D, E, h, o, p, F int32
	var q, r, G, H, I, J, K, d, c, L, e, N, s, O, P, Q int32
	var R, f, S, t, T, U, V, W, X, u, Y, v, i, Z, j, aa int32
	var w, ab, x int64
	y = m.G0
	b = y - 80
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if z != 1 {
		goto f
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 1 {
		goto g
	}
	n = l0 + 48
	D = Fn9633(m, n, b+32, b+12, b+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h != 0 {
		goto h
	}
	o = 9
i:
	if h != 0 {
		goto j
	}
	p = 13
k:
	Fn9530(m, o, 1, h, p, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
f:
	k = 1
	Fn9529(m, k, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 0
	Fn9530(m, 1, g, g, g, g)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto b
	}
a:
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q-8)))
	G = *(*int32)(unsafe.Add(a, uint32(r)+60))
	if G == 0 {
		goto l
	}
	d = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = d + 28
	L = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if L != 0 {
		goto m
	}
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if W == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = X
	ab = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ab
	x = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	if base.I32_wrap_i64(x) == 25639048 {
		goto o
	}
p:
	i = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if i != 0 {
		goto q
	}
r:
	j = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if j == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aa + 1
	goto b
g:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	goto e
h:
	o = 11
	goto i
j:
	p = 0
	goto k
l:
	H = *(*int32)(unsafe.Add(a, uint32(q)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 16
	Fn11878(m, 0, 8895041, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn9628(m, b+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
m:
	e = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if e == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	s = N - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s == 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if P&-1008 != 0 {
		goto c
	}
	Fn11215(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	Fn9628(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if f == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	t = S - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t == 0 {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if U&-1008 != 0 {
		goto d
	}
	Fn11215(m, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(c))) = w
	goto n
s:
	Fn11600(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
t:
	Fn11600(m, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
o:
	u = Fn9474(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, u, v, int32(156))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	goto p
q:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Z + 1
	goto r
}
func Fn4704(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, ak, j, I, r, J, s, t, al, K, am, f, L, N, O, P int32
	var u, g, v, h, w, an, ao, x, Q, R, S, k, l, ap, aq, ar int32
	var T, c, as, U, at, y, V, au, av, aw, W, X, ax, ay, az, Y int32
	var z, A, aA, b, aB, aC, aD, aE, Z, aF, aG, B, C, aH, aa, D int32
	var ab, n, o, aI, ac, aJ, aK, ad, E, ae, F, G, aL, aM, af, aN int32
	var aO, aP, ag, H, ah, aQ, aR, aS, aT, aU, aV, aW, p, aX, aY, ai int32
	var aZ, i, a0, a1, aj, q, a2, d int32
	_ = aF
	e = 0
	ak = m.G0
	j = ak - 16
	m.G0 = j
	I = *(*int32)(unsafe.Add(a, _consts[23]))
	if I != 0 {
		f = I
		goto e
	}
	r = 0
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	if J == r {
		f = r
		goto e
	}
	s = J
l:
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if t != 0 {
		goto m
	}
n:
	K = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if K != 0 {
		s = K
		goto l
	}
	f = r
e:
	if f == 0 {
		d = e
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(L) < 7 {
		d = e
		goto a
	}
	N = f + 16
	O = 9215587
	P = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if P != 0 {
		goto o
	}
	S = O
p:
	k = S
	l = 0
f:
	ap = Fn27873(m, l)
	a = m.M
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ar = Fn27873(m, aq)
	a = m.M
	if ap-ar != 0 {
		d = e
		goto a
	}
	T = 0
	c = Fn4841(m, N, L, T, 2, T)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if c == 0 {
		d = e
		goto a
	}
	U = c + 16
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = 0
	V = Fn4882(m, U, at, y, y, y)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if V == 0 {
		goto q
	}
	if l1 != 0 {
		goto r
	}
	A = V + 36
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = Fn4839(m, l0+16, aA, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aC == 47 {
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Z == 0 {
		goto t
	}
	B = Z
u:
	C = *(*int32)(unsafe.Add(a, uint32(A)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(C+(aH|B)<<2)))
	if aa == -1 {
		goto v
	}
	D = aa + C
	ab = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ab == b {
		F = D
		goto h
	}
	n = D
	o = ab
w:
	aI = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aI != B {
		goto g
	}
	if o == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ac != aJ {
		goto g
	}
	aK = Fn28009(m, o+16, b+16, ac)
	a = m.M
	if aK == 0 {
		F = n
		goto h
	}
g:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ad == -1 {
		goto x
	}
	E = ad + C
	ae = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if ae != b {
		n = E
		o = ae
		goto w
	}
	F = E
h:
	G = F
i:
	if G != 0 {
		goto j
	}
y:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aL&64 != 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	af = aM - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	if af != 0 {
		goto k
	}
	Fn9443(m, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
k:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aO&64 != 0 {
		goto z
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = aP - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	H = 0
	if ag == H {
		q = H
		goto c
	}
	d = H
a:
	m.G0 = j + 16
	return d
A:
	am = *(*int32)(unsafe.Add(a, uint32(t)+104))
	f = am
	goto e
m:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if al != 1 {
		goto A
	}
	goto n
o:
	u = f + 17
	g = O
	v = 6
	h = P
B:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if w == 0 {
		k = g
		l = h
		goto f
	}
	if v == 0 {
		k = g
		l = h
		goto f
	}
	if h != w {
		goto C
	}
D:
	x = 1
	Q = g + x
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if R != 0 {
		u = u + x
		g = Q
		v = v - x
		h = R
		goto B
	}
	S = Q
	goto p
C:
	an = Fn27873(m, h)
	a = m.M
	ao = Fn27873(m, w)
	a = m.M
	if an != ao {
		k = g
		l = h
		goto f
	}
	goto D
b:
	return 0
c:
	Fn9443(m, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	d = q
	goto a
q:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if av&64 != 0 {
		d = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	W = aw - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W == 0 {
		q = e
		goto c
	}
	d = e
	goto a
d:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a0&64 != 0 {
		d = i
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		d = i
		goto a
	}
	q = i
	goto c
r:
	X = Fn4881(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if X != 0 {
		i = X
		goto d
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ay&64 != 0 {
		goto E
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = az - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	z = 0
	if Y == z {
		q = z
		goto c
	}
	d = z
	goto a
E:
	d = 0
	goto a
j:
	ah = b + 16
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if aQ == 47 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	aV = Fn11854(m, 4096, 9032305, j)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	p = aV
G:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aX&64 != 0 {
		i = p
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	ai = aY - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	if ai != 0 {
		i = p
		goto d
	}
	Fn9443(m, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	i = p
	goto d
s:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aE = Fn11258(m, A, b+17, aD-1)
	a = m.M
	if aE == 0 {
		goto y
	}
	goto j
t:
	aF = Fn11774(m, b)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = aG
	goto u
v:
	G = 0
	goto i
x:
	G = 0
	goto i
z:
	d = 0
	goto a
F:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aT = Fn11788(m, 9215587, 7, U, aR, ah, aS)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	p = aT
	goto G
}
func Fn4747(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, r, s, d, t, u, c, e, v, f, w, x int32
	var g, y, z, h, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, i, O, P, j, Q, R, S, T, U, V, W, X, Y, k, Z int32
	var aa, ab, ac, l, ad, ae, af, ag, ah, ai, aj int32
	_, _, _, _, _, _, _ = w, A, H, U, ab, ae, ai
	n = m.G0
	b = n - 96
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 84
	r = Fn9565(m, p, 9291201, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(d)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	c = d - u
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto e
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(e)+228)))
	y = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if y != 1 {
		goto c
	}
	if g&128 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[27]))
	h = 0
	A = Fn10008(m, z, h, 8402222, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
a:
	return
e:
	v = *(*int32)(unsafe.Add(a, _consts[25]))
	f = 0
	w = Fn10008(m, v, f, 8490653, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
c:
	if g&256 == 0 {
		goto d
	}
	C = Fn4885(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != -1 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int32)(unsafe.Add(a, _consts[28]))
	H = Fn10008(m, G, 0, 8787984, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
d:
	J = Fn11261(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	L = *(*int32)(unsafe.Add(a, uint32(b)+92))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	P = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	j = Fn9188(m, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	if j == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+92))
	X = Fn7046(m, W, 3601, b+60)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto g
	}
	ai = Fn9235(m, k, 3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
f:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	T = *(*int32)(unsafe.Add(a, _consts[28]))
	U = Fn10008(m, T, 0, 8832356, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
g:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(Z)+184)) = k
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = Fn4823(m, aa, b+88)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	ad = *(*int32)(unsafe.Add(a, _consts[28]))
	ae = Fn10008(m, ad, 0, 8580673, b+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9443(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4875(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, ag, ah, g, h, ai, F, aj, ak, k, al, G, e, f, am, t int32
	var an, H, ao, I, ap, i, J, aq, K, ar, as, at, b, au, L, d int32
	var N, av, aw, u, v, ax, O, w, P, l, n, ay, Q, az, aA, R int32
	var x, S, y, o, aB, T, U, aC, aD, z, A, aE, V, B, W, p int32
	var q, aF, X, aG, aH, Y, C, Z, D, r, aa, s, ab, aI, ac, E int32
	var ad, aJ, ae, af, aK, j int32
	_, _ = av, aC
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ag == 47 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	k = ak + 16
	al = Fn28022(m, k)
	a = m.M
	G = Fn28010(m, k, 47, al+1)
	a = m.M
	if G != 0 {
		goto m
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if as&64 == 0 {
		goto n
	}
o:
	b = c
c:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	L = au + 36
	d = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N == 0 {
		goto p
	}
	u = N
q:
	v = *(*int32)(unsafe.Add(a, uint32(L)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = *(*int32)(unsafe.Add(a, uint32(v+(ax|u)<<2)))
	if O == -1 {
		goto r
	}
	w = O + v
	P = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if P == d {
		y = w
		goto f
	}
	l = w
	n = P
s:
	ay = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ay != u {
		goto d
	}
	if n == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)+12))
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Q != az {
		goto d
	}
	aA = Fn28009(m, n+16, d+16, Q)
	a = m.M
	if aA == 0 {
		y = l
		goto f
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if R == -1 {
		goto t
	}
	x = R + v
	S = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if S != d {
		l = x
		n = S
		goto s
	}
	y = x
f:
	o = y
g:
	if o == 0 {
		goto u
	}
	aa = o
v:
	s = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ab&64 != 0 {
		j = s
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = aI - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if ac != 0 {
		j = s
		goto a
	}
	if ab&128 == 0 {
		af = s
		goto h
	}
	Fn28045(m, b)
	a = m.M
	return s
l:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = ah - 1
	h = Fn9490(m, g&-8+24)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	F = h + 16
	if g != 0 {
		goto w
	}
x:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(g+F))) = uint8(aj)
	b = h
	goto c
b:
	return 0
w:
	base.MemoryCopy(m, F, c+17, g)
	goto x
m:
	e = G - k
	f = Fn9490(m, e&-8+24)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	t = f + 16
	if e != 0 {
		goto y
	}
z:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(e+t))) = uint8(an)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ao = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = Fn11788(m, t, e, 9216739, 1, H+16, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	J = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if J&64 != 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	K = aq - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto i
	}
	if J&128 != 0 {
		goto A
	}
	Fn9443(m, i)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f
	b = I
	goto c
y:
	base.MemoryCopy(m, t, k, e)
	goto z
A:
	Fn28045(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f
	b = I
	goto c
n:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
	goto o
a:
	return j
h:
	Fn9443(m, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	j = af
	goto a
B:
	E = 0
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ad&64 != 0 {
		j = E
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae != 0 {
		j = E
		goto a
	}
	if ad&128 == 0 {
		af = E
		goto h
	}
	Fn28045(m, b)
	a = m.M
	return 0
p:
	av = Fn11774(m, d)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = aw
	goto q
r:
	o = 0
	goto g
t:
	o = 0
	goto g
u:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	T = aB + 36
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U == 0 {
		goto C
	}
	z = U
D:
	A = *(*int32)(unsafe.Add(a, uint32(T)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = *(*int32)(unsafe.Add(a, uint32(A+(aE|z)<<2)))
	if V == -1 {
		goto E
	}
	B = V + A
	W = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if W == b {
		D = B
		goto j
	}
	p = B
	q = W
F:
	aF = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aF != z {
		goto e
	}
	if q == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if X != aG {
		goto e
	}
	aH = Fn28009(m, q+16, b+16, X)
	a = m.M
	if aH == 0 {
		D = p
		goto j
	}
e:
	Y = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if Y == -1 {
		goto G
	}
	C = Y + A
	Z = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if Z != b {
		p = C
		q = Z
		goto F
	}
	D = C
j:
	r = D
k:
	if r == 0 {
		goto B
	}
	aa = r
	goto v
C:
	aC = Fn11774(m, b)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = aD
	goto D
E:
	r = 0
	goto k
G:
	r = 0
	goto k
}
func Fn5412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var n, a, f, o, d, p, q, g, r, h, s, i, t, u, j, k int32
	var e, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, l, O, P, c int32
	n = m.G0
	a = n - 96
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+88)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = 0
	f = 1
	*(*uint8)(unsafe.Add(b, uint32(a)+51)) = uint8(f)
	*(*uint8)(unsafe.Add(b, uint32(a)+50)) = uint8(f)
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a+16))) = a + 76
	*(*int32)(unsafe.Add(b, uint32(a+20))) = a + 56
	*(*int32)(unsafe.Add(b, uint32(a+24))) = a + 51
	*(*int32)(unsafe.Add(b, uint32(a+28))) = a + 52
	*(*int32)(unsafe.Add(b, uint32(a+32))) = a + 50
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 72
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a - -64
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 68
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = a + 60
	d = -1
	p = Fn9565(m, o, 9289273, a)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		c = d
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(a)+51)))
	if g == 0 {
		goto d
	}
e:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(a)+50)))
	if h != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(a)+52))
	if 0 <= s {
		goto c
	}
f:
	i = 0
	Fn8929(m, i, 2, 9220250, i)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = d
b:
	m.G0 = a + 96
	return c
a:
	return 0
c:
	u = *(*int32)(unsafe.Add(b, uint32(a)+76))
	j = *(*int32)(unsafe.Add(b, uint32(u)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+24))
	if k <= 0 {
		c = d
		goto b
	}
	e = 1
	Fn5445(m, a+80, g<<(uint(e)%32)^6+(h<<(uint(e)%32)^2)+k<<(uint(e)%32), 9064884, 10)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn5446(m, a+80, 9064899, 5)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(a)+72))
	y = *(*int32)(unsafe.Add(b, uint32(a)+64))
	Fn5446(m, a+80, x, y)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(a)+68))
	B = *(*int32)(unsafe.Add(b, uint32(a)+60))
	Fn5446(m, a+80, A, B)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(a)+51)))
	if D == 0 {
		goto g
	}
h:
	H = int32(*(*uint8)(unsafe.Add(b, uint32(a)+50)))
	if H == 0 {
		goto i
	}
j:
	L = Fn5411(m, a+80, j, l1, l4)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(a)+80))
	if L < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = l
	P = *(*int32)(unsafe.Add(b, uint32(a)+84))
	*(*int32)(unsafe.Add(b, uint32(l3))) = P
	c = 0
	goto b
d:
	r = *(*int32)(unsafe.Add(b, uint32(a)+56))
	if r < 0 {
		goto f
	}
	goto e
g:
	Fn5446(m, a+80, 9024139, 5)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(a)+56))
	Fn5481(m, a+80, F)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto h
i:
	Fn5446(m, a+80, 9087803, 5)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(a)+52))
	Fn5481(m, a+80, J)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto j
k:
	Fn9443(m, l)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = d
	goto b
}
func Fn5580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, i, j, q, D, n, r, s, k, t, o, d, E, F, G int32
	var H, I, l, J, u, e, v, K, p, L, f, w, x, c, N, y int32
	var O, P, z, Q, A, R, S, T, U, g, V, B, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, h int32
	C = m.G0
	b = C - 16
	m.G0 = b
	i = -1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j == 0 {
		h = i
		goto b
	}
	q = l1 + 16
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	s = base.I32_rem_u_s(D, r)
	k = 0
	t = n
	o = r
f:
	d = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(s) < uint32(k) {
		l = o
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(E+k) <= uint32(s) {
		l = o
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = Fn5550(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	l = I
e:
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = J + k
	if uint32(u) < uint32(l) {
		k = u
		t = d
		o = l
		goto f
	}
h:
	v = 0
	Fn8929(m, v, 2, 8839801, v)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = i
b:
	m.G0 = b + 16
	return h
i:
	p = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if p == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+12))
	f = L
	w = p + 16
k:
	x = f + j
	c = Fn9490(m, x&-8+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	y = c + 16
	if f != 0 {
		goto l
	}
m:
	if j != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	O = Fn5476(m, e, 0, b+12, 9038984, 9053415, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z&64 != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	A = Q - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto c
	}
	if z&128 != 0 {
		goto p
	}
	Fn9443(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = Fn5451(m, e, S, O)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 0 <= T {
		goto q
	}
r:
	B = 0
	Fn8929(m, B, 2, 8596610, B)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	h = i
	goto b
g:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto i
	}
	goto h
a:
	return 0
j:
	f = 17
	w = 22814576
	goto k
l:
	base.MemoryCopy(m, y, w, f)
	goto m
n:
	base.MemoryCopy(m, f+y, q, j)
	goto o
p:
	Fn28045(m, c)
	a = m.M
	goto c
s:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ab != 2 {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ac != 58 {
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if ad != 49 {
		goto d
	}
	Fn9443(m, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	h = 0
	goto b
q:
	g = Fn5463(m, e, b+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if g != 0 {
		goto s
	}
	goto r
d:
	Fn9443(m, g)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = i
	goto b
}
func Fn5916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, t, e, b, u, v, w, x, y, z, A, B, C, f, D, E int32
	var F, G, H, I, J, K, g, L, N, O, P, Q, R, n, h, o int32
	var S, T, p, d, U, c, i, V, W, X, q, Y, Z, aa, j, ab int32
	var k, ac, ad, ae, af, r, l int32
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if s != 0 {
		goto g
	}
	e = 0
h:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[29])))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30])))
	if u != 2 {
		goto f
	}
	v = Fn5915(m, b, 9352123, 16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto f
	}
	return -1
g:
	t = int32(*(*int16)(unsafe.Add(a, uint32(l0)+10)))
	e = t
	goto h
f:
	switch e {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	Q = Fn5931(m, l0, l1, l2, base.B2i32(e == 3))
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto c
	}
	return 0
a:
	return 0
c:
	n = -1
	if l3 != 0 {
		l = n
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	o = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if o == 0 {
		l = n
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	T = *(*int32)(unsafe.Add(a, uint32(h)+16))
	p = o
	d = T
k:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if U == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == b {
		goto b
	}
	if i == 0 {
		goto b
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c)+36)))
	if V != 0 {
		goto b
	}
	W = Fn5550(m, i)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if Y == 0 {
		goto b
	}
	Z = Fn5448(m, q, 0, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	k = Fn9245(m, ab, l1, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if 0 < k {
		goto l
	}
m:
	if l2 != k {
		goto b
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[32]))) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[29]))) = af
	return 0
j:
	if b == 0 {
		goto d
	}
	F = Fn5550(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H == 0 {
		goto d
	}
	I = Fn5448(m, b, 0, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	g = Fn9245(m, K, l1, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if 0 < g {
		goto n
	}
o:
	if l2 != g {
		goto d
	}
	return 0
i:
	if b == 0 {
		goto c
	}
	x = Fn5550(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if z == 0 {
		goto c
	}
	A = Fn5448(m, b, 0, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	f = Fn9245(m, C, l1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 0 < f {
		goto p
	}
q:
	if l2 != f {
		goto c
	}
	return 0
p:
	E = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = E + f
	goto q
d:
	O = Fn5931(m, l0, l1, l2, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto c
	}
	return 0
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = N + g
	goto o
e:
	return l
r:
	l = -1
	goto e
b:
	r = p - 1
	if r != 0 {
		p = r
		d = d + (S<<1&8 ^ 24)
		goto k
	}
	goto r
l:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+164))
	*(*int32)(unsafe.Add(a, uint32(j)+164)) = ad + k
	goto m
}
func Fn6056(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, f, aa, ab, ac, g, s, ad, ae, t, af, u, ag, d, v, w int32
	var x, c, y, z, A, i, j, B, ah, C, ai, D, k, E, l, aj int32
	var ak, b, F, G, al, H, I, J, n, o, K, am, L, an, N, p int32
	var O, q, P, ao, ap, aq, ar, as, Q, at, R, au, av, aw, S, ax int32
	var T, ay, az, U, aA, V, aB, aC, e, aD, W, aE, aF, aG, r, X int32
	var h, aH, aI, Y int32
	_, _, _, _, _ = aq, au, ay, aB, aF
	Z = m.G0
	f = Z - 16
	m.G0 = f
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aa != 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(ac-16)))
	if g == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(u)+11)))
	if ag&1 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = *(*int32)(unsafe.Add(a, _consts[33]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+260))
	c = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if v == c {
		goto j
	}
	b = v
	F = w
k:
	G = *(*int32)(unsafe.Add(a, uint32(F)+264))
	al = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if al == b {
		goto l
	}
m:
	P = Fn10044(m, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if P != 0 {
		e = P
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	ap = *(*int32)(unsafe.Add(a, _consts[34]))
	aq = Fn10008(m, ap, 0, 8440695, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
a:
	m.G0 = f + 16
	return
h:
	Fn9528(m)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		goto a
	}
b:
	return
i:
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	if s != 0 {
		goto n
	}
o:
	t = 0
	Fn11878(m, t, 8491231, t)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
n:
	ad = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ae = *(*int32)(unsafe.Add(a, _consts[34]))
	if ad == ae {
		goto a
	}
	goto o
c:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aD&268435456 != 0 {
		goto p
	}
	W = 25551368
q:
	aE = *(*int32)(unsafe.Add(a, uint32(W)))
	aF = Fn9574(m, l1, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(r-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(r-16))) = e
	*(*int32)(unsafe.Add(a, uint32(r-12))) = e
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = h
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aH&64 != 0 {
		goto r
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aI + 1
	Y = 262
s:
	*(*int32)(unsafe.Add(a, uint32(X)+40)) = Y
	goto a
t:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	S = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if S == 0 {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if U != 0 {
		e = U
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, _consts[34]))
	V = 0
	aB = Fn10008(m, aA, V, 8463072, V)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	goto a
v:
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if Q != 0 {
		e = Q
		goto c
	}
	at = *(*int32)(unsafe.Add(a, _consts[34]))
	R = 0
	au = Fn10008(m, at, R, 8619273, R)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	goto a
j:
	y = 16
	z = d + y
	A = x + y
	if z == A {
		goto w
	}
	if c == 0 {
		goto d
	}
	i = z
	j = A
	B = c
x:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[35]))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[35]))))
	if C == D {
		goto y
	}
	l = C - D
e:
	if l == 0 {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, _consts[33]))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = ak
	F = aj
	goto k
w:
	l = 0
	goto e
d:
	l = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto e
y:
	k = 1
	E = B - k
	if E != 0 {
		i = i + k
		j = j + k
		B = E
		goto x
	}
	goto d
l:
	H = 16
	I = d + H
	J = G + H
	if I == J {
		goto z
	}
	if b == 0 {
		goto f
	}
	n = I
	o = J
	K = b
A:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[35]))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[35]))))
	if L == N {
		goto B
	}
	q = L - N
g:
	if q == 0 {
		goto t
	}
	goto m
z:
	q = 0
	goto g
f:
	q = base.B2i32(uint32(b) < uint32(b)) - base.B2i32(uint32(b) < uint32(b))
	goto g
B:
	p = 1
	O = K - p
	if O != 0 {
		n = n + p
		o = o + p
		K = O
		goto A
	}
	goto f
u:
	ax = *(*int32)(unsafe.Add(a, _consts[34]))
	T = 0
	ay = Fn10008(m, ax, T, 8619206, T)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto a
p:
	W = 25551364
	goto q
r:
	Y = 6
	goto s
}
func Fn6153(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, y, z, A, B, d, h, C, D, i, E, F, j int32
	var G, k, l, H, I, e, J, K, L, n, N, f, o, O, p, c int32
	var P, Q, R, S, T, U, g, V, q, r, s, W, X, Y, Z, aa int32
	var t, u int32
	_ = Z
	v = m.G0
	b = v - 32
	m.G0 = b
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 27
	y = Fn9565(m, x, 9289260, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if A == 1 {
		goto g
	}
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(B-16)))
	if d == 0 {
		goto i
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if F&1 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if j == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[36]))
	k = *(*int32)(unsafe.Add(a, uint32(G+j)))
	if k != 0 {
		goto j
	}
k:
	H = Fn9568(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = H
d:
	J = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if J == 0 {
		goto l
	}
	K = Fn11261(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	n = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if n == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = N
	o = n * 24
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if O == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(f+20)))
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if P == 11 {
		goto n
	}
o:
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T&U == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if q&65280 == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if r&15 != 8 {
		goto p
	}
	s = 0
q:
	if s == 0 {
		goto r
	}
	Fn11809(m, b+8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
f:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = Fn11292(m, Y, p, b+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
e:
	t = 24
	u = o - t
	if u != 0 {
		f = f + t
		o = u
		goto m
	}
b:
	m.G0 = b + 32
	return
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 7
	goto h
i:
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	if h != 0 {
		goto s
	}
t:
	i = 0
	Fn11878(m, i, 8491231, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
s:
	C = *(*int32)(unsafe.Add(a, uint32(h)+16))
	D = *(*int32)(unsafe.Add(a, _consts[34]))
	if C == D {
		goto b
	}
	goto t
c:
	e = d + 132
	goto d
j:
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l != 0 {
		e = l
		goto d
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
	goto b
n:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	R = Fn9569(m, c, p, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto b
	}
	goto o
p:
	s = r & 128
	goto q
r:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
	goto f
}
func Fn6177(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, R, c, s, S, T, t, U, u, V, v, W, w, n, X, x int32
	var e, Y, y, Z, o, p, z, A, B, f, C, g, D, aa, b, ab int32
	var d, ac, E, ad, ae, F, af, G, ag, h, H, I, i, J, ah, j int32
	var q, ai, K, aj, ak, al, r, L, am, an, ao, ap, aq, ar, as, at int32
	var au, k, av, aw, N, O, P, Q, ax int32
	_ = an
	l = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(R-16)))
	if c == l {
		goto g
	}
	u = 1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V != u {
		goto h
	}
	n = l0 + 48
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X != 8 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	e = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if c != e {
		goto i
	}
	b = x
j:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ab < 0 {
		goto k
	}
l:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if aq&64 != 0 {
		goto m
	}
	k = b
n:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = av + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	return
b:
	return
g:
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	if s != 0 {
		goto o
	}
p:
	t = 0
	Fn11878(m, t, 8491231, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return
o:
	S = *(*int32)(unsafe.Add(a, uint32(s)+16))
	T = *(*int32)(unsafe.Add(a, _consts[34]))
	if S == T {
		goto b
	}
	goto p
a:
	return
e:
	Fn9530(m, O, Q, N, 0, P)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
h:
	v = 1
	Fn9529(m, v, v)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = 0
	N = w
	O = u
	P = l
	Q = w
	goto e
d:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = aw + 16
	O = 3
	P = n
	Q = 1
	goto e
i:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if Y&1 != 0 {
		goto q
	}
	B = e
r:
	f = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = base.B2i32(f == c)
	if f == c {
		g = C
		goto c
	}
	if f != 0 {
		B = f
		goto r
	}
	g = C
c:
	D = g
s:
	if D == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	b = aa
	goto j
q:
	y = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if y == 0 {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+288))
	o = Z
	p = y - 1
u:
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	A = base.B2i32(z == c)
	if z == c {
		g = A
		goto c
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto u
	}
	g = A
	goto c
t:
	D = 0
	goto s
k:
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if ac&2 == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if E == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, _consts[36]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+E)))
	F = ae
v:
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af & 1073741823
	G = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if 0 < G {
		goto w
	}
x:
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	an = Fn11319(m, 25638692, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ap < 0 {
		goto b
	}
	goto l
f:
	F = d + 32
	goto v
w:
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	h = 0
	H = G
	I = l
y:
	i = b + h
	J = i + 44
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ah&4 != 0 {
		goto z
	}
	r = H
A:
	L = I + 1
	if L < r {
		h = h + 16
		H = r
		I = L
		goto y
	}
	goto x
z:
	j = h + ag
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = *(*int32)(unsafe.Add(a, uint32(j+4)))
	K = *(*int32)(unsafe.Add(a, uint32(j+8)))
	*(*int32)(unsafe.Add(a, uint32(i+40))) = K
	*(*int32)(unsafe.Add(a, uint32(i+36))) = ai
	*(*int32)(unsafe.Add(a, uint32(i+32))) = q
	if K&65280 != 0 {
		goto B
	}
C:
	ak = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+24))
	r = al
	goto A
B:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
	goto C
m:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = Fn11333(m, 25638692, ar)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	k = au
	goto n
}
func Fn6183(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, f, ak, al, am, c, F, an, ao, G, ap, aq, ar, as, H, I int32
	var J, e, o, at, K, p, au, b, av, aw, q, L, N, ax, d, O int32
	var ay, az, r, s, aA, P, t, Q, j, k, aB, R, aC, aD, S, u int32
	var T, v, w, U, V, W, aE, aF, x, y, aG, X, z, Y, l, n int32
	var aH, Z, aI, aJ, aa, A, ab, B, C, ac, aK, aL, g, aM, aN, ad int32
	var aO, h, aP, aQ, aR, ae, af, i, aS, aT, D, aU, aV, aW, aX, ag int32
	var aY, aZ, a0, E, ah, ai int32
	_, _, _ = ay, aE, aU
	aj = m.G0
	f = aj - 16
	m.G0 = f
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ak != 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(am-16)))
	if c == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+296))
	if aq == 0 {
		goto m
	}
	ar = Fn11261(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	H = *(*int32)(unsafe.Add(a, uint32(c)+296))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 0 {
		goto b
	}
	J = H
	e = I
	o = 0
n:
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if at != 0 {
		goto o
	}
	E = J
p:
	ah = o + 1
	ai = *(*int32)(unsafe.Add(a, uint32(E+ah<<2)))
	if ai != 0 {
		J = E
		e = ai
		o = ah
		goto n
	}
b:
	m.G0 = f + 16
	return
k:
	Fn9528(m)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		goto b
	}
a:
	return
l:
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	if F != 0 {
		goto q
	}
r:
	G = 0
	Fn11878(m, G, 8491231, G)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
q:
	an = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ao = *(*int32)(unsafe.Add(a, _consts[34]))
	if an == ao {
		goto b
	}
	goto r
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
	goto b
o:
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if K != 0 {
		h = K
		goto c
	}
	p = 0
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	b = Fn11712(m, au, p)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if aw == 0 {
		g = p
		goto f
	}
	q = 4
	L = p
s:
	N = *(*int32)(unsafe.Add(a, _consts[37]))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+292))
	d = *(*int32)(unsafe.Add(a, uint32(ax+q)))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if O == 0 {
		goto t
	}
	r = O
u:
	s = *(*int32)(unsafe.Add(a, uint32(N)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = *(*int32)(unsafe.Add(a, uint32(s+(aA|r)<<2)))
	if P == -1 {
		goto v
	}
	t = P + s
	Q = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if Q == d {
		v = t
		goto g
	}
	j = t
	k = Q
w:
	aB = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aB != r {
		goto d
	}
	if k == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if R != aC {
		goto d
	}
	aD = Fn28009(m, k+16, d+16, R)
	a = m.M
	if aD == 0 {
		v = j
		goto g
	}
d:
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if S == -1 {
		goto x
	}
	u = S + s
	T = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if T != d {
		j = u
		k = T
		goto w
	}
	v = u
g:
	w = v
h:
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	V = U + 44
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if W == 0 {
		goto y
	}
	x = W
z:
	y = *(*int32)(unsafe.Add(a, uint32(V)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(V)+12))
	X = *(*int32)(unsafe.Add(a, uint32(y+(aG|x)<<2)))
	if X == -1 {
		goto A
	}
	z = X + y
	Y = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if Y == b {
		B = z
		goto i
	}
	l = z
	n = Y
B:
	aH = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aH != x {
		goto e
	}
	if n == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Z != aI {
		goto e
	}
	aJ = Fn28009(m, n+16, b+16, Z)
	a = m.M
	if aJ == 0 {
		B = l
		goto i
	}
e:
	aa = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aa == -1 {
		goto C
	}
	A = aa + y
	ab = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ab != b {
		l = A
		n = ab
		goto B
	}
	B = A
i:
	C = B
j:
	if C != 0 {
		goto D
	}
	ac = L + 1
	aK = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if uint32(ac) < uint32(aK) {
		q = q + 8
		L = ac
		goto s
	}
	g = 0
f:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aM&64 != 0 {
		h = g
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = aN - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		h = g
		goto c
	}
	Fn9443(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	h = g
c:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ae = aQ + aR
	af = ae + 2
	i = Fn9490(m, af&-8+24)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	D = 16
	*(*int32)(unsafe.Add(a, uint32(f))) = h + D
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aT + D
	aU = Fn9116(m, i+D, ae+3, 8561973, f)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+296))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+o<<2)))
	ag = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	Fn9581(m, l1, ag+16, aY, i)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+296))
	E = a0
	goto p
D:
	aL = *(*int32)(unsafe.Add(a, uint32(U)+4))
	g = aL
	goto f
t:
	ay = Fn11774(m, d)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = az
	goto u
v:
	w = 0
	goto h
x:
	w = 0
	goto h
y:
	aE = Fn11774(m, b)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = aF
	goto z
A:
	C = 0
	goto j
C:
	C = 0
	goto j
}
func Fn6270(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b, K, L, N, O, c, s, P, Q, t, R, S, u, T, v int32
	var w, U, V, e, d, x, W, X, l, n, Y, y, o, z, f, g int32
	var Z, A, aa, ab, B, p, C, q, h, ac, ad, ae, af, ag, i, ah int32
	var ai, aj, ak, al, am, j, an, D, ao, ap, aq, r, ar, E, F, as int32
	var at, G, H, au, k, av, aw, I int32
	_, _, _, _ = W, af, al, ap
	J = m.G0
	b = J - 48
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	L = Fn9565(m, K, 9053415, b+32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == -1 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(O-16)))
	if c == 0 {
		goto h
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if S&1 == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if u == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[36]))
	v = *(*int32)(unsafe.Add(a, uint32(T+u)))
	if v != 0 {
		goto i
	}
j:
	U = Fn9568(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = U
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x == 0 {
		goto k
	}
	l = x
l:
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = *(*int32)(unsafe.Add(a, uint32(n+(Y|l)<<2)))
	if y == -1 {
		goto m
	}
	o = y + n
	z = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if z == d {
		q = o
		goto f
	}
	f = o
	g = z
n:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if Z != l {
		goto c
	}
	if g == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A != aa {
		goto c
	}
	ab = Fn28009(m, g+16, d+16, A)
	a = m.M
	if ab == 0 {
		q = f
		goto f
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if B == -1 {
		goto o
	}
	p = B + n
	C = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if C != d {
		f = p
		g = C
		goto n
	}
	q = p
f:
	h = q
g:
	if h == 0 {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if ah&64 == 0 {
		goto q
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	an = *(*int32)(unsafe.Add(a, uint32(c)+308))
	if an != 0 {
		goto r
	}
	D = 25551576
s:
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	ap = Fn9574(m, l1, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(r-8))) = 7
	*(*int32)(unsafe.Add(a, uint32(r-16))) = i
	ar = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(r-12))) = ar
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = j
	F = 6
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if as&64 != 0 {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = at + 1
	G = 262
u:
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(i)+24))
	k = *(*int32)(unsafe.Add(a, uint32(au)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+48)) = k
	av = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if av&64 != 0 {
		goto v
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aw + 1
	I = 262
w:
	*(*int32)(unsafe.Add(a, uint32(H)+56)) = I
b:
	m.G0 = b + 48
	return
a:
	return
h:
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	if s != 0 {
		goto x
	}
y:
	t = 0
	Fn11878(m, t, 8491231, t)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
x:
	P = *(*int32)(unsafe.Add(a, uint32(s)+16))
	Q = *(*int32)(unsafe.Add(a, _consts[34]))
	if P == Q {
		goto b
	}
	goto y
d:
	e = c + 132
	goto e
i:
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if w != 0 {
		e = w
		goto e
	}
	goto j
k:
	W = Fn11774(m, d)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = X
	goto l
m:
	h = 0
	goto g
o:
	h = 0
	goto g
p:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	ae = *(*int32)(unsafe.Add(a, _consts[34]))
	af = Fn10008(m, ae, 0, 8440447, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
q:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	ak = *(*int32)(unsafe.Add(a, _consts[34]))
	al = Fn10008(m, ak, 0, 8801892, b+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
r:
	D = 25551580
	goto s
t:
	G = F
	goto u
v:
	I = F
	goto w
}
func Fn6291(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, y, z, A, i, k, B, C, l, D, E, j, n, F, g int32
	var o, G, h, H, p, c, d, I, q, J, K, L, N, r, s, t int32
	var e, f, O, u, P, v, w, Q, R, S, T int32
	_, _ = L, S
	x = m.G0
	b = x - 16
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(A-16)))
	if i == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = int32(uint32(E) >> 8)
	if j == 8388607 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, _consts[38]))
	if n != 0 {
		goto g
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	R = *(*int32)(unsafe.Add(a, _consts[34]))
	S = Fn10008(m, R, 0, 9033922, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
d:
	Fn9528(m)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto a
	}
b:
	return
e:
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	if k != 0 {
		goto i
	}
j:
	l = 0
	Fn11878(m, l, 8491231, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
i:
	B = *(*int32)(unsafe.Add(a, uint32(k)+16))
	C = *(*int32)(unsafe.Add(a, _consts[34]))
	if B == C {
		goto a
	}
	goto j
f:
	if l2 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
g:
	F = *(*int32)(unsafe.Add(a, _consts[39]))
	g = F
	o = n * 24
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if G == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if H != j {
		goto c
	}
	if l2 != 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, _consts[40]))
	L = Fn9574(m, l1, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(r-16))) = h
	*(*int64)(unsafe.Add(a, uint32(r-12))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(h)+20))
	e = Fn28022(m, t)
	a = m.M
	f = Fn9490(m, e&-8+24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	u = f + 16
	if e != 0 {
		goto m
	}
n:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(e+u))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = f
	goto a
c:
	v = 24
	w = o - v
	if w != 0 {
		g = g + v
		o = w
		goto k
	}
	goto h
l:
	p = *(*int32)(unsafe.Add(a, uint32(h)+20))
	c = Fn28022(m, p)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	q = d + 16
	if c != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(c+q))) = uint8(J)
	goto a
o:
	base.MemoryCopy(m, q, p, c)
	goto p
m:
	base.MemoryCopy(m, u, t, e)
	goto n
}
func Fn6317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, b, k, w, x, y, i, g, d, l, z, n, o, c, A, B int32
	var C, p, D, E, F, G, h, H, e, I, q, J, K, L, N, j int32
	var O, P, Q, R, r, S, s, T, t, U, u, V, f, W, X, Y int32
	_ = O
	v = m.G0
	b = v - 32
	m.G0 = b
	k = Fn8017(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	x = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if x == 1 {
		goto f
	}
g:
	if l1 == 0 {
		goto h
	}
	i = l0 + l1
	g = l0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	d = 0
j:
	l = g + d
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if z == 124 {
		goto k
	}
	n = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + n
	o = d + n
	if uint32(g+o) < uint32(i) {
		d = o
		goto j
	}
	f = -1
b:
	Fn6315(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn8018(m, X)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		m.G0 = b + 32
		return f
	}
a:
	return 0
f:
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(y)
	goto g
h:
	f = 0
	goto b
l:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if T&64 != 0 {
		goto m
	}
	t = -1
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	u = U - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		f = t
		goto b
	}
	Fn9443(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = t
	goto b
n:
	f = 0
	goto b
k:
	c = Fn9490(m, d&-8+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	if d != 0 {
		goto o
	}
p:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(d+c+16))) = uint8(B)
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C + 1
	p = Fn8022(m, b+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn8023(m, p, b+28, i, b+24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	G = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if G != 10 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[43]))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if H != 7 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(I) < 2 {
		goto q
	}
	q = Fn11286(m, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if K&64 != 0 {
		j = q
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = L - 1
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j = N
d:
	O = Fn11293(m, j, c, b+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Q&64 != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	r = R - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto e
	}
	Fn9443(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(s) < uint32(i) {
		g = s
		goto i
	}
	goto n
o:
	base.MemoryCopy(m, c+16, g, d)
	goto p
q:
	j = e
	goto d
m:
	f = -1
	goto b
}
func Fn6509(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, v, w, x, y, z, A, l, B, C, D, g, c int32
	var E, d, F, G, H, n, e, f, o, h, p, q, i, I, J, K int32
	var L, N, O, P, Q, r, R int32
	var j, S, k int64
	_, _, _ = C, K, P
	s = m.G0
	b = s - 48
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	u = Fn9565(m, t, 8514543, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if y != 64 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(l+89) <= 64 {
		goto f
	}
	g = l - -64
	c = Fn9490(m, g&-8+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = b + 32
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	j = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	H = m.G0
	n = 16
	e = H - n
	m.G0 = e
	f = c + n
	o = f - -64
	h = base.I32_wrap_i64(j)
	if h != 0 {
		goto g
	}
h:
	p = 0
	Fn27514(m, f, e+8, o, j, G)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if S != 64 {
		goto i
	}
	if d == 0 {
		i = p
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = j - -64
	i = p
c:
	m.G0 = e + 16
	if i != 0 {
		goto j
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if base.B2i32(uint64(k) <= 4294967270)&base.B2i32(uint64(k) <= uint64(base.I64_extend_i32_u(g))) == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	r = base.I32_wrap_i64(k)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(r+f))) = uint8(R)
b:
	m.G0 = b + 48
	return
a:
	return
d:
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn6481(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
e:
	z = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn9541(m, z, 2, 8748365, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
f:
	B = *(*int32)(unsafe.Add(a, _consts[44]))
	C = Fn9987(m, B, 8424513, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
g:
	base.MemoryCopy(m, o, F, h)
	goto h
i:
	if d != 0 {
		goto l
	}
m:
	q = h - -64
	if q != 0 {
		goto n
	}
o:
	i = -1
	goto c
l:
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto m
n:
	base.MemoryFill(m, f, int32(0), q)
	goto o
j:
	Fn9443(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[44]))
	K = Fn9987(m, J, 8591181, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
k:
	Fn9443(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[44]))
	P = Fn9987(m, O, 8424513, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6733(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, o, z, p, A, e, q, B, r, f, C, s, b, g, D, t int32
	var E, F, G, j, u, k, H, n, v, l, d, w, I, x, J, h int32
	var i, K, y, L int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o&64 != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	p = z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto a
	}
	if o&128 != 0 {
		goto g
	}
	Fn9443(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(e) < 2 {
		goto d
	}
	q = l1 + 16
	B = int32(*(*uint8)(unsafe.Add(a, uint32(q+e-1))))
	if B != 47 {
		goto d
	}
	r = 1
	if uint32(e-r) < 2 {
		b = r
		goto e
	}
	f = e
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f+(l1+14)))))
	if C != 47 {
		goto i
	}
	s = 2
	if uint32(s) <= uint32(f-s) {
		f = f - 1
		goto h
	}
	b = 1
e:
	g = Fn9490(m, b&-8+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	t = g + 16
	if b != 0 {
		goto j
	}
k:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(b+t))) = uint8(E)
	j = b
	u = g
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u
	if uint32(j) < 2 {
		goto m
	}
	k = j
n:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k+(l1+15)))))
	if H == 47 {
		goto o
	}
	n = 1
	v = k - n
	if uint32(n) < uint32(v) {
		k = v
		goto n
	}
	l = n
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w&64 != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	x = I - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto c
	}
	if w&128 != 0 {
		goto p
	}
	Fn9443(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
c:
	h = l - base.B2i32(l != 0)
	i = Fn9490(m, h&-8+24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	y = i + 16
	if h != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(h+y))) = uint8(L)
	return
g:
	Fn28045(m, c)
	a = m.M
	goto a
b:
	return
d:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if F&64 == 0 {
		goto s
	}
t:
	j = e
	u = l1
	goto l
i:
	b = f - 1
	goto e
j:
	base.MemoryCopy(m, t, q, b)
	goto k
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G + 1
	goto t
m:
	l = j
	goto f
o:
	l = k
	goto f
p:
	Fn28045(m, d)
	a = m.M
	goto c
q:
	base.MemoryCopy(m, y, l1+16, h)
	goto r
}
func Fn7122(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, ah, c, z, A, ai, q, aj, B, C, ak, al, D, E, F, G int32
	var am, an, r, ao, H, g, ap, I, aq, J, ar, K, d, as, at, au int32
	var av, aw, ax, ay, h, f, az, L, aA, s, t, N, O, P, j, Q int32
	var k, R, aB, S, T, aC, e, U, aD, aE, u, v, aF, V, w, W int32
	var l, n, aG, X, aH, aI, Y, x, Z, y, o, aJ, aa, aK, p, aL int32
	var aM, aN, aO, aP, aQ, ab, ac, ad, aR, ae, af, aS, aT, aU, ag, b int32
	var aV int32
	_ = aD
	i = 0
	ah = m.G0
	c = ah - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(z-3) <= 4294967293 {
		goto j
	}
	if z == 1 {
		H = i
		goto f
	}
	q = l0 - -64
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aj == 4 {
		goto k
	}
	C = 2
	ak = Fn9553(m, q, c+28, C)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak != 0 {
		goto l
	}
	D = 9
	E = q
	F = C
m:
	G = 0
	Fn9530(m, D, F, G, G, E)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
c:
	m.G0 = c + 32
	return
f:
	g = l0 + 48
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch ap - 7 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
p:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ac == 10 {
		goto q
	}
	ae = g
	af = ac
r:
	switch af&255 - 2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 6:
		goto y
	case 7:
		goto z
	case 8, 9, 13, 15:
		goto A
	case 10:
		goto B
	case 11:
		goto C
	case 12:
		goto D
	case 14:
		goto E
	case 16:
		goto F
	case 17:
		goto G
	default:
		ag = 8710982
	}
H:
	b = ag
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn9537(m, 1, 8678193, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	goto c
g:
	if uint32(r) < 2 {
		H = r
		goto f
	}
	Fn9538(m, 2, 9104095, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto c
l:
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	r = an
	goto g
j:
	A = 1
	Fn9529(m, A, 2)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		D = A
		E = i
		F = 0
		goto m
	}
b:
	return
k:
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B
	r = B
	goto g
o:
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(d)+20))
	at = *(*int32)(unsafe.Add(a, uint32(as)+76))
	if at != 0 {
		goto I
	}
J:
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = *(*int32)(unsafe.Add(a, _consts[45]))
	if h != f {
		goto K
	}
	S = h
L:
	T = S + 44
	aC = *(*int32)(unsafe.Add(a, _consts[33]))
	e = *(*int32)(unsafe.Add(a, uint32(aC)+304))
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if U == 0 {
		goto M
	}
	u = U
N:
	v = *(*int32)(unsafe.Add(a, uint32(T)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = *(*int32)(unsafe.Add(a, uint32(v+(aF|u)<<2)))
	if V == -1 {
		goto O
	}
	w = V + v
	W = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if W == e {
		y = w
		goto h
	}
	l = w
	n = W
P:
	aG = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aG != u {
		goto d
	}
	if n == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if X != aH {
		goto d
	}
	aI = Fn28009(m, n+16, e+16, X)
	a = m.M
	if aI == 0 {
		y = l
		goto h
	}
d:
	Y = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if Y == -1 {
		goto Q
	}
	x = Y + v
	Z = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if Z != e {
		l = x
		n = Z
		goto P
	}
	y = x
h:
	o = y
i:
	if o != 0 {
		goto R
	}
	aa = i
S:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	p = 0
	Fn10039(m, aa, d, aK, c+8, p, p, p, p)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	switch aM {
	case 0:
		goto c
	default:
	case 4:
		goto T
	}
	aO = Fn11642(m, c+8, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	Fn11805(m, c+8)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	ab = aO
U:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	goto c
n:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if H == 0 {
		goto V
	}
	J = Fn7121(m, I)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if J < 0 {
		goto c
	}
	K = J
W:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	goto c
V:
	aq = *(*int32)(unsafe.Add(a, uint32(I)+24))
	K = aq
	goto W
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	au = *(*int32)(unsafe.Add(a, uint32(d)+20))
	av = *(*int32)(unsafe.Add(a, uint32(au)+76))
	aw = m.T0[av].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if aw == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, _consts[9]))
	if ay != 0 {
		goto c
	}
	goto J
K:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if az&1 != 0 {
		goto X
	}
	P = h
Y:
	j = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Q = base.B2i32(j == f)
	if j == f {
		k = Q
		goto e
	}
	if j != 0 {
		P = j
		goto Y
	}
	k = Q
e:
	R = k
Z:
	if R == 0 {
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	S = aB
	goto L
X:
	L = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if L == 0 {
		goto aa
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)+288))
	s = aA
	t = L - 1
ab:
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	O = base.B2i32(N == f)
	if N == f {
		k = O
		goto e
	}
	if t != 0 {
		s = s + 4
		t = t - 1
		goto ab
	}
	k = O
	goto e
aa:
	R = 0
	goto Z
M:
	aD = Fn11774(m, e)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = aE
	goto N
O:
	o = 0
	goto i
Q:
	o = 0
	goto i
R:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	aa = aJ
	goto S
T:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = aN
	goto U
F:
	ag = 8705109
	goto H
t:
	b = 8780740
	goto a
s:
	b = 8800673
	goto a
A:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	b = 8493992
	goto a
E:
	b = 8896023
	goto a
D:
	b = 8891287
	goto a
x:
	b = 8414685
	goto a
C:
	b = 8839066
	goto a
B:
	b = 8839331
	goto a
z:
	b = 8869551
	goto a
w:
	b = 8758555
	goto a
v:
	b = 8494133
	goto a
u:
	b = 8459864
	goto a
y:
	aS = *(*int32)(unsafe.Add(a, uint32(ae)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	b = aU + 16
	goto a
q:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+16)))
	ae = ad + 8
	af = aR
	goto r
}
func Fn7268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, A, b, B, l, C, n, c, o, g, D, E, F, f, p, q int32
	var r, G, H, s, t, I, J, K, L, N, O, P, Q, R, u, v int32
	var w, x, S, i, y, T, h, U, j, z, V, k, W, d int32
	var X int64
	_ = L
	e = 0
	A = m.G0
	b = A - 48
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if B == e {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == 0 {
		d = e
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = e
	c = C
	o = l
	g = e
f:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if D&4 != 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = E
	p = F
	q = g
	r = c + 24
h:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if G == 0 {
		goto b
	}
	if f == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if H&64 != 0 {
		goto j
	}
	s = 262
k:
	t = s
l:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	L = Fn10037(m, l1, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	switch O {
	case 0:
		d = -1
		goto a
	default:
	case 2:
		goto m
	case 3:
		goto n
	}
	P = Fn11668(m, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	Fn11805(m, b+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if l5 == P {
		goto b
	}
d:
	if l4 != 0 {
		goto o
	}
p:
	j = 1
	if l3 == 0 {
		d = j
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = z
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = V
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	if z&65280 == 0 {
		d = j
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = W + 1
	d = j
a:
	m.G0 = b + 48
	return d
q:
	d = 0
	goto a
g:
	f = n
	p = g
	q = g + 1
	r = c + 16
	goto h
b:
	u = o - 1
	if u != 0 {
		n = f
		c = r
		o = u
		g = q
		goto f
	}
	goto q
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	t = 4
	goto l
j:
	s = 6
	goto k
c:
	return 0
n:
	if l5 == 0 {
		goto d
	}
	goto b
m:
	if l5 != 0 {
		goto d
	}
	goto b
o:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v&65280 == 0 {
		goto r
	}
	if v&255 == 10 {
		goto s
	}
	i = b
t:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = T + 1
	h = i
e:
	X = *(*int64)(unsafe.Add(a, uint32(h)))
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l4))) = X
	goto p
r:
	h = b
	goto e
s:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	x = w + 8
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if S == 0 {
		h = x
		goto e
	}
	i = x
	goto t
}
func Fn7516(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, P, x, Q, o, R, S, y, z, T, p, A, U, q, r, s int32
	var t, V, B, W, d, e, X, b, Y, f, C, Z, D, E, F, g int32
	var c, G, H, aa, I, ab, h, u, J, ac, ad, ae, v, af, i, K int32
	var L, j, k, ag, N, ah, l, w, ai, aj, ak, O int32
	var al, am int64
	n = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != 2 {
		goto e
	}
	o = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R == 6 {
		goto f
	}
	y = 1
	z = Fn9547(m, o, y)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if z != 0 {
		p = z
		goto c
	}
	q = 4
	r = o
	s = y
	t = 9
d:
	Fn9530(m, t, s, 0, q, r)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return
g:
	B = 16
	W = *(*int32)(unsafe.Add(a, uint32(p)+12))
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b = Fn9493(m, X, B, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if f == 0 {
		l = d
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if f != 1 {
		goto h
	}
	j = d
	k = C
i:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if ag == 0 {
		l = j
		goto b
	}
	am = *(*int64)(unsafe.Add(a, uint32(k)))
	N = b + j<<4
	ah = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(N))) = am
	l = j + 1
b:
	w = Fn7514(m, p+B, W, b, l, -1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn9443(m, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if w != 0 {
		goto j
	}
k:
	return
e:
	x = 2
	Fn9529(m, x, x)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		q = n
		r = n
		s = n
		t = 1
		goto d
	}
a:
	return
c:
	A = l0 - -64
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if U == 7 {
		goto g
	}
	q = 6
	r = A
	s = 2
	t = 9
	goto d
f:
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	p = S
	goto c
h:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = 1
	E = Z << (uint(D) % 32) & 8
	F = E ^ 24
	g = d
	c = C
	G = f & -2
l:
	H = c + 8
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aa != 0 {
		goto m
	}
	h = g
n:
	u = c + (0 - E)
	J = u + 32
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ac != 0 {
		goto o
	}
	i = h
p:
	K = c + F + F
	L = G - 2
	if L != 0 {
		g = i
		c = K
		G = L
		goto l
	}
	if f&D == 0 {
		l = i
		goto b
	}
	j = i
	k = K
	goto i
m:
	al = *(*int64)(unsafe.Add(a, uint32(c)))
	I = b + g<<4
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(I))) = al
	h = g + 1
	goto n
o:
	ad = *(*int32)(unsafe.Add(a, uint32(u+24)))
	ae = *(*int32)(unsafe.Add(a, uint32(u+28)))
	v = b + h<<4
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(v))) = ad
	i = h + 1
	goto p
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	ak = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if ak&64 != 0 {
		goto q
	}
	O = 262
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	goto k
q:
	O = 6
	goto r
}
func Fn7710(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, R, u, S, k, T, v, U, l, V, w, W, x, y, z, A int32
	var B, C, X, Y int32
	var Z, n, D, aa, o, E, e, f, g, b, F, G, c, d, p, H float64
	var I, J, K, h, q, L, i, r, j, N float64
	var s, O, P, Q int64
	_ = Y
	t = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R != 2 {
		goto e
	}
	k = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T == 5 {
		goto f
	}
	v = 1
	n = Fn9556(m, k, v)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if base.F64_ne(n, n) != 0 {
		x = k
		y = v
		goto g
	}
	D = n
h:
	l = l0 - -64
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if V == 5 {
		goto i
	}
	w = 2
	o = Fn9556(m, l, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if base.F64_eq(o, o) != 0 {
		E = o
		goto c
	}
	x = l
	y = w
g:
	z = 20
	A = x
	B = y
	C = 9
j:
	Fn9530(m, C, B, 0, z, A)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	e = base.F64_abs(D)
	f = base.F64_abs(E)
	Y = base.B2i32(uint64(base.I64_reinterpret_f64(e)) < uint64(base.I64_reinterpret_f64(f)))
	if uint64(base.I64_reinterpret_f64(e)) < uint64(base.I64_reinterpret_f64(f)) {
		goto k
	}
	g = f
l:
	s = base.I64_reinterpret_f64(g)
	O = int64(uint64(s) >> 52)
	if O != 2047 {
		goto m
	}
	N = g
n:
	*(*float64)(unsafe.Add(a, uint32(l1))) = N
	return
e:
	u = 2
	Fn9529(m, u, u)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		z = 0
		A = t
		B = t
		C = 1
		goto j
	}
a:
	return
f:
	Z = *(*float64)(unsafe.Add(a, uint32(k)))
	D = Z
	goto h
i:
	aa = *(*float64)(unsafe.Add(a, uint32(l)))
	E = aa
	goto c
k:
	g = e
	goto l
m:
	if uint64(base.I64_reinterpret_f64(e)) < uint64(base.I64_reinterpret_f64(f)) {
		goto o
	}
	b = e
p:
	if s == 0 {
		j = b
		goto b
	}
	P = base.I64_reinterpret_f64(b)
	Q = int64(uint64(P) >> 52)
	if Q == 2047 {
		j = b
		goto b
	}
	if 65 <= base.I32_wrap_i64(Q)-base.I32_wrap_i64(O) {
		j = base.F64_add(e, f)
		goto b
	}
	if 6908521828386340864 <= uint64(P) {
		goto q
	}
	if 2580562586483294207 < uint64(s) {
		c = b
		d = g
		p = float64(1)
		goto d
	}
	G = float64(5.260135901548374e+210)
	c = base.F64_mul(b, G)
	d = base.F64_mul(g, G)
	p = float64(1.90109156629516e-211)
d:
	H = base.F64_mul(c, c)
	I = base.F64_mul(d, d)
	J = float64(1.34217729e+08)
	K = base.F64_mul(d, J)
	h = base.F64_add(K, base.F64_sub(d, K))
	q = base.F64_sub(d, h)
	L = base.F64_mul(c, J)
	i = base.F64_add(L, base.F64_sub(c, L))
	r = base.F64_sub(c, i)
	j = base.F64_mul(p, base.F64_sqrt(base.F64_add(H, base.F64_add(I, base.F64_add(base.F64_add(base.F64_mul(q, q), base.F64_add(base.F64_mul(base.F64_add(h, h), q), base.F64_sub(base.F64_mul(h, h), I))), base.F64_add(base.F64_mul(r, r), base.F64_add(base.F64_mul(base.F64_add(i, i), r), base.F64_sub(base.F64_mul(i, i), H))))))))
b:
	N = j
	goto n
o:
	b = f
	goto p
q:
	F = float64(1.90109156629516e-211)
	c = base.F64_mul(b, F)
	d = base.F64_mul(g, F)
	p = float64(5.260135901548374e+210)
	goto d
}
func Fn8051(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, X, H, I, J, Y, Z, aa, ab, l, ac, ad, ae, af, ag, q int32
	var K, ah, b, c, L, N, ai, d, aj, O, P, ak, e, al, am, Q int32
	var R, an, S, ao, T, ap, U, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, f, aA, A, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, g, aL int32
	var B, r, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, h, aW, C, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, i, a7, D, s, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, j, bi, E, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, k, bt, F, y, n, o, z, bu, u, t, v, w int32
	var x, V, bv, bw, bx, by, bz, p, bA, bB, G, bC int32
	W = m.G0
	m.G0 = W - 32
	X = m.G0
	if X < 0 {
		goto m
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I != 0 {
		goto n
	}
	if H&255 != 0 {
		goto o
	}
	J = 0
p:
	G = J
j:
	bC = m.G0
	m.G0 = bC + 32
	return G
m:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if I == 35 {
		goto r
	}
	aa = Fn8050(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	l = aa
s:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ac == 35 {
		goto t
	}
	af = Fn8050(m, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	q = af
u:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if K == 0 {
		V = l
		goto k
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ah == 0 {
		u = l
		t = q
		v = K
		w = l
		x = q
		goto i
	}
	b = l
	c = q
v:
	L = 46
	N = Fn28014(m, b, L)
	a = m.M
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ai == L {
		goto w
	}
	d = 0
x:
	if d != 0 {
		goto y
	}
z:
	O = 46
	P = Fn28014(m, c, O)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if ak == O {
		goto A
	}
	e = 0
B:
	if e != 0 {
		goto C
	}
D:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Q = 48
	R = am - Q
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32((an-Q)&255) <= 9 {
		goto E
	}
	if uint32(R&255) < 10 {
		goto F
	}
	aq = Fn28025(m, b, 8427124, 3)
	a = m.M
	if aq == 0 {
		f = 23084400
		goto b
	}
	ar = Fn28025(m, b, 9004786, 5)
	a = m.M
	if ar == 0 {
		f = 23084412
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if as == 97 {
		f = 23084424
		goto b
	}
	at = Fn28025(m, b, 8995635, 4)
	a = m.M
	if at == 0 {
		f = 23084436
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if au == 98 {
		f = 23084448
		goto b
	}
	av = Fn28025(m, b, 9127605, 2)
	a = m.M
	if av == 0 {
		f = 23084460
		goto b
	}
	aw = Fn28025(m, b, 8964061, 2)
	a = m.M
	if aw == 0 {
		f = 23084472
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ax == 35 {
		f = 23084484
		goto b
	}
	ay = Fn28025(m, b, 8704667, 2)
	a = m.M
	if ay == 0 {
		f = 23084496
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if az != 112 {
		A = -1
		goto G
	}
	f = 23084508
b:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	A = aA
G:
	aB = Fn28025(m, c, 8427124, 3)
	a = m.M
	if aB == 0 {
		g = 23084400
		goto c
	}
	aC = Fn28025(m, c, 9004786, 5)
	a = m.M
	if aC == 0 {
		g = 23084412
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aD == 97 {
		g = 23084424
		goto c
	}
	aE = Fn28025(m, c, 8995635, 4)
	a = m.M
	if aE == 0 {
		g = 23084436
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aF == 98 {
		g = 23084448
		goto c
	}
	aG = Fn28025(m, c, 9127605, 2)
	a = m.M
	if aG == 0 {
		g = 23084460
		goto c
	}
	aH = Fn28025(m, c, 8964061, 2)
	a = m.M
	if aH == 0 {
		g = 23084472
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aI == 35 {
		g = 23084484
		goto c
	}
	aJ = Fn28025(m, c, 8704667, 2)
	a = m.M
	if aJ == 0 {
		g = 23084496
		goto c
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aK != 112 {
		B = -1
		goto H
	}
	g = 23084508
c:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	B = aL
H:
	y = base.B2i32(B < A) - base.B2i32(A < B)
l:
	if y != 0 {
		p = y
		goto h
	}
I:
	if e != 0 {
		goto J
	}
	n = c
K:
	if d != 0 {
		goto L
	}
	o = b
M:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if z != 0 {
		goto N
	}
	u = o
	t = n
	v = 0
	w = d
	x = e
i:
	if w == 0 {
		goto O
	}
	if 10 <= uint32((v-48)&255) {
		V = u
		goto k
	}
	p = 1
h:
	Fn9443(m, l)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn9443(m, q)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	G = p
	goto j
n:
	if H&255 != 0 {
		goto q
	}
	G = 1
	goto j
o:
	J = -1
	goto p
r:
	Y = Fn9499(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		l = Y
		goto s
	}
a:
	return 0
t:
	ad = Fn9499(m, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = ad
	goto u
O:
	if x == 0 {
		goto P
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if uint32((bx-48)&255) < 10 {
		goto Q
	}
	by = Fn8051(m, 9274010, t)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	p = by
	goto h
k:
	bv = Fn8051(m, V, 9274010)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	p = bv
	goto h
w:
	d = N
	goto x
y:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aj)
	goto z
A:
	e = P
	goto B
C:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(al)
	goto D
F:
	s = 9274010
	a8 = Fn28025(m, b, 8427124, 3)
	a = m.M
	if a8 == 0 {
		j = 23084400
		goto d
	}
	a9 = Fn28025(m, b, 9004786, 5)
	a = m.M
	if a9 == 0 {
		j = 23084412
		goto d
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ba == 97 {
		j = 23084424
		goto d
	}
	bb = Fn28025(m, b, 8995635, 4)
	a = m.M
	if bb == 0 {
		j = 23084436
		goto d
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bc == 98 {
		j = 23084448
		goto d
	}
	bd = Fn28025(m, b, 9127605, 2)
	a = m.M
	if bd == 0 {
		j = 23084460
		goto d
	}
	be = Fn28025(m, b, 8964061, 2)
	a = m.M
	if be == 0 {
		j = 23084472
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bf == 35 {
		j = 23084484
		goto d
	}
	bg = Fn28025(m, b, 8704667, 2)
	a = m.M
	if bg == 0 {
		j = 23084496
		goto d
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bh != 112 {
		E = -1
		goto R
	}
	j = 23084508
d:
	bi = *(*int32)(unsafe.Add(a, uint32(j)+8))
	E = bi
R:
	bj = Fn28025(m, s, 8427124, 3)
	a = m.M
	if bj == 0 {
		k = 23084400
		goto e
	}
	bk = Fn28025(m, s, 9004786, 5)
	a = m.M
	if bk == 0 {
		k = 23084412
		goto e
	}
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if bl == 97 {
		k = 23084424
		goto e
	}
	bm = Fn28025(m, s, 8995635, 4)
	a = m.M
	if bm == 0 {
		k = 23084436
		goto e
	}
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if bn == 98 {
		k = 23084448
		goto e
	}
	bo = Fn28025(m, s, 9127605, 2)
	a = m.M
	if bo == 0 {
		k = 23084460
		goto e
	}
	bp = Fn28025(m, s, 8964061, 2)
	a = m.M
	if bp == 0 {
		k = 23084472
		goto e
	}
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if bq == 35 {
		k = 23084484
		goto e
	}
	br = Fn28025(m, s, 8704667, 2)
	a = m.M
	if br == 0 {
		k = 23084496
		goto e
	}
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if bs != 112 {
		F = -1
		goto S
	}
	k = 23084508
e:
	bt = *(*int32)(unsafe.Add(a, uint32(k)+8))
	F = bt
S:
	y = base.B2i32(F < E) - base.B2i32(E < F)
	goto l
T:
	r = 9274010
	aM = Fn28025(m, r, 8427124, 3)
	a = m.M
	if aM == 0 {
		h = 23084400
		goto f
	}
	aN = Fn28025(m, r, 9004786, 5)
	a = m.M
	if aN == 0 {
		h = 23084412
		goto f
	}
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if aO == 97 {
		h = 23084424
		goto f
	}
	aP = Fn28025(m, r, 8995635, 4)
	a = m.M
	if aP == 0 {
		h = 23084436
		goto f
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if aQ == 98 {
		h = 23084448
		goto f
	}
	aR = Fn28025(m, r, 9127605, 2)
	a = m.M
	if aR == 0 {
		h = 23084460
		goto f
	}
	aS = Fn28025(m, r, 8964061, 2)
	a = m.M
	if aS == 0 {
		h = 23084472
		goto f
	}
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if aT == 35 {
		h = 23084484
		goto f
	}
	aU = Fn28025(m, r, 8704667, 2)
	a = m.M
	if aU == 0 {
		h = 23084496
		goto f
	}
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if aV != 112 {
		C = -1
		goto U
	}
	h = 23084508
f:
	aW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	C = aW
U:
	aX = Fn28025(m, c, 8427124, 3)
	a = m.M
	if aX == 0 {
		i = 23084400
		goto g
	}
	aY = Fn28025(m, c, 9004786, 5)
	a = m.M
	if aY == 0 {
		i = 23084412
		goto g
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aZ == 97 {
		i = 23084424
		goto g
	}
	a0 = Fn28025(m, c, 8995635, 4)
	a = m.M
	if a0 == 0 {
		i = 23084436
		goto g
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a1 == 98 {
		i = 23084448
		goto g
	}
	a2 = Fn28025(m, c, 9127605, 2)
	a = m.M
	if a2 == 0 {
		i = 23084460
		goto g
	}
	a3 = Fn28025(m, c, 8964061, 2)
	a = m.M
	if a3 == 0 {
		i = 23084472
		goto g
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a4 == 35 {
		i = 23084484
		goto g
	}
	a5 = Fn28025(m, c, 8704667, 2)
	a = m.M
	if a5 == 0 {
		i = 23084496
		goto g
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a6 != 112 {
		D = -1
		goto V
	}
	i = 23084508
g:
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	D = a7
V:
	y = base.B2i32(D < C) - base.B2i32(C < D)
	goto l
E:
	if 9 < uint32(R&255) {
		goto T
	}
	S = Fn28007(m, b, 0, 10)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	T = Fn28007(m, c, 0, 10)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if S == T {
		goto I
	}
	if S < T {
		goto W
	}
	U = 1
X:
	p = U
	goto h
W:
	U = -1
	goto X
J:
	n = e + 1
	goto K
L:
	o = d + 1
	goto M
N:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bu == 0 {
		u = o
		t = n
		v = z
		w = d
		x = e
		goto i
	}
	if d == 0 {
		u = o
		t = n
		v = z
		w = d
		x = e
		goto i
	}
	if e == 0 {
		u = o
		t = n
		v = z
		w = d
		x = e
		goto i
	}
	b = o
	c = n
	goto v
P:
	p = 0
	goto h
Q:
	p = -1
	goto h
}
func Fn8379(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, L, b, N, O, P, Q, R, S, T, U, e, f, l, V, h int32
	var w, x, W, X, y, q, r, z, Y, A, n, B, s, t, C, Z int32
	var D, o, aa, E, p, i, u, v, F, ab, G, j, ac, ad, ae, H int32
	var af, ag, ah, ai, aj, c, k, g, ak, al, I, am, J, K, an, ao int32
	d = 0
	L = m.G0
	b = L - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	O = Fn9565(m, N, 8514543, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == -1 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if Q == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if S == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(U-16)))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	V = m.G0
	h = V - 16
	m.G0 = h
	w = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	if e == w {
		c = d
		goto b
	}
	if f == 0 {
		c = d
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if x == 0 {
		c = d
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if W != 0 {
		c = d
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if X != 1 {
		c = d
		goto b
	}
	y = 9213899
	if l == y {
		goto j
	}
	if l == 0 {
		goto k
	}
	q = l
	r = y
l:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if z != Y {
		goto m
	}
	A = 1
	if z != 0 {
		q = q + A
		r = r + A
		goto l
	}
	n = 1
e:
	if n != 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+64))
	ag = Fn12536(m, af, f, l, h+12)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag < 0 {
		goto o
	}
p:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = aj
b:
	m.G0 = h + 16
	if c == 0 {
		goto c
	}
	k = Fn28022(m, c)
	a = m.M
	g = Fn9504(m, k, 1, 24)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if g == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	I = g + 16
	if k != 0 {
		goto r
	}
s:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(k+I))) = uint8(am)
	J = g
	K = 262
t:
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	an = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[an].(func(*base.Module, int32))(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	return
a:
	return
h:
	Fn9543(m, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
i:
	Fn9543(m, 2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
j:
	n = 1
	goto e
k:
	n = 0
	goto e
m:
	n = 0
	goto e
n:
	B = 8527647
	if f == B {
		goto u
	}
	if f == 0 {
		goto v
	}
	s = f
	t = B
w:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if C != Z {
		goto x
	}
	D = 1
	if C != 0 {
		s = s + D
		t = t + D
		goto w
	}
	o = 1
f:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+64))
	E = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	if E == 0 {
		c = d
		goto b
	}
	p = E
y:
	i = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if o != 0 {
		goto z
	}
	if i == 0 {
		goto g
	}
A:
	if i == f {
		goto B
	}
	if i == 0 {
		goto C
	}
	if f == 0 {
		goto D
	}
	u = i
	v = f
E:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if F != ab {
		goto F
	}
	G = 1
	if F != 0 {
		u = u + G
		v = v + G
		goto E
	}
	j = 1
d:
	if j == 0 {
		goto g
	}
G:
	ac = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ad = Fn12819(m, e, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = ad
	goto b
u:
	o = 1
	goto f
v:
	o = 0
	goto f
x:
	o = 0
	goto f
H:
	c = d
	goto b
g:
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	if H != 0 {
		p = H
		goto y
	}
	goto H
z:
	if i != 0 {
		goto A
	}
	goto G
B:
	j = 1
	goto d
C:
	j = 0
	goto d
D:
	j = 0
	goto d
F:
	j = 0
	goto d
o:
	Fn12799(m, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto p
q:
	al = *(*int32)(unsafe.Add(a, _consts[4]))
	J = al
	K = 6
	goto t
r:
	base.MemoryCopy(m, I, c, k)
	goto s
}
func Fn9382(m *base.Module, l0 int32) int32 {
	a := m.M
	var ad, b, c, ae, af, h, r, i, s, t, u, v, j, w, x, y int32
	var z, A, B, C, D, E, k, d, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, g, l, S, T, ag, U, ah, V, W, n, X, e int32
	var o, Y, ai, Z, p, aa, aj, ab, q, ac, f int32
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if ad != 0 {
		b = -1073741696
	} else {
		b = -2147483520
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ae == 0 {
		return b | 536870912
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if af&4 != 0 {
		h = b | 2097152
		r = *(*int32)(unsafe.Add(a, uint32(c)+20))
		if r == 0 {
			f = h
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(c)+16))
			s = 4
			t = r << (uint(s) % 32)
			u = t - 16
			v = (int32(uint32(u)>>(uint(s)%32)) + 1) & 3
			if v == 0 {
				E = i
				k = h
			} else {
				j = i
				w = v << 4
				x = h
				for {
					y = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
					if y != 0 {
						z = int32(1024) << (uint(y) % 32)
					} else {
						z = 0
					}
					A = z | x
					B = 16
					C = j + B
					D = w - B
					if D != 0 {
						j = C
						w = D
						x = A
						continue
					}
					break
					break
				}
				E = C
				k = A
			}
			if uint32(u) < 48 {
				f = k
			} else {
				d = E
				F = k
				for {
					G = int32(*(*uint8)(unsafe.Add(a, uint32(d+56))))
					if G != 0 {
						H = int32(1024) << (uint(G) % 32)
					} else {
						H = 0
					}
					I = int32(*(*uint8)(unsafe.Add(a, uint32(d+40))))
					if I != 0 {
						J = int32(1024) << (uint(I) % 32)
					} else {
						J = 0
					}
					K = int32(*(*uint8)(unsafe.Add(a, uint32(d+24))))
					if K != 0 {
						L = int32(1024) << (uint(K) % 32)
					} else {
						L = 0
					}
					N = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
					if N != 0 {
						O = int32(1024) << (uint(N) % 32)
					} else {
						O = 0
					}
					P = H | (J | (L | (O | F)))
					Q = d - -64
					if Q != i+t {
						d = Q
						F = P
						continue
					}
					break
					break
				}
				f = P
			}
		}
	} else {
		R = *(*int32)(unsafe.Add(a, uint32(c)+20))
		if R == 0 {
			f = b
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(c)+16))
			l = 24
			S = R * l
			T = S - l
			ag = base.I32_div_u_s(T, l)
			if ag&1 != 0 {
				n = b
				X = g
			} else {
				U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
				if U != 0 {
					ah = *(*int32)(unsafe.Add(a, uint32(g)+20))
					if ah != 0 {
						V = 8388608
					} else {
						V = 4194304
					}
					W = int32(int64(int32(1024)<<(uint(U)%32))|int64(V)) | b
				} else {
					W = b
				}
				n = W
				X = g + 24
			}
			if uint32(T) < 24 {
				f = n
			} else {
				e = X
				o = n
				for {
					Y = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
					if Y != 0 {
						ai = *(*int32)(unsafe.Add(a, uint32(e+20)))
						if ai != 0 {
							Z = 8388608
						} else {
							Z = 4194304
						}
						p = int32(int64(int32(1024)<<(uint(Y)%32))|int64(Z)) | o
					} else {
						p = o
					}
					aa = int32(*(*uint8)(unsafe.Add(a, uint32(e+32))))
					if aa != 0 {
						aj = *(*int32)(unsafe.Add(a, uint32(e+44)))
						if aj != 0 {
							ab = 8388608
						} else {
							ab = 4194304
						}
						q = int32(int64(int32(1024)<<(uint(aa)%32))|int64(ab)) | p
					} else {
						q = p
					}
					ac = e + 48
					if ac != g+S {
						e = ac
						o = q
						continue
					}
					break
					break
				}
				f = q
			}
		}
	}
	return f
}
func Fn9428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, k, b, s, t, u, v, w, l, n, x, y, z, o, A, e int32
	var B, p, C, D, E, F, f, G, q, H, I, J, K, L, r, N int32
	var g, O, P, h, i, j, Q, c int32
	d = -1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if l1 == k {
		c = d
		goto a
	}
	b = l1 - 24
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b+23))))
	if s == 2 {
		goto e
	}
f:
	if b-4 != k {
		b = b - 28
		goto d
	}
	c = d
a:
	return c
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b+20))))
	switch u - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		c = d
		goto a
	case 35:
		goto j
	case 36:
		goto k
	}
l:
	goto g
e:
	t = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if t == l2 {
		goto l
	}
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	Q = *(*int32)(unsafe.Add(a, uint32(b+j+24)))
	c = int32(uint32(Q)>>4) - 3
	goto a
c:
	i = h
	j = -24
	goto b
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b+21))))
	if H != 8 {
		c = d
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b+22))))
	if I != 1 {
		c = d
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if J&2 != 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	r = 4
	N = *(*int32)(unsafe.Add(a, uint32(b+r)))
	g = L + N<<(uint(r)%32)
n:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if O != 4 {
		c = d
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	h = P
	goto c
h:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b+22))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b+21))))
	if n == 8 {
		goto o
	}
	if n != 1 {
		c = d
		goto a
	}
	if l&255 != 8 {
		c = d
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if C&2 != 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	f = E + F<<4
q:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if G != 4 {
		c = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if q == -2147483648 {
		c = d
		goto a
	}
	i = 0 - q
	j = -20
	goto b
j:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b+21))))
	if w != 8 {
		c = d
		goto a
	}
	i = 1
	j = -24
	goto b
k:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b+21))))
	if v == 8 {
		h = -1
		goto c
	}
	c = d
	goto a
o:
	if l&255 != 1 {
		c = d
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if x&2 != 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	o = 4
	A = *(*int32)(unsafe.Add(a, uint32(b+o)))
	e = z + A<<(uint(o)%32)
s:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if B != 4 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if p == -2147483648 {
		c = d
		goto a
	}
	h = 0 - p
	goto c
r:
	y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	e = y
	goto s
p:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	f = D
	goto q
m:
	K = *(*int32)(unsafe.Add(a, uint32(b+4)))
	g = K
	goto n
}
func Fn9726(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, K, b, e, l, n, o, p, L, N, O, u, P, v, w, Q int32
	var x, h, y, k, z, q, R, r, S, T, A, U, B, C, D, E int32
	var i, F, s, V, c, d, W, X, Y, j, Z, aa, f, ab, G, H int32
	var I, J, ac, ad, ae, g int32
	_, _ = N, S
	t = 0
	K = m.G0
	b = K - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	e = t
	l = t
	n = 23137904
e:
	if int32(uint32(l0)>>(uint(l)%32))&1 != 0 {
		goto f
	}
	i = e
g:
	F = l + 1
	if F != 7 {
		e = i
		l = F
		n = n + 4
		goto e
	}
	if i != 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, _consts[4]))
	g = ae
a:
	m.G0 = b + 16
	return g
f:
	if e == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if o == 0 {
		h = e
		goto c
	}
	p = o + 2
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(L) <= uint32(p) {
		goto j
	}
	v = e
	w = o
k:
	Q = 8236
	*(*uint16)(unsafe.Add(a, uint32(v+w)+16)) = uint16(Q)
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = p
	h = x
c:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	k = Fn28022(m, y)
	a = m.M
	if h != 0 {
		goto l
	}
	r = k
m:
	S = Fn11745(m, b+8, r, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = A
	C = r
	D = U
n:
	if k != 0 {
		goto o
	}
p:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = C
	i = E
	goto g
i:
	h = 0
	goto c
j:
	N = Fn11745(m, b+8, p, 0)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+8))
		P = *(*int32)(unsafe.Add(a, uint32(u)+12))
		v = u
		w = P
		goto k
	}
b:
	return 0
l:
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	q = z + k
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(q) < uint32(R) {
		B = h
		C = q
		D = z
		goto n
	}
	r = q
	goto m
o:
	base.MemoryCopy(m, B+D+16, y, k)
	goto p
h:
	s = 0
	V = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(i+V)+16)) = uint8(s)
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == s {
		g = s
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(W) <= uint32(d) {
		goto q
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if X&64 != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y != 1 {
		goto d
	}
	j = Fn9495(m, c, 1, d, 24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	aa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aa & -513
	g = j
	goto a
q:
	g = c
	goto a
d:
	f = Fn9490(m, d&-8+24)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(d) < uint32(G) {
		goto r
	}
	H = G
s:
	I = H + 1
	if I != 0 {
		goto t
	}
u:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ac&64 != 0 {
		g = f
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ad - 1
	g = f
	goto a
r:
	H = d
	goto s
t:
	J = 16
	base.MemoryCopy(m, f+J, c+J, I)
	goto u
}
func Fn9756(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, b, t, u, S, T, k, v, w, x, y, U, V, W, l, n int32
	var d, z, A, X, e, o, B, Y, C, p, D, g, h, Z, E, aa int32
	var ab, F, q, G, r, i, H, c, ac, I, J, ad, K, ae, af, L int32
	var ag, ah, ai, aj, ak, al, am, f, an, ao, ap, N, aq, ar, as, at int32
	var au, j, O, P, s, Q, av int32
	R = m.G0
	b = R - 32
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(t) {
		goto i
	}
	if t == 0 {
		goto j
	}
	k = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v != 4 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	l = y
	n = 0
e:
	d = *(*int32)(unsafe.Add(a, _consts[47]))
	if n != 0 {
		j = d
		goto c
	}
	if l == d {
		j = d
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[48]))
	if z == 0 {
		goto l
	}
	c = z
m:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	if ac == 0 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if f == an {
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ao&64 != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	N = ap - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto b
	}
	Fn9443(m, f)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	as = Fn11648(m, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = as
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[47])) = au
	j = d
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	O = j
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
p:
	m.G0 = b + 32
	return
f:
	Fn9530(m, P, s, 0, s, Q)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto p
i:
	u = 1
	Fn9529(m, 0, u)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		P = u
		s = 0
		Q = 0
		goto f
	}
a:
	return
j:
	T = *(*int32)(unsafe.Add(a, _consts[47]))
	j = T
	goto c
q:
	U = Fn9553(m, k, b+12, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		P = 9
		s = w
		Q = k
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = W
	n = 0
	goto e
k:
	w = 1
	if v != w {
		goto q
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	l = x
	n = 1
	goto e
l:
	A = *(*int32)(unsafe.Add(a, _consts[49]))
	X = *(*int32)(unsafe.Add(a, _consts[33]))
	e = *(*int32)(unsafe.Add(a, uint32(X)+80))
	o = *(*int32)(unsafe.Add(a, uint32(A)+16))
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(o+(B|Y)<<2)))
	if C == -1 {
		goto r
	}
	p = C + o
	D = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if D == e {
		r = p
		goto g
	}
	g = p
	h = D
s:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if Z != B {
		goto d
	}
	if h == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if E != aa {
		goto d
	}
	ab = Fn28009(m, h+16, e+16, E)
	a = m.M
	if ab == 0 {
		r = g
		goto g
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if F == -1 {
		goto t
	}
	q = F + o
	G = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if G != e {
		g = q
		h = G
		goto s
	}
	r = q
g:
	i = r
h:
	if i == 0 {
		goto u
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, _consts[48])) = H
	c = H
	goto m
r:
	i = 0
	goto h
t:
	i = 0
	goto h
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	O = d
	goto o
n:
	I = *(*int32)(unsafe.Add(a, _consts[50]))
	if I == 0 {
		goto v
	}
	L = I
w:
	ag = *(*int32)(unsafe.Add(a, _consts[33]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	ai = Fn11291(m, L, ah, b+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+38)) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	*(*uint8)(unsafe.Add(a, uint32(c)+37)) = uint8(am)
	goto b
v:
	J = Fn9467(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = J
	K = 0
	Fn11260(m, J, 8, K, K)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[50]))
	L = af
	goto w
}
func Fn9835(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, c, h, u, G, H, I, i, J, j, k, K, v, l, n int32
	var o, w, x, y, p, z, q, L, r, N, O, P, Q, d, A, s int32
	var B, R, S, f, T, U, C, V, g, W, X, t, Y, e, D, Z int32
	var E, aa int32
	var ab, ac int64
	F = m.G0
	b = F - 96
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if h&4194304 != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u&262144 != 0 {
		goto g
	}
	d = c
	A = h
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A&776 != 0 {
		goto i
	}
	C = 0
	Fn9814(m, l0, d, B, s, C, 1, C)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(g)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = W | 8388608
	X = *(*int32)(unsafe.Add(a, uint32(g)+204))
	if X != 0 {
		goto d
	}
	t = g
j:
	Y = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = Y | 16
d:
	if d != b+4 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if D&64 != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	E = Z - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto a
	}
	if D&128 != 0 {
		goto k
	}
	Fn9443(m, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
a:
	m.G0 = b + 96
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = c - 48
	goto a
g:
	if h&776 == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = *(*int32)(unsafe.Add(a, _consts[51]))
	if H != I {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, _consts[33]))
	j = *(*int32)(unsafe.Add(a, uint32(J)+100))
	if i != j {
		goto l
	}
m:
	Fn11577(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = N + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	goto a
c:
	base.MemoryFill(m, b+4, int32(0), int32(92))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 7391
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u & 22544
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(O)
	ab = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	Fn11577(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d = b + 4
	A = Q
	goto h
l:
	k = *(*int32)(unsafe.Add(a, uint32(i)+12))
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k != K {
		goto c
	}
	v = 16
	l = 0
	if k == l {
		q = l
		goto e
	}
	n = i + v
	o = j + v
	w = k
n:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if x == y {
		goto o
	}
	q = x - y
e:
	if q != 0 {
		goto c
	}
	goto m
o:
	p = 1
	z = w - p
	if z != 0 {
		n = n + p
		o = o + p
		w = z
		goto n
	}
	q = l
	goto e
b:
	return
i:
	R = *(*int32)(unsafe.Add(a, uint32(s)+16))
	Fn9814(m, l0, d, B, R, s, 1, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(f)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = T | 8388608
	U = *(*int32)(unsafe.Add(a, uint32(f)+204))
	if U == 0 {
		t = f
		goto j
	}
	goto d
k:
	Fn28045(m, e)
	a = m.M
	goto a
}
func Fn9882(m *base.Module) {
	a := m.M
	var f, b, c, d, e, g int32
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[52]))
	d = *(*int32)(unsafe.Add(a, _consts[53]))
	if uint32(d) < uint32(c) {
		e = c - d
	} else {
		e = 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn11874(m, 64, 8667246, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10176(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, g, A, f, B, C, b, c, j, D, k, E, l, n, F, o int32
	var G, H, p, I, J, q, K, L, N, r, e, O, s, h, P, t int32
	var Q, u, R, S, v, T, U, V, w, W, X, Y, Z, i, aa, x int32
	var ab, y, ac, ad, ae, d int32
	_ = X
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if B != 6 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if C != 6 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = j + n
	e = Fn9490(m, r&-8+24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	s = e + 16
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != 0 {
		goto g
	}
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = P + 1
	if t != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = L&N&512 | 22
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + Q
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 262
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if R&64 != 0 {
		d = l1
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	v = S - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		d = l1
		goto a
	}
	Fn9443(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	d = l1
a:
	return d + 28
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if U == 0 {
		goto k
	}
	w = f
l:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = Fn11677(m, l0+W, w, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if aa == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ab - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11804(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
d:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = ae
	goto a
e:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + D
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if E&64 != 0 {
		goto m
	}
	l = 262
n:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l
	d = l1
	goto a
m:
	l = 6
	goto n
f:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + F
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
	p = 262
p:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = p
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if I&64 != 0 {
		d = l1
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	q = J - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		d = l1
		goto a
	}
	Fn9443(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	d = l1
	goto a
o:
	p = 6
	goto p
b:
	return 0
g:
	base.MemoryCopy(m, s, c+16, h)
	goto h
i:
	base.MemoryCopy(m, s+h, b+16, t)
	goto j
k:
	Fn10099(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	w = 25638056
	goto l
}
func Fn10323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var x, b, g, y, z, o, A, h, B, C, D, E, F, i, G, p int32
	var q, r, H, j, s, I, d, t, J, u, f, v, K, L, N, O int32
	var P, Q, R, k, S, T, U, V, W, X, Y, l, Z, aa, ab, ac int32
	var ad, w, ae, n, af, c, ag, ah, ai, e int32
	var aj int64
	x = m.G0
	b = x - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g&7296 == 0 {
		goto b
	}
	if g&128 == 0 {
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if y&2 != 0 {
		goto e
	}
	Fn10067(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 25638056
c:
	m.G0 = b + 32
	return e
b:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p&65280 == 0 {
		d = l2
		goto f
	}
	if p&255 == 10 {
		goto j
	}
	j = l2
k:
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	d = j
f:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = u & 255
	if int32(uint32(f)>>(uint(v)%32))&1 != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if f&29360128 == 0 {
		k = f
		goto g
	}
	if v != 8 {
		k = f
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(t)+16))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aj = *(*int64)(unsafe.Add(a, uint32(l0+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	P = Fn10073(m, O, b+8, N)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = R
g:
	S = Fn10064(m, k, b+16, int32(uint32(L)>>31), 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto d
	}
	Fn10074(m, l0, b+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn11805(m, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = 25638056
	goto c
e:
	if l4 == 0 {
		goto b
	}
	if g&7168 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[54]))
	if o == 0 {
		goto l
	}
	h = o
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h == B {
		goto n
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if C&8 == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	F = Fn11551(m, E, h)
	a = m.M
	i = F
h:
	if i != 0 {
		goto b
	}
	Fn10071(m, l0, 8405047)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		e = 25638056
		goto c
	}
a:
	return 0
l:
	A = Fn10033(m)
	a = m.M
	h = A
	goto m
n:
	i = 1
	goto h
o:
	i = 0
	goto h
j:
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = q + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if H == 0 {
		d = r
		goto f
	}
	j = r
	goto k
d:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = W & -3
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if X == 0 {
		c = l1
		goto i
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Y == 10 {
		goto p
	}
	n = l1
q:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = af
	c = n
i:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	e = c
	goto c
p:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if Z != 0 {
		goto r
	}
	w = l + 8
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if ae == 0 {
		c = w
		goto i
	}
	n = w
	goto q
r:
	aa = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ac = Fn10107(m, l1, b+16, 2, int32(uint32(ab)>>31), l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = ac
	goto c
}
func Fn10346(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, F, G, d, k, l, H, I, e, n, o, J, p, q, K, g int32
	var L, N, h, O, P, Q, R, S, T, b, r, U, V, s, W, X int32
	var t, Y, Z, aa, u, ab, ac, c, v, w, x, ad, i, y, ae, f int32
	var af, z, A, B, ag, j, ah, C, ai, D, aj, ak, al, am int32
	var an int64
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + G
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = l0 + k
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if H == 0 {
		goto j
	}
	e = l
k:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n != 8 {
		goto l
	}
	p = d
m:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if L == 6 {
		goto n
	}
	h = Fn11650(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if h != 0 {
		b = h
		r = h
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if P&6 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = 0
	B = Q
o:
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = A
b:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if ah == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ai - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11804(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
e:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = m.G0
	m.G0 = am + 32
	return al + 56
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn10105(m, k, l0)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		e = 25638056
		goto k
	}
a:
	return 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v&65280 == 0 {
		f = c
		goto g
	}
	if v&255 == 10 {
		goto p
	}
	i = c
q:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ae + 1
	f = i
g:
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0+z))) = an
	A = af
	B = z
	goto o
d:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if U == 10 {
		goto r
	}
	s = e
s:
	W = *(*int32)(unsafe.Add(a, uint32(q)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W)+24))
	t = m.T0[X].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, r, s, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Z&64 != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	u = aa - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto c
	}
	Fn9443(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ac == 0 {
		goto b
	}
	if t == 0 {
		goto b
	}
	c = t
	goto f
h:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10322(m, d, l0+R, l1, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if T == 0 {
		goto b
	}
	c = 25638056
	goto f
l:
	if n != 10 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if J != 8 {
		goto h
	}
	p = o + 8
	goto m
n:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	b = 0
	r = N
	goto d
r:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	s = V + 8
	goto s
p:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = w + 8
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if ad == 0 {
		f = x
		goto g
	}
	i = x
	goto q
}
func Fn10387(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, e, z, c, A, h, B, C, b, n, D, E, F, f, G, H int32
	var o, I, i, p, J, K, g, L, j, N, O, k, q, P, d, Q int32
	var r, R, s, S, t, T, u, v, U, V, l, W, w, X, x, Y int32
	var Z, aa int32
	var ab int64
	y = m.G0
	e = y - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if B == 12 {
		goto g
	}
	b = h
h:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if D == 1 {
		goto i
	}
	if n&255 == 10 {
		goto c
	}
	f = Fn9465(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 111669149697
	ab = *(*int64)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	i = f
	p = 2
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if J != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	g = c
d:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if L == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + O
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	if q&65280 == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = P + 1
e:
	d = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if d == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = Q - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s == 26 {
		goto n
	}
	u = d
	v = s
o:
	if v&-1008 != 0 {
		goto b
	}
	Fn11215(m, u)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if W == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	x = X - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11804(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	return aa + 28
g:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	b = C
	goto h
c:
	if b == c {
		g = c
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	i = o
	p = I + 1
	goto j
i:
	if n&255 == 10 {
		goto c
	}
	E = Fn10385(m, c, b, e+12, l0)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		g = E
		goto d
	}
a:
	return 0
k:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
	goto l
m:
	Fn11804(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
n:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if S&2 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = t
	v = T
	goto o
}
func Fn10446(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, c, g, r, s, t, u, v, w, x, y, h, i, z, b, j int32
	var A, k, l, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, d, R, S, T, U, n, V, o, W, X, e int32
	var f, Y, p float64
	_, _ = x, T
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + q
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 3 {
		goto g
	}
	if uint32(g) <= 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = c
i:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if j != 10 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	b = J + 8
	goto i
g:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 3
	return l1 + 28
d:
	return e
e:
	W = Fn10127(m, l0, o)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	e = W
	goto d
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 2
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10099(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	if v != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(l0)))
		return w
	}
k:
	x = 25493620
	y = *(*int32)(unsafe.Add(a, _consts[55]))
	h = y - 1
	*(*int32)(unsafe.Add(a, _consts[55])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		goto l
	}
m:
	z = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if z == 1 {
		o = i
		goto e
	}
	e = i
	goto d
c:
	return 0
l:
	*(*int32)(unsafe.Add(a, _consts[55])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
f:
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	if R != 0 {
		goto n
	}
	T = 25493620
	U = *(*int32)(unsafe.Add(a, _consts[55]))
	n = U - 1
	*(*int32)(unsafe.Add(a, _consts[55])) = n
	if n == 0 {
		goto o
	}
p:
	V = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if V != 1 {
		e = d
		goto d
	}
	o = d
	goto e
a:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Q)+8)) = 3
	d = l1 + 28
	goto f
b:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 2
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = P
	goto f
q:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N != 0 {
		goto a
	}
	goto b
r:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if L == 0 {
		goto b
	}
	goto a
j:
	switch j - 3 {
	case 0:
		goto a
	case 1:
		goto q
	case 2:
		goto s
	case 3:
		goto t
	case 4:
	case 5:
		goto u
	case 6:
		goto v
	default:
		goto b
	}
	goto r
v:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if I != 0 {
		goto a
	}
	goto b
u:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+72))
	if E == 3283 {
		goto a
	}
	F = Fn11669(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F != 0 {
		goto a
	}
	goto b
t:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if 1 < uint32(l) {
		goto a
	}
	if l == 0 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if B != 48 {
		goto a
	}
	goto b
s:
	f = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(f, f) != 0 {
		goto w
	}
	p = f
x:
	if base.F64_ne(p, float64(0)) != 0 {
		goto a
	}
	goto b
w:
	Fn11645(m, 18)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)))
	p = Y
	goto x
n:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	return S
o:
	*(*int32)(unsafe.Add(a, _consts[55])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
}
func Fn10728(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, w, c, x, y, z, b, h, o, p, A, q, f, i, B, C int32
	var D, r, E, d, j, F, G, k, H, I, J, e, K, L, g, N int32
	var O, P, Q, R, s, S, T, t, U, V, l, W, u, X, v, Y int32
	var Z, aa int32
	var ab int64
	n = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	b = l0 + z
	h = l0 + x
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if o != 8 {
		goto f
	}
	q = h
g:
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	i = l0 + y
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if B != 6 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	d = n
	j = C
i:
	F = *(*int32)(unsafe.Add(a, uint32(f)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+36))
	k = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, j, 5, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if k == 0 {
		goto j
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch R {
	case 0:
		goto k
	default:
		s = k
	case 15:
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = s
b:
	if d == 0 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if S&64 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	t = T - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto c
	}
	Fn9443(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if W == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	v = X - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11804(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return aa + 28
h:
	r = Fn11655(m, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = r
	j = r
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto c
n:
	Fn10099(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
f:
	switch o {
	case 0:
		goto n
	default:
		goto d
	case 10:
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if A != 8 {
		goto d
	}
	q = p + 8
	goto g
a:
	return 0
j:
	I = *(*int32)(unsafe.Add(a, uint32(f)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+20))
	e = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, j, 5, c, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if b == e {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	if Q == 0 {
		s = e
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto b
o:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if L != 10 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if N != 1 {
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(e))) = ab
	Fn9486(m, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto b
}
func Fn10916(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, d, b, i, w, j, k, e, x, y, z, A, B, C, D, E int32
	var F, G, H, I, c, J, K, f, L, l, N, n, O, P, Q, R int32
	var S, o, T, U, V, p, q, W, X, Y, Z, g, aa, r, ab, s int32
	var ac, ad, t int32
	var h, ae, u float64
	var af int64
	_ = U
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + v
	b = d
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if i != 10 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	b = H + 8
	goto f
a:
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	if J != 0 {
		goto h
	}
	if c != 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if aa == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	s = ab - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn11804(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
d:
	t = l1 + 28
j:
	return t
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	c = base.B2i32(I != 0)
	goto a
g:
	switch i - 3 {
	case 0:
		goto c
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
	default:
	}
q:
	c = 0
	goto a
p:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	c = base.B2i32(G != 0)
	goto a
o:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+72))
	if C == 3283 {
		goto r
	}
	D = Fn11669(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	c = D
	goto a
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	c = base.B2i32(z != 0)
	goto a
c:
	c = 1
	goto a
m:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < uint32(k) {
		goto c
	}
	e = 0
	if k == e {
		c = e
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if x == 48 {
		c = e
		goto a
	}
	goto c
l:
	h = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(h, h) != 0 {
		goto s
	}
	u = h
t:
	if base.F64_ne(u, float64(0)) != 0 {
		goto c
	}
	goto q
s:
	Fn11645(m, 18)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		ae = *(*float64)(unsafe.Add(a, uint32(b)))
		u = ae
		goto t
	}
b:
	return 0
r:
	c = 1
	goto a
h:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if L == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	n = N - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11804(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Q)+8)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	return R
i:
	af = *(*int64)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + S
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(o))) = af
	U = 25493620
	V = *(*int32)(unsafe.Add(a, _consts[55]))
	p = V - 1
	*(*int32)(unsafe.Add(a, _consts[55])) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p == 0 {
		goto u
	}
v:
	W = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if W != 1 {
		t = q
		goto j
	}
	X = Fn10127(m, l0, q)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	return X
u:
	*(*int32)(unsafe.Add(a, _consts[55])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto v
}
func Fn11241(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, p, G, e, H, b, I, J, K, L, N, O, P, q, r, c int32
	var s, t, u, j, Q, R, S, f, g, T, k, U, v, V, W, w int32
	var x, d, y, z, A, l, X, Y, Z, h, aa, n, B, C, D, ab int32
	var o, E, ac, i, ad int32
	var ae int64
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != 1 {
		goto h
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if J == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if K != 0 {
		goto b
	}
	Fn11235(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	O = N | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(O)
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if P == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if q == 0 {
		f = b
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if r == 0 {
		goto i
	}
	j = r
j:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if Q != 0 {
		f = j
		goto e
	}
	R = Fn11234(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = R
e:
	g = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if g == 0 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+196)))
	if T&1 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	if v&65280 == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = V + 1
c:
	Fn11235(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if w == 0 {
		h = b
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if x == 0 {
		goto k
	}
	l = x
l:
	X = *(*int32)(unsafe.Add(a, uint32(l)+48))
	if X != 0 {
		h = l
		goto f
	}
	Y = Fn11234(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = Y
f:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aa == 0 {
		goto d
	}
	n = h + 56
	B = *(*int32)(unsafe.Add(a, uint32(h)+64))
	if B&65280 == 0 {
		i = n
		goto g
	}
	if B&255 == 10 {
		goto m
	}
	o = n
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
	i = o
g:
	ae = *(*int64)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l1))) = ae
d:
	return
h:
	p = 1
	Fn9529(m, p, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = 0
	Fn9530(m, 1, e, e, e, e)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		return
	}
a:
	return
i:
	c = q
o:
	s = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if s != 0 {
		c = s
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if t != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	j = c
	goto j
p:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(t)+140)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = u
	goto q
k:
	d = w
r:
	y = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if y != 0 {
		d = y
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if z != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	l = d
	goto l
s:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(z)+140)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = A
	goto t
m:
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	D = C + 8
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(C)+17)))
	if ab == 0 {
		i = D
		goto g
	}
	o = D
	goto n
}
func Fn11416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, f, e, s, t, N, O, k, l, P, u, n, v, g, h, Q int32
	var w, R, S, x, o, y, p, i, b, q, z, r, A, T, B, U int32
	var C, V, W, X, Y, Z, aa, ab, d, ac, ad, D, ae, af, ag, ah int32
	var ai, aj, E, ak, F, al, am, j, G, an, H, I, ao, J, K, ap int32
	var c int32
	_, _ = N, aa
	L = m.G0
	f = L - 16
	m.G0 = f
	e = -1
	s = *(*int32)(unsafe.Add(a, _consts[49]))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t == 0 {
		goto i
	}
	k = t
j:
	l = *(*int32)(unsafe.Add(a, uint32(s)+16))
	P = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l+(P|k)<<2)))
	if u == -1 {
		goto k
	}
	n = u + l
	v = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if v == l0 {
		p = n
		goto e
	}
	g = n
	h = v
l:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if Q != k {
		goto d
	}
	if h == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w != R {
		goto d
	}
	S = Fn28009(m, h+16, l0+16, w)
	a = m.M
	if S == 0 {
		p = g
		goto e
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if x == -1 {
		goto m
	}
	o = x + l
	y = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if y != l0 {
		g = o
		h = y
		goto l
	}
	p = o
e:
	i = p
f:
	if i == 0 {
		c = e
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if l2 != 4 {
		r = q
		goto g
	}
	if l3 != 4 {
		r = q
		goto g
	}
	z = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(z)
	r = z
g:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	if l2&r&255 == 0 {
		c = e
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[50]))
	if T == 0 {
		goto n
	}
o:
	if A&1 == 0 {
		goto p
	}
q:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if ac&64 == 0 {
		goto r
	}
s:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if D != 0 {
		goto t
	}
u:
	if A&1 == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aj == d {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if E&64 != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	F = ak - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto b
	}
	if E&128 != 0 {
		goto v
	}
	Fn9443(m, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
b:
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d == am {
		goto w
	}
	j = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if G&64 != 0 {
		c = j
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = an - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	if H != 0 {
		c = j
		goto a
	}
	if G&128 == 0 {
		K = j
		goto h
	}
	Fn28045(m, l1)
	a = m.M
	c = j
a:
	m.G0 = f + 16
	return c
i:
	N = Fn11774(m, l0)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = O
	goto j
k:
	i = 0
	goto f
m:
	i = 0
	goto f
n:
	B = Fn9467(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = B
	C = 0
	Fn11260(m, B, 8, C, C)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		goto o
	}
c:
	return 0
p:
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(b)+37)) = uint8(q)
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int32)(unsafe.Add(a, _consts[50]))
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	aa = Fn11291(m, Y, Z, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	goto q
r:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad + 1
	goto s
h:
	Fn9443(m, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	c = K
	goto a
x:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if I&64 != 0 {
		c = e
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = ao - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	if J != 0 {
		c = e
		goto a
	}
	if I&128 == 0 {
		K = e
		goto h
	}
	Fn28045(m, l1)
	a = m.M
	c = e
	goto a
t:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ah = m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, b, l1, ae, af, ag, l3)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	if ah != 0 {
		goto x
	}
	goto u
v:
	Fn28045(m, d)
	a = m.M
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	c = 0
	goto a
}
func Fn11585(m *base.Module, l0 int32) {
	a := m.M
	var B, C, D, c, E, F, n, o, G, H, f, I, J, K, L, N int32
	var O, P, Q, p, b, q, R, g, r, S, T, h, U, V, s, i int32
	var W, X, t, j, Y, Z, u, k, aa, ab, v, ac, d, l, ad, ae int32
	var w, e, x, y, z, af, ag, A, ah, ai int32
	B = m.G0
	m.G0 = B - 32
	C = m.G0
	if C < 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c&1 != 0 {
		goto e
	}
	n = c
f:
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o != 0 {
		goto g
	}
	f = c
h:
	if f&1 != 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	O = Fn9490(m, N<<4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = O
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Q == 0 {
		goto a
	}
	p = 0
	b = p
	q = p
k:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = R + b
	r = g + 8
	S = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if S == 12 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g+4)))
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l&1 != 0 {
		goto m
	}
	w = l
n:
	e = w + b
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(e+8))) = x
	*(*int32)(unsafe.Add(a, uint32(e+4))) = ac
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	if x&65280 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y&15 != 8 {
		goto o
	}
	z = 0
p:
	if z == 0 {
		goto q
	}
	Fn11809(m, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
c:
	A = q + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(A) < uint32(ah) {
		b = b + 16
		q = A
		goto k
	}
a:
	ai = m.G0
	m.G0 = ai + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	E = *(*int32)(unsafe.Add(a, _consts[36]))
	F = *(*int32)(unsafe.Add(a, uint32(E+c)))
	n = F
	goto f
g:
	Fn11585(m, o)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		f = H
		goto h
	}
b:
	return
i:
	I = *(*int32)(unsafe.Add(a, _consts[36]))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	K = Fn9490(m, J<<4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(I+f))) = K
	goto j
l:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(T)+40))
	if h&1 != 0 {
		goto r
	}
	s = h
s:
	i = s + b
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if W == 12 {
		goto t
	}
	t = i
u:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j&1 != 0 {
		goto v
	}
	u = j
w:
	*(*int32)(unsafe.Add(a, uint32(u+b))) = t
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if k&1 != 0 {
		goto x
	}
	v = k
y:
	*(*int32)(unsafe.Add(a, uint32(v+b+8))) = 12
	goto c
r:
	U = *(*int32)(unsafe.Add(a, _consts[36]))
	V = *(*int32)(unsafe.Add(a, uint32(U+h)))
	s = V
	goto s
t:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	t = X
	goto u
v:
	Y = *(*int32)(unsafe.Add(a, _consts[36]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+j)))
	u = Z
	goto w
x:
	aa = *(*int32)(unsafe.Add(a, _consts[36]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+k)))
	v = ab
	goto y
m:
	ad = *(*int32)(unsafe.Add(a, _consts[36]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+l)))
	w = ae
	goto n
o:
	z = y & 128
	goto p
q:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = af + 1
	goto c
}
func Fn11675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, e, h, k, l, n, c, o, D, E, p, F, G, H, I, J int32
	var K, q, i, L, d, r, j, s, t, u, f, v, N, O, w, P int32
	var Q, R, S, T, U, x, y, V, g, W, z, X, Y, Z, A, aa int32
	var ab, B, ac, b, ad int32
	_ = aa
	C = m.G0
	e = C - 16
	m.G0 = e
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if h == 4 {
		i = l1
		goto c
	}
	if h == 10 {
		goto k
	}
	c = l1
	o = h
l:
	if o != 8 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	p = *(*int32)(unsafe.Add(a, uint32(E)+92))
	if p == 0 {
		goto d
	}
	F = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, 6, l0, c, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		b = 0
		goto b
	}
d:
	H = Fn11640(m, c, e+15)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if J != 1 {
		d = c
		r = H
		goto e
	}
	Fn11659(m, 9156953, c, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = -1
	if l0 == c {
		b = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	b = q
b:
	m.G0 = e + 16
	return b
f:
	Fn11874(m, 1, 8618297, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if j == 4 {
		y = l2
		goto g
	}
	if j == 10 {
		goto m
	}
	f = l2
	v = j
n:
	if v != 8 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+20))
	w = *(*int32)(unsafe.Add(a, uint32(O)+92))
	if w == 0 {
		goto h
	}
	P = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, 6, l0, d, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		b = 0
		goto b
	}
h:
	R = Fn11640(m, f, e+14)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	if T != 1 {
		g = R
		goto i
	}
	Fn11659(m, 9156953, d, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = -1
	if l0 == d {
		b = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	b = x
	goto b
c:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	d = i
	r = L
	goto e
k:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = k + 8
	n = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if n == 4 {
		i = l
		goto c
	}
	c = l
	o = n
	goto l
a:
	return 0
i:
	if 32 <= uint32(g) {
		goto o
	}
	if l0 == d {
		goto p
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = r << (uint(g) % 32)
	b = 0
	goto b
g:
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	g = V
	goto i
m:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = s + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if u == 4 {
		y = t
		goto g
	}
	f = t
	v = u
	goto n
o:
	if 0 < g {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	if X == 0 {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if Y&1 != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, _consts[58]))
	A = 0
	aa = Fn10008(m, Z, A, 8618297, A)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	B = -1
	if l0 == d {
		b = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	b = B
	goto b
q:
	if l0 == d {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	b = z
	goto b
r:
	Fn11805(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto s
p:
	Fn11805(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn11676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, e, h, l, n, o, c, p, C, D, q, E, F, G, H, I int32
	var J, r, i, K, d, j, k, s, t, u, f, v, L, N, w, O int32
	var P, Q, R, S, T, x, y, U, g, V, W, X, Y, z, Z, aa int32
	var A, ab, b, ac int32
	_ = Z
	B = m.G0
	e = B - 16
	m.G0 = e
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if h == 4 {
		i = l1
		goto c
	}
	if h == 10 {
		goto k
	}
	c = l1
	p = h
l:
	if p != 8 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	q = *(*int32)(unsafe.Add(a, uint32(D)+92))
	if q == 0 {
		goto d
	}
	E = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, 7, l0, c, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		b = 0
		goto b
	}
d:
	G = Fn11640(m, c, e+15)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if I != 1 {
		d = c
		j = G
		goto e
	}
	Fn11659(m, 9156057, c, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = -1
	if l0 == c {
		b = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	b = r
b:
	m.G0 = e + 16
	return b
f:
	Fn11874(m, 1, 8618297, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if k == 4 {
		y = l2
		goto g
	}
	if k == 10 {
		goto m
	}
	f = l2
	v = k
n:
	if v != 8 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+20))
	w = *(*int32)(unsafe.Add(a, uint32(N)+92))
	if w == 0 {
		goto h
	}
	O = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, 7, l0, d, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		b = 0
		goto b
	}
h:
	Q = Fn11640(m, f, e+14)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	if S != 1 {
		g = Q
		goto i
	}
	Fn11659(m, 9156057, d, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	x = -1
	if l0 == d {
		b = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	b = x
	goto b
c:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	d = i
	j = K
	goto e
k:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = l + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if o == 4 {
		i = n
		goto c
	}
	c = n
	p = o
	goto l
a:
	return 0
i:
	if 32 <= uint32(g) {
		goto o
	}
	if l0 == d {
		goto p
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = j >> (uint(g) % 32)
q:
	b = 0
	goto b
g:
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	g = U
	goto i
m:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = s + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if u == 4 {
		y = t
		goto g
	}
	f = t
	v = u
	goto n
o:
	if 0 < g {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, _consts[8]))
	if W == 0 {
		goto f
	}
	X = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if X&1 != 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, _consts[58]))
	z = 0
	Z = Fn10008(m, Y, z, 8618297, z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	A = -1
	if l0 == d {
		b = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	b = A
	goto b
r:
	if l0 == d {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = j >> 31
	goto q
s:
	Fn11805(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto t
p:
	Fn11805(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn12012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, x, c, y, n, f, o, d, g, p, q, l, h, i, r, z int32
	var e, j, s, t, u, k, A, v, B, C, w, D, E, F int32
	_, _, _, _, _ = B, C, D, E, F
	if l0 != 3 {
		goto c
	}
	if l1&-24577 != 6 {
		goto d
	}
	b = Fn12042(m, 8484166, 67108864, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 0 <= b {
		goto e
	}
	w = -1
f:
	return w
c:
	*(*int32)(unsafe.Add(a, _consts[59])) = 5
	return -1
d:
	*(*int32)(unsafe.Add(a, _consts[59])) = 66
	return -1
b:
	E = Fn12030(m, b)
	a = m.M
	F = Fn12030(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[59])) = 48
	return -1
g:
	D = Fn27779(m, b)
	a = m.M
	return -1
a:
	return 0
e:
	c = Fn12042(m, 8484166, 67108864, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c < 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, _consts[60]))
	f = *(*int32)(unsafe.Add(a, _consts[61]))
	if f <= b {
		goto h
	}
	l = f
	h = n
i:
	i = h + b*12
	*(*int64)(unsafe.Add(a, uint32(i))) = 12884901888
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 6
	r = base.B2i32(16383 < uint32(l1))
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(r)
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(z)
	if uint32(l) <= uint32(c) {
		goto j
	}
	u = h
k:
	k = u + c*12
	*(*int64)(unsafe.Add(a, uint32(k))) = 12884901888
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 6
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(r)
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(A)
	v = m.Gophper.Sock_pair(m, b, c)
	a = m.M
	if v != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	w = 0
	goto f
h:
	if f != 0 {
		goto m
	}
	o = 64
n:
	d = o
o:
	if d <= b {
		d = d << 1
		goto o
	}
	g = Fn28047(m, n, d*12)
	a = m.M
	if g == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[61]))
	q = (d - p) * 12
	if q != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, _consts[61])) = d
	*(*int32)(unsafe.Add(a, _consts[60])) = g
	l = d
	h = g
	goto i
m:
	o = f
	goto n
p:
	base.MemoryFill(m, g+p*12, int32(0), q)
	goto q
j:
	e = l
r:
	if e <= c {
		e = e << 1
		goto r
	}
	j = Fn28047(m, h, e*12)
	a = m.M
	if j == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[61]))
	t = (e - s) * 12
	if t != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, _consts[61])) = e
	*(*int32)(unsafe.Add(a, _consts[60])) = j
	u = j
	goto k
s:
	base.MemoryFill(m, j+s*12, int32(0), t)
	goto t
l:
	B = Fn12030(m, b)
	a = m.M
	C = Fn12030(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[59])) = v
	return -1
}
func Fn12057(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, b, e, w, x, l, n, y, g, c, o, p, i, q, r, z int32
	var s, A, B, h, C, D, d, t, j, E, F, G, k, u, H, I int32
	var J, f int32
	_, _, _, _ = C, D, F, I
	v = m.G0
	b = v - 48
	m.G0 = b
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch e - 114 {
	case 0, 5:
		goto d
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = 28
	f = 0
a:
	m.G0 = b + 48
	return f
d:
	w = Fn12050(m, b+36)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		f = 0
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	y = base.B2i32(e == 114)
	if e == 114 {
		goto e
	}
	g = n
f:
	if g < 0 {
		goto c
	}
	c = Fn28044(m, 192)
	a = m.M
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	o = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34359738369
	i = c
	q = o
g:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8990491
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8741309
	z = *(*int32)(unsafe.Add(a, _consts[62]))
	s = Fn12053(m, b+20, 8741287, r, b+24, b+4, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if q != 0 {
		goto h
	}
i:
	if e == 114 {
		goto j
	}
	h = l
k:
	Fn28045(m, i)
	a = m.M
	C = Fn12030(m, g)
	a = m.M
	if s != 0 {
		goto l
	}
	d = Fn28044(m, 12)
	a = m.M
	if d != 0 {
		goto m
	}
n:
	Fn28045(m, d)
	a = m.M
	F = Fn12030(m, h)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	u = m.Gophper.Proc_wait(m, G, k, b+44)
	a = m.M
	if u < k {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, _consts[59])) = 48
	f = 0
	goto a
b:
	return 0
c:
	p = 0
	i = p
	q = p
	goto g
e:
	g = l
	goto f
h:
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn28045(m, B)
	a = m.M
	goto i
j:
	h = n
	goto k
l:
	D = Fn12030(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[59])) = s
	f = 0
	goto a
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	I = 25667132
	J = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, _consts[63])) = d
	f = j
	goto a
m:
	if e == 114 {
		goto r
	}
	t = 8425811
s:
	j = Fn27944(m, h, t)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if j != 0 {
		goto q
	}
	goto n
r:
	t = 8623239
	goto s
o:
	*(*int32)(unsafe.Add(a, _consts[59])) = 0 - u
	goto p
}
func Fn12184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, u, f, h, i, j, v, w, b, x, y, k, z, A, B, C int32
	var D, E, F, G, H, l, I, d, n, o, J, K, L, p, N, O int32
	var P, q, Q, R, S, T, U, V, r, e, c, s, W int32
	var g int64
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto c
	}
	f = -2
	if l0 == 0 {
		c = f
		goto b
	}
	if uint32(l1-10) < 4294967287 {
		c = f
		goto b
	}
	if 250 < uint32(l2) {
		c = f
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
		goto d
	}
	j = h
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if v == 0 {
		goto f
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	b = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, w, 55728, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b == 0 {
		c = -3
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	k = l1 * 400000
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, y, k, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	C = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, C, k+136, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, G, 262148, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d != 0 {
		goto h
	}
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if p != 0 {
		goto j
	}
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if q != 0 {
		goto l
	}
m:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[U].(func(*base.Module, int32, int32))(m, T, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	s = -3
n:
	W = m.G0
	m.G0 = W + 32
	return s
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = c
	goto n
d:
	i = 8778
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	j = i
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 8779
	goto g
a:
	return 0
o:
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = 0
	if l2 != 0 {
		goto p
	}
	r = 30
q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 256
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1*100000 - 19
	base.MemoryFill(m, b+88, e, int32(256))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = 1
	c = e
	goto b
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if l != 0 {
		goto r
	}
	o = 0
s:
	if o != 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[K].(func(*base.Module, int32, int32))(m, J, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto i
r:
	o = n
	goto s
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[O].(func(*base.Module, int32, int32))(m, N, p)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto k
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[R].(func(*base.Module, int32, int32))(m, Q, q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto m
p:
	r = l2
	goto q
}
func Fn12279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, q, b, f, r, k, s, i, t, e, h, j, l, n, u, v int32
	var w, x, y, g, c, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, o, p, O, P, Q, R, S, T, U, V, W, X int32
	_ = C
	d = 0
	q = m.G0
	b = q - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	if l0 == d {
		g = d
		c = d
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if f == 0 {
		g = d
		c = d
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if r != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if k < 2 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	i = *(*int32)(unsafe.Add(a, uint32(s+k<<2-8)))
	if i == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = i
	h = f
	j = base.B2i32(t == 0)
c:
	l = *(*int32)(unsafe.Add(a, _consts[64]))
	n = *(*int32)(unsafe.Add(a, _consts[65]))
	if j == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	m.T0[l].(func(*base.Module, int32, int32, int32))(m, n, 9298924, b - -64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = e
	c = h
b:
	z = *(*int32)(unsafe.Add(a, _consts[64]))
	A = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	m.T0[z].(func(*base.Module, int32, int32, int32))(m, A, 9297417, b+48)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn12704(m, b+92, l2, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if E != 0 {
		goto j
	}
k:
	if l0 == 0 {
		goto d
	}
	Fn12268(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[64]))
	p = *(*int32)(unsafe.Add(a, _consts[65]))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if O != 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	m.T0[o].(func(*base.Module, int32, int32, int32))(m, p, 9298924, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	U = *(*int32)(unsafe.Add(a, _consts[65]))
	V = *(*int32)(unsafe.Add(a, _consts[64]))
	m.T0[V].(func(*base.Module, int32, int32, int32))(m, U, 9356698, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn12268(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	m.G0 = b + 96
	return
f:
	e = f
	h = d
	j = d
	goto c
g:
	e = f
	h = d
	j = 1
	goto c
h:
	g = 0
	c = f
	goto b
i:
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	m.T0[l].(func(*base.Module, int32, int32, int32))(m, n, 9298884, b+80)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		g = e
		c = h
		goto b
	}
a:
	return
j:
	F = *(*int32)(unsafe.Add(a, _consts[64]))
	G = *(*int32)(unsafe.Add(a, _consts[65]))
	H = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	m.T0[F].(func(*base.Module, int32, int32, int32))(m, G, 8580673, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[K].(func(*base.Module, int32))(m, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto k
l:
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	m.T0[o].(func(*base.Module, int32, int32, int32))(m, p, 9298884, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn12325(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, aA, f, p, aB, q, r, s, aq, aC, aD, t, u, v int32
	var aE, w, x, y, ar, aF, aG, z, A, k, B, aH, g, C, aI, D int32
	var E, F, as, aJ, aK, G, H, I, aL, J, K, L, at, aM, aN, N int32
	var O, l, P, h, au, av, aO, i, Q, aP, R, S, T, aw, aQ, aR int32
	var U, V, W, aS, X, Y, Z, ax, aT, aU, aa, ab, n, ac, aV, j int32
	var ad, aW, ae, af, ag, ay, aX, aY, ah, ai, aj, aZ, ak, al, am, az int32
	var a0, a1, an, ao, o, ap, a int32
	_, _, _, _ = aA, aH, aO, aV
	if l1 == 0 {
		goto k
	}
	switch l0 - 47 {
	case 0, 15:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto l
	default:
	}
	if l0 == 32 {
		goto b
	}
l:
	if l0 <= 255 {
		goto m
	}
	e = 1
	aA = 23248868
	f = 0
	if uint32(l0) <= 65535 {
		goto n
	}
	v = *(*int32)(unsafe.Add(b, _consts[66]))
	if v == 0 {
		k = f
		goto c
	}
	if v <= 0 {
		k = f
		goto c
	}
	aE = *(*int32)(unsafe.Add(b, _consts[67]))
	w = v - 1
	x = f
o:
	y = int32(uint32(w+x) >> 1)
	ar = aE + y<<3
	aF = *(*int32)(unsafe.Add(b, uint32(ar)))
	if uint32(l0) < uint32(aF) {
		goto p
	}
	aG = *(*int32)(unsafe.Add(b, uint32(ar)+4))
	if uint32(l0) <= uint32(aG) {
		goto q
	}
	z = w
	A = y + 1
r:
	if A <= z {
		w = z
		x = A
		goto o
	}
s:
	k = 0
c:
	B = k
g:
	if B != 0 {
		a = e
		goto a
	}
	if l0 == 12295 {
		a = e
		goto a
	}
	if uint32(l0-19968) < 20902 {
		a = e
		goto a
	}
	if uint32(l0-12321) < 9 {
		a = e
		goto a
	}
	aH = 23249352
	g = 0
	if uint32(l0) <= 65535 {
		goto t
	}
	I = *(*int32)(unsafe.Add(b, _consts[68]))
	if I == 0 {
		l = g
		goto d
	}
	if I <= 0 {
		l = g
		goto d
	}
	aL = *(*int32)(unsafe.Add(b, _consts[69]))
	J = I - 1
	K = g
u:
	L = int32(uint32(J+K) >> 1)
	at = aL + L<<3
	aM = *(*int32)(unsafe.Add(b, uint32(at)))
	if uint32(l0) < uint32(aM) {
		goto v
	}
	aN = *(*int32)(unsafe.Add(b, uint32(at)+4))
	if uint32(l0) <= uint32(aN) {
		goto w
	}
	N = J
	O = L + 1
x:
	if O <= N {
		J = N
		K = O
		goto u
	}
y:
	l = 0
d:
	P = l
h:
	if P != 0 {
		a = e
		goto a
	}
	h = e
z:
	au = l0 - 45
	if int32(1)<<(uint(au)%32)&8195 != 0 {
		goto A
	}
	av = 0
B:
	if av != 0 {
		a = h
		goto a
	}
	if l0 == 95 {
		a = h
		goto a
	}
	if 256 <= l0 {
		goto C
	}
	if l0 == 183 {
		a = h
		goto a
	}
b:
	a = 0
a:
	return a
k:
	switch l0 - 47 {
	case 0, 15:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto D
	default:
	}
	if l0 == 32 {
		goto b
	}
D:
	c = 1
	if uint32(l0-48) < 11 {
		a = c
		goto a
	}
	if uint32(l0&-33-65) < 26 {
		a = c
		goto a
	}
	if uint32(l0-45) < 2 {
		a = c
		goto a
	}
	if l0 == 95 {
		a = c
		goto a
	}
	if l0 == 183 {
		a = c
		goto a
	}
	if uint32(l0-65536) < 917504 {
		a = c
		goto a
	}
	if uint32(l0-65008) < 526 {
		a = c
		goto a
	}
	if uint32(l0-63744) < 1232 {
		a = c
		goto a
	}
	if uint32(l0-12289) < 43007 {
		a = c
		goto a
	}
	if uint32(l0-11264) < 1008 {
		a = c
		goto a
	}
	if uint32(l0-8304) < 288 {
		a = c
		goto a
	}
	if uint32(l0-8255) < 2 {
		a = c
		goto a
	}
	if l0&-2 == 8204 {
		a = c
		goto a
	}
	if uint32(l0-895) < 7297 {
		a = c
		goto a
	}
	if uint32(l0-248) < 646 {
		a = c
		goto a
	}
	if uint32(l0-192) < 23 {
		a = c
		goto a
	}
	if 31 <= uint32(l0-216) {
		goto b
	}
	a = c
	goto a
m:
	d = 1
	if uint32(l0-192) < 23 {
		a = d
		goto a
	}
	if uint32(l0&-33-65) < 26 {
		a = d
		goto a
	}
	if uint32(l0-48) < 10 {
		a = d
		goto a
	}
	if 247 < l0 {
		a = d
		goto a
	}
	if 31 <= uint32(l0-216) {
		h = d
		goto z
	}
	a = d
	goto a
n:
	p = *(*int32)(unsafe.Add(b, _consts[70]))
	if p == 0 {
		k = f
		goto c
	}
	if p <= 0 {
		k = f
		goto c
	}
	aB = *(*int32)(unsafe.Add(b, _consts[71]))
	q = p - 1
	r = f
E:
	s = int32(uint32(q+r) >> 1)
	aq = aB + s<<2
	aC = int32(*(*uint16)(unsafe.Add(b, uint32(aq))))
	if l0 < aC {
		goto F
	}
	aD = int32(*(*uint16)(unsafe.Add(b, uint32(aq)+2)))
	if uint32(l0&65535) <= uint32(aD) {
		goto G
	}
	t = q
	u = s + 1
H:
	if u <= t {
		q = t
		r = u
		goto E
	}
	goto s
F:
	t = s - 1
	u = r
	goto H
G:
	B = 1
	goto g
p:
	z = y - 1
	A = x
	goto r
q:
	B = 1
	goto g
t:
	C = *(*int32)(unsafe.Add(b, _consts[72]))
	if C == 0 {
		l = g
		goto d
	}
	if C <= 0 {
		l = g
		goto d
	}
	aI = *(*int32)(unsafe.Add(b, _consts[73]))
	D = C - 1
	E = g
I:
	F = int32(uint32(D+E) >> 1)
	as = aI + F<<2
	aJ = int32(*(*uint16)(unsafe.Add(b, uint32(as))))
	if l0 < aJ {
		goto J
	}
	aK = int32(*(*uint16)(unsafe.Add(b, uint32(as)+2)))
	if uint32(l0&65535) <= uint32(aK) {
		goto K
	}
	G = D
	H = F + 1
L:
	if H <= G {
		D = G
		E = H
		goto I
	}
	goto y
J:
	G = F - 1
	H = E
	goto L
K:
	P = 1
	goto h
v:
	N = L - 1
	O = K
	goto x
w:
	P = 1
	goto h
A:
	av = base.B2i32(uint32(au) <= 13)
	goto B
C:
	aO = 23249276
	i = 0
	if uint32(l0) <= 65535 {
		goto M
	}
	W = *(*int32)(unsafe.Add(b, _consts[74]))
	if W == 0 {
		n = i
		goto e
	}
	if W <= 0 {
		n = i
		goto e
	}
	aS = *(*int32)(unsafe.Add(b, _consts[75]))
	X = W - 1
	Y = i
N:
	Z = int32(uint32(X+Y) >> 1)
	ax = aS + Z<<3
	aT = *(*int32)(unsafe.Add(b, uint32(ax)))
	if uint32(l0) < uint32(aT) {
		goto O
	}
	aU = *(*int32)(unsafe.Add(b, uint32(ax)+4))
	if uint32(l0) <= uint32(aU) {
		goto P
	}
	aa = X
	ab = Z + 1
Q:
	if ab <= aa {
		X = aa
		Y = ab
		goto N
	}
R:
	n = 0
e:
	ac = n
i:
	if ac != 0 {
		a = h
		goto a
	}
	aV = 23249416
	j = 0
	if uint32(l0) <= 65535 {
		goto S
	}
	aj = *(*int32)(unsafe.Add(b, _consts[76]))
	if aj == 0 {
		o = j
		goto f
	}
	if aj <= 0 {
		o = j
		goto f
	}
	aZ = *(*int32)(unsafe.Add(b, _consts[77]))
	ak = aj - 1
	al = j
T:
	am = int32(uint32(ak+al) >> 1)
	az = aZ + am<<3
	a0 = *(*int32)(unsafe.Add(b, uint32(az)))
	if uint32(l0) < uint32(a0) {
		goto U
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(az)+4))
	if uint32(l0) <= uint32(a1) {
		goto V
	}
	an = ak
	ao = am + 1
W:
	if ao <= an {
		ak = an
		al = ao
		goto T
	}
X:
	o = 0
f:
	ap = o
j:
	if ap != 0 {
		a = h
		goto a
	}
	goto b
M:
	Q = *(*int32)(unsafe.Add(b, _consts[78]))
	if Q == 0 {
		n = i
		goto e
	}
	if Q <= 0 {
		n = i
		goto e
	}
	aP = *(*int32)(unsafe.Add(b, _consts[79]))
	R = Q - 1
	S = i
Y:
	T = int32(uint32(R+S) >> 1)
	aw = aP + T<<2
	aQ = int32(*(*uint16)(unsafe.Add(b, uint32(aw))))
	if l0 < aQ {
		goto Z
	}
	aR = int32(*(*uint16)(unsafe.Add(b, uint32(aw)+2)))
	if uint32(l0&65535) <= uint32(aR) {
		goto aa
	}
	U = R
	V = T + 1
ab:
	if V <= U {
		R = U
		S = V
		goto Y
	}
	goto R
Z:
	U = T - 1
	V = S
	goto ab
aa:
	ac = 1
	goto i
O:
	aa = Z - 1
	ab = Y
	goto Q
P:
	ac = 1
	goto i
S:
	ad = *(*int32)(unsafe.Add(b, _consts[80]))
	if ad == 0 {
		o = j
		goto f
	}
	if ad <= 0 {
		o = j
		goto f
	}
	aW = *(*int32)(unsafe.Add(b, _consts[81]))
	ae = ad - 1
	af = j
ac:
	ag = int32(uint32(ae+af) >> 1)
	ay = aW + ag<<2
	aX = int32(*(*uint16)(unsafe.Add(b, uint32(ay))))
	if l0 < aX {
		goto ad
	}
	aY = int32(*(*uint16)(unsafe.Add(b, uint32(ay)+2)))
	if uint32(l0&65535) <= uint32(aY) {
		goto ae
	}
	ah = ae
	ai = ag + 1
af:
	if ai <= ah {
		ae = ah
		af = ai
		goto ac
	}
	goto X
ad:
	ah = ag - 1
	ai = af
	goto af
ae:
	ap = 1
	goto j
U:
	an = am - 1
	ao = al
	goto W
V:
	ap = 1
	goto j
}
func Fn12338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var X, t, a2, a3, a4, a5, c, Y, a6, Z, u, a7, aa, ab, ac, v int32
	var w, ad, a8, d, ae, h, i, j, a9, k, ba, af, ag, ah, ai, x int32
	var aj, ak, al, y, am, an, ao, ap, l, z, aq, A, ar, as, at, B int32
	var au, av, C, D, E, aw, ax, F, G, H, ay, bb, bc, bd, e, az int32
	var n, be, o, p, bf, q, bg, aA, aB, aC, aD, I, aE, aF, aG, J int32
	var aH, aI, aJ, aK, r, K, aL, L, aM, aN, aO, N, aP, aQ, O, P int32
	var Q, aR, aS, R, S, T, aT, bh, bi, bj, f, aU, bk, bl, aV, U int32
	var s, bm, bn, V, bo, bp, g, aW, bq, br, bs, aX, bt, W, bu, aY int32
	var bv, aZ, bw, bx, by, b, bz, a0, bA, bB, a1, bC int32
	X = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == X {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if a2 != 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if a3 == 0 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+72))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+68))
	if a4 != a5 {
		goto g
	}
	b = X
a:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int32)(unsafe.Add(a, uint32(bz)+68))
	if a0 != 0 {
		goto p
	}
h:
	if b == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	bC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if bC != -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = -2
b:
	return
g:
	c = 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if Y == 0 {
		b = c
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	switch a6 + 2 {
	case 0, 3:
		b = c
		goto a
	default:
	}
	if l2 <= 0 {
		goto i
	}
	if l3 != 0 {
		goto i
	}
	Z = l2
	u = l1
q:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aa = a7 - 9
	if 23 < uint32(aa) {
		goto j
	}
	if int32(1)<<(uint(aa)%32)&8388627 == 0 {
		goto j
	}
	ab = 1
	ac = Z - ab
	if ac != 0 {
		Z = ac
		u = u + ab
		goto q
	}
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if v == 0 {
		b = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v)+36))
	if ad != 0 {
		goto r
	}
	d = 0
s:
	ae = *(*int32)(unsafe.Add(a, uint32(w)+44))
	if ae != 0 {
		goto t
	}
u:
	az = *(*int32)(unsafe.Add(a, uint32(w)+48))
	if az == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(az)+40))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(be)+8))
	p = 0
	bf = m.G0
	q = bf - 16
	m.G0 = q
	if n == p {
		f = p
		goto c
	}
	if o == 0 {
		f = p
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bg == 0 {
		f = p
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aB = base.I32_rotl(aA, int32(15))
	aC = aA ^ 15104
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aD != 0 {
		goto v
	}
	aJ = aB
	aK = aC
w:
	r = aK * 9
	K = base.I32_rotl(aJ+r, int32(7)) * 5
	if d == 0 {
		O = K
		P = r
		goto k
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aL == 0 {
		O = K
		P = r
		goto k
	}
	L = d + 1
	aM = aL
	aN = K
	aO = r
x:
	N = (aO + aM&255) * 9
	aP = base.I32_rotl(N+aN, int32(7)) * 5
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aQ != 0 {
		L = L + 1
		aM = aQ
		aN = aP
		aO = N
		goto x
	}
	O = aP
	P = N
k:
	Q = 0
	aR = P * 9
	aS = 5
	R = base.I32_rotl(O+aR, int32(7)) * aS
	S = R ^ aR + base.I32_rotl(R, int32(14))
	T = S ^ R + base.I32_rotl(S, int32(26))
	aT = T ^ S + base.I32_rotl(T, aS)
	bh = Fn12292(m, n, o, d, Q, aT^T+base.I32_rotl(aT, int32(24)), q+12)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if bi == Q {
		f = Q
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	f = bj
c:
	m.G0 = q + 16
	if f == 0 {
		goto f
	}
	aU = f
y:
	bk = *(*int32)(unsafe.Add(a, uint32(aU)+36))
	switch bk - 2 {
	case 0, 1:
		b = c
		goto a
	case 2:
		goto d
	default:
	}
f:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aV = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if base.B2i32(U != 60)&base.B2i32(U != 13) != 0 {
		b = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if U != 60 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if bm != 0 {
		goto l
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+1)))
	if bn == 47 {
		b = c
		goto a
	}
l:
	V = 0
	if s == V {
		g = V
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bo == 18 {
		g = V
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(s)+16))
	g = bp
m:
	if g == 0 {
		goto z
	}
	if g == 0 {
		goto A
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = base.B2i32(bs == 3)
B:
	if aX != 0 {
		b = c
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	W = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if W == 0 {
		goto d
	}
	if W == 0 {
		goto C
	}
	bu = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aY = base.B2i32(bu == 3)
D:
	if aY != 0 {
		b = c
		goto a
	}
d:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if aZ == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if bw == 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[aZ].(func(*base.Module, int32, int32, int32))(m, bx, l1, l2)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto n
	}
	return
j:
	b = c
	goto a
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	d = a8
	goto s
t:
	h = *(*int32)(unsafe.Add(a, uint32(ae)+40))
	i = *(*int32)(unsafe.Add(a, uint32(v)+8))
	j = 0
	a9 = m.G0
	k = a9 - 16
	m.G0 = k
	if h == j {
		e = j
		goto e
	}
	if i == 0 {
		e = j
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ba == 0 {
		e = j
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ag = base.I32_rotl(af, int32(15))
	ah = af ^ 15104
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ai != 0 {
		goto E
	}
	ao = ag
	ap = ah
F:
	l = ap * 9
	z = base.I32_rotl(ao+l, int32(7)) * 5
	if d == 0 {
		C = z
		D = l
		goto o
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aq == 0 {
		C = z
		D = l
		goto o
	}
	A = d + 1
	ar = aq
	as = z
	at = l
G:
	B = (at + ar&255) * 9
	au = base.I32_rotl(B+as, int32(7)) * 5
	av = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if av != 0 {
		A = A + 1
		ar = av
		as = au
		at = B
		goto G
	}
	C = au
	D = B
o:
	E = 0
	aw = D * 9
	ax = 5
	F = base.I32_rotl(C+aw, int32(7)) * ax
	G = F ^ aw + base.I32_rotl(F, int32(14))
	H = G ^ F + base.I32_rotl(G, int32(26))
	ay = H ^ G + base.I32_rotl(H, ax)
	bb = Fn12292(m, h, i, d, E, ay^H+base.I32_rotl(ay, int32(24)), k+12)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bc == E {
		e = E
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	e = bd
e:
	m.G0 = k + 16
	if e != 0 {
		aU = e
		goto y
	}
	goto u
E:
	x = i + 1
	aj = ai
	ak = ag
	al = ah
H:
	y = (al + aj&255) * 9
	am = base.I32_rotl(y+ak, int32(7)) * 5
	an = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if an != 0 {
		x = x + 1
		aj = an
		ak = am
		al = y
		goto H
	}
	ao = am
	ap = y
	goto F
v:
	I = o + 1
	aE = aD
	aF = aB
	aG = aC
I:
	J = (aG + aE&255) * 9
	aH = base.I32_rotl(J+aF, int32(7)) * 5
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aI != 0 {
		I = I + 1
		aE = aI
		aF = aH
		aG = J
		goto I
	}
	aJ = aH
	aK = J
	goto w
z:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bq = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if bq == 1 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(aW)+40))
	if br == 0 {
		goto d
	}
	b = c
	goto a
A:
	aX = 0
	goto B
C:
	aY = 0
	goto D
n:
	return
p:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[a0].(func(*base.Module, int32, int32, int32))(m, bA, l1, l2)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto n
	}
	goto h
	goto h
}
func Fn13192(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, l, G, H, f, I, J, K, g, L, N, c, O, n, P, Q int32
	var h, R, i, S, o, T, p, U, V, W, q, r, X, Y, Z, s int32
	var aa, ab, ac, t, u, v, w, x, y, j, z, A, ad, ae, af, ag int32
	var B, d, ah, C, ai, aj, ak, D, al, am, E, an, k, ao, ap, aq int32
	var ar, F, as, at, b int32
	e = 0
	if l0 == e {
		b = -1
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	f = H
i:
	if f == 0 {
		goto j
	}
	if f == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = K
l:
	if g == 0 {
		goto m
	}
	c = -1
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch O - 1 {
	case 0:
		q = e
		goto e
	case 1:
		goto n
	case 2:
		goto o
	default:
		b = c
	}
b:
	return b
h:
	f = 0
	goto i
j:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn12589(m, I)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		return -1
	}
a:
	return 0
k:
	g = 0
	goto l
m:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn12589(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	return -1
f:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao != 0 {
		goto p
	}
	F = k
q:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12592(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	b = F
	goto b
o:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ac == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t == 0 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = u
	w = -1
s:
	x = w + 1
	y = *(*int32)(unsafe.Add(a, uint32(v)))
	if y != u {
		v = y
		w = x
		goto s
	}
	j = x
t:
	if j <= 0 {
		goto u
	}
	if j == 1 {
		goto v
	}
	z = j - 1
	A = z
w:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	af = Fn12685(m, ad, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == -1 {
		goto x
	}
	B = A - 1
	if B != 0 {
		A = B
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	d = z
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = Fn12685(m, ah, 9214209)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if C < 0 {
		b = c
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	D = Fn12685(m, aj, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if D < 0 {
		b = c
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = Fn12685(m, am, 9156401)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if E < 0 {
		b = c
		goto b
	}
	k = C + d + D + E
	goto f
e:
	r = Fn13196(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if r < 0 {
		b = c
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Y != 0 {
		goto y
	}
z:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = Fn12685(m, Z, 9156196)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if s < 0 {
		b = c
		goto b
	}
	k = r + q + s
	goto f
n:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n == 0 {
		goto A
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	h = Q
B:
	if h == 0 {
		goto d
	}
	if h == 0 {
		goto C
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = R
D:
	if i == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if S != 2 {
		goto d
	}
	o = 1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = Fn12653(m, T, o, l0+28)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 0 <= p {
		q = p
		goto e
	}
d:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn12589(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	return -1
A:
	h = 0
	goto B
C:
	i = 0
	goto D
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	goto z
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	d = e
	goto c
r:
	j = -1
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	d = -1
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	d = e
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	d = -1
	goto c
p:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = Fn12685(m, ap, 9356698)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	F = aq + k
	goto q
}
func Fn13417(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, y, g, z, h, A, x, B int32
	var b, i, j, k, l, n, o, p, C, c, D, d, q, r, s, t int64
	var u, v, w, E, e, F int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return l1
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l1
	return l1
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = B
	if x == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l1
	return l1
e:
	g = f
	z = y
f:
	if z == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h == 0 {
		goto c
	}
	d = *(*int64)(unsafe.Add(a, uint32(h)))
	q = 56
	r = 65280
	s = 40
	t = 16711680
	u = 24
	v = 4278190080
	w = 8
	E = d<<(uint(q)%64) | d&r<<(uint(s)%64) | (d&t<<(uint(u)%64) | d&v<<(uint(w)%64)) | (int64(uint64(d)>>(uint(w)%64))&v | int64(uint64(d)>>(uint(u)%64))&t | (int64(uint64(d)>>(uint(s)%64))&r | int64(uint64(d)>>(uint(q)%64))))
	e = *(*int64)(unsafe.Add(a, uint32(l1)))
	F = e<<(uint(q)%64) | e&r<<(uint(s)%64) | (e&t<<(uint(u)%64) | e&v<<(uint(w)%64)) | (int64(uint64(e)>>(uint(w)%64))&v | int64(uint64(e)>>(uint(u)%64))&t | (int64(uint64(e)>>(uint(s)%64))&r | int64(uint64(e)>>(uint(q)%64))))
	A = base.B2i32(uint64(F) < uint64(E)) - base.B2i32(uint64(E) < uint64(F))
	if A <= 0 {
		g = h
		z = A
		goto f
	}
	x = g
	B = h
	goto a
b:
	b = *(*int64)(unsafe.Add(a, uint32(f)))
	i = 56
	j = 65280
	k = 40
	l = 16711680
	n = 24
	o = 4278190080
	p = 8
	C = b<<(uint(i)%64) | b&j<<(uint(k)%64) | (b&l<<(uint(n)%64) | b&o<<(uint(p)%64)) | (int64(uint64(b)>>(uint(p)%64))&o | int64(uint64(b)>>(uint(n)%64))&l | (int64(uint64(b)>>(uint(k)%64))&j | int64(uint64(b)>>(uint(i)%64))))
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	D = c<<(uint(i)%64) | c&j<<(uint(k)%64) | (c&l<<(uint(n)%64) | c&o<<(uint(p)%64)) | (int64(uint64(c)>>(uint(p)%64))&o | int64(uint64(c)>>(uint(n)%64))&l | (int64(uint64(c)>>(uint(k)%64))&j | int64(uint64(c)>>(uint(i)%64))))
	y = base.B2i32(uint64(D) < uint64(C)) - base.B2i32(uint64(C) < uint64(D))
	if y <= 0 {
		goto e
	}
	x = 0
	B = f
	goto a
g:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return l1
}
func Fn13658(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, e, s, t, u, v, w, x, y, z, f, A, B, n, o int32
	var p, q, g, h, C, D, E, F, i, G, d, H, I, J, j, K int32
	var L, N, O, P, k, Q, R, S, l, T, b int32
	r = m.G0
	c = r - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(e-769) < 4 {
		goto c
	}
	switch e - 65277 {
	case 0, 2:
		goto c
	case 1:
		goto d
	default:
	}
	if e != 256 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+584)) = 32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+2132))
	if s != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if base.B2i32(u == 1) == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	w = *(*int32)(unsafe.Add(a, uint32(v)+604))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if base.B2i32(x == 1) == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+1912))
	if n == 0 {
		goto h
	}
	q = n
i:
	g = l1 + 588
	h = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	if h != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	C = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, c+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto l
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d != 0 {
		goto m
	}
n:
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8978366, 419, 8893672)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	Fn13998(m, l0, 80, 303, j, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = j
b:
	m.G0 = c + 16
	return b
d:
	Fn15026(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15027(m, 8978366, 364, 8893672)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = 0
	Fn13998(m, l0, 80, 259, l, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	b = l
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+584)) = 0
	b = 1
	goto b
f:
	b = 0
	goto b
g:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8978366, 394, 8893672)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
	Fn13998(m, l0, 80, 277, f, f)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		b = f
		goto b
	}
a:
	return 0
h:
	o = *(*int32)(unsafe.Add(a, uint32(B)+280))
	if o != 0 {
		goto o
	}
	p = 9133
p:
	q = p
	goto i
o:
	p = o
	goto p
j:
	base.MemoryFill(m, g, int32(0), h)
	goto k
l:
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8978366, 409, 8893672)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = 0
	Fn13998(m, l0, 80, 301, i, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	b = i
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+584)) = d
	L = Fn13536(m, l0, g, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto r
	}
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15027(m, 8978366, 426, 8893672)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = 0
	Fn13998(m, l0, 80, 302, k, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	b = k
	goto b
m:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	if uint32(d) <= uint32(H) {
		goto q
	}
	goto n
r:
	b = 1
	goto b
}
func Fn13822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, z, b, o, p, q, A, B, g, d, e, C, D, E, F, G int32
	var H, I, J, K, L, N, O, P, Q, R, S, T, r, h, s, U int32
	var V, i, W, X, Y, Z, aa, j, ab, k, t, u, v, l, ac, ad int32
	var ae, af, n, w, ag, ah, x, ai, aj, ak, al, am, an, y, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, c int32
	f = 0
	z = m.G0
	b = z - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = b + 12
	if p == f {
		g = f
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if q == 0 {
		g = f
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	B = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(p))) = A - B
	g = 1
f:
	if g == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(e-l1+80) < uint32(d) {
		goto c
	}
	if uint32(d) < uint32(e) {
		goto c
	}
	if uint32(d) <= uint32(e) {
		goto g
	}
	C = Fn15934(m, l3, d-e, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto g
	}
c:
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8980751, 1656, 8472346)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 786691)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = 0
b:
	m.G0 = b + 16
	return c
g:
	if l1 == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+2584))
	if H == 0 {
		goto d
	}
	I = Fn15934(m, l3, l1, b+4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto j
	}
k:
	Fn15026(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15027(m, 8980751, 1664, 8472346)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 786691)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		c = 0
		goto b
	}
a:
	return 0
d:
	r = b + 8
	h = 0
	if r == h {
		i = h
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if s == 0 {
		i = h
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	V = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(r))) = U - V
	i = 1
h:
	if i != 0 {
		goto l
	}
m:
	Fn15026(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn15027(m, 8980751, 1673, 8472346)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 786691)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = 0
	goto b
n:
	T = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = T + l1
	goto d
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	O = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l4, K, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto n
	}
	goto k
o:
	if o != 0 {
		goto p
	}
	j = 5
q:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+2668))
	if ab == 0 {
		goto e
	}
	k = 0
	t = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if t == k {
		goto r
	}
	l = t
s:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if ac&1 != 0 {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	n = l + af
i:
	w = n
u:
	ag = *(*int32)(unsafe.Add(a, uint32(l4)))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o != 0 {
		goto v
	}
	x = -5
w:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+2660))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+2668))
	m.T0[aj].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 1, ag, 256, w-ah+x, j, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if al != 772 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+2476))
	if am == 0 {
		goto e
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(an)
	y = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l4)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+2660))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+2668))
	m.T0[aq].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, y, ao, 257, b+3, y, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
e:
	as = Fn15947(m, l3)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = ax + j
	c = 1
	goto b
l:
	W = Fn15939(m, l3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto o
	}
	goto m
p:
	j = 13
	goto q
r:
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	if u == 0 {
		n = k
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if v == 0 {
		n = k
		goto i
	}
	l = v
	goto s
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	w = l + ad - ae
	goto u
v:
	x = -13
	goto w
x:
	Fn15026(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn15027(m, 8980751, 1693, 8472346)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 786691)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	c = 0
	goto b
}
func Fn14032(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, O, c, P, Q, R, j, k, S, g, u, v, T, U, w, l int32
	var x, V, d, W, X, Y, y, z, e, A, B, C, D, n, Z, aa int32
	var o, ab, E, b, ac, ad, p, F, ae, af, ag, G, f, ah, ai, aj int32
	var H, ak, I, al, J, am, an, ao, ap, aq, K, ar, as, at, q, au int32
	var av, aw, L, r, s, t, ax, h, N int32
	var ay, az, aA, aB int64
	_, _ = ao, av
	i = 0
	O = m.G0
	c = O - 16
	m.G0 = c
	P = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+276))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	j = c + 12
	if j == i {
		g = i
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		g = i
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	g = k
b:
	if g != 0 {
		goto d
	}
e:
	N = 1
f:
	m.G0 = c + 16
	return N
d:
	u = g
g:
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(v)+8)))
	U = *(*int32)(unsafe.Add(a, uint32(v)+20))
	w = (T<<1 - U) & 65535
	l = 8
	x = c + l
	V = m.G0
	d = V - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(w)
	W = int32(uint32(w) >> (uint(l) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+276))
	y = d + l
	z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if z == 0 {
		goto h
	}
	e = z
i:
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if B == A {
		C = A
		goto j
	}
	ay = *(*int64)(unsafe.Add(a, uint32(e)))
	az = *(*int64)(unsafe.Add(a, uint32(y)))
	if ay != az {
		e = B
		goto i
	}
	C = e
j:
	aA = *(*int64)(unsafe.Add(a, uint32(e)))
	aB = *(*int64)(unsafe.Add(a, uint32(y)))
	if aA == aB {
		goto k
	}
	D = C
l:
	n = D
m:
	if n == 0 {
		goto n
	}
	E = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = E
	b = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ad != 0 {
		goto o
	}
	p = 12
p:
	F = ac + p
	if F != 0 {
		goto q
	}
r:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = G
	f = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(f)+288)) = uint8(ah)
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	*(*uint16)(unsafe.Add(a, uint32(f)+296)) = uint16(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+304)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+300)) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+292)) = H
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+2724))
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+2724)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+372)) = 1
	al = *(*int32)(unsafe.Add(a, uint32(l0)+2732))
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+2732)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = p + H
	am = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	an = *(*int32)(unsafe.Add(a, uint32(I)+44))
	ao = m.T0[an].(func(*base.Module, int32, int32) int32)(m, J, am)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aq != 0 {
		goto s
	}
	K = 22
t:
	ar = Fn14028(m, l0, K)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2732)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+2724)) = ak
	at = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(at)+372)) = q
	au = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	av = Fn14304(m, au, 11, q, q)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	L = ar
u:
	m.G0 = d + 16
	if L <= 0 {
		N = -1
		goto f
	}
	r = c + 12
	s = 0
	if r == s {
		h = s
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	if t == 0 {
		h = s
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	h = t
c:
	if h != 0 {
		u = h
		goto g
	}
	goto e
h:
	n = 0
	goto m
k:
	D = e
	goto l
n:
	Fn15026(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn15027(m, 8978793, 1205, 8848335)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	o = 0
	Fn13998(m, l0, 80, 786691, o, o)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		*(*int32)(unsafe.Add(a, uint32(x))) = 0
		L = o
		goto u
	}
a:
	return 0
o:
	p = E
	goto p
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryCopy(m, af, ag, F)
	goto r
s:
	K = 20
	goto t
}
func Fn14065(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, d, b, A, B, C, o, D, p, q, i, E, F, e, r, j int32
	var f, s, G, H, g, I, J, k, K, t, h, L, N, O, l, P int32
	var u, Q, R, S, v, T, U, V, W, X, w, Y, x, Z, aa, ab int32
	var ac, n, ad, c, ae, af, y int32
	z = m.G0
	d = z - 16
	m.G0 = d
	b = Fn16514(m, 9381)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
e:
	if b == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(p) < 2 {
		goto c
	}
	q = p - 2
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	e = E<<8 | F
	if uint32(q) < uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q - e
	r = i + 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + e
	if e != 0 {
		goto g
	}
h:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+656))
	Fn16527(m, Z, 9043)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+656)) = b
	y = 1
i:
	m.G0 = d + 16
	return y
b:
	Fn16527(m, b, 9043)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn17054(m, c)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		y = 0
		goto i
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9382
	goto e
f:
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8988631, 2690, 8546922)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = 0
	Fn13998(m, l0, 80, 524303, o, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = 0
	goto b
c:
	Fn15026(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15027(m, 8988631, 2695, 8546922)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	n = 0
	Fn13998(m, l0, 50, 159, n, n)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = n
	goto b
g:
	j = e
	f = r
j:
	if j != 1 {
		goto k
	}
l:
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8988631, 2705, 8546922)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = 0
	Fn13998(m, l0, 50, 159, k, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = k
	goto b
m:
	t = f + 2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	h = Fn17052(m, d+12, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if h == 0 {
		goto n
	}
	u = g + t
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u != Q {
		goto o
	}
	U = Fn16524(m, b, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto p
	}
	x = s - g
	if x != 0 {
		j = x
		f = u
		goto j
	}
	goto h
k:
	s = j - 2
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	g = G | H<<8
	if uint32(g) <= uint32(s) {
		goto m
	}
	goto l
n:
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8988631, 2711, 8546922)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = 0
	Fn13998(m, l0, 50, 524301, l, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = l
	goto b
o:
	Fn15026(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15027(m, 8988631, 2715, 8546922)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = 0
	Fn13998(m, l0, 50, 131, v, v)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = h
	goto b
p:
	Fn15026(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15027(m, 8988631, 2720, 8546922)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	w = 0
	Fn13998(m, l0, 80, 524303, w, w)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = h
	goto b
}
func Fn14307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, H, s, t, u, v, I, g, w, h, J, K, L, N, i, O int32
	var P, Q, d, R, S, j, T, U, x, b, k, y, z, V, W, e int32
	var X, A, B, C, f, Y, D, E, l, n, o, p, q, Z, aa, F int32
	var ab, c, r, ac int32
	var ad, ae int64
	G = m.G0
	m.G0 = G - 32
	H = m.G0
	if H < 0 {
		goto g
	}
	if l0 == 0 {
		goto h
	}
	s = -2
	t = 121
	u = 280
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v == 0 {
		o = s
		p = t
		q = u
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if I == 0 {
		o = s
		p = t
		q = u
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w == 0 {
		goto i
	}
	if g == 0 {
		goto j
	}
k:
	h = 0
	J = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 2, l1, l2, h, h, 1, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = J
l:
	if i <= 0 {
		c = i
		goto b
	}
m:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if O == 0 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+16))
	d = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if 0 < d {
		goto o
	}
	if l2 == 0 {
		b = d
		goto c
	}
	if d != 0 {
		b = d
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if S&128 != 0 {
		b = 0
		goto c
	}
	j = 0
	T = Fn14304(m, l0, 2, j, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto p
	}
	x = -1
q:
	b = x
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if y == 0 {
		goto r
	}
	if k == 0 {
		goto s
	}
t:
	z = 0
	V = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 130, l1, l2, z, z, b, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = V
u:
	if e <= 0 {
		c = e
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)))
	D = X
	E = e
v:
	if uint32(D) <= uint32(l2) {
		c = E
		goto b
	}
	l = 310
	n = 786691
e:
	o = -1
	p = n
	q = l
d:
	Fn15026(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn15027(m, 8988591, q, 8643103)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	F = 0
	Fn15028(m, 32, p, F, F)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = o
b:
	r = c
f:
	ac = m.G0
	m.G0 = ac + 32
	return r
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	l = 276
	n = 786690
	goto e
j:
	if l2 < 0 {
		goto w
	}
	L = m.T0[w].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, 2, l1, l2, 0, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = L
	goto l
i:
	if g != 0 {
		goto k
	}
	goto m
a:
	return 0
w:
	r = -1
	goto f
n:
	l = 288
	n = 120
	goto e
o:
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(l3))))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = ad + ae
	b = d
	goto c
p:
	x = j
	goto q
s:
	A = -1
	if l2 < 0 {
		c = A
		goto b
	}
	if 0 < b {
		goto x
	}
	C = b
y:
	f = m.T0[y].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, 130, l1, l2, 0, C)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if f <= 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	D = f
	E = 1
	goto v
r:
	if k != 0 {
		goto t
	}
	e = b
	goto u
x:
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	if B < 0 {
		c = A
		goto b
	}
	C = B
	goto y
z:
	r = f
	goto f
}
func Fn14313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, C, c, D, E, p, F, q, G, H, I, r, J, K, L, s int32
	var N, g, t, h, O, P, Q, R, i, S, T, U, u, V, W, X int32
	var e, Y, d, j, k, v, w, Z, aa, ab, l, n, x, y, z, A int32
	var f, ac, B, b int32
	o = 0
	C = m.G0
	c = C - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	if l0 == o {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q != 0 {
		goto d
	}
e:
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8988591, 571, 8508599)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 32, 121, r, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	b = -2
b:
	m.G0 = c + 16
	return b
c:
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8988591, 567, 8508599)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 32, 786690, p, p)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		b = -1
		goto b
	}
a:
	return 0
f:
	if l2 < 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t == 0 {
		goto h
	}
	if g == 0 {
		goto i
	}
j:
	h = 0
	O = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 5, l1, l2, h, h, 1, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = O
k:
	if i <= 0 {
		b = i
		goto b
	}
l:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if S == 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+28))
	e = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if e <= 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	d = 1
	j = e
o:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v == 0 {
		goto p
	}
	if k == 0 {
		goto q
	}
r:
	w = 0
	Z = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 133, l1, l2, w, w, d, c+12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = Z
	n = ab
s:
	if uint32(l2) < uint32(n) {
		goto t
	}
	x = n
u:
	if 0 < l {
		goto v
	}
	y = l
w:
	b = y
	goto b
d:
	G = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if G != 0 {
		goto f
	}
	goto e
g:
	Fn15026(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15027(m, 8988591, 576, 8508599)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = 0
	Fn15028(m, 32, 125, s, s)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	b = -1
	goto b
i:
	Q = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, 5, l1, l2, 0, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	i = Q
	goto k
h:
	if g != 0 {
		goto j
	}
	goto l
m:
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8988591, 587, 8508599)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 32, 120, u, u)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	b = -1
	goto b
n:
	d = e
	j = 0
	goto o
q:
	z = 0
	if z < d {
		goto x
	}
	A = d
y:
	f = m.T0[v].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, 133, l1, l2, z, A)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if f <= 0 {
		b = f
		goto b
	}
	if uint32(l2) < uint32(f) {
		goto z
	}
	B = f
A:
	b = B
	goto b
p:
	if k != 0 {
		goto r
	}
	l = d
	n = j
	goto s
t:
	x = -1
	goto u
v:
	y = x
	goto w
x:
	A = j
	goto y
z:
	B = -1
	goto A
}
func Fn14447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, ch, T, U, ci, V, d, W, n, cj, ck, X, aK, Y, Z, aL int32
	var aM, f, g, h, aN, o, aa, ab, ac, aO, aP, aQ, v, ad, ae, af int32
	var ag, p, aR, w, ah, aS, aT, q, x, y, z, A, ai, aj, aU, B int32
	var C, aV, aW, ak, al, am, aX, aY, cl, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, an, a7, ao, a8, i, j, ap, a9, cm, ba, bb, bc, bd, cn, be int32
	var aq, co, bf, ar, cp, bg, as, bh, bi, bj, at, D, cq, au, cr, b int32
	var bk, bl, E, F, cs, ct, k, l, c, av, bm, aw, bn, r, s, bo int32
	var bp, ax, bq, br, ay, bs, bt, bu, bv, bw, G, cu, bx, az, by, aA int32
	var bz, aB, bA, bB, bC, bD, bE, H, bF, cv, I, bG, bH, aC, aD, J int32
	var bI, bJ, cw, K, bK, bL, cx, L, bM, bN, bO, bP, t, bQ, cy, N int32
	var bR, aE, aF, O, bS, bT, cz, P, bU, bV, cA, Q, bW, bX, bY, e int32
	var aG, cB, cC, cD, cE, cF, cG, bZ, b0, b1 int32
	var b2, b3, cH, cI, b4, cJ, cK, R, b5, cL, cM, b6, cN, cO, b7, aH int64
	var b8, b9, cP, cQ, ca, aI, cb, cR, cS, cc, cT, cU, S, cd, cV, cW int64
	var ce, cX, cY, cf, cg, aJ int64
	_ = ci
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if u == ch {
		goto f
	}
	au = 0
	cr = m.G0
	b = cr - 16
	if l2 != 0 {
		goto g
	}
	bk = au
h:
	if bk == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if cs&4 == 0 {
		goto j
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if k < l {
		goto l
	}
	c = l
m:
	if c <= 0 {
		H = au
		goto n
	}
	av = F
	bm = au
	aw = E
	bn = c
o:
	r = *(*int32)(unsafe.Add(a, uint32(av)))
	s = *(*int32)(unsafe.Add(a, uint32(aw)))
	bo = r ^ s
	bp = 31
	ax = (r - s ^ s | bo ^ r) >> (uint(bp) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	bq = -1
	br = ax ^ bq
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = br
	ay = (s ^ (r ^ (s - r) | bo)) >> (uint(bp) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	bs = ay ^ bq
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bs
	bt = 1
	bu = bs&(ax|bm&br) | ay&bt
	bv = 4
	bw = bn - bt
	if bw != 0 {
		av = av + bv
		bm = bu
		aw = aw + bv
		bn = bw
		goto o
	}
	H = bu
n:
	if k <= l {
		t = H
		goto c
	}
	bF = k - c
	if bF&1 != 0 {
		goto p
	}
	aC = H
	aD = c
q:
	if bF == 1 {
		t = aC
		goto c
	}
	J = F + aD<<2
	bI = k - aD
	bJ = aC
r:
	cw = *(*int32)(unsafe.Add(a, uint32(J)))
	if cw != 0 {
		goto s
	}
	K = -1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	bK = -1
	bL = K ^ bK
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bL
	cx = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if cx != 0 {
		goto u
	}
	L = bK
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	bM = L ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bM
	bN = 1
	bO = bM&bN | L&(bL&bN|bJ&K)
	bP = bI - 2
	if bP != 0 {
		J = J + 8
		bI = bP
		bJ = bO
		goto r
	}
	t = bO
c:
	if l <= k {
		e = t
		goto a
	}
	bQ = l - c
	if bQ&1 != 0 {
		goto w
	}
	aE = t
	aF = c
x:
	if bQ == 1 {
		e = aE
		goto a
	}
	O = E + aF<<2
	bS = l - aF
	bT = aE
y:
	cz = *(*int32)(unsafe.Add(a, uint32(O)))
	if cz != 0 {
		goto z
	}
	P = -1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	bU = -1
	bV = P ^ bU
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bV
	cA = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if cA != 0 {
		goto B
	}
	Q = bU
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	bW = Q ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bW
	bX = bW | Q&(bV|bT&P)
	bY = bS - 2
	if bY != 0 {
		O = O + 8
		bS = bY
		bT = bX
		goto y
	}
	e = bX
a:
	aG = e
D:
	if 0 < aG {
		goto E
	}
	if aG < 0 {
		goto F
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bZ
	b0 = 1
	b1 = 0
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b1
	return b0
f:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ci = base.B2i32(T < U)
	if T < U {
		goto H
	}
	V = l2
I:
	d = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if T < U {
		goto J
	}
	W = l1
K:
	n = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cj = Fn14412(m, l0, n+1)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	if cj == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	if n == 0 {
		b0 = 1
		b1 = u
		goto G
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = d << 2
	Y = X + aK
	Z = *(*int32)(unsafe.Add(a, uint32(W)))
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	b2 = 0
	aM = 0
	if d <= aM {
		goto M
	}
	if 4 <= uint32(d) {
		goto N
	}
	ad = X
	ae = Z
	af = aL
	ag = d
	b8 = b2
O:
	b9 = b8
	p = aM
	aR = ag
P:
	cP = int64(*(*uint32)(unsafe.Add(a, uint32(af+p))))
	cQ = int64(*(*uint32)(unsafe.Add(a, uint32(ae+p))))
	ca = cP + (b9 + cQ)
	*(*uint32)(unsafe.Add(a, uint32(ad+p))) = uint32(ca)
	aI = int64(uint64(ca) >> 32)
	w = p + 4
	ah = aR - 1
	if ah != 0 {
		b9 = aI
		p = w
		aR = ah
		goto P
	}
	if uint32(ag) < 4 {
		aJ = aI
		goto d
	}
	aS = 0
	aT = aS
	cb = aI
	q = aS
Q:
	x = q + (ad + w)
	y = q + (af + w)
	cR = int64(*(*uint32)(unsafe.Add(a, uint32(y))))
	z = q + (ae + w)
	cS = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	cc = cR + (cb + cS)
	*(*uint32)(unsafe.Add(a, uint32(x))) = uint32(cc)
	A = 4
	cT = int64(*(*uint32)(unsafe.Add(a, uint32(y+A))))
	cU = int64(*(*uint32)(unsafe.Add(a, uint32(z+A))))
	S = 32
	cd = cT + (cU + int64(uint64(cc)>>(uint(S)%64)))
	*(*uint32)(unsafe.Add(a, uint32(x+A))) = uint32(cd)
	ai = 8
	cV = int64(*(*uint32)(unsafe.Add(a, uint32(y+ai))))
	cW = int64(*(*uint32)(unsafe.Add(a, uint32(z+ai))))
	ce = cV + (cW + int64(uint64(cd)>>(uint(S)%64)))
	*(*uint32)(unsafe.Add(a, uint32(x+ai))) = uint32(ce)
	aj = 12
	cX = int64(*(*uint32)(unsafe.Add(a, uint32(y+aj))))
	cY = int64(*(*uint32)(unsafe.Add(a, uint32(z+aj))))
	cf = cX + (cY + int64(uint64(ce)>>(uint(S)%64)))
	*(*uint32)(unsafe.Add(a, uint32(x+aj))) = uint32(cf)
	cg = int64(uint64(cf) >> (uint(S) % 64))
	aU = aT + A
	if ah != aU {
		aT = aU
		cb = cg
		q = q + 16
		goto Q
	}
	aJ = cg
d:
	B = base.I32_wrap_i64(aJ)
R:
	C = n - d
	if C == 0 {
		at = Y
		D = B
		goto e
	}
	aV = Z + aK
	aW = C & 3
	if aW != 0 {
		goto S
	}
	an = Y
	a7 = aV
	ao = B
	a8 = C
T:
	if 4294967292 < uint32(d-n) {
		at = an
		D = ao
		goto e
	}
	i = an
	j = a7
	ap = ao
	a9 = a8
U:
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	ba = cm + ap
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	bb = 4
	bc = 0
	bd = base.B2i32(ba == bc) & ap
	cn = *(*int32)(unsafe.Add(a, uint32(j+bb)))
	be = bd + cn
	*(*int32)(unsafe.Add(a, uint32(i+bb))) = be
	if be != 0 {
		goto V
	}
	aq = bd
W:
	co = *(*int32)(unsafe.Add(a, uint32(j+8)))
	bf = aq + co
	*(*int32)(unsafe.Add(a, uint32(i+8))) = bf
	if bf != 0 {
		goto X
	}
	ar = aq
Y:
	cp = *(*int32)(unsafe.Add(a, uint32(j+12)))
	bg = ar + cp
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bg
	if bg != 0 {
		goto Z
	}
	as = ar
aa:
	bh = 16
	bi = i + bh
	bj = a9 - 4
	if bj != 0 {
		i = bi
		j = j + bh
		ap = as
		a9 = bj
		goto U
	}
	at = bi
	D = as
e:
	*(*int32)(unsafe.Add(a, uint32(at))) = D
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cq + D
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	return 1
H:
	V = l1
	goto I
J:
	W = l2
	goto K
b:
	return 0
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	return 0
M:
	B = 0
	goto R
N:
	f = X
	g = Z
	h = aL
	aN = d
	b3 = b2
ab:
	cH = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	b4 = cH + (b3 + cI)
	*(*uint32)(unsafe.Add(a, uint32(f))) = uint32(b4)
	o = 4
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(h+o))))
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(g+o))))
	R = 32
	b5 = cJ + cK + int64(uint64(b4)>>(uint(R)%64))
	*(*uint32)(unsafe.Add(a, uint32(f+o))) = uint32(b5)
	aa = 8
	cL = int64(*(*uint32)(unsafe.Add(a, uint32(h+aa))))
	cM = int64(*(*uint32)(unsafe.Add(a, uint32(g+aa))))
	b6 = cL + cM + int64(uint64(b5)>>(uint(R)%64))
	*(*uint32)(unsafe.Add(a, uint32(f+aa))) = uint32(b6)
	ab = 12
	cN = int64(*(*uint32)(unsafe.Add(a, uint32(h+ab))))
	cO = int64(*(*uint32)(unsafe.Add(a, uint32(g+ab))))
	b7 = cN + cO + int64(uint64(b6)>>(uint(R)%64))
	*(*uint32)(unsafe.Add(a, uint32(f+ab))) = uint32(b7)
	aH = int64(uint64(b7) >> (uint(R) % 64))
	ac = 16
	aO = f + ac
	aP = h + ac
	aQ = g + ac
	v = aN - o
	if uint32(o) <= uint32(v) {
		f = aO
		g = aQ
		h = aP
		aN = v
		b3 = aH
		goto ab
	}
	if v == 0 {
		aJ = aH
		goto d
	}
	ad = aO
	ae = aQ
	af = aP
	ag = v
	b8 = aH
	goto O
S:
	ak = Y
	al = aV
	am = B
	aX = aW
	aY = C
ac:
	cl = *(*int32)(unsafe.Add(a, uint32(al)))
	aZ = cl + am
	*(*int32)(unsafe.Add(a, uint32(ak))) = aZ
	a0 = 4
	a1 = ak + a0
	a2 = al + a0
	a3 = 1
	a4 = aY - a3
	a5 = base.B2i32(aZ == 0) & am
	a6 = aX - a3
	if a6 != 0 {
		ak = a1
		al = a2
		am = a5
		aX = a6
		aY = a4
		goto ac
	}
	an = a1
	a7 = a2
	ao = a5
	a8 = a4
	goto T
V:
	aq = bc
	goto W
X:
	ar = 0
	goto Y
Z:
	as = 0
	goto aa
g:
	bk = l1
	goto h
i:
	bl = 0
	aG = base.B2i32(l2 == bl) - base.B2i32(l1 == bl)
	goto D
ad:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bx = G - cu
	if bx != 0 {
		e = bx
		goto a
	}
	az = 0
	if G <= az {
		e = az
		goto a
	}
	by = G<<2 - 4
	aA = by + E
	bz = G + 1
	aB = F + by
ae:
	bA = *(*int32)(unsafe.Add(a, uint32(aB)))
	bB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bA == bB {
		goto af
	}
	if uint32(bB) < uint32(bA) {
		goto ag
	}
	bE = -1
ah:
	e = bE
	goto a
j:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if ct&4 == 0 {
		goto ad
	}
	goto k
l:
	c = k
	goto m
af:
	bC = 4
	bD = bz - 1
	if 2 <= bD {
		aA = aA - bC
		bz = bD
		aB = aB - bC
		goto ae
	}
	e = az
	goto a
ag:
	bE = 1
	goto ah
p:
	cv = *(*int32)(unsafe.Add(a, uint32(F+c<<2)))
	if cv != 0 {
		goto ai
	}
	I = -1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	bG = I ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG
	bH = 1
	aC = bG&bH | I&H
	aD = c + bH
	goto q
ai:
	I = 0
	goto aj
s:
	K = 0
	goto t
u:
	L = 0
	goto v
w:
	cy = *(*int32)(unsafe.Add(a, uint32(E+c<<2)))
	if cy != 0 {
		goto ak
	}
	N = -1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	bR = N ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bR
	aE = bR | N&t
	aF = c + 1
	goto x
ak:
	N = 0
	goto al
z:
	P = 0
	goto A
B:
	Q = 0
	goto C
E:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cC = Fn14448(m, l0, l1, l2)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cB
	return cC
F:
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cF = Fn14448(m, l0, l2, l1)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cE
	return cF
}
func Fn14450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, ch, T, U, ci, V, d, W, n, cj, ck, X, aK, Y, Z, aL int32
	var aM, f, g, h, aN, o, aa, ab, ac, aO, aP, aQ, v, ad, ae, af int32
	var ag, p, aR, w, ah, aS, aT, q, x, y, z, A, ai, aj, aU, B int32
	var C, aV, aW, ak, al, am, aX, aY, cl, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, an, a7, ao, a8, i, j, ap, a9, cm, ba, bb, bc, bd, cn, be int32
	var aq, co, bf, ar, cp, bg, as, bh, bi, bj, at, D, cq, au, cr, b int32
	var bk, bl, E, F, cs, ct, k, l, c, av, bm, aw, bn, r, s, bo int32
	var bp, ax, bq, br, ay, bs, bt, bu, bv, bw, G, cu, bx, az, by, aA int32
	var bz, aB, bA, bB, bC, bD, bE, H, bF, cv, I, bG, bH, aC, aD, J int32
	var bI, bJ, cw, K, bK, bL, cx, L, bM, bN, bO, bP, t, bQ, cy, N int32
	var bR, aE, aF, O, bS, bT, cz, P, bU, bV, cA, Q, bW, bX, bY, e int32
	var aG, cB, cC, cD, cE, cF, cG, bZ, b0, b1 int32
	var b2, b3, cH, cI, b4, cJ, cK, R, b5, cL, cM, b6, cN, cO, b7, aH int64
	var b8, b9, cP, cQ, ca, aI, cb, cR, cS, cc, cT, cU, S, cd, cV, cW int64
	var ce, cX, cY, cf, cg, aJ int64
	_ = ci
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if u != ch {
		goto f
	}
	au = 0
	cr = m.G0
	b = cr - 16
	if l2 != 0 {
		goto g
	}
	bk = au
h:
	if bk == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if cs&4 == 0 {
		goto j
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if k < l {
		goto l
	}
	c = l
m:
	if c <= 0 {
		H = au
		goto n
	}
	av = F
	bm = au
	aw = E
	bn = c
o:
	r = *(*int32)(unsafe.Add(a, uint32(av)))
	s = *(*int32)(unsafe.Add(a, uint32(aw)))
	bo = r ^ s
	bp = 31
	ax = (r - s ^ s | bo ^ r) >> (uint(bp) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	bq = -1
	br = ax ^ bq
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = br
	ay = (s ^ (r ^ (s - r) | bo)) >> (uint(bp) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	bs = ay ^ bq
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bs
	bt = 1
	bu = bs&(ax|bm&br) | ay&bt
	bv = 4
	bw = bn - bt
	if bw != 0 {
		av = av + bv
		bm = bu
		aw = aw + bv
		bn = bw
		goto o
	}
	H = bu
n:
	if k <= l {
		t = H
		goto c
	}
	bF = k - c
	if bF&1 != 0 {
		goto p
	}
	aC = H
	aD = c
q:
	if bF == 1 {
		t = aC
		goto c
	}
	J = F + aD<<2
	bI = k - aD
	bJ = aC
r:
	cw = *(*int32)(unsafe.Add(a, uint32(J)))
	if cw != 0 {
		goto s
	}
	K = -1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	bK = -1
	bL = K ^ bK
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bL
	cx = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if cx != 0 {
		goto u
	}
	L = bK
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	bM = L ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bM
	bN = 1
	bO = bM&bN | L&(bL&bN|bJ&K)
	bP = bI - 2
	if bP != 0 {
		J = J + 8
		bI = bP
		bJ = bO
		goto r
	}
	t = bO
c:
	if l <= k {
		e = t
		goto a
	}
	bQ = l - c
	if bQ&1 != 0 {
		goto w
	}
	aE = t
	aF = c
x:
	if bQ == 1 {
		e = aE
		goto a
	}
	O = E + aF<<2
	bS = l - aF
	bT = aE
y:
	cz = *(*int32)(unsafe.Add(a, uint32(O)))
	if cz != 0 {
		goto z
	}
	P = -1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	bU = -1
	bV = P ^ bU
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bV
	cA = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if cA != 0 {
		goto B
	}
	Q = bU
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	bW = Q ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bW
	bX = bW | Q&(bV|bT&P)
	bY = bS - 2
	if bY != 0 {
		O = O + 8
		bS = bY
		bT = bX
		goto y
	}
	e = bX
a:
	aG = e
D:
	if 0 < aG {
		goto E
	}
	if aG < 0 {
		goto F
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bZ
	b0 = 1
	b1 = 0
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b1
	return b0
f:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ci = base.B2i32(T < U)
	if T < U {
		goto H
	}
	V = l2
I:
	d = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if T < U {
		goto J
	}
	W = l1
K:
	n = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cj = Fn14412(m, l0, n+1)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	if cj == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	if n == 0 {
		b0 = 1
		b1 = u
		goto G
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = d << 2
	Y = X + aK
	Z = *(*int32)(unsafe.Add(a, uint32(W)))
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	b2 = 0
	aM = 0
	if d <= aM {
		goto M
	}
	if 4 <= uint32(d) {
		goto N
	}
	ad = X
	ae = Z
	af = aL
	ag = d
	b8 = b2
O:
	b9 = b8
	p = aM
	aR = ag
P:
	cP = int64(*(*uint32)(unsafe.Add(a, uint32(af+p))))
	cQ = int64(*(*uint32)(unsafe.Add(a, uint32(ae+p))))
	ca = cP + (b9 + cQ)
	*(*uint32)(unsafe.Add(a, uint32(ad+p))) = uint32(ca)
	aI = int64(uint64(ca) >> 32)
	w = p + 4
	ah = aR - 1
	if ah != 0 {
		b9 = aI
		p = w
		aR = ah
		goto P
	}
	if uint32(ag) < 4 {
		aJ = aI
		goto d
	}
	aS = 0
	aT = aS
	cb = aI
	q = aS
Q:
	x = q + (ad + w)
	y = q + (af + w)
	cR = int64(*(*uint32)(unsafe.Add(a, uint32(y))))
	z = q + (ae + w)
	cS = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	cc = cR + (cb + cS)
	*(*uint32)(unsafe.Add(a, uint32(x))) = uint32(cc)
	A = 4
	cT = int64(*(*uint32)(unsafe.Add(a, uint32(y+A))))
	cU = int64(*(*uint32)(unsafe.Add(a, uint32(z+A))))
	S = 32
	cd = cT + (cU + int64(uint64(cc)>>(uint(S)%64)))
	*(*uint32)(unsafe.Add(a, uint32(x+A))) = uint32(cd)
	ai = 8
	cV = int64(*(*uint32)(unsafe.Add(a, uint32(y+ai))))
	cW = int64(*(*uint32)(unsafe.Add(a, uint32(z+ai))))
	ce = cV + (cW + int64(uint64(cd)>>(uint(S)%64)))
	*(*uint32)(unsafe.Add(a, uint32(x+ai))) = uint32(ce)
	aj = 12
	cX = int64(*(*uint32)(unsafe.Add(a, uint32(y+aj))))
	cY = int64(*(*uint32)(unsafe.Add(a, uint32(z+aj))))
	cf = cX + (cY + int64(uint64(ce)>>(uint(S)%64)))
	*(*uint32)(unsafe.Add(a, uint32(x+aj))) = uint32(cf)
	cg = int64(uint64(cf) >> (uint(S) % 64))
	aU = aT + A
	if ah != aU {
		aT = aU
		cb = cg
		q = q + 16
		goto Q
	}
	aJ = cg
d:
	B = base.I32_wrap_i64(aJ)
R:
	C = n - d
	if C == 0 {
		at = Y
		D = B
		goto e
	}
	aV = Z + aK
	aW = C & 3
	if aW != 0 {
		goto S
	}
	an = Y
	a7 = aV
	ao = B
	a8 = C
T:
	if 4294967292 < uint32(d-n) {
		at = an
		D = ao
		goto e
	}
	i = an
	j = a7
	ap = ao
	a9 = a8
U:
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	ba = cm + ap
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	bb = 4
	bc = 0
	bd = base.B2i32(ba == bc) & ap
	cn = *(*int32)(unsafe.Add(a, uint32(j+bb)))
	be = bd + cn
	*(*int32)(unsafe.Add(a, uint32(i+bb))) = be
	if be != 0 {
		goto V
	}
	aq = bd
W:
	co = *(*int32)(unsafe.Add(a, uint32(j+8)))
	bf = aq + co
	*(*int32)(unsafe.Add(a, uint32(i+8))) = bf
	if bf != 0 {
		goto X
	}
	ar = aq
Y:
	cp = *(*int32)(unsafe.Add(a, uint32(j+12)))
	bg = ar + cp
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bg
	if bg != 0 {
		goto Z
	}
	as = ar
aa:
	bh = 16
	bi = i + bh
	bj = a9 - 4
	if bj != 0 {
		i = bi
		j = j + bh
		ap = as
		a9 = bj
		goto U
	}
	at = bi
	D = as
e:
	*(*int32)(unsafe.Add(a, uint32(at))) = D
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cq + D
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	return 1
H:
	V = l1
	goto I
J:
	W = l2
	goto K
b:
	return 0
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	return 0
M:
	B = 0
	goto R
N:
	f = X
	g = Z
	h = aL
	aN = d
	b3 = b2
ab:
	cH = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	b4 = cH + (b3 + cI)
	*(*uint32)(unsafe.Add(a, uint32(f))) = uint32(b4)
	o = 4
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(h+o))))
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(g+o))))
	R = 32
	b5 = cJ + cK + int64(uint64(b4)>>(uint(R)%64))
	*(*uint32)(unsafe.Add(a, uint32(f+o))) = uint32(b5)
	aa = 8
	cL = int64(*(*uint32)(unsafe.Add(a, uint32(h+aa))))
	cM = int64(*(*uint32)(unsafe.Add(a, uint32(g+aa))))
	b6 = cL + cM + int64(uint64(b5)>>(uint(R)%64))
	*(*uint32)(unsafe.Add(a, uint32(f+aa))) = uint32(b6)
	ab = 12
	cN = int64(*(*uint32)(unsafe.Add(a, uint32(h+ab))))
	cO = int64(*(*uint32)(unsafe.Add(a, uint32(g+ab))))
	b7 = cN + cO + int64(uint64(b6)>>(uint(R)%64))
	*(*uint32)(unsafe.Add(a, uint32(f+ab))) = uint32(b7)
	aH = int64(uint64(b7) >> (uint(R) % 64))
	ac = 16
	aO = f + ac
	aP = h + ac
	aQ = g + ac
	v = aN - o
	if uint32(o) <= uint32(v) {
		f = aO
		g = aQ
		h = aP
		aN = v
		b3 = aH
		goto ab
	}
	if v == 0 {
		aJ = aH
		goto d
	}
	ad = aO
	ae = aQ
	af = aP
	ag = v
	b8 = aH
	goto O
S:
	ak = Y
	al = aV
	am = B
	aX = aW
	aY = C
ac:
	cl = *(*int32)(unsafe.Add(a, uint32(al)))
	aZ = cl + am
	*(*int32)(unsafe.Add(a, uint32(ak))) = aZ
	a0 = 4
	a1 = ak + a0
	a2 = al + a0
	a3 = 1
	a4 = aY - a3
	a5 = base.B2i32(aZ == 0) & am
	a6 = aX - a3
	if a6 != 0 {
		ak = a1
		al = a2
		am = a5
		aX = a6
		aY = a4
		goto ac
	}
	an = a1
	a7 = a2
	ao = a5
	a8 = a4
	goto T
V:
	aq = bc
	goto W
X:
	ar = 0
	goto Y
Z:
	as = 0
	goto aa
g:
	bk = l1
	goto h
i:
	bl = 0
	aG = base.B2i32(l2 == bl) - base.B2i32(l1 == bl)
	goto D
ad:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bx = G - cu
	if bx != 0 {
		e = bx
		goto a
	}
	az = 0
	if G <= az {
		e = az
		goto a
	}
	by = G<<2 - 4
	aA = by + E
	bz = G + 1
	aB = F + by
ae:
	bA = *(*int32)(unsafe.Add(a, uint32(aB)))
	bB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bA == bB {
		goto af
	}
	if uint32(bB) < uint32(bA) {
		goto ag
	}
	bE = -1
ah:
	e = bE
	goto a
j:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if ct&4 == 0 {
		goto ad
	}
	goto k
l:
	c = k
	goto m
af:
	bC = 4
	bD = bz - 1
	if 2 <= bD {
		aA = aA - bC
		bz = bD
		aB = aB - bC
		goto ae
	}
	e = az
	goto a
ag:
	bE = 1
	goto ah
p:
	cv = *(*int32)(unsafe.Add(a, uint32(F+c<<2)))
	if cv != 0 {
		goto ai
	}
	I = -1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	bG = I ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG
	bH = 1
	aC = bG&bH | I&H
	aD = c + bH
	goto q
ai:
	I = 0
	goto aj
s:
	K = 0
	goto t
u:
	L = 0
	goto v
w:
	cy = *(*int32)(unsafe.Add(a, uint32(E+c<<2)))
	if cy != 0 {
		goto ak
	}
	N = -1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	bR = N ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bR
	aE = bR | N&t
	aF = c + 1
	goto x
ak:
	N = 0
	goto al
z:
	P = 0
	goto A
B:
	Q = 0
	goto C
E:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cC = Fn14448(m, l0, l1, l2)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cB
	return cC
F:
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cF = Fn14448(m, l0, l2, l1)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = base.B2i32(cE == 0)
	return cF
}
func Fn14550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, aG, q, b, aH, r, y, c, k, aI, J, aJ, aK, aL, aM, K int32
	var aN, L, aO, N, O, P, Q, R, S, T, U, V, W, X, Y, z int32
	var Z, aa, ab, aP, aQ, A, j, aR, ac, l, aS, aT, ad, ae, g, af int32
	var B, aU, ag, ah, ai, C, D, aV, E, aj, ak, n, s, t, u, aW int32
	var al, aX, aY, am, aZ, an, h, ao, F, ap, aq, d, ar, a0, as, G int32
	var H, at, I, au, av, v, w, aw, ax, a1, a2, a3, o, a4, ay, a5 int32
	var az, aA, e, a6, aB, aC, aD, x, p, a7, aE, a8, a9, ba, aF, bb int32
	var f int32
	i = 0
	aG = m.G0
	q = aG - 16
	m.G0 = q
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l0 == i {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	r = aH
g:
	if l1 == 0 {
		f = i
		goto a
	}
	if l2 < 0 {
		f = i
		goto a
	}
	if b == 0 {
		f = i
		goto a
	}
	if r == 0 {
		f = i
		goto a
	}
	y = l1
	c = l2
	k = i
b:
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	switch aI {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5, 6:
		goto m
	default:
		goto b
	}
f:
	r = 0
	goto g
a:
	m.G0 = q + 16
	return f
m:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bb & -16
	f = 0
	goto a
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a7 & -16
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a8 = *(*int32)(unsafe.Add(a, uint32(aE)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(aE)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a9 | ba&15
	if 0 < p {
		goto o
	}
	aF = x
p:
	f = aF
	goto a
c:
	goto n
l:
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c < az {
		goto q
	}
	aA = az
r:
	e = Fn14309(m, r, y, aA)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto d
	}
	if e <= 0 {
		x = e
		p = k
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aB - e
	aC = c - e
	if e == aB {
		goto s
	}
t:
	aD = e + k
	if aC != 0 {
		y = y + e
		c = aC
		k = aD
		goto b
	}
	x = e
	p = aD
	goto c
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = Fn14309(m, r, a1+a2, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto d
	}
	if o <= 0 {
		x = o
		p = k
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay - o
	if o != ay {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto b
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c < 0 {
		goto v
	}
	O = 1
	if 31 <= N {
		goto w
	}
	T = O
x:
	U = T + 1
	if uint32(c) < 128 {
		z = U
		goto y
	}
	V = U
	W = c
z:
	X = V + 1
	Y = int32(uint32(W) >> 8)
	if Y != 0 {
		V = X
		W = Y
		goto z
	}
	z = X
y:
	if c^2147483647 <= z {
		goto A
	}
	Z = c + z
B:
	aa = Z
C:
	ab = aa - c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aP < ab {
		goto D
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aQ
	A = q + 12
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ac = aR&192 | 0
	l = *(*int32)(unsafe.Add(a, uint32(A)))
	if j <= 30 {
		goto E
	}
	aT = ac | 31
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aT)
	ad = -1
	ae = j
F:
	g = ad + 1
	af = int32(uint32(ae) >> 7)
	if af != 0 {
		ad = g
		ae = af
		goto F
	}
	B = g + l
	aU = j & 127
	*(*uint8)(unsafe.Add(a, uint32(B+1))) = uint8(aU)
	if g == 0 {
		goto e
	}
	ag = g & 3
	if ag != 0 {
		goto G
	}
	aj = j
	ak = g
H:
	if uint32(g) < 4 {
		goto e
	}
	n = aj
	s = ak - 3
I:
	t = s + l
	u = 128
	aW = int32(uint32(n)>>14) | u
	*(*uint8)(unsafe.Add(a, uint32(t+2))) = uint8(aW)
	al = 3
	aX = int32(uint32(n)>>7) | u
	*(*uint8)(unsafe.Add(a, uint32(t+al))) = uint8(aX)
	aY = int32(uint32(n)>>21) | u
	*(*uint8)(unsafe.Add(a, uint32(t+1))) = uint8(aY)
	am = int32(uint32(n) >> 28)
	aZ = am | u
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aZ)
	an = 4
	if an < s+al {
		n = am
		s = s - an
		goto I
	}
e:
	h = B + 2
J:
	if 128 <= c {
		goto K
	}
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(A))) = h + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	goto b
i:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	L = Fn14551(m, l0, b, aN, 2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto d
	}
	if 0 < L {
		goto b
	}
	x = L
	p = k
	goto c
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if J == 0 {
		goto M
	}
	aJ = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b+48, b+52, b+60)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto d
	}
	if aJ == 0 {
		aL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aL & -16
		f = -1
		goto a
	}
M:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aM <= 0 {
		goto N
	}
	K = 1
O:
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	goto b
d:
	return 0
N:
	K = 2
	goto O
v:
	aa = -1
	goto C
w:
	P = N
	Q = O
P:
	R = Q + 1
	S = int32(uint32(P) >> 7)
	if S != 0 {
		P = S
		Q = R
		goto P
	}
	T = R
	goto x
A:
	Z = -1
	goto B
D:
	f = -1
	goto a
E:
	aS = ac | j&31
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aS)
	h = l + 1
	goto J
G:
	ah = 0
	ai = j
	C = ah
Q:
	D = int32(uint32(ai) >> 7)
	aV = D | 128
	*(*uint8)(unsafe.Add(a, uint32(C+B))) = uint8(aV)
	E = C - 1
	if ah-ag != E {
		ai = D
		C = E
		goto Q
	}
	aj = D
	ak = g + E
	goto H
K:
	ao = 0
	F = 1
	ap = c
R:
	aq = 1
	d = ao + aq
	ar = int32(uint32(ap) >> 8)
	if ar != 0 {
		ao = d
		F = F + aq
		ap = ar
		goto R
	}
	a0 = d | 128
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(a0)
	if d&3 != 0 {
		goto S
	}
	au = c
	av = d
T:
	if 3 <= uint32(d-1) {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(A))) = d + h + 1
	goto L
S:
	as = 0
	G = c
	H = as
W:
	*(*uint8)(unsafe.Add(a, uint32(H+(d+h)))) = uint8(G)
	at = int32(uint32(G) >> 8)
	I = H - 1
	if as-F&3 != I {
		G = at
		H = I
		goto W
	}
	au = at
	av = d + I
	goto T
U:
	v = au
	w = av - 3
X:
	aw = 8
	*(*int32)(unsafe.Add(a, uint32(w+h))) = int32(uint32((v^base.I32_rotr(v, int32(16)))&-16711936)>>(uint(aw)%32)) ^ base.I32_rotr(v, aw)
	ax = 4
	if ax < w+3 {
		v = 0
		w = w - ax
		goto X
	}
	goto V
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a5 + o
	goto b
q:
	aA = c
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	goto t
o:
	aF = p
	goto p
}
func Fn14885(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, aa, b, B, C, n, D, ab, E, F, o, ac, ad, ae, af, p int32
	var ag, ah, G, q, H, ai, I, J, g, aj, e, ak, al, am, K, r int32
	var s, j, t, an, u, ao, L, N, ap, O, k, v, aq, w, ar, P int32
	var Q, as, R, S, T, U, f, at, au, x, av, aw, l, V, y, W int32
	var ax, X, Y, h, ay, i, Z, az, aA, z, aB, aC, aD, A, aE, c int32
	d = 0
	aa = m.G0
	b = aa - 16
	m.G0 = b
	B = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	if l1 == d {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C == 0 {
		goto d
	}
	n = l1
	D = C
j:
	ab = Fn28015(m, 8494429, D)
	a = m.M
	if ab == 0 {
		goto k
	}
	E = n + 20
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F != 0 {
		n = E
		D = F
		goto j
	}
d:
	o = 0
l:
	if o != 0 {
		goto m
	}
n:
	if l1 == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if G == 0 {
		goto e
	}
	q = l1
	H = G
o:
	ai = Fn28015(m, 8763725, H)
	a = m.M
	if ai == 0 {
		goto p
	}
	I = q + 20
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J != 0 {
		q = I
		H = J
		goto o
	}
e:
	g = 0
q:
	if g != 0 {
		goto r
	}
s:
	l = 1
	if l1 == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if V == 0 {
		goto f
	}
	y = l1
	W = V
t:
	ax = Fn28015(m, 8934631, W)
	a = m.M
	if ax == 0 {
		goto u
	}
	X = y + 20
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y != 0 {
		y = X
		W = Y
		goto t
	}
f:
	h = 0
v:
	if h == 0 {
		c = l
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ay != 5 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn15908(m, az, 8988868, 560)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	if Z == 0 {
		c = l
		goto b
	}
	if i == 0 {
		c = l
		goto b
	}
	z = Fn15905(m, i, 8988868, 567)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = z
	if z == 0 {
		goto g
	}
	if i != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	c = l
b:
	m.G0 = b + 16
	return c
k:
	o = n
	goto l
m:
	ac = Fn14819(m, o, b+8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ah
	goto n
a:
	return 0
y:
	Fn15026(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15027(m, 8988868, 1539, 8530883)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 16, 104, p, p)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = p
	goto b
p:
	g = q
	goto q
r:
	aj = m.G0
	e = aj - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch ak - 4 {
	case 0:
		goto z
	default:
		f = d
	case 2:
		goto A
	}
c:
	m.G0 = e + 16
	if f == 0 {
		goto B
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aw
	goto s
h:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = U
	f = 1
	goto c
i:
	j = s
	t = 8476394
C:
	an = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	u = Fn15868(m, an)
	a = m.M
	ao = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	L = Fn15868(m, ao)
	a = m.M
	if u != L {
		O = L
		goto D
	}
	N = 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ap != 0 {
		j = j + N
		t = t + N
		goto C
	}
	O = u
D:
	if u-O != 0 {
		goto E
	}
	S = 23372096
F:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T < 0 {
		f = d
		goto c
	}
	U = T
	goto h
z:
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	if r == 0 {
		f = d
		goto c
	}
	s = r
	goto i
A:
	al = Fn15999(m, g, e+12)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		f = d
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if K != 0 {
		s = K
		goto i
	}
	U = 1
	goto h
E:
	k = s
	v = 8775802
G:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	w = Fn15868(m, aq)
	a = m.M
	ar = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	P = Fn15868(m, ar)
	a = m.M
	if w != P {
		R = P
		goto H
	}
	Q = 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if as != 0 {
		k = k + Q
		v = v + Q
		goto G
	}
	R = w
H:
	if w-R != 0 {
		f = d
		goto c
	}
	S = 23372104
	goto F
B:
	Fn15026(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn15027(m, 8988868, 1548, 8530883)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 16, 104, x, x)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	c = x
	goto b
u:
	h = y
	goto v
g:
	Fn15026(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn15027(m, 8988868, 1559, 8530883)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	A = 0
	Fn15028(m, 16, 175, A, A)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	c = A
	goto b
w:
	base.MemoryCopy(m, z, Z, i)
	goto x
}
func Fn14931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, D, i, E, F, j, G, k, H, I, J, l, K, L, n, o int32
	var N, O, p, P, b, Q, f, R, c, q, S, T, U, V, W, r int32
	var s, X, Y, Z, aa, ab, ac, ad, t, u, ae, af, ag, ah, ai, aj int32
	var g, v, ak, al, am, an, e, w, x, y, ao, ap, aq, z, ar, as int32
	var d, at, A, h, B, au int32
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < 0 {
		goto k
	}
	if l3 != 0 {
		goto l
	}
	i = 0
m:
	if i == 0 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if H != 406 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if L == k {
		goto p
	}
q:
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8988868, 864, 8631935)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 16, 101, p, p)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = 0
e:
	B = h
r:
	au = m.G0
	m.G0 = au + 32
	return B
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	i = l2
	goto m
n:
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8982627, 492, 8542979)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 16, 786690, j, j)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		B = 0
		goto r
	}
a:
	return 0
o:
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8988868, 860, 8631935)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 16, 786689, l, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = 0
	goto e
d:
	b = 0
	if l4 != 0 {
		c = l4
		q = b
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	f = Fn14379(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if f != 0 {
		c = f
		q = f
		goto f
	}
	A = 0
s:
	h = A
	goto e
p:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if o == 0 {
		goto d
	}
	if n == o {
		goto d
	}
	goto q
f:
	if l2 == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	U = Fn14451(m, S, l2, T, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		d = b
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(W)+144))
	if r == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, s, s, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		d = b
		goto b
	}
g:
	if l3 == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ab = Fn14451(m, Z, l3, aa, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		d = b
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(ad)+144))
	if t == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, u, u, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		d = b
		goto b
	}
h:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ai = Fn14451(m, ag, 23346280, ah, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		d = b
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = 0
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ak != 1 {
		e = v
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am != 1 {
		e = v
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e = base.B2i32(an == 0)
i:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+144))
	if x == 0 {
		goto c
	}
	if e == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(w)+152))
	if y == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ap = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, ao, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto c
	}
	d = b
b:
	Fn14383(m, q)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	A = d
	goto s
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = e
	d = 1
	goto b
j:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ar = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, z, z, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		d = b
		goto b
	}
	goto c
	goto c
}
func Fn15407(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ak, b, al, am, an, ao, w, x, y, z, A, B, C, D, E, F int32
	var G, H, I, J, K, L, N, O, P, Q, c, R, S, T, U, V int32
	var W, X, Y, Z, r, s, d, e, f, aa, ap, ab, aq, g, ar, t int32
	var as, ac, p, u, at, h, ad, au, v, av, aw, i, ax, ay, ae, az int32
	var j, af, aA, ag, aB, aC, k, aD, aE, aF, l, aG, aH, ah, aI, n int32
	var aJ, aK, aL, o, aM, ai, aN, aO, q, aP, aQ, aR, aS, aT int32
	var aj, aU, aV, aW int64
	ak = m.G0
	b = ak - 336
	m.G0 = b
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aW
	al = base.I32_wrap_i64(aj) & 248
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+335)))
	an = am&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(an)
	Fn15393(m, b+144, b+304)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+184))
	x = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w + x
	y = *(*int32)(unsafe.Add(a, uint32(b)+188))
	z = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y + z
	A = *(*int32)(unsafe.Add(a, uint32(b)+192))
	B = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A + B
	C = *(*int32)(unsafe.Add(a, uint32(b)+196))
	D = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C + D
	E = *(*int32)(unsafe.Add(a, uint32(b)+200))
	F = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E + F
	G = *(*int32)(unsafe.Add(a, uint32(b)+204))
	H = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G + H
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x - w
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z - y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B - A
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D - C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F - E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H - G
	I = *(*int32)(unsafe.Add(a, uint32(b)+208))
	J = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I + J
	K = *(*int32)(unsafe.Add(a, uint32(b)+212))
	L = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K + L
	N = *(*int32)(unsafe.Add(a, uint32(b)+216))
	O = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N + O
	P = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P + Q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J - I
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L - K
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O - N
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q - P
	Fn15400(m, b, b+48)
	a = m.M
	c = b + 96
	Fn15398(m, c, c, b)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)+32))
	S = *(*int32)(unsafe.Add(a, uint32(c)+28))
	T = *(*int32)(unsafe.Add(a, uint32(c)+24))
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+36))
	s = 19
	d = 25
	e = 26
	f = ((R+(S+(T+(U+(V+(W+(X+(Y+(Z+(r*s+16777216)>>(uint(d)%32))>>(uint(e)%32))>>(uint(d)%32))>>(uint(e)%32))>>(uint(d)%32))>>(uint(e)%32))>>(uint(d)%32))>>(uint(e)%32))>>(uint(d)%32))>>(uint(e)%32)+r)>>(uint(d)%32)*s + Z
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
	aa = 16
	ap = int32(uint32(f) >> (uint(aa) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(ap)
	ab = 8
	aq = int32(uint32(f) >> (uint(ab) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aq)
	g = Y + f>>(uint(e)%32)
	ar = int32(uint32(g) >> 14)
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(ar)
	t = 6
	as = int32(uint32(g) >> (uint(t) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(as)
	ac = 24
	p = 3
	u = 2
	at = int32(uint32(f)>>(uint(ac)%32))&p | g<<(uint(u)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(at)
	h = X + g>>(uint(d)%32)
	ad = 13
	au = int32(uint32(h) >> (uint(ad) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(au)
	v = 5
	av = int32(uint32(h) >> (uint(v) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(av)
	aw = h<<(uint(p)%32) | int32(uint32(g&29360128)>>22)
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(aw)
	i = W + h>>(uint(e)%32)
	ax = int32(uint32(i) >> 11)
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(ax)
	ay = int32(uint32(i) >> (uint(p) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(ay)
	ae = 21
	az = i<<(uint(v)%32) | int32(uint32(h&65011712)>>(uint(ae)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(az)
	j = V + i>>(uint(d)%32)
	af = 18
	aA = int32(uint32(j) >> (uint(af) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(aA)
	ag = 10
	aB = int32(uint32(j) >> (uint(ag) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(aB)
	aC = int32(uint32(j) >> (uint(u) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(aC)
	k = U + j>>(uint(e)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(k)
	aD = j<<(uint(t)%32) | int32(uint32(i&33030144)>>(uint(s)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aD)
	aE = int32(uint32(k) >> (uint(aa) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(aE)
	aF = int32(uint32(k) >> (uint(ab) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(aF)
	l = T + k>>(uint(d)%32)
	aG = int32(uint32(l) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(aG)
	aH = int32(uint32(l) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(aH)
	ah = 1
	aI = int32(uint32(k)>>(uint(ac)%32))&ah | l<<(uint(ah)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(aI)
	n = S + l>>(uint(e)%32)
	aJ = int32(uint32(n) >> (uint(ad) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aJ)
	aK = int32(uint32(n) >> (uint(v) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(aK)
	aL = n<<(uint(p)%32) | int32(uint32(l&58720256)>>23)
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(aL)
	o = R + n>>(uint(d)%32)
	aM = int32(uint32(o) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(aM)
	ai = 4
	aN = int32(uint32(o) >> (uint(ai) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(aN)
	aO = o<<(uint(ai)%32) | int32(uint32(n&31457280)>>(uint(ae)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(aO)
	q = r + o>>(uint(e)%32)
	aP = int32(uint32(q) >> (uint(ag) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(aP)
	aQ = int32(uint32(q) >> (uint(u) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(aQ)
	aR = int32(uint32(q&33292288) >> (uint(af) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(aR)
	aS = q<<(uint(t)%32) | int32(uint32(o&66060288)>>20)
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(aS)
	Fn15911(m, b+304, 32)
	a = m.M
	aT = m.ExcPending
	if aT == 0 {
		m.G0 = b + 336
		return
	}
a:
	return
}
func Fn15985(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, p, q, e, r, b, s, t, f, u, g, v, w, x, y, h int32
	var z, A, i, B, C, D, j, E, F, G, H, I, J, k, K, L int32
	var N, l, O, P, Q, n, R int32
	var S, T, o int64
	var c float64
	if l1 != 0 {
		goto c
	}
	d = 0
d:
	if d == 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 2 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch v - 4 {
	case 0:
		goto h
	default:
	case 4:
		goto i
	}
	w = Fn15980(m, l0, l1, 8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return w
c:
	d = l0
	goto d
e:
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8978721, 863, 9182038)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 15, 786690, e, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return 0
	}
a:
	return 0
f:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8978721, 868, 9182038)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 15, 786690, f, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
j:
	Fn15026(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15027(m, 8978721, 934, 9182038)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 15, 129, n, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return 0
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if H == 8 {
		goto l
	}
	Fn15026(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15027(m, 8978721, 930, 9182038)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 15, 130, l, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return 0
m:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch y - 4 {
	case 0:
		goto n
	default:
	case 4:
		goto o
	}
	F = Fn15980(m, l0, l1, 8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return F
g:
	switch g - 1 {
	case 0:
		goto m
	default:
		goto j
	case 2:
		goto k
	}
i:
	T = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = T
	return 1
h:
	S = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	*(*int64)(unsafe.Add(a, uint32(l1))) = S
	return 1
o:
	o = *(*int64)(unsafe.Add(a, uint32(b)))
	if 0 <= o {
		goto p
	}
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8978721, 904, 9182038)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 15, 125, j, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return 0
n:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 <= h {
		goto q
	}
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8978721, 896, 9182038)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 15, 125, i, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
q:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(h)
	return 1
p:
	*(*int64)(unsafe.Add(a, uint32(l1))) = o
	return 1
l:
	c = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ge(c, float64(0)) == 0 {
		goto b
	}
	if base.F64_lt(c, float64(1.8446744073709552e+19)) == 0 {
		goto b
	}
	if base.F64_ne(c, base.F64_trunc(c)) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_trunc_sat_f64_u(c)
		return 1
	}
b:
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8978721, 927, 9182038)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 15, 123, k, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
}
func Fn16865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var r, l, B, Q, C, s, D, E, h, t, n, u, v, R, w, x int32
	var c, S, T, F, i, b, e, o, U, V, W, f, X, Y, Z, aa int32
	var ab, ac, G, ad, p, j, ae, H, af, ag, g, d, I, ah, J, K int32
	var ai, q, L, k, aj, y, ak, al, am, an, z, A, ao, N, O, ap int32
	var P int32
	r = 1
	l = l3 & -32769
	B = 22
	switch l4 - r {
	case 0:
		h = l
		t = B
		n = 10696
		u = 48
		v = r
		goto f
	case 1:
		goto h
	default:
	}
	E = 0
	h = l
	t = 4
	n = 10699
	u = E
	v = E
f:
	if l2 == 0 {
		goto i
	}
	w = l2
j:
	x = 0
	c = Fn16915(m, l0, 85, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if c == 0 {
		goto d
	}
	if c == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	F = T
l:
	if 0 < F {
		goto m
	}
	K = x
n:
	Fn16624(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if h&1 != 0 {
		goto d
	}
	if K == 0 {
		goto d
	}
	return 0
h:
	if 2 <= uint32(l2) {
		goto o
	}
	s = l
p:
	if s&2 != 0 {
		goto q
	}
	D = 10698
r:
	h = s
	t = B
	n = D
	u = 13
	v = r
	goto f
o:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Q == 46 {
		goto s
	}
	C = 0
t:
	s = C | l
	goto p
s:
	C = 32768
	goto t
q:
	D = 10697
	goto r
i:
	R = Fn28022(m, l1)
	a = m.M
	w = R
	goto j
d:
	if base.B2i32(v == 0)|int32(uint32(h&32)>>5) != 0 {
		goto u
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	L = -1
v:
	k = Fn17020(m, q, u, L)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if k < 0 {
		P = 0
		goto w
	}
	y = 0
	if q == y {
		goto x
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	al = Fn16528(m, ak)
	a = m.M
	if k < 0 {
		z = y
		goto g
	}
	if al <= k {
		z = y
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	an = Fn16529(m, am, k)
	a = m.M
	z = an
g:
	A = z
y:
	if A == 0 {
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(A)+4))
	N = ao
A:
	O = Fn16870(m, N, -1, n, h, l1, w, l6)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if O == 0 {
		L = k
		goto v
	}
	P = O
w:
	return P
b:
	return 0
k:
	F = -1
	goto l
m:
	i = x
	b = t
	e = 0
B:
	o = 0
	if c == o {
		f = o
		goto e
	}
	if i < 0 {
		f = o
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U <= i {
		f = o
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V+i<<2)))
	f = W
e:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	switch X {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
		g = b
		d = e
	case 7:
		goto F
	}
a:
	I = i + 1
	if c == 0 {
		goto G
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	J = ah
H:
	if I < J {
		i = I
		b = g
		e = d
		goto B
	}
	K = d
	goto n
c:
	ae = *(*int32)(unsafe.Add(a, uint32(p)+4))
	H = Fn16870(m, ae, j, n, h, l1, w, l6)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if H == 0 {
		g = j
		d = 1
		goto a
	}
	Fn16624(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	return H
D:
	if l4 != 1 {
		g = b
		d = e
		goto a
	}
	p = f
	j = b
	goto c
F:
	if l4 != 7 {
		g = b
		d = e
		goto a
	}
	p = f
	j = b
	goto c
E:
	if l4 == 2 {
		p = f
		j = b
		goto c
	}
	g = b
	d = e
	goto a
C:
	if l4 != 0 {
		g = b
		d = e
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = Fn16144(m, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if l5 != 1208 {
		g = b
		d = e
		goto a
	}
	if aa != 1208 {
		g = b
		d = e
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if ad == 12 {
		p = G
		j = 0
		goto c
	}
	g = b
	d = e
	goto a
G:
	J = -1
	goto H
u:
	return 0
x:
	A = 0
	goto y
z:
	N = 0
	goto A
}
func Fn19300(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, u, b, q, l, i, f, g, h, v, w, x, y, z, A, B int32
	var C, D, p, E, F, G, c, d, e, r, s, H, I, n, t, J int32
	var K, L, N, O, P, j int32
	var k int64
	o = 0
	u = m.G0
	b = u - 352
	m.G0 = b
	if l0 == o {
		goto h
	}
	if l1 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == 0 {
		goto d
	}
	l = l1
	i = q
	f = o
	g = o
	h = o
i:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch v - 100 {
	case 0:
		goto j
	default:
		c = f
		d = g
		e = h
	case 10:
		goto k
	case 12:
		goto l
	}
a:
	r = l + 20
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != 0 {
		l = r
		i = s
		f = c
		g = d
		h = e
		goto i
	}
	if c == 0 {
		goto f
	}
	H = Fn15979(m, c, l0+20)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H != 0 {
		goto f
	}
	j = 0
c:
	m.G0 = b + 352
	return j
h:
	j = 0
	goto c
d:
	j = 1
	goto c
e:
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	Fn15027(m, 8967764, p, 8612938)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	Fn15028(m, 57, 252, 8909657, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	j = 0
	goto c
l:
	D = Fn28015(m, 8549721, i+1)
	a = m.M
	if D != 0 {
		c = f
		d = g
		e = h
		goto a
	}
	if g == 0 {
		c = f
		d = l
		e = h
		goto a
	}
	p = 226
	goto e
k:
	C = Fn28015(m, 8809671, i+1)
	a = m.M
	if C != 0 {
		c = f
		d = g
		e = h
		goto a
	}
	if f == 0 {
		c = l
		d = g
		e = h
		goto a
	}
	p = 215
	goto e
j:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if w != 105 {
		c = f
		d = g
		e = h
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if x != 103 {
		c = f
		d = g
		e = h
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	if y != 101 {
		c = f
		d = g
		e = h
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if z != 115 {
		c = f
		d = g
		e = h
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if A != 116 {
		c = f
		d = g
		e = h
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	if B != 0 {
		c = f
		d = g
		e = h
		goto a
	}
	if h == 0 {
		c = f
		d = g
		e = l
		goto a
	}
	p = 186
	goto e
b:
	return 0
f:
	if e == 0 {
		goto d
	}
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+336)) = uint16(n)
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = b + 288
	t = b + 16
	base.MemoryFill(m, t, n, int32(256))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	J = Fn15991(m, e, b+284, 50)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == 0 {
		j = n
		goto c
	}
	if d != 0 {
		goto m
	}
g:
	O = Fn19318(m, l0, b+288, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O != 0 {
		goto d
	}
	j = n
	goto c
m:
	L = Fn15991(m, d, b+12, 256)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		j = n
		goto c
	}
	goto g
	goto g
}
func Fn19500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var e, i, j, f, k, a, b, g, d, l, n, o, h, p int32
	e = 18
	if l2 <= 1093 {
		goto d
	}
	switch l2 - 1094 {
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
	case 49:
		goto k
	}
c:
	Fn15026(m)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	Fn15027(m, 8981076, 271, 9201128)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	h = 0
	Fn15028(m, 4, 116, h, h)
	c = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	return 0
a:
	g = l4 + a
	d = Fn15905(m, g, 8981076, 275)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if d == 0 {
		goto l
	}
	if a != 0 {
		goto m
	}
n:
	if l4 != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(c, uint32(l1))) = g
	*(*int32)(unsafe.Add(c, uint32(l0))) = d
	return 1
q:
	a = e
	b = 23715824
	goto a
j:
	a = 19
	b = 23716208
	goto a
i:
	a = 19
	b = 23716176
	goto a
h:
	a = 19
	b = 23716144
	goto a
g:
	a = 19
	b = 23716112
	goto a
f:
	a = 19
	b = 23716080
	goto a
e:
	a = 19
	b = 23716048
	goto a
r:
	a = 19
	b = 23716016
	goto a
s:
	a = 19
	b = 23715984
	goto a
t:
	a = 19
	b = 23715952
	goto a
u:
	a = 19
	b = 23715920
	goto a
v:
	a = 15
	b = 23715890
	goto a
k:
	a = e
	b = 23715872
	goto a
w:
	a = 15
	b = 23715842
	goto a
x:
	Fn15026(m)
	c = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	Fn15027(m, 8981076, 265, 9201128)
	c = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	f = 0
	Fn15028(m, 4, 117, f, f)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	return 0
d:
	if l2 <= 116 {
		goto y
	}
	switch l2 - 672 {
	case 0:
		goto t
	case 1:
		goto s
	case 2:
		goto r
	case 3:
		goto u
	default:
	}
	if l2 == 117 {
		goto w
	}
	if l2 == 257 {
		a = e
		b = 23715792
		goto a
	}
	goto c
y:
	switch l2 {
	case 0:
		goto x
	case 1, 2, 3:
		goto c
	case 4:
		goto q
	default:
	}
	if l2 == 64 {
		goto v
	}
	if l2 != 95 {
		goto c
	}
	a = 14
	b = 23715768
	goto a
b:
	return 0
l:
	return 0
m:
	base.MemoryCopy(m, d, b, a)
	goto n
o:
	base.MemoryCopy(m, d+a, l3, l4)
	goto p
}
func Fn19922(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, i, f, j, g, k, l, n, h, o, p, q, c, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z int32
	_, _, _, _ = C, E, U, W
	if l1 != 0 {
		goto h
	}
i:
	return
h:
	b = l1
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+36))
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e != 0 {
		goto k
	}
l:
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if f != 0 {
		goto m
	}
n:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 0 {
		goto o
	}
p:
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn19925(m, l0, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if h != 0 {
		goto q
	}
r:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn20386(m, l0, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if c != 0 {
		goto s
	}
t:
	if l0 == 0 {
		goto d
	}
b:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(I) <= uint32(b) {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(J) <= uint32(b) {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(L) {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
c:
	if d != 0 {
		b = d
		goto j
	}
	goto i
k:
	Fn19924(m, l0, e)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto l
	}
a:
	return
m:
	Fn20133(m, l0, f)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto n
o:
	Fn20387(m, l0, g, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto p
q:
	Fn20479(m, l0, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto r
d:
	Q = *(*int32)(unsafe.Add(a, _consts[82]))
	if Q != 0 {
		goto v
	}
w:
	Y = *(*int32)(unsafe.Add(a, _consts[83]))
	m.T0[Y].(func(*base.Module, int32))(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
s:
	if l0 == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(r) <= uint32(c) {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(s) <= uint32(c) {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(c) < uint32(u) {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
	goto b
f:
	y = *(*int32)(unsafe.Add(a, _consts[82]))
	if y != 0 {
		goto y
	}
z:
	G = *(*int32)(unsafe.Add(a, _consts[83]))
	m.T0[G].(func(*base.Module, int32))(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto t
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if w == 0 {
		goto f
	}
	Fn19923(m, l0, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
x:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	goto b
y:
	z = *(*int32)(unsafe.Add(a, _consts[84]))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 25704416
	D = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = D - A
	E = 25704452
	F = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = F - 1
	goto z
e:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if O == 0 {
		goto d
	}
	Fn19923(m, l0, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
u:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto c
v:
	R = *(*int32)(unsafe.Add(a, _consts[84]))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 25704416
	V = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = V - S
	W = 25704452
	X = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = X - 1
	goto w
}
func Fn20098(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, z, j, k, A, B, e, C, D, E, l, n, F, G, d, H int32
	var I, J, K, o, p, q, L, N, b, O, P, Q, R, S, r, s int32
	var t, u, v, T, w, U, x, f, V, i, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, c int32
	var y, ah, ai, aj int64
	var ak, g float64
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+16)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h&63)+uint32(_consts[87]))))
	switch z - 1 {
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
	af = Fn20092(m, l0, l1-1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = af
b:
	return c
e:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aj = int64(*(*int32)(unsafe.Add(a, uint32(l2)+12)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	ad = Fn20093(m, l0, l1, ab, aj, -1, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	return ad
f:
	if h&1024 != 0 {
		goto g
	}
	ai = int64(*(*int32)(unsafe.Add(a, uint32(l2)+12)))
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	u = l1 - 1
	v = Fn20092(m, l0, u)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if v != 0 {
		c = v
		goto b
	}
	if t == 0 {
		goto h
	}
	w = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	x = U + u*40
	f = Fn19988(m, x, t, ai, w, -1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+84)))
	*(*uint8)(unsafe.Add(a, uint32(x)+18)) = uint8(W)
	if f == 0 {
		c = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = f
	Fn19992(m, i, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = Fn19983(m, Y, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return Z
d:
	if h&8 != 0 {
		goto i
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	g = base.F64_convert_i64_s(ah)
j:
	l = l1 - 1
	n = Fn20092(m, l0, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if n != 0 {
		c = n
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	d = G + l*40
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if H&144 != 0 {
		goto k
	}
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(J)
l:
	if base.F64_ne(g, g) != 0 {
		c = 0
		goto b
	}
	K = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(K)
	*(*float64)(unsafe.Add(a, uint32(d))) = g
	return 0
c:
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	j = l1 - 1
	k = Fn20092(m, l0, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if k != 0 {
		c = k
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	e = B + j*40
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if C&144 != 0 {
		goto m
	}
	E = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(E)
	*(*int64)(unsafe.Add(a, uint32(e))) = y
	return 0
a:
	return 0
m:
	Fn19987(m, e, y)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 0
i:
	ak = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = ak
	goto j
k:
	Fn19989(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto l
g:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = l1 - 1
	q = Fn20092(m, l0, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if q != 0 {
		c = q
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	b = N + p*40
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if O&144 == 0 {
		goto n
	}
o:
	Fn20049(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
p:
	R = 1040
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(R)
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	r = 0
	if r < o {
		goto q
	}
	s = r
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	return 0
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if P == 0 {
		goto p
	}
	goto o
q:
	s = o
	goto r
h:
	return 0
}
func Fn20132(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, f, j, t, u, v, w, c, g, d, h, k, x, y, z, A int32
	var B, C, D, l, n, o, p, i, q, r, E, b, e, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W int32
	_, _ = R, T
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(f)+72))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+152)))
	u = t&65343 | 64
	*(*uint16)(unsafe.Add(a, uint32(l0)+152)) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	c = s
	g = v + w*20
b:
	d = g - 36
c:
	h = d + 16
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(k) <= 66 {
		goto h
	}
i:
	d = d - 20
	goto c
j:
	if j != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return
d:
	q = d + 24
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if 0 <= r {
		c = i
		g = h
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(j+(r^-1)<<2)))
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	c = i
	g = h
	goto b
m:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if c < o {
		goto n
	}
	p = c
o:
	i = p
	goto d
p:
	l = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if c < l {
		goto q
	}
	n = c
r:
	c = n
	g = h
	goto b
s:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+152)))
	D = C&65343 | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+152)) = uint16(D)
	d = d - 20
	goto c
h:
	switch k {
	case 0, 1:
	case 2:
		goto t
	case 3, 4, 5:
		goto s
	case 6:
		goto m
	case 7:
		goto p
	case 8:
		goto j
	default:
		i = c
		goto d
	}
e:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+152)))
	B = A | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+152)) = uint16(B)
	goto i
t:
	x = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if x == 0 {
		goto e
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+152)))
	z = y & 65471
	*(*uint16)(unsafe.Add(a, uint32(l0)+152)) = uint16(z)
	goto e
q:
	n = l
	goto r
n:
	p = o
	goto o
k:
	b = *(*int32)(unsafe.Add(a, uint32(f)+72))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(F) <= uint32(b) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+348))
	if uint32(G) <= uint32(b) {
		goto u
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+352))
	if uint32(b) < uint32(I) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	*(*int32)(unsafe.Add(a, uint32(e)+336)) = b
a:
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = 0
	goto l
f:
	K = *(*int32)(unsafe.Add(a, uint32(e)+528))
	if K != 0 {
		goto v
	}
	if b == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[82]))
	if N != 0 {
		goto w
	}
x:
	V = *(*int32)(unsafe.Add(a, _consts[83]))
	m.T0[V].(func(*base.Module, int32))(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto g
	}
	goto a
u:
	H = *(*int32)(unsafe.Add(a, uint32(e)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	*(*int32)(unsafe.Add(a, uint32(e)+344)) = b
	goto a
v:
	Fn19923(m, e, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto a
	}
g:
	return
w:
	O = *(*int32)(unsafe.Add(a, _consts[84]))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto g
	}
	R = 25704416
	S = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = S - P
	T = 25704452
	U = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = U - 1
	goto x
}
func Fn20270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, i, f, j, k, b, l, c, n, g, o, p, h, d, q, r int32
	var s, t, u, v, x, w int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	i = base.I32_extend8_s(e)
	if 0 <= i {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(e)
		return 1
	}
	f = int32(*(*int8)(unsafe.Add(a, uint32(l0)+1)))
	if 0 <= f {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(f)&255 | base.I64_extend_i32_u(i)&127<<7
		return 2
	}
	j = f & 255
	k = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	b = (k&127 | e<<14) & 2080895
	if 0 <= k {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(b | j<<7&16256)
		return 3
	}
	l = int32(*(*int8)(unsafe.Add(a, uint32(l0)+3)))
	c = (l&127 | j<<14) & 2080895
	if 0 <= l {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(c | b<<7)
		return 4
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	g = n | b<<14
	o = base.I32_extend8_s(n)
	if 0 <= o {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(g|c<<7) | base.I64_extend_i32_u(int32(uint32(b)>>18))<<32
		return 5
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(l0)+5)))
	h = p&255 | c<<14
	d = c | b<<7
	if 0 <= p {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(h|g<<7&266354560) | base.I64_extend_i32_u(int32(uint32(d)>>18))<<32
		return 6
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(l0)+6)))
	r = q&255 | g<<14
	if 0 <= q {
		s = 7
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(r&-266354561|h<<(uint(s)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(d)>>11))<<32
		return s
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(l0)+7)))
	u = t&255 | h<<14
	v = r & 2080895
	if 0 <= t {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(u&-266354561|v<<7) | base.I64_extend_i32_u(int32(uint32(d)>>4))<<32
		return 8
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	w = 15
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(u<<8&532709120|(x|v<<(uint(w)%32))) | base.I64_extend_i32_u(int32(uint32(o)>>3)&w|d<<4)<<32
	return 9
}
func Fn20343(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, O, e, t, u, j, P, v, c, b, Q, R, S, w, T, x int32
	var y, z, U, V, A, B, W, C, d, D, E, f, k, l, n, X int32
	var F, G, H, Y, I, Z, aa, g, h, J, o, ab, p, ac, K, ad int32
	var ae, af, ag, ah, ai, aj, L, q, ak, N, al, am, i int32
	var an, ao, r int64
	s = 0
	O = m.G0
	e = O - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l0
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t <= s {
		goto c
	}
	u = t
	j = s
e:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = P + j
	c = *(*int32)(unsafe.Add(a, uint32(v+48)))
	if c != 0 {
		goto f
	}
g:
	C = u - 1
	if C != 0 {
		u = C
		j = j + 56
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < 2 {
		goto c
	}
	D = 2
	E = 4
	f = d
	k = d<<1 - D
	l = d<<(uint(D)%32) - E
	n = d<<3 - E
h:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = base.I32_div_s(X, int32(2))
	if F < f {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = Y + n
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	aa = *(*int32)(unsafe.Add(a, uint32(I-4)))
	g = Z
	h = aa
j:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = J + h*56
	ab = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if ab == 0 {
		q = g
		goto d
	}
	p = J + g*56
	ac = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if ac == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(o)+32))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+20))
	af = *(*int32)(unsafe.Add(a, uint32(p)+32))
	ag = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(K)+40))
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, K, e+12, ad, ae, af, ag)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai <= 0 {
		goto l
	}
	L = g
m:
	q = L
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(ak+l))) = q
	N = 2
	if uint32(N) < uint32(f) {
		f = f - 1
		k = k - N
		l = l - 4
		n = n - 8
		goto h
	}
c:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+23)))
	i = am
b:
	m.G0 = e + 16
	return i
f:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = Fn20343(m, b, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if w != 0 {
		i = w
		goto b
	}
	an = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x != 0 {
		goto n
	}
	y = b - -64
	z = Fn20401(m, R, y)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	if z != 0 {
		i = z
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	A = V
	r = 0
o:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = an + r
	B = Fn20402(m, v)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if B != 0 {
		i = B
		goto b
	}
	goto g
a:
	return 0
n:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+72))
	A = x
	r = ao
	goto o
i:
	G = 1
	H = k - F<<(uint(G)%32)
	g = H + G
	h = H
	goto j
k:
	q = h
	goto d
l:
	L = h
	goto m
}
func Fn20365(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, c, I, J, s, K, L, t, N, k, u, O, l, v, n, P int32
	var d, f, g, w, Q, x, R, h, b, S, T, U, y, z, V, W int32
	var A, X, B, o, C, Y, D, E, p, Z, aa, q, F, r, e, ab int32
	var i, ac, ad, ae, G, j int32
	H = m.G0
	c = H - 16
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+48)))
	t = Fn20364(m, s, K, l1, 0, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if t != 0 {
		j = t
		goto b
	}
	k = I + J
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+48)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = *(*int32)(unsafe.Add(a, uint32(u+O)))
	v = 8
	n = *(*int32)(unsafe.Add(a, uint32(s)+52))
	P = *(*int32)(unsafe.Add(a, uint32(n)+40))
	d = int32(uint32((l^base.I32_rotr(l, int32(16)))&-16711936)>>(uint(v)%32)) ^ base.I32_rotr(l, v)
	f = u
	g = P - 4
d:
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	Q = *(*int32)(unsafe.Add(a, uint32(w)+220))
	x = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, d, c+12, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if x != 0 {
		j = x
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = *(*int32)(unsafe.Add(a, uint32(h)+8))
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if S == d {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	if d == 1 {
		goto f
	}
	y = 0
g:
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(y)
	z = h
h:
	V = *(*int32)(unsafe.Add(a, uint32(z)+32))
	if V == 1 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 82563
	*(*int32)(unsafe.Add(a, uint32(c))) = 8646157
	A = 11
	Fn19918(m, A, 9006668, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	q = A
	F = d
	r = g
k:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if e == 0 {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if ab&32 != 0 {
		goto l
	}
	Fn19977(m, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	if q != 0 {
		j = q
		goto b
	}
	G = f + r
	if G < k {
		d = F
		f = G
		g = r
		goto d
	}
	j = 0
b:
	m.G0 = c + 16
	return j
a:
	return 0
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	z = T
	goto h
f:
	y = 100
	goto g
m:
	if uint32(f+g) < uint32(k) {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	D = Y
	E = d
	p = k - f
o:
	Z = Fn20364(m, b, D+4, l1, f, p)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	q = Z
	F = E
	r = p
	goto k
i:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if W == 0 {
		goto m
	}
	goto j
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o = *(*int32)(unsafe.Add(a, uint32(B)))
	C = 8
	D = B
	E = int32(uint32((o^base.I32_rotr(o, int32(16)))&-16711936)>>(uint(C)%32)) ^ base.I32_rotr(o, C)
	p = g
	goto o
l:
	i = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+144))
	*(*int32)(unsafe.Add(a, uint32(i)+144)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(i)+128))
	*(*int32)(unsafe.Add(a, uint32(i)+128)) = ad - 1
	goto c
}
func Fn20478(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, d, k, e, g, c, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, h, D, E, b, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, i, Y, Z int32
	var j, aa int32
	_, _, _, _ = x, z, R, T
	f = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == f {
		goto d
	}
	k = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	if 0 < k {
		goto i
	}
	b = d
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(F) <= uint32(b) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(G) <= uint32(b) {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(I) {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
b:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if X != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if i == 0 {
		goto f
	}
	Fn20133(m, l0, i)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if Z != 0 {
		goto d
	}
	j = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+34)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = j
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if aa != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 0
d:
	return
i:
	e = d
	g = f
l:
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto c
	}
	if l0 == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(l) <= uint32(c) {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(n) <= uint32(c) {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(c) < uint32(p) {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
c:
	h = g + 1
	D = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	if h < D {
		e = e + 12
		g = h
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = E
	goto j
g:
	t = *(*int32)(unsafe.Add(a, _consts[82]))
	if t != 0 {
		goto n
	}
o:
	B = *(*int32)(unsafe.Add(a, _consts[83]))
	m.T0[B].(func(*base.Module, int32))(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if r == 0 {
		goto g
	}
	Fn19923(m, l0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	goto c
a:
	return
n:
	u = *(*int32)(unsafe.Add(a, _consts[84]))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 25704416
	y = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = y - v
	z = 25704452
	A = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = A - 1
	goto o
e:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if K != 0 {
		goto p
	}
	if b == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[82]))
	if N != 0 {
		goto q
	}
r:
	V = *(*int32)(unsafe.Add(a, _consts[83]))
	m.T0[V].(func(*base.Module, int32))(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto b
p:
	Fn19923(m, l0, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
q:
	O = *(*int32)(unsafe.Add(a, _consts[84]))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 25704416
	S = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = S - P
	T = 25704452
	U = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = U - 1
	goto r
}
func Fn20540(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, d, f, b, e, o, g, h, j, p, q, r, k, s, t, u int32
	var v, i, w, x, y, z, l, A, B, c, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T int32
	_, _ = O, Q
	n = m.G0
	d = n - 32
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == 0 {
		goto c
	}
	if l2 != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	Fn19984(m, l0, 8569940, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	m.G0 = d + 32
	return
j:
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = Fn20580(m, b, x, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l != 0 {
		goto k
	}
l:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == 0 {
		goto b
	}
	if b == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(C) <= uint32(c) {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(D) <= uint32(c) {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(c) < uint32(F) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	Fn19984(m, l0, 8569959, d+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
n:
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u == 0 {
		goto g
	}
	i = 8797144
	goto d
h:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = l2
o:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	g = 0
p:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g+o))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g+f))))
	if h == j {
		goto q
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[88]))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[88]))))
	if q != r {
		goto r
	}
s:
	g = g + 1
	goto p
r:
	k = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if k != 0 {
		e = k
		goto o
	}
	goto i
q:
	if h != 0 {
		goto s
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p == 0 {
		goto n
	}
	i = 8797219
	goto d
a:
	return
g:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if v != 0 {
		goto j
	}
	i = 8665428
	goto d
k:
	A = Fn20580(m, b, l, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = A
	goto l
e:
	J = *(*int32)(unsafe.Add(a, _consts[82]))
	if J != 0 {
		goto t
	}
u:
	S = *(*int32)(unsafe.Add(a, _consts[83]))
	m.T0[S].(func(*base.Module, int32))(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if H == 0 {
		goto e
	}
	Fn19923(m, b, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	goto b
t:
	K = *(*int32)(unsafe.Add(a, _consts[84]))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 25704416
	P = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = P - L
	Q = 25704452
	R = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = R - 1
	goto u
}
func Fn20636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, F, h, G, H, t, f, I, u, v, j, J, K, L, w, k int32
	var x, i, l, N, y, z, O, P, e, Q, n, R, S, o, A, T int32
	var U, V, W, d, p, X, q, Y, B, C, Z, aa, ab, ac, D, ad int32
	var c int32
	var ae, af, ag, E, ah, ai, r, g int64
	var s float64
	_ = V
	b = 0
	F = m.G0
	h = F - 16
	m.G0 = h
	if l0 == b {
		c = b
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if G&8 != 0 {
		D = l0
		goto e
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch H - 157 {
	case 0:
		goto j
	default:
		c = b
	case 16:
		goto k
	case 17:
		B = l0
		goto f
	}
a:
	m.G0 = h + 16
	return c
e:
	ad = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	c = 1
	goto a
f:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aa = Fn20636(m, Z, h+12, C)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa == 0 {
		c = b
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0 - ac
	c = 1
	goto a
j:
	if l2 == 0 {
		c = b
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		c = b
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+34)))
	if K&128 != 0 {
		c = b
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+220))
	w = 1
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+32)))
	if 31 < k {
		goto l
	}
	x = w << (uint(k-w) % 32)
m:
	*(*int32)(unsafe.Add(a, uint32(j)+220)) = L | x
	i = 0
	l = *(*int32)(unsafe.Add(a, uint32(l2)+240))
	if l == i {
		d = i
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)+100))
	y = N + k*40
	z = y - 24
	O = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if O&1 != 0 {
		d = i
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	e = Fn19999(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if e == 0 {
		d = i
		goto d
	}
	n = y - 40
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if R&144 != 0 {
		goto n
	}
o:
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	ae = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(e))) = af
	A = o & -4097
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(A)
	if o&18 == 0 {
		goto g
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if T&32 != 0 {
		goto g
	}
	U = A | 16384
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(U)
	V = Fn20060(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
g:
	d = e
d:
	if d == 0 {
		c = b
		goto a
	}
	ag = int64(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if int64(1)<<(uint(ag)%64)&1347440720 == 0 {
		q = b
		goto h
	}
	E = 0
	p = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if p&36 != 0 {
		goto p
	}
	if p&8 != 0 {
		goto q
	}
	if p&18 == 0 {
		r = E
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if X == 0 {
		r = E
		goto i
	}
	ai = Fn19935(m, d)
	a = m.M
	r = ai
i:
	g = r
c:
	if 2147483647 < uint64(g) {
		q = b
		goto h
	}
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(g)
	q = 1
h:
	Fn20047(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	c = q
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == 0 {
		c = b
		goto a
	}
	f = t
r:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if I&8 != 0 {
		D = f
		goto e
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if u != 173 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if v != 0 {
		f = v
		goto r
	}
	c = b
	goto a
s:
	if u != 174 {
		c = b
		goto a
	}
	B = f
	goto f
l:
	x = -2147483648
	goto m
b:
	return 0
n:
	Fn19989(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto o
p:
	ah = *(*int64)(unsafe.Add(a, uint32(d)))
	g = ah
	goto c
q:
	s = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(s, float64(-9.223372036854775e+18)) != 0 {
		goto t
	}
	if base.F64_gt(s, float64(9.223372036854775e+18)) != 0 {
		goto u
	}
	g = base.I64_trunc_sat_f64_s(s)
	goto c
t:
	g = int64(-9223372036854775807 - 1)
	goto c
u:
	g = 9223372036854775807
	goto c
}
func Fn20732(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, s, t, u, v, w, e, x, f, y, z, A, g, B, C int32
	var D, E, h, F, G, i, H, I, j, k, l, J, K, L, N, n int32
	var O, P, o, p, Q, q, R, S, r, T, c int32
	_, _, _, _, _, _ = y, B, F, H, K, O
	b = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d&b != 0 {
		c = b
		goto a
	}
	if d&2 != 0 {
		goto g
	}
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch t - 43 {
	case 0, 1:
		goto i
	case 2, 3, 8, 9, 115, 129, 132, 134:
		c = b
		goto a
	default:
	case 6:
		goto j
	case 7:
		goto k
	case 10, 11, 12, 13, 14, 15:
		goto l
	case 125:
		goto m
	}
d:
	c = 0
a:
	return c
g:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if s != 0 {
		c = b
		goto a
	}
	goto h
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Q != 168 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if q == 0 {
		goto e
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q)+43)))
	if R == 1 {
		c = b
		goto a
	}
e:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if S != 168 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(o)+44))
	if r == 0 {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(r)+43)))
	if T == 1 {
		c = b
		goto a
	}
	goto d
j:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != 0 {
		goto n
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if k == 0 {
		goto c
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	if J != 0 {
		goto c
	}
	K = Fn20528(m, l0, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	if N == 0 {
		goto c
	}
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(n)
	if l == n {
		goto c
	}
	O = Fn20528(m, l0, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
c:
	return 1
k:
	if d&4096 != 0 {
		c = b
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E <= 0 {
		c = b
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h == 0 {
		c = b
		goto a
	}
	F = Fn20528(m, l0, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	return 1
i:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e == 0 {
		c = b
		goto a
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	if x != 0 {
		c = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	y = Fn20528(m, l0, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	if A == 0 {
		c = b
		goto a
	}
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(g)
	if f == g {
		c = b
		goto a
	}
	B = Fn20528(m, l0, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	return 1
m:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if u != v {
		c = b
		goto a
	}
	w = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(w)
	return 2
b:
	return 0
n:
	H = Fn20528(m, l0, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn21001(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, r, e, f, s, t, u, v, b, w, x, y, z, g, A int32
	var B, C, D, c, E, F, G, H, I, J, K, L, N, O, P, h int32
	var i, Q, j, R, S, T, U, k, V, W, d, X, Y, Z, aa int32
	var ab, l, ac, ad, n, o, ae, af int64
	_, _ = I, K
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(r)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(f)+16)))
	if 0 <= s {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b = v
f:
	if b != 0 {
		goto g
	}
	if e&16 != 0 {
		goto h
	}
	Fn20062(m, l0, 9007578, 2, 1, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = 74
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(X)
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	Z = Y | 2048
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(Z)
b:
	aa = m.G0
	m.G0 = aa + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = Fn20083(m, l0, 0)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		b = t
		goto f
	}
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	ab = *(*int64)(unsafe.Add(a, uint32(b)+8))
	l = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(ab) <= uint64(l+2) {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = 93
	*(*uint16)(unsafe.Add(a, uint32(x+base.I32_wrap_i64(l)))) = uint16(y)
	ac = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac + 2
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if z != 0 {
		goto k
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+16))
	n = ad - 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	if e&16 != 0 {
		goto l
	}
	h = base.I32_wrap_i64(n)
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l1 != 0 {
		goto m
	}
	Fn20062(m, l0, i, h, 1, -1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if U != 0 {
		goto c
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af - 1
	goto c
i:
	Fn20444(m, b, 9007719, 2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto j
k:
	g = 0
	Fn20469(m, b, g, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
l:
	Fn20474(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l1 != 0 {
		goto n
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if P != 0 {
		goto b
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae - 1
	goto b
n:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = D - 8
	o = *(*int64)(unsafe.Add(a, uint32(c)))
	if 2 <= uint64(o) {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, _consts[82]))
	if E != 0 {
		goto p
	}
q:
	N = *(*int32)(unsafe.Add(a, _consts[83]))
	m.T0[N].(func(*base.Module, int32))(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
o:
	*(*int64)(unsafe.Add(a, uint32(c))) = o - 1
	goto b
p:
	F = *(*int32)(unsafe.Add(a, _consts[84]))
	G = m.T0[F].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 25704416
	J = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = J - G
	K = 25704452
	L = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = L - 1
	goto q
m:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if Q != 0 {
		goto r
	}
	j = 14053
s:
	Fn20062(m, l0, i, h, 1, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(S)
	goto c
r:
	j = -1
	goto s
h:
	k = 0
	Fn20062(m, l0, 23788271, 1, k, k)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn21037(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, f, o, p, z, A, B, C, D, b, h, k, E, F, q, G int32
	var H, I, c, g, r, s, J, K, L, N, O, d, i, l, P, Q int32
	var t, R, S, T, e, U, V, W, u, X, Y, j, Z, aa, v, w int32
	var x, ab int32
	var y, ac, ad int64
	n = 0
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	p = 514
	if o&p != p {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if z != 1 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b = f
	h = A
e:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if k&2 == 0 {
		goto f
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if E != 1 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = F
b:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	s = 514
	if r&s != s {
		goto g
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if J != 1 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = g
	i = K
h:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if l&2 == 0 {
		goto i
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if P != 1 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = Q
c:
	if h != 0 {
		goto k
	}
l:
	Fn20062(m, l0, i, e, 1, -1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return
d:
	if o&1 != 0 {
		b = f
		h = n
		goto e
	}
	B = Fn19937(m, f, 1)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = *(*int32)(unsafe.Add(a, uint32(l2)))
		b = D
		h = B
		goto e
	}
a:
	return
f:
	if k&16 != 0 {
		goto m
	}
	if k&1 != 0 {
		c = 0
		goto b
	}
	H = Fn20054(m, b, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = H
	goto b
m:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k&1024 == 0 {
		c = q
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	c = G + q
	goto b
g:
	if r&1 != 0 {
		d = g
		i = n
		goto h
	}
	L = Fn19937(m, g, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d = O
	i = L
	goto h
i:
	if l&16 != 0 {
		goto n
	}
	if l&1 != 0 {
		e = 0
		goto c
	}
	S = Fn20054(m, d, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = S
	goto c
n:
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l&1024 == 0 {
		e = t
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	e = R + t
	goto c
o:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = Fn19928(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto p
	}
q:
	Fn20064(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return
k:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if U != 0 {
		goto o
	}
	goto l
r:
	ac = *(*int64)(unsafe.Add(a, uint32(u)+64))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(u)+56))
	*(*int64)(unsafe.Add(a, uint32(j))) = ad
	v = j + 16
	if c != 0 {
		goto s
	}
t:
	w = v + c
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(x)
	if i == x {
		goto j
	}
	if e == 0 {
		goto j
	}
	base.MemoryCopy(m, w+1, i, e)
j:
	Fn20062(m, l0, j, base.I32_wrap_i64(y), 0, 14052)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return
p:
	y = base.I64_extend_i32_s(c) + base.I64_extend_i32_s(e) + 17
	j = Fn19930(m, y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if j != 0 {
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, v, h, c)
	goto t
}
func Fn21152(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, i, j, k, f, l, b, n, c, o, g, p, q, h, d, r int32
	var s, t, u, v, w, y, x int32
	e = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	if 0 <= e {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(e) & 255
		return 1
	}
	i = 255
	j = e & i
	k = int32(*(*int8)(unsafe.Add(a, uint32(l0)+1)))
	f = k & i
	if 0 <= k {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(j<<7&16256 | f)
		return 2
	}
	l = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	b = (l&127 | j<<14) & 2080895
	if 0 <= l {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(b | f<<7&16256)
		return 3
	}
	n = int32(*(*int8)(unsafe.Add(a, uint32(l0)+3)))
	c = (f<<14 | n&127) & 2080895
	if 0 <= n {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(c | b<<7)
		return 4
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	g = o | b<<14
	p = base.I32_extend8_s(o)
	if 0 <= p {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(g|c<<7) | base.I64_extend_i32_u(int32(uint32(b)>>18))<<32
		return 5
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(l0)+5)))
	h = q&255 | c<<14
	d = c | b<<7
	if 0 <= q {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(h|g<<7&266354560) | base.I64_extend_i32_u(int32(uint32(d)>>18))<<32
		return 6
	}
	r = int32(*(*int8)(unsafe.Add(a, uint32(l0)+6)))
	s = r&255 | g<<14
	if 0 <= r {
		t = 7
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(s&-266354561|h<<(uint(t)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(d)>>11))<<32
		return t
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(l0)+7)))
	v = u&255 | h<<14
	w = s & 2080895
	if 0 <= u {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(v&-266354561|w<<7) | base.I64_extend_i32_u(int32(uint32(d)>>4))<<32
		return 8
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	x = 15
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(v<<8&532709120|(y|w<<(uint(x)%32))) | base.I64_extend_i32_u(int32(uint32(p)>>3)&x|d<<4)<<32
	return 9
}
func Fn21160(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var l, C, g, D, d, h, n, E, F, G, H, q, I, i, r, s int32
	var J, K, L, N, O, j, k, t, u, P, Q, v, o, w, R, S int32
	var c, x, T, U, b, V, y, z, W, A, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, p, aj, e, f, ak, B int32
	_, _ = ac, ae
	l = 0
	C = m.G0
	g = C - 16
	m.G0 = g
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if D == l {
		goto f
	}
	B = l
g:
	m.G0 = g + 16
	return B
f:
	d = l0 + 52
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	n = Fn20142(m, h, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if n == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	F = Fn20134(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if H != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = F
c:
	if n != 4 {
		goto i
	}
	q = 0
j:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	i = q
	r = base.B2i32(I == 0)
k:
	if i != 0 {
		j = i
		goto d
	}
	if r == 0 {
		j = i
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	K = *(*int32)(unsafe.Add(a, uint32(s)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = Fn20111(m, J, K, L, 8723715, l1, 0, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = N
d:
	k = 0
	switch j {
	case 0:
		goto l
	case 1:
		goto m
	default:
		e = k
		f = j
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = f
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = ak + 1
	B = e
	goto g
h:
	i = l
	r = 1
	goto k
a:
	return 0
i:
	q = n
	goto j
l:
	v = 0
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == v {
		c = v
		goto e
	}
	w = 0
	R = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if R == w {
		c = w
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	c = S
e:
	x = 7
	T = Fn19928(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		e = k
		f = x
		goto b
	}
	b = Fn19930(m, base.I64_extend_i32_s(c)+36)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if b == 0 {
		e = k
		f = x
		goto b
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	z = b + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	A = Fn20136(m, W, z, c, y, 14065)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if A != 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(ai+c))) = uint8(p)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(aj+c+1))) = uint8(p)
	e = b
	f = p
	goto b
m:
	t = 267
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(g))) = l1
	Fn21098(m, u, 9282223, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = k
	f = t
	goto b
n:
	Y = *(*int32)(unsafe.Add(a, _consts[82]))
	if Y != 0 {
		goto o
	}
p:
	ag = *(*int32)(unsafe.Add(a, _consts[83]))
	m.T0[ag].(func(*base.Module, int32))(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = 0
	f = A
	goto b
o:
	Z = *(*int32)(unsafe.Add(a, _consts[84]))
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = 25704416
	ad = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = ad - aa
	ae = 25704452
	af = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = af - 1
	goto p
}
func Fn21161(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, a2, b, V, W, X, k, Y, B, a3, a4, i, l, C, c, q int32
	var Z, r, a5, aa, ab, ac, ad, d, D, ae, af, ag, E, ah, n, ai int32
	var s, aj, F, ak, al, G, t, am, an, ao, ap, aq, ar, a6, as, e int32
	var a7, u, v, j, f, H, at, au, av, I, aw, o, ax, w, ay, J int32
	var az, aA, K, x, aB, aC, aD, aE, aF, aG, a8, aH, g, aI, aJ, a9 int32
	var ba, aK, L, bb, aL, N, aM, y, bc, z, bd, h, be, bf, bg, aN int32
	var aO, aP, O, aQ, bh, aR, P, bi, bj, bk, A, aS, Q, aT, aU, aV int32
	var bl, bm, R, S, T, aW, aX, bn, p int32
	var aY, aZ, bo, bp, bq, a0, a1 int64
	U = 0
	a2 = m.G0
	b = a2 - 16
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if W < X {
		goto j
	}
	k = X
k:
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	Y = base.I32_wrap_i64(aY)
	if k <= Y {
		y = U
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(V)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+68))
	i = Y
	l = U
	C = 0
	aZ = aY
l:
	c = i + B
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Z = base.I32_extend8_s(q)
	if base.B2i32(a4 != 1) == 0 {
		goto m
	}
	if 0 <= Z {
		u = q
		v = 1
		goto e
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	ac = ab & 255
	if 0 <= ab {
		goto n
	}
	ad = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if 0 <= ad {
		goto o
	}
	d = b + 8
	D = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= D {
		goto p
	}
	ae = 255
	af = D & ae
	ag = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	E = ag & ae
	if 0 <= ag {
		goto q
	}
	ah = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	n = (ah&127 | af<<14) & 2080895
	if 0 <= ah {
		goto r
	}
	ai = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	s = (E<<14 | ai&127) & 2080895
	if 0 <= ai {
		goto s
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	F = aj | n<<14
	ak = base.I32_extend8_s(aj)
	if 0 <= ak {
		goto t
	}
	al = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	G = al&255 | s<<14
	t = s | n<<7
	if 0 <= al {
		goto u
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	an = am&255 | F<<14
	if 0 <= am {
		goto v
	}
	ap = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	aq = ap&255 | G<<14
	ar = an & 2080895
	if 0 <= ap {
		goto w
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	as = 15
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(aq<<8&532709120|(a6|ar<<(uint(as)%32))) | base.I64_extend_i32_u(int32(uint32(ak)>>3)&as|t<<4)<<32
	e = 9
a:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = a7 & 2147483647
	v = e
e:
	j = i + v + int32(uint32(u)>>1)
f:
	if k <= j {
		y = l
		goto d
	}
	f = j + B
	H = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 <= H {
		goto x
	}
	at = 255
	au = H & at
	av = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	I = av & at
	if 0 <= av {
		goto y
	}
	aw = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	o = (aw&127 | au<<14) & 2080895
	if 0 <= aw {
		goto z
	}
	ax = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	w = (I<<14 | ax&127) & 2080895
	if 0 <= ax {
		goto A
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	J = ay | o<<14
	az = base.I32_extend8_s(ay)
	if 0 <= az {
		goto B
	}
	aA = int32(*(*int8)(unsafe.Add(a, uint32(f)+5)))
	K = aA&255 | w<<14
	x = w | o<<7
	if 0 <= aA {
		goto C
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(f)+6)))
	aC = aB&255 | J<<14
	if 0 <= aB {
		goto D
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(f)+7)))
	aF = aE&255 | K<<14
	aG = aC & 2080895
	if 0 <= aE {
		goto E
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	aH = 15
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(aF<<8&532709120|(a8|aG<<(uint(aH)%32))) | base.I64_extend_i32_u(int32(uint32(az)>>3)&aH|x<<4)<<32
	g = 9
b:
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	bp = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = bo + bp
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if l < aJ {
		goto F
	}
	a9 = Fn19928(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto g
	}
	if a9 == 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	y = l
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = y
	bc = m.G0
	z = bc - 16
	m.G0 = z
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if bd == 0 {
		goto I
	}
J:
	m.G0 = z + 16
	m.G0 = b + 16
	return
j:
	k = W
	goto k
K:
	y = aM
	goto d
m:
	if Z != 0 {
		j = i
		goto f
	}
	r = i + 1
	if k <= r {
		goto L
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(r+B))))
	if a5 != 0 {
		goto M
	}
	aa = i + 2
N:
	j = aa
	goto f
L:
	j = r
	goto f
M:
	aa = r
	goto N
n:
	u = q<<7&16256 | ac
	v = 2
	goto e
o:
	u = ac<<7&16256 | q<<14&2080768 | ad
	v = 3
	goto e
p:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(D) & 255
	e = 1
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(af<<7&16256 | E)
	e = 2
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(n | E<<7&16256)
	e = 3
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(s | n<<7)
	e = 4
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(F|s<<7) | base.I64_extend_i32_u(int32(uint32(n)>>18))<<32
	e = 5
	goto a
u:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(G|F<<7&266354560) | base.I64_extend_i32_u(int32(uint32(t)>>18))<<32
	e = 6
	goto a
v:
	ao = 7
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(an&-266354561|G<<(uint(ao)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(t)>>11))<<32
	e = ao
	goto a
w:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(aq&-266354561|ar<<7) | base.I64_extend_i32_u(int32(uint32(t)>>4))<<32
	e = 8
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(H) & 255
	g = 1
	goto b
y:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(au<<7&16256 | I)
	g = 2
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(o | I<<7&16256)
	g = 3
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(w | o<<7)
	g = 4
	goto b
B:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(J|w<<7) | base.I64_extend_i32_u(int32(uint32(o)>>18))<<32
	g = 5
	goto b
C:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(K|J<<7&266354560) | base.I64_extend_i32_u(int32(uint32(x)>>18))<<32
	g = 6
	goto b
D:
	aD = 7
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(aC&-266354561|K<<(uint(aD)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(x)>>11))<<32
	g = aD
	goto b
E:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(aF&-266354561|aG<<7) | base.I64_extend_i32_u(int32(uint32(x)>>4))<<32
	g = 8
	goto b
F:
	aL = aI
	a0 = aZ
O:
	N = j + g
	a1 = base.I64_extend_i32_s(N)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = a1
	*(*uint32)(unsafe.Add(a, uint32(aL+C))) = uint32(a0)
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	aM = l + 1
	if N < k {
		i = N
		l = aM
		C = C + 4
		aZ = a1
		goto l
	}
	goto K
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = aK
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = L
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	aL = L
	a0 = bq
	goto O
g:
	return
G:
	aK = aJ + 8
	L = Fn19932(m, aI, base.I64_extend_i32_s(aK)<<2)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto g
	}
	if L != 0 {
		goto P
	}
	goto H
I:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+68))
	if bf == 1 {
		goto Q
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	A = bk + h
	aS = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	Q = aS & 255
	if 0 <= aS {
		goto R
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(A)+1)))
	aU = aT & 255
	if 0 <= aT {
		goto S
	}
	aV = int32(*(*int8)(unsafe.Add(a, uint32(A)+2)))
	if 0 <= aV {
		goto T
	}
	bl = Fn21152(m, A, z+8)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(z)+8))
	R = bl
	S = bm & 2147483647
h:
	T = S
	aW = R + h
U:
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = int32(uint32(T) >> (uint(aX) % 32))
	bn = T & aX
	*(*uint8)(unsafe.Add(a, uint32(l1)+100)) = uint8(bn)
	p = aW
c:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_extend_i32_s(p)
	goto J
Q:
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+100)) = uint8(bg)
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = 1
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if aN < aP {
		goto V
	}
	O = aP
W:
	if O <= h {
		goto X
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+h))))
	if bh != 0 {
		goto Y
	}
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+100)) = uint8(aR)
	P = h + aR
	if O <= P {
		goto i
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(P+aQ))))
	if bi != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = 1
	p = h + 2
	goto c
V:
	O = aN
	goto W
X:
	p = h
	goto c
Y:
	p = h
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = 0
	p = P
	goto c
R:
	T = Q
	aW = h + 1
	goto U
S:
	R = 2
	S = Q<<7&16256 | aU
	goto h
T:
	R = 3
	S = aU<<7&16256 | Q<<14&2080768 | aV
	goto h
}
func Fn21203(m *base.Module, l0 int32, l1 int64, l2 int64) {
	a := m.M
	var t, e, u, c, l, v, d, w, x, y, z, n, o, A, p, B int32
	var C, D, E, F, G, H, I, J, K, L, N, i, O, P, f, Q int32
	var R, S, q, T, U, g, V, W, X, Y, Z, aa, b, j, ab, r int32
	var ac, k, ad, ae, af, ag, ah, h int32
	var ai, aj, s int64
	_, _, _ = F, H, Z
	t = m.G0
	e = t - 16
	m.G0 = e
	u = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if u != 0 {
		goto b
	}
	c = l0 + 60
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l == 0 {
		goto g
	}
	i = l
h:
	O = Fn20092(m, i, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+100))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if Q&144 != 0 {
		goto i
	}
	S = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(S)
	*(*int64)(unsafe.Add(a, uint32(f))) = l1
d:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	T = Fn20092(m, q, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(q)+100))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+57)))
	if V&144 != 0 {
		goto j
	}
	X = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+56)) = uint16(X)
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = l2
e:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = Fn19972(m, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 0 < aj {
		goto l
	}
m:
	r = Fn19982(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(ad)
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	ae = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(ae)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	if r == k {
		goto n
	}
f:
	ag = Fn19983(m, j, r)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	h = ag
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = h
b:
	m.G0 = e + 16
	return
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = ai
	d = Fn19948(m, 9139440, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if x == 0 {
		goto o
	}
	if d == 0 {
		goto b
	}
p:
	B = *(*int32)(unsafe.Add(a, _consts[82]))
	if B != 0 {
		goto q
	}
r:
	J = *(*int32)(unsafe.Add(a, _consts[83]))
	m.T0[J].(func(*base.Module, int32))(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if L != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	i = N
	goto h
a:
	return
o:
	if d == 0 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	n = 0
	o = Fn19971(m, z, d, -1, 133, n, c, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if o == 1 {
		goto t
	}
	p = o
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = p
	goto p
s:
	h = 7
	goto c
t:
	p = 11
	goto u
q:
	C = *(*int32)(unsafe.Add(a, _consts[84]))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 25704416
	G = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = G - D
	H = 25704452
	I = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = I - 1
	goto r
i:
	Fn19987(m, f, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
j:
	Fn19987(m, g+40, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto e
k:
	h = 0
	goto c
l:
	Fn19981(m, j, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto m
n:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if af == 0 {
		h = 0
		goto c
	}
	goto f
	goto f
}
func Fn21205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, x, c, e, d, i, q, j, y, r, z, A, B, k, C, D int32
	var s, t, E, F, G, H, I, J, K, b, L, N, O, P, l, Q int32
	var g, n, R, u, S, T, U int32
	var f, V, W, h, X, o, Y, v, w int64
	p = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	if l3 == p {
		goto b
	}
	e = l4 - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = i
	if e == 0 {
		goto b
	}
	q = e + i
	j = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if uint32(q) <= uint32(j) {
		goto g
	}
	if j != 0 {
		goto h
	}
	r = 64
i:
	f = base.I64_extend_i32_s(r)
j:
	if uint64(f) < uint64(base.I64_extend_i32_u(q)) {
		f = f << 1
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	A = Fn19928(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto c
	}
	k = Fn19932(m, z, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
	*(*uint32)(unsafe.Add(a, uint32(d)+28)) = uint32(f)
	D = *(*int32)(unsafe.Add(a, uint32(d)+24))
	s = D
	t = k
k:
	if e != 0 {
		goto l
	}
m:
	E = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = E + e
b:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	H = Fn21158(m, F, G, c+12, c)
	a = m.M
	if H == 0 {
		goto d
	}
n:
	m.G0 = c + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	goto b
g:
	y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	s = i
	t = y
	goto k
h:
	r = j
	goto i
a:
	return
l:
	base.MemoryCopy(m, s+t, l3+1, e)
	goto m
d:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if I != 0 {
		goto e
	}
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int64)(unsafe.Add(a, uint32(c)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int64)(unsafe.Add(a, uint32(b)+8))
	X = *(*int64)(unsafe.Add(a, uint32(b)))
	if h != X {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = Fn19928(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto f
	}
	if h == 0 {
		goto p
	}
	o = h << 1
q:
	l = Fn19932(m, N, o*24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if l == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	Y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	g = l
	v = Y
r:
	n = 24
	*(*int64)(unsafe.Add(a, uint32(g+base.I32_wrap_i64(v)*n))) = V
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g+R*n)+8)) = W
	w = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w + 1
	u = g + base.I32_wrap_i64(w)*n
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = K
e:
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	U = Fn21158(m, S, T, c+12, c)
	a = m.M
	if U == 0 {
		goto d
	}
	goto n
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	goto e
o:
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = L
	v = h
	goto r
p:
	o = 64
	goto q
}
func Fn21432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, b, Z, aa, e, w, ab, ac, x, ad, ae, af, y, f, ag, z int32
	var A, B, C, D, ah, g, ai, aj, ak, al, E, am, j, F, G, H int32
	var an, I, J, K, ao, ap, o, L, N, aq, p, q, O, ar, P, r int32
	var h, as, Q, s, at, R, au, S, T, U, av, aw, V, ax, ay, t int32
	var c, u, az, aA, v, aB, aC, W, d, k, aD, aE, X, aF, aG, aH int32
	var aI, aJ, l, i, aK, aL, n int32
	Y = m.G0
	b = Y - 128
	m.G0 = b
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if Z&1 != 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	x = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, w, l1, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if x != 0 {
		n = x
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ae != 1 {
		n = 0
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	switch af {
	case 0:
		goto i
	case 1:
		goto f
	default:
	}
j:
	Fn21972(m, e+4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	l = 0
	i = base.B2i32(aJ == 2)
d:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(i)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	aL = aK&254 | i
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(aL)
	n = l
c:
	m.G0 = b + 128
	return n
h:
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aa)
	n = 0
	goto c
a:
	return 0
l:
	l = v
	i = 0
	goto d
f:
	c = e + 4
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	goto j
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	z = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if z != 0 {
		g = z
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if A != 0 {
		g = A
		goto b
	}
	if ag == 1 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if C != 0 {
		g = C
		goto b
	}
	D = 12
p:
	ah = *(*int32)(unsafe.Add(a, uint32(D+f)))
	g = ah
b:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+22)))
	if ai&1 != 0 {
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = Fn21383(m, al, l1, b+27, b+28)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if E != 0 {
		l = E
		i = 0
		goto d
	}
	j = l1 + 780
	F = 60
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j)+62)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[89]))))
	J = I & F
	K = *(*int32)(unsafe.Add(a, uint32(H+J<<2)))
	if K == G {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+8))
	o = J
	L = K
	N = G
s:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(o+ao))))
	if aq == F {
		r = L
		goto g
	}
	p = 0
	q = (o + 1) & I
	O = *(*int32)(unsafe.Add(a, uint32(H+q<<2)))
	if O == p {
		r = p
		goto g
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(q+ap))))
	P = N + 1
	if uint32(P&255) <= uint32(ar) {
		o = q
		L = O
		N = P
		goto s
	}
	r = p
g:
	h = r
t:
	if h != 0 {
		goto u
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	S = b + 74
	T = au
	U = b + 28
v:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+122)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	if T&1 != 0 {
		goto w
	}
	V = 9179199
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	ax = Fn22171(m, y+4, 9351752, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	t = ax
y:
	if t != 0 {
		l = t
		i = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto f
o:
	B = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if B != 0 {
		g = B
		goto b
	}
	D = 20
	goto p
q:
	aj = Fn22169(m, y+4, 9352053, 15)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	t = aj
	goto y
r:
	h = 0
	goto t
u:
	as = m.G0
	Q = 16
	s = as - Q
	m.G0 = s
	at = Fn22176(m, 1, h, s+12)
	a = m.M
	m.G0 = s + Q
	R = base.B2i32(0 < at) ^ 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(R)
	S = h
	T = R
	U = h
	goto v
w:
	V = 9168094
	goto x
m:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	v = Fn21373(m, az, l1, aA, u, b+28)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if v != 81 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	W = 0
A:
	d = u - W
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(k) < uint32(d) {
		goto e
	}
	if d == k {
		goto e
	}
	if d == 0 {
		goto B
	}
	if d != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(aF+d))) = uint8(aG)
e:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aH != 0 {
		goto k
	}
	goto n
z:
	if v != 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	W = aC
	goto A
B:
	if k != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto e
E:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(aE)
	goto F
C:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, X, X+(k-d), d)
	goto D
}
func Fn21475(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, h, l, H, r, s, b, n, I, J, K, t, L, u, N, v int32
	var O, w, x, y, P, e, Q, z, i, A, R, S, T, U, d, c int32
	var B, j, o, C, V, D, W, X, Y, E, g, Z, F, aa, ab, ac int32
	var ad, f, ae, af, p, ag, ah, k int32
	var q int64
	G = m.G0
	h = G - 16
	m.G0 = h
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l == 0 {
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if H&32 == 0 {
		goto d
	}
	b = l + 56
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if n == 0 {
		goto f
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if I&32 == 0 {
		goto f
	}
	Fn21497(m, n, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
f:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	t = 1
	L = K | t
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(L)
	u = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	N = Fn28022(m, u)
	a = m.M
	v = Fn21551(m, b, u, N+t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if v != 0 {
		d = v
		goto g
	}
	w = 27
	x = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	y = Fn28022(m, x)
	a = m.M
	P = *(*int32)(unsafe.Add(a, _consts[90]))
	e = m.T0[P].(func(*base.Module, int32, int32) int32)(m, 1, y+24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if e == 0 {
		f = w
		goto b
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	i = y + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	A = e + 20
	if i != 0 {
		goto j
	}
k:
	R = Fn21549(m, b, A, i, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		d = e
		goto g
	}
	T = *(*int32)(unsafe.Add(a, _consts[91]))
	m.T0[T].(func(*base.Module, int32))(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = w
b:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	af = ae & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(af)
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == 0 {
		k = f
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if ag&32 == 0 {
		k = f
		goto c
	}
	Fn21499(m, p, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	k = f
c:
	m.G0 = h + 16
	return k
l:
	k = 2
	goto c
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if r != 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s == 0 {
		goto l
	}
	b = s + 368
	goto e
m:
	b = r + 368
	goto e
a:
	return 0
g:
	c = l1 + 68
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B == 0 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = j + 12
	if j != 0 {
		goto o
	}
	C = d
p:
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	if j != 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = c
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	*(*int32)(unsafe.Add(a, uint32(l1)+440)) = X | 8388608
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q + 1
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	E = Y + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	g = 0
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if Z&8 == g {
		f = g
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if F != 0 {
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, _consts[92]))
	if ac <= 0 {
		f = g
		goto b
	}
s:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(h))) = q
	Fn21522(m, l0, 8521229, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = g
	goto b
j:
	base.MemoryCopy(m, A, x, i)
	goto k
n:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	goto h
o:
	C = o
	goto p
i:
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	goto i
q:
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if D == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = c
	goto i
r:
	aa = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if aa <= 0 {
		f = g
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[92]))
	if 0 < ab {
		goto s
	}
	f = g
	goto b
}
func Fn21644(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, x, e, o, y, z, d, A, B, C, D, p, E, k, F, G int32
	var b, H, I, q, J, K, r, g, s, L, h, N, t, O, u, i int32
	var l, n, P, Q, R, S, T, U, V, v, W, X, Y, w, c int32
	var j, Z int64
	f = 0
	x = m.G0
	e = x - 144
	m.G0 = e
	if l0 == f {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto f
	}
g:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = j
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = A & -5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l0
	if l1 == d {
		c = d
		goto b
	}
	B = Fn12073(m, l1, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		c = 26
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[93]))
	p = m.T0[D].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	k = 27
	if p == 0 {
		c = k
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = -1
	F = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if F&61440 == 32768 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 14693
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 14694
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	G = *(*int32)(unsafe.Add(a, _consts[93]))
	b = m.T0[G].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if b == 0 {
		c = k
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[93]))
	q = 9226930
	if b == 0 {
		l = q
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if J == 0 {
		l = q
		goto d
	}
	K = Fn28022(m, b)
	a = m.M
	r = K - 1
	if r == 0 {
		i = f
		goto c
	}
	g = r
j:
	s = b + g
	L = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if L != 47 {
		goto k
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(O)
	u = g - 1
	if u != 0 {
		g = u
		goto j
	}
	i = f
c:
	l = b + i
d:
	n = m.T0[I].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[91]))
	m.T0[Q].(func(*base.Module, int32))(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if n == 0 {
		c = k
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	T = *(*int32)(unsafe.Add(a, _consts[91]))
	m.T0[T].(func(*base.Module, int32))(m, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	V = *(*int32)(unsafe.Add(a, _consts[93]))
	v = m.T0[V].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = v
	X = *(*int32)(unsafe.Add(a, _consts[91]))
	m.T0[X].(func(*base.Module, int32))(m, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if v != 0 {
		goto l
	}
	w = 27
m:
	c = w
b:
	m.G0 = e + 144
	return c
e:
	c = 43
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.T0[o].(func(*base.Module, int32))(m, y)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto g
	}
a:
	return 0
h:
	Z = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 14692
	goto i
k:
	h = g
n:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b+h-1))))
	if N == 47 {
		goto o
	}
	t = h - 1
	if t != 0 {
		h = t
		goto n
	}
	i = f
	goto c
o:
	i = h
	goto c
l:
	w = 0
	goto m
}
func Fn22125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, x, c, b, y, h, g, i, z, A, j, B, C, D, E, F int32
	var k, l, f, n, G, H, o, p, q, r, I, e, J, K, L, N int32
	var O, P, Q, R, S, s, T, t, U, V, W, X, Y, u, Z, v int32
	var aa, ab, d int32
	var ac, ad, ae, af int64
	w = 0
	x = m.G0
	c = x - 48
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(w)
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if y == 1 {
		goto g
	}
h:
	r = Fn22120(m, l0, l1, l4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if r != 0 {
		d = r
		goto a
	}
	e = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if J != 1 {
		d = e
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if K&8 != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L != 25521180 {
		goto e
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ad
	Fn21768(m, l1, 6, c+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	P = O | 8
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(P)
e:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	switch Q - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		d = e
	}
a:
	m.G0 = c + 48
	return d
g:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	if l3 != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 2
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(b+68)))
	if l == k {
		goto m
	}
	f = l
	n = k
n:
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = G + n - H
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if p != 0 {
		f = p
		n = o
		goto n
	}
	q = o
o:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	goto h
k:
	h = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if uint32(l3) < uint32(h) {
		goto p
	}
	g = h
q:
	i = Fn21344(m, b+68, l2, g, c+44)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if A&8 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if j != 0 {
		goto r
	}
s:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if D <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	E = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	Fn21519(m, l1, l0, 8428376, c+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
c:
	if i != 0 {
		d = i
		goto a
	}
	goto l
p:
	g = l3
	goto q
b:
	return 0
r:
	B = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if B <= 0 {
		goto c
	}
	goto s
m:
	q = 0
	goto o
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	u = 10
	if Y&u != u {
		goto t
	}
u:
	if l1 == 0 {
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if Z&8 == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if v != 0 {
		goto v
	}
f:
	Fn21517(m, l1, 9225511, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	d = e
	goto a
i:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	s = 10
	if S&s != s {
		goto w
	}
x:
	if l1 == 0 {
		d = e
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if T&8 == 0 {
		d = e
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if t != 0 {
		goto y
	}
z:
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	Fn21517(m, l1, 9225466, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	d = e
	goto a
w:
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(b)+104)))
	*(*int64)(unsafe.Add(a, uint32(l1)+1312)) = ae
	goto x
y:
	U = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if U <= 0 {
		d = e
		goto a
	}
	goto z
t:
	af = int64(*(*uint32)(unsafe.Add(a, uint32(b)+104)))
	*(*int64)(unsafe.Add(a, uint32(l1)+1312)) = 0 - af
	goto u
v:
	aa = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aa <= 0 {
		goto d
	}
	goto f
	goto f
}
func Fn22502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, N, O, P, r, f, h, c, b, s, d, t, u, i, Q, v int32
	var R, S, w, T, U, x, V, W, y, X, l, z, n, A, Y, B int32
	var Z, C, aa, o, D, E, F, e, j, G, ab, g, ac, ad, p, ae int32
	var af, ag, H, I, J, q, K, ah, ai, aj, L, ak int32
	k = 0
	N = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	P = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if P != 0 {
		goto c
	}
	r = 3
d:
	f = N << (uint(r) % 32)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if h <= 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = f<<1 - c
	if b <= 0 {
		goto a
	}
	s = h & 3
	if 4 <= uint32(h) {
		goto e
	}
	z = k
f:
	n = l2 + z<<2
	A = s
g:
	if b != 0 {
		goto h
	}
i:
	C = A - 1
	if C != 0 {
		n = n + 4
		A = C
		goto g
	}
a:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aa <= 0 {
		goto b
	}
	if f == 0 {
		goto b
	}
	o = 0
j:
	D = o << 2
	E = *(*int32)(unsafe.Add(a, uint32(l2+D)))
	F = *(*int32)(unsafe.Add(a, uint32(l3+D)))
	if f != 1 {
		goto k
	}
	q = E
	K = F
l:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	aj = int32(uint32(ah+ai) >> 1)
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aj)
m:
	L = o + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if L < ak {
		o = L
		goto j
	}
b:
	return
c:
	r = k
	goto d
e:
	d = l2
	t = k
n:
	u = 0
	i = base.B2i32(b == u)
	if i == u {
		goto o
	}
p:
	if i == 0 {
		goto q
	}
r:
	if i == 0 {
		goto s
	}
t:
	if i == 0 {
		goto u
	}
v:
	l = t + 4
	if h&2147483644 != l {
		d = d + 16
		t = l
		goto n
	}
	if s == 0 {
		goto a
	}
	z = l
	goto f
o:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	v = Q + c
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v-1))))
	base.MemoryFill(m, v, R, b)
	goto p
q:
	S = *(*int32)(unsafe.Add(a, uint32(d+4)))
	w = S + c
	T = int32(*(*uint8)(unsafe.Add(a, uint32(w-1))))
	base.MemoryFill(m, w, T, b)
	goto r
s:
	U = *(*int32)(unsafe.Add(a, uint32(d+8)))
	x = U + c
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x-1))))
	base.MemoryFill(m, x, V, b)
	goto t
u:
	W = *(*int32)(unsafe.Add(a, uint32(d+12)))
	y = W + c
	X = int32(*(*uint8)(unsafe.Add(a, uint32(y-1))))
	base.MemoryFill(m, y, X, b)
	goto v
h:
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	B = Y + c
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(B-1))))
	base.MemoryFill(m, B, Z, b)
	goto i
k:
	e = E
	j = F
	G = f & -2
w:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	g = 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e+g))))
	ad = int32(uint32(ab+ac) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ad)
	p = 2
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e+p))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	ag = int32(uint32(ae+af+g) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(j+g))) = uint8(ag)
	H = j + p
	I = e + 4
	J = G - p
	if J != 0 {
		e = I
		j = H
		G = J
		goto w
	}
	if f&1 == 0 {
		goto m
	}
	q = I
	K = H
	goto l
}
func Fn22508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, V, W, X, s, e, t, u, g, h, v, w, i, x, Y, j int32
	var c, k, y, z, A, B, C, D, E, F, b, G, l, H, I, J int32
	var n, K, L, N, d, f, O, Z, o, aa, p, ab, P, ac, ad, ae int32
	var Q, R, S, q, T, af, ag, ah, U int32
	r = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if X != 0 {
		goto c
	}
	s = 3
d:
	e = V << (uint(s) % 32)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if t <= 0 {
		goto a
	}
	u = e << 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = u - g
	if h <= 0 {
		goto a
	}
	v = h & 7
	w = g - u
	i = r
e:
	x = 2
	Y = *(*int32)(unsafe.Add(a, uint32(l2+i<<(uint(x)%32))))
	j = Y + g<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(j-x))))
	if v != 0 {
		goto f
	}
	E = j
	F = h
g:
	if base.B2i32(4294967288 < uint32(w)) == 0 {
		goto h
	}
i:
	I = i + 1
	if I != t {
		i = I
		goto e
	}
a:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if J <= 0 {
		goto b
	}
	if e == 0 {
		goto b
	}
	n = 0
j:
	K = n << 2
	L = *(*int32)(unsafe.Add(a, uint32(l2+K)))
	N = *(*int32)(unsafe.Add(a, uint32(l3+K)))
	if e != 1 {
		goto k
	}
	q = L
	T = N
l:
	af = int32(*(*int16)(unsafe.Add(a, uint32(q))))
	ag = int32(*(*int16)(unsafe.Add(a, uint32(q)+2)))
	ah = int32(uint32(af+ag) >> 1)
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(ah)
m:
	U = n + 1
	if U != J {
		n = U
		goto j
	}
b:
	return
c:
	s = r
	goto d
f:
	k = j
	y = w
	z = v
n:
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(c)
	A = 1
	B = y + A
	C = k + 2
	D = z - A
	if D != 0 {
		k = C
		y = B
		z = D
		goto n
	}
	E = C
	F = 0 - B
	goto g
h:
	b = E
	G = F + 8
o:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(c)
	l = 8
	*(*uint16)(unsafe.Add(a, uint32(b+l))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+4))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+2))) = uint16(c)
	H = G - l
	if l < H {
		b = b + 16
		G = H
		goto o
	}
	goto i
k:
	d = L
	f = N
	O = e & -2
p:
	Z = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	o = 2
	aa = int32(*(*int16)(unsafe.Add(a, uint32(d+o))))
	p = 1
	ab = int32(uint32(Z+aa) >> (uint(p) % 32))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ab)
	P = 4
	ac = int32(*(*int16)(unsafe.Add(a, uint32(d+P))))
	ad = int32(*(*int16)(unsafe.Add(a, uint32(d+6))))
	ae = int32(uint32(ac+ad+p) >> (uint(p) % 32))
	*(*uint16)(unsafe.Add(a, uint32(f+o))) = uint16(ae)
	Q = f + P
	R = d + 8
	S = O - o
	if S != 0 {
		d = R
		f = Q
		O = S
		goto p
	}
	if e&1 == 0 {
		goto m
	}
	q = R
	T = Q
	goto l
}
func Fn22513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, V, W, X, s, e, t, u, g, h, v, w, i, x, Y, j int32
	var c, k, y, z, A, B, C, D, E, F, b, G, l, H, I, J int32
	var n, K, L, N, d, f, O, Z, o, aa, p, ab, P, ac, ad, ae int32
	var Q, R, S, q, T, af, ag, ah, U int32
	r = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if X != 0 {
		goto c
	}
	s = 3
d:
	e = V << (uint(s) % 32)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if t <= 0 {
		goto a
	}
	u = e << 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = u - g
	if h <= 0 {
		goto a
	}
	v = h & 7
	w = g - u
	i = r
e:
	x = 2
	Y = *(*int32)(unsafe.Add(a, uint32(l2+i<<(uint(x)%32))))
	j = Y + g<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(j-x))))
	if v != 0 {
		goto f
	}
	E = j
	F = h
g:
	if base.B2i32(4294967288 < uint32(w)) == 0 {
		goto h
	}
i:
	I = i + 1
	if I != t {
		i = I
		goto e
	}
a:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if J <= 0 {
		goto b
	}
	if e == 0 {
		goto b
	}
	n = 0
j:
	K = n << 2
	L = *(*int32)(unsafe.Add(a, uint32(l2+K)))
	N = *(*int32)(unsafe.Add(a, uint32(l3+K)))
	if e != 1 {
		goto k
	}
	q = L
	T = N
l:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(q)+2)))
	ah = int32(uint32(af+ag) >> 1)
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(ah)
m:
	U = n + 1
	if U != J {
		n = U
		goto j
	}
b:
	return
c:
	s = r
	goto d
f:
	k = j
	y = w
	z = v
n:
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(c)
	A = 1
	B = y + A
	C = k + 2
	D = z - A
	if D != 0 {
		k = C
		y = B
		z = D
		goto n
	}
	E = C
	F = 0 - B
	goto g
h:
	b = E
	G = F + 8
o:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(c)
	l = 8
	*(*uint16)(unsafe.Add(a, uint32(b+l))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+4))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+2))) = uint16(c)
	H = G - l
	if l < H {
		b = b + 16
		G = H
		goto o
	}
	goto i
k:
	d = L
	f = N
	O = e & -2
p:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	o = 2
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(d+o))))
	p = 1
	ab = int32(uint32(Z+aa) >> (uint(p) % 32))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ab)
	P = 4
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(d+P))))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(d+6))))
	ae = int32(uint32(ac+ad+p) >> (uint(p) % 32))
	*(*uint16)(unsafe.Add(a, uint32(f+o))) = uint16(ae)
	Q = f + P
	R = d + 8
	S = O - o
	if S != 0 {
		d = R
		f = Q
		O = S
		goto p
	}
	if e&1 == 0 {
		goto m
	}
	q = R
	T = Q
	goto l
}
func Fn22633(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, E, F, G, H, i, j, I, J, K, L, N, O, P, Q, b int32
	var e, k, R, l, S, T, U, n, V, W, X, Y, o, p, q, c int32
	var f, r, d, s, t, Z, u, aa, v, ab, ac, ad, w, ae, af, ag int32
	var g, x, ah, y, z, ai, aj, ak, A, al, am, B, an, C, D, ao int32
	h = 0
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < h {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+428))
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if j <= i {
		goto f
	}
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N != 0 {
		goto e
	}
	D = 0
h:
	ao = m.G0
	m.G0 = ao + 32
	return D
d:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < P {
		goto i
	}
j:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	B = am + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = B
	an = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if uint32(B) < uint32(an) {
		goto k
	}
	C = 4
l:
	D = C
	goto h
f:
	if i != j {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if uint32(J) < uint32(I) {
		goto c
	}
	goto g
b:
	return 0
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	b = Q
	e = h
m:
	k = e << 2
	R = *(*int32)(unsafe.Add(a, uint32(H+136+k)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+28))
	n = m.T0[U].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, R, l*S, l, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if uint32(W) < uint32(G-1) {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = base.I32_rem_u_s(Y, o)
	if p != 0 {
		goto o
	}
	q = o
p:
	c = q
q:
	if c <= 0 {
		goto a
	}
	f = l1 + k
	r = 0
	if c != 1 {
		goto r
	}
	x = r
s:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	y = ah << 1
	if y == 0 {
		goto a
	}
	z = x << 2
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = *(*int32)(unsafe.Add(a, uint32(z+ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(z+n)))
	base.MemoryCopy(m, aj, ak, y)
a:
	A = e + 1
	al = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if A < al {
		b = b + 84
		e = A
		goto m
	}
	goto j
n:
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = X
	goto q
o:
	q = p
	goto p
r:
	d = 4
	s = r
t:
	t = d + n
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	u = Z << 1
	if u != 0 {
		goto u
	}
v:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	w = ad << 1
	if w != 0 {
		goto w
	}
x:
	g = s + 2
	if c&2147483646 != g {
		d = d + 8
		s = g
		goto t
	}
	if c&1 == 0 {
		goto a
	}
	x = g
	goto s
u:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	v = 4
	ab = *(*int32)(unsafe.Add(a, uint32(aa+d-v)))
	ac = *(*int32)(unsafe.Add(a, uint32(t-v)))
	base.MemoryCopy(m, ab, ac, u)
	goto v
w:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+d)))
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	base.MemoryCopy(m, af, ag, w)
	goto x
k:
	C = 3
	goto l
}
func Fn22692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, V, q, W, r, X, s, t, c, g, u, v, w, x, y, z int32
	var b, h, k, l, A, Y, Z, d, B, aa, e, C, ab, n, ac, ad int32
	var D, ae, E, F, af, G, ag, H, ah, I, ai, o, aj, ak, al, J int32
	var K, L, N, O, f, P, Q, R, am, an, i, p, ao, S, T, ap int32
	var aq, ar, U, as, at, au, av, aw int32
	j = l2 << 2
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(j+V)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(W+j)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(X+j)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	u = *(*int32)(unsafe.Add(a, uint32(g)+52))
	v = *(*int32)(unsafe.Add(a, uint32(g)+48))
	w = *(*int32)(unsafe.Add(a, uint32(g)+44))
	x = *(*int32)(unsafe.Add(a, uint32(g)+40))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	z = int32(uint32(y) >> 1)
	if z != 0 {
		b = t
		h = s
		k = q
		l = r
		A = z
		for {
			Y = int32(*(*int16)(unsafe.Add(a, uint32(l))))
			Z = int32(*(*int16)(unsafe.Add(a, uint32(k))))
			d = 2
			B = Z << (uint(d) % 32)
			aa = *(*int32)(unsafe.Add(a, uint32(x+B)))
			e = 1
			C = c + aa<<(uint(e)%32)
			ab = int32(*(*int16)(unsafe.Add(a, uint32(h))))
			n = ab << (uint(e) % 32)
			ac = int32(*(*uint16)(unsafe.Add(a, uint32(C+n))))
			*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ac)
			ad = *(*int32)(unsafe.Add(a, uint32(B+v)))
			D = Y << (uint(d) % 32)
			ae = *(*int32)(unsafe.Add(a, uint32(u+D)))
			E = 16
			F = c + (ad+ae)>>(uint(E)%32)<<(uint(e)%32)
			af = int32(*(*uint16)(unsafe.Add(a, uint32(F+n))))
			*(*uint16)(unsafe.Add(a, uint32(b+d))) = uint16(af)
			G = 4
			ag = *(*int32)(unsafe.Add(a, uint32(D+w)))
			H = c + ag<<(uint(e)%32)
			ah = int32(*(*uint16)(unsafe.Add(a, uint32(H+n))))
			*(*uint16)(unsafe.Add(a, uint32(b+G))) = uint16(ah)
			I = 4095
			*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(I)
			ai = int32(*(*int16)(unsafe.Add(a, uint32(h+d))))
			o = ai << (uint(e) % 32)
			aj = int32(*(*uint16)(unsafe.Add(a, uint32(C+o))))
			*(*uint16)(unsafe.Add(a, uint32(b+8))) = uint16(aj)
			ak = int32(*(*uint16)(unsafe.Add(a, uint32(o+F))))
			*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(ak)
			al = int32(*(*uint16)(unsafe.Add(a, uint32(o+H))))
			*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(al)
			*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(I)
			J = h + G
			K = b + E
			L = k + d
			N = l + d
			O = A - e
			if O != 0 {
				b = K
				h = J
				k = L
				l = N
				A = O
				continue
			}
			break
			break
		}
		f = K
		P = J
		Q = L
		R = N
	} else {
		f = t
		P = s
		Q = q
		R = r
	}
	if y&1 != 0 {
		am = int32(*(*int16)(unsafe.Add(a, uint32(R))))
		an = int32(*(*int16)(unsafe.Add(a, uint32(P))))
		i = 1
		p = an << (uint(i) % 32)
		ao = int32(*(*int16)(unsafe.Add(a, uint32(Q))))
		S = 2
		T = ao << (uint(S) % 32)
		ap = *(*int32)(unsafe.Add(a, uint32(x+T)))
		aq = int32(*(*uint16)(unsafe.Add(a, uint32(p+(c+ap<<(uint(i)%32))))))
		*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aq)
		ar = *(*int32)(unsafe.Add(a, uint32(T+v)))
		U = am << (uint(S) % 32)
		as = *(*int32)(unsafe.Add(a, uint32(u+U)))
		at = int32(*(*uint16)(unsafe.Add(a, uint32(c+(ar+as)>>16<<(uint(i)%32)+p))))
		*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(at)
		au = *(*int32)(unsafe.Add(a, uint32(U+w)))
		av = int32(*(*uint16)(unsafe.Add(a, uint32(c+au<<(uint(i)%32)+p))))
		*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(av)
		aw = 4095
		*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(aw)
	} else {
	}
	return
}
func Fn22694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, V, q, W, r, X, s, t, c, g, u, v, w, x, y, z int32
	var b, h, k, l, A, Y, B, Z, d, C, aa, e, D, ab, n, ac int32
	var ad, E, ae, F, G, af, ag, H, ah, I, ai, o, aj, ak, al, J int32
	var K, L, N, O, f, P, Q, R, am, an, i, p, ao, S, T, ap int32
	var aq, ar, U, as, at, au, av, aw int32
	j = l2 << 2
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(j+V)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(W+j)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(X+j)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	u = *(*int32)(unsafe.Add(a, uint32(g)+52))
	v = *(*int32)(unsafe.Add(a, uint32(g)+48))
	w = *(*int32)(unsafe.Add(a, uint32(g)+44))
	x = *(*int32)(unsafe.Add(a, uint32(g)+40))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	z = int32(uint32(y) >> 1)
	if z != 0 {
		b = t
		h = s
		k = q
		l = r
		A = z
		for {
			Y = int32(*(*int16)(unsafe.Add(a, uint32(l))))
			B = 4
			Z = int32(*(*int16)(unsafe.Add(a, uint32(k))))
			d = 2
			C = Z << (uint(d) % 32)
			aa = *(*int32)(unsafe.Add(a, uint32(x+C)))
			e = 1
			D = c + aa<<(uint(e)%32)
			ab = int32(*(*int16)(unsafe.Add(a, uint32(h))))
			n = ab << (uint(e) % 32)
			ac = int32(*(*uint16)(unsafe.Add(a, uint32(D+n))))
			*(*uint16)(unsafe.Add(a, uint32(b+B))) = uint16(ac)
			ad = *(*int32)(unsafe.Add(a, uint32(C+v)))
			E = Y << (uint(d) % 32)
			ae = *(*int32)(unsafe.Add(a, uint32(u+E)))
			F = 16
			G = c + (ad+ae)>>(uint(F)%32)<<(uint(e)%32)
			af = int32(*(*uint16)(unsafe.Add(a, uint32(G+n))))
			*(*uint16)(unsafe.Add(a, uint32(b+d))) = uint16(af)
			ag = *(*int32)(unsafe.Add(a, uint32(E+w)))
			H = c + ag<<(uint(e)%32)
			ah = int32(*(*uint16)(unsafe.Add(a, uint32(H+n))))
			*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ah)
			I = 4095
			*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(I)
			ai = int32(*(*int16)(unsafe.Add(a, uint32(h+d))))
			o = ai << (uint(e) % 32)
			aj = int32(*(*uint16)(unsafe.Add(a, uint32(D+o))))
			*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(aj)
			ak = int32(*(*uint16)(unsafe.Add(a, uint32(o+G))))
			*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(ak)
			al = int32(*(*uint16)(unsafe.Add(a, uint32(o+H))))
			*(*uint16)(unsafe.Add(a, uint32(b+8))) = uint16(al)
			*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(I)
			J = h + B
			K = b + F
			L = k + d
			N = l + d
			O = A - e
			if O != 0 {
				b = K
				h = J
				k = L
				l = N
				A = O
				continue
			}
			break
			break
		}
		f = K
		P = J
		Q = L
		R = N
	} else {
		f = t
		P = s
		Q = q
		R = r
	}
	if y&1 != 0 {
		am = int32(*(*int16)(unsafe.Add(a, uint32(R))))
		an = int32(*(*int16)(unsafe.Add(a, uint32(P))))
		i = 1
		p = an << (uint(i) % 32)
		ao = int32(*(*int16)(unsafe.Add(a, uint32(Q))))
		S = 2
		T = ao << (uint(S) % 32)
		ap = *(*int32)(unsafe.Add(a, uint32(x+T)))
		aq = int32(*(*uint16)(unsafe.Add(a, uint32(p+(c+ap<<(uint(i)%32))))))
		*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aq)
		ar = *(*int32)(unsafe.Add(a, uint32(T+v)))
		U = am << (uint(S) % 32)
		as = *(*int32)(unsafe.Add(a, uint32(u+U)))
		at = int32(*(*uint16)(unsafe.Add(a, uint32(c+(ar+as)>>16<<(uint(i)%32)+p))))
		*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(at)
		au = *(*int32)(unsafe.Add(a, uint32(U+w)))
		av = int32(*(*uint16)(unsafe.Add(a, uint32(c+au<<(uint(i)%32)+p))))
		*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(av)
		aw = 4095
		*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(aw)
	} else {
	}
	return
}
func Fn22695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, V, q, W, r, X, s, t, c, g, u, v, w, x, y, z int32
	var b, h, k, l, A, Y, Z, d, B, aa, e, C, ab, n, ac, D int32
	var ad, E, ae, F, G, af, ag, H, ah, I, ai, o, aj, ak, al, J int32
	var K, L, N, O, f, P, Q, R, am, an, i, p, ao, S, T, ap int32
	var aq, ar, U, as, at, au, av, aw int32
	j = l2 << 2
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(j+V)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(W+j)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(X+j)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	u = *(*int32)(unsafe.Add(a, uint32(g)+52))
	v = *(*int32)(unsafe.Add(a, uint32(g)+48))
	w = *(*int32)(unsafe.Add(a, uint32(g)+44))
	x = *(*int32)(unsafe.Add(a, uint32(g)+40))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	z = int32(uint32(y) >> 1)
	if z != 0 {
		b = t
		h = s
		k = q
		l = r
		A = z
		for {
			Y = int32(*(*int16)(unsafe.Add(a, uint32(l))))
			Z = int32(*(*int16)(unsafe.Add(a, uint32(k))))
			d = 2
			B = Z << (uint(d) % 32)
			aa = *(*int32)(unsafe.Add(a, uint32(x+B)))
			e = 1
			C = c + aa<<(uint(e)%32)
			ab = int32(*(*int16)(unsafe.Add(a, uint32(h))))
			n = ab << (uint(e) % 32)
			ac = int32(*(*uint16)(unsafe.Add(a, uint32(C+n))))
			*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(ac)
			D = 4
			ad = *(*int32)(unsafe.Add(a, uint32(B+v)))
			E = Y << (uint(d) % 32)
			ae = *(*int32)(unsafe.Add(a, uint32(u+E)))
			F = 16
			G = c + (ad+ae)>>(uint(F)%32)<<(uint(e)%32)
			af = int32(*(*uint16)(unsafe.Add(a, uint32(G+n))))
			*(*uint16)(unsafe.Add(a, uint32(b+D))) = uint16(af)
			ag = *(*int32)(unsafe.Add(a, uint32(E+w)))
			H = c + ag<<(uint(e)%32)
			ah = int32(*(*uint16)(unsafe.Add(a, uint32(H+n))))
			*(*uint16)(unsafe.Add(a, uint32(b+d))) = uint16(ah)
			I = 4095
			*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(I)
			ai = int32(*(*int16)(unsafe.Add(a, uint32(h+d))))
			o = ai << (uint(e) % 32)
			aj = int32(*(*uint16)(unsafe.Add(a, uint32(C+o))))
			*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(aj)
			ak = int32(*(*uint16)(unsafe.Add(a, uint32(o+G))))
			*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(ak)
			al = int32(*(*uint16)(unsafe.Add(a, uint32(o+H))))
			*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(al)
			*(*uint16)(unsafe.Add(a, uint32(b+8))) = uint16(I)
			J = h + D
			K = b + F
			L = k + d
			N = l + d
			O = A - e
			if O != 0 {
				b = K
				h = J
				k = L
				l = N
				A = O
				continue
			}
			break
			break
		}
		f = K
		P = J
		Q = L
		R = N
	} else {
		f = t
		P = s
		Q = q
		R = r
	}
	if y&1 != 0 {
		am = int32(*(*int16)(unsafe.Add(a, uint32(R))))
		an = int32(*(*int16)(unsafe.Add(a, uint32(P))))
		i = 1
		p = an << (uint(i) % 32)
		ao = int32(*(*int16)(unsafe.Add(a, uint32(Q))))
		S = 2
		T = ao << (uint(S) % 32)
		ap = *(*int32)(unsafe.Add(a, uint32(x+T)))
		aq = int32(*(*uint16)(unsafe.Add(a, uint32(p+(c+ap<<(uint(i)%32))))))
		*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(aq)
		ar = *(*int32)(unsafe.Add(a, uint32(T+v)))
		U = am << (uint(S) % 32)
		as = *(*int32)(unsafe.Add(a, uint32(u+U)))
		at = int32(*(*uint16)(unsafe.Add(a, uint32(c+(ar+as)>>16<<(uint(i)%32)+p))))
		*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(at)
		au = *(*int32)(unsafe.Add(a, uint32(U+w)))
		av = int32(*(*uint16)(unsafe.Add(a, uint32(c+au<<(uint(i)%32)+p))))
		*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(av)
		aw = 4095
		*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aw)
	} else {
	}
	return
}
func Fn22696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, V, q, W, r, X, s, t, c, g, u, v, w, x, y, z int32
	var b, h, k, l, A, Y, d, Z, B, aa, e, C, ab, n, ac, D int32
	var ad, E, ae, F, G, af, ag, H, ah, I, ai, o, aj, ak, al, J int32
	var K, L, N, O, f, P, Q, R, am, an, i, p, ao, S, T, ap int32
	var aq, ar, U, as, at, au, av, aw int32
	j = l2 << 2
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(j+V)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(W+j)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(X+j)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	u = *(*int32)(unsafe.Add(a, uint32(g)+52))
	v = *(*int32)(unsafe.Add(a, uint32(g)+48))
	w = *(*int32)(unsafe.Add(a, uint32(g)+44))
	x = *(*int32)(unsafe.Add(a, uint32(g)+40))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	z = int32(uint32(y) >> 1)
	if z != 0 {
		b = t
		h = s
		k = q
		l = r
		A = z
		for {
			Y = int32(*(*int16)(unsafe.Add(a, uint32(l))))
			d = 2
			Z = int32(*(*int16)(unsafe.Add(a, uint32(k))))
			B = Z << (uint(d) % 32)
			aa = *(*int32)(unsafe.Add(a, uint32(x+B)))
			e = 1
			C = c + aa<<(uint(e)%32)
			ab = int32(*(*int16)(unsafe.Add(a, uint32(h))))
			n = ab << (uint(e) % 32)
			ac = int32(*(*uint16)(unsafe.Add(a, uint32(C+n))))
			*(*uint16)(unsafe.Add(a, uint32(b+d))) = uint16(ac)
			D = 4
			ad = *(*int32)(unsafe.Add(a, uint32(B+v)))
			E = Y << (uint(d) % 32)
			ae = *(*int32)(unsafe.Add(a, uint32(u+E)))
			F = 16
			G = c + (ad+ae)>>(uint(F)%32)<<(uint(e)%32)
			af = int32(*(*uint16)(unsafe.Add(a, uint32(G+n))))
			*(*uint16)(unsafe.Add(a, uint32(b+D))) = uint16(af)
			ag = *(*int32)(unsafe.Add(a, uint32(E+w)))
			H = c + ag<<(uint(e)%32)
			ah = int32(*(*uint16)(unsafe.Add(a, uint32(H+n))))
			*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(ah)
			I = 4095
			*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(I)
			ai = int32(*(*int16)(unsafe.Add(a, uint32(h+d))))
			o = ai << (uint(e) % 32)
			aj = int32(*(*uint16)(unsafe.Add(a, uint32(C+o))))
			*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(aj)
			ak = int32(*(*uint16)(unsafe.Add(a, uint32(o+G))))
			*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(ak)
			al = int32(*(*uint16)(unsafe.Add(a, uint32(o+H))))
			*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(al)
			*(*uint16)(unsafe.Add(a, uint32(b+8))) = uint16(I)
			J = h + D
			K = b + F
			L = k + d
			N = l + d
			O = A - e
			if O != 0 {
				b = K
				h = J
				k = L
				l = N
				A = O
				continue
			}
			break
			break
		}
		f = K
		P = J
		Q = L
		R = N
	} else {
		f = t
		P = s
		Q = q
		R = r
	}
	if y&1 != 0 {
		am = int32(*(*int16)(unsafe.Add(a, uint32(R))))
		an = int32(*(*int16)(unsafe.Add(a, uint32(P))))
		i = 1
		p = an << (uint(i) % 32)
		ao = int32(*(*int16)(unsafe.Add(a, uint32(Q))))
		S = 2
		T = ao << (uint(S) % 32)
		ap = *(*int32)(unsafe.Add(a, uint32(x+T)))
		aq = int32(*(*uint16)(unsafe.Add(a, uint32(p+(c+ap<<(uint(i)%32))))))
		*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(aq)
		ar = *(*int32)(unsafe.Add(a, uint32(T+v)))
		U = am << (uint(S) % 32)
		as = *(*int32)(unsafe.Add(a, uint32(u+U)))
		at = int32(*(*uint16)(unsafe.Add(a, uint32(c+(ar+as)>>16<<(uint(i)%32)+p))))
		*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(at)
		au = *(*int32)(unsafe.Add(a, uint32(U+w)))
		av = int32(*(*uint16)(unsafe.Add(a, uint32(c+au<<(uint(i)%32)+p))))
		*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(av)
		aw = 4095
		*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aw)
	} else {
	}
	return
}
func Fn22798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, c, f, i, q, S, T, r, s, t, U, u, v, j, w int32
	var x, V, y, g, z, W, k, X, A, Y, l, B, C, d, n, h int32
	var D, Z, aa, e, ab, ac, ad, E, F, ae, G, af, H, ag, ah, ai int32
	var I, J, K, L, o, N, O, aj, ak, al, am, an, P, Q, R int32
	p = 0
	if l3 <= p {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if f <= 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	j = p
d:
	w = j << 2
	x = l2 + w
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	if b != 0 {
		goto e
	}
f:
	y = *(*int32)(unsafe.Add(a, uint32(c)+52))
	g = 0
g:
	z = g << 2
	W = *(*int32)(unsafe.Add(a, uint32(c+56+z)))
	k = W + y<<6
	X = *(*int32)(unsafe.Add(a, uint32(w+l1)))
	A = X + g
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = *(*int32)(unsafe.Add(a, uint32(Y+z)))
	B = *(*int32)(unsafe.Add(a, uint32(x)))
	C = 0
	if b != 1 {
		goto h
	}
	o = B
	N = A
	O = C
i:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	al = *(*int32)(unsafe.Add(a, uint32(k+O<<2)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(ak+(l+al)))))
	an = aj + am
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(an)
j:
	P = g + 1
	if P != f {
		g = P
		goto g
	}
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = (y + Q) & 15
	R = j + Q
	if R != l3 {
		j = R
		goto d
	}
a:
	return
b:
	i = l2
	q = l3
k:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if b != 0 {
		goto l
	}
m:
	T = *(*int32)(unsafe.Add(a, uint32(c)+52))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = (T + r) & 15
	s = q - r
	if s != 0 {
		i = i + 4
		q = s
		goto k
	}
	goto a
l:
	base.MemoryFill(m, S, int32(0), b)
	goto m
c:
	t = l3
n:
	U = *(*int32)(unsafe.Add(a, uint32(c)+52))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = (U + u) & 15
	v = t - u
	if v != 0 {
		t = v
		goto n
	}
	goto a
e:
	base.MemoryFill(m, V, int32(0), b)
	goto f
h:
	d = B
	n = A
	h = C
	D = b & -2
o:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	e = 2
	ab = *(*int32)(unsafe.Add(a, uint32(k+h<<(uint(e)%32))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aa+(l+ab)))))
	ad = Z + ac
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ad)
	E = 1
	F = d + E
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	G = n + f
	af = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	H = 15
	ag = *(*int32)(unsafe.Add(a, uint32(k+(h+E)&H<<(uint(e)%32))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(af+(l+ag)))))
	ai = ae + ah
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ai)
	I = d + e
	J = (h + e) & H
	K = G + f
	L = D - e
	if L != 0 {
		d = I
		n = K
		h = J
		D = L
		goto o
	}
	if b&1 == 0 {
		goto j
	}
	o = I
	N = K
	O = J
	goto i
}
func Fn23143(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, B, b, C, p, D, q, r, k, c, E, s, F, t, G, H int32
	var I, J, K, e, L, u, v, w, h, x, N, O, P, f, Q, R int32
	var S, T, y, U, z, i, V, W, X, A, Y, l, Z, aa, ab, n int32
	var ac, ad, ae, af, ag, ah, o, ai, aj, g, ak, al, am, an, ao, ap int32
	var j int32
	_, _, _, _, _ = aa, ai, ak, am, ao
	d = 0
	B = m.G0
	b = B - 320
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if C == d {
		j = d
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if p < 0 {
		j = d
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if q < 0 {
		goto f
	}
	r = q >> 5
g:
	if r <= p {
		j = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 23951088
	k = b + 316
	c = Fn24057(m, b+104)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	t = *(*int32)(unsafe.Add(a, uint32(F)+996))
	if t != 0 {
		f = t
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+156))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = Fn24050(m, G+8, J, 1, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if e == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	h = *(*int32)(unsafe.Add(a, uint32(w)+996))
	if h != 0 {
		goto i
	}
	x = e
j:
	*(*int32)(unsafe.Add(a, uint32(w)+996)) = x
	if h == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	m.T0[O].(func(*base.Module, int32))(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = h
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if 0 < Q {
		g = d
		goto b
	}
	Fn24054(m, f, l1, s, c, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if 0 < S {
		g = d
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+68))
	y = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)+64))
	z = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if base.B2i32(T&256 == y)&base.B2i32(y < U) != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = z + s
	g = d
b:
	ak = Fn26714(m, c+136)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn26714(m, c+72)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn23597(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	j = g
c:
	m.G0 = b + 320
	return j
f:
	r = D
	goto g
a:
	return 0
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	v = *(*int32)(unsafe.Add(a, uint32(u)+996))
	*(*int32)(unsafe.Add(a, uint32(u)+996)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 7
	f = v
	goto d
i:
	x = h
	goto j
k:
	f = e
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = z
	i = Fn23241(m, b+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn24061(m, c, i, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	A = Fn25472(m, 112)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if A == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c + 200
	n = Fn23027(m, A, i, b+4, k)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if ae <= 0 {
		o = n
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	m.T0[ag].(func(*base.Module, int32))(m, n)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	o = 0
e:
	ai = Fn23248(m, i)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	g = o
	goto b
m:
	l = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if l < Z {
		o = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 7
	aa = Fn23248(m, i)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = l
	goto b
}
func Fn23716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aj, b, ak, al, B, C, D, E, o, am, an, ao, p, F, G, H int32
	var I, J, ap, q, aq, r, s, t, K, L, N, O, P, ar, u, as int32
	var v, at, w, Q, R, S, T, U, au, x, av, y, e, z, V, W int32
	var X, Y, Z, aw, A, ax, f, ay, az, aA, aa, ab, ac, h, ad, aB int32
	var aC, aD, aE, aF, g, ae, aG, i, aH, aI, aJ, aK, aL, j, af, aM int32
	var aN, aO, aP, aQ, aR, aS, k, ag, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, ah, c, a2, l, a3, a4, a5, a6, a7, d, n, ai, a8, a9, ba int32
	var bb, bc, bd int32
	_, _, _, _, _ = aE, aK, aP, aR, aW
	aj = m.G0
	b = aj - 112
	m.G0 = b
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch ak {
	case 0:
		D = 9357320
		goto c
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = Fn26851(m, 8473587, E, l3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < an {
		goto t
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(l2)+10)))
	if p == -1 {
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if F != 0 {
		goto v
	}
	I = -1
	if p < 0 {
		q = I
		goto e
	}
	J = int32(*(*int16)(unsafe.Add(a, uint32(l2)+8)))
	if J < 0 {
		q = I
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[94])))
	q = ap + J
e:
	aq = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[95])))
	r = aq
f:
	s = Fn28022(m, r)
	a = m.M
	if s < 8 {
		goto g
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(l2)+10)))
	if t == -1 {
		goto w
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if K != 0 {
		goto x
	}
	O = -1
	if t < 0 {
		u = O
		goto h
	}
	P = int32(*(*int16)(unsafe.Add(a, uint32(l2)+8)))
	if P < 0 {
		u = O
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[94])))
	u = ar + P
h:
	as = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[95])))
	v = as
i:
	at = Fn28015(m, v+s-7, 8643740)
	a = m.M
	if at != 0 {
		goto g
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(l2)+10)))
	if w == -1 {
		goto y
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if Q != 0 {
		goto z
	}
	T = -1
	if w < 0 {
		x = T
		goto j
	}
	U = int32(*(*int16)(unsafe.Add(a, uint32(l2)+8)))
	if U < 0 {
		x = T
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[94])))
	x = au + U
j:
	av = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[95])))
	y = av
k:
	aa = s - 7
	ab = y
A:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 65
	h = b + 48
	ad = 9213881
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	aB = Fn28022(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aE = Fn25464(m, b+56, aC, aD, l3)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	g = b + 40
	ae = int32(*(*int8)(unsafe.Add(a, uint32(l2)+10)))
	if ae == -1 {
		goto B
	}
	aG = *(*int32)(unsafe.Add(a, uint32(ae<<2)+uint32(_consts[96])))
	i = aG
C:
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	if i == 0 {
		goto D
	}
	aH = Fn28022(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aH
E:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = Fn25464(m, b+56, aI, aJ, l3)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	j = b + 32
	af = 9216739
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	aM = Fn28022(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aP = Fn25464(m, b+56, aN, aO, l3)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = Fn25464(m, b+56, ab, aa, l3)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	k = b + 24
	ag = 8615637
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	aT = Fn28022(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aW = Fn25464(m, b+56, aU, aV, l3)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a0 = Fn26852(m, o, aZ, b+16, b+20)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ah <= 0 {
		goto F
	}
	a9 = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(a9)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
G:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if ba == 0 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn25474(m, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
l:
	if o != 0 {
		goto H
	}
m:
	m.G0 = b + 112
	return
c:
	E = D
	goto d
r:
	D = l1 + 19
	goto c
s:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	B = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if B != 0 {
		goto I
	}
	C = 9357320
J:
	E = C
	goto d
I:
	C = B
	goto J
a:
	return
t:
	ao = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	goto l
g:
	e = b + 56
	z = int32(*(*int8)(unsafe.Add(a, uint32(l2)+10)))
	if z == -1 {
		goto K
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if V != 0 {
		goto L
	}
	Y = -1
	if z < 0 {
		A = Y
		goto n
	}
	Z = int32(*(*int16)(unsafe.Add(a, uint32(l2)+8)))
	if Z < 0 {
		A = Y
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[94])))
	A = aw + Z
n:
	ax = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[95])))
	f = ax
o:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f == 0 {
		goto M
	}
	ay = Fn28022(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ay
N:
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = az
	ab = aA
	goto A
u:
	r = 9357320
	goto f
v:
	G = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if G != 0 {
		goto O
	}
	H = 9357320
P:
	r = H
	goto f
O:
	H = G
	goto P
w:
	v = 9357320
	goto i
x:
	L = *(*int32)(unsafe.Add(a, uint32(K)+52))
	if L != 0 {
		goto Q
	}
	N = 9357320
R:
	v = N
	goto i
Q:
	N = L
	goto R
y:
	y = 9357320
	goto k
z:
	R = *(*int32)(unsafe.Add(a, uint32(Q)+52))
	if R != 0 {
		goto S
	}
	S = 9357320
T:
	y = S
	goto k
S:
	S = R
	goto T
K:
	f = 9357320
	goto o
L:
	W = *(*int32)(unsafe.Add(a, uint32(V)+52))
	if W != 0 {
		goto U
	}
	X = 9357320
V:
	f = X
	goto o
U:
	X = W
	goto V
M:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto N
B:
	i = 9357320
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a2 = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	l = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if l == 0 {
		goto W
	}
	if c < -1 {
		goto b
	}
	if 0&base.B2i32(c == -1) != 0 {
		goto b
	}
	if c == -1 {
		goto X
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(l+c<<1))))
	if a4 != 0 {
		goto b
	}
	d = c
	n = 8
p:
	if d <= 1023 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	ai = n | -32
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 1
q:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a8
	goto G
W:
	a3 = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(a3)
	goto q
X:
	if c != -1 {
		d = c
		n = 8
		goto p
	}
	a6 = Fn26959(m, l)
	a = m.M
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	d = a6
	n = a7
	goto p
b:
	a5 = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(a5)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto q
Y:
	ai = n&31 | d<<5
	goto Z
H:
	Fn26834(m, o)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn24414(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	a := m.M
	var h, d, n, b, i, A, o, p, q, e, r, B, j, C, k, s int32
	var c, l, D, t, u, v, f, w, g, E, F, G, x int32
	var y, H, I, J, z, K, L, N int64
	if l1 == 0 {
		goto e
	}
	if l1 == 4311744768 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[98])))
	if d == 0 {
		goto g
	}
	y = l1 & -49153
	n = base.I32_div_s(d, int32(2))
	H = *(*int64)(unsafe.Add(a, uint32(h+n<<3)))
	if y == H {
		e = n
		goto a
	}
	b = n
	i = 0
	A = d
	I = H
h:
	if uint64(y) < uint64(I) {
		goto i
	}
	if b == i {
		goto j
	}
	o = b
	p = A
k:
	q = base.I32_div_s(o+p, int32(2))
	J = *(*int64)(unsafe.Add(a, uint32(h+q<<3)))
	if y != J {
		b = q
		i = o
		A = p
		I = J
		goto h
	}
	e = q
a:
	r = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(B+e<<(uint(r)%32)))))
	if j == r {
		x = r
		goto d
	}
	if 4095 < uint32(j) {
		goto l
	}
	C = 0
m:
	k = C | j
	if l2 == 0 {
		goto n
	}
	if d == 0 {
		goto o
	}
	z = l2 & -49153
	s = base.I32_div_s(d, int32(2))
	K = *(*int64)(unsafe.Add(a, uint32(h+s<<3)))
	if z == K {
		f = s
		goto b
	}
	c = s
	l = 0
	D = d
	L = K
p:
	if uint64(z) < uint64(L) {
		goto q
	}
	if c == l {
		goto r
	}
	t = c
	u = D
s:
	v = base.I32_div_s(t+u, int32(2))
	N = *(*int64)(unsafe.Add(a, uint32(h+v<<3)))
	if z != N {
		c = v
		l = t
		D = u
		L = N
		goto p
	}
	f = v
b:
	w = 1
	g = int32(*(*uint16)(unsafe.Add(a, uint32(B+f<<(uint(w)%32)))))
	if g == w {
		x = w
		goto d
	}
	E = base.I32_wrap_i64(l2) & 49152
	if uint32(j) < 4096 {
		goto c
	}
	if k&992 != 160 {
		goto c
	}
	F = g & 992
	if uint32(F) < 384 {
		goto c
	}
	if g&7|E != 0 {
		goto c
	}
	return F | k&64543
e:
	return 0
f:
	return 1
g:
	e = -1
	goto a
j:
	e = -2 - b
	goto a
i:
	if b == i {
		e = b ^ -1
		goto a
	}
	o = i
	p = b
	goto k
d:
	return x
l:
	C = int32(uint32(base.I32_wrap_i64(l1))>>11)&24 + 8
	goto m
n:
	return k
o:
	f = -1
	goto b
r:
	f = -2 - c
	goto b
q:
	if c == l {
		f = c ^ -1
		goto b
	}
	t = l
	u = c
	goto s
c:
	if uint32((g-4096)&65535) < 62433 {
		goto t
	}
	G = 0
u:
	x = k<<16 | G | g
	goto d
t:
	G = int32(uint32(E)>>11) + 8
	goto u
}
func Fn24631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	var e, w, x, V, y, k, W, z, X, l, n, o, p, A, h, B int32
	var q, r, C, Y, i, Z, s, D, E, F, aa, G, ab, H, I, J int32
	var K, t, u, ac, v, L, M, ad, N, j, a, c, f, O, P, b int32
	var Q, R, ae, S, T, af, ag, ah, d, U, g int32
	e = l5 + l6
	if 86400000 <= e {
		goto d
	}
	if 0 <= e {
		j = l0
		a = l3
		c = l4
		f = e
		goto c
	}
	I = l0
	J = l3
	K = l4
	t = e
e:
	u = J - 1
	ac = base.B2i32(base.I32_extend8_s(u) <= 0)
	if base.I32_extend8_s(u) <= 0 {
		goto f
	}
	v = u
g:
	L = t + 86400000
	M = I - ac
	ad = base.I32_rem_s(base.I32_extend8_s(K)+5, int32(7))
	N = ad + 1
	if uint32(t) < 4208567296 {
		I = M
		J = v
		K = N
		t = L
		goto e
	}
	j = M
	a = v
	c = N
	f = L
c:
	O = base.I32_extend8_s(j)
	if O < l8 {
		g = -1
		goto b
	}
	P = 1
	if l8 < O {
		g = P
		goto b
	}
	if l10 < l1 {
		goto h
	}
	b = l1
i:
	switch l7 - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	default:
		d = 0
	}
a:
	U = base.I32_extend8_s(a)
	if U < d {
		goto n
	}
	if d < U {
		g = P
		goto b
	}
	if f < l11 {
		g = -1
		goto b
	}
	g = base.B2i32(l11 < f)
b:
	return g
d:
	w = 86400000
	x = l5 + l6 - w
	V = base.I32_div_u_s(x, w)
	if V&1 == 0 {
		goto o
	}
	l = l0
	n = l3
	o = l4
	p = e
p:
	if uint32(x) < 86400000 {
		j = l
		a = n
		c = o
		f = p
		goto c
	}
	A = l
	h = n
	B = o
	q = p
q:
	r = 1
	C = 2
	Y = base.B2i32(l1 < base.I32_extend8_s(h+r))
	if l1 < base.I32_extend8_s(h+r) {
		goto r
	}
	i = h + C
s:
	Z = base.B2i32(l1 < base.I32_extend8_s(i))
	if l1 < base.I32_extend8_s(i) {
		goto t
	}
	s = i
u:
	D = A + Y + Z
	E = q - 172800000
	F = 7
	aa = base.I32_rem_s(base.I32_extend8_s(B), F)
	G = 1
	ab = base.I32_rem_s(base.I32_extend8_s(aa+G), F)
	H = ab + G
	if 259199999 < q {
		A = D
		h = s
		B = H
		q = E
		goto q
	}
	j = D
	a = s
	c = H
	f = E
	goto c
o:
	y = 1
	k = l3 + y
	W = base.B2i32(l1 < base.I32_extend8_s(k))
	if l1 < base.I32_extend8_s(k) {
		goto v
	}
	z = k
w:
	X = base.I32_rem_s(l4, int32(7))
	l = l0 + W
	n = z
	o = X + 1
	p = e - 86400000
	goto p
v:
	z = y
	goto w
r:
	i = C
	goto s
t:
	s = r
	goto u
f:
	v = l2
	goto g
h:
	b = l10
	goto i
m:
	ah = base.I32_rem_s(base.I32_extend8_s(c)+(b-l9)-base.I32_extend8_s(a)+49, int32(7))
	d = b - ah
	goto a
l:
	ag = base.I32_rem_s(base.I32_extend8_s(a)+(l9-(b+base.I32_extend8_s(c)))+49, int32(7))
	d = ag + b
	goto a
k:
	Q = b * 7
	if 0 < b {
		goto x
	}
	S = 7
	T = l1 + S
	af = base.I32_rem_s(T+base.I32_extend8_s(c)-(l9+base.I32_extend8_s(a)), S)
	d = T + Q - af
	goto a
j:
	d = b
	goto a
x:
	R = 7
	ae = base.I32_rem_s(base.I32_extend8_s(a)+(l9+base.I32_extend8_s(c^-1))+R, R)
	d = Q + ae - 6
	goto a
n:
	return -1
}
func Fn24666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, B, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, c, bu int32
	var ag, C, ah, bv, D, h, E, ai, i, bw, aj, ak, al, am, bx, F int32
	var G, by, an, ao, ap, bz, aq, j, g, H, bA, ar, I, bB, as, k int32
	var at, au, J, av, bC, K, aw, ax, ay, L, az, l, bD, aA, aB, n int32
	var o, N, O, bE, e, bF, aC, P, p, Q, aD, aE, aF, R, aG, S int32
	var T, bG, bH, aH, d, bI, aI, aJ, bJ, f, q, aK, aL, bK, aM, bL int32
	var aN, U, bM, V, aO, bN, aP, bO, r, aQ, aR, bP, aS, bQ, aT, W int32
	var bR, X, aU, bS, aV, bT, s, t, aW, aX, bU, aY, bV, aZ, Y, bW int32
	var Z, a0, bX, a1, bY, u, a2, a3, bZ, a4, b0, a5, aa, b1, ab, a6 int32
	var b2, a7, b3, v, ac, a8, b4, a9, ba, b5, b6, b7, w, ad, b8, b9 int32
	var ca, x, bb, bc, cb, bd, cc, be, ae, cd, af, bf, ce, bg, cf, y int32
	var z, cg, ch, ci, cj, bh, ck, cl, A int32
	_, _, _, _, _ = bG, b9, cg, ci, ck
	bi = m.G0
	b = bi - 160
	m.G0 = b
	B = 3
	bj = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bj {
		A = B
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l2)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	bm = m.T0[bl].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 3 {
		A = B
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l2)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	bq = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+156, l3)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bs {
		A = B
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+156))
	c = Fn26701(m, b+92, bq, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ag = 0
	C = 17
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if ah&1 != 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = base.I32_extend16_s(ah)
	if D < 0 {
		goto p
	}
	h = D >> 5
q:
	if ag < h {
		goto r
	}
	E = h
s:
	ai = h - E
	if C < ai {
		goto t
	}
	i = ai
u:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = 23938512
	if C != i {
		goto v
	}
	ak = 1
	if i == 0 {
		F = ak
		goto k
	}
	if D&2 != 0 {
		goto w
	}
	al = bw
x:
	am = E<<1 + al
	if am == aj {
		F = ak
		goto k
	}
	bx = Fn26970(m, am, aj, i)
	a = m.M
	F = base.B2i32(bx == 0)
k:
	G = F
l:
	if G != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23938512
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	bh = 3
z:
	ck = Fn26714(m, c)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	A = bh
b:
	m.G0 = b + 160
	return A
a:
	return 0
o:
	G = 0
	goto l
p:
	h = bv
	goto q
r:
	E = ag
	goto s
t:
	i = C
	goto u
v:
	G = 0
	goto l
w:
	al = c + 6
	goto x
y:
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23938512
	if an < 0 {
		goto A
	}
	ao = an >> 5
B:
	if ao < 18 {
		goto c
	}
	ap = 47
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if aq < 0 {
		goto C
	}
	j = aq >> 5
D:
	if 17 <= j {
		goto E
	}
	g = j
F:
	H = j - g
	bA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if ar&2 != 0 {
		goto G
	}
	I = bA
H:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	as = base.I32_extend16_s(ar)
	if as < 0 {
		goto I
	}
	k = as >> 5
J:
	if g < k {
		goto K
	}
	at = k
L:
	au = 0
	if au <= g {
		goto M
	}
	J = au
N:
	av = 0
	bC = m.G0
	K = bC - 16
	m.G0 = K
	*(*uint16)(unsafe.Add(a, uint32(K)+14)) = uint16(ap)
	aw = k - J
	if H < aw {
		goto O
	}
	ax = aw
P:
	ay = 0
	if ay <= H {
		goto Q
	}
	L = ay
R:
	if L <= 0 {
		n = av
		goto m
	}
	az = L << 1
	l = I + J<<1
S:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if ap == bD {
		goto T
	}
	aA = 2
	aB = az - aA
	if aB != 0 {
		az = aB
		l = l + aA
		goto S
	}
	n = av
m:
	m.G0 = K + 16
	if n != 0 {
		goto U
	}
	o = -1
V:
	if o < 18 {
		goto c
	}
	N = 17
	O = o - N
	bE = m.G0
	e = bE - 16
	m.G0 = e
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	P = base.I32_extend16_s(aC)
	if P < 0 {
		goto W
	}
	p = P >> 5
X:
	if N < p {
		goto Y
	}
	Q = p
Z:
	if aC&17 == 0 {
		goto aa
	}
ab:
	S = -2
	T = c + 6
n:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T + Q<<1
	bG = Fn26703(m, b+28, 0, e+12, S)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bH
	m.G0 = e + 16
	aH = 0
	d = l0 + 376
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if aI < aH {
		goto ac
	}
	aJ = aI >> 5
ad:
	Fn24000(m, d, c, o+1, aJ)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	f = l0 + 244
	q = b + 28
	aK = 0
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if aL&1 != 0 {
		goto ae
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if aM&1 != 0 {
		r = aK
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aN = base.I32_extend16_s(aL)
	if aN < 0 {
		goto af
	}
	U = aN >> 5
ag:
	bM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	V = base.I32_extend16_s(aM)
	if V < 0 {
		goto ah
	}
	aO = V >> 5
ai:
	if U != aO {
		r = aK
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if V&2 != 0 {
		goto aj
	}
	aP = bN
ak:
	bO = Fn26726(m, f, aP, U)
	a = m.M
	r = base.B2i32(bO != 0)
d:
	if r&1 != 0 {
		goto al
	}
am:
	t = b + 28
	aW = 0
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if aX&1 != 0 {
		goto an
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	if aY&1 != 0 {
		u = aW
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aZ = base.I32_extend16_s(aX)
	if aZ < 0 {
		goto ao
	}
	Y = aZ >> 5
ap:
	bW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	Z = base.I32_extend16_s(aY)
	if Z < 0 {
		goto aq
	}
	a0 = Z >> 5
ar:
	if Y != a0 {
		u = aW
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if Z&2 != 0 {
		goto as
	}
	a1 = bX
at:
	bY = Fn26726(m, f, a1, Y)
	a = m.M
	u = base.B2i32(bY != 0)
e:
	if (u^-1)&1 == 0 {
		goto f
	}
	a2 = 0
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if a3&1 != 0 {
		goto au
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if a4&1 != 0 {
		v = a2
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = base.I32_extend16_s(a3)
	if a5 < 0 {
		goto av
	}
	aa = a5 >> 5
aw:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = base.I32_extend16_s(a4)
	if ab < 0 {
		goto ax
	}
	a6 = ab >> 5
ay:
	if aa != a6 {
		v = a2
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ab&2 != 0 {
		goto az
	}
	a7 = b2
aA:
	b3 = Fn26726(m, l1, a7, aa)
	a = m.M
	v = base.B2i32(b3 != 0)
g:
	if v&1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23937744
	ac = b + 28
	a8 = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	a9 = int32(*(*int16)(unsafe.Add(a, uint32(ac)+4)))
	if a9 < a8 {
		goto aB
	}
	ba = a9 >> 5
aC:
	b5 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	b6 = Fn26728(m, ac, a8, ba, b5, 0, 9)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b7
	if b6 == 0 {
		goto aD
	}
	w = l0 + 308
	ad = 1
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+312)))
	if b8&ad != 0 {
		goto aE
	}
	x = b + 28
	bb = 0
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	if bc&1 != 0 {
		goto aF
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	if bd&1 != 0 {
		y = bb
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, uint32(w)+8))
	be = base.I32_extend16_s(bc)
	if be < 0 {
		goto aG
	}
	ae = be >> 5
aH:
	cd = *(*int32)(unsafe.Add(a, uint32(x)+8))
	af = base.I32_extend16_s(bd)
	if af < 0 {
		goto aI
	}
	bf = af >> 5
aJ:
	if ae != bf {
		y = bb
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if af&2 != 0 {
		goto aK
	}
	bg = ce
aL:
	cf = Fn26726(m, w, bg, ae)
	a = m.M
	y = base.B2i32(cf != 0)
h:
	if y&1 == 0 {
		goto f
	}
	z = ad
i:
	cg = Fn26714(m, b+28)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	bh = z
	goto z
A:
	ao = by
	goto B
C:
	j = bz
	goto D
E:
	g = 17
	goto F
G:
	I = c + 6
	goto H
I:
	k = bB
	goto J
K:
	at = g
	goto L
M:
	J = at
	goto N
O:
	ax = H
	goto P
Q:
	L = ax
	goto R
T:
	n = l
	goto m
U:
	o = (n - I) >> 1
	goto V
W:
	p = bF
	goto X
Y:
	Q = N
	goto Z
aa:
	aD = p - Q
	if O < aD {
		goto aM
	}
	aE = aD
aN:
	aF = 0
	if aF <= O {
		goto aO
	}
	R = aF
aP:
	if P&2 != 0 {
		goto aQ
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aG != 0 {
		S = R
		T = aG
		goto n
	}
	goto ab
aM:
	aE = O
	goto aN
aO:
	R = aE
	goto aP
aQ:
	S = R
	T = c + 6
	goto n
ac:
	aJ = bI
	goto ad
f:
	ci = Fn26714(m, b+28)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto c
ae:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	r = bK
	goto d
af:
	U = bL
	goto ag
ah:
	aO = bM
	goto ai
aj:
	aP = b + 34
	goto ak
al:
	aQ = 0
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if aR&1 != 0 {
		goto aR
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if aS&1 != 0 {
		s = aQ
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = base.I32_extend16_s(aR)
	if aT < 0 {
		goto aS
	}
	W = aT >> 5
aT:
	bR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = base.I32_extend16_s(aS)
	if X < 0 {
		goto aU
	}
	aU = X >> 5
aV:
	if W != aU {
		s = aQ
		goto j
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if X&2 != 0 {
		goto aW
	}
	aV = bS
aX:
	bT = Fn26726(m, l1, aV, W)
	a = m.M
	s = base.B2i32(bT != 0)
j:
	if (s^-1)&1 != 0 {
		z = aH
		goto i
	}
	goto am
aR:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	s = bP
	goto j
aS:
	W = bQ
	goto aT
aU:
	aU = bR
	goto aV
aW:
	aV = l0 + 382
	goto aX
an:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	u = bU
	goto e
ao:
	Y = bV
	goto ap
aq:
	a0 = bW
	goto ar
as:
	a1 = b + 34
	goto at
au:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	v = bZ
	goto g
av:
	aa = b0
	goto aw
ax:
	a6 = b1
	goto ay
az:
	a7 = l0 + 382
	goto aA
aB:
	ba = b4
	goto aC
aD:
	z = 2
	goto i
aE:
	b9 = Fn26720(m, w, b+28)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	z = ad
	goto i
aF:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	y = cb
	goto h
aG:
	ae = cc
	goto aH
aI:
	bf = cd
	goto aJ
aK:
	bg = b + 34
	goto aL
}
func Fn25398(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, c, q, i, j, d, r, e, s, k, f, t, g, u, b, v int32
	var w, l, x, n, o, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, h, ao int32
	var ap, aq, ar, as int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = y, B, E, J, O, R, W, aa, ad, ai, am, ap, ar
	p = m.G0
	c = p + -64
	m.G0 = c
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	i = 31
	j = l0 >> (uint(i) % 32)
	d = l0 ^ j - j
	r = base.I32_div_u_s(d, int32(3600000))
	e = r & 255
	s = base.I32_div_u_s(d, int32(60000))
	k = 60
	f = base.I32_rem_u_s(s&65535, k)
	t = base.I32_div_u_s(d, int32(1000))
	g = base.I32_rem_u_s(t, k)
	u = m.G0
	b = u - 16
	m.G0 = b
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if v&1 != 0 {
		goto d
	}
e:
	l = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if n < l {
		goto f
	}
	o = n >> 5
g:
	y = Fn26711(m, c, l, o, 23950164, 0, -1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e|f == 0 {
		goto b
	}
	if int32(uint32(l0)>>(uint(i)%32)) != 0 {
		goto h
	}
	D = 43
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(D)
	E = Fn26695(m, c, b+14, 0, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	G = base.I32_rem_u_s(e, int32(100))
	H = base.I32_div_u_s(G, int32(10))
	I = H | 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(I)
	J = Fn26695(m, c, b+14, 0, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = base.I32_rem_u_s(e, int32(10))
	N = L | 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(N)
	O = Fn26695(m, c, b+14, 0, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 58
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(Q)
	R = Fn26695(m, c, b+14, 0, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = base.I32_rem_u_s(f, int32(100))
	U = base.I32_div_u_s(T, int32(10))
	V = U | 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(V)
	W = Fn26695(m, c, b+14, 0, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = base.I32_rem_u_s(f, int32(10))
	Z = Y | 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(Z)
	aa = Fn26695(m, c, b+14, 0, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	ac = 58
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(ac)
	ad = Fn26695(m, c, b+14, 0, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = base.I32_rem_u_s(g, int32(100))
	ag = base.I32_div_u_s(af, int32(10))
	ah = ag | 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(ah)
	ai = Fn26695(m, c, b+14, 0, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = base.I32_rem_u_s(g, int32(10))
	al = ak | 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(al)
	am = Fn26695(m, c, b+14, 0, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	h = Fn25472(m, 136)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if h != 0 {
		goto j
	}
c:
	ar = Fn26714(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.G0 = c - -64
	return h
d:
	w = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(w)
	goto e
f:
	o = x
	goto g
a:
	return 0
h:
	A = 45
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(A)
	B = Fn26695(m, c, b+14, 0, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
j:
	ap = Fn24623(m, h, l0, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn25497(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, C, D, E, F, G, H, I, J, K, t, L, n, N, g int32
	var O, P, u, Q, o, R, S, e, i, p, j, T, U, V, W, X int32
	var Y, c, v, Z, aa, w, ab, ac, ad, ae, af, x, ag, ah, y, ai int32
	var h, aj, z, ak, k, al, A, am, q, an, ao, l int32
	var ap, r, f, d, s, aq int64
	_, _, _ = I, Z, an
	B = m.G0
	b = B - 16
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	Fn26986(m, C, base.I64_extend_i32_s(l1))
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	F = Fn26983(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 32 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	t = *(*int32)(unsafe.Add(a, uint32(K)+8))
	L = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	ap = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	n = -1
	r = -1
g:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	g = Fn26983(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if g != -1 {
		goto h
	}
	v = n
	s = r
i:
	Z = Fn23438(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if s < 0 {
		l = 0
		goto c
	}
	w = 1
	switch v - w {
	case 0:
		goto j
	case 1:
		l = w
		goto c
	default:
	}
k:
	l = 0
c:
	m.G0 = b + 16
	return l
a:
	return 0
e:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	I = Fn26982(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto f
h:
	if 65536 <= g {
		goto l
	}
	u = g
m:
	Q = Fn26132(m, b, u)
	a = m.M
	o = Q
n:
	if o < 2 {
		c = n
		d = r
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	f = Fn26985(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(e))))
	p = i & 65535
	if i < 0 {
		goto o
	}
	if uint32(i) <= 16447 {
		goto p
	}
	if uint32(i) <= 32703 {
		goto q
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	c = X | Y<<16
	d = f
b:
	if o&1 != 0 {
		n = c
		r = d
		goto g
	}
	v = c
	s = d
	goto i
l:
	P = Fn26132(m, b, (int32(uint32(g)>>10)+55232)&65535)
	a = m.M
	if P&1 == 0 {
		o = 0
		goto n
	}
	u = g&1023 | 56320
	goto m
o:
	j = p & 32767
	if uint32(j) < 16384 {
		c = j
		d = f
		goto b
	}
	if j == 32767 {
		U = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
		V = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
		c = U | V<<16
		d = f
		goto b
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	c = T | j<<16 - 1073741824
	d = f
	goto b
p:
	c = int32(uint32(p)>>6) - 1
	d = f
	goto b
q:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	c = W | p<<10&33488896 - 16842752
	d = f
	goto b
j:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if ac == 0 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	Fn26986(m, ad, s)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	x = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	aq = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	y = Fn26982(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if y == -1 {
		goto r
	}
	h = y
s:
	if 65536 <= h {
		goto t
	}
	z = h
u:
	ak = Fn26132(m, b, z)
	a = m.M
	k = ak
v:
	if k&1 == 0 {
		q = k
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	A = Fn26982(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if A != -1 {
		h = A
		goto s
	}
	q = k
d:
	an = Fn23438(m, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	l = base.B2i32(q != 0)
	goto c
r:
	q = 3
	goto d
t:
	aj = Fn26132(m, b, (int32(uint32(h)>>10)+55232)&65535)
	a = m.M
	if aj&1 == 0 {
		k = 0
		goto v
	}
	z = h&1023 | 56320
	goto u
}
func Fn25558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, an, b, ao, q, ap, aq, ar, as, at, au, av, z, A, r, s int32
	var h, l, B, C, D, E, F, G, H, I, J, K, t, u, aw, v int32
	var ax, ay, w, az, L, aA, N, n, O, i, P, Q, R, S, e, T int32
	var U, x, y, V, aB, W, X, Y, Z, aa, ab, ac, c, d, ad, aC int32
	var ae, aD, af, aE, ag, aF, o, aG, aH, aI, aJ, ah, j, ai, aj, ak int32
	var al, f, aK, aL, aM, am, aN, aO, p, aP, aQ, aR, k int32
	var aS int64
	g = 0
	an = m.G0
	b = an - 128
	m.G0 = b
	if l5 == g {
		k = g
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < ao {
		k = g
		goto b
	}
	if 0 <= l4 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	k = g
b:
	m.G0 = b + 128
	return k
g:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 81
	if l1 == q {
		goto f
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ap == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	aq = Fn28022(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq
	aS = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = aS
	Fn26494(m, b+16, l0, b, l5)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn25459(m, b+72, b+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if at == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn25474(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
f:
	if l1 == 0 {
		goto o
	}
	z = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if A != 0 {
		goto p
	}
	I = z
q:
	if I&255 != 0 {
		goto r
	}
	J = 0
s:
	K = J
t:
	t = K
h:
	if t == 0 {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aN = Fn25554(m, 8765516, l2, 23952048, l1, am, am, l3, l4, l5)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	p = aN
i:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if aP == 0 {
		k = p
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn25474(m, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	k = p
	goto b
m:
	if l3 != 0 {
		goto g
	}
	if l4 == 0 {
		goto g
	}
	goto n
a:
	return 0
o:
	t = -1
	goto h
p:
	r = l1 + 1
	s = 23952029
	h = z
	l = A
v:
	if h&255 == 0 {
		goto w
	}
	if uint32((l-65)&255) < 26 {
		goto x
	}
	B = l
y:
	C = 255
	if uint32((h-65)&C) < 26 {
		goto z
	}
	D = h
A:
	E = B&C - D&255
	if E != 0 {
		K = E
		goto t
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	H = 1
	if G != 0 {
		r = r + H
		s = s + H
		h = F
		l = G
		goto v
	}
	I = F
	goto q
w:
	t = 1
	goto h
x:
	B = l | 32
	goto y
z:
	D = h | 32
	goto A
r:
	J = -1
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	u = Fn26851(m, 8582081, l2, l5)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	v = Fn26859(m, u, 23952037, 0, l5)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	w = Fn26853(m, v, ay, 0, l5)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	L = Fn26849(m, w, 1, b+16, l5)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < N {
		goto B
	}
C:
	if L != 0 {
		goto D
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if e <= l4 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 15
	f = e
c:
	if w != 0 {
		goto F
	}
G:
	if v != 0 {
		goto H
	}
j:
	if u == 0 {
		p = f
		goto i
	}
	Fn26834(m, u)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	p = f
	goto i
B:
	if N != 2 {
		f = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = -127
	goto C
D:
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if !(n <= l4) {
		*(*int32)(unsafe.Add(a, uint32(l5))) = 15
		f = n
		goto c
	}
	if n <= 0 {
		goto k
	}
	O = n << 1
	if O == 0 {
		goto k
	}
	base.MemoryCopy(m, l3, L, O)
k:
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l5 == 0 {
		goto d
	}
	if i < 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < P {
		goto d
	}
	if i < l4 {
		goto I
	}
	if l4 == i {
		goto J
	}
	R = 15
K:
	S = R
L:
	*(*int32)(unsafe.Add(a, uint32(l5))) = S
d:
	f = i
	goto c
I:
	Q = 0
	*(*uint16)(unsafe.Add(a, uint32(l3+i<<1))) = uint16(Q)
	if P == -124 {
		S = Q
		goto L
	}
	goto d
J:
	R = -124
	goto K
E:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if e <= 0 {
		goto l
	}
	U = e & 7
	if U == 0 {
		goto M
	}
	x = T
	y = l3
	V = U
N:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(aB)
	W = y + 2
	X = 1
	Y = x + X
	Z = V - X
	if Z != 0 {
		x = Y
		y = W
		V = Z
		goto N
	}
	aa = Y
	ab = W
	ac = e & -8
O:
	if uint32(e) < 8 {
		goto l
	}
	c = aa
	d = ab
	ad = ac + 8
P:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aC)
	ae = 2
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	*(*uint16)(unsafe.Add(a, uint32(d+ae))) = uint16(aD)
	af = 4
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c+ae))))
	*(*uint16)(unsafe.Add(a, uint32(d+af))) = uint16(aE)
	ag = 6
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	*(*uint16)(unsafe.Add(a, uint32(d+ag))) = uint16(aF)
	o = 8
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c+af))))
	*(*uint16)(unsafe.Add(a, uint32(d+o))) = uint16(aG)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	*(*uint16)(unsafe.Add(a, uint32(d+10))) = uint16(aH)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c+ag))))
	*(*uint16)(unsafe.Add(a, uint32(d+12))) = uint16(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	*(*uint16)(unsafe.Add(a, uint32(d+14))) = uint16(aJ)
	ah = ad - o
	if o < ah {
		c = c + o
		d = d + 16
		ad = ah
		goto P
	}
l:
	j = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if l5 == 0 {
		goto e
	}
	if j < 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < ai {
		goto e
	}
	if j < l4 {
		goto Q
	}
	if l4 == j {
		goto R
	}
	ak = 15
S:
	al = ak
T:
	*(*int32)(unsafe.Add(a, uint32(l5))) = al
e:
	f = j
	goto c
M:
	aa = T
	ab = l3
	ac = e
	goto O
Q:
	aj = 0
	*(*uint16)(unsafe.Add(a, uint32(l3+j<<1))) = uint16(aj)
	if ai == -124 {
		al = aj
		goto T
	}
	goto e
R:
	ak = -124
	goto S
F:
	Fn26834(m, w)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto G
H:
	Fn26834(m, v)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn26106(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, h, u, v, w, c, d, i, j, b, f, k, l, n, x, o int32
	var y, z, g, p, q, r, A, s, B, C, e int32
	if uint32(l0) <= 55295 {
		goto e
	}
	if uint32(l0) <= 65535 {
		goto f
	}
	if 1114111 < uint32(l0) {
		c = 3596
		goto b
	}
	if 919551 < uint32(l0) {
		c = 13540
		goto b
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[102]))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+v<<1)+uint32(_consts[101]))))
	c = l0&31 + w<<2
b:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[101]))))
	if d&8 == 0 {
		goto g
	}
	i = int32(uint32(d)>>3) & 8190
	j = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[103]))))
	if 0 <= j {
		goto c
	}
	if l1&7 == 0 {
		goto h
	}
	if l0 == 73 {
		goto i
	}
	if l0 != 304 {
		goto c
	}
	return 105
a:
	return e
e:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[101]))))
	c = l0&31 + t<<2
	goto b
f:
	if uint32(l0) < 56320 {
		goto j
	}
	h = 0
k:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+h)+uint32(_consts[101]))))
	c = l0&31 + u<<2
	goto b
j:
	h = 640
	goto k
g:
	if d&2 == 0 {
		e = l0
		goto a
	}
	return l0 + base.I32_extend16_s(d)>>7
c:
	b = j & 65535
	if b&512 != 0 {
		e = l0
		goto a
	}
	f = i + 24077218
	if b&16 != 0 {
		goto l
	}
	k = 0
m:
	if k == 0 {
		goto n
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b&15)+uint32(_consts[104]))))
	n = 0
	if b&256 == n {
		goto o
	}
	o = f + l<<2
	y = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	g = y<<16 | z
p:
	if b&1024 != 0 {
		goto q
	}
	p = g
r:
	return p + l0
h:
	if l0 == 73 {
		goto s
	}
	if l0 == 304 {
		e = l0
		goto a
	}
	goto c
s:
	return 105
i:
	return 305
d:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(q)%32))^int64(int32(-1)))&b)+uint32(_consts[104]))))
	if b&256 == 0 {
		goto t
	}
	s = f + r<<2
	B = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	e = B<<16 | C
	goto a
u:
	if b&1 == 0 {
		e = l0
		goto a
	}
	q = 0
	goto d
l:
	k = d & 2
	goto m
n:
	if b&2 == 0 {
		goto u
	}
	q = 1
	goto d
o:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(f+l<<1))))
	g = x
	goto p
q:
	p = n - g
	goto r
t:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(f+r<<1))))
	return A
}
func Fn27070(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, g, o, e, H, p, I, b, h, i, d, q, J, r, s, j int32
	var t, K, u, v, L, w, x, N, y, z, A, O, k, l, B, P int32
	var C, n, c, D, Q, f, R, E, S, T, F int32
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if G <= 0 {
		goto d
	}
e:
	return
d:
	if l1 < 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g < l1 {
		goto g
	}
h:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 <= b {
		goto i
	}
	k = (l1 - b) & 3
	if k != 0 {
		goto j
	}
	n = b
k:
	if 4294967292 < uint32(b-l1) {
		goto a
	}
	c = n << 2
	D = l1 - n
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(Q+c))) = f
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = 4
	*(*int32)(unsafe.Add(a, uint32(R+c+E))) = f
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(S+c+8))) = f
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(T+c+12))) = f
	F = D - E
	if F != 0 {
		c = c + 16
		D = F
		goto l
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
g:
	if 1073741824 <= g {
		goto m
	}
	o = g << 1
	if l1 < o {
		goto n
	}
	e = l1
o:
	if 536870912 <= uint32(e) {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = Fn25473(m, H, e<<2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	if p == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	goto h
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
n:
	e = o
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
c:
	return
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	return
i:
	if uint32(b) <= uint32(l1) {
		goto a
	}
	h = b
	i = b << 2
r:
	d = h - 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q < h {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(J+d<<2)))
	s = q - 1
	if uint32(d) < uint32(s) {
		goto s
	}
	z = s
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	if r == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 0 {
		goto b
	}
	m.T0[A].(func(*base.Module, int32))(m, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
b:
	if l1 < d {
		h = d
		i = i - 4
		goto r
	}
	goto a
s:
	j = i
	t = d
u:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = K + j
	v = 4
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u-v))) = L
	w = 1
	x = t + w
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = N - w
	if x < y {
		j = j + v
		t = x
		goto u
	}
	z = y
	goto t
j:
	l = b << 2
	B = k
v:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(P+l))) = 0
	C = B - 1
	if C != 0 {
		l = l + 4
		B = C
		goto v
	}
	n = k + b
	goto k
}
func Fn27201(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, Q, R, v, D, E, e, F, G, w, b, n, H, f, I int32
	var x, J, S, g, o, T, p, y, q, K, r, h, d, i, z, L int32
	var A, N, O, B, C, j, k, s, t, P, u int32
	c = 0
	if l0 == c {
		u = c
		goto a
	}
	l = Fn28022(m, l0)
	a = m.M
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Q != 92 {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if R != 120 {
		goto d
	}
	v = 1
	D = int32(uint32(l-2) >> (uint(v) % 32))
	if uint32(D) <= uint32(v) {
		goto h
	}
	E = D
i:
	e = Fn28044(m, E)
	a = m.M
	if e == 0 {
		u = c
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if F != 0 {
		goto j
	}
	K = e
k:
	s = K - e
	t = e
e:
	P = Fn28047(m, t, s+1)
	a = m.M
	if P == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	u = P
a:
	return u
d:
	r = Fn28044(m, l+1)
	a = m.M
	if r == 0 {
		u = c
		goto a
	}
	if l == 0 {
		s = c
		t = r
		goto e
	}
	h = c
	d = c
m:
	i = h + 1
	z = l0 + h
	L = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if L != 92 {
		B = L
		C = i
		goto f
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0+i))))
	if A == 92 {
		goto n
	}
	if A&252 != 48 {
		goto o
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(z+2))))
	if N&248 != 48 {
		goto p
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(z+3))))
	if O&248 != 48 {
		goto q
	}
	B = A<<6 + N<<3 + O + 80
	C = h + 4
f:
	*(*uint8)(unsafe.Add(a, uint32(d+r))) = uint8(B)
	j = C
	k = d + 1
b:
	if uint32(j) < uint32(l) {
		h = j
		d = k
		goto m
	}
	s = k
	t = r
	goto e
h:
	E = v
	goto i
j:
	G = F
	w = l0 + 2
	b = e
r:
	n = w + 1
	H = G & 255
	if 126 < uint32(H) {
		goto s
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if f == 0 {
		goto t
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[105]))))
	if I == 255 {
		goto u
	}
	x = w + 2
	if 126 < uint32(f) {
		g = x
		o = b
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[105]))))
	if J == 255 {
		g = x
		o = b
		goto c
	}
	S = J | I<<4
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(S)
	g = x
	o = b + 1
c:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	p = T
	y = g
	q = o
g:
	if p&255 != 0 {
		G = p
		w = y
		b = q
		goto r
	}
	K = q
	goto k
s:
	g = n
	o = b
	goto c
t:
	p = f
	y = n
	q = b
	goto g
u:
	p = f
	y = n
	q = b
	goto g
n:
	B = 92
	C = h + 2
	goto f
o:
	j = i
	k = d
	goto b
p:
	j = i
	k = d
	goto b
q:
	j = i
	k = d
	goto b
l:
	Fn28045(m, t)
	a = m.M
	return 0
}
func Fn27459(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, B, x, q, C, y, r, g, D, h, i, j, k, l, E, n int64
	var s, F, G, H, I, J, aI, aJ, aK, K, L, N, aL int64
	var O, z, aM, P, Q, aN, aO, R, aP, aQ, aR, aS, aT, S, T, U int32
	var V, t, d, W, X, Y, Z, aa, aU, c, aV, ab, aW, aX, aY, ac int32
	var ad, ae, af, ag, ah, ai, aZ, a0, a1, a2, aj, b, ak, al, A, am int32
	var an, e, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, o, az, u int32
	var aA, aB, a3, aC, aD, aE, aF, aG, a4, p, f, a5, v, a6, a7, a8 int32
	var aH int32
	w = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	if w != 0 {
		O = l0 - -64
		z = base.I32_wrap_i64(w)
		aM = 1
		*(*uint8)(unsafe.Add(a, uint32(O+z))) = uint8(aM)
		if 15 < uint64(w+1) {
		} else {
			P = 15 - z
			if P == 0 {
			} else {
				base.MemoryFill(m, l0+z+65, int32(0), P)
			}
		}
		Q = l0 + 80
		aN = 1
		*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(aN)
		aO = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
		if aO != 0 {
			R = 0
		} else {
			R = 16777216
		}
		aP = *(*int32)(unsafe.Add(a, uint32(l0+36)))
		aQ = *(*int32)(unsafe.Add(a, uint32(l0+32)))
		aR = *(*int32)(unsafe.Add(a, uint32(l0+28)))
		aS = *(*int32)(unsafe.Add(a, uint32(l0+24)))
		aT = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		S = *(*int32)(unsafe.Add(a, uint32(l0+16)))
		T = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		B = base.I64_extend_i32_u(T)
		U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		x = base.I64_extend_i32_u(U)
		V = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		q = base.I64_extend_i32_u(V)
		t = 5
		C = base.I64_extend_i32_u(U * t)
		y = base.I64_extend_i32_u(T * t)
		r = base.I64_extend_i32_u(S * t)
		g = int64(*(*uint32)(unsafe.Add(a, uint32(l0))))
		d = O
		D = 16
		W = aT
		X = aP
		Y = aQ
		Z = aR
		aa = aS
		for {
			aU = *(*int32)(unsafe.Add(a, uint32(d+3)))
			c = 67108863
			h = base.I64_extend_i32_u(int32(uint32(aU)>>2)&c + aa)
			aV = *(*int32)(unsafe.Add(a, uint32(d)))
			i = base.I64_extend_i32_u(aV&c + W)
			ab = 6
			aW = *(*int32)(unsafe.Add(a, uint32(d+ab)))
			j = base.I64_extend_i32_u(int32(uint32(aW)>>4)&c + Z)
			aX = *(*int32)(unsafe.Add(a, uint32(d+9)))
			k = base.I64_extend_i32_u(int32(uint32(aX)>>(uint(ab)%32)) + Y)
			aY = *(*int32)(unsafe.Add(a, uint32(d+12)))
			l = base.I64_extend_i32_u(X + R + int32(uint32(aY)>>8))
			E = h*r + i*g + j*y + k*C + l*base.I64_extend_i32_u(V*t)
			n = 26
			s = 4294967295
			F = h*g + i*q + j*r + k*y + l*C + int64(uint64(E)>>(uint(n)%64))&s
			G = h*q + i*x + j*g + k*r + l*y + int64(uint64(F)>>(uint(n)%64))&s
			H = h*x + i*B + j*q + k*g + l*r + int64(uint64(G)>>(uint(n)%64))&s
			I = h*B + i*base.I64_extend_i32_u(S) + j*x + k*q + l*g + int64(uint64(H)>>(uint(n)%64))&s
			ac = base.I32_wrap_i64(int64(uint64(I)>>(uint(n)%64)))*5 + base.I32_wrap_i64(E)&c
			ad = int32(uint32(ac)>>26) + base.I32_wrap_i64(F)&c
			ae = base.I32_wrap_i64(G) & c
			af = base.I32_wrap_i64(H) & c
			ag = base.I32_wrap_i64(I) & c
			ah = ac & c
			J = D - 16
			if 15 < uint64(J) {
				d = d + 16
				D = J
				W = ah
				X = ag
				Y = af
				Z = ae
				aa = ad
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(a, uint32(l0+36))) = ag
		*(*int32)(unsafe.Add(a, uint32(l0+32))) = af
		*(*int32)(unsafe.Add(a, uint32(l0+28))) = ae
		*(*int32)(unsafe.Add(a, uint32(l0+24))) = ad
		*(*int32)(unsafe.Add(a, uint32(l0+20))) = ah
	} else {
	}
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(l0+52))))
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(l0+48))))
	aK = int64(*(*uint32)(unsafe.Add(a, uint32(l0+44))))
	ai = 20
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+ai)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	b = 26
	ak = a2 + int32(uint32(aj)>>(uint(b)%32))
	al = a1 + int32(uint32(ak)>>(uint(b)%32))
	A = a0 + int32(uint32(al)>>(uint(b)%32))
	am = 5
	an = aZ + int32(uint32(A)>>(uint(b)%32))*am
	e = 67108863
	ao = an & e
	ap = ao + am
	aq = aj&e + int32(uint32(an)>>(uint(b)%32))
	ar = int32(uint32(ap)>>(uint(b)%32)) + aq
	as = ak & e
	at = int32(uint32(ar)>>(uint(b)%32)) + as
	au = al & e
	av = int32(uint32(at)>>(uint(b)%32)) + au
	aw = int32(uint32(av)>>(uint(b)%32)) + A&e
	ax = aw - 67108864
	ay = 31
	o = ax >> (uint(ay) % 32)
	az = int32(uint32(ax)>>(uint(ay)%32)) - 1
	u = az & e
	aA = o&aq | u&ar
	aB = aA<<(uint(b)%32) | (u&ap | o&ao)
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	aC = aB + a3
	*(*int32)(unsafe.Add(a, uint32(l1))) = aC
	aD = o&as | u&at
	K = base.I64_extend_i32_u(base.B2i32(uint32(aC) < uint32(aB))) + (aK + base.I64_extend_i32_u(int32(uint32(aA)>>6)|aD<<(uint(ai)%32)))
	*(*uint32)(unsafe.Add(a, uint32(l1+4))) = uint32(K)
	aE = 8
	aF = o&au | u&av
	aG = 12
	L = 32
	N = aJ + base.I64_extend_i32_u(aF<<14|int32(uint32(aD)>>(uint(aG)%32))) + int64(uint64(K)>>(uint(L)%64))
	*(*uint32)(unsafe.Add(a, uint32(l1+aE))) = uint32(N)
	aL = aI + base.I64_extend_i32_u((az&aw|o&A)<<(uint(aE)%32)|int32(uint32(aF)>>18)) + int64(uint64(N)>>(uint(L)%64))
	*(*uint32)(unsafe.Add(a, uint32(l1+aG))) = uint32(aL)
	a4 = m.G0
	p = a4 - 16
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l0
	f = 0
	for {
		a5 = *(*int32)(unsafe.Add(a, uint32(p)+12))
		v = 0
		*(*uint8)(unsafe.Add(a, uint32(a5+f))) = uint8(v)
		a6 = *(*int32)(unsafe.Add(a, uint32(p)+12))
		*(*uint8)(unsafe.Add(a, uint32(a6+f+1))) = uint8(v)
		a7 = *(*int32)(unsafe.Add(a, uint32(p)+12))
		*(*uint8)(unsafe.Add(a, uint32(a7+f+2))) = uint8(v)
		a8 = *(*int32)(unsafe.Add(a, uint32(p)+12))
		*(*uint8)(unsafe.Add(a, uint32(a8+f+3))) = uint8(v)
		aH = f + 4
		if 88 != aH {
			f = aH
			continue
		}
		break
		break
	}
	return
}
func Fn28026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, K, L, r, s, h, N, t, O, u, v, i, P, w, Q, j int32
	var x, k, R, y, S, z, T, b, c, d, g, ad, A, l, n, B int32
	var U, C, V, W, D, o, p, E, X, Y, Z, F, q, G, aa, H int32
	var ab, ac, I, e, f int32
	if (l0^l1)&3 != 0 {
		goto h
	}
	J = 0
	K = base.B2i32(l2 != J)
	if l1&3 == J {
		goto i
	}
	if l2 == 0 {
		goto j
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(L)
	if L == 0 {
		goto k
	}
	r = 1
	s = l0 + r
	h = l2 - r
	N = 0
	t = l1 + r
	if t&3 == N {
		goto c
	}
	if h == 0 {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(O)
	if O == 0 {
		e = h
		f = s
		goto a
	}
	u = 2
	v = l0 + u
	i = l2 - u
	P = 0
	w = l1 + u
	if w&3 == P {
		goto d
	}
	if i == 0 {
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(Q)
	if Q == 0 {
		e = i
		f = v
		goto a
	}
	j = 3
	x = l0 + j
	k = l2 - j
	R = 0
	y = l1 + j
	if y&j == R {
		goto e
	}
	if k == 0 {
		goto e
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(S)
	if S == 0 {
		e = k
		f = x
		goto a
	}
	z = 4
	T = l2 - z
	b = T
	c = l0 + z
	d = l1 + z
	g = base.B2i32(T != 0)
b:
	if g == 0 {
		I = c
		goto f
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ad == 0 {
		goto l
	}
	if uint32(b) < 4 {
		o = b
		p = c
		E = d
		goto g
	}
	A = b
	l = c
	n = d
m:
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	U = -2139062144
	if (16843008-B|B)&U != U {
		X = A
		Y = l
		Z = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	C = 4
	V = l + C
	W = n + C
	D = A - C
	if 3 < uint32(D) {
		A = D
		l = V
		n = W
		goto m
	}
	o = D
	p = V
	E = W
g:
	if o == 0 {
		I = p
		goto f
	}
	X = o
	Y = p
	Z = E
n:
	F = X
	q = Y
	G = Z
o:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aa)
	if aa == 0 {
		goto p
	}
	H = 1
	ab = q + H
	ac = F - H
	if ac != 0 {
		F = ac
		q = ab
		G = G + H
		goto o
	}
	I = ab
f:
	e = 0
	f = I
a:
	if e != 0 {
		goto q
	}
r:
	return l0
h:
	o = l2
	p = l0
	E = l1
	goto g
i:
	b = l2
	c = l0
	d = l1
	g = K
	goto b
j:
	b = l2
	c = l0
	d = l1
	g = K
	goto b
k:
	e = l2
	f = l0
	goto a
c:
	b = h
	c = s
	d = t
	g = base.B2i32(h != N)
	goto b
d:
	b = i
	c = v
	d = w
	g = base.B2i32(i != P)
	goto b
e:
	b = k
	c = x
	d = y
	g = base.B2i32(k != R)
	goto b
l:
	e = b
	f = c
	goto a
p:
	e = F
	f = q
	goto a
q:
	base.MemoryFill(m, f, int32(0), e)
	goto r
}
