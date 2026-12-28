//go:build !arm64 && !amd64

package p142

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p141"
	"unsafe"
)

func Fn932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	e = Fn9145(m, y)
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
	Fn9147(m, e)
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
	ar = Fn12120(m, b, S)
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
	ae = Fn12120(m, b, l)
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
	Fn9147(m, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return 0
z:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	J = H - I
	ak = Fn9495(m, aj, J)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = Fn9144(m, l0, ak, J, 1, 0)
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
	aw = Fn9495(m, av, X)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = Fn9144(m, l0, aw, X, 1, 0)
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
func Fn947(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, c, q, E, F, j, r, f, g, s, t, u, n, h, k, v int32
	var w, x, G, d, e, H, I, y, z, A, J, o, l, K, b, L int32
	var B, C, N, O, i, P, Q, R, p int32
	D = m.G0
	c = D - 32
	m.G0 = c
	if 4294957297 <= uint32(l0-10000) {
		goto c
	}
	p = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	m.G0 = c + 32
	return p
c:
	if 1000 <= uint32(l0) {
		goto e
	}
	f = l0
	g = c
f:
	if uint32(f) < 400 {
		goto g
	}
	s = f - 799
	if uint32(s) <= uint32(f) {
		goto h
	}
	t = 0
i:
	u = base.I32_div_u_s((t+399)&65535, int32(400))
	n = u + 1
	if n != 0 {
		goto j
	}
k:
	h = f + u*-400 - 400
	k = g + n
l:
	if 100 <= uint32(h) {
		goto m
	}
	d = h
	e = k
n:
	if uint32(d-15) <= 1 {
		goto o
	}
	if 10 <= uint32(d) {
		goto p
	}
	o = d
	l = e
q:
	if o == 0 {
		b = l
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[0]))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(K)
	b = l + 1
b:
	if l1&8 == 0 {
		i = b
		goto a
	}
	switch b - g {
	case 0:
		i = b
		goto a
	case 1:
		goto r
	default:
	}
	B = 1
	C = b - B
	N = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(N)
	O = 34
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(O)
	i = b + B
a:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(P)
	Q = Fn9495(m, c, i-c+1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto s
	}
	p = Q
	goto d
e:
	q = base.I32_div_u_s(l0&65535, int32(1000))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[0]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(E)
	if l1&2 != 0 {
		goto t
	}
	j = c | 1
u:
	if l1&4 != 0 {
		goto v
	}
	r = j
w:
	f = (l0 - q*1000) & 65535
	g = r
	goto f
t:
	F = 39
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(F)
	j = c | 2
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(j))) = 9268788347068448
	r = j + 7
	goto w
g:
	h = f
	k = g
	goto l
h:
	t = s
	goto i
j:
	base.MemoryFill(m, g, int32(250), n)
	goto k
m:
	v = 65535
	w = 100
	x = base.I32_div_u_s(h&v, w)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[1]))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(G)
	d = (h - x*w) & v
	e = k + 1
	goto n
o:
	H = 232
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(I)
	b = e + 2
	goto b
p:
	y = 255
	z = 10
	A = base.I32_div_u_s(d&y, z)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(J)
	o = (d - A*z) & y
	l = e + 1
	goto q
r:
	L = 39
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(L)
	i = b + 1
	goto a
s:
	return 0
}
func Fn1051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	G = *(*int32)(unsafe.Add(a, _consts[4]))
	H = Fn9569(m, u, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	d = J - 504
	Fn993(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	Fn994(m, d, F-504)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	v = Fn11256(m, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	Fn11262(m, v)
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
	e = Fn9469(m)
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
	Fn10032(m, p, V, W, b+48, 3, b, y, y)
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
	Fn11795(m, aa)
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
	af = Fn11633(m, f, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn11796(m, f)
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
	Fn9584(m, b - -64, n, 0)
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
	Fn11514(m, q, b+80)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = 0
	goto b
}
func Fn1180(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	u = 25533608
g:
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 40
	I = Fn9560(m, H, 9289701, b+32)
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
	Fn9533(m, 2, 8513252, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
f:
	u = 25533656
	goto g
a:
	return
h:
	Fn9533(m, 1, 8513252, 0)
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
	Fn9536(m, 0, 2, 8683186, b+16)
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
	D = Fn9462(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	s = 0
	Fn11252(m, D, s, s, s)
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
	ac = Fn11285(m, E, ab, f)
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
	Fn11869(m, 0, 9034556, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
v:
	ae = *(*int32)(unsafe.Add(a, uint32(C)+4))
	af = Fn11308(m, q, ae)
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
	i = Fn9458(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = i
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = X
	am = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(i))) = am
	r = i
	goto o
}
func Fn1208(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, b, E, F, G, i, q, r, j, H, k, s, I, t, u int32
	var J, v, K, l, L, d, N, w, O, P, Q, R, x, f, S, T int32
	var U, y, V, W, z, X, Y, A, Z, B, aa, ab, ac, ad, ae, af int32
	var ag, ah, n, ai, aj, ak, h, al, C, am, an, ao, g, o, D, ap int32
	var p, aq, ar int32
	e = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+-48))) = c + -12
	*(*int32)(unsafe.Add(a, uint32(c+-44))) = c + -36
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c + -28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -32
	F = Fn9560(m, E, 8580216, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if i == 0 {
		goto h
	}
	q = 1
	r = 0
	j = Fn12257(m, i, -1, r)
	a = m.M
	if j == r {
		k = q
		goto d
	}
	if i == j {
		k = q
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	k = base.B2i32(H&255 != 0)
d:
	s = k
i:
	if s != 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if u != 0 {
		goto k
	}
	B = Fn12398(m, t, c+-20)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	ab = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ab != 0 {
		goto l
	}
	n = 0
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aj = Fn12429(m, n, n, ai, n)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = aj
m:
	if h == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if C != 0 {
		goto o
	}
p:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = ao - 16
	o = 0
	if g == o {
		p = o
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if D == 0 {
		p = o
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(D)))
	p = ap
e:
	if p != 0 {
		goto q
	}
f:
	Fn392(m, g, h, g)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
a:
	return
h:
	s = -1
	goto i
j:
	Fn1201(m, 5, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+36))
	v = Fn1550(m, t, c+-16, c+-20, u, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	if v != 0 {
		f = 0
		goto c
	}
	l = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d = Fn12429(m, l, l, L, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if d == 0 {
		f = d
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		f = d
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+44))
	P = Fn1552(m, d, w, c+-24, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = 1
	if uint32(x) < uint32(R-x) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = P
g:
	f = d
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+48))
	T = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[T].(func(*base.Module, int32))(m, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if y != 0 {
		goto r
	}
s:
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if z == 0 {
		h = f
		goto m
	}
	if f != 0 {
		goto t
	}
	A = z
u:
	Fn1201(m, A, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
r:
	V = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[V].(func(*base.Module, int32))(m, y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto s
t:
	Fn12410(m, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	A = Y
	goto u
l:
	ac = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[ac].(func(*base.Module, int32))(m, B)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+44))
	af = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[af].(func(*base.Module, int32))(m, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn1201(m, 14, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
n:
	Fn1201(m, 11, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
o:
	am = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn12474(m, h, am, C)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto p
q:
	Fn397(m, g)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1708(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, Z, b, p, aa, ab, ac, v, ad, ae, af, ag, ah, q, ai, aj int32
	var ak, al, r, am, an, w, ao, h, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, x, az, aA, aB, e, aC, aD, i, aE, s, aF, y, j, t int32
	var aG, z, aH, aI, A, k, B, aJ, f, g, C, aK, u, D, E, aL int32
	var F, aM, G, H, I, l, J, n, K, L, N, O, P, Q, c, d int32
	var R, S, T, U, V, W, X, Y int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	_ = az
	o = 0
	Z = m.G0
	b = Z - 4176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 4164
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 4168
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 4172
	ab = Fn9560(m, aa, 9287499, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == -1 {
		goto b
	}
	if p&255 == 8 {
		goto h
	}
i:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if ah != 0 {
		goto j
	}
	w = 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = w
e:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	h = Fn1717(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if h == 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	at = Fn1762(m, h, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != -1 {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	Fn8924(m, 0, 2, 9273904, b+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn1761(m, h)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
c:
	if p&255 != 8 {
		goto f
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b+56)))
	*(*int64)(unsafe.Add(a, _consts[11])) = base.I64_rotl(aO, int64(32))
	ay = *(*int32)(unsafe.Add(a, _consts[13]))
	if ay != 0 {
		goto f
	}
	x = 0
	az = Fn9980(m, x, 8923501, x)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 4176
	return
a:
	return
h:
	v = b + 56
	if v != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, _consts[11])) = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(ad-8)))
	Fn1761(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ag-8))) = 0
	goto i
n:
	aN = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_rotl(aN, int64(32))
	goto o
m:
	if p&255 == 8 {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, _consts[14]))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	i = Fn9485(m, (aC-int32(uint32(aD^-1)>>30)&1)<<4+56)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	s = i + 8
	Fn11593(m, s, e)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = y
	j = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if j == y {
		goto d
	}
	t = i + 40
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if aG&2 == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if z == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, _consts[15]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+z)))
	A = aI
q:
	k = *(*int32)(unsafe.Add(a, uint32(A)))
	B = k + j<<4
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aJ != 1 {
		goto r
	}
	I = j & 3
	if I != 0 {
		goto s
	}
	P = t
	Q = k
t:
	if uint32((j-1)&268435455) < 3 {
		goto d
	}
	c = P
	d = Q
u:
	aS = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aT
	R = 24
	aU = *(*int64)(unsafe.Add(a, uint32(d+R)))
	*(*int64)(unsafe.Add(a, uint32(c+R))) = aU
	S = 16
	aV = *(*int64)(unsafe.Add(a, uint32(d+S)))
	*(*int64)(unsafe.Add(a, uint32(c+S))) = aV
	T = 40
	aW = *(*int64)(unsafe.Add(a, uint32(d+T)))
	*(*int64)(unsafe.Add(a, uint32(c+T))) = aW
	U = 32
	aX = *(*int64)(unsafe.Add(a, uint32(d+U)))
	*(*int64)(unsafe.Add(a, uint32(c+U))) = aX
	V = 48
	aY = *(*int64)(unsafe.Add(a, uint32(d+V)))
	*(*int64)(unsafe.Add(a, uint32(c+V))) = aY
	W = 56
	aZ = *(*int64)(unsafe.Add(a, uint32(d+W)))
	*(*int64)(unsafe.Add(a, uint32(c+W))) = aZ
	X = -64
	Y = d - X
	if Y != B {
		c = c - X
		d = Y
		goto u
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	goto b
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if q == 0 {
		goto e
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ai == 0 {
		goto e
	}
	aj = Fn8907(m, q)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	r = 0
	am = Fn8903(m, al, b - -64, r, r, r)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto c
	}
	w = b - -64
	goto k
l:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	Fn8924(m, 0, 2, 9225045, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
p:
	aP = *(*int64)(unsafe.Add(a, uint32(b+56)))
	*(*int64)(unsafe.Add(a, _consts[11])) = base.I64_rotl(aP, int64(32))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aB-8))) = h
	goto b
g:
	A = e + 32
	goto q
r:
	f = t
	g = k
v:
	C = 4
	aK = *(*int32)(unsafe.Add(a, uint32(g+C)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	D = 8
	E = *(*int32)(unsafe.Add(a, uint32(g+D)))
	*(*int32)(unsafe.Add(a, uint32(f+D))) = E
	*(*int32)(unsafe.Add(a, uint32(f+C))) = aK
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if E&65280 != 0 {
		goto w
	}
x:
	F = 12
	aM = *(*int32)(unsafe.Add(a, uint32(g+F)))
	*(*int32)(unsafe.Add(a, uint32(f+F))) = aM
	G = 16
	H = g + G
	if H != B {
		f = f + G
		g = H
		goto v
	}
	goto d
w:
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aL + 1
	goto x
s:
	l = t
	J = I
	n = k
y:
	aQ = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l))) = aR
	K = 16
	L = l + K
	N = n + K
	O = J - 1
	if O != 0 {
		l = L
		J = O
		n = N
		goto y
	}
	P = L
	Q = N
	goto t
}
func Fn1831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn11250(m, E, 8623670, 6)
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
	f = Fn643(m, G, c+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if f != 0 {
		goto h
	}
	g = 0
	I = *(*int32)(unsafe.Add(a, _consts[13]))
	if I != 0 {
		b = g
		goto a
	}
	if l1&268435456 == 0 {
		goto i
	}
	Fn11796(m, l0)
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
	o = Fn644(m, V, f)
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
	ab = *(*int32)(unsafe.Add(a, _consts[17]))
	ac = Fn624(m, f, C+16, aa, d, d, o, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	Fn645(m, o)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if 0 <= ac {
		b = d
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[13]))
	if af != 0 {
		b = d
		goto a
	}
	if l1&268435456 != 0 {
		goto k
	}
	Fn11796(m, l0)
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
	Fn11796(m, l0)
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
	i = *(*int32)(unsafe.Add(a, _consts[16]))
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
	Fn11873(m, 8753074, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	n = 0
	R = *(*int32)(unsafe.Add(a, _consts[13]))
	if R != 0 {
		b = n
		goto a
	}
	if l1&268435456 != 0 {
		goto r
	}
	Fn11796(m, l0)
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
	z = 8675452
u:
	B = z
	goto q
n:
	L = *(*int32)(unsafe.Add(a, _consts[18]))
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
	Fn11796(m, l0)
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
	X = *(*int32)(unsafe.Add(a, _consts[13]))
	if X != 0 {
		b = p
		goto a
	}
	if l1&268435456 != 0 {
		goto v
	}
	Fn11796(m, l0)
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
	Fn11796(m, l0)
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
	Fn11796(m, l0)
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
func Fn1910(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[19]))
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
	Fn9525(m, 3, 1, aj+16, 0, n)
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
	Fn9524(m, H, H)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	l = 0
	Fn9525(m, 1, l, l, l, l)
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
	an = Fn9548(m, B, b+44, 2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto f
	}
	P = 0
	Fn9525(m, 9, 2, P, P, B)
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
	ah = *(*int32)(unsafe.Add(a, _consts[19]))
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
	Fn9525(m, 9, 1, 0, 18, n)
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
	as = Fn9548(m, C, b+40, 3)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto g
	}
	Q = 0
	Fn9525(m, 9, 3, Q, Q, C)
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
	ax = Fn9548(m, D, b+36, 4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto h
	}
	R = 0
	Fn9525(m, 9, 4, R, R, D)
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
	aE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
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
	Fn9533(m, 2, 9236711, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 255
	Fn9533(m, 3, 9236711, b+16)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 255
	Fn9533(m, 4, 9236711, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[21]))) = u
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
	aG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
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
func Fn1995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, b, j, s, t, L, N, u, k, O, P, v, w, Q, R, l int32
	var S, n, T, x, U, o, V, y, z, A, B, C, W, c, e, D int32
	var d, E, p, f, F, G, X, Y, H, Z, aa, q, g, I, J, r int32
	var ab, ac, h, i int32
	K = m.G0
	b = K - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	s = j + l2
	t = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if s < t {
		c = j
		e = s
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if L != 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+292))
	u = l1 + N
	k = 2
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u-k))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u-1))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(P)
	v = 16
	*(*int32)(unsafe.Add(a, uint32(l1)+280)) = j - t + v
	*(*int32)(unsafe.Add(a, uint32(l1)+284)) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+292)) = k
	w = k
g:
	Q = Fn2053(m, b+15, 1, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	if Q != 1 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	S = base.B2i32(l == 0)
	*(*int32)(unsafe.Add(a, uint32(l3))) = S
	if l == 0 {
		goto a
	}
	n = Fn2053(m, l1+w, l, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if n != x {
		goto a
	}
	if x == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+292))
	o = U + n
	*(*int32)(unsafe.Add(a, uint32(l1)+292)) = o
	V = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	y = V + n<<3
	*(*int32)(unsafe.Add(a, uint32(l1)+284)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	A = z + l2
	if A <= y {
		c = z
		e = A
		goto b
	}
	if o <= 25 {
		w = o
		goto g
	}
	i = -1
c:
	m.G0 = b + 16
	return i
b:
	if 2240 < e {
		goto h
	}
	if l2 <= 0 {
		goto i
	}
	D = 0
	if l2 == 1 {
		goto j
	}
	d = 0
	E = D
k:
	p = d + c
	f = 1
	F = p + f
	G = 8
	X = base.I32_div_s(F, G)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+X))))
	H = 7
	Z = base.I32_div_s(p, G)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1+Z))))
	q = int32(int64(int32(uint32(Y)>>(uint(F&H)%32))&f<<(uint(d+f)%32)) | int64(int32(int64(int32(uint32(aa)>>(uint(p&H)%32))&f<<(uint(d)%32))|int64(E))))
	g = d + 2
	if g != l2&2147483646 {
		d = g
		E = q
		goto k
	}
	if l2&1 == 0 {
		h = q
		goto d
	}
	I = g
	J = q
	r = g + c
l:
	ab = base.I32_div_s(r, int32(8))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ab))))
	h = int32(int64(int32(uint32(ac)>>(uint(r&7)%32))&1<<(uint(I)%32)) | int64(J))
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+280)) = e
	i = h
	goto c
f:
	i = -1
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+288)) = 1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	C = B + l2
	W = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if C <= W {
		c = B
		e = C
		goto b
	}
	i = -1
	goto c
a:
	goto m
e:
	return 0
h:
	h = -1
	goto d
i:
	h = 0
	goto d
j:
	I = 0
	J = D
	r = c
	goto l
}
func Fn2399(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, f, t, g, u, v, w, x, y, z, A, h, B int32
	var C, D, i, E, j, F, k, G, l, e, H, b, I, J, K, L int32
	var N, n, O, o, P, Q, R, p, c int32
	var S, T, U, V, W, X int64
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if r != 8 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+20))
	v = *(*int32)(unsafe.Add(a, uint32(u)+72))
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, g, l1, 6)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == -1 {
		goto e
	}
	if l1 == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = Fn2364(m, j+16, F, d+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < l {
		goto g
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if N == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	o = O - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9438(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	R = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if R&64 != 0 {
		goto h
	}
	p = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	c = l1
a:
	m.G0 = d + 16
	return c
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if s != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l0)))
		t = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = t + 1
		c = l0
		goto a
	}
	c = l0
	goto a
b:
	return 0
e:
	Fn11796(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	z = *(*int32)(unsafe.Add(a, _consts[13]))
	if z != 0 {
		goto j
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if A == 0 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B + 1
	c = l0
	goto a
j:
	c = 0
	goto a
k:
	c = l0
	goto a
f:
	C = *(*int32)(unsafe.Add(a, _consts[13]))
	if C != 0 {
		goto l
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if D == 0 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = E + 1
	c = l0
	goto a
l:
	c = 0
	goto a
m:
	c = l0
	goto a
g:
	e = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn2371(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	b = Fn9465(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(J)
	S = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	K = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+63)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 219043332096
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	Fn11796(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	c = 0
	goto a
h:
	p = 6
	goto i
}
func Fn3131(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn2982(m, v, 72)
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
	y = Fn3142(m, b, l1, 0)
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
	e = f*40 + 20860576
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
	n = Fn3121(m, K, l, k)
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
	Fn3143(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2992(m, c+8, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn2992(m, c, o)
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
	Fn3143(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn2992(m, c+8, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2992(m, c, h)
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
	T = Fn2997(m, b+q, l1+q, S)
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
	aa = Fn2997(m, b-s, l1-s, Z)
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
	Fn3143(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn2992(m, c+8, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn2992(m, c, t)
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
	Fn3143(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2992(m, c+8, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn2992(m, c, j)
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
	Fn3143(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn2992(m, c+8, r)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn2992(m, c, r)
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
func Fn3503(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn3470(m, l0, l1, v)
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
	z = Fn3534(m, S, T, y, U)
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
	e = x<<3 + 25483776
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
	Fn3467(m, l0, l1, 22)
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
func Fn3592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, i, y, z, A, e, f, t, j, B, u, C, ac, D, k, l int32
	var E, n, o, F, G, H, I, J, g, K, p, ad, L, N, c, q int32
	var O, d, r, ae, af, P, ag, ah, ai, v, aj, w, Q, R, S, T int32
	var U, h, V, W, s, X, ak, Y, Z, al, x, aa, ab int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	y = base.B2i32(i == 0)
	if i == 0 {
		goto h
	}
	z = l2 & 255
	if i == z {
		d = b
		r = y
		goto a
	}
	A = i
	e = b
i:
	f = A & 255
	switch f - 34 {
	case 0, 5:
		goto j
	default:
	}
	if l0 != 0 {
		goto k
	}
l:
	g = 1
b:
	K = g
	p = e
m:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ad == 0 {
		c = p
		goto c
	}
	L = 1
	N = K - L
	if N != 0 {
		K = N
		p = p + L
		goto m
	}
	c = g + e
c:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	O = base.B2i32(q == 0)
	if q == 0 {
		d = c
		r = O
		goto a
	}
	if q != z {
		A = q
		e = c
		goto i
	}
	d = c
	r = O
a:
	if r != 0 {
		goto n
	}
	ah = Fn9495(m, b, d-b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto o
	}
	v = l2 & 255
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if v == aj {
		goto p
	}
	ab = d
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	return ah
h:
	d = b
	r = y
	goto a
j:
	t = e + 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	B = base.B2i32(j == 0)
	if j == 0 {
		n = t
		o = B
		goto d
	}
	if j == f {
		n = t
		o = B
		goto d
	}
	u = t
	C = j
r:
	if C&255 == 92 {
		goto s
	}
t:
	D = 1
u:
	k = D + u
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	E = base.B2i32(l == 0)
	if l == 0 {
		n = k
		o = E
		goto d
	}
	if l != f {
		u = k
		C = l
		goto r
	}
	n = k
	o = E
d:
	c = n + (o ^ 1)
	goto c
s:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if ac == f {
		D = 2
		goto u
	}
	goto t
v:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(F+f))))
	if J == 0 {
		c = e
		goto c
	}
	g = J
	goto b
k:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F != 0 {
		goto v
	}
	G = 2
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if H&G != 0 {
		g = G
		goto b
	}
	I = 4
	if H&I != 0 {
		g = I
		goto b
	}
	goto l
n:
	ae = Fn9494(m, b)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		P = *(*int32)(unsafe.Add(a, uint32(l1)))
		ag = Fn27955(m, P)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l1))) = ag + P
		return ae
	}
o:
	return 0
p:
	w = d
f:
	if l0 != 0 {
		goto w
	}
g:
	h = 1
e:
	V = h + w
	W = h
	s = w
x:
	X = 0
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ak == X {
		x = s
		aa = X
		goto y
	}
	Y = 1
	Z = W - Y
	if Z != 0 {
		W = Z
		s = s + Y
		goto x
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	x = V
	aa = al
y:
	if aa&255 == v {
		w = x
		goto f
	}
	ab = x
	goto q
z:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(Q+v))))
	if U == 0 {
		goto f
	}
	h = U
	goto e
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q != 0 {
		goto z
	}
	R = 2
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if S&R != 0 {
		h = R
		goto e
	}
	T = 4
	if S&T != 0 {
		h = T
		goto e
	}
	goto g
	goto g
}
func Fn3693(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, e, v, w, h, x, y, z, i, A, k, B, C int32
	var c, l, D, n, E, o, p, q, f, g, j, r, F, d, G, H int32
	var I int32
	var J, K int64
	s = m.G0
	b = s - 48
	m.G0 = b
	t = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if t == 0 {
		goto g
	}
	if uint32(l0) <= 2 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	if l0 != 3 {
		goto a
	}
	c = l1
i:
	if c == 0 {
		goto a
	}
	if l0 == 2 {
		q = c
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[32]))
	D = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = Fn9495(m, l+16, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if l0 != 3 {
		goto j
	}
	p = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = p
	f = c
	g = n
	j = p
d:
	r = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	F = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	K = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	d = Fn3694(m, b+8, b+32, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = d
	if d != 0 {
		goto k
	}
	if j != 0 {
		goto e
	}
f:
	Fn9438(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
e:
	Fn9438(m, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
a:
	m.G0 = b + 48
	return
g:
	Fn9064(m, l0, l1, l2)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto a
	}
b:
	return
c:
	*(*int32)(unsafe.Add(a, _consts[38])) = 0
	f = q
	g = 22052768
	j = 1
	goto d
h:
	e = Fn11253(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	switch l0 - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = 775
	*(*int32)(unsafe.Add(a, _consts[40])) = e
	Fn9089(m, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
m:
	*(*int32)(unsafe.Add(a, _consts[41])) = 775
	*(*int32)(unsafe.Add(a, _consts[42])) = e
	i = *(*int32)(unsafe.Add(a, _consts[43]))
	if i == 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if A == 0 {
		goto a
	}
	k = Fn9494(m, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	q = k
	goto c
l:
	*(*int32)(unsafe.Add(a, _consts[44])) = 775
	*(*int32)(unsafe.Add(a, _consts[45])) = e
	h = *(*int32)(unsafe.Add(a, _consts[46]))
	if h == 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if x == 0 {
		goto a
	}
	y = Fn9494(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = y
	goto i
j:
	o = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = o
	f = c
	g = n
	j = o
	goto d
k:
	switch l0 - 2 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = d
	goto f
o:
	*(*int32)(unsafe.Add(a, _consts[33])) = d
	goto f
n:
	*(*int32)(unsafe.Add(a, _consts[38])) = d
	goto e
}
func Fn3764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var o, t, p, q, h, i, f, g, r, e, d, u, v, w, j, k int32
	var x, y, z, A, b, a, l, s, n int32
	o = *(*int32)(unsafe.Add(c, uint32(l0)))
	t = *(*int32)(unsafe.Add(c, uint32(l1)))
	p = o + t
	if t == 0 {
		goto d
	}
	if l3 == 0 {
		goto d
	}
	q = l2
	h = o
f:
	i = h + 1
	f = int32(*(*int8)(unsafe.Add(c, uint32(h))))
	g = f & 255
	if 0 <= f {
		goto g
	}
	if g == 128 {
		goto h
	}
	if g != 255 {
		goto i
	}
	b = 63733
	a = i
a:
	*(*int32)(unsafe.Add(c, uint32(q))) = b
	l = q + 4
	if uint32(p) <= uint32(a) {
		s = l
		n = a
		goto e
	}
	if uint32(l) < uint32(l2+l3<<2) {
		q = l
		h = a
		goto f
	}
	s = l
	n = a
e:
	*(*int32)(unsafe.Add(c, uint32(l0))) = n
	*(*int32)(unsafe.Add(c, uint32(l1))) = p - n
	return (s - l2) >> 2
d:
	s = l2
	n = o
	goto e
g:
	b = g
	a = i
	goto a
h:
	b = 8364
	a = i
	goto a
i:
	r = -1
	if uint32(p) <= uint32(i) {
		b = r
		a = i
		goto a
	}
	e = h + 2
	d = int32(*(*uint8)(unsafe.Add(c, uint32(h)+1)))
	if d == 127 {
		b = r
		a = e
		goto a
	}
	if uint32((d+1)&255) < 65 {
		b = r
		a = e
		goto a
	}
	if 6 <= uint32((f+86)&255) {
		goto j
	}
	if uint32(d) < 161 {
		goto b
	}
k:
	if 4294967287 < uint32(f) {
		goto l
	}
	v = -170
m:
	b = (v+g)*94 + d + 57183
	a = e
	goto a
b:
	w = g*192 + d
	j = w - 24832
	if uint32(j) < 6443 {
		goto c
	}
	k = w - 24768
	if uint32(j) <= 7870 {
		goto n
	}
	if uint32(j) < 16698 {
		goto c
	}
	if uint32(j) <= 16702 {
		goto o
	}
	if 80 < uint32(k-24080) {
		goto c
	}
	z = int32(*(*uint16)(unsafe.Add(c, uint32(k<<1)+uint32(_consts[48]))))
	b = z
	a = e
	goto a
j:
	if base.B2i32(160 < uint32(d))&base.B2i32(4294967288 <= uint32(f)) != 0 {
		goto k
	}
	if 6 < uint32((f+95)&255) {
		goto b
	}
	if 160 < uint32(d) {
		goto b
	}
	if base.I32_extend8_s(d) < 0 {
		goto p
	}
	u = -64
q:
	b = g*96 + d + u + 43110
	a = e
	goto a
p:
	u = -65
	goto q
l:
	v = -242
	goto m
c:
	A = int32(*(*uint16)(unsafe.Add(c, uint32(j<<1)+uint32(_consts[49]))))
	b = A
	a = e
	goto a
n:
	x = int32(*(*uint16)(unsafe.Add(c, uint32(k<<1)+uint32(_consts[50]))))
	b = x
	a = e
	goto a
o:
	y = int32(*(*uint16)(unsafe.Add(c, uint32(k<<1)+uint32(_consts[51]))))
	b = y
	a = e
	goto a
}
func Fn3879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, l, n, x, y, z, A, B, C, q, ab, ac, D, E, r, s int32
	var t, F, b, c, e, d, G, H, I, J, K, L, u, ad, ae, N int32
	var O, f, P, Q, R, af, ag, ah, v, o, p, S, T, U, V, W int32
	var X, w, ai, aj, Y, Z, g, h, aa, i, j int32
	k = l1 << 1
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l-n) < uint32(k) {
		goto d
	}
	r = n
	s = l
e:
	if l1 == 0 {
		i = r
		j = s
		goto a
	}
	t = l0
	F = l1
	b = r
	c = s
	e = k + 2
f:
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(d) <= 65535 {
		goto g
	}
	if uint32(d) <= 1114111 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	Fn3932(m, d, 2906, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	v = e - 4
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(v) <= uint32(o-p) {
		g = p
		h = o
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	T = 1
	U = o - S - 16
	V = int32(uint32(U) >> (uint(T) % 32))
	if uint32(v) < uint32(V) {
		goto i
	}
	W = v
j:
	X = W + U
	w = Fn9502(m, S, T, X, 17)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if w == 0 {
		i = p
		j = o
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = w
	Y = 16
	Z = w + Y
	g = Z + (p - aj) - Y
	h = Z + X
c:
	aa = F - 1
	if aa != 0 {
		t = t + 4
		F = aa
		b = g
		c = h
		e = e - 2
		goto f
	}
	i = g
	j = h
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	return
d:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	y = 1
	z = l - x - 16
	A = int32(uint32(z) >> (uint(y) % 32))
	if uint32(k) < uint32(A) {
		goto k
	}
	B = k
l:
	C = B + z
	q = Fn9502(m, x, y, C, 17)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if q == 0 {
		i = n
		j = l
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	D = 16
	E = q + D
	r = E + (n - ac) - D
	s = C + E
	goto e
k:
	B = A
	goto l
b:
	return
g:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(d)
	g = b + 2
	h = c
	goto c
h:
	if uint32(c-b) < uint32(e) {
		goto m
	}
	f = b
	P = c
n:
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(d)
	Q = int32(uint32(d)>>10) + 16320
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(Q)
	R = 8
	af = int32(uint32(d)>>(uint(R)%32))&3 | 220
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(af)
	ag = int32(uint32(Q)>>(uint(R)%32)) | 216
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(ag)
	g = f + 4
	h = P
	goto c
m:
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = c - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(e) < uint32(J) {
		goto o
	}
	K = e
p:
	L = K + I
	u = Fn9502(m, G, H, L, 17)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if u == 0 {
		i = b
		j = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = u
	N = 16
	O = u + N
	f = b - ae + O - N
	P = O + L
	goto n
o:
	K = J
	goto p
i:
	W = V
	goto j
}
func Fn3945(m *base.Module, l0 int32, l1 int32) {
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
	D = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -12
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + -8
	if C == 8 {
		goto d
	}
	n = 0
e:
	E = Fn9561(m, B, n, 9225993, c+-32)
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
	Fn11869(m, 0, 8914978, b)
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
	Fn11869(m, 0, 8893983, c+-48)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
h:
	Fn11872(m, 8467525, 0)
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
func Fn3948(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, O, P, Q, R, u, S, T, U, V, W, c, v, X, Y, h int32
	var i, Z, w, j, x, e, f, aa, y, ab, ac, z, k, A, l, g int32
	var ad, B, ae, b, af, C, ag, ah, ai, aj, ak, D, n, al, am, an int32
	var ao, E, ap, aq, ar, as, at, o, p, au, q, F, G, r, H, av int32
	var aw, ax, ay, az, s, I, J, t, K, aA, aB, aC, aD, aE, d, aF int32
	var aG, L, aH, aI int32
	_, _, _, _, _, _, _ = P, U, W, X, ar, aA, aC
	N = m.G0
	m.G0 = N - 32
	O = m.G0
	if O < 0 {
		goto h
	}
	if 2 <= l2 {
		goto i
	}
j:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if R == 0 {
		goto k
	}
	W = 25636484
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v == 0 {
		goto l
	}
	h = v
m:
	i = *(*int32)(unsafe.Add(a, _consts[53]))
	Z = *(*int32)(unsafe.Add(a, _consts[54]))
	w = *(*int32)(unsafe.Add(a, uint32(i+(Z|h)<<2)))
	if w == -1 {
		goto n
	}
	j = w + i
	x = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if x == c {
		l = j
		goto c
	}
	e = j
	f = x
o:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aa != h {
		goto b
	}
	if f == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y != ab {
		goto b
	}
	ac = Fn27942(m, f+16, c+16, y)
	a = m.M
	if ac == 0 {
		l = e
		goto c
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z == -1 {
		goto p
	}
	k = z + i
	A = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if A != c {
		e = k
		f = A
		goto o
	}
	l = k
c:
	g = l
d:
	if g == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, _consts[55]))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if ad != ae {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(B)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(C)+856))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+176))
	m.T0[ah].(func(*base.Module, int32))(m, C)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if aj != 1 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(ak)))
	n = 0
	al = *(*int32)(unsafe.Add(a, uint32(D)+856))
	am = *(*int32)(unsafe.Add(a, uint32(al)+208))
	an = m.T0[am].(func(*base.Module, int32, int32, int32, int32) int32)(m, D, n, n, n)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 1 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	ar = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, E, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
q:
	aC = 25539228
	aD = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = aD - 1
e:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aE)
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != 0 {
		goto s
	}
t:
	aI = m.G0
	m.G0 = aI + 32
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	P = 25539220
	Q = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = Q - 1
	goto j
k:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(u)+8))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = m.T0[T].(func(*base.Module, int32, int32) int32)(m, u, l1)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		goto r
	}
a:
	return
l:
	X = Fn11765(m, c)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = Y
	goto m
n:
	g = 0
	goto d
p:
	g = 0
	goto d
f:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o < p {
		goto u
	}
	q = p - -64
	F = o + 1
	if F < q {
		goto v
	}
	G = F
w:
	r = q + (p^-1+G)&-64
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if av == 1 {
		goto x
	}
	ay = Fn9490(m, H, 4, r, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	s = ay
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	J = I
	t = s + I<<2
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 4
	K = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + K
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	aA = 25539232
	aB = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = aB + K
	goto q
u:
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = o
	t = au
	goto z
v:
	G = q
	goto w
x:
	aw = Fn9491(m, H, 4, r, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	s = aw
	goto y
s:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aF&64 != 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	L = aG - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto g
	}
	Fn9438(m, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto t
}
func Fn3992(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, r, b, s, t, u, k, v, w, x, g, h, y, z, A, B int32
	var C, D, E, l, F, G, H, I, n, c, J, K, o, p, L, N int32
	var O, P, d, Q, R, S, f, T, U, e, V, q, W, X, i int32
	j = 0
	r = m.G0
	b = r - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	u = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 68
	if t == 8 {
		goto e
	}
	k = j
f:
	v = Fn9561(m, s, k, 8556645, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	h = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if h == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(B) <= 1 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if F == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = Fn9488(m, 2, n, 24)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n << 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(K)))
	p = c + 16
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	O = *(*int32)(unsafe.Add(a, uint32(o)+856))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	d = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, p, L, N)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if R&64 != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S != 1 {
		goto c
	}
	f = Fn9490(m, c, 1, d, 24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = U & -513
	i = f
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
b:
	m.G0 = b + 80
	return
e:
	k = l0 + 16
	goto f
a:
	return
g:
	y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	Fn11869(m, 0, 8914978, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
h:
	C = *(*int32)(unsafe.Add(a, uint32(g)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	G = *(*int32)(unsafe.Add(a, uint32(g)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	Fn11869(m, 0, 8893983, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
c:
	e = Fn9485(m, d&-8+24)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	q = d + 1
	if q != 0 {
		goto j
	}
k:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if W&64 != 0 {
		i = e
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = X - 1
	i = e
	goto d
j:
	base.MemoryCopy(m, e+16, p, q)
	goto k
}
func Fn4194(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, k, x, l, y, z, b, e, n, A, o, B, C, D, g, E int32
	var f, F, p, G, H, j, h, I, q, i, r, J, s, K, t, L int32
	var c, u, N, v, O, P, w, Q, R, S, T, U int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if uint32(k) <= uint32(d) {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, _consts[61]))
	y = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if uint32(y) <= uint32(d) {
		goto h
	}
i:
	b = l2 + d
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if uint32(n) <= uint32(e) {
		goto j
	}
k:
	o = *(*int32)(unsafe.Add(a, _consts[61]))
	B = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if uint32(B) <= uint32(e) {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e + l2
	Fn4193(m, b, l1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g == 0 {
		goto c
	}
	if g&1 != 0 {
		goto n
	}
	i = g + l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	r = *(*int32)(unsafe.Add(a, uint32(i)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if J == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r | 64
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = K & -257
p:
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = L & -33
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if uint32(u) <= uint32(c) {
		goto q
	}
r:
	v = *(*int32)(unsafe.Add(a, _consts[61]))
	O = *(*int32)(unsafe.Add(a, uint32(v)+128))
	if uint32(O) <= uint32(c) {
		goto s
	}
e:
	w = c + l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	Fn4184(m, w, l1, l2, 3177, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	Fn4197(m, b+28, l1, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	return
t:
	Fn4236(m, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn12098(m, T, -1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(d) <= uint32(k+x) {
		goto b
	}
	goto g
h:
	z = *(*int32)(unsafe.Add(a, uint32(l)+132))
	if uint32(d) < uint32(z) {
		goto b
	}
	goto i
j:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(e) <= uint32(n+A) {
		goto b
	}
	goto k
l:
	C = *(*int32)(unsafe.Add(a, uint32(o)+132))
	if uint32(e) < uint32(C) {
		goto b
	}
	goto m
a:
	return
n:
	E = *(*int32)(unsafe.Add(a, _consts[63]))
	f = E + g&-2
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if F != 0 {
		goto u
	}
	p = Fn4238(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f == p {
		goto v
	}
	q = p
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	goto c
v:
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = H + 17
	h = Fn4222(m, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if h == 0 {
		goto t
	}
	if j != 0 {
		goto x
	}
y:
	*(*int64)(unsafe.Add(a, uint32(h))) = 2018634629121
	q = h
	goto w
x:
	base.MemoryCopy(m, h, f, j)
	goto y
o:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r | 320
	goto p
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(c) <= uint32(u+N) {
		goto d
	}
	goto r
s:
	P = *(*int32)(unsafe.Add(a, uint32(v)+132))
	if uint32(c) < uint32(P) {
		goto d
	}
	goto e
	goto e
}
func Fn4506(m *base.Module, l0 int32, l1 int32) {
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
	D = Fn9627(m, n, b+32, b+12, b+8)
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
	Fn9525(m, o, 1, h, p, n)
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
	Fn9524(m, k, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 0
	Fn9525(m, 1, g, g, g, g)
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
	if base.I32_wrap_i64(x) == 25637016 {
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
	Fn11869(m, 0, 8893807, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn9622(m, b+12)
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
	Fn11207(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	Fn9622(m, c)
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
	Fn11207(m, f)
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
	Fn11591(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
t:
	Fn11591(m, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
o:
	u = Fn9469(m)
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
func Fn4633(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, k, O, P, u, Q, R, f, b, S, T, g, U, v, V, l int32
	var n, w, x, y, h, z, i, A, W, o, X, Y, Z, p, aa, ab int32
	var B, ac, ad, ae, C, af, D, E, ag, F, G, H, ah, ai, I, j int32
	var q, aj, c, e, ak, al, J, am, an, K, r, ao, ap, aq, s, ar int32
	var as, at, L, d, N, au int32
	_ = ap
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 2 {
		goto h
	}
	f = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[64]))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S == 8 {
		goto i
	}
	o = b
j:
	if o == 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Fn9525(m, 3, 1, Y+16, 0, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return
l:
	N = 0
	Fn11869(m, N, 8479551, N)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	return
e:
	q = I + 16
	aj = m.G0
	c = aj - 144
	m.G0 = c
	e = -1
	if j == 0 {
		d = e
		goto b
	}
	if q == 0 {
		d = e
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)+256))
	if ak != 0 {
		d = e
		goto b
	}
	al = Fn27948(m, q, 8631711)
	a = m.M
	if al == 0 {
		goto m
	}
	r = q
n:
	ao = Fn27955(m, r)
	a = m.M
	if uint32(ao-101) < 4294967167 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	ap = Fn27315(m, c+16, 24329904, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	s = Fn27097(m, j, c+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if s == 0 {
		d = e
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)+28))
	Fn27076(m, s)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 1 {
		goto o
	}
	L = 0
p:
	d = L
b:
	m.G0 = c + 144
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	return
f:
	G = *(*int32)(unsafe.Add(a, _consts[65]))
	H = 0
	Fn8924(m, H, 8192, 8910371, H)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if G == 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(G-16)))
	I = F
	j = ai
	goto e
g:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(af-16)))
	if D != 0 {
		I = C
		j = D
		goto e
	}
	E = 0
	Fn11869(m, E, 8915501, E)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return
q:
	Fn9524(m, 1, 2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	return
h:
	if t != 1 {
		goto q
	}
	k = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 6 {
		goto r
	}
	u = Fn9542(m, k, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if u != 0 {
		F = u
		goto f
	}
	Fn9525(m, 9, 1, 0, 4, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
r:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	F = P
	goto f
a:
	return
c:
	p = l0 - -64
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa == 6 {
		goto s
	}
	B = Fn9542(m, p, 2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if B != 0 {
		C = B
		goto g
	}
	Fn9525(m, 9, 2, 0, 4, p)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return
i:
	if b == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if g == b {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if U&1 != 0 {
		goto t
	}
	y = g
u:
	h = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = base.B2i32(h == b)
	if h == b {
		i = z
		goto d
	}
	if h != 0 {
		y = h
		goto u
	}
	i = z
d:
	A = i
v:
	if A != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[64]))
	o = W
	goto j
t:
	v = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if v == 0 {
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+288))
	l = V
	n = v - 1
x:
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	x = base.B2i32(w == b)
	if w == b {
		i = x
		goto d
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto x
	}
	i = x
	goto d
w:
	A = 0
	goto v
k:
	Fn9525(m, 9, 1, 0, 18, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return
s:
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	C = ab
	goto g
m:
	J = Fn27303(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if 41 < uint32(J) {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(J<<3)+uint32(_consts[66])))
	K = an
z:
	r = K
	goto n
y:
	K = 9355702
	goto z
o:
	L = -1
	goto p
}
func Fn4636(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, e, q, j, L, N, r, O, P, f, b, Q, R, g, S, s int32
	var T, k, l, t, u, v, h, w, i, x, U, n, V, W, X, o int32
	var Y, Z, y, aa, ab, ac, z, ad, A, B, ae, C, D, E, af, ag int32
	var d, F, G, ah, ai, aj, ak, al, p, c, am, an, H, ao, I, J int32
	var ap, aq int32
	K = m.G0
	e = K - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 2 {
		goto j
	}
	f = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[64]))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Q == 8 {
		goto k
	}
	n = b
l:
	if n == 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9525(m, 3, 1, W+16, 0, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	return
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	Fn9438(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
p:
	J = 0
	Fn11869(m, J, 8479551, J)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
f:
	G = F + 16
	ah = Fn27955(m, G)
	a = m.M
	ai = Fn27107(m, d, G, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if 0 < ai {
		goto n
	}
	if d == 0 {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+732))
	if ak == 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+724))
	p = al
g:
	c = Fn4567(m, p)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 16
	Fn8924(m, 0, 2, 8575593, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if H&64 != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	I = ao - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto c
	}
	if H&128 == 0 {
		goto o
	}
	Fn27978(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	D = *(*int32)(unsafe.Add(a, _consts[65]))
	E = 0
	Fn8924(m, E, 8192, 8910371, E)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if D == 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(D-16)))
	d = ag
	F = C
	goto f
i:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(ad-16)))
	if A != 0 {
		d = A
		F = z
		goto f
	}
	B = 0
	Fn11869(m, B, 8915501, B)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
s:
	Fn9524(m, 1, 2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
j:
	if q != 1 {
		goto s
	}
	j = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 6 {
		goto t
	}
	r = Fn9542(m, j, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if r != 0 {
		C = r
		goto h
	}
	Fn9525(m, 9, 1, 0, 4, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
t:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	C = N
	goto h
a:
	return
d:
	o = l0 - -64
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Y == 6 {
		goto u
	}
	y = Fn9542(m, o, 2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if y != 0 {
		z = y
		goto i
	}
	Fn9525(m, 9, 2, 0, 4, o)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
k:
	if b == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if g == b {
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if S&1 != 0 {
		goto v
	}
	v = g
w:
	h = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.B2i32(h == b)
	if h == b {
		i = w
		goto e
	}
	if h != 0 {
		v = h
		goto w
	}
	i = w
e:
	x = i
x:
	if x != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[64]))
	n = U
	goto l
v:
	s = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if s == 0 {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+288))
	k = T
	l = s - 1
z:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	u = base.B2i32(t == b)
	if t == b {
		i = u
		goto e
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto z
	}
	i = u
	goto e
y:
	x = 0
	goto x
m:
	Fn9525(m, 9, 1, 0, 18, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
u:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	z = Z
	goto i
q:
	p = 9327185
	goto g
r:
	p = 9301590
	goto g
}
func Fn4870(m *base.Module, l0 int32) int32 {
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
	al = Fn27955(m, k)
	a = m.M
	G = Fn27943(m, k, 47, al+1)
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
	aA = Fn27942(m, n+16, d+16, Q)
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
	Fn27978(m, b)
	a = m.M
	return s
l:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = ah - 1
	h = Fn9485(m, g&-8+24)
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
	f = Fn9485(m, e&-8+24)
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
	I = Fn11779(m, t, e, 9215187, 1, H+16, ao)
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
	Fn9438(m, i)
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
	Fn27978(m, i)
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
	Fn9438(m, b)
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
	Fn27978(m, b)
	a = m.M
	return 0
p:
	av = Fn11765(m, d)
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
	aH = Fn27942(m, q+16, b+16, X)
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
	aC = Fn11765(m, b)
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
func Fn5343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, K, b, r, L, s, N, t, O, u, v, w, x, P, e, y int32
	var Q, R, z, S, A, c, B, f, C, T, U, V, g, D, E, F int32
	var W, X, G, Y, Z, d, h, aa, l, ab, n, H, i, ac, I, o int32
	var j, p, ad, ae, af, J, ag, ah, q int32
	k = 0
	K = m.G0
	b = K - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	r = 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != r {
		goto e
	}
	t = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 7 {
		goto f
	}
	u = 9
	v = t
	w = 6
	x = 1
g:
	Fn9525(m, u, x, 0, w, v)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = -1
b:
	m.G0 = b + 16
	return q
f:
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	y = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if y == 0 {
		q = -1
		goto b
	}
	Q = Fn27955(m, l2)
	a = m.M
	Fn5440(m, b, y<<1, l2, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if z != 0 {
		goto h
	}
i:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ah
	q = 0
	goto b
e:
	s = 1
	Fn9524(m, s, s)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		u = r
		v = k
		w = k
		x = 0
		goto g
	}
a:
	return 0
h:
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	A = 0
	c = S
	B = A
	f = A
	C = z
j:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if T&4 != 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = U
	D = V
	E = f
	F = c + 24
l:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch W {
	case 0:
		goto m
	default:
		G = c
	case 10:
		goto n
	}
o:
	if g != 0 {
		goto p
	}
	Z = m.G0
	d = Z - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	h = Fn9111(m, d+16, 64, 8961680, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	if l == 0 {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = ab + h
	H = 1
	i = Fn9493(m, n+H, H)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	o = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if o != 0 {
		goto r
	}
s:
	if h == 0 {
		j = i
		p = n
		goto c
	}
	base.MemoryCopy(m, i+o, d+16, h)
	j = i
	p = n
c:
	Fn5441(m, b, j, p)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if l != 0 {
		goto t
	}
d:
	m.G0 = d + 80
u:
	Fn5478(m, b, G, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
m:
	J = C - 1
	if J != 0 {
		c = F
		B = g
		f = E
		C = J
		goto j
	}
	goto i
k:
	g = B
	D = f
	E = f + 1
	F = c + 16
	goto l
n:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	G = X + 8
	goto o
p:
	Fn5481(m, b, g, l1, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto u
q:
	j = d + 16
	p = h
	goto c
r:
	base.MemoryCopy(m, i, I+16, o)
	goto s
t:
	Fn9438(m, j)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[67])))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[68])))
	if u != 2 {
		goto f
	}
	v = Fn5910(m, b, 9350505, 16)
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
	Q = Fn5926(m, l0, l1, l2, base.B2i32(e == 3))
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
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[69])))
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
	W = Fn5545(m, i)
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
	Z = Fn5443(m, q, 0, 1)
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
	k = Fn9240(m, ab, l1, l2)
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
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[70]))) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[67]))) = af
	return 0
j:
	if b == 0 {
		goto d
	}
	F = Fn5545(m, b)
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
	I = Fn5443(m, b, 0, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	g = Fn9240(m, K, l1, l2)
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
	x = Fn5545(m, b)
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
	A = Fn5443(m, b, 0, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	f = Fn9240(m, C, l1, l2)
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
	O = Fn5926(m, l0, l1, l2, 1)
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
func Fn6172(m *base.Module, l0 int32, l1 int32) {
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
	s = *(*int32)(unsafe.Add(a, _consts[13]))
	if s != 0 {
		goto o
	}
p:
	t = 0
	Fn11869(m, t, 8491073, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return
o:
	S = *(*int32)(unsafe.Add(a, uint32(s)+16))
	T = *(*int32)(unsafe.Add(a, _consts[71]))
	if S == T {
		goto b
	}
	goto p
a:
	return
e:
	Fn9525(m, O, Q, N, 0, P)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
h:
	v = 1
	Fn9524(m, v, v)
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
	ad = *(*int32)(unsafe.Add(a, _consts[15]))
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
	an = Fn11311(m, 25636660, am)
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
	as = Fn11325(m, 25636660, ar)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	k = au
	goto n
}
func Fn6328(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, i, r, s, t, u, v, w, x, y, z, c int32
	var j, f, A, g, B, k, C, D, E, F, G, d, h, H, I, l int32
	var J, K, e, L, N int32
	_, _ = s, x
	n = m.G0
	b = n - 304
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	p = Fn9560(m, o, 9289563, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if i == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[73]))
	if r == 2 {
		goto f
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if v != 1 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if w&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9121310
	x = Fn9111(m, b+48, 256, 8462089, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn6315(m, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 304
	return
a:
	return
c:
	c = *(*int32)(unsafe.Add(a, _consts[72]))
	if c != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	G = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	d = i
d:
	if d == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[72]))
	if h == 0 {
		e = d
		goto e
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if H&64 != 0 {
		e = d
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	l = I - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	if l != 0 {
		e = d
		goto e
	}
	Fn9438(m, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = K
e:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if L&64 == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[72])) = e
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 9121310
	s = Fn9111(m, b+48, 256, 8776032, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn6317(m, 2, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto g
h:
	j = c + 16
	f = Fn27955(m, j)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f != A {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if E&64 != 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	d = i
	goto d
k:
	g = Fn9485(m, f&-8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	k = g + 16
	if f != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(k+f))) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = D
	goto d
m:
	base.MemoryCopy(m, k, j, f)
	goto n
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	d = i
	goto d
i:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = N + 1
	goto j
}
func Fn6436(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, i, j, k, l, n, c, o, p, d, e, q, r, s int32
	var f, t, u, v, w int32
	g = m.G0
	b = g - 352
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[77]))
	i = *(*int32)(unsafe.Add(a, _consts[78]))
	j = *(*int32)(unsafe.Add(a, _consts[79]))
	base.MemoryFill(m, b+20, int32(0), int32(332))
	k = *(*int32)(unsafe.Add(a, _consts[80]))
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, 8468958, 16, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 22852560
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	c = Fn9617(m, b+20, 0, 536870912)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Fn9618(m, c, 3, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 4920
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 4921
	d = 25549932
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = d
	base.MemoryCopy(m, d, int32(23221520), int32(104))
	*(*int32)(unsafe.Add(a, _consts[82])) = 4922
	*(*int32)(unsafe.Add(a, _consts[83])) = 4923
	*(*int32)(unsafe.Add(a, _consts[84])) = 4924
	*(*int32)(unsafe.Add(a, _consts[85])) = 4925
	*(*int32)(unsafe.Add(a, _consts[86])) = 4926
	*(*int32)(unsafe.Add(a, _consts[87])) = 4927
	*(*int32)(unsafe.Add(a, _consts[88])) = 4928
	*(*int32)(unsafe.Add(a, _consts[89])) = 4929
	*(*int32)(unsafe.Add(a, _consts[90])) = 4930
	*(*int32)(unsafe.Add(a, _consts[91])) = 4931
	*(*int32)(unsafe.Add(a, _consts[92])) = 4932
	*(*int32)(unsafe.Add(a, _consts[93])) = 4933
	*(*int32)(unsafe.Add(a, _consts[94])) = 4934
	*(*int32)(unsafe.Add(a, _consts[95])) = 72
	*(*int32)(unsafe.Add(a, _consts[96])) = 4935
	*(*int32)(unsafe.Add(a, _consts[97])) = 4936
	*(*int32)(unsafe.Add(a, _consts[98])) = 4937
	e = 0
	*(*int32)(unsafe.Add(a, _consts[99])) = e
	base.MemoryFill(m, b+20, e, int32(332))
	q = *(*int32)(unsafe.Add(a, _consts[80]))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, 8586329, 17, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	t = Fn9617(m, b+20, c, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = t
	v = *(*int32)(unsafe.Add(a, _consts[81]))
	Fn390(m, v, 4938)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = b + 352
		return 0
	}
a:
	return 0
}
func Fn6485(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, e, b, p, y, z, A, B, C, q, D, E, F, j, G, H int32
	var I, r, J, K, L, N, O, P, c, Q, R, S, T, U, k, s int32
	var t, g, l, V, W, n, u, X, Y, Z, d, v, w, aa, h, f int32
	var ab, i, ac, ad, ae, x, af int32
	_, _, _ = E, H, O
	o = 0
	e = m.G0
	b = (e - 448) & -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	p = 32
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 56
	z = Fn9560(m, y, 8702227, b+p)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(q-65) <= 4294967246 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if j == 0 {
		goto b
	}
	if 4294967246 < uint32(j-65) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[101]))
	H = Fn9980(m, G, 8735332, 0)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		m.G0 = e
		return
	}
a:
	return
e:
	B = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn6476(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.G0 = e
	return
f:
	D = *(*int32)(unsafe.Add(a, _consts[101]))
	E = Fn9980(m, D, 8735489, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.G0 = e
	return
b:
	r = b - -64
	base.MemoryFill(m, r, int32(0), int32(384))
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	K = Fn27351(m, r, J, j, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, _consts[102]))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q != 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = U + 448
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(k) < uint32(s) {
		goto i
	}
	t = k
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	g = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if g != 0 {
		goto k
	}
	X = Fn9447(m, c, 18)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = X
c:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1649267441664
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	v = 16
	w = b - -64
	base.MemoryCopy(m, d+v, w, int32(384))
	aa = m.G0
	h = aa - v
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	f = 0
l:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(ab+f))) = uint8(i)
	ac = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(ac+f+1))) = uint8(i)
	ad = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(ad+f+2))) = uint8(i)
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(ae+f+3))) = uint8(i)
	x = f + 4
	if 384 != x {
		f = x
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+400)) = uint8(af)
	m.G0 = e
	return
g:
	N = *(*int32)(unsafe.Add(a, _consts[101]))
	O = Fn9980(m, N, 8590594, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.G0 = e
	return
h:
	R = *(*int32)(unsafe.Add(a, uint32(c)+208))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, 448)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = S
	goto c
i:
	t = s
	goto j
m:
	Fn9435(m, 8903246)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l != 0 {
		goto n
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = l
	d = g
	goto c
n:
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = *(*int32)(unsafe.Add(a, uint32(g)+444))
	n = V ^ (W ^ (g + 444))
	u = 8
	if l != int32(uint32((n^base.I32_rotr(n, int32(16)))&-16711936)>>(uint(u)%32))^base.I32_rotr(n, u) {
		goto m
	}
	goto d
	goto d
}
func Fn6714(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, h, N, O, l, r, n, y, P, z, Q, s, R, A, t, u int32
	var v, S, o, B, C, D, E, b, T, i, U, F, V, W, c, X int32
	var Y, d, e, w, x, G, H, j, k, Z, I, aa, J, p, f, q int32
	var ab, ac, g, ad, ae, K, af int32
	L = m.G0
	h = L - 16
	m.G0 = h
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = l - 4152
	n = *(*int32)(unsafe.Add(a, uint32(r)))
	if n == 0 {
		goto j
	}
	z = 1
	Q = *(*int32)(unsafe.Add(a, uint32(l-4148)))
	if Q != z {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l-4128)))
	if s == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if R != 23125776 {
		goto c
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	t = h + 12
	u = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if u == A {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+56))
	if v == 0 {
		goto e
	}
	if t == 0 {
		D = v
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)+60))
	B = S
	C = v
l:
	*(*int32)(unsafe.Add(a, uint32(t))) = B
	D = C
k:
	E = D
m:
	b = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if b == 0 {
		goto n
	}
	i = Fn9485(m, b&-8+24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	F = i + 16
	if b != 0 {
		goto o
	}
p:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(b+F))) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	d = i
	e = W
f:
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x == w {
		p = d
		f = e
		q = w
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(G) <= uint32(x) {
		p = d
		f = e
		q = w
		goto d
	}
	H = x + 1
	j = G - H
	k = Fn9485(m, j&-8+24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	I = k + 16
	if j != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(j+I))) = uint8(aa)
	g = d
g:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ad&64 != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	K = ae - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto a
	}
	Fn9438(m, g)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
a:
	m.G0 = h + 16
	return
i:
	Fn9523(m)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		goto a
	}
b:
	return
j:
	y = 0
	Fn11869(m, y, 8894106, y)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ab&64 != 0 {
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ac + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	if q != 0 {
		goto a
	}
	g = p
	goto g
h:
	p = 0
	f = J
	q = z
	goto d
c:
	c = *(*int32)(unsafe.Add(a, uint32(l-4160)))
	if c == 0 {
		J = n
		goto h
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if X&64 != 0 {
		d = c
		e = n
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
	d = c
	e = n
	goto f
e:
	o = 0
	if t == o {
		E = o
		goto m
	}
	B = o
	C = o
	goto l
n:
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	J = T
	goto h
o:
	base.MemoryCopy(m, F, E, b)
	goto p
q:
	base.MemoryCopy(m, I, e+H+16, j)
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	if q == 0 {
		g = p
		goto g
	}
	goto a
	goto a
}
func Fn6858(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, e, D, E, F, d, G, n, H, I, g, f, o, J, K int32
	var L, p, j, q, N, c, r, s, O, P, h, t, Q, u, v, w int32
	var R, k, x, S, i, T, U, y, V, W, X, z, Y, Z, aa, ab int32
	var A, l, ac, ad, ae, af, ag, B, ah, ai, aj int32
	var ak int64
	_ = aa
	C = m.G0
	b = C - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	E = Fn9560(m, D, 8744695, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto b
	}
	d = e - 16
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if G != 0 {
		goto b
	}
	n = e - 8
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if 0 <= H {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = -1
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if g != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e-12))) = 0
b:
	m.G0 = b + 32
	return
a:
	return
f:
	f = e - 12
	o = Fn9499(m, g, 16, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	K = Fn11253(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	q = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if q == p {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+16))
	c = N
	r = 0
	s = q
g:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if O&4 != 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = P
	t = c + 24
i:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if Q == 0 {
		goto d
	}
	if h == 0 {
		goto j
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if X != 0 {
		goto k
	}
l:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = Fn11283(m, Z, h, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	A = s - 1
	if A != 0 {
		c = t
		r = h
		s = A
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == g {
		goto m
	}
	if l == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = Fn9486(m, ac, l<<4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	B = ad
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = B
m:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9568(m, e, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn11796(m, b+8)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
c:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn9438(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	B = 0
	goto n
h:
	h = r
	t = c + 16
	goto i
j:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u&65280 == 0 {
		i = c
		goto e
	}
	if u&255 == 10 {
		goto o
	}
	k = c
p:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
	i = k
e:
	ak = *(*int64)(unsafe.Add(a, uint32(i)))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	y = T + U<<4
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(y))) = ak
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
	goto d
o:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = v + 8
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if R == 0 {
		i = w
		goto e
	}
	k = w
	goto p
k:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Y + 1
	goto l
}
func Fn7302(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, p, W, q, X, r, i, Y, s, Z, t, u, v, w, aa int32
	var j, ab, d, ac, ad, k, ae, e, af, x, ag, y, ah, z, A, ai int32
	var l, aj, f, ak, B, n int32
	var al, o, g float64
	var C, D, E, F, G, H, I, am, J, an, ao, K, ap, aq, h, L int64
	var N, ar, O, P, Q, R, as, at, au, S, T, U, V, av int64
	_ = ac
	c = m.G0
	b = c + -64
	m.G0 = b
	p = 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if W != p {
		goto e
	}
	i = l0 + 48
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y == 5 {
		goto f
	}
	s = 1
	o = Fn9551(m, i, s)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if base.F64_eq(o, o) != 0 {
		g = o
		goto c
	}
	t = s
	u = i
	v = 9
	w = 20
g:
	Fn9525(m, v, t, 0, w, u)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
c:
	j = c + -32
	ab = m.G0
	d = ab - 16
	m.G0 = d
	if j != 0 {
		goto h
	}
i:
	m.G0 = d + 16
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	k = c + -16
	ae = m.G0
	e = ae - 16
	m.G0 = e
	af = *(*int32)(unsafe.Add(a, _consts[103]))
	x = Fn27713(m, af, 1, e+8)
	a = m.M
	if x != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	G = *(*int64)(unsafe.Add(a, uint32(e)+8))
	H = 1000000000
	I = base.I64_div_u_s(G, H)
	*(*int64)(unsafe.Add(a, uint32(k))) = I
	am = G - I*H
	*(*uint32)(unsafe.Add(a, uint32(k)+8)) = uint32(am)
k:
	m.G0 = e + 16
	if base.F64_le(g, float64(1.8446744073e+10))&base.F64_ge(g, float64(0)) == 0 {
		goto l
	}
	J = base.I64_trunc_sat_f64_u(base.F64_mul(g, float64(1e+09)))
	an = *(*int64)(unsafe.Add(a, uint32(b)+40))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+32))
	K = an*1000 + ao*1000000000
	if uint64(J) < uint64(K) {
		goto m
	}
	ap = int64(*(*int32)(unsafe.Add(a, uint32(b)+56)))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+48))
	h = J - K
	L = 1000000000
	N = base.I64_div_u_s(h, L)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	ar = h - N*L
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(ar)
	z = Fn27707(m, c+-48)
	a = m.M
	if z != 0 {
		goto n
	}
	A = 0
o:
	if A == 0 {
		goto d
	}
p:
	ai = *(*int32)(unsafe.Add(a, _consts[104]))
	if ai != 27 {
		goto q
	}
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	l = c + -16
	aj = m.G0
	f = aj - 16
	m.G0 = f
	ak = *(*int32)(unsafe.Add(a, _consts[103]))
	B = Fn27713(m, ak, 1, f+8)
	a = m.M
	if B != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	P = *(*int64)(unsafe.Add(a, uint32(f)+8))
	Q = 1000000000
	R = base.I64_div_u_s(P, Q)
	*(*int64)(unsafe.Add(a, uint32(l))) = R
	as = P - R*Q
	*(*uint32)(unsafe.Add(a, uint32(l)+8)) = uint32(as)
s:
	m.G0 = f + 16
	at = int64(*(*int32)(unsafe.Add(a, uint32(b)+56)))
	au = *(*int64)(unsafe.Add(a, uint32(b)+48))
	S = at - ap + (au-aq)*1000000000
	if uint64(h) <= uint64(S) {
		goto d
	}
	T = h - S
	U = 1000000000
	V = base.I64_div_u_s(T, U)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	av = T - V*U
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(av)
	n = Fn27707(m, c+-48)
	a = m.M
	if n != 0 {
		goto t
	}
u:
	if n != 0 {
		goto p
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
e:
	q = 1
	Fn9524(m, q, q)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		r = 0
		t = r
		u = 0
		v = p
		w = r
		goto g
	}
a:
	return
f:
	al = *(*float64)(unsafe.Add(a, uint32(i)))
	g = al
	goto c
h:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	ac = Fn27713(m, 0, 1000, d+8)
	a = m.M
	C = *(*int64)(unsafe.Add(a, uint32(d)+8))
	D = 1000000000
	E = base.I64_div_u_s(C, D)
	*(*int64)(unsafe.Add(a, uint32(j))) = E
	ad = base.I32_div_u_s(base.I32_wrap_i64(C-E*D), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(ad)
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[104])) = x
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(b))) = 18446744073
	Fn9533(m, 1, 8429317, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
m:
	y = 0
	Fn8924(m, y, 2, 8820150, y)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	*(*int32)(unsafe.Add(a, _consts[104])) = z
	A = -1
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	*(*int32)(unsafe.Add(a, _consts[104])) = B
	goto s
t:
	*(*int32)(unsafe.Add(a, _consts[104])) = n
	goto u
}
func Fn7513(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, O, x, P, p, Q, R, y, z, S, q, A, T, r, s, t int32
	var u, U, B, V, d, e, W, b, X, f, C, Y, D, E, F, g int32
	var c, G, H, Z, I, aa, h, v, J, ab, ac, ad, w, ae, i, K int32
	var L, j, k, af, N, ag, l, n, ah, ai, aj, ak, al, am int32
	var an, ao int64
	o = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if O != 2 {
		goto e
	}
	p = l0 + 48
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Q == 6 {
		goto f
	}
	y = 1
	z = Fn9542(m, p, y)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if z != 0 {
		q = z
		goto c
	}
	r = 4
	s = p
	t = y
	u = 9
d:
	Fn9525(m, u, t, 0, r, s)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return
g:
	B = 16
	V = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	W = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b = Fn9488(m, W, B, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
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
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if af == 0 {
		l = j
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(k)))
	N = b + j<<4
	ag = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(N))) = ao
	l = j + 1
b:
	n = Fn7509(m, q+B, V, b, l, -1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if n != 0 {
		goto j
	}
k:
	return
e:
	x = 2
	Fn9524(m, x, x)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		r = o
		s = o
		t = o
		u = 1
		goto d
	}
a:
	return
c:
	A = l0 - -64
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if T == 7 {
		goto g
	}
	r = 6
	s = A
	t = 2
	u = 9
	goto d
f:
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	q = R
	goto c
h:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = 1
	E = Y << (uint(D) % 32) & 8
	F = E ^ 24
	g = d
	c = C
	G = f & -2
l:
	H = c + 8
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if Z != 0 {
		goto m
	}
	h = g
n:
	v = c + (0 - E)
	J = v + 32
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ab != 0 {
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
	an = *(*int64)(unsafe.Add(a, uint32(c)))
	I = b + g<<4
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(I))) = an
	h = g + 1
	goto n
o:
	ac = *(*int32)(unsafe.Add(a, uint32(v+24)))
	ad = *(*int32)(unsafe.Add(a, uint32(v+28)))
	w = b + h<<4
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(w))) = ac
	i = h + 1
	goto p
j:
	aj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ak = Fn8985(m, n+16, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn9438(m, n)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak
	goto k
}
func Fn7559(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, E, h, b, F, G, p, d, q, e, H, r, I, J, i, j int32
	var K, L, ag, N, O, k, s, P, Q, ah, R, ai, t, u, v, w int32
	var S, T, U, aj, V, l, x, W, X, ak, Y, al, Z, aa, ab, am int32
	var f, y, z, A, ac, ad, ae, an, B, C, ao, c, ap, n, D, aq int32
	var g, af int32
	o = Fn27955(m, l2)
	a = m.M
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if E != 0 {
		goto e
	}
f:
	return
e:
	h = E
	b = l1
g:
	if o == 0 {
		goto h
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if F == 0 {
		goto i
	}
	G = 1
	p = b + G
	d = l2
	q = o - G
	e = F
j:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if e != H {
		i = d
		j = e
		goto c
	}
	if H == 0 {
		i = d
		j = e
		goto c
	}
	if q == 0 {
		i = d
		j = e
		goto c
	}
	r = 1
	I = d + r
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if J != 0 {
		p = p + r
		d = I
		q = q - r
		e = J
		goto j
	}
	i = I
	j = 0
c:
	K = i
	L = j
k:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	N = L - ag
l:
	if N != 0 {
		goto m
	}
	t = b + o
n:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if u == 9 {
		goto d
	}
	if u == 32 {
		goto d
	}
	if u != 58 {
		goto o
	}
	v = h
	w = b
p:
	S = v & 255
	if int32(1)<<(uint(S)%32)&9217 != 0 {
		goto q
	}
	T = 0
r:
	if T != 0 {
		goto s
	}
	U = w + 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	v = aj
	w = U
	goto p
b:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if af != 0 {
		h = af
		b = g
		goto g
	}
	goto f
h:
	N = 0
	goto l
i:
	K = l2
	L = 0
	goto k
m:
	O = h
	k = b
t:
	s = O & 255
	if int32(1)<<(uint(s)%32)&9217 != 0 {
		goto u
	}
	P = 0
v:
	if P == 0 {
		goto w
	}
	R = base.B2i32(s == 13)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(R+k))))
	g = k + (R + base.B2i32(ai == 10))
	goto b
u:
	P = base.B2i32(uint32(s) <= 13)
	goto v
w:
	Q = k + 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	O = ah
	k = Q
	goto t
s:
	Z = v
	aa = w
x:
	ab = aa + base.B2i32(Z&255 == 13)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	f = ab + base.B2i32(am == 10)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch y {
	case 0:
		goto y
	case 1, 2, 3, 4, 5, 6, 7, 8:
		c = b
		goto a
	case 9:
		goto z
	default:
	}
	if y != 32 {
		c = b
		goto a
	}
z:
	z = y
	A = f
A:
	ac = z & 255
	if int32(1)<<(uint(ac)%32)&9217 != 0 {
		goto B
	}
	ad = 0
C:
	if ad != 0 {
		Z = z
		aa = A
		goto x
	}
	ae = A + 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	z = an
	A = ae
	goto A
o:
	V = h
	l = b
D:
	x = V & 255
	if int32(1)<<(uint(x)%32)&9217 != 0 {
		goto E
	}
	W = 0
F:
	if W == 0 {
		goto G
	}
	Y = base.B2i32(x == 13)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(Y+l))))
	g = l + (Y + base.B2i32(al == 10))
	goto b
d:
	t = t + 1
	goto n
q:
	T = base.B2i32(uint32(S) <= 13)
	goto r
E:
	W = base.B2i32(uint32(x) <= 13)
	goto F
G:
	X = l + 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	V = ak
	l = X
	goto D
a:
	ap = Fn27955(m, f)
	a = m.M
	n = ap + 1
	D = 0
	aq = base.B2i32(n == D)
	if aq == D {
		goto H
	}
I:
	if n == D {
		g = c
		goto b
	}
	base.MemoryCopy(m, c, f, n)
	g = c
	goto b
J:
	if uint32(b) <= uint32(l1) {
		c = b
		goto a
	}
	B = b
K:
	C = B - 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	switch ao - 10 {
	case 0, 3:
		goto L
	default:
		c = B
		goto a
	}
y:
	goto J
B:
	ad = base.B2i32(uint32(ac) <= 13)
	goto C
M:
	c = l1
	goto a
L:
	if uint32(l1) < uint32(C) {
		B = C
		goto K
	}
	goto M
H:
	base.MemoryCopy(m, l0+(c-l1), l0+(f-l1), n)
	goto I
}
func Fn7705(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn9551(m, k, v)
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
	o = Fn9551(m, l, w)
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
	Fn9525(m, C, B, 0, z, A)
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
	Fn9524(m, u, u)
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
func Fn8046(m *base.Module, l0 int32, l1 int32) int32 {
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
	aa = Fn8045(m, l0)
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
	af = Fn8045(m, l1)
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
	N = Fn27947(m, b, L)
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
	P = Fn27947(m, c, O)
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
	aq = Fn27958(m, b, 8427016, 3)
	a = m.M
	if aq == 0 {
		f = 23082736
		goto b
	}
	ar = Fn27958(m, b, 9003234, 5)
	a = m.M
	if ar == 0 {
		f = 23082748
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if as == 97 {
		f = 23082760
		goto b
	}
	at = Fn27958(m, b, 8994083, 4)
	a = m.M
	if at == 0 {
		f = 23082772
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if au == 98 {
		f = 23082784
		goto b
	}
	av = Fn27958(m, b, 9126053, 2)
	a = m.M
	if av == 0 {
		f = 23082796
		goto b
	}
	aw = Fn27958(m, b, 8962535, 2)
	a = m.M
	if aw == 0 {
		f = 23082808
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ax == 35 {
		f = 23082820
		goto b
	}
	ay = Fn27958(m, b, 8703746, 2)
	a = m.M
	if ay == 0 {
		f = 23082832
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if az != 112 {
		A = -1
		goto G
	}
	f = 23082844
b:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	A = aA
G:
	aB = Fn27958(m, c, 8427016, 3)
	a = m.M
	if aB == 0 {
		g = 23082736
		goto c
	}
	aC = Fn27958(m, c, 9003234, 5)
	a = m.M
	if aC == 0 {
		g = 23082748
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aD == 97 {
		g = 23082760
		goto c
	}
	aE = Fn27958(m, c, 8994083, 4)
	a = m.M
	if aE == 0 {
		g = 23082772
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aF == 98 {
		g = 23082784
		goto c
	}
	aG = Fn27958(m, c, 9126053, 2)
	a = m.M
	if aG == 0 {
		g = 23082796
		goto c
	}
	aH = Fn27958(m, c, 8962535, 2)
	a = m.M
	if aH == 0 {
		g = 23082808
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aI == 35 {
		g = 23082820
		goto c
	}
	aJ = Fn27958(m, c, 8703746, 2)
	a = m.M
	if aJ == 0 {
		g = 23082832
		goto c
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aK != 112 {
		B = -1
		goto H
	}
	g = 23082844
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
	Fn9438(m, l)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn9438(m, q)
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
	Y = Fn9494(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		l = Y
		goto s
	}
a:
	return 0
t:
	ad = Fn9494(m, l1)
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
	by = Fn8046(m, 9272392, t)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	p = by
	goto h
k:
	bv = Fn8046(m, V, 9272392)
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
	s = 9272392
	a8 = Fn27958(m, b, 8427016, 3)
	a = m.M
	if a8 == 0 {
		j = 23082736
		goto d
	}
	a9 = Fn27958(m, b, 9003234, 5)
	a = m.M
	if a9 == 0 {
		j = 23082748
		goto d
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ba == 97 {
		j = 23082760
		goto d
	}
	bb = Fn27958(m, b, 8994083, 4)
	a = m.M
	if bb == 0 {
		j = 23082772
		goto d
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bc == 98 {
		j = 23082784
		goto d
	}
	bd = Fn27958(m, b, 9126053, 2)
	a = m.M
	if bd == 0 {
		j = 23082796
		goto d
	}
	be = Fn27958(m, b, 8962535, 2)
	a = m.M
	if be == 0 {
		j = 23082808
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bf == 35 {
		j = 23082820
		goto d
	}
	bg = Fn27958(m, b, 8703746, 2)
	a = m.M
	if bg == 0 {
		j = 23082832
		goto d
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bh != 112 {
		E = -1
		goto R
	}
	j = 23082844
d:
	bi = *(*int32)(unsafe.Add(a, uint32(j)+8))
	E = bi
R:
	bj = Fn27958(m, s, 8427016, 3)
	a = m.M
	if bj == 0 {
		k = 23082736
		goto e
	}
	bk = Fn27958(m, s, 9003234, 5)
	a = m.M
	if bk == 0 {
		k = 23082748
		goto e
	}
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if bl == 97 {
		k = 23082760
		goto e
	}
	bm = Fn27958(m, s, 8994083, 4)
	a = m.M
	if bm == 0 {
		k = 23082772
		goto e
	}
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if bn == 98 {
		k = 23082784
		goto e
	}
	bo = Fn27958(m, s, 9126053, 2)
	a = m.M
	if bo == 0 {
		k = 23082796
		goto e
	}
	bp = Fn27958(m, s, 8962535, 2)
	a = m.M
	if bp == 0 {
		k = 23082808
		goto e
	}
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if bq == 35 {
		k = 23082820
		goto e
	}
	br = Fn27958(m, s, 8703746, 2)
	a = m.M
	if br == 0 {
		k = 23082832
		goto e
	}
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if bs != 112 {
		F = -1
		goto S
	}
	k = 23082844
e:
	bt = *(*int32)(unsafe.Add(a, uint32(k)+8))
	F = bt
S:
	y = base.B2i32(F < E) - base.B2i32(E < F)
	goto l
T:
	r = 9272392
	aM = Fn27958(m, r, 8427016, 3)
	a = m.M
	if aM == 0 {
		h = 23082736
		goto f
	}
	aN = Fn27958(m, r, 9003234, 5)
	a = m.M
	if aN == 0 {
		h = 23082748
		goto f
	}
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if aO == 97 {
		h = 23082760
		goto f
	}
	aP = Fn27958(m, r, 8994083, 4)
	a = m.M
	if aP == 0 {
		h = 23082772
		goto f
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if aQ == 98 {
		h = 23082784
		goto f
	}
	aR = Fn27958(m, r, 9126053, 2)
	a = m.M
	if aR == 0 {
		h = 23082796
		goto f
	}
	aS = Fn27958(m, r, 8962535, 2)
	a = m.M
	if aS == 0 {
		h = 23082808
		goto f
	}
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if aT == 35 {
		h = 23082820
		goto f
	}
	aU = Fn27958(m, r, 8703746, 2)
	a = m.M
	if aU == 0 {
		h = 23082832
		goto f
	}
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if aV != 112 {
		C = -1
		goto U
	}
	h = 23082844
f:
	aW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	C = aW
U:
	aX = Fn27958(m, c, 8427016, 3)
	a = m.M
	if aX == 0 {
		i = 23082736
		goto g
	}
	aY = Fn27958(m, c, 9003234, 5)
	a = m.M
	if aY == 0 {
		i = 23082748
		goto g
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aZ == 97 {
		i = 23082760
		goto g
	}
	a0 = Fn27958(m, c, 8994083, 4)
	a = m.M
	if a0 == 0 {
		i = 23082772
		goto g
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a1 == 98 {
		i = 23082784
		goto g
	}
	a2 = Fn27958(m, c, 9126053, 2)
	a = m.M
	if a2 == 0 {
		i = 23082796
		goto g
	}
	a3 = Fn27958(m, c, 8962535, 2)
	a = m.M
	if a3 == 0 {
		i = 23082808
		goto g
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a4 == 35 {
		i = 23082820
		goto g
	}
	a5 = Fn27958(m, c, 8703746, 2)
	a = m.M
	if a5 == 0 {
		i = 23082832
		goto g
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a6 != 112 {
		D = -1
		goto V
	}
	i = 23082844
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
	S = Fn27940(m, b, 0, 10)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	T = Fn27940(m, c, 0, 10)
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
func Fn8289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, Q, d, s, t, R, l, S, T, U, V, W, i, u, X, Y int32
	var Z, n, v, w, aa, f, o, ab, ac, ad, x, y, z, j, g, A int32
	var ae, B, C, af, D, ag, E, ah, F, ai, aj, ak, p, G, q, H int32
	var k, al, e, am, an, ao, I, J, ap, K, aq, ar, as, L, at, au int32
	var av, aw, ax, ay, az, N, aA, aB, aC, r, O, h, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, P, b int32
	var aM int64
	_ = R
	c = 23095016
	Q = m.G0
	d = Q - 96
	m.G0 = d
	s = 2
	if l0 == 0 {
		b = s
		goto a
	}
	t = 0
	if base.B2i32(l1 == t) == base.B2i32(l2 != t) {
		b = s
		goto a
	}
	R = 23095016
	l = 0
	S = *(*int32)(unsafe.Add(a, _consts[106]))
	if S == 0 {
		i = l
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[107]))
	if T == 0 {
		i = l
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[108]))
	if U == 0 {
		i = l
		goto d
	}
	V = *(*int32)(unsafe.Add(a, _consts[109]))
	if V == 0 {
		i = l
		goto d
	}
	W = *(*int32)(unsafe.Add(a, _consts[110]))
	i = base.B2i32(W != 0)
d:
	if i != 1 {
		goto m
	}
	if l1 != 0 {
		goto n
	}
	A = Fn8226(m, l0, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if A != 0 {
		b = A
		goto a
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = B
	b = B
a:
	m.G0 = d + 96
	return b
m:
	b = 10
	goto a
o:
	C = Fn8226(m, l0, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if C != 0 {
		b = C
		goto a
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = D
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if ag == D {
		goto p
	}
q:
	if l0 == 0 {
		goto r
	}
	F = 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ai != 0 {
		p = F
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aj != 0 {
		p = F
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = base.B2i32(ak != 0)
g:
	G = p
s:
	if G == 1 {
		goto t
	}
	if l1 != l2 {
		q = l1
		goto h
	}
	b = 0
	goto a
n:
	if l0 == 0 {
		goto u
	}
	u = 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X != 0 {
		n = u
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Y != 0 {
		n = u
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = base.B2i32(Z != 0)
i:
	v = n
v:
	if l1 == 0 {
		goto w
	}
	if l2 == 0 {
		goto x
	}
	w = 1
	if v != w {
		goto j
	}
	if uint32(l2) <= uint32(l1) {
		goto y
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aa == 47 {
		goto j
	}
	g = 0
c:
	if g != 0 {
		goto o
	}
	b = 1
	goto a
u:
	v = 0
	goto v
w:
	g = 0
	goto c
x:
	g = 0
	goto c
j:
	if uint32(l2) <= uint32(l1) {
		j = w
		goto e
	}
	f = l1
z:
	o = 0
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch ab - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		x = f
		goto k
	default:
		j = o
	case 4:
		goto A
	}
e:
	g = j
	goto c
y:
	g = 0
	goto c
B:
	j = y
	goto e
k:
	y = 1
	z = x + y
	if uint32(z) < uint32(l2) {
		f = z
		goto z
	}
	goto B
A:
	if l2-f < 3 {
		goto C
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	switch ac - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto D
	default:
		j = o
		goto e
	}
C:
	g = 0
	goto c
D:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	switch ad - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		x = f + 2
		goto k
	default:
		j = o
		goto e
	}
b:
	return 0
p:
	E = Fn8258(m, l0, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if E != 0 {
		b = E
		goto a
	}
	goto q
h:
	H = 3
	k = l2 - q
	if 4294967291 < uint32(k) {
		b = H
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[106]))
	e = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, k+4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if e == 0 {
		b = H
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(an)
	ao = int32(*(*uint16)(unsafe.Add(a, _consts[112])))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ao)
	I = e + 3
	if k != 0 {
		goto E
	}
F:
	J = k + I
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(ap)
	K = Fn8268(m, d+12, e, J, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if K != 0 {
		goto G
	}
	L = Fn8258(m, d+12, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if L != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	aM = *(*int64)(unsafe.Add(a, uint32(d)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = aM
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = 0
	Fn8267(m, d+12, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[ay].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if l0 == 0 {
		goto I
	}
	N = 1
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 0 {
		r = N
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aB != 0 {
		r = N
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = base.B2i32(aC != 0)
l:
	O = r
J:
	if O == 1 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aD != aE {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aF
	aG = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[aG].(func(*base.Module, int32, int32))(m, c, h)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1
f:
	aI = Fn8236(m, l0, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aI == 0 {
		goto K
	}
	aK = Fn8237(m, l0, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if aK != 0 {
		goto L
	}
	P = 3
M:
	b = P
	goto a
r:
	G = 0
	goto s
t:
	q = l1 + 1
	goto h
E:
	base.MemoryCopy(m, I, q, k)
	goto F
G:
	ar = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[ar].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	b = K
	goto a
H:
	Fn8267(m, d+12, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[av].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	b = L
	goto a
I:
	O = 0
	goto J
K:
	b = 3
	goto a
L:
	P = 0
	goto M
}
func Fn8341(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, ag, ah, ai, aj, l, I, J, K, ak, L, N, al, am, an int32
	var O, c, ao, ap, e, aq, ar, as, at, au, P, av, aw, ax, ay, u int32
	var az, aA, aB, aC, v, aD, w, aE, aF, aG, aH, Q, n, x, R, y int32
	var S, z, f, g, A, aI, aJ, T, U, V, o, p, aK, aL, aM, W int32
	var B, X, C, h, i, D, aN, aO, Y, Z, aa, q, r, aP, aQ, aR int32
	var ab, E, ac, F, j, k, G, aS, aT, ad, ae, af, s, t, aU, aV int32
	var aW, H, aX, aY, aZ, a0, a1, a2 int32
	d = m.G0
	b = d + -64
	m.G0 = b
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ah = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d + -12
	ai = Fn9560(m, ag, 8389712, d+-32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == -1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if uint32(I-2) < 3 {
		goto h
	}
	if I == 6 {
		goto h
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if J == 10 {
		goto n
	}
	L = l
	N = J
o:
	switch N&255 - 2 {
	case 0, 1, 16:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	case 7:
		goto v
	case 8, 9, 13, 15:
		goto w
	case 10:
		goto x
	case 11:
		goto y
	case 12:
		goto z
	case 14:
		goto A
	case 17:
		goto B
	default:
		O = 8710061
	}
C:
	c = O
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn8924(m, 0, 2, 8679701, d+-48)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
h:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	switch aq - 1 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	case 4:
		goto H
	default:
	}
	Fn9533(m, 2, 8470174, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
c:
	m.G0 = b - -64
	return
a:
	return
p:
	O = 8704188
	goto C
w:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	c = 8493834
	goto b
A:
	c = 8894789
	goto b
z:
	c = 8890053
	goto b
t:
	c = 8414624
	goto b
y:
	c = 8837936
	goto b
x:
	c = 8838188
	goto b
v:
	c = 8868385
	goto b
s:
	c = 8757634
	goto b
r:
	c = 8493975
	goto b
q:
	c = 8459706
	goto b
u:
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+16))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	c = an + 16
	goto b
n:
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	L = K + 8
	N = ak
	goto o
I:
	Fn9533(m, 3, 8762047, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a0 = Fn11659(m, aZ)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(e-8))) = uint8(a0)
	goto d
E:
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if aE != 6 {
		goto J
	}
	Q = w
K:
	n = *(*int32)(unsafe.Add(a, uint32(Q)))
	x = n + 16
	R = 9205381
	y = 0
	S = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if S == y {
		o = R
		p = y
		goto e
	}
	z = n + 17
	f = R
	g = S
L:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if A == 0 {
		goto M
	}
	if g == A {
		goto i
	}
	aI = Fn27806(m, g)
	a = m.M
	aJ = Fn27806(m, A)
	a = m.M
	if aI == aJ {
		goto i
	}
	o = f
	p = g
e:
	aK = Fn27806(m, p)
	a = m.M
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aM = Fn27806(m, aL)
	a = m.M
	if aK-aM == 0 {
		H = 23096800
		goto j
	}
	W = 9088657
	B = 0
	X = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if X == B {
		q = W
		r = B
		goto f
	}
	C = n + 17
	h = W
	i = X
N:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if D == 0 {
		goto O
	}
	if i == D {
		goto k
	}
	aN = Fn27806(m, i)
	a = m.M
	aO = Fn27806(m, D)
	a = m.M
	if aN == aO {
		goto k
	}
	q = h
	r = i
f:
	aP = Fn27806(m, r)
	a = m.M
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aR = Fn27806(m, aQ)
	a = m.M
	if aP-aR == 0 {
		H = 23096812
		goto j
	}
	ab = 9164328
	E = 0
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ac == E {
		s = ab
		t = E
		goto g
	}
	F = n + 17
	j = ab
	k = ac
P:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if G == 0 {
		goto Q
	}
	if k == G {
		goto l
	}
	aS = Fn27806(m, k)
	a = m.M
	aT = Fn27806(m, G)
	a = m.M
	if aS == aT {
		goto l
	}
	s = j
	t = k
g:
	aU = Fn27806(m, t)
	a = m.M
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aW = Fn27806(m, aV)
	a = m.M
	if aU-aW != 0 {
		goto I
	}
	H = 23096824
j:
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(e-276))) = aX
	goto d
F:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if az == 4 {
		goto R
	}
	aB = Fn11633(m, u, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	v = aB
S:
	if 0 <= v {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn8924(m, 0, 2, 9021707, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
H:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e-10))))
	if au == 1 {
		goto U
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ax = Fn11659(m, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(e-9))) = uint8(ax)
	goto d
G:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+52))
	as = Fn11659(m, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(e-11))) = uint8(as)
	goto d
U:
	P = 0
	Fn11869(m, P, 8753681, P)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
R:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	v = aA
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(e-28))) = v
	goto d
J:
	aF = Fn11640(m, w)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Q = aH
	goto K
V:
	o = U
	p = y
	goto e
M:
	o = f
	p = g
	goto e
i:
	T = 1
	U = f + T
	V = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if V != 0 {
		z = z + T
		f = U
		g = V
		goto L
	}
	goto V
W:
	q = Z
	r = B
	goto f
O:
	q = h
	r = i
	goto f
k:
	Y = 1
	Z = h + Y
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aa != 0 {
		C = C + Y
		h = Z
		i = aa
		goto N
	}
	goto W
m:
	s = ae
	t = E
	goto g
Q:
	s = j
	t = k
	goto g
l:
	ad = 1
	ae = j + ad
	af = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if af != 0 {
		F = F + ad
		j = ae
		k = af
		goto P
	}
	goto m
	goto m
}
func Fn8374(m *base.Module, l0 int32, l1 int32) {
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
	O = Fn9560(m, N, 8514385, b)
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
	y = 9212347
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
	ag = Fn12469(m, af, f, l, h+12)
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
	k = Fn27955(m, c)
	a = m.M
	g = Fn9499(m, k, 1, 24)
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
	Fn9538(m, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
i:
	Fn9538(m, 2)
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
	B = 8527451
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
	ad = Fn12752(m, e, ac)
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
	Fn12732(m, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto p
q:
	al = *(*int32)(unsafe.Add(a, _consts[76]))
	J = al
	K = 6
	goto t
r:
	base.MemoryCopy(m, I, c, k)
	goto s
}
func Fn8393(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, w, x, y, z, A, b, o, B, C, c, p, D, E, q, l int32
	var F, G, H, I, J, K, L, N, e, n, g, O, r, P, j, Q int32
	var R, s, S, T, U, V, W, X, Y, k, d, h, f, Z, aa, t int32
	var ab, u, v, ac, ad, ae, af int32
	_ = X
	i = 0
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < i {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(A-16)))
	if b == 0 {
		goto f
	}
	if b == 0 {
		k = i
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if o == 0 {
		k = i
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if B != 0 {
		n = o
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if C == 0 {
		k = i
		goto b
	}
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = *(*int32)(unsafe.Add(a, uint32(p)+212))
	if 1 < D {
		e = c
		goto c
	}
	if c == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if E != 0 {
		n = c
		goto d
	}
	q = c
l:
	l = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if l == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if F == 0 {
		q = l
		goto l
	}
	e = c
c:
	if e != 0 {
		n = e
		goto d
	}
	d = 0
e:
	if d == 0 {
		goto f
	}
	h = Fn27955(m, d)
	a = m.M
	f = Fn9499(m, h, 1, 24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if f == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	t = f + 16
	if h != 0 {
		goto n
	}
o:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(h+t))) = uint8(ab)
	u = f
	v = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	ac = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[ac].(func(*base.Module, int32))(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
h:
	af = m.G0
	m.G0 = af + 32
	return
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn9523(m)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto h
	}
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ae = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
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
	g = Fn12595(m, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if g == 0 {
		goto r
	}
	Fn12742(m, b, g, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if s != 0 {
		goto s
	}
t:
	U = *(*int32)(unsafe.Add(a, uint32(g)+16))
	V = Fn12134(m, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn12596(m, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = V
	goto b
u:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e = N
	goto c
g:
	G = *(*int32)(unsafe.Add(a, uint32(p)+56))
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G < H {
		e = c
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I == 3 {
		e = c
		goto c
	}
	J = Fn12730(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J < 0 {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if L != 3 {
		goto k
	}
	goto u
r:
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if r != 0 {
		goto v
	}
	j = 0
	Fn12202(m, j, j, j, 1, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	d = 0
	goto e
v:
	Fn12324(m, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto w
s:
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn12325(m, S, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, _consts[76]))
	u = aa
	v = 6
	goto p
n:
	base.MemoryCopy(m, t, d, h)
	goto o
}
func Fn9199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, T, b, B, C, p, e, q, f, r, U, V, s, D, E, F int32
	var k, l, W, X, Y, G, H, t, g, u, h, v, Z, aa, w, I int32
	var J, K, n, o, ab, ac, ad, L, i, ae, af, N, j, ag, ah, ai int32
	var O, aj, x, P, ak, al, am, an, ao, ap, aq, ar, y, as, at, au int32
	var av, aw, ax, ay, z, az, aA, aB, aC, aD, A, Q, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, R, S, aR, c int32
	_, _ = aj, aF
	d = 0
	T = m.G0
	b = T - 480
	m.G0 = b
	if l1 == d {
		c = d
		goto b
	}
	if l2 == 0 {
		c = d
		goto b
	}
	B = 9214072
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if C != 0 {
		goto f
	}
	F = B
g:
	k = F
	l = 0
c:
	W = Fn27806(m, l)
	a = m.M
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	Y = Fn27806(m, X)
	a = m.M
	G = 9214072
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if H != 0 {
		goto h
	}
	K = G
i:
	n = K
	o = 0
d:
	ab = Fn27806(m, o)
	a = m.M
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ad = Fn27806(m, ac)
	a = m.M
	if W-Y != 0 {
		goto j
	}
	L = 7
k:
	i = l1 + L
	ae = Fn8907(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		c = d
		goto b
	}
	if ab-ad != 0 {
		goto l
	}
	N = 7
m:
	j = l2 + N
	ag = Fn8907(m, j)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		c = d
		goto b
	}
	ai = Fn27748(m, i, j)
	a = m.M
	if ai == -1 {
		goto n
	}
	R = 1
	S = 0
	Fn7451(m, R, S, S)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	c = R
b:
	m.G0 = b + 480
	return c
f:
	p = l1 + 1
	e = B
	q = 6
	f = C
o:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if r == 0 {
		k = e
		l = f
		goto c
	}
	if q == 0 {
		k = e
		l = f
		goto c
	}
	if f != r {
		goto p
	}
q:
	s = 1
	D = e + s
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if E != 0 {
		p = p + s
		e = D
		q = q - s
		f = E
		goto o
	}
	F = D
	goto g
p:
	U = Fn27806(m, f)
	a = m.M
	V = Fn27806(m, r)
	a = m.M
	if U != V {
		k = e
		l = f
		goto c
	}
	goto q
h:
	t = l2 + 1
	g = G
	u = 6
	h = H
r:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if v == 0 {
		n = g
		o = h
		goto d
	}
	if u == 0 {
		n = g
		o = h
		goto d
	}
	if h != v {
		goto s
	}
t:
	w = 1
	I = g + w
	J = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if J != 0 {
		t = t + w
		g = I
		u = u - w
		h = J
		goto r
	}
	K = I
	goto i
s:
	Z = Fn27806(m, h)
	a = m.M
	aa = Fn27806(m, v)
	a = m.M
	if Z != aa {
		n = g
		o = h
		goto d
	}
	goto t
j:
	L = 0
	goto k
a:
	return 0
l:
	N = 0
	goto m
n:
	O = *(*int32)(unsafe.Add(a, _consts[104]))
	if O == 75 {
		goto u
	}
	aO = Fn8972(m, O, b+224, 256)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	Fn9215(m, l0, l4, l3, 2, 1, 25, 8580213, b - -64)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	c = d
	goto b
u:
	aj = 25492672
	x = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = 63
	P = 0
	ak = Fn7435(m, i, j, P, P)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, _consts[104]))
	aL = Fn8972(m, aK, b+224, 256)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL
	Fn9215(m, l0, l4, l3, 2, 0, 32, 8580213, b+48)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, _consts[114])) = x & 511
	c = d
	goto b
v:
	am = Fn12064(m, i, b+80)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto w
	}
	aG = *(*int32)(unsafe.Add(a, _consts[104]))
	aH = Fn8972(m, aG, b+224, 256)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH
	Fn9215(m, l0, l4, l3, 2, 0, 28, 8580213, b+32)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = x & 511
	c = d
	goto b
w:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aq = Fn12069(m, j, ao, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto x
	}
y:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ax = Fn12067(m, j, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto z
	}
A:
	aD = m.G0
	A = aD - 16
	m.G0 = A
	Q = Fn27732(m, i, A+12, 25709156, 25709160, 1)
	a = m.M
	if Q == -1 {
		goto B
	}
	aE = *(*int32)(unsafe.Add(a, _consts[115]))
	aF = Fn27728(m, Q, aE)
	a = m.M
C:
	m.G0 = A + 16
	*(*int32)(unsafe.Add(a, _consts[114])) = x & 511
	c = 1
	goto b
x:
	y = *(*int32)(unsafe.Add(a, _consts[104]))
	as = Fn8972(m, y, b+224, 256)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = as
	au = base.B2i32(y != 63)
	Fn9215(m, l0, l4, l3, 2, au, 31, 8580213, b+16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if y != 63 {
		goto e
	}
	goto y
z:
	z = *(*int32)(unsafe.Add(a, _consts[104]))
	az = Fn8972(m, z, b+224, 256)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	aB = base.B2i32(z != 63)
	Fn9215(m, l0, l4, l3, 2, aB, 31, 8580213, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if z != 63 {
		goto e
	}
	goto A
B:
	*(*int32)(unsafe.Add(a, _consts[104])) = 44
	goto C
}
func Fn9423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn10168(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn9485(m, r&-8+24)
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
	Fn9438(m, b)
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
	X = Fn11668(m, l0+W, w, g)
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
	Fn11795(m, ac)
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
	Fn9438(m, b)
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
	Fn10091(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	w = 25636024
	goto l
}
func Fn10442(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, D, c, p, q, E, F, G, r, H, I, d, e, J, K, f int32
	var L, s, g, h, i, t, u, v, j, w, k, N, O, P, Q, x int32
	var R, S, y, z, T, U, V, W, A, X, Y, B, C, Z, aa, ab int32
	var ac, l int32
	var ad, ae, af, ag, n, o float64
	_, _ = R, X
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + D
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p != 4 {
		goto h
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 4 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if F != G {
		goto a
	}
b:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if A != 34 {
		goto j
	}
	X = 25491588
	Y = *(*int32)(unsafe.Add(a, _consts[116]))
	B = Y - 1
	*(*int32)(unsafe.Add(a, _consts[116])) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if B == 0 {
		goto k
	}
l:
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if Z != 1 {
		l = C
		goto e
	}
	aa = Fn10119(m, l0, C)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	return aa
e:
	return l
a:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if x != 34 {
		goto m
	}
	return l1 + 56
n:
	P = Fn11707(m, d, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if P != 0 {
		goto b
	}
	goto a
d:
	N = Fn10443(m, l0, l1, c, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	l = N
	goto e
o:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if I != 6 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		goto b
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if J <= 57 {
		goto p
	}
q:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != L {
		goto a
	}
	s = 16
	g = 0
	if f == g {
		k = g
		goto g
	}
	h = d + s
	i = e + s
	t = f
r:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if u == v {
		goto s
	}
	k = u - v
g:
	if k == 0 {
		goto b
	}
	goto a
f:
	if base.F64_eq(o, n) != 0 {
		goto b
	}
	goto a
t:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 5 {
		goto u
	}
	af = *(*float64)(unsafe.Add(a, uint32(c)))
	ag = *(*float64)(unsafe.Add(a, uint32(b)))
	n = af
	o = ag
	goto f
h:
	switch p - 5 {
	case 0:
		goto t
	case 1:
		goto o
	default:
		goto d
	}
i:
	if q != 5 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*float64)(unsafe.Add(a, uint32(b)))
	n = base.F64_convert_i32_s(E)
	o = ad
	goto f
u:
	if r != 4 {
		goto d
	}
	ae = *(*float64)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	n = ae
	o = base.F64_convert_i32_s(H)
	goto f
p:
	K = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if K < 58 {
		goto n
	}
	goto q
s:
	j = 1
	w = t - j
	if w != 0 {
		h = h + j
		i = i + j
		t = w
		goto r
	}
	k = g
	goto g
c:
	return 0
m:
	if x != 18 {
		W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = 2
		return l1 + 28
	}
	R = 25491588
	S = *(*int32)(unsafe.Add(a, _consts[116]))
	y = S - 1
	*(*int32)(unsafe.Add(a, _consts[116])) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if y == 0 {
		goto v
	}
w:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if T != 1 {
		l = z
		goto e
	}
	U = Fn10119(m, l0, z)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	return U
v:
	*(*int32)(unsafe.Add(a, _consts[116])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto w
x:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ac)+8)) = 3
	return l1 + 28
j:
	if A != 18 {
		goto x
	}
	return l1 + 56
k:
	*(*int32)(unsafe.Add(a, _consts[116])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
}
func Fn10445(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, b, E, c, p, q, F, G, H, r, I, J, d, e, K, L int32
	var f, N, s, g, h, i, t, u, v, j, w, k, O, P, Q, R int32
	var x, S, T, y, z, U, V, W, X, A, Y, Z, B, C, aa, ab int32
	var ac, ad, l int32
	var ae, af, ag, ah, n, o float64
	_, _ = S, Y
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + E
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p != 4 {
		goto h
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 4 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if G != H {
		goto a
	}
b:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if A != 34 {
		goto j
	}
	Y = 25491588
	Z = *(*int32)(unsafe.Add(a, _consts[116]))
	B = Z - 1
	*(*int32)(unsafe.Add(a, _consts[116])) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if B == 0 {
		goto k
	}
l:
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if aa != 1 {
		l = C
		goto e
	}
	ab = Fn10119(m, l0, C)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	return ab
e:
	return l
a:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if x != 34 {
		goto m
	}
	return l1 + 56
n:
	Q = Fn11707(m, d, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if Q != 0 {
		goto b
	}
	goto a
d:
	O = Fn10443(m, l0, l1, c, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	l = O
	goto e
o:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if J != 6 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		goto b
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if K <= 57 {
		goto p
	}
q:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != N {
		goto a
	}
	s = 16
	g = 0
	if f == g {
		k = g
		goto g
	}
	h = d + s
	i = e + s
	t = f
r:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if u == v {
		goto s
	}
	k = u - v
g:
	if k == 0 {
		goto b
	}
	goto a
f:
	if base.F64_eq(o, n) != 0 {
		goto b
	}
	goto a
t:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 5 {
		goto u
	}
	ag = *(*float64)(unsafe.Add(a, uint32(c)))
	ah = *(*float64)(unsafe.Add(a, uint32(b)))
	n = ag
	o = ah
	goto f
h:
	switch p - 5 {
	case 0:
		goto t
	case 1:
		goto o
	default:
		goto d
	}
i:
	if q != 5 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*float64)(unsafe.Add(a, uint32(b)))
	n = base.F64_convert_i32_s(F)
	o = ae
	goto f
u:
	if r != 4 {
		goto d
	}
	af = *(*float64)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	n = af
	o = base.F64_convert_i32_s(I)
	goto f
p:
	L = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if L < 58 {
		goto n
	}
	goto q
s:
	j = 1
	w = t - j
	if w != 0 {
		h = h + j
		i = i + j
		t = w
		goto r
	}
	k = g
	goto g
c:
	return 0
m:
	if x != 18 {
		X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+X)+8)) = 2
		return l1 + 28
	}
	S = 25491588
	T = *(*int32)(unsafe.Add(a, _consts[116]))
	y = T - 1
	*(*int32)(unsafe.Add(a, _consts[116])) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if y == 0 {
		goto v
	}
w:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if U != 1 {
		l = z
		goto e
	}
	V = Fn10119(m, l0, z)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	return V
v:
	*(*int32)(unsafe.Add(a, _consts[116])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto w
x:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ad)+8)) = 3
	return l1 + 28
j:
	if A != 18 {
		goto x
	}
	return l1 + 56
k:
	*(*int32)(unsafe.Add(a, _consts[116])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
}
func Fn10620(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, y, c, z, A, B, C, b, f, g, q, r, D, s, h, E int32
	var F, t, G, d, j, H, I, k, J, K, L, e, N, O, i, P int32
	var Q, R, S, T, l, u, n, U, V, W, X, v, Y, Z, aa, o int32
	var ab, w, ac, x, ad, ae, af int32
	var ag int64
	p = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	b = l0 + C
	f = l0 + B
	g = l0 + A
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if q != 8 {
		goto g
	}
	s = g
h:
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if E == 6 {
		goto i
	}
	t = Fn11646(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	d = t
	j = t
j:
	H = *(*int32)(unsafe.Add(a, uint32(h)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)+36))
	k = m.T0[I].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, j, 1, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if k == 0 {
		goto k
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if T != 15 {
		l = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
a:
	if d == 0 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if W&64 != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	v = X - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto c
	}
	Fn9438(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if ab == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ac - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11795(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
e:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return af + 28
f:
	Fn10314(m, g, f, l1, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	u = z & 3
	if u == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if U&33554431 == 0 {
		goto a
	}
	Fn10096(m, b, l, n, u)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
g:
	if q != 10 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if D != 8 {
		goto f
	}
	s = r + 8
	goto h
i:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	d = p
	j = F
	goto j
b:
	return 0
k:
	K = *(*int32)(unsafe.Add(a, uint32(h)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	e = m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, h, j, 1, c, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if b == e {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, _consts[13]))
	if S == 0 {
		l = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
l:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if O != 10 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if P != 1 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(i)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(e))) = ag
	Fn9481(m, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10775(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, L, f, N, O, u, v, P, Q, l, R, S, T, U, c, b int32
	var w, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, n, ag, ah, x int32
	var ai, aj, ak, y, z, g, al, A, am, o, p, B, C, D, h, E int32
	var i, F, an, q, j, k, ao, G, ap, aq, H, I, J, r, ar, s int32
	var as, at, d, K, au, av, aw, e int32
	t = 0
	L = m.G0
	f = L - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = *(*int32)(unsafe.Add(a, uint32(N+O)))
	if u == t {
		goto h
	}
	c = u
i:
	b = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if b == 0 {
		goto j
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if X != 8 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Z == aa {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ab&4 == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	Fn11869(m, 0, 9251673, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = ae
b:
	m.G0 = f + 16
	return e
h:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)+16))
	l = Fn10048(m, P, Q, 512)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if l == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(T+U))) = l
	c = l
	goto i
a:
	return 0
k:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = S
	goto b
j:
	w = 0
	Fn11869(m, w, 8583743, w)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = W
	goto b
c:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if af != 2 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if n&1 != 0 {
		goto l
	}
	x = n
m:
	if x != 0 {
		goto e
	}
	Fn10109(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
e:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aj&16 != 0 {
		q = c
		j = t
		goto f
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ak != 8 {
		goto g
	}
	y = 776
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if c == g {
		goto n
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if al&1 != 0 {
		goto o
	}
	D = g
p:
	h = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(h == c)
	if h == c {
		i = E
		goto d
	}
	if h != 0 {
		D = h
		goto p
	}
	i = E
d:
	F = i
q:
	if F == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = an
	j = y
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+44))
	G = k + ao + 3
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ap != 1 {
		goto r
	}
	J = G
s:
	r = J << 4
	ar = *(*int32)(unsafe.Add(a, _consts[118]))
	s = *(*int32)(unsafe.Add(a, _consts[119]))
	if uint32(ar-s) < uint32(r) {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = s + r
	d = s
	K = j
u:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = au
	e = l1 + 28
	goto b
l:
	ag = *(*int32)(unsafe.Add(a, _consts[15]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+n)))
	x = ah
	goto m
g:
	Fn10084(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = aw
	goto b
n:
	q = z
	j = y
	goto f
o:
	A = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if A == 0 {
		goto v
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+288))
	o = am
	p = A - 1
w:
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	C = base.B2i32(B == c)
	if B == c {
		i = C
		goto d
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto w
	}
	i = C
	goto d
v:
	F = 0
	goto q
r:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(H) < uint32(k) {
		goto x
	}
	I = k
y:
	J = aq + G - I
	goto s
x:
	I = H
	goto y
t:
	as = Fn10053(m, r)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = as
	K = j | 262144
	goto u
}
func Fn10783(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, K, i, L, c, N, O, b, t, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, o, aa, ab, u, ac, ad, ae, v, w, j, af, x int32
	var ag, p, q, y, z, A, k, B, l, C, ah, ai, aj, ak, D, E int32
	var al, am, f, e, n, an, F, ao, ap, G, H, I, r, aq, s, ar int32
	var as, d, J, at, g int32
	h = 0
	K = m.G0
	i = K - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = Fn10044(m, h, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if b == 0 {
		goto h
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if R != 8 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+16))
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if T == U {
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if V&4 == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	Fn11869(m, 0, 9251673, i)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = Y
b:
	m.G0 = i + 16
	return g
a:
	return 0
g:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = O
	goto b
h:
	t = 0
	Fn11869(m, t, 8583743, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = Q
	goto b
d:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Z != 2 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if o&1 != 0 {
		goto i
	}
	u = o
j:
	if u != 0 {
		goto f
	}
	Fn10109(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ad&16 == 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = 1
	if uint32(D) < uint32(ak&15-D) {
		f = c
		e = h
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if al != 8 {
		f = E
		e = h
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(E)+16))
	f = am
	e = h
c:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = *(*int32)(unsafe.Add(a, uint32(b)+44))
	F = n + an + 3
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ao != 1 {
		goto l
	}
	I = F
m:
	r = I << 4
	aq = *(*int32)(unsafe.Add(a, _consts[118]))
	s = *(*int32)(unsafe.Add(a, _consts[119]))
	if uint32(aq-s) < uint32(r) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = s + r
	d = s
	J = e
o:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = at
	g = l1 + 28
	goto b
i:
	aa = *(*int32)(unsafe.Add(a, _consts[15]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+o)))
	u = ab
	goto j
k:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ae != 8 {
		goto p
	}
	v = 776
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if c == j {
		goto q
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if af&1 != 0 {
		goto r
	}
	A = j
s:
	k = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(k == c)
	if k == c {
		l = B
		goto e
	}
	if k != 0 {
		A = k
		goto s
	}
	l = B
e:
	C = l
t:
	if C != 0 {
		ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		f = ah
		e = v
		goto c
	}
p:
	Fn10084(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aj
	goto b
q:
	f = w
	e = v
	goto c
r:
	x = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if x == 0 {
		goto u
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)+288))
	p = ag
	q = x - 1
v:
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	z = base.B2i32(y == c)
	if y == c {
		l = z
		goto e
	}
	if q != 0 {
		p = p + 4
		q = q - 1
		goto v
	}
	l = z
	goto e
u:
	C = 0
	goto t
l:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(G) < uint32(n) {
		goto w
	}
	H = n
x:
	I = ap + F - H
	goto m
w:
	H = G
	goto x
n:
	ar = Fn10053(m, r)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = ar
	J = e | 262144
	goto o
}
func Fn10895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, C, j, k, l, D, E, e, F, G, H, I, g, J, c int32
	var n, o, K, p, L, N, O, P, f, Q, R, q, S, b, T, h int32
	var U, r, V, s, W, X, Y, Z, t, aa, u, ab, ac, v, w, ad int32
	var ae, af, x, y, ag, z, ah, ai, i, d, aj int32
	_, _ = ab, ae
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + C
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + k
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if D == 0 {
		goto h
	}
	e = l
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if F != 8 {
		goto j
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if H == 6 {
		goto k
	}
	g = Fn11641(m, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if g == 0 {
		b = 0
		goto b
	}
	c = g
	n = g
l:
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = K & 1
	L = *(*int32)(unsafe.Add(a, uint32(o)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)+40))
	O = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, n, p, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = O ^ p
	if c == 0 {
		b = f
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Q&64 != 0 {
		b = f
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	q = R - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		b = f
		goto b
	}
	Fn9438(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	b = f
b:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if U == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	s = V - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11795(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	Y = *(*int32)(unsafe.Add(a, _consts[13]))
	if Y != 0 {
		goto m
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if t != 18 {
		goto n
	}
	if b != 0 {
		goto o
	}
	ab = 25491588
	ac = *(*int32)(unsafe.Add(a, _consts[116]))
	v = ac - 1
	*(*int32)(unsafe.Add(a, _consts[116])) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if v == 0 {
		goto p
	}
q:
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if ad == 1 {
		z = w
		goto e
	}
	i = w
f:
	d = i
c:
	aj = m.G0
	m.G0 = aj + 32
	return d
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10097(m, k, l0)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		e = 25636024
		goto i
	}
a:
	return 0
j:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = G & 1
	goto b
k:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	c = 0
	n = I
	goto l
m:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Z
	goto c
e:
	ah = Fn10119(m, l0, z)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	i = ah
	goto f
r:
	if b == 0 {
		goto s
	}
	ae = 25491588
	af = *(*int32)(unsafe.Add(a, _consts[116]))
	x = af - 1
	*(*int32)(unsafe.Add(a, _consts[116])) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if x == 0 {
		goto t
	}
u:
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if ag != 1 {
		i = y
		goto f
	}
	z = y
	goto e
n:
	if t == 34 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto v
	}
	u = 2
w:
	*(*int32)(unsafe.Add(a, uint32(l0+aa)+8)) = u
	d = l1 + 28
	goto c
v:
	u = 3
	goto w
o:
	d = l1 + 56
	goto c
p:
	*(*int32)(unsafe.Add(a, _consts[116])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto q
s:
	d = l1 + 56
	goto c
t:
	*(*int32)(unsafe.Add(a, _consts[116])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto u
}
func Fn10901(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, C, g, j, k, D, E, e, l, n, F, o, G, H, I int32
	var J, h, K, c, p, q, L, r, N, O, P, Q, f, R, S, s int32
	var T, b, U, V, t, W, u, X, Y, v, w, Z, aa, ab, x, y int32
	var ac, z, ad, ae, i, d, af int32
	_, _ = X, aa
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + C
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + j
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if D == 0 {
		goto g
	}
	e = k
h:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if l != 8 {
		goto i
	}
	o = g
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if G != 6 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	c = 0
	p = H
l:
	q = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = L & 1
	N = *(*int32)(unsafe.Add(a, uint32(q)+20))
	O = *(*int32)(unsafe.Add(a, uint32(N)+40))
	P = m.T0[O].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, p, r, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	f = P ^ r
	if c == 0 {
		b = f
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if R&64 != 0 {
		b = f
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	s = S - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		b = f
		goto a
	}
	Fn9438(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	b = f
a:
	U = *(*int32)(unsafe.Add(a, _consts[13]))
	if U != 0 {
		goto m
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if t != 18 {
		goto n
	}
	if b != 0 {
		goto o
	}
	X = 25491588
	Y = *(*int32)(unsafe.Add(a, _consts[116]))
	v = Y - 1
	*(*int32)(unsafe.Add(a, _consts[116])) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if v == 0 {
		goto p
	}
q:
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if Z == 1 {
		z = w
		goto d
	}
	i = w
e:
	d = i
c:
	af = m.G0
	m.G0 = af + 32
	return d
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10097(m, j, l0)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		e = 25636024
		goto h
	}
b:
	return 0
k:
	h = Fn11641(m, e)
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
	p = h
	goto l
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = J & 1
	goto a
s:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = I & 1
	goto a
i:
	if l != 10 {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if F != 8 {
		goto s
	}
	o = n + 8
	goto j
m:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = V
	goto c
d:
	ad = Fn10119(m, l0, z)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	i = ad
	goto e
t:
	if b == 0 {
		goto u
	}
	aa = 25491588
	ab = *(*int32)(unsafe.Add(a, _consts[116]))
	x = ab - 1
	*(*int32)(unsafe.Add(a, _consts[116])) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if x == 0 {
		goto v
	}
w:
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if ac != 1 {
		i = y
		goto e
	}
	z = y
	goto d
n:
	if t == 34 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto x
	}
	u = 2
y:
	*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = u
	d = l1 + 28
	goto c
x:
	u = 3
	goto y
o:
	d = l1 + 56
	goto c
p:
	*(*int32)(unsafe.Add(a, _consts[116])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto q
u:
	d = l1 + 56
	goto c
v:
	*(*int32)(unsafe.Add(a, _consts[116])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto w
}
func Fn10979(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, D, E, k, l, F, G, n, H, I, J, e, K, o, L, p int32
	var N, O, P, q, Q, R, S, f, T, r, U, s, V, W, X, Y int32
	var c, t, u, d, v, Z, w, aa, g, b, ab, ac, ad, h, ae, x int32
	var af, y, ag, ah, i, ai, aj, ak, al, am, z, an, ao, ap, j, aq int32
	var A, ar, B, as, at, au, av int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch C {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l0+X)))
	c = Y
d:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if u == 1 {
		i = t
		goto e
	}
	d = l0 + t
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v == 6 {
		i = d
		goto e
	}
	if u != 8 {
		g = d
		goto g
	}
	if v != 0 {
		g = d
		goto g
	}
	Fn10091(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	w = 25636024
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if aa == 6 {
		i = w
		goto e
	}
	g = w
g:
	b = Fn11641(m, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if b != 0 {
		goto j
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ac&6 == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if ae == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	y = af - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11795(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
a:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	return av
h:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = Fn10044(m, 0, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if q != 0 {
		c = q
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if R&6 == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if T == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	s = U - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11795(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto a
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = *(*int32)(unsafe.Add(a, uint32(D+E)))
	if k != 0 {
		c = k
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	G = *(*int32)(unsafe.Add(a, uint32(l)+16))
	n = Fn10048(m, F, G, 512)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if n != 0 {
		c = n
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if I&6 == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if K == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	p = L - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11795(m, N)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		goto a
	}
b:
	return 0
c:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ao&6 == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if aq == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ar - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11795(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
f:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	return au + 28
j:
	Fn11580(m, c, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if al&64 != 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	z = am - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto c
e:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11580(m, c, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn11452(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, X, g, y, z, Y, l, n, A, Z, B, aa, ab, ac, f, C int32
	var o, D, E, p, c, ad, b, F, e, G, ae, H, I, af, J, K int32
	var ag, d, L, ah, ai, q, r, aj, N, s, O, h, i, ak, P, al int32
	var am, Q, t, R, u, j, an, S, T, ao, U, V, ap, v, k, W int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var w int64
	_ = ah
	x = 0
	X = m.G0
	g = X - 16
	m.G0 = g
	y = *(*int32)(unsafe.Add(a, _consts[121]))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if z == x {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	l = Y
	n = z - 1
i:
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = base.B2i32(A == y)
	if A == y {
		goto j
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto i
	}
j:
	B = Z
k:
	if B == 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	Fn11865(m, 1, 8820322, g)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	B = 0
	goto k
l:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aa == 1 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, _consts[122]))
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 24 <= uint32(C-o) {
		goto n
	}
	D = 40
	E = C - f
	if uint32(E) <= uint32(D) {
		goto o
	}
	p = E
p:
	c = Fn9485(m, p)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, _consts[122])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + p
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 40
	b = c + 16
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+244)) = b
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	F = 0
	e = l1 + 44
	G = Fn11250(m, e, 8883094, 6)
	a = m.M
	if G != 0 {
		goto q
	}
	H = x
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	I = Fn11250(m, e, 8891910, 5)
	a = m.M
	if I != 0 {
		goto s
	}
	J = F
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	K = 0
	ag = *(*int32)(unsafe.Add(a, _consts[123]))
	d = *(*int32)(unsafe.Add(a, uint32(ag)+96))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if L == K {
		goto u
	}
	q = L
v:
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(r+(aj|q)<<2)))
	if N == -1 {
		goto w
	}
	s = N + r
	O = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if O == d {
		u = s
		goto f
	}
	h = s
	i = O
x:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ak != q {
		goto b
	}
	if i == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if P != al {
		goto b
	}
	am = Fn27942(m, i+16, d+16, P)
	a = m.M
	if am == 0 {
		u = h
		goto f
	}
b:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if Q == -1 {
		goto y
	}
	t = Q + r
	R = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if R != d {
		h = t
		i = R
		goto x
	}
	u = t
f:
	j = u
g:
	if j != 0 {
		goto z
	}
	S = K
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	T = Fn11250(m, e, 8462463, 7)
	a = m.M
	if T != 0 {
		goto B
	}
	U = F
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	V = Fn11250(m, e, 8436145, 4)
	a = m.M
	if V != 0 {
		goto D
	}
	v = 0
E:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	k = *(*int32)(unsafe.Add(a, uint32(l1)+256))
	if k == 3179 {
		goto a
	}
	if k == 0 {
		goto a
	}
	if k == 8504 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if W == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(W)+256))
	if aq != k {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if as == l1 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if au == l1 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if aw == l1 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if ay == l1 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if az != l1 {
		goto c
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+256)) = 8504
c:
	m.G0 = g + 16
	return 0
m:
	ab = Fn9436(m, 24)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		b = ab
		goto e
	}
d:
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 24
	b = o
	goto e
o:
	p = D
	goto p
q:
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ae
	goto r
s:
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	J = af
	goto t
u:
	ah = Fn11765(m, d)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = ai
	goto v
w:
	j = 0
	goto g
y:
	j = 0
	goto g
z:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	S = an
	goto A
B:
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	U = ao
	goto C
D:
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	v = ap
	goto E
}
func Fn11678(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, P, b, w, Q, R, x, y, S, T, z, U, A, k, V, l int32
	var c, B, C, D, W, X, E, F, G, H, e, f, Y, n, o, p int32
	var q, I, J, K, r, L, g, s, d int32
	var N int64
	var t, Z, aa, ab, h, u, i, j, O float64
	v = 0
	P = m.G0
	b = P - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	w = l0 + 16
	Q = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	if 57 < Q {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = 0
	y = Fn11629(m, w, R, b+20, b+8, x, b+28, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	if y == 0 {
		goto a
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(l1)+16)))
	if 57 < T {
		goto a
	}
	z = 16
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = 0
	k = Fn11629(m, l1+z, U, b+z, b, A, b+24, A)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto e
	}
	if k == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c == 0 {
		goto c
	}
	if c != l {
		goto c
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+8))
	Z = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(base.F64_sub(t, Z), float64(0)) != 0 {
		goto c
	}
	if base.B2i32(c == 1)&base.F64_gt(t, float64(9.007199254740991e+15)) != 0 {
		goto a
	}
	if c != -1 {
		goto c
	}
	if base.F64_lt(t, float64(-9.007199254740991e+15)) != 0 {
		goto a
	}
c:
	B = 5
	C = base.B2i32(y == B)
	D = 0
	if base.B2i32(C == D)&base.B2i32(k != B) == D {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = base.B2i32(H < G) - base.B2i32(G < H)
b:
	m.G0 = b + 32
	return d
a:
	if l0 == l1 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = base.B2i32(uint32(e) < uint32(f))
	if uint32(e) < uint32(f) {
		goto i
	}
	n = f
j:
	o = 0
	if n == o {
		g = o
		goto g
	}
	p = w
	q = l1 + 16
	I = n
k:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if J == K {
		goto l
	}
	g = J - K
g:
	if g != 0 {
		goto m
	}
	s = base.B2i32(uint32(f) < uint32(e)) - Y
n:
	if s == 0 {
		goto f
	}
	d = s>>31 | 1
	goto b
e:
	return 0
h:
	if C == 0 {
		goto o
	}
	if k != 5 {
		goto p
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+8))
	u = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(h, u) != 0 {
		i = h
		j = u
		goto d
	}
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	i = h
	j = u
d:
	O = base.F64_sub(i, j)
	if base.F64_lt(O, float64(0)) != 0 {
		goto q
	}
	E = 1
r:
	if base.F64_ne(O, float64(0)) != 0 {
		goto s
	}
	F = 0
t:
	d = F
	goto b
o:
	if l == 0 {
		W = *(*int32)(unsafe.Add(a, uint32(b)+20))
		aa = *(*float64)(unsafe.Add(a, uint32(b)))
		i = base.F64_convert_i32_s(W)
		j = aa
		goto d
	}
	d = 0 - l
	goto b
p:
	if c != 0 {
		d = c
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = *(*float64)(unsafe.Add(a, uint32(b)+8))
	i = ab
	j = base.F64_convert_i32_s(X)
	goto d
q:
	E = -1
	goto r
s:
	F = E
	goto t
f:
	d = 0
	goto b
i:
	n = e
	goto j
l:
	r = 1
	L = I - r
	if L != 0 {
		p = p + r
		q = q + r
		I = L
		goto k
	}
	g = o
	goto g
m:
	s = g
	goto n
}
func Fn11774(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, x, y, z, W, X, Y, Z, aa, ab, ac, ad, e, A, B int32
	var C, g, c, d, D, ae, h, E, af, i, F, ag, j, G, ah, k int32
	var H, ai, l, I, aj, J, K, ak, n, L, N, al, O, P, o, am int32
	var p, an, q, r, s, Q, R, S, t, T, u, U, f, ao, V, ap int32
	var v int32
	w = 5381
	if 8 <= uint32(l1) {
		goto j
	}
	c = l0
	d = w
	D = l1
k:
	switch D - 1 {
	case 0:
		J = c
		K = d
		goto a
	case 1:
		l = c
		I = d
		goto b
	case 2:
		k = c
		H = d
		goto c
	case 3:
		j = c
		G = d
		goto d
	case 4:
		i = c
		F = d
		goto e
	case 5:
		h = c
		E = d
		goto f
	case 6:
		goto l
	default:
		n = d
	}
m:
	L = n | -2147483648
	N = *(*int32)(unsafe.Add(a, _consts[124]))
	al = *(*int32)(unsafe.Add(a, _consts[125]))
	O = *(*int32)(unsafe.Add(a, uint32(N+(n|al)<<2)))
	if O != -1 {
		goto n
	}
o:
	f = Fn9489(m, l1, 1, 24)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto p
	}
	if f == 0 {
		v = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 644245094401
	V = f + 16
	if l1 != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = L
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+V))) = uint8(ap)
	v = f
g:
	return v
j:
	b = l0
	x = w
	y = l1
s:
	z = 7
	W = int32(*(*int8)(unsafe.Add(a, uint32(b+z))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(b+6))))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(b+5))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(b+4))))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	ac = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	ad = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	e = 33
	A = W + (X+(Y+(Z+(aa+(ab+(ac+(ad+x*e)*e)*e)*e)*e)*e)*e)*e
	B = 8
	C = b + B
	g = y - B
	if uint32(z) < uint32(g) {
		b = C
		x = A
		y = g
		goto s
	}
	c = C
	d = A
	D = g
	goto k
a:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	n = ak + K*33
	goto m
b:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	J = l + 1
	K = aj + I*33
	goto a
c:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	l = k + 1
	I = ai + H*33
	goto b
d:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	k = j + 1
	H = ah + G*33
	goto c
e:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	j = i + 1
	G = ag + F*33
	goto d
f:
	af = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	i = h + 1
	F = af + E*33
	goto e
l:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	h = c + 1
	E = ae + d*33
	goto f
n:
	P = O
t:
	o = P + N
	am = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if am != L {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+20))
	an = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if an != l1 {
		goto h
	}
	q = 0
	if l1 == q {
		u = q
		goto i
	}
	r = p + 16
	s = l0
	Q = l1
u:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if R == S {
		goto v
	}
	u = R - S
i:
	if u == 0 {
		v = p
		goto g
	}
h:
	U = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if U != -1 {
		P = U
		goto t
	}
	goto o
v:
	t = 1
	T = Q - t
	if T != 0 {
		r = r + t
		s = s + t
		Q = T
		goto u
	}
	u = q
	goto i
p:
	return 0
q:
	base.MemoryCopy(m, V, l0, l1)
	goto r
}
func Fn12003(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = Fn12033(m, 8484008, 67108864, 0)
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
	*(*int32)(unsafe.Add(a, _consts[104])) = 5
	return -1
d:
	*(*int32)(unsafe.Add(a, _consts[104])) = 66
	return -1
b:
	E = Fn12021(m, b)
	a = m.M
	F = Fn12021(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[104])) = 48
	return -1
g:
	D = Fn27712(m, b)
	a = m.M
	return -1
a:
	return 0
e:
	c = Fn12033(m, 8484008, 67108864, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c < 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, _consts[126]))
	f = *(*int32)(unsafe.Add(a, _consts[127]))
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
	g = Fn27980(m, n, d*12)
	a = m.M
	if g == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[127]))
	q = (d - p) * 12
	if q != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, _consts[127])) = d
	*(*int32)(unsafe.Add(a, _consts[126])) = g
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
	j = Fn27980(m, h, e*12)
	a = m.M
	if j == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[127]))
	t = (e - s) * 12
	if t != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, _consts[127])) = e
	*(*int32)(unsafe.Add(a, _consts[126])) = j
	u = j
	goto k
s:
	base.MemoryFill(m, j+s*12, int32(0), t)
	goto t
l:
	B = Fn12021(m, b)
	a = m.M
	C = Fn12021(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[104])) = v
	return -1
}
func Fn12117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = 8755
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	j = i
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 8756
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
func Fn12212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	l = *(*int32)(unsafe.Add(a, _consts[128]))
	n = *(*int32)(unsafe.Add(a, _consts[129]))
	if j == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	m.T0[l].(func(*base.Module, int32, int32, int32))(m, n, 9297306, b - -64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = e
	c = h
b:
	z = *(*int32)(unsafe.Add(a, _consts[128]))
	A = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	m.T0[z].(func(*base.Module, int32, int32, int32))(m, A, 9295799, b+48)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn12637(m, b+92, l2, l3)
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
	Fn12201(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[128]))
	p = *(*int32)(unsafe.Add(a, _consts[129]))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if O != 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	m.T0[o].(func(*base.Module, int32, int32, int32))(m, p, 9297306, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	U = *(*int32)(unsafe.Add(a, _consts[129]))
	V = *(*int32)(unsafe.Add(a, _consts[128]))
	m.T0[V].(func(*base.Module, int32, int32, int32))(m, U, 9355080, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn12201(m, c)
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
	m.T0[l].(func(*base.Module, int32, int32, int32))(m, n, 9297266, b+80)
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
	F = *(*int32)(unsafe.Add(a, _consts[128]))
	G = *(*int32)(unsafe.Add(a, _consts[129]))
	H = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	m.T0[F].(func(*base.Module, int32, int32, int32))(m, G, 8580213, b+32)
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
	m.T0[o].(func(*base.Module, int32, int32, int32))(m, p, 9297266, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn12258(m *base.Module, l0 int32, l1 int32) int32 {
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
	aA = 23246836
	f = 0
	if uint32(l0) <= 65535 {
		goto n
	}
	v = *(*int32)(unsafe.Add(b, _consts[130]))
	if v == 0 {
		k = f
		goto c
	}
	if v <= 0 {
		k = f
		goto c
	}
	aE = *(*int32)(unsafe.Add(b, _consts[131]))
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
	aH = 23247320
	g = 0
	if uint32(l0) <= 65535 {
		goto t
	}
	I = *(*int32)(unsafe.Add(b, _consts[132]))
	if I == 0 {
		l = g
		goto d
	}
	if I <= 0 {
		l = g
		goto d
	}
	aL = *(*int32)(unsafe.Add(b, _consts[133]))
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
	p = *(*int32)(unsafe.Add(b, _consts[134]))
	if p == 0 {
		k = f
		goto c
	}
	if p <= 0 {
		k = f
		goto c
	}
	aB = *(*int32)(unsafe.Add(b, _consts[135]))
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
	C = *(*int32)(unsafe.Add(b, _consts[136]))
	if C == 0 {
		l = g
		goto d
	}
	if C <= 0 {
		l = g
		goto d
	}
	aI = *(*int32)(unsafe.Add(b, _consts[137]))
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
	aO = 23247244
	i = 0
	if uint32(l0) <= 65535 {
		goto M
	}
	W = *(*int32)(unsafe.Add(b, _consts[138]))
	if W == 0 {
		n = i
		goto e
	}
	if W <= 0 {
		n = i
		goto e
	}
	aS = *(*int32)(unsafe.Add(b, _consts[139]))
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
	aV = 23247384
	j = 0
	if uint32(l0) <= 65535 {
		goto S
	}
	aj = *(*int32)(unsafe.Add(b, _consts[140]))
	if aj == 0 {
		o = j
		goto f
	}
	if aj <= 0 {
		o = j
		goto f
	}
	aZ = *(*int32)(unsafe.Add(b, _consts[141]))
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
	Q = *(*int32)(unsafe.Add(b, _consts[142]))
	if Q == 0 {
		n = i
		goto e
	}
	if Q <= 0 {
		n = i
		goto e
	}
	aP = *(*int32)(unsafe.Add(b, _consts[143]))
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
	ad = *(*int32)(unsafe.Add(b, _consts[144]))
	if ad == 0 {
		o = j
		goto f
	}
	if ad <= 0 {
		o = j
		goto f
	}
	aW = *(*int32)(unsafe.Add(b, _consts[145]))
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
func Fn12512(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, S, T, U, u, v, w, l, x, V, n, W, y, j, z, g int32
	var e, c, A, B, C, D, o, X, E, Y, Z, aa, ab, b, h, F int32
	var i, G, p, H, I, J, K, ac, f, ad, ae, q, af, r, L, N int32
	var O, s, P, Q, t, R, ag, k int32
	d = 0
	if l0 == d {
		k = d
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if S == 0 {
		goto e
	}
	if l0 == 0 {
		goto f
	}
	u = Fn27955(m, l0)
	a = m.M
	v = 0
	if v < u {
		goto g
	}
	w = v
h:
	l = w
i:
	if l == 0 {
		k = d
		goto c
	}
	x = l + 20
	V = *(*int32)(unsafe.Add(a, _consts[146]))
	n = m.T0[V].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if n == 0 {
		k = d
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if y == 0 {
		goto j
	}
	j = l0
	z = y
	g = n
	e = d
	c = x
k:
	if c-e <= 3 {
		goto l
	}
	b = z
	h = g
	F = c
m:
	if uint32((b-48)&255) < 10 {
		f = b
		goto a
	}
	if uint32((b+-64)&255) < 27 {
		f = b
		goto a
	}
	if uint32((b-97)&255) < 26 {
		f = b
		goto a
	}
	i = b & 255
	switch i - 33 {
	case 0, 6, 7, 8, 9, 12, 13, 62:
		f = b
		goto a
	case 1, 2, 3, 4, 5, 10, 11, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61:
		goto n
	default:
	}
	if i == 126 {
		f = b
		goto a
	}
n:
	if l1 == 0 {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if G == 0 {
		goto d
	}
	p = l1
	H = G
o:
	if i == H {
		goto p
	}
	I = p + 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if J != 0 {
		p = I
		H = J
		goto o
	}
d:
	K = 0
q:
	if K == 0 {
		goto r
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	f = ac
a:
	*(*uint8)(unsafe.Add(a, uint32(h+e))) = uint8(f)
	s = e + 1
s:
	P = j + 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if Q != 0 {
		j = P
		z = Q
		g = h
		e = s
		c = F
		goto k
	}
	t = h
	R = s
t:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(t+R))) = uint8(ag)
	k = t
c:
	return k
e:
	T = Fn12622(m, l0)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		return T
	}
b:
	return 0
f:
	l = 0
	goto i
g:
	w = u
	goto h
j:
	t = n
	R = d
	goto t
r:
	q = h + e
	af = 37
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(af)
	r = b & 15
	if uint32(r) < 10 {
		goto u
	}
	L = r + 55
v:
	*(*uint8)(unsafe.Add(a, uint32(q+2))) = uint8(L)
	N = int32(uint32(i) >> 4)
	if uint32(i) < 160 {
		goto w
	}
	O = N + 55
x:
	*(*uint8)(unsafe.Add(a, uint32(q+1))) = uint8(O)
	s = e + 3
	goto s
y:
	ad = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[ad].(func(*base.Module, int32))(m, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	return 0
l:
	if 0 < c {
		goto z
	}
	o = 1
A:
	X = *(*int32)(unsafe.Add(a, _consts[147]))
	E = m.T0[X].(func(*base.Module, int32, int32) int32)(m, g, o)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if E == 0 {
		goto B
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	b = ab
	h = E
	F = o
	goto m
z:
	if 999999999 < uint32(c) {
		goto y
	}
	A = 1000000000
	B = 1
	C = int32(uint32(c+B) >> (uint(B) % 32))
	if uint32(A-C) < uint32(c) {
		goto C
	}
	D = C + c
D:
	o = D
	goto A
C:
	D = A
	goto D
B:
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[Z].(func(*base.Module, int32))(m, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	return 0
p:
	K = p
	goto q
u:
	L = r | 48
	goto v
w:
	O = N | 48
	goto x
}
func Fn12601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, C, c, D, g, E, F, j, G, H, p, q, I, e, k, b int32
	var J, l, r, f, s, n, K, L, t, N, O, P, Q, R, u, v int32
	var S, T, o, U, w, V, W, X, Y, x, Z, aa, y, z, ab, A int32
	var ac, ad, B, h, i, ae, af int32
	var ag int64
	_, _, _, _ = Q, V, aa, ac
	d = 0
	C = m.G0
	c = C - 32
	m.G0 = c
	Fn12395(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l0 == 0 {
		h = d
		i = d
		goto d
	}
	g = Fn12507(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if g == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F != 0 {
		p = l0
		q = d
		goto e
	}
	j = Fn12504(m, l0, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if j != 0 {
		p = j
		q = j
		goto e
	}
	Fn12496(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = d
	i = d
d:
	ae = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[ae].(func(*base.Module, int32))(m, i)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		m.G0 = c + 32
		return h
	}
a:
	return 0
f:
	b = Fn12595(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if b != 0 {
		goto i
	}
	B = d
j:
	h = B
	i = k
	goto d
h:
	e = l0
	k = d
	goto f
e:
	Fn12496(m, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = p
	k = q
	goto f
i:
	l = *(*int32)(unsafe.Add(a, _consts[148]))
	if l <= 0 {
		goto c
	}
	r = 1
	f = l<<4 + 25695456
	s = l + r
k:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 8836 {
		goto l
	}
	if n == 0 {
		goto b
	}
	W = m.T0[n].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f+4)))
	x = m.T0[Y].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x == 0 {
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(f+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ag
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if ab != 0 {
		goto m
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	ac = Fn12596(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	B = A
	goto j
b:
	y = 1
	z = s - y
	if uint32(y) < uint32(z) {
		f = f - 16
		s = z
		goto k
	}
	goto c
n:
	aa = Fn12021(m, u)
	a = m.M
	goto b
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if K != 45 {
		goto g
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if L != 0 {
		goto g
	}
	t = Fn12034(m, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	if !(0 <= t) {
		goto b
	}
o:
	if base.B2i32(8 < uint32(l2-r)) == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, _consts[146]))
	o = m.T0[T].(func(*base.Module, int32) int32)(m, 4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if o == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8834
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8838
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	goto c
g:
	O = Fn12599(m, e, 1, c+28)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto b
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	Q = Fn27917(m, c+13, 15, 8949581, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	v = Fn13307(m, u, c+13)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if v == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8832
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8837
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	goto c
q:
	V = Fn12021(m, w)
	a = m.M
	goto b
m:
	h = b
	i = k
	goto d
}
func Fn12690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, S, T, U, V, W, X, o, G, g, h, i, Y, p, q, r int32
	var Z, b, s, aD, aE, aa, t, ab, ac, H, c, I, j, ad, J, ae int32
	var af, u, v, ag, ah, aF, K, ai, aj, L, d, N, k, ak, O, al int32
	var am, w, x, an, ao, aG, ap, y, aq, ar, l, as, aH, n, at, au int32
	var av, P, aw, ax, ay, az, Q, aA, z, aB, aI, aC, aJ, A, B, C int32
	var R, D, e, E, aK, F int32
	f = 0
	if uint32(l1) < 2 {
		F = f
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 25 < uint32(S|32-97) {
		F = f
		goto a
	}
	T = S & 63 * 3
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[149]))))
	if U == 0 {
		F = f
		goto a
	}
	V = 1
	W = l1 - V
	X = int32(*(*uint16)(unsafe.Add(a, uint32(T)+uint32(_consts[150]))))
	o = X
	G = X + U
	g = f
	h = V
	i = f
h:
	Y = 1
	p = int32(uint32(G-o)>>(uint(Y)%32)) + o
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p<<(uint(Y)%32))+uint32(_consts[151]))))
	r = q + 23258272
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[152]))))
	b = Z & 63
	s = l0 + h
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[153]))))
	aa = aD - aE
	if aa != 0 {
		y = aa
		goto e
	}
	t = q + 23258274
	ab = s + 1
	if uint32(l1) < uint32(b) {
		goto i
	}
	ai = b - 1
	if ai == 0 {
		goto j
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aj == 0 {
		goto k
	}
	L = s + 2
	d = t
	N = ai - 1
	k = aj
l:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if k != ak {
		w = d
		x = k
		goto b
	}
	if ak == 0 {
		w = d
		x = k
		goto b
	}
	if N == 0 {
		w = d
		x = k
		goto b
	}
	O = 1
	al = d + O
	am = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if am != 0 {
		L = L + O
		d = al
		N = N - O
		k = am
		goto l
	}
	w = al
	x = 0
b:
	an = w
	ao = x
m:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	ap = ao - aG
n:
	y = ap
e:
	if y < 0 {
		goto o
	}
	if y != 0 {
		goto p
	}
	aq = 0
	ar = base.I32_extend8_s(Z)
	l = b + h
	as = base.B2i32(uint32(l1) <= uint32(l))
	if as == aq {
		goto q
	}
	n = aq
r:
	at = base.B2i32(uint32(n|32-123) < 4294967270) & base.B2i32(uint32(n-58) < 4294967286)
	au = base.B2i32(n == 59)
	if au == 0 {
		goto s
	}
t:
	P = b + r + 1
	aw = 2
	ax = au + l
u:
	az = P
	Q = P
	aA = aw
	z = ax
v:
	if ar&64 == 0 {
		e = Q
		E = z
		goto c
	}
	aB = Q + aA
	if at|as != 0 {
		e = aB
		E = z
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	aC = p + aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+r)+2)))
	A = aC
	B = aC + aJ
	C = aB
	R = l
	D = z
f:
	if uint32(A) < uint32(B) {
		o = A
		G = B
		g = C
		h = R
		i = D
		goto h
	}
	e = C
	E = D
c:
	if e == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = E
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aK
	F = e + 1
a:
	return F
i:
	if W == 0 {
		goto x
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ac == 0 {
		goto y
	}
	H = s + 2
	c = t
	I = W - 1
	j = ac
z:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if j != ad {
		u = c
		v = j
		goto d
	}
	if ad == 0 {
		u = c
		v = j
		goto d
	}
	if I == 0 {
		u = c
		v = j
		goto d
	}
	J = 1
	ae = c + J
	af = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if af != 0 {
		H = H + J
		c = ae
		I = I - J
		j = af
		goto z
	}
	u = ae
	v = 0
d:
	ag = u
	ah = v
A:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	K = ah - aF
B:
	if K != 0 {
		y = K
		goto e
	}
	e = g
	E = i
	goto c
x:
	K = 0
	goto B
y:
	ag = t
	ah = 0
	goto A
j:
	ap = 0
	goto n
k:
	an = t
	ao = 0
	goto m
o:
	A = o
	B = p
	C = g
	R = h
	D = i
	goto f
p:
	A = p + 1
	B = G
	C = g
	R = h
	D = i
	goto f
q:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l))))
	n = aH
	goto r
g:
	az = ay
	Q = g
	aA = 0
	z = i
	goto v
C:
	av = b + r + 1
	if base.B2i32(n != 61)&at == 0 {
		ay = av
		goto g
	}
	P = av
	aw = 2
	ax = l
	goto u
s:
	if 0 <= ar {
		goto D
	}
	if l2 != 0 {
		goto C
	}
	goto t
D:
	ay = b + r + 1
	goto g
w:
	return 0
}
func Fn12821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var g, y, f, p, z, q, r, d, A, B, j, C, D, s, E, t int32
	var u, e, F, G, k, H, h, I, v, o, J, K, w, L, l, N int32
	var O, b, P, n, Q, x, R, i, S, c int32
	g = 0
	y = m.G0
	f = y - 32
	m.G0 = f
	if l1 == g {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if D != 3 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if h <= I {
		goto e
	}
f:
	O = *(*int32)(unsafe.Add(a, _consts[146]))
	b = m.T0[O].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	x = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = x + 1
	R = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(R+x<<2))) = b
	c = b
b:
	m.G0 = f + 32
	return c
c:
	p = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = 9080702
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	d = 0
	A = Fn12213(m, d, d, d, d, d, 14, p, 3, d, r, q, d, z-q, 9312576, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if 0 <= A {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	j = 0
	Fn12202(m, j, j, j, 14, j)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		c = g
		goto b
	}
a:
	return 0
d:
	s = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = 8551098
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = u
	e = 0
	F = Fn12213(m, e, e, e, e, e, 14, s, 3, e, u, t, e, E-t, 9312576, f+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if 0 <= F {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	k = 0
	Fn12202(m, k, k, k, 14, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = g
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	i = 0
	Fn12202(m, i, i, i, 14, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = i
	goto b
e:
	if h <= 0 {
		goto i
	}
	if 536870911 < uint32(h) {
		goto h
	}
	v = 1
	o = int32(uint32(h+v)>>(uint(v)%32)) + h
j:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	K = *(*int32)(unsafe.Add(a, _consts[147]))
	w = m.T0[K].(func(*base.Module, int32, int32) int32)(m, J, o<<2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if w == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = w
	goto f
i:
	o = 4
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	l = 0
	Fn12202(m, l, l, l, 14, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = 0
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	n = 0
	Fn12202(m, n, n, n, 14, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = 0
	goto b
}
func Fn13086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, e, t, b, u, f, v, n, c, w, x, d, y, z, A, o int32
	var p, B, i, q, C, j, D, E, F, G, g, H, I, r, k, J int32
	var K, L, N, l int32
	var h int64
	_ = F
	s = m.G0
	e = s - 32
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, _consts[146]))
	b = m.T0[t].(func(*base.Module, int32) int32)(m, 120)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	base.MemoryFill(m, b+4, int32(0), int32(116))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 9001877
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	n = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 6
	switch l1 - n {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 20, 27, 28, 42, 43:
		goto f
	default:
		r = 256
	case 18, 24, 26:
		goto g
	case 44, 45:
		k = l0
		goto c
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	k = l0
c:
	J = *(*int32)(unsafe.Add(a, _consts[154]))
	K = Fn12228(m, J, k, 9001877, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l1
	l = b
d:
	m.G0 = e + 32
	return l
a:
	return 0
e:
	f = 0
	Fn12202(m, f, f, f, 15, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 0
	goto d
f:
	r = 16640
	goto h
g:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 64
	c = Fn12912(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1011
	x = *(*int32)(unsafe.Add(a, _consts[146]))
	d = m.T0[x].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d == 0 {
		goto k
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = h
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = 33
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	o = 0
	p = Fn27917(m, o, o, 9209773, e+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+32))
	q = p + 1
	C = *(*int32)(unsafe.Add(a, _consts[146]))
	j = m.T0[C].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	if j == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	F = Fn27917(m, j, q, 9209773, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p - 3
	g = c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	H = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H | 134217728
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = I
	goto c
j:
	g = 0
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[z].(func(*base.Module, int32))(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 0
	goto b
l:
	Fn12914(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = 0
	goto b
i:
	Fn12915(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = 0
	goto d
}
func Fn13350(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var B, h, e, s, C, t, D, f, i, E, j, F, G, H, k, I int32
	var J, d, u, b, p, l, K, L, v, N, O, w, q, n, P, Q int32
	var R, x, o, y, S, T, r, z, g, U, V, A, W, X, Y, Z int32
	var aa, c int32
	B = m.G0
	h = B - 16
	m.G0 = h
	e = *(*int32)(unsafe.Add(a, uint32(l1)+716))
	if e == 0 {
		goto n
	}
	if l6 != 0 {
		goto o
	}
p:
	if l2 == 0 {
		goto q
	}
	if l3 == 0 {
		goto r
	}
	I = Fn13426(m, l0, e, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	if I == 0 {
		goto s
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if d <= 127 {
		goto t
	}
	if d <= 511 {
		goto u
	}
	if d == 512 {
		goto v
	}
	if d == 1024 {
		goto w
	}
	if d == 2048 {
		goto x
	}
h:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
	if l4 != 0 {
		goto y
	}
z:
	if l5 != 0 {
		w = u
		goto i
	}
j:
	q = 1
k:
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if q == 0 {
		goto A
	}
	if n == 0 {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Q != 0 {
		goto l
	}
	if n == 0 {
		goto C
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+16))
	x = R
D:
	if x&2097152 != 0 {
		goto l
	}
	c = 0
a:
	m.G0 = h + 16
	return c
n:
	c = 0
	goto a
o:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l6))) = s
	C = *(*int32)(unsafe.Add(a, uint32(l1)+712))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = C
	t = Fn15762(m, s, 21)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	if t == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	if f == 0 {
		goto f
	}
	i = Fn16455(m, f, h+4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if i < 0 {
		goto f
	}
	j = 0
	if f == j {
		k = j
		goto g
	}
	if i < 0 {
		k = j
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if F <= i {
		k = j
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G+i<<2)))
	k = H
g:
	*(*int32)(unsafe.Add(a, uint32(l6))) = k
f:
	if l2|l3 == 0 {
		c = 1
		goto a
	}
	goto p
c:
	return 0
q:
	c = 0
	goto a
r:
	c = 0
	goto a
s:
	c = 0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l5))) = w
	goto j
b:
	p = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0+b<<2)+840))
	if l == p {
		q = p
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if K != 0 {
		goto E
	}
	v = 1
F:
	if v == 0 {
		q = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	if l4 != 0 {
		goto G
	}
H:
	if l5 == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+b<<2)+900))
	w = O
	goto i
x:
	b = 13
	goto b
w:
	b = 12
	goto b
I:
	b = 9
	goto b
v:
	b = 8
	goto b
J:
	b = 6
	goto b
K:
	b = 5
	goto b
L:
	b = 4
	goto b
M:
	b = 3
	goto b
N:
	b = 2
	goto b
O:
	b = 1
	goto b
t:
	switch d {
	case 0:
		goto I
	case 1:
		b = 0
		goto b
	case 2:
		goto O
	default:
		goto h
	case 4:
		goto N
	case 8:
		goto M
	case 16:
		goto L
	case 32:
		goto K
	}
u:
	if d == 128 {
		goto J
	}
	if d != 256 {
		goto h
	}
	b = 7
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto z
E:
	L = Fn15020(m, l)
	a = m.M
	v = L
	goto F
G:
	N = *(*int32)(unsafe.Add(a, uint32(l0+b<<2)+676))
	*(*int32)(unsafe.Add(a, uint32(l4))) = N
	goto H
A:
	Fn13508(m, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	c = 0
	goto a
B:
	c = 0
	goto a
l:
	o = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if l4 == 0 {
		goto m
	}
	if o == 64 {
		goto m
	}
	y = 0
	S = *(*int32)(unsafe.Add(a, uint32(l4)))
	if S == y {
		c = y
		goto a
	}
m:
	if l7 != 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(T-1024) < 4294967041 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if r != 128 {
		goto P
	}
	switch o - 2 {
	case 0:
		g = 9201767
		goto e
	default:
		c = 1
		goto a
	case 14:
		goto Q
	}
C:
	x = 0
	goto D
d:
	c = 1
	goto a
e:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	A = Fn13540(m, U, g, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if A == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn13508(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn13507(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	goto d
Q:
	g = 9170832
	goto e
R:
	g = 9170808
	goto e
P:
	if r != 64 {
		goto S
	}
	switch o - 2 {
	case 0:
		g = 9201745
		goto e
	default:
		c = 1
		goto a
	case 14:
		goto R
	}
S:
	if r != 4 {
		goto d
	}
	z = 1
	if o != z {
		c = z
		goto a
	}
	g = 9175052
	goto e
}
func Fn13566(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, i, S, d, T, b, c, U, V, W, v, X, Y, o, j int32
	var l, Z, aa, ab, n, ac, ad, w, e, x, y, ae, z, p, A, af int32
	var ag, B, C, D, ah, E, ai, aj, g, q, ak, al, am, an, F, ao int32
	var ap, aq, ar, as, at, au, av, f, G, H, aw, I, r, J, ax, ay int32
	var K, L, N, az, O, aA, aB, h, P, aC, aD, aE, aF, aG, aH, aI int32
	var Q, aJ, k, aK, s, R, aL, aM, aN, aO int32
	_, _, _, _, _ = ac, af, ai, ax, aA
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if u != 0 {
		d = u
		goto g
	}
	i = Fn16444(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if i != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = i
	if i != 0 {
		d = i
		goto g
	}
	return 0
g:
	T = m.G0
	b = T - 1216
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+1212)) = 0
	c = Fn15732(m, 9039, 9040)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if c != 0 {
		goto n
	}
o:
	if c == 0 {
		goto p
	}
	if d == 0 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	o = Y
r:
	if 0 < o {
		goto s
	}
t:
	e = b + 1212
	if l1 != 0 {
		goto u
	}
	x = 0
v:
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = 0
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y != 0 {
		goto x
	}
	z = Fn27979(m, 1, 4104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z == 0 {
		goto y
	}
	p = Fn27747(m, l1)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(A))) = p
	if p != 0 {
		C = p
		goto h
	}
	af = 25709124
	ag = *(*int32)(unsafe.Add(a, _consts[104]))
	Fn27978(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[104])) = ag
	B = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	g = B
b:
	if g != 0 {
		goto z
	}
A:
	P = 0
	aC = *(*int32)(unsafe.Add(a, _consts[104]))
	if aC == P {
		goto B
	}
	Fn14959(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn14960(m, 8975150, 1006, 8723779)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	aF = *(*int32)(unsafe.Add(a, _consts[104]))
	Fn14961(m, 2, aF, 9232076, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn14960(m, 8975150, 1008, 8723779)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Q = 0
	Fn14961(m, 20, 524290, Q, Q)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	k = P
c:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+1212))
	if aK != 0 {
		goto C
	}
D:
	Fn15734(m, c)
	a = m.M
	aO = m.ExcPending
	if aO == 0 {
		m.G0 = b + 1216
		return k
	}
a:
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 9075
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 9044
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 9043
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 9041
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 9042
	goto o
p:
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8975150, 958, 8723779)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 20, 524303, v, v)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	k = t
	goto c
q:
	o = -1
	goto r
s:
	j = t
E:
	l = 0
	if d == l {
		n = l
		goto e
	}
	if j < 0 {
		n = l
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if Z <= j {
		n = l
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+j<<2)))
	n = ab
e:
	ac = Fn15736(m, c, n)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	w = j + 1
	if o != w {
		j = w
		goto E
	}
	goto t
u:
	x = e
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[104])) = 28
	g = 0
	goto b
h:
	D = Fn27698(m, C)
	a = m.M
	if D == 0 {
		goto F
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	E = 4
	ai = Fn15856(m, ah+E, D+9, 4097)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	g = aj + E
	goto b
x:
	ae = *(*int32)(unsafe.Add(a, uint32(y)))
	C = ae
	goto h
y:
	*(*int32)(unsafe.Add(a, _consts[104])) = 48
	g = 0
	goto b
F:
	g = 0
	goto b
z:
	q = g
G:
	ak = Fn27955(m, l1)
	a = m.M
	al = Fn27955(m, q)
	a = m.M
	if uint32(ak+al-1023) <= 4294966270 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	ap = Fn14270(m, b+176, 1024, 8561871, b+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn12064(m, b+176, b+32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto I
	}
J:
	if 4294966273 <= uint32(ap-1024) {
		goto K
	}
L:
	k = 0
	goto c
H:
	Fn14959(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn14960(m, 8975150, 986, 8723779)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	F = 0
	Fn14961(m, 20, 270, F, F)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	k = 0
	goto c
i:
	f = b + 1212
	if l1 != 0 {
		goto M
	}
	G = 0
N:
	if G == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = 0
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if H != 0 {
		goto P
	}
	I = Fn27979(m, 1, 4104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I == 0 {
		goto Q
	}
	r = Fn27747(m, l1)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(J))) = r
	if r != 0 {
		L = r
		goto j
	}
	ax = 25709124
	ay = *(*int32)(unsafe.Add(a, _consts[104]))
	Fn27978(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[104])) = ay
	K = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	h = K
d:
	if h != 0 {
		q = h
		goto G
	}
	goto A
I:
	at = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if at&61440 == 16384 {
		goto i
	}
	goto J
K:
	au = Fn13416(m, d, b+176, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto i
	}
	goto L
M:
	G = f
	goto N
O:
	*(*int32)(unsafe.Add(a, _consts[104])) = 28
	h = 0
	goto d
j:
	N = Fn27698(m, L)
	a = m.M
	if N == 0 {
		goto R
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	O = 4
	aA = Fn15856(m, az+O, N+9, 4097)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	h = aB + O
	goto d
P:
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	L = aw
	goto j
Q:
	*(*int32)(unsafe.Add(a, _consts[104])) = 48
	h = 0
	goto d
R:
	h = 0
	goto d
B:
	k = 1
	goto c
C:
	s = b + 1212
	if s == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if R == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(R)))
	aM = Fn27697(m, aL)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn27978(m, aN)
	a = m.M
	switch aM + 1 {
	case 0:
		goto f
	case 1:
		goto f
	default:
	}
k:
	*(*int32)(unsafe.Add(a, _consts[104])) = 28
f:
	goto D
	goto f
}
func Fn13725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	a := m.M
	var y, b, z, k, A, d, l, B, C, D, E, F, G, g, H, h int32
	var I, J, K, L, n, N, O, f, i, P, o, Q, p, j, R, S int32
	var T, U, V, q, W, e, X, Y, Z, r, aa, ab, s, t, u, ac int32
	var ad, ae, af, ag, ah, v, ai, aj, ak, al, w, am, c int32
	var x, an, ao int64
	y = m.G0
	b = y - 80
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = Fn15838(m, l5, 8982545, 33)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2596)) = k
	d = -2
	if k == 0 {
		c = d
		goto b
	}
	l = Fn15838(m, l5, 8982545, 37)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2600)) = l
	if l == 0 {
		c = d
		goto b
	}
	if l5 != 0 {
		goto f
	}
g:
	D = Fn15101(m, l8, 9081039)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l11 == 0 {
		goto d
	}
	if l10 != 855 {
		goto d
	}
	if D == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = Fn15496(m, F, 9128487, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if g != 0 {
		goto h
	}
i:
	Fn15498(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14960(m, 8982545, 49, 8788421)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 20, 786691, n, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = d
b:
	m.G0 = b + 80
	return c
a:
	return 0
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	base.MemoryCopy(m, C, l4, l5)
	goto g
d:
	e = Fn15058(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2476)) = e
	if e == 0 {
		goto j
	}
	if l8 == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l8)+16))
	s = ab & 983047
l:
	t = 0
	u = base.B2i32(z == 1)
	ac = Fn15060(m, e, l8, t, t, u)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac <= 0 {
		goto c
	}
	ae = Fn15074(m, e, 9, l5, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae <= 0 {
		goto c
	}
	if s == 7 {
		goto m
	}
e:
	v = 0
	ai = Fn15060(m, e, v, l2, v, u)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai <= 0 {
		goto c
	}
	c = 1
	goto b
n:
	Fn15498(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = b + 32
	i = Fn15109(m, l11)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = 0
	if i == o {
		p = o
		goto o
	}
	Q = Fn27955(m, i)
	a = m.M
	p = Q
o:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(f))) = 8445505
	j = b + 12
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	x = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(j))) = x
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	an = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ao
	S = Fn15490(m, h, l2, l3, b+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto p
	}
	Fn14959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn14960(m, 8982545, 57, 8788421)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 20, 786691, q, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = d
	goto b
h:
	h = Fn15486(m, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2480)) = h
	if h != 0 {
		goto n
	}
	goto i
p:
	c = 1
	goto b
j:
	Fn14959(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn14960(m, 8982545, 65, 8788421)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 20, 786691, r, r)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = d
	goto b
k:
	s = 0
	goto l
c:
	Fn14959(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn14960(m, 8982545, 80, 8788421)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 20, 786691, w, w)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = d
	goto b
m:
	ag = Fn15074(m, e, 17, l9, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag <= 0 {
		goto c
	}
	goto e
	goto e
}
func Fn13978(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, c, w, i, j, x, k, y, z, A, B, C, D, E, F int32
	var d, l, n, o, G, g, H, I, e, J, b, K, L, N, O, P int32
	var p, Q, q, R, S, r, s, T, U, V, W, X, t, Y, Z, h int32
	var f, aa int32
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < 0 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if c != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if w == 4 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)+116))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+40)))
	if x&8 != 0 {
		d = c
		goto b
	}
	if c != 0 {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if k < 772 {
		d = c
		goto b
	}
	if k == 65536 {
		d = c
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+225)))
	if y&32 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if z == 0 {
		goto i
	}
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	if B != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+8))
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, 146)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	d = F
b:
	if d == 0 {
		goto c
	}
	l = 24
	n = 28
l:
	o = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(G)+116))
	H = *(*int32)(unsafe.Add(a, uint32(g+l)))
	I = *(*int32)(unsafe.Add(a, uint32(g+n)))
	e = l0 + 336
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, H, I, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if b == 0 {
		h = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = b
	L = Fn15884(m, l1, e, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = *(*int32)(unsafe.Add(a, uint32(q)+116))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+40)))
	if S&8 != 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r < 772 {
		goto g
	}
	if r != 65536 {
		goto n
	}
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	T = *(*int32)(unsafe.Add(a, uint32(s)+4))
	U = Fn13537(m, l0, 9076375, s+72, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		h = o
		goto f
	}
n:
	if 65 <= uint32(b) {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if Z == 0 {
		goto p
	}
	if b != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+896)) = b
s:
	h = 1
f:
	f = h
d:
	aa = m.G0
	m.G0 = aa + 32
	return f
h:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = 16
	n = 20
	goto l
i:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2010)))
	if A&16 == 0 {
		goto c
	}
	goto j
a:
	return 0
k:
	f = 0
	goto d
m:
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn14960(m, 8987079, 652, 8931373)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = 0
	Fn13931(m, l0, 80, 786691, p, p)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = 0
	goto d
o:
	Fn14959(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14960(m, 8987079, 671, 8931373)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = 0
	Fn13931(m, l0, 80, 786691, t, t)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = 0
	goto d
p:
	if b != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+828)) = b
	goto s
t:
	base.MemoryCopy(m, l0+764, e, b)
	goto u
q:
	base.MemoryCopy(m, l0+832, e, b)
	goto r
}
func Fn14328(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, X, Y, o, b, p, c, q, r, s, Z, aa, t, u, v int64
	var ab, ac, w, x, y, ad, ae, z, A, B, C, D, af, ag, E, F int64
	var G, ah, ai, H, I, J, K, L int64
	var N, O, P, d, e, Q, R, f, g, h, S, T, i, j, U, V int32
	var k, W int32
	l = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	n = l * l
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(n)
	X = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	o = X * Y
	b = 32
	p = o + int64(uint64(n)>>(uint(b)%64))
	c = 4294967295
	q = p&c + o
	*(*uint32)(unsafe.Add(a, uint32(l0)+4)) = uint32(q)
	N = base.I32_wrap_i64(int64(uint64(q) >> (uint(b) % 64)))
	O = N + base.I32_wrap_i64(int64(uint64(p)>>(uint(b)%64)))
	r = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	s = base.I64_extend_i32_u(O) + r*r
	Z = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	t = Z * aa
	u = s&c + t
	v = u&c + t
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(v)
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	w = ab * ac
	P = base.I32_wrap_i64(int64(uint64(s) >> (uint(b) % 64)))
	d = P + base.B2i32(uint32(O) < uint32(N))
	e = d + base.I32_wrap_i64(int64(uint64(u)>>(uint(b)%64)))
	Q = e + base.I32_wrap_i64(int64(uint64(v)>>(uint(b)%64)))
	x = w + base.I64_extend_i32_u(Q)
	y = x&c + w
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	z = ad * ae
	A = y&c + z
	B = A&c + z
	*(*uint32)(unsafe.Add(a, uint32(l0)+12)) = uint32(B)
	R = base.B2i32(uint32(d) < uint32(P)) + base.B2i32(uint32(e) < uint32(d)) + base.B2i32(uint32(Q) < uint32(e))
	f = R + base.I32_wrap_i64(int64(uint64(x)>>(uint(b)%64)))
	g = f + base.I32_wrap_i64(int64(uint64(y)>>(uint(b)%64)))
	h = g + base.I32_wrap_i64(int64(uint64(A)>>(uint(b)%64)))
	S = h + base.I32_wrap_i64(int64(uint64(B)>>(uint(b)%64)))
	C = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	D = base.I64_extend_i32_u(S) + C*C
	af = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	ag = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	E = af * ag
	F = D&c + E
	G = F&c + E
	*(*uint32)(unsafe.Add(a, uint32(l0)+16)) = uint32(G)
	ah = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	ai = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	H = ah * ai
	T = base.B2i32(uint32(f) < uint32(R)) + base.B2i32(uint32(g) < uint32(f)) + base.B2i32(uint32(h) < uint32(g)) + base.B2i32(uint32(S) < uint32(h))
	i = T + base.I32_wrap_i64(int64(uint64(D)>>(uint(b)%64)))
	j = i + base.I32_wrap_i64(int64(uint64(F)>>(uint(b)%64)))
	U = j + base.I32_wrap_i64(int64(uint64(G)>>(uint(b)%64)))
	I = H + base.I64_extend_i32_u(U)
	J = I&c + H
	*(*uint32)(unsafe.Add(a, uint32(l0)+20)) = uint32(J)
	K = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	V = base.B2i32(uint32(i) < uint32(T)) + base.B2i32(uint32(j) < uint32(i)) + base.B2i32(uint32(U) < uint32(j))
	k = V + base.I32_wrap_i64(int64(uint64(I)>>(uint(b)%64)))
	W = k + base.I32_wrap_i64(int64(uint64(J)>>(uint(b)%64)))
	L = K*K + base.I64_extend_i32_u(W)
	*(*uint32)(unsafe.Add(a, uint32(l0)+24)) = uint32(L)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = base.I32_wrap_i64(int64(uint64(L)>>(uint(b)%64))) + (base.B2i32(uint32(k) < uint32(V)) + base.B2i32(uint32(W) < uint32(k)))
	return
}
func Fn14818(m *base.Module, l0 int32, l1 int32) int32 {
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
	ab = Fn27948(m, 8494271, D)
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
	ai = Fn27948(m, 8762804, H)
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
	ax = Fn27948(m, 8933146, W)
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
	Fn15841(m, az, 8987316, 560)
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
	z = Fn15838(m, i, 8987316, 567)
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
	ac = Fn14752(m, o, b+8)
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
	Fn14959(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn14960(m, 8987316, 1539, 8530687)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 16, 104, p, p)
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
	t = 8476236
C:
	an = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	u = Fn15801(m, an)
	a = m.M
	ao = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	L = Fn15801(m, ao)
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
	S = 23370064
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
	al = Fn15932(m, g, e+12)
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
	v = 8774881
G:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	w = Fn15801(m, aq)
	a = m.M
	ar = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	P = Fn15801(m, ar)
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
	S = 23370072
	goto F
B:
	Fn14959(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn14960(m, 8987316, 1548, 8530687)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 16, 104, x, x)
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
	Fn14959(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn14960(m, 8987316, 1559, 8530687)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	A = 0
	Fn14961(m, 16, 175, A, A)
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
func Fn14997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, w, c, k, e, x, y, z, A, B, l, C, D, E, F int32
	var G, n, H, I, J, K, o, L, N, O, P, f, g, p, h, Q int32
	var q, r, R, S, i, T, U, V, s, W, X, Y, Z, aa, ab, ac int32
	var t, ad, ae, af, ag, u, ah, ai, aj, v, ak, al, am, d int32
	j = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l0 == j {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = w
e:
	if b == 0 {
		goto f
	}
	switch l1 - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2, 3, 4, 5, 6, 7, 8:
		goto i
	case 9:
		goto j
	case 10:
		goto c
	case 11:
		goto k
	case 12:
		goto l
	default:
	}
	switch l1 - 101 {
	case 0:
		goto m
	default:
	case 12:
		goto n
	case 28:
		goto o
	}
i:
	al = Fn14237(m, c, l1, l2, l3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	d = al
b:
	return d
d:
	c = 0
	goto e
f:
	return base.B2i32(l1 == 2)
k:
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v = Fn15077(m, ai, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if v == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = 1
	return v
o:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ag
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u
	return u
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aa & -16
	ab = Fn14237(m, c, 101, l2, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ad = *(*int32)(unsafe.Add(a, uint32(t)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	af = *(*int32)(unsafe.Add(a, uint32(t)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ae | af&15
	return ab
n:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	return Z
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	f = O
	g = P
q:
	if f != g {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if R == 0 {
		goto s
	}
	U = Fn14237(m, c, 11, l2, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	W = *(*int32)(unsafe.Add(a, uint32(s)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Y = *(*int32)(unsafe.Add(a, uint32(s)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = X | Y&15
	return U
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = J - K
	if 0 < o {
		d = o
		goto b
	}
	L = Fn14237(m, c, 10, l2, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return L
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = F - G
	if 0 < n {
		d = n
		goto b
	}
	H = Fn14237(m, c, 13, l2, l3)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return H
h:
	l = 1
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C <= 0 {
		d = l
		goto b
	}
	if c == 0 {
		d = l
		goto b
	}
	D = Fn14237(m, c, 2, l2, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return D
g:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = 0
	x = *(*int32)(unsafe.Add(a, uint32(k)+4))
	y = Fn15060(m, k, e, e, e, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		d = j
		goto b
	}
	A = Fn14237(m, c, 1, l2, l3)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		return A
	}
a:
	return 0
r:
	p = 0
	h = Fn14995(m, l0, p, p)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if h < 0 {
		d = h
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g-f != q-r {
		f = r
		g = q
		goto q
	}
	d = h
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = Fn15067(m, S, b+32, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if 0 < i {
		goto c
	}
	d = i
	goto b
p:
	return 0
}
func Fn15347(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, y, d, z, A, e, B, C, f, D, E, g, F, G, j, H int64
	var I, h, J, K, i, L, N, b, c, k, l, n, o, p, q, r int64
	var s, t, u, v, w int64
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	d = x + y
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e = z + A
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	B = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	C = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	f = B + C
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f
	D = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	E = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	g = D + E
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = g
	F = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	G = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	j = F + G
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = j
	H = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	I = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	h = H + I
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = h
	J = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	K = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	i = J + K
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = i
	L = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	N = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	b = 72057594037927935
	c = 56
	k = f&b + int64(uint64(e)>>(uint(c)%64))
	l = g&b + int64(uint64(f)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = int64(uint64(k)>>(uint(c)%64)) + l&b
	n = e&b + int64(uint64(d)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = k&b + int64(uint64(n)>>(uint(c)%64))
	o = i&b + int64(uint64(h)>>(uint(c)%64))
	p = L + N
	q = int64(uint64(i)>>(uint(c)%64)) + p&b
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = int64(uint64(o)>>(uint(c)%64)) + q&b
	r = int64(uint64(p) >> (uint(c) % 64))
	s = d&b + r
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n&b + int64(uint64(s)>>(uint(c)%64))
	t = int64(uint64(q) >> (uint(c) % 64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t + s&b
	u = r + j
	v = h&b + int64(uint64(u)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = o&b + int64(uint64(v)>>(uint(c)%64))
	w = u&b + int64(uint64(g)>>(uint(c)%64)) + t
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = v&b + int64(uint64(w)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = w&b + int64(uint64(l)>>(uint(c)%64))
	return
}
func Fn15737(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, Q, R, q, r, S, T, U, V, e, W, s, X, Y, Z, t int32
	var aa, u, v, b, h, i, j, ab, w, ac, ad, ae, af, ag, ah, ai int32
	var aj, x, f, ak, g, al, am, y, k, an, ao, l, n, z, A, B int32
	var C, o, ap, aq, ar, D, as, E, at, F, au, G, H, I, J, K int32
	var L, N, p, O, c, P, av int32
	d = 0
	Q = m.G0
	m.G0 = Q - 32
	R = m.G0
	if R < d {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r != 0 {
		goto f
	}
	U = m.T0[q].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = U
g:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = base.I32_rem_u_s(e, W)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(s) < uint32(X) {
		goto h
	}
	t = s
i:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = aa + t<<2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == 0 {
		c = d
		goto b
	}
	h = v
	j = u
	b = h
	i = j
j:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ab != e {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w != 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, ag, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto d
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if x != 0 {
		h = x
		j = b + 4
		b = h
		i = j
		goto j
	}
	c = d
b:
	P = c
l:
	av = m.G0
	m.G0 = av + 32
	return P
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	S = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l1, q)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		e = S
		goto g
	}
a:
	return 0
h:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = base.I32_rem_u_s(e, Y)
	t = Z
	goto i
m:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	if f == 0 {
		c = d
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn15841(m, f, 8982660, 162)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	y = am - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = y
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(k) < 17 {
		c = g
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ao = base.I32_div_u_s(y<<8, k)
	if uint32(an) < uint32(ao) {
		c = g
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	z = 2
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	B = l + n<<(uint(z)%32) + A<<(uint(z)%32) - 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	if n != 0 {
		goto n
	}
	o = Fn15746(m, l, A, 4, 8982660, 293)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if o == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	D = o
p:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = int32(uint32(as) >> (uint(E) % 32))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	F = int32(uint32(at) >> (uint(E) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = F
	au = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	G = F
	H = D
	I = au
q:
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = I - J
	K = G - J
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = K
	L = H + K<<2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		goto r
	}
	p = N
s:
	O = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if O != 0 {
		p = O
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = C
	c = g
	goto b
d:
	goto m
k:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, ac, l1, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto c
	}
	goto d
n:
	G = n
	H = l
	I = k
	goto q
o:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aq + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = ar
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(L))) = C
	P = g
	goto l
}
func Fn15918(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = Fn15913(m, l0, l1, 8)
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
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8977195, 863, 9180486)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 15, 786690, e, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return 0
	}
a:
	return 0
f:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8977195, 868, 9180486)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 15, 786690, f, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
j:
	Fn14959(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn14960(m, 8977195, 934, 9180486)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 15, 129, n, n)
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
	Fn14959(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14960(m, 8977195, 930, 9180486)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 15, 130, l, l)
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
	F = Fn15913(m, l0, l1, 8)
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
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8977195, 904, 9180486)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 15, 125, j, j)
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
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8977195, 896, 9180486)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 15, 125, i, i)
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
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8977195, 927, 9180486)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 15, 123, k, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
}
func Fn16413(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, aR, aS, h, i, aT, o, ab, ac, p, j, aU, g, ad, aV, ae int32
	var aW, b, aX, aY, aZ, af, k, l, ag, ah, ai, a0, aj, a1, ak, a2 int32
	var x, a3, a4, a5, a6, a7, a8, a9, al, ba, am, y, bb, q, an, r int32
	var z, A, ao, ap, bc, bd, B, C, D, aq, be, bf, E, bg, bh, ar int32
	var as, at, au, bi, av, bj, aw, F, bk, s, ax, t, G, H, ay, az int32
	var bl, bm, I, J, K, aA, bn, bo, L, bp, bq, aB, aC, u, c, br int32
	var N, bs, bt, bu, bv, bw, aD, bx, by, aE, d, e, f, bz, bA, aF int32
	var bB, O, aG, aH, bC, aI, P, bD, v, aJ, w, Q, R, aK, aL, bE int32
	var bF, S, T, U, aM, bG, bH, V, bI, bJ, aN, aO, bK, bL, bM, n int32
	var bN, bO, bP, bQ, bR, bS, bT, aP, W int32
	var X, bU, aQ, Y, Z, bV, bW int64
	aa = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if base.B2i32(aS == 1) == 0 {
		W = aa
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	X = 0
	i = 0
	if h == i {
		g = i
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aT == 0 {
		g = i
		goto c
	}
	bU = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if uint64(bU) < uint64(X) {
		g = i
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if o == 0 {
		j = o
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if ab < 2 {
		j = o
		goto d
	}
	aQ = base.I64_extend_i32_u(ab)
	ac = o
	Y = aQ
	Z = aQ<<2 - 4
q:
	p = *(*int32)(unsafe.Add(a, uint32(ac+base.I32_wrap_i64(int64(uint64(X)>>(uint(Z)%64)))&15<<2)))
	if p == 0 {
		j = p
		goto d
	}
	if 2 < uint64(Y) {
		ac = p
		Y = Y - 1
		Z = Z - 4
		goto q
	}
	j = p
d:
	if j == 0 {
		g = i
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(X)&15<<2)))
	g = aU
c:
	if g != 0 {
		W = g
		goto f
	}
	ad = 0
	if l1 != 0 {
		b = l1
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = Fn14312(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if ae != 0 {
		b = ae
		goto g
	}
	n = 0
r:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if base.B2i32(bO == 1) == 0 {
		goto s
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bR = Fn16030(m, bQ, 0, n)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == 0 {
		goto t
	}
	aP = n
u:
	W = aP
f:
	return W
g:
	Fn14317(m, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = Fn14319(m, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if af == 0 {
		goto w
	}
	u = af
x:
	c = Fn14340(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if c != 0 {
		goto y
	}
	aE = 138
z:
	d = u
	e = aE
	f = 524291
b:
	Fn14959(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn14960(m, 8975300, e, 8763221)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aF = 0
	Fn14961(m, 4, f, aF, aF)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	O = d
	aG = aa
A:
	if b != 0 {
		goto B
	}
h:
	if b != l1 {
		goto C
	}
D:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bL != O {
		goto E
	}
F:
	n = aG
	goto r
a:
	return 0
v:
	d = ad
	e = 120
	f = 524291
	goto b
w:
	k = 140
	l = 127
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ag == 0 {
		d = ad
		e = l
		f = k
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ah == 0 {
		goto G
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ai == 0 {
		goto H
	}
	Fn14317(m, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aj = Fn14319(m, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ak = Fn14319(m, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	x = Fn14319(m, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if x == 0 {
		goto e
	}
	a4 = Fn14383(m, ak, ah, 23344248)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		goto e
	}
	a6 = Fn14383(m, x, ai, 23344248)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		goto e
	}
	a8 = Fn14413(m, aj, ak, x, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		goto I
	}
e:
	if b != 0 {
		goto J
	}
i:
	d = 0
	e = l
	f = k
	goto b
G:
	d = 0
	e = l
	f = k
	goto b
H:
	d = 0
	e = l
	f = k
	goto b
I:
	at = 0
	au = Fn14396(m, at, ag, aj, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if b != 0 {
		goto K
	}
j:
	if au == 0 {
		d = at
		e = l
		f = k
		goto b
	}
	u = au
	goto x
J:
	al = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if al != 0 {
		goto L
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+24))
	am = ba - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = *(*int32)(unsafe.Add(a, uint32(bb+am<<2)))
	if uint32(y) <= uint32(q) {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = y - q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an - r
	z = 1
	A = (an - z) & 15
	if r&z == 0 {
		B = r
		C = A
		goto l
	}
	ao = 1
	ap = r - ao
	if A != 0 {
		B = ap
		C = A - ao
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd
	B = ap
	C = 15
l:
	if y == q+z {
		goto k
	}
	D = C
	aq = B
M:
	if D == 0 {
		goto N
	}
	E = D - 1
O:
	if E != 0 {
		goto P
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	ar = 15
Q:
	as = aq - 2
	if as != 0 {
		D = ar
		aq = as
		goto M
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	goto i
L:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al - 1
	goto i
N:
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	E = 15
	goto O
P:
	ar = E - 1
	goto Q
K:
	av = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if av != 0 {
		goto R
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aw = bj - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aw
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = *(*int32)(unsafe.Add(a, uint32(bk+aw<<2)))
	if uint32(F) <= uint32(s) {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = F - s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax - t
	G = 1
	H = (ax - G) & 15
	if t&G == 0 {
		I = t
		J = H
		goto n
	}
	ay = 1
	az = t - ay
	if H != 0 {
		I = az
		J = H - ay
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bm
	I = az
	J = 15
n:
	if F == s+G {
		goto m
	}
	K = J
	aA = I
S:
	if K == 0 {
		goto T
	}
	L = K - 1
U:
	if L != 0 {
		goto V
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bq
	aB = 15
W:
	aC = aA - 2
	if aC != 0 {
		K = aB
		aA = aC
		goto S
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	goto j
R:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av - 1
	goto j
T:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bo
	L = 15
	goto U
V:
	aB = L - 1
	goto W
y:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bV = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bW
	bs = *(*int32)(unsafe.Add(a, uint32(N)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bs&-4 | (bt&1 | 4) | 2
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aD = Fn16367(m, 0, u, c, b, bv, bw)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn14339(m, c)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if aD == 0 {
		aE = 149
		goto z
	}
	O = u
	aG = aD
	goto A
B:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aH != 0 {
		goto X
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aI = bC - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aI
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v = *(*int32)(unsafe.Add(a, uint32(bD+aI<<2)))
	if uint32(P) <= uint32(v) {
		goto o
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = P - v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ - w
	Q = 1
	R = (aJ - Q) & 15
	if w&Q == 0 {
		S = w
		T = R
		goto p
	}
	aK = 1
	aL = w - aK
	if R != 0 {
		S = aL
		T = R - aK
		goto p
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	S = aL
	T = 15
p:
	if P == v+Q {
		goto o
	}
	U = T
	aM = S
Y:
	if U == 0 {
		goto Z
	}
	V = U - 1
aa:
	if V != 0 {
		goto ab
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ
	aN = 15
ac:
	aO = aM - 2
	if aO != 0 {
		U = aN
		aM = aO
		goto Y
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	goto h
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH - 1
	goto h
Z:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH
	V = 15
	goto aa
ab:
	aN = V - 1
	goto ac
C:
	Fn14316(m, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto D
E:
	Fn14339(m, O)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto F
s:
	Fn16366(m, n)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	return 0
t:
	Fn16366(m, n)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aP = 0
	goto u
}
func Fn17035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, d, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var g, ae, af, ag, e, h, ah, ai, aj, f int32
	var c int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch l0 - 1 {
	case 0:
		goto c
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 14:
		goto g
	case 15:
		goto h
	case 16:
		goto i
	}
b:
	f = 1
d:
	return f
i:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aj
	goto b
h:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ai
	goto b
g:
	if b == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+220))
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn15841(m, af, 8987835, 144)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e
	if g == e {
		goto b
	}
	h = Fn15852(m, g, 8987835, 147)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = h
	if h != 0 {
		goto b
	}
	f = e
	goto d
e:
	Fn15812(m, 3, b, b+116)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn17036(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn14084(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn16572(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn16586(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn16897(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn16557(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn16696(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn16460(m, W, 10504)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn16626(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn14084(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn15841(m, ac, 8987835, 98)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = c
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = c
	E = Fn15809(m, 3, b, b+116)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto b
	}
	f = d
	goto d
f:
	Fn15812(m, 3, b, b+116)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn17036(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn14084(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn16572(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn16586(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn16897(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn16557(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn16696(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn16460(m, y, 10504)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn16626(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn14084(m, C)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto c
	}
a:
	return 0
}
func Fn17670(m *base.Module, l0 int32) {
	a := m.M
	var N, b, f, c, g, t, h, i, O, d, u, v, w, x, j, k int32
	var y, e, z, l, A, n, B, o, C, D, E, p, q, F, r, G int32
	var H, s, I, J int32
	var K, L int64
	N = m.G0
	b = N - 16
	f = 256
	c = 1
	for {
		g = int32(uint32(f) >> 1)
		if g != 0 {
			t = 2
			h = 0
			i = l0
			for {
				O = *(*int32)(unsafe.Add(a, uint32(f&510<<(uint(t)%32)+23641312+(h^-1)<<2)))
				d = i
				u = c
				for {
					v = d + c<<(uint(t)%32)
					w = *(*int32)(unsafe.Add(a, uint32(v)))
					x = *(*int32)(unsafe.Add(a, uint32(d)))
					j = w + x
					k = 8380417
					y = j - k
					e = -1
					z = 31
					l = y & (j ^ e) >> (uint(z) % 32)
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
					A = l ^ e
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
					*(*int32)(unsafe.Add(a, uint32(d))) = A&y | j&l
					K = base.I64_extend_i32_u(x-w+k) * base.I64_extend_i32_u(8380417-O)
					n = base.I32_wrap_i64(int64(uint64(K*4236238847&4294967295*8380417+K) >> 32))
					B = n - k
					o = B & (n ^ e) >> (uint(z) % 32)
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
					C = o ^ e
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
					*(*int32)(unsafe.Add(a, uint32(v))) = C&B | n&o
					D = u - 1
					if D != 0 {
						d = d + 4
						u = D
						continue
					}
					break
					break
				}
				E = h + 1
				if E != g {
					h = E
					i = i + c<<3
					continue
				}
				break
				break
			}
			p = c << 1
		} else {
			p = c << 1
		}
		if p < 256 {
			f = g
			c = p
			continue
		}
		break
		break
	}
	q = 0
	for {
		F = l0 + q
		L = int64(*(*uint32)(unsafe.Add(a, uint32(F))))
		r = base.I32_wrap_i64(int64(uint64(L*8395782&4294967294*8380417+L*41978) >> 32))
		G = r - 8380417
		H = -1
		s = G & (r ^ H) >> 31
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
		I = s ^ H
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
		*(*int32)(unsafe.Add(a, uint32(F))) = G&I | r&s
		J = q + 4
		if J != 1024 {
			q = J
			continue
		}
		break
		break
	}
	return
}
func Fn18546(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, v, O, w, x, y, P, Q, R, z, S, A, B, T, U int32
	var i, V, d, W, X, e, j, Y, k, Z, C, D, aa, E, ab, ac int32
	var f, l, ad, n, ae, F, G, af, H, ag, ah, g, o, ai, p, aj int32
	var I, J, ak, K, al, am, q, an, ao, ap, L, aq, ar, r, as, at int32
	var au, s, av, h, aw, ax, ay, az, t, aA, aB, aC, aD, aE, aF, u int32
	var aG, aH, aI, aJ, aK, aL, b int32
	N = m.G0
	c = N - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = O
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto d
	}
	y = l0 + 8
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = Fn17074(m, y, x, P, w)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = 1
	B = int32(uint32(S)>>(uint(A)%32)) & A
j:
	if B == 0 {
		goto d
	}
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8984167, 307, 8529390)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 183, i, i)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	b = i
b:
	m.G0 = c + 16
	return b
f:
	w = 0
	goto g
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != 0 {
		goto k
	}
l:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aw != 0 {
		goto m
	}
n:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aD != 0 {
		goto o
	}
e:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	aK = Fn15939(m, aJ, l1+32, l0+56, l0+60)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		b = base.B2i32(aK != 0)
		goto b
	}
a:
	return 0
h:
	b = 0
	goto b
i:
	B = 0
	goto j
k:
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if W == 4 {
		goto p
	}
	ao = Fn15907(m, d, c+12)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto q
	}
	Fn14959(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn14960(m, 8984167, 333, 8529390)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	s = 0
	Fn14961(m, 57, 125, s, s)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	b = s
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	goto l
p:
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = X
	j = 9119567
r:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	k = Fn15801(m, Y)
	a = m.M
	Z = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	C = Fn15801(m, Z)
	a = m.M
	if k != C {
		E = C
		goto s
	}
	D = 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aa != 0 {
		e = e + D
		j = j + D
		goto r
	}
	E = k
s:
	if k-E == 0 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	f = ac
	l = 9008762
u:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	n = Fn15801(m, ad)
	a = m.M
	ae = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	F = Fn15801(m, ae)
	a = m.M
	if n != F {
		H = F
		goto v
	}
	G = 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if af != 0 {
		f = f + G
		l = l + G
		goto u
	}
	H = n
v:
	if n-H == 0 {
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	g = ah
	o = 9008864
x:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	p = Fn15801(m, ai)
	a = m.M
	aj = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	I = Fn15801(m, aj)
	a = m.M
	if p != I {
		K = I
		goto y
	}
	J = 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ak != 0 {
		g = g + J
		o = o + J
		goto x
	}
	K = p
y:
	if p-K == 0 {
		goto z
	}
	Fn14959(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn14960(m, 8984167, 321, 8529390)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 57, 125, q, q)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	b = q
	goto b
t:
	h = 0
	goto c
w:
	h = 1
	goto c
z:
	h = 2
	goto c
q:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(L) < 3 {
		h = L
		goto c
	}
	Fn14959(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn14960(m, 8984167, 328, 8529390)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 57, 125, r, r)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	b = r
	goto b
m:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15843(m, ax, ay, 8984167, 339)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = Fn15926(m, aA, l0+24, t, l0+28)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		b = t
		goto b
	}
	goto n
o:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15841(m, aE, 8984167, 347)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aH = Fn15926(m, aG, l0+16, u, l0+20)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		b = u
		goto b
	}
	goto e
	goto e
}
func Fn18799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, X, b, Y, Z, aa, ab, h, ac, ad, ae, af, e, ag, f, ah int32
	var ai, aj, ak, al, am, c, an, D, ao, ap, q, aq, ar, as, i, at int32
	var E, F, au, av, aw, ax, d, r, G, ay, j, s, H, az, aA, aB int32
	var aC, t, aD, aE, aF, aG, k, I, u, g, l, v, aH, w, aI, J int32
	var K, aJ, L, n, x, aK, y, aL, N, O, aM, P, o, z, aN, A int32
	var aO, Q, R, aP, S, B, T, U, aQ, aR, aS, aT, V, W, C, aU int32
	p = 0
	if l0 == p {
		C = p
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn14783(m, X, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if b == 0 {
		C = p
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if Z == 0 {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto n
	}
o:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto h
	}
	if f == 0 {
		goto p
	}
	ah = Fn15864(m, f, 8913406)
	a = m.M
	if ah == 0 {
		goto q
	}
	aj = Fn15864(m, f, 8913890)
	a = m.M
	if aj == 0 {
		goto r
	}
	al = Fn15864(m, f, 8889939)
	a = m.M
	if al != 0 {
		goto s
	}
	am = *(*int32)(unsafe.Add(a, _consts[155]))
	c = am
c:
	if c < 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(an)+28)) = c
h:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if D == 0 {
		goto t
	}
	ar = Fn14773(m, b, D)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	i = base.B2i32(0 < ar)
u:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if at&3 == 0 {
		d = i
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if E == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if F == 0 {
		goto i
	}
	if i == 0 {
		goto v
	}
	au = Fn14762(m, b, E, F)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = base.B2i32(au != 0)
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if r != -1 {
		goto w
	}
	u = d
x:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != 0 {
		goto y
	}
	W = u
z:
	if W == 0 {
		goto b
	}
	C = b
g:
	return C
b:
	Fn14757(m, b)
	a = m.M
	aU = m.ExcPending
	if aU == 0 {
		return 0
	}
a:
	return 0
m:
	aa = Fn18800(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto h
	}
	goto b
n:
	if h == 0 {
		goto A
	}
	ac = Fn15864(m, h, 8476236)
	a = m.M
	if ac == 0 {
		goto B
	}
	ae = Fn15864(m, h, 8774881)
	a = m.M
	if ae != 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, _consts[156]))
	e = af
e:
	if e < 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = e
	goto o
A:
	e = 1
	goto e
B:
	ad = *(*int32)(unsafe.Add(a, _consts[157]))
	e = ad
	goto e
C:
	e = -1
	goto e
p:
	c = 4
	goto c
q:
	ai = *(*int32)(unsafe.Add(a, _consts[158]))
	c = ai
	goto c
r:
	ak = *(*int32)(unsafe.Add(a, _consts[159]))
	c = ak
	goto c
s:
	c = -1
	goto c
t:
	Fn14959(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn14960(m, 8975940, 1255, 8624111)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 57, 177, q, q)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	i = q
	goto u
i:
	if i == 0 {
		goto D
	}
	aw = Fn14760(m, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = base.B2i32(aw != 0)
	goto d
v:
	d = 0
	goto d
D:
	d = 0
	goto d
w:
	if d == 0 {
		goto b
	}
	G = 0
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 < uint32(r) {
		k = G
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if j == 0 {
		k = G
		goto f
	}
	s = 1
	H = 0
	az = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if az != s {
		t = H
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB != 1 {
		t = H
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	t = base.B2i32(aC == 0)
j:
	if t != 0 {
		k = s
		goto f
	}
	if r == 1 {
		goto E
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF & -4097
	aG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG + 1
	k = s
f:
	I = k
F:
	u = base.B2i32(I != 0)
	goto x
E:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD | 4096
	aE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE + 1
	I = 1
	goto F
y:
	if u == 0 {
		goto b
	}
	if g == 0 {
		goto G
	}
	l = g
	v = 8472682
H:
	aH = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	w = Fn15801(m, aH)
	a = m.M
	aI = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	J = Fn15801(m, aI)
	a = m.M
	if w != J {
		L = J
		goto I
	}
	K = 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aJ != 0 {
		l = l + K
		v = v + K
		goto H
	}
	L = w
I:
	if w-L == 0 {
		B = 23370080
		goto k
	}
	n = g
	x = 8922278
J:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	y = Fn15801(m, aK)
	a = m.M
	aL = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	N = Fn15801(m, aL)
	a = m.M
	if y != N {
		P = N
		goto K
	}
	O = 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aM != 0 {
		n = n + O
		x = x + O
		goto J
	}
	P = y
K:
	if y-P == 0 {
		B = 23370088
		goto k
	}
	o = g
	z = 8441058
L:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	A = Fn15801(m, aN)
	a = m.M
	aO = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	Q = Fn15801(m, aO)
	a = m.M
	if A != Q {
		S = Q
		goto M
	}
	R = 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aP != 0 {
		o = o + R
		z = z + R
		goto L
	}
	S = A
M:
	if A-S != 0 {
		goto N
	}
	B = 23370096
k:
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if T != -1 {
		U = T
		goto l
	}
N:
	V = 0
O:
	W = base.B2i32(V != 0)
	goto z
l:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ & -24577
	aR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR + 1
	aS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS | U
	aT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aT + 1
	V = 1
	goto O
G:
	U = 0
	goto l
}
func Fn19835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, L, b, l, n, o, p, x, N, O, P, q, y, z, e, Q int32
	var R, f, d, g, S, T, c, A, B, C, h, i, D, U, j, V int32
	var W, E, X, Y, Z, F, aa, ab, ac, G, ad, ae, af, r, s, t int32
	var k, H, ag, ah, ai, u, I, v, w, aj int32
	var ak, al, J int64
	K = m.G0
	m.G0 = K - 32
	L = m.G0
	if L < 0 {
		goto e
	}
	b = l0 + 208
	ak = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if ak != 0 {
		w = -2
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+48))
	J = al + base.I64_extend_i32_u(l2)
	if 2305843009213693952 < uint64(J) {
		w = -1
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	l = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if l == 0 {
		goto f
	}
	if l2 == 0 {
		v = l
		goto b
	}
	n = l1
	o = l2
	p = l
g:
	x = p + (b - -64)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	P = N ^ O
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(P)
	q = 1
	y = o - q
	z = n + q
	e = (p + q) & 15
	if e == 0 {
		goto h
	}
	if o != 1 {
		n = z
		o = y
		p = e
		goto g
	}
h:
	if e != 0 {
		v = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+360))
	m.T0[Q].(func(*base.Module, int32, int32))(m, b - -64, l0+304)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	f = y
	d = z
i:
	g = f & -16
	if g != 0 {
		goto j
	}
	c = f
	A = d
k:
	if c == 0 {
		goto d
	}
	B = c & 3
	C = 0
	if 4 <= uint32(c) {
		goto l
	}
	s = C
m:
	t = d + (s + g)
	k = s + b - -64
	H = B
n:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ai = ag ^ ah
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ai)
	u = 1
	I = H - u
	if I != 0 {
		t = t + u
		k = k + u
		H = I
		goto n
	}
d:
	v = c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = v
	w = 0
a:
	aj = m.G0
	m.G0 = aj + 32
	return base.B2i32(w == 0)
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = l2
	d = l1
	goto i
c:
	return 0
j:
	S = *(*int32)(unsafe.Add(a, uint32(b)+356))
	m.T0[S].(func(*base.Module, int32, int32, int32, int32))(m, b - -64, l0+304, d, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	c = f & 15
	A = d + g
	goto k
l:
	h = C
o:
	i = h + b
	D = i - -64
	U = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	j = h + A
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	W = U ^ V
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(W)
	E = i + 65
	X = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	Z = X ^ Y
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(Z)
	F = i + 66
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	ac = aa ^ ab
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ac)
	G = i + 67
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	af = ad ^ ae
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(af)
	r = h + 4
	if c&-4 != r {
		h = r
		goto o
	}
	if B == 0 {
		goto d
	}
	s = r
	goto m
}
func Fn20031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, z, j, k, A, B, e, C, D, E, l, n, F, G, d, H int32
	var I, J, K, o, p, q, L, N, b, O, P, Q, R, S, r, s int32
	var t, u, v, T, w, U, x, f, V, i, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, c int32
	var y, ah, ai, aj int64
	var ak, g float64
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+16)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h&63)+uint32(_consts[160]))))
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
	af = Fn20025(m, l0, l1-1)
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
	ad = Fn20026(m, l0, l1, ab, aj, -1, ac)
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
	v = Fn20025(m, l0, u)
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
	f = Fn19921(m, x, t, ai, w, -1)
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
	Fn19925(m, i, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = Fn19916(m, Y, f)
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
	n = Fn20025(m, l0, l)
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
	k = Fn20025(m, l0, j)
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
	Fn19920(m, e, y)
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
	Fn19922(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto l
g:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = l1 - 1
	q = Fn20025(m, l0, p)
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
	Fn19982(m, b)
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
func Fn20065(m *base.Module, l0 int32, l1 int32) {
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
	N = *(*int32)(unsafe.Add(a, _consts[161]))
	if N != 0 {
		goto w
	}
x:
	V = *(*int32)(unsafe.Add(a, _consts[162]))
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
	Fn19856(m, e, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto a
	}
g:
	return
w:
	O = *(*int32)(unsafe.Add(a, _consts[163]))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto g
	}
	R = 25702016
	S = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, _consts[164])) = S - P
	T = 25702052
	U = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = U - 1
	goto x
}
func Fn20218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, e, v, b, w, x, k, l, y, z, n, A, o, B, C, D int32
	var p, g, q, E, r, F, h, G, H, I, s, J, K, c, L, i int32
	var t, u, N, O, P, Q, d, R, f, S, T, U int32
	j = l2
	e = l3
	v = m.G0
	b = v - 48
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l4)))
	if w != 0 {
		goto a
	}
	switch l1 {
	case 0:
		goto d
	case 1:
		g = 0
		goto e
	default:
	}
	k = 2
	l = l1 - k
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	z = base.I32_div_u_s(y, int32(5))
	n = 1
	A = base.I32_rem_u_s(l, z+n)
	o = l - A
	B = *(*int32)(unsafe.Add(a, _consts[166]))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	D = base.I32_div_u_s(B, C)
	if o+n == D {
		goto f
	}
	p = k
g:
	g = p + o
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(q)+220))
	r = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, g, b+44, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if r != 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if H != 0 {
		goto i
	}
	s = (l1 + (g ^ -1)) * 5
	if s < 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = K + s
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if L == j {
		goto k
	}
l:
	u = Fn19956(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = u
	if u != 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(j)
	O = int32(uint32(e) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(O)
	P = int32(uint32(e) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(P)
	Q = int32(uint32(e) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(Q)
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if d == 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if R&32 != 0 {
		goto m
	}
	Fn19910(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
a:
	m.G0 = b + 48
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 74300
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8645452
	Fn19851(m, 11, 9005116, b+32)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(l4))) = 11
		goto a
	}
b:
	return
f:
	p = 3
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74313
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8645452
	Fn19851(m, 11, 9005116, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 11
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 74318
	*(*int32)(unsafe.Add(a, uint32(b))) = 8645452
	Fn19851(m, 11, 9005116, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 11
	goto c
k:
	i = *(*int32)(unsafe.Add(a, uint32(c)+1))
	t = 8
	if int32(uint32((i^base.I32_rotr(i, int32(16)))&-16711936)>>(uint(t)%32))^base.I32_rotr(i, t) == e {
		goto c
	}
	goto l
m:
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	S = *(*int32)(unsafe.Add(a, uint32(f)+144))
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = S
	T = *(*int32)(unsafe.Add(a, uint32(f)+128))
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = T - 1
	goto a
}
func Fn20309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, R, b, s, t, c, S, f, g, h, u, T, U, v, d int32
	var i, w, V, W, x, y, j, z, A, B, k, C, X, Y, D, E int32
	var F, G, H, I, J, e, Z, aa, l, n, o, K, ab, ac, L, N int32
	var p, O, P, Q int32
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if q < r {
		goto e
	}
f:
	Q = 0
g:
	return Q
e:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = q
h:
	s = base.B2i32(uint32(b) < 2)
	t = R + (b^s)<<4
	c = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if l2 == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	f = S
	g = l2
i:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if h == u {
		goto j
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[167]))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[167]))))
	if T != U {
		goto k
	}
l:
	v = 1
	f = f + v
	g = g + v
	goto i
b:
	P = b + 1
	if P != r {
		b = P
		goto h
	}
	goto f
a:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if x == 0 {
		goto m
	}
	y = x
	j = l1 + 1
	z = 0
n:
	A = (z + y&223) * -1640531535
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if B != 0 {
		y = B
		j = j + 1
		z = A
		goto n
	}
	k = A
o:
	C = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if C != 0 {
		goto p
	}
	E = c + 28
	F = c + 32
q:
	G = 25702500
	H = *(*int32)(unsafe.Add(a, uint32(E)))
	if H == 0 {
		p = G
		goto c
	}
	I = F
	J = H
r:
	e = *(*int32)(unsafe.Add(a, uint32(I)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if k != Z {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = aa
	n = l1
s:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if o == K {
		goto t
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[167]))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[167]))))
	if ab != ac {
		goto d
	}
u:
	L = 1
	l = l + L
	n = n + L
	goto s
k:
	if s != b {
		goto b
	}
	d = 0
v:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[168]))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d+l2))))
	if i == w {
		goto w
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[167]))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[167]))))
	if V != W {
		goto b
	}
x:
	d = d + 1
	goto v
j:
	if h != 0 {
		goto l
	}
	goto a
w:
	if i != 0 {
		goto x
	}
	goto a
m:
	k = 0
	goto o
p:
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Y = base.I32_rem_u_s(k, X)
	D = C + Y<<3
	E = D
	F = D + 4
	goto q
c:
	O = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if O != 0 {
		Q = O
		goto g
	}
	goto b
y:
	p = G
	goto c
d:
	N = J - 1
	if N != 0 {
		I = e
		J = N
		goto r
	}
	goto y
t:
	if o != 0 {
		goto u
	}
	p = e
	goto c
}
func Fn20475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, e, i, s, t, u, v, j, w, x, y, c, z, A, B, C int32
	var D, f, E, F, G, g, H, I, J, K, h, b, k, l, L, N int32
	var n, O, P, Q, R, S, T, U, V, W int32
	var o, p, q, r int64
	_ = F
	d = l2
	e = l4
	if base.B2i32(d == 86)&base.B2i32(e == 89) != 0 {
		goto d
	}
	if d != 87 {
		goto g
	}
	switch e - 86 {
	case 0, 3:
		goto d
	default:
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, _consts[161]))
	if u != 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, _consts[169]))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = J
j:
	if h == 0 {
		goto b
	}
	b = h
e:
	k = 0
	base.MemoryFill(m, b, k, int32(100))
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(d)
	if l1 != 0 {
		goto k
	}
	l = 90
l:
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(l)
	if l6 == 0 {
		goto m
	}
	n = l6
n:
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(base.B2i32(l1 == k))
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(n)
	O = Fn20636(m, l0, l5)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	Q = Fn20636(m, l0, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	return b
b:
	if l5 != 0 {
		goto o
	}
p:
	if l3 != 0 {
		goto q
	}
f:
	return 0
d:
	Fn19917(m, l0, 8664661, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
h:
	s = Fn19876(m, i, 100)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		h = s
		goto j
	}
a:
	return 0
i:
	v = *(*int32)(unsafe.Add(a, _consts[170]))
	j = m.T0[v].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[171]))
	if uint32(x) <= 99 {
		goto r
	}
s:
	o = *(*int64)(unsafe.Add(a, _consts[172]))
	if o <= 0 {
		goto c
	}
	p = base.I64_extend_i32_s(j)
	q = int64(*(*uint32)(unsafe.Add(a, _consts[164])))
	if o-p <= q {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[173])) = 0
c:
	y = *(*int32)(unsafe.Add(a, _consts[169]))
	c = m.T0[y].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[163]))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[164]))
	f = B + D
	*(*int32)(unsafe.Add(a, _consts[164])) = f
	E = *(*int32)(unsafe.Add(a, _consts[174]))
	if uint32(E) < uint32(f) {
		goto u
	}
v:
	F = 25702052
	G = *(*int32)(unsafe.Add(a, _consts[165]))
	g = G + 1
	*(*int32)(unsafe.Add(a, _consts[165])) = g
	H = *(*int32)(unsafe.Add(a, _consts[175]))
	if uint32(g) <= uint32(H) {
		b = c
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[175])) = g
	b = c
	goto e
r:
	*(*int32)(unsafe.Add(a, _consts[171])) = 100
	goto s
t:
	*(*int32)(unsafe.Add(a, _consts[173])) = 1
	r = *(*int64)(unsafe.Add(a, _consts[176]))
	if r == 0 {
		goto c
	}
	if q < r-p {
		goto c
	}
	goto b
u:
	*(*int32)(unsafe.Add(a, _consts[174])) = f
	goto v
k:
	l = l1
	goto l
m:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+80))
	n = N << 30 >> 31 & 67
	goto n
o:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn19857(m, T, l5)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto p
q:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn19857(m, V, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn20612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, c, b, n, o, p, i, q, h, z, r, A, B, C, d, e int32
	var j, D, E, F, G, s, H, t, u, v, k, I, J, K, L, f int32
	var w, l, N, O, P, Q, g, x int32
	_, _ = J, O
	y = m.G0
	c = y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	b = 0
b:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2+b))))
	switch n - 105 {
	case 0:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto a
	case 10:
		goto f
	default:
	}
	if n != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if N <= l {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = l + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	g = Q + l*20
	x = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(g))) = 86
a:
	m.G0 = c + 16
	return
d:
	b = b + 1
	goto b
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t + 4
	u = l1 + b
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if I <= k {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = k + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	f = L + k*20
	w = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(f))) = 73
	goto d
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o + 4
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != 0 {
		goto i
	}
	i = 77
j:
	q = l1 + b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if z <= h {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = h + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	d = C + h*20
	e = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(e)
	j = h
l:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if E != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if j < 0 {
		goto m
	}
	s = j
n:
	Fn20051(m, l0, F+s*20, p, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	b = b + 1
	goto b
i:
	i = 118
	goto j
k:
	r = 0
	A = Fn20060(m, l0, i, r, q, r)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		j = A
		goto l
	}
c:
	return
m:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	s = G - 1
	goto n
h:
	J = Fn20060(m, l0, 73, v, u, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	b = b + 1
	goto b
g:
	O = Fn20060(m, l0, 86, l1, b, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn20628(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, u, k, b, l, n, o, p, q, r, s, f, g, v, c, d int32
	var w, x, t, h, j, y, z, A, B, C, D, i int32
	e = 0
	u = m.G0
	k = u - 16
	m.G0 = k
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != 0 {
		goto e
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if t&32768 != 0 {
		goto d
	}
	h = 0
	if t&4096 == h {
		i = h
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+35)))
	if y&16 == 0 {
		i = h
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+404))
	if z != 0 {
		i = h
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+200))
	if A != 0 {
		i = h
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+384))
	if B <= 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+408))
	if C == 0 {
		i = h
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	Fn19917(m, l0, 8918240, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto g
	}
	i = 1
c:
	m.G0 = k + 16
	return i
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if l == 0 {
		goto h
	}
	if l&223 != 83 {
		goto i
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if n == 0 {
		goto j
	}
	if n&223 != 81 {
		goto k
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if o == 0 {
		goto l
	}
	if o&223 != 76 {
		goto m
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if p == 0 {
		goto n
	}
	if p&223 != 73 {
		goto o
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if q == 0 {
		goto p
	}
	if q&223 != 84 {
		goto q
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if r == 0 {
		goto r
	}
	if r&223 != 69 {
		goto s
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if s == 0 {
		goto t
	}
	if s == 95 {
		goto d
	}
	f = s + 23762144
	g = 9004821
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	c = g
	d = v
a:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[167]))))
	if d == x {
		goto d
	}
	goto f
h:
	c = 9004815
	d = e
	goto a
i:
	f = l + 23762144
	g = 9004815
	goto b
j:
	c = 9004816
	d = e
	goto a
k:
	f = n + 23762144
	g = 9004816
	goto b
l:
	c = 9004817
	d = e
	goto a
m:
	f = o + 23762144
	g = 9004817
	goto b
n:
	c = 9004818
	d = e
	goto a
o:
	f = p + 23762144
	g = 9004818
	goto b
p:
	c = 9004819
	d = e
	goto a
q:
	f = q + 23762144
	g = 9004819
	goto b
r:
	c = 9004820
	d = e
	goto a
s:
	f = r + 23762144
	g = 9004820
	goto b
t:
	c = 9004821
	d = e
	goto a
g:
	return 0
}
func Fn20841(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, u, v, n, w, x, y, z, b, e, i, o, A, B, C, D int32
	var c, g, E, F, p, G, H, I, d, j, h, J, q, K, f, r int32
	var k, s, L, l, N, O, P, Q, R, S, T, U, V, W, X int32
	var Y int64
	_, _, _ = B, R, T
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	Y = int64(*(*uint16)(unsafe.Add(a, uint32(v)+16)))
	if int64(1)<<(uint(Y)%64)&-6148914691236517206 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = int32(*(*int16)(unsafe.Add(a, uint32(n)+16)))
	if 0 <= w {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b = z
i:
	if b == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	o = 514
	if i&o == o {
		goto j
	}
	if i&1 != 0 {
		c = e
		goto d
	}
k:
	B = Fn19870(m, e, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = D
d:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if g&2 == 0 {
		goto e
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if E != 1 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = F
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j - 1
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if h != 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = K + d
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if r <= f {
		goto m
	}
	k = r - f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	if k != 0 {
		goto n
	}
o:
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if L != 0 {
		goto c
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
c:
	X = m.G0
	m.G0 = X + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	x = Fn20016(m, l0, 36)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		b = x
		goto i
	}
a:
	return
j:
	if i&1 != 0 {
		c = e
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if A != 1 {
		goto k
	}
	c = e
	goto d
e:
	if g&16 != 0 {
		goto s
	}
	if g&1 != 0 {
		d = 0
		goto b
	}
	H = Fn19987(m, c, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = H
	goto b
s:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g&1024 == 0 {
		d = p
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	d = G + p
	goto b
l:
	if j < 2 {
		f = d
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	q = j<<2 - 8
	if q != 0 {
		goto t
	}
u:
	f = d + J
	goto f
t:
	base.MemoryCopy(m, h, h+4, q)
	goto u
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto p
n:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, s, f+s, k)
	goto o
q:
	N = *(*int32)(unsafe.Add(a, _consts[161]))
	if N != 0 {
		goto v
	}
w:
	V = *(*int32)(unsafe.Add(a, _consts[162]))
	m.T0[V].(func(*base.Module, int32))(m, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto r
v:
	O = *(*int32)(unsafe.Add(a, _consts[163]))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 25702016
	S = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, _consts[164])) = S - P
	T = 25702052
	U = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = U - 1
	goto w
}
func Fn20934(m *base.Module, l0 int32, l1 int32) {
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
	Fn19995(m, l0, 9006026, 2, 1, 0)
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
	t = Fn20016(m, l0, 0)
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
	Fn19995(m, l0, i, h, 1, -1)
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
	Fn20377(m, b, 9006167, 2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto j
k:
	g = 0
	Fn20402(m, b, g, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
l:
	Fn20407(m, b)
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
	E = *(*int32)(unsafe.Add(a, _consts[161]))
	if E != 0 {
		goto p
	}
q:
	N = *(*int32)(unsafe.Add(a, _consts[162]))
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
	F = *(*int32)(unsafe.Add(a, _consts[163]))
	G = m.T0[F].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 25702016
	J = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, _consts[164])) = J - G
	K = 25702052
	L = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = L - 1
	goto q
m:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if Q != 0 {
		goto r
	}
	j = 14030
s:
	Fn19995(m, l0, i, h, 1, j)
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
	Fn19995(m, l0, 23786239, 1, k, k)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn21025(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, aT, ai, aU, aV, b, aW, aj, aX, aY, ak, aZ, l, n, D, t int32
	var a0, E, F, a1, a2, al, am, i, G, u, an, a3, ao, ap, a4, a5 int32
	var a6, aq, v, ar, as, H, I, at, a7, J, au, K, f, a8, a9, ba int32
	var bb, bc, bd, be, bf, av, L, N, O, P, Q, R, aw, S, j, o int32
	var ax, h, bg, ay, az, bh, bi, aA, bj, T, aB, c, aC, bk, bl, bm int32
	var p, q, U, w, bn, V, W, bo, bp, aD, aE, k, X, x, aF, bq int32
	var aG, aH, br, bs, bt, aI, y, aJ, aK, Y, Z, aL, bu, aa, aM, ab int32
	var g, bv, bw, bx, by, bz, bA, bB, bC, aN, ac, z, A, B, ad, aO int32
	var aP, r, ae, af, bD, bE, aQ, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO int32
	var d, ag, aR, e, s, ah, aS int64
	_, _ = bJ, bL
	C = 0
	d = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	aU = Fn19861(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto e
	}
f:
	P = C
	Q = C
	R = 7
	aw = C
g:
	if 0 < ai {
		goto h
	}
	aP = P
	r = Q
	ae = R
i:
	if ae == 0 {
		goto j
	}
	aQ = ae
k:
	if r != 0 {
		goto l
	}
m:
	return aQ
n:
	if uint64(d) <= 127 {
		goto o
	}
	if uint64(d) <= 16383 {
		goto p
	}
	ak = 0
	if uint64(d) <= 72057594037927935 {
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(d)
	K = base.I32_wrap_i64(d)
	f = 128
	a8 = int32(uint32(K)>>8) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(a8)
	a9 = int32(uint32(K)>>15) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(a9)
	ba = int32(uint32(K)>>22) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(ba)
	bb = base.I32_wrap_i64(int64(uint64(d)>>29)) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(bb)
	bc = base.I32_wrap_i64(int64(uint64(d)>>36)) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(bc)
	bd = base.I32_wrap_i64(int64(uint64(d)>>43)) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(bd)
	be = base.I32_wrap_i64(int64(uint64(d)>>50)) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(be)
	bf = base.I32_wrap_i64(int64(uint64(d)>>57)) | f
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bf)
	av = 9
r:
	L = ak
	N = 64
	O = av
b:
	P = O
	Q = b
	R = L
	aw = N
	goto g
a:
	return 0
e:
	b = Fn19865(m, 0, 64)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if b != 0 {
		goto n
	}
	goto f
o:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(d)
	L = 0
	N = 64
	O = 1
	goto b
p:
	aj = base.I32_wrap_i64(d)
	aX = aj & 127
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aX)
	aY = int32(uint32(aj)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aY)
	L = 0
	N = 64
	O = 2
	goto b
q:
	aZ = m.G0
	l = aZ - 16
	ag = d
	n = 1
	D = l + 3
	t = ak
s:
	a0 = base.I32_wrap_i64(ag) | 128
	*(*uint8)(unsafe.Add(a, uint32(t+(l+6)))) = uint8(a0)
	E = 1
	F = t + E
	aR = int64(uint64(ag) >> 7)
	if aR != 0 {
		ag = aR
		n = n + E
		D = D + E
		t = F
		goto s
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	a2 = a1 & 127
	*(*uint8)(unsafe.Add(a, uint32(l)+6)) = uint8(a2)
	al = n & 3
	am = 0
	if 4 <= uint32(n) {
		goto t
	}
	ar = t
	as = am
u:
	H = b + as
	I = l + 6 + ar
	at = al
v:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(a7)
	J = 1
	au = at - J
	if au != 0 {
		H = H + J
		I = I - J
		at = au
		goto v
	}
w:
	av = F
	goto r
t:
	i = D
	G = am
x:
	u = b + G
	an = 3
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i+an))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(a3)
	ao = 1
	ap = 2
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(i+ap))))
	*(*uint8)(unsafe.Add(a, uint32(u+ao))) = uint8(a4)
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(i+ao))))
	*(*uint8)(unsafe.Add(a, uint32(u+ap))) = uint8(a5)
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(u+an))) = uint8(a6)
	aq = 4
	v = G + aq
	if n&-4 != v {
		i = i - aq
		G = v
		goto x
	}
	if al == 0 {
		goto w
	}
	ar = v ^ -1 + F
	as = v
	goto u
h:
	S = 0
	j = P
	o = Q
	ax = R
	h = aw
y:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = *(*int64)(unsafe.Add(a, uint32(bg+S<<3)))
	ay = j + 9
	if uint32(h) < uint32(ay) {
		goto z
	}
	T = o
	aB = h
A:
	c = j + T
	if uint64(e) <= 127 {
		goto B
	}
	if uint64(e) <= 16383 {
		goto C
	}
	if uint64(e) <= 72057594037927935 {
		goto D
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(e)
	ab = base.I32_wrap_i64(e)
	g = 128
	bv = int32(uint32(ab)>>8) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(bv)
	bw = int32(uint32(ab)>>15) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(bw)
	bx = int32(uint32(ab)>>22) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(bx)
	by = base.I32_wrap_i64(int64(uint64(e)>>29)) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(by)
	bz = base.I32_wrap_i64(int64(uint64(e)>>36)) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(bz)
	bA = base.I32_wrap_i64(int64(uint64(e)>>43)) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(bA)
	bB = base.I32_wrap_i64(int64(uint64(e)>>50)) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bB)
	bC = base.I32_wrap_i64(int64(uint64(e)>>57)) | g
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bC)
	aN = 9
E:
	ac = aN
c:
	z = j + ac
	A = T
	B = ax
	ad = aB
d:
	aO = S + 1
	if aO != ai {
		S = aO
		j = z
		o = A
		ax = B
		h = ad
		goto y
	}
	aP = z
	r = A
	ae = B
	goto i
z:
	if h != 0 {
		goto F
	}
	az = 64
G:
	s = base.I64_extend_i32_s(az)
H:
	if uint64(s) < uint64(base.I64_extend_i32_u(ay)) {
		s = s << 1
		goto H
	}
	bh = Fn19861(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto I
	}
	aA = Fn19865(m, o, s)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if aA == 0 {
		goto J
	}
	T = aA
	aB = base.I32_wrap_i64(s)
	goto A
F:
	az = h
	goto G
I:
	z = j
	A = o
	B = 7
	ad = h
	goto d
J:
	z = j
	A = o
	B = 7
	ad = h
	goto d
B:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e)
	ac = 1
	goto c
C:
	aC = base.I32_wrap_i64(e)
	bk = aC & 127
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bk)
	bl = int32(uint32(aC)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bl)
	ac = 2
	goto c
D:
	bm = m.G0
	p = bm - 16
	ah = e
	q = 1
	U = p + 3
	w = 0
K:
	bn = base.I32_wrap_i64(ah) | 128
	*(*uint8)(unsafe.Add(a, uint32(w+(p+6)))) = uint8(bn)
	V = 1
	W = w + V
	aS = int64(uint64(ah) >> 7)
	if aS != 0 {
		ah = aS
		q = q + V
		U = U + V
		w = W
		goto K
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	bp = bo & 127
	*(*uint8)(unsafe.Add(a, uint32(p)+6)) = uint8(bp)
	aD = q & 3
	aE = 0
	if 4 <= uint32(q) {
		goto L
	}
	aJ = w
	aK = aE
M:
	Y = c + aK
	Z = p + 6 + aJ
	aL = aD
N:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(bu)
	aa = 1
	aM = aL - aa
	if aM != 0 {
		Y = Y + aa
		Z = Z - aa
		aL = aM
		goto N
	}
O:
	aN = W
	goto E
L:
	k = U
	X = aE
P:
	x = c + X
	aF = 3
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(k+aF))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bq)
	aG = 1
	aH = 2
	br = int32(*(*uint8)(unsafe.Add(a, uint32(k+aH))))
	*(*uint8)(unsafe.Add(a, uint32(x+aG))) = uint8(br)
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(k+aG))))
	*(*uint8)(unsafe.Add(a, uint32(x+aH))) = uint8(bs)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(x+aF))) = uint8(bt)
	aI = 4
	y = X + aI
	if q&-4 != y {
		k = k - aI
		X = y
		goto P
	}
	if aD == 0 {
		goto O
	}
	aJ = y ^ -1 + W
	aK = y
	goto M
j:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn21055(m, af, 1, r, aP)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(af)+44))
	*(*int32)(unsafe.Add(a, uint32(af)+44)) = 0
	aQ = bE
	goto k
l:
	bF = *(*int32)(unsafe.Add(a, _consts[161]))
	if bF != 0 {
		goto Q
	}
R:
	bN = *(*int32)(unsafe.Add(a, _consts[162]))
	m.T0[bN].(func(*base.Module, int32))(m, r)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto m
Q:
	bG = *(*int32)(unsafe.Add(a, _consts[163]))
	bH = m.T0[bG].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = 25702016
	bK = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, _consts[164])) = bK - bH
	bL = 25702052
	bM = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = bM - 1
	goto R
}
func Fn21093(m *base.Module, l0 int32, l1 int64) int32 {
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
	n = Fn20075(m, h, l1)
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
	F = Fn20067(m, h)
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
	N = Fn20044(m, J, K, L, 8722794, l1, 0, d)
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
	T = Fn19861(m)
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
	b = Fn19863(m, base.I64_extend_i32_s(c)+36)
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
	A = Fn20069(m, W, z, c, y, 14042)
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
	Fn21031(m, u, 9280605, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = k
	f = t
	goto b
n:
	Y = *(*int32)(unsafe.Add(a, _consts[161]))
	if Y != 0 {
		goto o
	}
p:
	ag = *(*int32)(unsafe.Add(a, _consts[162]))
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
	Z = *(*int32)(unsafe.Add(a, _consts[163]))
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = 25702016
	ad = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, _consts[164])) = ad - aa
	ae = 25702052
	af = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = af - 1
	goto p
}
func Fn21136(m *base.Module, l0 int32, l1 int64, l2 int64) {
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
	O = Fn20025(m, i, 0)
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
	T = Fn20025(m, q, 1)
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
	Z = Fn19905(m, Y)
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
	r = Fn19915(m, b)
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
	ag = Fn19916(m, j, r)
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
	d = Fn19881(m, 9137888, e)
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
	B = *(*int32)(unsafe.Add(a, _consts[161]))
	if B != 0 {
		goto q
	}
r:
	J = *(*int32)(unsafe.Add(a, _consts[162]))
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
	o = Fn19904(m, z, d, -1, 133, n, c, n)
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
	C = *(*int32)(unsafe.Add(a, _consts[163]))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 25702016
	G = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, _consts[164])) = G - D
	H = 25702052
	I = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = I - 1
	goto r
i:
	Fn19920(m, f, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
j:
	Fn19920(m, g+40, l2)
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
	Fn19914(m, j, b)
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
func Fn21397(m *base.Module, l0 int32) {
	a := m.M
	var J, c, w, K, b, L, x, N, O, P, Q, R, k, y, d, S int32
	var T, U, z, V, W, X, Y, Z, l, A, B, aa, ab, ac, s, C int32
	var ad, ae, af, t, D, ag, ah, ai, aj int32
	var f, n, g, ak, al, am, u, o, E, an, h, e, ao, ap, aq, v int64
	var p, q, F, G, r, i, H, I, j int64
	J = m.G0
	c = J - 32
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(K)+144))
	if b == 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1032)))
	if L&8 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if x != 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, _consts[177]))
	if P <= 0 {
		goto b
	}
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	Fn21455(m, b, 8525273, c+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	f = 0
	k = w
m:
	y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	d = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn21644(m, b, d, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn21393(m, b, d, c+31)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1032)))
	if U&8 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if z != 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, _consts[177]))
	if X <= 0 {
		goto c
	}
o:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	Fn21455(m, b, 8950803, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+444))
	if A == 0 {
		goto d
	}
	B = A - 1
	*(*int32)(unsafe.Add(a, uint32(l)+444)) = B
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	if aa == 1 {
		goto p
	}
	n = 0
	g = *(*int64)(unsafe.Add(a, uint32(d)+256))
	if g == n {
		i = n
		goto q
	}
	if g <= 0 {
		h = g
		e = n
		goto g
	}
	ak = *(*int64)(unsafe.Add(a, uint32(d)+224))
	if ak == 0 {
		h = g
		e = n
		goto g
	}
	s = b + 1056
	Fn22133(m, s)
	a = m.M
	C = d + 224
	al = *(*int64)(unsafe.Add(a, uint32(s)))
	am = *(*int64)(unsafe.Add(a, uint32(C)))
	u = al - am
	if 9223372036854774 < u {
		goto r
	}
	if u < -9223372036854774 {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(C)+8))
	af = base.I32_div_s(ad-ae, int32(1000))
	o = base.I64_extend_i32_s(af) + u*1000
h:
	if g == o {
		goto t
	}
	E = g - o
u:
	an = *(*int64)(unsafe.Add(a, uint32(d)+256))
	h = an
	e = E
g:
	if h == 0 {
		r = e
		goto e
	}
	if h <= 0 {
		r = e
		goto e
	}
	ao = *(*int64)(unsafe.Add(a, uint32(d)+240))
	if ao == 0 {
		r = e
		goto e
	}
	t = b + 1056
	Fn22133(m, t)
	a = m.M
	D = d + 240
	ap = *(*int64)(unsafe.Add(a, uint32(t)))
	aq = *(*int64)(unsafe.Add(a, uint32(D)))
	v = ap - aq
	if 9223372036854774 < v {
		goto v
	}
	if v < -9223372036854774 {
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ai = base.I32_div_s(ag-ah, int32(1000))
	p = base.I64_extend_i32_s(ai) + v*1000
i:
	if h == p {
		goto x
	}
	q = h - p
y:
	if q < e {
		goto z
	}
	F = e
A:
	if e == 0 {
		goto B
	}
	G = F
C:
	r = G
e:
	i = r
q:
	if i == 0 {
		j = f
		goto j
	}
	if i < f {
		goto D
	}
	H = f
E:
	if f == 0 {
		goto F
	}
	I = H
G:
	j = I
j:
	if y != 0 {
		f = j
		k = y
		goto m
	}
	if j == 0 {
		goto f
	}
	Fn21657(m, b, j, 11)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
f:
	m.G0 = c + 32
	return
k:
	N = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if N <= 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[177]))
	if 0 < O {
		goto l
	}
	goto b
a:
	return
n:
	V = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if V <= 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[177]))
	if 0 < W {
		goto o
	}
	goto c
p:
	Fn21569(m, k)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn21394(m, b, d, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	j = f
	goto j
r:
	o = 9223372036854775807
	goto h
s:
	o = int64(-9223372036854775807 - 1)
	goto h
t:
	E = -1
	goto u
v:
	p = 9223372036854775807
	goto i
w:
	p = int64(-9223372036854775807 - 1)
	goto i
x:
	q = -1
	goto y
z:
	F = q
	goto A
B:
	G = q
	goto C
D:
	H = i
	goto E
F:
	I = i
	goto G
}
func Fn21577(m *base.Module, l0 int32, l1 int32) int32 {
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
	B = Fn12064(m, l1, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		c = 26
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[178]))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 14670
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 14671
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	G = *(*int32)(unsafe.Add(a, _consts[178]))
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
	I = *(*int32)(unsafe.Add(a, _consts[178]))
	q = 9225378
	if b == 0 {
		l = q
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if J == 0 {
		l = q
		goto d
	}
	K = Fn27955(m, b)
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
	Q = *(*int32)(unsafe.Add(a, _consts[179]))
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
	T = *(*int32)(unsafe.Add(a, _consts[179]))
	m.T0[T].(func(*base.Module, int32))(m, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	V = *(*int32)(unsafe.Add(a, _consts[178]))
	v = m.T0[V].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = v
	X = *(*int32)(unsafe.Add(a, _consts[179]))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 14669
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
func Fn21655(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	a := m.M
	var i, aJ, h, K, aj, L, N, ak, A, al, am, an, O, ao, aK, aL int32
	var P, ap, aM, aN, aO, aP, Q, aQ, v, aq, R, w, B, x, ar, aR int32
	var aS, as, aT, aU, aV, at, S, aW, aX, au, aY, av, aZ, aw, k, a0 int32
	var l, a1, T, e, U, n, a2, a3, C, a4, o, a5, a6, D, a7, b int32
	var a8, a9, ba, bb, V, W, bc, X, Y, bd, be, y, f, Z, aa, p int32
	var bf, bg, E, bh, q, bi, bj, F, bk, r, bl, bm, bn, bo, ab, bp int32
	var G, bq, br, ax, bs, ay, bt, z, d, bu, bv, bw, ac, g, ad, s int32
	var bx, by, H, bz, t, bA, bB, I, bC, c, bD, bE, bF, bG, ae, az int32
	var bH, bI, J int32
	var aA, aB, af, aC, aD, bJ, aE, bK, ag, bL, bM, bN, bO, ah, bP, bQ int64
	var ai, j, aF, bR, bS, bT, bU, aG, bV, bW, u, aH, bX, bY, aI int64
	_ = aM
	i = l1
	aJ = m.G0
	h = aJ - 32
	m.G0 = h
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if K == 0 {
		goto m
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1868)))
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aA
	aB = 2147483647
	if aB <= l2 {
		goto s
	}
	af = l2
t:
	aC = 1000
	aD = base.I64_div_s(af, aC)
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	aE = aD + bJ
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aE
	L = base.I32_wrap_i64(aA) + base.I32_wrap_i64(af-aD*aC)*1000
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = L
	if 1000000 <= L {
		goto u
	}
v:
	N = l0 + 1868
	if 11 < uint32(i) {
		goto a
	}
	if 11 < uint32(i) {
		goto b
	}
	ak = l0 + 1868
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1868)))
	if 11 < uint32(A) {
		goto n
	}
	al = l0 + 1856
	if i != A {
		goto w
	}
	ao = ak
x:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(i+al))))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(aK)
n:
	aL = Fn21877(m, l0)
	a = m.M
	if aL == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if P == 0 {
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if base.B2i32(uint32(ap) <= 11)&base.B2i32(ap == A) == 0 {
		goto y
	}
z:
	aO = Fn21877(m, l0)
	a = m.M
	if aO != 0 {
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1868)))
	bK = *(*int64)(unsafe.Add(a, uint32(l0+aP<<3)+1760))
	Fn21880(m, P+208, l0, bK)
	a = m.M
b:
	Q = l0 + 1760
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ag = Fn22135(m, h+16, aQ+216)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(Q+i<<3))) = ag
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1868)))
	if 11 < uint32(v) {
		goto A
	}
	bL = *(*int64)(unsafe.Add(a, uint32(Q+v<<3)))
	if ag < bL {
		goto B
	}
	aq = v
C:
	R = aq + (l0 + 1856)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if 12 <= uint32(w) {
		B = w
		x = R
		goto d
	}
	bM = *(*int64)(unsafe.Add(a, uint32(Q+w<<3)))
	if bM <= ag {
		aq = w
		goto C
	}
	B = w
	x = R
d:
	ar = l0 + i
	*(*uint8)(unsafe.Add(a, uint32(ar)+1856)) = uint8(B)
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(ar)+1856)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(i)
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aS&8 == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if as != 0 {
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, _consts[180]))
	if aV <= 0 {
		goto a
	}
E:
	at = h + 16
	S = l0 + 1056
	Fn22133(m, S)
	a = m.M
	bN = *(*int64)(unsafe.Add(a, uint32(at)))
	bO = *(*int64)(unsafe.Add(a, uint32(S)))
	ah = bN - bO
	if 9223372036853 < ah {
		goto F
	}
	if ah < -9223372036853 {
		goto G
	}
	bP = int64(*(*int32)(unsafe.Add(a, uint32(at)+8)))
	bQ = int64(*(*int32)(unsafe.Add(a, uint32(S)+8)))
	ai = bP + ah*1000000 - bQ
o:
	*(*int64)(unsafe.Add(a, uint32(h))) = ai
	Fn21453(m, l0, i, 8498969, h)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto H
	}
a:
	if l0 != 0 {
		goto I
	}
	au = 0
J:
	if au&1 != 0 {
		goto K
	}
L:
	ax = K + 208
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1868)))
	u = *(*int64)(unsafe.Add(a, uint32(l0+bs<<3)+1760))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	bt = m.G0
	z = bt - 32
	d = l0 + 1728
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bu
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	bw = bv | 1
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(bw)
	if ay != 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	J = d
e:
	*(*int32)(unsafe.Add(a, uint32(ax))) = J
m:
	m.G0 = h + 32
	return
s:
	af = aB
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = L - 1000000
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aE + 1
	goto v
w:
	am = A
N:
	an = am + al
	O = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if 12 <= uint32(O) {
		goto n
	}
	if i != O {
		am = O
		goto N
	}
	ao = an
	goto x
y:
	aM = Fn21881(m, P+208, l0)
	a = m.M
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1868)))
	if 11 < uint32(aN) {
		goto b
	}
	goto z
A:
	B = v
	x = N
	goto d
B:
	B = v
	x = N
	goto d
D:
	aT = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if aT <= 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, _consts[180]))
	if 0 < aU {
		goto E
	}
	goto a
F:
	ai = 9223372036854775807
	goto o
G:
	ai = int64(-9223372036854775807 - 1)
	goto o
H:
	return
I:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1756)))
	au = aX
	goto J
K:
	if i != aj {
		goto O
	}
P:
	av = K + 208
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1756)))
	if aZ&1 != 0 {
		goto Q
	}
R:
	goto L
O:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aj == aY {
		goto m
	}
	goto P
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	k = l0 + 1728
	a0 = m.G0
	l = a0 - 32
	m.G0 = l
	if aw == 0 {
		goto c
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+28)))
	if a1&1 == 0 {
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	T = l
	e = aw
	U = l
p:
	aF = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if j < aF {
		goto S
	}
	if j <= aF {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o == 0 {
		goto f
	}
	bS = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if j <= bS {
		goto T
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if a6 == 0 {
		b = o
		goto g
	}
	D = o
U:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = D
	a7 = *(*int32)(unsafe.Add(a, uint32(D+4)))
	T = D
	e = a7
	goto p
c:
	m.G0 = l + 32
	goto R
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(U))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	bT = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if bT != j {
		goto c
	}
	if b != k {
		goto V
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if X != 0 {
		goto W
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if Y == 0 {
		goto X
	}
	if Y != 0 {
		goto Y
	}
	ab = 0
Z:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bp
	G = ab
h:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+28)))
	br = bq & 254
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(av))) = G
	goto c
aa:
	b = e
	goto g
f:
	goto aa
S:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n == 0 {
		goto f
	}
	bR = *(*int64)(unsafe.Add(a, uint32(n)+16))
	if bR <= j {
		goto ab
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = e
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a3 == 0 {
		b = n
		goto g
	}
	C = n
ac:
	*(*int32)(unsafe.Add(a, uint32(U))) = C
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	e = a4
	U = C
	goto p
ab:
	C = e
	goto ac
T:
	D = e
	goto U
V:
	V = b
ad:
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if W == 0 {
		goto c
	}
	if W != k {
		V = W
		goto ad
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	G = b
	goto h
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	bU = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(X))) = bU
	G = X
	goto h
X:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = bd
	goto h
Y:
	be = m.G0
	y = be - 32
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	f = Y
	Z = y
	aa = y
q:
	aG = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if j < aG {
		goto ae
	}
	if j <= aG {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if q == 0 {
		goto i
	}
	bW = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if j <= bW {
		goto af
	}
	bi = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	bj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bj == 0 {
		r = q
		goto j
	}
	F = q
ag:
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = F
	bk = *(*int32)(unsafe.Add(a, uint32(F+4)))
	f = bk
	Z = F
	goto q
j:
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bo
	ab = r
	goto Z
ah:
	r = f
	goto j
i:
	goto ah
ae:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if p == 0 {
		goto i
	}
	bV = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if bV <= j {
		goto ai
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = f
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	if bg == 0 {
		r = p
		goto j
	}
	E = p
aj:
	*(*int32)(unsafe.Add(a, uint32(aa))) = E
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	f = bh
	aa = E
	goto q
ai:
	E = f
	goto aj
af:
	F = f
	goto ag
k:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bG
	aI = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if aI == u {
		goto ak
	}
	if u < aI {
		goto al
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	J = d
	goto e
l:
	c = g
	goto k
M:
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	ac = z
	g = ay
	ad = z
r:
	aH = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if u < aH {
		goto am
	}
	if u <= aH {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if t == 0 {
		goto l
	}
	bY = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if u <= bY {
		goto an
	}
	bA = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	bB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bB == 0 {
		c = t
		goto k
	}
	I = t
ao:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = I
	bC = *(*int32)(unsafe.Add(a, uint32(I+4)))
	ac = I
	g = bC
	goto r
am:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s == 0 {
		goto l
	}
	bX = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if bX <= u {
		goto ap
	}
	bx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = g
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	if by == 0 {
		c = s
		goto k
	}
	H = s
aq:
	*(*int32)(unsafe.Add(a, uint32(ad))) = H
	bz = *(*int32)(unsafe.Add(a, uint32(H)))
	g = bz
	ad = H
	goto r
ap:
	H = g
	goto aq
an:
	I = g
	goto ao
ak:
	ae = c
ar:
	az = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if az != 0 {
		ae = az
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = d
	J = c
	goto e
al:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	J = d
	goto e
}
func Fn22058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	r = Fn22053(m, l0, l1, l4)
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
	if L != 25519148 {
		goto e
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ad
	Fn21701(m, l1, 6, c+16)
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
	i = Fn21277(m, b+68, l2, g, c+44)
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
	Fn21452(m, l1, l0, 8428268, c+32)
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
	Fn21450(m, l1, 9223959, 0)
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
	Fn21450(m, l1, 9223914, c)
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
func Fn22265(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, g, D, o, c, E, p, F, G, H, e, q, I, J, K int32
	var L, h, N, r, s, O, t, P, Q, R, u, v, S, w, T, U int32
	var V, i, f, x, j, d, k, W, y, z, X, A, Y, Z, l, aa int32
	var n, B, ab, ac, ad, ae, af int32
	C = m.G0
	b = C - 1136
	m.G0 = b
	g = Fn22241(m, l0, l1, b+1040)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if g != 0 {
		goto f
	}
	Fn22165(m, l0, 8876483)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn22165(m, l0, 8997758)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	Fn22165(m, l0, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(b+g+1041))) = uint8(o)
	c = g + 2
	if l2 != 0 {
		goto i
	}
	p = o
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	F = Fn22262(m, l0, 2052348020, b+4, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto h
	}
	if l0 == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = 1951945850
	e = H + c
	*(*uint8)(unsafe.Add(a, uint32(b)+1131)) = uint8(e)
	q = 8
	I = int32(uint32(e) >> (uint(q) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+1130)) = uint8(I)
	J = int32(uint32(e) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+1129)) = uint8(J)
	K = int32(uint32(e) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+1128)) = uint8(K)
	Fn22250(m, l0, b+1128, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 2052348020
	h = 0
	N = Fn13275(m, h, h, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = N
	r = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	s = 768
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if O&32 != 0 {
		goto k
	}
	t = base.B2i32(r&2048 == 0)
l:
	if t == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	Q = Fn13275(m, P, b+1132, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = Q
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 66
	if c == 0 {
		goto b
	}
	Fn22250(m, l0, b+1040, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	v = 768
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if S&32 != 0 {
		goto n
	}
	w = base.B2i32(u&2048 == 0)
o:
	if w == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	U = Fn13275(m, T, b+1040, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = U
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = 1024
	f = V
	x = l0 + 288
	j = b + 16
p:
	if uint32(i) < uint32(f) {
		goto q
	}
	d = f
r:
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	if l0 == 0 {
		goto c
	}
	if d == 0 {
		goto c
	}
	Fn22250(m, l0, j, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	z = 768
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if X&32 != 0 {
		goto s
	}
	A = base.B2i32(y&2048 == 0)
t:
	if A == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	Z = Fn13275(m, Y, j, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = Z
c:
	l = f - d
	if l == 0 {
		goto d
	}
	if k == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	i = aa
	f = l
	x = k
	j = k + 4
	goto p
i:
	E = Fn27955(m, l2)
	a = m.M
	p = E
	goto j
k:
	t = base.B2i32(r&s != s)
	goto l
n:
	w = base.B2i32(u&v != v)
	goto o
u:
	if l != 0 {
		goto g
	}
	if l0 != 0 {
		goto v
	}
e:
	m.G0 = b + 1136
	return
q:
	d = i
	goto r
s:
	A = base.B2i32(y&z != z)
	goto t
d:
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 130
	n = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	B = 8
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = int32(uint32((n^base.I32_rotr(n, int32(16)))&-16711936)>>(uint(B)%32)) ^ base.I32_rotr(n, B)
	Fn22250(m, l0, b+1128, 4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn22403(m *base.Module, l0 int32) {
	a := m.M
	var h, i, b, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, d, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, e, ar int32
	var as, f, g, c, at int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	switch j {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto d
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 48
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	m.T0[ar].(func(*base.Module, int32))(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+36))
	g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = base.B2i32(f == g-1)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		goto h
	}
i:
	at = m.G0
	m.G0 = at + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if ab == 0 {
		goto j
	}
k:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.T0[af].(func(*base.Module, int32, int32))(m, l0, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.T0[ai].(func(*base.Module, int32, int32))(m, l0, 2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ak == 0 {
		goto l
	}
m:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	m.T0[ap].(func(*base.Module, int32))(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto b
g:
	Fn22404(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn22405(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if P != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if Q == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if R != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	T = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if T == 0 {
		goto n
	}
c:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	m.T0[V].(func(*base.Module, int32, int32))(m, l0, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.T0[Y].(func(*base.Module, int32, int32))(m, l0, 2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto b
f:
	Fn22404(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn22405(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if n == 0 {
		goto o
	}
p:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	m.T0[C].(func(*base.Module, int32, int32))(m, l0, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 1 < E {
		goto q
	}
	d = 0
r:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	m.T0[G].(func(*base.Module, int32, int32))(m, l0, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.T0[J].(func(*base.Module, int32, int32))(m, l0, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if L != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	goto b
a:
	return
o:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	m.T0[p].(func(*base.Module, int32))(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.T0[s].(func(*base.Module, int32))(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.T0[v].(func(*base.Module, int32, int32))(m, l0, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto p
q:
	d = 3
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	aa = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 1
	goto d
j:
	Fn22404(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn22405(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto k
l:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	m.T0[am].(func(*base.Module, int32))(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	goto i
}
func Fn22435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn22566(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn22608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, T, p, U, q, V, r, s, c, f, t, u, v, w, x, y int32
	var b, g, j, k, z, W, h, A, X, Y, B, Z, aa, ab, C, l int32
	var ac, d, D, ad, E, ae, F, n, af, ag, ah, G, H, I, J, K int32
	var ai, e, L, N, O, P, aj, Q, R, ak, al, S, am, an, o, ao int32
	var ap, aq, ar, as int32
	i = l2 << 2
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(i+T)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(U+i)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(V+i)))
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	t = *(*int32)(unsafe.Add(a, uint32(f)+52))
	u = *(*int32)(unsafe.Add(a, uint32(f)+48))
	v = *(*int32)(unsafe.Add(a, uint32(f)+44))
	w = *(*int32)(unsafe.Add(a, uint32(f)+40))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	y = int32(uint32(x) >> 1)
	if y != 0 {
		b = s
		g = r
		j = q
		k = p
		z = y
		for {
			W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
			h = 2
			A = W << (uint(h) % 32)
			X = *(*int32)(unsafe.Add(a, uint32(v+A)))
			Y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			B = Y << (uint(h) % 32)
			Z = *(*int32)(unsafe.Add(a, uint32(u+B)))
			aa = *(*int32)(unsafe.Add(a, uint32(A+t)))
			ab = *(*int32)(unsafe.Add(a, uint32(B+w)))
			C = c + ab
			l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
			ac = int32(*(*uint8)(unsafe.Add(a, uint32(C+l))))
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ac)
			d = 1
			D = c + (Z+aa)>>16
			ad = int32(*(*uint8)(unsafe.Add(a, uint32(l+D))))
			*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(ad)
			E = c + X
			ae = int32(*(*uint8)(unsafe.Add(a, uint32(l+E))))
			F = 255
			*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(F)
			*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(ae)
			n = int32(*(*uint8)(unsafe.Add(a, uint32(g+d))))
			af = int32(*(*uint8)(unsafe.Add(a, uint32(C+n))))
			*(*uint8)(unsafe.Add(a, uint32(b+4))) = uint8(af)
			ag = int32(*(*uint8)(unsafe.Add(a, uint32(n+D))))
			*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(ag)
			ah = int32(*(*uint8)(unsafe.Add(a, uint32(n+E))))
			*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(F)
			*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(ah)
			G = g + h
			H = b + 8
			I = k + d
			J = j + d
			K = z - d
			if K != 0 {
				b = H
				g = G
				j = J
				k = I
				z = K
				continue
			}
			break
			break
		}
		ai = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		e = H
		L = G
		N = J
		O = I
		P = ai
	} else {
		e = s
		L = r
		N = q
		O = p
		P = x
	}
	if P&1 != 0 {
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
		Q = 2
		R = aj << (uint(Q) % 32)
		ak = *(*int32)(unsafe.Add(a, uint32(v+R)))
		al = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
		S = al << (uint(Q) % 32)
		am = *(*int32)(unsafe.Add(a, uint32(u+S)))
		an = *(*int32)(unsafe.Add(a, uint32(R+t)))
		o = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
		ao = *(*int32)(unsafe.Add(a, uint32(S+w)))
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+ao)))))
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ap)
		aq = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+(an+am)>>16)))))
		*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aq)
		ar = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+ak)))))
		as = 255
		*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(as)
		*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(ar)
	} else {
	}
	return
}
func Fn22610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, T, p, U, q, V, r, s, c, f, t, u, v, w, x, y int32
	var b, g, j, k, z, W, h, A, X, Y, B, Z, aa, ab, C, l int32
	var ac, d, D, ad, E, ae, F, n, af, ag, ah, G, H, I, J, K int32
	var ai, e, L, N, O, P, aj, Q, R, ak, al, S, am, an, o, ao int32
	var ap, aq, ar, as int32
	i = l2 << 2
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(i+T)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(U+i)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(V+i)))
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	t = *(*int32)(unsafe.Add(a, uint32(f)+52))
	u = *(*int32)(unsafe.Add(a, uint32(f)+48))
	v = *(*int32)(unsafe.Add(a, uint32(f)+44))
	w = *(*int32)(unsafe.Add(a, uint32(f)+40))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	y = int32(uint32(x) >> 1)
	if y != 0 {
		b = s
		g = r
		j = q
		k = p
		z = y
		for {
			W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
			h = 2
			A = W << (uint(h) % 32)
			X = *(*int32)(unsafe.Add(a, uint32(v+A)))
			Y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			B = Y << (uint(h) % 32)
			Z = *(*int32)(unsafe.Add(a, uint32(u+B)))
			aa = *(*int32)(unsafe.Add(a, uint32(A+t)))
			ab = *(*int32)(unsafe.Add(a, uint32(B+w)))
			C = c + ab
			l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
			ac = int32(*(*uint8)(unsafe.Add(a, uint32(C+l))))
			*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(ac)
			d = 1
			D = c + (Z+aa)>>16
			ad = int32(*(*uint8)(unsafe.Add(a, uint32(l+D))))
			*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(ad)
			E = c + X
			ae = int32(*(*uint8)(unsafe.Add(a, uint32(l+E))))
			F = 255
			*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(F)
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ae)
			n = int32(*(*uint8)(unsafe.Add(a, uint32(g+d))))
			af = int32(*(*uint8)(unsafe.Add(a, uint32(C+n))))
			*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(af)
			ag = int32(*(*uint8)(unsafe.Add(a, uint32(n+D))))
			*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(ag)
			ah = int32(*(*uint8)(unsafe.Add(a, uint32(n+E))))
			*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(F)
			*(*uint8)(unsafe.Add(a, uint32(b+4))) = uint8(ah)
			G = g + h
			H = b + 8
			I = k + d
			J = j + d
			K = z - d
			if K != 0 {
				b = H
				g = G
				j = J
				k = I
				z = K
				continue
			}
			break
			break
		}
		ai = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		e = H
		L = G
		N = J
		O = I
		P = ai
	} else {
		e = s
		L = r
		N = q
		O = p
		P = x
	}
	if P&1 != 0 {
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
		Q = 2
		R = aj << (uint(Q) % 32)
		ak = *(*int32)(unsafe.Add(a, uint32(v+R)))
		al = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
		S = al << (uint(Q) % 32)
		am = *(*int32)(unsafe.Add(a, uint32(u+S)))
		an = *(*int32)(unsafe.Add(a, uint32(R+t)))
		o = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
		ao = *(*int32)(unsafe.Add(a, uint32(S+w)))
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+ao)))))
		*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(ap)
		aq = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+(an+am)>>16)))))
		*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aq)
		ar = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+ak)))))
		as = 255
		*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(as)
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ar)
	} else {
	}
	return
}
func Fn22611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, T, p, U, q, V, r, s, c, f, t, u, v, w, x, y int32
	var b, g, j, k, z, W, h, A, X, Y, B, Z, aa, ab, C, l int32
	var ac, D, ad, E, ae, F, d, n, af, ag, ah, G, H, I, J, K int32
	var ai, e, L, N, O, P, aj, Q, R, ak, al, S, am, an, o, ao int32
	var ap, aq, ar, as int32
	i = l2 << 2
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(i+T)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(U+i)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(V+i)))
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	t = *(*int32)(unsafe.Add(a, uint32(f)+52))
	u = *(*int32)(unsafe.Add(a, uint32(f)+48))
	v = *(*int32)(unsafe.Add(a, uint32(f)+44))
	w = *(*int32)(unsafe.Add(a, uint32(f)+40))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	y = int32(uint32(x) >> 1)
	if y != 0 {
		b = s
		g = r
		j = q
		k = p
		z = y
		for {
			W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
			h = 2
			A = W << (uint(h) % 32)
			X = *(*int32)(unsafe.Add(a, uint32(v+A)))
			Y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			B = Y << (uint(h) % 32)
			Z = *(*int32)(unsafe.Add(a, uint32(u+B)))
			aa = *(*int32)(unsafe.Add(a, uint32(A+t)))
			ab = *(*int32)(unsafe.Add(a, uint32(B+w)))
			C = c + ab
			l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
			ac = int32(*(*uint8)(unsafe.Add(a, uint32(C+l))))
			*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(ac)
			D = c + (Z+aa)>>16
			ad = int32(*(*uint8)(unsafe.Add(a, uint32(l+D))))
			*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(ad)
			E = c + X
			ae = int32(*(*uint8)(unsafe.Add(a, uint32(l+E))))
			F = 255
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(F)
			d = 1
			*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(ae)
			n = int32(*(*uint8)(unsafe.Add(a, uint32(g+d))))
			af = int32(*(*uint8)(unsafe.Add(a, uint32(C+n))))
			*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(af)
			ag = int32(*(*uint8)(unsafe.Add(a, uint32(n+D))))
			*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(ag)
			ah = int32(*(*uint8)(unsafe.Add(a, uint32(n+E))))
			*(*uint8)(unsafe.Add(a, uint32(b+4))) = uint8(F)
			*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(ah)
			G = g + h
			H = b + 8
			I = k + d
			J = j + d
			K = z - d
			if K != 0 {
				b = H
				g = G
				j = J
				k = I
				z = K
				continue
			}
			break
			break
		}
		ai = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		e = H
		L = G
		N = J
		O = I
		P = ai
	} else {
		e = s
		L = r
		N = q
		O = p
		P = x
	}
	if P&1 != 0 {
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
		Q = 2
		R = aj << (uint(Q) % 32)
		ak = *(*int32)(unsafe.Add(a, uint32(v+R)))
		al = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
		S = al << (uint(Q) % 32)
		am = *(*int32)(unsafe.Add(a, uint32(u+S)))
		an = *(*int32)(unsafe.Add(a, uint32(R+t)))
		o = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
		ao = *(*int32)(unsafe.Add(a, uint32(S+w)))
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+ao)))))
		*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(ap)
		aq = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+(an+am)>>16)))))
		*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aq)
		ar = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+ak)))))
		as = 255
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(as)
		*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(ar)
	} else {
	}
	return
}
func Fn22612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, T, p, U, q, V, r, s, c, f, t, u, v, w, x, y int32
	var b, g, j, k, z, W, h, A, X, Y, B, Z, aa, d, ab, C int32
	var l, ac, D, ad, E, ae, F, n, af, ag, ah, G, H, I, J, K int32
	var ai, e, L, N, O, P, aj, Q, R, ak, al, S, am, an, o, ao int32
	var ap, aq, ar, as int32
	i = l2 << 2
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(i+T)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(U+i)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(V+i)))
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	t = *(*int32)(unsafe.Add(a, uint32(f)+52))
	u = *(*int32)(unsafe.Add(a, uint32(f)+48))
	v = *(*int32)(unsafe.Add(a, uint32(f)+44))
	w = *(*int32)(unsafe.Add(a, uint32(f)+40))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	y = int32(uint32(x) >> 1)
	if y != 0 {
		b = s
		g = r
		j = q
		k = p
		z = y
		for {
			W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
			h = 2
			A = W << (uint(h) % 32)
			X = *(*int32)(unsafe.Add(a, uint32(v+A)))
			Y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			B = Y << (uint(h) % 32)
			Z = *(*int32)(unsafe.Add(a, uint32(u+B)))
			aa = *(*int32)(unsafe.Add(a, uint32(A+t)))
			d = 1
			ab = *(*int32)(unsafe.Add(a, uint32(B+w)))
			C = c + ab
			l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
			ac = int32(*(*uint8)(unsafe.Add(a, uint32(C+l))))
			*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(ac)
			D = c + (Z+aa)>>16
			ad = int32(*(*uint8)(unsafe.Add(a, uint32(l+D))))
			*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(ad)
			E = c + X
			ae = int32(*(*uint8)(unsafe.Add(a, uint32(l+E))))
			F = 255
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(F)
			*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(ae)
			n = int32(*(*uint8)(unsafe.Add(a, uint32(g+d))))
			af = int32(*(*uint8)(unsafe.Add(a, uint32(C+n))))
			*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(af)
			ag = int32(*(*uint8)(unsafe.Add(a, uint32(n+D))))
			*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(ag)
			ah = int32(*(*uint8)(unsafe.Add(a, uint32(n+E))))
			*(*uint8)(unsafe.Add(a, uint32(b+4))) = uint8(F)
			*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(ah)
			G = g + h
			H = b + 8
			I = k + d
			J = j + d
			K = z - d
			if K != 0 {
				b = H
				g = G
				j = J
				k = I
				z = K
				continue
			}
			break
			break
		}
		ai = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		e = H
		L = G
		N = J
		O = I
		P = ai
	} else {
		e = s
		L = r
		N = q
		O = p
		P = x
	}
	if P&1 != 0 {
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
		Q = 2
		R = aj << (uint(Q) % 32)
		ak = *(*int32)(unsafe.Add(a, uint32(v+R)))
		al = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
		S = al << (uint(Q) % 32)
		am = *(*int32)(unsafe.Add(a, uint32(u+S)))
		an = *(*int32)(unsafe.Add(a, uint32(R+t)))
		o = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
		ao = *(*int32)(unsafe.Add(a, uint32(S+w)))
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+ao)))))
		*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(ap)
		aq = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+(an+am)>>16)))))
		*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aq)
		ar = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+ak)))))
		as = 255
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(as)
		*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(ar)
	} else {
	}
	return
}
func Fn22619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, Z, s, aa, t, ab, u, v, b, e, w, x, y, z, A, B int32
	var f, g, k, l, C, ac, c, D, ad, d, E, ae, n, af, ag, F int32
	var ah, ai, o, G, aj, ak, H, al, am, p, an, h, I, ao, q, J int32
	var ap, K, aq, ar, L, N, O, P, Q, R, S, T, U, as, i, r int32
	var at, V, W, au, av, X, aw, ax, Y, ay, az, aA, aB, aC int32
	j = l2 << 2
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(a, uint32(j+Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(aa+j)))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(ab+j)))
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	w = *(*int32)(unsafe.Add(a, uint32(e)+52))
	x = *(*int32)(unsafe.Add(a, uint32(e)+48))
	y = *(*int32)(unsafe.Add(a, uint32(e)+44))
	z = *(*int32)(unsafe.Add(a, uint32(e)+40))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	B = int32(uint32(A) >> 1)
	if B != 0 {
		f = u
		g = v
		k = s
		l = t
		C = B
		for {
			ac = int32(*(*int16)(unsafe.Add(a, uint32(l))))
			c = 2
			D = ac << (uint(c) % 32)
			ad = *(*int32)(unsafe.Add(a, uint32(y+D)))
			d = 1
			E = b + ad<<(uint(d)%32)
			ae = int32(*(*int16)(unsafe.Add(a, uint32(f+c))))
			n = ae << (uint(d) % 32)
			af = int32(*(*int16)(unsafe.Add(a, uint32(E+n))))
			ag = int32(*(*int16)(unsafe.Add(a, uint32(k))))
			F = ag << (uint(c) % 32)
			ah = *(*int32)(unsafe.Add(a, uint32(x+F)))
			ai = *(*int32)(unsafe.Add(a, uint32(D+w)))
			o = 16
			G = b + (ah+ai)>>(uint(o)%32)<<(uint(d)%32)
			aj = int32(*(*uint16)(unsafe.Add(a, uint32(G+n))))
			ak = *(*int32)(unsafe.Add(a, uint32(F+z)))
			H = b + ak<<(uint(d)%32)
			al = int32(*(*uint16)(unsafe.Add(a, uint32(H+n))))
			am = int32(*(*int16)(unsafe.Add(a, uint32(f))))
			p = am << (uint(d) % 32)
			an = int32(*(*uint16)(unsafe.Add(a, uint32(G+p))))
			h = 3
			I = 2016
			ao = int32(*(*uint16)(unsafe.Add(a, uint32(p+H))))
			q = 8
			J = 63488
			ap = int32(*(*int16)(unsafe.Add(a, uint32(p+E))))
			K = int32(uint32(ap) >> (uint(h) % 32))
			aq = an<<(uint(h)%32)&I | ao<<(uint(q)%32)&J | K
			*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aq)
			ar = int32(uint32((aj<<(uint(h)%32)&I|al<<(uint(q)%32)&J|int32(uint32(af)>>(uint(h)%32)))<<(uint(o)%32)|K) >> (uint(o) % 32))
			*(*uint16)(unsafe.Add(a, uint32(g+c))) = uint16(ar)
			L = f + 4
			N = g + q
			O = k + c
			P = l + c
			Q = C - d
			if Q != 0 {
				f = L
				g = N
				k = O
				l = P
				C = Q
				continue
			}
			break
			break
		}
		R = L
		S = N
		T = O
		U = P
	} else {
		R = u
		S = v
		T = s
		U = t
	}
	if A&1 != 0 {
		as = int32(*(*int16)(unsafe.Add(a, uint32(R))))
		i = 1
		r = as << (uint(i) % 32)
		at = int32(*(*int16)(unsafe.Add(a, uint32(T))))
		V = 2
		W = at << (uint(V) % 32)
		au = *(*int32)(unsafe.Add(a, uint32(x+W)))
		av = int32(*(*int16)(unsafe.Add(a, uint32(U))))
		X = av << (uint(V) % 32)
		aw = *(*int32)(unsafe.Add(a, uint32(w+X)))
		ax = int32(*(*uint16)(unsafe.Add(a, uint32(r+(b+(au+aw)>>16<<(uint(i)%32))))))
		Y = 3
		ay = *(*int32)(unsafe.Add(a, uint32(W+z)))
		az = int32(*(*uint16)(unsafe.Add(a, uint32(b+ay<<(uint(i)%32)+r))))
		aA = *(*int32)(unsafe.Add(a, uint32(X+y)))
		aB = int32(*(*int16)(unsafe.Add(a, uint32(b+aA<<(uint(i)%32)+r))))
		aC = ax<<(uint(Y)%32)&2016 | az<<8&63488 | int32(uint32(aB)>>(uint(Y)%32))
		*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(aC)
	} else {
	}
	return
}
func Fn22731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn22793(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, w, b, x, y, z, A, B, o, C, d, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, p, c, W int32
	var X, Y, g, Z, aa, ab, ac, q, ad, ae, r, af, ag, h, j, ah int32
	var ai, s, aj, ak, al, am, e, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, t, f, i, aF, aG, u, v int32
	var aH, aI, aJ, k, aK, aL, aM, l, aN, aO, aP int32
	var aQ, aR int64
	_ = aa
	n = 0
	w = m.G0
	b = w - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l0
	x = Fn27955(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = x
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	Fn26445(m, b+148, b+8, b+204)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if 0 < z {
		l = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 23883003
	aR = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	A = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn26427(m, b+84, A, b, b+204)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	o = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if C <= o {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn25572(m, b+20, W, 1, b+204)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if Y <= 0 {
		goto j
	}
	v = o
k:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if aH != 0 {
		goto l
	}
m:
	k = v
n:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if aK == 0 {
		l = k
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn25407(m, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	l = k
d:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+156)))
	if aN != 0 {
		goto o
	}
e:
	m.G0 = b + 208
	return l
c:
	return 0
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	D = Fn25414(m, d, 23886636)
	a = m.M
	if D == 0 {
		goto p
	}
	E = Fn25414(m, d, 8799976)
	a = m.M
	if E == 0 {
		goto q
	}
	F = Fn25414(m, d, 8443275)
	a = m.M
	if F == 0 {
		goto r
	}
	G = Fn25414(m, d, 8962804)
	a = m.M
	if G == 0 {
		goto s
	}
	H = Fn25414(m, d, 8688196)
	a = m.M
	if H == 0 {
		goto t
	}
	I = Fn25414(m, d, 8712426)
	a = m.M
	if I == 0 {
		goto u
	}
	J = Fn25414(m, d, 8968688)
	a = m.M
	if J == 0 {
		goto v
	}
	K = Fn25414(m, d, 8424774)
	a = m.M
	if K == 0 {
		goto w
	}
	L = Fn25414(m, d, 8799918)
	a = m.M
	if L == 0 {
		goto x
	}
	N = Fn25414(m, d, 8688327)
	a = m.M
	if N == 0 {
		goto y
	}
	O = Fn25414(m, d, 8967935)
	a = m.M
	if O == 0 {
		goto z
	}
	P = Fn25414(m, d, 8968540)
	a = m.M
	if P == 0 {
		goto A
	}
	Q = Fn25414(m, d, 8698513)
	a = m.M
	if Q == 0 {
		goto B
	}
	R = Fn25414(m, d, 9203847)
	a = m.M
	if R == 0 {
		goto C
	}
	S = Fn25414(m, d, 8729574)
	a = m.M
	if S == 0 {
		goto D
	}
	T = Fn25414(m, d, 9000467)
	a = m.M
	if T == 0 {
		goto E
	}
	U = Fn25414(m, d, 9002252)
	a = m.M
	if U == 0 {
		goto F
	}
	V = Fn25414(m, d, 9000067)
	a = m.M
	if V != 0 {
		goto G
	}
	p = 17
H:
	c = p
a:
	if c != -1 {
		k = c
		goto n
	}
	goto i
p:
	c = 0
	goto a
q:
	c = 1
	goto a
r:
	c = 2
	goto a
s:
	c = 3
	goto a
t:
	c = 4
	goto a
u:
	c = 5
	goto a
v:
	c = 6
	goto a
w:
	c = 7
	goto a
x:
	c = 8
	goto a
y:
	c = 9
	goto a
z:
	c = 10
	goto a
A:
	c = 11
	goto a
B:
	c = 12
	goto a
C:
	c = 13
	goto a
D:
	c = 14
	goto a
E:
	c = 15
	goto a
F:
	c = 16
	goto a
G:
	p = -1
	goto H
j:
	g = Fn26805(m, 0, 8998691, b+204)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	aa = Fn26792(m, g, 8998917, g, b+204)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = Fn26792(m, g, ac, 0, b+204)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	if g == 0 {
		h = q
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if ae != 2 {
		h = q
		goto f
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = r
	af = Fn26792(m, g, 9204158, r, b+204)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	h = af
f:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(j)
	ai = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if j < ai {
		i = -1
		goto g
	}
	if h == 0 {
		i = -1
		goto g
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	aj = Fn26782(m, h, s, b+16, b+204)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn25404(m, b+84, aj, al, b+204)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+84))
	an = Fn25414(m, e, 23886636)
	a = m.M
	if an == 0 {
		goto I
	}
	ao = Fn25414(m, e, 8799976)
	a = m.M
	if ao == 0 {
		goto J
	}
	ap = Fn25414(m, e, 8443275)
	a = m.M
	if ap == 0 {
		goto K
	}
	aq = Fn25414(m, e, 8962804)
	a = m.M
	if aq == 0 {
		goto L
	}
	ar = Fn25414(m, e, 8688196)
	a = m.M
	if ar == 0 {
		goto M
	}
	as = Fn25414(m, e, 8712426)
	a = m.M
	if as == 0 {
		goto N
	}
	at = Fn25414(m, e, 8968688)
	a = m.M
	if at == 0 {
		goto O
	}
	au = Fn25414(m, e, 8424774)
	a = m.M
	if au == 0 {
		goto P
	}
	av = Fn25414(m, e, 8799918)
	a = m.M
	if av == 0 {
		goto Q
	}
	aw = Fn25414(m, e, 8688327)
	a = m.M
	if aw == 0 {
		goto R
	}
	ax = Fn25414(m, e, 8967935)
	a = m.M
	if ax == 0 {
		goto S
	}
	ay = Fn25414(m, e, 8968540)
	a = m.M
	if ay == 0 {
		goto T
	}
	az = Fn25414(m, e, 8698513)
	a = m.M
	if az == 0 {
		goto U
	}
	aA = Fn25414(m, e, 9203847)
	a = m.M
	if aA == 0 {
		goto V
	}
	aB = Fn25414(m, e, 8729574)
	a = m.M
	if aB == 0 {
		goto W
	}
	aC = Fn25414(m, e, 9000467)
	a = m.M
	if aC == 0 {
		goto X
	}
	aD = Fn25414(m, e, 9002252)
	a = m.M
	if aD == 0 {
		goto Y
	}
	aE = Fn25414(m, e, 9000067)
	a = m.M
	if aE != 0 {
		goto Z
	}
	t = 17
aa:
	f = t
b:
	i = f
g:
	Fn26767(m, h)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	Fn26767(m, g)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	if i != -1 {
		goto ab
	}
	u = 0
ac:
	v = u
	goto k
I:
	f = 0
	goto b
J:
	f = 1
	goto b
K:
	f = 2
	goto b
L:
	f = 3
	goto b
M:
	f = 4
	goto b
N:
	f = 5
	goto b
O:
	f = 6
	goto b
P:
	f = 7
	goto b
Q:
	f = 8
	goto b
R:
	f = 9
	goto b
S:
	f = 10
	goto b
T:
	f = 11
	goto b
U:
	f = 12
	goto b
V:
	f = 13
	goto b
W:
	f = 14
	goto b
X:
	f = 15
	goto b
Y:
	f = 16
	goto b
Z:
	t = -1
	goto aa
ab:
	u = i
	goto ac
l:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn25407(m, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	goto m
o:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn25407(m, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	goto e
	goto e
}
func Fn23216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var J, o, b, K, L, e, N, O, P, Q, p, R, q, S, T, r int32
	var U, f, s, d, g, V, W, t, u, X, h, v, Y, Z, w, x int32
	var aa, y, c, ab, z, i, j, k, l, ac, n, A, ad, B, ae, C int32
	var af, D, E, ag, F, G, H, I int32
	J = l6
	o = l5 - l4
	b = o + (l1 - l2)
	K = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < K {
		goto a
	}
	if 0 < b {
		goto c
	}
	r = 0 - b
	U = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	f = U + l1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	d = l1 - b
	g = (s - d) << 1
	if g != 0 {
		goto d
	}
	h = s
e:
	if d != h {
		goto f
	}
	y = d
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = y + b
	c = f
b:
	ab = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < ab {
		goto a
	}
	if o <= 0 {
		goto a
	}
	z = 1
	i = c << (uint(z) % 32)
	j = c
	k = l4
	l = l4 << (uint(z) % 32)
h:
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if n < 0 {
		goto i
	}
	A = n >> 5
j:
	if uint32(k) < uint32(A) {
		goto k
	}
	C = 65535
l:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if D != 0 {
		goto m
	}
	E = l0 + 4
n:
	*(*uint16)(unsafe.Add(a, uint32(E+i))) = uint16(C)
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if D != 0 {
		goto o
	}
	F = l0 + 84
p:
	*(*uint8)(unsafe.Add(a, uint32(F+j))) = uint8(J)
	G = 2
	H = 1
	I = k + H
	if l5 != I {
		i = i + G
		j = j + H
		k = I
		l = l + G
		goto h
	}
a:
	return b
c:
	if l1 != 0 {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	e = L - b
	if !(e < 0) {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = e
		N = *(*int32)(unsafe.Add(a, uint32(l0)+128))
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = N + b
		c = e
		goto b
	}
q:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if l1 != O {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Q != 0 {
		goto s
	}
	p = 40
t:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	q = R + l1
	if !(p-q < b) {
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l1 + b
		c = q
		goto b
	}
r:
	S = Fn23213(m, l0, l1, b, l7)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto u
	}
	c = S
	goto b
s:
	p = P
	goto t
u:
	return 0
d:
	if g != 0 {
		goto v
	}
w:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	h = X
	goto e
v:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if W != 0 {
		goto x
	}
	t = l0 + 4
y:
	u = f<<1 + t
	base.MemoryCopy(m, u, u+r<<1, g)
	goto w
x:
	t = V
	goto y
f:
	v = h - d
	if v != 0 {
		goto z
	}
A:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	y = aa
	goto g
z:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Z != 0 {
		goto B
	}
	w = l0 + 84
C:
	x = w + f
	base.MemoryCopy(m, x, x+r, v)
	goto A
B:
	w = Y
	goto C
i:
	A = ac
	goto j
k:
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if n&2 != 0 {
		goto D
	}
	B = ad
E:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(B+l))))
	C = ae
	goto l
D:
	B = l3 + 6
	goto E
m:
	E = af
	goto n
o:
	F = ag
	goto p
}
func Fn23357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, h, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var d, at, e, c, f, au int32
	b = 0
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < b {
		goto c
	}
	if 4294966995 <= uint32(l1-1601) {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < as {
		c = b
		goto a
	}
	d = 11
	at = base.I32_rem_s(l1*d+14, int32(30))
	if at < d {
		goto e
	}
	e = 354
f:
	c = e
a:
	f = c
g:
	au = m.G0
	m.G0 = au + 32
	return f
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+164))
	k = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 0, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < n {
		c = b
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+164))
	q = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < s {
		c = b
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+164))
	v = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 2, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < x {
		c = b
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+164))
	A = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 3, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < C {
		c = b
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+164))
	F = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 4, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < H {
		c = b
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+164))
	K = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 5, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < N {
		c = b
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+164))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 6, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < S {
		c = b
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+164))
	V = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 7, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < X {
		c = b
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+164))
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 8, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ac {
		c = b
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+164))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 9, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ah {
		c = b
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+164))
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 10, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < am {
		c = b
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+164))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 11, l2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ar {
		c = b
		goto a
	}
	f = ap + (ak + (af + (aa + (V + (Q + (K + (F + (A + (v + (k + q))))))))))
	goto g
b:
	return 0
e:
	e = 355
	goto f
}
func Fn23612(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, y, l, b, z, n, A, c, B, d, g, C, o, h, p, q int32
	var D, E, F, G, H, e, I, J, K, r, L, i, N, s, O, P int32
	var Q, R, S, T, t, u, U, j, V, v, W, X, Y, Z, w, x int32
	var aa, k, ab int32
	f = 0
	y = m.G0
	l = 16
	b = y - l
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0 + l
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z != 2 {
		goto f
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if O <= s {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < P {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = Fn23613(m, l0, b+8, R, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(S == t)&base.B2i32(u <= t) != 0 {
		goto c
	}
	if 0 < u {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = U + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if V <= j {
		goto a
	}
	v = j
g:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(W+v<<2)))
	Y = Fn23613(m, l0, b+8, X, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(Y == w)&base.B2i32(x <= w) != 0 {
		goto c
	}
	if 0 < x {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = aa + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k < ab {
		v = k
		goto g
	}
a:
	m.G0 = b + 16
	return
f:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n < A {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == B {
		goto h
	}
i:
	e = Fn25405(m, 72)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if e != 0 {
		goto j
	}
k:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(L+r<<2))) = e
	i = e
d:
	if i != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < N {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto a
h:
	if c == 8 {
		goto l
	}
	d = c << 1
m:
	if d <= 0 {
		i = f
		goto d
	}
	g = Fn25405(m, d<<2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if g == 0 {
		i = f
		goto d
	}
	if c <= 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c < o {
		goto n
	}
	h = o
o:
	if h < d {
		goto p
	}
	p = d
q:
	q = p << 2
	if q == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, g, D, q)
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if E != 0 {
		goto r
	}
s:
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	goto i
l:
	d = 32
	goto m
b:
	return
n:
	h = c
	goto o
p:
	p = h
	goto q
r:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn25407(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto s
j:
	J = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	Fn23428(m, e+8, l1, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto k
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto a
}
func Fn24347(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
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
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[181])))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[182])))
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
	B = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[183])))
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
func Fn24422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var V, b, j, W, X, Y, Z, aa, x, y, z, A, k, ab, B, l int32
	var C, d, ac, ad, D, f, g, ae, c, n, af, E, ag, ah, F, ai int32
	var o, G, aj, ak, al, am, an, p, ao, h, H, I, ap, aq, ar, q int32
	var r, s, t, as, J, K, L, N, O, u, v, at, P, Q, e, R int32
	var au, av, aw, ax, S, w, ay, i, T, U, az, aA, aB, aC, aD int32
	_, _ = aq, aA
	V = m.G0
	b = V - 80
	m.G0 = b
	if l2 < 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	if j == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y <= l2 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	switch aa {
	case 0:
		l = 9355702
		goto d
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = b + 80
	return
c:
	aC = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	Fn26629(m, l0)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		goto e
	}
a:
	return
f:
	d = Fn26638(m, b+16, C, -1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if D < 0 {
		goto i
	}
	f = D >> 5
j:
	g = Fn26651(m, d, f+1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if 0 <= f {
		goto k
	}
l:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+16))
	aw = m.T0[av].(func(*base.Module, int32, int32) int32)(m, R, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	S = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	w = *(*int32)(unsafe.Add(a, uint32(b+S)))
	if w == 0 {
		goto m
	}
	i = Fn26892(m, w)
	a = m.M
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if i <= 1023 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	U = T | -32
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
p:
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	aA = Fn26647(m, d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto e
d:
	C = l
	goto f
g:
	l = l3 + 19
	goto d
h:
	x = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y != 0 {
		l = y
		goto d
	}
	z = 9355702
	A = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if A != 0 {
		goto q
	}
	k = z
r:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ab == 64 {
		goto s
	}
	B = k
t:
	C = B
	goto f
q:
	k = A
	goto r
s:
	B = z
	goto t
i:
	f = ad
	goto j
k:
	c = f
u:
	n = c << 1
	af = 0
	*(*uint16)(unsafe.Add(a, uint32(g+n))) = uint16(af)
	E = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	F = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, E, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if F < 0 {
		goto v
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, G, F, l2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	an = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	p = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if p == 0 {
		goto w
	}
	h = Fn26892(m, p)
	a = m.M
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if h <= 1023 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	I = H | -32
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 1
z:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = Fn26647(m, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto e
b:
	if 0 <= e {
		c = e
		goto u
	}
	goto l
A:
	q = n + (g - 4)
	r = c
	s = n + (g - 2)
	t = c + 1
B:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if as == 95 {
		goto C
	}
	J = 2
	K = 1
	L = t - K
	if 3 <= L {
		q = q - J
		r = r - K
		s = s - J
		t = L
		goto B
	}
	e = o
	goto b
v:
	if c != 0 {
		goto D
	}
	o = -1
E:
	if 2 <= uint32(c) {
		goto A
	}
	e = o
	goto b
D:
	o = 0
	goto E
w:
	ao = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ao)
	goto z
x:
	I = H&31 | h<<5
	goto y
C:
	N = t - 2
	if 0 < N {
		goto F
	}
	O = N
G:
	u = q
	v = r
H:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if at != 95 {
		goto I
	}
	P = 1
	Q = v - P
	if P < Q {
		u = u - 2
		v = Q
		goto H
	}
	e = O - 1
	goto b
F:
	O = 1
	goto G
I:
	e = v - 1
	goto b
m:
	ay = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ay)
	goto p
n:
	U = T&31 | i<<5
	goto o
}
func Fn24460(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var E, Z, e, s, F, aa, ab, ac, h, ad, ae, i, t, j, u, af int32
	var ag, ah, b, G, v, H, ai, aj, ak, c, I, al, am, an, d, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, J, ay, w, K, L, N, x int32
	var y, az, aA, aB, k, O, f, l, P, z, aC, aD, aE, n, g, o int32
	var aF, aG, Q, R, p, q, S, aH, aI, aJ, aK, aL, aM, A int32
	var B, r, T, U, V, W, X, aN, C, Y, D float64
	E = 0
	Z = m.G0
	e = Z - 16
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if s == E {
		goto a
	}
	F = 0
	aa = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aa <= F {
		h = F
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+0)))
	h = ac
k:
	B = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_gt(B, l1) == 0 {
		goto l
	}
m:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Q = ad
	Y = B
	R = ae
n:
	p = Q
	q = R
	D = Y
	S = 1
o:
	aH = *(*int32)(unsafe.Add(a, uint32(q)+68))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+68))
	if aH != aI {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+72))
	aK = *(*int32)(unsafe.Add(a, uint32(p)+72))
	if aJ != aK {
		goto d
	}
	if S == 0 {
		goto a
	}
	aL = Fn24460(m, l0, D, 0, l3, l4, l5)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	A = aL
e:
	m.G0 = e + 16
	return A
a:
	A = 0
	goto e
f:
	i = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	j = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = j - 1
	if u < i {
		b = i
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if af <= u {
		b = i
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+u<<2)))
	b = ah
g:
	r = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_eq(r, l1) != 0 {
		goto p
	}
	G = i
q:
	if G != 0 {
		o = b
		C = r
		goto h
	}
	if base.F64_ge(l1, r) != 0 {
		goto r
	}
	if j < 3 {
		o = b
		C = r
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	x = j - 2
	y = 0
	if x < y {
		k = y
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if az <= x {
		k = y
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+x<<2)))
	k = aB
i:
	W = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(W, l1) != 0 {
		g = b
		goto b
	}
	O = base.B2i32(l2 == 0)
	if O&base.F64_eq(l1, W) != 0 {
		g = b
		goto b
	}
	f = j - 3
	l = k
s:
	if f+1 < 2 {
		g = l
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	z = 0
	if f < z {
		n = z
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if aC <= f {
		n = z
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(P)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+f<<2)))
	n = aE
j:
	X = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(X, l1) != 0 {
		g = l
		goto b
	}
	if O&base.F64_eq(l1, X) == 0 {
		f = f - 1
		l = n
		goto s
	}
	g = l
b:
	aN = *(*float64)(unsafe.Add(a, uint32(g)))
	o = g
	C = aN
h:
	aF = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Q = aF
	Y = C
	R = aG
	goto n
l:
	if l2 == 0 {
		goto f
	}
	if base.F64_ne(l1, B) != 0 {
		goto f
	}
	goto m
p:
	G = l2
	goto q
r:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if v == 0 {
		goto a
	}
	H = 0
	ai = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ai <= H {
		c = H
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+0)))
	c = ak
t:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	al = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if al <= 1 {
		d = 0
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(I)+12))
	an = *(*int32)(unsafe.Add(a, uint32(am+4)))
	d = an
u:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+68))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+72))
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+36))
	as = m.T0[ar].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, c, l1, ao, ap, l2, e+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+68))
	av = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+36))
	J = m.T0[ax].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, d, l1, au, av, l2, e)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	if as|J == 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(a, uint32(e)+8))
	U = *(*float64)(unsafe.Add(a, uint32(e)))
	w = base.B2i32(J == 0) | base.F64_lt(T, U)
	if w != 0 {
		goto v
	}
	K = d
w:
	if w != 0 {
		goto x
	}
	V = U
y:
	if w != 0 {
		goto z
	}
	L = c
A:
	p = K
	q = L
	D = V
	S = E
	goto o
c:
	return 0
v:
	K = c
	goto w
x:
	V = T
	goto y
z:
	L = d
	goto A
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = q
	*(*float64)(unsafe.Add(a, uint32(l3))) = D
	*(*int32)(unsafe.Add(a, uint32(l5))) = p
	A = 1
	goto e
}
func Fn25064(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, w, x, y, f, p, i, z, A, B, q, k, C, g, j, d int32
	var b, r, D, l, s, E, F, G, t, u, n, H, c, e, I, v int32
	var h int32
	o = int32(*(*int8)(unsafe.Add(a, uint32(l0)+472)))
	if 0 < o {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if o == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = f
	if f == i {
		k = f
		goto c
	}
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+472)) = uint8(B)
	q = 1
f:
	if f != y {
		u = f
		n = f + 2
		goto g
	}
	if q != 0 {
		k = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = i
	k = i
c:
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+472)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = p
	g = k
	j = p
h:
	if g == j {
		h = -1
		goto a
	}
	d = g + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = d
	b = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(b) < 192 {
		goto i
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>5))+uint32(_consts[184]))))
	if r == 0 {
		c = b
		e = d
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[185])))
	if int32(uint32(D)>>(uint(b)%32))&1 == 0 {
		c = b
		e = d
		goto b
	}
	if b&65281 != 3841 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = g
	F = Fn25062(m, l0, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto l
	}
	if F == 0 {
		h = -1
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	u = t
	n = t + 2
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = n
	H = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	c = H
	e = n
b:
	if c&64512 != 55296 {
		h = c
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if e == I {
		h = c
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if v&64512 != 56320 {
		h = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = e + 2
	return c<<10 + v - 56613888
a:
	return h
i:
	if b != 0 {
		c = b
		e = d
		goto b
	}
	if j != 0 {
		h = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+400)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = g
	h = -1
	goto a
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	g = x
	j = w
	goto h
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	q = base.B2i32(z == A)
	goto f
j:
	if d == j {
		c = b
		e = d
		goto b
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if uint32(l) < 768 {
		c = b
		e = d
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>5))+uint32(_consts[186]))))
	if s == 0 {
		c = b
		e = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[187])))
	if int32(uint32(E)>>(uint(l)%32))&1 == 0 {
		c = b
		e = d
		goto b
	}
	goto k
l:
	return 0
}
func Fn25477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, e, x, o, p, y, z, q, A, B, C, D, E, F, G, r int32
	var h, H, I, d, J, K, L, f, c, b, N, g, j, O, s, k int32
	var t, u, P, Q, R, S, T, U, v, V, W, X, l, Y, Z, n int32
	var aa, i, ab, ac, ad int32
	w = m.G0
	e = w - 16
	m.G0 = e
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < x {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto h
	}
	q = o
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(A)
	B = Fn26377(m, q, l1, e+15)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if D == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E + 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	r = G + B*12
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	if l2 <= 0 {
		goto k
	}
	if h != 0 {
		f = h
		goto c
	}
l:
	d = Fn25532(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if d != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	if d != 0 {
		i = d
		goto d
	}
a:
	m.G0 = e + 16
	return
h:
	if l2 <= 0 {
		goto a
	}
	p = Fn26366(m, 17493, 17494, 15599, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < z {
		goto a
	}
	q = p
	goto i
b:
	return
d:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	m.T0[ac].(func(*base.Module, int32))(m, i)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto a
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c == N {
		goto o
	}
	v = c
p:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn26384(m, V, f, v, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < X {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	n = Z + l*12
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(n))) = f
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	if 999 < uint32(l2) {
		goto a
	}
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aa)
	goto a
j:
	if 0 < l2 {
		goto l
	}
	goto a
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn26385(m, H, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if h != 0 {
		i = h
		goto d
	}
	goto a
m:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if K != 0 {
		f = d
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if L == 0 {
		f = d
		goto c
	}
	goto n
e:
	i = f
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto e
o:
	if c < 50 {
		goto r
	}
	g = c << 2
s:
	j = Fn25405(m, g*12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if j == 0 {
		goto q
	}
	if c <= 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c < s {
		goto t
	}
	k = s
u:
	if k < g {
		goto v
	}
	t = g
w:
	u = t * 12
	if u == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryCopy(m, j, P, u)
f:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Q != 0 {
		goto x
	}
g:
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = U
	goto p
r:
	g = 100
	goto s
t:
	k = c
	goto u
v:
	t = k
	goto w
x:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn25407(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto g
	goto g
}
func Fn26039(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[189]))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+v<<1)+uint32(_consts[188]))))
	c = l0&31 + w<<2
b:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[188]))))
	if d&8 == 0 {
		goto g
	}
	i = int32(uint32(d)>>3) & 8190
	j = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[190]))))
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
	t = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[188]))))
	c = l0&31 + t<<2
	goto b
f:
	if uint32(l0) < 56320 {
		goto j
	}
	h = 0
k:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+h)+uint32(_consts[188]))))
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
	f = i + 24075186
	if b&16 != 0 {
		goto l
	}
	k = 0
m:
	if k == 0 {
		goto n
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b&15)+uint32(_consts[191]))))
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
	r = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(q)%32))^int64(int32(-1)))&b)+uint32(_consts[191]))))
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
func Fn26505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var G, k, b, H, I, J, K, as, l, L, N, O, c, d, n, P int32
	var o, Q, p, at, R, q, au, S, T, r, s, e, f, g, t, u int32
	var h, v, U, V, W, X, Y, w, av, Z, aa, ab, i, ac, ad, ae int32
	var x, af, j, y, ag, ah, z, A, ai, aj, ak, al, B, C, D, E int32
	var aw, ax, am, an, F, ay, ao, ap, aq, ar, az int32
	G = 0
	k = l1 - 1
	b = k & 65535
	if b == G {
		r = l3
		s = 0
	} else {
		if k&1 == 0 {
			l = l3
			L = k
			N = b
		} else {
			H = 1
			I = b << (uint(H) % 32)
			J = int32(*(*uint16)(unsafe.Add(a, uint32(l0+I))))
			K = base.I32_div_u_s(l3, J)
			as = l3 - K*J
			*(*uint16)(unsafe.Add(a, uint32(l4+I))) = uint16(as)
			l = K
			L = l1 - 2
			N = b - H
		}
		if l1 == 2 {
			r = l
			s = b
		} else {
			O = N<<1 - 2
			c = l0 + O
			d = O + l4
			n = l
			P = L
			for {
				o = 2
				Q = int32(*(*uint16)(unsafe.Add(a, uint32(c+o))))
				p = base.I32_div_u_s(n, Q)
				at = n - p*Q
				*(*uint16)(unsafe.Add(a, uint32(d+o))) = uint16(at)
				R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
				q = base.I32_div_u_s(p, R)
				au = p - q*R
				*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(au)
				S = 4
				T = P - o
				if T&65535 != 0 {
					c = c - S
					d = d - S
					n = q
					P = T
					continue
				}
				break
				break
			}
			r = q
			s = b
		}
	}
	*(*uint16)(unsafe.Add(a, uint32(l4))) = uint16(r)
	e = l2
	f = l5
	g = l6
	t = l7
	u = l8
	h = 0
	v = G
	for {
		if f != 0 {
			*(*int32)(unsafe.Add(a, uint32(f))) = e
			U = f + 4
		} else {
			U = 0
		}
		V = h << 1
		W = l4 + V
		X = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
		if X != 0 {
			Y = X
			w = e
			for {
				av = Fn27955(m, w)
				a = m.M
				Z = 1
				aa = av + w + Z
				ab = Y - Z
				if ab&65535 != 0 {
					Y = ab
					w = aa
					continue
				}
				break
				break
			}
			i = aa
		} else {
			i = e
		}
		if g != 0 {
			*(*int32)(unsafe.Add(a, uint32(g))) = i
			ac = g + 4
		} else {
			ac = 0
		}
		ad = i + 1
		ae = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
		if ae == 0 {
			B = ad
			C = t
			D = u
			E = v
		} else {
			x = ad
			af = ae
			j = t
			y = u
			ag = v
			for {
				if y&65535 != 0 {
					*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(af)
					ah = 1
					z = j + ah
					A = y - ah
				} else {
					z = j
					A = 0
				}
				ai = 1
				aj = ag + ai
				ak = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
				al = x + ai
				if ak != 0 {
					x = al
					af = ak
					j = z
					y = A
					ag = aj
					continue
				}
				break
				break
			}
			B = al
			C = z
			D = A
			E = aj
		}
		if h != s {
			aw = int32(*(*uint16)(unsafe.Add(a, uint32(l0+V))))
			ax = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
			am = aw + (ax ^ -1)
			if am&65535 != 0 {
				an = am
				F = B
				for {
					ay = Fn27955(m, F)
					a = m.M
					ao = 1
					ap = ay + F + ao
					aq = an - ao
					if aq&65535 != 0 {
						an = aq
						F = ap
						continue
					}
					break
					break
				}
				ar = ap
			} else {
				ar = B
			}
			e = ar
			f = U
			g = ac
			t = C
			u = D
			h = h + 1
			v = E
			continue
		}
		break
		break
	}
	if D&65535 != 0 {
		az = 0
		*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(az)
	} else {
	}
	return E & 65535
}
func Fn26631(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, o, e, E, p, f, d, F, q, g, G, r, h, s, t int32
	var i, j, u, v, w, b, x, c, y, k, z, l, A, H, B, C int32
	var I, J, K, L int32
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	if l2 <= n {
		goto d
	}
	if l2 < l1 {
		goto e
	}
	d = l2
f:
	if uint32(d) <= 29 {
		goto g
	}
	if 2147483637 < uint32(d) {
		goto a
	}
	q = (d<<1 + 20) & -16
	g = Fn25405(m, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	r = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	h = 4
	s = g + h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32(q-h) >> (uint(r) % 32))
	t = s
	i = h
h:
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(i)
	if i&2 != 0 {
		goto i
	}
	j = t
j:
	u = 7
	v = l2 & u
	w = 0
	if uint32(u) <= uint32(l2-1) {
		goto k
	}
	z = w
l:
	l = j + z<<1
	A = v
m:
	H = 0
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(H)
	B = A - 1
	if B != 0 {
		l = l + 2
		A = B
		goto m
	}
n:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if uint32(l2) <= 1023 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	J = C | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(J)
	return l0
a:
	L = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(L)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	return l0
c:
	K = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(K)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	return l0
d:
	if l1 <= 29 {
		goto p
	}
	if 2147483637 < uint32(l1) {
		goto c
	}
	o = (l1<<1 + 20) & -16
	e = Fn25405(m, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if e == 0 {
		goto c
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	f = 4
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e + f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32(o-f) >> (uint(p) % 32))
	return l0
p:
	D = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(D)
	return l0
b:
	return 0
e:
	d = l1
	goto f
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = F
	i = 2
	goto h
i:
	j = l0 + 6
	goto j
k:
	b = j
	x = w
q:
	c = 0
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(c)
	y = 8
	*(*uint16)(unsafe.Add(a, uint32(b+y))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+4))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+2))) = uint16(c)
	k = x + y
	if l2&2147483640 != k {
		b = b + 16
		x = k
		goto q
	}
	if v == 0 {
		goto n
	}
	z = k
	goto l
o:
	I = C&31 | l2<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(I)
	return l0
}
func Fn26833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, z, e, A, f, k, l, n, s, t, o, u, B, v, C, D int32
	var g, p, w, E, F, b, h, q, x, G, H, I, J, K, r, L int32
	var i, j, N, O, y, c int32
	d = 0
	z = m.G0
	e = z - 16
	m.G0 = e
	A = *(*int32)(unsafe.Add(a, uint32(l4)))
	if d < A {
		c = d
		goto a
	}
	if l2 == 0 {
		goto d
	}
	if 0 <= l3 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	c = d
a:
	m.G0 = e + 16
	return c
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 0 {
		c = d
		goto a
	}
	if l3 < f {
		goto e
	}
	if 0 < f {
		goto f
	}
g:
	c = f
	goto a
d:
	if l3 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	c = d
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 15
	c = f
	goto a
f:
	k = l2
	l = 0
	n = d
	s = f
h:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t != 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C+n)))
	g = D
j:
	if g&-268435456 == 1610612736 {
		goto k
	}
	if 268435455 < uint32(g) {
		goto l
	}
	if g != 0 {
		goto m
	}
	r = 24325648
n:
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	i = r + 4
	j = L
b:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	Fn26639(m, k, 1, e+12, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	y = s - 1
	if y != 0 {
		k = k - -64
		l = l + 2
		n = n + 4
		s = y
		goto h
	}
	goto g
i:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l+t))))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if u <= o {
		goto p
	}
	v = o
q:
	g = v | 1610612736
	goto j
p:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = B + (o - u)
	goto q
k:
	p = g & 268435455
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p < w {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = F + (p-w)<<1
s:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if h&64512 != 56320 {
		goto t
	}
	if uint32(h) <= 57326 {
		goto u
	}
	if uint32(h) <= 57342 {
		goto v
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	i = b + 6
	j = I | J<<16
	goto b
r:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b = E + p<<1
	goto s
t:
	q = 0
w:
	x = q + 2
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b+q))))
	if G != 0 {
		q = x
		goto w
	}
	i = b
	j = (x - 2) >> 1
	goto b
u:
	i = b + 2
	j = h & 1023
	goto b
v:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	i = b + 4
	j = H | h<<16 + 537985024
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 17
	c = 0
	goto a
m:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = K + g<<2
	goto n
o:
	return 0
}
func Fn27003(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	p = Fn25406(m, H, e<<2)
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
func Fn27311(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var b, Q, c, f, w, x, y, z, A, g, j, k, e, B, C, l int32
	var R, D, n, S, E, o, T, F, d, h, p, q, r, G, H, s int32
	var I, U, J, V, W, K, X int32
	var L, i, t, N, u, O, v, P int64
	b = 0
	Q = m.G0
	c = Q - 80
	m.G0 = c
	f = 8770888
	switch l1 - 88 {
	case 0:
		goto j
	default:
	case 12, 17:
		goto k
	case 23:
		g = f
		j = b
		k = b
		e = b
		goto c
	case 29:
		goto l
	case 32:
		goto m
	}
d:
	m.G0 = c + 80
	return
a:
	p = 0
	q = l6 - d
	if p < q {
		goto n
	}
	r = p
o:
	G = l4 - (d + r)
	H = 0
	if H < G {
		goto p
	}
	s = H
q:
	if l3 != 0 {
		goto r
	}
	I = s
s:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	Fn27313(m, l5, h, c+12, l8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	J = 0
	if J < q {
		goto t
	}
e:
	Fn27310(m, J-d+c+80, d, l8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= K {
		goto d
	}
	Fn27312(m, 32, 0-K, l8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto d
u:
	if k == 0 {
		goto v
	}
	v = l0
	o = b
w:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.I32_wrap_i64(v)&15))))
	*(*uint8)(unsafe.Add(a, uint32(o+(c+79)))) = uint8(T)
	F = o - 1
	P = int64(uint64(v) >> 4)
	if P != 0 {
		v = P
		o = F
		goto w
	}
	d = 0 - F
	h = e
	goto a
f:
	i = L
	l = b
x:
	t = 10
	N = base.I64_div_u_s(i, t)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(B+base.I32_wrap_i64(i-N*t)))))
	*(*uint8)(unsafe.Add(a, uint32(c+79+l))) = uint8(R)
	D = l - 1
	if base.B2i32(uint64(i) < uint64(t)) == 0 {
		i = N
		l = D
		goto x
	}
	d = 0 - D
	h = C
	goto a
c:
	if l6 != 0 {
		goto g
	}
	if l0 != 0 {
		goto g
	}
	if l7 != 0 {
		d = b
		h = e
		goto a
	}
g:
	if j == 0 {
		goto u
	}
	L = l0
	B = g
	C = e
	goto f
h:
	g = y
	j = A
	k = z
	e = b
	goto c
i:
	y = x
	z = 1
	A = 0
	goto h
l:
	y = f
	z = b
	A = 1
	goto h
k:
	if 0 <= l0 {
		goto y
	}
	L = 0 - l0
	B = f
	C = 45
	goto f
j:
	x = 9100123
	goto i
m:
	x = f
	goto i
y:
	if l2 != 0 {
		goto z
	}
	w = 0
A:
	g = f
	j = 1
	k = b
	e = w
	goto c
z:
	w = 43
	goto A
v:
	u = l0
	n = b
B:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.I32_wrap_i64(u)&7))))
	*(*uint8)(unsafe.Add(a, uint32(n+(c+79)))) = uint8(S)
	E = n - 1
	O = int64(uint64(u) >> 3)
	if O != 0 {
		u = O
		n = E
		goto B
	}
	d = 0 - E
	h = e
	goto a
n:
	r = q
	goto o
p:
	s = G
	goto q
r:
	I = p - s
	goto s
b:
	return
t:
	Fn27312(m, 48, r, l8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn27476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.M
	var d, c, f, a, u, o, A, v, B, C, D, E, F, G, j, H int32
	var ah, I, k, i, p, J, w, K, L, N, O, P, Q, ai, R, S int32
	var T, U, aj, V, W, X, Y, Z, x, y, aa, ab, z, l, n, q int32
	var r, ac, g, e, h, ad, ae, af, ag, s, t int32
	d = 0
	if l3 != 0 {
		goto f
	}
	ad = 0
	if l6 == ad {
		s = d
		t = ad
		goto b
	}
	ae = d
	af = d
	ag = d
g:
	*(*int32)(unsafe.Add(b, uint32(l6))) = l2 + ae
	s = af
	t = ag
b:
	if l5 != 0 {
		goto h
	}
i:
	return t
f:
	c = d
	f = d
	a = d
	u = d
j:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l2+c))))
	A = 255
	v = (o&223 - 55) & A
	B = 65526
	C = 8
	D = int32(uint32(v+B^(v+65520)) >> (uint(C) % 32))
	E = o ^ 48
	F = int32(uint32(E+B) >> (uint(C) % 32))
	if (D|F)&A == 0 {
		goto k
	}
	if uint32(l1) <= uint32(a) {
		X = c
		Y = f
		goto d
	}
	U = v&D | F&E
	if f&255 == 0 {
		V = c
		W = U
		goto e
	}
	aj = U | u
	*(*uint8)(unsafe.Add(b, uint32(l0+a))) = uint8(aj)
	Z = c
	x = f ^ -1
	y = a + 1
	aa = u
l:
	ab = 1
	z = Z + ab
	if uint32(z) < uint32(l3) {
		c = z
		f = x
		a = y
		u = aa
		goto j
	}
	l = z
	n = ab
	q = x
	r = y
c:
	if q&255 != 0 {
		goto m
	}
	if n != 0 {
		goto n
	}
	ac = 0
o:
	g = l
	e = ac
	h = n - 1
a:
	if l6 != 0 {
		ae = g
		af = e
		ag = h
		goto g
	}
	if l3 == g {
		s = e
		t = h
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[104])) = 28
	s = e
	t = -1
	goto b
d:
	*(*int32)(unsafe.Add(b, _consts[104])) = 68
	l = X
	n = 0
	q = Y
	r = a
	goto c
p:
	X = i
	Y = 0
	goto d
e:
	Z = V
	x = 255
	y = a
	aa = W << 4
	goto l
q:
	if uint32(l1) <= uint32(a) {
		goto p
	}
	V = i
	W = w&N | O&P
	goto e
k:
	G = 1
	if l4 == 0 {
		l = c
		n = G
		q = f
		r = a
		goto c
	}
	if f&255 != 0 {
		l = c
		n = G
		q = f
		r = a
		goto c
	}
	j = 0
	H = Fn27947(m, l4, o)
	b = m.M
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if ah == o&255 {
		goto r
	}
	I = j
s:
	if I == 0 {
		g = c
		e = a
		h = j
		goto a
	}
	k = c + 1
	if uint32(l3) <= uint32(k) {
		goto t
	}
	i = k
u:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l2+i))))
	J = 255
	w = (p&223 - 55) & J
	K = 65526
	L = 8
	N = int32(uint32(w+K^(w+65520)) >> (uint(L) % 32))
	O = p ^ 48
	P = int32(uint32(O+K) >> (uint(L) % 32))
	if (N|P)&J != 0 {
		goto q
	}
	Q = Fn27947(m, l4, p)
	b = m.M
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if ai == p&255 {
		goto v
	}
	R = 0
w:
	if R == 0 {
		g = i
		e = a
		h = j
		goto a
	}
	S = i + 1
	if uint32(S) < uint32(l3) {
		i = S
		goto u
	}
	if uint32(k) < uint32(l3) {
		goto x
	}
	T = k
y:
	g = T
	e = a
	h = j
	goto a
r:
	I = H
	goto s
t:
	g = k
	e = a
	h = j
	goto a
v:
	R = Q
	goto w
x:
	T = l3
	goto y
m:
	*(*int32)(unsafe.Add(b, _consts[104])) = 28
	g = l - 1
	e = 0
	h = -1
	goto a
n:
	ac = r
	goto o
h:
	*(*int32)(unsafe.Add(b, uint32(l5))) = s
	goto i
}
func Fn27777(m *base.Module, l0 int32) int32 {
	a := m.M
	var Y, a7, D, Z, aa, a8, s, ab, E, ac, a9, F, ba, G, ad, e int32
	var bb, bc, t, b, ae, bd, af, u, ag, be, bf, ah, ai, H, bg, aj int32
	var ak, bh, al, bi, am, an, ao, I, ap, J, i, p, K, f, aq, bj int32
	var bk, ar, bl, bm, as, bn, L, at, g, bo, bp, v, c, au, bq, av int32
	var w, aw, br, bs, ax, ay, N, bt, az, aA, bu, aB, bv, aC, aD, aE int32
	var O, aF, P, j, q, Q, x, aG, aH, bw, bx, R, S, by, bz, k int32
	var aI, aJ, aK, aL, bA, y, bB, aM, bC, bD, bE, aN, bF, aO, bG, z int32
	var aP, aQ, A, aR, bH, bI, l, aS, bJ, T, aT, h, bK, bL, B, d int32
	var aU, bM, aV, C, aW, bN, bO, aX, aY, U, bP, aZ, a0, bQ, a1, bR int32
	var a2, a3, a4, V, a5, W, n, r, X, o, a6 int32
	Y = 0
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a7&15 == Y {
		goto u
	}
v:
	a8 = m.G0
	s = a8 - 16
	m.G0 = s
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ab&15 == 0 {
		goto w
	}
	F = ab
x:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ba&15 == 0 {
		goto y
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = 25709512
	bc = *(*int32)(unsafe.Add(a, _consts[192]))
	if bc != bb {
		goto z
	}
A:
	t = *(*int32)(unsafe.Add(a, _consts[193]))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = b & 1073741823
	if t != ae {
		goto k
	}
	if e&8 == 0 {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 <= bd {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	al = b & 1073741824
B:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bi == 0 {
		an = al
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[194])) = 0
	if e&4 != 0 {
		goto C
	}
	am = 10
D:
	p = am
e:
	K = p
E:
	if K != 10 {
		o = K
		goto d
	}
	f = l0 + 4
	aq = -100
F:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if bj == 0 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bk != 0 {
		goto f
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ar
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if bl == ar {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bm != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	as = aq + 2
	if as != 0 {
		aq = as
		goto F
	}
f:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bn&15 == 0 {
		goto G
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	bo = 25709512
	bp = *(*int32)(unsafe.Add(a, _consts[192]))
	if bp != bo {
		goto H
	}
I:
	v = *(*int32)(unsafe.Add(a, _consts[193]))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	au = c & 1073741823
	if v != au {
		goto n
	}
	if g&8 == 0 {
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 <= bq {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	aB = c & 1073741824
J:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bv == 0 {
		aD = aB
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[194])) = 0
	if g&4 != 0 {
		goto K
	}
	aC = 10
L:
	q = aC
g:
	Q = q
M:
	if Q != 10 {
		o = Q
		goto d
	}
N:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = x & 1073741823
	aH = 0
	if aG|base.B2i32(x != aH)&base.B2i32(F&4 == 0) == aH {
		goto i
	}
	if F&3 != 2 {
		goto j
	}
	bw = 25709512
	bx = *(*int32)(unsafe.Add(a, _consts[192]))
	if bx != bw {
		goto O
	}
P:
	bz = *(*int32)(unsafe.Add(a, _consts[193]))
	if aG != bz {
		goto j
	}
	o = 16
d:
	m.G0 = s + 16
	a6 = o
Q:
	return a6
u:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if D != 0 {
		goto R
	}
	Z = 10
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	aa = 0
	if D == aa {
		a6 = aa
		goto Q
	}
	goto v
R:
	Z = D
	goto S
w:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if E != 0 {
		goto T
	}
	ac = 10
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac
	if E == 0 {
		o = Y
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = a9
	goto x
T:
	ac = E
	goto U
y:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if G != 0 {
		goto V
	}
	ad = 10
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ad
	K = G & 10
	goto E
V:
	ad = G
	goto W
z:
	Fn27768(m)
	a = m.M
	goto A
a:
	p = i
	goto e
m:
	ao = 25709584
	I = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ao
	ap = l0 + 16
	if I != ao {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, _consts[195])) = ap
	J = 0
	*(*int32)(unsafe.Add(a, _consts[194])) = J
	if an == J {
		i = J
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	i = 62
	goto a
k:
	u = 10
	if ae != 0 {
		i = u
		goto a
	}
	if e&4 != 0 {
		goto Z
	}
	ag = b
aa:
	if ag != 0 {
		i = u
		goto a
	}
	if e&128 != 0 {
		goto ab
	}
	ai = t
ac:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bg = base.B2i32(H == b)
	if H == b {
		goto ad
	}
	aj = H
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aj
	if bg == 0 {
		goto af
	}
	if e&8 == 0 {
		an = b
		goto m
	}
	al = b
	goto B
l:
	if e&3 != 1 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 2147483646 < uint32(af) {
		p = 6
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = af + 1
	p = 0
	goto e
Z:
	ag = 0
	goto aa
ab:
	be = *(*int32)(unsafe.Add(a, _consts[196]))
	if be == 0 {
		goto ag
	}
ah:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, _consts[194])) = l0 + 16
	if bf != 0 {
		goto ai
	}
	ah = t
aj:
	ai = ah
	goto ac
ag:
	*(*int32)(unsafe.Add(a, _consts[196])) = -12
	goto ah
ai:
	ah = t | -2147483648
	goto aj
ad:
	aj = ai | b&1073741824
	goto ae
af:
	*(*int32)(unsafe.Add(a, _consts[194])) = 0
	ak = 12
	if e&ak != ak {
		i = u
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bh == 0 {
		i = u
		goto a
	}
	p = 56
	goto e
C:
	am = 56
	goto D
X:
	*(*int32)(unsafe.Add(a, uint32(I-4))) = ap
	goto Y
G:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if L != 0 {
		goto ak
	}
	at = 10
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = at
	Q = L & 10
	goto M
ak:
	at = L
	goto al
H:
	Fn27768(m)
	a = m.M
	goto I
b:
	q = j
	goto g
p:
	aE = 25709584
	O = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aE
	aF = l0 + 16
	if O != aE {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, _consts[195])) = aF
	P = 0
	*(*int32)(unsafe.Add(a, _consts[194])) = P
	if aD == P {
		j = P
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	j = 62
	goto b
n:
	w = 10
	if au != 0 {
		j = w
		goto b
	}
	if g&4 != 0 {
		goto ao
	}
	aw = c
ap:
	if aw != 0 {
		j = w
		goto b
	}
	if g&128 != 0 {
		goto aq
	}
	ay = v
ar:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bt = base.B2i32(N == c)
	if N == c {
		goto as
	}
	az = N
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = az
	if bt == 0 {
		goto au
	}
	if g&8 == 0 {
		aD = c
		goto p
	}
	aB = c
	goto J
o:
	if g&3 != 1 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 2147483646 < uint32(av) {
		q = 6
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = av + 1
	q = 0
	goto g
ao:
	aw = 0
	goto ap
aq:
	br = *(*int32)(unsafe.Add(a, _consts[196]))
	if br == 0 {
		goto av
	}
aw:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, _consts[194])) = l0 + 16
	if bs != 0 {
		goto ax
	}
	ax = v
ay:
	ay = ax
	goto ar
av:
	*(*int32)(unsafe.Add(a, _consts[196])) = -12
	goto aw
ax:
	ax = v | -2147483648
	goto ay
as:
	az = ay | c&1073741824
	goto at
au:
	*(*int32)(unsafe.Add(a, _consts[194])) = 0
	aA = 12
	if g&aA != aA {
		j = w
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bu == 0 {
		j = w
		goto b
	}
	q = 56
	goto g
K:
	aC = 56
	goto L
am:
	*(*int32)(unsafe.Add(a, uint32(O-4))) = aF
	goto an
az:
	o = X
	goto d
i:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bJ&15 == 0 {
		goto aA
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	bK = 25709512
	bL = *(*int32)(unsafe.Add(a, _consts[192]))
	if bL != bK {
		goto aB
	}
aC:
	B = *(*int32)(unsafe.Add(a, _consts[193]))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aU = d & 1073741823
	if B != aU {
		goto q
	}
	if h&8 == 0 {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 <= bM {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	a1 = d & 1073741824
aD:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bR == 0 {
		a3 = a1
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[194])) = 0
	if h&4 != 0 {
		goto aE
	}
	a2 = 10
aF:
	r = a2
h:
	X = r
aG:
	if X == 10 {
		goto N
	}
	goto az
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == k {
		goto aH
	}
	aI = k
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aI
	if k != k {
		goto j
	}
	aJ = x | -2147483648
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if aK == x {
		goto aJ
	}
	aL = aK
aK:
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	bA = m.G0
	y = bA - 16
	m.G0 = y
	bB = 1
	aM = y + 12
	bC = 25709512
	bD = *(*int32)(unsafe.Add(a, _consts[192]))
	if bD != bC {
		goto aL
	}
aM:
	if aM != 0 {
		goto aN
	}
aO:
	*(*uint8)(unsafe.Add(a, _consts[197])) = uint8(bB)
	aN = 0
	bF = m.G0
	aO = bF - 16
	m.G0 = aO
	if aN|f&3 != 0 {
		z = -28
		goto t
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aJ != bG {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	R = 25709512
	*(*int32)(unsafe.Add(a, _consts[192])) = R
	*(*int32)(unsafe.Add(a, _consts[198])) = 0
	S = 8388608
	*(*int32)(unsafe.Add(a, _consts[199])) = S
	*(*int32)(unsafe.Add(a, _consts[200])) = S
	by = *(*int32)(unsafe.Add(a, _consts[201]))
	*(*int32)(unsafe.Add(a, _consts[202])) = by
	*(*int32)(unsafe.Add(a, _consts[203])) = S
	*(*int32)(unsafe.Add(a, _consts[204])) = R
	*(*int32)(unsafe.Add(a, _consts[205])) = R
	goto P
aH:
	aI = k + 1
	goto aI
aJ:
	aL = aJ
	goto aK
aL:
	Fn27768(m)
	a = m.M
	goto aM
aN:
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[197])))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bE
	goto aO
aQ:
	aP = aN - z
	if z&-17 == -27 {
		goto aR
	}
	aQ = 0
aS:
	if z != -73 {
		goto aT
	}
	A = aP
aU:
	aR = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if uint32(aR) <= 2 {
		goto aV
	}
aW:
	m.G0 = y + 16
aX:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == l {
		goto aY
	}
	aS = l
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aS
	if l != l {
		goto aX
	}
	if A == 27 {
		goto i
	}
	if A != 0 {
		o = A
		goto d
	}
	goto i
t:
	m.G0 = aO + 16
	goto aQ
aP:
	z = -6
	goto t
aR:
	aQ = aP
	goto aS
aT:
	A = aQ
	goto aU
aV:
	bH = 25709512
	bI = *(*int32)(unsafe.Add(a, _consts[192]))
	if bI != bH {
		goto a0
	}
a1:
	*(*uint8)(unsafe.Add(a, _consts[197])) = uint8(aR)
	goto aW
a0:
	Fn27768(m)
	a = m.M
	goto a1
aY:
	aS = l - 1
	goto aZ
aA:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if T != 0 {
		goto a2
	}
	aT = 10
a3:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aT
	X = T & 10
	goto aG
a2:
	aT = T
	goto a3
aB:
	Fn27768(m)
	a = m.M
	goto aC
c:
	r = n
	goto h
s:
	a4 = 25709584
	V = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a4
	a5 = l0 + 16
	if V != a4 {
		goto a4
	}
a5:
	*(*int32)(unsafe.Add(a, _consts[195])) = a5
	W = 0
	*(*int32)(unsafe.Add(a, _consts[194])) = W
	if a3 == W {
		n = W
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	n = 62
	goto c
q:
	C = 10
	if aU != 0 {
		n = C
		goto c
	}
	if h&4 != 0 {
		goto a6
	}
	aW = d
a7:
	if aW != 0 {
		n = C
		goto c
	}
	if h&128 != 0 {
		goto a8
	}
	aY = B
a9:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bP = base.B2i32(U == d)
	if U == d {
		goto ba
	}
	aZ = U
bb:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aZ
	if bP == 0 {
		goto bc
	}
	if h&8 == 0 {
		a3 = d
		goto s
	}
	a1 = d
	goto aD
r:
	if h&3 != 1 {
		goto q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 2147483646 < uint32(aV) {
		r = 6
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aV + 1
	r = 0
	goto h
a6:
	aW = 0
	goto a7
a8:
	bN = *(*int32)(unsafe.Add(a, _consts[196]))
	if bN == 0 {
		goto bd
	}
be:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, _consts[194])) = l0 + 16
	if bO != 0 {
		goto bf
	}
	aX = B
bg:
	aY = aX
	goto a9
bd:
	*(*int32)(unsafe.Add(a, _consts[196])) = -12
	goto be
bf:
	aX = B | -2147483648
	goto bg
ba:
	aZ = aY | d&1073741824
	goto bb
bc:
	*(*int32)(unsafe.Add(a, _consts[194])) = 0
	a0 = 12
	if h&a0 != a0 {
		n = C
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bQ == 0 {
		n = C
		goto c
	}
	r = 56
	goto h
aE:
	a2 = 56
	goto aF
a4:
	*(*int32)(unsafe.Add(a, uint32(V-4))) = a5
	goto a5
}
func Fn27787(m *base.Module, l0 int32) int64 {
	b := m.M
	var j, T, f, z, c, g, k, A, h, B, l, n, o, C, D, E int32
	var p, F, a, U, G, d, e, q, r, H, I, J, s, K, L, t int32
	var u, v, w, V, N, O, W int32
	var P, i, x, Q, R, y, S, X, Y, Z int64
	j = 0
	T = m.G0
	f = T - 16
	m.G0 = f
	P = int64(*(*int32)(unsafe.Add(b, uint32(l0)+20)))
	z = 12
	c = f + z
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if uint32(z) <= uint32(g) {
		goto e
	}
	i = P
	l = g
f:
	if uint64(i-2) <= 136 {
		goto g
	}
	x = i - 100
	Q = 400
	R = base.I64_div_s(x, Q)
	y = x - R*Q
	F = base.I32_wrap_i64(y)
	if y < 0 {
		goto h
	}
	a = F
i:
	if a != 0 {
		goto j
	}
	q = j
	r = 1
k:
	if c != 0 {
		s = r
		K = q
		L = j
		goto a
	}
	t = r
	u = q
	v = j
b:
	S = x*31536000 + base.I64_extend_i32_s(v+(u*24+(base.I32_wrap_i64(y>>63)+base.I32_wrap_i64(R))*97)-t)*86400 + 946771200
l:
	w = *(*int32)(unsafe.Add(b, uint32(l<<2)+uint32(_consts[206])))
	V = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if V != 0 {
		goto m
	}
	N = w
n:
	if 1 < l {
		goto o
	}
	O = w
p:
	W = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	X = int64(*(*int32)(unsafe.Add(b, uint32(l0)+8)))
	Y = int64(*(*int32)(unsafe.Add(b, uint32(l0)+4)))
	Z = int64(*(*int32)(unsafe.Add(b, uint32(l0))))
	m.G0 = f + 16
	return Z + (S + base.I64_extend_i32_s(O) + base.I64_extend_i32_s(W-1)*86400 + X*3600 + Y*60)
e:
	k = 12
	A = base.I32_div_s(g, k)
	h = g - A*k
	if h < 0 {
		goto q
	}
	B = h
r:
	i = base.I64_extend_i32_s(A+h>>31) + P
	l = B
	goto f
q:
	B = h + k
	goto r
g:
	n = base.I32_wrap_i64(i)
	o = (n - 68) >> 2
	if n&3 == 0 {
		goto s
	}
	if c == 0 {
		p = o
		goto c
	}
	D = o
	E = 0
t:
	*(*int32)(unsafe.Add(b, uint32(c))) = E
	p = D
c:
	S = base.I64_extend_i32_s(n*31536000 + p*86400 + 2087447296)
	goto l
s:
	C = o - 1
	if c == 0 {
		p = C
		goto c
	}
	D = C
	E = 1
	goto t
a:
	*(*int32)(unsafe.Add(b, uint32(c))) = s
	t = s
	u = K
	v = L
	goto b
u:
	H = int32(uint32(e) >> 2)
	I = 0
	J = base.B2i32(e&3 == I)
	if c == I {
		t = J
		u = d
		v = H
		goto b
	}
	s = J
	K = d
	L = H
	goto a
h:
	a = F + 400
	goto i
j:
	if 200 <= a {
		goto v
	}
	U = base.B2i32(99 < a)
	if 99 < a {
		goto w
	}
	G = a
x:
	d = U
	e = G
d:
	if e != 0 {
		goto u
	}
	q = d
	r = 0
	goto k
v:
	if !(300 <= uint32(a)) {
		d = 2
		e = a - 200
		goto d
	}
	d = 3
	e = a - 300
	goto d
w:
	G = a - 100
	goto x
m:
	N = w + 86400
	goto n
o:
	O = N
	goto p
}
func Fn27841(m *base.Module, l0 float64, l1 int32) float64 {
	a := m.M
	var n, o, g, c, p, q, h, d, r, s, t, u int32
	var i, j int64
	var b, v, k, e, l, f float64
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto c
	}
	i = base.I64_reinterpret_f64(l0)
	g = 2047
	c = base.I32_wrap_i64(int64(uint64(i)>>52)) & g
	if c != g {
		goto d
	}
	l = l0
e:
	f = l
a:
	u = m.G0
	m.G0 = u + 32
	return f
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = c - 1022
		l = base.F64_reinterpret_i64(i&-9218868437227405313 | 4602678819172646912)
		goto e
	}
	if base.F64_eq(l0, float64(0)) != 0 {
		goto f
	}
	b = base.F64_mul(l0, float64(1.8446744073709552e+19))
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto g
	}
	j = base.I64_reinterpret_f64(b)
	h = 2047
	d = base.I32_wrap_i64(int64(uint64(j)>>52)) & h
	if d != h {
		goto h
	}
	k = b
i:
	e = k
b:
	s = m.G0
	m.G0 = s + 32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + -64
	f = e
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	f = l0
	goto a
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = d - 1022
		k = base.F64_reinterpret_i64(j&-9218868437227405313 | 4602678819172646912)
		goto i
	}
	if base.F64_eq(b, float64(0)) == 0 {
		v = Fn27841(m, base.F64_mul(b, float64(1.8446744073709552e+19)), l1)
		a = m.M
		r = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = r + -64
		e = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	e = b
	goto b
}
func Fn27879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, b, k, q, r, c, s, I, f, J, t, u, v, K, l, d int32
	var L, N, w, O, P, h, x, Q, y, i, z, n, A, R, B, C int32
	var S, o, g, T, e, D, U, E, F, j, V, G, W, p int32
	H = m.G0
	b = H - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	r = l2 - base.B2i32(k != 0)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if r != 0 {
		goto f
	}
	T = Fn12017(m, c, q, k)
	a = m.M
	e = T
g:
	D = 0
	if e <= D {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(e) <= uint32(F) {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j + (e - F)
	V = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if V != 0 {
		goto j
	}
k:
	p = l2
c:
	m.G0 = b + 16
	return p
f:
	s = 0
	I = m.G0
	f = I - 176
	m.G0 = f
	if c < s {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, _consts[207]))
	if J <= c {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, _consts[208]))
	if t == 0 {
		goto n
	}
	u = t + c*20
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if 0 <= v {
		l = v
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if K != 1 {
		l = c
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = 8
	l = -1
d:
	d = l
b:
	if d < 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, _consts[127]))
	if L <= d {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, _consts[126]))
	w = N + d*12
	O = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if O != 1 {
		goto e
	}
	i = b
	z = 2
p:
	n = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if n == 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	B = 2147483647
	if uint32(B) <= uint32(n) {
		goto r
	}
	C = n
s:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	o = m.Gophper.Sock_recv(m, d, R, C, S<<1&2, f+16, int32(159), f+12)
	a = m.M
	if 0 <= o {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = 0 - o
	g = -1
a:
	m.G0 = f + 176
	e = g
	goto g
l:
	d = c
	goto b
m:
	d = c
	goto b
n:
	d = c
	goto b
o:
	g = -1
	goto a
e:
	P = m.G0
	h = P - 16
	m.G0 = h
	x = Fn27715(m, d, b, 2, h+12)
	a = m.M
	if x != 0 {
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	y = Q
v:
	m.G0 = h + 16
	g = y
	goto a
u:
	*(*int32)(unsafe.Add(a, _consts[104])) = x
	y = -1
	goto v
q:
	A = z - 1
	if A != 0 {
		i = i + 8
		z = A
		goto p
	}
	g = s
	goto a
r:
	C = B
	goto s
t:
	g = o
	goto a
h:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto w
	}
	E = 16
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = U | E
	p = D
	goto c
w:
	E = 32
	goto x
i:
	p = e
	goto c
j:
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j + G
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(l1+l2-G))) = uint8(W)
	goto k
}
